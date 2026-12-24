package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	kitstore "github.com/davcs86/homelab-tenant-kit/go/store"
)

// ExportTable is a record table the data export holds and its instant columns, written as RFC 3339 UTC.
type ExportTable struct {
	Name     string
	Instants []string
}

// ExportTables are the tables of the data export, in order.
var ExportTables = []ExportTable{
	{"profiles", []string{"maintenance_offer_dismissed_at", "created_at", "updated_at"}},
	{"medications", []string{"archived_at", "created_at", "updated_at"}},
	{"schedules", []string{"created_at", "updated_at"}},
	{"schedule_steps", []string{"created_at", "updated_at"}},
	{"occurrences", []string{"due_at", "created_at", "updated_at"}},
	{"doses", []string{"taken_at", "late_until", "created_at", "updated_at"}},
	{"site_settings", []string{"created_at", "updated_at"}},
	{"weights", []string{"measured_at", "created_at", "updated_at"}},
	{"side_effect_types", []string{"created_at", "updated_at"}},
	{"side_effects", []string{"occurred_at", "created_at", "updated_at"}},
	{"intakes", []string{"at", "created_at", "updated_at"}},
}

// NotExported are the record tables the data export leaves out, each with its reason.
var NotExported = map[string]string{
	"push_subscriptions":  "device endpoints and keys",
	"ntfy_topics":         "a delivery address, not something recorded",
	"reminder_deliveries": "a delivery log",
}

// TableRows is one exported table; a value is int64, float64, string or nil, instants already RFC 3339 UTC.
type TableRows struct {
	Name    string
	Columns []string
	Rows    [][]any
}

// ErrTooManyRows reports a record holding more rows than the export's cap.
var ErrTooManyRows = errors.New("store: the record holds too many rows to export")

// ReadRecord reads every exported table of userID in one read transaction, columns in table order without user_id
// and submission_key, which is a form's and nothing recorded,
// rows in insertion order; more than maxRows rows in all is ErrTooManyRows.
func ReadRecord(ctx context.Context, db *kitstore.DB, userID string, maxRows int) ([]TableRows, error) {
	tx, err := db.Reader().BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, fmt.Errorf("store: export: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	var out []TableRows
	left := maxRows
	for _, t := range ExportTables {
		cols, err := exportColumns(ctx, tx, t.Name)
		if err != nil {
			return nil, err
		}
		rows, err := tx.QueryContext(ctx, `SELECT `+strings.Join(cols, ", ")+` FROM `+t.Name+
			` WHERE user_id = ? ORDER BY rowid`, userID)
		if err != nil {
			return nil, fmt.Errorf("store: export %s: %w", t.Name, err)
		}
		tr := TableRows{Name: t.Name, Columns: cols, Rows: [][]any{}}
		for rows.Next() {
			if left == 0 {
				_ = rows.Close()
				return nil, ErrTooManyRows
			}
			left--
			vals := make([]any, len(cols))
			ptrs := make([]any, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				_ = rows.Close()
				return nil, fmt.Errorf("store: export %s: %w", t.Name, err)
			}
			for i, c := range cols {
				vals[i] = exportValue(vals[i], slices.Contains(t.Instants, c))
			}
			tr.Rows = append(tr.Rows, vals)
		}
		err = rows.Err()
		_ = rows.Close()
		if err != nil {
			return nil, fmt.Errorf("store: export %s: %w", t.Name, err)
		}
		out = append(out, tr)
	}
	return out, nil
}

func exportColumns(ctx context.Context, tx *sql.Tx, table string) ([]string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT name FROM pragma_table_info(?) WHERE name NOT IN ('user_id', 'submission_key')
		ORDER BY cid`, table)
	if err != nil {
		return nil, fmt.Errorf("store: export %s: %w", table, err)
	}
	defer rows.Close()
	var cols []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, fmt.Errorf("store: export %s: %w", table, err)
		}
		cols = append(cols, c)
	}
	return cols, rows.Err()
}

// exportValue is v as stored; an instant column's unix seconds become RFC 3339 UTC.
func exportValue(v any, instant bool) any {
	switch x := v.(type) {
	case []byte:
		return string(x)
	case int64:
		if instant {
			return time.Unix(x, 0).UTC().Format(time.RFC3339)
		}
	}
	return v
}
