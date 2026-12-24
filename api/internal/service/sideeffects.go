package service

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"

	"connectrpc.com/connect"

	"github.com/davcs86/glpbuddy/api/internal/store"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

// builtinIDs are the built-in effects' stored ids, in the enum's order.
var builtinIDs = map[apiv1.BuiltinEffect]string{
	apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA:                  "nausea",
	apiv1.BuiltinEffect_BUILTIN_EFFECT_VOMITING:                "vomiting",
	apiv1.BuiltinEffect_BUILTIN_EFFECT_DIARRHOEA:               "diarrhoea",
	apiv1.BuiltinEffect_BUILTIN_EFFECT_CONSTIPATION:            "constipation",
	apiv1.BuiltinEffect_BUILTIN_EFFECT_HEARTBURN_OR_REFLUX:     "heartburn_or_reflux",
	apiv1.BuiltinEffect_BUILTIN_EFFECT_STOMACH_PAIN:            "stomach_pain",
	apiv1.BuiltinEffect_BUILTIN_EFFECT_BLOATING:                "bloating",
	apiv1.BuiltinEffect_BUILTIN_EFFECT_BURPING:                 "burping",
	apiv1.BuiltinEffect_BUILTIN_EFFECT_REDUCED_APPETITE:        "reduced_appetite",
	apiv1.BuiltinEffect_BUILTIN_EFFECT_FATIGUE:                 "fatigue",
	apiv1.BuiltinEffect_BUILTIN_EFFECT_HEADACHE:                "headache",
	apiv1.BuiltinEffect_BUILTIN_EFFECT_DIZZINESS:               "dizziness",
	apiv1.BuiltinEffect_BUILTIN_EFFECT_INJECTION_SITE_REACTION: "injection_site_reaction",
	apiv1.BuiltinEffect_BUILTIN_EFFECT_HAIR_THINNING:           "hair_thinning",
}

var severityNames = map[apiv1.Severity]string{apiv1.Severity_SEVERITY_MILD: "mild",
	apiv1.Severity_SEVERITY_MODERATE: "moderate", apiv1.Severity_SEVERITY_SEVERE: "severe"}

func effectRefMsg(effect, typeID string) *apiv1.EffectRef {
	if effect != "" {
		return &apiv1.EffectRef{Effect: &apiv1.EffectRef_Builtin{Builtin: reverse(builtinIDs, effect)}}
	}
	return &apiv1.EffectRef{Effect: &apiv1.EffectRef_TypeId{TypeId: typeID}}
}

func sideEffectMsg(e store.SideEffect) *apiv1.SideEffect {
	msg := &apiv1.SideEffect{Id: e.ID, OccurredAt: instant(e.OccurredAt), Effect: effectRefMsg(e.Effect, e.TypeID),
		Name: e.TypeName, Severity: reverse(severityNames, e.Severity), Note: e.Note, Source: sourceMsg(e.Source)}
	if e.Dose != nil {
		msg.Attributed = &apiv1.Attribution{DoseId: e.Dose.ID, MedicationId: e.Dose.MedicationID, TakenAt: instant(e.Dose.TakenAt)}
	}
	return msg
}

func sideEffectFrom(f *apiv1.SideEffectFields) store.SideEffect {
	e := store.SideEffect{OccurredAt: f.GetOccurredAt().AsTime().Unix(), Severity: severityNames[f.GetSeverity()], Note: f.GetNote()}
	if _, ok := f.GetEffect().GetEffect().(*apiv1.EffectRef_Builtin); ok {
		e.Effect = builtinIDs[f.GetEffect().GetBuiltin()]
	} else {
		e.TypeID = f.GetEffect().GetTypeId()
	}
	return e
}

func (s *Service) sideEffectResponse(ctx context.Context, id string) (*apiv1.SideEffect, error) {
	e, err := store.GetSideEffect(ctx, s.db, caller(ctx), id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound()
	}
	if err != nil {
		return nil, s.internal(ctx, "read side effect", err)
	}
	return sideEffectMsg(e), nil
}

func (s *Service) LogSideEffects(ctx context.Context, req *connect.Request[apiv1.LogSideEffectsRequest]) (*connect.Response[apiv1.LogSideEffectsResponse], error) {
	key, err := submissionKey(req.Header())
	if err != nil {
		return nil, err
	}
	base := store.SideEffect{OccurredAt: req.Msg.GetOccurredAt().AsTime().Unix(), Severity: severityNames[req.Msg.GetSeverity()],
		Note: req.Msg.GetNote(), Source: sourceOf(ctx)}
	builtins := slices.Clone(req.Msg.GetBuiltin())
	slices.Sort(builtins)
	var entries []store.SideEffect
	for _, b := range builtins {
		e := base
		e.Effect = builtinIDs[b]
		entries = append(entries, e)
	}
	for _, id := range req.Msg.GetTypeIds() {
		e := base
		e.TypeID = id
		entries = append(entries, e)
	}
	ids, err := store.LogSideEffects(ctx, s.db, caller(ctx), entries, key, s.now())
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, notFound()
	case errors.Is(err, store.ErrAlreadySaved):
		return nil, alreadySaved()
	case err != nil:
		return nil, s.internal(ctx, "log side effects", err)
	}
	res := &apiv1.LogSideEffectsResponse{}
	for _, id := range ids {
		msg, err := s.sideEffectResponse(ctx, id)
		if err != nil {
			return nil, err
		}
		res.SideEffects = append(res.SideEffects, msg)
	}
	return connect.NewResponse(res), nil
}

func (s *Service) GetSideEffect(ctx context.Context, req *connect.Request[apiv1.GetSideEffectRequest]) (*connect.Response[apiv1.GetSideEffectResponse], error) {
	msg, err := s.sideEffectResponse(ctx, req.Msg.GetId())
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&apiv1.GetSideEffectResponse{SideEffect: msg}), nil
}

func (s *Service) UpdateSideEffect(ctx context.Context, req *connect.Request[apiv1.UpdateSideEffectRequest]) (*connect.Response[apiv1.UpdateSideEffectResponse], error) {
	e := sideEffectFrom(req.Msg.GetSideEffect())
	e.ID = req.Msg.GetId()
	switch err := store.UpdateSideEffect(ctx, s.db, caller(ctx), e, s.now()); {
	case errors.Is(err, sql.ErrNoRows):
		return nil, notFound()
	case err != nil:
		return nil, s.internal(ctx, "update side effect", err)
	}
	msg, err := s.sideEffectResponse(ctx, e.ID)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&apiv1.UpdateSideEffectResponse{SideEffect: msg}), nil
}

func (s *Service) DeleteSideEffect(ctx context.Context, req *connect.Request[apiv1.DeleteSideEffectRequest]) (*connect.Response[apiv1.DeleteSideEffectResponse], error) {
	switch err := store.DeleteSideEffect(ctx, s.db, caller(ctx), req.Msg.GetId()); {
	case errors.Is(err, sql.ErrNoRows):
		return nil, notFound()
	case err != nil:
		return nil, s.internal(ctx, "delete side effect", err)
	}
	return connect.NewResponse(&apiv1.DeleteSideEffectResponse{}), nil
}

func (s *Service) ListSideEffects(ctx context.Context, req *connect.Request[apiv1.ListSideEffectsRequest]) (*connect.Response[apiv1.ListSideEffectsResponse], error) {
	p, err := pageOf(req.Msg.GetFrom(), req.Msg.GetTo(), req.Msg.GetPageToken(), req.Msg.GetPageSize())
	if err != nil {
		return nil, err
	}
	entries, err := store.ListSideEffects(ctx, s.db, caller(ctx), p.r, p.limit+1)
	if err != nil {
		return nil, s.internal(ctx, "list side effects", err)
	}
	counts, err := store.CountSideEffects(ctx, s.db, caller(ctx), p.r)
	if err != nil {
		return nil, s.internal(ctx, "list side effects", err)
	}
	res := &apiv1.ListSideEffectsResponse{}
	if len(entries) > p.limit {
		entries = entries[:p.limit]
		last := entries[len(entries)-1]
		res.NextPageToken = encodeToken(store.Cursor{TakenAt: last.OccurredAt, ID: last.ID})
	}
	for _, e := range entries {
		res.SideEffects = append(res.SideEffects, sideEffectMsg(e))
	}
	// Most first; ties as compareEffects.
	slices.SortFunc(counts, func(a, b store.EffectCount) int {
		if c := cmp.Compare(b.Count, a.Count); c != 0 {
			return c
		}
		return compareEffects(a.Effect, a.TypeName, b.Effect, b.TypeName)
	})
	for _, c := range counts {
		res.Counts = append(res.Counts, &apiv1.EffectCount{Effect: effectRefMsg(c.Effect, c.TypeID), Name: c.TypeName, Count: int32(c.Count)})
	}
	return connect.NewResponse(res), nil
}

// compareEffects orders two effects: the built-ins in the enum's order, then the own names by name.
func compareEffects(aEffect, aName, bEffect, bName string) int {
	if (aEffect == "") != (bEffect == "") {
		return cmp.Compare(boolInt(aEffect == ""), boolInt(bEffect == ""))
	}
	if aEffect != "" {
		return cmp.Compare(reverse(builtinIDs, aEffect), reverse(builtinIDs, bEffect))
	}
	return cmp.Compare(strings.ToLower(aName), strings.ToLower(bName))
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func sideEffectTypesMsg(types []store.SideEffectType) []*apiv1.SideEffectType {
	out := make([]*apiv1.SideEffectType, 0, len(types))
	for _, t := range types {
		out = append(out, &apiv1.SideEffectType{Id: t.ID, Name: t.Name})
	}
	return out
}

func (s *Service) ListSideEffectTypes(ctx context.Context, _ *connect.Request[apiv1.ListSideEffectTypesRequest]) (*connect.Response[apiv1.ListSideEffectTypesResponse], error) {
	types, err := store.ListSideEffectTypes(ctx, s.db, caller(ctx))
	if err != nil {
		return nil, s.internal(ctx, "list side effect types", err)
	}
	return connect.NewResponse(&apiv1.ListSideEffectTypesResponse{Types: sideEffectTypesMsg(types)}), nil
}

func (s *Service) PutSideEffectTypes(ctx context.Context, req *connect.Request[apiv1.PutSideEffectTypesRequest]) (*connect.Response[apiv1.PutSideEffectTypesResponse], error) {
	in := make([]store.SideEffectType, 0, len(req.Msg.GetTypes()))
	for _, t := range req.Msg.GetTypes() {
		// The contract's pattern admits a name of non-ASCII spaces only, which trims to nothing.
		if strings.TrimSpace(t.GetName()) == "" {
			return nil, invalid("side_effect_name_empty")
		}
		in = append(in, store.SideEffectType{ID: t.GetId(), Name: t.GetName()})
	}
	switch err := store.PutSideEffectTypes(ctx, s.db, caller(ctx), in, s.now()); {
	case errors.Is(err, sql.ErrNoRows):
		return nil, notFound()
	case errors.Is(err, store.ErrTypeTwice):
		return nil, invalid("side_effect_type_twice")
	case errors.Is(err, store.ErrNameTaken):
		return nil, invalid("side_effect_name_taken")
	case errors.Is(err, store.ErrNameInUse):
		return nil, invalid("side_effect_name_in_use")
	case err != nil:
		return nil, s.internal(ctx, "put side effect types", err)
	}
	types, err := store.ListSideEffectTypes(ctx, s.db, caller(ctx))
	if err != nil {
		return nil, s.internal(ctx, "put side effect types", err)
	}
	return connect.NewResponse(&apiv1.PutSideEffectTypesResponse{Types: sideEffectTypesMsg(types)}), nil
}
