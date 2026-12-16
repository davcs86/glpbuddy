package service

import (
	"cmp"
	"context"
	"slices"

	"connectrpc.com/connect"

	"github.com/davcs86/glpbuddy/api/internal/schedule"
	"github.com/davcs86/glpbuddy/api/internal/store"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

// listEntries reads one page of entries merged newest first, and the next page's token: doses and skipped scheduled
// doses with withDoses, weights with withWeights, side effects with withSideEffects, intakes with withIntakes.
func (s *Service) listEntries(ctx context.Context, p page, withDoses, withWeights, withSideEffects, withIntakes bool) ([]*apiv1.TimelineEntry, string, error) {
	var doses []store.Dose
	var skipped []store.Occurrence
	var weights []store.Weight
	var err error
	if withDoses {
		if doses, err = store.ListDoses(ctx, s.db, caller(ctx), p.r, p.limit+1); err != nil {
			return nil, "", s.internal(ctx, "list entries", err)
		}
		if skipped, err = store.ListSkipped(ctx, s.db, caller(ctx), p.r, p.limit+1); err != nil {
			return nil, "", s.internal(ctx, "list entries", err)
		}
	}
	if withWeights {
		if weights, err = store.ListWeights(ctx, s.db, caller(ctx), p.r, p.limit+1); err != nil {
			return nil, "", s.internal(ctx, "list entries", err)
		}
	}
	var sideEffects []store.SideEffect
	if withSideEffects {
		if sideEffects, err = store.ListSideEffects(ctx, s.db, caller(ctx), p.r, p.limit+1); err != nil {
			return nil, "", s.internal(ctx, "list entries", err)
		}
	}
	var intakes []store.Intake
	if withIntakes {
		if intakes, err = store.ListIntakes(ctx, s.db, caller(ctx), p.r, p.limit+1); err != nil {
			return nil, "", s.internal(ctx, "list entries", err)
		}
	}
	type item struct {
		at    store.Cursor
		entry *apiv1.TimelineEntry
	}
	var items []item
	for _, w := range weights {
		items = append(items, item{store.Cursor{TakenAt: w.MeasuredAt, ID: w.ID},
			&apiv1.TimelineEntry{Entry: &apiv1.TimelineEntry_Weight{Weight: weightMsg(w)}}})
	}
	for _, in := range intakes {
		items = append(items, item{store.Cursor{TakenAt: in.At, ID: in.ID},
			&apiv1.TimelineEntry{Entry: &apiv1.TimelineEntry_Intake{Intake: intakeMsg(in)}}})
	}
	for _, e := range sideEffects {
		items = append(items, item{store.Cursor{TakenAt: e.OccurredAt, ID: e.ID},
			&apiv1.TimelineEntry{Entry: &apiv1.TimelineEntry_SideEffect{SideEffect: sideEffectMsg(e)}}})
	}
	for _, d := range doses {
		items = append(items, item{store.Cursor{TakenAt: d.TakenAt, ID: d.ID},
			&apiv1.TimelineEntry{Entry: &apiv1.TimelineEntry_Dose{Dose: doseMsg(d, s.now())}}})
	}
	for _, o := range skipped {
		items = append(items, item{store.Cursor{TakenAt: o.DueAt, ID: o.ID},
			&apiv1.TimelineEntry{Entry: &apiv1.TimelineEntry_Skipped{Skipped: occurrenceMsg(o)}}})
	}
	slices.SortFunc(items, func(a, b item) int {
		return cmp.Or(cmp.Compare(b.at.TakenAt, a.at.TakenAt), cmp.Compare(b.at.ID, a.at.ID))
	})
	next := ""
	if len(items) > p.limit {
		items = items[:p.limit]
		next = encodeToken(items[len(items)-1].at)
	}
	out := make([]*apiv1.TimelineEntry, 0, len(items))
	for _, it := range items {
		out = append(out, it.entry)
	}
	return out, next, nil
}

func (s *Service) GetTimeline(ctx context.Context, req *connect.Request[apiv1.GetTimelineRequest]) (*connect.Response[apiv1.GetTimelineResponse], error) {
	p, err := pageOf(req.Msg.GetFrom(), req.Msg.GetTo(), req.Msg.GetPageToken(), req.Msg.GetPageSize())
	if err != nil {
		return nil, err
	}
	// Doses and skipped scheduled doses are the dose kind; every kind merges into one newest-first order.
	types := req.Msg.GetTypes()
	all := len(types) == 0
	entries, next, err := s.listEntries(ctx, p, all || slices.Contains(types, apiv1.EntryType_ENTRY_TYPE_DOSE),
		all || slices.Contains(types, apiv1.EntryType_ENTRY_TYPE_WEIGHT),
		all || slices.Contains(types, apiv1.EntryType_ENTRY_TYPE_SIDE_EFFECT),
		all || slices.Contains(types, apiv1.EntryType_ENTRY_TYPE_INTAKE))
	if err != nil {
		return nil, err
	}
	res := &apiv1.GetTimelineResponse{Entries: entries, NextPageToken: next}
	if res.DayTotals, err = s.pageDayTotals(ctx, entries); err != nil {
		return nil, err
	}
	return connect.NewResponse(res), nil
}

// pageDayTotals is the whole-day totals of each local date holding an intake among entries, newest first.
func (s *Service) pageDayTotals(ctx context.Context, entries []*apiv1.TimelineEntry) ([]*apiv1.DailyIntake, error) {
	loc, err := store.ZoneOf(ctx, s.db, caller(ctx))
	if err != nil {
		return nil, s.internal(ctx, "day totals", err)
	}
	var dates []schedule.Date
	for _, e := range entries {
		if in := e.GetIntake(); in != nil {
			if d := schedule.DateOf(in.GetAt().AsTime(), loc); !slices.Contains(dates, d) {
				dates = append(dates, d)
			}
		}
	}
	return s.dailyIntake(ctx, loc, dates)
}
