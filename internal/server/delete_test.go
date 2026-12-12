package server

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BosBJJ/infinitutor/internal/store"
)

func TestDeleteUserRemovesProfileForGood(t *testing.T) {
	path := filepath.Join(t.TempDir(), "store.json")
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	h := New(st).Routes()
	do := func(method, url, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, url, strings.NewReader(body)))
		return w
	}
	created := do("POST", "/api/users", `{"name":"Done Studying"}`)
	if created.Code != http.StatusOK && created.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", created.Code, created.Body)
	}
	var id string
	for k := range st.Users {
		id = k
	}
	if w := do("DELETE", "/api/users/"+id, ""); w.Code != http.StatusNoContent {
		t.Fatalf("delete: %d %s", w.Code, w.Body)
	}
	if w := do("GET", "/api/users/"+id, ""); w.Code != http.StatusNotFound {
		t.Errorf("profile still there after delete: %d", w.Code)
	}
	// the deletion is saved to disk, not just dropped from memory
	reopened, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(reopened.Users) != 0 {
		t.Errorf("saved file still has %d profiles", len(reopened.Users))
	}
	if w := do("DELETE", "/api/users/"+id, ""); w.Code != http.StatusNotFound {
		t.Errorf("deleting a missing profile: got %d, want 404", w.Code)
	}
}
