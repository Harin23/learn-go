# Where to go next

You don't need any of these to finish the course.

## While you're learning

| Link | Good for |
|---|---|
| [A Tour of Go](https://go.dev/tour/) | Short interactive lessons in the browser, and a second explanation of everything here |
| [Go by Example](https://gobyexample.com/) | "How do I do X?", with a small program for each answer |
| [Standard library docs](https://pkg.go.dev/std) | Looking up any package. `go doc` shows the same in your terminal |

## By module

| Module | Link |
|---|---|
| 3 | [Go slices: usage and internals](https://go.dev/blog/slices-intro) · [Strings, bytes, runes and characters in Go](https://go.dev/blog/strings) |
| 6 | [Working with errors](https://go.dev/blog/go1.13-errors) |
| 7 | [Create a Go module](https://go.dev/doc/tutorial/create-module) · [Getting started with generics](https://go.dev/doc/tutorial/generics) |
| 8 | [Data race detector](https://go.dev/doc/articles/race_detector) |
| 9 | [Go concurrency patterns: pipelines and cancellation](https://go.dev/blog/pipelines) |

## After the course

| Link | Good for |
|---|---|
| [Effective Go](https://go.dev/doc/effective_go) | How experienced people write Go. It says itself that it's from 2009 and hasn't been updated much, so it lacks modules and generics |
| [Organizing a Go module](https://go.dev/doc/modules/layout) | Folder layouts for real projects |
| [Accessing a relational database](https://go.dev/doc/tutorial/database-access) | The natural next step for the leaderboard |
| [Go's own FAQ](https://go.dev/doc/faq) | Why Go is the way it is |

## Ideas to build next

- Swap the leaderboard's JSON file for PostgreSQL or SQLite
- Put the leaderboard in a container, and compare the image size with a Node one
- Rewrite a small Express service you know well, and compare speed and memory
- Contribute a fix to a Go tool that you use
