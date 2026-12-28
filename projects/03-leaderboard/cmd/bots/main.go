package main

import (
	"flag"
	"fmt"
)

func main() {
	addr := flag.String("addr", "localhost:8080", "address of the server")
	players := flag.Int("players", 20, "how many bots play at once")
	rounds := flag.Int("rounds", 5, "how many scores each bot sends")
	flag.Parse()

	// TODO: one goroutine per player.
	fmt.Println("TODO:", *players, "bots play", *rounds, "rounds on", *addr)
}
