package figures

// Models that make an idea concrete: function machines, fraction bars, area
// boxes, a square for square roots, and a hundred-square grid for percents.

import (
	"fmt"
	"strings"
)

// Machine draws a function as a machine: values[0] goes in, rules[0] turns it
// into values[1], and so on, so two rules show a composition. Pass one more
// value than rules, such as Machine([]string{"3", "7"}, []string{"f(x) = 2x + 1"}).
func Machine(values, rules []string) string {
	const boxW, boxH, valW, gap, y = 118.0, 50.0, 46.0, 30.0, 18.0
	width := float64(len(values))*valW + float64(len(rules))*(boxW+2*gap) + 16
	var b strings.Builder
	b.WriteString(svgOpen("machine", width, boxH+2*y, "function machine"))
	x := 8.0
	for i, v := range values {
		b.WriteString(text(x+valW/2, y+boxH/2+6, v, "label machine-value", "middle"))
		x += valW
		if i == len(rules) {
			break
		}
		fmt.Fprintf(&b, `<line class="flow" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(x), num(y+boxH/2), num(x+gap-4), num(y+boxH/2))
		b.WriteString(arrowHead(x, y+boxH/2, x+gap, y+boxH/2, "head flow-head"))
		x += gap
		fmt.Fprintf(&b, `<rect class="machine-box" x="%s" y="%s" width="%s" height="%s" rx="10"/>`, num(x), num(y), num(boxW), num(boxH))
		b.WriteString(text(x+boxW/2, y+boxH/2+5, rules[i], "label machine-rule", "middle"))
		x += boxW
		fmt.Fprintf(&b, `<line class="flow" x1="%s" y1="%s" x2="%s" y2="%s"/>`, num(x), num(y+boxH/2), num(x+gap-4), num(y+boxH/2))
		b.WriteString(arrowHead(x, y+boxH/2, x+gap, y+boxH/2, "head flow-head"))
		x += gap
	}
	b.WriteString(text(8+valW/2, y-4, "input", "caption-text", "middle"))
	b.WriteString(text(x-valW/2, y-4, "output", "caption-text", "middle"))
	b.WriteString(`</svg>`)
	return b.String()
}

// Bar is one fraction bar: Parts equal pieces, the first Shaded of them coloured.
type Bar struct {
	Parts, Shaded int
	Label         string // written to the right, such as "3/4"
	Pen           Pen    // colour of the shaded pieces; empty for the main colour
}

// FractionBars draws bars of the same length, one under another, so equal
// fractions line up: 6/8 and 3/4 shade the same amount.
func FractionBars(bars ...Bar) string {
	const w, h, gap, left = 240.0, 30.0, 12.0, 8.0
	height := float64(len(bars))*(h+gap) + gap
	var b strings.Builder
	b.WriteString(svgOpen("bars", left+w+80, height, "fraction bars"))
	for i, bar := range bars {
		y := gap + float64(i)*(h+gap)
		pw := w / float64(bar.Parts)
		pen := bar.Pen
		if pen == "" {
			pen = PenMain
		}
		for k := 0; k < bar.Parts; k++ {
			class := "bar-piece"
			if k < bar.Shaded {
				class += " filled " + string(pen)
			}
			fmt.Fprintf(&b, `<rect class="%s" x="%s" y="%s" width="%s" height="%s"/>`, class, num(left+float64(k)*pw), num(y), num(pw), num(h))
		}
		b.WriteString(text(left+w+12, y+h/2+6, bar.Label, "label bar-label", "start"))
	}
	b.WriteString(`</svg>`)
	return b.String()
}

// AreaModel draws a multiplication box: column headings across the top, row
// headings down the left, and each cell's product inside. It shows why
// (x + 2)(x + 3) has four pieces: x², 3x, 2x and 6.
func AreaModel(cols, rows []string, cells [][]string) string {
	const cw, ch, head = 78.0, 50.0, 40.0
	w := head + float64(len(cols))*cw + 8
	h := head + float64(len(rows))*ch + 8
	var b strings.Builder
	b.WriteString(svgOpen("area", w, h, "area model"))
	for j, c := range cols {
		b.WriteString(text(head+float64(j)*cw+cw/2, head-12, c, "label area-head", "middle"))
	}
	for i, r := range rows {
		b.WriteString(text(head-10, head+float64(i)*ch+ch/2+6, r, "label area-head", "end"))
		for j := range cols {
			x, y := head+float64(j)*cw, head+float64(i)*ch
			fmt.Fprintf(&b, `<rect class="area-cell tone%d" x="%s" y="%s" width="%s" height="%s"/>`, (i+j)%2, num(x), num(y), num(cw), num(ch))
			if i < len(cells) && j < len(cells[i]) {
				b.WriteString(text(x+cw/2, y+ch/2+6, cells[i][j], "label area-text", "middle"))
			}
		}
	}
	b.WriteString(`</svg>`)
	return b.String()
}

// SquareArea draws an n × n square split into unit squares, with its side and
// area labelled: the picture behind "√49 = 7".
func SquareArea(n int, sideLabel, areaLabel string) string {
	cell := 150.0 / float64(n)
	const left, top = 30.0, 12.0
	size := cell * float64(n)
	var b strings.Builder
	b.WriteString(svgOpen("square", left+size+110, top+size+34, "square"))
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			fmt.Fprintf(&b, `<rect class="bar-piece filled pen-main" x="%s" y="%s" width="%s" height="%s"/>`, num(left+float64(j)*cell), num(top+float64(i)*cell), num(cell), num(cell))
		}
	}
	b.WriteString(text(left+size/2, top+size+22, sideLabel, "label side-label", "middle"))
	b.WriteString(text(left+size+10, top+size/2+5, areaLabel, "label side-label", "start"))
	b.WriteString(`</svg>`)
	return b.String()
}

// PercentGrid shades n squares of a 10 × 10 grid: n% of the whole.
func PercentGrid(n int, label string) string {
	const cell, left, top = 15.0, 8.0, 8.0
	var b strings.Builder
	b.WriteString(svgOpen("percent", left+10*cell+110, top+10*cell+16, "hundred-square grid"))
	for k := 0; k < 100; k++ {
		class := "bar-piece"
		if k < n {
			class += " filled pen-main"
		}
		fmt.Fprintf(&b, `<rect class="%s" x="%s" y="%s" width="%s" height="%s"/>`, class, num(left+float64(k%10)*cell), num(top+float64(k/10)*cell), num(cell), num(cell))
	}
	b.WriteString(text(left+10*cell+12, top+5*cell+5, label, "label bar-label", "start"))
	b.WriteString(`</svg>`)
	return b.String()
}
