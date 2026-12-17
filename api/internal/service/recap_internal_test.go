package service

import (
	"testing"
	"time"

	"github.com/davcs86/glpbuddy/api/internal/store"
)

// TestRecapMedicationWithoutDoses: a medication whose doses are gone by the time they are read is left out, never an
// index out of range.
func TestRecapMedicationWithoutDoses(t *testing.T) {
	first := int64(1_788_000_000)
	m := store.Medication{ID: "m", Unit: "mg", FirstDoseAt: &first, LastDoseAt: &first, DoseCount: 1}
	if got := recapMedication(m, nil, time.UTC); got != nil {
		t.Fatalf("recapMedication without doses = %v, want nil", got)
	}
	if got := recapMedication(m, []store.DoseAmount{{TakenAt: first, AmountMinor: 250}}, time.UTC); got.GetCurrentAmountMinor() != 250 {
		t.Fatalf("recapMedication = %v, want its one dose", got)
	}
}
