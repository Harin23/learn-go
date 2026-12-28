package main

import (
	"fmt"
	"sync"
)

// Bank holds everyone's tokens. All its methods can be called from many
// goroutines at once.
type Bank struct {
	mu       sync.Mutex // guards balances
	balances map[string]int
}

// NewBank returns an empty bank.
func NewBank() *Bank {
	return &Bank{balances: map[string]int{}}
}

// Deposit adds n tokens to a customer's balance.
func (b *Bank) Deposit(name string, n int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.balances[name] += n
}

// Withdraw takes n tokens out. It returns false, and changes nothing, if the
// customer doesn't have enough.
func (b *Bank) Withdraw(name string, n int) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.balances[name] < n {
		return false
	}
	b.balances[name] -= n
	return true
}

// Balance returns how many tokens a customer has.
func (b *Bank) Balance(name string) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.balances[name]
}

// Total returns the number of tokens in the whole bank.
func (b *Bank) Total() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	total := 0
	for _, n := range b.balances {
		total += n
	}
	return total
}

// Transfer moves n tokens from one customer to another. It returns false, and
// changes nothing, if there aren't enough. Total must never change because of a
// transfer, not even for a moment.
func (b *Bank) Transfer(from, to string, n int) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.balances[from] < n {
		return false
	}
	b.balances[from] -= n
	b.balances[to] += n
	return true
}

func main() {
	bank := NewBank()
	var wg sync.WaitGroup
	for range 100 { // 100 busy tills
		wg.Go(func() {
			for range 100 {
				bank.Deposit("ada", 1)
			}
		})
	}
	wg.Wait()
	fmt.Println("Ada has", bank.Balance("ada"), "tokens (should be 10000)")

	fmt.Println("Lend Bo 2500:", bank.Transfer("ada", "bo", 2500))
	fmt.Println("Ada:", bank.Balance("ada"), "Bo:", bank.Balance("bo"), "Total:", bank.Total())
}
