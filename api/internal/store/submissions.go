package store

import (
	"context"
	"database/sql"
	"errors"
)

// ErrAlreadySaved refuses a submission whose key is stored with other values.
var ErrAlreadySaved = errors.New("store: the submission is already saved with other values")

// submitted returns the id of userID's row of table stored with key, "" for none or without a key; ErrAlreadySaved
// when the condition same, whose parameters are args, does not hold for it.
func submitted(ctx context.Context, tx *sql.Tx, table, userID, key, same string, args ...any) (string, error) {
	if key == "" {
		return "", nil
	}
	var id string
	var equal bool
	err := tx.QueryRowContext(ctx, `SELECT id, `+same+` FROM `+table+` WHERE user_id = ? AND submission_key = ?`,
		append(args, userID, key)...).Scan(&id, &equal)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return "", nil
	case err != nil:
		return "", err
	case !equal:
		return "", ErrAlreadySaved
	}
	return id, nil
}

// submittedEffects returns the ids of userID's side effects stored with key, in the order of entries; nil for none or
// without a key, ErrAlreadySaved when they are not the same effects with the same values.
func submittedEffects(ctx context.Context, tx *sql.Tx, userID, key string, entries []SideEffect) ([]string, error) {
	if key == "" {
		return nil, nil
	}
	rows, err := tx.QueryContext(ctx, `SELECT id, occurred_at, coalesce(effect, ''), coalesce(type_id, ''),
		coalesce(severity, ''), coalesce(note, '') FROM side_effects WHERE user_id = ? AND submission_key = ?`, userID, key)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	stored := map[SideEffect]string{}
	for rows.Next() {
		var id string
		var e SideEffect
		if err := rows.Scan(&id, &e.OccurredAt, &e.Effect, &e.TypeID, &e.Severity, &e.Note); err != nil {
			return nil, err
		}
		stored[e] = id
	}
	if err := rows.Err(); err != nil || len(stored) == 0 {
		return nil, err
	}
	if len(stored) != len(entries) {
		return nil, ErrAlreadySaved
	}
	ids := make([]string, 0, len(entries))
	for _, e := range entries {
		e.Source = ""
		id, ok := stored[e]
		if !ok {
			return nil, ErrAlreadySaved
		}
		ids = append(ids, id)
	}
	return ids, nil
}
