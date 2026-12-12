package lessons

// Lessons for the precalc function topics: quadratic and rational
// inequalities, piecewise functions, and graphs of polynomial and rational
// functions.

import (
	"math"

	"github.com/BosBJJ/infinitutor/internal/figures"
	"github.com/BosBJJ/infinitutor/internal/glossary"
	"github.com/BosBJJ/infinitutor/internal/mathfmt"
)

func init() {
	fx := mathfmt.MathHTML("<i>f</i>(" + varX + ")")
	m := func(s string) string { return mathfmt.MathHTML(s) }
	frac := mathfmt.StackedFractionHTML
	sq := mathfmt.SuperscriptHTML("2")

	registerLessons(map[string]Lesson{
		"quad_ineq": {
			Words: []string{"inequality", "boundary_point", "test_point", "sign_chart"},
			Idea: "To solve a " + glossary.Term("quadratic") + " " + glossary.Term("inequality") + " like " + m(varX+sq+" − "+varX+" − 6 &lt; 0") + ", find where the expression equals 0 (the " +
				glossary.Term("boundary_point", "boundary points") + "), then figure out on which side of them it's positive or negative.",
			Figures: quadIneqLessonFigures(),
			Why: "An expression like " + m("("+varX+" + 2)("+varX+" − 3)") + " can only change from positive to negative by passing through 0, and it's 0 only at " + m(varX+" = −2") + " and " + m(varX+" = 3") +
				". Between those numbers the sign never changes, so testing one number per interval tells you the sign of the whole interval. Try " + m(varX+" = 0") + ": " + m("(2)(−3) = −6") +
				", negative, so the whole middle interval is negative. On the graph, that's where the " + glossary.Term("parabola") + " dips below the x-axis.",
			Method: []string{
				"Get 0 on one side: move every term to the left.",
				glossary.Term("factoring", "Factor") + " and find the boundary points: the numbers that make each factor 0.",
				"Mark them on a number line. They cut it into three intervals.",
				"Pick a " + glossary.Term("test_point") + " in each interval and find the sign of the expression there. Write + or − above the interval: that's a " + glossary.Term("sign_chart") + ".",
				"Keep the intervals with the sign you want: &lt; 0 means negative, &gt; 0 means positive.",
				"With ≤ or ≥ the boundary points are included (filled dots); with &lt; or &gt; they aren't (open dots).",
			},
			Tip: "For " + m(varX+sq) + " with a positive number in front, the parabola opens up, so it's negative <b>between</b> its x-intercepts and positive <b>outside</b> them. Use that to check your sign chart. Type the answer as inequalities, like x &lt; -2 or x &gt;= 3 (or -2 &lt;= x &lt;= 3 for the numbers between). Interval notation such as (-inf, -2) U [3, inf) works too.",
		},
		"rational_ineq": {
			Words: []string{"rational_function", "boundary_point", "sign_chart", "test_point"},
			Idea: "A fraction with " + m(varX) + " in it can only change sign where its top is 0 or its bottom is 0. Mark those " + glossary.Term("boundary_point", "boundary points") +
				", test one number in each interval, and keep the intervals with the sign you want.",
			Figures: rationalIneqLessonFigures(),
			Why: "A fraction is positive when its top and bottom have the same sign and negative when they differ. The top and bottom of " + m(frac(varX+" − 1", varX+" + 2")) +
				" only switch sign at 1 and at −2. Testing " + m(varX+" = 0") + " gives " + m(frac("−1", "2")) + ", negative, so the whole interval between −2 and 1 is negative. " +
				"The bottom's zero is special: at " + m(varX+" = −2") + " you'd divide by 0, so −2 is never part of an answer, even with ≥ or ≤.",
			Method: []string{
				"Make sure one side is 0 and the other is a single fraction.",
				"Find the zeros of the top and of the bottom. These are the boundary points.",
				"Mark them on a number line. The bottom's zeros always get open dots.",
				"Test one number in each interval and write the sign (+ or −) above it.",
				"Keep the intervals with the sign you want. Fill the top's zeros only if the sign is ≤ or ≥.",
			},
			Tip: "Don't multiply both sides by the bottom to clear the fraction: you don't know if it's positive or negative, and multiplying by a negative flips the sign. The sign chart avoids that trap. Type the answer as inequalities (x &lt; 1 or x &gt;= 4) or in interval notation ((-inf, 1) U [4, inf)). The bottom’s zero always gets &lt; or &gt;, never ≤ or ≥.",
		},
		"piecewise": {
			Words: []string{"piecewise_function", "function", "inequality"},
			Idea: "A " + glossary.Term("piecewise_function") + " uses different rules for different inputs. Each row says “use this rule <b>if</b> " + m(varX) + " is in this range”. To find " + fx +
				", first find the row whose condition " + m(varX) + " fits, then use only that row.",
			Figures: piecewiseLessonFigures(),
			Why: "Think of a phone plan: $20 a month up to 5 GB, then $20 plus $10 for every GB over. One rule wouldn't describe that, so the function switches rules at 5. " +
				"For " + m("<i>f</i>("+varX+") = "+varX+" + 2") + " when " + m(varX+" &lt; 1") + " and " + m("<i>f</i>("+varX+") = 4 − "+varX) + " when " + m(varX+" ≥ 1") +
				": " + m("<i>f</i>(−3)") + " uses the first rule (−3 is less than 1), giving " + m("−3 + 2 = −1") + ". " + m("<i>f</i>(1)") + " uses the second rule, because 1 isn't less than 1 but it is ≥ 1: " + m("4 − 1 = 3") + ".",
			Method: []string{
				"Read the conditions on the right. Exactly one of them fits your input.",
				"Watch the boundary numbers: &lt; leaves the number out, ≤ includes it.",
				"Put the input into that row's rule only, and work it out.",
				"On a graph, a filled dot means that point is on the graph; an open dot means it isn't. Read the height above your input from the filled dot.",
			},
			Tip: "A constant row such as “5 if " + m(varX+" ≥ 2") + "” gives 5 for every input in its range: there's nothing to plug in.",
		},
		"poly_graph": {
			Words: []string{"zero_function", "multiplicity", "end_behavior", "degree_polynomial", "leading_coefficient"},
			Idea: "You can sketch a polynomial from its factored form. The " + glossary.Term("zero_function", "zeros") + " tell you where it meets the x-axis, each zero's " + glossary.Term("multiplicity") +
				" tells you whether it crosses or bounces there, and the " + glossary.Term("degree_polynomial", "degree") + " and " + glossary.Term("leading_coefficient") + " tell you where the ends go.",
			Figures: polyGraphLessonFigures(),
			Why: "In " + m("<i>f</i>("+varX+") = ("+varX+" + 2)("+varX+" − 1)("+varX+" − 3)") + " a product is 0 only when a factor is 0, so the zeros are −2, 1 and 3. " +
				"A squared factor like " + m("("+varX+" − 1)"+sq) + " is never negative, so the graph stays on the same side of the axis there and bounces. " +
				"Far out, only the biggest power matters: multiplied out, " + m("("+varX+" + 2)("+varX+" − 1)("+varX+" − 3)") + " starts with " + m(mathfmt.VarPowerHTML("x", 3)) + ". A huge positive " + m(varX) +
				" makes it huge and positive (right end up), and a huge negative " + m(varX) + " makes it huge and negative (left end down).",
			Method: []string{
				"Zeros: set each factor equal to 0.",
				"Multiplicity: count how many times each factor appears (its exponent). Odd → the graph crosses the axis. Even → it touches and turns back.",
				"Degree: add up the exponents of all the factors with " + m(varX) + ".",
				"Right end: up if the leading coefficient is positive, down if negative.",
				"Left end: the same as the right end if the degree is even, the opposite if it's odd.",
			},
			Tip: "Degree 2 (a parabola) has both ends the same way; degree 3 has them opposite. Every even degree acts like a parabola at its ends, every odd degree like " + m(mathfmt.VarPowerHTML("x", 3)) + ". When asked where " + m("<i>f</i>("+varX+")") + " goes as " + m(varX+" → ∞") + " or " + m(varX+" → −∞") + ", type <b>infinity</b> (that end goes up) or <b>-infinity</b> (it goes down).",
		},
		"rational_graph": {
			Words: []string{"rational_function", "vertical_asymptote", "horizontal_asymptote", "hole"},
			Idea: "The graph of a " + glossary.Term("rational_function") + " (a fraction of polynomials) breaks where its bottom is 0. If that factor doesn't cancel, the graph shoots up or down beside a " + glossary.Term("vertical_asymptote") +
				". If it cancels, there's just a " + glossary.Term("hole") + ". Far to the left and right, the graph often levels off at a " + glossary.Term("horizontal_asymptote") + ".",
			Figures: rationalGraphLessonFigures(),
			Why: "Dividing by a tiny number gives a huge result: " + m(frac("1", "0.01")+" = 100") + " and " + m(frac("1", "0.0001")+" = 10000") + ". So as " + m(varX) + " gets close to 2, " + m(frac("1", varX+" − 2")) + " blows up: that's the vertical asymptote " + m(varX+" = 2") + ". " +
				"Far away it's the opposite: " + m(frac("1", "1000")) + " is almost 0, so " + m(frac("1", varX+" − 2")+" + 1") + " levels off at " + m("<i>y</i> = 1") + ".",
			Method: []string{
				glossary.Term("factoring", "Factor") + " the top and bottom. Cancel any factor that appears in both: each canceled factor makes a hole at its zero.",
				"Vertical asymptotes: the zeros of the bottom factors that are left.",
				"Horizontal asymptote: compare the highest powers of " + m(varX) + ". Bottom bigger → " + m("<i>y</i> = 0") + ". Same → " + m("<i>y</i>") + " = (top's leading coefficient) ÷ (bottom's). Top bigger → none.",
				"Hole height: put its " + m(varX) + " into the simplified fraction.",
			},
			Tip: "Type asymptotes as equations: a vertical one is " + m(varX+" = number") + ", a horizontal one is " + m("<i>y</i> = number") + ". To write the equation of a shifted " + m("1/"+varX) + " graph, type it like y = 1/(x - 2) + 3.",
		},
	})
}

// ---------- figures for these lessons ----------

// quadIneqLessonFigures shows x² − x − 6 < 0 as the part of the parabola below
// the x-axis, and as a sign chart.
func quadIneqLessonFigures() []string {
	plane := figures.NewPlane(-5, 6, -8, 4)
	plane.Curve(func(x float64) float64 { return x*x - x - 6 }, figures.PenMain)
	plane.AxisInterval(-2, 3, false, false)
	plane.CurveLabel(3.3, -3.5, "y = x² − x − 6", "se", figures.PenMain)
	line := figures.NewNumberLine(-5, 6)
	line.RegionSigns([]float64{-2, 3}, []string{"+", "−", "+"})
	line.Dot(-2, false, "").Dot(3, false, "")
	return []string{
		figures.Figure(plane.SVG("parabola below the x-axis between −2 and 3"),
			"x² − x − 6 &lt; 0 asks where the graph is below the x-axis: between −2 and 3 (highlighted). The answer is −2 &lt; x &lt; 3."),
		figures.Figure(line.SVG("sign chart with plus, minus, plus"),
			"The sign chart for (x + 2)(x − 3): test x = −3 → (−1)(−6) = 6, +. Test x = 0 → (2)(−3) = −6, −. Test x = 4 → (6)(1) = 6, +."),
	}
}

// rationalIneqLessonFigures shows the sign chart and the solution of
// (x − 1)/(x + 2) ≥ 0.
func rationalIneqLessonFigures() []string {
	chart := figures.NewNumberLine(-6, 5)
	chart.RegionSigns([]float64{-2, 1}, []string{"+", "−", "+"})
	chart.Dot(-2, false, "").Dot(1, true, "")
	answer := figures.NewNumberLine(-6, 5)
	answer.Shade(math.Inf(-1), -2, false, false).Shade(1, math.Inf(1), true, false)
	return []string{
		figures.Figure(chart.SVG("sign chart for (x − 1)/(x + 2)"),
			"(x − 1)/(x + 2): the top is 0 at 1 and the bottom is 0 at −2. Testing x = −3, 0 and 2 gives +, −, +. The bottom's zero, −2, gets an open dot."),
		figures.Figure(answer.SVG("solution of (x − 1)/(x + 2) ≥ 0"),
			"(x − 1)/(x + 2) ≥ 0 keeps the + intervals and the top's zero: x &lt; −2 or x ≥ 1."),
	}
}

// piecewiseLessonFigures graphs f(x) = x + 2 for x < 1 and 4 − x for x ≥ 1,
// with the open and filled dots at the switch.
func piecewiseLessonFigures() []string {
	plane := figures.NewPlane(-6, 6, -6, 6)
	plane.CurveOn(func(x float64) float64 { return x + 2 }, -6, 1, figures.PenMain)
	plane.CurveOn(func(x float64) float64 { return 4 - x }, 1, 6, figures.PenMain)
	plane.Point(-3, -1, "(−3, −1)", "se")
	plane.Point(1, 3, "(1, 3)", "e")
	jump := figures.NewPlane(-6, 6, -6, 6)
	jump.CurveOn(func(x float64) float64 { return -2 }, -6, 2, figures.PenMain)
	jump.CurveOn(func(x float64) float64 { return x + 1 }, 2, 6, figures.PenMain)
	jump.Point(2, -2, "(2, −2)", "s")
	jump.OpenPoint(2, 3, "", "")
	jump.Label(2, 3, "open: not on the graph", "w")
	return []string{
		figures.Figure(plane.SVG("graph of a piecewise function"),
			"x + 2 for x &lt; 1, and 4 − x for x ≥ 1. Both pieces reach the point (1, 3) here, so the graph is unbroken."),
		figures.Figure(jump.SVG("graph of a piecewise function with a jump"),
			"−2 for x ≤ 2, and x + 1 for x &gt; 2. At x = 2 the filled dot is the value: f(2) = −2. The open dot at (2, 3) is just where the other piece starts."),
	}
}

// polyGraphLessonFigures shows a cubic that crosses at three zeros and one that
// bounces at a double zero.
func polyGraphLessonFigures() []string {
	crossing := figures.NewPlane(-5, 5, -5, 5)
	crossing.Curve(func(x float64) float64 { return 0.5 * (x + 2) * (x - 1) * (x - 3) }, figures.PenMain)
	crossing.Point(-2, 0, "", "").Point(1, 0, "", "").Point(3, 0, "", "")
	bounce := figures.NewPlane(-5, 5, -5, 5)
	bounce.Curve(func(x float64) float64 { return (x + 2) * (x - 1) * (x - 1) / 2 }, figures.PenMain)
	bounce.Point(-2, 0, "", "").Point(1, 0, "", "").Label(1, -1.1, "bounce", "s")
	return []string{
		figures.Figure(crossing.SVG("cubic crossing the x-axis three times"),
			"½(x + 2)(x − 1)(x − 3): three zeros, each crossed once. Degree 3 (odd) with a positive leading coefficient: left end down, right end up."),
		figures.Figure(bounce.SVG("cubic touching the x-axis at 1"),
			"½(x + 2)(x − 1)²: the zero 1 has multiplicity 2, so the graph touches the axis there and turns back instead of crossing."),
	}
}

// rationalGraphLessonFigures shows 1/(x − 2) + 1 with its asymptotes, and the
// hole in (x² − 1)/(x − 1).
func rationalGraphLessonFigures() []string {
	asymptotes := figures.NewPlane(-4, 8, -5, 7)
	asymptotes.VerticalLine(2, figures.PenGuide).HorizontalLine(1, figures.PenGuide)
	asymptotes.Curve(func(x float64) float64 { return 1/(x-2) + 1 }, figures.PenMain)
	asymptotes.Label(2, 6, "x = 2", "e").Label(7.5, 1, "y = 1", "n")
	hole := figures.NewPlane(-5, 5, -4, 6)
	hole.Curve(func(x float64) float64 { return x + 1 }, figures.PenMain)
	hole.OpenPoint(1, 2, "hole at (1, 2)", "se")
	return []string{
		figures.Figure(asymptotes.SVG("graph of 1/(x − 2) + 1 with dashed asymptotes"),
			"f(x) = 1/(x − 2) + 1. The bottom is 0 at x = 2: a vertical asymptote. Far away the fraction is nearly 0, so the graph levels off at y = 1."),
		figures.Figure(hole.SVG("line with a hole at (1, 2)"),
			"(x² − 1)/(x − 1) = (x + 1)(x − 1)/(x − 1). The x − 1 cancels, leaving the line y = x + 1, but x = 1 is still not allowed: a hole at (1, 2)."),
	}
}
