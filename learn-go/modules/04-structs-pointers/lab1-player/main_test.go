package main

import "testing"

func TestNewPlayer(t *testing.T) {
	p := NewPlayer("Ada")
	if p == nil {
		t.Fatal("NewPlayer returned nil")
	}
	if want := (Player{Name: "Ada", Tokens: 3}); *p != want {
		t.Errorf("got %+v, want %+v", *p, want)
	}
}

func TestAddTokens(t *testing.T) {
	p := Player{Name: "Ada", Tokens: 1}
	p.AddTokens(4)
	if p.Tokens != 5 {
		t.Errorf("1 token plus 4 more: the player has %d, want 5 (is the method changing a copy?)", p.Tokens)
	}
}

func TestSpend(t *testing.T) {
	p := Player{Name: "Ada", Tokens: 1}
	if !p.Spend() {
		t.Error("Spend() with 1 token returned false, want true")
	}
	if p.Tokens != 0 {
		t.Errorf("after spending the only token the player has %d, want 0", p.Tokens)
	}
	if p.Spend() {
		t.Error("Spend() with 0 tokens returned true, want false")
	}
	if p.Tokens != 0 {
		t.Errorf("a failed Spend changed the balance to %d, want 0", p.Tokens)
	}
}

func TestGiveTickets(t *testing.T) {
	tests := []struct {
		name           string
		n              int
		ok             bool
		adaHas, boWill int
	}{
		{"some", 30, true, 70, 35},
		{"all", 100, true, 0, 105},
		{"too many", 101, false, 100, 5},
		{"none", 0, false, 100, 5},
		{"negative (stealing!)", -5, false, 100, 5},
	}
	for _, tt := range tests {
		ada := &Player{Name: "Ada", Tickets: 100}
		bo := &Player{Name: "Bo", Tickets: 5}
		ok := ada.GiveTickets(bo, tt.n)
		if ok != tt.ok || ada.Tickets != tt.adaHas || bo.Tickets != tt.boWill {
			t.Errorf("%s: GiveTickets(bo, %d) = %t, Ada has %d, Bo has %d; want %t, %d, %d",
				tt.name, tt.n, ok, ada.Tickets, bo.Tickets, tt.ok, tt.adaHas, tt.boWill)
		}
	}
}
