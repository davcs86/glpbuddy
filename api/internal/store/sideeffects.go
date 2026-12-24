package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	kitstore "github.com/davcs86/homelab-tenant-kit/go/store"

	"github.com/davcs86/glpbuddy/api/internal/constants"
)

var (
	// ErrNameTaken refuses two own names with one key (trimmed, lower-cased).
	ErrNameTaken = errors.New("store: side-effect name taken")
	// ErrNameInUse refuses removing an own name that has entries.
	ErrNameInUse = errors.New("store: side-effect name in use")
	// ErrTypeTwice refuses one own-name id given twice.
	ErrTypeTwice = errors.New("store: side-effect type twice")
)

// SideEffect is a row of side_effects: Effect is a built-in id, else TypeID is an own name, whose text is TypeName.
// Dose is the dose it came after, filled by every read; never stored.
type SideEffect struct {
	ID         string
	OccurredAt int64
	Effect     string
	TypeID     string
	TypeName   string
	Severity   string
	Note       string
	Dose       *AttributedDose
	// Source is SourceApp or SourceMCP; written at insert only.
	Source string
}

// AttributedDose is the most recent dose taken strictly before a side effect, within the attribution window.
type AttributedDose struct {
	ID           string
	MedicationID string
	TakenAt      int64
	// Site is the dose's injection site; empty for none.
	Site string
}

// SideEffectType is one of a person's own names.
type SideEffectType struct {
	ID   string
	Name string
}

// EffectCount is how many entries one effect has: a built-in id in Effect, or an own name's TypeID and TypeName.
type EffectCount struct {
	Effect   string
	TypeID   string
	TypeName string
	Count    int
}

// nameKey is the key two names are the same by: Unicode lower case, not SQLite's ASCII-only NOCASE.
func nameKey(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

// sideEffectSelect's first parameter is the attribution window in seconds.
const sideEffectSelect = `SELECT e.id, e.occurred_at, coalesce(e.effect, ''), coalesce(e.type_id, ''), coalesce(t.name, ''),
	coalesce(e.severity, ''), coalesce(e.note, ''), e.source, d.id, d.medication_id, d.taken_at, coalesce(d.site, '')
	FROM side_effects e
	LEFT JOIN side_effect_types t ON t.id = e.type_id AND t.user_id = e.user_id
	LEFT JOIN doses d ON d.id = (SELECT p.id FROM doses p WHERE p.user_id = e.user_id AND p.taken_at < e.occurred_at
		AND e.occurred_at - p.taken_at <= ? ORDER BY p.taken_at DESC, p.id DESC LIMIT 1) AND d.user_id = e.user_id`

var attributionSeconds = int64(constants.SideEffectAttributionWindow / time.Second)

func scanSideEffect(r scanner) (SideEffect, error) {
	var e SideEffect
	var doseID, medicationID sql.NullString
	var takenAt sql.NullInt64
	var site string
	err := r.Scan(&e.ID, &e.OccurredAt, &e.Effect, &e.TypeID, &e.TypeName, &e.Severity, &e.Note, &e.Source, &doseID, &medicationID, &takenAt, &site)
	if err == nil && doseID.Valid {
		e.Dose = &AttributedDose{ID: doseID.String, MedicationID: medicationID.String, TakenAt: takenAt.Int64, Site: site}
	}
	return e, err
}

// LogSideEffects adds entries to userID's record in one transaction and returns their ids in order; sql.ErrNoRows,
// writing nothing, when an entry's TypeID is not userID's. A key already stored adds nothing: the ids are of the side
// effects stored with it, or ErrAlreadySaved when those are others or have other values.
func LogSideEffects(ctx context.Context, db *kitstore.DB, userID string, entries []SideEffect, key string, now time.Time) ([]string, error) {
	var ids []string
	err := inTx(ctx, db, "log side effects", func(tx *sql.Tx) (err error) {
		if ids, err = submittedEffects(ctx, tx, userID, key, entries); err != nil || ids != nil {
			return err
		}
		for _, e := range entries {
			id := newID()
			var res sql.Result
			var err error
			if e.TypeID != "" {
				res, err = tx.ExecContext(ctx, `INSERT INTO side_effects (id, user_id, occurred_at, effect, type_id, severity,
					note, source, submission_key, created_at, updated_at) SELECT ?, ?, ?, NULL, t.id, ?, ?, ?, ?, ?, ?
					FROM side_effect_types t WHERE t.user_id = ? AND t.id = ?`, id, userID, e.OccurredAt, nullable(e.Severity),
					nullable(e.Note), e.Source, nullable(key), now.Unix(), now.Unix(), userID, e.TypeID)
			} else {
				res, err = tx.ExecContext(ctx, `INSERT INTO side_effects (id, user_id, occurred_at, effect, type_id, severity,
					note, source, submission_key, created_at, updated_at) VALUES (?, ?, ?, ?, NULL, ?, ?, ?, ?, ?, ?)`, id, userID,
					e.OccurredAt, e.Effect, nullable(e.Severity), nullable(e.Note), e.Source, nullable(key), now.Unix(),
					now.Unix())
			}
			if err := affectedOne(res, err, "log side effects"); err != nil {
				return err
			}
			ids = append(ids, id)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return ids, nil
}

// GetSideEffect returns userID's side effect id, or sql.ErrNoRows.
func GetSideEffect(ctx context.Context, db *kitstore.DB, userID, id string) (SideEffect, error) {
	e, err := scanSideEffect(db.Reader().QueryRowContext(ctx, sideEffectSelect+` WHERE e.user_id = ? AND e.id = ?`,
		attributionSeconds, userID, id))
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return SideEffect{}, fmt.Errorf("store: get side effect: %w", err)
	}
	return e, err
}

// UpdateSideEffect replaces userID's side effect e.ID with e, or returns sql.ErrNoRows when it or e.TypeID is not
// userID's.
func UpdateSideEffect(ctx context.Context, db *kitstore.DB, userID string, e SideEffect, now time.Time) error {
	res, err := db.Writer().ExecContext(ctx, `UPDATE side_effects SET occurred_at = ?, effect = ?, type_id = ?, severity = ?,
		note = ?, updated_at = ? WHERE user_id = ? AND id = ? AND (? = '' OR EXISTS (SELECT 1 FROM side_effect_types t
		WHERE t.user_id = ? AND t.id = ?))`, e.OccurredAt, nullable(e.Effect), nullable(e.TypeID), nullable(e.Severity),
		nullable(e.Note), now.Unix(), userID, e.ID, e.TypeID, userID, e.TypeID)
	return affectedOne(res, err, "update side effect")
}

// DeleteSideEffect deletes userID's side effect id, or returns sql.ErrNoRows.
func DeleteSideEffect(ctx context.Context, db *kitstore.DB, userID, id string) error {
	res, err := db.Writer().ExecContext(ctx, `DELETE FROM side_effects WHERE user_id = ? AND id = ?`, userID, id)
	return affectedOne(res, err, "delete side effect")
}

// ListSideEffects returns up to limit of userID's side effects in r, newest first (ties by id, descending).
func ListSideEffects(ctx context.Context, db *kitstore.DB, userID string, r Range, limit int) ([]SideEffect, error) {
	q, args := ranged(sideEffectSelect+` WHERE e.user_id = ?`, []any{attributionSeconds, userID}, r, "e.occurred_at", "e.id", "<")
	rows, err := db.Reader().QueryContext(ctx, q+` ORDER BY e.occurred_at DESC, e.id DESC LIMIT ?`, append(args, limit)...)
	if err != nil {
		return nil, fmt.Errorf("store: list side effects: %w", err)
	}
	defer rows.Close()
	var out []SideEffect
	for rows.Next() {
		e, err := scanSideEffect(rows)
		if err != nil {
			return nil, fmt.Errorf("store: list side effects: %w", err)
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: list side effects: %w", err)
	}
	return out, nil
}

// SideEffectsBetween returns userID's side effects with occurred_at in [from, to], oldest first; when more than limit
// match, the newest limit.
func SideEffectsBetween(ctx context.Context, db *kitstore.DB, userID string, from, to int64, limit int) ([]SideEffect, error) {
	rows, err := db.Reader().QueryContext(ctx, sideEffectSelect+` WHERE e.user_id = ? AND e.occurred_at >= ? AND e.occurred_at <= ?
		ORDER BY e.occurred_at DESC, e.id DESC LIMIT ?`, attributionSeconds, userID, from, to, limit)
	if err != nil {
		return nil, fmt.Errorf("store: side effects between: %w", err)
	}
	defer rows.Close()
	var out []SideEffect
	for rows.Next() {
		e, err := scanSideEffect(rows)
		if err != nil {
			return nil, fmt.Errorf("store: side effects between: %w", err)
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: side effects between: %w", err)
	}
	slices.Reverse(out)
	return out, nil
}

// CountSideEffects returns how many of userID's side effects in r each effect has, ignoring r.After.
func CountSideEffects(ctx context.Context, db *kitstore.DB, userID string, r Range) ([]EffectCount, error) {
	return Live(db).CountSideEffects(ctx, userID, r)
}

// CountSideEffects returns how many of userID's side effects in r each effect has, ignoring r.After.
func (rs Reads) CountSideEffects(ctx context.Context, userID string, r Range) ([]EffectCount, error) {
	r.After = nil
	q, args := ranged(`SELECT coalesce(e.effect, ''), coalesce(e.type_id, ''), coalesce(t.name, ''), count(*)
		FROM side_effects e LEFT JOIN side_effect_types t ON t.id = e.type_id AND t.user_id = e.user_id
		WHERE e.user_id = ?`, []any{userID}, r, "e.occurred_at", "e.id", "<")
	rows, err := rs.q.QueryContext(ctx, q+` GROUP BY e.effect, e.type_id`, args...)
	if err != nil {
		return nil, fmt.Errorf("store: count side effects: %w", err)
	}
	defer rows.Close()
	var out []EffectCount
	for rows.Next() {
		var c EffectCount
		if err := rows.Scan(&c.Effect, &c.TypeID, &c.TypeName, &c.Count); err != nil {
			return nil, fmt.Errorf("store: count side effects: %w", err)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: count side effects: %w", err)
	}
	return out, nil
}

// ListSideEffectTypes returns userID's own names ordered by key.
func ListSideEffectTypes(ctx context.Context, db *kitstore.DB, userID string) ([]SideEffectType, error) {
	rows, err := db.Reader().QueryContext(ctx, `SELECT id, name FROM side_effect_types WHERE user_id = ? ORDER BY name_key`, userID)
	if err != nil {
		return nil, fmt.Errorf("store: list side effect types: %w", err)
	}
	defer rows.Close()
	var out []SideEffectType
	for rows.Next() {
		var t SideEffectType
		if err := rows.Scan(&t.ID, &t.Name); err != nil {
			return nil, fmt.Errorf("store: list side effect types: %w", err)
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: list side effect types: %w", err)
	}
	return out, nil
}

// PutSideEffectTypes makes userID's own names exactly types in one transaction: an ID kept is renamed, an empty one
// added, every other removed. It writes nothing and returns sql.ErrNoRows for an id that is not userID's,
// ErrTypeTwice, ErrNameTaken, or ErrNameInUse for a removed name with entries.
func PutSideEffectTypes(ctx context.Context, db *kitstore.DB, userID string, types []SideEffectType, now time.Time) error {
	return inTx(ctx, db, "put side effect types", func(tx *sql.Tx) error {
		existing := map[string]bool{}
		rows, err := tx.QueryContext(ctx, `SELECT id FROM side_effect_types WHERE user_id = ?`, userID)
		if err != nil {
			return err
		}
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				_ = rows.Close()
				return err
			}
			existing[id] = true
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return err
		}
		if err := rows.Close(); err != nil {
			return err
		}
		kept := map[string]bool{}
		keys := map[string]bool{}
		for _, t := range types {
			if t.ID != "" {
				if !existing[t.ID] {
					return sql.ErrNoRows
				}
				if kept[t.ID] {
					return ErrTypeTwice
				}
				kept[t.ID] = true
			}
		}
		for _, t := range types {
			k := nameKey(t.Name)
			if keys[k] {
				return ErrNameTaken
			}
			keys[k] = true
		}
		var removed []string
		for id := range existing {
			if kept[id] {
				continue
			}
			var used bool
			if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM side_effects WHERE user_id = ? AND type_id = ?)`,
				userID, id).Scan(&used); err != nil {
				return err
			}
			if used {
				return ErrNameInUse
			}
			removed = append(removed, id)
		}
		for _, id := range removed {
			if _, err := tx.ExecContext(ctx, `DELETE FROM side_effect_types WHERE user_id = ? AND id = ?`, userID, id); err != nil {
				return err
			}
		}
		// Every kept key moves aside first, so a swap of two names never meets its own unique index.
		if _, err := tx.ExecContext(ctx, `UPDATE side_effect_types SET name_key = id WHERE user_id = ?`, userID); err != nil {
			return err
		}
		for _, t := range types {
			name := strings.TrimSpace(t.Name)
			if t.ID == "" {
				_, err = tx.ExecContext(ctx, `INSERT INTO side_effect_types (id, user_id, name, name_key, created_at, updated_at)
					VALUES (?, ?, ?, ?, ?, ?)`, newID(), userID, name, nameKey(name), now.Unix(), now.Unix())
			} else {
				_, err = tx.ExecContext(ctx, `UPDATE side_effect_types SET name = ?, name_key = ?, updated_at = ?
					WHERE user_id = ? AND id = ?`, name, nameKey(name), now.Unix(), userID, t.ID)
			}
			if err != nil {
				return err
			}
		}
		return nil
	})
}
