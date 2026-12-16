package service_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/davcs86/glpbuddy/api/internal/service"
	"github.com/davcs86/glpbuddy/api/internal/store/migrations"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

// clock is the service's clock in these tests: schedules read it, so each test sets the instant it means.
type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *clock) set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = t
}

func utc(s string) time.Time {
	t, err := time.Parse("2006-01-02 15:04", s)
	if err != nil {
		panic(err)
	}
	return t
}

// scheduleEnv is a service whose clock reads at, and a member signed in.
func scheduleEnv(t *testing.T, at time.Time) (env, *clock, string) {
	t.Helper()
	c := &clock{t: at}
	e := newEnv(t, service.WithClock(c.now))
	_, tk := e.signIn(t, "pat", "member")
	return e, c, tk
}

func (e env) restart(t *testing.T, c *clock) env {
	t.Helper()
	if err := migrations.Run(context.Background(), e.db, e.roles); err != nil {
		t.Fatal(err)
	}
	return serve(t, e.db, e.roles, service.WithClock(c.now))
}

func step(amount int64, doses int32) *apiv1.ScheduleStep {
	return &apiv1.ScheduleStep{AmountMinor: amount, Doses: doses}
}

// titration is 250 for two doses, 500 for two, then 1000.
var titration = []*apiv1.ScheduleStep{step(250, 2), step(500, 2), step(1000, 0)}

func putReq(medID string, interval int32, anchor, at string, steps ...*apiv1.ScheduleStep) *apiv1.PutScheduleRequest {
	return &apiv1.PutScheduleRequest{MedicationId: medID, IntervalDays: interval, AnchorDate: anchor, ClockTime: at,
		Steps: steps, Remind: true}
}

func put(t *testing.T, e env, tk string, req *apiv1.PutScheduleRequest) *apiv1.Schedule {
	t.Helper()
	res, err := e.client.PutSchedule(context.Background(), as(tk, req))
	if err != nil {
		t.Fatalf("put schedule: %v", err)
	}
	return res.Msg.GetSchedule()
}

func getSchedule(t *testing.T, e env, tk, medID string) *apiv1.Schedule {
	t.Helper()
	res, err := e.client.GetSchedule(context.Background(), as(tk, &apiv1.GetScheduleRequest{MedicationId: medID}))
	if err != nil {
		t.Fatalf("get schedule: %v", err)
	}
	return res.Msg.GetSchedule()
}

func upcoming(t *testing.T, e env, tk, medID string) []*apiv1.Occurrence {
	t.Helper()
	res, err := e.client.ListUpcoming(context.Background(), as(tk, &apiv1.ListUpcomingRequest{MedicationId: medID, PageSize: 200}))
	if err != nil {
		t.Fatalf("list upcoming: %v", err)
	}
	return res.Msg.GetOccurrences()
}

func planned(occs []*apiv1.Occurrence, n int) []int64 {
	var out []int64
	for i := 0; i < n && i < len(occs); i++ {
		out = append(out, occs[i].GetPlannedAmountMinor())
	}
	return out
}

func equal(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func dueAt(o *apiv1.Occurrence) time.Time { return o.GetDueAt().AsTime() }

func home(t *testing.T, e env, tk string) *apiv1.GetHomeResponse {
	t.Helper()
	res, err := e.client.GetHome(context.Background(), as(tk, &apiv1.GetHomeRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	return res.Msg
}

func stateCount(t *testing.T, e env, state string) int {
	t.Helper()
	var n int
	if err := e.db.Reader().QueryRow(`SELECT count(*) FROM occurrences WHERE state = ?`, state).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestPutAndGetSchedule(t *testing.T) {
	e, _, tk := scheduleEnv(t, utc("2026-03-16 12:00"))
	ctx := context.Background()
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	_, err := e.client.GetSchedule(ctx, as(tk, &apiv1.GetScheduleRequest{MedicationId: med.GetId()}))
	wantCode(t, "a medication without a schedule", err, connect.CodeNotFound)
	req := putReq(med.GetId(), 7, "2026-03-16", "09:00", step(250, 4), step(500, 0))
	req.SecondReminderHours = 24
	got := put(t, e, tk, req)
	read := getSchedule(t, e, tk, med.GetId())
	for _, s := range []*apiv1.Schedule{got, read} {
		if s.GetIntervalDays() != 7 || s.GetAnchorDate() != "2026-03-16" || s.GetClockTime() != "09:00" || len(s.GetSteps()) != 2 ||
			s.GetSteps()[0].GetDoses() != 4 || s.GetSteps()[1].GetAmountMinor() != 500 || s.GetPosition().GetStep() != 1 ||
			s.GetPosition().GetTaken() != 0 || s.GetPaused() || !s.GetRemind() || s.GetSecondReminderHours() != 24 ||
			s.GetMedicationId() != med.GetId() || s.GetId() == "" {
			t.Fatalf("schedule %v, want what was put", s)
		}
	}
	occs := upcoming(t, e, tk, med.GetId())
	if len(occs) == 0 || !dueAt(occs[0]).Equal(utc("2026-03-16 09:00")) || occs[0].GetPlannedAmountMinor() != 250 ||
		occs[0].GetUnit() != "mg" || occs[0].GetState() != apiv1.OccurrenceState_OCCURRENCE_STATE_PENDING {
		t.Fatalf("upcoming %v, want today's 09:00 dose of 0.25 mg first", occs)
	}
	refused := map[string]*apiv1.PutScheduleRequest{
		"an interval of 0":               putReq(med.GetId(), 0, "2026-03-16", "09:00", step(250, 0)),
		"an interval of 61":              putReq(med.GetId(), 61, "2026-03-16", "09:00", step(250, 0)),
		"a last step with a dose count":  putReq(med.GetId(), 7, "2026-03-16", "09:00", step(250, 4)),
		"two open-ended steps":           putReq(med.GetId(), 7, "2026-03-16", "09:00", step(250, 0), step(500, 0)),
		"no step":                        putReq(med.GetId(), 7, "2026-03-16", "09:00"),
		"a date that does not exist":     putReq(med.GetId(), 7, "2026-02-30", "09:00", step(250, 0)),
		"a time that does not exist":     putReq(med.GetId(), 7, "2026-03-16", "24:00", step(250, 0)),
		"a zero amount":                  putReq(med.GetId(), 7, "2026-03-16", "09:00", step(0, 0)),
		"a second reminder at expiry":    {MedicationId: med.GetId(), IntervalDays: 1, AnchorDate: "2026-03-16", ClockTime: "09:00", Steps: []*apiv1.ScheduleStep{step(250, 0)}, SecondReminderHours: 24},
		"a second reminder of 49 hours":  {MedicationId: med.GetId(), IntervalDays: 7, AnchorDate: "2026-03-16", ClockTime: "09:00", Steps: []*apiv1.ScheduleStep{step(250, 0)}, SecondReminderHours: 49},
		"a position beyond twenty steps": {MedicationId: med.GetId(), IntervalDays: 7, AnchorDate: "2026-03-16", ClockTime: "09:00", Steps: []*apiv1.ScheduleStep{step(250, 0)}, Position: &apiv1.SchedulePosition{Step: 21}},
	}
	for name, r := range refused {
		_, err := e.client.PutSchedule(ctx, as(tk, r))
		wantCode(t, name, err, connect.CodeInvalidArgument)
	}
	daily := putReq(med.GetId(), 1, "2026-03-16", "09:00", step(250, 0))
	daily.SecondReminderHours = 23
	if s := put(t, e, tk, daily); s.GetIntervalDays() != 1 || s.GetSecondReminderHours() != 23 {
		t.Fatalf("replaced schedule %v, want daily with a second reminder after 23 hours", s)
	}
	if _, err := e.client.ArchiveMedication(ctx, as(tk, &apiv1.ArchiveMedicationRequest{Id: med.GetId()})); err != nil {
		t.Fatal(err)
	}
	_, err = e.client.PutSchedule(ctx, as(tk, daily))
	wantCode(t, "a schedule for an archived medication", err, connect.CodeFailedPrecondition)
}

func TestNoDuplicateOccurrenceAfterRestart(t *testing.T) {
	e, c, tk := scheduleEnv(t, utc("2026-03-16 12:00"))
	med := addMed(t, e, tk, catalogMed("semaglutide-oral", "Rybelsus"))
	put(t, e, tk, putReq(med.GetId(), 1, "2026-03-16", "08:00", step(3000, 0)))
	first := upcoming(t, e, tk, med.GetId())
	home(t, e, tk)
	home(t, e, tk)
	again := e.restart(t, c)
	home(t, again, tk)
	second := upcoming(t, again, tk, med.GetId())
	if len(first) != len(second) || len(first) < 60 {
		t.Fatalf("%d occurrences before the restart, %d after; want the same 60-day horizon", len(first), len(second))
	}
	for i := range first {
		if first[i].GetId() != second[i].GetId() {
			t.Fatalf("occurrence %d changed id across the restart", i)
		}
	}
	var rows, distinct int
	if err := e.db.Reader().QueryRow(`SELECT count(*), count(DISTINCT due_at) FROM occurrences`).Scan(&rows, &distinct); err != nil {
		t.Fatal(err)
	}
	if rows != distinct {
		t.Fatalf("%d occurrences over %d due times", rows, distinct)
	}
}

func TestTitrationCountsDosesTaken(t *testing.T) {
	e, _, tk := scheduleEnv(t, utc("2026-03-02 10:00"))
	ctx := context.Background()
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	put(t, e, tk, putReq(med.GetId(), 7, "2026-03-02", "09:00", titration...))
	if got := planned(upcoming(t, e, tk, med.GetId()), 6); !equal(got, []int64{250, 250, 500, 500, 1000, 1000}) {
		t.Fatalf("planned amounts %v, want the plan", got)
	}
	logDose(t, e, tk, doseAt(med.GetId(), utc("2026-03-02 09:00"), 250, 0))
	second := logDose(t, e, tk, doseAt(med.GetId(), utc("2026-03-09 09:30"), 250, 0))
	if second.GetSettles() == nil || !dueAt(second.GetSettles()).Equal(utc("2026-03-09 09:00")) {
		t.Fatalf("second dose settles %v, want the 9 March dose", second.GetSettles())
	}
	occs := upcoming(t, e, tk, med.GetId())
	if !dueAt(occs[0]).Equal(utc("2026-03-16 09:00")) || !equal(planned(occs, 3), []int64{500, 500, 1000}) {
		t.Fatalf("upcoming %v, want 16 March first and the second step", occs[:3])
	}
	if p := getSchedule(t, e, tk, med.GetId()).GetPosition(); p.GetStep() != 2 || p.GetTaken() != 0 {
		t.Fatalf("position %v, want step 2 with none taken", p)
	}
	if _, err := e.client.DeleteDose(ctx, as(tk, &apiv1.DeleteDoseRequest{Id: second.GetId()})); err != nil {
		t.Fatal(err)
	}
	occs = upcoming(t, e, tk, med.GetId())
	if !dueAt(occs[0]).Equal(utc("2026-03-09 09:00")) || !equal(planned(occs, 3), []int64{250, 500, 500}) {
		t.Fatalf("upcoming after the delete %v, want 9 March back at 0.25 mg", occs[:3])
	}
	if p := getSchedule(t, e, tk, med.GetId()).GetPosition(); p.GetStep() != 1 || p.GetTaken() != 1 {
		t.Fatalf("position %v, want step 1 with one taken", p)
	}
	// A saved position: step 2 with one of its doses taken, two taken since.
	req := putReq(med.GetId(), 7, "2026-03-02", "09:00", titration...)
	req.Position = &apiv1.SchedulePosition{Step: 2, Taken: 1}
	put(t, e, tk, req)
	if got := planned(upcoming(t, e, tk, med.GetId()), 3); !equal(got, []int64{500, 1000, 1000}) {
		t.Fatalf("planned from step 2, one taken: %v", got)
	}
}

func TestSkipDoesNotAdvance(t *testing.T) {
	e, _, tk := scheduleEnv(t, utc("2026-03-02 10:00"))
	ctx := context.Background()
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	put(t, e, tk, putReq(med.GetId(), 7, "2026-03-02", "09:00", titration...))
	occs := upcoming(t, e, tk, med.GetId())
	res, err := e.client.SkipOccurrence(ctx, as(tk, &apiv1.SkipOccurrenceRequest{Id: occs[0].GetId()}))
	if err != nil || res.Msg.GetOccurrence().GetState() != apiv1.OccurrenceState_OCCURRENCE_STATE_SKIPPED {
		t.Fatalf("skip: %v, %v", res, err)
	}
	after := upcoming(t, e, tk, med.GetId())
	if !dueAt(after[0]).Equal(utc("2026-03-09 09:00")) || !equal(planned(after, 3), []int64{250, 250, 500}) {
		t.Fatalf("upcoming after a skip %v, want the plan where it was", after[:3])
	}
	_, err = e.client.SkipOccurrence(ctx, as(tk, &apiv1.SkipOccurrenceRequest{Id: occs[0].GetId()}))
	wantCode(t, "skipping a skipped dose", err, connect.CodeFailedPrecondition)
	logDose(t, e, tk, doseAt(med.GetId(), utc("2026-03-09 09:00"), 250, 0))
	_, err = e.client.SkipOccurrence(ctx, as(tk, &apiv1.SkipOccurrenceRequest{Id: after[0].GetId()}))
	wantCode(t, "skipping a taken dose", err, connect.CodeFailedPrecondition)
	tl, err := e.client.GetTimeline(ctx, as(tk, &apiv1.GetTimelineRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	entries := tl.Msg.GetEntries()
	if len(entries) != 2 || entries[0].GetDose() == nil || entries[1].GetSkipped().GetId() != occs[0].GetId() ||
		entries[1].GetSkipped().GetPlannedAmountMinor() != 250 || entries[1].GetSkipped().GetMedicationId() != med.GetId() {
		t.Fatalf("timeline %v, want the dose then the skipped one", entries)
	}
	if got := home(t, e, tk).GetLatest(); len(got) != 2 || got[1].GetSkipped() == nil {
		t.Fatalf("latest entries %v, want the skipped dose among them", got)
	}
}

// lateSetup is a weekly Monday 09:00 schedule from 2 March, read on Thursday 5 March at noon.
func lateSetup(t *testing.T) (env, *clock, string, *apiv1.Medication) {
	e, c, tk := scheduleEnv(t, utc("2026-03-05 12:00"))
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	put(t, e, tk, putReq(med.GetId(), 7, "2026-03-02", "09:00", step(250, 0)))
	return e, c, tk, med
}

func answer(e env, tk, doseID string, a apiv1.LateState) (*apiv1.Dose, error) {
	res, err := e.client.AnswerLateDose(context.Background(), as(tk, &apiv1.AnswerLateDoseRequest{DoseId: doseID, Answer: a}))
	if err != nil {
		return nil, err
	}
	return res.Msg.GetDose(), nil
}

func TestLateDoseKeepUsualDay(t *testing.T) {
	e, _, tk, med := lateSetup(t)
	d := logDose(t, e, tk, doseAt(med.GetId(), utc("2026-03-05 10:00"), 250, 0))
	q := d.GetLateQuestion()
	if !dueAt(d.GetSettles()).Equal(utc("2026-03-02 09:00")) || q.GetState() != apiv1.LateState_LATE_STATE_PENDING ||
		!q.GetKeepNextAt().AsTime().Equal(utc("2026-03-09 09:00")) || !q.GetCountNextAt().AsTime().Equal(utc("2026-03-12 09:00")) {
		t.Fatalf("dose %v, want it to settle 2 March and ask, next 9 or 12 March", d)
	}
	if h := home(t, e, tk); len(h.GetLateQuestions()) != 1 || h.GetLateQuestions()[0].GetId() != d.GetId() {
		t.Fatalf("home questions %v, want the dose", h.GetLateQuestions())
	}
	got, err := answer(e, tk, d.GetId(), apiv1.LateState_LATE_STATE_KEEP)
	if err != nil || got.GetLateQuestion().GetState() != apiv1.LateState_LATE_STATE_KEEP {
		t.Fatalf("keep: %v, %v", got, err)
	}
	if occs := upcoming(t, e, tk, med.GetId()); !dueAt(occs[0]).Equal(utc("2026-03-09 09:00")) {
		t.Fatalf("next %v, want the usual Monday", dueAt(occs[0]))
	}
	if s := getSchedule(t, e, tk, med.GetId()); s.GetAnchorDate() != "2026-03-02" {
		t.Fatalf("anchor %s, want it unchanged", s.GetAnchorDate())
	}
	_, err = answer(e, tk, d.GetId(), apiv1.LateState_LATE_STATE_COUNT)
	wantCode(t, "answering twice", err, connect.CodeFailedPrecondition)
	if h := home(t, e, tk); len(h.GetLateQuestions()) != 0 {
		t.Fatalf("home questions %v, want none once answered", h.GetLateQuestions())
	}
	_, err = answer(e, tk, d.GetId(), apiv1.LateState_LATE_STATE_PENDING)
	wantCode(t, "pending is not an answer", err, connect.CodeInvalidArgument)
}

func TestLateDoseCountFromThisDose(t *testing.T) {
	e, c, tk, med := lateSetup(t)
	d := logDose(t, e, tk, doseAt(med.GetId(), utc("2026-03-05 10:00"), 250, 0))
	if _, err := answer(e, tk, d.GetId(), apiv1.LateState_LATE_STATE_COUNT); err != nil {
		t.Fatal(err)
	}
	occs := upcoming(t, e, tk, med.GetId())
	if !dueAt(occs[0]).Equal(utc("2026-03-12 09:00")) || !dueAt(occs[1]).Equal(utc("2026-03-19 09:00")) {
		t.Fatalf("next %v and %v, want Thursdays from 12 March", dueAt(occs[0]), dueAt(occs[1]))
	}
	if s := getSchedule(t, e, tk, med.GetId()); s.GetAnchorDate() != "2026-03-05" {
		t.Fatalf("anchor %s, want the dose's day", s.GetAnchorDate())
	}
	// Eleven hours late asks nothing.
	onTime := logDose(t, e, tk, doseAt(med.GetId(), utc("2026-03-12 20:00"), 250, 0))
	if onTime.GetSettles() == nil || onTime.GetLateQuestion() != nil {
		t.Fatalf("a dose 11 hours late: %v, want it settled with no question", onTime)
	}
	// A question nobody answers lapses, keeping the usual day, when the next dose comes due.
	late := logDose(t, e, tk, doseAt(med.GetId(), utc("2026-03-17 09:00"), 250, 0))
	if late.GetLateQuestion().GetState() != apiv1.LateState_LATE_STATE_PENDING {
		t.Fatalf("a dose 2 days early: %v, want the question", late)
	}
	c.set(utc("2026-03-26 09:01"))
	got, err := e.client.GetDose(context.Background(), as(tk, &apiv1.GetDoseRequest{Id: late.GetId()}))
	if err != nil || got.Msg.GetDose().GetLateQuestion().GetState() != apiv1.LateState_LATE_STATE_KEEP {
		t.Fatalf("a lapsed question %v, %v; want the usual day kept", got, err)
	}
	if h := home(t, e, tk); len(h.GetLateQuestions()) != 0 {
		t.Fatalf("home questions %v, want none once lapsed", h.GetLateQuestions())
	}
	_, err = answer(e, tk, late.GetId(), apiv1.LateState_LATE_STATE_COUNT)
	wantCode(t, "answering a lapsed question", err, connect.CodeFailedPrecondition)
}

func TestEarlyDoseSettlesTheNextOccurrence(t *testing.T) {
	e, _, tk := scheduleEnv(t, utc("2026-03-07 12:00"))
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	put(t, e, tk, putReq(med.GetId(), 7, "2026-03-09", "09:00", step(250, 0)))
	d := logDose(t, e, tk, doseAt(med.GetId(), utc("2026-03-07 10:00"), 250, 0))
	if !dueAt(d.GetSettles()).Equal(utc("2026-03-09 09:00")) || d.GetLateQuestion().GetState() != apiv1.LateState_LATE_STATE_PENDING ||
		!d.GetLateQuestion().GetKeepNextAt().AsTime().Equal(utc("2026-03-16 09:00")) ||
		!d.GetLateQuestion().GetCountNextAt().AsTime().Equal(utc("2026-03-14 09:00")) {
		t.Fatalf("an early dose %v, want it to settle 9 March and ask", d)
	}
	if _, err := answer(e, tk, d.GetId(), apiv1.LateState_LATE_STATE_COUNT); err != nil {
		t.Fatal(err)
	}
	if occs := upcoming(t, e, tk, med.GetId()); !dueAt(occs[0]).Equal(utc("2026-03-14 09:00")) {
		t.Fatalf("next %v, want Saturday 14 March and no dose today", dueAt(occs[0]))
	}
}

func TestDontLinkSettlesNothing(t *testing.T) {
	e, _, tk := scheduleEnv(t, utc("2026-03-02 10:00"))
	ctx := context.Background()
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	put(t, e, tk, putReq(med.GetId(), 7, "2026-03-02", "09:00", step(250, 0)))
	fields := doseAt(med.GetId(), utc("2026-03-02 09:00"), 250, 0)
	fields.Unlinked = true
	d := logDose(t, e, tk, fields)
	if d.GetSettles() != nil || !d.GetUnlinked() {
		t.Fatalf("an unlinked dose %v, want it to settle nothing", d)
	}
	match, err := e.client.MatchDose(ctx, as(tk, &apiv1.MatchDoseRequest{MedicationId: med.GetId(),
		TakenAt: timestamppb.New(utc("2026-03-02 09:00")), DoseId: d.GetId()}))
	if err != nil || !dueAt(match.Msg.GetOccurrence()).Equal(utc("2026-03-02 09:00")) {
		t.Fatalf("match %v, %v; want the 2 March dose it would settle", match, err)
	}
	if occs := upcoming(t, e, tk, med.GetId()); !dueAt(occs[0]).Equal(utc("2026-03-02 09:00")) {
		t.Fatalf("next %v, want 2 March still pending", dueAt(occs[0]))
	}
	fields.Unlinked = false
	res, err := e.client.UpdateDose(ctx, as(tk, &apiv1.UpdateDoseRequest{Id: d.GetId(), Dose: fields}))
	if err != nil || res.Msg.GetDose().GetSettles() == nil {
		t.Fatalf("linked again: %v, %v", res, err)
	}
	none, err := e.client.MatchDose(ctx, as(tk, &apiv1.MatchDoseRequest{MedicationId: med.GetId(),
		TakenAt: timestamppb.New(utc("2026-03-05 20:00"))}))
	if err != nil || none.Msg.GetOccurrence() != nil {
		t.Fatalf("a time outside every free window: %v, %v; want none", none, err)
	}
}

func TestPauseAndResume(t *testing.T) {
	e, c, tk := scheduleEnv(t, utc("2026-03-02 10:00"))
	ctx := context.Background()
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	put(t, e, tk, putReq(med.GetId(), 7, "2026-03-02", "09:00", step(250, 0)))
	logDose(t, e, tk, doseAt(med.GetId(), utc("2026-03-02 09:00"), 250, 0))
	pause := func() {
		t.Helper()
		if _, err := e.client.PauseSchedule(ctx, as(tk, &apiv1.PauseScheduleRequest{MedicationId: med.GetId()})); err != nil {
			t.Fatal(err)
		}
	}
	pause()
	if occs := upcoming(t, e, tk, med.GetId()); len(occs) != 0 {
		t.Fatalf("upcoming while paused %v, want none", occs)
	}
	if n := stateCount(t, e, "done"); n != 1 {
		t.Fatalf("%d done occurrences after the pause, want the history kept", n)
	}
	if nd := home(t, e, tk).GetNextDoses(); len(nd) != 1 || !nd[0].GetPaused() || nd[0].GetNext() != nil {
		t.Fatalf("next doses %v, want one paused", nd)
	}
	c.set(utc("2026-03-18 12:00"))
	if _, err := e.client.ResumeSchedule(ctx, as(tk, &apiv1.ResumeScheduleRequest{MedicationId: med.GetId()})); err != nil {
		t.Fatal(err)
	}
	if occs := upcoming(t, e, tk, med.GetId()); len(occs) == 0 || !dueAt(occs[0]).Equal(utc("2026-03-23 09:00")) {
		t.Fatalf("upcoming after resuming on 18 March %v, want 23 March first", occs)
	}
	if _, err := e.client.ArchiveMedication(ctx, as(tk, &apiv1.ArchiveMedicationRequest{Id: med.GetId()})); err != nil {
		t.Fatal(err)
	}
	if s := getSchedule(t, e, tk, med.GetId()); !s.GetPaused() {
		t.Fatal("archiving left the schedule running")
	}
	_, err := e.client.ResumeSchedule(ctx, as(tk, &apiv1.ResumeScheduleRequest{MedicationId: med.GetId()}))
	wantCode(t, "resuming an archived medication's schedule", err, connect.CodeFailedPrecondition)
	if _, err := e.client.RestoreMedication(ctx, as(tk, &apiv1.RestoreMedicationRequest{Id: med.GetId()})); err != nil {
		t.Fatal(err)
	}
	if s := getSchedule(t, e, tk, med.GetId()); !s.GetPaused() || len(upcoming(t, e, tk, med.GetId())) != 0 {
		t.Fatal("restoring resumed the schedule")
	}
}

func TestTimeZoneChangeKeepsClockTime(t *testing.T) {
	e, _, tk := scheduleEnv(t, utc("2026-03-16 14:00"))
	ctx := context.Background()
	if _, err := e.client.CreateProfile(ctx, as(tk, &apiv1.CreateProfileRequest{Settings: settings("Europe/Madrid")})); err != nil {
		t.Fatal(err)
	}
	med := addMed(t, e, tk, catalogMed("semaglutide-oral", "Rybelsus"))
	put(t, e, tk, putReq(med.GetId(), 1, "2026-03-10", "09:00", step(3000, 0)))
	taken := logDose(t, e, tk, doseAt(med.GetId(), utc("2026-03-16 08:00"), 3000, 0))
	if occs := upcoming(t, e, tk, med.GetId()); !dueAt(occs[0]).Equal(utc("2026-03-17 08:00")) {
		t.Fatalf("next %v, want 09:00 in Madrid", dueAt(occs[0]))
	}
	if _, err := e.client.UpdateProfile(ctx, as(tk, &apiv1.UpdateProfileRequest{Settings: settings("America/New_York")})); err != nil {
		t.Fatal(err)
	}
	ny, _ := time.LoadLocation("America/New_York")
	occs := upcoming(t, e, tk, med.GetId())
	if !dueAt(occs[0]).Equal(utc("2026-03-17 13:00")) {
		t.Fatalf("next %v, want 09:00 in New York", dueAt(occs[0]))
	}
	for _, o := range occs {
		if l := dueAt(o).In(ny); l.Hour() != 9 || l.Minute() != 0 {
			t.Fatalf("pending dose at %v, want 09:00 in New York", l)
		}
	}
	d, err := e.client.GetDose(ctx, as(tk, &apiv1.GetDoseRequest{Id: taken.GetId()}))
	if err != nil || !dueAt(d.Msg.GetDose().GetSettles()).Equal(utc("2026-03-16 08:00")) {
		t.Fatalf("the settled dose %v, %v; want its due time unchanged", d, err)
	}
}

func TestDaylightSavingKeepsClockTime(t *testing.T) {
	e, _, tk := scheduleEnv(t, utc("2026-03-26 12:00"))
	ctx := context.Background()
	if _, err := e.client.CreateProfile(ctx, as(tk, &apiv1.CreateProfileRequest{Settings: settings("Europe/Madrid")})); err != nil {
		t.Fatal(err)
	}
	med := addMed(t, e, tk, catalogMed("semaglutide-oral", "Rybelsus"))
	put(t, e, tk, putReq(med.GetId(), 1, "2026-03-26", "09:00", step(3000, 0)))
	madrid, _ := time.LoadLocation("Europe/Madrid")
	due := map[time.Time]bool{}
	for _, o := range upcoming(t, e, tk, med.GetId()) {
		due[dueAt(o)] = true
		if l := dueAt(o).In(madrid); l.Hour() != 9 || l.Minute() != 0 {
			t.Fatalf("pending dose at %v, want 09:00 in Madrid", l)
		}
	}
	if !due[utc("2026-03-28 08:00")] || !due[utc("2026-03-30 07:00")] {
		t.Fatal("want 08:00 UTC before the change and 07:00 UTC after it")
	}
}

func TestHomeNextDoses(t *testing.T) {
	e, _, tk := scheduleEnv(t, utc("2026-03-02 10:00"))
	ctx := context.Background()
	unscheduled := addMed(t, e, tk, catalogMed("semaglutide-oral", "Rybelsus"))
	paused := addMed(t, e, tk, catalogMed("tirzepatide-injection", "Mounjaro"))
	weekly := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	put(t, e, tk, putReq(paused.GetId(), 7, "2026-03-02", "09:00", step(2500, 0)))
	if _, err := e.client.PauseSchedule(ctx, as(tk, &apiv1.PauseScheduleRequest{MedicationId: paused.GetId()})); err != nil {
		t.Fatal(err)
	}
	put(t, e, tk, putReq(weekly.GetId(), 7, "2026-03-04", "20:00", titration...))
	nd := home(t, e, tk).GetNextDoses()
	if len(nd) != 3 {
		t.Fatalf("next doses %v, want three", nd)
	}
	w, p, u := nd[0], nd[1], nd[2]
	if w.GetMedicationId() != weekly.GetId() || !w.GetScheduled() || w.GetPaused() || w.GetIntervalDays() != 7 ||
		w.GetAmountMinor() != 250 || w.GetUnit() != "mg" || !dueAt(w.GetNext()).Equal(utc("2026-03-04 20:00")) ||
		w.GetNext().GetPlannedAmountMinor() != 250 {
		t.Fatalf("scheduled %v", w)
	}
	if p.GetMedicationId() != paused.GetId() || !p.GetPaused() || p.GetNext() != nil || p.GetAmountMinor() != 2500 {
		t.Fatalf("paused %v", p)
	}
	if u.GetMedicationId() != unscheduled.GetId() || u.GetScheduled() || u.GetNext() != nil {
		t.Fatalf("unscheduled %v", u)
	}
}

func TestScheduleStartingInThePast(t *testing.T) {
	e, _, tk := scheduleEnv(t, utc("2026-03-18 12:00"))
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	put(t, e, tk, putReq(med.GetId(), 7, "2026-01-05", "09:00", step(250, 0)))
	if occs := upcoming(t, e, tk, med.GetId()); !dueAt(occs[0]).Equal(utc("2026-03-16 09:00")) {
		t.Fatalf("first %v, want the current Monday", dueAt(occs[0]))
	}
	if n := stateCount(t, e, "expired"); n != 0 {
		t.Fatalf("%d expired occurrences, want no backlog", n)
	}
}

func TestEditDoesNotDuplicateATakenDay(t *testing.T) {
	e, _, tk := scheduleEnv(t, utc("2026-03-16 10:00"))
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	put(t, e, tk, putReq(med.GetId(), 7, "2026-03-16", "09:00", step(250, 0)))
	logDose(t, e, tk, doseAt(med.GetId(), utc("2026-03-16 09:05"), 250, 0))
	put(t, e, tk, putReq(med.GetId(), 7, "2026-03-16", "10:00", step(250, 0)))
	if occs := upcoming(t, e, tk, med.GetId()); !dueAt(occs[0]).Equal(utc("2026-03-23 10:00")) {
		t.Fatalf("first after moving the clock time %v, want next Monday, not today again", dueAt(occs[0]))
	}
}

func TestExpiredOccurrenceSettledLate(t *testing.T) {
	e, c, tk := scheduleEnv(t, utc("2026-03-02 10:00"))
	ctx := context.Background()
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	put(t, e, tk, putReq(med.GetId(), 7, "2026-03-02", "09:00", titration...))
	c.set(utc("2026-03-10 12:00"))
	home(t, e, tk)
	if n := stateCount(t, e, "expired"); n != 1 {
		t.Fatalf("%d expired, want 2 March expired", n)
	}
	d := logDose(t, e, tk, doseAt(med.GetId(), utc("2026-03-04 09:00"), 250, 0))
	if d.GetSettles() == nil || !dueAt(d.GetSettles()).Equal(utc("2026-03-02 09:00")) {
		t.Fatalf("a dose logged late settles %v, want the expired 2 March dose", d.GetSettles())
	}
	if p := getSchedule(t, e, tk, med.GetId()).GetPosition(); p.GetStep() != 1 || p.GetTaken() != 1 {
		t.Fatalf("position %v, want the late dose counted", p)
	}
	if _, err := e.client.DeleteDose(ctx, as(tk, &apiv1.DeleteDoseRequest{Id: d.GetId()})); err != nil {
		t.Fatal(err)
	}
	if n := stateCount(t, e, "expired"); n != 1 || stateCount(t, e, "done") != 0 {
		t.Fatal("deleting the dose did not return 2 March to expired")
	}
}

// Review findings P1 to P8 (the coordinator's fix pass).

func TestLateDoseMovedToAnUnscheduledMedicationAsksNothing(t *testing.T) {
	e, _, tk, med := lateSetup(t)
	ctx := context.Background()
	other := addMed(t, e, tk, catalogMed("tirzepatide-injection", "Mounjaro"))
	d := logDose(t, e, tk, doseAt(med.GetId(), utc("2026-03-05 10:00"), 250, 0))
	res, err := e.client.UpdateDose(ctx, as(tk, &apiv1.UpdateDoseRequest{Id: d.GetId(), Dose: doseAt(other.GetId(), utc("2026-03-05 10:00"), 2500, 0)}))
	if err != nil || res.Msg.GetDose().GetLateQuestion() != nil || res.Msg.GetDose().GetSettles() != nil {
		t.Fatalf("moved dose %v, %v; want it saved, settling nothing and asking nothing", res, err)
	}
	got, err := e.client.GetDose(ctx, as(tk, &apiv1.GetDoseRequest{Id: d.GetId()}))
	if err != nil || got.Msg.GetDose().GetLateQuestion() != nil {
		t.Fatalf("get dose %v, %v; want no question", got, err)
	}
	if h := home(t, e, tk); len(h.GetLateQuestions()) != 0 {
		t.Fatalf("home questions %v, want none", h.GetLateQuestions())
	}
	// A pending question on a paused schedule is no question either.
	late := logDose(t, e, tk, doseAt(med.GetId(), utc("2026-03-05 11:00"), 250, 0))
	if late.GetLateQuestion().GetState() != apiv1.LateState_LATE_STATE_PENDING {
		t.Fatalf("second late dose %v, want the question", late)
	}
	if _, err := e.client.PauseSchedule(ctx, as(tk, &apiv1.PauseScheduleRequest{MedicationId: med.GetId()})); err != nil {
		t.Fatal(err)
	}
	if got, err := e.client.GetDose(ctx, as(tk, &apiv1.GetDoseRequest{Id: late.GetId()})); err != nil || got.Msg.GetDose().GetLateQuestion() != nil {
		t.Fatalf("a late dose of a paused schedule %v, %v; want no question", got, err)
	}
	if h := home(t, e, tk); len(h.GetLateQuestions()) != 0 {
		t.Fatalf("home questions while paused %v, want none", h.GetLateQuestions())
	}
}

func TestOverdueDoseExpiresWhenALaterOneIsSettled(t *testing.T) {
	e, _, tk := scheduleEnv(t, utc("2026-03-06 12:00"))
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	put(t, e, tk, putReq(med.GetId(), 7, "2026-03-02", "09:00", step(250, 0)))
	d := logDose(t, e, tk, doseAt(med.GetId(), utc("2026-03-06 12:00"), 250, 0))
	if !dueAt(d.GetSettles()).Equal(utc("2026-03-09 09:00")) {
		t.Fatalf("settles %v, want 9 March", d.GetSettles())
	}
	var state string
	if err := e.db.Reader().QueryRow(`SELECT state FROM occurrences WHERE due_at = ?`, utc("2026-03-02 09:00").Unix()).Scan(&state); err != nil || state != "expired" {
		t.Fatalf("2 March after the dose: %q, %v; want it kept as expired", state, err)
	}
	if occs := upcoming(t, e, tk, med.GetId()); !dueAt(occs[0]).Equal(utc("2026-03-16 09:00")) {
		t.Fatalf("next %v, want 16 March", dueAt(occs[0]))
	}
}

func TestSkippingALaterDoseKeepsTheEarlierOnes(t *testing.T) {
	e, _, tk := scheduleEnv(t, utc("2026-03-02 10:00"))
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	put(t, e, tk, putReq(med.GetId(), 7, "2026-03-03", "09:00", step(250, 0)))
	occs := upcoming(t, e, tk, med.GetId())
	if _, err := e.client.SkipOccurrence(context.Background(), as(tk, &apiv1.SkipOccurrenceRequest{Id: occs[2].GetId()})); err != nil {
		t.Fatal(err)
	}
	after := upcoming(t, e, tk, med.GetId())
	if after[0].GetId() != occs[0].GetId() || after[1].GetId() != occs[1].GetId() || !dueAt(after[2]).Equal(utc("2026-03-24 09:00")) {
		t.Fatalf("upcoming after skipping 17 March %v, want 3 and 10 March kept, then 24 March", after[:3])
	}
}

func TestDeletingADoseFromBeforeTheSaveKeepsThePosition(t *testing.T) {
	e, _, tk := scheduleEnv(t, utc("2026-03-02 10:00"))
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	put(t, e, tk, putReq(med.GetId(), 7, "2026-03-02", "09:00", titration...))
	d := logDose(t, e, tk, doseAt(med.GetId(), utc("2026-03-02 09:00"), 250, 0))
	req := putReq(med.GetId(), 7, "2026-03-02", "09:00", titration...)
	req.Position = &apiv1.SchedulePosition{Step: 2, Taken: 1}
	put(t, e, tk, req)
	if _, err := e.client.DeleteDose(context.Background(), as(tk, &apiv1.DeleteDoseRequest{Id: d.GetId()})); err != nil {
		t.Fatal(err)
	}
	if p := getSchedule(t, e, tk, med.GetId()).GetPosition(); p.GetStep() != 2 || p.GetTaken() != 1 {
		t.Fatalf("position %v, want step 2 with one taken, as saved", p)
	}
}

func TestDosesLoggedBeforeTheScheduleDoNotMoveItsPosition(t *testing.T) {
	e, _, tk := scheduleEnv(t, utc("2026-03-02 10:00"))
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	before := logDose(t, e, tk, doseAt(med.GetId(), utc("2026-02-20 09:00"), 250, 0))
	near := logDose(t, e, tk, doseAt(med.GetId(), utc("2026-02-28 09:00"), 250, 0))
	req := putReq(med.GetId(), 7, "2026-03-02", "12:00", titration...)
	req.Position = &apiv1.SchedulePosition{Step: 1, Taken: 1}
	put(t, e, tk, req)
	if p := getSchedule(t, e, tk, med.GetId()).GetPosition(); p.GetStep() != 1 || p.GetTaken() != 1 {
		t.Fatalf("position %v, want step 1 with one taken, as saved", p)
	}
	got, err := e.client.GetDose(context.Background(), as(tk, &apiv1.GetDoseRequest{Id: before.GetId()}))
	if err != nil || got.Msg.GetDose().GetSettles() != nil || got.Msg.GetDose().GetLateQuestion() != nil {
		t.Fatalf("a dose before the schedule's start %v, %v; want it to settle nothing", got, err)
	}
	// Taken within half an interval of the first due time, it settles it, as any early dose does.
	got, err = e.client.GetDose(context.Background(), as(tk, &apiv1.GetDoseRequest{Id: near.GetId()}))
	if err != nil || !dueAt(got.Msg.GetDose().GetSettles()).Equal(utc("2026-03-02 12:00")) {
		t.Fatalf("a dose two days before the first due time %v, %v; want it to settle it", got, err)
	}
}

func TestIntervalEditKeepsHistory(t *testing.T) {
	e, c, tk := scheduleEnv(t, utc("2026-03-02 10:00"))
	ctx := context.Background()
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	put(t, e, tk, putReq(med.GetId(), 7, "2026-03-02", "09:00", titration...))
	d := logDose(t, e, tk, doseAt(med.GetId(), utc("2026-03-04 09:00"), 250, 0))
	if _, err := answer(e, tk, d.GetId(), apiv1.LateState_LATE_STATE_KEEP); err != nil {
		t.Fatal(err)
	}
	c.set(utc("2026-03-05 10:00"))
	put(t, e, tk, putReq(med.GetId(), 1, "2026-03-02", "09:00", titration...))
	got, err := e.client.GetDose(ctx, as(tk, &apiv1.GetDoseRequest{Id: d.GetId()}))
	if err != nil || !dueAt(got.Msg.GetDose().GetSettles()).Equal(utc("2026-03-02 09:00")) ||
		got.Msg.GetDose().GetLateQuestion().GetState() != apiv1.LateState_LATE_STATE_KEEP {
		t.Fatalf("the settled dose after a daily interval %v, %v; want 2 March settled and the answer kept", got, err)
	}
	if p := getSchedule(t, e, tk, med.GetId()).GetPosition(); p.GetStep() != 1 || p.GetTaken() != 1 {
		t.Fatalf("position %v, want step 1 with one taken", p)
	}
	if occs := upcoming(t, e, tk, med.GetId()); !dueAt(occs[0]).Equal(utc("2026-03-05 09:00")) {
		t.Fatalf("next %v, want today", dueAt(occs[0]))
	}
}

func TestDaylightSavingKeepsTheShortDaysDose(t *testing.T) {
	e, c, tk := scheduleEnv(t, utc("2026-03-28 19:20"))
	ctx := context.Background()
	if _, err := e.client.CreateProfile(ctx, as(tk, &apiv1.CreateProfileRequest{Settings: settings("Europe/Madrid")})); err != nil {
		t.Fatal(err)
	}
	med := addMed(t, e, tk, catalogMed("semaglutide-oral", "Rybelsus"))
	put(t, e, tk, putReq(med.GetId(), 1, "2026-03-26", "09:00", step(3000, 0)))
	d := logDose(t, e, tk, doseAt(med.GetId(), utc("2026-03-28 19:15"), 3000, 0))
	if !dueAt(d.GetSettles()).Equal(utc("2026-03-28 08:00")) {
		t.Fatalf("settles %v, want Saturday's dose", d.GetSettles())
	}
	c.set(utc("2026-03-28 19:30"))
	if next := home(t, e, tk).GetNextDoses()[0].GetNext(); !dueAt(next).Equal(utc("2026-03-29 07:00")) {
		t.Fatalf("next %v, want Sunday 09:00 in Madrid", dueAt(next))
	}
}

func TestResumingARunningScheduleChangesNothing(t *testing.T) {
	e, _, tk := scheduleEnv(t, utc("2026-03-04 12:00"))
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	put(t, e, tk, putReq(med.GetId(), 7, "2026-03-02", "09:00", step(250, 0)))
	before := upcoming(t, e, tk, med.GetId())
	if _, err := e.client.ResumeSchedule(context.Background(), as(tk, &apiv1.ResumeScheduleRequest{MedicationId: med.GetId()})); err != nil {
		t.Fatal(err)
	}
	if after := upcoming(t, e, tk, med.GetId()); after[0].GetId() != before[0].GetId() || !dueAt(after[0]).Equal(utc("2026-03-02 09:00")) {
		t.Fatalf("upcoming after resuming a running schedule %v, want the overdue 2 March kept", after[0])
	}
}
