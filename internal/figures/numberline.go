package figures

// Number lines: integers, solution sets of inequalities, and distances.

import (
	"fmt"
	"math"
	"strings"
)

// NumberLine is a horizontal number line from min to max. Make one with
// NewNumberLine, add dots, shading and jumps, then call SVG.
type NumberLine struct {
	min, max int
	under    []string // drawn before the ticks
	over     []string // drawn after the ticks
	LabelAll bool     // label every integer (default: every one if there are 16 or fewer, else every other)
	tall     bool     // something (a jump or a label) is drawn above the line
}

const (
	nlWidth  = 340.0
	nlMargin = 24.0
	nlAxisY  = 62.0 // room above the line for jumps and labels
	nlHeight = 92.0
)

// NewNumberLine makes a number line showing the integers min through max.
func NewNumberLine(min, max int) *NumberLine { return &NumberLine{min: min, max: max} }

func (n *NumberLine) x(v float64) float64 {
	return nlMargin + (v-float64(n.min))/float64(n.max-n.min)*(nlWidth-2*nlMargin)
}

// Dot marks a number: filled if it is included, hollow if not. label, if
// given, is written above the dot.
func (n *NumberLine) Dot(v float64, closed bool, label string) *NumberLine {
	n.over = append(n.over, endDot(n.x(v), nlAxisY, closed))
	if label != "" {
		n.over = append(n.over, text(n.x(v), nlAxisY-12, label, "label halo", "middle"))
		n.tall = true
	}
	return n
}

// Shade colours the line from a to b, the numbers in a solution set. Use
// math.Inf(-1) or math.Inf(1) for a side that goes on forever (drawn with an
// arrow); a finite end gets a filled or hollow dot as closedA / closedB say.
func (n *NumberLine) Shade(a, b float64, closedA, closedB bool) *NumberLine {
	left, right := n.x(math.Max(a, float64(n.min)-0.6)), n.x(math.Min(b, float64(n.max)+0.6))
	n.under = append(n.under, fmt.Sprintf(`<line class="interval" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(left), num(nlAxisY), num(right), num(nlAxisY)))
	if math.IsInf(a, -1) {
		n.over = append(n.over, arrowHead(left+10, nlAxisY, left-2, nlAxisY, "head interval-head"))
	} else {
		n.over = append(n.over, endDot(n.x(a), nlAxisY, closedA))
	}
	if math.IsInf(b, 1) {
		n.over = append(n.over, arrowHead(right-10, nlAxisY, right+2, nlAxisY, "head interval-head"))
	} else {
		n.over = append(n.over, endDot(n.x(b), nlAxisY, closedB))
	}
	return n
}

// Jump draws a curved arrow above the line from a to b, labelled in the
// middle: a step of +5, or a distance of 3.
func (n *NumberLine) Jump(a, b float64, label string, pen Pen) *NumberLine {
	n.tall = true
	x1, x2 := n.x(a), n.x(b)
	h := math.Min(34, 10+math.Abs(x2-x1)*0.25)
	mx := (x1 + x2) / 2
	n.over = append(n.over, fmt.Sprintf(`<path class="%s" d="M %s %s Q %s %s %s %s"/>`, pen, num(x1), num(nlAxisY-4), num(mx), num(nlAxisY-4-2*h), num(x2), num(nlAxisY-4)))
	// the arrowhead follows the curve's direction at its end
	n.over = append(n.over, arrowHead(mx+(x2-mx)*0.5, nlAxisY-4-h, x2, nlAxisY-4, "head "+string(pen)))
	if label != "" {
		n.over = append(n.over, text(mx, nlAxisY-8-h, label, "label halo jump-label "+string(pen), "middle"))
	}
	return n
}

// SVG draws the number line.
func (n *NumberLine) SVG(label string) string {
	var b strings.Builder
	top := 0.0
	if !n.tall {
		top = nlAxisY - 16 // nothing above the line: don't leave an empty band
	}
	b.WriteString(svgOpenCropped("numberline", nlWidth, nlHeight, top, label))
	b.WriteString(strings.Join(n.under, ""))
	fmt.Fprintf(&b, `<line class="axis" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(nlMargin-14), num(nlAxisY), num(nlWidth-nlMargin+14), num(nlAxisY))
	b.WriteString(arrowHead(nlWidth-nlMargin+6, nlAxisY, nlWidth-nlMargin+16, nlAxisY, "head axis-head"))
	b.WriteString(arrowHead(nlMargin-6, nlAxisY, nlMargin-16, nlAxisY, "head axis-head"))
	every := 1
	if !n.LabelAll && n.max-n.min > 16 {
		every = 2
	}
	for i := n.min; i <= n.max; i++ {
		x := n.x(float64(i))
		tick := 5.0
		if i == 0 {
			tick = 8
		}
		fmt.Fprintf(&b, `<line class="axis" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(x), num(nlAxisY-tick), num(x), num(nlAxisY+tick))
		if i%every == 0 {
			b.WriteString(text(x, nlAxisY+22, minus(i), "tick nl-tick", "middle"))
		}
	}
	b.WriteString(strings.Join(n.over, ""))
	b.WriteString(`</svg>`)
	return b.String()
}
