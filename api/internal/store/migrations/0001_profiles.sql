CREATE TABLE profiles (
	user_id      TEXT PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
	display_name TEXT NOT NULL,
	time_zone    TEXT NOT NULL,
	weight_unit  TEXT NOT NULL CHECK (weight_unit IN ('kg', 'lb', 'st_lb')),
	height_unit  TEXT NOT NULL CHECK (height_unit IN ('cm', 'ft_in')),
	water_unit   TEXT NOT NULL CHECK (water_unit IN ('ml', 'floz')),
	created_at   INTEGER NOT NULL,
	updated_at   INTEGER NOT NULL
) STRICT;
