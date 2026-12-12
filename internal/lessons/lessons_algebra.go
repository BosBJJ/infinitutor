package lessons

// Lessons for Lines & Systems, Polynomials & Rational Expressions, and Quadratics.

import (
	"github.com/BosBJJ/infinitutor/internal/figures"
	"github.com/BosBJJ/infinitutor/internal/glossary"
	"github.com/BosBJJ/infinitutor/internal/mathfmt"
)

func init() {
	varY := mathfmt.VarHTML("y")
	varM := mathfmt.VarHTML("m")
	varB := mathfmt.VarHTML("b")
	varA := mathfmt.VarHTML("a")
	varC := mathfmt.VarHTML("c")
	xSquared := mathfmt.VarPowerHTML("x", 2)
	slopeInterceptFormHTML := mathfmt.MathHTML(varY + " = " + varM + varX + " + " + varB)
	standardQuadraticHTML := mathfmt.MathHTML(varA + xSquared + " + " + varB + varX + " + " + varC)
	discriminantHTML := mathfmt.MathHTML(varB + mathfmt.SuperscriptHTML("2") + " − 4" + varA + varC)
	vertexXFormulaHTML := mathfmt.MathHTML(varX + " = " + mathfmt.StackedFractionHTML("−"+varB, "2"+varA))

	registerLessons(map[string]Lesson{
		// ---------- Lines & Systems ----------
		"slope_points": {
			Words:   []string{"slope", "ordered_pair", "difference"},
			Idea:    "The " + glossary.Term("slope") + " of a line is a number that says how steep it is: how much " + mathfmt.MathHTML(varY) + " goes up (or down) each time " + mathfmt.MathHTML(varX) + " goes up by 1.",
			Figures: slopeFromTwoPointsLessonFigures(),
			Why: "Slope compares two changes: the change in height divided by the change in sideways position. From " + mathfmt.MathHTML(mathfmt.PointHTML(1, 2)) + " to " + mathfmt.MathHTML(mathfmt.PointHTML(3, 8)) +
				", " + mathfmt.MathHTML(varY) + " grows by " + mathfmt.MathHTML("8 − 2 = 6") + " while " + mathfmt.MathHTML(varX) + " grows by " + mathfmt.MathHTML("3 − 1 = 2") + ". So " + mathfmt.MathHTML(varY) + " grows 3 for every 1 step of " + mathfmt.MathHTML(varX) + ": the slope is " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("6", "2")+" = 3") + ".",
			Method: []string{
				"Each point is written " + mathfmt.MathHTML("("+varX+", "+varY+")") + ": the first number is " + mathfmt.MathHTML(varX) + ", the second is " + mathfmt.MathHTML(varY) + ". Call one point the first and the other the second.",
				"Change in " + mathfmt.MathHTML(varY) + ": second " + mathfmt.MathHTML(varY) + " minus first " + mathfmt.MathHTML(varY) + ". This goes on top.",
				"Change in " + mathfmt.MathHTML(varX) + ": second " + mathfmt.MathHTML(varX) + " minus first " + mathfmt.MathHTML(varX) + ". This goes on the bottom. Use the same order as on top.",
				"Divide and simplify the fraction. Subtracting a negative number means adding: " + mathfmt.MathHTML("5 − (−2) = 7") + ".",
			},
			Tip: "Positive slope: the line goes uphill left to right. Negative: downhill. Zero: flat.",
		},
		"slope_graph": {
			Words:   []string{"slope", "rise_run", "negative"},
			Idea:    "On a graph you can find the " + glossary.Term("slope") + " by counting squares: " + glossary.Term("rise_run") + ", how far up or down divided by how far right.",
			Figures: slopeDirectionLessonFigures(),
			Why:     "Slope is the change in height divided by the change in sideways position, and on a grid you can count both. If you move 2 squares right and the line rises 4 squares, it rises " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("4", "2")+" = 2") + " for every 1 square right, so the slope is 2.",
			Method: []string{
				"Find two points where the line passes exactly through a grid corner (the marked dots are good choices).",
				"Start at the left point. Count how many squares up or down you go to reach the height of the right point. That is the rise: up is positive, down is negative.",
				"Count how many squares right you go. That is the run (always positive when you go left to right).",
				"Slope = rise ÷ run. Simplify the fraction.",
			},
			Tip: "Look at the line before you count: going downhill from left to right means the slope must be negative.",
		},
		"line_eq": {
			Words:   []string{"slope_intercept", "slope", "y_intercept"},
			Idea:    "Every slanted line can be written as " + slopeInterceptFormHTML + ". This is called " + glossary.Term("slope_intercept") + ". To write it, you need two numbers: the " + glossary.Term("slope") + " " + mathfmt.MathHTML(varM) + " and the " + glossary.Term("y_intercept") + " " + mathfmt.MathHTML(varB) + ".",
			Figures: slopeInterceptLessonFigures(),
			Why: "The slope " + mathfmt.MathHTML(varM) + " says how steep the line is, but many lines share the same steepness. " + mathfmt.MathHTML(varB) + " says where the line crosses the " + mathfmt.MathHTML(varY) + "-axis, which picks out the one you want. Example: the line through " + mathfmt.MathHTML(mathfmt.PointHTML(0, 1)) + " and " + mathfmt.MathHTML(mathfmt.PointHTML(2, 7)) +
				" has slope " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("6", "2")+" = 3") + " and crosses the axis at 1, so it's " + mathfmt.MathHTML(varY+" = 3"+varX+" + 1") + ".",
			Method: []string{
				"Find the slope " + mathfmt.MathHTML(varM) + ": change in " + mathfmt.MathHTML(varY) + " divided by change in " + mathfmt.MathHTML(varX) + ".",
				"Put the slope and one of the points into " + slopeInterceptFormHTML + ". The point gives you a value for " + mathfmt.MathHTML(varX) + " and for " + mathfmt.MathHTML(varY) + ", so only " + mathfmt.MathHTML(varB) + " is unknown.",
				"Solve for " + mathfmt.MathHTML(varB) + ": multiply, then subtract that from both sides.",
				"Write " + slopeInterceptFormHTML + " with your numbers, and check it with the other point.",
			},
			Tip: "Type it like y = 2/3x - 4.",
		},
		"parallel_perp": {
			Words:   []string{"parallel", "perpendicular", "reciprocal", "slope"},
			Idea:    glossary.Term("parallel") + " never meet, so they have the <b>same</b> " + glossary.Term("slope") + ". " + glossary.Term("perpendicular") + " meet at a square corner; their slopes are opposite " + glossary.Term("reciprocal", "reciprocals") + ".",
			Figures: parallelPerpendicularLessonFigures(),
			Why:     "Two lines with the same steepness never get closer together, so they never meet. Turning a line a quarter turn swaps its rise and run and flips uphill to downhill. That is why a perpendicular slope is the original fraction flipped upside down with its sign changed. Example: a line with slope " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("2", "3")) + " is perpendicular to one with slope " + mathfmt.MathHTML("−"+mathfmt.StackedFractionHTML("3", "2")) + ". Check: " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("2", "3")+" × "+"(−"+mathfmt.StackedFractionHTML("3", "2")+") = −1") + ".",
			Method: []string{
				"Read the slope of the given line: it's the number in front of " + mathfmt.MathHTML(varX) + " in " + slopeInterceptFormHTML + ".",
				"Parallel? Keep the same slope. Perpendicular? Flip the fraction upside down and change its sign (a whole number like 4 is " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("4", "1")) + ", so it becomes " + mathfmt.MathHTML("−"+mathfmt.StackedFractionHTML("1", "4")) + ").",
				"Put the new slope and the given point into " + slopeInterceptFormHTML + " and solve for " + mathfmt.MathHTML(varB) + ".",
				"Write the equation with the new slope and " + mathfmt.MathHTML(varB) + ".",
			},
			Tip: "The " + mathfmt.MathHTML(varB) + " from the given line is not used. Your new line passes through a different point.",
		},
		"systems": {
			Words:   []string{"system", "elimination", "ordered_pair", "coefficient"},
			Idea:    "A " + glossary.Term("system") + " is two equations that must both be true at once. The solution is the one pair " + mathfmt.MathHTML("("+varX+", "+varY+")") + " that works in both. On a graph, that's where the two lines cross.",
			Figures: systemOfLinesLessonFigures(),
			Why:     "With two unknowns in each equation, you can't solve either one alone. " + glossary.Term("elimination", "Elimination") + " combines them so one unknown cancels out. Example: in " + mathfmt.MathHTML(varX+" + "+varY+" = 5") + " and " + mathfmt.MathHTML(varX+" − "+varY+" = 1") + ", adding the equations cancels " + mathfmt.MathHTML(varY) + ": " + mathfmt.MathHTML("2"+varX+" = 6") + ", so " + mathfmt.MathHTML(varX+" = 3") + ", and then " + mathfmt.MathHTML(varY+" = 2") + ".",
			Method: []string{
				"Choose a letter to get rid of (here, " + mathfmt.MathHTML(varY) + "). Multiply each equation (every term!) by a number so the " + mathfmt.MathHTML(varY) + "-terms become the same.",
				"Subtract one equation from the other. The " + mathfmt.MathHTML(varY) + "-terms cancel, leaving only " + mathfmt.MathHTML(varX) + ".",
				"Solve for " + mathfmt.MathHTML(varX) + " by dividing.",
				"Put that " + mathfmt.MathHTML(varX) + " back into one of the original equations and solve for " + mathfmt.MathHTML(varY) + ".",
				"Check both numbers in the other equation.",
			},
			Tip: "Answer as an ordered pair (x, y).",
		},
		// ---------- Polynomials & Rational Expressions ----------
		"poly_addsub": {
			Words: []string{"polynomial", "like_terms", "coefficient", "term"},
			Idea:  "To add or subtract " + glossary.Term("polynomial", "polynomials") + ", combine " + glossary.Term("like_terms") + ": terms with the same letter raised to the same power.",
			Why:   "Like terms are the same kind of thing, so they can be counted together, just as 3 apples + 2 apples = 5 apples. " + mathfmt.MathHTML("3"+xSquared+" + 2"+xSquared+" = 5"+xSquared) + ", but " + mathfmt.MathHTML("3"+xSquared+" + 2"+varX) + " can't be combined: " + mathfmt.MathHTML(xSquared) + " and " + mathfmt.MathHTML(varX) + " are different kinds.",
			Method: []string{
				"Subtracting? The minus applies to <b>every</b> term in the second parentheses, so flip each of their signs: " + mathfmt.MathHTML("−(2"+varX+" − 5) = −2"+varX+" + 5") + ". Adding? Just drop the parentheses.",
				"Group the like terms: " + mathfmt.MathHTML(xSquared) + " terms together, " + mathfmt.MathHTML(varX) + " terms together, plain numbers together.",
				"Add the " + glossary.Term("coefficient", "coefficients") + " (the numbers in front) in each group. The letter and its power stay the same.",
			},
			Tip: "The most common mistake is flipping only the first sign when subtracting. Flip them all.",
		},
		"poly_mult": {
			Words:   []string{"distribute", "binomial", "foil", "like_terms"},
			Idea:    "To multiply polynomials, every term in the first must multiply every term in the second, then combine " + glossary.Term("like_terms") + ".",
			Figures: productBoxLessonFigures(),
			Why:     "This is the " + glossary.Term("distribute", "distributive") + " rule used more than once. " + mathfmt.MathHTML("("+varX+" + 2)("+varX+" + 3)") + " means " + mathfmt.MathHTML(varX) + " lots of " + mathfmt.MathHTML("("+varX+" + 3)") + " plus 2 lots of " + mathfmt.MathHTML("("+varX+" + 3)") + ": " + mathfmt.MathHTML(xSquared+" + 3"+varX+" + 2"+varX+" + 6 = "+xSquared+" + 5"+varX+" + 6") + ".",
			Method: []string{
				"Two " + glossary.Term("binomial", "binomials") + "? Use " + glossary.Term("foil") + " as a checklist: First terms, Outer terms, Inner terms, Last terms. That's 4 products.",
				"Longer polynomial? Take the first term of the first parentheses and multiply it by each term of the second. Then do the same with the next term.",
				"Watch signs: a negative times a negative is positive.",
				"Combine like terms (usually the two middle ones).",
			},
			Tip: mathfmt.MathHTML("("+varX+" + 3)"+mathfmt.SuperscriptHTML("2")) + " is not " + mathfmt.MathHTML(xSquared+" + 9") + ". Write it as " + mathfmt.MathHTML("("+varX+" + 3)("+varX+" + 3)") + " and use FOIL to get " + mathfmt.MathHTML(xSquared+" + 6"+varX+" + 9") + ".",
		},
		"gcf_factor": {
			Words: []string{"gcf", "factoring", "factor", "coefficient", "exponent"},
			Idea:  glossary.Term("factoring", "Factoring") + " means rewriting a sum as a multiplication, which is the reverse of distributing. The first thing to try is pulling out the " + glossary.Term("gcf") + ": the biggest thing that divides into every term.",
			Why: "Distributing turns " + mathfmt.MathHTML("3("+varX+" + 2)") + " into " + mathfmt.MathHTML("3"+varX+" + 6") + ". Factoring goes backwards: both " + mathfmt.MathHTML("3"+varX) + " and " + mathfmt.MathHTML("6") + " contain a 3 (" + mathfmt.MathHTML("6 = 3 × 2") + "), so " + mathfmt.MathHTML("3"+varX+" + 6 = 3("+varX+" + 2)") +
				". The GCF has a number part and a letter part. For " + mathfmt.MathHTML("4"+mathfmt.VarPowerHTML("x", 3)+" + 6"+xSquared) + ": the biggest number dividing 4 and 6 is 2; " + mathfmt.MathHTML(mathfmt.VarPowerHTML("x", 3)) + " has three " + mathfmt.MathHTML(varX) + "'s and " + mathfmt.MathHTML(xSquared) + " has two, so they share two, " + mathfmt.MathHTML(xSquared) + ". The GCF is " + mathfmt.MathHTML("2"+xSquared) + ".",
			Method: []string{
				"Number part: find the biggest whole number that divides every " + glossary.Term("coefficient") + " evenly. List the factors of the smallest one and test from biggest down.",
				"Letter part: if every term has " + mathfmt.MathHTML(varX) + ", take the smallest power you see (that's how many " + mathfmt.MathHTML(varX) + "'s they all share).",
				"Divide each term by the GCF. For the letters, subtract the powers: " + mathfmt.MathHTML(mathfmt.VarPowerHTML("x", 3)+" ÷ "+xSquared+" = "+varX) + ".",
				"Write the GCF, then the leftovers in parentheses.",
				"Check by multiplying back out: you should get the original exactly.",
			},
			Tip: "If the parentheses still have a number that divides every term, you didn't take out the <i>greatest</i> factor. Take out more.",
		},
		"factor_trinomial": {
			Words:   []string{"trinomial", "factoring", "product", "sum", "foil"},
			Idea:    "To factor a " + glossary.Term("trinomial") + " like " + mathfmt.MathHTML(xSquared+" + "+varB+varX+" + "+varC) + ", find two numbers that <b>multiply</b> to " + mathfmt.MathHTML(varC) + " (the last number) and <b>add</b> to " + mathfmt.MathHTML(varB) + " (the middle number).",
			Figures: factorBoxLessonFigures(),
			Why:     "Watch what happens when you multiply: " + mathfmt.MathHTML("("+varX+" + 2)("+varX+" + 5) = "+xSquared+" + 5"+varX+" + 2"+varX+" + 10 = "+xSquared+" + 7"+varX+" + 10") + ". The middle number 7 is 2 + 5 (the " + glossary.Term("sum") + ") and the last number 10 is 2 × 5 (the " + glossary.Term("product") + "). " + glossary.Term("factoring", "Factoring") + " runs this backwards: from 7 and 10, find 2 and 5.",
			Method: []string{
				"Read the middle number " + mathfmt.MathHTML(varB) + " and the last number " + mathfmt.MathHTML(varC) + ", with their signs. If there's no " + mathfmt.MathHTML(varX) + " term, the middle number is 0.",
				"Use the signs as a hint. If " + mathfmt.MathHTML(varC) + " is positive, both numbers share the sign of " + mathfmt.MathHTML(varB) + ". If " + mathfmt.MathHTML(varC) + " is negative, one is positive and one is negative.",
				"List pairs of numbers that multiply to " + mathfmt.MathHTML(varC) + ". For each pair, add them. Stop when the sum is " + mathfmt.MathHTML(varB) + ".",
				"Write " + mathfmt.MathHTML("("+varX+" + first number)("+varX+" + second number)") + ". A negative number gives a minus sign, like " + mathfmt.MathHTML("("+varX+" − 3)") + ".",
				"Check with " + glossary.Term("foil") + ".",
			},
			Tip: "Example: " + mathfmt.MathHTML(xSquared+" − 2"+varX+" − 8") + ". Pairs for −8: 1 and −8 (sum −7), 2 and −4 (sum −2) ✓. So it's " + mathfmt.MathHTML("("+varX+" + 2)("+varX+" − 4)") + ".",
		},
		"factor_ax2": {
			Words:   []string{"coefficient", "factor_grouping", "gcf", "trinomial"},
			Idea:    "When the " + glossary.Term("coefficient") + " in front of " + mathfmt.MathHTML(xSquared) + " isn't 1, use the AC method: split the middle term into two pieces, then " + glossary.Term("factor_grouping", "factor by grouping") + ".",
			Figures: acMethodBoxLessonFigures(),
			Why: "With " + mathfmt.MathHTML(varA) + " not equal to 1, the simple “multiply to c, add to b” trick no longer works directly. Splitting the middle term turns one hard problem into two easy " + glossary.Term("gcf") + " problems. Example: " + mathfmt.MathHTML("2"+xSquared+" + 7"+varX+" + 3") + ". Here " + mathfmt.MathHTML("2 × 3 = 6") + ", and 1 and 6 multiply to 6 and add to 7. So " +
				mathfmt.MathHTML("2"+xSquared+" + "+varX+" + 6"+varX+" + 3") + " = " + mathfmt.MathHTML(varX+"(2"+varX+" + 1) + 3(2"+varX+" + 1)") + " = " + mathfmt.MathHTML("("+varX+" + 3)(2"+varX+" + 1)") + ".",
			Method: []string{
				"Multiply " + mathfmt.MathHTML(varA) + " (the number in front of " + mathfmt.MathHTML(xSquared) + ") by " + mathfmt.MathHTML(varC) + " (the last number).",
				"Find two numbers that multiply to " + mathfmt.MathHTML(varA+" × "+varC) + " and add to " + mathfmt.MathHTML(varB) + " (the middle number), just like factoring an ordinary trinomial.",
				"Rewrite the middle term as those two pieces. This doesn't change the value: " + mathfmt.MathHTML("7"+varX+" = "+varX+" + 6"+varX) + ".",
				"Group the first two terms and the last two terms. Take the GCF out of each pair. Both groups should leave the same parentheses.",
				"Pull out that shared parentheses: the leftovers form the other factor. Check with FOIL.",
			},
			Tip: "If the two groups leave different parentheses, check your signs. When the third term is negative, the GCF you take out of the second pair should usually be negative too.",
		},
		"special_factor": {
			Words: []string{"perfect_square", "diff_squares", "perfect_square_trinomial", "gcf"},
			Idea:  "Some polynomials follow a pattern that lets you factor them quickly. First you learn to recognise the pattern; then you fill in the matching answer. The two patterns use " + glossary.Term("perfect_square", "perfect squares") + ": numbers like 1, 4, 9, 16, 25… that are a number times itself, and terms like " + mathfmt.MathHTML(xSquared) + ".",
			Why: "These patterns come from multiplying, and the middle terms behave in a special way:<br>" +
				"• " + mathfmt.MathHTML("("+varX+" + 3)("+varX+" − 3) = "+xSquared+" − 3"+varX+" + 3"+varX+" − 9 = "+xSquared+" − 9") + ". The middle terms cancel, leaving one perfect square minus another: a " + glossary.Term("diff_squares") + ".<br>" +
				"• " + mathfmt.MathHTML("("+varX+" + 3)("+varX+" + 3) = "+xSquared+" + 3"+varX+" + 3"+varX+" + 9 = "+xSquared+" + 6"+varX+" + 9") + ". The middle terms double up, giving a " + glossary.Term("perfect_square_trinomial") + ".<br>" +
				"So when you spot " + mathfmt.MathHTML(xSquared+" − 9") + " or " + mathfmt.MathHTML(xSquared+" + 6"+varX+" + 9") + ", you can go straight back.",
			Method: []string{
				"First, take out any " + glossary.Term("gcf", "GCF") + " (greatest common factor: the biggest thing that divides every term). " + mathfmt.MathHTML("2"+xSquared+" − 18 = 2("+xSquared+" − 9)") + ".",
				"Count the terms. <b>Two terms with a minus between them?</b> Ask: is the first a perfect square? Is the second? If both are yes, it's a difference of squares.",
				"Difference of squares: write what was squared (" + mathfmt.MathHTML(xSquared) + " came from " + mathfmt.MathHTML(varX) + ", 9 came from 3). The answer is (first + second)(first − second): " + mathfmt.MathHTML(xSquared+" − 9 = ("+varX+" + 3)("+varX+" − 3)") + ".",
				"<b>Three terms?</b> Check the first and last are perfect squares (" + mathfmt.MathHTML(xSquared) + " and 9). Then check the middle is 2 × " + mathfmt.MathHTML(varX) + " × 3 = " + mathfmt.MathHTML("6"+varX) + ". If so, the answer is " + mathfmt.MathHTML("("+varX+" + 3)"+mathfmt.SuperscriptHTML("2")) + ". Use a minus inside if the middle term is negative.",
				"Check by multiplying back out with FOIL.",
			},
			Tip: "A <i>sum</i> of squares like " + mathfmt.MathHTML(xSquared+" + 9") + " (plus sign) does not factor. The pattern needs a minus sign.",
		},
		"rat_simplify": {
			Words: []string{"rational_expression", "factor", "cancel", "numerator", "denominator"},
			Idea:  "A " + glossary.Term("rational_expression") + " is a fraction with polynomials on top and bottom. Simplify it just like a number fraction: factor the top and bottom, then " + glossary.Term("cancel") + " any factor they share.",
			Why: "You simplify " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("6", "8")) + " by writing " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("2 · 3", "2 · 4")) + " and cancelling the 2, because " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("2", "2")+" = 1") + ". The same works with polynomials: " +
				mathfmt.MathHTML(mathfmt.StackedFractionHTML("("+varX+" + 1)("+varX+" + 2)", "("+varX+" + 1)("+varX+" + 5)")+" = "+mathfmt.StackedFractionHTML(varX+" + 2", varX+" + 5")) + ", because " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(varX+" + 1", varX+" + 1")+" = 1") + ".",
			Method: []string{
				"Factor the " + glossary.Term("numerator") + " (top) completely: take out a GCF, or factor a trinomial or a difference of squares.",
				"Factor the " + glossary.Term("denominator") + " (bottom) completely the same way.",
				"Look for a factor (a whole parentheses) that appears on both top and bottom. Cancel it.",
				"Write what's left.",
			},
			Tip: "You can only cancel <b>factors</b> (things multiplied), never <b>terms</b> (things added). In " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(varX+" + 2", varX+" + 5")) + " the " + mathfmt.MathHTML(varX) + "'s do <b>not</b> cancel.",
		},
		"rat_addsub": {
			Words: []string{"rational_expression", "denominator", "lcd", "like_terms"},
			Idea:  "Adding rational expressions works like adding number fractions: you first need a common " + glossary.Term("denominator") + " (the same bottom).",
			Why:   "You can only add pieces of the same size. To add " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("1", "2")+" + "+mathfmt.StackedFractionHTML("1", "3")) + ", rewrite both as sixths: " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("3", "6")+" + "+mathfmt.StackedFractionHTML("2", "6")+" = "+mathfmt.StackedFractionHTML("5", "6")) + ". The 6 is just 2 × 3. With " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("1", varX+" + 1")+" + "+mathfmt.StackedFractionHTML("1", varX+" + 2")) + ", the common bottom is " + mathfmt.MathHTML("("+varX+" + 1)("+varX+" + 2)") + ".",
			Method: []string{
				"Find the common bottom (the " + glossary.Term("lcd") + "): when the two bottoms share no factor, it's their product.",
				"Multiply each fraction's top and bottom by the factor its bottom is missing. This is multiplying by 1, so the value doesn't change.",
				"Multiply out the tops. If subtracting, flip the sign of <b>every</b> term in the second top.",
				"Add the tops and combine " + glossary.Term("like_terms") + ". Keep the bottom in factored form, and check whether anything cancels.",
			},
			Tip: "Type one fraction with parentheses, like (3x+5)/((x+1)(x-2)).",
		},
		// ---------- Quadratics ----------
		"quad_factor_solve": {
			Words:   []string{"quadratic", "zero_product", "factoring", "solution"},
			Idea:    "To solve a " + glossary.Term("quadratic") + " equation like " + mathfmt.MathHTML(xSquared+" − 5"+varX+" + 6 = 0") + ", factor the left side, then use the " + glossary.Term("zero_product") + ": if two things multiply to 0, one of them must be 0.",
			Figures: rootsAsInterceptsLessonFigures(),
			Why:     "The only way a product can be 0 is if one of the factors is 0 (" + mathfmt.MathHTML("3 × 0 = 0") + ", but " + mathfmt.MathHTML("3 × 2") + " can't be 0). Example: " + mathfmt.MathHTML(xSquared+" − 5"+varX+" + 6 = ("+varX+" − 2)("+varX+" − 3)") + ". If this is 0, then " + mathfmt.MathHTML(varX+" − 2 = 0") + " or " + mathfmt.MathHTML(varX+" − 3 = 0") + ", so " + mathfmt.MathHTML(varX+" = 2") + " or " + mathfmt.MathHTML(varX+" = 3") + ".",
			Method: []string{
				"Make sure one side is 0. If every term shares a number, divide it out (the solutions stay the same).",
				"Factor the quadratic: find two numbers that multiply to the last number and add to the middle number.",
				"Set each factor equal to 0.",
				"Solve each small equation: " + mathfmt.MathHTML(varX+" − 2 = 0") + " gives " + mathfmt.MathHTML(varX+" = 2") + ". The answer has the opposite sign of the number in the factor.",
				"Check by putting each answer back into the original equation.",
			},
			Tip: "Separate your solutions with a comma. If both factors are the same, there's only one solution.",
		},
		"quad_formula": {
			Words:   []string{"quadratic_formula", "discriminant", "square_root", "coefficient"},
			Idea:    "The " + glossary.Term("quadratic_formula") + " solves any equation shaped like " + standardQuadraticHTML + " = 0, even ones that don't factor: " + mathfmt.MathHTML(varX+" = "+mathfmt.StackedFractionHTML("−"+varB+" ± "+mathfmt.SqrtHTML(varB+mathfmt.SuperscriptHTML("2")+" − 4"+varA+varC), "2"+varA)) + ".",
			Figures: formulaRootsLessonFigures(),
			Why:     "Some quadratics have answers that aren't whole numbers, so factoring can't find them. The formula always works: you just put in " + mathfmt.MathHTML(varA) + ", " + mathfmt.MathHTML(varB) + " and " + mathfmt.MathHTML(varC) + ". The ± (“plus or minus”) is there because a number has two " + glossary.Term("square_root", "square roots") + ": " + mathfmt.MathHTML("3 × 3 = 9") + " and " + mathfmt.MathHTML("(−3) × (−3) = 9") + ". So you usually get two answers.",
			Method: []string{
				"Read " + mathfmt.MathHTML(varA) + ", " + mathfmt.MathHTML(varB) + ", " + mathfmt.MathHTML(varC) + " from " + standardQuadraticHTML + " = 0. Keep their signs: in " + mathfmt.MathHTML(xSquared+" − 4"+varX+" + 1") + ", " + mathfmt.MathHTML(varB+" = −4") + ".",
				"Work out the " + glossary.Term("discriminant") + " " + discriminantHTML + " first. Put negative numbers in parentheses when squaring: " + mathfmt.MathHTML("(−4)"+mathfmt.SuperscriptHTML("2")+" = 16") + ".",
				"Put everything into the formula. " + mathfmt.MathHTML("−"+varB) + " means the opposite of " + mathfmt.MathHTML(varB) + ": if " + mathfmt.MathHTML(varB+" = −4") + ", then " + mathfmt.MathHTML("−"+varB+" = 4") + ".",
				"Simplify the square root if possible (" + mathfmt.MathHTML(mathfmt.SqrtHTML("12")+" = "+mathfmt.SqrtHTML("4 · 3")+" = 2"+mathfmt.SqrtHTML("3")) + "), and divide top and bottom by any number they all share.",
			},
			Tip: "Type exact answers like (3+sqrt(5))/2, (3-sqrt(5))/2.",
		},
		"vertex": {
			Words:   []string{"parabola", "vertex", "ordered_pair"},
			Idea:    "The graph of " + mathfmt.MathHTML(varY+" = "+varA+xSquared+" + "+varB+varX+" + "+varC) + " is a U-shaped curve called a " + glossary.Term("parabola") + ". Its " + glossary.Term("vertex") + " is the turning point: the very bottom of the U (or the top, if it's upside down). The vertex's " + mathfmt.MathHTML(varX) + "-value is " + vertexXFormulaHTML + ".",
			Figures: vertexLessonFigures(),
			Why:     "A parabola is symmetric, like a mirror image down the middle, and the vertex sits on that middle line. The formula " + vertexXFormulaHTML + " finds the middle line. Example: " + mathfmt.MathHTML(varY+" = "+xSquared+" − 4"+varX+" + 1") + " has " + mathfmt.MathHTML(varA+" = 1") + ", " + mathfmt.MathHTML(varB+" = −4") + ", so " + mathfmt.MathHTML(varX+" = "+mathfmt.StackedFractionHTML("4", "2")+" = 2") + ". Then " + mathfmt.MathHTML(varY+" = 4 − 8 + 1 = −3") + ", and the vertex is " + mathfmt.MathHTML(mathfmt.PointHTML(2, -3)) + ".",
			Method: []string{
				"Read " + mathfmt.MathHTML(varA) + " (number in front of " + mathfmt.MathHTML(xSquared) + ") and " + mathfmt.MathHTML(varB) + " (number in front of " + mathfmt.MathHTML(varX) + "), with signs.",
				"Compute " + vertexXFormulaHTML + ". Remember " + mathfmt.MathHTML("−"+varB) + " is the opposite of " + mathfmt.MathHTML(varB) + ".",
				"Put that " + mathfmt.MathHTML(varX) + " into the equation to find " + mathfmt.MathHTML(varY) + ". Square first, then multiply, then add.",
				"Write the vertex as an ordered pair " + mathfmt.MathHTML("("+varX+", "+varY+")") + ".",
			},
			Tip: "If " + mathfmt.MathHTML(varA) + " is positive the U opens upward and the vertex is the lowest point; if negative, it opens downward and the vertex is the highest point.",
		},
		"discriminant": {
			Words:   []string{"discriminant", "quadratic_formula", "square_root"},
			Idea:    "The " + glossary.Term("discriminant") + " " + discriminantHTML + " tells you how many real solutions a quadratic equation has, without solving it.",
			Figures: discriminantLessonFigures(),
			Why:     "The discriminant is the part under the square root in the " + glossary.Term("quadratic_formula") + ". A positive number has two " + glossary.Term("square_root", "square roots") + " (" + mathfmt.MathHTML(mathfmt.SqrtHTML("9")) + " gives +3 and −3), so you get 2 solutions. Zero has one square root (0), so 1 solution. A negative number has no real square root (nothing times itself is negative), so 0 real solutions.",
			Method: []string{
				"Read " + mathfmt.MathHTML(varA) + ", " + mathfmt.MathHTML(varB) + ", " + mathfmt.MathHTML(varC) + " from " + standardQuadraticHTML + " = 0, keeping their signs.",
				"Compute " + discriminantHTML + ". Squaring a negative gives a positive: " + mathfmt.MathHTML("(−3)"+mathfmt.SuperscriptHTML("2")+" = 9") + ". Be careful when subtracting a negative 4" + mathfmt.MathHTML(varA+varC) + ": subtracting a negative means adding.",
				"Positive → 2 solutions. Zero → 1 solution. Negative → 0 real solutions.",
			},
			Tip: "Enter just the number of solutions: 0, 1, or 2.",
		},
	})
}

// ---------- figures for these lessons ----------

// slopeFromTwoPointsLessonFigures shows the run and rise from (1, 2) to (3, 8),
// the example in the slope_points lesson.
func slopeFromTwoPointsLessonFigures() []string {
	pl := figures.NewPlane(-1, 9, -1, 10)
	pl.LineThrough(1, 2, 3, 8, figures.PenMain)
	pl.SlopeTriangle(1, 2, 3, 8, "run 2", "rise 6")
	pl.Point(1, 2, "(1, 2)", "nw").Point(3, 8, "(3, 8)", "nw")
	return []string{figures.Figure(pl.SVG("slope triangle from (1, 2) to (3, 8)"),
		"From (1, 2) to (3, 8): 2 across (the run) and 6 up (the rise). Slope = rise ÷ run = 6 ÷ 2 = 3.")}
}

// slopeDirectionLessonFigures shows the four kinds of line: uphill, downhill,
// flat and vertical.
func slopeDirectionLessonFigures() []string {
	small := func() *figures.Plane { return figures.NewPlane(-4, 4, -4, 4) }
	uphill := small().Line(0.5, 1, figures.PenMain)
	uphill.SlopeTriangle(0, 1, 2, 2, "run 2", "rise 1")
	downhill := small().Line(-2, 5, figures.PenMain)
	downhill.SlopeTriangle(1, 3, 2, 1, "run 1", "rise −2")
	flat := small().HorizontalLine(2, figures.PenMain)
	vertical := small().VerticalLine(-1, figures.PenMain)
	return []string{
		figures.Figure(uphill.SVG("uphill line"), "<b>Uphill</b> (left to right): positive slope. Here rise ÷ run = 1 ÷ 2 = 1/2."),
		figures.Figure(downhill.SVG("downhill line"), "<b>Downhill</b>: negative slope. Here rise ÷ run = −2 ÷ 1 = −2."),
		figures.Figure(flat.SVG("flat line"), "<b>Flat</b> (horizontal): the rise is 0, so the slope is 0."),
		figures.Figure(vertical.SVG("vertical line"), "<b>Straight up and down</b> (vertical): the run is 0, and you can't divide by 0, so the slope is undefined."),
	}
}

// slopeInterceptLessonFigures labels b and m on the graph of y = 2/3x + 1.
func slopeInterceptLessonFigures() []string {
	pl := figures.NewPlane(-5, 6, -4, 6)
	pl.Line(2.0/3, 1, figures.PenMain)
	pl.SlopeTriangle(0, 1, 3, 3, "run 3", "rise 2")
	pl.Point(0, 1, "b = 1", "nw").Point(3, 3, "", "")
	pl.CurveLabel(-4.8, 4, "y = 2/3x + 1", "e", figures.PenMain)
	return []string{figures.Figure(pl.SVG("graph of y = 2/3x + 1"),
		"y = (2/3)x + 1: the line crosses the y-axis at b = 1. From there, every 3 steps right it rises 2, so the slope m is 2/3.")}
}

// parallelPerpendicularLessonFigures shows a parallel pair and a perpendicular pair.
func parallelPerpendicularLessonFigures() []string {
	parallel := figures.NewPlane(-5, 5, -5, 5)
	parallel.Line(2, 1, figures.PenMain).Line(2, -3, figures.PenSecond)
	parallel.CurveLabel(-2.8, -4.6, "y = 2x + 1", "nw", figures.PenMain)
	parallel.CurveLabel(1.1, -1, "y = 2x − 3", "e", figures.PenSecond)
	perpendicular := figures.NewPlane(-3, 7, -2, 8)
	perpendicular.Line(2, -1, figures.PenMain).Line(-0.5, 4, figures.PenSecond)
	perpendicular.Point(2, 3, "", "").Label(2.35, 3.2, "(2, 3)", "e") // in the gap between the two lines
	perpendicular.CurveLabel(4.3, 7.5, "y = 2x − 1", "w", figures.PenMain)
	perpendicular.CurveLabel(-2.8, 6.4, "y = −1/2x + 4", "e", figures.PenSecond)
	return []string{
		figures.Figure(parallel.SVG("two parallel lines"), "<b>Parallel:</b> both slopes are 2, so the lines stay the same distance apart forever."),
		figures.Figure(perpendicular.SVG("two perpendicular lines"), "<b>Perpendicular:</b> slopes 2 and −1/2 (flip and change the sign). They meet at a square corner."),
	}
}

// systemOfLinesLessonFigures shows a system's solution as the crossing point.
func systemOfLinesLessonFigures() []string {
	pl := figures.NewPlane(-3, 6, -2, 8)
	pl.Line(1, 1, figures.PenMain).Line(-2, 7, figures.PenSecond)
	pl.Point(2, 3, "(2, 3)", "e")
	pl.CurveLabel(4.2, 5.2, "y = x + 1", "se", figures.PenMain)
	pl.CurveLabel(-0.4, 7.6, "y = −2x + 7", "e", figures.PenSecond)
	return []string{figures.Figure(pl.SVG("two lines crossing at (2, 3)"),
		"Each line is every point that makes one equation true. They cross at (2, 3), the only point that makes <b>both</b> true: the solution.")}
}

// productBoxLessonFigures shows (x + 2)(x + 3) as a box of four pieces.
func productBoxLessonFigures() []string {
	return []string{figures.Figure(figures.AreaModel([]string{"x", "3"}, []string{"x", "2"}, [][]string{{"x²", "3x"}, {"2x", "6"}}),
		"(x + 2)(x + 3) as a box: the sides are x + 2 and x + 3, and each piece is its row times its column. Add the pieces: x² + 3x + 2x + 6 = x² + 5x + 6.")}
}

// factorBoxLessonFigures shows factoring as finding a box's sides from its pieces.
func factorBoxLessonFigures() []string {
	return []string{figures.Figure(figures.AreaModel([]string{"x", "3"}, []string{"x", "2"}, [][]string{{"x²", "3x"}, {"2x", "6"}}),
		"Factoring runs the box backwards. For x² + 5x + 6, the corner pieces are x² and 6; split 5x into 2x + 3x (2 × 3 = 6 and 2 + 3 = 5). The sides are then x + 2 and x + 3.")}
}

// acMethodBoxLessonFigures shows the AC method's split middle term as the two
// middle boxes of 2x² + 7x + 3 = (2x + 1)(x + 3).
func acMethodBoxLessonFigures() []string {
	return []string{figures.Figure(figures.AreaModel([]string{"x", "3"}, []string{"2x", "1"}, [][]string{{"2x²", "6x"}, {"x", "3"}}),
		"2x² + 7x + 3: a·c = 2 × 3 = 6, and 6 + 1 = 7, so 7x splits into 6x + x, the two middle boxes. Each row and column then shares a factor: (2x + 1)(x + 3).")}
}

// rootsAsInterceptsLessonFigures shows the solutions of x² − x − 6 = 0 as the
// x-intercepts of y = x² − x − 6.
func rootsAsInterceptsLessonFigures() []string {
	pl := figures.NewPlane(-5, 6, -8, 4)
	pl.Curve(func(x float64) float64 { return x*x - x - 6 }, figures.PenMain)
	pl.Point(-2, 0, "x = −2", "ne").Point(3, 0, "x = 3", "nw")
	pl.CurveLabel(3.3, -3.5, "y = x² − x − 6", "se", figures.PenMain)
	return []string{figures.Figure(pl.SVG("parabola crossing the x-axis at −2 and 3"),
		"x² − x − 6 = (x + 2)(x − 3) = 0 has solutions −2 and 3. They are the "+glossary.Term("x_intercept")+"s: exactly where the graph of y = x² − x − 6 crosses the x-axis (where y = 0).")}
}

// formulaRootsLessonFigures shows irrational solutions as x-intercepts.
func formulaRootsLessonFigures() []string {
	pl := figures.NewPlane(-4, 6, -4, 6)
	pl.Curve(func(x float64) float64 { return x*x - 2*x - 2 }, figures.PenMain)
	pl.Point(1-1.7320508, 0, "", "").Point(1+1.7320508, 0, "", "")
	pl.Label(1-1.7320508, -0.4, "≈ −0.73", "sw").Label(1+1.7320508, -0.4, "≈ 2.73", "se") // below the tick numbers
	pl.CurveLabel(-3.8, -3.6, "y = x² − 2x − 2", "e", figures.PenMain)
	return []string{figures.Figure(pl.SVG("parabola crossing the x-axis at about −0.73 and 2.73"),
		"x² − 2x − 2 = 0 doesn't factor with whole numbers, but its graph still crosses the x-axis twice. The formula finds those spots exactly: x = 1 ± √3, about −0.73 and 2.73.")}
}

// vertexLessonFigures shows the vertex and axis of symmetry of a parabola
// that opens up and of one that opens down.
func vertexLessonFigures() []string {
	up := figures.NewPlane(-3, 7, -4, 6)
	up.VerticalLine(2, figures.PenGuide)
	up.Curve(func(x float64) float64 { return x*x - 4*x + 1 }, figures.PenMain)
	up.Point(2, -3, "vertex (2, −3)", "se")
	down := figures.NewPlane(-6, 4, -5, 5)
	down.VerticalLine(-1, figures.PenGuide)
	down.Curve(func(x float64) float64 { return -x*x - 2*x + 3 }, figures.PenMain)
	down.Point(-1, 4, "vertex (−1, 4)", "ne")
	return []string{
		figures.Figure(up.SVG("parabola opening up with its vertex marked"), "y = x² − 4x + 1: a = 1 is positive, so it opens up and the vertex is the lowest point. x = −b/(2a) = 4/2 = 2. The dashed line x = 2 (the "+glossary.Term("axis_symmetry")+") splits it into mirror-image halves."),
		figures.Figure(down.SVG("parabola opening down with its vertex marked"), "y = −x² − 2x + 3: a = −1 is negative, so it opens down and the vertex is the highest point: x = −(−2)/(2 · −1) = −1."),
	}
}

// discriminantLessonFigures shows parabolas with two, one and no x-intercepts.
func discriminantLessonFigures() []string {
	two := figures.NewPlane(-4, 4, -5, 5)
	two.Curve(func(x float64) float64 { return x*x - 4 }, figures.PenMain)
	two.Point(-2, 0, "", "").Point(2, 0, "", "")
	one := figures.NewPlane(-2, 6, -3, 7)
	one.Curve(func(x float64) float64 { return x*x - 4*x + 4 }, figures.PenMain)
	one.Point(2, 0, "", "")
	none := figures.NewPlane(-4, 4, -2, 8)
	none.Curve(func(x float64) float64 { return x*x + 2 }, figures.PenMain)
	return []string{
		figures.Figure(two.SVG("parabola crossing the x-axis twice"), "x² − 4: b² − 4ac = 0 − 4(1)(−4) = 16, <b>positive</b>. Two crossings, two solutions."),
		figures.Figure(one.SVG("parabola touching the x-axis once"), "x² − 4x + 4: (−4)² − 4(1)(4) = 0, <b>zero</b>. It just touches: one solution."),
		figures.Figure(none.SVG("parabola above the x-axis"), "x² + 2: 0 − 4(1)(2) = −8, <b>negative</b>. It never reaches the x-axis: no real solutions."),
	}
}
