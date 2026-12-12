package lessons

// Lessons for Arithmetic & Fractions, Exponents & Radicals, and Equations & Inequalities.

import (
	"math"
	"strconv"

	"github.com/BosBJJ/infinitutor/internal/figures"
	"github.com/BosBJJ/infinitutor/internal/glossary"
	"github.com/BosBJJ/infinitutor/internal/mathfmt"
)

func init() {
	varY := mathfmt.VarHTML("y")

	registerLessons(map[string]Lesson{
		// ---------- Arithmetic & Fractions ----------
		"int_ops": {
			Words: []string{"integer", "negative", "opposite", "product", "quotient"},
			Idea: "An " + glossary.Term("integer") + " is a whole number that can be positive, zero, or " + glossary.Term("negative", "negative") +
				". Working with negatives comes down to two things: the size of the answer, and its sign.",
			Figures: []string{
				figures.Figure(integerJumps(-3, 5).SVG("number line: −3 + 5"),
					"−3 + 5: start at −3 and jump 5 to the right. You land on 2."),
				figures.Figure(integerJumps(5, -3).SVG("number line: 5 + (−3)"),
					"5 + (−3): adding a negative jumps left. You land on 2, the same as 5 − 3."),
				figures.Figure(integerJumps(5, 3).SVG("number line: 5 − (−3)"),
					"5 − (−3) = 5 + 3: subtracting a negative is the opposite move, so jump right. You land on 8."),
			},
			Why: "Think of a number line. Adding a positive number moves you right and adding a negative moves you left, so " +
				mathfmt.MathHTML("5 + (−3)") + " lands on " + mathfmt.MathHTML("2") + ", just like " + mathfmt.MathHTML("5 − 3") + ". Subtracting means doing the " +
				glossary.Term("opposite") + " move, so " + mathfmt.MathHTML("5 − (−3)") + " moves right and gives " + mathfmt.MathHTML("8") + ". For multiplying, " +
				mathfmt.MathHTML("3 × (−2)") + " means three groups of " + mathfmt.MathHTML("−2") + ": " + mathfmt.MathHTML("−2 + (−2) + (−2) = −6") +
				". So one negative sign makes the answer negative, and a second negative flips it back to positive.",
			Method: []string{
				"<b>Adding:</b> start at the first number on a number line. Move right for a positive number, left for a negative one.",
				"<b>Subtracting:</b> change it into adding the opposite: " + mathfmt.MathHTML("7 − (−4) = 7 + 4 = 11") +
					". Then add as above.",
				"<b>Multiplying or dividing:</b> first ignore the signs and work out the size: for " + mathfmt.MathHTML("(−6) × 4") + " that is " + mathfmt.MathHTML("6 × 4 = 24") + ".",
				"Then choose the sign. Same signs give a positive answer, different signs give a negative one. So " + mathfmt.MathHTML("(−6) × 4 = −24") +
					" and " + mathfmt.MathHTML("(−6) × (−4) = 24") + ".",
				"Self-check a division by multiplying back: " + mathfmt.MathHTML("(−12) ÷ 3 = −4") + " because " + mathfmt.MathHTML("(−4) × 3 = −12") + ".",
			},
			Tip: "Don't mix up the two rules. “Two negatives make a positive” is for multiplying and dividing. When adding, " +
				mathfmt.MathHTML("−3 + (−5)") + " is " + mathfmt.MathHTML("−8") + ", not " + mathfmt.MathHTML("8") + ".",
		},
		"order_ops": {
			Words: []string{"order_of_operations", "exponent", "product"},
			Idea: "When a problem mixes several operations, the " + glossary.Term("order_of_operations") +
				" says which one to do first, so everyone gets the same answer.",
			Why: "Without a fixed order, " + mathfmt.MathHTML("2 + 3 × 4") + " could be read as " + mathfmt.MathHTML("5 × 4 = 20") + " or as " + mathfmt.MathHTML("2 + 12 = 14") +
				". Mathematicians agreed on one rule so this can't happen: the answer is " + mathfmt.MathHTML("14") +
				". Multiplication goes before addition because " + mathfmt.MathHTML("3 × 4") + " is shorthand for " + mathfmt.MathHTML("4 + 4 + 4") +
				", so it is one bundled amount and has to be worked out before you add anything to it.",
			Method: []string{
				"<b>Parentheses</b> first: work out everything inside them. They mean “do this part first”.",
				"<b>Exponents</b> next: " + mathfmt.MathHTML("3"+mathfmt.SuperscriptHTML("2")) + " means " + mathfmt.MathHTML("3 × 3 = 9") + ", not " + mathfmt.MathHTML("3 × 2") + ".",
				"<b>Multiplication and division</b> next, working from left to right.",
				"<b>Addition and subtraction</b> last, also from left to right.",
				"Rewrite the whole problem after each step. Doing one operation at a time makes mistakes much easier to spot.",
			},
			Tip: "A number written right next to parentheses means multiply: " + mathfmt.MathHTML("5(2)") + " is " + mathfmt.MathHTML("5 × 2 = 10") +
				". Some people remember the order as PEMDAS.",
		},
		"frac_simplify": {
			Words: []string{"fraction", "numerator", "denominator", "gcf", "lowest_terms"},
			Idea:  "A " + glossary.Term("fraction") + " is in " + glossary.Term("lowest_terms") + " when no whole number bigger than 1 divides evenly into both its top and its bottom.",
			Figures: []string{
				figures.Figure(figures.FractionBars(
					figures.Bar{Parts: 8, Shaded: 6, Label: "6/8"},
					figures.Bar{Parts: 4, Shaded: 3, Label: "3/4", Pen: figures.PenSecond},
				), "6/8 and 3/4 cover the same amount of the bar. Dividing top and bottom by 2 just makes the pieces twice as big."),
			},
			Why: "Cut a pizza into 4 slices and eat 2: you've eaten " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("2", "4")) + " of it, which is the same amount as " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("1", "2")) +
				". Dividing the top and the bottom by the same number (here 2) gives bigger, fewer pieces, but the amount stays the same. That's because it's the same as dividing by " +
				mathfmt.MathHTML(mathfmt.StackedFractionHTML("2", "2")+" = 1") + ", and dividing by 1 changes nothing.",
			Method: []string{
				"Find the " + glossary.Term("gcf") + ": the biggest number that divides evenly into both the " + glossary.Term("numerator") + " (top) and the " +
					glossary.Term("denominator") + " (bottom). For " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("12", "18")) + ", list what divides 12 (1, 2, 3, 4, 6, 12) and pick the biggest that also divides 18: 6.",
				"Divide the top and the bottom by that number: " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("12 ÷ 6", "18 ÷ 6")+" = "+mathfmt.StackedFractionHTML("2", "3")) + ".",
				"Self-check: can any number bigger than 1 still divide both? 2 and 3 have no common factor, so you're done.",
				"If you can't spot the GCF, divide by any common factor (like 2) and repeat until nothing more divides both.",
			},
			Tip: "Only divide. Never subtract the same number from the top and bottom: " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("3", "4")) + " is not the same as " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("2", "3")) + ".",
		},
		"frac_addsub": {
			Words: []string{"denominator", "numerator", "lcd", "multiple", "lowest_terms"},
			Idea:  "You can only add or subtract fractions when their bottom numbers match. If they don't, rewrite them so they do, then combine the tops.",
			Figures: []string{
				figures.Figure(figures.FractionBars(
					figures.Bar{Parts: 2, Shaded: 1, Label: "1/2"},
					figures.Bar{Parts: 4, Shaded: 1, Label: "1/4", Pen: figures.PenSecond},
				), "A half and a quarter are different-size pieces, so you can't just count them together."),
				figures.Figure(figures.FractionBars(
					figures.Bar{Parts: 4, Shaded: 2, Label: "1/2 = 2/4"},
					figures.Bar{Parts: 4, Shaded: 1, Label: "1/4", Pen: figures.PenSecond},
					figures.Bar{Parts: 4, Shaded: 3, Label: "3/4"},
				), "Cut the half into two quarters. Now every piece is a quarter: 2 quarters + 1 quarter = 3 quarters."),
			},
			Why: "The " + glossary.Term("denominator") + " says what size each piece is. " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("1", "2")+" + "+mathfmt.StackedFractionHTML("1", "4")) +
				" is half a pizza plus a quarter of a pizza, and you can't just add 1 + 1 because the pieces are different sizes. Cut the half into two quarters: " +
				mathfmt.MathHTML(mathfmt.StackedFractionHTML("1", "2")+" = "+mathfmt.StackedFractionHTML("2", "4")) + ". Now all the pieces are quarters, so " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("2", "4")+" + "+mathfmt.StackedFractionHTML("1", "4")+" = "+mathfmt.StackedFractionHTML("3", "4")) + ".",
			Method: []string{
				"Find the " + glossary.Term("lcd") + ": the smallest number that both denominators divide into. Count by the bigger one until the smaller one divides it. For 4 and 6: 6, 12. 4 divides 12, so the LCD is 12.",
				"Rewrite each fraction with the LCD on the bottom by multiplying its top and bottom by the same number: " +
					mathfmt.MathHTML(mathfmt.StackedFractionHTML("1", "4")+" = "+mathfmt.StackedFractionHTML("1 × 3", "4 × 3")+" = "+mathfmt.StackedFractionHTML("3", "12")) + " and " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("1", "6")+" = "+mathfmt.StackedFractionHTML("2", "12")) + ".",
				"Add or subtract the " + glossary.Term("numerator", "numerators") + " (tops). Keep the bottom the same: " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("3", "12")+" + "+mathfmt.StackedFractionHTML("2", "12")+" = "+mathfmt.StackedFractionHTML("5", "12")) + ".",
				"Simplify to " + glossary.Term("lowest_terms") + " if you can.",
				"Self-check: is the answer a sensible size? " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("1", "4")+" + "+mathfmt.StackedFractionHTML("1", "6")) + " should be a bit less than " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("1", "2")) + ", and " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("5", "12")) + " is.",
			},
			Tip: "Never add the bottoms. " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("1", "2")+" + "+mathfmt.StackedFractionHTML("1", "2")) + " is " + mathfmt.MathHTML("1") + ", not " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("2", "4")) + ".",
		},
		"frac_muldiv": {
			Words: []string{"numerator", "denominator", "reciprocal", "lowest_terms"},
			Idea:  "To multiply fractions, multiply straight across: top times top, bottom times bottom. To divide, flip the second fraction and multiply.",
			Figures: []string{
				figures.Figure(figures.FractionOfFraction(1, 2, 1, 3, "1/3", "1/2 of it"),
					"1/2 × 1/3 means half of a third. Shade a third (orange column), then take half of it (blue). The blue part is 1 of 6 equal boxes: 1/6."),
				figures.Figure(figures.FractionOfFraction(2, 3, 3, 5, "3/5", "2/3 of it"),
					"2/3 × 3/5: 3 of 5 columns, then 2 of 3 rows of those. 6 of the 15 boxes are blue, so the answer is 6/15 = 2/5."),
			},
			Why: mathfmt.MathHTML(mathfmt.StackedFractionHTML("1", "2")+" × "+mathfmt.StackedFractionHTML("1", "3")) + " means half of a third. Cut a third of a pizza in half and you get a sixth, and top × top over bottom × bottom gives " +
				mathfmt.MathHTML(mathfmt.StackedFractionHTML("1 × 1", "2 × 3")+" = "+mathfmt.StackedFractionHTML("1", "6")) + ". Dividing asks “how many of these fit?”: " + mathfmt.MathHTML("3 ÷ "+mathfmt.StackedFractionHTML("1", "2")) +
				" asks how many halves fit into 3 pizzas. The answer is 6, which is the same as " + mathfmt.MathHTML("3 × 2") + ". Dividing by " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("1", "2")) +
				" is the same as multiplying by its " + glossary.Term("reciprocal") + ", " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("2", "1")) + ".",
			Method: []string{
				"<b>Multiplying:</b> multiply the " + glossary.Term("numerator", "numerators") + " to get the new top and the " + glossary.Term("denominator", "denominators") +
					" to get the new bottom: " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("2", "3")+" × "+mathfmt.StackedFractionHTML("3", "5")+" = "+mathfmt.StackedFractionHTML("6", "15")) + ". You don't need a common denominator.",
				"<b>Dividing:</b> keep the first fraction, change ÷ to ×, and flip the second fraction: " +
					mathfmt.MathHTML(mathfmt.StackedFractionHTML("2", "3")+" ÷ "+mathfmt.StackedFractionHTML("4", "5")+" = "+mathfmt.StackedFractionHTML("2", "3")+" × "+mathfmt.StackedFractionHTML("5", "4")) + ". Then multiply as above.",
				"Simplify to " + glossary.Term("lowest_terms") + ": " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("6", "15")+" = "+mathfmt.StackedFractionHTML("2", "5")) + " (divide top and bottom by 3).",
				"Signs follow the integer rules: one negative makes the answer negative, two make it positive.",
			},
			Tip: "When dividing, flip only the <b>second</b> fraction (the one you are dividing by), never the first.",
		},
		"percent": {
			Words: []string{"percent", "decimal", "product"},
			Idea:  "A " + glossary.Term("percent") + " is a number “out of 100”. To find a percent of something, change the percent to a " + glossary.Term("decimal") + " and multiply.",
			Figures: []string{
				figures.Figure(figures.PercentGrid(25, "25%"),
					"25% means 25 out of 100: a quarter of the whole grid. A quarter of 80 is 20."),
			},
			Why: "“Per cent” means “per hundred”, so 25% is " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("25", "100")) + ", or 0.25. In a percent problem, “of” means multiply. So 25% of 80 is " +
				mathfmt.MathHTML("0.25 × 80 = 20") + ". That makes sense: 25% is a quarter, and a quarter of 80 is 20. Going the other way, 20 out of 80 is " +
				mathfmt.MathHTML(mathfmt.StackedFractionHTML("20", "80")+" = 0.25") + ", and multiplying by 100 turns that back into 25%.",
			Method: []string{
				"<b>Percent to decimal:</b> divide by 100, which moves the decimal point two places left: 15% = 0.15 and 120% = 1.2.",
				"<b>“What is p% of n?”</b> Multiply: the decimal × n. For 15% of 60, that's " + mathfmt.MathHTML("0.15 × 60 = 9") + ".",
				"<b>“a is what percent of b?”</b> Divide the part by the whole, then multiply by 100: " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("9", "60")+" = 0.15") + ", and " + mathfmt.MathHTML("0.15 × 100 = 15") + ", so 15%.",
				"<b>Discounts:</b> find the discount (percent × price) and subtract it from the price. Or multiply by what's left: 20% off means you pay 80%.",
				"Self-check: under 100% should give less than you started with, and over 100% should give more.",
			},
			Tip: "When the question says “enter just the number”, type 15, not 15% or 0.15.",
		},

		// ---------- Exponents & Radicals ----------
		"exp_rules": {
			Words: []string{"exponent", "base", "coefficient", "power"},
			Idea:  "An " + glossary.Term("exponent") + " counts how many times the " + glossary.Term("base") + " is multiplied by itself. Every exponent rule comes from simply counting those copies.",
			Why: mathfmt.MathHTML(mathfmt.VarPowerHTML("x", 2)) + " means " + mathfmt.MathHTML(varX+" · "+varX) + " and " + mathfmt.MathHTML(mathfmt.VarPowerHTML("x", 3)) + " means " + mathfmt.MathHTML(varX+" · "+varX+" · "+varX) + ". So " +
				mathfmt.MathHTML(mathfmt.VarPowerHTML("x", 2)+" · "+mathfmt.VarPowerHTML("x", 3)) + " is 2 + 3 = 5 " + varX + "'s multiplied together, which is " + mathfmt.MathHTML(mathfmt.VarPowerHTML("x", 5)) + ": you add the exponents. " +
				mathfmt.MathHTML("("+mathfmt.VarPowerHTML("x", 2)+")"+mathfmt.SuperscriptHTML("3")) + " is three copies of " + mathfmt.MathHTML(mathfmt.VarPowerHTML("x", 2)) + ", which is 2 + 2 + 2 = 6 " + varX + "'s, so you multiply the exponents. In " +
				mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.VarPowerHTML("x", 5), mathfmt.VarPowerHTML("x", 2))) + ", two " + varX + "'s on the bottom cancel two on top, leaving 5 − 2 = 3, so you subtract.",
			Method: []string{
				"Deal with the numbers in front (the " + glossary.Term("coefficient", "coefficients") + ") separately, using ordinary arithmetic.",
				"<b>Multiplying</b> powers with the same base: add the exponents: " + mathfmt.MathHTML(mathfmt.VarPowerHTML("x", 4)+" · "+mathfmt.VarPowerHTML("x", 3)+" = "+mathfmt.VarPowerHTML("x", 7)) + ".",
				"<b>Raising a power to a power:</b> multiply the exponents: " + mathfmt.MathHTML("("+mathfmt.VarPowerHTML("x", 4)+")"+mathfmt.SuperscriptHTML("2")+" = "+mathfmt.VarPowerHTML("x", 8)) +
					". The outside exponent applies to the number in front too: " + mathfmt.MathHTML("(3"+mathfmt.VarPowerHTML("x", 2)+")"+mathfmt.SuperscriptHTML("2")+" = 9"+mathfmt.VarPowerHTML("x", 4)) + ".",
				"<b>Dividing</b> powers with the same base: subtract the exponents: " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(mathfmt.VarPowerHTML("x", 7), mathfmt.VarPowerHTML("x", 3))+" = "+mathfmt.VarPowerHTML("x", 4)) + ".",
				"Self-check: if you're unsure, write out the " + varX + "'s and count them.",
			},
			Tip: "Type exponents with ^, like 6x^5. In " + mathfmt.MathHTML("(2"+mathfmt.VarPowerHTML("x", 3)+")"+mathfmt.SuperscriptHTML("2")) + " don't forget to square the 2 as well.",
		},
		"neg_exp": {
			Words: []string{"exponent", "reciprocal", "base"},
			Idea:  "A zero exponent always gives 1, and a negative exponent means “1 over” the matching positive power.",
			Why: "Look at the pattern: " + mathfmt.MathHTML("2"+mathfmt.SuperscriptHTML("3")+" = 8") + ", " + mathfmt.MathHTML("2"+mathfmt.SuperscriptHTML("2")+" = 4") + ", " + mathfmt.MathHTML("2"+mathfmt.SuperscriptHTML("1")+" = 2") +
				". Each time the " + glossary.Term("exponent") + " drops by 1, you divide by 2. Keep going: " + mathfmt.MathHTML("2"+mathfmt.SuperscriptHTML("0")+" = 2 ÷ 2 = 1") + ", then " +
				mathfmt.MathHTML("2"+mathfmt.SuperscriptHTML("−1")+" = "+mathfmt.StackedFractionHTML("1", "2")) + ", then " + mathfmt.MathHTML("2"+mathfmt.SuperscriptHTML("−2")+" = "+mathfmt.StackedFractionHTML("1", "4")) + ". The negative exponent didn't make anything negative. It moved the power to the bottom of a fraction.",
			Method: []string{
				"<b>Zero exponent:</b> any nonzero number to the power 0 is 1: " + mathfmt.MathHTML("7"+mathfmt.SuperscriptHTML("0")+" = 1") + ".",
				"<b>Negative exponent:</b> write it as 1 over the positive power (the " + glossary.Term("reciprocal") + "): " +
					mathfmt.MathHTML("3"+mathfmt.SuperscriptHTML("−2")+" = "+mathfmt.StackedFractionHTML("1", "3"+mathfmt.SuperscriptHTML("2"))+" = "+mathfmt.StackedFractionHTML("1", "9")) + ".",
				"<b>Fraction with a negative exponent:</b> flip the fraction and make the exponent positive: " +
					mathfmt.MathHTML("("+mathfmt.StackedFractionHTML("2", "3")+")"+mathfmt.SuperscriptHTML("−2")+" = ("+mathfmt.StackedFractionHTML("3", "2")+")"+mathfmt.SuperscriptHTML("2")+" = "+mathfmt.StackedFractionHTML("9", "4")) + ".",
				"Work out the power, then simplify or add the fractions as usual.",
			},
			Tip: mathfmt.MathHTML("3"+mathfmt.SuperscriptHTML("−2")) + " is " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("1", "9")) + ", not " + mathfmt.MathHTML("−9") + ". A negative exponent never makes the answer negative.",
		},
		"sci_notation": {
			Words: []string{"scientific_notation", "exponent", "power"},
			Idea: glossary.Term("scientific_notation", "Scientific notation") + " writes a number as (a number from 1 up to, but not including, 10) × (a " + glossary.Term("power") +
				" of 10). It's a short way to write very big or very small numbers.",
			Why: mathfmt.MathHTML("10"+mathfmt.SuperscriptHTML("3")+" = 10 × 10 × 10 = 1000") + ", so " + mathfmt.MathHTML("3.2 × 10"+mathfmt.SuperscriptHTML("3")+" = 3200") +
				": the exponent says how many places to move the decimal point. When multiplying, you can regroup because order doesn't matter: " +
				mathfmt.MathHTML("(2 × 10"+mathfmt.SuperscriptHTML("3")+")(4 × 10"+mathfmt.SuperscriptHTML("5")+") = (2 × 4) × (10"+mathfmt.SuperscriptHTML("3")+" × 10"+mathfmt.SuperscriptHTML("5")+") = 8 × 10"+mathfmt.SuperscriptHTML("8")) +
				". The exponents add, just as " + mathfmt.MathHTML(mathfmt.VarPowerHTML("x", 3)+" · "+mathfmt.VarPowerHTML("x", 5)+" = "+mathfmt.VarPowerHTML("x", 8)) + ".",
			Method: []string{
				"Multiply the two front numbers together.",
				"Multiply the powers of 10 by adding their " + glossary.Term("exponent", "exponents") + ". Watch the signs: " + mathfmt.MathHTML("10"+mathfmt.SuperscriptHTML("6")+" × 10"+mathfmt.SuperscriptHTML("−2")+" = 10"+mathfmt.SuperscriptHTML("4")) + ".",
				"If the front number is now 10 or more, move its decimal point one place left and add 1 to the exponent: " +
					mathfmt.MathHTML("25 × 10"+mathfmt.SuperscriptHTML("4")+" = 2.5 × 10"+mathfmt.SuperscriptHTML("5")) + ". This keeps the value the same, because you divided by 10 and multiplied by 10.",
				"Self-check: the front number must be at least 1 and less than 10.",
			},
			Tip: "Type the answer like 3.25*10^7 (or 3.25x10^7).",
		},
		"sqrt_simplify": {
			Words: []string{"square_root", "perfect_square", "radical", "radicand", "factor"},
			Idea:  "A " + glossary.Term("square_root") + " is simplified when no " + glossary.Term("perfect_square") + " bigger than 1 divides the number under the root. Pull any perfect square out of the root.",
			Figures: []string{
				figures.Figure(figures.SquareArea(6, "side 6", "area 36"),
					"√36 = 6: a square made of 36 small squares is 6 on each side, because 6 × 6 = 36."),
			},
			Why: "The square root of a product is the product of the square roots: " + mathfmt.MathHTML(mathfmt.SqrtHTML("4 × 9")+" = "+mathfmt.SqrtHTML("36")+" = 6") + ", and " +
				mathfmt.MathHTML(mathfmt.SqrtHTML("4")+" × "+mathfmt.SqrtHTML("9")+" = 2 × 3 = 6") + " too. So " + mathfmt.MathHTML(mathfmt.SqrtHTML("12")+" = "+mathfmt.SqrtHTML("4 × 3")+" = "+mathfmt.SqrtHTML("4")+" × "+mathfmt.SqrtHTML("3")+" = 2"+mathfmt.SqrtHTML("3")) +
				". The 4 comes out as a 2, because " + mathfmt.MathHTML("2 × 2 = 4") + ". The 3 has to stay inside, because no whole number times itself makes 3.",
			Method: []string{
				"Know the perfect squares: 4, 9, 16, 25, 36, 49, 64, 81, 100 (these are " + mathfmt.MathHTML("2 × 2") + ", " + mathfmt.MathHTML("3 × 3") + ", and so on).",
				"Find the <b>biggest</b> perfect square that divides the number under the root (the " + glossary.Term("radicand") + "). For 72, try 36: " + mathfmt.MathHTML("72 = 36 × 2") + ".",
				"Split the root: " + mathfmt.MathHTML(mathfmt.SqrtHTML("72")+" = "+mathfmt.SqrtHTML("36")+" × "+mathfmt.SqrtHTML("2")) + ".",
				"Take the square root of the perfect square: " + mathfmt.MathHTML(mathfmt.SqrtHTML("36")+" = 6") + ", so " + mathfmt.MathHTML(mathfmt.SqrtHTML("72")+" = 6"+mathfmt.SqrtHTML("2")) + ".",
				"Self-check: square your answer: " + mathfmt.MathHTML("6 × 6 × 2 = 72") + ". Also make sure no perfect square still divides the number left inside.",
			},
			Tip: "If you use a smaller perfect square (like 4 for 72), you'll get " + mathfmt.MathHTML("3"+mathfmt.SqrtHTML("8")) + ", which still isn't finished. Keep going until nothing more comes out. To type an answer like 6√2, write <b>6sqrt(2)</b> (or 6√2).",
		},
		"rational_exp": {
			Words: []string{"exponent", "square_root", "cube_root", "power", "reciprocal"},
			Idea:  "A fraction in the " + glossary.Term("exponent") + " means a root and a power together. The bottom number says which root, and the top number says which power.",
			Why: mathfmt.MathHTML("9"+mathfmt.SuperscriptHTML("1/2")) + " times itself is " + mathfmt.MathHTML("9"+mathfmt.SuperscriptHTML("1/2 + 1/2")+" = 9"+mathfmt.SuperscriptHTML("1")+" = 9") + ", since exponents add when you multiply. The number that times itself gives 9 is the " +
				glossary.Term("square_root") + ", so " + mathfmt.MathHTML("9"+mathfmt.SuperscriptHTML("1/2")+" = 3") + ". In the same way " + mathfmt.MathHTML("8"+mathfmt.SuperscriptHTML("1/3")) + " is the " + glossary.Term("cube_root") + " of 8, which is 2 (because " +
				mathfmt.MathHTML("2 × 2 × 2 = 8") + "). Then " + mathfmt.MathHTML("8"+mathfmt.SuperscriptHTML("2/3")+" = (8"+mathfmt.SuperscriptHTML("1/3")+")"+mathfmt.SuperscriptHTML("2")+" = 2"+mathfmt.SuperscriptHTML("2")+" = 4") + ".",
			Method: []string{
				"Read the exponent: the <b>bottom</b> number is the root (2 is square root, 3 is cube root) and the <b>top</b> number is the " + glossary.Term("power") + ".",
				"Take the root first, because it makes the number smaller: for " + mathfmt.MathHTML("16"+mathfmt.SuperscriptHTML("3/4")) + ", the fourth root of 16 is 2 (" + mathfmt.MathHTML("2 × 2 × 2 × 2 = 16") + ").",
				"Then raise that to the top number: " + mathfmt.MathHTML("2"+mathfmt.SuperscriptHTML("3")+" = 8") + ".",
				"If the exponent has a minus sign, finish by taking the " + glossary.Term("reciprocal") + ": " + mathfmt.MathHTML("16"+mathfmt.SuperscriptHTML("−3/4")+" = "+mathfmt.StackedFractionHTML("1", "8")) + ".",
			},
			Tip: "The minus sign makes a fraction, not a negative number: " + mathfmt.MathHTML("4"+mathfmt.SuperscriptHTML("−1/2")+" = "+mathfmt.StackedFractionHTML("1", "2")) + ".",
		},
		"rad_eq": {
			Words: []string{"radical", "square_root", "isolate", "extraneous", "equation"},
			Idea:  "To solve an " + glossary.Term("equation") + " with a square root, get the root alone on one side, square both sides to get rid of it, then solve. Always check your answer at the end.",
			Why: "Squaring undoes a " + glossary.Term("square_root") + ": " + mathfmt.MathHTML("("+mathfmt.SqrtHTML("9")+")"+mathfmt.SuperscriptHTML("2")+" = 3"+mathfmt.SuperscriptHTML("2")+" = 9") +
				", so the root disappears and you're left with what was inside. An equation stays balanced if you do the same thing to both sides. But squaring can sneak in a wrong answer: " +
				mathfmt.MathHTML(varX+" = 3") + " squared gives " + mathfmt.MathHTML(mathfmt.VarPowerHTML("x", 2)+" = 9") + ", which " + mathfmt.MathHTML(varX+" = −3") + " also solves. That's why you check every answer in the original equation.",
			Method: []string{
				glossary.Term("isolate", "Isolate") + " the root: move every other number to the other side. For " + mathfmt.MathHTML(mathfmt.SqrtHTML(varX+" + 3")+" + 2 = 6") +
					", subtract 2 from both sides to get " + mathfmt.MathHTML(mathfmt.SqrtHTML(varX+" + 3")+" = 4") + ".",
				"Square both sides: " + mathfmt.MathHTML(varX+" + 3 = 16") + ". Remember to square the whole other side: 4 becomes 16, not 8.",
				"Solve the ordinary equation that's left: " + mathfmt.MathHTML(varX+" = 13") + ".",
				"Check in the original equation: " + mathfmt.MathHTML(mathfmt.SqrtHTML("13 + 3")+" + 2 = 4 + 2 = 6") + " ✓. If a check fails, that answer is " + glossary.Term("extraneous") + ", so throw it away.",
			},
			Tip: "Squaring both sides only works once the root is by itself. Squaring " + mathfmt.MathHTML(mathfmt.SqrtHTML(varX)+" + 2") + " is not " + mathfmt.MathHTML(varX+" + 4") + ".",
		},

		// ---------- Equations & Inequalities ----------
		"lin_eq_1": {
			Words: []string{"variable", "equation", "isolate", "inverse_operation", "coefficient"},
			Idea:  "Solving an " + glossary.Term("equation") + " means finding the value of the " + glossary.Term("variable") + " that makes both sides equal. Undo what was done to " + varX + ", one step at a time.",
			Why: "An equation is like a balanced scale. If you add, subtract, multiply or divide both sides by the same thing, it stays balanced. In " + mathfmt.MathHTML("2"+varX+" + 3 = 11") +
				", " + varX + " was first multiplied by 2, then 3 was added. Undo them in reverse order, like taking off your shoes before your socks. Subtract 3: " + mathfmt.MathHTML("2"+varX+" = 8") +
				". Divide by 2: " + mathfmt.MathHTML(varX+" = 4") + ". Check: " + mathfmt.MathHTML("2(4) + 3 = 11") + " ✓",
			Method: []string{
				"Find what is being added to or subtracted from the " + varX + " term, and undo it with the " + glossary.Term("inverse_operation") + " on both sides (add ↔ subtract).",
				"Now " + varX + " is only multiplied by its " + glossary.Term("coefficient") + " (the number in front). Divide both sides by that number.",
				"Self-check: put your answer back into the original equation. Both sides should come out equal.",
			},
			Tip: "When the coefficient is negative, divide by the negative number too: " + mathfmt.MathHTML("−3"+varX+" = 12") + " gives " + mathfmt.MathHTML(varX+" = −4") + ".",
		},
		"lin_eq_multi": {
			Words: []string{"distribute", "like_terms", "term", "isolate", "equation"},
			Idea:  "For longer equations, tidy up each side first (clear parentheses, combine like terms), gather the " + varX + " terms on one side, then solve as usual.",
			Why: "To " + glossary.Term("distribute") + " means multiplying every " + glossary.Term("term") + " inside the parentheses: " + mathfmt.MathHTML("3("+varX+" + 2) = 3"+varX+" + 6") +
				", because three groups of (" + varX + " + 2) are three " + varX + "'s and three 2's. " + glossary.Term("like_terms", "Like terms") + " can be combined because they count the same thing: " +
				mathfmt.MathHTML("5"+varX+" − 2"+varX+" = 3"+varX) + ", just as 5 apples minus 2 apples is 3 apples.",
			Method: []string{
				"Distribute to clear parentheses. Multiply the outside number by <b>each</b> term inside, signs included: " + mathfmt.MathHTML("−2("+varX+" − 4) = −2"+varX+" + 8") + ".",
				"Move all the " + varX + " terms to one side by adding or subtracting them from both sides: from " + mathfmt.MathHTML("5"+varX+" + 1 = 2"+varX+" + 10") +
					", subtract " + mathfmt.MathHTML("2"+varX) + " to get " + mathfmt.MathHTML("3"+varX+" + 1 = 10") + ".",
				"Move the plain numbers to the other side: " + mathfmt.MathHTML("3"+varX+" = 9") + ".",
				"Divide by the number in front of " + varX + ": " + mathfmt.MathHTML(varX+" = 3") + ".",
				"Self-check: put the answer into <b>both</b> sides of the original equation and make sure they match.",
			},
			Tip: "The most common mistake is only multiplying the first term inside the parentheses. " + mathfmt.MathHTML("4("+varX+" + 5)") + " is " + mathfmt.MathHTML("4"+varX+" + 20") + ", not " + mathfmt.MathHTML("4"+varX+" + 5") + ".",
		},
		"lin_eq_frac": {
			Words: []string{"lcd", "denominator", "cross_multiply", "distribute", "like_terms"},
			Idea:  "Fractions in an equation are easiest to handle by clearing them out first: multiply both sides by a number that every " + glossary.Term("denominator") + " divides into.",
			Why: "Multiplying both sides by the same number keeps the equation balanced. Pick that number well and every fraction cancels. In " + mathfmt.MathHTML(mathfmt.StackedFractionHTML(varX, "2")+" + "+mathfmt.StackedFractionHTML(varX, "3")+" = 5") +
				", multiply everything by 6 (the " + glossary.Term("lcd") + "): " + mathfmt.MathHTML("6 · "+mathfmt.StackedFractionHTML(varX, "2")+" = 3"+varX) + " and " + mathfmt.MathHTML("6 · "+mathfmt.StackedFractionHTML(varX, "3")+" = 2"+varX) +
				", so the equation becomes " + mathfmt.MathHTML("3"+varX+" + 2"+varX+" = 30") + ", with no fractions left. When it's one fraction equal to another, cross-multiplying does the same job in one step.",
			Method: []string{
				"<b>Several fractions added:</b> find the LCD of the denominators and multiply <b>every</b> term on both sides by it, including terms with no fraction.",
				"<b>One fraction = one fraction:</b> " + glossary.Term("cross_multiply") + ". The top of each side times the bottom of the other: " +
					mathfmt.MathHTML(mathfmt.StackedFractionHTML(varX+" + 1", "3")+" = "+mathfmt.StackedFractionHTML(varX, "2")) + " becomes " + mathfmt.MathHTML("2("+varX+" + 1) = 3"+varX) + ".",
				glossary.Term("distribute", "Distribute") + " and combine " + glossary.Term("like_terms") + ", then gather the " + varX + " terms on one side.",
				"Divide to finish. The answer may be a fraction, which is fine.",
				"Self-check: put the answer into the original equation.",
			},
			Tip: "Fraction answers are fine. Type them like -7/3.",
		},
		"lin_ineq": {
			Words: []string{"inequality", "negative", "isolate", "solution"},
			Idea:  "Solve an " + glossary.Term("inequality") + " just like an equation, with one extra rule: if you multiply or divide both sides by a " + glossary.Term("negative") + ", flip the inequality sign.",
			Figures: []string{
				figures.Figure(figures.NewNumberLine(-2, 8).Shade(3, math.Inf(1), false, false).SVG("x > 3"),
					"x > 3: an open dot at 3 (3 itself doesn't count) and shading to the right, forever."),
				figures.Figure(figures.NewNumberLine(-6, 4).Shade(math.Inf(-1), -1, false, true).SVG("x ≤ −1"),
					"x ≤ −1: a filled dot at −1 (“or equal” means −1 counts) and shading to the left."),
				figures.Figure(figures.NewNumberLine(-4, 4).Dot(-3, true, "−3").Dot(-2, true, "−2").Dot(2, true, "2").Dot(3, true, "3").SVG("2 < 3 but −2 > −3"),
					"2 is left of 3, so 2 < 3. Make both negative and the order mirrors: −2 is right of −3, so −2 > −3. That's why the sign flips."),
			},
			Why: "An inequality like " + mathfmt.MathHTML(varX+" &gt; 3") + " has many " + glossary.Term("solution", "solutions") + ": every number bigger than 3. Adding or subtracting keeps things in the same order. But look what happens with a negative: " +
				mathfmt.MathHTML("2 &lt; 3") + " is true. Multiply both sides by −1 and you get −2 and −3, and on the number line −2 is to the <b>right</b> of −3, so " + mathfmt.MathHTML("−2 &gt; −3") +
				". Multiplying by a negative mirrors the number line, so the sign has to flip to stay true.",
			Method: []string{
				"Add or subtract to get the " + varX + " term alone on one side, exactly as with an equation. The sign doesn't change.",
				"Divide by the number in front of " + varX + ". If that number is <b>negative</b>, flip the sign: &lt; ↔ &gt;, ≤ ↔ ≥.",
				"Self-check: pick a number that your answer says should work and put it into the original inequality. It should come out true.",
			},
			Tip: "Type the answer like x >= 4 (use <, >, <=, >=). ≤ means “less than or equal to”.",
		},
		"abs_eq": {
			Words: []string{"absolute_value", "solution", "opposite"},
			Idea:  "An " + glossary.Term("absolute_value") + " is a distance from 0. Because you can be that far from 0 on either side, " + mathfmt.MathHTML("|stuff| = 5") + " means the stuff is 5 or −5.",
			Figures: []string{
				figures.Figure(figures.NewNumberLine(-7, 7).Jump(0, 5, "5", figures.PenMain).Jump(0, -5, "5", figures.PenSecond).
					Dot(5, true, "").Dot(-5, true, "").SVG("|5| = |−5| = 5"),
					"5 and −5 are both 5 steps from 0, so |5| = 5 and |−5| = 5."),
				figures.Figure(figures.NewNumberLine(-6, 8).Jump(1, 6, "5", figures.PenMain).Jump(1, -4, "5", figures.PenSecond).
					Dot(6, true, "").Dot(-4, true, "").SVG("|x − 1| = 5"),
					"|x − 1| = 5 means x is 5 steps from 1: x = 6 or x = −4."),
			},
			Why: "On a number line both 5 and −5 are 5 steps from 0, so " + mathfmt.MathHTML("|5| = 5") + " and " + mathfmt.MathHTML("|−5| = 5") + ". So if " + mathfmt.MathHTML("|"+varX+" − 1| = 5") + ", then " +
				mathfmt.MathHTML(varX+" − 1") + " is either 5 or −5. That gives two answers, " + mathfmt.MathHTML(varX+" = 6") + " and " + mathfmt.MathHTML(varX+" = −4") +
				". A distance can never be negative, so something like " + mathfmt.MathHTML("|"+varX+"| = −2") + " has no " + glossary.Term("solution") + " at all.",
			Method: []string{
				"Get the absolute value bars alone on one side (they usually already are).",
				"If the other side is negative, stop: there is no solution.",
				"Otherwise write two equations: the inside equals the number, and the inside equals its " + glossary.Term("opposite") + ".",
				"Solve each one like a normal equation.",
				"Self-check: put each answer back in. The inside should come out as the number or its opposite.",
			},
			Tip: "Separate the two answers with a comma, like 6, -4. Type “none” if there's no solution.",
		},
		"literal_eq": {
			Words: []string{"formula", "variable", "isolate", "inverse_operation", "reciprocal"},
			Idea:  "A " + glossary.Term("formula") + " has several letters. “Solve for” one letter means " + glossary.Term("isolate") + " that letter, treating all the others as if they were numbers.",
			Why: "The steps are exactly the same as with numbers, and the other letters just come along. If " + mathfmt.MathHTML("2"+varY+" = 10") + ", you divide by 2 to get " + mathfmt.MathHTML(varY+" = 5") +
				". If " + mathfmt.MathHTML("2"+varY+" = 10 − 4"+varX) + ", you also divide by 2, but you divide <b>every</b> term: " + mathfmt.MathHTML(varY+" = 5 − 2"+varX) +
				". Plugging in numbers afterwards is a good way to check that the rearranged formula still gives the same results.",
			Method: []string{
				"Circle the letter you're solving for. Every other letter is treated as a known number.",
				"Undo the operations around it in reverse order, using the " + glossary.Term("inverse_operation") + " on both sides: undo + and − first, then × and ÷.",
				"To undo multiplying by a fraction like " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("5", "9")) + ", multiply by its " + glossary.Term("reciprocal") + ", " + mathfmt.MathHTML(mathfmt.StackedFractionHTML("9", "5")) + ".",
				"Self-check: pick easy numbers for the other letters and make sure the original and the rearranged formula agree.",
			},
			Tip: "Use the exact letters from the problem, and match capitals (A is not a). The “y =” or “h =” at the start is optional.",
		},
		"word_lin": {
			Words: []string{"variable", "equation", "consecutive", "perimeter"},
			Idea:  "Turn the words into an " + glossary.Term("equation") + ": choose a letter for the unknown, write the facts using that letter, then solve.",
			Why: "Words translate into math symbols: “is” becomes =, “more than” becomes +, and “each” or “per” usually means multiply. “A $30 plan plus $5 per gigabyte” is " +
				mathfmt.MathHTML("30 + 5"+mathfmt.VarHTML("g")) + ". If the bill is $45, then " + mathfmt.MathHTML("30 + 5"+mathfmt.VarHTML("g")+" = 45") + ", so " + mathfmt.MathHTML("5"+mathfmt.VarHTML("g")+" = 15") + " and " + mathfmt.MathHTML(mathfmt.VarHTML("g")+" = 3") +
				". Check: $30 + 3 × $5 = $45 ✓",
			Method: []string{
				"Read the question and decide what you're looking for. Give it a letter (a " + glossary.Term("variable") + "), like " + mathfmt.MathHTML(mathfmt.VarHTML("n")) + ".",
				"Write the other amounts using that letter. Three " + glossary.Term("consecutive") + " are " + mathfmt.MathHTML(mathfmt.VarHTML("n")+", "+mathfmt.VarHTML("n")+" + 1, "+mathfmt.VarHTML("n")+" + 2") +
					". A length 3 more than the width " + mathfmt.MathHTML(mathfmt.VarHTML("w")) + " is " + mathfmt.MathHTML(mathfmt.VarHTML("w")+" + 3") + ".",
				"Use the fact the problem gives you (a total, a bill, a " + glossary.Term("perimeter") + ") to write an equation.",
				"Solve the equation.",
				"Self-check: does your answer fit the story? Put it back into the words, not just the equation.",
			},
			Tip: "Answer exactly what's asked. If it asks for the smallest number or the width, give that, not the other values.",
		},
	})
}

// integerJumps draws start + step as a jump on a number line from −4 to 9
// (the jump lands on start + step). Negative steps are drawn in orange.
func integerJumps(start, step int) *figures.NumberLine {
	pen := figures.PenMain
	if step < 0 {
		pen = figures.PenSecond
	}
	label := "+" + strconv.Itoa(step)
	if step < 0 {
		label = "−" + strconv.Itoa(-step)
	}
	return figures.NewNumberLine(-4, 9).Jump(float64(start), float64(start+step), label, pen).
		Dot(float64(start), true, "").Dot(float64(start+step), true, "")
}
