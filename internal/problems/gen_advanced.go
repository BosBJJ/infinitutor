package problems

// Problem generators for functions, exponentials & logarithms, and
// trigonometry. Steps are written for beginners, like those in gen_basic.go.

import (
	"fmt"
	"html"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/BosBJJ/infinitutor/internal/figures"
	"github.com/BosBJJ/infinitutor/internal/glossary"
	"github.com/BosBJJ/infinitutor/internal/mathfmt"
)

// moveConstantPhrase describes removing the constant b from one side:
// "subtract 5 from both sides" or "add 5 to both sides".
func moveConstantPhrase(b int) string {
	if b < 0 {
		return "add " + mathfmt.MathHTML(mathfmt.NumHTML(-b)) + " to both sides"
	}
	return "subtract " + mathfmt.MathHTML(mathfmt.NumHTML(b)) + " from both sides"
}

// powersOfBaseHTML lists b^0 … b^n, e.g. "2⁰ = 1, 2¹ = 2, 2² = 4".
func powersOfBaseHTML(b, n int) string {
	var parts []string
	for i := 0; i <= n; i++ {
		parts = append(parts, mathfmt.MathHTML(mathfmt.NumHTML(b)+mathfmt.SuperscriptHTML(strconv.Itoa(i))+" = "+mathfmt.NumHTML(mathfmt.PowInt(b, i))))
	}
	return strings.Join(parts, ", ")
}

// ================= Functions =================

func GenFuncEval(r *rand.Rand) Problem {
	var p Problem
	k := randInt(r, -5, 5)
	fOfKHTML := mathfmt.MathHTML("<i>f</i>(" + mathfmt.NumHTML(k) + ")")
	meaning := fOfKHTML + " (read “f of " + mathfmt.NumHTML(k) + "”) means: use " + mathfmt.MathHTML(mathfmt.NumHTML(k)) + " as the input. In " + glossary.Term("function_notation") +
		", replace every " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + " in the rule with " + mathfmt.MathHTML(mathfmt.NumHTML(k)) + "."
	switch r.IntN(3) {
	case 0:
		return funcEvalFromGraph(r)
	case 1:
		a, b, c := randNonZero(r, -5, 5), randInt(r, -9, 9), randInt(r, -9, 9)
		val := a*k*k + b*k + c
		p.Prompt = "Given " + mathfmt.MathHTML("<i>f</i>("+mathfmt.VarHTML("x")+") = "+mathfmt.PolynomialHTML("x", a, b, c)) + ", find " + fOfKHTML + "."
		p.Steps = []string{
			meaning,
			"Substitute, keeping the input in parentheses so its sign isn't lost: " +
				mathfmt.MathHTML(mathfmt.SubstitutedTermsHTML(k, a, b, c)),
			"Exponent first (" + glossary.Term("order_of_operations") + "): " + mathfmt.MathHTML(mathfmt.NumInParensHTML(k)+mathfmt.SuperscriptHTML("2")+" = "+mathfmt.NumInParensHTML(k)+" × "+mathfmt.NumInParensHTML(k)+" = "+mathfmt.NumHTML(k*k)) + ".",
			multiplyStepHTML(a, b, k),
			"Add everything up: " + mathfmt.MathHTML(mathfmt.SubstitutionChainHTML(k, a, b, c)) + ". So " + mathfmt.MathHTML("<i>f</i>("+mathfmt.NumHTML(k)+") = "+mathfmt.NumHTML(val)) + ".",
		}
		return integerAnswer(p, val)
	}
	a, b, c, d := randNonZero(r, -5, 5), randInt(r, -9, 9), randNonZero(r, -4, 4), randInt(r, -9, 9)
	for c*k+d == 0 {
		d = randInt(r, -9, 9)
	}
	top, bottom := a*k+b, c*k+d
	val := mathfmt.NewFrac(top, bottom)
	p.Prompt = "Given " + mathfmt.MathHTML("<i>f</i>("+mathfmt.VarHTML("x")+") = "+mathfmt.StackedFractionHTML(mathfmt.PolynomialHTML("x", a, b), mathfmt.PolynomialHTML("x", c, d))) +
		", find " + fOfKHTML + ". Write fractions in lowest terms."
	p.Steps = []string{
		meaning + " There's an " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + " on the top and on the bottom, so replace both.",
		"Substitute: " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.SubstitutedTermsHTML(k, a, b), mathfmt.SubstitutedTermsHTML(k, c, d))),
		"Work out the top: " + mathfmt.MathHTML(mathfmt.SubstitutionChainHTML(k, a, b)) + ". Work out the bottom: " + mathfmt.MathHTML(mathfmt.SubstitutionChainHTML(k, c, d)) + ".",
	}
	raw := mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.NumHTML(top), mathfmt.NumHTML(bottom)))
	switch {
	case top == 0:
		p.Steps = append(p.Steps, "The top is 0, and 0 divided by any nonzero number is 0: "+raw+" = 0.")
	case val.N == top && val.D == bottom:
		p.Steps = append(p.Steps, "So "+fOfKHTML+" = "+raw+". It's already in "+glossary.Term("lowest_terms")+" (top and bottom share no common factor).")
	default:
		gf := mathfmt.GCD(top, bottom)
		why := ""
		if gf > 1 {
			why = "Divide the top and bottom by their " + glossary.Term("gcf") + ", " + mathfmt.MathHTML(strconv.Itoa(gf)) + ". "
		}
		if bottom < 0 {
			why += "A minus sign on the bottom moves to the front (or cancels with one on top). "
		}
		p.Steps = append(p.Steps, "Simplify "+raw+": "+why+"Result: "+mathfmt.MathHTML(mathfmt.FractionHTML(val))+".")
	}
	return fractionAnswer(p, val, true)
}

// funcEvalFromGraph is the graph-based version of evaluating a function: the
// rule isn't given, only its graph, and f(k) is read off it.
func funcEvalFromGraph(r *rand.Rand) Problem {
	graph := newBrokenLineGraph(r)
	index := r.IntN(len(graph.xs))
	k, v := graph.xs[index], graph.ys[index]
	kHTML, vHTML := mathfmt.MathHTML(mathfmt.NumHTML(k)), mathfmt.MathHTML(mathfmt.NumHTML(v))
	fOfKHTML := mathfmt.MathHTML("<i>f</i>(" + mathfmt.NumHTML(k) + ")")
	var p Problem
	p.Prompt = "The whole graph of the " + glossary.Term("function") + " " + mathfmt.MathHTML("<i>f</i>") + " is shown below. Use it to find " + fOfKHTML + "." +
		figures.Figure(graph.plane().SVG("graph of f"), "")
	upOrDown := "up"
	if v < 0 {
		upOrDown = "down"
	}
	p.Steps = []string{
		fOfKHTML + " is the output when the input is " + kHTML + ". On a graph, inputs run across (the " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + "-axis) and outputs run up and down (the " + mathfmt.MathHTML(mathfmt.VarHTML("y")) + "-axis).",
		"Find " + kHTML + " on the " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + "-axis and go straight " + upOrDown + " until you reach the graph. It's at the dot " + mathfmt.MathHTML(mathfmt.PointHTML(k, v)) + "." + graph.readValueFigure(index),
		"The height there, read across on the " + mathfmt.MathHTML(mathfmt.VarHTML("y")) + "-axis, is " + vHTML + ". So " + mathfmt.MathHTML("<i>f</i>("+mathfmt.NumHTML(k)+") = "+mathfmt.NumHTML(v)) + ". (The answer is the " + mathfmt.MathHTML(mathfmt.VarHTML("y")) + "-value, not the " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + "-value.)",
	}
	return integerAnswer(p, v)
}

func GenFuncCompose(r *rand.Rand) Problem {
	a, b := randNonZero(r, -4, 4), randNonZero(r, -6, 6)
	c, d := randNonZero(r, -3, 3), randNonZero(r, -6, 6)
	f := func(x int) int { return a*x + b }
	g := func(x int) int { return c*x*x + d }
	fDef := mathfmt.MathHTML("<i>f</i>(" + mathfmt.VarHTML("x") + ") = " + mathfmt.PolynomialHTML("x", a, b))
	gDef := mathfmt.MathHTML("<i>g</i>(" + mathfmt.VarHTML("x") + ") = " + mathfmt.PolynomialHTML("x", c, 0, d))
	var p Problem
	k := randInt(r, -4, 4)
	fRule, gRule := "f(x) = "+figurePolynomialText("x", a, b), "g(x) = "+figurePolynomialText("x", c, 0, d)
	gAt := func(x int) string {
		return mathfmt.MathHTML("<i>g</i>(" + mathfmt.NumHTML(x) + ") = " + mathfmt.NumHTML(c) + "(" + mathfmt.NumHTML(x) + ")" + mathfmt.SuperscriptHTML("2") + mathfmt.SignedNumHTML(d) +
			" = " + mathfmt.NumHTML(c) + " × " + mathfmt.NumHTML(x*x) + mathfmt.SignedNumHTML(d) + " = " + mathfmt.NumHTML(g(x)))
	}
	fAt := func(x int) string {
		return mathfmt.MathHTML("<i>f</i>(" + mathfmt.NumHTML(x) + ") = " + mathfmt.NumHTML(a) + "(" + mathfmt.NumHTML(x) + ")" + mathfmt.SignedNumHTML(b) +
			" = " + mathfmt.NumHTML(a*x) + mathfmt.SignedNumHTML(b) + " = " + mathfmt.NumHTML(f(x)))
	}
	switch r.IntN(3) {
	case 0:
		inner := g(k)
		p.Prompt = "Let " + fDef + " and " + gDef + ". Find " + mathfmt.MathHTML("<i>f</i>(<i>g</i>("+mathfmt.NumHTML(k)+"))") + "."
		p.Steps = []string{
			"This is a " + glossary.Term("composition") + ": work from the inside out. Do " + mathfmt.MathHTML("<i>g</i>") + " (the inside function) first, then feed its answer into " + mathfmt.MathHTML("<i>f</i>") + ".",
			"Inside first: put " + mathfmt.MathHTML(mathfmt.NumHTML(k)) + " into " + mathfmt.MathHTML("<i>g</i>") + ". Square first, then multiply, then add: " + gAt(k) + ".",
			"Now " + mathfmt.MathHTML(mathfmt.NumHTML(inner)) + " becomes the input of " + mathfmt.MathHTML("<i>f</i>") + ": " + fAt(inner) + ".",
			"So " + mathfmt.MathHTML("<i>f</i>(<i>g</i>("+mathfmt.NumHTML(k)+")) = "+mathfmt.NumHTML(f(inner))) + "." +
				figures.Figure(figures.Machine([]string{mathfmt.NumHTML(k), mathfmt.NumHTML(inner), mathfmt.NumHTML(f(inner))}, []string{gRule, fRule}),
					"Two machines in a row: "+mathfmt.NumHTML(k)+" goes into g, and what comes out of g goes into f."),
		}
		return integerAnswer(p, f(inner))
	case 1:
		inner := f(k)
		p.Prompt = "Let " + fDef + " and " + gDef + ". Find " + mathfmt.MathHTML("<i>g</i>(<i>f</i>("+mathfmt.NumHTML(k)+"))") + "."
		p.Steps = []string{
			"This is a " + glossary.Term("composition") + ": work from the inside out. Do " + mathfmt.MathHTML("<i>f</i>") + " (the inside function) first, then feed its answer into " + mathfmt.MathHTML("<i>g</i>") + ".",
			"Inside first: put " + mathfmt.MathHTML(mathfmt.NumHTML(k)) + " into " + mathfmt.MathHTML("<i>f</i>") + ": " + fAt(k) + ".",
			"Now " + mathfmt.MathHTML(mathfmt.NumHTML(inner)) + " becomes the input of " + mathfmt.MathHTML("<i>g</i>") + ". Square first, then multiply, then add: " + gAt(inner) + ".",
			"So " + mathfmt.MathHTML("<i>g</i>(<i>f</i>("+mathfmt.NumHTML(k)+")) = "+mathfmt.NumHTML(g(inner))) + "." +
				figures.Figure(figures.Machine([]string{mathfmt.NumHTML(k), mathfmt.NumHTML(inner), mathfmt.NumHTML(g(inner))}, []string{fRule, gRule}),
					"Two machines in a row: "+mathfmt.NumHTML(k)+" goes into f, and what comes out of f goes into g."),
		}
		return integerAnswer(p, g(inner))
	default:
		coeffs := []int{a * c, 0, a*d + b}
		p.Prompt = "Let " + fDef + " and " + gDef + ". Find " + mathfmt.MathHTML("<i>f</i>(<i>g</i>("+mathfmt.VarHTML("x")+"))") + " and simplify."
		p.Steps = []string{
			"This is a " + glossary.Term("composition") + ": the whole expression " + mathfmt.MathHTML("<i>g</i>("+mathfmt.VarHTML("x")+")") + " becomes the input of " + mathfmt.MathHTML("<i>f</i>") + ".",
			"In the rule for " + mathfmt.MathHTML("<i>f</i>") + ", replace " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + " with " + mathfmt.MathHTML("("+mathfmt.PolynomialHTML("x", c, 0, d)+")") + " (keep the parentheses): " + mathfmt.MathHTML(mathfmt.NumHTML(a)+"("+mathfmt.PolynomialHTML("x", c, 0, d)+")"+mathfmt.SignedNumHTML(b)),
			glossary.Term("distribute", "Distribute") + " the " + mathfmt.MathHTML(mathfmt.NumHTML(a)) + " to both terms inside: " + mathfmt.MathHTML(mathfmt.NumHTML(a)+" × "+mathfmt.PolynomialHTML("x", c, 0, 0)+" = "+mathfmt.PolynomialHTML("x", a*c, 0, 0)) + " and " + mathfmt.MathHTML(mathfmt.NumHTML(a)+" × "+mathfmt.NumInParensHTML(d)+" = "+mathfmt.NumHTML(a*d)) + ": " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", a*c, 0, a*d)+mathfmt.SignedNumHTML(b)),
			"Combine the plain numbers (" + glossary.Term("like_terms") + "): " + mathfmt.MathHTML(mathfmt.NumHTML(a*d)+mathfmt.SignedNumHTML(b)+" = "+mathfmt.NumHTML(a*d+b)) + ". Result: " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", coeffs...)),
		}
		return expressionAnswer(p, mathfmt.PolynomialText("x", coeffs...), mathfmt.MathHTML(mathfmt.PolynomialHTML("x", coeffs...)))
	}
}

func GenDomain(r *rand.Rand) Problem {
	a := randNonZero(r, -8, 8)
	atLeastHTML := mathfmt.MathHTML(mathfmt.VarHTML("x") + " ≥ " + mathfmt.NumHTML(a))
	atMostHTML := mathfmt.MathHTML(mathfmt.VarHTML("x") + " ≤ " + mathfmt.NumHTML(a))
	greaterThanHTML := mathfmt.MathHTML(mathfmt.VarHTML("x") + " &gt; " + mathfmt.NumHTML(a))
	except := "All real numbers except " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(a))
	exceptPM := "All real numbers except " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = ±"+strconv.Itoa(mathfmt.AbsInt(a)))
	var p Problem
	var correct string
	inf := math.Inf(1)
	fa := float64(a)
	var domainSet []Interval
	var typed string // how a student would type the answer
	fOfXEqualsHTML := "<i>f</i>(" + mathfmt.VarHTML("x") + ") = "
	intro := "The " + glossary.Term("domain") + " is every input you're allowed to use. Look for what could break: "
	noNegRoot := "You can't take the " + glossary.Term("square_root") + " of a negative number (nothing times itself is negative), so what's under the root must be 0 or more."
	noZeroDiv := "You can't divide by zero, so the " + glossary.Term("denominator") + " (bottom) can't be 0."
	inside := mathfmt.PolynomialHTML("x", 1, -a)
	variant := r.IntN(5)
	switch variant {
	case 0:
		p.Prompt = "What is the domain of " + mathfmt.MathHTML(fOfXEqualsHTML+mathfmt.SqrtHTML(inside)) + "?"
		correct = atLeastHTML
		domainSet, typed = []Interval{{Lo: fa, Hi: inf, LoClosed: true}}, fmt.Sprintf("x >= %d", a)
		p.Steps = []string{
			intro + "here there's a square root.",
			noNegRoot + " Write that down: " + mathfmt.MathHTML(inside+" ≥ 0") + ".",
			"Solve it like an equation (" + moveConstantPhrase(-a) + "): " + atLeastHTML + ".",
			"Check: " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(a+1)) + " gives " + mathfmt.MathHTML(mathfmt.SqrtHTML("1")) + ", fine. " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(a-1)) + " gives " + mathfmt.MathHTML(mathfmt.SqrtHTML("−1")) + ", not allowed ✓.",
		}
	case 1:
		p.Prompt = "What is the domain of " + mathfmt.MathHTML(fOfXEqualsHTML+mathfmt.SqrtHTML(mathfmt.PolynomialHTML("x", -1, a))) + "?"
		correct = atMostHTML
		domainSet, typed = []Interval{{Lo: -inf, Hi: fa, HiClosed: true}}, fmt.Sprintf("x <= %d", a)
		p.Steps = []string{
			intro + "here there's a square root.",
			noNegRoot + " Write that down: " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", -1, a)+" ≥ 0") + ".",
			"Add " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + " to both sides: " + mathfmt.MathHTML(mathfmt.NumHTML(a)+" ≥ "+mathfmt.VarHTML("x")) + ", which reads the same as " + atMostHTML + ".",
			"Check: " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(a-1)) + " gives " + mathfmt.MathHTML(mathfmt.SqrtHTML("1")) + ", fine. " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(a+1)) + " gives " + mathfmt.MathHTML(mathfmt.SqrtHTML("−1")) + ", not allowed ✓.",
		}
	case 2:
		p.Prompt = "What is the domain of " + mathfmt.MathHTML(fOfXEqualsHTML+mathfmt.StackedFractionHTML("1", inside)) + "?"
		correct = except
		domainSet, typed = []Interval{{Lo: -inf, Hi: fa}, {Lo: fa, Hi: inf}}, fmt.Sprintf("x != %d", a)
		p.Steps = []string{
			intro + "here " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + " is in the bottom of a fraction.",
			noZeroDiv + " Find the input that makes it 0: " + mathfmt.MathHTML(inside+" = 0") + " when " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(a)) + ".",
			"Every other number works, so the domain is all real numbers except " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(a)) + ".",
		}
	case 3:
		p.Prompt = "What is the domain of " + mathfmt.MathHTML(fOfXEqualsHTML+mathfmt.StackedFractionHTML("1", mathfmt.SqrtHTML(inside))) + "?"
		correct = greaterThanHTML
		domainSet, typed = []Interval{{Lo: fa, Hi: inf}}, fmt.Sprintf("x > %d", a)
		p.Steps = []string{
			intro + "there's a square root <b>and</b> it's in the bottom of a fraction, so two rules apply.",
			noNegRoot + " So " + mathfmt.MathHTML(inside+" ≥ 0") + ".",
			noZeroDiv + " " + mathfmt.MathHTML(mathfmt.SqrtHTML("0")+" = 0") + ", so the inside can't be 0 either.",
			"Together: " + mathfmt.MathHTML(inside+" &gt; 0") + " (strictly greater than), which gives " + greaterThanHTML + ".",
		}
	default:
		p.Prompt = "What is the domain of " + mathfmt.MathHTML(fOfXEqualsHTML+mathfmt.StackedFractionHTML(mathfmt.PolynomialHTML("x", 1, 1), mathfmt.PolynomialHTML("x", 1, 0, -a*a))) + "?"
		correct = exceptPM
		aa := strconv.Itoa(mathfmt.AbsInt(a))
		abs := math.Abs(fa)
		domainSet = []Interval{{Lo: -inf, Hi: -abs}, {Lo: -abs, Hi: abs}, {Lo: abs, Hi: inf}}
		typed = "x != " + aa + " and x != -" + aa
		p.Steps = []string{
			intro + "here " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + " is in the bottom of a fraction.",
			noZeroDiv + " Find when " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", 1, 0, -a*a)+" = 0") + ", that is, when " + mathfmt.MathHTML(mathfmt.VarHTML("x")+mathfmt.SuperscriptHTML("2")+" = "+strconv.Itoa(a*a)) + ".",
			"Two numbers square to " + mathfmt.MathHTML(strconv.Itoa(a*a)) + ": " + mathfmt.MathHTML(aa+" × "+aa+" = "+strconv.Itoa(a*a)) + " and " + mathfmt.MathHTML("(−"+aa+") × (−"+aa+") = "+strconv.Itoa(a*a)) + ". Both must be left out.",
			"So the domain is all real numbers except " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = ±"+aa) + " (± means “plus or minus”: both " + aa + " and −" + aa + ").",
		}
	}
	p.Steps = append(p.Steps, "Domain: "+correct+". To type it: "+mathfmt.MathHTML(html.EscapeString(typed))+"."+domainFigure(variant, a))
	p.Hint = "Type an inequality like x >= 3, or x != 2 for “every number except 2” (x != 2 and x != -2 for two). Interval notation like [3, inf) works too."
	p = setAnswer(p, domainSet)
	p.Canonical, p.Display = typed, correct
	return p
}

func GenInverse(r *rand.Rand) Problem {
	a, b := randAbsAtLeast2(r, -6, 6), randNonZero(r, -9, 9)
	var p Problem
	p.Hint = "Enter the inverse in terms of x."
	inv := "<i>f</i>" + mathfmt.SuperscriptHTML("−1") + "(" + mathfmt.VarHTML("x") + ")"
	x, y := mathfmt.VarHTML("x"), mathfmt.VarHTML("y")
	intro := "The " + glossary.Term("inverse_function") + " " + mathfmt.MathHTML(inv) + " undoes " + mathfmt.MathHTML("<i>f</i>") + ": it turns outputs back into inputs. (The −1 is a label, not an exponent.)"
	swap := "Write " + mathfmt.MathHTML(y) + " for the output, then swap " + mathfmt.MathHTML(x) + " and " + mathfmt.MathHTML(y) + " so input and output trade places: "
	switch r.IntN(3) {
	case 0:
		p.Prompt = "Find the inverse of " + mathfmt.MathHTML("<i>f</i>("+x+") = "+mathfmt.PolynomialHTML("x", a, b)) + "."
		ans := mathfmt.StackedFractionHTML(mathfmt.PolynomialHTML("x", 1, -b), mathfmt.NumHTML(a))
		p.Steps = []string{
			intro,
			swap + mathfmt.MathHTML(y+" = "+mathfmt.PolynomialHTML("x", a, b)) + " becomes " + mathfmt.MathHTML(x+" = "+mathfmt.PolynomialHTML("y", a, b)) + ".",
			"Now get " + mathfmt.MathHTML(y) + " alone. Undo the adding first: " + moveConstantPhrase(b) + ": " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", 1, -b)+" = "+mathfmt.PolynomialHTML("y", a, 0)) + ".",
			"Undo the multiplying: divide both sides by " + mathfmt.MathHTML(mathfmt.NumInParensHTML(a)) + ": " + mathfmt.MathHTML(y+" = "+ans) + ".",
			"Check: " + mathfmt.MathHTML("<i>f</i>(1) = "+mathfmt.NumHTML(a)+mathfmt.SignedNumHTML(b)+" = "+mathfmt.NumHTML(a+b)) + ". Put " + mathfmt.MathHTML(mathfmt.NumHTML(a+b)) + " into the answer: " +
				mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.NumHTML(a+b)+mathfmt.SignedNumHTML(-b), mathfmt.NumHTML(a))+" = "+mathfmt.StackedFractionHTML(mathfmt.NumHTML(a), mathfmt.NumHTML(a))+" = 1") + ". We got back to 1 ✓" +
				inverseFigure(func(x float64) float64 { return float64(a)*x + float64(b) }, func(x float64) float64 { return (x - float64(b)) / float64(a) }, 1, a+b),
		}
		return expressionAnswer(p, fmt.Sprintf("(x-(%d))/(%d)", b, a), mathfmt.MathHTML(inv+" = "+ans))
	case 1:
		p.Prompt = "Find the inverse of " + mathfmt.MathHTML("<i>f</i>("+x+") = "+mathfmt.StackedFractionHTML(mathfmt.PolynomialHTML("x", 1, b), mathfmt.NumHTML(a))) + "."
		x0 := a - b
		p.Steps = []string{
			intro,
			swap + mathfmt.MathHTML(x+" = "+mathfmt.StackedFractionHTML(mathfmt.PolynomialHTML("y", 1, b), mathfmt.NumHTML(a))) + ".",
			"Clear the fraction: multiply both sides by " + mathfmt.MathHTML(mathfmt.NumInParensHTML(a)) + ": " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", a, 0)+" = "+mathfmt.PolynomialHTML("y", 1, b)) + ".",
			"Get " + mathfmt.MathHTML(y) + " alone: " + moveConstantPhrase(b) + ": " + mathfmt.MathHTML(y+" = "+mathfmt.PolynomialHTML("x", a, -b)) + ".",
			"Check: " + mathfmt.MathHTML("<i>f</i>("+mathfmt.NumHTML(x0)+") = "+mathfmt.StackedFractionHTML(mathfmt.NumHTML(x0)+mathfmt.SignedNumHTML(b), mathfmt.NumHTML(a))+" = 1") + ", and the answer turns 1 back into " +
				mathfmt.MathHTML(mathfmt.NumHTML(a)+"(1)"+mathfmt.SignedNumHTML(-b)+" = "+mathfmt.NumHTML(x0)) + " ✓" +
				inverseFigure(func(x float64) float64 { return (x + float64(b)) / float64(a) }, func(x float64) float64 { return float64(a)*x - float64(b) }, x0, 1),
		}
		return expressionAnswer(p, mathfmt.PolynomialText("x", a, -b), mathfmt.MathHTML(inv+" = "+mathfmt.PolynomialHTML("x", a, -b)))
	default:
		p.Prompt = "Find the inverse of " + mathfmt.MathHTML("<i>f</i>("+x+") = "+mathfmt.PolynomialHTML("x", 1, 0, 0, b)) + "."
		p.Hint = "Use cbrt( ) for a cube root, e.g. cbrt(x+2)."
		ans := "∛(" + mathfmt.PolynomialHTML("x", 1, -b) + ")"
		p.Steps = []string{
			intro,
			swap + mathfmt.MathHTML(x+" = "+y+mathfmt.SuperscriptHTML("3")+mathfmt.SignedNumHTML(b)) + ".",
			"Get " + mathfmt.MathHTML(y+mathfmt.SuperscriptHTML("3")) + " alone: " + moveConstantPhrase(b) + ": " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", 1, -b)+" = "+y+mathfmt.SuperscriptHTML("3")) + ".",
			"Undo the cube with a " + glossary.Term("cube_root") + " (∛), since cubing and cube-rooting undo each other: " + mathfmt.MathHTML(y+" = "+ans) + ".",
			"Check: " + mathfmt.MathHTML("<i>f</i>(2) = 8"+mathfmt.SignedNumHTML(b)+" = "+mathfmt.NumHTML(8+b)) + ", and " + mathfmt.MathHTML("∛("+mathfmt.NumHTML(8+b)+mathfmt.SignedNumHTML(-b)+") = ∛8 = 2") + " ✓" +
				inverseFigure(func(x float64) float64 { return x*x*x + float64(b) }, func(x float64) float64 { return math.Cbrt(x - float64(b)) }, 2, 8+b),
		}
		return expressionAnswer(p, fmt.Sprintf("cbrt(x-(%d))", b), mathfmt.MathHTML(inv+" = "+ans))
	}
}

func GenTransform(r *rand.Rand) Problem {
	h, k := randNonZero(r, -6, 6), randNonZero(r, -6, 6)
	var parent, shifted, keyPoint string
	var parentGraph func(float64) float64
	// The U and the V open upward, so below the key point is empty, unless the
	// green arrow comes up from below: then go below, on the side away from
	// the origin (clear of the y-axis and the orange arrow).
	keyPointLabelSide := "s"
	if k > 0 {
		keyPointLabelSide = map[bool]string{true: "se", false: "sw"}[h > 0]
	}
	askForFormula := r.IntN(2) == 1
	parentChoice := r.IntN(3)
	if askForFormula && parentChoice == 2 && h > 0 {
		// The grader checks a typed formula at sample inputs between about −4.5
		// and 4.5; √(x − 6) has none, so the formula variant shifts √x left.
		h = -h
	}
	inner := mathfmt.PolynomialHTML("x", 1, -h)
	switch parentChoice {
	case 0:
		parent, shifted, keyPoint = mathfmt.VarHTML("x")+mathfmt.SuperscriptHTML("2"), "("+inner+")"+mathfmt.SuperscriptHTML("2"), "the bottom of the U"
		parentGraph = func(x float64) float64 { return x * x }
	case 1:
		parent, shifted, keyPoint = "|"+mathfmt.VarHTML("x")+"|", "|"+inner+"|", "the point of the V"
		parentGraph = math.Abs
	default:
		parent, shifted, keyPoint = mathfmt.SqrtHTML(mathfmt.VarHTML("x")), mathfmt.SqrtHTML(inner), "the starting point"
		parentGraph = math.Sqrt
		keyPointLabelSide = "w" // the root curve runs off to the right
	}
	describe := func(hDir, vDir string) string {
		return fmt.Sprintf("%d unit(s) %s and %d unit(s) %s", mathfmt.AbsInt(h), hDir, mathfmt.AbsInt(k), vDir)
	}
	hDir, vDir := "right", "up"
	if h < 0 {
		hDir = "left"
	}
	if k < 0 {
		vDir = "down"
	}
	shiftDescription := describe(hDir, vDir)
	outside := "Adding " + mathfmt.MathHTML(mathfmt.NumHTML(k))
	if k < 0 {
		outside = "Subtracting " + mathfmt.MathHTML(strconv.Itoa(-k))
	}
	gOfX := mathfmt.MathHTML("<i>g</i>(" + mathfmt.VarHTML("x") + ") = " + shifted + mathfmt.SignedNumHTML(k))
	fOfX := mathfmt.MathHTML("<i>f</i>(" + mathfmt.VarHTML("x") + ") = " + parent)
	insideStep := "Inside: " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + " is replaced by " + mathfmt.MathHTML(inner) + ". That inside equals 0 when " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(h)) +
		", so " + keyPoint + " moves from " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = 0") + " to " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(h)) + ": " + hDir + " " + strconv.Itoa(mathfmt.AbsInt(h)) +
		". (Inside changes go the opposite way from how the sign looks.)"
	outsideStep := "Outside: " + outside + " at the end changes every output by that amount, so the graph moves " + vDir + " " + strconv.Itoa(mathfmt.AbsInt(k)) + ". (Outside changes do what they look like.)"
	figure := shiftFigure(parentGraph, h, k, hDir, vDir, keyPointLabelSide)
	var p Problem
	if !askForFormula {
		// Read the shift from the formula: where does the key point land?
		p.Prompt = "The graph of " + gOfX + " is the graph of " + fOfX + " shifted. " + strings.ToUpper(keyPoint[:1]) + keyPoint[1:] + " of " + mathfmt.MathHTML("<i>f</i>") +
			" is at (0, 0). Where is it on the graph of " + mathfmt.MathHTML("<i>g</i>") + "?"
		p.Hint = "Enter an ordered pair like (2, -3)."
		p.Steps = []string{
			"A " + glossary.Term("shift") + " slides a graph without changing its shape. Compare " + mathfmt.MathHTML("<i>g</i>") + " with " + mathfmt.MathHTML("<i>f</i>") + " piece by piece: the change inside, then the change outside.",
			insideStep,
			outsideStep,
			"So the graph moves " + shiftDescription + ", and " + keyPoint + " goes from (0, 0) to " + mathfmt.MathHTML(mathfmt.PointHTML(h, k)) + "." + figure,
		}
		p.Kind = KindPoint
		p.Ans.Values = []float64{float64(h), float64(k)}
		p.Canonical = fmt.Sprintf("(%d, %d)", h, k)
		p.Display = mathfmt.MathHTML(mathfmt.PointHTML(h, k))
		return p
	}
	// Go the other way: from a description of the shift to the formula.
	p.Prompt = "The graph of " + fOfX + " is shifted " + shiftDescription + ". Write the equation of the new graph, " + mathfmt.MathHTML("<i>g</i>("+mathfmt.VarHTML("x")+")") + "."
	p.Hint = "Type the rule for g(x), like (x-2)^2+5, abs(x+1)-3 or sqrt(x-4)+2."
	p.Steps = []string{
		"A " + glossary.Term("shift") + " slides a graph without changing its shape. A left/right move changes the inside (what replaces " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + "); an up/down move adds or subtracts at the end.",
		"Moving " + hDir + " " + strconv.Itoa(mathfmt.AbsInt(h)) + ": replace " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + " with " + mathfmt.MathHTML(inner) + ". It looks backwards, but " + keyPoint + " needs the inside to be 0, and " +
			mathfmt.MathHTML(inner+" = 0") + " happens at " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(h)) + ". (Inside changes go the opposite way from how the sign looks.)",
		"Moving " + vDir + " " + strconv.Itoa(mathfmt.AbsInt(k)) + ": " + strings.ToLower(outside[:1]) + outside[1:] + " at the end, which changes every output by that amount.",
		"Put together: " + gOfX + ". Check: " + keyPoint + " is now at " + mathfmt.MathHTML(mathfmt.PointHTML(h, k)) + ", which is " + shiftDescription + " from (0, 0) ✓" + figure,
	}
	var typed string
	switch {
	case strings.Contains(parent, "|"):
		typed = fmt.Sprintf("abs(x-(%d))+(%d)", h, k)
	case strings.Contains(parent, "√") || strings.Contains(parent, "sqrt"):
		typed = fmt.Sprintf("sqrt(x-(%d))+(%d)", h, k)
	default:
		typed = fmt.Sprintf("(x-(%d))^2+(%d)", h, k)
	}
	p = expressionAnswer(p, typed, gOfX)
	p.Ans.NoSimp = true // (x − 3)² + 2 and x² − 6x + 11 are both fine
	return p
}

// ================= Exponentials & Logarithms =================

func GenExpGrowth(r *rand.Rand) Problem {
	var p Problem
	switch r.IntN(3) {
	case 0:
		P := pickOne(r, 500, 1000, 1500, 2000, 2500, 5000)
		rate := pickOne(r, 2, 3, 4, 5, 6, 8)
		t := randInt(r, 2, 10)
		A := float64(P) * math.Pow(1+float64(rate)/100, float64(t))
		dec := mathfmt.FormatFloat(float64(rate)/100, 2)
		mult := mathfmt.FormatFloat(1+float64(rate)/100, 2)
		factor := math.Pow(1+float64(rate)/100, float64(t))
		p.Prompt = fmt.Sprintf("$%d is invested at %d%% interest compounded annually. How much is in the account after %d years? Round to the nearest cent.", P, rate, t)
		p.Steps = []string{
			"With " + glossary.Term("compound_interest") + ", each year you keep all your money (100%) and gain " + strconv.Itoa(rate) + "% more, so the balance is multiplied by the same number every year.",
			"Write the rate as a decimal: " + strconv.Itoa(rate) + "% = " + strconv.Itoa(rate) + " ÷ 100 = " + dec + ". The yearly multiplier is 1 + " + dec + " = " + mult + ".",
			"Multiplying by " + mult + " for " + strconv.Itoa(t) + " years is the same as multiplying by " + mathfmt.MathHTML(mult+mathfmt.SuperscriptHTML(strconv.Itoa(t))) + ": " +
				mathfmt.MathHTML(mathfmt.VarHTML("A")+" = "+mathfmt.VarHTML("P")+"(1 + "+mathfmt.VarHTML("r")+")"+mathfmt.SuperscriptHTML(mathfmt.VarHTML("t"))+fmt.Sprintf(" = %d(%s)", P, mult)+mathfmt.SuperscriptHTML(strconv.Itoa(t))) + ".",
			"With a calculator: " + mathfmt.MathHTML(mult+mathfmt.SuperscriptHTML(strconv.Itoa(t))+" ≈ "+mathfmt.FormatFloat(factor, 6)) + ", and " + mathfmt.MathHTML(fmt.Sprintf("%d × %s ≈ %s", P, mathfmt.FormatFloat(factor, 6), mathfmt.FormatFloat(A, 4))) + ".",
			"Round to the nearest cent: $" + mathfmt.Money(A) + ". Sanity check: it's more than the $" + strconv.Itoa(P) + " we started with ✓" +
				growthFigure(func(x float64) float64 { return float64(P) * math.Pow(1+float64(rate)/100, x) }, t, float64(P), A, true, "dollars"),
		}
		p = decimalAnswer(p, A, 2, 0.011)
		p.Canonical, p.Display = mathfmt.Money(A), "$"+mathfmt.Money(A)
		return p
	case 1:
		N0 := randInt(r, 2, 9) * 1000
		pct := pickOne(r, 2, 3, 4, 5, 8, 10)
		t := randInt(r, 2, 8)
		N := float64(N0) * math.Pow(1-float64(pct)/100, float64(t))
		keep := mathfmt.FormatFloat(1-float64(pct)/100, 2)
		factor := math.Pow(1-float64(pct)/100, float64(t))
		p.Prompt = fmt.Sprintf("A town of %d people shrinks by %d%% each year. What is the population after %d years? Round to the nearest whole person.", N0, pct, t)
		p.Steps = []string{
			"Shrinking by " + strconv.Itoa(pct) + "% each year means keeping " + strconv.Itoa(100-pct) + "% each year. That's " + glossary.Term("exponential", "exponential decay") + ": multiply by the same number every year.",
			strconv.Itoa(100-pct) + "% as a decimal is " + keep + ", so each year the population is multiplied by " + keep + ".",
			"After " + strconv.Itoa(t) + " years: " + mathfmt.MathHTML(mathfmt.VarHTML("N")+" = "+mathfmt.VarHTML("N")+"<sub>0</sub>(1 − "+mathfmt.VarHTML("r")+")"+mathfmt.SuperscriptHTML(mathfmt.VarHTML("t"))+fmt.Sprintf(" = %d(%s)", N0, keep)+mathfmt.SuperscriptHTML(strconv.Itoa(t))) + ", where " + mathfmt.MathHTML(mathfmt.VarHTML("N")+"<sub>0</sub>") + " is the starting population.",
			"With a calculator: " + mathfmt.MathHTML(keep+mathfmt.SuperscriptHTML(strconv.Itoa(t))+" ≈ "+mathfmt.FormatFloat(factor, 6)) + ", and " + mathfmt.MathHTML(fmt.Sprintf("%d × %s ≈ %s", N0, mathfmt.FormatFloat(factor, 6), mathfmt.FormatFloat(N, 2))) + ".",
			"Round to a whole person: " + mathfmt.FormatFloat(N, 0) + ". Sanity check: it's fewer than " + strconv.Itoa(N0) + ", as it should be for a shrinking town ✓" +
				growthFigure(func(x float64) float64 { return float64(N0) * math.Pow(1-float64(pct)/100, x) }, t, float64(N0), math.Round(N), false, "people"),
		}
		return decimalAnswer(p, math.Round(N), 0, 0.51)
	default:
		P := pickOne(r, 1000, 2000, 3000, 4000)
		rate := pickOne(r, 3, 4, 5, 6)
		t := randInt(r, 2, 12)
		A := float64(P) * math.Exp(float64(rate*t)/100)
		dec := mathfmt.FormatFloat(float64(rate)/100, 2)
		rt := mathfmt.FormatFloat(float64(rate*t)/100, 2)
		p.Prompt = fmt.Sprintf("$%d is invested at %d%% interest compounded continuously. How much is in the account after %d years? Round to the nearest cent.", P, rate, t)
		p.Steps = []string{
			"“Compounded continuously” means interest is added every instant. The formula for that uses the special number " + glossary.Term("euler_e", "e") + " (about 2.718): " +
				mathfmt.MathHTML(mathfmt.VarHTML("A")+" = "+mathfmt.VarHTML("P")+mathfmt.VarHTML("e")+mathfmt.SuperscriptHTML(mathfmt.VarHTML("r")+mathfmt.VarHTML("t"))) + ".",
			"Rate as a decimal: " + strconv.Itoa(rate) + "% = " + dec + ". Multiply by the years: " + mathfmt.MathHTML(mathfmt.VarHTML("r")+mathfmt.VarHTML("t")+fmt.Sprintf(" = %s × %d = %s", dec, t, rt)) + ".",
			"Substitute: " + mathfmt.MathHTML(mathfmt.VarHTML("A")+fmt.Sprintf(" = %d", P)+mathfmt.VarHTML("e")+mathfmt.SuperscriptHTML(rt)) + ".",
			"With a calculator (the e<sup>x</sup> key): " + mathfmt.MathHTML(mathfmt.VarHTML("e")+mathfmt.SuperscriptHTML(rt)+" ≈ "+mathfmt.FormatFloat(math.Exp(float64(rate*t)/100), 6)) + ", and " +
				mathfmt.MathHTML(fmt.Sprintf("%d × %s ≈ %s", P, mathfmt.FormatFloat(math.Exp(float64(rate*t)/100), 6), mathfmt.FormatFloat(A, 4))) + ".",
			"Round to the nearest cent: $" + mathfmt.Money(A) + "." +
				growthFigure(func(x float64) float64 { return float64(P) * math.Exp(float64(rate)*x/100) }, t, float64(P), A, true, "dollars"),
		}
		p = decimalAnswer(p, A, 2, 0.011)
		p.Canonical, p.Display = mathfmt.Money(A), "$"+mathfmt.Money(A)
		return p
	}
}

func GenLogEval(r *rand.Rand) Problem {
	var p Problem
	switch r.IntN(3) {
	case 0:
		b := pickOne(r, 2, 3, 4, 5, 10)
		n := randInt(r, -2, 4)
		if b >= 4 && n > 3 {
			n = 3
		}
		var arg string
		if n >= 0 {
			arg = mathfmt.NumHTML(mathfmt.PowInt(b, n))
		} else {
			arg = mathfmt.StackedFractionHTML("1", mathfmt.NumHTML(mathfmt.PowInt(b, -n)))
		}
		p.Prompt = "Evaluate: " + mathfmt.MathHTML(mathfmt.LogHTML(mathfmt.NumHTML(b), arg))
		p.Steps = []string{
			"A " + glossary.Term("logarithm") + " asks for an exponent. " + mathfmt.MathHTML(mathfmt.LogHTML(mathfmt.NumHTML(b), arg)) + " asks: “" + mathfmt.NumHTML(b) + " to what power gives " + mathfmt.MathHTML(arg) + "?”",
		}
		switch {
		case n == 0:
			p.Steps = append(p.Steps, "Any nonzero number to the power 0 is 1: "+mathfmt.MathHTML(mathfmt.NumHTML(b)+mathfmt.SuperscriptHTML("0")+" = 1")+".")
		case n > 0:
			p.Steps = append(p.Steps, "List powers of "+mathfmt.MathHTML(mathfmt.NumHTML(b))+" until you reach "+mathfmt.MathHTML(arg)+": "+powersOfBaseHTML(b, n)+".")
		default:
			m := -n
			p.Steps = append(p.Steps,
				"The number is a fraction with 1 on top, so the exponent is negative. A negative exponent means “1 over”: "+
					mathfmt.MathHTML(mathfmt.NumHTML(b)+mathfmt.SuperscriptHTML(mathfmt.NumHTML(n))+" = "+mathfmt.StackedFractionHTML("1", mathfmt.NumHTML(b)+mathfmt.SuperscriptHTML(strconv.Itoa(m))))+".",
				"Since "+mathfmt.MathHTML(mathfmt.NumHTML(b)+mathfmt.SuperscriptHTML(strconv.Itoa(m))+" = "+mathfmt.NumHTML(mathfmt.PowInt(b, m)))+", we get "+mathfmt.MathHTML(mathfmt.NumHTML(b)+mathfmt.SuperscriptHTML(mathfmt.NumHTML(n))+" = "+arg)+".")
		}
		p.Steps = append(p.Steps, "So "+mathfmt.MathHTML(mathfmt.NumHTML(b)+mathfmt.SuperscriptHTML(mathfmt.NumHTML(n))+" = "+arg)+", and "+mathfmt.MathHTML(mathfmt.LogHTML(mathfmt.NumHTML(b), arg)+" = "+mathfmt.NumHTML(n))+".")
		return integerAnswer(p, n)
	case 1:
		n := randInt(r, -3, 6)
		p.Prompt = "Evaluate: " + mathfmt.MathHTML("ln("+mathfmt.VarHTML("e")+mathfmt.SuperscriptHTML(mathfmt.NumHTML(n))+")")
		p.Steps = []string{
			glossary.Term("natural_log", "ln") + " is the natural log: a logarithm whose base is the special number " + glossary.Term("euler_e", "e") + " (about 2.718).",
			"So " + mathfmt.MathHTML("ln("+mathfmt.VarHTML("e")+mathfmt.SuperscriptHTML(mathfmt.NumHTML(n))+")") + " asks: “" + mathfmt.VarHTML("e") + " to what power gives " + mathfmt.MathHTML(mathfmt.VarHTML("e")+mathfmt.SuperscriptHTML(mathfmt.NumHTML(n))) + "?”",
			"The power is written right there: " + mathfmt.MathHTML(mathfmt.NumHTML(n)) + ". (ln and " + mathfmt.MathHTML(mathfmt.VarHTML("e")+mathfmt.SuperscriptHTML("…")) + " undo each other.) So the answer is " + mathfmt.MathHTML(mathfmt.NumHTML(n)) + ".",
		}
		return integerAnswer(p, n)
	default:
		b := pickOne(r, 2, 3)
		k := randInt(r, 2, 3)
		if b == 3 {
			k = 2
		}
		big := mathfmt.PowInt(b, k)
		res := mathfmt.NewFrac(1, k)
		rootName := map[int]string{2: "square", 3: "cube"}[k]
		p.Prompt = "Evaluate: " + mathfmt.MathHTML(mathfmt.LogHTML(mathfmt.NumHTML(big), mathfmt.NumHTML(b)))
		p.Steps = []string{
			"A " + glossary.Term("logarithm") + " asks for an exponent: " + mathfmt.MathHTML(mathfmt.NumHTML(big)) + " to what power gives " + mathfmt.MathHTML(mathfmt.NumHTML(b)) + "?",
			mathfmt.MathHTML(mathfmt.NumHTML(b)) + " is smaller than " + mathfmt.MathHTML(mathfmt.NumHTML(big)) + ", so the power must be between 0 and 1: a fraction.",
			"Notice " + mathfmt.MathHTML(repeatHTML(mathfmt.NumHTML(b), k, " × ")+" = "+mathfmt.NumHTML(big)) + ", so " + mathfmt.MathHTML(mathfmt.NumHTML(b)) + " is the " + rootName + " root of " + mathfmt.MathHTML(mathfmt.NumHTML(big)) + ". Taking a " + rootName + " root is the same as raising to the power " + mathfmt.MathHTML(mathfmt.FractionHTML(res)) + ".",
			"So " + mathfmt.MathHTML(mathfmt.NumHTML(big)+mathfmt.SuperscriptHTML(mathfmt.FractionHTML(res))+" = "+mathfmt.NumHTML(b)) + ", and the answer is " + mathfmt.MathHTML(mathfmt.FractionHTML(res)) + ".",
		}
		return fractionAnswer(p, res, false)
	}
}

func GenLogSolve(r *rand.Rand) Problem {
	var p Problem
	b := pickOne(r, 2, 3, 5, 10)
	meaning := func(inside string, n int) string {
		return "A " + glossary.Term("logarithm") + " equation is an exponent fact in disguise: " + mathfmt.MathHTML(mathfmt.LogHTML(mathfmt.NumHTML(b), inside)+" = "+mathfmt.NumHTML(n)) +
			" means “" + mathfmt.NumHTML(b) + " to the power " + mathfmt.NumHTML(n) + " gives " + mathfmt.MathHTML(inside) + "”."
	}
	switch r.IntN(3) {
	case 0:
		n := randInt(r, -2, 3)
		var res mathfmt.Frac
		if n >= 0 {
			res = mathfmt.IntFrac(mathfmt.PowInt(b, n))
		} else {
			res = mathfmt.NewFrac(1, mathfmt.PowInt(b, -n))
		}
		p.Prompt = "Solve for " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + ": " + mathfmt.MathHTML(mathfmt.LogHTML(mathfmt.NumHTML(b), mathfmt.VarHTML("x"))+" = "+mathfmt.NumHTML(n))
		compute := ""
		switch {
		case n == 0:
			compute = "Any nonzero number to the power 0 is 1, so " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = 1") + "."
		case n > 0:
			compute = "Multiply it out: " + mathfmt.MathHTML(mathfmt.NumHTML(b)+mathfmt.SuperscriptHTML(mathfmt.NumHTML(n))+" = "+repeatHTML(mathfmt.NumHTML(b), n, " × ")+" = "+mathfmt.NumHTML(mathfmt.PowInt(b, n))) + "."
		default:
			compute = "A negative exponent means “1 over”: " + mathfmt.MathHTML(mathfmt.NumHTML(b)+mathfmt.SuperscriptHTML(mathfmt.NumHTML(n))+" = "+mathfmt.StackedFractionHTML("1", mathfmt.NumHTML(b)+mathfmt.SuperscriptHTML(strconv.Itoa(-n)))+" = "+mathfmt.FractionHTML(res)) + "."
		}
		p.Steps = []string{
			meaning(mathfmt.VarHTML("x"), n),
			"Rewrite it as an exponent: " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(b)+mathfmt.SuperscriptHTML(mathfmt.NumHTML(n))) + ".",
			compute,
			"Check: " + mathfmt.MathHTML(mathfmt.LogHTML(mathfmt.NumHTML(b), mathfmt.FractionHTML(res))) + " asks “" + mathfmt.NumHTML(b) + " to what power gives " + mathfmt.MathHTML(mathfmt.FractionHTML(res)) + "?” The answer is " + mathfmt.MathHTML(mathfmt.NumHTML(n)) + " ✓",
		}
		return fractionAnswer(p, res, false)
	case 1:
		a := randInt(r, 1, 4)
		n := randInt(r, 1, 3)
		if b == 10 {
			n = randInt(r, 1, 2)
		}
		x := randInt(r, -5, 10)
		c := mathfmt.PowInt(b, n) - a*x
		pw := mathfmt.PowInt(b, n)
		inside := mathfmt.PolynomialHTML("x", a, c)
		p.Prompt = "Solve for " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + ": " + mathfmt.MathHTML(mathfmt.LogHTML(mathfmt.NumHTML(b), inside)+" = "+mathfmt.NumHTML(n))
		p.Steps = []string{
			meaning(inside, n),
			"Rewrite it as an exponent: " + mathfmt.MathHTML(inside+" = "+mathfmt.NumHTML(b)+mathfmt.SuperscriptHTML(mathfmt.NumHTML(n))+" = "+mathfmt.NumHTML(pw)) + ". Now it's an ordinary equation.",
		}
		if c != 0 {
			p.Steps = append(p.Steps, "Solve it: "+moveConstantPhrase(c)+": "+mathfmt.MathHTML(mathfmt.PolynomialHTML("x", a, 0)+" = "+mathfmt.NumHTML(pw-c))+".")
		}
		if a != 1 {
			p.Steps = append(p.Steps, "Divide both sides by "+mathfmt.MathHTML(mathfmt.NumHTML(a))+": "+mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(x))+".")
		} else if c == 0 {
			p.Steps = append(p.Steps, "So "+mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(x))+".")
		}
		p.Steps = append(p.Steps, "Check: the inside is "+mathfmt.MathHTML(mathfmt.SubstitutionChainHTML(x, a, c))+", which is positive (logs need that), and "+
			mathfmt.MathHTML(mathfmt.LogHTML(mathfmt.NumHTML(b), mathfmt.NumHTML(pw))+" = "+mathfmt.NumHTML(n))+" ✓")
		return integerAnswer(p, x)
	default:
		n := randInt(r, 2, 4)
		if b == 10 || b == 5 {
			n = randInt(r, 2, 3)
		}
		j := randInt(r, 1, n-1)
		k := mathfmt.PowInt(b, j)
		x := mathfmt.PowInt(b, n-j)
		p.Prompt = "Solve for " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + ": " + mathfmt.MathHTML(mathfmt.LogHTML(mathfmt.NumHTML(b), mathfmt.VarHTML("x"))+" + "+mathfmt.LogHTML(mathfmt.NumHTML(b), mathfmt.NumHTML(k))+" = "+mathfmt.NumHTML(n))
		p.Steps = []string{
			"Two logs with the same base that are added combine into one log of the product: " + mathfmt.MathHTML("log "+mathfmt.VarHTML("A")+" + log "+mathfmt.VarHTML("B")+" = log("+mathfmt.VarHTML("A")+" × "+mathfmt.VarHTML("B")+")") +
				". This works because logs are exponents, and multiplying powers adds exponents.",
			"Combine: " + mathfmt.MathHTML(mathfmt.LogHTML(mathfmt.NumHTML(b), mathfmt.NumHTML(k)+mathfmt.VarHTML("x"))+" = "+mathfmt.NumHTML(n)) + ".",
			"Rewrite as an exponent: " + mathfmt.MathHTML(mathfmt.NumHTML(k)+mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(b)+mathfmt.SuperscriptHTML(mathfmt.NumHTML(n))+" = "+mathfmt.NumHTML(mathfmt.PowInt(b, n))) + ".",
			"Divide both sides by " + mathfmt.MathHTML(mathfmt.NumHTML(k)) + ": " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(mathfmt.PowInt(b, n))+" ÷ "+mathfmt.NumHTML(k)+" = "+mathfmt.NumHTML(x)) + ".",
			"Check: " + mathfmt.MathHTML(mathfmt.LogHTML(mathfmt.NumHTML(b), mathfmt.NumHTML(x))+" = "+strconv.Itoa(n-j)) + " and " + mathfmt.MathHTML(mathfmt.LogHTML(mathfmt.NumHTML(b), mathfmt.NumHTML(k))+" = "+strconv.Itoa(j)) + ", and " + mathfmt.MathHTML(fmt.Sprintf("%d + %d = %d", n-j, j, n)) + " ✓",
		}
		return integerAnswer(p, x)
	}
}

func GenExpEq(r *rand.Rand) Problem {
	var p Problem
	sameBase := "Key idea: if two powers of the same " + glossary.Term("base") + " are equal, their " + glossary.Term("exponent", "exponents") + " must be equal too (for example, " +
		mathfmt.MathHTML("2"+mathfmt.SuperscriptHTML(mathfmt.VarHTML("x"))+" = 2"+mathfmt.SuperscriptHTML("5")) + " means " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = 5") + ")."
	switch r.IntN(3) {
	case 0:
		b := pickOne(r, 2, 3, 5)
		maxN := map[int]int{2: 7, 3: 5, 5: 4}[b]
		n := randInt(r, 1, maxN)
		a, c := randInt(r, 1, 3), randInt(r, -5, 5)
		res := mathfmt.NewFrac(n-c, a)
		N := mathfmt.PowInt(b, n)
		p.Prompt = "Solve for " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + ": " + mathfmt.MathHTML(mathfmt.NumHTML(b)+mathfmt.SuperscriptHTML(mathfmt.PolynomialHTML("x", a, c))+" = "+mathfmt.NumHTML(N))
		write := "Write " + mathfmt.MathHTML(mathfmt.NumHTML(N)) + " as a power of " + mathfmt.MathHTML(mathfmt.NumHTML(b)) + ". "
		if n == 1 {
			write += mathfmt.MathHTML(mathfmt.NumHTML(N)+" = "+mathfmt.NumHTML(b)+mathfmt.SuperscriptHTML("1")) + " (any number is itself to the power 1)."
		} else {
			write += "Multiply " + mathfmt.MathHTML(mathfmt.NumHTML(b)) + " by itself until you reach it: " + mathfmt.MathHTML(repeatHTML(mathfmt.NumHTML(b), n, " × ")+" = "+mathfmt.NumHTML(N)) + ", so " + mathfmt.MathHTML(mathfmt.NumHTML(N)+" = "+mathfmt.NumHTML(b)+mathfmt.SuperscriptHTML(mathfmt.NumHTML(n))) + "."
		}
		p.Steps = []string{
			sameBase,
			write,
			"Now both sides are powers of " + mathfmt.MathHTML(mathfmt.NumHTML(b)) + ", so set the exponents equal: " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", a, c)+" = "+mathfmt.NumHTML(n)) + ".",
		}
		if c != 0 {
			p.Steps = append(p.Steps, "Solve: "+moveConstantPhrase(c)+": "+mathfmt.MathHTML(mathfmt.PolynomialHTML("x", a, 0)+" = "+mathfmt.NumHTML(n-c))+".")
		}
		if a != 1 {
			p.Steps = append(p.Steps, "Divide both sides by "+mathfmt.MathHTML(mathfmt.NumHTML(a))+": "+mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.FractionHTML(res))+".")
		} else {
			p.Steps = append(p.Steps, "So "+mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.FractionHTML(res))+".")
		}
		return fractionAnswer(p, res, false)
	case 1:
		b := pickOne(r, 2, 3)
		pw := []int{1, 2, 3}
		r.Shuffle(3, func(i, j int) { pw[i], pw[j] = pw[j], pw[i] })
		pe, qe := pw[0], pw[1]
		c := randNonZero(r, -4, 4)
		res := mathfmt.NewFrac(qe*c, pe-qe)
		B1, B2 := mathfmt.PowInt(b, pe), mathfmt.PowInt(b, qe)
		asPower := func(B, e int) string {
			if e == 1 {
				return mathfmt.MathHTML(mathfmt.NumHTML(B) + " = " + mathfmt.NumHTML(b) + mathfmt.SuperscriptHTML("1"))
			}
			return mathfmt.MathHTML(mathfmt.NumHTML(B) + " = " + repeatHTML(mathfmt.NumHTML(b), e, " × ") + " = " + mathfmt.NumHTML(b) + mathfmt.SuperscriptHTML(strconv.Itoa(e)))
		}
		p.Prompt = "Solve for " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + ": " + mathfmt.MathHTML(mathfmt.NumHTML(B1)+mathfmt.SuperscriptHTML(mathfmt.VarHTML("x"))+" = "+mathfmt.NumHTML(B2)+mathfmt.SuperscriptHTML(mathfmt.PolynomialHTML("x", 1, c)))
		p.Steps = []string{
			sameBase + " The two sides have different bases, so first make them match.",
			"Both are powers of " + mathfmt.MathHTML(mathfmt.NumHTML(b)) + ": " + asPower(B1, pe) + " and " + asPower(B2, qe) + ".",
			"Rewrite. A power of a power multiplies the exponents: " + mathfmt.MathHTML(mathfmt.NumHTML(b)+mathfmt.SuperscriptHTML(mathfmt.PolynomialHTML("x", pe, 0))+" = "+mathfmt.NumHTML(b)+mathfmt.SuperscriptHTML(mathfmt.NumHTML(qe)+mathfmt.BinomialHTML(1, "x", c))) + ".",
			"Set the exponents equal and " + glossary.Term("distribute", "distribute") + ": " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", pe, 0)+" = "+mathfmt.PolynomialHTML("x", qe, qe*c)) + ".",
			"Collect the " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + " terms on the left (subtract " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", qe, 0)) + " from both sides): " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", pe-qe, 0)+" = "+mathfmt.NumHTML(qe*c)) + ".",
			"Divide by " + mathfmt.MathHTML(mathfmt.NumInParensHTML(pe-qe)) + ": " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.FractionHTML(res)) + ".",
		}
		return fractionAnswer(p, res, false)
	default:
		b := pickOne(r, 2, 3, 5)
		var N int
		for {
			N = randInt(r, 3, 60)
			isPower := false
			for k := 1; mathfmt.PowInt(b, k) <= N; k++ {
				if mathfmt.PowInt(b, k) == N {
					isPower = true
				}
			}
			if !isPower {
				break
			}
		}
		x := math.Log(float64(N)) / math.Log(float64(b))
		lo := int(math.Floor(x))
		lnN, lnB := math.Log(float64(N)), math.Log(float64(b))
		p.Prompt = "Solve for " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + ": " + mathfmt.MathHTML(mathfmt.NumHTML(b)+mathfmt.SuperscriptHTML(mathfmt.VarHTML("x"))+" = "+mathfmt.NumHTML(N)) + ". Round to the nearest hundredth."
		p.Steps = []string{
			mathfmt.MathHTML(mathfmt.NumHTML(N)) + " isn't a whole-number power of " + mathfmt.MathHTML(mathfmt.NumHTML(b)) + ": " + mathfmt.MathHTML(mathfmt.NumHTML(b)+mathfmt.SuperscriptHTML(strconv.Itoa(lo))+" = "+mathfmt.NumHTML(mathfmt.PowInt(b, lo))) + " and " +
				mathfmt.MathHTML(mathfmt.NumHTML(b)+mathfmt.SuperscriptHTML(strconv.Itoa(lo+1))+" = "+mathfmt.NumHTML(mathfmt.PowInt(b, lo+1))) + ". So " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + " is somewhere between " + strconv.Itoa(lo) + " and " + strconv.Itoa(lo+1) + ". Logarithms find the exact value.",
			"Take the " + glossary.Term("natural_log") + " of both sides. A log rule lets the exponent come down in front: " + mathfmt.MathHTML("ln("+mathfmt.NumHTML(b)+mathfmt.SuperscriptHTML(mathfmt.VarHTML("x"))+") = "+mathfmt.VarHTML("x")+" · ln "+mathfmt.NumHTML(b)) + ". So " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" · ln "+mathfmt.NumHTML(b)+" = ln "+mathfmt.NumHTML(N)) + ".",
			"Divide both sides by " + mathfmt.MathHTML("ln "+mathfmt.NumHTML(b)) + ": " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.StackedFractionHTML("ln "+mathfmt.NumHTML(N), "ln "+mathfmt.NumHTML(b))) + ".",
			"With a calculator: " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.FormatFloat(lnN, 4), mathfmt.FormatFloat(lnB, 4))+" ≈ "+mathfmt.FormatFloat(x, 4)) + ".",
			"Round to the nearest hundredth: " + mathfmt.MathHTML(mathfmt.FormatFloat(x, 2)) + ". Check: it's between " + strconv.Itoa(lo) + " and " + strconv.Itoa(lo+1) + ", as expected ✓" + powerMeetsLineFigure(b, N, x),
		}
		return decimalAnswer(p, x, 2, 0.0051)
	}
}

// ================= Trigonometry =================

func radiansText(f mathfmt.Frac) string {
	switch {
	case f.N == 0:
		return "0"
	case f.N == 1 && f.D == 1:
		return "pi"
	case f.D == 1:
		return fmt.Sprintf("%d*pi", f.N)
	case f.N == 1:
		return fmt.Sprintf("pi/%d", f.D)
	}
	return fmt.Sprintf("%d*pi/%d", f.N, f.D)
}

func radiansHTML(f mathfmt.Frac) string {
	top := "π"
	if mathfmt.AbsInt(f.N) != 1 {
		top = strconv.Itoa(mathfmt.AbsInt(f.N)) + "π"
	}
	sign := ""
	if f.N < 0 {
		sign = "−"
	}
	if f.D == 1 {
		return sign + top
	}
	return sign + mathfmt.StackedFractionHTML(top, strconv.Itoa(f.D))
}

func GenDegRad(r *rand.Rand) Problem {
	var p Problem
	key := "Key fact: half a turn is " + mathfmt.MathHTML("180°") + ", which is " + glossary.Term("pi", "π") + " " + glossary.Term("radian", "radians") + ". So " + mathfmt.MathHTML("180° = π") + "."
	if r.IntN(2) == 0 {
		d := randInt(r, 1, 24) * 15
		f := mathfmt.NewFrac(d, 180)
		g := mathfmt.GCD(d, 180)
		p.Prompt = "Convert " + mathfmt.MathHTML(mathfmt.DegreesHTML(d)) + " to radians. Give an exact answer in terms of π."
		p.Hint = "Type pi for π, e.g. 3pi/4."
		simplify := "Simplify the fraction " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(strconv.Itoa(d), "180")) + ": divide the top and bottom by their " + glossary.Term("gcf") + ", " + mathfmt.MathHTML(strconv.Itoa(g)) + ". That gives " + mathfmt.MathHTML(radiansHTML(f)) + "."
		p.Steps = []string{
			key + " That means " + mathfmt.MathHTML("1° = "+mathfmt.StackedFractionHTML("π", "180")) + " radians.",
			"Multiply the degrees by " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("π", "180")) + ": " + mathfmt.MathHTML(mathfmt.NumHTML(d)+" · "+mathfmt.StackedFractionHTML("π", "180")+" = "+mathfmt.StackedFractionHTML(strconv.Itoa(d)+"π", "180")) + ".",
			simplify,
			"Sanity check: " + mathfmt.MathHTML(mathfmt.DegreesHTML(d)) + " is " + mathfmt.MathHTML(mathfmt.FractionHTML(f)) + " of 180°, and the answer is " + mathfmt.MathHTML(mathfmt.FractionHTML(f)) + " of π ✓" + angleBothUnitsFigure(d, strconv.Itoa(d)+"°"),
		}
		p.Kind = KindNumber
		p.Ans.Value = f.Float() * math.Pi
		p.Canonical, p.Display = radiansText(f), mathfmt.MathHTML(radiansHTML(f))
		return p
	}
	q := pickOne(r, 2, 3, 4, 6, 12)
	var n int
	for {
		n = randInt(r, 1, 2*q)
		if mathfmt.GCD(n, q) == 1 {
			break
		}
	}
	f := mathfmt.NewFrac(n, q)
	deg := 180 * n / q
	p.Prompt = "Convert " + mathfmt.MathHTML(radiansHTML(f)) + " radians to degrees."
	p.Steps = []string{
		key,
		"So to change radians into degrees, replace π with 180° (that's the same as multiplying by " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("180°", "π")) + ", which cancels the π).",
		mathfmt.MathHTML(radiansHTML(f)+" = "+mathfmt.StackedFractionHTML(mathfmt.NumHTML(n)+" × 180°", mathfmt.NumHTML(q))+" = "+mathfmt.StackedFractionHTML(strconv.Itoa(n*180)+"°", mathfmt.NumHTML(q))+" = "+mathfmt.DegreesHTML(deg)) + "." + angleBothUnitsFigure(deg, figures.RadiansLabel(deg)),
	}
	return integerAnswer(p, deg)
}

// sideNamesFigure shows which side is opposite, adjacent and hypotenuse from
// the marked angle's point of view, with the side being worked on highlighted.
func sideNamesFigure(angle, highlight string) string {
	return figures.Figure(figures.RightTriangle{Angle: angle, Opposite: "opposite", Adjacent: "adjacent", Hypotenuse: "hypotenuse", Highlight: highlight}.SVG(), "")
}

func GenRightTri(r *rand.Rand) Problem {
	var p Problem
	p.Hint = "Round to the nearest tenth."
	sq := mathfmt.SuperscriptHTML("2")
	a2b2c2 := mathfmt.MathHTML(mathfmt.VarHTML("a") + sq + " + " + mathfmt.VarHTML("b") + sq + " = " + mathfmt.VarHTML("c") + sq)
	sides := "In a " + glossary.Term("right_triangle") + ", the longest side (across from the square corner) is the " + glossary.Term("hypotenuse") + ", and the two shorter sides are the " + glossary.Term("leg", "legs") + "."
	rootStep := func(name string, sum int, val float64) string {
		s := "Undo the square with a " + glossary.Term("square_root") + ": " + mathfmt.MathHTML(mathfmt.VarHTML(name)+" = "+mathfmt.SqrtHTML(strconv.Itoa(sum)))
		if mathfmt.IsSquare(sum) {
			return s + mathfmt.MathHTML(" = "+mathfmt.FormatFloat(val, 0)) + " exactly, because " + mathfmt.MathHTML(mathfmt.FormatFloat(val, 0)+" × "+mathfmt.FormatFloat(val, 0)+" = "+strconv.Itoa(sum)) + "."
		}
		return s + mathfmt.MathHTML(" ≈ "+mathfmt.FormatFloat(val, 3)) + " (calculator). Rounded to the nearest tenth: " + mathfmt.MathHTML(mathfmt.FormatFloat(val, 1)) + "."
	}
	switch r.IntN(3) {
	case 0:
		a, b := randInt(r, 2, 12), randInt(r, 2, 12)
		c := math.Sqrt(float64(a*a + b*b))
		p.Prompt = fmt.Sprintf("A right triangle has legs of length %d and %d. Find the length of the hypotenuse. Round to the nearest tenth if needed.", a, b) +
			figures.Figure(figures.RightTriangle{Opposite: strconv.Itoa(b), Adjacent: strconv.Itoa(a), Hypotenuse: "c", NotToScale: true}.SVG(), "")
		p.Steps = []string{
			sides + " Here the legs are " + strconv.Itoa(a) + " and " + strconv.Itoa(b) + ", and we want the hypotenuse " + mathfmt.MathHTML(mathfmt.VarHTML("c")) + ".",
			"The Pythagorean theorem links them: " + a2b2c2 + " (leg² + leg² = hypotenuse²).",
			"Square each leg: " + mathfmt.MathHTML(fmt.Sprintf("%d", a)+sq+fmt.Sprintf(" = %d", a*a)) + " and " + mathfmt.MathHTML(fmt.Sprintf("%d", b)+sq+fmt.Sprintf(" = %d", b*b)) + ". Add them: " + mathfmt.MathHTML(fmt.Sprintf("%d + %d = %d", a*a, b*b, a*a+b*b)) + ", so " + mathfmt.MathHTML(mathfmt.VarHTML("c")+sq+" = "+strconv.Itoa(a*a+b*b)) + ".",
			rootStep("c", a*a+b*b, c),
			"Check: " + mathfmt.MathHTML(mathfmt.FormatFloat(c, 1)) + " is longer than both legs, as the hypotenuse must be ✓",
		}
		return decimalAnswer(p, c, 1, 0.051)
	case 1:
		c := randInt(r, 6, 20)
		a := randInt(r, 2, c-1)
		b := math.Sqrt(float64(c*c - a*a))
		p.Prompt = fmt.Sprintf("A right triangle has hypotenuse %d and one leg %d. Find the other leg. Round to the nearest tenth if needed.", c, a) +
			figures.Figure(figures.RightTriangle{Opposite: "b", Adjacent: strconv.Itoa(a), Hypotenuse: strconv.Itoa(c), NotToScale: true}.SVG(), "")
		p.Steps = []string{
			sides + " Here the hypotenuse is " + strconv.Itoa(c) + ", one leg is " + strconv.Itoa(a) + ", and we want the other leg " + mathfmt.MathHTML(mathfmt.VarHTML("b")) + ".",
			"The Pythagorean theorem: " + a2b2c2 + ". To find a leg, subtract: " + mathfmt.MathHTML(mathfmt.VarHTML("b")+sq+" = "+mathfmt.VarHTML("c")+sq+" − "+mathfmt.VarHTML("a")+sq) + ".",
			"Square: " + mathfmt.MathHTML(fmt.Sprintf("%d", c)+sq+fmt.Sprintf(" = %d", c*c)) + " and " + mathfmt.MathHTML(fmt.Sprintf("%d", a)+sq+fmt.Sprintf(" = %d", a*a)) + ". Subtract: " + mathfmt.MathHTML(fmt.Sprintf("%d − %d = %d", c*c, a*a, c*c-a*a)) + ", so " + mathfmt.MathHTML(mathfmt.VarHTML("b")+sq+" = "+strconv.Itoa(c*c-a*a)) + ".",
			rootStep("b", c*c-a*a, b),
			"Check: " + mathfmt.MathHTML(mathfmt.FormatFloat(b, 1)) + " is shorter than the hypotenuse " + strconv.Itoa(c) + ", as a leg must be ✓",
		}
		return decimalAnswer(p, b, 1, 0.051)
	default:
		angle := pickOne(r, 20, 25, 30, 35, 40, 50, 55, 60, 65, 70)
		h := randInt(r, 5, 20)
		rad := float64(angle) * math.Pi / 180
		varXHTML := mathfmt.VarHTML("x")
		hs := strconv.Itoa(h)
		deg := mathfmt.DegreesHTML(angle)
		if r.IntN(2) == 0 {
			val := float64(h) * math.Sin(rad)
			p.Prompt = "Find " + mathfmt.MathHTML(varXHTML) + ", the side opposite the " + mathfmt.MathHTML(deg) + " angle. Round to the nearest tenth." + figures.Figure(figures.RightTriangle{Angle: strconv.Itoa(angle) + "°", Opposite: "x", Hypotenuse: hs, NotToScale: true}.SVG(), "")
			p.Steps = []string{
				"Label the sides from the " + mathfmt.MathHTML(deg) + " angle's point of view: " + mathfmt.MathHTML(varXHTML) + " is across from it, so it's the " + glossary.Term("opposite_side") + ". The side " + hs + " is across from the square corner, so it's the " + glossary.Term("hypotenuse") + "." + sideNamesFigure(strconv.Itoa(angle)+"°", "opposite"),
				"Which ratio uses opposite and hypotenuse? " + glossary.Term("sohcahtoa") + ": <b>SOH</b>, Sine = Opposite ÷ Hypotenuse.",
				"Write it with the numbers: " + mathfmt.MathHTML("sin "+deg+" = "+mathfmt.StackedFractionHTML(varXHTML, hs)) + ".",
				"Multiply both sides by " + hs + " to get " + mathfmt.MathHTML(varXHTML) + " alone: " + mathfmt.MathHTML(varXHTML+" = "+hs+" × sin "+deg) + ".",
				"With a calculator in degree mode: " + mathfmt.MathHTML("sin "+deg+" ≈ "+mathfmt.FormatFloat(math.Sin(rad), 4)) + ", so " + mathfmt.MathHTML(varXHTML+" ≈ "+hs+" × "+mathfmt.FormatFloat(math.Sin(rad), 4)+" ≈ "+mathfmt.FormatFloat(val, 3)) + ". Rounded: " + mathfmt.MathHTML(mathfmt.FormatFloat(val, 1)) + ".",
				"Check: " + mathfmt.MathHTML(mathfmt.FormatFloat(val, 1)) + " is shorter than the hypotenuse " + hs + " ✓",
			}
			return decimalAnswer(p, val, 1, 0.051)
		}
		val := float64(h) * math.Cos(rad)
		p.Prompt = "Find " + mathfmt.MathHTML(varXHTML) + ", the side adjacent to the " + mathfmt.MathHTML(deg) + " angle. Round to the nearest tenth." + figures.Figure(figures.RightTriangle{Angle: strconv.Itoa(angle) + "°", Adjacent: "x", Hypotenuse: hs, NotToScale: true}.SVG(), "")
		p.Steps = []string{
			"Label the sides from the " + mathfmt.MathHTML(deg) + " angle's point of view: " + mathfmt.MathHTML(varXHTML) + " is next to it (and isn't the longest side), so it's the " + glossary.Term("adjacent_side") + ". The side " + hs + " is across from the square corner, so it's the " + glossary.Term("hypotenuse") + "." + sideNamesFigure(strconv.Itoa(angle)+"°", "adjacent"),
			"Which ratio uses adjacent and hypotenuse? " + glossary.Term("sohcahtoa") + ": <b>CAH</b>, Cosine = Adjacent ÷ Hypotenuse.",
			"Write it with the numbers: " + mathfmt.MathHTML("cos "+deg+" = "+mathfmt.StackedFractionHTML(varXHTML, hs)) + ".",
			"Multiply both sides by " + hs + " to get " + mathfmt.MathHTML(varXHTML) + " alone: " + mathfmt.MathHTML(varXHTML+" = "+hs+" × cos "+deg) + ".",
			"With a calculator in degree mode: " + mathfmt.MathHTML("cos "+deg+" ≈ "+mathfmt.FormatFloat(math.Cos(rad), 4)) + ", so " + mathfmt.MathHTML(varXHTML+" ≈ "+hs+" × "+mathfmt.FormatFloat(math.Cos(rad), 4)+" ≈ "+mathfmt.FormatFloat(val, 3)) + ". Rounded: " + mathfmt.MathHTML(mathfmt.FormatFloat(val, 1)) + ".",
			"Check: " + mathfmt.MathHTML(mathfmt.FormatFloat(val, 1)) + " is shorter than the hypotenuse " + hs + " ✓",
		}
		return decimalAnswer(p, val, 1, 0.051)
	}
}

// sinTable holds exact sine values by reference angle, as {text, html}.
var sinTable = map[int][2]string{
	0: {"0", "0"}, 30: {"1/2", mathfmt.StackedFractionHTML("1", "2")}, 45: {"sqrt(2)/2", mathfmt.StackedFractionHTML(mathfmt.SqrtHTML("2"), "2")},
	60: {"sqrt(3)/2", mathfmt.StackedFractionHTML(mathfmt.SqrtHTML("3"), "2")}, 90: {"1", "1"},
}
var tanTable = map[int][2]string{
	0: {"0", "0"}, 30: {"sqrt(3)/3", mathfmt.StackedFractionHTML(mathfmt.SqrtHTML("3"), "3")}, 45: {"1", "1"}, 60: {"sqrt(3)", mathfmt.SqrtHTML("3")},
}

func GenUnitCircle(r *rand.Rand) Problem {
	angles := []int{0, 30, 45, 60, 90, 120, 135, 150, 180, 210, 225, 240, 270, 300, 315, 330}
	fn := pickOne(r, "sin", "cos", "tan")
	var d int
	for {
		d = pickOne(r, angles...)
		if !(fn == "tan" && (d == 90 || d == 270)) {
			break
		}
	}
	ref := d % 180
	if ref > 90 {
		ref = 180 - ref
	}
	rad := float64(d) * math.Pi / 180
	var val float64
	var entry [2]string
	switch fn {
	case "sin":
		val, entry = math.Sin(rad), sinTable[ref]
	case "cos":
		val, entry = math.Cos(rad), sinTable[90-ref]
	default:
		val, entry = math.Tan(rad), tanTable[ref]
	}
	if math.Abs(val) < 1e-12 {
		val = 0
	}
	text, html := entry[0], entry[1]
	if val < 0 {
		text, html = "-"+text, "−"+html
	}
	inRadians := false
	angleHTML := mathfmt.DegreesHTML(d)
	if r.IntN(2) == 0 {
		angleHTML = radiansHTML(mathfmt.NewFrac(d, 180))
		inRadians = true
	}
	var p Problem
	p.Prompt = "Find the exact value: " + mathfmt.MathHTML(fn+"("+angleHTML+")")
	p.Hint = "Exact form, e.g. sqrt(3)/2 or -1/2."
	if inRadians {
		p.Steps = append(p.Steps, "First change to degrees by replacing π with 180°: "+mathfmt.MathHTML(angleHTML+" = "+mathfmt.DegreesHTML(d))+".")
	}
	onAxis := d%90 == 0
	if onAxis {
		pts := map[int][2]int{0: {1, 0}, 90: {0, 1}, 180: {-1, 0}, 270: {0, -1}}
		pt := pts[d]
		p.Steps = append(p.Steps,
			"The angle "+mathfmt.MathHTML(mathfmt.DegreesHTML(d))+" lies right on an axis, so read its point on the "+glossary.Term("unit_circle")+" (radius 1): "+mathfmt.MathHTML(mathfmt.PointHTML(pt[0], pt[1]))+"."+unitCircleAngleFigure(d, false),
			"On the unit circle, cos is the "+mathfmt.MathHTML(mathfmt.VarHTML("x"))+"-coordinate, sin is the "+mathfmt.MathHTML(mathfmt.VarHTML("y"))+"-coordinate, and tan = sin ÷ cos. Here cos = "+mathfmt.MathHTML(mathfmt.NumHTML(pt[0]))+" and sin = "+mathfmt.MathHTML(mathfmt.NumHTML(pt[1]))+".",
		)
	} else {
		var refHow string
		switch {
		case d < 90:
			refHow = mathfmt.MathHTML(mathfmt.DegreesHTML(d)) + " is already less than 90°, so the reference angle is " + mathfmt.MathHTML(mathfmt.DegreesHTML(ref)) + "."
		case d < 180:
			refHow = "Distance to 180°: " + mathfmt.MathHTML("180° − "+mathfmt.DegreesHTML(d)+" = "+mathfmt.DegreesHTML(ref)) + "."
		case d < 270:
			refHow = "Distance past 180°: " + mathfmt.MathHTML(mathfmt.DegreesHTML(d)+" − 180° = "+mathfmt.DegreesHTML(ref)) + "."
		default:
			refHow = "Distance to 360°: " + mathfmt.MathHTML("360° − "+mathfmt.DegreesHTML(d)+" = "+mathfmt.DegreesHTML(ref)) + "."
		}
		var quadNum string
		var signRule string
		switch {
		case d < 90:
			quadNum, signRule = "I", "All three (sin, cos, tan) are positive"
		case d < 180:
			quadNum, signRule = "II", "only Sine is positive"
		case d < 270:
			quadNum, signRule = "III", "only Tangent is positive"
		default:
			quadNum, signRule = "IV", "only Cosine is positive"
		}
		sign := "positive"
		if val < 0 {
			sign = "negative"
		}
		basic := "sin 30° = " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("1", "2")) + ", sin 45° = " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.SqrtHTML("2"), "2")) + ", sin 60° = " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.SqrtHTML("3"), "2")) +
			"; cosine runs the other way, and tan = sin ÷ cos"
		p.Steps = append(p.Steps,
			"Find the "+glossary.Term("reference_angle")+": how far the angle is from the horizontal axis. "+refHow+unitCircleAngleFigure(d, true),
			"Use the basic value for "+mathfmt.MathHTML(mathfmt.DegreesHTML(ref))+" ("+basic+"): "+mathfmt.MathHTML(fn+" "+mathfmt.DegreesHTML(ref)+" = "+entry[1])+".",
			"Now the sign. "+mathfmt.MathHTML(mathfmt.DegreesHTML(d))+" is in "+glossary.Term("quadrant", "Quadrant")+" "+quadNum+", where "+signRule+" (memory trick: All Students Take Calculus). So "+fn+" is "+sign+" here.",
		)
	}
	p.Steps = append(p.Steps, "So "+mathfmt.MathHTML(fn+"("+angleHTML+") = "+html)+".")
	p.Kind = KindNumber
	p.Ans.Value = val
	p.Canonical, p.Display = text, mathfmt.MathHTML(html)
	return p
}

func GenTrigIdentity(r *rand.Rand) Problem {
	triples := [][3]int{{3, 4, 5}, {5, 12, 13}, {8, 15, 17}, {7, 24, 25}}
	t := triples[r.IntN(len(triples))]
	a, b, c := t[0], t[1], t[2]
	if r.IntN(2) == 0 {
		a, b = b, a
	}
	quad := randInt(r, 1, 4)
	sinSign := 1
	if quad >= 3 {
		sinSign = -1
	}
	cosSign := 1
	if quad == 2 || quad == 3 {
		cosSign = -1
	}
	sinV := mathfmt.NewFrac(sinSign*a, c)
	cosV := mathfmt.NewFrac(cosSign*b, c)
	quadNames := []string{"", "I", "II", "III", "IV"}
	var p Problem
	askTan := r.IntN(2) == 0
	target := "cos θ"
	if askTan {
		target = "tan θ"
	}
	sq := mathfmt.SuperscriptHTML("2")
	cs, as, bs := strconv.Itoa(c*c), strconv.Itoa(a*a), strconv.Itoa(b*b)
	side := map[int]string{1: "right", -1: "left"}[cosSign]
	p.Prompt = "Given " + mathfmt.MathHTML("sin θ = "+mathfmt.FractionHTML(sinV)) + " and θ is in Quadrant " + quadNames[quad] + ", find " + mathfmt.MathHTML(target) + "."
	p.Steps = []string{
		"θ (theta) is just a name for the angle. Use the " + glossary.Term("identity") + " " + mathfmt.MathHTML("sin"+sq+"θ + cos"+sq+"θ = 1") + ", which is always true. (" + mathfmt.MathHTML("sin"+sq+"θ") + " means (sin θ)" + sq + ".)",
		"Square the sine: " + mathfmt.MathHTML("("+mathfmt.FractionHTML(sinV)+")"+sq+" = "+mathfmt.StackedFractionHTML(as, cs)) + " (a negative times a negative is positive).",
		"Solve for " + mathfmt.MathHTML("cos"+sq+"θ") + ": " + mathfmt.MathHTML("cos"+sq+"θ = 1 − "+mathfmt.StackedFractionHTML(as, cs)+" = "+mathfmt.StackedFractionHTML(cs, cs)+" − "+mathfmt.StackedFractionHTML(as, cs)+" = "+mathfmt.StackedFractionHTML(bs, cs)) + ".",
		"Take the " + glossary.Term("square_root") + " of the top and bottom: " + mathfmt.MathHTML(mathfmt.SqrtHTML(bs)+" = "+strconv.Itoa(b)) + " and " + mathfmt.MathHTML(mathfmt.SqrtHTML(cs)+" = "+strconv.Itoa(c)) + ", so " + mathfmt.MathHTML("cos θ = ±"+mathfmt.StackedFractionHTML(strconv.Itoa(b), strconv.Itoa(c))) + ".",
		"Pick the sign. Cosine is the " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + "-coordinate, which is positive on the right (Quadrants I and IV) and negative on the left (II and III). Quadrant " + quadNames[quad] + " is on the " + side + ", so " + mathfmt.MathHTML("cos θ = "+mathfmt.FractionHTML(cosV)) + "." + quadrantFigure(quad, sinV, cosV),
	}
	if !askTan {
		return fractionAnswer(p, cosV, true)
	}
	tanV := sinV.Div(cosV)
	p.Steps = append(p.Steps, "Tangent is sine divided by cosine: "+mathfmt.MathHTML("tan θ = "+mathfmt.StackedFractionHTML("sin θ", "cos θ")+" = "+mathfmt.StackedFractionHTML(mathfmt.FractionHTML(sinV), mathfmt.FractionHTML(cosV))+" = "+mathfmt.FractionHTML(tanV))+" (the "+strconv.Itoa(c)+"s cancel).")
	return fractionAnswer(p, tanV, true)
}

// multiplyStepHTML describes multiplying each coefficient by its power of k,
// leaving out the x term when its coefficient is 0.
func multiplyStepHTML(a, b, k int) string {
	step := "Multiply: " + mathfmt.MathHTML(mathfmt.NumHTML(a)+" × "+mathfmt.NumHTML(k*k)+" = "+mathfmt.NumHTML(a*k*k))
	if b != 0 {
		step += " and " + mathfmt.MathHTML(mathfmt.NumHTML(b)+" × "+mathfmt.NumInParensHTML(k)+" = "+mathfmt.NumHTML(b*k))
	}
	return step + "."
}

// ================= Figures =================

// figureTextReplacer turns the HTML from mathfmt into plain text for figure
// labels, which can't hold tags.
var figureTextReplacer = strings.NewReplacer("<i>", "", "</i>", "", "<sup>2</sup>", "²", "<sup>3</sup>", "³")

// figurePolynomialText writes a polynomial as plain text for a figure: "2x² − 3".
func figurePolynomialText(name string, cs ...int) string {
	return figureTextReplacer.Replace(mathfmt.PolynomialHTML(name, cs...))
}

// figurePointText writes a point for a figure label: "(2, −3)".
func figurePointText(x, y int) string { return mathfmt.PointHTML(x, y) }

// brokenLineGraph is a function drawn as straight pieces joining dots at
// x = −6, −4, …, 6. Every dot sits on grid lines, so its value reads exactly.
type brokenLineGraph struct{ xs, ys []int }

// newBrokenLineGraph picks the dots: each one is at most 3 up or down from
// the last, and all stay between −6 and 6.
func newBrokenLineGraph(r *rand.Rand) brokenLineGraph {
	var g brokenLineGraph
	y := randInt(r, -4, 4)
	for x := -6; x <= 6; x += 2 {
		g.xs = append(g.xs, x)
		g.ys = append(g.ys, y)
		y = max(-6, min(6, y+randInt(r, -3, 3)))
	}
	return g
}

// plane draws the graph, with every dot marked.
func (g brokenLineGraph) plane() *figures.Plane {
	plane := figures.NewPlane(-7, 7, -7, 7)
	plane.TickEvery = 1 // label every grid line so values can be read exactly
	for i := 1; i < len(g.xs); i++ {
		plane.Segment(float64(g.xs[i-1]), float64(g.ys[i-1]), float64(g.xs[i]), float64(g.ys[i]), figures.PenMain)
	}
	for i := range g.xs {
		plane.Point(float64(g.xs[i]), float64(g.ys[i]), "", "")
	}
	return plane
}

// emptySideOfDot picks a corner beside dot number index for its label where
// neither line piece touching the dot runs, preferring corners towards the
// middle of the graph so the label stays inside it.
func (g brokenLineGraph) emptySideOfDot(index int) string {
	leftY, rightY := g.ys[index], g.ys[index]
	if index > 0 {
		leftY = g.ys[index-1]
	}
	if index < len(g.ys)-1 {
		rightY = g.ys[index+1]
	}
	v := g.ys[index]
	free := map[string]bool{"ne": rightY <= v, "nw": leftY <= v, "se": rightY >= v, "sw": leftY >= v}
	order := []string{"ne", "nw", "se", "sw"}
	if g.xs[index] > 0 {
		order = []string{"nw", "ne", "sw", "se"}
	}
	if v > 4 {
		order = append(order[2:], order[:2]...) // near the top: try below first
	}
	for _, side := range order {
		if free[side] {
			return side
		}
	}
	return order[0]
}

// readValueFigure draws the graph with dashed guides from x = k on the x-axis
// up (or down) to the graph and across to the y-axis.
func (g brokenLineGraph) readValueFigure(index int) string {
	k, v := g.xs[index], g.ys[index]
	plane := g.plane()
	plane.Segment(float64(k), 0, float64(k), float64(v), figures.PenRise)
	plane.Segment(float64(k), float64(v), 0, float64(v), figures.PenRun)
	plane.Point(float64(k), float64(v), figurePointText(k, v), g.emptySideOfDot(index))
	return figures.Figure(plane.SVG("reading f("+mathfmt.NumHTML(k)+") from the graph"),
		"Green: from "+mathfmt.NumHTML(k)+" on the x-axis to the graph. Orange: across to the y-axis, where the height is "+mathfmt.NumHTML(v)+".")
}

// inverseWindowSize returns a symmetric window −m … m that shows every given
// coordinate with room to spare, and always at least −6 … 6.
func inverseWindowSize(coords ...float64) float64 {
	m := 6.0
	for _, c := range coords {
		m = math.Max(m, math.Abs(c)+2)
	}
	return math.Ceil(m)
}

// domainFigure graphs the function from GenDomain's variant (0 to 4, with
// its number a) and highlights its domain on the x-axis in green.
func domainFigure(variant, a int) string {
	fa := float64(a)
	left, right := math.Min(fa, 0)-5, math.Max(fa, 0)+5
	if variant == 4 {
		left, right = -math.Abs(fa)-4, math.Abs(fa)+4
	}
	var plane *figures.Plane
	switch variant {
	case 0:
		plane = figures.NewPlane(left, right, -2, 5)
		plane.CurveOn(func(x float64) float64 { return math.Sqrt(x - fa) }, fa, right, figures.PenMain)
		plane.AxisInterval(fa, math.Inf(1), true, false)
		plane.Point(fa, 0, "starts at x = "+mathfmt.NumHTML(a), "nw")
	case 1:
		plane = figures.NewPlane(left, right, -2, 5)
		plane.CurveOn(func(x float64) float64 { return math.Sqrt(fa - x) }, left, fa, figures.PenMain)
		plane.AxisInterval(math.Inf(-1), fa, false, true)
		plane.Point(fa, 0, "ends at x = "+mathfmt.NumHTML(a), "ne")
	case 2:
		plane = figures.NewPlane(left, right, -5, 5)
		plane.VerticalLine(fa, figures.PenGuide)
		plane.Curve(func(x float64) float64 { return 1 / (x - fa) }, figures.PenMain)
	case 3:
		plane = figures.NewPlane(left, right, -2, 5)
		plane.VerticalLine(fa, figures.PenGuide)
		plane.CurveOn(func(x float64) float64 { return 1 / math.Sqrt(x-fa) }, fa, right, figures.PenMain)
	default:
		edge := math.Abs(fa)
		plane = figures.NewPlane(left, right, -5, 5)
		f := func(x float64) float64 { return (x + 1) / (x*x - fa*fa) }
		if edge == 1 {
			// (x + 1) cancels: x = −1 is a hole in the graph, not a wall
			plane.VerticalLine(1, figures.PenGuide)
			plane.Curve(f, figures.PenMain)
			plane.OpenPoint(-1, -0.5, "hole", "sw")
		} else {
			plane.VerticalLine(-edge, figures.PenGuide).VerticalLine(edge, figures.PenGuide)
			plane.Curve(f, figures.PenMain)
		}
	}
	if variant < 2 {
		return figures.Figure(plane.SVG("graph of f with its domain"), "The graph of f. The green part of the x-axis is the domain: the inputs where the graph exists.")
	}
	// these graphs hug the x-axis far out, so the domain goes on its own number line
	line := figures.NewNumberLine(int(left), int(right))
	switch variant {
	case 2:
		line.Shade(math.Inf(-1), fa, false, false).Shade(fa, math.Inf(1), false, false)
	case 3:
		line.Shade(fa, math.Inf(1), false, false)
	default:
		edge := math.Abs(fa)
		line.Shade(math.Inf(-1), -edge, false, false).Shade(-edge, edge, false, false).Shade(edge, math.Inf(1), false, false)
	}
	return figures.Row(
		figures.Figure(plane.SVG("graph of f"), "The graph of f. A dashed line marks an input that is left out: the graph never touches it."),
		figures.Figure(line.SVG("the domain"), "The domain in green: every input where the graph exists. A hollow dot means that number is left out."))
}

// inverseFigure graphs f (blue) and its inverse (orange), mirror images across
// the dashed line y = x, with the point (x, y) on f and its mirror (y, x).
func inverseFigure(f, inverse func(float64) float64, x, y int) string {
	m := inverseWindowSize(float64(x), float64(y))
	plane := figures.NewPlane(-m, m, -m, m)
	plane.Line(1, 0, figures.PenGuide)
	plane.Curve(f, figures.PenMain)
	plane.Curve(inverse, figures.PenSecond)
	caption := "Blue: f. Orange: f⁻¹. They are mirror images across the dashed line y = x"
	if x == y {
		// the point is on the mirror line itself, so it is on both graphs
		plane.Point(float64(x), float64(y), figurePointText(x, y), "se")
		return figures.Figure(plane.SVG("f and its inverse"), caption+". "+figurePointText(x, y)+" sits on the mirror line, so it is on both graphs.")
	}
	plane.Segment(float64(x), float64(y), float64(y), float64(x), figures.PenGuide)
	abovePos, belowPos := "nw", "se"
	if y < x {
		abovePos, belowPos = belowPos, abovePos
	}
	plane.Point(float64(x), float64(y), figurePointText(x, y), abovePos)
	plane.Point(float64(y), float64(x), figurePointText(y, x), belowPos)
	return figures.Figure(plane.SVG("f and its inverse"), caption+", so "+figurePointText(x, y)+" on f becomes "+figurePointText(y, x)+" on f⁻¹.")
}

// shiftFigure draws the parent graph (dashed) and the shifted graph g, with
// arrows moving the key point from (0, 0) across h and then up or down k.
// keyPointLabelSide says where the key point's label goes, clear of the curve.
func shiftFigure(parent func(float64) float64, h, k int, hDir, vDir, keyPointLabelSide string) string {
	plane := figures.NewPlane(-8, 8, -8, 8)
	fh, fk := float64(h), float64(k)
	plane.Curve(parent, figures.PenParent)
	plane.Curve(func(x float64) float64 { return parent(x-fh) + fk }, figures.PenMain)
	plane.Arrow(0, 0, fh, 0, figures.PenRun)
	plane.Arrow(fh, 0, fh, fk, figures.PenRise)
	plane.Point(0, 0, "", "")
	plane.Point(fh, fk, figurePointText(h, k), keyPointLabelSide)
	return figures.Figure(plane.SVG("parent graph and shifted graph"), fmt.Sprintf(
		"Dashed: f. Solid: g. The key point moves from (0, 0) %s %d (orange), then %s %d (green), to %s.",
		hDir, mathfmt.AbsInt(h), vDir, mathfmt.AbsInt(k), figurePointText(h, k)))
}

// growthFigure graphs a growth or decay model over the years 0 to t, with the
// asked point (t, value) marked. money adds a $ to the amounts.
func growthFigure(model func(float64) float64, t int, start, value float64, money bool, what string) string {
	top := math.Max(start, value) * 1.15
	chart := figures.NewChart(0, float64(t)+1, 0, top, "years", what)
	amount := mathfmt.FormatFloat(value, 0)
	if money {
		chart.YPrefix = "$"
		amount = "$" + mathfmt.Money(value)
	}
	chart.Curve(model, figures.PenMain)
	pos := "nw"
	if value < start {
		pos = "sw"
	}
	chart.PointWithGuides(float64(t), value, "after "+strconv.Itoa(t)+" years: "+amount, pos)
	shape := "The curve bends upward: each year adds more than the year before, because the interest earns interest."
	if value < start {
		shape = "The curve drops fastest at first and then flattens: each year loses the same percent of a smaller amount."
	}
	return figures.Figure(chart.SVG("exponential model"), shape)
}

// powerMeetsLineFigure shows the solution of b^x = n as the place where the
// curve y = b^x crosses the flat line y = n.
func powerMeetsLineFigure(b, n int, solution float64) string {
	right := math.Floor(solution) + 2
	chart := figures.NewChart(0, right, 0, float64(n)*1.3, "x", "y")
	chart.HorizontalLine(float64(n), figures.PenSecond)
	chart.Curve(func(x float64) float64 { return math.Pow(float64(b), x) }, figures.PenMain)
	chart.PointWithGuides(solution, float64(n), "x ≈ "+mathfmt.FormatFloat(solution, 2), "nw")
	return figures.Figure(chart.SVG("where the curve meets the line"), fmt.Sprintf(
		"Blue: y = %d<sup>x</sup>. Orange: y = %d. They cross above x ≈ %s, the solution.", b, n, mathfmt.FormatFloat(solution, 2)))
}

// angleBothUnitsFigure draws an angle in standard position with a short
// label (the units the problem gave), and names it in both units below.
func angleBothUnitsFigure(degrees int, label string) string {
	drawn := float64(degrees)
	if degrees == 360 {
		drawn = 359.5 // a full turn: stop just short so the arc still shows
	}
	return figures.Figure(figures.AngleDiagram{Degrees: drawn, Label: label, Circle: true}.SVG(),
		strconv.Itoa(degrees)+"° = "+figures.RadiansLabel(degrees)+" radians. The angle starts on the positive x-axis and turns counterclockwise; half a turn would be 180° = π.")
}

// unitCircleAngleFigure shows a special angle on the unit circle with its
// point's exact coordinates. withReference also explains the triangle whose
// corner at the center is the reference angle.
func unitCircleAngleFigure(degrees int, withReference bool) string {
	d := degrees
	circle := figures.UnitCircle{Angles: []int{d}, LabelCoords: true, Highlight: &d, AngleName: strconv.Itoa(d) + "°"}.SVG()
	caption := strconv.Itoa(d) + "° points to " + figures.ExactCoords(d) + " on the unit circle: cos is the x-coordinate, sin is the y-coordinate."
	if withReference {
		ref := d % 180
		if ref > 90 {
			ref = 180 - ref
		}
		caption += " The dashed drop to the x-axis makes a right triangle; its corner at the center is the reference angle, " + strconv.Itoa(ref) + "°."
	}
	return figures.Figure(circle, caption)
}

// quadrantFigure shows the angle's point (cos θ, sin θ) on the unit circle,
// with the legs of its triangle labelled by their values, beside the sign
// chart with its quadrant shaded.
func quadrantFigure(quadrant int, sinValue, cosValue mathfmt.Frac) string {
	x, y := cosValue.Float(), sinValue.Float()
	plane := figures.NewPlane(-1.5, 1.5, -1.5, 1.5)
	plane.Curve(func(t float64) float64 { return math.Sqrt(1 - t*t) }, figures.PenParent)
	plane.Curve(func(t float64) float64 { return -math.Sqrt(1 - t*t) }, figures.PenParent)
	plane.Segment(0, 0, x, 0, figures.PenRun).Segment(x, 0, x, y, figures.PenRise).Segment(0, 0, x, y, figures.PenMain)
	cosSide, sinSide, pointSide := "s", "e", "n"
	if y < 0 {
		cosSide, pointSide = "n", "s"
	}
	if x < 0 {
		sinSide = "w"
	}
	plane.Label(x/2, 0, "cos θ = "+strings.Replace(mathfmt.FractionText(cosValue), "-", "−", 1), cosSide)
	plane.Label(x, y/2, "sin θ = "+strings.Replace(mathfmt.FractionText(sinValue), "-", "−", 1), sinSide)
	plane.Point(x, y, "(cos θ, sin θ)", pointSide)
	names := []string{"", "I", "II", "III", "IV"}
	leftRight, cosSign := "right of the y-axis", "positive"
	if x < 0 {
		leftRight, cosSign = "left of the y-axis", "negative"
	}
	aboveBelow, sinSign := "above the x-axis", "positive"
	if y < 0 {
		aboveBelow, sinSign = "below the x-axis", "negative"
	}
	return figures.Row(
		figures.Figure(plane.SVG("the angle's point on the unit circle"),
			"In Quadrant "+names[quadrant]+" the point is "+leftRight+", so cos θ is "+cosSign+", and "+aboveBelow+", so sin θ is "+sinSign+"."),
		figures.Figure(figures.QuadrantSigns(quadrant), "Signs of cos θ (the x-coordinate) and sin θ (the y-coordinate) in each quadrant."))
}
