package catalog_test

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/davcs86/glpbuddy/api/internal/catalog"
	"github.com/davcs86/glpbuddy/api/internal/level"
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

func marshalled(t *testing.T) []byte {
	t.Helper()
	b, err := json.MarshalIndent(catalog.Entries(), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return append(b, '\n')
}

func TestCatalogGolden(t *testing.T) {
	want, err := os.ReadFile(filepath.Join("testdata", "catalog.golden.json"))
	if err != nil {
		t.Fatal(err)
	}
	if got := marshalled(t); !bytes.Equal(got, want) {
		t.Errorf("the catalogue differs from its golden file:\n%s", got)
	}
	if catalog.Version() != 1 {
		t.Errorf("catalogue version %d, want 1", catalog.Version())
	}
}

func TestEveryEntryHasBothValuesAndBothCitations(t *testing.T) {
	for _, e := range catalog.Entries() {
		if e.HalfLifeHours <= 0 || e.TimeToPeakHours <= 0 {
			t.Errorf("%s: half-life %v, time to peak %v; both must be above 0", e.ID, e.HalfLifeHours, e.TimeToPeakHours)
		}
		for what, c := range map[string]catalog.Citation{"half-life": e.HalfLifeCitation, "time to peak": e.TimeToPeakCitation} {
			if c.Document == "" || c.Revised == "" {
				t.Errorf("%s: the %s citation names no document or revision: %+v", e.ID, what, c)
			}
			if c.Section != "12.3" {
				t.Errorf("%s: the %s citation cites section %q, want 12.3", e.ID, what, c.Section)
			}
			if !strings.HasPrefix(c.URL, "https://dailymed.nlm.nih.gov/") {
				t.Errorf("%s: the %s citation's URL is %q", e.ID, what, c.URL)
			}
		}
	}
}

func TestCatalogSolvesKa(t *testing.T) {
	for _, e := range catalog.Entries() {
		ka, ok := level.SolveKa(e.HalfLifeHours, e.TimeToPeakHours)
		if !ok {
			t.Errorf("%s: ka has no solution for %v h and %v h", e.ID, e.HalfLifeHours, e.TimeToPeakHours)
			continue
		}
		if e.Ka() != ka {
			t.Errorf("%s: Ka() is %v, want %v", e.ID, e.Ka(), ka)
		}
		// The curve of one dose peaks where the entry says the medication peaks.
		at, best, now := 0.0, 0.0, time.Now()
		doses := []level.Dose{{At: now, AmountMinor: 1000}}
		for h := 0.0; h <= 4*e.TimeToPeakHours+1; h += 0.1 {
			v := level.Amount(doses, ka, level.Ke(e.HalfLifeHours), now.Add(time.Duration(h*float64(time.Hour))))
			if v > best {
				best, at = v, h
			}
		}
		if math.Abs(at-e.TimeToPeakHours) > 0.1 {
			t.Errorf("%s: one dose peaks %v h after it, want %v", e.ID, at, e.TimeToPeakHours)
		}
	}
}

func TestCatalogValues(t *testing.T) {
	want := map[string][2]float64{
		"semaglutide-injection": {168, 48},
		"tirzepatide-injection": {120, 24},
		"liraglutide-injection": {13, 11},
		"dulaglutide-injection": {120, 48},
		"semaglutide-oral":      {168, 1},
		"orforglipron-oral":     {39, 6},
	}
	for _, e := range catalog.Entries() {
		if got := [2]float64{e.HalfLifeHours, e.TimeToPeakHours}; got != want[e.ID] {
			t.Errorf("%s: %v hours, want %v", e.ID, got, want[e.ID])
		}
	}
	entry := func(id string) catalog.Entry {
		for _, e := range catalog.Entries() {
			if e.ID == id {
				return e
			}
		}
		t.Fatalf("%s: no such entry", id)
		return catalog.Entry{}
	}
	if doc := entry("semaglutide-injection").HalfLifeCitation.Document; !strings.Contains(doc, "OZEMPIC") {
		t.Errorf("semaglutide injection's half-life cites %q, want the Ozempic label", doc)
	}
	if doc := entry("tirzepatide-injection").TimeToPeakCitation.Document; !strings.Contains(doc, "ZEPBOUND") {
		t.Errorf("tirzepatide's time to peak cites %q, want the Zepbound label (its printed median)", doc)
	}
	if doc := entry("liraglutide-injection").TimeToPeakCitation.Document; !strings.Contains(doc, "SAXENDA") {
		t.Errorf("liraglutide's time to peak cites %q, want the Saxenda label (its single printed value)", doc)
	}
	if brands := entry("orforglipron-oral").Brands; len(brands) != 1 || brands[0] != "Foundayo" {
		t.Errorf("orforglipron's brands are %v, want [Foundayo]", brands)
	}
}
