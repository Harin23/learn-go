# Project 1: Score Report

**After:** Module 3 · **Time:** about 2 hours · **Uses:** loops, functions, slices, maps, strings

The boss wants a report on one page every morning. The machines dump their scores as lines of text. You'll write a command-line program that reads them and prints the report. It's the first program here that's all yours: there's no function list to fill in.

```bash
go run ./projects/01-score-report < projects/01-score-report/testdata/monday.txt
```

## What it does

It reads lines from standard input. Each good line is `player,game,points`, and spaces around each part don't matter. For the sample file it prints exactly this (the grader treats several spaces as one, so line up the columns however you like):

```text
GOPHER ARCADE SCORE REPORT

TOP PLAYERS
1. Cleo 1750
2. Ada 1550
3. Bo 760

GAMES
Acorn Drop: 3 plays, best 900 by Ada
Burrow Blaster: 2 plays, best 1100 by Cleo
Tunnel Racer: 2 plays, best 650 by Ada

Skipped 2 bad lines
```

## The rules

1. **Top players** ranks players by their **total** points, highest first. Ties go in alphabetical order. Show 3 players, unless the `-top` flag says otherwise.
2. **Games** are in alphabetical order. If two players share the best score, the one who got it first is named.
3. A line is **bad** if it doesn't have exactly three parts, if the player or game is empty, or if the points aren't a whole number. Bad lines are skipped and counted. Always print the last line, even for `Skipped 0 bad lines`.
4. Empty lines are ignored, and aren't bad.
5. With no scores at all, both headings are still printed, with nothing under them.

## Getting started

You haven't met command-line flags yet. This is all you need:

```go
top := flag.Int("top", 3, "how many players to show")
flag.Parse()
fmt.Println("showing", *top, "players") // Int gives you a pointer, so read it with *
```

And this reads standard input line by line (from `bufio` and `os`):

```go
input := bufio.NewScanner(os.Stdin)
for input.Scan() {
	line := input.Text()
	fmt.Println("read:", line)
}
```

A good order to work in:

1. Print every line back.
2. Split a line, and print its three parts.
3. Count the bad lines. `strconv.Atoi` returns an error for "12x", as you saw in the guessing booth.
4. Add up the totals in a map, then print them in order.
5. Add the games, then the flag.

## Grading

```bash
go run ./grade p1
```

| Review points | What earns them |
|---|---|
| 10 | Reading, adding up and printing are separate functions, and `main` is short |
| 10 | Clear names, and data structures that fit the job |
| 5 | Ties and map order are handled on purpose, not by luck |
| 5 | No copy-pasted blocks |

Then run `/grade p1` in Claude Code.

**Stretch (no points):** a `-json` flag, or a small bar chart made of `#`.
