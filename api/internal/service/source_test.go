package service_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/davcs86/homelab-tenant-kit/go/principal"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/davcs86/glpbuddy/api/internal/service"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

// rowSources returns the source of every row of table, which must be one.
func rowSources(t *testing.T, e env, table string) []string {
	t.Helper()
	rows, err := e.db.Reader().QueryContext(context.Background(), `SELECT source FROM `+table+` ORDER BY created_at, id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		out = append(out, s)
	}
	return out
}

func wantSources(t *testing.T, e env, want string, counts map[string]int) {
	t.Helper()
	for table, n := range counts {
		got := rowSources(t, e, table)
		if len(got) != n {
			t.Errorf("%s: %d rows, want %d", table, len(got), n)
		}
		for _, s := range got {
			if s != want {
				t.Errorf("%s: source %q, want %q", table, s, want)
			}
		}
	}
}

func TestEntriesAddedInTheAppAreFromTheApp(t *testing.T) {
	e := newEnv(t)
	_, tk := e.signIn(t, "ana", "member")
	ctx := context.Background()
	if _, err := e.client.CreateProfile(ctx, as(tk, &apiv1.CreateProfileRequest{Settings: settings("UTC")})); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Add(-time.Hour)
	med := addMed(t, e, tk, customMed("Pill", apiv1.Route_ROUTE_ORAL, "mg"))
	if got := logDose(t, e, tk, doseAt(med.GetId(), now, 250, 0)).GetSource(); got != apiv1.EntrySource_ENTRY_SOURCE_APP {
		t.Errorf("dose source %v", got)
	}
	if got := logWeight(t, e, tk, weighed(now, grams(80000))).GetSource(); got != apiv1.EntrySource_ENTRY_SOURCE_APP {
		t.Errorf("weight source %v", got)
	}
	effects := logEffects(t, e, tk, effectAt(now, apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA, apiv1.BuiltinEffect_BUILTIN_EFFECT_FATIGUE))
	if len(effects) != 2 {
		t.Fatalf("%d effects", len(effects))
	}
	for _, f := range effects {
		if f.GetSource() != apiv1.EntrySource_ENTRY_SOURCE_APP {
			t.Errorf("side effect source %v", f.GetSource())
		}
	}
	if got := logIntake(t, e, tk, protein(now, 30)).GetSource(); got != apiv1.EntrySource_ENTRY_SOURCE_APP {
		t.Errorf("intake source %v", got)
	}
	res, err := e.client.GetTimeline(ctx, as(tk, &apiv1.GetTimelineRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Msg.GetEntries()) != 5 {
		t.Fatalf("%d timeline entries, want 5", len(res.Msg.GetEntries()))
	}
	for _, en := range res.Msg.GetEntries() {
		var s apiv1.EntrySource
		switch {
		case en.GetDose() != nil:
			s = en.GetDose().GetSource()
		case en.GetWeight() != nil:
			s = en.GetWeight().GetSource()
		case en.GetSideEffect() != nil:
			s = en.GetSideEffect().GetSource()
		case en.GetIntake() != nil:
			s = en.GetIntake().GetSource()
		}
		if s != apiv1.EntrySource_ENTRY_SOURCE_APP {
			t.Errorf("timeline entry %v: source %v", en, s)
		}
	}
	wantSources(t, e, "app", map[string]int{"doses": 1, "weights": 1, "side_effects": 2, "intakes": 1})
}

// mcpCaller is a user the chain authenticated without a web session, as a tool call arrives.
func mcpCaller(userID string) context.Context {
	return principal.NewContext(context.Background(), principal.Principal{Kind: principal.User, UserID: userID, Roles: []string{"member"}})
}

func TestCallerWithoutASessionAddsMCPEntries(t *testing.T) {
	e := newEnv(t)
	id, tk := e.signIn(t, "ana", "member")
	ctx := context.Background()
	if _, err := e.client.CreateProfile(ctx, as(tk, &apiv1.CreateProfileRequest{Settings: settings("UTC")})); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Add(-time.Hour)
	med := addMed(t, e, tk, customMed("Pill", apiv1.Route_ROUTE_ORAL, "mg"))
	appWeight := logWeight(t, e, tk, weighed(now.Add(-time.Hour), grams(81000)))

	svc := service.New(e.db, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	mc := mcpCaller(id)
	d, err := svc.LogDose(mc, connect.NewRequest(&apiv1.LogDoseRequest{Dose: doseAt(med.GetId(), now, 250, 0)}))
	if err != nil {
		t.Fatal(err)
	}
	w, err := svc.LogWeight(mc, connect.NewRequest(&apiv1.LogWeightRequest{Weight: weighed(now, grams(80000))}))
	if err != nil {
		t.Fatal(err)
	}
	f, err := svc.LogSideEffects(mc, connect.NewRequest(effectAt(now, apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA, apiv1.BuiltinEffect_BUILTIN_EFFECT_FATIGUE)))
	if err != nil {
		t.Fatal(err)
	}
	in, err := svc.LogIntake(mc, connect.NewRequest(&apiv1.LogIntakeRequest{Intake: protein(now, 30)}))
	if err != nil {
		t.Fatal(err)
	}
	mcp := apiv1.EntrySource_ENTRY_SOURCE_MCP
	if d.Msg.GetDose().GetSource() != mcp || w.Msg.GetWeight().GetSource() != mcp || in.Msg.GetIntake().GetSource() != mcp {
		t.Errorf("responses %v %v %v, want mcp", d.Msg.GetDose().GetSource(), w.Msg.GetWeight().GetSource(), in.Msg.GetIntake().GetSource())
	}
	if len(f.Msg.GetSideEffects()) != 2 {
		t.Fatalf("%d effects", len(f.Msg.GetSideEffects()))
	}
	for _, s := range f.Msg.GetSideEffects() {
		if s.GetSource() != mcp {
			t.Errorf("side effect source %v", s.GetSource())
		}
	}
	// The app's one weight is the only app row.
	if got := rowSources(t, e, "weights"); len(got) != 2 {
		t.Fatalf("weights %v", got)
	}
	wantSources(t, e, "mcp", map[string]int{"doses": 1, "side_effects": 2, "intakes": 1})
	res, err := e.client.GetTimeline(ctx, as(tk, &apiv1.GetTimelineRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, en := range res.Msg.GetEntries() {
		switch {
		case en.GetDose() != nil:
			if en.GetDose().GetSource() != mcp {
				t.Errorf("timeline dose %v", en.GetDose().GetSource())
			}
		case en.GetSideEffect() != nil:
			if en.GetSideEffect().GetSource() != mcp {
				t.Errorf("timeline side effect %v", en.GetSideEffect().GetSource())
			}
		case en.GetIntake() != nil:
			if en.GetIntake().GetSource() != mcp {
				t.Errorf("timeline intake %v", en.GetIntake().GetSource())
			}
		case en.GetWeight() != nil:
			want := mcp
			if en.GetWeight().GetId() == appWeight.GetId() {
				want = apiv1.EntrySource_ENTRY_SOURCE_APP
			}
			if en.GetWeight().GetSource() != want {
				t.Errorf("timeline weight %v, want %v", en.GetWeight().GetSource(), want)
			}
		}
		seen++
	}
	if seen != 6 {
		t.Errorf("%d timeline entries, want 6", seen)
	}
}

func TestEditKeepsTheSource(t *testing.T) {
	e := newEnv(t)
	id, tk := e.signIn(t, "ana", "member")
	ctx := context.Background()
	if _, err := e.client.CreateProfile(ctx, as(tk, &apiv1.CreateProfileRequest{Settings: settings("UTC")})); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Add(-time.Hour)
	med := addMed(t, e, tk, customMed("Pill", apiv1.Route_ROUTE_ORAL, "mg"))
	svc := service.New(e.db, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	mc := mcpCaller(id)
	w, err := svc.LogWeight(mc, connect.NewRequest(&apiv1.LogWeightRequest{Weight: weighed(now, grams(80000))}))
	if err != nil {
		t.Fatal(err)
	}
	d, err := svc.LogDose(mc, connect.NewRequest(&apiv1.LogDoseRequest{Dose: doseAt(med.GetId(), now, 250, 0)}))
	if err != nil {
		t.Fatal(err)
	}
	in := logIntake(t, e, tk, protein(now, 30))
	f, err := svc.LogSideEffects(mc, connect.NewRequest(effectAt(now, apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA)))
	if err != nil {
		t.Fatal(err)
	}

	uw, err := e.client.UpdateWeight(ctx, as(tk, &apiv1.UpdateWeightRequest{Id: w.Msg.GetWeight().GetId(),
		Weight: &apiv1.WeightFields{MeasuredAt: timestamppb.New(now), Weight: centiPounds(17637)}}))
	if err != nil {
		t.Fatal(err)
	}
	if got := uw.Msg.GetWeight(); got.GetSource() != apiv1.EntrySource_ENTRY_SOURCE_MCP || got.GetTypedUnit() != apiv1.WeightUnit_WEIGHT_UNIT_LB {
		t.Errorf("edited weight: source %v unit %v", got.GetSource(), got.GetTypedUnit())
	}
	ud, err := e.client.UpdateDose(ctx, as(tk, &apiv1.UpdateDoseRequest{Id: d.Msg.GetDose().GetId(),
		Dose: doseAt(med.GetId(), now.Add(-time.Hour), 250, 0)}))
	if err != nil {
		t.Fatal(err)
	}
	if got := ud.Msg.GetDose().GetSource(); got != apiv1.EntrySource_ENTRY_SOURCE_MCP {
		t.Errorf("moved dose source %v", got)
	}
	us, err := e.client.UpdateSideEffect(ctx, as(tk, &apiv1.UpdateSideEffectRequest{Id: f.Msg.GetSideEffects()[0].GetId(),
		SideEffect: effectFields(now.Add(-time.Hour), builtinRef(apiv1.BuiltinEffect_BUILTIN_EFFECT_FATIGUE))}))
	if err != nil {
		t.Fatal(err)
	}
	if got := us.Msg.GetSideEffect().GetSource(); got != apiv1.EntrySource_ENTRY_SOURCE_MCP {
		t.Errorf("edited side effect source %v", got)
	}
	ui, err := e.client.UpdateIntake(ctx, as(tk, &apiv1.UpdateIntakeRequest{Id: in.GetId(), Intake: protein(now, 40)}))
	if err != nil {
		t.Fatal(err)
	}
	if got := ui.Msg.GetIntake().GetSource(); got != apiv1.EntrySource_ENTRY_SOURCE_APP {
		t.Errorf("edited intake source %v", got)
	}
}
