# Module 1: Hello, values

**Time:** about 2 hours · **Notes:** [notes.md](notes.md) · **Video:** [3 minutes](https://github.com/Harin23/learn-go/releases/download/lectures/go-01-hello-values.mp4) · **Before this:** [setup](../../docs/setup.md)

> **Day 1.** The Gopher Arcade has run on the same tired Node server since forever. You've been hired to rewrite it in Go. First job: the welcome sign and the token machine.

## You'll be able to

- Run, build and format a Go program
- Declare variables with `:=` and `var`, and say what each one starts as
- Convert between number types, and predict what integer division does
- Format text with `fmt.Sprintf`

## Lab 1: The welcome sign (`lab1-welcome/`)

Open `main.go`, fill in the three functions marked `TODO`, then watch your sign light up:

```bash
go run ./modules/01-hello-values/lab1-welcome
```

- [ ] `Greeting` welcomes the player by name, and calls them "player one" if the name is empty
- [ ] `Marquee` draws a box of stars around the upper-case title
- [ ] `PlayerCard` prints one line with a string, an int, a price and a bool

## Lab 2: The token machine (`lab2-tokens/`)

A token costs 25 cents. All money in this course is in whole cents, because floats can't hold most prices exactly (notes §5).

- [ ] `TokensFor` and `Change` split a payment into tokens and leftover cents
- [ ] `AverageScore` keeps the decimals, and returns 0 when there are no games
- [ ] `PriceLabel` turns `1205` into `$12.05`

## Check your work

```bash
go test ./modules/01-hello-values/...     # quick check while you work
go run ./grade 1                          # your score out of 70
```

Then answer the questions in [answers.md](answers.md) and run `/grade 1` in Claude Code for the last 30 points.

## Review rubric (30 points)

| Points | What earns them |
|---|---|
| 5 | Names are short and clear, in Go style (`userName`, never `user_name`) |
| 5 | `:=` inside functions; `const` for the token price instead of a bare `25` |
| 5 | No needless code: no extra variables, no `else` after a `return` |
| 15 | [answers.md](answers.md): 5 points per question, for reasoning in your own words |

## Exit criteria

- [ ] You can say what `int`, `string`, `bool` and `float64` start as without looking
- [ ] You can explain why `7 / 2` is `3` in Go, and fix it
- [ ] `go run ./grade 1` shows at least 50/70

**Stretch (no points):** build a real binary with `go build -o sign ./modules/01-hello-values/lab1-welcome`, run it, and check its size. Then build it for another system: `GOOS=windows go build ...`.
