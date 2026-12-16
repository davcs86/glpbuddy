package service

import (
	"context"
	"database/sql"
	"errors"
	"slices"

	"connectrpc.com/connect"
	"github.com/davcs86/homelab-tenant-kit/go/rpc"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/davcs86/glpbuddy/api/internal/catalog"
	"github.com/davcs86/glpbuddy/api/internal/constants"
	"github.com/davcs86/glpbuddy/api/internal/level"
	"github.com/davcs86/glpbuddy/api/internal/store"
	apiv1 "github.com/davcs86/glpbuddy/gen/glpbuddy/v1"
)

var routes = map[apiv1.Route]string{apiv1.Route_ROUTE_INJECTION: "injection", apiv1.Route_ROUTE_ORAL: "oral"}

func invalid(name string) error { return rpc.Refuse(connect.CodeInvalidArgument, name) }

func catalogEntry(id string) (catalog.Entry, bool) {
	i := slices.IndexFunc(catalog.Entries(), func(e catalog.Entry) bool { return e.ID == id })
	if i < 0 {
		return catalog.Entry{}, false
	}
	return catalog.Entries()[i], true
}

// checkBrand accepts empty (the generic name) or one of the entry's brands.
func checkBrand(e catalog.Entry, brand string) error {
	if brand != "" && !slices.Contains(e.Brands, brand) {
		return invalid("unknown_brand")
	}
	return nil
}

// customValues checks a custom medication's hours: both or neither, and a time to peak the catalogue's own solver
// can reach, so one rule judges a custom pair and a catalogue entry (design spec 7.1, 8.1).
func customValues(c *apiv1.CustomMedication) error {
	if (c.HalfLifeHours == nil) != (c.TimeToPeakHours == nil) {
		return invalid("custom_values_both_or_neither")
	}
	if _, ok := level.SolveKa(c.GetHalfLifeHours(), c.GetTimeToPeakHours()); c.HalfLifeHours != nil && !ok {
		return invalid("time_to_peak_too_long")
	}
	return nil
}

func medicationMsg(m store.Medication) *apiv1.Medication {
	msg := &apiv1.Medication{Id: m.ID, CatalogId: m.CatalogID, Brand: m.Brand, Name: m.CustomName,
		Route: reverse(routes, m.Route), Unit: m.Unit, HalfLifeHours: m.HalfLifeHours, TimeToPeakHours: m.TimeToPeakHours,
		StrengthMinor: m.StrengthMinor, ColourSlot: m.ColourSlot, Archived: m.Archived, DoseCount: m.DoseCount}
	if e, ok := catalogEntry(m.CatalogID); ok && m.CatalogID != "" {
		msg.Name = e.GenericName
		if m.Brand != "" {
			msg.Name = m.Brand
		}
	}
	if m.FirstDoseAt != nil {
		msg.FirstDoseAt = instant(*m.FirstDoseAt)
	}
	if m.LastDoseAt != nil {
		msg.LastDoseAt = instant(*m.LastDoseAt)
	}
	return msg
}

func (s *Service) medicationResponse(ctx context.Context, id string) (*apiv1.Medication, error) {
	m, err := store.GetMedication(ctx, s.db, caller(ctx), id)
	if err != nil {
		return nil, s.internal(ctx, "read medication", err)
	}
	return medicationMsg(m), nil
}

func (s *Service) CreateMedication(ctx context.Context, req *connect.Request[apiv1.CreateMedicationRequest]) (*connect.Response[apiv1.CreateMedicationResponse], error) {
	var m store.Medication
	switch src := req.Msg.GetSource().(type) {
	case *apiv1.CreateMedicationRequest_CatalogId:
		e, ok := catalogEntry(src.CatalogId)
		if !ok {
			return nil, invalid("unknown_catalog_entry")
		}
		if err := checkBrand(e, req.Msg.GetBrand()); err != nil {
			return nil, err
		}
		m = store.Medication{CatalogID: e.ID, Brand: req.Msg.GetBrand(), Route: e.Route, Unit: e.Unit,
			StrengthMinor: req.Msg.GetStrengthMinor()}
	case *apiv1.CreateMedicationRequest_Custom:
		c := src.Custom
		if req.Msg.GetBrand() != "" {
			return nil, invalid("brand_on_custom_medication")
		}
		if err := customValues(c); err != nil {
			return nil, err
		}
		m = store.Medication{CustomName: c.GetName(), Route: routes[c.GetRoute()], Unit: c.GetUnit(),
			HalfLifeHours: c.HalfLifeHours, TimeToPeakHours: c.TimeToPeakHours, StrengthMinor: req.Msg.GetStrengthMinor()}
	}
	id, err := store.CreateMedication(ctx, s.db, caller(ctx), m, constants.MaxActiveMedications)
	if errors.Is(err, store.ErrTooManyActive) {
		return nil, rpc.Refuse(connect.CodeFailedPrecondition, "too_many_active_medications")
	}
	if err != nil {
		return nil, s.internal(ctx, "create medication", err)
	}
	msg, err := s.medicationResponse(ctx, id)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&apiv1.CreateMedicationResponse{Medication: msg}), nil
}

func (s *Service) ListMedications(ctx context.Context, req *connect.Request[apiv1.ListMedicationsRequest]) (*connect.Response[apiv1.ListMedicationsResponse], error) {
	meds, err := store.ListMedications(ctx, s.db, caller(ctx), req.Msg.GetIncludeArchived())
	if err != nil {
		return nil, s.internal(ctx, "list medications", err)
	}
	res := &apiv1.ListMedicationsResponse{MaxActive: constants.MaxActiveMedications}
	for _, m := range meds {
		res.Medications = append(res.Medications, medicationMsg(m))
	}
	return connect.NewResponse(res), nil
}

func (s *Service) UpdateMedication(ctx context.Context, req *connect.Request[apiv1.UpdateMedicationRequest]) (*connect.Response[apiv1.UpdateMedicationResponse], error) {
	m, err := store.GetMedication(ctx, s.db, caller(ctx), req.Msg.GetId())
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound()
	}
	if err != nil {
		return nil, s.internal(ctx, "update medication", err)
	}
	if e, ok := catalogEntry(m.CatalogID); ok && m.CatalogID != "" {
		if req.Msg.Custom != nil {
			return nil, invalid("custom_on_catalogue_medication")
		}
		if req.Msg.Brand != nil {
			if err := checkBrand(e, req.Msg.GetBrand()); err != nil {
				return nil, err
			}
			m.Brand = req.Msg.GetBrand()
		}
	} else {
		if req.Msg.Brand != nil {
			return nil, invalid("brand_on_custom_medication")
		}
		if c := req.Msg.Custom; c != nil {
			// A medication's route and unit never change: changing them is archiving one and adding another.
			if routes[c.GetRoute()] != m.Route || c.GetUnit() != m.Unit {
				return nil, invalid("route_or_unit_changed")
			}
			if err := customValues(c); err != nil {
				return nil, err
			}
			m.CustomName, m.HalfLifeHours, m.TimeToPeakHours = c.GetName(), c.HalfLifeHours, c.TimeToPeakHours
		}
	}
	switch err := store.UpdateMedication(ctx, s.db, caller(ctx), m); {
	case errors.Is(err, sql.ErrNoRows):
		return nil, notFound()
	case err != nil:
		return nil, s.internal(ctx, "update medication", err)
	}
	msg, err := s.medicationResponse(ctx, m.ID)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&apiv1.UpdateMedicationResponse{Medication: msg}), nil
}

func (s *Service) ArchiveMedication(ctx context.Context, req *connect.Request[apiv1.ArchiveMedicationRequest]) (*connect.Response[apiv1.ArchiveMedicationResponse], error) {
	switch err := store.ArchiveMedication(ctx, s.db, caller(ctx), req.Msg.GetId(), s.now()); {
	case errors.Is(err, sql.ErrNoRows):
		return nil, notFound()
	case err != nil:
		return nil, s.internal(ctx, "archive medication", err)
	}
	return connect.NewResponse(&apiv1.ArchiveMedicationResponse{}), nil
}

func (s *Service) RestoreMedication(ctx context.Context, req *connect.Request[apiv1.RestoreMedicationRequest]) (*connect.Response[apiv1.RestoreMedicationResponse], error) {
	switch err := store.RestoreMedication(ctx, s.db, caller(ctx), req.Msg.GetId(), constants.MaxActiveMedications); {
	case errors.Is(err, sql.ErrNoRows):
		return nil, notFound()
	case errors.Is(err, store.ErrTooManyActive):
		return nil, rpc.Refuse(connect.CodeFailedPrecondition, "too_many_active_medications")
	case err != nil:
		return nil, s.internal(ctx, "restore medication", err)
	}
	return connect.NewResponse(&apiv1.RestoreMedicationResponse{}), nil
}

func (s *Service) DeleteMedication(ctx context.Context, req *connect.Request[apiv1.DeleteMedicationRequest]) (*connect.Response[apiv1.DeleteMedicationResponse], error) {
	switch err := store.DeleteMedication(ctx, s.db, caller(ctx), req.Msg.GetId()); {
	case errors.Is(err, sql.ErrNoRows):
		return nil, notFound()
	case errors.Is(err, store.ErrHasDoses):
		return nil, rpc.Refuse(connect.CodeFailedPrecondition, "medication_has_doses")
	case err != nil:
		return nil, s.internal(ctx, "delete medication", err)
	}
	return connect.NewResponse(&apiv1.DeleteMedicationResponse{}), nil
}

// instant is a stored unix second on the wire.
func instant(unix int64) *timestamppb.Timestamp { return timestamppb.New(timeUnix(unix)) }
