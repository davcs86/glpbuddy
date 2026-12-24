package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	kitstore "github.com/davcs86/homelab-tenant-kit/go/store"
)

// Weight is a row of weights: the value both ways and the unit typed (kg or lb).
type Weight struct {
	ID          string
	MeasuredAt  int64
	Grams       int64
	CentiPounds int64
	TypedUnit   string
	Note        string
	// Source is SourceApp or SourceMCP; written at insert only.
	Source string
}

// DoseAmount is a dose's time and amount.
type DoseAmount struct {
	TakenAt     int64
	AmountMinor int64
}

const weightSelect = `SELECT id, measured_at, grams, centi_pounds, typed_unit, coalesce(note, ''), source FROM weights`

func scanWeight(r scanner) (Weight, error) {
	var w Weight
	err := r.Scan(&w.ID, &w.MeasuredAt, &w.Grams, &w.CentiPounds, &w.TypedUnit, &w.Note, &w.Source)
	return w, err
}

func scanWeights(rows *sql.Rows, err error) ([]Weight, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Weight
	for rows.Next() {
		w, err := scanWeight(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

// LogWeight adds w to userID's record and returns its id. A key already stored adds nothing: the id is of the weight
// stored with it, or ErrAlreadySaved when that has other values.
func LogWeight(ctx context.Context, db *kitstore.DB, userID string, w Weight, key string, now time.Time) (string, error) {
	var id string
	err := inTx(ctx, db, "log weight", func(tx *sql.Tx) (err error) {
		if id, err = submitted(ctx, tx, "weights", userID, key, `measured_at = ? AND grams = ? AND centi_pounds = ?
			AND typed_unit = ? AND note IS ?`, w.MeasuredAt, w.Grams, w.CentiPounds, w.TypedUnit,
			nullable(w.Note)); err != nil || id != "" {
			return err
		}
		id = newID()
		_, err = tx.ExecContext(ctx, `INSERT INTO weights (id, user_id, measured_at, grams, centi_pounds, typed_unit,
			note, source, submission_key, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, id, userID,
			w.MeasuredAt, w.Grams, w.CentiPounds, w.TypedUnit, nullable(w.Note), w.Source, nullable(key), now.Unix(),
			now.Unix())
		return err
	})
	return id, err
}

// UpdateWeight replaces userID's weight w.ID with w, or returns sql.ErrNoRows.
func UpdateWeight(ctx context.Context, db *kitstore.DB, userID string, w Weight, now time.Time) error {
	res, err := db.Writer().ExecContext(ctx, `UPDATE weights SET measured_at = ?, grams = ?, centi_pounds = ?,
		typed_unit = ?, note = ?, updated_at = ? WHERE user_id = ? AND id = ?`, w.MeasuredAt, w.Grams, w.CentiPounds,
		w.TypedUnit, nullable(w.Note), now.Unix(), userID, w.ID)
	return affectedOne(res, err, "update weight")
}

// DeleteWeight deletes userID's weight id, or returns sql.ErrNoRows.
func DeleteWeight(ctx context.Context, db *kitstore.DB, userID, id string) error {
	res, err := db.Writer().ExecContext(ctx, `DELETE FROM weights WHERE user_id = ? AND id = ?`, userID, id)
	return affectedOne(res, err, "delete weight")
}

func oneWeight(ctx context.Context, src querier, op, q string, args ...any) (Weight, error) {
	w, err := scanWeight(src.QueryRowContext(ctx, weightSelect+q, args...))
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Weight{}, fmt.Errorf("store: %s: %w", op, err)
	}
	return w, err
}

// GetWeight returns userID's weight id, or sql.ErrNoRows.
func GetWeight(ctx context.Context, db *kitstore.DB, userID, id string) (Weight, error) {
	return oneWeight(ctx, db.Reader(), "get weight", ` WHERE user_id = ? AND id = ?`, userID, id)
}

// LatestWeight returns userID's newest weight, or sql.ErrNoRows.
func LatestWeight(ctx context.Context, db *kitstore.DB, userID string) (Weight, error) {
	return Live(db).LatestWeight(ctx, userID)
}

// LatestWeight returns userID's newest weight, or sql.ErrNoRows.
func (rs Reads) LatestWeight(ctx context.Context, userID string) (Weight, error) {
	return oneWeight(ctx, rs.q, "latest weight", ` WHERE user_id = ? ORDER BY measured_at DESC, id DESC LIMIT 1`, userID)
}

// EarliestWeight returns userID's oldest weight, or sql.ErrNoRows.
func EarliestWeight(ctx context.Context, db *kitstore.DB, userID string) (Weight, error) {
	return Live(db).EarliestWeight(ctx, userID)
}

// EarliestWeight returns userID's oldest weight, or sql.ErrNoRows.
func (rs Reads) EarliestWeight(ctx context.Context, userID string) (Weight, error) {
	return oneWeight(ctx, rs.q, "earliest weight", ` WHERE user_id = ? ORDER BY measured_at, id LIMIT 1`, userID)
}

// LastWeightBefore returns userID's newest weight measured before the instant before, or sql.ErrNoRows.
func LastWeightBefore(ctx context.Context, db *kitstore.DB, userID string, before int64) (Weight, error) {
	return Live(db).LastWeightBefore(ctx, userID, before)
}

// LastWeightBefore returns userID's newest weight measured before the instant before, or sql.ErrNoRows.
func (rs Reads) LastWeightBefore(ctx context.Context, userID string, before int64) (Weight, error) {
	return oneWeight(ctx, rs.q, "weight before", ` WHERE user_id = ? AND measured_at < ?
		ORDER BY measured_at DESC, id DESC LIMIT 1`, userID, before)
}

// LowestWeightFrom returns userID's weight with the least grams measured at or after from, the earliest of a tie, or
// sql.ErrNoRows.
func (rs Reads) LowestWeightFrom(ctx context.Context, userID string, from int64) (Weight, error) {
	return oneWeight(ctx, rs.q, "lowest weight", ` WHERE user_id = ? AND measured_at >= ?
		ORDER BY grams, measured_at, id LIMIT 1`, userID, from)
}

// ListWeights returns up to limit of userID's weights in r, newest first (ties by id, descending).
func ListWeights(ctx context.Context, db *kitstore.DB, userID string, r Range, limit int) ([]Weight, error) {
	q, args := ranged(weightSelect+` WHERE user_id = ?`, []any{userID}, r, "measured_at", "id", "<")
	q += ` ORDER BY measured_at DESC, id DESC LIMIT ?`
	out, err := scanWeights(db.Reader().QueryContext(ctx, q, append(args, limit)...))
	if err != nil {
		return nil, fmt.Errorf("store: list weights: %w", err)
	}
	return out, nil
}

// WeightsBetween returns userID's weights measured in [from, to), oldest first.
func WeightsBetween(ctx context.Context, db *kitstore.DB, userID string, from, to int64) ([]Weight, error) {
	return Live(db).WeightsBetween(ctx, userID, from, to)
}

// WeightsBetween returns userID's weights measured in [from, to), oldest first.
func (rs Reads) WeightsBetween(ctx context.Context, userID string, from, to int64) ([]Weight, error) {
	out, err := scanWeights(rs.q.QueryContext(ctx, weightSelect+` WHERE user_id = ? AND measured_at >= ?
		AND measured_at < ? ORDER BY measured_at, id`, userID, from, to))
	if err != nil {
		return nil, fmt.Errorf("store: weights between: %w", err)
	}
	return out, nil
}

// FirstDoseAt returns when userID's first dose of any medication was taken; ok is false with no dose.
func FirstDoseAt(ctx context.Context, db *kitstore.DB, userID string) (at int64, ok bool, err error) {
	return Live(db).FirstDoseAt(ctx, userID)
}

// FirstDoseAt returns when userID's first dose of any medication was taken; ok is false with no dose.
func (rs Reads) FirstDoseAt(ctx context.Context, userID string) (at int64, ok bool, err error) {
	var first sql.NullInt64
	if err := rs.q.QueryRowContext(ctx, `SELECT min(taken_at) FROM doses WHERE user_id = ?`, userID).Scan(&first); err != nil {
		return 0, false, fmt.Errorf("store: first dose: %w", err)
	}
	return first.Int64, first.Valid, nil
}

// DoseAmounts returns userID's doses of medicationID taken before the instant before, oldest first.
func DoseAmounts(ctx context.Context, db *kitstore.DB, userID, medicationID string, before int64) ([]DoseAmount, error) {
	return Live(db).DoseAmounts(ctx, userID, medicationID, before)
}

// DoseAmounts returns userID's doses of medicationID taken before the instant before, oldest first.
func (rs Reads) DoseAmounts(ctx context.Context, userID, medicationID string, before int64) ([]DoseAmount, error) {
	rows, err := rs.q.QueryContext(ctx, `SELECT taken_at, amount_minor FROM doses WHERE user_id = ?
		AND medication_id = ? AND taken_at < ? ORDER BY taken_at, id`, userID, medicationID, before)
	if err != nil {
		return nil, fmt.Errorf("store: dose amounts: %w", err)
	}
	defer rows.Close()
	var out []DoseAmount
	for rows.Next() {
		var d DoseAmount
		if err := rows.Scan(&d.TakenAt, &d.AmountMinor); err != nil {
			return nil, fmt.Errorf("store: dose amounts: %w", err)
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// ZoneOf is userID's time zone, UTC while they have no profile.
func ZoneOf(ctx context.Context, db *kitstore.DB, userID string) (*time.Location, error) {
	return Live(db).ZoneOf(ctx, userID)
}

// ZoneOf is userID's time zone, UTC while they have no profile.
func (rs Reads) ZoneOf(ctx context.Context, userID string) (*time.Location, error) {
	loc, err := zoneOf(ctx, rs.q, userID)
	if err != nil {
		return nil, fmt.Errorf("store: zone: %w", err)
	}
	return loc, nil
}
