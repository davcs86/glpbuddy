package recordfile_test

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"io"
	"slices"
	"testing"
	"time"

	"github.com/davcs86/glpbuddy/api/internal/recordfile"
	"github.com/davcs86/glpbuddy/api/internal/store"
)

var at = time.Date(2026, 12, 16, 10, 30, 0, 0, time.UTC)

func sample() []store.TableRows {
	return []store.TableRows{
		{Name: "weights", Columns: []string{"id", "grams", "factor", "note"},
			Rows: [][]any{{"w1", int64(80000), 1.5, nil}, {"w2", int64(79000), 2.0, "kept"}}},
		{Name: "doses", Columns: []string{"id", "note"}, Rows: [][]any{}},
	}
}

func TestJSONShape(t *testing.T) {
	var b bytes.Buffer
	if err := recordfile.JSON(&b, sample(), at); err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Format        string                      `json:"format"`
		SchemaVersion int                         `json:"schema_version"`
		ExportedAt    string                      `json:"exported_at"`
		Tables        map[string][]map[string]any `json:"tables"`
	}
	if err := json.Unmarshal(b.Bytes(), &doc); err != nil {
		t.Fatalf("%v\n%s", err, b.String())
	}
	if doc.Format != "glpbuddy-record" || doc.SchemaVersion != 1 || doc.ExportedAt != "2026-12-16T10:30:00Z" {
		t.Fatalf("header %+v", doc)
	}
	if rows, ok := doc.Tables["doses"]; !ok || rows == nil || len(rows) != 0 {
		t.Fatalf("doses = %#v, want a present empty list", doc.Tables["doses"])
	}
	w := doc.Tables["weights"]
	if len(w) != 2 || w[0]["note"] != nil || w[0]["grams"] != float64(80000) || w[0]["factor"] != 1.5 || w[1]["note"] != "kept" {
		t.Fatalf("weights = %#v", w)
	}
	if _, ok := w[0]["note"]; !ok {
		t.Fatal("a NULL must be present as null")
	}
}

func unzip(t *testing.T, b []byte) (*zip.Reader, map[string][][]string) {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][][]string{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		recs, err := csv.NewReader(rc).ReadAll()
		_ = rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		out[f.Name] = recs
		if !f.Modified.UTC().Equal(at) {
			t.Fatalf("%s modified %v, want %v", f.Name, f.Modified, at)
		}
	}
	return zr, out
}

func TestCSVZip(t *testing.T) {
	var b bytes.Buffer
	if err := recordfile.CSVZip(&b, sample(), at); err != nil {
		t.Fatal(err)
	}
	zr, files := unzip(t, b.Bytes())
	if zr.Comment != "glpbuddy record, schema version 1" {
		t.Fatalf("comment %q", zr.Comment)
	}
	if len(files) != 2 {
		t.Fatalf("files %v", files)
	}
	w := files["weights.csv"]
	if !slices.Equal(w[0], []string{"id", "grams", "factor", "note"}) || len(w) != 3 {
		t.Fatalf("weights.csv %v", w)
	}
	if !slices.Equal(w[1], []string{"w1", "80000", "1.5", ""}) || !slices.Equal(w[2], []string{"w2", "79000", "2", "kept"}) {
		t.Fatalf("weights rows %v", w[1:])
	}
	if d := files["doses.csv"]; len(d) != 1 || !slices.Equal(d[0], []string{"id", "note"}) {
		t.Fatalf("doses.csv %v", d)
	}
}

func TestRecordFilesKeepAwkwardText(t *testing.T) {
	awkward := []string{"a,b", `say "hi"`, "line1\nline2", "=SUM(A1)", "Zoë 王"}
	var rows [][]any
	for _, s := range awkward {
		rows = append(rows, []any{s})
	}
	tables := []store.TableRows{{Name: "doses", Columns: []string{"note"}, Rows: rows}}
	var j, z bytes.Buffer
	if err := recordfile.JSON(&j, tables, at); err != nil {
		t.Fatal(err)
	}
	if err := recordfile.CSVZip(&z, tables, at); err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Tables map[string][]map[string]string `json:"tables"`
	}
	if err := json.Unmarshal(j.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	_, files := unzip(t, z.Bytes())
	for i, want := range awkward {
		if got := doc.Tables["doses"][i]["note"]; got != want {
			t.Errorf("json %d: %q, want %q", i, got, want)
		}
		if got := files["doses.csv"][i+1][0]; got != want {
			t.Errorf("csv %d: %q, want %q", i, got, want)
		}
	}
}

func TestDeterministic(t *testing.T) {
	for name, f := range map[string]func(io.Writer, []store.TableRows, time.Time) error{"json": recordfile.JSON, "zip": recordfile.CSVZip} {
		var a, b bytes.Buffer
		if err := f(&a, sample(), at); err != nil {
			t.Fatal(err)
		}
		if err := f(&b, sample(), at); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(a.Bytes(), b.Bytes()) {
			t.Errorf("%s differs between two runs", name)
		}
	}
}
