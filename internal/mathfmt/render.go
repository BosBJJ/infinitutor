package mathfmt

// Rendering numbers, fractions and expressions as HTML for display, or as plain
// text in the form a student would type it.

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// NumHTML renders an integer with a true minus sign (−3, not -3).
func NumHTML(n int) string {
	if n < 0 {
		return "−" + strconv.Itoa(-n)
	}
	return strconv.Itoa(n)
}

// NumInParensHTML renders an integer, wrapping negatives in parentheses: (−3).
func NumInParensHTML(n int) string {
	if n < 0 {
		return "(" + NumHTML(n) + ")"
	}
	return NumHTML(n)
}

// SignedNumHTML renders " + n" or " − n" for use after another term.
func SignedNumHTML(n int) string {
	if n < 0 {
		return " − " + strconv.Itoa(-n)
	}
	return " + " + strconv.Itoa(n)
}

// StackedFractionHTML renders top over bottom with a fraction bar.
func StackedFractionHTML(n, d string) string {
	return `<span class="frac"><span class="num">` + n + `</span><span class="den">` + d + `</span></span>`
}

// SqrtHTML renders a square-root sign over s.
func SqrtHTML(s string) string {
	return `<span class="sqrt"><span class="radic">√</span><span class="radicand">` + s + `</span></span>`
}

// VarHTML renders a variable name in italics.
func VarHTML(name string) string { return "<i>" + name + "</i>" }

// SuperscriptHTML raises s, as for an exponent.
func SuperscriptHTML(s string) string { return "<sup>" + s + "</sup>" }

// VarPowerHTML renders name to the power p: "" for p = 0, x for 1, x² for 2.
func VarPowerHTML(name string, p int) string {
	switch p {
	case 0:
		return ""
	case 1:
		return VarHTML(name)
	}
	return VarHTML(name) + SuperscriptHTML(strconv.Itoa(p))
}

// FractionHTML renders a fraction as a stacked fraction with the sign in front,
// or as a whole number when the denominator is 1.
func FractionHTML(f Frac) string {
	if f.D == 1 {
		return NumHTML(f.N)
	}
	s := ""
	if f.N < 0 {
		s = "−"
	}
	return s + StackedFractionHTML(strconv.Itoa(AbsInt(f.N)), strconv.Itoa(f.D))
}

// PolynomialHTML renders a polynomial in name. Coefficients run from the
// highest power down to the constant; zero terms are left out.
func PolynomialHTML(name string, cs ...int) string {
	var b strings.Builder
	deg := len(cs) - 1
	first := true
	for i, c := range cs {
		p := deg - i
		if c == 0 {
			continue
		}
		if first {
			if c < 0 {
				b.WriteString("−")
			}
		} else if c < 0 {
			b.WriteString(" − ")
		} else {
			b.WriteString(" + ")
		}
		a := AbsInt(c)
		if a != 1 || p == 0 {
			b.WriteString(strconv.Itoa(a))
		}
		b.WriteString(VarPowerHTML(name, p))
		first = false
	}
	if first {
		return "0"
	}
	return b.String()
}

// PolynomialText is the plain-text version of PolynomialHTML (3x^2-2x+1),
// in the form a student would type.
func PolynomialText(name string, cs ...int) string {
	var b strings.Builder
	deg := len(cs) - 1
	first := true
	for i, c := range cs {
		p := deg - i
		if c == 0 {
			continue
		}
		if c < 0 {
			b.WriteString("-")
		} else if !first {
			b.WriteString("+")
		}
		a := AbsInt(c)
		if a != 1 || p == 0 {
			b.WriteString(strconv.Itoa(a))
		}
		switch {
		case p == 1:
			b.WriteString(name)
		case p > 1:
			b.WriteString(name + "^" + strconv.Itoa(p))
		}
		first = false
	}
	if first {
		return "0"
	}
	return b.String()
}

// fractionTermHTML renders a fractional coefficient times a variable, such as
// −⅔x, with a leading " + " or " − " unless it is the first term.
func fractionTermHTML(f Frac, name string, first bool) string {
	if f.IsZero() {
		return ""
	}
	sign := ""
	switch {
	case first && f.N < 0:
		sign = "−"
	case !first && f.N < 0:
		sign = " − "
	case !first:
		sign = " + "
	}
	a := Frac{AbsInt(f.N), f.D}
	body := ""
	if a.D == 1 {
		if a.N != 1 || name == "" {
			body = strconv.Itoa(a.N)
		}
	} else {
		body = StackedFractionHTML(strconv.Itoa(a.N), strconv.Itoa(a.D))
	}
	if name != "" {
		body += VarHTML(name)
	}
	return sign + body
}

// SlopeInterceptHTML renders m·x + b with fractional coefficients.
func SlopeInterceptHTML(m, b Frac, name string) string {
	s := fractionTermHTML(m, name, true)
	if s == "" {
		return FractionHTML(b)
	}
	return s + fractionTermHTML(b, "", false)
}

// FractionText renders a fraction as typed text: 3/4, or 2 for 2/1.
func FractionText(f Frac) string {
	if f.D == 1 {
		return strconv.Itoa(f.N)
	}
	return fmt.Sprintf("%d/%d", f.N, f.D)
}

// SlopeInterceptText is a parseable text version of m·x + b.
func SlopeInterceptText(m, b Frac, name string) string {
	return fmt.Sprintf("(%s)*%s+(%s)", FractionText(m), name, FractionText(b))
}

// BinomialHTML renders the binomial (a·x + c) in parentheses.
func BinomialHTML(a int, name string, c int) string { return "(" + PolynomialHTML(name, a, c) + ")" }

// BinomialText is the plain-text version of BinomialHTML.
func BinomialText(a int, name string, c int) string { return "(" + PolynomialText(name, a, c) + ")" }

// FormatFloat rounds x to at most the given number of decimals, without
// trailing zeros: FormatFloat(2.50, 2) = "2.5".
func FormatFloat(x float64, decimals int) string {
	p := math.Pow(10, float64(decimals))
	x = math.Round(x*p) / p
	return strconv.FormatFloat(x, 'f', -1, 64)
}

// Money formats an amount with exactly two decimals.
func Money(x float64) string { return fmt.Sprintf("%.2f", x) }

// DegreesHTML renders an angle in degrees: 45°.
func DegreesHTML(d int) string { return NumHTML(d) + "°" }

// MathHTML wraps a piece of math in a styled span.
func MathHTML(s string) string { return `<span class="math">` + s + `</span>` }

// SubstitutedTermsHTML shows a polynomial with a value plugged in, leaving out
// zero terms: coefficients (2, 0, −5) at −3 give "2(−3)² − 5".
func SubstitutedTermsHTML(value int, coeffs ...int) string {
	var b strings.Builder
	degree := len(coeffs) - 1
	for i, c := range coeffs {
		power := degree - i
		if c == 0 {
			continue
		}
		switch {
		case b.Len() == 0 && c < 0:
			b.WriteString("−")
		case b.Len() > 0 && c < 0:
			b.WriteString(" − ")
		case b.Len() > 0:
			b.WriteString(" + ")
		}
		size := AbsInt(c)
		if power == 0 {
			b.WriteString(strconv.Itoa(size))
			continue
		}
		if size != 1 {
			b.WriteString(strconv.Itoa(size))
		}
		b.WriteString("(" + NumHTML(value) + ")")
		if power > 1 {
			b.WriteString(SuperscriptHTML(strconv.Itoa(power)))
		}
	}
	if b.Len() == 0 {
		return "0"
	}
	return b.String()
}

// SubstitutionChainHTML shows the plug-in, each term's value, and the total,
// skipping any stage that would just repeat the one before it:
// "2(−3)² − 5 = 18 − 5 = 13".
func SubstitutionChainHTML(value int, coeffs ...int) string {
	degree := len(coeffs) - 1
	total := 0
	var pieces []int
	for i, c := range coeffs {
		if c == 0 {
			continue
		}
		term := c * PowInt(value, degree-i)
		total += term
		if term != 0 {
			pieces = append(pieces, term)
		}
	}
	stages := []string{SubstitutedTermsHTML(value, coeffs...)}
	termValues := "0"
	if len(pieces) > 0 {
		termValues = NumHTML(pieces[0])
		for _, t := range pieces[1:] {
			termValues += SignedNumHTML(t)
		}
	}
	for _, s := range []string{termValues, NumHTML(total)} {
		if s != stages[len(stages)-1] {
			stages = append(stages, s)
		}
	}
	return strings.Join(stages, " = ")
}

// PointHTML renders an ordered pair such as (2, −3).
func PointHTML(x, y int) string { return "(" + NumHTML(x) + ", " + NumHTML(y) + ")" }

// LogHTML renders log with a subscript base, such as log₂(8).
func LogHTML(base, arg string) string {
	return "log<sub>" + base + "</sub>(" + arg + ")"
}
