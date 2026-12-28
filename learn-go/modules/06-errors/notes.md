# Notes: Errors

## 1. There is no `throw`

A function that can fail returns an `error` as its **last** result. `nil` means it worked.

```go
n, err := strconv.Atoi("12x")
if err != nil {
	fmt.Println("problem:", err) // => problem: strconv.Atoi: parsing "12x": invalid syntax
	return
}
fmt.Println(n * 2)
```

In JS, any call might throw, and nothing in the code tells you. Here you can see every place that can fail. The price is typing `if err != nil` a lot.

The rules:

- **Check the error before you use the value.** When `err` isn't nil, treat the other results as rubbish.
- **Do one thing with an error:** handle it, or return it. Don't print it *and* return it, or it shows up twice.
- `_` throws an error away. Only do that when you can say why it doesn't matter.

## 2. Making errors, and adding context

```go
func load(cabinet int) error {
	if cabinet > 3 {
		return fmt.Errorf("no cabinet number %d", cabinet)
	}
	return nil
}

func startAll() error {
	for i := 1; i < 9; i++ {
		if err := load(i); err != nil {
			return fmt.Errorf("start arcade: %w", err)
		}
	}
	return nil
}

func main() {
	fmt.Println(startAll()) // => start arcade: no cabinet number 4
}
```

There's no stack trace, so each level adds what it was doing. Read from left to right, the message goes from the big picture to the detail. That's why error text is lower case with no full stop: it usually ends up in the middle of a sentence.

`%w` **wraps** the error: the text looks the same as with `%v`, but the original stays inside, and callers can find it.

## 3. Sentinel errors and `errors.Is`

When callers need to react to one particular problem, give it a name. By convention it starts with `Err`:

```go
var ErrClosed = errors.New("arcade is closed")

func enter(hour int) error {
	if hour < 10 {
		return fmt.Errorf("enter at %d:00: %w", hour, ErrClosed)
	}
	return nil
}

func main() {
	err := enter(3)
	fmt.Println(err)                       // => enter at 3:00: arcade is closed
	fmt.Println(err == ErrClosed)          // => false
	fmt.Println(errors.Is(err, ErrClosed)) // => true
}
```

`==` fails because `err` is now a wrapper. `errors.Is` looks inside all the layers. Always use it, and never compare `err.Error()` with a string: the wording will change one day.

## 4. Error types and `errors.AsType`

If the caller needs **data**, make a type. Anything with an `Error() string` method is an error:

```go
type TooShortError struct{ Need, Have int }

func (e TooShortError) Error() string {
	return fmt.Sprintf("must be %d cm, you are %d cm", e.Need, e.Have)
}

func ride(height int) error {
	if height < 120 {
		return fmt.Errorf("simulator: %w", TooShortError{Need: 120, Have: height})
	}
	return nil
}

func main() {
	err := ride(105)
	if e, ok := errors.AsType[TooShortError](err); ok {
		fmt.Println("grow", e.Need-e.Have, "more cm") // => grow 15 more cm
	}
}
```

It's the Go version of `if (e instanceof TooShortError)`. The square brackets hold a type argument, like `<TooShortError>` in TypeScript (Module 7).

`errors.AsType` arrived in Go 1.26. Older code does the same with `errors.As`, which fills in a variable:

```go
type TooShortError struct{ Need int }

func (e TooShortError) Error() string { return "too short" }

func main() {
	var err error = TooShortError{Need: 120}
	var e TooShortError
	if errors.As(err, &e) {
		fmt.Println(e.Need) // => 120
	}
}
```

| You want to know | Use |
|---|---|
| Did it work? | `err != nil` |
| Is it this particular problem? | `errors.Is(err, ErrClosed)` |
| Is it this kind of problem, and what are the details? | `errors.AsType[TooShortError](err)` |

## 5. Several errors at once

`errors.Join` combines errors. It skips nils, and returns nil if there's nothing left, so it's great for collecting problems in a loop:

```go
var errs []error
for _, s := range []string{"1", "x", "3", "y"} {
	if _, err := strconv.Atoi(s); err != nil {
		errs = append(errs, fmt.Errorf("bad number %q", s))
	}
}
fmt.Println(errors.Join(errs...))
// => bad number "x"
// => bad number "y"
fmt.Println(errors.Join(nil, nil) == nil) // => true
```

Each error gets its own line, and `errors.Is` still finds every one of them.

## 6. `panic` is for bugs

`panic` crashes the program, running deferred calls on the way out. Use it when carrying on makes no sense because the **code** is wrong. Reading past the end of a slice panics, for example. Bad input, missing files and network trouble are normal life, so return an error.

`recover`, called inside a deferred function, stops a panic. Servers use it so that one bad request can't take everything down (`net/http` does this for you). Don't use the pair as `throw` and `catch`.

## 7. The shape of good Go code

```go
func ticketsFrom(line string) (int, error) {
	_, value, found := strings.Cut(line, ":")
	if !found {
		return 0, fmt.Errorf("line %q has no colon", line)
	}
	n, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return 0, fmt.Errorf("tickets in %q: %w", line, err)
	}
	return n, nil
}

func main() {
	fmt.Println(ticketsFrom("ada: 40")) // => 40 <nil>
	_, err := ticketsFrom("ada 40")
	fmt.Println(err) // => line "ada 40" has no colon
}
```

Problems leave early, and success runs straight down the left edge. When returning an error, return zero values for everything else.
