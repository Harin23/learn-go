// Command tool is the instructor's helper. Run it from the instructor/tool folder.
//
//	go run . verify            check that every solution scores 70/70
//	go run . notes             run every notes example and compare its output
//	go run . manifest          re-record the course files after you edit them
//	go run . class -subs DIR   grade a folder of student repos into a CSV
package main

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: go run . verify|notes|manifest|class [flags]")
		os.Exit(2)
	}
	flags := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	course := flags.String("course", "../..", "path to the course")
	solutions := flags.String("solutions", "../solutions", "path to the solutions (verify)")
	subs := flags.String("subs", "", "folder with one student repo per subfolder (class)")
	out := flags.String("out", "grades.csv", "CSV file to write (class)")
	_ = flags.Parse(os.Args[2:])

	var err error
	switch os.Args[1] {
	case "verify":
		err = verify(*course, *solutions)
	case "notes":
		err = checkNotes(*course)
	case "manifest":
		err = writeManifest(*course)
	case "class":
		err = gradeClass(*course, *subs, *out)
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// studentTests lists folders where students write their own graded tests.
var studentTests = []string{"modules/07-packages-tests-generics/lab2-ticket-price/"}

// protected says whether the course owns a file (as opposed to the student).
func protected(path string) bool {
	if slices.ContainsFunc(studentTests, func(dir string) bool { return strings.HasPrefix(path, dir) }) {
		return !strings.HasSuffix(path, "_test.go")
	}
	base := filepath.Base(path)
	return base == "grading.json" || strings.HasSuffix(base, "_test.go")
}

func writeManifest(course string) error {
	sums := map[string]string{}
	err := walkWork(course, func(rel string, data []byte) error {
		if protected(rel) {
			sum := sha256.Sum256([]byte(strings.ReplaceAll(string(data), "\r\n", "\n")))
			sums[rel] = hex.EncodeToString(sum[:])
		}
		return nil
	})
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(sums, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println("recorded", len(sums), "course files")
	return os.WriteFile(filepath.Join(course, "grade", "manifest.json"), append(data, '\n'), 0o644)
}

// walkWork visits regular files under modules/ and projects/. It skips links,
// so a student repo can't point outside itself.
func walkWork(course string, visit func(rel string, data []byte) error) error {
	for _, top := range []string{"modules", "projects"} {
		base := filepath.Join(course, top)
		if _, err := os.Stat(base); err != nil {
			continue
		}
		err := filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
			if err != nil || !d.Type().IsRegular() {
				return err
			}
			rel, err := filepath.Rel(course, path)
			if err != nil {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			return visit(filepath.ToSlash(rel), data)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// overlay copies the files that keep approves from one course tree onto another.
func overlay(from, to string, keep func(rel string) bool) error {
	return walkWork(from, func(rel string, data []byte) error {
		if !keep(rel) {
			return nil
		}
		dest := filepath.Join(to, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		return os.WriteFile(dest, data, 0o644)
	})
}

type record struct {
	Unit   string   `json:"unit"`
	Auto   int      `json:"auto"`
	Failed []string `json:"failed"`
}

// gradeCopy grades a fresh copy of the course with extra files laid on top.
//
// With replace, the starter code is removed first, so a student who renamed or
// deleted a starter file doesn't get the original back next to their own.
func gradeCopy(course, extra string, replace bool, keep func(rel string) bool) ([]record, string, error) {
	tmp, err := os.MkdirTemp("", "learngo-copy-")
	if err != nil {
		return nil, "", err
	}
	defer os.RemoveAll(tmp)
	work := filepath.Join(tmp, "course")
	// Only what grading needs: not .git, and not this folder.
	for _, dir := range []string{"modules", "projects", "grade"} {
		if err := os.CopyFS(filepath.Join(work, dir), os.DirFS(filepath.Join(course, dir))); err != nil {
			return nil, "", err
		}
	}
	mod, err := os.ReadFile(filepath.Join(course, "go.mod"))
	if err != nil {
		return nil, "", err
	}
	if err := os.WriteFile(filepath.Join(work, "go.mod"), mod, 0o644); err != nil {
		return nil, "", err
	}
	if replace {
		err := walkWork(work, func(rel string, _ []byte) error {
			if protected(rel) || !strings.HasSuffix(rel, ".go") {
				return nil
			}
			return os.Remove(filepath.Join(work, filepath.FromSlash(rel)))
		})
		if err != nil {
			return nil, "", err
		}
	}
	if extra != "" {
		if err := overlay(extra, work, keep); err != nil {
			return nil, "", err
		}
	}
	cmd := exec.Command("go", "run", "./grade", "all")
	cmd.Dir = work
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, string(out), fmt.Errorf("grader failed: %w\n%s", err, out)
	}
	files, err := filepath.Glob(filepath.Join(work, "grades", "*.json"))
	if err != nil {
		return nil, "", err
	}
	var recs []record
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return nil, "", err
		}
		var r record
		if err := json.Unmarshal(data, &r); err != nil {
			return nil, "", err
		}
		recs = append(recs, r)
	}
	return recs, string(out), nil
}

func verify(course, solutions string) error {
	starters, _, err := gradeCopy(course, "", false, nil)
	if err != nil {
		return err
	}
	solved, out, err := gradeCopy(course, solutions, false, func(string) bool { return true })
	if err != nil {
		return err
	}
	fmt.Printf("%-6s %-9s %s\n", "unit", "starter", "solution")
	ok := true
	for i, s := range solved {
		fmt.Printf("%-6s %2d/70     %2d/70  %s\n", s.Unit, starters[i].Auto, s.Auto, strings.Join(s.Failed, " "))
		ok = ok && s.Auto == 70
	}
	if !ok {
		fmt.Println(out)
		return fmt.Errorf("some solutions didn't score 70/70")
	}
	fmt.Println("every solution scores 70/70")
	return nil
}

func gradeClass(course, subs, outFile string) error {
	if subs == "" {
		return fmt.Errorf("pass -subs with a folder that has one student repo per subfolder")
	}
	entries, err := os.ReadDir(subs)
	if err != nil {
		return err
	}
	var rows [][]string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		// Only the student's own files are used: tests and grading.json always
		// come from your clean copy of the course.
		recs, _, err := gradeCopy(course, filepath.Join(subs, e.Name()), true, func(rel string) bool {
			return !protected(rel)
		})
		if err != nil {
			fmt.Println(e.Name(), "could not be graded:", err)
			rows = append(rows, []string{e.Name(), "error"})
			continue
		}
		if rows == nil || len(rows[0]) != len(recs)+1 || rows[0][0] != "student" {
			header := []string{"student"}
			for _, r := range recs {
				header = append(header, r.Unit+" (auto/70)")
			}
			rows = slices.Insert(rows, 0, header)
		}
		row := []string{e.Name()}
		for _, r := range recs {
			row = append(row, fmt.Sprint(r.Auto))
		}
		rows = append(rows, row)
		fmt.Println("graded", e.Name())
	}
	f, err := os.Create(outFile)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	if err := w.WriteAll(rows); err != nil {
		return err
	}
	fmt.Println("wrote", outFile)
	return nil
}
