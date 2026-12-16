package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"connectrpc.com/connect"
	"github.com/davcs86/homelab-tenant-kit/go/rpc"

	"github.com/davcs86/glpbuddy/api/internal/schedule"
	"github.com/davcs86/glpbuddy/api/internal/store"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

var occurrenceStates = map[apiv1.OccurrenceState]string{apiv1.OccurrenceState_OCCURRENCE_STATE_PENDING: "pending",
	apiv1.OccurrenceState_OCCURRENCE_STATE_DONE: "done", apiv1.OccurrenceState_OCCURRENCE_STATE_SKIPPED: "skipped",
	apiv1.OccurrenceState_OCCURRENCE_STATE_EXPIRED: "expired"}

func occurrenceMsg(o store.Occurrence) *apiv1.Occurrence {
	return &apiv1.Occurrence{Id: o.ID, MedicationId: o.MedicationID, DueAt: instant(o.DueAt),
		PlannedAmountMinor: o.PlannedAmountMinor, Unit: o.Unit, State: reverse(occurrenceStates, o.State)}
}

func scheduleMsg(sc store.Schedule) *apiv1.Schedule {
	cur := sc.Current()
	msg := &apiv1.Schedule{Id: sc.ID, MedicationId: sc.MedicationID, IntervalDays: int32(sc.IntervalDays),
		AnchorDate: sc.Anchor, ClockTime: fmt.Sprintf("%02d:%02d", sc.ClockMinutes/60, sc.ClockMinutes%60),
		Position: &apiv1.SchedulePosition{Step: int32(cur.Step), Taken: int32(cur.Taken)}, Paused: sc.Paused,
		Remind: sc.Remind, SecondReminderHours: int32(sc.SecondReminderHours)}
	for _, st := range sc.Steps {
		msg.Steps = append(msg.Steps, &apiv1.ScheduleStep{AmountMinor: st.AmountMinor, Doses: int32(st.Doses)})
	}
	return msg
}

func archivedRefusal() error {
	return rpc.Refuse(connect.CodeFailedPrecondition, "medication_archived")
}

// sync brings the caller's occurrences up to now; until a worker does, reads that show them call it first.
func (s *Service) sync(ctx context.Context) error {
	if err := store.SyncAll(ctx, s.db, caller(ctx), s.now()); err != nil {
		return s.internal(ctx, "sync schedules", err)
	}
	return nil
}

func (s *Service) schedule(ctx context.Context, medicationID string) (*apiv1.Schedule, error) {
	sc, err := store.GetSchedule(ctx, s.db, caller(ctx), medicationID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound()
	}
	if err != nil {
		return nil, s.internal(ctx, "get schedule", err)
	}
	return scheduleMsg(sc), nil
}

func (s *Service) GetSchedule(ctx context.Context, req *connect.Request[apiv1.GetScheduleRequest]) (*connect.Response[apiv1.GetScheduleResponse], error) {
	if err := s.sync(ctx); err != nil {
		return nil, err
	}
	msg, err := s.schedule(ctx, req.Msg.GetMedicationId())
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&apiv1.GetScheduleResponse{Schedule: msg}), nil
}

func (s *Service) PutSchedule(ctx context.Context, req *connect.Request[apiv1.PutScheduleRequest]) (*connect.Response[apiv1.PutScheduleResponse], error) {
	m := req.Msg
	if _, ok := schedule.ParseDate(m.GetAnchorDate()); !ok {
		return nil, invalid("anchor_date")
	}
	var h, mi int
	if _, err := fmt.Sscanf(m.GetClockTime(), "%d:%d", &h, &mi); err != nil {
		return nil, invalid("clock_time")
	}
	in := store.Schedule{MedicationID: m.GetMedicationId(), IntervalDays: int(m.GetIntervalDays()),
		Anchor: m.GetAnchorDate(), ClockMinutes: h*60 + mi, Remind: m.GetRemind(),
		SecondReminderHours: int(m.GetSecondReminderHours())}
	for _, st := range m.GetSteps() {
		in.Steps = append(in.Steps, schedule.Step{AmountMinor: st.GetAmountMinor(), Doses: int(st.GetDoses())})
	}
	var pos *schedule.Position
	if p := m.GetPosition(); p != nil {
		pos = &schedule.Position{Step: int(p.GetStep()), Taken: int(p.GetTaken())}
	}
	switch err := store.PutSchedule(ctx, s.db, caller(ctx), in, pos, s.now()); {
	case errors.Is(err, sql.ErrNoRows):
		return nil, notFound()
	case errors.Is(err, store.ErrArchived):
		return nil, archivedRefusal()
	case err != nil:
		return nil, s.internal(ctx, "put schedule", err)
	}
	msg, err := s.schedule(ctx, m.GetMedicationId())
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&apiv1.PutScheduleResponse{Schedule: msg}), nil
}

func (s *Service) PauseSchedule(ctx context.Context, req *connect.Request[apiv1.PauseScheduleRequest]) (*connect.Response[apiv1.PauseScheduleResponse], error) {
	switch err := store.PauseSchedule(ctx, s.db, caller(ctx), req.Msg.GetMedicationId(), s.now()); {
	case errors.Is(err, sql.ErrNoRows):
		return nil, notFound()
	case err != nil:
		return nil, s.internal(ctx, "pause schedule", err)
	}
	return connect.NewResponse(&apiv1.PauseScheduleResponse{}), nil
}

func (s *Service) ResumeSchedule(ctx context.Context, req *connect.Request[apiv1.ResumeScheduleRequest]) (*connect.Response[apiv1.ResumeScheduleResponse], error) {
	switch err := store.ResumeSchedule(ctx, s.db, caller(ctx), req.Msg.GetMedicationId(), s.now()); {
	case errors.Is(err, sql.ErrNoRows):
		return nil, notFound()
	case errors.Is(err, store.ErrArchived):
		return nil, archivedRefusal()
	case err != nil:
		return nil, s.internal(ctx, "resume schedule", err)
	}
	return connect.NewResponse(&apiv1.ResumeScheduleResponse{}), nil
}

func (s *Service) SkipOccurrence(ctx context.Context, req *connect.Request[apiv1.SkipOccurrenceRequest]) (*connect.Response[apiv1.SkipOccurrenceResponse], error) {
	o, err := store.SkipOccurrence(ctx, s.db, caller(ctx), req.Msg.GetId(), s.now())
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, notFound()
	case errors.Is(err, store.ErrNotPending):
		return nil, rpc.Refuse(connect.CodeFailedPrecondition, "occurrence_not_pending")
	case err != nil:
		return nil, s.internal(ctx, "skip occurrence", err)
	}
	return connect.NewResponse(&apiv1.SkipOccurrenceResponse{Occurrence: occurrenceMsg(o)}), nil
}

// ownMedication answers not_found unless id is one of the caller's medications.
func (s *Service) ownMedication(ctx context.Context, id string) error {
	_, err := store.GetMedication(ctx, s.db, caller(ctx), id)
	if errors.Is(err, sql.ErrNoRows) {
		return notFound()
	}
	if err != nil {
		return s.internal(ctx, "read medication", err)
	}
	return nil
}

func (s *Service) ListUpcoming(ctx context.Context, req *connect.Request[apiv1.ListUpcomingRequest]) (*connect.Response[apiv1.ListUpcomingResponse], error) {
	m := req.Msg
	p, err := pageOf(m.GetFrom(), m.GetTo(), m.GetPageToken(), m.GetPageSize())
	if err != nil {
		return nil, err
	}
	if m.GetMedicationId() != "" {
		if err := s.ownMedication(ctx, m.GetMedicationId()); err != nil {
			return nil, err
		}
	}
	if err := s.sync(ctx); err != nil {
		return nil, err
	}
	occs, err := store.ListUpcoming(ctx, s.db, caller(ctx), m.GetMedicationId(), p.r, p.limit+1)
	if err != nil {
		return nil, s.internal(ctx, "list upcoming", err)
	}
	res := &apiv1.ListUpcomingResponse{}
	if len(occs) > p.limit {
		occs = occs[:p.limit]
		last := occs[len(occs)-1]
		res.NextPageToken = encodeToken(store.Cursor{TakenAt: last.DueAt, ID: last.ID})
	}
	for _, o := range occs {
		res.Occurrences = append(res.Occurrences, occurrenceMsg(o))
	}
	return connect.NewResponse(res), nil
}

func (s *Service) AnswerLateDose(ctx context.Context, req *connect.Request[apiv1.AnswerLateDoseRequest]) (*connect.Response[apiv1.AnswerLateDoseResponse], error) {
	switch err := store.AnswerLateDose(ctx, s.db, caller(ctx), req.Msg.GetDoseId(), lateStates[req.Msg.GetAnswer()], s.now()); {
	case errors.Is(err, sql.ErrNoRows):
		return nil, notFound()
	case errors.Is(err, store.ErrNoQuestion):
		return nil, rpc.Refuse(connect.CodeFailedPrecondition, "no_pending_question")
	case err != nil:
		return nil, s.internal(ctx, "answer late dose", err)
	}
	msg, err := s.doseResponse(ctx, req.Msg.GetDoseId())
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&apiv1.AnswerLateDoseResponse{Dose: msg}), nil
}

func (s *Service) MatchDose(ctx context.Context, req *connect.Request[apiv1.MatchDoseRequest]) (*connect.Response[apiv1.MatchDoseResponse], error) {
	m := req.Msg
	if err := s.ownMedication(ctx, m.GetMedicationId()); err != nil {
		return nil, err
	}
	if m.GetDoseId() != "" {
		if _, err := store.GetDose(ctx, s.db, caller(ctx), m.GetDoseId()); errors.Is(err, sql.ErrNoRows) {
			return nil, notFound()
		} else if err != nil {
			return nil, s.internal(ctx, "match dose", err)
		}
	}
	if err := s.sync(ctx); err != nil {
		return nil, err
	}
	o, err := store.MatchDose(ctx, s.db, caller(ctx), m.GetMedicationId(), m.GetTakenAt().AsTime().Unix(), m.GetDoseId())
	if err != nil {
		return nil, s.internal(ctx, "match dose", err)
	}
	res := &apiv1.MatchDoseResponse{}
	if o != nil {
		res.Occurrence = occurrenceMsg(*o)
	}
	return connect.NewResponse(res), nil
}
