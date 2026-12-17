package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	kitstore "github.com/davcs86/homelab-tenant-kit/go/store"
)

// Profile is a person's settings; units are the stored names (kg, lb, st_lb; cm, ft_in; ml, floz). A height and a
// goal are stored both ways with the unit typed (cm or in; kg or lb), and are absent when their typed unit is "". A
// daily target is absent at 0; the water target is stored both ways with its typed unit (ml or floz), "" for none.
type Profile struct {
	DisplayName       string
	TimeZone          string
	WeightUnit        string
	HeightUnit        string
	WaterUnit         string
	HeightMM          int64
	HeightCentiInches int64
	HeightTyped       string
	GoalGrams         int64
	GoalCentiPounds   int64
	GoalTyped         string

	ProteinTargetGrams, CaloriesTargetKcal, WaterTargetML, WaterTargetCentiFloz int64
	WaterTargetTyped                                                            string

	// Maintenance mode: the local day it was turned on, and the band as typed, both ways with each typed unit (kg or
	// lb); all absent ("" or 0) while off. OfferDismissedAt is the instant the offer was dismissed, 0 for never.
	MaintenanceSince                       string
	BandCentreGrams, BandCentreCentiPounds int64
	BandCentreTyped                        string
	BandHalfGrams, BandHalfCentiPounds     int64
	BandHalfTyped                          string
	OfferDismissedAt                       int64
}

// GetProfile returns userID's profile, or sql.ErrNoRows.
func GetProfile(ctx context.Context, db *kitstore.DB, userID string) (Profile, error) {
	return Live(db).GetProfile(ctx, userID)
}

// GetProfile returns userID's profile, or sql.ErrNoRows.
func (rs Reads) GetProfile(ctx context.Context, userID string) (Profile, error) {
	var p Profile
	err := rs.q.QueryRowContext(ctx, `SELECT display_name, time_zone, weight_unit, height_unit, water_unit,
		coalesce(height_mm, 0), coalesce(height_centi_inches, 0), coalesce(height_typed, ''), coalesce(goal_grams, 0),
		coalesce(goal_centi_pounds, 0), coalesce(goal_typed, ''), coalesce(protein_target_g, 0),
		coalesce(calories_target_kcal, 0), coalesce(water_target_ml, 0), coalesce(water_target_centi_floz, 0),
		coalesce(water_target_typed, ''), coalesce(maintenance_since, ''), coalesce(maintenance_centre_grams, 0),
		coalesce(maintenance_centre_centi_pounds, 0), coalesce(maintenance_centre_typed, ''),
		coalesce(maintenance_half_grams, 0), coalesce(maintenance_half_centi_pounds, 0), coalesce(maintenance_half_typed, ''),
		coalesce(maintenance_offer_dismissed_at, 0) FROM profiles WHERE user_id = ?`, userID).Scan(
		&p.DisplayName, &p.TimeZone, &p.WeightUnit, &p.HeightUnit, &p.WaterUnit, &p.HeightMM, &p.HeightCentiInches,
		&p.HeightTyped, &p.GoalGrams, &p.GoalCentiPounds, &p.GoalTyped, &p.ProteinTargetGrams, &p.CaloriesTargetKcal,
		&p.WaterTargetML, &p.WaterTargetCentiFloz, &p.WaterTargetTyped, &p.MaintenanceSince, &p.BandCentreGrams,
		&p.BandCentreCentiPounds, &p.BandCentreTyped, &p.BandHalfGrams, &p.BandHalfCentiPounds, &p.BandHalfTyped,
		&p.OfferDismissedAt)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Profile{}, fmt.Errorf("store: get profile: %w", err)
	}
	return p, err
}

// CreateProfile writes userID's profile, or returns ErrExists.
func CreateProfile(ctx context.Context, db *kitstore.DB, userID string, p Profile) error {
	now := time.Now().Unix()
	res, err := db.Writer().ExecContext(ctx, `INSERT INTO profiles (user_id, display_name, time_zone, weight_unit,
		height_unit, water_unit, height_mm, height_centi_inches, height_typed, goal_grams, goal_centi_pounds, goal_typed,
		protein_target_g, calories_target_kcal, water_target_ml, water_target_centi_floz, water_target_typed,
		maintenance_since, maintenance_centre_grams, maintenance_centre_centi_pounds, maintenance_centre_typed,
		maintenance_half_grams, maintenance_half_centi_pounds, maintenance_half_typed, maintenance_offer_dismissed_at,
		created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (user_id) DO NOTHING`,
		userID, p.DisplayName, p.TimeZone, p.WeightUnit, p.HeightUnit, p.WaterUnit, positive(p.HeightMM),
		positive(p.HeightCentiInches), nullable(p.HeightTyped), positive(p.GoalGrams), positive(p.GoalCentiPounds),
		nullable(p.GoalTyped), positive(p.ProteinTargetGrams), positive(p.CaloriesTargetKcal), positive(p.WaterTargetML),
		positive(p.WaterTargetCentiFloz), nullable(p.WaterTargetTyped), nullable(p.MaintenanceSince),
		positive(p.BandCentreGrams), positive(p.BandCentreCentiPounds), nullable(p.BandCentreTyped), positive(p.BandHalfGrams),
		positive(p.BandHalfCentiPounds), nullable(p.BandHalfTyped), positive(p.OfferDismissedAt), now, now)
	if err != nil {
		return fmt.Errorf("store: create profile: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("store: create profile: %w", err)
	} else if n == 0 {
		return ErrExists
	}
	return nil
}

// UpdateProfile replaces userID's profile settings, or returns sql.ErrNoRows. Pending occurrences are derived again
// in the same transaction, at the same clock time in a new time zone (design spec 6.1).
func UpdateProfile(ctx context.Context, db *kitstore.DB, userID string, p Profile, now time.Time) error {
	return inTx(ctx, db, "update profile", func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE profiles SET display_name = ?, time_zone = ?, weight_unit = ?,
			height_unit = ?, water_unit = ?, height_mm = ?, height_centi_inches = ?, height_typed = ?, goal_grams = ?,
			goal_centi_pounds = ?, goal_typed = ?, protein_target_g = ?, calories_target_kcal = ?, water_target_ml = ?,
			water_target_centi_floz = ?, water_target_typed = ?,
			maintenance_since = CASE WHEN ? = '' THEN NULL ELSE coalesce(maintenance_since, ?) END,
			maintenance_centre_grams = ?, maintenance_centre_centi_pounds = ?, maintenance_centre_typed = ?,
			maintenance_half_grams = ?, maintenance_half_centi_pounds = ?, maintenance_half_typed = ?,
			maintenance_offer_dismissed_at = CASE WHEN ? = 0 THEN NULL ELSE coalesce(maintenance_offer_dismissed_at, ?) END,
			updated_at = ? WHERE user_id = ?`,
			p.DisplayName, p.TimeZone, p.WeightUnit, p.HeightUnit, p.WaterUnit, positive(p.HeightMM),
			positive(p.HeightCentiInches), nullable(p.HeightTyped), positive(p.GoalGrams), positive(p.GoalCentiPounds),
			nullable(p.GoalTyped), positive(p.ProteinTargetGrams), positive(p.CaloriesTargetKcal), positive(p.WaterTargetML),
			positive(p.WaterTargetCentiFloz), nullable(p.WaterTargetTyped), p.MaintenanceSince, p.MaintenanceSince,
			positive(p.BandCentreGrams), positive(p.BandCentreCentiPounds), nullable(p.BandCentreTyped),
			positive(p.BandHalfGrams), positive(p.BandHalfCentiPounds), nullable(p.BandHalfTyped), p.OfferDismissedAt,
			p.OfferDismissedAt, now.Unix(), userID)
		if err := affectedOne(res, err, "update profile"); err != nil {
			return err
		}
		return syncAll(ctx, tx, userID, now)
	})
}
