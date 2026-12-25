package service

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/davcs86/homelab-tenant-kit/go/rpc"

	"github.com/davcs86/glpbuddy/api/internal/constants"
	"github.com/davcs86/glpbuddy/api/internal/insights"
	"github.com/davcs86/glpbuddy/api/internal/pdf"
	"github.com/davcs86/glpbuddy/api/internal/schedule"
	"github.com/davcs86/glpbuddy/api/internal/store"
	"github.com/davcs86/glpbuddy/api/internal/units"
	"github.com/davcs86/glpbuddy/api/internal/weight"
	"github.com/davcs86/glpbuddy/api/internal/words"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

// The PDF's fixed words (the export page spec, open question 12 of plan 10).
const (
	pdfTitle        = "glpbuddy record"
	pdfFooter       = "Recorded by the person named above in glpbuddy. Not a medical record."
	nothingRecorded = "Nothing recorded"
	levelAxisShare  = "% of each medication’s peak in this range"
)

// errTooManyRows: a PDF section holds more rows than it may draw.
var errTooManyRows = errors.New("service: a PDF section has too many rows")

// flat puts free text on one line: the fonts print a line break or a tab as "?".
var flat = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ", "\t", " ").Replace

// pdfRange is the PDF's dates in the person's zone and the instants [start, end) they cover.
type pdfRange struct {
	loc        *time.Location
	from, to   schedule.Date
	start, end time.Time
}

type pdfSectionDraw func(s *Service, ctx context.Context, d *pdf.Doc, r pdfRange, notes bool) error

// pdfSections are the sections in the export page's order, each with its tick label as its title.
var pdfSections = []struct {
	section apiv1.PdfSection
	title   string
	draw    pdfSectionDraw
}{
	{apiv1.PdfSection_PDF_SECTION_MEDICATIONS, "Medications and schedules", (*Service).pdfMedications},
	{apiv1.PdfSection_PDF_SECTION_DOSES, "Dose history", (*Service).pdfDoses},
	{apiv1.PdfSection_PDF_SECTION_WEIGHT, "Weight", (*Service).pdfWeight},
	{apiv1.PdfSection_PDF_SECTION_SIDE_EFFECTS, "Side effects", (*Service).pdfSideEffects},
	{apiv1.PdfSection_PDF_SECTION_INTAKE, "Intake", (*Service).pdfIntake},
	{apiv1.PdfSection_PDF_SECTION_LEVEL, "Estimated level", (*Service).pdfLevel},
}

// clinicianPdf draws the caller's record over [from, to]: the header, then the sections asked, in the page's order.
func (s *Service) clinicianPdf(ctx context.Context, from, to schedule.Date, sections []apiv1.PdfSection, notes bool) (*pdf.Doc, error) {
	p, err := store.GetProfile(ctx, s.db, caller(ctx))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, rpc.Refuse(connect.CodeFailedPrecondition, "no_profile")
	}
	if err != nil {
		return nil, err
	}
	loc, err := store.ZoneOf(ctx, s.db, caller(ctx))
	if err != nil {
		return nil, err
	}
	r := pdfRange{loc: loc, from: from, to: to, start: weight.Midnight(from, loc), end: weight.Midnight(to.AddDays(1), loc)}
	now := s.now()
	d := pdf.New(now, pdfTitle, pdfFooter)
	d.Header(flat(p.DisplayName), words.Date(from)+" to "+words.Date(to), "Made "+words.Date(schedule.DateOf(now, loc)))
	for _, sec := range pdfSections {
		if !slices.Contains(sections, sec.section) {
			continue
		}
		d.Heading(sec.title)
		if err := sec.draw(s, ctx, d, r, notes); err != nil {
			return nil, err
		}
	}
	return d, nil
}

func medicationName(m store.Medication) string { return flat(medicationMsg(m).GetName()) }

// medicationNames is every medication of the caller's by id, archived included.
func (s *Service) medicationNames(ctx context.Context) (map[string]string, error) {
	meds, err := store.ListMedications(ctx, s.db, caller(ctx), true)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(meds))
	for _, m := range meds {
		out[m.ID] = medicationName(m)
	}
	return out, nil
}

func clockOf(t time.Time, loc *time.Location) string { return t.In(loc).Format("15:04") }

// withNote adds the "Note" column when notes are asked for.
func withNote(cols []pdf.Col, notes bool) []pdf.Col {
	if notes {
		return append(cols, pdf.Col{Title: "Note", Width: 50})
	}
	return cols
}

// every is the schedule's line: "Every 7 days at 09:00", "Every day at 08:00".
func every(intervalDays, clockMinutes int) string {
	at := fmt.Sprintf("%02d:%02d", clockMinutes/60, clockMinutes%60)
	if intervalDays == 1 {
		return "Every day at " + at
	}
	return fmt.Sprintf("Every %d days at %s", intervalDays, at)
}

// planWords is the plan as design spec 7.3 words it: "0.25 mg for 4 doses, then 0.5 mg for 4 doses, then 1 mg".
func planWords(steps []schedule.Step, unit string) string {
	parts := make([]string, 0, len(steps))
	for _, st := range steps {
		text := words.Amount(st.AmountMinor, unit)
		switch {
		case st.Doses == 1:
			text += " for 1 dose"
		case st.Doses > 1:
			text += fmt.Sprintf(" for %d doses", st.Doses)
		}
		parts = append(parts, text)
	}
	return strings.Join(parts, ", then ")
}

// pdfMedications lists every active medication and every archived one with a dose in the range, with its schedule.
func (s *Service) pdfMedications(ctx context.Context, d *pdf.Doc, r pdfRange, _ bool) error {
	userID := caller(ctx)
	meds, err := store.ListMedications(ctx, s.db, userID, true)
	if err != nil {
		return err
	}
	shown := 0
	for _, m := range meds {
		if m.Archived {
			in, err := store.DoseAmountsIn(ctx, s.db, userID, m.ID, r.start.Unix(), r.end.Unix(), 1)
			if err != nil {
				return err
			}
			if len(in) == 0 {
				continue
			}
		}
		shown++
		d.Paragraph(fmt.Sprintf("%s, %s, in %s", medicationName(m), words.Route(m.Route), m.Unit))
		if m.Archived {
			d.Paragraph("Archived")
			continue
		}
		sc, err := store.GetSchedule(ctx, s.db, userID, m.ID)
		if errors.Is(err, sql.ErrNoRows) {
			d.Paragraph("No schedule")
			continue
		}
		if err != nil {
			return err
		}
		parts := []string{every(sc.IntervalDays, sc.ClockMinutes), planWords(sc.Steps, m.Unit)}
		if len(sc.Steps) > 1 {
			parts = append(parts, fmt.Sprintf("Now on step %d of %d", sc.Current().Step, len(sc.Steps)))
		}
		if sc.Paused {
			parts = append(parts, "Paused")
		}
		d.Paragraph(strings.Join(parts, " · "))
	}
	if shown == 0 {
		d.Paragraph(nothingRecorded)
	}
	return nil
}

// pdfDoses is the dose history, oldest first.
func (s *Service) pdfDoses(ctx context.Context, d *pdf.Doc, r pdfRange, notes bool) error {
	start, end := r.start.Unix(), r.end.Unix()
	doses, err := store.ListDoses(ctx, s.db, caller(ctx), store.Range{From: &start, To: &end}, constants.MaxPdfRowsPerSection+1)
	if err != nil {
		return err
	}
	if len(doses) > constants.MaxPdfRowsPerSection {
		return errTooManyRows
	}
	if len(doses) == 0 {
		d.Paragraph(nothingRecorded)
		return nil
	}
	names, err := s.medicationNames(ctx)
	if err != nil {
		return err
	}
	slices.Reverse(doses)
	rows := make([][]string, 0, len(doses))
	for _, dose := range doses {
		at := timeUnix(dose.TakenAt)
		row := []string{words.Date(schedule.DateOf(at, r.loc)), clockOf(at, r.loc), names[dose.MedicationID],
			words.Amount(dose.AmountMinor, dose.Unit), words.Site(dose.Site)}
		if notes {
			row = append(row, flat(dose.Note))
		}
		rows = append(rows, row)
	}
	d.Table(withNote([]pdf.Col{{Title: "Date", Width: 26}, {Title: "Time", Width: 14}, {Title: "Medication", Width: 40},
		{Title: "Amount", Width: 22}, {Title: "Site", Width: 40}}, notes), rows)
	return nil
}

// ticksFor is the UI's axis (ui/src/lib/chart.ts): a rounded low and high and the ticks between, four or so.
func ticksFor(lo, hi float64) (low, high float64, ticks []float64) {
	if hi-lo < 1 {
		lo, hi = lo-0.5, hi+0.5
	}
	raw := (hi - lo) / 3
	step := 200.0
	for _, st := range []float64{0.02, 0.05, 0.1, 0.2, 0.5, 1, 2, 5, 10, 20, 50, 100} {
		if st >= raw {
			step = st
			break
		}
	}
	low, high = math.Floor(lo/step)*step, math.Ceil(hi/step)*step
	for v := low; v <= high+step/2; v += step {
		ticks = append(ticks, math.Round(v*100)/100)
	}
	return low, high, ticks
}

func tenths(v float64) string { return strconv.FormatFloat(math.Round(v*10)/10, 'f', -1, 64) }

// weightTick is a weight axis label, as the UI's formatTick with the pounds named.
func weightTick(v float64, unit string) string {
	switch unit {
	case "kg", "lb":
		return tenths(v) + " " + unit
	}
	st := math.Floor(v / 14)
	return fmt.Sprintf("%.0f st %s lb", st, tenths(v-st*14))
}

var weightAxis = map[string]string{"kg": "kg", "lb": "lb", "st_lb": "st and lb"}

// dayIndex is how many days d is after from.
func dayIndex(from, d schedule.Date) float64 {
	return weight.Midnight(d, time.UTC).Sub(weight.Midnight(from, time.UTC)).Hours() / 24
}

// pdfWeight is the weight chart, coloured by the dose in effect of the weight page's default medication, and a
// table of each day with a weight.
func (s *Service) pdfWeight(ctx context.Context, d *pdf.Doc, r pdfRange, notes bool) error {
	userID := caller(ctx)
	p, err := store.GetProfile(ctx, s.db, userID)
	if err != nil {
		return err
	}
	stored, err := store.WeightsBetween(ctx, s.db, userID,
		weight.Midnight(r.from.AddDays(1-constants.WeightTrendDays), r.loc).Unix(), r.end.Unix())
	if err != nil {
		return err
	}
	byID := map[string]store.Weight{}
	entries := make([]weight.Entry, 0, len(stored))
	for _, w := range stored {
		byID[w.ID] = w
		entries = append(entries, weight.Entry{ID: w.ID, At: timeUnix(w.MeasuredAt), Grams: w.Grams})
	}
	med, err := s.chartMedication(ctx, "")
	if err != nil {
		return err
	}
	var doses []weight.Dose
	if med.ID != "" {
		amounts, err := store.DoseAmounts(ctx, s.db, userID, med.ID, r.end.Unix())
		if err != nil {
			return err
		}
		for _, a := range amounts {
			doses = append(doses, weight.Dose{At: timeUnix(a.TakenAt), AmountMinor: a.AmountMinor})
		}
	}
	days := weight.Series(entries, doses, r.loc, r.from, r.to)
	if len(days) > constants.MaxPdfRowsPerSection {
		return errTooManyRows
	}
	if len(days) == 0 {
		d.Paragraph(nothingRecorded)
		return nil
	}
	d.Chart(weightChart(days, byID, doses, med, p.WeightUnit, r))
	rows := make([][]string, 0, len(days))
	for _, day := range days {
		w := byID[day.Entry.ID]
		dose := ""
		if day.DoseMinor > 0 {
			dose = words.Amount(day.DoseMinor, med.Unit)
		}
		row := []string{words.Date(day.Date), words.Mass(units.Mass{Grams: w.Grams, CentiPounds: w.CentiPounds}, p.WeightUnit, true),
			words.Mass(units.FromGrams(day.TrendGrams), p.WeightUnit, false), dose}
		if notes {
			row = append(row, flat(w.Note))
		}
		rows = append(rows, row)
	}
	d.Table(withNote([]pdf.Col{{Title: "Date", Width: 30}, {Title: "Weight", Width: 30}, {Title: "7-day trend", Width: 30},
		{Title: "Dose in effect", Width: 30}}, notes), rows)
	return nil
}

// weightChart joins the daily values in segments coloured by the rank of the dose in effect on the later day, as the
// weight page does, with the trend dashed and a mark at each change of dose.
func weightChart(days []weight.Day, byID map[string]store.Weight, doses []weight.Dose, med store.Medication, unit string,
	r pdfRange) pdf.Chart {
	plot := func(m units.Mass) float64 {
		if unit == "kg" {
			return float64(m.Grams) / 1000
		}
		return float64(m.CentiPounds) / 100
	}
	var amounts []int64
	for _, day := range days {
		if day.DoseMinor > 0 && !slices.Contains(amounts, day.DoseMinor) {
			amounts = append(amounts, day.DoseMinor)
		}
	}
	slices.Sort(amounts)
	coloured := med.ID != ""
	rank := func(day weight.Day) int { return slices.Index(amounts, day.DoseMinor) }
	style := func(rank int) (string, int) {
		switch {
		case !coloured:
			return "Weight", 0
		case rank < 0:
			return "Before the first dose", -1
		}
		return words.Amount(amounts[rank], med.Unit), rank % 8
	}
	point := func(day weight.Day) pdf.Point {
		w := byID[day.Entry.ID]
		return pdf.Point{X: dayIndex(r.from, day.Date), Y: plot(units.Mass{Grams: w.Grams, CentiPounds: w.CentiPounds})}
	}
	var series []pdf.Series
	ranks := []int{}
	add := func(rk int, pts ...pdf.Point) {
		if n := len(series); n > 0 && ranks[n-1] == rk && series[n-1].Points[len(series[n-1].Points)-1] == pts[0] {
			series[n-1].Points = append(series[n-1].Points, pts[1:]...)
			return
		}
		label, slot := style(rk)
		series = append(series, pdf.Series{Label: label, Slot: slot, Points: pts})
		ranks = append(ranks, rk)
	}
	if len(days) == 1 || rank(days[1]) != rank(days[0]) {
		add(rank(days[0]), point(days[0]))
	}
	for i := 1; i < len(days); i++ {
		add(rank(days[i]), point(days[i-1]), point(days[i]))
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, sr := range series {
		for _, pt := range sr.Points {
			lo, hi = min(lo, pt.Y), max(hi, pt.Y)
		}
	}
	if len(days) > 1 {
		trend := pdf.Series{Label: "7-day trend", Slot: -1, Dashed: true}
		for _, day := range days {
			y := plot(units.FromGrams(day.TrendGrams))
			trend.Points = append(trend.Points, pdf.Point{X: dayIndex(r.from, day.Date), Y: y})
			lo, hi = min(lo, y), max(hi, y)
		}
		series = append(series, trend)
	}
	low, high, values := ticksFor(lo, hi)
	c := pdf.Chart{Title: "Weight from " + words.Date(r.from) + " to " + words.Date(r.to), YLabel: weightAxis[unit],
		XMin: 0, XMax: max(dayIndex(r.from, r.to), 1), YMin: low, YMax: high, Series: series,
		XTicks: []pdf.Tick{{At: 0, Label: words.Date(r.from)}}}
	if r.to != r.from {
		c.XTicks = append(c.XTicks, pdf.Tick{At: dayIndex(r.from, r.to), Label: words.Date(r.to)})
	}
	for _, v := range values {
		c.YTicks = append(c.YTicks, pdf.Tick{At: v, Label: weightTick(v, unit)})
	}
	if coloured {
		c.Title += ", coloured by the dose of " + medicationName(med) + " in effect"
		for _, ch := range weight.DoseChanges(doses, r.loc, r.from, r.to) {
			c.Marks = append(c.Marks, pdf.Mark{X: dayIndex(r.from, ch.Date),
				Label: words.Amount(ch.AmountMinor, med.Unit) + " from " + words.Date(ch.Date)})
		}
	}
	return c
}

// daysAfter is how the pages say how long after a dose: calendar days in the person's zone.
func daysAfter(dose, d schedule.Date) string {
	switch n := int(dayIndex(dose, d)); n {
	case 0:
		return "the same day as"
	case 1:
		return "1 day after"
	default:
		return fmt.Sprintf("%d days after", n)
	}
}

// pdfSideEffects lists the side effects oldest first, then their counts by effect, most first.
func (s *Service) pdfSideEffects(ctx context.Context, d *pdf.Doc, r pdfRange, notes bool) error {
	userID := caller(ctx)
	found, err := store.SideEffectsBetween(ctx, s.db, userID, r.start.Unix(), r.end.Unix()-1, constants.MaxPdfRowsPerSection+1)
	if err != nil {
		return err
	}
	if len(found) > constants.MaxPdfRowsPerSection {
		return errTooManyRows
	}
	if len(found) == 0 {
		d.Paragraph(nothingRecorded)
		return nil
	}
	names, err := s.medicationNames(ctx)
	if err != nil {
		return err
	}
	effectWord := func(effect, typeName string) string {
		if effect != "" {
			return words.Effect(effect)
		}
		return flat(typeName)
	}
	rows := make([][]string, 0, len(found))
	for _, e := range found {
		at := timeUnix(e.OccurredAt)
		day := schedule.DateOf(at, r.loc)
		since := ""
		if e.Dose != nil {
			since = daysAfter(schedule.DateOf(timeUnix(e.Dose.TakenAt), r.loc), day) + " a dose of " + names[e.Dose.MedicationID]
		}
		row := []string{words.Date(day), clockOf(at, r.loc), effectWord(e.Effect, e.TypeName),
			words.Severity(e.Severity), since}
		if notes {
			row = append(row, flat(e.Note))
		}
		rows = append(rows, row)
	}
	d.Table(withNote([]pdf.Col{{Title: "Date", Width: 26}, {Title: "Time", Width: 14}, {Title: "Effect", Width: 40},
		{Title: "Severity", Width: 22}, {Title: "After", Width: 60}}, notes), rows)
	start, end := r.start.Unix(), r.end.Unix()
	counts, err := store.CountSideEffects(ctx, s.db, userID, store.Range{From: &start, To: &end})
	if err != nil {
		return err
	}
	slices.SortFunc(counts, func(a, b store.EffectCount) int {
		if c := cmp.Compare(b.Count, a.Count); c != 0 {
			return c
		}
		return compareEffects(a.Effect, a.TypeName, b.Effect, b.TypeName)
	})
	parts := make([]string, 0, len(counts))
	for _, c := range counts {
		parts = append(parts, fmt.Sprintf("%s %d", effectWord(c.Effect, c.TypeName), c.Count))
	}
	d.Paragraph("By effect: " + strings.Join(parts, " · "))
	return nil
}

// pdfIntake is the weekly averages of open question 8, then the daily targets when any is set.
func (s *Service) pdfIntake(ctx context.Context, d *pdf.Doc, r pdfRange, _ bool) error {
	userID := caller(ctx)
	start, end := r.start.Unix(), r.end.Unix()
	taken, err := store.ListIntakes(ctx, s.db, userID, store.Range{From: &start, To: &end}, s.insightsMax+1)
	if err != nil {
		return err
	}
	if len(taken) > s.insightsMax {
		return errTooManyRows
	}
	entries := make([]insights.IntakeEntry, 0, len(taken))
	for _, in := range taken {
		entries = append(entries, insights.IntakeEntry{At: timeUnix(in.At), Kind: in.Kind, Amount: in.Amount, CentiFloz: in.CentiFloz})
	}
	weeks := insights.Weekly(entries, r.loc, r.from, r.to)
	if len(weeks) == 0 {
		d.Paragraph(nothingRecorded)
		return nil
	}
	p, err := store.GetProfile(ctx, s.db, userID)
	if err != nil {
		return err
	}
	rows := make([][]string, 0, len(weeks))
	for _, w := range weeks {
		row := []string{words.Date(w.Start), "", "", ""}
		if w.ProteinGrams > 0 {
			row[1] = fmt.Sprintf("%d g", w.ProteinGrams)
		}
		if w.CaloriesKcal > 0 {
			row[2] = fmt.Sprintf("%d kcal", w.CaloriesKcal)
		}
		if w.WaterML > 0 || w.WaterCentiFloz > 0 {
			row[3] = words.Water(units.Volume{Millilitres: w.WaterML, CentiFluidOunces: w.WaterCentiFloz}, p.WaterUnit)
		}
		rows = append(rows, row)
	}
	d.Paragraph("Average per day with an entry.")
	d.Table([]pdf.Col{{Title: "Week of", Width: 30}, {Title: "Protein", Width: 30}, {Title: "Calories", Width: 30},
		{Title: "Water", Width: 30}}, rows)
	var targets []string
	if p.ProteinTargetGrams > 0 {
		targets = append(targets, fmt.Sprintf("protein %d g", p.ProteinTargetGrams))
	}
	if p.CaloriesTargetKcal > 0 {
		targets = append(targets, fmt.Sprintf("calories %d kcal", p.CaloriesTargetKcal))
	}
	if p.WaterTargetML > 0 {
		targets = append(targets, "water "+words.Water(units.Volume{Millilitres: p.WaterTargetML,
			CentiFluidOunces: p.WaterTargetCentiFloz}, p.WaterUnit))
	}
	if len(targets) > 0 {
		d.Paragraph("Daily targets: " + strings.Join(targets, " · "))
	}
	return nil
}

// levelScale is the minor units of one unit of a level, as the UI's level chart.
func levelScale(unit string) float64 {
	if unit == "mcg" {
		return 1
	}
	return 1000
}

// pdfLevel is the estimated level over the range up to now from logged doses only: its sentences, the chart (one
// curve in its unit, several as a share of each one's peak), each curve's peak and lowest, and the catalogue version.
func (s *Service) pdfLevel(ctx context.Context, d *pdf.Doc, r pdfRange, _ bool) error {
	now := s.now().UTC().Truncate(time.Second)
	end := earlier(r.end, now)
	if !end.After(r.start) {
		d.Paragraph(nothingRecorded)
		return nil
	}
	curves, _, err := s.levelCurves(ctx)
	if err != nil {
		return err
	}
	series, err := s.levelSeries(ctx, curves, nil, r.start, end, now, constants.MaxLevelSamples)
	if err != nil {
		return err
	}
	type drawn struct {
		curve   *apiv1.LevelCurve
		points  []pdf.Point
		highest float64
	}
	var shown []drawn
	catalogue, custom := false, false
	for _, c := range series.GetCurves() {
		dr := drawn{curve: c}
		for _, sample := range c.GetSamples() {
			if sample.GetPlanned() {
				continue
			}
			dr.points = append(dr.points, pdf.Point{X: float64(sample.GetAt().GetSeconds()), Y: sample.GetAmountMinor()})
			dr.highest = max(dr.highest, sample.GetAmountMinor())
		}
		if dr.highest <= 0 {
			continue
		}
		shown = append(shown, dr)
		catalogue, custom = catalogue || !c.GetCustom(), custom || c.GetCustom()
	}
	if len(shown) == 0 {
		d.Paragraph(nothingRecorded)
		return nil
	}
	if catalogue {
		d.Paragraph(levelDisclaimer)
	}
	if custom {
		d.Paragraph(customLevelDisclaimer)
	}
	share := len(shown) > 1
	last := schedule.DateOf(end.Add(-time.Second), r.loc)
	c := pdf.Chart{Title: "Estimated level from " + words.Date(r.from) + " to " + words.Date(last),
		XMin: float64(r.start.Unix()), XMax: float64(end.Unix()), YMin: 0,
		XTicks: []pdf.Tick{{At: float64(r.start.Unix()), Label: words.Date(r.from)}}}
	if last != r.from {
		c.XTicks = append(c.XTicks, pdf.Tick{At: float64(end.Unix()), Label: words.Date(last)})
	}
	unit := shown[0].curve.GetUnit()
	top := 0.0
	for _, dr := range shown {
		sr := pdf.Series{Label: flat(dr.curve.GetName()), Slot: int(dr.curve.GetColourSlot()) % 8}
		for _, pt := range dr.points {
			if share {
				pt.Y = pt.Y / dr.highest * 100
			} else {
				pt.Y /= levelScale(unit)
			}
			top = max(top, pt.Y)
			sr.Points = append(sr.Points, pt)
		}
		c.Series = append(c.Series, sr)
		for _, dose := range dr.curve.GetDoses() {
			c.Marks = append(c.Marks, pdf.Mark{X: float64(dose.GetAt().GetSeconds())})
		}
	}
	if share {
		top = max(top, 100)
	}
	_, high, values := ticksFor(0, top)
	c.YMax = high
	c.YLabel = unit
	if share {
		c.YLabel = levelAxisShare
	}
	for _, v := range values {
		if v < 0 {
			continue
		}
		label := words.Level(v*levelScale(unit), unit)
		if share {
			label = fmt.Sprintf("%.0f %%", v)
		}
		c.YTicks = append(c.YTicks, pdf.Tick{At: v, Label: label})
	}
	d.Chart(c)
	for _, dr := range shown {
		peak, trough := dr.curve.GetPeak(), dr.curve.GetTrough()
		if peak == nil || trough == nil {
			continue
		}
		u := dr.curve.GetUnit()
		d.Paragraph(fmt.Sprintf("%s: Peak %s on %s · Lowest %s on %s", flat(dr.curve.GetName()),
			words.Level(peak.GetAmountMinor(), u), words.Date(schedule.DateOf(peak.GetAt().AsTime(), r.loc)),
			words.Level(trough.GetAmountMinor(), u), words.Date(schedule.DateOf(trough.GetAt().AsTime(), r.loc))))
	}
	d.Paragraph(fmt.Sprintf("Catalogue version %d", series.GetCatalogVersion()))
	return nil
}
