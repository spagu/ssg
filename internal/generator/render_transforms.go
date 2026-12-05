// Render-time HTML transforms (PERF-005). Every per-file transformation — SEO
// block, KaTeX injection, relative links, prettify/minify — is applied to the
// rendered page while it is still in memory, so each HTML file is written to
// disk exactly once. Only genuinely global passes (asset fingerprinting, link
// checking, WebP reference rewriting) still walk the output tree. The legacy
// file-based helpers delegate to the string functions below, keeping one source
// of truth for each transformation.
package generator

import (
	"bytes"
	"fmt"
	stdhtml "html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/spagu/ssg/internal/models"
)

// minifyHTMLString collapses inter-tag whitespace and strips comments while
// preserving htmlmin:ignore blocks and whitespace-sensitive elements (GO-022).
//
// keepComments names additional comment openings to leave alone, beyond the
// host directives kept by default (#263).
func minifyHTMLString(s string, keepComments []string) string {
	preservedBlocks := make(map[string]string)
	preserve := func(inner string) string {
		placeholder := fmt.Sprintf("__HTMLMIN_PRESERVE_%d__", len(preservedBlocks))
		preservedBlocks[placeholder] = inner
		return placeholder
	}
	s = minIgnoreBlockRe.ReplaceAllStringFunc(s, func(match string) string {
		// The pattern has one group, so a match always carries it.
		return preserve(minIgnoreBlockRe.FindStringSubmatch(match)[1])
	})
	s = minPreserveTagRe.ReplaceAllStringFunc(s, preserve)
	s = minHTMLCommentRe.ReplaceAllStringFunc(s, func(match string) string {
		if keepsHTMLComment(match, keepComments) {
			return match
		}
		return ""
	})
	s = collapseTagGaps(s)
	s = minMultiSpaceRe.ReplaceAllString(s, " ")
	s = strings.TrimSpace(s)
	for placeholder, content := range preservedBlocks {
		s = strings.ReplaceAll(s, placeholder, content)
	}
	return s
}

// inlineTags are the elements that flow with the text around them, so a space
// between two of them is part of the rendered line (#497).
var inlineTags = map[string]bool{
	"a": true, "abbr": true, "b": true, "bdi": true, "bdo": true, "button": true,
	"cite": true, "code": true, "data": true, "del": true, "dfn": true, "em": true,
	"i": true, "img": true, "input": true, "ins": true, "kbd": true, "label": true,
	"mark": true, "q": true, "s": true, "samp": true, "select": true, "small": true,
	"span": true, "strong": true, "sub": true, "sup": true, "time": true, "u": true,
	"var": true, "svg": true, "picture": true, "output": true, "meter": true,
	"progress": true,
}

// tagNameAt returns the lower-case element name of the tag that starts at the
// "<" at s[i], or "" when it is not an element tag (comment, doctype, text).
func tagNameAt(s string, i int) string {
	j := i + 1
	if j < len(s) && s[j] == '/' {
		j++
	}
	start := j
	for j < len(s) && (s[j] >= 'a' && s[j] <= 'z' || s[j] >= 'A' && s[j] <= 'Z' || s[j] >= '0' && s[j] <= '9' || s[j] == '-') {
		j++
	}
	return strings.ToLower(s[start:j])
}

// collapseTagGaps removes whitespace between tags, except between two inline
// elements, where a run of whitespace becomes one space: `</strong> <a>` reads
// "Phone: 123" and must not become "Phone:123" (#497). Whitespace next to a
// block-level tag is not rendered and is still dropped.
func collapseTagGaps(s string) string {
	locs := minTagGapRe.FindAllStringIndex(s, -1)
	if len(locs) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, loc := range locs {
		b.WriteString(s[last : loc[0]+1])
		last = loc[1] - 1
		prev := strings.LastIndex(s[:loc[0]], "<")
		if prev >= 0 && inlineTags[tagNameAt(s, prev)] && inlineTags[tagNameAt(s, loc[1]-1)] {
			b.WriteByte(' ')
		}
	}
	b.WriteString(s[last:])
	return b.String()
}

// webScheme is the scheme of the sites this generator publishes. It is spelled
// once, and every "does this reference name my own origin" comparison builds
// its prefixes from it — so the three ways a link can write this host live in
// one function instead of being retyped, slightly differently, in three.
const webScheme = "http"

// ownOriginPrefixes are those three ways: either web scheme, or scheme-relative.
func ownOriginPrefixes(host string) []string {
	return []string{webScheme + "s://" + host, webScheme + "://" + host, "//" + host}
}

// hostOnly drops a scheme a person wrote into a `domain:` setting, which is a
// host and not a URL — but is given as one often enough to handle.
func hostOnly(domain string) string {
	if i := strings.Index(domain, "://"); i >= 0 {
		return domain[i+3:]
	}
	return strings.TrimPrefix(domain, "//")
}

// relativizeHTMLString rewrites absolute URLs pointing at domain into relative
// links (href/src/action attributes and url() in inline styles).
func relativizeHTMLString(s, domain string) string {
	baseDomain := strings.TrimSuffix(hostOnly(domain), "/")

	patterns := ownOriginPrefixes(baseDomain)
	for _, pattern := range patterns {
		for _, attr := range []string{"href", "src", "action"} {
			s = strings.ReplaceAll(s, attr+`="`+pattern+`"`, attr+`="/"`)
			s = strings.ReplaceAll(s, attr+`='`+pattern+`'`, attr+`='/'`)
			s = strings.ReplaceAll(s, attr+`="`+pattern+`/`, attr+`="/`)
			s = strings.ReplaceAll(s, attr+`='`+pattern+`/`, attr+`='/`)
		}
		s = strings.ReplaceAll(s, `url(`+pattern+`/`, `url(/`)
		s = strings.ReplaceAll(s, `url("`+pattern+`/`, `url("/`)
		s = strings.ReplaceAll(s, `url('`+pattern+`/`, `url('/`)
	}
	return s
}

// mathHTMLString wires KaTeX assets into pages that contain display math and
// are not already wired (AX-004).
func (g *Generator) mathHTMLString(s string) string {
	if !strings.Contains(s, "$$") || strings.Contains(s, "katex.min.css") {
		return s
	}
	return injectKatexAssets(s, g.config.MathSrc)
}

// mermaidHTMLString wires the mermaid.js runtime into pages that contain a
// mermaid diagram and are not already wired (GO-073). The configured theme and
// background colour (GO-079) tune legibility on dark chrome.
func (g *Generator) mermaidHTMLString(s string) string {
	if !strings.Contains(s, `class="mermaid"`) || alreadyMermaid(s, g.config.MermaidSrc) {
		return s
	}
	return injectMermaidAssets(s, g.config.MermaidTheme, g.config.MermaidBackground, g.config.MermaidSrc)
}

// seoHTMLString adds the generator-level SEO block (OpenGraph/Twitter/JSON-LD,
// feed alternate, hreflang) for the parts the theme did not provide (SEO-003).
// A no-op unless SEO injection is enabled (`seo`, opt-in since v1.8.2).
func (g *Generator) seoHTMLString(s string, page models.Page, isPost bool) string {
	if !g.config.SEO {
		return s
	}
	var b strings.Builder
	// The social tags and the structured data are decided apart: a theme may
	// write either, both or neither. Before #349 a theme with its own JSON-LD
	// but no og:title got ssg's JSON-LD beside its own — a SoftwareApplication
	// page shipped a BlogPosting for itself too.
	if !strings.Contains(s, "og:title") {
		b.WriteString(g.socialMeta(page, isPost))
	}
	if !strings.Contains(s, "application/ld+json") {
		// AI-first Linked Data (#61) for every theme that wrote none.
		b.WriteString(g.buildJSONLD(page, isPost))
	} else {
		// The theme's own block is the page's type; the breadcrumb and the
		// FAQ still belong beside it, unless the theme wrote those too (#351).
		b.WriteString(g.companionLD(page, s))
	}
	if page.IsNotFound() {
		// The error page is not content: keep it out of the index and give it
		// no alternates, whatever the theme forgot (#333).
		if !strings.Contains(s, `name="robots"`) {
			b.WriteString(`<meta name="robots" content="noindex">` + "\n")
		}
	} else if !strings.Contains(s, "hreflang") {
		b.WriteString(string(g.hreflangTags(page)))
	}
	// The site's own identity, discovered when the content was migrated:
	// icons, social defaults and verification tokens (GO-100 follow-up). Only
	// what the theme has not already emitted — nor this block: the page's own
	// og:image above wins over the site-wide fallback (#371).
	b.WriteString(g.buildMarketingHead(s + b.String()))
	// The site palette as CSS custom properties, so a theme can style against
	// the source site's colours instead of the author copying hex codes (#128).
	b.WriteString(g.buildPaletteHead(s + b.String()))
	// Fall back to the front-matter description when the theme emitted no usable
	// one (#76). Nothing is invented here — the author already wrote it, it just
	// never reached the output because the template interpolated a different
	// field. An existing but EMPTY tag is rewritten in place rather than joined by
	// a second one: two description tags, the first of them blank, is worse than
	// the problem being fixed.
	s = fillMetaDescription(s, page.Description)
	if b.Len() == 0 {
		return s
	}
	if i := strings.LastIndex(s, "</head>"); i >= 0 {
		return s[:i] + b.String() + s[i:]
	}
	return b.String() + s
}

// transformHTMLPage applies every enabled per-file transform to a rendered page,
// in the same order the former tree-walks ran: SEO → math → relative links →
// prettify or minify. Pages pass their models.Page for SEO; page-less HTML
// (index, archives, alias stubs) passes nil.
func (g *Generator) transformHTMLPage(s string, page *models.Page, isPost bool) string {
	lang := g.currentLang
	if page != nil && page.Lang != "" {
		lang = page.Lang
	}
	if g.config.I18n.Enabled {
		if lang != "" {
			htmlLang := regexp.MustCompile(`(?i)<html([^>]*?)\s+lang=(?:"[^"]*"|'[^']*')`)
			if htmlLang.MatchString(s) {
				s = htmlLang.ReplaceAllString(s, `<html${1} lang="`+stdhtml.EscapeString(lang)+`"`)
			} else {
				s = strings.Replace(s, "<html", `<html lang="`+stdhtml.EscapeString(lang)+`"`, 1)
			}
		}
	}
	// The editing scaffolding: kept for the edit server, taken back out of a
	// published page, before anything downstream measures or minifies it.
	if g.config.EditMode {
		if page != nil {
			s = injectEditSource(s, editSourceMeta(page.SourceDir, page.SourceFile, page.Type))
		}
	} else {
		s = stripEditAttrs(s)
	}
	// An AMP page (a theme's, or a web story) takes no injected script or
	// style: everything below adds some (1.8.72).
	if isAMPDocument(s) {
		return g.finishAMP(s)
	}
	s = g.fillStorySlot(s, page)
	if page != nil {
		s = g.seoHTMLString(s, *page, isPost)
		// Point agents at the page's other representations (GO-085, generalised
		// by GO-092). Only real source pages have them; the synthetic
		// home/listing context carries no Content, so it is skipped and never
		// advertises a file that was not written.
		if page.Content != "" {
			if g.publishesMarkdown(*page) {
				s = injectMarkdownAlternate(s, markdownLeaf(page.GetURL()))
			}
			s = injectAlternates(s, g.alternateLinks(*page, s))
			s = injectAlternates(s, g.resumeAlternate(*page, s))
		}
	}
	// A page links the stylesheets and scripts of the components it actually
	// contains, and then forgets which those were: the marker is bookkeeping,
	// not content (GO-093).
	s = g.injectComponentAssets(s)
	// Print / PDF and Cook Mode, before Listen so the buttons read in order (1.8.72).
	s = g.pageToolsHTMLString(s, page, isPost)
	// The reading companion and presentation, where story: selects the page (1.9.4).
	s = g.storyHTMLString(s, page, isPost)
	// The article read aloud: the MP3 player or the browser button, where the
	// theme did not place one, and the button's script (1.8.65).
	s = g.listenHTMLString(s, page)
	// Live examples and the REST console, where a page has them (GO-116/118).
	s = injectAPITools(s)
	// Tracking runs on every page, not only the ones with a page context and
	// not only when `seo:` happens to be on (FE-001).
	//
	// It used to ride inside the SEO pass, which meant a site that had asked
	// for a tag manager got it on its posts and pages and NOT on its home page
	// or its archives — the pages an analytics report is mostly about — and a
	// site with `seo: false` got none at all despite having consented. The two
	// were always separate decisions; only the code had them tangled.
	s = g.injectAnalytics(s)
	// The licence's one condition, written into the page (1.9.0).
	s = g.injectAttribution(s)
	// Feed autodiscovery is injected for every page, not only those with a page
	// context. The SEO block runs only for posts and pages, so the site homepage
	// — the first place a reader or a subscription tool looks — never advertised
	// a feed at all (#86).
	s = g.injectFeedLinks(s, lang)
	s = g.injectWebPush(s)
	if g.config.Math {
		s = g.mathHTMLString(s)
	}
	if g.config.Mermaid {
		s = g.mermaidHTMLString(s)
	}
	// Before the link rewrite, so the index URL the script carries is rewritten
	// with every other absolute path rather than staying rooted at / on a site
	// served from a subdirectory (#224).
	if g.config.WebMCP {
		s = injectWebMCP(s, g.webmcpIndexURL(page), g.webmcpAPIURL())
	}
	if g.config.RelativeLinks && g.config.Domain != "" {
		s = relativizeHTMLString(s, g.config.Domain)
	}
	if g.config.PrettyHTML && !g.config.MinifyHTML {
		s = prettifyHTMLString(s)
	}
	if g.config.MinifyHTML {
		s = minifyHTMLString(s, g.config.MinifyHTMLKeepComments)
	}
	// Last, so it sees the finished document: characters arrive from content,
	// from a template and from an injected block alike, and a pass that ran
	// earlier would miss whatever a later step added (#176).
	s = g.sanitizeHTMLString(s)
	return s
}

// renderPageTemplate renders a template into memory, applies the per-file HTML
// transforms and writes the result in a single write (PERF-005). page carries
// the SEO context for posts/pages; nil for listing pages.
func (g *Generator) renderPageTemplate(templateName, outputPath string, data interface{}, page *models.Page, isPost bool) error {
	// Where a build's page time goes (GO-097). Pages render on a worker pool,
	// so the profile takes a sharded slot rather than a shared lock; with
	// profiling off this is one nil check.
	if g.profile != nil {
		started := time.Now()
		defer func() {
			g.profile.Page(g.profileOutputPath(outputPath), time.Since(started))
			g.profile.Count("pages rendered", 1)
		}()
	}
	if g.engine != nil {
		return g.renderWithEngine(templateName, outputPath, data, page, isPost)
	}
	var buf bytes.Buffer
	if err := g.tmpl.ExecuteTemplate(&buf, templateName, data); err != nil {
		return err
	}
	out := buf.String()
	data2 := []byte(out)
	if strings.HasSuffix(strings.ToLower(outputPath), ".html") {
		themeLD := strings.Contains(out, "application/ld+json")
		out = g.transformHTMLPage(out, page, isPost)
		out = g.injectViewAlternates(out, outputPath)
		out = g.injectStructuredData(out, structuredDataOf(data), themeLD)
		g.noteEmptyCanonical(outputPath, out)
		// Re-encode the finished HTML to the page's output encoding, keeping the
		// declared <meta charset> in step with the bytes on disk (GO-087).
		enc := g.encodingFor(page)
		out = setHTMLCharset(out, enc)
		data2 = encodeText(out, enc)
	}
	// #nosec G306 -- Web content files need to be world-readable
	return os.WriteFile(outputPath, data2, 0644)
}

// profileOutputPath names a rendered file the way its reader will: by the URL
// it serves, relative to the output root, so the report matches the site
// rather than the machine it was built on.
func (g *Generator) profileOutputPath(outputPath string) string {
	rel, err := filepath.Rel(g.config.OutputDir, outputPath)
	if err != nil {
		return outputPath
	}
	rel = filepath.ToSlash(rel)
	return "/" + strings.TrimSuffix(rel, "index.html")
}
