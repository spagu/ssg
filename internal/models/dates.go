package models

import (
	"strings"
	"time"
)

// dateLayouts are the spellings accepted for a content `date` / `modified`, in
// the order they are tried. ISO 8601 timestamps without seconds are included
// because that is what `datetime.isoformat(timespec="minutes")` and many
// editors write; before #500 they were dropped without a word.
var dateLayouts = []string{
	time.RFC3339,                // 2026-12-06T18:40:00+00:00, ...Z
	"2006-01-02T15:04Z07:00",    // 2026-12-06T18:40+00:00, ...T18:40Z
	"2006-01-02T15:04:05",       // 2026-12-06T18:40:00
	"2006-01-02T15:04",          // 2026-12-06T18:40
	"2006-01-02 15:04:05Z07:00", // 2026-12-06 18:40:00+00:00
	"2006-01-02 15:04Z07:00",    // 2026-12-06 18:40+00:00
	"2006-01-02 15:04:05",       // 2026-12-06 18:40:00
	"2006-01-02 15:04",          // 2026-12-06 18:40
	"2006-01-02",                // 2026-12-06
	"02-01-2006",                // 06-12-2026
	"2006/01/02",                // 2026/12/06
}

// ParseDate reads a content date in any accepted layout (#500). The one place
// every content source (front matter, MDDB, content_map records) goes through,
// so they cannot disagree about what a date is. ok is false for an empty or
// unrecognised value; the caller decides whether that deserves a warning.
func ParseDate(s string) (t time.Time, ok bool) {
	s = strings.TrimSpace(s)
	for _, layout := range dateLayouts {
		if parsed, err := time.Parse(layout, s); err == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
}

// HasDate reports whether the author wrote a date: false when the value is
// absent, or stands in for a missing one (file mtime, store timestamp) (#500).
func (p Page) HasDate() bool {
	return !p.Date.IsZero() && !p.DateFromFile && !p.DateFromStore
}

// HasModified reports whether the author wrote a modified date, so a template
// can show "last changed" only when it is real rather than a fallback (#500).
func (p Page) HasModified() bool {
	return !p.Modified.IsZero() && !p.ModifiedFromFile && !p.ModifiedFromStore
}
