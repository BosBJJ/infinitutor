// Package server is the HTTP server: the JSON API, plus the frontend from
// package web.
package server

import (
	"encoding/json"
	"html"
	"log"
	"math/rand/v2"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/BosBJJ/infinitutor/internal/catalog"
	"github.com/BosBJJ/infinitutor/internal/engine"
	"github.com/BosBJJ/infinitutor/internal/glossary"
	"github.com/BosBJJ/infinitutor/internal/lessons"
	"github.com/BosBJJ/infinitutor/internal/mathexpr"
	"github.com/BosBJJ/infinitutor/internal/problems"
	"github.com/BosBJJ/infinitutor/internal/store"
	"github.com/BosBJJ/infinitutor/internal/web"
)

// Server answers the app's HTTP requests using one shared store.
type Server struct{ store *store.Store }

// New returns a server for the given store.
func New(st *store.Store) *Server { return &Server{store: st} }

// Routes returns the handler for the whole site: the API and the frontend.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/catalog", s.catalog)
	mux.HandleFunc("GET /api/users", s.listUsers)
	mux.HandleFunc("POST /api/users", s.createUser)
	mux.HandleFunc("GET /api/users/{id}", s.withUser(s.getSummary))
	mux.HandleFunc("DELETE /api/users/{id}", s.deleteUser)
	mux.HandleFunc("GET /api/users/{id}/progress", s.withUser(s.getProgress))
	mux.HandleFunc("GET /api/users/{id}/assessment", s.withUser(s.assessmentState))
	mux.HandleFunc("GET /api/users/{id}/assessments/{n}", s.withUser(s.assessmentReview))
	mux.HandleFunc("POST /api/users/{id}/assessment/start", s.withUser(s.assessmentStart))
	mux.HandleFunc("POST /api/users/{id}/assessment/answer", s.withUser(s.assessmentAnswer))
	mux.HandleFunc("POST /api/users/{id}/practice/next", s.withUser(s.practiceNext))
	mux.HandleFunc("POST /api/users/{id}/practice/answer", s.withUser(s.practiceAnswer))
	mux.HandleFunc("POST /api/users/{id}/practice/explain", s.withUser(s.practiceExplain))
	mux.HandleFunc("POST /api/preview", s.preview)
	mux.HandleFunc("GET /api/topics/{topic}/lesson", s.lesson)
	mux.HandleFunc("GET /api/glossary", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, http.StatusOK, glossary.Entries) })

	mux.Handle("GET /", revalidate(http.FileServerFS(web.Files())))
	return logRequests(mux)
}

// revalidate tells the browser to check for a newer copy of the page, script
// and styles on every load. The files are built into the binary, so after an
// update a cached old app.js would otherwise keep running against the new API.
func revalidate(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		h.ServeHTTP(w, r)
	})
}

func logRequests(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		h.ServeHTTP(w, r)
		if strings.HasPrefix(r.URL.Path, "/api/") {
			log.Printf("%s %s (%v)", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
		}
	})
}

// ---------- helpers ----------

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func readJSON(r *http.Request, v any) error {
	if r.Body == nil {
		return nil
	}
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<16))
	if err := dec.Decode(v); err != nil && err.Error() != "EOF" {
		return err
	}
	return nil
}

// withUser locks the store, loads the user, runs the handler, and saves.
func (s *Server) withUser(h func(http.ResponseWriter, *http.Request, *store.User)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.store.Lock()
		defer s.store.Unlock()
		u := s.store.Users[r.PathValue("id")]
		if u == nil {
			writeError(w, http.StatusNotFound, "profile not found")
			return
		}
		h(w, r, u)
		if r.Method != http.MethodGet {
			if err := s.store.Save(); err != nil {
				log.Printf("save failed: %v", err)
			}
		}
	}
}

// ---------- handlers ----------

func (s *Server) catalog(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"areas": catalog.Areas, "topics": catalog.Topics})
}

type userListItem struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Created  time.Time `json:"created"`
	Mastered int       `json:"mastered"`
}

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) {
	s.store.Lock()
	defer s.store.Unlock()
	out := []userListItem{}
	for _, u := range s.store.Users {
		out = append(out, userListItem{u.ID, u.Name, u.Created, len(engine.MasteredTopics(u))})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) createUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || len(name) > 40 {
		writeError(w, http.StatusBadRequest, "please enter a name (up to 40 characters)")
		return
	}
	s.store.Lock()
	defer s.store.Unlock()
	u := &store.User{ID: store.NewID(), Name: name, Created: time.Now(), Topics: map[string]*store.TopicState{}}
	s.store.Users[u.ID] = u
	if err := s.store.Save(); err != nil {
		writeError(w, http.StatusInternalServerError, "could not save")
		return
	}
	writeJSON(w, http.StatusCreated, engine.Summarize(u))
}

// deleteUser removes a profile and all its progress for good.
func (s *Server) deleteUser(w http.ResponseWriter, r *http.Request) {
	s.store.Lock()
	defer s.store.Unlock()
	id := r.PathValue("id")
	if s.store.Users[id] == nil {
		writeError(w, http.StatusNotFound, "profile not found")
		return
	}
	delete(s.store.Users, id)
	if err := s.store.Save(); err != nil {
		log.Printf("save failed: %v", err)
		writeError(w, http.StatusInternalServerError, "couldn't save the change")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) getSummary(w http.ResponseWriter, r *http.Request, u *store.User) {
	writeJSON(w, http.StatusOK, engine.Summarize(u))
}

func (s *Server) getProgress(w http.ResponseWriter, r *http.Request, u *store.User) {
	writeJSON(w, http.StatusOK, engine.SummarizeProgress(u, time.Now()))
}

type assessmentView struct {
	Active   bool                  `json:"active"`
	Number   int                   `json:"number"` // 1-based question number
	Max      int                   `json:"max"`
	Problem  *engine.ProblemView   `json:"problem,omitempty"`
	Result   *engine.ResultSummary `json:"result,omitempty"`
	Message  string                `json:"message,omitempty"`
	Feedback string                `json:"feedback,omitempty"`
}

func currentAssessmentView(u *store.User) assessmentView {
	if u.Assessment == nil {
		v := assessmentView{Active: false}
		if n := len(u.Assessments); n > 0 {
			r := engine.SummaryOf(u, n-1)
			v.Result = &r
		}
		return v
	}
	a := u.Assessment
	return assessmentView{Active: true, Number: len(a.Asked) + 1, Max: a.MaxItems, Problem: engine.ViewOf(a.Current)}
}

func (s *Server) assessmentState(w http.ResponseWriter, r *http.Request, u *store.User) {
	writeJSON(w, http.StatusOK, currentAssessmentView(u))
}

func (s *Server) assessmentStart(w http.ResponseWriter, r *http.Request, u *store.User) {
	var req struct {
		Restart bool `json:"restart"`
	}
	readJSON(r, &req)
	if u.Assessment == nil || req.Restart {
		engine.StartAssessment(u)
	}
	writeJSON(w, http.StatusOK, currentAssessmentView(u))
}

func (s *Server) assessmentAnswer(w http.ResponseWriter, r *http.Request, u *store.User) {
	var req struct {
		Answer   string `json:"answer"`
		DontKnow bool   `json:"dontKnow"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	a := u.Assessment
	if a == nil || a.Current == nil {
		writeError(w, http.StatusConflict, "no assessment in progress")
		return
	}
	correct := false
	problem := catalog.GenerateProblem(a.Current.Topic, a.Current.Seed)
	if !req.DontKnow {
		res := problems.Check(problem, req.Answer)
		if res.Status == "retry" {
			v := currentAssessmentView(u)
			v.Message = res.Message
			writeJSON(w, http.StatusOK, v)
			return
		}
		correct = res.Status == "correct"
	}
	engine.UpdateBelief(a, a.Current.Topic, correct, problem.Guessable())
	engine.RecordAnswer(a, a.Current.Seed, strings.TrimSpace(req.Answer), req.DontKnow)
	engine.AdvanceAssessment(u)
	writeJSON(w, http.StatusOK, currentAssessmentView(u))
}

// reviewItem is one question of a finished assessment, as the review page shows it.
type reviewItem struct {
	Number        int      `json:"number"`
	TopicID       string   `json:"topicId"`
	TopicName     string   `json:"topicName"`
	AreaName      string   `json:"areaName"`
	AreaColor     string   `json:"areaColor"`
	Correct       bool     `json:"correct"`
	Saved         bool     `json:"saved"` // false for tests taken before answers were saved
	Prompt        string   `json:"prompt,omitempty"`
	Answer        string   `json:"answer,omitempty"` // what they typed, as formatted math
	DontKnow      bool     `json:"dontKnow,omitempty"`
	CorrectAnswer string   `json:"correctAnswer,omitempty"`
	Steps         []string `json:"steps,omitempty"`
}

type reviewView struct {
	Result engine.ResultSummary `json:"result"`
	Number int                  `json:"number"` // 1-based: "Assessment 3"
	Right  int                  `json:"right"`
	Items  []reviewItem         `json:"items"`
}

// assessmentReview shows every question of finished assessment n (0 = first),
// what was answered, and the correct answer with its worked solution.
func (s *Server) assessmentReview(w http.ResponseWriter, r *http.Request, u *store.User) {
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil || n < 0 || n >= len(u.Assessments) {
		writeError(w, http.StatusNotFound, "assessment not found")
		return
	}
	v := reviewView{Result: engine.SummaryOf(u, n), Number: n + 1, Items: []reviewItem{}}
	for i, it := range u.Assessments[n].Items {
		t := catalog.TopicByID[it.Topic]
		if t == nil {
			continue
		}
		area := catalog.AreaByID[t.Area]
		ri := reviewItem{Number: i + 1, TopicID: t.ID, TopicName: t.Name, AreaName: area.Name, AreaColor: area.Color, Correct: it.Correct, DontKnow: it.DontKnow}
		if it.Correct {
			v.Right++
		}
		if it.Seed != 0 {
			p := catalog.GenerateProblem(it.Topic, it.Seed)
			ri.Saved, ri.Prompt, ri.CorrectAnswer, ri.Steps = true, p.Prompt, p.Display, p.Steps
			if it.Answer != "" {
				if p.Kind == problems.KindWord {
					ri.Answer = html.EscapeString(it.Answer)
				} else {
					ri.Answer = previewHTML(it.Answer)
				}
			}
		}
		v.Items = append(v.Items, ri)
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) practiceNext(w http.ResponseWriter, r *http.Request, u *store.User) {
	var req struct {
		Mode  string `json:"mode"`
		Topic string `json:"topic"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	// Reuse an unanswered problem for the same topic so reloading can't skip questions.
	if p := u.Pending; p != nil && p.Mode == req.Mode && (req.Topic == "" || req.Topic == p.Topic) {
		writeJSON(w, http.StatusOK, s.practiceView(u))
		return
	}
	if _, err := engine.IssuePractice(u, req.Mode, req.Topic); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.practiceView(u))
}

func (s *Server) practiceView(u *store.User) map[string]any {
	ts := u.Topic(u.Pending.Topic)
	return map[string]any{
		"problem": engine.ViewOf(u.Pending), "mode": u.Pending.Mode,
		"streak": ts.Streak, "streakGoal": engine.StreakToMaster, "mastered": ts.Mastered,
	}
}

func (s *Server) practiceAnswer(w http.ResponseWriter, r *http.Request, u *store.User) {
	var req struct {
		Answer string `json:"answer"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	out, err := engine.AnswerPractice(u, req.Answer)
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) practiceExplain(w http.ResponseWriter, r *http.Request, u *store.User) {
	sol, err := engine.ExplainPractice(u)
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, sol)
}

// lesson returns a topic's key idea, method, and a fresh worked example.
func (s *Server) lesson(w http.ResponseWriter, r *http.Request) {
	lv := lessons.ViewFor(r.PathValue("topic"), rand.Uint64())
	if lv == nil {
		writeError(w, http.StatusNotFound, "unknown topic")
		return
	}
	writeJSON(w, http.StatusOK, lv)
}

// preview renders what the student typed as formatted math.
func (s *Server) preview(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Input string `json:"input"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"html": previewHTML(req.Input)})
}

var (
	previewJoinRe     = regexp.MustCompile(`(?i)\s+(?:or|and)\s+|\s*(?:∪|\bU\b)\s*`)
	previewIntervalRe = regexp.MustCompile(`^([\(\[])\s*([^,]+?)\s*,\s*([^,]+?)\s*([\)\]])$`)
	previewInfinityRe = regexp.MustCompile(`(?i)^([+-−]?)\s*(inf|infinity|∞)$`)
)

// previewHTML renders what the student is typing as formatted math: numbers
// and expressions, relations (=, <, ≤, ≠), lists, solution sets joined by
// "or" or ∪, interval notation, and ∞. It returns "" for input it can't read.
func previewHTML(input string) string {
	in := strings.TrimSpace(input)
	if in == "" {
		return ""
	}
	in = strings.NewReplacer("<=", "≤", ">=", "≥", "=<", "≤", "=>", "≥", "!=", "≠", "<>", "≠").Replace(in)
	var out strings.Builder
	last := 0
	for _, loc := range previewJoinRe.FindAllStringIndex(in, -1) {
		seg, ok := previewSegmentHTML(in[last:loc[0]])
		if !ok {
			return ""
		}
		out.WriteString(seg)
		if strings.Contains(in[loc[0]:loc[1]], "U") || strings.Contains(in[loc[0]:loc[1]], "∪") {
			out.WriteString(" ∪ ")
		} else {
			out.WriteString(" <span class=\"preview-word\">" + strings.ToLower(strings.TrimSpace(in[loc[0]:loc[1]])) + "</span> ")
		}
		last = loc[1]
	}
	seg, ok := previewSegmentHTML(in[last:])
	if !ok {
		return ""
	}
	out.WriteString(seg)
	return out.String()
}

// previewSegmentHTML renders one interval like [2, ∞) or one run of
// expressions separated by relations and commas.
func previewSegmentHTML(seg string) (string, bool) {
	seg = strings.TrimSpace(seg)
	if mm := previewIntervalRe.FindStringSubmatch(seg); mm != nil {
		lo, ok1 := previewValueHTML(mm[2])
		hi, ok2 := previewValueHTML(mm[3])
		if ok1 && ok2 {
			return mm[1] + lo + ", " + hi + mm[4], true
		}
	}
	var out strings.Builder
	piece := strings.Builder{}
	flush := func() bool {
		txt := strings.TrimSpace(piece.String())
		piece.Reset()
		if txt == "" {
			return true
		}
		h, ok := previewValueHTML(txt)
		out.WriteString(h)
		return ok
	}
	symbols := map[rune]string{',': ", ", '=': " = ", '<': " &lt; ", '>': " &gt; ", '≤': " ≤ ", '≥': " ≥ ", '≠': " ≠ "}
	for _, c := range seg {
		if sym, isSym := symbols[c]; isSym {
			if !flush() {
				return "", false
			}
			out.WriteString(sym)
			continue
		}
		piece.WriteRune(c)
	}
	if !flush() {
		return "", false
	}
	return out.String(), true
}

// previewValueHTML renders one expression, or ±∞.
func previewValueHTML(txt string) (string, bool) {
	if mm := previewInfinityRe.FindStringSubmatch(strings.TrimSpace(txt)); mm != nil {
		if mm[1] == "-" || mm[1] == "−" {
			return "−∞", true
		}
		return "∞", true
	}
	n, err := mathexpr.Parse(txt)
	if err != nil {
		return "", false
	}
	return n.HTML(), true
}
