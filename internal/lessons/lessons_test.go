package lessons

import (
	"strings"
	"testing"

	"github.com/BosBJJ/infinitutor/internal/catalog"
	"github.com/BosBJJ/infinitutor/internal/glossary"
)

func TestEveryTopicHasALesson(t *testing.T) {
	for _, topic := range catalog.Topics {
		l, ok := ByTopic[topic.ID]
		if !ok || l.Idea == "" || len(l.Method) == 0 {
			t.Errorf("%s: missing lesson idea or method", topic.ID)
		}
		if l.Why == "" {
			t.Errorf("%s: lesson has no \"why it works\" explanation", topic.ID)
		}
		if len(l.Words) == 0 {
			t.Errorf("%s: lesson has no words to know", topic.ID)
		}
		for _, k := range l.Words {
			if _, ok := glossary.Entries[k]; !ok {
				t.Errorf("%s: unknown glossary word %q", topic.ID, k)
			}
		}
		lv := ViewFor(topic.ID, 1)
		if lv == nil || lv.Example == nil || len(lv.Example.Steps) == 0 || lv.Example.Answer == "" {
			t.Errorf("%s: lesson has no worked example", topic.ID)
		}
	}
	for id := range ByTopic {
		if catalog.TopicByID[id] == nil {
			t.Errorf("lesson for unknown topic %s", id)
		}
	}
}

// topicsWithFigures are the topics whose idea is a picture: a graph, a number
// line, a shape, an angle or a model. Their lessons must show one.
var topicsWithFigures = []string{
	"int_ops", "frac_simplify", "frac_addsub", "frac_muldiv", "percent", "sqrt_simplify", "lin_ineq", "abs_eq",
	"slope_points", "slope_graph", "line_eq", "parallel_perp", "systems", "poly_mult", "factor_trinomial", "factor_ax2",
	"quad_factor_solve", "quad_formula", "vertex", "discriminant",
	"func_eval", "func_compose", "domain", "inverse", "transform", "exp_growth", "log_eval", "exp_eq",
	"deg_rad", "right_tri", "unit_circle", "trig_identity",
	"quad_ineq", "piecewise", "poly_graph", "rational_graph", "rational_ineq",
	"trig_graph", "inverse_trig", "trig_eq", "law_sines", "law_cosines",
	"arith_seq", "geom_seq", "circle_eq", "conics",
}

func TestPictureTopicsHaveLessonFigures(t *testing.T) {
	for _, id := range topicsWithFigures {
		lesson, ok := ByTopic[id]
		if !ok {
			t.Errorf("%s: no lesson", id)
			continue
		}
		if len(lesson.Figures) == 0 {
			t.Errorf("%s: lesson has no figure", id)
		}
		for i, fig := range lesson.Figures {
			isFigureOrRow := strings.HasPrefix(fig, `<figure class="fig">`) || strings.HasPrefix(fig, `<div class="fig-row"><figure class="fig">`)
			if !isFigureOrRow || !strings.Contains(fig, "<svg") || strings.Count(fig, "<svg") != strings.Count(fig, "</svg>") {
				t.Errorf("%s: figure %d is not a complete SVG figure", id, i)
			}
			if strings.Contains(fig, "NaN") || strings.Contains(fig, "Inf") || strings.Contains(fig, "%!") {
				t.Errorf("%s: figure %d has a bad number", id, i)
			}
		}
	}
}

func TestSearchTextAliases(t *testing.T) {
	if s := SearchText("sqrt_simplify"); !strings.Contains(s, "square root") || !strings.Contains(s, "sqrt") {
		t.Errorf("sqrt_simplify search text should mention square root and sqrt: %q", s)
	}
	if s := SearchText("exp_rules"); strings.Contains(s, "sqrt") || strings.Contains(s, "square root") {
		t.Errorf("exp_rules shouldn't match square-root searches: %q", s)
	}
	for _, topic := range catalog.Topics {
		if SearchText(topic.ID) == "" {
			t.Errorf("%s has no search text", topic.ID)
		}
	}
}
