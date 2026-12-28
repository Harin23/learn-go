package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
)

// call sends one request to a handler and decodes the JSON response into out.
func call(t *testing.T, h http.Handler, method, path, body string, out any) int {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("%s %s: Content-Type is %q, want application/json", method, path, ct)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
		t.Errorf("%s %s: the body isn't the JSON we expected (%v): %q", method, path, err, rec.Body)
	}
	return rec.Code
}

type problem struct {
	Error string `json:"error"`
}

func TestListGames(t *testing.T) {
	h := NewArcade(Game{"Tunnel Racer", 2}, Game{"Acorn Drop", 1}, Game{"Mole Patrol", 1}).Routes()
	var got []Game
	code := call(t, h, "GET", "/games", "", &got)
	want := []Game{{"Acorn Drop", 1}, {"Mole Patrol", 1}, {"Tunnel Racer", 2}}
	if code != 200 || !slices.Equal(got, want) {
		t.Errorf("GET /games = %d %v, want 200 %v", code, got, want)
	}

	var empty []Game
	call(t, NewArcade().Routes(), "GET", "/games", "", &empty)
	if empty == nil {
		t.Error("with no games the response should be [], not null")
	}
}

func TestGetGame(t *testing.T) {
	h := NewArcade(Game{"Acorn Drop", 1}).Routes()
	var got Game
	code := call(t, h, "GET", "/games/"+url.PathEscape("Acorn Drop"), "", &got)
	if want := (Game{"Acorn Drop", 1}); code != 200 || got != want {
		t.Errorf("GET /games/Acorn Drop = %d %v, want 200 %v", code, got, want)
	}
	var p problem
	if code := call(t, h, "GET", "/games/Pong", "", &p); code != 404 || p.Error == "" {
		t.Errorf("GET /games/Pong = %d with error %q, want 404 and a message", code, p.Error)
	}
}

func TestAddGame(t *testing.T) {
	h := NewArcade(Game{"Acorn Drop", 1}).Routes()
	var got Game
	code := call(t, h, "POST", "/games", `{"name":"Pong","tokens":3}`, &got)
	if want := (Game{"Pong", 3}); code != 201 || got != want {
		t.Errorf("POST /games = %d %v, want 201 %v", code, got, want)
	}
	got = Game{}
	if call(t, h, "GET", "/games/Pong", "", &got); got.Tokens != 3 {
		t.Errorf("after adding Pong, GET returned %v", got)
	}

	for _, tt := range []struct {
		name, body string
		code       int
	}{
		{"broken JSON", `{"name":`, 400},
		{"wrong type", `{"name":"X","tokens":"three"}`, 400},
		{"no name", `{"tokens":3}`, 400},
		{"already exists", `{"name":"Acorn Drop","tokens":9}`, 409},
	} {
		var p problem
		if code := call(t, h, "POST", "/games", tt.body, &p); code != tt.code || p.Error == "" {
			t.Errorf("%s: got %d with error %q, want %d and a message", tt.name, code, p.Error, tt.code)
		}
	}
	got = Game{}
	if call(t, h, "GET", "/games/"+url.PathEscape("Acorn Drop"), "", &got); got.Tokens != 1 {
		t.Errorf("a refused POST changed the existing game to %v", got)
	}
}

func TestManyRequests(t *testing.T) {
	h := NewArcade().Routes()
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Go(func() {
			body := fmt.Sprintf(`{"name":"game %02d","tokens":1}`, i)
			h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/games", strings.NewReader(body)))
			h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/games", nil))
		})
	}
	wg.Wait()
	var got []Game
	if call(t, h, "GET", "/games", "", &got); len(got) != 50 {
		t.Errorf("50 games were added at once, but only %d are listed", len(got))
	}
}

func TestLogRequests(t *testing.T) {
	var out bytes.Buffer
	reached := 0
	h := LogRequests(&out, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached++
		w.WriteHeader(http.StatusTeapot)
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("DELETE", "/games/pong?why=broken", nil))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	if want := "DELETE /games/pong\nGET /\n"; out.String() != want {
		t.Errorf("log is %q, want %q", out.String(), want)
	}
	if reached != 2 || rec.Code != http.StatusTeapot {
		t.Errorf("the next handler ran %d times with status %d, want 2 times with 418", reached, rec.Code)
	}
}
