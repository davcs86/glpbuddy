CREATE TABLE intakes (
	id         TEXT PRIMARY KEY,
	user_id    TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
	at         INTEGER NOT NULL,
	kind       TEXT NOT NULL CHECK (kind IN ('protein', 'calories', 'water')),
	amount     INTEGER NOT NULL CHECK (amount > 0),
	centi_floz INTEGER CHECK (centi_floz > 0),
	typed_unit TEXT CHECK (typed_unit IN ('ml', 'floz')),
	note       TEXT,
	created_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL,
	CHECK ((kind = 'water') = (centi_floz IS NOT NULL) AND (kind = 'water') = (typed_unit IS NOT NULL))
) STRICT;
CREATE INDEX intakes_user_at ON intakes (user_id, at);

ALTER TABLE profiles ADD COLUMN protein_target_g INTEGER CHECK (protein_target_g > 0);
ALTER TABLE profiles ADD COLUMN calories_target_kcal INTEGER CHECK (calories_target_kcal > 0);
ALTER TABLE profiles ADD COLUMN water_target_ml INTEGER CHECK (water_target_ml > 0);
ALTER TABLE profiles ADD COLUMN water_target_centi_floz INTEGER CHECK (water_target_centi_floz > 0);
ALTER TABLE profiles ADD COLUMN water_target_typed TEXT CHECK ((water_target_typed IS NULL OR water_target_typed IN ('ml', 'floz'))
	AND (water_target_typed IS NULL) = (water_target_ml IS NULL) AND (water_target_typed IS NULL) = (water_target_centi_floz IS NULL));
