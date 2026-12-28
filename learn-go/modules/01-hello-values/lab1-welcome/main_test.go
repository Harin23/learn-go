package main

import "testing"

// These tests belong to the course, so please don't edit them. Module 7 explains
// how they work. For now, "want" is the right answer and "got" is yours.

func TestGreeting(t *testing.T) {
	tests := []struct{ name, want string }{
		{"Ada", "Welcome to the Gopher Arcade, Ada!"},
		{"Grace Hopper", "Welcome to the Gopher Arcade, Grace Hopper!"},
		{"", "Welcome to the Gopher Arcade, player one!"},
	}
	for _, tt := range tests {
		if got := Greeting(tt.name); got != tt.want {
			t.Errorf("Greeting(%q)\n got %q\nwant %q", tt.name, got, tt.want)
		}
	}
}

func TestMarquee(t *testing.T) {
	tests := []struct{ title, want string }{
		{"Acorn Drop!", "***************\n* ACORN DROP! *\n***************"},
		{"go", "******\n* GO *\n******"},
	}
	for _, tt := range tests {
		if got := Marquee(tt.title); got != tt.want {
			t.Errorf("Marquee(%q)\n got:\n%s\nwant:\n%s", tt.title, got, tt.want)
		}
	}
}

func TestPlayerCard(t *testing.T) {
	if got, want := PlayerCard("Ada", 3, 1.5, true), "Ada | level 3 | $1.50 | vip: true"; got != want {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
	if got, want := PlayerCard("Bo", 12, 0, false), "Bo | level 12 | $0.00 | vip: false"; got != want {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
}
