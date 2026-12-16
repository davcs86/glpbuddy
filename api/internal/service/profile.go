package service

import (
	"errors"
	"strings"
	"time"

	"connectrpc.com/connect"

	"github.com/davcs86/glpbuddy/api/internal/store"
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

func profileFrom(s *apiv1.ProfileSettings) (store.Profile, error) {
	if !validZone(s.GetTimeZone()) {
		return store.Profile{}, connect.NewError(connect.CodeInvalidArgument, errors.New("time_zone: not a time zone"))
	}
	return store.Profile{DisplayName: s.GetDisplayName(), TimeZone: s.GetTimeZone(),
		WeightUnit: weightUnits[s.GetWeightUnit()], HeightUnit: heightUnits[s.GetHeightUnit()],
		WaterUnit: waterUnits[s.GetWaterUnit()]}, nil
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
	return &apiv1.Profile{DisplayName: p.DisplayName, TimeZone: p.TimeZone,
		WeightUnit: reverse(weightUnits, p.WeightUnit), HeightUnit: reverse(heightUnits, p.HeightUnit),
		WaterUnit: reverse(waterUnits, p.WaterUnit)}
}
