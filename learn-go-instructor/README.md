# Instructor pack: Learn Go at the Gopher Arcade

**Keep this folder away from students.** It has every solution and the answer key.

| | |
|---|---|
| `solutions/` | A full solution for every lab and project. Each scores 70/70 |
| `answer-key.md` | Model answers for the 30 written questions |
| `teaching-guide.md` | A plan for each session, common mistakes, and a timetable |
| `tool/` | Grade a whole class, and check the course after you edit it |

If you're the one learning, put this pack somewhere out of reach until you've finished a module. Comparing afterwards is useful, and peeking before isn't.

The commands below expect the two folders side by side:

```
somewhere/
├── learn-go/                 give this to students
└── learn-go-instructor/      this folder
```

## Setting up a class

1. Put `learn-go/` in a Git repository, and have each student make their own **private** copy.
2. Have them do `docs/setup.md` before the first session. Laptops are the most common delay.
3. Decide on your AI rules, and say them out loud. `CLAUDE.md` asks Claude Code to act as a tutor, but it's guidance and not a lock: students can edit it or use another tool.

## Grading a class

Put each student's repository in one folder, named after the student:

```bash
cd learn-go-instructor/tool
go run . class -subs ../../submissions -out grades.csv
```

For each student, the tool takes a **clean copy of your course** and adds only the student's own files. Tests, `grading.json` and scores come from you, so editing them gains nothing. You get a CSV with 70 autograder points per unit.

> **This runs student code on your machine.** Use a container or a virtual machine that you can throw away, without your own files or passwords in it. The grader also isn't built to stop a determined cheat, so look at the code of anyone whose score surprises you.

The other 30 points are for reviewing: use the rubric in each README, plus `answer-key.md`. Students who use `/grade` have a review in `grades/`. Treat it as a draft: AI reviews can be wrong, vary between runs, and sit in a file that the student can edit. Two easy ways to spot-check are to ask students to explain one of their functions, or to change a requirement and watch them adapt the code.

## A suggested weighting

| Part | Weight |
|---|---|
| 10 modules | 50% (5% each) |
| Project 1 | 10% |
| Project 2 | 15% |
| Capstone | 25% |

## Changing the course

After any edit, run these from `tool/`:

```bash
go run . manifest    # record the new versions of course files, so students see no warning
go run . verify      # starters score 0/70, and solutions score 70/70
go run . notes       # run every example in the docs and compare the output (needs Node for the JS ones)
```

In the notes, a `go` or `js` block with `// => text` comments is run and checked, and so is one with `// compile error: text`. Other blocks aren't.

To add a graded test, write it in the lab's `_test.go`, list it in `grading.json`, and update the solution. Points are relative, so they don't have to add up to anything.
