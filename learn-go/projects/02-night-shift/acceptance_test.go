package main

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// play builds the game, types the commands, and returns one reply per command. The
// first reply is the opening text, before any command. Everything is lower case.
func play(t *testing.T, commands ...string) []string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "night.exe")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("doesn't build:\n%s", out)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin)
	cmd.Stdin = strings.NewReader(strings.Join(commands, "\n") + "\n")
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatal("the game didn't stop at the end of the input")
	}
	if err != nil {
		t.Fatalf("the game crashed: %v\n%s", err, out)
	}
	return strings.Split(strings.ToLower(string(out)), "> ")
}

// expect checks that the reply to one command contains the words. Command 0 is the
// opening text.
func expect(t *testing.T, replies []string, i int, after, words string) {
	t.Helper()
	if i >= len(replies) {
		t.Fatalf("no reply after %q: the game printed the prompt \"> \" %d times", after, len(replies)-1)
	}
	if !strings.Contains(replies[i], words) {
		t.Errorf("after %q the reply should contain %q, got:\n%s", after, words, replies[i])
	}
}

// step is a command and some words that its reply must contain.
type step struct{ command, words string }

func playSteps(t *testing.T, steps ...step) []string {
	t.Helper()
	var commands []string
	for _, s := range steps {
		commands = append(commands, s.command)
	}
	replies := play(t, commands...)
	for i, s := range steps {
		expect(t, replies, i+1, s.command, s.words)
	}
	return replies
}

func TestStart(t *testing.T) {
	replies := play(t, "quit", "look")
	expect(t, replies, 0, "starting", "lobby")
	expect(t, replies, 0, "starting", "flashlight")
	if len(replies) != 2 {
		t.Errorf("after quit the game should stop asking, but it printed the prompt %d times, want 1", len(replies)-1)
	}
}

func TestWalkAround(t *testing.T) {
	playSteps(t,
		step{"go north", "arcade floor"},
		step{"go west", "snack bar"},
		step{"go north", "can't go that way"},
		step{"look", "snack bar"},
		step{"go east", "arcade floor"},
		step{"go east", "workshop"},
		step{"go west", "arcade floor"},
		step{"go south", "lobby"},
	)
}

func TestBadCommands(t *testing.T) {
	playSteps(t,
		step{"dance", "don't understand"},
		step{"", "don't understand"},
		step{"go", "can't go that way"},
		step{"go sideways", "can't go that way"},
		step{"take banana", "no banana here"},
		step{"use banana", "don't have"},
	)
}

func TestItems(t *testing.T) {
	replies := playSteps(t,
		step{"inventory", "empty"},
		step{"take flashlight", "flashlight"},
		step{"inventory", "flashlight"},
		step{"take flashlight", "no flashlight here"},
		step{"use flashlight", "nothing happens"},
		step{"look", "lobby"},
	)
	if strings.Contains(replies[6], "flashlight") {
		t.Errorf("the flashlight was taken, but it's still in the lobby:\n%s", replies[6])
	}
}

func TestDarkWorkshop(t *testing.T) {
	replies := playSteps(t,
		step{"go north", "arcade floor"},
		step{"go east", "too dark"},
		step{"take fuse", "too dark"},
		step{"go west", "arcade floor"},
		step{"go south", "lobby"},
		step{"take flashlight", "flashlight"},
		step{"go north", "arcade floor"},
		step{"go east", "fuse"},
		step{"take fuse", "fuse"},
		step{"inventory", "fuse"},
	)
	if strings.Contains(replies[2], "fuse") {
		t.Errorf("you shouldn't be able to see the fuse in the dark:\n%s", replies[2])
	}
	if strings.Contains(replies[8], "too dark") {
		t.Errorf("it's still too dark with the flashlight:\n%s", replies[8])
	}
}

func TestLockedDoor(t *testing.T) {
	playSteps(t,
		step{"go south", "locked"},
		step{"look", "lobby"},
	)
}

func TestEscape(t *testing.T) {
	replies := playSteps(t,
		step{"take flashlight", "flashlight"},
		step{"go north", "arcade floor"},
		step{"go east", "fuse"},
		step{"take fuse", "fuse"},
		step{"use fuse", "nothing happens"}, // wrong room, and you must keep the fuse
		step{"go west", "arcade floor"},
		step{"use fuse", ""},
		step{"use fuse", "don't have"}, // it's in the fuse box now
		step{"go south", "lobby"},
		step{"go south", "you escaped"},
	)
	if len(replies) != 11 {
		t.Errorf("the game should end when you escape, but it kept asking for commands")
	}
}
