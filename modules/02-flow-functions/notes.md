# Notes: Flow and functions

## 1. `if` has no parentheses, and can declare a variable

```go
score := 1200
if score >= 1000 {
	fmt.Println("free game!") // => free game!
}

if half := score / 2; half > 500 {
	fmt.Println("half is", half) // => half is 600
}
```

`half` only exists inside that `if` (and its `else`). You'll use this form all the time with errors in Module 6. There's no ternary operator: write an `if`.

Go style is to deal with the odd case first and return early, so the normal path stays on the left edge:

```go
func label(lives int) string {
	if lives == 0 {
		return "game over"
	}
	return "keep going"
}

func main() {
	fmt.Println(label(0), "/", label(2)) // => game over / keep going
}
```

## 2. `for` is the only loop

```go
for i := range 3 { // count: 0, 1, 2
	fmt.Print(i, " ")
}
for i := 3; i > 0; i-- { // the classic
	fmt.Print(i, " ")
}
n := 1
for n < 100 { // "while"
	n *= 3
}
for { // forever, until break or return
	n--
	if n%2 == 0 {
		break
	}
}
fmt.Println(n) // => 0 1 2 3 2 1 242
```

`i++` is a statement, not an expression, so `x = i++` doesn't compile and there is no `++i`. `break` and `continue` work as in JS. `range` over slices and maps comes in Module 3.

## 3. `switch` doesn't fall through

```go
day := "sat"
switch day {
case "sat", "sun":
	fmt.Println("open late") // => open late
case "mon":
	fmt.Println("closed")
default:
	fmt.Println("normal hours")
}
```

No `break` needed: only the matching case runs. With nothing after `switch`, each case is a condition and **the first true one wins**. It reads better than a chain of `else if`, and the order matters:

```go
speed := 88
switch {
case speed > 100:
	fmt.Println("ludicrous")
case speed > 50:
	fmt.Println("fast") // => fast
case speed > 10: // also true, but never reached
	fmt.Println("steady")
}
```

## 4. Functions can return several values

```go
func divide(tokens, players int) (each int, left int) {
	return tokens / players, tokens % players
}

func main() {
	each, left := divide(17, 5)
	fmt.Println(each, left) // => 3 2

	_, left = divide(10, 4) // _ throws a value away
	fmt.Println(left)       // => 2
}
```

In JS you'd return `{ each, left }` and destructure it. Here it's part of the function's type, and nothing is allocated. You must take every result or drop it with `_`.

When neighbours share a type you can write it once: `tokens, players int`. The names `each` and `left` in the result are optional, and mostly there as documentation.

There are no default or optional arguments. If you need options, pass a struct (Module 4).

## 5. Any number of arguments

```go
func longest(words ...string) string {
	best := ""
	for _, w := range words { // range gives index, value
		if len(w) > len(best) {
			best = w
		}
	}
	return best
}

func main() {
	fmt.Println(longest("pong", "tetris", "go")) // => tetris
	fmt.Printf("%q\n", longest())                // => ""
}
```

Same as `...words` in JS, except the dots go before the type. Inside the function, `words` is a slice, which is Go's array-like list. `range` gives you the **index first**, so use `_` to skip it.

## 6. Closures work as you expect

```go
func doubler() func() int {
	n := 1
	return func() int {
		n *= 2
		return n
	}
}

func main() {
	next := doubler()
	next()
	next()
	fmt.Println(next()) // => 8
	fmt.Println(doubler()()) // => 2
}
```

`func() int` is a type: "a function with no arguments that returns an int". There's no arrow syntax. You always write `func`.

## 7. `defer`: clean up later, no matter what

`defer` schedules a call for when the **surrounding function** ends, by any route: the last line, an early `return`, or a crash (called a panic).

```go
func visit() {
	fmt.Println("unlock door") // => unlock door
	defer fmt.Println("lock door")

	fmt.Println("feed the gopher") // => feed the gopher
	// => lock door
}

func main() {
	visit()
}
```

It's the job `finally` does in JS, but you write the clean-up right next to the thing it cleans up. If there are several, they run last-in, first-out.

Two traps:

- It runs at the end of the **function**, not the end of the block or loop.
- The arguments are worked out straight away, and only the call waits.

## 8. Random numbers

```go
roll := rand.IntN(6) + 1 // from "math/rand/v2": 0 to 5, then add 1
fmt.Println(roll >= 1 && roll <= 6) // => true
```

Import `math/rand/v2`, not the old `math/rand`.
