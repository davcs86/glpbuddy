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
