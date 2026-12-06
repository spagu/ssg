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
