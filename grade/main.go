// Command grade is the course autograder. It uses only the standard library.
//
//	go run ./grade              show your progress
//	go run ./grade 3            grade module 3
//	go run ./grade p1           grade project 1
//	go run ./grade all          grade everything
//	go run ./grade review 3 26  record a review score (0-30) for module 3
//	go run ./grade summary      print a Markdown table of the last results (for GitHub)
//
// Reading this file is a fine exercise once you've finished module 7.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "grade:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	root, err := findRoot()
	if err != nil {
		return err
	}
	units, err := loadUnits(root)
	if err != nil {
		return err
	}

	switch {
	case len(args) == 0:
		return showProgress(root, units)

	case args[0] == "all":
		for _, u := range units {
			if err := gradeAndSave(root, u); err != nil {
				return err
			}
		}
		return showProgress(root, units)

	case args[0] == "summary":
		return writeSummary(os.Stdout, root, units)

	case args[0] == "review":
		if len(args) != 3 {
			return fmt.Errorf("usage: go run ./grade review <module> <score 0-30>")
		}
		u, err := findUnit(units, args[1])
		if err != nil {
			return err
		}
		return recordReview(root, u, args[2])

	default:
		for _, a := range args {
			u, err := findUnit(units, a)
			if err != nil {
				return err
			}
			if err := gradeAndSave(root, u); err != nil {
				return err
			}
		}
		return nil
	}
}

// findRoot walks up from the current directory to the course's go.mod, so the
// grader also works when you're inside a lab folder.
func findRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil && strings.Contains(string(data), "module example.com/learngo") {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("run this from inside the course folder")
		}
		dir = parent
	}
}

// findUnit accepts "3", "03", "p1" or "P1".
func findUnit(units []Unit, arg string) (Unit, error) {
	id := strings.ToLower(arg)
	if n, err := strconv.Atoi(id); err == nil {
		id = fmt.Sprintf("%02d", n)
	}
	for _, u := range units {
		if u.ID == id {
			return u, nil
		}
	}
	return Unit{}, fmt.Errorf("no module or project called %q (try 1 to 10, or p1 to p3)", arg)
}
