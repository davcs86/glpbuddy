package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/davcs86/homelab-tenant-kit/go/rpc"

	"github.com/davcs86/glpbuddy/api/internal/pdf"
	"github.com/davcs86/glpbuddy/api/internal/schedule"
	"github.com/davcs86/glpbuddy/api/internal/store"
	"github.com/davcs86/glpbuddy/api/internal/units"
	"github.com/davcs86/glpbuddy/api/internal/words"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

const recapTitle = "glpbuddy recap"

// recapLine is a fact of the recap: its label on the page and its lines in the page's words.
type recapLine struct {
	Label string
	Lines []string
}

// plural is "1 week", "2 weeks".
func plural(n int32, one string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %ss", n, one)
}

func dateWords(s string) string {
	d, _ := schedule.ParseDate(s)
	return words.Date(d)
}

func massOf(m *apiv1.Mass) units.Mass {
	return units.Mass{Grams: m.GetGrams(), CentiPounds: m.GetCentiPounds()}
}

// fitNames is names, shortened if need be so that they and rest take one line.
type fitNames func(names []string, rest string) []string

// recapLines is the recap's facts in the page's fixed order and words, unit being the person's weight unit and fit
// shortening the names a line holds; the one source of the PDF's text.
func recapLines(r *apiv1.GetRecapResponse, unit string, fit fitNames) []recapLine {
	weightLine := "No weight yet"
	if w := r.GetWeight(); w != nil {
		weightLine = fmt.Sprintf("Started at %s · now %s · lowest %s · change %s", words.Mass(massOf(w.GetStarting()), unit, true),
			words.Mass(massOf(w.GetCurrent()), unit, true), words.Mass(massOf(w.GetLowest()), unit, true),
			words.Change(massOf(w.GetChange()), unit))
	}
	out := []recapLine{{"Weight", []string{weightLine}}}
	meds := recapLine{Label: "Medications"}
	steps := recapLine{Label: "Dose steps"}
	for _, m := range r.GetMedications() {
		now := "now " + words.Amount(m.GetCurrentAmountMinor(), m.GetUnit())
		if m.GetArchived() {
			now = "archived"
		}
		rest := fmt.Sprintf(": first dose %s · %s · %s", dateWords(m.GetFirstDoseDate()), plural(m.GetDoses(), "dose"), now)
		name := fit([]string{flat(m.GetName())}, rest)[0]
		meds.Lines = append(meds.Lines, name+rest)
		amounts := make([]string, 0, len(m.GetStepsMinor()))
		for _, a := range m.GetStepsMinor() {
			amounts = append(amounts, words.Amount(a, m.GetUnit()))
		}
		line := strings.Join(amounts, " → ")
		if m.GetEarlierSteps() {
			line = "… → " + line
		}
		if len(r.GetMedications()) > 1 {
			line = name + ": " + line
		}
		steps.Lines = append(steps.Lines, line)
	}
	if n := r.GetMoreMedications(); n > 0 {
		meds.Lines = append(meds.Lines, fmt.Sprintf("and %d more", n))
	}
	out = append(out, meds, steps)
	if r.GetHasInjections() {
		out = append(out, recapLine{"Sites", []string{fmt.Sprintf("%d of your %d sites used", r.GetSitesUsed(), r.GetSitesTotal())}})
	}
	effects := "None logged"
	if len(r.GetTopEffects()) > 0 {
		labels := make([]string, len(r.GetTopEffects()))
		var own []string
		var at []int
		for i, c := range r.GetTopEffects() {
			if b := c.GetEffect().GetBuiltin(); b != apiv1.BuiltinEffect_BUILTIN_EFFECT_UNSPECIFIED {
				labels[i] = words.Effect(builtinIDs[b])
				continue
			}
			own, at = append(own, flat(c.GetName())), append(at, i)
		}
		line := func() string {
			parts := make([]string, 0, len(labels))
			for i, c := range r.GetTopEffects() {
				parts = append(parts, fmt.Sprintf("%s %d", labels[i], c.GetCount()))
			}
			return "Most logged: " + strings.Join(parts, " · ")
		}
		if len(own) > 0 {
			for j, name := range fit(own, line()) {
				labels[at[j]] = name
			}
		}
		effects = line()
	}
	out = append(out, recapLine{"Side effects", []string{effects}})
	if m := r.GetMaintenance(); m != nil {
		line := plural(m.GetWeeks(), "week")
		if m.GetWeighedDays() > 0 {
			line += fmt.Sprintf(" · inside the band on %d%% of days", m.GetInsidePercent())
		}
		out = append(out, recapLine{"Maintenance", []string{line}})
	}
	return out
}

// recapPdf draws the recap on one page: the header, the start, then each fact's label over its lines; a name is
// shortened with "…" where its line would wrap.
func recapPdf(r *apiv1.GetRecapResponse, p store.Profile, made time.Time) *pdf.Doc {
	loc, err := time.LoadLocation(p.TimeZone)
	if err != nil {
		loc = time.UTC
	}
	d := pdf.New(made, recapTitle, pdfFooter)
	d.Header(d.ShortenTitle(flat(p.DisplayName)), "Recap", "Made "+words.Date(schedule.DateOf(made, loc)))
	d.Paragraph("Since " + dateWords(r.GetStartDate()) + " · " + plural(r.GetWeeks(), "week"))
	// Names share what the rest of their line leaves, so no line of a name wraps; the page keeps them whole.
	fit := func(names []string, rest string) []string {
		total := d.Width(rest)
		for _, n := range names {
			total += d.Width(n)
		}
		if total <= d.LineWidth() {
			return names
		}
		room := (d.LineWidth() - d.Width(rest)) / float64(len(names))
		out := make([]string, len(names))
		for i, n := range names {
			out[i] = d.Shorten(n, room)
		}
		return out
	}
	for _, l := range recapLines(r, p.WeightUnit, fit) {
		d.Heading(l.Label)
		for _, line := range l.Lines {
			d.Paragraph(line)
		}
	}
	return d
}

func (s *Service) ExportRecapPdf(ctx context.Context, _ *connect.Request[apiv1.ExportRecapPdfRequest]) (*connect.Response[apiv1.ExportRecapPdfResponse], error) {
	start := time.Now()
	release, err := s.beginExport(ctx, caller(ctx))
	if err != nil {
		s.exportDone(ctx, "recap", "running", 0, start)
		return nil, err
	}
	defer release()
	if s.exportHook != nil {
		s.exportHook(ctx)
	}
	r, p, err := s.recapFacts(ctx)
	switch {
	case errors.Is(err, errNoProfile):
		return nil, rpc.Refuse(connect.CodeFailedPrecondition, "no_profile")
	case err != nil:
		s.exportDone(ctx, "recap", "failed", 0, start)
		return nil, s.internal(ctx, "export recap pdf", err)
	case !r.GetEnough():
		return nil, rpc.Refuse(connect.CodeFailedPrecondition, "no_recap")
	}
	b, err := recapPdf(r, p, s.now()).Bytes(s.exportMaxBytes)
	switch {
	case errors.Is(err, pdf.ErrTooLarge):
		s.exportDone(ctx, "recap", "too_large", 0, start)
		return nil, rpc.Refuse(connect.CodeFailedPrecondition, "export_too_large")
	case err != nil:
		s.exportDone(ctx, "recap", "failed", 0, start)
		return nil, s.internal(ctx, "export recap pdf", err)
	}
	s.exportDone(ctx, "recap", "made", len(b), start)
	return connect.NewResponse(&apiv1.ExportRecapPdfResponse{Pdf: b}), nil
}
