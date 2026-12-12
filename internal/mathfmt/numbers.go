// Package mathfmt has the small helpers used to write problems, lessons and
// glossary entries: integer and exact-fraction arithmetic (this file), and
// rendering math as HTML for display or as plain text a student could type
// (render.go).
package mathfmt

import (
	"math"
)

// AbsInt returns |a|.
func AbsInt(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

// GCD returns the greatest common divisor of |a| and |b| (0 if both are 0).
func GCD(a, b int) int {
	a, b = AbsInt(a), AbsInt(b)
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// LCM returns the least common multiple of |a| and |b|.
func LCM(a, b int) int { return AbsInt(a*b) / GCD(a, b) }

// PowInt returns b to the power e, for e >= 0.
func PowInt(b, e int) int {
	r := 1
	for i := 0; i < e; i++ {
		r *= b
	}
	return r
}

// IsSquare reports whether n is a perfect square (0, 1, 4, 9, …).
func IsSquare(n int) bool {
	if n < 0 {
		return false
	}
	s := int(math.Round(math.Sqrt(float64(n))))
	return s*s == n
}

// SimplifyRadical writes √n as k√m with m square-free: SimplifyRadical(18) = (3, 2).
func SimplifyRadical(n int) (k, m int) {
	k, m = 1, n
	for f := 2; f*f <= m; f++ {
		for m%(f*f) == 0 {
			m /= f * f
			k *= f
		}
	}
	return
}

// ---------- fractions ----------

// Frac is an exact fraction N/D. Values made with NewFrac are in lowest terms
// with D > 0; a literal Frac{N: 6, D: 8} keeps an unreduced fraction for display.
type Frac struct{ N, D int }

// NewFrac returns n/d in lowest terms with a positive denominator.
func NewFrac(n, d int) Frac {
	if d == 0 {
		panic("zero denominator")
	}
	if d < 0 {
		n, d = -n, -d
	}
	g := GCD(n, d)
	if g == 0 {
		g = 1
	}
	return Frac{n / g, d / g}
}

// IntFrac returns the whole number n as a fraction n/1.
func IntFrac(n int) Frac { return Frac{n, 1} }

// Arithmetic on fractions; results are in lowest terms.

func (a Frac) Add(b Frac) Frac { return NewFrac(a.N*b.D+b.N*a.D, a.D*b.D) }
func (a Frac) Sub(b Frac) Frac { return NewFrac(a.N*b.D-b.N*a.D, a.D*b.D) }
func (a Frac) Mul(b Frac) Frac { return NewFrac(a.N*b.N, a.D*b.D) }
func (a Frac) Div(b Frac) Frac { return NewFrac(a.N*b.D, a.D*b.N) }
func (a Frac) Neg() Frac       { return Frac{-a.N, a.D} }
func (a Frac) Float() float64  { return float64(a.N) / float64(a.D) }
func (a Frac) IsZero() bool    { return a.N == 0 }
func (a Frac) Recip() Frac     { return NewFrac(a.D, a.N) }
