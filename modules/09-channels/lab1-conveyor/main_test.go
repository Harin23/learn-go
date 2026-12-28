package main

import (
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

// These tests run with a fake clock (see module 8), and fail if any goroutine is
// left behind.

func TestLoad(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		belt := Load("a", "b")
		for _, want := range []string{"a", "b"} {
			if got, ok := <-belt; got != want || !ok {
				t.Errorf("got %q (open: %t), want %q", got, ok, want)
			}
		}
		if extra, ok := <-belt; ok {
			t.Errorf("got an extra item %q, want the belt to be closed", extra)
		}
	})
}

func TestUnload(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		belt := make(chan string)
		go func() {
			defer close(belt)
			for _, s := range []string{"a", "b", "c"} {
				time.Sleep(time.Second)
				belt <- s
			}
		}()
		got := Unload(belt)
		if want := []string{"a", "b", "c"}; !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
			for range belt { // let the sender finish
			}
		}
	})
}

func TestMerge(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		slow := func(wait time.Duration, items ...string) <-chan string {
			ch := make(chan string)
			go func() {
				defer close(ch)
				for _, s := range items {
					time.Sleep(wait)
					ch <- s
				}
			}()
			return ch
		}

		start := time.Now()
		var got []string
		slowBelt, fastBelt := slow(time.Hour, "slow 1", "slow 2"), slow(time.Second, "fast 1", "fast 2", "fast 3")
		for item := range Merge(slowBelt, fastBelt) {
			got = append(got, item)
			if len(got) == 3 && time.Since(start) != 3*time.Second {
				t.Errorf("the slow belt held up the fast one: 3 items took %v, want 3s", time.Since(start))
			}
		}
		want := []string{"fast 1", "fast 2", "fast 3", "slow 1", "slow 2"}
		if !slices.Equal(got, want) {
			t.Errorf("got  %q\nwant %q", got, want)
			for range slowBelt { // let the senders finish
			}
			for range fastBelt {
			}
		}

		if _, ok := <-Merge(); ok {
			t.Error("merging no belts should give a closed belt")
		}
	})
}
