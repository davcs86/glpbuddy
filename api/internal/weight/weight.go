// Package weight is the arithmetic of design spec 9.1 and 9.2: each day's value, the trend, the dose in effect,
// the range's change, the start and BMI, from metric values. It reads and writes nothing; nothing it returns is stored.
package weight

import (
	"cmp"
	"slices"
	"time"

	"github.com/davcs86/glpbuddy/api/internal/constants"
	"github.com/davcs86/glpbuddy/api/internal/schedule"
)

// Entry is one weight.
type Entry struct {
	ID    string
	At    time.Time
	Grams int64
}

// Dose is one dose of the chart's medication.
type Dose struct {
	At          time.Time
	AmountMinor int64
}

// Day is a day with a weight: its last entry, the trend, and the dose in effect (0: none).
type Day struct {
	Date       schedule.Date
	Entry      Entry
	TrendGrams int64
	DoseMinor  int64
}

// Change is a day on which the dose in effect becomes AmountMinor.
type Change struct {
	Date        schedule.Date
	AmountMinor int64
}

// Midnight is d's first instant in loc (01:00 where the clocks spring forward at midnight).
func Midnight(d schedule.Date, loc *time.Location) time.Time { return d.At(0, loc) }

func roundDiv(n, d int64) int64 {
	if n < 0 {
		return -roundDiv(-n, d)
	}
	return (2*n + d) / (2 * d)
}

// daily is each local day's last entry (by time, then id).
func daily(entries []Entry, loc *time.Location) map[schedule.Date]Entry {
	out := map[schedule.Date]Entry{}
	for _, e := range entries {
		d := schedule.DateOf(e.At, loc)
		if old, ok := out[d]; !ok || e.At.After(old.At) || (e.At.Equal(old.At) && e.ID > old.ID) {
			out[d] = e
		}
	}
	return out
}

// inEffect is the amount of the last dose before t; doses are sorted by time.
func inEffect(doses []Dose, t time.Time) int64 {
	var amount int64
	for _, d := range doses {
		if !d.At.Before(t) {
			break
		}
		amount = d.AmountMinor
	}
	return amount
}

func sorted(doses []Dose) []Dose {
	out := slices.Clone(doses)
	slices.SortStableFunc(out, func(a, b Dose) int { return a.At.Compare(b.At) })
	return out
}

// Series is one Day per date in [from, to] with an entry, oldest first; entries before from count in the trend and
// doses before from in the dose in effect.
func Series(entries []Entry, doses []Dose, loc *time.Location, from, to schedule.Date) []Day {
	values := daily(entries, loc)
	doses = sorted(doses)
	first, end := Midnight(from, loc), Midnight(to.AddDays(1), loc)
	var out []Day
	for d, e := range values {
		if m := Midnight(d, loc); m.Before(first) || !m.Before(end) {
			continue
		}
		var sum, n int64
		for i := range constants.WeightTrendDays {
			if v, ok := values[d.AddDays(-i)]; ok {
				sum, n = sum+v.Grams, n+1
			}
		}
		out = append(out, Day{Date: d, Entry: e, TrendGrams: roundDiv(sum, n),
			DoseMinor: inEffect(doses, Midnight(d.AddDays(1), loc))})
	}
	slices.SortFunc(out, func(a, b Day) int { return cmp.Compare(a.Date.String(), b.Date.String()) })
	return out
}

// DoseChanges is each date in [from, to] whose dose in effect differs from the day before's, oldest first.
func DoseChanges(doses []Dose, loc *time.Location, from, to schedule.Date) []Change {
	doses = sorted(doses)
	first, end := Midnight(from, loc), Midnight(to.AddDays(1), loc)
	var out []Change
	for _, dose := range doses {
		d := schedule.DateOf(dose.At, loc)
		m := Midnight(d, loc)
		if m.Before(first) || !m.Before(end) || (len(out) > 0 && out[len(out)-1].Date == d) {
			continue
		}
		if before, after := inEffect(doses, m), inEffect(doses, Midnight(d.AddDays(1), loc)); before != after {
			out = append(out, Change{Date: d, AmountMinor: after})
		}
	}
	return out
}

// Changes is the trend's change from the first day to the last and that change per week; not ok with fewer than two.
func Changes(days []Day) (change, perWeek int64, ok bool) {
	if len(days) < 2 {
		return 0, 0, false
	}
	first, last := days[0], days[len(days)-1]
	change = last.TrendGrams - first.TrendGrams
	span := Midnight(last.Date, time.UTC).Sub(Midnight(first.Date, time.UTC)).Hours() / 24
	return change, roundDiv(change*7, int64(span)), true
}

// Start is "the start" of design spec 9.1: the local day of the first dose, else of the first weight.
func Start(firstDose, firstWeight *time.Time, loc *time.Location) (schedule.Date, bool) {
	switch {
	case firstDose != nil:
		return schedule.DateOf(*firstDose, loc), true
	case firstWeight != nil:
		return schedule.DateOf(*firstWeight, loc), true
	}
	return schedule.Date{}, false
}

// BMITenths is kg / m² in tenths, rounded half away from zero: grams × 10^4 / mm².
func BMITenths(grams, millimetres int64) int64 {
	return roundDiv(grams*10_000, millimetres*millimetres)
}
