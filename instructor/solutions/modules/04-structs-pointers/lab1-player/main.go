package main

import "fmt"

// Player is one customer's account.
type Player struct {
	Name    string
	Tokens  int
	Tickets int
}

// NewPlayer returns a player with 3 free tokens and no tickets.
func NewPlayer(name string) *Player {
	return &Player{Name: name, Tokens: 3}
}

// The next two methods come from the old system. Players say they don't work.
// Fix the signatures as well as the bodies.

// AddTokens adds n tokens to the player's balance.
func (p *Player) AddTokens(n int) {
	p.Tokens += n
}

// Spend uses up one token. It returns false, and changes nothing, if the player
// has none left.
func (p *Player) Spend() bool {
	if p.Tokens == 0 {
		return false
	}
	p.Tokens--
	return true
}

// GiveTickets moves n tickets from p to other and returns true. If p doesn't have
// enough, or n isn't positive, it changes nothing and returns false.
func (p *Player) GiveTickets(other *Player, n int) bool {
	if n <= 0 || p.Tickets < n {
		return false
	}
	p.Tickets -= n
	other.Tickets += n
	return true
}

func main() {
	ada, bo := NewPlayer("Ada"), NewPlayer("Bo")
	ada.AddTokens(2)
	for ada.Spend() {
		ada.Tickets += 10
	}
	fmt.Println("Bo gets 20 tickets:  ", ada.GiveTickets(bo, 20))
	fmt.Println("Bo gets 9000 tickets:", ada.GiveTickets(bo, 9000))
	fmt.Printf("%+v\n%+v\n", *ada, *bo)
}
