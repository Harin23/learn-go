// Package acceptance builds your two programs, runs them, and talks to them over
// HTTP. It doesn't care how the code inside is organised.
package acceptance

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

var client = &http.Client{Timeout: 10 * time.Second}

type score struct {
	Player string `json:"player"`
	Game   string `json:"game"`
	Points int    `json:"points"`
}

type game struct {
	Name  string `json:"name"`
	Plays int    `json:"plays"`
	Best  int    `json:"best"`
}

func build(t *testing.T, command string, flags ...string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), command+".exe")
	args := append([]string{"build"}, flags...)
	args = append(args, "-o", bin, "../cmd/"+command)
	if out, err := exec.Command("go", args...).CombinedOutput(); err != nil {
		if len(flags) > 0 { // the race detector isn't available everywhere
			return build(t, command)
		}
		t.Fatalf("cmd/%s doesn't build:\n%s", command, out)
	}
	return bin
}

type server struct {
	addr, url string
	cmd       *exec.Cmd
	output    *bytes.Buffer // read it only after done
	done      chan struct{}
	err       error // how the program ended, set before done is closed
}

func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}

func launch(t *testing.T, bin, data string) *server {
	t.Helper()
	s := &server{addr: freeAddr(t), output: &bytes.Buffer{}, done: make(chan struct{})}
	s.url = "http://" + s.addr
	s.cmd = exec.Command(bin, "-addr", s.addr, "-data", data)
	s.cmd.Stdout, s.cmd.Stderr = s.output, s.output
	if err := s.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go func() {
		s.err = s.cmd.Wait()
		close(s.done)
	}()
	t.Cleanup(s.kill)
	return s
}

func (s *server) kill() {
	_ = s.cmd.Process.Kill()
	<-s.done
}

// start launches the server and waits until it answers.
func start(t *testing.T, bin, data string) *server {
	t.Helper()
	s := launch(t, bin, data)
	for range 100 {
		select {
		case <-s.done:
			t.Fatalf("the server stopped right after starting (%v). It printed:\n%s", s.err, s.output)
		case <-time.After(50 * time.Millisecond):
		}
		if resp, err := client.Get(s.url + "/games"); err == nil {
			resp.Body.Close()
			return s
		}
	}
	t.Fatalf("no answer on %s after 5 seconds: does the server use the -addr flag?", s.addr)
	return nil
}

func fresh(t *testing.T) *server {
	t.Helper()
	return start(t, build(t, "arcade"), filepath.Join(t.TempDir(), "data.json"))
}

func (s *server) get(t *testing.T, path string, out any) int {
	t.Helper()
	resp, err := client.Get(s.url + path)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	return decode(t, "GET "+path, resp, out)
}

func (s *server) post(t *testing.T, body string, out any) int {
	t.Helper()
	resp, err := client.Post(s.url+"/scores", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST /scores: %v", err)
	}
	return decode(t, "POST /scores "+body, resp, out)
}

func decode(t *testing.T, what string, resp *http.Response, out any) int {
	t.Helper()
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("%s: %v", what, err)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("%s: Content-Type is %q, want application/json", what, ct)
	}
	if err := json.Unmarshal(body, out); err != nil {
		t.Errorf("%s: the body isn't the JSON we expected (%v): %q", what, err, body)
	}
	return resp.StatusCode
}

func (s *server) add(t *testing.T, scores ...score) {
	t.Helper()
	for _, sc := range scores {
		body, _ := json.Marshal(sc)
		var ignore any
		if code := s.post(t, string(body), &ignore); code != http.StatusCreated {
			t.Fatalf("POST /scores %s = %d, want 201", body, code)
		}
	}
}

func TestPostScore(t *testing.T) {
	s := fresh(t)
	for _, tt := range []struct {
		score score
		rank  int
	}{
		{score{"Ada", "Acorn Drop", 500}, 1},
		{score{"Bo", "Acorn Drop", 900}, 1},
		{score{"Cleo", "Tunnel Racer", 1}, 1}, // another game, another ranking
		{score{"Dev", "Acorn Drop", 700}, 2},
		{score{"Eve", "Acorn Drop", 900}, 2}, // equal: the earlier score is ahead
		{score{"Fay", "Acorn Drop", 0}, 5},
	} {
		body, _ := json.Marshal(tt.score)
		var got struct {
			score
			Rank int `json:"rank"`
		}
		code := s.post(t, string(body), &got)
		if code != 201 || got.score != tt.score || got.Rank != tt.rank {
			t.Errorf("POST %s = %d %+v, want 201 with rank %d", body, code, got, tt.rank)
		}
	}
}

func TestBadScores(t *testing.T) {
	s := fresh(t)
	for _, body := range []string{
		`{"player":`, `[]`, `{"player":"Ada","game":"Pong","points":"many"}`,
		`{"game":"Pong","points":1}`, `{"player":"Ada","points":1}`, `{"player":"Ada","game":"Pong","points":-1}`,
	} {
		var p struct {
			Error string `json:"error"`
		}
		if code := s.post(t, body, &p); code != 400 || p.Error == "" {
			t.Errorf("POST %s = %d with error %q, want 400 and a message", body, code, p.Error)
		}
	}
	var got []score
	if s.get(t, "/scores", &got); len(got) != 0 {
		t.Errorf("bad scores were stored: %v", got)
	}
}

func TestTopScores(t *testing.T) {
	s := fresh(t)
	var got []score
	if code := s.get(t, "/scores", &got); code != 200 || got == nil {
		t.Errorf("GET /scores with no scores = %d %v, want 200 []", code, got)
	}

	s.add(t, score{"Ada", "Maze", 5}, score{"Bo", "Pong", 7}, score{"Cleo", "Maze", 7}, score{"Dev", "Maze", 9})
	for i := range 8 {
		s.add(t, score{fmt.Sprint("low ", i), "Pong", 1})
	}
	for _, tt := range []struct {
		path string
		want []score
	}{
		{"/scores?top=3", []score{{"Dev", "Maze", 9}, {"Bo", "Pong", 7}, {"Cleo", "Maze", 7}}},
		{"/scores?game=Maze", []score{{"Dev", "Maze", 9}, {"Cleo", "Maze", 7}, {"Ada", "Maze", 5}}},
		{"/scores?game=Pong&top=2", []score{{"Bo", "Pong", 7}, {"low 0", "Pong", 1}}},
		{"/scores?game=" + url.QueryEscape("No Such Game"), []score{}},
	} {
		got = nil
		if code := s.get(t, tt.path, &got); code != 200 || got == nil || !slices.Equal(got, tt.want) {
			t.Errorf("GET %s = %d %v, want 200 %v", tt.path, code, got, tt.want)
		}
	}
	got = nil
	if s.get(t, "/scores", &got); len(got) != 10 {
		t.Errorf("GET /scores returned %d of the 12 scores, want 10", len(got))
	}
	for _, top := range []string{"0", "-1", "lots"} {
		var p struct {
			Error string `json:"error"`
		}
		if code := s.get(t, "/scores?top="+top, &p); code != 400 || p.Error == "" {
			t.Errorf("GET /scores?top=%s = %d with error %q, want 400 and a message", top, code, p.Error)
		}
	}
}

func TestGames(t *testing.T) {
	s := fresh(t)
	var got []game
	if code := s.get(t, "/games", &got); code != 200 || got == nil || len(got) != 0 {
		t.Errorf("GET /games with no scores = %d %v, want 200 []", code, got)
	}
	s.add(t, score{"Ada", "Pong", 5}, score{"Ada", "Maze", 0}, score{"Bo", "Pong", 8}, score{"Bo", "Pong", 2})
	got = nil
	want := []game{{"Maze", 1, 0}, {"Pong", 3, 8}}
	if s.get(t, "/games", &got); !slices.Equal(got, want) {
		t.Errorf("GET /games = %+v, want %+v", got, want)
	}
}

func TestWebPage(t *testing.T) {
	s := fresh(t)
	resp, err := client.Get(s.url + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") || !bytes.Contains(bytes.ToLower(body), []byte("<html")) {
		t.Errorf("GET / = %d with type %q, want 200 and an HTML page", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
}

func TestScoresSurviveRestart(t *testing.T) {
	bin, data := build(t, "arcade"), filepath.Join(t.TempDir(), "data.json")
	s := start(t, bin, data)
	s.add(t, score{"Ada", "Pong", 5}, score{"Åsa", "Maze", 8})
	s.kill() // pull the plug: no time to say goodbye

	s = start(t, bin, data)
	var got []score
	want := []score{{"Åsa", "Maze", 8}, {"Ada", "Pong", 5}}
	if s.get(t, "/scores", &got); !slices.Equal(got, want) {
		t.Errorf("after a restart GET /scores = %v, want %v", got, want)
	}
}

func TestDamagedFile(t *testing.T) {
	data := filepath.Join(t.TempDir(), "data.json")
	damaged := []byte(`[{"player":"Ada","ga`)
	if err := os.WriteFile(data, damaged, 0o644); err != nil {
		t.Fatal(err)
	}
	s := launch(t, build(t, "arcade"), data)
	select {
	case <-s.done:
		if s.err == nil {
			t.Error("the server exited with code 0, want a non-zero code")
		}
		if s.output.Len() == 0 {
			t.Error("the server didn't say what was wrong")
		}
	case <-time.After(3 * time.Second):
		t.Error("the server is running with a damaged data file, want it to stop")
	}
	if now, _ := os.ReadFile(data); !bytes.Equal(now, damaged) {
		t.Errorf("the damaged file was changed to %q", now)
	}
}

func TestManyAtOnce(t *testing.T) {
	s := start(t, build(t, "arcade", "-race"), filepath.Join(t.TempDir(), "data.json"))
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			for j := range 10 {
				body := fmt.Sprintf(`{"player":"p%d","game":"Pong","points":%d}`, i, j)
				if resp, err := client.Post(s.url+"/scores", "application/json", strings.NewReader(body)); err != nil {
					t.Errorf("POST: %v", err)
				} else {
					resp.Body.Close()
				}
				for _, path := range []string{"/games", "/scores"} {
					if resp, err := client.Get(s.url + path); err == nil {
						resp.Body.Close()
					}
				}
			}
		})
	}
	wg.Wait()
	var got []game
	if s.get(t, "/games", &got); len(got) != 1 || got[0].Plays != 200 {
		t.Errorf("sent 200 scores, GET /games = %+v", got)
	}
	s.kill()
	if strings.Contains(s.output.String(), "DATA RACE") {
		t.Errorf("the race detector found a problem. Run the server with `go run -race` and the bots to see it")
	}
}

func TestStopsCleanly(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("programs can't send Ctrl+C to each other on Windows")
	}
	s := fresh(t)
	if err := s.cmd.Process.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	select {
	case <-s.done:
		if s.err != nil {
			t.Errorf("after Ctrl+C: %v, want exit code 0", s.err)
		}
	case <-time.After(8 * time.Second):
		t.Error("still running 8 seconds after Ctrl+C")
	}
}

func TestBots(t *testing.T) {
	s := fresh(t)
	bots := build(t, "bots")
	out, err := exec.Command(bots, "-addr", s.addr, "-players", "7", "-rounds", "4").CombinedOutput()
	if err != nil || !strings.Contains(string(out), "sent 28 scores, 0 failed") {
		t.Errorf("bots printed %q (%v), want \"sent 28 scores, 0 failed\"", out, err)
	}
	var got []game
	s.get(t, "/games", &got)
	plays := 0
	for _, g := range got {
		plays += g.Plays
	}
	if plays != 28 {
		t.Errorf("7 bots with 4 rounds should make 28 plays, but the server has %d", plays)
	}

	out, err = exec.Command(bots, "-addr", freeAddr(t), "-players", "2", "-rounds", "1").CombinedOutput()
	if err == nil || !strings.Contains(string(out), "sent 0 scores, 2 failed") {
		t.Errorf("with no server the bots printed %q (%v), want \"sent 0 scores, 2 failed\" and exit code 1", out, err)
	}
}
