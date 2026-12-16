CREATE TABLE reminder_deliveries (
	id              TEXT PRIMARY KEY,
	user_id         TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
	occurrence_id   TEXT NOT NULL REFERENCES occurrences (id) ON DELETE CASCADE,
	due_at          INTEGER NOT NULL,
	which           INTEGER NOT NULL CHECK (which IN (1, 2)),
	remind_at       INTEGER NOT NULL,
	channel         TEXT NOT NULL CHECK (channel IN ('push', 'ntfy')),
	target_id       TEXT NOT NULL,
	state           TEXT NOT NULL CHECK (state IN ('pending', 'sending', 'sent', 'gone', 'failed', 'expired',
		'unconfirmed', 'cancelled')),
	attempts        INTEGER NOT NULL DEFAULT 0,
	next_attempt_at INTEGER NOT NULL,
	settled_at      INTEGER,
	created_at      INTEGER NOT NULL,
	updated_at      INTEGER NOT NULL,
	UNIQUE (occurrence_id, due_at, which, channel, target_id)
) STRICT;
CREATE INDEX reminder_deliveries_next ON reminder_deliveries (state, next_attempt_at);
