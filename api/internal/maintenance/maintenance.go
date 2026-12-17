// Package maintenance is the arithmetic of design spec 9.4's band: its edges from a centre and a half-width. It reads
// and writes nothing; nothing it returns is stored.
package maintenance

import "github.com/davcs86/glpbuddy/api/internal/units"

// Band is a centre and a half-width, each stored both ways; Pounds says the centre was typed in pounds.
type Band struct {
	Centre, Half units.Mass
	Pounds       bool
}

// Low is the centre less the half-width, column by column.
func (b Band) Low() units.Mass {
	return units.Mass{Grams: b.Centre.Grams - b.Half.Grams, CentiPounds: b.Centre.CentiPounds - b.Half.CentiPounds}
}

// High is the centre plus the half-width, column by column.
func (b Band) High() units.Mass {
	return units.Mass{Grams: b.Centre.Grams + b.Half.Grams, CentiPounds: b.Centre.CentiPounds + b.Half.CentiPounds}
}

// Position is where a weight stands against the band.
type Position int

const (
	Inside Position = iota + 1
	Above
	Below
)

// Where says where w stands against the band and how far outside it is, column by column (zero inside). The
// comparison is in hundredths of a pound for a band typed in pounds, else in grams; both edges are inside.
func (b Band) Where(w units.Mass) (Position, units.Mass) {
	lo, hi := b.Low(), b.High()
	v, l, h := w.Grams, lo.Grams, hi.Grams
	if b.Pounds {
		v, l, h = w.CentiPounds, lo.CentiPounds, hi.CentiPounds
	}
	switch {
	case v > h:
		return Above, units.Mass{Grams: max(w.Grams-hi.Grams, 0), CentiPounds: max(w.CentiPounds-hi.CentiPounds, 0)}
	case v < l:
		return Below, units.Mass{Grams: max(lo.Grams-w.Grams, 0), CentiPounds: max(lo.CentiPounds-w.CentiPounds, 0)}
	}
	return Inside, units.Mass{}
}
