package service_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

func ml(v int64) *apiv1.VolumeInput {
	return &apiv1.VolumeInput{Value: &apiv1.VolumeInput_Millilitres{Millilitres: v}}
}

func floz(c int64) *apiv1.VolumeInput {
	return &apiv1.VolumeInput{Value: &apiv1.VolumeInput_CentiFluidOunces{CentiFluidOunces: c}}
}

func protein(at time.Time, g int64) *apiv1.IntakeFields {
	return &apiv1.IntakeFields{At: timestamppb.New(at), Amount: &apiv1.IntakeFields_ProteinGrams{ProteinGrams: g}}
}

func calories(at time.Time, kcal int64) *apiv1.IntakeFields {
	return &apiv1.IntakeFields{At: timestamppb.New(at), Amount: &apiv1.IntakeFields_CaloriesKcal{CaloriesKcal: kcal}}
}

func water(at time.Time, v *apiv1.VolumeInput) *apiv1.IntakeFields {
	return &apiv1.IntakeFields{At: timestamppb.New(at), Amount: &apiv1.IntakeFields_Water{Water: v}}
}

func logIntake(t *testing.T, e env, tk string, f *apiv1.IntakeFields) *apiv1.Intake {
	t.Helper()
	res, err := e.client.LogIntake(context.Background(), as(tk, &apiv1.LogIntakeRequest{Intake: f}))
	if err != nil {
		t.Fatalf("log intake: %v", err)
	}
	return res.Msg.GetIntake()
}

func getIntake(t *testing.T, e env, tk, id string) *apiv1.Intake {
	t.Helper()
	res, err := e.client.GetIntake(context.Background(), as(tk, &apiv1.GetIntakeRequest{Id: id}))
	if err != nil {
		t.Fatalf("get intake: %v", err)
	}
	return res.Msg.GetIntake()
}

func vol(v *apiv1.Volume) [2]int64 { return [2]int64{v.GetMillilitres(), v.GetCentiFluidOunces()} }

var intakeNow = utc("2026-12-16 12:00")

func TestIntakeRoundTrip(t *testing.T) {
	e, _, tk := weightEnv(t, intakeNow, "UTC")
	ctx := context.Background()
	at := intakeNow.Add(-2 * time.Hour)
	p := protein(at, 30)
	p.Note = "after lunch"
	pro := logIntake(t, e, tk, p)
	cal := logIntake(t, e, tk, calories(at, 450))
	w250 := logIntake(t, e, tk, water(at, ml(250)))
	w800 := logIntake(t, e, tk, water(at, floz(800)))
	if got := getIntake(t, e, tk, pro.GetId()); got.GetProteinGrams() != 30 || got.GetNote() != "after lunch" ||
		!got.GetAt().AsTime().Equal(at) || got.GetWaterTypedUnit() != apiv1.WaterUnit_WATER_UNIT_UNSPECIFIED {
		t.Fatalf("protein %v, want 30 g after lunch at %v", got, at)
	}
	if got := getIntake(t, e, tk, cal.GetId()); got.GetCaloriesKcal() != 450 || got.GetWater() != nil {
		t.Fatalf("calories %v, want 450 kcal", got)
	}
	if got := getIntake(t, e, tk, w250.GetId()); vol(got.GetWater()) != [2]int64{250, 845} || got.GetWaterTypedUnit() != apiv1.WaterUnit_WATER_UNIT_ML {
		t.Fatalf("water %v, want 250 ml (8.45 fl oz) typed ml", got)
	}
	if got := getIntake(t, e, tk, w800.GetId()); vol(got.GetWater()) != [2]int64{237, 800} || got.GetWaterTypedUnit() != apiv1.WaterUnit_WATER_UNIT_FLOZ {
		t.Fatalf("water %v, want 8 fl oz (237 ml) typed floz", got)
	}
	later := intakeNow.Add(-time.Hour)
	res, err := e.client.UpdateIntake(ctx, as(tk, &apiv1.UpdateIntakeRequest{Id: pro.GetId(), Intake: protein(later, 35)}))
	if err != nil || res.Msg.GetIntake().GetProteinGrams() != 35 || !res.Msg.GetIntake().GetAt().AsTime().Equal(later) || res.Msg.GetIntake().GetNote() != "" {
		t.Fatalf("update protein: %v, %v", res, err)
	}
	res, err = e.client.UpdateIntake(ctx, as(tk, &apiv1.UpdateIntakeRequest{Id: w250.GetId(), Intake: calories(at, 120)}))
	if err != nil || res.Msg.GetIntake().GetCaloriesKcal() != 120 {
		t.Fatalf("update water to calories: %v, %v", res, err)
	}
	if got := getIntake(t, e, tk, w250.GetId()); got.GetCaloriesKcal() != 120 || got.GetWater() != nil || got.GetWaterTypedUnit() != apiv1.WaterUnit_WATER_UNIT_UNSPECIFIED {
		t.Fatalf("changed kind %v, want calories 120 and no water", got)
	}
	// And back: calories to water writes the water columns.
	if _, err := e.client.UpdateIntake(ctx, as(tk, &apiv1.UpdateIntakeRequest{Id: w250.GetId(), Intake: water(at, floz(1600))})); err != nil {
		t.Fatal(err)
	}
	if got := getIntake(t, e, tk, w250.GetId()); vol(got.GetWater()) != [2]int64{473, 1600} || got.GetCaloriesKcal() != 0 {
		t.Fatalf("changed kind back %v, want water 16 fl oz", got)
	}
	if _, err := e.client.DeleteIntake(ctx, as(tk, &apiv1.DeleteIntakeRequest{Id: pro.GetId()})); err != nil {
		t.Fatal(err)
	}
	_, err = e.client.GetIntake(ctx, as(tk, &apiv1.GetIntakeRequest{Id: pro.GetId()}))
	wantCode(t, "a deleted intake", err, connect.CodeNotFound)
}

func TestIntakeRules(t *testing.T) {
	e, _, tk := weightEnv(t, intakeNow, "UTC")
	at := intakeNow.Add(-time.Hour)
	longNote := protein(at, 30)
	longNote.Note = strings.Repeat("x", 501)
	for name, f := range map[string]*apiv1.IntakeFields{
		"no amount":       {At: timestamppb.New(at)},
		"protein 0":       protein(at, 0),
		"protein 1001":    protein(at, 1001),
		"calories 20001":  calories(at, 20001),
		"water 0 ml":      water(at, ml(0)),
		"water 10001 ml":  water(at, ml(10001)),
		"water 0.03 oz":   water(at, floz(3)),
		"water 338.15 oz": water(at, floz(33815)),
		"two days ahead":  protein(time.Now().Add(48*time.Hour), 30),
		"1999-12-31":      protein(utc("1999-12-31 12:00"), 30),
		"501 characters":  longNote,
		"no time":         {Amount: &apiv1.IntakeFields_ProteinGrams{ProteinGrams: 30}},
		"water no value":  water(at, &apiv1.VolumeInput{}),
	} {
		_, err := e.client.LogIntake(context.Background(), as(tk, &apiv1.LogIntakeRequest{Intake: f}))
		wantCode(t, name, err, connect.CodeInvalidArgument)
	}
	for name, f := range map[string]*apiv1.IntakeFields{
		"protein 1000":     protein(at, 1000),
		"calories 20000":   calories(at, 20000),
		"water 10000 ml":   water(at, ml(10000)),
		"water 338.14 oz":  water(at, floz(33814)),
		"water 1 ml":       water(at, ml(1)),
		"water 0.04 fl oz": water(at, floz(4)),
	} {
		if _, err := e.client.LogIntake(context.Background(), as(tk, &apiv1.LogIntakeRequest{Intake: f})); err != nil {
			t.Errorf("%s: %v, want it saved", name, err)
		}
	}
}

func TestListIntakesPages(t *testing.T) {
	e, _, tk := weightEnv(t, intakeNow, "UTC")
	ctx := context.Background()
	var ids []string
	for i := range 5 {
		ids = append(ids, logIntake(t, e, tk, protein(intakeNow.Add(-time.Duration(5-i)*time.Hour), int64(10+i))).GetId())
	}
	slices.Reverse(ids) // newest first
	var got []string
	token, pages := "", 0
	for {
		res, err := e.client.ListIntakes(ctx, as(tk, &apiv1.ListIntakesRequest{PageSize: 2, PageToken: token}))
		if err != nil {
			t.Fatal(err)
		}
		pages++
		for _, in := range res.Msg.GetIntakes() {
			got = append(got, in.GetId())
		}
		if token = res.Msg.GetNextPageToken(); token == "" {
			break
		}
	}
	if pages != 3 || !slices.Equal(got, ids) {
		t.Fatalf("%d pages listing %v, want 3 pages of %v", pages, got, ids)
	}
	res, err := e.client.ListIntakes(ctx, as(tk, &apiv1.ListIntakesRequest{
		From: timestamppb.New(intakeNow.Add(-4 * time.Hour)), To: timestamppb.New(intakeNow.Add(-2 * time.Hour))}))
	if err != nil {
		t.Fatal(err)
	}
	var ranged []string
	for _, in := range res.Msg.GetIntakes() {
		ranged = append(ranged, in.GetId())
	}
	if want := []string{ids[2], ids[3]}; !slices.Equal(ranged, want) {
		t.Fatalf("range lists %v, want %v", ranged, want)
	}
}

func targetsOf(p *apiv1.Profile) []int64 {
	t := p.GetTargets()
	return []int64{t.GetProteinGrams(), t.GetCaloriesKcal(), t.GetWater().GetMillilitres(), t.GetWater().GetCentiFluidOunces(), int64(t.GetWaterTypedUnit())}
}

func TestProfileTargets(t *testing.T) {
	e := newEnv(t)
	_, tk := e.signIn(t, "pat", "member")
	ctx := context.Background()
	s := settings("UTC")
	s.Targets = &apiv1.IntakeTargetsInput{ProteinGrams: 120, CaloriesKcal: 1800, Water: ml(2000)}
	created, err := e.client.CreateProfile(ctx, as(tk, &apiv1.CreateProfileRequest{Settings: s}))
	if err != nil {
		t.Fatal(err)
	}
	ml2000 := []int64{120, 1800, 2000, 6763, int64(apiv1.WaterUnit_WATER_UNIT_ML)}
	if got := targetsOf(created.Msg.GetProfile()); !slices.Equal(got, ml2000) {
		t.Fatalf("created targets %v, want %v", got, ml2000)
	}
	read, err := e.client.GetProfile(ctx, as(tk, &apiv1.GetProfileRequest{}))
	if err != nil || !slices.Equal(targetsOf(read.Msg.GetProfile()), ml2000) {
		t.Fatalf("read targets %v, %v; want %v", read, err, ml2000)
	}
	s.Targets.Water = floz(6400)
	updated, err := e.client.UpdateProfile(ctx, as(tk, &apiv1.UpdateProfileRequest{Settings: s}))
	if want := []int64{120, 1800, 1893, 6400, int64(apiv1.WaterUnit_WATER_UNIT_FLOZ)}; err != nil || !slices.Equal(targetsOf(updated.Msg.GetProfile()), want) {
		t.Fatalf("updated targets %v, %v; want %v", updated, err, want)
	}
	read, err = e.client.GetProfile(ctx, as(tk, &apiv1.GetProfileRequest{}))
	if want := []int64{120, 1800, 1893, 6400, int64(apiv1.WaterUnit_WATER_UNIT_FLOZ)}; err != nil || !slices.Equal(targetsOf(read.Msg.GetProfile()), want) {
		t.Fatalf("read after update %v, %v; want %v", read, err, want)
	}
	// 0 is none, as unset is.
	s.Targets = &apiv1.IntakeTargetsInput{ProteinGrams: 0, CaloriesKcal: 1800}
	zero, err := e.client.UpdateProfile(ctx, as(tk, &apiv1.UpdateProfileRequest{Settings: s}))
	if want := []int64{0, 1800, 0, 0, 0}; err != nil || !slices.Equal(targetsOf(zero.Msg.GetProfile()), want) || zero.Msg.GetProfile().GetTargets().GetWater() != nil {
		t.Fatalf("targets with 0 protein and no water %v, %v; want %v", zero, err, want)
	}
	cleared, err := e.client.UpdateProfile(ctx, as(tk, &apiv1.UpdateProfileRequest{Settings: settings("UTC")}))
	if want := []int64{0, 0, 0, 0, 0}; err != nil || !slices.Equal(targetsOf(cleared.Msg.GetProfile()), want) || cleared.Msg.GetProfile().GetTargets() == nil {
		t.Fatalf("update without targets %v, %v; want none, and targets set", cleared, err)
	}
	read, err = e.client.GetProfile(ctx, as(tk, &apiv1.GetProfileRequest{}))
	if want := []int64{0, 0, 0, 0, 0}; err != nil || !slices.Equal(targetsOf(read.Msg.GetProfile()), want) {
		t.Fatalf("read after clearing %v, %v; want none", read, err)
	}
	for name, targets := range map[string]*apiv1.IntakeTargetsInput{
		"protein 1001":   {ProteinGrams: 1001},
		"calories 20001": {CaloriesKcal: 20001},
		"water 10001 ml": {Water: ml(10001)},
		"protein -1":     {ProteinGrams: -1},
	} {
		s.Targets = targets
		_, err := e.client.UpdateProfile(ctx, as(tk, &apiv1.UpdateProfileRequest{Settings: s}))
		wantCode(t, name, err, connect.CodeInvalidArgument)
	}
	_, other := e.signIn(t, "ben", "member")
	plain, err := e.client.CreateProfile(ctx, as(other, &apiv1.CreateProfileRequest{Settings: settings("UTC")}))
	if err != nil || !slices.Equal(targetsOf(plain.Msg.GetProfile()), []int64{0, 0, 0, 0, 0}) || plain.Msg.GetProfile().GetTargets() == nil {
		t.Fatalf("a profile created without targets: %v, %v; want none", plain, err)
	}
}

func TestTimelineMergesIntakes(t *testing.T) {
	e, _, tk := weightEnv(t, intakeNow, "UTC")
	ctx := context.Background()
	med := addMed(t, e, tk, customMed("Pill", apiv1.Route_ROUTE_ORAL, "mg"))
	logDose(t, e, tk, doseAt(med.GetId(), intakeNow.Add(-4*time.Hour), 250, 0))
	logWeight(t, e, tk, weighed(intakeNow.Add(-3*time.Hour), grams(80000)))
	logEffects(t, e, tk, effectAt(intakeNow.Add(-2*time.Hour), apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA))
	in := logIntake(t, e, tk, protein(intakeNow.Add(-time.Hour), 30))
	res, err := e.client.GetTimeline(ctx, as(tk, &apiv1.GetTimelineRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	es := res.Msg.GetEntries()
	if len(es) != 4 || es[0].GetIntake().GetId() != in.GetId() || es[1].GetSideEffect() == nil || es[2].GetWeight() == nil || es[3].GetDose() == nil {
		t.Fatalf("timeline %v, want the intake, the side effect, the weight, the dose", es)
	}
	only, err := e.client.GetTimeline(ctx, as(tk, &apiv1.GetTimelineRequest{Types: []apiv1.EntryType{apiv1.EntryType_ENTRY_TYPE_INTAKE}}))
	if err != nil || len(only.Msg.GetEntries()) != 1 || only.Msg.GetEntries()[0].GetIntake().GetProteinGrams() != 30 {
		t.Fatalf("intakes only: %v, %v", only, err)
	}
	noIntake, err := e.client.GetTimeline(ctx, as(tk, &apiv1.GetTimelineRequest{Types: []apiv1.EntryType{apiv1.EntryType_ENTRY_TYPE_WEIGHT}}))
	if err != nil || len(noIntake.Msg.GetEntries()) != 1 || noIntake.Msg.GetEntries()[0].GetWeight() == nil {
		t.Fatalf("weights only: %v, %v", noIntake, err)
	}
	var found bool
	for _, entry := range home(t, e, tk).GetLatest() {
		found = found || entry.GetIntake().GetId() == in.GetId()
	}
	if !found {
		t.Error("Home's latest lacks the intake")
	}
}

func TestIntakeLogsCarryNoValue(t *testing.T) {
	e, _, tk := weightEnv(t, intakeNow, "UTC")
	at := intakeNow.Add(-time.Hour)
	f := protein(at, 43)
	f.Note = "private words"
	in := logIntake(t, e, tk, f)
	g := calories(at, 87)
	g.Note = "private words"
	if _, err := e.client.UpdateIntake(context.Background(), as(tk, &apiv1.UpdateIntakeRequest{Id: in.GetId(), Intake: g})); err != nil {
		t.Fatal(err)
	}
	if _, err := e.client.DeleteIntake(context.Background(), as(tk, &apiv1.DeleteIntakeRequest{Id: in.GetId()})); err != nil {
		t.Fatal(err)
	}
	bad := protein(at, 0)
	bad.Note = "private words"
	_, err := e.client.LogIntake(context.Background(), as(tk, &apiv1.LogIntakeRequest{Intake: bad}))
	wantCode(t, "a refused log", err, connect.CodeInvalidArgument)
	logs := e.log.String()
	for _, secret := range []string{"private words"} {
		if strings.Contains(logs, secret) {
			t.Errorf("the log holds %q:\n%s", secret, logs)
		}
	}
}

func daily(t *testing.T, e env, tk, from, to string) *apiv1.GetDailyIntakeResponse {
	t.Helper()
	res, err := e.client.GetDailyIntake(context.Background(), as(tk, &apiv1.GetDailyIntakeRequest{FromDate: from, ToDate: to}))
	if err != nil {
		t.Fatalf("get daily intake %q..%q: %v", from, to, err)
	}
	return res.Msg
}

// totals is a day as date, protein, calories, millilitres, hundredths of a fl oz.
func totals(d *apiv1.DailyIntake) []any {
	return []any{d.GetDate(), d.GetProteinGrams(), d.GetCaloriesKcal(), d.GetWater().GetMillilitres(), d.GetWater().GetCentiFluidOunces()}
}

func wantDays(t *testing.T, got []*apiv1.DailyIntake, want ...[]any) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%d days, want %d: %v", len(got), len(want), got)
	}
	for i, d := range got {
		if g := totals(d); !slices.Equal(g, want[i]) {
			t.Errorf("day %d is %v, want %v", i, g, want[i])
		}
	}
}

func TestDailyIntakeTotals(t *testing.T) {
	e, _, tk := weightEnv(t, intakeNow, "UTC")
	s := settings("UTC")
	s.Targets = &apiv1.IntakeTargetsInput{ProteinGrams: 120, Water: ml(2000)}
	if _, err := e.client.UpdateProfile(context.Background(), as(tk, &apiv1.UpdateProfileRequest{Settings: s})); err != nil {
		t.Fatal(err)
	}
	at := intakeNow.Add(-2 * time.Hour)
	logIntake(t, e, tk, protein(at, 30))
	logIntake(t, e, tk, protein(at, 25))
	logIntake(t, e, tk, calories(at, 450))
	logIntake(t, e, tk, water(at, ml(250)))
	logIntake(t, e, tk, water(at, floz(800)))
	logIntake(t, e, tk, protein(at.Add(-24*time.Hour), 10))
	res := daily(t, e, tk, "2026-12-15", "2026-12-16")
	wantDays(t, res.GetDays(), []any{"2026-12-16", int64(55), int64(450), int64(487), int64(1645)},
		[]any{"2026-12-15", int64(10), int64(0), int64(0), int64(0)})
	if got := targetsOf(&apiv1.Profile{Targets: res.GetTargets()}); !slices.Equal(got, []int64{120, 0, 2000, 6763, int64(apiv1.WaterUnit_WATER_UNIT_ML)}) {
		t.Errorf("targets %v, want the profile's", got)
	}
}

func TestIntakeEditRecomputesTheOtherWaterColumn(t *testing.T) {
	e, _, tk := weightEnv(t, intakeNow, "UTC")
	at := intakeNow.Add(-time.Hour)
	w := logIntake(t, e, tk, water(at, ml(250)))
	for _, c := range []struct {
		to   *apiv1.VolumeInput
		want [2]int64
		unit apiv1.WaterUnit
	}{
		{floz(800), [2]int64{237, 800}, apiv1.WaterUnit_WATER_UNIT_FLOZ},
		{ml(500), [2]int64{500, 1691}, apiv1.WaterUnit_WATER_UNIT_ML},
	} {
		if _, err := e.client.UpdateIntake(context.Background(), as(tk, &apiv1.UpdateIntakeRequest{Id: w.GetId(), Intake: water(at, c.to)})); err != nil {
			t.Fatal(err)
		}
		if got := getIntake(t, e, tk, w.GetId()); vol(got.GetWater()) != c.want || got.GetWaterTypedUnit() != c.unit {
			t.Fatalf("water %v, want %v typed %v", got, c.want, c.unit)
		}
	}
}

func TestWaterTotalsSumEachColumn(t *testing.T) {
	e, _, tk := weightEnv(t, intakeNow, "UTC")
	at := intakeNow.Add(-time.Hour)
	logIntake(t, e, tk, water(at, floz(800)))
	logIntake(t, e, tk, water(at, floz(800)))
	wantDays(t, daily(t, e, tk, "", "").GetDays(), []any{"2026-12-16", int64(0), int64(0), int64(474), int64(1600)})
}

func TestDailyIntakeUsesTheProfileZone(t *testing.T) {
	e, _, tk := weightEnv(t, utc("2026-03-30 10:00"), "Europe/Madrid")
	for _, f := range []struct {
		at string
		g  int64
	}{{"2026-03-28 22:30", 1}, {"2026-03-29 21:59", 2}, {"2026-03-29 22:30", 4}} {
		logIntake(t, e, tk, protein(utc(f.at), f.g))
	}
	wantDays(t, daily(t, e, tk, "2026-03-28", "2026-03-30").GetDays(),
		[]any{"2026-03-30", int64(4), int64(0), int64(0), int64(0)},
		[]any{"2026-03-29", int64(2), int64(0), int64(0), int64(0)},
		[]any{"2026-03-28", int64(1), int64(0), int64(0), int64(0)})
	wantDays(t, daily(t, e, tk, "", "").GetDays(), []any{"2026-03-30", int64(4), int64(0), int64(0), int64(0)})
}

func TestDailyIntakeRangeRules(t *testing.T) {
	e, _, tk := weightEnv(t, intakeNow, "UTC")
	ctx := context.Background()
	for name, r := range map[string][2]string{
		"backwards": {"2026-12-16", "2026-12-15"}, "32 days": {"2026-11-15", "2026-12-16"}, "no such date": {"2026-02-30", "2026-03-01"},
	} {
		_, err := e.client.GetDailyIntake(ctx, as(tk, &apiv1.GetDailyIntakeRequest{FromDate: r[0], ToDate: r[1]}))
		wantCode(t, name, err, connect.CodeInvalidArgument)
		if err != nil && !strings.Contains(err.Error(), "intake_range") {
			t.Errorf("%s: %v, want intake_range", name, err)
		}
	}
	if got := len(daily(t, e, tk, "2026-11-16", "2026-12-16").GetDays()); got != 31 {
		t.Errorf("31 days read %d days", got)
	}
	_, err := e.client.GetDailyIntake(ctx, as(tk, &apiv1.GetDailyIntakeRequest{FromDate: "1999-12-31", ToDate: "2000-01-02"}))
	wantCode(t, "before 2000", err, connect.CodeInvalidArgument)

	e2 := newEnv(t)
	_, tk2 := e2.signIn(t, "pat", "member")
	res := daily(t, e2, tk2, "", "")
	if len(res.GetDays()) != 1 || res.GetTargets().GetProteinGrams() != 0 || res.GetTargets().GetWater() != nil || res.GetTargets().GetWaterTypedUnit() != apiv1.WaterUnit_WATER_UNIT_UNSPECIFIED {
		t.Errorf("no profile: %v, want today alone and no targets", res)
	}
}

func TestHomeIntake(t *testing.T) {
	e, _, tk := weightEnv(t, intakeNow, "UTC")
	ctx := context.Background()
	home := func() *apiv1.HomeIntake {
		res, err := e.client.GetHome(ctx, as(tk, &apiv1.GetHomeRequest{}))
		if err != nil {
			t.Fatal(err)
		}
		return res.Msg.GetIntake()
	}
	h := home()
	if h == nil || h.GetToday() == nil {
		t.Fatalf("home intake %v, want today set", h)
	}
	wantDays(t, []*apiv1.DailyIntake{h.GetToday()}, []any{"2026-12-16", int64(0), int64(0), int64(0), int64(0)})
	s := settings("UTC")
	s.Targets = &apiv1.IntakeTargetsInput{CaloriesKcal: 1800}
	if _, err := e.client.UpdateProfile(ctx, as(tk, &apiv1.UpdateProfileRequest{Settings: s})); err != nil {
		t.Fatal(err)
	}
	logIntake(t, e, tk, protein(intakeNow.Add(-time.Hour), 30))
	logIntake(t, e, tk, protein(intakeNow.Add(-25*time.Hour), 99))
	h = home()
	wantDays(t, []*apiv1.DailyIntake{h.GetToday()}, []any{"2026-12-16", int64(30), int64(0), int64(0), int64(0)})
	if h.GetTargets().GetCaloriesKcal() != 1800 {
		t.Errorf("targets %v, want 1800 kcal", h.GetTargets())
	}
}

func TestTimelineDayTotals(t *testing.T) {
	e, _, tk := weightEnv(t, intakeNow, "UTC")
	ctx := context.Background()
	d16, d15 := intakeNow.Add(-time.Hour), intakeNow.Add(-25*time.Hour)
	logIntake(t, e, tk, protein(d16, 30))
	logIntake(t, e, tk, protein(d16.Add(-time.Minute), 20))
	logIntake(t, e, tk, calories(d15, 500))
	logWeight(t, e, tk, weighed(intakeNow.Add(-49*time.Hour), grams(80000)))
	timeline := func(size int32, types ...apiv1.EntryType) *apiv1.GetTimelineResponse {
		res, err := e.client.GetTimeline(ctx, as(tk, &apiv1.GetTimelineRequest{Types: types, PageSize: size}))
		if err != nil {
			t.Fatal(err)
		}
		return res.Msg
	}
	both := [][]any{{"2026-12-16", int64(50), int64(0), int64(0), int64(0)}, {"2026-12-15", int64(0), int64(500), int64(0), int64(0)}}
	wantDays(t, timeline(0).GetDayTotals(), both...)
	wantDays(t, timeline(0, apiv1.EntryType_ENTRY_TYPE_INTAKE).GetDayTotals(), both...)
	if got := timeline(0, apiv1.EntryType_ENTRY_TYPE_WEIGHT).GetDayTotals(); len(got) != 0 {
		t.Errorf("weights alone carry day totals %v", got)
	}
	wantDays(t, timeline(1).GetDayTotals(), both[0])
}
