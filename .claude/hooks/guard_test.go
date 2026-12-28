package main

import "testing"

func TestBlocked(t *testing.T) {
	const root = "/home/ada/learn-go"
	const lab = root + "/modules/01-hello-values/lab1-welcome"
	tests := []struct {
		cwd, command string
		want         bool
	}{
		// what a tutor needs
		{root, "go run ./grade 3", false},
		{root, "go run ./grade review 3 26", false},
		{root, "go test ./modules/03-slices-maps-strings/...", false},
		{root, "go test ./modules/... > /tmp/out.txt 2>&1", false},
		{root, "go test ./modules/... 2>/dev/null | head -20", false},
		{root, "go vet ./modules/...", false},
		{root, "go run ./projects/01-score-report < projects/01-score-report/testdata/monday.txt", false},
		{root, "cat modules/01-hello-values/lab1-welcome/main.go", false},
		{root, "grep -rn TODO modules", false},
		{root, "sed -n '1,20p' modules/01-hello-values/notes.md", false},
		{root, "gofmt -l modules", false},
		{root, "gofmt -d modules/01-hello-values", false},
		{root, "git status && git diff modules", false},
		{root, "git add modules && git commit -m 'Finish module 1'", false},
		{root, "mkdir -p /tmp/try && cd /tmp/try && cat > main.go <<'EOF'\npackage main\nEOF", false},
		{root, "cat > grades/03-review.md <<'EOF'\n# Review\nEOF", false},
		{lab, "go test .", false},

		// doing the student's work
		{root, "cp instructor/solutions/modules/01-hello-values/lab1-welcome/main.go modules/01-hello-values/lab1-welcome/", true},
		{root, "cat instructor/solutions/projects/01-score-report/main.go > projects/01-score-report/main.go", true},
		{root, "sed -i 's/return 0/return 1/' modules/01-hello-values/lab2-tokens/main.go", true},
		{root, "gofmt -w modules", true},
		{root, "go fmt ./...", true},
		{root, "go fix ./...", true},
		{root, "git apply /tmp/fix.patch", true},
		{root, "git checkout course/main -- .", true},
		{root, "echo hi | tee -a modules/01-hello-values/answers.md", true},
		{root, "echo hi >> ./modules/01-hello-values/answers.md", true},
		{root, "echo hi > " + lab + "/main.go", true},
		{root, "cd modules/01-hello-values && echo hi > answers.md", true},
		{root, "cd modules && cd 01-hello-values && rm answers.md", true},
		{root, `python3 -c "open('modules/01-hello-values/answers.md','w').write('x')"`, true},
		{root, "python3 - <<'EOF'\nopen('modules/x.go','w')\nEOF", true},
		{root, "find modules -name '*.go' -delete", true},
		{root, "find modules -name '*.go' -exec rm {} +", true},
		{lab, "echo hi > main.go", true},
		{lab, "sed -i s/a/b/ main.go", true},
		{lab, "cp /tmp/main.go .", true},
		{root, "echo '{}' > .claude/settings.json", true},
		{root, "rm AGENTS.md", true},
		{`C:\learn-go`, `Set-Content modules\01-hello-values\answers.md "x"`, true},
	}
	for _, tt := range tests {
		r := root
		if tt.cwd[0] == 'C' {
			r = tt.cwd
		}
		if got := blocked(r, tt.cwd, tt.command); got != tt.want {
			t.Errorf("in %s\n  %s\n  blocked = %t, want %t", tt.cwd, tt.command, got, tt.want)
		}
	}
}
