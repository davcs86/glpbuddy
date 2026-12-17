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

// Where says where w stands against the band and how far outside it, compared in hundredths of a pound for a band
// typed in pounds, else in grams; both edges are inside. Outside, neither column of the distance is zero.
func (b Band) Where(w units.Mass) (Position, units.Mass) {
	lo, hi := b.Low(), b.High()
	v, l, h := w.Grams, lo.Grams, hi.Grams
	if b.Pounds {
		v, l, h = w.CentiPounds, lo.CentiPounds, hi.CentiPounds
	}
	switch {
	case v > h:
		return Above, b.distance(v - h)
	case v < l:
		return Below, b.distance(l - v)
	}
	return Inside, units.Mass{}
}

// distance is d in the compared column with the other column derived from it, each at least 1.
func (b Band) distance(d int64) units.Mass {
	m := units.FromGrams(d)
	if b.Pounds {
		m = units.FromCentiPounds(d)
	}
	return units.Mass{Grams: max(m.Grams, 1), CentiPounds: max(m.CentiPounds, 1)}
}

// Reached reports whether any trend value is on the goal's side of the starting weight: at or below the goal when the
// start is above it, at or above when below, any value when they are equal.
func Reached(trendGrams []int64, startingGrams, goalGrams int64) bool {
	for _, t := range trendGrams {
		switch {
		case startingGrams > goalGrams && t <= goalGrams, startingGrams < goalGrams && t >= goalGrams, startingGrams == goalGrams:
			return true
		}
	}
	return false
}

// Share is how many of the weights are inside the band.
func Share(days []units.Mass, b Band) int {
	n := 0
	for _, w := range days {
		if p, _ := b.Where(w); p == Inside {
			n++
		}
	}
	return n
}
