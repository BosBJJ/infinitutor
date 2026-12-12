package problems

// Typed answers that used to be multiple choice: solution sets (inequalities,
// interval notation, domains), equations (a line, a circle, a sine wave), and
// single words (the name of a conic, "infinity" for end behavior).

import (
	"math"
	"math/rand/v2"
	"regexp"
	"sort"
	"strings"

	"github.com/BosBJJ/infinitutor/internal/mathexpr"
	"github.com/BosBJJ/infinitutor/internal/mathfmt"
)

const (
	KindSet      AnswerKind = "set"      // a set of real numbers: inequalities or interval notation
	KindEquation AnswerKind = "equation" // an equation in x (and y)
	KindWord     AnswerKind = "word"     // one word or short phrase from a small vocabulary
)

// Interval is one piece of a solution set, from Lo to Hi. Use math.Inf for an
// end that goes on forever; LoClosed / HiClosed say whether a finite end is included.
type Interval struct {
	Lo, Hi             float64
	LoClosed, HiClosed bool
}

func (iv Interval) contains(x float64) bool {
	aboveLo := x > iv.Lo || (iv.LoClosed && x == iv.Lo)
	belowHi := x < iv.Hi || (iv.HiClosed && x == iv.Hi)
	return aboveLo && belowHi
}

func setContains(set []Interval, x float64) bool {
	for _, iv := range set {
		if iv.contains(x) {
			return true
		}
	}
	return false
}

// sameRealSet compares two sets by testing every boundary, a point between
// each pair of neighbouring boundaries, and points far out on both sides.
func sameRealSet(a, b []Interval) bool {
	var cuts []float64
	for _, set := range [][]Interval{a, b} {
		for _, iv := range set {
			for _, v := range []float64{iv.Lo, iv.Hi} {
				if !math.IsInf(v, 0) {
					cuts = append(cuts, v)
				}
			}
		}
	}
	sort.Float64s(cuts)
	tests := []float64{-1e9, 1e9}
	for i, c := range cuts {
		tests = append(tests, c, c-1e-7, c+1e-7)
		if i > 0 {
			tests = append(tests, (cuts[i-1]+c)/2)
		}
	}
	for _, x := range tests {
		if setContains(a, x) != setContains(b, x) {
			return false
		}
	}
	return true
}

var (
	setUnionSplit = regexp.MustCompile(`(?i)\s*(?:\bor\b|∪|\bu\b)\s*`)
	setAndSplit   = regexp.MustCompile(`(?i)\s*(?:\band\b|,)\s*`)
	intervalRe    = regexp.MustCompile(`^([\(\[])\s*([^,]+?)\s*,\s*([^,]+?)\s*([\)\]])$`)
	setOpRe       = regexp.MustCompile(`(<=|>=|!=|<|>)`)
	allRealsRe    = regexp.MustCompile(`(?i)^(all real( numbers?)?|all reals|reals|r|ℝ|every real number|any real number)$`)
)

// setBound reads one end of an interval or inequality: a number, or ±infinity.
func setBound(s string) (float64, string) {
	l := strings.ToLower(strings.TrimSpace(s))
	l = strings.NewReplacer("∞", "inf", "infinity", "inf", "−", "-", " ", "").Replace(l)
	switch l {
	case "inf", "+inf":
		return math.Inf(1), ""
	case "-inf":
		return math.Inf(-1), ""
	}
	return parseNumber(s)
}

// parseRealSet reads a set typed as inequalities ("x < −2 or x > 3",
// "−2 ≤ x ≤ 3", "x ≠ 1"), interval notation ("(−∞, −2) ∪ [3, ∞)"),
// "all real numbers", or "no solution".
func parseRealSet(input, name string) ([]Interval, string) {
	s := strings.NewReplacer("≤", "<=", "≥", ">=", "=<", "<=", "=>", ">=", "≠", "!=", "<>", "!=", "−", "-", "–", "-").Replace(strings.TrimSpace(input))
	if isNone(s) {
		return []Interval{}, ""
	}
	if allRealsRe.MatchString(strings.TrimSpace(s)) {
		return []Interval{{Lo: math.Inf(-1), Hi: math.Inf(1)}}, ""
	}
	var set []Interval
	for _, piece := range setUnionSplit.Split(s, -1) {
		piece = strings.TrimSpace(piece)
		if piece == "" {
			continue
		}
		if mm := intervalRe.FindStringSubmatch(piece); mm != nil {
			lo, msg := setBound(mm[2])
			if msg != "" {
				return nil, msg
			}
			hi, msg := setBound(mm[3])
			if msg != "" {
				return nil, msg
			}
			set = append(set, Interval{Lo: lo, Hi: hi, LoClosed: mm[1] == "[", HiClosed: mm[4] == "]"})
			continue
		}
		// one or more inequalities joined by "and": intersect them
		part := []Interval{{Lo: math.Inf(-1), Hi: math.Inf(1)}}
		for _, clause := range setAndSplit.Split(piece, -1) {
			ivs, msg := parseSetInequality(clause, name)
			if msg != "" {
				return nil, msg
			}
			part = intersectSets(part, ivs)
		}
		set = append(set, part...)
	}
	if len(set) == 0 {
		return nil, "Enter the solution as inequalities like x < 2 or x >= 5, or in interval notation like (-inf, 2) U [5, inf)."
	}
	return set, ""
}

// parseSetInequality reads "x < 3", "3 > x", "−2 <= x < 3" or "x != 4".
func parseSetInequality(clause, name string) ([]Interval, string) {
	locs := setOpRe.FindAllStringIndex(clause, -1)
	parts := []string{}
	ops := []string{}
	last := 0
	for _, l := range locs {
		parts = append(parts, strings.TrimSpace(clause[last:l[0]]))
		ops = append(ops, clause[l[0]:l[1]])
		last = l[1]
	}
	parts = append(parts, strings.TrimSpace(clause[last:]))
	help := "Write it with " + name + " in it, like " + name + " < 3, -2 <= " + name + " <= 5, or " + name + " != 4."
	isVar := func(s string) bool { return strings.EqualFold(mathexpr.NormalizeInput(s), name) }
	switch len(ops) {
	case 1:
		op, left, right := ops[0], parts[0], parts[1]
		if isVar(right) && !isVar(left) {
			left, right, op = right, left, flipOp(op)
		}
		if !isVar(left) {
			return nil, help
		}
		v, msg := setBound(right)
		if msg != "" {
			return nil, msg
		}
		switch op {
		case "<":
			return []Interval{{Lo: math.Inf(-1), Hi: v}}, ""
		case "<=":
			return []Interval{{Lo: math.Inf(-1), Hi: v, HiClosed: true}}, ""
		case ">":
			return []Interval{{Lo: v, Hi: math.Inf(1)}}, ""
		case ">=":
			return []Interval{{Lo: v, Hi: math.Inf(1), LoClosed: true}}, ""
		case "!=":
			return []Interval{{Lo: math.Inf(-1), Hi: v}, {Lo: v, Hi: math.Inf(1)}}, ""
		}
	case 2:
		if !isVar(parts[1]) {
			return nil, help
		}
		lo, msg := setBound(parts[0])
		if msg != "" {
			return nil, msg
		}
		hi, msg := setBound(parts[2])
		if msg != "" {
			return nil, msg
		}
		lowOp, highOp := ops[0], ops[1]
		if (lowOp == ">" || lowOp == ">=") && (highOp == ">" || highOp == ">=") {
			lo, hi, lowOp, highOp = hi, lo, flipOp(highOp), flipOp(lowOp)
		}
		if (lowOp != "<" && lowOp != "<=") || (highOp != "<" && highOp != "<=") {
			return nil, help
		}
		return []Interval{{Lo: lo, Hi: hi, LoClosed: lowOp == "<=", HiClosed: highOp == "<="}}, ""
	}
	return nil, help
}

// intersectSets returns the points in both a and b.
func intersectSets(a, b []Interval) []Interval {
	var out []Interval
	for _, x := range a {
		for _, y := range b {
			iv := Interval{Lo: math.Max(x.Lo, y.Lo), Hi: math.Min(x.Hi, y.Hi)}
			iv.LoClosed = (x.Lo != iv.Lo || x.LoClosed) && (y.Lo != iv.Lo || y.LoClosed)
			iv.HiClosed = (x.Hi != iv.Hi || x.HiClosed) && (y.Hi != iv.Hi || y.HiClosed)
			if iv.Lo < iv.Hi || (iv.Lo == iv.Hi && iv.LoClosed && iv.HiClosed) {
				out = append(out, iv)
			}
		}
	}
	return out
}

func checkSet(p Problem, input string) CheckResult {
	user, msg := parseRealSet(input, exprVars(p.Ans)[0])
	if msg != "" {
		return retry(msg)
	}
	if sameRealSet(user, p.Ans.Set) {
		return correctRes
	}
	return incorrectRes
}

// setAnswer finishes a problem whose answer is a set of real numbers in the
// variable x, typed as inequalities; interval notation is accepted too.
func setAnswer(p Problem, set []Interval) Problem {
	p.Kind = KindSet
	p.Ans = Answer{Set: set}
	p.Canonical, p.Display = setText(set, "x", false), setText(set, "x", true)
	if p.Hint == "" {
		p.Hint = "Type inequalities like x < -2 or x >= 3 (or -2 <= x < 3), or interval notation like (-inf, -2) U [3, inf). Type \"no solution\" or \"all real numbers\" if that's the answer."
	}
	return p
}

// setText writes a set as inequalities: typed text, or HTML when html is true.
func setText(set []Interval, name string, html bool) string {
	if len(set) == 0 {
		return "no solution"
	}
	num := func(v float64) string {
		if html {
			return mathfmt.FormatFloat(v, 4)
		}
		return strings.ReplaceAll(mathfmt.FormatFloat(v, 4), "−", "-")
	}
	le, ge := "<=", ">="
	if html {
		le, ge = "≤", "≥"
	}
	v := name
	if html {
		v = mathfmt.VarHTML(name)
	}
	var parts []string
	for _, iv := range set {
		loInf, hiInf := math.IsInf(iv.Lo, -1), math.IsInf(iv.Hi, 1)
		lowOp, highOp := "<", "<"
		if iv.LoClosed {
			lowOp = le
		}
		if iv.HiClosed {
			highOp = le
		}
		switch {
		case loInf && hiInf:
			return "all real numbers"
		case loInf:
			parts = append(parts, v+" "+highOp+" "+num(iv.Hi))
		case hiInf:
			op := ">"
			if iv.LoClosed {
				op = ge
			}
			parts = append(parts, v+" "+op+" "+num(iv.Lo))
		default:
			parts = append(parts, num(iv.Lo)+" "+lowOp+" "+v+" "+highOp+" "+num(iv.Hi))
		}
	}
	text := strings.Join(parts, " or ")
	if html {
		return mathfmt.MathHTML(strings.ReplaceAll(text, " or ", " </span>or<span class=\"math\"> "))
	}
	return text
}

// checkEquation accepts any equation with the same solutions: the student's
// left side minus right side must be a constant multiple of the expected one
// at many sample points, so y = 2x + 1 and 2x - y + 1 = 0 both count.
func checkEquation(p Problem, input string) CheckResult {
	vars := exprVars(p.Ans)
	sides := strings.Split(mathexpr.NormalizeInput(input), "=")
	if len(sides) != 2 || strings.TrimSpace(sides[0]) == "" || strings.TrimSpace(sides[1]) == "" {
		return retry("Enter an equation with one = sign, like " + equationExample(p) + ".")
	}
	user, err := mathexpr.Parse("(" + sides[0] + ")-(" + sides[1] + ")")
	if err != nil {
		return retry("I couldn't read that: " + err.Error() + ".")
	}
	allowed := map[string]bool{}
	for _, v := range vars {
		allowed[v] = true
	}
	for name := range user.Vars(allowed) {
		if !allowed[name] {
			return retry("Your equation uses \"" + name + "\" — use only " + strings.Join(vars, " and ") + ".")
		}
	}
	wantSides := strings.Split(p.Ans.Expr, "=")
	want, err := mathexpr.Parse("(" + wantSides[0] + ")-(" + wantSides[1] + ")")
	if err != nil {
		return retry("Internal error: bad expected answer.")
	}
	rng := rand.New(rand.NewPCG(424242, 777))
	ratio, valid := 0.0, 0
	for i := 0; i < 60 && valid < 12; i++ {
		env := map[string]float64{}
		for _, name := range vars {
			env[name] = math.Round((rng.Float64()*12-6)*1000)/1000 + 0.0137
		}
		w, u := want.Eval(env), user.Eval(env)
		if math.IsNaN(w) || math.IsInf(w, 0) || math.IsNaN(u) || math.IsInf(u, 0) || math.Abs(w) < 1e-6 {
			continue
		}
		r := u / w
		if valid == 0 {
			if math.Abs(r) < 1e-9 {
				return incorrectRes
			}
			ratio = r
		} else if !approxEqual(r, ratio) {
			return incorrectRes
		}
		valid++
	}
	if valid < 6 {
		return incorrectRes
	}
	return correctRes
}

// equationAnswer finishes a problem whose answer is an equation. expr is the
// expected equation as typed text with one "=", such as "y = 3*sin(2x) + 1";
// vars defaults to x and y.
func equationAnswer(p Problem, expr, display string, vars ...string) Problem {
	if len(vars) == 0 {
		vars = []string{"x", "y"}
	}
	p.Kind = KindEquation
	p.Ans = Answer{Expr: expr, Vars: vars}
	p.Canonical, p.Display = expr, display
	return p
}

// equationExample is a short example equation for retry messages.
func equationExample(p Problem) string {
	if strings.Contains(p.Ans.Expr, "^2") && strings.Contains(p.Ans.Expr, "y") {
		return "(x - 1)^2 + (y + 2)^2 = 9"
	}
	return "y = 2x + 1"
}

func checkWord(p Problem, input string) CheckResult {
	w := strings.ToLower(strings.TrimSpace(input))
	w = strings.NewReplacer("∞", "infinity", "−", "-", ".", "").Replace(w)
	for _, article := range []string{"a ", "an ", "the "} {
		w = strings.TrimPrefix(w, article)
	}
	w = strings.Join(strings.Fields(w), " ")
	for _, ok := range p.Ans.Words {
		if w == ok || w == ok+"s" {
			return correctRes
		}
	}
	for _, other := range p.Ans.KnownWords {
		if w == other || w == other+"s" {
			return incorrectRes
		}
	}
	return retry("Type one of: " + strings.Join(p.Ans.Vocabulary, ", ") + ".")
}

// wordAnswer finishes a problem answered with a word. accepted are the
// spellings that count as right; wrong are the other words a student might
// type (graded as incorrect rather than unreadable). vocabulary is the list
// shown when the input isn't one of them.
func wordAnswer(p Problem, display string, accepted, wrong, vocabulary []string) Problem {
	p.Kind = KindWord
	p.Ans = Answer{Words: accepted, KnownWords: wrong, Vocabulary: vocabulary}
	p.Canonical, p.Display = accepted[0], display
	if p.Hint == "" {
		p.Hint = "Type one of: " + strings.Join(vocabulary, ", ") + "."
	}
	return p
}

// Guessable reports whether a problem's answer could be hit by luck often
// enough that the assessment should ask a second one before giving credit:
// a word from a short list.
func (p Problem) Guessable() bool { return p.Kind == KindWord }

var rootOfWholeNumber = regexp.MustCompile(`sqrt\s*\(?\s*(\d+)`)

const unsimplifiedRootMessage = "That's equivalent, but the square root isn't simplified: take out any perfect-square factor."

// hasUnsimplifiedRoot reports whether a typed answer has a square root of a
// whole number with a perfect-square factor, like sqrt(18) = 3·sqrt(2), or a
// root that is itself whole, like sqrt(16).
func hasUnsimplifiedRoot(input string) bool {
	for _, mm := range rootOfWholeNumber.FindAllStringSubmatch(mathexpr.NormalizeInput(input), -1) {
		n := 0
		for _, c := range mm[1] {
			n = n*10 + int(c-'0')
			if n > 1e9 {
				return false
			}
		}
		for k := 2; k*k <= n; k++ {
			if n%(k*k) == 0 {
				return true
			}
		}
	}
	return false
}
