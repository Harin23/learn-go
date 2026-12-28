package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// Item is one line on a receipt.
type Item struct {
	Name    string
	Tickets int
}

// PrintReceipt writes one line per item, then the total, to w:
//
//	yo-yo: 50
//	sticker: 5
//	total: 55
//
// If writing fails, it stops and returns the error.
func PrintReceipt(w io.Writer, items []Item) error {
	total := 0
	for _, it := range items {
		if _, err := fmt.Fprintf(w, "%s: %d\n", it.Name, it.Tickets); err != nil {
			return err
		}
		total += it.Tickets
	}
	_, err := fmt.Fprintf(w, "total: %d\n", total)
	return err
}

// CountingWriter passes everything it's given to W, and keeps count of how many
// bytes were written.
type CountingWriter struct {
	W     io.Writer
	Count int
}

// Write makes *CountingWriter an io.Writer. It returns whatever W.Write returns.
func (c *CountingWriter) Write(p []byte) (int, error) {
	n, err := c.W.Write(p)
	c.Count += n
	return n, err
}

// Describe explains a value from the lost-and-found box:
//
//	a string          "a note saying " and the string in quotes
//	an int            "N tickets"
//	a []string        "N things: " and the items joined with ", "
//	an Item           "a lost " and its name
//	nil               "nothing"
//	anything else     "a mysterious " and its type, for example "a mysterious bool"
func Describe(v any) string {
	switch v := v.(type) {
	case nil:
		return "nothing"
	case string:
		return fmt.Sprintf("a note saying %q", v)
	case int:
		return fmt.Sprintf("%d tickets", v)
	case []string:
		return fmt.Sprintf("%d things: %s", len(v), strings.Join(v, ", "))
	case Item:
		return "a lost " + v.Name
	default:
		return fmt.Sprintf("a mysterious %T", v)
	}
}

func main() {
	out := &CountingWriter{W: os.Stdout}
	if err := PrintReceipt(out, []Item{{"yo-yo", 50}, {"sticker", 5}}); err != nil {
		fmt.Println("printer problem:", err)
	}
	fmt.Println("bytes printed:", out.Count)

	for _, v := range []any{"gone for lunch", 12, []string{"sock", "hat"}, Item{Name: "yo-yo"}, nil, 3.14} {
		fmt.Println("-", Describe(v))
	}
}
