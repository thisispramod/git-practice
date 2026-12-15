package main

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestStoreAddListSummary(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "expenses.json")
	store := NewJSONStore(filePath)

	// 1. Add valid expenses
	if _, err := store.Add("Coffee", "Food", 150.50); err != nil {
		t.Fatalf("unexpected error adding expense 1: %v", err)
	}
	if _, err := store.Add("Metro Card", "Transport", 300); err != nil {
		t.Fatalf("unexpected error adding expense 2: %v", err)
	}
	if _, err := store.Add("Lunch", "food", 249.50); err != nil {
		t.Fatalf("unexpected error adding expense 3: %v", err)
	}

	// 2. List all & filtered
	all, err := store.List("")
	if err != nil || len(all) != 3 {
		t.Fatalf("expected 3 expenses, got %d (err=%v)", len(all), err)
	}

	foodOnly, err := store.List("FOOD")
	if err != nil || len(foodOnly) != 2 {
		t.Fatalf("expected 2 food expenses, got %d (err=%v)", len(foodOnly), err)
	}

	// 3. Summary check
	report, err := store.Summary()
	if err != nil {
		t.Fatalf("unexpected summary error: %v", err)
	}
	if report.TotalCount != 3 || report.TotalAmount != 700.00 {
		t.Errorf("got count=%d total=%.2f, want count=3 total=700.00", report.TotalCount, report.TotalAmount)
	}
}

func TestAddValidationErrors(t *testing.T) {
	store := NewJSONStore(filepath.Join(t.TempDir(), "expenses.json"))

	tests := []struct {
		name    string
		desc    string
		cat     string
		amount  float64
		wantErr error
	}{
		{"empty description", "   ", "food", 100, ErrEmptyDescription},
		{"empty category", "Book", "  ", 100, ErrEmptyCategory},
		{"zero amount", "Book", "education", 0, ErrInvalidAmount},
		{"negative amount", "Book", "education", -50, ErrInvalidAmount},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := store.Add(tc.desc, tc.cat, tc.amount)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("got err = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestCLICommands(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "cli_expenses.json")
	var out, errBuf bytes.Buffer

	if err := run([]string{"add", "-desc", "Tea", "-amount", "40", "-category", "food", "-file", filePath}, &out, &errBuf); err != nil {
		t.Fatalf("add failed: %v", err)
	}
	if !strings.Contains(out.String(), "Added expense #1") {
		t.Errorf("unexpected output: %s", out.String())
	}

	out.Reset()
	if err := run([]string{"summary", "-file", filePath}, &out, &errBuf); err != nil {
		t.Fatalf("summary failed: %v", err)
	}
	if !strings.Contains(out.String(), "40.00") {
		t.Errorf("expected total 40.00 in summary, got: %s", out.String())
	}
}
