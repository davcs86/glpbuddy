package service_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"

	"github.com/davcs86/glpbuddy/api/internal/service"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

var insightsNow = utc("2026-11-02 10:00")

func insightsOf(t *testing.T, e env, tk string, req *apiv1.GetInsightsRequest) *apiv1.GetInsightsResponse {
	t.Helper()
	res, err := e.client.GetInsights(context.Background(), as(tk, req))
	if err != nil {
		t.Fatalf("get insights: %v", err)
	}
	return res.Msg
}

// daysBefore is the date n days before day.
func daysBefore(day string, n int) string {
	d, err := time.Parse(time.DateOnly, day)
	if err != nil {
		panic(err)
	}
	return d.AddDate(0, 0, -n).Format(time.DateOnly)
}

func custom(from, to string) *apiv1.GetInsightsRequest {
	return &apiv1.GetInsightsRequest{Range: apiv1.InsightsRange_INSIGHTS_RANGE_CUSTOM, FromDate: from, ToDate: to}
}

// ozempicDoses logs the doses of the periods test (12:00 in Madrid) at thigh_left and returns the medication.
func ozempicDoses(t *testing.T, e env, tk string) *apiv1.Medication {
	t.Helper()
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	for _, d := range []struct {
		day    string
		amount int64
	}{{"2026-09-03", 250}, {"2026-09-10", 250}, {"2026-09-17", 250}, {"2026-09-24", 250}, {"2026-10-01", 500},
		{"2026-10-08", 500}, {"2026-10-15", 500}, {"2026-10-22", 250}} {
		logDose(t, e, tk, doseAt(med.GetId(), utc(d.day+" 10:00"), d.amount, apiv1.Site_SITE_THIGH_LEFT))
	}
	return med
}

type period struct {
	amount     int64
	from, to   string
	doses, day int32
}

func periodsOf(r *apiv1.GetInsightsResponse) []period {
	var out []period
	for _, p := range r.GetByDose() {
		out = append(out, period{p.GetAmountMinor(), p.GetFromDate(), p.GetToDate(), p.GetDoses(), p.GetDays()})
	}
	return out
}

func TestGetInsights(t *testing.T) {
	e, _, tk := weightEnv(t, insightsNow, "Europe/Madrid")
	ctx := context.Background()
	s := settings("Europe/Madrid")
	s.Targets = &apiv1.IntakeTargetsInput{ProteinGrams: 120, CaloriesKcal: 1800, Water: ml(2000)}
	if _, err := e.client.UpdateProfile(ctx, as(tk, &apiv1.UpdateProfileRequest{Settings: s})); err != nil {
		t.Fatal(err)
	}
	med := ozempicDoses(t, e, tk)
	for _, w := range []struct {
		day   string
		grams int64
	}{{"2026-09-04", 90000}, {"2026-09-11", 89000}, {"2026-09-25", 87000}, {"2026-10-02", 86000}, {"2026-10-20", 84000}} {
		logWeight(t, e, tk, weighed(utc(w.day+" 08:00"), grams(w.grams)))
	}
	logEffects(t, e, tk, effectAt(utc("2026-09-12 10:00"), apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA))
	logIntake(t, e, tk, protein(utc("2026-09-07 08:00"), 100))
	logIntake(t, e, tk, protein(utc("2026-09-07 17:00"), 50))
	logIntake(t, e, tk, protein(utc("2026-09-09 08:00"), 120))
	logIntake(t, e, tk, water(utc("2026-09-08 08:00"), ml(500)))

	got := insightsOf(t, e, tk, custom("2026-09-01", "2026-10-31"))
	want := []period{{250, "2026-09-03", "2026-09-30", 4, 28}, {500, "2026-10-01", "2026-10-21", 3, 21}, {250, "2026-10-22", "2026-10-31", 1, 10}}
	if g := periodsOf(got); len(g) != 3 || g[0] != want[0] || g[1] != want[1] || g[2] != want[2] {
		t.Fatalf("by dose %+v, want %+v", g, want)
	}
	if got.GetFromDate() != "2026-09-01" || got.GetToDate() != "2026-10-31" || got.GetMedicationId() != med.GetId() || got.GetUnit() != "mg" {
		t.Fatalf("range %s to %s, medication %s, unit %s", got.GetFromDate(), got.GetToDate(), got.GetMedicationId(), got.GetUnit())
	}
	first := got.GetByDose()[0]
	if first.GetWeightStart().GetGrams() != 90000 || first.GetWeightEnd().GetGrams() != 87000 || first.GetChange().GetGrams() != -3000 ||
		first.GetChangePerWeek().GetGrams() != -1000 {
		t.Errorf("first period weights %v, want 90 kg to 87 kg, -3 kg, -1 kg a week", first)
	}
	second := got.GetByDose()[1]
	if second.GetWeightStart().GetGrams() != 86000 || second.GetWeightEnd().GetGrams() != 84000 || second.GetChange().GetGrams() != -2000 ||
		second.GetChangePerWeek().GetGrams() != -778 {
		t.Errorf("second period weights %v, want 86 kg to 84 kg, -2 kg, -778 g a week", second)
	}
	if third := got.GetByDose()[2]; third.GetWeightStart() != nil || third.GetWeightEnd() != nil || third.GetChange() != nil || third.GetChangePerWeek() != nil {
		t.Errorf("third period has no weight, got %v", third)
	}
	if !got.GetHasInjections() || len(got.GetBySite()) != 1 {
		t.Fatalf("has injections %v, sites %v; want true and thigh_left", got.GetHasInjections(), got.GetBySite())
	}
	site := got.GetBySite()[0]
	if site.GetSite() != apiv1.Site_SITE_THIGH_LEFT || site.GetInjections() != 8 || site.GetLastDate() != "2026-10-22" ||
		len(site.GetSideEffects()) != 1 || site.GetSideEffects()[0].GetEffect().GetBuiltin() != apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA ||
		site.GetSideEffects()[0].GetCount() != 1 {
		t.Errorf("site %v, want thigh_left, 8 injections, last 2026-10-22, nausea 1", site)
	}
	if m := got.GetSideEffectsByMonth(); len(m) != 1 || m[0].GetMonth() != "2026-09" || len(m[0].GetCounts()) != 1 || m[0].GetCounts()[0].GetCount() != 1 {
		t.Errorf("side effects by month %v, want 2026-09 nausea 1", m)
	}
	weeks := got.GetIntakeByWeek()
	if len(weeks) != 1 || weeks[0].GetWeekStart() != "2026-09-07" || weeks[0].GetProteinGrams() != 135 || weeks[0].GetCaloriesKcal() != 0 ||
		weeks[0].GetWater().GetMillilitres() != 500 {
		t.Errorf("intake by week %v, want 2026-09-07 with protein 135 and water 500 ml", weeks)
	}
	if tg := got.GetTargets(); tg.GetProteinGrams() != 120 || tg.GetCaloriesKcal() != 1800 || tg.GetWater().GetMillilitres() != 2000 {
		t.Errorf("targets %v, want the profile's", tg)
	}
}

func TestGetInsightsRanges(t *testing.T) {
	e, _, tk := weightEnv(t, insightsNow, "Europe/Madrid")
	for name, r := range map[apiv1.InsightsRange]string{apiv1.InsightsRange_INSIGHTS_RANGE_THREE_MONTHS: "2026-08-04",
		apiv1.InsightsRange_INSIGHTS_RANGE_SIX_MONTHS: "2026-05-05", apiv1.InsightsRange_INSIGHTS_RANGE_SINCE_START: "2026-11-02"} {
		if got := insightsOf(t, e, tk, &apiv1.GetInsightsRequest{Range: name}); got.GetFromDate() != r || got.GetToDate() != "2026-11-02" {
			t.Errorf("%v with neither dose nor weight: %s to %s, want %s to 2026-11-02", name, got.GetFromDate(), got.GetToDate(), r)
		}
	}
	ozempicDoses(t, e, tk)
	if got := insightsOf(t, e, tk, &apiv1.GetInsightsRequest{Range: apiv1.InsightsRange_INSIGHTS_RANGE_SINCE_START}); got.GetFromDate() != "2026-09-03" {
		t.Errorf("since the start from %s, want the first dose's local day 2026-09-03", got.GetFromDate())
	}
	ctx := context.Background()
	for name, r := range map[string][2]string{"one date": {"2026-09-01", ""}, "other date": {"", "2026-09-01"}, "no date": {"", ""},
		"not a day": {"2026-02-30", "2026-03-01"}, "from after to": {"2026-09-02", "2026-09-01"},
		"3661 days": {daysBefore("2026-11-02", 3660), "2026-11-02"}} {
		_, err := e.client.GetInsights(ctx, as(tk, custom(r[0], r[1])))
		wantRefusal(t, name, err, "insights_range")
	}
	if got := insightsOf(t, e, tk, custom(daysBefore("2026-11-02", 3659), "2026-11-02")); got.GetFromDate() != daysBefore("2026-11-02", 3659) {
		t.Errorf("3660 days from %s, want them accepted", got.GetFromDate())
	}
	if got := insightsOf(t, e, tk, custom("2026-09-05", "2026-09-05")); got.GetFromDate() != "2026-09-05" || got.GetToDate() != "2026-09-05" {
		t.Errorf("one day %s to %s", got.GetFromDate(), got.GetToDate())
	}
}

func TestInsightsPeriodsStopAtToday(t *testing.T) {
	e, _, tk := weightEnv(t, insightsNow, "Europe/Madrid")
	ozempicDoses(t, e, tk)
	got := insightsOf(t, e, tk, custom("2026-09-01", "2027-03-31"))
	p := periodsOf(got)
	last := p[len(p)-1]
	if got.GetToDate() != "2027-03-31" || last.to != "2026-11-02" || last.day != 12 {
		t.Errorf("to %s, last period %+v, want the requested 2027-03-31 and a last period ending today after 12 days", got.GetToDate(), last)
	}
}

func TestInsightsMedicationChoice(t *testing.T) {
	e, _, tk := weightEnv(t, insightsNow, "Europe/Madrid")
	ctx := context.Background()
	ozempic := ozempicDoses(t, e, tk)
	pill := addMed(t, e, tk, customMed("Orforglipron", apiv1.Route_ROUTE_ORAL, "mg"))
	logDose(t, e, tk, doseAt(pill.GetId(), utc("2026-09-10 10:00"), 100, 0))
	logDose(t, e, tk, doseAt(pill.GetId(), utc("2026-09-20 10:00"), 100, 0))
	r := custom("2026-09-01", "2026-10-31")
	if got := insightsOf(t, e, tk, r); got.GetMedicationId() != ozempic.GetId() {
		t.Errorf("default medication %s, want the one with the earlier first dose", got.GetMedicationId())
	}
	r.MedicationId = pill.GetId()
	got := insightsOf(t, e, tk, r)
	if p := periodsOf(got); len(p) != 1 || p[0] != (period{100, "2026-09-10", "2026-10-31", 2, 52}) || got.GetUnit() != "mg" || got.GetHasInjections() != true {
		t.Errorf("pill periods %+v, unit %s", p, got.GetUnit())
	}
	if _, err := e.client.ArchiveMedication(ctx, as(tk, &apiv1.ArchiveMedicationRequest{Id: pill.GetId()})); err != nil {
		t.Fatal(err)
	}
	if p := periodsOf(insightsOf(t, e, tk, r)); len(p) != 1 || p[0] != (period{100, "2026-09-10", "2026-09-20", 2, 11}) {
		t.Errorf("archived pill periods %+v, want the last to end on its last dose day", p)
	}
	if _, err := e.client.ArchiveMedication(ctx, as(tk, &apiv1.ArchiveMedicationRequest{Id: ozempic.GetId()})); err != nil {
		t.Fatal(err)
	}
	if got := insightsOf(t, e, tk, custom("2026-09-01", "2026-10-31")); got.GetMedicationId() != ozempic.GetId() {
		t.Errorf("with every medication archived the default is %s, want the earlier first dose", got.GetMedicationId())
	}
	_, ben := e.signIn(t, "ben", "member")
	r.MedicationId = ozempic.GetId()
	_, theirs := e.client.GetInsights(ctx, as(ben, r))
	r.MedicationId = "no-such-medication"
	_, unknown := e.client.GetInsights(ctx, as(ben, r))
	if connect.CodeOf(theirs) != connect.CodeNotFound || theirs.Error() != unknown.Error() {
		t.Errorf("another person's medication: %v; unknown: %v; want the same not_found", theirs, unknown)
	}
}

func TestInsightsWithoutInjections(t *testing.T) {
	e, _, tk := weightEnv(t, insightsNow, "Europe/Madrid")
	pill := addMed(t, e, tk, customMed("Orforglipron", apiv1.Route_ROUTE_ORAL, "mg"))
	logDose(t, e, tk, doseAt(pill.GetId(), utc("2026-10-10 10:00"), 100, 0))
	got := insightsOf(t, e, tk, &apiv1.GetInsightsRequest{Range: apiv1.InsightsRange_INSIGHTS_RANGE_THREE_MONTHS})
	if got.GetHasInjections() || len(got.GetBySite()) != 0 || len(got.GetByDose()) != 1 {
		t.Errorf("has injections %v, sites %v, periods %v; want false, none and one", got.GetHasInjections(), got.GetBySite(), got.GetByDose())
	}
}

func TestInsightsUseTheProfileZone(t *testing.T) {
	e, _, tk := weightEnv(t, insightsNow, "Pacific/Auckland")
	med := addMed(t, e, tk, customMed("Weekly", apiv1.Route_ROUTE_INJECTION, "mg"))
	logDose(t, e, tk, doseAt(med.GetId(), utc("2026-09-20 10:00"), 250, apiv1.Site_SITE_THIGH_LEFT))
	sunday := utc("2026-09-27 10:30")
	logDose(t, e, tk, doseAt(med.GetId(), sunday, 500, apiv1.Site_SITE_THIGH_RIGHT))
	logIntake(t, e, tk, protein(sunday, 80))
	logIntake(t, e, tk, protein(utc("2026-09-27 12:30"), 40))
	got := insightsOf(t, e, tk, custom("2026-09-21", "2026-09-30"))
	if p := periodsOf(got); len(p) != 2 || p[1] != (period{500, "2026-09-27", "2026-09-30", 1, 4}) {
		t.Errorf("periods %+v, want the second to start on the local Sunday 2026-09-27", p)
	}
	if w := got.GetIntakeByWeek(); len(w) != 2 || w[0].GetWeekStart() != "2026-09-21" || w[0].GetProteinGrams() != 80 ||
		w[1].GetWeekStart() != "2026-09-28" || w[1].GetProteinGrams() != 40 {
		t.Errorf("weeks %v, want 80 g in the week of 2026-09-21 and 40 g (01:30 on Monday, local) in the next", w)
	}
	across := periodsOf(insightsOf(t, e, tk, custom("2026-09-26", "2026-09-28")))
	var days int32
	for _, p := range across {
		days += p.day
	}
	if days != 3 {
		t.Errorf("a range across the daylight-saving change counts %d days in %+v, want 3", days, across)
	}
}

func TestInsightsAttributeToTheLatestDose(t *testing.T) {
	e, _, tk := weightEnv(t, insightsNow, "Europe/Madrid")
	shot := addMed(t, e, tk, customMed("Weekly", apiv1.Route_ROUTE_INJECTION, "mg"))
	pill := addMed(t, e, tk, customMed("Daily", apiv1.Route_ROUTE_ORAL, "mg"))
	logDose(t, e, tk, doseAt(shot.GetId(), utc("2026-09-10 10:00"), 250, apiv1.Site_SITE_THIGH_LEFT))
	logDose(t, e, tk, doseAt(pill.GetId(), utc("2026-09-11 10:00"), 100, 0))
	logEffects(t, e, tk, effectAt(utc("2026-09-12 10:00"), apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA))
	got := insightsOf(t, e, tk, custom("2026-09-01", "2026-09-30"))
	if len(got.GetBySite()) != 1 || len(got.GetBySite()[0].GetSideEffects()) != 0 || len(got.GetSideEffectsByMonth()) != 1 {
		t.Errorf("sites %v, months %v; want the effect after a pill counted by month only", got.GetBySite(), got.GetSideEffectsByMonth())
	}
}

func TestInsightsRefuseARangeOverTheEntryCap(t *testing.T) {
	c := &clock{t: insightsNow}
	e := newEnv(t, service.WithClock(c.now), service.WithInsightsMaxEntries(3))
	_, tk := e.signIn(t, "pat", "member")
	if _, err := e.client.CreateProfile(context.Background(), as(tk, &apiv1.CreateProfileRequest{Settings: settings("Europe/Madrid")})); err != nil {
		t.Fatal(err)
	}
	for _, day := range []string{"2026-09-07", "2026-09-08", "2026-09-09"} {
		logIntake(t, e, tk, protein(utc(day+" 08:00"), 100))
	}
	got := insightsOf(t, e, tk, custom("2026-09-01", "2026-09-30"))
	if w := got.GetIntakeByWeek(); len(w) != 1 || w[0].GetProteinGrams() != 100 {
		t.Fatalf("weeks %v, want the three entries summarised exactly", w)
	}
	logIntake(t, e, tk, protein(utc("2026-09-10 08:00"), 100))
	_, err := e.client.GetInsights(context.Background(), as(tk, custom("2026-09-01", "2026-09-30")))
	wantRefusal(t, "four entries over a cap of three", err, "insights_too_large")
	if got := insightsOf(t, e, tk, custom("2026-09-08", "2026-09-30")); len(got.GetIntakeByWeek()) != 1 {
		t.Errorf("a shorter range holding three entries: %v, want it summarised", got.GetIntakeByWeek())
	}
}
