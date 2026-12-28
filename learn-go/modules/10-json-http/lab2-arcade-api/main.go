package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

// Game is one cabinet. Tokens is what a play costs.
type Game struct {
	Name   string `json:"name"`
	Tokens int    `json:"tokens"`
}

// Arcade holds the games and serves the API.
type Arcade struct {
	// TODO: handlers run at the same time, so games needs a guard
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
	// TODO: add three routes. Each handler can be a method on *Arcade.
	return mux
}

// TODO: write your handlers here. Tip: start with a helper that writes any value
// as JSON with a given status.

// LogRequests is middleware. For each request it writes one line to out, with the
// method and path, like "GET /games". Then it passes the request to next.
func LogRequests(out io.Writer, next http.Handler) http.Handler {
	// TODO
	return next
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
