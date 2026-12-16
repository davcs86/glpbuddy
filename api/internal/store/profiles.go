package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	kitstore "github.com/davcs86/homelab-tenant-kit/go/store"
)

// Profile is a person's settings; units are the stored names (kg, lb, st_lb; cm, ft_in; ml, floz).
type Profile struct {
	DisplayName string
	TimeZone    string
	WeightUnit  string
	HeightUnit  string
	WaterUnit   string
}

// GetProfile returns userID's profile, or sql.ErrNoRows.
func GetProfile(ctx context.Context, db *kitstore.DB, userID string) (Profile, error) {
	var p Profile
	err := db.Reader().QueryRowContext(ctx, `SELECT display_name, time_zone, weight_unit, height_unit, water_unit
		FROM profiles WHERE user_id = ?`, userID).Scan(&p.DisplayName, &p.TimeZone, &p.WeightUnit, &p.HeightUnit, &p.WaterUnit)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Profile{}, fmt.Errorf("store: get profile: %w", err)
	}
	return p, err
}

// CreateProfile writes userID's profile, or returns ErrExists.
func CreateProfile(ctx context.Context, db *kitstore.DB, userID string, p Profile) error {
	now := time.Now().Unix()
	res, err := db.Writer().ExecContext(ctx, `INSERT INTO profiles (user_id, display_name, time_zone, weight_unit,
		height_unit, water_unit, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT (user_id) DO NOTHING`,
		userID, p.DisplayName, p.TimeZone, p.WeightUnit, p.HeightUnit, p.WaterUnit, now, now)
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
			height_unit = ?, water_unit = ?, updated_at = ? WHERE user_id = ?`,
			p.DisplayName, p.TimeZone, p.WeightUnit, p.HeightUnit, p.WaterUnit, now.Unix(), userID)
		if err := affectedOne(res, err, "update profile"); err != nil {
			return err
		}
		return syncAll(ctx, tx, userID, now)
	})
}
