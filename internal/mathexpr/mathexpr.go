// Package mathexpr is a small math expression parser and evaluator used to
// check free-response answers and to preview them as formatted math. It
// supports numbers, single-letter variables, + - * / ^, implicit multiplication
// (2x, x(x+1)), parentheses, |abs| bars, the constants pi and e, and the
// functions sqrt, cbrt, abs, ln, log, log_b, sin, cos, tan.
package mathexpr

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"

	"github.com/BosBJJ/infinitutor/internal/mathfmt"
)

type nodeKind int

const (
	nNum nodeKind = iota
	nVar
	nNeg
	nAdd
	nSub
	nMul
	nDiv
	nPow
	nFunc
)

// Node is an expression tree node.
type Node struct {
	Kind nodeKind
	Val  float64 // nNum
	Text string  // original text of a number
	Name string  // variable or function name
	Base float64 // log base for log_b (0 = default)
	L, R *Node   // children (nFunc uses L as its argument)
}

type tokKind int

const (
	tNum tokKind = iota
	tIdent
	tFunc
	tOp
	tLParen
	tRParen
	tBar
	tUnderscore
	tEOF
)

type token struct {
	kind tokKind
	text string
	val  float64
}

var funcNames = []string{"sqrt", "cbrt", "abs", "ln", "log", "sin", "cos", "tan"}

// replacer turns typed or pasted symbols (−, ×, ÷, π, √, ², …) into ASCII the parser reads.
var replacer = strings.NewReplacer(
	"−", "-", "–", "-", "—", "-",
	"×", "*", "·", "*", "⋅", "*", "∙", "*",
	"÷", "/", "π", "pi", "√", "sqrt", "∛", "cbrt",
	"²", "^2", "³", "^3", "**", "^",
	"[", "(", "]", ")", "{", "(", "}", ")",
)

// NormalizeInput applies replacer and trims space.
func NormalizeInput(s string) string {
	return strings.TrimSpace(replacer.Replace(s))
}

func tokenize(s string) ([]token, error) {
	var toks []token
	rs := []rune(s)
	i := 0
	for i < len(rs) {
		c := rs[i]
		switch {
		case unicode.IsSpace(c):
			i++
		case unicode.IsDigit(c) || c == '.':
			j := i
			dot := false
			for j < len(rs) && (unicode.IsDigit(rs[j]) || (rs[j] == '.' && !dot)) {
				if rs[j] == '.' {
					dot = true
				}
				j++
			}
			txt := string(rs[i:j])
			if txt == "." {
				return nil, errors.New("a lone decimal point")
			}
			v, err := strconv.ParseFloat(txt, 64)
			if err != nil {
				return nil, fmt.Errorf("could not read the number %q", txt)
			}
			toks = append(toks, token{kind: tNum, text: txt, val: v})
			i = j
		case unicode.IsLetter(c):
			j := i
			for j < len(rs) && unicode.IsLetter(rs[j]) {
				j++
			}
			word := string(rs[i:j])
			for word != "" {
				matched := false
				low := strings.ToLower(word)
				for _, f := range funcNames {
					if strings.HasPrefix(low, f) {
						toks = append(toks, token{kind: tFunc, text: f})
						word = word[len(f):]
						matched = true
						break
					}
				}
				if matched {
					continue
				}
				if strings.HasPrefix(low, "pi") {
					toks = append(toks, token{kind: tIdent, text: "pi"})
					word = word[2:]
					continue
				}
				r0 := []rune(word)[0]
				toks = append(toks, token{kind: tIdent, text: string(r0)})
				word = word[len(string(r0)):]
			}
			i = j
		case c == '(':
			toks = append(toks, token{kind: tLParen, text: "("})
			i++
		case c == ')':
			toks = append(toks, token{kind: tRParen, text: ")"})
			i++
		case c == '|':
			toks = append(toks, token{kind: tBar, text: "|"})
			i++
		case c == '_':
			toks = append(toks, token{kind: tUnderscore, text: "_"})
			i++
		case strings.ContainsRune("+-*/^", c):
			toks = append(toks, token{kind: tOp, text: string(c)})
			i++
		default:
			return nil, fmt.Errorf("unexpected character %q", string(c))
		}
	}
	toks = append(toks, token{kind: tEOF})
	return toks, nil
}

type parser struct {
	toks []token
	pos  int
	bars int
}

func (p *parser) peek() token { return p.toks[p.pos] }
func (p *parser) next() token { t := p.toks[p.pos]; p.pos++; return t }

func (p *parser) isOp(s string) bool {
	t := p.peek()
	return t.kind == tOp && t.text == s
}

// Parse parses a math expression.
func Parse(s string) (*Node, error) {
	s = NormalizeInput(s)
	if s == "" {
		return nil, errors.New("empty answer")
	}
	toks, err := tokenize(s)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks}
	n, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if p.peek().kind != tEOF {
		return nil, fmt.Errorf("unexpected %q", p.peek().text)
	}
	return n, nil
}

func (p *parser) parseExpr() (*Node, error) {
	left, err := p.parseTerm()
	if err != nil {
		return nil, err
	}
	for p.isOp("+") || p.isOp("-") {
		op := p.next().text
		right, err := p.parseTerm()
		if err != nil {
			return nil, err
		}
		k := nAdd
		if op == "-" {
			k = nSub
		}
		left = &Node{Kind: k, L: left, R: right}
	}
	return left, nil
}

func startsPrimary(t token) bool {
	return t.kind == tNum || t.kind == tIdent || t.kind == tFunc || t.kind == tLParen
}

func (p *parser) parseTerm() (*Node, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	for {
		if p.isOp("*") || p.isOp("/") {
			op := p.next().text
			right, err := p.parseUnary()
			if err != nil {
				return nil, err
			}
			k := nMul
			if op == "/" {
				k = nDiv
			}
			left = &Node{Kind: k, L: left, R: right}
			continue
		}
		if startsPrimary(p.peek()) {
			// implicit multiplication; two bare numbers in a row is a typo
			if p.peek().kind == tNum && p.pos > 0 && p.toks[p.pos-1].kind == tNum {
				return nil, errors.New("two numbers next to each other — add an operator")
			}
			right, err := p.parsePower()
			if err != nil {
				return nil, err
			}
			left = &Node{Kind: nMul, L: left, R: right}
			continue
		}
		return left, nil
	}
}

func (p *parser) parseUnary() (*Node, error) {
	if p.isOp("-") {
		p.next()
		c, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return &Node{Kind: nNeg, L: c}, nil
	}
	if p.isOp("+") {
		p.next()
		return p.parseUnary()
	}
	return p.parsePower()
}

func (p *parser) parsePower() (*Node, error) {
	base, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	if p.isOp("^") {
		p.next()
		exp, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return &Node{Kind: nPow, L: base, R: exp}, nil
	}
	return base, nil
}

func (p *parser) parsePrimary() (*Node, error) {
	t := p.next()
	switch t.kind {
	case tNum:
		return &Node{Kind: nNum, Val: t.val, Text: t.text}, nil
	case tIdent:
		return &Node{Kind: nVar, Name: t.text}, nil
	case tLParen:
		n, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if p.next().kind != tRParen {
			return nil, errors.New("missing closing parenthesis")
		}
		return n, nil
	case tBar:
		n, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if p.next().kind != tBar {
			return nil, errors.New("missing closing |")
		}
		return &Node{Kind: nFunc, Name: "abs", L: n}, nil
	case tFunc:
		fn := &Node{Kind: nFunc, Name: t.text}
		if t.text == "log" && p.peek().kind == tUnderscore {
			p.next()
			b := p.next()
			if b.kind != tNum {
				return nil, errors.New("log_ must be followed by a numeric base")
			}
			fn.Base = b.val
		}
		var arg *Node
		var err error
		if p.peek().kind == tLParen {
			p.next()
			arg, err = p.parseExpr()
			if err != nil {
				return nil, err
			}
			if p.next().kind != tRParen {
				return nil, errors.New("missing closing parenthesis")
			}
		} else {
			arg, err = p.parsePrimary()
			if err != nil {
				return nil, err
			}
		}
		fn.L = arg
		return fn, nil
	case tEOF:
		return nil, errors.New("the answer seems to end too early")
	default:
		return nil, fmt.Errorf("unexpected %q", t.text)
	}
}

// Eval evaluates the tree. Undefined results are NaN.
func (n *Node) Eval(env map[string]float64) float64 {
	switch n.Kind {
	case nNum:
		return n.Val
	case nVar:
		if v, ok := env[n.Name]; ok {
			return v
		}
		switch n.Name {
		case "pi":
			return math.Pi
		case "e":
			return math.E
		}
		return math.NaN()
	case nNeg:
		return -n.L.Eval(env)
	case nAdd:
		return n.L.Eval(env) + n.R.Eval(env)
	case nSub:
		return n.L.Eval(env) - n.R.Eval(env)
	case nMul:
		return n.L.Eval(env) * n.R.Eval(env)
	case nDiv:
		d := n.R.Eval(env)
		if math.Abs(d) < 1e-12 {
			return math.NaN()
		}
		return n.L.Eval(env) / d
	case nPow:
		return math.Pow(n.L.Eval(env), n.R.Eval(env))
	case nFunc:
		a := n.L.Eval(env)
		switch n.Name {
		case "sqrt":
			if a < 0 {
				return math.NaN()
			}
			return math.Sqrt(a)
		case "cbrt":
			return math.Cbrt(a)
		case "abs":
			return math.Abs(a)
		case "ln":
			if a <= 0 {
				return math.NaN()
			}
			return math.Log(a)
		case "log":
			if a <= 0 {
				return math.NaN()
			}
			if n.Base > 0 && n.Base != 1 {
				return math.Log(a) / math.Log(n.Base)
			}
			return math.Log10(a)
		case "sin":
			return math.Sin(a)
		case "cos":
			return math.Cos(a)
		case "tan":
			return math.Tan(a)
		}
	}
	return math.NaN()
}

// Vars returns the set of variable names used (constants pi/e excluded
// unless they are in allowed).
func (n *Node) Vars(allowed map[string]bool) map[string]bool {
	out := map[string]bool{}
	var walk func(*Node)
	walk = func(m *Node) {
		if m == nil {
			return
		}
		if m.Kind == nVar {
			if m.Name == "pi" || (m.Name == "e" && !allowed["e"]) {
				return
			}
			out[m.Name] = true
		}
		walk(m.L)
		walk(m.R)
	}
	walk(n)
	return out
}

// VarCount counts occurrences of variables (a rough "how simplified" measure).
func (n *Node) VarCount() int {
	if n == nil {
		return 0
	}
	c := 0
	if n.Kind == nVar && n.Name != "pi" && n.Name != "e" {
		c = 1
	}
	return c + n.L.VarCount() + n.R.VarCount()
}

func (n *Node) isConstant() bool { return n.VarCount() == 0 }

func stripNeg(n *Node) *Node {
	for n.Kind == nNeg {
		n = n.L
	}
	return n
}

func flattenMul(n *Node, out *[]*Node) {
	n = stripNeg(n)
	if n.Kind == nMul {
		flattenMul(n.L, out)
		flattenMul(n.R, out)
		return
	}
	*out = append(*out, n)
}

// FactorCount counts the factors of a product: one for a constant factor
// other than ±1, plus each non-constant factor (powers count with multiplicity).
func (n *Node) FactorCount() int {
	var fs []*Node
	flattenMul(n, &fs)
	cnt := 0
	constProd := 1.0
	for _, f := range fs {
		if f.isConstant() {
			constProd *= f.Eval(nil)
			continue
		}
		if f.Kind == nPow && f.R.isConstant() {
			e := f.R.Eval(nil)
			if e >= 1 && e == math.Trunc(e) && !stripNeg(f.L).isConstant() {
				inner := stripNeg(f.L)
				if inner.Kind == nVar || inner.Kind == nAdd || inner.Kind == nSub {
					cnt += int(e)
					continue
				}
			}
		}
		cnt++
	}
	if math.Abs(math.Abs(constProd)-1) > 1e-9 {
		cnt++
	}
	return cnt
}

// IsExpanded reports whether no sum is multiplied or raised to a power.
func (n *Node) IsExpanded() bool {
	if n == nil {
		return true
	}
	isSum := func(m *Node) bool {
		m = stripNeg(m)
		return (m.Kind == nAdd || m.Kind == nSub) && !m.isConstant()
	}
	switch n.Kind {
	case nMul:
		if isSum(n.L) || isSum(n.R) {
			return false
		}
	case nPow:
		if isSum(n.L) {
			return false
		}
	}
	return n.L.IsExpanded() && n.R.IsExpanded()
}

// IsSingleFraction reports whether the top-level operation is a division.
func (n *Node) IsSingleFraction() bool {
	return stripNeg(n).Kind == nDiv
}

// ---------- HTML rendering (used for the live answer preview) ----------

func fmtNumber(v float64) string {
	if v == math.Trunc(v) && math.Abs(v) < 1e15 {
		return strconv.FormatInt(int64(v), 10)
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func isAtom(n *Node) bool {
	return n.Kind == nNum || n.Kind == nVar || n.Kind == nFunc
}

// HTML renders the expression as formatted math.
func (n *Node) HTML() string {
	switch n.Kind {
	case nNum:
		if n.Text != "" {
			return n.Text
		}
		return fmtNumber(n.Val)
	case nVar:
		if n.Name == "pi" {
			return "π"
		}
		return "<i>" + n.Name + "</i>"
	case nNeg:
		c := n.L.HTML()
		if k := n.L.Kind; k == nAdd || k == nSub || k == nNeg {
			c = "(" + c + ")"
		}
		return "−" + c
	case nAdd:
		r := n.R.HTML()
		if n.R.Kind == nNeg {
			r = "(" + r + ")"
		}
		return n.L.HTML() + " + " + r
	case nSub:
		r := n.R.HTML()
		if k := n.R.Kind; k == nAdd || k == nSub || k == nNeg {
			r = "(" + r + ")"
		}
		return n.L.HTML() + " − " + r
	case nMul:
		wrap := func(m *Node) string {
			s := m.HTML()
			if k := m.Kind; k == nAdd || k == nSub || k == nNeg {
				s = "(" + s + ")"
			}
			return s
		}
		l, r := wrap(n.L), wrap(n.R)
		rk := stripNeg(n.R).Kind
		if n.R.Kind == nNum || (rk == nPow && stripNeg(n.R).L.Kind == nNum) || n.R.Kind == nNeg {
			return l + "·" + r
		}
		return l + r
	case nDiv:
		return mathfmt.StackedFractionHTML(n.L.HTML(), n.R.HTML())
	case nPow:
		b := n.L.HTML()
		if !isAtom(n.L) || n.L.Kind == nFunc && n.L.Name != "sqrt" {
			b = "(" + b + ")"
		}
		return b + "<sup>" + n.R.HTML() + "</sup>"
	case nFunc:
		a := n.L.HTML()
		switch n.Name {
		case "sqrt":
			return mathfmt.SqrtHTML(a)
		case "cbrt":
			return "∛(" + a + ")"
		case "abs":
			return "|" + a + "|"
		case "log":
			if n.Base > 0 {
				return "log<sub>" + fmtNumber(n.Base) + "</sub>(" + a + ")"
			}
		}
		return n.Name + "(" + a + ")"
	}
	return ""
}
