package level_test

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/davcs86/glpbuddy/api/internal/level"
)

var pairs = [][2]float64{{168, 48}, {120, 24}, {13, 11}, {39, 6}, {120, 48}, {168, 1}}

func hours(n float64) time.Duration { return time.Duration(n * float64(time.Hour)) }

var t0 = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

// closed is the amount of one dose of amount after h hours (design spec 8.1).
func closed(amount, ka, ke, h float64) float64 {
	return amount * ka / (ka - ke) * (math.Exp(-ke*h) - math.Exp(-ka*h))
}

func TestSolveKaMatchesTheTimeToPeak(t *testing.T) {
	for _, p := range pairs {
		halfLife, tmax := p[0], p[1]
		ka, ok := level.SolveKa(halfLife, tmax)
		if !ok {
			t.Fatalf("half-life %v, time to peak %v: no solution", halfLife, tmax)
		}
		ke := level.Ke(halfLife)
		if ka <= ke {
			t.Errorf("half-life %v, time to peak %v: ka %v is not above ke %v", halfLife, tmax, ka, ke)
		}
		if got := math.Log(ka/ke) / (ka - ke); math.Abs(got-tmax) > 1e-9 {
			t.Errorf("half-life %v: ka %v gives a time to peak of %v, want %v", halfLife, ka, got, tmax)
		}
	}
}

func TestSolveKaRefusesATimeToPeakThatIsTooLong(t *testing.T) {
	for _, tmax := range []float64{10 / math.Ln2, 20, 0, -1} {
		if ka, ok := level.SolveKa(10, tmax); ok {
			t.Errorf("time to peak %v with a half-life of 10: ka %v, want no solution", tmax, ka)
		}
	}
	if _, ok := level.SolveKa(10, 14.4); !ok {
		t.Error("time to peak 14.4 with a half-life of 10: no solution, want one")
	}
}

func TestOneDoseMatchesTheClosedForm(t *testing.T) {
	ka, ok := level.SolveKa(120, 24)
	if !ok {
		t.Fatal("no solution")
	}
	ke := level.Ke(120)
	doses := []level.Dose{{At: t0, AmountMinor: 1000}}
	if got := level.Amount(doses, ka, ke, t0); got != 0 {
		t.Errorf("at the dose: %v, want 0", got)
	}
	if got := level.Amount(doses, ka, ke, t0.Add(-time.Hour)); got != 0 {
		t.Errorf("an hour before the dose: %v, want 0", got)
	}
	for _, h := range []float64{6, 24, 120, 480} {
		want := closed(1000, ka, ke, h)
		if got := level.Amount(doses, ka, ke, t0.Add(hours(h))); math.Abs(got-want) > 1e-9 {
			t.Errorf("%v h after the dose: %v, want %v", h, got, want)
		}
	}
}

func TestOneDosePeaksAtTheTimeToPeak(t *testing.T) {
	for _, p := range pairs {
		halfLife, tmax := p[0], p[1]
		ka, ok := level.SolveKa(halfLife, tmax)
		if !ok {
			t.Fatalf("half-life %v: no solution", halfLife)
		}
		ke := level.Ke(halfLife)
		doses := []level.Dose{{At: t0, AmountMinor: 1000}}
		best, at := 0.0, 0.0
		for h := 0.0; h <= 4*tmax+1; h += 0.1 {
			if v := level.Amount(doses, ka, ke, t0.Add(hours(h))); v > best {
				best, at = v, h
			}
		}
		if math.Abs(at-tmax) > 0.1 {
			t.Errorf("half-life %v: the peak falls %v h after the dose, want %v", halfLife, at, tmax)
		}
	}
}

func TestSteadySeriesMatchesTheClosedForm(t *testing.T) {
	const halfLife, tmax, interval, amount = 168.0, 48.0, 168.0, 1000.0
	ka, ok := level.SolveKa(halfLife, tmax)
	if !ok {
		t.Fatal("no solution")
	}
	ke := level.Ke(halfLife)
	var doses []level.Dose
	for i := range 80 {
		doses = append(doses, level.Dose{At: t0.Add(hours(float64(i) * interval)), AmountMinor: amount})
	}
	last := t0.Add(hours(79 * interval))
	steady := func(h float64) float64 {
		return amount * ka / (ka - ke) * (math.Exp(-ke*h)/(1-math.Exp(-ke*interval)) -
			math.Exp(-ka*h)/(1-math.Exp(-ka*interval)))
	}
	// The trough: the instant before the next dose.
	wantTrough := steady(interval)
	gotTrough := level.Amount(doses, ka, ke, last.Add(hours(interval)))
	if math.Abs(gotTrough-wantTrough) > wantTrough*0.005 {
		t.Errorf("steady trough %v, want %v", gotTrough, wantTrough)
	}
	// The peak: where the steady-state form is highest in the interval.
	bestAt, best := 0.0, 0.0
	for h := 0.1; h <= interval; h += 0.1 {
		if v := steady(h); v > best {
			best, bestAt = v, h
		}
	}
	gotPeak := level.Amount(doses, ka, ke, last.Add(hours(bestAt)))
	if math.Abs(gotPeak-best) > best*0.005 {
		t.Errorf("steady peak %v at %v h, want %v", gotPeak, bestAt, best)
	}
}

func TestLookBackDropsOlderDoses(t *testing.T) {
	const halfLife, tmax = 24.0, 6.0
	from, to := t0, t0.Add(48*time.Hour)
	old := []level.Dose{{At: from.Add(-hours(10*halfLife + 1)), AmountMinor: 10000}}
	samples, ok := level.Series(old, nil, halfLife, tmax, from, to, to, time.Hour)
	if !ok {
		t.Fatal("no solution")
	}
	for _, s := range samples {
		if s.Amount != 0 {
			t.Fatalf("a dose beyond the look-back shows as %v at %v", s.Amount, s.At)
		}
	}
	inside := []level.Dose{{At: from.Add(-hours(10*halfLife - 1)), AmountMinor: 10000}}
	samples, _ = level.Series(inside, nil, halfLife, tmax, from, to, to, time.Hour)
	if samples[0].Amount <= 0 {
		t.Fatalf("a dose inside the look-back shows as %v", samples[0].Amount)
	}
}

func TestPlannedOnlyCountsAfterNow(t *testing.T) {
	const halfLife, tmax = 120.0, 24.0
	now := t0
	from, to := now.Add(-48*time.Hour), now.Add(48*time.Hour)
	recorded := []level.Dose{{At: from, AmountMinor: 1000}}
	planned := []level.Dose{{At: now.Add(time.Hour), AmountMinor: 1000}}
	with, ok := level.Series(recorded, planned, halfLife, tmax, from, to, now, time.Hour)
	if !ok {
		t.Fatal("no solution")
	}
	without, _ := level.Series(recorded, nil, halfLife, tmax, from, to, now, time.Hour)
	if len(with) != len(without) || len(with) != 97 {
		t.Fatalf("samples %d and %d, want 97 each", len(with), len(without))
	}
	for i, s := range with {
		switch {
		case !s.At.After(now):
			if s.Planned {
				t.Fatalf("sample at %v is planned, want recorded", s.At)
			}
			if s.Amount != without[i].Amount {
				t.Fatalf("a planned dose changed the recorded sample at %v", s.At)
			}
		default:
			if !s.Planned {
				t.Fatalf("sample at %v is recorded, want planned", s.At)
			}
			if s.At.After(planned[0].At) && s.Amount <= without[i].Amount {
				t.Fatalf("the planned dose adds nothing at %v", s.At)
			}
		}
	}
}

func TestStepFitsTheCap(t *testing.T) {
	day := 24 * time.Hour
	for _, c := range []struct {
		span time.Duration
		cap  int
		want time.Duration
	}{
		{14 * day, 400, time.Hour},
		{30 * day, 400, 2 * time.Hour},
		{91 * day, 400, 6 * time.Hour},
		{182 * day, 400, 12 * time.Hour},
		{3660 * day, 400, 240 * time.Hour},
		{14 * day, 80, 6 * time.Hour},
	} {
		if got := level.Step(c.span, c.cap); got != c.want {
			t.Errorf("span %v, cap %d: step %v, want %v", c.span, c.cap, got, c.want)
		}
	}
	// With now and the window's end added to the grid, the samples never pass the cap.
	for _, d := range []int{2800, 3660, 1000, 400} {
		span := time.Duration(d) * day
		if n := int(span/level.Step(span, 400)) + 3; n > 400 {
			t.Errorf("%d days: %d samples, want at most 400", d, n)
		}
	}
}

// regular is n doses of amount every interval hours from t0.
func regular(n int, interval float64, amount int64) []level.Dose {
	var out []level.Dose
	for i := range n {
		out = append(out, level.Dose{At: t0.Add(hours(float64(i) * interval)), AmountMinor: amount})
	}
	return out
}

func TestExtremesAreTheSteadyStatePeakAndTrough(t *testing.T) {
	// The resonant cases: a daily medication read off daily samples, or a weekly one off weekly samples, would
	// report one phase of the curve as both its peak and its trough.
	for _, c := range []struct{ halfLife, tmax, interval float64 }{{13, 11, 24}, {168, 48, 168}} {
		ka, _ := level.SolveKa(c.halfLife, c.tmax)
		ke := level.Ke(c.halfLife)
		doses := regular(80, c.interval, 1000)
		steady := func(h float64) float64 {
			return 1000 * ka / (ka - ke) * (math.Exp(-ke*h)/(1-math.Exp(-ke*c.interval)) -
				math.Exp(-ka*h)/(1-math.Exp(-ka*c.interval)))
		}
		best := 0.0
		for h := 0.0; h <= c.interval; h += 0.01 {
			best = math.Max(best, steady(h))
		}
		// Three whole intervals at steady state, ending just before the dose that would follow.
		from, to := t0.Add(hours(76*c.interval)), t0.Add(hours(79*c.interval)-time.Minute)
		peak, trough, ok := level.Extremes(doses, c.halfLife, c.tmax, from, to)
		if !ok {
			t.Fatalf("interval %v: no extremes", c.interval)
		}
		if math.Abs(peak.Amount-best) > best*0.005 {
			t.Errorf("interval %v: peak %v, want the steady-state peak %v", c.interval, peak.Amount, best)
		}
		if want := steady(c.interval); math.Abs(trough.Amount-want) > want*0.005 {
			t.Errorf("interval %v: trough %v, want the steady-state trough %v", c.interval, trough.Amount, want)
		}
	}
}

func TestExtremesOfOneDose(t *testing.T) {
	doses := []level.Dose{{At: t0, AmountMinor: 1000}}
	ka, _ := level.SolveKa(120, 24)
	peak, trough, ok := level.Extremes(doses, 120, 24, t0.Add(-time.Hour), t0.Add(240*time.Hour))
	if !ok || math.Abs(peak.At.Sub(t0).Hours()-24) > 0.05 {
		t.Fatalf("the peak falls %v after the dose, want 24 h", peak.At.Sub(t0))
	}
	if want := closed(1000, ka, level.Ke(120), 24); math.Abs(peak.Amount-want) > want*0.0005 {
		t.Errorf("peak %v, want the closed form %v", peak.Amount, want)
	}
	if trough.Amount != 0 {
		t.Errorf("trough %v, want 0 before the dose", trough.Amount)
	}
	if _, _, ok := level.Extremes(doses, 120, 24, t0, t0.Add(-time.Hour)); ok {
		t.Error("a window that ends before it starts has extremes")
	}
}

func TestSeriesReachesNowAndTheEnd(t *testing.T) {
	from, now, to := t0, t0.Add(30*time.Hour), t0.Add(50*time.Hour)
	samples, ok := level.Series([]level.Dose{{At: t0, AmountMinor: 1000}}, nil, 120, 24, from, to, now, 24*time.Hour)
	if !ok {
		t.Fatal("no solution")
	}
	var at []float64
	for _, s := range samples {
		at = append(at, s.At.Sub(t0).Hours())
	}
	if !slices.Equal(at, []float64{0, 24, 30, 48, 50}) {
		t.Fatalf("samples at %v hours, want 0, 24, now (30), 48 and the end (50)", at)
	}
	if samples[2].Planned || !samples[4].Planned {
		t.Errorf("now planned %v, the end planned %v; want now recorded and the end planned", samples[2].Planned,
			samples[4].Planned)
	}
}

func TestHighestOverAWindow(t *testing.T) {
	doses := []level.Dose{{At: t0, AmountMinor: 1000}}
	ka, _ := level.SolveKa(120, 24)
	want := closed(1000, ka, level.Ke(120), 24)
	if got := level.Highest(doses, 120, 24, t0, t0.Add(120*time.Hour)); math.Abs(got-want) > want*0.0005 {
		t.Errorf("highest %v, want the peak %v", got, want)
	}
	if got := level.Highest(doses, 120, 24, t0.Add(-48*time.Hour), t0.Add(-time.Hour)); got != 0 {
		t.Errorf("highest before the dose %v, want 0", got)
	}
}
