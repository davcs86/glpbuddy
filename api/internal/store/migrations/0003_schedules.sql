CREATE TABLE schedules (
	id                    TEXT PRIMARY KEY,
	user_id               TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
	medication_id         TEXT NOT NULL UNIQUE,
	interval_days         INTEGER NOT NULL CHECK (interval_days BETWEEN 1 AND 60),
	anchor_on             TEXT NOT NULL,
	clock_minutes         INTEGER NOT NULL CHECK (clock_minutes BETWEEN 0 AND 1439),
	from_on               TEXT,
	paused                INTEGER NOT NULL CHECK (paused IN (0, 1)),
	remind                INTEGER NOT NULL CHECK (remind IN (0, 1)),
	second_reminder_hours INTEGER CHECK (second_reminder_hours BETWEEN 1 AND 48),
	position_step         INTEGER NOT NULL CHECK (position_step >= 1),
	position_taken        INTEGER NOT NULL CHECK (position_taken >= 0),
	position_base         INTEGER NOT NULL CHECK (position_base >= 0),
	created_at            INTEGER NOT NULL,
	updated_at            INTEGER NOT NULL,
	UNIQUE (id, user_id),
	FOREIGN KEY (medication_id, user_id) REFERENCES medications (id, user_id) ON DELETE CASCADE
) STRICT;
CREATE INDEX schedules_user ON schedules (user_id);

CREATE TABLE schedule_steps (
	user_id      TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
	schedule_id  TEXT NOT NULL,
	seq          INTEGER NOT NULL CHECK (seq >= 1),
	amount_minor INTEGER NOT NULL CHECK (amount_minor > 0),
	doses        INTEGER CHECK (doses >= 1),
	created_at   INTEGER NOT NULL,
	updated_at   INTEGER NOT NULL,
	PRIMARY KEY (schedule_id, seq),
	FOREIGN KEY (schedule_id, user_id) REFERENCES schedules (id, user_id) ON DELETE CASCADE
) STRICT;

CREATE UNIQUE INDEX doses_id_user ON doses (id, user_id);

CREATE TABLE occurrences (
	id                   TEXT PRIMARY KEY,
	user_id              TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
	schedule_id          TEXT NOT NULL,
	due_at               INTEGER NOT NULL,
	planned_amount_minor INTEGER NOT NULL CHECK (planned_amount_minor > 0),
	state                TEXT NOT NULL CHECK (state IN ('pending', 'done', 'skipped', 'expired')),
	dose_id              TEXT,
	created_at           INTEGER NOT NULL,
	updated_at           INTEGER NOT NULL,
	CHECK ((state = 'done') = (dose_id IS NOT NULL)),
	UNIQUE (schedule_id, due_at),
	FOREIGN KEY (schedule_id, user_id) REFERENCES schedules (id, user_id) ON DELETE CASCADE,
	FOREIGN KEY (dose_id, user_id) REFERENCES doses (id, user_id)
) STRICT;
CREATE UNIQUE INDEX occurrences_dose ON occurrences (dose_id) WHERE dose_id IS NOT NULL;
CREATE INDEX occurrences_user_due ON occurrences (user_id, due_at);

ALTER TABLE doses ADD COLUMN unlinked INTEGER NOT NULL DEFAULT 0 CHECK (unlinked IN (0, 1));
ALTER TABLE doses ADD COLUMN late_question TEXT CHECK (late_question IN ('pending', 'keep', 'count'));
ALTER TABLE doses ADD COLUMN late_until INTEGER;
