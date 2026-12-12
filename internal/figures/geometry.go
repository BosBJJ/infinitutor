package figures

// Triangles, circles and angles.

import (
	"fmt"
	"math"
	"strings"
)

// RightTriangle describes a right triangle drawn with its square corner at
// the bottom right. One acute angle is marked: the bottom-left one, or the
// top one if AngleAtTop is set. Side labels are given relative to that angle.
type RightTriangle struct {
	Angle      string  // label of the marked angle, such as "θ" or "35°"; empty for no mark
	AngleAtTop bool    // mark the top angle instead of the bottom-left one
	Opposite   string  // label for the side across from the marked angle
	Adjacent   string  // label for the side next to the marked angle (not the hypotenuse)
	Hypotenuse string  // label for the longest side, across from the square corner
	Highlight  string  // "opposite", "adjacent" or "hypotenuse": draw that side in the accent colour
	Wide, Tall float64 // leg lengths in pixels; 0 means 200 × 120
	NotToScale bool    // add a "Not drawn to scale" note
}

// SVG draws the triangle.
func (t RightTriangle) SVG() string {
	w, h := t.Wide, t.Tall
	if w == 0 {
		w = 200
	}
	if h == 0 {
		h = 120
	}
	const left, top = 30.0, 30.0
	ax, ay := left, top+h   // bottom left
	bx, by := left+w, top+h // square corner
	cx, cy := left+w, top   // top
	width, height := left+w+110, top+h+40
	if t.NotToScale {
		height += 16
	}
	var b strings.Builder
	b.WriteString(svgOpen("triangle", width, height, "right triangle"))
	fmt.Fprintf(&b, `<polygon class="shape" points="%s,%s %s,%s %s,%s"/>`, num(ax), num(ay), num(bx), num(by), num(cx), num(cy))
	// sides: bottom (A–B), right (B–C), slanted (A–C)
	bottom, right := "adjacent", "opposite"
	if t.AngleAtTop {
		bottom, right = "opposite", "adjacent"
	}
	side := func(x1, y1, x2, y2 float64, role string) {
		if role == t.Highlight {
			fmt.Fprintf(&b, `<line class="side-hl" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(x1), num(y1), num(x2), num(y2))
		}
	}
	side(ax, ay, bx, by, bottom)
	side(bx, by, cx, cy, right)
	side(ax, ay, cx, cy, "hypotenuse")
	// square corner mark
	fmt.Fprintf(&b, `<polyline class="mark" points="%s,%s %s,%s %s,%s"/>`, num(bx-14), num(by), num(bx-14), num(by-14), num(bx), num(by-14))
	// angle mark
	if t.Angle != "" {
		const r = 34.0
		if !t.AngleAtTop {
			a := math.Atan2(h, w)
			ex, ey := ax+r*math.Cos(a), ay-r*math.Sin(a)
			fmt.Fprintf(&b, `<path class="mark angle-arc" d="M %s %s A %s %s 0 0 0 %s %s"/>`, num(ax+r), num(ay), num(r), num(r), num(ex), num(ey))
			b.WriteString(text(ax+r+8, ay-8, t.Angle, "label angle-label", "start"))
		} else {
			a := math.Atan2(w, h) // angle between the downward leg and the hypotenuse
			sx, sy := cx, cy+r
			ex, ey := cx-r*math.Sin(a), cy+r*math.Cos(a)
			fmt.Fprintf(&b, `<path class="mark angle-arc" d="M %s %s A %s %s 0 0 1 %s %s"/>`, num(sx), num(sy), num(r), num(r), num(ex), num(ey))
			b.WriteString(text(cx-10, cy+r+16, t.Angle, "label angle-label", "end"))
		}
	}
	labels := map[string]string{"opposite": t.Opposite, "adjacent": t.Adjacent, "hypotenuse": t.Hypotenuse}
	b.WriteString(text((ax+bx)/2, ay+22, labels[bottom], "label side-label", "middle"))
	b.WriteString(text(bx+10, (by+cy)/2+5, labels[right], "label side-label", "start"))
	// hypotenuse label sits outside the slanted side, above its middle
	mx, my := (ax+cx)/2, (ay+cy)/2
	nx, ny := -h, -w // outward normal (up and to the left)
	l := math.Hypot(nx, ny)
	b.WriteString(text(mx+nx/l*14, my+ny/l*14, labels["hypotenuse"], "label side-label", "end"))
	if t.NotToScale {
		b.WriteString(text(left, height-6, "Not drawn to scale", "caption-text", "start"))
	}
	b.WriteString(`</svg>`)
	return b.String()
}

// specialAngle holds the exact cosine and sine of an angle on the unit circle.
type specialAngle struct{ cos, sin string }

var firstQuadrant = map[int]specialAngle{
	0: {"1", "0"}, 30: {"√3/2", "1/2"}, 45: {"√2/2", "√2/2"}, 60: {"1/2", "√3/2"}, 90: {"0", "1"},
}

// SpecialAngles are the angles (in degrees) whose sine and cosine are exact.
var SpecialAngles = []int{0, 30, 45, 60, 90, 120, 135, 150, 180, 210, 225, 240, 270, 300, 315, 330}

// ExactCoords returns the exact (cos θ, sin θ) of a special angle as text,
// such as "(−√2/2, √2/2)" for 135°.
func ExactCoords(deg int) string {
	deg = ((deg % 360) + 360) % 360
	ref := deg % 180
	if ref > 90 {
		ref = 180 - ref
	}
	v, ok := firstQuadrant[ref]
	if !ok {
		return ""
	}
	c, s := v.cos, v.sin
	if deg > 90 && deg < 270 && c != "0" {
		c = "−" + c
	}
	if deg > 180 && s != "0" {
		s = "−" + s
	}
	if deg == 180 {
		c = "−1"
	}
	if deg == 270 {
		s = "−1"
	}
	return "(" + c + ", " + s + ")"
}

// RadiansLabel writes an angle in degrees as a multiple of π: 150 → "5π/6".
func RadiansLabel(deg int) string {
	if deg == 0 {
		return "0"
	}
	g := gcd(deg, 180)
	n, d := deg/g, 180/g
	top := "π"
	if n != 1 {
		top = fmt.Sprintf("%dπ", n)
	}
	if d == 1 {
		return top
	}
	return fmt.Sprintf("%s/%d", top, d)
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

// UnitCircle describes the circle of radius 1 centred at the origin, with
// chosen angles marked.
type UnitCircle struct {
	Angles       []int  // angles (degrees) to mark with a dot
	LabelDegrees bool   // write each marked angle in degrees
	LabelRadians bool   // write each marked angle in radians
	LabelCoords  bool   // write each marked point's exact (cos, sin)
	Highlight    *int   // draw this angle: its radius, arc, and the right triangle down to the x-axis
	TriangleText bool   // label the highlighted triangle's sides cos θ, sin θ and 1
	AngleName    string // name for the highlighted angle (default θ)
}

// SVG draws the unit circle.
func (u UnitCircle) SVG() string {
	const r, cx, cy, size = 105.0, 175.0, 160.0, 350.0
	px := func(deg float64) (float64, float64) {
		a := deg * math.Pi / 180
		return cx + r*math.Cos(a), cy - r*math.Sin(a)
	}
	var b strings.Builder
	b.WriteString(svgOpen("unitcircle", size, 320, "unit circle"))
	fmt.Fprintf(&b, `<line class="axis" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(cx-r-30), num(cy), num(cx+r+30), num(cy))
	fmt.Fprintf(&b, `<line class="axis" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(cx), num(cy+r+30), num(cx), num(cy-r-30))
	b.WriteString(arrowHead(cx+r+22, cy, cx+r+32, cy, "head axis-head"))
	b.WriteString(arrowHead(cx, cy-r-22, cx, cy-r-32, "head axis-head"))
	b.WriteString(text(cx+r+30, cy-8, "x", "axis-name", "middle"))
	b.WriteString(text(cx+10, cy-r-24, "y", "axis-name", "start"))
	fmt.Fprintf(&b, `<circle class="circle" cx="%s" cy="%s" r="%s"/>`, num(cx), num(cy), num(r))
	if !u.LabelDegrees && !u.LabelRadians && !u.LabelCoords {
		b.WriteString(text(cx+r+4, cy+16, "1", "tick", "start"))
		b.WriteString(text(cx-r-4, cy+16, "−1", "tick", "end"))
		b.WriteString(text(cx-6, cy-r-4, "1", "tick", "end"))
		b.WriteString(text(cx-6, cy+r+14, "−1", "tick", "end"))
	}
	if u.Highlight != nil {
		d := *u.Highlight
		x, y := px(float64(d))
		name := u.AngleName
		if name == "" {
			name = "θ"
		}
		fmt.Fprintf(&b, `<line class="pen-guide" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(x), num(y), num(x), num(cy))
		fmt.Fprintf(&b, `<line class="radius" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(cx), num(cy), num(x), num(y))
		b.WriteString(arc(cx, cy, 26, 0, float64(d), "mark angle-arc"))
		lx, ly := cx+40*math.Cos(float64(d)/2*math.Pi/180), cy-40*math.Sin(float64(d)/2*math.Pi/180)
		b.WriteString(text(lx, ly+4, name, "label angle-label", "middle"))
		if u.TriangleText {
			b.WriteString(text((cx+x)/2, cy+(map[bool]float64{true: -6, false: 16})[y > cy], "cos "+name, "label halo side-label", "middle"))
			// sin θ goes inside the triangle, beside its vertical side
			anchor, off := "end", -6.0
			if x < cx {
				anchor, off = "start", 6
			}
			b.WriteString(text(x+off, (cy+y)/2+5, "sin "+name, "label halo side-label", anchor))
			// 1 goes beside the radius, on the side away from the x-axis
			t := float64(d) * math.Pi / 180
			nx, ny := -math.Sin(t), math.Cos(t)
			if (ny > 0) != (math.Sin(t) > 0) {
				nx, ny = -nx, -ny
			}
			mx, my := (cx+x)/2, (cy+y)/2
			b.WriteString(text(mx+nx*12, my-ny*12+5, "1", "label halo side-label", "middle"))
		}
	}
	for _, d := range u.Angles {
		x, y := px(float64(d))
		fmt.Fprintf(&b, `<circle class="pt" cx="%s" cy="%s" r="4"/>`, num(x), num(y))
		var parts []string
		if u.LabelDegrees {
			parts = append(parts, fmt.Sprintf("%d°", d))
		}
		if u.LabelRadians {
			parts = append(parts, RadiansLabel(d))
		}
		if u.LabelCoords {
			parts = append(parts, ExactCoords(d))
		}
		if len(parts) == 0 {
			continue
		}
		a := float64(d) * math.Pi / 180
		tx, ty := cx+(r+12)*math.Cos(a), cy-(r+12)*math.Sin(a)+4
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
			ty -= 12 // angles on the x-axis: lift the label off the axis line
		}
		b.WriteString(text(tx, ty, strings.Join(parts, " "), "label halo small-label", anchor))
	}
	b.WriteString(`</svg>`)
	return b.String()
}

// arc draws a circular arc counterclockwise from angle a0 to a1 (degrees),
// with an arrowhead at the end.
func arc(cx, cy, r, a0, a1 float64, class string) string {
	if a1 == a0 {
		return ""
	}
	pt := func(deg float64) (float64, float64) {
		a := deg * math.Pi / 180
		return cx + r*math.Cos(a), cy - r*math.Sin(a)
	}
	x0, y0 := pt(a0)
	x1, y1 := pt(a1)
	large, sweep := 0, 0
	if math.Abs(a1-a0) > 180 {
		large = 1
	}
	if a1 < a0 {
		sweep = 1
	}
	s := fmt.Sprintf(`<path class="%s" d="M %s %s A %s %s 0 %d %d %s %s"/>`, class, num(x0), num(y0), num(r), num(r), large, sweep, num(x1), num(y1))
	bx, by := pt(a1 - math.Copysign(12, a1-a0))
	return s + arrowHead(bx, by, x1, y1, "head angle-head")
}

// AngleDiagram describes an angle in standard position: it starts on the
// positive x-axis and turns counterclockwise (clockwise if negative).
type AngleDiagram struct {
	Degrees float64
	Label   string // written beside the arc, such as "150°" or "5π/6"
	Circle  bool   // draw the circle the angle sweeps around
}

// SVG draws the angle.
func (a AngleDiagram) SVG() string {
	const cx, cy, r, size = 150.0, 140.0, 95.0, 300.0
	var b strings.Builder
	b.WriteString(svgOpen("angle", size, 280, "angle in standard position"))
	fmt.Fprintf(&b, `<line class="axis" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(cx-r-25), num(cy), num(cx+r+25), num(cy))
	fmt.Fprintf(&b, `<line class="axis" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(cx), num(cy+r+25), num(cx), num(cy-r-25))
	if a.Circle {
		fmt.Fprintf(&b, `<circle class="circle faint" cx="%s" cy="%s" r="%s"/>`, num(cx), num(cy), num(r))
	}
	t := a.Degrees * math.Pi / 180
	fmt.Fprintf(&b, `<line class="radius" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(cx), num(cy), num(cx+r), num(cy))
	fmt.Fprintf(&b, `<line class="radius" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(cx), num(cy), num(cx+r*math.Cos(t)), num(cy-r*math.Sin(t)))
	b.WriteString(arc(cx, cy, 34, 0, a.Degrees, "mark angle-arc"))
	mid := t / 2
	lx, ly, anchor := cx+56*math.Cos(mid), cy-56*math.Sin(mid)+4, "middle"
	switch {
	case math.Abs(math.Cos(mid)) < 0.2: // halfway falls on the y-axis (90°, 180°): sit beside it
		lx, anchor = cx+8, "start"
	case math.Abs(math.Sin(mid)) < 0.2: // halfway falls on the x-axis: sit above it
		ly -= 12
	}
	b.WriteString(text(lx, ly, a.Label, "label halo angle-label", anchor))
	b.WriteString(text(cx+r+4, cy+16, "initial side", "caption-text", "end"))
	b.WriteString(`</svg>`)
	return b.String()
}

// RadianDiagram shows what one radian is: the angle whose arc is exactly as
// long as the radius.
func RadianDiagram() string {
	const cx, cy, r = 130.0, 130.0, 95.0
	var b strings.Builder
	b.WriteString(svgOpen("radian", 300, 260, "one radian"))
	fmt.Fprintf(&b, `<circle class="circle faint" cx="%s" cy="%s" r="%s"/>`, num(cx), num(cy), num(r))
	deg := 180 / math.Pi
	t := 1.0
	ex, ey := cx+r*math.Cos(t), cy-r*math.Sin(t)
	fmt.Fprintf(&b, `<line class="radius" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(cx), num(cy), num(cx+r), num(cy))
	fmt.Fprintf(&b, `<line class="radius" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(cx), num(cy), num(ex), num(ey))
	fmt.Fprintf(&b, `<path class="arc-hl" d="M %s %s A %s %s 0 0 0 %s %s"/>`, num(cx+r), num(cy), num(r), num(r), num(ex), num(ey))
	b.WriteString(arc(cx, cy, 30, 0, deg, "mark angle-arc"))
	b.WriteString(text(cx+r/2, cy+16, "r", "label side-label", "middle"))
	b.WriteString(text((cx+ex)/2-8, (cy+ey)/2, "r", "label side-label", "end"))
	b.WriteString(text(cx+(r+12)*math.Cos(0.5), cy-(r+12)*math.Sin(0.5), "arc = r", "label arc-label", "start"))
	b.WriteString(text(cx+44, cy-14, "1 rad", "label halo angle-label", "start"))
	b.WriteString(`</svg>`)
	return b.String()
}
