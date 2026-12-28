package main

import "testing"

func TestTicketsFor(t *testing.T) {
	tests := []struct {
		score   int
		tickets int
		jackpot bool
	}{
		{0, 0, false},
		{99, 0, false},
		{100, 5, false},
		{499, 5, false},
		{500, 12, false},
		{776, 12, false},
		{777, 100, true},
		{999, 12, false},
		{1000, 25, false},
		{1554, 100, true},
		{-777, 0, false},
	}
	for _, tt := range tests {
		tickets, jackpot := TicketsFor(tt.score)
		if tickets != tt.tickets || jackpot != tt.jackpot {
			t.Errorf("TicketsFor(%d) = %d, %t, want %d, %t", tt.score, tickets, jackpot, tt.tickets, tt.jackpot)
		}
	}
}

func TestCountdown(t *testing.T) {
	tests := []struct {
		from int
		want string
	}{
		{3, "3... 2... 1... GO!"},
		{1, "1... GO!"},
		{0, "GO!"},
	}
	for _, tt := range tests {
		if got := Countdown(tt.from); got != tt.want {
			t.Errorf("Countdown(%d) = %q, want %q", tt.from, got, tt.want)
		}
	}
}

func TestTotalTickets(t *testing.T) {
	if got := TotalTickets(5, 12, 100); got != 117 {
		t.Errorf("TotalTickets(5, 12, 100) = %d, want 117", got)
	}
	if got := TotalTickets(); got != 0 {
		t.Errorf("TotalTickets() = %d, want 0", got)
	}
}
