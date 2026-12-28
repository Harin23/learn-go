# What the compiler is trying to tell you

Read the **first** error first, because the others are often caused by it. The numbers after the file name are the line and the column.

## While you're getting used to Go

**You made a variable or import and didn't use it.** Use it or delete it.

```go
score := 10 // compile error: declared and not used: score
```

**You used `:=` for a variable that already exists.** Use `=`.

```go
score := 10
score := 20 // compile error: no new variables on left side of :=
fmt.Println(score)
```

**You used `=` for a variable that doesn't exist.** Use `:=`. This also appears when a name is misspelled.

```go
score = 10 // compile error: undefined: score
```

**You used a lower-case name from another package.** Exported names start with a capital.

```go
fmt.println("hi") // compile error: undefined: fmt.println
```

**You put the brace on its own line.** It must be at the end of the line before.

```go
if true
{ // compile error: unexpected newline
	fmt.Println("hi")
}
```

**You forgot the comma after the last item.** In a list over several lines, Go wants one there too.

```go
nums := []int{
	1,
	2
} // compile error: unexpected newline in composite literal
fmt.Println(nums)
```

## Types

**You mixed number types.** Convert one of them: `float64(games)`.

```go
total, games := 7.0, 2
fmt.Println(total / games) // compile error: mismatched types float64 and int
```

**You passed the wrong type.** Here, `strings.Repeat` wants the text first.

```go
fmt.Println(strings.Repeat(3, "ab")) // compile error: cannot use "ab" (untyped string constant) as int value
```

**You ignored a second result.** Take both: `n, err := strconv.Atoi("5")`.

```go
n := strconv.Atoi("5") // compile error: assignment mismatch: 1 variable but strconv.Atoi returns 2 values
fmt.Println(n)
```

**A path through your function has no `return`.** Often the end is missing one, after an `if` or a `switch`.

```go
func sign(n int) string {
	if n < 0 {
		return "minus"
	}
} // compile error: missing return

func main() {
	fmt.Println(sign(1))
}
```

**You used a number or string as a condition.** Say what you mean: `if lives > 0`.

```go
lives := 3
if lives { // compile error: non-boolean condition in if statement
	fmt.Println("still going")
}
```

## Structs and interfaces

**The method has a pointer receiver, and you passed a value.** Pass `&Gate{}`.

```go
type Gate struct{}

func (g *Gate) String() string { return "gate" }

func main() {
	var s fmt.Stringer = Gate{} // compile error: method String has pointer receiver
	fmt.Println(s)
}
```

**A type doesn't have all the methods the interface asks for.** The message names the missing one.

```go
type Gate struct{}

func main() {
	var s fmt.Stringer = Gate{} // compile error: missing method String
	fmt.Println(s)
}
```

## Crashes while the program runs

These are panics. Look for the first line of the trace that mentions **your** file.

| Message | What happened | Module |
|---|---|---|
| `index out of range [5] with length 3` | You read past the end of a slice | 3 |
| `assignment to entry in nil map` | You wrote to a map before creating it | 3 |
| `invalid memory address or nil pointer dereference` | You used a pointer that points at nothing | 4 |
| `interface conversion: interface {} is int, not string` | A type assertion without `, ok` guessed wrong | 5 |
| `fatal error: concurrent map writes` | Two goroutines wrote to one map without a lock | 8 |
| `all goroutines are asleep - deadlock!` | Everyone is waiting for someone else | 9 |
| `send on closed channel` | You closed a channel too early | 9 |
| `deadlock: main bubble goroutine has exited but blocked goroutines remain` | In a test: a goroutine you started is stuck | 9 |
| `test timed out` | An endless loop, or a lock taken twice by one goroutine | 2, 8 |
