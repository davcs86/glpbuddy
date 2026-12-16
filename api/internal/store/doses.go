package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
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
}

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

// LogDose adds d to userID's record and returns its id; sql.ErrNoRows when d.MedicationID is not userID's.
func LogDose(ctx context.Context, db *kitstore.DB, userID string, d Dose) (string, error) {
	id := newID()
	now := time.Now().Unix()
	res, err := db.Writer().ExecContext(ctx, `INSERT INTO doses (id, user_id, medication_id, taken_at, amount_minor, site,
		note, created_at, updated_at)
		SELECT ?, ?, m.id, ?, ?, ?, ?, ?, ? FROM medications m WHERE m.user_id = ? AND m.id = ?`,
		id, userID, d.TakenAt, d.AmountMinor, nullable(d.Site), nullable(d.Note), now, now, userID, d.MedicationID)
	return id, affectedOne(res, err, "log dose")
}

// UpdateDose replaces userID's dose d.ID with d; sql.ErrNoRows when the dose or d.MedicationID is not userID's.
func UpdateDose(ctx context.Context, db *kitstore.DB, userID string, d Dose) error {
	res, err := db.Writer().ExecContext(ctx, `UPDATE doses SET medication_id = ?, taken_at = ?, amount_minor = ?, site = ?,
		note = ?, updated_at = ? WHERE user_id = ? AND id = ?
		AND EXISTS (SELECT 1 FROM medications m WHERE m.user_id = ? AND m.id = ?)`,
		d.MedicationID, d.TakenAt, d.AmountMinor, nullable(d.Site), nullable(d.Note), time.Now().Unix(), userID, d.ID,
		userID, d.MedicationID)
	return affectedOne(res, err, "update dose")
}

// DeleteDose deletes userID's dose id, or returns sql.ErrNoRows.
func DeleteDose(ctx context.Context, db *kitstore.DB, userID, id string) error {
	res, err := db.Writer().ExecContext(ctx, `DELETE FROM doses WHERE user_id = ? AND id = ?`, userID, id)
	return affectedOne(res, err, "delete dose")
}

// ListDoses returns up to limit of userID's doses in r, newest first (ties by id, descending).
func ListDoses(ctx context.Context, db *kitstore.DB, userID string, r Range, limit int) ([]Dose, error) {
	q := `SELECT d.id, d.medication_id, d.taken_at, d.amount_minor, m.unit, coalesce(d.site, ''), coalesce(d.note, '')
		FROM doses d JOIN medications m ON m.id = d.medication_id AND m.user_id = d.user_id WHERE d.user_id = ?`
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
		var d Dose
		if err := rows.Scan(&d.ID, &d.MedicationID, &d.TakenAt, &d.AmountMinor, &d.Unit, &d.Site, &d.Note); err != nil {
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
	var d Dose
	err := db.Reader().QueryRowContext(ctx, `SELECT d.id, d.medication_id, d.taken_at, d.amount_minor, m.unit,
		coalesce(d.site, ''), coalesce(d.note, '') FROM doses d
		JOIN medications m ON m.id = d.medication_id AND m.user_id = d.user_id
		WHERE d.user_id = ? AND d.id = ?`, userID, id).Scan(&d.ID, &d.MedicationID, &d.TakenAt, &d.AmountMinor, &d.Unit,
		&d.Site, &d.Note)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Dose{}, fmt.Errorf("store: get dose: %w", err)
	}
	return d, err
}
