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
	customDisclaimer = "Estimated from the doses you logged and the half-life and time to peak you entered."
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
	if c.GetName() != "semaglutide" {
		t.Errorf("curve named %q, want the generic name when the brands differ", c.GetName())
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
	if s.GetCustomDisclaimer() != customDisclaimer || s.GetDisclaimer() != disclaimer {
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

func TestLevelsRefusesAnUnspecifiedRange(t *testing.T) {
	e, _, tk := weightEnv(t, utc("2026-12-16 12:00"), "UTC")
	_, err := e.client.GetLevels(context.Background(), as(tk, &apiv1.GetLevelsRequest{}))
	if connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("no range: %v, want invalid_argument", err)
	}
}
