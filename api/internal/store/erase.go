package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	kitstore "github.com/davcs86/homelab-tenant-kit/go/store"
)

// ErrEnabled refuses erasing the record of a person who is not disabled.
var ErrEnabled = errors.New("store: the person is enabled")

// EraseRecord deletes every row of userID's record in one transaction.
func EraseRecord(ctx context.Context, db *kitstore.DB, userID string) error {
	return eraseIf(ctx, db, userID, false)
}

// EraseRecordIfDisabled deletes userID's record unless the kit holds userID as an enabled user (ErrEnabled); an
// unknown id deletes nothing and succeeds.
func EraseRecordIfDisabled(ctx context.Context, db *kitstore.DB, userID string) error {
	return eraseIf(ctx, db, userID, true)
}

func eraseIf(ctx context.Context, db *kitstore.DB, userID string, onlyDisabled bool) (err error) {
	tx, err := db.Writer().BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: erase: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	if onlyDisabled {
		var disabled int
		switch err = tx.QueryRowContext(ctx, `SELECT disabled FROM users WHERE id = ?`, userID).Scan(&disabled); {
		case errors.Is(err, sql.ErrNoRows):
			err = nil
		case err != nil:
			return fmt.Errorf("store: erase: %w", err)
		case disabled == 0:
			return ErrEnabled
		}
	}
	for _, table := range RecordTables {
		if _, err = tx.ExecContext(ctx, `DELETE FROM `+table+` WHERE user_id = ?`, userID); err != nil {
			return fmt.Errorf("store: erase %s: %w", table, err)
		}
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("store: erase: %w", err)
	}
	return nil
}

// SSOIdentity reports whether userID holds the identity (issuer, subject), and whether it holds any identity other
// than a password; it reads the kit's identities table.
func SSOIdentity(ctx context.Context, db *kitstore.DB, userID, issuer, subject string) (linked, any bool, err error) {
	err = db.Reader().QueryRowContext(ctx, `SELECT
		EXISTS (SELECT 1 FROM identities WHERE user_id = ? AND issuer = ? AND subject = ? AND issuer <> 'local'),
		EXISTS (SELECT 1 FROM identities WHERE user_id = ? AND issuer <> 'local')`,
		userID, issuer, subject, userID).Scan(&linked, &any)
	if err != nil {
		return false, false, fmt.Errorf("store: identities: %w", err)
	}
	return linked, any, nil
}
