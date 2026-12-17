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
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/davcs86/glpbuddy/api/internal/constants"
	"github.com/davcs86/glpbuddy/api/internal/pdf/pdftest"
	"github.com/davcs86/glpbuddy/api/internal/service"
	"github.com/davcs86/glpbuddy/api/internal/units"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

// recapEnv is Sam Lee signed in, with a profile in Madrid and the clock at 2 Nov 2026 10:00 UTC.
func recapEnv(t *testing.T, opts ...service.Option) (env, *clock, string) {
	t.Helper()
	c := &clock{t: utc("2026-11-02 10:00")}
	e := newEnv(t, append([]service.Option{service.WithClock(c.now)}, opts...)...)
	_, tk := e.signIn(t, "sam", "member")
	s := settings("Europe/Madrid")
	s.DisplayName = "Sam Lee"
	if _, err := e.client.CreateProfile(context.Background(), as(tk, &apiv1.CreateProfileRequest{Settings: s})); err != nil {
		t.Fatal(err)
	}
	return e, c, tk
}

func recapOf(t *testing.T, e env, tk string) *apiv1.GetRecapResponse {
	t.Helper()
	res, err := e.client.GetRecap(context.Background(), as(tk, &apiv1.GetRecapRequest{}))
	if err != nil {
		t.Fatalf("get recap: %v", err)
	}
	return res.Msg
}

func recapPdfOf(t *testing.T, e env, tk string) []byte {
	t.Helper()
	res, err := e.client.ExportRecapPdf(context.Background(), as(tk, &apiv1.ExportRecapPdfRequest{}))
	if err != nil {
		t.Fatalf("export recap pdf: %v", err)
	}
	return res.Msg.GetPdf()
}

func archive(t *testing.T, e env, tk, id string) {
	t.Helper()
	if _, err := e.client.ArchiveMedication(context.Background(), as(tk, &apiv1.ArchiveMedicationRequest{Id: id})); err != nil {
		t.Fatalf("archive: %v", err)
	}
}

// recapRecord is TestGetRecap's record: Ozempic on three amounts and two sites, an archived Rybelsus, four weights
// and side effects of six kinds.
func recapRecord(t *testing.T, e env, tk string) {
	t.Helper()
	oz := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	for _, d := range []struct {
		day    string
		amount int64
		site   apiv1.Site
	}{{"2026-09-03", 250, apiv1.Site_SITE_THIGH_LEFT}, {"2026-09-10", 250, apiv1.Site_SITE_THIGH_LEFT},
		{"2026-09-17", 250, apiv1.Site_SITE_THIGH_LEFT}, {"2026-09-24", 250, apiv1.Site_SITE_THIGH_LEFT},
		{"2026-10-01", 500, apiv1.Site_SITE_ABDOMEN_UPPER_LEFT}, {"2026-10-08", 500, apiv1.Site_SITE_ABDOMEN_UPPER_LEFT},
		{"2026-10-15", 500, apiv1.Site_SITE_ABDOMEN_UPPER_LEFT}, {"2026-10-22", 500, apiv1.Site_SITE_ABDOMEN_UPPER_LEFT},
		{"2026-10-29", 1000, apiv1.Site_SITE_THIGH_LEFT}} {
		logDose(t, e, tk, doseAt(oz.GetId(), utc(d.day+" 07:00"), d.amount, d.site))
	}
	ry := addMed(t, e, tk, catalogMed("semaglutide-oral", "Rybelsus"))
	logDose(t, e, tk, doseAt(ry.GetId(), utc("2026-10-01 06:00"), 3000, apiv1.Site_SITE_UNSPECIFIED))
	archive(t, e, tk, ry.GetId())
	for _, w := range []struct {
		day   string
		grams int64
	}{{"2026-09-01", 85000}, {"2026-09-20", 83000}, {"2026-10-15", 81500}, {"2026-11-01", 82000}} {
		logWeight(t, e, tk, weighed(utc(w.day+" 06:00"), grams(w.grams)))
	}
	for i, b := range []apiv1.BuiltinEffect{apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA, apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA,
		apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA, apiv1.BuiltinEffect_BUILTIN_EFFECT_FATIGUE, apiv1.BuiltinEffect_BUILTIN_EFFECT_FATIGUE,
		apiv1.BuiltinEffect_BUILTIN_EFFECT_HEADACHE, apiv1.BuiltinEffect_BUILTIN_EFFECT_DIZZINESS,
		apiv1.BuiltinEffect_BUILTIN_EFFECT_BLOATING, apiv1.BuiltinEffect_BUILTIN_EFFECT_BURPING} {
		logEffects(t, e, tk, effectAt(utc("2026-09-04 08:00").Add(time.Duration(i)*time.Hour), b))
	}
}

func effectWords(effects []*apiv1.EffectCount) []string {
	var out []string
	for _, c := range effects {
		out = append(out, fmt.Sprintf("%v %d", c.GetEffect().GetBuiltin(), c.GetCount()))
	}
	return out
}

func TestGetRecap(t *testing.T) {
	e, _, tk := recapEnv(t)
	recapRecord(t, e, tk)
	r := recapOf(t, e, tk)
	if !r.GetEnough() || r.GetStartDate() != "2026-09-03" || r.GetWeeks() != 8 {
		t.Fatalf("enough %v, start %q, weeks %d; want true, 2026-09-03, 8", r.GetEnough(), r.GetStartDate(), r.GetWeeks())
	}
	w := r.GetWeight()
	change := [2]int64{-3000, units.FromGrams(82000).CentiPounds - units.FromGrams(85000).CentiPounds}
	if mass(w.GetStarting())[0] != 85000 || mass(w.GetCurrent())[0] != 82000 || mass(w.GetLowest())[0] != 81500 ||
		mass(w.GetChange()) != change {
		t.Fatalf("weight %v, want 85000, 82000, 81500 and %v", w, change)
	}
	meds := r.GetMedications()
	if len(meds) != 2 || r.GetMoreMedications() != 0 {
		t.Fatalf("medications %v, more %d; want two", meds, r.GetMoreMedications())
	}
	oz, ry := meds[0], meds[1]
	if oz.GetName() != "Ozempic" || oz.GetUnit() != "mg" || oz.GetArchived() || oz.GetFirstDoseDate() != "2026-09-03" ||
		oz.GetDoses() != 9 || oz.GetCurrentAmountMinor() != 1000 || !slices.Equal(oz.GetStepsMinor(), []int64{250, 500, 1000}) ||
		oz.GetEarlierSteps() || oz.GetMedicationId() == "" {
		t.Errorf("Ozempic %v", oz)
	}
	if ry.GetName() != "Rybelsus" || !ry.GetArchived() || ry.GetFirstDoseDate() != "2026-10-01" || ry.GetDoses() != 1 ||
		ry.GetCurrentAmountMinor() != 3000 || !slices.Equal(ry.GetStepsMinor(), []int64{3000}) {
		t.Errorf("Rybelsus %v", ry)
	}
	if !r.GetHasInjections() || r.GetSitesUsed() != 2 || r.GetSitesTotal() != 8 {
		t.Errorf("sites: injections %v, used %d of %d; want true, 2 of 8", r.GetHasInjections(), r.GetSitesUsed(), r.GetSitesTotal())
	}
	want := []string{"BUILTIN_EFFECT_NAUSEA 3", "BUILTIN_EFFECT_FATIGUE 2", "BUILTIN_EFFECT_BLOATING 1",
		"BUILTIN_EFFECT_BURPING 1", "BUILTIN_EFFECT_HEADACHE 1"}
	if got := effectWords(r.GetTopEffects()); !slices.Equal(got, want) {
		t.Errorf("top effects %q, want %q", got, want)
	}
	if r.GetMaintenance() != nil {
		t.Errorf("maintenance %v while it is off", r.GetMaintenance())
	}
}

func TestRecapNotEnough(t *testing.T) {
	e, _, tk := recapEnv(t)
	logWeight(t, e, tk, weighed(utc("2026-10-01 06:00"), grams(85000)))
	addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	if r := recapOf(t, e, tk); !proto.Equal(r, &apiv1.GetRecapResponse{}) {
		t.Fatalf("recap without a dose %v, want nothing set", r)
	}
	_, other := e.signIn(t, "ana", "member")
	if r := recapOf(t, e, other); !proto.Equal(r, &apiv1.GetRecapResponse{}) {
		t.Fatalf("recap without a profile %v, want nothing set", r)
	}
}

func TestRecapNoWeight(t *testing.T) {
	e, _, tk := recapEnv(t)
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	logDose(t, e, tk, doseAt(med.GetId(), utc("2026-10-01 07:00"), 250, apiv1.Site_SITE_THIGH_LEFT))
	r := recapOf(t, e, tk)
	if !r.GetEnough() || r.GetWeight() != nil || r.GetStartDate() != "2026-10-01" || r.GetWeeks() != 4 ||
		len(r.GetMedications()) != 1 || r.GetSitesUsed() != 1 || r.GetSitesTotal() != 8 {
		t.Fatalf("recap %v, want enough without a weight", r)
	}
}

func putSites(t *testing.T, e env, tk string, off ...apiv1.Site) {
	t.Helper()
	var on []apiv1.Site
	for _, s := range []apiv1.Site{apiv1.Site_SITE_ABDOMEN_UPPER_LEFT, apiv1.Site_SITE_ABDOMEN_UPPER_RIGHT,
		apiv1.Site_SITE_ABDOMEN_LOWER_LEFT, apiv1.Site_SITE_ABDOMEN_LOWER_RIGHT, apiv1.Site_SITE_THIGH_LEFT,
		apiv1.Site_SITE_THIGH_RIGHT, apiv1.Site_SITE_ARM_LEFT_BACK, apiv1.Site_SITE_ARM_RIGHT_BACK} {
		if !slices.Contains(off, s) {
			on = append(on, s)
		}
	}
	if _, err := e.client.PutSiteSettings(context.Background(), as(tk, &apiv1.PutSiteSettingsRequest{Enabled: on})); err != nil {
		t.Fatal(err)
	}
}

func TestRecapSitesCountDisabledUsedSites(t *testing.T) {
	e, _, tk := recapEnv(t)
	recapRecord(t, e, tk)
	putSites(t, e, tk, apiv1.Site_SITE_THIGH_LEFT)
	if r := recapOf(t, e, tk); r.GetSitesTotal() != 8 || r.GetSitesUsed() != 2 {
		t.Fatalf("a used site switched off: %d of %d, want 2 of 8", r.GetSitesUsed(), r.GetSitesTotal())
	}
	putSites(t, e, tk, apiv1.Site_SITE_THIGH_LEFT, apiv1.Site_SITE_THIGH_RIGHT)
	if r := recapOf(t, e, tk); r.GetSitesTotal() != 7 || r.GetSitesUsed() != 2 {
		t.Fatalf("an unused site switched off too: %d of %d, want 2 of 7", r.GetSitesUsed(), r.GetSitesTotal())
	}

	e, _, tk = recapEnv(t)
	pill := addMed(t, e, tk, catalogMed("semaglutide-oral", "Rybelsus"))
	logDose(t, e, tk, doseAt(pill.GetId(), utc("2026-10-01 06:00"), 3000, apiv1.Site_SITE_UNSPECIFIED))
	if r := recapOf(t, e, tk); r.GetHasInjections() || r.GetSitesUsed() != 0 || r.GetSitesTotal() != 0 {
		t.Fatalf("only a pill: injections %v, %d of %d; want none", r.GetHasInjections(), r.GetSitesUsed(), r.GetSitesTotal())
	}
}

func TestRecapMaintenanceDays(t *testing.T) {
	e, c, tk := recapEnv(t)
	pill := addMed(t, e, tk, catalogMed("semaglutide-oral", "Rybelsus"))
	logDose(t, e, tk, doseAt(pill.GetId(), utc("2026-09-01 06:00"), 3000, apiv1.Site_SITE_UNSPECIFIED))
	c.set(utc("2026-10-04 11:30")) // 00:30 on 5 Oct in Auckland, still 4 Oct in UTC
	p := mustUpdate(t, e, tk, withBand(settings("Pacific/Auckland"), grams(80000), halfGrams(2000)))
	c.set(utc("2026-11-02 10:00"))
	// Local times in Auckland (UTC+13): "2026-10-05 09:00" is 20:00 UTC on 4 Oct.
	nz, err := time.LoadLocation("Pacific/Auckland")
	if err != nil {
		t.Fatal(err)
	}
	local := func(s string) time.Time {
		at, err := time.ParseInLocation("2006-01-02 15:04", s, nz)
		if err != nil {
			t.Fatal(err)
		}
		return at
	}
	for _, w := range []struct {
		at    string
		grams int64
	}{
		{"2026-10-04 23:00", 80000}, // before the date: counts neither way
		{"2026-10-05 09:00", 79000}, {"2026-10-06 09:00", 85000}, {"2026-10-07 23:30", 81000},
		{"2026-10-08 09:00", 76000}, {"2026-10-09 09:00", 80000},
		{"2026-10-10 08:00", 90000}, {"2026-10-10 20:00", 80500}, // the day's last entry is inside
		{"2026-10-11 09:00", 78000}, {"2026-10-12 09:00", 82000}, {"2026-10-13 09:00", 84000},
		{"2026-10-14 00:30", 80000}, // 11:30 UTC on 13 Oct
	} {
		logWeight(t, e, tk, weighed(local(w.at), grams(w.grams)))
	}
	m := recapOf(t, e, tk).GetMaintenance()
	if m.GetSinceDate() != "2026-10-05" || m.GetWeeks() != 4 || m.GetWeighedDays() != 10 || m.GetInsidePercent() != 70 ||
		mass(m.GetLow()) != mass(p.GetMaintenance().GetLow()) || mass(m.GetHigh()) != mass(p.GetMaintenance().GetHigh()) {
		t.Fatalf("maintenance %v, want since 2026-10-05, 4 weeks, 10 days, 70%%, the band's edges", m)
	}
}

func TestRecapPdf(t *testing.T) {
	e, _, tk := recapEnv(t)
	recapRecord(t, e, tk)
	b := recapPdfOf(t, e, tk)
	pages := pdftest.PageTexts(t, b)
	want := []string{"Sam Lee", "Recap", "Made 2 Nov 2026", "Since 3 Sep 2026 · 8 weeks",
		"Weight", "Started at 85 kg · now 82 kg · lowest 81.5 kg · change −3 kg",
		"Medications", "Ozempic: first dose 3 Sep 2026 · 9 doses · now 1 mg", "Rybelsus: first dose 1 Oct 2026 · 1 dose · archived",
		"Dose steps", "Ozempic: 0.25 mg", "0.5 mg", "1 mg", "Rybelsus: 3 mg",
		"Sites", "2 of your 8 sites used",
		"Side effects", "Most logged: Nausea 3 · Fatigue 2 · Bloating 1 · Burping 1 · Headache 1",
		pdfFooter + " · Page 1 of 1"}
	if len(pages) != 1 || !slices.Equal(pages[0], want) {
		t.Fatalf("texts\n%q\nwant\n%q", pages, want)
	}
	// The steps' "→" are drawn: two between Ozempic's three amounts.
	if got := pdftest.Arrows(t, b); !slices.Equal(got, []int{2}) {
		t.Fatalf("arrows %v, want [2]", got)
	}
	for _, s := range pages[0] {
		for _, praise := range []string{"great", "congrat", "journey", "well done"} {
			if strings.Contains(strings.ToLower(s), praise) {
				t.Errorf("%q praises", s)
			}
		}
	}
}

func TestRecapPdfWordsInMaintenance(t *testing.T) {
	e, _, tk := recapEnv(t)
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	logDose(t, e, tk, doseAt(med.GetId(), utc("2026-10-26 07:00"), 250, apiv1.Site_SITE_THIGH_LEFT))
	mustUpdate(t, e, tk, withBand(settings("Europe/Madrid"), grams(80000), halfGrams(2000)))
	texts := flatTexts(pdftest.PageTexts(t, recapPdfOf(t, e, tk)))
	for _, s := range []string{"Since 26 Oct 2026 · 1 week", "No weight yet", "Ozempic: first dose 26 Oct 2026 · 1 dose · now 0.25 mg",
		"0.25 mg", "1 of your 8 sites used", "None logged", "Maintenance", "0 weeks"} {
		if !slices.Contains(texts, s) {
			t.Errorf("no %q in %q", s, texts)
		}
	}
	logWeight(t, e, tk, weighed(utc("2026-11-02 06:00"), grams(80000)))
	texts = flatTexts(pdftest.PageTexts(t, recapPdfOf(t, e, tk)))
	if !slices.Contains(texts, "0 weeks · inside the band on 100% of days") {
		t.Errorf("no maintenance share in %q", texts)
	}
}

// runesOf is n runes of glyph after prefix.
func runesOf(prefix, glyph string, n int) string {
	return string([]rune(prefix + strings.Repeat(glyph, n))[:n])
}

// bulkDoses writes n doses of medID straight to the database, 12 hours apart from at, alternating the widest amounts.
func bulkDoses(t *testing.T, e env, userID, medID string, at time.Time, n int) {
	t.Helper()
	if _, err := e.db.Writer().Exec(`WITH RECURSIVE k(n) AS (SELECT 0 UNION ALL SELECT n + 1 FROM k WHERE n < ? - 1)
		INSERT INTO doses (id, user_id, medication_id, taken_at, amount_minor, site, created_at, updated_at)
		SELECT ? || '-' || n, ?, ?, ? + n * 43200, 999999999 - n % 2, 'thigh_left', ?, ? FROM k`,
		n, medID, userID, medID, at.Unix(), at.Unix(), at.Unix()); err != nil {
		t.Fatal(err)
	}
}

// bulkEffects writes n entries of an own side effect straight to the database, an hour apart from at.
func bulkEffects(t *testing.T, e env, userID, typeID string, at time.Time, n int) {
	t.Helper()
	if _, err := e.db.Writer().Exec(`WITH RECURSIVE k(n) AS (SELECT 0 UNION ALL SELECT n + 1 FROM k WHERE n < ? - 1)
		INSERT INTO side_effects (id, user_id, occurred_at, type_id, created_at, updated_at)
		SELECT ? || '-' || n, ?, ? + n * 3600, ?, ?, ? FROM k`, n, typeID, userID, at.Unix(), typeID, at.Unix(), at.Unix()); err != nil {
		t.Fatal(err)
	}
}

// TestRecapPdfIsOnePage draws the longest recap a valid record makes: 60-character names of wide glyphs, the widest
// amounts, 1095 doses over 156 weeks, five 40-character effects logged 1000 times, a st_lb profile and maintenance.
func TestRecapPdfIsOnePage(t *testing.T) {
	// Decomposed Latin, Vietnamese with stacked marks, and an emoji joined by U+200D, as well as wide glyphs.
	for _, glyph := range []string{"Mw", "Щ", "Ǆ", "—", "W", "Jose\u0301 Garci\u0301a ",
		"Thuo\u0302\u0301c tie\u0302m Nguye\u0302\u0303n Thi\u0323 Ho\u0302\u0300ng ", "Sam \U0001F469\u200d\u2695\ufe0f "} {
		t.Run(glyph, func(t *testing.T) {
			e, c, tk := recapEnv(t)
			userID := userNamed(t, e, "sam")
			first := utc("2023-11-06 07:00")
			c.set(first)
			s := withBand(settings("Europe/Madrid"), grams(80000), halfGrams(2000))
			s.DisplayName, s.WeightUnit = runesOf("", glyph, 60), apiv1.WeightUnit_WEIGHT_UNIT_ST_LB
			mustUpdate(t, e, tk, s)
			c.set(utc("2026-11-02 10:00"))
			for i := range constants.MaxRecapMedications + 2 {
				med := addMed(t, e, tk, customMed(runesOf(fmt.Sprint(i), glyph, 60), apiv1.Route_ROUTE_INJECTION, "units"))
				bulkDoses(t, e, userID, med.GetId(), first.Add(time.Duration(i)*time.Minute), 1095)
				if i < 2 {
					archive(t, e, tk, med.GetId())
				}
			}
			var names []string
			for i := range constants.RecapTopEffects {
				names = append(names, runesOf(fmt.Sprint(i), glyph, 40))
			}
			for _, ty := range putTypes(t, e, tk, names...) {
				bulkEffects(t, e, userID, ty.GetId(), utc("2024-01-01 08:00"), 1000)
			}
			logWeight(t, e, tk, weighed(utc("2023-11-01 06:00"), centiPounds(99999)))
			logWeight(t, e, tk, weighed(utc("2026-11-01 06:00"), centiPounds(88888)))
			r := recapOf(t, e, tk)
			if r.GetWeeks() != 156 || len(r.GetMedications()) != constants.MaxRecapMedications || r.GetMoreMedications() != 2 {
				t.Fatalf("%d weeks, %d medications and %d more; want 156, %d and 2", r.GetWeeks(), len(r.GetMedications()),
					r.GetMoreMedications(), constants.MaxRecapMedications)
			}
			for _, m := range r.GetMedications() {
				if len(m.GetStepsMinor()) != constants.MaxRecapSteps || !m.GetEarlierSteps() || m.GetArchived() || m.GetDoses() != 1095 {
					t.Fatalf("medication %v, want 1095 doses, the last %d steps, and only the most recent (active) ones", m,
						constants.MaxRecapSteps)
				}
			}
			if r.GetMaintenance().GetWeeks() != 156 || r.GetMaintenance().GetWeighedDays() == 0 {
				t.Fatalf("maintenance %v, want 156 weeks with a weighed day", r.GetMaintenance())
			}
			pages := pdftest.PageTexts(t, recapPdfOf(t, e, tk))
			if len(pages) != 1 {
				t.Fatalf("%d pages, want 1: %q", len(pages), pages)
			}
			all := strings.Join(pages[0], " ")
			for _, want := range []string{"and 2 more", "1095 doses", "Since 6 Nov 2023 · 156 weeks",
				"156 weeks · inside the band on 0% of days", "999999.999 units"} {
				if !strings.Contains(all, want) {
					t.Errorf("no %q in %q", want, pages[0])
				}
			}
		})
	}
}

func TestRecapPdfRefusals(t *testing.T) {
	e := newEnv(t)
	_, tk := e.signIn(t, "ana", "member")
	_, err := e.client.ExportRecapPdf(context.Background(), as(tk, &apiv1.ExportRecapPdfRequest{}))
	wantExportRefusal(t, "no profile", err, connect.CodeFailedPrecondition, "no_profile")
	if _, err := e.client.CreateProfile(context.Background(), as(tk, &apiv1.CreateProfileRequest{Settings: settings("UTC")})); err != nil {
		t.Fatal(err)
	}
	_, err = e.client.ExportRecapPdf(context.Background(), as(tk, &apiv1.ExportRecapPdfRequest{}))
	wantExportRefusal(t, "no dose", err, connect.CodeFailedPrecondition, "no_recap")
}

// heldExport is an env whose next export, once held is set, waits in the guard until release is closed.
func heldExport(t *testing.T) (env, string, *atomic.Bool, chan struct{}, chan struct{}) {
	t.Helper()
	entered, release := make(chan struct{}), make(chan struct{})
	held := &atomic.Bool{}
	e, _, tk := recapEnv(t, service.WithExportHook(func(ctx context.Context) {
		if held.CompareAndSwap(true, false) {
			close(entered)
			<-release
		}
	}))
	recapRecord(t, e, tk)
	return e, tk, held, entered, release
}

func TestRecapPdfSharesTheExportGuard(t *testing.T) {
	e, tk, held, entered, release := heldExport(t)
	held.Store(true)
	done := make(chan error, 1)
	go func() {
		_, err := e.client.ExportRecord(context.Background(), as(tk, &apiv1.ExportRecordRequest{Format: apiv1.RecordFormat_RECORD_FORMAT_JSON}))
		done <- err
	}()
	<-entered
	_, err := e.client.ExportRecapPdf(context.Background(), as(tk, &apiv1.ExportRecapPdfRequest{}))
	wantExportRefusal(t, "a recap while the record is exported", err, connect.CodeResourceExhausted, "export_running")
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if b := recapPdfOf(t, e, tk); !strings.HasPrefix(string(b), "%PDF-") {
		t.Fatalf("after release: %q", b[:min(len(b), 8)])
	}
}

func TestRecapHoldsOnlyTheCallersRecord(t *testing.T) {
	e, _, ana := recapEnv(t)
	recapRecord(t, e, ana)
	_, ben := e.signIn(t, "ben", "member")
	s := settings("UTC")
	s.DisplayName = "Ben Other"
	if _, err := e.client.CreateProfile(context.Background(), as(ben, &apiv1.CreateProfileRequest{Settings: s})); err != nil {
		t.Fatal(err)
	}
	pill := addMed(t, e, ben, customMed("Ben's pill", apiv1.Route_ROUTE_ORAL, "mg"))
	logDose(t, e, ben, doseAt(pill.GetId(), utc("2026-08-01 06:00"), 7000, apiv1.Site_SITE_UNSPECIFIED))
	ty := putTypes(t, e, ben, "Ben's effect")
	for range 9 {
		logEffects(t, e, ben, ownAt(utc("2026-08-02 06:00"), ty[0].GetId()))
	}
	logWeight(t, e, ben, weighed(utc("2026-08-01 06:00"), grams(50000)))
	raw, err := protojson.Marshal(recapOf(t, e, ana))
	if err != nil {
		t.Fatal(err)
	}
	texts := strings.Join(flatTexts(pdftest.PageTexts(t, recapPdfOf(t, e, ana))), " ")
	for _, v := range []string{"Ben Other", "Ben's effect", "Ben's pill", pill.GetId(), ty[0].GetId(), "50000", "50 kg", "Aug"} {
		if strings.Contains(string(raw), v) || strings.Contains(texts, v) {
			t.Errorf("ana's recap holds ben's %q", v)
		}
	}
}

func TestRecapLogsCarryNoValue(t *testing.T) {
	e, tk, held, entered, release := heldExport(t)
	recapPdfOf(t, e, tk)
	held.Store(true)
	done := make(chan error, 1)
	go func() {
		_, err := e.client.ExportRecapPdf(context.Background(), as(tk, &apiv1.ExportRecapPdfRequest{}))
		done <- err
	}()
	<-entered
	_, err := e.client.ExportRecapPdf(context.Background(), as(tk, &apiv1.ExportRecapPdfRequest{}))
	wantExportRefusal(t, "a second recap", err, connect.CodeResourceExhausted, "export_running")
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	logs := e.log.String()
	lines := exportLines(logs)
	if len(lines) != 3 {
		t.Fatalf("export lines %q, want three", lines)
	}
	for _, l := range lines {
		if !strings.Contains(l, `"kind":"recap"`) {
			t.Errorf("line %s is not of kind recap", l)
		}
	}
	for _, outcome := range []string{"made", "running"} {
		if !strings.Contains(logs, `"outcome":"`+outcome+`"`) {
			t.Errorf("no recap line with outcome %s", outcome)
		}
	}
	for _, v := range []string{"Sam Lee", "Ozempic", "Rybelsus", "Nausea", "nausea", "81500", "85000", "2026-09-03", "3 Sep"} {
		if strings.Contains(logs, v) {
			t.Errorf("the log holds %q", v)
		}
	}
}
