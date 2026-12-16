package weight_test

import (
	"slices"
	"testing"
	"time"

	"github.com/davcs86/glpbuddy/api/internal/schedule"
	"github.com/davcs86/glpbuddy/api/internal/weight"
)

func madrid(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func date(s string) schedule.Date {
	d, ok := schedule.ParseDate(s)
	if !ok {
		panic(s)
	}
	return d
}

func at(s string) time.Time {
	t, err := time.Parse("2006-01-02 15:04", s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestDailyValueIsTheLastOfTheLocalDay(t *testing.T) {
	loc := madrid(t)
	entries := []weight.Entry{
		{ID: "a", At: at("2026-03-02 21:30"), Grams: 80000},
		{ID: "b", At: at("2026-03-02 22:10"), Grams: 79500},
		{ID: "c", At: at("2026-03-02 23:30"), Grams: 79000},
	}
	days := weight.Series(entries, nil, loc, date("2026-03-01"), date("2026-03-04"))
	if len(days) != 2 || days[0].Date != date("2026-03-02") || days[0].Entry.ID != "b" ||
		days[1].Date != date("2026-03-03") || days[1].Entry.ID != "c" {
		t.Fatalf("days %+v, want the 2nd's last (b) and the 3rd (c)", days)
	}
	if days[1].TrendGrams != 79250 {
		t.Fatalf("trend on the 3rd %d, want the mean of the two daily values, 79250", days[1].TrendGrams)
	}
}

func TestTrendAndDoseLookBackBeforeTheRange(t *testing.T) {
	loc := madrid(t)
	from := date("2026-03-10")
	var entries []weight.Entry
	for i := range 9 {
		d := from.AddDays(i - 6)
		entries = append(entries, weight.Entry{ID: d.String(), At: time.Date(d.Y, d.M, d.D, 12, 0, 0, 0, loc),
			Grams: 80000 - 100*int64(i)})
	}
	doses := []weight.Dose{
		{At: time.Date(2026, 2, 24, 9, 0, 0, 0, loc), AmountMinor: 250},
		{At: time.Date(2026, 3, 12, 23, 0, 0, 0, loc), AmountMinor: 500},
	}
	days := weight.Series(entries, doses, loc, from, from.AddDays(2))
	if len(days) != 3 || days[0].Date != from {
		t.Fatalf("days %+v, want the range's three", days)
	}
	if days[0].TrendGrams != 79700 {
		t.Fatalf("first day's trend %d, want the mean of seven daily values, 79700", days[0].TrendGrams)
	}
	if got := []int64{days[0].DoseMinor, days[1].DoseMinor, days[2].DoseMinor}; !slices.Equal(got, []int64{250, 250, 500}) {
		t.Fatalf("doses in effect %v, want 250, 250, 500", got)
	}
	changes := weight.DoseChanges(doses, loc, from, from.AddDays(2))
	if len(changes) != 1 || changes[0] != (weight.Change{Date: date("2026-03-12"), AmountMinor: 500}) {
		t.Fatalf("changes %+v, want 500 on the 12th", changes)
	}
	first := weight.DoseChanges(doses, loc, date("2026-02-20"), date("2026-02-28"))
	if len(first) != 1 || first[0] != (weight.Change{Date: date("2026-02-24"), AmountMinor: 250}) {
		t.Fatalf("changes %+v, want the first dose's day", first)
	}
	if none := weight.Series(entries[:1], doses, loc, date("2026-03-04"), date("2026-03-04")); len(none) != 1 || none[0].DoseMinor != 250 {
		t.Fatalf("days %+v, want 250 in effect", none)
	}
	if before := weight.Series(entries[:1], doses[1:], loc, date("2026-03-04"), date("2026-03-04")); before[0].DoseMinor != 0 {
		t.Fatalf("days %+v, want no dose in effect before the first", before)
	}
}

func TestChanges(t *testing.T) {
	one := []weight.Day{{Date: date("2026-03-01"), TrendGrams: 80000}}
	if _, _, ok := weight.Changes(one); ok {
		t.Fatal("one day gives a change")
	}
	two := []weight.Day{{Date: date("2026-03-01"), TrendGrams: 80000}, {Date: date("2026-03-15"), TrendGrams: 78600}}
	change, perWeek, ok := weight.Changes(two)
	if !ok || change != -1400 || perWeek != -700 {
		t.Fatalf("change %d, per week %d, %v; want -1400, -700", change, perWeek, ok)
	}
}

func TestStart(t *testing.T) {
	loc := madrid(t)
	dose, first := at("2026-03-01 23:30"), at("2026-02-01 08:00")
	if d, ok := weight.Start(&dose, &first, loc); !ok || d != date("2026-03-02") {
		t.Fatalf("start %v %v, want the dose's local day 2026-03-02", d, ok)
	}
	if d, ok := weight.Start(nil, &first, loc); !ok || d != date("2026-02-01") {
		t.Fatalf("start %v %v, want the first weight's day", d, ok)
	}
	if _, ok := weight.Start(nil, nil, loc); ok {
		t.Fatal("a start with neither a dose nor a weight")
	}
}

func TestBMI(t *testing.T) {
	if got := weight.BMITenths(80000, 1750); got != 261 {
		t.Fatalf("BMI %v tenths, want 261", got)
	}
}

func TestMidnight(t *testing.T) {
	if got := weight.Midnight(date("2026-03-29"), madrid(t)); !got.Equal(at("2026-03-28 23:00")) {
		t.Fatalf("midnight %v, want 23:00Z the day before", got)
	}
}

// Santiago springs forward at 00:00 on 2026-09-06: the 6th starts at 01:00, and the 5th runs until then.
func TestDaysAroundASpringForwardAtMidnight(t *testing.T) {
	loc, err := time.LoadLocation("America/Santiago")
	if err != nil {
		t.Fatal(err)
	}
	if got := weight.Midnight(date("2026-09-06"), loc); !got.Equal(at("2026-09-06 04:00")) {
		t.Fatalf("the 6th starts at %v, want 01:00 local (04:00Z)", got.In(loc))
	}
	dose := []weight.Dose{{At: time.Date(2026, 9, 5, 23, 30, 0, 0, loc), AmountMinor: 500}}
	entries := []weight.Entry{{ID: "a", At: time.Date(2026, 9, 5, 23, 45, 0, 0, loc), Grams: 80000}}
	days := weight.Series(entries, dose, loc, date("2026-09-05"), date("2026-09-05"))
	if len(days) != 1 || days[0].DoseMinor != 500 {
		t.Fatalf("days %+v: the weight at 23:45 on the 5th is the 5th's, with the dose at 23:30 in effect", days)
	}
	if c := weight.DoseChanges(dose, loc, date("2026-09-05"), date("2026-09-05")); len(c) != 1 {
		t.Fatalf("changes %+v, want the dose's day", c)
	}
}
