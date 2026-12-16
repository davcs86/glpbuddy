package service

import (
	"context"
	"math"

	"connectrpc.com/connect"

	"github.com/davcs86/glpbuddy/api/internal/store"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

// siteOrder is the fixed order of design spec 7.2: it lists the sites and breaks ties in the suggestion.
var siteOrder = []apiv1.Site{apiv1.Site_SITE_ABDOMEN_UPPER_LEFT, apiv1.Site_SITE_ABDOMEN_UPPER_RIGHT,
	apiv1.Site_SITE_ABDOMEN_LOWER_LEFT, apiv1.Site_SITE_ABDOMEN_LOWER_RIGHT, apiv1.Site_SITE_THIGH_LEFT,
	apiv1.Site_SITE_THIGH_RIGHT, apiv1.Site_SITE_ARM_LEFT_BACK, apiv1.Site_SITE_ARM_RIGHT_BACK}

var siteNames = map[apiv1.Site]string{
	apiv1.Site_SITE_ABDOMEN_UPPER_LEFT: "abdomen_upper_left", apiv1.Site_SITE_ABDOMEN_UPPER_RIGHT: "abdomen_upper_right",
	apiv1.Site_SITE_ABDOMEN_LOWER_LEFT: "abdomen_lower_left", apiv1.Site_SITE_ABDOMEN_LOWER_RIGHT: "abdomen_lower_right",
	apiv1.Site_SITE_THIGH_LEFT: "thigh_left", apiv1.Site_SITE_THIGH_RIGHT: "thigh_right",
	apiv1.Site_SITE_ARM_LEFT_BACK: "arm_left_back", apiv1.Site_SITE_ARM_RIGHT_BACK: "arm_right_back",
}

// sites is the caller's site states and the suggestion, derived on read (design spec 6.5, 7.2).
func (s *Service) sites(ctx context.Context) (*apiv1.GetSitesResponse, map[string]store.SiteUse, error) {
	uses, err := store.SiteUses(ctx, s.db, caller(ctx))
	if err != nil {
		return nil, nil, s.internal(ctx, "get sites", err)
	}
	off, err := store.DisabledSites(ctx, s.db, caller(ctx))
	if err != nil {
		return nil, nil, s.internal(ctx, "get sites", err)
	}
	res := &apiv1.GetSitesResponse{}
	oldest := int64(math.MaxInt64)
	for _, site := range siteOrder {
		name := siteNames[site]
		u, used := uses[name]
		st := &apiv1.SiteState{Site: site, Enabled: !off[name], TimesUsed: u.TimesUsed}
		last := int64(math.MinInt64)
		if used {
			st.LastUsed, last = instant(u.LastUsed), u.LastUsed
		}
		res.Sites = append(res.Sites, st)
		// Among enabled sites, the one used longest ago; never used counts as oldest; ties keep the earlier site.
		if st.Enabled && (res.Next == apiv1.Site_SITE_UNSPECIFIED || last < oldest) {
			res.Next, oldest = site, last
		}
	}
	return res, uses, nil
}

func (s *Service) GetSites(ctx context.Context, _ *connect.Request[apiv1.GetSitesRequest]) (*connect.Response[apiv1.GetSitesResponse], error) {
	res, _, err := s.sites(ctx)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(res), nil
}

func (s *Service) PutSiteSettings(ctx context.Context, req *connect.Request[apiv1.PutSiteSettingsRequest]) (*connect.Response[apiv1.PutSiteSettingsResponse], error) {
	on := map[string]bool{}
	for _, site := range req.Msg.GetEnabled() {
		on[siteNames[site]] = true
	}
	all := make([]string, 0, len(siteOrder))
	for _, site := range siteOrder {
		all = append(all, siteNames[site])
	}
	if err := store.PutSiteSettings(ctx, s.db, caller(ctx), all, on); err != nil {
		return nil, s.internal(ctx, "put site settings", err)
	}
	return connect.NewResponse(&apiv1.PutSiteSettingsResponse{}), nil
}
