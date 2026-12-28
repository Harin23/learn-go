package main

import (
	"fmt"
)

// Greeting returns "Welcome to the Gopher Arcade, Ada!" for the name "Ada".
// If name is empty, greet "player one" instead.
func Greeting(name string) string {
	// TODO
	return ""
}

// Marquee returns the title in upper case inside a box of stars. The box is
// exactly as wide as it needs to be, and there is no newline at the end:
//
//	***************
//	* ACORN DROP! *
//	***************
//
// Titles only use plain English letters, so len is safe here.
func Marquee(title string) string {
	// TODO: strings.Repeat and strings.ToUpper will help. You'll need to add
	// "strings" to the import list above.
	return ""
}

// PlayerCard returns a line like this one (the balance always has 2 decimals):
//
//	Ada | level 3 | $1.50 | vip: true
func PlayerCard(name string, level int, dollars float64, vip bool) string {
	// TODO
	return ""
}

func main() {
	fmt.Println(Marquee("Gopher Arcade"))
	fmt.Println(Greeting("Ada"))
	fmt.Println(Greeting(""))
	fmt.Println(PlayerCard("Ada", 3, 1.5, true))
}
