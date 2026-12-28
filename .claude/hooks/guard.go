// Command guard stops Claude Code from doing the student's work through the shell.
//
// Claude Code runs it before every shell command and sends the command as JSON on
// standard input. If the command would write to a protected folder, guard answers
// "deny". If it prints nothing, Claude Code's normal permission rules apply.
//
// It stops honest mistakes and easy workarounds, not a determined person: you can
// always edit your own files.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"regexp"
	"strings"
)

const reason = "This is a course, and the student writes everything in modules/ and projects/. " +
	"Don't look for another way to make this change. Give a hint instead: see AGENTS.md."

// protected folders and files, relative to the course folder.
var protected = []string{"modules", "projects", "instructor", "grade", ".claude", "AGENTS.md", "CLAUDE.md"}

// start matches the beginning of a command, also after a pipe, && or sudo.
const start = `(?:^|[;&|(\n` + "`" + `]|\bsudo\s|\bxargs\s|-exec\s|\benv\s)\s*`

var (
	// These change files in the course without naming them.
	always = regexp.MustCompile(start + `(?:go\s+(?:fmt|fix|generate)|go\s+vet\s[^;&|]*-fix|` +
		`git\s+(?:apply|am|checkout|restore|reset|stash|clean|revert|cherry-pick))\b`)

	// These are only a problem when they touch a protected folder.
	writes = regexp.MustCompile(`(?i)` + start + `(?:` +
		`(?:cp|mv|rm|rmdir|mkdir|touch|tee|ln|dd|install|rsync|patch|truncate|unzip|tar|curl|wget|ed|ex|vi|vim|` +
		`awk|perl|ruby|python3?|node|deno|bun|git\s+(?:mv|rm)|` +
		`set-content|add-content|clear-content|out-file|new-item|copy-item|move-item|remove-item|rename-item)\b` +
		`|(?:sed|gofmt|goimports)\s[^;&|]*-(?:i|w|-in-place)` +
		`|find\s[^;&|]*-delete)`)

	names    = regexp.MustCompile(`(?:^|[\s"'=/(<>:])(?:modules|projects|instructor|grade|\.claude|AGENTS\.md|CLAUDE\.md)(?:[/\s"';&|)]|$)`)
	cd       = regexp.MustCompile(start + `(?:cd|pushd|(?i:set-location))\s+("[^"]*"|'[^']*'|[^\s;&|]+)`)
	redirect = regexp.MustCompile(`>>?\|?\s*("[^"]*"|'[^']*'|[^\s;&|<>()]+)`)
)

// blocked reports whether the command would change protected files. root is the
// course folder, and cwd is where the command would run.
func blocked(root, cwd, command string) bool {
	root, cwd = slashes(root), slashes(cwd)
	command = slashes(strings.ReplaceAll(command, "\\\n", " "))
	if always.MatchString(command) {
		return true
	}

	// The command can move around first, so check every folder it visits.
	dirs := []string{cwd}
	for _, m := range cd.FindAllStringSubmatch(command, -1) {
		dirs = append(dirs, resolve(dirs[len(dirs)-1], m[1]))
	}
	inside := false
	for _, d := range dirs {
		inside = inside || isProtected(root, d)
	}
	if writes.MatchString(command) && (inside || names.MatchString(command)) {
		return true
	}
	for _, m := range redirect.FindAllStringSubmatch(command, -1) {
		for _, d := range dirs {
			if isProtected(root, resolve(d, m[1])) {
				return true
			}
		}
	}
	return false
}

func slashes(s string) string { return strings.ReplaceAll(s, `\`, "/") }

func resolve(dir, target string) string {
	target = strings.Trim(target, `"'`)
	if strings.HasPrefix(target, "/") || strings.Contains(target, ":/") {
		return path.Clean(target)
	}
	return path.Join(dir, target)
}

func isProtected(root, p string) bool {
	for _, name := range protected {
		full := path.Join(root, name)
		if strings.EqualFold(p, full) || strings.HasPrefix(strings.ToLower(p), strings.ToLower(full)+"/") {
			return true
		}
	}
	return false
}

func main() {
	var in struct {
		Cwd       string `json:"cwd"`
		ToolInput struct {
			Command string `json:"command"`
		} `json:"tool_input"`
	}
	data, err := io.ReadAll(os.Stdin)
	if err == nil {
		err = json.Unmarshal(data, &in)
	}
	if err != nil || len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "guard: unexpected input:", err)
		os.Exit(1) // settings.json says to block when this fails
	}
	if !blocked(os.Args[1], in.Cwd, in.ToolInput.Command) {
		return
	}
	_ = json.NewEncoder(os.Stdout).Encode(map[string]any{
		"hookSpecificOutput": map[string]string{
			"hookEventName":            "PreToolUse",
			"permissionDecision":       "deny",
			"permissionDecisionReason": reason,
		},
	})
}
