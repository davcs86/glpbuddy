// Package pdf draws the clinician PDF; it is the only package that imports fpdf.
package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"codeberg.org/go-pdf/fpdf"

	"github.com/davcs86/glpbuddy/api/internal/pdf/fonts"
)

// ErrTooLarge: the document is larger than the cap given to Bytes.
var ErrTooLarge = errors.New("pdf: document too large")

// A4 portrait in millimetres, with everything inside the top usableHeightMM so a page prints on US Letter.
const (
	pageWidthMM     = 210
	pageHeightMM    = 297
	usableHeightMM  = 279.4
	marginMM        = 12
	contentWidthMM  = pageWidthMM - 2*marginMM
	sizeHeader      = 16
	sizeHeading     = 12
	sizeBody        = 9
	sizeSmall       = 7
	producer        = "glpbuddy"
	family          = "NotoSans"
	mmPerPt         = 25.4 / 72
	lineFactor      = 1.4
	padFactor       = 0.25
	footerBaseMM    = usableHeightMM - marginMM
	contentBottomMM = footerBaseMM - 2*lineFactor*sizeSmall*mmPerPt
	// nbAlias is a private-use pair fonts.Encode never lets through, so no text of a person matches it.
	nbAlias = "\uf8ff\uf8ff"
	// The fonts have no "→": it is stroked in the space of an en dash, at mid x-height (Noto Sans: 0.536 em).
	arrow      = "→"
	enDash     = "–"
	ellipsis   = "…"
	arrowRise  = 0.268
	arrowHead  = 0.16
	arrowHalf  = 0.12
	arrowWidth = 0.06
	// fitSlackMM keeps a fitted line clear of SplitText's rounding.
	fitSlackMM = 0.05
)

// Doc is one PDF; a call after a failure does nothing and Bytes returns the failure.
type Doc struct {
	f     *fpdf.Fpdf
	err   error
	y     float64
	atTop bool
}

// Col is one table column; columns wider than the page together are scaled to fit.
type Col struct {
	Title string
	Width float64
}

// New starts a document made at the given instant; title is its metadata and each page's footer is footer followed by
// " · Page {n} of {N}".
func New(made time.Time, title, footer string) *Doc {
	d := &Doc{}
	if d.err = fonts.Load(); d.err != nil {
		return d
	}
	f := fpdf.NewCustom(&fpdf.InitType{
		OrientationStr: "P",
		UnitStr:        "mm",
		Size:           fpdf.SizeType{Wd: pageWidthMM, Ht: pageHeightMM},
	})
	d.f = f
	f.SetCompression(false)
	f.SetCatalogSort(true)
	f.SetCreationDate(made.UTC())
	f.SetModificationDate(made.UTC())
	f.SetProducer(producer, false)
	f.SetTitle(d.enc(title), true)
	f.SetMargins(marginMM, marginMM, marginMM)
	f.SetAutoPageBreak(false, 0)
	f.SetCellMargin(0)
	f.AliasNbPages(nbAlias)
	f.AddUTF8FontFromBytes(family, "", fonts.Regular())
	f.AddUTF8FontFromBytes(family, "B", fonts.Bold())
	left := d.enc(footer + " · Page ")
	f.SetFooterFunc(func() {
		f.SetFont(family, "", sizeSmall)
		f.Text(marginMM, footerBaseMM, left+strconv.Itoa(f.PageNo())+" of "+nbAlias)
	})
	d.newPage()
	return d
}

func (d *Doc) ok() bool { return d.err == nil && !d.f.Err() }

// enc is the text as the fonts print it.
func (d *Doc) enc(s string) string {
	out, _ := fonts.Encode(s)
	return out
}

func (d *Doc) newPage() {
	d.f.AddPage()
	d.y = marginMM
	d.atTop = true
}

func mm(size float64) float64 { return size * mmPerPt }

// setFont skips an unchanged font: fpdf writes a font operator on every call.
func (d *Doc) setFont(style string, size float64) {
	if pt, _ := d.f.GetFontSize(); strings.EqualFold(d.f.GetFontFamily(), family) && d.f.GetFontStyle() == style && pt == size {
		return
	}
	d.f.SetFont(family, style, size)
}

type cell struct {
	x, w  float64
	text  string
	style string
}

// row draws cells side by side, wrapped; a row that does not fit starts a new page, where repeat draws the header, and
// one taller than a page splits from a page top.
func (d *Doc) row(cells []cell, size float64, repeat func()) {
	lh := mm(size) * lineFactor
	pad := mm(size) * padFactor
	lines := make([][][]string, len(cells))
	n := 1
	for i, c := range cells {
		d.setFont(c.style, size)
		lines[i] = d.wrap(c.text, c.w-2*pad)
		n = max(n, len(lines[i]))
	}
	fresh := d.atTop
	for start := 0; start < n; {
		fit := int((contentBottomMM - d.y - 2*pad) / lh)
		if n-start > fit && !fresh {
			d.newPage()
			if repeat != nil {
				repeat()
			}
			fresh = true
			continue
		}
		k := min(n-start, max(fit, 1))
		for i, c := range cells {
			d.setFont(c.style, size)
			for j := start; j < start+k && j < len(lines[i]); j++ {
				d.text(c.x+pad, d.y+pad+float64(j-start)*lh+mm(size), lines[i][j], size)
			}
		}
		d.y += float64(k)*lh + 2*pad
		d.atTop, fresh = false, false
		start += k
	}
}

// wrap splits text into lines no wider than w in the current font, each line its runs of text between arrows; an
// arrow measures as an en dash.
func (d *Doc) wrap(text string, w float64) [][]string {
	var b strings.Builder
	var isArrow []bool
	for i, part := range strings.Split(text, arrow) {
		if i > 0 {
			b.WriteString(enDash)
			isArrow = append(isArrow, true)
		}
		e := d.enc(part)
		b.WriteString(e)
		isArrow = append(isArrow, make([]bool, utf8.RuneCountInString(e))...)
	}
	all := []rune(b.String())
	var out [][]string
	at := 0
	for k, l := range d.f.SplitText(b.String(), w) {
		// SplitText drops the one space it breaks at.
		if k > 0 && at < len(all) && unicode.IsSpace(all[at]) {
			at++
		}
		line := []rune(l)
		runs, from := []string{}, 0
		for m := range line {
			if at+m < len(isArrow) && isArrow[at+m] {
				runs, from = append(runs, string(line[from:m])), m+1
			}
		}
		out = append(out, append(runs, string(line[from:])))
		at += len(line)
	}
	return out
}

// text draws a line's runs from x on the baseline y, with an arrow between each two.
func (d *Doc) text(x, y float64, runs []string, size float64) {
	if len(runs) == 1 {
		d.f.Text(x, y, runs[0])
		return
	}
	dash := d.f.GetStringWidth(enDash)
	for i, r := range runs {
		if i > 0 {
			d.arrow(x, y, dash, size)
			x += dash
		}
		if t := strings.TrimSpace(r); t != "" {
			lead := r[:len(r)-len(strings.TrimLeftFunc(r, unicode.IsSpace))]
			d.f.Text(x+d.f.GetStringWidth(lead), y, t)
		}
		x += d.f.GetStringWidth(r)
	}
}

// arrow strokes a rightward arrow w wide from x, in the text colour, as one shaft-then-head path.
func (d *Doc) arrow(x, y, w, size float64) {
	em := mm(size)
	r, g, b := d.f.GetDrawColor()
	lw := d.f.GetLineWidth()
	d.f.SetDrawColor(d.f.GetTextColor())
	d.f.SetLineWidth(em * arrowWidth)
	y -= em * arrowRise
	tip := x + w*0.9
	d.f.MoveTo(x+w*0.1, y)
	d.f.LineTo(tip, y)
	d.f.MoveTo(tip-em*arrowHead, y-em*arrowHalf)
	d.f.LineTo(tip, y)
	d.f.LineTo(tip-em*arrowHead, y+em*arrowHalf)
	d.f.DrawPath("D")
	d.f.SetDrawColor(r, g, b)
	d.f.SetLineWidth(lw)
}

// measure is how wide text draws in the current font, as wrap measures it.
func (d *Doc) measure(text string) float64 {
	parts := strings.Split(text, arrow)
	for i, p := range parts {
		parts[i] = d.enc(p)
	}
	return d.f.GetStringWidth(strings.Join(parts, enDash))
}

// shorten is text, or its longest start then "…", no wider than width in the given font.
func (d *Doc) shorten(text string, width float64, style string, size float64) string {
	if !d.ok() {
		return text
	}
	d.setFont(style, size)
	if d.measure(text) <= width {
		return text
	}
	runes := []rune(text)
	for n := len(runes) - 1; n > 0; n-- {
		if s := strings.TrimRightFunc(string(runes[:n]), unicode.IsSpace) + ellipsis; d.measure(s) <= width {
			return s
		}
	}
	return ellipsis
}

// Width is how wide text draws in a Paragraph, in millimetres.
func (d *Doc) Width(text string) float64 {
	if !d.ok() {
		return 0
	}
	d.setFont("", sizeBody)
	return d.measure(text)
}

// LineWidth is the widest text a Paragraph draws on one line.
func (d *Doc) LineWidth() float64 { return contentWidthMM - 2*mm(sizeBody)*padFactor - fitSlackMM }

// Shorten is text, or its longest start then "…", no wider than width in a Paragraph.
func (d *Doc) Shorten(text string, width float64) string { return d.shorten(text, width, "", sizeBody) }

// ShortenTitle is text, or its longest start then "…", that takes one line as the Header's first line.
func (d *Doc) ShortenTitle(text string) string {
	return d.shorten(text, contentWidthMM-2*mm(sizeHeader)*padFactor-fitSlackMM, "B", sizeHeader)
}

// ensure starts a new page unless h millimetres fit below the current position.
func (d *Doc) ensure(h float64) {
	if d.y+h > contentBottomMM && !d.atTop {
		d.newPage()
	}
}

func rowHeight(size float64) float64 { return mm(size) * (lineFactor + 2*padFactor) }

// Header writes the first line bold and larger, the others at body size.
func (d *Doc) Header(lines ...string) {
	if !d.ok() {
		return
	}
	for i, l := range lines {
		if i == 0 {
			d.row([]cell{{x: marginMM, w: contentWidthMM, text: l, style: "B"}}, sizeHeader, nil)
			continue
		}
		d.row([]cell{{x: marginMM, w: contentWidthMM, text: l}}, sizeBody, nil)
	}
}

// Heading writes a bold section title, kept with at least one line of what follows.
func (d *Doc) Heading(text string) {
	if !d.ok() {
		return
	}
	if !d.atTop {
		d.y += mm(sizeBody) * lineFactor
	}
	d.ensure(rowHeight(sizeHeading) + rowHeight(sizeBody))
	d.row([]cell{{x: marginMM, w: contentWidthMM, text: text, style: "B"}}, sizeHeading, nil)
}

// Paragraph writes wrapped text.
func (d *Doc) Paragraph(text string) {
	if !d.ok() {
		return
	}
	d.row([]cell{{x: marginMM, w: contentWidthMM, text: text}}, sizeBody, nil)
}

// Table writes a bold header row, repeated on each new page, then the rows with their cells wrapped.
func (d *Doc) Table(cols []Col, rows [][]string) {
	if !d.ok() || len(cols) == 0 {
		return
	}
	total := 0.0
	for _, c := range cols {
		total += c.Width
	}
	scale := min(1, contentWidthMM/total)
	header := make([]cell, len(cols))
	x := float64(marginMM)
	for i, c := range cols {
		header[i] = cell{x: x, w: c.Width * scale, text: c.Title, style: "B"}
		x += header[i].w
	}
	drawHeader := func() {
		d.row(header, sizeBody, nil)
		d.f.SetDrawColor(0, 0, 0)
		d.f.SetLineWidth(0.2)
		d.f.Line(marginMM, d.y, x, d.y)
	}
	d.ensure(2 * rowHeight(sizeBody))
	drawHeader()
	for _, r := range rows {
		cells := make([]cell, len(cols))
		for i := range cols {
			cells[i] = header[i]
			cells[i].style, cells[i].text = "", ""
			if i < len(r) {
				cells[i].text = r[i]
			}
		}
		d.row(cells, sizeBody, drawHeader)
	}
}

// Bytes renders the document; ErrTooLarge when it exceeds max bytes, or the first failure of any call.
func (d *Doc) Bytes(max int) ([]byte, error) {
	if d.err != nil {
		return nil, d.err
	}
	var b bytes.Buffer
	if err := d.f.Output(&b); err != nil {
		return nil, fmt.Errorf("pdf: render: %w", err)
	}
	if b.Len() > max {
		return nil, ErrTooLarge
	}
	return b.Bytes(), nil
}
