package service

import (
	"context"
	"slices"

	"connectrpc.com/connect"

	"github.com/davcs86/glpbuddy/api/internal/store"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

func entriesOf(doses []store.Dose) []*apiv1.TimelineEntry {
	out := make([]*apiv1.TimelineEntry, 0, len(doses))
	for _, d := range doses {
		out = append(out, &apiv1.TimelineEntry{Entry: &apiv1.TimelineEntry_Dose{Dose: doseMsg(d)}})
	}
	return out
}

func (s *Service) GetTimeline(ctx context.Context, req *connect.Request[apiv1.GetTimelineRequest]) (*connect.Response[apiv1.GetTimelineResponse], error) {
	p, err := pageOf(req.Msg.GetFrom(), req.Msg.GetTo(), req.Msg.GetPageToken(), req.Msg.GetPageSize())
	if err != nil {
		return nil, err
	}
	// Doses are the only kind so far; later kinds merge into the same newest-first order.
	if types := req.Msg.GetTypes(); len(types) > 0 && !slices.Contains(types, apiv1.EntryType_ENTRY_TYPE_DOSE) {
		return connect.NewResponse(&apiv1.GetTimelineResponse{}), nil
	}
	doses, next, err := s.listDoses(ctx, p)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&apiv1.GetTimelineResponse{Entries: entriesOf(doses), NextPageToken: next}), nil
}
