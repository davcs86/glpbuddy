package store

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	kitstore "github.com/davcs86/homelab-tenant-kit/go/store"

	"github.com/davcs86/glpbuddy/api/internal/constants"
	"github.com/davcs86/glpbuddy/api/internal/schedule"
)

var (
	// ErrArchived refuses a schedule change on an archived medication.
	ErrArchived = errors.New("store: the medication is archived")
	// ErrNotPending refuses skipping an occurrence that is not pending.
	ErrNotPending = errors.New("store: the occurrence is not pending")
	// ErrNoQuestion refuses answering a dose whose late-dose question is not pending.
	ErrNoQuestion = errors.New("store: no pending question")
)

// Schedule is a row of schedules with its steps, its medication's unit and state, and its done occurrences.
type Schedule struct {
	ID                  string
	MedicationID        string
	IntervalDays        int
	Anchor              string
	ClockMinutes        int
	From                string
	Paused              bool
	Remind              bool
	SecondReminderHours int
	Steps               []schedule.Step
	// Position is the one saved; PositionFrom is an id made at that save. Done counts the occurrences settled
	// since by doses logged after it (a dose id is a UUIDv7, ordered by when it was logged).
	Position     schedule.Position
	PositionFrom string
	Done         int
	Unit         string
	Archived     bool
}

// Current is where the plan stands now: the saved position moved on by each occurrence done since.
func (s Schedule) Current() schedule.Position {
	return schedule.Advance(s.Steps, s.Position, s.Done)
}

// Occurrence is a row of occurrences with its medication. DoseID is the dose that settles it, when done.
type Occurrence struct {
	ID                 string
	MedicationID       string
	DueAt              int64
	PlannedAmountMinor int64
	Unit               string
	State              string
	DoseID             string
}

type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// zoneOf is userID's time zone, UTC while they have no profile.
func zoneOf(ctx context.Context, q querier, userID string) (*time.Location, error) {
	var name string
	err := q.QueryRowContext(ctx, `SELECT time_zone FROM profiles WHERE user_id = ?`, userID).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return time.UTC, nil
	}
	if err != nil {
		return nil, err
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return time.UTC, nil
	}
	return loc, nil
}

// loadSchedule reads userID's schedule whose column by (id or medication_id) is value, or sql.ErrNoRows.
func loadSchedule(ctx context.Context, q querier, userID, by, value string) (Schedule, error) {
	var s Schedule
	err := q.QueryRowContext(ctx, `SELECT s.id, s.medication_id, s.interval_days, s.anchor_on, s.clock_minutes,
		coalesce(s.from_on, ''), s.paused, s.remind, coalesce(s.second_reminder_hours, 0), s.position_step,
		s.position_taken, s.position_from, m.unit, m.archived_at IS NOT NULL,
		(SELECT count(*) FROM occurrences o WHERE o.schedule_id = s.id AND o.user_id = s.user_id AND o.state = 'done'
			AND o.dose_id > s.position_from)
		FROM schedules s JOIN medications m ON m.id = s.medication_id AND m.user_id = s.user_id
		WHERE s.user_id = ? AND s.`+by+` = ?`, userID, value).Scan(&s.ID, &s.MedicationID, &s.IntervalDays,
		&s.Anchor, &s.ClockMinutes, &s.From, &s.Paused, &s.Remind, &s.SecondReminderHours, &s.Position.Step,
		&s.Position.Taken, &s.PositionFrom, &s.Unit, &s.Archived, &s.Done)
	if err != nil {
		return Schedule{}, err
	}
	rows, err := q.QueryContext(ctx, `SELECT amount_minor, coalesce(doses, 0) FROM schedule_steps
		WHERE user_id = ? AND schedule_id = ? ORDER BY seq`, userID, s.ID)
	if err != nil {
		return Schedule{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var st schedule.Step
		if err := rows.Scan(&st.AmountMinor, &st.Doses); err != nil {
			return Schedule{}, err
		}
		s.Steps = append(s.Steps, st)
	}
	return s, rows.Err()
}

func seriesOf(s Schedule, loc *time.Location) schedule.Series {
	anchor, _ := schedule.ParseDate(s.Anchor)
	ser := schedule.Series{IntervalDays: s.IntervalDays, Anchor: anchor, ClockMinutes: s.ClockMinutes, Zone: loc}
	if from, ok := schedule.ParseDate(s.From); ok {
		ser.From = &from
	}
	return ser
}

// GetSchedule returns userID's schedule of medicationID, or sql.ErrNoRows.
func GetSchedule(ctx context.Context, db *kitstore.DB, userID, medicationID string) (Schedule, error) {
	s, err := loadSchedule(ctx, db.Reader(), userID, "medication_id", medicationID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Schedule{}, fmt.Errorf("store: get schedule: %w", err)
	}
	return s, err
}

// PutSchedule creates or replaces userID's schedule of in.MedicationID with in's interval, anchor, clock time,
// reminders and steps. The position is pos, else where the plan stands now (the start for a new schedule), clamped
// to the new steps; from this save on it moves with doses logged after it. sql.ErrNoRows when the medication is not userID's, ErrArchived when it is archived.
func PutSchedule(ctx context.Context, db *kitstore.DB, userID string, in Schedule, pos *schedule.Position, now time.Time) error {
	return inTx(ctx, db, "put schedule", func(tx *sql.Tx) error {
		var archived bool
		if err := tx.QueryRowContext(ctx, `SELECT archived_at IS NOT NULL FROM medications WHERE user_id = ? AND id = ?`,
			userID, in.MedicationID).Scan(&archived); err != nil {
			return err
		}
		if archived {
			return ErrArchived
		}
		old, err := loadSchedule(ctx, tx, userID, "medication_id", in.MedicationID)
		exists := err == nil
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		p := schedule.Position{Step: 1}
		if pos != nil {
			p = *pos
		} else if exists {
			p = old.Current()
		}
		p = schedule.Advance(in.Steps, p, 0)
		ts := now.Unix()
		id := old.ID
		if exists {
			_, err = tx.ExecContext(ctx, `UPDATE schedules SET interval_days = ?, anchor_on = ?, clock_minutes = ?, remind = ?,
				second_reminder_hours = ?, position_step = ?, position_taken = ?, position_from = ?, updated_at = ?
				WHERE user_id = ? AND id = ?`, in.IntervalDays, in.Anchor, in.ClockMinutes, in.Remind,
				positive(int64(in.SecondReminderHours)), p.Step, p.Taken, newID(), ts, userID, id)
			if err == nil {
				_, err = tx.ExecContext(ctx, `DELETE FROM schedule_steps WHERE user_id = ? AND schedule_id = ?`, userID, id)
			}
		} else {
			id = newID()
			_, err = tx.ExecContext(ctx, `INSERT INTO schedules (id, user_id, medication_id, interval_days, anchor_on,
				clock_minutes, paused, remind, second_reminder_hours, position_step, position_taken, position_from,
				created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, 0, ?, ?, ?, ?, ?, ?, ?)`, id, userID, in.MedicationID,
				in.IntervalDays, in.Anchor, in.ClockMinutes, in.Remind, positive(int64(in.SecondReminderHours)), p.Step,
				p.Taken, newID(), ts, ts)
		}
		if err != nil {
			return err
		}
		for i, st := range in.Steps {
			if _, err := tx.ExecContext(ctx, `INSERT INTO schedule_steps (user_id, schedule_id, seq, amount_minor, doses,
				created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`, userID, id, i+1, st.AmountMinor,
				positive(int64(st.Doses)), ts, ts); err != nil {
				return err
			}
		}
		return syncSchedule(ctx, tx, userID, id, now)
	})
}

// PauseSchedule pauses userID's schedule of medicationID, or returns sql.ErrNoRows.
func PauseSchedule(ctx context.Context, db *kitstore.DB, userID, medicationID string, now time.Time) error {
	return inTx(ctx, db, "pause schedule", func(tx *sql.Tx) error {
		return pause(ctx, tx, userID, medicationID, now, true)
	})
}

func pause(ctx context.Context, tx *sql.Tx, userID, medicationID string, now time.Time, must bool) error {
	var id string
	err := tx.QueryRowContext(ctx, `UPDATE schedules SET paused = 1, updated_at = ? WHERE user_id = ? AND medication_id = ?
		RETURNING id`, now.Unix(), userID, medicationID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) && !must {
		return nil
	}
	if err != nil {
		return err
	}
	return syncSchedule(ctx, tx, userID, id, now)
}

// ResumeSchedule resumes userID's paused schedule of medicationID from today in their zone; a running one is left as
// it is. sql.ErrNoRows, or ErrArchived.
func ResumeSchedule(ctx context.Context, db *kitstore.DB, userID, medicationID string, now time.Time) error {
	return inTx(ctx, db, "resume schedule", func(tx *sql.Tx) error {
		s, err := loadSchedule(ctx, tx, userID, "medication_id", medicationID)
		if err != nil {
			return err
		}
		if s.Archived {
			return ErrArchived
		}
		if !s.Paused {
			return nil
		}
		loc, err := zoneOf(ctx, tx, userID)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE schedules SET paused = 0, from_on = ?, updated_at = ? WHERE user_id = ? AND id = ?`,
			schedule.DateOf(now, loc).String(), now.Unix(), userID, s.ID); err != nil {
			return err
		}
		return syncSchedule(ctx, tx, userID, s.ID, now)
	})
}

const occurrenceSelect = `SELECT o.id, s.medication_id, o.due_at, o.planned_amount_minor, m.unit, o.state,
	coalesce(o.dose_id, '') FROM occurrences o
	JOIN schedules s ON s.id = o.schedule_id AND s.user_id = o.user_id
	JOIN medications m ON m.id = s.medication_id AND m.user_id = s.user_id`

func scanOccurrences(rows *sql.Rows, err error) ([]Occurrence, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Occurrence
	for rows.Next() {
		var o Occurrence
		if err := rows.Scan(&o.ID, &o.MedicationID, &o.DueAt, &o.PlannedAmountMinor, &o.Unit, &o.State, &o.DoseID); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func getOccurrence(ctx context.Context, q querier, userID, id string) (Occurrence, error) {
	var o Occurrence
	err := q.QueryRowContext(ctx, occurrenceSelect+` WHERE o.user_id = ? AND o.id = ?`, userID, id).Scan(&o.ID,
		&o.MedicationID, &o.DueAt, &o.PlannedAmountMinor, &o.Unit, &o.State, &o.DoseID)
	return o, err
}

// SkipOccurrence marks userID's pending occurrence id skipped and returns it; sql.ErrNoRows, or ErrNotPending.
func SkipOccurrence(ctx context.Context, db *kitstore.DB, userID, id string, now time.Time) (Occurrence, error) {
	var o Occurrence
	err := inTx(ctx, db, "skip occurrence", func(tx *sql.Tx) error {
		var scheduleID, state string
		if err := tx.QueryRowContext(ctx, `SELECT schedule_id, state FROM occurrences WHERE user_id = ? AND id = ?`,
			userID, id).Scan(&scheduleID, &state); err != nil {
			return err
		}
		if state != "pending" {
			return ErrNotPending
		}
		if _, err := tx.ExecContext(ctx, `UPDATE occurrences SET state = 'skipped', updated_at = ? WHERE user_id = ? AND id = ?`,
			now.Unix(), userID, id); err != nil {
			return err
		}
		if err := syncSchedule(ctx, tx, userID, scheduleID, now); err != nil {
			return err
		}
		var err error
		o, err = getOccurrence(ctx, tx, userID, id)
		return err
	})
	return o, err
}

// SyncAll brings every schedule of userID's up to now (spec 6.5); the reminder worker calls it every tick, and reads
// that show occurrences call it first.
func SyncAll(ctx context.Context, db *kitstore.DB, userID string, now time.Time) error {
	return inTx(ctx, db, "sync schedules", func(tx *sql.Tx) error { return syncAll(ctx, tx, userID, now) })
}

func syncAll(ctx context.Context, tx *sql.Tx, userID string, now time.Time) error {
	rows, err := tx.QueryContext(ctx, `SELECT id FROM schedules WHERE user_id = ? ORDER BY id`, userID)
	if err != nil {
		return err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, id := range ids {
		if err := syncSchedule(ctx, tx, userID, id, now); err != nil {
			return err
		}
	}
	return nil
}

// syncMedication brings medicationID's schedule up to now, judging again the links of the doses changed; a
// medication without one has nothing to do.
func syncMedication(ctx context.Context, tx *sql.Tx, userID, medicationID string, now time.Time, changed ...string) error {
	var id string
	err := tx.QueryRowContext(ctx, `SELECT id FROM schedules WHERE user_id = ? AND medication_id = ?`, userID,
		medicationID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return syncSchedule(ctx, tx, userID, id, now, changed...)
}

// ListUpcoming returns up to limit of userID's pending occurrences in r, soonest first (ties by id), of
// medicationID's schedule only when it is not empty.
func ListUpcoming(ctx context.Context, db *kitstore.DB, userID, medicationID string, r Range, limit int) ([]Occurrence, error) {
	q := occurrenceSelect + ` WHERE o.user_id = ? AND o.state = 'pending'`
	args := []any{userID}
	if medicationID != "" {
		q += ` AND s.medication_id = ?`
		args = append(args, medicationID)
	}
	q, args = ranged(q, args, r, "o.due_at", "o.id", ">")
	q += ` ORDER BY o.due_at, o.id LIMIT ?`
	out, err := scanOccurrences(db.Reader().QueryContext(ctx, q, append(args, limit)...))
	if err != nil {
		return nil, fmt.Errorf("store: list upcoming: %w", err)
	}
	return out, nil
}

// ListSkipped returns up to limit of userID's skipped occurrences in r, newest first (ties by id, descending).
func ListSkipped(ctx context.Context, db *kitstore.DB, userID string, r Range, limit int) ([]Occurrence, error) {
	q, args := ranged(occurrenceSelect+` WHERE o.user_id = ? AND o.state = 'skipped'`, []any{userID}, r, "o.due_at",
		"o.id", "<")
	q += ` ORDER BY o.due_at DESC, o.id DESC LIMIT ?`
	out, err := scanOccurrences(db.Reader().QueryContext(ctx, q, append(args, limit)...))
	if err != nil {
		return nil, fmt.Errorf("store: list skipped: %w", err)
	}
	return out, nil
}

// ranged adds r's bounds on the at column, and its cursor going in direction ("<" newest first, ">" soonest first).
func ranged(q string, args []any, r Range, at, id, direction string) (string, []any) {
	if r.From != nil {
		q += ` AND ` + at + ` >= ?`
		args = append(args, *r.From)
	}
	if r.To != nil {
		q += ` AND ` + at + ` < ?`
		args = append(args, *r.To)
	}
	if r.After != nil {
		q += ` AND (` + at + ` ` + direction + ` ? OR (` + at + ` = ? AND ` + id + ` ` + direction + ` ?))`
		args = append(args, r.After.TakenAt, r.After.TakenAt, r.After.ID)
	}
	return q, args
}

// MatchDose returns the occurrence a dose of medicationID taken at takenAt would settle: the nearest pending or
// expired one within half an interval that no dose but doseID settles; nil when none.
func MatchDose(ctx context.Context, db *kitstore.DB, userID, medicationID string, takenAt int64, doseID string) (*Occurrence, error) {
	s, err := loadSchedule(ctx, db.Reader(), userID, "medication_id", medicationID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store: match dose: %w", err)
	}
	occs, err := scanOccurrences(db.Reader().QueryContext(ctx, occurrenceSelect+` WHERE o.user_id = ? AND o.schedule_id = ?
		AND (o.state IN ('pending', 'expired') OR (o.state = 'done' AND o.dose_id = ?)) ORDER BY o.due_at`,
		userID, s.ID, doseID))
	if err != nil {
		return nil, fmt.Errorf("store: match dose: %w", err)
	}
	loc, err := zoneOf(ctx, db.Reader(), userID)
	if err != nil {
		return nil, fmt.Errorf("store: match dose: %w", err)
	}
	ser := seriesOf(s, loc)
	if takenAt < startOf(ser) {
		return nil, nil
	}
	dues := make([]time.Time, len(occs))
	for i, o := range occs {
		dues[i] = time.Unix(o.DueAt, 0)
	}
	i := schedule.Nearest(dues, time.Unix(takenAt, 0), ser.Half())
	if i < 0 {
		return nil, nil
	}
	return &occs[i], nil
}

// AnswerLateDose records answer ("keep" or "count") to userID's dose doseID's pending question; "count" moves its
// schedule's anchor to the dose's day. sql.ErrNoRows, or ErrNoQuestion when none is pending at now.
func AnswerLateDose(ctx context.Context, db *kitstore.DB, userID, doseID, answer string, now time.Time) error {
	return inTx(ctx, db, "answer late dose", func(tx *sql.Tx) error {
		var question, medicationID string
		var until, takenAt int64
		if err := tx.QueryRowContext(ctx, `SELECT coalesce(late_question, ''), coalesce(late_until, 0), taken_at,
			medication_id FROM doses WHERE user_id = ? AND id = ?`, userID, doseID).Scan(&question, &until, &takenAt,
			&medicationID); err != nil {
			return err
		}
		if question != "pending" || until <= now.Unix() {
			return ErrNoQuestion
		}
		if _, err := tx.ExecContext(ctx, `UPDATE doses SET late_question = ?, updated_at = ? WHERE user_id = ? AND id = ?`,
			answer, now.Unix(), userID, doseID); err != nil {
			return err
		}
		if answer == "count" {
			loc, err := zoneOf(ctx, tx, userID)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `UPDATE schedules SET anchor_on = ?, updated_at = ? WHERE user_id = ?
				AND medication_id = ?`, schedule.DateOf(time.Unix(takenAt, 0), loc).String(), now.Unix(), userID,
				medicationID); err != nil {
				return err
			}
		}
		return syncMedication(ctx, tx, userID, medicationID, now)
	})
}

// LateNext is, for a dose of medicationID taken at takenAt, the next dose if the usual day is kept and if counted
// from this dose; ok is false when the medication has no running schedule, which leaves no question to ask.
func LateNext(ctx context.Context, db *kitstore.DB, userID, medicationID string, takenAt int64, now time.Time) (keep, count time.Time, ok bool, err error) {
	q := db.Reader()
	s, err := loadSchedule(ctx, q, userID, "medication_id", medicationID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && s.Paused) {
		return keep, count, false, nil
	}
	if err != nil {
		return keep, count, false, fmt.Errorf("store: late next: %w", err)
	}
	loc, err := zoneOf(ctx, q, userID)
	if err != nil {
		return keep, count, false, fmt.Errorf("store: late next: %w", err)
	}
	near, err := nearOf(ctx, q, userID, s.ID)
	if err != nil {
		return keep, count, false, fmt.Errorf("store: late next: %w", err)
	}
	ser := seriesOf(s, loc)
	at := time.Unix(takenAt, 0)
	keep, _ = schedule.FirstAfter(ser, at, now, near)
	ser.Anchor = schedule.DateOf(at, loc)
	count, _ = schedule.FirstAfter(ser, at, now, near)
	return keep, count, true, nil
}

// startOf is the earliest instant a dose may settle one of the series' occurrences: half an interval before its
// anchor's due time (decided under the owner's delegation 2026-12-16).
func startOf(ser schedule.Series) int64 { return ser.Due(0).Add(-ser.Half()).Unix() }

// nearOf is what no pending due time may come soon after: the times of doses settling the schedule's occurrences,
// and the due times of its skipped and expired ones.
func nearOf(ctx context.Context, q querier, userID, scheduleID string) ([]time.Time, error) {
	rows, err := q.QueryContext(ctx, `SELECT coalesce(d.taken_at, o.due_at) FROM occurrences o
		LEFT JOIN doses d ON d.id = o.dose_id AND d.user_id = o.user_id
		WHERE o.user_id = ? AND o.schedule_id = ? AND o.state <> 'pending'`, userID, scheduleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []time.Time
	for rows.Next() {
		var at int64
		if err := rows.Scan(&at); err != nil {
			return nil, err
		}
		out = append(out, time.Unix(at, 0))
	}
	return out, rows.Err()
}

type occRow struct {
	id      string
	due     int64
	planned int64
	state   string
	doseID  string
	changed bool
	moved   bool
	isNew   bool
	deleted bool
}

type doseRow struct {
	id       string
	taken    int64
	unlinked bool
	late     string
	until    int64
	to       *occRow
	// fresh: it settles its occurrence since this sync, or stopped settling one; recheck: it was written now.
	fresh, recheck bool
}

func abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}

// snapshot is the rows' derived state, to tell when a sync pass changed nothing.
func snapshot(occs []*occRow) string {
	var b strings.Builder
	for _, o := range occs {
		fmt.Fprintf(&b, "%s %d %s %s %t;", o.id, o.due, o.state, o.doseID, o.deleted)
	}
	return b.String()
}

// syncSchedule re-derives a schedule's occurrences at now, in tx (design spec 6.5 and 7.3). Only the links of the
// doses written now (changed) are judged again; done, skipped and expired rows are history and stay. Then, until a
// pass changes nothing: pending rows past expiry expire, pending rows become the due times the schedule wants (a
// row whose time moved is moved; one no longer wanted expires once due, else goes), and free doses settle their
// nearest free occurrence. Last, each settling dose's late question and the pending rows' planned amounts.
func syncSchedule(ctx context.Context, tx *sql.Tx, userID, scheduleID string, now time.Time, changed ...string) error {
	s, err := loadSchedule(ctx, tx, userID, "id", scheduleID)
	if err != nil {
		return err
	}
	loc, err := zoneOf(ctx, tx, userID)
	if err != nil {
		return err
	}
	ser := seriesOf(s, loc)
	half := int64(ser.Half() / time.Second)
	occs, err := loadOccRows(ctx, tx, userID, scheduleID)
	if err != nil {
		return err
	}
	doses, err := loadDoseRows(ctx, tx, userID, s.MedicationID)
	if err != nil {
		return err
	}
	byID := map[string]*doseRow{}
	for _, d := range doses {
		byID[d.id] = d
	}
	for _, id := range changed {
		if d, ok := byID[id]; ok {
			d.recheck = true
		}
	}
	for _, o := range occs {
		if o.doseID == "" {
			continue
		}
		d, ok := byID[o.doseID]
		if ok && (!d.recheck || (!d.unlinked && abs(d.taken-o.due) <= half)) {
			d.to = o
			continue
		}
		if ok {
			d.fresh = true
		}
		o.doseID, o.state, o.changed = "", "pending", true
	}
	for range 8 {
		before := snapshot(occs)
		for _, o := range occs {
			if !o.deleted && o.state == "pending" && !ser.Expiry(time.Unix(o.due, 0)).After(now) {
				o.state, o.changed = "expired", true
			}
		}
		occs = derive(s, ser, occs, byID, now)
		settle(ser, occs, doses)
		if snapshot(occs) == before {
			break
		}
	}
	threshold := int64(constants.LateDoseThreshold / time.Second)
	var doseUpdates []*doseRow
	for _, d := range doses {
		late, until := d.late, d.until
		switch {
		case d.to == nil:
			late, until = "", 0
		case !d.fresh && !d.recheck:
		case abs(d.taken-d.to.due) <= threshold:
			late, until = "", 0
		case d.fresh || d.late == "":
			late, until = "pending", ser.Next(time.Unix(d.to.due, 0)).Unix()
		}
		if late != d.late || until != d.until {
			d.late, d.until = late, until
			doseUpdates = append(doseUpdates, d)
		}
	}
	// Planned amounts: each pending row's step, counting the doses logged since the position was saved.
	done := 0
	for _, o := range occs {
		if !o.deleted && o.state == "done" && o.doseID > s.PositionFrom {
			done++
		}
	}
	j := 0
	for _, o := range occs {
		if o.deleted || o.state != "pending" {
			continue
		}
		p := schedule.Advance(s.Steps, s.Position, done+j)
		if amount := s.Steps[p.Step-1].AmountMinor; amount != o.planned {
			o.planned, o.changed = amount, true
		}
		j++
	}
	// A new row settled at once holds the amount of the step its dose was taken at.
	for _, o := range occs {
		if o.planned == 0 {
			o.planned = s.Steps[schedule.Advance(s.Steps, s.Position, done-1).Step-1].AmountMinor
		}
	}
	return writeSync(ctx, tx, userID, scheduleID, occs, doseUpdates, now)
}

// derive makes the pending rows the due times the schedule wants at now; a paused schedule wants none.
func derive(s Schedule, ser schedule.Series, occs []*occRow, byID map[string]*doseRow, now time.Time) []*occRow {
	var near []time.Time
	at := map[int64]*occRow{}
	for _, o := range occs {
		if o.deleted {
			continue
		}
		at[o.due] = o
		switch o.state {
		case "done":
			near = append(near, time.Unix(byID[o.doseID].taken, 0))
		case "skipped", "expired":
			near = append(near, time.Unix(o.due, 0))
		}
	}
	want := map[int64]bool{}
	var missing []int64
	if !s.Paused {
		for _, d := range schedule.Desired(ser, now, constants.OccurrenceHorizon, near) {
			want[d.Unix()] = true
			if at[d.Unix()] == nil {
				missing = append(missing, d.Unix())
			}
		}
	}
	var unwanted []*occRow
	for _, o := range occs {
		if !o.deleted && o.state == "pending" && !want[o.due] {
			unwanted = append(unwanted, o)
		}
	}
	half := int64(ser.Half() / time.Second)
	for _, d := range missing {
		// A pending row whose due time moved (a new clock time or time zone) is the same dose, re-derived.
		best := -1
		for i, o := range unwanted {
			if gap := abs(o.due - d); gap <= half && (best < 0 || gap < abs(unwanted[best].due-d)) {
				best = i
			}
		}
		if best >= 0 && !s.Paused {
			o := unwanted[best]
			o.due, o.changed, o.moved = d, true, true
			unwanted = append(unwanted[:best], unwanted[best+1:]...)
			continue
		}
		occs = append(occs, &occRow{id: newID(), due: d, state: "pending", isNew: true})
	}
	for _, o := range unwanted {
		switch {
		case s.Paused || o.due > now.Unix():
			o.deleted = true
		default:
			o.state, o.changed = "expired", true
		}
	}
	slices.SortFunc(occs, func(a, b *occRow) int { return cmp.Compare(a.due, b.due) })
	return occs
}

// settle links each free dose, oldest first, to the nearest free pending or expired row within half an interval;
// a dose from before the schedule's start settles nothing.
func settle(ser schedule.Series, occs []*occRow, doses []*doseRow) {
	var free []*doseRow
	start := startOf(ser)
	for _, d := range doses {
		if d.to == nil && !d.unlinked && d.taken >= start {
			free = append(free, d)
		}
	}
	slices.SortFunc(free, func(a, b *doseRow) int { return cmp.Compare(a.taken, b.taken) })
	for _, d := range free {
		var cands []*occRow
		var dues []time.Time
		for _, o := range occs {
			if !o.deleted && o.doseID == "" && (o.state == "pending" || o.state == "expired") {
				cands = append(cands, o)
				dues = append(dues, time.Unix(o.due, 0))
			}
		}
		if i := schedule.Nearest(dues, time.Unix(d.taken, 0), ser.Half()); i >= 0 {
			o := cands[i]
			o.doseID, o.state, o.changed = d.id, "done", true
			d.to, d.fresh = o, true
		}
	}
}

func writeSync(ctx context.Context, tx *sql.Tx, userID, scheduleID string, occs []*occRow, doses []*doseRow, now time.Time) error {
	ts := now.Unix()
	for _, o := range occs {
		if o.deleted && !o.isNew {
			if _, err := tx.ExecContext(ctx, `DELETE FROM occurrences WHERE user_id = ? AND id = ?`, userID, o.id); err != nil {
				return err
			}
		}
	}
	// A moved row passes through a due time no row holds, so moves never meet on (schedule, due at).
	for i, o := range occs {
		if o.moved && !o.isNew && !o.deleted {
			if _, err := tx.ExecContext(ctx, `UPDATE occurrences SET due_at = ? WHERE user_id = ? AND id = ?`, -1-i,
				userID, o.id); err != nil {
				return err
			}
		}
	}
	// A dose leaves one row before it settles another: the dose's link is unique.
	for _, linked := range []bool{false, true} {
		for _, o := range occs {
			if !o.changed || o.isNew || o.deleted || (o.doseID != "") != linked {
				continue
			}
			if _, err := tx.ExecContext(ctx, `UPDATE occurrences SET due_at = ?, state = ?, dose_id = ?,
				planned_amount_minor = ?, updated_at = ? WHERE user_id = ? AND id = ?`, o.due, o.state, nullable(o.doseID),
				o.planned, ts, userID, o.id); err != nil {
				return err
			}
		}
	}
	for _, o := range occs {
		if !o.isNew || o.deleted {
			continue
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO occurrences (id, user_id, schedule_id, due_at, planned_amount_minor,
			state, dose_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, o.id, userID, scheduleID, o.due,
			o.planned, o.state, nullable(o.doseID), ts, ts); err != nil {
			return err
		}
	}
	for _, d := range doses {
		if _, err := tx.ExecContext(ctx, `UPDATE doses SET late_question = ?, late_until = ? WHERE user_id = ? AND id = ?`,
			nullable(d.late), positive(d.until), userID, d.id); err != nil {
			return err
		}
	}
	return nil
}

func loadOccRows(ctx context.Context, tx *sql.Tx, userID, scheduleID string) ([]*occRow, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id, due_at, planned_amount_minor, state, coalesce(dose_id, '')
		FROM occurrences WHERE user_id = ? AND schedule_id = ? ORDER BY due_at`, userID, scheduleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*occRow
	for rows.Next() {
		o := &occRow{}
		if err := rows.Scan(&o.id, &o.due, &o.planned, &o.state, &o.doseID); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func loadDoseRows(ctx context.Context, tx *sql.Tx, userID, medicationID string) ([]*doseRow, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id, taken_at, unlinked, coalesce(late_question, ''), coalesce(late_until, 0)
		FROM doses WHERE user_id = ? AND medication_id = ?`, userID, medicationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*doseRow
	for rows.Next() {
		d := &doseRow{}
		if err := rows.Scan(&d.id, &d.taken, &d.unlinked, &d.late, &d.until); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}
