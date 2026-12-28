# JavaScript to Go cheat sheet

Print this. The last column says which module explains it.

## The basics

| JavaScript | Go | Module |
|---|---|---|
| `const x = 5` | `x := 5` | 1 |
| `let s; // undefined` | `var s string // ""` | 1 |
| `null`, `undefined` | `nil`, but only for pointers, slices, maps, channels, functions and interfaces | 1, 4 |
| `` `Hi ${name}` `` | `fmt.Sprintf("Hi %s", name)` | 1 |
| `console.log(x)` | `fmt.Println(x)` | 1 |
| `Math.trunc(7 / 2)` | `7 / 2` | 1 |
| `if (name) {}` | `if name != "" {}` | 1 |
| `a ? b : c` | An `if` statement | 2 |
| `while (x) {}` | `for x {}` | 2 |
| `for (let i = 0; i < 3; i++)` | `for i := range 3` | 2 |
| `return { a, b }` | `return a, b` | 2 |
| `(...nums) => {}` | `func(nums ...int) {}` | 2 |
| `try {} finally { close() }` | `defer close()` | 2 |

## Collections

| JavaScript | Go | Module |
|---|---|---|
| `[1, 2]` | `[]int{1, 2}` | 3 |
| `a.push(x)` | `a = append(a, x)` | 3 |
| `a.length` | `len(a)` | 3 |
| `[...a]` | `slices.Clone(a)` | 3 |
| `a.slice(1, 3)` | `slices.Clone(a[1:3])` | 3 |
| `for (const [i, x] of a.entries())` | `for i, x := range a` | 3 |
| `a.map(f)`, `a.filter(f)` | A `for` loop | 3, 7 |
| `a.includes(x)` | `slices.Contains(a, x)` | 3 |
| `new Map()` or `{}` | `map[string]int{}` | 3 |
| `m.has(k)` | `_, ok := m[k]` | 3 |
| `m.delete(k)` | `delete(m, k)` | 3 |
| `s.split(",")` | `strings.Split(s, ",")` | 3 |
| `[...s].length` | `utf8.RuneCountInString(s)` or `len([]rune(s))` | 3 |

## Types

| JavaScript or TypeScript | Go | Module |
|---|---|---|
| `class Player {}` | `type Player struct {}` plus methods | 4 |
| `constructor()` | `func NewPlayer() *Player` | 4 |
| `this` | The receiver: `func (p *Player) Add()` | 4 |
| `const b = a` (the same object) | `b := &a` | 4 |
| `const b = { ...a }` (a copy) | `b := a` | 4 |
| `extends` | Embedding, which isn't inheritance | 4 |
| `enum` | A named type with `iota` | 4 |
| `interface Game { play(): void }` | `type Game interface { Play() }` | 5 |
| `implements Game` | Nothing: it's automatic | 5 |
| `unknown` | `any` | 5 |
| `typeof x === "string"` | `s, ok := x.(string)` | 5 |
| `export` | Start the name with a capital letter | 1, 7 |
| `function f<T>(x: T)` | `func f[T any](x T)` | 7 |

## Errors

| JavaScript | Go | Module |
|---|---|---|
| `throw new Error("no")` | `return errors.New("no")` | 6 |
| `try { f() } catch (e) {}` | `if err := f(); err != nil {}` | 6 |
| `new Error("load", { cause: e })` | `fmt.Errorf("load: %w", err)` | 6 |
| `e instanceof NotFound` | `errors.AsType[NotFound](err)` | 6 |
| `e === ErrClosed` | `errors.Is(err, ErrClosed)` | 6 |

## Doing many things at once

| JavaScript | Go | Module |
|---|---|---|
| `await f()` | `f()` | 8 |
| `f()` without waiting | `go f()` | 8 |
| `Promise.all` | `sync.WaitGroup` and a results slice | 8 |
| `Promise.race` | `select` | 9 |
| `AbortController` | `context.WithCancel` | 9 |
| `setTimeout(f, 1000)` | `time.AfterFunc(time.Second, f)` | 9 |
| `await sleep(1000)` | `time.Sleep(time.Second)` | 8 |

## Projects and servers

| JavaScript | Go | Module |
|---|---|---|
| `package.json` | `go.mod` | 7 |
| `npm install x` | `go get x` | 7 |
| `npm test` | `go test ./...` | 7 |
| `expect(got).toBe(want)` | `if got != want { t.Errorf(...) }` | 7 |
| `JSON.stringify(x)` | `json.Marshal(x)` | 10 |
| `JSON.parse(s)` | `json.Unmarshal(data, &x)` | 10 |
| `fs.readFileSync(p)` | `os.ReadFile(p)` | 10 |
| `app.get("/x/:id", h)` | `mux.HandleFunc("GET /x/{id}", h)` | 10 |
| `req.params.id` | `r.PathValue("id")` | 10 |

## Habits to leave behind

1. **Waiting for an exception.** Check `err` on the next line.
2. **Reaching for a package first.** The standard library covers most of what you'd install.
3. **Clever chains.** Three plain lines beat one smart one.
4. **Classes with deep family trees.** Use small structs and small interfaces.
5. **`async` everywhere.** Write plain code, and add `go` only where things should overlap.
