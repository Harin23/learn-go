# Notes: Hello, values

These notes assume you know JavaScript, so they only cover what's different. In the examples, `// =>` shows what a line prints. Every one was run to check it.

## 1. A program is a package with a `main`

```go
package main

import "fmt"

func main() {
	fmt.Println("INSERT COIN") // => INSERT COIN
}
```

- `package main` plus `func main()` makes a runnable program. Any other package name makes a library.
- A package is a **folder**, not a file. Every `.go` file in the folder shares the same names, with no imports between them.
- There are no semicolons to type, and the opening `{` must be on the same line as `func` or `if`.

| You used to type | Now type | What it does |
|---|---|---|
| `node index.js` | `go run .` | Compile to a temporary file and run it |
| `npm run build` | `go build` | Make one binary with no `node_modules` |
| `npm test` | `go test ./...` | Run all tests (`./...` means "here and below") |
| `npx prettier --write .` | `go fmt ./...` | Format everything. There are no options |
| `npx eslint .` | `go vet ./...` | Find likely mistakes |

## 2. Variables

```go
var lives int = 3     // the long form
var score = 100       // type worked out from the value
player := "Ada"       // short form: only inside functions
const maxLives = 5    // fixed when the program is compiled

lives = lives - 1
fmt.Println(player, lives, score, maxLives) // => Ada 2 100 5
```

Use `:=` by default. `:=` makes a new variable and `=` changes an existing one. A Go variable keeps its type forever:

```go
lives := 3
lives = "three" // compile error: cannot use "three"
```

`const` is stricter than in JS. It only works for numbers, strings and bools known at compile time, so you can't have a `const` array or object.

**Unused variables and imports are errors, not warnings.** It's annoying for a day, then you stop shipping dead code:

```go
score := 10 // compile error: declared and not used: score
```

## 3. Zero values: there is no `undefined`

A variable you don't set gets its type's **zero value**.

```go
var tickets int
var price float64
var name string
var open bool
fmt.Printf("%d %v %q %t\n", tickets, price, name, open) // => 0 0 "" false
```

So a missing name is `""`, and you check for it with `name == ""`. There's no truthiness either: `if name {` doesn't compile, because `if` needs a real `bool`.

## 4. Numbers have types, and never mix

JS has one everyday number type. In Go, `int` is whole and `float64` is what a JS number is. Dividing two ints gives an int, with the remainder thrown away:

```go
fmt.Println(7 / 2)            // => 3
fmt.Println(7 % 2)            // => 1
fmt.Println(7.0 / 2)          // => 3.5
total, games := 7, 2
fmt.Println(float64(total) / float64(games)) // => 3.5
```

Convert **before** you divide. `float64(total / games)` is too late, because the decimals are already gone.

Go never converts for you:

```go
total, games := 7.0, 2
fmt.Println(total / games) // compile error: mismatched types float64 and int
```

Dividing an int by zero panics (crashes). Dividing a `float64` by zero gives infinity, or `NaN` for 0/0, as in JS. Check for zero first.

## 5. Money goes in ints

This isn't a Go problem, and you've seen it before:

```js
console.log(0.1 + 0.2); // => 0.30000000000000004
```

`float64` has the same trouble, so store cents in an `int` and only add the decimal point when you print.

## 6. Printing with `fmt`

Go has no template literals. `fmt.Sprintf` **returns** a string, and `fmt.Printf` prints one. Neither adds a newline.

```go
name, level, cents := "Ada", 3, 1205
line := fmt.Sprintf("%s is level %d", name, level)
fmt.Println(line)                                // => Ada is level 3
fmt.Printf("$%d.%02d\n", cents/100, cents%100)   // => $12.05
fmt.Printf("%.2f\n", 2.0/3)                      // => 0.67
fmt.Printf("%v and %q\n", name, name)            // => Ada and "Ada"
```

| Verb | For |
|---|---|
| `%v` | Anything, in its normal form. When unsure, use this |
| `%s` `%q` | String, quoted string |
| `%d` `%02d` | Whole number, padded with zeros to 2 digits |
| `%.2f` | Float with 2 decimals |
| `%t` | Bool |
| `%T` | The value's type, handy for debugging |

`+` joins strings, but only strings: `"level " + 3` doesn't compile.

## 7. Capital letters mean "exported"

There's no `export` keyword. A name that starts with a capital letter (`Println`, `Greeting`) can be used from other packages. A lower-case name can't. That's the whole rule.

## 8. Strings: a small toolbox

String helpers are functions in the `strings` package, not methods:

```go
fmt.Println(strings.ToUpper("burrow blaster")) // => BURROW BLASTER
fmt.Println(strings.Repeat("*", 5))            // => *****
fmt.Println(len("arcade"))                     // => 6
```

`len` counts **bytes**, which matters for text like `é` and 🎮. Module 3 covers that.
