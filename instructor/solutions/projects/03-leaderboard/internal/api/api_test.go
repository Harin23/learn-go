package api

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"example.com/learngo/projects/03-leaderboard/internal/board"
)

func TestStatusCodes(t *testing.T) {
	b, err := board.Open(filepath.Join(t.TempDir(), "b.json"))
	if err != nil {
		t.Fatal(err)
	}
	h := New(b)
	tests := []struct {
		name, method, path, body string
		want                     int
	}{
		{"add", "POST", "/scores", `{"player":"Ada","game":"Pong","points":5}`, http.StatusCreated},
		{"broken JSON", "POST", "/scores", `{`, http.StatusBadRequest},
		{"no player", "POST", "/scores", `{"game":"Pong","points":5}`, http.StatusBadRequest},
		{"list", "GET", "/scores", "", http.StatusOK},
		{"bad top", "GET", "/scores?top=0", "", http.StatusBadRequest},
		{"wrong path", "GET", "/nope", "", http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))
			if rec.Code != tt.want {
				t.Errorf("%s %s = %d, want %d (%s)", tt.method, tt.path, rec.Code, tt.want, rec.Body)
			}
		})
	}
}
