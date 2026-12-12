package figures

// Figures for sequences and conic sections: closed curves on a Plane (circles,
// ellipses, hyperbolas), and a dot plot of a sequence's terms.

import (
	"fmt"
	"math"
	"strings"
)

// ParametricCurve plots the points (x(t), y(t)) for t from t0 to t1, for
// shapes that aren't a single y = f(x), such as a circle. It is clipped to the
// plot area like Curve.
func (p *Plane) ParametricCurve(x, y func(t float64) float64, t0, t1 float64, pen Pen) *Plane {
	const samples = 400
	var d strings.Builder
	open := false
	for i := 0; i <= samples; i++ {
		t := t0 + (t1-t0)*float64(i)/samples
		xv, yv := x(t), y(t)
		if math.IsNaN(xv) || math.IsNaN(yv) || math.IsInf(xv, 0) || math.IsInf(yv, 0) {
			open = false
			continue
		}
		cmd := "L"
		if !open {
			cmd, open = "M", true
		}
		fmt.Fprintf(&d, "%s%s %s ", cmd, num(p.px(xv)-planeMargin), num(p.py(yv)-planeMargin))
	}
	if d.Len() > 0 {
		p.plot = append(p.plot, fmt.Sprintf(`<path class="%s" d="%s"/>`, pen, strings.TrimSpace(d.String())))
	}
	return p
}

// Ellipse draws the ellipse centred at (h, k) reaching a units left and
// right and b units up and down. With a == b it is a circle of radius a.
func (p *Plane) Ellipse(h, k, a, b float64, pen Pen) *Plane {
	return p.ParametricCurve(
		func(t float64) float64 { return h + a*math.Cos(t) },
		func(t float64) float64 { return k + b*math.Sin(t) },
		0, 2*math.Pi, pen)
}

// Hyperbola draws both branches of the hyperbola centred at (h, k).
// opensSideways means (x − h)²/a² − (y − k)²/b² = 1, whose branches open left
// and right; otherwise (y − k)²/b² − (x − h)²/a² = 1, opening up and down.
// withAsymptotes adds the dashed guide lines the branches approach.
func (p *Plane) Hyperbola(h, k, a, b float64, opensSideways, withAsymptotes bool, pen Pen) *Plane {
	if withAsymptotes {
		p.Line(b/a, k-b/a*h, PenGuide)
		p.Line(-b/a, k+b/a*h, PenGuide)
	}
	const reach = 3.2 // far enough in t to leave any reasonable window
	for _, side := range []float64{1, -1} {
		side := side
		if opensSideways {
			p.ParametricCurve(
				func(t float64) float64 { return h + side*a*math.Cosh(t) },
				func(t float64) float64 { return k + b*math.Sinh(t) },
				-reach, reach, pen)
		} else {
			p.ParametricCurve(
				func(t float64) float64 { return h + a*math.Sinh(t) },
				func(t float64) float64 { return k + side*b*math.Cosh(t) },
				-reach, reach, pen)
		}
	}
	return p
}

// SequenceDots plots the terms of a sequence as dots above n = 1, 2, 3, …,
// each labelled with its value. stepLabels, if given, are written between
// neighbouring dots (stepLabels[i] between term i+1 and term i+2), such as
// "+3" or "×2", to show how each term is made from the one before.
func SequenceDots(terms []float64, stepLabels []string, label string) string {
	const left, right, top, bottom, w, h = 52.0, 20.0, 28.0, 40.0, 300.0, 180.0
	lo, hi := 0.0, 0.0
	for _, v := range terms {
		lo, hi = math.Min(lo, v), math.Max(hi, v)
	}
	if hi == lo {
		hi = lo + 1
	}
	pad := (hi - lo) * 0.14
	lo, hi = lo-pad*boolFloat(lo < 0), hi+pad
	n := float64(len(terms))
	px := func(i int) float64 { return left + (float64(i)+0.5)/n*w }
	py := func(v float64) float64 { return top + (hi-v)/(hi-lo)*h }

	var b strings.Builder
	b.WriteString(svgOpen("sequence", left+w+right, top+h+bottom, label))
	step := niceStep(hi - lo)
	for v := math.Ceil(lo/step-1e-9) * step; v <= hi+1e-9; v += step {
		fmt.Fprintf(&b, `<line class="grid" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(left), num(py(v)), num(left+w), num(py(v)))
		b.WriteString(text(left-6, py(v)+4, tickText(v), "tick", "end"))
	}
	// the zero line is the n-axis; the term numbers go along the bottom
	fmt.Fprintf(&b, `<line class="axis" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(left), num(py(0)), num(left+w+6), num(py(0)))
	b.WriteString(arrowHead(left+w, py(0), left+w+10, py(0), "head axis-head"))
	fmt.Fprintf(&b, `<line class="axis" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(left), num(top+h), num(left), num(top-6))
	b.WriteString(arrowHead(left, top, left, top-10, "head axis-head"))
	b.WriteString(text(left+8, top-12, "term value", "caption-text", "start"))
	for i := range terms {
		b.WriteString(text(px(i), top+h+16, fmt.Sprintf("%d", i+1), "tick", "middle"))
	}
	b.WriteString(text(left+w/2, top+h+34, "term number n", "caption-text", "middle"))
	for i := 0; i+1 < len(terms) && i < len(stepLabels); i++ {
		x1, y1, x2, y2 := px(i), py(terms[i]), px(i+1), py(terms[i+1])
		fmt.Fprintf(&b, `<line class="pen-guide" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(x1), num(y1), num(x2), num(y2))
		// the step label sits half way along the joining line, on its outer
		// side: below-right of a rise, above-right of a fall. That keeps it
		// clear of the value labels over the dots and of the axis.
		dx, dy := x2-x1, y2-y1
		if i > 0 && math.Abs(dy) < 14 {
			continue // too flat: the label would crowd the dots' own labels; the first one shows the rule
		}
		l := math.Hypot(dx, dy)
		nx, ny := -dy/l, dx/l // below the line
		if dy > 0 {
			nx, ny = dy/l, -dx/l // above the line
		}
		b.WriteString(text((x1+x2)/2+nx*14, (y1+y2)/2+ny*14+4, stepLabels[i], "label halo jump-label pen-second small-label", "middle"))
	}
	for i, v := range terms {
		fmt.Fprintf(&b, `<circle class="pt seq-dot" cx="%s" cy="%s" r="5"/>`, num(px(i)), num(py(v)))
		ly := py(v) - 10
		if v < 0 {
			ly = py(v) + 20
		}
		b.WriteString(text(px(i), ly, tickText(v), "label halo", "middle"))
	}
	b.WriteString(`</svg>`)
	return b.String()
}

func boolFloat(b bool) float64 {
	if b {
		return 1
	}
	return 0
}
