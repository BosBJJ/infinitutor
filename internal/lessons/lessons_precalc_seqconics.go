package lessons

// Lessons for Sequences (arithmetic and geometric) and Conic Sections
// (circles, parabolas, ellipses, hyperbolas).

import (
	"github.com/BosBJJ/infinitutor/internal/figures"
	"github.com/BosBJJ/infinitutor/internal/glossary"
	"github.com/BosBJJ/infinitutor/internal/mathfmt"
)

func init() {
	varY, varN, varD, varR := mathfmt.VarHTML("y"), mathfmt.VarHTML("n"), mathfmt.VarHTML("d"), mathfmt.VarHTML("r")
	varH, varK := mathfmt.VarHTML("h"), mathfmt.VarHTML("k")
	sub := func(s string) string { return "<sub>" + s + "</sub>" }
	termN, term1 := mathfmt.VarHTML("a")+sub(varN), mathfmt.VarHTML("a")+sub("1")
	arithFormula := mathfmt.MathHTML(termN + " = " + term1 + " + (" + varN + " − 1)" + varD)
	geomFormula := mathfmt.MathHTML(termN + " = " + term1 + " · " + varR + mathfmt.SuperscriptHTML(varN+" − 1"))
	circleForm := mathfmt.MathHTML("(" + varX + " − " + varH + ")² + (" + varY + " − " + varK + ")² = " + varR + "²")

	registerLessons(map[string]Lesson{
		"arith_seq": {
			Words: []string{"sequence", "seq_term", "arithmetic_sequence", "common_difference", "seq_sum"},
			Idea: "A " + glossary.Term("sequence") + " is a list of numbers that follows a rule. In an " + glossary.Term("arithmetic_sequence") + " you add the same number every time, the " + glossary.Term("common_difference") + " " + mathfmt.MathHTML(varD) + ". " +
				"The " + varN + "th " + glossary.Term("seq_term", "term") + " is " + arithFormula + ".",
			Figures: []string{
				figures.Figure(figures.SequenceDots([]float64{2, 5, 8, 11, 14, 17}, []string{"+3", "+3", "+3", "+3", "+3"}, "the sequence 2, 5, 8, 11, 14, 17"),
					"2, 5, 8, 11, … adds 3 every time. Equal steps put the dots on a straight line, with slope 3."),
				figures.Figure(figures.SequenceDots([]float64{10, 7, 4, 1, -2, -5}, []string{"−3", "−3", "−3", "−3", "−3"}, "the sequence 10, 7, 4, 1, −2, −5"),
					"10, 7, 4, 1, … adds −3 every time: the common difference is negative and the dots go downhill."),
			},
			Why: "Write the terms out: " + mathfmt.MathHTML(term1+" = 2") + ", then " + mathfmt.MathHTML("2 + 3") + ", then " + mathfmt.MathHTML("2 + 3 + 3") + ", then " + mathfmt.MathHTML("2 + 3 + 3 + 3") + ". The 4th term has three 3s added, one fewer than its position. " +
				"So the " + varN + "th term has " + mathfmt.MathHTML(varN+" − 1") + " copies of " + mathfmt.MathHTML(varD) + " added to the first term: the 20th term of 2, 5, 8, … is " + mathfmt.MathHTML("2 + 19 · 3 = 59") + ". " +
				"To add up the terms, pair them from the outside in: first + last is the same as second + second-to-last, so the sum of the first " + varN + " terms is " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(varN+"("+term1+" + "+termN+")", "2")) + ".",
			Method: []string{
				"<b>Find " + mathfmt.MathHTML(varD) + ":</b> subtract a term from the next one: " + mathfmt.MathHTML(varD+" = "+mathfmt.VarHTML("a")+sub("2")+" − "+term1) + ". Check one more pair to be sure it's arithmetic.",
				"<b>Any term:</b> put " + mathfmt.MathHTML(term1) + ", " + mathfmt.MathHTML(varD) + " and " + mathfmt.MathHTML(varN) + " into " + arithFormula + ". Multiply before adding.",
				"<b>A formula:</b> put in " + mathfmt.MathHTML(term1) + " and " + mathfmt.MathHTML(varD) + ", then " + glossary.Term("distribute", "distribute") + " to tidy it: " + mathfmt.MathHTML("2 + ("+varN+" − 1)3 = 3"+varN+" − 1") + ".",
				"<b>Two terms far apart:</b> from term " + mathfmt.MathHTML(mathfmt.VarHTML("i")) + " to term " + mathfmt.MathHTML(mathfmt.VarHTML("j")) + " is " + mathfmt.MathHTML(mathfmt.VarHTML("j")+" − "+mathfmt.VarHTML("i")) + " steps of " + mathfmt.MathHTML(varD) + ", so divide the difference of the terms by the number of steps.",
				"<b>A sum:</b> find the last term, then use " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(varN+"(first + last)", "2")) + ".",
			},
			Tip: "The most common slip is using " + mathfmt.MathHTML(varN) + " instead of " + mathfmt.MathHTML(varN+" − 1") + ". Test your formula with " + mathfmt.MathHTML(varN+" = 1") + ": it must give back the first term.",
		},
		"geom_seq": {
			Words: []string{"sequence", "geometric_sequence", "common_ratio", "seq_sum", "infinite_sum"},
			Idea: "In a " + glossary.Term("geometric_sequence") + " you multiply by the same number every time, the " + glossary.Term("common_ratio") + " " + mathfmt.MathHTML(varR) + ". " +
				"The " + varN + "th term is " + geomFormula + ".",
			Figures: []string{
				figures.Figure(figures.SequenceDots([]float64{1, 2, 4, 8, 16, 32}, []string{"×2", "×2", "×2", "×2", "×2"}, "the sequence 1, 2, 4, 8, 16, 32"),
					"1, 2, 4, 8, … doubles every time. The steps get bigger and bigger, so the dots curve upward instead of making a line."),
				figures.Figure(figures.SequenceDots([]float64{16, 8, 4, 2, 1, 0.5}, []string{"×1/2", "×1/2", "×1/2", "×1/2", "×1/2"}, "the sequence 16, 8, 4, 2, 1, 0.5"),
					"16, 8, 4, 2, … halves every time (r = 1/2). The terms shrink toward 0 but never reach it."),
			},
			Why: "Write the terms out: " + mathfmt.MathHTML("3") + ", then " + mathfmt.MathHTML("3 · 2") + ", then " + mathfmt.MathHTML("3 · 2 · 2") + ", then " + mathfmt.MathHTML("3 · 2 · 2 · 2 = 3 · 2³") + ". The 4th term has been multiplied by 2 three times, one fewer than its position, so the " + varN + "th term is " + mathfmt.MathHTML("3 · 2"+mathfmt.SuperscriptHTML(varN+" − 1")) + ". " +
				"When " + mathfmt.MathHTML(varR) + " is between −1 and 1 the terms shrink, and adding them forever settles on a number: " + mathfmt.MathHTML("1 + ½ + ¼ + ⅛ + …") + " creeps up to 2, which is " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(term1, "1 − "+varR)+" = "+mathfmt.StackedFractionHTML("1", "1 − ½")+" = 2") + ".",
			Method: []string{
				"<b>Find " + mathfmt.MathHTML(varR) + ":</b> divide a term by the one before it: " + mathfmt.MathHTML(varR+" = "+mathfmt.VarHTML("a")+sub("2")+" ÷ "+term1) + ". It can be negative (the signs flip back and forth) or a fraction (the terms shrink).",
				"<b>Any term:</b> use " + geomFormula + ". Do the power first, then multiply by " + mathfmt.MathHTML(term1) + ".",
				"<b>Two terms far apart:</b> from the 2nd term to the 5th you multiply by " + mathfmt.MathHTML(varR) + " three times, so divide the terms to get " + mathfmt.MathHTML(varR+"³") + " and take the cube root.",
				"<b>Sum of the first " + varN + " terms:</b> " + mathfmt.MathHTML(mathfmt.VarHTML("S")+sub(varN)+" = "+mathfmt.StackedFractionHTML(term1+"(1 − "+varR+mathfmt.SuperscriptHTML(varN)+")", "1 − "+varR)) + ".",
				"<b>Infinite sum</b> (only when " + mathfmt.MathHTML("−1 < "+varR+" < 1") + "): " + mathfmt.MathHTML(mathfmt.VarHTML("S")+" = "+mathfmt.StackedFractionHTML(term1, "1 − "+varR)) + ".",
			},
			Tip: "In " + geomFormula + " the power belongs to " + mathfmt.MathHTML(varR) + " only. Don't multiply " + mathfmt.MathHTML(term1+" · "+varR) + " first: " + mathfmt.MathHTML("3 · 2³ = 24") + ", but " + mathfmt.MathHTML("6³ = 216") + ".",
		},
		"circle_eq": {
			Words:   []string{"circle", "circle_radius", "circle_standard_form", "complete_square"},
			Idea:    "A " + glossary.Term("circle") + " is every point the same distance, the " + glossary.Term("circle_radius") + " " + mathfmt.MathHTML(varR) + ", from its center " + mathfmt.MathHTML("("+varH+", "+varK+")") + ". Its equation in " + glossary.Term("circle_standard_form") + " is " + circleForm + ".",
			Figures: []string{circleLessonFigure()},
			Why: "Take any point " + mathfmt.MathHTML("("+varX+", "+varY+")") + " on the circle. It is " + mathfmt.MathHTML(varX+" − "+varH) + " across from the center and " + mathfmt.MathHTML(varY+" − "+varK) + " up, and those two sides make a right triangle whose long side is the radius. " +
				"The Pythagorean theorem says across² + up² = radius², which is exactly " + circleForm + ". " +
				"For the circle with center " + mathfmt.MathHTML("(2, −1)") + " and radius 3, that's " + mathfmt.MathHTML("("+varX+" − 2)² + ("+varY+" + 1)² = 9") + ".",
			Method: []string{
				"<b>Center:</b> read " + mathfmt.MathHTML(varH) + " and " + mathfmt.MathHTML(varK) + " from the brackets, flipping the signs: " + mathfmt.MathHTML("("+varX+" − 2)²") + " means " + mathfmt.MathHTML(varH+" = 2") + ", and " + mathfmt.MathHTML("("+varY+" + 1)²") + " means " + mathfmt.MathHTML(varK+" = −1") + ".",
				"<b>Radius:</b> the right side is " + mathfmt.MathHTML(varR+"²") + ", so take its square root: " + mathfmt.MathHTML("= 9") + " means " + mathfmt.MathHTML(varR+" = 3") + ".",
				"<b>Writing the equation:</b> put the center into the brackets with the signs flipped, and square the radius on the right.",
				"<b>Not in standard form</b> (like " + mathfmt.MathHTML(varX+"² + "+varY+"² − 4"+varX+" + 2"+varY+" − 4 = 0") + "): group the " + mathfmt.MathHTML(varX) + "-terms and the " + mathfmt.MathHTML(varY) + "-terms, move the number across, and " + glossary.Term("complete_square", "complete the square") + " for each: add (half the middle number)² to both sides.",
			},
			Tip: "Two classic mistakes: forgetting the sign flip (" + mathfmt.MathHTML("("+varX+" + 3)²") + " is centered at " + mathfmt.MathHTML(varX+" = −3") + "), and forgetting to square the radius (radius 5 means " + mathfmt.MathHTML("= 25") + ", not " + mathfmt.MathHTML("= 5") + "). Type an equation like (x - 2)^2 + (y + 3)^2 = 25; any equivalent form, even multiplied out, counts.",
		},
		"conics": {
			Words:   []string{"conic_section", "parabola", "circle", "conic_ellipse", "conic_hyperbola", "major_axis"},
			Idea:    "The four " + glossary.Term("conic_section", "conic sections") + " are the " + glossary.Term("parabola") + ", " + glossary.Term("circle") + ", " + glossary.Term("conic_ellipse") + " and " + glossary.Term("conic_hyperbola") + ". You can tell them apart from the squared terms in the equation.",
			Figures: conicsLessonFigures(),
			Why: "A squared term is what makes a graph bend. With only " + mathfmt.MathHTML(varX+"²") + " you get one bend, a U: a parabola. With " + mathfmt.MathHTML(varX+"²") + " and " + mathfmt.MathHTML(varY+"²") + " added, the curve closes up into a loop: a circle if both are weighted the same, an ellipse if one is weighted more. " +
				"With one squared term subtracted, the curve can't close, so it splits into two branches: a hyperbola. Example: " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(varX+"²", "9")+" + "+mathfmt.StackedFractionHTML(varY+"²", "4")+" = 1") + " has both squares added but divided by different numbers, so it's an ellipse. It reaches 3 left and right (√9) and 2 up and down (√4).",
			Method: []string{
				"<b>Identify:</b> look only at " + mathfmt.MathHTML(varX+"²") + " and " + mathfmt.MathHTML(varY+"²") + ". One of them → parabola. Both, same sign, same coefficient → circle. Both, same sign, different coefficients → ellipse. Opposite signs → hyperbola.",
				"<b>Parabola vertex:</b> in " + mathfmt.MathHTML(varY+" = "+mathfmt.VarHTML("a")+"("+varX+" − "+varH+")² + "+varK) + " the vertex is " + mathfmt.MathHTML("("+varH+", "+varK+")") + ". In " + mathfmt.MathHTML(varX+" = "+mathfmt.VarHTML("a")+"("+varY+" − "+varK+")² + "+varH) + " it opens sideways and the vertex is still " + mathfmt.MathHTML("("+varH+", "+varK+")") + ": the number added at the end is the " + mathfmt.MathHTML(varX) + "-coordinate.",
				"<b>Ellipse:</b> in " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("("+varX+" − "+varH+")²", mathfmt.VarHTML("a")+"²")+" + "+mathfmt.StackedFractionHTML("("+varY+" − "+varK+")²", mathfmt.VarHTML("b")+"²")+" = 1") + " the center is " + mathfmt.MathHTML("("+varH+", "+varK+")") + "; it reaches " + mathfmt.MathHTML(mathfmt.VarHTML("a")) + " left and right and " + mathfmt.MathHTML(mathfmt.VarHTML("b")) + " up and down.",
				"<b>Axis lengths:</b> the " + glossary.Term("major_axis") + " (longest way across) is 2 × the bigger reach; the minor axis is 2 × the smaller one.",
			},
			Tip: "The numbers under the squares are reaches <i>squared</i>: under " + mathfmt.MathHTML(varX+"²") + " a 25 means a reach of 5, so the ellipse is 10 wide, not 25 or 50. To name a conic, type the word: parabola, circle, ellipse or hyperbola.",
		},
	})
}

// circleLessonFigure shows a circle with its center, a radius, and the right
// triangle behind the standard-form equation.
func circleLessonFigure() string {
	pl := figures.NewPlane(-3, 7, -6, 4)
	pl.Ellipse(2, -1, 3, 3, figures.PenMain)
	const px, py = 2 + 3*0.6, -1 + 3*0.8 // a point on the circle: across 1.8, up 2.4
	pl.Segment(2, -1, px, -1, figures.PenRun)
	pl.Segment(px, -1, px, py, figures.PenRise)
	pl.Segment(2, -1, px, py, figures.PenSecond)
	pl.Label(2.9, -1.1, "x − 2", "s")
	pl.Label(px, 0.9, "y + 1", "e")
	pl.Label(1.5, 0.6, "r = 3", "nw")
	pl.Point(px, py, "(x, y)", "ne")
	pl.Point(2, -1, "center (2, −1)", "sw")
	return figures.Figure(pl.SVG("circle with center (2, −1) and radius 3"),
		"Every point on the circle is 3 from the center. Across² + up² = 3², so (x − 2)² + (y + 1)² = 9.")
}

// conicsLessonFigures draws the four conic sections side by side, each with a
// typical equation.
func conicsLessonFigures() []string {
	parabola := figures.NewPlane(-5, 5, -2, 8)
	parabola.Curve(func(x float64) float64 { return x*x/2 - 1 }, figures.PenMain)
	parabola.Point(0, -1, "vertex (0, −1)", "se")
	circle := figures.NewPlane(-5, 5, -5, 5)
	circle.Ellipse(0, 0, 3, 3, figures.PenMain)
	circle.Point(0, 0, "", "")
	ellipse := figures.NewPlane(-5, 5, -5, 5)
	ellipse.Segment(-4, 0, 4, 0, figures.PenSecond)
	ellipse.Ellipse(0, 0, 4, 2, figures.PenMain)
	ellipse.Point(0, 0, "", "")
	hyperbola := figures.NewPlane(-6, 6, -6, 6)
	hyperbola.Hyperbola(0, 0, 2, 2, true, true, figures.PenMain)
	return []string{
		figures.Figure(parabola.SVG("a parabola"), "Parabola, y = ½x² − 1: only x is squared. One U-shaped curve."),
		figures.Figure(circle.SVG("a circle"), "Circle, x² + y² = 9: both squared, same coefficient. Radius 3 in every direction."),
		figures.Figure(ellipse.SVG("an ellipse"), "Ellipse, x²/16 + y²/4 = 1: both added, different numbers. It reaches 4 sideways and 2 up and down; the orange major axis is 8 long."),
		figures.Figure(hyperbola.SVG("a hyperbola"), "Hyperbola, x²/4 − y²/4 = 1: one square is subtracted. Two branches that approach the dashed lines."),
	}
}
