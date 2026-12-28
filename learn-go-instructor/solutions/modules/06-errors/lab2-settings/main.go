package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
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
	key, text, found := strings.Cut(line, "=")
	key = strings.TrimSpace(key)
	if !found || key == "" {
		return "", 0, fmt.Errorf("%q: %w", line, ErrBadLine)
	}
	value, err = strconv.Atoi(strings.TrimSpace(text))
	if err != nil {
		return "", 0, fmt.Errorf("%s: %w", key, err)
	}
	return key, value, nil
}

// ParseAll reads many settings. Good lines always end up in the map. If any lines
// are bad, it also returns one error that joins them all, each starting with its
// line number, counting from 1:
//
//	line 2: "volume 7": want key=value
func ParseAll(lines []string) (map[string]int, error) {
	settings := map[string]int{}
	var errs []error
	for i, line := range lines {
		key, value, err := ParseSetting(line)
		if err != nil {
			errs = append(errs, fmt.Errorf("line %d: %w", i+1, err))
			continue
		}
		settings[key] = value
	}
	return settings, errors.Join(errs...)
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
