# Notes: Slices, maps and strings

## 1. A slice is Go's everyday list

```go
games := []string{"Burrow Blaster", "Acorn Drop"}
games = append(games, "Tunnel Racer") // append RETURNS the new slice
fmt.Println(len(games), games[0])     // => 3 Burrow Blaster

for i, g := range games {
	fmt.Println(i, g)
	// => 0 Burrow Blaster
	// => 1 Acorn Drop
	// => 2 Tunnel Racer
}
```

- Every item has the same type.
- `append(games, x)` on its own does nothing useful. You must store the result.
- Reading `games[10]` panics instead of giving `undefined`.
- `[3]string` (with a number) is an **array**: fixed size, rarely used directly.

An empty slice doesn't need creating. The zero value is `nil`, and you can append to it straight away:

```go
var scores []int
fmt.Println(scores == nil, len(scores)) // => true 0
scores = append(scores, 9)
fmt.Println(scores) // => [9]
```

When you know the size, `make([]int, 5)` gives five zeros, and `make([]int, 0, 5)` gives an empty slice with room for five.

## 2. Where did `.map()` and `.filter()` go?

Use a loop. Go code is full of plain loops, and that's considered good style.

```go
scores := []int{40, 90, 75}
var high []int
for _, s := range scores {
	if s > 50 {
		high = append(high, s)
	}
}
fmt.Println(high) // => [90 75]
```

The rest lives in the `slices` package:

| JS | Go |
|---|---|
| `a.includes(x)` | `slices.Contains(a, x)` |
| `a.indexOf(x)` | `slices.Index(a, x)` |
| `a.sort((x, y) => x - y)` | `slices.Sort(a)` |
| `a.reverse()` | `slices.Reverse(a)` |
| `[...a]` | `slices.Clone(a)` |
| `[...a, ...b]` | `slices.Concat(a, b)` |
| `a.slice(1, 3)` | `a[1:3]`, but this one **shares** memory. See §3 |

`slices.Sort` and `slices.Reverse` change the slice in place, like JS. For other orders, use `slices.SortFunc` with a function that returns a negative number, zero or a positive number:

```go
names := []string{"Bartholomew", "Al", "Cleo"}
slices.SortFunc(names, func(a, b string) int { return len(a) - len(b) })
fmt.Println(names) // => [Al Cleo Bartholomew]
```

## 3. The big surprise: slices share memory

A slice is a small **view** onto an array stored somewhere else. It holds a pointer, a length and a capacity. Taking a slice of a slice makes a second view, not a copy.

In JS, `slice` copies:

```js
const a = [1, 2, 3, 4];
const b = a.slice(0, 2);
b[0] = 99;
console.log(a[0]); // => 1
```

In Go, it doesn't:

```go
a := []int{1, 2, 3, 4}
b := a[0:2]
b[0] = 99
fmt.Println(a) // => [99 2 3 4]

b = append(b, 77) // b has spare room, which is... a's third item
fmt.Println(a)    // => [99 2 77 4]
```

```
a: ptr ─┐ len 4          ┌────┬────┬────┬────┐
        ├───────────────►│ 99 │  2 │ 77 │  4 │
b: ptr ─┘ len 3, cap 4   └────┴────┴────┴────┘
```

The same goes for passing a slice to a function: it can change your items. So follow this rule: **if a function returns a new list, copy first.**

```go
a := []int{1, 2, 3, 4}
b := slices.Clone(a[:2])
b[0] = 99
fmt.Println(a, b) // => [1 2 3 4] [99 2]
```

`append(a[:i], a[i+1:]...)` is a popular one-liner for removing an item. It works, but it shifts the items inside the **original** array. Clone first if the caller still needs it.

## 4. Maps

```go
plays := map[string]int{"Acorn Drop": 3}
plays["Tunnel Racer"]++ // missing keys read as zero, so this just works
plays["Acorn Drop"] += 2
delete(plays, "Nothing Here") // fine if it's missing
fmt.Println(plays["Acorn Drop"], plays["Tunnel Racer"], len(plays)) // => 5 1 2
```

Reading a missing key gives the zero value, so `0` could mean "played zero times" or "never heard of it". Ask for the second result to find out:

```go
stock := map[string]int{"yo-yo": 0}
n, ok := stock["yo-yo"]
fmt.Println(n, ok) // => 0 true
n, ok = stock["pony"]
fmt.Println(n, ok) // => 0 false
```

Two traps:

- **A `nil` map can be read but not written.** `var m map[string]int` followed by `m["x"] = 1` panics. Create it with `map[string]int{}` or `make(map[string]int)`.
- **The order is random on purpose.** Two runs of the same loop can visit keys differently. If order matters, sort the keys:

```go
plays := map[string]int{"C": 1, "A": 2, "B": 3}
for _, name := range slices.Sorted(maps.Keys(plays)) {
	fmt.Print(name, plays[name], " ")
}
fmt.Println() // => A2 B3 C1
```

## 5. Strings are bytes, and runes are characters

A Go string is a read-only list of bytes in UTF-8. Plain English letters are 1 byte, `Å` is 2 and most emoji are 4.

```go
name := "Åsa"
fmt.Println(len(name))         // => 4
fmt.Printf("%q\n", name[:1])   // => "\xc3"
r := []rune(name)              // a rune is one Unicode character
fmt.Println(len(r), string(r[:1])) // => 3 Å
```

`name[:1]` cut the `Å` in half. Convert to `[]rune` when you count or cut characters. (JS has a similar problem: `"🎮".length` is 2.)

`range` over a string already gives you runes:

```go
for i, r := range "Å!" {
	fmt.Println(i, string(r))
	// => 0 Å
	// => 2 !
}
```

## 6. Useful string functions

```go
fmt.Println(strings.Split("ada,pong,90", ","))        // => [ada pong 90]
fmt.Println(strings.Join([]string{"a", "b"}, " + "))  // => a + b
fmt.Println(strings.TrimSpace("  hi \n"))             // => hi
fmt.Println(strings.Fields("  take   the  fuse "))    // => [take the fuse]
key, value, found := strings.Cut("volume=7", "=")
fmt.Println(key, value, found)                        // => volume 7 true
```

To build a long string in a loop, use `strings.Builder` rather than `+=`:

```go
var b strings.Builder
for i := range 3 {
	fmt.Fprintf(&b, "%d;", i)
}
fmt.Println(b.String()) // => 0;1;2;
```
