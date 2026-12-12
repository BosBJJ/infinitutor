package problems

// Generators for sequences (arithmetic and geometric) and conic sections
// (circles, parabolas, ellipses, hyperbolas).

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

// ---------- sequence helpers ----------

// sequenceTermHTML writes a sequence term such as a₁ or aₙ: index is HTML.
func sequenceTermHTML(index string) string {
	return mathfmt.VarHTML("a") + "<sub>" + index + "</sub>"
}

// sequenceOrdinal writes 1st, 2nd, 3rd, 4th, 11th, 12th, 13th, 21st, ….
func sequenceOrdinal(n int) string {
	suffix := "th"
	if n%100 < 11 || n%100 > 13 {
		switch n % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}
	return strconv.Itoa(n) + suffix
}

// sequenceTermNumHTML writes the term with a numeric index, such as a₂₀.
func sequenceTermNumHTML(i int) string { return sequenceTermHTML(strconv.Itoa(i)) }

// sequenceListHTML writes the first terms of a sequence followed by "…".
func sequenceListHTML(terms []mathfmt.Frac) string {
	var parts []string
	for _, t := range terms {
		parts = append(parts, mathfmt.FractionHTML(t))
	}
	return mathfmt.MathHTML(strings.Join(parts, ", ") + ", …")
}

// seriesHTML writes the first terms of an infinite sum: 8 + 4 + 2 + 1 + ….
func seriesHTML(terms []mathfmt.Frac) string {
	var parts []string
	for i, t := range terms {
		if i == 0 {
			parts = append(parts, mathfmt.FractionHTML(t))
		} else if t.N < 0 {
			parts = append(parts, "− "+mathfmt.FractionHTML(t.Neg()))
		} else {
			parts = append(parts, "+ "+mathfmt.FractionHTML(t))
		}
	}
	return mathfmt.MathHTML(strings.Join(parts, " ") + " + …")
}

// arithmeticTerms returns the first count terms a₁, a₁ + d, a₁ + 2d, ….
func arithmeticTerms(first, diff, count int) []mathfmt.Frac {
	var out []mathfmt.Frac
	for i := 0; i < count; i++ {
		out = append(out, mathfmt.IntFrac(first+i*diff))
	}
	return out
}

// geometricTerms returns the first count terms a₁, a₁r, a₁r², ….
func geometricTerms(first int, ratio mathfmt.Frac, count int) []mathfmt.Frac {
	var out []mathfmt.Frac
	t := mathfmt.IntFrac(first)
	for i := 0; i < count; i++ {
		out = append(out, t)
		t = t.Mul(ratio)
	}
	return out
}

// sequenceDotsFigure plots terms as dots with a step label between each pair.
func sequenceDotsFigure(terms []mathfmt.Frac, step, caption string) string {
	var values []float64
	var steps []string
	for i, t := range terms {
		values = append(values, t.Float())
		if i > 0 {
			steps = append(steps, step)
		}
	}
	return figures.Figure(figures.SequenceDots(values, steps, "the terms of the sequence plotted as dots"), caption)
}

// addStepLabel writes "+4" or "−3" for an arithmetic step.
func addStepLabel(diff int) string {
	if diff < 0 {
		return "−" + strconv.Itoa(-diff)
	}
	return "+" + strconv.Itoa(diff)
}

// ratioText writes a ratio the way a student types it: 2, -3, 1/2.
func ratioText(f mathfmt.Frac) string { return mathfmt.FractionText(f) }

// ratioInParensHTML writes a ratio, wrapped in parentheses if it is negative
// or a fraction, ready to raise to a power.
func ratioInParensHTML(f mathfmt.Frac) string {
	if f.D == 1 && f.N > 0 {
		return mathfmt.NumHTML(f.N)
	}
	return "(" + mathfmt.FractionHTML(f) + ")"
}

// fracPow raises a fraction to a whole-number power.
func fracPow(f mathfmt.Frac, n int) mathfmt.Frac {
	out := mathfmt.IntFrac(1)
	for i := 0; i < n; i++ {
		out = out.Mul(f)
	}
	return out
}

// GenArithSeq makes arithmetic sequence problems: an nth term, the common
// difference from two terms, a formula for aₙ, or the sum of the first n terms.
func GenArithSeq(r *rand.Rand) Problem {
	first, diff := randInt(r, -9, 15), randNonZero(r, -6, 7)
	terms := arithmeticTerms(first, diff, 4)
	n := mathfmt.VarHTML("n")
	d := mathfmt.VarHTML("d")
	findDiffStep := func() string {
		return "Each term is the one before plus the same number, the " + glossary.Term("common_difference") + " " + mathfmt.MathHTML(d) + ". Subtract any term from the next one: " +
			mathfmt.MathHTML(d+" = "+mathfmt.NumHTML(first+diff)+" − "+mathfmt.NumInParensHTML(first)+" = "+mathfmt.NumHTML(diff)) + ". Check with the next pair: " +
			mathfmt.MathHTML(mathfmt.NumHTML(first+2*diff)+" − "+mathfmt.NumInParensHTML(first+diff)+" = "+mathfmt.NumHTML(diff)) + " ✓" +
			sequenceDotsFigure(arithmeticTerms(first, diff, 6), addStepLabel(diff), "Adding "+mathfmt.NumHTML(diff)+" every time puts the dots on a straight line.")
	}
	formulaHTML := sequenceTermHTML(n) + " = " + sequenceTermNumHTML(1) + " + (" + n + " − 1)" + d
	var p Problem
	switch r.IntN(4) {
	case 0: // the nth term
		k := randInt(r, 10, 40)
		ak := first + (k-1)*diff
		p.Prompt = "The " + glossary.Term("arithmetic_sequence") + " " + sequenceListHTML(terms) + " keeps going by the same rule. Find its " + sequenceOrdinal(k) + " " + glossary.Term("seq_term", "term") + ", " + mathfmt.MathHTML(sequenceTermNumHTML(k)) + "."
		p.Steps = []string{
			findDiffStep(),
			"Use the formula " + mathfmt.MathHTML(formulaHTML) + ". Why: going from the 1st term to the " + n + "th term takes " + mathfmt.MathHTML(n+" − 1") + " steps, and each step adds " + mathfmt.MathHTML(d) + ".",
			"Put in " + mathfmt.MathHTML(sequenceTermNumHTML(1)+" = "+mathfmt.NumHTML(first)) + ", " + mathfmt.MathHTML(d+" = "+mathfmt.NumHTML(diff)) + " and " + mathfmt.MathHTML(n+" = "+strconv.Itoa(k)) + ": " +
				mathfmt.MathHTML(sequenceTermNumHTML(k)+" = "+mathfmt.NumHTML(first)+" + "+strconv.Itoa(k-1)+" · "+mathfmt.NumInParensHTML(diff)+" = "+mathfmt.NumHTML(first)+mathfmt.SignedNumHTML((k-1)*diff)+" = "+mathfmt.NumHTML(ak)),
		}
		return integerAnswer(p, ak)
	case 1: // the common difference from two terms that aren't next to each other
		i := randInt(r, 1, 5)
		j := i + randInt(r, 3, 7)
		ai, aj := first+(i-1)*diff, first+(j-1)*diff
		p.Prompt = "In an " + glossary.Term("arithmetic_sequence") + ", " + mathfmt.MathHTML(sequenceTermNumHTML(i)+" = "+mathfmt.NumHTML(ai)) + " and " + mathfmt.MathHTML(sequenceTermNumHTML(j)+" = "+mathfmt.NumHTML(aj)) + ". Find the " + glossary.Term("common_difference") + " " + mathfmt.MathHTML(d) + "."
		p.Steps = []string{
			"Going from term " + strconv.Itoa(i) + " to term " + strconv.Itoa(j) + " takes " + mathfmt.MathHTML(strconv.Itoa(j)+" − "+strconv.Itoa(i)+" = "+strconv.Itoa(j-i)) + " steps, and each step adds " + mathfmt.MathHTML(d) + ". So the terms differ by " + mathfmt.MathHTML(strconv.Itoa(j-i)+d) + ".",
			"The terms differ by " + mathfmt.MathHTML(mathfmt.NumHTML(aj)+" − "+mathfmt.NumInParensHTML(ai)+" = "+mathfmt.NumHTML(aj-ai)) + ", so " + mathfmt.MathHTML(strconv.Itoa(j-i)+d+" = "+mathfmt.NumHTML(aj-ai)) + ".",
			"Divide both sides by " + strconv.Itoa(j-i) + ": " + mathfmt.MathHTML(d+" = "+mathfmt.StackedFractionHTML(mathfmt.NumHTML(aj-ai), strconv.Itoa(j-i))+" = "+mathfmt.NumHTML(diff)) + ".",
		}
		if j <= 10 {
			p.Steps = append(p.Steps, "Picture it: from dot "+strconv.Itoa(i)+" to dot "+strconv.Itoa(j)+" the sequence moves "+strconv.Itoa(j-i)+" equal steps of "+mathfmt.NumHTML(diff)+"."+
				sequenceDotsFigure(arithmeticTerms(first, diff, j), addStepLabel(diff), "Every step between neighbouring dots is the same size: that size is the common difference."))
		}
		return integerAnswer(p, diff)
	case 2: // a formula for the nth term
		p.Prompt = "Write a formula for the " + n + "th " + glossary.Term("seq_term", "term") + " " + mathfmt.MathHTML(sequenceTermHTML(n)) + " of the " + glossary.Term("arithmetic_sequence") + " " + sequenceListHTML(terms) + "."
		p.Hint = "Write it using n, such as 4n - 1."
		constant := first - diff
		p.Steps = []string{
			findDiffStep(),
			"Start from " + mathfmt.MathHTML(formulaHTML) + " and put in " + mathfmt.MathHTML(sequenceTermNumHTML(1)+" = "+mathfmt.NumHTML(first)) + " and " + mathfmt.MathHTML(d+" = "+mathfmt.NumHTML(diff)) + ": " +
				mathfmt.MathHTML(sequenceTermHTML(n)+" = "+mathfmt.NumHTML(first)+" + ("+n+" − 1)"+mathfmt.NumInParensHTML(diff)) + ". That is already a correct answer.",
			glossary.Term("distribute", "Distribute") + " and combine to tidy it up: " + mathfmt.MathHTML(mathfmt.NumHTML(first)+" + "+mathfmt.NumInParensHTML(diff)+n+mathfmt.SignedNumHTML(-diff)+" = "+mathfmt.PolynomialHTML("n", diff, constant)) + ".",
			"Check with " + mathfmt.MathHTML(n+" = 2") + ": " + mathfmt.MathHTML(mathfmt.SubstitutionChainHTML(2, diff, constant)) + ", the 2nd term ✓",
		}
		p = expressionAnswer(p, mathfmt.PolynomialText("n", diff, constant), mathfmt.MathHTML(sequenceTermHTML(n)+" = "+mathfmt.PolynomialHTML("n", diff, constant)))
		p.Ans.Vars = []string{"n"}
		p.Ans.NoSimp = true
		return p
	default: // the sum of the first k terms
		k := randInt(r, 8, 20)
		last := first + (k-1)*diff
		sum := k * (first + last) / 2
		p.Prompt = "Find the " + glossary.Term("seq_sum", "sum") + " of the first " + strconv.Itoa(k) + " terms of the " + glossary.Term("arithmetic_sequence") + " " + sequenceListHTML(terms) + "."
		p.Steps = []string{
			findDiffStep(),
			"Find the last term you're adding, the " + sequenceOrdinal(k) + ": " + mathfmt.MathHTML(sequenceTermNumHTML(k)+" = "+sequenceTermNumHTML(1)+" + ("+strconv.Itoa(k)+" − 1)"+d+" = "+mathfmt.NumHTML(first)+" + "+strconv.Itoa(k-1)+" · "+mathfmt.NumInParensHTML(diff)+" = "+mathfmt.NumHTML(last)) + ".",
			"Pair the terms from the outside in: first + last, second + second-to-last, and so on. Every pair adds to the same amount, " + mathfmt.MathHTML(mathfmt.NumHTML(first)+" + "+mathfmt.NumInParensHTML(last)+" = "+mathfmt.NumHTML(first+last)) +
				", because one term goes up by " + mathfmt.MathHTML(d) + " exactly when the other goes down by " + mathfmt.MathHTML(d) + ". So the sum is (number of terms) × (first + last) ÷ 2: " +
				mathfmt.MathHTML(mathfmt.VarHTML("S")+"<sub>"+n+"</sub> = "+mathfmt.StackedFractionHTML(n+"("+sequenceTermNumHTML(1)+" + "+sequenceTermHTML(n)+")", "2")) + ".",
			"Compute: " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(strconv.Itoa(k)+" · "+mathfmt.NumInParensHTML(first+last), "2")+" = "+mathfmt.StackedFractionHTML(mathfmt.NumHTML(k*(first+last)), "2")+" = "+mathfmt.NumHTML(sum)) + ".",
		}
		return integerAnswer(p, sum)
	}
}

// GenGeomSeq makes geometric sequence problems: an nth term, the common
// ratio, a formula for aₙ, or a sum (finite, or infinite when the terms shrink).
func GenGeomSeq(r *rand.Rand) Problem {
	n := mathfmt.VarHTML("n")
	rv := mathfmt.VarHTML("r")
	nMinus1 := mathfmt.SuperscriptHTML(n + " − 1")
	formulaHTML := sequenceTermHTML(n) + " = " + sequenceTermNumHTML(1) + " · " + rv + nMinus1
	findRatioStep := func(terms []mathfmt.Frac, ratio mathfmt.Frac) string {
		return "Each term is the one before times the same number, the " + glossary.Term("common_ratio") + " " + mathfmt.MathHTML(rv) + ". Divide any term by the one before it: " +
			mathfmt.MathHTML(rv+" = "+mathfmt.FractionHTML(terms[1])+" ÷ "+fracParensHTML(terms[0])+" = "+mathfmt.FractionHTML(ratio)) + ". Check: " +
			mathfmt.MathHTML(fracParensHTML(terms[1])+" · "+ratioInParensHTML(ratio)+" = "+mathfmt.FractionHTML(terms[2])) + " ✓"
	}
	var p Problem
	switch r.IntN(4) {
	case 0: // the nth term
		var ratio mathfmt.Frac
		var first, k int
		switch r.IntN(3) {
		case 0:
			ratio = mathfmt.IntFrac(pickOne(r, 2, -2))
			first, k = randNonZero(r, -5, 5), randInt(r, 6, 9)
		case 1:
			ratio = mathfmt.IntFrac(pickOne(r, 3, -3))
			first, k = randNonZero(r, -4, 4), randInt(r, 5, 7)
		default:
			ratio = mathfmt.NewFrac(pickOne(r, 1, -1), 2)
			first, k = 32*randNonZero(r, -3, 3), 6
		}
		terms := geometricTerms(first, ratio, 4)
		ak := mathfmt.IntFrac(first).Mul(fracPow(ratio, k-1))
		p.Prompt = "The " + glossary.Term("geometric_sequence") + " " + sequenceListHTML(terms) + " keeps going by the same rule. Find its " + sequenceOrdinal(k) + " " + glossary.Term("seq_term", "term") + ", " + mathfmt.MathHTML(sequenceTermNumHTML(k)) + "."
		p.Steps = []string{
			findRatioStep(terms, ratio) + sequenceDotsFigure(geometricTerms(first, ratio, 6), geometricStepLabel(ratio), geometricPictureCaption(ratio)),
			"Use the formula " + mathfmt.MathHTML(formulaHTML) + ". Why: going from the 1st term to the " + n + "th term multiplies by " + mathfmt.MathHTML(rv) + " a total of " + mathfmt.MathHTML(n+" − 1") + " times.",
			"Put in the numbers: " + mathfmt.MathHTML(sequenceTermNumHTML(k)+" = "+mathfmt.NumHTML(first)+" · "+ratioInParensHTML(ratio)+mathfmt.SuperscriptHTML(strconv.Itoa(k-1))+" = "+mathfmt.NumHTML(first)+" · "+fracParensHTML(fracPow(ratio, k-1))+" = "+mathfmt.FractionHTML(ak)) + ".",
		}
		return fractionAnswer(p, ak, false)
	case 1: // the common ratio
		if r.IntN(2) == 0 {
			ratio := pickOne(r, 2, 3, -2, -3)
			first := randNonZero(r, -4, 4)
			a2, a5 := first*ratio, first*ratio*ratio*ratio*ratio
			p.Prompt = "In a " + glossary.Term("geometric_sequence") + ", " + mathfmt.MathHTML(sequenceTermNumHTML(2)+" = "+mathfmt.NumHTML(a2)) + " and " + mathfmt.MathHTML(sequenceTermNumHTML(5)+" = "+mathfmt.NumHTML(a5)) + ". Find the " + glossary.Term("common_ratio") + " " + mathfmt.MathHTML(rv) + "."
			p.Steps = []string{
				"From the 2nd term to the 5th term you multiply by " + mathfmt.MathHTML(rv) + " three times, so " + mathfmt.MathHTML(sequenceTermNumHTML(5)+" = "+sequenceTermNumHTML(2)+" · "+rv+"³") + ".",
				"Put in the numbers: " + mathfmt.MathHTML(mathfmt.NumHTML(a5)+" = "+mathfmt.NumHTML(a2)+" · "+rv+"³") + ". Divide both sides by " + mathfmt.MathHTML(mathfmt.NumHTML(a2)) + ": " + mathfmt.MathHTML(rv+"³ = "+mathfmt.NumHTML(a5/a2)) + ".",
				"Which number cubed is " + mathfmt.MathHTML(mathfmt.NumHTML(a5/a2)) + "? " + mathfmt.MathHTML(mathfmt.NumInParensHTML(ratio)+" · "+mathfmt.NumInParensHTML(ratio)+" · "+mathfmt.NumInParensHTML(ratio)+" = "+mathfmt.NumHTML(a5/a2)) + ", so " + mathfmt.MathHTML(rv+" = "+mathfmt.NumHTML(ratio)) + ". (A negative number cubed stays negative, so a cube root can be negative.)",
			}
			return integerAnswer(p, ratio)
		}
		ratio := pickOne(r, mathfmt.NewFrac(1, 2), mathfmt.NewFrac(-1, 2), mathfmt.NewFrac(1, 3), mathfmt.NewFrac(2, 3), mathfmt.NewFrac(3, 2))
		first := randInt(r, 1, 2) * 8 * pickOne(r, 1, -1)
		if ratio.D == 3 {
			first = randInt(r, 1, 2) * 27 * pickOne(r, 1, -1)
		}
		terms := geometricTerms(first, ratio, 4)
		p.Prompt = "Find the " + glossary.Term("common_ratio") + " " + mathfmt.MathHTML(rv) + " of the " + glossary.Term("geometric_sequence") + " " + sequenceListHTML(terms) + "."
		p.Hint = "A fraction is fine, such as 2/3."
		p.Steps = []string{
			findRatioStep(terms, ratio),
			"Dividing " + mathfmt.MathHTML(mathfmt.FractionHTML(terms[1])+" ÷ "+fracParensHTML(terms[0])) + " is the fraction " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.FractionHTML(terms[1]), mathfmt.FractionHTML(terms[0]))) + ", which simplifies to " + mathfmt.MathHTML(mathfmt.FractionHTML(ratio)) + "." +
				sequenceDotsFigure(geometricTerms(first, ratio, 6), geometricStepLabel(ratio), geometricPictureCaption(ratio)),
		}
		return fractionAnswer(p, ratio, true)
	case 2: // a formula for the nth term
		ratio := pickOne(r, mathfmt.IntFrac(2), mathfmt.IntFrac(3), mathfmt.NewFrac(1, 2), mathfmt.NewFrac(1, 3))
		first := randInt(r, 2, 5) * pickOne(r, 1, -1)
		switch ratio.D {
		case 2:
			first *= 8
		case 3:
			first = randInt(r, 1, 2) * 27 * pickOne(r, 1, -1)
		}
		terms := geometricTerms(first, ratio, 4)
		p.Prompt = "Write a formula for the " + n + "th " + glossary.Term("seq_term", "term") + " " + mathfmt.MathHTML(sequenceTermHTML(n)) + " of the " + glossary.Term("geometric_sequence") + " " + sequenceListHTML(terms) + "."
		p.Hint = "Write it using n and ^ for the power, such as 3*2^(n-1)."
		answerHTML := mathfmt.NumHTML(first) + " · " + ratioInParensHTML(ratio) + nMinus1
		p.Steps = []string{
			findRatioStep(terms, ratio),
			"Start from " + mathfmt.MathHTML(formulaHTML) + ". The exponent is " + mathfmt.MathHTML(n+" − 1") + ", not " + mathfmt.MathHTML(n) + ", because the 1st term hasn't been multiplied by " + mathfmt.MathHTML(rv) + " at all.",
			"Put in " + mathfmt.MathHTML(sequenceTermNumHTML(1)+" = "+mathfmt.NumHTML(first)) + " and " + mathfmt.MathHTML(rv+" = "+mathfmt.FractionHTML(ratio)) + ": " + mathfmt.MathHTML(sequenceTermHTML(n)+" = "+answerHTML) + ". Don't multiply " + mathfmt.MathHTML(mathfmt.NumHTML(first)) + " by " + mathfmt.MathHTML(mathfmt.FractionHTML(ratio)) + " first: the power belongs to " + mathfmt.MathHTML(rv) + " alone.",
			"Check with " + mathfmt.MathHTML(n+" = 3") + ": " + mathfmt.MathHTML(mathfmt.NumHTML(first)+" · "+ratioInParensHTML(ratio)+"² = "+mathfmt.FractionHTML(terms[2])) + ", the 3rd term ✓",
		}
		p = expressionAnswer(p, fmt.Sprintf("%d*(%s)^(n-1)", first, ratioText(ratio)), mathfmt.MathHTML(sequenceTermHTML(n)+" = "+answerHTML))
		p.Canonical = fmt.Sprintf("%d*(%s)^(n-1)", first, ratioText(ratio))
		if ratio.D == 1 {
			p.Canonical = fmt.Sprintf("%d*%d^(n-1)", first, ratio.N)
		}
		p.Ans.Vars = []string{"n"}
		p.Ans.NoSimp = true
		return p
	default: // a sum
		if r.IntN(2) == 0 {
			return geometricFiniteSum(r)
		}
		return geometricInfiniteSum(r)
	}
}

// geometricStepLabel writes "×2" or "×(−1/2)" for a geometric step.
func geometricStepLabel(ratio mathfmt.Frac) string {
	s := ratioText(ratio)
	if ratio.N < 0 {
		return "×(−" + s[1:] + ")"
	}
	return "×" + s
}

// geometricPictureCaption says what the dots of a geometric sequence do.
func geometricPictureCaption(ratio mathfmt.Frac) string {
	switch {
	case ratio.N < 0:
		return "A negative ratio flips the sign every time, so the dots jump back and forth across 0."
	case ratio.N < ratio.D:
		return "Multiplying by a number between 0 and 1 shrinks each term: the dots curve down toward 0."
	default:
		return "Multiplying by the same number each time makes the dots curve upward faster and faster: not a straight line."
	}
}

// fracParensHTML writes a fraction, in parentheses if it is negative.
func fracParensHTML(f mathfmt.Frac) string {
	if f.N < 0 {
		return "(" + mathfmt.FractionHTML(f) + ")"
	}
	return mathfmt.FractionHTML(f)
}

// geometricFiniteSum asks for the sum of the first k terms of a geometric sequence.
func geometricFiniteSum(r *rand.Rand) Problem {
	ratio := pickOne(r, 2, 3, -2)
	first := randNonZero(r, -5, 5)
	k := randInt(r, 5, 8)
	if ratio == 3 {
		k = randInt(r, 4, 6)
	}
	rk := mathfmt.PowInt(ratio, k)
	sum := first * (1 - rk) / (1 - ratio)
	terms := geometricTerms(first, mathfmt.IntFrac(ratio), k)
	var added []string
	for _, t := range terms {
		added = append(added, fracParensHTML(t))
	}
	rv := mathfmt.VarHTML("r")
	n := mathfmt.VarHTML("n")
	sn := mathfmt.VarHTML("S") + "<sub>" + n + "</sub>"
	var p Problem
	p.Prompt = "Find the " + glossary.Term("seq_sum", "sum") + " of the first " + strconv.Itoa(k) + " terms of the " + glossary.Term("geometric_sequence") + " " + sequenceListHTML(terms[:4]) + "."
	p.Steps = []string{
		"The " + glossary.Term("common_ratio") + " is " + mathfmt.MathHTML(rv+" = "+mathfmt.FractionHTML(terms[1])+" ÷ "+fracParensHTML(terms[0])+" = "+mathfmt.NumHTML(ratio)) + ".",
		"Use the sum formula " + mathfmt.MathHTML(sn+" = "+mathfmt.StackedFractionHTML(sequenceTermNumHTML(1)+"(1 − "+rv+mathfmt.SuperscriptHTML(n)+")", "1 − "+rv)) +
			". Why it works: multiply the sum by " + mathfmt.MathHTML(rv) + " and every term slides over one place. Subtracting the two sums cancels everything except the first term and one term past the end.",
		"Put in " + mathfmt.MathHTML(sequenceTermNumHTML(1)+" = "+mathfmt.NumHTML(first)) + ", " + mathfmt.MathHTML(rv+" = "+mathfmt.NumHTML(ratio)) + ", " + mathfmt.MathHTML(n+" = "+strconv.Itoa(k)) + ". First " +
			mathfmt.MathHTML(mathfmt.NumInParensHTML(ratio)+mathfmt.SuperscriptHTML(strconv.Itoa(k))+" = "+mathfmt.NumHTML(rk)) + ", so " +
			mathfmt.MathHTML(sn+" = "+mathfmt.StackedFractionHTML(mathfmt.NumHTML(first)+"(1 − "+mathfmt.NumInParensHTML(rk)+")", "1 − "+mathfmt.NumInParensHTML(ratio))+" = "+mathfmt.StackedFractionHTML(mathfmt.NumHTML(first*(1-rk)), mathfmt.NumHTML(1-ratio))+" = "+mathfmt.NumHTML(sum)) + ".",
		"Check by adding them all: " + mathfmt.MathHTML(strings.Join(added, " + ")+" = "+mathfmt.NumHTML(sum)) + " ✓",
	}
	return integerAnswer(p, sum)
}

// geometricInfiniteSum asks for the sum of an infinite geometric series whose
// ratio is between −1 and 1.
func geometricInfiniteSum(r *rand.Rand) Problem {
	var ratio mathfmt.Frac
	var first int
	switch r.IntN(3) {
	case 0:
		ratio, first = mathfmt.NewFrac(1, 2), 8*randInt(r, 1, 4)
	case 1:
		ratio, first = mathfmt.NewFrac(-1, 2), 24*randInt(r, 1, 2)
	default:
		ratio, first = mathfmt.NewFrac(1, 3), 54
	}
	terms := geometricTerms(first, ratio, 4)
	oneMinus := mathfmt.IntFrac(1).Sub(ratio)
	sum := mathfmt.IntFrac(first).Div(oneMinus)
	rv := mathfmt.VarHTML("r")
	var p Problem
	p.Prompt = "Find the " + glossary.Term("infinite_sum", "sum") + " of all the terms of the infinite " + glossary.Term("geometric_sequence", "geometric series") + " " +
		seriesHTML(terms) + "."
	p.Steps = []string{
		"The " + glossary.Term("common_ratio") + " is " + mathfmt.MathHTML(rv+" = "+mathfmt.FractionHTML(terms[1])+" ÷ "+fracParensHTML(terms[0])+" = "+mathfmt.FractionHTML(ratio)) + ".",
		"Because " + mathfmt.MathHTML(rv) + " is between −1 and 1, the terms keep shrinking toward 0, so adding them forever settles on a single number." +
			sequenceDotsFigure(geometricTerms(first, ratio, 6), geometricStepLabel(ratio), "The terms get closer and closer to 0, so each new one adds less and less."),
		"That number is " + mathfmt.MathHTML(mathfmt.VarHTML("S")+" = "+mathfmt.StackedFractionHTML(sequenceTermNumHTML(1), "1 − "+rv)) + " (the finite sum formula, with " + mathfmt.MathHTML(rv+mathfmt.SuperscriptHTML(mathfmt.VarHTML("n"))) + " shrinking to 0).",
		"Compute: " + mathfmt.MathHTML("1 − "+fracParensHTML(ratio)+" = "+mathfmt.FractionHTML(oneMinus)) + ", so " +
			mathfmt.MathHTML(mathfmt.VarHTML("S")+" = "+mathfmt.NumHTML(first)+" ÷ "+mathfmt.FractionHTML(oneMinus)+" = "+mathfmt.NumHTML(first)+" · "+mathfmt.FractionHTML(oneMinus.Recip())+" = "+mathfmt.FractionHTML(sum)) + ".",
	}
	return fractionAnswer(p, sum, false)
}

// ---------- conic helpers ----------

// shiftedSquareHTML writes (x − h)², (x + 3)², or x² when h is 0.
func shiftedSquareHTML(name string, h int) string {
	if h == 0 {
		return mathfmt.VarHTML(name) + "²"
	}
	return "(" + mathfmt.VarHTML(name) + mathfmt.SignedNumHTML(-h) + ")²"
}

// putCenterInHTML shows x − h with a center coordinate put in, explaining
// the sign when the coordinate is negative: x − (−3) = x + 3.
func putCenterInHTML(name string, h int) string {
	v := mathfmt.VarHTML(name)
	if h < 0 {
		return mathfmt.MathHTML(v+" − "+mathfmt.NumInParensHTML(h)+" = "+v+mathfmt.SignedNumHTML(-h)) + " (subtracting a negative means adding)"
	}
	return mathfmt.MathHTML(v + " − " + mathfmt.NumHTML(h))
}

// circleEquationHTML writes (x − h)² + (y − k)² = rr in standard form.
func circleEquationHTML(h, k, rr int) string {
	return shiftedSquareHTML("x", h) + " + " + shiftedSquareHTML("y", k) + " = " + mathfmt.NumHTML(rr)
}

// radiusHTML writes √rr simplified: 5, √7 or 2√3.
func radiusHTML(rr int) string {
	if mathfmt.IsSquare(rr) {
		return mathfmt.NumHTML(int(math.Round(math.Sqrt(float64(rr)))))
	}
	k, m := mathfmt.SimplifyRadical(rr)
	if k == 1 {
		return mathfmt.SqrtHTML(strconv.Itoa(m))
	}
	return strconv.Itoa(k) + mathfmt.SqrtHTML(strconv.Itoa(m))
}

// radiusSimplifiedHTML writes " = 5" or " = 2√3" after √rr, or nothing
// when √rr can't be simplified.
func radiusSimplifiedHTML(rr int) string {
	if k, _ := mathfmt.SimplifyRadical(rr); k == 1 && !mathfmt.IsSquare(rr) {
		return ""
	}
	return " = " + radiusHTML(rr)
}

// conicPlane makes a square plane that shows x from xlo to xhi and y from
// ylo to yhi, plus the origin, with a margin.
func conicPlane(xlo, xhi, ylo, yhi float64) *figures.Plane {
	xlo, xhi = math.Floor(math.Min(xlo, 0)-1.5), math.Ceil(math.Max(xhi, 0)+1.5)
	ylo, yhi = math.Floor(math.Min(ylo, 0)-1.5), math.Ceil(math.Max(yhi, 0)+1.5)
	if span := yhi - ylo; xhi-xlo < span {
		extra := span - (xhi - xlo)
		xlo -= math.Floor(extra / 2)
		xhi += math.Ceil(extra / 2)
	} else if span < xhi-xlo {
		extra := xhi - xlo - span
		ylo -= math.Floor(extra / 2)
		yhi += math.Ceil(extra / 2)
	}
	return figures.NewPlane(xlo, xhi, ylo, yhi)
}

// circleFigureSVG graphs a circle with its center and one radius marked.
func circleFigureSVG(h, k int, radius float64, labelled bool) string {
	hf, kf := float64(h), float64(k)
	pl := conicPlane(hf-radius, hf+radius, kf-radius, kf+radius)
	pl.Ellipse(hf, kf, radius, radius, figures.PenMain)
	if !labelled {
		pl.Point(hf, kf, "", "")
		return pl.SVG("graph of a circle")
	}
	pl.Segment(hf, kf, hf+radius, kf, figures.PenSecond)
	pl.Label(hf+radius/2, kf, "r = "+strings.ReplaceAll(mathfmt.FormatFloat(radius, 2), "-", "−"), "n")
	pos := "sw"
	if radius < 2 {
		pos = "s"
	}
	pl.Point(hf, kf, "center "+coordText(h, k), pos)
	return pl.SVG("circle with its center and radius marked")
}

// coordText writes a point as plain text with true minus signs.
func coordText(x, y int) string {
	return "(" + strings.ReplaceAll(strconv.Itoa(x), "-", "−") + ", " + strings.ReplaceAll(strconv.Itoa(y), "-", "−") + ")"
}

// readShiftStep explains reading h (or k) from (x − h)².
func readShiftStep(name, letter string, h int) string {
	v, l := mathfmt.VarHTML(name), mathfmt.VarHTML(letter)
	switch {
	case h == 0:
		return mathfmt.MathHTML(v+"²") + " is " + mathfmt.MathHTML("("+v+" − 0)²") + ", so " + mathfmt.MathHTML(l+" = 0") + "."
	case h > 0:
		return mathfmt.MathHTML(shiftedSquareHTML(name, h)) + " matches " + mathfmt.MathHTML("("+v+" − "+l+")²") + " with " + mathfmt.MathHTML(l+" = "+mathfmt.NumHTML(h)) + "."
	default:
		return mathfmt.MathHTML(shiftedSquareHTML(name, h)) + " has a plus sign. Write it as " + mathfmt.MathHTML("("+v+" − ("+mathfmt.NumHTML(h)+"))²") + " to match " + mathfmt.MathHTML("("+v+" − "+l+")²") + ", so " + mathfmt.MathHTML(l+" = "+mathfmt.NumHTML(h)) + ". The sign flips!"
	}
}

// circleAnswer finishes a circle problem by asking for the center or the radius.
func circleAnswer(p Problem, h, k, rr int, askCenter bool) Problem {
	if askCenter {
		p.Kind = KindPoint
		p.Hint = "Enter an ordered pair like (2, -3)."
		p.Ans.Values = []float64{float64(h), float64(k)}
		p.Canonical = fmt.Sprintf("(%d, %d)", h, k)
		p.Display = mathfmt.MathHTML(mathfmt.PointHTML(h, k))
		return p
	}
	if mathfmt.IsSquare(rr) {
		return integerAnswer(p, int(math.Round(math.Sqrt(float64(rr)))))
	}
	p.Kind = KindNumber
	p.Hint = "Type a square root as sqrt(7)."
	p.Ans.Value = math.Sqrt(float64(rr))
	p.Canonical = fmt.Sprintf("sqrt(%d)", rr)
	p.Display = mathfmt.MathHTML(radiusHTML(rr))
	return p
}

// circleEquationAnswer finishes a "write the equation of the circle" problem:
// any equation with the same graph is accepted, standard or expanded form.
func circleEquationAnswer(p Problem, h, k, radius int) Problem {
	typed := fmt.Sprintf("(x - (%d))^2 + (y - (%d))^2 = %d", h, k, radius*radius)
	p = equationAnswer(p, typed, mathfmt.MathHTML(circleEquationHTML(h, k, radius*radius)))
	p.Canonical = circleEquationTyped(h, k, radius*radius)
	p.Hint = "Type the equation, like (x - 2)^2 + (y + 1)^2 = 9."
	return p
}

// circleEquationTyped writes (x − h)² + (y − k)² = rr the way a student types it.
func circleEquationTyped(h, k, rr int) string {
	part := func(name string, shift int) string {
		switch {
		case shift == 0:
			return name + "^2"
		case shift > 0:
			return fmt.Sprintf("(%s - %d)^2", name, shift)
		default:
			return fmt.Sprintf("(%s + %d)^2", name, -shift)
		}
	}
	return part("x", h) + " + " + part("y", k) + " = " + strconv.Itoa(rr)
}

// GenCircleEq makes circle problems: the center or radius from standard form,
// the equation from a center and radius, completing the square from general
// form, and the equation of a graphed circle.
func GenCircleEq(r *rand.Rand) Problem {
	x, y := mathfmt.VarHTML("x"), mathfmt.VarHTML("y")
	h, k, rv := mathfmt.VarHTML("h"), mathfmt.VarHTML("k"), mathfmt.VarHTML("r")
	standard := "(" + x + " − " + h + ")² + (" + y + " − " + k + ")² = " + rv + "²"
	standardStep := "The " + glossary.Term("circle_standard_form") + " is " + mathfmt.MathHTML(standard) + ": the " + glossary.Term("circle") + "'s center is " + mathfmt.MathHTML("("+h+", "+k+")") + " and its " + glossary.Term("circle_radius") + " is " + mathfmt.MathHTML(rv) + "."
	var p Problem
	switch r.IntN(4) {
	case 0: // center or radius from standard form
		ch, ck := randInt(r, -6, 6), randInt(r, -6, 6)
		rr := pickOne(r, 1, 4, 9, 16, 25, 36, 49, 2, 3, 5, 7, 8, 12)
		askCenter := r.IntN(2) == 0
		what := "radius"
		if askCenter {
			what = "center"
		}
		p.Prompt = "Find the " + what + " of the circle " + mathfmt.MathHTML(circleEquationHTML(ch, ck, rr)) + "."
		p.Steps = []string{
			standardStep,
			readShiftStep("x", "h", ch) + " " + readShiftStep("y", "k", ck) + " So the center is " + mathfmt.MathHTML(mathfmt.PointHTML(ch, ck)) + ".",
			"The right side is " + mathfmt.MathHTML(rv+"² = "+mathfmt.NumHTML(rr)) + ", so " + mathfmt.MathHTML(rv+" = "+mathfmt.SqrtHTML(mathfmt.NumHTML(rr))+radiusSimplifiedHTML(rr)) + ". A radius is a distance, so only the positive square root counts. Careful: the radius is not " + mathfmt.MathHTML(mathfmt.NumHTML(rr)) + " itself" + map[bool]string{true: " (except when it's 1)", false: ""}[rr == 1] + ".",
			"Picture it: the circle is every point " + mathfmt.MathHTML(radiusHTML(rr)) + " away from " + mathfmt.MathHTML(mathfmt.PointHTML(ch, ck)) + "." +
				figures.Figure(circleFigureSVG(ch, ck, math.Sqrt(float64(rr)), true), ""),
		}
		return circleAnswer(p, ch, ck, rr, askCenter)
	case 1: // the equation from the center and radius
		ch, ck, radius := randNonZero(r, -6, 6), randNonZero(r, -6, 6), randInt(r, 2, 9)
		p.Prompt = "Write the equation of the circle with center " + mathfmt.MathHTML(mathfmt.PointHTML(ch, ck)) + " and radius " + mathfmt.MathHTML(mathfmt.NumHTML(radius)) + "."
		p.Steps = []string{
			standardStep,
			"Put in " + mathfmt.MathHTML(h+" = "+mathfmt.NumHTML(ch)) + " and " + mathfmt.MathHTML(k+" = "+mathfmt.NumHTML(ck)) + ": " + putCenterInHTML("x", ch) + " and " + putCenterInHTML("y", ck) + ".",
			"The right side is the radius squared: " + mathfmt.MathHTML(mathfmt.NumHTML(radius)+"² = "+mathfmt.NumHTML(radius*radius)) + ", not " + mathfmt.MathHTML(mathfmt.NumHTML(radius)) + ".",
			"So the equation is " + mathfmt.MathHTML(circleEquationHTML(ch, ck, radius*radius)) + "." + figures.Figure(circleFigureSVG(ch, ck, float64(radius), true), ""),
		}
		return circleEquationAnswer(p, ch, ck, radius)
	case 2: // complete the square from general form
		ch, ck, radius := randNonZero(r, -5, 5), randNonZero(r, -5, 5), randInt(r, 1, 6)
		D, E, F := -2*ch, -2*ck, ch*ch+ck*ck-radius*radius
		askCenter := r.IntN(2) == 0
		what := "radius"
		if askCenter {
			what = "center"
		}
		general := x + "² + " + y + "²" + mathfmt.SignedNumHTML(D) + x + mathfmt.SignedNumHTML(E) + y
		if F != 0 {
			general += mathfmt.SignedNumHTML(F)
		}
		general += " = 0"
		completeOne := func(name string, coef, shift int) string {
			v := mathfmt.VarHTML(name)
			return "For " + mathfmt.MathHTML(v+"²"+mathfmt.SignedNumHTML(coef)+v) + ": half of " + mathfmt.MathHTML(mathfmt.NumHTML(coef)) + " is " + mathfmt.MathHTML(mathfmt.NumHTML(coef/2)) + ", and " + mathfmt.MathHTML(mathfmt.NumInParensHTML(coef/2)+"² = "+mathfmt.NumHTML(shift*shift)) + ". Adding it makes a perfect square: " +
				mathfmt.MathHTML(v+"²"+mathfmt.SignedNumHTML(coef)+v+" + "+mathfmt.NumHTML(shift*shift)+" = "+shiftedSquareHTML(name, shift)) + "."
		}
		p.Prompt = "Find the " + what + " of the circle " + mathfmt.MathHTML(general) + "."
		p.Steps = []string{
			"This isn't in " + glossary.Term("circle_standard_form") + " yet, so " + glossary.Term("complete_square", "complete the square") + " for " + mathfmt.MathHTML(x) + " and for " + mathfmt.MathHTML(y) + ". First group the " + mathfmt.MathHTML(x) + "-terms and the " + mathfmt.MathHTML(y) + "-terms, and move the plain number to the right side: " +
				mathfmt.MathHTML("("+x+"²"+mathfmt.SignedNumHTML(D)+x+") + ("+y+"²"+mathfmt.SignedNumHTML(E)+y+") = "+mathfmt.NumHTML(-F)) + ".",
			completeOne("x", D, ch),
			completeOne("y", E, ck),
			"Whatever you add to the left side you must add to the right side too: " + mathfmt.MathHTML(mathfmt.NumHTML(-F)+" + "+mathfmt.NumHTML(ch*ch)+" + "+mathfmt.NumHTML(ck*ck)+" = "+mathfmt.NumHTML(radius*radius)) + ". So " + mathfmt.MathHTML(circleEquationHTML(ch, ck, radius*radius)) + ".",
			"Read it off: the center is " + mathfmt.MathHTML(mathfmt.PointHTML(ch, ck)) + " (the signs flip from the brackets) and the radius is " + mathfmt.MathHTML(mathfmt.SqrtHTML(mathfmt.NumHTML(radius*radius))+" = "+mathfmt.NumHTML(radius)) + "." +
				figures.Figure(circleFigureSVG(ch, ck, float64(radius), true), ""),
		}
		return circleAnswer(p, ch, ck, radius*radius, askCenter)
	default: // the equation of the circle shown
		ch, ck, radius := randInt(r, -4, 4), randInt(r, -4, 4), randInt(r, 2, 4)
		for ch == 0 && ck == 0 {
			ch, ck = randInt(r, -4, 4), randInt(r, -4, 4)
		}
		p.Prompt = "Write the equation of the circle shown. Its center is marked with a dot." + figures.Figure(circleFigureSVG(ch, ck, float64(radius), false), "")
		p.Steps = []string{
			"Read the center from the grid: the dot is at " + mathfmt.MathHTML(mathfmt.PointHTML(ch, ck)) + ".",
			"Count the radius: from the center straight across to the circle is " + strconv.Itoa(radius) + " squares, so " + mathfmt.MathHTML(rv+" = "+strconv.Itoa(radius)) + "." + figures.Figure(circleFigureSVG(ch, ck, float64(radius), true), ""),
			standardStep + " Put in the center and the radius squared, " + mathfmt.MathHTML(mathfmt.NumHTML(radius)+"² = "+mathfmt.NumHTML(radius*radius)) + ": " + mathfmt.MathHTML(circleEquationHTML(ch, ck, radius*radius)) + ".",
		}
		return circleEquationAnswer(p, ch, ck, radius)
	}
}

// conicTerm writes one term of a general-form conic equation, such as
// " − 4x²", leaving out zero terms; first says whether it starts the equation.
func conicTerm(coef int, name string, first bool) string {
	if coef == 0 {
		return ""
	}
	var s string
	switch {
	case first && coef < 0:
		s = "−"
	case !first && coef < 0:
		s = " − "
	case !first:
		s = " + "
	}
	a := mathfmt.AbsInt(coef)
	if a != 1 || name == "" {
		s += strconv.Itoa(a)
	}
	return s + name
}

// conicGeneralHTML writes Ax² + Cy² + Dx + Ey + F = 0.
func conicGeneralHTML(A, C, D, E, F int) string {
	x, y := mathfmt.VarHTML("x"), mathfmt.VarHTML("y")
	var b strings.Builder
	first := true
	for _, t := range []struct {
		c    int
		name string
	}{{A, x + "²"}, {C, y + "²"}, {D, x}, {E, y}, {F, ""}} {
		if t.c == 0 {
			continue
		}
		b.WriteString(conicTerm(t.c, t.name, first))
		first = false
	}
	return b.String() + " = 0"
}

// conicFraction writes a squared term over a number, such as (x − 1)²/9.
func conicFraction(name string, shift, denom int) string {
	if denom == 1 {
		return shiftedSquareHTML(name, shift)
	}
	return mathfmt.StackedFractionHTML(shiftedSquareHTML(name, shift), mathfmt.NumHTML(denom))
}

// leadingCoefHTML writes a coefficient in front of brackets: "", "−", "2".
func leadingCoefHTML(a int) string {
	switch a {
	case 1:
		return ""
	case -1:
		return "−"
	}
	return mathfmt.NumHTML(a)
}

// parabolaStandardHTML writes y = a(x − h)² + k, or x = a(y − k)² + h when sideways.
func parabolaStandardHTML(a, h, k int, sideways bool) string {
	if sideways {
		s := mathfmt.VarHTML("x") + " = " + leadingCoefHTML(a) + shiftedSquareHTML("y", k)
		if h != 0 {
			s += mathfmt.SignedNumHTML(h)
		}
		return s
	}
	s := mathfmt.VarHTML("y") + " = " + leadingCoefHTML(a) + shiftedSquareHTML("x", h)
	if k != 0 {
		s += mathfmt.SignedNumHTML(k)
	}
	return s
}

// parabolaFigureSVG graphs a parabola (opening up/down, or sideways) with its vertex marked.
func parabolaFigureSVG(a, h, k int, sideways bool) string {
	pl := conicParabolaPlane(a, h, k, sideways)
	pos := "se"
	switch {
	case sideways && a > 0:
		pos = "w"
	case sideways:
		pos = "e"
	case a < 0:
		pos = "ne"
	}
	pl.Point(float64(h), float64(k), "vertex "+coordText(h, k), pos)
	return pl.SVG("graph of a parabola with its vertex marked")
}

// ellipseFigureSVG graphs an ellipse with its center and the ends of both axes marked.
func ellipseFigureSVG(h, k, a, b int) string {
	hf, kf, af, bf := float64(h), float64(k), float64(a), float64(b)
	pl := conicPlane(hf-af, hf+af, kf-bf, kf+bf)
	if a >= b {
		pl.Segment(hf-af, kf, hf+af, kf, figures.PenSecond)
	} else {
		pl.Segment(hf, kf-bf, hf, kf+bf, figures.PenSecond)
	}
	pl.Ellipse(hf, kf, af, bf, figures.PenMain)
	pl.Point(hf+af, kf, "", "").Point(hf-af, kf, "", "").Point(hf, kf+bf, "", "").Point(hf, kf-bf, "", "")
	pos := "n" // off the major axis: above a horizontal one, beside a vertical one
	if b > a {
		pos = "e"
	}
	pl.Point(hf, kf, "center "+coordText(h, k), pos)
	return pl.SVG("ellipse with its center and axes marked")
}

// conicKind describes one of the four conic sections for the identify problem.
type conicKind struct {
	name, word, glossaryKey string
}

var conicKinds = []conicKind{
	{"Parabola", "parabola", "parabola"},
	{"Circle", "circle", "circle"},
	{"Ellipse", "ellipse", "conic_ellipse"},
	{"Hyperbola", "hyperbola", "conic_hyperbola"},
}

// GenConics makes conic section problems: identify the conic from its
// equation, find a parabola's vertex, or read an ellipse's center and axes.
func GenConics(r *rand.Rand) Problem {
	switch r.IntN(3) {
	case 0:
		return identifyConic(r)
	case 1:
		return parabolaVertexConic(r)
	default:
		return ellipseFeatures(r)
	}
}

// identifyConic asks which conic an equation (standard or general form) describes.
func identifyConic(r *rand.Rand) Problem {
	kind := r.IntN(4)
	general := r.IntN(2) == 0
	h, k := randInt(r, -3, 3), randInt(r, -3, 3)
	x, y := mathfmt.VarHTML("x"), mathfmt.VarHTML("y")
	var equation, rule, caption string
	var picture *figures.Plane
	switch kind {
	case 0: // parabola
		a := pickOne(r, 1, -1, 2, -2)
		sideways := r.IntN(2) == 0
		equation = parabolaStandardHTML(a, h, k, sideways)
		if general {
			if sideways {
				equation = conicGeneralHTML(0, a, -1, -2*a*k, a*k*k+h)
				rule = "Only " + mathfmt.MathHTML(y) + " is squared; there is an " + mathfmt.MathHTML(x) + " but no " + mathfmt.MathHTML(x+"²") + "."
			} else {
				equation = conicGeneralHTML(a, 0, -2*a*h, -1, a*h*h+k)
				rule = "Only " + mathfmt.MathHTML(x) + " is squared; there is a " + mathfmt.MathHTML(y) + " but no " + mathfmt.MathHTML(y+"²") + "."
			}
		} else {
			rule = "Only one variable is squared: " + map[bool]string{true: mathfmt.MathHTML(y), false: mathfmt.MathHTML(x)}[sideways] + " has a square, the other doesn't."
		}
		rule += " One squared variable means a " + glossary.Term("parabola") + "."
		caption = "A parabola: one U-shaped curve" + map[bool]string{true: " opening sideways, because y is the squared variable.", false: "."}[sideways]
		picture = conicParabolaPlane(a, h, k, sideways)
	case 1: // circle
		radius := randInt(r, 2, 4)
		equation = circleEquationHTML(h, k, radius*radius)
		rule = "Both " + mathfmt.MathHTML(x) + " and " + mathfmt.MathHTML(y) + " are squared, added, and have the same coefficient (both squares are just added with nothing in front)."
		if general {
			m := pickOne(r, 1, 2)
			equation = conicGeneralHTML(m, m, -2*h*m, -2*k*m, m*(h*h+k*k-radius*radius))
			rule = "Both " + mathfmt.MathHTML(x+"²") + " and " + mathfmt.MathHTML(y+"²") + " appear with the same sign and the same coefficient (" + strconv.Itoa(m) + ")."
		}
		rule += " Same coefficients on both squares means a " + glossary.Term("circle") + ": it stretches equally in every direction."
		caption = "A circle: the same distance from the center in every direction."
		picture = conicPlane(float64(h-radius), float64(h+radius), float64(k-radius), float64(k+radius))
		picture.Ellipse(float64(h), float64(k), float64(radius), float64(radius), figures.PenMain)
	case 2: // ellipse
		a := randInt(r, 2, 5)
		b := randInt(r, 2, 5)
		for b == a {
			b = randInt(r, 2, 5)
		}
		equation = conicFraction("x", h, a*a) + " + " + conicFraction("y", k, b*b) + " = 1"
		rule = "Both squares are added (same sign), but they are divided by different numbers, " + strconv.Itoa(a*a) + " and " + strconv.Itoa(b*b) + "."
		if general {
			equation = conicGeneralHTML(b*b, a*a, -2*b*b*h, -2*a*a*k, b*b*h*h+a*a*k*k-a*a*b*b)
			rule = "Both " + mathfmt.MathHTML(x+"²") + " and " + mathfmt.MathHTML(y+"²") + " appear with the same sign, but with different coefficients (" + strconv.Itoa(b*b) + " and " + strconv.Itoa(a*a) + ")."
		}
		rule += " Same sign but different sizes means an " + glossary.Term("conic_ellipse") + ": a circle stretched more one way than the other."
		caption = "An ellipse: an oval, wider than it is tall or taller than it is wide."
		picture = conicPlane(float64(h-a), float64(h+a), float64(k-b), float64(k+b))
		picture.Ellipse(float64(h), float64(k), float64(a), float64(b), figures.PenMain)
	default: // hyperbola
		a, b := randInt(r, 1, 3), randInt(r, 1, 3)
		sideways := r.IntN(2) == 0
		if sideways {
			equation = conicFraction("x", h, a*a) + " − " + conicFraction("y", k, b*b) + " = 1"
		} else {
			equation = conicFraction("y", k, b*b) + " − " + conicFraction("x", h, a*a) + " = 1"
		}
		rule = "Both variables are squared, but one square is subtracted: the squares have opposite signs."
		if general {
			if sideways {
				equation = conicGeneralHTML(b*b, -a*a, -2*b*b*h, 2*a*a*k, b*b*h*h-a*a*k*k-a*a*b*b)
			} else {
				equation = conicGeneralHTML(-b*b, a*a, 2*b*b*h, -2*a*a*k, a*a*k*k-b*b*h*h-a*a*b*b)
			}
			rule = "Both " + mathfmt.MathHTML(x+"²") + " and " + mathfmt.MathHTML(y+"²") + " appear, but with opposite signs."
		}
		rule += " Opposite signs on the squares means a " + glossary.Term("conic_hyperbola") + ": two separate branches."
		caption = "A hyperbola: two mirror-image branches that bend away from each other, hugging the dashed guide lines."
		picture = conicPlane(float64(h-a-3), float64(h+a+3), float64(k-b-3), float64(k+b+3))
		picture.Hyperbola(float64(h), float64(k), float64(a), float64(b), sideways, true, figures.PenMain)
	}
	var p Problem
	p.Prompt = "Which " + glossary.Term("conic_section") + " does this equation describe: a parabola, circle, ellipse or hyperbola? " + mathfmt.MathHTML(equation)
	p.Steps = []string{
		"To tell the four " + glossary.Term("conic_section", "conic sections") + " apart, look only at the squared terms, " + mathfmt.MathHTML(x+"²") + " and " + mathfmt.MathHTML(y+"²") + ": one squared variable → parabola; both, same sign and same coefficient → circle; both, same sign, different coefficients → ellipse; opposite signs → hyperbola.",
		rule,
		"So it's a " + conicKinds[kind].word + "." + figures.Figure(picture.SVG("graph of the "+conicKinds[kind].word), caption),
	}
	var wrong, vocabulary []string
	for i, c := range conicKinds {
		vocabulary = append(vocabulary, c.word)
		if i != kind {
			wrong = append(wrong, c.word)
		}
	}
	accepted := []string{conicKinds[kind].word}
	return wordAnswer(p, conicKinds[kind].name, accepted, wrong, vocabulary)
}

// conicParabolaPlane returns a plane with a parabola drawn on it (no labels).
func conicParabolaPlane(a, h, k int, sideways bool) *figures.Plane {
	hf, kf, af := float64(h), float64(k), float64(a)
	if sideways {
		pl := conicPlane(math.Min(hf, hf+4*math.Copysign(1, af)), math.Max(hf, hf+4*math.Copysign(1, af)), kf-4, kf+4)
		pl.ParametricCurve(func(t float64) float64 { return af*t*t + hf }, func(t float64) float64 { return t + kf }, -12, 12, figures.PenMain)
		return pl
	}
	pl := conicPlane(hf-4, hf+4, math.Min(kf, kf+4*math.Copysign(1, af)), math.Max(kf, kf+4*math.Copysign(1, af)))
	pl.Curve(func(x float64) float64 { return af*(x-hf)*(x-hf) + kf }, figures.PenMain)
	return pl
}

// parabolaVertexConic asks for the vertex of a parabola in vertex form, which
// may open sideways.
func parabolaVertexConic(r *rand.Rand) Problem {
	a := pickOne(r, 1, -1, 2, -2, 3, -3)
	h, k := randInt(r, -5, 5), randInt(r, -5, 5)
	sideways := r.IntN(2) == 0
	x, y := mathfmt.VarHTML("x"), mathfmt.VarHTML("y")
	hv, kv, av := mathfmt.VarHTML("h"), mathfmt.VarHTML("k"), mathfmt.VarHTML("a")
	var p Problem
	p.Prompt = "Find the " + glossary.Term("vertex") + " of the " + glossary.Term("parabola") + " " + mathfmt.MathHTML(parabolaStandardHTML(a, h, k, sideways)) + "."
	p.Hint = "Enter an ordered pair like (2, -3)."
	if sideways {
		dir := "right"
		if a < 0 {
			dir = "left"
		}
		p.Steps = []string{
			"Here " + mathfmt.MathHTML(y) + " is the squared variable, so this parabola opens sideways. Its vertex form is " + mathfmt.MathHTML(x+" = "+av+"("+y+" − "+kv+")² + "+hv) + ", with vertex " + mathfmt.MathHTML("("+hv+", "+kv+")") + ". Watch out: the number added at the end is the " + mathfmt.MathHTML(x) + "-coordinate.",
			readShiftStep("y", "k", k) + " The number added at the end is " + mathfmt.MathHTML(hv+" = "+mathfmt.NumHTML(h)) + ".",
			"The vertex is " + mathfmt.MathHTML(mathfmt.PointHTML(h, k)) + ". Since " + mathfmt.MathHTML(av+" = "+mathfmt.NumHTML(a)) + " is " + signWord(a) + ", it opens to the " + dir + "." + figures.Figure(parabolaFigureSVG(a, h, k, true), "The vertex is the point where the parabola turns around."),
		}
	} else {
		dir := "up"
		if a < 0 {
			dir = "down"
		}
		p.Steps = []string{
			"This is vertex form, " + mathfmt.MathHTML(y+" = "+av+"("+x+" − "+hv+")² + "+kv) + ", whose vertex is " + mathfmt.MathHTML("("+hv+", "+kv+")") + ".",
			readShiftStep("x", "h", h) + " The number added at the end is " + mathfmt.MathHTML(kv+" = "+mathfmt.NumHTML(k)) + ".",
			"The vertex is " + mathfmt.MathHTML(mathfmt.PointHTML(h, k)) + ". Since " + mathfmt.MathHTML(av+" = "+mathfmt.NumHTML(a)) + " is " + signWord(a) + ", it opens " + dir + "." + figures.Figure(parabolaFigureSVG(a, h, k, false), "The vertex is the point where the parabola turns around."),
		}
	}
	p.Kind = KindPoint
	p.Ans.Values = []float64{float64(h), float64(k)}
	p.Canonical = fmt.Sprintf("(%d, %d)", h, k)
	p.Display = mathfmt.MathHTML(mathfmt.PointHTML(h, k))
	return p
}

// ellipseFeatures asks for an ellipse's center or the length of its major or minor axis.
func ellipseFeatures(r *rand.Rand) Problem {
	h, k := randInt(r, -4, 4), randInt(r, -4, 4)
	a := randInt(r, 2, 5)
	b := randInt(r, 2, 5)
	for b == a {
		b = randInt(r, 2, 5)
	}
	x, y := mathfmt.VarHTML("x"), mathfmt.VarHTML("y")
	equation := conicFraction("x", h, a*a) + " + " + conicFraction("y", k, b*b) + " = 1"
	big, small := max(a, b), min(a, b)
	longWay, shortWay := "left and right", "up and down"
	if b > a {
		longWay, shortWay = shortWay, longWay
	}
	reach := "Under " + mathfmt.MathHTML(x) + " is " + mathfmt.MathHTML(strconv.Itoa(a*a)+" = "+strconv.Itoa(a)+"²") + ", so the ellipse reaches " + strconv.Itoa(a) + " units left and right of the center. Under " + mathfmt.MathHTML(y) + " is " +
		mathfmt.MathHTML(strconv.Itoa(b*b)+" = "+strconv.Itoa(b)+"²") + ", so it reaches " + strconv.Itoa(b) + " units up and down."
	var p Problem
	switch r.IntN(3) {
	case 0:
		p.Prompt = "Find the center of the " + glossary.Term("conic_ellipse") + " " + mathfmt.MathHTML(equation) + "."
		p.Steps = []string{
			"An ellipse in standard form, " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("("+x+" − "+mathfmt.VarHTML("h")+")²", mathfmt.VarHTML("a")+"²")+" + "+mathfmt.StackedFractionHTML("("+y+" − "+mathfmt.VarHTML("k")+")²", mathfmt.VarHTML("b")+"²")+" = 1") + ", has its center at " + mathfmt.MathHTML("("+mathfmt.VarHTML("h")+", "+mathfmt.VarHTML("k")+")") + ", just like a circle.",
			readShiftStep("x", "h", h) + " " + readShiftStep("y", "k", k),
			"The center is " + mathfmt.MathHTML(mathfmt.PointHTML(h, k)) + ". " + reach + figures.Figure(ellipseFigureSVG(h, k, a, b), "The center is the middle of the oval; the orange line is the longest way across."),
		}
		return circleAnswer(p, h, k, 0, true)
	default:
		major := r.IntN(2) == 0
		axisName, length, way := "major axis", 2*big, longWay
		explain := "The " + glossary.Term("major_axis") + " is the longest way across the ellipse, through the center. "
		if !major {
			axisName, length, way = "minor axis", 2*small, shortWay
			explain = "The minor axis is the shortest way across the ellipse, through the center (the " + glossary.Term("major_axis") + " is the longest). "
		}
		p.Prompt = "Find the length of the " + axisName + " of the " + glossary.Term("conic_ellipse") + " " + mathfmt.MathHTML(equation) + "."
		p.Steps = []string{
			reach,
			explain + "The ellipse is " + map[bool]string{true: "longer", false: "shorter"}[major] + " " + way + ", where it reaches " + strconv.Itoa(length/2) + " units each side of the center.",
			"The full length is both sides: " + mathfmt.MathHTML("2 · "+strconv.Itoa(length/2)+" = "+strconv.Itoa(length)) + ". (Not " + strconv.Itoa((length/2)*(length/2)) + ": the number under the square is the reach squared.)" +
				figures.Figure(ellipseFigureSVG(h, k, a, b), "The orange line is the major axis, the longest way across. The dots mark how far the ellipse reaches each way."),
		}
		return integerAnswer(p, length)
	}
}
