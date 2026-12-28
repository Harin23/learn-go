// This demo only uses what kit exports. You don't need to change it.
package main

import (
	"fmt"

	"example.com/learngo/modules/07-packages-tests-generics/lab1-toolkit/kit"
)

type play struct {
	Player string
	Game   string
	Score  int
}

func main() {
	plays := []play{
		{"Ada", "Acorn Drop", 900},
		{"Bo", "Acorn Drop", 120},
		{"Cleo", "Tunnel Racer", 640},
	}

	good := kit.Filter(plays, func(p play) bool { return p.Score > 500 })
	names := kit.Map(good, func(p play) string { return p.Player })
	fmt.Println("over 500:", names)
	fmt.Println("plays per game:", kit.CountBy(plays, func(p play) string { return p.Game }))

	var trays kit.Stack[string]
	trays.Push("bottom tray")
	trays.Push("top tray")
	for trays.Len() > 0 {
		tray, _ := trays.Pop()
		fmt.Println("took the", tray)
	}
}
