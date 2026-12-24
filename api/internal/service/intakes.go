package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"connectrpc.com/connect"

	"github.com/davcs86/glpbuddy/api/internal/constants"
	"github.com/davcs86/glpbuddy/api/internal/schedule"
	"github.com/davcs86/glpbuddy/api/internal/store"
	"github.com/davcs86/glpbuddy/api/internal/units"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

const (
	kindProtein  = "protein"
	kindCalories = "calories"
	kindWater    = "water"
)

// volumeFrom is a typed volume both ways, and the unit it was typed in.
func volumeFrom(in *apiv1.VolumeInput) (units.Volume, string) {
	if c, ok := in.GetValue().(*apiv1.VolumeInput_CentiFluidOunces); ok {
		return units.FromCentiFluidOunces(c.CentiFluidOunces), "floz"
	}
	return units.FromMillilitres(in.GetMillilitres()), "ml"
}

func volumeMsg(v units.Volume) *apiv1.Volume {
	return &apiv1.Volume{Millilitres: v.Millilitres, CentiFluidOunces: v.CentiFluidOunces}
}

// typedWaterUnit is a stored typed unit (ml or floz) on the wire; unspecified for none.
func typedWaterUnit(typed string) apiv1.WaterUnit {
	return reverse(waterUnits, typed)
}

func intakeFrom(f *apiv1.IntakeFields) store.Intake {
	in := store.Intake{At: f.GetAt().AsTime().Unix(), Note: f.GetNote()}
	switch a := f.GetAmount().(type) {
	case *apiv1.IntakeFields_ProteinGrams:
		in.Kind, in.Amount = kindProtein, a.ProteinGrams
	case *apiv1.IntakeFields_CaloriesKcal:
		in.Kind, in.Amount = kindCalories, a.CaloriesKcal
	case *apiv1.IntakeFields_Water:
		v, typed := volumeFrom(a.Water)
		in.Kind, in.Amount, in.CentiFloz, in.TypedUnit = kindWater, v.Millilitres, v.CentiFluidOunces, typed
	}
	return in
}

func intakeMsg(in store.Intake) *apiv1.Intake {
	msg := &apiv1.Intake{Id: in.ID, At: instant(in.At), Note: in.Note, Source: sourceMsg(in.Source)}
	switch in.Kind {
	case kindProtein:
		msg.Amount = &apiv1.Intake_ProteinGrams{ProteinGrams: in.Amount}
	case kindCalories:
		msg.Amount = &apiv1.Intake_CaloriesKcal{CaloriesKcal: in.Amount}
	case kindWater:
		msg.Amount = &apiv1.Intake_Water{Water: volumeMsg(units.Volume{Millilitres: in.Amount, CentiFluidOunces: in.CentiFloz})}
		msg.WaterTypedUnit = typedWaterUnit(in.TypedUnit)
	}
	return msg
}

// targetsFrom is the settings' daily targets; unset or 0 is none.
func targetsFrom(t *apiv1.IntakeTargetsInput, p *store.Profile) {
	p.ProteinTargetGrams, p.CaloriesTargetKcal = t.GetProteinGrams(), t.GetCaloriesKcal()
	if w := t.GetWater(); w != nil {
		v, typed := volumeFrom(w)
		p.WaterTargetML, p.WaterTargetCentiFloz, p.WaterTargetTyped = v.Millilitres, v.CentiFluidOunces, typed
	}
}

func targetsMsg(p store.Profile) *apiv1.IntakeTargets {
	t := &apiv1.IntakeTargets{ProteinGrams: p.ProteinTargetGrams, CaloriesKcal: p.CaloriesTargetKcal}
	if p.WaterTargetTyped != "" {
		t.Water = volumeMsg(units.Volume{Millilitres: p.WaterTargetML, CentiFluidOunces: p.WaterTargetCentiFloz})
		t.WaterTypedUnit = typedWaterUnit(p.WaterTargetTyped)
	}
	return t
}

func (s *Service) intakeResponse(ctx context.Context, id string) (*apiv1.Intake, error) {
	in, err := store.GetIntake(ctx, s.db, caller(ctx), id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound()
	}
	if err != nil {
		return nil, s.internal(ctx, "read intake", err)
	}
	return intakeMsg(in), nil
}

func (s *Service) LogIntake(ctx context.Context, req *connect.Request[apiv1.LogIntakeRequest]) (*connect.Response[apiv1.LogIntakeResponse], error) {
	key, err := submissionKey(req.Header())
	if err != nil {
		return nil, err
	}
	in := intakeFrom(req.Msg.GetIntake())
	in.Source = sourceOf(ctx)
	id, err := store.LogIntake(ctx, s.db, caller(ctx), in, key, s.now())
	if errors.Is(err, store.ErrAlreadySaved) {
		return nil, alreadySaved()
	}
	if err != nil {
		return nil, s.internal(ctx, "log intake", err)
	}
	msg, err := s.intakeResponse(ctx, id)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&apiv1.LogIntakeResponse{Intake: msg}), nil
}

func (s *Service) GetIntake(ctx context.Context, req *connect.Request[apiv1.GetIntakeRequest]) (*connect.Response[apiv1.GetIntakeResponse], error) {
	msg, err := s.intakeResponse(ctx, req.Msg.GetId())
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&apiv1.GetIntakeResponse{Intake: msg}), nil
}

func (s *Service) UpdateIntake(ctx context.Context, req *connect.Request[apiv1.UpdateIntakeRequest]) (*connect.Response[apiv1.UpdateIntakeResponse], error) {
	in := intakeFrom(req.Msg.GetIntake())
	in.ID = req.Msg.GetId()
	switch err := store.UpdateIntake(ctx, s.db, caller(ctx), in, s.now()); {
	case errors.Is(err, sql.ErrNoRows):
		return nil, notFound()
	case err != nil:
		return nil, s.internal(ctx, "update intake", err)
	}
	msg, err := s.intakeResponse(ctx, in.ID)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&apiv1.UpdateIntakeResponse{Intake: msg}), nil
}

func (s *Service) DeleteIntake(ctx context.Context, req *connect.Request[apiv1.DeleteIntakeRequest]) (*connect.Response[apiv1.DeleteIntakeResponse], error) {
	switch err := store.DeleteIntake(ctx, s.db, caller(ctx), req.Msg.GetId()); {
	case errors.Is(err, sql.ErrNoRows):
		return nil, notFound()
	case err != nil:
		return nil, s.internal(ctx, "delete intake", err)
	}
	return connect.NewResponse(&apiv1.DeleteIntakeResponse{}), nil
}

func (s *Service) ListIntakes(ctx context.Context, req *connect.Request[apiv1.ListIntakesRequest]) (*connect.Response[apiv1.ListIntakesResponse], error) {
	p, err := pageOf(req.Msg.GetFrom(), req.Msg.GetTo(), req.Msg.GetPageToken(), req.Msg.GetPageSize())
	if err != nil {
		return nil, err
	}
	intakes, err := store.ListIntakes(ctx, s.db, caller(ctx), p.r, p.limit+1)
	if err != nil {
		return nil, s.internal(ctx, "list intakes", err)
	}
	res := &apiv1.ListIntakesResponse{}
	if len(intakes) > p.limit {
		intakes = intakes[:p.limit]
		last := intakes[len(intakes)-1]
		res.NextPageToken = encodeToken(store.Cursor{TakenAt: last.At, ID: last.ID})
	}
	for _, in := range intakes {
		res.Intakes = append(res.Intakes, intakeMsg(in))
	}
	return connect.NewResponse(res), nil
}

// dailyIntake is one DailyIntake per date, in the order given, each over the date's local day in loc.
func (s *Service) dailyIntake(ctx context.Context, loc *time.Location, dates []schedule.Date) ([]*apiv1.DailyIntake, error) {
	out := make([]*apiv1.DailyIntake, 0, len(dates))
	for _, d := range dates {
		t, err := store.SumIntakes(ctx, s.db, caller(ctx), d.At(0, loc).Unix(), d.AddDays(1).At(0, loc).Unix())
		if err != nil {
			return nil, s.internal(ctx, "daily intake", err)
		}
		out = append(out, &apiv1.DailyIntake{Date: d.String(), ProteinGrams: t.ProteinGrams, CaloriesKcal: t.CaloriesKcal,
			Water: volumeMsg(units.Volume{Millilitres: t.WaterML, CentiFluidOunces: t.WaterCentiFloz})})
	}
	return out, nil
}

// intakeTargets is the profile's daily targets; none without a profile.
func (s *Service) intakeTargets(ctx context.Context) (*apiv1.IntakeTargets, error) {
	p, err := store.GetProfile(ctx, s.db, caller(ctx))
	if errors.Is(err, sql.ErrNoRows) {
		return &apiv1.IntakeTargets{}, nil
	}
	if err != nil {
		return nil, s.internal(ctx, "intake targets", err)
	}
	return targetsMsg(p), nil
}

func (s *Service) GetDailyIntake(ctx context.Context, req *connect.Request[apiv1.GetDailyIntakeRequest]) (*connect.Response[apiv1.GetDailyIntakeResponse], error) {
	loc, err := store.ZoneOf(ctx, s.db, caller(ctx))
	if err != nil {
		return nil, s.internal(ctx, "daily intake", err)
	}
	to := schedule.DateOf(s.now(), loc)
	if v := req.Msg.GetToDate(); v != "" {
		var ok bool
		if to, ok = schedule.ParseDate(v); !ok {
			return nil, invalid("intake_range")
		}
	}
	from := to
	if v := req.Msg.GetFromDate(); v != "" {
		var ok bool
		if from, ok = schedule.ParseDate(v); !ok {
			return nil, invalid("intake_range")
		}
	}
	var dates []schedule.Date
	for d := to; !before(d, from); d = d.AddDays(-1) {
		if len(dates) == constants.MaxDailyIntakeDays {
			return nil, invalid("intake_range")
		}
		dates = append(dates, d)
	}
	if len(dates) == 0 {
		return nil, invalid("intake_range")
	}
	days, err := s.dailyIntake(ctx, loc, dates)
	if err != nil {
		return nil, err
	}
	targets, err := s.intakeTargets(ctx)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&apiv1.GetDailyIntakeResponse{Days: days, Targets: targets}), nil
}
