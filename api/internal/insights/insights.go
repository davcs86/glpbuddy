// Package insights is the arithmetic of design spec 9.3 and 12.1: dose periods, injection sites, side effects by
// month and weekly intake averages, from values the caller read. It reads and writes nothing; nothing it returns is
// stored.
package insights

import (
	"cmp"
	"slices"
	"time"

	"github.com/davcs86/glpbuddy/api/internal/schedule"
	"github.com/davcs86/glpbuddy/api/internal/weight"
)

func before(a, b schedule.Date) bool { return a.String() < b.String() }

func latest(a, b schedule.Date) schedule.Date {
	if before(a, b) {
		return b
	}
	return a
}

func earliest(a, b schedule.Date) schedule.Date {
	if before(a, b) {
		return a
	}
	return b
}

// inclusiveDays is how many dates lie in [from, to].
func inclusiveDays(from, to schedule.Date) int {
	a := time.Date(from.Y, from.M, from.D, 0, 0, 0, 0, time.UTC)
	b := time.Date(to.Y, to.M, to.D, 0, 0, 0, 0, time.UTC)
	return int(b.Sub(a).Hours()/24) + 1
}

// roundDiv is n / d rounded half away from zero, for n >= 0.
func roundDiv(n, d int64) int64 { return (2*n + d) / (2 * d) }

// Period is a stretch of days one dose amount was in effect, clipped to the range; dates inclusive.
type Period struct {
	AmountMinor int64
	From, To    schedule.Date
	Doses, Days int
}

// DosePeriods is the periods of doses overlapping [from, to]. A period starts on the local day of the first dose of a
// new amount and ends the day before the next one starts; the last ends on to. A dose on the day a different amount
// starts counts in that amount's period.
func DosePeriods(doses []weight.Dose, loc *time.Location, from, to schedule.Date) []Period {
	doses = slices.Clone(doses)
	slices.SortStableFunc(doses, func(a, b weight.Dose) int { return a.At.Compare(b.At) })
	type run struct {
		amount int64
		start  schedule.Date
		days   []schedule.Date
	}
	var runs []run
	for _, d := range doses {
		day := schedule.DateOf(d.At, loc)
		if n := len(runs); n > 0 && runs[n-1].amount == d.AmountMinor {
			runs[n-1].days = append(runs[n-1].days, day)
			continue
		}
		runs = append(runs, run{amount: d.AmountMinor, start: day, days: []schedule.Date{day}})
	}
	var out []Period
	for i, r := range runs {
		end := to
		if i+1 < len(runs) {
			end = runs[i+1].start.AddDays(-1)
			// Doses on the day the next amount starts count in that period, the one in effect at the day's end.
			next := &runs[i+1]
			for j, day := range r.days {
				if before(end, day) {
					next.days = append(slices.Clone(r.days[j:]), next.days...)
					r.days = r.days[:j]
					break
				}
			}
		}
		first, last := latest(r.start, from), earliest(end, to)
		if before(last, first) {
			continue
		}
		p := Period{AmountMinor: r.amount, From: first, To: last, Days: inclusiveDays(first, last)}
		for _, day := range r.days {
			if !before(day, first) && !before(last, day) {
				p.Doses++
			}
		}
		out = append(out, p)
	}
	return out
}

// PeriodWeight is the trend on a period's first and last day with a weight, in grams.
type PeriodWeight struct {
	Start, End, Change, PerWeek int64
	Days                        int
}

// Weights is the trend over the days of p; Days counts the days with a weight, and Change and PerWeek are 0 with fewer
// than two.
func Weights(days []weight.Day, p Period) PeriodWeight {
	var in []weight.Day
	for _, d := range days {
		if !before(d.Date, p.From) && !before(p.To, d.Date) {
			in = append(in, d)
		}
	}
	if len(in) == 0 {
		return PeriodWeight{}
	}
	change, perWeek, _ := weight.Changes(in)
	return PeriodWeight{Start: in[0].TrendGrams, End: in[len(in)-1].TrendGrams, Change: change, PerWeek: perWeek, Days: len(in)}
}

// EffectKey is an effect: a built-in id in Effect, else an own name's TypeID and Name.
type EffectKey struct{ Effect, TypeID, Name string }

// Injection is a dose with a site.
type Injection struct {
	At   time.Time
	Site string
}

// Felt is a side effect and the site of the dose it came after ("" for none).
type Felt struct {
	At       time.Time
	Key      EffectKey
	DoseSite string
}

// SiteRow is one site's use in the range.
type SiteRow struct {
	Site       string
	Injections int
	Last       schedule.Date
	Effects    map[EffectKey]int
}

// Sites is a row per site with an injection (one with no site is skipped); a side effect counts for the site of its
// attributed dose, none for "".
func Sites(injections []Injection, felt []Felt, loc *time.Location) map[string]SiteRow {
	out := map[string]SiteRow{}
	for _, in := range injections {
		if in.Site == "" {
			continue
		}
		row, ok := out[in.Site]
		if !ok {
			row = SiteRow{Site: in.Site, Effects: map[EffectKey]int{}}
		}
		row.Injections++
		if day := schedule.DateOf(in.At, loc); !ok || before(row.Last, day) {
			row.Last = day
		}
		out[in.Site] = row
	}
	for _, f := range felt {
		if row, ok := out[f.DoseSite]; ok {
			row.Effects[f.Key]++
		}
	}
	return out
}

// Month is a month's side effects by effect.
type Month struct {
	Month  string
	Counts map[EffectKey]int
}

// Monthly is the months with a side effect, oldest first.
func Monthly(felt []Felt, loc *time.Location) []Month {
	byMonth := map[string]map[EffectKey]int{}
	for _, f := range felt {
		m := f.At.In(loc).Format("2006-01")
		if byMonth[m] == nil {
			byMonth[m] = map[EffectKey]int{}
		}
		byMonth[m][f.Key]++
	}
	var out []Month
	for m, counts := range byMonth {
		out = append(out, Month{Month: m, Counts: counts})
	}
	slices.SortFunc(out, func(a, b Month) int { return cmp.Compare(a.Month, b.Month) })
	return out
}

// IntakeEntry is one intake: Kind is protein, calories or water.
type IntakeEntry struct {
	At                time.Time
	Kind              string
	Amount, CentiFloz int64
}

// Week is a Monday-to-Sunday week's average per day with an entry of each kind.
type Week struct {
	Start                                               schedule.Date
	ProteinGrams, CaloriesKcal, WaterML, WaterCentiFloz int64
}

type dayTotal struct{ amount, centiFloz int64 }

// Weekly is the weeks with an entry between from and to, oldest first. A week's average of a kind is the sum of its
// daily totals inside the range over the days of that week with an entry of that kind, rounded half away from zero.
func Weekly(entries []IntakeEntry, loc *time.Location, from, to schedule.Date) []Week {
	type key struct {
		week schedule.Date
		kind string
	}
	days := map[key]map[schedule.Date]dayTotal{}
	weeks := map[schedule.Date]bool{}
	for _, e := range entries {
		day := schedule.DateOf(e.At, loc)
		if before(day, from) || before(to, day) {
			continue
		}
		monday := day.AddDays(-((int(time.Date(day.Y, day.M, day.D, 0, 0, 0, 0, time.UTC).Weekday()) + 6) % 7))
		k := key{monday, e.Kind}
		if days[k] == nil {
			days[k] = map[schedule.Date]dayTotal{}
		}
		t := days[k][day]
		t.amount, t.centiFloz = t.amount+e.Amount, t.centiFloz+e.CentiFloz
		days[k][day] = t
		weeks[monday] = true
	}
	average := func(week schedule.Date, kind string) (amount, centiFloz int64) {
		perDay := days[key{week, kind}]
		if len(perDay) == 0 {
			return 0, 0
		}
		var a, c int64
		for _, t := range perDay {
			a, c = a+t.amount, c+t.centiFloz
		}
		n := int64(len(perDay))
		return roundDiv(a, n), roundDiv(c, n)
	}
	var out []Week
	for w := range weeks {
		week := Week{Start: w}
		week.ProteinGrams, _ = average(w, "protein")
		week.CaloriesKcal, _ = average(w, "calories")
		week.WaterML, week.WaterCentiFloz = average(w, "water")
		out = append(out, week)
	}
	slices.SortFunc(out, func(a, b Week) int { return cmp.Compare(a.Start.String(), b.Start.String()) })
	return out
}
