package main

import (
	"errors"
	"fmt"
)

// ErrBadLine means a line isn't in the form key=value.
var ErrBadLine = errors.New("want key=value")

// ParseSetting reads a line like "volume=7". Spaces around the key and the value
// are ignored.
//
//   - No "=", or an empty key: wrap ErrBadLine, like this: "volume 7": want key=value
//   - The value isn't a whole number: wrap the error from strconv.Atoi, and mention
//     the key, like this: volume: strconv.Atoi: parsing "loud": invalid syntax
func ParseSetting(line string) (key string, value int, err error) {
	// TODO: strings.Cut and strconv.Atoi will help
	return "", 0, nil
}

// ParseAll reads many settings. Good lines always end up in the map. If any lines
// are bad, it also returns one error that joins them all, each starting with its
// line number, counting from 1:
//
//	line 2: "volume 7": want key=value
func ParseAll(lines []string) (map[string]int, error) {
	// TODO
	return nil, nil
}

func main() {
	settings, err := ParseAll([]string{
		"volume=7",
		"brightness 9",
		"tokens_per_play = 2",
		"difficulty=spicy",
	})
	fmt.Println("settings:", settings)
	fmt.Println("problems:")
	fmt.Println(err)
}
