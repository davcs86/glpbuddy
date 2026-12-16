package service

import (
	"context"

	"connectrpc.com/connect"

	"github.com/davcs86/glpbuddy/api/internal/constants"
	"github.com/davcs86/glpbuddy/api/internal/store"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

func (s *Service) GetHome(ctx context.Context, _ *connect.Request[apiv1.GetHomeRequest]) (*connect.Response[apiv1.GetHomeResponse], error) {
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
	doses, _, err := s.listDoses(ctx, page{limit: constants.HomeLatestEntries})
	if err != nil {
		return nil, err
	}
	res.Latest = entriesOf(doses)
	return connect.NewResponse(res), nil
}
