package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BosBJJ/infinitutor/internal/catalog"
	"github.com/BosBJJ/infinitutor/internal/store"
)

// A finished test can be reviewed: every question comes back with its prompt,
// what was typed, the right answer and the worked steps.
func TestFinishedAssessmentCanBeReviewed(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "store.json"))
	if err != nil {
		t.Fatal(err)
	}
	h := New(st).Routes()
	do := func(method, url, body string, out any) int {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, url, strings.NewReader(body)))
		if out != nil {
			json.Unmarshal(w.Body.Bytes(), out)
		}
		return w.Code
	}
	var user struct{ ID string }
	do("POST", "/api/users", `{"name":"Reviewer"}`, &user)
	base := "/api/users/" + user.ID
	var state struct {
		Active bool
		Result *struct {
			Index      int
			Reviewable bool
			Questions  int
		}
	}
	do("POST", base+"/assessment/start", `{}`, &state)
	kind := map[int]string{} // question number -> "right", "wrong" or "dontknow"
	for state.Active {
		u := st.Users[user.ID]
		num := len(u.Assessment.Asked) + 1
		cur := u.Assessment.Current
		p := catalog.GenerateProblem(cur.Topic, cur.Seed)
		// alternate: the right answer, a wrong one, and "I don't know"
		switch num % 3 {
		case 1:
			kind[num] = "right"
			b, _ := json.Marshal(map[string]string{"answer": p.Canonical})
			do("POST", base+"/assessment/answer", string(b), &state)
		case 2:
			kind[num] = "wrong"
			do("POST", base+"/assessment/answer", `{"answer":"12345"}`, &state)
		default:
			kind[num] = "dontknow"
			do("POST", base+"/assessment/answer", `{"dontKnow":true}`, &state)
		}
		// some question types ask to try again instead of grading "12345"
		if state.Active && len(u.Assessment.Asked)+1 == num {
			kind[num] = "dontknow"
			do("POST", base+"/assessment/answer", `{"dontKnow":true}`, &state)
		}
	}
	if state.Result == nil || !state.Result.Reviewable {
		t.Fatalf("finished result isn't reviewable: %+v", state.Result)
	}
	var review struct {
		Number int
		Right  int
		Items  []struct {
			Number                                   int
			Correct, Saved, DontKnow                 bool
			Prompt, Answer, CorrectAnswer, TopicName string
			Steps                                    []string
		}
	}
	if code := do("GET", base+"/assessments/0", "", &review); code != http.StatusOK {
		t.Fatalf("review: %d", code)
	}
	if review.Number != 1 || len(review.Items) != state.Result.Questions {
		t.Fatalf("review has %d items for %d questions", len(review.Items), state.Result.Questions)
	}
	right := 0
	for _, it := range review.Items {
		if !it.Saved || it.Prompt == "" || it.CorrectAnswer == "" || len(it.Steps) == 0 || it.TopicName == "" {
			t.Errorf("question %d is missing details: %+v", it.Number, it)
		}
		if it.Correct {
			right++
		}
		switch kind[it.Number] {
		case "dontknow":
			if !it.DontKnow || it.Correct {
				t.Errorf("question %d was \"I don't know\" but shows %+v", it.Number, it)
			}
		case "wrong":
			if it.Correct || !strings.Contains(it.Answer, "12345") {
				t.Errorf("question %d: wrong answer shown as %q, correct=%v", it.Number, it.Answer, it.Correct)
			}
		case "right":
			if !it.Correct || it.Answer == "" {
				t.Errorf("question %d: right answer shown as %q, correct=%v", it.Number, it.Answer, it.Correct)
			}
		}
	}
	if right != review.Right {
		t.Errorf("right count %d, items say %d", review.Right, right)
	}
	if code := do("GET", base+"/assessments/5", "", nil); code != http.StatusNotFound {
		t.Errorf("missing test: got %d, want 404", code)
	}
}
