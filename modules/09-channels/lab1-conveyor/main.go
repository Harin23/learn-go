package main

import (
	"fmt"
)

// Load returns a belt straight away, then puts the items on it one by one in the
// background. It closes the belt after the last item.
func Load(items ...string) <-chan string {
	// TODO
	belt := make(chan string)
	close(belt)
	return belt
}

// Unload takes items off the belt until it's closed, and returns them in order.
func Unload(belt <-chan string) []string {
	// TODO
	return nil
}

// Merge puts everything from all the belts onto one new belt, in whatever order it
// arrives. A slow belt must not hold up the others. The new belt is closed once
// all the others are finished.
func Merge(belts ...<-chan string) <-chan string {
	// TODO: one goroutine per belt, and one more to close the new belt
	out := make(chan string)
	close(out)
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
