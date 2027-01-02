# Module 2: Flow and functions

**Time:** about 2.5 hours · **Notes:** [notes.md](notes.md) · **Video:** [3 minutes](https://github.com/Harin23/learn-go/releases/download/lectures/go-02-flow-and-functions.mp4) · **Before this:** Module 1

> **Day 2.** The prize wheel is stuck and the number-guessing booth has been out of order since spring. Both run on the same few ideas: loops, `switch`, and functions that return more than one thing.

## You'll be able to

- Write every kind of loop using only `for`
- Choose between `if` and `switch`
- Return two values, and take any number of arguments
- Keep state in a closure, and clean up with `defer`

## Lab 1: The prize wheel (`lab1-prize-wheel/`)

```bash
go run ./modules/02-flow-functions/lab1-prize-wheel
```

- [ ] `TicketsFor` pays out by score tier, with a jackpot that beats every tier
- [ ] `Countdown` builds `"3... 2... 1... GO!"` with a loop
- [ ] `TotalTickets` adds up any number of payouts

## Lab 2: The guessing booth (`lab2-guessing-booth/`)

You can really play this one. `main` handles the keyboard, and you write the rules.

- [ ] `Judge` says whether a guess is too low, too high or right
- [ ] `Play` runs a whole game, stopping after 5 guesses or a win
- [ ] `NewCounter` returns a function that remembers how often it was called
- [ ] `RunRound` turns the lights off even if the game crashes

## Check your work

```bash
go test ./modules/02-flow-functions/...
go run ./grade 2
```

Then [answers.md](answers.md) and `/grade 2`.

## Review rubric (30 points)

| Points | What earns them |
|---|---|
| 5 | `switch` for the score tiers, ordered so the jackpot can't be missed |
| 5 | Early returns keep the normal path unindented |
| 5 | `defer` is used in `RunRound`, not a second copy of the lights-off line |
| 15 | [answers.md](answers.md): 5 points per question |

## Exit criteria

- [ ] You can write a "while" loop, a "count to n" loop and an endless loop from memory
- [ ] You can explain what `defer` does, and when it runs
- [ ] `go run ./grade 2` shows at least 50/70

**Stretch (no points):** make the booth tell the player "warmer" or "colder" compared with their last guess.
