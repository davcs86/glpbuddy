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

func TestVolumeConversions(t *testing.T) {
	cases := []struct {
		name      string
		got, want units.Volume
	}{
		{"250 ml", units.FromMillilitres(250), units.Volume{Millilitres: 250, CentiFluidOunces: 845}},
		{"500 ml", units.FromMillilitres(500), units.Volume{Millilitres: 500, CentiFluidOunces: 1691}},
		{"1 ml", units.FromMillilitres(1), units.Volume{Millilitres: 1, CentiFluidOunces: 3}},
		{"10000 ml", units.FromMillilitres(10000), units.Volume{Millilitres: 10000, CentiFluidOunces: 33814}},
		{"8 fl oz", units.FromCentiFluidOunces(800), units.Volume{Millilitres: 237, CentiFluidOunces: 800}},
		{"16 fl oz", units.FromCentiFluidOunces(1600), units.Volume{Millilitres: 473, CentiFluidOunces: 1600}},
		{"0.04 fl oz", units.FromCentiFluidOunces(4), units.Volume{Millilitres: 1, CentiFluidOunces: 4}},
		{"338.14 fl oz", units.FromCentiFluidOunces(33814), units.Volume{Millilitres: 10000, CentiFluidOunces: 33814}},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, c.got, c.want)
		}
	}
}

func TestConversionsAwayFromZero(t *testing.T) {
	cases := []struct {
		name      string
		got, want units.Mass
	}{
		{"5 g is 1.10 centi-pounds", units.AwayFromGrams(5), units.Mass{Grams: 5, CentiPounds: 2}},
		{"a loss of 5 g", units.AwayFromGrams(-5), units.Mass{Grams: -5, CentiPounds: -2}},
		{"53 centi-pounds is 240.40 g", units.AwayFromCentiPounds(53), units.Mass{Grams: 241, CentiPounds: 53}},
		{"a whole number of centi-pounds", units.AwayFromGrams(45359237), units.Mass{Grams: 45359237, CentiPounds: 10_000_000}},
		{"a whole number of grams", units.AwayFromCentiPounds(10_000_000), units.Mass{Grams: 45359237, CentiPounds: 10_000_000}},
		{"zero", units.AwayFromGrams(0), units.Mass{}},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, c.got, c.want)
		}
	}
}
