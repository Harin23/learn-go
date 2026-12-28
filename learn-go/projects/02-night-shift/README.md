# Project 2: Night Shift

**After:** Module 7 · **Time:** about 4 hours · **Uses:** structs, methods, maps, errors, tests

You fell asleep in the ball pit. It's midnight, the arcade is locked, and the power is out. Write the text adventure that gets you home.

```bash
go run ./projects/02-night-shift
```

```text
You wake up in the ball pit.
== Lobby ==
Moonlight through the front doors. You can see: flashlight.
> take flashlight
You take the flashlight.
> go north
== Arcade Floor ==
Rows of dark machines. There's a fuse box on the wall.
> dance
I don't understand "dance".
```

## The map

```
 Snack Bar ─── Arcade Floor ─── Workshop
                    │
                  Lobby
                    │
                 Street (freedom!)
```

North is up. You start in the Lobby.

- The **flashlight** is in the Lobby, and the **fuse** is in the Workshop.
- The Workshop is dark. Without the flashlight you can't see or take anything there.
- The door to the Street is locked while the power is out.
- Using the fuse on the Arcade Floor turns the power on. Then you can walk out to the Street, and you win.

## The commands

| Command | What happens |
|---|---|
| `look` | Describe the room again |
| `go north` (or `south`, `east`, `west`) | Move, and describe the new room |
| `take <item>` | Pick something up |
| `use <item>` | Use something you're carrying |
| `inventory` | List what you're carrying |
| `quit` | Leave the game |

## The rules the grader checks

The story is yours, so write it as silly or as spooky as you like. Only these parts are fixed. Capital letters don't matter.

1. Print `> ` before reading each command, and don't use `> ` anywhere else.
2. Describing a room prints its name from the map, and names the items lying there.
3. These replies must contain these words:

| When | Reply contains |
|---|---|
| The command makes no sense | `don't understand` |
| There's no way through | `can't go that way` |
| You take something that isn't there | `no banana here` (with the item's name) |
| You use something you don't have | `don't have` |
| You use something in the wrong place | `nothing happens` |
| You look or take in the dark Workshop | `too dark` |
| You try the locked door | `locked` |
| Your inventory is empty | `empty` |
| You win | `you escaped`, and the program ends |

4. `quit`, or the end of the input, ends the program normally.

## How to build it

Keep the **game** apart from the **keyboard**. A `Game` struct with a method that takes a command and returns a reply is easy to test, because no typing is involved. The loop in `main` then just reads a line, calls the method and prints the reply.

1. Rooms and exits. A `map[string]*Room` works well, and so does a map of exits in each room.
2. `look` and `go`, then the loop. Now you can walk around!
3. Items, `take` and `inventory`.
4. The dark room, the fuse and the door.
5. Your own tests, in `game_test.go`. Write at least four, without starting the program.

Errors are a good fit for "you can't do that": `var ErrLocked = errors.New("the door is locked")`.

## Grading

```bash
go run ./grade p2
```

| Review points | What earns them |
|---|---|
| 10 | The game logic doesn't read or print. `main` does |
| 10 | At least four tests of your own that check the game directly, including something that goes wrong |
| 5 | Adding a room is easy: it's data, not another `if` |
| 5 | It's fun to read. Yes, really |

Then run `/grade p2` in Claude Code, and get a friend to play it.

**Stretch (no points):** a gopher that follows you, a score, or a save file (after Module 10).
