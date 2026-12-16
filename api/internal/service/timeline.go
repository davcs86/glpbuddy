package service

import (
	"cmp"
	"context"
	"slices"

	"connectrpc.com/connect"

	"github.com/davcs86/glpbuddy/api/internal/store"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

// listEntries reads one page of doses and skipped scheduled doses merged newest first, and the next page's token.
func (s *Service) listEntries(ctx context.Context, p page) ([]*apiv1.TimelineEntry, string, error) {
	doses, err := store.ListDoses(ctx, s.db, caller(ctx), p.r, p.limit+1)
	if err != nil {
		return nil, "", s.internal(ctx, "list entries", err)
	}
	skipped, err := store.ListSkipped(ctx, s.db, caller(ctx), p.r, p.limit+1)
	if err != nil {
		return nil, "", s.internal(ctx, "list entries", err)
	}
	type item struct {
		at    store.Cursor
		entry *apiv1.TimelineEntry
	}
	var items []item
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
	// Doses and skipped scheduled doses are the dose kind; later kinds merge into the same newest-first order.
	if types := req.Msg.GetTypes(); len(types) > 0 && !slices.Contains(types, apiv1.EntryType_ENTRY_TYPE_DOSE) {
		return connect.NewResponse(&apiv1.GetTimelineResponse{}), nil
	}
	entries, next, err := s.listEntries(ctx, p)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&apiv1.GetTimelineResponse{Entries: entries, NextPageToken: next}), nil
}
