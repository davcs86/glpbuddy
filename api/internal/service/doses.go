package service

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/davcs86/glpbuddy/api/internal/constants"
	"github.com/davcs86/glpbuddy/api/internal/store"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

func timeUnix(unix int64) time.Time { return time.Unix(unix, 0).UTC() }

var lateStates = map[apiv1.LateState]string{apiv1.LateState_LATE_STATE_PENDING: "pending",
	apiv1.LateState_LATE_STATE_KEEP: "keep", apiv1.LateState_LATE_STATE_COUNT: "count"}

// doseMsg is d on the wire at now: a pending question past its time has lapsed, keeping the usual day.
func doseMsg(d store.Dose, now time.Time) *apiv1.Dose {
	msg := &apiv1.Dose{Id: d.ID, MedicationId: d.MedicationID, TakenAt: instant(d.TakenAt), AmountMinor: d.AmountMinor,
		Unit: d.Unit, Site: reverse(siteNames, d.Site), Note: d.Note, Unlinked: d.Unlinked, Source: sourceMsg(d.Source)}
	if d.Settles != nil {
		msg.Settles = occurrenceMsg(*d.Settles)
	}
	if d.LateQuestion != "" && d.Settles != nil {
		state := reverse(lateStates, d.LateQuestion)
		if state == apiv1.LateState_LATE_STATE_PENDING && d.LateUntil <= now.Unix() {
			state = apiv1.LateState_LATE_STATE_KEEP
		}
		msg.LateQuestion = &apiv1.LateQuestion{State: state}
	}
	return msg
}

// fullDoseMsg is doseMsg with, for a pending question, the next dose under each answer.
func (s *Service) fullDoseMsg(ctx context.Context, d store.Dose) (*apiv1.Dose, error) {
	msg := doseMsg(d, s.now())
	if q := msg.GetLateQuestion(); q.GetState() == apiv1.LateState_LATE_STATE_PENDING {
		keep, count, ok, err := store.LateNext(ctx, s.db, caller(ctx), d.MedicationID, d.TakenAt, s.now())
		if err != nil {
			return nil, s.internal(ctx, "late next", err)
		}
		if !ok {
			// A paused schedule asks nothing until it runs again.
			msg.LateQuestion = nil
			return msg, nil
		}
		q.KeepNextAt, q.CountNextAt = timestamppb.New(keep), timestamppb.New(count)
	}
	return msg, nil
}

// doseFrom checks a dose against its medication, which must be the caller's: a pill takes no site.
func (s *Service) doseFrom(ctx context.Context, f *apiv1.DoseFields) (store.Dose, error) {
	m, err := store.GetMedication(ctx, s.db, caller(ctx), f.GetMedicationId())
	if errors.Is(err, sql.ErrNoRows) {
		return store.Dose{}, notFound()
	}
	if err != nil {
		return store.Dose{}, s.internal(ctx, "read medication", err)
	}
	if m.Route != "injection" && f.GetSite() != apiv1.Site_SITE_UNSPECIFIED {
		return store.Dose{}, invalid("site_on_pill")
	}
	return store.Dose{MedicationID: m.ID, TakenAt: f.GetTakenAt().AsTime().Unix(), AmountMinor: f.GetAmountMinor(),
		Site: siteNames[f.GetSite()], Note: f.GetNote(), Unlinked: f.GetUnlinked()}, nil
}

func (s *Service) doseResponse(ctx context.Context, id string) (*apiv1.Dose, error) {
	d, err := store.GetDose(ctx, s.db, caller(ctx), id)
	if err != nil {
		return nil, s.internal(ctx, "read dose", err)
	}
	return s.fullDoseMsg(ctx, d)
}

func (s *Service) LogDose(ctx context.Context, req *connect.Request[apiv1.LogDoseRequest]) (*connect.Response[apiv1.LogDoseResponse], error) {
	d, err := s.doseFrom(ctx, req.Msg.GetDose())
	if err != nil {
		return nil, err
	}
	key, err := submissionKey(req.Header())
	if err != nil {
		return nil, err
	}
	d.Source = sourceOf(ctx)
	id, err := store.LogDose(ctx, s.db, caller(ctx), d, key, s.now())
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, notFound()
	case errors.Is(err, store.ErrAlreadySaved):
		return nil, alreadySaved()
	case err != nil:
		return nil, s.internal(ctx, "log dose", err)
	}
	msg, err := s.doseResponse(ctx, id)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&apiv1.LogDoseResponse{Dose: msg}), nil
}

func (s *Service) UpdateDose(ctx context.Context, req *connect.Request[apiv1.UpdateDoseRequest]) (*connect.Response[apiv1.UpdateDoseResponse], error) {
	if _, err := store.GetDose(ctx, s.db, caller(ctx), req.Msg.GetId()); errors.Is(err, sql.ErrNoRows) {
		return nil, notFound()
	} else if err != nil {
		return nil, s.internal(ctx, "update dose", err)
	}
	d, err := s.doseFrom(ctx, req.Msg.GetDose())
	if err != nil {
		return nil, err
	}
	d.ID = req.Msg.GetId()
	switch err := store.UpdateDose(ctx, s.db, caller(ctx), d, s.now()); {
	case errors.Is(err, sql.ErrNoRows):
		return nil, notFound()
	case err != nil:
		return nil, s.internal(ctx, "update dose", err)
	}
	msg, err := s.doseResponse(ctx, d.ID)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&apiv1.UpdateDoseResponse{Dose: msg}), nil
}

func (s *Service) GetDose(ctx context.Context, req *connect.Request[apiv1.GetDoseRequest]) (*connect.Response[apiv1.GetDoseResponse], error) {
	d, err := store.GetDose(ctx, s.db, caller(ctx), req.Msg.GetId())
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound()
	}
	if err != nil {
		return nil, s.internal(ctx, "get dose", err)
	}
	msg, err := s.fullDoseMsg(ctx, d)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&apiv1.GetDoseResponse{Dose: msg}), nil
}

func (s *Service) DeleteDose(ctx context.Context, req *connect.Request[apiv1.DeleteDoseRequest]) (*connect.Response[apiv1.DeleteDoseResponse], error) {
	switch err := store.DeleteDose(ctx, s.db, caller(ctx), req.Msg.GetId(), s.now()); {
	case errors.Is(err, sql.ErrNoRows):
		return nil, notFound()
	case err != nil:
		return nil, s.internal(ctx, "delete dose", err)
	}
	return connect.NewResponse(&apiv1.DeleteDoseResponse{}), nil
}

// page is a list request's range and page, read from the wire.
type page struct {
	r     store.Range
	limit int
}

func pageOf(from, to *timestamppb.Timestamp, token string, size int32) (page, error) {
	p := page{limit: int(size)}
	if p.limit == 0 {
		p.limit = constants.DefaultPageSize
	}
	if from != nil {
		v := from.AsTime().Unix()
		p.r.From = &v
	}
	if to != nil {
		v := to.AsTime().Unix()
		p.r.To = &v
	}
	if token != "" {
		c, ok := decodeToken(token)
		if !ok {
			return page{}, invalid("page_token")
		}
		p.r.After = &c
	}
	return p, nil
}

// A page token is opaque to clients: the last row's (taken_at, id), base64.
func encodeToken(c store.Cursor) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strconv.FormatInt(c.TakenAt, 10) + ":" + c.ID))
}

func decodeToken(token string) (store.Cursor, bool) {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return store.Cursor{}, false
	}
	at, id, ok := strings.Cut(string(raw), ":")
	n, err := strconv.ParseInt(at, 10, 64)
	if !ok || err != nil || id == "" {
		return store.Cursor{}, false
	}
	return store.Cursor{TakenAt: n, ID: id}, true
}

// listDoses reads one page newest first, and the token of the next ("" on the last).
func (s *Service) listDoses(ctx context.Context, p page) ([]store.Dose, string, error) {
	doses, err := store.ListDoses(ctx, s.db, caller(ctx), p.r, p.limit+1)
	if err != nil {
		return nil, "", s.internal(ctx, "list doses", err)
	}
	if len(doses) <= p.limit {
		return doses, "", nil
	}
	doses = doses[:p.limit]
	last := doses[len(doses)-1]
	return doses, encodeToken(store.Cursor{TakenAt: last.TakenAt, ID: last.ID}), nil
}

func (s *Service) ListDoses(ctx context.Context, req *connect.Request[apiv1.ListDosesRequest]) (*connect.Response[apiv1.ListDosesResponse], error) {
	p, err := pageOf(req.Msg.GetFrom(), req.Msg.GetTo(), req.Msg.GetPageToken(), req.Msg.GetPageSize())
	if err != nil {
		return nil, err
	}
	doses, next, err := s.listDoses(ctx, p)
	if err != nil {
		return nil, err
	}
	res := &apiv1.ListDosesResponse{NextPageToken: next}
	for _, d := range doses {
		res.Doses = append(res.Doses, doseMsg(d, s.now()))
	}
	return connect.NewResponse(res), nil
}
