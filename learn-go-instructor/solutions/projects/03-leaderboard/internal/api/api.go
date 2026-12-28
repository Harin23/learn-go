// Package api serves a board over HTTP.
package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"example.com/learngo/projects/03-leaderboard/internal/board"
	"example.com/learngo/projects/03-leaderboard/web"
)

const defaultTop = 10

type api struct {
	board *board.Board
}

// New returns the handler for the whole site.
func New(b *board.Board) http.Handler {
	a := &api{board: b}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", page)
	mux.HandleFunc("POST /scores", a.addScore)
	mux.HandleFunc("GET /scores", a.topScores)
	mux.HandleFunc("GET /games", a.games)
	return mux
}

func page(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if _, err := w.Write(web.Page); err != nil {
		log.Println("send page:", err)
	}
}

func (a *api) addScore(w http.ResponseWriter, r *http.Request) {
	var s board.Score
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&s); err != nil {
		writeError(w, http.StatusBadRequest, "the body must be a score in JSON")
		return
	}
	rank, err := a.board.Add(s)
	if errors.Is(err, board.ErrInvalid) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		log.Println("add score:", err) // the details are for us, not for the client
		writeError(w, http.StatusInternalServerError, "couldn't save the score")
		return
	}
	writeJSON(w, http.StatusCreated, struct {
		board.Score
		Rank int `json:"rank"`
	}{s, rank})
}

func (a *api) topScores(w http.ResponseWriter, r *http.Request) {
	top := defaultTop
	if text := r.URL.Query().Get("top"); text != "" {
		n, err := strconv.Atoi(text)
		if err != nil || n < 1 {
			writeError(w, http.StatusBadRequest, "top must be a whole number from 1 up")
			return
		}
		top = n
	}
	writeJSON(w, http.StatusOK, a.board.Top(r.URL.Query().Get("game"), top))
}

func (a *api) games(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.board.Games())
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Println("write response:", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
