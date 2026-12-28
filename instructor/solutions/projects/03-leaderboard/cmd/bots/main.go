package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand/v2"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

var games = []string{"Acorn Drop", "Burrow Blaster", "Tunnel Racer"}

func main() {
	addr := flag.String("addr", "localhost:8080", "address of the server")
	players := flag.Int("players", 20, "how many bots play at once")
	rounds := flag.Int("rounds", 5, "how many scores each bot sends")
	flag.Parse()

	client := &http.Client{Timeout: 10 * time.Second}
	url := "http://" + *addr + "/scores"

	var sent, failed atomic.Int64 // counters that are safe to share
	var wg sync.WaitGroup
	for i := range *players {
		wg.Go(func() {
			for range *rounds {
				if err := post(client, url, fmt.Sprintf("bot-%02d", i+1)); err != nil {
					failed.Add(1)
					fmt.Fprintln(os.Stderr, err)
					continue
				}
				sent.Add(1)
			}
		})
	}
	wg.Wait()

	fmt.Printf("sent %d scores, %d failed\n", sent.Load(), failed.Load())
	if failed.Load() > 0 {
		os.Exit(1)
	}
}

func post(client *http.Client, url, player string) error {
	body, err := json.Marshal(map[string]any{
		"player": player,
		"game":   games[rand.IntN(len(games))],
		"points": rand.IntN(1000),
	})
	if err != nil {
		return fmt.Errorf("%s: %w", player, err)
	}
	resp, err := client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("%s: %w", player, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("%s: server said %s", player, resp.Status)
	}
	return nil
}
