package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	top := flag.Int("top", 3, "how many players to show")
	flag.Parse()

	scores, bad := readScores(os.Stdin)
	fmt.Println("GOPHER ARCADE SCORE REPORT")
	printPlayers(scores, *top)
	printGames(scores)
	fmt.Printf("\nSkipped %d bad lines\n", bad)
}

type score struct {
	player, game string
	points       int
}

func readScores(r io.Reader) (scores []score, bad int) {
	input := bufio.NewScanner(r)
	for input.Scan() {
		if strings.TrimSpace(input.Text()) == "" {
			continue
		}
		s, ok := parseLine(input.Text())
		if !ok {
			bad++
			continue
		}
		scores = append(scores, s)
	}
	return scores, bad
}

func parseLine(line string) (score, bool) {
	parts := strings.Split(line, ",")
	if len(parts) != 3 {
		return score{}, false
	}
	player, game := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
	points, err := strconv.Atoi(strings.TrimSpace(parts[2]))
	if player == "" || game == "" || err != nil {
		return score{}, false
	}
	return score{player, game, points}, true
}

func printPlayers(scores []score, top int) {
	totals := map[string]int{}
	for _, s := range scores {
		totals[s.player] += s.points
	}
	// Start in alphabetical order. A stable sort then keeps ties that way.
	players := slices.Sorted(maps.Keys(totals))
	slices.SortStableFunc(players, func(a, b string) int { return totals[b] - totals[a] })

	fmt.Println("\nTOP PLAYERS")
	for i, p := range players[:max(0, min(top, len(players)))] {
		fmt.Printf("%d. %-12s %6d\n", i+1, p, totals[p])
	}
}

func printGames(scores []score) {
	plays := map[string]int{}
	best := map[string]score{}
	for _, s := range scores {
		plays[s.game]++
		if b, ok := best[s.game]; !ok || s.points > b.points {
			best[s.game] = s
		}
	}
	fmt.Println("\nGAMES")
	for _, g := range slices.Sorted(maps.Keys(plays)) {
		fmt.Printf("%s: %d plays, best %d by %s\n", g, plays[g], best[g].points, best[g].player)
	}
}
