package catalog

import (
	"math"
	"strings"
	"testing"

	"github.com/BosBJJ/infinitutor/internal/problems"
)

// Every generator, for many seeds, must produce a well-formed problem whose
// own canonical answer is graded correct.
func TestGeneratorsAcceptCanonicalAnswers(t *testing.T) {
	for _, topic := range Topics {
		for seed := uint64(0); seed < 400; seed++ {
			p := func() (p problems.Problem) {
				defer func() {
					if r := recover(); r != nil {
						t.Fatalf("%s seed %d panicked: %v", topic.ID, seed, r)
					}
				}()
				return GenerateProblem(topic.ID, seed)
			}()
			if p.Prompt == "" || p.Display == "" || len(p.Steps) == 0 || p.Kind == "" {
				t.Fatalf("%s seed %d: incomplete problem %+v", topic.ID, seed, p)
			}
			for _, s := range append([]string{p.Prompt, p.Display}, p.Steps...) {
				if strings.Contains(s, "NaN") || strings.Contains(s, "Inf") || strings.Contains(s, "%!") {
					t.Fatalf("%s seed %d: bad text %q", topic.ID, seed, s)
				}
			}
			if p.Kind == problems.KindNumber && (math.IsNaN(p.Ans.Value) || math.IsInf(p.Ans.Value, 0)) {
				t.Fatalf("%s seed %d: bad value", topic.ID, seed)
			}
			if res := problems.Check(p, p.Canonical); res.Status != "correct" {
				t.Fatalf("%s seed %d: canonical %q graded %s (%s)\nprompt: %s", topic.ID, seed, p.Canonical, res.Status, res.Message, p.Prompt)
			}
		}
	}
}

func TestWrongAnswersRejected(t *testing.T) {
	for _, topic := range Topics {
		p := GenerateProblem(topic.ID, 7)
		wrong := map[problems.AnswerKind]string{problems.KindNumber: "123456", problems.KindExpr: "x+987", problems.KindList: "1000, 2000",
			problems.KindPoint: "(100, 200)", problems.KindIneq: "x < 999", problems.KindSet: "x > 99999",
			problems.KindEquation: "y = 987x + 654"}[p.Kind]
		if p.Kind == problems.KindWord {
			wrong = p.Ans.KnownWords[0]
		}
		if wrong == "" {
			t.Errorf("%s: no wrong answer to try for kind %s", topic.ID, p.Kind)
			continue
		}
		if res := problems.Check(p, wrong); res.Status == "correct" {
			t.Errorf("%s: wrong answer %q accepted", topic.ID, wrong)
		}
	}
}

func TestCoursesCoverEveryTopic(t *testing.T) {
	inSomeCourse := map[string]bool{}
	for _, c := range Courses {
		seen := map[string]bool{}
		for _, id := range c.Topics {
			if TopicByID[id] == nil {
				t.Errorf("course %s lists unknown topic %q", c.ID, id)
			}
			if seen[id] {
				t.Errorf("course %s lists %q twice", c.ID, id)
			}
			seen[id], inSomeCourse[id] = true, true
		}
	}
	for _, topic := range Topics {
		if !inSomeCourse[topic.ID] {
			t.Errorf("topic %s is in no course", topic.ID)
		}
	}
}
