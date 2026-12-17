package maintenance_test

import (
	"testing"

	"github.com/davcs86/glpbuddy/api/internal/maintenance"
	"github.com/davcs86/glpbuddy/api/internal/units"
)

func TestBandEdges(t *testing.T) {
	b := maintenance.Band{Centre: units.Mass{Grams: 80000, CentiPounds: 17637}, Half: units.Mass{Grams: 2000, CentiPounds: 441}}
	if lo, hi := b.Low(), b.High(); lo != (units.Mass{Grams: 78000, CentiPounds: 17196}) || hi != (units.Mass{Grams: 82000, CentiPounds: 18078}) {
		t.Fatalf("low %v, high %v; want 78000/17196 and 82000/18078", lo, hi)
	}
	p := maintenance.Band{Centre: units.FromCentiPounds(15000), Half: units.FromCentiPounds(500), Pounds: true}
	if lo, hi := p.Low(), p.High(); lo.CentiPounds != 14500 || hi.CentiPounds != 15500 {
		t.Fatalf("low %v, high %v; want 14500 and 15500 centi-pounds", lo, hi)
	}
}

func TestWhere(t *testing.T) {
	b := maintenance.Band{Centre: units.FromGrams(80000), Half: units.FromGrams(2000)}
	for _, c := range []struct {
		grams int64
		pos   maintenance.Position
		dist  int64
	}{{78000, maintenance.Inside, 0}, {82000, maintenance.Inside, 0}, {82500, maintenance.Above, 500}, {77000, maintenance.Below, 1000}} {
		pos, d := b.Where(units.FromGrams(c.grams))
		if pos != c.pos || d.Grams != c.dist {
			t.Errorf("%d g: %v by %d, want %v by %d", c.grams, pos, d.Grams, c.pos, c.dist)
		}
	}
	p := maintenance.Band{Centre: units.FromCentiPounds(15000), Half: units.FromCentiPounds(500), Pounds: true}
	if pos, d := p.Where(units.FromCentiPounds(14499)); pos != maintenance.Below || d.CentiPounds != 1 {
		t.Errorf("14499 centi-pounds: %v by %d, want below by 1", pos, d.CentiPounds)
	}
}

func TestReached(t *testing.T) {
	for _, c := range []struct {
		name        string
		trend       []int64
		start, goal int64
		want        bool
	}{
		{"falling, not yet", []int64{84000, 80500}, 85000, 80000, false},
		{"falling, on the goal", []int64{84000, 80000}, 85000, 80000, true},
		{"falling, past the goal", []int64{79000, 81000}, 85000, 80000, true},
		{"rising, not yet", []int64{60500, 64900}, 60000, 65000, false},
		{"rising, on the goal", []int64{62000, 65000}, 60000, 65000, true},
		{"start on the goal", []int64{70000}, 70000, 70000, true},
		{"no trend", nil, 85000, 80000, false},
	} {
		if got := maintenance.Reached(c.trend, c.start, c.goal); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestShare(t *testing.T) {
	b := maintenance.Band{Centre: units.FromGrams(80000), Half: units.FromGrams(2000)}
	var days []units.Mass
	for _, g := range []int64{78000, 79000, 82000, 82001, 77999} {
		days = append(days, units.FromGrams(g))
	}
	if got := maintenance.Share(days, b); got != 3 {
		t.Fatalf("Share = %d, want 3", got)
	}
}

func TestWhereOutsideIsNeverZero(t *testing.T) {
	kg := maintenance.Band{Centre: units.FromGrams(80000), Half: units.FromGrams(2000)}
	lb := maintenance.Band{Centre: units.FromCentiPounds(15000), Half: units.FromCentiPounds(500), Pounds: true}
	mixed := maintenance.Band{Centre: units.FromCentiPounds(15000), Half: units.FromGrams(610), Pounds: true}
	for _, c := range []struct {
		name string
		b    maintenance.Band
		w    units.Mass
		pos  maintenance.Position
	}{
		{"kg band, 1 g above", kg, units.FromGrams(82001), maintenance.Above},
		{"kg band, 1 g below", kg, units.FromGrams(77999), maintenance.Below},
		{"lb band, 1 centi-pound below", lb, units.FromCentiPounds(14499), maintenance.Below},
		{"lb band, a kg weight 1 centi-pound above", mixed, units.FromGrams(68649), maintenance.Above},
	} {
		pos, d := c.b.Where(c.w)
		if pos != c.pos || d.Grams <= 0 || d.CentiPounds <= 0 {
			t.Errorf("%s: %v by %+v, want %v by more than zero in both columns", c.name, pos, d, c.pos)
		}
	}
}

func TestWhereDerivedColumnRoundsAwayFromZero(t *testing.T) {
	kg := maintenance.Band{Centre: units.FromGrams(80000), Half: units.FromGrams(2000)}
	lb := maintenance.Band{Centre: units.FromCentiPounds(15000), Half: units.FromCentiPounds(500), Pounds: true}
	for _, c := range []struct {
		name string
		b    maintenance.Band
		w    units.Mass
		want units.Mass
	}{
		{"kg band, 5 g above: 1.10 centi-pounds", kg, units.FromGrams(82005), units.Mass{Grams: 5, CentiPounds: 2}},
		{"lb band, 53 centi-pounds above: 240.40 g", lb, units.FromCentiPounds(15553), units.Mass{Grams: 241, CentiPounds: 53}},
		{"kg band, 10 g above: 2.20 centi-pounds", kg, units.FromGrams(82010), units.Mass{Grams: 10, CentiPounds: 3}},
		{"kg band, a whole number of centi-pounds", kg, units.FromGrams(82000 + 45359237), units.Mass{Grams: 45359237, CentiPounds: 10_000_000}},
		{"lb band, a whole number of grams", lb, units.FromCentiPounds(15500 + 10_000_000), units.Mass{Grams: 45359237, CentiPounds: 10_000_000}},
	} {
		if _, d := c.b.Where(c.w); d != c.want {
			t.Errorf("%s: by %+v, want %+v", c.name, d, c.want)
		}
	}
}
