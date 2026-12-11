package generator

// <lastmod> is an instant in UTC (#509).
//
// A date carries the offset it was written with: `modified: 2026-12-10T01:19:47+08:00`
// is still 2026-12-09 in UTC. Cutting the calendar date in that zone published
// tomorrow's date until the next morning, and Google ignores lastmod when it is
// not consistently accurate. Every entry is converted before it is cut, and one
// later than the build itself — a wrong clock, a typo in frontmatter — is held
// at the build time and reported.

import (
	"fmt"
	"time"
)

// sitemapDatetimeLayout is the W3C datetime `sitemap_lastmod_format: datetime`
// writes; the time is always UTC, so the zone designator is "Z".
const sitemapDatetimeLayout = time.RFC3339

// lastmodLayout is the layout `sitemap_lastmod_format` selects; anything but
// "datetime" is the date-only default.
func (g *Generator) lastmodLayout() string {
	if g.config.SitemapLastmodFormat == "datetime" {
		return sitemapDatetimeLayout
	}
	return sitemapDateLayout
}

// normaliseLastmods puts every lastmod in UTC and holds it at the build time.
// The entries are changed in place; the index and the hubs read them after.
func (g *Generator) normaliseLastmods(entries []sitemapEntry) {
	future := 0
	for i := range entries {
		if entries[i].lastmod.IsZero() {
			continue
		}
		entries[i].lastmod = entries[i].lastmod.UTC()
		if entries[i].lastmod.After(g.buildTime) {
			entries[i].lastmod = g.buildTime.UTC()
			future++
		}
	}
	if future > 0 && !g.config.Quiet {
		fmt.Printf("   ⚠️  %d sitemap <lastmod> value(s) were later than the build time and were set to it (%s);"+
			" check the clock and the modified/date fields\n", future, g.buildTime.UTC().Format(time.RFC3339))
	}
}

// tmplUTC is the `utc` template helper: the same instant in UTC, so a date
// printed on the page agrees with the sitemap. A value that is not a time is
// returned as it is.
func tmplUTC(value interface{}) interface{} {
	switch v := value.(type) {
	case time.Time:
		return v.UTC()
	case *time.Time:
		if v == nil {
			return nil
		}
		return v.UTC()
	}
	return value
}
