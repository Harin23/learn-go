# Notes: Channels, select and context

## 1. A channel is a pipe between goroutines

```go
ch := make(chan string)
go func() {
	ch <- "a prize" // send: the arrow points into the channel
}()
prize := <-ch       // receive: the arrow points out of it
fmt.Println(prize)  // => a prize
```

With a plain channel, the sender waits until someone receives, and the receiver waits until someone sends. It's a handover, not a mailbox. So a channel moves data **and** makes goroutines wait for each other.

This is why the line below is stuck forever: nobody is there to receive. Go notices when *everyone* is stuck, and crashes with `all goroutines are asleep - deadlock!`

```go
ch := make(chan int)
ch <- 1 // waits forever
```

## 2. Buffers

`make(chan int, 3)` has room for three values. Sending only waits when it's full:

```go
ch := make(chan int, 2)
ch <- 1
ch <- 2 // no receiver needed yet
fmt.Println(len(ch), <-ch, <-ch) // => 2 1 2
```

Start without a buffer. Add one when you can say why, and how big.

## 3. Closing, and looping over a channel

Closing says "nothing more is coming". `range` receives until then:

```go
belt := make(chan string)
go func() {
	defer close(belt)
	for _, p := range []string{"sock", "yo-yo"} {
		belt <- p
	}
}()
for p := range belt {
	fmt.Println(p)
	// => sock
	// => yo-yo
}
p, ok := <-belt
fmt.Printf("%q %t\n", p, ok) // => "" false
```

Receiving from a closed channel returns the zero value straight away. The second result tells you whether the value is real.

| | open | closed | nil |
|---|---|---|---|
| send | waits for room | **panics** | waits forever |
| receive | waits for a value | zero value, `false` | waits forever |
| close | fine | **panics** | **panics** |

Two rules follow. **Only the sender closes**, because a receiver can't know whether another send is coming. And with several senders, close once after *all* of them have finished: that's a job for a `WaitGroup` and one more goroutine that waits, then closes.

You don't have to close every channel. Do it when a receiver needs to know you're done.

## 4. Directions

In a signature, say which way the channel goes:

```go
func count(n int) <-chan int { // the caller may only receive
	out := make(chan int)
	go func() {
		defer close(out)
		for i := range n {
			out <- i
		}
	}()
	return out
}

func main() {
	sum := 0
	for v := range count(5) {
		sum += v
	}
	fmt.Println(sum) // => 10
}
```

`<-chan T` is receive-only and `chan<- T` is send-only. This "make it, start a goroutine, return it" shape is called a generator, and you'll see it often.

## 5. `select`: whichever comes first

`select` is a `switch` for channels. It waits until one case can go ahead, and runs that one. If several are ready, it picks at random.

```go
bell := make(chan string)
go func() {
	time.Sleep(20 * time.Millisecond)
	bell <- "ding"
}()

for range 2 {
	select {
	case sound := <-bell:
		fmt.Println(sound) // => ding
	case <-time.After(200 * time.Millisecond):
		fmt.Println("too quiet") // => too quiet
	}
}
```

`time.After(d)` returns a channel that gets a value after `d`, which makes it a timeout. With a `default` case, `select` never waits.

## 6. Stopping goroutines: `context`

You can't kill a goroutine from outside. You have to ask, and it has to listen. The standard way to ask is a `context.Context`:

```go
func worker(ctx context.Context) string {
	select {
	case <-time.After(time.Hour): // slow work
		return "finished"
	case <-ctx.Done(): // this channel closes when ctx is cancelled
		return "stopped: " + ctx.Err().Error()
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel() // always call cancel, even if the timeout fires
	fmt.Println(worker(ctx)) // => stopped: context deadline exceeded
}
```

- `context.Background()` is the starting point. `WithCancel` and `WithTimeout` make children, and cancelling a parent cancels all its children.
- It's always the **first parameter**, called `ctx`. Don't store it in a struct.
- It's like `AbortSignal` in JS, except that nearly everything in Go accepts one.

**The classic leak.** You start three goroutines and return after the first answer. The other two are stuck forever on `results <- answer`, because nobody will receive. Two ways out: give the channel a **buffer with room for everyone**, or have each sender `select` on `ctx.Done()` as well.

## 7. A worker pool

To handle many jobs with only a few workers, let the workers share one channel of jobs. This one adds numbers rather than solving the lab:

```go
jobs := make(chan int)
var mu sync.Mutex
total := 0

var wg sync.WaitGroup
for range 3 { // three workers
	wg.Go(func() {
		for j := range jobs { // each job goes to exactly one worker
			mu.Lock()
			total += j
			mu.Unlock()
		}
	})
}
for j := range 101 {
	jobs <- j
}
close(jobs) // tells the workers to go home
wg.Wait()
fmt.Println(total) // => 5050
```

If you forget `close(jobs)`, the workers wait forever, and so do you.

## 8. Channel or mutex?

- **Mutex:** several goroutines look after the same data, such as a counter, a cache or a map.
- **Channel:** you're handing something over: jobs, results, or a signal to stop.

Beginners reach for channels too often. The mutex version of the token bank is shorter and clearer than any channel version.
