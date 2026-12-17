package pdf

import (
	"bytes"
	"slices"
	"testing"

	"github.com/davcs86/glpbuddy/api/internal/pdf/pdftest"
)

func sampleChart() Chart {
	return Chart{
		Title: "Weight", YLabel: "kg", XMin: 0, XMax: 10, YMin: 70, YMax: 90,
		XTicks: []Tick{{0, "1 Sep"}, {5, "6 Sep"}, {10, "11 Sep"}},
		YTicks: []Tick{{70, "70"}, {80, "80"}, {90, "90"}},
		Series: []Series{
			{Label: "Weight", Slot: 0, Points: []Point{{0, 80}, {5, 78}, {10, 76}}},
			{Label: "Weight", Slot: 0, Points: []Point{{2, 79}}},
			{Label: "Trend", Slot: -1, Dashed: true, Points: []Point{{0, 80}, {10, 77}}},
		},
		Marks: []Mark{{X: 3, Label: "Dose 0.5 mg"}, {X: 7}},
	}
}

func count(ss []string, s string) int {
	n := 0
	for _, x := range ss {
		if x == s {
			n++
		}
	}
	return n
}

func TestChartLabels(t *testing.T) {
	d := New(made, "t", footer)
	d.Chart(sampleChart())
	pages := pdftest.PageTexts(t, bytesOf(t, d))
	if len(pages) != 1 {
		t.Fatalf("pages = %d", len(pages))
	}
	for _, s := range []string{"Weight", "kg", "1 Sep", "6 Sep", "11 Sep", "70", "80", "90", "Trend", "Dose 0.5 mg"} {
		if count(pages[0], s) == 0 {
			t.Errorf("chart text lacks %q in %q", s, pages[0])
		}
	}
	// "Weight" is the title and one legend entry; the two series sharing it add no second entry.
	if n := count(pages[0], "Weight"); n != 2 {
		t.Errorf("Weight drawn %d times, want 2 (title and one legend entry)", n)
	}
	if n := count(pages[0], "Trend"); n != 1 {
		t.Errorf("Trend drawn %d times, want 1", n)
	}
}

func TestChartClipsToItsRange(t *testing.T) {
	base := Chart{Title: "c", XMin: 0, XMax: 10, YMin: 0, YMax: 10,
		Series: []Series{{Label: "s", Points: nil}}}
	out := base
	out.Series = []Series{{Label: "s", Points: []Point{{-5, 5}, {5, 99}, {50, 5}}}}
	a, b := New(made, "t", footer), New(made, "t", footer)
	a.Chart(base)
	b.Chart(out)
	if !bytes.Equal(bytesOf(t, a), bytesOf(t, b)) {
		t.Error("points wholly outside the range drew something")
	}
	// A segment leaving the range is cut at its edge and the document is still made.
	c := New(made, "t", footer)
	cross := base
	cross.Series = []Series{{Label: "s", Points: []Point{{5, 5}, {50, 5}}}}
	c.Chart(cross)
	if got := pdftest.PageTexts(t, bytesOf(t, c)); !slices.Contains(got[0], "s") {
		t.Errorf("texts = %q", got)
	}
}

func TestChartRejectsASeriesSlotItHasNoColourFor(t *testing.T) {
	d := New(made, "t", footer)
	c := sampleChart()
	c.Series[0].Slot = 8
	d.Chart(c)
	if _, err := d.Bytes(1 << 20); err == nil {
		t.Fatal("slot 8 was accepted")
	}
}
