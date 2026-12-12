package figures

// Sign charts for quadratic and rational inequalities: a number line split at
// the numbers where an expression can change sign, with the sign of each
// piece written above it.

import "fmt"

// RegionSigns writes the sign of an expression, "+" or "−", above each piece of
// the number line between the boundary numbers (given smallest first). The
// first sign is for the piece left of the first boundary, the last for the
// piece right of the last one. Plus signs are green and minus signs orange.
func (n *NumberLine) RegionSigns(boundaries []float64, signs []string) *NumberLine {
	n.tall = true
	edges := append([]float64{float64(n.min) - 0.5}, boundaries...)
	edges = append(edges, float64(n.max)+0.5)
	for i, sign := range signs {
		if i+1 >= len(edges) {
			break
		}
		middle := (edges[i] + edges[i+1]) / 2
		class := "label halo rise-label"
		if sign == "−" || sign == "-" {
			sign = "−"
			class = "label halo run-label"
		}
		// drawn larger and bolder than ordinary labels so the signs read at a glance
		n.over = append(n.over, fmt.Sprintf(`<text class="%s" x="%s" y="%s" text-anchor="middle" style="font-size:20px;font-weight:700">%s</text>`, class, num(n.x(middle)), num(nlAxisY-16), sign))
	}
	return n
}
