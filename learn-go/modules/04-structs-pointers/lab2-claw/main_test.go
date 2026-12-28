package main

import (
	"fmt"
	"slices"
	"testing"
)

func newMachine(s State, pos int) *Machine {
	return &Machine{State: s, Pos: pos, Prizes: []string{"sock", "gopher", "", "yo-yo"}}
}

func TestStateString(t *testing.T) {
	for s, want := range map[State]string{Idle: "idle", Ready: "ready", State(42): "unknown"} {
		if got := fmt.Sprint(s); got != want {
			t.Errorf("state %d prints as %q, want %q", int(s), got, want)
		}
	}
}

func TestInsertCoin(t *testing.T) {
	m := newMachine(Idle, 3)
	if !m.InsertCoin() || m.State != Ready {
		t.Errorf("a coin in an idle machine should return true and make it ready, but the state is %d", m.State)
	}
	if m.Pos != 0 {
		t.Errorf("a new turn should start at slot 0, but the claw is at %d", m.Pos)
	}
	m.Pos = 2
	if m.InsertCoin() || m.State != Ready || m.Pos != 2 {
		t.Error("a second coin during a turn should return false and change nothing")
	}
}

func TestMove(t *testing.T) {
	tests := []struct {
		name             string
		state            State
		from, delta, end int
	}{
		{"right", Ready, 0, 1, 1},
		{"left", Ready, 2, -1, 1},
		{"stops at the right wall", Ready, 3, 1, 3},
		{"stops at the left wall", Ready, 0, -1, 0},
		{"a big jump stops at the wall", Ready, 1, 100, 3},
		{"not paid for", Idle, 1, 1, 1},
	}
	for _, tt := range tests {
		m := newMachine(tt.state, tt.from)
		m.Move(tt.delta)
		if m.Pos != tt.end {
			t.Errorf("%s: from slot %d, Move(%d) ended at %d, want %d", tt.name, tt.from, tt.delta, m.Pos, tt.end)
		}
	}
}

func TestGrab(t *testing.T) {
	m := newMachine(Ready, 1)
	if prize, ok := m.Grab(); prize != "gopher" || !ok {
		t.Errorf("Grab over the gopher = %q, %t, want \"gopher\", true", prize, ok)
	}
	if m.State != Idle {
		t.Error("the turn should end after a grab")
	}
	if want := []string{"sock", "", "", "yo-yo"}; !slices.Equal(m.Prizes, want) {
		t.Errorf("prizes left: %q, want %q", m.Prizes, want)
	}

	m = newMachine(Ready, 2)
	if prize, ok := m.Grab(); prize != "" || ok || m.State != Idle {
		t.Errorf("Grab over an empty slot = %q, %t (state %d), want \"\", false, and the turn over", prize, ok, m.State)
	}

	m = newMachine(Idle, 0)
	if prize, ok := m.Grab(); prize != "" || ok || m.Prizes[0] != "sock" {
		t.Error("Grab without paying should do nothing")
	}
}
