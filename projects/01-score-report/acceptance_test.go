package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// These tests build your program and run it like a user would. They don't care how
// the code inside is organised.

// report runs the program and returns its output, with extra spaces removed.
func report(t *testing.T, input string, args ...string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "report.exe")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("doesn't build:\n%s", out)
	}
	cmd := exec.Command(bin, args...)
	cmd.Stdin = strings.NewReader(input)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the program failed: %v\n%s", err, out)
	}
	var lines []string
	for line := range strings.SplitSeq(string(out), "\n") {
		lines = append(lines, strings.Join(strings.Fields(line), " "))
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

// section returns the lines under a heading, up to the next empty line.
func section(t *testing.T, report, heading string) string {
	t.Helper()
	_, rest, found := strings.Cut(report+"\n\n", heading+"\n")
	if !found {
		t.Fatalf("no line that says %q in:\n%s", heading, report)
	}
	if strings.HasPrefix(rest, "\n") {
		return ""
	}
	body, _, _ := strings.Cut(rest, "\n\n")
	return strings.TrimSpace(body)
}

func check(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got:\n%s\n\nwant:\n%s", got, want)
	}
}

func TestSampleReport(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "monday.txt"))
	if err != nil {
		t.Fatal(err)
	}
	check(t, report(t, string(data)), `GOPHER ARCADE SCORE REPORT

TOP PLAYERS
1. Cleo 1750
2. Ada 1550
3. Bo 760

GAMES
Acorn Drop: 3 plays, best 900 by Ada
Burrow Blaster: 2 plays, best 1100 by Cleo
Tunnel Racer: 2 plays, best 650 by Ada

Skipped 2 bad lines`)
}

func TestTopPlayers(t *testing.T) {
	out := report(t, "Zoe,G,50\nBo,G,30\nAda,G,50\nBo,H,20\nMax,G,-5\n")
	check(t, section(t, out, "TOP PLAYERS"), "1. Ada 50\n2. Bo 50\n3. Zoe 50")
}

func TestGames(t *testing.T) {
	out := report(t, "Zoe,Pong,-9\nAda,Pong,-3\nBo,Pong,-3\nBo,Maze,7\n")
	check(t, section(t, out, "GAMES"), "Maze: 1 plays, best 7 by Bo\nPong: 3 plays, best -3 by Ada")
}

func TestBadLines(t *testing.T) {
	out := report(t, strings.Join([]string{
		"Ada,Pong,10", "", "   ",
		"Ada,Pong", "Ada,Pong,10,extra", ",Pong,10", "Ada, ,10", "Ada,Pong,ten", "Ada,Pong,1.5", "hello",
	}, "\n"))
	if !strings.HasSuffix(out, "Skipped 7 bad lines") {
		t.Errorf("the report should end with \"Skipped 7 bad lines\", got:\n%s", out)
	}
	check(t, section(t, out, "TOP PLAYERS"), "1. Ada 10")
}

func TestTopFlag(t *testing.T) {
	input := "A,G,1\nB,G,2\nC,G,3\nD,G,4\nE,G,5\n"
	check(t, section(t, report(t, input, "-top", "1"), "TOP PLAYERS"), "1. E 5")
	check(t, section(t, report(t, input, "-top", "99"), "TOP PLAYERS"), "1. E 5\n2. D 4\n3. C 3\n4. B 2\n5. A 1")
}

func TestNoScores(t *testing.T) {
	out := report(t, "")
	check(t, section(t, out, "TOP PLAYERS"), "")
	check(t, section(t, out, "GAMES"), "")
	if !strings.HasSuffix(out, "Skipped 0 bad lines") {
		t.Errorf("the report should end with \"Skipped 0 bad lines\", got:\n%s", out)
	}
}
