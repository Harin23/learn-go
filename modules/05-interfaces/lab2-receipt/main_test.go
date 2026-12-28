package main

import (
	"bytes"
	"errors"
	"testing"
)

func TestPrintReceipt(t *testing.T) {
	var buf bytes.Buffer
	if err := PrintReceipt(&buf, []Item{{"yo-yo", 50}, {"sticker", 5}}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, want := buf.String(), "yo-yo: 50\nsticker: 5\ntotal: 55\n"; got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	buf.Reset()
	_ = PrintReceipt(&buf, nil)
	if got, want := buf.String(), "total: 0\n"; got != want {
		t.Errorf("empty receipt: got %q, want %q", got, want)
	}
}

var errJam = errors.New("paper jam")

// jammed is a printer that works for a few writes, then breaks.
type jammed struct{ left, attempts int }

func (j *jammed) Write(p []byte) (int, error) {
	j.attempts++
	if j.left == 0 {
		return 2, errJam // two bytes got out before the jam
	}
	j.left--
	return len(p), nil
}

func TestPrintReceiptReportsErrors(t *testing.T) {
	printer := &jammed{left: 1}
	err := PrintReceipt(printer, []Item{{"a", 1}, {"b", 2}, {"c", 3}})
	if !errors.Is(err, errJam) {
		t.Errorf("got error %v, want %v", err, errJam)
	}
	if printer.attempts > 2 {
		t.Errorf("kept printing after the jam: %d writes, want 2", printer.attempts)
	}
}

func TestCountingWriter(t *testing.T) {
	var buf bytes.Buffer
	c := &CountingWriter{W: &buf}
	for _, s := range []string{"hello ", "🎮"} {
		if n, err := c.Write([]byte(s)); n != len(s) || err != nil {
			t.Errorf("Write(%q) = %d, %v, want %d, <nil>", s, n, err, len(s))
		}
	}
	if buf.String() != "hello 🎮" {
		t.Errorf("the inner writer got %q, want %q", buf.String(), "hello 🎮")
	}
	if c.Count != 10 {
		t.Errorf("Count = %d, want 10", c.Count)
	}

	c = &CountingWriter{W: &jammed{}}
	if n, err := c.Write([]byte("hello")); n != 2 || !errors.Is(err, errJam) {
		t.Errorf("broken writer: got %d, %v, want 2, %v", n, err, errJam)
	}
	if c.Count != 2 {
		t.Errorf("Count = %d after only 2 bytes got through, want 2", c.Count)
	}
}

func TestDescribe(t *testing.T) {
	tests := []struct {
		v    any
		want string
	}{
		{"hi", `a note saying "hi"`},
		{12, "12 tickets"},
		{[]string{"sock", "hat"}, "2 things: sock, hat"},
		{Item{Name: "yo-yo"}, "a lost yo-yo"},
		{nil, "nothing"},
		{true, "a mysterious bool"},
		{3.5, "a mysterious float64"},
	}
	for _, tt := range tests {
		if got := Describe(tt.v); got != tt.want {
			t.Errorf("Describe(%#v) = %q, want %q", tt.v, got, tt.want)
		}
	}
}
