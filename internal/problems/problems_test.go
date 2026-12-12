package problems

import (
	"math"
	"testing"
)

func TestCheckForms(t *testing.T) {
	expr := Problem{Kind: KindExpr, Ans: Answer{Expr: "(x+2)(x+3)", Factored: true, NoSimp: true}}
	cases := []struct {
		p    Problem
		in   string
		want string
	}{
		{expr, "(x+3)(x+2)", "correct"},
		{expr, "x^2+5x+6", "retry"},
		{expr, "(x+2)(x+4)", "incorrect"},
		{Problem{Kind: KindExpr, Ans: Answer{Expr: "x^2+5x+6", Expanded: true}}, "(x+2)(x+3)", "retry"},
		{Problem{Kind: KindExpr, Ans: Answer{Expr: "x^2+5x+6", Expanded: true}}, "y = 6 + 5x + x^2", "correct"},
		{Problem{Kind: KindNumber, Ans: Answer{Value: 0.75, Simplest: true}}, "6/8", "retry"},
		{Problem{Kind: KindNumber, Ans: Answer{Value: 0.75, Simplest: true}}, "3/4", "correct"},
		{Problem{Kind: KindNumber, Ans: Answer{Value: 0.75}}, "0.75", "correct"},
		{Problem{Kind: KindNumber, Ans: Answer{Value: 2.5}}, "2 1/2", "correct"},
		{Problem{Kind: KindNumber, Ans: Answer{Value: math.Sqrt(3) / 2}}, "√3/2", "correct"},
		{Problem{Kind: KindNumber, Ans: Answer{Value: 3 * math.Pi / 4}}, "3π/4", "correct"},
		{Problem{Kind: KindNumber, Ans: Answer{Value: 6.72e7, SciForm: true}}, "67200000", "retry"},
		{Problem{Kind: KindNumber, Ans: Answer{Value: 6.72e7, SciForm: true}}, "6.72 × 10^7", "correct"},
		{Problem{Kind: KindList, Ans: Answer{Values: []float64{2, -3}}}, "x = -3 or x = 2", "correct"},
		{Problem{Kind: KindList, Ans: Answer{}}, "no solution", "correct"},
		{Problem{Kind: KindPoint, Ans: Answer{Values: []float64{2, -3}}}, "(-3, 2)", "incorrect"},
		{Problem{Kind: KindIneq, Ans: Answer{Op: ">=", Value: 4}}, "4 ≤ x", "correct"},
		{Problem{Kind: KindIneq, Ans: Answer{Op: ">=", Value: 4}}, "x > 4", "incorrect"},
		{Problem{Kind: KindNumber, Ans: Answer{Value: 6}}, "2 3", "retry"},
	}
	for _, c := range cases {
		if got := Check(c.p, c.in).Status; got != c.want {
			t.Errorf("input %q: got %s, want %s", c.in, got, c.want)
		}
	}
}

func TestEmptyListIsNotNoSolution(t *testing.T) {
	p := Problem{Kind: KindList}
	for _, in := range []string{",", "()", " , "} {
		if got := Check(p, in).Status; got != "retry" {
			t.Errorf("Check(%q) = %s, want retry", in, got)
		}
	}
}

func TestTypedSetAnswers(t *testing.T) {
	outside := setAnswer(Problem{}, []Interval{{Lo: math.Inf(-1), Hi: -2}, {Lo: 3, Hi: math.Inf(1), LoClosed: true}})
	between := setAnswer(Problem{}, []Interval{{Lo: -2, Hi: 3, LoClosed: true, HiClosed: true}})
	allBut := setAnswer(Problem{}, []Interval{{Lo: math.Inf(-1), Hi: 1}, {Lo: 1, Hi: math.Inf(1)}})
	cases := []struct {
		p     Problem
		input string
		want  string
	}{
		{outside, outside.Canonical, "correct"},
		{outside, "x < -2 or x ≥ 3", "correct"},
		{outside, "(-inf, -2) U [3, inf)", "correct"},
		{outside, "(−∞, −2) ∪ [3, ∞)", "correct"},
		{outside, "x < -2 or x > 3", "incorrect"},
		{outside, "-2 < x < 3", "incorrect"},
		{between, between.Canonical, "correct"},
		{between, "x >= -2 and x <= 3", "correct"},
		{between, "[-2, 3]", "correct"},
		{between, "3 >= x >= -2", "correct"},
		{between, "(-2, 3)", "incorrect"},
		{allBut, "x != 1", "correct"},
		{allBut, "(-inf,1)U(1,inf)", "correct"},
		{allBut, "all real numbers", "incorrect"},
		{setAnswer(Problem{}, []Interval{}), "no solution", "correct"},
		{setAnswer(Problem{}, []Interval{{Lo: math.Inf(-1), Hi: math.Inf(1)}}), "all real numbers", "correct"},
		{between, "banana", "retry"},
	}
	for _, c := range cases {
		if got := Check(c.p, c.input).Status; got != c.want {
			t.Errorf("%q (answer %q): got %s, want %s", c.input, c.p.Canonical, got, c.want)
		}
	}
}

func TestTypedEquationAndWordAnswers(t *testing.T) {
	line := equationAnswer(Problem{}, "y = 2x + 1", "")
	circle := equationAnswer(Problem{}, "(x-1)^2 + (y+2)^2 = 9", "", "x", "y")
	wave := equationAnswer(Problem{}, "y = 3*sin(2x) + 1", "")
	conic := wordAnswer(Problem{}, "ellipse", []string{"ellipse"}, []string{"circle", "parabola", "hyperbola"}, []string{"parabola", "circle", "ellipse", "hyperbola"})
	cases := []struct {
		p     Problem
		input string
		want  string
	}{
		{line, "y = 2x + 1", "correct"},
		{line, "2x - y + 1 = 0", "correct"},
		{line, "y = 2x - 1", "incorrect"},
		{line, "2x + 1", "retry"},
		{circle, "(x - 1)² + (y + 2)² = 9", "correct"},
		{circle, "x^2 - 2x + y^2 + 4y - 4 = 0", "correct"},
		{circle, "(x + 1)^2 + (y - 2)^2 = 9", "incorrect"},
		{circle, "(x-1)^2 + (y+2)^2 = 3", "incorrect"},
		{wave, "y = 3sin(2x) + 1", "correct"},
		{wave, "y = 3sin(x) + 1", "incorrect"},
		{conic, "Ellipse", "correct"},
		{conic, "an ellipse", "correct"},
		{conic, "circle", "incorrect"},
		{conic, "oval", "retry"},
	}
	for _, c := range cases {
		if got := Check(c.p, c.input).Status; got != c.want {
			t.Errorf("%q (answer %q): got %s, want %s", c.input, c.p.Canonical, got, c.want)
		}
	}
}

func TestSimplifiedRadicalRequired(t *testing.T) {
	p := Problem{Kind: KindNumber, Ans: Answer{Value: 3 * math.Sqrt(2), Radical: true}}
	for input, want := range map[string]string{"3sqrt(2)": "correct", "3√2": "correct", "sqrt(18)": "retry", "√18": "retry", "2sqrt(2)": "incorrect"} {
		if got := Check(p, input).Status; got != want {
			t.Errorf("%q: got %s, want %s", input, got, want)
		}
	}
}

func TestExpressionDefinedFarFromZero(t *testing.T) {
	p := Problem{Kind: KindExpr, Ans: Answer{Expr: "sqrt(x-6)+1", NoSimp: true}}
	if got := Check(p, "sqrt(x - 6) + 1").Status; got != "correct" {
		t.Errorf("sqrt(x - 6) + 1: got %s, want correct", got)
	}
	if got := Check(p, "sqrt(x - 5) + 1").Status; got != "incorrect" {
		t.Errorf("sqrt(x - 5) + 1: got %s, want incorrect", got)
	}
}
