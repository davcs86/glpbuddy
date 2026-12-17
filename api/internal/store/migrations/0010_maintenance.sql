ALTER TABLE profiles ADD COLUMN maintenance_since TEXT CHECK (maintenance_since GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]');
ALTER TABLE profiles ADD COLUMN maintenance_centre_grams INTEGER CHECK (maintenance_centre_grams > 0);
ALTER TABLE profiles ADD COLUMN maintenance_centre_centi_pounds INTEGER CHECK (maintenance_centre_centi_pounds > 0);
ALTER TABLE profiles ADD COLUMN maintenance_half_grams INTEGER CHECK (maintenance_half_grams > 0);
ALTER TABLE profiles ADD COLUMN maintenance_half_centi_pounds INTEGER CHECK (maintenance_half_centi_pounds > 0);
ALTER TABLE profiles ADD COLUMN maintenance_centre_typed TEXT CHECK ((maintenance_centre_typed IS NULL OR maintenance_centre_typed IN ('kg', 'lb'))
	AND (maintenance_centre_typed IS NULL) = (maintenance_centre_grams IS NULL)
	AND (maintenance_centre_typed IS NULL) = (maintenance_centre_centi_pounds IS NULL)
	AND (maintenance_centre_typed IS NULL) = (maintenance_since IS NULL));
ALTER TABLE profiles ADD COLUMN maintenance_half_typed TEXT CHECK ((maintenance_half_typed IS NULL OR maintenance_half_typed IN ('kg', 'lb'))
	AND (maintenance_half_typed IS NULL) = (maintenance_half_grams IS NULL)
	AND (maintenance_half_typed IS NULL) = (maintenance_half_centi_pounds IS NULL)
	AND (maintenance_half_typed IS NULL) = (maintenance_since IS NULL));
ALTER TABLE profiles ADD COLUMN maintenance_offer_dismissed_at INTEGER;
