# Notes: Interfaces

## 1. An interface is a list of methods

```go
type Sounder interface {
	Sound() string
}

type Bell struct{}

func (b Bell) Sound() string { return "ding" }

type Siren struct{ Volume int }

func (s Siren) Sound() string { return strings.Repeat("woo", s.Volume) }

func announce(s Sounder) { fmt.Println(s.Sound()) }

func main() {
	announce(Bell{})           // => ding
	announce(Siren{Volume: 2}) // => woowoo
}
```

Neither type mentions `Sounder`. If a type has the methods, it fits. That's TypeScript's structural typing, but for methods only, and it's still checked by the compiler.

This means you can define an interface for types you didn't write, including ones in the standard library.

## 2. Keep them small, and define them where they're used

Most Go interfaces have one or two methods. The name is often the method plus `-er`: `Reader`, `Writer`, `Stringer`.

Two habits to start with:

- **Accept interfaces, return structs.** Ask for the least you need, and hand back the real thing.
- **Don't write an interface until you need one.** With one type and no tests that need a fake, use the type itself. If you're used to an interface for every class, this will feel odd.

## 3. Pointer receivers count

If a method has a pointer receiver, only the **pointer** satisfies the interface:

```go
type Counter interface{ Count() int }

type Gate struct{ n int }

func (g *Gate) Count() int { g.n++; return g.n }

func main() {
	var c Counter = Gate{} // compile error: method Count has pointer receiver
	fmt.Println(c.Count())
}
```

The fix is `&Gate{}`. You'll meet this error a lot, and that's nearly always the answer.

## 4. `io.Writer`: one method, everywhere

```go
type Writer interface {
	Write(p []byte) (n int, err error)
}
```

Files, network connections, HTTP responses, buffers and your terminal all have this method. `fmt.Fprintf` prints to any of them:

```go
func greet(w io.Writer, name string) error {
	_, err := fmt.Fprintf(w, "hello %s\n", name)
	return err
}

func main() {
	greet(os.Stdout, "screen") // => hello screen

	var buf bytes.Buffer // keeps what's written in memory: perfect for tests
	greet(&buf, "test")
	fmt.Println(buf.Len()) // => 11
}
```

The rules for `Write`: return how many bytes you wrote, and an error if it's fewer than you were given. `[]byte` is a slice of bytes, and `[]byte("hi")` converts a string.

`error` is an interface too, with one method: `Error() string`. More in Module 6.

## 5. Wrapping: Go's answer to middleware

A struct that holds an interface, and has the same method, can add behaviour to anything:

```go
type Shouter struct{ W io.Writer }

func (s Shouter) Write(p []byte) (int, error) {
	return s.W.Write(bytes.ToUpper(p))
}

func main() {
	fmt.Fprintln(Shouter{W: os.Stdout}, "insert coin") // => INSERT COIN
}
```

You can stack these as deep as you like. HTTP middleware in Module 10 is exactly this pattern.

## 6. `any`, assertions and type switches

`any` is an interface with no methods, so every value fits. It's closer to TypeScript's `unknown` than to `any`: you can't do anything with the value until you check what it is.

```go
var v any = "seven"

s, ok := v.(string) // type assertion
fmt.Println(s, ok)  // => seven true
n, ok := v.(int)
fmt.Println(n, ok)  // => 0 false
```

Without `, ok`, a wrong guess panics. For several types, use a type switch:

```go
func kind(v any) string {
	switch v := v.(type) {
	case nil:
		return "nothing"
	case int:
		return fmt.Sprint("number, doubled: ", v*2) // here v is an int
	case []string:
		return fmt.Sprint("list of ", len(v)) // here v is a []string
	default:
		return fmt.Sprintf("some %T", v)
	}
}

func main() {
	fmt.Println(kind(21))                 // => number, doubled: 42
	fmt.Println(kind([]string{"a", "b"})) // => list of 2
	fmt.Println(kind(true))               // => some bool
}
```

You can also check for an **interface** in a `case`: `case fmt.Stringer:` matches anything with a `String()` method. That's how `fmt` knew about yours in Module 4. The first match wins, so put specific types first.

Reach for `any` rarely. If you know the types, say so.

## 7. The nil trap

An interface value holds two things: a type and a value. It's only `== nil` when **both** are missing.

```go
type Bell struct{}

func (b *Bell) String() string { return "ding" }

func main() {
	var b *Bell               // a nil pointer
	var s fmt.Stringer = b    // type is *Bell, value is nil
	fmt.Println(b == nil, s == nil) // => true false
}
```

So never return a nil pointer as an interface. Return a plain `nil`. It bites hardest with errors.
