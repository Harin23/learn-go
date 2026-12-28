package main

import "testing"

func TestTokensForAndChange(t *testing.T) {
	tests := []struct{ cents, tokens, change int }{
		{100, 4, 0},
		{1090, 43, 15},
		{24, 0, 24},
		{0, 0, 0},
	}
	for _, tt := range tests {
		if got := TokensFor(tt.cents); got != tt.tokens {
			t.Errorf("TokensFor(%d) = %d, want %d", tt.cents, got, tt.tokens)
		}
		if got := Change(tt.cents); got != tt.change {
			t.Errorf("Change(%d) = %d, want %d", tt.cents, got, tt.change)
		}
	}
}

func TestAverageScore(t *testing.T) {
	tests := []struct {
		total, games int
		want         float64
	}{
		{7, 2, 3.5},
		{1337, 4, 334.25},
		{10, 5, 2},
		{0, 0, 0},
	}
	for _, tt := range tests {
		if got := AverageScore(tt.total, tt.games); got != tt.want {
			t.Errorf("AverageScore(%d, %d) = %v, want %v", tt.total, tt.games, got, tt.want)
		}
	}
}

func TestPriceLabel(t *testing.T) {
	tests := []struct {
		cents int
		want  string
	}{
		{1205, "$12.05"},
		{5, "$0.05"},
		{100, "$1.00"},
		{99999, "$999.99"},
	}
	for _, tt := range tests {
		if got := PriceLabel(tt.cents); got != tt.want {
			t.Errorf("PriceLabel(%d) = %q, want %q", tt.cents, got, tt.want)
		}
	}
}
