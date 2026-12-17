package pdftest_test

import (
	"slices"
	"testing"
	"time"

	"github.com/davcs86/glpbuddy/api/internal/pdf"
	"github.com/davcs86/glpbuddy/api/internal/pdf/pdftest"
)

// TestPageTextsReadsBackWhatPdfDrew proves the oracle: escaped bytes and a UTF-16 byte equal to "(" (Ш is 0x04 0x28)
// come back exactly.
func TestPageTextsReadsBackWhatPdfDrew(t *testing.T) {
	texts := []string{`a (b) c\d`, "Ш(Ш)\\Ш", `\(`, "Ψ Ш ((", "))"}
	d := pdf.New(time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC), "t", "f")
	for _, s := range texts {
		d.Paragraph(s)
	}
	b, err := d.Bytes(1 << 20)
	if err != nil {
		t.Fatal(err)
	}
	pages := pdftest.PageTexts(t, b)
	want := append(slices.Clone(texts), "f · Page 1 of 1")
	if len(pages) != 1 || !slices.Equal(pages[0], want) {
		t.Fatalf("texts %q, want %q", pages, want)
	}
}

func TestArrowsCountsOnlyArrows(t *testing.T) {
	d := pdf.New(time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC), "t", "f")
	d.Table([]pdf.Col{{Title: "Date", Width: 40}}, [][]string{{"3 Sep 2026"}})
	d.Paragraph("a → b")
	d.Paragraph("c → d → e")
	b, err := d.Bytes(1 << 20)
	if err != nil {
		t.Fatal(err)
	}
	if got := pdftest.Arrows(t, b); !slices.Equal(got, []int{3}) {
		t.Fatalf("arrows %v, want [3]: the table's rule is not one", got)
	}
}
