// Package store holds every profile's progress and saves it to a JSON file.
package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// TopicState is a profile's progress on one topic.
type TopicState struct {
	Mastered      bool      `json:"mastered"`
	Streak        int       `json:"streak"`
	Attempts      int       `json:"attempts"`
	Correct       int       `json:"correct"`
	MasteredAt    time.Time `json:"masteredAt,omitempty"`
	LastPracticed time.Time `json:"lastPracticed,omitempty"`
	MasteredBy    string    `json:"masteredBy,omitempty"` // MasteredByAnswer, MasteredByInference or MasteredByPractice
}

// How a topic came to be mastered, shown to the student so the score is never a mystery.
const (
	MasteredByAnswer    = "answered" // answered correctly in the assessment
	MasteredByInference = "assumed"  // credited because a harder topic built on it was answered correctly
	MasteredByPractice  = "practice" // a streak of correct answers in learning mode
	MasteredByGrant     = "granted"  // unlocked by hand, e.g. on a test profile, without being earned
)

// PendingProblem is a question that has been shown but not yet answered.
type PendingProblem struct {
	Topic  string    `json:"topic"`
	Seed   uint64    `json:"seed"`
	Mode   string    `json:"mode"` // learn | review | assess
	Issued time.Time `json:"issued"`
}

// AskedItem is one answered assessment question. Seed regenerates the exact
// problem, so a finished test can be reviewed question by question. Items
// saved before reviews existed have no Seed.
type AskedItem struct {
	Topic    string `json:"topic"`
	Correct  bool   `json:"correct"`
	Seed     uint64 `json:"seed,omitempty"`
	Answer   string `json:"answer,omitempty"`   // what the student typed
	DontKnow bool   `json:"dontKnow,omitempty"` // answered "I don't know"
}

// AssessmentSession is an assessment in progress.
type AssessmentSession struct {
	Started  time.Time          `json:"started"`
	Belief   map[string]float64 `json:"belief"` // estimated P(topic is known)
	Asked    []AskedItem        `json:"asked"`
	Current  *PendingProblem    `json:"current"`
	MaxItems int                `json:"maxItems"`
	// Confirming is a topic answered correctly on a multiple-choice question,
	// which a guess gets right too often to trust. It is asked once more, with
	// a fresh problem, before it counts.
	Confirming string `json:"confirming,omitempty"`
}

// AssessmentResult is a finished assessment's score and suggested course.
type AssessmentResult struct {
	Date      time.Time   `json:"date"`
	Score     int         `json:"score"`
	Mastered  int         `json:"mastered"`
	Total     int         `json:"total"`
	Questions int         `json:"questions"`
	Course    string      `json:"course"`
	Items     []AskedItem `json:"items,omitempty"` // every question and answer, for the review page
}

// Event is one graded practice answer, kept for the activity history.
type Event struct {
	Time    time.Time `json:"time"`
	Topic   string    `json:"topic"`
	Mode    string    `json:"mode"`
	Correct bool      `json:"correct"`
}

// User is one profile and all of its progress.
type User struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Created     time.Time              `json:"created"`
	Topics      map[string]*TopicState `json:"topics"`
	Assessment  *AssessmentSession     `json:"assessment,omitempty"`
	Assessments []AssessmentResult     `json:"assessments"`
	Pending     *PendingProblem        `json:"pending,omitempty"`
	History     []Event                `json:"history"`
}

const maxHistory = 1000

// Topic returns the profile's progress on a topic, creating it if needed.
func (u *User) Topic(id string) *TopicState {
	if u.Topics == nil {
		u.Topics = map[string]*TopicState{}
	}
	ts := u.Topics[id]
	if ts == nil {
		ts = &TopicState{}
		u.Topics[id] = ts
	}
	return ts
}

// Record adds a practice answer to the history, keeping the newest maxHistory.
func (u *User) Record(topic, mode string, correct bool) {
	u.History = append(u.History, Event{Time: time.Now(), Topic: topic, Mode: mode, Correct: correct})
	if len(u.History) > maxHistory {
		u.History = u.History[len(u.History)-maxHistory:]
	}
}

// WasAsked reports whether the topic has come up in this assessment.
func (s *AssessmentSession) WasAsked(id string) bool {
	for _, a := range s.Asked {
		if a.Topic == id {
			return true
		}
	}
	return false
}

// Store keeps every user in memory and writes them all to one JSON file after
// each change. Callers hold the embedded mutex (Lock/Unlock) for the whole
// request, which keeps request handling simple and safe.
type Store struct {
	sync.Mutex
	path  string
	Users map[string]*User `json:"users"`
}

// Open loads the data file, or starts empty if it doesn't exist yet.
func Open(path string) (*Store, error) {
	s := &Store{path: path, Users: map[string]*User{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, s); err != nil {
		return nil, err
	}
	if s.Users == nil {
		s.Users = map[string]*User{}
	}
	return s, nil
}

// Save writes every profile to the data file. Call it with the lock held. It
// writes a temporary file and renames it, so a crash never leaves half a file.
func (s *Store) Save() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", " ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// NewID returns a random 16-character hex ID for a new profile.
func NewID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}
