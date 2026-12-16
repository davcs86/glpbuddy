// Package level is the estimated level of design spec 8.1 and 8.2: one dose's remainder, the superposition over a
// medication's doses, the absorption rate solved from the published time to peak, and the sampling of a window. It
// reads and writes nothing; nothing it returns is stored, and no value it returns is a concentration.
package level

import (
	"math"
	"slices"
	"time"

	"github.com/davcs86/glpbuddy/api/internal/constants"
)

// Dose is one dose on a curve, in the medication's minor unit.
type Dose struct {
	At          time.Time
	AmountMinor int64
}

// Sample is one point of a curve: Planned samples assume the pending scheduled doses are taken on time.
type Sample struct {
	At      time.Time
	Amount  float64
	Planned bool
}

// Ke is the elimination rate per hour of a half-life in hours.
func Ke(halfLifeHours float64) float64 { return math.Ln2 / halfLifeHours }

// SolveKa solves tmax = ln(ka/ke) / (ka − ke) for ka > ke; ok is false when no such ka exists, which is every time
// to peak at or above half-life / ln 2 (design spec 8.1).
func SolveKa(halfLifeHours, timeToPeakHours float64) (ka float64, ok bool) {
	if halfLifeHours <= 0 || timeToPeakHours <= 0 {
		return 0, false
	}
	ke := Ke(halfLifeHours)
	if timeToPeakHours >= 1/ke {
		return 0, false
	}
	// peak falls from 1/ke to 0 as ka grows, so bracket by doubling and then bisect.
	peak := func(ka float64) float64 { return math.Log(ka/ke) / (ka - ke) }
	lo, hi := ke, ke*2
	for peak(hi) > timeToPeakHours {
		lo, hi = hi, hi*2
		if hi > ke*1e12 {
			return 0, false
		}
	}
	for range 200 {
		mid := (lo + hi) / 2
		if mid <= lo || mid >= hi {
			break
		}
		if peak(mid) > timeToPeakHours {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2, true
}

// Amount is how much of doses is estimated to remain active at t: the superposition of design spec 8.1, in the
// medication's minor unit.
func Amount(doses []Dose, ka, ke float64, t time.Time) float64 {
	var sum float64
	for _, d := range doses {
		if !d.At.Before(t) {
			continue
		}
		h := t.Sub(d.At).Hours()
		sum += float64(d.AmountMinor) * ka / (ka - ke) * (math.Exp(-ke*h) - math.Exp(-ka*h))
	}
	return sum
}

// Series samples [from, to] every step, oldest first. A sample at or before now is recorded and holds the logged
// doses alone; a later one is planned and holds the pending scheduled doses too. Doses taken more than
// constants.LevelLookBackHalfLives half-lives before from are dropped. ok is false when ka has no solution.
func Series(recorded, planned []Dose, halfLifeHours, timeToPeakHours float64, from, to, now time.Time, step time.Duration) ([]Sample, bool) {
	ka, ok := SolveKa(halfLifeHours, timeToPeakHours)
	if !ok || step <= 0 || to.Before(from) {
		return nil, ok
	}
	ke := Ke(halfLifeHours)
	cutoff := from.Add(-time.Duration(constants.LevelLookBackHalfLives * halfLifeHours * float64(time.Hour)))
	within := func(doses []Dose) []Dose {
		out := make([]Dose, 0, len(doses))
		for _, d := range doses {
			if !d.At.Before(cutoff) {
				out = append(out, d)
			}
		}
		return out
	}
	recorded, planned = within(recorded), within(planned)
	both := slices.Concat(recorded, planned)
	at := []time.Time{}
	for t := from; t.Before(to); t = t.Add(step) {
		at = append(at, t)
	}
	// now and the window's end join the grid, so the planned part is drawn whatever the step (design spec 8.2).
	if now.After(from) && now.Before(to) {
		at = append(at, now)
	}
	at = append(at, to)
	slices.SortFunc(at, func(a, b time.Time) int { return a.Compare(b) })
	at = slices.CompactFunc(at, func(a, b time.Time) bool { return a.Equal(b) })
	out := make([]Sample, 0, len(at))
	for _, t := range at {
		if t.After(now) {
			out = append(out, Sample{At: t, Amount: Amount(both, ka, ke, t), Planned: true})
			continue
		}
		out = append(out, Sample{At: t, Amount: Amount(recorded, ka, ke, t)})
	}
	return out, true
}

// Step is the sample step of a window: the smallest of constants.LevelSampleSteps whose samples fit cap, else whole
// days rounded up from span / cap. Series adds now and the window's end, so three samples are kept in reserve.
func Step(span time.Duration, cap int) time.Duration {
	if cap < 4 {
		cap = 4
	}
	cap -= 3
	fits := func(s time.Duration) bool { return int(span/s)+1 <= cap }
	for _, s := range constants.LevelSampleSteps {
		if fits(s) {
			return s
		}
	}
	const day = 24 * time.Hour
	days := (span/time.Duration(cap) + day - 1) / day
	step := max(days, 1) * day
	for !fits(step) {
		step += day
	}
	return step
}

// fineStep is how finely Extremes and Highest read a window: an hour, or as coarse as the window needs to stay
// within constants.MaxLevelScan points.
func fineStep(span time.Duration) time.Duration {
	step := time.Hour
	for span/step > constants.MaxLevelScan {
		step *= 2
	}
	return step
}

// Extremes are the highest and lowest estimates in [from, to], read from the model itself at a fine step and at
// each dose's own peak, so the numbers never depend on the step a chart is drawn at. ok is false for an empty
// window.
func Extremes(doses []Dose, halfLifeHours, timeToPeakHours float64, from, to time.Time) (peak, trough Sample, ok bool) {
	ka, solved := SolveKa(halfLifeHours, timeToPeakHours)
	if !solved || to.Before(from) {
		return peak, trough, false
	}
	ke := Ke(halfLifeHours)
	at := []time.Time{from, to}
	// Each dose's own peak and the instant before the next dose: the extremes of a regular series fall there.
	for _, d := range doses {
		for _, t := range []time.Time{d.At, d.At.Add(time.Duration(timeToPeakHours * float64(time.Hour)))} {
			if !t.Before(from) && !t.After(to) {
				at = append(at, t)
			}
		}
	}
	step := fineStep(to.Sub(from))
	for t := from; t.Before(to); t = t.Add(step) {
		at = append(at, t)
	}
	for _, t := range at {
		v := Amount(doses, ka, ke, t)
		if !ok || v > peak.Amount {
			peak = Sample{At: t, Amount: v}
		}
		if !ok || v < trough.Amount {
			trough = Sample{At: t, Amount: v}
		}
		ok = true
	}
	return peak, trough, ok
}

// Highest is the highest estimate in [from, to], read at the same fine step as Extremes; 0 for an empty window.
func Highest(doses []Dose, halfLifeHours, timeToPeakHours float64, from, to time.Time) float64 {
	peak, _, ok := Extremes(doses, halfLifeHours, timeToPeakHours, from, to)
	if !ok {
		return 0
	}
	return peak.Amount
}
