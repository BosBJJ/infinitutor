package problems

// Problem generators for arithmetic, exponents & radicals, and equations.
//
// Worked-solution steps are written for beginners: each says what is being
// done and why, shows the arithmetic, and marks jargon with glossary.Term so it
// can be tapped for a definition.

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

func randInt(r *rand.Rand, lo, hi int) int { return lo + r.IntN(hi-lo+1) }

func randNonZero(r *rand.Rand, lo, hi int) int {
	for {
		if x := randInt(r, lo, hi); x != 0 {
			return x
		}
	}
}

// randAbsAtLeast2 returns a value with |value| >= 2.
func randAbsAtLeast2(r *rand.Rand, lo, hi int) int {
	for {
		if x := randInt(r, lo, hi); mathfmt.AbsInt(x) >= 2 {
			return x
		}
	}
}

func pickOne[T any](r *rand.Rand, xs ...T) T { return xs[r.IntN(len(xs))] }

func randSign(r *rand.Rand) int {
	if r.IntN(2) == 0 {
		return -1
	}
	return 1
}

// fractionAnswer fills in the common fields for a numeric (fraction) answer.
func fractionAnswer(p Problem, f mathfmt.Frac, simplest bool) Problem {
	p.Kind = KindNumber
	p.Ans.Value = f.Float()
	p.Ans.Simplest = simplest
	p.Canonical = mathfmt.FractionText(f)
	p.Display = mathfmt.FractionHTML(f)
	return p
}

func integerAnswer(p Problem, n int) Problem { return fractionAnswer(p, mathfmt.IntFrac(n), false) }

func decimalAnswer(p Problem, x float64, decimals int, tol float64) Problem {
	p.Kind = KindNumber
	p.Ans.Value = x
	p.Ans.Tol = tol
	p.Canonical = mathfmt.FormatFloat(x, decimals)
	p.Display = p.Canonical
	return p
}

// ---------- step-writing helpers ----------

// signWord says whether a nonzero number is positive or negative.
func signWord(n int) string {
	if n < 0 {
		return "negative"
	}
	return "positive"
}

// repeatHTML writes s n times joined by sep, e.g. "3 × 3 × 3".
func repeatHTML(s string, n int, sep string) string {
	parts := make([]string, n)
	for i := range parts {
		parts[i] = s
	}
	return strings.Join(parts, sep)
}

// simplifyStep explains reducing an (unreduced) fraction n/d, d > 0.
func simplifyStep(n, d int) string {
	res := mathfmt.NewFrac(n, d)
	if n == 0 {
		return "Simplify: 0 divided by any number is 0, so the answer is " + mathfmt.MathHTML("0") + "."
	}
	g := mathfmt.GCD(n, d)
	if g <= 1 {
		return "Check whether it simplifies: " + mathfmt.MathHTML(strconv.Itoa(mathfmt.AbsInt(n))) + " and " + mathfmt.MathHTML(strconv.Itoa(d)) +
			" share no factor except 1, so " + mathfmt.MathHTML(mathfmt.FractionHTML(mathfmt.Frac{N: n, D: d})) + " is already in " + glossary.Term("lowest_terms") + "."
	}
	return "Simplify: the " + glossary.Term("gcf") + " of " + mathfmt.MathHTML(strconv.Itoa(mathfmt.AbsInt(n))) + " and " + mathfmt.MathHTML(strconv.Itoa(d)) +
		" is " + mathfmt.MathHTML(strconv.Itoa(g)) + ". Divide the top and the bottom by " + mathfmt.MathHTML(strconv.Itoa(g)) + ": " +
		mathfmt.MathHTML(mathfmt.FractionHTML(mathfmt.Frac{N: n, D: d})+" = "+mathfmt.FractionHTML(res))
}

// stepFigure puts a captioned figure on its own line under a worked step.
func stepFigure(svg, caption string) string { return figures.Row(figures.Figure(svg, caption)) }

// figureLabel writes a fraction for a figure label, such as "−7/3", using a
// true minus sign.
func figureLabel(f mathfmt.Frac) string {
	return strings.Replace(mathfmt.FractionText(f), "-", "−", 1)
}

// minusText writes an integer as plain text with a true minus sign, for captions.
func minusText(n int) string { return figureLabel(mathfmt.IntFrac(n)) }

// signedStepLabel writes a move along the number line, such as "+5" or "−3".
func signedStepLabel(n int) string {
	if n < 0 {
		return "−" + strconv.Itoa(-n)
	}
	return "+" + strconv.Itoa(n)
}

// numberLineAround makes a number line that shows every value in vs with at
// least one spare step on each side, and at least minSpan steps wide.
func numberLineAround(minSpan int, vs ...float64) *figures.NumberLine {
	lo, hi := vs[0], vs[0]
	for _, v := range vs {
		lo, hi = math.Min(lo, v), math.Max(hi, v)
	}
	low, high := int(math.Floor(lo))-1, int(math.Ceil(hi))+1
	for high-low < minSpan {
		if (high-low)%2 == 0 {
			high++
		} else {
			low--
		}
	}
	return figures.NewNumberLine(low, high)
}

// integerJumpFigure shows start + step on a number line: a jump from start
// that lands on start + step.
func integerJumpFigure(start, step int, caption string) string {
	end := start + step
	line := numberLineAround(10, float64(start), float64(end))
	pen := figures.PenMain
	if step < 0 {
		pen = figures.PenSecond
	}
	line.Jump(float64(start), float64(end), signedStepLabel(step), pen).Dot(float64(start), true, "").Dot(float64(end), true, "")
	return stepFigure(line.SVG("number line"), caption)
}

// sameAmountBarsFigure shows two equal fractions as bars of the same length.
func sameAmountBarsFigure(n, d, simpleN, simpleD int, caption string) string {
	return stepFigure(figures.FractionBars(
		figures.Bar{Parts: d, Shaded: n, Label: strconv.Itoa(n) + "/" + strconv.Itoa(d)},
		figures.Bar{Parts: simpleD, Shaded: simpleN, Label: strconv.Itoa(simpleN) + "/" + strconv.Itoa(simpleD), Pen: figures.PenSecond},
	), caption)
}

// ================= Arithmetic & Fractions =================

func GenIntOps(r *rand.Rand) Problem {
	a := randNonZero(r, -20, 20)
	b := randNonZero(r, -12, 12)
	var p Problem
	switch r.IntN(4) {
	case 0:
		res := a + b
		p.Prompt = "Compute: " + mathfmt.MathHTML(mathfmt.NumHTML(a)+" + "+mathfmt.NumInParensHTML(b))
		if b < 0 {
			p.Steps = []string{
				"Adding a " + glossary.Term("negative", "negative number") + " is the same as subtracting its size: " +
					mathfmt.MathHTML(mathfmt.NumHTML(a)+" + "+mathfmt.NumInParensHTML(b)+" = "+mathfmt.NumHTML(a)+" − "+mathfmt.NumHTML(-b)) + ".",
				"Picture a number line: start at " + mathfmt.MathHTML(mathfmt.NumHTML(a)) + " and move " + mathfmt.MathHTML(mathfmt.NumHTML(-b)) + " steps to the left." +
					integerJumpFigure(a, b, "Start at "+minusText(a)+" and jump "+strconv.Itoa(-b)+" to the left."),
				"You land on " + mathfmt.MathHTML(mathfmt.NumHTML(res)) + ", so " + mathfmt.MathHTML(mathfmt.NumHTML(a)+" − "+mathfmt.NumHTML(-b)+" = "+mathfmt.NumHTML(res)) + ".",
			}
		} else {
			p.Steps = []string{
				"Adding a positive number moves you to the right on a number line.",
				"Start at " + mathfmt.MathHTML(mathfmt.NumHTML(a)) + " and move " + mathfmt.MathHTML(mathfmt.NumHTML(b)) + " steps to the right." +
					integerJumpFigure(a, b, "Start at "+minusText(a)+" and jump "+strconv.Itoa(b)+" to the right."),
				"You land on " + mathfmt.MathHTML(mathfmt.NumHTML(res)) + ", so " + mathfmt.MathHTML(mathfmt.NumHTML(a)+" + "+mathfmt.NumHTML(b)+" = "+mathfmt.NumHTML(res)) + ".",
			}
		}
		return integerAnswer(p, res)
	case 1:
		res := a - b
		p.Prompt = "Compute: " + mathfmt.MathHTML(mathfmt.NumHTML(a)+" − "+mathfmt.NumInParensHTML(b))
		dir := "right"
		if -b < 0 {
			dir = "left"
		}
		p.Steps = []string{
			"Subtracting a number is the same as adding its " + glossary.Term("opposite") + ". The opposite of " +
				mathfmt.MathHTML(mathfmt.NumHTML(b)) + " is " + mathfmt.MathHTML(mathfmt.NumHTML(-b)) + ".",
			"Rewrite as an addition: " + mathfmt.MathHTML(mathfmt.NumHTML(a)+" − "+mathfmt.NumInParensHTML(b)+" = "+mathfmt.NumHTML(a)+" + "+mathfmt.NumInParensHTML(-b)),
			"Start at " + mathfmt.MathHTML(mathfmt.NumHTML(a)) + " on a number line and move " + mathfmt.MathHTML(strconv.Itoa(mathfmt.AbsInt(b))) +
				" steps to the " + dir + ": " + mathfmt.MathHTML(mathfmt.NumHTML(a)+" + "+mathfmt.NumInParensHTML(-b)+" = "+mathfmt.NumHTML(res)) +
				integerJumpFigure(a, -b, "Subtracting "+minusText(b)+" is the same move as adding "+minusText(-b)+": "+strconv.Itoa(mathfmt.AbsInt(b))+" steps to the "+dir+"."),
		}
		return integerAnswer(p, res)
	case 2:
		a = randNonZero(r, -12, 12)
		res := a * b
		p.Prompt = "Compute: " + mathfmt.MathHTML(mathfmt.NumInParensHTML(a)+" × "+mathfmt.NumInParensHTML(b))
		rule := "The signs are the same, so the " + glossary.Term("product") + " is positive."
		if (a < 0) != (b < 0) {
			rule = "The signs are different, so the " + glossary.Term("product") + " is negative."
		}
		p.Steps = []string{
			"First ignore the signs and multiply the sizes: " + mathfmt.MathHTML(fmt.Sprintf("%d × %d = %d", mathfmt.AbsInt(a), mathfmt.AbsInt(b), mathfmt.AbsInt(res))) + ".",
			"Now decide the sign: " + mathfmt.MathHTML(mathfmt.NumHTML(a)) + " is " + signWord(a) + " and " + mathfmt.MathHTML(mathfmt.NumHTML(b)) + " is " + signWord(b) + ". " + rule,
			"So the answer is " + mathfmt.MathHTML(mathfmt.NumHTML(res)) + ".",
		}
		return integerAnswer(p, res)
	default:
		q := randNonZero(r, -12, 12)
		a = q * b
		p.Prompt = "Compute: " + mathfmt.MathHTML(mathfmt.NumInParensHTML(a)+" ÷ "+mathfmt.NumInParensHTML(b))
		rule := "The signs are the same, so the " + glossary.Term("quotient") + " is positive."
		if (a < 0) != (b < 0) {
			rule = "The signs are different, so the " + glossary.Term("quotient") + " is negative."
		}
		p.Steps = []string{
			"First ignore the signs and divide the sizes: " + mathfmt.MathHTML(fmt.Sprintf("%d ÷ %d = %d", mathfmt.AbsInt(a), mathfmt.AbsInt(b), mathfmt.AbsInt(q))) + ".",
			"Now decide the sign: " + mathfmt.MathHTML(mathfmt.NumHTML(a)) + " is " + signWord(a) + " and " + mathfmt.MathHTML(mathfmt.NumHTML(b)) + " is " + signWord(b) + ". " + rule,
			"So the answer is " + mathfmt.MathHTML(mathfmt.NumHTML(q)) + ".",
			"Check: division is multiplication in reverse, and " + mathfmt.MathHTML(mathfmt.NumInParensHTML(q)+" × "+mathfmt.NumInParensHTML(b)+" = "+mathfmt.NumHTML(a)) + " ✓",
		}
		return integerAnswer(p, q)
	}
}

func GenOrderOps(r *rand.Rand) Problem {
	var p Problem
	if r.IntN(2) == 0 {
		a, b := randInt(r, -10, 20), randInt(r, 2, 5)
		c, d := randInt(r, -5, 6), randInt(r, -5, 6)
		for c == d {
			d = randInt(r, -5, 6)
		}
		in := c - d
		sq := in * in
		prod := b * sq
		res := a - prod
		p.Prompt = "Evaluate: " + mathfmt.MathHTML(mathfmt.NumHTML(a)+" − "+mathfmt.NumHTML(b)+"("+mathfmt.NumHTML(c)+" − "+mathfmt.NumInParensHTML(d)+")"+mathfmt.SuperscriptHTML("2"))
		paren := "Parentheses first. Work out the inside: " + mathfmt.MathHTML(mathfmt.NumHTML(c)+" − "+mathfmt.NumInParensHTML(d)+" = "+mathfmt.NumHTML(in))
		if d < 0 {
			paren += " (subtracting a negative is the same as adding)."
		}
		expo := "Exponent next. The little 2 means multiply the number by itself: " +
			mathfmt.MathHTML(mathfmt.NumInParensHTML(in)+mathfmt.SuperscriptHTML("2")+" = "+mathfmt.NumInParensHTML(in)+" × "+mathfmt.NumInParensHTML(in)+" = "+mathfmt.NumHTML(sq))
		if in < 0 {
			expo += " (a negative times a negative is positive)."
		}
		p.Steps = []string{
			"Follow the " + glossary.Term("order_of_operations") + ": parentheses, then exponents, then multiplication and division, then addition and subtraction.",
			paren,
			expo,
			"Multiply next. A number written right next to parentheses means multiply: " + mathfmt.MathHTML(mathfmt.NumHTML(b)+" · "+mathfmt.NumHTML(sq)+" = "+mathfmt.NumHTML(prod)),
			"Subtract last: " + mathfmt.MathHTML(mathfmt.NumHTML(a)+" − "+mathfmt.NumHTML(prod)+" = "+mathfmt.NumHTML(res)),
		}
		return integerAnswer(p, res)
	}
	c, k := randNonZero(r, -6, 6), randNonZero(r, -6, 6)
	a := randInt(r, -15, 15)
	b := c*k - a
	d, e := randNonZero(r, -6, 6), randNonZero(r, -6, 6)
	res := k + d*e
	p.Prompt = "Evaluate: " + mathfmt.MathHTML("("+mathfmt.NumHTML(a)+" + "+mathfmt.NumInParensHTML(b)+") ÷ "+mathfmt.NumInParensHTML(c)+" + "+mathfmt.NumInParensHTML(d)+" · "+mathfmt.NumInParensHTML(e))
	p.Steps = []string{
		"Follow the " + glossary.Term("order_of_operations") + ": parentheses, then exponents, then multiplication and division, then addition and subtraction.",
		"Parentheses first: " + mathfmt.MathHTML(mathfmt.NumHTML(a)+" + "+mathfmt.NumInParensHTML(b)+" = "+mathfmt.NumHTML(a+b)),
		"Division and multiplication come before addition. Divide: " + mathfmt.MathHTML(mathfmt.NumHTML(a+b)+" ÷ "+mathfmt.NumInParensHTML(c)+" = "+mathfmt.NumHTML(k)) +
			". Multiply: " + mathfmt.MathHTML(mathfmt.NumInParensHTML(d)+" · "+mathfmt.NumInParensHTML(e)+" = "+mathfmt.NumHTML(d*e)) + ".",
		"Addition comes last: " + mathfmt.MathHTML(mathfmt.NumHTML(k)+" + "+mathfmt.NumInParensHTML(d*e)+" = "+mathfmt.NumHTML(res)),
	}
	return integerAnswer(p, res)
}

func GenFracSimplify(r *rand.Rand) Problem {
	var pp, q int
	for {
		q = randInt(r, 2, 12)
		pp = randInt(r, 1, 15)
		if pp != q && mathfmt.GCD(pp, q) == 1 {
			break
		}
	}
	k := randInt(r, 2, 9)
	n, d := k*pp, k*q
	ns, ds, ks := strconv.Itoa(n), strconv.Itoa(d), strconv.Itoa(k)
	var p Problem
	p.Prompt = "Write " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(ns, ds)) + " in lowest terms."
	p.Steps = []string{
		"A fraction is in " + glossary.Term("lowest_terms") + " when no number except 1 divides evenly into both the top and the bottom. So look for the biggest number that does.",
		"The " + glossary.Term("gcf") + " of " + mathfmt.MathHTML(ns) + " and " + mathfmt.MathHTML(ds) + " is " + mathfmt.MathHTML(ks) + ": " +
			mathfmt.MathHTML(ns+" = "+ks+" × "+strconv.Itoa(pp)) + " and " + mathfmt.MathHTML(ds+" = "+ks+" × "+strconv.Itoa(q)) +
			", and " + mathfmt.MathHTML(strconv.Itoa(pp)) + " and " + mathfmt.MathHTML(strconv.Itoa(q)) + " share no factor except 1.",
		"Divide the top and the bottom by " + mathfmt.MathHTML(ks) + ". This doesn't change the fraction's value, because it is the same as dividing by " +
			mathfmt.MathHTML(mathfmt.StackedFractionHTML(ks, ks)+" = 1") + ": " +
			mathfmt.MathHTML(mathfmt.StackedFractionHTML(ns+" ÷ "+ks, ds+" ÷ "+ks)+" = "+mathfmt.FractionHTML(mathfmt.NewFrac(pp, q))),
	}
	if pp < q && d <= 24 {
		last := len(p.Steps) - 1
		p.Steps[last] += sameAmountBarsFigure(n, d, pp, q, "Same length bars: "+ns+"/"+ds+" and "+strconv.Itoa(pp)+"/"+strconv.Itoa(q)+" cover the same amount. The pieces are just bigger.")
	}
	return fractionAnswer(p, mathfmt.NewFrac(pp, q), true)
}

func GenFracAddSub(r *rand.Rand) Problem {
	b, d := randInt(r, 2, 12), randInt(r, 2, 12)
	a, c := randInt(r, 1, 11), randInt(r, 1, 11)
	sub := r.IntN(2) == 0
	x, y := mathfmt.NewFrac(a, b), mathfmt.NewFrac(c, d)
	L := mathfmt.LCM(b, d)
	n1, n2 := a*(L/b), c*(L/d)
	var res mathfmt.Frac
	op, nsum, verb := " + ", n1+n2, "Add"
	if sub {
		res = x.Sub(y)
		op, nsum, verb = " − ", n1-n2, "Subtract"
	} else {
		res = x.Add(y)
	}
	as, bs, cs, dsS, Ls := strconv.Itoa(a), strconv.Itoa(b), strconv.Itoa(c), strconv.Itoa(d), strconv.Itoa(L)
	var p Problem
	p.Prompt = "Compute and write in lowest terms: " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(as, bs)+op+mathfmt.StackedFractionHTML(cs, dsS))
	if b == d {
		p.Steps = []string{
			"Fractions can be added or subtracted only when their " + glossary.Term("denominator", "denominators") +
				" (bottom numbers) match, because then the pieces are the same size. Here both are already " + mathfmt.MathHTML(bs) + ".",
		}
	} else {
		big, small := max(b, d), min(b, d)
		var mults []string
		for m := big; m <= L; m += big {
			mults = append(mults, strconv.Itoa(m))
		}
		m1, m2 := strconv.Itoa(L/b), strconv.Itoa(L/d)
		p.Steps = []string{
			"Fractions can be added or subtracted only when their " + glossary.Term("denominator", "denominators") +
				" (bottom numbers) match, because then the pieces are the same size. Here they are " + mathfmt.MathHTML(bs) + " and " + mathfmt.MathHTML(dsS) + ", so first make them match.",
			"Find the " + glossary.Term("lcd") + ": count up by the bigger denominator, " + mathfmt.MathHTML(strconv.Itoa(big)) + ": " +
				mathfmt.MathHTML(strings.Join(mults, ", ")) + ". The first of these that " + mathfmt.MathHTML(strconv.Itoa(small)) + " also divides into is " + mathfmt.MathHTML(Ls) + ".",
			"Rewrite each fraction with denominator " + mathfmt.MathHTML(Ls) + " by multiplying its top and bottom by the same number (that keeps its value): " +
				mathfmt.MathHTML(mathfmt.StackedFractionHTML(as+" × "+m1, bs+" × "+m1)+" = "+mathfmt.StackedFractionHTML(strconv.Itoa(n1), Ls)) + " and " +
				mathfmt.MathHTML(mathfmt.StackedFractionHTML(cs+" × "+m2, dsS+" × "+m2)+" = "+mathfmt.StackedFractionHTML(strconv.Itoa(n2), Ls)) + ".",
		}
		if a < b && c < d && L <= 24 {
			last := len(p.Steps) - 1
			p.Steps[last] += stepFigure(figures.FractionBars(
				figures.Bar{Parts: b, Shaded: a, Label: as + "/" + bs},
				figures.Bar{Parts: L, Shaded: n1, Label: strconv.Itoa(n1) + "/" + Ls},
				figures.Bar{Parts: d, Shaded: c, Label: cs + "/" + dsS, Pen: figures.PenSecond},
				figures.Bar{Parts: L, Shaded: n2, Label: strconv.Itoa(n2) + "/" + Ls, Pen: figures.PenSecond},
			), "Cutting every piece into smaller, equal pieces doesn't change how much is shaded. Now both fractions count pieces of the same size.")
		}
	}
	p.Steps = append(p.Steps,
		verb+" the "+glossary.Term("numerator", "numerators")+" (top numbers) and keep the denominator: "+
			mathfmt.MathHTML(mathfmt.StackedFractionHTML(strconv.Itoa(n1)+op+strconv.Itoa(n2), Ls)+" = "+mathfmt.FractionHTML(mathfmt.Frac{N: nsum, D: L})),
		simplifyStep(nsum, L),
	)
	return fractionAnswer(p, res, true)
}

func GenFracMulDiv(r *rand.Rand) Problem {
	a, b := randNonZero(r, -9, 9), randInt(r, 2, 10)
	c, d := randInt(r, 1, 9), randInt(r, 2, 10)
	x, y := mathfmt.NewFrac(a, b), mathfmt.NewFrac(c, d)
	fa := mathfmt.FractionHTML(mathfmt.Frac{N: a, D: b})
	fc := mathfmt.StackedFractionHTML(strconv.Itoa(c), strconv.Itoa(d))
	var p Problem
	if r.IntN(2) == 0 {
		res := x.Mul(y)
		p.Prompt = "Compute and write in lowest terms: " + mathfmt.MathHTML(fa+" × "+fc)
		p.Steps = []string{
			"Multiplying fractions is the easy one: you don't need a common denominator. Multiply top × top and bottom × bottom.",
			mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.NumInParensHTML(a)+" × "+strconv.Itoa(c), strconv.Itoa(b)+" × "+strconv.Itoa(d)) + " = " + mathfmt.FractionHTML(mathfmt.Frac{N: a * c, D: b * d})),
			simplifyStep(a*c, b*d),
		}
		if a > 0 && a < b && c < d && b <= 8 && d <= 8 {
			p.Steps[1] += stepFigure(figures.FractionOfFraction(a, b, c, d, strconv.Itoa(c)+"/"+strconv.Itoa(d), strconv.Itoa(a)+"/"+strconv.Itoa(b)+" of it"),
				"Shade "+strconv.Itoa(c)+"/"+strconv.Itoa(d)+" of the square (columns), then take "+strconv.Itoa(a)+"/"+strconv.Itoa(b)+" of that (rows). "+
					strconv.Itoa(a*c)+" of the "+strconv.Itoa(b*d)+" small boxes are blue: "+strconv.Itoa(a*c)+"/"+strconv.Itoa(b*d)+".")
		}
		return fractionAnswer(p, res, true)
	}
	res := x.Div(y)
	p.Prompt = "Compute and write in lowest terms: " + mathfmt.MathHTML(fa+" ÷ "+fc)
	p.Steps = []string{
		"To divide by a fraction, multiply by its " + glossary.Term("reciprocal") + " (the fraction flipped upside down). The reciprocal of " +
			mathfmt.MathHTML(fc) + " is " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(strconv.Itoa(d), strconv.Itoa(c))) + ".",
		"So the problem becomes " + mathfmt.MathHTML(fa+" × "+mathfmt.StackedFractionHTML(strconv.Itoa(d), strconv.Itoa(c))) + ".",
		"Multiply top × top and bottom × bottom: " +
			mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.NumInParensHTML(a)+" × "+strconv.Itoa(d), strconv.Itoa(b)+" × "+strconv.Itoa(c))+" = "+mathfmt.FractionHTML(mathfmt.Frac{N: a * d, D: b * c})),
		simplifyStep(a*d, b*c),
	}
	return fractionAnswer(p, res, true)
}

func GenPercent(r *rand.Rand) Problem {
	var p Problem
	switch r.IntN(3) {
	case 0:
		pc := pickOne(r, 5, 10, 12, 15, 20, 25, 30, 40, 60, 75, 120, 150)
		n := randInt(r, 1, 20) * 20
		res := float64(pc*n) / 100
		dec := mathfmt.FormatFloat(float64(pc)/100, 4)
		sense := "less than 100%, so the answer should be smaller than " + strconv.Itoa(n)
		if pc > 100 {
			sense = "more than 100%, so the answer should be bigger than " + strconv.Itoa(n)
		}
		p.Prompt = fmt.Sprintf("What is %d%% of %d?", pc, n)
		p.Steps = []string{
			glossary.Term("percent", "Percent") + " means “out of 100”, so " + mathfmt.MathHTML(fmt.Sprintf("%d%%", pc)) + " is " +
				mathfmt.MathHTML(mathfmt.StackedFractionHTML(strconv.Itoa(pc), "100")+" = "+dec) + ".",
			"In percent problems, “of” means multiply: " + mathfmt.MathHTML(fmt.Sprintf("%s × %d = %s", dec, n, mathfmt.FormatFloat(res, 4))) + ".",
			"Sense check: " + strconv.Itoa(pc) + "% is " + sense + ". ✓",
		}
		return decimalAnswer(p, res, 4, 0)
	case 1:
		b := pickOne(r, 20, 25, 40, 50, 80, 200, 250, 400)
		pc := randInt(r, 1, 30) * 5
		a := float64(b*pc) / 100
		as := mathfmt.FormatFloat(a, 4)
		dec := mathfmt.FormatFloat(a/float64(b), 4)
		p.Prompt = fmt.Sprintf("%s is what percent of %d? (Enter just the number.)", as, b)
		p.Steps = []string{
			"Ask: what part of " + strconv.Itoa(b) + " is " + as + "? Divide the part by the whole: " +
				mathfmt.MathHTML(mathfmt.StackedFractionHTML(as, strconv.Itoa(b))+" = "+dec),
			"A " + glossary.Term("percent") + " is “out of 100”, so multiply by 100 to turn the decimal into a percent: " +
				mathfmt.MathHTML(dec+" × 100 = "+strconv.Itoa(pc)) + ", which means " + mathfmt.MathHTML(fmt.Sprintf("%d%%", pc)) + ".",
			"Check: " + mathfmt.MathHTML(fmt.Sprintf("%d%%", pc)) + " of " + strconv.Itoa(b) + " is " + mathfmt.MathHTML(dec+" × "+strconv.Itoa(b)+" = "+as) + " ✓",
		}
		return decimalAnswer(p, float64(pc), 4, 0)
	default:
		x := randInt(r, 20, 200)
		pc := pickOne(r, 10, 15, 20, 25, 30, 40, 50)
		res := float64(x) * float64(100-pc) / 100
		disc := mathfmt.Money(float64(x*pc) / 100)
		p.Prompt = fmt.Sprintf("A jacket costs $%d. It is on sale for %d%% off. What is the sale price in dollars?", x, pc)
		p.Steps = []string{
			fmt.Sprintf("First find the discount: %d%% of $%d. Write %d%% as the decimal %s, then multiply: %s.",
				pc, x, pc, mathfmt.FormatFloat(float64(pc)/100, 2), mathfmt.MathHTML(fmt.Sprintf("%s × %d = %s", mathfmt.FormatFloat(float64(pc)/100, 2), x, disc))),
			fmt.Sprintf("The sale takes that amount off the price, so subtract: $%d − $%s = $%s.", x, disc, mathfmt.Money(res)),
			fmt.Sprintf("Shortcut: %d%% off means you still pay %d%% of the price: %s × %d = %s. Same answer ✓",
				pc, 100-pc, mathfmt.FormatFloat(float64(100-pc)/100, 2), x, mathfmt.Money(res)),
		}
		p = decimalAnswer(p, res, 2, 0.005)
		p.Canonical = mathfmt.Money(res)
		p.Display = "$" + mathfmt.Money(res)
		return p
	}
}

// ================= Exponents & Radicals =================

func monomialHTML(c int, name string, pw int) string {
	if pw == 0 {
		return mathfmt.NumHTML(c)
	}
	s := ""
	switch c {
	case 1:
	case -1:
		s = "−"
	default:
		s = mathfmt.NumHTML(c)
	}
	return s + mathfmt.VarPowerHTML(name, pw)
}

func monomialText(c int, name string, pw int) string {
	return fmt.Sprintf("%d%s^%d", c, name, pw)
}

func expressionAnswer(p Problem, expr, display string) Problem {
	p.Kind = KindExpr
	p.Ans.Expr = expr
	p.Canonical = expr
	p.Display = display
	return p
}

func GenExpRules(r *rand.Rand) Problem {
	var p Problem
	p.Hint = "Use ^ for exponents, e.g. 6x^5."
	varXHTML := mathfmt.VarHTML("x")
	switch r.IntN(3) {
	case 0:
		a, b := randInt(r, 2, 6), randNonZero(r, -5, 6)
		mm, n := randInt(r, 2, 6), randInt(r, 2, 6)
		c, e := a*b, mm+n
		p.Prompt = "Simplify: " + mathfmt.MathHTML("("+monomialHTML(a, "x", mm)+")("+monomialHTML(b, "x", n)+")")
		p.Steps = []string{
			"Everything here is multiplied, and you can multiply in any order. So put the numbers together and the " + varXHTML + "'s together.",
			"Multiply the numbers (the " + glossary.Term("coefficient", "coefficients") + "): " + mathfmt.MathHTML(mathfmt.NumHTML(a)+" · "+mathfmt.NumInParensHTML(b)+" = "+mathfmt.NumHTML(c)),
			"Now the " + varXHTML + "'s. " + mathfmt.MathHTML(mathfmt.VarPowerHTML("x", mm)) + " means " + strconv.Itoa(mm) + " " + varXHTML + "'s multiplied together, and " +
				mathfmt.MathHTML(mathfmt.VarPowerHTML("x", n)) + " means " + strconv.Itoa(n) + " more. That's " + strconv.Itoa(mm) + " + " + strconv.Itoa(n) + " = " + strconv.Itoa(e) +
				" " + varXHTML + "'s in all, so you add the " + glossary.Term("exponent", "exponents") + ": " + mathfmt.MathHTML(mathfmt.VarPowerHTML("x", mm)+" · "+mathfmt.VarPowerHTML("x", n)+" = "+mathfmt.VarPowerHTML("x", e)),
			"Put the pieces together: " + mathfmt.MathHTML(monomialHTML(c, "x", e)),
		}
		return expressionAnswer(p, monomialText(c, "x", e), monomialHTML(c, "x", e))
	case 1:
		a, mm, n := randInt(r, 2, 3), randInt(r, 2, 4), randInt(r, 2, 3)
		c, e := mathfmt.PowInt(a, n), mm*n
		inner := monomialHTML(a, "x", mm)
		p.Prompt = "Simplify: " + mathfmt.MathHTML("("+inner+")"+mathfmt.SuperscriptHTML(strconv.Itoa(n)))
		p.Steps = []string{
			"The " + glossary.Term("exponent") + " " + strconv.Itoa(n) + " outside the parentheses means multiply everything inside by itself " + strconv.Itoa(n) + " times: " +
				mathfmt.MathHTML("("+inner+")"+mathfmt.SuperscriptHTML(strconv.Itoa(n))+" = "+repeatHTML("("+inner+")", n, " · ")),
			"The number " + mathfmt.MathHTML(mathfmt.NumHTML(a)) + " gets multiplied " + strconv.Itoa(n) + " times: " +
				mathfmt.MathHTML(repeatHTML(mathfmt.NumHTML(a), n, " × ")+" = "+mathfmt.NumHTML(c)),
			mathfmt.MathHTML(mathfmt.VarPowerHTML("x", mm)) + " also appears " + strconv.Itoa(n) + " times, so its exponents add up: " +
				mathfmt.MathHTML(repeatHTML(strconv.Itoa(mm), n, " + ")+" = "+strconv.Itoa(e)) + ". (That's the same as " + strconv.Itoa(mm) + " × " + strconv.Itoa(n) + ", which is why you multiply exponents here.)",
			"Put the pieces together: " + mathfmt.MathHTML(monomialHTML(c, "x", e)),
		}
		return expressionAnswer(p, monomialText(c, "x", e), monomialHTML(c, "x", e))
	default:
		b, q := randInt(r, 2, 5), randNonZero(r, -6, 6)
		a := b * q
		mm := randInt(r, 5, 9)
		n := randInt(r, 1, mm-1)
		e := mm - n
		p.Prompt = "Simplify: " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(monomialHTML(a, "x", mm), monomialHTML(b, "x", n)))
		p.Steps = []string{
			"Divide the numbers: " + mathfmt.MathHTML(mathfmt.NumHTML(a)+" ÷ "+mathfmt.NumHTML(b)+" = "+mathfmt.NumHTML(q)),
			"Now the " + varXHTML + "'s. The top has " + strconv.Itoa(mm) + " " + varXHTML + "'s multiplied together and the bottom has " + strconv.Itoa(n) +
				". Each " + varXHTML + " on the bottom cancels one on the top (because " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(varXHTML, varXHTML)+" = 1") + ").",
			"That leaves " + strconv.Itoa(mm) + " − " + strconv.Itoa(n) + " = " + strconv.Itoa(e) + " on top, so you subtract the " +
				glossary.Term("exponent", "exponents") + ": " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.VarPowerHTML("x", mm), mathfmt.VarPowerHTML("x", n))+" = "+mathfmt.VarPowerHTML("x", e)),
			"Put the pieces together: " + mathfmt.MathHTML(monomialHTML(q, "x", e)),
		}
		return expressionAnswer(p, monomialText(q, "x", e), monomialHTML(q, "x", e))
	}
}

func GenNegExp(r *rand.Rand) Problem {
	var p Problem
	switch r.IntN(3) {
	case 0:
		a, n := randInt(r, 2, 5), randInt(r, 1, 3)
		res := mathfmt.NewFrac(1, mathfmt.PowInt(a, n))
		as, ns := mathfmt.NumHTML(a), strconv.Itoa(n)
		p.Prompt = "Evaluate: " + mathfmt.MathHTML(as+mathfmt.SuperscriptHTML("−"+ns))
		p.Steps = []string{
			"Why negative exponents mean fractions: each time the " + glossary.Term("exponent") + " goes down by 1, you divide by " + as + ": " +
				mathfmt.MathHTML(as+mathfmt.SuperscriptHTML("1")+" = "+as) + ", " + mathfmt.MathHTML(as+mathfmt.SuperscriptHTML("0")+" = 1") + ", " +
				mathfmt.MathHTML(as+mathfmt.SuperscriptHTML("−1")+" = "+mathfmt.StackedFractionHTML("1", as)) + ".",
			"So a negative exponent means “1 over” the positive power (the " + glossary.Term("reciprocal") + "): " +
				mathfmt.MathHTML(as+mathfmt.SuperscriptHTML("−"+ns)+" = "+mathfmt.StackedFractionHTML("1", as+mathfmt.SuperscriptHTML(ns))),
			"Work out the bottom: " + mathfmt.MathHTML(as+mathfmt.SuperscriptHTML(ns)+" = "+repeatHTML(as, n, " × ")+" = "+mathfmt.NumHTML(mathfmt.PowInt(a, n))) +
				". So the answer is " + mathfmt.MathHTML(mathfmt.FractionHTML(res)) + ".",
		}
		return fractionAnswer(p, res, true)
	case 1:
		var a, b int
		for {
			a, b = randInt(r, 1, 5), randInt(r, 2, 5)
			if a != b && mathfmt.GCD(a, b) == 1 {
				break
			}
		}
		n := randInt(r, 1, 2)
		res := mathfmt.NewFrac(mathfmt.PowInt(b, n), mathfmt.PowInt(a, n))
		as, bs, ns := strconv.Itoa(a), strconv.Itoa(b), strconv.Itoa(n)
		p.Prompt = "Evaluate: " + mathfmt.MathHTML("("+mathfmt.StackedFractionHTML(as, bs)+")"+mathfmt.SuperscriptHTML("−"+ns))
		p.Steps = []string{
			"A negative " + glossary.Term("exponent") + " means take the " + glossary.Term("reciprocal") + ". For a fraction, that just flips it upside down: " +
				mathfmt.MathHTML("("+mathfmt.StackedFractionHTML(as, bs)+")"+mathfmt.SuperscriptHTML("−"+ns)+" = ("+mathfmt.StackedFractionHTML(bs, as)+")"+mathfmt.SuperscriptHTML(ns)),
			"Raise the top and the bottom to the power " + ns + ": " +
				mathfmt.MathHTML(mathfmt.StackedFractionHTML(bs+mathfmt.SuperscriptHTML(ns), as+mathfmt.SuperscriptHTML(ns))+" = "+mathfmt.StackedFractionHTML(strconv.Itoa(mathfmt.PowInt(b, n)), strconv.Itoa(mathfmt.PowInt(a, n)))),
			"So the answer is " + mathfmt.MathHTML(mathfmt.FractionHTML(res)) + ". (The negative exponent does not make the answer negative.)",
		}
		return fractionAnswer(p, res, true)
	default:
		a, b, n := randInt(r, 2, 9), randInt(r, 2, 4), randInt(r, 1, 2)
		bn := mathfmt.PowInt(b, n)
		res := mathfmt.IntFrac(1).Add(mathfmt.NewFrac(1, bn))
		as, bs, ns, bns := mathfmt.NumHTML(a), mathfmt.NumHTML(b), strconv.Itoa(n), strconv.Itoa(bn)
		p.Prompt = "Evaluate: " + mathfmt.MathHTML(as+mathfmt.SuperscriptHTML("0")+" + "+bs+mathfmt.SuperscriptHTML("−"+ns))
		p.Steps = []string{
			"Any nonzero number to the power 0 is 1: " + mathfmt.MathHTML(as+mathfmt.SuperscriptHTML("0")+" = 1") + ". (Why: " + mathfmt.MathHTML(as+mathfmt.SuperscriptHTML("1")+" = "+as) +
				", and going down one step in the " + glossary.Term("exponent") + " divides by " + as + ", giving " + mathfmt.MathHTML(as+" ÷ "+as+" = 1") + ".)",
			"A negative exponent means “1 over”: " + mathfmt.MathHTML(bs+mathfmt.SuperscriptHTML("−"+ns)+" = "+mathfmt.StackedFractionHTML("1", bs+mathfmt.SuperscriptHTML(ns))+" = "+mathfmt.StackedFractionHTML("1", bns)),
			"Add. Write 1 as " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(bns, bns)) + " so the denominators match: " +
				mathfmt.MathHTML(mathfmt.StackedFractionHTML(bns, bns)+" + "+mathfmt.StackedFractionHTML("1", bns)+" = "+mathfmt.FractionHTML(res)),
		}
		return fractionAnswer(p, res, true)
	}
}

func GenSciNotation(r *rand.Rand) Problem {
	a, b := randInt(r, 11, 95), randInt(r, 11, 95)
	mm, n := randInt(r, -6, 8), randInt(r, -6, 8)
	prod := float64(a*b) / 100
	e := mm + n
	coef := prod
	if coef >= 10 {
		coef /= 10
		e++
	}
	af, bf := mathfmt.FormatFloat(float64(a)/10, 1), mathfmt.FormatFloat(float64(b)/10, 1)
	sci := func(c string, ex int) string { return c + " × 10" + mathfmt.SuperscriptHTML(mathfmt.NumHTML(ex)) }
	var p Problem
	p.Prompt = "Multiply and write the answer in scientific notation: " + mathfmt.MathHTML("("+sci(af, mm)+")("+sci(bf, n)+")")
	p.Hint = "Type it like 3.25*10^7 (or 3.25x10^7)."
	p.Steps = []string{
		"Everything is multiplied, so you can regroup: decimals together, powers of 10 together: " +
			mathfmt.MathHTML("("+af+" × "+bf+") × (10"+mathfmt.SuperscriptHTML(mathfmt.NumHTML(mm))+" × 10"+mathfmt.SuperscriptHTML(mathfmt.NumHTML(n))+")"),
		"Multiply the decimals: " + mathfmt.MathHTML(af+" × "+bf+" = "+mathfmt.FormatFloat(prod, 4)),
		"Multiply the powers of 10 by adding their " + glossary.Term("exponent", "exponents") + " (same base, so the exponents add): " +
			mathfmt.MathHTML(mathfmt.NumHTML(mm)+" + "+mathfmt.NumInParensHTML(n)+" = "+mathfmt.NumHTML(mm+n)) + ", giving " + mathfmt.MathHTML("10"+mathfmt.SuperscriptHTML(mathfmt.NumHTML(mm+n))),
	}
	if prod >= 10 {
		p.Steps = append(p.Steps, "In "+glossary.Term("scientific_notation")+" the first number must be at least 1 and less than 10. "+
			mathfmt.MathHTML(mathfmt.FormatFloat(prod, 4))+" is too big, so move the decimal point one place left (divide by 10) and add 1 to the exponent to make up for it: "+
			mathfmt.MathHTML(sci(mathfmt.FormatFloat(prod, 4), mm+n)+" = "+sci(mathfmt.FormatFloat(coef, 4), e)))
	} else {
		p.Steps = append(p.Steps, "In "+glossary.Term("scientific_notation")+" the first number must be at least 1 and less than 10. "+
			mathfmt.MathHTML(mathfmt.FormatFloat(prod, 4))+" already is, so nothing needs to move.")
	}
	p.Steps = append(p.Steps, "Answer: "+mathfmt.MathHTML(sci(mathfmt.FormatFloat(coef, 4), e)))
	p.Kind = KindNumber
	p.Ans.Value = coef * math.Pow(10, float64(e))
	p.Ans.SciForm = true
	p.Canonical = fmt.Sprintf("%s*10^%d", mathfmt.FormatFloat(coef, 4), e)
	p.Display = sci(mathfmt.FormatFloat(coef, 4), e)
	return p
}

type radical struct{ a, b int }

func (q radical) html() string {
	if q.b == 1 {
		return mathfmt.NumHTML(q.a)
	}
	if q.a == 1 {
		return mathfmt.SqrtHTML(strconv.Itoa(q.b))
	}
	return mathfmt.NumHTML(q.a) + mathfmt.SqrtHTML(strconv.Itoa(q.b))
}
func (q radical) val() float64 { return float64(q.a) * math.Sqrt(float64(q.b)) }

func GenSqrtSimplify(r *rand.Rand) Problem {
	mm := pickOne(r, 2, 3, 5, 6, 7, 10, 11)
	k := randInt(r, 2, 9)
	n := k * k * mm
	correct := radical{k, mm}
	ns, ks, k2s, ms := strconv.Itoa(n), strconv.Itoa(k), strconv.Itoa(k*k), strconv.Itoa(mm)
	var p Problem
	p.Prompt = "Simplify: " + mathfmt.MathHTML(mathfmt.SqrtHTML(ns))
	p.Steps = []string{
		"A " + glossary.Term("square_root") + " is simplified when no " + glossary.Term("perfect_square") + " bigger than 1 (4, 9, 16, 25, 36, 49, 64, 81, …) still divides the number under the root.",
		"Find the biggest perfect square that divides " + mathfmt.MathHTML(ns) + ". Try " + mathfmt.MathHTML(k2s) + ": " +
			mathfmt.MathHTML(ns+" ÷ "+k2s+" = "+ms) + " with nothing left over, so " + mathfmt.MathHTML(ns+" = "+k2s+" × "+ms) + ".",
		"Split the root into two roots: " + mathfmt.MathHTML(mathfmt.SqrtHTML(ns)+" = "+mathfmt.SqrtHTML(k2s)+" × "+mathfmt.SqrtHTML(ms)),
		mathfmt.MathHTML(mathfmt.SqrtHTML(k2s)+" = "+ks) + " because " + mathfmt.MathHTML(ks+" × "+ks+" = "+k2s) + ". So " + mathfmt.MathHTML(mathfmt.SqrtHTML(ns)+" = "+correct.html()) + ".",
		"Check: " + mathfmt.MathHTML(ms) + " has no perfect-square factor left, and " +
			mathfmt.MathHTML("("+correct.html()+")"+mathfmt.SuperscriptHTML("2")+" = "+k2s+" × "+ms+" = "+ns) + " ✓",
	}
	return simplifiedRadicalAnswer(p, correct)
}

// simplifiedRadicalAnswer finishes a problem whose answer is a·√b in
// simplest form: equivalent but unsimplified roots such as √18 get a
// "simplify the square root" message instead of being marked right.
func simplifiedRadicalAnswer(p Problem, answer radical) Problem {
	p.Kind = KindNumber
	p.Ans.Value = answer.val()
	p.Ans.Radical = true
	p.Canonical = strconv.Itoa(answer.a) + "sqrt(" + strconv.Itoa(answer.b) + ")"
	p.Display = mathfmt.MathHTML(answer.html())
	p.Hint = "Type it like 3sqrt(2) (or 3√2)."
	return p
}

func GenRationalExp(r *rand.Rand) Problem {
	var k, n int
	for {
		k, n = randInt(r, 2, 5), pickOne(r, 2, 3, 4)
		if mathfmt.PowInt(k, n) <= 256 {
			break
		}
	}
	base := mathfmt.PowInt(k, n)
	var mm int
	for {
		mm = randInt(r, 1, 4)
		if mathfmt.GCD(mm, n) == 1 && mathfmt.PowInt(k, mm) <= 1000 {
			break
		}
	}
	neg := r.IntN(3) == 0
	res := mathfmt.IntFrac(mathfmt.PowInt(k, mm))
	exp := fmt.Sprintf("%d/%d", mm, n)
	if neg {
		res = res.Recip()
		exp = "−" + exp
	}
	root := map[int]string{2: "square", 3: "cube", 4: "fourth"}[n]
	ks, ns, ms := mathfmt.NumHTML(k), strconv.Itoa(n), strconv.Itoa(mm)
	var p Problem
	p.Prompt = "Evaluate: " + mathfmt.MathHTML(mathfmt.NumHTML(base)+mathfmt.SuperscriptHTML(exp))
	power := "Then raise to the top number, " + ms + ": " + mathfmt.MathHTML(ks+mathfmt.SuperscriptHTML(ms)+" = "+repeatHTML(ks, mm, " × ")+" = "+mathfmt.NumHTML(mathfmt.PowInt(k, mm))) + "."
	if mm == 1 {
		power = "The top number is 1, and anything to the power 1 stays the same: " + mathfmt.MathHTML(ks+mathfmt.SuperscriptHTML("1")+" = "+ks) + "."
	}
	p.Steps = []string{
		"A fraction in the " + glossary.Term("exponent") + " has two jobs: the bottom number (" + ns + ") says which root to take, and the top number (" + ms + ") says which power.",
		"Take the root first (it keeps the numbers small). The " + root + " root of " + mathfmt.MathHTML(mathfmt.NumHTML(base)) + " is " + mathfmt.MathHTML(ks) +
			", because " + mathfmt.MathHTML(repeatHTML(ks, n, " × ")+" = "+mathfmt.NumHTML(base)) + ".",
		power,
	}
	if neg {
		p.Steps = append(p.Steps, "The minus sign in the exponent means take the "+glossary.Term("reciprocal")+" (1 over it): "+mathfmt.MathHTML(mathfmt.FractionHTML(res))+".")
	}
	return fractionAnswer(p, res, true)
}

func GenRadEq(r *rand.Rand) Problem {
	a, x, c := randInt(r, 1, 5), randInt(r, -5, 10), randInt(r, 1, 8)
	b := c*c - a*x
	var p Problem
	inside := mathfmt.PolynomialHTML("x", a, b)
	rad := mathfmt.SqrtHTML(inside)
	squareStep := "Squaring undoes a " + glossary.Term("square_root") + " (a square root times itself gives back what was inside). Square both sides: " +
		mathfmt.MathHTML(inside+" = "+mathfmt.NumHTML(c)+mathfmt.SuperscriptHTML("2")+" = "+mathfmt.NumHTML(c*c))
	if r.IntN(2) == 0 {
		p.Prompt = "Solve for " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + ": " + mathfmt.MathHTML(rad+" = "+mathfmt.NumHTML(c))
		p.Steps = []string{"The square root is already by itself on one side, so you can undo it.", squareStep}
	} else {
		d := randInt(r, 1, 6)
		p.Prompt = "Solve for " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + ": " + mathfmt.MathHTML(rad+" + "+mathfmt.NumHTML(d)+" = "+mathfmt.NumHTML(c+d))
		p.Steps = []string{
			"First get the square root by itself. Subtract " + mathfmt.MathHTML(mathfmt.NumHTML(d)) + " from both sides: " + mathfmt.MathHTML(rad+" = "+mathfmt.NumHTML(c)),
			squareStep,
		}
	}
	if b != 0 {
		p.Steps = append(p.Steps, "Now it's an ordinary equation. "+moveConstant(b)+mathfmt.MathHTML(mathfmt.PolynomialHTML("x", a, 0)+" = "+mathfmt.NumHTML(c*c-b)))
	}
	if a != 1 {
		p.Steps = append(p.Steps, "Divide both sides by "+mathfmt.MathHTML(mathfmt.NumHTML(a))+": "+mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(x)))
	} else if b == 0 {
		p.Steps = append(p.Steps, "That already says "+mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(x))+".")
	}
	p.Steps = append(p.Steps, "Check in the original: the inside is "+
		mathfmt.MathHTML(mathfmt.SubstitutionChainHTML(x, a, b))+", and "+mathfmt.MathHTML(mathfmt.SqrtHTML(mathfmt.NumHTML(a*x+b))+" = "+mathfmt.NumHTML(c))+
		" ✓. Always check: squaring can create an "+glossary.Term("extraneous")+".")
	return integerAnswer(p, x)
}

// ================= Equations & Inequalities =================

// checkLinear writes "a(x) + b = …" for checking a solution.
func checkLinear(a, x, b int) string {
	return mathfmt.NumHTML(a) + "(" + mathfmt.NumHTML(x) + ")" + mathfmt.SignedNumHTML(b) + " = " + mathfmt.NumHTML(a*x) + mathfmt.SignedNumHTML(b) + " = " + mathfmt.NumHTML(a*x+b)
}

func GenLinEq1(r *rand.Rand) Problem {
	a, x, b := randAbsAtLeast2(r, -9, 9), randInt(r, -10, 10), randNonZero(r, -15, 15)
	c := a*x + b
	var p Problem
	p.Prompt = "Solve for " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + ": " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", a, b)+" = "+mathfmt.NumHTML(c))
	p.Steps = []string{
		"Goal: get " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + " alone (" + glossary.Term("isolate") + " it). Undo what was done to " + mathfmt.MathHTML(mathfmt.VarHTML("x")) +
			" in reverse order: first the adding or subtracting, then the multiplying. Whatever you do to one side, do to the other so it stays balanced.",
		moveConstant(b) + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", a, 0)+" = "+mathfmt.NumHTML(c-b)) + ". This cancels the " + mathfmt.MathHTML(mathfmt.NumHTML(mathfmt.AbsInt(b))) + " on the left.",
		mathfmt.MathHTML(mathfmt.VarHTML("x")) + " is multiplied by " + mathfmt.MathHTML(mathfmt.NumHTML(a)) + ", so divide both sides by " + mathfmt.MathHTML(mathfmt.NumInParensHTML(a)) + ": " +
			mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(c-b)+" ÷ "+mathfmt.NumInParensHTML(a)+" = "+mathfmt.NumHTML(x)),
		"Check by putting it back in: " + mathfmt.MathHTML(checkLinear(a, x, b)) + " ✓",
	}
	return integerAnswer(p, x)
}

func GenLinEqMulti(r *rand.Rand) Problem {
	a := randInt(r, 2, 6) * randSign(r)
	b := randNonZero(r, -8, 8)
	c := randNonZero(r, -7, 7)
	for c == a {
		c = randNonZero(r, -7, 7)
	}
	x := randInt(r, -9, 9)
	d := a*(x+b) - c*x
	cx := mathfmt.PolynomialHTML("x", mathfmt.AbsInt(c), 0)
	move := "Subtract " + mathfmt.MathHTML(cx) + " from both sides"
	if c < 0 {
		move = "Add " + mathfmt.MathHTML(cx) + " to both sides"
	}
	var p Problem
	p.Prompt = "Solve for " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + ": " + mathfmt.MathHTML(mathfmt.NumHTML(a)+mathfmt.BinomialHTML(1, "x", b)+" = "+mathfmt.PolynomialHTML("x", c, d))
	p.Steps = []string{
		"Clear the parentheses first: " + glossary.Term("distribute") + " " + mathfmt.MathHTML(mathfmt.NumHTML(a)) + " to each term inside (" +
			mathfmt.MathHTML(mathfmt.NumHTML(a)+" · "+mathfmt.VarHTML("x")) + " and " + mathfmt.MathHTML(mathfmt.NumHTML(a)+" · "+mathfmt.NumInParensHTML(b)) + "): " +
			mathfmt.MathHTML(mathfmt.PolynomialHTML("x", a, a*b)+" = "+mathfmt.PolynomialHTML("x", c, d)),
		"Get all the " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + " terms on one side. " + move + " and combine " + glossary.Term("like_terms") + ": " +
			mathfmt.MathHTML(mathfmt.PolynomialHTML("x", a-c, a*b)+" = "+mathfmt.NumHTML(d)),
		moveConstant(a*b) + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", a-c, 0)+" = "+mathfmt.NumHTML(d-a*b)),
		"Divide both sides by " + mathfmt.MathHTML(mathfmt.NumInParensHTML(a-c)) + ": " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(x)),
		"Check both sides with " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(x)) + ". Left: " +
			mathfmt.MathHTML(mathfmt.NumHTML(a)+"("+mathfmt.NumHTML(x)+mathfmt.SignedNumHTML(b)+") = "+mathfmt.NumHTML(a)+"("+mathfmt.NumHTML(x+b)+") = "+mathfmt.NumHTML(a*(x+b))) +
			". Right: " + mathfmt.MathHTML(mathfmt.SubstitutionChainHTML(x, c, d)) + ". They match ✓",
	}
	return integerAnswer(p, x)
}

func GenLinEqFrac(r *rand.Rand) Problem {
	var p Problem
	a := randInt(r, 2, 6)
	b := randInt(r, 2, 6)
	for b == a {
		b = randInt(r, 2, 6)
	}
	if r.IntN(2) == 0 {
		L := mathfmt.LCM(a, b)
		x := L * randNonZero(r, -4, 5)
		c := x/a + x/b
		p.Prompt = "Solve for " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + ": " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.VarHTML("x"), mathfmt.NumHTML(a))+" + "+mathfmt.StackedFractionHTML(mathfmt.VarHTML("x"), mathfmt.NumHTML(b))+" = "+mathfmt.NumHTML(c))
		p.Steps = []string{
			"Fractions are awkward, so clear them away. The " + glossary.Term("lcd") + " of " + mathfmt.MathHTML(mathfmt.NumHTML(a)) + " and " + mathfmt.MathHTML(mathfmt.NumHTML(b)) +
				" is " + mathfmt.MathHTML(mathfmt.NumHTML(L)) + " (the smallest number both divide into).",
			"Multiply every term on both sides by " + mathfmt.MathHTML(mathfmt.NumHTML(L)) + ". Each denominator divides into " + mathfmt.MathHTML(mathfmt.NumHTML(L)) +
				", so the fractions disappear: " + mathfmt.MathHTML(mathfmt.NumHTML(L)+" · "+mathfmt.StackedFractionHTML(mathfmt.VarHTML("x"), mathfmt.NumHTML(a))+" = "+mathfmt.PolynomialHTML("x", L/a, 0)) +
				", giving " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", L/a, 0)+" + "+mathfmt.PolynomialHTML("x", L/b, 0)+" = "+mathfmt.NumHTML(c*L)),
			"Combine the " + glossary.Term("like_terms") + ": " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", L/a+L/b, 0)+" = "+mathfmt.NumHTML(c*L)),
			"Divide both sides by " + mathfmt.MathHTML(mathfmt.NumHTML(L/a+L/b)) + ": " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(x)),
			"Check: " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.NumHTML(x), mathfmt.NumHTML(a))+" + "+mathfmt.StackedFractionHTML(mathfmt.NumHTML(x), mathfmt.NumHTML(b))+" = "+mathfmt.NumHTML(x/a)+" + "+mathfmt.NumInParensHTML(x/b)+" = "+mathfmt.NumHTML(c)) + " ✓",
		}
		return integerAnswer(p, x)
	}
	pp, q := randNonZero(r, -6, 6), randNonZero(r, -6, 6)
	// (x+p)/a = (x+q)/b  ->  b(x+p) = a(x+q)  ->  (b-a)x = aq - bp
	res := mathfmt.NewFrac(a*q-b*pp, b-a)
	p.Prompt = "Solve for " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + ": " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.PolynomialHTML("x", 1, pp), mathfmt.NumHTML(a))+" = "+mathfmt.StackedFractionHTML(mathfmt.PolynomialHTML("x", 1, q), mathfmt.NumHTML(b)))
	p.Steps = []string{
		"When one fraction equals another, you can " + glossary.Term("cross_multiply") + ": multiply each top by the other side's bottom. (It's the same as multiplying both sides by " +
			mathfmt.MathHTML(mathfmt.NumHTML(a)+" × "+mathfmt.NumHTML(b)) + ".) " + mathfmt.MathHTML(mathfmt.NumHTML(b)+mathfmt.BinomialHTML(1, "x", pp)+" = "+mathfmt.NumHTML(a)+mathfmt.BinomialHTML(1, "x", q)),
		glossary.Term("distribute", "Distribute") + " on both sides: " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", b, b*pp)+" = "+mathfmt.PolynomialHTML("x", a, a*q)),
		"Move the " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + " terms to the left and the plain numbers to the right (subtract " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", a, 0)) +
			" and " + mathfmt.MathHTML(mathfmt.NumInParensHTML(b*pp)) + " from both sides): " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", b-a, 0)+" = "+mathfmt.NumHTML(a*q-b*pp)),
		"Divide both sides by " + mathfmt.MathHTML(mathfmt.NumInParensHTML(b-a)) + ": " +
			mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.StackedFractionHTML(mathfmt.NumHTML(a*q-b*pp), mathfmt.NumHTML(b-a))+" = "+mathfmt.FractionHTML(res)),
	}
	p.Hint = "A fraction like -7/3 is fine."
	return fractionAnswer(p, res, false)
}

var opHTML = map[string]string{"<": "&lt;", ">": "&gt;", "<=": "≤", ">=": "≥"}

// inequalityHolds reports whether "l op r" is true.
func inequalityHolds(l int, op string, r int) bool {
	switch op {
	case "<":
		return l < r
	case ">":
		return l > r
	case "<=":
		return l <= r
	}
	return l >= r
}

// inequalityPictureWords explains the dot and the shading for x sol x0.
func inequalityPictureWords(sol string, x0 int) string {
	dot := "a filled dot at " + mathfmt.MathHTML(mathfmt.NumHTML(x0)) + " because " + mathfmt.MathHTML(mathfmt.NumHTML(x0)) + " itself is included (the sign has “or equal to”)"
	if sol == "<" || sol == ">" {
		dot = "an open dot at " + mathfmt.MathHTML(mathfmt.NumHTML(x0)) + " because " + mathfmt.MathHTML(mathfmt.NumHTML(x0)) + " itself is not included"
	}
	side := "right, towards the bigger numbers"
	if sol == "<" || sol == "<=" {
		side = "left, towards the smaller numbers"
	}
	return "Draw " + dot + ", and shade to the " + side + "."
}

// inequalityFigure draws the solution set of x sol x0 on a number line.
func inequalityFigure(sol string, x0 int) string {
	line := figures.NewNumberLine(x0-6, x0+6)
	closed := sol == "<=" || sol == ">="
	if sol == "<" || sol == "<=" {
		line.Shade(math.Inf(-1), float64(x0), false, closed)
	} else {
		line.Shade(float64(x0), math.Inf(1), closed, false)
	}
	return stepFigure(line.SVG("solution on a number line"), "Every shaded number is a solution of x "+opHTML[sol]+" "+minusText(x0)+".")
}

func GenLinIneq(r *rand.Rand) Problem {
	a, x0, b := randAbsAtLeast2(r, -6, 6), randInt(r, -8, 8), randNonZero(r, -10, 10)
	c := a*x0 + b
	op := pickOne(r, "<", ">", "<=", ">=")
	sol := op
	if a < 0 {
		sol = flipOp(op)
	}
	var p Problem
	p.Prompt = "Solve the inequality for " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + ": " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", a, b)+" "+opHTML[op]+" "+mathfmt.NumHTML(c))
	p.Hint = "Type something like x >= 4 (use <, >, <=, >=)."
	p.Steps = []string{
		"Solve an " + glossary.Term("inequality") + " just like an equation, keeping the inequality sign where the equals sign would be. " +
			moveConstant(b) + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", a, 0)+" "+opHTML[op]+" "+mathfmt.NumHTML(c-b)),
	}
	if a < 0 {
		p.Steps = append(p.Steps, "Divide both sides by "+mathfmt.MathHTML(mathfmt.NumHTML(a))+". Because you're dividing by a <b>negative</b> number, <b>flip</b> the sign: "+
			mathfmt.MathHTML(opHTML[op])+" becomes "+mathfmt.MathHTML(opHTML[sol])+". (Why: multiplying or dividing by a negative swaps which side is bigger. "+
			mathfmt.MathHTML("2 &lt; 3")+", but "+mathfmt.MathHTML("−2 &gt; −3")+".) "+mathfmt.MathHTML(mathfmt.VarHTML("x")+" "+opHTML[sol]+" "+mathfmt.NumHTML(x0)))
	} else {
		p.Steps = append(p.Steps, "Divide both sides by "+mathfmt.MathHTML(mathfmt.NumHTML(a))+". It's positive, so the sign stays the same: "+mathfmt.MathHTML(mathfmt.VarHTML("x")+" "+opHTML[sol]+" "+mathfmt.NumHTML(x0)))
	}
	t := x0 + 1
	if sol == "<" || sol == "<=" {
		t = x0 - 1
	}
	if inequalityHolds(a*t+b, op, c) {
		p.Steps = append(p.Steps, "Check with a number that should work, "+mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.NumHTML(t))+": "+
			mathfmt.MathHTML(checkLinear(a, t, b))+", and "+mathfmt.MathHTML(mathfmt.NumHTML(a*t+b)+" "+opHTML[op]+" "+mathfmt.NumHTML(c))+" is true ✓")
	}
	p.Steps = append(p.Steps, "Show the answer on a number line. "+inequalityPictureWords(sol, x0)+inequalityFigure(sol, x0))
	p.Kind = KindIneq
	p.Ans.Op = sol
	p.Ans.Value = float64(x0)
	p.Canonical = "x" + sol + strconv.Itoa(x0)
	p.Display = mathfmt.MathHTML(mathfmt.VarHTML("x") + " " + opHTML[sol] + " " + mathfmt.NumHTML(x0))
	return p
}

func solutionListAnswer(p Problem, fs []mathfmt.Frac) Problem {
	p.Kind = KindList
	p.Ans.Values = nil
	canon, disp := "", ""
	for i, f := range fs {
		if i > 0 {
			canon += ", "
			disp += ", "
		}
		p.Ans.Values = append(p.Ans.Values, f.Float())
		canon += mathfmt.FractionText(f)
		disp += mathfmt.FractionHTML(f)
	}
	if len(fs) == 0 {
		canon, disp = "none", "No solution"
	}
	p.Canonical, p.Display = canon, mathfmt.MathHTML(disp)
	return p
}

func GenAbsEq(r *rand.Rand) Problem {
	a, b, c := randInt(r, 1, 4), randNonZero(r, -9, 9), randInt(r, 1, 12)
	var p Problem
	p.Hint = "Separate answers with a comma. Type \"none\" if there is no solution."
	if r.IntN(6) == 0 {
		p.Prompt = "Solve for " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + ": " + mathfmt.MathHTML("|"+mathfmt.PolynomialHTML("x", a, b)+"| = "+mathfmt.NumHTML(-c))
		p.Steps = []string{
			"An " + glossary.Term("absolute_value") + " measures distance from 0, and a distance can never be negative.",
			"So " + mathfmt.MathHTML("|"+mathfmt.PolynomialHTML("x", a, b)+"|") + " can never equal " + mathfmt.MathHTML(mathfmt.NumHTML(-c)) + ". There is no solution.",
		}
		return solutionListAnswer(p, nil)
	}
	s1, s2 := mathfmt.NewFrac(c-b, a), mathfmt.NewFrac(-c-b, a)
	inside := mathfmt.PolynomialHTML("x", a, b)
	caseStep := func(label string, target int, sol mathfmt.Frac) string {
		s := label + ": " + mathfmt.MathHTML(inside+" = "+mathfmt.NumHTML(target)) + ". " + moveConstant(b) + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", a, 0)+" = "+mathfmt.NumHTML(target-b))
		if a != 1 {
			s += ". Divide by " + mathfmt.MathHTML(mathfmt.NumHTML(a)) + ": " + mathfmt.MathHTML(mathfmt.VarHTML("x")+" = "+mathfmt.FractionHTML(sol))
		}
		return s + "."
	}
	p.Prompt = "Solve for " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + ": " + mathfmt.MathHTML("|"+inside+"| = "+mathfmt.NumHTML(c))
	p.Steps = []string{
		"An " + glossary.Term("absolute_value") + " measures distance from 0. Both " + mathfmt.MathHTML(mathfmt.NumHTML(c)) + " and " + mathfmt.MathHTML(mathfmt.NumHTML(-c)) +
			" are " + mathfmt.MathHTML(mathfmt.NumHTML(c)) + " steps from 0, so the inside, " + mathfmt.MathHTML(inside) + ", could equal either one. Solve both cases." +
			distanceFromZeroFigure(c),
		caseStep("Case 1", c, s1),
		caseStep("Case 2", -c, s2),
		"Check: the first answer makes the inside " + mathfmt.MathHTML(mathfmt.NumHTML(c)) + " and the second makes it " + mathfmt.MathHTML(mathfmt.NumHTML(-c)) +
			". Both have absolute value " + mathfmt.MathHTML(mathfmt.NumHTML(c)) + " ✓ So there are two solutions.",
	}
	if a == 1 {
		p.Steps = append(p.Steps, "Picture it: "+mathfmt.MathHTML("|"+inside+"| = "+mathfmt.NumHTML(c))+" says "+mathfmt.MathHTML(mathfmt.VarHTML("x"))+
			" is "+mathfmt.MathHTML(mathfmt.NumHTML(c))+" steps away from "+mathfmt.MathHTML(mathfmt.NumHTML(-b))+" (the number that makes the inside 0). Step "+
			mathfmt.MathHTML(mathfmt.NumHTML(c))+" to the right and "+mathfmt.MathHTML(mathfmt.NumHTML(c))+" to the left."+
			distanceFromCenterFigure(-b, c))
	}
	return solutionListAnswer(p, []mathfmt.Frac{s1, s2})
}

// distanceFromZeroFigure shows the two numbers that are distance steps from 0.
func distanceFromZeroFigure(distance int) string {
	line := numberLineAround(10, float64(-distance), float64(distance))
	label := strconv.Itoa(distance)
	line.Jump(0, float64(distance), label, figures.PenMain).Jump(0, float64(-distance), label, figures.PenSecond).
		Dot(float64(distance), true, "").Dot(float64(-distance), true, "")
	return stepFigure(line.SVG("distance from zero"), minusText(distance)+" and "+minusText(-distance)+" are both "+label+" steps from 0.")
}

// distanceFromCenterFigure shows the two numbers that are distance steps from center.
func distanceFromCenterFigure(center, distance int) string {
	line := numberLineAround(10, float64(center-distance), float64(center+distance))
	label := strconv.Itoa(distance)
	line.Jump(float64(center), float64(center+distance), label, figures.PenMain).Jump(float64(center), float64(center-distance), label, figures.PenSecond).
		Dot(float64(center+distance), true, "").Dot(float64(center-distance), true, "")
	return stepFigure(line.SVG("distance from a number"), "Both answers, "+minusText(center-distance)+" and "+minusText(center+distance)+", are "+label+" steps from "+minusText(center)+".")
}

func GenLiteralEq(r *rand.Rand) Problem {
	var p Problem
	switch r.IntN(3) {
	case 0:
		a, b, c := randNonZero(r, -6, 6), randAbsAtLeast2(r, -6, 6), randNonZero(r, -12, 12)
		mm, bb := mathfmt.NewFrac(-a, b), mathfmt.NewFrac(c, b)
		ax := mathfmt.PolynomialHTML("x", mathfmt.AbsInt(a), 0)
		move := "subtract " + mathfmt.MathHTML(ax) + " from both sides"
		if a < 0 {
			move = "add " + mathfmt.MathHTML(ax) + " to both sides"
		}
		p.Prompt = "Solve for " + mathfmt.MathHTML(mathfmt.VarHTML("y")) + ": " + mathfmt.MathHTML(mathfmt.PolynomialHTML("x", a, 0)+" "+signedTermHTML(b, "y")+" = "+mathfmt.NumHTML(c))
		p.Steps = []string{
			"Treat " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + " as if it were a number you already know. The goal is " + mathfmt.MathHTML(mathfmt.VarHTML("y")) + " alone on one side (" + glossary.Term("isolate") + " it).",
			"Move the " + mathfmt.MathHTML(mathfmt.VarHTML("x")) + " term to the other side: " + move + ": " + mathfmt.MathHTML(mathfmt.PolynomialHTML("y", b, 0)+" = "+mathfmt.PolynomialHTML("x", -a, c)),
			mathfmt.MathHTML(mathfmt.VarHTML("y")) + " is multiplied by " + mathfmt.MathHTML(mathfmt.NumHTML(b)) + ", so divide <b>every</b> term by " + mathfmt.MathHTML(mathfmt.NumInParensHTML(b)) + ": " +
				mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.SlopeInterceptHTML(mm, bb, "x")),
		}
		p.Hint = "Write your answer in terms of x, e.g. y = 2x - 3 (the \"y =\" is optional)."
		return expressionAnswer(p, fmt.Sprintf("(%d-(%d)*x)/(%d)", c, a, b), mathfmt.MathHTML(mathfmt.VarHTML("y")+" = "+mathfmt.SlopeInterceptHTML(mm, bb, "x")))
	case 1:
		p.Prompt = "The area of a triangle is " + mathfmt.MathHTML(mathfmt.VarHTML("A")+" = "+mathfmt.StackedFractionHTML("1", "2")+mathfmt.VarHTML("b")+mathfmt.VarHTML("h")) + ". Solve for " + mathfmt.MathHTML(mathfmt.VarHTML("h")) + "."
		p.Steps = []string{
			"In this " + glossary.Term("formula") + " you want " + mathfmt.MathHTML(mathfmt.VarHTML("h")) + " alone. Right now it is multiplied by " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("1", "2")) + " and by " + mathfmt.MathHTML(mathfmt.VarHTML("b")) + ".",
			"Undo the " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("1", "2")) + " by multiplying both sides by 2 (because " + mathfmt.MathHTML("2 × "+mathfmt.StackedFractionHTML("1", "2")+" = 1") + "): " +
				mathfmt.MathHTML("2"+mathfmt.VarHTML("A")+" = "+mathfmt.VarHTML("b")+mathfmt.VarHTML("h")),
			"Undo the multiplication by " + mathfmt.MathHTML(mathfmt.VarHTML("b")) + " by dividing both sides by " + mathfmt.MathHTML(mathfmt.VarHTML("b")) + ": " +
				mathfmt.MathHTML(mathfmt.VarHTML("h")+" = "+mathfmt.StackedFractionHTML("2"+mathfmt.VarHTML("A"), mathfmt.VarHTML("b"))),
			"Check with numbers: if " + mathfmt.MathHTML(mathfmt.VarHTML("b")+" = 4") + " and " + mathfmt.MathHTML(mathfmt.VarHTML("h")+" = 3") + ", then " +
				mathfmt.MathHTML(mathfmt.VarHTML("A")+" = "+mathfmt.StackedFractionHTML("1", "2")+" · 4 · 3 = 6") + ", and " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("2 · 6", "4")+" = 3") + " ✓",
		}
		p.Ans.Vars = []string{"A", "b"}
		p.Hint = "Use the letters A and b (capital A)."
		return expressionAnswer(p, "2*A/b", mathfmt.MathHTML(mathfmt.VarHTML("h")+" = "+mathfmt.StackedFractionHTML("2"+mathfmt.VarHTML("A"), mathfmt.VarHTML("b"))))
	default:
		p.Prompt = "The temperature formula is " + mathfmt.MathHTML(mathfmt.VarHTML("C")+" = "+mathfmt.StackedFractionHTML("5", "9")+"("+mathfmt.VarHTML("F")+" − 32)") + ". Solve for " + mathfmt.MathHTML(mathfmt.VarHTML("F")) + "."
		p.Steps = []string{
			"In this " + glossary.Term("formula") + " you want " + mathfmt.MathHTML(mathfmt.VarHTML("F")) + " alone. First 32 is subtracted from it, then the result is multiplied by " +
				mathfmt.MathHTML(mathfmt.StackedFractionHTML("5", "9")) + ". Undo those in reverse order.",
			"Undo “× " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("5", "9")) + "” by multiplying both sides by its " + glossary.Term("reciprocal") + ", " +
				mathfmt.MathHTML(mathfmt.StackedFractionHTML("9", "5")) + " (because " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("9", "5")+" × "+mathfmt.StackedFractionHTML("5", "9")+" = 1") + "): " +
				mathfmt.MathHTML(mathfmt.StackedFractionHTML("9", "5")+mathfmt.VarHTML("C")+" = "+mathfmt.VarHTML("F")+" − 32"),
			"Undo “− 32” by adding 32 to both sides: " + mathfmt.MathHTML(mathfmt.VarHTML("F")+" = "+mathfmt.StackedFractionHTML("9", "5")+mathfmt.VarHTML("C")+" + 32"),
			"Check with a known fact, water boils at " + mathfmt.MathHTML(mathfmt.VarHTML("C")+" = 100") + ": " +
				mathfmt.MathHTML(mathfmt.StackedFractionHTML("9", "5")+" · 100 + 32 = 180 + 32 = 212") + " °F ✓",
		}
		p.Ans.Vars = []string{"C"}
		p.Hint = "Use the capital letter C."
		return expressionAnswer(p, "9*C/5+32", mathfmt.MathHTML(mathfmt.VarHTML("F")+" = "+mathfmt.StackedFractionHTML("9", "5")+mathfmt.VarHTML("C")+" + 32"))
	}
}

// signedTermHTML renders " + 3y" / " − 3y" following another term.
func signedTermHTML(c int, name string) string {
	s := " + "
	if c < 0 {
		s = " − "
	}
	a := mathfmt.AbsInt(c)
	if a == 1 {
		return s + mathfmt.VarHTML(name)
	}
	return s + strconv.Itoa(a) + mathfmt.VarHTML(name)
}

func GenWordLin(r *rand.Rand) Problem {
	var p Problem
	switch r.IntN(3) {
	case 0:
		even := r.IntN(2) == 0
		step, kind := 1, "consecutive integers"
		s := randInt(r, -5, 40)
		if even {
			step, kind = 2, "consecutive even integers"
			s = 2 * randInt(r, -3, 20)
		}
		total := 3*s + 3*step
		varN := mathfmt.VarHTML("n")
		st, st2 := strconv.Itoa(step), strconv.Itoa(2*step)
		goesUp := "go up by 1"
		if even {
			goesUp = "go up by 2 (skipping the odd ones)"
		}
		p.Prompt = fmt.Sprintf("The sum of three %s is %d. What is the smallest of the three?", kind, total)
		p.Steps = []string{
			"Choose a " + glossary.Term("variable") + ": let " + mathfmt.MathHTML(varN) + " be the smallest number. " + glossary.Term("consecutive", "Consecutive") + " " +
				map[bool]string{true: "even integers", false: "integers"}[even] + " " + goesUp + ", so the three numbers are " +
				mathfmt.MathHTML(varN) + ", " + mathfmt.MathHTML(varN+" + "+st) + ", and " + mathfmt.MathHTML(varN+" + "+st2) + ".",
			"Their sum is " + mathfmt.MathHTML(mathfmt.NumHTML(total)) + ", so write an equation: " + mathfmt.MathHTML(varN+" + ("+varN+" + "+st+") + ("+varN+" + "+st2+") = "+mathfmt.NumHTML(total)),
			"Combine " + glossary.Term("like_terms") + " (three " + mathfmt.MathHTML(varN) + "'s, and " + mathfmt.MathHTML(st+" + "+st2+" = "+strconv.Itoa(3*step)) + "): " +
				mathfmt.MathHTML("3"+varN+" + "+strconv.Itoa(3*step)+" = "+mathfmt.NumHTML(total)),
			"Subtract " + mathfmt.MathHTML(strconv.Itoa(3*step)) + " from both sides: " + mathfmt.MathHTML("3"+varN+" = "+mathfmt.NumHTML(total-3*step)) +
				". Divide by 3: " + mathfmt.MathHTML(varN+" = "+mathfmt.NumHTML(s)) + ".",
			"Check: " + mathfmt.MathHTML(mathfmt.NumHTML(s)+" + "+mathfmt.NumInParensHTML(s+step)+" + "+mathfmt.NumInParensHTML(s+2*step)+" = "+mathfmt.NumHTML(total)) + " ✓",
		}
		return integerAnswer(p, s)
	case 1:
		base, rate, gb := randInt(r, 20, 50), randInt(r, 3, 15), randInt(r, 2, 12)
		total := base + rate*gb
		varG := mathfmt.VarHTML("g")
		p.Prompt = fmt.Sprintf("A phone plan costs $%d per month plus $%d for each gigabyte of data used. One month's bill was $%d. How many gigabytes were used?", base, rate, total)
		p.Steps = []string{
			"Let " + mathfmt.MathHTML(varG) + " be the number of gigabytes. Each one costs $" + strconv.Itoa(rate) + ", so " + mathfmt.MathHTML(varG) + " gigabytes cost " +
				mathfmt.MathHTML(strconv.Itoa(rate)+varG) + " dollars. Add the $" + strconv.Itoa(base) + " monthly fee to get the bill: " +
				mathfmt.MathHTML(fmt.Sprintf("%d + %d", base, rate)+varG+" = "+mathfmt.NumHTML(total)),
			"Subtract " + mathfmt.MathHTML(mathfmt.NumHTML(base)) + " from both sides: " + mathfmt.MathHTML(mathfmt.NumHTML(rate)+varG+" = "+mathfmt.NumHTML(total-base)),
			"Divide both sides by " + mathfmt.MathHTML(mathfmt.NumHTML(rate)) + ": " + mathfmt.MathHTML(varG+" = "+mathfmt.NumHTML(gb)),
			"Check: " + mathfmt.MathHTML(fmt.Sprintf("%d + %d × %d = %d + %d = %d", base, rate, gb, base, rate*gb, total)) + " ✓",
		}
		return integerAnswer(p, gb)
	default:
		w, k := randInt(r, 3, 20), randInt(r, 2, 10)
		per := 2 * (2*w + k)
		wv, ks := mathfmt.VarHTML("w"), strconv.Itoa(k)
		p.Prompt = fmt.Sprintf("A rectangle's length is %d cm more than its width. Its perimeter is %d cm. What is the width, in cm?", k, per)
		p.Steps = []string{
			"Let " + mathfmt.MathHTML(wv) + " be the width. The length is " + ks + " more, so it is " + mathfmt.MathHTML(wv+" + "+ks) + ".",
			"The " + glossary.Term("perimeter") + " is the distance all the way around: two widths and two lengths: " +
				mathfmt.MathHTML("2"+wv+" + 2("+wv+" + "+ks+") = "+mathfmt.NumHTML(per)),
			glossary.Term("distribute", "Distribute") + " the 2 and combine " + glossary.Term("like_terms") + ": " +
				mathfmt.MathHTML("2"+wv+" + 2"+wv+" + "+strconv.Itoa(2*k)+" = 4"+wv+" + "+strconv.Itoa(2*k)+" = "+mathfmt.NumHTML(per)),
			"Subtract " + mathfmt.MathHTML(strconv.Itoa(2*k)) + ": " + mathfmt.MathHTML("4"+wv+" = "+mathfmt.NumHTML(per-2*k)) + ". Divide by 4: " + mathfmt.MathHTML(wv+" = "+mathfmt.NumHTML(w)) + ".",
			"Check: width " + strconv.Itoa(w) + " and length " + strconv.Itoa(w+k) + " give a perimeter of " +
				mathfmt.MathHTML(fmt.Sprintf("2(%d) + 2(%d) = %d", w, w+k, per)) + " ✓",
		}
		return integerAnswer(p, w)
	}
}

// moveConstant describes removing a constant term from the left side:
// "Subtract 5 from both sides: " or "Add 5 to both sides: ".
func moveConstant(b int) string {
	if b < 0 {
		return "Add " + mathfmt.MathHTML(mathfmt.NumHTML(-b)) + " to both sides: "
	}
	return "Subtract " + mathfmt.MathHTML(mathfmt.NumHTML(b)) + " from both sides: "
}
