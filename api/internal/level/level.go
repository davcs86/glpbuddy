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
	var out []Sample
	for at := from; !at.After(to); at = at.Add(step) {
		if at.After(now) {
			out = append(out, Sample{At: at, Amount: Amount(both, ka, ke, at), Planned: true})
			continue
		}
		out = append(out, Sample{At: at, Amount: Amount(recorded, ka, ke, at)})
	}
	return out, true
}

// Step is the sample step of a window: the smallest of constants.LevelSampleSteps whose samples fit cap, else whole
// days rounded up from span / cap.
func Step(span time.Duration, cap int) time.Duration {
	if cap < 1 {
		cap = 1
	}
	for _, s := range constants.LevelSampleSteps {
		if int(span/s)+1 <= cap {
			return s
		}
	}
	const day = 24 * time.Hour
	days := (span/time.Duration(cap) + day - 1) / day
	return max(days, 1) * day
}

// Extremes are the highest and lowest recorded samples; ok is false when there are none.
func Extremes(samples []Sample) (peak, trough Sample, ok bool) {
	for _, s := range samples {
		if s.Planned {
			continue
		}
		if !ok || s.Amount > peak.Amount {
			peak = s
		}
		if !ok || s.Amount < trough.Amount {
			trough = s
		}
		ok = true
	}
	return peak, trough, ok
}
