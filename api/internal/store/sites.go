package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	kitstore "github.com/davcs86/homelab-tenant-kit/go/store"
)

// SiteUse is how often a site took an injection, and when last.
type SiteUse struct {
	LastUsed  int64
	TimesUsed int32
}

// SiteUses returns, per site name, userID's injections there; a site never used is absent.
func SiteUses(ctx context.Context, db *kitstore.DB, userID string) (map[string]SiteUse, error) {
	return Live(db).SiteUses(ctx, userID)
}

// SiteUses returns, per site name, userID's injections there; a site never used is absent.
func (rs Reads) SiteUses(ctx context.Context, userID string) (map[string]SiteUse, error) {
	rows, err := rs.q.QueryContext(ctx, `SELECT site, max(taken_at), count(*) FROM doses
		WHERE user_id = ? AND site IS NOT NULL GROUP BY site`, userID)
	if err != nil {
		return nil, fmt.Errorf("store: site uses: %w", err)
	}
	defer rows.Close()
	out := map[string]SiteUse{}
	for rows.Next() {
		var site string
		var u SiteUse
		if err := rows.Scan(&site, &u.LastUsed, &u.TimesUsed); err != nil {
			return nil, fmt.Errorf("store: site uses: %w", err)
		}
		out[site] = u
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: site uses: %w", err)
	}
	return out, nil
}

// DisabledSites returns the site names userID switched off; a site without a row is on.
func DisabledSites(ctx context.Context, db *kitstore.DB, userID string) (map[string]bool, error) {
	return Live(db).DisabledSites(ctx, userID)
}

// DisabledSites returns the site names userID switched off; a site without a row is on.
func (rs Reads) DisabledSites(ctx context.Context, userID string) (map[string]bool, error) {
	rows, err := rs.q.QueryContext(ctx, `SELECT site FROM site_settings WHERE user_id = ? AND enabled = 0`, userID)
	if err != nil {
		return nil, fmt.Errorf("store: site settings: %w", err)
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var site string
		if err := rows.Scan(&site); err != nil {
			return nil, fmt.Errorf("store: site settings: %w", err)
		}
		out[site] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: site settings: %w", err)
	}
	return out, nil
}

// PutSiteSettings writes one row per site of all for userID: on when enabled holds it.
func PutSiteSettings(ctx context.Context, db *kitstore.DB, userID string, all []string, enabled map[string]bool) error {
	return inTx(ctx, db, "put site settings", func(tx *sql.Tx) error {
		now := time.Now().Unix()
		for _, site := range all {
			if _, err := tx.ExecContext(ctx, `INSERT INTO site_settings (user_id, site, enabled, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?) ON CONFLICT (user_id, site) DO UPDATE SET enabled = excluded.enabled,
				updated_at = excluded.updated_at`, userID, site, enabled[site], now, now); err != nil {
				return err
			}
		}
		return nil
	})
}
