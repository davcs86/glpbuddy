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
