package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// summaryMarker lets the GitHub workflow find its own comment and update it.
const summaryMarker = "<!-- learngo-grade -->"

// writeSummary prints the last results as Markdown. It doesn't run any tests, so
// grade first.
func writeSummary(w io.Writer, root string, units []Unit) error {
	var rows, failing, changed strings.Builder
	passed, tests, complete := 0, 0, 0
	for _, u := range units {
		name := fmt.Sprintf("%s: %s", u.label(), u.Title)
		if _, err := os.Stat(recordPath(root, u)); err != nil {
			fmt.Fprintf(&rows, "| ⬜ | %s | – | – | – | – |\n", name)
			continue
		}
		rec := loadRecord(root, u)
		passed += rec.Passed
		tests += rec.Tests

		icon := "🟡"
		switch rec.Passed {
		case 0:
			icon = "⬜"
		case rec.Tests:
			icon = "✅"
			complete++
		}
		review, total := "–", "–"
		if rec.Review != nil {
			review = fmt.Sprintf("%d/%d", *rec.Review, reviewPoints)
			total = fmt.Sprintf("**%d** %s", rec.total(), rank(rec.total()))
		}
		fmt.Fprintf(&rows, "| %s | %s | %d/%d | %d/%d | %s | %s |\n",
			icon, name, rec.Passed, rec.Tests, rec.Auto, autoPoints, review, total)

		// Units that haven't been started would only add noise here.
		if rec.Passed > 0 && len(rec.Failed) > 0 {
			fmt.Fprintf(&failing, "- **%s**: `%s`\n", name, strings.Join(rec.Failed, "`, `"))
		}
		for _, f := range rec.Changed {
			fmt.Fprintf(&changed, "> - `%s`\n", f)
		}
	}

	fmt.Fprintln(w, summaryMarker)
	fmt.Fprintf(w, "## 🕹 Gopher Arcade: %d of %d tests passing\n\n", passed, tests)
	fmt.Fprintf(w, "`%s` All tests pass in %d of %d units.\n\n", bar(passed, tests, 30), complete, len(units))
	fmt.Fprintln(w, "| | Unit | Tests | Autograder | Review | Total |")
	fmt.Fprintln(w, "|---|---|---|---|---|---|")
	fmt.Fprint(w, rows.String())
	if changed.Len() > 0 {
		fmt.Fprintf(w, "\n> [!WARNING]\n> These course files differ from the originals, so the score may not be valid:\n%s", changed.String())
	}
	if failing.Len() > 0 {
		fmt.Fprintf(w, "\n<details><summary>Still failing in units you've started</summary>\n\n%s\n</details>\n", failing.String())
	}
	_, err := fmt.Fprintln(w, "\nReview scores come from the files in `grades/`, so commit them after `/grade`.")
	return err
}

// bar draws done out of total as a row of blocks.
func bar(done, total, width int) string {
	full := 0
	if total > 0 {
		full = done * width / total
	}
	return strings.Repeat("█", full) + strings.Repeat("░", width-full)
}
