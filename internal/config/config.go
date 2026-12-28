// Package config handles SSG configuration file parsing
package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/spagu/ssg/internal/externalsource"
	ssgi18n "github.com/spagu/ssg/internal/i18n"
	"github.com/spagu/ssg/internal/models"
	"github.com/spagu/ssg/internal/modules"
	"github.com/spagu/ssg/internal/taxonomy"
	"gopkg.in/yaml.v3"
)

// Shortcode defines a reusable content snippet
type Shortcode struct {
	Name     string            `yaml:"name" toml:"name" json:"name"`             // Shortcode name (e.g., "thunderpick")
	Type     string            `yaml:"type" toml:"type" json:"type"`             // Type for template logic (e.g., "banner")
	Template string            `yaml:"template" toml:"template" json:"template"` // Template file (required)
	Title    string            `yaml:"title" toml:"title" json:"title"`          // Title/heading
	Text     string            `yaml:"text" toml:"text" json:"text"`             // Text content
	Url      string            `yaml:"url" toml:"url" json:"url"`                // Link URL
	Logo     string            `yaml:"logo" toml:"logo" json:"logo"`             // Logo/image path
	Legal    string            `yaml:"legal" toml:"legal" json:"legal"`          // Legal text
	Ranking  float64           `yaml:"ranking" toml:"ranking" json:"ranking"`    // Ranking score (e.g., 3.5)
	Tags     []string          `yaml:"tags" toml:"tags" json:"tags"`             // Tags for categorization (e.g., ["game", "public"])
	Data     map[string]string `yaml:"data" toml:"data" json:"data"`             // Additional custom data
}

// MddbConfig holds MDDB connection settings
type MddbConfig struct {
	Enabled    bool   `yaml:"enabled" toml:"enabled" json:"enabled"`          // Enable mddb as content source
	URL        string `yaml:"url" toml:"url" json:"url"`                      // Base URL (e.g., "http://localhost:11023" or "localhost:11024" for gRPC)
	Protocol   string `yaml:"protocol" toml:"protocol" json:"protocol"`       // Connection protocol: "http" (default) or "grpc"
	APIKey     string `yaml:"api_key" toml:"api_key" json:"api_key"`          // Optional API key
	Collection string `yaml:"collection" toml:"collection" json:"collection"` // Collection name for content
	Lang       string `yaml:"lang" toml:"lang" json:"lang"`                   // Language filter (e.g., "en_US")
	Timeout    int    `yaml:"timeout" toml:"timeout" json:"timeout"`          // Request timeout in seconds
	BatchSize  int    `yaml:"batch_size" toml:"batch_size" json:"batch_size"` // Batch size for pagination (default: 1000)
	Watch      bool   `yaml:"watch" toml:"watch" json:"watch"`                // Enable watch mode for MDDB changes
	// AllowHTTP permits sending the API key over plaintext http:// to a
	// non-loopback host — a container network that never leaves the host is
	// the same trust boundary as loopback, spelled with a service name. Off by
	// default; the same opt-in `external_sources` already take (#201).
	AllowHTTP bool `yaml:"allow_http" toml:"allow_http" json:"allow_http"`
	// Trusted marks the MDDB server's content as written by the site's own
	// authors. Off by default: documents from MDDB are run through the HTML
	// sanitizer (sanitize_html), so a compromised or shared server cannot plant
	// <script> in the generated pages (SEC-003).
	Trusted       bool `yaml:"trusted" toml:"trusted" json:"trusted"`
	WatchInterval int  `yaml:"watch_interval" toml:"watch_interval" json:"watch_interval"` // Watch interval in seconds (default: 30)
	// Sources reads several collections in one build, each with its own
	// metadata filter, content type and section (#361). Empty means the one
	// `collection` above, as before.
	Sources []MddbSource `yaml:"sources" toml:"sources" json:"sources"`
}

// MddbSource is one collection an MDDB build reads (#361). Filter is passed to
// the server as filterMeta — each key lists the values a document may have —
// so what it leaves out never reaches the build directory or the search index.
// Type "page" or "post" files every document as that; empty keeps each
// document's own `type` meta. Section is the content section the documents
// belong to, the key schema_defaults, language_sections and feeds match.
type MddbSource struct {
	Collection string              `yaml:"collection" toml:"collection" json:"collection"`
	Filter     map[string][]string `yaml:"filter" toml:"filter" json:"filter"`
	Type       string              `yaml:"type" toml:"type" json:"type"`
	Section    string              `yaml:"section" toml:"section" json:"section"`
}

// Collections names every collection the build reads, in order and once each,
// which is what the watch loop checksums.
func (m MddbConfig) Collections() []string {
	if len(m.Sources) == 0 {
		if m.Collection == "" {
			return nil
		}
		return []string{m.Collection}
	}
	seen := map[string]bool{}
	var out []string
	for _, src := range m.Sources {
		if src.Collection != "" && !seen[src.Collection] {
			seen[src.Collection] = true
			out = append(out, src.Collection)
		}
	}
	return out
}

// ContentSource is one extra Markdown root merged into the site (CONTENT-002).
// `path` is required; `type` is "page" (default) or "post"; `category` files
// every entry of the source under one category, created when the loaded
// metadata does not already define it. Per-file frontmatter always wins.
// `name` is optional and used only so include files can contribute a source by
// name without clobbering the others (GO-076).
type ContentSource struct {
	Name     string `yaml:"name" toml:"name" json:"name"`
	Path     string `yaml:"path" toml:"path" json:"path"`
	Type     string `yaml:"type" toml:"type" json:"type"`
	Category string `yaml:"category" toml:"category" json:"category"`
}

// RobotsRule is one User-agent block in a custom robots.txt (GO-089). Allow and
// Disallow are path patterns; CrawlDelay is seconds (0 = omitted).
type RobotsRule struct {
	UserAgent  string   `yaml:"user_agent" toml:"user_agent" json:"user_agent"`
	Allow      []string `yaml:"allow" toml:"allow" json:"allow"`
	Disallow   []string `yaml:"disallow" toml:"disallow" json:"disallow"`
	CrawlDelay int      `yaml:"crawl_delay" toml:"crawl_delay" json:"crawl_delay"`
}

// Config represents all SSG configuration options
type Config struct {
	// Positional arguments (can be set in config)
	Source   string `yaml:"source" toml:"source" json:"source"`
	Template string `yaml:"template" toml:"template" json:"template"`
	Domain   string `yaml:"domain" toml:"domain" json:"domain"`

	// Site identity. Title and Description reach templates as .Site.Title /
	// .Site.Description and back the default <title> and meta description.
	// A migration fills them in from the source site's own settings; when they
	// are absent the export's metadata.json still supplies them, so nothing has
	// to be retyped (#128).
	Title       string `yaml:"title" toml:"title" json:"title"`
	Description string `yaml:"description" toml:"description" json:"description"`

	// Colors is the site palette by role — primary, secondary, accent, text,
	// background — reaching templates as .Site.Colors.primary and exported to
	// CSS as --ssg-color-primary. A migration fills it in from the source
	// theme's own custom properties; a hand-written value always wins.
	Colors map[string]string `yaml:"colors" toml:"colors" json:"colors"`

	// PostsPage moves the generated post listing off the site root, e.g. "blog"
	// publishes it at /blog/ (and /blog/page/2/). This is the second half of
	// WordPress's own arrangement: a content page at `/` is the front page, and
	// the posts get a home of their own. When a page claims the root and this is
	// empty, the listing is not generated at all (#129).
	PostsPage string `yaml:"posts_page" toml:"posts_page" json:"posts_page"`

	// Paths
	ContentDir   string `yaml:"content_dir" toml:"content_dir" json:"content_dir"`
	TemplatesDir string `yaml:"templates_dir" toml:"templates_dir" json:"templates_dir"`
	OutputDir    string `yaml:"output_dir" toml:"output_dir" json:"output_dir"`

	// MDDB Content Source
	Mddb MddbConfig `yaml:"mddb" toml:"mddb" json:"mddb"`

	// Template Engine
	Engine      string `yaml:"engine" toml:"engine" json:"engine"`                   // go, pongo2, mustache, handlebars
	OnlineTheme string `yaml:"online_theme" toml:"online_theme" json:"online_theme"` // URL to download theme
	// OnlineThemeSHA256 is the expected SHA-256 of the online_theme archive; a
	// mismatch stops the build before anything is extracted (SEC-005).
	OnlineThemeSHA256 string `yaml:"online_theme_sha256" toml:"online_theme_sha256" json:"online_theme_sha256"`

	// Server & Development
	HTTP  bool   `yaml:"http" toml:"http" json:"http"`
	Host  string `yaml:"host" toml:"host" json:"host"` // Dev-server bind address (default: 127.0.0.1; use 0.0.0.0 to expose)
	Port  int    `yaml:"port" toml:"port" json:"port"`
	Watch bool   `yaml:"watch" toml:"watch" json:"watch"`
	// AutoReload injects a live-reload client into served HTML so the browser
	// refreshes itself after each successful rebuild. On by default in
	// --http --watch; --no-auto-reload (or auto_reload: false) opts out. Pointer
	// so unset ⇒ on (GO-090).
	AutoReload  *bool  `yaml:"auto_reload" toml:"auto_reload" json:"auto_reload"`
	WatchRunner string `yaml:"watch_runner" toml:"watch_runner" json:"watch_runner"`
	// WatchRunnerConfig points the watch runner at a config file living outside
	// the project root (e.g. a wrangler.toml kept in deploy/ instead of .ssg/).
	// Passed as `--config <path>` to wrangler and custom runners, and as the
	// positional config argument to workerd (GO-054).
	WatchRunnerConfig string `yaml:"watch_runner_config" toml:"watch_runner_config" json:"watch_runner_config"`
	// WatchRunnerDir is the working directory the runner is started in — the
	// monorepo case, where the Worker lives in a subdirectory (booking/apps/api)
	// while content and templates live at the repo root (GO-054).
	WatchRunnerDir string `yaml:"watch_runner_dir" toml:"watch_runner_dir" json:"watch_runner_dir"`
	Clean          bool   `yaml:"clean" toml:"clean" json:"clean"`

	// TLS for the built-in server (v1.8.1). Manual: point TLSCert/TLSKey at a
	// certificate+key. Auto: TLSAuto obtains a Let's Encrypt cert for TLSDomain
	// (needs a public domain and ports 80/443). Manual takes priority.
	TLSCert   string `yaml:"tls_cert" toml:"tls_cert" json:"tls_cert"`
	TLSKey    string `yaml:"tls_key" toml:"tls_key" json:"tls_key"`
	TLSAuto   bool   `yaml:"tls_auto" toml:"tls_auto" json:"tls_auto"`
	TLSDomain string `yaml:"tls_domain" toml:"tls_domain" json:"tls_domain"`

	// Server hardening for public serving (v1.8.1). Cache-Control and security
	// headers are applied automatically; these tune the rest.
	Gzip     bool   `yaml:"gzip" toml:"gzip" json:"gzip"`                // gzip-compress responses on the fly
	MaxConns int    `yaml:"max_conns" toml:"max_conns" json:"max_conns"` // cap concurrent connections (0 = unlimited)
	MemLimit string `yaml:"mem_limit" toml:"mem_limit" json:"mem_limit"` // alias of resources.memory, which wins when both are set (#384)

	// Resources is the CPU and memory ceiling every command runs under (#384).
	Resources ResourcesConfig `yaml:"resources" toml:"resources" json:"resources"`

	// BuildWorkers caps concurrency for the parallelizable build stages (WebP
	// image conversion first). Unset ⇒ one worker per CPU (use the whole machine);
	// an explicit 0 ⇒ off (fully sequential, the historical behaviour); N ⇒
	// exactly N workers. Output is byte-identical regardless of the count.
	BuildWorkers *int `yaml:"build_workers" toml:"build_workers" json:"build_workers"`
	// HTTP3 also serves HTTP/3 (QUIC) alongside HTTPS/2 and advertises it via
	// Alt-Svc. Requires TLS (QUIC is always encrypted). HTTP/2 is already automatic
	// over TLS; this adds QUIC on the same UDP port (v1.8.1).
	HTTP3 bool `yaml:"http3" toml:"http3" json:"http3"`

	// Output Control
	// MinifyHTMLKeepComments names comment openings `minify_html` must not
	// delete, beyond the host directives kept by default (#263). A value may
	// name the directive ("email_off") or the whole opening ("<!--email_off").
	MinifyHTMLKeepComments []string `yaml:"minify_html_keep_comments" toml:"minify_html_keep_comments" json:"minify_html_keep_comments"`

	// Marketing is the site's social identity: the default og:image, the
	// og:site_name, verification tokens, icons and theme colour.
	//
	// It existed only as something `ssg migrate` recorded in metadata.json from
	// a WordPress crawl, so a site built from scratch had no way to declare a
	// default card image — and a documentation site, where no page has a hero
	// photograph and every page wants the project's card, is exactly that case
	// (#264). Values here win over a migration's, the same precedence
	// `.Site.Title` follows (#128).
	Marketing models.Marketing `yaml:"marketing" toml:"marketing" json:"marketing"`

	// SiteGraph writes site-graph.json: one model of the published site —
	// pages, sections, taxonomies, links, redirects, translations — for agents
	// and tools that would otherwise scan directories (GO-095). Opt-in, like
	// markdown_publish; the same model feeds routes.json and llms.txt either way.
	SiteGraph bool `yaml:"site_graph" toml:"site_graph" json:"site_graph"`

	SitemapOff bool `yaml:"sitemap_off" toml:"sitemap_off" json:"sitemap_off"`

	// Sitemaps declares sub-sitemaps, each choosing what goes in and where it is
	// written; sitemap.xml becomes the <sitemapindex> naming them. One file
	// holding everything answers neither of the questions a growing site asks:
	// above 50,000 URLs the protocol requires an index, and Search Console
	// reports indexing coverage per submitted sitemap, so "how much of the blog
	// is indexed" needs the blog in a file of its own.
	Sitemaps []models.SitemapSpec `yaml:"sitemaps" toml:"sitemaps" json:"sitemaps"`

	// SitemapMaxURLs caps one sitemap file; 0 means the protocol's 50,000. A set
	// over the cap is split into numbered files and indexed rather than written
	// as one file every crawler rejects.
	SitemapMaxURLs int `yaml:"sitemap_max_urls" toml:"sitemap_max_urls" json:"sitemap_max_urls"`
	// SitemapLastmodFormat is how <lastmod> is written, always in UTC: "date"
	// (default, YYYY-MM-DD) or "datetime" (RFC 3339, for sites that change
	// many times a day) (#509).
	SitemapLastmodFormat string `yaml:"sitemap_lastmod_format" toml:"sitemap_lastmod_format" json:"sitemap_lastmod_format"`
	RobotsOff            bool   `yaml:"robots_off" toml:"robots_off" json:"robots_off"`
	// RobotsRules replaces the default permissive robots.txt (User-agent: * /
	// Allow: /) with explicit per-crawler directives, so a site can spell out
	// its policy for AI and search crawlers — e.g. welcome GPTBot, OAI-SearchBot
	// and Googlebot while disallowing crawl-wasteful paths. The Sitemap line is
	// always appended. Empty ⇒ the historical allow-all default (GO-089).
	RobotsRules []RobotsRule `yaml:"robots_rules" toml:"robots_rules" json:"robots_rules"`
	// NotFoundOff suppresses the generated 404.html (#102). Without a 404.html,
	// Cloudflare Pages answers every unknown path with index.html and a 200, so
	// each dead URL reads to a crawler as a live copy of the home page.
	NotFoundOff bool `yaml:"not_found_off" toml:"not_found_off" json:"not_found_off"`
	PrettyHTML  bool `yaml:"pretty_html" toml:"pretty_html" json:"pretty_html"`
	// DateArchives generates /YYYY/, /YYYY/MM/ (and /YYYY/MM/DD/ for dated
	// permalinks) listings from the posts already loaded — the archives
	// WordPress publishes and links to from every byline (#146). Opt-in: a
	// site that never had these URLs should not grow them because it upgraded.
	DateArchives bool `yaml:"date_archives" toml:"date_archives" json:"date_archives"`
	// TypeArchives declares which content types get a listing at /<type>/ — the
	// archive WordPress renders from has_archive and links to from its own menu,
	// which is not a document anywhere and so cannot be exported (#165).
	//
	// Keyed by type slug: `realizacje: true` builds it, `reviews: false` refuses
	// it even when the export says the source had one. It cannot be inferred
	// from the content: on the site that reported this, one custom type serves an
	// archive and another 404s at its own section, so a folder of documents is
	// not evidence either way. Empty means nothing is built.
	TypeArchives map[string]bool `yaml:"type_archives" toml:"type_archives" json:"type_archives"`
	// SanitizeOutput removes invisible characters from generated HTML (#176):
	// zero-width spaces that split a word for Ctrl+F and for a screen reader,
	// bidi overrides that make text render in a different order than it is
	// stored, tag characters that carry text only a machine reads.
	//
	// "" and "on" remove them, "warn" only reports, "off" does neither. On by
	// default because the failure is invisible in every sense: nothing renders,
	// nothing warns, and the symptom — a search box that cannot find its own
	// words — is never traced back to the cause.
	SanitizeOutput string `yaml:"sanitize_output" toml:"sanitize_output" json:"sanitize_output"`
	// ImageMetadata decides what survives into a generated image derivative.
	// "strip" (the default) drops EXIF, IPTC and XMP — a photo straight from a
	// phone carries GPS coordinates and a serial number, and a migration copies
	// a whole media library across without anyone choosing to publish an
	// author's home address. "keep" is for a portfolio that shows camera
	// settings on purpose. Orientation and colour profile always survive:
	// dropping the first rotates photos, dropping the second shifts colour.
	ImageMetadata string `yaml:"image_metadata" toml:"image_metadata" json:"image_metadata"`

	PostURLFormat string `yaml:"post_url_format" toml:"post_url_format" json:"post_url_format"` // "date" (default) or "slug"
	PageFormat    string `yaml:"page_format" toml:"page_format" json:"page_format"`             // "directory" (default), "flat", or "both"
	RelativeLinks bool   `yaml:"relative_links" toml:"relative_links" json:"relative_links"`    // Convert absolute URLs to relative
	// BasePath is the path the site is served under, e.g. "/docs-site" for a
	// GitHub project page at https://user.github.io/docs-site/ (#306). Every
	// root-relative URL the build writes is prefixed with it, and check_links and
	// the preview server understand it. Empty takes the path of `domain`, so
	// `domain: user.github.io/docs-site` is enough; "/" forces the host's root.
	BasePath string `yaml:"base_path" toml:"base_path" json:"base_path"`
	// AutolinkListItems turns a list item whose whole text is a page title into
	// a link to that page. On unless set to false (#305).
	AutolinkListItems *bool `yaml:"autolink_list_items" toml:"autolink_list_items" json:"autolink_list_items"`
	// HostFiles writes _headers and _redirects, which Cloudflare Pages and
	// Netlify read and every other host serves as ordinary public files. On
	// unless set to false (#308).
	HostFiles  *bool `yaml:"host_files" toml:"host_files" json:"host_files"`
	MinifyAll  bool  `yaml:"minify_all" toml:"minify_all" json:"minify_all"`
	MinifyHTML bool  `yaml:"minify_html" toml:"minify_html" json:"minify_html"`
	MinifyCSS  bool  `yaml:"minify_css" toml:"minify_css" json:"minify_css"`
	MinifyJS   bool  `yaml:"minify_js" toml:"minify_js" json:"minify_js"`
	// MinifyKeepLegalComments keeps licence comments (/*! … */, @license,
	// @preserve) when minify_css/minify_js run. On unless set to false (#523).
	MinifyKeepLegalComments *bool `yaml:"minify_keep_legal_comments" toml:"minify_keep_legal_comments" json:"minify_keep_legal_comments"`
	// SourceMap emits v3 source maps (*.js.map / *.css.map) alongside minified
	// JS/CSS, embedding the original source; minification is line-preserving so
	// the mapping stays exact (GO-004 / BLOG-007). Requires the matching minify_*.
	SourceMap bool `yaml:"sourcemap" toml:"sourcemap" json:"sourcemap"`

	// Permalinks maps a content type ("post"/"page") to a URL pattern with tokens
	// :year :month :day :slug :category (e.g. "/:year/:month/:slug/"). Empty =
	// default date/slug behaviour, so this is not a breaking change (SEO-001).
	Permalinks map[string]string `yaml:"permalinks" toml:"permalinks" json:"permalinks"`

	// Timezone is the IANA zone (e.g. "Europe/Warsaw") used to render content
	// dates: :year/:month/:day permalink tokens and the Date/Modified template
	// context. Empty = no conversion (dates stay as parsed, i.e. UTC) — the
	// pre-feature behaviour, so this is not a breaking change (I18N-001).
	Timezone string `yaml:"timezone" toml:"timezone" json:"timezone"`
	// LanguageTimezones overrides Timezone per content language (PLAT-005 langs),
	// e.g. {en_US: "America/New_York", pl_PL: "Europe/Warsaw"} (I18N-001).
	LanguageTimezones map[string]string `yaml:"language_timezones" toml:"language_timezones" json:"language_timezones"`

	// LastmodFromGit derives sitemap <lastmod> from each source file's last git
	// commit date instead of frontmatter (SEO-004). Falls back gracefully outside
	// a git repository or for content without a source file (e.g. mddb).
	LastmodFromGit bool `yaml:"lastmod_from_git" toml:"lastmod_from_git" json:"lastmod_from_git"`

	// Fingerprint renames CSS/JS to name.<hash8>.ext, writes a manifest and
	// rewrites references in HTML and CSS for immutable caching (ASSET-001).
	Fingerprint bool `yaml:"fingerprint" toml:"fingerprint" json:"fingerprint"`

	// SCSS compiles *.scss in the output to *.css via the dart-sass CLI before
	// bundling/minify (ASSET-003). Optional system tool like cwebp: when absent
	// the step is skipped with a warning. SassBinary overrides PATH lookup.
	SCSS       bool   `yaml:"scss" toml:"scss" json:"scss"`
	SassBinary string `yaml:"sass_binary" toml:"sass_binary" json:"sass_binary"`

	// Shortcodes
	Shortcodes        []Shortcode `yaml:"shortcodes" toml:"shortcodes" json:"shortcodes"`
	ShortcodeBrackets bool        `yaml:"shortcode_brackets" toml:"shortcode_brackets" json:"shortcode_brackets"` // Also match [shortcode] syntax (default: false)

	// Variables defines custom variables available in all templates as {{.Vars.key}}
	// and exported as environment variables with SSG_ prefix (e.g. SSG_GTM).
	// Values starting with $ are resolved from the current environment (e.g. "$GTM_CODE").
	Variables map[string]interface{} `yaml:"variables" toml:"variables" json:"variables"`

	// PagesPath is the subdirectory name inside source for static pages (default: "pages")
	PagesPath string `yaml:"pages_path" toml:"pages_path" json:"pages_path"`
	// PostsPath is the subdirectory name inside source for blog posts (default: "posts")
	PostsPath string `yaml:"posts_path" toml:"posts_path" json:"posts_path"`

	// StaticDir is a project-level directory copied verbatim (all files and
	// subdirectories) into the output during generation (default: "static").
	StaticDir string `yaml:"static_dir" toml:"static_dir" json:"static_dir"`

	// RewriteMdLinks rewrites relative .md links in content to their final output
	// URLs. Default ON since 1.8.15 (a raw .md link otherwise 404s or serves
	// source); set rewrite_md_links: false to opt out. Pointer so unset ⇒ on.
	RewriteMdLinks *bool `yaml:"rewrite_md_links" toml:"rewrite_md_links" json:"rewrite_md_links"`
	// StripMdLinkText drops the ".md" from a link's visible text when that text
	// is exactly a filename (e.g. `[CONFIGURATION.md](CONFIGURATION.md)` renders
	// as "CONFIGURATION"). Only anchor text that is a bare filename is touched —
	// prose, inline code and code blocks are left alone, and source .md files
	// are not modified. Opt-in, at publish time (GO-075).
	StripMdLinkText bool `yaml:"strip_md_link_text" toml:"strip_md_link_text" json:"strip_md_link_text"`
	// MarkdownPublish emits a clean Markdown copy of every page next to its
	// index.html (index.md), links it from the page <head> as a
	// text/markdown alternate, and writes an llms.txt index at the site root.
	// SSG is Markdown-native, so the published copy is the authored source, not
	// an HTML round-trip — ideal for language models and agents that consume
	// documentation. Opt-in (GO-085).
	MarkdownPublish bool `yaml:"markdown_publish" toml:"markdown_publish" json:"markdown_publish"`
	// LLMsTxt sets the title, summary, free-Markdown details and section names
	// at the top of llms.txt (needs markdown_publish). Empty fields default to
	// the site title and description (#498).
	LLMsTxt models.LLMsTxt `yaml:"llms_txt" toml:"llms_txt" json:"llms_txt"`
	// CleanSpecialChars normalises the "smart" Unicode that AI tools routinely
	// emit — curly quotes, en/em dashes, ellipsis, non-breaking and zero-width
	// spaces — into their plain ASCII equivalents across all rendered content
	// (HTML, published Markdown, feeds, search). Opt-in and off by default: many
	// themes use this typography deliberately, so it is enabled per project
	// where the content is known to carry AI artefacts (GO-086).
	CleanSpecialChars bool `yaml:"clean_special_chars" toml:"clean_special_chars" json:"clean_special_chars"`
	// OutputEncoding selects the character encoding of the rendered text output
	// (HTML pages, published Markdown, llms.txt): "utf-8" (default), "utf-16le"
	// or "utf-16be". UTF-16 output carries a byte-order mark and the HTML meta
	// charset is set to match. Sitemaps, feeds and JSON stay UTF-8 — their
	// formats standardise on it or carry their own encoding declaration (GO-087).
	OutputEncoding string `yaml:"output_encoding" toml:"output_encoding" json:"output_encoding"`
	// OutputEncodingSections overrides OutputEncoding per content section, keyed
	// by the page's directory relative to the source (the same longest-prefix
	// rule as schema_defaults; "home" is the site root). A section not listed
	// falls back to the global OutputEncoding. All encodings are Unicode, so
	// Chinese/Japanese/Korean and every other script round-trip losslessly in
	// both UTF-8 and UTF-16 (GO-087).
	OutputEncodingSections map[string]string `yaml:"output_encoding_sections" toml:"output_encoding_sections" json:"output_encoding_sections"`
	// HomePagesLimit / HomePostsLimit cap how many documentation and post cards
	// the home page lists before a "see all" link (0 = the theme default of 6,
	// negative = no limit). Themes read these from the index context (GO-088).
	HomePagesLimit int `yaml:"home_pages_limit" toml:"home_pages_limit" json:"home_pages_limit"`
	HomePostsLimit int `yaml:"home_posts_limit" toml:"home_posts_limit" json:"home_posts_limit"`

	// PreserveSlugCase keeps original casing in slugs/URLs derived from filenames.
	// Default (false): slugs are lowercased (e.g. "API.md" → slug "api" → /api/).
	// When true: original case is preserved (e.g. "API.md" → slug "API" → /API/).
	PreserveSlugCase bool `yaml:"preserve_slug_case" toml:"preserve_slug_case" json:"preserve_slug_case"`
	// SlugTransliterate folds Latin letters with diacritics to ASCII in the
	// slugs ssg makes from labels — terms, series, authors, record pages
	// (#426): "Straße" → "strasse" instead of "stra-e". Off by default, so
	// existing URLs stay; when on, each moved URL gets a 301 from the old one.
	SlugTransliterate bool `yaml:"slug_transliterate" toml:"slug_transliterate" json:"slug_transliterate"`

	// Image Processing
	WebP            bool `yaml:"webp" toml:"webp" json:"webp"`
	WebPQuality     int  `yaml:"webp_quality" toml:"webp_quality" json:"webp_quality"`
	ReconvertImages bool `yaml:"reconvert_images" toml:"reconvert_images" json:"reconvert_images"` // Force reconvert even if WebP exists
	// WebPKeepOriginal emits .webp files next to the originals instead of
	// replacing them, so themes with hardcoded .png/.jpg references keep
	// working (GO-052). Default false = historical replace-in-place.
	WebPKeepOriginal bool `yaml:"webp_keep_original" toml:"webp_keep_original" json:"webp_keep_original"`

	// ImageSizes lists responsive width presets (px). For each image the WebP
	// pipeline emits a variant per width (no upscaling) and rewrites <img> with
	// srcset/sizes (ASSET-004). Empty = single-size behaviour (unchanged).
	ImageSizes []int `yaml:"image_sizes" toml:"image_sizes" json:"image_sizes"`
	// ImageFormats lists the formats a site wants its images published in, in
	// preference order — `[avif, webp]` offers AVIF first and falls back to
	// WebP, with the original always the last resort (#178).
	//
	// AVIF was reachable only from a template helper, per call, which meant a
	// site could not simply ask for it and a hosted builder exposing ssg's
	// settings had no key to write. Empty keeps the historical behaviour:
	// `webp: true` alone means WebP.
	//
	// A format whose encoder is not installed is skipped with one warning and
	// the build carries on — the optional-binary rule the AVIF helper already
	// follows. A site is never broken by a tool the machine does not have.
	ImageFormats []string `yaml:"image_formats" toml:"image_formats" json:"image_formats"`
	// AVIFQuality is avifenc's -q (0..100), default 45. Lower than the WebP
	// default on purpose: AVIF holds detail at settings where WebP softens.
	AVIFQuality int `yaml:"avif_quality" toml:"avif_quality" json:"avif_quality"`
	// ImageSizesAttr is the value of the generated sizes attribute (default "100vw").
	ImageSizesAttr string `yaml:"image_sizes_attr" toml:"image_sizes_attr" json:"image_sizes_attr"`
	// ImagesGC prunes image-cache entries not referenced by the current build
	// after generation; ImagesGCDry only reports what would be removed (GO-057).
	ImagesGC    bool `yaml:"images_gc" toml:"images_gc" json:"images_gc"`
	ImagesGCDry bool `yaml:"images_gc_dry" toml:"images_gc_dry" json:"images_gc_dry"`

	// Math enables opt-in math rendering: math delimiters ($$…$$) are detected
	// and KaTeX assets are injected only on pages that use them (AX-004).
	Math bool `yaml:"math" toml:"math" json:"math"`

	// MathSrc is the base URL or site path of a KaTeX dist/ directory, e.g.
	// "/js/katex/": the stylesheet and both scripts are read from under it, and
	// the stylesheet finds its fonts/ directory next to itself. Empty keeps the
	// CDN default (#496).
	MathSrc string `yaml:"math_src" toml:"math_src" json:"math_src"`

	// Paginate sets posts-per-page for the index listing; 0 disables pagination
	// (default), preserving the single-page index (BLOG-003).
	Paginate int `yaml:"paginate" toml:"paginate" json:"paginate"`

	// Languages / DefaultLanguage enable language-aware output trees with hreflang
	// alternates (PLAT-005). Empty = single-language build (unchanged).
	Languages       []string `yaml:"languages" toml:"languages" json:"languages"`
	DefaultLanguage string   `yaml:"default_language" toml:"default_language" json:"default_language"`
	// LanguageConfigs is populated when the expanded languages format is used.
	// It is excluded from decoding because both formats intentionally share the
	// public `languages` key.
	LanguageConfigs []ssgi18n.LanguageConfig `yaml:"-" toml:"-" json:"-"`
	I18n            ssgi18n.Config           `yaml:"i18n" toml:"i18n" json:"i18n"`
	// LanguageSections assigns a language to a whole content section, keyed by
	// the page's directory relative to the source — the same longest-prefix rule
	// as output_encoding_sections and schema_defaults, with "home" for the site
	// root. A page's own `lang:` still wins; a section not listed falls back to
	// DefaultLanguage (#182).
	//
	// This is the shape a migrated bilingual site arrives in. WordPress kept its
	// languages in /de/ and /fr/ and said so nowhere a page carried — the
	// language was a plugin's property of the section, not a field on the post —
	// so the export produces hundreds of documents with no lang at all. Writing
	// it into every file makes the next migration overwrite it, and a migration
	// is not a one-off: it is run again whenever the source changes.
	//
	//	language_sections:
	//	  de: de
	//	  fr/blog: fr
	//	  home: en
	LanguageSections map[string]string `yaml:"language_sections" toml:"language_sections" json:"language_sections"`

	// Taxonomies declares custom dynamic taxonomies and/or overrides the built-in
	// category/tag/series definitions (taxonomies-feature.md).
	Taxonomies map[string]taxonomy.DefinitionConfig `yaml:"taxonomies" toml:"taxonomies" json:"taxonomies"`

	// ExternalSources configures the unified external data system
	// (ssg-external-sources-implementation-plan.md).
	ExternalSources externalsource.Config `yaml:"external_sources" toml:"external_sources" json:"external_sources"`

	// Built-in server access control (config-only; SSO/LDAP deferred):
	// server_auth "basic"|"jwt", basic users as "login:$PASS_ENV", HS256 JWT
	// secret from the environment, IP allow/block lists (IPs or CIDRs) and a
	// per-IP token-bucket rate limiter.
	ServerAuth  string   `yaml:"server_auth" toml:"server_auth" json:"server_auth"`
	ServerUsers []string `yaml:"server_users" toml:"server_users" json:"server_users"`
	JWTSecret   string   `yaml:"jwt_secret" toml:"jwt_secret" json:"jwt_secret"`
	IPAllowlist []string `yaml:"ip_allowlist" toml:"ip_allowlist" json:"ip_allowlist"`
	IPBlocklist []string `yaml:"ip_blocklist" toml:"ip_blocklist" json:"ip_blocklist"`
	RateLimit   float64  `yaml:"rate_limit" toml:"rate_limit" json:"rate_limit"`
	RateBurst   int      `yaml:"rate_burst" toml:"rate_burst" json:"rate_burst"`

	// Hooks are exec commands run at build lifecycle phases: pre_build, post_build,
	// post_page. Trusted local config only; never sourced from content (PLAT-001).
	Hooks map[string][]string `yaml:"hooks" toml:"hooks" json:"hooks"`

	// Feed generates Atom feeds (feed.xml at root + per category/tag) (BLOG-002).
	Feed            bool `yaml:"feed" toml:"feed" json:"feed"`
	FeedItems       int  `yaml:"feed_items" toml:"feed_items" json:"feed_items"`                      // item cap (default 20)
	FeedFullContent bool `yaml:"feed_full_content" toml:"feed_full_content" json:"feed_full_content"` // true=full content, false=summary

	// Feeds declares extra syndication feeds beyond the built-in ones, each with
	// its own selection (source folder, categories, tags), path and format —
	// atom, rss or json. `feed: true` keeps emitting exactly what it emits today
	// (#86).
	Feeds []models.FeedSpec `yaml:"feeds" toml:"feeds" json:"feeds"`

	// FeedAutodiscovery injects a <link rel="alternate"> for every published feed
	// into every page. Default true — set false to place them yourself, when the
	// theme wants control over their order, titles, or which feeds are advertised
	// at all. A theme that emits its own feed link already suppresses injection;
	// this is the explicit form of that (#86).
	FeedAutodiscovery *bool `yaml:"feed_autodiscovery" toml:"feed_autodiscovery" json:"feed_autodiscovery"`

	// Attribution keeps the "Built with ssg" notice and the generator meta tag
	// in every page (nil/true). Turning it off is allowed under a commercial
	// license only; see docs/LICENSING.md (1.9.0).
	Attribution *bool `yaml:"attribution" toml:"attribution" json:"attribution"`

	// Syntax highlighting via Chroma (AX-001).
	Highlight      bool   `yaml:"highlight" toml:"highlight" json:"highlight"`
	HighlightStyle string `yaml:"highlight_style" toml:"highlight_style" json:"highlight_style"` // Chroma style (default "github")
	// HighlightLineNumbers prefixes every highlighted code block with line
	// numbers (Chroma WithLineNumbers). Requires highlight: true (GO-074).
	HighlightLineNumbers bool `yaml:"highlight_line_numbers" toml:"highlight_line_numbers" json:"highlight_line_numbers"`

	// Mermaid renders ```mermaid fenced blocks as diagrams: the fence becomes a
	// <pre class="mermaid"> container and the mermaid.js runtime is injected only
	// on pages that use one (mirrors the KaTeX math opt-in). Off by default so a
	// mermaid fence stays a plain code block unless asked (GO-073).
	Mermaid bool `yaml:"mermaid" toml:"mermaid" json:"mermaid"`

	// MermaidTheme selects the mermaid built-in theme passed to initialize():
	// "default" (light), "neutral", "dark", "forest" or "base". Empty means
	// mermaid's own default. Use "default"/"neutral" when the site chrome is dark
	// so diagrams stay legible (GO-079).
	MermaidTheme string `yaml:"mermaid_theme" toml:"mermaid_theme" json:"mermaid_theme"`

	// MermaidBackground paints a solid background behind each diagram — any CSS
	// colour ("#fff", "white", "hsl(0 0% 100%)"). Diagrams are transparent by
	// default, so on a dark page they are hard to read; this boxes each one on a
	// readable panel (padding + rounded corners) regardless of the theme (GO-079).
	MermaidBackground string `yaml:"mermaid_background" toml:"mermaid_background" json:"mermaid_background"`

	// MermaidSrc is the URL or site path the mermaid ES module is imported from
	// instead of the built-in CDN address, e.g. "/js/mermaid/mermaid.esm.min.mjs".
	// The module imports its chunk files by relative path, so the whole mermaid
	// dist/ directory must sit next to it. Empty keeps the CDN default (#496).
	MermaidSrc string `yaml:"mermaid_src" toml:"mermaid_src" json:"mermaid_src"`

	// Table of contents (AX-002): .TOC context + [toc] shortcode.
	TOC      bool `yaml:"toc" toml:"toc" json:"toc"`
	TOCDepth int  `yaml:"toc_depth" toml:"toc_depth" json:"toc_depth"` // max heading level (default 3)

	// SEO opts in to the generator-level SEO partial (OpenGraph/Twitter/JSON-LD)
	// injected into pages that lack their own OpenGraph tags (SEO-003). Off by default
	// so ssg never rewrites your rendered <head> unless you ask (v1.8.2). The legacy
	// `seo_off` key / `--seo-off` flag still force SEO off, with a deprecation
	// warning at load time (GO-059).
	SEO bool `yaml:"seo" toml:"seo" json:"seo"`

	// Analytics renders the tracking snippets recorded in metadata.json's
	// `analytics` block (GTM, GA4 — written by a migration's crawl). Default
	// false and deliberately separate from `seo`: running third-party
	// JavaScript on every page is the site owner's decision, not a side effect
	// of migrating content. The ids stay readable at .Site.Analytics either way.
	Analytics bool `yaml:"analytics" toml:"analytics" json:"analytics"`

	// AnalyticsIDs are the tracking ids the site itself declares, keyed by
	// vendor — `gtm: GTM-XXXXXXX`, `ga4: G-XXXXXXX`. Until now the only source
	// of an id was a migration's crawl, so a site written by hand had no way
	// to run a tag manager at all except by editing a theme (FE-001).
	//
	// Declaring one is the consent `analytics: true` asks for, so an id here
	// renders without also setting that flag; ids from a migration still need
	// it, because nobody chose those.
	AnalyticsIDs map[string]string `yaml:"analytics_ids" toml:"analytics_ids" json:"analytics_ids"`
	SEOOff       bool              `yaml:"seo_off" toml:"seo_off" json:"seo_off"` // deprecated: use seo: false

	// CheckLinks validates internal links after build: "" (off), "warn", or "strict"
	// (non-zero exit on a dead internal link) (SEO-005).
	CheckLinks string `yaml:"check_links" toml:"check_links" json:"check_links"`

	// CheckLinksIgnore lists site paths the link check skips: an exact path
	// ("/core/nav.js") or a prefix ending in "/" ("/core/"). For references
	// that are optional by design — a worker panel that loads the core
	// worker's files when core is deployed and works without them.
	CheckLinksIgnore []string `yaml:"check_links_ignore" toml:"check_links_ignore" json:"check_links_ignore"`

	// CheckImages validates image alt attributes after build: "" (off), "warn",
	// "strict", or "strict-decorative". Only an image with NO alt attribute is a
	// finding — `alt=""` is the correct treatment for a decorative image and stays
	// silent unless "strict-decorative" asks for it. Nothing is ever generated:
	// an invented description is worse than none (#75).
	CheckImages string `yaml:"check_images" toml:"check_images" json:"check_images"`

	// CheckMarkup reports source Markdown whose markup is indented four columns
	// or more, which CommonMark renders as a literal code block: "warn"
	// (default), "strict", or "" / "off" to disable. It is the one check that is
	// ON by default — a page-builder export ships `</div>` as visible text on
	// every page and the build otherwise says nothing (#127). `ssg repair --fix`
	// is the fix.
	CheckMarkup string `yaml:"check_markup" toml:"check_markup" json:"check_markup"`

	// CheckMeta validates rendered page metadata after build: "" (off), "warn" or
	// "strict". An indexable page must have a non-empty <title> and meta
	// description; noindex pages are skipped. Catches the silent whole-site
	// failure where a template interpolates a field that is always empty (#76).
	CheckMeta string `yaml:"check_meta" toml:"check_meta" json:"check_meta"`

	// CheckSchema validates the JSON-LD a page emits: "" (off), "warn" or
	// "strict" (#111). Search engines reject structured data missing required
	// properties and say nothing the author can see, so the build succeeds, the
	// page ships and the rich result simply never appears.
	CheckSchema string `yaml:"check_schema" toml:"check_schema" json:"check_schema"`
	// CheckSchemaRecommended adds the properties a rich result shows but does
	// not require (a Recipe's yield, time, nutrition) to check_schema's report.
	// Always advisory: they never fail a strict build.
	CheckSchemaRecommended bool `yaml:"check_schema_recommended" toml:"check_schema_recommended" json:"check_schema_recommended"`
	// CheckACP validates the rows of every `format: acp` feed: "" (off),
	// "warn" or "strict" (GO-162). A row OpenAI would reject, a price with no
	// currency, an availability no page states, a duplicate offer_id, a URL
	// that does not resolve, a checkout without its policy URLs.
	CheckACP string `yaml:"check_acp" toml:"check_acp" json:"check_acp"`
	// CheckUCP validates the UCP attributes of every `format: google-merchant`
	// feed with a `ucp:` key: "" (off), "warn" or "strict" (GO-166). A row
	// left out, a restricted product asked into checkout, a consumer notice
	// Google would refuse, variants without variant_option.
	CheckUCP string `yaml:"check_ucp" toml:"check_ucp" json:"check_ucp"`
	// CheckConsent reports every script, iframe and tracking pixel the built
	// HTML loads from another origin without `data-consent-category`: "" (off),
	// "warn" or "strict". Markup only; it cannot see run-time behaviour.
	CheckConsent string `yaml:"check_consent" toml:"check_consent" json:"check_consent"`
	// CheckConsentAllow lists hostnames check_consent does not report: an exact
	// name or `*.example.com` for any subdomain.
	CheckConsentAllow []string `yaml:"check_consent_allow" toml:"check_consent_allow" json:"check_consent_allow"`
	// RecipeHeadings adds headings a Recipe's ingredients and method are read
	// from when its schema: has neither: {ingredients: [...], instructions: [...]}.
	RecipeHeadings map[string][]string `yaml:"recipe_headings" toml:"recipe_headings" json:"recipe_headings"`

	// SitemapPruneCanonical also drops pages whose rendered canonical points at a
	// different URL from sitemap.xml. Off by default: a canonical that disagrees
	// with the permalink is usually a theme bug rather than a deliberate
	// exclusion, and removing real pages from the sitemap over one would be worse
	// than the contradiction it fixes. noindex pages are pruned either way (#78).
	SitemapPruneCanonical bool `yaml:"sitemap_prune_canonical" toml:"sitemap_prune_canonical" json:"sitemap_prune_canonical"`

	// StaticSources are extra verbatim passthrough roots, mirroring
	// content_sources: a site may publish files that already live elsewhere in the
	// repository and are not copies — a specification read by the validator, tests
	// and CI at the repo root that must also stay reachable at stable public URLs.
	// One static_dir forces either a duplicate that drifts or a staging script
	// (#84). Copied after static_dir; a later entry wins on a collision.
	StaticSources []models.StaticSource `yaml:"static_sources" toml:"static_sources" json:"static_sources"`

	// ContentExclude lists glob patterns for Markdown files under content_dir that
	// must NOT be loaded as pages — data files, samples documenting another tool's
	// front-matter format, anything that is not content. Matched before parsing,
	// so a file whose front matter cannot be unmarshalled as a page is skipped
	// cleanly instead of warning and being silently dropped (#74).
	ContentExclude []string `yaml:"content_exclude" toml:"content_exclude" json:"content_exclude"`

	// CheckOrphans reports published, indexable pages that nothing links to:
	// "" (off), "warn" or "strict". Only <a href> counts as a link — every page
	// links to itself via <link rel="canonical">, so counting all refs would make
	// nothing an orphan; self-links and noindex pages are ignored too (#77).
	CheckOrphans string `yaml:"check_orphans" toml:"check_orphans" json:"check_orphans"`

	// CheckRedirects reports internal links the HOST would redirect rather than
	// serve: "" (off), "warn" or "strict". Nothing is broken — which is why
	// check_links passes them — but each costs a visitor a round trip and a
	// crawler a hop, and one such link in shared chrome multiplies across every
	// page. Requires pretty_urls to know what the host does (#87).
	CheckRedirects string `yaml:"check_redirects" toml:"check_redirects" json:"check_redirects"`
	// CheckAPI reports documentation problems in api_docs packages: exports
	// without a description, @param tags that do not match the signature,
	// unresolved links (GO-110). "" (off), "warn" or "strict".
	CheckAPI string `yaml:"check_api" toml:"check_api" json:"check_api"`

	// PrettyURLs describes how the host serves URLs: it strips a ".html"
	// extension and appends a trailing slash to a directory, answering the
	// un-normalised form with a redirect. Most static hosts do this; a plain
	// object store does not, and there the extensionless form is a genuine 404.
	//
	// It makes link checking match reality in both directions: check_links stops
	// reporting "/docs/intro" as broken when the host serves it, and
	// check_redirects can report "/docs/intro.html" as a link that only resolves
	// through a redirect (#87).
	//
	// It also decides what a page says about itself — canonical, og:url, JSON-LD
	// and the sitemap — so those name the URL the host answers rather than one
	// it redirects (#103). Modes: `off`, `strip` (drop .html, no trailing slash
	// — Cloudflare Pages) and `strip-slash` (drop .html, add the slash).
	// Accepts the historical booleans as well as the named modes: `true` is
	// `strip-slash` and `false` is `off`, so an existing config is unchanged.
	PrettyURLs models.PrettyURLMode `yaml:"pretty_urls" toml:"pretty_urls" json:"pretty_urls"`

	// MetaLimits tunes the advisory length ranges --check-meta reports on. What
	// counts as a good title or description depends on the site and on which
	// search engines matter, so the built-in numbers are a starting point, not a
	// rule (#76).
	MetaLimits models.MetaLimits `yaml:"meta_limits" toml:"meta_limits" json:"meta_limits"`

	// Bundles concatenate groups of CSS/JS into one artifact before minify/fingerprint
	// (ASSET-002): {"app.css": ["reset.css","theme.css"]}.
	Bundles map[string][]string `yaml:"bundles" toml:"bundles" json:"bundles"`

	// Outputs lists per-page output formats; "html" is always emitted (PLAT-003).
	//
	// It accepts two shapes (GO-092). The flat list it has always taken —
	// `outputs: [html, json]` — applies to every content type. A mapping —
	// `outputs: {page: [html, json], post: [html, markdown]}` — applies per
	// type. OutputsPerType holds the second form; both decode through
	// OutputsSpec so an existing config means exactly what it did.
	Outputs        []string            `yaml:"-" toml:"-" json:"-"`
	OutputsPerType map[string][]string `yaml:"-" toml:"-" json:"-"`
	OutputsSpec    OutputsSpec         `yaml:"outputs" toml:"outputs" json:"outputs"`

	// OutputsCustom are output formats this site defines with a template of
	// its own — which is how a site publishes XML without the generator
	// guessing at a schema (GO-092).
	OutputsCustom []CustomOutput `yaml:"outputs_custom" toml:"outputs_custom" json:"outputs_custom"`

	// Incremental narrows a build to what a change can have affected, using
	// the dependency graph the previous build recorded (GO-094). On by default
	// in --watch, where it is the difference between a keystroke and a pause;
	// a build that cannot be narrowed silently runs whole.
	Incremental bool `yaml:"incremental" toml:"incremental" json:"incremental"`

	// MarkdownCache keeps converted Markdown between builds (#270).
	//
	// **Off by default, deliberately.** It costs disk equal to the size of the
	// content and buys 3% on a developer's machine, because converting Markdown
	// is parallel and reading a cache is not. It is worth turning on in one
	// place: a CI runner with two cores and a cache carried between runs, where
	// it is worth about 9%.
	//
	// A build with render hooks never uses it whatever this says — a hook can
	// read the whole site, and a conversion that does is not a function of its
	// own input any more.
	MarkdownCache *bool `yaml:"markdown_cache" toml:"markdown_cache" json:"markdown_cache"`

	// SearchIndex writes search-index.json (title/url/tags/excerpt/text) for a
	// client-side search widget (PLAT-004).
	SearchIndex bool `yaml:"search_index" toml:"search_index" json:"search_index"`

	// WebMCP makes the built site declare tools to an agent running in the
	// visitor's browser via navigator.modelContext (#224): search, list by tag,
	// fetch a document, navigate. It answers from search-index.json, so turning
	// it on turns SearchIndex on too. Off by default — the API is a W3C
	// Community Group Draft, and the script does nothing where it is absent.
	WebMCP bool `yaml:"webmcp" toml:"webmcp" json:"webmcp"`

	// ContentSchemas declares per-type frontmatter contracts (#62): required
	// fields and per-field type/format/enum rules, validated after content load
	// so missing/malformed frontmatter is caught at build instead of shipping a
	// broken page. Keyed by content type ("post", "page", …).
	ContentSchemas map[string]models.ContentSchema `yaml:"content_schemas" toml:"content_schemas" json:"content_schemas"`

	// Strict escalates soft build problems into hard failures (#62): content-schema
	// violations, and link checking when check_links is set are treated as errors.
	Strict bool `yaml:"strict" toml:"strict" json:"strict"`

	// RouteManifest writes routes.json — a machine-readable list of every generated
	// route and its metadata — for external tooling and typed clients (#62).
	RouteManifest bool `yaml:"route_manifest" toml:"route_manifest" json:"route_manifest"`
	// BuildReport writes a JSON report of the build — version, duration,
	// pages and files written, content by type — to this file in the output
	// directory once the last page is out (#338). Empty means none.
	BuildReport string `yaml:"build_report" toml:"build_report" json:"build_report"`

	// Profile reports where the build's time went (GO-097): "text" prints the
	// phases, counters and slowest pages after the build; "json" additionally
	// writes build-profile.json beside the project, for CI to archive and
	// compare between commits. Empty is off.
	Profile string `yaml:"profile" toml:"profile" json:"profile"`

	// ProfilePprof writes cpu.prof and heap.prof into the named directory, for
	// `go tool pprof`. A maintainer's tool: --profile answers where the time
	// goes, this answers why.
	ProfilePprof string `yaml:"profile_pprof" toml:"profile_pprof" json:"profile_pprof"`

	// Edit turns the preview server into an editor (GO-102): a marked region
	// on a page opens a form for that document's frontmatter, and a save is
	// written, validated, rebuilt and committed to a branch of its own. Needs
	// --http and --watch; refuses to start off loopback without a token. Never
	// a config key on purpose — it belongs to a session at a keyboard, not to
	// a project that might be built by CI.
	Edit bool `yaml:"-" toml:"-" json:"-"`

	// DataDir is the directory of data files (*.yaml|*.yml|*.json) loaded into
	// the .Data.* template namespace (default "data", PLAT-002).
	DataDir string `yaml:"data_dir" toml:"data_dir" json:"data_dir"`

	// Deployment
	Zip   bool `yaml:"zip" toml:"zip" json:"zip"`
	TarGz bool `yaml:"targz" toml:"targz" json:"targz"` // create <domain>.tar.gz (v1.8.1)
	TarXz bool `yaml:"tarxz" toml:"tarxz" json:"tarxz"` // create <domain>.tar.xz (v1.8.1)

	// Native deployment (v1.8.1). Deploy names the provider; empty = no deploy.
	// Supported: cloudflare, github-pages, netlify, vercel, ftp, sftp. All secrets
	// (API tokens, passwords, SSH keys) come from the environment — never the config
	// file. DeployProject = Pages/site/project name; DeployBranch = target branch
	// (cloudflare/github-pages); DeployTarget = ftp/sftp URL or git remote.
	Deploy        string `yaml:"deploy" toml:"deploy" json:"deploy"`
	DeployProject string `yaml:"deploy_project" toml:"deploy_project" json:"deploy_project"`
	DeployBranch  string `yaml:"deploy_branch" toml:"deploy_branch" json:"deploy_branch"`
	DeployTarget  string `yaml:"deploy_target" toml:"deploy_target" json:"deploy_target"`

	// SanitizeHTML runs rendered content through an HTML sanitizer (bluemonday
	// UGCPolicy) before it reaches the template, neutralising stored XSS from an
	// untrusted mddb source (FE-005 / SEC-003). Default off (trusted local content).
	SanitizeHTML bool `yaml:"sanitize_html" toml:"sanitize_html" json:"sanitize_html"`

	// ContentSources lists extra local Markdown roots merged into the site
	// alongside — or instead of — the primary `source` tree, so content that
	// already lives elsewhere (a docs/ folder, notes beside the code) needs no
	// copy. Empty by default, which keeps single-source builds unchanged.
	ContentSources []ContentSource `yaml:"content_sources" toml:"content_sources" json:"content_sources"`

	// LinkRewrites maps an href prefix in content to its replacement, so links
	// to repository files that the site never publishes (../examples/, a sample
	// config) can point at the repository instead of 404ing. Longest matching
	// prefix wins; empty by default (LINK-002).
	LinkRewrites map[string]string `yaml:"link_rewrites" toml:"link_rewrites" json:"link_rewrites"`

	// AutoExcerpt derives a missing excerpt from the opening paragraph of the
	// FlatPosts loads Markdown sitting directly in `posts/` as posts. Off by
	// default, because those files have always been skipped: a site with a
	// published one it never saw rendered would gain a page nobody asked to
	// publish on its next build. With it off the build names them rather than
	// counting to zero, which is what made this cost an hour to find (#211).
	FlatPosts bool `yaml:"flat_posts" toml:"flat_posts" json:"flat_posts"`
	// content, so listings, feeds and meta descriptions are not blank for
	// documents written without a "## Excerpt" section. Off by default,
	// because it changes those texts on an existing site (GO-057).
	AutoExcerpt bool `yaml:"auto_excerpt" toml:"auto_excerpt" json:"auto_excerpt"`

	// ComponentsDir is where typed content components live (GO-093): a
	// directory per component, each with a props schema, a template and
	// optional assets. Default "components"; absent means the site has none.
	ComponentsDir string `yaml:"components_dir" toml:"components_dir" json:"components_dir"`

	// RenderHooks maps a Markdown node kind to the template that renders it
	// (GO-099): image, link, heading, code, table, blockquote. Absent leaves
	// goldmark's own markup untouched — which is what every existing site
	// gets.
	RenderHooks map[string]string `yaml:"render_hooks" toml:"render_hooks" json:"render_hooks"`

	// Versions decides what a chain of document versions means for search
	// engines (GO-096): whether superseded versions are noindexed, and whether
	// they belong in the sitemap.
	Versions VersionsConfig `yaml:"versions" toml:"versions" json:"versions"`

	// ShortcodeErrors decides what a shortcode whose template fails to render
	// leaves in the page: "" / "drop" (default, historical behaviour — a warning
	// and nothing in the page), "keep" (its raw source, so the gap is visible in
	// the output) or "strict" (keep, and fail the build). Issue #37.
	ShortcodeErrors string `yaml:"shortcode_errors" toml:"shortcode_errors" json:"shortcode_errors"`

	// Headers overrides or extends the generated Cloudflare Pages _headers file
	// per path pattern (e.g. "/*", "/api/*"): a pattern matching a default
	// block is merged into it header by header (names compare case-insensitively,
	// a configured value wins), a null or "" value omits that header, a block left
	// empty is not written, and unknown patterns are appended (#502).
	// HeadersDefaultsOff drops the built-in security/cache blocks entirely.
	// Empty = the historical hardcoded output (GO-064).
	Headers            map[string]map[string]string `yaml:"headers" toml:"headers" json:"headers"`
	HeadersDefaultsOff bool                         `yaml:"headers_defaults_off" toml:"headers_defaults_off" json:"headers_defaults_off"`

	// Redirects declares real _redirects rules for Cloudflare Pages / Netlify:
	// exact paths, /old/* splats with :splat, and status 301/302/307/308/410.
	// Frontmatter aliases: are added as 301s automatically; exact chains
	// A→B→C are flattened to A→C at build time. AliasStubs (default true) also
	// writes the meta-refresh stub pages as a fallback for non-CF hosts; set it
	// false to keep only the _redirects entries (GO-063).
	Redirects  []RedirectRule `yaml:"redirects" toml:"redirects" json:"redirects"`
	AliasStubs *bool          `yaml:"alias_stubs" toml:"alias_stubs" json:"alias_stubs"`

	// Schema declares site-wide JSON-LD defaults merged into every page's
	// generated structured data (e.g. a publisher/Organization block). Per-page
	// frontmatter schema: overrides it, which overrides the derived data (#61).
	Schema map[string]interface{} `yaml:"schema" toml:"schema" json:"schema"`

	// SchemaDefaults supplies structured-data defaults per content section, so a
	// section can carry an @type without every file repeating it (#110).
	//
	// Site-wide `schema:` cannot hold @type — it would apply to everything, and
	// setting SoftwareApplication for the home page would stop every post being a
	// BlogPosting. That left @type to be written into each file: a hundred
	// recipes meant a hundred copies and a hundred chances to mistype one.
	//
	// Keys match the page's content-relative directory by prefix, longest match
	// first — the same rule as link_rewrites — plus the reserved key "home" for
	// the site root. Precedence runs: schema < derived < schema_defaults < page
	// frontmatter. Section defaults sit above the derived data deliberately:
	// overriding the derived @type is the whole point, and a page's own schema
	// still wins over its section.
	SchemaDefaults map[string]map[string]interface{} `yaml:"schema_defaults" toml:"schema_defaults" json:"schema_defaults"`

	// Worker wires a single Cloudflare Pages Functions directory (or a prebuilt
	// _worker.js) into the build output and generates _routes.json, so
	// transactional endpoints (Stripe, forms, dynamic pricing) live beside the
	// static site (GO-065). Empty = static-only build (unchanged).
	Worker WorkerConfig `yaml:"worker" toml:"worker" json:"worker"`

	// Workers is the plural form: several independent worker definitions, each
	// with its own config, routes and source. Use it when a project needs more
	// than one (e.g. a cookie-consent worker and a comments worker). When set it
	// supersedes the singular `worker:`; see ResolvedWorkers (GO-076).
	Workers []WorkerConfig `yaml:"workers" toml:"workers" json:"workers"`
	// Modules declares modules the build cannot see — a standalone Worker
	// deployed on its own — for the module registry the core worker reads
	// (GO-144). See modules.go.
	Modules []ModuleConfig `yaml:"modules" toml:"modules" json:"modules"`
	// CheckModules reports problems with module manifests and `modules:`
	// entries: "" (warn, the default), "off", "warn" or "strict". Findings
	// only exist on a site with a core worker or a `modules:` list.
	CheckModules string `yaml:"check_modules" toml:"check_modules" json:"check_modules"`
	// AdminTheme is the admin panels' look (GO-152, admin_theme.go); nil
	// when the section is absent. CheckAdminTheme reports a logo or font
	// file missing from the output, token overrides that fail contrast, and
	// an admin_theme without a core worker: "" (warn), "off", "warn",
	// "strict".
	AdminTheme      *AdminThemeConfig `yaml:"admin_theme" toml:"admin_theme" json:"admin_theme"`
	CheckAdminTheme string            `yaml:"check_admin_theme" toml:"check_admin_theme" json:"check_admin_theme"`
	// CheckTemplates is what a page or post that fails to render does to the
	// build (#487): "" (warn, the default), "off" (silent; the broken page is
	// still not written) or "strict" (the build fails, listing every failed page).
	CheckTemplates string `yaml:"check_templates" toml:"check_templates" json:"check_templates"`

	// AI wires build-time AI queries used by the [ai …] content shortcode: named
	// models (endpoint, key, model id) plus a content-addressed cache so answers
	// are stable across builds and re-queried only when the question/model changes.
	AI AIConfig `yaml:"ai" toml:"ai" json:"ai"`

	// Listen adds a "Listen" button that reads the article aloud with the
	// visitor's own browser speech engine (Web Speech API): no service, no
	// audio files, nothing leaves the device (1.8.65).
	Listen ListenConfig `yaml:"listen" toml:"listen" json:"listen"`
	// Print adds a Print / PDF button and a print stylesheet; CookMode a
	// step-by-step view of Recipe pages (1.8.72). See pagetools.go.
	Print    PrintConfig    `yaml:"print" toml:"print" json:"print"`
	CookMode CookModeConfig `yaml:"cook_mode" toml:"cook_mode" json:"cook_mode"`
	// HeadingAnchors appends a "#" self-link to each heading with an id (#364).
	HeadingAnchors HeadingAnchorsConfig `yaml:"heading_anchors" toml:"heading_anchors" json:"heading_anchors"`
	// OGCards draws a social preview image for every page without one of its
	// own (1.9.0). See og_cards.go and internal/ogcard.
	OGCards OGCardsConfig `yaml:"og_cards" toml:"og_cards" json:"og_cards"`

	// WebPush writes the web app manifest and the subscribe script the
	// web-push worker needs (#368).
	WebPush WebPushConfig `yaml:"web_push" toml:"web_push" json:"web_push"`
	// Breadcrumbs names the steps of the derived JSON-LD BreadcrumbList, or
	// turns it off (1.8.73, #335). See breadcrumbs.go.
	Breadcrumbs BreadcrumbsConfig `yaml:"breadcrumbs" toml:"breadcrumbs" json:"breadcrumbs"`
	// TTS renders each article to an MP3 at build time through a
	// text-to-speech API, caches it, and can publish a podcast feed (1.8.65).
	TTS TTSConfig `yaml:"tts" toml:"tts" json:"tts"`
	// APIDocs documents JavaScript/TypeScript code as pages of the site, one
	// entry per package (1.8.69, GO-107). See docs/API_DOCS.md.
	APIDocs []APIDocsConfig `yaml:"api_docs" toml:"api_docs" json:"api_docs"`
	// Resume publishes a Schema Resume (schema-resume.org) JSON CV as a page
	// with ProfilePage structured data. See docs/RESUME.md.
	Resume ResumeConfig `yaml:"resume" toml:"resume" json:"resume"`
	// WebStories makes a Google Web Story (AMP) from each selected post and
	// a hub listing them (1.8.72). See webstories.go and docs/WEB_STORIES.md.
	WebStories WebStoriesConfig `yaml:"web_stories" toml:"web_stories" json:"web_stories"`
	// Story turns articles into a reading companion and a fullscreen
	// presentation, the same slides the Web Story uses (1.9.4). See story.go
	// and docs/STORY.md.
	Story StoryConfig `yaml:"story" toml:"story" json:"story"`

	// Notifications POST each newly published (or changed) post to user-defined
	// webhook destinations (point them at a social API, an automation service, or
	// your own endpoint). Only fires with --notify; a committed state file
	// (notify_state, default .ssg-notifications.json) dedupes so a post is
	// announced once — again only when its content changes (#1.8.16).
	Notifications []NotifyDest `yaml:"notifications" toml:"notifications" json:"notifications"`
	Notify        bool         `yaml:"notify" toml:"notify" json:"notify"`
	NotifyState   string       `yaml:"notify_state" toml:"notify_state" json:"notify_state"`

	// Endpoints declares vendor-neutral server endpoints (#63): defined once here,
	// they are served natively by the built-in server (self-hosted, no external
	// runtime) and — via adapters — compiled to platform functions. Empty = a
	// pure-static build, unchanged.
	Endpoints []Endpoint `yaml:"endpoints" toml:"endpoints" json:"endpoints"`

	// EndpointsPlatform selects which adapter compiles endpoints: into functions
	// at build time (cloudflare | netlify | vercel). Empty = self-hosted only,
	// served natively by --http; the same declarations, a different target (#63).
	EndpointsPlatform string `yaml:"endpoints_platform" toml:"endpoints_platform" json:"endpoints_platform"`

	// MCP configures the development MCP server (`ssg mcp`): an AI assistant
	// connects to it to edit templates (designer) and content (content manager)
	// live, and — when git is configured — to branch, commit and open a PR for the
	// changes (#1.8.16).
	MCP MCPConfig `yaml:"mcp" toml:"mcp" json:"mcp"`

	// Other
	Quiet bool `yaml:"quiet" toml:"quiet" json:"quiet"`
}

// MCPConfig configures the `ssg mcp` development server (#1.8.16). Git is
// optional: without it the assistant edits files in place (live reload); with it,
// mutations land on a working branch and a PR is opened only on an explicit,
// human-approved step.
type MCPConfig struct {
	Git    MCPGit    `yaml:"git" toml:"git" json:"git"`
	Search MCPSearch `yaml:"search" toml:"search" json:"search"`
	// MediaAllowPrivate permits `media_upload` to fetch a URL resolving to a
	// loopback or private address. Off by default, and deliberately awkward:
	// this server downloads on someone else's instruction, so an unguarded
	// fetch is server-side request forgery — "download this and put it on the
	// site" is exactly the shape that reaches an internal service. Turn it on
	// only when the images genuinely come from a host on the same private
	// network (#214).
	MediaAllowPrivate bool `yaml:"media_allow_private" toml:"media_allow_private" json:"media_allow_private"`
	// OAuth makes `ssg mcp --listen` an OAuth 2.1 resource server (#362).
	OAuth MCPOAuth `yaml:"oauth" toml:"oauth" json:"oauth"`
}

// MCPOAuth names the authorization server whose access tokens the MCP
// endpoint accepts, and this server's own canonical URI, which a token's
// audience must name. ssg never issues tokens itself.
type MCPOAuth struct {
	Issuer   string   `yaml:"issuer" toml:"issuer" json:"issuer"`       // authorization server; tokens' iss
	Resource string   `yaml:"resource" toml:"resource" json:"resource"` // this endpoint's public URI; tokens' aud
	Scopes   []string `yaml:"scopes" toml:"scopes" json:"scopes"`       // scopes a token must carry
	JWKSURL  string   `yaml:"jwks_url" toml:"jwks_url" json:"jwks_url"` // optional; discovered from the issuer otherwise
}

// Enabled reports whether OAuth is configured.
func (o MCPOAuth) Enabled() bool { return o.Issuer != "" || o.Resource != "" }

// MCPSearch points designer_find / content_find at an MDDB collection so a
// question phrased as a sentence can be answered, where a local scan can only
// match text (#190). Every field is optional: with none of them the find tools
// scan the project directories, which needs nothing installed and answers most
// queries — identifiers, colours, class names — on its own.
//
// The index is consulted first and never required. When it errors or finds
// nothing the local scan still runs, so a search backend that is down cannot
// take the ability to edit the site down with it.
type MCPSearch struct {
	MddbURL        string `yaml:"mddb_url" toml:"mddb_url" json:"mddb_url"`                      // MDDB base URL; empty ⇒ local scan only
	MddbAPIKey     string `yaml:"mddb_api_key" toml:"mddb_api_key" json:"mddb_api_key"`          // optional API key — use $ENV
	MddbCollection string `yaml:"mddb_collection" toml:"mddb_collection" json:"mddb_collection"` // collection holding the theme
	MddbLang       string `yaml:"mddb_lang" toml:"mddb_lang" json:"mddb_lang"`                   // query tokenisation language, e.g. "en"
	MddbFuzzy      int    `yaml:"mddb_fuzzy" toml:"mddb_fuzzy" json:"mddb_fuzzy"`                // typo tolerance: 0 off, 1 or 2 edits
	// MddbValidate checks each document against the collection before storing
	// it, so a producer hears about lost structured frontmatter at write time
	// rather than at the next render (#192). Pointer: on by default, and
	// `mddb_validate: false` opts a large batch out of the extra round trip —
	// /v1/validate is per document, so a 10k-document sync doubles its request
	// count. A server without the endpoint (before MDDB 2.12.0) is skipped
	// either way. It lives here rather than under `mddb:` because this is where
	// `ssg mddb push-theme` takes its connection from; that command never reads
	// the `mddb:` block.
	MddbValidate *bool `yaml:"mddb_validate" toml:"mddb_validate" json:"mddb_validate"`
	// MddbAllowHTTP is the same opt-in as mddb.allow_http, for the search
	// client this block configures (#201).
	MddbAllowHTTP bool `yaml:"mddb_allow_http" toml:"mddb_allow_http" json:"mddb_allow_http"`
}

// ValidateEnabled reports whether writes should be validated first.
func (m MCPSearch) ValidateEnabled() bool { return m.MddbValidate == nil || *m.MddbValidate }

// Enabled reports whether an MDDB search backend is configured.
func (m MCPSearch) Enabled() bool { return m.MddbURL != "" && m.MddbCollection != "" }

// MCPGit enables the git write-back flow. When Token (and a resolvable repo) is
// set, the git_* tools are exposed: create a branch, commit changes to it, and
// open a pull request against DefaultBranch. Token must reference an environment
// variable ($GITHUB_TOKEN), never a literal.
type MCPGit struct {
	Account       string `yaml:"account" toml:"account" json:"account"`                      // GitHub owner/org the PR is attributed to
	Token         string `yaml:"token" toml:"token" json:"token"`                            // PAT for opening PRs — use $ENV
	Repo          string `yaml:"repo" toml:"repo" json:"repo"`                               // owner/name; empty ⇒ derived from the remote
	Remote        string `yaml:"remote" toml:"remote" json:"remote"`                         // git remote to push to (default "origin")
	DefaultBranch string `yaml:"default_branch" toml:"default_branch" json:"default_branch"` // PR base (default "main")
	BranchPrefix  string `yaml:"branch_prefix" toml:"branch_prefix" json:"branch_prefix"`    // working-branch prefix (default "mcp/")
}

// Endpoint is one vendor-neutral server endpoint (#63). The same declaration is
// served natively by the built-in server and compiled to platform functions by
// the adapters, so an endpoint is defined once regardless of where it runs.
type Endpoint struct {
	Path string `yaml:"path" toml:"path" json:"path"` // request path, e.g. /api/quote
	Type string `yaml:"type" toml:"type" json:"type"` // redirect | proxy | form

	// redirect: send the client to To with an HTTP status (default 302).
	// form: To is the delivery webhook the submission is POSTed to as JSON.
	To     string `yaml:"to" toml:"to" json:"to"`
	Status int    `yaml:"status" toml:"status" json:"status"`

	// proxy: forward the request to Target, keeping upstream credentials
	// server-side. Methods restricts the allowed HTTP methods (empty = any).
	// AllowPrivate permits a private/loopback upstream (a self-hosted API) for a
	// proxy or a form's delivery webhook; otherwise the SSRF guard refuses private
	// ranges at dial time.
	Target       string   `yaml:"target" toml:"target" json:"target"`
	Methods      []string `yaml:"methods" toml:"methods" json:"methods"`
	AllowPrivate bool     `yaml:"allow_private" toml:"allow_private" json:"allow_private"`

	// form: collect a POSTed submission and deliver it as JSON to To. Fields
	// restricts which form fields are forwarded (empty = all). Honeypot names a
	// field that must stay empty — a filled one is a bot, silently accepted and
	// dropped. Redirect is where the browser is sent after a successful submit
	// (303); empty returns a small JSON ok.
	Fields   []string `yaml:"fields" toml:"fields" json:"fields"`
	Honeypot string   `yaml:"honeypot" toml:"honeypot" json:"honeypot"`
	Redirect string   `yaml:"redirect" toml:"redirect" json:"redirect"`

	// auth: Basic-auth guard the built-in server applies to Path as a prefix (a
	// protected section). User is the username; Password is the secret and should
	// reference an environment variable ($MEMBERS_PW), never a literal.
	User     string `yaml:"user" toml:"user" json:"user"`
	Password string `yaml:"password" toml:"password" json:"password"`
}

// AIConfig configures build-time AI queries for the [ai …] content shortcode.
// Two layers: models are endpoints, agents are roles built on a model. A shortcode
// invokes an agent (preferred) or a bare model (#1.8.16).
type AIConfig struct {
	DefaultModel string             `yaml:"default_model" toml:"default_model" json:"default_model"`
	DefaultAgent string             `yaml:"default_agent" toml:"default_agent" json:"default_agent"`
	CacheDir     string             `yaml:"cache_dir" toml:"cache_dir" json:"cache_dir"` // default ".ssg-cache/ai" (GO-091; legacy .ai-cache still read)
	Timeout      string             `yaml:"timeout" toml:"timeout" json:"timeout"`       // default per-query, e.g. "30s"
	Models       map[string]AIModel `yaml:"models" toml:"models" json:"models"`
	Agents       map[string]AIAgent `yaml:"agents" toml:"agents" json:"agents"`
}

// AIModel is one named AI endpoint — the connection layer. Key should reference an
// environment variable ($OPENAI_KEY), never a literal. The request/response shape
// is OpenAI-compatible chat completions, which most providers expose.
type AIModel struct {
	URL    string  `yaml:"url" toml:"url" json:"url"`          // chat-completions endpoint
	Key    string  `yaml:"key" toml:"key" json:"key"`          // bearer token; use $ENV
	Model  string  `yaml:"model" toml:"model" json:"model"`    // provider model id
	System string  `yaml:"system" toml:"system" json:"system"` // optional base system prompt
	MaxTok int     `yaml:"max_tokens" toml:"max_tokens" json:"max_tokens"`
	Temp   float64 `yaml:"temperature" toml:"temperature" json:"temperature"`
}

// AIAgent is a named role built on a model. It runs on Model (or the default/sole
// model when empty) and layers a persona plus user-defined rules and skills on top
// of the model's own system prompt. Rules are constraints it must follow; Skills
// are capabilities it applies. Both fold into the system prompt and the cache key,
// so editing either re-queries. MaxTok/Temp override the model when non-zero. A
// shortcode invokes an agent with agent="name" (#1.8.16).
type AIAgent struct {
	Model  string   `yaml:"model" toml:"model" json:"model"`    // model it runs on; empty ⇒ default
	System string   `yaml:"system" toml:"system" json:"system"` // persona, layered on the model's system
	Rules  []string `yaml:"rules" toml:"rules" json:"rules"`
	Skills []string `yaml:"skills" toml:"skills" json:"skills"`
	MaxTok int      `yaml:"max_tokens" toml:"max_tokens" json:"max_tokens"`
	Temp   float64  `yaml:"temperature" toml:"temperature" json:"temperature"`
}

// NotifyDest is one webhook destination the post payload is sent to (#1.8.16).
// The payload is JSON; point the URL at a platform API, an automation service
// (Zapier/Make/n8n/IFTTT) or your own endpoint. Headers add auth — use $ENV for
// secrets. AllowPrivate permits a private/loopback destination.
type NotifyDest struct {
	Name         string            `yaml:"name" toml:"name" json:"name"`
	URL          string            `yaml:"url" toml:"url" json:"url"`
	Method       string            `yaml:"method" toml:"method" json:"method"` // default POST
	Headers      map[string]string `yaml:"headers" toml:"headers" json:"headers"`
	AllowPrivate bool              `yaml:"allow_private" toml:"allow_private" json:"allow_private"`
}

// RedirectRule is one entry in the redirects: list; see Config.Redirects.
type RedirectRule struct {
	From   string `yaml:"from" toml:"from" json:"from"`
	To     string `yaml:"to" toml:"to" json:"to"`
	Status int    `yaml:"status" toml:"status" json:"status"`
	Force  bool   `yaml:"force" toml:"force" json:"force"`
}

// WorkerConfig wires a Cloudflare Pages Functions / Worker project into the
// build; see Config.Worker and Config.Workers.
type WorkerConfig struct {
	// Name identifies the worker in a `workers:` list (logging, and the key a
	// `config:` block is surfaced under). Optional for the singular `worker:`.
	Name string `yaml:"name" toml:"name" json:"name"`
	// Dir is the local source directory: a Pages Functions tree (mode
	// "functions", the default) or a directory holding a prebuilt _worker.js
	// (mode "worker"). Mode "assets" copies only public/ (#490). When Source
	// is set, Dir is where the fetch lands.
	Dir  string `yaml:"dir" toml:"dir" json:"dir"`
	Mode string `yaml:"mode" toml:"mode" json:"mode"`
	// Source optionally fetches the worker from a repo/zip URL (someone else's
	// worker on GitHub, say) into Dir, so it does not have to be vendored. Auth
	// covers private sources; its secret fields must reference env vars (GO-076).
	Source string     `yaml:"source" toml:"source" json:"source"`
	Auth   WorkerAuth `yaml:"auth" toml:"auth" json:"auth"`
	// RoutesInclude/RoutesExclude become _routes.json (default include
	// ["/api/*"]) so static assets bypass the Worker.
	RoutesInclude []string `yaml:"routes_include" toml:"routes_include" json:"routes_include"`
	RoutesExclude []string `yaml:"routes_exclude" toml:"routes_exclude" json:"routes_exclude"`
	// WranglerConfig points dev/deploy at a wrangler config outside the project
	// root; reused by the --wrangler watch runner (GO-054).
	WranglerConfig string `yaml:"wrangler_config" toml:"wrangler_config" json:"wrangler_config"`
	// Config is a free-form per-worker settings block the user can add to
	// .ssg.yaml; the worker phase decides how each worker consumes it (env vars,
	// a generated config file). Kept opaque here so its keys are never rejected
	// by strict decoding (GO-076).
	Config map[string]interface{} `yaml:"config" toml:"config" json:"config"`
}

// WorkerAuth authenticates a remote worker Source. Secret fields (token,
// password, value) must reference an environment variable; a literal is
// rejected so a credential never lives in the config file.
type WorkerAuth struct {
	Type     string `yaml:"type" toml:"type" json:"type"` // bearer | basic | header
	Token    string `yaml:"token" toml:"token" json:"token"`
	Username string `yaml:"username" toml:"username" json:"username"`
	Password string `yaml:"password" toml:"password" json:"password"`
	Header   string `yaml:"header" toml:"header" json:"header"`
	Value    string `yaml:"value" toml:"value" json:"value"`
}

// AssetsOnly reports whether the worker ships only its public/ files: mode
// "assets", or no mode on a worker template without functions/ (#490, #491).
// Such a worker needs no Functions runner and no wrangler config.
func (w WorkerConfig) AssetsOnly() bool {
	return w.Mode == "assets" || (w.Mode == "" && w.Dir != "" && modules.AssetsOnly(w.Dir))
}

// RunnableWorkers returns the resolved workers that put something in the
// output to run (Functions or a _worker.js), leaving out assets-only ones.
func (c *Config) RunnableWorkers() []WorkerConfig {
	var out []WorkerConfig
	for _, w := range c.ResolvedWorkers() {
		if !w.AssetsOnly() {
			out = append(out, w)
		}
	}
	return out
}

// ResolvedWorkers returns the effective worker list: the `workers:` list when
// set, otherwise the singular `worker:` wrapped as one entry (back-compat), or
// nil when neither is configured. The entries are independent — nothing here
// combines them (GO-076).
func (c *Config) ResolvedWorkers() []WorkerConfig {
	if len(c.Workers) > 0 {
		return c.Workers
	}
	if c.Worker.Dir != "" || c.Worker.Source != "" {
		return []WorkerConfig{c.Worker}
	}
	return nil
}

// DefaultConfig returns configuration with default values
func DefaultConfig() *Config {
	return &Config{
		ContentDir:      "content",
		TemplatesDir:    "templates",
		OutputDir:       "output",
		StaticDir:       "static",
		DataDir:         "data",
		Host:            "127.0.0.1",
		Port:            8888,
		WebPQuality:     60,
		ImageSizesAttr:  "100vw",
		FeedItems:       20,
		FeedFullContent: false,
		HighlightStyle:  "github",
		TOCDepth:        3,
		// On by default: markup that renders as literal text is broken content,
		// not a style opinion, and it is invisible in a successful build (#127).
		CheckMarkup: "warn",
		Mddb: MddbConfig{
			Timeout:       30,
			BatchSize:     1000,
			WatchInterval: 30,
		},
	}
}

// Load loads configuration from a file (YAML, TOML, or JSON)
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path) // #nosec G304 -- CLI tool reads user's config file
	if err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	cfg := DefaultConfig()
	ext := strings.ToLower(filepath.Ext(path))

	// Resolve `include:` first, so a config split across files (or pulled from a
	// URL) is merged before anything else parses it (GO-076). YAML only; a
	// config with no include: passes through unchanged.
	if ext == ".yaml" || ext == ".yml" {
		if data, err = resolveIncludes(path, data); err != nil {
			return nil, fmt.Errorf("resolving includes: %w", err)
		}
	}
	// The designer overlay goes on top of the file, before anything decodes
	// it (GO-177, overlay.go). No overlay file: data is untouched.
	if data, err = applyOverlay(path, data, ext); err != nil {
		return nil, fmt.Errorf("applying %s: %w", OverlayFileName, err)
	}

	var expanded []ssgi18n.LanguageConfig
	switch ext {
	case ".yaml", ".yml":
		data, expanded, err = normalizeYAMLLanguages(data)
	case ".json":
		data, expanded, err = normalizeJSONLanguages(data)
	}
	if err != nil {
		return nil, fmt.Errorf("parsing expanded languages: %w", err)
	}

	switch ext {
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("parsing YAML config: %w", err)
		}
	case ".toml":
		if err := toml.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("parsing TOML config: %w", err)
		}
	case ".json":
		if err := json.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("parsing JSON config: %w", err)
		}
	default:
		return nil, fmt.Errorf("unsupported config format: %s (use .yaml, .toml, or .json)", ext)
	}
	if err := cfg.validateAssetSources(); err != nil {
		return nil, err
	}
	cfg.LanguageConfigs = expanded
	cfg.I18n = cfg.I18n.WithDefaults()
	// `outputs:` arrives as a list or a map; both land in the fields the
	// generator reads (GO-092).
	cfg.applyOutputsSpec()
	cfg.BuildReport = buildReportFile(cfg.BuildReport)

	// Apply minify_all
	if cfg.MinifyAll {
		cfg.MinifyHTML = true
		cfg.MinifyCSS = true
		cfg.MinifyJS = true
	}

	// Honour the deprecated seo_off key instead of silently ignoring it (GO-059).
	if cfg.SEOOff {
		cfg.SEO = false
		fmt.Fprintln(os.Stderr, "⚠️  Config key seo_off is deprecated; use seo: false")
	}

	warnUnknownKeys(path, data, ext)

	return cfg, nil
}

// warnUnknownKeys reports top-level configuration keys this binary does not
// know. Silently ignoring them makes a version mismatch invisible: a config
// using a newer key (content_sources, say) against an older ssg simply behaves
// as if the key were not there, and the resulting "missing source" is
// impossible to connect back to its cause (UX-002). Unknown keys are a warning,
// never an error — forward compatibility with newer configs is deliberate.
func warnUnknownKeys(path string, data []byte, ext string) {
	if ext != ".yaml" && ext != ".yml" {
		return // strict decoding is YAML-only for now; TOML/JSON keys pass through
	}
	strict := yaml.NewDecoder(bytes.NewReader(data))
	strict.KnownFields(true)
	var probe Config
	err := strict.Decode(&probe)
	if err == nil {
		return
	}
	for _, line := range strings.Split(err.Error(), "\n") {
		key, ok := unknownFieldName(line)
		if !ok {
			continue
		}
		if known, ok := keyNamedElsewhere[key]; ok {
			fmt.Fprintf(os.Stderr,
				"⚠️  %s: unknown configuration key %q — ignored. The key is %q (%s).\n",
				filepath.Base(path), key, known, docsURL)
			continue
		}
		fmt.Fprintf(os.Stderr,
			"⚠️  %s: unknown configuration key %q — ignored. Check the spelling, or upgrade ssg if the key is newer than this build (%s).\n",
			filepath.Base(path), key, docsURL)
	}
}

// keyNamedElsewhere maps the names other generators give a setting to the one
// ssg reads. "Check the spelling" does not help when the spelling is right and
// the name is not: `posts_per_page` is what WordPress calls it, and finding
// `paginate` took a reader of config.go (#278).
var keyNamedElsewhere = map[string]string{
	"posts_per_page": "paginate",
	"per_page":       "paginate",
	"pagination":     "paginate",
	"pager_size":     "paginate",
}

// ApplyWorkerWatchDefaults makes `worker:` the single source of truth for the
// dev runner: when a worker is configured and no explicit watch_runner is set,
// `wrangler dev` runs from the worker directory so the static preview and the
// Functions run side by side. Called only once watch mode is active (a plain
// one-shot build never starts a runner). Explicit watch_runner_* keys (GO-054)
// still win as overrides (GO-065).
//
// watch_runner: none (or off) is an explicit "no runner": the worker stays
// configured for builds and deploys, the preview serves only static files.
func ApplyWorkerWatchDefaults(cfg *Config) {
	if cfg.WatchRunner != "" {
		return
	}
	workers := cfg.RunnableWorkers() // an assets-only worker has nothing to run
	if len(workers) == 0 {
		return
	}
	// Functions-mode workers (the default) are served together with the static
	// site by `wrangler pages dev .` run FROM the output directory — SSG copies
	// each worker's functions/ into the output, and `wrangler pages dev` compiles
	// the functions/ it finds in its working directory, so it must run from
	// there (not the project root, where it would see no Functions). It reads
	// bindings from the generated wrangler.toml, found by walking up (GO-077). A
	// prebuilt `mode: worker` keeps the plain `wrangler dev` from its own dir.
	first := workers[0]
	if first.Mode == "" || first.Mode == "functions" {
		out := cfg.OutputDir
		if out == "" {
			out = "output"
		}
		cfg.WatchRunner = "npx wrangler pages dev ."
		cfg.WatchRunnerDir = out
		return
	}
	if first.Dir != "" {
		cfg.WatchRunner = "wrangler"
		if cfg.WatchRunnerDir == "" {
			cfg.WatchRunnerDir = first.Dir
		}
		if cfg.WatchRunnerConfig == "" {
			cfg.WatchRunnerConfig = first.WranglerConfig
		}
	}
}

// RunnerDisabled reports whether watch_runner turns the runner off rather
// than naming one (#326).
func RunnerDisabled(runner string) bool {
	switch strings.ToLower(strings.TrimSpace(runner)) {
	case "none", "off", "false":
		return true
	}
	return false
}

// docsURL points at the configuration reference named in the warning above.
const docsURL = "https://github.com/spagu/ssg/blob/main/docs/CONFIGURATION.md"

// unknownFieldNameRe matches yaml.v3's strict-decoding complaint, e.g.
// `line 12: field content_sources not found in type config.Config`.
var unknownFieldNameRe = regexp.MustCompile(`field ([A-Za-z0-9_.-]+) not found`)

// unknownFieldName extracts the offending key from one yaml.v3 error line.
func unknownFieldName(line string) (string, bool) {
	m := unknownFieldNameRe.FindStringSubmatch(line)
	if len(m) < 2 {
		return "", false
	}
	return m[1], true
}

func normalizeYAMLLanguages(data []byte) ([]byte, []ssgi18n.LanguageConfig, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return data, nil, err
	}
	if len(doc.Content) == 0 || len(doc.Content[0].Content) == 0 {
		return data, nil, nil
	}
	root := doc.Content[0]
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Value != "languages" {
			continue
		}
		value := root.Content[i+1]
		if value.Kind != yaml.SequenceNode || len(value.Content) == 0 || value.Content[0].Kind != yaml.MappingNode {
			return data, nil, nil
		}
		var expanded []ssgi18n.LanguageConfig
		if err := value.Decode(&expanded); err != nil {
			return data, nil, err
		}
		codes := make([]string, len(expanded))
		for j := range expanded {
			codes[j] = expanded[j].Code
		}
		var replacement yaml.Node
		_ = replacement.Encode(codes) // a []string always encodes
		root.Content[i+1] = &replacement
		out, err := yaml.Marshal(&doc)
		return out, expanded, err
	}
	return data, nil, nil
}

func normalizeJSONLanguages(data []byte) ([]byte, []ssgi18n.LanguageConfig, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return data, nil, err
	}
	v, ok := raw["languages"]
	if !ok {
		return data, nil, nil
	}
	var expanded []ssgi18n.LanguageConfig
	if err := json.Unmarshal(v, &expanded); err != nil || len(expanded) == 0 || expanded[0].Code == "" {
		return data, nil, nil
	}
	codes := make([]string, len(expanded))
	for i := range expanded {
		codes[i] = expanded[i].Code
	}
	raw["languages"], _ = json.Marshal(codes)
	out, err := json.Marshal(raw)
	return out, expanded, err
}

// FindConfigFile looks for default config files in current directory
func FindConfigFile() string {
	candidates := []string{
		".ssg.yaml",
		".ssg.yml",
		".ssg.toml",
		".ssg.json",
		"ssg.yaml",
		"ssg.yml",
		"ssg.toml",
		"ssg.json",
	}

	for _, name := range candidates {
		if _, err := os.Stat(name); err == nil {
			return name
		}
	}

	return ""
}

// VersionsConfig tunes a chain of document versions (GO-096).
type VersionsConfig struct {
	// NoindexOld adds `robots: noindex, follow` to superseded versions. Off by
	// default: a superseded page is still a page someone may have linked to.
	//
	// Turning it on also removes them from the sitemap, through the rule that
	// already drops any noindex page (#78) — rather than through a second
	// switch that could disagree with the first.
	NoindexOld bool `yaml:"noindex_old" toml:"noindex_old" json:"noindex_old"`
}

// CustomOutput is a page format a site defines for itself (GO-092).
type CustomOutput struct {
	Name     string `yaml:"name" toml:"name" json:"name"`
	Suffix   string `yaml:"suffix" toml:"suffix" json:"suffix"`
	MIME     string `yaml:"mime" toml:"mime" json:"mime"`
	Template string `yaml:"template" toml:"template" json:"template"`
}

// OutputsSpec decodes `outputs:` in either of its two shapes (GO-092): the flat
// list it has always been, or a mapping of content type to list.
//
// Two shapes rather than a new key, because the flat form is what every
// existing config writes and a second key would leave two ways to say the same
// thing forever.
type OutputsSpec struct {
	// All is the flat form, applying to every content type.
	All []string
	// PerType is the mapping form.
	PerType map[string][]string
}

// UnmarshalYAML accepts both shapes.
func (o *OutputsSpec) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.SequenceNode:
		return value.Decode(&o.All)
	case yaml.MappingNode:
		return value.Decode(&o.PerType)
	case 0:
		return nil
	}
	return fmt.Errorf("outputs: expected a list of formats or a map of content type to formats")
}

// UnmarshalJSON accepts both shapes, for a JSON or TOML-decoded config.
func (o *OutputsSpec) UnmarshalJSON(data []byte) error {
	var list []string
	if err := json.Unmarshal(data, &list); err == nil {
		o.All = list
		return nil
	}
	return json.Unmarshal(data, &o.PerType)
}

// SanitizesHTML reports whether rendered content goes through the HTML
// sanitizer: when sanitize_html asks for it, and for every MDDB build whose
// server is not marked mddb.trusted (SEC-003).
func (c *Config) SanitizesHTML() bool {
	return c.SanitizeHTML || (c.Mddb.Enabled && !c.Mddb.Trusted)
}

// MarkdownCacheEnabled reports whether conversions are kept between builds.
// Unset means off; the pointer is there so a config can say either word and a
// later default change cannot silently flip a project that had chosen.
func (c *Config) MarkdownCacheEnabled() bool {
	return c.MarkdownCache != nil && *c.MarkdownCache
}

// applyOutputsSpec copies the decoded shape into the fields the generator
// reads. Called by Load, so a config built in code can set either directly.
func (c *Config) applyOutputsSpec() {
	if len(c.OutputsSpec.All) > 0 {
		c.Outputs = c.OutputsSpec.All
	}
	if len(c.OutputsSpec.PerType) > 0 {
		c.OutputsPerType = c.OutputsSpec.PerType
	}
}

// ListenConfig is the browser read-aloud button.
type ListenConfig struct {
	Enabled bool   `yaml:"enabled" toml:"enabled" json:"enabled"`
	Label   string `yaml:"label" toml:"label" json:"label"` // button text; default "Listen"
	// Voice is a preferred browser voice, matched against voice names
	// ("Natural", "Google UK English Female"); the best available is used
	// when none matches.
	Voice string `yaml:"voice" toml:"voice" json:"voice"`
	// Player is how an article's MP3 is offered: "compact" (default) — the
	// same small Listen button, which plays the file — or "full", the
	// browser's <audio> bar with a seek control.
	Player string `yaml:"player" toml:"player" json:"player"`
	// Auto places the button on post pages whose theme does not place it
	// with {{ listen .Page }}. On unless set to false.
	Auto *bool `yaml:"auto" toml:"auto" json:"auto"`
	// Sections limits the button to posts, pages, or both ("posts" by default).
	Sections []string `yaml:"sections" toml:"sections" json:"sections"`
}

// TTSConfig is the build-time MP3 generation through an external API.
type TTSConfig struct {
	Enabled  bool    `yaml:"enabled" toml:"enabled" json:"enabled"`
	Provider string  `yaml:"provider" toml:"provider" json:"provider"` // generic | openai | elevenlabs | google
	APIURL   string  `yaml:"api_url" toml:"api_url" json:"api_url"`
	APIKey   string  `yaml:"api_key" toml:"api_key" json:"api_key"` // use $ENV, never a literal
	Voice    string  `yaml:"voice" toml:"voice" json:"voice"`
	Lang     string  `yaml:"lang" toml:"lang" json:"lang"` // default: the page language
	Model    string  `yaml:"model" toml:"model" json:"model"`
	Speed    float64 `yaml:"speed" toml:"speed" json:"speed"`
	// Instructions steer delivery on providers that accept them (openai).
	Instructions string `yaml:"instructions" toml:"instructions" json:"instructions"`
	// JingleURL is an MP3 played before every article, fetched once and cached.
	JingleURL string `yaml:"jingle_url" toml:"jingle_url" json:"jingle_url"`
	Timeout   string `yaml:"timeout" toml:"timeout" json:"timeout"` // per request, e.g. "60s"
	Retries   int    `yaml:"retries" toml:"retries" json:"retries"` // extra attempts; default 2, -1 none
	MaxChars  int    `yaml:"max_chars" toml:"max_chars" json:"max_chars"`
	// Breaker: failed articles in a row before the API is skipped for the rest
	// of the build. Default 3; -1 never.
	Breaker int `yaml:"breaker" toml:"breaker" json:"breaker"`
	// OnFailure is what a page gets when its audio cannot be made: "stale"
	// (default) the last good MP3 of that page, else nothing; "skip" nothing;
	// "fail" the build stops. strict: true turns stale and skip into fail.
	OnFailure string   `yaml:"on_failure" toml:"on_failure" json:"on_failure"`
	Sections  []string `yaml:"sections" toml:"sections" json:"sections"` // posts (default), pages
	Dir       string   `yaml:"dir" toml:"dir" json:"dir"`                // output directory; default "audio"
	// Feed writes a podcast RSS feed (RSS 2.0 + iTunes tags) of the audio.
	Feed       bool   `yaml:"feed" toml:"feed" json:"feed"`
	FeedPath   string `yaml:"feed_path" toml:"feed_path" json:"feed_path"` // default "podcast.xml"
	FeedTitle  string `yaml:"feed_title" toml:"feed_title" json:"feed_title"`
	FeedAuthor string `yaml:"feed_author" toml:"feed_author" json:"feed_author"`
	FeedImage  string `yaml:"feed_image" toml:"feed_image" json:"feed_image"`
	FeedLimit  int    `yaml:"feed_limit" toml:"feed_limit" json:"feed_limit"` // default 50
}

// APIDocsConfig is one package to document from code.
type APIDocsConfig struct {
	Name string `yaml:"name" toml:"name" json:"name"` // package name; default from package.json
	Root string `yaml:"root" toml:"root" json:"root"` // directory with the package and its sources
	// Language is javascript, typescript, go, php or python; empty detects it
	// from the root (package.json, go.mod, composer.json, pyproject.toml).
	Language string   `yaml:"language" toml:"language" json:"language"`
	Entry    []string `yaml:"entry" toml:"entry" json:"entry"`       // entry files; default from package.json
	Include  []string `yaml:"include" toml:"include" json:"include"` // globs relative to root
	Exclude  []string `yaml:"exclude" toml:"exclude" json:"exclude"`
	URL      string   `yaml:"url" toml:"url" json:"url"` // page prefix; default /api/<name>/
	// Visibility: public (default) hides @internal symbols, internal shows
	// them, all shows everything.
	Visibility string   `yaml:"visibility" toml:"visibility" json:"visibility"`
	Stability  []string `yaml:"stability" toml:"stability" json:"stability"` // beta, alpha, experimental to show; empty = all
	// Readme shows the package README on its index page. On unless false.
	Readme *bool `yaml:"readme" toml:"readme" json:"readme"`
	// SourceURL links each definition to its code: {path}, {line} and {ref}
	// are filled in, e.g. https://example.com/repo/blob/{ref}/{path}#L{line}.
	SourceURL string `yaml:"source_url" toml:"source_url" json:"source_url"`
	// SourceRef is the {ref}: a tag, branch or commit; "auto" (default) is the
	// commit git reports for the root.
	SourceRef string `yaml:"source_ref" toml:"source_ref" json:"source_ref"`
	// Playground is the package as an ES module URL (a CDN build, or a file
	// the site publishes with CORS); set, JavaScript examples run in the
	// browser (GO-116).
	Playground string `yaml:"playground" toml:"playground" json:"playground"`
	// OpenAPI documents a REST API from an OpenAPI 3.x file (YAML or JSON)
	// instead of code (GO-117); root, entry, include and exclude are unused.
	OpenAPI string `yaml:"openapi" toml:"openapi" json:"openapi"`
	// TryIt adds the "Try it" console to every operation of an openapi
	// entry. On unless false (GO-118).
	TryIt *bool `yaml:"try_it" toml:"try_it" json:"try_it"`
}

// ResumeConfig is a Schema Resume document published as a page.
type ResumeConfig struct {
	File  string `yaml:"file" toml:"file" json:"file"`    // the JSON document; empty = off
	URL   string `yaml:"url" toml:"url" json:"url"`       // the page's URL; default /cv/
	Title string `yaml:"title" toml:"title" json:"title"` // the page title; default basics.name
	// Contact publishes the e-mail, phone and street address (page, JSON-LD
	// and resume.json). Off by default: they are taken out.
	Contact bool `yaml:"contact" toml:"contact" json:"contact"`
}

// DefaultBuildReport is the report file `build_report: true` stands for — the
// same name the bare --build-report flag writes (generator.DefaultBuildReport;
// a test keeps the two equal, as config cannot import the generator).
const DefaultBuildReport = "build.json"

// buildReportFile reads build_report as YAML/TOML users write it (#421): a
// boolean is the switch the bare --build-report flag is, so `true` means the
// default build.json and `false` means no report — never a file named "true"
// or "false". Anything else is the file name, as before.
func buildReportFile(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "true", "yes", "on":
		return DefaultBuildReport
	case "false", "no", "off":
		return ""
	}
	return v
}
