package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"example.com/learngo/projects/03-leaderboard/internal/api"
	"example.com/learngo/projects/03-leaderboard/internal/board"
)

func main() {
	addr := flag.String("addr", "localhost:8080", "address to listen on")
	data := flag.String("data", "arcade-data.json", "file to keep scores in")
	flag.Parse()

	if err := run(*addr, *data); err != nil {
		log.Fatal(err) // prints, then exits with code 1
	}
}

func run(addr, data string) error {
	b, err := board.Open(data)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           api.New(b),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	stopped := make(chan error, 1)
	go func() {
		<-ctx.Done()
		// ctx is already cancelled, so Shutdown needs a new one.
		wait, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		stopped <- srv.Shutdown(wait)
	}()

	fmt.Printf("leaderboard on http://%s\n", addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}
	if err := <-stopped; err != nil {
		return fmt.Errorf("shut down: %w", err)
	}
	fmt.Println("closed for the night")
	return nil
}
