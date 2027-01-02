# Module 6: Errors

**Time:** about 2.5 hours · **Notes:** [notes.md](notes.md) · **Video:** [3 minutes](https://github.com/Harin23/learn-go/releases/download/lectures/go-06-errors.mp4) · **Before this:** Module 5

> **Day 6.** The prize counter's only error message is "Something went wrong". Customers are not amused. In Go, errors are ordinary values, so you can make them say something useful.

## You'll be able to

- Return errors, check them and add context as they travel up
- Compare errors with `errors.Is`, and read their details with `errors.AsType`
- Define your own error type
- Explain when `panic` is right (almost never)

## Lab 1: The prize counter (`lab1-prize-counter/`)

```bash
go run ./modules/06-errors/lab1-prize-counter
```

- [ ] `Redeem` returns a different, checkable error for each thing that can go wrong
- [ ] Every error says which prize it was about
- [ ] `Explain` turns an error into something you'd say to a customer
- [ ] A failed redeem doesn't change the stock

## Lab 2: The settings file (`lab2-settings/`)

- [ ] `ParseSetting` reads one `key=value` line, and wraps the error from `strconv`
- [ ] `ParseAll` reports **every** bad line at once, with line numbers

## Check your work

```bash
go test ./modules/06-errors/...
go run ./grade 6
```

Then [answers.md](answers.md) and `/grade 6`.

## Review rubric (30 points)

| Points | What earns them |
|---|---|
| 5 | No error is ignored, and none is checked by comparing its text |
| 5 | Added context reads well: lower case, no full stop, no "failed to" pile-ups |
| 5 | Checks come first and return early, so the success path isn't indented |
| 15 | [answers.md](answers.md): 5 points per question |

## Exit criteria

- [ ] You can write `if err != nil` in your sleep, and say what to do inside it
- [ ] You can explain the difference between `%w` and `%v` in `fmt.Errorf`
- [ ] `go run ./grade 6` shows at least 50/70
