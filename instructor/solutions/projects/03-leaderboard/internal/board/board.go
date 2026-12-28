// Package board keeps the arcade's scores in memory and in a file.
package board

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"slices"
	"sync"
)

// ErrInvalid means that a score breaks the rules.
var ErrInvalid = errors.New("invalid score")

// Score is one finished game.
type Score struct {
	Player string `json:"player"`
	Game   string `json:"game"`
	Points int    `json:"points"`
}

// Validate returns nil, or an error that wraps ErrInvalid.
func (s Score) Validate() error {
	switch {
	case s.Player == "":
		return fmt.Errorf("%w: player is missing", ErrInvalid)
	case s.Game == "":
		return fmt.Errorf("%w: game is missing", ErrInvalid)
	case s.Points < 0:
		return fmt.Errorf("%w: points can't be negative", ErrInvalid)
	}
	return nil
}

// Game sums up all the scores of one game.
type Game struct {
	Name  string `json:"name"`
	Plays int    `json:"plays"`
	Best  int    `json:"best"`
}

// Board is safe to use from many goroutines.
type Board struct {
	path string

	mu     sync.Mutex // guards scores and the file
	scores []Score    // oldest first
}

// Open loads the board from a file. A missing file is an empty board.
func Open(path string) (*Board, error) {
	b := &Board{path: path}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return b, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open board: %w", err)
	}
	if err := json.Unmarshal(data, &b.scores); err != nil {
		return nil, fmt.Errorf("open board %s: %w", path, err)
	}
	return b, nil
}

// Add stores a score and returns its rank within its game. If it can't be saved,
// it isn't added.
func (b *Board) Add(s Score) (rank int, err error) {
	if err := s.Validate(); err != nil {
		return 0, err
	}

	b.mu.Lock()
	defer b.mu.Unlock()
	next := append(b.scores, s)
	if err := save(b.path, next); err != nil {
		return 0, err
	}
	b.scores = next

	rank = 1
	for _, old := range b.scores[:len(b.scores)-1] {
		if old.Game == s.Game && old.Points >= s.Points {
			rank++
		}
	}
	return rank, nil
}

// save writes to a temporary file first, so a crash can't leave half a board.
func save(path string, scores []Score) error {
	data, err := json.Marshal(scores)
	if err != nil {
		return fmt.Errorf("save board: %w", err)
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("save board: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("save board: %w", err)
	}
	return nil
}

// Top returns the n best scores, best first. An empty game means all games.
func (b *Board) Top(game string, n int) []Score {
	b.mu.Lock()
	top := []Score{}
	for _, s := range b.scores {
		if game == "" || s.Game == game {
			top = append(top, s)
		}
	}
	b.mu.Unlock()

	// Stable, so the earlier of two equal scores stays first.
	slices.SortStableFunc(top, func(x, y Score) int { return cmp.Compare(y.Points, x.Points) })
	return top[:min(n, len(top))]
}

// Games returns a summary of every game, in alphabetical order.
func (b *Board) Games() []Game {
	b.mu.Lock()
	byName := map[string]Game{}
	for _, s := range b.scores {
		g := byName[s.Game]
		byName[s.Game] = Game{Name: s.Game, Plays: g.Plays + 1, Best: max(g.Best, s.Points)}
	}
	b.mu.Unlock()

	games := make([]Game, 0, len(byName))
	for _, name := range slices.Sorted(maps.Keys(byName)) {
		games = append(games, byName[name])
	}
	return games
}
