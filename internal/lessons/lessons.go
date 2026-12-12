// Package lessons has a lesson for every topic, written for someone who finds
// math hard: plain words, every term defined, and the reason behind each rule
// rather than just the rule. A lesson is shown with a freshly generated worked
// example whose solution steps are revealed one at a time.
package lessons

import (
	"github.com/BosBJJ/infinitutor/internal/catalog"
	"github.com/BosBJJ/infinitutor/internal/glossary"
	"github.com/BosBJJ/infinitutor/internal/mathfmt"
)

// Lesson is one topic's teaching text.
type Lesson struct {
	Words   []string `json:"words"`   // glossary keys shown in "Words to know"
	Idea    string   `json:"idea"`    // HTML: the concept in a sentence or two
	Figures []string `json:"figures"` // HTML from package figures, shown under the idea: graphs, shapes, models
	Why     string   `json:"why"`     // HTML: why the method works, with a tiny concrete illustration
	Method  []string `json:"method"`  // HTML: the steps to follow, each saying what and why
	Tip     string   `json:"tip"`     // HTML: a common mistake or how to type the answer
}

// ByTopic holds every topic's lesson; the lessons_*.go files fill it.
var ByTopic = map[string]Lesson{}

// registerLessons adds lessons to ByTopic, refusing a topic written twice.
func registerLessons(m map[string]Lesson) {
	for id, l := range m {
		if _, dup := ByTopic[id]; dup {
			panic("duplicate lesson " + id)
		}
		ByTopic[id] = l
	}
}

var varX = mathfmt.VarHTML("x") // the variable x, italicised

// View is a lesson plus a freshly generated worked example.
type View struct {
	Topic     string           `json:"topic"`
	TopicName string           `json:"topicName"`
	AreaName  string           `json:"areaName"`
	AreaColor string           `json:"areaColor"`
	Lesson    Lesson           `json:"lesson"`
	Words     []glossary.Entry `json:"words"` // definitions for Lesson.Words, in order
	Example   *Example         `json:"example"`
}

// Example is a worked example: a problem with its solution steps and answer.
type Example struct {
	Prompt string   `json:"prompt"`
	Steps  []string `json:"steps"`
	Answer string   `json:"answer"`
}

// ViewFor returns a topic's lesson with a worked example made from seed, or nil
// for an unknown topic.
func ViewFor(topicID string, seed uint64) *View {
	t := catalog.TopicByID[topicID]
	if t == nil {
		return nil
	}
	a := catalog.AreaByID[t.Area]
	p := catalog.GenerateProblem(topicID, seed)
	var words []glossary.Entry
	for _, k := range ByTopic[topicID].Words {
		words = append(words, glossary.Entries[k])
	}
	return &View{
		Words: words,
		Topic: t.ID, TopicName: t.Name, AreaName: a.Name, AreaColor: a.Color,
		Lesson:  ByTopic[topicID],
		Example: &Example{Prompt: p.Prompt, Steps: p.Steps, Answer: p.Display},
	}
}
