package mathexpr

import (
	"math"
	"testing"
)

func TestParserPrecedence(t *testing.T) {
	cases := map[string]float64{
		"-2^2": -4, "2^-1": 0.5, "2x": 6, "x(x+1)": 12, "sqrt(16)+1": 5, "|1-x|": 2,
		"log_2(8)": 3, "2^3^2": 512, "6/2(1+2)": 9, "3x^2": 27,
	}
	for in, want := range cases {
		n, err := Parse(in)
		if err != nil {
			t.Fatalf("%q: %v", in, err)
		}
		if got := n.Eval(map[string]float64{"x": 3}); math.Abs(got-want) > 1e-9 {
			t.Errorf("%q = %v, want %v", in, got, want)
		}
	}
}
