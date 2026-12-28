package main

import (
	"errors"
	"fmt"
	"testing"
)

func newCounter() *Counter {
	return &Counter{Prizes: map[string]*Prize{
		"yo-yo": {Cost: 50, Stock: 2},
		"slime": {Cost: 10, Stock: 0},
	}}
}

func TestRedeemSuccess(t *testing.T) {
	c := newCounter()
	left, err := c.Redeem("yo-yo", 70)
	if err != nil || left != 20 {
		t.Errorf("Redeem(yo-yo, 70) = %d, %v, want 20, <nil>", left, err)
	}
	if got := c.Prizes["yo-yo"].Stock; got != 1 {
		t.Errorf("stock is %d after redeeming one of 2, want 1", got)
	}
	if left, err := c.Redeem("yo-yo", 50); err != nil || left != 0 {
		t.Errorf("exactly enough tickets: got %d, %v, want 0, <nil>", left, err)
	}
}

func TestRedeemErrors(t *testing.T) {
	tests := []struct {
		prize   string
		tickets int
		is      error
		text    string
	}{
		{"pony", 999, ErrUnknownPrize, `redeem "pony": unknown prize`},
		{"slime", 999, ErrOutOfStock, `redeem "slime": out of stock`},
		{"slime", 1, ErrOutOfStock, `redeem "slime": out of stock`},
		{"yo-yo", 20, NotEnoughTicketsError{Need: 50, Have: 20}, `redeem "yo-yo": need 50 tickets, have 20`},
	}
	for _, tt := range tests {
		left, err := newCounter().Redeem(tt.prize, tt.tickets)
		if err == nil {
			t.Errorf("Redeem(%q, %d) returned no error", tt.prize, tt.tickets)
			continue
		}
		if !errors.Is(err, tt.is) {
			t.Errorf("Redeem(%q, %d): errors.Is(err, %#v) is false (did you wrap with %%w?)", tt.prize, tt.tickets, tt.is)
		}
		if err.Error() != tt.text {
			t.Errorf("Redeem(%q, %d) error text\n got %s\nwant %s", tt.prize, tt.tickets, err, tt.text)
		}
		if left != 0 {
			t.Errorf("Redeem(%q, %d) returned %d tickets with an error, want 0", tt.prize, tt.tickets, left)
		}
	}
}

func TestRedeemFailureChangesNothing(t *testing.T) {
	c := newCounter()
	if _, err := c.Redeem("yo-yo", 1); err == nil {
		t.Fatal("Redeem(yo-yo, 1) should fail")
	}
	if got := c.Prizes["yo-yo"].Stock; got != 2 {
		t.Errorf("a failed redeem changed the stock from 2 to %d", got)
	}
}

func TestExplain(t *testing.T) {
	again := func(err error) error { return fmt.Errorf("till 4: %w", fmt.Errorf("redeem: %w", err)) }
	tests := []struct {
		err  error
		want string
	}{
		{nil, "Enjoy your prize!"},
		{ErrUnknownPrize, "We don't have that one."},
		{again(ErrUnknownPrize), "We don't have that one."},
		{again(ErrOutOfStock), "Sorry, someone got the last one."},
		{NotEnoughTicketsError{Need: 50, Have: 20}, "Just 30 more tickets to go!"},
		{again(NotEnoughTicketsError{Need: 9, Have: 2}), "Just 7 more tickets to go!"},
		{errors.New("fire alarm"), "Please ask a member of staff."},
	}
	for _, tt := range tests {
		if got := Explain(tt.err); got != tt.want {
			t.Errorf("Explain(%v) = %q, want %q", tt.err, got, tt.want)
		}
	}
}
