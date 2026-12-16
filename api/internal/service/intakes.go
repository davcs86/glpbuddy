package service

import (
	"context"
	"database/sql"
	"errors"

	"connectrpc.com/connect"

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
	msg := &apiv1.Intake{Id: in.ID, At: instant(in.At), Note: in.Note}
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
	id, err := store.LogIntake(ctx, s.db, caller(ctx), intakeFrom(req.Msg.GetIntake()), s.now())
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
