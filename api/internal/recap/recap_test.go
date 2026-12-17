package recap_test

import (
	"slices"
	"testing"

	"github.com/davcs86/glpbuddy/api/internal/recap"
	"github.com/davcs86/glpbuddy/api/internal/schedule"
)

func TestSteps(t *testing.T) {
	alternating := make([]int64, 14)
	for i := range alternating {
		alternating[i] = int64(250 + 250*(i%2))
	}
	for _, c := range []struct {
		name    string
		amounts []int64
		max     int
		steps   []int64
		earlier bool
	}{
		{"repeats merged", []int64{250, 250, 500, 500, 1000}, 12, []int64{250, 500, 1000}, false},
		{"a recurring amount is a new step", []int64{250, 500, 250}, 12, []int64{250, 500, 250}, false},
		{"the last max", alternating, 12, alternating[2:], true},
		{"none", nil, 12, nil, false},
	} {
		steps, earlier := recap.Steps(c.amounts, c.max)
		if !slices.Equal(steps, c.steps) || earlier != c.earlier {
			t.Errorf("%s: %v, %v; want %v, %v", c.name, steps, earlier, c.steps, c.earlier)
		}
	}
}

func TestWeeks(t *testing.T) {
	sep3 := schedule.Date{Y: 2026, M: 9, D: 3}
	for _, c := range []struct {
		to   schedule.Date
		want int
	}{{schedule.Date{Y: 2026, M: 11, D: 2}, 8}, {sep3, 0}, {sep3.AddDays(6), 0}, {sep3.AddDays(7), 1}} {
		if got := recap.Weeks(sep3, c.to); got != c.want {
			t.Errorf("Weeks(3 Sep, %s) = %d, want %d", c.to, got, c.want)
		}
	}
}

func TestPercent(t *testing.T) {
	for _, c := range []struct{ part, whole, want int }{{7, 10, 70}, {2, 3, 67}, {1, 8, 13}, {0, 0, 0}, {1, 200, 1}, {10, 10, 100}} {
		if got := recap.Percent(c.part, c.whole); got != c.want {
			t.Errorf("Percent(%d, %d) = %d, want %d", c.part, c.whole, got, c.want)
		}
	}
}
