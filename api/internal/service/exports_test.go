package service_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"io"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/davcs86/homelab-tenant-kit/go/principal"

	"github.com/davcs86/glpbuddy/api/internal/service"
	"github.com/davcs86/glpbuddy/api/internal/store"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

type recordDoc struct {
	Format        string                      `json:"format"`
	SchemaVersion int                         `json:"schema_version"`
	ExportedAt    string                      `json:"exported_at"`
	Tables        map[string][]map[string]any `json:"tables"`
}

func exportRecord(t *testing.T, e env, tk string, f apiv1.RecordFormat) []byte {
	t.Helper()
	res, err := e.client.ExportRecord(context.Background(), as(tk, &apiv1.ExportRecordRequest{Format: f}))
	if err != nil {
		t.Fatalf("export record: %v", err)
	}
	return res.Msg.GetContent()
}

func exportJSON(t *testing.T, e env, tk string) (recordDoc, []byte) {
	t.Helper()
	raw := exportRecord(t, e, tk, apiv1.RecordFormat_RECORD_FORMAT_JSON)
	var doc recordDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("the export is not JSON: %v", err)
	}
	return doc, raw
}

func exportZip(t *testing.T, e env, tk string) map[string][][]string {
	t.Helper()
	raw := exportRecord(t, e, tk, apiv1.RecordFormat_RECORD_FORMAT_CSV_ZIP)
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatalf("the export is not a ZIP: %v", err)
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
			t.Fatalf("%s: %v", f.Name, err)
		}
		out[strings.TrimSuffix(f.Name, ".csv")] = recs
	}
	return out
}

// zipText is every file of the ZIP, decompressed and joined.
func zipText(t *testing.T, raw []byte) string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	var all strings.Builder
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(rc)
		_ = rc.Close()
		all.Write(b)
	}
	return all.String()
}

func wantExportRefusal(t *testing.T, what string, err error, code connect.Code, name string) {
	t.Helper()
	if connect.CodeOf(err) != code || err == nil || !strings.Contains(err.Error(), name) {
		t.Errorf("%s: %v, want %v %s", what, err, code, name)
	}
}

func exportTableNames() []string {
	var names []string
	for _, tb := range store.ExportTables {
		names = append(names, tb.Name)
	}
	return names
}

func TestExportRecordJSONHasEveryTable(t *testing.T) {
	e := newEnv(t)
	_, tk := e.signIn(t, "ana", "member")
	populate(t, e, tk)
	doc, raw := exportJSON(t, e, tk)
	if doc.Format != "glpbuddy-record" || doc.SchemaVersion != 1 {
		t.Fatalf("header %q %d", doc.Format, doc.SchemaVersion)
	}
	if _, err := time.Parse(time.RFC3339, doc.ExportedAt); err != nil || !strings.HasSuffix(doc.ExportedAt, "Z") {
		t.Fatalf("exported_at %q", doc.ExportedAt)
	}
	var got []string
	for name := range doc.Tables {
		got = append(got, name)
	}
	slices.Sort(got)
	want := slices.Sorted(slices.Values(exportTableNames()))
	if !slices.Equal(got, want) {
		t.Fatalf("tables %v, want %v", got, want)
	}
	for _, tb := range store.ExportTables {
		rows := doc.Tables[tb.Name]
		if len(rows) == 0 {
			t.Errorf("%s: no row for a populated person", tb.Name)
			continue
		}
		for _, row := range rows {
			if _, ok := row["user_id"]; ok {
				t.Errorf("%s: a row holds user_id", tb.Name)
			}
			for _, c := range tb.Instants {
				v, ok := row[c]
				if !ok {
					t.Errorf("%s: no column %s", tb.Name, c)
					continue
				}
				if v == nil {
					continue
				}
				s, isString := v.(string)
				if _, err := time.Parse(time.RFC3339, s); !isString || err != nil || !strings.HasSuffix(s, "Z") {
					t.Errorf("%s.%s = %v, want RFC 3339 UTC", tb.Name, c, v)
				}
			}
		}
	}
	for name := range store.NotExported {
		if _, ok := doc.Tables[name]; ok {
			t.Errorf("%s is exported", name)
		}
	}
	for _, name := range []string{"doses", "weights", "side_effects", "intakes"} {
		for _, row := range doc.Tables[name] {
			if row["source"] != "app" {
				t.Errorf("%s.source = %v, want app", name, row["source"])
			}
		}
	}
	w := doc.Tables["weights"][0]
	for _, c := range []string{"grams", "centi_pounds", "typed_unit"} {
		if w[c] == nil {
			t.Errorf("weights.%s = nil, want the stored value", c)
		}
	}
	water := false
	for _, in := range doc.Tables["intakes"] {
		if in["kind"] == "water" {
			water = true
			for _, c := range []string{"amount", "centi_floz", "typed_unit"} {
				if in[c] == nil {
					t.Errorf("water intake %s = nil", c)
				}
			}
		}
	}
	if !water {
		t.Error("no water intake in the export")
	}
	topic := notificationSettings(t, e, tk).GetNtfyTopic()
	endpoint := pushEndpoint(1)
	if topic == "" || len(notificationSettings(t, e, tk).GetDevices()) != 1 {
		t.Fatalf("populate left topic %q and %d devices; the check proves nothing", topic, len(notificationSettings(t, e, tk).GetDevices()))
	}
	both := string(raw) + zipText(t, exportRecord(t, e, tk, apiv1.RecordFormat_RECORD_FORMAT_CSV_ZIP))
	for what, secret := range map[string]string{"ntfy topic": topic, "push endpoint": endpoint} {
		if strings.Contains(both, secret) {
			t.Errorf("the exports hold the person's %s", what)
		}
	}
}

func TestExportRecordCSVMatchesJSON(t *testing.T) {
	e := newEnv(t)
	_, tk := e.signIn(t, "ana", "member")
	populate(t, e, tk)
	doc, _ := exportJSON(t, e, tk)
	files := exportZip(t, e, tk)
	if len(files) != len(store.ExportTables) {
		t.Fatalf("%d files, want %d", len(files), len(store.ExportTables))
	}
	for _, tb := range store.ExportTables {
		recs, ok := files[tb.Name]
		if !ok {
			t.Errorf("no %s.csv", tb.Name)
			continue
		}
		var keys []string
		for k := range doc.Tables[tb.Name][0] {
			keys = append(keys, k)
		}
		header := slices.Clone(recs[0])
		slices.Sort(header)
		slices.Sort(keys)
		if !slices.Equal(header, keys) {
			t.Errorf("%s header %v, JSON keys %v", tb.Name, header, keys)
		}
		if len(recs)-1 != len(doc.Tables[tb.Name]) {
			t.Errorf("%s: %d CSV rows, %d JSON rows", tb.Name, len(recs)-1, len(doc.Tables[tb.Name]))
		}
	}
}

func TestExportCoversEveryRecordTable(t *testing.T) {
	var all []string
	all = append(all, exportTableNames()...)
	for name := range store.NotExported {
		if slices.Contains(all, name) {
			t.Errorf("%s is both exported and not exported", name)
		}
		all = append(all, name)
	}
	if !slices.Equal(slices.Sorted(slices.Values(all)), slices.Sorted(slices.Values(store.RecordTables))) {
		t.Errorf("exported and not exported %v, store.RecordTables %v", all, store.RecordTables)
	}
	e := newEnv(t)
	for _, tb := range store.ExportTables {
		rows, err := e.db.Reader().Query(`SELECT name FROM pragma_table_info(?)`, tb.Name)
		if err != nil {
			t.Fatal(err)
		}
		var cols []string
		for rows.Next() {
			var c string
			if err := rows.Scan(&c); err != nil {
				t.Fatal(err)
			}
			cols = append(cols, c)
		}
		_ = rows.Close()
		for _, c := range cols {
			isInstant := c == "at" || strings.HasSuffix(c, "_at") || c == "late_until"
			if isInstant != slices.Contains(tb.Instants, c) {
				t.Errorf("%s.%s: instant by name %v, listed %v", tb.Name, c, isInstant, slices.Contains(tb.Instants, c))
			}
		}
		for _, c := range tb.Instants {
			if !slices.Contains(cols, c) {
				t.Errorf("%s lists %s, which is not a column", tb.Name, c)
			}
		}
	}
}

func TestExportAfterErasure(t *testing.T) {
	e := newEnv(t)
	_, tk := e.signIn(t, "ana", "member")
	populate(t, e, tk)
	if _, err := e.client.EraseMyRecord(context.Background(), as(tk, &apiv1.EraseMyRecordRequest{})); err != nil {
		t.Fatal(err)
	}
	doc, _ := exportJSON(t, e, tk)
	if len(doc.Tables) != len(store.ExportTables) {
		t.Fatalf("%d tables, want every one present", len(doc.Tables))
	}
	for name, rows := range doc.Tables {
		if rows == nil || len(rows) != 0 {
			t.Errorf("%s = %v, want []", name, rows)
		}
	}
}

func TestExportHoldsOnlyTheCallersRows(t *testing.T) {
	e := newEnv(t)
	_, ana := e.signIn(t, "ana", "member")
	_, ben := e.signIn(t, "ben", "member")
	populate(t, e, ana)
	populate(t, e, ben)
	meds, err := e.client.ListMedications(context.Background(), as(ben, &apiv1.ListMedicationsRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	d := doseAt(meds.Msg.GetMedications()[0].GetId(), time.Now().Add(-48*time.Hour), 250, apiv1.Site_SITE_THIGH_LEFT)
	d.Note = "ben's words"
	logDose(t, e, ben, d)

	bens, _ := exportJSON(t, e, ben)
	var ids []string
	for _, rows := range bens.Tables {
		for _, r := range rows {
			if id, ok := r["id"].(string); ok {
				ids = append(ids, id)
			}
		}
	}
	if len(ids) < 8 {
		t.Fatalf("ben's export holds %d ids; the check proves nothing", len(ids))
	}
	_, raw := exportJSON(t, e, ana)
	zipRaw := exportRecord(t, e, ana, apiv1.RecordFormat_RECORD_FORMAT_CSV_ZIP)
	zr, err := zip.NewReader(bytes.NewReader(zipRaw), int64(len(zipRaw)))
	if err != nil {
		t.Fatal(err)
	}
	all := string(raw)
	for _, f := range zr.File {
		rc, _ := f.Open()
		b, _ := io.ReadAll(rc)
		_ = rc.Close()
		all += string(b)
	}
	for _, id := range append(ids, "ben's words") {
		if strings.Contains(all, id) {
			t.Errorf("ana's export holds %q of ben's", id)
		}
	}
}

func TestOneExportAtATime(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	var held atomic.Bool
	e := newEnv(t, service.WithExportHook(func(ctx context.Context) {
		if principal.FromContext(ctx).UserID != "" && held.CompareAndSwap(true, false) {
			close(entered)
			<-release
		}
	}))
	_, ana := e.signIn(t, "ana", "member")
	_, ben := e.signIn(t, "ben", "member")
	populate(t, e, ana)
	populate(t, e, ben)

	held.Store(true)
	first := make(chan []byte, 1)
	go func() {
		res, err := e.client.ExportRecord(context.Background(), as(ana, &apiv1.ExportRecordRequest{Format: apiv1.RecordFormat_RECORD_FORMAT_JSON}))
		if err != nil {
			t.Error(err)
			first <- nil
			return
		}
		first <- res.Msg.GetContent()
	}()
	<-entered
	_, err := e.client.ExportRecord(context.Background(), as(ana, &apiv1.ExportRecordRequest{Format: apiv1.RecordFormat_RECORD_FORMAT_CSV_ZIP}))
	wantExportRefusal(t, "a second export of ana's", err, connect.CodeResourceExhausted, "export_running")
	if got := exportRecord(t, e, ben, apiv1.RecordFormat_RECORD_FORMAT_JSON); len(got) == 0 {
		t.Error("ben's export, meanwhile, is empty")
	}
	close(release)
	var doc recordDoc
	if err := json.Unmarshal(<-first, &doc); err != nil || len(doc.Tables) == 0 {
		t.Fatalf("the first export: %v, %d tables", err, len(doc.Tables))
	}
	exportRecord(t, e, ana, apiv1.RecordFormat_RECORD_FORMAT_JSON)

	small := newEnv(t, service.WithExportMaxBytes(64))
	_, tk := small.signIn(t, "cai", "member")
	populate(t, small, tk)
	for _, f := range []apiv1.RecordFormat{apiv1.RecordFormat_RECORD_FORMAT_JSON, apiv1.RecordFormat_RECORD_FORMAT_JSON, apiv1.RecordFormat_RECORD_FORMAT_CSV_ZIP} {
		_, err := small.client.ExportRecord(context.Background(), as(tk, &apiv1.ExportRecordRequest{Format: f}))
		wantExportRefusal(t, "a too-large export", err, connect.CodeFailedPrecondition, "export_too_large")
	}
}

func TestExportRefusesTooManyRows(t *testing.T) {
	e := newEnv(t, service.WithExportMaxRows(5))
	_, tk := e.signIn(t, "ana", "member")
	populate(t, e, tk)
	_, err := e.client.ExportRecord(context.Background(), as(tk, &apiv1.ExportRecordRequest{Format: apiv1.RecordFormat_RECORD_FORMAT_JSON}))
	wantExportRefusal(t, "more rows than the cap", err, connect.CodeFailedPrecondition, "export_too_large")
	_, err = e.client.ExportRecord(context.Background(), as(tk, &apiv1.ExportRecordRequest{Format: apiv1.RecordFormat_RECORD_FORMAT_CSV_ZIP}))
	wantExportRefusal(t, "a second export after the row-cap refusal", err, connect.CodeFailedPrecondition, "export_too_large")
}

const (
	logName = "Zelda Quill"
	logNote = "zebra-note-77"
)

// distinctive gives the person a display name and a dose note no log line may repeat.
func distinctive(t *testing.T, e env, tk string) {
	t.Helper()
	populate(t, e, tk)
	named := settings("UTC")
	named.DisplayName = logName
	if _, err := e.client.UpdateProfile(context.Background(), as(tk, &apiv1.UpdateProfileRequest{Settings: named})); err != nil {
		t.Fatal(err)
	}
	meds, err := e.client.ListMedications(context.Background(), as(tk, &apiv1.ListMedicationsRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	d := doseAt(meds.Msg.GetMedications()[0].GetId(), time.Now().Add(-72*time.Hour), 250, apiv1.Site_SITE_THIGH_LEFT)
	d.Note = logNote
	logDose(t, e, tk, d)
}

func exportLines(logs string) []string {
	var lines []string
	for _, l := range strings.Split(logs, "\n") {
		if strings.Contains(l, `"msg":"export"`) {
			lines = append(lines, l)
		}
	}
	return lines
}

func TestExportLogsCarryNoValue(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	var held atomic.Bool
	e := newEnv(t, service.WithExportHook(func(ctx context.Context) {
		if held.CompareAndSwap(true, false) {
			close(entered)
			<-release
		}
	}))
	_, tk := e.signIn(t, "ana", "member")
	distinctive(t, e, tk)
	json := &apiv1.ExportRecordRequest{Format: apiv1.RecordFormat_RECORD_FORMAT_JSON}
	exportRecord(t, e, tk, apiv1.RecordFormat_RECORD_FORMAT_CSV_ZIP)

	held.Store(true)
	done := make(chan error, 1)
	go func() {
		_, err := e.client.ExportRecord(context.Background(), as(tk, json))
		done <- err
	}()
	<-entered
	_, err := e.client.ExportRecord(context.Background(), as(tk, json))
	wantExportRefusal(t, "a second export", err, connect.CodeResourceExhausted, "export_running")
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}

	small := newEnv(t, service.WithExportMaxBytes(64))
	_, tk2 := small.signIn(t, "ben", "member")
	distinctive(t, small, tk2)
	_, err = small.client.ExportRecord(context.Background(), as(tk2, json))
	wantExportRefusal(t, "a too-large export", err, connect.CodeFailedPrecondition, "export_too_large")

	for name, logs := range map[string]string{"made and refused": e.log.String(), "too large": small.log.String()} {
		lines := exportLines(logs)
		if len(lines) == 0 {
			t.Fatalf("%s: no export line in %s", name, logs)
		}
		for _, l := range lines {
			if !strings.Contains(l, `"kind"`) || !strings.Contains(l, `"outcome"`) {
				t.Errorf("%s: line %s lacks kind or outcome", name, l)
			}
		}
		for _, v := range []string{logName, logNote, "Brain fog", "Ozempic", "Sam", "ana", "ben"} {
			if strings.Contains(logs, v) {
				t.Errorf("%s: the log holds %q", name, v)
			}
		}
	}
	for outcome, logs := range map[string]string{"made": e.log.String(), "running": e.log.String(), "too_large": small.log.String()} {
		if !strings.Contains(logs, `"outcome":"`+outcome+`"`) {
			t.Errorf("no export line with outcome %s in %s", outcome, logs)
		}
	}
}
