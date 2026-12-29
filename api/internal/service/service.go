// Package service implements GlpbuddyService, one method per RPC. The kit's interceptor chain has
// authenticated, validated and authorized every call before a method runs.
package service

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"regexp"
	"time"

	"connectrpc.com/connect"
	"github.com/davcs86/homelab-tenant-kit/go/principal"
	"github.com/davcs86/homelab-tenant-kit/go/rpc"
	kitstore "github.com/davcs86/homelab-tenant-kit/go/store"

	"github.com/davcs86/glpbuddy/api/internal/catalog"
	"github.com/davcs86/glpbuddy/api/internal/constants"
	"github.com/davcs86/glpbuddy/api/internal/store"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
	apiv1connect "github.com/davcs86/glpbuddy/gen/glpbuddy/v1/glpbuddyv1connect"
)

// ssoProofMaxAge bounds how old a fresh sign-in may be when it confirms an erasure (design spec 5.5).
const ssoProofMaxAge = 5 * time.Minute

// Service implements apiv1connect.GlpbuddyServiceHandler.
type Service struct {
	db       *kitstore.DB
	log      *slog.Logger
	now      func() time.Time
	authMode string
	// insightsMax is how many entries of one kind an insights call reads before it refuses.
	insightsMax int

	notifications Notifications

	exports        exportGuard
	exportMaxBytes int
	exportMaxRows  int
	exportHook     func(ctx context.Context)
}

// Option configures a Service beyond what the kit's main passes.
type Option func(*Service)

// WithClock replaces the clock that schedules read (tests set a fixed instant).
func WithClock(now func() time.Time) Option { return func(s *Service) { s.now = now } }

// WithAuthMode sets the sign-in mode (local, oidc or both); without it New reads AUTH_MODE, as the kit does.
func WithAuthMode(mode string) Option { return func(s *Service) { s.authMode = mode } }

// WithInsightsMaxEntries replaces the entry cap of an insights call (tests set a small one).
func WithInsightsMaxEntries(n int) Option { return func(s *Service) { s.insightsMax = n } }

// WithExportMaxBytes replaces the size cap of an export file (tests set a small one).
func WithExportMaxBytes(n int) Option { return func(s *Service) { s.exportMaxBytes = n } }

// WithExportMaxRows replaces the row cap of the data export (tests set a small one).
func WithExportMaxRows(n int) Option { return func(s *Service) { s.exportMaxRows = n } }

// WithExportHook runs f while an export holds its guard, before any read (tests hold an export open).
func WithExportHook(f func(ctx context.Context)) Option { return func(s *Service) { s.exportHook = f } }

var _ apiv1connect.GlpbuddyServiceHandler = (*Service)(nil)

// New returns the service over db; log receives the causes of internal errors.
func New(db *kitstore.DB, log *slog.Logger, opts ...Option) *Service {
	s := &Service{db: db, log: log, now: time.Now, insightsMax: constants.MaxInsightsEntries,
		exportMaxBytes: constants.MaxExportBytes, exportMaxRows: constants.MaxExportRows, authMode: cmp.Or(os.Getenv("AUTH_MODE"), "both")}
	for _, o := range opts {
		o(s)
	}
	return s
}

// caller is the person the chain authenticated; every method on a record acts on this id only.
func caller(ctx context.Context) string { return principal.FromContext(ctx).UserID }

// sourceOf is where an entry the caller adds comes from: a user without a web session reached the method through
// MCP (kit session/session.go sets Session for sessions only); pinned by the MCP tests of plan 11 Task 3.
func sourceOf(ctx context.Context) string {
	if p := principal.FromContext(ctx); p.Kind == principal.User && !p.Session {
		return store.SourceMCP
	}
	return store.SourceApp
}

var submissionKeyPattern = regexp.MustCompile(constants.SubmissionKeyPattern)

// submissionKey is the key a form sends with its new entry, "" without one: the same key again stores nothing.
func submissionKey(h http.Header) (string, error) {
	keys := h.Values("Idempotency-Key")
	if len(keys) == 0 {
		return "", nil
	}
	if len(keys) != 1 || !submissionKeyPattern.MatchString(keys[0]) {
		return "", invalid("idempotency_key")
	}
	return keys[0], nil
}

func alreadySaved() error { return rpc.Refuse(connect.CodeFailedPrecondition, "entry_already_saved") }

func sourceMsg(s string) apiv1.EntrySource {
	switch s {
	case store.SourceMCP:
		return apiv1.EntrySource_ENTRY_SOURCE_MCP
	case store.SourceApp:
		return apiv1.EntrySource_ENTRY_SOURCE_APP
	}
	return apiv1.EntrySource_ENTRY_SOURCE_UNSPECIFIED
}

func (s *Service) GetStatus(context.Context, *connect.Request[apiv1.GetStatusRequest]) (*connect.Response[apiv1.GetStatusResponse], error) {
	return connect.NewResponse(&apiv1.GetStatusResponse{Ok: true}), nil
}

func (s *Service) GetProfile(ctx context.Context, _ *connect.Request[apiv1.GetProfileRequest]) (*connect.Response[apiv1.GetProfileResponse], error) {
	p, err := store.GetProfile(ctx, s.db, caller(ctx))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound()
	}
	if err != nil {
		return nil, s.internal(ctx, "get profile", err)
	}
	return connect.NewResponse(&apiv1.GetProfileResponse{Profile: profileMsg(p)}), nil
}

func (s *Service) CreateProfile(ctx context.Context, req *connect.Request[apiv1.CreateProfileRequest]) (*connect.Response[apiv1.CreateProfileResponse], error) {
	p, err := profileFrom(req.Msg.GetSettings(), s.now())
	if err != nil {
		return nil, err
	}
	switch err := store.CreateProfile(ctx, s.db, caller(ctx), p); {
	case errors.Is(err, store.ErrExists):
		return nil, connect.NewError(connect.CodeAlreadyExists, errors.New("the profile exists"))
	case err != nil:
		return nil, s.internal(ctx, "create profile", err)
	}
	stored, err := store.GetProfile(ctx, s.db, caller(ctx))
	if err != nil {
		return nil, s.internal(ctx, "create profile", err)
	}
	return connect.NewResponse(&apiv1.CreateProfileResponse{Profile: profileMsg(stored)}), nil
}

func (s *Service) UpdateProfile(ctx context.Context, req *connect.Request[apiv1.UpdateProfileRequest]) (*connect.Response[apiv1.UpdateProfileResponse], error) {
	now := s.now()
	p, err := profileFrom(req.Msg.GetSettings(), now)
	if err != nil {
		return nil, err
	}
	switch err := store.UpdateProfile(ctx, s.db, caller(ctx), p, now); {
	case errors.Is(err, sql.ErrNoRows):
		return nil, notFound()
	case err != nil:
		return nil, s.internal(ctx, "update profile", err)
	}
	stored, err := store.GetProfile(ctx, s.db, caller(ctx))
	if err != nil {
		return nil, s.internal(ctx, "update profile", err)
	}
	return connect.NewResponse(&apiv1.UpdateProfileResponse{Profile: profileMsg(stored)}), nil
}

func (s *Service) ListCatalog(context.Context, *connect.Request[apiv1.ListCatalogRequest]) (*connect.Response[apiv1.ListCatalogResponse], error) {
	res := &apiv1.ListCatalogResponse{}
	for _, e := range catalog.Entries() {
		route := apiv1.Route_ROUTE_INJECTION
		if e.Route == "oral" {
			route = apiv1.Route_ROUTE_ORAL
		}
		res.Entries = append(res.Entries, &apiv1.CatalogEntry{Id: e.ID, GenericName: e.GenericName,
			Brands: e.Brands, Route: route, Unit: e.Unit, StrengthsMinor: e.StrengthsMinor, UsualIntervalDays: e.UsualIntervalDays})
	}
	return connect.NewResponse(res), nil
}

func (s *Service) EraseMyRecord(ctx context.Context, req *connect.Request[apiv1.EraseMyRecordRequest]) (*connect.Response[apiv1.EraseMyRecordResponse], error) {
	userID := caller(ctx)
	proof := req.Msg.GetSsoProof()
	linked, hasSSO, err := store.SSOIdentity(ctx, s.db, userID, proof.GetIssuer(), proof.GetSubject())
	if err != nil {
		return nil, s.internal(ctx, "erase record", err)
	}
	// A fresh sign-in proves it is the person only where single sign-on is offered (design spec 5.5).
	if hasSSO && s.authMode != "local" {
		at := proof.GetAuthTime().AsTime()
		age := s.now().Sub(at)
		if proof == nil || !linked || age > ssoProofMaxAge || age < -time.Minute {
			return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("a fresh single sign-on is required"))
		}
	}
	if err := store.EraseRecord(ctx, s.db, userID); err != nil {
		return nil, s.internal(ctx, "erase record", err)
	}
	s.log.InfoContext(ctx, "record erased", slog.String("user_id", userID))
	return connect.NewResponse(&apiv1.EraseMyRecordResponse{}), nil
}

func (s *Service) EraseDisabledUserRecord(ctx context.Context, req *connect.Request[apiv1.EraseDisabledUserRecordRequest]) (*connect.Response[apiv1.EraseDisabledUserRecordResponse], error) {
	switch err := store.EraseRecordIfDisabled(ctx, s.db, req.Msg.GetUserId()); {
	case errors.Is(err, store.ErrEnabled):
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("the person is not disabled"))
	case err != nil:
		return nil, s.internal(ctx, "erase disabled record", err)
	}
	s.log.InfoContext(ctx, "disabled record erased", slog.String("user_id", req.Msg.GetUserId()),
		slog.String("by", caller(ctx)))
	return connect.NewResponse(&apiv1.EraseDisabledUserRecordResponse{}), nil
}

// notFound is the one answer for another person's row and for no row at all.
func notFound() error { return connect.NewError(connect.CodeNotFound, errors.New("not found")) }

// internal logs the cause's class and returns an opaque error: the cause's text may quote a stored value.
// Never log that text or request content here.
func (s *Service) internal(ctx context.Context, op string, cause error) error {
	s.log.ErrorContext(ctx, "service: "+op+" failed", slog.String("error", kitstore.ErrorClass(cause)))
	return connect.NewError(connect.CodeInternal, errors.New("internal error"))
}
