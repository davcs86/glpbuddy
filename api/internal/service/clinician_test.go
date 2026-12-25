package service_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/davcs86/homelab-tenant-kit/go/principal"
	"google.golang.org/protobuf/proto"

	"github.com/davcs86/glpbuddy/api/internal/pdf/pdftest"
	"github.com/davcs86/glpbuddy/api/internal/service"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

const pdfFooter = "Recorded by the person named above in glpbuddy. Not a medical record."

var (
	pdfNow      = utc("2026-11-02 10:00")
	allSections = []apiv1.PdfSection{apiv1.PdfSection_PDF_SECTION_MEDICATIONS, apiv1.PdfSection_PDF_SECTION_DOSES,
		apiv1.PdfSection_PDF_SECTION_WEIGHT, apiv1.PdfSection_PDF_SECTION_SIDE_EFFECTS, apiv1.PdfSection_PDF_SECTION_INTAKE,
		apiv1.PdfSection_PDF_SECTION_LEVEL}
	headings = []string{"Medications and schedules", "Dose history", "Weight", "Side effects", "Intake", "Estimated level"}
)

func pdfReq(from, to string, notes bool, sections ...apiv1.PdfSection) *apiv1.ExportPdfRequest {
	if len(sections) == 0 {
		sections = allSections
	}
	return &apiv1.ExportPdfRequest{FromDate: from, ToDate: to, Sections: sections, IncludeNotes: notes}
}

func pdfOf(t *testing.T, e env, tk string, req *apiv1.ExportPdfRequest) [][]string {
	t.Helper()
	res, err := e.client.ExportPdf(context.Background(), as(tk, req))
	if err != nil {
		t.Fatalf("export pdf: %v", err)
	}
	return pdftest.PageTexts(t, res.Msg.GetPdf())
}

// flatTexts is every page's texts in order.
func flatTexts(pages [][]string) []string { return slices.Concat(pages...) }

// joined is every text joined by a space, so a wrapped sentence reads whole.
func joined(pages [][]string) string { return strings.Join(flatTexts(pages), " ") }

// after is the texts following the first one equal to s; nil when none is.
func after(texts []string, s string) []string {
	i := slices.Index(texts, s)
	if i < 0 {
		return nil
	}
	return texts[i+1:]
}

// headingsIn is the section titles among texts, in order; the weight table's "Weight" column follows its heading.
func headingsIn(texts []string) []string {
	var order []string
	for _, s := range texts {
		if slices.Contains(headings, s) {
			order = append(order, s)
		}
	}
	return slices.Compact(order)
}

func wantFooters(t *testing.T, pages [][]string) {
	t.Helper()
	for i, p := range pages {
		if want := fmt.Sprintf("%s · Page %d of %d", pdfFooter, i+1, len(pages)); len(p) == 0 || p[len(p)-1] != want {
			t.Errorf("page %d ends %q, want %q", i+1, p[len(p)-1:], want)
		}
	}
}

// clinicianRecord is Sam Lee's record in Madrid: Ozempic weekly at 09:00 on three steps, still on step 1, eight
// doses on two amounts and sites, weights, a side effect, intakes, targets and two notes.
func clinicianRecord(t *testing.T, opts ...service.Option) (env, string, *apiv1.Medication) {
	t.Helper()
	c := &clock{t: pdfNow}
	e := newEnv(t, append([]service.Option{service.WithClock(c.now)}, opts...)...)
	_, tk := e.signIn(t, "pat", "member")
	s := settings("Europe/Madrid")
	s.DisplayName = "Sam Lee"
	s.Targets = &apiv1.IntakeTargetsInput{ProteinGrams: 120, CaloriesKcal: 1800, Water: ml(2000)}
	if _, err := e.client.CreateProfile(context.Background(), as(tk, &apiv1.CreateProfileRequest{Settings: s})); err != nil {
		t.Fatal(err)
	}
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	put(t, e, tk, putReq(med.GetId(), 7, "2026-08-06", "09:00", step(250, 4), step(500, 4), step(1000, 0)))
	for i, day := range []string{"2026-08-06", "2026-08-13", "2026-08-20", "2026-08-27", "2026-09-03", "2026-09-10",
		"2026-09-17", "2026-09-24"} {
		d := doseAt(med.GetId(), utc(day+" 07:00"), 250, apiv1.Site_SITE_THIGH_LEFT)
		if i >= 4 {
			d.AmountMinor, d.Site = 500, apiv1.Site_SITE_ABDOMEN_UPPER_LEFT
		}
		if day == "2026-08-13" {
			d.Note = "felt fine"
		}
		logDose(t, e, tk, d)
	}
	for _, w := range []struct {
		day   string
		grams int64
	}{{"2026-08-05", 90000}, {"2026-08-17", 89800}, {"2026-08-20", 89400}, {"2026-09-10", 88200}, {"2026-10-01", 87000},
		{"2026-10-30", 86100}} {
		logWeight(t, e, tk, weighed(utc(w.day+" 06:00"), grams(w.grams)))
	}
	felt := effectAt(utc("2026-09-05 07:00"), apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA)
	felt.Severity, felt.Note = apiv1.Severity_SEVERITY_MODERATE, "queasy after lunch"
	logEffects(t, e, tk, felt)
	logIntake(t, e, tk, protein(utc("2026-09-07 08:00"), 100))
	logIntake(t, e, tk, protein(utc("2026-09-08 08:00"), 120))
	logIntake(t, e, tk, water(utc("2026-09-08 08:00"), ml(500)))
	return e, tk, med
}

func TestPdfSections(t *testing.T) {
	e, tk, _ := clinicianRecord(t)
	pages := pdfOf(t, e, tk, pdfReq("2026-08-04", "2026-11-02", false))
	texts := flatTexts(pages)
	if len(texts) < 3 || !slices.Equal(texts[:3], []string{"Sam Lee", "4 Aug 2026 to 2 Nov 2026", "Made 2 Nov 2026"}) {
		t.Fatalf("header %q, want Sam Lee, the range and the day made", texts[:min(3, len(texts))])
	}
	if order := headingsIn(texts); !slices.Equal(order, headings) {
		t.Fatalf("headings %q, want %q", order, headings)
	}
	all := joined(pages)
	for _, want := range []string{
		"Ozempic, injection, in mg",
		"Every 7 days at 09:00",
		"0.25 mg for 4 doses, then 0.5 mg for 4 doses, then 1 mg",
		"Now on step 1 of 3",
		// The dose history: columns, then oldest first.
		"Date Time Medication Amount Site 6 Aug 2026 09:00 Ozempic 0.25 mg Left thigh",
		"24 Sep 2026 09:00 Ozempic 0.5 mg Abdomen, upper left",
		// The weight chart's legend and marks, and its table in kg.
		"Before the first dose", "0.25 mg", "0.5 mg", "7-day trend", "0.5 mg from 3 Sep 2026",
		"Date Weight 7-day trend Dose in effect",
		"5 Aug 2026 90 kg 90 kg",
		"20 Aug 2026 89.4 kg 89.6 kg 0.25 mg",
		"30 Oct 2026 86.1 kg 86.1 kg 0.5 mg",
		// The side effects.
		"Date Time Effect Severity After",
		"5 Sep 2026 09:00 Nausea Moderate 2 days after a dose of Ozempic",
		"By effect: Nausea 1",
		// The intake.
		"Average per day with an entry.",
		"Week of Protein Calories Water",
		"7 Sep 2026 110 g 500 ml",
		"Daily targets: protein 120 g · calories 1800 kcal · water 2000 ml",
		// The level.
		disclaimer,
		"Catalogue version 1",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("the PDF lacks %q", want)
		}
	}
	if !slices.ContainsFunc(texts, func(s string) bool {
		return strings.HasPrefix(s, "Ozempic: Peak ") && strings.Contains(s, " · Lowest ")
	}) {
		t.Error("the level lacks its peak and lowest line")
	}
	if strings.Contains(all, "Note") || strings.Contains(all, "felt fine") || strings.Contains(all, "queasy") {
		t.Error("notes are in a PDF made without them")
	}
	wantFooters(t, pages)
}

// TestPdfCountsDaysAfterADose: the PDF says how long after a dose as the pages do, in calendar days of the person's
// zone; Madrid's clocks go back on 25 October.
func TestPdfCountsDaysAfterADose(t *testing.T) {
	c := &clock{t: pdfNow}
	e := newEnv(t, service.WithClock(c.now))
	_, tk := e.signIn(t, "pat", "member")
	if _, err := e.client.CreateProfile(context.Background(),
		as(tk, &apiv1.CreateProfileRequest{Settings: settings("Europe/Madrid")})); err != nil {
		t.Fatal(err)
	}
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	logDose(t, e, tk, doseAt(med.GetId(), utc("2026-10-20 21:30"), 250, apiv1.Site_SITE_THIGH_LEFT))
	felt := map[string]string{
		"2026-10-20 21:45": "20 Oct 2026 23:45 Nausea the same day as a dose of Ozempic",
		"2026-10-20 22:30": "21 Oct 2026 00:30 Nausea 1 day after a dose of Ozempic",
		"2026-10-22 07:00": "22 Oct 2026 09:00 Nausea 2 days after a dose of Ozempic",
		"2026-10-22 21:15": "22 Oct 2026 23:15 Nausea 2 days after a dose of Ozempic",
		"2026-10-27 21:00": "27 Oct 2026 22:00 Nausea 7 days after a dose of Ozempic",
	}
	for at := range felt {
		logEffects(t, e, tk, effectAt(utc(at), apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA))
	}
	all := joined(pdfOf(t, e, tk, pdfReq("2026-10-19", "2026-11-02", false, apiv1.PdfSection_PDF_SECTION_SIDE_EFFECTS)))
	for _, want := range felt {
		if !strings.Contains(all, want) {
			t.Errorf("the PDF lacks %q: %q", want, all)
		}
	}
}

func TestPdfNotesOnlyWhenAsked(t *testing.T) {
	e, tk, _ := clinicianRecord(t)
	all := joined(pdfOf(t, e, tk, pdfReq("2026-08-04", "2026-11-02", true)))
	for _, want := range []string{
		"Date Time Medication Amount Site Note",
		"13 Aug 2026 09:00 Ozempic 0.25 mg Left thigh felt fine",
		"Date Time Effect Severity After Note",
		"2 days after a dose of Ozempic queasy after lunch",
		"Date Weight 7-day trend Dose in effect Note",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("the PDF with notes lacks %q", want)
		}
	}
}

func TestPdfFlattensLineBreaksInNotes(t *testing.T) {
	e, tk, med := clinicianRecord(t)
	d := doseAt(med.GetId(), utc("2026-10-01 07:00"), 500, apiv1.Site_SITE_THIGH_RIGHT)
	d.Note = "first line\r\nsecond\tline\nthird"
	logDose(t, e, tk, d)
	all := joined(pdfOf(t, e, tk, pdfReq("2026-08-04", "2026-11-02", true, apiv1.PdfSection_PDF_SECTION_DOSES)))
	if !strings.Contains(all, "first line second line third") || strings.Contains(all, "?") {
		t.Errorf("a note with line breaks reads %q", all)
	}
}

// TestPdfComposesDecomposedNames: a name typed with combining marks prints composed, each on one line.
func TestPdfComposesDecomposedNames(t *testing.T) {
	e, tk, _ := clinicianRecord(t)
	named := settings("Europe/Madrid")
	named.DisplayName = "Jose\u0301 Mari\u0301a Nu\u0301n\u0303ez Garci\u0301a"
	if _, err := e.client.UpdateProfile(context.Background(), as(tk, &apiv1.UpdateProfileRequest{Settings: named})); err != nil {
		t.Fatal(err)
	}
	addMed(t, e, tk, customMed("Cafe\u0301 Cre\u0300me", apiv1.Route_ROUTE_ORAL, "mg"))
	texts := flatTexts(pdfOf(t, e, tk, pdfReq("2026-08-04", "2026-11-02", false, apiv1.PdfSection_PDF_SECTION_MEDICATIONS)))
	for _, want := range []string{"José María Núñez García", "Café Crème, pill, in mg"} {
		if !slices.Contains(texts, want) {
			t.Errorf("no %q on a line of its own in %q", want, texts)
		}
	}
}

func TestPdfOnlyTheSectionsAsked(t *testing.T) {
	e, tk, _ := clinicianRecord(t)
	texts := flatTexts(pdfOf(t, e, tk, pdfReq("2026-08-04", "2026-11-02", false,
		apiv1.PdfSection_PDF_SECTION_LEVEL, apiv1.PdfSection_PDF_SECTION_DOSES)))
	if order := headingsIn(texts); !slices.Equal(order, []string{"Dose history", "Estimated level"}) {
		t.Fatalf("headings %q, want Dose history then Estimated level", order)
	}
}

func TestPdfEmptyRange(t *testing.T) {
	e, _, tk := weightEnv(t, pdfNow, "UTC")
	pages := pdfOf(t, e, tk, pdfReq("2026-08-04", "2026-11-02", true))
	texts := flatTexts(pages)
	for _, h := range headings {
		if next := after(texts, h); len(next) == 0 || next[0] != "Nothing recorded" {
			t.Errorf("%s is followed by %q, want Nothing recorded", h, next[:min(1, len(next))])
		}
	}
	wantFooters(t, pages)
}

func TestPdfDegenerateCharts(t *testing.T) {
	e, _, tk := weightEnv(t, pdfNow, "UTC")
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	put(t, e, tk, putReq(med.GetId(), 7, "2026-11-05", "09:00", step(250, 0)))
	logWeight(t, e, tk, weighed(utc("2026-11-01 08:00"), grams(80000)))
	// One weight in a one-day range, and a level whose only dose is planned.
	texts := flatTexts(pdfOf(t, e, tk, pdfReq("2026-11-01", "2026-11-01", false, apiv1.PdfSection_PDF_SECTION_WEIGHT,
		apiv1.PdfSection_PDF_SECTION_LEVEL)))
	if !slices.Contains(texts, "80 kg") {
		t.Errorf("one weight: %q", texts)
	}
	if next := after(texts, "Estimated level"); len(next) == 0 || next[0] != "Nothing recorded" {
		t.Errorf("a planned dose only: %q", next)
	}
	// Two equal weights: a flat line.
	logWeight(t, e, tk, weighed(utc("2026-10-20 08:00"), grams(80000)))
	month := pdfReq("2026-10-01", "2026-11-02", false, apiv1.PdfSection_PDF_SECTION_WEIGHT)
	if texts := flatTexts(pdfOf(t, e, tk, month)); !slices.Contains(texts, "80 kg") {
		t.Errorf("a flat weight: %q", texts)
	}
	// A dose an hour before now: a level drawn over a few hours of today.
	logDose(t, e, tk, doseAt(med.GetId(), utc("2026-11-02 09:00"), 250, apiv1.Site_SITE_THIGH_LEFT))
	all := joined(pdfOf(t, e, tk, pdfReq("2026-11-02", "2026-11-02", false, apiv1.PdfSection_PDF_SECTION_LEVEL)))
	if !strings.Contains(all, "Ozempic: Peak ") {
		t.Errorf("a level an hour long: %q", all)
	}
}

func TestPdfRangeRules(t *testing.T) {
	e, _, tk := weightEnv(t, pdfNow, "UTC")
	pdfOf(t, e, tk, pdfReq("2027-03-01", "2028-02-29", false))
	ctx := context.Background()
	for name, req := range map[string]*apiv1.ExportPdfRequest{
		"367 days":       pdfReq("2027-03-01", "2028-03-01", false),
		"from after to":  pdfReq("2026-11-02", "2026-11-01", false),
		"not a date":     pdfReq("2026-02-30", "2026-03-01", false),
		"to not a date":  pdfReq("2026-02-01", "2026-02-30", false),
		"a year and two": pdfReq("2025-11-01", "2026-11-02", false),
	} {
		_, err := e.client.ExportPdf(ctx, as(tk, req))
		wantExportRefusal(t, name, err, connect.CodeInvalidArgument, "export_range")
	}
	for name, req := range map[string]*apiv1.ExportPdfRequest{
		"a missing date":   {ToDate: "2026-11-02", Sections: allSections},
		"no section":       {FromDate: "2026-11-01", ToDate: "2026-11-02"},
		"an unspecified":   {FromDate: "2026-11-01", ToDate: "2026-11-02", Sections: []apiv1.PdfSection{0}},
		"a section twice":  pdfReq("2026-11-01", "2026-11-02", false, 1, 1),
		"a section beyond": pdfReq("2026-11-01", "2026-11-02", false, 7),
	} {
		_, err := e.client.ExportPdf(ctx, as(tk, req))
		wantCode(t, name, err, connect.CodeInvalidArgument)
	}
	_, none := e.signIn(t, "nia", "member")
	_, err := e.client.ExportPdf(ctx, as(none, pdfReq("2026-11-01", "2026-11-02", false)))
	wantExportRefusal(t, "no profile", err, connect.CodeFailedPrecondition, "no_profile")
}

func TestPdfCustomLevelSentence(t *testing.T) {
	e, _, tk := weightEnv(t, pdfNow, "UTC")
	with := customMed("Compounded", apiv1.Route_ROUTE_INJECTION, "mg")
	with.GetCustom().HalfLifeHours, with.GetCustom().TimeToPeakHours = proto.Float64(120), proto.Float64(24)
	own := addMed(t, e, tk, with)
	logDose(t, e, tk, doseAt(own.GetId(), utc("2026-10-20 09:00"), 2500, apiv1.Site_SITE_THIGH_LEFT))
	all := joined(pdfOf(t, e, tk, pdfReq("2026-10-01", "2026-11-02", false, apiv1.PdfSection_PDF_SECTION_LEVEL)))
	if !strings.Contains(all, customDisclaimer) || strings.Contains(all, disclaimer) {
		t.Errorf("only a custom curve: %q", all)
	}
	ozempic := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	logDose(t, e, tk, doseAt(ozempic.GetId(), utc("2026-10-21 09:00"), 250, apiv1.Site_SITE_THIGH_LEFT))
	all = joined(pdfOf(t, e, tk, pdfReq("2026-10-01", "2026-11-02", false, apiv1.PdfSection_PDF_SECTION_LEVEL)))
	for _, want := range []string{customDisclaimer, disclaimer, "% of each medication’s peak in this range",
		"Compounded: Peak ", "Ozempic: Peak "} {
		if !strings.Contains(all, want) {
			t.Errorf("two curves: the PDF lacks %q", want)
		}
	}
}

// manyEffects writes n nausea entries of the person's on 2026-10-01, straight into the table.
func manyEffects(t *testing.T, e env, username string, n int) {
	t.Helper()
	userID := userNamed(t, e, username)
	tx, err := e.db.Writer().BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	at := utc("2026-10-01 12:00").Unix()
	for i := range n {
		if _, err := tx.Exec(`INSERT INTO side_effects (id, user_id, occurred_at, effect, created_at, updated_at)
			VALUES (?, ?, ?, 'nausea', ?, ?)`, fmt.Sprintf("many-%05d", i), userID, at+int64(i), at, at); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

func TestPdfTooManyRows(t *testing.T) {
	e, _, tk := weightEnv(t, pdfNow, "UTC")
	manyEffects(t, e, "pat", 3001)
	req := pdfReq("2026-10-01", "2026-10-31", false, apiv1.PdfSection_PDF_SECTION_SIDE_EFFECTS)
	_, err := e.client.ExportPdf(context.Background(), as(tk, req))
	wantExportRefusal(t, "3001 side effects", err, connect.CodeFailedPrecondition, "export_too_large")
	if _, err := e.db.Writer().Exec(`DELETE FROM side_effects WHERE id = 'many-03000'`); err != nil {
		t.Fatal(err)
	}
	if all := joined(pdfOf(t, e, tk, req)); !strings.Contains(all, "By effect: Nausea 3000") {
		t.Error("3000 side effects: no count of 3000")
	}

	small := newEnv(t, service.WithExportMaxBytes(2048))
	_, sm := small.signIn(t, "sol", "member")
	populate(t, small, sm)
	today := time.Now().UTC().Format(time.DateOnly)
	_, err = small.client.ExportPdf(context.Background(), as(sm, pdfReq(today, today, false)))
	wantExportRefusal(t, "a PDF past the size cap", err, connect.CodeFailedPrecondition, "export_too_large")
}

func TestPdfSharesTheExportGuard(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	var held atomic.Bool
	e := newEnv(t, service.WithExportHook(func(ctx context.Context) {
		if principal.FromContext(ctx).UserID != "" && held.CompareAndSwap(true, false) {
			close(entered)
			<-release
		}
	}))
	_, tk := e.signIn(t, "ana", "member")
	populate(t, e, tk)
	today := time.Now().UTC().Format(time.DateOnly)

	held.Store(true)
	done := make(chan error, 1)
	go func() {
		_, err := e.client.ExportRecord(context.Background(), as(tk, &apiv1.ExportRecordRequest{Format: apiv1.RecordFormat_RECORD_FORMAT_JSON}))
		done <- err
	}()
	<-entered
	_, err := e.client.ExportPdf(context.Background(), as(tk, pdfReq(today, today, false)))
	wantExportRefusal(t, "a PDF while the record is exported", err, connect.CodeResourceExhausted, "export_running")
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	pdfOf(t, e, tk, pdfReq(today, today, false))

	// A PDF holds the guard too.
	entered, release = make(chan struct{}), make(chan struct{})
	held.Store(true)
	go func() {
		_, err := e.client.ExportPdf(context.Background(), as(tk, pdfReq(today, today, false)))
		done <- err
	}()
	<-entered
	_, err = e.client.ExportRecord(context.Background(), as(tk, &apiv1.ExportRecordRequest{Format: apiv1.RecordFormat_RECORD_FORMAT_JSON}))
	wantExportRefusal(t, "the record while a PDF is made", err, connect.CodeResourceExhausted, "export_running")
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestPdfHoldsOnlyTheCallersRecord(t *testing.T) {
	e := newEnv(t)
	_, ana := e.signIn(t, "ana", "member")
	_, ben := e.signIn(t, "ben", "member")
	populate(t, e, ana)
	populate(t, e, ben)
	other := settings("UTC")
	other.DisplayName = "Ben Other"
	if _, err := e.client.UpdateProfile(context.Background(), as(ben, &apiv1.UpdateProfileRequest{Settings: other})); err != nil {
		t.Fatal(err)
	}
	meds, err := e.client.ListMedications(context.Background(), as(ben, &apiv1.ListMedicationsRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	d := doseAt(meds.Msg.GetMedications()[0].GetId(), time.Now().Add(-48*time.Hour), 250, apiv1.Site_SITE_THIGH_LEFT)
	d.Note = "ben's words"
	logDose(t, e, ben, d)

	today := time.Now().UTC()
	req := pdfReq(today.AddDate(0, 0, -30).Format(time.DateOnly), today.Format(time.DateOnly), true)
	bens := joined(pdfOf(t, e, ben, req))
	if !strings.Contains(bens, "Ben Other") || !strings.Contains(bens, "ben's words") {
		t.Fatal("ben's own PDF lacks his name or note; the check proves nothing")
	}
	anas := joined(pdfOf(t, e, ana, req))
	if !strings.Contains(anas, "Sam") {
		t.Error("ana's PDF lacks her name")
	}
	for _, v := range []string{"Ben Other", "ben's words"} {
		if strings.Contains(anas, v) {
			t.Errorf("ana's PDF holds %q of ben's", v)
		}
	}
}

func TestPdfLogsCarryNoValue(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	var held atomic.Bool
	e, tk, _ := clinicianRecord(t, service.WithExportHook(func(ctx context.Context) {
		if held.CompareAndSwap(true, false) {
			close(entered)
			<-release
		}
	}))
	req := pdfReq("2026-08-04", "2026-11-02", true)
	pdfOf(t, e, tk, req)
	_, err := e.client.ExportPdf(context.Background(), as(tk, pdfReq("2026-08-04", "2027-11-02", true)))
	wantExportRefusal(t, "too long a range", err, connect.CodeInvalidArgument, "export_range")
	held.Store(true)
	done := make(chan error, 1)
	go func() {
		_, err := e.client.ExportPdf(context.Background(), as(tk, req))
		done <- err
	}()
	<-entered
	_, err = e.client.ExportPdf(context.Background(), as(tk, req))
	wantExportRefusal(t, "a second PDF", err, connect.CodeResourceExhausted, "export_running")
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	small, sm, _ := clinicianRecord(t, service.WithExportMaxBytes(2048))
	_, err = small.client.ExportPdf(context.Background(), as(sm, req))
	wantExportRefusal(t, "a PDF past the size cap", err, connect.CodeFailedPrecondition, "export_too_large")

	for name, logs := range map[string]string{"made and running": e.log.String(), "too large": small.log.String()} {
		lines := exportLines(logs)
		if len(lines) == 0 {
			t.Fatalf("%s: no export line in %s", name, logs)
		}
		for _, l := range lines {
			if !strings.Contains(l, `"kind":"pdf"`) {
				t.Errorf("%s: line %s is not a pdf's", name, l)
			}
		}
		for _, v := range []string{"Sam Lee", "felt fine", "queasy", "Nausea", "nausea", "Ozempic", "Left thigh",
			"2026-08-04", "2026-11-02", "2027-11-02", "4 Aug 2026"} {
			if strings.Contains(logs, v) {
				t.Errorf("%s: the log holds %q", name, v)
			}
		}
	}
	for outcome, logs := range map[string]string{"made": e.log.String(), "running": e.log.String(), "too_large": small.log.String()} {
		if !slices.ContainsFunc(exportLines(logs), func(l string) bool { return strings.Contains(l, `"outcome":"`+outcome+`"`) }) {
			t.Errorf("no pdf export line with outcome %s", outcome)
		}
	}
}
