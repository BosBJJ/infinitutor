package figures

// Coordinate planes: grid, axes, and anything plotted on them.

import (
	"fmt"
	"math"
	"strings"
)

// Plane is a coordinate plane. Make one with NewPlane, add lines, curves,
// points and labels, then call SVG. Items are drawn in the order added, so
// add the most important graph last to keep it on top.
type Plane struct {
	xmin, xmax, ymin, ymax float64
	unit                   float64  // pixels per unit
	plot                   []string // drawn inside the plot area (clipped to it)
	top                    []string // drawn over everything (labels, points)
	TickEvery              int      // label every n-th grid line; 0 picks automatically
}

const (
	planeMargin = 22.0  // room around the plot area for tick labels
	planeWidth  = 300.0 // plot area width in pixels before scaling
)

// NewPlane makes a plane showing x from xmin to xmax and y from ymin to ymax,
// with one grid square per unit and the same scale on both axes.
func NewPlane(xmin, xmax, ymin, ymax float64) *Plane {
	return &Plane{xmin: xmin, xmax: xmax, ymin: ymin, ymax: ymax, unit: planeWidth / (xmax - xmin)}
}

// px and py turn graph coordinates into pixels.
func (p *Plane) px(x float64) float64 { return planeMargin + (x-p.xmin)*p.unit }
func (p *Plane) py(y float64) float64 { return planeMargin + (p.ymax-y)*p.unit }

func (p *Plane) width() float64  { return (p.xmax - p.xmin) * p.unit }
func (p *Plane) height() float64 { return (p.ymax - p.ymin) * p.unit }

// Line draws the whole line y = m·x + b across the plane.
func (p *Plane) Line(m, b float64, pen Pen) *Plane {
	return p.Curve(func(x float64) float64 { return m*x + b }, pen)
}

// LineThrough draws the whole line through two points (vertical if x1 == x2).
func (p *Plane) LineThrough(x1, y1, x2, y2 float64, pen Pen) *Plane {
	if x1 == x2 {
		return p.VerticalLine(x1, pen)
	}
	m := (y2 - y1) / (x2 - x1)
	return p.Line(m, y1-m*x1, pen)
}

// VerticalLine draws the line x = c, e.g. an axis of symmetry or an asymptote (use PenGuide).
func (p *Plane) VerticalLine(c float64, pen Pen) *Plane {
	p.plot = append(p.plot, fmt.Sprintf(`<line class="%s" x1="%s" y1="0" x2="%s" y2="%s"/>`,
		pen, num(p.px(c)-planeMargin), num(p.px(c)-planeMargin), num(p.height())))
	return p
}

// HorizontalLine draws the line y = c.
func (p *Plane) HorizontalLine(c float64, pen Pen) *Plane {
	p.plot = append(p.plot, fmt.Sprintf(`<line class="%s" x1="0" y1="%s" x2="%s" y2="%s"/>`,
		pen, num(p.py(c)-planeMargin), num(p.width()), num(p.py(c)-planeMargin)))
	return p
}

// Curve plots y = f(x) across the whole plane.
func (p *Plane) Curve(f func(float64) float64, pen Pen) *Plane {
	return p.CurveOn(f, p.xmin, p.xmax, pen)
}

// CurveOn plots y = f(x) for x from a to b. Where f is undefined (NaN or
// infinite) the curve stops, and it breaks across vertical asymptotes, so
// √x, 1/x and log x can be passed as they are.
func (p *Plane) CurveOn(f func(float64) float64, a, b float64, pen Pen) *Plane {
	const samples = 600
	var paths []string
	var cur strings.Builder
	open := false
	prevY := math.NaN()
	limit := 4 * (p.ymax - p.ymin)
	for i := 0; i <= samples; i++ {
		x := a + (b-a)*float64(i)/samples
		y := f(x)
		bad := math.IsNaN(y) || math.IsInf(y, 0) || y > p.ymax+limit || y < p.ymin-limit
		// A continuous curve never moves this far between neighbouring samples;
		// a jump this big means a vertical asymptote, so lift the pen.
		jump := open && !math.IsNaN(prevY) && math.Abs(y-prevY) > 2*(p.ymax-p.ymin)
		if bad || jump {
			if open {
				paths = append(paths, cur.String())
				cur.Reset()
				open = false
			}
			prevY = math.NaN()
			if bad {
				continue
			}
		}
		cmd := "L"
		if !open {
			cmd = "M"
			open = true
		}
		fmt.Fprintf(&cur, "%s%s %s ", cmd, num(p.px(x)-planeMargin), num(p.py(y)-planeMargin))
		prevY = y
	}
	if open {
		paths = append(paths, cur.String())
	}
	for _, d := range paths {
		p.plot = append(p.plot, fmt.Sprintf(`<path class="%s" d="%s"/>`, pen, strings.TrimSpace(d)))
	}
	return p
}

// Segment draws a straight piece from one point to another.
func (p *Plane) Segment(x1, y1, x2, y2 float64, pen Pen) *Plane {
	p.top = append(p.top, fmt.Sprintf(`<line class="%s" x1="%s" y1="%s" x2="%s" y2="%s"/>`,
		pen, num(p.px(x1)), num(p.py(y1)), num(p.px(x2)), num(p.py(y2))))
	return p
}

// Arrow draws a segment with an arrowhead at (x2, y2).
func (p *Plane) Arrow(x1, y1, x2, y2 float64, pen Pen) *Plane {
	p.Segment(x1, y1, x2, y2, pen)
	p.top = append(p.top, arrowHead(p.px(x1), p.py(y1), p.px(x2), p.py(y2), "head "+string(pen)))
	return p
}

// SlopeTriangle draws the run (across) and rise (up or down) from (x1, y1) to
// (x2, y2), labelled with the given text, e.g. "run 3" and "rise 2".
func (p *Plane) SlopeTriangle(x1, y1, x2, y2 float64, runLabel, riseLabel string) *Plane {
	p.Arrow(x1, y1, x2, y1, PenRun)
	p.Arrow(x2, y1, x2, y2, PenRise)
	ry := y1 - 0.45
	if y2 < y1 {
		ry = y1 + 0.75
	}
	p.top = append(p.top, text(p.px((x1+x2)/2), p.py(ry), runLabel, "label run-label halo", "middle"))
	p.top = append(p.top, text(p.px(x2)+6, p.py((y1+y2)/2)+4, riseLabel, "label rise-label halo", "start"))
	return p
}

// Point draws a filled dot, labelled if label isn't empty. pos says where the
// label goes: "ne" (default), "nw", "se", "sw", "n", "s", "e" or "w".
func (p *Plane) Point(x, y float64, label, pos string) *Plane {
	return p.dot(x, y, label, pos, "pt")
}

// OpenPoint draws a hollow dot: a point that is not included (a hole).
func (p *Plane) OpenPoint(x, y float64, label, pos string) *Plane {
	return p.dot(x, y, label, pos, "pt open")
}

func (p *Plane) dot(x, y float64, label, pos, class string) *Plane {
	cx, cy := p.px(x), p.py(y)
	p.top = append(p.top, fmt.Sprintf(`<circle class="%s" cx="%s" cy="%s" r="4.5"/>`, class, num(cx), num(cy)))
	if label != "" {
		p.top = append(p.top, labelAt(cx, cy, label, pos, "label halo"))
	}
	return p
}

// Label writes text at a point on the plane, with the same pos values as Point.
func (p *Plane) Label(x, y float64, s, pos string) *Plane {
	p.top = append(p.top, labelAt(p.px(x), p.py(y), s, pos, "label halo"))
	return p
}

// CurveLabel writes a graph's name (such as "f(x) = x²") in the pen's colour.
func (p *Plane) CurveLabel(x, y float64, s, pos string, pen Pen) *Plane {
	p.top = append(p.top, labelAt(p.px(x), p.py(y), s, pos, "label halo curve-label "+string(pen)))
	return p
}

// AxisInterval highlights part of the x-axis, from a to b, such as a domain.
// Use math.Inf(-1) or math.Inf(1) for an end that goes on forever; closedA and
// closedB say whether each finite end is included (filled dot) or not (hollow).
func (p *Plane) AxisInterval(a, b float64, closedA, closedB bool) *Plane {
	ca, cb := math.Max(a, p.xmin), math.Min(b, p.xmax)
	y := p.py(0)
	p.top = append(p.top, fmt.Sprintf(`<line class="interval" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(p.px(ca)), num(y), num(p.px(cb)), num(y)))
	if math.IsInf(a, -1) {
		p.top = append(p.top, arrowHead(p.px(ca)+10, y, p.px(ca)-2, y, "head interval-head"))
	} else {
		p.top = append(p.top, endDot(p.px(a), y, closedA))
	}
	if math.IsInf(b, 1) {
		p.top = append(p.top, arrowHead(p.px(cb)-10, y, p.px(cb)+2, y, "head interval-head"))
	} else {
		p.top = append(p.top, endDot(p.px(b), y, closedB))
	}
	return p
}

func endDot(x, y float64, closed bool) string {
	class := "interval-dot"
	if !closed {
		class += " open"
	}
	return fmt.Sprintf(`<circle class="%s" cx="%s" cy="%s" r="5"/>`, class, num(x), num(y))
}

// SVG draws the plane with everything added to it.
func (p *Plane) SVG(label string) string {
	w, h := p.width(), p.height()
	var b strings.Builder
	b.WriteString(svgOpen("plane", w+2*planeMargin, h+2*planeMargin, label))
	every := p.TickEvery
	if every == 0 {
		every = 1
		if span := math.Max(p.xmax-p.xmin, p.ymax-p.ymin); span > 60 {
			every = 10
		} else if span > 22 {
			every = 5
		} else if span > 11 {
			every = 2
		}
	}
	step := 1.0 // one grid line per unit, unless that would be too dense
	if every >= 5 {
		step = float64(every)
	}
	// grid
	for x := math.Ceil(p.xmin/step) * step; x <= p.xmax+1e-9; x += step {
		fmt.Fprintf(&b, `<line class="grid" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(p.px(x)), num(planeMargin), num(p.px(x)), num(planeMargin+h))
	}
	for y := math.Ceil(p.ymin/step) * step; y <= p.ymax+1e-9; y += step {
		fmt.Fprintf(&b, `<line class="grid" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(planeMargin), num(p.py(y)), num(planeMargin+w), num(p.py(y)))
	}
	// axes with arrowheads and tick labels
	ax, ay := clamp(0, p.xmin, p.xmax), clamp(0, p.ymin, p.ymax)
	fmt.Fprintf(&b, `<line class="axis" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(planeMargin-6), num(p.py(ay)), num(planeMargin+w+6), num(p.py(ay)))
	fmt.Fprintf(&b, `<line class="axis" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(p.px(ax)), num(planeMargin+h+6), num(p.px(ax)), num(planeMargin-6))
	b.WriteString(arrowHead(planeMargin+w, p.py(ay), planeMargin+w+10, p.py(ay), "head axis-head"))
	b.WriteString(arrowHead(p.px(ax), planeMargin, p.px(ax), planeMargin-10, "head axis-head"))
	b.WriteString(text(planeMargin+w+8, p.py(ay)-8, "x", "axis-name", "middle"))
	b.WriteString(text(p.px(ax)+10, planeMargin-4, "y", "axis-name", "start"))
	// plotted items, clipped to the plot area by a nested svg
	fmt.Fprintf(&b, `<svg x="%s" y="%s" width="%s" height="%s" overflow="hidden">`, num(planeMargin), num(planeMargin), num(w), num(h))
	b.WriteString(strings.Join(p.plot, ""))
	b.WriteString(`</svg>`)
	// tick labels go over the graphs (with a light outline) so curves never hide them
	for i := int(math.Ceil(p.xmin)); i <= int(math.Floor(p.xmax)); i++ {
		if i != 0 && i%every == 0 && float64(i) > p.xmin && float64(i) < p.xmax {
			b.WriteString(text(p.px(float64(i)), p.py(ay)+14, minus(i), "tick", "middle"))
		}
	}
	for i := int(math.Ceil(p.ymin)); i <= int(math.Floor(p.ymax)); i++ {
		if i != 0 && i%every == 0 && float64(i) > p.ymin && float64(i) < p.ymax {
			b.WriteString(text(p.px(ax)-5, p.py(float64(i))+4, minus(i), "tick", "end"))
		}
	}
	b.WriteString(strings.Join(p.top, ""))
	b.WriteString(`</svg>`)
	return b.String()
}

// labelAt places a label next to a pixel position.
func labelAt(x, y float64, s, pos, class string) string {
	dx, dy, anchor := 7.0, -8.0, "start"
	switch pos {
	case "nw":
		dx, dy, anchor = -7, -8, "end"
	case "se":
		dx, dy, anchor = 7, 16, "start"
	case "sw":
		dx, dy, anchor = -7, 16, "end"
	case "n":
		dx, dy, anchor = 0, -10, "middle"
	case "s":
		dx, dy, anchor = 0, 19, "middle"
	case "e":
		dx, dy, anchor = 9, 4, "start"
	case "w":
		dx, dy, anchor = -9, 4, "end"
	}
	return text(x+dx, y+dy, s, class, anchor)
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

func hypot(a, b float64) float64 { return math.Hypot(a, b) }

// minus writes an integer with a true minus sign.
func minus(i int) string {
	if i < 0 {
		return fmt.Sprintf("−%d", -i)
	}
	return fmt.Sprintf("%d", i)
}
