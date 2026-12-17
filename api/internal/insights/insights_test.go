package insights_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/davcs86/glpbuddy/api/internal/insights"
	"github.com/davcs86/glpbuddy/api/internal/schedule"
	"github.com/davcs86/glpbuddy/api/internal/weight"
)

var madrid = func() *time.Location {
	loc, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		panic(err)
	}
	return loc
}()

func date(s string) schedule.Date {
	d, ok := schedule.ParseDate(s)
	if !ok {
		panic(s)
	}
	return d
}

// at is local noon on day s in Madrid.
func at(s string) time.Time { return date(s).At(12*60, madrid) }

func dose(day string, amount int64) weight.Dose { return weight.Dose{At: at(day), AmountMinor: amount} }

func ozempic() []weight.Dose {
	return []weight.Dose{dose("2026-09-03", 250), dose("2026-09-10", 250), dose("2026-09-17", 250), dose("2026-09-24", 250),
		dose("2026-10-01", 500), dose("2026-10-08", 500), dose("2026-10-15", 500), dose("2026-10-22", 250)}
}

func period(amount int64, from, to string, doses, days int) insights.Period {
	return insights.Period{AmountMinor: amount, From: date(from), To: date(to), Doses: doses, Days: days}
}

func TestDosePeriods(t *testing.T) {
	cases := []struct {
		name     string
		doses    []weight.Dose
		from, to string
		want     []insights.Period
	}{
		{"whole", ozempic(), "2026-09-01", "2026-10-31", []insights.Period{
			period(250, "2026-09-03", "2026-09-30", 4, 28), period(500, "2026-10-01", "2026-10-21", 3, 21),
			period(250, "2026-10-22", "2026-10-31", 1, 10)}},
		{"clipped", ozempic(), "2026-09-15", "2026-10-05", []insights.Period{
			period(250, "2026-09-15", "2026-09-30", 2, 16), period(500, "2026-10-01", "2026-10-05", 1, 5)}},
		{"before any dose", ozempic(), "2026-09-01", "2026-09-02", nil},
		{"carried in", append([]weight.Dose{dose("2026-08-20", 250)}, ozempic()[:2]...), "2026-09-01", "2026-09-10",
			[]insights.Period{period(250, "2026-09-01", "2026-09-10", 2, 10)}},
	}
	for _, c := range cases {
		if got := insights.DosePeriods(c.doses, madrid, date(c.from), date(c.to)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
}

// Doses of an amount superseded on the day they were taken count in the period in effect at the day's end, so every dose
// in the range is counted exactly once.
func TestDosePeriodsSameDay(t *testing.T) {
	hm := func(day string, minutes int, amount int64) weight.Dose {
		return weight.Dose{At: date(day).At(minutes, madrid), AmountMinor: amount}
	}
	cases := []struct {
		name  string
		doses []weight.Dose
		want  []insights.Period
	}{
		{"two amounts in one day", []weight.Dose{dose("2026-09-01", 250), hm("2026-09-03", 9*60, 250), hm("2026-09-03", 21*60, 500),
			dose("2026-09-10", 500), dose("2026-09-17", 500)}, []insights.Period{
			period(250, "2026-09-01", "2026-09-02", 1, 2), period(500, "2026-09-03", "2026-09-30", 4, 28)}},
		{"amounts alternate in one day", []weight.Dose{hm("2026-09-03", 9*60, 250), hm("2026-09-03", 12*60, 500),
			hm("2026-09-03", 21*60, 250), dose("2026-09-10", 250)}, []insights.Period{
			period(250, "2026-09-03", "2026-09-30", 4, 28)}},
	}
	for _, c := range cases {
		got := insights.DosePeriods(c.doses, madrid, date("2026-09-01"), date("2026-09-30"))
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
		total := 0
		for _, p := range got {
			total += p.Doses
		}
		if total != len(c.doses) {
			t.Errorf("%s: %d doses counted, want %d", c.name, total, len(c.doses))
		}
	}
}

func TestPeriodWeights(t *testing.T) {
	p := period(250, "2026-09-03", "2026-09-30", 4, 28)
	day := func(d string, trend int64) weight.Day { return weight.Day{Date: date(d), TrendGrams: trend} }
	days := []weight.Day{day("2026-09-02", 99000), day("2026-09-04", 90000), day("2026-09-11", 89000), day("2026-09-25", 87000),
		day("2026-10-02", 80000)}
	got := insights.Weights(days, p)
	change, perWeek, _ := weight.Changes(days[1:4])
	if want := (insights.PeriodWeight{Start: 90000, End: 87000, Change: change, PerWeek: perWeek, Days: 3}); got != want || change != -3000 {
		t.Fatalf("weights %+v, want %+v", got, want)
	}
	if got, want := insights.Weights(days[1:2], p), (insights.PeriodWeight{Start: 90000, End: 90000, Days: 1}); got != want {
		t.Fatalf("one day %+v, want %+v", got, want)
	}
	if got := insights.Weights(days[:1], p); got.Days != 0 {
		t.Fatalf("none %+v, want Days 0", got)
	}
}

func TestSites(t *testing.T) {
	nausea := insights.EffectKey{Effect: "nausea"}
	fatigue := insights.EffectKey{Effect: "fatigue"}
	headache := insights.EffectKey{Effect: "headache"}
	got := insights.Sites([]insights.Injection{{At: at("2026-09-01"), Site: "thigh_left"}, {At: at("2026-09-08"), Site: "thigh_left"},
		{At: at("2026-09-15"), Site: "abdomen_upper_left"}}, []insights.Felt{
		{At: at("2026-09-02"), Key: nausea, DoseSite: "thigh_left"}, {At: at("2026-09-09"), Key: nausea, DoseSite: "thigh_left"},
		{At: at("2026-09-10"), Key: fatigue, DoseSite: "thigh_left"}, {At: at("2026-09-11"), Key: headache}}, madrid)
	want := map[string]insights.SiteRow{
		"thigh_left":         {Site: "thigh_left", Injections: 2, Last: date("2026-09-08"), Effects: map[insights.EffectKey]int{nausea: 2, fatigue: 1}},
		"abdomen_upper_left": {Site: "abdomen_upper_left", Injections: 1, Last: date("2026-09-15"), Effects: map[insights.EffectKey]int{}},
	}
	if len(got) != len(want) {
		t.Fatalf("rows %+v, want %+v", got, want)
	}
	for site, w := range want {
		g := got[site]
		if g.Injections != w.Injections || g.Last != w.Last || len(g.Effects) != len(w.Effects) || g.Effects[nausea] != w.Effects[nausea] ||
			g.Effects[fatigue] != w.Effects[fatigue] {
			t.Errorf("%s: %+v, want %+v", site, g, w)
		}
	}
}

func TestMonthly(t *testing.T) {
	k := insights.EffectKey{Effect: "nausea"}
	got := insights.Monthly([]insights.Felt{
		{At: time.Date(2026, 10, 1, 0, 30, 0, 0, madrid), Key: k}, {At: time.Date(2026, 9, 30, 23, 30, 0, 0, madrid), Key: k}}, madrid)
	want := []insights.Month{{Month: "2026-09", Counts: map[insights.EffectKey]int{k: 1}}, {Month: "2026-10", Counts: map[insights.EffectKey]int{k: 1}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("months %+v, want %+v", got, want)
	}
	if time.Date(2026, 9, 30, 23, 30, 0, 0, madrid).UTC().Hour() != 21 {
		t.Fatal("test instant is not 21:30Z")
	}
}

func entry(day string, hour int, kind string, amount, floz int64) insights.IntakeEntry {
	return insights.IntakeEntry{At: date(day).At(hour*60, madrid), Kind: kind, Amount: amount, CentiFloz: floz}
}

func TestWeekly(t *testing.T) {
	from, to := date("2026-09-07"), date("2026-09-27")
	cases := []struct {
		name    string
		entries []insights.IntakeEntry
		from    string
		want    []insights.Week
	}{
		{"protein across days", []insights.IntakeEntry{entry("2026-09-07", 9, "protein", 100, 0), entry("2026-09-07", 19, "protein", 50, 0),
			entry("2026-09-09", 9, "protein", 120, 0)}, "2026-09-07", []insights.Week{{Start: date("2026-09-07"), ProteinGrams: 135}}},
		{"water", []insights.IntakeEntry{entry("2026-09-07", 9, "water", 250, 845), entry("2026-09-08", 9, "water", 500, 1691)},
			"2026-09-07", []insights.Week{{Start: date("2026-09-07"), WaterML: 375, WaterCentiFloz: 1268}}},
		{"empty weeks absent", []insights.IntakeEntry{entry("2026-09-07", 9, "calories", 100, 0), entry("2026-09-21", 9, "calories", 300, 0)},
			"2026-09-07", []insights.Week{{Start: date("2026-09-07"), CaloriesKcal: 100}, {Start: date("2026-09-21"), CaloriesKcal: 300}}},
		{"range starts on a Wednesday", []insights.IntakeEntry{entry("2026-09-07", 9, "protein", 900, 0), entry("2026-09-09", 9, "protein", 40, 0)},
			"2026-09-09", []insights.Week{{Start: date("2026-09-07"), ProteinGrams: 40}}},
		{"half rounds away from zero", []insights.IntakeEntry{entry("2026-09-07", 9, "protein", 1, 0), entry("2026-09-08", 9, "protein", 2, 0)},
			"2026-09-07", []insights.Week{{Start: date("2026-09-07"), ProteinGrams: 2}}},
		{"Sunday night stays in its week", []insights.IntakeEntry{entry("2026-09-13", 23, "protein", 60, 0)},
			"2026-09-07", []insights.Week{{Start: date("2026-09-07"), ProteinGrams: 60}}},
	}
	for _, c := range cases {
		if got := insights.Weekly(c.entries, madrid, date(c.from), to); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
	if got := insights.Weekly([]insights.IntakeEntry{entry("2026-10-07", 9, "protein", 5, 0)}, madrid, from, to); got != nil {
		t.Errorf("an entry past the range: %+v, want none", got)
	}
}
