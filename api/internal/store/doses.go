package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	kitstore "github.com/davcs86/homelab-tenant-kit/go/store"
)

// Dose is a row of doses, with its medication's unit. Site is empty when none was given.
type Dose struct {
	ID           string
	MedicationID string
	TakenAt      int64
	AmountMinor  int64
	Unit         string
	Site         string
	Note         string
	// Unlinked is "Don't link": the dose settles no occurrence.
	Unlinked bool
	// LateQuestion is "", "pending", "keep" or "count"; LateUntil is when a pending one lapses.
	LateQuestion string
	LateUntil    int64
	// Settles is the occurrence the dose settles, or nil.
	Settles *Occurrence
	// Source is SourceApp or SourceMCP; written at insert only.
	Source string
}

// Where an entry was added.
const (
	SourceApp = "app"
	SourceMCP = "mcp"
)

// Cursor is the last row of a page, newest first: the next page starts after it.
type Cursor struct {
	TakenAt int64
	ID      string
}

// Range bounds a list: From inclusive, To exclusive, nil for no bound; After continues a page.
type Range struct {
	From, To *int64
	After    *Cursor
}

// LogDose adds d to userID's record and returns its id, settling an occurrence of its medication's schedule when
// one matches; sql.ErrNoRows when d.MedicationID is not userID's. A key already stored adds nothing: the id is of the
// dose stored with it, or ErrAlreadySaved when that has other values.
func LogDose(ctx context.Context, db *kitstore.DB, userID string, d Dose, key string, now time.Time) (string, error) {
	var id string
	err := inTx(ctx, db, "log dose", func(tx *sql.Tx) (err error) {
		if id, err = submitted(ctx, tx, "doses", userID, key, `medication_id = ? AND taken_at = ? AND amount_minor = ?
			AND site IS ? AND note IS ? AND unlinked = ?`, d.MedicationID, d.TakenAt, d.AmountMinor, nullable(d.Site),
			nullable(d.Note), d.Unlinked); err != nil || id != "" {
			return err
		}
		id = newID()
		res, err := tx.ExecContext(ctx, `INSERT INTO doses (id, user_id, medication_id, taken_at, amount_minor, site,
			note, unlinked, source, submission_key, created_at, updated_at)
			SELECT ?, ?, m.id, ?, ?, ?, ?, ?, ?, ?, ?, ? FROM medications m WHERE m.user_id = ? AND m.id = ?`,
			id, userID, d.TakenAt, d.AmountMinor, nullable(d.Site), nullable(d.Note), d.Unlinked, d.Source, nullable(key),
			now.Unix(), now.Unix(), userID, d.MedicationID)
		if err := affectedOne(res, err, "log dose"); err != nil {
			return err
		}
		return syncMedication(ctx, tx, userID, d.MedicationID, now)
	})
	return id, err
}

// UpdateDose replaces userID's dose d.ID with d and matches it again, under its old medication and its new one;
// sql.ErrNoRows when the dose or d.MedicationID is not userID's.
func UpdateDose(ctx context.Context, db *kitstore.DB, userID string, d Dose, now time.Time) error {
	return inTx(ctx, db, "update dose", func(tx *sql.Tx) error {
		var old string
		if err := tx.QueryRowContext(ctx, `SELECT medication_id FROM doses WHERE user_id = ? AND id = ?`, userID,
			d.ID).Scan(&old); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `UPDATE doses SET medication_id = ?, taken_at = ?, amount_minor = ?, site = ?,
			note = ?, unlinked = ?, updated_at = ? WHERE user_id = ? AND id = ?
			AND EXISTS (SELECT 1 FROM medications m WHERE m.user_id = ? AND m.id = ?)`,
			d.MedicationID, d.TakenAt, d.AmountMinor, nullable(d.Site), nullable(d.Note), d.Unlinked, now.Unix(), userID,
			d.ID, userID, d.MedicationID)
		if err := affectedOne(res, err, "update dose"); err != nil {
			return err
		}
		if err := syncMedication(ctx, tx, userID, old, now, d.ID); err != nil {
			return err
		}
		if old == d.MedicationID {
			return nil
		}
		// A dose moved to another medication settles nothing of the old one's, so its question goes with the link.
		if _, err := tx.ExecContext(ctx, `UPDATE doses SET late_question = NULL, late_until = NULL WHERE user_id = ?
			AND id = ?`, userID, d.ID); err != nil {
			return err
		}
		return syncMedication(ctx, tx, userID, d.MedicationID, now, d.ID)
	})
}

// DeleteDose deletes userID's dose id, or returns sql.ErrNoRows; the occurrence it settled is matched again.
func DeleteDose(ctx context.Context, db *kitstore.DB, userID, id string, now time.Time) error {
	return inTx(ctx, db, "delete dose", func(tx *sql.Tx) error {
		var medicationID string
		if err := tx.QueryRowContext(ctx, `SELECT medication_id FROM doses WHERE user_id = ? AND id = ?`, userID,
			id).Scan(&medicationID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE occurrences SET dose_id = NULL, state = 'pending', updated_at = ?
			WHERE user_id = ? AND dose_id = ?`, now.Unix(), userID, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM doses WHERE user_id = ? AND id = ?`, userID, id); err != nil {
			return err
		}
		return syncMedication(ctx, tx, userID, medicationID, now)
	})
}

// ListDoses returns up to limit of userID's doses in r, newest first (ties by id, descending).
func ListDoses(ctx context.Context, db *kitstore.DB, userID string, r Range, limit int) ([]Dose, error) {
	q := doseSelect + ` WHERE d.user_id = ?`
	args := []any{userID}
	if r.From != nil {
		q += ` AND d.taken_at >= ?`
		args = append(args, *r.From)
	}
	if r.To != nil {
		q += ` AND d.taken_at < ?`
		args = append(args, *r.To)
	}
	if r.After != nil {
		q += ` AND (d.taken_at < ? OR (d.taken_at = ? AND d.id < ?))`
		args = append(args, r.After.TakenAt, r.After.TakenAt, r.After.ID)
	}
	q += ` ORDER BY d.taken_at DESC, d.id DESC LIMIT ?`
	args = append(args, limit)
	rows, err := db.Reader().QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("store: list doses: %w", err)
	}
	defer rows.Close()
	var out []Dose
	for rows.Next() {
		d, err := scanDose(rows)
		if err != nil {
			return nil, fmt.Errorf("store: list doses: %w", err)
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: list doses: %w", err)
	}
	return out, nil
}

// GetDose returns userID's dose id, or sql.ErrNoRows.
func GetDose(ctx context.Context, db *kitstore.DB, userID, id string) (Dose, error) {
	d, err := scanDose(db.Reader().QueryRowContext(ctx, doseSelect+` WHERE d.user_id = ? AND d.id = ?`, userID, id))
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Dose{}, fmt.Errorf("store: get dose: %w", err)
	}
	return d, err
}

// LateQuestions returns userID's doses whose late-dose question is pending at now, newest first: each settles an
// occurrence of a running schedule.
func LateQuestions(ctx context.Context, db *kitstore.DB, userID string, now int64) ([]Dose, error) {
	rows, err := db.Reader().QueryContext(ctx, doseSelect+` WHERE d.user_id = ? AND d.late_question = 'pending'
		AND d.late_until > ? AND EXISTS (SELECT 1 FROM schedules s WHERE s.id = o.schedule_id AND s.user_id = o.user_id
		AND s.paused = 0) ORDER BY d.taken_at DESC, d.id DESC`, userID, now)
	if err != nil {
		return nil, fmt.Errorf("store: late questions: %w", err)
	}
	defer rows.Close()
	var out []Dose
	for rows.Next() {
		d, err := scanDose(rows)
		if err != nil {
			return nil, fmt.Errorf("store: late questions: %w", err)
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

const doseSelect = `SELECT d.id, d.medication_id, d.taken_at, d.amount_minor, m.unit, coalesce(d.site, ''),
	coalesce(d.note, ''), d.unlinked, coalesce(d.late_question, ''), coalesce(d.late_until, 0), coalesce(o.id, ''),
	coalesce(o.due_at, 0), coalesce(o.planned_amount_minor, 0), coalesce(o.state, ''), d.source
	FROM doses d JOIN medications m ON m.id = d.medication_id AND m.user_id = d.user_id
	LEFT JOIN occurrences o ON o.dose_id = d.id AND o.user_id = d.user_id`

func scanDose(r scanner) (Dose, error) {
	var d Dose
	var o Occurrence
	err := r.Scan(&d.ID, &d.MedicationID, &d.TakenAt, &d.AmountMinor, &d.Unit, &d.Site, &d.Note, &d.Unlinked,
		&d.LateQuestion, &d.LateUntil, &o.ID, &o.DueAt, &o.PlannedAmountMinor, &o.State, &d.Source)
	if err == nil && o.ID != "" {
		o.MedicationID, o.Unit, o.DoseID = d.MedicationID, d.Unit, d.ID
		d.Settles = &o
	}
	return d, err
}

// DoseAmountsIn returns userID's doses of medicationID taken in [from, to), oldest first, keeping the limit newest
// (a level window's oldest doses contribute the least).
func DoseAmountsIn(ctx context.Context, db *kitstore.DB, userID, medicationID string, from, to int64, limit int) ([]DoseAmount, error) {
	rows, err := db.Reader().QueryContext(ctx, `SELECT taken_at, amount_minor FROM doses WHERE user_id = ?
		AND medication_id = ? AND taken_at >= ? AND taken_at < ? ORDER BY taken_at DESC, id DESC LIMIT ?`,
		userID, medicationID, from, to, limit)
	if err != nil {
		return nil, fmt.Errorf("store: dose amounts in window: %w", err)
	}
	defer rows.Close()
	var out []DoseAmount
	for rows.Next() {
		var d DoseAmount
		if err := rows.Scan(&d.TakenAt, &d.AmountMinor); err != nil {
			return nil, fmt.Errorf("store: dose amounts in window: %w", err)
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: dose amounts in window: %w", err)
	}
	slices.Reverse(out)
	return out, nil
}
