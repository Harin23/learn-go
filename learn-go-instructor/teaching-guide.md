# Teaching guide

For students who can already program in JavaScript or TypeScript. No Go, C or systems experience needed.

## Learning outcomes

By the end, students can:

1. Write, format, test and build Go programs with the standard tools
2. Choose between values and pointers, and explain when data is copied or shared
3. Design small packages and interfaces, and handle errors so that callers can act on them
4. Write concurrent code with goroutines, mutexes, channels and context, and check it for races
5. Build and test an HTTP service with only the standard library
6. Write table-driven tests that catch real bugs

## Timetable

Twelve weeks, with two 60-minute sessions a week and 1 to 3 hours of homework. These times are estimates, so adjust them after your first run.

| Week | Session A | Session B | Due |
|---|---|---|---|
| 1 | Setup, Module 1 | Module 1 labs | |
| 2 | Module 2 | Labs | Module 1 |
| 3 | Module 3 | Labs, start Project 1 | Module 2 |
| 4 | Module 4 | Labs | Module 3, Project 1 |
| 5 | Module 5 | Labs | Module 4 |
| 6 | Module 6 | Labs | Module 5 |
| 7 | Module 7 | Labs, start Project 2 | Module 6 |
| 8 | Module 8 | Labs, Project 2 play-testing | Module 7 |
| 9 | Module 9 | Labs | Module 8, Project 2 |
| 10 | Module 10 | Labs, start the capstone | Module 9 |
| 11 | Capstone workshop | Capstone workshop | Module 10 |
| 12 | Capstone workshop | Opening night: demos | Capstone |

A 60-minute session that works well: 5 minutes predicting what a snippet prints, 15 minutes of live coding, 35 minutes of labs while you walk around, and 5 minutes on one question from `answers.md`.

**Short on time?** Leave out the generics part of Module 7 (Lab 1) and lab 2 of Module 9. Keep Modules 3, 4, 6 and 8 whole: that's where JavaScript habits hurt most.

## Module by module

### 1. Hello, values
- **Open with:** `fmt.Println(7 / 2)`. Collect guesses, then run it.
- **Show live:** an unused variable, then a missing import that the editor adds by itself.
- **Common mistakes:** `float64(total / games)`, which converts too late. Forgetting that `Sprintf` returns a string and prints nothing.

### 2. Flow and functions
- **Open with:** "Go has one loop keyword. How would you write `while`?"
- **Show live:** `defer` with a panic. It's more convincing than any explanation.
- **Common mistakes:** putting the jackpot case last. In `Play`, counting a sixth guess. In `RunRound`, writing `recover`, although the panic should carry on.

### 3. Slices, maps and strings
- **Open with:** the shared-memory example from notes §3. Let them predict `a` after `b = append(b, 77)`. Almost everyone gets it wrong.
- **Draw:** one array and two slice headers on the board, and update them as the code runs.
- **Common mistakes:** sorting the caller's slice. `append(s[:i], s[i+1:]...)`, which also changes it. Looping over a map to find the maximum, which passes until there's a tie.

### 4. Structs, methods and pointers
- **Open with:** the lab's story. Show the value-receiver `AddTokens`, and ask why the balance doesn't move.
- **Draw:** boxes for values and arrows for pointers. Use the same drawing for the rest of the course.
- **Common mistakes:** mixing receiver types. Changing the machine in `Grab` before checking its state. Going past the right wall by one.

### 5. Interfaces
- **Open with:** a function that writes to `os.Stdout`. Then ask how you'd test it.
- **Show live:** pass the same function a `bytes.Buffer`, a file and a custom writer.
- **Common mistakes:** a type switch inside `Tournament`. Starting `best` at 0, which fails for negative scores. Counting `len(p)` in `CountingWriter` when the inner writer wrote less.

### 6. Errors
- **Open with:** "Find every place that this JS function can throw." They can't. Then show the Go version.
- **Show live:** `==` failing on a wrapped error and `errors.Is` working.
- **Common mistakes:** comparing `err.Error()`. Using `%v` instead of `%w`. Logging an error and also returning it. In `ParseAll`, stopping at the first bad line.

### 7. Packages, tests and generics
- **Open with:** `price.go` and one test for age 30. "Coverage says 55%. What could still be wrong, even at 100%?"
- **Activity:** pairs swap test files, and each tries to write a bug that the other's tests miss.
- **Common mistakes:** testing the middle of a range and not its edges. Never testing a free visitor on a weekend. Not checking the error.
- **The six bugs:** (1) age 5 gets in free; (2) age 13 pays the child price; (3) age 65 pays the adult price; (4) free visitors pay the weekend extra; (5) seniors don't pay the weekend extra; (6) a negative age isn't an error.

### 8. Goroutines
- **Open with:** the racy counter from notes §4, run five times. The number usually changes. Then run it with `-race`.
- **Discuss:** why Node programmers rarely meet this problem, and where they do (`await` in the middle of a read and a write).
- **Common mistakes:** `append` from several goroutines. Calling a locking method from another one, which hangs. `Transfer` as `Withdraw` plus `Deposit`, which the race detector doesn't catch, but the last test does.

### 9. Channels, select and context
- The hardest module. Plan extra lab time.
- **Open with:** an unbuffered channel acted out by two students: nobody can let go until the other has taken it.
- **Activity:** fill in the open/closed/nil table from notes §3 by writing tiny programs.
- **Common mistakes:** closing from the receiver, or once per sender. An unbuffered `answers` channel in `Fastest`, which leaks the losers. Forgetting `close(queue)`.

### 10. JSON, files and HTTP
- **Open with:** an Express handler on one side and a blank Go file on the other. Translate it together.
- **Show live:** `json.Marshal` of a struct with lower-case fields, which prints `{}`.
- **Common mistakes:** no `return` after an error. `null` instead of `[]`. Setting headers after `WriteHeader`. Holding the lock while writing the response.

## Projects

- **Project 1** is about reading a specification carefully. Have students swap input files to find each other's bugs.
- **Project 2** is the fun one. Keep a session for play-testing, and vote for the best story.
- **The capstone** is best with a check-in after step 2 (the board, saving and loading). Students who start with HTTP usually get stuck. On demo day, point everyone's bots at one student's server.
