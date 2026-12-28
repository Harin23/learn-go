package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// RunAll calls every machine at the same time, waits for them all, and returns
// their results in the same order as machines.
func RunAll(machines []func() int) []int {
	results := make([]int, len(machines))
	var wg sync.WaitGroup
	for i, run := range machines {
		wg.Go(func() { results[i] = run() })
	}
	wg.Wait()
	return results
}

// BootAll calls boot for every name at the same time and waits for them all, even
// if some fail. It returns nil if everything worked. Otherwise it returns the
// errors joined together, in the same order as names, each wrapped with its name:
//
//	Acorn Drop: blown fuse
func BootAll(names []string, boot func(name string) error) error {
	errs := make([]error, len(names))
	var wg sync.WaitGroup
	for i, name := range names {
		wg.Go(func() {
			if err := boot(name); err != nil {
				errs[i] = fmt.Errorf("%s: %w", name, err)
			}
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}

func main() {
	start := time.Now()
	machine := func(result int) func() int {
		return func() int {
			time.Sleep(500 * time.Millisecond) // warming up
			return result
		}
	}
	fmt.Println(RunAll([]func() int{machine(1), machine(2), machine(3), machine(4)}))
	fmt.Println("took", time.Since(start).Round(100*time.Millisecond), "(one at a time would take 2s)")

	err := BootAll([]string{"Burrow Blaster", "Acorn Drop", "Tunnel Racer"}, func(name string) error {
		if name == "Acorn Drop" {
			return errors.New("blown fuse")
		}
		return nil
	})
	fmt.Println("problems:", err)
}
