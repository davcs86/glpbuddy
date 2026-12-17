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

// TestEveryPrintedRuneHasAWidth: what Encode lets through, fpdf measures and wraps alike, never as its 65535 width.
func TestEveryPrintedRuneHasAWidth(t *testing.T) {
	d := New(made, "t", footer)
	for _, style := range []string{"", "B"} {
		d.setFont(style, sizeBody)
		for r := rune(0x20); r <= 0xffff; r++ {
			s := d.enc(string(r))
			if s != string(r) {
				continue
			}
			if lines := d.f.SplitText("a"+s+"b", d.LineWidth()); len(lines) != 1 {
				t.Fatalf("%U in style %q wraps alone: %q", r, style, lines)
			}
		}
	}
}

func TestDecomposedNameTakesOneLine(t *testing.T) {
	d := New(made, "t", footer)
	d.setFont("", sizeBody)
	nfd := "Jose\u0301 Mari\u0301a Nu\u0301n\u0303ez Garci\u0301a"
	if lines := d.wrap(nfd, d.LineWidth()); len(lines) != 1 || lines[0][0] != "José María Núñez García" {
		t.Fatalf("wrap = %q, want one line, composed", lines)
	}
	if got := d.Shorten(nfd, d.LineWidth()); got != nfd {
		t.Fatalf("Shorten = %q, want it whole", got)
	}
}
