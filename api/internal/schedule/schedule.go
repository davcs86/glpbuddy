// Package schedule is the arithmetic of design spec 7.3: a schedule's due times in the person's zone, when an
// occurrence expires, which occurrences should be pending, where the dose plan stands, and which due time a dose
// settles. It reads and writes nothing.
package schedule

import (
	"time"
)

// Date is a calendar date, with no zone.
type Date struct {
	Y int
	M time.Month
	D int
}

// ParseDate reads "2006-01-02"; a date that does not exist is not one.
func ParseDate(s string) (Date, bool) {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil || t.Format(time.DateOnly) != s {
		return Date{}, false
	}
	return DateOf(t, time.UTC), true
}

func (d Date) String() string { return d.midnight().Format(time.DateOnly) }

// DateOf is t's calendar date in loc.
func DateOf(t time.Time, loc *time.Location) Date {
	y, m, day := t.In(loc).Date()
	return Date{y, m, day}
}

func (d Date) midnight() time.Time { return time.Date(d.Y, d.M, d.D, 0, 0, 0, 0, time.UTC) }

// AddDays is the date n days later.
func (d Date) AddDays(n int) Date { return DateOf(d.midnight().AddDate(0, 0, n), time.UTC) }

// days is how many days o is after d.
func (d Date) days(o Date) int { return int(o.midnight().Sub(d.midnight()).Hours()) / 24 }

// Series is a schedule's due times: the anchor date plus k intervals (k ≥ 0) at the clock time in Zone, from From
// (a resume date) when set.
type Series struct {
	IntervalDays int
	Anchor       Date
	ClockMinutes int
	Zone         *time.Location
	From         *Date
}

func (s Series) at(d Date) time.Time { return d.At(s.ClockMinutes, s.Zone) }

// At is the instant of minutes past midnight on d in loc. A wall time a spring-forward skips is read with the offset
// before the change, so it lands just after it on d (02:30 becomes 03:30), never on the day before.
func (d Date) At(minutes int, loc *time.Location) time.Time {
	t := time.Date(d.Y, d.M, d.D, minutes/60, minutes%60, 0, 0, loc)
	if DateOf(t, loc) == d && t.In(loc).Hour()*60+t.In(loc).Minute() == minutes {
		return t
	}
	wall := time.Date(d.Y, d.M, d.D, minutes/60, minutes%60, 0, 0, time.UTC)
	_, before := t.Add(-24 * time.Hour).In(loc).Zone()
	_, after := t.Add(24 * time.Hour).In(loc).Zone()
	return wall.Add(-time.Duration(min(before, after)) * time.Second)
}

// Due is the k-th due time from the anchor.
func (s Series) Due(k int) time.Time { return s.at(s.Anchor.AddDays(k * s.IntervalDays)) }

// Half is half an interval, the reach of a dose's match (design spec 7.3).
func (s Series) Half() time.Duration { return time.Duration(s.IntervalDays) * 12 * time.Hour }

// first is the smallest k the series holds: 0, or the first on or after From.
func (s Series) first() int {
	if s.From == nil {
		return 0
	}
	n := s.Anchor.days(*s.From)
	if n <= 0 {
		return 0
	}
	return (n + s.IntervalDays - 1) / s.IntervalDays
}

// around is a k at or before the element nearest t, and never below first.
func (s Series) around(t time.Time) int {
	k := s.Anchor.days(DateOf(t, s.Zone))/s.IntervalDays - 1
	return max(k, s.first())
}

// Next is the series' first due time strictly after t.
func (s Series) Next(t time.Time) time.Time {
	for k := s.around(t); ; k++ {
		if d := s.Due(k); d.After(t) {
			return d
		}
	}
}

// Expiry is when an occurrence due at due expires: one interval later, or when the next due time comes, whichever
// is first.
func (s Series) Expiry(due time.Time) time.Time {
	later := due.In(s.Zone).AddDate(0, 0, s.IntervalDays)
	if next := s.Next(due); next.Before(later) {
		return next
	}
	return later
}

// nearestDue is the due time of the series nearest t, the earlier on a tie: the dose a moment belongs to.
func (s Series) nearestDue(t time.Time) time.Time {
	next := s.Next(t)
	var prev time.Time
	for k := s.around(t); ; k++ {
		d := s.Due(k)
		if d.After(t) {
			break
		}
		prev = d
	}
	if !prev.IsZero() && t.Sub(prev) <= next.Sub(t) {
		return prev
	}
	return next
}

// rule is what near (settling doses' times, skipped and expired due times) leaves wanted: history at or before now
// rules out its own due time and every earlier one; history after now rules out its own due time only.
type rule struct {
	floor time.Time
	not   map[time.Time]bool
}

func ruleOf(s Series, now time.Time, near []time.Time) rule {
	r := rule{not: map[time.Time]bool{}}
	whole := s
	whole.From = nil // a moment belongs to its dose even before a resume date
	for _, n := range near {
		m := whole.nearestDue(n)
		switch {
		case n.After(now):
			r.not[m] = true
		case m.After(r.floor):
			r.floor = m
		}
	}
	return r
}

func (r rule) allows(d time.Time) bool { return d.After(r.floor) && !r.not[d] }

// Desired is the due times that should be pending at now: not yet expired, within the horizon, and allowed by the
// history in near, ascending.
func Desired(s Series, now time.Time, horizon time.Duration, near []time.Time) []time.Time {
	var out []time.Time
	r := ruleOf(s, now, near)
	until := now.Add(horizon)
	for k := s.around(now); ; k++ {
		d := s.Due(k)
		if d.After(until) {
			return out
		}
		if s.Expiry(d).After(now) && r.allows(d) {
			out = append(out, d)
		}
	}
}

// FirstAfter is the first due time after t that the history in near allows at now: the next dose a person sees.
func FirstAfter(s Series, t, now time.Time, near []time.Time) (time.Time, bool) {
	r := ruleOf(s, now, near)
	d := t
	for i := 0; i <= len(near)+2; i++ {
		if d = s.Next(d); r.allows(d) {
			return d, true
		}
		if d.Before(r.floor) {
			d = r.floor
		}
	}
	return time.Time{}, false
}

// Step is one step of a dose plan: an amount for a number of doses; 0 doses means from then on.
type Step struct {
	AmountMinor int64
	Doses       int
}

// Position is where a plan stands: the step (from 1) and how many of its doses are taken.
type Position struct {
	Step, Taken int
}

// clamp puts p inside the plan: a step it has, and fewer taken than a counted step holds.
func clamp(steps []Step, p Position) Position {
	p.Step = min(max(p.Step, 1), len(steps))
	p.Taken = max(p.Taken, 0)
	if d := steps[p.Step-1].Doses; d > 0 && p.Taken >= d {
		p.Taken = d - 1
	}
	return p
}

// Advance moves p on by n doses taken, or back by -n, never before the first dose of the first step.
func Advance(steps []Step, p Position, n int) Position {
	p = clamp(steps, p)
	for ; n > 0; n-- {
		p.Taken++
		if d := steps[p.Step-1].Doses; d > 0 && p.Taken >= d && p.Step < len(steps) {
			p = Position{p.Step + 1, 0}
		}
	}
	for ; n < 0; n++ {
		switch {
		case p.Taken > 0:
			p.Taken--
		case p.Step > 1:
			p = Position{p.Step - 1, steps[p.Step-2].Doses - 1}
		}
	}
	return p
}

// Nearest is the index of the candidate nearest at and within half of it, the earlier on a tie; -1 when none.
func Nearest(candidates []time.Time, at time.Time, half time.Duration) int {
	best, gap := -1, time.Duration(0)
	for i, c := range candidates {
		d := c.Sub(at).Abs()
		if d > half {
			continue
		}
		if best < 0 || d < gap || (d == gap && c.Before(candidates[best])) {
			best, gap = i, d
		}
	}
	return best
}
