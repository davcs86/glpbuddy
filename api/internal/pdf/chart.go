package pdf

import (
	"cmp"
	"errors"
	"math"
	"slices"
)

// Chart is a time chart: its title and Y label, the axes' ranges and tick labels, the series and the marks on the time
// axis. Only what lies inside the ranges is drawn; every series is named in the legend.
type Chart struct {
	Title, YLabel          string
	XMin, XMax, YMin, YMax float64
	XTicks, YTicks         []Tick
	Series                 []Series
	Marks                  []Mark
}

// Tick is a labelled position on an axis.
type Tick struct {
	At    float64
	Label string
}

// Series is one line; Slot is 0 to 7 for a series colour and -1 for the neutral grey. Series sharing a label are one
// legend entry.
type Series struct {
	Label  string
	Slot   int
	Dashed bool
	Points []Point
}

// Point is one chart coordinate.
type Point struct{ X, Y float64 }

// Mark is a short tick on the time axis, with its label when not empty.
type Mark struct {
	X     float64
	Label string
}

type rgb struct{ r, g, b int }

// slotColours are the eight series colours, told apart by hue and lightness; neutral is the colour of slot -1.
var (
	slotColours = [8]rgb{
		{0, 114, 178}, {213, 94, 0}, {0, 128, 96}, {170, 51, 119},
		{200, 130, 0}, {86, 60, 160}, {0, 140, 170}, {110, 110, 40},
	}
	neutral = rgb{100, 100, 100}
	axis    = rgb{0, 0, 0}
)

const (
	plotAspect   = 0.5
	axisMM       = 0.2
	seriesMM     = 0.4
	markerMM     = 1.2
	tickMM       = 1.2
	markTickMM   = 2.5
	swatchMM     = 7.0
	legendGapMM  = 4.0
	labelGapMM   = 1.5
	dashOnMM     = 1.5
	dashOffMM    = 1.0
	baselineRise = 0.35
)

func (c rgb) draw(d *Doc) { d.f.SetDrawColor(c.r, c.g, c.b) }

func colourOf(slot int) (rgb, bool) {
	switch {
	case slot == -1:
		return neutral, true
	case slot >= 0 && slot < len(slotColours):
		return slotColours[slot], true
	}
	return rgb{}, false
}

type legendEntry struct {
	label  string
	colour rgb
	dashed bool
}

// Chart draws c on the current page, kept whole.
func (d *Doc) Chart(c Chart) {
	if !d.ok() {
		return
	}
	if !(c.XMax > c.XMin) || !(c.YMax > c.YMin) || math.IsInf(c.XMax-c.XMin, 0) || math.IsInf(c.YMax-c.YMin, 0) {
		d.err = errors.New("pdf: empty chart range")
		return
	}
	var legend []legendEntry
	seen := map[string]bool{}
	for _, s := range c.Series {
		col, ok := colourOf(s.Slot)
		if !ok {
			d.err = errors.New("pdf: no colour for a series slot")
			return
		}
		if s.Label != "" && !seen[s.Label] {
			seen[s.Label] = true
			legend = append(legend, legendEntry{d.enc(s.Label), col, s.Dashed})
		}
	}

	f := d.f
	d.setFont("", sizeSmall)
	slh := mm(sizeSmall) * lineFactor
	yTicks := make([]string, len(c.YTicks))
	yw := 0.0
	for i, t := range c.YTicks {
		yTicks[i] = d.enc(t.Label)
		yw = max(yw, f.GetStringWidth(yTicks[i]))
	}
	left := marginMM + yw + labelGapMM
	right := float64(marginMM + contentWidthMM)
	plotH := contentWidthMM * plotAspect
	px := func(x float64) float64 { return left + (x-c.XMin)/(c.XMax-c.XMin)*(right-left) }
	marks, markRows := d.placeMarks(c, px, right)
	legendRows := d.placeLegend(legend, right)
	d.ensure(rowHeight(sizeBody) + 1.5*slh + plotH + tickMM + slh*float64(1+markRows+len(legendRows)) + labelGapMM)

	d.row([]cell{{x: marginMM, w: contentWidthMM, text: c.Title, style: "B"}}, sizeBody, nil)
	d.setFont("", sizeSmall)
	f.Text(marginMM, d.y+mm(sizeSmall), d.enc(c.YLabel))
	top := d.y + 1.5*slh
	bottom := top + plotH
	py := func(y float64) float64 { return bottom - (y-c.YMin)/(c.YMax-c.YMin)*plotH }

	axis.draw(d)
	f.SetLineWidth(axisMM)
	f.Line(left, top, left, bottom)
	f.Line(left, bottom, right, bottom)
	for i, t := range c.YTicks {
		if t.At < c.YMin || t.At > c.YMax {
			continue
		}
		y := py(t.At)
		f.Line(left-tickMM, y, left, y)
		f.Text(marginMM+yw-f.GetStringWidth(yTicks[i]), y+mm(sizeSmall)*baselineRise, yTicks[i])
	}
	for _, t := range c.XTicks {
		if t.At < c.XMin || t.At > c.XMax {
			continue
		}
		label := d.enc(t.Label)
		x := px(t.At)
		f.Line(x, bottom, x, bottom+tickMM)
		f.Text(clamp(x-f.GetStringWidth(label)/2, marginMM, right-f.GetStringWidth(label)), bottom+tickMM+mm(sizeSmall), label)
	}
	for _, m := range c.Marks {
		if m.X >= c.XMin && m.X <= c.XMax {
			f.Line(px(m.X), bottom, px(m.X), bottom-markTickMM)
		}
	}
	for _, m := range marks {
		f.Text(m.x, bottom+tickMM+slh*float64(1+m.row)+mm(sizeSmall), m.text)
	}

	f.SetLineWidth(seriesMM)
	for _, s := range c.Series {
		col, _ := colourOf(s.Slot)
		col.draw(d)
		f.SetFillColor(col.r, col.g, col.b)
		if s.Dashed {
			f.SetDashPattern([]float64{dashOnMM, dashOffMM}, 0)
		}
		inside := 0
		for i, p := range s.Points {
			if p.X >= c.XMin && p.X <= c.XMax && p.Y >= c.YMin && p.Y <= c.YMax {
				inside++
			}
			if i == 0 {
				continue
			}
			if a, b, ok := clip(s.Points[i-1], p, c); ok {
				f.Line(px(a.X), py(a.Y), px(b.X), py(b.Y))
			}
		}
		if len(s.Points) == 1 && inside == 1 {
			f.Rect(px(s.Points[0].X)-markerMM/2, py(s.Points[0].Y)-markerMM/2, markerMM, markerMM, "F")
		}
		if s.Dashed {
			f.SetDashPattern([]float64{}, 0)
		}
	}

	y := bottom + tickMM + slh*float64(1+markRows)
	f.SetLineWidth(seriesMM)
	for j, row := range legendRows {
		x := float64(marginMM)
		for _, e := range row {
			e.colour.draw(d)
			if e.dashed {
				f.SetDashPattern([]float64{dashOnMM, dashOffMM}, 0)
			}
			f.Line(x, y+slh*float64(j)+slh/2, x+swatchMM, y+slh*float64(j)+slh/2)
			f.SetDashPattern([]float64{}, 0)
			f.Text(x+swatchMM+labelGapMM, y+slh*float64(j)+mm(sizeSmall), e.label)
			x += swatchMM + labelGapMM + f.GetStringWidth(e.label) + legendGapMM
		}
	}
	d.y = y + slh*float64(len(legendRows)) + labelGapMM
	d.atTop = false
}

func clamp(v, lo, hi float64) float64 { return max(lo, min(v, hi)) }

// clip cuts the segment p-q to the chart's ranges (Liang-Barsky); false when none of it lies inside.
func clip(p, q Point, c Chart) (Point, Point, bool) {
	t0, t1 := 0.0, 1.0
	dx, dy := q.X-p.X, q.Y-p.Y
	for _, e := range [4][2]float64{{-dx, p.X - c.XMin}, {dx, c.XMax - p.X}, {-dy, p.Y - c.YMin}, {dy, c.YMax - p.Y}} {
		num, den := e[1], e[0]
		switch {
		case den == 0:
			if num < 0 {
				return Point{}, Point{}, false
			}
		case den < 0:
			if r := num / den; r > t1 {
				return Point{}, Point{}, false
			} else if r > t0 {
				t0 = r
			}
		default:
			if r := num / den; r < t0 {
				return Point{}, Point{}, false
			} else if r < t1 {
				t1 = r
			}
		}
	}
	return Point{p.X + t0*dx, p.Y + t0*dy}, Point{p.X + t1*dx, p.Y + t1*dy}, true
}

type placedLabel struct {
	text string
	x    float64
	row  int
}

// placeMarks puts each mark's label centred under its tick on the first row where it clears the one before.
func (d *Doc) placeMarks(c Chart, px func(float64) float64, right float64) ([]placedLabel, int) {
	d.setFont("", sizeSmall)
	var out []placedLabel
	var ends []float64
	for _, m := range slices.SortedStableFunc(slices.Values(c.Marks), func(a, b Mark) int { return cmp.Compare(a.X, b.X) }) {
		if m.Label == "" || m.X < c.XMin || m.X > c.XMax {
			continue
		}
		text := d.enc(m.Label)
		w := d.f.GetStringWidth(text)
		x := clamp(px(m.X)-w/2, marginMM, right-w)
		row := slices.IndexFunc(ends, func(end float64) bool { return x >= end+labelGapMM })
		if row < 0 {
			row = len(ends)
			ends = append(ends, 0)
		}
		ends[row] = x + w
		out = append(out, placedLabel{text, x, row})
	}
	return out, len(ends)
}

// placeLegend flows the entries left to right, a new row when the next does not fit.
func (d *Doc) placeLegend(legend []legendEntry, right float64) [][]legendEntry {
	d.setFont("", sizeSmall)
	var rows [][]legendEntry
	x := float64(marginMM)
	for _, e := range legend {
		w := swatchMM + labelGapMM + d.f.GetStringWidth(e.label)
		if len(rows) == 0 || x+w > right {
			rows, x = append(rows, nil), marginMM
		}
		rows[len(rows)-1] = append(rows[len(rows)-1], e)
		x += w + legendGapMM
	}
	return rows
}
