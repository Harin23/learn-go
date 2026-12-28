# Instructor folder

⚠ **Taking the course? Finish the module before you look in here.**

| | |
|---|---|
| `solutions/` | A full solution for every lab and project. Each scores 70/70 |
| `answer-key.md` | Model answers for the 30 written questions |
| `teaching-guide.md` | A plan for each session, common mistakes, and a timetable |
| `tool/` | Grade a whole class, and check the course after you edit it |

AI tools are allowed to read this folder, so that they can grade fairly and give better hints. `AGENTS.md` tells them never to show it to the student.

## Teaching a class with it

1. **Make a copy of the repository without this folder for your students.** Anyone who can see the repository can read the solutions. Deleting the folder in a later commit isn't enough, because it stays in the Git history, so start the student copy as a new repository. `/grade` still works without the folder.
2. Have each student make their own **private** copy of that.
3. Have them do `docs/setup.md` before the first session. Laptops are the most common delay.
4. Decide on your AI rules, and say them out loud. The course makes Claude Code act as a teacher, but students can change those files or use another tool.

## Grading a class

Put each student's repository in one folder, named after the student:

```bash
cd instructor/tool
go run . class -subs ../../../submissions -out grades.csv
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

Claude Code can't edit the course, by design. To let it help you with that, move `.claude/settings.json` out of the folder yourself, tell it that you're maintaining the course and not taking it, and put the file back afterwards.

Do this in a clean copy of the course, not one with your lab work in it. After any edit, run these from `instructor/tool`:

```bash
go run . manifest    # record the new versions of course files, so students see no warning
go run . verify      # starters score 0/70, and solutions score 70/70
go run . notes       # run every example in the docs and compare the output (needs Node for the JS ones)
```

In the notes, a `go` or `js` block with `// => text` comments is run and checked, and so is one with `// compile error: text`. Other blocks aren't.

To add a graded test, write it in the lab's `_test.go`, list it in `grading.json`, and update the solution. Points are relative, so they don't have to add up to anything.
