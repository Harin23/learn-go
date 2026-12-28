package main

import (
	"errors"
	"slices"
	"testing"
)

func TestMoveNoWay(t *testing.T) {
	g := NewGame()
	if _, err := g.move("up"); !errors.Is(err, ErrNoWay) {
		t.Errorf("move(up) error = %v, want %v", err, ErrNoWay)
	}
	if g.here.Name != "Lobby" {
		t.Errorf("a failed move put the player in %s", g.here.Name)
	}
}

func TestTakeMovesTheItem(t *testing.T) {
	g := NewGame()
	if _, err := g.take("flashlight"); err != nil {
		t.Fatalf("take(flashlight): %v", err)
	}
	if !slices.Contains(g.bag, "flashlight") || slices.Contains(g.here.Items, "flashlight") {
		t.Errorf("bag %v, room %v: the flashlight should be in the bag only", g.bag, g.here.Items)
	}
}

func TestDoorNeedsPower(t *testing.T) {
	g := NewGame()
	if _, err := g.move("south"); !errors.Is(err, ErrLocked) {
		t.Errorf("without power: error = %v, want %v", err, ErrLocked)
	}
	g.powerOn = true
	if _, err := g.move("south"); err != nil || !g.Over() {
		t.Errorf("with power: error = %v, over = %t, want <nil>, true", err, g.Over())
	}
}

func TestEveryExitLeadsSomewhere(t *testing.T) {
	g := NewGame()
	for name, room := range g.rooms {
		for direction, next := range room.Exits {
			if g.rooms[next] == nil {
				t.Errorf("%s: %s leads to %q, which doesn't exist", name, direction, next)
			}
		}
	}
}
