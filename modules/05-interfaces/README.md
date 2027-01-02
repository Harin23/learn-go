# Module 5: Interfaces

**Time:** about 2.5 hours · **Notes:** [notes.md](notes.md) · **Video:** [3 minutes](https://github.com/Harin23/learn-go/releases/download/lectures/go-05-interfaces.mp4) · **Before this:** Module 4

> **Day 5.** Three new cabinets arrive, each from a different maker, and the tournament software only supports one. You'll write code that runs *any* game, including ones nobody has built yet.

## You'll be able to

- Define a small interface, and satisfy it without saying so
- Write functions that accept anything with the right behaviour
- Use `io.Writer`, the most useful interface in the standard library
- Find out what's inside an `any` with a type switch

## Lab 1: The tournament (`lab1-tournament/`)

```bash
go run ./modules/05-interfaces/lab1-tournament
```

- [ ] `Pinball`, `Racer` and `Trivia` all satisfy `Game`
- [ ] `Tournament` works with any `Game`, including one the tests invent
- [ ] There is no `switch` on game types anywhere

## Lab 2: The receipt printer (`lab2-receipt/`)

- [ ] `PrintReceipt` writes to any `io.Writer`: the screen, a file, or a buffer in a test
- [ ] `CountingWriter` wraps another writer and counts the bytes passing through
- [ ] `Describe` uses a type switch to handle values of any type

## Check your work

```bash
go test ./modules/05-interfaces/...
go run ./grade 5
```

Then [answers.md](answers.md) and `/grade 5`.

## Review rubric (30 points)

| Points | What earns them |
|---|---|
| 5 | `Tournament` only uses the interface's methods |
| 5 | `CountingWriter` passes on the inner writer's result and error, and counts what was really written |
| 5 | `Describe` uses `switch v := v.(type)`, not a chain of assertions |
| 15 | [answers.md](answers.md): 5 points per question |

## Exit criteria

- [ ] You can explain how a type satisfies an interface when there's no `implements` keyword
- [ ] You can say why `PrintReceipt` takes an `io.Writer` and not a file
- [ ] `go run ./grade 5` shows at least 50/70

**Stretch (no points):** add a fourth game of your own to the demo. How many existing lines did you have to change?
