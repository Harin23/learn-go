# Answer key

Each question is worth 5 points: 2 for being correct, 2 for the reason, and 1 for being specific. Other answers can earn full points if the reasoning holds.

## Module 1

1. **`float64(5 / 2)`:** both numbers are whole, so the division happens first and gives 2. The conversion comes too late. Smallest fix: `5.0 / 2`, or `float64(5) / 2`.
2. **Zero values:** every variable starts with a usable value for its type (`0`, `""`, `false`, `nil`). It prevents "undefined is not a function" and `NaN` spreading through sums. The new risk is that you can't tell "not set" from a real zero, for example a score of 0 and a missing score.
3. **Unused variables are errors:** opinion, so grade the reasoning. For: it catches typos and leftovers, and keeps imports honest. Against: it's annoying while you're experimenting. A good answer weighs both.

## Module 2

1. **Jackpot last:** `switch` takes the first true case, so 777 would match "500 to 999" and pay 12. 1554 would pay 25.
2. **`defer` and `finally`:** `defer` puts the clean-up next to the thing it cleans up, and needs no extra nesting. `finally` runs at the end of a block rather than the whole function, and shows clearly where the protected part ends.
3. **`NewCounter`:** `n` belongs to the closure. Go keeps it alive (on the heap) for as long as the returned function exists. Every call to `NewCounter` makes a new `n`, so counters don't share.

## Module 3

1. **`b := a[1:3]`:** changing items (`b[0] = x`) always shows up in `a`. `append` writes into `a`'s array if `b` has spare capacity, as it does here if `a` has more than 3 items (or room for more). If there's no room, it copies to a new array, and from then on they're separate.
2. **Ties:** map order is random, so whichever tied game came up first would win, and the answer would change between runs. Go through the sorted keys, or compare names when counts are equal.
3. **`len("Åsa")`:** `len` counts bytes, and `Å` takes two in UTF-8. Bytes are right for storage and network limits, or when slicing at a position that `strings.Index` returned.

## Module 4

1. **Value receiver:** the method gets a copy of the player, changes the copy, and throws it away on return. The fix is `func (p *Player)`.
2. **Passing a copy:** when the function shouldn't be able to change it, when the value is small, or when goroutines would otherwise share it. It also makes code easier to follow, because you know nothing changes behind your back.
3. **`Idle` first:** a new `Machine{}` is then idle without any setup. With `Ready` first, every new machine would start with a free turn.

## Module 5

1. **No `implements`:** a type satisfies an interface by having its methods, so the author of the game doesn't need to know about `Game`. TypeScript also compares structure and not names. A difference is that Go interfaces only list methods, and exist at run time.
2. **A filename instead of `io.Writer`:** you couldn't print to the screen, send it over a network, or test it without touching the disk. Wrapping it in `CountingWriter` would be impossible too.
3. **When not to:** when there's one type and no need for a fake, or "just in case". An interface you don't need hides the real type, and adds a step for the reader. You can add one later without changing the type.

## Module 6

1. **Comparing text:** it breaks if someone rewords the message, and if the error is wrapped with context. Use `errors.Is` with a sentinel, or `errors.AsType` for a type.
2. **`%v` and not `%w`:** when the inner error is a detail that callers shouldn't depend on. If you wrap a database library's error, switching libraries can break your callers.
3. **Compared with `try/catch`:** missing: short code, one place for handling, and stack traces. Gained: you see every place that can fail, errors get context on the way up, and nothing is skipped by surprise.

## Module 7

1. **Hardest bug:** depends on the student. Often it's bug 4 (free visitors on a weekend) or bug 5 (seniors on a weekend), because they need two conditions together. Look for the exact test case.
2. **100% coverage:** it only says that lines ran, not that results were checked or edges tried. Ages 4, 10, 30, 70 and -1, with one weekend case, run every line of `price.go`, and still miss `age <= 13`.
3. **Generic or interface:** generics when the same code works on different types and the type matters to the caller (containers, `Map`). Interfaces when you need behaviour, or a mix of types in one slice.

## Module 8

1. **`count++`:** it's a read, an add and a write. Node runs one piece of JS at a time, so nothing can get in between. Goroutines run in parallel, so two can read the same value and one update is lost.
2. **`RunAll` without a mutex:** each goroutine writes to its own element, and nobody reads until `Wait` returns. It becomes unsafe with `append`, with a shared index, or if someone reads before `Wait`.
3. **`Withdraw` then `Deposit`:** between the calls, another goroutine can see tokens missing from the total. There's no data race, because every access is locked. It's a logic problem: two steps that should be one.

## Module 9

1. **Only the sender closes:** sending on a closed channel panics, and a receiver can't know whether another send is on its way. The sender does know when it's done.
2. **The losers:** their context is cancelled when `Fastest` returns, so they can stop early. The channel has room for every answer, so even a loser that ignores the context can send its answer and finish.
3. **Compared with `Promise.race`:** in JS, the losing promises carry on, because nothing tells them to stop. `Fastest` cancels them, and it also gives up when the caller's context does.

## Module 10

1. **`"tokns"`:** it stores Pong with 0 tokens. Unknown fields are ignored, and the missing one gets its zero value. It's the API's job to check values, for example by requiring at least 1 token, or by calling `DisallowUnknownFields` on the decoder.
2. **Mutex:** each request has its own goroutine, so two handlers can use the map at the same moment. Node runs one piece of JS at a time.
3. **Express and `net/http`:** opinion. Often missed: `res.json`, body parsing, ready-made middleware. Often simpler: no dependencies, testing with `httptest`, one binary to deploy.
