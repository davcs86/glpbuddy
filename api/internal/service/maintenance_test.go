package service_test

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"

	"github.com/davcs86/glpbuddy/api/internal/schedule"
	"github.com/davcs86/glpbuddy/api/internal/weight"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

func halfGrams(g int64) *apiv1.BandWidthInput {
	return &apiv1.BandWidthInput{Value: &apiv1.BandWidthInput_Grams{Grams: g}}
}

func halfCentiPounds(c int64) *apiv1.BandWidthInput {
	return &apiv1.BandWidthInput{Value: &apiv1.BandWidthInput_CentiPounds{CentiPounds: c}}
}

func withBand(s *apiv1.ProfileSettings, centre *apiv1.MassInput, half *apiv1.BandWidthInput) *apiv1.ProfileSettings {
	s.Maintenance = &apiv1.MaintenanceInput{Centre: centre, HalfWidth: half}
	return s
}

func updateSettings(t *testing.T, e env, tk string, s *apiv1.ProfileSettings) (*apiv1.Profile, error) {
	t.Helper()
	res, err := e.client.UpdateProfile(context.Background(), as(tk, &apiv1.UpdateProfileRequest{Settings: s}))
	if err != nil {
		return nil, err
	}
	return res.Msg.GetProfile(), nil
}

func mustUpdate(t *testing.T, e env, tk string, s *apiv1.ProfileSettings) *apiv1.Profile {
	t.Helper()
	p, err := updateSettings(t, e, tk, s)
	if err != nil {
		t.Fatalf("update profile: %v", err)
	}
	return p
}

func TestMaintenanceRoundTrip(t *testing.T) {
	e, c, tk := weightEnv(t, utc("2026-11-02 10:00"), "Europe/Madrid")
	p := mustUpdate(t, e, tk, withBand(settings("Europe/Madrid"), grams(80000), halfGrams(2000)))
	m := p.GetMaintenance()
	if m.GetSinceDate() != "2026-11-02" || mass(m.GetCentre()) != [2]int64{80000, 17637} || mass(m.GetHalfWidth()) != [2]int64{2000, 441} ||
		m.GetCentreTypedUnit() != apiv1.WeightUnit_WEIGHT_UNIT_KG || m.GetHalfWidthTypedUnit() != apiv1.WeightUnit_WEIGHT_UNIT_KG ||
		mass(m.GetLow()) != [2]int64{78000, 17196} || mass(m.GetHigh()) != [2]int64{82000, 18078} {
		t.Fatalf("maintenance %v", m)
	}
	got, err := e.client.GetProfile(context.Background(), as(tk, &apiv1.GetProfileRequest{}))
	if err != nil || got.Msg.GetProfile().GetMaintenance().GetSinceDate() != "2026-11-02" {
		t.Fatalf("get profile: %v, %v", got, err)
	}

	m = mustUpdate(t, e, tk, withBand(settings("Europe/Madrid"), centiPounds(15000), halfCentiPounds(500))).GetMaintenance()
	if m.GetCentreTypedUnit() != apiv1.WeightUnit_WEIGHT_UNIT_LB || m.GetHalfWidthTypedUnit() != apiv1.WeightUnit_WEIGHT_UNIT_LB ||
		m.GetLow().GetCentiPounds() != 14500 || m.GetHigh().GetCentiPounds() != 15500 || m.GetSinceDate() != "2026-11-02" {
		t.Fatalf("pounds band %v", m)
	}

	if p := mustUpdate(t, e, tk, settings("Europe/Madrid")); p.GetMaintenance() != nil {
		t.Fatalf("maintenance %v, want unset", p.GetMaintenance())
	}
	var since, typed1, typed2 *string
	var g1, g2, g3, g4 *int64
	if err := e.db.Reader().QueryRow(`SELECT maintenance_since, maintenance_centre_grams, maintenance_centre_centi_pounds,
		maintenance_half_grams, maintenance_half_centi_pounds, maintenance_centre_typed, maintenance_half_typed FROM profiles`).
		Scan(&since, &g1, &g2, &g3, &g4, &typed1, &typed2); err != nil {
		t.Fatal(err)
	}
	if since != nil || g1 != nil || g2 != nil || g3 != nil || g4 != nil || typed1 != nil || typed2 != nil {
		t.Fatal("want every maintenance column NULL once off")
	}

	c.set(utc("2026-11-05 10:00"))
	if m := mustUpdate(t, e, tk, withBand(settings("Europe/Madrid"), grams(80000), halfGrams(2000))).GetMaintenance(); m.GetSinceDate() != "2026-11-05" {
		t.Fatalf("on again since %q, want 2026-11-05", m.GetSinceDate())
	}

	// A new profile with a band is on since today.
	e2, _, tk2 := scheduleEnv(t, utc("2026-11-03 10:00"))
	res, err := e2.client.CreateProfile(context.Background(), as(tk2, &apiv1.CreateProfileRequest{
		Settings: withBand(settings("Europe/Madrid"), grams(70000), halfGrams(1500))}))
	if err != nil || res.Msg.GetProfile().GetMaintenance().GetSinceDate() != "2026-11-03" {
		t.Fatalf("create with a band: %v, %v", res, err)
	}
}

func TestMaintenanceKeptOnEdit(t *testing.T) {
	e, c, tk := weightEnv(t, utc("2026-11-02 10:00"), "Europe/Madrid")
	on := withBand(settings("Europe/Madrid"), grams(80000), halfGrams(2000))
	on.MaintenanceOfferDismissed = true
	mustUpdate(t, e, tk, on)
	var first int64
	if err := e.db.Reader().QueryRow(`SELECT maintenance_offer_dismissed_at FROM profiles`).Scan(&first); err != nil || first != utc("2026-11-02 10:00").Unix() {
		t.Fatalf("dismissed at %d (%v), want the 2 Nov instant", first, err)
	}

	c.set(utc("2026-11-09 10:00"))
	again := withBand(settings("Europe/Lisbon"), grams(80000), halfGrams(3000))
	again.MaintenanceOfferDismissed = true
	p := mustUpdate(t, e, tk, again)
	if p.GetMaintenance().GetSinceDate() != "2026-11-02" || !p.GetMaintenanceOfferDismissed() {
		t.Fatalf("since %q dismissed %v, want 2026-11-02 and true", p.GetMaintenance().GetSinceDate(), p.GetMaintenanceOfferDismissed())
	}
	var at int64
	if err := e.db.Reader().QueryRow(`SELECT maintenance_offer_dismissed_at FROM profiles`).Scan(&at); err != nil || at != first {
		t.Fatalf("dismissed at %d (%v), want it kept at %d", at, err, first)
	}

	off := settings("Europe/Lisbon")
	if p := mustUpdate(t, e, tk, off); p.GetMaintenanceOfferDismissed() || p.GetMaintenance() != nil {
		t.Fatalf("profile %v, want undismissed and off", p)
	}
	var n *int64
	if err := e.db.Reader().QueryRow(`SELECT maintenance_offer_dismissed_at FROM profiles`).Scan(&n); err != nil || n != nil {
		t.Fatalf("dismissed at %v (%v), want NULL", n, err)
	}
}

func TestMaintenanceSinceIsTheLocalDay(t *testing.T) {
	e, _, tk := weightEnv(t, utc("2026-11-01 11:30"), "Pacific/Auckland")
	p := mustUpdate(t, e, tk, withBand(settings("Pacific/Auckland"), grams(80000), halfGrams(2000)))
	if got := p.GetMaintenance().GetSinceDate(); got != "2026-11-02" {
		t.Fatalf("since %q, want the local day 2026-11-02", got)
	}
}

func TestMaintenanceBounds(t *testing.T) {
	e, _, tk := weightEnv(t, utc("2026-11-02 10:00"), "Europe/Madrid")
	bad := map[string]*apiv1.ProfileSettings{
		"99 g":              withBand(settings("UTC"), grams(80000), halfGrams(99)),
		"20001 g":           withBand(settings("UTC"), grams(80000), halfGrams(20001)),
		"21 centi-pounds":   withBand(settings("UTC"), centiPounds(15000), halfCentiPounds(21)),
		"4410 centi-pounds": withBand(settings("UTC"), centiPounds(15000), halfCentiPounds(4410)),
		"no half-width":     withBand(settings("UTC"), grams(80000), nil),
		"centre 19999 g":    withBand(settings("UTC"), grams(19999), halfGrams(2000)),
	}
	for name, s := range bad {
		if _, err := updateSettings(t, e, tk, s); connect.CodeOf(err) != connect.CodeInvalidArgument {
			t.Errorf("%s: %v, want invalid_argument", name, err)
		}
	}
	for name, s := range map[string]*apiv1.ProfileSettings{
		"100 g": withBand(settings("UTC"), grams(80000), halfGrams(100)), "20000 g": withBand(settings("UTC"), grams(80000), halfGrams(20000)),
		"22": withBand(settings("UTC"), centiPounds(15000), halfCentiPounds(22)), "4409": withBand(settings("UTC"), centiPounds(15000), halfCentiPounds(4409)),
	} {
		if _, err := updateSettings(t, e, tk, s); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func bandEnv(t *testing.T) (env, *clock, string) {
	t.Helper()
	e, c, tk := weightEnv(t, utc("2026-11-02 10:00"), "UTC")
	s := withBand(settings("UTC"), grams(80000), halfGrams(2000))
	s.GoalWeight = grams(75000)
	mustUpdate(t, e, tk, s)
	return e, c, tk
}

func homeWeightOf(t *testing.T, e env, tk string) *apiv1.HomeWeight {
	t.Helper()
	res, err := e.client.GetHome(context.Background(), as(tk, &apiv1.GetHomeRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	return res.Msg.GetWeight()
}

func checkBand(t *testing.T, b *apiv1.BandStatus, pos apiv1.BandPosition, dist int64) {
	t.Helper()
	if b == nil || mass(b.GetLow()) != [2]int64{78000, 17196} || mass(b.GetHigh()) != [2]int64{82000, 18078} || b.GetPosition() != pos {
		t.Fatalf("band %v, want 78000..82000 %v", b, pos)
	}
	if dist == 0 && b.GetDistance() != nil || dist != 0 && b.GetDistance().GetGrams() != dist {
		t.Fatalf("band distance %v, want %d", b.GetDistance(), dist)
	}
}

func TestWeightSeriesBand(t *testing.T) {
	e, c, tk := bandEnv(t)
	if b := series(t, e, tk, apiv1.WeightRange_WEIGHT_RANGE_WEEK, "").GetBand(); b.GetPosition() != apiv1.BandPosition_BAND_POSITION_UNSPECIFIED ||
		b.GetDistance() != nil || mass(b.GetLow()) != [2]int64{78000, 17196} {
		t.Fatalf("no weight: band %v, want the edges alone", b)
	}
	step := func(h time.Duration, g int64) *apiv1.GetWeightSeriesResponse {
		logWeight(t, e, tk, weighed(c.now().Add(-h), grams(g)))
		return series(t, e, tk, apiv1.WeightRange_WEIGHT_RANGE_WEEK, "")
	}
	r := step(time.Hour, 81000)
	checkBand(t, r.GetBand(), apiv1.BandPosition_BAND_POSITION_INSIDE, 0)
	if mass(r.GetGoalDistance())[0] != 6000 {
		t.Fatalf("goal distance %v, want 6000", r.GetGoalDistance())
	}
	checkBand(t, step(30*time.Minute, 82500).GetBand(), apiv1.BandPosition_BAND_POSITION_ABOVE, 500)
	checkBand(t, step(10*time.Minute, 77000).GetBand(), apiv1.BandPosition_BAND_POSITION_BELOW, 1000)
	mustUpdate(t, e, tk, settings("UTC"))
	if b := series(t, e, tk, apiv1.WeightRange_WEIGHT_RANGE_WEEK, "").GetBand(); b != nil {
		t.Fatalf("off: band %v, want unset", b)
	}
}

func TestBandEdgeInTypedUnit(t *testing.T) {
	e, c, tk := weightEnv(t, utc("2026-11-02 10:00"), "UTC")
	s := withBand(settings("UTC"), centiPounds(15000), halfCentiPounds(500))
	s.WeightUnit = apiv1.WeightUnit_WEIGHT_UNIT_LB
	mustUpdate(t, e, tk, s)
	for i, w := range []struct {
		centi int64
		pos   apiv1.BandPosition
		dist  int64
	}{{14500, apiv1.BandPosition_BAND_POSITION_INSIDE, 0}, {14499, apiv1.BandPosition_BAND_POSITION_BELOW, 1}, {15500, apiv1.BandPosition_BAND_POSITION_INSIDE, 0}} {
		logWeight(t, e, tk, weighed(c.now().Add(-time.Duration(10-i)*time.Minute), centiPounds(w.centi)))
		b := series(t, e, tk, apiv1.WeightRange_WEIGHT_RANGE_WEEK, "").GetBand()
		if b.GetPosition() != w.pos || b.GetDistance().GetCentiPounds() != w.dist {
			t.Fatalf("%d centi-pounds: %v by %v, want %v by %d", w.centi, b.GetPosition(), b.GetDistance(), w.pos, w.dist)
		}
	}
}

func TestMaintenancePerWeek(t *testing.T) {
	e, c, tk := weightEnv(t, utc("2026-10-19 10:00"), "UTC")
	mustUpdate(t, e, tk, withBand(settings("UTC"), grams(80000), halfGrams(2000)))
	c.set(utc("2026-11-02 12:00"))
	day := utc("2026-10-01 08:00")
	for i := 0; i < 33; i++ {
		logWeight(t, e, tk, weighed(day.AddDate(0, 0, i), grams(90000-100*int64(i))))
	}
	r := series(t, e, tk, apiv1.WeightRange_WEIGHT_RANGE_SINCE_START, "")
	var since []*apiv1.WeightDay
	for _, d := range r.GetDays() {
		if d.GetDate() >= "2026-10-19" {
			since = append(since, d)
		}
	}
	var days []weight.Day
	for _, d := range since {
		date, ok := schedule.ParseDate(d.GetDate())
		if !ok {
			t.Fatal("bad date")
		}
		days = append(days, weight.Day{Date: date, TrendGrams: d.GetTrend().GetGrams()})
	}
	_, want, _ := weight.Changes(days)
	got := r.GetMaintenanceChangePerWeek().GetGrams()
	if got != want || got == 0 {
		t.Fatalf("maintenance per week %d, want %d", got, want)
	}
	w := series(t, e, tk, apiv1.WeightRange_WEIGHT_RANGE_WEEK, "")
	if w.GetChangePerWeek() == nil || w.GetMaintenanceChangePerWeek() == nil {
		t.Fatalf("week: change per week %v, maintenance %v", w.GetChangePerWeek(), w.GetMaintenanceChangePerWeek())
	}
	if w.GetChangePerWeek().GetGrams() != -700 {
		t.Fatalf("week change per week %d, want the week's -700", w.GetChangePerWeek().GetGrams())
	}

	// One weight since the date: unset.
	e2, c2, tk2 := weightEnv(t, utc("2026-10-19 10:00"), "UTC")
	mustUpdate(t, e2, tk2, withBand(settings("UTC"), grams(80000), halfGrams(2000)))
	c2.set(utc("2026-11-02 12:00"))
	logWeight(t, e2, tk2, weighed(utc("2026-10-10 08:00"), grams(90000)))
	logWeight(t, e2, tk2, weighed(utc("2026-10-25 08:00"), grams(89000)))
	if r := series(t, e2, tk2, apiv1.WeightRange_WEIGHT_RANGE_MONTH, ""); r.GetMaintenanceChangePerWeek() != nil {
		t.Fatalf("one weight since: %v, want unset", r.GetMaintenanceChangePerWeek())
	}
}

func TestHomeWeightBand(t *testing.T) {
	e, c, tk := bandEnv(t)
	if b := homeWeightOf(t, e, tk); b != nil {
		t.Fatalf("no weight: %v", b)
	}
	logWeight(t, e, tk, weighed(c.now().Add(-time.Hour), grams(81000)))
	checkBand(t, homeWeightOf(t, e, tk).GetBand(), apiv1.BandPosition_BAND_POSITION_INSIDE, 0)
	logWeight(t, e, tk, weighed(c.now().Add(-30*time.Minute), grams(82500)))
	checkBand(t, homeWeightOf(t, e, tk).GetBand(), apiv1.BandPosition_BAND_POSITION_ABOVE, 500)
	logWeight(t, e, tk, weighed(c.now().Add(-10*time.Minute), grams(77000)))
	checkBand(t, homeWeightOf(t, e, tk).GetBand(), apiv1.BandPosition_BAND_POSITION_BELOW, 1000)
	mustUpdate(t, e, tk, settings("UTC"))
	if homeWeightOf(t, e, tk).GetBand() != nil {
		t.Fatal("off: band set")
	}
}

var allRanges = []apiv1.WeightRange{apiv1.WeightRange_WEIGHT_RANGE_WEEK, apiv1.WeightRange_WEIGHT_RANGE_MONTH,
	apiv1.WeightRange_WEIGHT_RANGE_THREE_MONTHS, apiv1.WeightRange_WEIGHT_RANGE_SIX_MONTHS, apiv1.WeightRange_WEIGHT_RANGE_SINCE_START}

// wantOffer checks the offer on every range.
func wantOffer(t *testing.T, e env, tk string, want bool, what string) {
	t.Helper()
	for _, r := range allRanges {
		if got := series(t, e, tk, r, "").GetMaintenanceOffer(); got != want {
			t.Fatalf("%s: range %v offer %v, want %v", what, r, got, want)
		}
	}
}

// offerEnv has a goal, a dose on 1 Sep (the start) and a weight on 31 Aug.
func offerEnv(t *testing.T, startGrams, goalGrams int64) (env, *clock, string, *apiv1.ProfileSettings) {
	t.Helper()
	e, c, tk := weightEnv(t, utc("2026-09-22 12:00"), "UTC")
	s := settings("UTC")
	s.GoalWeight = grams(goalGrams)
	mustUpdate(t, e, tk, s)
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	logDose(t, e, tk, doseAt(med.GetId(), utc("2026-09-01 09:00"), 250, 0))
	logWeight(t, e, tk, weighed(utc("2026-08-31 08:00"), grams(startGrams)))
	return e, c, tk, s
}

func TestMaintenanceOffer(t *testing.T) {
	e, _, tk, s := offerEnv(t, 85000, 80000)
	logWeight(t, e, tk, weighed(utc("2026-09-10 08:00"), grams(80200)))
	wantOffer(t, e, tk, false, "trend 80200")
	logWeight(t, e, tk, weighed(utc("2026-09-20 08:00"), grams(79900)))
	wantOffer(t, e, tk, true, "trend 79900")
	logWeight(t, e, tk, weighed(utc("2026-09-21 08:00"), grams(82000)))
	wantOffer(t, e, tk, true, "weights back up")

	dismissed := settings("UTC")
	dismissed.GoalWeight, dismissed.MaintenanceOfferDismissed = s.GoalWeight, true
	mustUpdate(t, e, tk, dismissed)
	wantOffer(t, e, tk, false, "dismissed")

	on := settings("UTC")
	on.GoalWeight = s.GoalWeight
	mustUpdate(t, e, tk, on)
	wantOffer(t, e, tk, true, "dismissal cleared")
	mustUpdate(t, e, tk, withBand(on, grams(80000), halfGrams(2000)))
	wantOffer(t, e, tk, false, "maintenance on")

	mustUpdate(t, e, tk, settings("UTC"))
	wantOffer(t, e, tk, false, "no goal")
}

func TestOfferFollowsTheDirection(t *testing.T) {
	e, c, tk, _ := offerEnv(t, 60000, 65000)
	wantOffer(t, e, tk, false, "day one")
	logWeight(t, e, tk, weighed(utc("2026-09-10 08:00"), grams(61000)))
	logWeight(t, e, tk, weighed(utc("2026-09-20 08:00"), grams(64900)))
	wantOffer(t, e, tk, false, "trend 64900")
	c.set(utc("2026-10-10 12:00"))
	logWeight(t, e, tk, weighed(utc("2026-10-05 08:00"), grams(65000)))
	wantOffer(t, e, tk, true, "trend 65000")
}
