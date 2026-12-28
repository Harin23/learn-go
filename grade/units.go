package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Every unit is worth 100: 60 for tests, 10 for tidiness, 30 for the review.
const (
	testPoints   = 60
	formatPoints = 4
	vetPoints    = 6
	autoPoints   = testPoints + formatPoints + vetPoints
	reviewPoints = 30
	passMark     = 70
)

// Unit is one module or project, described by its grading.json.
type Unit struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Labs  []Lab  `json:"labs"`

	dir string // relative to the course root, with forward slashes
}

// Lab is one folder of code inside a unit.
type Lab struct {
	Dir     string  `json:"dir"`
	Race    bool    `json:"race,omitempty"`    // run with the race detector
	Mutants string  `json:"mutants,omitempty"` // file to swap for broken versions
	Tests   []Check `json:"tests"`
}

// Check is one graded test function, or one mutant for test-writing labs.
type Check struct {
	Name   string `json:"name"`
	Points int    `json:"points"`
	About  string `json:"about"`
	See    string `json:"see"`
}

func (u Unit) isProject() bool { return strings.HasPrefix(u.ID, "p") }

func (u Unit) label() string {
	if u.isProject() {
		return "Project " + strings.TrimPrefix(u.ID, "p")
	}
	return "Module " + u.ID
}

func loadUnits(root string) ([]Unit, error) {
	var units []Unit
	for _, group := range []string{"modules", "projects"} {
		// Glob returns names in sorted order.
		files, err := filepath.Glob(filepath.Join(root, group, "*", "grading.json"))
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			data, err := os.ReadFile(f)
			if err != nil {
				return nil, err
			}
			var u Unit
			if err := json.Unmarshal(data, &u); err != nil {
				return nil, fmt.Errorf("%s: %w", f, err)
			}
			u.dir = group + "/" + filepath.Base(filepath.Dir(f))
			units = append(units, u)
		}
	}
	if len(units) == 0 {
		return nil, fmt.Errorf("no modules found under %s", root)
	}
	return units, nil
}

// changedFiles lists course-owned files in the unit (tests, grading.json) that
// no longer match the originals recorded in manifest.json.
func changedFiles(root string, u Unit) []string {
	data, err := os.ReadFile(filepath.Join(root, "grade", "manifest.json"))
	if err != nil {
		return []string{"grade/manifest.json (missing)"}
	}
	var want map[string]string
	if err := json.Unmarshal(data, &want); err != nil {
		return []string{"grade/manifest.json (unreadable)"}
	}
	var changed []string
	for path, sum := range want {
		if !strings.HasPrefix(path, u.dir+"/") {
			continue
		}
		if fileSum(filepath.Join(root, filepath.FromSlash(path))) != sum {
			changed = append(changed, path)
		}
	}
	return changed
}

// fileSum hashes a file, ignoring Windows line endings.
func fileSum(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return "missing"
	}
	sum := sha256.Sum256([]byte(strings.ReplaceAll(string(data), "\r\n", "\n")))
	return hex.EncodeToString(sum[:])
}
