# Capstone: The Leaderboard

**After:** Module 10 · **Time:** about 6 hours · **Uses:** everything

Opening night. Every machine reports its scores to one server, the big screen shows them live, and a crowd of bots makes sure it can take the load. When it works, you'll have replaced the old Node server with one small Go program.

```bash
go run ./projects/03-leaderboard/cmd/arcade -addr localhost:8080 -data arcade-data.json
go run ./projects/03-leaderboard/cmd/bots -addr localhost:8080 -players 20 -rounds 5
```

Then open <http://localhost:8080>. The web page is already written: it's in `web/`, and it uses your API.

## Part 1: The server (`cmd/arcade`)

| Request | Success | Problems |
|---|---|---|
| `POST /scores` with `{"player":"Ada","game":"Acorn Drop","points":900}` | 201, the score and its rank | 400 |
| `GET /scores` | 200, the 10 best scores, highest first | |
| `GET /scores?game=Acorn+Drop&top=3` | 200, the 3 best for one game | 400 if `top` isn't a whole number from 1 up |
| `GET /games` | 200, all games in alphabetical order | |
| `GET /` | 200, the web page | |

The JSON looks like this:

```text
POST /scores   {"player":"Ada","game":"Acorn Drop","points":900,"rank":1}
GET  /scores   [{"player":"Ada","game":"Acorn Drop","points":900}]
GET  /games    [{"name":"Acorn Drop","plays":1,"best":900}]
a problem      {"error":"points can't be negative"}
```

1. Points must be 0 or more, and `player` and `game` can't be empty. Anything else is a 400.
2. **Rank** is the score's place within its own game, where 1 is the best. When scores are equal, the earlier one ranks higher. `GET /scores` uses the same order.
3. Nothing found is `[]`, never `null` and never a 404.
4. A score is saved in the `-data` file **before** you answer 201. If the server is stopped and started again, every score is still there.
5. If the data file is damaged, the server refuses to start: print the problem and exit with a non-zero code. Don't overwrite the file!
6. Many machines post at once. No score may be lost, and the race detector must stay quiet.
7. Ctrl+C lets running requests finish, then exits with code 0.

## Part 2: The bots (`cmd/bots`)

Each bot is a goroutine that posts `-rounds` random scores, one after another. All `-players` bots run at the same time. When they've finished, print one line and exit with code 0:

```text
sent 100 scores, 0 failed
```

If any failed, print the numbers and exit with code 1.

## A layout that works

```
03-leaderboard/
├── cmd/arcade/main.go      flags, start, stop. Short!
├── cmd/bots/main.go        the crowd
├── internal/board/         the scores: add, rank, top, save, load. Knows nothing about HTTP
├── internal/api/           the handlers. Knows nothing about files
└── web/                    given: the page
```

You can organise it differently, as long as the two commands stay where they are.

1. **Board first**, with tests and no HTTP: add a score, get the rank, get the top N.
2. **Save and load.** You wrote most of this in Module 10.
3. **Handlers**, tested with `httptest`.
4. **main**: flags, then a server.
5. **The page**: import `example.com/learngo/projects/03-leaderboard/web` and send `web.Page` for `GET /{$}` as `text/html`.
6. **Bots.** Watch the big screen while they play.
7. **Stopping cleanly.** You haven't met this yet:

```go
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
defer stop()

go func() {
	<-ctx.Done() // Ctrl+C
	// call srv.Shutdown here, with a context that has a timeout
}()
```

`ListenAndServe` returns `http.ErrServerClosed` **as soon as** `Shutdown` starts, so `main` must wait for `Shutdown` to finish before it returns. A channel does the job.

## Grading

```bash
go run ./grade p3
```

| Review points | What earns them |
|---|---|
| 10 | Clear layers: the board doesn't know about HTTP, and handlers don't touch files |
| 10 | Your own tests for the board and at least one handler, including something that goes wrong |
| 5 | Errors carry context, and none is dropped silently |
| 5 | Every goroutine has an end, and locks are short and tidy |

Then run `/grade p3` in Claude Code.

**Stretch (no points):** write the data to a temporary file, then rename it, so a crash can't leave half a file. Replace the page with your own React app. Or put it in a container: a Go binary needs very little around it.
