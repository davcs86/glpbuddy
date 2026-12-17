package pdf

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/davcs86/glpbuddy/api/internal/pdf/fonts"
	"github.com/davcs86/glpbuddy/api/internal/pdf/pdftest"
)

func TestArrowIsDrawnBetweenTextRuns(t *testing.T) {
	if fonts.Covers('→') || !fonts.Covers('–') {
		t.Fatal("the fonts print an arrow, or not an en dash: this drawing is no longer needed or no longer measured")
	}
	d := New(made, "t", footer)
	d.Paragraph("0.25 mg → 0.5 mg → 1 mg")
	b := bytesOf(t, d)
	pages := pdftest.PageTexts(t, b)
	want := []string{"0.25 mg", "0.5 mg", "1 mg", footer + " · Page 1 of 1"}
	if len(pages) != 1 || !slices.Equal(pages[0], want) {
		t.Fatalf("texts = %q, want %q", pages, want)
	}
	if got := pdftest.Arrows(t, b); !slices.Equal(got, []int{2}) {
		t.Fatalf("arrows = %v, want [2]", got)
	}
}

func TestTextWithoutAnArrowIsDrawnAsBefore(t *testing.T) {
	d := New(made, "t", footer)
	d.Paragraph("  0.25 mg – 0.5 mg  ")
	b := bytesOf(t, d)
	if got := pdftest.PageTexts(t, b)[0][0]; got != "  0.25 mg – 0.5 mg  " {
		t.Fatalf("text = %q, want it whole", got)
	}
	if got := pdftest.Arrows(t, b); !slices.Equal(got, []int{0}) {
		t.Fatalf("arrows = %v, want none", got)
	}
}

func TestArrowsWrapInsideTheMargins(t *testing.T) {
	amounts := make([]string, 40)
	for i := range amounts {
		amounts[i] = strconv.Itoa(i) + ".25 mg"
	}
	d := New(made, "t", footer)
	d.Paragraph("Steps: " + strings.Join(amounts, " → ") + " – end")
	b := bytesOf(t, d)
	pages := pdftest.PageTexts(t, b)
	texts := pages[0][:len(pages[0])-1]
	if want := "Steps: " + strings.Join(amounts, " ") + " – end"; len(pages) != 1 || strings.Join(texts, " ") != want {
		t.Fatalf("texts = %q, want the runs of %q", pages, want)
	}
	if got := pdftest.Arrows(t, b); !slices.Equal(got, []int{len(amounts) - 1}) {
		t.Fatalf("arrows = %v, want [%d]", got, len(amounts)-1)
	}
	// Every run and arrow lies within the margins, and the paragraph took more than one line.
	left, right := marginMM*72/25.4, (pageWidthMM-marginMM)*72/25.4
	ys := map[string]bool{}
	for _, m := range regexp.MustCompile(`([-\d.]+) ([-\d.]+) (Td|m|l)\b`).FindAllSubmatch(b, -1) {
		x, _ := strconv.ParseFloat(string(m[1]), 64)
		if x < left-0.01 || x > right+0.01 {
			t.Fatalf("%s lies outside the margins [%.2f, %.2f]", m[0], left, right)
		}
		if string(m[3]) == "Td" {
			ys[string(m[2])] = true
		}
	}
	if len(ys) < 3 {
		t.Fatalf("%d text lines, want the paragraph wrapped", len(ys)-1)
	}
	// Each run ends inside the right margin too.
	d.setFont("", sizeBody)
	xs := regexp.MustCompile(`BT ([-\d.]+) [-\d.]+ Td`).FindAllSubmatch(b, -1)
	for i, text := range texts {
		x, _ := strconv.ParseFloat(string(xs[i][1]), 64)
		if end := x + d.f.GetStringWidth(text)*72/25.4; end > right+0.01 {
			t.Fatalf("run %q ends at %.2f, past %.2f", text, end, right)
		}
	}
}
