package main

import "testing"

func TestGames(t *testing.T) {
	want := []struct {
		name  string
		skill int
		score int
	}{
		{"Pinball", 2, 250},
		{"Racer", 2, 440},
		{"Trivia: Snacks", 2, 20},
	}
	games := Cabinets()
	if len(games) != len(want) {
		t.Fatalf("Cabinets() has %d games, want %d (did you uncomment Racer and Trivia?)", len(games), len(want))
	}
	for i, w := range want {
		if got := games[i].Name(); got != w.name {
			t.Errorf("game %d is called %q, want %q", i, got, w.name)
		}
		if got := games[i].Play(w.skill); got != w.score {
			t.Errorf("%s.Play(%d) = %d, want %d", w.name, w.skill, got, w.score)
		}
	}
	if got := games[2].Play(99); got != 50 {
		t.Errorf("Trivia only has 5 questions, so Play(99) should be 50, got %d", got)
	}
}

// coinFlip is a game your code has never seen.
type coinFlip struct {
	name  string
	score int
	plays int
}

func (c *coinFlip) Name() string { return c.name }
func (c *coinFlip) Play(int) int { c.plays++; return c.score }

func TestTournament(t *testing.T) {
	name, score := Tournament([]Game{
		&coinFlip{name: "low", score: 1},
		&coinFlip{name: "first", score: 9},
		&coinFlip{name: "second", score: 9},
	}, 1)
	if name != "first" || score != 9 {
		t.Errorf("got %q, %d, want \"first\", 9 (the earlier game wins a tie)", name, score)
	}
	name, score = Tournament([]Game{&coinFlip{name: "ouch", score: -5}, &coinFlip{name: "worse", score: -8}}, 1)
	if name != "ouch" || score != -5 {
		t.Errorf("negative scores: got %q, %d, want \"ouch\", -5", name, score)
	}
	if name, score = Tournament(nil, 1); name != "" || score != 0 {
		t.Errorf("no games: got %q, %d, want \"\", 0", name, score)
	}
}

func TestTournamentAcceptsAnyGame(t *testing.T) {
	mystery := &coinFlip{name: "Mystery", score: 1_000_000}
	name, _ := Tournament(append(Cabinets(), mystery), 3)
	if name != "Mystery" {
		t.Errorf("winner is %q, want \"Mystery\"", name)
	}
	if mystery.plays != 1 {
		t.Errorf("Mystery was played %d times, want exactly 1", mystery.plays)
	}
}
