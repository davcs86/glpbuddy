// Package pdf draws the clinician PDF; it is the only package that imports fpdf.
package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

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
	lines := make([][]string, len(cells))
	n := 1
	for i, c := range cells {
		d.setFont(c.style, size)
		lines[i] = d.f.SplitText(d.enc(c.text), c.w-2*pad)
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
				d.f.Text(c.x+pad, d.y+pad+float64(j-start)*lh+mm(size), lines[i][j])
			}
		}
		d.y += float64(k)*lh + 2*pad
		d.atTop, fresh = false, false
		start += k
	}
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
