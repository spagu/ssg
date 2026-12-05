package generator

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
)

// sitemapBroken resolves every <loc> of the sitemap files this build wrote
// against the output tree. A sitemap that names an address with no file behind
// it asks a crawler for a 404, and no page links to it, so the HTML pass never
// sees it (#495). Reported like any other broken link, from the sitemap file.
func (g *Generator) sitemapBroken() []brokenLink {
	var broken []brokenLink
	for _, rel := range g.sitemapWritten {
		path := filepath.Join(g.config.OutputDir, filepath.FromSlash(rel))
		for _, loc := range readSitemapLocs(path) {
			ref, underBase := g.siteRelativeRef(strings.TrimSpace(loc))
			if !isInternalRef(ref) || linkIgnored(ref, g.config.CheckLinksIgnore) {
				continue
			}
			if !underBase || !g.refResolves(ref, filepath.Dir(path)) {
				broken = append(broken, brokenLink{from: rel, href: ref})
			}
		}
	}
	return broken
}

// readSitemapLocs returns the text of every <loc> element in a sitemap file,
// or nil when the file cannot be read or parsed.
func readSitemapLocs(path string) []string {
	f, err := os.Open(path) // #nosec G304 -- CLI reads its own output
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()
	var locs []string
	dec := xml.NewDecoder(f)
	for {
		tok, err := dec.Token()
		if err != nil {
			return locs
		}
		start, ok := tok.(xml.StartElement)
		if !ok || start.Name.Local != "loc" {
			continue
		}
		var text string
		if dec.DecodeElement(&text, &start) == nil {
			locs = append(locs, text)
		}
	}
}
