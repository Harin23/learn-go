package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestSaveFormat(t *testing.T) {
	path := filepath.Join(t.TempDir(), "scores.json")
	if err := Save(path, []Score{{Player: "Ada", Game: "Acorn Drop", Points: 900}}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("Save didn't create the file: %v", err)
	}
	var got []map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("the file isn't a JSON array of objects: %v\n%s", err, data)
	}
	if len(got) != 1 || len(got[0]) != 3 || got[0]["player"] != "Ada" || got[0]["game"] != "Acorn Drop" || got[0]["points"] != 900.0 {
		t.Errorf("got  %s\nwant [{\"player\":\"Ada\",\"game\":\"Acorn Drop\",\"points\":900}]", data)
	}

	if err := Save(path, nil); err != nil {
		t.Fatalf("Save(nil): %v", err)
	}
	data, _ = os.ReadFile(path)
	var empty []Score
	if err := json.Unmarshal(data, &empty); err != nil || empty == nil || len(empty) != 0 {
		t.Errorf("no scores should be saved as [], got %s", data)
	}
}

func TestSaveThenLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "scores.json")
	long := []Score{{"Ada", "Acorn Drop", 900}, {"Åsa", "Tunnel Racer", -5}, {"", "", 0}}
	for _, want := range [][]Score{long, long[:1]} { // the second save must replace the first
		if err := Save(path, want); err != nil {
			t.Fatalf("Save: %v", err)
		}
		got, err := Load(path)
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if !slices.Equal(got, want) {
			t.Errorf("got  %v\nwant %v", got, want)
		}
	}
}

func TestLoadProblems(t *testing.T) {
	dir := t.TempDir()
	got, err := Load(filepath.Join(dir, "missing.json"))
	if len(got) != 0 || err != nil {
		t.Errorf("missing file: got %v, %v, want no scores and no error", got, err)
	}

	broken := filepath.Join(dir, "broken.json")
	if err := os.WriteFile(broken, []byte(`[{"player":`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(broken); err == nil {
		t.Error("a damaged file should return an error")
	}

	if _, err := Load(dir); err == nil {
		t.Error("loading a folder should return an error")
	}
}

func TestSaveError(t *testing.T) {
	err := Save(filepath.Join(t.TempDir(), "no", "such", "folder", "scores.json"), nil)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("got %v, want the error from writing the file, wrapped with %%w", err)
	}
}
