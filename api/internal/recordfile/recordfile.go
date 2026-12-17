// Package recordfile writes the person's record as one JSON document or a ZIP of one CSV per table, from the
// standard library alone. The files are a copy to keep, not an import format.
package recordfile

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"time"

	"github.com/davcs86/glpbuddy/api/internal/constants"
	"github.com/davcs86/glpbuddy/api/internal/store"
)

// Comment is the ZIP's comment.
var Comment = fmt.Sprintf("glpbuddy record, schema version %d", constants.ExportSchemaVersion)

// JSON writes {"format", "schema_version", "exported_at", "tables"}: every table, rows as objects in column order.
func JSON(w io.Writer, tables []store.TableRows, exportedAt time.Time) error {
	var b bytes.Buffer
	b.WriteString(`{"format":"glpbuddy-record","schema_version":`)
	b.WriteString(strconv.Itoa(constants.ExportSchemaVersion))
	b.WriteString(`,"exported_at":`)
	if err := encode(&b, exportedAt.UTC().Format(time.RFC3339)); err != nil {
		return err
	}
	b.WriteString(`,"tables":{`)
	for i, t := range tables {
		if i > 0 {
			b.WriteByte(',')
		}
		if err := encode(&b, t.Name); err != nil {
			return err
		}
		b.WriteString(":[")
		for j, row := range t.Rows {
			if j > 0 {
				b.WriteByte(',')
			}
			b.WriteByte('{')
			for k, c := range t.Columns {
				if k > 0 {
					b.WriteByte(',')
				}
				if err := encode(&b, c); err != nil {
					return err
				}
				b.WriteByte(':')
				if err := encode(&b, row[k]); err != nil {
					return err
				}
			}
			b.WriteByte('}')
		}
		b.WriteByte(']')
		if _, err := w.Write(b.Bytes()); err != nil {
			return err
		}
		b.Reset()
	}
	b.WriteString("}}\n")
	_, err := w.Write(b.Bytes())
	return err
}

func encode(b *bytes.Buffer, v any) error {
	enc := json.NewEncoder(b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return err
	}
	b.Truncate(b.Len() - 1) // the encoder's newline
	return nil
}

// CSVZip writes <table>.csv per table: a header row of the columns, NULL as an empty field.
func CSVZip(w io.Writer, tables []store.TableRows, exportedAt time.Time) error {
	zw := zip.NewWriter(w)
	if err := zw.SetComment(Comment); err != nil {
		return err
	}
	for _, t := range tables {
		f, err := zw.CreateHeader(&zip.FileHeader{Name: t.Name + ".csv", Method: zip.Deflate, Modified: exportedAt.UTC()})
		if err != nil {
			return err
		}
		cw := csv.NewWriter(f)
		if err := cw.Write(t.Columns); err != nil {
			return err
		}
		fields := make([]string, len(t.Columns))
		for _, row := range t.Rows {
			for i, v := range row {
				fields[i] = field(v)
			}
			if err := cw.Write(fields); err != nil {
				return err
			}
		}
		cw.Flush()
		if err := cw.Error(); err != nil {
			return err
		}
	}
	return zw.Close()
}

func field(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case string:
		return x
	}
	return fmt.Sprint(v)
}
