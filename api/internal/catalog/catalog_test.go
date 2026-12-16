package catalog_test

import (
	"testing"

	"github.com/davcs86/glpbuddy/api/internal/catalog"
)

func TestCatalogPresets(t *testing.T) {
	for _, e := range catalog.Entries() {
		if e.UsualIntervalDays < 1 {
			t.Errorf("%s: usual interval %d days, want at least 1", e.ID, e.UsualIntervalDays)
		}
		for i, s := range e.StrengthsMinor {
			if s <= 0 {
				t.Errorf("%s: strength %d is not positive", e.ID, s)
			}
			if i > 0 && s <= e.StrengthsMinor[i-1] {
				t.Errorf("%s: strengths %v are not ascending", e.ID, e.StrengthsMinor)
			}
		}
	}
	want := map[string][]int64{
		"semaglutide-injection": {250, 500, 1000, 1700, 2000, 2400},
		"tirzepatide-injection": {2500, 5000, 7500, 10000, 12500, 15000},
		"liraglutide-injection": {600, 1200, 1800, 2400, 3000},
		"dulaglutide-injection": {750, 1500, 3000, 4500},
		"semaglutide-oral":      {1500, 3000, 4000, 7000, 9000, 14000, 25000},
		"orforglipron-oral":     nil,
	}
	for _, e := range catalog.Entries() {
		w, ok := want[e.ID]
		if !ok {
			t.Errorf("%s: an entry this test does not know", e.ID)
			continue
		}
		if len(w) != len(e.StrengthsMinor) {
			t.Errorf("%s: strengths %v, want %v", e.ID, e.StrengthsMinor, w)
			continue
		}
		for i := range w {
			if w[i] != e.StrengthsMinor[i] {
				t.Errorf("%s: strengths %v, want %v", e.ID, e.StrengthsMinor, w)
				break
			}
		}
	}
}
