package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// CountPlays counts how often each game appears in the log. It always returns a
// map you can write to, even for an empty log.
func CountPlays(log []string) map[string]int {
	counts := map[string]int{}
	for _, game := range log {
		counts[game]++
	}
	return counts
}

// MostPlayed returns the game with the highest count. If games are tied, the one
// that comes first alphabetically wins. ok is false if there are no counts.
func MostPlayed(counts map[string]int) (game string, ok bool) {
	for _, name := range slices.Sorted(maps.Keys(counts)) {
		if !ok || counts[name] > counts[game] {
			game, ok = name, true
		}
	}
	return game, ok
}

// Initials returns a three-character score tag: the first three characters of
// the name in upper case. Short names are padded with dashes.
//
//	"gopher" -> "GOP"    "Bo" -> "BO-"    "åsa" -> "ÅSA"    "" -> "---"
func Initials(name string) string {
	r := []rune(strings.ToUpper(name) + "---")
	return string(r[:3])
}

func main() {
	log := []string{
		"Burrow Blaster", "Acorn Drop", "Tunnel Racer",
		"Acorn Drop", "Burrow Blaster", "Acorn Drop",
	}
	counts := CountPlays(log)
	fmt.Println(counts)
	if game, ok := MostPlayed(counts); ok {
		fmt.Printf("Most played: %s (%d plays)\n", game, counts[game])
	}
	for _, name := range []string{"gopher", "Bo", "åsa", "🎮 fan"} {
		fmt.Printf("%-8s %s\n", name, Initials(name))
	}
}
