package main

import (
	"fmt"
	"sync"
)

// Load returns a belt straight away, then puts the items on it one by one in the
// background. It closes the belt after the last item.
func Load(items ...string) <-chan string {
	belt := make(chan string)
	go func() {
		defer close(belt)
		for _, item := range items {
			belt <- item
		}
	}()
	return belt
}

// Unload takes items off the belt until it's closed, and returns them in order.
func Unload(belt <-chan string) []string {
	var items []string
	for item := range belt {
		items = append(items, item)
	}
	return items
}

// Merge puts everything from all the belts onto one new belt, in whatever order it
// arrives. A slow belt must not hold up the others. The new belt is closed once
// all the others are finished.
func Merge(belts ...<-chan string) <-chan string {
	out := make(chan string)
	var wg sync.WaitGroup
	for _, belt := range belts {
		wg.Go(func() {
			for item := range belt {
				out <- item
			}
		})
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

func main() {
	toys := Load("yo-yo", "plush gopher", "slime")
	snacks := Load("popcorn", "gum")
	for item := range Merge(toys, snacks) {
		fmt.Println("arrived:", item)
	}
	fmt.Println("in order:", Unload(Load("a", "b", "c")))
}
