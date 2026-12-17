package service

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"connectrpc.com/connect"
	"github.com/davcs86/homelab-tenant-kit/go/rpc"

	"github.com/davcs86/glpbuddy/api/internal/constants"
	"github.com/davcs86/glpbuddy/api/internal/pdf"
	"github.com/davcs86/glpbuddy/api/internal/recordfile"
	"github.com/davcs86/glpbuddy/api/internal/schedule"
	"github.com/davcs86/glpbuddy/api/internal/store"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

// exportGuard holds the people whose export is being made; one per person across every kind of export.
type exportGuard struct {
	mu   sync.Mutex
	busy map[string]bool
}

// errExportTooLarge reports a file past its size cap.
var errExportTooLarge = errors.New("service: the export is too large")

// beginExport takes userID's guard, or answers resource_exhausted export_running; release gives it back and is safe
// to call more than once.
func (s *Service) beginExport(_ context.Context, userID string) (release func(), err error) {
	g := &s.exports
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.busy[userID] {
		return nil, rpc.Refuse(connect.CodeResourceExhausted, "export_running")
	}
	if g.busy == nil {
		g.busy = map[string]bool{}
	}
	g.busy[userID] = true
	var once sync.Once
	return func() {
		once.Do(func() {
			g.mu.Lock()
			delete(g.busy, userID)
			g.mu.Unlock()
		})
	}, nil
}

// limitWriter writes to w until max bytes, then fails with errExportTooLarge.
type limitWriter struct {
	w   *bytes.Buffer
	max int
}

func (l *limitWriter) Write(p []byte) (int, error) {
	if l.w.Len()+len(p) > l.max {
		return 0, errExportTooLarge
	}
	return l.w.Write(p)
}

// exportDone writes the one log line of an export: ids and enumerated facts, never a value.
func (s *Service) exportDone(ctx context.Context, kind, outcome string, bytes int, start time.Time) {
	s.log.InfoContext(ctx, "export", slog.String("user_id", caller(ctx)), slog.String("kind", kind),
		slog.String("outcome", outcome), slog.Int("bytes", bytes), slog.Int64("duration_ms", time.Since(start).Milliseconds()))
}

func (s *Service) ExportRecord(ctx context.Context, req *connect.Request[apiv1.ExportRecordRequest]) (*connect.Response[apiv1.ExportRecordResponse], error) {
	start := time.Now()
	kind, write := "json", recordfile.JSON
	if req.Msg.GetFormat() == apiv1.RecordFormat_RECORD_FORMAT_CSV_ZIP {
		kind, write = "csv", recordfile.CSVZip
	}
	userID := caller(ctx)
	release, err := s.beginExport(ctx, userID)
	if err != nil {
		s.exportDone(ctx, kind, "running", 0, start)
		return nil, err
	}
	defer release()
	if s.exportHook != nil {
		s.exportHook(ctx)
	}
	tables, err := store.ReadRecord(ctx, s.db, userID, s.exportMaxRows)
	if errors.Is(err, store.ErrTooManyRows) {
		s.exportDone(ctx, kind, "too_large", 0, start)
		return nil, rpc.Refuse(connect.CodeFailedPrecondition, "export_too_large")
	}
	if err != nil {
		s.exportDone(ctx, kind, "failed", 0, start)
		return nil, s.internal(ctx, "export record", err)
	}
	var buf bytes.Buffer
	switch err := write(&limitWriter{w: &buf, max: s.exportMaxBytes}, tables, s.now()); {
	case errors.Is(err, errExportTooLarge):
		s.exportDone(ctx, kind, "too_large", 0, start)
		return nil, rpc.Refuse(connect.CodeFailedPrecondition, "export_too_large")
	case err != nil:
		s.exportDone(ctx, kind, "failed", 0, start)
		return nil, s.internal(ctx, "export record", err)
	}
	s.exportDone(ctx, kind, "made", buf.Len(), start)
	return connect.NewResponse(&apiv1.ExportRecordResponse{Content: buf.Bytes()}), nil
}

func (s *Service) ExportPdf(ctx context.Context, req *connect.Request[apiv1.ExportPdfRequest]) (*connect.Response[apiv1.ExportPdfResponse], error) {
	start := time.Now()
	from, fromOK := schedule.ParseDate(req.Msg.GetFromDate())
	to, toOK := schedule.ParseDate(req.Msg.GetToDate())
	if !fromOK || !toOK || before(to, from) || before(from.AddDays(constants.MaxPdfRangeDays-1), to) {
		return nil, invalid("export_range")
	}
	release, err := s.beginExport(ctx, caller(ctx))
	if err != nil {
		s.exportDone(ctx, "pdf", "running", 0, start)
		return nil, err
	}
	defer release()
	if s.exportHook != nil {
		s.exportHook(ctx)
	}
	doc, err := s.clinicianPdf(ctx, from, to, req.Msg.GetSections(), req.Msg.GetIncludeNotes())
	var refusal *connect.Error
	switch {
	case errors.Is(err, errTooManyRows):
		s.exportDone(ctx, "pdf", "too_large", 0, start)
		return nil, rpc.Refuse(connect.CodeFailedPrecondition, "export_too_large")
	case errors.As(err, &refusal) && refusal.Code() != connect.CodeInternal:
		return nil, err
	case err != nil:
		s.exportDone(ctx, "pdf", "failed", 0, start)
		if errors.As(err, &refusal) {
			return nil, err
		}
		return nil, s.internal(ctx, "export pdf", err)
	}
	b, err := doc.Bytes(s.exportMaxBytes)
	switch {
	case errors.Is(err, pdf.ErrTooLarge):
		s.exportDone(ctx, "pdf", "too_large", 0, start)
		return nil, rpc.Refuse(connect.CodeFailedPrecondition, "export_too_large")
	case err != nil:
		s.exportDone(ctx, "pdf", "failed", 0, start)
		return nil, s.internal(ctx, "export pdf", err)
	}
	s.exportDone(ctx, "pdf", "made", len(b), start)
	return connect.NewResponse(&apiv1.ExportPdfResponse{Pdf: b}), nil
}
