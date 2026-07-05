package models

import (
	"testing"
	"time"
)

func TestTimestampNow(t *testing.T) {
	ts := TimestampNow()
	if ts.IsZero() {
		t.Fatal("TimestampNow returned zero")
	}
}

func TestTimestampScanNil(t *testing.T) {
	var ts Timestamp
	if err := ts.Scan(nil); err != nil {
		t.Fatal(err)
	}
	if !ts.IsZero() {
		t.Fatal("expected zero time after scanning nil")
	}
}

func TestTimestampScanTime(t *testing.T) {
	now := time.Now().UTC()
	var ts Timestamp
	if err := ts.Scan(now); err != nil {
		t.Fatal(err)
	}
	if ts.Time.Unix() != now.Unix() {
		t.Fatalf("expected %d, got %d", now.Unix(), ts.Time.Unix())
	}
}

func TestTimestampScanString(t *testing.T) {
	var ts Timestamp
	if err := ts.Scan("2024-01-15T10:30:00Z"); err != nil {
		t.Fatal(err)
	}
	if ts.Year() != 2024 || ts.Month() != 1 || ts.Day() != 15 {
		t.Fatalf("unexpected date: %s", ts.Time)
	}
}

func TestTimestampScanInt64(t *testing.T) {
	var ts Timestamp
	if err := ts.Scan(int64(1705312200)); err != nil {
		t.Fatal(err)
	}
	if ts.Time.Year() != 2024 {
		t.Fatalf("unexpected year: %d", ts.Time.Year())
	}
}

func TestTimestampScanFloat64(t *testing.T) {
	var ts Timestamp
	if err := ts.Scan(float64(1705312200)); err != nil {
		t.Fatal(err)
	}
	if ts.Time.Year() != 2024 {
		t.Fatalf("unexpected year: %d", ts.Time.Year())
	}
}

func TestParseTimestamp(t *testing.T) {
	ts, err := ParseTimestamp("2024-06-15T12:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	if ts.Month() != 6 {
		t.Fatalf("expected June, got %s", ts.Month())
	}
}

func TestParseTimestampInvalid(t *testing.T) {
	_, err := ParseTimestamp("not-a-timestamp")
	if err == nil {
		t.Fatal("expected error for invalid timestamp")
	}
}

func TestNewTimestamp(t *testing.T) {
	now := time.Now().UTC()
	ts := NewTimestamp(now)
	if ts.Time.Unix() != now.Unix() {
		t.Fatalf("expected %d, got %d", now.Unix(), ts.Time.Unix())
	}
}

func TestTimestampMarshalJSON(t *testing.T) {
	ts := NewTimestamp(time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC))
	b, err := ts.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `"2024-01-15T10:30:00Z"` {
		t.Fatalf("unexpected JSON: %s", string(b))
	}
}

func TestTimestampUnmarshalJSON(t *testing.T) {
	var ts Timestamp
	if err := ts.UnmarshalJSON([]byte(`"2024-01-15T10:30:00Z"`)); err != nil {
		t.Fatal(err)
	}
	if ts.Year() != 2024 {
		t.Fatalf("unexpected year: %d", ts.Year())
	}
}

func TestUserRoleDefaults(t *testing.T) {
	u := User{Email: "test@example.com", Role: "admin"}
	if u.Role != "admin" {
		t.Fatalf("expected admin, got %s", u.Role)
	}
}

func TestPageDefaults(t *testing.T) {
	p := Page{Title: "Test", Type: "page", Status: "draft"}
	if p.Type != "page" || p.Status != "draft" {
		t.Fatalf("unexpected defaults: type=%s status=%s", p.Type, p.Status)
	}
}

func TestTimestampValue(t *testing.T) {
	now := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)

	ts := NewTimestamp(now)
	v, err := ts.Value()
	if err != nil {
		t.Fatal(err)
	}
	if v == nil {
		t.Fatal("expected non-nil value")
	}
	vt, ok := v.(time.Time)
	if !ok {
		t.Fatalf("expected time.Time, got %T", v)
	}
	if !vt.Equal(now) {
		t.Fatalf("expected %v, got %v", now, vt)
	}

	ts2 := &Timestamp{}
	v2, err := ts2.Value()
	if err != nil {
		t.Fatal(err)
	}
	if v2 != nil {
		t.Fatalf("expected nil for zero time, got %v", v2)
	}

	var ts3 *Timestamp
	v3, err := ts3.Value()
	if err != nil {
		t.Fatal(err)
	}
	if v3 != nil {
		t.Fatalf("expected nil for nil pointer, got %v", v3)
	}
}

func TestSidebarModeOrDefault(t *testing.T) {
	p := &Page{}
	if got := p.SidebarModeOrDefault(); got != "categories" {
		t.Fatalf("expected 'categories', got %q", got)
	}

	p.SidebarMode = "blog"
	if got := p.SidebarModeOrDefault(); got != "blog" {
		t.Fatalf("expected 'blog', got %q", got)
	}

	p.SidebarMode = "none"
	if got := p.SidebarModeOrDefault(); got != "none" {
		t.Fatalf("expected 'none', got %q", got)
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
		{"", ""},
	}
	for _, tt := range tests {
		got := Slugify(tt.input)
		if got != tt.want {
			t.Errorf("Slugify(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
