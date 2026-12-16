// Package store holds glpbuddy's queries, written for SQLite. Every function on a record takes the person's id first.
package store

import "errors"

// RecordTables are every tenant table holding user_id, in the order erasure deletes them.
var RecordTables = []string{"reminder_deliveries", "occurrences", "schedule_steps", "schedules", "side_effects",
	"side_effect_types", "intakes", "doses", "weights", "site_settings", "medications", "push_subscriptions", "ntfy_topics",
	"profiles"}

// ErrExists reports a row that must not exist yet.
var ErrExists = errors.New("store: already exists")
