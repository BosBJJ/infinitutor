package engine

// Learning and review practice: choosing a topic, grading answers, and mastery.

import (
	"errors"
	"math/rand/v2"
	"sort"
	"time"

	"github.com/BosBJJ/infinitutor/internal/catalog"
	"github.com/BosBJJ/infinitutor/internal/problems"
	"github.com/BosBJJ/infinitutor/internal/store"
)

// StreakToMaster is how many correct answers in a row master a topic.
const StreakToMaster = 3

// isReady reports whether a topic is unlocked and not yet mastered.
func isReady(u *store.User, id string) bool {
	if u.Topic(id).Mastered {
		return false
	}
	for _, p := range catalog.TopicByID[id].Prereqs {
		if !u.Topic(p).Mastered {
			return false
		}
	}
	return true
}

// readyTopics returns the topics the student can learn now, in learning-path
// order: fundamentals first (shortest prerequisite chain), then curriculum
// order. The first entry is the recommended next topic.
func readyTopics(u *store.User) []string {
	var out []string
	for _, t := range catalog.Topics {
		if isReady(u, t.ID) {
			out = append(out, t.ID)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if catalog.TopicDepth[a] != catalog.TopicDepth[b] {
			return catalog.TopicDepth[a] < catalog.TopicDepth[b]
		}
		return catalog.TopicIndex[a] < catalog.TopicIndex[b]
	})
	return out
}

// MasteredTopics lists the mastered topics in curriculum order.
func MasteredTopics(u *store.User) []string {
	var out []string
	for _, t := range catalog.Topics {
		if u.Topic(t.ID).Mastered {
			out = append(out, t.ID)
		}
	}
	return out
}

var errNotReady = errors.New("that topic isn't available in this mode")
var errLocked = errors.New("That topic is still locked. Master the topics it builds on first, and it will open up.")

// IssuePractice chooses a topic (if none given) and stores a pending problem.
func IssuePractice(u *store.User, mode, topic string) (*store.PendingProblem, error) {
	switch mode {
	case "learn":
		if topic == "" {
			ready := readyTopics(u)
			if len(ready) == 0 {
				return nil, errors.New("no topics are ready to learn — you've mastered everything available")
			}
			topic = ready[0]
		}
		// Mastered topics stay open for a refresher; only locked ones are refused.
		if catalog.TopicByID[topic] == nil {
			return nil, errNotReady
		}
		if !isReady(u, topic) && !u.Topic(topic).Mastered {
			return nil, errLocked
		}
	case "review":
		if topic == "" {
			ms := MasteredTopics(u)
			if len(ms) == 0 {
				return nil, errors.New("you haven't mastered any topics to review yet")
			}
			// least recently practiced first, with a little randomness
			sort.SliceStable(ms, func(i, j int) bool {
				return u.Topic(ms[i]).LastPracticed.Before(u.Topic(ms[j]).LastPracticed)
			})
			n := min(4, len(ms))
			topic = ms[rand.IntN(n)]
		}
		if catalog.TopicByID[topic] == nil || !u.Topic(topic).Mastered {
			return nil, errNotReady
		}
	default:
		return nil, errors.New("unknown mode")
	}
	u.Pending = &store.PendingProblem{Topic: topic, Seed: rand.Uint64(), Mode: mode, Issued: time.Now()}
	return u.Pending, nil
}

// PracticeOutcome is the result of answering a practice problem.
type PracticeOutcome struct {
	Result       problems.CheckResult `json:"result"`
	Streak       int                  `json:"streak"`
	Mastered     bool                 `json:"mastered"`     // topic is mastered after this answer
	JustMastered bool                 `json:"justMastered"` // mastered by this answer
	LostMastery  bool                 `json:"lostMastery"`  // review miss moved it back to learning
	Solution     *Solution            `json:"solution,omitempty"`
}

// Solution is a problem's answer and its worked steps.
type Solution struct {
	Answer string   `json:"answer"`
	Steps  []string `json:"steps"`
}

func solutionOf(p problems.Problem) *Solution { return &Solution{Answer: p.Display, Steps: p.Steps} }

// AnswerPractice grades the pending practice problem.
func AnswerPractice(u *store.User, input string) (*PracticeOutcome, error) {
	pend := u.Pending
	if pend == nil || pend.Mode == "assess" {
		return nil, errors.New("there is no question waiting for an answer")
	}
	prob := catalog.GenerateProblem(pend.Topic, pend.Seed)
	res := problems.Check(prob, input)
	ts := u.Topic(pend.Topic)
	out := &PracticeOutcome{Result: res}
	if res.Status == "retry" {
		out.Streak, out.Mastered = ts.Streak, ts.Mastered
		return out, nil
	}
	correct := res.Status == "correct"
	ts.Attempts++
	ts.LastPracticed = time.Now()
	if correct {
		ts.Correct++
	}
	switch pend.Mode {
	case "learn":
		// Practising an already mastered topic is a refresher: the streak
		// moves, but a miss doesn't take the mastery away.
		if correct {
			ts.Streak++
			if ts.Streak >= StreakToMaster && !ts.Mastered {
				ts.Mastered, ts.MasteredAt, ts.MasteredBy = true, time.Now(), store.MasteredByPractice
				out.JustMastered = true
			}
		} else if ts.Streak > 0 {
			ts.Streak--
		}
	case "review":
		if !correct {
			ts.Mastered, ts.Streak, ts.MasteredBy = false, 0, ""
			out.LostMastery = true
		}
	}
	u.Record(pend.Topic, pend.Mode, correct)
	out.Streak, out.Mastered = ts.Streak, ts.Mastered
	out.Solution = solutionOf(prob)
	u.Pending = nil
	return out, nil
}

// ExplainPractice reveals the worked solution without affecting the streak.
func ExplainPractice(u *store.User) (*Solution, error) {
	pend := u.Pending
	if pend == nil || pend.Mode == "assess" {
		return nil, errors.New("there is no question to explain")
	}
	prob := catalog.GenerateProblem(pend.Topic, pend.Seed)
	u.Pending = nil
	return solutionOf(prob), nil
}
