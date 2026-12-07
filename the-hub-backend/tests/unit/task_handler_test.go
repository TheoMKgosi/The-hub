package unit

import (
	"testing"
	"time"

	"github.com/TheoMKgosi/The-hub/internal/handlers"
)

func TestResolveTaskSorting(t *testing.T) {
	tests := []struct {
		name         string
		orderBy      string
		sortDir      string
		expectOK     bool
		expectedCol  string
		expectedSort string
	}{
		{name: "default manual order", orderBy: "order_index", sortDir: "asc", expectOK: true, expectedCol: "order_index", expectedSort: "asc"},
		{name: "manual order desc", orderBy: "order_index", sortDir: "desc", expectOK: true, expectedCol: "order_index", expectedSort: "desc"},
		{name: "priority desc nulls last", orderBy: "priority", sortDir: "desc", expectOK: true, expectedCol: "priority", expectedSort: "desc NULLS LAST"},
		{name: "priority asc", orderBy: "priority", sortDir: "asc", expectOK: true, expectedCol: "priority", expectedSort: "asc"},
		{name: "due date asc", orderBy: "due_date", sortDir: "asc", expectOK: true, expectedCol: "due_date", expectedSort: "asc"},
		{name: "created at desc", orderBy: "created_at", sortDir: "desc", expectOK: true, expectedCol: "created_at", expectedSort: "desc"},
		{name: "title asc", orderBy: "title", sortDir: "asc", expectOK: true, expectedCol: "title", expectedSort: "asc"},
		{name: "status desc", orderBy: "status", sortDir: "desc", expectOK: true, expectedCol: "status", expectedSort: "desc"},
		{name: "invalid column rejected", orderBy: "user_id; DROP TABLE tasks", sortDir: "asc", expectOK: false},
		{name: "empty column rejected", orderBy: "", sortDir: "asc", expectOK: false},
		{name: "invalid direction rejected", orderBy: "order_index", sortDir: "up", expectOK: false},
		{name: "empty direction rejected", orderBy: "due_date", sortDir: "", expectOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			column, direction, ok := handlers.ResolveTaskSorting(tt.orderBy, tt.sortDir)

			if ok != tt.expectOK {
				t.Fatalf("ResolveTaskSorting(%q, %q) ok = %v, expected %v", tt.orderBy, tt.sortDir, ok, tt.expectOK)
			}
			if column != tt.expectedCol {
				t.Errorf("ResolveTaskSorting(%q, %q) column = %q, expected %q", tt.orderBy, tt.sortDir, column, tt.expectedCol)
			}
			if direction != tt.expectedSort {
				t.Errorf("ResolveTaskSorting(%q, %q) direction = %q, expected %q", tt.orderBy, tt.sortDir, direction, tt.expectedSort)
			}
		})
	}
}

func TestParseNaturalLanguage(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		expectedTitle string
		expectDueDate bool
	}{
		{
			name:          "next friday",
			input:         "test next friday",
			expectedTitle: "test",
			expectDueDate: true,
		},
		{
			name:          "next monday",
			input:         "buy groceries next monday",
			expectedTitle: "buy groceries",
			expectDueDate: true,
		},
		{
			name:          "this friday",
			input:         "meeting this friday",
			expectedTitle: "meeting",
			expectDueDate: true,
		},
		{
			name:          "tomorrow",
			input:         "call mom tomorrow",
			expectedTitle: "call mom",
			expectDueDate: true,
		},
		{
			name:          "no date",
			input:         "simple task",
			expectedTitle: "simple task",
			expectDueDate: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			title, _, _, dueDate, err := handlers.ParseNaturalLanguage(tt.input)

			if err != nil {
				t.Errorf("ParseNaturalLanguage() error = %v", err)
				return
			}

			if title != tt.expectedTitle {
				t.Errorf("ParseNaturalLanguage() title = %v, expected %v", title, tt.expectedTitle)
			}

			if tt.expectDueDate && dueDate == nil {
				t.Errorf("ParseNaturalLanguage() expected due date but got nil")
			}

			if !tt.expectDueDate && dueDate != nil {
				t.Errorf("ParseNaturalLanguage() expected no due date but got %v", dueDate)
			}

			// For date tests, verify the date is reasonable
			if tt.expectDueDate && dueDate != nil {
				now := time.Now()
				if dueDate.Before(now) {
					t.Errorf("ParseNaturalLanguage() due date %v is in the past", dueDate)
				}
			}
		})
	}
}
