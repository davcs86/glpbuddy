package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	kitstore "github.com/davcs86/homelab-tenant-kit/go/store"
	"github.com/google/uuid"
)

var (
	// ErrTooManyActive refuses a medication that would exceed the active cap.
	ErrTooManyActive = errors.New("store: too many active medications")
	// ErrHasDoses refuses deleting a medication with doses.
	ErrHasDoses = errors.New("store: the medication has doses")
)

// Medication is a row of medications with what its doses say about it. A custom one has CustomName and no CatalogID.
type Medication struct {
	ID              string
	CatalogID       string
	Brand           string
	CustomName      string
	Route           string
	Unit            string
	HalfLifeHours   *float64
	TimeToPeakHours *float64
	StrengthMinor   int64
	ColourSlot      int32
	Archived        bool
	FirstDoseAt     *int64
	LastDoseAt      *int64
	DoseCount       int32
}

func newID() string { return uuid.Must(uuid.NewV7()).String() }

const medicationColumns = `m.id, coalesce(m.catalog_id, ''), coalesce(m.brand, ''), coalesce(m.custom_name, ''), m.route,
	m.unit, m.half_life_hours, m.time_to_peak_hours, coalesce(m.strength_minor, 0), m.colour_slot, m.archived_at IS NOT NULL,
	(SELECT min(taken_at) FROM doses d WHERE d.medication_id = m.id AND d.user_id = m.user_id),
	(SELECT max(taken_at) FROM doses d WHERE d.medication_id = m.id AND d.user_id = m.user_id),
	(SELECT count(*) FROM doses d WHERE d.medication_id = m.id AND d.user_id = m.user_id)`

type scanner interface{ Scan(dest ...any) error }

func scanMedication(r scanner) (Medication, error) {
	var m Medication
	err := r.Scan(&m.ID, &m.CatalogID, &m.Brand, &m.CustomName, &m.Route, &m.Unit, &m.HalfLifeHours, &m.TimeToPeakHours,
		&m.StrengthMinor, &m.ColourSlot, &m.Archived, &m.FirstDoseAt, &m.LastDoseAt, &m.DoseCount)
	return m, err
}

func positive(n int64) any {
	if n <= 0 {
		return nil
	}
	return n
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// GetMedication returns userID's medication id, or sql.ErrNoRows.
func GetMedication(ctx context.Context, db *kitstore.DB, userID, id string) (Medication, error) {
	m, err := scanMedication(db.Reader().QueryRowContext(ctx, `SELECT `+medicationColumns+`
		FROM medications m WHERE m.user_id = ? AND m.id = ?`, userID, id))
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Medication{}, fmt.Errorf("store: get medication: %w", err)
	}
	return m, err
}

// ListMedications returns userID's medications, active first, each group oldest first.
func ListMedications(ctx context.Context, db *kitstore.DB, userID string, includeArchived bool) ([]Medication, error) {
	return Live(db).ListMedications(ctx, userID, includeArchived)
}

// ListMedications returns userID's medications, active first, each group oldest first.
func (rs Reads) ListMedications(ctx context.Context, userID string, includeArchived bool) ([]Medication, error) {
	rows, err := rs.q.QueryContext(ctx, `SELECT `+medicationColumns+` FROM medications m
		WHERE m.user_id = ? AND (? OR m.archived_at IS NULL)
		ORDER BY m.archived_at IS NOT NULL, m.created_at, m.id`, userID, includeArchived)
	if err != nil {
		return nil, fmt.Errorf("store: list medications: %w", err)
	}
	defer rows.Close()
	var out []Medication
	for rows.Next() {
		m, err := scanMedication(rows)
		if err != nil {
			return nil, fmt.Errorf("store: list medications: %w", err)
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: list medications: %w", err)
	}
	return out, nil
}

// HasActiveMedication reports whether userID has an active medication, and an active injection.
func HasActiveMedication(ctx context.Context, db *kitstore.DB, userID string) (active, injection bool, err error) {
	err = db.Reader().QueryRowContext(ctx, `SELECT
		EXISTS (SELECT 1 FROM medications WHERE user_id = ? AND archived_at IS NULL),
		EXISTS (SELECT 1 FROM medications WHERE user_id = ? AND archived_at IS NULL AND route = 'injection')`,
		userID, userID).Scan(&active, &injection)
	if err != nil {
		return false, false, fmt.Errorf("store: active medications: %w", err)
	}
	return active, injection, nil
}

// freeSlot is the lowest colour slot no other active medication of userID holds, preferring want when free; it
// returns ErrTooManyActive when maxActive are active already.
func freeSlot(ctx context.Context, tx *sql.Tx, userID, exceptID string, want int32, maxActive int) (int32, error) {
	rows, err := tx.QueryContext(ctx, `SELECT colour_slot FROM medications WHERE user_id = ? AND archived_at IS NULL
		AND id <> ?`, userID, exceptID)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	taken := map[int32]bool{}
	for rows.Next() {
		var slot int32
		if err := rows.Scan(&slot); err != nil {
			return 0, err
		}
		taken[slot] = true
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if len(taken) >= maxActive {
		return 0, ErrTooManyActive
	}
	if want >= 0 && !taken[want] {
		return want, nil
	}
	for slot := int32(0); ; slot++ {
		if !taken[slot] {
			return slot, nil
		}
	}
}

func inTx(ctx context.Context, db *kitstore.DB, op string, f func(tx *sql.Tx) error) (err error) {
	tx, err := db.Writer().BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: %s: %w", op, err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	if err = f(tx); err != nil {
		for _, sentinel := range []error{sql.ErrNoRows, ErrTooManyActive, ErrHasDoses, ErrArchived, ErrNotPending, ErrNoQuestion, ErrTooManyDevices, ErrAlreadySaved} {
			if errors.Is(err, sentinel) {
				return err
			}
		}
		return fmt.Errorf("store: %s: %w", op, err)
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("store: %s: %w", op, err)
	}
	return nil
}

// CreateMedication adds m to userID's record with a free colour slot and returns its id; ErrTooManyActive when
// maxActive medications are active.
func CreateMedication(ctx context.Context, db *kitstore.DB, userID string, m Medication, maxActive int) (string, error) {
	id := newID()
	err := inTx(ctx, db, "create medication", func(tx *sql.Tx) error {
		slot, err := freeSlot(ctx, tx, userID, "", -1, maxActive)
		if err != nil {
			return err
		}
		now := time.Now().Unix()
		_, err = tx.ExecContext(ctx, `INSERT INTO medications (id, user_id, catalog_id, brand, custom_name, route, unit,
			half_life_hours, time_to_peak_hours, strength_minor, colour_slot, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, id, userID, nullable(m.CatalogID), nullable(m.Brand),
			nullable(m.CustomName), m.Route, m.Unit, m.HalfLifeHours, m.TimeToPeakHours, positive(m.StrengthMinor), slot,
			now, now)
		return err
	})
	return id, err
}

// UpdateMedication writes m's brand, custom name and values to userID's medication m.ID, or returns sql.ErrNoRows.
func UpdateMedication(ctx context.Context, db *kitstore.DB, userID string, m Medication) error {
	res, err := db.Writer().ExecContext(ctx, `UPDATE medications SET brand = ?, custom_name = ?, half_life_hours = ?,
		time_to_peak_hours = ?, updated_at = ? WHERE user_id = ? AND id = ?`, nullable(m.Brand), nullable(m.CustomName),
		m.HalfLifeHours, m.TimeToPeakHours, time.Now().Unix(), userID, m.ID)
	return affectedOne(res, err, "update medication")
}

func affectedOne(res sql.Result, err error, op string) error {
	if err != nil {
		return fmt.Errorf("store: %s: %w", op, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("store: %s: %w", op, err)
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// ArchiveMedication archives userID's medication id and pauses its schedule, or returns sql.ErrNoRows; archiving
// twice keeps the first time.
func ArchiveMedication(ctx context.Context, db *kitstore.DB, userID, id string, now time.Time) error {
	return inTx(ctx, db, "archive medication", func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE medications SET archived_at = coalesce(archived_at, ?), updated_at = ?
			WHERE user_id = ? AND id = ?`, now.Unix(), now.Unix(), userID, id)
		if err := affectedOne(res, err, "archive medication"); err != nil {
			return err
		}
		return pause(ctx, tx, userID, id, now, false)
	})
}

// RestoreMedication makes userID's medication id active, keeping its colour slot when free; sql.ErrNoRows, or
// ErrTooManyActive when maxActive others are active.
func RestoreMedication(ctx context.Context, db *kitstore.DB, userID, id string, maxActive int) error {
	return inTx(ctx, db, "restore medication", func(tx *sql.Tx) error {
		var slot int32
		var archived bool
		err := tx.QueryRowContext(ctx, `SELECT colour_slot, archived_at IS NOT NULL FROM medications
			WHERE user_id = ? AND id = ?`, userID, id).Scan(&slot, &archived)
		if err != nil || !archived {
			return err
		}
		if slot, err = freeSlot(ctx, tx, userID, id, slot, maxActive); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE medications SET archived_at = NULL, colour_slot = ?, updated_at = ?
			WHERE user_id = ? AND id = ?`, slot, time.Now().Unix(), userID, id)
		return err
	})
}

// DeleteMedication deletes userID's medication id; sql.ErrNoRows, or ErrHasDoses when it has a dose.
func DeleteMedication(ctx context.Context, db *kitstore.DB, userID, id string) error {
	return inTx(ctx, db, "delete medication", func(tx *sql.Tx) error {
		var exists, doses bool
		err := tx.QueryRowContext(ctx, `SELECT
			EXISTS (SELECT 1 FROM medications WHERE user_id = ? AND id = ?),
			EXISTS (SELECT 1 FROM doses WHERE user_id = ? AND medication_id = ?)`, userID, id, userID, id).Scan(&exists, &doses)
		switch {
		case err != nil:
			return err
		case !exists:
			return sql.ErrNoRows
		case doses:
			return ErrHasDoses
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM medications WHERE user_id = ? AND id = ?`, userID, id)
		return err
	})
}
