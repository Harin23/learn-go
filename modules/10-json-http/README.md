# Module 10: JSON, files and HTTP

**Time:** about 3 hours · **Notes:** [notes.md](notes.md) · **Video:** [3 minutes](https://github.com/Harin23/learn-go/releases/download/lectures/go-10-json-files-and-http.mp4) · **Before this:** Module 9

> **Day 10.** Last piece. The arcade needs to remember its scores overnight, and the website needs an API. This is your home turf: it's Express, minus Express.

## You'll be able to

- Turn structs into JSON and back
- Read and write files
- Build and test an HTTP API using only the standard library
- Write middleware

## Lab 1: The save file (`lab1-save-file/`)

```bash
go run ./modules/10-json-http/lab1-save-file
```

- [ ] The JSON uses lower-case names, like JS would
- [ ] `Save` writes `[]` for no scores, never `null`
- [ ] `Load` treats a missing file as "no scores yet", but reports a damaged one

## Lab 2: The arcade API (`lab2-arcade-api/`)

```bash
go run ./modules/10-json-http/lab2-arcade-api
curl -i localhost:8080/games
curl -i -X POST localhost:8080/games -d '{"name":"Tunnel Racer","tokens":2}'
```

| Request | Success | Problems |
|---|---|---|
| `GET /games` | 200, all games sorted by name | |
| `GET /games/{name}` | 200, one game | 404 if unknown |
| `POST /games` | 201, the new game | 400 for bad JSON or an empty name, 409 if it exists |

- [ ] Every response is JSON, with the right `Content-Type`. Problems look like `{"error":"no such game"}`
- [ ] The API is safe when many requests arrive at once
- [ ] `LogRequests` is middleware that writes one line per request

## Check your work

```bash
go test -race ./modules/10-json-http/...
go run ./grade 10
```

Then [answers.md](answers.md) and `/grade 10`.

## Review rubric (30 points)

| Points | What earns them |
|---|---|
| 5 | One helper writes all JSON responses, instead of the same three lines everywhere |
| 5 | Handlers `return` after sending an error |
| 5 | The lock is held only while using the map, not while talking to the network |
| 15 | [answers.md](answers.md): 5 points per question |

## Exit criteria

- [ ] You can explain why JSON fields must start with a capital letter in Go
- [ ] You can test a handler without starting a server
- [ ] `go run ./grade 10` shows at least 50/70

**Next:** the [capstone](../../projects/03-leaderboard/README.md).
