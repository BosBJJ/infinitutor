package figures

// Extra models for the arithmetic lessons.

import (
	"fmt"
	"strings"
)

// FractionOfFraction draws "outerN/outerD of innerN/innerD" as a square. The
// square is cut into innerD columns and the first innerN are shaded orange:
// that is the inner fraction. It is also cut into outerD rows; where the first
// outerN rows cross the orange columns the cells turn blue: that is the outer
// fraction of the inner one. Counting cells shows the product: blue cells over
// all cells is (outerN × innerN) / (outerD × innerD). orangeLabel and
// blueLabel are written to the right, next to a colour swatch.
func FractionOfFraction(outerN, outerD, innerN, innerD int, orangeLabel, blueLabel string) string {
	const size, left, top = 150.0, 8.0, 8.0
	colW, rowH := size/float64(innerD), size/float64(outerD)
	var b strings.Builder
	b.WriteString(svgOpen("bars", left+size+190, top+size+10, "fraction of a fraction"))
	for row := 0; row < outerD; row++ {
		for col := 0; col < innerD; col++ {
			class := "bar-piece"
			switch {
			case col < innerN && row < outerN:
				class += " filled pen-main"
			case col < innerN:
				class += " filled pen-second"
			}
			fmt.Fprintf(&b, `<rect class="%s" x="%s" y="%s" width="%s" height="%s"/>`, class,
				num(left+float64(col)*colW), num(top+float64(row)*rowH), num(colW), num(rowH))
		}
	}
	swatch := func(y float64, pen Pen, label string) {
		fmt.Fprintf(&b, `<rect class="bar-piece filled %s" x="%s" y="%s" width="16" height="16"/>`, pen, num(left+size+14), num(y-12))
		b.WriteString(text(left+size+38, y+1, label, "label bar-label", "start"))
	}
	swatch(top+size/2-14, PenSecond, orangeLabel)
	swatch(top+size/2+18, PenMain, blueLabel)
	b.WriteString(`</svg>`)
	return b.String()
}
