package main

import (
	"errors"
	"maps"
	"strconv"
	"testing"
)

func TestParseSetting(t *testing.T) {
	tests := []struct {
		line, key string
		value     int
	}{
		{"volume=7", "volume", 7},
		{"  volume =  -7 ", "volume", -7},
	}
	for _, tt := range tests {
		key, value, err := ParseSetting(tt.line)
		if key != tt.key || value != tt.value || err != nil {
			t.Errorf("ParseSetting(%q) = %q, %d, %v, want %q, %d, <nil>", tt.line, key, value, err, tt.key, tt.value)
		}
	}
}

func TestParseSettingErrors(t *testing.T) {
	tests := []struct {
		line string
		is   error
		text string
	}{
		{"volume 7", ErrBadLine, `"volume 7": want key=value`},
		{"=7", ErrBadLine, `"=7": want key=value`},
		{"", ErrBadLine, `"": want key=value`},
		{"volume=loud", strconv.ErrSyntax, `volume: strconv.Atoi: parsing "loud": invalid syntax`},
		{"volume=", strconv.ErrSyntax, `volume: strconv.Atoi: parsing "": invalid syntax`},
	}
	for _, tt := range tests {
		key, value, err := ParseSetting(tt.line)
		if err == nil {
			t.Errorf("ParseSetting(%q) returned no error", tt.line)
			continue
		}
		if !errors.Is(err, tt.is) {
			t.Errorf("ParseSetting(%q): errors.Is(err, %q) is false (did you wrap with %%w?)", tt.line, tt.is)
		}
		if err.Error() != tt.text {
			t.Errorf("ParseSetting(%q) error text\n got %s\nwant %s", tt.line, err, tt.text)
		}
		if key != "" || value != 0 {
			t.Errorf("ParseSetting(%q) returned %q and %d with an error, want zero values", tt.line, key, value)
		}
	}
}

func TestParseAll(t *testing.T) {
	got, err := ParseAll([]string{"a=1", "b=2"})
	if want := map[string]int{"a": 1, "b": 2}; !maps.Equal(got, want) || err != nil {
		t.Errorf("all good: got %v, %v, want %v, <nil>", got, err, want)
	}

	got, err = ParseAll([]string{"a=1", "nope", "b=x", "c=3"})
	if want := map[string]int{"a": 1, "c": 3}; !maps.Equal(got, want) {
		t.Errorf("good lines should be kept: got %v, want %v", got, want)
	}
	if err == nil {
		t.Fatal("two bad lines, but no error")
	}
	if !errors.Is(err, ErrBadLine) || !errors.Is(err, strconv.ErrSyntax) {
		t.Errorf("the joined error should contain both problems, got: %v", err)
	}
	want := "line 2: \"nope\": want key=value\nline 3: b: strconv.Atoi: parsing \"x\": invalid syntax"
	if err.Error() != want {
		t.Errorf("error text\n got:\n%s\nwant:\n%s", err, want)
	}
}
