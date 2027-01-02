# Module 7: Packages, tests and generics

**Time:** about 3 hours · **Notes:** [notes.md](notes.md) · **Video:** [3 minutes](https://github.com/Harin23/learn-go/releases/download/lectures/go-07-packages-tests-and-generics.mp4) · **Before this:** Module 6

> **Day 7.** Week one is nearly over and the code is getting big. You'll pull shared helpers into a package. Then you become the inspector: someone keeps breaking the entry prices, and your tests have to catch them.

## You'll be able to

- Split a program into packages, and choose what to export
- Write table-driven tests, the standard Go style
- Pick test cases that catch real bugs
- Write a small generic function

## Lab 1: The toolkit (`lab1-toolkit/`)

The demo in `main.go` imports a package from the `kit/` folder. You write the package, in `kit/kit.go`:

```bash
go run ./modules/07-packages-tests-generics/lab1-toolkit
```

- [ ] `Map` and `Filter` work on slices of any type
- [ ] `CountBy` groups and counts by any key
- [ ] `Stack` is a generic type with `Push`, `Pop` and `Len`

## Lab 2: The inspector (`lab2-ticket-price/`)

This time the code in `price.go` is **already right**, and you must not change it. You write the tests, in `price_test.go`.

The grader runs your tests on the correct code, where they must pass. Then it secretly swaps in broken versions, one bug at a time, and your tests must fail. You get points for every bug you catch.

- [ ] Your tests pass on the correct code
- [ ] They're one table with a name for each case
- [ ] You catch all six bugs

The broken versions are in `mutants/`. Looking there is like reading the end of a detective story first.

```bash
go test -v ./modules/07-packages-tests-generics/lab2-ticket-price
go test -cover ./modules/07-packages-tests-generics/lab2-ticket-price
```

## Check your work

```bash
go run ./grade 7
```

Then [answers.md](answers.md) and `/grade 7`.

## Review rubric (30 points)

| Points | What earns them |
|---|---|
| 5 | Tests are one table with `t.Run`, and case names say what's being checked |
| 5 | A failure message shows the input, what you got and what you wanted |
| 5 | Exported names in `kit` have comments, and `Stack` hides its slice |
| 15 | [answers.md](answers.md): 5 points per question |

## Exit criteria

- [ ] You can write a table-driven test without copying one
- [ ] You can explain why 100% coverage doesn't mean the code is right
- [ ] `go run ./grade 7` shows at least 50/70

**Next:** [Project 2: Night Shift](../../projects/02-night-shift/README.md), a text adventure.
