package main

import "fmt"

// Game is anything that can be played in a tournament.
type Game interface {
	Name() string
	Play(skill int) int // returns the score
}

// Each cabinet needs the two Game methods. The scoring rules are:
//
//	Pinball  skill * 100, plus its Bonus           name: "Pinball"
//	Racer    skill * TopSpeed                      name: "Racer"
//	Trivia   10 per question, answering at most    name: "Trivia: " and the topic,
//	         skill questions out of Questions      for example "Trivia: Snacks"

type Pinball struct{ Bonus int }

type Racer struct{ TopSpeed int }

type Trivia struct {
	Topic     string
	Questions int
}

func (p Pinball) Name() string       { return "Pinball" }
func (p Pinball) Play(skill int) int { return skill*100 + p.Bonus }

func (r Racer) Name() string       { return "Racer" }
func (r Racer) Play(skill int) int { return skill * r.TopSpeed }

func (t Trivia) Name() string       { return "Trivia: " + t.Topic }
func (t Trivia) Play(skill int) int { return 10 * min(skill, t.Questions) }

// Cabinets returns one of each game, for the demo and the tests.
func Cabinets() []Game {
	return []Game{
		Pinball{Bonus: 50},
		Racer{TopSpeed: 220},
		Trivia{Topic: "Snacks", Questions: 5},
	}
}

// Tournament plays every game once with the given skill. It returns the name and
// score of the game with the highest score. If games are tied, the earlier one
// wins. With no games it returns "", 0. A winning score can be negative!
func Tournament(games []Game, skill int) (name string, score int) {
	for i, g := range games {
		if s := g.Play(skill); i == 0 || s > score {
			name, score = g.Name(), s
		}
	}
	return name, score
}

func main() {
	for _, skill := range []int{0, 3} {
		fmt.Println("skill", skill)
		for _, g := range Cabinets() {
			fmt.Printf("  %-16s %d\n", g.Name(), g.Play(skill))
		}
		name, score := Tournament(Cabinets(), skill)
		fmt.Printf("  best: %s with %d\n", name, score)
	}
}
