package service_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"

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
