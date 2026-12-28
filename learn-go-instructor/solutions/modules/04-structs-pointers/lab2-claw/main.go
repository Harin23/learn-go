package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// State is what the claw machine is doing right now.
type State int

const (
	Idle  State = iota // waiting for a coin
	Ready              // paid for: the player can move and grab
)

// String returns "idle" or "ready", and "unknown" for anything else.
func (s State) String() string {
	switch s {
	case Idle:
		return "idle"
	case Ready:
		return "ready"
	}
	return "unknown"
}

// Machine is a claw above a row of prizes. An empty string is an empty slot.
type Machine struct {
	State  State
	Pos    int // which slot the claw is over
	Prizes []string
}

// InsertCoin starts a turn: an idle machine becomes ready, with the claw back at
// slot 0. It returns false if a turn is already running.
func (m *Machine) InsertCoin() bool {
	if m.State != Idle {
		return false
	}
	m.State = Ready
	m.Pos = 0
	return true
}

// Move shifts the claw by delta slots (negative is left). It stops at the first
// and last slots. It does nothing unless the machine is ready.
func (m *Machine) Move(delta int) {
	if m.State != Ready {
		return
	}
	m.Pos = max(0, min(m.Pos+delta, len(m.Prizes)-1))
}

// Grab takes the prize under the claw, empties that slot, and ends the turn. ok
// is false if the slot was empty. If the machine isn't ready, nothing happens and
// Grab returns "", false.
func (m *Machine) Grab() (prize string, ok bool) {
	if m.State != Ready {
		return "", false
	}
	prize = m.Prizes[m.Pos]
	m.Prizes[m.Pos] = ""
	m.State = Idle
	return prize, prize != ""
}

func main() {
	m := &Machine{Prizes: []string{"sock", "plush gopher", "", "keyring", "yo-yo"}}
	input := bufio.NewScanner(os.Stdin)
	fmt.Println("c = coin, l = left, r = right, g = grab, q = quit")
	for {
		draw(m)
		if !input.Scan() {
			return
		}
		switch strings.TrimSpace(input.Text()) {
		case "c":
			if !m.InsertCoin() {
				fmt.Println("You've already paid!")
			}
		case "l":
			m.Move(-1)
		case "r":
			m.Move(1)
		case "g":
			if prize, ok := m.Grab(); ok {
				fmt.Printf("You won: %s!\n", prize)
			} else {
				fmt.Println("Nothing...")
			}
		case "q":
			return
		}
	}
}

func draw(m *Machine) {
	fmt.Println(strings.Repeat("     ", m.Pos) + "  V    [" + m.State.String() + "]")
	for _, p := range m.Prizes {
		if p == "" {
			fmt.Print("[   ]")
		} else {
			fmt.Print("[ ? ]")
		}
	}
	fmt.Print("\n> ")
}
