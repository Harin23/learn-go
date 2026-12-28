package main

import (
	"errors"
	"fmt"
)

var (
	ErrUnknownPrize = errors.New("unknown prize")
	ErrOutOfStock   = errors.New("out of stock")
)

// NotEnoughTicketsError says how many tickets a prize costs and how many the
// customer has.
type NotEnoughTicketsError struct {
	Need, Have int
}

// Error returns a message like "need 50 tickets, have 20".
func (e NotEnoughTicketsError) Error() string {
	return fmt.Sprintf("need %d tickets, have %d", e.Need, e.Have)
}

// Prize is one kind of prize on the shelf.
type Prize struct {
	Cost  int
	Stock int
}

// Counter is the prize counter, with prizes by name.
type Counter struct {
	Prizes map[string]*Prize
}

// Redeem swaps tickets for one prize, and returns the tickets left over.
//
// It checks for problems in this order: ErrUnknownPrize, ErrOutOfStock, then
// NotEnoughTicketsError. Every error is wrapped with the prize's name:
//
//	redeem "yo-yo": out of stock
//
// If it fails, nothing changes and it returns 0 tickets with the error.
func (c *Counter) Redeem(name string, tickets int) (left int, err error) {
	p, ok := c.Prizes[name]
	if !ok {
		return 0, fmt.Errorf("redeem %q: %w", name, ErrUnknownPrize)
	}
	if p.Stock == 0 {
		return 0, fmt.Errorf("redeem %q: %w", name, ErrOutOfStock)
	}
	if tickets < p.Cost {
		return 0, fmt.Errorf("redeem %q: %w", name, NotEnoughTicketsError{Need: p.Cost, Have: tickets})
	}
	p.Stock--
	return tickets - p.Cost, nil
}

// Explain turns an error from Redeem into something you'd say to a customer. The
// error may have been wrapped again on its way here.
//
//	nil                      "Enjoy your prize!"
//	ErrUnknownPrize          "We don't have that one."
//	ErrOutOfStock            "Sorry, someone got the last one."
//	NotEnoughTicketsError    "Just 30 more tickets to go!"
//	anything else            "Please ask a member of staff."
func Explain(err error) string {
	if err == nil {
		return "Enjoy your prize!"
	}
	if errors.Is(err, ErrUnknownPrize) {
		return "We don't have that one."
	}
	if errors.Is(err, ErrOutOfStock) {
		return "Sorry, someone got the last one."
	}
	if e, ok := errors.AsType[NotEnoughTicketsError](err); ok {
		return fmt.Sprintf("Just %d more tickets to go!", e.Need-e.Have)
	}
	return "Please ask a member of staff."
}

func main() {
	counter := &Counter{Prizes: map[string]*Prize{
		"sticker":      {Cost: 5, Stock: 100},
		"yo-yo":        {Cost: 50, Stock: 1},
		"plush gopher": {Cost: 500, Stock: 2},
	}}
	tickets := 120
	for _, want := range []string{"yo-yo", "yo-yo", "plush gopher", "pony", "sticker"} {
		left, err := counter.Redeem(want, tickets)
		fmt.Printf("%-13s %s\n", want, Explain(err))
		if err != nil {
			fmt.Println("              (log:", err.Error()+")")
			continue
		}
		tickets = left
	}
	fmt.Println("tickets left:", tickets)
}
