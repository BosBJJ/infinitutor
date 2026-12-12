package figures

// Figures for functions, exponentials and trigonometry that the square-grid
// Plane can't draw: a chart whose two axes have their own scales (money over
// years), and a diagram of the signs of sine and cosine in each quadrant.

import (
	"fmt"
	"math"
	"strings"
)

// Chart is a graph whose x- and y-axes have different scales, for real-world
// models such as $1000 growing over 10 years. Make one with NewChart, add
// curves and points, then call SVG. The plot starts at x = xmin, y = ymin.
type Chart struct {
	xmin, xmax, ymin, ymax float64
	xName, yName           string   // axis titles, such as "years" and "dollars"
	YPrefix                string   // written before each y tick label, such as "$"
	plot                   []string // drawn inside the plot area (clipped to it)
	top                    []string // drawn over everything (labels, points)
}

const (
	chartLeft   = 58.0 // room for y tick labels
	chartBottom = 40.0 // room for x tick labels and the x-axis title
	chartTop    = 26.0 // room for the y-axis title
	chartRight  = 18.0
	chartW      = 300.0
	chartH      = 190.0
)

// NewChart makes a chart showing x from xmin to xmax and y from ymin to ymax.
// xName and yName title the axes.
func NewChart(xmin, xmax, ymin, ymax float64, xName, yName string) *Chart {
	return &Chart{xmin: xmin, xmax: xmax, ymin: ymin, ymax: ymax, xName: xName, yName: yName}
}

func (c *Chart) px(x float64) float64 { return chartLeft + (x-c.xmin)/(c.xmax-c.xmin)*chartW }
func (c *Chart) py(y float64) float64 { return chartTop + (c.ymax-y)/(c.ymax-c.ymin)*chartH }

// Curve draws y = f(x) across the chart.
func (c *Chart) Curve(f func(float64) float64, pen Pen) *Chart {
	var pts []string
	flush := func() {
		if len(pts) > 1 {
			c.plot = append(c.plot, fmt.Sprintf(`<polyline class="%s" points="%s"/>`, pen, strings.Join(pts, " ")))
		}
		pts = pts[:0]
	}
	const samples = 300
	span := c.ymax - c.ymin
	for i := 0; i <= samples; i++ {
		x := c.xmin + (c.xmax-c.xmin)*float64(i)/samples
		y := f(x)
		if math.IsNaN(y) || math.IsInf(y, 0) || y > c.ymax+span || y < c.ymin-span {
			flush()
			continue
		}
		pts = append(pts, num(c.px(x)-chartLeft)+","+num(c.py(y)-chartTop))
	}
	flush()
	return c
}

// HorizontalLine draws the line y = v across the chart.
func (c *Chart) HorizontalLine(v float64, pen Pen) *Chart {
	c.plot = append(c.plot, fmt.Sprintf(`<line class="%s" x1="0" y1="%s" x2="%s" y2="%s"/>`, pen, num(c.py(v)-chartTop), num(chartW), num(c.py(v)-chartTop)))
	return c
}

// PointWithGuides marks (x, y) with a dot and dashed lines down to the x-axis
// and across to the y-axis, the way you read a value off a graph.
func (c *Chart) PointWithGuides(x, y float64, label, pos string) *Chart {
	cx, cy := c.px(x), c.py(y)
	c.top = append(c.top,
		fmt.Sprintf(`<line class="pen-guide" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(cx), num(cy), num(cx), num(c.py(c.ymin))),
		fmt.Sprintf(`<line class="pen-guide" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(cx), num(cy), num(c.px(c.xmin)), num(cy)),
		fmt.Sprintf(`<circle class="pt" cx="%s" cy="%s" r="4.5"/>`, num(cx), num(cy)))
	if label != "" {
		c.top = append(c.top, labelAt(cx, cy, label, pos, "label halo"))
	}
	return c
}

// CurveLabel writes a graph's name in the pen's colour next to (x, y).
func (c *Chart) CurveLabel(x, y float64, s, pos string, pen Pen) *Chart {
	c.top = append(c.top, labelAt(c.px(x), c.py(y), s, pos, "label halo curve-label "+string(pen)))
	return c
}

// niceStep picks a round tick spacing (1, 2 or 5 times a power of ten) that
// gives about five ticks across span.
func niceStep(span float64) float64 {
	raw := span / 5
	p := math.Pow(10, math.Floor(math.Log10(raw)))
	for _, m := range []float64{1, 2, 5, 10} {
		if m*p >= raw {
			return m * p
		}
	}
	return 10 * p
}

// tickText writes a tick value compactly: 2500, 0.5, −3.
func tickText(v float64) string {
	s := strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", v), "0"), ".")
	if strings.HasPrefix(s, "-") {
		s = "−" + s[1:]
	}
	if s == "−0" {
		s = "0"
	}
	return s
}

// SVG draws the chart.
func (c *Chart) SVG(label string) string {
	var b strings.Builder
	b.WriteString(svgOpen("chart", chartLeft+chartW+chartRight, chartTop+chartH+chartBottom, label))
	xs, ys := niceStep(c.xmax-c.xmin), niceStep(c.ymax-c.ymin)
	for x := math.Ceil(c.xmin/xs-1e-9) * xs; x <= c.xmax+1e-9; x += xs {
		fmt.Fprintf(&b, `<line class="grid" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(c.px(x)), num(chartTop), num(c.px(x)), num(chartTop+chartH))
		b.WriteString(text(c.px(x), chartTop+chartH+16, tickText(x), "tick", "middle"))
	}
	for y := math.Ceil(c.ymin/ys-1e-9) * ys; y <= c.ymax+1e-9; y += ys {
		fmt.Fprintf(&b, `<line class="grid" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(chartLeft), num(c.py(y)), num(chartLeft+chartW), num(c.py(y)))
		b.WriteString(text(chartLeft-6, c.py(y)+4, c.YPrefix+tickText(y), "tick", "end"))
	}
	fmt.Fprintf(&b, `<line class="axis" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(chartLeft), num(chartTop+chartH), num(chartLeft+chartW+6), num(chartTop+chartH))
	fmt.Fprintf(&b, `<line class="axis" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(chartLeft), num(chartTop+chartH), num(chartLeft), num(chartTop-6))
	b.WriteString(arrowHead(chartLeft+chartW, chartTop+chartH, chartLeft+chartW+10, chartTop+chartH, "head axis-head"))
	b.WriteString(arrowHead(chartLeft, chartTop, chartLeft, chartTop-10, "head axis-head"))
	b.WriteString(text(chartLeft+chartW/2, chartTop+chartH+34, c.xName, "caption-text", "middle"))
	b.WriteString(text(chartLeft+8, chartTop-10, c.yName, "caption-text", "start"))
	fmt.Fprintf(&b, `<svg x="%s" y="%s" width="%s" height="%s" overflow="hidden">`, num(chartLeft), num(chartTop), num(chartW), num(chartH))
	b.WriteString(strings.Join(c.plot, ""))
	b.WriteString(`</svg>`)
	b.WriteString(strings.Join(c.top, ""))
	b.WriteString(`</svg>`)
	return b.String()
}

// QuadrantSigns draws the four quadrants with the sign of cos θ (the
// x-coordinate) and sin θ (the y-coordinate) in each. highlight (1 to 4)
// shades one quadrant; 0 shades none.
func QuadrantSigns(highlight int) string {
	const size, cx, cy, half = 240.0, 120.0, 112.0, 92.0
	var b strings.Builder
	b.WriteString(svgOpen("quadrants", size, 226, "signs of sine and cosine by quadrant"))
	// quadrant number → which corner box it is, and its signs
	type quadrant struct {
		name, cos, sin string
		x, y           float64 // top-left corner of its box
	}
	quads := []quadrant{
		{"I", "+", "+", cx, cy - half},
		{"II", "−", "+", cx - half, cy - half},
		{"III", "−", "−", cx - half, cy},
		{"IV", "+", "−", cx, cy},
	}
	for i, q := range quads {
		class := "bar-piece"
		if i+1 == highlight {
			class = "area-cell tone0"
		}
		fmt.Fprintf(&b, `<rect class="%s" x="%s" y="%s" width="%s" height="%s"/>`, class, num(q.x), num(q.y), num(half), num(half))
		mx := q.x + half/2
		b.WriteString(text(mx, q.y+30, q.name, "label area-head", "middle"))
		b.WriteString(text(mx, q.y+54, "cos "+q.cos, "label small-label", "middle"))
		b.WriteString(text(mx, q.y+72, "sin "+q.sin, "label small-label", "middle"))
	}
	fmt.Fprintf(&b, `<line class="axis" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(cx-half-8), num(cy), num(cx+half+8), num(cy))
	fmt.Fprintf(&b, `<line class="axis" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(cx), num(cy+half+8), num(cx), num(cy-half-8))
	b.WriteString(arrowHead(cx+half+2, cy, cx+half+12, cy, "head axis-head"))
	b.WriteString(arrowHead(cx, cy-half-2, cx, cy-half-12, "head axis-head"))
	b.WriteString(text(cx+half+12, cy-8, "x", "axis-name", "middle"))
	b.WriteString(text(cx+8, cy-half-6, "y", "axis-name", "start"))
	b.WriteString(`</svg>`)
	return b.String()
}
