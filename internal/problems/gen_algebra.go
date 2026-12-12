package problems

// Problem generators for lines & systems, polynomials & rational expressions,
// and quadratics. Steps are written for beginners, like those in gen_basic.go,
// and factoring problems end by multiplying back out as a check.

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/BosBJJ/infinitutor/internal/figures"
	"github.com/BosBJJ/infinitutor/internal/glossary"
	"github.com/BosBJJ/infinitutor/internal/mathfmt"
)

// parenIfNegative wraps an HTML term in parentheses when it starts with a minus sign.
func parenIfNegative(s string) string {
	if strings.HasPrefix(s, "−") {
		return "(" + s + ")"
	}
	return s
}

// fracInParensHTML renders a fraction, in parentheses when it is negative.
func fracInParensHTML(f mathfmt.Frac) string {
	if f.N < 0 {
		return "(" + mathfmt.FractionHTML(f) + ")"
	}
	return mathfmt.FractionHTML(f)
}

func subscriptedVarHTML(name, i string) string { return mathfmt.VarHTML(name) + "<sub>" + i + "</sub>" }

func GenSlopePoints(r *rand.Rand) Problem {
	x1, x2 := randInt(r, -9, 9), randInt(r, -9, 9)
	for x2 == x1 {
		x2 = randInt(r, -9, 9)
	}
	y1, y2 := randInt(r, -9, 9), randInt(r, -9, 9)
	sl := mathfmt.NewFrac(y2-y1, x2-x1)
	dy, dx := y2-y1, x2-x1
	var p Problem
	p.Prompt = "Find the slope of the line through " + mathfmt.MathHTML(mathfmt.PointHTML(x1, y1)) + " and " + mathfmt.MathHTML(mathfmt.PointHTML(x2, y2)) + "."
	p.Steps = []string{
		"The " + glossary.Term("slope") + " is the change in " + mathfmt.MathHTML(mathfmt.VarHTML("y")) + " divided by the change in " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + ": " +
			mathfmt.MathHTML(mathfmt.VarHTML("m")+" = "+mathfmt.StackedFractionHTML(subscriptedVarHTML("y", "2")+" − "+subscriptedVarHTML("y", "1"), subscriptedVarHTML("x", "2")+" − "+subscriptedVarHTML("x", "1"))),
		"Call " + mathfmt.MathHTML(mathfmt.PointHTML(x1, y1)) + " the first point and " + mathfmt.MathHTML(mathfmt.PointHTML(x2, y2)) + " the second, so " +
			mathfmt.MathHTML(subscriptedVarHTML("x", "1")+" = "+mathfmt.NumHTML(x1)) + ", " + mathfmt.MathHTML(subscriptedVarHTML("y", "1")+" = "+mathfmt.NumHTML(y1)) + ", " + mathfmt.MathHTML(subscriptedVarHTML("x", "2")+" = "+mathfmt.NumHTML(x2)) + ", " + mathfmt.MathHTML(subscriptedVarHTML("y", "2")+" = "+mathfmt.NumHTML(y2)) + ".",
		"Change in " + mathfmt.MathHTML(mathfmt.VarHTML("y")) + " (subtract the " + mathfmt.MathHTML(mathfmt.VarHTML("y")) + "-values): " + mathfmt.MathHTML(mathfmt.NumHTML(y2)+" − "+mathfmt.NumInParensHTML(y1)+" = "+mathfmt.NumHTML(dy)),
		"Change in " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + " (subtract the " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + "-values in the same order): " + mathfmt.MathHTML(mathfmt.NumHTML(x2)+" − "+mathfmt.NumInParensHTML(x1)+" = "+mathfmt.NumHTML(dx)),
	}
	last := "Divide: " + mathfmt.MathHTML(mathfmt.VarHTML("m")+" = "+mathfmt.StackedFractionHTML(mathfmt.NumHTML(dy), mathfmt.NumHTML(dx)))
	if sl.N != dy || sl.D != dx {
		last += ", which simplifies to " + mathfmt.MathHTML(mathfmt.FractionHTML(sl)) + " (divide top and bottom by the same number; a minus sign on the bottom moves to the front)"
	}
	if dy == 0 {
		last += ". A slope of 0 means the line is flat (horizontal)"
	}
	p.Steps = append(p.Steps, last+"."+figures.Figure(twoPointSlopeFigure(x1, y1, x2, y2),
		"From the first point, the run goes across to the second point's x-value and the rise goes up or down to its y-value."))
	return fractionAnswer(p, sl, true)
}

// twoPointSlopeFigure graphs the line through two points with its run and
// rise drawn from the first point to the second, both points labelled.
func twoPointSlopeFigure(x1, y1, x2, y2 int) string {
	pl := squarePlaneAround(14, [2]float64{float64(x1), float64(y1)}, [2]float64{float64(x2), float64(y2)})
	pl.LineThrough(float64(x1), float64(y1), float64(x2), float64(y2), figures.PenMain)
	pl.SlopeTriangle(float64(x1), float64(y1), float64(x2), float64(y2),
		"run "+minusForLabel(strconv.Itoa(x2-x1)), "rise "+minusForLabel(strconv.Itoa(y2-y1)))
	// Put each label in the corner that the line, the arrows and the
	// run/rise labels leave free.
	var firstPos, secondPos string
	switch {
	case x2 > x1 && y2 >= y1:
		firstPos, secondPos = "nw", "nw"
	case x2 > x1:
		firstPos, secondPos = "sw", "sw"
	case y2 >= y1:
		firstPos, secondPos = "ne", "ne"
	default:
		firstPos, secondPos = "se", "se"
	}
	pl.Point(float64(x1), float64(y1), coordinateLabel(x1, y1), firstPos)
	pl.Point(float64(x2), float64(y2), coordinateLabel(x2, y2), secondPos)
	return pl.SVG("line through two points with the run and rise between them")
}

// slopeGraph draws the line through two lattice points on a −7…7 grid, with
// the points marked; withTriangle adds the run and rise between them.
func slopeGraph(x1, y1, x2, y2 int, withTriangle bool) string {
	pl := figures.NewPlane(-7, 7, -7, 7)
	pl.LineThrough(float64(x1), float64(y1), float64(x2), float64(y2), figures.PenMain)
	if withTriangle {
		pl.SlopeTriangle(float64(x1), float64(y1), float64(x2), float64(y2),
			"run "+strconv.Itoa(x2-x1), "rise "+strings.ReplaceAll(strconv.Itoa(y2-y1), "-", "−"))
	}
	pl.Point(float64(x1), float64(y1), "", "").Point(float64(x2), float64(y2), "", "")
	return pl.SVG("graph of a line through two marked points")
}

func GenSlopeGraph(r *rand.Rand) Problem {
	q, pp := randInt(r, 1, 4), randNonZero(r, -5, 5)
	x1 := randInt(r, -5, 5-q)
	lo, hi := -5, 5-pp
	if pp < 0 {
		lo, hi = -5-pp, 5
	}
	y1 := randInt(r, lo, hi)
	x2, y2 := x1+q, y1+pp
	sl := mathfmt.NewFrac(pp, q)
	dir := "up"
	if pp < 0 {
		dir = "down"
	}
	var p Problem
	p.Prompt = "Find the slope of the line shown. The marked points have integer coordinates." + figures.Figure(slopeGraph(x1, y1, x2, y2, false), "")
	p.Steps = []string{
		"Read the two marked points (count grid squares from the axes): " + mathfmt.MathHTML(mathfmt.PointHTML(x1, y1)) + " on the left and " + mathfmt.MathHTML(mathfmt.PointHTML(x2, y2)) + " on the right.",
		"<b>Rise</b> (how far up or down): the height goes from " + mathfmt.MathHTML(mathfmt.NumHTML(y1)) + " to " + mathfmt.MathHTML(mathfmt.NumHTML(y2)) + ", which is " + fmt.Sprintf("%d %s", mathfmt.AbsInt(pp), dir) + ", so the rise is " + mathfmt.MathHTML(mathfmt.NumHTML(pp)) + ". Going down counts as negative.",
		"<b>Run</b> (how far to the right): from " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(x1)) + " to " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(x2)) + " is " + mathfmt.MathHTML(mathfmt.NumHTML(q)) + ".",
		"The " + glossary.Term("slope") + " is " + glossary.Term("rise_run") + ": " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("rise", "run")+" = "+mathfmt.StackedFractionHTML(mathfmt.NumHTML(pp), mathfmt.NumHTML(q))+" = "+mathfmt.FractionHTML(sl)) + "." +
			figures.Figure(slopeGraph(x1, y1, x2, y2, true), "Run across first, then rise up (or down) to reach the second point."),
	}
	if pp < 0 {
		p.Steps = append(p.Steps, "Sanity check: the line goes downhill from left to right, so a negative slope makes sense.")
	} else {
		p.Steps = append(p.Steps, "Sanity check: the line goes uphill from left to right, so a positive slope makes sense.")
	}
	return fractionAnswer(p, sl, true)
}

func lineEquationAnswer(p Problem, mm, b mathfmt.Frac) Problem {
	p.Hint = "Enter the equation in slope-intercept form, e.g. y = 2/3x - 4."
	return expressionAnswer(p, mathfmt.SlopeInterceptText(mm, b, "x"), mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.SlopeInterceptHTML(mm, b, "x")))
}

// findInterceptSteps explains finding b from a slope and a point.
func findInterceptSteps(mm mathfmt.Frac, x0, y0 int) (steps []string, b mathfmt.Frac) {
	prod := mm.Mul(mathfmt.IntFrac(x0))
	b = mathfmt.IntFrac(y0).Sub(prod)
	solveForB := ". Subtract " + mathfmt.MathHTML(fracInParensHTML(prod)) + " from both sides to get " + mathfmt.MathHTML(mathfmt.VarHTML("b")) + " alone: " + mathfmt.MathHTML(mathfmt.VarHTML("b")+" = "+mathfmt.NumHTML(y0)+" − "+fracInParensHTML(prod)+" = "+mathfmt.FractionHTML(b)) + "."
	if prod.IsZero() {
		solveForB = ". Adding 0 changes nothing, so " + mathfmt.MathHTML(mathfmt.VarHTML("b")+" = "+mathfmt.FractionHTML(b)) + "."
	}
	steps = []string{
		"Put the point " + mathfmt.MathHTML(mathfmt.PointHTML(x0, y0)) + " into " + mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.VarHTML("m")+mathfmt.VarHTML("x")+" + "+mathfmt.VarHTML("b")) + ". It means " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(x0)) + " and " + mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.NumHTML(y0)) + ": " +
			mathfmt.MathHTML(mathfmt.NumHTML(y0)+" = "+fracInParensHTML(mm)+" · "+mathfmt.NumInParensHTML(x0)+" + "+mathfmt.VarHTML("b")),
		"Multiply: " + mathfmt.MathHTML(fracInParensHTML(mm)+" · "+mathfmt.NumInParensHTML(x0)+" = "+mathfmt.FractionHTML(prod)) + ", so " + mathfmt.MathHTML(mathfmt.NumHTML(y0)+" = "+mathfmt.FractionHTML(prod)+" + "+mathfmt.VarHTML("b")) + solveForB,
	}
	return steps, b
}

func GenLineEq(r *rand.Rand) Problem {
	if r.IntN(3) == 0 {
		return lineEquationFromGraph(r)
	}
	q, pp := randInt(r, 1, 3), randNonZero(r, -6, 6)
	mm := mathfmt.NewFrac(pp, q)
	x1, y1 := randInt(r, -6, 6), randInt(r, -8, 8)
	k := pickOne(r, 1, -1, 2)
	x2, y2 := x1+mm.D*k, y1+mm.N*k
	var p Problem
	p.Prompt = "Find the equation of the line through " + mathfmt.MathHTML(mathfmt.PointHTML(x1, y1)) + " and " + mathfmt.MathHTML(mathfmt.PointHTML(x2, y2)) + ". Write it in the form " + mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.VarHTML("m")+mathfmt.VarHTML("x")+" + "+mathfmt.VarHTML("b")) + "."
	p.Steps = []string{
		"Every line can be written " + mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.VarHTML("m")+mathfmt.VarHTML("x")+" + "+mathfmt.VarHTML("b")) + " (" + glossary.Term("slope_intercept") + "). We need two numbers: the slope " + mathfmt.MathHTML(mathfmt.VarHTML("m")) + " and the " + glossary.Term("y_intercept") + " " + mathfmt.MathHTML(mathfmt.VarHTML("b")) + ".",
		"Find the slope from the two points (change in " + mathfmt.MathHTML(mathfmt.VarHTML("y")) + " over change in " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + "): " +
			mathfmt.MathHTML(mathfmt.VarHTML("m")+" = "+mathfmt.StackedFractionHTML(mathfmt.NumHTML(y2)+" − "+mathfmt.NumInParensHTML(y1), mathfmt.NumHTML(x2)+" − "+mathfmt.NumInParensHTML(x1))+" = "+mathfmt.StackedFractionHTML(mathfmt.NumHTML(y2-y1), mathfmt.NumHTML(x2-x1))+" = "+mathfmt.FractionHTML(mm)),
	}
	bSteps, b := findInterceptSteps(mm, x1, y1)
	p.Steps = append(p.Steps, bSteps...)
	check := mm.Mul(mathfmt.IntFrac(x2)).Add(b)
	p.Steps = append(p.Steps,
		"Write the equation: "+mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.SlopeInterceptHTML(mm, b, "x"))+".",
		"Check with the other point "+mathfmt.MathHTML(mathfmt.PointHTML(x2, y2))+": "+mathfmt.MathHTML(fracInParensHTML(mm)+" · "+mathfmt.NumInParensHTML(x2)+plusFractionUnlessZero(b)+" = "+mathfmt.FractionHTML(check))+" ✓"+
			figures.Figure(lineThroughPointsFigure(mm, b, [][2]int{{x1, y1}, {x2, y2}}), "The line passes through both points and crosses the y-axis at b."),
	)
	return lineEquationAnswer(p, mm, b)
}

// lineThroughPointsFigure graphs y = mx + b with the given points labelled and,
// when it is in view, the y-intercept marked.
func lineThroughPointsFigure(m, b mathfmt.Frac, points [][2]int) string {
	var corners [][2]float64
	for _, pt := range points {
		corners = append(corners, [2]float64{float64(pt[0]), float64(pt[1])})
	}
	showIntercept := math.Abs(b.Float()) <= 12
	if showIntercept {
		corners = append(corners, [2]float64{0, b.Float()})
	}
	pl := squarePlaneAround(12, corners...)
	pl.Line(m.Float(), b.Float(), figures.PenMain)
	for _, pt := range points {
		if pt[0] == 0 && showIntercept {
			continue // labelled as the intercept below
		}
		pl.pointWithClearLabel(float64(pt[0]), float64(pt[1]), coordinateLabel(pt[0], pt[1]), m.Float())
	}
	if showIntercept {
		interceptPos := "ne" // right of the y-axis, clear of its tick numbers
		if m.N > 0 {
			interceptPos = "se"
		}
		pl.Point(0, b.Float(), "b = "+minusForLabel(mathfmt.FractionText(b)), interceptPos)
	}
	return pl.SVG("graph of " + lineEquationLabel(m, b))
}

// lineEquationFromGraph is the "write the equation of the line shown" version
// of line_eq: read b where the line crosses the y-axis, then count the slope.
func lineEquationFromGraph(r *rand.Rand) Problem {
	var run, rise, b int
	for {
		run, rise, b = randInt(r, 1, 4), randNonZero(r, -5, 5), randInt(r, -5, 5)
		if mathfmt.GCD(mathfmt.AbsInt(rise), run) == 1 && b+rise >= -6 && b+rise <= 6 {
			break
		}
	}
	m := mathfmt.NewFrac(rise, run)
	direction := "up"
	if rise < 0 {
		direction = "down"
	}
	var p Problem
	p.Prompt = "Write the equation of the line shown in the form " + mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.VarHTML("m")+mathfmt.VarHTML("x")+" + "+mathfmt.VarHTML("b")) + ". The marked points have integer coordinates." +
		figures.Figure(slopeGraph(0, b, run, b+rise, false), "")
	p.Steps = []string{
		"In " + mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.VarHTML("m")+mathfmt.VarHTML("x")+" + "+mathfmt.VarHTML("b")) + ", " + mathfmt.MathHTML(mathfmt.VarHTML("b")) + " is the " + glossary.Term("y_intercept") + ": the height where the line crosses the " + mathfmt.MathHTML(mathfmt.VarHTML("y")) + "-axis (the up-and-down axis). " +
			"Here the line crosses it at " + mathfmt.MathHTML(mathfmt.PointHTML(0, b)) + ", so " + mathfmt.MathHTML(mathfmt.VarHTML("b")+" = "+mathfmt.NumHTML(b)) + ".",
		"Find the " + glossary.Term("slope") + " by counting from " + mathfmt.MathHTML(mathfmt.PointHTML(0, b)) + " to the other marked point " + mathfmt.MathHTML(mathfmt.PointHTML(run, b+rise)) + ": " +
			mathfmt.MathHTML(mathfmt.NumHTML(run)) + " to the right (the run) and " + fmt.Sprintf("%d %s", mathfmt.AbsInt(rise), direction) + " (the rise, " + mathfmt.MathHTML(mathfmt.NumHTML(rise)) + "). " +
			"So " + mathfmt.MathHTML(mathfmt.VarHTML("m")+" = "+mathfmt.StackedFractionHTML("rise", "run")+" = "+mathfmt.StackedFractionHTML(mathfmt.NumHTML(rise), mathfmt.NumHTML(run))+" = "+mathfmt.FractionHTML(m)) + "." +
			figures.Figure(slopeGraph(0, b, run, b+rise, true), "Start where the line crosses the y-axis, run across, then rise to the next marked point."),
		"Put the two numbers in: " + mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.SlopeInterceptHTML(m, mathfmt.IntFrac(b), "x")) + ".",
	}
	return lineEquationAnswer(p, m, mathfmt.IntFrac(b))
}

func GenParallelPerp(r *rand.Rand) Problem {
	pp, q := randNonZero(r, -5, 5), randInt(r, 1, 4)
	mm := mathfmt.NewFrac(pp, q)
	b0 := randNonZero(r, -8, 8)
	x0, y0 := randInt(r, -6, 6), randInt(r, -6, 6)
	perp := r.IntN(2) == 0
	nm := mm
	word := "parallel"
	why := glossary.Term("parallel") + " never meet, so they must be exactly as steep as each other. The new line has the same slope: " + mathfmt.MathHTML(mathfmt.FractionHTML(nm)) + "."
	if perp {
		nm = mm.Recip().Neg()
		word = "perpendicular"
		why = glossary.Term("perpendicular") + " cross at a square corner. Their slopes are negative reciprocals: flip the fraction upside down and change its sign. Flipping " + mathfmt.MathHTML(mathfmt.FractionHTML(mm)) + " gives " + mathfmt.MathHTML(mathfmt.FractionHTML(mm.Recip())) + "; changing the sign gives " + mathfmt.MathHTML(mathfmt.FractionHTML(nm)) + ". (Check: " + mathfmt.MathHTML(fracInParensHTML(mm)+" × "+fracInParensHTML(nm)+" = −1") + ".)"
	}
	var p Problem
	p.Prompt = "Find the equation of the line " + word + " to " + mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.SlopeInterceptHTML(mm, mathfmt.IntFrac(b0), "x")) + " that passes through " + mathfmt.MathHTML(mathfmt.PointHTML(x0, y0)) + "."
	p.Steps = []string{
		"The given line is already in the form " + mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.VarHTML("m")+mathfmt.VarHTML("x")+" + "+mathfmt.VarHTML("b")) + ", so its " + glossary.Term("slope") + " is the number multiplying " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + ": " + mathfmt.MathHTML(mathfmt.FractionHTML(mm)) + ".",
		why,
	}
	bSteps, b := findInterceptSteps(nm, x0, y0)
	p.Steps = append(p.Steps, bSteps...)
	caption := "The new line (blue) runs alongside the given line (orange) without ever meeting it, and passes through " + mathfmt.MathHTML(mathfmt.PointHTML(x0, y0)) + "."
	if perp {
		caption = "The new line (blue) crosses the given line (orange) at a square corner and passes through " + mathfmt.MathHTML(mathfmt.PointHTML(x0, y0)) + "."
	}
	p.Steps = append(p.Steps, "Write the equation with the new slope and "+mathfmt.MathHTML(mathfmt.VarHTML("b"))+": "+mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.SlopeInterceptHTML(nm, b, "x"))+"."+
		figures.Figure(givenAndNewLineFigure(mm, mathfmt.IntFrac(b0), nm, b, x0, y0), caption))
	return lineEquationAnswer(p, nm, b)
}

// givenAndNewLineFigure graphs a given line (orange) and the new line (blue)
// through (x0, y0), on a square grid so square corners look square.
func givenAndNewLineFigure(givenM, givenB, newM, newB mathfmt.Frac, x0, y0 int) string {
	pl := squarePlaneAround(12, [2]float64{float64(x0), float64(y0)}, [2]float64{0, givenB.Float()})
	pl.Line(givenM.Float(), givenB.Float(), figures.PenSecond)
	pl.Line(newM.Float(), newB.Float(), figures.PenMain)
	pl.pointWithClearLabel(float64(x0), float64(y0), coordinateLabel(x0, y0), newM.Float())
	return pl.SVG("the given line and the new line through the given point")
}

func linearEquation2VarHTML(a, b, c int) string {
	return mathfmt.PolynomialHTML("x", a, 0) + signedTermHTML(b, "y") + " = " + mathfmt.NumHTML(c)
}

func GenSystems(r *rand.Rand) Problem {
	x, y := randInt(r, -8, 8), randInt(r, -8, 8)
	var a1, b1, a2, b2 int
	for {
		a1, b1, a2, b2 = randNonZero(r, -6, 6), randNonZero(r, -6, 6), randNonZero(r, -6, 6), randNonZero(r, -6, 6)
		if a1*b2-a2*b1 != 0 {
			break
		}
	}
	c1, c2 := a1*x+b1*y, a2*x+b2*y
	det := a1*b2 - a2*b1
	yTail := " and " + mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.NumHTML(y))
	if b1 == 1 {
		yTail = ""
	}
	var p Problem
	p.Prompt = "Solve the system of equations:<div class=\"system\">" + mathfmt.MathHTML(linearEquation2VarHTML(a1, b1, c1)) + "<br>" + mathfmt.MathHTML(linearEquation2VarHTML(a2, b2, c2)) + "</div>"
	p.Hint = "Enter the solution as an ordered pair (x, y)."
	p.Steps = []string{
		"We need the one " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + " and " + mathfmt.MathHTML(mathfmt.VarHTML("y")) + " that make <b>both</b> equations true (a " + glossary.Term("system") + "). Use " + glossary.Term("elimination") + ": make the " + mathfmt.MathHTML(mathfmt.VarHTML("y")) + "-terms match so they cancel.",
		"Multiply every term of the first equation by " + mathfmt.MathHTML(mathfmt.NumInParensHTML(b2)) + " and every term of the second by " + mathfmt.MathHTML(mathfmt.NumInParensHTML(b1)) + ". Both now have the same " + mathfmt.MathHTML(mathfmt.VarHTML("y")) + "-term:<br>" +
			mathfmt.MathHTML(linearEquation2VarHTML(a1*b2, b1*b2, c1*b2)) + "<br>" + mathfmt.MathHTML(linearEquation2VarHTML(a2*b1, b1*b2, c2*b1)),
		"Subtract the second new equation from the first. The " + mathfmt.MathHTML(mathfmt.VarHTML("y")) + "-terms cancel: " +
			mathfmt.MathHTML(mathfmt.PolynomialHTML("x", det, 0)+" = "+mathfmt.NumHTML(c1*b2)+" − "+mathfmt.NumInParensHTML(c2*b1)+" = "+mathfmt.NumHTML(c1*b2-c2*b1)),
		"Divide both sides by " + mathfmt.MathHTML(mathfmt.NumInParensHTML(det)) + ": " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(x)) + ".",
		"Put " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(x)) + " back into the first equation: " + mathfmt.MathHTML(mathfmt.NumHTML(a1)+"("+mathfmt.NumHTML(x)+")"+signedTermHTML(b1, "y")+" = "+mathfmt.NumHTML(c1)) +
			", so " + mathfmt.MathHTML(mathfmt.PolynomialHTML("y", b1, 0)+" = "+mathfmt.NumHTML(c1)+" − "+mathfmt.NumInParensHTML(a1*x)+" = "+mathfmt.NumHTML(c1-a1*x)) + yTail + ".",
		"Check in the second equation: " + mathfmt.MathHTML(mathfmt.NumHTML(a2)+"("+mathfmt.NumHTML(x)+") + "+mathfmt.NumInParensHTML(b2)+"("+mathfmt.NumHTML(y)+") = "+mathfmt.NumHTML(c2)) + " ✓ The solution is the " + glossary.Term("ordered_pair") + " " + mathfmt.MathHTML(mathfmt.PointHTML(x, y)) + ".",
	}
	p.Steps = append(p.Steps, "On a graph, each equation is a line, and the solution is the point where the two lines cross."+
		figures.Figure(systemOfLinesFigure(a1, b1, c1, a2, b2, c2, x, y),
			"The first equation is the blue line and the second is the orange line. They cross at "+mathfmt.MathHTML(mathfmt.PointHTML(x, y))+", the only point on both."))
	p.Kind = KindPoint
	p.Ans.Values = []float64{float64(x), float64(y)}
	p.Canonical = fmt.Sprintf("(%d, %d)", x, y)
	p.Display = mathfmt.MathHTML(mathfmt.PointHTML(x, y))
	return p
}

// systemOfLinesFigure graphs a·x + b·y = c for both equations of a system
// (b is never 0 here) and marks their crossing point (x, y).
func systemOfLinesFigure(a1, b1, c1, a2, b2, c2, x, y int) string {
	pl := squarePlaneAround(12, [2]float64{float64(x), float64(y)})
	pl.Line(-float64(a1)/float64(b1), float64(c1)/float64(b1), figures.PenMain)
	pl.Line(-float64(a2)/float64(b2), float64(c2)/float64(b2), figures.PenSecond)
	pl.pointWithClearLabel(float64(x), float64(y), coordinateLabel(x, y), -float64(a1)/float64(b1), -float64(a2)/float64(b2))
	return pl.SVG("two lines crossing at the solution")
}

// ================= Polynomials & Rational Expressions =================

func expandedPolynomialAnswer(p Problem, cs []int) Problem {
	p.Ans.Expanded = true
	return expressionAnswer(p, mathfmt.PolynomialText("x", cs...), mathfmt.MathHTML(mathfmt.PolynomialHTML("x", cs...)))
}

func GenPolyAddSub(r *rand.Rand) Problem {
	a := []int{randNonZero(r, -9, 9), randInt(r, -9, 9), randNonZero(r, -9, 9)}
	b := []int{randNonZero(r, -9, 9), randNonZero(r, -9, 9), randInt(r, -9, 9)}
	sub := r.IntN(2) == 0
	res := make([]int, 3)
	op := " + "
	for i := range res {
		if sub {
			res[i] = a[i] - b[i]
		} else {
			res[i] = a[i] + b[i]
		}
	}
	if sub {
		op = " − "
	}
	bb := b // second polynomial after handling the sign
	var p Problem
	p.Prompt = "Simplify: " + mathfmt.MathHTML("("+mathfmt.PolynomialHTML("x", a...)+")"+op+"("+mathfmt.PolynomialHTML("x", b...)+")")
	if sub {
		bb = []int{-b[0], -b[1], -b[2]}
		p.Steps = append(p.Steps, "Subtracting a "+glossary.Term("polynomial")+" means subtracting <b>every</b> one of its terms, so flip the sign of each term in the second parentheses: "+
			mathfmt.MathHTML(mathfmt.PolynomialHTML("x", a...)+" + ("+mathfmt.PolynomialHTML("x", bb...)+")"))
	} else {
		p.Steps = append(p.Steps, "We're adding, so the parentheses can simply be removed. Every sign stays the same.")
	}
	sumH := func(i int, pow []int) string {
		return mathfmt.MathHTML(mathfmt.PolynomialHTML("x", pow[0]*a[i], pow[1]*a[i], pow[2]*a[i]) + " + " + parenIfNegative(mathfmt.PolynomialHTML("x", pow[0]*bb[i], pow[1]*bb[i], pow[2]*bb[i])) + " = " + mathfmt.PolynomialHTML("x", pow[0]*res[i], pow[1]*res[i], pow[2]*res[i]))
	}
	p.Steps = append(p.Steps,
		"Group the "+glossary.Term("like_terms")+": "+mathfmt.MathHTML(mathfmt.VarPowerHTML("x", 2))+" terms together, "+mathfmt.MathHTML(mathfmt.VarHTML("x"))+" terms together, and plain numbers together. Add their "+glossary.Term("coefficient", "coefficients")+".",
		mathfmt.MathHTML(mathfmt.VarPowerHTML("x", 2))+" terms: "+sumH(0, []int{1, 0, 0})+"<br>"+mathfmt.MathHTML(mathfmt.VarHTML("x"))+" terms: "+sumH(1, []int{0, 1, 0})+"<br>Numbers: "+sumH(2, []int{0, 0, 1}),
		"Put them together: "+mathfmt.MathHTML(mathfmt.PolynomialHTML("x", res...))+".",
	)
	return expandedPolynomialAnswer(p, res)
}

func GenPolyMult(r *rand.Rand) Problem {
	var p Problem
	switch r.IntN(3) {
	case 0:
		a, b, c, d := randInt(r, 1, 5), randNonZero(r, -9, 9), randNonZero(r, -4, 5), randNonZero(r, -9, 9)
		res := []int{a * c, a*d + b*c, b * d}
		ax, cx := "("+mathfmt.PolynomialHTML("x", a, 0)+")", "("+mathfmt.PolynomialHTML("x", c, 0)+")"
		p.Prompt = "Multiply and simplify: " + mathfmt.MathHTML(mathfmt.BinomialHTML(a, "x", b)+mathfmt.BinomialHTML(c, "x", d))
		p.Steps = []string{
			"Every term in the first " + glossary.Term("binomial") + " must multiply every term in the second. " + glossary.Term("foil") + " is a checklist so none get missed: First, Outer, Inner, Last.",
			"First: " + mathfmt.MathHTML(ax+cx+" = "+mathfmt.PolynomialHTML("x", a*c, 0, 0)) + "<br>Outer: " + mathfmt.MathHTML(ax+"("+mathfmt.NumHTML(d)+") = "+mathfmt.PolynomialHTML("x", a*d, 0)) +
				"<br>Inner: " + mathfmt.MathHTML("("+mathfmt.NumHTML(b)+")"+cx+" = "+mathfmt.PolynomialHTML("x", b*c, 0)) + "<br>Last: " + mathfmt.MathHTML("("+mathfmt.NumHTML(b)+")("+mathfmt.NumHTML(d)+") = "+mathfmt.NumHTML(b*d)) +
				figures.Figure(productBoxFigure([]int{a, b}, []int{c, d}), "Each box is one product: its row times its column. Adding every box gives the answer."),
			"Add the four pieces: " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", a*c, 0, 0)+" + "+parenIfNegative(mathfmt.PolynomialHTML("x", a*d, 0))+" + "+parenIfNegative(mathfmt.PolynomialHTML("x", b*c, 0))+" + "+mathfmt.NumInParensHTML(b*d)),
			"The Outer and Inner pieces are " + glossary.Term("like_terms") + ", so combine them: " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", a*d, 0)+" + "+parenIfNegative(mathfmt.PolynomialHTML("x", b*c, 0))+" = "+mathfmt.PolynomialHTML("x", a*d+b*c, 0)) + ". Answer: " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", res...)) + ".",
		}
		return expandedPolynomialAnswer(p, res)
	case 1:
		a := randNonZero(r, -9, 9)
		res := []int{1, 2 * a, a * a}
		p.Prompt = "Expand: " + mathfmt.MathHTML(mathfmt.BinomialHTML(1, "x", a)+mathfmt.SuperscriptHTML("2"))
		p.Steps = []string{
			"Squaring means multiplying something by itself: " + mathfmt.MathHTML(mathfmt.BinomialHTML(1, "x", a)+mathfmt.SuperscriptHTML("2")+" = "+mathfmt.BinomialHTML(1, "x", a)+mathfmt.BinomialHTML(1, "x", a)) + ". (It is <b>not</b> just " + mathfmt.MathHTML(mathfmt.VarPowerHTML("x", 2)+" + "+mathfmt.NumHTML(a*a)) + ". That would skip the middle terms.)",
			"Use " + glossary.Term("foil") + ". First: " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" · "+mathfmt.VarHTML("x")+" = "+mathfmt.VarPowerHTML("x", 2)) + ", Outer: " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" · "+mathfmt.NumInParensHTML(a)+" = "+mathfmt.PolynomialHTML("x", a, 0)) +
				", Inner: " + mathfmt.MathHTML(mathfmt.NumInParensHTML(a)+" · "+mathfmt.VarHTML("x")+" = "+mathfmt.PolynomialHTML("x", a, 0)) + ", Last: " + mathfmt.MathHTML(mathfmt.NumInParensHTML(a)+" · "+mathfmt.NumInParensHTML(a)+" = "+mathfmt.NumHTML(a*a)) + "." +
				figures.Figure(productBoxFigure([]int{1, a}, []int{1, a}), "Squaring makes a square box with <b>two</b> middle boxes, not one. That's where the middle term comes from."),
			"Combine the two middle terms: " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", a, 0)+" + "+parenIfNegative(mathfmt.PolynomialHTML("x", a, 0))+" = "+mathfmt.PolynomialHTML("x", 2*a, 0)) + ". Answer: " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", res...)) + ".",
		}
		return expandedPolynomialAnswer(p, res)
	default:
		a, b, c := randNonZero(r, -5, 5), randNonZero(r, -5, 5), randNonZero(r, -6, 6)
		res := []int{1, b + a, c + a*b, a * c}
		p.Prompt = "Multiply and simplify: " + mathfmt.MathHTML(mathfmt.BinomialHTML(1, "x", a)+"("+mathfmt.PolynomialHTML("x", 1, b, c)+")")
		p.Steps = []string{
			"Each term in the first parentheses must multiply <b>every</b> term in the second. Do it one term at a time.",
			"Multiply " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + " by each term: " + mathfmt.MathHTML(mathfmt.VarHTML("x")+"("+mathfmt.PolynomialHTML("x", 1, b, c)+") = "+mathfmt.PolynomialHTML("x", 1, b, c, 0)),
			"Multiply " + mathfmt.MathHTML(mathfmt.NumInParensHTML(a)) + " by each term: " + mathfmt.MathHTML(mathfmt.NumInParensHTML(a)+"("+mathfmt.PolynomialHTML("x", 1, b, c)+") = "+mathfmt.PolynomialHTML("x", a, a*b, a*c)) +
				figures.Figure(productBoxFigure([]int{1, a}, []int{1, b, c}), "The top row is the x times each term, the bottom row is the "+mathfmt.MathHTML(mathfmt.NumInParensHTML(a))+" times each term. Boxes that share a slant (↙) hold like terms."),
			"Add the results and combine " + glossary.Term("like_terms") + ": " + mathfmt.MathHTML(mathfmt.VarPowerHTML("x", 2)) + " terms " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", b, 0, 0)+" + "+parenIfNegative(mathfmt.PolynomialHTML("x", a, 0, 0))+" = "+mathfmt.PolynomialHTML("x", b+a, 0, 0)) +
				", " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + " terms " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", c, 0)+" + "+parenIfNegative(mathfmt.PolynomialHTML("x", a*b, 0))+" = "+mathfmt.PolynomialHTML("x", c+a*b, 0)) + ".",
			"Answer: " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", res...)) + ".",
		}
		return expandedPolynomialAnswer(p, res)
	}
}

// productBoxFigure draws the area model for multiplying two polynomials given
// by their coefficients, highest power first: rowPoly down the left,
// colPoly across the top, and each box holding a row term times a column term.
func productBoxFigure(rowPoly, colPoly []int) string {
	termsOf := func(cs []int) []string {
		var terms []string
		for i, c := range cs {
			terms = append(terms, areaBoxTermText(c, len(cs)-1-i))
		}
		return terms
	}
	var cells [][]string
	for i, rc := range rowPoly {
		var row []string
		for j, cc := range colPoly {
			row = append(row, areaBoxTermText(rc*cc, (len(rowPoly)-1-i)+(len(colPoly)-1-j)))
		}
		cells = append(cells, row)
	}
	return figures.AreaModel(termsOf(colPoly), termsOf(rowPoly), cells)
}

func factoredFormAnswer(p Problem, expr, display string) Problem {
	p.Ans.Factored = true
	p.Ans.NoSimp = true
	p.Hint = "Enter the factored form, e.g. 3x(x+2) or (x-4)(x+1)."
	return expressionAnswer(p, expr, mathfmt.MathHTML(display))
}

// foilCheckHTML shows (ax + p)(bx + q) multiplied back out term by term.
func foilCheckHTML(a, pp, b, q int) string {
	return mathfmt.MathHTML(mathfmt.BinomialHTML(a, "x", pp)+mathfmt.BinomialHTML(b, "x", q)+" = "+mathfmt.PolynomialHTML("x", a*b, 0, 0)+" + "+parenIfNegative(mathfmt.PolynomialHTML("x", a*q, 0))+" + "+parenIfNegative(mathfmt.PolynomialHTML("x", pp*b, 0))+" + "+mathfmt.NumInParensHTML(pp*q)) +
		" = " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", a*b, a*q+pp*b, pp*q))
}

func GenGCF(r *rand.Rand) Problem {
	g := randInt(r, 2, 6)
	var pp, q int
	for {
		pp, q = randInt(r, 1, 6), randNonZero(r, -9, 9)
		if mathfmt.GCD(pp, q) == 1 {
			break
		}
	}
	e := 1 // power of x in the GCF
	if r.IntN(2) != 0 {
		e = 2
	}
	A, B := g*pp, g*q
	cs := []int{A, B, 0}
	if e == 2 {
		cs = []int{A, B, 0, 0}
	}
	gcfH := mathfmt.NumHTML(g) + mathfmt.VarPowerHTML("x", e)
	xPart := "Both terms contain " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + ": " + mathfmt.MathHTML(mathfmt.VarPowerHTML("x", 2)+" = "+mathfmt.VarHTML("x")+" · "+mathfmt.VarHTML("x")) + " and " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + ". The most " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + "'s they <b>both</b> have is one, so the " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + "-part is " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + "."
	if e == 2 {
		xPart = "Look at the " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + "'s: " + mathfmt.MathHTML(mathfmt.VarPowerHTML("x", 3)+" = "+mathfmt.VarHTML("x")+" · "+mathfmt.VarHTML("x")+" · "+mathfmt.VarHTML("x")) + " and " + mathfmt.MathHTML(mathfmt.VarPowerHTML("x", 2)+" = "+mathfmt.VarHTML("x")+" · "+mathfmt.VarHTML("x")) + ". The most they <b>both</b> have is two, so the " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + "-part is " + mathfmt.MathHTML(mathfmt.VarPowerHTML("x", 2)) + "."
	}
	why := fmt.Sprintf("%d = %d × %d and %d = %d × %d", A, g, pp, mathfmt.AbsInt(B), g, mathfmt.AbsInt(q))
	shareNote := "and " + mathfmt.MathHTML(mathfmt.NumHTML(pp)) + " and " + mathfmt.MathHTML(mathfmt.NumHTML(mathfmt.AbsInt(q))) + " have no common factor bigger than 1, so " + mathfmt.MathHTML(mathfmt.NumHTML(g)) + " is the biggest."
	if pp == 1 || mathfmt.AbsInt(q) == 1 {
		shareNote = "and nothing bigger than " + mathfmt.MathHTML(mathfmt.NumHTML(g)) + " divides both, so " + mathfmt.MathHTML(mathfmt.NumHTML(g)) + " is the biggest."
	}
	var p Problem
	p.Prompt = "Factor completely: " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", cs...))
	p.Steps = []string{
		"Look for the " + glossary.Term("gcf") + ": the biggest thing that divides evenly into <b>every</b> term. Find it in two parts: the number part and the " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + "-part.",
		"Number part: the " + glossary.Term("coefficient", "coefficients") + " are " + mathfmt.MathHTML(mathfmt.NumHTML(A)) + " and " + mathfmt.MathHTML(mathfmt.NumHTML(B)) + ". " + why + ", " + shareNote,
		xPart,
		"So the GCF is " + mathfmt.MathHTML(gcfH) + ". Divide each term by it: " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", append([]int{A}, make([]int, e+1)...)...)+" ÷ "+gcfH+" = "+mathfmt.PolynomialHTML("x", pp, 0)) +
			" and " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", append([]int{B}, make([]int, e)...)...)+" ÷ "+gcfH+" = "+mathfmt.NumHTML(q)) + ".",
		"Write the GCF in front and the leftovers inside parentheses: " + mathfmt.MathHTML(gcfH+mathfmt.BinomialHTML(pp, "x", q)) + ".",
		"Check by multiplying back out (" + glossary.Term("distribute", "distribute") + " the GCF): " + mathfmt.MathHTML(gcfH+" · "+mathfmt.PolynomialHTML("x", pp, 0)+" = "+mathfmt.PolynomialHTML("x", append([]int{A}, make([]int, e+1)...)...)) +
			" and " + mathfmt.MathHTML(gcfH+" · "+mathfmt.NumInParensHTML(q)+" = "+mathfmt.PolynomialHTML("x", append([]int{B}, make([]int, e)...)...)) + " ✓",
	}
	if e == 1 {
		return factoredFormAnswer(p, fmt.Sprintf("%dx%s", g, mathfmt.BinomialText(pp, "x", q)), gcfH+mathfmt.BinomialHTML(pp, "x", q))
	}
	return factoredFormAnswer(p, fmt.Sprintf("%dx^2%s", g, mathfmt.BinomialText(pp, "x", q)), gcfH+mathfmt.BinomialHTML(pp, "x", q))
}

// factorPairSearchHTML lists pairs of integers that multiply to c, with their
// sums, ending at the pair that adds to b.
func factorPairSearchHTML(b, c int) string {
	type pair struct{ m, n int }
	var pairs []pair
	ac := mathfmt.AbsInt(c)
	for m := 1; m*m <= ac; m++ {
		if ac%m != 0 {
			continue
		}
		n := ac / m
		switch {
		case c > 0 && b > 0:
			pairs = append(pairs, pair{m, n})
		case c > 0:
			pairs = append(pairs, pair{-m, -n})
		default: // c < 0: one positive, one negative; pick the sign arrangement closer to b
			if n-m == b || (b > 0 && n-m != -b) || (b == 0 && m == n) {
				pairs = append(pairs, pair{-m, n})
			} else {
				pairs = append(pairs, pair{m, -n})
			}
		}
	}
	found := -1
	for i, pr := range pairs {
		if pr.m+pr.n == b {
			found = i
			break
		}
	}
	if found < 0 {
		return ""
	}
	start := max(0, found-4)
	var items []string
	for _, pr := range pairs[start : found+1] {
		mark := ""
		if pr.m+pr.n == b {
			mark = " ✓"
		}
		items = append(items, mathfmt.MathHTML(mathfmt.NumHTML(pr.m)+" and "+mathfmt.NumHTML(pr.n))+": sum "+mathfmt.MathHTML(mathfmt.NumHTML(pr.m+pr.n))+mark)
	}
	return strings.Join(items, "<br>")
}

func GenFactorTrinomial(r *rand.Rand) Problem {
	pp, q := randNonZero(r, -9, 9), randNonZero(r, -9, 9)
	b, c := pp+q, pp*q
	var p Problem
	p.Prompt = "Factor completely: " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", 1, b, c))
	middle := "the middle number " + mathfmt.MathHTML(mathfmt.NumHTML(b))
	if b == 0 {
		middle = "the middle number, which is 0 here because there's no " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + " term"
	}
	signs := "The last number " + mathfmt.MathHTML(mathfmt.NumHTML(c)) + " is negative, so one number is positive and the other is negative."
	if c > 0 {
		s := "positive"
		if b < 0 {
			s = "negative"
		}
		signs = "The last number " + mathfmt.MathHTML(mathfmt.NumHTML(c)) + " is positive, so both numbers have the same sign, and since the middle number is " + s + ", both are " + s + "."
	}
	p.Steps = []string{
		glossary.Term("factoring", "Factoring") + " undoes multiplying. When you multiply " + mathfmt.MathHTML("("+mathfmt.VarHTML("x")+" + "+mathfmt.VarHTML("p")+")("+mathfmt.VarHTML("x")+" + "+mathfmt.VarHTML("q")+")") + " you get " + mathfmt.MathHTML(mathfmt.VarPowerHTML("x", 2)+" + ("+mathfmt.VarHTML("p")+" + "+mathfmt.VarHTML("q")+")"+mathfmt.VarHTML("x")+" + "+mathfmt.VarHTML("p")+mathfmt.VarHTML("q")) +
			". So we need two numbers that <b>multiply</b> to the last number " + mathfmt.MathHTML(mathfmt.NumHTML(c)) + " and <b>add</b> to " + middle + ".",
		"Sign hint: " + signs,
		"Try pairs that multiply to " + mathfmt.MathHTML(mathfmt.NumHTML(c)) + " and check their sums:<br>" + factorPairSearchHTML(b, c),
		"The numbers are " + mathfmt.MathHTML(mathfmt.NumHTML(pp)) + " and " + mathfmt.MathHTML(mathfmt.NumHTML(q)) + ": " + mathfmt.MathHTML(mathfmt.NumHTML(pp)+" × "+mathfmt.NumInParensHTML(q)+" = "+mathfmt.NumHTML(c)) + " and " + mathfmt.MathHTML(mathfmt.NumHTML(pp)+" + "+mathfmt.NumInParensHTML(q)+" = "+mathfmt.NumHTML(b)) + ". So the factored form is " + mathfmt.MathHTML(mathfmt.BinomialHTML(1, "x", pp)+mathfmt.BinomialHTML(1, "x", q)) + ".",
		"Check by multiplying back out with " + glossary.Term("foil") + ": " + foilCheckHTML(1, pp, 1, q) + " ✓",
	}
	return factoredFormAnswer(p, mathfmt.BinomialText(1, "x", pp)+mathfmt.BinomialText(1, "x", q), mathfmt.BinomialHTML(1, "x", pp)+mathfmt.BinomialHTML(1, "x", q))
}

func GenFactorAx2(r *rand.Rand) Problem {
	var a, b, pp, q int
	for {
		a, b = randInt(r, 1, 5), randInt(r, 1, 5)
		pp, q = randNonZero(r, -7, 7), randNonZero(r, -7, 7)
		if a*b >= 2 && mathfmt.GCD(a, pp) == 1 && mathfmt.GCD(b, q) == 1 && a*q+b*pp != 0 {
			break
		}
	}
	A, B, C := a*b, a*q+b*pp, pp*q
	n1, n2 := a*q, b*pp
	var p Problem
	p.Prompt = "Factor completely: " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", A, B, C))
	p.Steps = []string{
		"The number in front of " + mathfmt.MathHTML(mathfmt.VarPowerHTML("x", 2)) + " is " + mathfmt.MathHTML(mathfmt.NumHTML(A)) + ", not 1, so the quick “multiply to c, add to b” trick isn't enough. Use the AC method: it splits the middle term so we can factor in pairs.",
		"Multiply the first and last numbers (" + mathfmt.MathHTML(mathfmt.VarHTML("a")) + " times " + mathfmt.MathHTML(mathfmt.VarHTML("c")) + "): " + mathfmt.MathHTML(mathfmt.NumHTML(A)+" × "+mathfmt.NumInParensHTML(C)+" = "+mathfmt.NumHTML(A*C)) + ".",
		"Find two numbers that <b>multiply</b> to " + mathfmt.MathHTML(mathfmt.NumHTML(A*C)) + " and <b>add</b> to the middle number " + mathfmt.MathHTML(mathfmt.NumHTML(B)) + ": they are " + mathfmt.MathHTML(mathfmt.NumHTML(n1)) + " and " + mathfmt.MathHTML(mathfmt.NumHTML(n2)) +
			" (" + mathfmt.MathHTML(mathfmt.NumHTML(n1)+" × "+mathfmt.NumInParensHTML(n2)+" = "+mathfmt.NumHTML(A*C)) + ", " + mathfmt.MathHTML(mathfmt.NumHTML(n1)+" + "+mathfmt.NumInParensHTML(n2)+" = "+mathfmt.NumHTML(B)) + ").",
		"Split the middle term into those two pieces. It's the same expression, just written differently: " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", A, n1, 0)+" + "+parenIfNegative(mathfmt.PolynomialHTML("x", n2, 0))+" + "+mathfmt.NumInParensHTML(C)),
		glossary.Term("factor_grouping", "Factor by grouping") + ": take the " + glossary.Term("gcf") + " out of each pair. " +
			mathfmt.MathHTML(mathfmt.PolynomialHTML("x", A, n1, 0)+" = "+mathfmt.PolynomialHTML("x", a, 0)+mathfmt.BinomialHTML(b, "x", q)) + " and " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", n2, C)+" = "+mathfmt.NumHTML(pp)+mathfmt.BinomialHTML(b, "x", q)) + ".",
		"Both pieces share " + mathfmt.MathHTML(mathfmt.BinomialHTML(b, "x", q)) + ", so pull it out: " + mathfmt.MathHTML(mathfmt.BinomialHTML(a, "x", pp)+mathfmt.BinomialHTML(b, "x", q)) + ".",
		"Check with " + glossary.Term("foil") + ": " + foilCheckHTML(a, pp, b, q) + " ✓",
	}
	return factoredFormAnswer(p, mathfmt.BinomialText(a, "x", pp)+mathfmt.BinomialText(b, "x", q), mathfmt.BinomialHTML(a, "x", pp)+mathfmt.BinomialHTML(b, "x", q))
}

func GenSpecialFactor(r *rand.Rand) Problem {
	var p Problem
	switch r.IntN(3) {
	case 0:
		var a, b int
		for {
			a, b = randInt(r, 1, 5), randInt(r, 1, 9)
			if mathfmt.GCD(a, b) == 1 {
				break
			}
		}
		first := mathfmt.PolynomialHTML("x", a, 0) // ax
		firstQ := mathfmt.MathHTML(mathfmt.VarPowerHTML("x", 2)+" = "+mathfmt.VarHTML("x")+" · "+mathfmt.VarHTML("x")) + ", so yes, it's " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + " squared"
		if a != 1 {
			firstQ = mathfmt.MathHTML(mathfmt.PolynomialHTML("x", a*a, 0, 0)+" = "+first+" · "+first) + ", so yes, it's " + mathfmt.MathHTML(squaredTermHTML(a))
		}
		p.Prompt = "Factor completely: " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", a*a, 0, -b*b))
		p.Steps = []string{
			"Look for a pattern: there are two terms with a <b>minus</b> sign between them. Check whether both are " + glossary.Term("perfect_square", "perfect squares") + ".",
			"Is the first term a perfect square? " + firstQ + ". Is the last number? " + mathfmt.MathHTML(fmt.Sprintf("%d = %d × %d", b*b, b, b)) + ", so yes.",
			"Two perfect squares with a minus between them make a " + glossary.Term("diff_squares") + ": " + mathfmt.MathHTML(squaredTermHTML(a)+" − "+mathfmt.NumHTML(b)+mathfmt.SuperscriptHTML("2")) + ". Here the first thing is " + mathfmt.MathHTML(first) + " and the second is " + mathfmt.MathHTML(mathfmt.NumHTML(b)) + ".",
			"A difference of squares always factors as (first + second)(first − second): " + mathfmt.MathHTML(mathfmt.BinomialHTML(a, "x", b)+mathfmt.BinomialHTML(a, "x", -b)) + ".",
			"Check with " + glossary.Term("foil") + ": " + foilCheckHTML(a, b, a, -b) + ". The two middle terms cancel each other out. That's why this pattern works ✓",
		}
		return factoredFormAnswer(p, mathfmt.BinomialText(a, "x", b)+mathfmt.BinomialText(a, "x", -b), mathfmt.BinomialHTML(a, "x", b)+mathfmt.BinomialHTML(a, "x", -b))
	case 1:
		b := randNonZero(r, -9, 9)
		sign := "plus"
		if b < 0 {
			sign = "minus"
		}
		p.Prompt = "Factor completely: " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", 1, 2*b, b*b))
		p.Steps = []string{
			"Three terms. Check whether the first and last are " + glossary.Term("perfect_square", "perfect squares") + ": " + mathfmt.MathHTML(mathfmt.VarPowerHTML("x", 2)+" = "+mathfmt.VarHTML("x")+" · "+mathfmt.VarHTML("x")) + " ✓ and " + mathfmt.MathHTML(fmt.Sprintf("%d = %d × %d", b*b, mathfmt.AbsInt(b), mathfmt.AbsInt(b))) + " ✓.",
			"Now check the middle term. If this is a perfect square, the middle must be 2 × " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + " × " + mathfmt.MathHTML(mathfmt.NumHTML(mathfmt.AbsInt(b))) + " = " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", 2*mathfmt.AbsInt(b), 0)) + ". It is (with a " + sign + " sign) ✓.",
			"So this is a " + glossary.Term("perfect_square_trinomial") + ": it's " + mathfmt.MathHTML(mathfmt.BinomialHTML(1, "x", b)) + " multiplied by itself. The sign inside matches the sign of the middle term (" + sign + ").",
			"Write it as a square: " + mathfmt.MathHTML(mathfmt.BinomialHTML(1, "x", b)+mathfmt.SuperscriptHTML("2")) + ".",
			"Check with " + glossary.Term("foil") + ": " + foilCheckHTML(1, b, 1, b) + " ✓",
		}
		return factoredFormAnswer(p, mathfmt.BinomialText(1, "x", b)+"^2", mathfmt.BinomialHTML(1, "x", b)+mathfmt.SuperscriptHTML("2"))
	default:
		k, b := randInt(r, 2, 5), randInt(r, 1, 7)
		p.Prompt = "Factor completely: " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", k, 0, -k*b*b))
		p.Steps = []string{
			"Always look for a " + glossary.Term("gcf") + " first. Both numbers divide by " + mathfmt.MathHTML(mathfmt.NumHTML(k)) + ": " + mathfmt.MathHTML(fmt.Sprintf("%d = %d × 1", k, k)) + " and " + mathfmt.MathHTML(fmt.Sprintf("%d = %d × %d", k*b*b, k, b*b)) + ".",
			"Take it out front: " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", k, 0, -k*b*b)+" = "+mathfmt.NumHTML(k)+"("+mathfmt.PolynomialHTML("x", 1, 0, -b*b)+")") + ".",
			"Look inside the parentheses: " + mathfmt.MathHTML(mathfmt.VarPowerHTML("x", 2)+" = "+mathfmt.VarHTML("x")+" · "+mathfmt.VarHTML("x")) + " and " + mathfmt.MathHTML(fmt.Sprintf("%d = %d × %d", b*b, b, b)) + " are both " + glossary.Term("perfect_square", "perfect squares") + " with a minus between them, so it's a " + glossary.Term("diff_squares") + ".",
			"Factor it as (first + second)(first − second): " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", 1, 0, -b*b)+" = "+mathfmt.BinomialHTML(1, "x", b)+mathfmt.BinomialHTML(1, "x", -b)) + ". Keep the " + mathfmt.MathHTML(mathfmt.NumHTML(k)) + " in front: " + mathfmt.MathHTML(mathfmt.NumHTML(k)+mathfmt.BinomialHTML(1, "x", b)+mathfmt.BinomialHTML(1, "x", -b)) + ".",
			"Check: " + foilCheckHTML(1, b, 1, -b) + " (the middle terms cancel), and " + mathfmt.MathHTML(mathfmt.NumHTML(k)+"("+mathfmt.PolynomialHTML("x", 1, 0, -b*b)+") = "+mathfmt.PolynomialHTML("x", k, 0, -k*b*b)) + " ✓",
		}
		return factoredFormAnswer(p, fmt.Sprintf("%d%s%s", k, mathfmt.BinomialText(1, "x", b), mathfmt.BinomialText(1, "x", -b)), mathfmt.NumHTML(k)+mathfmt.BinomialHTML(1, "x", b)+mathfmt.BinomialHTML(1, "x", -b))
	}
}

func distinctNonZeroInts(r *rand.Rand, n, lo, hi int) []int {
	out := []int{}
	for len(out) < n {
		x := randNonZero(r, lo, hi)
		ok := true
		for _, y := range out {
			if y == x {
				ok = false
			}
		}
		if ok {
			out = append(out, x)
		}
	}
	return out
}

// rationalSimplifyIntroHTML is the first step of every rational-expression simplification.
func rationalSimplifyIntroHTML() string {
	return "A " + glossary.Term("rational_expression") + " simplifies just like a number fraction: break the top and bottom into factors, then " + glossary.Term("cancel") + " any factor they share. (Like " +
		mathfmt.MathHTML(mathfmt.StackedFractionHTML("6", "8")+" = "+mathfmt.StackedFractionHTML("2 · 3", "2 · 4")+" = "+mathfmt.StackedFractionHTML("3", "4")) + ".)"
}

func trinomialFactorStep(where string, a, b int) string {
	return "Factor the " + where + ", " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", 1, a+b, a*b)) + ": two numbers that multiply to " + mathfmt.MathHTML(mathfmt.NumHTML(a*b)) + " and add to " + mathfmt.MathHTML(mathfmt.NumHTML(a+b)) + " are " + mathfmt.MathHTML(mathfmt.NumHTML(a)) + " and " + mathfmt.MathHTML(mathfmt.NumHTML(b)) + ", so it's " + mathfmt.MathHTML(mathfmt.BinomialHTML(1, "x", a)+mathfmt.BinomialHTML(1, "x", b)) + "."
}

func GenRatSimplify(r *rand.Rand) Problem {
	var p Problem
	p.Hint = "Enter a simplified expression, e.g. (x+2)/(x-5)."
	switch r.IntN(3) {
	case 0:
		ns := distinctNonZeroInts(r, 3, -7, 7)
		a, b, c := ns[0], ns[1], ns[2]
		p.Prompt = "Simplify: " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.PolynomialHTML("x", 1, a+b, a*b), mathfmt.PolynomialHTML("x", 1, a+c, a*c)))
		p.Steps = []string{
			rationalSimplifyIntroHTML(),
			trinomialFactorStep("top", a, b),
			trinomialFactorStep("bottom", a, c),
			"Now the fraction is " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.BinomialHTML(1, "x", a)+mathfmt.BinomialHTML(1, "x", b), mathfmt.BinomialHTML(1, "x", a)+mathfmt.BinomialHTML(1, "x", c))) + ". The factor " + mathfmt.MathHTML(mathfmt.BinomialHTML(1, "x", a)) + " is multiplied on both top and bottom, so it cancels: " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.PolynomialHTML("x", 1, b), mathfmt.PolynomialHTML("x", 1, c))) + ".",
			"Stop here. The " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + "'s that are left are <b>added</b> to numbers, not multiplied, so they can't be cancelled.",
		}
		return expressionAnswer(p, fmt.Sprintf("%s/%s", mathfmt.BinomialText(1, "x", b), mathfmt.BinomialText(1, "x", c)), mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.PolynomialHTML("x", 1, b), mathfmt.PolynomialHTML("x", 1, c))))
	case 1:
		a := randInt(r, 1, 9)
		s := randSign(r)
		p.Prompt = "Simplify: " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.PolynomialHTML("x", 1, 0, -a*a), mathfmt.PolynomialHTML("x", 1, s*a)))
		p.Steps = []string{
			rationalSimplifyIntroHTML(),
			"The top " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", 1, 0, -a*a)) + " is a " + glossary.Term("diff_squares") + " (" + mathfmt.MathHTML(mathfmt.VarPowerHTML("x", 2)+" = "+mathfmt.VarHTML("x")+" · "+mathfmt.VarHTML("x")) + " and " + mathfmt.MathHTML(fmt.Sprintf("%d = %d × %d", a*a, a, a)) + "), so it factors as " + mathfmt.MathHTML(mathfmt.BinomialHTML(1, "x", a)+mathfmt.BinomialHTML(1, "x", -a)) + ".",
			"The bottom " + mathfmt.MathHTML(mathfmt.BinomialHTML(1, "x", s*a)) + " can't be broken down further, and it matches one of the factors on top.",
			"Cancel it: " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.BinomialHTML(1, "x", a)+mathfmt.BinomialHTML(1, "x", -a), mathfmt.BinomialHTML(1, "x", s*a))+" = "+mathfmt.PolynomialHTML("x", 1, -s*a)) + ".",
		}
		return expressionAnswer(p, mathfmt.PolynomialText("x", 1, -s*a), mathfmt.MathHTML(mathfmt.PolynomialHTML("x", 1, -s*a)))
	default:
		ns := distinctNonZeroInts(r, 2, -7, 7)
		a, b := ns[0], ns[1]
		k := randInt(r, 2, 6)
		p.Prompt = "Simplify: " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.PolynomialHTML("x", k, k*a), mathfmt.PolynomialHTML("x", 1, a+b, a*b)))
		p.Steps = []string{
			rationalSimplifyIntroHTML(),
			"Factor the top by taking out the " + glossary.Term("gcf") + " " + mathfmt.MathHTML(mathfmt.NumHTML(k)) + " (both terms divide by it): " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", k, k*a)+" = "+mathfmt.NumHTML(k)+mathfmt.BinomialHTML(1, "x", a)) + ".",
			trinomialFactorStep("bottom", a, b),
			"Cancel the shared factor " + mathfmt.MathHTML(mathfmt.BinomialHTML(1, "x", a)) + ": " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.NumHTML(k)+mathfmt.BinomialHTML(1, "x", a), mathfmt.BinomialHTML(1, "x", a)+mathfmt.BinomialHTML(1, "x", b))+" = "+mathfmt.StackedFractionHTML(mathfmt.NumHTML(k), mathfmt.PolynomialHTML("x", 1, b))) + ".",
		}
		return expressionAnswer(p, fmt.Sprintf("%d/%s", k, mathfmt.BinomialText(1, "x", b)), mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.NumHTML(k), mathfmt.PolynomialHTML("x", 1, b))))
	}
}

func GenRatAddSub(r *rand.Rand) Problem {
	ns := distinctNonZeroInts(r, 2, -6, 6)
	pp, q := ns[0], ns[1]
	a, b := randInt(r, 1, 6), randInt(r, 1, 6)
	sub := r.IntN(2) == 0
	if sub {
		for b == a {
			b = randInt(r, 1, 6)
		}
	}
	op := " + "
	bb := b
	if sub {
		op = " − "
		bb = -b
	}
	n1, n0 := a+bb, a*q+bb*pp
	den := mathfmt.BinomialHTML(1, "x", pp) + mathfmt.BinomialHTML(1, "x", q)
	combine := "Multiply out the top: " + mathfmt.MathHTML(mathfmt.NumHTML(a)+mathfmt.BinomialHTML(1, "x", q)+" = "+mathfmt.PolynomialHTML("x", a, a*q)) + " and " + mathfmt.MathHTML(mathfmt.NumHTML(b)+mathfmt.BinomialHTML(1, "x", pp)+" = "+mathfmt.PolynomialHTML("x", b, b*pp)) + "."
	if sub {
		combine += " Subtracting means flipping the sign of <b>every</b> term in the second one: " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", a, a*q)+" + ("+mathfmt.PolynomialHTML("x", -b, -b*pp)+")") + "."
	}
	var p Problem
	p.Prompt = "Combine into a single fraction and simplify: " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.NumHTML(a), mathfmt.PolynomialHTML("x", 1, pp))+op+mathfmt.StackedFractionHTML(mathfmt.NumHTML(b), mathfmt.PolynomialHTML("x", 1, q)))
	p.Hint = "Enter one fraction, e.g. (3x+5)/((x+1)(x-2))."
	p.Steps = []string{
		"Just like " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("1", "2")+" + "+mathfmt.StackedFractionHTML("1", "3")) + ", fractions can only be combined once they have the same " + glossary.Term("denominator") + ". The bottoms are " + mathfmt.MathHTML(mathfmt.BinomialHTML(1, "x", pp)) + " and " + mathfmt.MathHTML(mathfmt.BinomialHTML(1, "x", q)) + ", so use their product " + mathfmt.MathHTML(den) + " as the common bottom.",
		"Give each fraction the factor it's missing, on top <b>and</b> bottom (that's multiplying by 1, so its value doesn't change): " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.NumHTML(a)+mathfmt.BinomialHTML(1, "x", q), den)+op+mathfmt.StackedFractionHTML(mathfmt.NumHTML(b)+mathfmt.BinomialHTML(1, "x", pp), den)),
		combine,
		"Combine " + glossary.Term("like_terms") + " on top: " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", n1, n0)) + ". The bottom stays the same.",
		"Result: " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.PolynomialHTML("x", n1, n0), den)) + ". The top doesn't share a factor with the bottom, so nothing cancels and this is fully simplified.",
	}
	p.Ans.OneFrac = true
	return expressionAnswer(p, fmt.Sprintf("(%s)/(%s%s)", mathfmt.PolynomialText("x", n1, n0), mathfmt.BinomialText(1, "x", pp), mathfmt.BinomialText(1, "x", q)), mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.PolynomialHTML("x", n1, n0), den)))
}

// ================= Quadratics =================

func GenQuadFactorSolve(r *rand.Rand) Problem {
	pp, q := randInt(r, -9, 9), randInt(r, -9, 9)
	k := pickOne(r, 1, 1, 2, 3, -1)
	A, B, C := k, -k*(pp+q), k*pp*q
	var p Problem
	p.Prompt = "Solve by factoring: " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", A, B, C)+" = 0")
	p.Hint = "Separate solutions with a comma, e.g. 3, -5."
	fac := mathfmt.BinomialHTML(1, "x", -pp) + mathfmt.BinomialHTML(1, "x", -q)
	p.Steps = []string{
		"Goal: find the " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + "-values that make the left side equal 0. Plan: factor it, then use the " + glossary.Term("zero_product") + ".",
	}
	if k != 1 {
		p.Steps = append(p.Steps, "Every term divides by "+mathfmt.MathHTML(mathfmt.NumHTML(k))+", so take it out: "+mathfmt.MathHTML(mathfmt.NumHTML(k)+"("+mathfmt.PolynomialHTML("x", 1, -(pp+q), pp*q)+") = 0")+". Dividing both sides by "+mathfmt.MathHTML(mathfmt.NumInParensHTML(k))+" leaves "+mathfmt.MathHTML(mathfmt.PolynomialHTML("x", 1, -(pp+q), pp*q)+" = 0")+", which has the same solutions.")
	}
	p.Steps = append(p.Steps,
		"Factor "+mathfmt.MathHTML(mathfmt.PolynomialHTML("x", 1, -(pp+q), pp*q))+": find two numbers that multiply to "+mathfmt.MathHTML(mathfmt.NumHTML(pp*q))+" and add to "+mathfmt.MathHTML(mathfmt.NumHTML(-(pp+q)))+". They are "+mathfmt.MathHTML(mathfmt.NumHTML(-pp))+" and "+mathfmt.MathHTML(mathfmt.NumHTML(-q))+", so "+mathfmt.MathHTML(fac+" = 0")+".",
		"Two things multiply to 0, so one of them must be 0: "+mathfmt.MathHTML(mathfmt.PolynomialHTML("x", 1, -pp)+" = 0")+" or "+mathfmt.MathHTML(mathfmt.PolynomialHTML("x", 1, -q)+" = 0")+".",
	)
	if pp == q {
		p.Steps = append(p.Steps, "Both factors are the same, so there's just one solution (a double root): "+mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(pp))+".")
	} else {
		p.Steps = append(p.Steps, "Solve each one: "+mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(pp))+" and "+mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(q))+".")
	}
	p.Steps = append(p.Steps, "Check "+mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(pp))+" in the original: "+
		mathfmt.MathHTML(mathfmt.SubstitutionChainHTML(pp, A, B, C))+" ✓")
	rootCaption := "On the graph of " + mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.PolynomialHTML("x", A, B, C)) + ", the solutions are where the curve crosses the x-axis (where " + mathfmt.MathHTML(mathfmt.VarHTML("y")+" = 0") + ")."
	roots := []float64{float64(pp), float64(q)}
	rootLabels := []string{"x = " + minusForLabel(strconv.Itoa(pp)), "x = " + minusForLabel(strconv.Itoa(q))}
	if pp == q {
		rootCaption = "The graph of " + mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.PolynomialHTML("x", A, B, C)) + " only touches the x-axis, at one point: that's why there is just one solution."
		roots, rootLabels = roots[:1], rootLabels[:1]
	}
	p.Steps = append(p.Steps, "See it on a graph."+figures.Figure(parabolaWithRootsFigure(A, B, C, roots, rootLabels), rootCaption))
	if pp == q {
		return solutionListAnswer(p, []mathfmt.Frac{mathfmt.IntFrac(pp)})
	}
	return solutionListAnswer(p, []mathfmt.Frac{mathfmt.IntFrac(pp), mathfmt.IntFrac(q)})
}

// parabolaWithRootsFigure graphs y = a·x² + b·x + c and marks where it meets
// the x-axis, each point labelled.
func parabolaWithRootsFigure(a, b, c int, roots []float64, labels []string) string {
	pl := parabolaPlane(float64(a), float64(b), float64(c), roots...)
	pl.Curve(quadraticFunc(float64(a), float64(b), float64(c)), figures.PenMain)
	pl.markRoots(a > 0, roots, labels)
	return pl.SVG("graph of " + parabolaEquationLabel(a, b, c) + " with its x-intercepts marked")
}

func GenQuadFormula(r *rand.Rand) Problem {
	var a, b, c, D int
	for {
		a, b, c = randInt(r, 1, 3), randInt(r, -9, 9), randNonZero(r, -9, 9)
		D = b*b - 4*a*c
		if D > 0 && !mathfmt.IsSquare(D) {
			break
		}
	}
	k, mm := mathfmt.SimplifyRadical(D)
	g := mathfmt.GCD(mathfmt.GCD(mathfmt.AbsInt(b), k), 2*a)
	nb, nk, den := -b/g, k/g, 2*a/g
	rad := radical{nk, mm}.html()
	var numer string
	if nb == 0 {
		numer = "±" + rad
	} else {
		numer = mathfmt.NumHTML(nb) + " ± " + rad
	}
	disp := numer
	if den != 1 {
		disp = mathfmt.StackedFractionHTML(numer, mathfmt.NumHTML(den))
	}
	negB := "−" + mathfmt.VarHTML("b") + " means the opposite of " + mathfmt.VarHTML("b") + ": " + mathfmt.MathHTML("−("+mathfmt.NumHTML(b)+") = "+mathfmt.NumHTML(-b)) + "."
	var p Problem
	p.Prompt = "Use the quadratic formula to solve: " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", a, b, c)+" = 0")
	p.Hint = "Exact answers like (3+sqrt(5))/2, separated by a comma."
	p.Steps = []string{
		"The " + glossary.Term("quadratic_formula") + " works for any equation shaped like " + mathfmt.MathHTML(mathfmt.VarHTML("a")+mathfmt.VarPowerHTML("x", 2)+" + "+mathfmt.VarHTML("b")+mathfmt.VarHTML("x")+" + "+mathfmt.VarHTML("c")+" = 0") + ". Match it up, keeping the signs: " +
			mathfmt.MathHTML(mathfmt.VarHTML("a")+" = "+mathfmt.NumHTML(a)) + ", " + mathfmt.MathHTML(mathfmt.VarHTML("b")+" = "+mathfmt.NumHTML(b)) + ", " + mathfmt.MathHTML(mathfmt.VarHTML("c")+" = "+mathfmt.NumHTML(c)) + ".",
		"First work out the part under the square root, the " + glossary.Term("discriminant") + ": " +
			mathfmt.MathHTML(mathfmt.VarHTML("b")+mathfmt.SuperscriptHTML("2")+" − 4"+mathfmt.VarHTML("a")+mathfmt.VarHTML("c")+" = "+mathfmt.NumInParensHTML(b)+mathfmt.SuperscriptHTML("2")+" − 4("+mathfmt.NumHTML(a)+")("+mathfmt.NumHTML(c)+") = "+mathfmt.NumHTML(b*b)+" − "+mathfmt.NumInParensHTML(4*a*c)+" = "+mathfmt.NumHTML(D)) +
			". It's positive, so there will be two answers.",
		"Plug into the formula. " + negB + " " +
			mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.StackedFractionHTML("−"+mathfmt.VarHTML("b")+" ± "+mathfmt.SqrtHTML(mathfmt.VarHTML("b")+mathfmt.SuperscriptHTML("2")+" − 4"+mathfmt.VarHTML("a")+mathfmt.VarHTML("c")), "2"+mathfmt.VarHTML("a"))+" = "+mathfmt.StackedFractionHTML(mathfmt.NumHTML(-b)+" ± "+mathfmt.SqrtHTML(mathfmt.NumHTML(D)), mathfmt.NumHTML(2*a))),
	}
	if k > 1 {
		p.Steps = append(p.Steps, "Simplify the square root: "+mathfmt.MathHTML(mathfmt.NumHTML(D))+" = "+mathfmt.MathHTML(fmt.Sprintf("%d × %d", k*k, mm))+", and "+mathfmt.MathHTML(mathfmt.SqrtHTML(mathfmt.NumHTML(k*k))+" = "+mathfmt.NumHTML(k))+", so "+mathfmt.MathHTML(mathfmt.SqrtHTML(mathfmt.NumHTML(D))+" = "+radical{k, mm}.html())+".")
	}
	if g > 1 {
		p.Steps = append(p.Steps, "Every number on the top and the bottom divides by "+mathfmt.MathHTML(mathfmt.NumHTML(g))+", so divide them all by "+mathfmt.MathHTML(mathfmt.NumHTML(g))+": "+mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+disp)+".")
	}
	r1 := (float64(-b) + radical{1, D}.val()) / float64(2*a)
	r2 := (float64(-b) - radical{1, D}.val()) / float64(2*a)
	approxLabel := func(x float64) string { return "x ≈ " + minusForLabel(mathfmt.FormatFloat(x, 2)) }
	p.Steps = append(p.Steps, "The ± gives two answers: one using + and one using −. "+mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+disp)+
		figures.Figure(parabolaWithRootsFigure(a, b, c, []float64{r2, r1}, []string{approxLabel(r2), approxLabel(r1)}),
			"Check on the graph: the curve crosses the x-axis at about "+mathfmt.MathHTML(minusForLabel(mathfmt.FormatFloat(r2, 2)))+" and "+mathfmt.MathHTML(minusForLabel(mathfmt.FormatFloat(r1, 2)))+", the two answers written as decimals."))
	p.Kind = KindList
	p.Ans.Values = []float64{r1, r2}
	p.Canonical = fmt.Sprintf("(%d+sqrt(%d))/%d, (%d-sqrt(%d))/%d", -b, D, 2*a, -b, D, 2*a)
	p.Display = mathfmt.MathHTML(mathfmt.VarHTML("x") + " = " + disp)
	return p
}

func GenVertex(r *rand.Rand) Problem {
	if r.IntN(3) == 0 {
		return vertexFromGraph(r)
	}
	a, h, k := randNonZero(r, -3, 3), randInt(r, -6, 6), randInt(r, -9, 9)
	A, B, C := a, -2*a*h, a*h*h+k
	opens, point := "up", "lowest"
	if A < 0 {
		opens, point = "down", "highest"
	}
	var p Problem
	p.Prompt = "Find the vertex of the parabola " + mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.PolynomialHTML("x", A, B, C)) + "."
	p.Hint = "Enter an ordered pair like (2, -3)."
	p.Steps = []string{
		"The " + glossary.Term("vertex") + " is the turning point of the " + glossary.Term("parabola") + ". Its " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + "-coordinate is always " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.StackedFractionHTML("−"+mathfmt.VarHTML("b"), "2"+mathfmt.VarHTML("a"))) +
			", using " + mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.VarHTML("a")+mathfmt.VarPowerHTML("x", 2)+" + "+mathfmt.VarHTML("b")+mathfmt.VarHTML("x")+" + "+mathfmt.VarHTML("c")) + ". Here " + mathfmt.MathHTML(mathfmt.VarHTML("a")+" = "+mathfmt.NumHTML(A)) + " and " + mathfmt.MathHTML(mathfmt.VarHTML("b")+" = "+mathfmt.NumHTML(B)) + ".",
		"Compute: " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.StackedFractionHTML("−"+mathfmt.NumInParensHTML(B), "2 · "+mathfmt.NumInParensHTML(A))+" = "+mathfmt.StackedFractionHTML(mathfmt.NumHTML(-B), mathfmt.NumHTML(2*A))+" = "+mathfmt.NumHTML(h)) + ".",
		"Find the " + mathfmt.MathHTML(mathfmt.VarHTML("y")) + "-coordinate by putting " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(h)) + " into the equation: " +
			mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.SubstitutionChainHTML(h, A, B, C)) + ".",
		"The vertex is " + mathfmt.MathHTML(mathfmt.PointHTML(h, k)) + ". Since " + mathfmt.MathHTML(mathfmt.VarHTML("a")) + " is " + map[bool]string{true: "positive", false: "negative"}[A > 0] + ", the parabola opens " + opens + ", so this is its " + point + " point." +
			figures.Figure(parabolaVertexFigure(A, B, C, h, k, true), "The dashed line "+mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(h))+" (the "+glossary.Term("axis_symmetry")+") splits the parabola into two mirror-image halves, and the vertex sits on it."),
	}
	p.Kind = KindPoint
	p.Ans.Values = []float64{float64(h), float64(k)}
	p.Canonical = fmt.Sprintf("(%d, %d)", h, k)
	p.Display = mathfmt.MathHTML(mathfmt.PointHTML(h, k))
	return p
}

// parabolaVertexFigure graphs y = a·x² + b·x + c with its vertex (h, k)
// marked and labelled; withAxis adds the dashed axis of symmetry x = h.
func parabolaVertexFigure(a, b, c, h, k int, withAxis bool) string {
	pl := parabolaPlane(float64(a), float64(b), float64(c))
	if withAxis {
		pl.VerticalLine(float64(h), figures.PenGuide)
	}
	pl.Curve(quadraticFunc(float64(a), float64(b), float64(c)), figures.PenMain)
	pos := "se" // beside the dashed axis, on the outside of the curve
	if a < 0 {
		pos = "ne"
	}
	pl.Point(float64(h), float64(k), coordinateLabel(h, k), pos)
	return pl.SVG("graph of " + parabolaEquationLabel(a, b, c) + " with its vertex marked")
}

// vertexFromGraph is the "find the vertex of the parabola shown" version of
// the vertex topic: the vertex sits on a grid point, so it can be read off.
func vertexFromGraph(r *rand.Rand) Problem {
	a, h, k := pickOne(r, 1, -1, 1, -1, 2, -2), randInt(r, -4, 4), randInt(r, -4, 4)
	opens, point, shape := "up", "lowest", "a U shape"
	if a < 0 {
		opens, point, shape = "down", "highest", "an upside-down U"
	}
	pl := figures.NewPlane(-7, 7, -7, 7)
	pl.Curve(func(x float64) float64 { return float64(a)*(x-float64(h))*(x-float64(h)) + float64(k) }, figures.PenMain)
	var p Problem
	p.Prompt = "Find the vertex of the parabola shown." + figures.Figure(pl.SVG("graph of a parabola"), "")
	p.Hint = "Enter an ordered pair like (2, -3)."
	marked := figures.NewPlane(-7, 7, -7, 7)
	marked.VerticalLine(float64(h), figures.PenGuide)
	marked.Curve(func(x float64) float64 { return float64(a)*(x-float64(h))*(x-float64(h)) + float64(k) }, figures.PenMain)
	besideX := h + 1
	marked.Point(float64(besideX), float64(a+k), "", "").Point(float64(h-1), float64(a+k), "", "")
	pos := "se"
	if a < 0 {
		pos = "ne"
	}
	marked.Point(float64(h), float64(k), coordinateLabel(h, k), pos)
	p.Steps = []string{
		"The " + glossary.Term("vertex") + " of a " + glossary.Term("parabola") + " is its turning point. This parabola opens " + opens + " (" + shape + "), so the vertex is its " + point + " point.",
		"Find that point and count grid squares from the axes: it is " + mathfmt.MathHTML(mathfmt.NumHTML(h)) + " across and " + mathfmt.MathHTML(mathfmt.NumHTML(k)) + " up (negative means left or down). So the vertex is " + mathfmt.MathHTML(mathfmt.PointHTML(h, k)) + ".",
		"Check with symmetry: one step left or right of the vertex, the curve is at the same height on both sides." +
			figures.Figure(marked.SVG("parabola with its vertex and axis of symmetry marked"), "The dashed line "+mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(h))+" cuts the parabola into mirror-image halves. The vertex is on that line."),
	}
	p.Kind = KindPoint
	p.Ans.Values = []float64{float64(h), float64(k)}
	p.Canonical = fmt.Sprintf("(%d, %d)", h, k)
	p.Display = mathfmt.MathHTML(mathfmt.PointHTML(h, k))
	return p
}

func GenDiscriminant(r *rand.Rand) Problem {
	var a, b, c int
	switch r.IntN(3) {
	case 0:
		a, b = randInt(r, 1, 4), randInt(r, -6, 6)
		c = b*b/(4*a) + randInt(r, 1, 5)
	case 1:
		s, t := randInt(r, 1, 3), randInt(r, 1, 5)
		a, b, c = s*s, 2*s*t*randSign(r), t*t
	default:
		a, b, c = randInt(r, 1, 4), randInt(r, -6, 6), randInt(r, -9, -1)
	}
	if r.IntN(3) == 0 {
		a, b, c = -a, -b, -c
	}
	D := b*b - 4*a*c
	n := 2
	what := "positive, so there are <b>two</b> real solutions."
	if D == 0 {
		n, what = 1, "zero, so there is exactly <b>one</b> real solution."
	} else if D < 0 {
		n, what = 0, "negative, so there are <b>no</b> real solutions."
	}
	var p Problem
	p.Prompt = "How many real solutions does " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", a, b, c)+" = 0") + " have?"
	p.Hint = "Enter 0, 1, or 2."
	p.Steps = []string{
		"You don't need to solve the equation. The " + glossary.Term("discriminant") + " " + mathfmt.MathHTML(mathfmt.VarHTML("b")+mathfmt.SuperscriptHTML("2")+" − 4"+mathfmt.VarHTML("a")+mathfmt.VarHTML("c")) + " (the part under the square root in the quadratic formula) tells you how many solutions there are.",
		"Match the equation to " + mathfmt.MathHTML(mathfmt.VarHTML("a")+mathfmt.VarPowerHTML("x", 2)+" + "+mathfmt.VarHTML("b")+mathfmt.VarHTML("x")+" + "+mathfmt.VarHTML("c")+" = 0") + ", keeping the signs: " +
			mathfmt.MathHTML(mathfmt.VarHTML("a")+" = "+mathfmt.NumHTML(a)) + ", " + mathfmt.MathHTML(mathfmt.VarHTML("b")+" = "+mathfmt.NumHTML(b)) + ", " + mathfmt.MathHTML(mathfmt.VarHTML("c")+" = "+mathfmt.NumHTML(c)) + ".",
		"Compute: " + mathfmt.MathHTML(mathfmt.NumInParensHTML(b)+mathfmt.SuperscriptHTML("2")+" − 4("+mathfmt.NumHTML(a)+")("+mathfmt.NumHTML(c)+") = "+mathfmt.NumHTML(b*b)+" − "+mathfmt.NumInParensHTML(4*a*c)+" = "+mathfmt.NumHTML(D)) + ".",
		"The discriminant is " + what + " (Why: the formula takes its square root. A positive number has two square roots, + and −; zero has just one; a negative number has no real square root.)",
		"See it on a graph: the solutions are where " + mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.PolynomialHTML("x", a, b, c)) + " meets the x-axis." +
			figures.Figure(discriminantFigure(a, b, c, D), []string{"The curve never reaches the x-axis: no real solutions.", "The curve just touches the x-axis once: one solution.", "The curve crosses the x-axis twice: two solutions."}[n]),
	}
	return integerAnswer(p, n)
}

// discriminantFigure graphs y = a·x² + b·x + c, marking each x-intercept
// (none, one or two, as the discriminant D says).
func discriminantFigure(a, b, c, D int) string {
	var roots []float64
	switch {
	case D == 0:
		roots = []float64{-float64(b) / float64(2*a)}
	case D > 0:
		root := math.Sqrt(float64(D))
		roots = []float64{(-float64(b) - root) / float64(2*a), (-float64(b) + root) / float64(2*a)}
	}
	pl := parabolaPlane(float64(a), float64(b), float64(c), roots...)
	pl.Curve(quadraticFunc(float64(a), float64(b), float64(c)), figures.PenMain)
	labels := make([]string, len(roots))
	pl.markRoots(a > 0, roots, labels)
	return pl.SVG("graph of " + parabolaEquationLabel(a, b, c))
}

// squaredTermHTML renders (ax)² — or just x² when a is 1.
func squaredTermHTML(a int) string {
	if a == 1 {
		return mathfmt.VarHTML("x") + mathfmt.SuperscriptHTML("2")
	}
	return "(" + mathfmt.PolynomialHTML("x", a, 0) + ")" + mathfmt.SuperscriptHTML("2")
}

// plusFractionUnlessZero renders " + (f)", or nothing when f is 0.
func plusFractionUnlessZero(f mathfmt.Frac) string {
	if f.IsZero() {
		return ""
	}
	return " + " + fracInParensHTML(f)
}

// ================= Figures for the algebra topics =================

// minusForLabel swaps ASCII hyphens for true minus signs in figure labels.
func minusForLabel(s string) string { return strings.ReplaceAll(s, "-", "−") }

// coordinateLabel writes a point such as (−2, 5) as plain text for a figure label.
func coordinateLabel(x, y int) string {
	return minusForLabel(fmt.Sprintf("(%d, %d)", x, y))
}

// lineEquationLabel writes y = mx + b as plain text, such as "y = 2/3x − 4".
func lineEquationLabel(m, b mathfmt.Frac) string {
	slopePart := ""
	switch {
	case m.IsZero():
	case m.N == 1 && m.D == 1:
		slopePart = "x"
	case m.N == -1 && m.D == 1:
		slopePart = "−x"
	default:
		slopePart = minusForLabel(mathfmt.FractionText(m)) + "x"
	}
	switch {
	case slopePart == "":
		return "y = " + minusForLabel(mathfmt.FractionText(b))
	case b.IsZero():
		return "y = " + slopePart
	case b.N < 0:
		return "y = " + slopePart + " − " + mathfmt.FractionText(b.Neg())
	default:
		return "y = " + slopePart + " + " + mathfmt.FractionText(b)
	}
}

// parabolaEquationLabel writes y = ax² + bx + c as plain text, such as "y = x² − 2x − 2".
func parabolaEquationLabel(a, b, c int) string {
	s := mathfmt.PolynomialText("x", a, b, c)
	s = strings.ReplaceAll(s, "^2", "²")
	s = strings.ReplaceAll(s, "+", " + ")
	s = strings.ReplaceAll(s, "-", " − ")
	s = strings.TrimPrefix(s, " − ")
	if mathfmt.PolynomialText("x", a, b, c)[0] == '-' {
		s = "−" + s
	}
	return "y = " + s
}

// areaBoxTermText writes c·x^power as plain text for an area-model box: 6x², −3x, 4.
func areaBoxTermText(c, power int) string {
	cs := make([]int, power+1)
	cs[0] = c
	s := mathfmt.PolynomialText("x", cs...)
	s = strings.NewReplacer("^2", "²", "^3", "³").Replace(s)
	return minusForLabel(s)
}

// graphWindow is a coordinate plane together with its scale, so labels can
// be placed by measuring in pixels.
type graphWindow struct {
	*figures.Plane
	pixelsPerUnit float64
}

// newGraphWindow makes a plane for the given window. figures draws every
// plane 300 pixels wide, which sets the scale.
func newGraphWindow(xmin, xmax, ymin, ymax float64) graphWindow {
	return graphWindow{figures.NewPlane(xmin, xmax, ymin, ymax), 300 / (xmax - xmin)}
}

// labelBox is the space a label takes up beside its point, in pixels from the
// point (y grows downward).
type labelBox struct{ left, top, right, bottom float64 }

// labelBoxes gives each label position's box for text of the given width,
// matching the offsets figures uses, with a little room for the outline. The
// second value is the direction to push the label if it needs more room.
func labelBoxes(width float64) map[string]struct {
	box  labelBox
	push [2]float64
} {
	type entry = struct {
		box  labelBox
		push [2]float64
	}
	return map[string]entry{
		"e":  {labelBox{7, -11, 11 + width, 10}, [2]float64{1, 0}},
		"ne": {labelBox{5, -23, 9 + width, -2}, [2]float64{0.7, -0.7}},
		"se": {labelBox{5, 2, 9 + width, 23}, [2]float64{0.7, 0.7}},
		"w":  {labelBox{-11 - width, -11, -7, 10}, [2]float64{-1, 0}},
		"nw": {labelBox{-9 - width, -23, -5, -2}, [2]float64{-0.7, -0.7}},
		"sw": {labelBox{-9 - width, 2, -5, 23}, [2]float64{-0.7, 0.7}},
		"n":  {labelBox{-width/2 - 2, -25, width/2 + 2, -4}, [2]float64{0, -1}},
		"s":  {labelBox{-width/2 - 2, 5, width/2 + 2, 26}, [2]float64{0, 1}},
	}
}

// lineClearance measures a label box against lines through the point with
// the given slopes (same scale on both axes): the smallest gap in pixels if
// no line touches the box, otherwise minus the length of line inside it.
func lineClearance(b labelBox, slopes []float64) float64 {
	clearance, crossed := math.Inf(1), 0.0
	for _, m := range slopes {
		norm := math.Hypot(1, m)
		dirX, dirY := 1/norm, -m/norm // along the line
		nx, ny := m/norm, 1/norm      // across the line
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, corner := range [][2]float64{{b.left, b.top}, {b.right, b.top}, {b.left, b.bottom}, {b.right, b.bottom}} {
			d := nx*corner[0] + ny*corner[1]
			lo, hi = math.Min(lo, d), math.Max(hi, d)
		}
		switch {
		case lo > 0:
			clearance = math.Min(clearance, lo)
		case hi < 0:
			clearance = math.Min(clearance, -hi)
		default:
			clearance = 0
			tMin, tMax := math.Inf(-1), math.Inf(1)
			for _, slab := range [][3]float64{{dirX, b.left, b.right}, {dirY, b.top, b.bottom}} {
				if math.Abs(slab[0]) < 1e-9 {
					continue
				}
				t1, t2 := slab[1]/slab[0], slab[2]/slab[0]
				tMin, tMax = math.Max(tMin, math.Min(t1, t2)), math.Min(tMax, math.Max(t1, t2))
			}
			crossed += math.Max(0, tMax-tMin)
		}
	}
	if clearance == 0 {
		return -crossed
	}
	return clearance
}

// pointWithClearLabel marks (x, y) and writes its label where it stays clear
// of every line through the point (given by their slopes), moving it a
// little farther out when every spot right beside the point is crossed.
func (g graphWindow) pointWithClearLabel(x, y float64, label string, slopes ...float64) {
	g.Point(x, y, "", "")
	boxes := labelBoxes(7.2 * float64(len([]rune(label))))
	order := []string{"e", "ne", "se", "w", "nw", "sw", "n", "s"}
	bestPos, bestPush, bestScore := "ne", 0.0, math.Inf(-1)
	for _, push := range []float64{0, 12, 24} {
		for _, pos := range order {
			e := boxes[pos]
			dx, dy := e.push[0]*push, e.push[1]*push
			score := math.Min(lineClearance(labelBox{e.box.left + dx, e.box.top + dy, e.box.right + dx, e.box.bottom + dy}, slopes), 12) - push/12
			if score > bestScore+0.5 {
				bestPos, bestPush, bestScore = pos, push, score
			}
		}
		if bestScore >= 4 {
			break // clear enough without moving farther out
		}
	}
	shift := boxes[bestPos].push
	g.Label(x+shift[0]*bestPush/g.pixelsPerUnit, y-shift[1]*bestPush/g.pixelsPerUnit, label, bestPos)
}

// squarePlaneAround makes a plane with the same span across and up, big
// enough (at least minSpan) to show the origin and every given point with
// about two squares to spare.
func squarePlaneAround(minSpan float64, points ...[2]float64) graphWindow {
	xlo, xhi, ylo, yhi := 0.0, 0.0, 0.0, 0.0
	for _, pt := range points {
		xlo, xhi = math.Min(xlo, pt[0]), math.Max(xhi, pt[0])
		ylo, yhi = math.Min(ylo, pt[1]), math.Max(yhi, pt[1])
	}
	xlo, xhi = math.Floor(xlo)-2, math.Ceil(xhi)+2
	ylo, yhi = math.Floor(ylo)-2, math.Ceil(yhi)+2
	span := math.Max(minSpan, math.Max(xhi-xlo, yhi-ylo))
	xlo -= math.Floor((span - (xhi - xlo)) / 2)
	ylo -= math.Floor((span - (yhi - ylo)) / 2)
	return newGraphWindow(xlo, xlo+span, ylo, ylo+span)
}

// parabolaPlane makes a square plane for y = a·x² + b·x + c that shows the
// x-axis, the vertex with some of the curve beyond it, and the given x-values
// (such as the roots). If the vertex is too far from the x-axis for both, the
// window keeps the part that matters: the x-axis and the solutions when the
// curve crosses it, otherwise the vertex.
func parabolaPlane(a, b, c float64, keyXs ...float64) graphWindow {
	vertexX := -b / (2 * a)
	vertexY := a*vertexX*vertexX + b*vertexX + c
	xlo, xhi := math.Min(0, vertexX), math.Max(0, vertexX)
	for _, x := range keyXs {
		xlo, xhi = math.Min(xlo, x), math.Max(xhi, x)
	}
	xlo, xhi = math.Floor(xlo)-2, math.Ceil(xhi)+2
	span := math.Max(10, xhi-xlo)
	// Work as if the parabola opens up; flip at the end if it opens down.
	opensUp := a > 0
	lowest := vertexY
	if !opensUp {
		lowest = -vertexY
	}
	ylo := math.Floor(math.Min(0, lowest)) - 2
	top := math.Max(2, math.Ceil(lowest)+5) // room for the curve to rise past the vertex
	if need := top - ylo; need <= 24 {
		span = math.Max(span, need)
	} else if lowest < 0 {
		ylo = 3 - span // the curve crosses the x-axis: show it and the crossings
	} else {
		ylo = math.Floor(lowest) - 2 // no crossings: show the vertex
	}
	xlo -= math.Floor((span - (xhi - xlo)) / 2)
	yhi := ylo + span
	if !opensUp {
		ylo, yhi = -yhi, -ylo
	}
	return newGraphWindow(xlo, xlo+span, ylo, yhi)
}

// quadraticFunc returns the function x ↦ a·x² + b·x + c, for drawing.
func quadraticFunc(a, b, c float64) func(float64) float64 {
	return func(x float64) float64 { return a*x*x + b*x + c }
}

// markRoots marks the x-intercepts of a parabola that opens up (or down when
// opensUp is false). Labels go on the side of the x-axis the curve doesn't
// reach between the roots, when there is room; otherwise outside the curve.
func (g graphWindow) markRoots(opensUp bool, roots []float64, labels []string) {
	switch len(roots) {
	case 0:
		return
	case 1:
		pos := "n" // inside the U, which is empty just above its lowest point
		if !opensUp {
			pos = "s"
		}
		g.Point(roots[0], 0, labels[0], pos)
		return
	}
	lo, hi := 0, 1
	if roots[1] < roots[0] {
		lo, hi = 1, 0
	}
	labelWidths := 7.2*float64(len([]rune(labels[lo]))+len([]rune(labels[hi]))) + 30
	left, right := "ne", "nw" // inside, above the axis
	if !opensUp {
		left, right = "se", "sw"
	}
	if (roots[hi]-roots[lo])*g.pixelsPerUnit >= labelWidths {
		g.Point(roots[lo], 0, labels[lo], left)
		g.Point(roots[hi], 0, labels[hi], right)
		return
	}
	// No room between the roots: put the labels outside the curve, on the
	// side the curve doesn't reach, below the row of tick numbers.
	g.Point(roots[lo], 0, "", "").Point(roots[hi], 0, "", "")
	offset := 12 / g.pixelsPerUnit
	if opensUp {
		g.Label(roots[lo], -offset, labels[lo], "sw").Label(roots[hi], -offset, labels[hi], "se")
	} else {
		g.Label(roots[lo], offset, labels[lo], "nw").Label(roots[hi], offset, labels[hi], "ne")
	}
}
