package main

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"maps"
	"math/big"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/davcs86/homelab-tenant-kit/go/acl"
	identityv1 "github.com/davcs86/homelab-tenant-kit/go/gen/tenantkit/identity/v1"
	"github.com/davcs86/homelab-tenant-kit/go/gen/tenantkit/identity/v1/identityv1connect"
	"github.com/davcs86/homelab-tenant-kit/go/identity"
	"github.com/davcs86/homelab-tenant-kit/go/identity/local"
	"github.com/davcs86/homelab-tenant-kit/go/mcp"
	"github.com/davcs86/homelab-tenant-kit/go/principal"
	"github.com/davcs86/homelab-tenant-kit/go/rpc"
	"github.com/davcs86/homelab-tenant-kit/go/session"
	"github.com/davcs86/homelab-tenant-kit/go/store"
	"google.golang.org/protobuf/types/known/timestamppb"

	aclfiles "github.com/davcs86/glpbuddy/api/acl"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
	apiv1connect "github.com/davcs86/glpbuddy/gen/glpbuddy/v1/glpbuddyv1connect"
)

// levelCaveat is spec 8.4's sentence, which get_levels and get_home results carry.
const levelCaveat = "Estimated from the doses you logged and published averages for this medication. It is not a measurement of your body and not medical advice."

// specTools is spec 21's list: each tool and the permission of its method.
var specTools = map[string]string{
	"get_home":          apiv1.PermRecordRead,
	"list_doses":        apiv1.PermRecordRead,
	"list_upcoming":     apiv1.PermRecordRead,
	"get_sites":         apiv1.PermRecordRead,
	"list_weights":      apiv1.PermRecordRead,
	"get_weight_series": apiv1.PermRecordRead,
	"get_levels":        apiv1.PermRecordRead,
	"list_side_effects": apiv1.PermRecordRead,
	"get_daily_intake":  apiv1.PermRecordRead,
	"get_insights":      apiv1.PermRecordRead,
	"list_medications":  apiv1.PermRecordRead,
	"list_catalog":      apiv1.PermCatalogRead,
	"log_dose":          apiv1.PermRecordWrite,
	"log_weight":        apiv1.PermRecordWrite,
	"log_side_effects":  apiv1.PermRecordWrite,
	"log_intake":        apiv1.PermRecordWrite,
	"skip_occurrence":   apiv1.PermRecordWrite,
}

// toolEnv is the web listener and the MCP listener over one database.
type toolEnv struct {
	db       *store.DB
	roles    acl.RoleSet
	mcp      *httptest.Server
	web      apiv1connect.GlpbuddyServiceClient
	sessions identityv1connect.SessionServiceClient
}

func newToolEnv(t *testing.T) toolEnv {
	t.Helper()
	srv, db := newServer(t)
	roles, err := acl.LoadRoles(aclfiles.FS, "roles.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return toolEnv{db: db, roles: roles, mcp: newMCPServer(t, db, roles),
		web:      apiv1connect.NewGlpbuddyServiceClient(srv.Client(), srv.URL),
		sessions: identityv1connect.NewSessionServiceClient(srv.Client(), srv.URL)}
}

func (e toolEnv) person(t *testing.T, username string, roles ...string) (userID, sessionToken string) {
	t.Helper()
	const password = "a test password, long enough"
	id, err := local.Create(context.Background(), e.db, username, password, roles...)
	if err != nil {
		t.Fatal(err)
	}
	req := connect.NewRequest(&identityv1.SignInRequest{Username: username, Password: password, ClientAddress: "192.0.2.1"})
	req.Header().Set("Authorization", "Bearer "+testInternalToken)
	res, err := e.sessions.SignIn(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	return id, res.Msg.GetSessionToken()
}

// asWeb is a request as the UI server sends it: the internal token and the person's session.
func asWeb[T any](sessionToken string, msg *T) *connect.Request[T] {
	req := connect.NewRequest(msg)
	req.Header().Set("Authorization", "Bearer "+testInternalToken)
	req.Header().Set(rpc.SessionHeader, sessionToken)
	return req
}

var tokenSeq atomic.Int64

func (e toolEnv) token(t *testing.T, userID string, scopes ...string) string {
	t.Helper()
	token, _, err := session.NewTokens(e.db).Create(context.Background(), userID, "tool-test-"+strconv.FormatInt(tokenSeq.Add(1), 10), scopes, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

type toolResult struct {
	Status  int
	IsError bool
	Text    string
}

// call runs tools/call; Text is the first content item, an unknown tool (a JSON-RPC error) reads as IsError.
func (e toolEnv) call(t *testing.T, token, tool string, args map[string]any) toolResult {
	t.Helper()
	status, result := mcpCall(t, e.mcp, token, "tools/call", map[string]any{"name": tool, "arguments": args})
	if status != http.StatusOK {
		return toolResult{Status: status, IsError: true}
	}
	var r struct {
		IsError bool `json:"isError"`
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if len(result) == 0 || json.Unmarshal(result, &r) != nil {
		return toolResult{Status: status, IsError: true}
	}
	out := toolResult{Status: status, IsError: r.IsError}
	if len(r.Content) > 0 {
		out.Text = r.Content[0].Text
	}
	return out
}

type seeded struct{ MedicationID, DoseID, WeightID, SideEffectID, IntakeID, OccurrenceID, Note string }

func (e toolEnv) seed(t *testing.T, username, sessionToken string) seeded {
	t.Helper()
	ctx := context.Background()
	note := "note of " + username
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err := e.web.CreateProfile(ctx, asWeb(sessionToken, &apiv1.CreateProfileRequest{Settings: &apiv1.ProfileSettings{
		DisplayName: "Sam", TimeZone: "UTC", WeightUnit: apiv1.WeightUnit_WEIGHT_UNIT_KG,
		HeightUnit: apiv1.HeightUnit_HEIGHT_UNIT_CM, WaterUnit: apiv1.WaterUnit_WATER_UNIT_ML}}))
	must(err)
	med, err := e.web.CreateMedication(ctx, asWeb(sessionToken, &apiv1.CreateMedicationRequest{
		Source: &apiv1.CreateMedicationRequest_CatalogId{CatalogId: "semaglutide-injection"}, Brand: "Ozempic"}))
	must(err)
	medID := med.Msg.GetMedication().GetId()
	_, err = e.web.PutSchedule(ctx, asWeb(sessionToken, &apiv1.PutScheduleRequest{MedicationId: medID, IntervalDays: 7,
		AnchorDate: time.Now().UTC().Format(time.DateOnly), ClockTime: "00:00",
		Steps: []*apiv1.ScheduleStep{{AmountMinor: 250}}, Remind: true}))
	must(err)
	up, err := e.web.ListUpcoming(ctx, asWeb(sessionToken, &apiv1.ListUpcomingRequest{MedicationId: medID, PageSize: 200}))
	must(err)
	occs := up.Msg.GetOccurrences()
	dose, err := e.web.LogDose(ctx, asWeb(sessionToken, &apiv1.LogDoseRequest{Dose: &apiv1.DoseFields{MedicationId: medID,
		TakenAt: occs[0].GetDueAt(), AmountMinor: 250, Site: apiv1.Site_SITE_THIGH_LEFT, Note: note}}))
	must(err)
	now := timestamppb.New(time.Now())
	weight, err := e.web.LogWeight(ctx, asWeb(sessionToken, &apiv1.LogWeightRequest{Weight: &apiv1.WeightFields{MeasuredAt: now,
		Weight: &apiv1.MassInput{Value: &apiv1.MassInput_Grams{Grams: 80000}}, Note: note}}))
	must(err)
	effect, err := e.web.LogSideEffects(ctx, asWeb(sessionToken, &apiv1.LogSideEffectsRequest{
		Builtin: []apiv1.BuiltinEffect{apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA}, OccurredAt: now, Note: note}))
	must(err)
	intake, err := e.web.LogIntake(ctx, asWeb(sessionToken, &apiv1.LogIntakeRequest{Intake: &apiv1.IntakeFields{At: now,
		Amount: &apiv1.IntakeFields_ProteinGrams{ProteinGrams: 30}, Note: note}}))
	must(err)
	// The first pending occurrence after the one the dose settled.
	up, err = e.web.ListUpcoming(ctx, asWeb(sessionToken, &apiv1.ListUpcomingRequest{MedicationId: medID, PageSize: 200}))
	must(err)
	return seeded{MedicationID: medID, DoseID: dose.Msg.GetDose().GetId(), WeightID: weight.Msg.GetWeight().GetId(),
		SideEffectID: effect.Msg.GetSideEffects()[0].GetId(), IntakeID: intake.Msg.GetIntake().GetId(),
		OccurrenceID: up.Msg.GetOccurrences()[0].GetId(), Note: note}
}

// toolArgs is one valid argument object per tool.
func toolArgs(s seeded, now time.Time) map[string]map[string]any {
	at := now.UTC().Format(time.RFC3339)
	return map[string]map[string]any{
		"get_home": {}, "list_doses": {}, "list_upcoming": {}, "get_sites": {}, "list_weights": {},
		"list_side_effects": {}, "get_daily_intake": {}, "list_medications": {}, "list_catalog": {},
		"get_weight_series": {"range": "WEIGHT_RANGE_MONTH"},
		"get_levels":        {"range": "LEVEL_RANGE_MONTH"},
		"get_insights":      {"range": "INSIGHTS_RANGE_THREE_MONTHS"},
		"log_dose":          {"dose": map[string]any{"medicationId": s.MedicationID, "takenAt": at, "amountMinor": 250, "unlinked": true}},
		"log_weight":        {"weight": map[string]any{"measuredAt": at, "weight": map[string]any{"grams": 80000}}},
		"log_side_effects":  {"builtin": []string{"BUILTIN_EFFECT_HEADACHE"}, "occurredAt": at},
		"log_intake":        {"intake": map[string]any{"proteinGrams": 20, "at": at}},
		"skip_occurrence":   {"id": s.OccurrenceID},
	}
}

func loadTools(t *testing.T) []mcp.Tool {
	t.Helper()
	tools, err := mcp.LoadTools(apiv1.MCPTools)
	if err != nil {
		t.Fatal(err)
	}
	return tools
}

func TestToolsAreTheSpecsList(t *testing.T) {
	tools := loadTools(t)
	var names []string
	for _, tl := range tools {
		names = append(names, tl.Name)
		if got, ok := specTools[tl.Name]; !ok || apiv1.Methods[tl.Method].Permission != got {
			t.Errorf("tool %s: permission %q, spec %q (listed %t)", tl.Name, apiv1.Methods[tl.Method].Permission, got, ok)
		}
	}
	slices.Sort(names)
	if want := slices.Sorted(maps.Keys(specTools)); !slices.Equal(names, want) {
		t.Fatalf("tools %v, want %v", names, want)
	}
	e := newToolEnv(t)
	id, _ := e.person(t, "ana", "member")
	token := e.token(t, id, "record.write")
	status, result := mcpCall(t, e.mcp, token, "tools/list", map[string]any{})
	var list struct {
		Tools []struct {
			Name string `json:"name"`
		} `json:"tools"`
	}
	if status != http.StatusOK || json.Unmarshal(result, &list) != nil {
		t.Fatalf("tools/list: %d %s", status, result)
	}
	var listed []string
	for _, tl := range list.Tools {
		listed = append(listed, tl.Name)
	}
	slices.Sort(listed)
	if !slices.Equal(listed, names) {
		t.Fatalf("tools/list %v, want %v", listed, names)
	}
	for _, name := range []string{"erase_my_record", "export_record", "export_pdf", "update_dose", "delete_weight", "answer_late_dose", "get_timeline"} {
		if r := e.call(t, token, name, map[string]any{}); r.Status != http.StatusOK || !r.IsError || r.Text != "" {
			t.Errorf("%s is a tool: %+v", name, r)
		}
	}
}

func TestToolMatrix(t *testing.T) {
	e := newToolEnv(t)
	now := time.Now()
	memberID, memberSession := e.person(t, "mia", "member")
	own := e.seed(t, "mia", memberSession)
	adminID, _ := e.person(t, "root", "admin")
	bothID, bothSession := e.person(t, "both", "member", "admin")
	bothOwn := e.seed(t, "both", bothSession)
	args := toolArgs(own, now)
	tools := loadTools(t)
	for _, tl := range tools {
		if _, ok := args[tl.Name]; !ok {
			t.Fatalf("tool %s has no toolArgs row", tl.Name)
		}
	}
	denied := func(r toolResult) bool { return r.IsError && strings.HasPrefix(r.Text, "permission_denied") }
	check := func(who, token string, ok func(perm string) bool, seed ...seeded) {
		for _, tl := range tools {
			perm := apiv1.Methods[tl.Method].Permission
			a := args[tl.Name]
			if len(seed) > 0 {
				a = toolArgs(seed[0], now)[tl.Name]
			}
			r := e.call(t, token, tl.Name, a)
			if ok(perm) {
				if r.IsError {
					t.Errorf("%s: %s refused: %+v", who, tl.Name, r)
				}
			} else if !denied(r) {
				t.Errorf("%s: %s = %+v, want permission_denied", who, tl.Name, r)
			}
		}
	}
	check("member record.write", e.token(t, memberID, "record.write"), func(string) bool { return true })
	check("member record.read", e.token(t, memberID, "record.read"), func(p string) bool { return p != apiv1.PermRecordWrite })
	check("member catalog.read", e.token(t, memberID, "catalog.read"), func(p string) bool { return p == apiv1.PermCatalogRead })
	check("admin", e.token(t, adminID, "record.read", "record.write", "catalog.read"), func(p string) bool { return p == apiv1.PermCatalogRead })
	check("member and admin", e.token(t, bothID, "record.write"), func(string) bool { return true }, bothOwn)
	disabledToken := e.token(t, memberID, "record.write")
	if _, err := e.db.Writer().Exec(`UPDATE users SET disabled = 1 WHERE id = ?`, memberID); err != nil {
		t.Fatal(err)
	}
	for _, tl := range tools {
		if r := e.call(t, disabledToken, tl.Name, args[tl.Name]); r.Status != http.StatusUnauthorized {
			t.Errorf("disabled member: %s = %+v, want 401", tl.Name, r)
		}
	}
}

func walkSchema(path string, node map[string]any, fn func(path string, prop map[string]any)) {
	props, _ := node["properties"].(map[string]any)
	for name, v := range props {
		p, _ := v.(map[string]any)
		fn(path+"."+name, p)
		walkSchema(path+"."+name, p, fn)
	}
	if items, ok := node["items"].(map[string]any); ok {
		walkSchema(path+"[]", items, fn)
	}
}

func TestToolArgumentsAreDescribed(t *testing.T) {
	for _, tl := range loadTools(t) {
		var schema map[string]any
		if err := json.Unmarshal(tl.InputSchema, &schema); err != nil {
			t.Fatal(err)
		}
		walkSchema(tl.Name, schema, func(path string, prop map[string]any) {
			if d, _ := prop["description"].(string); strings.TrimSpace(d) == "" {
				t.Errorf("%s has no description", path)
			}
		})
	}
}

// The schema's argument names are camelCase and unknown names are refused, so a description names those, and
// points at no document the client cannot read.
func TestArgumentDescriptionsNameWhatTheClientSends(t *testing.T) {
	for _, tl := range loadTools(t) {
		var schema map[string]any
		if err := json.Unmarshal(tl.InputSchema, &schema); err != nil {
			t.Fatal(err)
		}
		walkSchema(tl.Name, schema, func(path string, prop map[string]any) {
			d, _ := prop["description"].(string)
			for _, w := range []string{"next_page_token", "from_date", "to_date", "design spec"} {
				if strings.Contains(d, w) {
					t.Errorf("%s: description contains %q", path, w)
				}
			}
		})
	}
}

func TestSkipOccurrenceSaysItCannotBeUndone(t *testing.T) {
	for _, tl := range loadTools(t) {
		if tl.Name == "skip_occurrence" && !strings.HasSuffix(tl.Description, " A skip cannot be undone.") {
			t.Errorf("skip_occurrence description = %q", tl.Description)
		}
	}
}

func TestToolDescriptions(t *testing.T) {
	for _, tl := range loadTools(t) {
		d := strings.ToLower(tl.Description)
		if tl.Name != "list_catalog" && !strings.Contains(d, "the caller's own health record") {
			t.Errorf("%s: description lacks \"the caller's own health record\"", tl.Name)
		}
		for _, w := range []string{"should", "must", "recommend", "advi", "ignore", "you"} {
			if strings.Contains(d, w) {
				t.Errorf("%s: description contains %q", tl.Name, w)
			}
		}
		if strings.TrimSpace(tl.Description) == "" {
			t.Errorf("%s: no description", tl.Name)
		}
	}
}

// counts is a person's rows: each entry table and their scheduled doses by state.
func (e toolEnv) counts(t *testing.T, userID string) map[string]int {
	t.Helper()
	out := map[string]int{}
	for _, table := range []string{"doses", "weights", "side_effects", "intakes"} {
		var n int
		if err := e.db.Reader().QueryRow(`SELECT count(*) FROM `+table+` WHERE user_id = ?`, userID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		out[table] = n
	}
	rows, err := e.db.Reader().Query(`SELECT state, count(*) FROM occurrences WHERE user_id = ? GROUP BY state`, userID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var state string
		var n int
		if err := rows.Scan(&state, &n); err != nil {
			t.Fatal(err)
		}
		out["occurrences "+state] = n
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestToolsReachOnlyTheCallersRecord(t *testing.T) {
	e := newToolEnv(t)
	anaID, anaSession := e.person(t, "ana", "member")
	ana := e.seed(t, "ana", anaSession)
	benID, benSession := e.person(t, "ben", "member")
	ben := e.seed(t, "ben", benSession)
	args := toolArgs(ben, time.Now())
	benToken := e.token(t, benID, "record.write")
	// Each listing tool's own entry of ben's, so an empty result cannot pass.
	own := map[string]string{"list_doses": ben.DoseID, "list_weights": ben.WeightID, "list_side_effects": ben.SideEffectID,
		"list_upcoming": ben.OccurrenceID, "list_medications": ben.MedicationID, "get_home": ben.Note}
	for _, tl := range loadTools(t) {
		if apiv1.Methods[tl.Method].Permission != apiv1.PermRecordRead {
			continue
		}
		r := e.call(t, benToken, tl.Name, args[tl.Name])
		if r.IsError {
			t.Errorf("%s: %+v", tl.Name, r)
		}
		if mark, ok := own[tl.Name]; ok && !strings.Contains(r.Text, mark) {
			t.Errorf("%s lacks ben's own %q: %s", tl.Name, mark, r.Text)
		}
		for _, secret := range []string{ana.MedicationID, ana.DoseID, ana.WeightID, ana.SideEffectID, ana.IntakeID, ana.OccurrenceID, ana.Note} {
			if strings.Contains(r.Text, secret) {
				t.Errorf("%s returned ana's %q to ben", tl.Name, secret)
			}
		}
	}
	if r := e.call(t, e.token(t, anaID, "record.read"), "list_doses", map[string]any{}); !strings.Contains(r.Text, ana.DoseID) {
		t.Errorf("ana's list_doses lacks her dose: %+v", r)
	}
	anaBefore, benBefore := e.counts(t, anaID), e.counts(t, benID)
	doseWith := func(medID string) map[string]any {
		a := maps.Clone(args["log_dose"])
		d := maps.Clone(a["dose"].(map[string]any))
		d["medicationId"] = medID
		a["dose"] = d
		return a
	}
	for _, c := range []struct {
		tool               string
		anasArgs, noneArgs map[string]any
	}{
		{"log_dose", doseWith(ana.MedicationID), doseWith("no-such-id")},
		{"skip_occurrence", map[string]any{"id": ana.OccurrenceID}, map[string]any{"id": "no-such-id"}},
	} {
		theirs, unknown := e.call(t, benToken, c.tool, c.anasArgs), e.call(t, benToken, c.tool, c.noneArgs)
		if !theirs.IsError || !strings.HasPrefix(unknown.Text, "not_found") || theirs != unknown {
			t.Errorf("%s with ana's id = %+v, with an unknown id = %+v; want the same not_found", c.tool, theirs, unknown)
		}
	}
	if got := e.counts(t, anaID); !maps.Equal(got, anaBefore) {
		t.Errorf("ana's record %v, was %v", got, anaBefore)
	}
	if got := e.counts(t, benID); !maps.Equal(got, benBefore) {
		t.Errorf("ben's record %v, was %v", got, benBefore)
	}
}

// entrySources is the source of each entry a write tool returned.
func entrySources(t *testing.T, tool string, r toolResult) []string {
	t.Helper()
	var out struct {
		Dose        struct{ Source string }   `json:"dose"`
		Weight      struct{ Source string }   `json:"weight"`
		Intake      struct{ Source string }   `json:"intake"`
		SideEffects []struct{ Source string } `json:"sideEffects"`
	}
	if r.IsError || json.Unmarshal([]byte(r.Text), &out) != nil {
		t.Fatalf("%s: %+v", tool, r)
	}
	var got []string
	for _, s := range []string{out.Dose.Source, out.Weight.Source, out.Intake.Source} {
		if s != "" {
			got = append(got, s)
		}
	}
	for _, se := range out.SideEffects {
		got = append(got, se.Source)
	}
	return got
}

func TestToolWritesAreMarkedMCP(t *testing.T) {
	e := newToolEnv(t)
	id, sess := e.person(t, "ana", "member")
	ana := e.seed(t, "ana", sess)
	token := e.token(t, id, "record.write")
	args := toolArgs(ana, time.Now())
	for _, tool := range []string{"log_dose", "log_weight", "log_side_effects", "log_intake"} {
		if got := entrySources(t, tool, e.call(t, token, tool, args[tool])); !slices.Equal(got, []string{"ENTRY_SOURCE_MCP"}) {
			t.Errorf("%s: sources %v, want one ENTRY_SOURCE_MCP", tool, got)
		}
	}
	tl, err := e.web.GetTimeline(context.Background(), asWeb(sess, &apiv1.GetTimelineRequest{PageSize: 200}))
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, en := range tl.Msg.GetEntries() {
		switch x := en.GetEntry().(type) {
		case *apiv1.TimelineEntry_Dose:
			got["dose "+x.Dose.GetSource().String()]++
		case *apiv1.TimelineEntry_Weight:
			got["weight "+x.Weight.GetSource().String()]++
		case *apiv1.TimelineEntry_SideEffect:
			got["side effect "+x.SideEffect.GetSource().String()]++
		case *apiv1.TimelineEntry_Intake:
			got["intake "+x.Intake.GetSource().String()]++
		default:
			t.Errorf("unexpected timeline entry %v", en)
		}
	}
	want := map[string]int{}
	for _, kind := range []string{"dose", "weight", "side effect", "intake"} {
		want[kind+" ENTRY_SOURCE_APP"], want[kind+" ENTRY_SOURCE_MCP"] = 1, 1
	}
	if !maps.Equal(got, want) {
		t.Errorf("timeline %v, want %v", got, want)
	}
	for _, table := range []string{"doses", "weights", "side_effects", "intakes"} {
		rows := map[string]int{}
		q, err := e.db.Reader().Query(`SELECT source FROM `+table+` WHERE user_id = ?`, id)
		if err != nil {
			t.Fatal(err)
		}
		for q.Next() {
			var src string
			if err := q.Scan(&src); err != nil {
				t.Fatal(err)
			}
			rows[src]++
		}
		if err := errors.Join(q.Err(), q.Close()); err != nil {
			t.Fatal(err)
		}
		if !maps.Equal(rows, map[string]int{"app": 1, "mcp": 1}) {
			t.Errorf("%s: sources %v, want one app and one mcp", table, rows)
		}
	}
}

// TestKitMarksOnlySessionsAsSessions pins the kit: sourceOf calls a user principal without Session an MCP caller, so
// neither an access token nor the provider's OAuth token may ever carry Session.
func TestKitMarksOnlySessionsAsSessions(t *testing.T) {
	db, roles := openDB(t)
	ctx := context.Background()
	id, err := local.Create(ctx, db, "pat-mia", "a test password, long enough", "member")
	if err != nil {
		t.Fatal(err)
	}
	pat, _, err := session.NewTokens(db).Create(ctx, id, "pin", []string{"record.write"}, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	p, err := session.NewTokens(db).Resolve(ctx, pat)
	if err != nil || p.Kind != principal.User || p.Session {
		t.Fatalf("access token: %+v, %v; want a user without Session", p, err)
	}

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	b64 := base64.RawURLEncoding.EncodeToString
	var issuerURL string
	issuer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			_ = json.NewEncoder(w).Encode(map[string]any{"issuer": issuerURL, "jwks_uri": issuerURL + "/jwks"})
		case "/jwks":
			_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]any{{"kty": "RSA", "kid": "k1", "alg": "RS256",
				"use": "sig", "n": b64(key.N.Bytes()), "e": b64(big.NewInt(int64(key.E)).Bytes())}}})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(issuer.Close)
	issuerURL = issuer.URL
	const resource = "https://glpbuddy.example.test/mcp"
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	guard, err := mcp.NewGuard(identitySources, mcp.Settings{OAuthIssuer: issuerURL, OAuthResource: resource},
		identity.ProvisionAccounts, db, roles, "glpbuddy", log, func(c *mcp.OAuthConfig) { c.Client = issuer.Client() })
	if err != nil {
		t.Fatal(err)
	}
	seg := func(v any) string {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return b64(b)
	}
	now := time.Now()
	signed := seg(map[string]any{"alg": "RS256", "typ": "at+jwt", "kid": "k1"}) + "." + seg(map[string]any{
		"iss": issuerURL, "aud": resource, "sub": "sub-oauth", "preferred_username": "oauth-mia",
		"scope": "glpbuddy groups record.write", "groups": []string{"glpbuddy", "glpbuddy-member"},
		"iat": now.Unix(), "exp": now.Add(5 * time.Minute).Unix()})
	digest := sha256.Sum256([]byte(signed))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	h := http.Header{}
	h.Set("Authorization", "Bearer "+signed+"."+b64(sig))
	p, ok, err := guard.Authenticators[0].Authenticate(ctx, h)
	if err != nil || !ok || p.Kind != principal.User || !slices.Contains(p.Roles, "member") || p.Session {
		t.Fatalf("OAuth token: %+v, %t, %v; want a member without Session", p, ok, err)
	}
}

func TestLateDoseThroughMCPWaitsForThePerson(t *testing.T) {
	e := newToolEnv(t)
	ctx := context.Background()
	id, sess := e.person(t, "ana", "member")
	_, err := e.web.CreateProfile(ctx, asWeb(sess, &apiv1.CreateProfileRequest{Settings: &apiv1.ProfileSettings{
		DisplayName: "Sam", TimeZone: "UTC", WeightUnit: apiv1.WeightUnit_WEIGHT_UNIT_KG,
		HeightUnit: apiv1.HeightUnit_HEIGHT_UNIT_CM, WaterUnit: apiv1.WaterUnit_WATER_UNIT_ML}}))
	if err != nil {
		t.Fatal(err)
	}
	med, err := e.web.CreateMedication(ctx, asWeb(sess, &apiv1.CreateMedicationRequest{
		Source: &apiv1.CreateMedicationRequest_CatalogId{CatalogId: "semaglutide-injection"}, Brand: "Ozempic"}))
	if err != nil {
		t.Fatal(err)
	}
	medID := med.Msg.GetMedication().GetId()
	anchor := time.Now().UTC().AddDate(0, 0, -2).Format(time.DateOnly)
	if _, err := e.web.PutSchedule(ctx, asWeb(sess, &apiv1.PutScheduleRequest{MedicationId: medID, IntervalDays: 7,
		AnchorDate: anchor, ClockTime: "00:00", Steps: []*apiv1.ScheduleStep{{AmountMinor: 250}}})); err != nil {
		t.Fatal(err)
	}
	up, err := e.web.ListUpcoming(ctx, asWeb(sess, &apiv1.ListUpcomingRequest{MedicationId: medID, PageSize: 200}))
	if err != nil || len(up.Msg.GetOccurrences()) == 0 {
		t.Fatalf("upcoming: %v, %v", up, err)
	}
	due := up.Msg.GetOccurrences()[0]
	if got := due.GetDueAt().AsTime().UTC().Format(time.DateOnly); got != anchor {
		t.Fatalf("first scheduled dose on %s, want %s", got, anchor)
	}
	r := e.call(t, e.token(t, id, "record.write"), "log_dose", map[string]any{"dose": map[string]any{
		"medicationId": medID, "takenAt": time.Now().UTC().Format(time.RFC3339), "amountMinor": 250}})
	var out struct {
		Dose struct {
			ID      string `json:"id"`
			Settles struct {
				ID string `json:"id"`
			} `json:"settles"`
			LateQuestion struct {
				State string `json:"state"`
			} `json:"lateQuestion"`
		} `json:"dose"`
	}
	if r.IsError || json.Unmarshal([]byte(r.Text), &out) != nil {
		t.Fatalf("log_dose: %+v", r)
	}
	if out.Dose.Settles.ID != due.GetId() || out.Dose.LateQuestion.State != "LATE_STATE_PENDING" {
		t.Fatalf("log_dose: %s; want it to settle %s with its question pending", r.Text, due.GetId())
	}
	home, err := e.web.GetHome(ctx, asWeb(sess, &apiv1.GetHomeRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	if q := home.Msg.GetLateQuestions(); len(q) != 1 || q[0].GetId() != out.Dose.ID {
		t.Fatalf("home questions %v, want the dose", q)
	}
	s, err := e.web.GetSchedule(ctx, asWeb(sess, &apiv1.GetScheduleRequest{MedicationId: medID}))
	if err != nil || s.Msg.GetSchedule().GetAnchorDate() != anchor {
		t.Fatalf("schedule %v, %v; want the anchor %s unchanged", s, err, anchor)
	}
}

func TestReadScopeWritesNothing(t *testing.T) {
	e := newToolEnv(t)
	id, sess := e.person(t, "ana", "member")
	ana := e.seed(t, "ana", sess)
	before := e.counts(t, id)
	token := e.token(t, id, "record.read")
	args := toolArgs(ana, time.Now())
	n := 0
	for _, tl := range loadTools(t) {
		if apiv1.Methods[tl.Method].Permission != apiv1.PermRecordWrite {
			continue
		}
		n++
		if r := e.call(t, token, tl.Name, args[tl.Name]); !r.IsError || !strings.HasPrefix(r.Text, "permission_denied") {
			t.Errorf("%s with record.read: %+v, want permission_denied", tl.Name, r)
		}
	}
	if n != 5 {
		t.Errorf("%d write tools, want 5", n)
	}
	if got := e.counts(t, id); !maps.Equal(got, before) {
		t.Errorf("ana's record %v, was %v", got, before)
	}
}

func TestBadArgumentsNeverReachTheMethod(t *testing.T) {
	e := newToolEnv(t)
	id, sess := e.person(t, "ana", "member")
	ana := e.seed(t, "ana", sess)
	before := e.counts(t, id)
	token := e.token(t, id, "record.write")
	args := toolArgs(ana, time.Now())
	quoted := maps.Clone(args["log_dose"])
	d := maps.Clone(quoted["dose"].(map[string]any))
	d["amountMinor"] = "250"
	quoted["dose"] = d
	extra := maps.Clone(args["log_dose"])
	extra["source"] = "app"
	noTime := map[string]any{"weight": map[string]any{"weight": map[string]any{"grams": 80000}}}
	for _, c := range []struct {
		name, tool string
		args       map[string]any
	}{
		{"quoted amountMinor", "log_dose", quoted},
		{"extra source", "log_dose", extra},
		{"no measuredAt", "log_weight", noTime},
	} {
		r := e.call(t, token, c.tool, c.args)
		if !r.IsError || !strings.HasPrefix(r.Text, "invalid_argument") {
			t.Errorf("%s: %+v, want invalid_argument", c.name, r)
		}
		if c.name == "extra source" && r.Text != `invalid_argument: unknown argument "source"` {
			t.Errorf("%s: text %q", c.name, r.Text)
		}
	}
	if got := e.counts(t, id); !maps.Equal(got, before) {
		t.Errorf("ana's record %v, was %v", got, before)
	}
}

func TestLevelToolsCarryTheCaveat(t *testing.T) {
	e := newToolEnv(t)
	id, sess := e.person(t, "ana", "member")
	own := e.seed(t, "ana", sess)
	token := e.token(t, id, "record.read")
	args := toolArgs(own, time.Now())
	for _, tool := range []string{"get_levels", "get_home"} {
		r := e.call(t, token, tool, args[tool])
		if r.IsError {
			t.Fatalf("%s: %+v", tool, r)
		}
		var out struct {
			Level struct {
				Disclaimer string `json:"disclaimer"`
				Curves     []struct {
					Samples []json.RawMessage `json:"samples"`
				} `json:"curves"`
			} `json:"level"`
		}
		if err := json.Unmarshal([]byte(r.Text), &out); err != nil {
			t.Fatalf("%s: %v: %s", tool, err, r.Text)
		}
		if out.Level.Disclaimer != levelCaveat {
			t.Errorf("%s: disclaimer %q", tool, out.Level.Disclaimer)
		}
		if len(out.Level.Curves) == 0 || len(out.Level.Curves[0].Samples) == 0 {
			t.Errorf("%s: no curve with samples: %s", tool, r.Text)
		}
	}
}
