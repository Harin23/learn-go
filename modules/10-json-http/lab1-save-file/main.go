package main

import (
	"fmt"
)

// Score is one line on the board. In JSON it looks like this:
//
//	{"player": "Ada", "game": "Acorn Drop", "points": 900}
type Score struct {
	// TODO: these need tags
	Player string
	Game   string
	Points int
}

// Save writes the scores to a file as a JSON array, replacing what was there. With
// no scores, the file contains an empty array, not null.
func Save(path string, scores []Score) error {
	// TODO
	return nil
}

// Load reads scores saved by Save. If the file doesn't exist, that's not an error:
// it returns no scores and nil. Any other problem is returned, wrapped.
func Load(path string) ([]Score, error) {
	// TODO
	return nil, nil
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
