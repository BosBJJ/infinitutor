package engine

import (
	"math/rand/v2"
	"testing"
	"time"

	"github.com/BosBJJ/infinitutor/internal/catalog"
	"github.com/BosBJJ/infinitutor/internal/problems"
	"github.com/BosBJJ/infinitutor/internal/store"
)

func TestAssessmentTerminatesAndScores(t *testing.T) {
	for _, knowsUpTo := range []int{0, 15, 30, len(catalog.Topics)} {
		u := &store.User{ID: "t", Topics: map[string]*store.TopicState{}}
		known := map[string]bool{}
		for _, tp := range catalog.Topics[:knowsUpTo] {
			known[tp.ID] = true
		}
		StartAssessment(u)
		for i := 0; u.Assessment != nil; i++ {
			if i > 2*assessmentMaxQuestions {
				t.Fatal("assessment did not finish")
			}
			cur := u.Assessment.Current
			p := catalog.GenerateProblem(cur.Topic, cur.Seed)
			ans := "wrong"
			if known[cur.Topic] {
				ans = p.Canonical
			}
			correct := problems.Check(p, ans).Status == "correct"
			UpdateBelief(u.Assessment, cur.Topic, correct, p.Guessable())
			AdvanceAssessment(u)
		}
		res := u.Assessments[0]
		t.Logf("student knowing first %d topics: score %d, %d questions, course %s", knowsUpTo, res.Score, res.Questions, res.Course)
		if knowsUpTo == 0 && res.Score != 0 {
			t.Errorf("expected score 0, got %d", res.Score)
		}
		if knowsUpTo == len(catalog.Topics) && res.Score != 100 {
			t.Errorf("expected score 100, got %d", res.Score)
		}
	}
}

func TestLearningMastery(t *testing.T) {
	u := &store.User{ID: "t", Topics: map[string]*store.TopicState{}}
	if _, err := IssuePractice(u, "learn", "quad_formula"); err == nil {
		t.Fatal("locked topic should not be learnable")
	}
	for i := 0; i < StreakToMaster; i++ {
		pend, err := IssuePractice(u, "learn", "int_ops")
		if err != nil {
			t.Fatal(err)
		}
		out, _ := AnswerPractice(u, catalog.GenerateProblem(pend.Topic, pend.Seed).Canonical)
		if out.Result.Status != "correct" {
			t.Fatal("canonical answer not correct")
		}
	}
	if !u.Topic("int_ops").Mastered {
		t.Fatal("topic should be mastered")
	}
	// A mastered topic stays open in learning mode as a refresher, and a miss
	// there doesn't take the mastery away.
	refresher, err := IssuePractice(u, "learn", "int_ops")
	if err != nil {
		t.Fatalf("mastered topic should stay practiceable: %v", err)
	}
	if out, _ := AnswerPractice(u, "99999"); refresher.Topic != "int_ops" || !out.Mastered || out.LostMastery {
		t.Fatalf("refresher miss should keep mastery, got %+v", out)
	}
	pend, _ := IssuePractice(u, "review", "")
	AnswerPractice(u, "not a number")                // retry: no effect
	out, _ := AnswerPractice(u, "99999")             // wrong
	if pend.Topic != "int_ops" || !out.LostMastery { // review miss loses mastery
		t.Fatalf("expected lost mastery, got %+v", out)
	}
}

func TestLearningPathOrder(t *testing.T) {
	u := &store.User{ID: "t", Topics: map[string]*store.TopicState{}}
	// Master a few fundamentals so several topics of different depths unlock.
	for _, id := range []string{"int_ops", "frac_simplify", "order_ops", "lin_eq_1"} {
		u.Topic(id).Mastered = true
	}
	ready := readyTopics(u)
	if len(ready) < 3 {
		t.Fatalf("expected several ready topics, got %v", ready)
	}
	for i := 1; i < len(ready); i++ {
		if catalog.TopicDepth[ready[i-1]] > catalog.TopicDepth[ready[i]] {
			t.Errorf("path not fundamentals-first: %s (depth %d) before %s (depth %d)",
				ready[i-1], catalog.TopicDepth[ready[i-1]], ready[i], catalog.TopicDepth[ready[i]])
		}
	}
	pend, err := IssuePractice(u, "learn", "")
	if err != nil || pend.Topic != ready[0] {
		t.Errorf("learning without a topic should start the path's first topic %s, got %v (%v)", ready[0], pend, err)
	}
	t.Logf("path: %v", ready)
}

// runAssessment plays a whole assessment, answering each question with answer.
func runAssessment(t *testing.T, answer func(p problems.Problem, askedBefore bool) string) *store.User {
	t.Helper()
	u := &store.User{ID: "t", Topics: map[string]*store.TopicState{}}
	StartAssessment(u)
	for i := 0; u.Assessment != nil; i++ {
		if i > 2*assessmentMaxQuestions {
			t.Fatal("assessment did not finish")
		}
		cur := u.Assessment.Current
		p := catalog.GenerateProblem(cur.Topic, cur.Seed)
		correct := problems.Check(p, answer(p, u.Assessment.WasAsked(cur.Topic))).Status == "correct"
		UpdateBelief(u.Assessment, cur.Topic, correct, p.Guessable())
		AdvanceAssessment(u)
	}
	return u
}

// A lucky guess at a word answer (one of four conics, say) must not credit
// that topic or its prerequisites: the topic is asked again, and a miss there
// cancels it.
func TestLuckyWordGuessIsConfirmed(t *testing.T) {
	for run := 0; run < 50; run++ {
		u := runAssessment(t, func(p problems.Problem, askedBefore bool) string {
			if p.Guessable() && !askedBefore {
				return p.Canonical // the lucky first guess
			}
			return "wrong"
		})
		if m := MasteredTopics(u); len(m) != 0 {
			t.Fatalf("an unconfirmed guess credited %v", m)
		}
	}
}

// Someone guessing words and typing junk should almost never be
// credited with anything. (Typing "1" or "2" is sometimes simply the right
// answer to an equation, so the bar isn't zero.)
func TestRandomGuesserGetsAlmostNoCredit(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	totalMastered := 0
	const runs = 300
	for run := 0; run < runs; run++ {
		u := runAssessment(t, func(p problems.Problem, askedBefore bool) string {
			if p.Guessable() {
				return p.Ans.Vocabulary[r.IntN(len(p.Ans.Vocabulary))]
			}
			return []string{"asdf", "1", "2", "0", "none", "x"}[r.IntN(6)]
		})
		totalMastered += len(MasteredTopics(u))
	}
	if avg := float64(totalMastered) / runs; avg > 0.5 {
		t.Errorf("random guessing earned %.2f mastered topics on average", avg)
	}
}

// A topic credited after a confirmed answer says so; its prerequisites say they were assumed.
func TestMasteredBySource(t *testing.T) {
	u := runAssessment(t, func(p problems.Problem, _ bool) string { return p.Canonical })
	for _, id := range MasteredTopics(u) {
		if by := u.Topic(id).MasteredBy; by != store.MasteredByAnswer && by != store.MasteredByInference {
			t.Errorf("%s mastered with source %q", id, by)
		}
	}
}

// With 30 questions some topics are never asked, and a strong student is
// assumed to know untested topics whose prerequisites they know. Simulated
// students who each know a random prerequisite-respecting set of topics must
// rarely get credit for a topic they don't know.
func TestUnaskedTopicsRarelyOverCredited(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 9))
	for _, keepChance := range []float64{0.8, 0.95, 0.98} {
		wronglyCredited := 0
		const runs = 100
		for run := 0; run < runs; run++ {
			known := map[string]bool{}
			for _, topic := range catalog.Topics {
				knows := r.Float64() < keepChance
				for _, p := range topic.Prereqs {
					knows = knows && known[p]
				}
				known[topic.ID] = knows
			}
			u := &store.User{ID: "t", Topics: map[string]*store.TopicState{}}
			StartAssessment(u)
			for u.Assessment != nil {
				cur := u.Assessment.Current
				p := catalog.GenerateProblem(cur.Topic, cur.Seed)
				ans := "wrong"
				if known[cur.Topic] {
					ans = p.Canonical
				}
				UpdateBelief(u.Assessment, cur.Topic, problems.Check(p, ans).Status == "correct", p.Guessable())
				AdvanceAssessment(u)
			}
			for _, topic := range catalog.Topics {
				if u.Topic(topic.ID).Mastered && !known[topic.ID] {
					wronglyCredited++
				}
			}
		}
		if avg := float64(wronglyCredited) / runs; avg > 1.5 {
			t.Errorf("students knowing each topic with chance %.2f were wrongly credited %.2f topics on average", keepChance, avg)
		}
	}
}

func TestProgressStreaksAndMilestones(t *testing.T) {
	now := time.Date(2026, 12, 6, 15, 0, 0, 0, time.Local)
	u := &store.User{ID: "t", Topics: map[string]*store.TopicState{}}
	for _, daysAgo := range []int{0, 1, 2, 5, 6} { // a 3-day run ending today, and an older 2-day run
		u.History = append(u.History, store.Event{Time: now.AddDate(0, 0, -daysAgo), Topic: "int_ops", Correct: daysAgo != 1})
	}
	for _, id := range []string{"int_ops", "order_ops"} {
		ts := u.Topic(id)
		ts.Mastered, ts.MasteredAt = true, now.AddDate(0, 0, -3)
	}
	p := SummarizeProgress(u, now)
	if p.DayStreak != 3 || p.BestDayStreak != 3 {
		t.Errorf("streak %d, best %d; want 3 and 3", p.DayStreak, p.BestDayStreak)
	}
	if p.Attempts != 5 || p.CorrectPct != 80 {
		t.Errorf("attempts %d at %d%%; want 5 at 80%%", p.Attempts, p.CorrectPct)
	}
	if len(p.Activity) != activityDays || p.Activity[activityDays-1].Answered != 1 {
		t.Errorf("activity should end today with one answer: %+v", p.Activity[activityDays-1])
	}
	if n := len(p.MasteryOverTime); n != 4 || p.MasteryOverTime[n-1].Count != 2 {
		t.Errorf("mastery over time: %+v", p.MasteryOverTime)
	}
	if p.MasteredThisWeek != 2 || len(p.Milestones) == 0 || p.Milestones[0].Kind != "score" {
		t.Errorf("this week %d, milestones %+v", p.MasteredThisWeek, p.Milestones)
	}
}

// The assessment opens with an early topic, then goes harder after a right
// answer and easier after a miss (whenever a topic in that direction is left).
func TestAssessmentStartsEasyAndAdapts(t *testing.T) {
	opening := map[string]bool{}
	for _, id := range openingTopics {
		opening[id] = true
	}
	r := rand.New(rand.NewPCG(3, 4))
	for run := 0; run < 50; run++ {
		u := &store.User{ID: "t", Topics: map[string]*store.TopicState{}}
		StartAssessment(u)
		if first := u.Assessment.Current.Topic; !opening[first] {
			t.Fatalf("first question on %s, not an opening topic", first)
		}
		for u.Assessment != nil {
			s := u.Assessment
			cur := s.Current
			p := catalog.GenerateProblem(cur.Topic, cur.Seed)
			ans := "wrong"
			if r.Float64() < 0.6 {
				ans = p.Canonical
			}
			correct := problems.Check(p, ans).Status == "correct"
			UpdateBelief(s, cur.Topic, correct, p.Guessable())
			wasConfirming := s.Confirming != ""
			AdvanceAssessment(u)
			if u.Assessment == nil || wasConfirming {
				continue
			}
			next := u.Assessment.Current.Topic
			// was a topic in the right direction still open?
			open := false
			for _, tp := range catalog.Topics {
				d := difficulty(tp.ID)
				if !s.WasAsked(tp.ID) && isUncertain(s.Belief[tp.ID]) && ((correct && d > difficulty(cur.Topic)) || (!correct && d < difficulty(cur.Topic))) {
					open = true
				}
			}
			if !open {
				continue
			}
			if correct && difficulty(next) <= difficulty(cur.Topic) {
				t.Errorf("after a right answer on %s the next question (%s) wasn't harder", cur.Topic, next)
			}
			if !correct && difficulty(next) >= difficulty(cur.Topic) {
				t.Errorf("after a miss on %s the next question (%s) wasn't easier", cur.Topic, next)
			}
		}
	}
}
