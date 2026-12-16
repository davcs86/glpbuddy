CREATE TABLE weights (
	id           TEXT PRIMARY KEY,
	user_id      TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
	measured_at  INTEGER NOT NULL,
	grams        INTEGER NOT NULL CHECK (grams > 0),
	centi_pounds INTEGER NOT NULL CHECK (centi_pounds > 0),
	typed_unit   TEXT NOT NULL CHECK (typed_unit IN ('kg', 'lb')),
	note         TEXT,
	created_at   INTEGER NOT NULL,
	updated_at   INTEGER NOT NULL
) STRICT;
CREATE INDEX weights_user_measured ON weights (user_id, measured_at);

ALTER TABLE profiles ADD COLUMN height_mm INTEGER CHECK (height_mm > 0);
ALTER TABLE profiles ADD COLUMN height_centi_inches INTEGER CHECK (height_centi_inches > 0);
ALTER TABLE profiles ADD COLUMN height_typed TEXT CHECK ((height_typed IS NULL OR height_typed IN ('cm', 'in'))
	AND (height_typed IS NULL) = (height_mm IS NULL) AND (height_typed IS NULL) = (height_centi_inches IS NULL));
ALTER TABLE profiles ADD COLUMN goal_grams INTEGER CHECK (goal_grams > 0);
ALTER TABLE profiles ADD COLUMN goal_centi_pounds INTEGER CHECK (goal_centi_pounds > 0);
ALTER TABLE profiles ADD COLUMN goal_typed TEXT CHECK ((goal_typed IS NULL OR goal_typed IN ('kg', 'lb'))
	AND (goal_typed IS NULL) = (goal_grams IS NULL) AND (goal_typed IS NULL) = (goal_centi_pounds IS NULL));
