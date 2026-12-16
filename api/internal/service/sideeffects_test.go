package service_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/timestamppb"

	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

const day = 24 * time.Hour

var effectsNow = utc("2026-12-16 12:00")

func logEffects(t *testing.T, e env, tk string, req *apiv1.LogSideEffectsRequest) []*apiv1.SideEffect {
	t.Helper()
	res, err := e.client.LogSideEffects(context.Background(), as(tk, req))
	if err != nil {
		t.Fatalf("log side effects: %v", err)
	}
	return res.Msg.GetSideEffects()
}

func putTypes(t *testing.T, e env, tk string, names ...string) []*apiv1.SideEffectType {
	t.Helper()
	req := &apiv1.PutSideEffectTypesRequest{}
	for _, n := range names {
		req.Types = append(req.Types, &apiv1.SideEffectTypeInput{Name: n})
	}
	res, err := e.client.PutSideEffectTypes(context.Background(), as(tk, req))
	if err != nil {
		t.Fatalf("put side effect types %q: %v", names, err)
	}
	return res.Msg.GetTypes()
}

func typeInput(id, name string) *apiv1.SideEffectTypeInput {
	return &apiv1.SideEffectTypeInput{Id: id, Name: name}
}

func putTypeInputs(e env, tk string, in ...*apiv1.SideEffectTypeInput) ([]*apiv1.SideEffectType, error) {
	res, err := e.client.PutSideEffectTypes(context.Background(), as(tk, &apiv1.PutSideEffectTypesRequest{Types: in}))
	if err != nil {
		return nil, err
	}
	return res.Msg.GetTypes(), nil
}

func listTypes(t *testing.T, e env, tk string) []*apiv1.SideEffectType {
	t.Helper()
	res, err := e.client.ListSideEffectTypes(context.Background(), as(tk, &apiv1.ListSideEffectTypesRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	return res.Msg.GetTypes()
}

func typeNames(types []*apiv1.SideEffectType) []string {
	out := []string{}
	for _, ty := range types {
		out = append(out, ty.GetName())
	}
	return out
}

func effectAt(at time.Time, builtin ...apiv1.BuiltinEffect) *apiv1.LogSideEffectsRequest {
	return &apiv1.LogSideEffectsRequest{Builtin: builtin, OccurredAt: timestamppb.New(at)}
}

func ownAt(at time.Time, typeIDs ...string) *apiv1.LogSideEffectsRequest {
	return &apiv1.LogSideEffectsRequest{TypeIds: typeIDs, OccurredAt: timestamppb.New(at)}
}

func builtinRef(b apiv1.BuiltinEffect) *apiv1.EffectRef {
	return &apiv1.EffectRef{Effect: &apiv1.EffectRef_Builtin{Builtin: b}}
}

func typeRef(id string) *apiv1.EffectRef {
	return &apiv1.EffectRef{Effect: &apiv1.EffectRef_TypeId{TypeId: id}}
}

func effectFields(at time.Time, ref *apiv1.EffectRef) *apiv1.SideEffectFields {
	return &apiv1.SideEffectFields{Effect: ref, OccurredAt: timestamppb.New(at)}
}

func listEffects(t *testing.T, e env, tk string, req *apiv1.ListSideEffectsRequest) *apiv1.ListSideEffectsResponse {
	t.Helper()
	res, err := e.client.ListSideEffects(context.Background(), as(tk, req))
	if err != nil {
		t.Fatalf("list side effects: %v", err)
	}
	return res.Msg
}

func wantRefusal(t *testing.T, what string, err error, name string) {
	t.Helper()
	if connect.CodeOf(err) != connect.CodeInvalidArgument || err == nil || !strings.Contains(err.Error(), name) {
		t.Errorf("%s: %v, want invalid_argument %s", what, err, name)
	}
}

func TestLogSideEffectsSavesOneEntryEach(t *testing.T) {
	e, _, tk := scheduleEnv(t, effectsNow)
	brain := putTypes(t, e, tk, "Brain fog")[0]
	at := effectsNow.Add(-2 * time.Hour)
	req := &apiv1.LogSideEffectsRequest{
		Builtin:    []apiv1.BuiltinEffect{apiv1.BuiltinEffect_BUILTIN_EFFECT_FATIGUE, apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA},
		TypeIds:    []string{brain.GetId()},
		OccurredAt: timestamppb.New(at), Severity: apiv1.Severity_SEVERITY_MODERATE, Note: "after dinner",
	}
	got := logEffects(t, e, tk, req)
	if len(got) != 3 {
		t.Fatalf("saved %d entries, want 3", len(got))
	}
	// Built-ins in the enum's order, then the own names.
	order := []apiv1.BuiltinEffect{got[0].GetEffect().GetBuiltin(), got[1].GetEffect().GetBuiltin()}
	if order[0] != apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA || order[1] != apiv1.BuiltinEffect_BUILTIN_EFFECT_FATIGUE ||
		got[2].GetEffect().GetTypeId() != brain.GetId() {
		t.Fatalf("order %v", got)
	}
	for _, s := range got {
		if !s.GetOccurredAt().AsTime().Equal(at) || s.GetSeverity() != apiv1.Severity_SEVERITY_MODERATE || s.GetNote() != "after dinner" {
			t.Errorf("entry %v, want the shared instant, severity and note", s)
		}
	}
	if got[0].GetName() != "" || got[2].GetName() != "Brain fog" {
		t.Errorf("names %q, %q; want empty for a built-in and Brain fog", got[0].GetName(), got[2].GetName())
	}
	list := listEffects(t, e, tk, &apiv1.ListSideEffectsRequest{})
	if len(list.GetSideEffects()) != 3 {
		t.Fatalf("listed %d, want 3", len(list.GetSideEffects()))
	}
	// One instant: newest first falls to the id, descending.
	for i := 1; i < len(list.GetSideEffects()); i++ {
		if list.GetSideEffects()[i-1].GetId() < list.GetSideEffects()[i].GetId() {
			t.Errorf("list not newest first by id: %v", list.GetSideEffects())
		}
	}
	later := logEffects(t, e, tk, effectAt(effectsNow.Add(-time.Hour), apiv1.BuiltinEffect_BUILTIN_EFFECT_HEADACHE))
	list = listEffects(t, e, tk, &apiv1.ListSideEffectsRequest{})
	if len(list.GetSideEffects()) != 4 || list.GetSideEffects()[0].GetId() != later[0].GetId() {
		t.Fatalf("list %v, want the later entry first", list.GetSideEffects())
	}
}

func TestSideEffectRoundTrip(t *testing.T) {
	e, _, tk := scheduleEnv(t, effectsNow)
	ctx := context.Background()
	brain := putTypes(t, e, tk, "Brain fog")[0]
	first := logEffects(t, e, tk, &apiv1.LogSideEffectsRequest{
		Builtin: []apiv1.BuiltinEffect{apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA}, OccurredAt: timestamppb.New(effectsNow.Add(-5 * time.Hour)),
		Severity: apiv1.Severity_SEVERITY_SEVERE, Note: "first"})[0]
	at := effectsNow.Add(-3 * time.Hour)
	fields := effectFields(at, typeRef(brain.GetId()))
	fields.Note = "changed"
	res, err := e.client.UpdateSideEffect(ctx, as(tk, &apiv1.UpdateSideEffectRequest{Id: first.GetId(), SideEffect: fields}))
	if err != nil {
		t.Fatal(err)
	}
	got, err := e.client.GetSideEffect(ctx, as(tk, &apiv1.GetSideEffectRequest{Id: first.GetId()}))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []*apiv1.SideEffect{res.Msg.GetSideEffect(), got.Msg.GetSideEffect()} {
		if s.GetEffect().GetTypeId() != brain.GetId() || s.GetName() != "Brain fog" || !s.GetOccurredAt().AsTime().Equal(at) ||
			s.GetSeverity() != apiv1.Severity_SEVERITY_UNSPECIFIED || s.GetNote() != "changed" {
			t.Errorf("after update %v", s)
		}
	}
	// And back to a built-in effect.
	back, err := e.client.UpdateSideEffect(ctx, as(tk, &apiv1.UpdateSideEffectRequest{Id: first.GetId(),
		SideEffect: effectFields(at, builtinRef(apiv1.BuiltinEffect_BUILTIN_EFFECT_DIZZINESS))}))
	if err != nil || back.Msg.GetSideEffect().GetEffect().GetBuiltin() != apiv1.BuiltinEffect_BUILTIN_EFFECT_DIZZINESS ||
		back.Msg.GetSideEffect().GetName() != "" {
		t.Fatalf("back to a built-in: %v, %v", back, err)
	}
	if _, err := e.client.DeleteSideEffect(ctx, as(tk, &apiv1.DeleteSideEffectRequest{Id: first.GetId()})); err != nil {
		t.Fatal(err)
	}
	_, err = e.client.GetSideEffect(ctx, as(tk, &apiv1.GetSideEffectRequest{Id: first.GetId()}))
	wantCode(t, "get after delete", err, connect.CodeNotFound)
	_, err = e.client.DeleteSideEffect(ctx, as(tk, &apiv1.DeleteSideEffectRequest{Id: first.GetId()}))
	wantCode(t, "delete twice", err, connect.CodeNotFound)
}

func TestSideEffectRules(t *testing.T) {
	e, _, tk := scheduleEnv(t, effectsNow)
	ctx := context.Background()
	ok := apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA
	log := func(req *apiv1.LogSideEffectsRequest) error {
		_, err := e.client.LogSideEffects(ctx, as(tk, req))
		return err
	}
	cases := map[string]*apiv1.LogSideEffectsRequest{
		"no effect":               {OccurredAt: timestamppb.New(effectsNow)},
		"an unspecified effect":   {Builtin: []apiv1.BuiltinEffect{apiv1.BuiltinEffect_BUILTIN_EFFECT_UNSPECIFIED}, OccurredAt: timestamppb.New(effectsNow)},
		"two days ahead":          {Builtin: []apiv1.BuiltinEffect{ok}, OccurredAt: timestamppb.New(time.Now().Add(2 * day))},
		"before 2000":             {Builtin: []apiv1.BuiltinEffect{ok}, OccurredAt: timestamppb.New(utc("1999-12-31 00:00"))},
		"no time":                 {Builtin: []apiv1.BuiltinEffect{ok}},
		"a note of 501":           {Builtin: []apiv1.BuiltinEffect{ok}, OccurredAt: timestamppb.New(effectsNow), Note: strings.Repeat("n", 501)},
		"one id twice":            {TypeIds: []string{"x", "x"}, OccurredAt: timestamppb.New(effectsNow)},
		"an effect twice":         {Builtin: []apiv1.BuiltinEffect{ok, ok}, OccurredAt: timestamppb.New(effectsNow)},
		"a severity out of range": {Builtin: []apiv1.BuiltinEffect{ok}, OccurredAt: timestamppb.New(effectsNow), Severity: apiv1.Severity(9)},
	}
	for name, req := range cases {
		wantCode(t, name, log(req), connect.CodeInvalidArgument)
	}
	if log(&apiv1.LogSideEffectsRequest{Builtin: []apiv1.BuiltinEffect{ok}, OccurredAt: timestamppb.New(effectsNow), Note: strings.Repeat("n", 500)}) != nil {
		t.Error("a note of 500 is refused")
	}
	// The same bounds hold on update.
	entry := logEffects(t, e, tk, effectAt(effectsNow, ok))[0]
	for name, f := range map[string]*apiv1.SideEffectFields{
		"update without an effect": {OccurredAt: timestamppb.New(effectsNow)},
		"update two days ahead":    effectFields(time.Now().Add(2*day), builtinRef(ok)),
		"update with unspecified":  effectFields(effectsNow, builtinRef(apiv1.BuiltinEffect_BUILTIN_EFFECT_UNSPECIFIED)),
	} {
		_, err := e.client.UpdateSideEffect(ctx, as(tk, &apiv1.UpdateSideEffectRequest{Id: entry.GetId(), SideEffect: f}))
		wantCode(t, name, err, connect.CodeInvalidArgument)
	}
	// Names.
	for name, in := range map[string][]*apiv1.SideEffectTypeInput{
		"a name of 41":     {typeInput("", strings.Repeat("a", 41))},
		"a name of spaces": {typeInput("", "   ")},
		"an empty name":    {typeInput("", "")},
	} {
		_, err := putTypeInputs(e, tk, in...)
		wantCode(t, name, err, connect.CodeInvalidArgument)
	}
	var many []*apiv1.SideEffectTypeInput
	for i := 0; i < 31; i++ {
		many = append(many, typeInput("", "Name "+string(rune('A'+i))))
	}
	_, err := putTypeInputs(e, tk, many...)
	wantCode(t, "31 names", err, connect.CodeInvalidArgument)
	if _, err := putTypeInputs(e, tk, many[:30]...); err != nil {
		t.Errorf("30 names: %v", err)
	}
	if _, err := putTypeInputs(e, tk, typeInput("", strings.Repeat("é", 40))); err != nil {
		t.Errorf("a name of 40 characters: %v", err)
	}
}

func TestSideEffectTypes(t *testing.T) {
	e, _, tk := scheduleEnv(t, effectsNow)
	got := putTypes(t, e, tk, "Tingling", "Brain fog")
	if names := typeNames(got); len(names) != 2 || names[0] != "Brain fog" || names[1] != "Tingling" {
		t.Fatalf("put returned %v, want them by name", names)
	}
	if names := typeNames(listTypes(t, e, tk)); len(names) != 2 || names[0] != "Brain fog" || names[1] != "Tingling" {
		t.Fatalf("listed %v, want them by name", names)
	}
	brain := got[0]
	entry := logEffects(t, e, tk, ownAt(effectsNow, brain.GetId()))[0]
	// Renamed in place, the other left out.
	after, err := putTypeInputs(e, tk, typeInput(brain.GetId(), "Foggy"))
	if err != nil || len(after) != 1 || after[0].GetId() != brain.GetId() || after[0].GetName() != "Foggy" {
		t.Fatalf("rename and remove: %v, %v", after, err)
	}
	read, err := e.client.GetSideEffect(context.Background(), as(tk, &apiv1.GetSideEffectRequest{Id: entry.GetId()}))
	if err != nil || read.Msg.GetSideEffect().GetName() != "Foggy" {
		t.Fatalf("entry after the rename: %v, %v", read, err)
	}
	// Spaces around a name are not stored.
	trimmed, err := putTypeInputs(e, tk, typeInput(brain.GetId(), "Foggy"), typeInput("", "  Tingling  "))
	if err != nil || len(trimmed) != 2 || trimmed[1].GetName() != "Tingling" {
		t.Fatalf("trimmed %v, %v", trimmed, err)
	}
	// An id twice.
	_, err = putTypeInputs(e, tk, typeInput(trimmed[1].GetId(), "One"), typeInput(trimmed[1].GetId(), "Two"))
	wantRefusal(t, "an id twice", err, "side_effect_type_twice")
	if names := typeNames(listTypes(t, e, tk)); len(names) != 2 || names[1] != "Tingling" {
		t.Errorf("after the refused put: %v", names)
	}
	// A name without an entry goes; the one with an entry stays.
	if left, err := putTypeInputs(e, tk, typeInput(brain.GetId(), "Foggy")); err != nil || len(left) != 1 {
		t.Errorf("removing the unused name: %v, %v", left, err)
	}
}

func TestSideEffectTypeNamesAreCaseInsensitive(t *testing.T) {
	e, _, tk := scheduleEnv(t, effectsNow)
	for _, pair := range [][2]string{{"Brain fog", "brain FOG "}, {"Übelkeit", "übelkeit"}} {
		_, err := putTypeInputs(e, tk, typeInput("", pair[0]), typeInput("", pair[1]))
		wantRefusal(t, pair[0]+" and "+pair[1], err, "side_effect_name_taken")
		if n := len(listTypes(t, e, tk)); n != 0 {
			t.Errorf("%d names stored after the refused put, want none", n)
		}
	}
	// Against a name already saved, with the same or a new id.
	got := putTypes(t, e, tk, "Übelkeit", "Other")
	_, err := putTypeInputs(e, tk, typeInput(got[0].GetId(), "Übelkeit"), typeInput("", "übelkeit"))
	wantRefusal(t, "a new name beside a kept one", err, "side_effect_name_taken")
	_, err = putTypeInputs(e, tk, typeInput(got[0].GetId(), "Übelkeit"), typeInput(got[1].GetId(), "ÜBELKEIT"))
	wantRefusal(t, "a rename onto a kept one", err, "side_effect_name_taken")
	// Swapping two names in one save is not a clash.
	cur := putTypes(t, e, tk, "One", "Two")
	swapped, err := putTypeInputs(e, tk, typeInput(cur[0].GetId(), "Two"), typeInput(cur[1].GetId(), "One"))
	if err != nil || len(swapped) != 2 || swapped[0].GetName() != "One" || swapped[0].GetId() != cur[1].GetId() ||
		swapped[1].GetName() != "Two" || swapped[1].GetId() != cur[0].GetId() {
		t.Fatalf("swap: %v, %v", swapped, err)
	}
}

func TestPutSideEffectTypesIsAllOrNothing(t *testing.T) {
	e, _, tk := scheduleEnv(t, effectsNow)
	types := putTypes(t, e, tk, "A", "B")
	a, b := types[0], types[1]
	logEffects(t, e, tk, ownAt(effectsNow, a.GetId()))
	_, err := putTypeInputs(e, tk, typeInput(b.GetId(), "C"))
	wantRefusal(t, "removing a name with entries", err, "side_effect_name_in_use")
	got := listTypes(t, e, tk)
	if names := typeNames(got); len(names) != 2 || names[0] != "A" || names[1] != "B" || got[1].GetId() != b.GetId() {
		t.Fatalf("after the refused save: %v, want A and B untouched", names)
	}
	// With the used name kept, the same save goes through.
	if _, err := putTypeInputs(e, tk, typeInput(a.GetId(), "A"), typeInput(b.GetId(), "C")); err != nil {
		t.Fatal(err)
	}
}

func TestAttributionAtTheSevenDayEdge(t *testing.T) {
	e, _, tk := scheduleEnv(t, effectsNow)
	med := addMed(t, e, tk, customMed("Pill", apiv1.Route_ROUTE_ORAL, "mg"))
	T := effectsNow.Add(-10 * day)
	dose := logDose(t, e, tk, doseAt(med.GetId(), T, 250, 0))
	nausea := apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA
	at := func(d time.Duration) *apiv1.SideEffect { return logEffects(t, e, tk, effectAt(T.Add(d), nausea))[0] }
	attributed := func(s *apiv1.SideEffect) {
		t.Helper()
		a := s.GetAttributed()
		if a.GetDoseId() != dose.GetId() || a.GetMedicationId() != med.GetId() || !a.GetTakenAt().AsTime().Equal(T) {
			t.Errorf("effect at %v: attributed %v, want the dose at T", s.GetOccurredAt().AsTime(), a)
		}
	}
	unattributed := func(s *apiv1.SideEffect) {
		t.Helper()
		if s.GetAttributed() != nil {
			t.Errorf("effect at %v: attributed %v, want none", s.GetOccurredAt().AsTime(), s.GetAttributed())
		}
	}
	attributed(at(7 * day))
	unattributed(at(7*day + time.Second))
	unattributed(at(0))
	first := at(time.Second)
	attributed(first)
	// A dose at the very second of the effect is not "before" it.
	second := logDose(t, e, tk, doseAt(med.GetId(), T.Add(time.Second), 250, 0))
	attributed(at(time.Second))
	got, err := e.client.GetSideEffect(context.Background(), as(tk, &apiv1.GetSideEffectRequest{Id: first.GetId()}))
	if err != nil {
		t.Fatal(err)
	}
	attributed(got.Msg.GetSideEffect())
	if a := at(2 * time.Second).GetAttributed(); a.GetDoseId() != second.GetId() {
		t.Errorf("a second after the second dose: %v, want the second dose", a)
	}
}

func TestAttributionTiesTakeTheHighestDoseID(t *testing.T) {
	e, _, tk := scheduleEnv(t, effectsNow)
	a := addMed(t, e, tk, customMed("A", apiv1.Route_ROUTE_ORAL, "mg"))
	b := addMed(t, e, tk, customMed("B", apiv1.Route_ROUTE_ORAL, "mg"))
	T := effectsNow.Add(-3 * day)
	d1 := logDose(t, e, tk, doseAt(a.GetId(), T, 250, 0))
	d2 := logDose(t, e, tk, doseAt(b.GetId(), T, 250, 0))
	high, medOfHigh := d1.GetId(), a.GetId()
	if d2.GetId() > high {
		high, medOfHigh = d2.GetId(), b.GetId()
	}
	got := logEffects(t, e, tk, effectAt(T.Add(day), apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA))[0].GetAttributed()
	if got.GetDoseId() != high || got.GetMedicationId() != medOfHigh {
		t.Fatalf("attributed %v, want the dose with the highest id %s", got, high)
	}
}

func TestAttributionWithTwoMedications(t *testing.T) {
	e, _, tk := scheduleEnv(t, effectsNow)
	ozempic := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	pill := addMed(t, e, tk, customMed("Pill", apiv1.Route_ROUTE_ORAL, "mg"))
	T := effectsNow.Add(-10 * day)
	oz := logDose(t, e, tk, doseAt(ozempic.GetId(), T, 250, apiv1.Site_SITE_THIGH_LEFT))
	pd := logDose(t, e, tk, doseAt(pill.GetId(), T.Add(2*day), 5, 0))
	nausea := apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA
	if a := logEffects(t, e, tk, effectAt(T.Add(day), nausea))[0].GetAttributed(); a.GetDoseId() != oz.GetId() || a.GetMedicationId() != ozempic.GetId() {
		t.Errorf("at T+1d: %v, want the Ozempic dose", a)
	}
	late := logEffects(t, e, tk, effectAt(T.Add(3*day), nausea))[0]
	if a := late.GetAttributed(); a.GetDoseId() != pd.GetId() || a.GetMedicationId() != pill.GetId() {
		t.Errorf("at T+3d: %v, want the pill's dose", a)
	}
	if _, err := e.client.ArchiveMedication(context.Background(), as(tk, &apiv1.ArchiveMedicationRequest{Id: pill.GetId()})); err != nil {
		t.Fatal(err)
	}
	got, err := e.client.GetSideEffect(context.Background(), as(tk, &apiv1.GetSideEffectRequest{Id: late.GetId()}))
	if err != nil || got.Msg.GetSideEffect().GetAttributed().GetDoseId() != pd.GetId() {
		t.Errorf("after archiving the pill: %v, %v; want it still the pill's", got, err)
	}
}

func TestAttributionFollowsDoseEdits(t *testing.T) {
	e, _, tk := scheduleEnv(t, effectsNow)
	med := addMed(t, e, tk, customMed("Pill", apiv1.Route_ROUTE_ORAL, "mg"))
	T := effectsNow.Add(-10 * day)
	dose := logDose(t, e, tk, doseAt(med.GetId(), T, 250, 0))
	entry := logEffects(t, e, tk, effectAt(T.Add(3*day), apiv1.BuiltinEffect_BUILTIN_EFFECT_FATIGUE))[0]
	ctx := context.Background()
	read := func() *apiv1.SideEffect {
		t.Helper()
		res, err := e.client.GetSideEffect(ctx, as(tk, &apiv1.GetSideEffectRequest{Id: entry.GetId()}))
		if err != nil {
			t.Fatal(err)
		}
		return res.Msg.GetSideEffect()
	}
	if read().GetAttributed().GetDoseId() != dose.GetId() {
		t.Fatalf("before the edit: %v", read().GetAttributed())
	}
	if _, err := e.client.UpdateDose(ctx, as(tk, &apiv1.UpdateDoseRequest{Id: dose.GetId(), Dose: doseAt(med.GetId(), T.Add(-5*day), 250, 0)})); err != nil {
		t.Fatal(err)
	}
	if a := read().GetAttributed(); a != nil {
		t.Fatalf("dose moved 8 days earlier: attributed %v, want none", a)
	}
	if _, err := e.client.UpdateDose(ctx, as(tk, &apiv1.UpdateDoseRequest{Id: dose.GetId(), Dose: doseAt(med.GetId(), T, 250, 0)})); err != nil {
		t.Fatal(err)
	}
	if read().GetAttributed().GetDoseId() != dose.GetId() {
		t.Fatal("dose moved back: not attributed again")
	}
	if _, err := e.client.DeleteDose(ctx, as(tk, &apiv1.DeleteDoseRequest{Id: dose.GetId()})); err != nil {
		t.Fatal(err)
	}
	if a := read().GetAttributed(); a != nil {
		t.Fatalf("dose deleted: attributed %v, want none", a)
	}
	if n := len(listEffects(t, e, tk, &apiv1.ListSideEffectsRequest{}).GetSideEffects()); n != 1 {
		t.Fatalf("listed %d after deleting the dose, want the entry still", n)
	}
}

func TestListSideEffectsCountsAndPages(t *testing.T) {
	e, _, tk := scheduleEnv(t, effectsNow)
	own := putTypes(t, e, tk, "Brain fog")[0]
	from := effectsNow.Add(-5 * day)
	nausea, headache := apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA, apiv1.BuiltinEffect_BUILTIN_EFFECT_HEADACHE
	logEffects(t, e, tk, effectAt(from.Add(-time.Hour), nausea)) // before the range
	for i, b := range []apiv1.BuiltinEffect{nausea, headache, nausea, headache, nausea} {
		logEffects(t, e, tk, effectAt(from.Add(time.Duration(i+1)*time.Hour), b))
	}
	logEffects(t, e, tk, ownAt(from.Add(10*time.Hour), own.GetId()))
	logEffects(t, e, tk, ownAt(from.Add(11*time.Hour), own.GetId()))
	wantCounts := func(c []*apiv1.EffectCount) {
		t.Helper()
		if len(c) != 3 || c[0].GetEffect().GetBuiltin() != nausea || c[0].GetCount() != 3 ||
			c[1].GetEffect().GetBuiltin() != headache || c[1].GetCount() != 2 ||
			c[2].GetEffect().GetTypeId() != own.GetId() || c[2].GetName() != "Brain fog" || c[2].GetCount() != 2 {
			t.Fatalf("counts %v, want Nausea 3, Headache 2, Brain fog 2", c)
		}
	}
	req := &apiv1.ListSideEffectsRequest{From: timestamppb.New(from), To: timestamppb.New(effectsNow), PageSize: 2}
	seen := map[string]bool{}
	var last time.Time
	pages := 0
	for {
		res := listEffects(t, e, tk, req)
		wantCounts(res.GetCounts())
		for _, s := range res.GetSideEffects() {
			if seen[s.GetId()] {
				t.Errorf("entry %s on two pages", s.GetId())
			}
			seen[s.GetId()] = true
			if at := s.GetOccurredAt().AsTime(); !last.IsZero() && at.After(last) {
				t.Errorf("not newest first: %v after %v", at, last)
			}
			last = s.GetOccurredAt().AsTime()
		}
		pages++
		if res.GetNextPageToken() == "" {
			break
		}
		req.PageToken = res.GetNextPageToken()
	}
	if len(seen) != 7 || pages != 4 {
		t.Fatalf("%d entries on %d pages, want 7 on 4", len(seen), pages)
	}
	whole := listEffects(t, e, tk, &apiv1.ListSideEffectsRequest{})
	if len(whole.GetSideEffects()) != 8 {
		t.Errorf("unbounded list holds %d, want 8", len(whole.GetSideEffects()))
	}
}

func TestTimelineMergesSideEffects(t *testing.T) {
	e, _, tk := weightEnv(t, effectsNow, "UTC")
	ctx := context.Background()
	med := addMed(t, e, tk, customMed("Pill", apiv1.Route_ROUTE_ORAL, "mg"))
	logDose(t, e, tk, doseAt(med.GetId(), effectsNow.Add(-3*time.Hour), 250, 0))
	logWeight(t, e, tk, weighed(effectsNow.Add(-2*time.Hour), grams(80000)))
	se := logEffects(t, e, tk, effectAt(effectsNow.Add(-time.Hour), apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA))[0]
	res, err := e.client.GetTimeline(ctx, as(tk, &apiv1.GetTimelineRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	es := res.Msg.GetEntries()
	if len(es) != 3 || es[0].GetSideEffect().GetId() != se.GetId() || es[1].GetWeight() == nil || es[2].GetDose() == nil {
		t.Fatalf("timeline %v, want the side effect, the weight, the dose", es)
	}
	if es[0].GetSideEffect().GetAttributed() == nil {
		t.Errorf("timeline side effect carries no attribution: %v", es[0])
	}
	only, err := e.client.GetTimeline(ctx, as(tk, &apiv1.GetTimelineRequest{Types: []apiv1.EntryType{apiv1.EntryType_ENTRY_TYPE_SIDE_EFFECT}}))
	if err != nil || len(only.Msg.GetEntries()) != 1 || only.Msg.GetEntries()[0].GetSideEffect().GetId() != se.GetId() {
		t.Fatalf("side effects only: %v, %v", only, err)
	}
	noSide, err := e.client.GetTimeline(ctx, as(tk, &apiv1.GetTimelineRequest{Types: []apiv1.EntryType{apiv1.EntryType_ENTRY_TYPE_WEIGHT}}))
	if err != nil || len(noSide.Msg.GetEntries()) != 1 || noSide.Msg.GetEntries()[0].GetWeight() == nil {
		t.Fatalf("weights only: %v, %v", noSide, err)
	}
	var found bool
	for _, entry := range home(t, e, tk).GetLatest() {
		found = found || entry.GetSideEffect().GetId() == se.GetId()
	}
	if !found {
		t.Error("Home's latest lacks the side effect")
	}
}

func TestSideEffectLogsCarryNoName(t *testing.T) {
	e, _, tk := scheduleEnv(t, effectsNow)
	brain := putTypes(t, e, tk, "Brain fog")[0]
	logEffects(t, e, tk, &apiv1.LogSideEffectsRequest{TypeIds: []string{brain.GetId()}, OccurredAt: timestamppb.New(effectsNow), Note: "private words"})
	if _, err := putTypeInputs(e, tk, typeInput(brain.GetId(), "Fuzzy head")); err != nil {
		t.Fatal(err)
	}
	// A refused put, by use and by clash.
	_, err := putTypeInputs(e, tk)
	wantRefusal(t, "removing a used name", err, "side_effect_name_in_use")
	_, err = putTypeInputs(e, tk, typeInput(brain.GetId(), "Fuzzy head"), typeInput("", "FUZZY HEAD"))
	wantRefusal(t, "a clash", err, "side_effect_name_taken")
	_, err = putTypeInputs(e, tk, typeInput("no-such-type", "Ghost name"))
	wantCode(t, "an unknown id", err, connect.CodeNotFound)
	logs := e.log.String()
	for _, secret := range []string{"Brain fog", "brain fog", "Fuzzy head", "FUZZY HEAD", "Ghost name", "private words"} {
		if strings.Contains(logs, secret) {
			t.Errorf("the log holds %q:\n%s", secret, logs)
		}
	}
}
