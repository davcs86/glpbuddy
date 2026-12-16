package schedule

import (
	"testing"
	"time"
)

func madrid(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func date(t *testing.T, s string) Date {
	t.Helper()
	d, ok := ParseDate(s)
	if !ok {
		t.Fatalf("date %q", s)
	}
	return d
}

func TestParseDate(t *testing.T) {
	if d, ok := ParseDate("2026-03-27"); !ok || d.String() != "2026-03-27" {
		t.Fatalf("2026-03-27: %v, %v", d, ok)
	}
	for _, bad := range []string{"2026-02-30", "2026-3-27", "", "27/03/2026"} {
		if _, ok := ParseDate(bad); ok {
			t.Errorf("%q parsed", bad)
		}
	}
}

func TestSeriesKeepsClockTimeAcrossDaylightSaving(t *testing.T) {
	s := Series{IntervalDays: 1, Anchor: date(t, "2026-03-27"), ClockMinutes: 9 * 60, Zone: madrid(t)}
	if got, want := s.Due(1).UTC(), time.Date(2026, 3, 28, 8, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Fatalf("28 March: %v, want %v", got, want)
	}
	if got, want := s.Due(3).UTC(), time.Date(2026, 3, 30, 7, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Fatalf("30 March: %v, want %v", got, want)
	}
	if got := s.Next(s.Due(1)); !got.Equal(s.Due(2)) {
		t.Fatalf("next after the 28th: %v, want %v", got, s.Due(2))
	}
	if got := s.Next(s.Due(0).Add(-48 * time.Hour)); !got.Equal(s.Due(0)) {
		t.Fatalf("next before the anchor: %v, want the anchor's", got)
	}
}

func TestSeriesFrom(t *testing.T) {
	from := date(t, "2026-04-02")
	s := Series{IntervalDays: 7, Anchor: date(t, "2026-03-02"), ClockMinutes: 9 * 60, Zone: time.UTC, From: &from}
	if got, want := s.Next(time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)), time.Date(2026, 4, 6, 9, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Fatalf("next with a resume date: %v, want %v", got, want)
	}
}

func TestExpiryIsTheNextDueOrOneInterval(t *testing.T) {
	s := Series{IntervalDays: 7, Anchor: date(t, "2026-03-02"), ClockMinutes: 9 * 60, Zone: time.UTC}
	if got := s.Expiry(s.Due(1)); !got.Equal(s.Due(2)) {
		t.Fatalf("expiry of a series element: %v, want the next due %v", got, s.Due(2))
	}
	// A row the series no longer holds: the anchor moved to a Thursday.
	off := time.Date(2026, 3, 9, 9, 0, 0, 0, time.UTC)
	moved := Series{IntervalDays: 7, Anchor: date(t, "2026-03-12"), ClockMinutes: 9 * 60, Zone: time.UTC}
	if got, want := moved.Expiry(off), time.Date(2026, 3, 12, 9, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Fatalf("expiry when the next due comes first: %v, want %v", got, want)
	}
	if got := s.Half(); got != 84*time.Hour {
		t.Fatalf("half a weekly interval %v, want 84h", got)
	}
}

func TestDesired(t *testing.T) {
	s := Series{IntervalDays: 7, Anchor: date(t, "2026-03-02"), ClockMinutes: 9 * 60, Zone: time.UTC}
	now := time.Date(2026, 3, 18, 12, 0, 0, 0, time.UTC) // a Wednesday: the Monday the 16th is current
	got := Desired(s, now, 21*24*time.Hour, nil)
	want := []time.Time{s.Due(2), s.Due(3), s.Due(4), s.Due(5)}
	if len(got) != len(want) {
		t.Fatalf("desired %v, want %v", got, want)
	}
	for i := range want {
		if !got[i].Equal(want[i]) {
			t.Fatalf("desired %v, want %v", got, want)
		}
	}
}

func equalTimes(a, b []time.Time) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !a[i].Equal(b[i]) {
			return false
		}
	}
	return true
}

func TestDesiredAfterPastHistoryOnly(t *testing.T) {
	s := Series{IntervalDays: 7, Anchor: date(t, "2026-03-02"), ClockMinutes: 9 * 60, Zone: time.UTC}
	now := time.Date(2026, 3, 7, 0, 0, 0, 0, time.UTC)
	horizon := 17 * 24 * time.Hour
	// A dose on Friday the 6th is nearest Monday the 9th: nothing up to the 9th is wanted.
	friday := time.Date(2026, 3, 6, 9, 0, 0, 0, time.UTC)
	if got := Desired(s, now, horizon, []time.Time{friday}); !equalTimes(got, []time.Time{s.Due(2), s.Due(3)}) {
		t.Fatalf("after a dose nearest the 9th: %v", got)
	}
	// A dose on Thursday the 5th is nearest Monday the 2nd.
	thursday := time.Date(2026, 3, 5, 9, 0, 0, 0, time.UTC)
	if got := Desired(s, now, horizon, []time.Time{thursday}); !equalTimes(got, []time.Time{s.Due(1), s.Due(2), s.Due(3)}) {
		t.Fatalf("after a dose nearest the 2nd: %v", got)
	}
	// History after now (a skip ahead) excludes its own due time only.
	ahead := s.Due(2).Add(-time.Hour)
	if got := Desired(s, now, horizon, []time.Time{ahead}); !equalTimes(got, []time.Time{s.Due(0), s.Due(1), s.Due(3)}) {
		t.Fatalf("with a skip ahead: %v", got)
	}
	if next, ok := FirstAfter(s, friday, now, []time.Time{friday}); !ok || !next.Equal(s.Due(2)) {
		t.Fatalf("first after the Friday dose %v, %v; want the 16th", next, ok)
	}
}

func TestDesiredAfterAResume(t *testing.T) {
	from := date(t, "2026-03-18")
	s := Series{IntervalDays: 7, Anchor: date(t, "2026-03-02"), ClockMinutes: 9 * 60, Zone: time.UTC, From: &from}
	now := time.Date(2026, 3, 18, 12, 0, 0, 0, time.UTC)
	taken := time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)
	if got := Desired(s, now, 7*24*time.Hour, []time.Time{taken}); len(got) != 1 || !got[0].Equal(s.Due(3)) {
		t.Fatalf("after resuming on the 18th %v, want the 23rd", got)
	}
}

func TestDesiredAcrossTheShortDay(t *testing.T) {
	// Daily at 09:00 in Madrid: Saturday 28 March is 08:00 UTC, Sunday 29 March 07:00 UTC, 23 hours later.
	s := Series{IntervalDays: 1, Anchor: date(t, "2026-03-26"), ClockMinutes: 9 * 60, Zone: madrid(t)}
	evening := time.Date(2026, 3, 28, 19, 15, 0, 0, time.UTC)
	now := time.Date(2026, 3, 28, 19, 30, 0, 0, time.UTC)
	got := Desired(s, now, 2*24*time.Hour, []time.Time{evening})
	if len(got) == 0 || !got[0].Equal(time.Date(2026, 3, 29, 7, 0, 0, 0, time.UTC)) {
		t.Fatalf("after Saturday's evening dose %v, want Sunday's dose first", got)
	}
}

func TestAdvanceAcrossSteps(t *testing.T) {
	steps := []Step{{AmountMinor: 250, Doses: 4}, {AmountMinor: 500, Doses: 4}, {AmountMinor: 1000}}
	cases := []struct {
		from Position
		n    int
		want Position
	}{
		{Position{1, 0}, 5, Position{2, 1}},
		{Position{2, 1}, -2, Position{1, 3}},
		{Position{1, 0}, -1, Position{1, 0}},
		{Position{3, 0}, 9, Position{3, 9}},
		{Position{9, 9}, 0, Position{3, 9}},
		{Position{1, 7}, 0, Position{1, 3}},
		{Position{0, 0}, 8, Position{3, 0}},
	}
	for _, c := range cases {
		if got := Advance(steps, c.from, c.n); got != c.want {
			t.Errorf("%v + %d = %v, want %v", c.from, c.n, got, c.want)
		}
	}
}

func TestNearest(t *testing.T) {
	base := time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)
	c := []time.Time{base, base.Add(48 * time.Hour)}
	if got := Nearest(c, base.Add(24*time.Hour), 84*time.Hour); got != 0 {
		t.Fatalf("a tie: %d, want the earlier", got)
	}
	if got := Nearest(c, base.Add(40*time.Hour), 84*time.Hour); got != 1 {
		t.Fatalf("nearer the second: %d", got)
	}
	if got := Nearest(c, base.Add(-85*time.Hour), 84*time.Hour); got != -1 {
		t.Fatalf("outside half: %d, want -1", got)
	}
}

// A clock time a spring-forward skips falls just after the change, on its own day: Madrid's 02:30 on 29 March is 03:30;
// Santiago's 00:30 on 6 September (clocks go from 00:00 to 01:00) is 01:30 on the 6th, not 23:30 on the 5th.
func TestDueTimeInASpringForwardGap(t *testing.T) {
	santiago, err := time.LoadLocation("America/Santiago")
	if err != nil {
		t.Fatal(err)
	}
	madrid, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		zone   *time.Location
		anchor string
		clock  int
		want   time.Time
	}{
		{santiago, "2026-09-04", 30, time.Date(2026, 9, 6, 4, 30, 0, 0, time.UTC)},
		{madrid, "2026-03-27", 150, time.Date(2026, 3, 29, 1, 30, 0, 0, time.UTC)},
	}
	for _, c := range cases {
		a, _ := ParseDate(c.anchor)
		s := Series{IntervalDays: 1, Anchor: a, ClockMinutes: c.clock, Zone: c.zone}
		if got := s.Due(2); !got.Equal(c.want) {
			t.Errorf("%s: due %v, want %v", c.zone, got.In(c.zone), c.want.In(c.zone))
		}
	}
}
