CREATE TABLE medications (
	id                 TEXT PRIMARY KEY,
	user_id            TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
	catalog_id         TEXT,
	brand              TEXT,
	custom_name        TEXT,
	route              TEXT NOT NULL CHECK (route IN ('injection', 'oral')),
	unit               TEXT NOT NULL CHECK (unit IN ('mg', 'mcg', 'units', 'ml')),
	half_life_hours    REAL,
	time_to_peak_hours REAL,
	strength_minor     INTEGER CHECK (strength_minor > 0),
	colour_slot        INTEGER NOT NULL CHECK (colour_slot BETWEEN 0 AND 7),
	archived_at        INTEGER,
	created_at         INTEGER NOT NULL,
	updated_at         INTEGER NOT NULL,
	CHECK ((catalog_id IS NULL) <> (custom_name IS NULL)),
	CHECK ((half_life_hours IS NULL) = (time_to_peak_hours IS NULL)),
	UNIQUE (id, user_id)
) STRICT;
CREATE INDEX medications_user ON medications (user_id, created_at);

CREATE TABLE doses (
	id            TEXT PRIMARY KEY,
	user_id       TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
	medication_id TEXT NOT NULL,
	taken_at      INTEGER NOT NULL,
	amount_minor  INTEGER NOT NULL CHECK (amount_minor > 0),
	site          TEXT CHECK (site IN ('abdomen_upper_left', 'abdomen_upper_right', 'abdomen_lower_left',
		'abdomen_lower_right', 'thigh_left', 'thigh_right', 'arm_left_back', 'arm_right_back')),
	note          TEXT,
	created_at    INTEGER NOT NULL,
	updated_at    INTEGER NOT NULL,
	FOREIGN KEY (medication_id, user_id) REFERENCES medications (id, user_id) ON DELETE RESTRICT
) STRICT;
CREATE INDEX doses_user_taken ON doses (user_id, taken_at);
CREATE INDEX doses_medication ON doses (medication_id, user_id);

CREATE TABLE site_settings (
	user_id    TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
	site       TEXT NOT NULL CHECK (site IN ('abdomen_upper_left', 'abdomen_upper_right', 'abdomen_lower_left',
		'abdomen_lower_right', 'thigh_left', 'thigh_right', 'arm_left_back', 'arm_right_back')),
	enabled    INTEGER NOT NULL CHECK (enabled IN (0, 1)),
	created_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL,
	PRIMARY KEY (user_id, site)
) STRICT;
