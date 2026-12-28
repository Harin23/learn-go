# Notes: Goroutines

## 1. One loop versus many workers

In Node, your JS runs on one thread. While one function runs, nothing else does, and `await` is where you give others a turn. That's why JS needs `async` all over the place.

In Go, a **goroutine** is a function running on its own, alongside the rest. Go spreads goroutines over all your CPU cores. They're cheap, so having thousands is normal.

| Node | Go |
|---|---|
| `await fetch(url)` | Just call it. Only this goroutine waits |
| `async` functions and normal functions are different | There's one kind of function |
| Slow maths blocks everything | Slow maths keeps one core busy |
| Only one piece of your JS runs at a time | Your code really does run in parallel |

So ordinary Go code looks synchronous. You only write `go` when you want two things to happen at once.

## 2. `go` starts it, and nobody waits

```go
go fmt.Println("hello from a goroutine")
fmt.Println("main is done") // the program may end before the goroutine prints
```

When `main` returns, the program ends and all other goroutines die. `go f()` gives you nothing back: no promise, no result. You have to arrange the waiting yourself.

## 3. Waiting with `sync.WaitGroup`

```go
var wg sync.WaitGroup
results := make([]int, 3)
for i := range 3 {
	wg.Go(func() {
		results[i] = i * i // each goroutine has its own slot
	})
}
wg.Wait() // blocks until all three have finished
fmt.Println(results) // => [0 1 4]
```

`wg.Go(f)` starts `f` in a goroutine and keeps count. `wg.Wait()` waits until the count is back to zero.

This is `Promise.all` in a few lines, and the trick is worth learning: make the results slice **first**, and let each goroutine write to its own index. No two goroutines touch the same slot, so it's safe.

Older code does the counting by hand: `wg.Add(1)`, then `go func() { defer wg.Done(); ... }()`. `wg.Go` arrived in Go 1.25.

A panic in any goroutine crashes the whole program, and other goroutines can't recover it.

## 4. Data races

A **data race** is when two goroutines use the same variable at the same time and at least one of them writes.

```go
count := 0
var wg sync.WaitGroup
for range 1000 {
	wg.Go(func() { count++ }) // BUG: a data race
}
wg.Wait()
fmt.Println(count) // three runs gave 1000, 993 and 995
```

`count++` is really three steps: read, add, write. Two goroutines can read the same 41, and both write 42. One update is lost. In JS this can't happen, because nothing can run in the middle of `count++`.

A race isn't just a wrong number. The program's behaviour is no longer predictable, and two goroutines writing to one map can crash it with `fatal error: concurrent map writes`.

**Always test concurrent code with `go test -race`.** It reports both places that touched the variable:

```text
WARNING: DATA RACE
Read at 0x00c000018158 by goroutine 8:
  main.main.func1()
      /tmp/race/main.go:12 +0x2e

Previous write at 0x00c000018158 by goroutine 45:
  main.main.func1()
      /tmp/race/main.go:12 +0x44
```

It only finds races that actually happen during the run, so your tests need to be busy.

## 5. Mutex: one at a time, please

```go
type Till struct {
	mu    sync.Mutex // guards coins
	coins map[string]int
}

func (t *Till) Add(who string, n int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.coins[who] += n
}

func main() {
	till := &Till{coins: map[string]int{}}
	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(func() { till.Add("ada", 1) })
	}
	wg.Wait()
	fmt.Println(till.coins["ada"]) // => 1000
}
```

If a goroutine holds the lock, others wait at `Lock()`. Some habits:

- Write `defer mu.Unlock()` on the line after `Lock()`. Then no early return can forget it.
- Lock for **reading** too, not just for writing.
- Use pointer receivers. Copying a struct copies its mutex, and then you have two locks that guard nothing. `go vet` warns about this.
- Put the lock in the type, so callers don't have to think about it.

**Deadlock trap:** a Go mutex can't be locked twice by the same goroutine. If `Transfer` locks the bank and then calls `b.Withdraw`, which locks it again, it waits for itself forever. Either do the work directly, or put the shared part in a private method that expects the lock to be held.

**Atomicity trap:** two safe calls in a row aren't one safe step. Between `Withdraw` and `Deposit`, another goroutine can look and see tokens missing. If two changes belong together, hold the lock for both.

## 6. Three questions before you type `go`

1. **When does it end?** A goroutine that waits forever is a leak, and they pile up.
2. **Who waits for it?** Someone should.
3. **What does it share?** Give it its own slot, use a mutex, or use a channel (next module).

If you can't answer all three, don't start it yet. And if the work is quick, a plain loop is simpler and often faster.
