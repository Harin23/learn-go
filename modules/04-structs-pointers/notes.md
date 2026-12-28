# Notes: Structs, methods and pointers

## 1. A struct is an object with a fixed shape

```go
type Cabinet struct {
	Name  string
	Plays int
	Open  bool
}

func main() {
	c := Cabinet{Name: "Acorn Drop", Open: true} // Plays is left at 0
	c.Plays++
	fmt.Println(c.Name, c.Plays) // => Acorn Drop 1
	fmt.Printf("%+v\n", c)       // => {Name:Acorn Drop Plays:1 Open:true}
}
```

You can't add fields later, and a typo like `c.Playz` doesn't compile. If you know TypeScript, it's an `interface` that also exists at run time. There are no classes, and no inheritance.

Two structs are equal with `==` if all their fields are equal. In JS, `{} === {}` is false.

## 2. Assignment copies the whole thing

This is the biggest change from JS. There, a variable holds a reference to an object:

```js
const a = { plays: 1 };
const b = a;
b.plays = 99;
console.log(a.plays); // => 99
```

In Go, it holds the object itself:

```go
type Cabinet struct{ Plays int }

func reset(c Cabinet) { c.Plays = 0 } // changes its own copy

func main() {
	a := Cabinet{Plays: 1}
	b := a // a full copy
	b.Plays = 99
	reset(a)
	fmt.Println(a.Plays, b.Plays) // => 1 99
}
```

Assigning, passing to a function, returning and looping with `range` all copy. The copy is **shallow**: if a field is a slice or a map, both copies still see the same items (Module 3, §3).

## 3. Pointers: sharing on purpose

`&x` means "the address of x", and `*T` is the type "pointer to a T". To let a function change your struct, give it the address.

```go
type Cabinet struct{ Plays int }

func reset(c *Cabinet) { c.Plays = 0 } // follows the pointer

func main() {
	a := Cabinet{Plays: 5}
	reset(&a)
	fmt.Println(a.Plays) // => 0

	p := &a // p and a are the same cabinet
	p.Plays = 7
	fmt.Println(a.Plays) // => 7
}
```

```
     a                      p
┌──────────┐           ┌─────────┐
│ Plays: 7 │ ◄──────── │ address │
└──────────┘           └─────────┘
```

If you've done C: it's the same idea, minus the danger. There's no pointer arithmetic, you write `p.Plays` rather than `p->Plays`, and you never call `free`. Returning `&Cabinet{}` from a function is perfectly safe, because Go keeps the value alive while anyone points at it.

The zero value of a pointer is `nil`. Using a field through it panics with `nil pointer dereference`, Go's version of "Cannot read properties of undefined".

## 4. Methods

A method is a function with a **receiver** in front of its name. There's no `this`: you name the receiver yourself, usually with one or two letters.

```go
type Cabinet struct {
	Name  string
	Plays int
}

func (c Cabinet) Label() string { // value receiver: gets a copy
	return fmt.Sprintf("%s (%d plays)", c.Name, c.Plays)
}

func (c *Cabinet) Play() { // pointer receiver: gets the original
	c.Plays++
}

func main() {
	c := Cabinet{Name: "Acorn Drop"}
	c.Play() // Go writes (&c).Play() for you
	c.Play()
	fmt.Println(c.Label()) // => Acorn Drop (2 plays)
}
```

**Which receiver?**

| Use a pointer `(c *Cabinet)` when | Use a value `(c Cabinet)` when |
|---|---|
| The method changes the struct | The type is small and never changes, like a point or a date |
| The struct is big | It's based on a simple type, like `type State int` |
| Any other method on the type uses a pointer | |

When unsure, use a pointer. Don't mix the two on one type.

## 5. Constructors are ordinary functions

By convention they're called `NewSomething` and usually return a pointer:

```go
type Cabinet struct {
	Name string
	tags map[string]bool // lower case: private to this package
}

func NewCabinet(name string) *Cabinet {
	return &Cabinet{Name: name, tags: map[string]bool{}}
}

func main() {
	c := NewCabinet("Pong")
	c.tags["retro"] = true
	fmt.Println(c.Name, len(c.tags)) // => Pong 1
}
```

You need one when the zero value isn't usable, as here, where writing to a nil map would panic. If the zero value works, skip the constructor.

## 6. Named types and `iota`

Go has no `enum` keyword. You make a new type and number its constants with `iota`, which counts up from 0:

```go
type Door int

const (
	Closed Door = iota // 0
	Open               // 1
	Locked             // 2
)

func (d Door) String() string {
	switch d {
	case Closed:
		return "closed"
	case Open:
		return "open"
	case Locked:
		return "locked"
	}
	return "unknown"
}

func main() {
	d := Locked
	fmt.Println(d, int(d)) // => locked 2
}
```

Any type can have methods, not just structs. And if a type has a `String() string` method, `fmt` uses it when printing. (Module 5 explains how `fmt` knows.)

As in C, nothing stops `Door(42)`, so keep a fallback at the end. Unlike GCC with `-Wswitch`, the Go compiler won't warn if your `switch` misses a case.

Put the state that makes sense for a brand new value first, because it's the zero value.

## 7. Embedding: borrowing instead of inheriting

Put a type inside a struct without a field name, and its fields and methods can be used directly:

```go
type Account struct{ Tokens int }

func (a *Account) Add(n int) { a.Tokens += n }

type Staff struct {
	Account // embedded
	Badge   int
}

func main() {
	s := Staff{Badge: 7}
	s.Add(10)
	fmt.Println(s.Tokens, s.Account.Tokens) // => 10 10
}
```

It looks like inheritance but it isn't: a `Staff` can't be used where an `Account` is expected. `s.Add` is only shorthand for `s.Account.Add`.
