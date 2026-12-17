// Package words holds the UI's words for the PDF; the PDF takes them from here and nowhere else.
package words

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"

	"github.com/davcs86/glpbuddy/api/internal/schedule"
	"github.com/davcs86/glpbuddy/api/internal/units"
)

type entry struct{ id, label string }

// effects, severities and sites are ui/src/lib/sideEffects.ts's EFFECTS and SEVERITIES and dose.ts's SITES.
var (
	effects = []entry{
		{"nausea", "Nausea"}, {"vomiting", "Vomiting"}, {"diarrhoea", "Diarrhoea"}, {"constipation", "Constipation"},
		{"heartburn_or_reflux", "Heartburn or reflux"}, {"stomach_pain", "Stomach pain"}, {"bloating", "Bloating"},
		{"burping", "Burping"}, {"reduced_appetite", "Reduced appetite"}, {"fatigue", "Fatigue"},
		{"headache", "Headache"}, {"dizziness", "Dizziness"},
		{"injection_site_reaction", "Injection-site reaction"}, {"hair_thinning", "Hair thinning"},
	}
	severities = []entry{{"mild", "Mild"}, {"moderate", "Moderate"}, {"severe", "Severe"}}
	sites      = []entry{
		{"abdomen_upper_left", "Abdomen, upper left"}, {"abdomen_upper_right", "Abdomen, upper right"},
		{"abdomen_lower_left", "Abdomen, lower left"}, {"abdomen_lower_right", "Abdomen, lower right"},
		{"thigh_left", "Left thigh"}, {"thigh_right", "Right thigh"},
		{"arm_left_back", "Back of left upper arm"}, {"arm_right_back", "Back of right upper arm"},
	}
)

func label(table []entry, id string) string {
	for _, e := range table {
		if e.id == id {
			return e.label
		}
	}
	return ""
}

// Effect is the word of a built-in side effect; empty for any other id.
func Effect(id string) string { return label(effects, id) }

// Site is the name of an injection site; empty for any other.
func Site(name string) string { return label(sites, name) }

// Severity is the word of a severity, capitalised; empty for any other.
func Severity(name string) string { return label(severities, name) }

// Route is how a medication is taken: "injection" or "pill" for the stored "oral".
func Route(route string) string {
	if route == "injection" {
		return "injection"
	}
	return "pill"
}

// Date is "3 Sep 2026".
func Date(d schedule.Date) string {
	return fmt.Sprintf("%d %s %d", d.D, d.M.String()[:3], d.Y)
}

// scale is the minor units per display unit: micrograms for mg, thousandths for units and ml, whole for mcg.
func scale(unit string) int64 {
	switch unit {
	case "mg", "units", "ml":
		return 1000
	}
	return 1
}

// trim drops trailing zeros after a decimal point, and the point itself when nothing follows.
func trim(s string) string {
	if !strings.Contains(s, ".") {
		return s
	}
	return strings.TrimSuffix(strings.TrimRight(s, "0"), ".")
}

// decimal is n / 10^places with no trailing zeros.
func decimal(n int64, places int) string {
	sign := ""
	if n < 0 {
		sign, n = "-", -n
	}
	p := int64(math.Pow10(places))
	return sign + trim(fmt.Sprintf("%d.%0*d", n/p, places, n%p))
}

// roundDiv is n / d rounded half up, as JavaScript's Math.round; d > 0.
func roundDiv(n, d int64) int64 {
	q := (2*n + d) / (2 * d)
	if (2*n+d)%(2*d) < 0 {
		q--
	}
	return q
}

// Amount is a dose amount in its unit: "0.25 mg", "100 mcg".
func Amount(minor int64, unit string) string {
	s := scale(unit)
	text := strconv.FormatInt(minor/s, 10)
	if frac := minor % s; frac != 0 {
		text += "." + strings.TrimRight(fmt.Sprintf("%0*d", len(strconv.FormatInt(s, 10))-1, frac), "0")
	}
	return text + " " + unit
}

// Mass is a weight in unit (kg, lb or st_lb): "80.37 kg", "12 st 8.37 lb"; exact is a stored value to the hundredth,
// otherwise a derived one to the tenth.
func Mass(m units.Mass, unit string, exact bool) string {
	switch unit {
	case "lb", "st_lb":
		centi := m.CentiPounds
		if !exact {
			centi = roundDiv(centi, 10) * 10
		}
		if unit == "lb" {
			return decimal(centi, 2) + " lb"
		}
		st := centi / 1400
		if centi < 0 {
			st = -((-centi) / 1400)
		}
		if st == 0 {
			return decimal(centi, 2) + " lb"
		}
		return fmt.Sprintf("%d st %s lb", st, decimal(centi-st*1400, 2))
	}
	if exact {
		return decimal(roundDiv(m.Grams, 10), 2) + " kg"
	}
	return decimal(roundDiv(m.Grams, 100), 1) + " kg"
}

// Change is a signed change to the tenth: "−1.2 kg", "+0.4 kg", "0 kg".
func Change(m units.Mass, unit string) string {
	abs := func(n int64) int64 { return max(n, -n) }
	size := Mass(units.Mass{Grams: abs(m.Grams), CentiPounds: abs(m.CentiPounds)}, unit, false)
	v, zero := m.Grams, roundDiv(m.Grams, 100) == 0
	if unit == "lb" || unit == "st_lb" {
		v, zero = m.CentiPounds, roundDiv(m.CentiPounds, 10) == 0
	}
	switch {
	case zero:
		return size
	case v < 0:
		return "−" + size
	}
	return "+" + size
}

// Water is a volume in unit (ml or floz): "250 ml", "8.45 fl oz".
func Water(v units.Volume, unit string) string {
	if unit == "floz" {
		return decimal(v.CentiFluidOunces, 2) + " fl oz"
	}
	return strconv.FormatInt(v.Millilitres, 10) + " ml"
}

// Level is an estimate in its unit: "1.42 mg", "20 units"; two decimals without trailing zeros, whole for mcg.
func Level(minor float64, unit string) string {
	v := minor / float64(scale(unit))
	if scale(unit) == 1 {
		return fmt.Sprintf("%.0f %s", math.Floor(v+0.5), unit)
	}
	sign := ""
	if v < 0 {
		sign, v = "-", -v
	}
	r := new(big.Rat)
	if r.SetFloat64(v) == nil {
		return "0 " + unit
	}
	r.Mul(r, big.NewRat(100, 1))
	r.Add(r, big.NewRat(1, 2))
	n := new(big.Int).Div(r.Num(), r.Denom())
	text := trim(fmt.Sprintf("%s.%02d", new(big.Int).Div(n, big.NewInt(100)), new(big.Int).Mod(n, big.NewInt(100)).Int64()))
	if text == "0" {
		sign = ""
	}
	return sign + text + " " + unit
}
