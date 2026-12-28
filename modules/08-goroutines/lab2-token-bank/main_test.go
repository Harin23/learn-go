package main

import (
	"sync"
	"testing"
)

func TestBankBasics(t *testing.T) {
	b := NewBank()
	b.Deposit("ada", 10)
	b.Deposit("ada", 5)
	b.Deposit("bo", 1)
	if got := b.Balance("ada"); got != 15 {
		t.Errorf("Balance(ada) = %d, want 15", got)
	}
	if got := b.Balance("nobody"); got != 0 {
		t.Errorf("Balance(nobody) = %d, want 0", got)
	}
	if b.Withdraw("ada", 16) {
		t.Error("withdrew 16 tokens from a balance of 15")
	}
	if !b.Withdraw("ada", 15) {
		t.Error("couldn't withdraw the whole balance")
	}
	if got := b.Total(); got != 1 {
		t.Errorf("Total() = %d, want 1", got)
	}
}

func TestBankIsSafe(t *testing.T) {
	b := NewBank()
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			for range 200 {
				b.Deposit("ada", 2)
				b.Withdraw("ada", 1)
				b.Balance("ada")
				b.Total()
			}
		})
	}
	wg.Wait()
	if got := b.Balance("ada"); got != 10000 {
		t.Errorf("Balance(ada) = %d after 10000 deposits of 2 and 10000 withdrawals of 1, want 10000", got)
	}
}

func TestTransfer(t *testing.T) {
	b := NewBank()
	b.Deposit("ada", 10)
	if !b.Transfer("ada", "bo", 4) {
		t.Error("Transfer of 4 out of 10 returned false")
	}
	if b.Transfer("ada", "bo", 7) {
		t.Error("Transfer of 7 out of 6 returned true")
	}
	if a, bo := b.Balance("ada"), b.Balance("bo"); a != 6 || bo != 4 {
		t.Errorf("Ada has %d and Bo has %d, want 6 and 4", a, bo)
	}
	if !b.Transfer("ada", "ada", 6) || b.Balance("ada") != 6 {
		t.Errorf("a transfer to yourself should work and change nothing, but Ada has %d, want 6", b.Balance("ada"))
	}
}

func TestTransferIsAllOrNothing(t *testing.T) {
	b := NewBank()
	b.Deposit("ada", 1000)
	stop := make(chan struct{})
	var movers sync.WaitGroup
	for range 4 {
		movers.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
					b.Transfer("ada", "bo", 1)
					b.Transfer("bo", "ada", 1)
				}
			}
		})
	}
	for range 20000 {
		if got := b.Total(); got != 1000 {
			t.Errorf("in the middle of a transfer the bank held %d tokens, want 1000 at all times", got)
			break
		}
	}
	close(stop)
	movers.Wait()
}
