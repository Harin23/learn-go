package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	game := NewGame()
	fmt.Println("You wake up in the ball pit. It's dark, and it smells of feet.")
	fmt.Println(game.Look())

	input := bufio.NewScanner(os.Stdin)
	for !game.Over() {
		fmt.Print("> ")
		if !input.Scan() {
			fmt.Println()
			return
		}
		fmt.Println(game.Do(input.Text()))
	}
}
