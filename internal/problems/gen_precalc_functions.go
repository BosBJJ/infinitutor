package problems

// Generators for the precalc function topics: quadratic and rational
// inequalities, piecewise functions, and graphs of polynomial and rational
// functions.

import (
	"math"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/BosBJJ/infinitutor/internal/figures"
	"github.com/BosBJJ/infinitutor/internal/glossary"
	"github.com/BosBJJ/infinitutor/internal/mathfmt"
)

// ---------- shared helpers ----------

// linearFactorHTML writes the factor (x − root), or just x when root is 0.
func linearFactorHTML(root int) string {
	if root == 0 {
		return mathfmt.VarHTML("x")
	}
	return mathfmt.BinomialHTML(1, "x", -root)
}

// linearFactorText is linearFactorHTML as plain text for figure labels: (x − 3).
func linearFactorText(root int) string {
	switch {
	case root == 0:
		return "x"
	case root > 0:
		return "(x − " + strconv.Itoa(root) + ")"
	}
	return "(x + " + strconv.Itoa(-root) + ")"
}

// linearHTML writes x − root without parentheses (just x when root is 0), for
// the top or bottom of a fraction.
func linearHTML(root int) string { return mathfmt.PolynomialHTML("x", 1, -root) }

// lessThanHTML and greaterThanHTML write <, ≤, > or ≥ with spaces around them.
func lessThanHTML(orEqual bool) string {
	if orEqual {
		return " ≤ "
	}
	return " &lt; "
}

func greaterThanHTML(orEqual bool) string {
	if orEqual {
		return " ≥ "
	}
	return " &gt; "
}

// intervalSolutionHTML writes a solution set bounded by lo and hi: the numbers
// between them ("lo < x ≤ hi") when inside, otherwise the numbers outside them
// ("x < lo or x ≥ hi"). loIncluded and hiIncluded say whether each boundary
// number is part of the answer.
func intervalSolutionHTML(lo, hi int, loIncluded, hiIncluded, inside bool) string {
	x := mathfmt.VarHTML("x")
	if inside {
		return mathfmt.MathHTML(mathfmt.NumHTML(lo) + lessThanHTML(loIncluded) + x + lessThanHTML(hiIncluded) + mathfmt.NumHTML(hi))
	}
	return mathfmt.MathHTML(x+lessThanHTML(loIncluded)+mathfmt.NumHTML(lo)) + " or " + mathfmt.MathHTML(x+greaterThanHTML(hiIncluded)+mathfmt.NumHTML(hi))
}

// intervalSolutionSet is the set intervalSolutionHTML describes, for grading
// a typed answer.
func intervalSolutionSet(lo, hi int, loIncluded, hiIncluded, inside bool) []Interval {
	l, h := float64(lo), float64(hi)
	if inside {
		return []Interval{{Lo: l, Hi: h, LoClosed: loIncluded, HiClosed: hiIncluded}}
	}
	return []Interval{{Lo: math.Inf(-1), Hi: l, HiClosed: loIncluded}, {Lo: h, Hi: math.Inf(1), LoClosed: hiIncluded}}
}

// intervalSolutionFigure shades a solution set like intervalSolutionHTML's on a
// number line, with filled dots for included boundary numbers and open dots
// for the others.
func intervalSolutionFigure(lo, hi int, loIncluded, hiIncluded, inside bool, caption string) string {
	line := numberLineAround(10, float64(lo), float64(hi))
	if inside {
		line.Shade(float64(lo), float64(hi), loIncluded, hiIncluded)
	} else {
		line.Shade(math.Inf(-1), float64(lo), false, loIncluded)
		line.Shade(float64(hi), math.Inf(1), hiIncluded, false)
	}
	return stepFigure(line.SVG("solution on a number line"), caption)
}

// signChartFigure draws a sign chart: the two boundary numbers as dots (filled
// where included) and the sign of the expression above each of the three
// intervals.
func signChartFigure(lo, hi int, loIncluded, hiIncluded bool, signs []string, caption string) string {
	line := numberLineAround(10, float64(lo), float64(hi))
	line.RegionSigns([]float64{float64(lo), float64(hi)}, signs)
	line.Dot(float64(lo), loIncluded, "").Dot(float64(hi), hiIncluded, "")
	return stepFigure(line.SVG("sign chart"), caption)
}

// twoDistinctRoots picks whole numbers lo < hi in [−6, 6] at least minGap and
// at most maxGap apart, both nonzero if nonZero is set.
func twoDistinctRoots(r *rand.Rand, minGap, maxGap int, nonZero bool) (lo, hi int) {
	for {
		lo, hi = randInt(r, -6, 6), randInt(r, -6, 6)
		if lo > hi {
			lo, hi = hi, lo
		}
		if gap := hi - lo; gap < minGap || gap > maxGap || (nonZero && (lo == 0 || hi == 0)) {
			continue
		}
		return lo, hi
	}
}

// testPointsAround gives one whole number in each of the three intervals cut
// by lo < hi (which are at least 2 apart): left of lo, between, right of hi.
func testPointsAround(lo, hi int) [3]int {
	middle := (lo + hi) / 2
	if middle <= lo {
		middle = lo + 1
	}
	return [3]int{lo - 1, middle, hi + 1}
}

// signSymbol is "+" for a positive number and "−" for a negative one.
func signSymbol(v float64) string {
	if v < 0 {
		return "−"
	}
	return "+"
}

// ---------- quadratic inequalities ----------

const (
	quadIneqStandard     = iota // x² + bx + c < 0
	quadIneqMoveConstant        // x² + bx < k: get 0 on one side first
	quadIneqFromGraph           // the parabola is shown; read the answer off it
)

// GenQuadIneq makes a quadratic inequality whose solution set is typed as
// inequalities or in interval notation.
func GenQuadIneq(r *rand.Rand) Problem {
	return quadIneqProblem(r, r.IntN(3))
}

func quadIneqProblem(r *rand.Rand, form int) Problem {
	maxGap := 9
	if form == quadIneqFromGraph {
		maxGap = 5 // keep the parabola's dip small enough for a readable grid
	}
	lo, hi := twoDistinctRoots(r, 2, maxGap, form == quadIneqMoveConstant)
	b, c := -(lo + hi), lo*hi
	op := pickOne(r, "<", ">", "<=", ">=")
	inside := op == "<" || op == "<="
	orEqual := op == "<=" || op == ">="
	quad := mathfmt.PolynomialHTML("x", 1, b, c)
	factored := linearFactorHTML(lo) + linearFactorHTML(hi)
	answer := intervalSolutionHTML(lo, hi, orEqual, orEqual, inside)
	wantWord := "positive"
	if inside {
		wantWord = "negative"
	}
	includeWords := "The sign has no “or equal to”, so the boundary numbers themselves are left out (open dots)."
	if orEqual {
		includeWords = "The sign includes “or equal to”, and the boundary numbers make the expression exactly 0, so they are included (filled dots)."
	}
	whichPart := "the two outside intervals"
	if inside {
		whichPart = "the middle interval"
	}

	var p Problem
	switch form {
	case quadIneqFromGraph:
		fx := "<i>f</i>(" + mathfmt.VarHTML("x") + ")"
		where := "above"
		if inside {
			where = "below"
		}
		p.Prompt = "The graph of the " + glossary.Term("quadratic") + " function " + mathfmt.MathHTML("<i>y</i> = "+fx) + " is shown. Use it to solve " +
			mathfmt.MathHTML(fx+" "+opHTML[op]+" 0") + "." + figures.Figure(quadIneqPromptGraph(b, c, lo, hi), "")
		p.Steps = []string{
			mathfmt.MathHTML(fx+" "+opHTML[op]+" 0") + " asks: where is the graph " + where + " the x-axis (" + wantWord + " heights)" + map[bool]string{true: ", or touching it", false: ""}[orEqual] + "?",
			"Find where the graph meets the x-axis, its " + glossary.Term("x_intercept", "x-intercepts") + ": " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(lo)) + " and " +
				mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(hi)) + ". These are the " + glossary.Term("boundary_point", "boundary points") + ".",
			"The " + glossary.Term("parabola") + " opens upward, so it dips <b>below</b> the axis between the intercepts and is <b>above</b> it outside them. You want " + where + ", so take " + whichPart + ". " + includeWords +
				stepFigure(quadIneqAnswerGraph(b, c, lo, hi, orEqual, inside), "The part of the x-axis where the graph is "+where+" the axis is highlighted."),
		}
	default:
		if form == quadIneqMoveConstant {
			left := mathfmt.PolynomialHTML("x", 1, b, 0)
			p.Prompt = "Solve the inequality: " + mathfmt.MathHTML(left+" "+opHTML[op]+" "+mathfmt.NumHTML(-c))
			p.Steps = []string{"To use signs (positive or negative), you need 0 on one side. " + moveConstant(-c) + mathfmt.MathHTML(quad+" "+opHTML[op]+" 0")}
		} else {
			p.Prompt = "Solve the inequality: " + mathfmt.MathHTML(quad+" "+opHTML[op]+" 0")
			p.Steps = []string{"This is a " + glossary.Term("quadratic") + " " + glossary.Term("inequality") + " with 0 on one side, so the question is: for which " +
				mathfmt.MathHTML(mathfmt.VarHTML("x")) + " is " + mathfmt.MathHTML(quad) + " " + wantWord + map[bool]string{true: " or zero", false: ""}[orEqual] + "?"}
		}
		tests := testPointsAround(lo, hi)
		var checks []string
		signs := make([]string, 3)
		for i, t := range tests {
			v1, v2 := t-lo, t-hi
			signs[i] = signSymbol(float64(v1 * v2))
			checks = append(checks, mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(t))+": "+
				mathfmt.MathHTML("("+mathfmt.NumHTML(v1)+")("+mathfmt.NumHTML(v2)+") = "+mathfmt.NumHTML(v1*v2))+", "+signWord(v1*v2))
		}
		p.Steps = append(p.Steps,
			"Find the "+glossary.Term("boundary_point", "boundary points")+", where it equals 0. "+glossary.Term("factoring", "Factor")+": "+mathfmt.MathHTML(quad+" = "+factored)+
				", which is 0 when "+mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(lo))+" or "+mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(hi))+".",
			"These two numbers cut the number line into three intervals, and the sign can only change at them. Pick a "+glossary.Term("test_point")+" in each interval and put it into the factored form: "+
				strings.Join(checks, "; ")+"."+
				signChartFigure(lo, hi, orEqual, orEqual, signs[:], "The "+glossary.Term("sign_chart")+": + where "+linearFactorText(lo)+linearFactorText(hi)+" is positive, − where it's negative."),
			"You want "+wantWord+", so take "+whichPart+". "+includeWords,
			"The graph says the same thing: the "+glossary.Term("parabola")+" is below the x-axis between "+mathfmt.MathHTML(mathfmt.NumHTML(lo))+" and "+mathfmt.MathHTML(mathfmt.NumHTML(hi))+" and above it outside."+
				stepFigure(quadIneqAnswerGraph(b, c, lo, hi, orEqual, inside), "The solution is highlighted on the x-axis."),
		)
	}
	p.Steps = append(p.Steps, "Answer: "+answer+"."+intervalSolutionFigure(lo, hi, orEqual, orEqual, inside, "Every shaded number is a solution."))
	p = setAnswer(p, intervalSolutionSet(lo, hi, orEqual, orEqual, inside))
	p.Display = answer
	return p
}

// quadIneqPromptGraph draws y = x² + bx + c with its x-intercepts marked but
// not labelled, for reading off a grid.
func quadIneqPromptGraph(b, c, lo, hi int) string {
	window := parabolaPlane(1, float64(b), float64(c), float64(lo), float64(hi))
	window.Curve(quadraticFunc(1, float64(b), float64(c)), figures.PenMain)
	window.Point(float64(lo), 0, "", "").Point(float64(hi), 0, "", "")
	return window.SVG("graph of a parabola crossing the x-axis twice")
}

// quadIneqAnswerGraph draws y = x² + bx + c with the solution set of the
// inequality highlighted on the x-axis.
func quadIneqAnswerGraph(b, c, lo, hi int, orEqual, inside bool) string {
	window := parabolaPlane(1, float64(b), float64(c), float64(lo), float64(hi))
	window.Curve(quadraticFunc(1, float64(b), float64(c)), figures.PenMain)
	if inside {
		window.AxisInterval(float64(lo), float64(hi), orEqual, orEqual)
	} else {
		window.AxisInterval(math.Inf(-1), float64(lo), false, orEqual)
		window.AxisInterval(float64(hi), math.Inf(1), orEqual, false)
	}
	return window.SVG("parabola with the solution highlighted on the x-axis")
}

// ---------- rational inequalities ----------

// GenRationalIneq makes a rational inequality: solve (x − a)/(x − b) compared
// with 0 (typed as a solution set), find its critical numbers, or solve
// k/(x − b) compared with 0 (typed as an inequality).
func GenRationalIneq(r *rand.Rand) Problem {
	switch r.IntN(4) {
	case 0:
		return rationalIneqCriticalNumbers(r)
	case 1:
		return rationalIneqConstantTop(r)
	}
	return rationalIneqTwoFactors(r)
}

// rationalIneqTwoFactors solves (x − top)/(x − bottom) op 0 by a sign chart.
func rationalIneqTwoFactors(r *rand.Rand) Problem {
	top, bottom := twoDistinctRoots(r, 2, 9, false)
	if r.IntN(2) == 0 {
		top, bottom = bottom, top
	}
	lo, hi := min(top, bottom), max(top, bottom)
	op := pickOne(r, "<", ">", "<=", ">=")
	inside := op == "<" || op == "<="
	orEqual := op == "<=" || op == ">="
	included := func(v int) bool { return v == top && orEqual }
	fraction := mathfmt.StackedFractionHTML(linearHTML(top), linearHTML(bottom))
	answer := intervalSolutionHTML(lo, hi, included(lo), included(hi), inside)
	x := mathfmt.VarHTML("x")
	wantWord := "positive"
	if inside {
		wantWord = "negative"
	}
	var p Problem
	p.Prompt = "Solve the inequality: " + mathfmt.MathHTML(fraction+" "+opHTML[op]+" 0")
	topWords := "The top is 0 at " + mathfmt.MathHTML(x+" = "+mathfmt.NumHTML(top)) + ". There the fraction equals 0, which "
	if orEqual {
		topWords += "the “or equal to” allows, so " + mathfmt.MathHTML(mathfmt.NumHTML(top)) + " is included (filled dot)."
	} else {
		topWords += "the sign doesn't allow (no “or equal to”), so " + mathfmt.MathHTML(mathfmt.NumHTML(top)) + " is left out (open dot)."
	}
	tests := testPointsAround(lo, hi)
	var checks []string
	signs := make([]string, 3)
	for i, t := range tests {
		up, down := t-top, t-bottom
		signs[i] = signSymbol(float64(up) / float64(down))
		checks = append(checks, mathfmt.MathHTML(x+" = "+mathfmt.NumHTML(t))+": "+
			mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.NumHTML(up), mathfmt.NumHTML(down)))+" is "+map[bool]string{true: "negative", false: "positive"}[signs[i] == "−"])
	}
	whichPart := "the two outside intervals"
	if inside {
		whichPart = "the middle interval"
	}
	p.Steps = []string{
		"A " + glossary.Term("rational_function", "fraction with x in it") + " can only change sign where its top or its bottom is 0. These are the " + glossary.Term("boundary_point", "boundary points") + ". " +
			"The top, " + mathfmt.MathHTML(linearHTML(top)) + ", is 0 when " + mathfmt.MathHTML(x+" = "+mathfmt.NumHTML(top)) + ". The bottom, " + mathfmt.MathHTML(linearHTML(bottom)) + ", is 0 when " + mathfmt.MathHTML(x+" = "+mathfmt.NumHTML(bottom)) + ".",
		"The bottom is 0 at " + mathfmt.MathHTML(x+" = "+mathfmt.NumHTML(bottom)) + ", and you can't divide by 0, so " + mathfmt.MathHTML(mathfmt.NumHTML(bottom)) + " is <b>never</b> in the answer (open dot), whatever the sign. " + topWords,
		"Pick a " + glossary.Term("test_point") + " in each of the three intervals: " + strings.Join(checks, "; ") + "." +
			signChartFigure(lo, hi, included(lo), included(hi), signs, "The "+glossary.Term("sign_chart")+" for "+linearFactorText(top)+" ÷ "+linearFactorText(bottom)+". The open dot at "+minusText(bottom)+" can never be filled."),
		"You want " + wantWord + ", so take " + whichPart + ".",
		"Answer: " + answer + "." + intervalSolutionFigure(lo, hi, included(lo), included(hi), inside, "Every shaded number is a solution."),
	}
	p = setAnswer(p, intervalSolutionSet(lo, hi, included(lo), included(hi), inside))
	p.Display = answer
	return p
}

// rationalIneqCriticalNumbers asks for the boundary points of a rational
// inequality: the zeros of its top and bottom.
func rationalIneqCriticalNumbers(r *rand.Rand) Problem {
	top, bottom := twoDistinctRoots(r, 1, 9, false)
	if r.IntN(2) == 0 {
		top, bottom = bottom, top
	}
	op := pickOne(r, "<", ">", "<=", ">=")
	x := mathfmt.VarHTML("x")
	fraction := mathfmt.StackedFractionHTML(linearHTML(top), linearHTML(bottom))
	var p Problem
	p.Prompt = "To solve " + mathfmt.MathHTML(fraction+" "+opHTML[op]+" 0") + " with a " + glossary.Term("sign_chart") + ", you first need its " + glossary.Term("boundary_point", "boundary points") +
		": the numbers where the top or the bottom equals 0. Find them."
	p.Hint = "Separate the numbers with commas."
	p.Steps = []string{
		"A fraction can only switch between positive and negative where its top is 0 (the fraction becomes 0) or its bottom is 0 (the fraction is undefined). Everywhere else it keeps its sign.",
		"The top, " + mathfmt.MathHTML(linearHTML(top)) + ", is 0 when " + mathfmt.MathHTML(x+" = "+mathfmt.NumHTML(top)) + ".",
		"The bottom, " + mathfmt.MathHTML(linearHTML(bottom)) + ", is 0 when " + mathfmt.MathHTML(x+" = "+mathfmt.NumHTML(bottom)) + ". This one can never be part of a solution, because you can't divide by 0.",
		"The boundary points are " + mathfmt.MathHTML(mathfmt.NumHTML(min(top, bottom))) + " and " + mathfmt.MathHTML(mathfmt.NumHTML(max(top, bottom))) + ". Next you would test one number in each interval between them.",
	}
	return solutionListAnswer(p, []mathfmt.Frac{mathfmt.IntFrac(min(top, bottom)), mathfmt.IntFrac(max(top, bottom))})
}

// rationalIneqConstantTop solves k/(x − b) op 0: the top is never 0, so only
// the bottom's sign matters, and the answer is one inequality.
func rationalIneqConstantTop(r *rand.Rand) Problem {
	k, bottom := randNonZero(r, -9, 9), randInt(r, -8, 8)
	op := pickOne(r, "<", ">", "<=", ">=")
	wantPositive := op == ">" || op == ">="
	// The fraction is positive when x − bottom has the same sign as k.
	bottomPositive := wantPositive == (k > 0)
	sol := "<"
	if bottomPositive {
		sol = ">"
	}
	x := mathfmt.VarHTML("x")
	fraction := mathfmt.StackedFractionHTML(mathfmt.NumHTML(k), linearHTML(bottom))
	var p Problem
	p.Prompt = "Solve the inequality: " + mathfmt.MathHTML(fraction+" "+opHTML[op]+" 0")
	p.Hint = "Type something like x > 4 (use <, >, <=, >=)."
	wantWord := "negative"
	if wantPositive {
		wantWord = "positive"
	}
	bottomWord := "negative"
	if bottomPositive {
		bottomWord = "positive"
	}
	p.Steps = []string{
		"The top, " + mathfmt.MathHTML(mathfmt.NumHTML(k)) + ", is never 0, so the fraction is never 0. " + map[bool]string{true: "The “or equal to” part can never happen, so it adds nothing.", false: "So the fraction is always either positive or negative."}[op == "<=" || op == ">="],
		"The top is " + signWord(k) + ". A fraction is positive when top and bottom have the same sign, negative when they differ. You want the fraction " + wantWord + ", so the bottom must be " + bottomWord + ": " +
			mathfmt.MathHTML(linearHTML(bottom)+" "+opHTML[sol]+" 0") + ".",
		"Solve that: " + mathfmt.MathHTML(x+" "+opHTML[sol]+" "+mathfmt.NumHTML(bottom)) + ". The number " + mathfmt.MathHTML(mathfmt.NumHTML(bottom)) + " itself is left out: it would make the bottom 0.",
		"Show the answer on a number line. " + inequalityPictureWords(sol, bottom) + inequalityFigure(sol, bottom),
	}
	p.Kind = KindIneq
	p.Ans.Op = sol
	p.Ans.Value = float64(bottom)
	p.Canonical = "x" + sol + strconv.Itoa(bottom)
	p.Display = mathfmt.MathHTML(x + " " + opHTML[sol] + " " + mathfmt.NumHTML(bottom))
	return p
}

// ---------- piecewise functions ----------

// piece is one rule of a piecewise function: a polynomial (coefficients from
// the highest power down) used for x between lo and hi. An end at ±∞ is open
// ended; loIn and hiIn say whether a finite end is included.
type piece struct {
	coeffs     []int
	lo, hi     float64
	loIn, hiIn bool
}

func (pc piece) at(x float64) float64 {
	v := 0.0
	for _, c := range pc.coeffs {
		v = v*x + float64(c)
	}
	return v
}

func (pc piece) atInt(x int) int {
	v := 0
	for _, c := range pc.coeffs {
		v = v*x + c
	}
	return v
}

func (pc piece) contains(x float64) bool {
	if x < pc.lo || x > pc.hi || (x == pc.lo && !pc.loIn) || (x == pc.hi && !pc.hiIn) {
		return false
	}
	return true
}

// conditionHTML writes the piece's condition, such as "x < 1" or "−2 ≤ x ≤ 3".
func (pc piece) conditionHTML() string {
	x := mathfmt.VarHTML("x")
	switch {
	case math.IsInf(pc.lo, -1):
		return x + lessThanHTML(pc.hiIn) + mathfmt.NumHTML(int(pc.hi))
	case math.IsInf(pc.hi, 1):
		return x + greaterThanHTML(pc.loIn) + mathfmt.NumHTML(int(pc.lo))
	}
	return mathfmt.NumHTML(int(pc.lo)) + lessThanHTML(pc.loIn) + x + lessThanHTML(pc.hiIn) + mathfmt.NumHTML(int(pc.hi))
}

// conditionCheckHTML says whether x = k meets the piece's condition.
func (pc piece) conditionCheckHTML(k int) string {
	mark := "no ✗"
	if pc.contains(float64(k)) {
		mark = "<b>yes ✓</b>"
	}
	return "is " + mathfmt.MathHTML(strings.ReplaceAll(pc.conditionHTML(), mathfmt.VarHTML("x"), mathfmt.NumHTML(k))) + "? " + mark
}

// piecewiseHTML writes f(x) with a brace and one row per piece: the rule and,
// beside it, when it applies.
func piecewiseHTML(pieces []piece) string {
	var rows strings.Builder
	for _, pc := range pieces {
		rows.WriteString(`<span>` + mathfmt.PolynomialHTML("x", pc.coeffs...) + `</span><span>if ` + pc.conditionHTML() + `</span>`)
	}
	braceSize := "2.4em"
	if len(pieces) > 2 {
		braceSize = "3.4em"
	}
	return `<span class="math piecewise" style="display:inline-flex;align-items:center;vertical-align:middle;gap:2px"><i>f</i>(` + mathfmt.VarHTML("x") + `) = ` +
		`<span style="font-size:` + braceSize + `;font-weight:200;line-height:1">{</span>` +
		`<span style="display:inline-grid;grid-template-columns:auto auto;column-gap:1.4em;row-gap:0.2em;text-align:left">` + rows.String() + `</span></span>`
}

// piecewiseGraph draws each piece on its own interval, with a filled dot at an
// included end and an open dot at an excluded one, and marks (k, f(k)) with a
// dashed line up from the x-axis when mark is set.
func piecewiseGraph(pieces []piece, window float64, k int, mark bool) string {
	plane := figures.NewPlane(-window, window, -window, window)
	for _, pc := range pieces {
		from, to := math.Max(pc.lo, -window), math.Min(pc.hi, window)
		plane.CurveOn(pc.at, from, to, figures.PenMain)
	}
	for _, pc := range pieces {
		for _, end := range []struct {
			x  float64
			in bool
		}{{pc.lo, pc.loIn}, {pc.hi, pc.hiIn}} {
			if math.IsInf(end.x, 0) {
				continue
			}
			if end.in {
				plane.Point(end.x, pc.at(end.x), "", "")
			} else {
				plane.OpenPoint(end.x, pc.at(end.x), "", "")
			}
		}
	}
	if mark {
		value := 0
		for _, pc := range pieces {
			if pc.contains(float64(k)) {
				value = pc.atInt(k)
			}
		}
		plane.Segment(float64(k), 0, float64(k), float64(value), figures.PenGuide)
		pos := "e"
		if k > 0 {
			pos = "w"
		}
		plane.Point(float64(k), float64(value), "("+minusText(k)+", "+minusText(value)+")", pos)
	}
	return plane.SVG("graph of a piecewise function")
}

// GenPiecewise makes a piecewise function and asks for f(k): from its
// formula (two or three pieces) or read off its graph.
func GenPiecewise(r *rand.Rand) Problem {
	switch r.IntN(3) {
	case 0:
		return piecewiseFromGraph(r)
	case 1:
		return piecewiseFromFormula(r, 3)
	}
	return piecewiseFromFormula(r, 2)
}

// randomPieceRule picks a rule for a piece: a line, a constant, or x² plus a
// constant (allowQuadratic).
func randomPieceRule(r *rand.Rand, allowQuadratic bool) []int {
	kind := r.IntN(3)
	if !allowQuadratic && kind == 2 {
		kind = 0
	}
	switch kind {
	case 1:
		return []int{randInt(r, -6, 6)}
	case 2:
		return []int{pickOne(r, 1, -1), 0, randInt(r, -5, 5)}
	}
	return []int{randNonZero(r, -3, 3), randInt(r, -6, 6)}
}

func piecewiseFromFormula(r *rand.Rand, count int) Problem {
	var pieces []piece
	var boundaries []int
	if count == 2 {
		c := randInt(r, -3, 3)
		boundaries = []int{c}
		leftIn := r.IntN(2) == 0
		pieces = []piece{
			{coeffs: randomPieceRule(r, true), lo: math.Inf(-1), hi: float64(c), hiIn: leftIn},
			{coeffs: randomPieceRule(r, true), lo: float64(c), hi: math.Inf(1), loIn: !leftIn},
		}
	} else {
		c1 := randInt(r, -4, 0)
		c2 := c1 + randInt(r, 2, 4)
		boundaries = []int{c1, c2}
		pieces = []piece{
			{coeffs: randomPieceRule(r, true), lo: math.Inf(-1), hi: float64(c1)},
			{coeffs: []int{randInt(r, -6, 6)}, lo: float64(c1), hi: float64(c2), loIn: true, hiIn: true},
			{coeffs: randomPieceRule(r, true), lo: float64(c2), hi: math.Inf(1)},
		}
	}
	// Ask at a boundary a third of the time: that's where the condition matters most.
	var k int
	if r.IntN(3) == 0 {
		k = pickOne(r, boundaries...)
	} else {
		k = boundaries[0] + randInt(r, -3, 3)
		if count == 3 {
			k = randInt(r, boundaries[0]-3, boundaries[1]+3)
		}
	}
	var used piece
	var checks []string
	for _, pc := range pieces {
		checks = append(checks, pc.conditionCheckHTML(k))
		if pc.contains(float64(k)) {
			used = pc
		}
	}
	value := used.atInt(k)
	x := mathfmt.VarHTML("x")
	fk := "<i>f</i>(" + mathfmt.NumHTML(k) + ")"
	var p Problem
	p.Prompt = "Let " + piecewiseHTML(pieces) + "<br>Find " + mathfmt.MathHTML(fk) + "."
	rule := mathfmt.PolynomialHTML("x", used.coeffs...)
	useRow := "Use that row's rule, " + mathfmt.MathHTML(rule) + ", and put in " + mathfmt.MathHTML(mathfmt.NumHTML(k)) + ": " + mathfmt.MathHTML(fk+" = "+mathfmt.SubstitutionChainHTML(k, used.coeffs...)) + "."
	if len(used.coeffs) == 1 {
		useRow = "That row's rule is the constant " + mathfmt.MathHTML(mathfmt.NumHTML(value)) + ": the output is " + mathfmt.MathHTML(mathfmt.NumHTML(value)) + " for every input in its interval, so " + mathfmt.MathHTML(fk+" = "+mathfmt.NumHTML(value)) + "."
	}
	p.Steps = []string{
		"A " + glossary.Term("piecewise_function") + " has a different rule for different inputs. The condition on the right of each row says when to use that row.",
		"Check which condition " + mathfmt.MathHTML(x+" = "+mathfmt.NumHTML(k)) + " meets: " + strings.Join(checks, "; ") + ". Exactly one row fits.",
		useRow,
	}
	if piecewiseFitsWindow(pieces, 7, k) {
		p.Steps = append(p.Steps, "On the graph, each rule is drawn only over its own interval. A filled dot means that end is included, an open dot means it isn't."+
			stepFigure(piecewiseGraph(pieces, 7, k, true), "Above x = "+minusText(k)+" the graph is at height "+minusText(value)+"."))
	}
	return integerAnswer(p, value)
}

// piecewiseFitsWindow reports whether every piece's ends and the asked point
// stay inside a window of ±window, so the graph shows them.
func piecewiseFitsWindow(pieces []piece, window float64, k int) bool {
	inside := func(v float64) bool { return math.Abs(v) <= window-0.5 }
	for _, pc := range pieces {
		for _, end := range []float64{pc.lo, pc.hi} {
			if !math.IsInf(end, 0) && !inside(pc.at(end)) {
				return false
			}
		}
		if pc.contains(float64(k)) && !inside(pc.at(float64(k))) {
			return false
		}
	}
	return true
}

// piecewiseFromGraph shows the graph of a piecewise function made of lines and
// asks for f(k), often right at the jump.
func piecewiseFromGraph(r *rand.Rand) Problem {
	const window = 6
	var pieces []piece
	var k int
	for {
		c := randInt(r, -2, 2)
		leftIn := r.IntN(2) == 0
		pieces = []piece{
			{coeffs: []int{randInt(r, -2, 2), randInt(r, -4, 4)}, lo: math.Inf(-1), hi: float64(c), hiIn: leftIn},
			{coeffs: []int{randInt(r, -2, 2), randInt(r, -4, 4)}, lo: float64(c), hi: math.Inf(1), loIn: !leftIn},
		}
		if pieces[0].atInt(c) == pieces[1].atInt(c) {
			continue // no jump: the open and filled dots would sit on top of each other
		}
		if r.IntN(2) == 0 {
			k = c
		} else {
			k = c + randNonZero(r, -4, 4)
		}
		if math.Abs(float64(k)) > window-1 || !piecewiseFitsWindow(pieces, window, k) {
			continue
		}
		break
	}
	var used piece
	for _, pc := range pieces {
		if pc.contains(float64(k)) {
			used = pc
		}
	}
	value := used.atInt(k)
	c := int(pieces[0].hi)
	fk := "<i>f</i>(" + mathfmt.NumHTML(k) + ")"
	var p Problem
	p.Prompt = "The whole graph of the " + glossary.Term("piecewise_function") + " " + mathfmt.MathHTML("<i>f</i>") + " is shown. Use it to find " + mathfmt.MathHTML(fk) + "." +
		figures.Figure(piecewiseGraph(pieces, window, k, false), "")
	p.Steps = []string{
		mathfmt.MathHTML(fk) + " is the height of the graph above (or below) " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(k)) + " on the x-axis.",
	}
	if k == c {
		p.Steps = append(p.Steps, "At "+mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(c))+" the graph jumps, and there are two dots. An <b>open</b> dot means that point is <b>not</b> on the graph; a <b>filled</b> dot means it is. "+
			"The open dot is at height "+mathfmt.MathHTML(mathfmt.NumHTML(otherPiece(pieces, used).atInt(c)))+", the filled one at "+mathfmt.MathHTML(mathfmt.NumHTML(value))+". Use the filled dot.")
	} else {
		p.Steps = append(p.Steps, "Go to "+mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(k))+" on the x-axis and move straight up or down until you hit the graph. There's only one piece there, so there's no doubt which height to read.")
	}
	p.Steps = append(p.Steps, "The graph is at height "+mathfmt.MathHTML(mathfmt.NumHTML(value))+", so "+mathfmt.MathHTML(fk+" = "+mathfmt.NumHTML(value))+"."+
		stepFigure(piecewiseGraph(pieces, window, k, true), "Straight up (or down) from x = "+minusText(k)+" to the graph."))
	return integerAnswer(p, value)
}

// otherPiece returns the piece that isn't used (of two).
func otherPiece(pieces []piece, used piece) piece {
	if pieces[0].lo == used.lo {
		return pieces[1]
	}
	return pieces[0]
}

// ---------- graphs of polynomials ----------

// polyZero is a zero of a polynomial and how many times its factor repeats.
type polyZero struct{ at, mult int }

func polyDegree(zeros []polyZero) int {
	d := 0
	for _, z := range zeros {
		d += z.mult
	}
	return d
}

// polyValue evaluates lead·(x − z₁)^m₁·(x − z₂)^m₂·…
func polyValue(lead float64, zeros []polyZero, x float64) float64 {
	v := lead
	for _, z := range zeros {
		v *= math.Pow(x-float64(z.at), float64(z.mult))
	}
	return v
}

// polyFactoredHTML writes lead·(x − z₁)^m₁…, such as −2(x + 1)²(x − 3).
func polyFactoredHTML(lead int, zeros []polyZero) string {
	var b strings.Builder
	switch lead {
	case 1:
	case -1:
		b.WriteString("−")
	default:
		b.WriteString(mathfmt.NumHTML(lead))
	}
	for _, z := range zeros {
		f := linearFactorHTML(z.at)
		if z.mult > 1 {
			if z.at == 0 {
				f = mathfmt.VarPowerHTML("x", z.mult)
			} else {
				f += mathfmt.SuperscriptHTML(strconv.Itoa(z.mult))
			}
		}
		b.WriteString(f)
	}
	return b.String()
}

// polyMaxBetweenZeros is the largest height (either sign) the graph reaches
// between its outermost zeros.
func polyMaxBetweenZeros(lead float64, zeros []polyZero) float64 {
	lo, hi := zeros[0].at, zeros[0].at
	for _, z := range zeros {
		lo, hi = min(lo, z.at), max(hi, z.at)
	}
	most := 0.0
	for i := 0; i <= 200; i++ {
		x := float64(lo) + float64(hi-lo)*float64(i)/200
		most = math.Max(most, math.Abs(polyValue(lead, zeros, x)))
	}
	return most
}

// randomPolyZeros picks count distinct whole-number zeros within maxSpan of
// each other, sorted, with the given multiplicities (in random order).
func randomPolyZeros(r *rand.Rand, mults []int, maxSpan int) []polyZero {
	for {
		seen := map[int]bool{}
		var zeros []polyZero
		for range mults {
			v := randInt(r, -4, 4)
			for seen[v] {
				v = randInt(r, -4, 4)
			}
			seen[v] = true
			zeros = append(zeros, polyZero{at: v})
		}
		lo, hi := zeros[0].at, zeros[0].at
		for _, z := range zeros {
			lo, hi = min(lo, z.at), max(hi, z.at)
		}
		if hi-lo > maxSpan {
			continue
		}
		order := r.Perm(len(mults))
		for i := range zeros {
			zeros[i].mult = mults[order[i]]
		}
		// sort by position
		for i := 1; i < len(zeros); i++ {
			for j := i; j > 0 && zeros[j].at < zeros[j-1].at; j-- {
				zeros[j], zeros[j-1] = zeros[j-1], zeros[j]
			}
		}
		return zeros
	}
}

// polyGraph draws y = scale·(the polynomial) on a window 10 wide centred on its
// zeros, marking each zero with a dot (the tick numbers name them). With
// markBounces, each zero the graph only touches gets a "bounce" note on the
// side of the axis the curve doesn't reach.
func polyGraph(scale float64, zeros []polyZero, markBounces bool) string {
	lo, hi := zeros[0].at, zeros[len(zeros)-1].at
	center := float64(int(math.Round(float64(lo+hi) / 2)))
	plane := figures.NewPlane(center-5, center+5, -5, 5) // 10 × 10 keeps a number on every grid line
	plane.Curve(func(x float64) float64 { return polyValue(scale, zeros, x) }, figures.PenMain)
	for _, z := range zeros {
		plane.Point(float64(z.at), 0, "", "")
		if markBounces && z.mult%2 == 0 {
			if polyValue(scale, zeros, float64(z.at)+0.2) > 0 {
				plane.Label(float64(z.at), -1.1, "bounce", "s") // below the row of tick numbers
			} else {
				plane.Label(float64(z.at), 0.3, "bounce", "n")
			}
		}
	}
	return plane.SVG("graph of a polynomial with its zeros marked")
}

// fittedPolyScale picks a scale 2ᵏ so the graph's bumps between the zeros
// reach between about 2 and 4.5 units: tall enough to see, short enough to fit.
func fittedPolyScale(zeros []polyZero) float64 {
	most := polyMaxBetweenZeros(1, zeros)
	scale := 1.0
	for most*scale > 4.5 {
		scale /= 2
	}
	for most*scale*2 <= 4.5 && scale < 8 {
		scale *= 2
	}
	return scale
}

// visiblePolyGraph picks zeros with the given multiplicities and a scale so
// that, on the graph, every bump between neighbouring zeros is tall enough to
// see: a bounce squashed flat against the axis would look like a crossing.
func visiblePolyGraph(r *rand.Rand, mults []int) ([]polyZero, float64) {
	for {
		zeros := randomPolyZeros(r, mults, 6)
		scale := fittedPolyScale(zeros)
		visible := true
		for i := 1; i < len(zeros); i++ {
			left, right := float64(zeros[i-1].at), float64(zeros[i].at)
			bump := 0.0
			for step := 1; step < 40; step++ {
				x := left + (right-left)*float64(step)/40
				bump = math.Max(bump, math.Abs(polyValue(scale, zeros, x)))
			}
			if bump < 0.8 {
				visible = false
			}
		}
		if visible {
			return zeros, scale * float64(randSign(r))
		}
	}
}

// GenPolyGraph asks about the graph of a polynomial: its zeros from a
// factored formula, its end behavior, or its zeros or bounce point read off a
// graph.
func GenPolyGraph(r *rand.Rand) Problem {
	switch r.IntN(4) {
	case 0:
		return polyZerosFromFormula(r)
	case 1:
		return polyEndBehavior(r)
	case 2:
		return polyZerosFromGraph(r)
	}
	return polyBounceFromGraph(r)
}

// polyFormulaZeros picks zeros and a leading number for a polynomial whose
// true graph fits a ±5 window between its zeros.
func polyFormulaZeros(r *rand.Rand, mults []int) (int, []polyZero) {
	for {
		zeros := randomPolyZeros(r, mults, 5)
		lead := pickOne(r, 1, -1, 1, -1, 2, -2)
		if polyMaxBetweenZeros(float64(lead), zeros) <= 4.5 {
			return lead, zeros
		}
	}
}

func polyZerosFromFormula(r *rand.Rand) Problem {
	mults := pickOne(r, []int{1, 1, 1}, []int{2, 1}, []int{1, 1})
	lead, zeros := polyFormulaZeros(r, mults)
	x := mathfmt.VarHTML("x")
	var p Problem
	p.Prompt = "Find all the " + glossary.Term("zero_function", "zeros") + " of " + mathfmt.MathHTML("<i>f</i>("+x+") = "+polyFactoredHTML(lead, zeros)) + "."
	p.Hint = "Separate the zeros with commas."
	var parts, values []string
	var fracs []mathfmt.Frac
	for _, z := range zeros {
		parts = append(parts, mathfmt.MathHTML(linearHTML(z.at)+" = 0")+" gives "+mathfmt.MathHTML(x+" = "+mathfmt.NumHTML(z.at)))
		values = append(values, mathfmt.NumHTML(z.at))
		fracs = append(fracs, mathfmt.IntFrac(z.at))
	}
	p.Steps = []string{
		"A " + glossary.Term("zero_function", "zero") + " of " + mathfmt.MathHTML("<i>f</i>") + " is an input that makes the output 0. On the graph, it's where the graph meets the x-axis.",
		"The formula is a product, and a product is 0 only when one of its factors is 0 (the " + glossary.Term("zero_product") + "). The number in front, " + mathfmt.MathHTML(mathfmt.NumHTML(lead)) + ", is never 0, so set each " + glossary.Term("factor") + " with " + mathfmt.MathHTML(x) + " equal to 0: " + strings.Join(parts, "; ") + ".",
	}
	for _, z := range zeros {
		if z.mult > 1 {
			p.Steps = append(p.Steps, "The factor "+mathfmt.MathHTML(linearFactorHTML(z.at))+" is squared, so it appears twice. Its zero, "+mathfmt.MathHTML(mathfmt.NumHTML(z.at))+
				", is still listed only once; we say it has "+glossary.Term("multiplicity")+" 2. On the graph it shows up as a bounce: the curve touches the axis and turns back.")
		}
	}
	p.Steps = append(p.Steps, "The zeros are "+mathfmt.MathHTML(strings.Join(values, ", "))+"."+
		stepFigure(polyGraph(float64(lead), zeros, true), "The graph meets the x-axis exactly at the zeros."))
	return solutionListAnswer(p, fracs)
}

// endLimitAnswer finishes an end-behavior question about one end: f(x)
// heads to ∞ (up) or −∞ (down), typed as "infinity" or "-infinity".
func endLimitAnswer(p Problem, up bool) Problem {
	upWords := []string{"infinity", "positive infinity", "+infinity", "inf", "+inf", "up"}
	downWords := []string{"-infinity", "negative infinity", "-inf", "minus infinity", "down"}
	p.Hint = "Type infinity or -infinity (∞ and −∞ work too)."
	if up {
		return wordAnswer(p, mathfmt.MathHTML("∞"), upWords, downWords, []string{"infinity", "-infinity"})
	}
	return wordAnswer(p, mathfmt.MathHTML("−∞"), downWords, upWords, []string{"infinity", "-infinity"})
}

func polyEndBehavior(r *rand.Rand) Problem {
	mults := pickOne(r, []int{1, 1, 1}, []int{2, 1}, []int{2, 1, 1}, []int{1, 1, 1, 1}, []int{2, 2})
	lead, zeros := polyFormulaZeros(r, mults)
	degree := polyDegree(zeros)
	even := degree%2 == 0
	rightUp := lead > 0
	leftUp := rightUp == even
	x := mathfmt.VarHTML("x")
	var p Problem
	askRight := r.IntN(2) == 0
	toward, endName := "∞", "right"
	if !askRight {
		toward, endName = "−∞", "left"
	}
	p.Prompt = "Think about the " + glossary.Term("end_behavior") + " of the graph of " + mathfmt.MathHTML("<i>f</i>("+x+") = "+polyFactoredHTML(lead, zeros)) + ". As " +
		mathfmt.MathHTML(x+" → "+toward) + ", what does " + mathfmt.MathHTML("<i>f</i>("+x+")") + " approach: " + mathfmt.MathHTML("∞") + " or " + mathfmt.MathHTML("−∞") + "?"
	var counts []string
	for _, z := range zeros {
		counts = append(counts, strconv.Itoa(z.mult))
	}
	leadWord := "positive"
	if lead < 0 {
		leadWord = "negative"
	}
	p.Steps = []string{
		"Far to the left and right, only the biggest power of " + mathfmt.MathHTML(x) + " matters. Multiplying the formula out would start with " + mathfmt.MathHTML(monomialHTML(lead, "x", degree)) + ": " +
			"the number in front times one " + mathfmt.MathHTML(x) + " from each factor.",
		"Count the " + mathfmt.MathHTML(x) + "'s: " + strings.Join(counts, " + ") + " = " + strconv.Itoa(degree) + ", so the " + glossary.Term("degree_polynomial", "degree") + " is " + strconv.Itoa(degree) +
			" (" + map[bool]string{true: "even", false: "odd"}[even] + "). The " + glossary.Term("leading_coefficient") + " is " + mathfmt.MathHTML(mathfmt.NumHTML(lead)) + " (" + leadWord + ").",
		"Right end: for a big positive " + mathfmt.MathHTML(x) + ", " + mathfmt.MathHTML(monomialHTML(lead, "x", degree)) + " is " + leadWord + " and huge, so the right end goes " + map[bool]string{true: "up", false: "down"}[rightUp] + ".",
		"Left end: " + map[bool]string{
			true:  "an even power makes a negative " + mathfmt.MathHTML(x) + " positive, so the left end goes the <b>same</b> way as the right end.",
			false: "an odd power keeps a negative " + mathfmt.MathHTML(x) + " negative, so the left end goes the <b>opposite</b> way to the right end.",
		}[even] + stepFigure(polyGraph(float64(lead), zeros, false), "The ends of the graph keep going off the top or bottom: that's the end behavior."),
	}
	up := rightUp
	if !askRight {
		up = leftUp
	}
	limit := map[bool]string{true: "∞", false: "−∞"}[up]
	p.Steps = append(p.Steps, "The question asks about the "+endName+" end ("+mathfmt.MathHTML(x+" → "+toward)+"). It goes "+map[bool]string{true: "up", false: "down"}[up]+
		", so "+mathfmt.MathHTML("<i>f</i>("+x+") → "+limit)+". Answer: "+mathfmt.MathHTML(limit)+".")
	return endLimitAnswer(p, up)
}

func polyZerosFromGraph(r *rand.Rand) Problem {
	mults := pickOne(r, []int{1, 1, 1}, []int{2, 1}, []int{1, 1, 2}, []int{1, 1, 1, 1})
	zeros, scale := visiblePolyGraph(r, mults)
	var p Problem
	p.Prompt = "The graph of a polynomial " + mathfmt.MathHTML("<i>f</i>") + " is shown. Find all of its " + glossary.Term("zero_function", "zeros") + "." +
		figures.Figure(polyGraph(scale, zeros, false), "")
	p.Hint = "Separate the zeros with commas."
	var values []string
	var fracs []mathfmt.Frac
	for _, z := range zeros {
		values = append(values, mathfmt.NumHTML(z.at))
		fracs = append(fracs, mathfmt.IntFrac(z.at))
	}
	p.Steps = []string{
		"A " + glossary.Term("zero_function", "zero") + " is an input where " + mathfmt.MathHTML("<i>f</i>("+mathfmt.VarHTML("x")+") = 0") + ": where the graph is at height 0, meaning it touches or crosses the x-axis.",
		"Read the x-values of the marked points on the x-axis: " + mathfmt.MathHTML(strings.Join(values, ", ")) + ". Count both kinds: places where the graph crosses, and places where it only touches and turns back." +
			stepFigure(polyGraph(scale, zeros, true), "The dots on the x-axis are the zeros. A “bounce” zero counts too."),
	}
	return solutionListAnswer(p, fracs)
}

func polyBounceFromGraph(r *rand.Rand) Problem {
	mults := pickOne(r, []int{2, 1}, []int{2, 1, 1}, []int{2, 3})
	zeros, scale := visiblePolyGraph(r, mults)
	bounce := 0
	var crossings []string
	for _, z := range zeros {
		if z.mult%2 == 0 {
			bounce = z.at
		} else {
			crossings = append(crossings, mathfmt.NumHTML(z.at))
		}
	}
	var p Problem
	p.Prompt = "The graph of a polynomial " + mathfmt.MathHTML("<i>f</i>") + " is shown. At which zero does the graph <b>touch</b> the x-axis and turn back, instead of crossing it? (That zero has even " + glossary.Term("multiplicity") + ".)" +
		figures.Figure(polyGraph(scale, zeros, false), "")
	p.Steps = []string{
		"At a zero the graph either <b>crosses</b> the x-axis (it goes from above to below, or the other way) or <b>touches</b> it and turns back, like a ball bouncing off the floor.",
		"A factor that repeats an even number of times, such as " + mathfmt.MathHTML("(x − a)"+mathfmt.SuperscriptHTML("2")) + ", is never negative, so the graph keeps the same side of the axis there: a bounce. An odd number of repeats lets the sign change: a crossing.",
		"The graph crosses at " + mathfmt.MathHTML(strings.Join(crossings, ", ")) + " and touches at " + mathfmt.MathHTML(mathfmt.NumHTML(bounce)) + "." +
			stepFigure(polyGraph(scale, zeros, true), "The bounce is at x = "+minusText(bounce)+"."),
	}
	return integerAnswer(p, bounce)
}

// ---------- graphs of rational functions ----------

// GenRationalGraph asks about a rational function's graph: its vertical
// asymptote, its horizontal asymptote, its hole, or which formula matches a
// graph.
func GenRationalGraph(r *rand.Rand) Problem {
	switch r.IntN(4) {
	case 0:
		return rationalVerticalAsymptote(r)
	case 1:
		return rationalHorizontalAsymptote(r)
	case 2:
		return rationalHole(r)
	}
	return rationalFormulaFromGraph(r)
}

// rationalPlane makes a square plane centred on (cx, cy), where the
// asymptotes cross, so both branches of the graph show. It is 12 wide, or
// wider if needed to show the origin and every given x- and y-value with two
// squares to spare.
func rationalPlane(cx, cy float64, xs, ys []float64) *figures.Plane {
	span := 12.0
	for _, x := range append(xs, 0) {
		span = math.Max(span, 2*math.Abs(x-cx)+4)
	}
	for _, y := range append(ys, 0) {
		span = math.Max(span, 2*math.Abs(y-cy)+4)
	}
	cx, cy = math.Round(cx), math.Round(cy)
	return figures.NewPlane(cx-span/2, cx+span/2, cy-span/2, cy+span/2)
}

// rationalGraph draws f with dashed lines at its asymptotes (vertical at each
// of verticals, horizontal at y = horizontal unless it's NaN) and an open dot
// at each hole.
func rationalGraph(f func(float64) float64, verticals []float64, horizontal float64, holes [][2]float64, guides bool) string {
	cx, cy := 0.0, 0.0
	if len(verticals) > 0 {
		cx = verticals[0]
	}
	if !math.IsNaN(horizontal) {
		cy = horizontal
	}
	var xs, ys []float64
	for _, h := range holes {
		xs, ys = append(xs, h[0]), append(ys, h[1])
	}
	plane := rationalPlane(cx, cy, xs, ys)
	if guides {
		for _, v := range verticals {
			plane.VerticalLine(v, figures.PenGuide)
		}
		if !math.IsNaN(horizontal) {
			plane.HorizontalLine(horizontal, figures.PenGuide)
		}
	}
	plane.Curve(f, figures.PenMain)
	for _, h := range holes {
		plane.OpenPoint(h[0], h[1], "", "")
	}
	return plane.SVG("graph of a rational function")
}

func rationalVerticalAsymptote(r *rand.Rand) Problem {
	var m, n, q int
	for {
		m, n, q = randNonZero(r, -4, 4), randInt(r, -8, 8), randInt(r, -5, 5)
		if m*q+n != 0 {
			break
		}
	}
	x := mathfmt.VarHTML("x")
	top := mathfmt.PolynomialHTML("x", m, n)
	var p Problem
	p.Prompt = "Find the " + glossary.Term("vertical_asymptote") + " of the graph of " + mathfmt.MathHTML("<i>f</i>("+x+") = "+mathfmt.StackedFractionHTML(top, linearHTML(q))) + "."
	p.Hint = "Type it as an equation, like x = 3."
	p.Steps = []string{
		"A " + glossary.Term("vertical_asymptote") + " is a vertical line the graph gets closer and closer to but never touches. It happens where the bottom of the fraction is 0 (and the top isn't), because dividing by a number close to 0 gives a huge result.",
		"Set the bottom equal to 0: " + mathfmt.MathHTML(linearHTML(q)+" = 0") + " when " + mathfmt.MathHTML(x+" = "+mathfmt.NumHTML(q)) + ".",
		"Check the top there: " + mathfmt.MathHTML(mathfmt.SubstitutionChainHTML(q, m, n)) + ", not 0. So nothing cancels, and the graph shoots up or down beside " + mathfmt.MathHTML(x+" = "+mathfmt.NumHTML(q)) + "." +
			stepFigure(rationalGraph(func(t float64) float64 { return (float64(m)*t + float64(n)) / (t - float64(q)) }, []float64{float64(q)}, float64(m), nil, true),
				"The dashed vertical line x = "+minusText(q)+" is the vertical asymptote. (The dashed horizontal line is where the graph levels off far away.)"),
	}
	p.Kind = KindNumber
	p.Ans.Value = float64(q)
	p.Canonical = "x = " + strconv.Itoa(q)
	p.Display = mathfmt.MathHTML(x + " = " + mathfmt.NumHTML(q))
	return p
}

func rationalHorizontalAsymptote(r *rand.Rand) Problem {
	x := mathfmt.VarHTML("x")
	var p Problem
	p.Hint = "Type it as an equation, like y = 2 or y = 3/4."
	intro := "A " + glossary.Term("horizontal_asymptote") + " is a horizontal line the graph levels off toward as " + mathfmt.MathHTML(x) + " gets very large (positive or negative)."
	if r.IntN(3) == 0 {
		// top has a smaller degree than the bottom: the fraction shrinks to 0
		a, b, c := randNonZero(r, -6, 6), randInt(r, -9, 9), randInt(r, 1, 9)
		top, bottom := mathfmt.PolynomialHTML("x", a, b), mathfmt.PolynomialHTML("x", 1, 0, c)
		p.Prompt = "Find the " + glossary.Term("horizontal_asymptote") + " of the graph of " + mathfmt.MathHTML("<i>f</i>("+x+") = "+mathfmt.StackedFractionHTML(top, bottom)) + "."
		big := (float64(a)*1000 + float64(b)) / (1000000 + float64(c))
		p.Steps = []string{
			intro,
			"Compare the biggest powers: the top's is " + mathfmt.MathHTML(x) + ", the bottom's is " + mathfmt.MathHTML(mathfmt.VarPowerHTML("x", 2)) + ". The bottom grows much faster, so the fraction gets closer and closer to 0.",
			"Try a big number, " + mathfmt.MathHTML(x+" = 1000") + ": " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.SubstitutedTermsHTML(1000, a, b), mathfmt.SubstitutedTermsHTML(1000, 1, 0, c))) +
				" ≈ " + mathfmt.MathHTML(strings.Replace(mathfmt.FormatFloat(big, 4), "-", "−", 1)) + ", almost 0.",
			"So the horizontal asymptote is " + mathfmt.MathHTML("<i>y</i> = 0") + ", the x-axis." +
				stepFigure(rationalGraph(func(t float64) float64 { return (float64(a)*t + float64(b)) / (t*t + float64(c)) }, nil, 0, nil, false),
					"Far to the left and right, the graph flattens out onto the x-axis (y = 0)."),
		}
		p.Kind = KindNumber
		p.Ans.Value = 0
		p.Canonical = "y = 0"
		p.Display = mathfmt.MathHTML("<i>y</i> = 0")
		return p
	}
	var a, b, c, d int
	for {
		a, b, c, d = randNonZero(r, -6, 6), randInt(r, -9, 9), randInt(r, 1, 4), randInt(r, -9, 9)
		if a*d != b*c && (c == 1 || d%c == 0) { // whole-number vertical asymptote keeps the graph readable
			break
		}
	}
	level := mathfmt.NewFrac(a, c)
	top, bottom := mathfmt.PolynomialHTML("x", a, b), mathfmt.PolynomialHTML("x", c, d)
	p.Prompt = "Find the " + glossary.Term("horizontal_asymptote") + " of the graph of " + mathfmt.MathHTML("<i>f</i>("+x+") = "+mathfmt.StackedFractionHTML(top, bottom)) + "."
	big := (float64(a)*1000 + float64(b)) / (float64(c)*1000 + float64(d))
	var constants []string
	for _, k := range []int{b, d} {
		if k != 0 {
			constants = append(constants, mathfmt.MathHTML(mathfmt.NumHTML(k)))
		}
	}
	plainNumbers := "the plain number " + constants[0] + " hardly matters"
	if len(constants) == 2 {
		plainNumbers = "the plain numbers " + constants[0] + " and " + constants[1] + " hardly matter"
	}
	p.Steps = []string{
		intro,
		"When " + mathfmt.MathHTML(x) + " is huge, " + plainNumbers + " next to the " + mathfmt.MathHTML(x) + " terms, so " +
			mathfmt.MathHTML("<i>f</i>("+x+") ≈ "+mathfmt.StackedFractionHTML(mathfmt.PolynomialHTML("x", a, 0), mathfmt.PolynomialHTML("x", c, 0))+" = "+mathfmt.FractionHTML(level)) + ". The top and bottom have the same degree, so the asymptote is the ratio of the " + glossary.Term("leading_coefficient", "leading coefficients") + ".",
		"Check with " + mathfmt.MathHTML(x+" = 1000") + ": " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.SubstitutedTermsHTML(1000, a, b), mathfmt.SubstitutedTermsHTML(1000, c, d))) + " ≈ " +
			mathfmt.MathHTML(strings.Replace(mathfmt.FormatFloat(big, 4), "-", "−", 1)) + ", very close to " + mathfmt.MathHTML(mathfmt.FractionHTML(level)) + ".",
		"So the horizontal asymptote is " + mathfmt.MathHTML("<i>y</i> = "+mathfmt.FractionHTML(level)) + "." +
			stepFigure(rationalGraph(func(t float64) float64 { return (float64(a)*t + float64(b)) / (float64(c)*t + float64(d)) }, []float64{float64(-d) / float64(c)}, level.Float(), nil, true),
				"The dashed horizontal line y = "+figureLabel(level)+" is the horizontal asymptote; the dashed vertical one is where the bottom is 0."),
	}
	p.Kind = KindNumber
	p.Ans.Value = level.Float()
	p.Ans.Simplest = true
	p.Canonical = "y = " + mathfmt.FractionText(level)
	p.Display = mathfmt.MathHTML("<i>y</i> = " + mathfmt.FractionHTML(level))
	return p
}

func rationalHole(r *rand.Rand) Problem {
	var a, b, c int
	for {
		a, b, c = randInt(r, -5, 5), randInt(r, -6, 6), randInt(r, -5, 5)
		// keep the hole's height small enough to sit comfortably on the graph
		if a != b && a != c && b != c && mathfmt.AbsInt(a-b) <= 6*mathfmt.AbsInt(a-c) {
			break
		}
	}
	x := mathfmt.VarHTML("x")
	top := mathfmt.PolynomialHTML("x", 1, -(a + b), a*b)
	bottom := mathfmt.PolynomialHTML("x", 1, -(a + c), a*c)
	height := mathfmt.NewFrac(a-b, a-c)
	var p Problem
	p.Prompt = "The graph of " + mathfmt.MathHTML("<i>f</i>("+x+") = "+mathfmt.StackedFractionHTML(top, bottom)) + " has a " + glossary.Term("hole") + ". Find it, as a point " + mathfmt.MathHTML("("+x+", <i>y</i>)") + "."
	p.Hint = "Type an ordered pair like (2, 3/4)."
	p.Steps = []string{
		glossary.Term("factoring", "Factor") + " the top and the bottom: " + mathfmt.MathHTML("<i>f</i>("+x+") = "+mathfmt.StackedFractionHTML(linearFactorHTML(a)+linearFactorHTML(b), linearFactorHTML(a)+linearFactorHTML(c))) + ".",
		"The factor " + mathfmt.MathHTML(linearFactorHTML(a)) + " is on the top and the bottom, so it " + glossary.Term("cancel", "cancels") + ". But " + mathfmt.MathHTML(x+" = "+mathfmt.NumHTML(a)) + " is still not allowed: it makes the original bottom 0. " +
			"A factor that cancels leaves a " + glossary.Term("hole") + " (one missing point), not an asymptote.",
		"After canceling, " + mathfmt.MathHTML("<i>f</i>("+x+") = "+mathfmt.StackedFractionHTML(linearHTML(b), linearHTML(c))) + " for every allowed " + mathfmt.MathHTML(x) + ". The hole's height is what this would give at " + mathfmt.MathHTML(x+" = "+mathfmt.NumHTML(a)) + ": " +
			mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.NumHTML(a)+" − "+mathfmt.NumInParensHTML(b), mathfmt.NumHTML(a)+" − "+mathfmt.NumInParensHTML(c))+" = "+mathfmt.StackedFractionHTML(mathfmt.NumHTML(a-b), mathfmt.NumHTML(a-c))+" = "+mathfmt.FractionHTML(height)) + ".",
		"The hole is at " + mathfmt.MathHTML("("+mathfmt.NumHTML(a)+", "+mathfmt.FractionHTML(height)+")") + ". (The bottom factor " + mathfmt.MathHTML(linearFactorHTML(c)) + " didn't cancel, so " + mathfmt.MathHTML(x+" = "+mathfmt.NumHTML(c)) + " is a " + glossary.Term("vertical_asymptote") + ".)" +
			stepFigure(rationalGraph(func(t float64) float64 { return (t - float64(b)) / (t - float64(c)) }, []float64{float64(c)}, 1, [][2]float64{{float64(a), height.Float()}}, true),
				"The open dot is the hole at x = "+minusText(a)+". The dashed lines are the asymptotes x = "+minusText(c)+" and y = 1."),
	}
	p.Kind = KindPoint
	p.Ans.Values = []float64{float64(a), height.Float()}
	p.Canonical = "(" + strconv.Itoa(a) + ", " + mathfmt.FractionText(height) + ")"
	p.Display = mathfmt.MathHTML("(" + mathfmt.NumHTML(a) + ", " + mathfmt.FractionHTML(height) + ")")
	return p
}

// shiftedReciprocalHTML writes 1/(x − h) + v.
func shiftedReciprocalHTML(h, v int) string {
	s := "<i>f</i>(" + mathfmt.VarHTML("x") + ") = " + mathfmt.StackedFractionHTML("1", linearHTML(h))
	if v < 0 {
		return mathfmt.MathHTML(s + " − " + strconv.Itoa(-v))
	}
	return mathfmt.MathHTML(s + " + " + strconv.Itoa(v))
}

// shiftedReciprocalText is y = 1/(x − h) + v as typed text, like "y = 1/(x + 3) - 2".
func shiftedReciprocalText(h, v int) string {
	bottom := "x - " + strconv.Itoa(h)
	if h < 0 {
		bottom = "x + " + strconv.Itoa(-h)
	}
	if v < 0 {
		return "y = 1/(" + bottom + ") - " + strconv.Itoa(-v)
	}
	return "y = 1/(" + bottom + ") + " + strconv.Itoa(v)
}

func rationalFormulaFromGraph(r *rand.Rand) Problem {
	h, v := randNonZero(r, -4, 4), randNonZero(r, -4, 4)
	f := func(t float64) float64 { return 1/(t-float64(h)) + float64(v) }
	x := mathfmt.VarHTML("x")
	var p Problem
	p.Prompt = "The graph of " + mathfmt.MathHTML("<i>y</i> = "+mathfmt.StackedFractionHTML("1", x)) + " was shifted to make the graph below. Write its equation." + figures.Figure(rationalGraph(f, []float64{float64(h)}, float64(v), nil, false), "")
	p.Steps = []string{
		"This is the shape of " + mathfmt.MathHTML("<i>y</i> = "+mathfmt.StackedFractionHTML("1", x)) + " moved around. Find its two " + glossary.Term("vertical_asymptote", "asymptotes") + ": the lines it hugs but never touches.",
		"Vertical: the graph shoots up and down beside " + mathfmt.MathHTML(x+" = "+mathfmt.NumHTML(h)) + ". That's where the bottom is 0, so the bottom is " + mathfmt.MathHTML(linearHTML(h)) + " (check: " + mathfmt.MathHTML(mathfmt.NumHTML(h)+" − "+mathfmt.NumInParensHTML(h)+" = 0") + ").",
		"Horizontal: far left and right the graph levels off at " + mathfmt.MathHTML("<i>y</i> = "+mathfmt.NumHTML(v)) + ". The fraction part shrinks to 0 there, so the " + mathfmt.MathHTML(mathfmt.SignedNumHTML(v)) + " added on is what's left.",
		"So the function is " + shiftedReciprocalHTML(h, v) + "." +
			stepFigure(rationalGraph(f, []float64{float64(h)}, float64(v), nil, true), "The dashed lines are the asymptotes x = "+minusText(h)+" and y = "+minusText(v)+"."),
	}
	p.Hint = "Type an equation, like y = 1/(x - 5) + 2."
	return equationAnswer(p, shiftedReciprocalText(h, v), strings.Replace(shiftedReciprocalHTML(h, v), "<i>f</i>("+x+")", "<i>y</i>", 1))
}
