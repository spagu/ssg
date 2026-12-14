// Package generator — v1.8 pipeline extras: link checking (SEO-005), asset
// bundling (ASSET-002), per-page JSON output (PLAT-003) and a client-side search
// index (PLAT-004). Kept in a separate file to bound generator.go's size.
package generator

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	ssgi18n "github.com/spagu/ssg/internal/i18n"
	"github.com/spagu/ssg/internal/models"
	"golang.org/x/net/html"
)

// ─── SEO-005: build-time internal link checker ──────────────────────────────

// brokenLink records a dead internal reference found in generated HTML.
type brokenLink struct {
	from string // HTML file (relative to output)
	href string // referenced URL
}

// checkLinksIfRequested validates internal links when check_links is "warn" or
// "strict"; strict fails the build on any dead internal link (SEO-005). The
// global strict flag (#62) escalates link checking to fatal — enabling it even
// when check_links is unset — so a renamed slug that orphans a link fails loudly.
func (g *Generator) checkLinksIfRequested() error {
	mode := g.config.CheckLinks
	if g.config.Strict {
		mode = "strict"
	}
	// A declared relation naming a page the site does not have is a broken
	// link with a name on it, so it fails the same build under the same
	// setting (GO-096).
	if failures := g.relationErrors(); len(failures) > 0 {
		for _, msg := range failures {
			if mode != "" {
				fmt.Printf("   ⚠️  %s\n", msg)
			}
		}
		if mode == "strict" {
			return fmt.Errorf("check_links: strict — %d declared relation(s) name a page that does not exist:\n   - %s",
				len(failures), strings.Join(failures, "\n   - "))
		}
	}
	if mode == "" {
		return nil
	}
	g.log("🔗 Checking internal links...")
	broken, err := g.checkLinks()
	if err != nil {
		return err
	}
	// A stylesheet's url() and @import are links too, and the ones whose
	// breakage no browser reports (#286).
	cssBroken, err := g.checkCSSLinks()
	if err != nil {
		return err
	}
	broken = append(broken, cssBroken...)
	for _, b := range broken {
		fmt.Printf("   ⚠️  broken link in %s → %s\n", b.from, b.href)
	}
	if mode == "strict" && len(broken) > 0 {
		return fmt.Errorf("%d broken internal link(s)", len(broken))
	}
	if len(broken) == 0 && !g.config.Quiet {
		fmt.Println("   ✅ no broken internal links")
	}
	return nil
}

// checkLinks parses every generated HTML file and reports internal href/src values
// that do not resolve to a file in the output tree. External links (http/https,
// mailto, tel, data, protocol-relative), fragments and empty refs are ignored so
// the check never touches the network (SEO-005).
func (g *Generator) checkLinks() ([]brokenLink, error) {
	root := g.config.OutputDir
	var broken []brokenLink
	// One parse of the output per build, shared with the site graph (GO-095):
	// the references used to be extracted here and discarded once checked.
	// The checker runs first and always reads what is on disk now — the graph,
	// written right after it, reuses that parse.
	g.resetOutputRefs()
	refs, err := g.outputRefs()
	if err != nil {
		return nil, err
	}
	files := make([]string, 0, len(refs))
	for rel := range refs {
		files = append(files, rel)
	}
	sort.Strings(files)
	for _, rel := range files {
		htmlDir := filepath.Dir(filepath.Join(root, filepath.FromSlash(rel)))
		for _, ref := range refs[rel] {
			// An absolute URL on the site's own domain is an internal
			// reference wearing its Sunday clothes — and one class of them, the
			// canonical, is ALWAYS absolute. Skipping every absolute URL
			// exempted exactly the reference three production sites shipped
			// broken: a theme hardcoding /category/ into canonicals it stamped
			// on tag and author archives too (#229).
			ref, underBase := g.siteRelativeRef(ref)
			if !isInternalRef(ref) || linkIgnored(ref, g.config.CheckLinksIgnore) {
				continue
			}
			if !underBase {
				broken = append(broken, brokenLink{from: rel, href: ref})
				continue
			}
			if !g.refResolves(ref, htmlDir) {
				broken = append(broken, brokenLink{from: rel, href: ref})
			}
		}
	}
	broken = append(broken, g.sitemapBroken()...)
	sort.Slice(broken, func(i, j int) bool {
		if broken[i].from != broken[j].from {
			return broken[i].from < broken[j].from
		}
		return broken[i].href < broken[j].href
	})
	return broken, nil
}

// extractRefs returns the href/src attribute values in an HTML file.
func extractRefs(path string) ([]string, error) {
	f, err := os.Open(path) // #nosec G304 -- CLI reads its own output
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	doc, err := html.Parse(f)
	if err != nil {
		return nil, err
	}
	var refs []string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			for _, a := range n.Attr {
				if a.Key == "href" || a.Key == "src" {
					refs = append(refs, a.Val)
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return refs, nil
}

// stripOwnDomain rewrites an absolute URL on the site's own domain to the
// path-only form the checker validates, and returns every other reference
// unchanged. Case-insensitive on the host, exact on the boundary: the domain
// must be followed by "/", "?", "#" or nothing, so example.com.evil stays
// foreign (#229). With no configured domain there is nothing to match.
func (g *Generator) stripOwnDomain(ref string) string {
	domain := strings.ToLower(strings.TrimSpace(g.config.Domain))
	if domain == "" {
		return ref
	}
	lower := strings.ToLower(strings.TrimSpace(ref))
	for _, prefix := range ownOriginPrefixes(domain) {
		if !strings.HasPrefix(lower, prefix) {
			continue
		}
		rest := strings.TrimSpace(ref)[len(prefix):]
		if rest == "" {
			return "/"
		}
		if rest[0] == '/' || rest[0] == '?' || rest[0] == '#' {
			if rest[0] != '/' {
				rest = "/" + rest
			}
			return rest
		}
	}
	return ref
}

// siteRelativeRef turns a reference into the path within the site that the
// checker resolves against the output tree: an absolute URL on the site's own
// domain loses the origin (and with it the base path the domain carries), and
// a root-relative one loses the base path (#306). The second result is false
// for a root-relative reference outside the base path — on a site served
// under /docs-site, /css/x.css asks the host for a file this site does not own.
func (g *Generator) siteRelativeRef(ref string) (string, bool) {
	if stripped := g.stripOwnDomain(ref); stripped != ref {
		return stripped, true
	}
	if !strings.HasPrefix(ref, "/") || strings.HasPrefix(ref, "//") {
		return ref, true
	}
	return cutBasePath(ref, g.config.BasePath)
}

// linkIgnored reports whether ref (its path, without query or fragment) is a
// site path the configuration asks the link check to skip: an exact entry, or
// one ending in "/", which covers the path itself, with or without the slash,
// and everything below it (#517).
func linkIgnored(ref string, ignore []string) bool {
	if len(ignore) == 0 {
		return false
	}
	p := ref
	if i := strings.IndexAny(p, "?#"); i >= 0 {
		p = p[:i]
	}
	for _, rule := range ignore {
		rule = strings.TrimSpace(rule)
		if rule == "" {
			continue
		}
		if p == strings.TrimSuffix(rule, "/") || (strings.HasSuffix(rule, "/") && strings.HasPrefix(p, rule)) {
			return true
		}
	}
	return false
}

// isInternalRef reports whether a reference points inside the generated site.
func isInternalRef(ref string) bool {
	ref = strings.TrimSpace(ref)
	if ref == "" || strings.HasPrefix(ref, "#") || strings.HasPrefix(ref, "//") {
		return false
	}
	lower := strings.ToLower(ref)
	for _, scheme := range []string{"http:", "https:", "mailto:", "tel:", "data:", "javascript:"} {
		if strings.HasPrefix(lower, scheme) {
			return false
		}
	}
	return true
}

// refResolves reports whether an internal ref maps to an existing output file.
// Results are memoized per resolved target: site-wide refs like /css/style.css
// would otherwise be stat'ed once per page (PERF-009).
func (g *Generator) refResolves(ref, htmlDir string) bool {
	// Strip query and fragment.
	if i := strings.IndexAny(ref, "?#"); i >= 0 {
		ref = ref[:i]
	}
	if ref == "" {
		return true // pure fragment/query on the same page
	}
	var target string
	if strings.HasPrefix(ref, "/") {
		target = filepath.Join(g.config.OutputDir, filepath.FromSlash(strings.TrimPrefix(ref, "/")))
	} else {
		target = filepath.Join(htmlDir, filepath.FromSlash(ref))
	}
	key := target
	if strings.HasSuffix(ref, "/") {
		key += string(filepath.Separator)
	}
	if g.refCache != nil {
		if v, ok := g.refCache[key]; ok {
			return v
		}
	}
	v := refTargetExists(target, strings.HasSuffix(ref, "/"))
	if !v && g.config.PrettyURLs.Enabled() {
		v = refTargetExistsPretty(target, strings.HasSuffix(ref, "/"))
	}
	if !v {
		v = g.pendingImageExists(target)
	}
	if g.refCache != nil {
		g.refCache[key] = v
	}
	return v
}

// pendingImageExists reports whether target is a .webp or .avif the
// post-build image pass will write from a raster image beside it (#405).
func (g *Generator) pendingImageExists(target string) bool {
	ext := strings.ToLower(filepath.Ext(target))
	pending := false
	for _, f := range g.config.PendingImageFormats {
		pending = pending || ext == "."+strings.ToLower(f)
	}
	if !pending {
		return false
	}
	base := strings.TrimSuffix(target, filepath.Ext(target))
	for _, src := range []string{".jpg", ".jpeg", ".png", ".JPG", ".JPEG", ".PNG"} {
		if refTargetExists(base+src, false) {
			return true
		}
	}
	return false
}

// refTargetExists checks a resolved link-checker target on disk.
func refTargetExists(target string, dirStyle bool) bool {
	info, err := os.Stat(target)
	switch {
	case err == nil && info.IsDir():
		_, e := os.Stat(filepath.Join(target, indexHTMLName))
		return e == nil
	case err == nil:
		// A URL ending in "/" names a directory: a file of that name is not
		// what a host serves for it, so the link is broken (#495).
		return !dirStyle
	case dirStyle:
		// Directory-style URL ending in "/" → index.html
		_, e := os.Stat(filepath.Join(target, indexHTMLName))
		return e == nil
	}
	return false
}

// refTargetExistsPretty is refTargetExists on a host that serves pretty URLs: it
// also accepts the forms such a host normalizes before answering (#87).
//
// Without this, link checking contradicts the host in the other direction:
// "/docs/intro" is reported broken even though the host serves it by appending a
// slash, which pushes an author to restructure content around a limitation of
// the checker rather than of the site.
func refTargetExistsPretty(target string, dirStyle bool) bool {
	if refTargetExists(target, dirStyle) {
		return true
	}
	// Extensionless, pointing at a flat file: the host strips ".html", so
	// "/docs/swagger" is served by docs/swagger.html. The directory form is
	// already handled above; this is the case that made the checker disagree with
	// the host and pushed authors to restructure pages into directories.
	if filepath.Ext(target) == "" {
		if info, err := os.Stat(target + ".html"); err == nil && !info.IsDir() {
			return true
		}
	}
	// ".html": the host strips the extension and serves the directory of that name.
	if !dirStyle && strings.EqualFold(filepath.Ext(target), ".html") {
		if _, err := os.Stat(filepath.Join(strings.TrimSuffix(target, filepath.Ext(target)), indexHTMLName)); err == nil {
			return true
		}
	}
	return false
}

// ─── ASSET-002: CSS/JS bundling ─────────────────────────────────────────────

// bundleIfRequested concatenates configured bundles before minify/fingerprint
// (ASSET-002). Each bundle joins its source files (in order) into one artifact in
// the output root; sources are left in place so templates referencing either the
// bundle or the sources keep working.
func (g *Generator) bundleIfRequested() error {
	if len(g.config.Bundles) == 0 {
		return nil
	}
	g.log("📦 Bundling assets...")
	for _, name := range sortedKeys(g.config.Bundles) {
		if err := g.writeBundle(name, g.config.Bundles[name]); err != nil {
			return err
		}
	}
	return nil
}

// writeBundle concatenates sources into the named bundle file under the output root.
func (g *Generator) writeBundle(name string, sources []string) error {
	outPath := filepath.Join(g.config.OutputDir, filepath.FromSlash(models.SanitizeRelPath(name)))
	if err := g.ensureWithinOutput(outPath); err != nil {
		return err
	}
	var buf strings.Builder
	for _, src := range sources {
		srcPath := filepath.Join(g.config.OutputDir, filepath.FromSlash(models.SanitizeRelPath(src)))
		data, err := os.ReadFile(srcPath) // #nosec G304 -- CLI reads its own output
		if err != nil {
			fmt.Printf("   ⚠️  bundle %s: missing source %s\n", name, src)
			continue
		}
		fmt.Fprintf(&buf, "/* %s */\n", filepath.Base(src))
		buf.Write(data)
		buf.WriteString("\n")
	}
	if err := g.ensureParent(outPath); err != nil {
		return err
	}
	// #nosec G306 -- Web content files need to be world-readable
	return os.WriteFile(outPath, []byte(buf.String()), 0644)
}

// ─── PLAT-003: per-page JSON output ─────────────────────────────────────────

// wantsOutput reports whether a named output format is enabled site-wide.
//
// The per-page and per-type answer is formatsFor (GO-092); this is the flat
// list, still consulted where the question genuinely has no page in scope.
func (g *Generator) wantsOutput(format string) bool {
	for _, o := range g.config.Outputs {
		if strings.EqualFold(o, format) {
			return true
		}
	}
	return false
}

// pageRecord is the stable JSON representation of a page (PLAT-003 / PLAT-004).
func (g *Generator) pageRecord(page models.Page) map[string]interface{} {
	return map[string]interface{}{
		"schema":          1,
		"title":           page.Title,
		"url":             page.GetURL(),
		"date":            page.Date,
		"type":            page.Type,
		"tags":            page.Tags,
		"categories":      page.Categories,
		"taxonomies":      page.Taxonomies,
		"excerpt":         page.Excerpt,
		"wordCount":       page.WordCount,
		"readingTime":     page.ReadingTime,
		"lang":            page.Lang,
		"locale":          page.Locale,
		"translation_key": page.TranslationKey,
		"content":         tmplStripHTML(g.convertMarkdownToHTML(page.Content)),
	}
}

// ─── PLAT-004: client-side search index ─────────────────────────────────────

// searchRecord builds one search-index document for a page/post.
func (g *Generator) searchRecord(p models.Page) map[string]interface{} {
	record := map[string]interface{}{
		"title":           p.Title,
		"url":             withBasePath(p.GetURL(), g.config.BasePath),
		"lang":            p.Lang,
		"locale":          p.Locale,
		"translation_key": p.TranslationKey,
		"tags":            p.Tags,
		"excerpt":         p.Excerpt,
		"text":            tmplStripHTML(g.convertMarkdownToHTML(p.Content)),
	}
	if len(p.Taxonomies) > 0 {
		record["taxonomies"] = p.Taxonomies
	}
	return record
}

// generateSearchIndex writes search-index.json (all posts + pages) for a
// client-side search widget when enabled (PLAT-004).
func (g *Generator) generateSearchIndex() error {
	// WebMCP's tools answer from this file, so it is written when either asks
	// for it. Keeping the dependency here rather than in the caller means a
	// Generator built any way at all cannot ship tools with nothing behind
	// them — the failure mode would be four registered tools that always throw
	// on first call, visible only to an agent (#224).
	if !g.config.SearchIndex && !g.config.WebMCP {
		return nil
	}
	g.log("🔎 Building search index...")
	var docs []map[string]interface{}
	docsByLang := make(map[string][]map[string]interface{})
	add := func(pages []models.Page) {
		for _, p := range pages {
			record := g.searchRecord(p)
			docs = append(docs, record)
			docsByLang[p.Lang] = append(docsByLang[p.Lang], record)
		}
	}
	add(g.siteData.Posts)
	add(g.siteData.Pages)

	if !g.config.I18n.Enabled {
		// Strings, string slices and maps of them: Marshal cannot fail.
		data, _ := json.Marshal(docs)
		return os.WriteFile(filepath.Join(g.config.OutputDir, "search-index.json"), data, 0644) // #nosec G306
	}
	for _, lang := range g.siteData.Languages {
		data, _ := json.Marshal(docsByLang[lang.Code]) // as above: cannot fail
		dir := filepath.Join(g.config.OutputDir, ssgi18n.Prefix(lang.Code, g.config.DefaultLanguage, g.config.I18n))
		if err := g.ensureDir(dir); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "search-index.json"), data, 0644); err != nil {
			return err
		} // #nosec G306
	}
	return nil
}
