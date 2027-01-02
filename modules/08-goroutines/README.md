# Module 8: Goroutines

**Time:** about 2.5 hours · **Notes:** [notes.md](notes.md) · **Video:** [3 minutes](https://github.com/Harin23/learn-go/releases/download/lectures/go-08-goroutines.mp4) · **Before this:** Module 7

> **Day 8.** Opening the arcade takes 40 minutes, because the machines are switched on one at a time. Also, tokens keep vanishing on busy Saturdays. Both problems are about doing many things at once.

## You'll be able to

- Start work with `go`, and wait for it with `sync.WaitGroup`
- Explain what a data race is, and catch one with `-race`
- Protect shared data with a mutex
- Compare goroutines with the event loop

## Lab 1: Open the floor (`lab1-open-the-floor/`)

```bash
go run ./modules/08-goroutines/lab1-open-the-floor
```

- [ ] `RunAll` runs every machine at the same time and returns the results in order, like `Promise.all`
- [ ] `BootAll` tries every machine and reports all the failures, like `Promise.allSettled`

The tests use a fake clock, so "one second" passes instantly. They check that the machines really overlapped.

## Lab 2: The token bank (`lab2-token-bank/`)

Many tills use one bank at once.

- [ ] Every method is safe to call from many goroutines
- [ ] `Transfer` is all or nothing: nobody ever sees tokens that have left one account but not reached the other
- [ ] `go test -race` stays quiet

## Check your work

```bash
go test -race ./modules/08-goroutines/...
go run ./grade 8
```

Then [answers.md](answers.md) and `/grade 8`.

## Review rubric (30 points)

| Points | What earns them |
|---|---|
| 5 | Every goroutine is waited for: you can point at the line that waits |
| 5 | The mutex sits next to the data it guards, and `defer` unlocks it |
| 5 | `Transfer` holds the lock once for the whole move |
| 15 | [answers.md](answers.md): 5 points per question |

## Exit criteria

- [ ] You can explain why JS code rarely needs a mutex and Go code often does
- [ ] You've seen a real race report. Take a lock out, run with `-race`, then put it back
- [ ] `go run ./grade 8` shows at least 50/70
