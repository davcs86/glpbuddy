package service

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"time"

	"connectrpc.com/connect"

	"github.com/davcs86/glpbuddy/api/internal/constants"
	"github.com/davcs86/glpbuddy/api/internal/insights"
	"github.com/davcs86/glpbuddy/api/internal/schedule"
	"github.com/davcs86/glpbuddy/api/internal/store"
	"github.com/davcs86/glpbuddy/api/internal/units"
	"github.com/davcs86/glpbuddy/api/internal/weight"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

// insightsRange is the dates [from, to] the request names, in loc.
func (s *Service) insightsRange(ctx context.Context, req *apiv1.GetInsightsRequest, loc *time.Location) (from, to schedule.Date, err error) {
	to = schedule.DateOf(s.now(), loc)
	switch req.GetRange() {
	case apiv1.InsightsRange_INSIGHTS_RANGE_THREE_MONTHS:
		return to.AddDays(1 - constants.InsightsThreeMonthsDays), to, nil
	case apiv1.InsightsRange_INSIGHTS_RANGE_SIX_MONTHS:
		return to.AddDays(1 - constants.InsightsSixMonthsDays), to, nil
	case apiv1.InsightsRange_INSIGHTS_RANGE_SINCE_START:
		start, _, ok, err := s.start(ctx, loc)
		if err != nil {
			return from, to, s.internal(ctx, "insights range", err)
		}
		from = to
		if ok && before(start, to) {
			from = start
		}
		if oldest := to.AddDays(1 - constants.MaxInsightsDays); before(from, oldest) {
			from = oldest
		}
		return from, to, nil
	}
	from, fromOK := schedule.ParseDate(req.GetFromDate())
	to, toOK := schedule.ParseDate(req.GetToDate())
	if !fromOK || !toOK || before(to, from) || before(from.AddDays(constants.MaxInsightsDays-1), to) {
		return from, to, invalid("insights_range")
	}
	return from, to, nil
}

// insightsMedication is the medication id (the caller's, else not_found), else the active one with the earliest first
// dose, else the archived one with the earliest; the zero Medication when none has a dose.
func (s *Service) insightsMedication(ctx context.Context, id string) (store.Medication, error) {
	if id != "" {
		return s.chartMedication(ctx, id)
	}
	meds, err := store.ListMedications(ctx, s.db, caller(ctx), true)
	if err != nil {
		return store.Medication{}, s.internal(ctx, "insights medication", err)
	}
	meds = slices.DeleteFunc(meds, func(m store.Medication) bool { return m.FirstDoseAt == nil })
	if len(meds) == 0 {
		return store.Medication{}, nil
	}
	return slices.MinFunc(meds, func(a, b store.Medication) int {
		if c := cmp.Compare(boolInt(a.Archived), boolInt(b.Archived)); c != 0 {
			return c
		}
		return cmp.Compare(*a.FirstDoseAt, *b.FirstDoseAt)
	}), nil
}

// effectCounts is counts on the wire, most first; ties as compareEffects.
func effectCounts(counts map[insights.EffectKey]int) []*apiv1.EffectCount {
	keys := make([]insights.EffectKey, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b insights.EffectKey) int {
		if c := cmp.Compare(counts[b], counts[a]); c != 0 {
			return c
		}
		return compareEffects(a.Effect, a.Name, b.Effect, b.Name)
	})
	out := make([]*apiv1.EffectCount, 0, len(keys))
	for _, k := range keys {
		out = append(out, &apiv1.EffectCount{Effect: effectRefMsg(k.Effect, k.TypeID), Name: k.Name, Count: int32(counts[k])})
	}
	return out
}

func weeklyMsg(w insights.Week) *apiv1.WeekIntake {
	return &apiv1.WeekIntake{WeekStart: w.Start.String(), ProteinGrams: w.ProteinGrams, CaloriesKcal: w.CaloriesKcal,
		Water: volumeMsg(units.Volume{Millilitres: w.WaterML, CentiFluidOunces: w.WaterCentiFloz})}
}

func (s *Service) GetInsights(ctx context.Context, req *connect.Request[apiv1.GetInsightsRequest]) (*connect.Response[apiv1.GetInsightsResponse], error) {
	userID := caller(ctx)
	loc, err := store.ZoneOf(ctx, s.db, userID)
	if err != nil {
		return nil, s.internal(ctx, "insights", err)
	}
	from, to, err := s.insightsRange(ctx, req.Msg, loc)
	if err != nil {
		return nil, err
	}
	med, err := s.insightsMedication(ctx, req.Msg.GetMedicationId())
	if err != nil {
		return nil, err
	}
	res, err := s.insights(ctx, userID, loc, from, to, med)
	if err != nil {
		var refusal *connect.Error
		if errors.As(err, &refusal) {
			return nil, err
		}
		return nil, s.internal(ctx, "insights", err)
	}
	return connect.NewResponse(res), nil
}

func (s *Service) insights(ctx context.Context, userID string, loc *time.Location, from, to schedule.Date, med store.Medication) (*apiv1.GetInsightsResponse, error) {
	start, end := weight.Midnight(from, loc).Unix(), weight.Midnight(to.AddDays(1), loc).Unix()
	res := &apiv1.GetInsightsResponse{FromDate: from.String(), ToDate: to.String(), MedicationId: med.ID, Unit: med.Unit}

	var doses []weight.Dose
	if med.ID != "" {
		amounts, err := store.DoseAmounts(ctx, s.db, userID, med.ID, end)
		if err != nil {
			return nil, err
		}
		for _, d := range amounts {
			doses = append(doses, weight.Dose{At: timeUnix(d.TakenAt), AmountMinor: d.AmountMinor})
		}
	}
	// An archived medication's last period ends on its last dose day.
	periodsTo := to
	if med.Archived && med.LastDoseAt != nil {
		if last := schedule.DateOf(timeUnix(*med.LastDoseAt), loc); before(last, to) {
			periodsTo = last
		}
	}
	// No period runs past today: the amount in effect is not known for days that have not happened.
	if today := schedule.DateOf(s.now(), loc); before(today, periodsTo) {
		periodsTo = today
	}
	periods := insights.DosePeriods(doses, loc, from, periodsTo)
	stored, err := store.WeightsBetween(ctx, s.db, userID, weight.Midnight(from.AddDays(1-constants.WeightTrendDays), loc).Unix(), end)
	if err != nil {
		return nil, err
	}
	entries := make([]weight.Entry, 0, len(stored))
	for _, w := range stored {
		entries = append(entries, weight.Entry{ID: w.ID, At: timeUnix(w.MeasuredAt), Grams: w.Grams})
	}
	days := weight.Series(entries, doses, loc, from, to)
	for _, p := range periods {
		w := insights.Weights(days, p)
		msg := &apiv1.DosePeriod{AmountMinor: p.AmountMinor, FromDate: p.From.String(), ToDate: p.To.String(),
			Doses: int32(p.Doses), Days: int32(p.Days)}
		if w.Days > 0 {
			msg.WeightStart, msg.WeightEnd = massMsg(units.FromGrams(w.Start)), massMsg(units.FromGrams(w.End))
		}
		if w.Days > 1 {
			msg.Change, msg.ChangePerWeek = massMsg(units.FromGrams(w.Change)), massMsg(units.FromGrams(w.PerWeek))
		}
		res.ByDose = append(res.ByDose, msg)
	}

	meds, err := store.ListMedications(ctx, s.db, userID, true)
	if err != nil {
		return nil, err
	}
	res.HasInjections = slices.ContainsFunc(meds, func(m store.Medication) bool { return m.Route == "injection" })

	r := store.Range{From: &start, To: &end}
	logged, err := store.ListDoses(ctx, s.db, userID, r, s.insightsMax+1)
	if err != nil {
		return nil, err
	}
	if len(logged) > s.insightsMax {
		return nil, invalid("insights_too_large")
	}
	var injections []insights.Injection
	for _, d := range logged {
		if d.Site != "" {
			injections = append(injections, insights.Injection{At: timeUnix(d.TakenAt), Site: d.Site})
		}
	}
	effects, err := store.SideEffectsBetween(ctx, s.db, userID, start, end-1, s.insightsMax+1)
	if err != nil {
		return nil, err
	}
	if len(effects) > s.insightsMax {
		return nil, invalid("insights_too_large")
	}
	felt := make([]insights.Felt, 0, len(effects))
	for _, e := range effects {
		f := insights.Felt{At: timeUnix(e.OccurredAt), Key: insights.EffectKey{Effect: e.Effect, TypeID: e.TypeID, Name: e.TypeName}}
		if e.Dose != nil {
			f.DoseSite = e.Dose.Site
		}
		felt = append(felt, f)
	}
	rows := insights.Sites(injections, felt, loc)
	for _, site := range siteOrder {
		if row, ok := rows[siteNames[site]]; ok {
			res.BySite = append(res.BySite, &apiv1.SiteProgress{Site: site, Injections: int32(row.Injections),
				LastDate: row.Last.String(), SideEffects: effectCounts(row.Effects)})
		}
	}
	for _, m := range insights.Monthly(felt, loc) {
		res.SideEffectsByMonth = append(res.SideEffectsByMonth, &apiv1.MonthEffects{Month: m.Month, Counts: effectCounts(m.Counts)})
	}

	taken, err := store.ListIntakes(ctx, s.db, userID, r, s.insightsMax+1)
	if err != nil {
		return nil, err
	}
	if len(taken) > s.insightsMax {
		return nil, invalid("insights_too_large")
	}
	intakes := make([]insights.IntakeEntry, 0, len(taken))
	for _, in := range taken {
		intakes = append(intakes, insights.IntakeEntry{At: timeUnix(in.At), Kind: in.Kind, Amount: in.Amount, CentiFloz: in.CentiFloz})
	}
	for _, w := range insights.Weekly(intakes, loc, from, to) {
		res.IntakeByWeek = append(res.IntakeByWeek, weeklyMsg(w))
	}
	if res.Targets, err = s.intakeTargets(ctx); err != nil {
		return nil, err
	}
	return res, nil
}
