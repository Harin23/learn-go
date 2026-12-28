package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestWaitForCoin(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		coins := make(chan int, 1)
		go func() {
			time.Sleep(2 * time.Second)
			coins <- 25
		}()
		start := time.Now()
		if coin, ok := WaitForCoin(coins, time.Second); coin != 0 || ok {
			t.Errorf("no coin yet: got %d, %t, want 0, false", coin, ok)
		}
		if took := time.Since(start); took != time.Second {
			t.Errorf("gave up after %v, want 1s", took)
		}
		if coin, ok := WaitForCoin(coins, time.Minute); coin != 25 || !ok {
			t.Errorf("got %d, %t, want 25, true", coin, ok)
		}
		if took := time.Since(start); took != 2*time.Second {
			t.Errorf("the coin arrived after 2s, but WaitForCoin returned after %v", took)
		}
	})
}

// player answers after wait, or stops when it's told to.
func player(name string, wait time.Duration, stopped func(string)) Player {
	return func(ctx context.Context) string {
		select {
		case <-time.After(wait):
			return name
		case <-ctx.Done():
			stopped(name)
			return ""
		}
	}
}

func TestFastest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		var stopped []string
		onStop := func(name string) { mu.Lock(); stopped = append(stopped, name); mu.Unlock() }

		start := time.Now()
		got, err := Fastest(t.Context(),
			player("slow", time.Hour, onStop),
			player("fast", time.Second, onStop),
			player("slower", 2*time.Hour, onStop),
		)
		if got != "fast" || err != nil {
			t.Errorf("got %q, %v, want \"fast\", <nil>", got, err)
		}
		if took := time.Since(start); took != time.Second {
			t.Errorf("took %v, want 1s (did you wait for everyone?)", took)
		}
		synctest.Wait() // until every goroutine has finished or is stuck
		mu.Lock()
		defer mu.Unlock()
		slices.Sort(stopped)
		if want := []string{"slow", "slower"}; !slices.Equal(stopped, want) {
			t.Errorf("players told to stop: %q, want %q", stopped, want)
		}
	})
}

func TestFastestCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		// This player ignores ctx, so Fastest has to notice by itself.
		stubborn := func(context.Context) string { time.Sleep(time.Hour); return "late" }
		start := time.Now()
		got, err := Fastest(ctx, stubborn, stubborn)
		if got != "" || !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("got %q, %v, want \"\", %v", got, err, context.DeadlineExceeded)
		}
		if took := time.Since(start); took != time.Second {
			t.Errorf("returned after %v, want 1s", took)
		}
		time.Sleep(2 * time.Hour) // the stubborn players finish now, and must not get stuck
	})
}

func TestServeAll(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		busy, most := 0, 0
		serve := func(name string) string {
			mu.Lock()
			busy++
			most = max(most, busy)
			mu.Unlock()
			time.Sleep(time.Second)
			mu.Lock()
			busy--
			mu.Unlock()
			return "hi " + name
		}
		var customers, want []string
		for i := range 10 {
			customers = append(customers, fmt.Sprint(i))
			want = append(want, fmt.Sprint("hi ", i))
		}
		start := time.Now()
		if got := ServeAll(3, customers, serve); !slices.Equal(got, want) {
			t.Errorf("got  %q\nwant %q", got, want)
		}
		if most != 3 {
			t.Errorf("at the busiest moment %d customers were being served, want 3", most)
		}
		if took := time.Since(start); took != 4*time.Second {
			t.Errorf("10 customers with 3 workers took %v, want 4s", took)
		}
		if got := ServeAll(3, nil, serve); len(got) != 0 {
			t.Errorf("no customers: got %q, want nothing", got)
		}
	})
}
