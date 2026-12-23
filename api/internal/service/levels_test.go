package service_test

import (
	"context"
	"math"
	"slices"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	"github.com/davcs86/glpbuddy/api/internal/catalog"
	"github.com/davcs86/glpbuddy/api/internal/constants"
	"github.com/davcs86/glpbuddy/api/internal/level"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

const (
	disclaimer = "Estimated from the doses you logged and published averages for this medication. It is not a " +
		"measurement of your body and not medical advice."
	customDisclaimer = "Estimated from the doses you logged and the half-life and time to peak you entered. It is " +
		"not a measurement of your body and not medical advice."
)

func levels(t *testing.T, e env, tk string, r apiv1.LevelRange) *apiv1.LevelSeries {
	t.Helper()
	res, err := e.client.GetLevels(context.Background(), as(tk, &apiv1.GetLevelsRequest{Range: r}))
	if err != nil {
		t.Fatalf("get levels: %v", err)
	}
	return res.Msg.GetLevel()
}

func curveOf(t *testing.T, s *apiv1.LevelSeries, key string) *apiv1.LevelCurve {
	t.Helper()
	for _, c := range s.GetCurves() {
		if c.GetKey() == key {
			return c
		}
	}
	t.Fatalf("no curve %q among %d", key, len(s.GetCurves()))
	return nil
}

// want is the estimate of doses at t, read from the catalogue entry's own values.
func want(t *testing.T, entryID string, doses []level.Dose, at time.Time) float64 {
	t.Helper()
	i := slices.IndexFunc(catalog.Entries(), func(e catalog.Entry) bool { return e.ID == entryID })
	if i < 0 {
		t.Fatalf("no entry %s", entryID)
	}
	e := catalog.Entries()[i]
	return level.Amount(doses, e.Ka(), level.Ke(e.HalfLifeHours), at)
}

func near(t *testing.T, what string, got, expected float64) {
	t.Helper()
	if math.Abs(got-expected) > 1e-6 {
		t.Errorf("%s: %v, want %v", what, got, expected)
	}
}

func TestLevelsOneDose(t *testing.T) {
	now := utc("2026-12-16 12:00")
	e, _, tk := weightEnv(t, now, "Europe/Madrid")
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	taken := now.Add(-48 * time.Hour)
	logDose(t, e, tk, doseAt(med.GetId(), taken, 1000, apiv1.Site_SITE_THIGH_LEFT))
	s := levels(t, e, tk, apiv1.LevelRange_LEVEL_RANGE_TWO_WEEKS)
	if len(s.GetCurves()) != 1 {
		t.Fatalf("curves %d, want 1", len(s.GetCurves()))
	}
	c := curveOf(t, s, "semaglutide-injection")
	if c.GetUnit() != "mg" || c.GetCustom() || c.GetName() != "Ozempic" {
		t.Errorf("curve %q, unit %q, custom %v; want Ozempic in mg from the catalogue", c.GetName(), c.GetUnit(), c.GetCustom())
	}
	if c.GetHalfLifeHours() != 168 || c.GetTimeToPeakHours() != 48 {
		t.Errorf("hours %v and %v, want 168 and 48", c.GetHalfLifeHours(), c.GetTimeToPeakHours())
	}
	if c.GetHalfLifeCitation().GetSection() != "12.3" || c.GetTimeToPeakCitation().GetRevised() == "" {
		t.Errorf("citations %v and %v", c.GetHalfLifeCitation(), c.GetTimeToPeakCitation())
	}
	if !slices.Equal(c.GetMedicationIds(), []string{med.GetId()}) {
		t.Errorf("medication ids %v, want the one row", c.GetMedicationIds())
	}
	near(t, "now", c.GetNowMinor(), want(t, "semaglutide-injection", []level.Dose{{At: taken, AmountMinor: 1000}}, now))
	if len(c.GetDoses()) != 1 || !c.GetDoses()[0].GetAt().AsTime().Equal(taken) || c.GetDoses()[0].GetAmountMinor() != 1000 {
		t.Errorf("dose ticks %v, want the one dose", c.GetDoses())
	}
	for _, sample := range c.GetSamples() {
		if sample.GetPlanned() {
			t.Fatalf("a planned sample at %v with no schedule", sample.GetAt().AsTime())
		}
	}
	if s.GetCatalogVersion() != int32(catalog.Version()) || s.GetDisclaimer() != disclaimer || s.GetCustomDisclaimer() != "" {
		t.Errorf("version %d, disclaimer %q, custom %q", s.GetCatalogVersion(), s.GetDisclaimer(), s.GetCustomDisclaimer())
	}
}

func TestLevelsSumsEveryRowOnOneCatalogueEntry(t *testing.T) {
	now := utc("2026-12-16 12:00")
	e, _, tk := weightEnv(t, now, "UTC")
	ctx := context.Background()
	old := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	logDose(t, e, tk, doseAt(old.GetId(), now.Add(-10*24*time.Hour), 1000, apiv1.Site_SITE_THIGH_LEFT))
	if _, err := e.client.ArchiveMedication(ctx, as(tk, &apiv1.ArchiveMedicationRequest{Id: old.GetId()})); err != nil {
		t.Fatal(err)
	}
	now2 := addMed(t, e, tk, catalogMed("semaglutide-injection", "Wegovy"))
	logDose(t, e, tk, doseAt(now2.GetId(), now.Add(-3*24*time.Hour), 2400, apiv1.Site_SITE_THIGH_RIGHT))
	s := levels(t, e, tk, apiv1.LevelRange_LEVEL_RANGE_MONTH)
	if len(s.GetCurves()) != 1 {
		t.Fatalf("curves %d, want one per substance and route", len(s.GetCurves()))
	}
	c := curveOf(t, s, "semaglutide-injection")
	if c.GetName() != "semaglutide, injection" {
		t.Errorf("curve named %q, want the generic name and route when the brands differ", c.GetName())
	}
	if len(c.GetMedicationIds()) != 2 {
		t.Errorf("medication ids %v, want both rows", c.GetMedicationIds())
	}
	doses := []level.Dose{{At: now.Add(-10 * 24 * time.Hour), AmountMinor: 1000}, {At: now.Add(-3 * 24 * time.Hour), AmountMinor: 2400}}
	near(t, "now", c.GetNowMinor(), want(t, "semaglutide-injection", doses, now))
	if len(c.GetDoses()) != 2 {
		t.Errorf("dose ticks %v, want both doses", c.GetDoses())
	}
}

func TestLevelsKeepsEachUnit(t *testing.T) {
	now := utc("2026-12-16 12:00")
	e, _, tk := weightEnv(t, now, "UTC")
	oz := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	mine := customMed("Mine", apiv1.Route_ROUTE_INJECTION, "units")
	mine.GetCustom().HalfLifeHours, mine.GetCustom().TimeToPeakHours = proto.Float64(24), proto.Float64(6)
	own := addMed(t, e, tk, mine)
	ozDoses := []level.Dose{{At: now.Add(-7 * 24 * time.Hour), AmountMinor: 1000}, {At: now.Add(-24 * time.Hour), AmountMinor: 1000}}
	for _, d := range ozDoses {
		logDose(t, e, tk, doseAt(oz.GetId(), d.At, d.AmountMinor, apiv1.Site_SITE_THIGH_LEFT))
	}
	ownDoses := []level.Dose{{At: now.Add(-30 * time.Hour), AmountMinor: 20000}, {At: now.Add(-6 * time.Hour), AmountMinor: 20000}}
	for _, d := range ownDoses {
		logDose(t, e, tk, doseAt(own.GetId(), d.At, d.AmountMinor, apiv1.Site_SITE_THIGH_RIGHT))
	}
	s := levels(t, e, tk, apiv1.LevelRange_LEVEL_RANGE_MONTH)
	if len(s.GetCurves()) != 2 {
		t.Fatalf("curves %d, want 2", len(s.GetCurves()))
	}
	oc := curveOf(t, s, "semaglutide-injection")
	mc := curveOf(t, s, "custom:"+own.GetId())
	if oc.GetUnit() != "mg" || mc.GetUnit() != "units" {
		t.Errorf("units %q and %q, want mg and units", oc.GetUnit(), mc.GetUnit())
	}
	if oc.GetColourSlot() == mc.GetColourSlot() {
		t.Errorf("both curves hold colour slot %d", oc.GetColourSlot())
	}
	near(t, "semaglutide now", oc.GetNowMinor(), want(t, "semaglutide-injection", ozDoses, now))
	ka, ok := level.SolveKa(24, 6)
	if !ok {
		t.Fatal("no solution for the custom pair")
	}
	near(t, "custom now", mc.GetNowMinor(), level.Amount(ownDoses, ka, level.Ke(24), now))
}

func TestLevelsCustomMedication(t *testing.T) {
	now := utc("2026-12-16 12:00")
	e, _, tk := weightEnv(t, now, "UTC")
	ctx := context.Background()
	with := customMed("Compounded", apiv1.Route_ROUTE_INJECTION, "mg")
	with.GetCustom().HalfLifeHours, with.GetCustom().TimeToPeakHours = proto.Float64(120), proto.Float64(24)
	drawn := addMed(t, e, tk, with)
	logDose(t, e, tk, doseAt(drawn.GetId(), now.Add(-24*time.Hour), 2500, apiv1.Site_SITE_THIGH_LEFT))
	bare := addMed(t, e, tk, customMed("No values", apiv1.Route_ROUTE_ORAL, "mg"))
	logDose(t, e, tk, doseAt(bare.GetId(), now.Add(-24*time.Hour), 2500, apiv1.Site_SITE_UNSPECIFIED))
	s := levels(t, e, tk, apiv1.LevelRange_LEVEL_RANGE_MONTH)
	c := curveOf(t, s, "custom:"+drawn.GetId())
	if !c.GetCustom() || c.GetName() != "Compounded" {
		t.Errorf("curve %q, custom %v; want the person's own medication", c.GetName(), c.GetCustom())
	}
	if c.GetHalfLifeCitation() != nil || c.GetTimeToPeakCitation() != nil {
		t.Errorf("a custom curve carries citations: %v, %v", c.GetHalfLifeCitation(), c.GetTimeToPeakCitation())
	}
	// Only the person's own values are drawn, so only their sentence is sent (design spec 8.4).
	if s.GetCustomDisclaimer() != customDisclaimer || s.GetDisclaimer() != "" {
		t.Errorf("disclaimers %q and %q", s.GetDisclaimer(), s.GetCustomDisclaimer())
	}
	if !slices.Equal(s.GetMedicationIdsWithoutValues(), []string{bare.GetId()}) {
		t.Errorf("without values %v, want the medication with no hours", s.GetMedicationIdsWithoutValues())
	}
	// Clearing the values moves the curve to the list of medications without them.
	cleared := &apiv1.CustomMedication{Name: "Compounded", Route: apiv1.Route_ROUTE_INJECTION, Unit: "mg"}
	if _, err := e.client.UpdateMedication(ctx, as(tk, &apiv1.UpdateMedicationRequest{Id: drawn.GetId(), Custom: cleared})); err != nil {
		t.Fatal(err)
	}
	s = levels(t, e, tk, apiv1.LevelRange_LEVEL_RANGE_MONTH)
	if len(s.GetCurves()) != 0 || len(s.GetMedicationIdsWithoutValues()) != 2 || s.GetCustomDisclaimer() != "" {
		t.Fatalf("after clearing the values: %d curves, %v without values, custom disclaimer %q",
			len(s.GetCurves()), s.GetMedicationIdsWithoutValues(), s.GetCustomDisclaimer())
	}
}

func TestLevelsPlannedIgnoresTheOverdue(t *testing.T) {
	now := utc("2026-12-16 12:00")
	e, _, tk := weightEnv(t, now, "UTC")
	ctx := context.Background()
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	// Weekly at 09:00 from eight days ago: yesterday's dose is pending and overdue, the next is in six days.
	put(t, e, tk, putReq(med.GetId(), 7, now.Add(-8*24*time.Hour).Format(time.DateOnly), "09:00", step(250, 0)))
	s := levels(t, e, tk, apiv1.LevelRange_LEVEL_RANGE_TWO_WEEKS)
	c := curveOf(t, s, "semaglutide-injection")
	if len(c.GetPlanned()) != 1 {
		t.Fatalf("planned doses %v, want only the one still ahead", c.GetPlanned())
	}
	if p := c.GetPlanned()[0]; !p.GetAt().AsTime().After(now) || p.GetAmountMinor() != 250 || p.GetLevelMinor() <= 0 {
		t.Errorf("planned dose %v, want the next one at its planned amount with an estimate", p)
	}
	for _, sample := range c.GetSamples() {
		if sample.GetAt().AsTime().After(now) != sample.GetPlanned() {
			t.Fatalf("sample at %v: planned %v", sample.GetAt().AsTime(), sample.GetPlanned())
		}
		// Nothing is logged, so no recorded sample may hold a level.
		if !sample.GetPlanned() && sample.GetAmountMinor() != 0 {
			t.Fatalf("an overdue dose nobody logged shows as %v at %v", sample.GetAmountMinor(), sample.GetAt().AsTime())
		}
	}
	// Skipping the one ahead empties the planned part.
	occs := upcoming(t, e, tk, med.GetId())
	i := slices.IndexFunc(occs, func(o *apiv1.Occurrence) bool { return dueAt(o).After(now) })
	if i < 0 {
		t.Fatal("no occurrence ahead to skip")
	}
	if _, err := e.client.SkipOccurrence(ctx, as(tk, &apiv1.SkipOccurrenceRequest{Id: occs[i].GetId()})); err != nil {
		t.Fatal(err)
	}
	// Nothing is logged and nothing is planned any more, so the curve has nothing to draw at all.
	s = levels(t, e, tk, apiv1.LevelRange_LEVEL_RANGE_TWO_WEEKS)
	for _, c := range s.GetCurves() {
		if len(c.GetPlanned()) != 0 {
			t.Errorf("after the skip, planned %v, want none", c.GetPlanned())
		}
	}
	if len(s.GetCurves()) != 0 {
		t.Errorf("after the skip: %d curves, want none with no dose logged and none planned", len(s.GetCurves()))
	}
}

func TestLevelsPausedScheduleHasNoPlannedPart(t *testing.T) {
	now := utc("2026-12-16 12:00")
	e, _, tk := weightEnv(t, now, "UTC")
	ctx := context.Background()
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	put(t, e, tk, putReq(med.GetId(), 7, now.Format(time.DateOnly), "09:00", step(250, 0)))
	logDose(t, e, tk, doseAt(med.GetId(), now.Add(-24*time.Hour), 250, apiv1.Site_SITE_THIGH_LEFT))
	if _, err := e.client.PauseSchedule(ctx, as(tk, &apiv1.PauseScheduleRequest{MedicationId: med.GetId()})); err != nil {
		t.Fatal(err)
	}
	s := levels(t, e, tk, apiv1.LevelRange_LEVEL_RANGE_TWO_WEEKS)
	c := curveOf(t, s, "semaglutide-injection")
	if len(c.GetPlanned()) != 0 {
		t.Errorf("planned %v on a paused schedule, want none", c.GetPlanned())
	}
	if !s.GetTo().AsTime().Equal(now) {
		t.Errorf("the window ends at %v, want now with nothing planned", s.GetTo().AsTime())
	}
	for _, sample := range c.GetSamples() {
		if sample.GetPlanned() {
			t.Fatalf("a planned sample at %v on a paused schedule", sample.GetAt().AsTime())
		}
	}
}

func TestLevelsFollowDoseEdits(t *testing.T) {
	now := utc("2026-12-16 12:00")
	e, _, tk := weightEnv(t, now, "UTC")
	ctx := context.Background()
	med := addMed(t, e, tk, catalogMed("tirzepatide-injection", "Mounjaro"))
	dose := logDose(t, e, tk, doseAt(med.GetId(), now.Add(-24*time.Hour), 5000, apiv1.Site_SITE_THIGH_LEFT))
	first := curveOf(t, levels(t, e, tk, apiv1.LevelRange_LEVEL_RANGE_TWO_WEEKS), "tirzepatide-injection").GetNowMinor()
	if _, err := e.client.UpdateDose(ctx, as(tk, &apiv1.UpdateDoseRequest{Id: dose.GetId(),
		Dose: doseAt(med.GetId(), now.Add(-24*time.Hour), 10000, apiv1.Site_SITE_THIGH_LEFT)})); err != nil {
		t.Fatal(err)
	}
	second := curveOf(t, levels(t, e, tk, apiv1.LevelRange_LEVEL_RANGE_TWO_WEEKS), "tirzepatide-injection").GetNowMinor()
	near(t, "after doubling the amount", second, first*2)
	if _, err := e.client.DeleteDose(ctx, as(tk, &apiv1.DeleteDoseRequest{Id: dose.GetId()})); err != nil {
		t.Fatal(err)
	}
	if curves := levels(t, e, tk, apiv1.LevelRange_LEVEL_RANGE_TWO_WEEKS).GetCurves(); len(curves) != 0 {
		t.Errorf("after deleting the only dose: %d curves, want none", len(curves))
	}
}

func TestLevelsRanges(t *testing.T) {
	now := utc("2026-12-16 12:00")
	e, _, tk := weightEnv(t, now, "UTC")
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	taken := now.Add(-400 * 24 * time.Hour)
	logDose(t, e, tk, doseAt(med.GetId(), taken, 1000, apiv1.Site_SITE_THIGH_LEFT))
	for _, c := range []struct {
		r    apiv1.LevelRange
		days int
		step int64
	}{
		{apiv1.LevelRange_LEVEL_RANGE_TWO_WEEKS, constants.LevelTwoWeeksDays, 3600},
		{apiv1.LevelRange_LEVEL_RANGE_SIX_MONTHS, constants.LevelSixMonthsDays, 43200},
	} {
		s := levels(t, e, tk, c.r)
		if got := now.Sub(s.GetFrom().AsTime()); got != time.Duration(c.days)*24*time.Hour {
			t.Errorf("range %v starts %v before now, want %d days", c.r, got, c.days)
		}
		if s.GetStepSeconds() != c.step {
			t.Errorf("range %v: step %d s, want %d", c.r, s.GetStepSeconds(), c.step)
		}
	}
	all := levels(t, e, tk, apiv1.LevelRange_LEVEL_RANGE_ALL)
	if !all.GetFrom().AsTime().Equal(taken) {
		t.Errorf("All starts at %v, want the first dose at %v", all.GetFrom().AsTime(), taken)
	}
	if n := len(curveOf(t, all, "semaglutide-injection").GetSamples()); n > constants.MaxLevelSamples {
		t.Errorf("All holds %d samples, want at most %d", n, constants.MaxLevelSamples)
	}
}

func TestLevelsPeaksAndTroughs(t *testing.T) {
	now := utc("2026-12-16 12:00")
	e, _, tk := weightEnv(t, now, "UTC")
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	logDose(t, e, tk, doseAt(med.GetId(), now.Add(-11*24*time.Hour), 1000, apiv1.Site_SITE_THIGH_LEFT))
	later := now.Add(-4 * 24 * time.Hour)
	logDose(t, e, tk, doseAt(med.GetId(), later, 1000, apiv1.Site_SITE_THIGH_RIGHT))
	c := curveOf(t, levels(t, e, tk, apiv1.LevelRange_LEVEL_RANGE_TWO_WEEKS), "semaglutide-injection")
	peak, trough := c.GetPeak(), c.GetTrough()
	if peak == nil || trough == nil {
		t.Fatalf("peak %v, trough %v; want both", peak, trough)
	}
	if !peak.GetAt().AsTime().After(later) {
		t.Errorf("the peak falls at %v, want after the second dose at %v", peak.GetAt().AsTime(), later)
	}
	if peak.GetAmountMinor() <= trough.GetAmountMinor() {
		t.Errorf("peak %v is not above trough %v", peak.GetAmountMinor(), trough.GetAmountMinor())
	}
	for _, s := range c.GetSamples() {
		if s.GetPlanned() {
			continue
		}
		if s.GetAmountMinor() > peak.GetAmountMinor() || s.GetAmountMinor() < trough.GetAmountMinor() {
			t.Fatalf("sample %v at %v is outside the peak and trough", s.GetAmountMinor(), s.GetAt().AsTime())
		}
	}
}

func TestHomeLevel(t *testing.T) {
	now := utc("2026-12-16 12:00")
	e, _, tk := weightEnv(t, now, "UTC")
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	if h := home(t, e, tk); h.GetLevel() != nil {
		t.Fatalf("Home's level with no dose: %v, want none", h.GetLevel())
	}
	taken := now.Add(-48 * time.Hour)
	logDose(t, e, tk, doseAt(med.GetId(), taken, 1000, apiv1.Site_SITE_THIGH_LEFT))
	put(t, e, tk, putReq(med.GetId(), 7, now.Format(time.DateOnly), "09:00", step(250, 0)))
	s := home(t, e, tk).GetLevel()
	if s == nil {
		t.Fatal("Home shows no level with a dose")
	}
	if s.GetDisclaimer() != disclaimer {
		t.Errorf("Home's disclaimer %q", s.GetDisclaimer())
	}
	if got := now.Sub(s.GetFrom().AsTime()); got != 7*24*time.Hour {
		t.Errorf("Home's window starts %v before now, want one interval", got)
	}
	if got := s.GetTo().AsTime().Sub(now); got != 7*24*time.Hour {
		t.Errorf("Home's window ends %v after now, want one interval", got)
	}
	c := curveOf(t, s, "semaglutide-injection")
	if n := len(c.GetSamples()); n > constants.HomeLevelSamples {
		t.Errorf("Home holds %d samples, want at most %d", n, constants.HomeLevelSamples)
	}
	near(t, "Home's now", c.GetNowMinor(), want(t, "semaglutide-injection", []level.Dose{{At: taken, AmountMinor: 1000}}, now))
}

// lastSample is where a curve ends and whether that end is planned.
func lastSample(t *testing.T, c *apiv1.LevelCurve) *apiv1.LevelSample {
	t.Helper()
	if len(c.GetSamples()) == 0 {
		t.Fatalf("curve %q has no samples", c.GetKey())
	}
	return c.GetSamples()[len(c.GetSamples())-1]
}

func TestLevelsWithoutAScheduleACurveEndsAtNow(t *testing.T) {
	now := utc("2026-12-16 12:00")
	e, _, tk := weightEnv(t, now, "UTC")
	weekly := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	put(t, e, tk, putReq(weekly.GetId(), 7, now.Format(time.DateOnly), "09:00", step(250, 0)))
	logDose(t, e, tk, doseAt(weekly.GetId(), now.Add(-24*time.Hour), 250, apiv1.Site_SITE_THIGH_LEFT))
	free := addMed(t, e, tk, catalogMed("tirzepatide-injection", "Mounjaro"))
	logDose(t, e, tk, doseAt(free.GetId(), now.Add(-48*time.Hour), 2500, apiv1.Site_SITE_THIGH_RIGHT))
	for name, s := range map[string]*apiv1.LevelSeries{
		"Level": levels(t, e, tk, apiv1.LevelRange_LEVEL_RANGE_TWO_WEEKS), "Home": home(t, e, tk).GetLevel()} {
		if last := lastSample(t, curveOf(t, s, "semaglutide-injection")); !last.GetPlanned() || !last.GetAt().AsTime().Equal(s.GetTo().AsTime()) {
			t.Errorf("%s: the scheduled curve ends at %v, planned %v; want the window's end, planned", name, last.GetAt().AsTime(), last.GetPlanned())
		}
		if last := lastSample(t, curveOf(t, s, "tirzepatide-injection")); last.GetPlanned() || !last.GetAt().AsTime().Equal(now) {
			t.Errorf("%s: the curve with no schedule ends at %v, planned %v; want now, recorded", name, last.GetAt().AsTime(), last.GetPlanned())
		}
	}
}

func TestHomeLevelWithoutAScheduleEndsAtNow(t *testing.T) {
	now := utc("2026-12-16 12:00")
	e, _, tk := weightEnv(t, now, "UTC")
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	logDose(t, e, tk, doseAt(med.GetId(), now.Add(-48*time.Hour), 1000, apiv1.Site_SITE_THIGH_LEFT))
	s := home(t, e, tk).GetLevel()
	if got := now.Sub(s.GetFrom().AsTime()); got != 7*24*time.Hour {
		t.Errorf("Home's window starts %v before now, want the usual interval", got)
	}
	if !s.GetTo().AsTime().Equal(now) {
		t.Errorf("Home's window ends at %v, want now with no schedule", s.GetTo().AsTime())
	}
	if last := lastSample(t, curveOf(t, s, "semaglutide-injection")); last.GetPlanned() {
		t.Errorf("a planned sample at %v with no schedule", last.GetAt().AsTime())
	}
}

func TestLevelsRefusesAnUnspecifiedRange(t *testing.T) {
	e, _, tk := weightEnv(t, utc("2026-12-16 12:00"), "UTC")
	_, err := e.client.GetLevels(context.Background(), as(tk, &apiv1.GetLevelsRequest{}))
	if connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("no range: %v, want invalid_argument", err)
	}
}

// dailyHistory is a daily medication with a long history: 12 recent doses, one 500 days old, and a daily schedule.
func dailyHistory(t *testing.T, now time.Time) (env, string, *apiv1.Medication) {
	t.Helper()
	e, _, tk := weightEnv(t, now, "UTC")
	med := addMed(t, e, tk, catalogMed("liraglutide-injection", "Saxenda"))
	put(t, e, tk, putReq(med.GetId(), 1, now.Add(-500*24*time.Hour).Format(time.DateOnly), "09:00", step(1800, 0)))
	for i := range 12 {
		logDose(t, e, tk, doseAt(med.GetId(), now.Add(-time.Duration(i)*24*time.Hour-3*time.Hour), 1800,
			apiv1.Site_SITE_THIGH_LEFT))
	}
	logDose(t, e, tk, doseAt(med.GetId(), now.Add(-500*24*time.Hour), 1800, apiv1.Site_SITE_THIGH_LEFT))
	return e, tk, med
}

func TestLevelsPeakAndTroughDoNotFollowTheStep(t *testing.T) {
	now := utc("2026-12-16 12:00")
	e, tk, _ := dailyHistory(t, now)
	short := curveOf(t, levels(t, e, tk, apiv1.LevelRange_LEVEL_RANGE_TWO_WEEKS), "liraglutide-injection")
	all := curveOf(t, levels(t, e, tk, apiv1.LevelRange_LEVEL_RANGE_ALL), "liraglutide-injection")
	if short.GetPeak().GetAmountMinor() <= short.GetTrough().GetAmountMinor() {
		t.Fatalf("peak %v is not above trough %v", short.GetPeak().GetAmountMinor(), short.GetTrough().GetAmountMinor())
	}
	// The two ranges hold the same doses over the last fortnight, so they must report the same peak.
	if got, want := all.GetPeak().GetAmountMinor(), short.GetPeak().GetAmountMinor(); math.Abs(got-want) > want*0.005 {
		t.Errorf("All reports a peak of %v, two weeks %v; want the same number whatever the step", got, want)
	}
	// The true steady-state peak of 1.8 mg a day: the model, not the drawn grid.
	ka, _ := level.SolveKa(13, 11)
	ke := level.Ke(13)
	var doses []level.Dose
	for i := range 12 {
		doses = append(doses, level.Dose{At: now.Add(-time.Duration(i)*24*time.Hour - 3*time.Hour), AmountMinor: 1800})
	}
	best := 0.0
	for h := 0.0; h <= 24; h += 0.01 {
		best = math.Max(best, level.Amount(doses, ka, ke, now.Add(-24*time.Hour+time.Duration(h*float64(time.Hour)))))
	}
	if got := short.GetPeak().GetAmountMinor(); got < best*0.995 {
		t.Errorf("peak %v, want at least the steady-state peak %v", got, best)
	}
}

func TestLevelsPlannedEstimateDoesNotFollowTheStep(t *testing.T) {
	now := utc("2026-12-16 12:00")
	e, tk, _ := dailyHistory(t, now)
	for _, r := range []apiv1.LevelRange{apiv1.LevelRange_LEVEL_RANGE_TWO_WEEKS, apiv1.LevelRange_LEVEL_RANGE_ALL} {
		s := levels(t, e, tk, r)
		c := curveOf(t, s, "liraglutide-injection")
		if len(c.GetPlanned()) == 0 {
			t.Fatalf("range %v: no planned dose", r)
		}
		for _, p := range c.GetPlanned() {
			if p.GetLevelMinor() <= 0 {
				t.Errorf("range %v: planned dose at %v estimates %v, want an estimate above 0", r, p.GetAt().AsTime(),
					p.GetLevelMinor())
			}
		}
		var planned int
		for _, sample := range c.GetSamples() {
			if sample.GetPlanned() {
				planned++
			}
		}
		if planned == 0 {
			t.Errorf("range %v: no planned sample, so the dashed part cannot be drawn", r)
		}
		if last := c.GetSamples()[len(c.GetSamples())-1]; !last.GetAt().AsTime().Equal(s.GetTo().AsTime()) {
			t.Errorf("range %v: the last sample is at %v, want the window's end %v", r, last.GetAt().AsTime(),
				s.GetTo().AsTime())
		}
	}
}

func TestLevelsNamesTellTwoCurvesApart(t *testing.T) {
	now := utc("2026-12-16 12:00")
	e, _, tk := weightEnv(t, now, "UTC")
	ctx := context.Background()
	mine := func() *apiv1.Medication {
		req := customMed("My pen", apiv1.Route_ROUTE_INJECTION, "mg")
		req.GetCustom().HalfLifeHours, req.GetCustom().TimeToPeakHours = proto.Float64(24), proto.Float64(6)
		return addMed(t, e, tk, req)
	}
	first := mine()
	logDose(t, e, tk, doseAt(first.GetId(), now.Add(-12*time.Hour), 1000, apiv1.Site_SITE_THIGH_LEFT))
	if _, err := e.client.ArchiveMedication(ctx, as(tk, &apiv1.ArchiveMedicationRequest{Id: first.GetId()})); err != nil {
		t.Fatal(err)
	}
	second := mine()
	logDose(t, e, tk, doseAt(second.GetId(), now.Add(-6*time.Hour), 1000, apiv1.Site_SITE_THIGH_RIGHT))
	// A catalogue medication added with its generic name, beside the two of the same name.
	generic := addMed(t, e, tk, catalogMed("semaglutide-injection", ""))
	logDose(t, e, tk, doseAt(generic.GetId(), now.Add(-24*time.Hour), 1000, apiv1.Site_SITE_ABDOMEN_UPPER_LEFT))
	s := levels(t, e, tk, apiv1.LevelRange_LEVEL_RANGE_TWO_WEEKS)
	if len(s.GetCurves()) != 3 {
		t.Fatalf("curves %d, want 3", len(s.GetCurves()))
	}
	names, slots := map[string]int{}, map[int32]int{}
	for _, c := range s.GetCurves() {
		names[c.GetName()]++
		slots[c.GetColourSlot()]++
	}
	for name, n := range names {
		if n > 1 {
			t.Errorf("%d curves are both named %q", n, name)
		}
	}
	for slot, n := range slots {
		if n > 1 {
			t.Errorf("%d curves are drawn in colour slot %d", n, slot)
		}
	}
	if names["My pen (archived)"] != 1 || names["My pen"] != 1 {
		t.Errorf("names %v, want the archived one marked", names)
	}
	if names["semaglutide, injection"] != 1 {
		t.Errorf("names %v, want the generic name with its route", names)
	}
}

func TestLevelsColourSlotsNeverCollide(t *testing.T) {
	now := utc("2026-12-16 12:00")
	e, _, tk := weightEnv(t, now, "UTC")
	ctx := context.Background()
	// An archived medication frees its colour slot, so the next one is given the same stored slot.
	oz := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	logDose(t, e, tk, doseAt(oz.GetId(), now.Add(-24*time.Hour), 1000, apiv1.Site_SITE_THIGH_LEFT))
	if _, err := e.client.ArchiveMedication(ctx, as(tk, &apiv1.ArchiveMedicationRequest{Id: oz.GetId()})); err != nil {
		t.Fatal(err)
	}
	mj := addMed(t, e, tk, catalogMed("tirzepatide-injection", "Mounjaro"))
	logDose(t, e, tk, doseAt(mj.GetId(), now.Add(-24*time.Hour), 5000, apiv1.Site_SITE_THIGH_RIGHT))
	s := levels(t, e, tk, apiv1.LevelRange_LEVEL_RANGE_TWO_WEEKS)
	if len(s.GetCurves()) != 2 {
		t.Fatalf("curves %d, want 2", len(s.GetCurves()))
	}
	if s.GetCurves()[0].GetColourSlot() == s.GetCurves()[1].GetColourSlot() {
		t.Errorf("both curves are drawn in colour slot %d", s.GetCurves()[0].GetColourSlot())
	}
}

func TestLevelsCustomSentenceReplacesTheOther(t *testing.T) {
	now := utc("2026-12-16 12:00")
	e, _, tk := weightEnv(t, now, "UTC")
	req := customMed("Mine", apiv1.Route_ROUTE_INJECTION, "mg")
	req.GetCustom().HalfLifeHours, req.GetCustom().TimeToPeakHours = proto.Float64(24), proto.Float64(6)
	own := addMed(t, e, tk, req)
	logDose(t, e, tk, doseAt(own.GetId(), now.Add(-6*time.Hour), 1000, apiv1.Site_SITE_THIGH_LEFT))
	// Only the person's own values are drawn: the published-averages sentence has nothing to describe.
	s := levels(t, e, tk, apiv1.LevelRange_LEVEL_RANGE_TWO_WEEKS)
	if s.GetDisclaimer() != "" || s.GetCustomDisclaimer() != customDisclaimer {
		t.Errorf("with one custom curve: disclaimer %q, custom %q", s.GetDisclaimer(), s.GetCustomDisclaimer())
	}
	if h := home(t, e, tk).GetLevel(); h.GetDisclaimer() != "" || h.GetCustomDisclaimer() != customDisclaimer {
		t.Errorf("Home with one custom curve: disclaimer %q, custom %q", h.GetDisclaimer(), h.GetCustomDisclaimer())
	}
	// With a catalogue curve beside it, both sentences apply.
	oz := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	logDose(t, e, tk, doseAt(oz.GetId(), now.Add(-24*time.Hour), 1000, apiv1.Site_SITE_THIGH_RIGHT))
	s = levels(t, e, tk, apiv1.LevelRange_LEVEL_RANGE_TWO_WEEKS)
	if s.GetDisclaimer() != disclaimer || s.GetCustomDisclaimer() != customDisclaimer {
		t.Errorf("with both kinds: disclaimer %q, custom %q", s.GetDisclaimer(), s.GetCustomDisclaimer())
	}
}

func levelsWithEffects(t *testing.T, e env, tk string, r apiv1.LevelRange) *apiv1.GetLevelsResponse {
	t.Helper()
	res, err := e.client.GetLevels(context.Background(), as(tk, &apiv1.GetLevelsRequest{Range: r, SideEffects: true}))
	if err != nil {
		t.Fatalf("get levels with side effects: %v", err)
	}
	return res.Msg
}

func thirdsOf(s *apiv1.LevelSideEffects, key string) *apiv1.IntervalThirds {
	for _, th := range s.GetThirds() {
		if th.GetCurveKey() == key {
			return th
		}
	}
	return nil
}

func TestLevelsSideEffectsOnlyWhenAsked(t *testing.T) {
	now := utc("2026-12-16 12:00")
	e, _, tk := weightEnv(t, now, "UTC")
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	logDose(t, e, tk, doseAt(med.GetId(), now.Add(-3*day), 250, apiv1.Site_SITE_THIGH_LEFT))
	logEffects(t, e, tk, effectAt(now.Add(-2*day), apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA))
	plain, err := e.client.GetLevels(context.Background(), as(tk, &apiv1.GetLevelsRequest{Range: apiv1.LevelRange_LEVEL_RANGE_MONTH}))
	if err != nil {
		t.Fatal(err)
	}
	if plain.Msg.GetSideEffects() != nil {
		t.Errorf("side effects without the flag: %v", plain.Msg.GetSideEffects())
	}
	asked := levelsWithEffects(t, e, tk, apiv1.LevelRange_LEVEL_RANGE_MONTH)
	if asked.GetSideEffects() == nil || len(asked.GetSideEffects().GetEntries()) != 1 {
		t.Fatalf("with the flag: %v, want one entry", asked.GetSideEffects())
	}
	if _, err := e.client.GetHome(context.Background(), as(tk, &apiv1.GetHomeRequest{})); err != nil {
		t.Fatal(err)
	}
}

func TestLevelsSideEffectMarkersOnTheAttributedCurve(t *testing.T) {
	now := utc("2026-12-16 12:00")
	e, _, tk := weightEnv(t, now, "UTC")
	oz := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	pillReq := customMed("Pill", apiv1.Route_ROUTE_ORAL, "mg")
	pillReq.GetCustom().HalfLifeHours, pillReq.GetCustom().TimeToPeakHours = proto.Float64(120), proto.Float64(24)
	pill := addMed(t, e, tk, pillReq)
	logDose(t, e, tk, doseAt(oz.GetId(), now.Add(-20*day), 250, apiv1.Site_SITE_THIGH_LEFT))
	taken := now.Add(-10 * day)
	logDose(t, e, tk, doseAt(pill.GetId(), taken, 2500, apiv1.Site_SITE_UNSPECIFIED))
	nausea := apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA
	onPill := logEffects(t, e, tk, effectAt(taken.Add(day), nausea))[0]
	far := logEffects(t, e, tk, effectAt(taken.Add(8*day), nausea))[0]
	before := logEffects(t, e, tk, effectAt(now.Add(-31*day), nausea))[0]
	got := levelsWithEffects(t, e, tk, apiv1.LevelRange_LEVEL_RANGE_MONTH).GetSideEffects()
	if len(got.GetEntries()) != 2 {
		t.Fatalf("%d entries, want the two in range", len(got.GetEntries()))
	}
	for _, en := range got.GetEntries() {
		switch en.GetSideEffect().GetId() {
		case before.GetId():
			t.Errorf("an entry before the window is listed")
		case onPill.GetId():
			ka, _ := level.SolveKa(120, 24)
			expected := level.Amount([]level.Dose{{At: taken, AmountMinor: 2500}}, ka, level.Ke(120), taken.Add(day))
			if en.GetCurveKey() != "custom:"+pill.GetId() {
				t.Errorf("curve key %q, want the pill's", en.GetCurveKey())
			}
			near(t, "level at the effect", en.GetLevelMinor(), expected)
		case far.GetId():
			if en.GetCurveKey() != "" || en.GetLevelMinor() != 0 {
				t.Errorf("an unattributed entry has key %q and level %v", en.GetCurveKey(), en.GetLevelMinor())
			}
		default:
			t.Errorf("unknown entry %v", en)
		}
	}
	if !got.GetEntries()[0].GetSideEffect().GetOccurredAt().AsTime().Before(got.GetEntries()[1].GetSideEffect().GetOccurredAt().AsTime()) {
		t.Errorf("entries are not oldest first")
	}
}

func TestLevelsSideEffectThirds(t *testing.T) {
	now := utc("2026-12-16 12:00")
	e, _, tk := weightEnv(t, now, "UTC")
	nausea := apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA
	feel := func(at time.Time) { logEffects(t, e, tk, effectAt(at, nausea)) }

	moun := addMed(t, e, tk, catalogMed("tirzepatide-injection", "Mounjaro"))
	logDose(t, e, tk, doseAt(moun.GetId(), now.Add(-25*day), 2500, apiv1.Site_SITE_THIGH_LEFT))
	feel(now.Add(-24 * day))

	oral := addMed(t, e, tk, catalogMed("semaglutide-oral", "Rybelsus"))
	logDose(t, e, tk, doseAt(oral.GetId(), now.Add(-20*day), 3000, apiv1.Site_SITE_UNSPECIFIED))
	feel(now.Add(-18 * day))

	bareReq := customMed("Bare", apiv1.Route_ROUTE_INJECTION, "mg")
	bareReq.GetCustom().HalfLifeHours, bareReq.GetCustom().TimeToPeakHours = proto.Float64(120), proto.Float64(24)
	bare := addMed(t, e, tk, bareReq)
	logDose(t, e, tk, doseAt(bare.GetId(), now.Add(-15*day), 100, apiv1.Site_SITE_THIGH_LEFT))
	feel(now.Add(-14 * day))

	oz := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	put(t, e, tk, putReq(oz.GetId(), 7, now.Add(-12*day).Format(time.DateOnly), "09:00", step(250, 0)))
	T := now.Add(-12 * day)
	logDose(t, e, tk, doseAt(oz.GetId(), T, 250, apiv1.Site_SITE_THIGH_LEFT))
	for _, d := range []time.Duration{day, 56 * time.Hour, 3 * day, 5 * day, 7 * day} {
		feel(T.Add(d))
	}

	check := func(when string) {
		t.Helper()
		s := levelsWithEffects(t, e, tk, apiv1.LevelRange_LEVEL_RANGE_MONTH).GetSideEffects()
		row := func(key string, interval, early, middle, late int32) {
			t.Helper()
			th := thirdsOf(s, key)
			if th == nil || len(th.GetEffects()) != 1 {
				t.Fatalf("%s: thirds of %s: %v", when, key, th)
			}
			r := th.GetEffects()[0]
			if th.GetIntervalDays() != interval || r.GetEarly() != early || r.GetMiddle() != middle || r.GetLate() != late {
				t.Errorf("%s: %s interval %d, %d/%d/%d; want %d, %d/%d/%d", when, key, th.GetIntervalDays(),
					r.GetEarly(), r.GetMiddle(), r.GetLate(), interval, early, middle, late)
			}
		}
		row("semaglutide-injection", 7, 1, 2, 2)
		row("tirzepatide-injection", 7, 1, 0, 0)
		if thirdsOf(s, "semaglutide-oral") != nil {
			t.Errorf("%s: a daily pill two days on is counted in a third", when)
		}
		if thirdsOf(s, "custom:"+bare.GetId()) != nil {
			t.Errorf("%s: a custom medication with no schedule has thirds", when)
		}
		marked := map[string]int{}
		for _, en := range s.GetEntries() {
			marked[en.GetCurveKey()]++
		}
		if marked["semaglutide-oral"] != 1 || marked["custom:"+bare.GetId()] != 1 || marked["semaglutide-injection"] != 5 {
			t.Errorf("%s: markers by curve %v", when, marked)
		}
	}
	check("running")
	if _, err := e.client.PauseSchedule(context.Background(), as(tk, &apiv1.PauseScheduleRequest{MedicationId: oz.GetId()})); err != nil {
		t.Fatal(err)
	}
	check("paused")
}

func TestLevelsNoThirdsBeyondTheAttributionWindow(t *testing.T) {
	now := utc("2026-12-16 12:00")
	e, _, tk := weightEnv(t, now, "UTC")
	req := customMed("Fortnightly", apiv1.Route_ROUTE_INJECTION, "mg")
	req.GetCustom().HalfLifeHours, req.GetCustom().TimeToPeakHours = proto.Float64(120), proto.Float64(24)
	med := addMed(t, e, tk, req)
	T := now.Add(-10 * day)
	put(t, e, tk, putReq(med.GetId(), 14, T.Format(time.DateOnly), "09:00", step(100, 0)))
	logDose(t, e, tk, doseAt(med.GetId(), T, 100, apiv1.Site_SITE_THIGH_LEFT))
	logEffects(t, e, tk, effectAt(T.Add(day), apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA))
	s := levelsWithEffects(t, e, tk, apiv1.LevelRange_LEVEL_RANGE_MONTH).GetSideEffects()
	key := "custom:" + med.GetId()
	if th := thirdsOf(s, key); th != nil {
		t.Errorf("a 14-day interval has thirds: %v", th)
	}
	if len(s.GetEntries()) != 1 || s.GetEntries()[0].GetCurveKey() != key {
		t.Errorf("the entry is not marked on its curve: %v", s.GetEntries())
	}
}

func TestLevelsSideEffectsKeepOwnNames(t *testing.T) {
	now := utc("2026-12-16 12:00")
	e, _, tk := weightEnv(t, now, "UTC")
	med := addMed(t, e, tk, catalogMed("tirzepatide-injection", "Mounjaro"))
	logDose(t, e, tk, doseAt(med.GetId(), now.Add(-5*day), 2500, apiv1.Site_SITE_THIGH_LEFT))
	types := putTypes(t, e, tk, "Brain fog")
	logEffects(t, e, tk, ownAt(now.Add(-4*day), types[0].GetId()))
	s := levelsWithEffects(t, e, tk, apiv1.LevelRange_LEVEL_RANGE_MONTH).GetSideEffects()
	if len(s.GetEntries()) != 1 || s.GetEntries()[0].GetSideEffect().GetName() != "Brain fog" {
		t.Fatalf("entries %v, want the own name", s.GetEntries())
	}
	th := thirdsOf(s, "tirzepatide-injection")
	if th == nil || len(th.GetEffects()) != 1 || th.GetEffects()[0].GetName() != "Brain fog" ||
		th.GetEffects()[0].GetEffect().GetTypeId() != types[0].GetId() || th.GetEffects()[0].GetEarly() != 1 {
		t.Errorf("thirds %v, want the own name in early", th)
	}
}
