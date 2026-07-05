package main

import "testing"

func TestVersionString(t *testing.T) {
	tests := []struct {
		name    string
		version string
		commit  string
		dirty   string
		date    string
		want    string
	}{
		{"dev", "dev", "", "", "", "dev"},
		{"tagged", "v0.1.0", "abc123", "", "", "v0.1.0 (abc123)"},
		{"dev with commit", "abc123", "abc123", "", "", "dev-abc123"},
		{"dirty", "v0.1.0", "abc123", "1", "", "v0.1.0 (abc123) (dirty)"},
		{"with date", "v0.1.0", "abc123", "", "2024-01-15", "v0.1.0 (abc123) 2024-01-15"},
		{"all fields", "v0.2.0", "def456", "1", "2024-06-15T10:30:00Z", "v0.2.0 (def456) (dirty) 2024-06-15T10:30:00Z"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			version = tt.version
			commit = tt.commit
			dirty = tt.dirty
			date = tt.date
			if got := versionString(); got != tt.want {
				t.Errorf("versionString() = %q, want %q", got, tt.want)
			}
		})
	}
}
