package catalog

import "sort"

// Course is a college math class a student might place into. Its Topics are
// what that class covers, in curriculum order; the dashboard's class filter
// shows just these. A topic can belong to more than one class (Precalculus
// covers most of College Algebra and Trigonometry).
type Course struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	About  string   `json:"about"`
	Topics []string `json:"topics"`
}

// beginningAlgebra .. trigonometry are the topic lists the courses share.
var (
	beginningAlgebra = []string{
		"int_ops", "order_ops", "frac_simplify", "frac_addsub", "frac_muldiv", "percent",
		"exp_rules", "sci_notation", "lin_eq_1", "lin_eq_multi", "lin_eq_frac", "lin_ineq",
		"literal_eq", "word_lin", "slope_points", "slope_graph", "poly_addsub", "poly_mult",
	}
	intermediateAlgebra = []string{
		"neg_exp", "sqrt_simplify", "rational_exp", "rad_eq", "abs_eq", "line_eq", "parallel_perp",
		"systems", "gcf_factor", "factor_trinomial", "factor_ax2", "special_factor",
		"rat_simplify", "rat_addsub", "quad_factor_solve", "quad_formula", "func_eval",
	}
	collegeAlgebra = []string{
		"vertex", "discriminant", "quad_ineq", "func_compose", "domain", "inverse", "transform",
		"piecewise", "poly_graph", "rational_graph", "rational_ineq",
		"exp_growth", "log_eval", "log_solve", "exp_eq",
		"arith_seq", "geom_seq", "circle_eq", "conics",
	}
	trigonometry = []string{
		"deg_rad", "right_tri", "unit_circle", "trig_identity", "law_sines", "law_cosines",
		"trig_graph", "inverse_trig", "trig_eq",
	}
)

// Courses lists the classes from first to last in the usual sequence.
var Courses = []Course{
	{"beg_alg", "Beginning Algebra", "Arithmetic with signed numbers and fractions, linear equations, and the start of polynomials.", beginningAlgebra},
	{"int_alg", "Intermediate Algebra", "Radicals, factoring, rational expressions, lines and systems, and solving quadratics.", intermediateAlgebra},
	{"col_alg", "College Algebra", "Functions and their graphs, polynomial and rational functions, exponentials and logarithms, sequences, and conics.", collegeAlgebra},
	{"trig", "Trigonometry", "Angles, the unit circle, triangles, trig graphs, and trig equations.", trigonometry},
	{"precalc", "Precalculus", "College Algebra and Trigonometry together.", append(append([]string{}, collegeAlgebra...), trigonometry...)},
	{"calc1", "Calculus I", "Calculus doesn't reteach these: they are the algebra and trig skills calculus problems lean on the most. Calculus itself (limits, derivatives, integrals) isn't covered here.", []string{
		"factor_trinomial", "factor_ax2", "rat_simplify", "rat_addsub", "rational_exp", "line_eq", "quad_ineq",
		"func_compose", "domain", "inverse", "transform", "piecewise", "poly_graph", "rational_graph",
		"exp_eq", "log_solve", "unit_circle", "trig_identity", "trig_graph", "trig_eq",
	}},
}

// init puts each course's topics in curriculum order. It runs after
// catalog.go's init (files initialise in name order), so TopicIndex is ready.
func init() {
	for _, c := range Courses {
		sort.SliceStable(c.Topics, func(i, j int) bool { return TopicIndex[c.Topics[i]] < TopicIndex[c.Topics[j]] })
	}
}
