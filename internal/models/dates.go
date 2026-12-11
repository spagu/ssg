package models

import (
	"strings"
	"time"
)

// dateLayout is one accepted spelling of a content date; zoned says it carries
// an explicit UTC offset (or Z), so the instant is known without a zone (#514).
type dateLayout struct {
	layout string
	zoned  bool
}

// dateLayouts are the spellings accepted for a content `date` / `modified`, in
// the order they are tried. ISO 8601 timestamps without seconds are included
// because that is what `datetime.isoformat(timespec="minutes")` and many
// editors write; before #500 they were dropped without a word.
var dateLayouts = []dateLayout{
	{time.RFC3339, true},                // 2026-12-06T18:40:00+00:00, ...Z
	{"2006-01-02T15:04Z07:00", true},    // 2026-12-06T18:40+00:00, ...T18:40Z
	{"2006-01-02T15:04:05", false},      // 2026-12-06T18:40:00
	{"2006-01-02T15:04", false},         // 2026-12-06T18:40
	{"2006-01-02 15:04:05Z07:00", true}, // 2026-12-06 18:40:00+00:00
	{"2006-01-02 15:04Z07:00", true},    // 2026-12-06 18:40+00:00
	{"2006-01-02 15:04:05", false},      // 2026-12-06 18:40:00
	{"2006-01-02 15:04", false},         // 2026-12-06 18:40
	{"2006-01-02", false},               // 2026-12-06
	{"02-01-2006", false},               // 06-12-2026
	{"2006/01/02", false},               // 2026/12/06
}

// ParseDate reads a content date in any accepted layout (#500). The one place
// every content source (front matter, MDDB, content_map records) goes through,
// so they cannot disagree about what a date is. ok is false for an empty or
// unrecognised value; the caller decides whether that deserves a warning.
// A value without an offset is read as UTC; use ParseDateZone to learn that.
func ParseDate(s string) (t time.Time, ok bool) {
	t, _, ok = ParseDateZone(s)
	return t, ok
}

// ParseDateZone is ParseDate that also reports whether the value named its own
// offset. When local is true the value is the author's wall-clock time with no
// zone, returned as if it were UTC: the build re-reads it in the page's
// timezone instead of converting it (#514).
func ParseDateZone(s string) (t time.Time, local, ok bool) {
	s = strings.TrimSpace(s)
	for _, l := range dateLayouts {
		if parsed, err := time.Parse(l.layout, s); err == nil {
			return parsed, !l.zoned, true
		}
	}
	return time.Time{}, false, false
}

// InZone puts a page date into loc for rendering and URLs. A date written
// without an offset (local) keeps its wall clock and takes loc as its zone, so
// "2024-01-01" is 1 January there rather than the previous evening west of
// UTC; a dated-with-offset value is converted. A nil loc or zero time is
// returned unchanged, so a site without `timezone:` behaves as before (#514).
func InZone(t time.Time, local bool, loc *time.Location) time.Time {
	if t.IsZero() || loc == nil {
		return t
	}
	if local {
		y, mo, d := t.Date()
		h, mi, sec := t.Clock()
		return time.Date(y, mo, d, h, mi, sec, t.Nanosecond(), loc)
	}
	return t.In(loc)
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
