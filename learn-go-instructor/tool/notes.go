package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// checkNotes runs the examples in every Markdown file of the course.
//
// A go or js block with "// => text" comments is run, and each comment must match
// one line of output, in order. A go block with "// compile error: text" must fail
// to build with that text. Other blocks are left alone.
func checkNotes(course string) error {
	var files []string
	err := filepath.WalkDir(course, func(path string, d os.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(path, ".md") {
			files = append(files, path)
		}
		return err
	})
	if err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "learngo-notes-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module notes\n\ngo 1.26.0\n"), 0o644); err != nil {
		return err
	}

	fence := regexp.MustCompile("(?ms)^```(go|js)\n(.*?)^```")
	ran, bad := 0, 0
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		for _, m := range fence.FindAllSubmatchIndex(data, -1) {
			lang, code := string(data[m[2]:m[3]]), string(data[m[4]:m[5]])
			if !strings.Contains(code, "// => ") && !strings.Contains(code, "// compile error: ") {
				continue
			}
			ran++
			if problem := checkBlock(tmp, lang, code); problem != "" {
				bad++
				line := 1 + strings.Count(string(data[:m[0]]), "\n")
				fmt.Printf("%s:%d: %s\n\n", f, line, problem)
			}
		}
	}
	fmt.Printf("ran %d examples, %d wrong\n", ran, bad)
	if bad > 0 {
		return fmt.Errorf("some notes don't match reality")
	}
	return nil
}

func comments(code, marker string) []string {
	var found []string
	for line := range strings.SplitSeq(code, "\n") {
		if _, after, ok := strings.Cut(line, marker); ok {
			found = append(found, strings.TrimSpace(after))
		}
	}
	return found
}

func checkBlock(tmp, lang, code string) string {
	var cmd *exec.Cmd
	if lang == "js" {
		file := filepath.Join(tmp, "x.mjs")
		_ = os.WriteFile(file, []byte(code), 0o644)
		cmd = exec.Command("node", file)
	} else {
		file := filepath.Join(tmp, "main.go")
		_ = os.WriteFile(file, []byte(wrap(code)), 0o644)
		cmd = exec.Command("go", "run", ".")
	}
	cmd.Dir = tmp
	out, err := cmd.CombinedOutput()

	if wants := comments(code, "// compile error: "); len(wants) > 0 {
		for _, w := range wants {
			if err == nil || !strings.Contains(string(out), w) {
				return fmt.Sprintf("expected compile error %q, got:\n%s", w, out)
			}
		}
		return ""
	}
	if err != nil {
		return fmt.Sprintf("doesn't run: %v\n%s", err, out)
	}
	var got []string
	for line := range strings.SplitSeq(strings.TrimRight(string(out), "\n"), "\n") {
		got = append(got, strings.TrimSpace(line))
	}
	if want := comments(code, "// => "); !slices.Equal(got, want) {
		return fmt.Sprintf("want %q\n got %q", want, got)
	}
	return ""
}

// stdlib maps the package names used in the notes to their import paths.
var stdlib = map[string]string{
	"http": "net/http", "json": "encoding/json", "rand": "math/rand/v2",
	"fs": "io/fs", "httptest": "net/http/httptest",
	"bufio": "", "bytes": "", "cmp": "", "context": "", "errors": "", "fmt": "", "io": "",
	"maps": "", "math": "", "os": "", "slices": "", "strconv": "", "strings": "",
	"sync": "", "time": "",
}

// wrap turns a snippet into a program: it adds the package line, the imports,
// and a main function if the snippet has none.
func wrap(code string) string {
	if strings.HasPrefix(strings.TrimSpace(code), "package ") {
		return code
	}
	var b strings.Builder
	b.WriteString("package main\n\nimport (\n")
	for name, path := range stdlib {
		if path == "" {
			path = name
		}
		if regexp.MustCompile(`(^|[^\w."])` + name + `\.[A-Za-z]`).MatchString(code) {
			fmt.Fprintf(&b, "\t%q\n", path)
		}
	}
	b.WriteString(")\n\n")
	if strings.Contains(code, "func main()") {
		b.WriteString(code)
	} else {
		b.WriteString("func main() {\n" + code + "}\n")
	}
	return b.String()
}
