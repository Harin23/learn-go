# Notes: Packages, tests and generics

## 1. Modules and packages

| Go | Node | |
|---|---|---|
| Module | npm package | A folder with a `go.mod`. It's the unit you version and publish |
| Package | One folder of files | The unit you import |
| `go.mod` | `package.json` | Name, Go version, dependencies |
| `go.sum` | `package-lock.json` | Checksums. Commit it, and never edit it by hand |
| `go get example.com/x@v1.2.3` | `npm install x@1.2.3` | Add a dependency |
| `go mod tidy` | `npm prune`, sort of | Make `go.mod` match your imports |

There's no `node_modules`. Downloads go to one shared cache on your machine.

An import path is the module name plus the folder. This course's `go.mod` says `module example.com/learngo`, so the lab's helper package is imported like this:

```go
import "example.com/learngo/modules/07-packages-tests-generics/lab1-toolkit/kit"
```

You then use it by its **package name**: `kit.Map(...)`. Names are short and lower case, and a good one makes the call read well: `strings.Split`, not `stringUtils.splitString`.

Three rules to know:

- Files in one folder form one package, and see each other's names without importing.
- Two packages can't import each other. If you get `import cycle not allowed`, move the shared part into a third package.
- Packages under a folder named `internal/` can only be imported by code next to that folder. It's how you say "not public".

Start with one package. Split when a part has a clear job and a clear name.

## 2. Tests are built in

Put tests next to the code, in a file ending in `_test.go`. Each test is a function that starts with `Test`. There's no Jest and no `expect`, just `if`:

```go
package score

import "testing"

func TestDouble(t *testing.T) {
	if got := Double(4); got != 8 {
		t.Errorf("Double(4) = %d, want 8", got)
	}
}
```

- `t.Errorf` marks the test as failed and **continues**. `t.Fatalf` stops this test, so use it when carrying on makes no sense.
- The usual message is `Function(input) = got, want want`. A good one lets you fix the bug without opening the test.

## 3. Table-driven tests

Most Go tests are a list of cases and one loop. You've been reading these since Module 1:

```go
func TestDouble(t *testing.T) {
	tests := []struct {
		name string
		in   int
		want int
	}{
		{"zero", 0, 0},
		{"positive", 4, 8},
		{"negative", -3, -6},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Double(tt.in); got != tt.want {
				t.Errorf("Double(%d) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}
```

`[]struct{ ... }{ ... }` declares a struct type and a slice of it in one go. `t.Run` makes a subtest with its own name, so you can run just one: `go test -run 'TestDouble/negative'`.

| Command | What it does |
|---|---|
| `go test ./...` | Run everything |
| `go test -v .` | Show each test |
| `go test -run Price .` | Only tests whose name matches |
| `go test -cover .` | How much code the tests ran |
| `go test -race .` | Look for data races (Module 8) |
| `go test -count=1 .` | Don't reuse a cached result |

## 4. Choosing cases

Bugs live at the edges. If a rule says "under 5 is free", the interesting ages are 4 and 5, not 30. For every rule, test:

- the last value on one side, and the first value on the other
- combinations of rules (a free visitor **on a weekend**)
- input that should be refused, checking *which* error you get with `errors.Is`

Coverage tells you which lines ran, not whether you checked the result. A test with no `if` can reach 100%.

## 5. Helpers

If you repeat a check, move it to a function that takes `t *testing.T` and calls `t.Helper()` first. Failures then point at the line that called the helper.

`t.TempDir()` gives you a folder that's deleted afterwards. `t.Cleanup(f)` runs `f` when the test ends. There's no `beforeEach`: call a setup function.

## 6. Generics

You know these from TypeScript. The type parameters go in square brackets:

```go
func First[T any](items []T) (T, bool) {
	if len(items) == 0 {
		var zero T // the zero value of whatever T is
		return zero, false
	}
	return items[0], true
}

func main() {
	fmt.Println(First([]string{"ada", "bo"})) // => ada true
	fmt.Println(First([]int{}))               // => 0 false
}
```

Every type parameter has a **constraint** that says what you may do with it:

| Constraint | Allows |
|---|---|
| `any` | Storing and passing it around, and nothing else |
| `comparable` | `==`, and use as a map key |
| `cmp.Ordered` | `<` and `>`: numbers and strings |

```go
func Largest[T cmp.Ordered](first T, rest ...T) T {
	for _, v := range rest {
		if v > first {
			first = v
		}
	}
	return first
}

func main() {
	fmt.Println(Largest(3, 9, 4), Largest("ada", "bo")) // => 9 bo
}
```

Types can be generic too, and their methods repeat the parameter:

```go
type Pair[A, B any] struct {
	Left  A
	Right B
}

func (p Pair[A, B]) Flip() Pair[B, A] {
	return Pair[B, A]{p.Right, p.Left}
}

func main() {
	p := Pair[string, int]{"ada", 90}
	fmt.Println(p.Flip()) // => {90 ada}
}
```

`var zero T` is a trick worth remembering: it's how you return "nothing" when you don't know the type.

Use generics for containers and slice helpers. If a function only calls a method on its argument, an interface is simpler.
