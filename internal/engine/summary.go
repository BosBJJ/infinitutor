package engine

// What the frontend gets: problems without their answers, and the dashboard summary.

import (
	"math"
	"time"

	"github.com/BosBJJ/infinitutor/internal/catalog"
	"github.com/BosBJJ/infinitutor/internal/lessons"
	"github.com/BosBJJ/infinitutor/internal/problems"
	"github.com/BosBJJ/infinitutor/internal/store"
)

// ProblemView is a problem as the student sees it: no answer or solution.
type ProblemView struct {
	Topic     string              `json:"topic"`
	TopicName string              `json:"topicName"`
	AreaName  string              `json:"areaName"`
	AreaColor string              `json:"areaColor"`
	Prompt    string              `json:"prompt"`
	Kind      problems.AnswerKind `json:"kind"`
	Hint      string              `json:"hint"`
}

var defaultHints = map[problems.AnswerKind]string{
	problems.KindNumber:   "Enter a number. Fractions like 3/4, sqrt(2), and pi are fine.",
	problems.KindExpr:     "Enter an expression. Use ^ for powers, e.g. 3x^2 - 2x + 1.",
	problems.KindList:     "Separate answers with commas. Type \"none\" if there's no solution.",
	problems.KindPoint:    "Enter an ordered pair like (2, -3).",
	problems.KindIneq:     "Enter an inequality like x >= 4.",
	problems.KindSet:      "Type inequalities like x < -2 or x >= 3, or interval notation like (-inf, -2) U [3, inf).",
	problems.KindEquation: "Type an equation with one = sign, like y = 2x + 1.",
}

// ViewOf regenerates a pending problem and returns the student's view of it.
func ViewOf(pend *store.PendingProblem) *ProblemView {
	if pend == nil {
		return nil
	}
	p := catalog.GenerateProblem(pend.Topic, pend.Seed)
	t := catalog.TopicByID[pend.Topic]
	a := catalog.AreaByID[t.Area]
	hint := p.Hint
	if hint == "" {
		hint = defaultHints[p.Kind]
	}
	return &ProblemView{Topic: t.ID, TopicName: t.Name, AreaName: a.Name, AreaColor: a.Color,
		Prompt: p.Prompt, Kind: p.Kind, Hint: hint}
}

// TopicView is one topic's row in the dashboard's topic list.
type TopicView struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Status     string   `json:"status"` // mastered | ready | locked
	MasteredBy string   `json:"masteredBy,omitempty"`
	Streak     int      `json:"streak"`
	Attempts   int      `json:"attempts"`
	Correct    int      `json:"correct"`
	Prereqs    []string `json:"prereqs"`
	Search     string   `json:"search"`     // lower-case words the dashboard's search box matches against
	SearchName string   `json:"searchName"` // the name's words alone: name matches are listed first
}

// AreaView is an area with its topics and how many are mastered.
type AreaView struct {
	catalog.Area
	Mastered int         `json:"mastered"`
	Total    int         `json:"total"`
	Topics   []TopicView `json:"topics"`
}

// Summary is everything the dashboard shows for a profile.
type Summary struct {
	ID               string           `json:"id"`
	Name             string           `json:"name"`
	Score            int              `json:"score"`
	Mastered         int              `json:"mastered"`
	MasteredBy       map[string]int   `json:"masteredBy"` // how many mastered topics came each way; "" = older data
	Total            int              `json:"total"`
	Course           string           `json:"course"`
	SuggestedCourse  string           `json:"suggestedCourse"` // the Courses entry matching Course, by ID
	Courses          []catalog.Course `json:"courses"`         // the classes the dashboard can filter topics by
	Areas            []AreaView       `json:"areas"`
	Ready            []string         `json:"ready"`    // learning-path order; Ready[0] is up next
	NextIdea         string           `json:"nextIdea"` // lesson key idea for Ready[0]
	Assessments      []ResultSummary  `json:"assessments"`
	AssessmentActive bool             `json:"assessmentActive"`
	Attempts         int              `json:"attempts"`
	CorrectPct       int              `json:"correctPct"`
	AnsweredToday    int              `json:"answeredToday"`
	Recent           []RecentEvent    `json:"recent"`
}

// RecentEvent is a practice answer in the recent-activity list.
type RecentEvent struct {
	store.Event
	TopicName string `json:"topicName"`
}

// Summarize builds a profile's dashboard summary.
func Summarize(u *store.User) Summary {
	s := Summary{ID: u.ID, Name: u.Name, Total: len(catalog.Topics), Assessments: Summaries(u),
		AssessmentActive: u.Assessment != nil, Ready: readyTopics(u), MasteredBy: map[string]int{}}
	if len(s.Ready) > 0 {
		s.NextIdea = lessons.ByTopic[s.Ready[0]].Idea
	} else {
		s.Ready = []string{}
	}
	for _, a := range catalog.Areas {
		av := AreaView{Area: a}
		for _, t := range catalog.Topics {
			if t.Area != a.ID {
				continue
			}
			ts := u.Topic(t.ID)
			status := "locked"
			if ts.Mastered {
				status = "mastered"
				av.Mastered++
			} else if isReady(u, t.ID) {
				status = "ready"
			}
			pr := t.Prereqs
			if pr == nil {
				pr = []string{}
			}
			av.Topics = append(av.Topics, TopicView{ID: t.ID, Name: t.Name, Status: status, Streak: ts.Streak,
				Attempts: ts.Attempts, Correct: ts.Correct, Prereqs: pr, MasteredBy: ts.MasteredBy, Search: lessons.SearchText(t.ID), SearchName: lessons.SearchNameText(t.ID)})
			if ts.Mastered {
				s.MasteredBy[ts.MasteredBy]++
			}
			av.Total++
		}
		s.Mastered += av.Mastered
		s.Areas = append(s.Areas, av)
	}
	s.Score = int(math.Round(100 * float64(s.Mastered) / float64(s.Total)))
	s.Course = placementCourse(s.Score)
	s.SuggestedCourse = placementCourseID(s.Score)
	s.Courses = catalog.Courses
	correct := 0
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()) // local midnight, not UTC
	for _, e := range u.History {
		s.Attempts++
		if e.Correct {
			correct++
		}
		if e.Time.After(today) {
			s.AnsweredToday++
		}
	}
	if s.Attempts > 0 {
		s.CorrectPct = int(math.Round(100 * float64(correct) / float64(s.Attempts)))
	}
	for i := len(u.History) - 1; i >= 0 && len(s.Recent) < 8; i-- {
		e := u.History[i]
		s.Recent = append(s.Recent, RecentEvent{Event: e, TopicName: catalog.TopicByID[e.Topic].Name})
	}
	if s.Recent == nil {
		s.Recent = []RecentEvent{}
	}
	return s
}
