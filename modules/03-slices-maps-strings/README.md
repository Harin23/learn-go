# Module 3: Slices, maps and strings

**Time:** about 3 hours · **Notes:** [notes.md](notes.md) · **Video:** [3 minutes](https://github.com/Harin23/learn-go/releases/download/lectures/go-03-slices-maps-and-strings.mp4) · **Before this:** Module 2

> **Day 3.** The high-score board shows the same three names twice, and nobody knows which game is popular. Time to fix the data.

## You'll be able to

- Build, slice, sort and copy lists without surprising the caller
- Count things with a map, and tell "missing" from "zero"
- Handle names like Åsa and 🎮 without cutting a letter in half

## Lab 1: The high-score board (`lab1-high-scores/`)

```bash
go run ./modules/03-slices-maps-strings/lab1-high-scores
```

- [ ] `TopScores` returns the best `n` scores, highest first
- [ ] `RemoveAt` returns a list without one entry
- [ ] Neither function changes the slice it was given. This is the hard part: read notes §3 first

## Lab 2: The play log (`lab2-play-log/`)

- [ ] `CountPlays` turns a list of game names into counts
- [ ] `MostPlayed` finds the winner, and gives the same answer every time, even on a tie
- [ ] `Initials` makes a classic three-letter score tag from any name

## Check your work

```bash
go test ./modules/03-slices-maps-strings/...
go run ./grade 3
```

Then [answers.md](answers.md) and `/grade 3`.

## Review rubric (30 points)

| Points | What earns them |
|---|---|
| 5 | Copies are made on purpose (`slices.Clone` or `append` to a new slice), and only where needed |
| 5 | The standard library does the work: `slices` and `strings` instead of hand-written sorts |
| 5 | Map lookups use `v, ok :=` where missing and zero mean different things |
| 15 | [answers.md](answers.md): 5 points per question |

## Exit criteria

- [ ] You can explain when two slices share memory
- [ ] You can explain why a `range` over a map changes order between runs
- [ ] `go run ./grade 3` shows at least 50/70

**Next:** [Project 1: Score Report](../../projects/01-score-report/README.md), your first complete program.
