# Module 4: Structs, methods and pointers

**Time:** about 3 hours · **Notes:** [notes.md](notes.md) · **Video:** [4 minutes](https://github.com/Harin23/learn-go/releases/download/lectures/go-04-structs-methods-and-pointers.mp4) · **Before this:** Module 3

> **Day 4.** Players keep complaining that they add tokens and the balance doesn't change. Someone wrote the player code with copies instead of pointers. Fix that, then get the claw machine grabbing again.

## You'll be able to

- Model data with structs, and attach behaviour with methods
- Decide between a value receiver and a pointer receiver
- Say exactly when Go copies your data (nearly always)
- Build a small state machine with `iota`

## Lab 1: The player account (`lab1-player/`)

```bash
go run ./modules/04-structs-pointers/lab1-player
```

- [ ] `NewPlayer` gives every new player 3 free tokens
- [ ] `AddTokens` and `Spend` really change the player
- [ ] `GiveTickets` moves tickets between two players, or changes nothing
- [ ] You picked the receiver type for every method. Two of the starter's signatures are wrong, and that's the bug from the story

## Lab 2: The claw machine (`lab2-claw/`)

It's playable: `l` and `r` move, `g` grabs, `q` quits. The machine is always in exactly one state, and the rules say how it moves between them:

```
        InsertCoin             Grab
 Idle ─────────────► Ready ─────────────► Idle
                     │   ▲
                     └───┘ Move
```

- [ ] `State` prints as a word, not a number
- [ ] `InsertCoin`, `Move` and `Grab` only work in the right state
- [ ] The claw can't leave the machine
- [ ] A grabbed prize is gone for the next player

## Check your work

```bash
go test ./modules/04-structs-pointers/...
go run ./grade 4
```

Then [answers.md](answers.md) and `/grade 4`.

## Review rubric (30 points)

| Points | What earns them |
|---|---|
| 5 | Receivers are consistent: if one method needs a pointer, they all use one |
| 5 | State names are used everywhere, never bare `0` and `1` |
| 5 | Methods check the rules first and return early |
| 15 | [answers.md](answers.md): 5 points per question |

## Exit criteria

- [ ] You can draw what `p := &player` looks like in memory
- [ ] You can explain why a method with a value receiver can't change the struct
- [ ] `go run ./grade 4` shows at least 50/70

**Stretch (no points):** make the claw miss one time in three. How would you test that?
