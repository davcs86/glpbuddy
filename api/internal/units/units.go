// Package units converts a weight or a height typed in one unit into the other stored column (design spec 6.2). It is
// called at save and at edit, and for values derived from the metric columns; nothing else converts.
package units

// Mass is a weight in grams and in hundredths of a pound; a change may be negative.
type Mass struct{ Grams, CentiPounds int64 }

// Length is a height in millimetres and in hundredths of an inch.
type Length struct{ Millimetres, CentiInches int64 }

// Volume is an amount of water in millilitres and in hundredths of a US fluid ounce.
type Volume struct{ Millilitres, CentiFluidOunces int64 }

// One pound is 453.59237 g, so a hundredth is 45359237 / 10^7 g; one inch is 25.4 mm.
const (
	centiPoundNano = 45359237
	centiPoundDen  = 10_000_000
)

// round is n / d rounded half away from zero; d > 0.
func round(n, d int64) int64 {
	if n < 0 {
		return -round(-n, d)
	}
	return (2*n + d) / (2 * d)
}

// away is n / d rounded away from zero; d > 0.
func away(n, d int64) int64 {
	if n < 0 {
		return -away(-n, d)
	}
	return (n + d - 1) / d
}

// One US fluid ounce is 29.5735 ml, so a hundredth is 295735 / 10^6 ml.
const (
	centiFlozMicro = 295735
	centiFlozDen   = 1_000_000
)

// FromGrams is g with its pounds derived.
func FromGrams(g int64) Mass {
	return Mass{Grams: g, CentiPounds: round(g*centiPoundDen, centiPoundNano)}
}

// FromCentiPounds is c hundredths of a pound with its grams derived.
func FromCentiPounds(c int64) Mass {
	return Mass{Grams: round(c*centiPoundNano, centiPoundDen), CentiPounds: c}
}

// AwayFromGrams is g with its pounds derived, rounded away from zero, for a distance that must not shrink.
func AwayFromGrams(g int64) Mass {
	return Mass{Grams: g, CentiPounds: away(g*centiPoundDen, centiPoundNano)}
}

// AwayFromCentiPounds is c hundredths of a pound with its grams derived, rounded away from zero.
func AwayFromCentiPounds(c int64) Mass {
	return Mass{Grams: away(c*centiPoundNano, centiPoundDen), CentiPounds: c}
}

// FromMillimetres is mm with its inches derived.
func FromMillimetres(mm int64) Length {
	return Length{Millimetres: mm, CentiInches: round(mm*1000, 254)}
}

// FromCentiInches is ci hundredths of an inch with its millimetres derived.
func FromCentiInches(ci int64) Length {
	return Length{Millimetres: round(ci*254, 1000), CentiInches: ci}
}

// FromMillilitres is ml with its US fluid ounces derived.
func FromMillilitres(ml int64) Volume {
	return Volume{Millilitres: ml, CentiFluidOunces: round(ml*centiFlozDen, centiFlozMicro)}
}

// FromCentiFluidOunces is c hundredths of a US fluid ounce with its millilitres derived.
func FromCentiFluidOunces(c int64) Volume {
	return Volume{Millilitres: round(c*centiFlozMicro, centiFlozDen), CentiFluidOunces: c}
}
