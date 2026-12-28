package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/format"
	"math"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
)

// maxLines caps how much failure output is shown per test.
const maxLines = 12

func gradeAndSave(root string, u Unit) error {
	tmp, err := os.MkdirTemp("", "learngo-grade-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	fmt.Printf("\n🕹  %s: %s\n", u.label(), u.Title)

	rec := loadRecord(root, u)
	rec.Failed, rec.Passed, rec.Tests = nil, 0, 0
	rec.Changed = changedFiles(root, u)
	if len(rec.Changed) > 0 {
		fmt.Println("\n   ⚠ These course files differ from the originals, so this score may not be valid:")
		for _, f := range rec.Changed {
			fmt.Println("     ", f)
		}
		fmt.Println("     Undo your edits with: git restore <file>")
	}

	earned, total := 0, 0
	for i, lab := range u.Labs {
		fmt.Printf("\n   %s\n", path.Join(path.Base(u.dir), lab.Dir))
		var results []result
		if lab.Mutants != "" {
			results = runMutants(root, tmp, u, lab)
		} else {
			results = runTests(root, filepath.Join(tmp, fmt.Sprint(i)), u, lab)
		}
		for _, r := range results {
			if r.skipped {
				fmt.Printf("     - %-28s skipped on this system\n", r.check.Name)
				continue
			}
			total += r.check.Points
			rec.Tests++
			if r.passed {
				rec.Passed++
				earned += r.check.Points
				fmt.Printf("     ✔ %-28s %s\n", r.check.Name, r.check.About)
				continue
			}
			rec.Failed = append(rec.Failed, lab.Dir+"/"+r.check.Name)
			fmt.Printf("     ✘ %-28s %s\n", r.check.Name, r.check.About)
			for _, line := range r.detail {
				fmt.Println("         |", line)
			}
			if r.check.See != "" {
				fmt.Println("         ↳ read", r.check.See)
			}
		}
	}

	share := 0.0
	if total > 0 {
		share = float64(earned) / float64(total)
	}
	tests := int(math.Round(testPoints * share))

	// Tidiness is scaled by the test score, so empty starter files earn nothing.
	unformatted := checkFormat(root, u)
	vetOutput := checkVet(root, u)
	tidy := 0.0
	fmt.Println("\n   tidiness")
	if len(unformatted) == 0 {
		tidy += formatPoints
		fmt.Println("     ✔ gofmt")
	} else {
		fmt.Println("     ✘ gofmt: run `go fmt ./...` to fix", strings.Join(unformatted, ", "))
	}
	if vetOutput == "" {
		tidy += vetPoints
		fmt.Println("     ✔ go vet")
	} else {
		fmt.Println("     ✘ go vet")
		for _, line := range clip(vetOutput) {
			fmt.Println("         |", line)
		}
	}

	rec.Auto = tests + int(math.Round(tidy*share))
	fmt.Printf("\n   Autograder %d/%d\n", rec.Auto, autoPoints)
	if rec.Review == nil {
		fmt.Printf("   Review     –/%d   run /grade %s in Claude Code\n", reviewPoints, strings.TrimLeft(u.ID, "0"))
	} else {
		fmt.Printf("   Review     %d/%d   (ask for a new one if your code has changed)\n", *rec.Review, reviewPoints)
		fmt.Printf("   Total      %d/100  %s\n", rec.total(), rank(rec.total()))
	}
	return saveRecord(root, u, rec)
}

type result struct {
	check   Check
	passed  bool
	skipped bool
	detail  []string
}

// runTests compiles the lab's tests once, then runs each test in its own
// process, so a panic or a deadlock in one can't take the others down.
func runTests(root, bin string, u Unit, lab Lab) []result {
	bin += ".test.exe" // the .exe suffix is needed on Windows and harmless elsewhere
	pkg := "./" + u.dir + "/" + lab.Dir

	build := func(race bool) (string, error) {
		args := []string{"test", "-c", "-o", bin}
		if race {
			args = append(args, "-race")
		}
		return command(root, "go", append(args, pkg)...)
	}
	out, err := build(lab.Race)
	if err != nil && lab.Race {
		// The race detector needs a C compiler on some systems. If the code
		// builds without it, carry on and say so.
		if _, err2 := build(false); err2 == nil {
			err = nil
			fmt.Println("     (race detector not available here, so races are only caught by their effects; see docs/setup.md)")
		}
	}

	var results []result
	if err != nil {
		for i, c := range lab.Tests {
			r := result{check: c}
			if i == 0 {
				r.detail = append([]string{"doesn't compile yet:"}, clip(out)...)
				r.check.See = "docs/compiler-errors.md"
			} else {
				r.detail = []string{"(not run: same compile error)"}
				r.check.See = ""
			}
			results = append(results, r)
		}
		return results
	}

	timeout := "20s"
	if u.isProject() {
		timeout = "60s" // these tests also build the program
	}
	dir := filepath.Join(root, filepath.FromSlash(u.dir), lab.Dir)
	for _, c := range lab.Tests {
		out, err := command(dir, bin, "-test.run", "^"+c.Name+"$", "-test.v", "-test.timeout", timeout)
		r := result{check: c}
		switch {
		case strings.Contains(out, "--- SKIP: "+c.Name+" "):
			r.skipped = true
		case err == nil && strings.Contains(out, "--- PASS: "+c.Name+" "):
			r.passed = true
		default:
			r.detail = clip(out)
		}
		results = append(results, r)
	}
	return results
}

// runMutants grades tests that the student wrote. They must pass on the correct
// code and fail on each broken copy. The go command's -overlay flag swaps the
// file in without touching the disk.
func runMutants(root, tmp string, u Unit, lab Lab) []result {
	pkg := "./" + u.dir + "/" + lab.Dir
	dir := filepath.Join(root, filepath.FromSlash(u.dir), lab.Dir)
	target := filepath.Join(dir, lab.Mutants)

	var results []result
	healthy := false
	for i, c := range lab.Tests {
		r := result{check: c}
		if i == 0 {
			out, err := command(root, "go", "test", "-count=1", "-v", "-timeout", "60s", pkg)
			healthy = err == nil && strings.Contains(out, "--- PASS: ")
			r.passed = healthy
			if err != nil {
				r.detail = clip(out)
			} else if !healthy {
				r.detail = []string{"no tests found: write at least one"}
			}
			results = append(results, r)
			continue
		}
		if !healthy {
			r.detail = []string{"(not run: your tests must pass on the correct code first)"}
			results = append(results, r)
			continue
		}
		overlay := filepath.Join(tmp, c.Name+".json")
		data, _ := json.Marshal(map[string]map[string]string{
			"Replace": {target: filepath.Join(dir, "mutants", c.Name+".txt")},
		})
		if err := os.WriteFile(overlay, data, 0o644); err != nil {
			r.detail = []string{err.Error()}
			results = append(results, r)
			continue
		}
		out, err := command(root, "go", "test", "-count=1", "-timeout", "60s", "-overlay", overlay, pkg)
		r.passed = err != nil && !strings.Contains(out, "[build failed]")
		if !r.passed {
			r.detail = []string{"your tests still passed with this bug in the code"}
		}
		results = append(results, r)
	}
	return results
}

func command(dir, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// clip keeps the useful part of test or compiler output.
func clip(out string) []string {
	var keep []string
	inTrace := false
	for line := range strings.SplitSeq(out, "\n") {
		line = strings.TrimRight(line, "\r ")
		trimmed := strings.TrimSpace(line)
		// After a crash, only show the lines that point at course code.
		if strings.HasPrefix(trimmed, "goroutine ") && strings.HasSuffix(trimmed, ":") {
			inTrace = true
		}
		if inTrace {
			i := max(strings.Index(trimmed, "/modules/"), strings.Index(trimmed, "/projects/"))
			if i < 0 || !strings.Contains(trimmed, ".go:") {
				continue
			}
			line, _, _ = strings.Cut("    at "+trimmed[i+1:], " +0x")
			trimmed = line
		}
		if trimmed == "" || trimmed == "FAIL" || strings.HasPrefix(trimmed, "=== ") ||
			strings.HasPrefix(trimmed, "exit status") || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if len(keep) == maxLines {
			return append(keep, "... (run the test yourself to see the rest)")
		}
		keep = append(keep, strings.ReplaceAll(line, "\t", "  "))
	}
	return keep
}

func goFiles(root string, u Unit) []string {
	var files []string
	dir := filepath.Join(root, filepath.FromSlash(u.dir))
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() && strings.HasSuffix(path, ".go") {
			files = append(files, path)
		}
		return nil
	})
	return files
}

func checkFormat(root string, u Unit) []string {
	var bad []string
	for _, f := range goFiles(root, u) {
		src, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		src = bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n"))
		if out, err := format.Source(src); err != nil || !bytes.Equal(src, out) {
			bad = append(bad, filepath.Base(f))
		}
	}
	return bad
}

func checkVet(root string, u Unit) string {
	out, err := command(root, "go", "vet", "./"+u.dir+"/...")
	if err != nil {
		return out + " " // never empty on failure
	}
	return ""
}
