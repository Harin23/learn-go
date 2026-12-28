package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"slices"
	"sync"
	"time"
)

// Game is one cabinet. Tokens is what a play costs.
type Game struct {
	Name   string `json:"name"`
	Tokens int    `json:"tokens"`
}

// Arcade holds the games and serves the API.
type Arcade struct {
	mu    sync.Mutex // guards games
	games map[string]Game
}

// NewArcade returns an arcade with these games already in it.
func NewArcade(games ...Game) *Arcade {
	a := &Arcade{games: map[string]Game{}}
	for _, g := range games {
		a.games[g.Name] = g
	}
	return a
}

// Routes returns the API. The table in README.md says what each route does.
func (a *Arcade) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /games", a.list)
	mux.HandleFunc("GET /games/{name}", a.get)
	mux.HandleFunc("POST /games", a.add)
	return mux
}

func (a *Arcade) list(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	games := make([]Game, 0, len(a.games))
	for _, g := range a.games {
		games = append(games, g)
	}
	a.mu.Unlock()

	slices.SortFunc(games, func(x, y Game) int { return cmp.Compare(x.Name, y.Name) })
	writeJSON(w, http.StatusOK, games)
}

func (a *Arcade) get(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	g, ok := a.games[r.PathValue("name")]
	a.mu.Unlock()

	if !ok {
		writeError(w, http.StatusNotFound, "no such game")
		return
	}
	writeJSON(w, http.StatusOK, g)
}

func (a *Arcade) add(w http.ResponseWriter, r *http.Request) {
	var g Game
	if err := json.NewDecoder(r.Body).Decode(&g); err != nil {
		writeError(w, http.StatusBadRequest, "that isn't valid JSON for a game")
		return
	}
	if g.Name == "" {
		writeError(w, http.StatusBadRequest, "a game needs a name")
		return
	}

	a.mu.Lock()
	_, exists := a.games[g.Name]
	if !exists {
		a.games[g.Name] = g
	}
	a.mu.Unlock()

	if exists {
		writeError(w, http.StatusConflict, "that game already exists")
		return
	}
	writeJSON(w, http.StatusCreated, g)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Println("write response:", err) // too late to tell the client
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// LogRequests is middleware. For each request it writes one line to out, with the
// method and path, like "GET /games". Then it passes the request to next.
func LogRequests(out io.Writer, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(out, r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func main() {
	arcade := NewArcade(Game{"Burrow Blaster", 1}, Game{"Acorn Drop", 1})
	srv := &http.Server{
		Addr:              "localhost:8080",
		Handler:           LogRequests(os.Stdout, arcade.Routes()),
		ReadHeaderTimeout: 5 * time.Second,
	}
	fmt.Println("open for business: http://localhost:8080/games (Ctrl+C to stop)")
	log.Fatal(srv.ListenAndServe())
}
