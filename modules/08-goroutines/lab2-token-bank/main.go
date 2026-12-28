package main

import (
	"fmt"
	"sync"
)

// Bank holds everyone's tokens. All its methods can be called from many
// goroutines at once.
type Bank struct {
	// TODO: add a mutex. What does it guard?
	balances map[string]int
}

// NewBank returns an empty bank.
func NewBank() *Bank {
	return &Bank{balances: map[string]int{}}
}

// Deposit adds n tokens to a customer's balance.
func (b *Bank) Deposit(name string, n int) {
	// TODO
}

// Withdraw takes n tokens out. It returns false, and changes nothing, if the
// customer doesn't have enough.
func (b *Bank) Withdraw(name string, n int) bool {
	// TODO
	return false
}

// Balance returns how many tokens a customer has.
func (b *Bank) Balance(name string) int {
	// TODO
	return -1
}

// Total returns the number of tokens in the whole bank.
func (b *Bank) Total() int {
	// TODO
	return -1
}

// Transfer moves n tokens from one customer to another. It returns false, and
// changes nothing, if there aren't enough. Total must never change because of a
// transfer, not even for a moment.
func (b *Bank) Transfer(from, to string, n int) bool {
	// TODO
	return false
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
