// Package catalog is the medication catalogue embedded in the binary (design spec 7.1).
package catalog

import (
	_ "embed"
	"encoding/json"

	"github.com/davcs86/glpbuddy/api/internal/level"
)

// Citation is where a published value was read: a document, its section, the revision date printed on it, and its
// address. No pharmacokinetic value ships without one.
type Citation struct {
	Document string `json:"document"`
	Section  string `json:"section"`
	Revised  string `json:"revised"`
	URL      string `json:"url"`
}

// Entry is one substance and route.
type Entry struct {
	ID          string   `json:"id"`
	GenericName string   `json:"generic_name"`
	Brands      []string `json:"brands"`
	Route       string   `json:"route"`
	Unit        string   `json:"unit"`
	// StrengthsMinor are the amounts the form offers, in the unit's minor unit, ascending; choices, not claims.
	StrengthsMinor    []int64 `json:"strengths_minor"`
	UsualIntervalDays int32   `json:"usual_interval_days"`
	// HalfLifeHours and TimeToPeakHours are the published averages the level is estimated from (design spec 8.1).
	HalfLifeHours      float64  `json:"half_life_hours"`
	TimeToPeakHours    float64  `json:"time_to_peak_hours"`
	HalfLifeCitation   Citation `json:"half_life_citation"`
	TimeToPeakCitation Citation `json:"time_to_peak_citation"`
	ka                 float64
}

// Ka is the absorption rate solved from the time to peak when the catalogue loaded (design spec 8.1).
func (e Entry) Ka() float64 { return e.ka }

//go:embed catalog.json
var raw []byte

var version, entries = mustLoad()

// mustLoad reads the file and solves ka for every entry; a missing value or a time to peak no ka can reach panics,
// so the API never starts on a catalogue whose curve cannot be drawn (design spec 8.1).
func mustLoad() (int, []Entry) {
	var f struct {
		Version int     `json:"version"`
		Entries []Entry `json:"entries"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		panic("catalog: " + err.Error())
	}
	for i, e := range f.Entries {
		if e.HalfLifeHours <= 0 || e.TimeToPeakHours <= 0 {
			panic("catalog: " + e.ID + ": a half-life and a time to peak are required")
		}
		for _, c := range []Citation{e.HalfLifeCitation, e.TimeToPeakCitation} {
			if c.Document == "" || c.Section == "" || c.Revised == "" || c.URL == "" {
				panic("catalog: " + e.ID + ": every value needs a citation")
			}
		}
		ka, ok := level.SolveKa(e.HalfLifeHours, e.TimeToPeakHours)
		if !ok {
			panic("catalog: " + e.ID + ": no absorption rate solves its time to peak")
		}
		f.Entries[i].ka = ka
	}
	return f.Version, f.Entries
}

// Version is the catalogue file's version, printed wherever a level is shown.
func Version() int { return version }

// Entries returns the catalogue in its file's order.
func Entries() []Entry { return entries }
