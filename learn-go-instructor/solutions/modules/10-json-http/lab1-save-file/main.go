package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// Score is one line on the board. In JSON it looks like this:
//
//	{"player": "Ada", "game": "Acorn Drop", "points": 900}
type Score struct {
	Player string `json:"player"`
	Game   string `json:"game"`
	Points int    `json:"points"`
}

// Save writes the scores to a file as a JSON array, replacing what was there. With
// no scores, the file contains an empty array, not null.
func Save(path string, scores []Score) error {
	if scores == nil {
		scores = []Score{}
	}
	data, err := json.MarshalIndent(scores, "", "  ")
	if err != nil {
		return fmt.Errorf("save scores: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("save scores: %w", err)
	}
	return nil
}

// Load reads scores saved by Save. If the file doesn't exist, that's not an error:
// it returns no scores and nil. Any other problem is returned, wrapped.
func Load(path string) ([]Score, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load scores: %w", err)
	}
	var scores []Score
	if err := json.Unmarshal(data, &scores); err != nil {
		return nil, fmt.Errorf("load scores from %s: %w", path, err)
	}
	return scores, nil
}

func main() {
	const path = "savefile.json"
	scores, err := Load(path)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("scores from last time:", len(scores))

	scores = append(scores, Score{Player: "Ada", Game: "Acorn Drop", Points: 100 * (len(scores) + 1)})
	if err := Save(path, scores); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("added one. Run this again, and look inside", path)
}
