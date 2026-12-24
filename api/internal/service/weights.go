package service

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"slices"
	"time"

	"connectrpc.com/connect"

	"github.com/davcs86/glpbuddy/api/internal/constants"
	"github.com/davcs86/glpbuddy/api/internal/maintenance"
	"github.com/davcs86/glpbuddy/api/internal/schedule"
	"github.com/davcs86/glpbuddy/api/internal/store"
	"github.com/davcs86/glpbuddy/api/internal/units"
	"github.com/davcs86/glpbuddy/api/internal/weight"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

func weightMsg(w store.Weight) *apiv1.Weight {
	return &apiv1.Weight{Id: w.ID, MeasuredAt: instant(w.MeasuredAt), Note: w.Note, TypedUnit: typedWeightUnit(w.TypedUnit), Source: sourceMsg(w.Source),
		Weight: massMsg(units.Mass{Grams: w.Grams, CentiPounds: w.CentiPounds})}
}

func weightFrom(f *apiv1.WeightFields) store.Weight {
	m, typed := massFrom(f.GetWeight())
	return store.Weight{MeasuredAt: f.GetMeasuredAt().AsTime().Unix(), Grams: m.Grams, CentiPounds: m.CentiPounds,
		TypedUnit: typed, Note: f.GetNote()}
}

func (s *Service) weightResponse(ctx context.Context, id string) (*apiv1.Weight, error) {
	w, err := store.GetWeight(ctx, s.db, caller(ctx), id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound()
	}
	if err != nil {
		return nil, s.internal(ctx, "read weight", err)
	}
	return weightMsg(w), nil
}

func (s *Service) LogWeight(ctx context.Context, req *connect.Request[apiv1.LogWeightRequest]) (*connect.Response[apiv1.LogWeightResponse], error) {
	key, err := submissionKey(req.Header())
	if err != nil {
		return nil, err
	}
	w := weightFrom(req.Msg.GetWeight())
	w.Source = sourceOf(ctx)
	id, err := store.LogWeight(ctx, s.db, caller(ctx), w, key, s.now())
	if errors.Is(err, store.ErrAlreadySaved) {
		return nil, alreadySaved()
	}
	if err != nil {
		return nil, s.internal(ctx, "log weight", err)
	}
	msg, err := s.weightResponse(ctx, id)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&apiv1.LogWeightResponse{Weight: msg}), nil
}

func (s *Service) GetWeight(ctx context.Context, req *connect.Request[apiv1.GetWeightRequest]) (*connect.Response[apiv1.GetWeightResponse], error) {
	msg, err := s.weightResponse(ctx, req.Msg.GetId())
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&apiv1.GetWeightResponse{Weight: msg}), nil
}

func (s *Service) UpdateWeight(ctx context.Context, req *connect.Request[apiv1.UpdateWeightRequest]) (*connect.Response[apiv1.UpdateWeightResponse], error) {
	w := weightFrom(req.Msg.GetWeight())
	w.ID = req.Msg.GetId()
	switch err := store.UpdateWeight(ctx, s.db, caller(ctx), w, s.now()); {
	case errors.Is(err, sql.ErrNoRows):
		return nil, notFound()
	case err != nil:
		return nil, s.internal(ctx, "update weight", err)
	}
	msg, err := s.weightResponse(ctx, w.ID)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&apiv1.UpdateWeightResponse{Weight: msg}), nil
}

func (s *Service) DeleteWeight(ctx context.Context, req *connect.Request[apiv1.DeleteWeightRequest]) (*connect.Response[apiv1.DeleteWeightResponse], error) {
	switch err := store.DeleteWeight(ctx, s.db, caller(ctx), req.Msg.GetId()); {
	case errors.Is(err, sql.ErrNoRows):
		return nil, notFound()
	case err != nil:
		return nil, s.internal(ctx, "delete weight", err)
	}
	return connect.NewResponse(&apiv1.DeleteWeightResponse{}), nil
}

func (s *Service) ListWeights(ctx context.Context, req *connect.Request[apiv1.ListWeightsRequest]) (*connect.Response[apiv1.ListWeightsResponse], error) {
	p, err := pageOf(req.Msg.GetFrom(), req.Msg.GetTo(), req.Msg.GetPageToken(), req.Msg.GetPageSize())
	if err != nil {
		return nil, err
	}
	weights, err := store.ListWeights(ctx, s.db, caller(ctx), p.r, p.limit+1)
	if err != nil {
		return nil, s.internal(ctx, "list weights", err)
	}
	res := &apiv1.ListWeightsResponse{}
	if len(weights) > p.limit {
		weights = weights[:p.limit]
		last := weights[len(weights)-1]
		res.NextPageToken = encodeToken(store.Cursor{TakenAt: last.MeasuredAt, ID: last.ID})
	}
	for _, w := range weights {
		res.Weights = append(res.Weights, weightMsg(w))
	}
	return connect.NewResponse(res), nil
}

var rangeDays = map[apiv1.WeightRange]int{apiv1.WeightRange_WEIGHT_RANGE_WEEK: constants.WeightWeekDays,
	apiv1.WeightRange_WEIGHT_RANGE_MONTH: constants.WeightMonthDays, apiv1.WeightRange_WEIGHT_RANGE_THREE_MONTHS: constants.WeightThreeMonthsDays,
	apiv1.WeightRange_WEIGHT_RANGE_SIX_MONTHS: constants.WeightSixMonthsDays}

// start is "the start" of design spec 9.1, and the person's earliest weight; ok is false with neither.
func (s *Service) start(ctx context.Context, loc *time.Location) (schedule.Date, store.Weight, bool, error) {
	return s.startIn(ctx, store.Live(s.db), loc)
}

// startIn is start read through r.
func (s *Service) startIn(ctx context.Context, r store.Reads, loc *time.Location) (schedule.Date, store.Weight, bool, error) {
	earliest, err := r.EarliestWeight(ctx, caller(ctx))
	hasWeight := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return schedule.Date{}, store.Weight{}, false, err
	}
	dose, hasDose, err := r.FirstDoseAt(ctx, caller(ctx))
	if err != nil {
		return schedule.Date{}, store.Weight{}, false, err
	}
	var firstDose, firstWeight *time.Time
	if hasDose {
		t := timeUnix(dose)
		firstDose = &t
	}
	if hasWeight {
		t := timeUnix(earliest.MeasuredAt)
		firstWeight = &t
	}
	d, ok := weight.Start(firstDose, firstWeight, loc)
	return d, earliest, ok, nil
}

// startingWeight is the starting weight of design spec 6.3: the last weight on or before the start's day, else the
// earliest; ok is false without a start or a weight.
func (s *Service) startingWeight(ctx context.Context, loc *time.Location) (store.Weight, bool, error) {
	return s.startingWeightIn(ctx, store.Live(s.db), loc)
}

// startingWeightIn is startingWeight read through r.
func (s *Service) startingWeightIn(ctx context.Context, r store.Reads, loc *time.Location) (store.Weight, bool, error) {
	day, earliest, ok, err := s.startIn(ctx, r, loc)
	if err != nil || !ok {
		return store.Weight{}, false, err
	}
	w, err := r.LastWeightBefore(ctx, caller(ctx), weight.Midnight(day.AddDays(1), loc).Unix())
	if errors.Is(err, sql.ErrNoRows) {
		w, err = earliest, nil
	}
	if err != nil {
		return store.Weight{}, false, err
	}
	return w, w.ID != "", nil
}

// before reports whether a is an earlier date than b.
func before(a, b schedule.Date) bool { return a.String() < b.String() }

// chartMedication is the medication whose dose colours the chart: id when given (the caller's, else not_found),
// else the active one whose first dose is earliest; "" when none has a dose.
func (s *Service) chartMedication(ctx context.Context, id string) (store.Medication, error) {
	if id != "" {
		m, err := store.GetMedication(ctx, s.db, caller(ctx), id)
		if errors.Is(err, sql.ErrNoRows) {
			return store.Medication{}, notFound()
		}
		if err != nil {
			return store.Medication{}, s.internal(ctx, "chart medication", err)
		}
		return m, nil
	}
	meds, err := store.ListMedications(ctx, s.db, caller(ctx), false)
	if err != nil {
		return store.Medication{}, s.internal(ctx, "chart medication", err)
	}
	meds = slices.DeleteFunc(meds, func(m store.Medication) bool { return m.FirstDoseAt == nil })
	if len(meds) == 0 {
		return store.Medication{}, nil
	}
	return slices.MinFunc(meds, func(a, b store.Medication) int { return cmp.Compare(*a.FirstDoseAt, *b.FirstDoseAt) }), nil
}

func (s *Service) GetWeightSeries(ctx context.Context, req *connect.Request[apiv1.GetWeightSeriesRequest]) (*connect.Response[apiv1.GetWeightSeriesResponse], error) {
	med, err := s.chartMedication(ctx, req.Msg.GetMedicationId())
	if err != nil {
		return nil, err
	}
	res, err := s.weightSeries(ctx, req.Msg.GetRange(), med)
	if err != nil {
		return nil, s.internal(ctx, "weight series", err)
	}
	return connect.NewResponse(res), nil
}

func (s *Service) weightSeries(ctx context.Context, r apiv1.WeightRange, med store.Medication) (*apiv1.GetWeightSeriesResponse, error) {
	userID := caller(ctx)
	loc, err := store.ZoneOf(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	to := schedule.DateOf(s.now(), loc)
	from := to.AddDays(1 - rangeDays[r])
	if r == apiv1.WeightRange_WEIGHT_RANGE_SINCE_START {
		start, _, ok, err := s.start(ctx, loc)
		if err != nil {
			return nil, err
		}
		from = to
		if ok && before(start, to) {
			from = start
		}
		if oldest := to.AddDays(1 - constants.MaxWeightSeriesDays); before(from, oldest) {
			from = oldest
		}
	}
	end := weight.Midnight(to.AddDays(1), loc).Unix()
	stored, err := store.WeightsBetween(ctx, s.db, userID, weight.Midnight(from.AddDays(1-constants.WeightTrendDays), loc).Unix(), end)
	if err != nil {
		return nil, err
	}
	byID := map[string]store.Weight{}
	entries := make([]weight.Entry, 0, len(stored))
	for _, w := range stored {
		byID[w.ID] = w
		entries = append(entries, weight.Entry{ID: w.ID, At: timeUnix(w.MeasuredAt), Grams: w.Grams})
	}
	var doses []weight.Dose
	if med.ID != "" {
		amounts, err := store.DoseAmounts(ctx, s.db, userID, med.ID, end)
		if err != nil {
			return nil, err
		}
		for _, d := range amounts {
			doses = append(doses, weight.Dose{At: timeUnix(d.TakenAt), AmountMinor: d.AmountMinor})
		}
	}
	res := &apiv1.GetWeightSeriesResponse{FromDate: from.String(), ToDate: to.String(), MedicationId: med.ID, Unit: med.Unit}
	days := weight.Series(entries, doses, loc, from, to)
	for _, d := range days {
		w := byID[d.Entry.ID]
		res.Days = append(res.Days, &apiv1.WeightDay{Date: d.Date.String(), DoseAmountMinor: d.DoseMinor,
			Weight: massMsg(units.Mass{Grams: w.Grams, CentiPounds: w.CentiPounds}), Trend: massMsg(units.FromGrams(d.TrendGrams))})
	}
	for _, c := range weight.DoseChanges(doses, loc, from, to) {
		res.DoseChanges = append(res.DoseChanges, &apiv1.DoseChange{Date: c.Date.String(), AmountMinor: c.AmountMinor})
	}
	if change, perWeek, ok := weight.Changes(days); ok {
		res.Change, res.ChangePerWeek = massMsg(units.FromGrams(change)), massMsg(units.FromGrams(perWeek))
	}
	p, err := store.GetProfile(ctx, s.db, userID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	latest, err := store.LatestWeight(ctx, s.db, userID)
	hasLatest := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if p.GoalTyped != "" {
		res.Goal = massMsg(units.Mass{Grams: p.GoalGrams, CentiPounds: p.GoalCentiPounds})
		if hasLatest {
			res.GoalDistance = massMsg(units.FromGrams(abs(latest.Grams - p.GoalGrams)))
			starting, ok, err := s.startingWeight(ctx, loc)
			if err != nil {
				return nil, err
			}
			if ok {
				res.PastGoal = pastGoal(starting.Grams, latest.Grams, p.GoalGrams)
			}
		}
	}
	if p.HeightTyped != "" && hasLatest {
		res.BmiTenths = int32(weight.BMITenths(latest.Grams, p.HeightMM))
	}
	var lw *store.Weight
	if hasLatest {
		lw = &latest
	}
	if res.MaintenanceOffer, err = s.offerMaintenance(ctx, p, loc); err != nil {
		return nil, err
	}
	if res.Band = bandStatus(p, lw); res.Band != nil {
		since, _ := schedule.ParseDate(p.MaintenanceSince)
		if res.MaintenanceChangePerWeek, err = s.maintenancePerWeek(ctx, loc, since, to); err != nil {
			return nil, err
		}
	}
	return res, nil
}

// bandStatus is where latest stands against the profile's band; nil while maintenance mode is off.
func bandStatus(p store.Profile, latest *store.Weight) *apiv1.BandStatus {
	b, ok := bandOf(p)
	if !ok {
		return nil
	}
	st := &apiv1.BandStatus{Low: massMsg(b.Low()), High: massMsg(b.High())}
	if latest == nil {
		return st
	}
	pos, dist := b.Where(units.Mass{Grams: latest.Grams, CentiPounds: latest.CentiPounds})
	switch pos {
	case maintenance.Inside:
		st.Position = apiv1.BandPosition_BAND_POSITION_INSIDE
	case maintenance.Above:
		st.Position, st.Distance = apiv1.BandPosition_BAND_POSITION_ABOVE, massMsg(dist)
	case maintenance.Below:
		st.Position, st.Distance = apiv1.BandPosition_BAND_POSITION_BELOW, massMsg(dist)
	}
	return st
}

// maintenancePerWeek is the trend's change per week from the first day with a weight on or after since to the latest
// day with one, at most MaxWeightSeriesDays back; nil with fewer than two such days.
func (s *Service) maintenancePerWeek(ctx context.Context, loc *time.Location, since, today schedule.Date) (*apiv1.Mass, error) {
	from := since
	if oldest := today.AddDays(1 - constants.MaxWeightSeriesDays); before(from, oldest) {
		from = oldest
	}
	stored, err := store.WeightsBetween(ctx, s.db, caller(ctx), weight.Midnight(from.AddDays(1-constants.WeightTrendDays), loc).Unix(),
		weight.Midnight(today.AddDays(1), loc).Unix())
	if err != nil {
		return nil, err
	}
	entries := make([]weight.Entry, 0, len(stored))
	for _, w := range stored {
		entries = append(entries, weight.Entry{ID: w.ID, At: timeUnix(w.MeasuredAt), Grams: w.Grams})
	}
	if _, perWeek, ok := weight.Changes(weight.Series(entries, nil, loc, from, today)); ok {
		return massMsg(units.FromGrams(perWeek)), nil
	}
	return nil, nil
}

// pastGoal is the side of the goal the latest weight lies on when that is not the starting weight's; else unspecified.
func pastGoal(starting, latest, goal int64) apiv1.BandPosition {
	switch {
	case starting > goal && latest < goal:
		return apiv1.BandPosition_BAND_POSITION_BELOW
	case starting < goal && latest > goal:
		return apiv1.BandPosition_BAND_POSITION_ABOVE
	}
	return apiv1.BandPosition_BAND_POSITION_UNSPECIFIED
}

// offerMaintenance is whether to offer maintenance mode (design spec 9.4): a goal is set, maintenance mode is off, the
// offer was never dismissed, and the 7-day trend has reached the goal on some day from the start to today.
func (s *Service) offerMaintenance(ctx context.Context, p store.Profile, loc *time.Location) (bool, error) {
	if _, on := bandOf(p); on || p.GoalTyped == "" || p.OfferDismissedAt != 0 {
		return false, nil
	}
	starting, ok, err := s.startingWeight(ctx, loc)
	if err != nil || !ok {
		return false, err
	}
	day, _, _, err := s.start(ctx, loc)
	if err != nil {
		return false, err
	}
	today := schedule.DateOf(s.now(), loc)
	from := day
	if oldest := today.AddDays(1 - constants.MaxWeightSeriesDays); before(from, oldest) {
		from = oldest
	}
	stored, err := store.WeightsBetween(ctx, s.db, caller(ctx), weight.Midnight(from.AddDays(1-constants.WeightTrendDays), loc).Unix(),
		weight.Midnight(today.AddDays(1), loc).Unix())
	if err != nil {
		return false, err
	}
	entries := make([]weight.Entry, 0, len(stored))
	for _, w := range stored {
		entries = append(entries, weight.Entry{ID: w.ID, At: timeUnix(w.MeasuredAt), Grams: w.Grams})
	}
	var trend []int64
	for _, d := range weight.Series(entries, nil, loc, from, today) {
		trend = append(trend, d.TrendGrams)
	}
	return maintenance.Reached(trend, starting.Grams, p.GoalGrams), nil
}

func abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}

// homeWeight is Home's weight row (design spec 7.4, row 4); nil with no weight.
func (s *Service) homeWeight(ctx context.Context) (*apiv1.HomeWeight, error) {
	userID := caller(ctx)
	latest, err := store.LatestWeight(ctx, s.db, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	loc, err := store.ZoneOf(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	start, earliest, _, err := s.start(ctx, loc)
	if err != nil {
		return nil, err
	}
	// change is latest minus the last weight on or before day, else the earliest; nil when that is latest.
	change := func(day schedule.Date) (*apiv1.Mass, error) {
		ref, err := store.LastWeightBefore(ctx, s.db, userID, weight.Midnight(day.AddDays(1), loc).Unix())
		if errors.Is(err, sql.ErrNoRows) {
			ref, err = earliest, nil
		}
		if err != nil || ref.ID == latest.ID {
			return nil, err
		}
		return massMsg(units.FromGrams(latest.Grams - ref.Grams)), nil
	}
	res := &apiv1.HomeWeight{Latest: weightMsg(latest)}
	if res.ChangeSinceStart, err = change(start); err != nil {
		return nil, err
	}
	today := schedule.DateOf(s.now(), loc)
	if res.ChangeLast_30Days, err = change(today.AddDays(-constants.HomeWeightChangeDays)); err != nil {
		return nil, err
	}
	p, err := store.GetProfile(ctx, s.db, userID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	res.Band = bandStatus(p, &latest)
	return res, nil
}
