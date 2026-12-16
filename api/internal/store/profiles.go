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
}

// GetProfile returns userID's profile, or sql.ErrNoRows.
func GetProfile(ctx context.Context, db *kitstore.DB, userID string) (Profile, error) {
	var p Profile
	err := db.Reader().QueryRowContext(ctx, `SELECT display_name, time_zone, weight_unit, height_unit, water_unit,
		coalesce(height_mm, 0), coalesce(height_centi_inches, 0), coalesce(height_typed, ''), coalesce(goal_grams, 0),
		coalesce(goal_centi_pounds, 0), coalesce(goal_typed, ''), coalesce(protein_target_g, 0),
		coalesce(calories_target_kcal, 0), coalesce(water_target_ml, 0), coalesce(water_target_centi_floz, 0),
		coalesce(water_target_typed, '') FROM profiles WHERE user_id = ?`, userID).Scan(
		&p.DisplayName, &p.TimeZone, &p.WeightUnit, &p.HeightUnit, &p.WaterUnit, &p.HeightMM, &p.HeightCentiInches,
		&p.HeightTyped, &p.GoalGrams, &p.GoalCentiPounds, &p.GoalTyped, &p.ProteinTargetGrams, &p.CaloriesTargetKcal,
		&p.WaterTargetML, &p.WaterTargetCentiFloz, &p.WaterTargetTyped)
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
		protein_target_g, calories_target_kcal, water_target_ml, water_target_centi_floz, water_target_typed, created_at,
		updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT (user_id) DO NOTHING`,
		userID, p.DisplayName, p.TimeZone, p.WeightUnit, p.HeightUnit, p.WaterUnit, positive(p.HeightMM),
		positive(p.HeightCentiInches), nullable(p.HeightTyped), positive(p.GoalGrams), positive(p.GoalCentiPounds),
		nullable(p.GoalTyped), positive(p.ProteinTargetGrams), positive(p.CaloriesTargetKcal), positive(p.WaterTargetML),
		positive(p.WaterTargetCentiFloz), nullable(p.WaterTargetTyped), now, now)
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
			water_target_centi_floz = ?, water_target_typed = ?, updated_at = ? WHERE user_id = ?`,
			p.DisplayName, p.TimeZone, p.WeightUnit, p.HeightUnit, p.WaterUnit, positive(p.HeightMM),
			positive(p.HeightCentiInches), nullable(p.HeightTyped), positive(p.GoalGrams), positive(p.GoalCentiPounds),
			nullable(p.GoalTyped), positive(p.ProteinTargetGrams), positive(p.CaloriesTargetKcal), positive(p.WaterTargetML),
			positive(p.WaterTargetCentiFloz), nullable(p.WaterTargetTyped), now.Unix(), userID)
		if err := affectedOne(res, err, "update profile"); err != nil {
			return err
		}
		return syncAll(ctx, tx, userID, now)
	})
}
