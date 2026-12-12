// Package engine is the adaptive part of the trainer: the placement assessment
// (this file), learning and review practice (practice.go), and what the
// dashboard shows (summary.go).
package engine

import (
	"math"
	"math/rand/v2"
	"time"

	"github.com/BosBJJ/infinitutor/internal/catalog"
	"github.com/BosBJJ/infinitutor/internal/store"
)

const (
	assessmentMaxQuestions = 30  // most questions in one assessment, confirming questions included (ALEKS also stops at 30)
	knownThreshold         = 0.5 // belief above this counts as known; a topic never pinned down stays unknown
	beliefInferredKnown    = 0.9 // belief for prerequisites of a correctly answered topic
	beliefInferredUnknown  = 0.1 // belief for topics that depend on a missed topic

	// With 30 questions and over 60 topics, some topics never come up. They
	// are assumed known only for a student whose answers were nearly all
	// right, and only when everything they build on is known.
	fillGapsMinCorrect = 12
	fillGapsMinShare   = 0.85
)

// placementCourse maps a 0–100 score to a suggested course. These cutoffs are
// illustrative only; every university sets its own.
func placementCourse(score int) string {
	switch {
	case score < 30:
		return "Intermediate Algebra (developmental)"
	case score < 46:
		return "College Algebra"
	case score < 61:
		return "Precalculus / Trigonometry"
	case score < 76:
		return "Calculus I"
	default:
		return "Calculus I (strong readiness)"
	}
}

// placementCourseID is the catalog.Courses ID of the class placementCourse names.
func placementCourseID(score int) string {
	switch {
	case score < 30:
		return "int_alg"
	case score < 46:
		return "col_alg"
	case score < 61:
		return "precalc"
	default:
		return "calc1"
	}
}

func isUncertain(belief float64) bool { return belief > 0.25 && belief < 0.75 }

// openingTopics are where an assessment starts: early, everyday algebra a
// student can usually get a grip on, so the first question isn't a wall.
// One is picked at random so students don't all see the same opener.
var openingTopics = []string{"order_ops", "frac_addsub", "exp_rules", "lin_eq_multi", "slope_points", "percent"}

// difficulty ranks a topic by how many topics it builds on: Order of
// operations builds on 1, Solving quadratics by factoring on 7.
func difficulty(id string) int { return len(catalog.Ancestors[id]) }

// nextAssessmentTopic picks the next topic to ask about, the way ALEKS feels
// to a student: start easy, go harder after a right answer and easier after
// a miss. Among the topics in that direction it takes the most informative
// one: the uncertain topic that best splits the remaining uncertain topics
// between its prerequisites (confirmed if answered correctly) and its
// dependents (ruled out if missed). If nothing is left in that direction, any
// uncertain topic will do.
func nextAssessmentTopic(s *store.AssessmentSession) string {
	if len(s.Asked) == 0 {
		var open []string
		for _, id := range openingTopics {
			if isUncertain(s.Belief[id]) {
				open = append(open, id)
			}
		}
		if len(open) > 0 {
			return open[rand.IntN(len(open))]
		}
	}
	if len(s.Asked) > 0 {
		last := s.Asked[len(s.Asked)-1]
		harder := func(id string) bool { return difficulty(id) > difficulty(last.Topic) }
		easier := func(id string) bool { return difficulty(id) < difficulty(last.Topic) }
		want := easier
		if last.Correct {
			want = harder
		}
		if id := mostInformativeTopic(s, want); id != "" {
			return id
		}
	}
	return mostInformativeTopic(s, func(string) bool { return true })
}

// mostInformativeTopic is the uncertain, unasked topic allowed by keep that
// best splits the other uncertain topics (see nextAssessmentTopic), or "".
func mostInformativeTopic(s *store.AssessmentSession, keep func(id string) bool) string {
	best, bestScore := "", -1.0
	for _, t := range catalog.Topics {
		if s.WasAsked(t.ID) || !isUncertain(s.Belief[t.ID]) || !keep(t.ID) {
			continue
		}
		up, down := 0, 0
		for _, a := range catalog.Ancestors[t.ID] {
			if !s.WasAsked(a) && isUncertain(s.Belief[a]) {
				up++
			}
		}
		for _, d := range catalog.Descendants[t.ID] {
			if !s.WasAsked(d) && isUncertain(s.Belief[d]) {
				down++
			}
		}
		score := math.Min(float64(up+1), float64(down+1)) + rand.Float64()*0.9
		if score > bestScore {
			best, bestScore = t.ID, score
		}
	}
	return best
}

// StartAssessment begins a new placement assessment, replacing any unfinished one,
// with every topic equally uncertain, and issues the first question.
func StartAssessment(u *store.User) {
	s := &store.AssessmentSession{Started: time.Now(), Belief: map[string]float64{}, MaxItems: assessmentMaxQuestions}
	for _, t := range catalog.Topics {
		s.Belief[t.ID] = 0.5
	}
	u.Assessment = s
	AdvanceAssessment(u)
}

// AdvanceAssessment issues the next question, or finishes the assessment.
func AdvanceAssessment(u *store.User) {
	s := u.Assessment
	if len(s.Asked) < s.MaxItems {
		id := s.Confirming
		if id == "" {
			id = nextAssessmentTopic(s)
		}
		if id != "" {
			s.Current = &store.PendingProblem{Topic: id, Seed: rand.Uint64(), Mode: "assess", Issued: time.Now()}
			return
		}
	}
	finishAssessment(u)
}

// RecordAnswer saves what the student typed on the question just graded by
// UpdateBelief, and which problem it was, for the review page.
func RecordAnswer(s *store.AssessmentSession, seed uint64, answer string, dontKnow bool) {
	if n := len(s.Asked); n > 0 {
		s.Asked[n-1].Seed, s.Asked[n-1].Answer, s.Asked[n-1].DontKnow = seed, answer, dontKnow
	}
}

// ResultSummary is a finished assessment as lists show it: the score without
// the saved questions, and whether those questions can be reviewed.
type ResultSummary struct {
	store.AssessmentResult
	Index      int  `json:"index"`
	Reviewable bool `json:"reviewable"`
}

// Summaries lists a profile's finished assessments, oldest first.
func Summaries(u *store.User) []ResultSummary {
	out := []ResultSummary{}
	for i := range u.Assessments {
		out = append(out, SummaryOf(u, i))
	}
	return out
}

// SummaryOf is assessment i (0 = first) as a ResultSummary.
func SummaryOf(u *store.User, i int) ResultSummary {
	r := ResultSummary{AssessmentResult: u.Assessments[i], Index: i}
	for _, it := range r.Items {
		if it.Seed != 0 {
			r.Reviewable = true
		}
	}
	r.Items = nil
	return r
}

// UpdateBelief records an assessment answer. guessable means the answer could
// be hit by luck (a word from a short list, see problems.Problem.Guessable): a
// first correct answer to one only asks for a second problem on the same
// topic, and even a confirmed one credits just that topic, never its
// prerequisites, so lucky guesses can't add up to much.
func UpdateBelief(s *store.AssessmentSession, topic string, correct, guessable bool) {
	s.Asked = append(s.Asked, store.AskedItem{Topic: topic, Correct: correct})
	confirming := s.Confirming == topic
	s.Confirming = ""
	if correct && guessable && !confirming {
		s.Confirming = topic
		return
	}
	if correct && guessable {
		// Confirmed, but two lucky clicks still happen 1 time in 16, so a
		// multiple-choice topic vouches only for itself. Its prerequisites
		// get asked on their own.
		s.Belief[topic] = 1
		return
	}
	if correct {
		s.Belief[topic] = 1
		for _, a := range catalog.Ancestors[topic] {
			if !s.WasAsked(a) {
				s.Belief[a] = math.Max(s.Belief[a], beliefInferredKnown)
			}
		}
		return
	}
	s.Belief[topic] = 0
	for _, d := range catalog.Descendants[topic] {
		if !s.WasAsked(d) {
			s.Belief[d] = math.Min(s.Belief[d], beliefInferredUnknown)
		}
	}
}

// fillUnaskedGaps decides the topics the assessment never reached, the way
// ALEKS extrapolates from a strong result: if the student got nearly
// everything right, an untested topic whose prerequisites are all known is
// assumed known too. Topics below a miss were already ruled out, and a weak
// or guessing student gets nothing from this.
func fillUnaskedGaps(s *store.AssessmentSession) {
	correct := 0
	for _, a := range s.Asked {
		if a.Correct {
			correct++
		}
	}
	if correct < fillGapsMinCorrect || float64(correct) < fillGapsMinShare*float64(len(s.Asked)) {
		return
	}
	for _, t := range catalog.Topics { // curriculum order: prerequisites are decided first
		if s.WasAsked(t.ID) || !isUncertain(s.Belief[t.ID]) {
			continue
		}
		prereqsKnown := true
		for _, p := range t.Prereqs {
			if s.Belief[p] <= knownThreshold {
				prereqsKnown = false
			}
		}
		if prereqsKnown {
			s.Belief[t.ID] = beliefInferredKnown
		}
	}
}

func finishAssessment(u *store.User) {
	s := u.Assessment
	fillUnaskedGaps(s)
	mastered := 0
	for _, t := range catalog.Topics {
		ts := u.Topic(t.ID)
		known := s.Belief[t.ID] > knownThreshold
		if known && !ts.Mastered {
			ts.MasteredAt = time.Now()
		}
		ts.Mastered = known
		switch {
		case !known:
			ts.MasteredBy = ""
		case s.Belief[t.ID] == 1:
			ts.MasteredBy = store.MasteredByAnswer
		default:
			ts.MasteredBy = store.MasteredByInference
		}
		ts.Streak = 0
		if known {
			mastered++
		}
	}
	score := int(math.Round(100 * float64(mastered) / float64(len(catalog.Topics))))
	u.Assessments = append(u.Assessments, store.AssessmentResult{
		Date: time.Now(), Score: score, Mastered: mastered, Total: len(catalog.Topics),
		Questions: len(s.Asked), Course: placementCourse(score), Items: s.Asked,
	})
	u.Assessment = nil
	u.Pending = nil
}
