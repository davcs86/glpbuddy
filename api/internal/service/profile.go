package service

import (
	"errors"
	"strings"
	"time"

	"connectrpc.com/connect"

	"github.com/davcs86/glpbuddy/api/internal/maintenance"
	"github.com/davcs86/glpbuddy/api/internal/schedule"
	"github.com/davcs86/glpbuddy/api/internal/store"
	"github.com/davcs86/glpbuddy/api/internal/units"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

var (
	weightUnits = map[apiv1.WeightUnit]string{apiv1.WeightUnit_WEIGHT_UNIT_KG: "kg", apiv1.WeightUnit_WEIGHT_UNIT_LB: "lb",
		apiv1.WeightUnit_WEIGHT_UNIT_ST_LB: "st_lb"}
	heightUnits = map[apiv1.HeightUnit]string{apiv1.HeightUnit_HEIGHT_UNIT_CM: "cm", apiv1.HeightUnit_HEIGHT_UNIT_FT_IN: "ft_in"}
	waterUnits  = map[apiv1.WaterUnit]string{apiv1.WaterUnit_WATER_UNIT_ML: "ml", apiv1.WaterUnit_WATER_UNIT_FLOZ: "floz"}
)

// validZone accepts an IANA zone name the binary's zone data knows; "Local" and paths are not zone names.
func validZone(name string) bool {
	if name == "Local" || strings.Contains(name, "..") || strings.HasPrefix(name, "/") {
		return false
	}
	_, err := time.LoadLocation(name)
	return err == nil
}

// profileFrom is the settings as a stored profile; maintenance mode turned on takes the local day of now in the
// settings' zone, which the store keeps when it was already on.
func profileFrom(s *apiv1.ProfileSettings, now time.Time) (store.Profile, error) {
	if !validZone(s.GetTimeZone()) {
		return store.Profile{}, connect.NewError(connect.CodeInvalidArgument, errors.New("time_zone: not a time zone"))
	}
	p := store.Profile{DisplayName: s.GetDisplayName(), TimeZone: s.GetTimeZone(),
		WeightUnit: weightUnits[s.GetWeightUnit()], HeightUnit: heightUnits[s.GetHeightUnit()],
		WaterUnit: waterUnits[s.GetWaterUnit()]}
	if h := s.GetHeight(); h != nil {
		l, typed := lengthFrom(h)
		p.HeightMM, p.HeightCentiInches, p.HeightTyped = l.Millimetres, l.CentiInches, typed
	}
	if g := s.GetGoalWeight(); g != nil {
		m, typed := massFrom(g)
		p.GoalGrams, p.GoalCentiPounds, p.GoalTyped = m.Grams, m.CentiPounds, typed
	}
	targetsFrom(s.GetTargets(), &p)
	if m := s.GetMaintenance(); m != nil {
		loc, _ := time.LoadLocation(s.GetTimeZone())
		p.MaintenanceSince = schedule.DateOf(now, loc).String()
		centre, centreTyped := massFrom(m.GetCentre())
		half, halfTyped := bandWidthFrom(m.GetHalfWidth())
		p.BandCentreGrams, p.BandCentreCentiPounds, p.BandCentreTyped = centre.Grams, centre.CentiPounds, centreTyped
		p.BandHalfGrams, p.BandHalfCentiPounds, p.BandHalfTyped = half.Grams, half.CentiPounds, halfTyped
	}
	if s.GetMaintenanceOfferDismissed() {
		p.OfferDismissedAt = now.Unix()
	}
	return p, nil
}

// bandWidthFrom is a typed half-width both ways, and the unit it was typed in.
func bandWidthFrom(in *apiv1.BandWidthInput) (units.Mass, string) {
	if c, ok := in.GetValue().(*apiv1.BandWidthInput_CentiPounds); ok {
		return units.FromCentiPounds(c.CentiPounds), "lb"
	}
	return units.FromGrams(in.GetGrams()), "kg"
}

// bandOf is the stored band, false while maintenance mode is off.
func bandOf(p store.Profile) (maintenance.Band, bool) {
	if p.MaintenanceSince == "" {
		return maintenance.Band{}, false
	}
	return maintenance.Band{Centre: units.Mass{Grams: p.BandCentreGrams, CentiPounds: p.BandCentreCentiPounds},
		Half: units.Mass{Grams: p.BandHalfGrams, CentiPounds: p.BandHalfCentiPounds}, Pounds: p.BandCentreTyped == "lb"}, true
}

// maintenanceMsg is the stored maintenance mode with its edges computed now; nil while off.
func maintenanceMsg(p store.Profile) *apiv1.Maintenance {
	b, ok := bandOf(p)
	if !ok {
		return nil
	}
	return &apiv1.Maintenance{SinceDate: p.MaintenanceSince, Centre: massMsg(b.Centre),
		CentreTypedUnit: typedWeightUnit(p.BandCentreTyped), HalfWidth: massMsg(b.Half),
		HalfWidthTypedUnit: typedWeightUnit(p.BandHalfTyped), Low: massMsg(b.Low()), High: massMsg(b.High())}
}

// lengthFrom is a typed height both ways, and the unit it was typed in.
func lengthFrom(in *apiv1.LengthInput) (units.Length, string) {
	if ci, ok := in.GetValue().(*apiv1.LengthInput_CentiInches); ok {
		return units.FromCentiInches(ci.CentiInches), "in"
	}
	return units.FromMillimetres(in.GetMillimetres()), "cm"
}

// massFrom is a typed weight both ways, and the unit it was typed in; stones arrive as pounds.
func massFrom(in *apiv1.MassInput) (units.Mass, string) {
	if c, ok := in.GetValue().(*apiv1.MassInput_CentiPounds); ok {
		return units.FromCentiPounds(c.CentiPounds), "lb"
	}
	return units.FromGrams(in.GetGrams()), "kg"
}

// typedWeightUnit is a stored typed unit (kg or lb) on the wire.
func typedWeightUnit(typed string) apiv1.WeightUnit {
	if typed == "lb" {
		return apiv1.WeightUnit_WEIGHT_UNIT_LB
	}
	return apiv1.WeightUnit_WEIGHT_UNIT_KG
}

func massMsg(m units.Mass) *apiv1.Mass {
	return &apiv1.Mass{Grams: m.Grams, CentiPounds: m.CentiPounds}
}

func reverse[K comparable](m map[K]string, v string) K {
	for k, name := range m {
		if name == v {
			return k
		}
	}
	var zero K
	return zero
}

func profileMsg(p store.Profile) *apiv1.Profile {
	msg := &apiv1.Profile{DisplayName: p.DisplayName, TimeZone: p.TimeZone,
		WeightUnit: reverse(weightUnits, p.WeightUnit), HeightUnit: reverse(heightUnits, p.HeightUnit),
		WaterUnit: reverse(waterUnits, p.WaterUnit)}
	if p.HeightTyped != "" {
		msg.Height = &apiv1.Length{Millimetres: p.HeightMM, CentiInches: p.HeightCentiInches}
		msg.HeightTypedUnit = apiv1.HeightUnit_HEIGHT_UNIT_CM
		if p.HeightTyped == "in" {
			msg.HeightTypedUnit = apiv1.HeightUnit_HEIGHT_UNIT_FT_IN
		}
	}
	if p.GoalTyped != "" {
		msg.GoalWeight = massMsg(units.Mass{Grams: p.GoalGrams, CentiPounds: p.GoalCentiPounds})
		msg.GoalTypedUnit = typedWeightUnit(p.GoalTyped)
	}
	msg.Targets = targetsMsg(p)
	msg.Maintenance = maintenanceMsg(p)
	msg.MaintenanceOfferDismissed = p.OfferDismissedAt != 0
	return msg
}
