package figures

// Figures for trig graphs, inverse trig, trig equations and the laws of sines
// and cosines: a graph whose x-axis is marked in multiples of π, a unit
// circle showing the solutions of a trig equation, a circle showing the
// range an inverse trig function answers in, and a triangle with no right
// angle.

import (
	"fmt"
	"math"
	"strings"
)

// TrigGraph is a graph of a trig function: x is in radians, with ticks at
// multiples of π (π/2 by default), and y has its own scale. Make one with
// NewTrigGraph, add curves and marks, then call SVG.
type TrigGraph struct {
	xmin, xmax, ymin, ymax float64
	XStep                  float64  // tick spacing as a fraction of π; 0 means 1/2 (ticks at π/2, π, 3π/2, …)
	plot                   []string // inside the plot area (clipped to it)
	top                    []string // over everything
}

const (
	trigLeft   = 38.0
	trigTop    = 16.0
	trigW      = 330.0
	trigH      = 176.0
	trigBottom = 26.0
	trigRight  = 24.0
)

// NewTrigGraph makes a graph showing x from xmin to xmax (radians) and y from
// ymin to ymax.
func NewTrigGraph(xmin, xmax, ymin, ymax float64) *TrigGraph {
	return &TrigGraph{xmin: xmin, xmax: xmax, ymin: ymin, ymax: ymax}
}

func (g *TrigGraph) px(x float64) float64 { return trigLeft + (x-g.xmin)/(g.xmax-g.xmin)*trigW }
func (g *TrigGraph) py(y float64) float64 { return trigTop + (g.ymax-y)/(g.ymax-g.ymin)*trigH }

// Curve draws y = f(x) across the graph.
func (g *TrigGraph) Curve(f func(float64) float64, pen Pen) *TrigGraph {
	var pts []string
	const samples = 400
	for i := 0; i <= samples; i++ {
		x := g.xmin + (g.xmax-g.xmin)*float64(i)/samples
		y := f(x)
		if math.IsNaN(y) || math.IsInf(y, 0) {
			continue
		}
		pts = append(pts, num(g.px(x)-trigLeft)+","+num(g.py(y)-trigTop))
	}
	if len(pts) > 1 {
		g.plot = append(g.plot, fmt.Sprintf(`<polyline class="%s" points="%s"/>`, pen, strings.Join(pts, " ")))
	}
	return g
}

// HorizontalLine draws the line y = v across the graph, such as a midline.
func (g *TrigGraph) HorizontalLine(v float64, pen Pen) *TrigGraph {
	g.plot = append(g.plot, fmt.Sprintf(`<line class="%s" x1="0" y1="%s" x2="%s" y2="%s"/>`, pen, num(g.py(v)-trigTop), num(trigW), num(g.py(v)-trigTop)))
	return g
}

// Point marks (x, y) with a dot and an optional label at pos (ne, nw, se, sw, n, s, e, w).
func (g *TrigGraph) Point(x, y float64, label, pos string) *TrigGraph {
	cx, cy := g.px(x), g.py(y)
	g.top = append(g.top, fmt.Sprintf(`<circle class="pt" cx="%s" cy="%s" r="4"/>`, num(cx), num(cy)))
	if label != "" {
		g.top = append(g.top, labelAt(cx, cy, label, pos, "label halo small-label"))
	}
	return g
}

// Label writes text next to (x, y).
func (g *TrigGraph) Label(x, y float64, s, pos string) *TrigGraph {
	g.top = append(g.top, labelAt(g.px(x), g.py(y), s, pos, "label halo small-label"))
	return g
}

// VerticalMeasure draws a two-headed arrow from (x, y1) to (x, y2), labelled
// to its right: the picture of an amplitude.
func (g *TrigGraph) VerticalMeasure(x, y1, y2 float64, label string, pen Pen) *TrigGraph {
	cx, a, b := g.px(x), g.py(y1), g.py(y2)
	g.top = append(g.top, twoHeadedArrow(cx, a, cx, b, pen), text(cx+7, (a+b)/2+5, label, "label halo jump-label "+string(pen), "start"))
	return g
}

// HorizontalMeasure draws a two-headed arrow from (x1, y) to (x2, y), labelled
// above its middle: the picture of a period.
func (g *TrigGraph) HorizontalMeasure(x1, x2, y float64, label string, pen Pen) *TrigGraph {
	a, b, cy := g.px(x1), g.px(x2), g.py(y)
	// keep the label inside the plot: near an edge, line it up with the arrow's end instead of its middle
	lx, anchor := (a+b)/2, "middle"
	halfWidth := float64(len([]rune(label))) * 3.6
	switch {
	case lx-halfWidth < trigLeft+4:
		lx, anchor = math.Min(a, b)+3, "start"
	case lx+halfWidth > trigLeft+trigW:
		lx, anchor = math.Max(a, b)-3, "end"
	}
	g.top = append(g.top, twoHeadedArrow(a, cy, b, cy, pen), text(lx, cy-7, label, "label halo jump-label "+string(pen), anchor))
	return g
}

// twoHeadedArrow draws a line with an arrowhead at each end.
func twoHeadedArrow(x1, y1, x2, y2 float64, pen Pen) string {
	return fmt.Sprintf(`<line class="%s" x1="%s" y1="%s" x2="%s" y2="%s" style="stroke-width:2"/>`, pen, num(x1), num(y1), num(x2), num(y2)) +
		arrowHead(x2, y2, x1, y1, "head "+string(pen)) + arrowHead(x1, y1, x2, y2, "head "+string(pen))
}

// PiLabel writes n/d · π compactly: 1/2 → "π/2", 3/2 → "3π/2", −1 → "−π", 0 → "0".
func PiLabel(n, d int) string {
	if n == 0 {
		return "0"
	}
	g := gcd(n, d)
	n, d = n/g, d/g
	if d < 0 {
		n, d = -n, -d
	}
	sign := ""
	if n < 0 {
		sign, n = "−", -n
	}
	top := "π"
	if n != 1 {
		top = fmt.Sprintf("%dπ", n)
	}
	if d == 1 {
		return sign + top
	}
	return fmt.Sprintf("%s%s/%d", sign, top, d)
}

// SVG draws the graph.
func (g *TrigGraph) SVG(label string) string {
	var b strings.Builder
	b.WriteString(svgOpen("trig-graph", trigLeft+trigW+trigRight, trigTop+trigH+trigBottom, label))
	step := g.XStep
	if step == 0 {
		step = 0.5
	}
	den := int(math.Round(1 / step))
	var ticks strings.Builder // tick labels go on top, so curves don't cover them
	axisY := g.py(clamp(0, g.ymin, g.ymax))
	axisX := g.px(clamp(0, g.xmin, g.xmax))
	for k := int(math.Ceil(g.xmin/math.Pi*float64(den) - 1e-9)); float64(k)/float64(den)*math.Pi <= g.xmax+1e-9; k++ {
		x := g.px(float64(k) / float64(den) * math.Pi)
		fmt.Fprintf(&b, `<line class="grid" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(x), num(trigTop), num(x), num(trigTop+trigH))
		if k != 0 {
			ticks.WriteString(text(x, axisY+16, PiLabel(k, den), "tick", "middle"))
		}
	}
	ys := niceStep(g.ymax - g.ymin)
	if ys < 0.5 {
		ys = 0.5
	}
	for y := math.Ceil(g.ymin/ys-1e-9) * ys; y <= g.ymax+1e-9; y += ys {
		fmt.Fprintf(&b, `<line class="grid" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(trigLeft), num(g.py(y)), num(trigLeft+trigW), num(g.py(y)))
		if math.Abs(y) > 1e-9 {
			ticks.WriteString(text(axisX-6, g.py(y)+4, tickText(y), "tick", "end"))
		}
	}
	fmt.Fprintf(&b, `<line class="axis" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(trigLeft-4), num(axisY), num(trigLeft+trigW+6), num(axisY))
	fmt.Fprintf(&b, `<line class="axis" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(axisX), num(trigTop+trigH+4), num(axisX), num(trigTop-4))
	b.WriteString(arrowHead(trigLeft+trigW, axisY, trigLeft+trigW+12, axisY, "head axis-head"))
	b.WriteString(arrowHead(axisX, trigTop, axisX, trigTop-12, "head axis-head"))
	b.WriteString(text(trigLeft+trigW+14, axisY-8, "x", "axis-name", "middle"))
	b.WriteString(text(axisX+8, trigTop+2, "y", "axis-name", "start"))
	fmt.Fprintf(&b, `<svg x="%s" y="%s" width="%s" height="%s" overflow="hidden">`, num(trigLeft), num(trigTop), num(trigW), num(trigH))
	b.WriteString(strings.Join(g.plot, ""))
	b.WriteString(`</svg>`)
	b.WriteString(ticks.String())
	b.WriteString(strings.Join(g.top, ""))
	b.WriteString(`</svg>`)
	return b.String()
}

// TrigSolutionCircle is a unit circle that shows the solutions of a trig
// equation: a dashed line at the target height (for sine) or across-position
// (for cosine), and a radius out to each solution angle.
type TrigSolutionCircle struct {
	Angles      []int     // solution angles in degrees, 0 ≤ angle < 360
	Labels      []string  // a label for each angle, such as "π/6" or "30°"
	Line        string    // "y" for lines y = level (sine), "x" for x = level (cosine), "" for none
	Levels      []float64 // where the lines are, each between −1 and 1
	LevelLabels []string  // written at the end of each line, such as "y = 1/2"
}

// SVG draws the circle.
func (c TrigSolutionCircle) SVG() string {
	const r, cx, cy, size = 100.0, 175.0, 150.0, 350.0
	var b strings.Builder
	b.WriteString(svgOpen("unitcircle", size, 300, "unit circle with the solutions marked"))
	fmt.Fprintf(&b, `<line class="axis" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(cx-r-30), num(cy), num(cx+r+30), num(cy))
	fmt.Fprintf(&b, `<line class="axis" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(cx), num(cy+r+30), num(cx), num(cy-r-30))
	b.WriteString(arrowHead(cx+r+22, cy, cx+r+32, cy, "head axis-head"))
	b.WriteString(arrowHead(cx, cy-r-22, cx, cy-r-32, "head axis-head"))
	b.WriteString(text(cx+r+30, cy-8, "x", "axis-name", "middle"))
	b.WriteString(text(cx+10, cy-r-24, "y", "axis-name", "start"))
	fmt.Fprintf(&b, `<circle class="circle" cx="%s" cy="%s" r="%s"/>`, num(cx), num(cy), num(r))
	for i, level := range c.Levels {
		label := ""
		if i < len(c.LevelLabels) {
			label = c.LevelLabels[i]
		}
		switch c.Line {
		case "y":
			y := cy - level*r
			fmt.Fprintf(&b, `<line class="pen-second" style="stroke-dasharray:6 5;stroke-width:2" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(cx-r-24), num(y), num(cx+r+24), num(y))
			if label != "" {
				dy := -6.0
				if level < -0.85 {
					dy = 16
				}
				b.WriteString(text(cx+6, y+dy, label, "label halo jump-label pen-second", "start")) // beside the y-axis, clear of the angle labels
			}
		case "x":
			x := cx + level*r
			fmt.Fprintf(&b, `<line class="pen-second" style="stroke-dasharray:6 5;stroke-width:2" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(x), num(cy-r-24), num(x), num(cy+r+24))
			if label != "" {
				anchor, dx := "start", 5.0
				if level < 0 {
					anchor, dx = "end", -5
				}
				b.WriteString(text(x+dx, cy+r+28, label, "label halo jump-label pen-second", anchor))
			}
		}
	}
	for i, d := range c.Angles {
		a := float64(d) * math.Pi / 180
		x, y := cx+r*math.Cos(a), cy-r*math.Sin(a)
		fmt.Fprintf(&b, `<line class="radius" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(cx), num(cy), num(x), num(y))
		fmt.Fprintf(&b, `<circle class="pt" cx="%s" cy="%s" r="4.5"/>`, num(x), num(y))
		if i >= len(c.Labels) || c.Labels[i] == "" {
			continue
		}
		tx, ty := cx+(r+13)*math.Cos(a), cy-(r+13)*math.Sin(a)+4
		anchor := "middle"
		if math.Cos(a) > 0.2 {
			anchor = "start"
		} else if math.Cos(a) < -0.2 {
			anchor = "end"
		}
		if math.Sin(a) < -0.2 {
			ty += 8
		}
		if math.Abs(math.Sin(a)) < 0.01 {
			ty -= 12
		}
		b.WriteString(text(tx, ty, c.Labels[i], "label halo arc-label", anchor))
	}
	b.WriteString(`</svg>`)
	return b.String()
}

// boolShift returns by when cond holds, else 0.
func boolShift(cond bool, by float64) float64 {
	if cond {
		return by
	}
	return 0
}

// RangeCircle shows the answers an inverse trig function can give: the
// allowed part of the unit circle is drawn thick (From to To, in degrees),
// and the answer angle is drawn from the positive x-axis.
type RangeCircle struct {
	From, To   float64   // the allowed range in degrees, such as −90 to 90 for arcsin
	EndLabels  [2]string // labels at the two ends of the range, such as "−π/2" and "π/2"
	Angle      float64   // the answer in degrees (may be negative)
	AngleLabel string    // such as "−π/6"
}

// SVG draws the circle.
func (c RangeCircle) SVG() string {
	const r, cx, cy = 95.0, 160.0, 140.0
	pt := func(deg, rad float64) (float64, float64) {
		a := deg * math.Pi / 180
		return cx + rad*math.Cos(a), cy - rad*math.Sin(a)
	}
	var b strings.Builder
	b.WriteString(svgOpen("unitcircle", 330, 280, "the range of an inverse trig function"))
	fmt.Fprintf(&b, `<line class="axis" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(cx-r-25), num(cy), num(cx+r+25), num(cy))
	fmt.Fprintf(&b, `<line class="axis" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(cx), num(cy+r+25), num(cx), num(cy-r-25))
	fmt.Fprintf(&b, `<circle class="circle faint" cx="%s" cy="%s" r="%s"/>`, num(cx), num(cy), num(r))
	x0, y0 := pt(c.From, r)
	x1, y1 := pt(c.To, r)
	fmt.Fprintf(&b, `<path class="arc-hl" d="M %s %s A %s %s 0 0 0 %s %s"/>`, num(x0), num(y0), num(r), num(r), num(x1), num(y1))
	for i, d := range []float64{c.From, c.To} {
		if c.EndLabels[i] == "" {
			continue
		}
		x, y := pt(d, r+14)
		anchor := "middle"
		if math.Cos(d*math.Pi/180) > 0.2 {
			anchor = "start"
		} else if math.Cos(d*math.Pi/180) < -0.2 {
			anchor = "end"
		}
		dy := 4.0
		if math.Abs(math.Sin(d*math.Pi/180)) < 0.01 {
			dy = -8
		} else if math.Sin(d*math.Pi/180) < 0 {
			dy = 12
		}
		b.WriteString(text(x+boolShift(anchor == "middle", 8), y+dy, c.EndLabels[i], "label halo arc-label", map[bool]string{true: "start", false: anchor}[anchor == "middle"]))
	}
	ax, ay := pt(c.Angle, r)
	fmt.Fprintf(&b, `<line class="radius" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(cx), num(cy), num(ax), num(ay))
	if math.Abs(c.Angle) > 0.5 {
		b.WriteString(arc(cx, cy, 30, 0, c.Angle, "mark angle-arc"))
	}
	fmt.Fprintf(&b, `<circle class="pt" cx="%s" cy="%s" r="4.5"/>`, num(ax), num(ay))
	if c.AngleLabel != "" {
		mid := c.Angle / 2
		if math.Abs(c.Angle) < 0.5 {
			mid = 12
		}
		lx, ly := pt(mid, 50)
		anchor := "start"
		if math.Cos(mid*math.Pi/180) < -0.2 {
			anchor = "end"
		}
		if math.Abs(math.Cos(mid*math.Pi/180)) < 0.3 {
			lx = cx + 8
			anchor = "start"
		}
		b.WriteString(text(lx, ly+5, c.AngleLabel, "label halo angle-label", anchor))
	}
	b.WriteString(`</svg>`)
	return b.String()
}

// ObliqueTriangle is a triangle with no right angle required: corners A
// (bottom left), B (bottom right) and C (top). Side a is across from A, b
// across from B, and c across from C, the usual naming for the laws of sines
// and cosines. Its shape comes from AngleA and AngleB (degrees).
type ObliqueTriangle struct {
	AngleA, AngleB         float64 // shape of the drawing; C is 180 − A − B
	LabelA, LabelB, LabelC string  // angle labels at each corner, such as "40°" or "?"; empty for none
	SideA, SideB, SideC    string  // side labels, such as "12" or "x"; empty for none
	Highlight              string  // "a", "b" or "c": draw that side in the accent colour
	NotToScale             bool    // add a "Not drawn to scale" note
}

// SVG draws the triangle.
func (t ObliqueTriangle) SVG() string {
	A, B := t.AngleA*math.Pi/180, t.AngleB*math.Pi/180
	C := math.Pi - A - B
	// Law of sines: each side is proportional to the sine of its opposite angle.
	sideC, sideB := math.Sin(C), math.Sin(B)
	ax, ay := 0.0, 0.0
	bx, by := sideC, 0.0
	cxm, cym := sideB*math.Cos(A), sideB*math.Sin(A)
	minX, maxX := math.Min(0, cxm), math.Max(bx, cxm)
	maxY := cym
	const boxW, boxH, pad = 250.0, 150.0, 46.0
	scale := math.Min(boxW/(maxX-minX), boxH/maxY)
	w, h := (maxX-minX)*scale, maxY*scale
	X := func(x float64) float64 { return pad + (x-minX)*scale }
	Y := func(y float64) float64 { return pad - 10 + h - y*scale }
	P := [3][2]float64{{X(ax), Y(ay)}, {X(bx), Y(by)}, {X(cxm), Y(cym)}}
	height := h + 2*pad
	if t.NotToScale {
		height += 14
	}
	var b strings.Builder
	b.WriteString(svgOpen("triangle", w+2*pad, height, "triangle ABC"))
	fmt.Fprintf(&b, `<polygon class="shape" points="%s,%s %s,%s %s,%s"/>`, num(P[0][0]), num(P[0][1]), num(P[1][0]), num(P[1][1]), num(P[2][0]), num(P[2][1]))
	gx, gy := (P[0][0]+P[1][0]+P[2][0])/3, (P[0][1]+P[1][1]+P[2][1])/3
	// sides: a = B–C (index 1–2), b = A–C (0–2), c = A–B (0–1)
	type side struct {
		i, j  int
		name  string
		label string
	}
	for _, s := range []side{{1, 2, "a", t.SideA}, {0, 2, "b", t.SideB}, {0, 1, "c", t.SideC}} {
		x1, y1, x2, y2 := P[s.i][0], P[s.i][1], P[s.j][0], P[s.j][1]
		if s.name == t.Highlight {
			fmt.Fprintf(&b, `<line class="side-hl" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(x1), num(y1), num(x2), num(y2))
		}
		if s.label == "" {
			continue
		}
		mx, my := (x1+x2)/2, (y1+y2)/2
		nx, ny := -(y2 - y1), x2-x1
		l := math.Hypot(nx, ny)
		nx, ny = nx/l, ny/l
		if nx*(mx-gx)+ny*(my-gy) < 0 {
			nx, ny = -nx, -ny
		}
		anchor := "middle"
		if nx > 0.4 {
			anchor = "start"
		} else if nx < -0.4 {
			anchor = "end"
		}
		b.WriteString(text(mx+nx*12, my+ny*12+5+ny*4, s.label, "label halo side-label", anchor))
	}
	// corners: letter outside, angle arc and label inside
	names := [3]string{"A", "B", "C"}
	labels := [3]string{t.LabelA, t.LabelB, t.LabelC}
	for i := 0; i < 3; i++ {
		px, py := P[i][0], P[i][1]
		ox, oy := px-gx, py-gy
		ol := math.Hypot(ox, oy)
		b.WriteString(text(px+ox/ol*14, py+oy/ol*14+5, names[i], "label", "middle"))
		if labels[i] == "" {
			continue
		}
		// directions (maths orientation, degrees) to the two other corners
		dir := func(j int) float64 {
			return math.Atan2(-(P[j][1]-py), P[j][0]-px) * 180 / math.Pi
		}
		a0, a1 := dir((i+1)%3), dir((i+2)%3)
		for a1 < a0 {
			a1 += 360
		}
		if a1-a0 > 180 {
			a0, a1 = a1-360, a0
		}
		const rr = 20.0
		p0x, p0y := px+rr*math.Cos(a0*math.Pi/180), py-rr*math.Sin(a0*math.Pi/180)
		p1x, p1y := px+rr*math.Cos(a1*math.Pi/180), py-rr*math.Sin(a1*math.Pi/180)
		fmt.Fprintf(&b, `<path class="mark" d="M %s %s A %s %s 0 0 0 %s %s"/>`, num(p0x), num(p0y), num(rr), num(rr), num(p1x), num(p1y))
		mid := (a0 + a1) / 2 * math.Pi / 180
		lr := 44.0
		switch {
		case a1-a0 < 35: // a narrow corner: move out to where there's room
			lr = 58
		}
		lx, ly := px+lr*math.Cos(mid), py-lr*math.Sin(mid)
		if a1-a0 > 100 { // a wide corner in a thin triangle has no room inside: write it just under the corner's letter
			lx, ly = px+ox/ol*14, py+oy/ol*14+5+16
		}
		b.WriteString(text(lx, ly+5, labels[i], "label halo angle-label", "middle"))
	}
	if t.NotToScale {
		b.WriteString(text(8, height-6, "Not drawn to scale", "caption-text", "start"))
	}
	b.WriteString(`</svg>`)
	return b.String()
}
