package main

import (
	"maps"
	"testing"
)

func TestCountPlays(t *testing.T) {
	got := CountPlays([]string{"Acorn Drop", "Pong", "Acorn Drop"})
	want := map[string]int{"Acorn Drop": 2, "Pong": 1}
	if !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	empty := CountPlays(nil)
	if empty == nil {
		t.Fatal("CountPlays(nil) returned a nil map: writing to it would panic")
	}
	if len(empty) != 0 {
		t.Errorf("CountPlays(nil) = %v, want an empty map", empty)
	}
}

func TestMostPlayed(t *testing.T) {
	if game, ok := MostPlayed(map[string]int{"A": 1, "B": 5, "C": 3}); game != "B" || !ok {
		t.Errorf("clear winner: got %q, %t, want \"B\", true", game, ok)
	}
	if game, ok := MostPlayed(nil); game != "" || ok {
		t.Errorf("no counts: got %q, %t, want \"\", false", game, ok)
	}
	if game, ok := MostPlayed(map[string]int{"A": 0}); game != "A" || !ok {
		t.Errorf("a game with 0 plays: got %q, %t, want \"A\", true", game, ok)
	}
	// Map order is random, so repeat the tie many times.
	tied := map[string]int{"Zed": 4, "Bop": 4, "Mole": 4, "Ant": 1}
	for range 200 {
		if game, _ := MostPlayed(tied); game != "Bop" {
			t.Fatalf("tie: got %q, want \"Bop\" every time (first alphabetically)", game)
		}
	}
}

func TestInitials(t *testing.T) {
	tests := []struct{ name, want string }{
		{"gopher", "GOP"},
		{"Ada", "ADA"},
		{"Bo", "BO-"},
		{"", "---"},
		{"åsa", "ÅSA"},
		{"🎮 fan", "🎮 F"},
		{"żółw", "ŻÓŁ"},
	}
	for _, tt := range tests {
		if got := Initials(tt.name); got != tt.want {
			t.Errorf("Initials(%q) = %q, want %q", tt.name, got, tt.want)
		}
	}
}
