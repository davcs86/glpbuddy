// Package recap is the small arithmetic of design spec 12.3's recap. It reads and writes nothing; nothing it returns
// is stored.
package recap

import (
	"time"

	"github.com/davcs86/glpbuddy/api/internal/schedule"
)

// Steps is amounts in time order with consecutive repeats merged, so an amount that recurs is a new step; only the
// last max are kept, and earlier says some were left out.
func Steps(amounts []int64, max int) (steps []int64, earlier bool) {
	for _, a := range amounts {
		if n := len(steps); n == 0 || steps[n-1] != a {
			steps = append(steps, a)
		}
	}
	if len(steps) > max {
		return steps[len(steps)-max:], true
	}
	return steps, false
}

// Weeks is the whole weeks from from to to.
func Weeks(from, to schedule.Date) int {
	day := func(d schedule.Date) time.Time { return time.Date(d.Y, d.M, d.D, 0, 0, 0, 0, time.UTC) }
	return int(day(to).Sub(day(from)).Hours()) / 24 / 7
}

// Percent is part of whole in percent, rounded half away from zero; 0 when whole is 0. Both are counts.
func Percent(part, whole int) int {
	if whole <= 0 {
		return 0
	}
	return (200*part + whole) / (2 * whole)
}
