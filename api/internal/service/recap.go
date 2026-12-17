package service

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"math"
	"slices"
	"time"

	"connectrpc.com/connect"

	"github.com/davcs86/glpbuddy/api/internal/constants"
	"github.com/davcs86/glpbuddy/api/internal/maintenance"
	"github.com/davcs86/glpbuddy/api/internal/recap"
	"github.com/davcs86/glpbuddy/api/internal/schedule"
	"github.com/davcs86/glpbuddy/api/internal/store"
	"github.com/davcs86/glpbuddy/api/internal/units"
	"github.com/davcs86/glpbuddy/api/internal/weight"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

func (s *Service) GetRecap(ctx context.Context, _ *connect.Request[apiv1.GetRecapRequest]) (*connect.Response[apiv1.GetRecapResponse], error) {
	res, _, err := s.recapFacts(ctx)
	switch {
	case errors.Is(err, errNoProfile):
		return connect.NewResponse(&apiv1.GetRecapResponse{}), nil
	case err != nil:
		return nil, s.internal(ctx, "get recap", err)
	}
	return connect.NewResponse(res), nil
}

func weightMass(w store.Weight) units.Mass {
	return units.Mass{Grams: w.Grams, CentiPounds: w.CentiPounds}
}

// errNoProfile: the caller has no profile to recap.
var errNoProfile = errors.New("service: no profile")

// recapFacts is the caller's recap of design spec 12.3, computed now in one read transaction, and their profile;
// errNoProfile without a profile, and nothing but enough false without a dose.
func (s *Service) recapFacts(ctx context.Context) (*apiv1.GetRecapResponse, store.Profile, error) {
	r, end, err := store.BeginRead(ctx, s.db)
	if err != nil {
		return nil, store.Profile{}, err
	}
	defer end()
	userID := caller(ctx)
	p, err := r.GetProfile(ctx, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, store.Profile{}, errNoProfile
	}
	if err != nil {
		return nil, store.Profile{}, err
	}
	first, dosed, err := r.FirstDoseAt(ctx, userID)
	if err != nil || !dosed {
		return &apiv1.GetRecapResponse{}, p, err
	}
	loc, err := r.ZoneOf(ctx, userID)
	if err != nil {
		return nil, p, err
	}
	today := schedule.DateOf(s.now(), loc)
	start := schedule.DateOf(timeUnix(first), loc)
	res := &apiv1.GetRecapResponse{Enough: true, StartDate: start.String(), Weeks: int32(recap.Weeks(start, today))}
	if res.Weight, err = s.recapWeight(ctx, r, loc); err != nil {
		return nil, p, err
	}
	if err := s.recapMedications(ctx, r, loc, res); err != nil {
		return nil, p, err
	}
	if err := s.recapEffects(ctx, r, res); err != nil {
		return nil, p, err
	}
	if res.Maintenance, err = s.recapMaintenance(ctx, r, p, loc, today); err != nil {
		return nil, p, err
	}
	return res, p, nil
}

// recapWeight is the starting, latest and lowest weight since the starting one, from raw entries; nil without one.
func (s *Service) recapWeight(ctx context.Context, r store.Reads, loc *time.Location) (*apiv1.RecapWeight, error) {
	userID := caller(ctx)
	current, err := r.LatestWeight(ctx, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	starting, ok, err := s.startingWeightIn(ctx, r, loc)
	if err != nil || !ok {
		return nil, err
	}
	lowest, err := r.LowestWeightFrom(ctx, userID, starting.MeasuredAt)
	if errors.Is(err, sql.ErrNoRows) {
		lowest, err = starting, nil
	}
	if err != nil {
		return nil, err
	}
	return &apiv1.RecapWeight{Starting: massMsg(weightMass(starting)), Current: massMsg(weightMass(current)),
		Lowest: massMsg(weightMass(lowest)), Change: massMsg(units.Mass{Grams: current.Grams - starting.Grams,
			CentiPounds: current.CentiPounds - starting.CentiPounds})}, nil
}

// recapMedications sets every medication with a dose, archived included, in first-dose order (beyond the cap, those
// whose last dose is most recent), and the sites when any medication is an injection.
func (s *Service) recapMedications(ctx context.Context, r store.Reads, loc *time.Location, res *apiv1.GetRecapResponse) error {
	userID := caller(ctx)
	meds, err := r.ListMedications(ctx, userID, true)
	if err != nil {
		return err
	}
	var dosed []store.Medication
	for _, m := range meds {
		res.HasInjections = res.HasInjections || m.Route == "injection"
		if m.FirstDoseAt != nil {
			dosed = append(dosed, m)
		}
	}
	slices.SortStableFunc(dosed, func(a, b store.Medication) int { return cmp.Compare(*a.FirstDoseAt, *b.FirstDoseAt) })
	if extra := len(dosed) - constants.MaxRecapMedications; extra > 0 {
		recent := slices.Clone(dosed)
		slices.SortStableFunc(recent, func(a, b store.Medication) int { return cmp.Compare(*b.LastDoseAt, *a.LastDoseAt) })
		dosed = slices.DeleteFunc(dosed, func(m store.Medication) bool {
			return !slices.ContainsFunc(recent[:constants.MaxRecapMedications], func(r store.Medication) bool { return r.ID == m.ID })
		})
		res.MoreMedications = int32(extra)
	}
	for _, m := range dosed {
		doses, err := r.DoseAmounts(ctx, userID, m.ID, math.MaxInt64)
		if err != nil {
			return err
		}
		if msg := recapMedication(m, doses, loc); msg != nil {
			res.Medications = append(res.Medications, msg)
		}
	}
	if !res.HasInjections {
		return nil
	}
	uses, err := r.SiteUses(ctx, userID)
	if err != nil {
		return err
	}
	off, err := r.DisabledSites(ctx, userID)
	if err != nil {
		return err
	}
	// "Your sites" are the enabled ones and any used one since switched off, so used never exceeds the total.
	for _, site := range siteOrder {
		name := siteNames[site]
		_, used := uses[name]
		if used {
			res.SitesUsed++
		}
		if used || !off[name] {
			res.SitesTotal++
		}
	}
	return nil
}

// recapMedication is a medication's line of the recap from its doses, oldest first; nil without a dose.
func recapMedication(m store.Medication, doses []store.DoseAmount, loc *time.Location) *apiv1.RecapMedication {
	if len(doses) == 0 || m.FirstDoseAt == nil {
		return nil
	}
	amounts := make([]int64, 0, len(doses))
	for _, d := range doses {
		amounts = append(amounts, d.AmountMinor)
	}
	steps, earlier := recap.Steps(amounts, constants.MaxRecapSteps)
	return &apiv1.RecapMedication{MedicationId: m.ID, Name: medicationMsg(m).GetName(), Unit: m.Unit, Archived: m.Archived,
		FirstDoseDate: schedule.DateOf(timeUnix(*m.FirstDoseAt), loc).String(), Doses: m.DoseCount,
		CurrentAmountMinor: amounts[len(amounts)-1], StepsMinor: steps, EarlierSteps: earlier}
}

// recapEffects sets the side effects with the most entries, ties as compareEffects.
func (s *Service) recapEffects(ctx context.Context, r store.Reads, res *apiv1.GetRecapResponse) error {
	counts, err := r.CountSideEffects(ctx, caller(ctx), store.Range{})
	if err != nil {
		return err
	}
	slices.SortFunc(counts, func(a, b store.EffectCount) int {
		if c := cmp.Compare(b.Count, a.Count); c != 0 {
			return c
		}
		return compareEffects(a.Effect, a.TypeName, b.Effect, b.TypeName)
	})
	for _, c := range counts[:min(len(counts), constants.RecapTopEffects)] {
		res.TopEffects = append(res.TopEffects, &apiv1.EffectCount{Effect: effectRefMsg(c.Effect, c.TypeID), Name: c.TypeName,
			Count: int32(c.Count)})
	}
	return nil
}

// recapMaintenance is the weeks since the maintenance date and the share of local days from it to today whose last
// weight is inside the band; nil while maintenance mode is off.
func (s *Service) recapMaintenance(ctx context.Context, r store.Reads, p store.Profile, loc *time.Location,
	today schedule.Date) (*apiv1.RecapMaintenance, error) {
	b, on := bandOf(p)
	since, ok := schedule.ParseDate(p.MaintenanceSince)
	if !on || !ok {
		return nil, nil
	}
	stored, err := r.WeightsBetween(ctx, caller(ctx), weight.Midnight(since, loc).Unix(),
		weight.Midnight(today.AddDays(1), loc).Unix())
	if err != nil {
		return nil, err
	}
	var days []units.Mass
	var last schedule.Date
	for _, w := range stored {
		day := schedule.DateOf(timeUnix(w.MeasuredAt), loc)
		if len(days) > 0 && day == last {
			days[len(days)-1] = weightMass(w)
			continue
		}
		days, last = append(days, weightMass(w)), day
	}
	return &apiv1.RecapMaintenance{SinceDate: since.String(), Weeks: int32(recap.Weeks(since, today)),
		WeighedDays: int32(len(days)), InsidePercent: int32(recap.Percent(maintenance.Share(days, b), len(days))),
		Low: massMsg(b.Low()), High: massMsg(b.High())}, nil
}
