// Package problems defines a problem and its answer, grades what a student
// types (this file), and generates a fresh problem with a worked solution for
// every topic (gen_*.go).
package problems

import (
	"math"
	"math/rand/v2"
	"regexp"
	"strconv"
	"strings"

	"github.com/BosBJJ/infinitutor/internal/mathexpr"
	"github.com/BosBJJ/infinitutor/internal/mathfmt"
)

// AnswerKind says what sort of answer a problem expects and how it is graded.
type AnswerKind string

const (
	KindNumber AnswerKind = "number"
	KindExpr   AnswerKind = "expr"
	KindList   AnswerKind = "list"  // unordered set of numbers, e.g. roots
	KindPoint  AnswerKind = "point" // ordered pair
	KindIneq   AnswerKind = "ineq"
)

// Answer describes what counts as correct.
type Answer struct {
	Value    float64   // number
	Values   []float64 // list / point
	Expr     string    // expr: expected expression (plain text)
	Vars     []string  // expr / ineq variables (default x)
	Tol      float64   // number: absolute tolerance (0 = exact up to rounding)
	Simplest bool      // number: fractions must be in lowest terms
	SciForm  bool      // number: must be written as a × 10^n
	Factored bool      // expr: must be completely factored
	Expanded bool      // expr: must be multiplied out
	OneFrac  bool      // expr: must be a single fraction
	NoSimp   bool      // expr: skip the "fully simplified" check
	Op       string    // ineq: <, >, <=, >=

	Radical bool // number / expr: square roots must be simplified (no sqrt(18))

	Set        []Interval // set: the solution set
	Words      []string   // word: spellings that count as right, lower case
	KnownWords []string   // word: other recognised words, graded wrong instead of "unreadable"
	Vocabulary []string   // word: the words shown when the input isn't recognised
}

// Problem is a generated question with its answer and worked solution.
type Problem struct {
	Prompt    string     // HTML
	Kind      AnswerKind //
	Ans       Answer     //
	Canonical string     // text a student could type that is accepted
	Display   string     // HTML of the correct answer
	Steps     []string   // HTML worked solution
	Hint      string     // extra input instructions
}

// CheckResult is a grade. "retry" means the answer was unclear or unfinished
// (for example not fully simplified); it doesn't count as right or wrong.
type CheckResult struct {
	Status  string `json:"status"` // correct | incorrect | retry
	Message string `json:"message,omitempty"`
}

func retry(msg string) CheckResult { return CheckResult{Status: "retry", Message: msg} }

var (
	correctRes   = CheckResult{Status: "correct"}
	incorrectRes = CheckResult{Status: "incorrect"}
)

func approxEqual(a, b float64) bool {
	if math.IsNaN(a) || math.IsNaN(b) || math.IsInf(a, 0) || math.IsInf(b, 0) {
		return false
	}
	d := math.Abs(a - b)
	return d <= 1e-9 || d <= 1e-7*math.Max(math.Abs(a), math.Abs(b))
}

// stripLHS removes a leading "x =", "y =", "f(x) =" etc.
func stripLHS(s string) string {
	if i := strings.LastIndex(s, "="); i >= 0 {
		return s[i+1:]
	}
	return s
}

var (
	mixedRe   = regexp.MustCompile(`^\s*(-?)\s*(\d+)\s+(\d+)\s*/\s*(\d+)\s*$`)
	simpleFrc = regexp.MustCompile(`^\s*-?\s*\(?\s*-?(\d+)\s*/\s*(\d+)\s*\)?\s*$`)
	sciRe     = regexp.MustCompile(`^\s*-?\s*(\d+(?:\.\d+)?)\s*(?:\*|x|×|·)\s*10\s*\^\s*\(?\s*-?\d+\s*\)?\s*$`)
)

// parseNumber reads a numeric answer (fractions, mixed numbers, sqrt, pi …).
func parseNumber(s string) (float64, string) {
	s = mathexpr.NormalizeInput(s)
	if mm := mixedRe.FindStringSubmatch(s); mm != nil {
		w, _ := strconv.Atoi(mm[2])
		n, _ := strconv.Atoi(mm[3])
		d, _ := strconv.Atoi(mm[4])
		if d == 0 {
			return 0, "Division by zero."
		}
		val := float64(w) + float64(n)/float64(d)
		if mm[1] == "-" {
			val = -val
		}
		return val, ""
	}
	n, err := mathexpr.Parse(s)
	if err != nil {
		return 0, "I couldn't read that: " + err.Error() + "."
	}
	if len(n.Vars(nil)) > 0 {
		return 0, "Please enter a number (no variables)."
	}
	val := n.Eval(nil)
	if math.IsNaN(val) || math.IsInf(val, 0) {
		return 0, "That value is undefined."
	}
	return val, ""
}

var noneWords = []string{"none", "no solution", "no real solution", "dne", "∅", "empty"}

func isNone(s string) bool {
	l := strings.ToLower(strings.TrimSpace(s))
	for _, w := range noneWords {
		if strings.Contains(l, w) {
			return true
		}
	}
	return l == "{}"
}

var listSplit = regexp.MustCompile(`\s*(?:,|;|\bor\b|\band\b)\s*`)

// Check grades a student's input against a problem.
func Check(p Problem, input string) CheckResult {
	input = strings.TrimSpace(input)
	if input == "" {
		return retry("Enter an answer first.")
	}
	a := p.Ans
	switch p.Kind {
	case KindNumber:
		raw := stripLHS(input)
		val, msg := parseNumber(raw)
		if msg != "" {
			return retry(msg)
		}
		ok := false
		if a.Tol > 0 {
			ok = math.Abs(val-a.Value) <= a.Tol+1e-9
		} else {
			ok = approxEqual(val, a.Value)
		}
		if !ok {
			return incorrectRes
		}
		if a.Simplest {
			if mm := simpleFrc.FindStringSubmatch(mathexpr.NormalizeInput(raw)); mm != nil {
				n, _ := strconv.Atoi(mm[1])
				d, _ := strconv.Atoi(mm[2])
				if mathfmt.GCD(n, d) > 1 {
					return retry("Your answer is equivalent, but write the fraction in lowest terms.")
				}
			}
		}
		if a.Radical && hasUnsimplifiedRoot(raw) {
			return retry(unsimplifiedRootMessage)
		}
		if a.SciForm {
			mm := sciRe.FindStringSubmatch(mathexpr.NormalizeInput(raw))
			if mm == nil {
				return retry("Your value is right — now write it in scientific notation, like 3.2*10^5.")
			}
			c, _ := strconv.ParseFloat(mm[1], 64)
			if c < 1 || c >= 10 {
				return retry("In scientific notation the leading number must be at least 1 and less than 10.")
			}
		}
		return correctRes

	case KindExpr:
		return checkExpr(p, stripLHS(input))

	case KindList, KindPoint:
		s := mathexpr.NormalizeInput(input)
		if p.Kind == KindList && len(a.Values) == 0 {
			if isNone(s) {
				return correctRes
			}
		}
		if isNone(s) {
			return incorrectRes
		}
		if p.Kind == KindPoint {
			s = strings.TrimSpace(s)
			s = strings.TrimPrefix(s, "(")
			s = strings.TrimSuffix(s, ")")
		}
		parts := listSplit.Split(s, -1)
		var vals []float64
		for _, part := range parts {
			part = strings.TrimSpace(stripLHS(part))
			if part == "" {
				continue
			}
			val, msg := parseNumber(part)
			if msg != "" {
				return retry(msg)
			}
			vals = append(vals, val)
		}
		if len(vals) == 0 {
			if p.Kind == KindList {
				return retry("Enter your answers separated by commas, or type \"none\" if there is no solution.")
			}
			return retry("Enter an ordered pair like (2, -3).")
		}
		if p.Kind == KindPoint {
			if len(vals) != 2 {
				return retry("Enter an ordered pair like (2, -3).")
			}
			if approxEqual(vals[0], a.Values[0]) && approxEqual(vals[1], a.Values[1]) {
				return correctRes
			}
			return incorrectRes
		}
		if sameSet(vals, a.Values) {
			return correctRes
		}
		return incorrectRes

	case KindIneq:
		return checkIneq(p, input)
	case KindSet:
		return checkSet(p, input)
	case KindEquation:
		return checkEquation(p, input)
	case KindWord:
		return checkWord(p, input)
	}
	return retry("Unknown answer type.")
}

func dedupe(xs []float64) []float64 {
	var out []float64
outer:
	for _, x := range xs {
		for _, y := range out {
			if approxEqual(x, y) {
				continue outer
			}
		}
		out = append(out, x)
	}
	return out
}

func sameSet(a, b []float64) bool {
	a, b = dedupe(a), dedupe(b)
	if len(a) != len(b) {
		return false
	}
	for _, x := range a {
		found := false
		for _, y := range b {
			if approxEqual(x, y) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func exprVars(a Answer) []string {
	if len(a.Vars) == 0 {
		return []string{"x"}
	}
	return a.Vars
}

// equivalent compares two expressions numerically at sample points.
func equivalent(user, want *mathexpr.Node, vars []string) bool {
	rng := rand.New(rand.NewPCG(12345, 67890))
	valid := 0
	for i := 0; i < 60 && valid < 10; i++ {
		// mostly small values, with wider ones mixed in so expressions defined
		// only far from 0 (like sqrt(x - 6)) still get tested
		spread := 9.0
		if i%3 == 2 {
			spread = 40
		}
		env := map[string]float64{}
		for _, name := range vars {
			env[name] = math.Round((rng.Float64()*spread-spread/2)*1000)/1000 + 0.0137
		}
		w := want.Eval(env)
		u := user.Eval(env)
		if math.IsNaN(w) || math.IsInf(w, 0) || math.Abs(w) > 1e12 {
			continue
		}
		if math.IsNaN(u) || math.IsInf(u, 0) {
			continue
		}
		if !approxEqual(u, w) {
			return false
		}
		valid++
	}
	return valid >= 5
}

func checkExpr(p Problem, input string) CheckResult {
	a := p.Ans
	vars := exprVars(a)
	allowed := map[string]bool{}
	for _, name := range vars {
		allowed[name] = true
	}
	user, err := mathexpr.Parse(input)
	if err != nil {
		return retry("I couldn't read that: " + err.Error() + ".")
	}
	for name := range user.Vars(allowed) {
		if !allowed[name] {
			return retry("Your answer uses \"" + name + "\" — use only " + strings.Join(vars, ", ") + ".")
		}
	}
	want, err := mathexpr.Parse(a.Expr)
	if err != nil {
		return retry("Internal error: bad expected answer.")
	}
	if !equivalent(user, want, vars) {
		return incorrectRes
	}
	if a.Radical && hasUnsimplifiedRoot(input) {
		return retry(unsimplifiedRootMessage)
	}
	if a.Factored && user.FactorCount() < want.FactorCount() {
		return retry("That's equivalent, but it isn't factored completely.")
	}
	if a.Expanded && !user.IsExpanded() {
		return retry("That's equivalent — now multiply it out and combine like terms.")
	}
	if a.OneFrac && !user.IsSingleFraction() {
		return retry("That's equivalent — now combine it into a single fraction.")
	}
	if !a.NoSimp && user.VarCount() > want.VarCount() {
		return retry("That's equivalent, but it isn't fully simplified.")
	}
	return correctRes
}

var ineqRe = regexp.MustCompile(`(<=|>=|<|>)`)

func flipOp(op string) string {
	switch op {
	case "<":
		return ">"
	case ">":
		return "<"
	case "<=":
		return ">="
	case ">=":
		return "<="
	}
	return op
}

func checkIneq(p Problem, input string) CheckResult {
	s := strings.NewReplacer("≤", "<=", "≥", ">=", "=<", "<=", "=>", ">=").Replace(input)
	s = mathexpr.NormalizeInput(s)
	locs := ineqRe.FindAllStringIndex(s, -1)
	if len(locs) != 1 {
		return retry("Enter one inequality, like x >= 4.")
	}
	op := s[locs[0][0]:locs[0][1]]
	left := strings.TrimSpace(s[:locs[0][0]])
	right := strings.TrimSpace(s[locs[0][1]:])
	name := exprVars(p.Ans)[0]
	var valText string
	switch {
	case left == name:
		valText = right
	case right == name:
		valText = left
		op = flipOp(op)
	default:
		return retry("Write the inequality with " + name + " alone on one side, like " + name + " < 3.")
	}
	val, msg := parseNumber(valText)
	if msg != "" {
		return retry(msg)
	}
	if op == p.Ans.Op && approxEqual(val, p.Ans.Value) {
		return correctRes
	}
	return incorrectRes
}
