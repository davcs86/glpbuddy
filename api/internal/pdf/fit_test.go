package pdf

import (
	"strings"
	"testing"

	"github.com/davcs86/glpbuddy/api/internal/pdf/fonts"
	"github.com/davcs86/glpbuddy/api/internal/pdf/pdftest"
)

var wide = []string{strings.Repeat("Щ", 60), strings.Repeat("Ǆ", 60), strings.Repeat("—", 60), strings.Repeat("W", 60),
	"Semaglutide → compounded weekly, from the pharmacy on the corner"}

func TestShortenEndsWithTheEllipsisAndFits(t *testing.T) {
	if !fonts.Covers('…') {
		t.Fatal("the fonts cannot print the ellipsis")
	}
	d := New(made, "t", footer)
	const width = 40.0
	for _, s := range wide {
		got := d.Shorten(s, width)
		kept, ok := strings.CutSuffix(got, ellipsis)
		if !ok || !strings.HasPrefix(s, kept) || d.Width(got) > width {
			t.Errorf("Shorten(%q) = %q (%.2f mm), want a start of it, then the ellipsis, within %.0f mm", s, got, d.Width(got), width)
		}
		// The longest start that fits: one more character does not.
		next := []rune(s)[len([]rune(kept))]
		if next != ' ' && d.Width(kept+string(next)+ellipsis) <= width {
			t.Errorf("Shorten(%q) = %q stops short", s, got)
		}
	}
	if got := d.Shorten("Ozempic", width); got != "Ozempic" {
		t.Errorf("Shorten(Ozempic) = %q, want it whole", got)
	}
}

func TestShortenedTextTakesOneLine(t *testing.T) {
	d := New(made, "t", footer)
	d.Header(d.ShortenTitle(wide[1]), "Recap")
	rest := ": first dose 30 Sep 2026 · 1095 doses · now 999999.999 units"
	for _, s := range wide {
		d.Paragraph(d.Shorten(s, d.LineWidth()-d.Width(rest)) + rest)
	}
	pages := pdftest.PageTexts(t, bytesOf(t, d))
	// The title, "Recap", and one run per paragraph (the one with an arrow, two runs), then the footer.
	if len(pages) != 1 || len(pages[0]) != 2+len(wide)+1+1 {
		t.Fatalf("texts %q, want each on one line", pages)
	}
}
