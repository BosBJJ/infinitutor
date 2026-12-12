package glossary

// Words for the precalc function topics: inequalities solved with sign
// charts, piecewise functions, and graphs of polynomial and rational functions.

import "github.com/BosBJJ/infinitutor/internal/mathfmt"

func init() {
	x := mathfmt.VarHTML("x")
	words := map[string]Entry{
		"boundary_point":       {"boundary point", "A number where an expression equals 0 (or is undefined). These numbers split the number line into intervals, and the expression can only switch between positive and negative at them."},
		"test_point":           {"test point", "Any number you pick inside an interval to check the sign there. If " + x + " = 0 makes the expression negative, the whole interval it sits in is negative."},
		"sign_chart":           {"sign chart", "A number line marked with the boundary points, with + or − written over each interval to show whether the expression is positive or negative there."},
		"piecewise_function":   {"piecewise function", "A function with different rules for different inputs, written with a big brace. For example, use " + x + " + 1 when " + x + " &lt; 0, and use 5 when " + x + " ≥ 0."},
		"zero_function":        {"zero (of a function)", "An input that makes the output 0. On a graph, it's where the graph meets the " + x + "-axis. The zeros of (" + x + " − 2)(" + x + " + 3) are 2 and −3."},
		"multiplicity":         {"multiplicity", "How many times a zero's factor repeats. In (" + x + " − 1)" + mathfmt.SuperscriptHTML("2") + "(" + x + " + 4), the zero 1 has multiplicity 2. Even multiplicity: the graph touches the axis and turns back. Odd: it crosses."},
		"end_behavior":         {"end behavior", "Where the two ends of a graph go, far to the left and far to the right: up (toward ∞) or down (toward −∞)."},
		"degree_polynomial":    {"degree (of a polynomial)", "The highest power of " + x + " in a polynomial. " + x + mathfmt.SuperscriptHTML("3") + " − 2" + x + " + 7 has degree 3."},
		"leading_coefficient":  {"leading coefficient", "The number in front of the highest power of " + x + ". In −2" + x + mathfmt.SuperscriptHTML("3") + " + 5" + x + ", it's −2."},
		"rational_function":    {"rational function", "A function that is one polynomial divided by another, such as " + mathfmt.StackedFractionHTML(x+" + 1", x+" − 2") + "."},
		"vertical_asymptote":   {"vertical asymptote", "A vertical line " + x + " = a that a graph gets closer and closer to but never touches, shooting up or down beside it. It comes from a zero of the bottom of a fraction."},
		"horizontal_asymptote": {"horizontal asymptote", "A horizontal line " + mathfmt.VarHTML("y") + " = b that a graph levels off toward far to the left and right."},
		"hole":                 {"hole", "A single missing point on a graph, drawn as an open circle. It happens when a factor cancels from the top and bottom of a fraction: the input is still not allowed, but there's no asymptote there."},
	}
	for key, entry := range words {
		if _, taken := Entries[key]; taken {
			panic("glossary word defined twice: " + key)
		}
		Entries[key] = entry
	}
}
