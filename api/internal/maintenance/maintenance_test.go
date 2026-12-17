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
