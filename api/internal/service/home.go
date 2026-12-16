package service

import (
	"context"
	"database/sql"
	"errors"
	"slices"

	"connectrpc.com/connect"

	"github.com/davcs86/glpbuddy/api/internal/constants"
	"github.com/davcs86/glpbuddy/api/internal/schedule"
	"github.com/davcs86/glpbuddy/api/internal/store"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

func (s *Service) GetHome(ctx context.Context, _ *connect.Request[apiv1.GetHomeRequest]) (*connect.Response[apiv1.GetHomeResponse], error) {
	if err := s.sync(ctx); err != nil {
		return nil, err
	}
	active, injection, err := store.HasActiveMedication(ctx, s.db, caller(ctx))
	if err != nil {
		return nil, s.internal(ctx, "get home", err)
	}
	res := &apiv1.GetHomeResponse{HasMedication: active}
	if injection {
		sites, uses, err := s.sites(ctx)
		if err != nil {
			return nil, err
		}
		res.SuggestedSite = sites.GetNext()
		if u, ok := uses[siteNames[sites.GetNext()]]; ok {
			res.SuggestedLastUsed = instant(u.LastUsed)
		}
	}
	if res.NextDoses, err = s.nextDoses(ctx); err != nil {
		return nil, err
	}
	late, err := store.LateQuestions(ctx, s.db, caller(ctx), s.now().Unix())
	if err != nil {
		return nil, s.internal(ctx, "get home", err)
	}
	for _, d := range late {
		msg, err := s.fullDoseMsg(ctx, d)
		if err != nil {
			return nil, err
		}
		res.LateQuestions = append(res.LateQuestions, msg)
	}
	if res.Latest, _, err = s.listEntries(ctx, page{limit: constants.HomeLatestEntries}, true, true, true, true); err != nil {
		return nil, err
	}
	if res.Weight, err = s.homeWeight(ctx); err != nil {
		return nil, s.internal(ctx, "get home", err)
	}
	if res.Level, err = s.homeLevel(ctx); err != nil {
		return nil, err
	}
	if res.Intake, err = s.homeIntake(ctx); err != nil {
		return nil, err
	}
	return connect.NewResponse(res), nil
}

// homeIntake is today's totals in the person's zone and the daily targets.
func (s *Service) homeIntake(ctx context.Context) (*apiv1.HomeIntake, error) {
	loc, err := store.ZoneOf(ctx, s.db, caller(ctx))
	if err != nil {
		return nil, s.internal(ctx, "home intake", err)
	}
	today, err := s.dailyIntake(ctx, loc, []schedule.Date{schedule.DateOf(s.now(), loc)})
	if err != nil {
		return nil, err
	}
	targets, err := s.intakeTargets(ctx)
	if err != nil {
		return nil, err
	}
	return &apiv1.HomeIntake{Today: today[0], Targets: targets}, nil
}

// nextDoses is one NextDose per active medication: scheduled ones by their next due time, then paused ones, then
// unscheduled ones, each group in the medications' order.
func (s *Service) nextDoses(ctx context.Context) ([]*apiv1.NextDose, error) {
	meds, err := store.ListMedications(ctx, s.db, caller(ctx), false)
	if err != nil {
		return nil, s.internal(ctx, "next doses", err)
	}
	out := make([]*apiv1.NextDose, 0, len(meds))
	for _, m := range meds {
		nd := &apiv1.NextDose{MedicationId: m.ID, Unit: m.Unit}
		sc, err := store.GetSchedule(ctx, s.db, caller(ctx), m.ID)
		if errors.Is(err, sql.ErrNoRows) {
			out = append(out, nd)
			continue
		}
		if err != nil {
			return nil, s.internal(ctx, "next doses", err)
		}
		nd.Scheduled, nd.Paused, nd.IntervalDays = true, sc.Paused, int32(sc.IntervalDays)
		nd.AmountMinor = sc.Steps[sc.Current().Step-1].AmountMinor
		next, err := store.ListUpcoming(ctx, s.db, caller(ctx), m.ID, store.Range{}, 1)
		if err != nil {
			return nil, s.internal(ctx, "next doses", err)
		}
		if len(next) > 0 {
			nd.Next = occurrenceMsg(next[0])
		}
		out = append(out, nd)
	}
	rank := func(n *apiv1.NextDose) int {
		switch {
		case n.GetNext() != nil:
			return 0
		case n.GetScheduled():
			return 1
		}
		return 2
	}
	slices.SortStableFunc(out, func(a, b *apiv1.NextDose) int {
		if ra, rb := rank(a), rank(b); ra != rb {
			return ra - rb
		}
		if a.GetNext() != nil {
			return a.GetNext().GetDueAt().AsTime().Compare(b.GetNext().GetDueAt().AsTime())
		}
		return 0
	})
	return out, nil
}
