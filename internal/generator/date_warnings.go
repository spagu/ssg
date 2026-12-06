package generator

// Unreadable `date` / `modified` values (#500).
//
// A date the parser cannot read used to fall back to the file's modification
// time without a word, so every post quietly showed the build time. The
// fallback stays — nothing about what is built changes — but the value is now
// named, once, with the file it came from.

import (
	"fmt"
	"path/filepath"

	"github.com/spagu/ssg/internal/models"
)

// invalidDateWarnings lists one line per unreadable date among pages, naming
// the file (or the slug, for a document that came from a store) and the value.
// A value repeated in the same place is listed once.
func invalidDateWarnings(pages []models.Page) []string {
	seen := map[string]bool{}
	var out []string
	for _, p := range pages {
		name := p.Slug
		if p.SourceFile != "" {
			name = filepath.ToSlash(filepath.Join(p.SourceDir, p.SourceFile))
		}
		for _, bad := range p.InvalidDates {
			msg := fmt.Sprintf("%s: %s is not a date this build recognises; the file's modification time is used instead (see docs/CONTENT.md)", name, bad)
			if !seen[msg] {
				seen[msg] = true
				out = append(out, msg)
			}
		}
	}
	return out
}

// reportInvalidDates prints the unreadable dates of everything loaded. Silent
// when there are none, which is every ordinary project.
func (g *Generator) reportInvalidDates() {
	if g.config.Quiet {
		return
	}
	all := append(append([]models.Page{}, g.siteData.Pages...), g.siteData.Posts...)
	for _, msg := range invalidDateWarnings(all) {
		fmt.Printf("   ⚠️  %s\n", msg)
	}
}
