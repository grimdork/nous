package exchange

import (
	"testing"

	"github.com/grimdork/nous/internal/models"
)

func TestWpStatus(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"publish", "published"},
		{"draft", "draft"},
		{"private", "draft"},
		{"pending", "draft"},
		{"future", "draft"},
		{"trash", "draft"},
		{"unknown", "draft"},
	}
	for _, tt := range tests {
		got := wpStatus(tt.input)
		if got != tt.want {
			t.Errorf("wpStatus(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestParseWXRDate(t *testing.T) {
	// Valid date (first param used, non-empty)
	ts := parseWXRDate("2024-03-15 10:30:00", "")
	if ts == nil {
		t.Fatal("expected non-nil timestamp for valid date")
	}

	// First param empty, second param valid
	ts2 := parseWXRDate("", "2024-03-15 10:30:00")
	if ts2 == nil {
		t.Fatal("expected non-nil timestamp when postDate empty but pubDate valid")
	}

	// Both empty
	ts3 := parseWXRDate("", "")
	if ts3 != nil {
		t.Fatal("expected nil for empty dates")
	}

	// Both invalid
	ts4 := parseWXRDate("invalid-date", "also-invalid")
	if ts4 != nil {
		t.Fatal("expected nil for invalid dates")
	}
}

func TestSlugify(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"Hello World", "hello-world"},
		{"Hello/World", "hello-world"},
		{"Hello.World", "hello-world"},
		{"Hello:World", "hello-world"},
		{"  spaces  ", "spaces"},
		{"UPPERCASE", "uppercase"},
		{"already-a-slug", "already-a-slug"},
		{"hello--world", "hello-world"},
		{"special!@#$chars", "specialchars"},
		{"---trim---", "trim"},
		{"abc", "abc"},
		{"a", "a"},
		{"", ""},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := models.Slugify(tt.input)
			if got != tt.want {
				t.Errorf("models.Slugify(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
