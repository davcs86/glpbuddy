package words

import (
	"os"
	"regexp"
	"testing"

	"github.com/davcs86/glpbuddy/api/internal/schedule"
	"github.com/davcs86/glpbuddy/api/internal/units"
)

func TestWordsMatchTheUI(t *testing.T) {
	for _, c := range []struct{ name, got, want string }{
		{"amount", Amount(250, "mg"), "0.25 mg"},
		{"amount 2.5", Amount(2500, "mg"), "2.5 mg"},
		{"amount mcg", Amount(100, "mcg"), "100 mcg"},
		{"amount whole", Amount(1000, "mg"), "1 mg"},
		{"mass kg", Mass(units.FromGrams(80370), "kg", true), "80.37 kg"},
		{"mass lb", Mass(units.Mass{Grams: 80000, CentiPounds: 17640}, "lb", false), "176.4 lb"},
		{"mass st", Mass(units.FromCentiPounds(12*1400+837), "st_lb", true), "12 st 8.37 lb"},
		{"mass under a stone", Mass(units.FromCentiPounds(837), "st_lb", true), "8.37 lb"},
		{"change down", Change(units.Mass{Grams: -1200, CentiPounds: -265}, "kg"), "−1.2 kg"},
		{"change up", Change(units.Mass{Grams: 400, CentiPounds: 88}, "kg"), "+0.4 kg"},
		{"change none", Change(units.Mass{}, "kg"), "0 kg"},
		{"change rounds to none", Change(units.Mass{Grams: -40, CentiPounds: -9}, "kg"), "0 kg"},
		{"change lb", Change(units.Mass{Grams: -1200, CentiPounds: -265}, "lb"), "−2.7 lb"},
		{"water ml", Water(units.Volume{Millilitres: 250, CentiFluidOunces: 845}, "ml"), "250 ml"},
		{"water floz", Water(units.Volume{Millilitres: 250, CentiFluidOunces: 845}, "floz"), "8.45 fl oz"},
		{"water whole floz", Water(units.Volume{Millilitres: 237, CentiFluidOunces: 800}, "floz"), "8 fl oz"},
		{"level", Level(1420, "mg"), "1.42 mg"},
		{"level units", Level(20000, "units"), "20 units"},
		{"level mcg", Level(99.5, "mcg"), "100 mcg"},
		{"level tie", Level(125, "mg"), "0.13 mg"},
		{"effect", Effect("heartburn_or_reflux"), "Heartburn or reflux"},
		{"effect site reaction", Effect("injection_site_reaction"), "Injection-site reaction"},
		{"effect unknown", Effect("my_own"), ""},
		{"site", Site("arm_left_back"), "Back of left upper arm"},
		{"severity", Severity("moderate"), "Moderate"},
		{"route pill", Route("oral"), "pill"},
		{"route injection", Route("injection"), "injection"},
		{"date", Date(schedule.Date{Y: 2026, M: 9, D: 3}), "3 Sep 2026"},
	} {
		if c.got != c.want {
			t.Errorf("%s = %q, want %q", c.name, c.got, c.want)
		}
	}
}

// pairs reads the (key, label) pairs of every `key: 'a' … label: 'b'` entry of a UI source file, in order.
func pairs(t *testing.T, file, key string) [][2]string {
	t.Helper()
	src, err := os.ReadFile("../../../ui/src/lib/" + file)
	if err != nil {
		t.Fatal(err)
	}
	var out [][2]string
	for _, m := range regexp.MustCompile(`\{ `+key+`: '([a-z_]+)'[^}]*label: '([^']+)' \}`).FindAllSubmatch(src, -1) {
		out = append(out, [2]string{string(m[1]), string(m[2])})
	}
	return out
}

func TestWordsHaveNotDriftedFromTheUI(t *testing.T) {
	for _, c := range []struct {
		file, key string
		table     []entry
	}{
		{"sideEffects.ts", "id", effects},
		{"sideEffects.ts", "value", severities},
		{"dose.ts", "value", sites},
	} {
		got := pairs(t, c.file, c.key)
		if len(got) != len(c.table) || len(got) == 0 {
			t.Fatalf("%s: %d entries in the UI, %d here", c.file, len(got), len(c.table))
		}
		for i, g := range got {
			if g[0] != c.table[i].id || g[1] != c.table[i].label {
				t.Errorf("%s entry %d: UI has %q %q, words has %q %q", c.file, i, g[0], g[1], c.table[i].id, c.table[i].label)
			}
		}
	}
}
