package store

import (
	"context"
	"database/sql"
	"fmt"

	kitstore "github.com/davcs86/homelab-tenant-kit/go/store"
)

// Reads reads the database as it is now (Live) or inside one read transaction (BeginRead), where every read agrees.
type Reads struct{ q querier }

// Live reads db as it is at each call.
func Live(db *kitstore.DB) Reads { return Reads{q: db.Reader()} }

// BeginRead starts one read-only transaction; end rolls it back.
func BeginRead(ctx context.Context, db *kitstore.DB) (r Reads, end func(), err error) {
	tx, err := db.Reader().BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return Reads{}, nil, fmt.Errorf("store: begin read: %w", err)
	}
	return Reads{q: tx}, func() { _ = tx.Rollback() }, nil
}
