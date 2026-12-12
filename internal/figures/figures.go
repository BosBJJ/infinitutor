// Package figures draws the pictures that go with lessons, problems and
// worked solutions: coordinate planes (plane.go), number lines
// (numberline.go), triangles, circles and angles (geometry.go), and models
// such as function machines, fraction bars and area boxes (models.go).
//
// Every figure is an SVG string. Colours come from CSS classes in the
// frontend's style.css, so figures match the rest of the app. Labels are
// plain text; use Unicode for symbols (θ, π, √, ², −).
package figures

import (
	"fmt"
	"html"
	"strings"
)

// Pen is how a line or curve is drawn. Each pen is a CSS class.
type Pen string

const (
	PenMain   Pen = "pen-main"   // the thing being studied (blue)
	PenSecond Pen = "pen-second" // a second graph to compare (orange)
	PenThird  Pen = "pen-third"  // a third graph (purple)
	PenParent Pen = "pen-parent" // a parent or "before" graph (grey, dashed)
	PenGuide  Pen = "pen-guide"  // helper lines such as an axis of symmetry (dashed)
	PenRise   Pen = "pen-rise"   // vertical change in a slope triangle (green)
	PenRun    Pen = "pen-run"    // horizontal change in a slope triangle (orange)
)

// Figure wraps an SVG with an optional caption, ready to drop into HTML.
func Figure(svg, caption string) string {
	if caption == "" {
		return `<figure class="fig">` + svg + `</figure>`
	}
	return `<figure class="fig">` + svg + `<figcaption>` + caption + `</figcaption></figure>`
}

// Row places several figures side by side (they wrap on narrow screens).
func Row(figs ...string) string {
	return `<div class="fig-row">` + strings.Join(figs, "") + `</div>`
}

// svgOpen starts an SVG that scales down on narrow screens.
func svgOpen(class string, w, h float64, label string) string {
	return fmt.Sprintf(`<svg class="figure-svg %s" viewBox="0 0 %s %s" width="%s" height="%s" role="img" aria-label="%s">`,
		class, num(w), num(h), num(w), num(h), html.EscapeString(label))
}

// svgOpenCropped is svgOpen for a drawing whose top `top` pixels are empty and left off.
func svgOpenCropped(class string, w, h, top float64, label string) string {
	return fmt.Sprintf(`<svg class="figure-svg %s" viewBox="0 %s %s %s" width="%s" height="%s" role="img" aria-label="%s">`,
		class, num(top), num(w), num(h-top), num(w), num(h-top), html.EscapeString(label))
}

// text draws a label. anchor is start, middle or end.
func text(x, y float64, s, class, anchor string) string {
	if anchor == "" {
		anchor = "start"
	}
	return fmt.Sprintf(`<text class="%s" x="%s" y="%s" text-anchor="%s">%s</text>`, class, num(x), num(y), anchor, html.EscapeString(s))
}

// arrowHead draws a small filled triangle pointing from (x1,y1) towards (x2,y2), tip at (x2,y2).
func arrowHead(x1, y1, x2, y2 float64, class string) string {
	dx, dy := x2-x1, y2-y1
	l := hypot(dx, dy)
	if l == 0 {
		return ""
	}
	ux, uy := dx/l, dy/l
	const size = 8
	bx, by := x2-ux*size, y2-uy*size
	px, py := -uy*size*0.5, ux*size*0.5
	return fmt.Sprintf(`<polygon class="%s" points="%s,%s %s,%s %s,%s"/>`, class,
		num(x2), num(y2), num(bx+px), num(by+py), num(bx-px), num(by-py))
}

// num prints a coordinate compactly.
func num(f float64) string {
	s := fmt.Sprintf("%.1f", f)
	s = strings.TrimSuffix(s, ".0")
	if s == "-0" {
		s = "0"
	}
	return s
}
