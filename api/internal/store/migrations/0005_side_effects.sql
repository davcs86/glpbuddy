CREATE TABLE side_effect_types (
	id         TEXT PRIMARY KEY,
	user_id    TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
	name       TEXT NOT NULL CHECK (length(name) BETWEEN 1 AND 40),
	name_key   TEXT NOT NULL,
	created_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL,
	UNIQUE (user_id, name_key),
	UNIQUE (id, user_id)
) STRICT;

CREATE TABLE side_effects (
	id          TEXT PRIMARY KEY,
	user_id     TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
	occurred_at INTEGER NOT NULL,
	effect      TEXT CHECK (effect IN ('nausea', 'vomiting', 'diarrhoea', 'constipation', 'heartburn_or_reflux',
		'stomach_pain', 'bloating', 'burping', 'reduced_appetite', 'fatigue', 'headache', 'dizziness',
		'injection_site_reaction', 'hair_thinning')),
	type_id     TEXT,
	severity    TEXT CHECK (severity IN ('mild', 'moderate', 'severe')),
	note        TEXT,
	created_at  INTEGER NOT NULL,
	updated_at  INTEGER NOT NULL,
	CHECK ((effect IS NULL) <> (type_id IS NULL)),
	FOREIGN KEY (type_id, user_id) REFERENCES side_effect_types (id, user_id) ON DELETE RESTRICT
) STRICT;
CREATE INDEX side_effects_user_occurred ON side_effects (user_id, occurred_at);
CREATE INDEX side_effects_type ON side_effects (type_id, user_id);
