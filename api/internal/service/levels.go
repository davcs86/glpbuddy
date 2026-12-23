package service

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"slices"
	"strconv"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/davcs86/glpbuddy/api/internal/catalog"
	"github.com/davcs86/glpbuddy/api/internal/constants"
	"github.com/davcs86/glpbuddy/api/internal/level"
	"github.com/davcs86/glpbuddy/api/internal/store"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

// The fixed sentences of design spec 8.4, returned with the numbers so a client that repeats one carries the caveat.
const (
	levelDisclaimer = "Estimated from the doses you logged and published averages for this medication. It is not " +
		"a measurement of your body and not medical advice."
	// For a curve of the person's own values the first sentence of 8.4 becomes this one; the second stays.
	customLevelDisclaimer = "Estimated from the doses you logged and the half-life and time to peak you entered. " +
		"It is not a measurement of your body and not medical advice."
)

// levelCurve is one curve before its samples: the rows it sums and the two values it is drawn from.
type levelCurve struct {
	key, name, unit string
	route           string
	custom          bool
	// archived is true while every row of the curve is archived.
	archived         bool
	halfLife, tmax   float64
	halfLifeSource   *catalog.Citation
	tmaxSource       *catalog.Citation
	medicationIDs    []string
	intervalDays     int
	usualIntervalDay int
	// scheduledDays is the longest schedule interval among the rows, paused or not; 0 with none.
	scheduledDays int
}

var levelRangeDays = map[apiv1.LevelRange]int{apiv1.LevelRange_LEVEL_RANGE_TWO_WEEKS: constants.LevelTwoWeeksDays,
	apiv1.LevelRange_LEVEL_RANGE_MONTH:        constants.LevelMonthDays,
	apiv1.LevelRange_LEVEL_RANGE_THREE_MONTHS: constants.LevelThreeMonthsDays,
	apiv1.LevelRange_LEVEL_RANGE_SIX_MONTHS:   constants.LevelSixMonthsDays}

func days(n int) time.Duration { return time.Duration(n) * 24 * time.Hour }

// levelCurves reads the caller's medications as curves, one per catalogue entry and one per custom medication with
// both values, and the ids of the custom medications with doses that have none (design spec 7.1).
func (s *Service) levelCurves(ctx context.Context) ([]levelCurve, []string, error) {
	meds, err := store.ListMedications(ctx, s.db, caller(ctx), true)
	if err != nil {
		return nil, nil, s.internal(ctx, "level curves", err)
	}
	var out []levelCurve
	var without []string
	at := map[string]int{}
	brands := map[string]map[string]bool{}
	for _, m := range meds {
		interval, scheduled, err := s.levelInterval(ctx, m)
		if err != nil {
			return nil, nil, err
		}
		if m.CatalogID != "" {
			e, ok := catalogEntry(m.CatalogID)
			if !ok {
				continue
			}
			i, seen := at[m.CatalogID]
			if !seen {
				half, peak := e.HalfLifeCitation, e.TimeToPeakCitation
				out = append(out, levelCurve{key: e.ID, name: e.GenericName, unit: e.Unit, route: e.Route,
					archived: true, halfLife: e.HalfLifeHours, tmax: e.TimeToPeakHours, halfLifeSource: &half,
					tmaxSource: &peak, usualIntervalDay: int(e.UsualIntervalDays)})
				i = len(out) - 1
				at[m.CatalogID], brands[m.CatalogID] = i, map[string]bool{}
			}
			c := &out[i]
			c.medicationIDs = append(c.medicationIDs, m.ID)
			c.archived = c.archived && m.Archived
			c.intervalDays = max(c.intervalDays, interval)
			c.scheduledDays = max(c.scheduledDays, scheduled)
			brands[m.CatalogID][m.Brand] = true
			continue
		}
		if m.HalfLifeHours == nil || m.TimeToPeakHours == nil {
			if !m.Archived && m.DoseCount > 0 {
				without = append(without, m.ID)
			}
			continue
		}
		usual := 7
		if m.Route == "oral" {
			usual = 1
		}
		out = append(out, levelCurve{key: "custom:" + m.ID, name: m.CustomName, unit: m.Unit, route: m.Route,
			custom: true, archived: m.Archived, halfLife: *m.HalfLifeHours, tmax: *m.TimeToPeakHours,
			medicationIDs: []string{m.ID}, intervalDays: interval, usualIntervalDay: usual, scheduledDays: scheduled})
	}
	// One curve carries one name: the brand while every row of the entry shares it, else the generic name with its
	// route, since two entries of one substance differ only by route.
	for id, set := range brands {
		c := &out[at[id]]
		named := false
		if len(set) == 1 {
			for brand := range set {
				if brand != "" {
					c.name, named = brand, true
				}
			}
		}
		if !named {
			c.name += ", " + routeWord(c.route)
		}
	}
	nameApart(out)
	return out, without, nil
}

// routeWord is how the app names a route to a person (the medications page spec).
func routeWord(route string) string {
	if route == "oral" {
		return "pill"
	}
	return "injection"
}

// nameApart makes every curve's name its own: a curve whose rows are all archived says so, and any name still
// shared is numbered in the curves' order. Two medications may carry one name, and a reader must tell the lines
// apart.
func nameApart(curves []levelCurve) {
	count := func() map[string]int {
		n := map[string]int{}
		for _, c := range curves {
			n[c.name]++
		}
		return n
	}
	shared := count()
	for i := range curves {
		if shared[curves[i].name] > 1 && curves[i].archived {
			curves[i].name += " (archived)"
		}
	}
	shared = count()
	seen := map[string]int{}
	for i := range curves {
		if shared[curves[i].name] < 2 {
			continue
		}
		seen[curves[i].name]++
		if n := seen[curves[i].name]; n > 1 {
			curves[i].name += " (" + strconv.Itoa(n) + ")"
		}
	}
}

// levelInterval is a medication's dosing interval in days: running while its schedule runs, else 0; scheduled
// whether or not it is paused, 0 with no schedule.
func (s *Service) levelInterval(ctx context.Context, m store.Medication) (running, scheduled int, err error) {
	sc, err := store.GetSchedule(ctx, s.db, caller(ctx), m.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, nil
	}
	if err != nil {
		return 0, 0, s.internal(ctx, "level interval", err)
	}
	if sc.Paused {
		return 0, sc.IntervalDays, nil
	}
	return sc.IntervalDays, sc.IntervalDays, nil
}

// thirdsInterval is the interval side effects are counted by thirds of: the schedule's, else a catalogue curve's
// usual one, else 0; 0 too when it is longer than the attribution window, which no entry can fill.
func thirdsInterval(c levelCurve) int {
	n := 0
	switch {
	case c.scheduledDays > 0:
		n = c.scheduledDays
	case !c.custom:
		n = c.usualIntervalDay
	}
	if days(n) > constants.SideEffectAttributionWindow {
		return 0
	}
	return n
}

// third is 0, 1 or 2 for the early, middle or late third of an interval at elapsed; false past the interval or with
// no interval.
func third(elapsed time.Duration, intervalDays int) (int, bool) {
	whole := days(intervalDays)
	switch {
	case intervalDays <= 0 || elapsed > whole:
		return 0, false
	case elapsed*3 < whole:
		return 0, true
	case elapsed*3 < whole*2:
		return 1, true
	}
	return 2, true
}

// levelSeries samples [from, to] for every curve with a dose or a planned dose, at a step that fits cap; a curve
// with no running schedule ends at now, since nothing is planned for it (design spec 8.2).
func (s *Service) levelSeries(ctx context.Context, curves []levelCurve, without []string, from, to, now time.Time, cap int) (*apiv1.LevelSeries, error) {
	userID := caller(ctx)
	step := level.Step(to.Sub(from), cap)
	res := &apiv1.LevelSeries{From: timestamppb.New(from), To: timestamppb.New(to), Now: timestamppb.New(now),
		StepSeconds: int64(step / time.Second), CatalogVersion: int32(catalog.Version()),
		MedicationIdsWithoutValues: without}
	for _, c := range curves {
		recorded, ticks, err := s.levelDoses(ctx, userID, c, from, to)
		if err != nil {
			return nil, err
		}
		planned, err := s.plannedDoses(ctx, userID, c, now)
		if err != nil {
			return nil, err
		}
		if len(recorded) == 0 && len(planned) == 0 {
			continue
		}
		end := to
		if c.intervalDays == 0 {
			end = earlier(now, to)
		}
		samples, ok := level.Series(recorded, planned, c.halfLife, c.tmax, from, end, now, step)
		if !ok {
			continue
		}
		ka, _ := level.SolveKa(c.halfLife, c.tmax)
		// The drawing slot is the curve's place in this series, so no two curves drawn together share a colour; a
		// stored slot is freed by archiving and can be held twice (design spec 7.1: colours belong to curves).
		msg := &apiv1.LevelCurve{Key: c.key, Name: c.name, Unit: c.unit, ColourSlot: int32(len(res.Curves)),
			Custom: c.custom, HalfLifeHours: c.halfLife, TimeToPeakHours: c.tmax, Doses: ticks,
			MedicationIds: c.medicationIDs, NowMinor: level.Amount(recorded, ka, level.Ke(c.halfLife), now)}
		if !c.custom {
			msg.HalfLifeCitation = citationMsg(c.halfLifeSource)
			msg.TimeToPeakCitation = citationMsg(c.tmaxSource)
			res.Disclaimer = levelDisclaimer
		} else {
			res.CustomDisclaimer = customLevelDisclaimer
		}
		for _, sample := range samples {
			msg.Samples = append(msg.Samples, &apiv1.LevelSample{At: timestamppb.New(sample.At),
				AmountMinor: sample.Amount, Planned: sample.Planned})
		}
		// The peak, the trough and a planned estimate are read from the model, never from the drawn samples, so a
		// coarse step never aliases with the dosing interval.
		if peak, trough, ok := level.Extremes(recorded, c.halfLife, c.tmax, from, earlier(now, to)); ok {
			msg.Peak = &apiv1.LevelExtreme{At: timestamppb.New(peak.At), AmountMinor: peak.Amount}
			msg.Trough = &apiv1.LevelExtreme{At: timestamppb.New(trough.At), AmountMinor: trough.Amount}
		}
		msg.Planned = plannedMsg(slices.Concat(recorded, planned), planned, c, to)
		res.Curves = append(res.Curves, msg)
	}
	if len(res.GetCurves()) == 0 {
		res.Disclaimer = levelDisclaimer
	}
	return res, nil
}

func earlier(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

func citationMsg(c *catalog.Citation) *apiv1.Citation {
	if c == nil {
		return nil
	}
	return &apiv1.Citation{Document: c.Document, Section: c.Section, Revised: c.Revised, Url: c.URL}
}

// plannedMsg pairs each planned dose with the highest estimate between it and the next, or the window's end, read
// from the model over all of the curve's doses.
func plannedMsg(all, planned []level.Dose, c levelCurve, to time.Time) []*apiv1.PlannedDose {
	out := make([]*apiv1.PlannedDose, 0, len(planned))
	for i, d := range planned {
		end := to
		if i+1 < len(planned) {
			end = planned[i+1].At
		}
		highest := level.Highest(all, c.halfLife, c.tmax, d.At, end)
		out = append(out, &apiv1.PlannedDose{At: timestamppb.New(d.At), AmountMinor: d.AmountMinor, LevelMinor: highest})
	}
	return out
}

// levelDoses are the curve's logged doses within the look-back of design spec 8.2, and the ticks inside the window.
func (s *Service) levelDoses(ctx context.Context, userID string, c levelCurve, from, to time.Time) ([]level.Dose, []*apiv1.LevelDose, error) {
	start := from.Add(-time.Duration(constants.LevelLookBackHalfLives * c.halfLife * float64(time.Hour)))
	var doses []level.Dose
	for _, id := range c.medicationIDs {
		amounts, err := store.DoseAmountsIn(ctx, s.db, userID, id, start.Unix(), to.Unix()+1, constants.MaxLevelDoses)
		if err != nil {
			return nil, nil, s.internal(ctx, "level doses", err)
		}
		for _, a := range amounts {
			doses = append(doses, level.Dose{At: timeUnix(a.TakenAt), AmountMinor: a.AmountMinor})
		}
	}
	slices.SortFunc(doses, func(a, b level.Dose) int { return a.At.Compare(b.At) })
	var ticks []*apiv1.LevelDose
	for _, d := range doses {
		if d.At.Before(from) || d.At.After(to) {
			continue
		}
		ticks = append(ticks, &apiv1.LevelDose{At: timestamppb.New(d.At), AmountMinor: d.AmountMinor})
	}
	return doses, ticks, nil
}

// plannedDoses are the curve's pending scheduled doses due after now and no later than one interval past it; an
// overdue one contributes nothing (design spec 8.2).
func (s *Service) plannedDoses(ctx context.Context, userID string, c levelCurve, now time.Time) ([]level.Dose, error) {
	if c.intervalDays == 0 {
		return nil, nil
	}
	after, end := now.Unix()+1, now.Add(days(c.intervalDays)).Unix()+1
	var out []level.Dose
	for _, id := range c.medicationIDs {
		occs, err := store.ListUpcoming(ctx, s.db, userID, id, store.Range{From: &after, To: &end}, constants.MaxLevelDoses)
		if err != nil {
			return nil, s.internal(ctx, "planned doses", err)
		}
		for _, o := range occs {
			out = append(out, level.Dose{At: timeUnix(o.DueAt), AmountMinor: o.PlannedAmountMinor})
		}
	}
	slices.SortFunc(out, func(a, b level.Dose) int { return a.At.Compare(b.At) })
	return out, nil
}

// plannedHorizon is how far past now a series runs: one dosing interval of the curve with the longest one.
func plannedHorizon(curves []levelCurve) time.Duration {
	var longest int
	for _, c := range curves {
		longest = max(longest, c.intervalDays)
	}
	return days(longest)
}

func (s *Service) GetLevels(ctx context.Context, req *connect.Request[apiv1.GetLevelsRequest]) (*connect.Response[apiv1.GetLevelsResponse], error) {
	if err := s.sync(ctx); err != nil {
		return nil, err
	}
	curves, without, err := s.levelCurves(ctx)
	if err != nil {
		return nil, err
	}
	now := s.now().UTC().Truncate(time.Second)
	from := now.Add(-days(levelRangeDays[req.Msg.GetRange()]))
	if req.Msg.GetRange() == apiv1.LevelRange_LEVEL_RANGE_ALL {
		from = now
		first, ok, err := store.FirstDoseAt(ctx, s.db, caller(ctx))
		if err != nil {
			return nil, s.internal(ctx, "level range", err)
		}
		if ok && timeUnix(first).Before(from) {
			from = timeUnix(first)
		}
		if oldest := now.Add(-days(constants.MaxLevelSeriesDays)); from.Before(oldest) {
			from = oldest
		}
	}
	msg, err := s.levelSeries(ctx, curves, without, from, now.Add(plannedHorizon(curves)), now, constants.MaxLevelSamples)
	if err != nil {
		return nil, err
	}
	res := &apiv1.GetLevelsResponse{Level: msg}
	if req.Msg.GetSideEffects() {
		if res.SideEffects, err = s.levelSideEffects(ctx, curves, msg, from, now.Add(plannedHorizon(curves))); err != nil {
			return nil, err
		}
	}
	return connect.NewResponse(res), nil
}

// homeLevel is Home's estimated level now (design spec 7.4, row 3): the last interval and the next scheduled one, or
// nil when no curve has a dose.
func (s *Service) homeLevel(ctx context.Context) (*apiv1.LevelSeries, error) {
	curves, _, err := s.levelCurves(ctx)
	if err != nil {
		return nil, err
	}
	if len(curves) == 0 {
		return nil, nil
	}
	var longest int
	for _, c := range curves {
		interval := c.intervalDays
		if interval == 0 {
			interval = c.usualIntervalDay
		}
		longest = max(longest, interval)
	}
	now := s.now().UTC().Truncate(time.Second)
	msg, err := s.levelSeries(ctx, curves, nil, now.Add(-days(longest)), now.Add(plannedHorizon(curves)), now,
		constants.HomeLevelSamples)
	if err != nil {
		return nil, err
	}
	if len(msg.GetCurves()) == 0 {
		return nil, nil
	}
	return msg, nil
}

// levelSideEffects is the side effects in [from, to] against the series' curves (design spec 10.3): each entry with
// the drawn curve of its attributed dose and the estimate there, and per curve the counts by third of its interval.
func (s *Service) levelSideEffects(ctx context.Context, curves []levelCurve, series *apiv1.LevelSeries, from, to time.Time) (*apiv1.LevelSideEffects, error) {
	userID := caller(ctx)
	found, err := store.SideEffectsBetween(ctx, s.db, userID, from.Unix(), to.Unix(), constants.MaxLevelSideEffects)
	if err != nil {
		return nil, s.internal(ctx, "level side effects", err)
	}
	type drawn struct {
		curve levelCurve
		doses []level.Dose
	}
	byMedication := map[string]*apiv1.LevelCurve{}
	for _, c := range series.GetCurves() {
		for _, id := range c.GetMedicationIds() {
			byMedication[id] = c
		}
	}
	drawnCurves := map[string]*drawn{}
	for _, c := range curves {
		drawnCurves[c.key] = &drawn{curve: c}
	}
	type effectKey struct{ effect, typeID string }
	type tally struct {
		name   string
		counts [3]int32
		ref    *apiv1.EffectRef
	}
	thirds := map[string]map[effectKey]*tally{}
	res := &apiv1.LevelSideEffects{}
	for _, e := range found {
		entry := &apiv1.LevelSideEffect{SideEffect: sideEffectMsg(e)}
		res.Entries = append(res.Entries, entry)
		if e.Dose == nil {
			continue
		}
		cm := byMedication[e.Dose.MedicationID]
		d := drawnCurves[cm.GetKey()]
		if cm == nil || d == nil {
			continue
		}
		if d.doses == nil {
			if d.doses, _, err = s.levelDoses(ctx, userID, d.curve, from, to); err != nil {
				return nil, err
			}
		}
		ka, _ := level.SolveKa(d.curve.halfLife, d.curve.tmax)
		entry.CurveKey = cm.GetKey()
		entry.LevelMinor = level.Amount(d.doses, ka, level.Ke(d.curve.halfLife), timeUnix(e.OccurredAt))
		interval := thirdsInterval(d.curve)
		i, ok := third(timeUnix(e.OccurredAt).Sub(timeUnix(e.Dose.TakenAt)), interval)
		if !ok {
			continue
		}
		if thirds[cm.GetKey()] == nil {
			thirds[cm.GetKey()] = map[effectKey]*tally{}
		}
		k := effectKey{e.Effect, e.TypeID}
		if thirds[cm.GetKey()][k] == nil {
			thirds[cm.GetKey()][k] = &tally{name: e.TypeName, ref: effectRefMsg(e.Effect, e.TypeID)}
		}
		thirds[cm.GetKey()][k].counts[i]++
	}
	for _, c := range series.GetCurves() {
		rows := thirds[c.GetKey()]
		if len(rows) == 0 {
			continue
		}
		it := &apiv1.IntervalThirds{CurveKey: c.GetKey(), IntervalDays: int32(thirdsInterval(drawnCurves[c.GetKey()].curve))}
		type row struct {
			k effectKey
			t *tally
		}
		var list []row
		for k, t := range rows {
			list = append(list, row{k, t})
		}
		slices.SortFunc(list, func(a, b row) int {
			if c := cmp.Compare(b.t.counts[0]+b.t.counts[1]+b.t.counts[2], a.t.counts[0]+a.t.counts[1]+a.t.counts[2]); c != 0 {
				return c
			}
			return compareEffects(a.k.effect, a.t.name, b.k.effect, b.t.name)
		})
		for _, r := range list {
			it.Effects = append(it.Effects, &apiv1.EffectThirds{Effect: r.t.ref, Name: r.t.name,
				Early: r.t.counts[0], Middle: r.t.counts[1], Late: r.t.counts[2]})
		}
		res.Thirds = append(res.Thirds, it)
	}
	return res, nil
}
