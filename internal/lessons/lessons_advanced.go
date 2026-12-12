package lessons

// Lessons for Functions, Exponentials & Logarithms, and Trigonometry.

import (
	"math"

	"github.com/BosBJJ/infinitutor/internal/figures"
	"github.com/BosBJJ/infinitutor/internal/glossary"
	"github.com/BosBJJ/infinitutor/internal/mathfmt"
)

func init() {
	fHTML := "<i>f</i>"
	gHTML := "<i>g</i>"
	fOfXHTML := fHTML + "(" + varX + ")"
	varY := mathfmt.VarHTML("y")
	squaredHTML := mathfmt.SuperscriptHTML("2")
	theta := "θ"
	degrees150 := 150

	registerLessons(map[string]Lesson{
		// ---------- Functions ----------
		"func_eval": {
			Words: []string{"function", "function_notation", "order_of_operations"},
			Idea: "A " + glossary.Term("function") + " is a rule that turns an input number into an output number. " +
				mathfmt.MathHTML(fHTML+"(3)") + " (read “f of 3”) asks: what comes out when you put 3 in?",
			Figures: []string{
				figures.Figure(figures.Machine([]string{"3", "7"}, []string{"f(x) = 2x + 1"}),
					"A function is a machine: 3 goes in, the rule doubles it and adds 1, and 7 comes out. So f(3) = 7."),
				figures.Figure(funcEvalLessonGraph(),
					"On a graph, f(2) is the height above x = 2. Go up from 2 to the curve, then across to the y-axis: f(2) = 4."),
			},
			Why: "Think of the rule as a recipe with a blank in it. In " + mathfmt.MathHTML(fOfXHTML+" = 2"+varX+" + 1") + ", the " + mathfmt.MathHTML(varX) +
				" is the blank. To find " + mathfmt.MathHTML(fHTML+"(3)") + ", fill every blank with 3: " + mathfmt.MathHTML("2(3) + 1 = 7") +
				". So " + mathfmt.MathHTML(fHTML+"(3) = 7") + ". The notation " + glossary.Term("function_notation", "f(x)") + " does <b>not</b> mean f times x. It names the rule and shows what goes in.",
			Method: []string{
				"Find the input: it's the number inside the parentheses, like the 3 in " + mathfmt.MathHTML(fHTML+"(3)") + ".",
				"Rewrite the rule, replacing <b>every</b> " + mathfmt.MathHTML(varX) + " with the input <b>in parentheses</b>. The parentheses keep a negative sign attached to its number.",
				"Simplify using the " + glossary.Term("order_of_operations") + ": exponents first, then multiplication, then addition and subtraction.",
				"For a fraction, work out the top and bottom separately, then simplify the fraction.",
			},
			Tip: "Parentheses matter: " + mathfmt.MathHTML("(−2)"+squaredHTML+" = (−2)(−2) = 4") + ", but " + mathfmt.MathHTML("−2"+squaredHTML+" = −(2 · 2) = −4") + ". Always put the input in parentheses.",
		},
		"func_compose": {
			Words: []string{"composition", "function", "distribute"},
			Idea:  "A " + glossary.Term("composition") + " chains two functions: " + mathfmt.MathHTML(fHTML+"("+gHTML+"(3))") + " means do " + mathfmt.MathHTML(gHTML) + " to 3 first, then do " + mathfmt.MathHTML(fHTML) + " to that answer.",
			Figures: []string{
				figures.Figure(figures.Machine([]string{"3", "6", "16"}, []string{"g(x) = 2x", "f(x) = x + 10"}),
					"f(g(3)): 3 goes into g first. What comes out (6) drops straight into f, and 16 comes out."),
			},
			Why: "Picture two machines in a row. The number goes into machine " + mathfmt.MathHTML(gHTML) + ", and whatever comes out drops straight into machine " + mathfmt.MathHTML(fHTML) + ". " +
				"For example, with " + mathfmt.MathHTML(fOfXHTML+" = "+varX+" + 10") + " and " + mathfmt.MathHTML(gHTML+"("+varX+") = 2"+varX) + ": " + mathfmt.MathHTML(gHTML+"(3) = 6") + ", then " + mathfmt.MathHTML(fHTML+"(6) = 16") +
				". So " + mathfmt.MathHTML(fHTML+"("+gHTML+"(3)) = 16") + ". The order matters: " + mathfmt.MathHTML(gHTML+"("+fHTML+"(3))") + " is " + mathfmt.MathHTML(gHTML+"(13) = 26") + ", a different answer.",
			Method: []string{
				"Find the <b>inside</b> function. It's the one written closest to the number.",
				"Work it out first, just like evaluating any function.",
				"Take that answer and use it as the input of the <b>outside</b> function.",
				"If the input is " + mathfmt.MathHTML(varX) + " instead of a number, put the whole inside formula in parentheses wherever the outside function has " + mathfmt.MathHTML(varX) + ", then " + glossary.Term("distribute", "distribute") + " and combine like terms.",
			},
			Tip: "Always work from the inside out, never left to right.",
		},
		"domain": {
			Words: []string{"domain", "denominator", "square_root"},
			Idea:  "The " + glossary.Term("domain") + " is the list of all inputs you're <b>allowed</b> to put into a function. Most numbers are fine. You just have to rule out the ones that break something.",
			Figures: []string{
				figures.Figure(domainLessonSquareRoot(),
					"f(x) = √(x − 2) starts at x = 2; to its left the root would be of a negative. The domain, in green on the x-axis, is x ≥ 2."),
				figures.Figure(domainLessonDivision(),
					"f(x) = 1/(x − 3) has no point at x = 3 (the dashed line), where the bottom would be 0."),
				figures.Figure(divisionDomainNumberLine(),
					"So its domain is every number except 3: shaded everywhere, with a hollow dot at 3."),
			},
			Why: "Two things break in algebra. First, dividing by zero: " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("1", "0")) + " has no answer, because no number times 0 gives 1. " +
				"Second, the " + glossary.Term("square_root") + " of a negative: " + mathfmt.MathHTML(mathfmt.SqrtHTML("−4")) + " has no real answer, because 2 × 2 = 4 and (−2) × (−2) = 4 too. Nothing squares to −4. " +
				"So for " + mathfmt.MathHTML(fOfXHTML+" = "+mathfmt.StackedFractionHTML("1", varX+" − 3")) + ", the input 3 makes the bottom 3 − 3 = 0, and 3 must be left out.",
			Method: []string{
				"Look for an " + mathfmt.MathHTML(varX) + " in a " + glossary.Term("denominator") + " (the bottom of a fraction). Set the bottom equal to 0 and solve. Those inputs are <b>not</b> allowed.",
				"Look for an " + mathfmt.MathHTML(varX) + " under a square root. What's under the root must be 0 or more, so write “inside ≥ 0” and solve it.",
				"If a square root is <b>in the bottom</b> of a fraction, the inside can't be 0 either, so use “inside &gt; 0”.",
				"If there's no fraction with " + mathfmt.MathHTML(varX) + " on the bottom and no square root, the domain is all real numbers.",
				"Check by testing one number you allowed and one you ruled out.",
			},
			Tip: "≥ means “greater than or equal to”, and &gt; means “greater than” (equal not allowed). To type a domain, use <b>x &gt;= 3</b> or <b>x &gt; 3</b>, and <b>x != 2</b> for “every number except 2” (<b>x != 2 and x != -2</b> for two). Interval notation such as <b>[3, inf)</b> works too.",
		},
		"inverse": {
			Words: []string{"inverse_function", "inverse_operation", "isolate"},
			Idea:  "An " + glossary.Term("inverse_function") + " runs a function backwards: it takes the output and gives you back the input. It's written " + mathfmt.MathHTML(fHTML+mathfmt.SuperscriptHTML("−1")) + ". The −1 is just a label, not an exponent.",
			Figures: []string{
				figures.Figure(inverseLessonMirror(),
					"Blue: f(x) = 2x + 1. Orange: its inverse. They are mirror images across the dashed line y = x: (1, 3) on f becomes (3, 1) on f⁻¹."),
			},
			Why: "If " + mathfmt.MathHTML(fOfXHTML+" = 2"+varX+" + 1") + ", then " + fHTML + " doubles a number and adds 1: 3 becomes 7. To get from 7 back to 3, undo the steps in <b>reverse order</b>: subtract 1 (7 → 6), then halve (6 → 3). " +
				"So " + mathfmt.MathHTML(fHTML+mathfmt.SuperscriptHTML("−1")+"("+varX+") = "+mathfmt.StackedFractionHTML(varX+" − 1", "2")) + ". Swapping " + mathfmt.MathHTML(varX) + " and " + mathfmt.MathHTML(varY) + " in the method below is a tidy way to do exactly this undoing.",
			Method: []string{
				"Write " + mathfmt.MathHTML(varY) + " instead of " + mathfmt.MathHTML(fOfXHTML) + ". " + mathfmt.MathHTML(varY) + " stands for the output.",
				"Swap " + mathfmt.MathHTML(varX) + " and " + mathfmt.MathHTML(varY) + " everywhere. The input and output trade places.",
				glossary.Term("isolate", "Solve for") + " " + mathfmt.MathHTML(varY) + " using " + glossary.Term("inverse_operation", "inverse operations") + ": undo adding or subtracting first, then undo multiplying or dividing.",
				"The " + mathfmt.MathHTML(varY) + " you end with is " + mathfmt.MathHTML(fHTML+mathfmt.SuperscriptHTML("−1")+"("+varX+")") + ".",
				"Check: put a number into " + mathfmt.MathHTML(fHTML) + ", then put the answer into your inverse. You should get your starting number back.",
			},
			Tip: "Type just the expression in x, e.g. (x-1)/2.",
		},
		"transform": {
			Words: []string{"shift", "function", "parabola"},
			Idea:  "Adding or subtracting a number in a function's rule slides (" + glossary.Term("shift", "shifts") + ") its graph left, right, up, or down. The shape stays exactly the same.",
			Figures: []string{
				figures.Figure(transformLessonParabola(3, 0),
					"(x − 3)²: the inside is 0 at x = 3, so the dashed x² slides right 3."),
				figures.Figure(transformLessonParabola(0, 2),
					"x² + 2: every output is 2 bigger, so the graph moves up 2."),
				figures.Figure(transformLessonParabola(-2, -3),
					"(x + 2)² − 3: left 2 (the inside is 0 at x = −2), then down 3. The bottom moves from (0, 0) to (−2, −3)."),
			},
			Why: "Take " + mathfmt.MathHTML(fOfXHTML+" = "+varX+squaredHTML) + ", a U-shaped " + glossary.Term("parabola") + " with its bottom at (0, 0). " +
				"<b>Outside</b> change: " + mathfmt.MathHTML(varX+squaredHTML+" + 3") + " adds 3 to every output, so every point rises 3. The graph moves <b>up</b> 3, just as it looks. " +
				"<b>Inside</b> change: in " + mathfmt.MathHTML("("+varX+" − 3)"+squaredHTML) + ", the bottom of the U happens where the inside is 0. That's at " + mathfmt.MathHTML(varX+" = 3") + ", not 0, so the graph moves <b>right</b> 3. " +
				"Inside changes go the <b>opposite</b> way from how the sign looks.",
			Method: []string{
				"Compare the new rule with the original, piece by piece.",
				"Inside the parentheses (or bars or root): find the " + mathfmt.MathHTML(varX) + " that makes the inside 0. If it's positive the graph moves right; if negative, left.",
				"Outside: a number added at the end moves the graph up; a number subtracted moves it down.",
				"Combine the two moves into one answer.",
			},
			Tip: mathfmt.MathHTML("("+varX+" + 2)"+squaredHTML) + " moves <b>left</b> 2, because " + mathfmt.MathHTML(varX+" + 2 = 0") + " when " + mathfmt.MathHTML(varX+" = −2") + ". To type a shifted rule, write it like <b>(x-3)^2+2</b>, <b>abs(x+1)-4</b> or <b>sqrt(x+2)+1</b>.",
		},

		// ---------- Exponentials & Logarithms ----------
		"exp_growth": {
			Words: []string{"exponential", "compound_interest", "percent", "euler_e"},
			Idea:  "When something grows or shrinks by the same " + glossary.Term("percent") + " every year, you multiply by the same number every year. That's " + glossary.Term("exponential", "exponential growth or decay") + ".",
			Figures: []string{
				figures.Figure(expGrowthLessonChart(1.05, "$", "dollars"),
					"Growth: $100 at 5% a year. The curve bends upward, because each year's interest is earned on a bigger amount."),
				figures.Figure(expGrowthLessonChart(0.95, "", "amount left"),
					"Decay: keeping 95% each year. The curve drops fastest at first, then levels off. It never quite reaches 0."),
			},
			Why: "Growing by 5% means you keep everything you had (100%) plus 5% more, so you have 105% = 1.05 times as much. " +
				"$100 becomes $105 after one year, then 105 × 1.05 = $110.25 after two. Notice the extra 25 cents: that's interest earned on interest, called " + glossary.Term("compound_interest") + ". " +
				"Multiplying by 1.05 again and again is what the exponent does: after 2 years it's " + mathfmt.MathHTML("100 × 1.05"+squaredHTML) + ". " +
				"Shrinking by 5% means you keep 95%, so you multiply by 0.95 instead.",
			Method: []string{
				"Write the percent as a decimal: 5% = 5 ÷ 100 = 0.05.",
				"Growth: the yearly multiplier is 1 + rate (e.g. 1.05). Decay: it's 1 − rate (e.g. 0.95).",
				"Raise the multiplier to the number of years, then multiply by the starting amount: " + mathfmt.MathHTML(mathfmt.VarHTML("A")+" = "+mathfmt.VarHTML("P")+"(1 + "+mathfmt.VarHTML("r")+")"+mathfmt.SuperscriptHTML(mathfmt.VarHTML("t"))) + ".",
				"For interest “compounded continuously”, use " + mathfmt.MathHTML(mathfmt.VarHTML("A")+" = "+mathfmt.VarHTML("P")+mathfmt.VarHTML("e")+mathfmt.SuperscriptHTML(mathfmt.VarHTML("r")+mathfmt.VarHTML("t"))) + ", where " + glossary.Term("euler_e", "e") + " ≈ 2.718 (calculators have an e<sup>x</sup> key).",
				"Round only at the very end. Sanity check: growth should end bigger than the start, and decay smaller.",
			},
			Tip: "Enter just the number, with no $ sign or commas, e.g. 1628.89.",
		},
		"log_eval": {
			Words: []string{"logarithm", "exponent", "base", "natural_log"},
			Idea:  "A " + glossary.Term("logarithm") + " is a question about an " + glossary.Term("exponent") + ". " + mathfmt.MathHTML(mathfmt.LogHTML("2", "8")) + " asks: “2 to <b>what power</b> gives 8?”",
			Figures: []string{
				figures.Figure(logEvalLessonMirror(),
					"Blue: y = 2ˣ. Orange: y = log₂x, its mirror image across the dashed line y = x. 2³ = 8 gives the point (3, 8); log₂8 = 3 gives (8, 3)."),
			},
			Why: "Since 2 × 2 × 2 = 8, that's " + mathfmt.MathHTML("2"+mathfmt.SuperscriptHTML("3")+" = 8") + ", so " + mathfmt.MathHTML(mathfmt.LogHTML("2", "8")+" = 3") + ". " +
				"The small number is the " + glossary.Term("base") + ": the number being multiplied. The answer is how many times you multiply it. " +
				"Smaller numbers give smaller or negative answers: " + mathfmt.MathHTML("2"+mathfmt.SuperscriptHTML("0")+" = 1") + " so " + mathfmt.MathHTML(mathfmt.LogHTML("2", "1")+" = 0") + ", and " +
				mathfmt.MathHTML("2"+mathfmt.SuperscriptHTML("−1")+" = "+mathfmt.StackedFractionHTML("1", "2")) + " so " + mathfmt.MathHTML(mathfmt.LogHTML("2", mathfmt.StackedFractionHTML("1", "2"))+" = −1") + ".",
			Method: []string{
				"Read the question: base to what power gives the number?",
				"Count up powers of the base until you reach the number: for base 3, that's 3, 9, 27, 81, …",
				"If the number is a fraction like " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("1", "9")) + ", the power is negative: " + mathfmt.MathHTML("3"+mathfmt.SuperscriptHTML("−2")+" = "+mathfmt.StackedFractionHTML("1", "9")) + ".",
				"If the number is smaller than the base, like " + mathfmt.MathHTML(mathfmt.LogHTML("4", "2")) + ", the power is a fraction: a square root is the power " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("1", "2")) + ".",
				"Check: raise the base to your answer and make sure you get the number back.",
			},
			Tip: glossary.Term("natural_log", "ln") + " means log base " + mathfmt.VarHTML("e") + ", so " + mathfmt.MathHTML("ln("+mathfmt.VarHTML("e")+mathfmt.SuperscriptHTML("5")+") = 5") + ". The answer is just the exponent.",
		},
		"log_solve": {
			Words: []string{"logarithm", "exponent", "equation"},
			Idea:  "To solve an " + glossary.Term("equation") + " with a log in it, rewrite the log as the exponent question it really is. Then the " + mathfmt.MathHTML(varX) + " is no longer stuck inside the log.",
			Why: "Remember, " + mathfmt.MathHTML(mathfmt.LogHTML("2", "8")+" = 3") + " is just another way of writing " + mathfmt.MathHTML("2"+mathfmt.SuperscriptHTML("3")+" = 8") + ". The same swap works with an unknown: " +
				mathfmt.MathHTML(mathfmt.LogHTML("2", varX)+" = 3") + " means " + mathfmt.MathHTML("2"+mathfmt.SuperscriptHTML("3")+" = "+varX) + ", so " + mathfmt.MathHTML(varX+" = 8") + ". " +
				"When two logs with the same base are added, they combine into one log of the product: " + mathfmt.MathHTML(mathfmt.LogHTML("2", "4")+" + "+mathfmt.LogHTML("2", "8")+" = 2 + 3 = 5") + ", and " + mathfmt.MathHTML(mathfmt.LogHTML("2", "32")+" = 5") + " too. " +
				"That works because multiplying powers adds exponents: " + mathfmt.MathHTML("2"+squaredHTML+" × 2"+mathfmt.SuperscriptHTML("3")+" = 2"+mathfmt.SuperscriptHTML("5")) + ".",
			Method: []string{
				"If two logs are added, combine them: " + mathfmt.MathHTML("log A + log B = log(A × B)") + " (same base only).",
				"Rewrite " + mathfmt.MathHTML("log<sub>b</sub>(inside) = n") + " as " + mathfmt.MathHTML("inside = b"+mathfmt.SuperscriptHTML("n")) + ". The base, raised to the answer, gives the inside.",
				"Work out " + mathfmt.MathHTML("b"+mathfmt.SuperscriptHTML("n")) + " as a number, then solve the ordinary equation that's left.",
				"Check: the inside of each log must come out positive, since logs of zero or negatives don't exist.",
			},
			Tip: "A fraction like 1/9 is a fine answer if that's what comes out.",
		},
		"exp_eq": {
			Words: []string{"exponent", "base", "natural_log"},
			Idea:  "If two powers of the same " + glossary.Term("base") + " are equal, their " + glossary.Term("exponent", "exponents") + " must be equal too. So " + mathfmt.MathHTML("2"+mathfmt.SuperscriptHTML(varX)+" = 2"+mathfmt.SuperscriptHTML("5")) + " means " + mathfmt.MathHTML(varX+" = 5") + ".",
			Figures: []string{
				figures.Figure(expEqLessonCrossing(),
					"Solving 2ˣ = 10 means finding where the curve y = 2ˣ crosses the line y = 10: at x ≈ 3.32, between 3 (2³ = 8) and 4 (2⁴ = 16)."),
			},
			Why: "Powers of 2 just keep growing: 2, 4, 8, 16, 32, …. Each value appears only once, so if " + mathfmt.MathHTML("2"+mathfmt.SuperscriptHTML(varX)) + " equals 32 (that's " + mathfmt.MathHTML("2"+mathfmt.SuperscriptHTML("5")) + "), the exponent has to be 5. " +
				"That's why the trick is to rewrite both sides as powers of the <b>same</b> base. 8 and 4 are both powers of 2 (8 = " + mathfmt.MathHTML("2"+mathfmt.SuperscriptHTML("3")) + ", 4 = " + mathfmt.MathHTML("2"+squaredHTML) + "), so " + mathfmt.MathHTML("8"+mathfmt.SuperscriptHTML(varX)) + " can be written " + mathfmt.MathHTML("2"+mathfmt.SuperscriptHTML("3"+varX)) + ". " +
				"When the number isn't a neat power (like " + mathfmt.MathHTML("2"+mathfmt.SuperscriptHTML(varX)+" = 10") + "), logarithms bring the exponent down so you can solve for it.",
			Method: []string{
				"Write both sides as powers of the same base. Count: 2, 4, 8, 16, 32, 64, 128… or 3, 9, 27, 81, 243… or 5, 25, 125, 625…",
				"A power of a power multiplies exponents: " + mathfmt.MathHTML("(2"+squaredHTML+")"+mathfmt.SuperscriptHTML(varX)+" = 2"+mathfmt.SuperscriptHTML("2"+varX)) + ".",
				"Set the exponents equal to each other and solve that equation.",
				"No common base? Take " + glossary.Term("natural_log", "ln") + " of both sides, so " + mathfmt.MathHTML("b"+mathfmt.SuperscriptHTML(varX)+" = N") + " becomes " + mathfmt.MathHTML(varX+" = "+mathfmt.StackedFractionHTML("ln N", "ln b")) + ", then use a calculator.",
			},
			Tip: "Fractions are fine answers, e.g. -3/2. For decimal answers, round as asked.",
		},

		// ---------- Trigonometry ----------
		"deg_rad": {
			Words: []string{"degree_angle", "radian", "pi"},
			Idea:  "Angles can be measured in " + glossary.Term("degree_angle", "degrees") + " or in " + glossary.Term("radian", "radians") + ", like distance can be in miles or kilometers. The key fact connecting them: " + mathfmt.MathHTML("180° = π") + " radians.",
			Figures: []string{
				figures.Figure(figures.AngleDiagram{Degrees: 180, Label: "180° = π", Circle: true}.SVG(),
					"Half a turn is 180°, which is π radians. This is the fact every conversion uses."),
				figures.Figure(figures.AngleDiagram{Degrees: 90, Label: "90° = π/2", Circle: true}.SVG(),
					"A quarter turn is half of that: 90° = π/2."),
				figures.Figure(figures.RadianDiagram(),
					"One radian is the angle whose arc (orange) is as long as the radius r. It's about 57.3°, so π radians (about 3.14 of them) make 180°."),
			},
			Why: "A full turn is 360°. In radians a full turn is 2" + glossary.Term("pi", "π") + " (about 6.28), so half a turn is 180° = π. " +
				"That means 90° (a quarter turn) is half of π, or " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("π", "2")) + ", and 60° is a third of 180°, so it's " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("π", "3")) + ". " +
				"Converting is just asking: what fraction of 180° is this angle?",
			Method: []string{
				"Degrees → radians: multiply by " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("π", "180")) + ". For example, 45 · " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("π", "180")+" = "+mathfmt.StackedFractionHTML("45π", "180")) + ".",
				"Simplify the fraction: 45 and 180 share a factor of 45, so " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("45π", "180")+" = "+mathfmt.StackedFractionHTML("π", "4")) + ".",
				"Radians → degrees: replace π with 180° and simplify. " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("π", "4")+" = "+mathfmt.StackedFractionHTML("180°", "4")+" = 45°") + ".",
				"Sanity check: 180° must match π, and 90° must match " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("π", "2")) + ".",
			},
			Tip: "Type pi for π, e.g. 3pi/4.",
		},
		"right_tri": {
			Words: []string{"right_triangle", "hypotenuse", "leg", "sohcahtoa"},
			Idea:  "In a " + glossary.Term("right_triangle") + " (one corner is a perfect square corner, 90°), the sides are connected by rules. If you know enough of them, you can find a missing side.",
			Figures: []string{
				figures.Figure(figures.RightTriangle{Opposite: "a", Adjacent: "b", Hypotenuse: "c"}.SVG(),
					"The legs a and b meet at the square corner. The hypotenuse c is across from it and is always the longest side."),
				figures.Figure(figures.RightTriangle{Angle: "θ", Opposite: "opposite", Adjacent: "adjacent", Hypotenuse: "hypotenuse", Highlight: "opposite"}.SVG(),
					"Seen from angle θ: the opposite side is across from θ, and the adjacent side touches θ."),
				figures.Figure(figures.RightTriangle{Angle: "θ", AngleAtTop: true, Opposite: "opposite", Adjacent: "adjacent", Hypotenuse: "hypotenuse", Highlight: "opposite"}.SVG(),
					"Mark the other angle instead and opposite and adjacent swap. The hypotenuse never changes."),
			},
			Why: "<b>Pythagorean theorem:</b> the two short sides (" + glossary.Term("leg", "legs") + " " + mathfmt.VarHTML("a") + " and " + mathfmt.VarHTML("b") + ") and the long side (the " + glossary.Term("hypotenuse") + " " + mathfmt.VarHTML("c") + ") always fit " +
				mathfmt.MathHTML(mathfmt.VarHTML("a")+squaredHTML+" + "+mathfmt.VarHTML("b")+squaredHTML+" = "+mathfmt.VarHTML("c")+squaredHTML) + ". Try the classic 3-4-5 triangle: 9 + 16 = 25 ✓. " +
				"<b>Trig ratios:</b> if you know an angle, the sides keep fixed proportions. For every right triangle with a 30° angle, the side opposite it is exactly half the hypotenuse. " +
				"That fixed fraction is called sin 30° = 0.5. " + glossary.Term("sohcahtoa") + " tells you which ratio uses which sides.",
			Method: []string{
				"Label the sides. The hypotenuse is the longest side, across from the square corner. From the angle you're given, the side across from it is the <b>opposite</b> side, and the one next to it is the <b>adjacent</b> side.",
				"Know two sides and want the third? Use " + mathfmt.MathHTML(mathfmt.VarHTML("a")+squaredHTML+" + "+mathfmt.VarHTML("b")+squaredHTML+" = "+mathfmt.VarHTML("c")+squaredHTML) + ", then take a square root.",
				"Know an angle and one side? Pick the SOH-CAH-TOA ratio that uses the side you know and the side you want: Sin = Opposite/Hypotenuse, Cos = Adjacent/Hypotenuse, Tan = Opposite/Adjacent.",
				"Write the ratio with numbers and solve: e.g. sin 30° = " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(varX, "10")) + " gives " + mathfmt.MathHTML(varX+" = 10 × sin 30° = 5") + ".",
				"Use a calculator in <b>degree</b> mode and round only at the end. Check that the hypotenuse is still the longest side.",
			},
			Tip: "Round to the nearest tenth, e.g. 8.9.",
		},
		"unit_circle": {
			Words: []string{"unit_circle", "reference_angle", "quadrant", "sine_cosine"},
			Idea:  "For special angles (multiples of 30° and 45°), sine, cosine and tangent have exact values. You find them from a small set of basic values, plus a sign that depends on where the angle points.",
			Figures: []string{
				figures.Figure(figures.UnitCircle{Angles: figures.SpecialAngles, LabelDegrees: true}.SVG(),
					"The special angles: every 30° and every 45° around the circle."),
				figures.Figure(figures.UnitCircle{Angles: []int{30, 45, 60}, LabelCoords: true}.SVG(),
					"The first-quadrant points. Each point is (cos θ, sin θ). Every other special point is one of these flipped across an axis."),
				figures.Figure(figures.UnitCircle{Angles: []int{30, 150}, LabelCoords: true, Highlight: &degrees150, AngleName: "150°"}.SVG(),
					"150° is the 30° point flipped to the left: the same height (sin 150° = 1/2) but a negative x (cos 150° = −√3/2). The triangle's corner at the center is the reference angle, 30°."),
				figures.Figure(figures.QuadrantSigns(0),
					"Signs by quadrant: “All Students Take Calculus”. All positive in I, Sine in II, Tangent (sin ÷ cos) in III, Cosine in IV."),
			},
			Why: "On the " + glossary.Term("unit_circle") + " (radius 1, center (0, 0)), an angle " + theta + " (theta, just a name for an angle) points to a spot on the circle. That spot's " + varX + "-coordinate is cos " + theta + " and its " + varY + "-coordinate is sin " + theta + ". " +
				"At 150° the point is a mirror image of the 30° point, flipped to the left side. So it has the same height (sin 150° = sin 30° = " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("1", "2")) + "), but its " + varX + "-value is negative. " +
				"That's why you only need the values for 30°, 45°, and 60° (the " + glossary.Term("reference_angle", "reference angles") + "), plus the right sign.",
			Method: []string{
				"If the angle is in radians, change it to degrees (replace π with 180°).",
				"Find the reference angle: the distance from the angle to the nearest side of the horizontal axis (to 0°, 180°, or 360°).",
				"Recall the basic value: sin 30° = " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("1", "2")) + ", sin 45° = " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.SqrtHTML("2"), "2")) + ", sin 60° = " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.SqrtHTML("3"), "2")) + ". Cosine goes in the reverse order (cos 30° = " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.SqrtHTML("3"), "2")) + ", cos 60° = " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("1", "2")) + "). Tangent = sine ÷ cosine.",
				"Choose the sign from the " + glossary.Term("quadrant") + ". Memory trick “All Students Take Calculus”: All positive in I, only Sine in II, only Tangent in III, only Cosine in IV.",
				"For angles on an axis (0°, 90°, 180°, 270°), just read the point: e.g. 180° is (−1, 0), so cos 180° = −1 and sin 180° = 0.",
			},
			Tip: "Type exact values like sqrt(3)/2 or -1/2.",
		},
		"trig_identity": {
			Words: []string{"identity", "sine_cosine", "quadrant", "square_root"},
			Idea:  "Sine and cosine are linked by an " + glossary.Term("identity") + " (a rule that's always true): " + mathfmt.MathHTML("sin"+squaredHTML+theta+" + cos"+squaredHTML+theta+" = 1") + ". So if you know one, you can find the other.",
			Figures: []string{
				figures.Figure(trigIdentityLessonTriangle(),
					"The point for θ is (cos θ, sin θ). Its triangle has legs cos θ and sin θ and hypotenuse 1, so the Pythagorean theorem gives cos²θ + sin²θ = 1."),
				figures.Figure(figures.QuadrantSigns(0),
					"The square root gives ±. The quadrant picks the sign: cos θ is the x-coordinate, sin θ the y-coordinate."),
			},
			Why: "This is just the Pythagorean theorem on the unit circle. The point for angle " + theta + " (theta, a name for the angle) is (cos " + theta + ", sin " + theta + "). It forms a right triangle with sides cos " + theta + " and sin " + theta + ", and the hypotenuse is the radius 1. " +
				"So " + mathfmt.MathHTML("cos"+squaredHTML+theta+" + sin"+squaredHTML+theta+" = 1"+squaredHTML+" = 1") + ". (" + mathfmt.MathHTML("sin"+squaredHTML+theta) + " means (sin " + theta + ")" + squaredHTML + ".) " +
				"Example: if sin " + theta + " = " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("3", "5")) + ", then " + mathfmt.MathHTML("cos"+squaredHTML+theta+" = 1 − "+mathfmt.StackedFractionHTML("9", "25")+" = "+mathfmt.StackedFractionHTML("16", "25")) + ", so cos " + theta + " = ±" + mathfmt.MathHTML(mathfmt.StackedFractionHTML("4", "5")) + ". The quadrant decides + or −.",
			Method: []string{
				"Square the value you know: " + mathfmt.MathHTML("("+mathfmt.StackedFractionHTML("3", "5")+")"+squaredHTML+" = "+mathfmt.StackedFractionHTML("9", "25")) + ".",
				"Subtract from 1 (think of 1 as " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("25", "25")) + "): " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("25", "25")+" − "+mathfmt.StackedFractionHTML("9", "25")+" = "+mathfmt.StackedFractionHTML("16", "25")) + ".",
				"Take the " + glossary.Term("square_root") + " of the top and bottom: " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("4", "5")) + ". The answer is + or − this.",
				"Pick the sign from the " + glossary.Term("quadrant") + ". Cosine is the " + varX + "-coordinate, so it's positive on the right (I, IV) and negative on the left (II, III). Sine is the " + varY + "-coordinate: positive on top (I, II), negative on the bottom (III, IV).",
				"Need tangent? Divide: tan " + theta + " = sin " + theta + " ÷ cos " + theta + ".",
			},
			Tip: "Type a fraction like -4/5.",
		},
	})
}

// funcEvalLessonGraph graphs f(x) = 5 − (x − 3)² and shows f(2) = 4
// read off it: up from x = 2 to the curve, then across to the y-axis.
func funcEvalLessonGraph() string {
	plane := figures.NewPlane(-2, 7, -2, 6)
	plane.Curve(func(x float64) float64 { return 5 - (x-3)*(x-3) }, figures.PenMain)
	plane.Segment(2, 0, 2, 4, figures.PenRise).Segment(2, 4, 0, 4, figures.PenRun)
	plane.Point(2, 4, "(2, 4)", "nw")
	return plane.SVG("reading f(2) from a graph")
}

// domainLessonSquareRoot graphs √(x − 2) with its domain x ≥ 2 shaded.
func domainLessonSquareRoot() string {
	plane := figures.NewPlane(-2, 9, -2, 4)
	plane.CurveOn(func(x float64) float64 { return math.Sqrt(x - 2) }, 2, 9, figures.PenMain)
	plane.AxisInterval(2, math.Inf(1), true, false)
	plane.Point(2, 0, "starts at 2", "nw").CurveLabel(6, 2, "y = √(x − 2)", "se", figures.PenMain)
	return plane.SVG("graph of the square root of x minus 2")
}

// domainLessonDivision graphs 1/(x − 3), which has a wall at x = 3, with its
// domain (everything but 3) shaded.
func domainLessonDivision() string {
	plane := figures.NewPlane(-3, 8, -4, 4)
	plane.VerticalLine(3, figures.PenGuide)
	plane.Curve(func(x float64) float64 { return 1 / (x - 3) }, figures.PenMain)
	plane.Label(3, 3.5, "x = 3 not allowed", "e")
	return plane.SVG("graph of 1 over x minus 3")
}

// divisionDomainNumberLine shades every number except 3: the domain of 1/(x − 3).
func divisionDomainNumberLine() string {
	return figures.NewNumberLine(-3, 8).Shade(math.Inf(-1), 3, false, false).Shade(3, math.Inf(1), false, false).SVG("every number except 3")
}

// inverseLessonMirror graphs f(x) = 2x + 1 and its inverse, mirrored across y = x.
func inverseLessonMirror() string {
	plane := figures.NewPlane(-4, 6, -4, 6)
	plane.Line(1, 0, figures.PenGuide)
	plane.Line(2, 1, figures.PenMain)
	plane.Line(0.5, -0.5, figures.PenSecond)
	plane.Segment(1, 3, 3, 1, figures.PenGuide)
	plane.Point(1, 3, "(1, 3)", "nw").Point(3, 1, "(3, 1)", "se")
	plane.CurveLabel(4.6, 4.6, "y = x", "se", figures.PenParent)
	return plane.SVG("a function and its inverse")
}

// transformLessonParabola draws x² (dashed) and (x − h)² + k, with arrows
// moving the bottom of the U from (0, 0) to (h, k).
func transformLessonParabola(h, k float64) string {
	plane := figures.NewPlane(-6, 6, -5, 7)
	plane.Curve(func(x float64) float64 { return x * x }, figures.PenParent)
	plane.Curve(func(x float64) float64 { return (x-h)*(x-h) + k }, figures.PenMain)
	if h != 0 {
		plane.Arrow(0, 0, h, 0, figures.PenRun)
	}
	if k != 0 {
		plane.Arrow(h, 0, h, k, figures.PenRise)
	}
	plane.Point(h, k, "", "")
	return plane.SVG("shifted parabola")
}

// expGrowthLessonChart graphs 100 × multiplier^t for 30 years.
func expGrowthLessonChart(multiplier float64, prefix, what string) string {
	top := 120.0
	if multiplier > 1 {
		top = 100 * math.Pow(multiplier, 30) * 1.1
	}
	chart := figures.NewChart(0, 30, 0, top, "years", what)
	chart.YPrefix = prefix
	chart.Curve(func(t float64) float64 { return 100 * math.Pow(multiplier, t) }, figures.PenMain)
	after10 := 100 * math.Pow(multiplier, 10)
	side := "nw" // a rising curve leaves the space above and to the left empty
	if multiplier < 1 {
		side = "ne" // a falling curve leaves the space above and to the right empty
	}
	chart.PointWithGuides(10, after10, "after 10 years: "+prefix+mathfmt.FormatFloat(after10, 2), side)
	return chart.SVG("exponential model")
}

// logEvalLessonMirror graphs y = 2^x and y = log₂x, mirrored across y = x.
func logEvalLessonMirror() string {
	plane := figures.NewPlane(-3, 9, -3, 9)
	plane.Line(1, 0, figures.PenGuide)
	plane.Curve(func(x float64) float64 { return math.Pow(2, x) }, figures.PenMain)
	plane.Curve(math.Log2, figures.PenSecond)
	plane.Point(3, 8, "(3, 8)", "w").Point(8, 3, "(8, 3)", "s")
	plane.Point(0, 1, "(0, 1)", "nw").Point(1, 0, "(1, 0)", "se")
	return plane.SVG("2 to the x and log base 2 of x")
}

// expEqLessonCrossing shows 2^x = 10 solved as a crossing point.
func expEqLessonCrossing() string {
	chart := figures.NewChart(0, 5, 0, 16, "x", "y")
	chart.HorizontalLine(10, figures.PenSecond)
	chart.Curve(func(x float64) float64 { return math.Pow(2, x) }, figures.PenMain)
	chart.PointWithGuides(math.Log2(10), 10, "x ≈ 3.32", "nw")
	return chart.SVG("2 to the x meets 10")
}

// trigIdentityLessonTriangle draws the right triangle inside the unit circle
// for an angle θ: legs cos θ and sin θ, hypotenuse 1.
func trigIdentityLessonTriangle() string {
	theta := 35 * math.Pi / 180
	x, y := math.Cos(theta), math.Sin(theta)
	plane := figures.NewPlane(-1.4, 1.4, -1.4, 1.4)
	plane.Curve(func(t float64) float64 { return math.Sqrt(1 - t*t) }, figures.PenParent)
	plane.Curve(func(t float64) float64 { return -math.Sqrt(1 - t*t) }, figures.PenParent)
	plane.Segment(0, 0, x, 0, figures.PenRun).Segment(x, 0, x, y, figures.PenRise).Segment(0, 0, x, y, figures.PenMain)
	plane.Label(x/2, 0, "cos θ", "s").Label(x, y/2, "sin θ", "e").Label(x/2, y/2, "1", "nw")
	plane.Label(0.12, 0.03, "θ", "e")
	plane.Point(x, y, "(cos θ, sin θ)", "ne")
	return plane.SVG("the triangle in the unit circle")
}
