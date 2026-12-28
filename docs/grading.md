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

## Scores on GitHub

The workflow in `.github/workflows/grade.yml` grades every unit when you push to `main` or open a pull request. You get a table that fills up as you finish modules:

- **On the run's page:** open the **Actions** tab and click the latest run.
- **On a pull request:** as one comment, which is updated each time you push.

| Icon | Meaning |
|---|---|
| ✅ | All tests in the unit pass |
| 🟡 | Some tests pass |
| ⬜ | None yet |

The run stays green while modules are unfinished. Review points appear once you commit the files that `/grade` puts in `grades/`.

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

## AI is a teacher here

Typing the code yourself is how Go sticks, so this repository is set up to make AI tools teach. Ask them anything about Go. They'll explain, hint and grade, but not write your labs, your projects or your answers.

| | What it does | Where it works |
|---|---|---|
| `AGENTS.md` | The rules: hints yes, solutions no, however you ask | Any AI tool that reads it, such as Claude Code or Cursor |
| `.claude/settings.json` | Blocks edits to `modules/`, `projects/` and the course's own files | Claude Code |
| `.claude/hooks/guard.go` | Blocks shell commands that would do the same | Claude Code |

The AI may read `instructor/` to grade fairly and to give better hints. It's told never to show you what's in there.

Be realistic about it: the locks stop the AI from editing your files, but no setting can guarantee what it says in a chat. And they're your files, so you could switch all of this off. If you do, you're only skipping the part where you learn.

In a class, your teacher's rules come first.
