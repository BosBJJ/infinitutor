// Package glossary holds beginner-friendly definitions. Lessons and solution
// steps mark words with Term, which the frontend turns into tap-to-define
// words, and each lesson lists its key words in a "Words to know" box.
package glossary

import (
	"strings"

	"github.com/BosBJJ/infinitutor/internal/mathfmt"
)

// Entry is one glossary word and its definition.
type Entry struct {
	Term       string `json:"term"`       // how the word is written in the definition card
	Definition string `json:"definition"` // HTML, plain language, ideally with a tiny example
}

// Entries maps a key such as "gcf" to its definition.
var Entries = map[string]Entry{
	// ---------- numbers and operations ----------
	"integer":             {"integer", "A whole number with no fraction or decimal part. It can be positive, negative, or zero: …, −2, −1, 0, 1, 2, …"},
	"negative":            {"negative number", "A number less than zero, written with a minus sign, like −5. On a number line it sits to the left of 0."},
	"opposite":            {"opposite", "The number the same distance from 0 on the other side. The opposite of 7 is −7, and the opposite of −7 is 7."},
	"sum":                 {"sum", "The answer to an addition. The sum of 3 and 4 is 7."},
	"difference":          {"difference", "The answer to a subtraction. The difference of 9 and 4 is 5."},
	"product":             {"product", "The answer to a multiplication. The product of 3 and 4 is 12."},
	"quotient":            {"quotient", "The answer to a division. The quotient of 12 and 3 is 4."},
	"factor":              {"factor", "A number (or expression) that divides evenly into another. 3 is a factor of 12 because 12 ÷ 3 = 4 with nothing left over. Factors are the pieces you multiply together: 12 = 3 × 4."},
	"multiple":            {"multiple", "What you get when you multiply a number by 1, 2, 3, …. The multiples of 4 are 4, 8, 12, 16, …."},
	"gcf":                 {"GCF (greatest common factor)", "The biggest number that divides evenly into all the numbers you're looking at. For 12 and 18: the factors of 12 are 1, 2, 3, 4, 6, 12 and the factors of 18 are 1, 2, 3, 6, 9, 18. The biggest one they share is 6, so the GCF is 6."},
	"lcd":                 {"LCD (least common denominator)", "The smallest number that both denominators divide into evenly. For " + mathfmt.StackedFractionHTML("1", "4") + " and " + mathfmt.StackedFractionHTML("1", "6") + ", the LCD is 12, because 12 is the smallest number that 4 and 6 both go into."},
	"order_of_operations": {"order of operations", "The agreed order for doing math steps: Parentheses, Exponents, Multiplication and Division (left to right), Addition and Subtraction (left to right). Some people remember it as PEMDAS."},
	"absolute_value":      {"absolute value", "How far a number is from 0, ignoring its sign. It's written with bars: |−5| = 5 and |5| = 5."},
	"percent":             {"percent", "“Per hundred.” 25% means 25 out of every 100, which is the decimal 0.25 or the fraction " + mathfmt.StackedFractionHTML("1", "4") + "."},
	"decimal":             {"decimal", "A way of writing parts of a whole using a decimal point: 0.5 means five tenths, which is one half."},

	// ---------- fractions ----------
	"fraction":       {"fraction", "A number written as one number over another, like " + mathfmt.StackedFractionHTML("3", "4") + ". It means the top number divided by the bottom number."},
	"numerator":      {"numerator", "The top number of a fraction. In " + mathfmt.StackedFractionHTML("3", "4") + " the numerator is 3."},
	"denominator":    {"denominator", "The bottom number of a fraction. In " + mathfmt.StackedFractionHTML("3", "4") + " the denominator is 4. It tells you how many equal pieces the whole is cut into."},
	"lowest_terms":   {"lowest terms", "A fraction is in lowest terms (simplest form) when the top and bottom have no common factor except 1. " + mathfmt.StackedFractionHTML("6", "8") + " is not in lowest terms (both divide by 2), but " + mathfmt.StackedFractionHTML("3", "4") + " is."},
	"reciprocal":     {"reciprocal", "A fraction flipped upside down. The reciprocal of " + mathfmt.StackedFractionHTML("2", "3") + " is " + mathfmt.StackedFractionHTML("3", "2") + ", and the reciprocal of 5 is " + mathfmt.StackedFractionHTML("1", "5") + ". A number times its reciprocal is always 1."},
	"cross_multiply": {"cross-multiply", "For an equation of the form " + mathfmt.StackedFractionHTML("a", "b") + " = " + mathfmt.StackedFractionHTML("c", "d") + ", multiply diagonally to get a·d = b·c. It's a shortcut for clearing both fractions at once."},

	// ---------- exponents and roots ----------
	"exponent":            {"exponent", "The small raised number that says how many times to multiply the base by itself. In 2" + mathfmt.SuperscriptHTML("3") + ", the exponent is 3, so 2" + mathfmt.SuperscriptHTML("3") + " = 2 × 2 × 2 = 8."},
	"base":                {"base", "The number being multiplied by itself in a power. In 2" + mathfmt.SuperscriptHTML("3") + ", the base is 2."},
	"power":               {"power", "A base with an exponent, like 5" + mathfmt.SuperscriptHTML("2") + ". “5 to the second power” means 5 × 5 = 25."},
	"square_root":         {"square root", "The number that, multiplied by itself, gives the number under the root sign. " + mathfmt.SqrtHTML("25") + " = 5 because 5 × 5 = 25."},
	"cube_root":           {"cube root", "The number that, multiplied by itself three times, gives the original. The cube root of 8 is 2 because 2 × 2 × 2 = 8."},
	"radical":             {"radical", "An expression with a root sign (√) in it, like " + mathfmt.SqrtHTML("12") + "."},
	"radicand":            {"radicand", "The number or expression under the root sign. In " + mathfmt.SqrtHTML("12") + ", the radicand is 12."},
	"perfect_square":      {"perfect square", "A number you get by multiplying a whole number by itself: 1, 4, 9, 16, 25, 36, 49, 64, 81, 100, …. For example, 49 = 7 × 7. In algebra, " + mathfmt.VarHTML("x") + mathfmt.SuperscriptHTML("2") + " and 9" + mathfmt.VarHTML("x") + mathfmt.SuperscriptHTML("2") + " = (3" + mathfmt.VarHTML("x") + ")" + mathfmt.SuperscriptHTML("2") + " are perfect squares too."},
	"scientific_notation": {"scientific notation", "A short way to write very big or very small numbers: a number from 1 up to (but not including) 10, times a power of 10. 52,000 = 5.2 × 10" + mathfmt.SuperscriptHTML("4") + "."},

	// ---------- algebra basics ----------
	"variable":          {"variable", "A letter, like " + mathfmt.VarHTML("x") + ", that stands for a number we don't know yet (or a number that can change)."},
	"coefficient":       {"coefficient", "The number multiplied by a variable. In 7" + mathfmt.VarHTML("x") + ", the coefficient is 7. If there's no number shown, like in " + mathfmt.VarHTML("x") + ", the coefficient is 1."},
	"constant":          {"constant", "A number on its own with no variable attached. In 3" + mathfmt.VarHTML("x") + " + 5, the constant is 5."},
	"term":              {"term", "One piece of an expression, separated from the others by + or − signs. 4" + mathfmt.VarHTML("x") + mathfmt.SuperscriptHTML("2") + " − 3" + mathfmt.VarHTML("x") + " + 7 has three terms: 4" + mathfmt.VarHTML("x") + mathfmt.SuperscriptHTML("2") + ", −3" + mathfmt.VarHTML("x") + ", and 7."},
	"like_terms":        {"like terms", "Terms with exactly the same variable part (same letters, same exponents). 3" + mathfmt.VarHTML("x") + " and 5" + mathfmt.VarHTML("x") + " are like terms and combine to 8" + mathfmt.VarHTML("x") + ". 3" + mathfmt.VarHTML("x") + " and 3" + mathfmt.VarHTML("x") + mathfmt.SuperscriptHTML("2") + " are not like terms."},
	"expression":        {"expression", "A math phrase made of numbers, variables, and operations, with no equals sign. Example: 2" + mathfmt.VarHTML("x") + " + 3."},
	"equation":          {"equation", "A math sentence saying two things are equal, with an equals sign. Example: 2" + mathfmt.VarHTML("x") + " + 3 = 11."},
	"inequality":        {"inequality", "A math sentence that compares two sides with &lt;, &gt;, ≤, or ≥ instead of =. Example: " + mathfmt.VarHTML("x") + " &gt; 4 means “" + mathfmt.VarHTML("x") + " is greater than 4”."},
	"solution":          {"solution", "A value of the variable that makes the equation true. For 2" + mathfmt.VarHTML("x") + " + 3 = 11, the solution is " + mathfmt.VarHTML("x") + " = 4 because 2(4) + 3 = 11."},
	"distribute":        {"distribute (distributive property)", "Multiply the number outside the parentheses by every term inside: 3(" + mathfmt.VarHTML("x") + " + 2) = 3" + mathfmt.VarHTML("x") + " + 6."},
	"isolate":           {"isolate", "Get the variable alone on one side of the equation, like " + mathfmt.VarHTML("x") + " = 5."},
	"inverse_operation": {"inverse operation", "The operation that undoes another. Addition and subtraction undo each other; multiplication and division undo each other. Squaring and square roots undo each other."},
	"formula":           {"formula", "An equation that shows how quantities are related, like the area of a rectangle: " + mathfmt.VarHTML("A") + " = " + mathfmt.VarHTML("l") + mathfmt.VarHTML("w") + "."},
	"extraneous":        {"extraneous solution", "An answer that comes out of the algebra but doesn't actually work in the original equation. Squaring both sides can create these, so always check your answer."},
	"consecutive":       {"consecutive integers", "Integers that follow each other in order, like 7, 8, 9. Consecutive even integers go up by 2: 10, 12, 14."},
	"perimeter":         {"perimeter", "The distance all the way around a shape. For a rectangle: 2 × length + 2 × width."},

	// ---------- graphs and lines ----------
	"ordered_pair":    {"ordered pair", "A point written as (" + mathfmt.VarHTML("x") + ", " + mathfmt.VarHTML("y") + "). The first number says how far to go left/right, the second how far up/down. (3, −2) means right 3, down 2."},
	"slope":           {"slope", "How steep a line is: how much it goes up (or down) for each step to the right. A slope of 2 means up 2 for every 1 step right. Negative slope means the line goes down from left to right."},
	"rise_run":        {"rise over run", "Slope = rise ÷ run. The rise is the vertical change (up is positive, down is negative); the run is the horizontal change from left to right."},
	"y_intercept":     {"y-intercept", "The point where a line crosses the " + mathfmt.VarHTML("y") + "-axis (where " + mathfmt.VarHTML("x") + " = 0). In " + mathfmt.VarHTML("y") + " = 2" + mathfmt.VarHTML("x") + " + 3, the y-intercept is 3."},
	"slope_intercept": {"slope-intercept form", "The equation of a line written as " + mathfmt.VarHTML("y") + " = " + mathfmt.VarHTML("m") + mathfmt.VarHTML("x") + " + " + mathfmt.VarHTML("b") + ", where " + mathfmt.VarHTML("m") + " is the slope and " + mathfmt.VarHTML("b") + " is the y-intercept."},
	"parallel":        {"parallel lines", "Lines that never meet, like train tracks. They have the same slope."},
	"perpendicular":   {"perpendicular lines", "Lines that cross at a right angle (a perfect corner, 90°). Their slopes are negative reciprocals: if one is 2, the other is −" + mathfmt.StackedFractionHTML("1", "2") + "."},
	"system":          {"system of equations", "Two (or more) equations that must be true at the same time. The solution is the point that works in all of them, which is where their graphs cross."},
	"elimination":     {"elimination", "A way to solve a system: add or subtract the equations so one variable cancels out, leaving an equation with just one variable."},
	"substitution":    {"substitution", "Replacing a variable with a number or expression it's equal to. If " + mathfmt.VarHTML("y") + " = 3, substitute 3 wherever you see " + mathfmt.VarHTML("y") + "."},

	// ---------- polynomials ----------
	"polynomial":               {"polynomial", "An expression made by adding terms that are numbers times whole-number powers of " + mathfmt.VarHTML("x") + ". Example: 3" + mathfmt.VarHTML("x") + mathfmt.SuperscriptHTML("2") + " − 5" + mathfmt.VarHTML("x") + " + 2."},
	"monomial":                 {"monomial", "A polynomial with just one term, like 6" + mathfmt.VarHTML("x") + mathfmt.SuperscriptHTML("3") + "."},
	"binomial":                 {"binomial", "A polynomial with exactly two terms, like " + mathfmt.VarHTML("x") + " + 3 or 2" + mathfmt.VarHTML("x") + " − 7."},
	"trinomial":                {"trinomial", "A polynomial with exactly three terms, like " + mathfmt.VarHTML("x") + mathfmt.SuperscriptHTML("2") + " + 5" + mathfmt.VarHTML("x") + " + 6."},
	"factoring":                {"factoring", "Rewriting an expression as a multiplication of simpler pieces. It's multiplication in reverse: since (" + mathfmt.VarHTML("x") + " + 2)(" + mathfmt.VarHTML("x") + " + 3) = " + mathfmt.VarHTML("x") + mathfmt.SuperscriptHTML("2") + " + 5" + mathfmt.VarHTML("x") + " + 6, factoring " + mathfmt.VarHTML("x") + mathfmt.SuperscriptHTML("2") + " + 5" + mathfmt.VarHTML("x") + " + 6 gives (" + mathfmt.VarHTML("x") + " + 2)(" + mathfmt.VarHTML("x") + " + 3)."},
	"foil":                     {"FOIL", "A checklist for multiplying two binomials: First terms, Outer terms, Inner terms, Last terms. (" + mathfmt.VarHTML("x") + " + 2)(" + mathfmt.VarHTML("x") + " + 3): F = " + mathfmt.VarHTML("x") + mathfmt.SuperscriptHTML("2") + ", O = 3" + mathfmt.VarHTML("x") + ", I = 2" + mathfmt.VarHTML("x") + ", L = 6."},
	"diff_squares":             {"difference of squares", "Something squared minus something else squared, like " + mathfmt.VarHTML("x") + mathfmt.SuperscriptHTML("2") + " − 9 (that's " + mathfmt.VarHTML("x") + mathfmt.SuperscriptHTML("2") + " − 3" + mathfmt.SuperscriptHTML("2") + "). It always factors as (first + second)(first − second): " + mathfmt.VarHTML("x") + mathfmt.SuperscriptHTML("2") + " − 9 = (" + mathfmt.VarHTML("x") + " + 3)(" + mathfmt.VarHTML("x") + " − 3)."},
	"perfect_square_trinomial": {"perfect square trinomial", "A trinomial that comes from squaring a binomial. (" + mathfmt.VarHTML("x") + " + 4)" + mathfmt.SuperscriptHTML("2") + " = " + mathfmt.VarHTML("x") + mathfmt.SuperscriptHTML("2") + " + 8" + mathfmt.VarHTML("x") + " + 16, so " + mathfmt.VarHTML("x") + mathfmt.SuperscriptHTML("2") + " + 8" + mathfmt.VarHTML("x") + " + 16 is a perfect square trinomial."},
	"factor_grouping":          {"factoring by grouping", "Splitting four terms into two pairs, pulling the GCF out of each pair, and then pulling out the matching parentheses they now share."},
	"rational_expression":      {"rational expression", "A fraction with polynomials on the top and/or bottom, like " + mathfmt.StackedFractionHTML(mathfmt.VarHTML("x")+" + 1", mathfmt.VarHTML("x")+" − 2") + "."},
	"cancel":                   {"cancel (common factors)", "Divide the top and bottom of a fraction by the same factor. It's allowed only for factors (things multiplied), never for terms (things added): " + mathfmt.StackedFractionHTML("2"+mathfmt.VarHTML("x"), "2·5") + " = " + mathfmt.StackedFractionHTML(mathfmt.VarHTML("x"), "5") + ", but " + mathfmt.StackedFractionHTML(mathfmt.VarHTML("x")+" + 2", "2") + " is not " + mathfmt.VarHTML("x") + " + 1."},

	// ---------- quadratics and functions ----------
	"quadratic":         {"quadratic", "An expression or equation whose highest power of " + mathfmt.VarHTML("x") + " is 2, like " + mathfmt.VarHTML("x") + mathfmt.SuperscriptHTML("2") + " − 5" + mathfmt.VarHTML("x") + " + 6. Its graph is a U-shaped curve called a parabola."},
	"zero_product":      {"zero product property", "If two things multiply to 0, at least one of them must be 0. So if (" + mathfmt.VarHTML("x") + " − 2)(" + mathfmt.VarHTML("x") + " + 5) = 0, then " + mathfmt.VarHTML("x") + " − 2 = 0 or " + mathfmt.VarHTML("x") + " + 5 = 0."},
	"discriminant":      {"discriminant", "The part " + mathfmt.VarHTML("b") + mathfmt.SuperscriptHTML("2") + " − 4" + mathfmt.VarHTML("a") + mathfmt.VarHTML("c") + " from the quadratic formula. Its sign tells you how many real solutions there are: positive → 2, zero → 1, negative → 0."},
	"quadratic_formula": {"quadratic formula", "A formula that solves any quadratic " + mathfmt.VarHTML("a") + mathfmt.VarHTML("x") + mathfmt.SuperscriptHTML("2") + " + " + mathfmt.VarHTML("b") + mathfmt.VarHTML("x") + " + " + mathfmt.VarHTML("c") + " = 0: " + mathfmt.VarHTML("x") + " = " + mathfmt.StackedFractionHTML("−"+mathfmt.VarHTML("b")+" ± "+mathfmt.SqrtHTML(mathfmt.VarHTML("b")+mathfmt.SuperscriptHTML("2")+" − 4"+mathfmt.VarHTML("a")+mathfmt.VarHTML("c")), "2"+mathfmt.VarHTML("a")) + ". The ± means you do it once with + and once with −."},
	"parabola":          {"parabola", "The U-shaped graph of a quadratic. It opens upward if the " + mathfmt.VarHTML("x") + mathfmt.SuperscriptHTML("2") + " coefficient is positive, downward if negative."},
	"vertex":            {"vertex", "The turning point of a parabola: its lowest point if it opens up, its highest point if it opens down."},
	"axis_symmetry":     {"axis of symmetry", "The vertical line through a parabola's vertex. Folding the graph along it, the two halves land exactly on each other."},
	"x_intercept":       {"x-intercept", "A point where a graph crosses (or touches) the " + mathfmt.VarHTML("x") + "-axis, where " + mathfmt.VarHTML("y") + " = 0. The x-intercepts of a parabola are the solutions of the quadratic equation."},
	"function":          {"function", "A rule that turns each input into exactly one output. " + mathfmt.VarHTML("f") + "(" + mathfmt.VarHTML("x") + ") = 2" + mathfmt.VarHTML("x") + " + 1 turns the input 3 into the output 7."},
	"function_notation": {"function notation", mathfmt.VarHTML("f") + "(" + mathfmt.VarHTML("x") + ") is read “f of x”. It does <b>not</b> mean f times x. " + mathfmt.VarHTML("f") + "(3) means “put 3 into the rule f”."},
	"domain":            {"domain", "All the inputs a function is allowed to take. Inputs that would mean dividing by zero, or taking the square root of a negative number, are left out."},
	"composition":       {"composition", "Using the output of one function as the input of another. " + mathfmt.VarHTML("f") + "(" + mathfmt.VarHTML("g") + "(" + mathfmt.VarHTML("x") + ")) means: do " + mathfmt.VarHTML("g") + " first, then do " + mathfmt.VarHTML("f") + " to the result."},
	"inverse_function":  {"inverse function", "A function that undoes another. If " + mathfmt.VarHTML("f") + " turns 2 into 7, then " + mathfmt.VarHTML("f") + mathfmt.SuperscriptHTML("−1") + " turns 7 back into 2. The −1 is a label, not an exponent."},
	"shift":             {"shift (translation)", "Sliding a graph left, right, up, or down without changing its shape."},

	// ---------- exponentials and logs ----------
	"exponential":       {"exponential growth/decay", "Change by the same <b>percent</b> each time period (not the same amount). Money earning 5% a year grows exponentially: it grows a bit more each year because the interest also earns interest."},
	"compound_interest": {"compound interest", "Interest that is added to your balance, so next time you earn interest on the interest too."},
	"logarithm":         {"logarithm", "The exponent you need. log" + "<sub>2</sub>" + "(8) asks “2 to what power gives 8?” Since 2" + mathfmt.SuperscriptHTML("3") + " = 8, log<sub>2</sub>(8) = 3."},
	"natural_log":       {"natural log (ln)", "A logarithm with base " + mathfmt.VarHTML("e") + " (about 2.718). ln(" + mathfmt.VarHTML("x") + ") means log<sub>" + mathfmt.VarHTML("e") + "</sub>(" + mathfmt.VarHTML("x") + ")."},
	"euler_e":           {"e", "A special number, about 2.71828, that shows up naturally in growth problems, like π shows up in circles."},

	// ---------- trigonometry ----------
	"degree_angle":    {"degree (°)", "A unit for measuring angles. A full turn is 360°, a straight line is 180°, and a right angle (a square corner) is 90°."},
	"radian":          {"radian", "Another unit for measuring angles. A full turn is 2π radians, so 180° = π radians."},
	"pi":              {"π (pi)", "A special number, about 3.14159, equal to how many times a circle's diameter fits around its edge."},
	"right_triangle":  {"right triangle", "A triangle with one right angle (90°, a square corner)."},
	"hypotenuse":      {"hypotenuse", "The longest side of a right triangle, directly across from the right angle."},
	"leg":             {"leg", "One of the two shorter sides of a right triangle: the sides that form the right angle."},
	"opposite_side":   {"opposite side", "In a right triangle, the side directly across from the angle you're looking at."},
	"adjacent_side":   {"adjacent side", "In a right triangle, the side next to the angle you're looking at that is <b>not</b> the hypotenuse."},
	"sohcahtoa":       {"SOH-CAH-TOA", "A memory trick: Sine = Opposite/Hypotenuse, Cosine = Adjacent/Hypotenuse, Tangent = Opposite/Adjacent."},
	"sine_cosine":     {"sine, cosine, tangent", "Ratios of side lengths in a right triangle, based on one of its angles. They're written sin, cos, and tan."},
	"unit_circle":     {"unit circle", "A circle with radius 1 centered at (0, 0). For an angle θ, the point on the circle is (cos θ, sin θ)."},
	"reference_angle": {"reference angle", "The acute angle (less than 90°) between the angle's ending side and the " + mathfmt.VarHTML("x") + "-axis. 150° has a reference angle of 30°."},
	"quadrant":        {"quadrant", "One of the four regions the " + mathfmt.VarHTML("x") + "- and " + mathfmt.VarHTML("y") + "-axes split the plane into, numbered I to IV counter-clockwise starting at the top right."},
	"identity":        {"identity", "An equation that is true for every value, like sin" + mathfmt.SuperscriptHTML("2") + "θ + cos" + mathfmt.SuperscriptHTML("2") + "θ = 1."},
}

// Term marks a word as tap-to-define. display defaults to the
// glossary's own wording. Unknown keys panic so typos are caught by tests.
func Term(key string, display ...string) string {
	e, ok := Entries[key]
	if !ok {
		panic("unknown glossary term " + key)
	}
	text := e.Term
	if len(display) > 0 {
		text = display[0]
	}
	return `<span class="term" tabindex="0" role="button" data-term="` + key + `">` + text + `</span>`
}

// glossaryKeysIn finds every term marked in a piece of HTML.
func glossaryKeysIn(html string) []string {
	var keys []string
	for _, part := range strings.Split(html, `data-term="`)[1:] {
		if i := strings.IndexByte(part, '"'); i > 0 {
			keys = append(keys, part[:i])
		}
	}
	return keys
}
