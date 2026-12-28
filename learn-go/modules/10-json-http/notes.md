# Notes: JSON, files and HTTP

## 1. Structs to JSON

```go
type Prize struct {
	Name  string `json:"name"`
	Cost  int    `json:"cost"`
	Note  string `json:"note,omitempty"` // left out when empty
	stock int    // lower case: json can't see it
}

func main() {
	data, err := json.Marshal(Prize{Name: "yo-yo", Cost: 50, stock: 3})
	fmt.Println(string(data), err) // => {"name":"yo-yo","cost":50} <nil>
}
```

- Only **exported** fields are used. If your JSON comes out as `{}`, your fields are lower case.
- The text in backticks is a **tag**. It sets the JSON name. No spaces after the colon!
- `Marshal` returns `[]byte`. `json.MarshalIndent(v, "", "  ")` makes it readable.

**A nil slice becomes `null`**, and your JS client then crashes on `.map`:

```go
var none []string
a, _ := json.Marshal(none)
b, _ := json.Marshal([]string{})
fmt.Println(string(a), string(b)) // => null []
```

## 2. JSON to structs

```go
type Prize struct {
	Name string `json:"name"`
	Cost int    `json:"cost"`
}

func main() {
	var p Prize
	err := json.Unmarshal([]byte(`{"name":"slime","colour":"green"}`), &p) // needs a pointer
	fmt.Printf("%+v %v\n", p, err) // => {Name:slime Cost:0} <nil>

	err = json.Unmarshal([]byte(`{"name":"slime","cost":"ten"}`), &p)
	fmt.Println(err != nil) // => true
}
```

Unlike `JSON.parse`, you get your own type, and the wrong types give an error. But **extra fields are ignored and missing ones are zero**, both silently. So check the values yourself after decoding.

For streams such as request bodies, use a decoder: `json.NewDecoder(r.Body).Decode(&p)`.

## 3. Files

```go
dir, err := os.MkdirTemp("", "arcade")
if err != nil {
	panic(err)
}
defer os.RemoveAll(dir)
path := dir + "/motd.txt"

err = os.WriteFile(path, []byte("welcome!"), 0o644)
data, readErr := os.ReadFile(path)
fmt.Println(string(data), err, readErr) // => welcome! <nil> <nil>

_, err = os.ReadFile(dir + "/nope.txt")
fmt.Println(errors.Is(err, fs.ErrNotExist)) // => true
```

`0o644` is the usual permission: you can write, everyone can read. These two functions handle the whole file at once. For big files, use `os.Open` with `defer f.Close()`, and read line by line with `bufio.Scanner`.

## 4. An HTTP server in the standard library

| Express | Go |
|---|---|
| `const app = express()` | `mux := http.NewServeMux()` |
| `app.get("/games/:name", h)` | `mux.HandleFunc("GET /games/{name}", h)` |
| `(req, res) => {}` | `func(w http.ResponseWriter, r *http.Request)` |
| `req.params.name` | `r.PathValue("name")` |
| `req.query.top` | `r.URL.Query().Get("top")` |
| `req.body` (after `express.json()`) | `json.NewDecoder(r.Body).Decode(&v)` |
| `res.status(404)` | `w.WriteHeader(404)` |
| `res.set("X-Hi", "yo")` | `w.Header().Set("X-Hi", "yo")` |
| `app.listen(8080)` | `http.ListenAndServe(":8080", mux)` |

A handler that says hello, tested without starting a server:

```go
func hello(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusTeapot)
	fmt.Fprintf(w, "hello %s", r.PathValue("name"))
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello/{name}", hello)

	rec := httptest.NewRecorder() // a fake ResponseWriter that remembers everything
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/hello/ada", nil))
	fmt.Println(rec.Code, rec.Body) // => 418 hello ada

	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("POST", "/hello/ada", nil))
	fmt.Println(rec.Code) // => 405
}
```

`w` is an `io.Writer`, so everything from Module 5 works on it.

**The order matters:** headers first, then `WriteHeader`, then the body. After you write the first byte, the status and headers are gone, and later changes are ignored. If you never call `WriteHeader`, it's a 200.

**Sending an error doesn't stop the handler.** Add `return`, or it carries on and writes a second response. (You've made this mistake in Express too.)

The path `/games/` with a slash at the end matches everything below it, and `/{$}` matches only the root.

## 5. Handlers run at the same time

Every request gets its own goroutine. In Express you could keep games in a plain object, and here that's a data race. Anything handlers share needs a mutex.

Keep the locked part short. Copy what you need, unlock, *then* write the response. Otherwise one slow phone holds up everybody.

A common shape is a struct that holds the shared data, with handlers as methods:

```go
type app struct {
	mu   sync.Mutex
	hits int
}

func (a *app) hit(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	a.hits++
	n := a.hits
	a.mu.Unlock()

	fmt.Fprint(w, n)
}

func main() {
	a := &app{}
	for range 2 {
		rec := httptest.NewRecorder()
		a.hit(rec, httptest.NewRequest("GET", "/", nil))
		fmt.Println(rec.Body)
		// => 1
		// => 2
	}
}
```

## 6. Middleware

`http.Handler` is an interface with one method, `ServeHTTP(w, r)`. Middleware is a function that takes a handler and returns a new one, just like the wrapping in Module 5:

```go
func poweredBy(name string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Powered-By", name)
		next.ServeHTTP(w, r) // Express's next()
	})
}

func main() {
	h := poweredBy("gophers", http.NotFoundHandler())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	fmt.Println(rec.Code, rec.Header().Get("X-Powered-By")) // => 404 gophers
}
```

`http.HandlerFunc` turns a plain function into a `Handler`.

## 7. Before you go live

`http.ListenAndServe` has no timeouts, so a client that sends its request very slowly can hold a connection open for as long as it likes. For anything real, make a server and set them:

```go
srv := &http.Server{
	Addr:              ":8080",
	Handler:           mux,
	ReadHeaderTimeout: 5 * time.Second,
}
log.Fatal(srv.ListenAndServe())
```

The same goes for the client side. `http.Get` can wait forever, so use `&http.Client{Timeout: 10 * time.Second}`, and always `defer resp.Body.Close()`.
