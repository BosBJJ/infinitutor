// Package catalog lists the areas and topics, and the prerequisite graph that
// the adaptive assessment uses to infer what a student knows.
package catalog

import (
	"hash/fnv"
	"math/rand/v2"
	"sort"

	"github.com/BosBJJ/infinitutor/internal/problems"
)

// Area is a group of related topics, such as Quadratics, with its chart color.
type Area struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

// Topic is one skill: its prerequisites and the generator that makes its problems.
type Topic struct {
	ID       string                            `json:"id"`
	Name     string                            `json:"name"`
	Area     string                            `json:"area"`
	Prereqs  []string                          `json:"prereqs"`
	Generate func(*rand.Rand) problems.Problem `json:"-"`
}

// Areas lists the subject areas in curriculum order.
var Areas = []Area{
	{"arith", "Arithmetic & Fractions", "#4e79a7"},
	{"exp", "Exponents & Radicals", "#f28e2b"},
	{"eq", "Equations & Inequalities", "#e15759"},
	{"lines", "Lines & Systems", "#76b7b2"},
	{"poly", "Polynomials & Rational Expressions", "#59a14f"},
	{"quad", "Quadratics", "#edc948"},
	{"func", "Functions", "#b07aa1"},
	{"explog", "Exponentials & Logarithms", "#ff9da7"},
	{"trig", "Trigonometry", "#9c755f"},
	{"ratfn", "Polynomial & Rational Functions", "#86bcb6"},
	{"trigfn", "Trig Graphs & Equations", "#d37295"},
	{"seq", "Sequences", "#8cd17d"},
	{"conics", "Conic Sections", "#b6992d"},
}

// Topics lists every topic in curriculum order; a topic's prerequisites come before it.
var Topics = []*Topic{
	// Arithmetic & Fractions
	{"int_ops", "Operations with integers", "arith", nil, problems.GenIntOps},
	{"order_ops", "Order of operations", "arith", []string{"int_ops"}, problems.GenOrderOps},
	{"frac_simplify", "Simplifying fractions", "arith", nil, problems.GenFracSimplify},
	{"frac_addsub", "Adding and subtracting fractions", "arith", []string{"frac_simplify"}, problems.GenFracAddSub},
	{"frac_muldiv", "Multiplying and dividing fractions", "arith", []string{"frac_simplify"}, problems.GenFracMulDiv},
	{"percent", "Percents", "arith", []string{"frac_muldiv"}, problems.GenPercent},
	// Exponents & Radicals
	{"exp_rules", "Rules of exponents", "exp", []string{"order_ops"}, problems.GenExpRules},
	{"neg_exp", "Zero and negative exponents", "exp", []string{"exp_rules", "frac_muldiv"}, problems.GenNegExp},
	{"sci_notation", "Scientific notation", "exp", []string{"exp_rules"}, problems.GenSciNotation},
	{"sqrt_simplify", "Simplifying square roots", "exp", []string{"exp_rules"}, problems.GenSqrtSimplify},
	{"rational_exp", "Rational exponents", "exp", []string{"neg_exp", "sqrt_simplify"}, problems.GenRationalExp},
	{"rad_eq", "Radical equations", "exp", []string{"sqrt_simplify", "lin_eq_1"}, problems.GenRadEq},
	// Equations & Inequalities
	{"lin_eq_1", "Two-step linear equations", "eq", []string{"int_ops"}, problems.GenLinEq1},
	{"lin_eq_multi", "Multi-step linear equations", "eq", []string{"lin_eq_1", "order_ops"}, problems.GenLinEqMulti},
	{"lin_eq_frac", "Linear equations with fractions", "eq", []string{"lin_eq_multi", "frac_addsub"}, problems.GenLinEqFrac},
	{"lin_ineq", "Linear inequalities", "eq", []string{"lin_eq_multi"}, problems.GenLinIneq},
	{"abs_eq", "Absolute value equations", "eq", []string{"lin_eq_1"}, problems.GenAbsEq},
	{"literal_eq", "Solving formulas for a variable", "eq", []string{"lin_eq_multi"}, problems.GenLiteralEq},
	{"word_lin", "Linear word problems", "eq", []string{"lin_eq_1"}, problems.GenWordLin},
	// Lines & Systems
	{"slope_points", "Slope from two points", "lines", []string{"frac_simplify", "int_ops"}, problems.GenSlopePoints},
	{"slope_graph", "Slope from a graph", "lines", []string{"slope_points"}, problems.GenSlopeGraph},
	{"line_eq", "Equation of a line", "lines", []string{"slope_points", "lin_eq_1"}, problems.GenLineEq},
	{"parallel_perp", "Parallel and perpendicular lines", "lines", []string{"line_eq"}, problems.GenParallelPerp},
	{"systems", "Systems of linear equations", "lines", []string{"lin_eq_multi"}, problems.GenSystems},
	// Polynomials & Rational Expressions
	{"poly_addsub", "Adding and subtracting polynomials", "poly", []string{"exp_rules"}, problems.GenPolyAddSub},
	{"poly_mult", "Multiplying polynomials", "poly", []string{"poly_addsub"}, problems.GenPolyMult},
	{"gcf_factor", "Factoring out the GCF", "poly", []string{"poly_mult"}, problems.GenGCF},
	{"factor_trinomial", "Factoring x² + bx + c", "poly", []string{"poly_mult"}, problems.GenFactorTrinomial},
	{"factor_ax2", "Factoring ax² + bx + c", "poly", []string{"factor_trinomial", "gcf_factor"}, problems.GenFactorAx2},
	{"special_factor", "Special factoring patterns", "poly", []string{"factor_trinomial"}, problems.GenSpecialFactor},
	{"rat_simplify", "Simplifying rational expressions", "poly", []string{"factor_trinomial", "frac_simplify"}, problems.GenRatSimplify},
	{"rat_addsub", "Adding rational expressions", "poly", []string{"rat_simplify", "frac_addsub"}, problems.GenRatAddSub},
	// Quadratics
	{"quad_factor_solve", "Solving quadratics by factoring", "quad", []string{"factor_trinomial", "lin_eq_1"}, problems.GenQuadFactorSolve},
	{"quad_formula", "The quadratic formula", "quad", []string{"quad_factor_solve", "sqrt_simplify"}, problems.GenQuadFormula},
	{"vertex", "Vertex of a parabola", "quad", []string{"quad_factor_solve", "func_eval"}, problems.GenVertex},
	{"discriminant", "The discriminant", "quad", []string{"quad_formula"}, problems.GenDiscriminant},
	{"quad_ineq", "Quadratic inequalities", "quad", []string{"quad_factor_solve", "lin_ineq"}, problems.GenQuadIneq},
	// Functions
	{"func_eval", "Evaluating functions", "func", []string{"order_ops"}, problems.GenFuncEval},
	{"func_compose", "Composition of functions", "func", []string{"func_eval", "poly_mult"}, problems.GenFuncCompose},
	{"domain", "Domain of a function", "func", []string{"func_eval", "lin_ineq"}, problems.GenDomain},
	{"inverse", "Inverse functions", "func", []string{"func_eval", "literal_eq"}, problems.GenInverse},
	{"transform", "Graph transformations", "func", []string{"vertex"}, problems.GenTransform},
	{"piecewise", "Piecewise functions", "func", []string{"func_eval", "lin_ineq"}, problems.GenPiecewise},
	// Exponentials & Logarithms
	{"exp_growth", "Exponential growth and decay", "explog", []string{"percent", "func_eval"}, problems.GenExpGrowth},
	{"log_eval", "Evaluating logarithms", "explog", []string{"neg_exp"}, problems.GenLogEval},
	{"log_solve", "Logarithmic equations", "explog", []string{"log_eval", "lin_eq_1"}, problems.GenLogSolve},
	{"exp_eq", "Exponential equations", "explog", []string{"log_eval", "lin_eq_multi"}, problems.GenExpEq},
	// Trigonometry
	{"deg_rad", "Degrees and radians", "trig", []string{"frac_muldiv"}, problems.GenDegRad},
	{"right_tri", "Right triangle trigonometry", "trig", []string{"order_ops", "sqrt_simplify"}, problems.GenRightTri},
	{"unit_circle", "Unit circle values", "trig", []string{"deg_rad", "right_tri"}, problems.GenUnitCircle},
	{"trig_identity", "Pythagorean identity", "trig", []string{"unit_circle"}, problems.GenTrigIdentity},
	{"law_sines", "Law of sines", "trig", []string{"right_tri"}, problems.GenLawSines},
	{"law_cosines", "Law of cosines", "trig", []string{"right_tri"}, problems.GenLawCosines},
	// Polynomial & Rational Functions
	{"poly_graph", "Graphs of polynomials", "ratfn", []string{"quad_factor_solve", "func_eval"}, problems.GenPolyGraph},
	{"rational_graph", "Graphs of rational functions", "ratfn", []string{"rat_simplify", "domain"}, problems.GenRationalGraph},
	{"rational_ineq", "Rational inequalities", "ratfn", []string{"quad_ineq", "rat_simplify"}, problems.GenRationalIneq},
	// Trig Graphs & Equations
	{"trig_graph", "Graphs of sine and cosine", "trigfn", []string{"unit_circle", "transform"}, problems.GenTrigGraph},
	{"inverse_trig", "Inverse trig functions", "trigfn", []string{"unit_circle", "inverse"}, problems.GenInverseTrig},
	{"trig_eq", "Solving trig equations", "trigfn", []string{"inverse_trig", "lin_eq_1"}, problems.GenTrigEq},
	// Sequences
	{"arith_seq", "Arithmetic sequences", "seq", []string{"lin_eq_1"}, problems.GenArithSeq},
	{"geom_seq", "Geometric sequences", "seq", []string{"arith_seq", "exp_rules"}, problems.GenGeomSeq},
	// Conic Sections
	{"circle_eq", "Equations of circles", "conics", []string{"special_factor", "sqrt_simplify"}, problems.GenCircleEq},
	{"conics", "Identifying conic sections", "conics", []string{"circle_eq", "vertex"}, problems.GenConics},
}

var (
	TopicByID   = map[string]*Topic{}
	AreaByID    = map[string]Area{}
	TopicDepth  = map[string]int{}      // length of the longest prerequisite chain below a topic
	TopicIndex  = map[string]int{}      // position in the catalog (curriculum order)
	Ancestors   = map[string][]string{} // all transitive prerequisites
	Descendants = map[string][]string{} // all topics that transitively require it
)

func init() {
	for _, a := range Areas {
		AreaByID[a.ID] = a
	}
	for _, t := range Topics {
		TopicByID[t.ID] = t
	}
	for _, t := range Topics {
		for _, p := range t.Prereqs {
			if TopicByID[p] == nil {
				panic("unknown prerequisite " + p + " for " + t.ID)
			}
		}
	}
	for _, t := range Topics {
		seen := map[string]bool{}
		var walk func(id string)
		walk = func(id string) {
			for _, p := range TopicByID[id].Prereqs {
				if p == t.ID {
					panic("prerequisite cycle at " + t.ID)
				}
				if !seen[p] {
					seen[p] = true
					walk(p)
				}
			}
		}
		walk(t.ID)
		for id := range seen {
			Ancestors[t.ID] = append(Ancestors[t.ID], id)
			Descendants[id] = append(Descendants[id], t.ID)
		}
	}
	var depthOf func(id string) int
	depthOf = func(id string) int {
		if d, ok := TopicDepth[id]; ok {
			return d
		}
		d := 0
		for _, p := range TopicByID[id].Prereqs {
			d = max(d, depthOf(p)+1)
		}
		TopicDepth[id] = d
		return d
	}
	for i, t := range Topics {
		TopicIndex[t.ID] = i
		depthOf(t.ID)
	}
	for _, m := range []map[string][]string{Ancestors, Descendants} {
		for k := range m {
			sort.Strings(m[k])
		}
	}
}

// GenerateProblem deterministically builds a problem from a topic and seed,
// so the server only needs to remember (topic, seed) for a pending question.
func GenerateProblem(topicID string, seed uint64) problems.Problem {
	h := fnv.New64a()
	h.Write([]byte(topicID))
	r := rand.New(rand.NewPCG(seed, h.Sum64()))
	return TopicByID[topicID].Generate(r)
}
