// Package models defines data structures for content parsing
package models

import (
	"encoding/json"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/spagu/ssg/internal/i18n"
)

type TranslationLink struct {
	Lang      string
	Locale    string
	Title     string
	URL       string
	Canonical string
	IsCurrent bool
}

// FlexInt is an int that can be unmarshaled from either int or string JSON
type FlexInt int

// UnmarshalJSON implements custom unmarshaling for FlexInt
func (fi *FlexInt) UnmarshalJSON(data []byte) error {
	// Try int first
	var intVal int
	if err := json.Unmarshal(data, &intVal); err == nil {
		*fi = FlexInt(intVal)
		return nil
	}

	// Try string
	var strVal string
	if err := json.Unmarshal(data, &strVal); err == nil {
		if strVal == "" {
			*fi = 0
			return nil
		}
		parsed, err := strconv.Atoi(strVal)
		if err != nil {
			return fmt.Errorf("cannot parse %q as int: %w", strVal, err)
		}
		*fi = FlexInt(parsed)
		return nil
	}

	return fmt.Errorf("cannot unmarshal %s into FlexInt", string(data))
}

// Page represents a page or post content with frontmatter metadata
type Page struct {
	ID       int       `yaml:"id"`
	Title    string    `yaml:"title"`
	Slug     string    `yaml:"slug"`
	Date     time.Time `yaml:"date"`
	Modified time.Time `yaml:"modified"`
	// DateLocal and ModifiedLocal say the date was written without an offset:
	// it is the author's wall-clock time in the page's timezone, not a UTC
	// instant (#514). The generator resolves it once, in finalizeLoadedContent.
	DateLocal     bool `yaml:"-"`
	ModifiedLocal bool `yaml:"-"`
	// DateFromFile and ModifiedFromFile say the date above was not written
	// by anyone: the frontmatter had none and the file's modification time
	// stood in. Good enough to order a listing; not a lastmod, since a fresh
	// clone makes every file as new as the clone.
	DateFromFile     bool `yaml:"-"`
	ModifiedFromFile bool `yaml:"-"`
	// DateFromStore and ModifiedFromStore say the same of a document store
	// (MDDB) that stamped its own creation/update time (#500).
	DateFromStore     bool `yaml:"-"`
	ModifiedFromStore bool `yaml:"-"`
	// InvalidDates lists the `date` / `modified` values present in the source
	// but not readable as a date, as `field: "value"` (#500).
	InvalidDates []string `yaml:"-"`
	// FromRecord marks a page made from an external source's record by a
	// content_map. Its Extra is the raw record, there for templates; its
	// taxonomies come from content_map.taxonomies alone (#344).
	FromRecord bool   `yaml:"-"`
	Status     string `yaml:"status"`
	Type       string `yaml:"type"`
	Link       string `yaml:"link"`
	Author     int    `yaml:"author"`
	Categories []int  `yaml:"categories,omitempty"`

	// Raw fields for flexible parsing (string or int values before resolution)
	AuthorRaw     interface{}   `yaml:"-" json:"-"` // Unresolved author (int or string)
	CategoriesRaw []interface{} `yaml:"-" json:"-"` // Unresolved categories (int or string values)
	Excerpt       string        `yaml:"-"`
	Content       string        `yaml:"-"`
	URLFormat     string        `yaml:"-"` // URL format: "date" or "slug" (set by generator)
	PageFormat    string        `yaml:"-"` // Page output format: "directory", "flat", or "both" (set by generator)
	SourceDir     string        `yaml:"-"` // Source directory path (for co-located asset copying)
	SourceFile    string        `yaml:"-"` // Source filename (e.g. "AUTHENTICATION.md") for .md link rewriting
	// Section places content that has no source directory, such as an MDDB
	// collection, in a content section (#361). Empty for files, whose section is
	// their directory.
	Section string `yaml:"-" json:"-"`
	// ExternalSource is the external_sources entry a `mode: content` page was
	// built from, so `source: <name>` in sitemaps and feeds can select it (#386).
	ExternalSource string `yaml:"-" json:"-"`
	// LegacySlug is the slug the plain Slugify gave a page whose slug
	// slug_transliterate changed (#426); the generator turns its old URL
	// into an alias of the new one. Empty when nothing moved.
	LegacySlug string `yaml:"-" json:"-"`
	// AudioURL is the site-relative URL of the article read aloud, and
	// AudioLength its size in bytes, when tts produced one (1.8.65).
	AudioURL    string `yaml:"-" json:"-"`
	AudioLength int64  `yaml:"-" json:"-"`
	// OGCard is the site-relative URL of the social preview card drawn for a
	// page without a featured image, when og_cards is on (1.9.0).
	OGCard string `yaml:"-" json:"-"`

	// SEO and metadata fields
	Description    string            `yaml:"description"`
	Keywords       string            `yaml:"keywords"`
	Lang           string            `yaml:"lang"`
	Locale         string            `yaml:"-"`
	TranslationKey string            `yaml:"translation_key"`
	Translations   []TranslationLink `yaml:"-"`
	Canonical      string            `yaml:"canonical"`
	Robots         string            `yaml:"robots"`
	Sitemap        string            `yaml:"sitemap"`
	// SitemapChangefreq and SitemapPriority are the page's own <changefreq>
	// and <priority> (#356); empty keeps the build's defaults.
	SitemapChangefreq string   `yaml:"sitemap_changefreq"`
	SitemapPriority   string   `yaml:"sitemap_priority"`
	FeaturedImage     string   `yaml:"featured_image"`
	Tags              []string `yaml:"tags,omitempty"`
	Category          string   `yaml:"category"`

	// Relations are the links this page declares to other pages, by name:
	// `relations: {supersedes: [api-auth-v3], see_also: [oauth-setup]}`
	// (GO-096). The built-in relationships — series, translations, related —
	// keep their own machinery; this is for the ones only an author knows.
	//
	// Values are slugs. RelatedPages holds them once resolved, so a template
	// gets pages rather than strings.
	Relations    map[string][]string `yaml:"-"`
	RelatedPages map[string][]*Page  `yaml:"-" json:"-"`

	// Version and VersionOf place a page in a chain of versions of one
	// document (GO-096). `version_of` is the group; `version` orders it, and
	// the highest is the one search engines should see. Versions is filled by
	// the generator with the whole chain, newest first.
	Version   string  `yaml:"-"`
	VersionOf string  `yaml:"-"`
	Versions  []*Page `yaml:"-" json:"-"`
	IsLatest  bool    `yaml:"-"`

	// Outputs overrides the site's `outputs:` for this page (GO-096): a
	// reference page can publish JSON while the rest of the site does not.
	Outputs []string `yaml:"-"`

	// Paginate asks the generator to split a collection over this page and its
	// /page/N/ siblings, each rendered through the page's own layout with
	// .Pager and .Posts in scope (#267). nil = an ordinary page.
	Paginate *PaginateSpec `yaml:"paginate,omitempty"`

	// Sticky pins a post to the top of the listings that sort by date — the
	// index, the posts page and term archives — the way an editor pinned it in
	// the source CMS (#155). Pinned posts keep their own order among
	// themselves; everything else follows by date.
	Sticky bool `yaml:"sticky,omitempty"`

	// Aliases are old paths that should redirect here. Each generates a
	// meta-refresh + canonical redirect stub excluded from the sitemap (SEO-002).
	Aliases []string `yaml:"aliases,omitempty"`

	// AliasStubs overrides the site-wide alias_stubs default for this page's
	// aliases: false emits only the 301 in _redirects (no meta-refresh copy),
	// true forces stubs even when the site disables them; nil inherits (#65).
	AliasStubs *bool `yaml:"alias_stubs,omitempty"`

	// Schema overrides or extends the page's generated JSON-LD structured data;
	// its keys are deep-merged over the derived data, per-page winning (#61).
	Schema map[string]interface{} `yaml:"schema,omitempty"`

	// TaxonomiesFM is the raw frontmatter `taxonomies:` map (taxonomies-feature.md);
	// Taxonomies is the resolved form filled by the generator after merging the
	// map, direct fields and legacy category/tags/series by priority.
	TaxonomiesFM map[string]interface{} `yaml:"-" json:"-"`
	Taxonomies   map[string][]string    `yaml:"-"`

	// Series groups posts into an ordered set with a landing page and prev/next
	// navigation (AX-005). The neighbour fields are computed by the generator.
	Series          string `yaml:"series,omitempty"`
	SeriesPrevURL   string `yaml:"-"`
	SeriesPrevTitle string `yaml:"-"`
	SeriesNextURL   string `yaml:"-"`
	SeriesNextTitle string `yaml:"-"`

	// Computed reading metadata, exposed to templates as .WordCount / .ReadingTime
	// (BLOG-006). Set by ComputeReadingStats; not read from frontmatter.
	WordCount   int `yaml:"-"`
	ReadingTime int `yaml:"-"` // Estimated minutes at wordsPerMinute

	// HasMath marks pages containing math delimiters so KaTeX assets are injected
	// only where needed (AX-004). Set by the generator when math is enabled.
	HasMath bool `yaml:"-"`

	// PermalinkPath is a pre-expanded, sanitized relative output path (SEO-001).
	// When set by the generator from a configured permalink pattern it overrides
	// the default date/slug path for both URL and output-path computation. The
	// frontmatter Link field still takes priority over this.
	PermalinkPath string `yaml:"-"`

	// LangPrefix is a language segment (e.g. "en") prepended to the URL/output path
	// for non-default languages in multilingual builds (PLAT-005). Not applied when
	// an explicit Link is set.
	LangPrefix string `yaml:"-"`

	// Template selection
	Layout   string `yaml:"layout"`   // Custom layout template (e.g., "blog-hub", "landing")
	Template string `yaml:"template"` // Custom template name

	// Extra holds any additional frontmatter fields not explicitly defined
	// This allows templates to access custom fields like defaultVideo, playlist, etc.
	Extra map[string]interface{} `yaml:"-"`
}

// GetURL returns the URL path for this page/post
// Link field from frontmatter ALWAYS takes priority
// Posts without Link: use URLFormat ("date" or "slug")
// Pages without Link: use slug
// PageFormat "flat" returns .html suffix, "directory"/"both" returns trailing slash
// queryOnlyLink reports whether a parsed link carries its meaning entirely in
// the query string — a root path plus a query, like "/?cpt=123". Such a link
// names a dynamic address; a static build serves nothing there, so it is
// ignored and the page falls back to its slug-derived address (#234).
func queryOnlyLink(u *url.URL) bool {
	return (u.Path == "" || u.Path == "/") && u.RawQuery != ""
}

func (p Page) GetURL() string {
	// Link field ALWAYS takes priority (for both posts and pages)
	if p.Link != "" {
		if u, err := url.Parse(p.Link); err == nil && !queryOnlyLink(u) {
			path := u.Path
			if !strings.HasPrefix(path, "/") {
				path = "/" + path
			}
			// A link that already names a file is final: it is the highest-precedence
			// URL source, so decorating it further contradicts what it declares.
			// Appending a slash turned "/validator.html" into "/validator.html/",
			// which is a directory, not the file the author asked for (#81).
			if HasPageExtension(path) {
				return path
			}
			if !strings.HasSuffix(path, "/") {
				path = path + "/"
			}
			return path
		}
	}

	basePath := p.getBasePath()
	// The generator writes a page whose path is "404" to /404.html whatever
	// page_format says, because that flat file is what static hosts serve for
	// an unmatched path. The address has to say the same, or the canonical,
	// og:url and hreflang name a /404/ directory that was never written — and
	// strict link checking fails the build on the page's own head (#284).
	if p.PageFormat == "flat" || basePath == notFoundBasePath {
		return basePath + ".html"
	}
	return basePath + "/"
}

// notFoundBasePath is the base path the generator writes as the root 404.html.
const notFoundBasePath = "/404"

// IsNotFound reports whether this is the site's error page — the one the
// generator writes as the root 404.html. It is not content: the sitemap never
// lists it, and a theme can use `.Page.IsNotFound` to mark it noindex and
// leave out canonical, hreflang and og:url without hard-coding the slug (#333).
func (p Page) IsNotFound() bool {
	return p.getBasePath() == notFoundBasePath
}

// getBasePath returns the base URL path without trailing slash or extension,
// applying any language prefix (PLAT-005).
func (p Page) getBasePath() string {
	base := p.getBasePathRaw()
	if p.LangPrefix != "" {
		return "/" + p.LangPrefix + base
	}
	return base
}

// getBasePathRaw computes the language-agnostic base path.
func (p Page) getBasePathRaw() string {
	// Configured permalink pattern (SEO-001) overrides the default date/slug path.
	if p.PermalinkPath != "" {
		return "/" + strings.Trim(SanitizeRelPath(p.PermalinkPath), "/")
	}
	if p.Type == "post" {
		if p.URLFormat == "slug" {
			return fmt.Sprintf("/%s", p.Slug)
		}
		return fmt.Sprintf("/%d/%02d/%02d/%s",
			p.Date.Year(), p.Date.Month(), p.Date.Day(), p.Slug)
	}
	return fmt.Sprintf("/%s", p.Slug)
}

// GetCanonical returns the full canonical URL for this page/post
func (p Page) GetCanonical(domain string) string {
	return fmt.Sprintf("https://%s%s", domain, p.GetURL())
}

// DeclaredCanonical is the canonical URL the page names for itself, from front
// matter or a source's content_map `canonical:` (#473), or "" when it names
// none and is its own canonical. A site path is resolved against domain the
// way GetCanonical builds the page's own URL; any other value is used as
// written.
func (p Page) DeclaredCanonical(domain string) string {
	if strings.HasPrefix(p.Canonical, "/") && !strings.HasPrefix(p.Canonical, "//") {
		return "https://" + domain + p.Canonical
	}
	return p.Canonical
}

// SitemapOptOut reports whether a `sitemap:` value takes the page out of every
// sitemap file. Front matter and content_map share it (#473), so a record and
// a hand-written page accept the same value: "no", in any case.
func SitemapOptOut(value string) bool {
	return strings.EqualFold(value, "no")
}

// GetOutputPath returns the filesystem path for this page/post
// Link field from frontmatter ALWAYS takes priority.
//
// The returned sub-path is always sanitized (see SanitizeRelPath) so that
// untrusted slug/link values — e.g. supplied by a remote mddb server — can
// never escape the output directory via path traversal (SEC-001).
func (p Page) GetOutputPath() string {
	// Link field ALWAYS takes priority (for both posts and pages); no language prefix.
	if p.Link != "" {
		if u, err := url.Parse(p.Link); err == nil {
			if rel := SanitizeRelPath(u.Path); rel != "" || u.RawQuery == "" {
				// "/www/player.html/" is a directory named player.html: keep the
				// slash so the generator does not take it for the file (#495).
				if rel != "" && strings.HasSuffix(u.Path, "/") && HasPageExtension(rel) {
					return rel + "/"
				}
				return rel
			}
			// A link that is all query — "/?modula-gallery=1289" — names a
			// dynamic address a static build cannot serve. Taking its empty
			// path at face value claimed the site root and overwrote the
			// front page with whichever such page rendered last (#234). The
			// slug-derived path below is somewhere; the root belongs to the
			// one page that names it plainly with link: "/".
		}
	}

	sub := p.getOutputSubPath()
	if p.LangPrefix != "" {
		return SanitizeRelPath(p.LangPrefix + "/" + sub)
	}
	return SanitizeRelPath(sub)
}

// getOutputSubPath computes the language-agnostic output sub-path (SEO-001).
func (p Page) getOutputSubPath() string {
	// Configured permalink pattern (SEO-001) overrides the default date/slug path.
	if p.PermalinkPath != "" {
		return p.PermalinkPath
	}
	if p.Type == "post" {
		// URLFormat="slug" uses slug-only path
		if p.URLFormat == "slug" {
			return p.Slug
		}
		// Default: date-based path
		return fmt.Sprintf("%d/%02d/%02d/%s",
			p.Date.Year(), p.Date.Month(), p.Date.Day(), p.Slug)
	}
	// Pages: use slug
	return p.Slug
}

// HasPageExtension reports whether a path already names an HTML-ish file, in
// which case page_format must not decorate it further (#81). Only the handful of
// extensions a page is actually served under count — a slug that merely contains
// a dot ("v1.0") is still a directory.
//
// A path that ends in "/" is a directory whatever its last segment looks like:
// "/www/player.html/" is player.html/index.html, not a file (#495).
func HasPageExtension(p string) bool {
	if strings.HasSuffix(p, "/") {
		return false
	}
	ext := strings.ToLower(path.Ext(p))
	switch ext {
	case ".html", ".htm", ".xml", ".json", ".txt":
		return true
	}
	return false
}

// SanitizeRelPath returns a cleaned, relative sub-path that cannot escape its
// root. Untrusted input (slug/link from mddb) may contain "..", absolute paths
// or Windows separators; anchoring at "/" before path.Clean collapses any such
// traversal, and the leading separator is then stripped to yield a safe
// relative path. Guards against path traversal / arbitrary write (SEC-001).
func SanitizeRelPath(p string) string {
	// Normalize Windows separators so "\.." cannot bypass the cleaning.
	p = strings.ReplaceAll(p, "\\", "/")
	// Anchor at root: path.Clean("/"+"../../etc") == "/etc", never above root.
	cleaned := path.Clean("/" + p)
	// Strip the leading slash to produce a relative path ("" stays "").
	return strings.TrimPrefix(cleaned, "/")
}

// wordsPerMinute is the assumed silent-reading speed used for ReadingTime (BLOG-006).
const wordsPerMinute = 200

// markupStripRe is the markup this counter ignores so word counts reflect prose,
// not tags/shortcodes: HTML tags (<...>), brace shortcodes ({{...}}) and bracket
// shortcodes ([name ...]). countProseWords implements exactly this pattern by
// hand; the expression is kept as the specification it is checked against
// (TestCountProseWordsMatchesRegex).
var markupStripRe = regexp.MustCompile(`<[^>]*>|{{[^}]*}}|\[/?[a-zA-Z][^\]]*\]`)

// ComputeReadingStats computes WordCount and ReadingTime from Content (BLOG-006).
// Markup is skipped so the count reflects readable prose. ReadingTime is
// ceil(words / wordsPerMinute), at least 1 minute for any non-empty text and 0
// for empty content. Safe to call multiple times (idempotent).
func (p *Page) ComputeReadingStats() {
	words := countProseWords(p.Content)
	p.WordCount = words
	if words == 0 {
		p.ReadingTime = 0
		return
	}
	// Rounded up, so any prose (words > 0) reads in at least one minute.
	p.ReadingTime = (words + wordsPerMinute - 1) / wordsPerMinute
}

// countProseWords counts whitespace-separated words in s, treating each markup
// token (see markupStripRe) as a separator rather than as text.
//
// This is the hot path of a large build: it used to strip markup with a regex
// ReplaceAllString and then call strings.Fields, which ran the regex engine over
// every page and allocated two throwaway strings per page — on a 2000-post corpus
// that was roughly half the build. Scanning once, counting word boundaries in
// place, allocates nothing (PERF-013). Behaviour is identical by construction and
// checked against the regex on random input.
func countProseWords(s string) int {
	words := 0
	inWord := false
	for i := 0; i < len(s); {
		if n := markupTokenLen(s, i); n > 0 {
			inWord = false // markup separates words, as replacing it with " " did
			i += n
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case unicode.IsSpace(r):
			inWord = false
		case !inWord:
			inWord = true
			words++
		}
		i += size
	}
	return words
}

// markupTokenLen returns the byte length of the markup token starting at s[i], or
// 0 when none starts there. The three forms mirror markupStripRe; each needs its
// closing delimiter, so an unterminated "<" is ordinary text, exactly as the
// regex treats it.
func markupTokenLen(s string, i int) int {
	switch s[i] {
	case '<': // <[^>]*>
		if j := strings.IndexByte(s[i+1:], '>'); j >= 0 {
			return j + 2
		}
	case '{': // {{[^}]*}}
		if i+1 < len(s) && s[i+1] == '{' {
			k := i + 2
			for k < len(s) && s[k] != '}' {
				k++
			}
			if k+1 < len(s) && s[k] == '}' && s[k+1] == '}' {
				return k + 2 - i
			}
		}
	case '[': // \[/?[a-zA-Z][^\]]*\]
		k := i + 1
		if k < len(s) && s[k] == '/' {
			k++
		}
		if k < len(s) && isASCIILetter(s[k]) {
			for k < len(s) && s[k] != ']' {
				k++
			}
			if k < len(s) {
				return k + 1 - i
			}
		}
	}
	return 0
}

func isASCIILetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

// HasValidCategories reports whether the post is filed under any category.
//
// Deprecated: it used to answer "any category other than id 1", on the
// assumption that id 1 is WordPress's "Uncategorized" — an assumption that is
// only ever right by coincidence, and that hid a real archive on every export
// numbering its categories from 1 (#243). Without the site's category table
// there is nothing here to recognise the catch-all term by, so this reports
// membership only. Use [Page.HasCategoriesOtherThanCatchAll], which resolves the
// ids and applies [IsCatchAllCategory]; the `hasValidCategories` template helper
// already does.
func (p Page) HasValidCategories() bool {
	return len(p.Categories) > 0
}

// Category represents a content category
// Every field here is theme-facing API, reached as `.Site.Categories`, and
// several are read by nothing in the generator itself (GO-045). That is not
// dead weight: `Count` renders "12 posts" beside a term, `Parent` builds a
// nested category menu, `Link` is the URL the source CMS served the archive
// at, which a migrated site may still want to link. They are documented in
// docs/TEMPLATES.md rather than removed, because removing them would break
// themes silently and save nothing.
type Category struct {
	ID          int    `json:"id"`
	Count       int    `json:"count"`
	Description string `json:"description"`
	Link        string `json:"link"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Parent      int    `json:"parent"`
}

// Author represents a site author
type Author struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// MediaItem represents a media file
// Like Category, this is theme-facing API at `.Site.Media` (GO-045). The
// generator itself reads only MediaDetails.File, when it resolves a featured
// image; everything else is here for a template — MimeType to choose an icon
// for a document link, Width/Height to write the attributes that stop a page
// shifting as images load, SourceURL to point at the original on a site that
// did not copy its media across. Documented in docs/TEMPLATES.md.
//
// FlexInt on Width/Height is load-bearing rather than decorative: an export
// writes them as strings about as often as numbers.
type MediaItem struct {
	ID           int    `json:"id"`
	Slug         string `json:"slug"`
	Title        Title  `json:"title"`
	MediaType    string `json:"media_type"`
	MimeType     string `json:"mime_type"`
	SourceURL    string `json:"source_url"`
	MediaDetails struct {
		Width  FlexInt `json:"width"`
		Height FlexInt `json:"height"`
		File   string  `json:"file"`
	} `json:"media_details"`
}

// Title represents rendered title
type Title struct {
	Rendered string `json:"rendered"`
}

// Metadata represents the full metadata.json structure. Unconsumed export
// fields (e.g. exported_at) are simply not declared — the JSON decoder skips
// them (GO-042).
type Metadata struct {
	Categories []Category  `json:"categories"`
	Media      []MediaItem `json:"media"`
	Users      []Author    `json:"users"`
	// Tags mirrors the WordPress export's tag terms (id/name/slug), used to
	// resolve numeric tag ids in frontmatter the same way users resolves
	// author ids (issue #27). The Category shape fits tag terms as-is.
	Tags []Category `json:"tags"`

	// Marketing and Analytics carry the site's own wiring as discovered by an
	// exporter's crawl (wpexporter >= 1.8.1): brand assets, social identity,
	// search-console verification and tracking ids. A migration cannot
	// reconstruct these afterwards — they live in the source theme, not in the
	// content — so they travel with the content and reach the templates.
	Marketing Marketing    `json:"marketing"`
	Analytics AnalyticsIDs `json:"analytics"`

	// Site is what the source CMS calls itself: the name and tagline shown in
	// its own settings, its canonical URL, its locale and timezone. A migration
	// that drops these starts the new project as "example.com" with no title,
	// which is exactly the data the export already had (#128).
	Site SiteInfo `json:"site"`

	// Menus is the navigation an editor arranged in the CMS — the one part of
	// a site that cannot be derived from its content (#132). Absent when the
	// export ran without credentials: WordPress gates menus behind
	// edit_theme_options.
	Menus []Menu `json:"menus"`

	// CustomTypes is what the source CMS registered beyond pages and posts —
	// Services, Portfolio, Realizacje. The field that matters here is
	// HasArchive: a type's archive is a listing the CMS renders, not a document,
	// so it cannot travel with the content and the generator has to be told
	// whether the source served one (#165). Absent from exports that predate the
	// field, in which case `type_archives` in the config is the only answer.
	CustomTypes []CustomType `json:"custom_types"`
}

// CustomType describes one content type the source CMS registered.
type CustomType struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
	// HasArchive is whether the source served a listing at the type's own
	// section. It is not derivable from the content: a site can register a type
	// whose entries are addressable while its section 404s, and the reported
	// case had one of each.
	HasArchive bool `json:"has_archive"`
	// ArchiveLink is the address the source published that listing at, as a
	// root-relative path — "/realizacje/", or "/nasze-prace/" when the type's
	// archive does not sit at its own slug. WordPress lets `has_archive` BE a
	// slug, so assuming the type slug would build the section at an address
	// nothing links to while the real one stayed a 404. Empty means the type's
	// own slug (wpexporter 1.8.15+ always fills it when HasArchive is true).
	ArchiveLink string `json:"archive_link"`
}

// SiteInfo is the source site's self-description, straight from its settings.
// Every field is best-effort: an export that did not report one leaves it empty.
type SiteInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	URL         string `json:"url"`
	HomeURL     string `json:"home_url"`
	Timezone    string `json:"timezone"`
	Language    string `json:"language"`
}

// Marketing is the site-level identity a migrated site would otherwise lose:
// verification tokens, social defaults, profile links and brand assets. Every
// field is best-effort — an absent one is empty, never invented.
//
// The yaml/toml tags carry the same names as the json ones. Until 1.8.60 the
// struct had json tags only, so `marketing:` in a YAML config — the block #264
// added — decoded by lowercased field name: `og_site_name` was an unknown key
// and `og_image` was silently dropped. The feature shipped, and the config
// path to it did not work. A struct read from more than one format needs a tag
// per format, and a test that loads it through each.
type Marketing struct {
	Verification   map[string]string `json:"verification" yaml:"verification" toml:"verification"`
	SocialProfiles map[string]string `json:"social_profiles" yaml:"social_profiles" toml:"social_profiles"`
	OGSiteName     string            `json:"og_site_name" yaml:"og_site_name" toml:"og_site_name"`
	OGImage        string            `json:"og_image" yaml:"og_image" toml:"og_image"`
	TwitterSite    string            `json:"twitter_site" yaml:"twitter_site" toml:"twitter_site"`
	Favicon        string            `json:"favicon" yaml:"favicon" toml:"favicon"`
	AppleTouchIcon string            `json:"apple_touch_icon" yaml:"apple_touch_icon" toml:"apple_touch_icon"`
	Logo           string            `json:"logo" yaml:"logo" toml:"logo"`
	ThemeColor     string            `json:"theme_color" yaml:"theme_color" toml:"theme_color"`
	// Colors is the source theme's palette by role ("primary", "secondary",
	// "accent", "text", "background", "link"), read by the exporter from the
	// theme's own CSS custom properties (wpexporter >= 1.8.2). It is the one
	// part of a site's look a migration can carry verbatim (#128).
	Colors map[string]string `json:"colors" yaml:"colors" toml:"colors"`
}

// Empty reports whether nothing was discovered, so callers can skip the whole
// block rather than emit empty markup.
func (m Marketing) Empty() bool {
	return len(m.Verification) == 0 && len(m.SocialProfiles) == 0 && len(m.Colors) == 0 &&
		m.OGSiteName == "" && m.OGImage == "" && m.TwitterSite == "" &&
		m.Favicon == "" && m.AppleTouchIcon == "" && m.Logo == "" && m.ThemeColor == ""
}

// SiteData holds all parsed content for template rendering
type SiteData struct {
	Domain string
	// Title and Description are the site's own name and tagline, reaching
	// templates as .Site.Title / .Site.Description. Configuration wins; a
	// migrated site falls back to what its export recorded (#128).
	Title       string
	Description string
	// Colors is the site palette by role, as .Site.Colors.primary and as CSS
	// custom properties in the head.
	Colors     map[string]string
	Pages      []Page
	Posts      []Page
	Categories map[int]Category
	Media      map[int]MediaItem
	Authors    map[int]Author
	// Tags maps WordPress tag term ids to their name/slug (issue #27).
	Tags map[int]Category
	// TagSlugs maps lowercased tag names RESOLVED FROM NUMERIC IDS to the
	// export's canonical slug. Only id-resolved tags get canonical slugs, so
	// hand-written tag names keep their historical derived URLs (issue #27,
	// backward compatible by construction).
	TagSlugs map[string]string
	// Marketing and Analytics reach templates as .Site.Marketing /
	// .Site.Analytics, so a theme can render the site's icons, social
	// identity and tracking without the author retyping what the migration
	// already found.
	Marketing Marketing
	Analytics map[string]string
	// Menus reaches templates as .Site.Menus.<location> (or .<slug>), each with
	// .Items already nested and ordered as the source site rendered them.
	Menus map[string]Menu
	// CustomTypes is what the source CMS registered beyond pages and posts, as
	// recorded by the export. HasArchive decides whether /<type>/ is built (#165);
	// a theme can also read the list to render its own section index.
	CustomTypes []CustomType
	// Comments are the readers' comments a migration carried across, keyed by
	// the page URL they belong to. A page's own thread reaches its template as
	// .Comments (#142).
	Comments        map[string][]Comment
	Language        i18n.LanguageConfig
	Languages       []i18n.LanguageConfig
	DefaultLanguage string
	LanguagePages   []Page
	LanguagePosts   []Page
}

// ResolveFlexibleFields resolves raw author/category strings to integer IDs
// using reverse-lookup maps built from loaded metadata.
// Call this after all metadata (authors, categories) has been loaded.
func (sd *SiteData) ResolveFlexibleFields() {
	authorByName := make(map[string]int)
	authorBySlug := make(map[string]int)
	for _, a := range sd.Authors {
		authorByName[strings.ToLower(a.Name)] = a.ID
		authorBySlug[strings.ToLower(a.Slug)] = a.ID
	}

	catByName := make(map[string]int)
	catBySlug := make(map[string]int)
	for _, c := range sd.Categories {
		catByName[strings.ToLower(c.Name)] = c.ID
		catBySlug[strings.ToLower(c.Slug)] = c.ID
	}

	if sd.TagSlugs == nil {
		sd.TagSlugs = make(map[string]string)
	}
	resolvePages := func(pages []Page) {
		for i := range pages {
			resolveAuthor(&pages[i], authorByName, authorBySlug)
			resolveCategories(&pages[i], catByName, catBySlug)
			resolveTags(&pages[i], sd.Tags, sd.TagSlugs)
		}
	}

	resolvePages(sd.Pages)
	resolvePages(sd.Posts)
}

// resolveTags replaces numeric WordPress tag ids in a page's tags with the
// term names from metadata.json `tags`, mirroring how author ids resolve via
// `users` (issue #27). The canonical export slug is recorded ONLY for
// id-resolved names, so hand-written tags keep their historical derived
// slugs. Non-numeric values and unknown ids pass through.
func resolveTags(p *Page, tags map[int]Category, tagSlugs map[string]string) {
	if len(tags) == 0 || len(p.Tags) == 0 {
		return
	}
	for i, raw := range p.Tags {
		id, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil {
			continue
		}
		if term, ok := tags[id]; ok && term.Name != "" {
			p.Tags[i] = term.Name
			if term.Slug != "" {
				tagSlugs[strings.ToLower(term.Name)] = term.Slug
			}
		}
	}
}

// resolveAuthor resolves AuthorRaw to Author ID
func resolveAuthor(p *Page, byName, bySlug map[string]int) {
	if p.AuthorRaw == nil || p.Author != 0 {
		return
	}
	switch v := p.AuthorRaw.(type) {
	case int:
		p.Author = v
	case float64:
		p.Author = int(v)
	case string:
		lower := strings.ToLower(v)
		if id, ok := byName[lower]; ok {
			p.Author = id
		} else if id, ok := bySlug[lower]; ok {
			p.Author = id
		}
		// If still 0 — try parsing as numeric string
		if p.Author == 0 {
			if parsed, err := strconv.Atoi(v); err == nil {
				p.Author = parsed
			}
		}
	}
}

// resolveCategories resolves CategoriesRaw to Categories IDs
func resolveCategories(p *Page, byName, bySlug map[string]int) {
	if len(p.CategoriesRaw) == 0 || len(p.Categories) > 0 {
		return
	}
	for _, raw := range p.CategoriesRaw {
		switch v := raw.(type) {
		case int:
			p.Categories = append(p.Categories, v)
		case float64:
			p.Categories = append(p.Categories, int(v))
		case string:
			lower := strings.ToLower(v)
			if id, ok := byName[lower]; ok {
				p.Categories = append(p.Categories, id)
			} else if id, ok := bySlug[lower]; ok {
				p.Categories = append(p.Categories, id)
			} else if parsed, err := strconv.Atoi(v); err == nil {
				p.Categories = append(p.Categories, parsed)
			}
		}
	}
}

// Slugify converts an arbitrary label into a URL-safe slug: lowercase, with
// every run of anything else collapsed to a single hyphen.
//
// It lives here rather than in the generator because two producers need it —
// the generator, for series and term names (AX-005), and the external-source
// mapper, for pages built from records (GO-098). Two implementations would
// eventually disagree about a URL, and a URL is a promise.
func Slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			prevDash = false
		default:
			if !prevDash {
				b.WriteByte('-')
				prevDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}
