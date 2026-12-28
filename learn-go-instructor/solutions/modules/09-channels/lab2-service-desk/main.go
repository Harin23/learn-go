package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// WaitForCoin waits for a coin, but no longer than patience. It returns the coin
// and true, or 0 and false if time ran out.
func WaitForCoin(coins <-chan int, patience time.Duration) (coin int, ok bool) {
	select {
	case coin := <-coins:
		return coin, true
	case <-time.After(patience):
		return 0, false
	}
}

// Player tries to answer a question. It should stop early if ctx is cancelled.
type Player func(ctx context.Context) string

// Fastest asks all the players at the same time and returns the first answer. It
// then cancels the context that the others were given, so they can stop.
//
// If ctx is cancelled before anyone answers, it returns "" and ctx.Err(). Either
// way, no goroutine may be left stuck.
func Fastest(ctx context.Context, players ...Player) (string, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Room for every answer, so the losers can always send theirs and finish.
	answers := make(chan string, len(players))
	for _, play := range players {
		go func() { answers <- play(ctx) }()
	}
	select {
	case a := <-answers:
		return a, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// ServeAll runs serve for every customer, with at most workers of them at the same
// time. It returns the results in the same order as customers.
func ServeAll(workers int, customers []string, serve func(string) string) []string {
	results := make([]string, len(customers))
	queue := make(chan int) // positions in customers
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for i := range queue {
				results[i] = serve(customers[i])
			}
		})
	}
	for i := range customers {
		queue <- i
	}
	close(queue)
	wg.Wait()
	return results
}

func main() {
	coins := make(chan int, 1)
	coins <- 25
	fmt.Println(WaitForCoin(coins, 100*time.Millisecond))
	fmt.Println(WaitForCoin(coins, 100*time.Millisecond))

	player := func(name string, wait time.Duration) Player {
		return func(ctx context.Context) string {
			select {
			case <-time.After(wait):
				return name
			case <-ctx.Done():
				return name + " was told to stop"
			}
		}
	}
	winner, err := Fastest(context.Background(),
		player("tortoise", 2*time.Second), player("hare", 50*time.Millisecond))
	fmt.Println("winner:", winner, "error:", err)

	start := time.Now()
	fmt.Println(ServeAll(2, []string{"Ada", "Bo", "Cleo", "Dev"}, func(name string) string {
		time.Sleep(200 * time.Millisecond)
		return "ticket for " + name
	}))
	fmt.Println("4 customers, 2 workers, took", time.Since(start).Round(100*time.Millisecond))
}
