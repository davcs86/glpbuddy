package service_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

func catalogMed(id, brand string) *apiv1.CreateMedicationRequest {
	return &apiv1.CreateMedicationRequest{Source: &apiv1.CreateMedicationRequest_CatalogId{CatalogId: id}, Brand: brand}
}

func customMed(name string, route apiv1.Route, unit string) *apiv1.CreateMedicationRequest {
	return &apiv1.CreateMedicationRequest{Source: &apiv1.CreateMedicationRequest_Custom{Custom: &apiv1.CustomMedication{
		Name: name, Route: route, Unit: unit}}}
}

func addMed(t *testing.T, e env, token string, req *apiv1.CreateMedicationRequest) *apiv1.Medication {
	t.Helper()
	res, err := e.client.CreateMedication(context.Background(), as(token, req))
	if err != nil {
		t.Fatalf("create medication: %v", err)
	}
	return res.Msg.GetMedication()
}

func doseAt(medID string, at time.Time, amount int64, site apiv1.Site) *apiv1.DoseFields {
	return &apiv1.DoseFields{MedicationId: medID, TakenAt: timestamppb.New(at), AmountMinor: amount, Site: site}
}

func logDose(t *testing.T, e env, token string, d *apiv1.DoseFields) *apiv1.Dose {
	t.Helper()
	res, err := e.client.LogDose(context.Background(), as(token, &apiv1.LogDoseRequest{Dose: d}))
	if err != nil {
		t.Fatalf("log dose: %v", err)
	}
	return res.Msg.GetDose()
}

func wantCode(t *testing.T, what string, err error, code connect.Code) {
	t.Helper()
	if connect.CodeOf(err) != code {
		t.Errorf("%s: %v, want %v", what, err, code)
	}
}

func TestCreateMedicationFromCatalogue(t *testing.T) {
	e := newEnv(t)
	_, tk := e.signIn(t, "pat", "member")
	ctx := context.Background()
	m := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	if m.GetName() != "Ozempic" || m.GetBrand() != "Ozempic" || m.GetCatalogId() != "semaglutide-injection" ||
		m.GetRoute() != apiv1.Route_ROUTE_INJECTION || m.GetUnit() != "mg" || m.GetArchived() || m.GetDoseCount() != 0 ||
		m.GetFirstDoseAt() != nil || m.HalfLifeHours != nil {
		t.Fatalf("medication %v, want Ozempic, semaglutide injection, mg", m)
	}
	withStrength := catalogMed("semaglutide-injection", "Wegovy")
	withStrength.StrengthMinor = 250
	if got := addMed(t, e, tk, withStrength); got.GetStrengthMinor() != 250 || m.GetStrengthMinor() != 0 {
		t.Fatalf("strengths %d and %d, want 250 as given and 0 when none was", got.GetStrengthMinor(), m.GetStrengthMinor())
	}
	negative := catalogMed("semaglutide-injection", "")
	negative.StrengthMinor = -1
	_, err := e.client.CreateMedication(ctx, as(tk, negative))
	wantCode(t, "a negative strength", err, connect.CodeInvalidArgument)
	generic := addMed(t, e, tk, catalogMed("tirzepatide-injection", ""))
	if generic.GetName() != "tirzepatide" || generic.GetColourSlot() == m.GetColourSlot() {
		t.Fatalf("medication %v, want the generic name and a colour of its own", generic)
	}
	_, err = e.client.CreateMedication(ctx, as(tk, catalogMed("semaglutide-injection", "Mounjaro")))
	wantCode(t, "a brand of another entry", err, connect.CodeInvalidArgument)
	_, err = e.client.CreateMedication(ctx, as(tk, catalogMed("no-such-entry", "")))
	wantCode(t, "an unknown catalogue id", err, connect.CodeInvalidArgument)
	withBrand := customMed("Mine", apiv1.Route_ROUTE_INJECTION, "mg")
	withBrand.Brand = "Ozempic"
	_, err = e.client.CreateMedication(ctx, as(tk, withBrand))
	wantCode(t, "a brand on a custom medication", err, connect.CodeInvalidArgument)
	_, err = e.client.CreateMedication(ctx, as(tk, &apiv1.CreateMedicationRequest{}))
	wantCode(t, "no source", err, connect.CodeInvalidArgument)
}

func TestCreateCustomMedication(t *testing.T) {
	e := newEnv(t)
	_, tk := e.signIn(t, "pat", "member")
	ctx := context.Background()
	plain := addMed(t, e, tk, customMed("Compounded sema", apiv1.Route_ROUTE_INJECTION, "units"))
	if plain.GetName() != "Compounded sema" || plain.GetCatalogId() != "" || plain.GetUnit() != "units" || plain.HalfLifeHours != nil {
		t.Fatalf("medication %v, want the custom one without values", plain)
	}
	both := customMed("With values", apiv1.Route_ROUTE_ORAL, "mcg")
	both.GetCustom().HalfLifeHours, both.GetCustom().TimeToPeakHours = proto.Float64(100), proto.Float64(2)
	m := addMed(t, e, tk, both)
	if m.GetHalfLifeHours() != 100 || m.GetTimeToPeakHours() != 2 || m.GetRoute() != apiv1.Route_ROUTE_ORAL {
		t.Fatalf("medication %v, want both values", m)
	}
	one := customMed("One value", apiv1.Route_ROUTE_ORAL, "mg")
	one.GetCustom().HalfLifeHours = proto.Float64(100)
	_, err := e.client.CreateMedication(ctx, as(tk, one))
	wantCode(t, "one value of two", err, connect.CodeInvalidArgument)
	tooLong := customMed("Too long", apiv1.Route_ROUTE_ORAL, "mg")
	tooLong.GetCustom().HalfLifeHours, tooLong.GetCustom().TimeToPeakHours = proto.Float64(10), proto.Float64(15)
	_, err = e.client.CreateMedication(ctx, as(tk, tooLong))
	wantCode(t, "a time to peak no curve can reach", err, connect.CodeInvalidArgument)
	if err != nil && connect.CodeOf(err) == connect.CodeInvalidArgument && !strings.Contains(err.Error(), "time_to_peak_too_long") {
		t.Errorf("refusal %v, want time_to_peak_too_long", err)
	}
	_, err = e.client.CreateMedication(ctx, as(tk, customMed("Bad unit", apiv1.Route_ROUTE_ORAL, "g")))
	wantCode(t, "a unit glpbuddy does not know", err, connect.CodeInvalidArgument)
	_, err = e.client.CreateMedication(ctx, as(tk, customMed("", apiv1.Route_ROUTE_ORAL, "mg")))
	wantCode(t, "no name", err, connect.CodeInvalidArgument)
}

func TestUpdateMedication(t *testing.T) {
	e := newEnv(t)
	_, tk := e.signIn(t, "pat", "member")
	ctx := context.Background()
	cat := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	res, err := e.client.UpdateMedication(ctx, as(tk, &apiv1.UpdateMedicationRequest{Id: cat.GetId(), Brand: proto.String("Wegovy")}))
	if err != nil || res.Msg.GetMedication().GetName() != "Wegovy" {
		t.Fatalf("brand change: %v, %v; want Wegovy", res, err)
	}
	_, err = e.client.UpdateMedication(ctx, as(tk, &apiv1.UpdateMedicationRequest{Id: cat.GetId(),
		Custom: &apiv1.CustomMedication{Name: "x", Route: apiv1.Route_ROUTE_INJECTION, Unit: "mg"}}))
	wantCode(t, "custom values on a catalogue medication", err, connect.CodeInvalidArgument)
	_, err = e.client.UpdateMedication(ctx, as(tk, &apiv1.UpdateMedicationRequest{Id: cat.GetId(), Brand: proto.String("Trulicity")}))
	wantCode(t, "a brand of another entry", err, connect.CodeInvalidArgument)

	own := addMed(t, e, tk, customMed("Mine", apiv1.Route_ROUTE_INJECTION, "mg"))
	edit := &apiv1.CustomMedication{Name: "Mine, renamed", Route: apiv1.Route_ROUTE_INJECTION, Unit: "mg",
		HalfLifeHours: proto.Float64(120), TimeToPeakHours: proto.Float64(48)}
	res, err = e.client.UpdateMedication(ctx, as(tk, &apiv1.UpdateMedicationRequest{Id: own.GetId(), Custom: edit}))
	if err != nil || res.Msg.GetMedication().GetName() != "Mine, renamed" || res.Msg.GetMedication().GetHalfLifeHours() != 120 {
		t.Fatalf("custom edit: %v, %v", res, err)
	}
	moved := proto.Clone(edit).(*apiv1.CustomMedication)
	moved.Route = apiv1.Route_ROUTE_ORAL
	_, err = e.client.UpdateMedication(ctx, as(tk, &apiv1.UpdateMedicationRequest{Id: own.GetId(), Custom: moved}))
	wantCode(t, "a changed route", err, connect.CodeInvalidArgument)
	_, err = e.client.UpdateMedication(ctx, as(tk, &apiv1.UpdateMedicationRequest{Id: own.GetId(), Brand: proto.String("Ozempic")}))
	wantCode(t, "a brand on a custom medication", err, connect.CodeInvalidArgument)
}

func TestActiveMedicationsAreCapped(t *testing.T) {
	e := newEnv(t)
	_, tk := e.signIn(t, "pat", "member")
	ctx := context.Background()
	var meds []*apiv1.Medication
	for i := range 8 {
		meds = append(meds, addMed(t, e, tk, customMed("Med "+string(rune('A'+i)), apiv1.Route_ROUTE_ORAL, "mg")))
	}
	slots := map[int32]bool{}
	for _, m := range meds {
		slots[m.GetColourSlot()] = true
	}
	if len(slots) != 8 {
		t.Fatalf("colour slots %v, want eight different ones", slots)
	}
	_, err := e.client.CreateMedication(ctx, as(tk, customMed("Ninth", apiv1.Route_ROUTE_ORAL, "mg")))
	wantCode(t, "a ninth active medication", err, connect.CodeFailedPrecondition)
	if _, err := e.client.ArchiveMedication(ctx, as(tk, &apiv1.ArchiveMedicationRequest{Id: meds[0].GetId()})); err != nil {
		t.Fatal(err)
	}
	addMed(t, e, tk, customMed("Ninth", apiv1.Route_ROUTE_ORAL, "mg"))
	_, err = e.client.RestoreMedication(ctx, as(tk, &apiv1.RestoreMedicationRequest{Id: meds[0].GetId()}))
	wantCode(t, "restoring with eight active", err, connect.CodeFailedPrecondition)
	if _, err := e.client.ArchiveMedication(ctx, as(tk, &apiv1.ArchiveMedicationRequest{Id: meds[1].GetId()})); err != nil {
		t.Fatal(err)
	}
	if _, err := e.client.RestoreMedication(ctx, as(tk, &apiv1.RestoreMedicationRequest{Id: meds[0].GetId()})); err != nil {
		t.Fatalf("restoring with seven active: %v", err)
	}
	list, err := e.client.ListMedications(ctx, as(tk, &apiv1.ListMedicationsRequest{}))
	if err != nil || len(list.Msg.GetMedications()) != 8 || list.Msg.GetMaxActive() != 8 {
		t.Fatalf("active medications %v, %v; want eight, and eight the most", list, err)
	}
}

func TestDeleteAndArchiveMedication(t *testing.T) {
	e := newEnv(t)
	_, tk := e.signIn(t, "pat", "member")
	ctx := context.Background()
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	first := time.Now().Add(-48 * time.Hour).Truncate(time.Second)
	last := first.Add(24 * time.Hour)
	logDose(t, e, tk, doseAt(med.GetId(), first, 250, apiv1.Site_SITE_THIGH_LEFT))
	logDose(t, e, tk, doseAt(med.GetId(), last, 500, apiv1.Site_SITE_THIGH_RIGHT))
	_, err := e.client.DeleteMedication(ctx, as(tk, &apiv1.DeleteMedicationRequest{Id: med.GetId()}))
	wantCode(t, "deleting a medication with doses", err, connect.CodeFailedPrecondition)
	if _, err := e.client.ArchiveMedication(ctx, as(tk, &apiv1.ArchiveMedicationRequest{Id: med.GetId()})); err != nil {
		t.Fatal(err)
	}
	active, err := e.client.ListMedications(ctx, as(tk, &apiv1.ListMedicationsRequest{}))
	if err != nil || len(active.Msg.GetMedications()) != 0 {
		t.Fatalf("active medications %v, %v; want none", active, err)
	}
	all, err := e.client.ListMedications(ctx, as(tk, &apiv1.ListMedicationsRequest{IncludeArchived: true}))
	if err != nil || len(all.Msg.GetMedications()) != 1 {
		t.Fatalf("all medications %v, %v; want the archived one", all, err)
	}
	got := all.Msg.GetMedications()[0]
	if !got.GetArchived() || got.GetDoseCount() != 2 || !got.GetFirstDoseAt().AsTime().Equal(first) || !got.GetLastDoseAt().AsTime().Equal(last) {
		t.Fatalf("archived medication %v, want two doses from %v to %v", got, first, last)
	}
	doses, err := e.client.ListDoses(ctx, as(tk, &apiv1.ListDosesRequest{}))
	if err != nil || len(doses.Msg.GetDoses()) != 2 {
		t.Fatalf("doses after archiving %v, %v; want both kept", doses, err)
	}
	unused := addMed(t, e, tk, customMed("Never taken", apiv1.Route_ROUTE_ORAL, "mg"))
	if _, err := e.client.DeleteMedication(ctx, as(tk, &apiv1.DeleteMedicationRequest{Id: unused.GetId()})); err != nil {
		t.Fatalf("deleting a medication without doses: %v", err)
	}
	all, _ = e.client.ListMedications(ctx, as(tk, &apiv1.ListMedicationsRequest{IncludeArchived: true}))
	if len(all.Msg.GetMedications()) != 1 {
		t.Fatalf("medications after the delete %v, want one", all.Msg.GetMedications())
	}
}

func TestDoseRoundTrip(t *testing.T) {
	e := newEnv(t)
	_, tk := e.signIn(t, "pat", "member")
	ctx := context.Background()
	med := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	at := time.Now().Add(-time.Hour).Truncate(time.Second)
	fields := doseAt(med.GetId(), at, 250, apiv1.Site_SITE_ABDOMEN_LOWER_LEFT)
	fields.Note = "left side"
	d := logDose(t, e, tk, fields)
	if d.GetId() == "" || d.GetAmountMinor() != 250 || d.GetUnit() != "mg" || d.GetSite() != apiv1.Site_SITE_ABDOMEN_LOWER_LEFT ||
		d.GetNote() != "left side" || !d.GetTakenAt().AsTime().Equal(at) || d.GetMedicationId() != med.GetId() {
		t.Fatalf("dose %v, want what was logged", d)
	}
	got, err := e.client.GetDose(ctx, as(tk, &apiv1.GetDoseRequest{Id: d.GetId()}))
	if err != nil || !proto.Equal(got.Msg.GetDose(), d) {
		t.Fatalf("get dose %v, %v; want %v", got, err, d)
	}
	upd := doseAt(med.GetId(), at.Add(-time.Hour), 500, apiv1.Site_SITE_UNSPECIFIED)
	res, err := e.client.UpdateDose(ctx, as(tk, &apiv1.UpdateDoseRequest{Id: d.GetId(), Dose: upd}))
	if err != nil {
		t.Fatal(err)
	}
	if u := res.Msg.GetDose(); u.GetAmountMinor() != 500 || u.GetSite() != apiv1.Site_SITE_UNSPECIFIED || u.GetNote() != "" || u.GetId() != d.GetId() {
		t.Fatalf("updated dose %v, want the new fields", u)
	}
	list, err := e.client.ListDoses(ctx, as(tk, &apiv1.ListDosesRequest{}))
	if err != nil || len(list.Msg.GetDoses()) != 1 || list.Msg.GetDoses()[0].GetAmountMinor() != 500 {
		t.Fatalf("doses %v, %v; want the updated one", list, err)
	}
	if _, err := e.client.DeleteDose(ctx, as(tk, &apiv1.DeleteDoseRequest{Id: d.GetId()})); err != nil {
		t.Fatal(err)
	}
	_, err = e.client.DeleteDose(ctx, as(tk, &apiv1.DeleteDoseRequest{Id: d.GetId()}))
	wantCode(t, "deleting a deleted dose", err, connect.CodeNotFound)
	_, err = e.client.GetDose(ctx, as(tk, &apiv1.GetDoseRequest{Id: d.GetId()}))
	wantCode(t, "reading a deleted dose", err, connect.CodeNotFound)
	list, _ = e.client.ListDoses(ctx, as(tk, &apiv1.ListDosesRequest{}))
	if len(list.Msg.GetDoses()) != 0 {
		t.Fatalf("doses after the delete %v, want none", list.Msg.GetDoses())
	}
}

func TestDoseRules(t *testing.T) {
	e := newEnv(t)
	_, tk := e.signIn(t, "pat", "member")
	ctx := context.Background()
	shot := addMed(t, e, tk, catalogMed("semaglutide-injection", ""))
	pill := addMed(t, e, tk, catalogMed("semaglutide-oral", "Rybelsus"))
	now := time.Now()
	refused := map[string]*apiv1.DoseFields{
		"a pill with a site":   doseAt(pill.GetId(), now, 3000, apiv1.Site_SITE_THIGH_LEFT),
		"two days ahead":       doseAt(shot.GetId(), now.Add(48*time.Hour), 250, apiv1.Site_SITE_THIGH_LEFT),
		"before 2000":          doseAt(shot.GetId(), time.Date(1999, 12, 31, 23, 0, 0, 0, time.UTC), 250, 0),
		"a zero amount":        doseAt(shot.GetId(), now, 0, 0),
		"a negative amount":    doseAt(shot.GetId(), now, -250, 0),
		"an undefined site":    doseAt(shot.GetId(), now, 250, apiv1.Site(99)),
		"a 501-character note": {MedicationId: shot.GetId(), TakenAt: timestamppb.New(now), AmountMinor: 250, Note: strings.Repeat("n", 501)},
		"no time":              {MedicationId: shot.GetId(), AmountMinor: 250},
	}
	for name, d := range refused {
		_, err := e.client.LogDose(ctx, as(tk, &apiv1.LogDoseRequest{Dose: d}))
		wantCode(t, name, err, connect.CodeInvalidArgument)
	}
	logDose(t, e, tk, doseAt(shot.GetId(), now, 250, 0))
	logDose(t, e, tk, doseAt(pill.GetId(), now.Add(time.Hour), 3000, 0))
	ok := logDose(t, e, tk, doseAt(shot.GetId(), time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), 250, apiv1.Site_SITE_THIGH_LEFT))
	_, err := e.client.UpdateDose(ctx, as(tk, &apiv1.UpdateDoseRequest{Id: ok.GetId(), Dose: doseAt(pill.GetId(), now, 3000, apiv1.Site_SITE_THIGH_LEFT)}))
	wantCode(t, "moving a dose to a pill with its site", err, connect.CodeInvalidArgument)
}

func TestOtherPersonsIdsAreNotFound(t *testing.T) {
	e := newEnv(t)
	_, ana := e.signIn(t, "ana", "member")
	_, ben := e.signIn(t, "ben", "member")
	ctx := context.Background()
	med := addMed(t, e, ana, catalogMed("semaglutide-injection", "Ozempic"))
	dose := logDose(t, e, ana, doseAt(med.GetId(), time.Now(), 250, apiv1.Site_SITE_THIGH_LEFT))
	bensMed := addMed(t, e, ben, customMed("Ben's", apiv1.Route_ROUTE_INJECTION, "mg"))
	bensDose := logDose(t, e, ben, doseAt(bensMed.GetId(), time.Now(), 250, 0))
	put(t, e, ana, putReq(med.GetId(), 7, time.Now().Format(time.DateOnly), "00:00", step(250, 0)))
	put(t, e, ben, putReq(bensMed.GetId(), 7, time.Now().Format(time.DateOnly), "00:00", step(250, 0)))
	occ := upcoming(t, e, ana, med.GetId())[0]
	calls := map[string]func(medID, doseID, occID string) error{
		"LogDose": func(m, _, _ string) error {
			_, err := e.client.LogDose(ctx, as(ben, &apiv1.LogDoseRequest{Dose: doseAt(m, time.Now(), 250, 0)}))
			return err
		},
		"UpdateDose": func(_, d, _ string) error {
			_, err := e.client.UpdateDose(ctx, as(ben, &apiv1.UpdateDoseRequest{Id: d, Dose: doseAt(bensMed.GetId(), time.Now(), 250, 0)}))
			return err
		},
		"UpdateDose onto their medication": func(m, _, _ string) error {
			_, err := e.client.UpdateDose(ctx, as(ben, &apiv1.UpdateDoseRequest{Id: bensDose.GetId(), Dose: doseAt(m, time.Now(), 250, 0)}))
			return err
		},
		"GetDose": func(_, d, _ string) error {
			_, err := e.client.GetDose(ctx, as(ben, &apiv1.GetDoseRequest{Id: d}))
			return err
		},
		"DeleteDose": func(_, d, _ string) error {
			_, err := e.client.DeleteDose(ctx, as(ben, &apiv1.DeleteDoseRequest{Id: d}))
			return err
		},
		"UpdateMedication": func(m, _, _ string) error {
			_, err := e.client.UpdateMedication(ctx, as(ben, &apiv1.UpdateMedicationRequest{Id: m, Brand: proto.String("Wegovy")}))
			return err
		},
		"ArchiveMedication": func(m, _, _ string) error {
			_, err := e.client.ArchiveMedication(ctx, as(ben, &apiv1.ArchiveMedicationRequest{Id: m}))
			return err
		},
		"RestoreMedication": func(m, _, _ string) error {
			_, err := e.client.RestoreMedication(ctx, as(ben, &apiv1.RestoreMedicationRequest{Id: m}))
			return err
		},
		"DeleteMedication": func(m, _, _ string) error {
			_, err := e.client.DeleteMedication(ctx, as(ben, &apiv1.DeleteMedicationRequest{Id: m}))
			return err
		},
		"GetSchedule": func(m, _, _ string) error {
			_, err := e.client.GetSchedule(ctx, as(ben, &apiv1.GetScheduleRequest{MedicationId: m}))
			return err
		},
		"PutSchedule": func(m, _, _ string) error {
			_, err := e.client.PutSchedule(ctx, as(ben, putReq(m, 7, "2026-03-02", "09:00", step(250, 0))))
			return err
		},
		"PauseSchedule": func(m, _, _ string) error {
			_, err := e.client.PauseSchedule(ctx, as(ben, &apiv1.PauseScheduleRequest{MedicationId: m}))
			return err
		},
		"ResumeSchedule": func(m, _, _ string) error {
			_, err := e.client.ResumeSchedule(ctx, as(ben, &apiv1.ResumeScheduleRequest{MedicationId: m}))
			return err
		},
		"ListUpcoming": func(m, _, _ string) error {
			_, err := e.client.ListUpcoming(ctx, as(ben, &apiv1.ListUpcomingRequest{MedicationId: m}))
			return err
		},
		"MatchDose": func(m, _, _ string) error {
			_, err := e.client.MatchDose(ctx, as(ben, &apiv1.MatchDoseRequest{MedicationId: m, TakenAt: timestamppb.Now()}))
			return err
		},
		"MatchDose with their dose": func(_, d, _ string) error {
			_, err := e.client.MatchDose(ctx, as(ben, &apiv1.MatchDoseRequest{MedicationId: bensMed.GetId(), TakenAt: timestamppb.Now(), DoseId: d}))
			return err
		},
		"SkipOccurrence": func(_, _, o string) error {
			_, err := e.client.SkipOccurrence(ctx, as(ben, &apiv1.SkipOccurrenceRequest{Id: o}))
			return err
		},
		"AnswerLateDose": func(_, d, _ string) error {
			_, err := e.client.AnswerLateDose(ctx, as(ben, &apiv1.AnswerLateDoseRequest{DoseId: d, Answer: apiv1.LateState_LATE_STATE_KEEP}))
			return err
		},
	}
	for name, call := range calls {
		theirs := call(med.GetId(), dose.GetId(), occ.GetId())
		unknown := call("no-such-medication", "no-such-dose", "no-such-occurrence")
		if connect.CodeOf(theirs) != connect.CodeNotFound || theirs.Error() != unknown.Error() {
			t.Errorf("%s with another person's id: %v; with an unknown id: %v; want the same not_found", name, theirs, unknown)
		}
	}
	anasDevice, _, _ := registerDevice(t, e, ana, 1)
	_, theirs := e.client.RemovePushDevice(ctx, as(ben, &apiv1.RemovePushDeviceRequest{Id: anasDevice.GetId()}))
	_, unknown := e.client.RemovePushDevice(ctx, as(ben, &apiv1.RemovePushDeviceRequest{Id: "no-such-device"}))
	if connect.CodeOf(theirs) != connect.CodeNotFound || theirs.Error() != unknown.Error() {
		t.Errorf("RemovePushDevice with another person's id: %v; with an unknown id: %v; want the same not_found", theirs, unknown)
	}
	if got := notificationSettings(t, e, ana).GetDevices(); len(got) != 1 || got[0].GetId() != anasDevice.GetId() {
		t.Fatalf("ana's devices %v, want her device kept", got)
	}
	weight := logWeight(t, e, ana, weighed(time.Now(), grams(80000)))
	logWeight(t, e, ben, weighed(time.Now(), grams(70000)))
	weightCalls := map[string]func(medID, weightID string) error{
		"GetWeight": func(_, w string) error {
			_, err := e.client.GetWeight(ctx, as(ben, &apiv1.GetWeightRequest{Id: w}))
			return err
		},
		"UpdateWeight": func(_, w string) error {
			_, err := e.client.UpdateWeight(ctx, as(ben, &apiv1.UpdateWeightRequest{Id: w, Weight: weighed(time.Now(), grams(60000))}))
			return err
		},
		"DeleteWeight": func(_, w string) error {
			_, err := e.client.DeleteWeight(ctx, as(ben, &apiv1.DeleteWeightRequest{Id: w}))
			return err
		},
		"GetWeightSeries": func(m, _ string) error {
			_, err := e.client.GetWeightSeries(ctx, as(ben, &apiv1.GetWeightSeriesRequest{Range: apiv1.WeightRange_WEIGHT_RANGE_WEEK, MedicationId: m}))
			return err
		},
		"GetInsights": func(m, _ string) error {
			_, err := e.client.GetInsights(ctx, as(ben, &apiv1.GetInsightsRequest{Range: apiv1.InsightsRange_INSIGHTS_RANGE_THREE_MONTHS, MedicationId: m}))
			return err
		},
	}
	for name, call := range weightCalls {
		theirs := call(med.GetId(), weight.GetId())
		unknown := call("no-such-medication", "no-such-weight")
		if connect.CodeOf(theirs) != connect.CodeNotFound || theirs.Error() != unknown.Error() {
			t.Errorf("%s with another person's id: %v; with an unknown id: %v; want the same not_found", name, theirs, unknown)
		}
	}
	if got, err := e.client.GetWeight(ctx, as(ana, &apiv1.GetWeightRequest{Id: weight.GetId()})); err != nil || got.Msg.GetWeight().GetWeight().GetGrams() != 80000 {
		t.Fatalf("ana's weight %v, %v; want it untouched", got, err)
	}
	if bens, err := e.client.ListWeights(ctx, as(ben, &apiv1.ListWeightsRequest{})); err != nil || len(bens.Msg.GetWeights()) != 1 || bens.Msg.GetWeights()[0].GetWeight().GetGrams() != 70000 {
		t.Fatalf("ben's weights %v, %v; want his own only", bens, err)
	}
	anasType := putTypes(t, e, ana, "Brain fog")[0]
	anasEntry := logEffects(t, e, ana, ownAt(time.Now(), anasType.GetId()))[0]
	bensEntry := logEffects(t, e, ben, effectAt(time.Now(), apiv1.BuiltinEffect_BUILTIN_EFFECT_FATIGUE))[0]
	effectCalls := map[string]func(entryID, typeID string) error{
		"GetSideEffect": func(en, _ string) error {
			_, err := e.client.GetSideEffect(ctx, as(ben, &apiv1.GetSideEffectRequest{Id: en}))
			return err
		},
		"UpdateSideEffect": func(en, _ string) error {
			_, err := e.client.UpdateSideEffect(ctx, as(ben, &apiv1.UpdateSideEffectRequest{Id: en,
				SideEffect: effectFields(time.Now(), builtinRef(apiv1.BuiltinEffect_BUILTIN_EFFECT_NAUSEA))}))
			return err
		},
		"DeleteSideEffect": func(en, _ string) error {
			_, err := e.client.DeleteSideEffect(ctx, as(ben, &apiv1.DeleteSideEffectRequest{Id: en}))
			return err
		},
		"UpdateSideEffect onto their name": func(_, ty string) error {
			_, err := e.client.UpdateSideEffect(ctx, as(ben, &apiv1.UpdateSideEffectRequest{Id: bensEntry.GetId(),
				SideEffect: effectFields(time.Now(), typeRef(ty))}))
			return err
		},
		"LogSideEffects with their name": func(_, ty string) error {
			_, err := e.client.LogSideEffects(ctx, as(ben, ownAt(time.Now(), ty)))
			return err
		},
		"PutSideEffectTypes naming their name": func(_, ty string) error {
			_, err := putTypeInputs(e, ben, typeInput(ty, "Renamed"))
			return err
		},
	}
	for name, call := range effectCalls {
		theirs := call(anasEntry.GetId(), anasType.GetId())
		unknown := call("no-such-side-effect", "no-such-type")
		if connect.CodeOf(theirs) != connect.CodeNotFound || theirs.Error() != unknown.Error() {
			t.Errorf("%s with another person's id: %v; with an unknown id: %v; want the same not_found", name, theirs, unknown)
		}
	}
	if got, err := e.client.GetSideEffect(ctx, as(ana, &apiv1.GetSideEffectRequest{Id: anasEntry.GetId()})); err != nil ||
		got.Msg.GetSideEffect().GetEffect().GetTypeId() != anasType.GetId() || got.Msg.GetSideEffect().GetName() != "Brain fog" {
		t.Fatalf("ana's side effect %v, %v; want it untouched", got, err)
	}
	if names := typeNames(listTypes(t, e, ana)); len(names) != 1 || names[0] != "Brain fog" {
		t.Fatalf("ana's names %v, want hers untouched", names)
	}
	if bens := listEffects(t, e, ben, &apiv1.ListSideEffectsRequest{}).GetSideEffects(); len(bens) != 1 || bens[0].GetId() != bensEntry.GetId() {
		t.Fatalf("ben's side effects %v, want his own only", bens)
	}
	if names := typeNames(listTypes(t, e, ben)); len(names) != 0 {
		t.Fatalf("ben's names %v, want none", names)
	}
	intake := logIntake(t, e, ana, protein(time.Now(), 30))
	intakeCalls := map[string]func(id string) error{
		"GetIntake": func(id string) error {
			_, err := e.client.GetIntake(ctx, as(ben, &apiv1.GetIntakeRequest{Id: id}))
			return err
		},
		"UpdateIntake": func(id string) error {
			_, err := e.client.UpdateIntake(ctx, as(ben, &apiv1.UpdateIntakeRequest{Id: id, Intake: protein(time.Now(), 99)}))
			return err
		},
		"DeleteIntake": func(id string) error {
			_, err := e.client.DeleteIntake(ctx, as(ben, &apiv1.DeleteIntakeRequest{Id: id}))
			return err
		},
	}
	for name, call := range intakeCalls {
		theirs := call(intake.GetId())
		unknown := call("no-such-intake")
		if connect.CodeOf(theirs) != connect.CodeNotFound || theirs.Error() != unknown.Error() {
			t.Errorf("%s with another person's id: %v; with an unknown id: %v; want the same not_found", name, theirs, unknown)
		}
	}
	if got := getIntake(t, e, ana, intake.GetId()); got.GetProteinGrams() != 30 {
		t.Fatalf("ana's intake %v, want it untouched", got)
	}
	if bens, err := e.client.ListIntakes(ctx, as(ben, &apiv1.ListIntakesRequest{})); err != nil || len(bens.Msg.GetIntakes()) != 0 {
		t.Fatalf("ben's intakes %v, %v; want none", bens, err)
	}
	list, err := e.client.ListDoses(ctx, as(ben, &apiv1.ListDosesRequest{}))
	if err != nil || len(list.Msg.GetDoses()) != 1 || list.Msg.GetDoses()[0].GetId() != bensDose.GetId() {
		t.Fatalf("ben's doses %v, %v; want his own only", list, err)
	}
	meds, err := e.client.ListMedications(ctx, as(ben, &apiv1.ListMedicationsRequest{IncludeArchived: true}))
	if err != nil || len(meds.Msg.GetMedications()) != 1 {
		t.Fatalf("ben's medications %v, %v; want his own only", meds, err)
	}
	sites, err := e.client.GetSites(ctx, as(ben, &apiv1.GetSitesRequest{}))
	if err != nil || sites.Msg.GetNext() != apiv1.Site_SITE_ABDOMEN_UPPER_LEFT {
		t.Fatalf("ben's sites %v, %v; want ana's dose not to count", sites, err)
	}
	if got := upcoming(t, e, ben, ""); len(got) == 0 || got[0].GetMedicationId() != bensMed.GetId() {
		t.Fatalf("ben's upcoming %v, want his own only", got)
	}
	for _, o := range upcoming(t, e, ben, "") {
		if o.GetMedicationId() != bensMed.GetId() {
			t.Fatalf("ben sees ana's scheduled dose %v", o)
		}
	}
	if s := getSchedule(t, e, ana, med.GetId()); s.GetPaused() || s.GetIntervalDays() != 7 {
		t.Fatalf("ana's schedule %v, want it untouched", s)
	}
	mine, _ := e.client.ListDoses(ctx, as(ana, &apiv1.ListDosesRequest{}))
	if len(mine.Msg.GetDoses()) != 1 || mine.Msg.GetDoses()[0].GetMedicationId() != med.GetId() {
		t.Fatalf("ana's doses %v, want hers untouched", mine.Msg.GetDoses())
	}
}

func sitesOf(t *testing.T, e env, tk string) *apiv1.GetSitesResponse {
	t.Helper()
	res, err := e.client.GetSites(context.Background(), as(tk, &apiv1.GetSitesRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	return res.Msg
}

func TestNextSite(t *testing.T) {
	e := newEnv(t)
	_, tk := e.signIn(t, "pat", "member")
	ctx := context.Background()
	s := sitesOf(t, e, tk)
	if s.GetNext() != apiv1.Site_SITE_ABDOMEN_UPPER_LEFT || len(s.GetSites()) != 8 {
		t.Fatalf("sites %v, want eight and the first next", s)
	}
	for i, st := range s.GetSites() {
		if st.GetSite() != apiv1.Site(i+1) || !st.GetEnabled() || st.GetLastUsed() != nil || st.GetTimesUsed() != 0 {
			t.Fatalf("site %d: %v, want enabled and never used, in order", i, st)
		}
	}
	med := addMed(t, e, tk, catalogMed("tirzepatide-injection", "Mounjaro"))
	base := time.Now().Add(-30 * 24 * time.Hour).Truncate(time.Second)
	logDose(t, e, tk, doseAt(med.GetId(), base, 2500, apiv1.Site_SITE_ABDOMEN_UPPER_LEFT))
	if got := sitesOf(t, e, tk).GetNext(); got != apiv1.Site_SITE_ABDOMEN_UPPER_RIGHT {
		t.Fatalf("next %v, want the first never used", got)
	}
	// Every site used once, upper right last: the oldest is upper left.
	for i := apiv1.Site_SITE_ABDOMEN_LOWER_LEFT; i <= apiv1.Site_SITE_ARM_RIGHT_BACK; i++ {
		logDose(t, e, tk, doseAt(med.GetId(), base.Add(time.Duration(i)*time.Hour), 2500, i))
	}
	logDose(t, e, tk, doseAt(med.GetId(), base.Add(24*time.Hour), 2500, apiv1.Site_SITE_ABDOMEN_UPPER_RIGHT))
	s = sitesOf(t, e, tk)
	if s.GetNext() != apiv1.Site_SITE_ABDOMEN_UPPER_LEFT {
		t.Fatalf("next %v, want the oldest", s.GetNext())
	}
	if first := s.GetSites()[0]; first.GetTimesUsed() != 1 || !first.GetLastUsed().AsTime().Equal(base) {
		t.Fatalf("upper left %v, want used once at %v", first, base)
	}
	// Another medication's injection counts: the skin is shared.
	other := addMed(t, e, tk, customMed("Other", apiv1.Route_ROUTE_INJECTION, "mg"))
	logDose(t, e, tk, doseAt(other.GetId(), base.Add(48*time.Hour), 100, apiv1.Site_SITE_ABDOMEN_UPPER_LEFT))
	if got := sitesOf(t, e, tk).GetNext(); got != apiv1.Site_SITE_ABDOMEN_LOWER_LEFT {
		t.Fatalf("next %v, want lower left once upper left was used by another medication", got)
	}
	// A disabled site is never suggested.
	on := []apiv1.Site{apiv1.Site_SITE_THIGH_LEFT, apiv1.Site_SITE_THIGH_RIGHT}
	if _, err := e.client.PutSiteSettings(ctx, as(tk, &apiv1.PutSiteSettingsRequest{Enabled: on})); err != nil {
		t.Fatal(err)
	}
	s = sitesOf(t, e, tk)
	if s.GetNext() != apiv1.Site_SITE_THIGH_LEFT {
		t.Fatalf("next %v, want the oldest enabled", s.GetNext())
	}
	for _, st := range s.GetSites() {
		if st.GetEnabled() != slices.Contains(on, st.GetSite()) {
			t.Fatalf("site %v enabled %v, want only the thighs", st.GetSite(), st.GetEnabled())
		}
	}
	_, err := e.client.PutSiteSettings(ctx, as(tk, &apiv1.PutSiteSettingsRequest{}))
	wantCode(t, "no site enabled", err, connect.CodeInvalidArgument)
	_, err = e.client.PutSiteSettings(ctx, as(tk, &apiv1.PutSiteSettingsRequest{Enabled: []apiv1.Site{0}}))
	wantCode(t, "the unspecified site", err, connect.CodeInvalidArgument)
	if got := sitesOf(t, e, tk).GetNext(); got != apiv1.Site_SITE_THIGH_LEFT {
		t.Fatalf("next %v after refused settings, want them unchanged", got)
	}
}

func TestListDosesPaging(t *testing.T) {
	e := newEnv(t)
	_, tk := e.signIn(t, "pat", "member")
	ctx := context.Background()
	med := addMed(t, e, tk, customMed("Daily", apiv1.Route_ROUTE_ORAL, "mg"))
	base := time.Now().Add(-300 * time.Hour).Truncate(time.Second)
	for i := range 205 {
		// Pairs share a time, so the page token must break ties.
		logDose(t, e, tk, doseAt(med.GetId(), base.Add(time.Duration(i/2)*time.Hour), int64(i+1), 0))
	}
	seen := map[string]bool{}
	var pages []int
	var prev time.Time
	token := ""
	for {
		res, err := e.client.ListDoses(ctx, as(tk, &apiv1.ListDosesRequest{PageSize: 200, PageToken: token}))
		if err != nil {
			t.Fatal(err)
		}
		pages = append(pages, len(res.Msg.GetDoses()))
		for _, d := range res.Msg.GetDoses() {
			if seen[d.GetId()] {
				t.Fatalf("dose %s on two pages", d.GetId())
			}
			seen[d.GetId()] = true
			if at := d.GetTakenAt().AsTime(); !prev.IsZero() && at.After(prev) {
				t.Fatalf("dose at %v after one at %v: want newest first", at, prev)
			}
			prev = d.GetTakenAt().AsTime()
		}
		token = res.Msg.GetNextPageToken()
		if token == "" {
			break
		}
	}
	if !slices.Equal(pages, []int{200, 5}) || len(seen) != 205 {
		t.Fatalf("pages %v, %d doses; want 200 and 5", pages, len(seen))
	}
	ranged, err := e.client.ListDoses(ctx, as(tk, &apiv1.ListDosesRequest{From: timestamppb.New(base),
		To: timestamppb.New(base.Add(2 * time.Hour))}))
	if err != nil || len(ranged.Msg.GetDoses()) != 4 {
		t.Fatalf("doses in two hours %v, %v; want four", ranged, err)
	}
	_, err = e.client.ListDoses(ctx, as(tk, &apiv1.ListDosesRequest{PageToken: "not a token"}))
	wantCode(t, "a page token glpbuddy did not write", err, connect.CodeInvalidArgument)
}

func TestTimelineMergesNewestFirst(t *testing.T) {
	e := newEnv(t)
	_, tk := e.signIn(t, "pat", "member")
	ctx := context.Background()
	shot := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	pill := addMed(t, e, tk, catalogMed("semaglutide-oral", ""))
	base := time.Now().Add(-10 * time.Hour).Truncate(time.Second)
	var want []string
	for i := range 6 {
		med, site := shot.GetId(), apiv1.Site_SITE_THIGH_LEFT
		if i%2 == 1 {
			med, site = pill.GetId(), 0
		}
		want = append(want, logDose(t, e, tk, doseAt(med, base.Add(time.Duration(i)*time.Hour), 1000, site)).GetId())
	}
	slices.Reverse(want)
	var got []string
	token := ""
	for {
		res, err := e.client.GetTimeline(ctx, as(tk, &apiv1.GetTimelineRequest{PageSize: 4, PageToken: token,
			Types: []apiv1.EntryType{apiv1.EntryType_ENTRY_TYPE_DOSE}}))
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range res.Msg.GetEntries() {
			got = append(got, entry.GetDose().GetId())
		}
		if token = res.Msg.GetNextPageToken(); token == "" {
			break
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("timeline %v, want %v", got, want)
	}
	ranged, err := e.client.GetTimeline(ctx, as(tk, &apiv1.GetTimelineRequest{From: timestamppb.New(base.Add(4 * time.Hour))}))
	if err != nil || len(ranged.Msg.GetEntries()) != 2 {
		t.Fatalf("timeline from the fifth dose %v, %v; want two", ranged, err)
	}
	_, err = e.client.GetTimeline(ctx, as(tk, &apiv1.GetTimelineRequest{Types: []apiv1.EntryType{0}}))
	wantCode(t, "the unspecified type", err, connect.CodeInvalidArgument)
}

func TestHome(t *testing.T) {
	e := newEnv(t)
	_, tk := e.signIn(t, "pat", "member")
	ctx := context.Background()
	home := func() *apiv1.GetHomeResponse {
		t.Helper()
		res, err := e.client.GetHome(ctx, as(tk, &apiv1.GetHomeRequest{}))
		if err != nil {
			t.Fatal(err)
		}
		return res.Msg
	}
	if h := home(); h.GetHasMedication() || h.GetSuggestedSite() != 0 || len(h.GetLatest()) != 0 {
		t.Fatalf("home %v, want nothing yet", h)
	}
	pill := addMed(t, e, tk, catalogMed("semaglutide-oral", "Rybelsus"))
	if h := home(); !h.GetHasMedication() || h.GetSuggestedSite() != 0 {
		t.Fatalf("home %v, want a medication and no site for pills only", h)
	}
	shot := addMed(t, e, tk, catalogMed("semaglutide-injection", "Ozempic"))
	base := time.Now().Add(-10 * time.Hour).Truncate(time.Second)
	used := logDose(t, e, tk, doseAt(shot.GetId(), base, 250, apiv1.Site_SITE_ABDOMEN_UPPER_LEFT))
	var ids []string
	for i := 1; i <= 5; i++ {
		ids = append(ids, logDose(t, e, tk, doseAt(pill.GetId(), base.Add(time.Duration(i)*time.Hour), 3000, 0)).GetId())
	}
	slices.Reverse(ids)
	h := home()
	if h.GetSuggestedSite() != apiv1.Site_SITE_ABDOMEN_UPPER_RIGHT || h.GetSuggestedLastUsed() != nil {
		t.Fatalf("home %v, want upper right, never used", h)
	}
	var latest []string
	for _, entry := range h.GetLatest() {
		latest = append(latest, entry.GetDose().GetId())
	}
	if !slices.Equal(latest, ids) || slices.Contains(latest, used.GetId()) {
		t.Fatalf("latest %v, want the five newest %v", latest, ids)
	}
	if _, err := e.client.ArchiveMedication(ctx, as(tk, &apiv1.ArchiveMedicationRequest{Id: shot.GetId()})); err != nil {
		t.Fatal(err)
	}
	if _, err := e.client.ArchiveMedication(ctx, as(tk, &apiv1.ArchiveMedicationRequest{Id: pill.GetId()})); err != nil {
		t.Fatal(err)
	}
	if h := home(); h.GetHasMedication() || h.GetSuggestedSite() != 0 || len(h.GetLatest()) != 5 {
		t.Fatalf("home %v, want no active medication and the history kept", h)
	}
}

func TestDoseCannotReferenceAnotherPersonsMedication(t *testing.T) {
	e := newEnv(t)
	_, ana := e.signIn(t, "ana", "member")
	benID, _ := e.signIn(t, "ben", "member")
	med := addMed(t, e, ana, catalogMed("semaglutide-injection", "Ozempic"))
	_, err := e.db.Writer().Exec(`INSERT INTO doses (id, user_id, medication_id, taken_at, amount_minor, created_at,
		updated_at) VALUES ('d-foreign', ?, ?, 1, 250, 1, 1)`, benID, med.GetId())
	if err == nil {
		t.Fatal("a dose of ben's pointing at ana's medication was stored")
	}
}
