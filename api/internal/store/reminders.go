package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	kitstore "github.com/davcs86/homelab-tenant-kit/go/store"

	"github.com/davcs86/glpbuddy/api/internal/constants"
)

// The channel column's values; an ntfy delivery's target_id is ChannelNtfy, a person having one topic.
const (
	ChannelPush = "push"
	ChannelNtfy = "ntfy"
)

// Delivery is one claimed send of a reminder (Which 1 or 2) to one target.
type Delivery struct {
	ID, UserID, OccurrenceID, Channel, TargetID string
	Which, Attempts                             int
	RemindAt                                    int64
}

// Target is where a delivery goes: Endpoint, P256dh and Auth for push, Topic for ntfy. It is never logged.
type Target struct{ Endpoint, P256dh, Auth, Topic string }

var errDeliveryState = errors.New("store: unknown delivery state")

var reminderWindow = int64(constants.ReminderWindow / time.Second)

// dueSQL selects (occurrence_id, schedule_id, user_id, due_at, which, remind_at) of the reminders of the occurrences
// matching filter (on o, its arguments given twice): pending, reminding, not paused, of an enabled person.
func dueSQL(filter string) string {
	from := ` FROM occurrences o JOIN schedules s ON s.id = o.schedule_id AND s.user_id = o.user_id
		JOIN users u ON u.id = o.user_id
		WHERE o.state = 'pending' AND s.remind = 1 AND s.paused = 0 AND u.disabled = 0 AND ` + filter
	return `SELECT o.id AS occurrence_id, o.schedule_id AS schedule_id, o.user_id AS user_id, o.due_at AS due_at,
		1 AS which, o.due_at AS remind_at` + from + ` UNION ALL SELECT o.id, o.schedule_id, o.user_id, o.due_at, 2,
		o.due_at + s.second_reminder_hours * 3600` + from +
		` AND s.second_reminder_hours IS NOT NULL`
}

// ScheduleOwners returns the enabled people holding a schedule.
func ScheduleOwners(ctx context.Context, db *kitstore.DB) ([]string, error) {
	rows, err := db.Reader().QueryContext(ctx, `SELECT DISTINCT s.user_id FROM schedules s JOIN users u ON u.id = s.user_id
		WHERE u.disabled = 0 ORDER BY s.user_id`)
	if err != nil {
		return nil, fmt.Errorf("store: schedule owners: %w", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("store: schedule owners: %w", err)
		}
		out = append(out, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: schedule owners: %w", err)
	}
	return out, nil
}

// OpenDue adds a pending delivery, due for an attempt at now, per reminder whose time is in (now - ReminderWindow,
// now] and per current target of each channel on; a cancelled one re-opens, any other is kept. It returns how many.
func OpenDue(ctx context.Context, db *kitstore.DB, now time.Time, push, ntfy bool) (int, error) {
	added := 0
	err := inTx(ctx, db, "open due reminders", func(tx *sql.Tx) error {
		added = 0
		type reminder struct {
			occurrence, schedule, user string
			due, remindAt              int64
			which                      int
		}
		ts := now.Unix()
		rows, err := tx.QueryContext(ctx, `SELECT occurrence_id, schedule_id, user_id, due_at, which, remind_at FROM (`+
			dueSQL("o.due_at <= ?")+`) WHERE remind_at <= ? AND remind_at > ? ORDER BY remind_at, occurrence_id, which`,
			ts, ts, ts, ts-reminderWindow)
		if err != nil {
			return err
		}
		var due []reminder
		for rows.Next() {
			var r reminder
			if err := rows.Scan(&r.occurrence, &r.schedule, &r.user, &r.due, &r.which, &r.remindAt); err != nil {
				rows.Close()
				return err
			}
			due = append(due, r)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		for _, r := range due {
			var targets [][2]string
			if push {
				ids, err := pushIDs(ctx, tx, r.user)
				if err != nil {
					return err
				}
				for _, id := range ids {
					targets = append(targets, [2]string{ChannelPush, id})
				}
			}
			if ntfy {
				var has bool
				err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM ntfy_topics WHERE user_id = ?)`, r.user).Scan(&has)
				if err != nil {
					return err
				}
				if has {
					targets = append(targets, [2]string{ChannelNtfy, ChannelNtfy})
				}
			}
			for _, tg := range targets {
				// A cancelled row never reached its target; any other is that reminder, sent or tried, for good.
				res, err := tx.ExecContext(ctx, `INSERT INTO reminder_deliveries (id, user_id, schedule_id, occurrence_id,
					due_at, which, remind_at, channel, target_id, state, attempts, next_attempt_at, created_at, updated_at)
					VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'pending', 0, ?, ?, ?)
					ON CONFLICT (schedule_id, due_at, which, channel, target_id) DO UPDATE SET state = 'pending',
					remind_at = excluded.remind_at, attempts = 0, next_attempt_at = excluded.next_attempt_at, settled_at = NULL,
					occurrence_id = excluded.occurrence_id, updated_at = excluded.updated_at
					WHERE reminder_deliveries.state = 'cancelled'`, newID(), r.user, r.schedule, r.occurrence, r.due, r.which,
					r.remindAt, tg[0], tg[1], ts, ts, ts)
				if err != nil {
					return err
				}
				n, err := res.RowsAffected()
				if err != nil {
					return err
				}
				added += int(n)
			}
		}
		return nil
	})
	return added, err
}

func pushIDs(ctx context.Context, tx *sql.Tx, userID string) ([]string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id FROM push_subscriptions WHERE user_id = ? ORDER BY created_at, id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// ExpireDeliveries settles every pending delivery whose window has passed, and returns how many: cancelled when it
// is no longer due, whose target is gone or whose channel is off (push, ntfy), else expired.
func ExpireDeliveries(ctx context.Context, db *kitstore.DB, now time.Time, push, ntfy bool) (int, error) {
	n := 0
	err := inTx(ctx, db, "expire deliveries", func(tx *sql.Tx) error {
		n = 0
		rows, err := tx.QueryContext(ctx, `SELECT id, user_id, coalesce(occurrence_id, ''), due_at, which, remind_at, channel,
			target_id, attempts FROM reminder_deliveries WHERE state = 'pending' AND remind_at <= ?`, now.Unix()-reminderWindow)
		if err != nil {
			return err
		}
		type past struct {
			d   Delivery
			due int64
		}
		var all []past
		for rows.Next() {
			var p past
			if err := rows.Scan(&p.d.ID, &p.d.UserID, &p.d.OccurrenceID, &p.due, &p.d.Which, &p.d.RemindAt, &p.d.Channel,
				&p.d.TargetID, &p.d.Attempts); err != nil {
				rows.Close()
				return err
			}
			all = append(all, p)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		for _, p := range all {
			var tg Target
			state, err := claimable(ctx, tx, p.d, p.due, now, push, ntfy, &tg)
			if err != nil {
				return err
			}
			if state == "sending" {
				state = "expired"
			}
			if _, err := tx.ExecContext(ctx, `UPDATE reminder_deliveries SET state = ?, settled_at = ?, updated_at = ?
				WHERE id = ?`, state, now.Unix(), now.Unix(), p.d.ID); err != nil {
				return err
			}
			n++
		}
		return nil
	})
	return n, err
}

// MarkUnconfirmed runs before the first claim: a delivery left sending may have been delivered, so it is never sent
// again. It returns how many.
func MarkUnconfirmed(ctx context.Context, db *kitstore.DB, now time.Time) (int, error) {
	n := 0
	err := inTx(ctx, db, "mark unconfirmed", func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE reminder_deliveries SET state = 'unconfirmed', settled_at = ?, updated_at = ?
			WHERE state = 'sending'`, now.Unix(), now.Unix())
		if err != nil {
			return err
		}
		affected, err := res.RowsAffected()
		n = int(affected)
		return err
	})
	return n, err
}

// ClaimDelivery moves the oldest pending delivery due for an attempt at now to sending, counting the attempt, and
// returns it with its target. One past its window becomes expired, and one no longer due, whose target is gone or
// whose channel is off (push, ntfy) becomes cancelled; the next is tried. ok is false when none is left.
func ClaimDelivery(ctx context.Context, db *kitstore.DB, now time.Time, push, ntfy bool) (d Delivery, tg Target, ok bool,
	err error) {
	err = inTx(ctx, db, "claim delivery", func(tx *sql.Tx) error {
		for {
			d, tg, ok = Delivery{}, Target{}, false
			var due int64
			err := tx.QueryRowContext(ctx, `SELECT id, user_id, coalesce(occurrence_id, ''), due_at, which, remind_at,
				channel, target_id, attempts FROM reminder_deliveries WHERE state = 'pending' AND next_attempt_at <= ?
				ORDER BY next_attempt_at, id LIMIT 1`, now.Unix()).Scan(&d.ID, &d.UserID, &d.OccurrenceID, &due, &d.Which,
				&d.RemindAt, &d.Channel, &d.TargetID, &d.Attempts)
			if errors.Is(err, sql.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			state, err := claimable(ctx, tx, d, due, now, push, ntfy, &tg)
			if err != nil {
				return err
			}
			if state == "sending" {
				if _, err := tx.ExecContext(ctx, `UPDATE reminder_deliveries SET state = 'sending', attempts = attempts + 1,
					updated_at = ? WHERE id = ?`, now.Unix(), d.ID); err != nil {
					return err
				}
				d.Attempts++
				ok = true
				return nil
			}
			if _, err := tx.ExecContext(ctx, `UPDATE reminder_deliveries SET state = ?, settled_at = ?, updated_at = ?
				WHERE id = ?`, state, now.Unix(), now.Unix(), d.ID); err != nil {
				return err
			}
		}
	})
	if err != nil || !ok {
		return Delivery{}, Target{}, false, err
	}
	return d, tg, true, nil
}

// claimable is the state d moves to at a claim: cancelled when no longer due, else expired past its window, else
// sending (filling tg).
func claimable(ctx context.Context, tx *sql.Tx, d Delivery, due int64, now time.Time, push, ntfy bool,
	tg *Target) (string, error) {
	if (d.Channel == ChannelPush && !push) || (d.Channel == ChannelNtfy && !ntfy) {
		return "cancelled", nil
	}
	if d.OccurrenceID == "" {
		return "cancelled", nil
	}
	var still bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM (`+dueSQL("o.id = ? AND o.user_id = ?")+`)
		WHERE due_at = ? AND which = ? AND remind_at = ?)`, d.OccurrenceID, d.UserID, d.OccurrenceID, d.UserID, due, d.Which,
		d.RemindAt).Scan(&still); err != nil {
		return "", err
	}
	if !still {
		return "cancelled", nil
	}
	var err error
	switch d.Channel {
	case ChannelPush:
		err = tx.QueryRowContext(ctx, `SELECT endpoint, p256dh, auth FROM push_subscriptions WHERE user_id = ? AND id = ?`,
			d.UserID, d.TargetID).Scan(&tg.Endpoint, &tg.P256dh, &tg.Auth)
	case ChannelNtfy:
		err = tx.QueryRowContext(ctx, `SELECT topic FROM ntfy_topics WHERE user_id = ?`, d.UserID).Scan(&tg.Topic)
	default:
		return "cancelled", nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return "cancelled", nil
	}
	if err != nil {
		return "", err
	}
	if now.Unix() >= d.RemindAt+reminderWindow {
		return "expired", nil
	}
	return "sending", nil
}

// SettleDelivery stores a sending delivery's outcome: sent, gone (deleting its push subscription), failed, expired,
// or pending again with its next attempt at nextAttemptAt. sql.ErrNoRows when the delivery is not sending.
func SettleDelivery(ctx context.Context, db *kitstore.DB, id, state string, nextAttemptAt int64, now time.Time) error {
	return inTx(ctx, db, "settle delivery", func(tx *sql.Tx) error {
		var res sql.Result
		var err error
		switch state {
		case "pending":
			res, err = tx.ExecContext(ctx, `UPDATE reminder_deliveries SET state = 'pending', next_attempt_at = ?, updated_at = ?
				WHERE id = ? AND state = 'sending'`, nextAttemptAt, now.Unix(), id)
		case "sent", "failed", "expired":
			res, err = tx.ExecContext(ctx, `UPDATE reminder_deliveries SET state = ?, settled_at = ?, updated_at = ?
				WHERE id = ? AND state = 'sending'`, state, now.Unix(), now.Unix(), id)
		case "gone":
			var channel, target, user string
			err = tx.QueryRowContext(ctx, `UPDATE reminder_deliveries SET state = 'gone', settled_at = ?, updated_at = ?
				WHERE id = ? AND state = 'sending' RETURNING channel, target_id, user_id`, now.Unix(), now.Unix(), id).
				Scan(&channel, &target, &user)
			if err != nil || channel != ChannelPush {
				return err
			}
			_, err = tx.ExecContext(ctx, `DELETE FROM push_subscriptions WHERE user_id = ? AND id = ?`, user, target)
			return err
		default:
			return errDeliveryState
		}
		return affectedOne(res, err, "settle delivery")
	})
}

// DeliveryHealthy is false while a delivery is pending or sending ReminderUnsentStale or more after its reminder
// time, or one ended failed or expired within the last ReminderUnsentStale.
func DeliveryHealthy(ctx context.Context, db *kitstore.DB, now time.Time) (bool, error) {
	stale := now.Add(-constants.ReminderUnsentStale).Unix()
	var bad bool
	if err := db.Reader().QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM reminder_deliveries
		WHERE (state IN ('pending', 'sending') AND remind_at <= ?) OR (state IN ('failed', 'expired') AND settled_at >= ?))`,
		stale, stale).Scan(&bad); err != nil {
		return false, fmt.Errorf("store: delivery health: %w", err)
	}
	return !bad, nil
}
