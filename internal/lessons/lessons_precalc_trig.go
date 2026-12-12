package lessons

// Lessons for the precalc trig topics: graphs of sine and cosine, inverse
// trig functions, trig equations, and the laws of sines and cosines.

import (
	"math"

	"github.com/BosBJJ/infinitutor/internal/figures"
	"github.com/BosBJJ/infinitutor/internal/glossary"
	"github.com/BosBJJ/infinitutor/internal/mathfmt"
)

func init() {
	v := mathfmt.VarHTML
	sq := mathfmt.SuperscriptHTML("2")
	inv := mathfmt.SuperscriptHTML("−1")
	half := mathfmt.StackedFractionHTML("1", "2")
	frac := mathfmt.StackedFractionHTML
	math1 := mathfmt.MathHTML
	registerLessons(map[string]Lesson{
		"trig_graph": {
			Words: []string{"trig_amplitude", "trig_period", "trig_midline", "trig_phase_shift"},
			Idea: "The graph of sine or cosine is a wave that repeats forever. Four numbers describe any wave " + math1(v("y")+" = "+v("A")+" sin("+v("B")+varX+") + "+v("D")) + ": how tall it is (the " + glossary.Term("trig_amplitude") + ", " + math1("|"+v("A")+"|") +
				"), how long one wave is (the " + glossary.Term("trig_period") + ", " + math1(frac("2π", v("B"))) + "), where its middle is (the " + glossary.Term("trig_midline") + ", " + math1(v("y")+" = "+v("D")) + "), and any slide left or right.",
			Figures: []string{
				figures.Figure(basicWavesFigure(), "Blue: y = sin x starts at 0 and heads up. Orange: y = cos x starts at its top, 1. Both repeat every 2π."),
				figures.Figure(explainedWaveFigure(), "y = 3 sin(2x) + 1. The dashed midline is y = 1. The wave rises 3 above it (amplitude 3) and repeats every 2π ÷ 2 = π (period π)."),
			},
			Why: "Sine is the height of a point going around the " + glossary.Term("unit_circle") + ", so it rises to 1, falls to −1, and starts over after one full turn (2π). Every change to the equation changes the wave in one way. " +
				"Multiplying by 3 (" + math1("3 sin "+varX) + ") makes every height 3 times bigger, so the wave goes from −3 to 3. Putting 2 inside (" + math1("sin 2"+varX) + ") makes the angle grow twice as fast, so the wave finishes in half the time: period " + math1(frac("2π", "2")+" = π") + ". " +
				"Adding 1 at the end lifts every point by 1, so the middle of the wave moves to " + math1(v("y")+" = 1") + ".",
			Method: []string{
				"<b>Amplitude:</b> the number in front, without its sign: " + math1("|"+v("A")+"|") + ". A minus sign just flips the wave upside down.",
				"<b>Period:</b> " + math1(frac("2π", v("B"))) + ", where " + math1(v("B")) + " multiplies " + math1(varX) + " inside. A bigger " + math1(v("B")) + " means shorter waves.",
				"<b>Midline:</b> " + math1(v("y")+" = "+v("D")) + ", the number added at the end. Highest value " + math1(v("D")+" + |"+v("A")+"|") + ", lowest " + math1(v("D")+" − |"+v("A")+"|") + ".",
				"<b>Phase shift:</b> " + math1("("+varX+" − "+v("c")+")") + " inside slides the wave " + math1(v("c")) + " to the right; " + math1("("+varX+" + "+v("c")+")") + " slides it left.",
				"<b>Reading a graph:</b> sine starts on its midline going up; cosine starts at its top. Measure the amplitude from the midline to a peak, and the period from one peak to the next.",
			},
			Tip: "Type periods with pi, such as pi/2 or 4pi; a period is always positive. A phase shift to the right is positive and to the left is negative, like -pi/4. To write the equation of a graph, type it like y = 3sin(2x) + 1 or y = -2cos(x/2) - 1.",
		},
		"inverse_trig": {
			Words: []string{"inverse_trig", "trig_range", "reference_angle", "unit_circle"},
			Idea:  "An " + glossary.Term("inverse_trig") + " works backwards: " + math1("arcsin("+half+")") + " (also written " + math1("sin"+inv+"("+half+")") + ") asks “which angle has a sine of " + math1(half) + "?” To give just one answer, each inverse only answers inside its " + glossary.Term("trig_range") + ".",
			Figures: []string{
				figures.Figure(figures.RangeCircle{From: -90, To: 90, EndLabels: [2]string{"−π/2", "π/2"}, Angle: -30, AngleLabel: "−π/6"}.SVG(),
					"arcsin and arctan answer on the right half of the circle, from −π/2 to π/2. arcsin(−1/2) = −π/6: turn clockwise to a height of −1/2."),
				figures.Figure(figures.RangeCircle{From: 0, To: 180, EndLabels: [2]string{"0", "π"}, Angle: 120, AngleLabel: "2π/3"}.SVG(),
					"arccos answers on the top half, from 0 to π. arccos(−1/2) = 2π/3: the top-half point whose x-coordinate is −1/2."),
				figures.Figure(figures.RightTriangle{Angle: "θ", Adjacent: "3", Hypotenuse: "5", Opposite: "4", Highlight: "opposite", NotToScale: true}.SVG(),
					"sin(arccos(3/5)): the angle with cosine 3/5 lives in this 3-4-5 triangle, so its sine is 4/5."),
			},
			Why: "Lots of angles share the same sine: sin 30° = sin 150° = sin 390° = " + math1(half) + ". A function may only give one answer, so arcsin picks the one in −90° to 90° (−π/2 to π/2): 30°. " +
				"Those ranges are chosen so every possible value appears exactly once. On the right half of the circle the heights go from −1 at the bottom to 1 at the top with no repeats; on the top half the " + math1(varX) + "-values go from 1 to −1 with no repeats. " +
				"So a negative input to arcsin gives a negative angle (below the x-axis), while a negative input to arccos gives an angle between 90° and 180° (left side of the top half).",
			Method: []string{
				"Read " + math1("arcsin("+v("a")+")") + " as “the angle whose sine is " + math1(v("a")) + "” (same for arccos and arctan).",
				"Ignore the sign and find the basic angle: for example " + math1("sin 60° = "+frac(mathfmt.SqrtHTML("3"), "2")) + ", so the " + glossary.Term("reference_angle") + " is 60°.",
				"Put it in the right place. Positive input: the answer is that basic angle. Negative input: arcsin and arctan give the negative angle (−60°); arccos gives 180° minus it (120°).",
				"Change to radians if asked: replace each 180° with π.",
				"For something like " + math1("sin(arccos "+frac("3", "5")+")") + ": call the inside angle θ, draw a right triangle with cos θ = " + math1(frac("3", "5")) + " (adjacent 3, hypotenuse 5), find the missing side with the Pythagorean theorem (4), and read off sin θ = " + math1(frac("4", "5")) + ".",
			},
			Tip: "Type answers in radians with pi, such as -pi/6 or 2pi/3. The −1 in sin" + inv + " is not an exponent: sin" + inv + " x is not 1 ÷ sin x.",
		},
		"trig_eq": {
			Words: []string{"trig_equation", "unit_circle", "reference_angle", "quadrant"},
			Idea:  "To solve a " + glossary.Term("trig_equation") + ", get the sine, cosine or tangent alone first, just like solving for " + math1(varX) + ". Then find every angle in one full turn that gives that value. There are usually two.",
			Figures: []string{
				figures.Figure(figures.TrigSolutionCircle{Angles: []int{30, 150}, Labels: []string{"π/6", "5π/6"}, Line: "y", Levels: []float64{0.5}, LevelLabels: []string{"y = 1/2"}}.SVG(),
					"sin x = 1/2: sine is the height, so draw the line at height 1/2. It meets the circle twice, at π/6 and 5π/6."),
				figures.Figure(figures.TrigSolutionCircle{Angles: []int{135, 225}, Labels: []string{"3π/4", "5π/4"}, Line: "x", Levels: []float64{-math.Sqrt2 / 2}, LevelLabels: []string{"x = −√2/2"}}.SVG(),
					"cos x = −√2/2: cosine is the left-right position, so draw the line at x = −√2/2. It meets the circle at 3π/4 and 5π/4."),
			},
			Why: "Take " + math1("2 sin "+varX+" − 1 = 0") + ". Add 1 and divide by 2: " + math1("sin "+varX+" = "+half) + ". Sine is the height of a point on the " + glossary.Term("unit_circle") + ", and a horizontal line at height " + math1(half) + " crosses the circle in two places: " +
				"at 30° (π/6) in Quadrant I, and at its mirror image 180° − 30° = 150° (5π/6) in Quadrant II. Going around again would just repeat those, so in one turn, " + math1("[0, 2π)") + ", there are exactly two answers.",
			Method: []string{
				"Get the trig function alone: add, subtract, multiply and divide as usual. If it's squared, take the square root and keep <b>both</b> ± signs. If it's like a quadratic (" + math1("2 sin"+sq+" "+varX+" − sin "+varX+" = 0") + "), factor it.",
				"Find the " + glossary.Term("reference_angle") + " from the basic values (ignore any minus sign): 1/2 ↔ 30°, √2/2 ↔ 45°, √3/2 ↔ 60° for sine (cosine in reverse).",
				"Use the sign to pick the " + glossary.Term("quadrant", "quadrants") + ": sine is positive in I and II, cosine in I and IV, tangent in I and III.",
				"Write each angle: Quadrant I: θ; II: 180° − θ; III: 180° + θ; IV: 360° − θ. Values 0, 1 and −1 sit on an axis instead.",
				"Keep only angles in the interval asked for. " + math1("[0, 2π)") + " means from 0 up to, but not including, a full turn.",
			},
			Tip: "Separate answers with commas: pi/6, 5pi/6 (radians) or 30, 150 (degrees). Don't stop at the first angle your calculator gives.",
		},
		"law_sines": {
			Words: []string{"oblique_triangle", "law_of_sines", "opposite_angle", "trig_ambiguous"},
			Idea: "For a triangle with no right angle (an " + glossary.Term("oblique_triangle") + "), the " + glossary.Term("law_of_sines") + " says every side divided by the sine of the angle across from it gives the same number: " +
				math1(frac(v("a"), "sin "+v("A"))+" = "+frac(v("b"), "sin "+v("B"))+" = "+frac(v("c"), "sin "+v("C"))) + ". Use it when you know one angle <b>and the side across from it</b>.",
			Figures: []string{
				figures.Figure(figures.ObliqueTriangle{AngleA: 40, AngleB: 75, LabelA: "40°", LabelB: "75°", SideA: "10", SideB: "b", Highlight: "b", NotToScale: true}.SVG(),
					"Capital letters are corners (angles); lowercase letters are the sides across from them. Here A = 40° and a = 10 are a matched pair, so we can find b."),
				figures.Row(
					figures.Figure(figures.ObliqueTriangle{AngleA: 35, AngleB: 70, LabelA: "35°", SideA: "9", SideB: "14", NotToScale: true}.SVG(), "Two sides and an angle not between them can fit two ways…"),
					figures.Figure(figures.ObliqueTriangle{AngleA: 35, AngleB: 110, LabelA: "35°", SideA: "9", SideB: "14", NotToScale: true}.SVG(), "…angle B acute, or B obtuse (180° minus it). That's the ambiguous case."),
				),
			},
			Why: "Drop a height " + math1(v("h")) + " from corner C. It makes two right triangles, and in each one sine is opposite ÷ hypotenuse: " + math1(v("h")+" = "+v("b")+" sin "+v("A")) + " and also " + math1(v("h")+" = "+v("a")+" sin "+v("B")) + ". " +
				"Both equal the same height, so " + math1(v("b")+" sin "+v("A")+" = "+v("a")+" sin "+v("B")) + ", and dividing gives " + math1(frac(v("a"), "sin "+v("A"))+" = "+frac(v("b"), "sin "+v("B"))) + ". " +
				"It also explains a handy check: a bigger angle always sits across from a longer side.",
			Method: []string{
				"Label the triangle: angles A, B, C at the corners, and sides a, b, c across from them.",
				"Find a matched pair: an angle and the side across from it that you both know. If you know two angles, the third is 180° minus the other two.",
				"Set up the proportion with the matched pair and the part you want: " + math1(frac(v("b"), "sin "+v("B"))+" = "+frac(v("a"), "sin "+v("A"))) + ". Solve by multiplying both sides.",
				"For a missing angle, flip it: " + math1(frac("sin "+v("B"), v("b"))+" = "+frac("sin "+v("A"), v("a"))) + ", then use sin" + inv + " (degree mode).",
				"<b>Ambiguous case</b> (two sides and an angle not between them): find the height " + math1(v("h")+" = "+v("b")+" sin "+v("A")) + ". If " + math1(v("a")+" < "+v("h")) + ": no triangle. If " + math1(v("h")+" < "+v("a")+" < "+v("b")) + ": two triangles. If " + math1(v("a")+" ≥ "+v("b")) + ": one.",
			},
			Tip: "Set your calculator to degree mode. Round only at the very end, to the nearest tenth. When asked how many triangles fit, type the number: 0, 1 or 2.",
		},
		"law_cosines": {
			Words: []string{"law_of_cosines", "included_angle", "oblique_triangle", "hypotenuse"},
			Idea:  "The " + glossary.Term("law_of_cosines") + " is the Pythagorean theorem for any triangle: " + math1(v("a")+sq+" = "+v("b")+sq+" + "+v("c")+sq+" − 2"+v("b")+v("c")+" cos "+v("A")) + ". Use it when you know two sides and the angle between them, or all three sides.",
			Figures: []string{
				figures.Figure(figures.ObliqueTriangle{AngleA: 60, AngleB: 50, LabelA: "60°", SideB: "8", SideC: "10", SideA: "a", Highlight: "a", NotToScale: true}.SVG(),
					"Two sides (8 and 10) and the angle between them (60°): a² = 8² + 10² − 2 · 8 · 10 · cos 60° = 64 + 100 − 80 = 84, so a ≈ 9.2."),
				figures.Figure(figures.ObliqueTriangle{AngleA: 30, AngleB: 40, LabelC: "?", SideA: "5", SideB: "7", SideC: "10", NotToScale: true}.SVG(),
					"Three sides and no angles: the law of cosines finds any angle. The biggest angle is across from the longest side."),
			},
			Why: "If angle A were 90°, cos 90° = 0 and the formula would be " + math1(v("a")+sq+" = "+v("b")+sq+" + "+v("c")+sq) + ", the Pythagorean theorem. The extra part, " + math1("− 2"+v("b")+v("c")+" cos "+v("A")) + ", corrects for other angles. " +
				"A narrow angle (less than 90°) has a positive cosine, so the side across from it comes out shorter. A wide angle (more than 90°) has a negative cosine, so the side comes out longer. That matches what you'd expect from opening a pair of scissors.",
			Method: []string{
				"Two sides and the " + glossary.Term("included_angle") + " (SAS): put them in " + math1(v("a")+sq+" = "+v("b")+sq+" + "+v("c")+sq+" − 2"+v("b")+v("c")+" cos "+v("A")) + ", work out the right side, then take the square root.",
				"Three sides (SSS): write the formula for the angle you want, with its across-side on the left. Solve for the cosine: " + math1("cos "+v("C")+" = "+frac(v("a")+sq+" + "+v("b")+sq+" − "+v("c")+sq, "2"+v("a")+v("b"))) + ", then use cos" + inv + ".",
				"A negative cosine means the angle is obtuse (more than 90°); cos" + inv + " handles that by itself.",
				"Once you know one angle and its across-side, the law of sines is a quicker way to finish the rest.",
			},
			Tip: "Be careful with order of operations: multiply 2 · b · c · cos A first, then subtract it from b² + c². Use degree mode.",
		},
	})
}

// basicWavesFigure draws y = sin x and y = cos x over one full turn.
func basicWavesFigure() string {
	g := figures.NewTrigGraph(0, 2*math.Pi, -1.6, 1.6)
	g.Curve(math.Sin, figures.PenMain).Curve(math.Cos, figures.PenSecond)
	g.Point(math.Pi/2, 1, "", "").Point(0, 1, "", "")
	return g.SVG("graphs of sine and cosine")
}

// explainedWaveFigure draws y = 3 sin(2x) + 1 with its midline, amplitude
// and period marked.
func explainedWaveFigure() string {
	wave := func(x float64) float64 { return 3*math.Sin(2*x) + 1 }
	g := figures.NewTrigGraph(0, 2*math.Pi, -3, 5)
	g.HorizontalLine(1, figures.PenGuide).Curve(wave, figures.PenMain)
	g.VerticalMeasure(math.Pi/4, 1, 4, "amplitude 3", figures.PenRise)
	g.HorizontalMeasure(0, math.Pi, 4.5, "period π", figures.PenRun)
	return g.SVG("graph of y = 3 sin(2x) + 1")
}
