package main

import (
	"strings"
	"testing"
)

func TestJudge(t *testing.T) {
	tests := []struct {
		secret, guess int
		hint          string
		correct       bool
	}{
		{50, 10, "too low", false},
		{50, 90, "too high", false},
		{50, 50, "correct", true},
	}
	for _, tt := range tests {
		hint, correct := Judge(tt.secret, tt.guess)
		if hint != tt.hint || correct != tt.correct {
			t.Errorf("Judge(%d, %d) = %q, %t, want %q, %t", tt.secret, tt.guess, hint, correct, tt.hint, tt.correct)
		}
	}
}

func TestPlay(t *testing.T) {
	tests := []struct {
		name    string
		guesses []int
		used    int
		won     bool
	}{
		{"first try", []int{42}, 1, true},
		{"third try", []int{50, 25, 42}, 3, true},
		{"stops after a win", []int{42, 1, 2}, 1, true},
		{"right on the last guess", []int{1, 2, 3, 4, 42}, 5, true},
		{"sixth guess is too late", []int{1, 2, 3, 4, 5, 42}, 5, false},
		{"walked away", []int{1, 2}, 2, false},
	}
	for _, tt := range tests {
		used, won := Play(42, tt.guesses...)
		if used != tt.used || won != tt.won {
			t.Errorf("%s: Play(42, %v) = %d, %t, want %d, %t", tt.name, tt.guesses, used, won, tt.used, tt.won)
		}
	}
}

func TestNewCounter(t *testing.T) {
	a, b := NewCounter(), NewCounter()
	a()
	a()
	if got := a(); got != 3 {
		t.Errorf("third call returned %d, want 3", got)
	}
	if got := b(); got != 1 {
		t.Errorf("a second counter started at %d, want 1 (counters must not share)", got)
	}
}

func TestRunRound(t *testing.T) {
	run := func(crash bool) (log string) {
		var lines []string
		defer func() {
			if r := recover(); crash && r == nil {
				t.Error("RunRound hid the panic: just clean up and let it continue")
			}
			log = strings.Join(lines, ", ")
		}()
		RunRound(func(m string) { lines = append(lines, m) }, func() {
			lines = append(lines, "playing")
			if crash {
				panic("tilt!")
			}
		})
		return ""
	}
	want := "lights on, playing, lights off"
	if got := run(false); got != want {
		t.Errorf("normal round logged %q, want %q", got, want)
	}
	if got := run(true); got != want {
		t.Errorf("crashed round logged %q, want %q", got, want)
	}
}
