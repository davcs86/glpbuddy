package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	kitstore "github.com/davcs86/homelab-tenant-kit/go/store"
)

// Intake is a row of intakes: Kind is protein, calories or water; Amount is grams, kilocalories or millilitres.
// CentiFloz and TypedUnit (ml or floz) are water's only.
type Intake struct {
	ID        string
	At        int64
	Kind      string
	Amount    int64
	CentiFloz int64
	TypedUnit string
	Note      string
	// Source is SourceApp or SourceMCP; written at insert only.
	Source string
}

const intakeSelect = `SELECT id, at, kind, amount, coalesce(centi_floz, 0), coalesce(typed_unit, ''), coalesce(note, ''), source FROM intakes`

func scanIntake(r scanner) (Intake, error) {
	var in Intake
	err := r.Scan(&in.ID, &in.At, &in.Kind, &in.Amount, &in.CentiFloz, &in.TypedUnit, &in.Note, &in.Source)
	return in, err
}

// LogIntake adds in to userID's record and returns its id. A key already stored adds nothing: the id is of the intake
// stored with it, or ErrAlreadySaved when that has other values.
func LogIntake(ctx context.Context, db *kitstore.DB, userID string, in Intake, key string, now time.Time) (string, error) {
	var id string
	err := inTx(ctx, db, "log intake", func(tx *sql.Tx) (err error) {
		if id, err = submitted(ctx, tx, "intakes", userID, key, `at = ? AND kind = ? AND amount = ? AND centi_floz IS ?
			AND typed_unit IS ? AND note IS ?`, in.At, in.Kind, in.Amount, positive(in.CentiFloz), nullable(in.TypedUnit),
			nullable(in.Note)); err != nil || id != "" {
			return err
		}
		id = newID()
		_, err = tx.ExecContext(ctx, `INSERT INTO intakes (id, user_id, at, kind, amount, centi_floz, typed_unit, note,
			source, submission_key, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, id, userID, in.At,
			in.Kind, in.Amount, positive(in.CentiFloz), nullable(in.TypedUnit), nullable(in.Note), in.Source, nullable(key),
			now.Unix(), now.Unix())
		return err
	})
	return id, err
}

// UpdateIntake replaces userID's intake in.ID with in, or returns sql.ErrNoRows.
func UpdateIntake(ctx context.Context, db *kitstore.DB, userID string, in Intake, now time.Time) error {
	res, err := db.Writer().ExecContext(ctx, `UPDATE intakes SET at = ?, kind = ?, amount = ?, centi_floz = ?,
		typed_unit = ?, note = ?, updated_at = ? WHERE user_id = ? AND id = ?`, in.At, in.Kind, in.Amount,
		positive(in.CentiFloz), nullable(in.TypedUnit), nullable(in.Note), now.Unix(), userID, in.ID)
	return affectedOne(res, err, "update intake")
}

// DeleteIntake deletes userID's intake id, or returns sql.ErrNoRows.
func DeleteIntake(ctx context.Context, db *kitstore.DB, userID, id string) error {
	res, err := db.Writer().ExecContext(ctx, `DELETE FROM intakes WHERE user_id = ? AND id = ?`, userID, id)
	return affectedOne(res, err, "delete intake")
}

// GetIntake returns userID's intake id, or sql.ErrNoRows.
func GetIntake(ctx context.Context, db *kitstore.DB, userID, id string) (Intake, error) {
	in, err := scanIntake(db.Reader().QueryRowContext(ctx, intakeSelect+` WHERE user_id = ? AND id = ?`, userID, id))
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Intake{}, fmt.Errorf("store: get intake: %w", err)
	}
	return in, err
}

// ListIntakes returns up to limit of userID's intakes in r, newest first (ties by id, descending).
func ListIntakes(ctx context.Context, db *kitstore.DB, userID string, r Range, limit int) ([]Intake, error) {
	q, args := ranged(intakeSelect+` WHERE user_id = ?`, []any{userID}, r, "at", "id", "<")
	q += ` ORDER BY at DESC, id DESC LIMIT ?`
	rows, err := db.Reader().QueryContext(ctx, q, append(args, limit)...)
	if err != nil {
		return nil, fmt.Errorf("store: list intakes: %w", err)
	}
	defer rows.Close()
	var out []Intake
	for rows.Next() {
		in, err := scanIntake(rows)
		if err != nil {
			return nil, fmt.Errorf("store: list intakes: %w", err)
		}
		out = append(out, in)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: list intakes: %w", err)
	}
	return out, nil
}

// IntakeTotals is the sums of a span's intakes per kind; water sums each stored column on its own.
type IntakeTotals struct {
	ProteinGrams, CaloriesKcal, WaterML, WaterCentiFloz int64
}

// SumIntakes sums userID's intakes with at in [from, to).
func SumIntakes(ctx context.Context, db *kitstore.DB, userID string, from, to int64) (IntakeTotals, error) {
	var t IntakeTotals
	err := db.Reader().QueryRowContext(ctx, `SELECT
		coalesce(sum(CASE WHEN kind = 'protein' THEN amount END), 0),
		coalesce(sum(CASE WHEN kind = 'calories' THEN amount END), 0),
		coalesce(sum(CASE WHEN kind = 'water' THEN amount END), 0),
		coalesce(sum(CASE WHEN kind = 'water' THEN centi_floz END), 0)
		FROM intakes WHERE user_id = ? AND at >= ? AND at < ?`, userID, from, to).Scan(
		&t.ProteinGrams, &t.CaloriesKcal, &t.WaterML, &t.WaterCentiFloz)
	if err != nil {
		return IntakeTotals{}, fmt.Errorf("store: sum intakes: %w", err)
	}
	return t, nil
}
