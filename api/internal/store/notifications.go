package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	kitstore "github.com/davcs86/homelab-tenant-kit/go/store"
)

// ErrTooManyDevices refuses a new push device beyond the cap.
var ErrTooManyDevices = errors.New("store: too many push devices")

// PushDevice is one browser subscription of a person; Endpoint, P256dh and Auth never leave the API's own settings.
type PushDevice struct {
	ID, Label, Endpoint, P256dh, Auth string
	CreatedAt                         int64
}

// PutPushDevice stores d for userID: the row of the same endpoint is updated (keys and label, same id and
// CreatedAt), else a new one is added unless userID holds max devices (ErrTooManyDevices).
func PutPushDevice(ctx context.Context, db *kitstore.DB, userID string, d PushDevice, max int, now time.Time) (PushDevice, error) {
	var out PushDevice
	err := inTx(ctx, db, "put push device", func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE push_subscriptions SET label = ?, p256dh = ?, auth = ?, updated_at = ?
			WHERE user_id = ? AND endpoint = ?`, d.Label, d.P256dh, d.Auth, now.Unix(), userID, d.Endpoint)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil {
			return err
		} else if n == 0 {
			var held int
			if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM push_subscriptions WHERE user_id = ?`, userID).Scan(&held); err != nil {
				return err
			}
			if held >= max {
				return ErrTooManyDevices
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO push_subscriptions (id, user_id, label, endpoint, p256dh, auth,
				created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, newID(), userID, d.Label, d.Endpoint, d.P256dh,
				d.Auth, now.Unix(), now.Unix()); err != nil {
				return err
			}
		}
		return tx.QueryRowContext(ctx, `SELECT id, label, endpoint, p256dh, auth, created_at FROM push_subscriptions
			WHERE user_id = ? AND endpoint = ?`, userID, d.Endpoint).
			Scan(&out.ID, &out.Label, &out.Endpoint, &out.P256dh, &out.Auth, &out.CreatedAt)
	})
	return out, err
}

// ListPushDevices returns userID's devices, oldest first.
func ListPushDevices(ctx context.Context, db *kitstore.DB, userID string) ([]PushDevice, error) {
	rows, err := db.Reader().QueryContext(ctx, `SELECT id, label, endpoint, p256dh, auth, created_at FROM push_subscriptions
		WHERE user_id = ? ORDER BY created_at, id`, userID)
	if err != nil {
		return nil, fmt.Errorf("store: list push devices: %w", err)
	}
	defer rows.Close()
	var out []PushDevice
	for rows.Next() {
		var d PushDevice
		if err := rows.Scan(&d.ID, &d.Label, &d.Endpoint, &d.P256dh, &d.Auth, &d.CreatedAt); err != nil {
			return nil, fmt.Errorf("store: list push devices: %w", err)
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: list push devices: %w", err)
	}
	return out, nil
}

// DeletePushDevice deletes userID's device id, or returns sql.ErrNoRows.
func DeletePushDevice(ctx context.Context, db *kitstore.DB, userID, id string) error {
	return inTx(ctx, db, "delete push device", func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM push_subscriptions WHERE user_id = ? AND id = ?`, userID, id)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil {
			return err
		} else if n == 0 {
			return sql.ErrNoRows
		}
		return nil
	})
}

// NtfyTopic returns userID's topic, or "" for none.
func NtfyTopic(ctx context.Context, db *kitstore.DB, userID string) (string, error) {
	var topic string
	err := db.Reader().QueryRowContext(ctx, `SELECT topic FROM ntfy_topics WHERE user_id = ?`, userID).Scan(&topic)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("store: ntfy topic: %w", err)
	}
	return topic, nil
}

// PutNtfyTopic sets userID's topic, replacing any.
func PutNtfyTopic(ctx context.Context, db *kitstore.DB, userID, topic string, now time.Time) error {
	return inTx(ctx, db, "put ntfy topic", func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO ntfy_topics (user_id, topic, created_at, updated_at) VALUES (?, ?, ?, ?)
			ON CONFLICT (user_id) DO UPDATE SET topic = excluded.topic, updated_at = excluded.updated_at`,
			userID, topic, now.Unix(), now.Unix())
		return err
	})
}

// DeleteNtfyTopic deletes userID's topic, if any.
func DeleteNtfyTopic(ctx context.Context, db *kitstore.DB, userID string) error {
	return inTx(ctx, db, "delete ntfy topic", func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM ntfy_topics WHERE user_id = ?`, userID)
		return err
	})
}

// RemoveNotifications deletes userID's devices and topic through tx; safe to run twice.
func RemoveNotifications(ctx context.Context, tx *sql.Tx, userID string) error {
	for _, table := range []string{"push_subscriptions", "ntfy_topics"} {
		if _, err := tx.ExecContext(ctx, `DELETE FROM `+table+` WHERE user_id = ?`, userID); err != nil {
			return fmt.Errorf("store: remove %s: %w", table, err)
		}
	}
	return nil
}
