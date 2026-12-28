package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Record is what gets saved in grades/<unit>.json.
type Record struct {
	Unit    string   `json:"unit"`
	Title   string   `json:"title"`
	Auto    int      `json:"auto"`
	Review  *int     `json:"review"` // nil until reviewed
	Passed  int      `json:"tests_passed"`
	Tests   int      `json:"tests"`
	Graded  string   `json:"graded"`
	Failed  []string `json:"failed,omitempty"`
	Changed []string `json:"changed_course_files,omitempty"`
}

func (r Record) total() int {
	if r.Review == nil {
		return r.Auto
	}
	return r.Auto + *r.Review
}

func recordPath(root string, u Unit) string {
	return filepath.Join(root, "grades", u.ID+".json")
}

func loadRecord(root string, u Unit) Record {
	rec := Record{Unit: u.ID, Title: u.Title}
	if data, err := os.ReadFile(recordPath(root, u)); err == nil {
		_ = json.Unmarshal(data, &rec) // a damaged file just means "start again"
	}
	return rec
}

func saveRecord(root string, u Unit, rec Record) error {
	rec.Graded = time.Now().Format("2006-01-02 15:04")
	data, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(root, "grades"), 0o755); err != nil {
		return err
	}
	return os.WriteFile(recordPath(root, u), append(data, '\n'), 0o644)
}

func recordReview(root string, u Unit, arg string) error {
	score, err := strconv.Atoi(arg)
	if err != nil || score < 0 || score > reviewPoints {
		return fmt.Errorf("review score must be a whole number from 0 to %d, got %q", reviewPoints, arg)
	}
	if _, err := os.Stat(recordPath(root, u)); err != nil {
		return fmt.Errorf("grade it first: go run ./grade %s", strings.TrimLeft(u.ID, "0"))
	}
	rec := loadRecord(root, u)
	rec.Review = &score
	if err := saveRecord(root, u, rec); err != nil {
		return err
	}
	fmt.Printf("%s: autograder %d/%d + review %d/%d = %d/100  %s\n",
		u.label(), rec.Auto, autoPoints, score, reviewPoints, rec.total(), rank(rec.total()))
	return nil
}

func rank(total int) string {
	switch {
	case total >= 90:
		return "🏆 Arcade Legend"
	case total >= 80:
		return "⭐ High Scorer"
	case total >= passMark:
		return "🎟  Passed"
	default:
		return "🪙 Insert coin to continue"
	}
}

func showProgress(root string, units []Unit) error {
	fmt.Printf("\n🕹  Gopher Arcade progress (pass = %d/100)\n\n", passMark)
	fmt.Printf("   %-11s %-34s %-7s %-7s %s\n", "", "", "auto", "review", "total")
	passed := 0
	for _, u := range units {
		if _, err := os.Stat(recordPath(root, u)); err != nil {
			fmt.Printf("   %-11s %-34s %-7s %-7s %s\n", u.label(), u.Title, "–", "–", "–")
			continue
		}
		rec := loadRecord(root, u)
		review, total := "–", "needs review"
		if rec.Review != nil {
			review = fmt.Sprintf("%d/%d", *rec.Review, reviewPoints)
			total = fmt.Sprintf("%d  %s", rec.total(), rank(rec.total()))
			if rec.total() >= passMark {
				passed++
			}
		}
		fmt.Printf("   %-11s %-34s %-7s %-7s %s\n", u.label(), u.Title,
			fmt.Sprintf("%d/%d", rec.Auto, autoPoints), review, total)
	}
	fmt.Printf("\n   %d of %d passed\n\n", passed, len(units))
	return nil
}
