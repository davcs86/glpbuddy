package service_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

func grams(g int64) *apiv1.MassInput {
	return &apiv1.MassInput{Value: &apiv1.MassInput_Grams{Grams: g}}
}

func centiPounds(c int64) *apiv1.MassInput {
	return &apiv1.MassInput{Value: &apiv1.MassInput_CentiPounds{CentiPounds: c}}
}

func weighed(at time.Time, m *apiv1.MassInput) *apiv1.WeightFields {
	return &apiv1.WeightFields{MeasuredAt: timestamppb.New(at), Weight: m}
}

func logWeight(t *testing.T, e env, tk string, f *apiv1.WeightFields) *apiv1.Weight {
	t.Helper()
	res, err := e.client.LogWeight(context.Background(), as(tk, &apiv1.LogWeightRequest{Weight: f}))
	if err != nil {
		t.Fatalf("log weight: %v", err)
	}
	return res.Msg.GetWeight()
}

func series(t *testing.T, e env, tk string, r apiv1.WeightRange, medID string) *apiv1.GetWeightSeriesResponse {
	t.Helper()
	res, err := e.client.GetWeightSeries(context.Background(), as(tk, &apiv1.GetWeightSeriesRequest{Range: r, MedicationId: medID}))
	if err != nil {
		t.Fatalf("weight series: %v", err)
	}
	return res.Msg
}

func mass(m *apiv1.Mass) [2]int64 { return [2]int64{m.GetGrams(), m.GetCentiPounds()} }

// weightEnv is scheduleEnv with a profile in zone.
func weightEnv(t *testing.T, now time.Time, zone string) (env, *clock, string) {
	t.Helper()
	e, c, tk := scheduleEnv(t, now)
	if _, err := e.client.CreateProfile(context.Background(), as(tk, &apiv1.CreateProfileRequest{Settings: settings(zone)})); err != nil {
		t.Fatal(err)
	}
	return e, c, tk
}

func setBody(t *testing.T, e env, tk string, height *apiv1.LengthInput, goal *apiv1.MassInput) *apiv1.Profile {
	t.Helper()
	s := settings("UTC")
	s.Height, s.GoalWeight = height, goal
	res, err := e.client.UpdateProfile(context.Background(), as(tk, &apiv1.UpdateProfileRequest{Settings: s}))
	if err != nil {
		t.Fatalf("update profile: %v", err)
	}
	return res.Msg.GetProfile()
}

func mm(v int64) *apiv1.LengthInput {
	return &apiv1.LengthInput{Value: &apiv1.LengthInput_Millimetres{Millimetres: v}}
}

func TestWeightRoundTrip(t *testing.T) {
	e, _, tk := weightEnv(t, utc("2026-03-16 12:00"), "UTC")
	ctx := context.Background()
	first := logWeight(t, e, tk, weighed(utc("2026-03-15 08:00"), grams(80000)))
	if mass(first.GetWeight()) != [2]int64{80000, 17637} || !first.GetMeasuredAt().AsTime().Equal(utc("2026-03-15 08:00")) {
		t.Fatalf("weight %v, want 80 kg with 176.37 lb", first)
	}
	second := logWeight(t, e, tk, weighed(utc("2026-03-16 08:00"), centiPounds(17640)))
	if mass(second.GetWeight()) != [2]int64{80014, 17640} {
		t.Fatalf("weight %v, want 176.40 lb with 80014 g", second)
	}
	got, err := e.client.GetWeight(ctx, as(tk, &apiv1.GetWeightRequest{Id: first.GetId()}))
	if err != nil || mass(got.Msg.GetWeight().GetWeight()) != [2]int64{80000, 17637} {
		t.Fatalf("get %v, %v", got, err)
	}
	upd := weighed(utc("2026-03-15 09:00"), centiPounds(17000))
	upd.Note = "after a run"
	res, err := e.client.UpdateWeight(ctx, as(tk, &apiv1.UpdateWeightRequest{Id: first.GetId(), Weight: upd}))
	if err != nil || mass(res.Msg.GetWeight().GetWeight()) != [2]int64{77111, 17000} || res.Msg.GetWeight().GetNote() != "after a run" {
		t.Fatalf("update %v, %v; want 170 lb with 77111 g and the note", res, err)
	}
	var ids []string
	token := ""
	for {
		page, err := e.client.ListWeights(ctx, as(tk, &apiv1.ListWeightsRequest{PageSize: 1, PageToken: token}))
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range page.Msg.GetWeights() {
			ids = append(ids, w.GetId())
		}
		if token = page.Msg.GetNextPageToken(); token == "" {
			break
		}
	}
	if !slices.Equal(ids, []string{second.GetId(), first.GetId()}) {
		t.Fatalf("list %v, want newest first", ids)
	}
	if _, err := e.client.DeleteWeight(ctx, as(tk, &apiv1.DeleteWeightRequest{Id: second.GetId()})); err != nil {
		t.Fatal(err)
	}
	_, err = e.client.GetWeight(ctx, as(tk, &apiv1.GetWeightRequest{Id: second.GetId()}))
	wantCode(t, "a deleted weight", err, connect.CodeNotFound)
	for name, f := range map[string]*apiv1.WeightFields{
		"19.999 kg":        weighed(utc("2026-03-15 08:00"), grams(19999)),
		"500.001 kg":       weighed(utc("2026-03-15 08:00"), grams(500001)),
		"44.09 lb":         weighed(utc("2026-03-15 08:00"), centiPounds(4409)),
		"two days ahead":   weighed(time.Now().Add(48*time.Hour), grams(80000)),
		"no value":         weighed(utc("2026-03-15 08:00"), &apiv1.MassInput{}),
		"no weight at all": {MeasuredAt: timestamppb.New(utc("2026-03-15 08:00"))},
	} {
		_, err := e.client.LogWeight(ctx, as(tk, &apiv1.LogWeightRequest{Weight: f}))
		wantCode(t, name, err, connect.CodeInvalidArgument)
	}
}

func TestProfileBody(t *testing.T) {
	e, _, tk := weightEnv(t, utc("2026-03-16 12:00"), "UTC")
	p := setBody(t, e, tk, mm(1705), grams(80000))
	if p.GetHeight().GetMillimetres() != 1705 || p.GetHeight().GetCentiInches() != 6713 || mass(p.GetGoalWeight()) != [2]int64{80000, 17637} {
		t.Fatalf("profile %v, want 170.5 cm and 80 kg both ways", p)
	}
	inches := &apiv1.LengthInput{Value: &apiv1.LengthInput_CentiInches{CentiInches: 7000}}
	setBody(t, e, tk, inches, centiPounds(17640))
	got, err := e.client.GetProfile(context.Background(), as(tk, &apiv1.GetProfileRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	if p := got.Msg.GetProfile(); p.GetHeight().GetMillimetres() != 1778 || p.GetHeight().GetCentiInches() != 7000 || mass(p.GetGoalWeight()) != [2]int64{80014, 17640} {
		t.Fatalf("profile %v, want 70 in and 176.40 lb both ways", p)
	}
	if p := setBody(t, e, tk, nil, nil); p.GetHeight() != nil || p.GetGoalWeight() != nil {
		t.Fatalf("profile %v, want height and goal cleared", p)
	}
	s := settings("UTC")
	s.Height = mm(2730)
	_, err = e.client.UpdateProfile(context.Background(), as(tk, &apiv1.UpdateProfileRequest{Settings: s}))
	wantCode(t, "a height of 2.73 m", err, connect.CodeInvalidArgument)
}

// dailyWeights logs a weight at 08:00 UTC on each of n days ending on last, dropping by step grams a day.
func dailyWeights(t *testing.T, e env, tk string, last time.Time, n int, start, step int64) {
	t.Helper()
	for i := range n {
		logWeight(t, e, tk, weighed(last.AddDate(0, 0, i-n+1), grams(start-step*int64(i))))
	}
}

func TestWeightSeriesPastGoal(t *testing.T) {
	e, c, tk := weightEnv(t, utc("2026-03-16 12:00"), "UTC")
	at := c.now().Add(-7 * 24 * time.Hour)
	check := func(g int64, want apiv1.BandPosition, dist int64) {
		t.Helper()
		at = at.Add(24 * time.Hour)
		logWeight(t, e, tk, weighed(at, grams(g)))
		s := series(t, e, tk, apiv1.WeightRange_WEIGHT_RANGE_WEEK, "")
		if s.GetPastGoal() != want || s.GetGoalDistance().GetGrams() != dist {
			t.Fatalf("at %d g: past goal %v by %v, want %v by %d", g, s.GetPastGoal(), s.GetGoalDistance(), want, dist)
		}
	}
	const none, above, below = apiv1.BandPosition_BAND_POSITION_UNSPECIFIED, apiv1.BandPosition_BAND_POSITION_ABOVE, apiv1.BandPosition_BAND_POSITION_BELOW
	setBody(t, e, tk, nil, grams(80000))
	check(82000, none, 2000)
	check(80000, none, 0)
	check(79600, below, 400)
	check(80500, none, 500)
	setBody(t, e, tk, nil, grams(85000))
	check(84000, none, 1000)
	check(85300, above, 300)
}

func TestWeightSeries(t *testing.T) {
	e, _, tk := weightEnv(t, utc("2026-03-16 12:00"), "UTC")
	dailyWeights(t, e, tk, utc("2026-03-16 08:00"), 7, 80000, 200)
	s := series(t, e, tk, apiv1.WeightRange_WEIGHT_RANGE_WEEK, "")
	if s.GetFromDate() != "2026-03-10" || s.GetToDate() != "2026-03-16" || len(s.GetDays()) != 7 {
		t.Fatalf("series %s..%s with %d days, want the week ending today", s.GetFromDate(), s.GetToDate(), len(s.GetDays()))
	}
	var trends []int64
	for _, d := range s.GetDays() {
		trends = append(trends, d.GetTrend().GetGrams())
	}
	if !slices.Equal(trends, []int64{80000, 79900, 79800, 79700, 79600, 79500, 79400}) || s.GetDays()[6].GetDate() != "2026-03-16" ||
		mass(s.GetDays()[6].GetWeight()) != [2]int64{78800, 17372} {
		t.Fatalf("days %v, want the trend of the daily values", s.GetDays())
	}
	if mass(s.GetChange()) != [2]int64{-600, -132} || s.GetChangePerWeek().GetGrams() != -700 {
		t.Fatalf("change %v, per week %v; want -600 g and -700 g", s.GetChange(), s.GetChangePerWeek())
	}
	if s.GetGoal() != nil || s.GetGoalDistance() != nil || s.GetBmiTenths() != 0 {
		t.Fatalf("goal %v, distance %v, bmi %v; want none without a goal or a height", s.GetGoal(), s.GetGoalDistance(), s.GetBmiTenths())
	}
	setBody(t, e, tk, mm(1750), grams(75000))
	s = series(t, e, tk, apiv1.WeightRange_WEIGHT_RANGE_WEEK, "")
	if mass(s.GetGoal()) != [2]int64{75000, 16535} || mass(s.GetGoalDistance()) != [2]int64{3800, 838} || s.GetBmiTenths() != 257 {
		t.Fatalf("goal %v, distance %v, bmi %v; want 75 kg, 3.8 kg away, 25.7", s.GetGoal(), s.GetGoalDistance(), s.GetBmiTenths())
	}
	if m := series(t, e, tk, apiv1.WeightRange_WEIGHT_RANGE_MONTH, ""); m.GetFromDate() != "2026-02-15" || len(m.GetDays()) != 7 {
		t.Fatalf("month from %s with %d days, want from 2026-02-15", m.GetFromDate(), len(m.GetDays()))
	}
	_, other := e.signIn(t, "one", "member")
	logWeight(t, e, other, weighed(utc("2026-03-14 08:00"), grams(70000)))
	one := series(t, e, other, apiv1.WeightRange_WEIGHT_RANGE_WEEK, "")
	if len(one.GetDays()) != 1 || one.GetChange() != nil || one.GetChangePerWeek() != nil {
		t.Fatalf("one entry: %v, want one day and no change", one)
	}
}

func TestWeightSeriesColoursByDose(t *testing.T) {
	e, _, tk := weightEnv(t, utc("2026-03-16 12:00"), "UTC")
	ctx := context.Background()
	shot := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	own := addMed(t, e, tk, customMed("Mine", apiv1.Route_ROUTE_ORAL, "mg"))
	logDose(t, e, tk, doseAt(own.GetId(), utc("2026-03-01 09:00"), 2000, 0))
	logDose(t, e, tk, doseAt(shot.GetId(), utc("2026-03-05 09:00"), 250, 0))
	logDose(t, e, tk, doseAt(shot.GetId(), utc("2026-03-12 09:00"), 500, 0))
	dailyWeights(t, e, tk, utc("2026-03-16 08:00"), 7, 80000, 200)
	def := series(t, e, tk, apiv1.WeightRange_WEIGHT_RANGE_WEEK, "")
	if def.GetMedicationId() != own.GetId() || def.GetDays()[0].GetDoseAmountMinor() != 2000 || len(def.GetDoseChanges()) != 0 {
		t.Fatalf("default %v, want the medication with the earliest first dose", def)
	}
	s := series(t, e, tk, apiv1.WeightRange_WEIGHT_RANGE_WEEK, shot.GetId())
	var doses []int64
	for _, d := range s.GetDays() {
		doses = append(doses, d.GetDoseAmountMinor())
	}
	if s.GetMedicationId() != shot.GetId() || s.GetUnit() != "mg" || !slices.Equal(doses, []int64{250, 250, 500, 500, 500, 500, 500}) {
		t.Fatalf("by Ozempic: %v %v, want 250 then 500 from the 12th", s.GetMedicationId(), doses)
	}
	if c := s.GetDoseChanges(); len(c) != 1 || c[0].GetDate() != "2026-03-12" || c[0].GetAmountMinor() != 500 {
		t.Fatalf("changes %v, want 500 on the 12th", c)
	}
	if _, err := e.client.ArchiveMedication(ctx, as(tk, &apiv1.ArchiveMedicationRequest{Id: own.GetId()})); err != nil {
		t.Fatal(err)
	}
	if got := series(t, e, tk, apiv1.WeightRange_WEIGHT_RANGE_WEEK, ""); got.GetMedicationId() != shot.GetId() {
		t.Fatalf("default %v after archiving, want the remaining active medication", got.GetMedicationId())
	}
	_, none := e.signIn(t, "none", "member")
	logWeight(t, e, none, weighed(utc("2026-03-16 08:00"), grams(70000)))
	if got := series(t, e, none, apiv1.WeightRange_WEIGHT_RANGE_WEEK, ""); got.GetMedicationId() != "" || got.GetDays()[0].GetDoseAmountMinor() != 0 {
		t.Fatalf("no medication: %v, want no colouring", got)
	}
}

func TestWeightSeriesSinceTheStart(t *testing.T) {
	e, _, tk := weightEnv(t, utc("2026-03-16 12:00"), "UTC")
	since := apiv1.WeightRange_WEIGHT_RANGE_SINCE_START
	if s := series(t, e, tk, since, ""); s.GetFromDate() != "2026-03-16" || s.GetToDate() != "2026-03-16" || len(s.GetDays()) != 0 {
		t.Fatalf("nothing yet: %v, want today alone", s)
	}
	logWeight(t, e, tk, weighed(utc("2026-03-01 08:00"), grams(80000)))
	if s := series(t, e, tk, since, ""); s.GetFromDate() != "2026-03-01" {
		t.Fatalf("from %s, want the first weight's day", s.GetFromDate())
	}
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	logDose(t, e, tk, doseAt(med.GetId(), utc("2026-03-05 09:00"), 250, 0))
	if s := series(t, e, tk, since, ""); s.GetFromDate() != "2026-03-05" || len(s.GetDays()) != 0 {
		t.Fatalf("from %s, want the first dose's day", s.GetFromDate())
	}
}

func TestHomeWeight(t *testing.T) {
	e, _, tk := weightEnv(t, utc("2026-03-16 12:00"), "UTC")
	if w := home(t, e, tk).GetWeight(); w != nil {
		t.Fatalf("home weight %v, want none", w)
	}
	only := logWeight(t, e, tk, weighed(utc("2026-02-01 08:00"), grams(90000)))
	if w := home(t, e, tk).GetWeight(); w.GetLatest().GetId() != only.GetId() || w.GetChangeSinceStart() != nil || w.GetChangeLast_30Days() != nil {
		t.Fatalf("home weight %v, want the one weight and no change", w)
	}
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	logDose(t, e, tk, doseAt(med.GetId(), utc("2026-03-05 09:00"), 250, 0))
	for _, w := range []struct {
		at string
		g  int64
	}{{"2026-03-04 08:00", 88000}, {"2026-03-05 20:00", 87500}, {"2026-03-10 08:00", 86000}, {"2026-03-16 08:00", 85000}} {
		logWeight(t, e, tk, weighed(utc(w.at), grams(w.g)))
	}
	w := home(t, e, tk).GetWeight()
	if mass(w.GetLatest().GetWeight()) != [2]int64{85000, 18739} || w.GetChangeSinceStart().GetGrams() != -2500 || w.GetChangeLast_30Days().GetGrams() != -5000 {
		t.Fatalf("home weight %v, want 85 kg, -2.5 kg since the start's 87.5, -5 kg since 1 February", w)
	}
}

func TestTimelineMergesWeights(t *testing.T) {
	e, _, tk := weightEnv(t, utc("2026-03-16 12:00"), "UTC")
	ctx := context.Background()
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	t0 := utc("2026-03-16 06:00")
	d0 := logDose(t, e, tk, doseAt(med.GetId(), t0, 250, 0)).GetId()
	w1 := logWeight(t, e, tk, weighed(t0.Add(time.Hour), grams(80000))).GetId()
	d2 := logDose(t, e, tk, doseAt(med.GetId(), t0.Add(2*time.Hour), 250, 0)).GetId()
	w3 := logWeight(t, e, tk, weighed(t0.Add(3*time.Hour), grams(79000))).GetId()
	ids := func(types ...apiv1.EntryType) []string {
		var out []string
		token := ""
		for {
			res, err := e.client.GetTimeline(ctx, as(tk, &apiv1.GetTimelineRequest{Types: types, PageSize: 3, PageToken: token}))
			if err != nil {
				t.Fatal(err)
			}
			for _, entry := range res.Msg.GetEntries() {
				out = append(out, entry.GetDose().GetId()+entry.GetWeight().GetId())
			}
			if token = res.Msg.GetNextPageToken(); token == "" {
				return out
			}
		}
	}
	if got := ids(); !slices.Equal(got, []string{w3, d2, w1, d0}) {
		t.Fatalf("timeline %v, want weights and doses newest first", got)
	}
	if got := ids(apiv1.EntryType_ENTRY_TYPE_WEIGHT); !slices.Equal(got, []string{w3, w1}) {
		t.Fatalf("weights only %v", got)
	}
	if got := ids(apiv1.EntryType_ENTRY_TYPE_DOSE); !slices.Equal(got, []string{d2, d0}) {
		t.Fatalf("doses only %v", got)
	}
	if latest := home(t, e, tk).GetLatest(); len(latest) != 4 || latest[0].GetWeight().GetId() != w3 {
		t.Fatalf("home's latest %v, want the weight first", latest)
	}
}

func TestWeightSeriesUsesTheProfileZone(t *testing.T) {
	e, _, tk := weightEnv(t, utc("2026-03-03 12:00"), "Europe/Madrid")
	a := logWeight(t, e, tk, weighed(utc("2026-03-02 21:30"), grams(80000)))
	b := logWeight(t, e, tk, weighed(utc("2026-03-02 22:10"), grams(79500)))
	c := logWeight(t, e, tk, weighed(utc("2026-03-02 23:30"), grams(79000)))
	s := series(t, e, tk, apiv1.WeightRange_WEIGHT_RANGE_WEEK, "")
	if len(s.GetDays()) != 2 || s.GetDays()[0].GetDate() != "2026-03-02" || s.GetDays()[0].GetWeight().GetGrams() != 79500 ||
		s.GetDays()[1].GetDate() != "2026-03-03" || s.GetDays()[1].GetWeight().GetGrams() != 79000 {
		t.Fatalf("days %v, want Madrid's 2nd (%s's 79.5) and 3rd (%s); not %s", s.GetDays(), b.GetId(), c.GetId(), a.GetId())
	}
}

func TestWeightKeepsTheTypedValue(t *testing.T) {
	e, _, tk := weightEnv(t, utc("2026-03-16 12:00"), "UTC")
	ctx := context.Background()
	w := logWeight(t, e, tk, weighed(utc("2026-03-16 08:00"), centiPounds(17640)))
	for _, unit := range []apiv1.WeightUnit{apiv1.WeightUnit_WEIGHT_UNIT_LB, apiv1.WeightUnit_WEIGHT_UNIT_ST_LB, apiv1.WeightUnit_WEIGHT_UNIT_KG} {
		s := settings("UTC")
		s.WeightUnit = unit
		if _, err := e.client.UpdateProfile(ctx, as(tk, &apiv1.UpdateProfileRequest{Settings: s})); err != nil {
			t.Fatal(err)
		}
		got, err := e.client.GetWeight(ctx, as(tk, &apiv1.GetWeightRequest{Id: w.GetId()}))
		if err != nil || mass(got.Msg.GetWeight().GetWeight()) != [2]int64{80014, 17640} {
			t.Fatalf("after %v: %v, %v; want 176.40 lb as typed", unit, got, err)
		}
	}
	var typed string
	var g, c int64
	if err := e.db.Reader().QueryRow(`SELECT typed_unit, grams, centi_pounds FROM weights`).Scan(&typed, &g, &c); err != nil {
		t.Fatal(err)
	}
	if typed != "lb" || g != 80014 || c != 17640 {
		t.Fatalf("stored %s %d %d, want lb, 80014, 17640", typed, g, c)
	}
}

func TestProfileBodyColumnsComeTogether(t *testing.T) {
	e, _, _ := weightEnv(t, utc("2026-03-16 12:00"), "UTC")
	refused := map[string]string{
		"a height without its unit":    `height_mm = 1700, height_centi_inches = 6693`,
		"a height without inches":      `height_mm = 1700, height_typed = 'cm'`,
		"a height without millimetres": `height_centi_inches = 6693, height_typed = 'cm'`,
		"a goal without its unit":      `goal_grams = 80000, goal_centi_pounds = 17637`,
		"a goal without pounds":        `goal_grams = 80000, goal_typed = 'kg'`,
		"a goal without grams":         `goal_centi_pounds = 17637, goal_typed = 'kg'`,
		"inches alone":                 `height_centi_inches = 6693`,
		"pounds alone":                 `goal_centi_pounds = 17637`,
	}
	for name, set := range refused {
		if _, err := e.db.Writer().Exec(`UPDATE profiles SET height_mm = NULL, height_centi_inches = NULL, height_typed = NULL,
			goal_grams = NULL, goal_centi_pounds = NULL, goal_typed = NULL`); err != nil {
			t.Fatal(err)
		}
		if _, err := e.db.Writer().Exec(`UPDATE profiles SET ` + set); err == nil {
			t.Errorf("%s was stored", name)
		}
	}
	if _, err := e.db.Writer().Exec(`UPDATE profiles SET height_mm = 1700, height_centi_inches = 6693, height_typed = 'cm',
		goal_grams = 80000, goal_centi_pounds = 17637, goal_typed = 'kg'`); err != nil {
		t.Fatalf("a whole height and goal: %v", err)
	}
}

func TestTypedUnitsAreOnTheWire(t *testing.T) {
	e, _, tk := weightEnv(t, utc("2026-03-16 12:00"), "UTC")
	ctx := context.Background()
	lb := logWeight(t, e, tk, weighed(utc("2026-03-16 08:00"), centiPounds(17640)))
	kg := logWeight(t, e, tk, weighed(utc("2026-03-15 08:00"), grams(80000)))
	if lb.GetTypedUnit() != apiv1.WeightUnit_WEIGHT_UNIT_LB || kg.GetTypedUnit() != apiv1.WeightUnit_WEIGHT_UNIT_KG {
		t.Fatalf("typed units %v and %v, want lb and kg", lb.GetTypedUnit(), kg.GetTypedUnit())
	}
	// A note-only edit from a profile in kg re-sends the value as it was typed, in pounds.
	upd := weighed(utc("2026-03-16 08:00"), centiPounds(17640))
	upd.Note = "after breakfast"
	res, err := e.client.UpdateWeight(ctx, as(tk, &apiv1.UpdateWeightRequest{Id: lb.GetId(), Weight: upd}))
	if err != nil {
		t.Fatal(err)
	}
	if w := res.Msg.GetWeight(); mass(w.GetWeight()) != [2]int64{80014, 17640} || w.GetTypedUnit() != apiv1.WeightUnit_WEIGHT_UNIT_LB {
		t.Fatalf("after a note-only edit %v, want 176.40 lb as typed", w)
	}
	list, err := e.client.ListWeights(ctx, as(tk, &apiv1.ListWeightsRequest{}))
	if err != nil || list.Msg.GetWeights()[0].GetTypedUnit() != apiv1.WeightUnit_WEIGHT_UNIT_LB {
		t.Fatalf("list %v, %v; want the typed unit", list, err)
	}
	p := setBody(t, e, tk, mm(1705), centiPounds(17640))
	if p.GetHeightTypedUnit() != apiv1.HeightUnit_HEIGHT_UNIT_CM || p.GetGoalTypedUnit() != apiv1.WeightUnit_WEIGHT_UNIT_LB {
		t.Fatalf("profile typed units %v and %v, want cm and lb", p.GetHeightTypedUnit(), p.GetGoalTypedUnit())
	}
	inches := &apiv1.LengthInput{Value: &apiv1.LengthInput_CentiInches{CentiInches: 6891}}
	if p := setBody(t, e, tk, inches, grams(75000)); p.GetHeightTypedUnit() != apiv1.HeightUnit_HEIGHT_UNIT_FT_IN || p.GetGoalTypedUnit() != apiv1.WeightUnit_WEIGHT_UNIT_KG {
		t.Fatalf("profile typed units %v and %v, want ft and in, and kg", p.GetHeightTypedUnit(), p.GetGoalTypedUnit())
	}
	if p := setBody(t, e, tk, nil, nil); p.GetHeightTypedUnit() != 0 || p.GetGoalTypedUnit() != 0 {
		t.Fatalf("profile without a height or goal: typed units %v and %v, want none", p.GetHeightTypedUnit(), p.GetGoalTypedUnit())
	}
}
