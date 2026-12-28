package board

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"
)

func open(t *testing.T, path string) *Board {
	t.Helper()
	b, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return b
}

func TestAddRanksWithinGame(t *testing.T) {
	b := open(t, filepath.Join(t.TempDir(), "b.json"))
	for _, tt := range []struct {
		score Score
		rank  int
	}{
		{Score{"Ada", "Pong", 50}, 1},
		{Score{"Bo", "Maze", 10}, 1},
		{Score{"Bo", "Pong", 50}, 2}, // equal scores: the earlier one is ahead
		{Score{"Cy", "Pong", 99}, 1},
	} {
		if rank, err := b.Add(tt.score); rank != tt.rank || err != nil {
			t.Errorf("Add(%v) = %d, %v, want %d, <nil>", tt.score, rank, err, tt.rank)
		}
	}
}

func TestAddInvalid(t *testing.T) {
	b := open(t, filepath.Join(t.TempDir(), "b.json"))
	for _, s := range []Score{{"", "Pong", 1}, {"Ada", "", 1}, {"Ada", "Pong", -1}} {
		if _, err := b.Add(s); !errors.Is(err, ErrInvalid) {
			t.Errorf("Add(%v) error = %v, want %v", s, err, ErrInvalid)
		}
	}
	if got := b.Top("", 10); len(got) != 0 {
		t.Errorf("invalid scores were stored: %v", got)
	}
}

func TestFailedSaveChangesNothing(t *testing.T) {
	b := open(t, filepath.Join(t.TempDir(), "no", "folder", "b.json"))
	if _, err := b.Add(Score{"Ada", "Pong", 1}); err == nil {
		t.Fatal("Add should fail when the file can't be written")
	}
	if got := b.Top("", 10); len(got) != 0 {
		t.Errorf("an unsaved score was kept: %v", got)
	}
}

func TestReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "b.json")
	b := open(t, path)
	want := []Score{{"Ada", "Pong", 5}, {"Bo", "Pong", 3}}
	for _, s := range want {
		if _, err := b.Add(s); err != nil {
			t.Fatal(err)
		}
	}
	if got := open(t, path).Top("Pong", 10); !slices.Equal(got, want) {
		t.Errorf("after reopening: %v, want %v", got, want)
	}
}
