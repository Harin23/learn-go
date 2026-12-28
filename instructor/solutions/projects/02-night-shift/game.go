package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// These are the things that can stop a player.
var (
	ErrNoWay    = errors.New("you can't go that way")
	ErrLocked   = errors.New("the front door is locked, and the lock has no power")
	ErrTooDark  = errors.New("it's too dark to see your own hands in here")
	ErrNothing  = errors.New("nothing happens")
	ErrDontHave = errors.New("you don't have that")
)

// Room is one place on the map.
type Room struct {
	Name  string
	About string
	Exits map[string]string // direction -> room name
	Items []string
	Dark  bool // needs the flashlight
}

// Game is everything that can change while you play. It never prints or reads.
type Game struct {
	rooms   map[string]*Room
	here    *Room
	bag     []string
	powerOn bool
	over    bool
}

// NewGame returns a game with the player in the Lobby.
func NewGame() *Game {
	rooms := []*Room{
		{
			Name:  "Lobby",
			About: "Moonlight falls through the front doors, onto a carpet nobody should look at closely.",
			Exits: map[string]string{"north": "Arcade Floor", "south": "Street"},
			Items: []string{"flashlight"},
		},
		{
			Name:  "Arcade Floor",
			About: "Rows of dark machines. The fuse box on the wall has an empty slot.",
			Exits: map[string]string{"south": "Lobby", "east": "Workshop", "west": "Snack Bar"},
		},
		{
			Name:  "Workshop",
			About: "Half a claw machine waves at you from the bench.",
			Exits: map[string]string{"west": "Arcade Floor"},
			Items: []string{"fuse"},
			Dark:  true,
		},
		{
			Name:  "Snack Bar",
			About: "The popcorn is from this year. Probably.",
			Exits: map[string]string{"east": "Arcade Floor"},
			Items: []string{"popcorn"},
		},
		{Name: "Street", About: "Cold air, streetlights, and a night bus right on time. You escaped!"},
	}
	g := &Game{rooms: map[string]*Room{}}
	for _, r := range rooms {
		g.rooms[r.Name] = r
	}
	g.here = g.rooms["Lobby"]
	return g
}

// Over reports whether the game has ended.
func (g *Game) Over() bool { return g.over }

// Do runs one command and returns the reply.
func (g *Game) Do(command string) string {
	verb, thing, _ := strings.Cut(strings.ToLower(strings.TrimSpace(command)), " ")
	thing = strings.TrimSpace(thing)

	var reply string
	var err error
	switch verb {
	case "look":
		reply = g.Look()
	case "go":
		reply, err = g.move(thing)
	case "take":
		reply, err = g.take(thing)
	case "use":
		reply, err = g.use(thing)
	case "inventory":
		reply = g.inventory()
	case "quit":
		g.over = true
		reply = "You curl up in the ball pit again. Good night."
	default:
		reply = fmt.Sprintf("I don't understand %q. Try look, go, take, use, inventory or quit.", command)
	}
	if err != nil {
		return sentence(err)
	}
	return reply
}

// sentence turns an error, which is lower case by convention, into a reply.
func sentence(err error) string {
	text := err.Error()
	return strings.ToUpper(text[:1]) + text[1:] + "."
}

// Look describes the current room.
func (g *Game) Look() string {
	title := "== " + g.here.Name + " ==\n"
	if g.tooDark() {
		return title + sentence(ErrTooDark)
	}
	text := title + g.here.About
	if len(g.here.Items) > 0 {
		text += "\nYou can see: " + strings.Join(g.here.Items, ", ") + "."
	}
	return text
}

func (g *Game) tooDark() bool {
	return g.here.Dark && !slices.Contains(g.bag, "flashlight")
}

func (g *Game) move(direction string) (string, error) {
	next, ok := g.here.Exits[direction]
	if !ok {
		return "", ErrNoWay
	}
	if next == "Street" {
		if !g.powerOn {
			return "", ErrLocked
		}
		g.over = true
	}
	g.here = g.rooms[next]
	return g.Look(), nil
}

func (g *Game) take(item string) (string, error) {
	if g.tooDark() {
		return "", ErrTooDark
	}
	i := slices.Index(g.here.Items, item)
	if i < 0 {
		return "", fmt.Errorf("there's no %s here", item)
	}
	g.here.Items = slices.Delete(g.here.Items, i, i+1)
	g.bag = append(g.bag, item)
	return "You take the " + item + ".", nil
}

func (g *Game) use(item string) (string, error) {
	i := slices.Index(g.bag, item)
	if i < 0 {
		return "", ErrDontHave
	}
	if item != "fuse" || g.here.Name != "Arcade Floor" {
		return "", ErrNothing
	}
	g.bag = slices.Delete(g.bag, i, i+1)
	g.powerOn = true
	return "The fuse clicks into place. Forty machines wake up and shout INSERT COIN. " +
		"Back in the lobby, something goes clunk.", nil
}

func (g *Game) inventory() string {
	if len(g.bag) == 0 {
		return "Your pockets are empty."
	}
	return "You're carrying: " + strings.Join(g.bag, ", ") + "."
}
