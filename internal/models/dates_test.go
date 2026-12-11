package models

import (
	"testing"
	"time"
)

// TestParseDate: every accepted layout, including the minute-precision ISO 8601
// forms that used to be dropped silently (#500).
func TestParseDate(t *testing.T) {
	good := map[string]string{
		"2026-12-06T18:40:00+00:00": "2026-12-06 18:40",
		"2026-12-06T18:40:00Z":      "2026-12-06 18:40",
		"2026-12-06T18:40+00:00":    "2026-12-06 18:40",
		"2026-12-06T18:40Z":         "2026-12-06 18:40",
		"2026-12-06T18:40+02:00":    "2026-12-06 18:40",
		"2026-12-06T18:40:00":       "2026-12-06 18:40",
		"2026-12-06T18:40":          "2026-12-06 18:40",
		"2026-12-06 18:40:00":       "2026-12-06 18:40",
		"2026-12-06 18:40":          "2026-12-06 18:40",
		"2026-12-06 18:40+00:00":    "2026-12-06 18:40",
		"2026-12-06":                "2026-12-06 00:00",
		"06-12-2026":                "2026-12-06 00:00",
		"2026/12/06":                "2026-12-06 00:00",
		"  2026-12-06  ":            "2026-12-06 00:00",
	}
	for in, want := range good {
		got, ok := ParseDate(in)
		if !ok || got.Format("2006-01-02 15:04") != want {
			t.Errorf("ParseDate(%q) = %v, %v; want %s", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "someday", "2026-13-40", "18:40"} {
		if got, ok := ParseDate(in); ok || !got.IsZero() {
			t.Errorf("ParseDate(%q) = %v, %v; want failure", in, got, ok)
		}
	}
}

// TestHasDateHasModified: only an authored value counts (#500).
func TestHasDateHasModified(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name string
		page Page
		want bool
	}{
		{"zero", Page{}, false},
		{"authored", Page{Date: now, Modified: now}, true},
		{"file", Page{Date: now, Modified: now, DateFromFile: true, ModifiedFromFile: true}, false},
		{"store", Page{Date: now, Modified: now, DateFromStore: true, ModifiedFromStore: true}, false},
	}
	for _, c := range cases {
		if c.page.HasDate() != c.want || c.page.HasModified() != c.want {
			t.Errorf("%s: HasDate=%v HasModified=%v, want %v", c.name, c.page.HasDate(), c.page.HasModified(), c.want)
		}
	}
}

func TestParseDateZone(t *testing.T) {
	tests := []struct {
		in        string
		wantLocal bool
		wantOK    bool
	}{
		{"2024-01-01", true, true},
		{"2024-01-01 00:30", true, true},
		{"2024-01-01T00:30:00", true, true},
		{"2023-12-31T23:30:00Z", false, true},
		{"2024-01-01 00:30:00+01:00", false, true},
		{"nope", false, false},
	}
	for _, tt := range tests {
		_, local, ok := ParseDateZone(tt.in)
		if local != tt.wantLocal || ok != tt.wantOK {
			t.Errorf("ParseDateZone(%q) = local %v ok %v", tt.in, local, ok)
		}
	}
}

func TestInZone(t *testing.T) {
	ny, _ := time.LoadLocation("America/New_York")
	zero := time.Time{}
	if got := InZone(zero, true, ny); !got.IsZero() {
		t.Error("zero time must pass through")
	}
	d := time.Date(2024, 1, 1, 0, 30, 0, 0, time.UTC)
	if got := InZone(d, true, nil); !got.Equal(d) || got.Location() != time.UTC {
		t.Error("nil zone must not change the date")
	}
	local := InZone(d, true, ny)
	if y, m, day := local.Date(); y != 2024 || m != 1 || day != 1 || local.Hour() != 0 || local.Minute() != 30 {
		t.Errorf("local = %v, want 2024-01-01 00:30 in New York", local)
	}
	conv := InZone(d, false, ny)
	if !conv.Equal(d) || conv.Day() != 31 {
		t.Errorf("explicit offset must convert, got %v", conv)
	}
}
