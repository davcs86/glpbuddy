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
