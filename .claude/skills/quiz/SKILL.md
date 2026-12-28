---
name: quiz
description: Quiz a student on a module of this Go course, one question at a time. Use when the student types /quiz or asks to be tested on what they've learned.
argument-hint: "[1-10]"
allowed-tools: Read Grep Glob
---

Quiz the student on module: $ARGUMENTS

If that's empty, use the last module with a score in `grades/`.

1. Read the module's `notes.md` and `answers.md`. Don't repeat the questions in `answers.md`.
2. Ask **five questions, one at a time**, and wait for each answer:
   - two of the kind "what does this print?", with code of at most eight lines
   - one "find the bug"
   - one that compares Go with JavaScript
   - one "which would you use here, and why?"
3. Before you ask a "what does this print?" question, run the code in a temporary folder outside the course to be sure of the answer. If you can't, use an example whose output is given in the notes.
4. After each answer, say whether it's right, explain it in a sentence or two, and move on. If it's wrong, point to the section of the notes.
5. At the end, give the score out of five and name the one section most worth reading again.

The quiz is practice. It doesn't count towards the grade, so don't record anything.
