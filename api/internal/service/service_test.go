package service_test

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/davcs86/homelab-tenant-kit/go/acl"
	identityv1 "github.com/davcs86/homelab-tenant-kit/go/gen/tenantkit/identity/v1"
	"github.com/davcs86/homelab-tenant-kit/go/gen/tenantkit/identity/v1/identityv1connect"
	"github.com/davcs86/homelab-tenant-kit/go/identity/local"
	"github.com/davcs86/homelab-tenant-kit/go/identity/sessionsvc"
	"github.com/davcs86/homelab-tenant-kit/go/rpc"
	"github.com/davcs86/homelab-tenant-kit/go/session"
	kitstore "github.com/davcs86/homelab-tenant-kit/go/store"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/timestamppb"

	aclfiles "github.com/davcs86/glpbuddy/api/acl"
	"github.com/davcs86/glpbuddy/api/internal/reminders"
	"github.com/davcs86/glpbuddy/api/internal/service"
	"github.com/davcs86/glpbuddy/api/internal/store"
	"github.com/davcs86/glpbuddy/api/internal/store/migrations"
	"github.com/davcs86/glpbuddy/api/internal/webpush"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
	apiv1connect "github.com/davcs86/glpbuddy/gen/glpbuddy/v1/glpbuddyv1connect"
)

const internalToken = "test-internal-token-0123456789abcdef"

type env struct {
	roles    acl.RoleSet
	db       *kitstore.DB
	sessions identityv1connect.SessionServiceClient
	client   apiv1connect.GlpbuddyServiceClient
	log      *syncBuffer
}

// syncBuffer collects the service's log lines; the server writes them on its own goroutines.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// newEnv serves the service and the kit's session service behind the kit's real chain over a fresh,
// migrated database.
func newEnv(t *testing.T, opts ...service.Option) env {
	t.Helper()
	ctx := context.Background()
	roles, err := acl.LoadRoles(aclfiles.FS, "roles.yaml")
	if err != nil {
		t.Fatal(err)
	}
	db, err := kitstore.Open(ctx, kitstore.Config{Driver: "sqlite", DataDir: t.TempDir(), Name: "test"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := migrations.Run(ctx, db, roles); err != nil {
		t.Fatal(err)
	}
	return serve(t, db, roles, opts...)
}

// serve runs the service over db, as a start of the API does; a second call over the same db is a restart.
func serve(t *testing.T, db *kitstore.DB, roles acl.RoleSet, opts ...service.Option) env {
	t.Helper()
	internal, err := rpc.InternalTokenAuthenticator(internalToken)
	if err != nil {
		t.Fatal(err)
	}
	sessions, err := session.NewManager(db, internal, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	discard := slog.New(slog.NewJSONHandler(io.Discard, nil))
	signIn, err := sessionsvc.New(db, local.NewSource(db), sessions, roles, sessionsvc.AuthModeLocal, discard)
	if err != nil {
		t.Fatal(err)
	}
	methods := maps.Clone(apiv1.Methods)
	maps.Copy(methods, identityv1.Methods)
	chain := rpc.NewHandler(methods, []rpc.Authenticator{internal, sessions}, acl.NewAuthorizer(db, roles), rpc.WithLogger(discard))
	logs := &syncBuffer{}
	mux := http.NewServeMux()
	opts = append([]service.Option{service.WithNotifications(testNotifications)}, opts...)
	mux.Handle(apiv1connect.NewGlpbuddyServiceHandler(service.New(db, slog.New(slog.NewJSONHandler(logs, nil)), opts...), chain))
	mux.Handle(identityv1connect.NewSessionServiceHandler(signIn, chain))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return env{
		roles:    roles,
		db:       db,
		sessions: identityv1connect.NewSessionServiceClient(srv.Client(), srv.URL),
		client:   apiv1connect.NewGlpbuddyServiceClient(srv.Client(), srv.URL),
		log:      logs,
	}
}

// signIn creates a user holding roles, signs them in as the UI server does, and returns their session token.
func (e env) signIn(t *testing.T, username string, roles ...string) (userID, token string) {
	t.Helper()
	ctx := context.Background()
	const password = "a test password, long enough"
	id, err := local.Create(ctx, e.db, username, password, roles...)
	if err != nil {
		t.Fatal(err)
	}
	req := connect.NewRequest(&identityv1.SignInRequest{Username: username, Password: password, ClientAddress: "192.0.2.1"})
	req.Header().Set("Authorization", "Bearer "+internalToken)
	res, err := e.sessions.SignIn(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	return id, res.Msg.GetSessionToken()
}

func as[T any](token string, msg *T) *connect.Request[T] {
	req := connect.NewRequest(msg)
	req.Header().Set("Authorization", "Bearer "+internalToken)
	req.Header().Set(rpc.SessionHeader, token)
	return req
}

func TestGetStatusIsPublic(t *testing.T) {
	res, err := newEnv(t).client.GetStatus(context.Background(), connect.NewRequest(&apiv1.GetStatusRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	if !res.Msg.GetOk() {
		t.Fatal("status is not ok")
	}
}

func settings(zone string) *apiv1.ProfileSettings {
	return &apiv1.ProfileSettings{DisplayName: "Sam", TimeZone: zone, WeightUnit: apiv1.WeightUnit_WEIGHT_UNIT_KG,
		HeightUnit: apiv1.HeightUnit_HEIGHT_UNIT_CM, WaterUnit: apiv1.WaterUnit_WATER_UNIT_ML}
}

func TestProfileRoundTrip(t *testing.T) {
	e := newEnv(t)
	_, token := e.signIn(t, "pat", "member")
	ctx := context.Background()
	if _, err := e.client.GetProfile(ctx, as(token, &apiv1.GetProfileRequest{})); connect.CodeOf(err) != connect.CodeNotFound {
		t.Fatalf("get before create: %v, want not_found", err)
	}
	if _, err := e.client.CreateProfile(ctx, as(token, &apiv1.CreateProfileRequest{Settings: settings("Europe/Madrid")})); err != nil {
		t.Fatal(err)
	}
	if _, err := e.client.CreateProfile(ctx, as(token, &apiv1.CreateProfileRequest{Settings: settings("Europe/Madrid")})); connect.CodeOf(err) != connect.CodeAlreadyExists {
		t.Fatalf("second create: %v, want already_exists", err)
	}
	upd := settings("America/Mexico_City")
	upd.DisplayName, upd.WeightUnit = "Sam R", apiv1.WeightUnit_WEIGHT_UNIT_ST_LB
	if _, err := e.client.UpdateProfile(ctx, as(token, &apiv1.UpdateProfileRequest{Settings: upd})); err != nil {
		t.Fatal(err)
	}
	got, err := e.client.GetProfile(ctx, as(token, &apiv1.GetProfileRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	p := got.Msg.GetProfile()
	if p.GetDisplayName() != "Sam R" || p.GetTimeZone() != "America/Mexico_City" || p.GetWeightUnit() != apiv1.WeightUnit_WEIGHT_UNIT_ST_LB || p.GetWaterUnit() != apiv1.WaterUnit_WATER_UNIT_ML {
		t.Fatalf("profile %v, want the update", p)
	}
}

func TestStoreFailureIsLoggedNotLeaked(t *testing.T) {
	e := newEnv(t)
	_, token := e.signIn(t, "pat", "member")
	if _, err := e.db.Writer().Exec(`ALTER TABLE profiles RENAME TO profiles_gone`); err != nil {
		t.Fatal(err)
	}
	_, err := e.client.GetProfile(context.Background(), as(token, &apiv1.GetProfileRequest{}))
	if connect.CodeOf(err) != connect.CodeInternal || strings.Contains(err.Error(), "profiles") {
		t.Fatalf("err %v, want internal without the store's words", err)
	}
	logged := e.log.String()
	if !strings.Contains(logged, `"error":"sqlite_1"`) || strings.Contains(logged, "no such table") {
		t.Fatalf("log %s; want the store error's class and not its text", logged)
	}
}

func TestUpdateBeforeCreateIsNotFound(t *testing.T) {
	e := newEnv(t)
	_, token := e.signIn(t, "pat", "member")
	_, err := e.client.UpdateProfile(context.Background(), as(token, &apiv1.UpdateProfileRequest{Settings: settings("UTC")}))
	if connect.CodeOf(err) != connect.CodeNotFound {
		t.Fatalf("err %v, want not_found", err)
	}
}

func TestProfileRefusesBadTimeZone(t *testing.T) {
	e := newEnv(t)
	_, token := e.signIn(t, "pat", "member")
	for _, zone := range []string{"Mars/Base", "Local", "../../etc/passwd"} {
		_, err := e.client.CreateProfile(context.Background(), as(token, &apiv1.CreateProfileRequest{Settings: settings(zone)}))
		if connect.CodeOf(err) != connect.CodeInvalidArgument {
			t.Fatalf("zone %q: %v, want invalid_argument", zone, err)
		}
	}
}

func TestProfilesAreSeparate(t *testing.T) {
	e := newEnv(t)
	_, a := e.signIn(t, "ana", "member")
	_, b := e.signIn(t, "ben", "member")
	ctx := context.Background()
	if _, err := e.client.CreateProfile(ctx, as(a, &apiv1.CreateProfileRequest{Settings: settings("UTC")})); err != nil {
		t.Fatal(err)
	}
	if _, err := e.client.GetProfile(ctx, as(b, &apiv1.GetProfileRequest{})); connect.CodeOf(err) != connect.CodeNotFound {
		t.Fatalf("ben reads: %v, want not_found", err)
	}
	if _, err := e.client.UpdateProfile(ctx, as(b, &apiv1.UpdateProfileRequest{Settings: settings("Asia/Tokyo")})); connect.CodeOf(err) != connect.CodeNotFound {
		t.Fatalf("ben updates: %v, want not_found", err)
	}
	got, err := e.client.GetProfile(ctx, as(a, &apiv1.GetProfileRequest{}))
	if err != nil || got.Msg.GetProfile().GetTimeZone() != "UTC" {
		t.Fatalf("ana's profile %v, %v; want unchanged", got, err)
	}
}

// recordCalls holds one call per method on a record; TestAccessMatrix fails for a record method missing here.
func recordCalls(c apiv1connect.GlpbuddyServiceClient) map[string]func(ctx context.Context, token string) error {
	return map[string]func(context.Context, string) error{
		"/glpbuddy.v1.GlpbuddyService/GetProfile": func(ctx context.Context, tk string) error {
			_, err := c.GetProfile(ctx, as(tk, &apiv1.GetProfileRequest{}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/CreateProfile": func(ctx context.Context, tk string) error {
			_, err := c.CreateProfile(ctx, as(tk, &apiv1.CreateProfileRequest{Settings: settings("UTC")}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/UpdateProfile": func(ctx context.Context, tk string) error {
			_, err := c.UpdateProfile(ctx, as(tk, &apiv1.UpdateProfileRequest{Settings: settings("UTC")}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/EraseMyRecord": func(ctx context.Context, tk string) error {
			_, err := c.EraseMyRecord(ctx, as(tk, &apiv1.EraseMyRecordRequest{}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/ExportRecord": func(ctx context.Context, tk string) error {
			_, err := c.ExportRecord(ctx, as(tk, &apiv1.ExportRecordRequest{Format: apiv1.RecordFormat_RECORD_FORMAT_JSON}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/CreateMedication": func(ctx context.Context, tk string) error {
			_, err := c.CreateMedication(ctx, as(tk, customMed("Matrix", apiv1.Route_ROUTE_ORAL, "mg")))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/ListMedications": func(ctx context.Context, tk string) error {
			_, err := c.ListMedications(ctx, as(tk, &apiv1.ListMedicationsRequest{IncludeArchived: true}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/UpdateMedication": func(ctx context.Context, tk string) error {
			_, err := c.UpdateMedication(ctx, as(tk, &apiv1.UpdateMedicationRequest{Id: "no-such-medication"}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/ArchiveMedication": func(ctx context.Context, tk string) error {
			_, err := c.ArchiveMedication(ctx, as(tk, &apiv1.ArchiveMedicationRequest{Id: "no-such-medication"}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/RestoreMedication": func(ctx context.Context, tk string) error {
			_, err := c.RestoreMedication(ctx, as(tk, &apiv1.RestoreMedicationRequest{Id: "no-such-medication"}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/DeleteMedication": func(ctx context.Context, tk string) error {
			_, err := c.DeleteMedication(ctx, as(tk, &apiv1.DeleteMedicationRequest{Id: "no-such-medication"}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/LogDose": func(ctx context.Context, tk string) error {
			_, err := c.LogDose(ctx, as(tk, &apiv1.LogDoseRequest{Dose: doseAt("no-such-medication", time.Now(), 250, 0)}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/UpdateDose": func(ctx context.Context, tk string) error {
			_, err := c.UpdateDose(ctx, as(tk, &apiv1.UpdateDoseRequest{Id: "no-such-dose", Dose: doseAt("no-such-medication", time.Now(), 250, 0)}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/GetDose": func(ctx context.Context, tk string) error {
			_, err := c.GetDose(ctx, as(tk, &apiv1.GetDoseRequest{Id: "no-such-dose"}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/DeleteDose": func(ctx context.Context, tk string) error {
			_, err := c.DeleteDose(ctx, as(tk, &apiv1.DeleteDoseRequest{Id: "no-such-dose"}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/ListDoses": func(ctx context.Context, tk string) error {
			_, err := c.ListDoses(ctx, as(tk, &apiv1.ListDosesRequest{}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/GetSites": func(ctx context.Context, tk string) error {
			_, err := c.GetSites(ctx, as(tk, &apiv1.GetSitesRequest{}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/PutSiteSettings": func(ctx context.Context, tk string) error {
			_, err := c.PutSiteSettings(ctx, as(tk, &apiv1.PutSiteSettingsRequest{Enabled: []apiv1.Site{apiv1.Site_SITE_THIGH_LEFT}}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/GetTimeline": func(ctx context.Context, tk string) error {
			_, err := c.GetTimeline(ctx, as(tk, &apiv1.GetTimelineRequest{}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/GetDailyIntake": func(ctx context.Context, tk string) error {
			_, err := c.GetDailyIntake(ctx, as(tk, &apiv1.GetDailyIntakeRequest{}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/ExportPdf": func(ctx context.Context, tk string) error {
			today := time.Now().UTC().Format(time.DateOnly)
			_, err := c.ExportPdf(ctx, as(tk, &apiv1.ExportPdfRequest{FromDate: today, ToDate: today,
				Sections: []apiv1.PdfSection{apiv1.PdfSection_PDF_SECTION_DOSES}}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/GetRecap": func(ctx context.Context, tk string) error {
			_, err := c.GetRecap(ctx, as(tk, &apiv1.GetRecapRequest{}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/ExportRecapPdf": func(ctx context.Context, tk string) error {
			_, err := c.ExportRecapPdf(ctx, as(tk, &apiv1.ExportRecapPdfRequest{}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/GetInsights": func(ctx context.Context, tk string) error {
			_, err := c.GetInsights(ctx, as(tk, &apiv1.GetInsightsRequest{Range: apiv1.InsightsRange_INSIGHTS_RANGE_THREE_MONTHS}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/GetHome": func(ctx context.Context, tk string) error {
			_, err := c.GetHome(ctx, as(tk, &apiv1.GetHomeRequest{}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/GetSchedule": func(ctx context.Context, tk string) error {
			_, err := c.GetSchedule(ctx, as(tk, &apiv1.GetScheduleRequest{MedicationId: "no-such-medication"}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/PutSchedule": func(ctx context.Context, tk string) error {
			_, err := c.PutSchedule(ctx, as(tk, putReq("no-such-medication", 7, "2026-03-02", "09:00", step(250, 0))))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/PauseSchedule": func(ctx context.Context, tk string) error {
			_, err := c.PauseSchedule(ctx, as(tk, &apiv1.PauseScheduleRequest{MedicationId: "no-such-medication"}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/ResumeSchedule": func(ctx context.Context, tk string) error {
			_, err := c.ResumeSchedule(ctx, as(tk, &apiv1.ResumeScheduleRequest{MedicationId: "no-such-medication"}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/SkipOccurrence": func(ctx context.Context, tk string) error {
			_, err := c.SkipOccurrence(ctx, as(tk, &apiv1.SkipOccurrenceRequest{Id: "no-such-occurrence"}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/ListUpcoming": func(ctx context.Context, tk string) error {
			_, err := c.ListUpcoming(ctx, as(tk, &apiv1.ListUpcomingRequest{}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/AnswerLateDose": func(ctx context.Context, tk string) error {
			_, err := c.AnswerLateDose(ctx, as(tk, &apiv1.AnswerLateDoseRequest{DoseId: "no-such-dose", Answer: apiv1.LateState_LATE_STATE_KEEP}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/MatchDose": func(ctx context.Context, tk string) error {
			_, err := c.MatchDose(ctx, as(tk, &apiv1.MatchDoseRequest{MedicationId: "no-such-medication", TakenAt: timestamppb.Now()}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/LogWeight": func(ctx context.Context, tk string) error {
			_, err := c.LogWeight(ctx, as(tk, &apiv1.LogWeightRequest{Weight: weighed(time.Now(), grams(80000))}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/GetWeight": func(ctx context.Context, tk string) error {
			_, err := c.GetWeight(ctx, as(tk, &apiv1.GetWeightRequest{Id: "no-such-weight"}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/UpdateWeight": func(ctx context.Context, tk string) error {
			_, err := c.UpdateWeight(ctx, as(tk, &apiv1.UpdateWeightRequest{Id: "no-such-weight", Weight: weighed(time.Now(), grams(80000))}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/DeleteWeight": func(ctx context.Context, tk string) error {
			_, err := c.DeleteWeight(ctx, as(tk, &apiv1.DeleteWeightRequest{Id: "no-such-weight"}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/ListWeights": func(ctx context.Context, tk string) error {
			_, err := c.ListWeights(ctx, as(tk, &apiv1.ListWeightsRequest{}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/GetWeightSeries": func(ctx context.Context, tk string) error {
			_, err := c.GetWeightSeries(ctx, as(tk, &apiv1.GetWeightSeriesRequest{Range: apiv1.WeightRange_WEIGHT_RANGE_WEEK}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/GetLevels": func(ctx context.Context, tk string) error {
			_, err := c.GetLevels(ctx, as(tk, &apiv1.GetLevelsRequest{Range: apiv1.LevelRange_LEVEL_RANGE_MONTH}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/LogSideEffects": func(ctx context.Context, tk string) error {
			_, err := c.LogSideEffects(ctx, as(tk, effectAt(time.Now(), apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA)))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/GetSideEffect": func(ctx context.Context, tk string) error {
			_, err := c.GetSideEffect(ctx, as(tk, &apiv1.GetSideEffectRequest{Id: "no-such-side-effect"}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/UpdateSideEffect": func(ctx context.Context, tk string) error {
			_, err := c.UpdateSideEffect(ctx, as(tk, &apiv1.UpdateSideEffectRequest{Id: "no-such-side-effect",
				SideEffect: effectFields(time.Now(), builtinRef(apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA))}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/DeleteSideEffect": func(ctx context.Context, tk string) error {
			_, err := c.DeleteSideEffect(ctx, as(tk, &apiv1.DeleteSideEffectRequest{Id: "no-such-side-effect"}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/ListSideEffects": func(ctx context.Context, tk string) error {
			_, err := c.ListSideEffects(ctx, as(tk, &apiv1.ListSideEffectsRequest{}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/ListSideEffectTypes": func(ctx context.Context, tk string) error {
			_, err := c.ListSideEffectTypes(ctx, as(tk, &apiv1.ListSideEffectTypesRequest{}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/PutSideEffectTypes": func(ctx context.Context, tk string) error {
			_, err := c.PutSideEffectTypes(ctx, as(tk, &apiv1.PutSideEffectTypesRequest{Types: []*apiv1.SideEffectTypeInput{typeInput("no-such-type", "Matrix")}}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/LogIntake": func(ctx context.Context, tk string) error {
			_, err := c.LogIntake(ctx, as(tk, &apiv1.LogIntakeRequest{Intake: protein(time.Now(), 30)}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/GetIntake": func(ctx context.Context, tk string) error {
			_, err := c.GetIntake(ctx, as(tk, &apiv1.GetIntakeRequest{Id: "no-such-intake"}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/UpdateIntake": func(ctx context.Context, tk string) error {
			_, err := c.UpdateIntake(ctx, as(tk, &apiv1.UpdateIntakeRequest{Id: "no-such-intake", Intake: protein(time.Now(), 30)}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/DeleteIntake": func(ctx context.Context, tk string) error {
			_, err := c.DeleteIntake(ctx, as(tk, &apiv1.DeleteIntakeRequest{Id: "no-such-intake"}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/ListIntakes": func(ctx context.Context, tk string) error {
			_, err := c.ListIntakes(ctx, as(tk, &apiv1.ListIntakesRequest{}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/GetNotificationSettings": func(ctx context.Context, tk string) error {
			_, err := c.GetNotificationSettings(ctx, as(tk, &apiv1.GetNotificationSettingsRequest{}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/RegisterPushDevice": func(ctx context.Context, tk string) error {
			p256dh, auth, _, _ := pushKeys()
			_, err := c.RegisterPushDevice(ctx, as(tk, &apiv1.RegisterPushDeviceRequest{Endpoint: pushEndpoint(1), P256Dh: p256dh, Auth: auth, Label: "Matrix"}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/RemovePushDevice": func(ctx context.Context, tk string) error {
			_, err := c.RemovePushDevice(ctx, as(tk, &apiv1.RemovePushDeviceRequest{Id: "no-such-device"}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/EnableNtfy": func(ctx context.Context, tk string) error {
			_, err := c.EnableNtfy(ctx, as(tk, &apiv1.EnableNtfyRequest{}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/RegenerateNtfyTopic": func(ctx context.Context, tk string) error {
			_, err := c.RegenerateNtfyTopic(ctx, as(tk, &apiv1.RegenerateNtfyTopicRequest{}))
			return err
		},
		"/glpbuddy.v1.GlpbuddyService/DisableNtfy": func(ctx context.Context, tk string) error {
			_, err := c.DisableNtfy(ctx, as(tk, &apiv1.DisableNtfyRequest{}))
			return err
		},
	}
}

func TestAccessMatrix(t *testing.T) {
	e := newEnv(t)
	_, member := e.signIn(t, "mia", "member")
	_, admin := e.signIn(t, "ada", "admin")
	bothID, both := e.signIn(t, "bo", "member", "admin")
	disabledID, disabled := e.signIn(t, "di", "member")
	if _, err := e.db.Writer().Exec(`UPDATE users SET disabled = 1 WHERE id = ?`, disabledID); err != nil {
		t.Fatal(err)
	}
	calls := recordCalls(e.client)
	ctx := context.Background()
	for procedure, rule := range apiv1.Methods {
		switch {
		case procedure == "/glpbuddy.v1.GlpbuddyService/GetStatus" && rule.Public:
			continue
		case procedure == "/glpbuddy.v1.GlpbuddyService/ListCatalog" && rule.Permission == apiv1.PermCatalogRead:
			continue
		case procedure == "/glpbuddy.v1.GlpbuddyService/EraseDisabledUserRecord" && rule.Permission == apiv1.PermRecordEraseDisabled:
			continue
		case rule.Permission != apiv1.PermRecordRead && rule.Permission != apiv1.PermRecordWrite:
			t.Errorf("%s: access %+v is neither a record permission nor one of the classified exceptions", procedure, rule)
			continue
		}
		call, ok := calls[procedure]
		if !ok {
			t.Errorf("%s: a method on a record without a row in recordCalls", procedure)
			continue
		}
		if code := connect.CodeOf(call(ctx, admin)); code != connect.CodePermissionDenied {
			t.Errorf("%s as admin: %v, want permission_denied", procedure, code)
		}
		if code := connect.CodeOf(call(ctx, "no-such-session")); code != connect.CodeUnauthenticated {
			t.Errorf("%s without a session: %v, want unauthenticated", procedure, code)
		}
		if code := connect.CodeOf(call(ctx, member)); code == connect.CodePermissionDenied || code == connect.CodeUnauthenticated {
			t.Errorf("%s as member: %v, want the method to run", procedure, code)
		}
		if code := connect.CodeOf(call(ctx, both)); code == connect.CodePermissionDenied || code == connect.CodeUnauthenticated {
			t.Errorf("%s as member and admin: %v, want the method to run", procedure, code)
		}
		if code := connect.CodeOf(call(ctx, disabled)); code != connect.CodeUnauthenticated {
			t.Errorf("%s as a disabled person: %v, want unauthenticated", procedure, code)
		}
	}
	// The account holding both roles sees only its own record: emptied here, whatever order the calls above ran in.
	if _, err := e.client.EraseMyRecord(ctx, as(both, &apiv1.EraseMyRecordRequest{})); err != nil {
		t.Fatal(err)
	}
	populate(t, e, member)
	got, err := e.client.GetProfile(ctx, as(both, &apiv1.GetProfileRequest{}))
	if connect.CodeOf(err) != connect.CodeNotFound {
		t.Fatalf("both-roles account %s reads %v, %v; want not_found, its own profile being absent", bothID, got, err)
	}
	meds, err := e.client.ListMedications(ctx, as(both, &apiv1.ListMedicationsRequest{IncludeArchived: true}))
	if err != nil || len(meds.Msg.GetMedications()) != 0 {
		t.Fatalf("both-roles account reads medications %v, %v; want none", meds, err)
	}
	doses, err := e.client.ListDoses(ctx, as(both, &apiv1.ListDosesRequest{}))
	if err != nil || len(doses.Msg.GetDoses()) != 0 {
		t.Fatalf("both-roles account reads doses %v, %v; want none", doses, err)
	}
}

func TestNoRequestNamesAPerson(t *testing.T) {
	personish := []string{"user", "username", "owner", "person", "account", "people"}
	svc := apiv1.File_glpbuddy_v1_glpbuddy_proto.Services().ByName("GlpbuddyService")
	for i := 0; i < svc.Methods().Len(); i++ {
		m := svc.Methods().Get(i)
		var walk func(prefix string, fields protoreflect.FieldDescriptors, depth int)
		walk = func(prefix string, fields protoreflect.FieldDescriptors, depth int) {
			for j := 0; j < fields.Len(); j++ {
				f := fields.Get(j)
				name := prefix + string(f.Name())
				if m.Name() == "EraseDisabledUserRecord" && name == "user_id" {
					continue
				}
				for _, word := range personish {
					if strings.Contains(string(f.Name()), word) {
						t.Errorf("%s: request field %s may name a person", m.Name(), name)
					}
				}
				if f.Message() != nil && depth < 4 && f.Message().FullName().Parent() == "glpbuddy.v1" {
					walk(name+".", f.Message().Fields(), depth+1)
				}
			}
		}
		walk("", m.Input().Fields(), 0)
	}
}

func TestListCatalogForBothRoles(t *testing.T) {
	e := newEnv(t)
	for _, role := range []string{"member", "admin"} {
		_, token := e.signIn(t, "cat-"+role, role)
		res, err := e.client.ListCatalog(context.Background(), as(token, &apiv1.ListCatalogRequest{}))
		if err != nil {
			t.Fatalf("%s: %v", role, err)
		}
		var semaglutide bool
		for _, entry := range res.Msg.GetEntries() {
			if entry.GetId() == "semaglutide-injection" && slices.Contains(entry.GetBrands(), "Ozempic") && entry.GetUnit() == "mg" &&
				slices.Equal(entry.GetStrengthsMinor(), []int64{250, 500, 1000, 1700, 2000, 2400}) && entry.GetUsualIntervalDays() == 7 {
				semaglutide = true
			}
		}
		if len(res.Msg.GetEntries()) != 6 || !semaglutide {
			t.Fatalf("%s: catalogue %v, want six entries with semaglutide injection", role, res.Msg.GetEntries())
		}
	}
}

// tenantTables are the tables the tenant's own migrations create that hold user_id.
func tenantTables(t *testing.T, e env) []string {
	t.Helper()
	rows, err := e.db.Reader().Query(`SELECT m.name FROM sqlite_master m WHERE m.type = 'table'
		AND EXISTS (SELECT 1 FROM pragma_table_info(m.name) c WHERE c.name = 'user_id') ORDER BY m.name`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		if !kitTables[name] {
			out = append(out, name)
		}
	}
	return out
}

// kitTables are the kit's stream's tables with user_id (kit v1.7.0); a kit upgrade that adds one fails
// TestRecordTablesAreEveryTenantTable until it is listed here. idempotency_keys holds answers of replay methods only.
var kitTables = map[string]bool{"identities": true, "sessions": true, "assignments": true, "grants": true,
	"access_tokens": true, "directory_roles": true, "tenantkit_role_cleanup": true, "tenantkit_directory_hold": true,
	"idempotency_keys": true}

func TestRecordTablesAreEveryTenantTable(t *testing.T) {
	e := newEnv(t)
	got := tenantTables(t, e)
	want := slices.Sorted(slices.Values(store.RecordTables))
	if !slices.Equal(got, want) {
		t.Fatalf("tables holding user_id %v, store.RecordTables %v", got, want)
	}
}

func rowsOf(t *testing.T, e env, userID string) map[string]int {
	t.Helper()
	out := map[string]int{}
	for _, table := range tenantTables(t, e) {
		var n int
		if err := e.db.Reader().QueryRow(`SELECT count(*) FROM `+table+` WHERE user_id = ?`, userID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		out[table] = n
	}
	return out
}

func TestEraseLeavesNoRow(t *testing.T) {
	e := newEnv(t)
	id, token := e.signIn(t, "eve", "member")
	otherID, other := e.signIn(t, "oli", "member")
	ctx := context.Background()
	for _, tk := range []string{token, other} {
		populate(t, e, tk)
	}
	for table, n := range rowsOf(t, e, id) {
		if n == 0 {
			t.Fatalf("%s holds no row of the person before erasure: populate misses it", table)
		}
	}
	if _, err := e.client.EraseMyRecord(ctx, as(token, &apiv1.EraseMyRecordRequest{})); err != nil {
		t.Fatal(err)
	}
	for table, n := range rowsOf(t, e, id) {
		if n != 0 {
			t.Errorf("%s still holds %d rows of the erased person", table, n)
		}
	}
	for table, n := range rowsOf(t, e, otherID) {
		if n == 0 {
			t.Errorf("erasing one person emptied another's %s", table)
		}
	}
	if _, err := e.client.GetProfile(ctx, as(token, &apiv1.GetProfileRequest{})); connect.CodeOf(err) != connect.CodeNotFound {
		t.Fatalf("after erasure: %v, want not_found", err)
	}
}

// populate writes a row of the person's into every record table; a profile already there is kept.
func populate(t *testing.T, e env, tk string) {
	t.Helper()
	ctx := context.Background()
	if _, err := e.client.CreateProfile(ctx, as(tk, &apiv1.CreateProfileRequest{Settings: settings("UTC")})); err != nil && connect.CodeOf(err) != connect.CodeAlreadyExists {
		t.Fatal(err)
	}
	targeted := settings("UTC")
	targeted.Targets = &apiv1.IntakeTargetsInput{ProteinGrams: 120, CaloriesKcal: 1800, Water: ml(2000)}
	targeted.Maintenance = &apiv1.MaintenanceInput{Centre: grams(80000), HalfWidth: &apiv1.BandWidthInput{Value: &apiv1.BandWidthInput_Grams{Grams: 2000}}}
	targeted.MaintenanceOfferDismissed = true
	if _, err := e.client.UpdateProfile(ctx, as(tk, &apiv1.UpdateProfileRequest{Settings: targeted})); err != nil {
		t.Fatal(err)
	}
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	// A weekly schedule from today: today's dose settled, next week's skipped.
	put(t, e, tk, putReq(med.GetId(), 7, time.Now().UTC().Format(time.DateOnly), "00:00", step(250, 0)))
	occs := upcoming(t, e, tk, med.GetId())
	if _, err := e.client.SkipOccurrence(ctx, as(tk, &apiv1.SkipOccurrenceRequest{Id: occs[1].GetId()})); err != nil {
		t.Fatal(err)
	}
	logDose(t, e, tk, doseAt(med.GetId(), dueAt(occs[0]), 250, apiv1.Site_SITE_THIGH_LEFT))
	if _, err := e.client.PutSiteSettings(ctx, as(tk, &apiv1.PutSiteSettingsRequest{Enabled: []apiv1.Site{apiv1.Site_SITE_THIGH_LEFT}})); err != nil {
		t.Fatal(err)
	}
	logWeight(t, e, tk, weighed(time.Now(), grams(80000)))
	brain := putTypes(t, e, tk, "Brain fog")[0]
	logEffects(t, e, tk, ownAt(time.Now(), brain.GetId()))
	logEffects(t, e, tk, effectAt(time.Now(), apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA))
	logIntake(t, e, tk, water(time.Now(), ml(250)))
	registerDevice(t, e, tk, 1)
	if _, err := e.client.EnableNtfy(ctx, as(tk, &apiv1.EnableNtfyRequest{})); err != nil {
		t.Fatal(err)
	}
	// The device's reminder of the third occurrence, sent at its due time.
	at := dueAt(occs[2])
	w := reminders.New(reminders.Deps{DB: e.db, Push: &webpush.Recorder{}, Now: func() time.Time { return at },
		Log: slog.New(slog.NewJSONHandler(io.Discard, nil))})
	if err := w.Tick(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestEraseTwiceAndWithoutProfile(t *testing.T) {
	e := newEnv(t)
	_, token := e.signIn(t, "nia", "member")
	for i := 0; i < 2; i++ {
		if _, err := e.client.EraseMyRecord(context.Background(), as(token, &apiv1.EraseMyRecordRequest{})); err != nil {
			t.Fatalf("erase %d: %v", i+1, err)
		}
	}
}

func linkSSO(t *testing.T, e env, userID, issuer, subject string) {
	t.Helper()
	if _, err := e.db.Writer().Exec(`INSERT INTO identities (user_id, issuer, subject) VALUES (?, ?, ?)`, userID, issuer, subject); err != nil {
		t.Fatal(err)
	}
	// A linked person's roles come from the provider's groups, as their last sign-in recorded them.
	if _, err := e.db.Writer().Exec(`INSERT INTO directory_roles (user_id, role) VALUES (?, 'member')`, userID); err != nil {
		t.Fatal(err)
	}
}

func TestEraseWithSSORequiresFreshProof(t *testing.T) {
	for _, mode := range []string{"both", "oidc"} {
		t.Run(mode, func(t *testing.T) { eraseNeedsFreshProof(t, newEnv(t, service.WithAuthMode(mode))) })
	}
}

func TestEraseUnderLocalNeedsNoSSOProof(t *testing.T) {
	e := newEnv(t, service.WithAuthMode("local"))
	id, token := e.signIn(t, "sso", "member")
	linkSSO(t, e, id, "https://auth.example", "sub-1")
	if _, err := e.client.EraseMyRecord(context.Background(), as(token, &apiv1.EraseMyRecordRequest{})); err != nil {
		t.Fatalf("erase without proof under local: %v", err)
	}
}

func eraseNeedsFreshProof(t *testing.T, e env) {
	id, token := e.signIn(t, "sso", "member")
	linkSSO(t, e, id, "https://auth.example", "sub-1")
	ctx := context.Background()
	now := time.Now()
	refused := map[string]*apiv1.SsoProof{
		"absent":  nil,
		"stale":   {Issuer: "https://auth.example", Subject: "sub-1", AuthTime: timestamppb.New(now.Add(-6 * time.Minute))},
		"foreign": {Issuer: "https://auth.example", Subject: "sub-2", AuthTime: timestamppb.New(now)},
		"future":  {Issuer: "https://auth.example", Subject: "sub-1", AuthTime: timestamppb.New(now.Add(2 * time.Minute))},
	}
	for name, proof := range refused {
		_, err := e.client.EraseMyRecord(ctx, as(token, &apiv1.EraseMyRecordRequest{SsoProof: proof}))
		if connect.CodeOf(err) != connect.CodeFailedPrecondition {
			t.Errorf("%s proof: %v, want failed_precondition", name, err)
		}
	}
	fresh := &apiv1.SsoProof{Issuer: "https://auth.example", Subject: "sub-1", AuthTime: timestamppb.New(now.Add(-time.Minute))}
	if _, err := e.client.EraseMyRecord(ctx, as(token, &apiv1.EraseMyRecordRequest{SsoProof: fresh})); err != nil {
		t.Fatalf("fresh proof: %v", err)
	}
}

func TestEraseDisabledUserRecord(t *testing.T) {
	e := newEnv(t)
	_, admin := e.signIn(t, "adm", "admin")
	enabledID, _ := e.signIn(t, "on", "member")
	goneID, gone := e.signIn(t, "off", "member")
	ctx := context.Background()
	populate(t, e, gone)
	if _, err := e.db.Writer().Exec(`UPDATE users SET disabled = 1 WHERE id = ?`, goneID); err != nil {
		t.Fatal(err)
	}
	erase := func(token, id string) error {
		_, err := e.client.EraseDisabledUserRecord(ctx, as(token, &apiv1.EraseDisabledUserRecordRequest{UserId: id}))
		return err
	}
	if err := erase(admin, enabledID); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Fatalf("enabled person: %v, want failed_precondition", err)
	}
	if err := erase(admin, goneID); err != nil {
		t.Fatalf("disabled person: %v", err)
	}
	for table, n := range rowsOf(t, e, goneID) {
		if n != 0 {
			t.Errorf("%s still holds %d rows of the disabled person", table, n)
		}
	}
	if err := erase(admin, "no-such-user"); err != nil {
		t.Fatalf("unknown id: %v, want the same empty success", err)
	}
	_, member := e.signIn(t, "mem", "member")
	if err := erase(member, goneID); connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Fatalf("member: %v, want permission_denied", err)
	}
}
