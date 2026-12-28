# How grading works

Every module and project is worth 100 points. **70 passes.**

| Part | Points | Who |
|---|---|---|
| Tests | 60 | `go run ./grade 3` |
| Tidiness: `gofmt` (4) and `go vet` (6) | 10 | `go run ./grade 3` |
| Review: code quality and your answers | 30 | `/grade 3` in Claude Code, or a person |

| Total | Rank |
|---|---|
| 90 and up | 🏆 Arcade Legend |
| 80 to 89 | ⭐ High Scorer |
| 70 to 79 | 🎟 Passed |
| below 70 | 🪙 Insert coin to continue |

## The autograder

- Every test has points, and they're scaled so that a module's tests add up to 60.
- Each test runs in its own process, so one crash or endless loop can't take the others down.
- Tidiness is scaled by your test score. Beautifully formatted empty files are worth 0.
- When a test fails, the `↳ read` line points at the section of the notes that covers it.
- You can run it as often as you like. Only your latest score is kept.
- It checks that the course's test files are unchanged, and warns you if they aren't. `git restore <file>` puts one back.

It needs no internet and no account.

## The review

`/grade 3` starts the autograder, reads your code and your `answers.md`, and scores them with the rubric in the module's README. You get a short review in `grades/03-review.md`, and the score is recorded.

Good to know:

- Claude reviews your work and doesn't change it.
- **Scores can vary by a point or two between runs.** The rubric keeps them close, but it's a judgement, like any code review. The 70 autograder points never vary.
- If you disagree, say so and explain why. A good argument can earn points back.

Prefer a person? Give them the rubric, then record their score:

```bash
go run ./grade review 3 26
```

## Is it OK to use AI?

For the labs, write the code yourself. You're here to learn Go, and typing it is how it sticks. `/hint` and `/quiz` are made to help without giving the answer away, and `CLAUDE.md` asks Claude to act like a tutor in this folder.

In a class, your teacher's rules come first.
