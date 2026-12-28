package main

import (
	"flag"
	"fmt"
)

func main() {
	addr := flag.String("addr", "localhost:8080", "address to listen on")
	data := flag.String("data", "arcade-data.json", "file to keep scores in")
	flag.Parse()

	// TODO: open the board, then start the server.
	fmt.Println("TODO: serve", *data, "on", *addr)
}
