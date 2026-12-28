package main

import (
	"fmt"
)

// TopScores returns the n highest scores, highest first. If there are fewer than
// n scores, it returns all of them. It must not change the scores slice.
func TopScores(scores []int, n int) []int {
	// TODO
	return nil
}

// RemoveAt returns the scores without the one at index i. If i is out of range,
// it returns all the scores. It must not change the scores slice.
func RemoveAt(scores []int, i int) []int {
	// TODO
	return nil
}

func main() {
	board := []int{420, 9001, 128, 777, 3000}
	fmt.Println("All scores:     ", board)
	fmt.Println("Top 3:          ", TopScores(board, 3))
	fmt.Println("Cheater removed:", RemoveAt(board, 1))
	fmt.Println("All scores:     ", board, "<- should look just like the first line")
}
