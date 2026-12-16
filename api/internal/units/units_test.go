package units_test

import (
	"testing"

	"github.com/davcs86/glpbuddy/api/internal/units"
)

func TestConversionsRound(t *testing.T) {
	cases := []struct {
		name      string
		got, want any
	}{
		{"80 kg", units.FromGrams(80000), units.Mass{Grams: 80000, CentiPounds: 17637}},
		{"176.40 lb", units.FromCentiPounds(17640), units.Mass{Grams: 80014, CentiPounds: 17640}},
		{"170.5 cm", units.FromMillimetres(1705), units.Length{Millimetres: 1705, CentiInches: 6713}},
		{"70 in", units.FromCentiInches(7000), units.Length{Millimetres: 1778, CentiInches: 7000}},
		{"a loss of 1 kg", units.FromGrams(-1000), units.Mass{Grams: -1000, CentiPounds: -220}},
		{"a gain of 0.5 lb", units.FromCentiPounds(50), units.Mass{Grams: 227, CentiPounds: 50}},
		{"a loss of 0.5 lb", units.FromCentiPounds(-50), units.Mass{Grams: -227, CentiPounds: -50}},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, c.got, c.want)
		}
	}
}
