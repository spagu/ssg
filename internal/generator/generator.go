// Package generator handles static site generation
package generator

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	stdhtml "html"
	"html/template"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/microcosm-cc/bluemonday"
	"github.com/spagu/ssg/internal/admintheme"
	"github.com/spagu/ssg/internal/ai"
	"github.com/spagu/ssg/internal/apimodel"
	"github.com/spagu/ssg/internal/apisource"
	"github.com/spagu/ssg/internal/components"
	"github.com/spagu/ssg/internal/depgraph"
	"github.com/spagu/ssg/internal/engine"
	"github.com/spagu/ssg/internal/externalsource"
	ssgi18n "github.com/spagu/ssg/internal/i18n"
	"github.com/spagu/ssg/internal/images"
	"github.com/spagu/ssg/internal/mddb"
	"github.com/spagu/ssg/internal/models"
	"github.com/spagu/ssg/internal/modules"
	"github.com/spagu/ssg/internal/notify"
	"github.com/spagu/ssg/internal/parser"
	"github.com/spagu/ssg/internal/taxonomy"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	gmparser "github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
)

// Shortcode defines a reusable content snippet
type Shortcode struct {
	Name     string            // Shortcode name (e.g., "thunderpick")
	Type     string            // Type for template logic (e.g., "banner")
	Template string            // Template file (required)
	Title    string            // Title/heading
	Text     string            // Text content
	Url      string            // Link URL
	Logo     string            // Logo/image path
	Legal    string            // Legal text
	Ranking  float64           // Ranking score (e.g., 3.5)
	Tags     []string          // Tags for categorization (e.g., ["game", "public"])
	Data     map[string]string // Additional custom data

	// Runtime fields (set per-invocation from inline attributes/content)
	Attrs        map[string]string // Inline attributes from [name key="val"]
	InnerContent string            // Content between [name]...[/name]
	// Vars mirrors the site-wide variables: (config) so {{$.Vars.key}} means the
	// same inside a shortcode template as in every other template (issue #37).
	// Filled per render, never from the config file.
	Vars map[string]interface{}
	// SiteData and ExternalData are the data/ files and the external_sources
	// namespaces — site-wide, exactly like Vars, and admitted for the same
	// reason: one map shared by every invocation, with nothing page-specific
	// about it (#254). Without them a data-driven block could not be placed in
	// content at all, which is the one thing a shortcode is for.
	//
	// SiteData, not Data: `.Data` has meant the shortcode entry's own `data:`
	// map since shortcodes existed, and every theme using it would break if the
	// name were repointed at the site's data files.
	SiteData     map[string]interface{}
	ExternalData map[string]interface{}
	// Raw is the source that produced this invocation ("{{promo}}",
	// `[promo a="b"]…[/promo]`). A shortcode whose template fails to render is
	// replaced by this text rather than by nothing, so the gap is visible in the
	// published page instead of silently shipping (issue #37).
	Raw string
}

// MddbConfig holds MDDB connection settings for generator
type MddbConfig struct {
	Enabled    bool         // Enable mddb as content source
	URL        string       // Base URL (e.g., "http://localhost:11023" or "localhost:11024" for gRPC)
	Protocol   string       // Connection protocol: "http" (default) or "grpc"
	APIKey     string       // Optional API key
	Collection string       // Collection name for content
	Lang       string       // Language filter (e.g., "en_US")
	Timeout    int          // Request timeout in seconds
	BatchSize  int          // Batch size for pagination (default: 1000)
	AllowHTTP  bool         // Permit an API key over plaintext http:// to a private host (#201)
	Sources    []MddbSource // Several collections per build, each filtered (#361); empty ⇒ Collection
	// Watch/WatchInterval live in the CLI config only — the watch loop runs in
	// cmd/ssg, not in the generator (GO-043: dead copies removed).
}

// Config holds generator configuration
type Config struct {
	Source       string
	Template     string
	Domain       string
	ContentDir   string
	TemplatesDir string
	OutputDir    string
	// Site identity: name, tagline and palette. Empty means "whatever the
	// export recorded", which is where a migrated site gets them from (#128).
	Title       string
	Description string
	Colors      map[string]string
	// PostsPage relocates the post listing, e.g. "blog" → /blog/ (#129).
	PostsPage string
	// New options
	// MinifyHTMLKeepComments names comment openings HTML minification leaves
	// alone, beyond the host directives kept by default (#263).
	MinifyHTMLKeepComments []string
	// Marketing is the site's declared social identity; it overrides whatever a
	// migration recorded (#264).
	Marketing models.Marketing
	// SiteGraph emits site-graph.json (GO-095); the in-memory graph is built
	// regardless, because routes.json and llms.txt are views of it.
	SiteGraph bool
	// Version is the ssg that is running, stamped into the site graph so a
	// reader can tell what produced it. Empty in tests and library use.
	Version string
	// Profile turns on build profiling (GO-097): "text" reports the phases on
	// stdout, "json" writes build-profile.json beside the project. Empty is off,
	// and off costs one nil check per phase.
	Profile string

	// ComponentsDir is where typed content components live (GO-093); empty
	// means "components", and a directory that is not there is not an error.
	ComponentsDir string

	// RenderHooks maps a Markdown node kind — image, link, heading, code,
	// table, blockquote — to the template that renders it (GO-099). Empty
	// leaves goldmark's own markup untouched.
	RenderHooks map[string]string

	// Versions tunes what a chain of versions means for search engines
	// (GO-096).
	Versions VersionsConfig

	// OutputsPerType is `outputs:` in its per-content-type form (GO-092);
	// Outputs stays the flat list it has always been.
	OutputsPerType map[string][]string
	// OutputsCustom are formats the site defines with a template of its own.
	OutputsCustom []CustomOutput

	// Incremental narrows a build to what a change can have affected, using
	// the dependency graph the previous build recorded (GO-094). Off means a
	// full build, which is also what an uncertain graph falls back to.
	Incremental bool
	// CacheDir is the root the graph is persisted under; empty means
	// ".ssg-cache", the same root every other cache uses (GO-091).
	CacheDir string
	// ConfigPath is the file the site was configured from, recorded in the
	// graph so a change to it forces a full build.
	ConfigPath string

	// MarkdownCache keeps converted Markdown between builds (#270). On by
	// default; a build with render hooks never uses it, because a hook can read
	// the whole site and a conversion would stop being a function of its input.
	MarkdownCache bool

	// EditMode is `ssg serve --edit` (GO-102): pages carry a marker naming the
	// document they were rendered from, and the theme's editing attributes are
	// left in place. Off — which is every published build — the marker is not
	// written and the attributes are stripped, so the output is unchanged.
	EditMode bool

	SitemapOff bool // Disable sitemap generation
	// Sitemaps declares sub-sitemaps; sitemap.xml becomes their index.
	Sitemaps []models.SitemapSpec
	// SitemapMaxURLs is the per-file ceiling; 0 means the protocol's 50,000.
	// A set over it is split and indexed rather than written invalid.
	SitemapMaxURLs int
	// SitemapLastmodFormat is "date" (default) or "datetime"; both in UTC (#509).
	SitemapLastmodFormat string
	RobotsOff            bool         // Disable robots.txt generation
	RobotsRules          []RobotsRule // custom per-crawler robots.txt directives (GO-089)
	NotFoundOff          bool         // Disable the generated 404.html (#102)
	Deploy               string       // Deploy provider name, so redirect rules a host will drop can be reported (#102)
	PrettyHTML           bool         // Prettify HTML output (remove extra blank lines)
	PostURLFormat        string       // Post URL format: "date" (/YYYY/MM/DD/slug/) or "slug" (/slug/)
	PageFormat           string       // Page output format: "directory" (slug/index.html), "flat" (slug.html), "both"
	RelativeLinks        bool         // Convert absolute URLs to relative links
	BasePath             string       // Path the site is served under, "" at the root (#306); see config.ResolveBasePath
	NoAutolinkLists      bool         // Leave list items that match a page title alone (#305)
	NoHostFiles          bool         // Write no _headers/_redirects (#308)
	Shortcodes           []Shortcode  // Shortcodes definitions
	ShortcodeBrackets    bool         // Also match [shortcode] syntax
	MinifyHTML           bool         // Minify HTML output
	MinifyCSS            bool         // Minify CSS output
	MinifyJS             bool         // Minify JS output
	SourceMap            bool         // Emit v3 source maps for minified JS/CSS (BLOG-007/GO-004)
	Clean                bool         // Clean output directory before build
	Quiet                bool         // Suppress stdout output
	Engine               string       // Template engine: go, pongo2, mustache, handlebars
	// MDDB content source
	Mddb MddbConfig // MDDB configuration

	// Variables defines custom variables available in all templates as {{.Vars.key}}
	// and exported as environment variables with SSG_ prefix (e.g. SSG_GTM).
	// Values starting with $ are resolved from the current environment (e.g. "$GTM_CODE").
	Variables map[string]interface{}

	// PagesPath is the subdirectory name inside source for static pages (default: "pages")
	PagesPath string
	// PostsPath is the subdirectory name inside source for blog posts (default: "posts")
	PostsPath string

	// RewriteMdLinks rewrites relative .md links in content to their final output URLs (opt-in)
	RewriteMdLinks bool
	// StripMdLinkText drops ".md" from a link's visible text when that text is a
	// bare filename, at publish time — source files are untouched (GO-075).
	StripMdLinkText bool
	// MarkdownPublish emits index.md next to each page, a text/markdown <head>
	// alternate, and a root llms.txt index — Markdown for agents (GO-085).
	MarkdownPublish bool
	// CleanSpecialChars normalises AI "smart" punctuation to ASCII across
	// rendered content; CJK and other scripts are untouched (GO-086).
	CleanSpecialChars bool
	// OutputEncoding / OutputEncodingSections select the text-output encoding
	// ("utf-8", "utf-16le", "utf-16be"), globally and per content section (GO-087).
	OutputEncoding         string
	OutputEncodingSections map[string]string
	// HomePagesLimit / HomePostsLimit cap home-page cards; 0 = theme default,
	// negative = no limit (GO-088).
	HomePagesLimit int
	HomePostsLimit int

	// PreserveSlugCase keeps original casing in slugs derived from filenames.
	// Default (false): slugs lowercased. When true: original case preserved.
	PreserveSlugCase bool
	// SlugTransliterate makes label slugs with models.SlugifyTranslit (#426).
	SlugTransliterate bool

	// StaticDir is a project-level directory whose entire contents (all files
	// and subdirectories, recursively) are copied verbatim into the output
	// directory during generation. Default: "static". Missing directory is a
	// no-op. Fixes #8 where only some static assets reached the output.
	StaticDir string

	// DataDir holds data files (*.yaml|*.yml|*.json) loaded into .Data.* (PLAT-002).
	DataDir string

	// Permalinks maps content type ("post"/"page") to a URL pattern with tokens
	// :year :month :day :slug :category. Empty = default behaviour (SEO-001).
	Permalinks map[string]string

	// LastmodFromGit derives sitemap <lastmod> from the source file's last git
	// commit date, with graceful fallback outside git or for mddb content (SEO-004).
	LastmodFromGit bool

	// Fingerprint enables content-hash asset names + manifest + reference rewrite
	// for immutable caching; runs as the terminal asset step (ASSET-001).
	Fingerprint bool
	SCSS        bool   // compile *.scss via dart-sass (ASSET-003)
	SassBinary  string // explicit dart-sass path; empty = PATH lookup

	// Responsive image presets (ASSET-004) are consumed directly by the webp
	// package from the CLI config (GO-043: dead generator copies removed).

	// Timezone renders content dates (permalink tokens, Date/Modified template
	// context) in this IANA zone; LanguageTimezones overrides it per page
	// language. Empty = no conversion (I18N-001).
	Timezone          string
	LanguageTimezones map[string]string

	// Math enables opt-in KaTeX injection on pages containing math delimiters (AX-004).
	Math bool

	// Paginate is posts-per-page for the index; 0 disables pagination (BLOG-003).
	Paginate int

	// Languages / DefaultLanguage drive language-aware output + hreflang (PLAT-005).
	Languages       []string
	DefaultLanguage string
	LanguageConfigs []ssgi18n.LanguageConfig
	// LanguageSections assigns a language per content section, longest prefix
	// wins, "home" for the site root (#182).
	LanguageSections map[string]string
	I18n             ssgi18n.Config

	// Taxonomies declares custom dynamic taxonomies / overrides the built-in
	// category, tag and series definitions (taxonomies-feature.md).
	Taxonomies map[string]taxonomy.DefinitionConfig

	// ExternalSources configures the unified external data system
	// (ssg-external-sources-implementation-plan.md, phase 1: local files).
	ExternalSources externalsource.Config

	// Hooks are lifecycle exec commands (pre_build/post_build/post_page) from
	// trusted local config only (PLAT-001).
	Hooks map[string][]string

	// Feed / highlighting / TOC / SEO / link-check / bundling / outputs / search
	// (BLOG-002, AX-001, AX-002, SEO-003, SEO-005, ASSET-002, PLAT-003, PLAT-004).
	Feed                 bool
	FeedItems            int
	FeedFullContent      bool
	Highlight            bool
	HighlightStyle       string
	HighlightLineNumbers bool   // prefix highlighted blocks with line numbers (GO-073)
	Mermaid              bool   // render ```mermaid fences as diagrams (GO-073)
	MermaidTheme         string // mermaid built-in theme: default/neutral/dark/forest/base (GO-079)
	MermaidBackground    string // solid panel colour behind each diagram (GO-079)
	MermaidSrc           string // mermaid module URL/path instead of the CDN (#496)
	MathSrc              string // KaTeX dist/ base URL/path instead of the CDN (#496)
	TOC                  bool
	TOCDepth             int
	SEO                  bool // opt-in generator-level OG/Twitter/JSON-LD injection (v1.8.2)
	// Analytics renders the tracking ids a migration recorded in metadata.json
	// (`analytics` block). Separate from SEO on purpose: third-party JavaScript
	// is the owner's call, not a migration side effect.
	Analytics bool
	// AnalyticsIDs are the ids the site declares for itself, merged over
	// whatever a migration recorded (FE-001).
	AnalyticsIDs map[string]string
	// DateArchives renders /YYYY/ and /YYYY/MM/ listings from the posts' own
	// dates (#146). Opt-in: a site that never had these URLs should not grow
	// them because it upgraded.
	DateArchives bool
	// TypeArchives declares which content types get a listing at /<type>/ (#165),
	// keyed by type slug. Empty means none — a custom type's archive cannot be
	// inferred from its documents, since a type may legitimately have none.
	TypeArchives map[string]bool
	// SanitizeOutput removes invisible characters from generated HTML (#176).
	// "" / "on" remove, "warn" reports, "off" does neither.
	SanitizeOutput string
	// ImageMetadata is "strip" (default) or "keep" for generated derivatives.
	ImageMetadata string
	// WebPQuality/AVIFQuality are webp_quality/avif_quality, so the image*
	// template helpers encode at the same settings as the build pipeline (#375).
	// Zero falls back to the pipeline defaults (60/45).
	WebPQuality int
	AVIFQuality int
	// Schema holds site-wide JSON-LD defaults merged into every page's generated
	// structured data (publisher, etc.); per-page schema: overrides it (#61).
	Schema         map[string]interface{}
	SchemaDefaults map[string]map[string]interface{} // per-section structured-data defaults (#110)
	// CheckLinks/CheckImages/CheckMeta are post-build validation modes: "" (off),
	// "warn" or "strict"; Strict escalates any enabled one to fatal (#75, #76).
	CheckLinks string
	// CheckLinksIgnore: site paths the link check skips (exact, or a prefix
	// ending in "/").
	CheckLinksIgnore []string
	// PendingImageFormats are the formats the post-build pass writes beside
	// each raster image (webp, avif): a link to x.webp resolves when x.jpg is
	// there, since the link check runs before that pass (#405).
	PendingImageFormats []string
	CheckImages         string
	CheckMarkup         string
	CheckMeta           string
	CheckSchema         string // validate emitted JSON-LD: "" | warn | strict (#111)
	// CheckSchemaRecommended also lists missing recommended properties, as
	// advice that never fails the build.
	CheckSchemaRecommended bool
	// CheckACP validates the rows of every `format: acp` feed: "" | warn |
	// strict (GO-162).
	CheckACP string
	// CheckUCP validates the UCP attributes of the Merchant feeds: "" | warn
	// | strict (GO-166).
	CheckUCP string
	// CheckConsent reports third-party loads without data-consent-category:
	// "" | warn | strict; CheckConsentAllow names hosts it skips.
	CheckConsent      string
	CheckConsentAllow []string
	// RecipeHeadings adds section names (per role: ingredients,
	// instructions) to the ones a Recipe's fields are read from (1.8.72).
	RecipeHeadings map[string][]string
	CheckOrphans   string
	// CheckRedirects reports links the host would redirect; PrettyURLs models that
	// host behaviour (#87).
	CheckRedirects string
	PrettyURLs     models.PrettyURLMode
	// ContentExclude are glob patterns for Markdown files that must not be loaded
	// as pages (#74).
	ContentExclude []string
	// StaticSources are extra verbatim passthrough roots beyond static_dir (#84).
	StaticSources []models.StaticSource
	// Feeds are the declared extra syndication feeds (#86).
	Feeds []models.FeedSpec
	// FeedAutodiscovery injects the <link rel="alternate"> elements; nil/true
	// keeps the default behaviour (#86).
	FeedAutodiscovery *bool
	// Attribution keeps the "Built with ssg" notice in every page; nil/true is
	// on (1.9.0, see docs/LICENSING.md).
	Attribution *bool
	// SitemapPruneCanonical opts into dropping non-self-canonical pages from the
	// sitemap; noindex pages are dropped regardless (#78).
	SitemapPruneCanonical bool
	// MetaLimits tunes the advisory title/description length ranges --check-meta
	// reports on; zero values fall back to the built-in defaults (#76).
	MetaLimits models.MetaLimits
	// LLMsTxt sets the llms.txt header and section names (#498).
	LLMsTxt     models.LLMsTxt
	Bundles     map[string][]string
	Outputs     []string
	SearchIndex bool
	// WebMCP emits the browser-agent tool registrations into every page
	// (#224). It reads search-index.json, so enabling it turns SearchIndex
	// on rather than shipping tools with nothing to answer from.
	WebMCP bool
	// ContentSchemas validate per-type frontmatter contracts; Strict escalates
	// violations (and link checks) to build failures; RouteManifest writes
	// routes.json (#62).
	ContentSchemas map[string]models.ContentSchema
	Strict         bool
	RouteManifest  bool
	// BuildReport is the output-relative file a build report is written to
	// after the last page ("" = none) (#338).
	BuildReport string
	// BuildWorkers is the resolved page/post render concurrency (>=1; 1 =
	// sequential). Set by the CLI from --workers/build_workers (BUILD-PARALLEL).
	BuildWorkers int
	// Audio makes an MP3 of each selected article through a TTS API, and
	// Listen adds the browser read-aloud button (1.8.65).
	Audio  AudioOptions
	Listen ListenOptions
	// WebStories makes an AMP web story from each selected post (1.8.72).
	WebStories WebStoriesOptions
	// Story adds the reading companion and presentation to articles (1.9.4).
	Story StoryOptions
	// Print adds the Print / PDF button and print stylesheet; CookMode the
	// step-by-step recipe view (1.8.72).
	Print    PrintOptions
	CookMode CookModeOptions
	// HeadingAnchors appends a self-link to each heading with an id (#364).
	HeadingAnchors HeadingAnchorsOptions
	// OGCards draws a social preview card for each page without a featured
	// image (1.9.0).
	OGCards OGCardOptions
	// WebPush writes the manifest and the subscribe script for the web-push
	// worker (#368).
	WebPush WebPushOptions
	// Breadcrumbs shapes the derived JSON-LD BreadcrumbList (1.8.73, #335).
	Breadcrumbs BreadcrumbOptions
	// APIDocs documents JavaScript/TypeScript packages as pages (GO-107);
	// CheckAPI reports documentation problems: "", warn or strict (GO-110).
	APIDocs  []APIDocsOptions
	CheckAPI string
	// Resume publishes a Schema Resume document as a page (resume.go).
	Resume ResumeOptions
	// AI answers [ai …] content shortcodes at build time (cached). nil = the
	// feature is off; the shortcode then resolves to its fallback (#1.8.16).
	AI *ai.Client
	// Notify announces new/changed posts to webhook destinations after a
	// successful build. nil unless --notify is set with destinations (#1.8.16).
	Notify *notify.Notifier

	// SanitizeHTML runs rendered content through bluemonday's UGCPolicy to
	// neutralise stored XSS from untrusted mddb content (FE-005 / SEC-003).
	SanitizeHTML bool

	// ContentSources are extra local Markdown roots merged into the site
	// alongside (or instead of) the primary source (CONTENT-002).
	ContentSources []ContentSource

	// LinkRewrites maps an href prefix to its replacement, for links that point
	// at repository files the site never publishes (LINK-002).
	LinkRewrites map[string]string

	// AutoExcerpt derives a missing excerpt from the content's opening
	// paragraph instead of leaving it empty (GO-057). Off by default: it
	// changes listing text, feed summaries and meta descriptions.
	AutoExcerpt bool
	// FlatPosts loads Markdown sitting directly in posts/ as posts. Off by
	// default: those files have always been skipped, and a site with a
	// published one it never saw rendered would gain a page nobody asked to
	// publish. Off, the build names them instead of counting to zero (#211).
	FlatPosts bool

	// ShortcodeErrors decides what a shortcode that fails to render leaves
	// behind: "" / "drop" (historical behaviour — a warning and nothing in the
	// page), "keep" (the shortcode's raw source, so the gap is visible) or
	// "strict" (keep, then fail the build). Issue #37.
	ShortcodeErrors string

	// Headers overrides/extends the generated _headers blocks per path pattern;
	// HeadersDefaultsOff drops the built-in blocks entirely (GO-064).
	Headers            map[string]map[string]string
	HeadersDefaultsOff bool

	// Redirects are explicit `_redirects` rules; frontmatter aliases: are added
	// as 301s automatically. AliasStubsOff suppresses the meta-refresh stub
	// pages (the `_redirects` entries remain), for Cloudflare/Netlify-only
	// sites that don't need the client-side fallback (GO-063).
	Redirects     []RedirectRule
	AliasStubsOff bool

	// Worker wires a single Cloudflare Pages Functions / Worker project into the
	// build output (GO-065). Workers is the plural form (GO-076); when set it
	// supersedes Worker. Use ResolvedWorkers to read whichever is configured.
	Worker  WorkerConfig
	Workers []WorkerConfig
	// Modules are modules deployed outside this build (`modules:`), and
	// CheckModules reports problems with them and with the bundled workers'
	// manifests: "" (warn), "off", "warn" or "strict". Both matter only when
	// a worker is the core worker (GO-144, modules_registry.go).
	Modules      []modules.Ref
	CheckModules string
	// AdminTheme is `admin_theme:` (GO-152, admin_theme.go), nil when absent;
	// CheckAdminTheme reports its findings like CheckModules.
	AdminTheme      *admintheme.Config
	CheckAdminTheme string
	// CheckTemplates is check_templates: what a page or post that fails to
	// render does to the build — "" (warn), "off", "warn" or "strict" (#487).
	CheckTemplates string
	// OnTemplateErrors, when set, receives the messages of the pages and posts
	// that failed to render, once per build, in every mode but "off" and "strict"
	// (strict fails the build with them instead). --watch uses it to show them in
	// the browser overlay (#487).
	OnTemplateErrors func(messages []string)
}

// ResolvedWorkers returns Workers when set, else the singular Worker wrapped as
// one entry, else nil. The entries are independent; nothing here combines them.
func (c Config) ResolvedWorkers() []WorkerConfig {
	if len(c.Workers) > 0 {
		return c.Workers
	}
	if c.Worker.Dir != "" || c.Worker.Source != "" {
		return []WorkerConfig{c.Worker}
	}
	return nil
}

// defaultStaticDir is the fallback name for the passthrough static directory.
const defaultStaticDir = "static"

// Shared string literals (avoids scattered duplicates).
const (
	httpsScheme      = "https://" // shared URL scheme prefix (S1192)
	indexHTMLName    = "index.html"
	pageHTMLName     = "page.html"
	postHTMLName     = "post.html"
	categoryHTMLName = "category.html"
	tagHTMLName      = "tag.html"
	seriesHTMLName   = "series.html"
	authorHTMLName   = "author.html"
	htmlGlobPattern  = "*.html"
	feedFileName     = "feed.xml"
	sitemapURLOpen   = "  <url>\n"
	sitemapURLClose  = "  </url>\n"
)

// Generator handles the static site generation process
type Generator struct {
	config       Config
	siteData     *models.SiteData
	tmpl         *template.Template
	shortcodeMap map[string]Shortcode     // Map of shortcode name to shortcode
	data         map[string]interface{}   // Data files loaded into .Data.* (PLAT-002)
	translations map[string][]Translation // slug → language variants (PLAT-005)
	catalog      *ssgi18n.Catalog
	// currentLang is the language of the pages currently rendering. It is shared
	// mutable state, made safe under the render pool by batching: renderContent
	// groups items by language and calls setLanguageContext once per batch,
	// sequentially, so every worker in a batch only ever reads it (BUILD-PARALLEL).
	// Anything that would set it per page must take per-render context instead.
	currentLang string
	md          goldmark.Markdown // configured Markdown renderer (AX-001/002/003)
	tagSlugs    map[string]string // tag name → slug, for sitemap/feeds (BLOG-004)
	// categoryArchives records, per category id, the path its archive was
	// actually written at. The sitemap reads THIS, not siteData.Categories: the
	// metadata declares terms, but only a term with posts gets a page, and a
	// term with its own link gets one somewhere other than /category/ (#228).
	categoryArchives map[int]string
	// acpFeeds are the `format: acp` feeds this build wrote, every row with
	// where it came from, for check_acp (GO-162).
	acpFeeds []acpFeedRecord
	// ucpFeeds are the Merchant feeds written with `ucp:`, every row, for
	// check_ucp (GO-166).
	ucpFeeds []ucpFeedRecord
	// postsListings records the prefix each language's post listing was written
	// under — "" for the site root, "blog" for posts_page: blog. The listing is
	// a rendered, indexable document that belongs to none of the page or post
	// collections, so nothing else in the build can tell the sitemap it exists
	// (#244). A map rather than a list: a watch-mode rebuild records the same
	// listing again. The value is the listing's language under i18n ("" without
	// it), which is what lets the sitemap group the listings as translations of
	// one another (#281).
	postsListings map[string]string
	// skipped is what the last content load read and did not publish, reported
	// once every source has loaded (#274, #279).
	skipped contentSkips
	// seriesSlugs is series name → slug, for the sitemap (#261). Series is a
	// folded built-in like tag, and needed the same record for the same reason.
	seriesSlugs map[string]string
	authorSlugs map[string]string  // author slug → slug, for sitemap (BLOG-005)
	taxonomies  *taxonomy.Registry // generic taxonomy registry (taxonomies-feature.md)
	// authorSitemapOff is true when `taxonomies.author.sitemap: false` keeps the
	// author archives out of sitemap.xml (#503).
	authorSitemapOff bool
	// External sources: .ExternalData / .ExternalDataMeta namespaces plus
	// content-mode CMS imports merged into the site before finalize.
	externalData map[string]interface{}
	externalMeta map[string]externalsource.Metadata
	cmsImports   []*externalsource.CMSImportResult

	// ownedURLs caches content URLs for archive-collision checks (GO-050);
	// built lazily by archiveURLOwner after content is finalized.
	ownedURLs   map[string]string
	engine      engine.Engine // non-Go template engine when configured (GO-007)
	engineTmpls map[string]engine.Template
	sanitizer   *bluemonday.Policy // HTML sanitizer when SanitizeHTML is on (FE-005)

	shortcodeTmpls map[string]*template.Template // parsed shortcode templates, one parse per build (PERF-002)
	// shortcodeBase is an unexecuted clone of the theme set, taken at load time
	// so shortcode templates can be parsed INTO the theme's namespace and reach
	// its partials (#254). html/template refuses to clone a set that has
	// already rendered, and shortcodes are parsed lazily during rendering, so
	// the copy has to be taken here or not at all. It is never executed itself
	// — every shortcode clones it — which is what keeps it clonable all build.
	shortcodeBase     *template.Template
	bracketRes        map[string]bracketShortcodeRes // per-shortcode bracket regexes, compiled once (PERF-006)
	shortcodeFailures []string                       // shortcodes that failed to render (issue #37)
	webStories        storySet                       // this build's web stories (1.8.72)
	storyUsed         atomic.Bool                    // a page got the story presentation (1.9.4)
	linkRewriteKeys   []string                       // link_rewrites prefixes, longest first (LINK-002)
	linkRewriteOnce   sync.Once                      // built on the render pool, so memoize under a Once
	gitOnce           sync.Once                      // guards the single git-log scan (PERF-001)
	crumbMu           sync.Mutex                     // guards crumbURLs (#335)
	crumbURLs         map[string]string              // URL → title of every written document, for breadcrumbs (#335)
	gitRoot           string                         // repo top-level dir for lastmod lookups (PERF-001)
	gitTimes          map[string]time.Time           // repo-relative path → last commit date (PERF-001)
	refCache          map[string]bool                // link-checker target memo (PERF-009)
	siteLoc           *time.Location                 // resolved Timezone; nil = no conversion (I18N-001)
	langLocs          map[string]*time.Location      // per-language zone overrides (I18N-001)

	// mdCache memoizes goldmark conversions keyed by the exact markdown source, so
	// feeds, the search index, JSON output and per-path renders do not re-convert
	// the same content (PERF-004). mdConversions counts REAL conversions and backs
	// the once-per-content acceptance test. Pages render on a worker pool, so both
	// are guarded by mdMu below.
	mdCache       map[string]string
	mdConversions int
	// mdFingerprint describes the renderer for the between-builds cache (#270).
	mdFingerprint markdownFingerprint
	mdLinkWarned  map[string]bool // once-per-(link,lang) missing-translation warnings (i18n §13)
	// renderContentFn is the safeHTML pipeline captured for reuse: it renders raw
	// page Markdown to final HTML so root .Content is rendered, not raw (#127).
	// Set by buildTemplateFuncs, which owns the pageLinks/mdLinkMap it needs.
	renderContentFn func(string) template.HTML

	// mdMu guards mdCache/mdConversions; renderMu guards the other render-time
	// caches (mdLinkWarned, shortcodeTmpls, bracketRes, shortcodeFailures). Both
	// are uncontended in a sequential build and make per-page rendering safe to
	// run on a worker pool (--workers). The expensive markdown conversion happens
	// OUTSIDE mdMu, so only the map get/put is serialized (BUILD-PARALLEL).
	mdMu     sync.Mutex
	renderMu sync.Mutex

	// renderFailures are this build's pages and posts that failed to render,
	// collected from the worker pool and reported once (check_templates, #487).
	renderFailMu   sync.Mutex
	renderFailures []string

	// assetDirs memoizes os.ReadDir per co-located asset directory (PERF-012).
	// A post's SourceDir is its whole category directory, so listing it per post
	// made the directory scan quadratic in the number of posts sharing it — on a
	// 2000-post corpus that single ReadDir was two thirds of the entire build.
	// The listing is immutable for a build, so one scan per directory serves
	// every post in it. assetDirsMu keeps it safe under parallel render.
	assetDirs   map[string][]os.DirEntry
	assetDirsMu sync.Mutex

	// assetNames is assetDirs filtered to the files that could be a page's
	// co-located asset, memoized per directory (#270).
	assetNames   map[string][]string
	assetNamesMu sync.Mutex

	// relatedMddb is the lazily-built client the relatedFromMddb template helper
	// queries; relatedMddbOnce guards its one-time creation (safe under the
	// parallel render). Closed in Generate's teardown (#1.8.16).
	relatedMddb     mddb.MddbClient
	relatedMddbOnce sync.Once

	// aliasRedirects collects frontmatter alias→URL pairs during page/post
	// generation for the _redirects file (GO-063). Pages render on a worker pool
	// (BUILD-PARALLEL), so aliasMu guards the append: unsynchronized, concurrent
	// appends both raced on the slice header and silently dropped entries, which
	// showed up as missing 301s in _redirects (PERF-012 follow-up). The arrival
	// order is still scheduler-dependent, so collectRedirects sorts these before
	// emitting — see sortedRedirects.
	aliasRedirects []RedirectRule
	// aliasStubs are the meta-refresh stub files requested during rendering and
	// written by flushAliasStubs once the real pages exist. aliasMu guards both.
	aliasStubs []aliasStubReq
	aliasMu    sync.Mutex

	// images is the lazily-built processor behind the image* template helpers
	// (audit/images-processing-feature.md). The helpers run on the render pool,
	// so imagesOnce guards the construction.
	images     *images.Processor
	imagesOnce sync.Once

	// sitemapSelf memoizes, per output path, whether a rendered page excludes
	// itself from the sitemap via noindex or a foreign canonical (#78).
	sitemapSelf map[string]bool
	// sitemapWritten lists the sitemap files the build wrote (output-relative),
	// so the link check can resolve their <loc> entries (#495).
	sitemapWritten []string
	sitemapSelfMu  sync.Mutex

	// feedItemsCache memoizes a declared feed's merged items for the `feed`
	// template helper (#91). Feeds are written after rendering, so this is
	// computed on first call; the mutex is because helpers run on the render pool.
	feedItemsCache map[string][]externalsource.FeedItem
	feedItemsMu    sync.Mutex

	// sanitized accumulates the invisible characters removed across the build,
	// so one line reports the whole site rather than one per page (#176).
	// Rendering is concurrent, hence the mutex.
	// dirs remembers output directories already created, so a 2,000-page build
	// does not call MkdirAll 2,000 times on the same tree.
	dirs dirCache

	sanitized      sanitizeCounts
	sanitizedPages int
	// strippedImages counts published images that lost metadata (#176).
	strippedImages int
	sanitizeMu     sync.Mutex
	// emptyCanonicals maps an output-relative HTML file to the self-URL tags it
	// left empty (#247). Written from the render workers, so it is guarded.
	emptyCanonicals map[string]string
	canonicalMu     sync.Mutex
	// staticSitemap holds the verbatim documents that asked to be listed (#255).
	staticSitemap   []staticSitemapEntry
	staticSitemapMu sync.Mutex
	// gitWarnOnce keeps the "git could not date this" notice to one line per
	// build, however many documents it applies to (#260).
	gitWarnOnce sync.Once
	// outputRefsCache is every href/src in every output HTML file, keyed by
	// output-relative path — parsed once per build and shared by the link
	// checker and the site graph, where it used to be parsed by the checker
	// and thrown away (GO-095). Reset at the start of each build.
	outputRefsCache map[string][]string
	outputRefsMu    sync.Mutex
	// outputRefsParses counts the walks, so a test can prove there was one.
	outputRefsParses int
	// profile measures this build when config.Profile asks for it, and is nil
	// otherwise; every method on it accepts a nil receiver (GO-097).
	profile *Profile

	// The documented code API (apidocs.go): the model for api.json, what the
	// extractors could not read, and how many pages it added.
	apiModel       *apimodel.API
	apiDiagnostics []apisource.Diagnostic
	apiPageCount   int
	apiHref        func(id string) string // symbol ID → URL, set by loadAPIDocs
	// resume is the résumé page's URL and published document (resume.go).
	resume *resumeSite

	// postURLs is the set of post URLs, built once (listen.go isPost).
	postURLsOnce sync.Once
	postURLs     map[string]bool
	// components is the site's typed content components, or nil when it has
	// none (GO-093). componentMu guards the per-build bookkeeping beside it:
	// content renders on a worker pool.
	// hooks are the render hooks this site declared (GO-099), or nil.
	hooks *hookSet

	// outputs is the format registry for this build (GO-092).
	outputs *outputRegistry
	// outputCache holds each page's rendered output formats between the
	// <head> asking whether one exists and the file being written (#355).
	outputCache sync.Map
	// viewAlternates holds the <head> links a taxonomy page announces for the
	// formats written beside it, keyed by the HTML's output path (#370).
	viewAlternates sync.Map

	// graph records what this build depended on; prevGraph is the previous
	// build's, and plan is what the two say can be skipped (GO-094). pending
	// is the plan's outputs as a set, or nil for a full build.
	graph     *depgraph.Graph
	prevGraph *depgraph.Graph
	plan      depgraph.Plan
	pending   map[string]bool

	// relationFailures are declared relations naming pages the site does not
	// have, kept for the link check to report under strict (GO-096).
	relationMu       sync.Mutex
	relationFailures []string

	components      *components.Set
	componentMu     sync.Mutex
	componentsUsed  map[string]bool
	componentWarned map[string]bool
	componentErr    error

	// buildTime is read once, when the generator is constructed, and handed to
	// every template as .BuildTime. Rendering never reads a clock, so two pages
	// of one build cannot disagree about when they were built (#186).
	buildTime time.Time

	// publicBefore: the output files the workers' public/ trees land on, as
	// they were before this build wrote anything (#420, worker_public.go).
	publicBefore map[string]stamp

	// claimedFiles: non-HTML files pages wrote through their link:, with
	// what they held after the pages (SR-12, generated_collisions.go).
	claimedFiles map[string]claimedFile
}

// resolveLocations loads the configured IANA zones; unknown names warn and are
// skipped so a typo degrades to the no-conversion default instead of failing
// the build (I18N-001).
func resolveLocations(cfg Config) (*time.Location, map[string]*time.Location) {
	load := func(name, scope string) *time.Location {
		loc, err := time.LoadLocation(name)
		if err != nil {
			fmt.Printf("   ⚠️  Warning: unknown timezone %q for %s — dates left unconverted\n", name, scope)
			return nil
		}
		return loc
	}
	var siteLoc *time.Location
	if cfg.Timezone != "" {
		siteLoc = load(cfg.Timezone, "site")
	}
	langLocs := make(map[string]*time.Location, len(cfg.LanguageTimezones))
	for lang, name := range cfg.LanguageTimezones {
		if loc := load(name, "language "+lang); loc != nil {
			langLocs[lang] = loc
		}
	}
	return siteLoc, langLocs
}

// pageLocation returns the render zone for a page: the per-language override
// wins, then the site timezone, then nil (no conversion).
func (g *Generator) pageLocation(p models.Page) *time.Location {
	if loc, ok := g.langLocs[p.Lang]; ok {
		return loc
	}
	return g.siteLoc
}

// localizePageDates puts the page's Date and Modified into its render zone,
// once. A value written without an offset is the author's local time and keeps
// its wall clock; one with an offset is converted (#514). Without `timezone:`
// nothing changes and the dates stay UTC. The Local flags are cleared, so a
// second pass is only a zone conversion and cannot shift a date twice.
//
// It returns the page's URL as it was before the move when the zone changed
// the calendar day it is published under, "" otherwise (#515).
func (g *Generator) localizePageDates(p *models.Page, pattern string) string {
	loc := g.pageLocation(*p)
	if loc == nil {
		return ""
	}
	before := g.dateURL(*p, pattern)
	p.Date, p.DateLocal = models.InZone(p.Date, p.DateLocal, loc), false
	p.Modified, p.ModifiedLocal = models.InZone(p.Modified, p.ModifiedLocal, loc), false
	if after := g.dateURL(*p, pattern); after != before {
		return before
	}
	return ""
}

// dateURL is the page's URL from its date, as aliasLegacySlug builds one: the
// permalink pattern applied to p's current Date, and no language prefix when
// i18n adds it back at write time.
func (g *Generator) dateURL(p models.Page, pattern string) string {
	if pattern != "" {
		p.PermalinkPath = g.expandPermalink(pattern, p)
	}
	if g.config.I18n.Enabled {
		p.LangPrefix = ""
	}
	return p.GetURL()
}

// aliasMovedDateURLs leaves a redirect at the old URL of every page whose
// published day moved with the timezone fix (#514, #515), unless that address
// now belongs to another page. Pages are matched by pointer into the slices
// finalizeLoadedContent walked.
func (g *Generator) aliasMovedDateURLs(movedFrom map[*models.Page]string) {
	if len(movedFrom) == 0 {
		return
	}
	taken := map[string]bool{}
	for _, list := range [][]models.Page{g.siteData.Pages, g.siteData.Posts} {
		for _, p := range list {
			if g.config.I18n.Enabled {
				p.LangPrefix = ""
			}
			taken[p.GetURL()] = true
		}
	}
	for p, from := range movedFrom {
		if !taken[from] {
			p.Aliases = append(p.Aliases, from)
		}
	}
}

// pageDate converts a content date into the page's configured render zone.
// Zero dates and unconfigured zones pass through untouched (I18N-001).
func (g *Generator) pageDate(p models.Page, t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	if loc := g.pageLocation(p); loc != nil {
		return t.In(loc)
	}
	return t
}

// bracketShortcodeRes holds the three bracket-syntax regexes for one shortcode
// name; compiling them once per build instead of once per page keeps shortcode
// expansion off the render hot path (PERF-006).
type bracketShortcodeRes struct {
	closing   *regexp.Regexp // [name attrs]inner[/name]
	selfAttrs *regexp.Regexp // [name attr="val"]
	simple    *regexp.Regexp // [name]
}

// compileBracketRes builds the bracket-syntax regexes for one shortcode name.
func compileBracketRes(name string) bracketShortcodeRes {
	q := regexp.QuoteMeta(name)
	return bracketShortcodeRes{
		closing:   regexp.MustCompile(`\[` + q + `((?:\s+\w+="[^"]*")*)\]([\s\S]*?)\[/` + q + `\]`),
		selfAttrs: regexp.MustCompile(`\[` + q + `(\s+\w+="[^"]*"(?:\s+\w+="[^"]*")*)\]`),
		simple:    regexp.MustCompile(`\[` + q + `\]`),
	}
}

// New creates a new Generator instance
func New(cfg Config) (*Generator, error) {
	cfg.I18n = cfg.I18n.WithDefaults()
	languages := ssgi18n.Normalize(cfg.Languages, cfg.LanguageConfigs, cfg.LanguageTimezones)
	if err := ssgi18n.Validate(languages, cfg.DefaultLanguage, cfg.I18n); err != nil {
		return nil, err
	}
	// Expanded language timezones feed the existing date-rendering path. Copy
	// the legacy map first so constructing a generator never mutates its caller.
	mergedTZ := make(map[string]string, len(cfg.LanguageTimezones)+len(languages))
	for code, zone := range cfg.LanguageTimezones {
		mergedTZ[code] = zone
	}
	for _, lang := range languages {
		if lang.Timezone != "" {
			mergedTZ[lang.Code] = lang.Timezone
		}
	}
	cfg.LanguageTimezones = mergedTZ
	var catalog *ssgi18n.Catalog
	if cfg.I18n.Enabled {
		var err error
		catalog, err = ssgi18n.LoadCatalog(cfg.I18n.TranslationsDir, languages)
		if err != nil {
			return nil, err
		}
	}
	// Build shortcode map for quick lookup
	scMap := make(map[string]Shortcode)
	bracketRes := make(map[string]bracketShortcodeRes, len(cfg.Shortcodes))
	for _, sc := range cfg.Shortcodes {
		scMap[sc.Name] = sc
		bracketRes[sc.Name] = compileBracketRes(sc.Name)
	}

	// Resolve variables (expand $ENV_VAR references) and export as SSG_* env vars
	cfg.Variables = resolveVariables(cfg.Variables)
	exportVariablesToEnv(cfg.Variables, "SSG")

	siteLoc, langLocs := resolveLocations(cfg) // I18N-001

	return &Generator{
		config: cfg,
		siteData: &models.SiteData{
			Domain:     cfg.Domain,
			Categories: make(map[int]models.Category),
			Media:      make(map[int]models.MediaItem),
			Authors:    make(map[int]models.Author),
			Tags:       make(map[int]models.Category),
		},
		shortcodeMap:   scMap,
		md:             buildMarkdown(cfg),
		sanitizer:      newSanitizer(cfg.SanitizeHTML),
		shortcodeTmpls: make(map[string]*template.Template),
		mdCache:        make(map[string]string),
		bracketRes:     bracketRes,
		refCache:       make(map[string]bool),
		siteLoc:        siteLoc,
		langLocs:       langLocs,
		catalog:        catalog,
		currentLang:    cfg.DefaultLanguage,
		buildTime:      resolveBuildTime(time.Now),
		profile:        NewProfile(cfg.Profile),
	}, nil
}

// newSanitizer returns a bluemonday UGC policy when sanitisation is enabled, else nil
// (FE-005 / SEC-003).
func newSanitizer(enabled bool) *bluemonday.Policy {
	if !enabled {
		return nil
	}
	return bluemonday.UGCPolicy()
}

// buildMarkdown assembles the goldmark renderer from config: tables + footnotes are
// always on (footnotes are a common WP-export artifact, AX-003); auto heading IDs
// back the table of contents (AX-002); Chroma syntax highlighting is added when
// enabled (AX-001). WithUnsafe preserves the SSG contract of rendering author HTML.
func buildMarkdown(cfg Config) goldmark.Markdown { return buildMarkdownWith(cfg, nil) }

// buildMarkdownWith is buildMarkdown with render hooks registered (GO-099).
// A nil set registers nothing, which is what keeps an unhooked build's output
// identical to goldmark's own.
func buildMarkdownWith(cfg Config, hooks *hookSet) goldmark.Markdown {
	exts := []goldmark.Extender{extension.Table, extension.Footnote}
	if cfg.Highlight {
		style := cfg.HighlightStyle
		if style == "" {
			style = "github"
		}
		opts := []highlighting.Option{highlighting.WithStyle(style)}
		if cfg.HighlightLineNumbers {
			opts = append(opts, highlighting.WithFormatOptions(chromahtml.WithLineNumbers(true)))
		}
		exts = append(exts, highlighting.NewHighlighting(opts...))
	}
	return goldmark.New(
		goldmark.WithExtensions(exts...),
		goldmark.WithParserOptions(
			gmparser.WithAutoHeadingID(),
			// Recompute heading ids from the VISIBLE text (issue #26): the
			// built-in generator derives them from the raw source line, so a
			// heading containing a Markdown link leaks the href into its id.
			gmparser.WithASTTransformers(hookTransformers(hooks, cfg.SlugTransliterate)...),
		),
		goldmark.WithRendererOptions(append([]renderer.Option{html.WithUnsafe()}, hookRendererOption(hooks)...)...),
	)
}

// headingIDTransformer fixes the auto ids of headings that CONTAIN markup:
// goldmark derives ids from the raw source line, so
// "### [Ian Zane](/authors/ian-zane/) — Generalist" became
// id="ian-zaneauthorsian-zane--generalist" (issue #26), and a heading wrapped
// in a coloured span became
// id="span-stylecolor-ffff00strongwhy-baby-swimmingstrong" — the tag names and
// attribute values of its own markup (#153). Headings wrapped in <strong>,
// <em>, <a> or a styled <span> are ordinary in CMS content: 15 to 37 of them on
// the front page alone of each of six migrated sites.
//
// Only such headings are recomputed to slugify(visible text) — plain headings
// keep goldmark's ids bit-for-bit, so anchors on pre-1.8.6 sites stay valid. De-duplication spans
// the whole document (kept goldmark ids included). The TOC (AX-002) reads the
// same attribute, so intra-page anchors stay consistent.
//
// With slug_transliterate on (#524) every heading is recomputed, from its text
// with Latin diacritics folded (models.TransliterateLatin, the rule label slugs
// use), because goldmark's own rule drops those letters. The ids stay one rule
// for the whole document: the TOC, heading_anchors and #fragment link checks
// all read this attribute.
type headingIDTransformer struct{ translit bool }

// Transform implements gmparser.ASTTransformer.
func (t headingIDTransformer) Transform(doc *ast.Document, reader text.Reader, _ gmparser.Context) {
	used := map[string]bool{}
	var affected []*ast.Heading
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		h, ok := n.(*ast.Heading)
		if !ok {
			return ast.WalkContinue, nil
		}
		if t.translit || headingHasMarkup(h) {
			affected = append(affected, h)
		} else if v, ok := h.AttributeString("id"); ok {
			if idBytes, ok := v.([]byte); ok {
				used[string(idBytes)] = true // keep goldmark's id, reserve it
			}
		}
		return ast.WalkContinue, nil
	})
	for _, h := range affected {
		text := nodeText(h, reader.Source())
		id := uniqueHeadingID(t.id(text), used)
		h.SetAttributeString("id", []byte(id))
		// 1.8.6 to 1.8.63 slugified these headings instead, so `[1.2.0] - date`
		// was 1-2-0-date. Links to that anchor exist; an empty element keeps
		// them landing on the heading (#310).
		if legacy := slugify(text); headingHasMarkup(h) && legacy != "" && legacy != id && !used[legacy] {
			used[legacy] = true
			anchor := ast.NewString([]byte(`<span id="` + stdhtml.EscapeString(legacy) + `"></span>`))
			anchor.SetCode(true) // written verbatim, not escaped
			h.InsertBefore(h, h.FirstChild(), anchor)
		}
	}
}

// id is the heading id for a visible text under this build's slug rule.
func (t headingIDTransformer) id(text string) string {
	if t.translit {
		text = models.TransliterateLatin(text)
	}
	return plainHeadingID(text)
}

// plainHeadingID derives an id from a heading's visible text with goldmark's
// own rule — the one every plain heading gets: ASCII letters and digits
// lower-cased, spaces, "-" and "_" as "-", everything else dropped. So a
// heading with a link in it gets the id it would have without the link, and
// `## [1.2.0] - 2026-09-30` is 120---2026-09-30, as on GitHub (#310). It
// used to be slugified instead, which kept the dots as dashes.
func plainHeadingID(text string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(text) {
		switch {
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r + 'a' - 'A')
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ', r == '\t', r == '\n', r == '-', r == '_':
			b.WriteByte('-')
		}
	}
	if b.Len() == 0 {
		return "heading"
	}
	return b.String()
}

// uniqueHeadingID suffixes id with -1, -2… until it is unused, as goldmark
// does, and reserves it.
func uniqueHeadingID(id string, used map[string]bool) string {
	base := id
	for i := 1; used[id]; i++ {
		id = fmt.Sprintf("%s-%d", base, i)
	}
	used[id] = true
	return id
}

// headingHasMarkup reports whether a heading contains a node whose raw source
// is not its visible text: a link or image (the id leaks the destination URL)
// or inline HTML (the id leaks tag names and attribute values). Those are
// exactly the headings whose goldmark id is unusable as an anchor.
func headingHasMarkup(h ast.Node) bool {
	found := false
	_ = ast.Walk(h, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n.Kind() {
		case ast.KindLink, ast.KindAutoLink, ast.KindImage, ast.KindRawHTML:
			found = true
			return ast.WalkStop, nil
		}
		return ast.WalkContinue, nil
	})
	return found
}

// resolveVariables replaces values starting with $ with the corresponding environment variable.
// Works recursively for nested maps.
func resolveVariables(vars map[string]interface{}) map[string]interface{} {
	if vars == nil {
		return nil
	}

	resolved := make(map[string]interface{}, len(vars))
	for k, v := range vars {
		switch val := v.(type) {
		case string:
			if strings.HasPrefix(val, "$") {
				envKey := strings.TrimPrefix(val, "$")
				if envVal := os.Getenv(envKey); envVal != "" {
					resolved[k] = envVal
				} else {
					resolved[k] = val // keep original if env var not set
				}
			} else {
				resolved[k] = val
			}
		case map[string]interface{}:
			resolved[k] = resolveVariables(val)
		default:
			resolved[k] = v
		}
	}
	return resolved
}

// exportVariablesToEnv sets each variable as an environment variable with the given prefix.
// Nested maps are flattened using _ as separator (e.g. prefix_KEY_SUBKEY).
func exportVariablesToEnv(vars map[string]interface{}, prefix string) {
	for k, v := range vars {
		envKey := strings.ToUpper(prefix + "_" + k)
		// Replace non-alphanumeric chars with _
		envKey = strings.Map(func(r rune) rune {
			if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
				return r
			}
			return '_'
		}, envKey)

		switch val := v.(type) {
		case map[string]interface{}:
			exportVariablesToEnv(val, strings.ToUpper(prefix+"_"+k))
		case string:
			_ = os.Setenv(envKey, val)
		default:
			_ = os.Setenv(envKey, fmt.Sprintf("%v", val))
		}
	}
}

// Generate performs the full site generation
func (g *Generator) Generate() error {
	started := time.Now() // for the build report's duration; templates see g.buildTime
	// Release the lazily-built related-posts mddb client when the build ends.
	defer g.closeRelatedMddb()
	// Renderings kept for a page's <head> belong to one build (#355).
	g.outputCache.Clear()

	// This build's findings only: a watch-mode rebuild reports the site as it is
	// now, not every page that was ever wrong in this process (#247), and lists
	// the documents this build actually copied (#255).
	g.resetEmptyCanonicals()
	g.resetStaticSitemap()
	g.resetCrumbIndex()
	g.resetOutputRefs()
	g.resetComponents()
	g.resetRenderFailures()
	// The dependency graph is recorded on every build, incremental or not: a
	// graph is only useful if it describes the build that actually ran (GO-094).
	g.startGraph()

	if err := g.checkHookCommands(); err != nil {
		return err
	}
	if err := g.runHooks("pre_build", nil); err != nil {
		return fmt.Errorf("pre_build hook: %w", err)
	}

	if err := g.cleanOutputIfRequested(); err != nil {
		return err
	}
	// Before anything is written: what a worker's public file may replace
	// without it being a clash (#420).
	g.snapshotWorkerPublic()

	if err := g.loadPhase(); err != nil {
		return err
	}

	// Content contracts run before rendering: a malformed page fails the build
	// loudly (strict) instead of shipping broken output (#62).
	if err := g.profile.Measure("Content contracts", g.validateContentSchemas); err != nil {
		return err
	}

	// Resolve [ai …] content shortcodes (cached) before rendering, sequentially,
	// so the ifs guard sees full page context (#1.8.16).
	_ = g.profile.Measure("AI content", func() error { g.resolveAIContent(); return nil })

	// Before rendering, so a template can link each page's MP3.
	if err := g.profile.Measure("Audio", g.generateAudio); err != nil {
		return err
	}
	// Before rendering, so a post can link its story and the hub renders.
	if err := g.profile.Measure("Web stories", g.generateWebStories); err != nil {
		return err
	}
	// Before rendering, so og:image and templates can name each page's card.
	if err := g.profile.Measure("Social cards", g.generateOGCards); err != nil {
		return err
	}

	if err := g.runStep("🏗️  Generating site...", g.generateSite, "generating site"); err != nil {
		return err
	}
	// What pages wrote at file addresses (/robots.txt …), so a generated or
	// static file landing there later is a collision, not a silent loss (SR-12).
	g.snapshotClaimedFiles()

	// Fail here rather than at the end: everything after this only decorates
	// output whose content blocks are already known to be incomplete (issue #37).
	if err := g.shortcodeErrorCheck(); err != nil {
		return err
	}
	// A component call the content got wrong fails here for the same reason a
	// shortcode does: everything after this only decorates output whose
	// content blocks are already known to be incomplete (GO-093).
	if err := g.componentError(); err != nil {
		return err
	}

	if err := g.runStep("📁 Copying assets...", g.copyAssets, "copying assets"); err != nil {
		return err
	}

	if err := g.runStep("📦 Copying static directory...", g.copyStaticDir, "copying static directory"); err != nil {
		return err
	}

	if err := g.profile.Measure("Story assets", g.writeStoryAssets); err != nil {
		return fmt.Errorf("writing story assets: %w", err)
	}
	if err := g.profile.Measure("Sitemap and robots", g.generateSitemapAndRobots); err != nil {
		return err
	}

	if err := g.profile.Measure("llms.txt", g.generateLLMsTxt); err != nil {
		return fmt.Errorf("generating llms.txt: %w", err)
	}

	if err := g.profile.Measure("Route manifest", g.writeRouteManifest); err != nil {
		return fmt.Errorf("writing route manifest: %w", err)
	}

	if err := g.writeAPIModel(); err != nil {
		return fmt.Errorf("writing %s: %w", apiDocsFile, err)
	}

	if err := g.writeResumeJSON(); err != nil {
		return fmt.Errorf("writing %s: %w", resumeJSONName, err)
	}

	if err := g.profile.Measure("Feeds", func() error {
		if err := g.generateDeclaredFeeds(); err != nil {
			return err
		}
		if err := g.generatePodcastFeed(); err != nil {
			return err
		}
		return g.generateFeeds()
	}); err != nil {
		return fmt.Errorf("generating feeds: %w", err)
	}

	if err := g.profile.Measure("Search index", g.generateSearchIndex); err != nil {
		return fmt.Errorf("building search index: %w", err)
	}

	if err := g.runStep("☁️  Generating Cloudflare Pages files...", g.generateCloudflareFiles, "generating Cloudflare files"); err != nil {
		return err
	}

	if err := g.profile.Measure("Web push", g.writeWebPush); err != nil {
		return fmt.Errorf("writing %s: %w", webManifestName, err)
	}

	if err := g.profile.Measure("Assets and checks", g.assetPhase); err != nil {
		return err
	}

	if err := g.checkClaimedFiles(); err != nil {
		return err
	}

	// After the last page and before the hooks, so a post_build hook can read
	// how the build went (#338).
	if err := g.writeBuildReport(started, time.Now); err != nil {
		return fmt.Errorf("writing build report: %w", err)
	}

	if err := g.runHooks("post_build", nil); err != nil {
		return fmt.Errorf("post_build hook: %w", err)
	}

	// Announce new/changed posts to webhook destinations (only with --notify).
	if err := g.sendNotifications(); err != nil {
		return fmt.Errorf("sending notifications: %w", err)
	}

	g.finishGraph()
	return nil
}

// loadPhase runs the input steps of the build. External sources load FIRST so
// content-mode CMS imports can merge into the site before finalize; content,
// data files, taxonomies and templates follow.
func (g *Generator) loadPhase() error {
	if g.config.ExternalSources.Enabled {
		if err := g.runStep("🔌 Loading external sources...", g.loadExternalSources, "loading external sources"); err != nil {
			return err
		}
	}
	if err := g.runStep("🔄 Loading content...", g.loadContent, "loading content"); err != nil {
		return err
	}
	// Before data and taxonomies, so the API pages are pages like any other.
	if err := g.loadAPIDocs(); err != nil {
		return fmt.Errorf("reading code for API docs: %w", err)
	}
	if err := g.loadResume(); err != nil {
		return err
	}
	if err := g.runStep("🗂️  Loading data files...", g.loadData, "loading data files"); err != nil {
		return err
	}
	if err := g.runStep("🏷️  Building taxonomies...", g.buildTaxonomies, "building taxonomies"); err != nil {
		return err
	}
	return g.runStep("📝 Loading templates...", g.loadTemplates, "loading templates")
}

// assetPhase runs the global post-render passes. Per-file HTML transforms
// (SEO, math, relative links, prettify, HTML minify) are applied at render
// time in a single write (PERF-005); only genuinely global passes live here.
func (g *Generator) assetPhase() error {
	// SCSS compiles before bundling so bundles/minify/fingerprint see CSS (ASSET-003).
	if err := g.compileSCSSIfRequested(); err != nil {
		return fmt.Errorf("compiling SCSS: %w", err)
	}
	// Component assets land before bundling and fingerprinting, so they are
	// treated like any other asset the site ships (GO-093).
	if err := g.writeComponentAssets(); err != nil {
		return err
	}
	// Bundling concatenates asset groups before minification/fingerprinting (ASSET-002).
	if err := g.bundleIfRequested(); err != nil {
		return fmt.Errorf("bundling assets: %w", err)
	}
	// CSS/JS minification must run after bundling; HTML was minified at render.
	if err := g.minifyIfRequested(); err != nil {
		return err
	}
	// Fingerprinting is the terminal asset step: it must run after bundling and
	// minification so hashes reflect final byte content (ASSET-001).
	if err := g.fingerprintIfRequested(); err != nil {
		return err
	}
	// After fingerprinting, so hashed names are final, and before the checks,
	// so check_links validates what the host will serve (#306).
	if err := g.applyBasePath(); err != nil {
		return fmt.Errorf("applying base_path: %w", err)
	}
	// Validation runs last, over the final output tree: links (SEO-005), image alt
	// attributes (#75) and page metadata (#76). Each reports everything it finds
	// before the first strict failure returns, so one build surfaces the whole
	// list rather than one problem at a time.
	// What the render pass took out of the finished pages, as one line for the
	// whole build (#176).
	g.reportSanitized()
	g.reportStrippedImages()
	// Unconditional, unlike the checks below: an empty canonical is wrong for
	// every site, so it needs no mode to turn on (#247).
	g.reportEmptyCanonicals()
	// Source-level, and first of the checks: it explains a page that looks
	// wrong in the browser, so it must not be buried under the output checks.
	if err := g.checkMarkupIfRequested(); err != nil {
		return err
	}
	if err := g.checkLinksIfRequested(); err != nil {
		return err
	}
	// After the link check on purpose: both parse every output file, and the
	// parse is shared, so whichever runs first pays for it once (GO-095).
	if err := g.writeSiteGraph(); err != nil {
		return err
	}
	if err := g.checkImagesIfRequested(); err != nil {
		return err
	}
	if err := g.checkMetaIfRequested(); err != nil {
		return err
	}
	if err := g.checkSchemaIfRequested(); err != nil {
		return err
	}
	if err := g.checkACPIfRequested(); err != nil {
		return err
	}
	if err := g.checkUCPIfRequested(); err != nil {
		return err
	}
	if err := g.checkConsentIfRequested(); err != nil {
		return err
	}
	if err := g.checkAPIIfRequested(); err != nil {
		return err
	}
	if err := g.checkOrphansIfRequested(); err != nil {
		return err
	}
	return g.checkRedirectsIfRequested()
}

// hookTimeout bounds every lifecycle hook so a hung command cannot stall the build.
const hookTimeout = 60 * time.Second

// runHooks executes the configured commands for a lifecycle phase (PLAT-001).
// Security: commands come only from trusted local config, are split into argv and
// run WITHOUT a shell, time-limited, and never sourced from content. Build context
// is passed via the environment (SSG_OUTPUT_DIR, SSG_PHASE, plus any extraEnv). A
// non-zero exit is returned so callers can decide whether to fail or warn.
func (g *Generator) runHooks(phase string, extraEnv map[string]string) error {
	for _, cmdline := range g.config.Hooks[phase] {
		fields := strings.Fields(cmdline)
		if len(fields) == 0 {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), hookTimeout)
		// #nosec G204 -- command comes from trusted local config, argv-split, no shell
		cmd := exec.CommandContext(ctx, fields[0], fields[1:]...)
		cmd.Env = append(os.Environ(),
			"SSG_OUTPUT_DIR="+g.config.OutputDir,
			"SSG_PHASE="+phase,
		)
		for k, v := range extraEnv {
			cmd.Env = append(cmd.Env, k+"="+v)
		}
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		err := cmd.Run()
		cancel()
		if err != nil {
			return hookError(cmdline, phase, err)
		}
	}
	return nil
}

// log prints a message if not in quiet mode
func (g *Generator) log(msg string) {
	if !g.config.Quiet {
		fmt.Println(msg)
	}
}

// runStep executes a generation step with logging.
//
// It is also the seam every phase of the build passes through, so it is where
// profiling measures one (GO-097): the step already names itself for the log,
// and that name is what the report needs.
func (g *Generator) runStep(msg string, fn func() error, errContext string) error {
	g.log(msg)
	err := g.profile.Measure(stepName(msg), fn)
	if err != nil {
		return fmt.Errorf("%s: %w", errContext, err)
	}
	return nil
}

// stepName turns a log line into a report row: the leading emoji and the
// trailing ellipsis are for the person watching the build, not for the table.
func stepName(msg string) string {
	name := strings.TrimSpace(msg)
	if i := strings.IndexFunc(name, func(r rune) bool { return r < 0x2000 }); i > 0 {
		name = strings.TrimSpace(name[i:])
	}
	return strings.TrimSuffix(name, "...")
}

// Profile returns this build's measurements, or nil when profiling is off.
// The caller adds the phases that live outside the generator — image
// conversion, archives, deployment — to the same report.
func (g *Generator) Profile() *Profile { return g.profile }

// cleanOutputIfRequested cleans the output directory if configured
func (g *Generator) cleanOutputIfRequested() error {
	if !g.config.Clean {
		return nil
	}
	g.log("🧹 Cleaning output directory...")
	if err := os.RemoveAll(g.config.OutputDir); err != nil {
		return fmt.Errorf("cleaning output: %w", err)
	}
	return nil
}

// generateSitemapAndRobots generates sitemap.xml and robots.txt if enabled
func (g *Generator) generateSitemapAndRobots() error {
	if g.config.SitemapOff && g.config.RobotsOff && g.config.NotFoundOff {
		return nil
	}

	g.log("🗺️  Generating sitemap and robots.txt...")

	if !g.config.SitemapOff {
		if err := g.generateSitemap(); err != nil {
			return fmt.Errorf("generating sitemap: %w", err)
		}
	}
	if !g.config.RobotsOff {
		if err := g.generateRobots(); err != nil {
			return fmt.Errorf("generating robots.txt: %w", err)
		}
	}
	if !g.config.NotFoundOff {
		if err := g.generateNotFound(); err != nil {
			return fmt.Errorf("generating 404.html: %w", err)
		}
	}
	g.warnPrettyURLMismatch()
	return nil
}

// minifyIfRequested minifies CSS/JS assets if configured. It runs after
// bundling; HTML minification happens per file at render time (PERF-005).
func (g *Generator) minifyIfRequested() error {
	if !g.config.MinifyCSS && !g.config.MinifyJS {
		return nil
	}
	g.log("🗜️  Minifying assets...")
	if err := g.minifyAssetsOutput(); err != nil {
		return fmt.Errorf("minifying output: %w", err)
	}
	return nil
}

// minifyAssetsOutput minifies CSS and JS files in the output directory. HTML is
// deliberately excluded — it is minified in memory at render time (PERF-005).
func (g *Generator) minifyAssetsOutput() error {
	return filepath.Walk(g.config.OutputDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		if merr := g.minifyAssetByExt(path); merr != nil {
			return fmt.Errorf("minifying %s: %w", path, merr)
		}
		return nil
	})
}

// minifyAssetByExt minifies one asset file when its type's minification is on.
func (g *Generator) minifyAssetByExt(path string) error {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".css":
		if g.config.MinifyCSS {
			return g.minifyAssetFile(path, minifyCSSFile, minifyCSSLinePreserving)
		}
	case ".js":
		if g.config.MinifyJS {
			return g.minifyAssetFile(path, minifyJSFile, minifyJSLinePreserving)
		}
	}
	return nil
}

// loadContent loads all content from the source directory or mddb
func (g *Generator) loadContent() error {
	// A watch-mode rebuild reuses the generator; last build's skips are not this one's.
	g.skipped = contentSkips{}
	// The configured title, description and palette, before any source loads.
	// A site built from mddb or from content_sources alone never reads
	// metadata.json, and that read used to be the only place they were applied
	// (#440). When metadata.json is read it resolves them again with the config
	// still winning, so the export only fills what the config leaves empty.
	applySiteIdentity(g.siteData, models.Metadata{}, g.config)
	// Check if mddb is enabled
	var err error
	if g.config.Mddb.Enabled {
		err = g.loadContentFromMddb()
	} else {
		err = g.loadContentFromFiles()
	}
	if err != nil {
		return err
	}

	// Extra local Markdown roots (content_sources) join the site next, so a
	// docs/ folder elsewhere in the repository is treated like native content
	// (CONTENT-002).
	if err := g.loadExtraContentSources(); err != nil {
		return err
	}
	if err := g.reportSkippedContent(); err != nil {
		return err
	}
	g.reportInvalidDates()

	// Content-mode CMS imports join the site before finalize so they get the
	// same URL/translation/taxonomy treatment as native content.
	g.mergeCMSContent()

	// The site's declared social identity, over whatever a migration recorded.
	// Here rather than beside the metadata.json read, because a site that has no
	// metadata.json never reaches that code at all — and a site built from
	// scratch is exactly the one that needs to declare a default card (#264).
	g.applyConfiguredMarketing()

	return g.finalizeLoadedContent()
}

// finalizeLoadedContent computes derived per-page fields once, for every content
// source: reading stats (BLOG-006) and configured permalink paths (SEO-001).
// Runs after metadata is loaded so category slugs are resolvable.
func (g *Generator) finalizeLoadedContent() error {
	languages := ssgi18n.Normalize(g.config.Languages, g.config.LanguageConfigs, g.config.LanguageTimezones)
	g.siteData.Languages = languages
	g.siteData.DefaultLanguage = g.config.DefaultLanguage
	// A section-assigned language that names something `languages:` does not
	// declare is reported once here, not once per file under it (#182).
	g.warnUnconfiguredSectionLanguages(languages)
	movedFrom := map[*models.Page]string{}
	finalize := func(pages []models.Page, defaultType string) {
		for i := range pages {
			// Precedence: the page's own `lang:` first, then the section it sits
			// in, then default_language. A per-file declaration is the most
			// specific statement anyone made and must win (#182). This runs
			// before translation grouping, LangPrefix and hreflang, so a
			// section-assigned language reaches all of them.
			if pages[i].Lang == "" {
				pages[i].Lang = g.sectionLanguage(pages[i])
			}
			if g.config.I18n.Enabled && pages[i].Lang == "" {
				pages[i].Lang = g.config.DefaultLanguage
			}
			if lang, ok := ssgi18n.Language(languages, pages[i].Lang); ok {
				pages[i].Locale = lang.Locale
			} else if g.config.I18n.Enabled {
				// Validation below turns this into a descriptive build error/warning.
				pages[i].Locale = pages[i].Lang
			}
			if g.config.I18n.Enabled && pages[i].TranslationKey == "" {
				pages[i].TranslationKey = generatedTranslationKey(pages[i])
			}
			pages[i].ComputeReadingStats()
			if g.config.Math {
				pages[i].HasMath = containsMath(pages[i].Content)
			}
			// Language prefix for non-default languages (PLAT-005).
			if g.config.I18n.Enabled {
				pages[i].LangPrefix = ssgi18n.Prefix(pages[i].Lang, g.config.DefaultLanguage, g.config.I18n)
			} else if len(g.config.Languages) > 0 && pages[i].Lang != "" && pages[i].Lang != g.config.DefaultLanguage {
				pages[i].LangPrefix = pages[i].Lang
			}
			typ := pages[i].Type
			if typ == "" {
				typ = defaultType
			}
			pattern := g.config.Permalinks[typ]
			// After the language is final, because the zone may be per language.
			// Before the URL is computed, so the default /yyyy/mm/dd/ path, the
			// permalink tokens and the date archives all see the same calendar
			// day (#514, #515). Pages whose URL moved are remembered for aliases.
			if moved := g.localizePageDates(&pages[i], pattern); moved != "" {
				movedFrom[&pages[i]] = moved
			}
			if pattern != "" {
				pages[i].PermalinkPath = g.expandPermalink(pattern, pages[i])
			}
			g.aliasLegacySlug(&pages[i], g.config.Permalinks[typ])
		}
	}
	finalize(g.siteData.Pages, "page")
	finalize(g.siteData.Posts, "post")
	g.aliasMovedDateURLs(movedFrom)
	g.computeSeriesLinks()
	g.computeTranslations()
	// Relations and versions need every page loaded, because both are about
	// pages knowing each other (GO-096).
	g.applyDimensions()
	// With the content loaded, the graph knows what this build reads and can
	// say what a change since the last one can have affected (GO-094).
	g.recordContentInputs()
	g.planIncremental()
	g.pending = g.incrementalOutputs()
	if err := g.checkHiddenFrontPage(); err != nil {
		return err
	}
	if !g.config.I18n.Enabled {
		// i18n has a stricter check of its own below, aliases and root included.
		return g.detectPathCollisions()
	}
	if err := g.validateI18nContent(languages); err != nil {
		return err
	}
	return g.detectContentCollisions()
}

func generatedTranslationKey(p models.Page) string {
	name := strings.TrimSuffix(filepath.ToSlash(p.SourceFile), filepath.Ext(p.SourceFile))
	name = regexp.MustCompile(`(?i)[._-](?:[a-z]{2}(?:-[A-Z]{2})?)$`).ReplaceAllString(name, "")
	if name == "" {
		name = p.Slug
	}
	return strings.ToLower(name)
}

func (g *Generator) validateI18nContent(languages []ssgi18n.LanguageConfig) error {
	known := map[string]bool{}
	for _, l := range languages {
		known[l.Code] = true
	}
	seen := map[string]string{}
	all := append(append([]models.Page{}, g.siteData.Pages...), g.siteData.Posts...)
	for _, p := range all {
		if !known[p.Lang] {
			msg := fmt.Sprintf("content %q uses unconfigured language %q", p.SourceFile, p.Lang)
			if g.config.I18n.InvalidLanguage == "warn" {
				fmt.Printf("   ⚠️  %s\n", msg)
				continue
			}
			return fmt.Errorf("%s", msg)
		}
		key := p.TranslationKey + "\x00" + p.Lang
		if previous, ok := seen[key]; ok {
			msg := fmt.Sprintf("duplicate translation key %q for language %q (%s and %s)", p.TranslationKey, p.Lang, previous, p.SourceFile)
			if g.config.I18n.DuplicateTranslation == "warn" {
				fmt.Printf("   ⚠️  %s\n", msg)
				continue
			}
			return fmt.Errorf("%s", msg)
		}
		seen[key] = p.SourceFile
	}
	return nil
}

func (g *Generator) detectContentCollisions() error {
	seen := map[string]string{}
	all := append(append([]models.Page{}, g.siteData.Pages...), g.siteData.Posts...)
	for _, p := range all {
		path := p.GetOutputPath()
		if previous, ok := seen[path]; ok {
			hint := ""
			if isRootOutputPath(path) {
				// link: is never language-prefixed, so two languages' link: "/"
				// meet at the site root (#319).
				hint = ` — each language's front page names its own root: link: "/en/", link: "/pl/"`
			}
			return fmt.Errorf("i18n output collision at %q between %s and %s%s", path, previous, p.SourceFile, hint)
		}
		seen[path] = p.SourceFile
		for _, alias := range p.Aliases {
			rel := models.SanitizeRelPath(alias)
			if p.LangPrefix != "" {
				rel = models.SanitizeRelPath(p.LangPrefix + "/" + rel)
			}
			if previous, ok := seen[rel]; ok {
				return fmt.Errorf("i18n output collision at alias %q between %s and %s", rel, previous, p.SourceFile)
			}
			seen[rel] = p.SourceFile
		}
	}
	return nil
}

// translationsFor returns the language variants of a page (PLAT-005).
func (g *Generator) translationsFor(p models.Page) []Translation {
	if g.translations == nil {
		return nil
	}
	key := strings.ToLower(p.Slug)
	if g.config.I18n.Enabled {
		key = p.TranslationKey
	}
	return g.translations[key]
}

// hreflangTags builds <link rel="alternate" hreflang> markup for a page's
// translations, including x-default for the default language (PLAT-005). Returns
// safe HTML for direct inclusion in <head>; empty when there is nothing to link.
func (g *Generator) hreflangTags(p models.Page) template.HTML {
	return g.hreflangHTML(g.translationsFor(p))
}

// hreflangHTML renders alternate links for a group of language variants,
// with x-default on the default language's (or the default-language root).
func (g *Generator) hreflangHTML(trs []Translation) template.HTML {
	if len(trs) < 2 {
		return ""
	}
	domain := stdhtml.EscapeString(g.config.Domain)
	var b strings.Builder
	hasDefault := false
	for _, t := range trs {
		lang := stdhtml.EscapeString(t.Lang)
		href := httpsScheme + domain + stdhtml.EscapeString(t.URL)
		fmt.Fprintf(&b, `<link rel="alternate" hreflang="%s" href="%s">`+"\n", lang, href)
		if t.IsDefault {
			hasDefault = true
			fmt.Fprintf(&b, `<link rel="alternate" hreflang="x-default" href="%s">`+"\n", href)
		}
	}
	if !hasDefault {
		// No default-language variant in this group: x-default points at the
		// default-language site root instead (i18n §9).
		root := httpsScheme + domain + stdhtml.EscapeString(g.languageURL(g.config.DefaultLanguage))
		fmt.Fprintf(&b, `<link rel="alternate" hreflang="x-default" href="%s">`+"\n", root)
	}
	return template.HTML(b.String()) // #nosec G203 -- values are HTML-escaped above
}

// Translation is one language variant of a page for language switchers / hreflang.
type Translation struct {
	Lang      string
	Locale    string
	Title     string
	URL       string
	Canonical string
	IsCurrent bool
	IsDefault bool
}

// computeTranslations groups pages/posts that share a slug across languages so
// templates can render a language switcher and hreflang alternates (PLAT-005).
func (g *Generator) computeTranslations() {
	if len(g.config.Languages) == 0 {
		return
	}
	g.translations = make(map[string][]Translation)
	add := func(pages []models.Page) {
		for i := range pages {
			key := strings.ToLower(pages[i].Slug)
			if g.config.I18n.Enabled {
				key = pages[i].TranslationKey
			}
			g.translations[key] = append(g.translations[key], Translation{
				Lang:      pages[i].Lang,
				Locale:    pages[i].Locale,
				Title:     pages[i].Title,
				URL:       pages[i].GetURL(),
				Canonical: g.servedCanonical(pages[i]),
				IsDefault: pages[i].Lang == g.config.DefaultLanguage || pages[i].Lang == "",
			})
		}
	}
	add(g.siteData.Pages)
	add(g.siteData.Posts)
	if g.config.I18n.Enabled {
		attach := func(pages []models.Page) {
			for i := range pages {
				for _, tr := range g.translationsFor(pages[i]) {
					pages[i].Translations = append(pages[i].Translations, models.TranslationLink{Lang: tr.Lang, Locale: tr.Locale, Title: tr.Title, URL: tr.URL, Canonical: tr.Canonical, IsCurrent: tr.Lang == pages[i].Lang})
				}
			}
		}
		attach(g.siteData.Pages)
		attach(g.siteData.Posts)
	}
}

// computeSeriesLinks fills SeriesPrev/Next for every post that belongs to a series
// (AX-005). Posts within a series are ordered by date ascending; the first has no
// previous and the last has no next.
func (g *Generator) computeSeriesLinks() {
	groups := make(map[string][]int) // series name → indices into Posts
	for i := range g.siteData.Posts {
		if s := g.siteData.Posts[i].Series; s != "" {
			groups[s] = append(groups[s], i)
		}
	}
	for _, idx := range groups {
		sort.SliceStable(idx, func(a, b int) bool {
			return g.siteData.Posts[idx[a]].Date.Before(g.siteData.Posts[idx[b]].Date)
		})
		for pos, i := range idx {
			if pos > 0 {
				prev := &g.siteData.Posts[idx[pos-1]]
				g.siteData.Posts[i].SeriesPrevURL = prev.GetURL()
				g.siteData.Posts[i].SeriesPrevTitle = prev.Title
			}
			if pos < len(idx)-1 {
				next := &g.siteData.Posts[idx[pos+1]]
				g.siteData.Posts[i].SeriesNextURL = next.GetURL()
				g.siteData.Posts[i].SeriesNextTitle = next.Title
			}
		}
	}
}

// sortPostsByDate returns a copy of posts sorted newest-first — the single sort
// used by every listing, from the loaded post set down to each archive
// (BLOG-001). Calling it once at load time is what keeps the front page and the
// archives in one order: they used to reach the list by different paths, and a
// pinned post led the archives while standing sixth on the front page (#155).
func sortPostsByDate(posts []models.Page) []models.Page {
	out := append([]models.Page(nil), posts...)
	// Pinned posts first, then everything by date (#155). WordPress lets an
	// editor pin a post to the top of the blog and the export carries the flag;
	// sorting by date alone put it wherever its date fell — sixth of ten on the
	// site that reported it, while the source showed it first. A stable sort
	// keeps the pinned ones in their own date order among themselves.
	sort.SliceStable(out, func(a, b int) bool {
		if out[a].Sticky != out[b].Sticky {
			return out[a].Sticky
		}
		return out[a].Date.After(out[b].Date)
	})
	return out
}

// sortPostsChronologically returns a copy sorted newest-first by date alone,
// ignoring pinning. A feed is a record of what was published when: WordPress
// applies stickiness to the blog query and not to /feed/, and a pinned older
// post at the top of an Atom feed resurfaces in subscribers' readers as though
// it were new (#155).
func sortPostsChronologically(posts []models.Page) []models.Page {
	out := append([]models.Page(nil), posts...)
	sort.SliceStable(out, func(a, b int) bool { return out[a].Date.After(out[b].Date) })
	return out
}

// renderArchive is the shared collection renderer (BLOG-001): it writes one archive
// listing to /{kind}/{slug}/index.html using primaryTmpl (falling back to
// category.html), with a context compatible with the category/series templates.
// ascending controls order (series read forward; tag/author/category newest-first).
func (g *Generator) renderArchive(kind, name, slug string, posts []models.Page, primaryTmpl string, ascending bool) error {
	slug = models.SanitizeRelPath(slug)
	if slug == "" {
		return nil
	}
	// Explicit content wins: a page/post/alias that already owns /kind/slug/
	// (e.g. a hand-written /author/ian-zane/ profile) suppresses the
	// auto-generated archive instead of being silently overwritten (GO-050).
	if owner, taken := g.archiveURLOwner(kind, slug); taken {
		fmt.Printf("   ⚠️  Skipping auto %s archive /%s/%s/: %s already owns that URL\n", kind, kind, slug, owner)
		return nil
	}
	ordered := sortPostsByDate(posts)
	if ascending {
		for i, j := 0, len(ordered)-1; i < j; i, j = i+1, j-1 {
			ordered[i], ordered[j] = ordered[j], ordered[i]
		}
	}
	data := g.archiveData(kind, name, models.Category{Name: name, Slug: slug},
		ordered, singlePagePager(len(ordered)), g.currentLang, kind+"/"+slug)
	outputPath := filepath.Join(g.config.OutputDir, kind, slug, indexHTMLName)
	if err := g.ensureWithinOutput(outputPath); err != nil {
		fmt.Printf("   ⚠️  Skipping %s %q with unsafe slug: %v\n", kind, name, err)
		return nil
	}
	if err := g.ensureParent(outputPath); err != nil {
		return err
	}
	// A define-shell template (file present, body empty — GO-051) would render
	// a blank archive; treat it as absent so the category.html fallback applies.
	if !g.hasTemplate(primaryTmpl) {
		primaryTmpl = categoryHTMLName
	}
	if err := g.renderTemplate(primaryTmpl, outputPath, data); err != nil {
		if err := g.renderTemplate(categoryHTMLName, outputPath, data); err != nil {
			fmt.Printf("   ⚠️  Failed to generate %s %s: %v\n", kind, name, err)
		}
	}
	return nil
}

// generateSeries renders a landing page per series at /series/{slug}/ (AX-005),
// consuming the shared collection renderer, and returns the series→slug map for
// the sitemap.
//
// It returned nothing until #261, which is why series archives were written and
// linked and then reached no sitemap at all: the registry skips folded built-ins
// (they are meant to be listed by their legacy loop) and series had no legacy
// loop to skip to. The map is the thing that was missing, not the loop.
//
// Only a written archive enters it, the rule #228 set: a slug that cannot be
// formed, or a URL an explicit page already owns (GO-050), is skipped here
// rather than advertised.
func (g *Generator) generateSeries() (map[string]string, error) {
	groups := make(map[string][]models.Page)
	for _, post := range g.siteData.Posts {
		if post.Series != "" {
			groups[post.Series] = append(groups[post.Series], post)
		}
	}
	slugs := make(map[string]string, len(groups))
	for _, name := range sortedKeys(groups) {
		slug := g.labelSlug(name)
		if slug == "" {
			continue
		}
		if owner, taken := g.archiveURLOwner("series", slug); taken {
			fmt.Printf("   ⚠️  Skipping auto series archive /series/%s/: %s already owns that URL\n", slug, owner)
			continue
		}
		slugs[name] = slug
		if err := g.renderArchive("series", name, slug, groups[name], seriesHTMLName, true); err != nil {
			return nil, err
		}
	}
	return slugs, nil
}

// generateTags renders a listing per tag at /tag/{slug}/ using tag.html (fallback
// category.html), and returns the tag→slug map for the sitemap (BLOG-004).
func (g *Generator) generateTags() (map[string]string, error) {
	groups := make(map[string][]models.Page)
	for _, post := range g.siteData.Posts {
		for _, tag := range post.Tags {
			groups[tag] = append(groups[tag], post)
		}
	}
	slugs := make(map[string]string, len(groups))
	for _, name := range sortedKeys(groups) {
		// Canonical export slugs apply ONLY to tags resolved from numeric ids
		// (issue #27); hand-written names keep their historical derived slugs,
		// so pre-1.8.6 tag URLs never change.
		slug := g.siteData.TagSlugs[strings.ToLower(name)]
		if slug == "" {
			slug = g.labelSlug(name)
		}
		if owner, taken := g.archiveURLOwner("tag", slug); taken {
			// Suppressed archives stay out of the sitemap/feed slug map (GO-050).
			fmt.Printf("   ⚠️  Skipping auto tag archive /tag/%s/: %s already owns that URL\n", slug, owner)
			continue
		}
		slugs[name] = slug
		if err := g.renderArchive("tag", name, slug, groups[name], tagHTMLName, false); err != nil {
			return nil, err
		}
	}
	return slugs, nil
}

// generateAuthors renders a listing per author at /author/{slug}/ using author.html
// (fallback category.html), and returns the author→slug map for the sitemap (BLOG-005).
func (g *Generator) generateAuthors() (map[string]string, error) {
	groups := make(map[int][]models.Page)
	for _, post := range g.siteData.Posts {
		if post.Author != 0 {
			groups[post.Author] = append(groups[post.Author], post)
		}
	}
	slugs := make(map[string]string)
	ids := make([]int, 0, len(groups))
	for id := range groups {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	for _, id := range ids {
		name, slug := g.authorNameSlug(id)
		if slug == "" {
			continue
		}
		if owner, taken := g.archiveURLOwner("author", slug); taken {
			// Suppressed archives stay out of the sitemap slug map (GO-050).
			fmt.Printf("   ⚠️  Skipping auto author archive /author/%s/: %s already owns that URL\n", slug, owner)
			continue
		}
		slugs[slug] = slug
		if err := g.renderArchive("author", name, slug, groups[id], authorHTMLName, false); err != nil {
			return nil, err
		}
	}
	return slugs, nil
}

// authorNameSlug resolves an author ID to a display name and URL slug (BLOG-005).
func (g *Generator) authorNameSlug(id int) (name, slug string) {
	if a, ok := g.siteData.Authors[id]; ok {
		name = a.Name
		if a.Slug != "" {
			return name, g.labelSlug(a.Slug)
		}
		return name, g.labelSlug(a.Name)
	}
	return fmt.Sprintf("author-%d", id), fmt.Sprintf("author-%d", id)
}

// sortedKeys returns the map keys sorted for deterministic output.
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// slugify converts an arbitrary label into a URL-safe slug (lowercase, spaces and
// punctuation → hyphens), used for series/tag names (AX-005). Label slugs go
// through g.labelSlug, which honours slug_transliterate (#426); this plain
// form remains for the legacy heading anchors (#310), which must not move.
//
// The rule lives in models so the external-source mapper can produce the same
// slugs from records that the generator produces from content (GO-098) — one
// definition, because two would eventually disagree about a URL.
func slugify(s string) string { return models.Slugify(s) }

// mathDelimiterRe detects display math ($$…$$) or fenced ```math blocks (AX-004).
var mathDelimiterRe = regexp.MustCompile("(?s)\\$\\$.+?\\$\\$|```math")

// containsMath reports whether content carries math that KaTeX should render.
func containsMath(content string) bool {
	return mathDelimiterRe.MatchString(content)
}

// expandPermalink expands a permalink pattern into a sanitized relative path
// using the tokens :year :month :day :slug :category (SEO-001). Empty date
// segments collapse cleanly; the result is always confined to the output root.
func (g *Generator) expandPermalink(pattern string, p models.Page) string {
	// Date tokens honour the configured timezone so URLs match the site's
	// local calendar, not the build host's or UTC (I18N-001).
	date := g.pageDate(p, p.Date)
	repl := strings.NewReplacer(
		":year", fmt.Sprintf("%04d", date.Year()),
		":month", fmt.Sprintf("%02d", int(date.Month())),
		":day", fmt.Sprintf("%02d", date.Day()),
		":slug", p.Slug,
		":category", g.permalinkCategorySlug(p),
	)
	return models.SanitizeRelPath(repl.Replace(pattern))
}

// permalinkCategorySlug resolves the :category token: the frontmatter category
// string wins, else the first resolved category's slug, else "uncategorized".
func (g *Generator) permalinkCategorySlug(p models.Page) string {
	if p.Category != "" {
		return p.Category
	}
	for _, id := range p.Categories {
		if cat, ok := g.siteData.Categories[id]; ok && cat.Slug != "" {
			return cat.Slug
		}
	}
	return "uncategorized"
}

// normalizeSlug returns the slug to use for a page.
// If slug is set in frontmatter it is used as-is.
// Otherwise it is derived from the source filename (without .md extension).
// Casing: lowercased by default; preserved when PreserveSlugCase is true.
func (g *Generator) normalizeSlug(slug, filename string) string {
	if slug != "" {
		if g.config.PreserveSlugCase {
			return slug
		}
		return strings.ToLower(slug)
	}
	// Derive from filename
	base := strings.TrimSuffix(filename, filepath.Ext(filename))
	if g.config.PreserveSlugCase {
		return base
	}
	return strings.ToLower(base)
}

// pagesPath returns the configured pages subdirectory name, defaulting to "pages"
func (g *Generator) pagesPath() string {
	if g.config.PagesPath != "" {
		return g.config.PagesPath
	}
	return "pages"
}

// postsPath returns the configured posts subdirectory name, defaulting to "posts"
func (g *Generator) postsPath() string {
	if g.config.PostsPath != "" {
		return g.config.PostsPath
	}
	return "posts"
}

// loadContentFromFiles loads content from the local filesystem
func (g *Generator) loadContentFromFiles() error {
	// A site may consist of content_sources alone: with no primary source there
	// is no source tree to read, and metadata.json is not required (CONTENT-002).
	if g.config.Source == "" && len(g.config.ContentSources) > 0 {
		return nil
	}
	sourcePath := filepath.Join(g.config.ContentDir, g.config.Source)
	if err := sourceDirError(sourcePath); err != nil {
		return err
	}

	// Load metadata.json
	metadataPath := filepath.Join(sourcePath, "metadata.json")
	if err := g.loadMetadata(metadataPath); err != nil {
		return fmt.Errorf("loading metadata: %w", err)
	}

	// Load pages
	pagesPath := filepath.Join(sourcePath, g.pagesPath())
	pages, err := g.loadMarkdownDir(pagesPath)
	if err != nil {
		return fmt.Errorf("loading pages: %w", err)
	}
	// Set page format for pages
	for i := range pages {
		pages[i].PageFormat = g.config.PageFormat
	}
	g.siteData.Pages = pages

	// Load posts
	postsPath := filepath.Join(sourcePath, g.postsPath())
	posts, err := g.loadPostsDir(postsPath)
	if err != nil {
		return fmt.Errorf("loading posts: %w", err)
	}

	// Set URL format and page format for posts based on config
	for i := range posts {
		posts[i].URLFormat = g.config.PostURLFormat
		posts[i].PageFormat = g.config.PageFormat
	}

	// One sort for the whole site: the front page and .Site.Posts read this
	// order directly, so it has to be the same one the archives use (#155).
	g.siteData.Posts = sortPostsByDate(posts)

	// Resolve flexible author/category fields (string → ID lookup)
	g.siteData.ResolveFlexibleFields()

	g.logContentStats()
	// Markdown the build read nothing of. A count of pages and posts beside a
	// directory of documents that produced none is a silence worth ending (#168).
	g.reportUnreadContent(sourcePath)

	return nil
}

// loadContentFromMddb loads content from mddb server
func (g *Generator) loadContentFromMddb() error {
	client, err := mddb.NewMddbClient(mddb.ClientConfig{
		URL:       g.config.Mddb.URL,
		Protocol:  g.config.Mddb.Protocol,
		APIKey:    g.config.Mddb.APIKey,
		Timeout:   g.config.Mddb.Timeout,
		BatchSize: g.config.Mddb.BatchSize,
		AllowHTTP: g.config.Mddb.AllowHTTP,
	})
	if err != nil {
		return fmt.Errorf("creating mddb client: %w", err)
	}
	// A fresh client is created on every Generate(); close it so watch-mode
	// rebuilds do not leak gRPC connections/goroutines (GO-005).
	defer func() { _ = client.Close() }()

	// Check server health
	if err := client.Health(); err != nil {
		return fmt.Errorf("mddb server not available: %w", err)
	}

	g.log("   🔗 Connected to mddb server")

	if err := g.loadMddbSources(client); err != nil {
		return err
	}

	// Load metadata (categories, media, users) from mddb. Every collection is
	// optional and a missing one is only a warning, so this cannot fail.
	_ = g.loadMetadataFromMddb(client)

	// Resolve flexible author/category fields (string → ID lookup)
	g.siteData.ResolveFlexibleFields()

	g.logContentStats()

	return nil
}

// loadMetadataFromMddb loads categories, media, and users from mddb
func (g *Generator) loadMetadataFromMddb(client mddb.MddbClient) error {
	// Load categories
	// Batch size 0 → the client's configured default (PERF-010).
	catDocs, err := client.GetAll("categories", g.config.Mddb.Lang, 0)
	if err != nil {
		// Categories collection might not exist - not critical
		g.log("   ⚠️  Warning: could not load categories from mddb")
	} else {
		for _, doc := range catDocs {
			cat := extractCategoryFromDoc(doc)
			g.siteData.Categories[cat.ID] = cat
		}
	}

	// Load media
	mediaDocs, err := client.GetAll("media", g.config.Mddb.Lang, 0)
	if err != nil {
		// Media collection might not exist - not critical
		g.log("   ⚠️  Warning: could not load media from mddb")
	} else {
		for _, doc := range mediaDocs {
			media := extractMediaFromDoc(doc)
			g.siteData.Media[media.ID] = media
		}
	}

	// Load users/authors
	userDocs, err := client.GetAll("users", g.config.Mddb.Lang, 0)
	if err != nil {
		// Users collection might not exist - not critical
		g.log("   ⚠️  Warning: could not load users from mddb")
	} else {
		for _, doc := range userDocs {
			author := extractAuthorFromDoc(doc)
			g.siteData.Authors[author.ID] = author
		}
	}

	return nil
}

// extractCategoryFromDoc extracts Category from an mddb Document.
// Delegates to the shared mddb extractor to avoid duplicated logic (DRY, GO-010).
func extractCategoryFromDoc(doc mddb.Document) models.Category {
	return mddb.ExtractCategory(doc)
}

// extractMediaFromDoc extracts MediaItem (including media_details) from an mddb
// Document. Delegates to the shared mddb extractor so the generator always gets
// media_details populated (GO-006) without duplicating the logic (GO-010).
func extractMediaFromDoc(doc mddb.Document) models.MediaItem {
	return mddb.ExtractMedia(doc)
}

// extractAuthorFromDoc extracts Author from an mddb Document.
// Delegates to the shared mddb extractor to avoid duplicated logic (DRY, GO-010).
func extractAuthorFromDoc(doc mddb.Document) models.Author {
	return mddb.ExtractAuthor(doc)
}

// logContentStats prints content loading statistics. Silent under Quiet, like
// every other line of a build — these four were the only ones that were not,
// which made "only exit codes" untrue for anyone capturing stdout (#194).
func (g *Generator) logContentStats() {
	if g.config.Quiet {
		return
	}
	fmt.Printf("   📄 Loaded %d pages\n", len(g.siteData.Pages))
	fmt.Printf("   📝 Loaded %d posts\n", len(g.siteData.Posts))
	fmt.Printf("   📁 Loaded %d categories\n", len(g.siteData.Categories))
	fmt.Printf("   🖼️  Loaded %d media items\n", len(g.siteData.Media))
}

// loadMetadata loads the metadata.json file
func (g *Generator) loadMetadata(path string) error {
	metadata, err := g.readMetadata(path)
	if err != nil {
		return err
	}

	for _, cat := range metadata.Categories {
		g.siteData.Categories[cat.ID] = cat
	}

	for _, media := range metadata.Media {
		g.siteData.Media[media.ID] = media
	}

	for _, author := range metadata.Users {
		g.siteData.Authors[author.ID] = author
	}

	for _, tag := range metadata.Tags {
		g.siteData.Tags[tag.ID] = tag // numeric-tag-id resolution (issue #27)
	}

	// The site's own wiring, as found by the exporter's crawl: it belongs to
	// the site, not to any page, so it lands on SiteData for templates and the
	// SEO head. A metadata.json without these blocks simply leaves them empty.
	if !metadata.Marketing.Empty() {
		g.siteData.Marketing = metadata.Marketing
	}
	if len(metadata.Analytics) > 0 {
		g.siteData.Analytics = metadata.Analytics
	}
	// What the site declares wins over what a migration found: the config is
	// the owner speaking, metadata.json is a crawl reporting (FE-001).
	for vendor, id := range g.config.AnalyticsIDs {
		if g.siteData.Analytics == nil {
			g.siteData.Analytics = map[string]string{}
		}
		if strings.TrimSpace(id) != "" {
			g.siteData.Analytics[vendor] = id
		}
	}
	// Navigation as the source site arranged it: keyed by theme location and
	// by slug, with each menu's items already nested and ordered (#132).
	if len(metadata.Menus) > 0 {
		g.siteData.Menus = models.MenusByLocation(metadata.Menus)
		g.log(fmt.Sprintf("   🧭 Loaded %d navigation menu(s)", len(metadata.Menus)))
	}
	// The content types the source registered, and — the part no export can
	// derive from the documents — whether each served an archive at its own
	// section (#165).
	if len(metadata.CustomTypes) > 0 {
		g.siteData.CustomTypes = metadata.CustomTypes
	}
	// The source site's own name, tagline and palette. Configuration always
	// wins — the export is the fallback for a project whose config has not been
	// filled in yet, which is every project the moment a migration finishes
	// (#128).
	applySiteIdentity(g.siteData, metadata, g.config)
	g.loadComments(filepath.Join(filepath.Dir(path), "comments.json"))
	if s := marketingSummary(g.siteData.Marketing, g.siteData.Analytics, g.analyticsIDs()); s != "" {
		g.log("   🎯 Site metadata: " + s)
	}

	return nil
}

// loadMarkdownDir loads all markdown files from a directory (recursively)
func (g *Generator) loadMarkdownDir(dir string) ([]models.Page, error) {
	var pages []models.Page

	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return pages, nil
		}
		return nil, err
	}

	for _, entry := range entries {
		entryPath := filepath.Join(dir, entry.Name())

		if entry.IsDir() {
			// Recursively load subdirectories
			subPages, err := g.loadMarkdownDir(entryPath)
			if err != nil {
				fmt.Printf("   ⚠️  Warning: failed to load subdirectory %s: %v\n", entry.Name(), err)
				continue
			}
			pages = append(pages, subPages...)
			continue
		}

		if page, ok := g.loadMarkdownEntry(dir, entry); ok {
			pages = append(pages, page)
		}
	}

	return pages, nil
}

// loadMarkdownFiles reads the Markdown among entries, which belong to dir, and
// does not descend. loadPostsDir walks the subdirectories itself, so the
// recursive form would load every post twice (#211).
//
// The entries are passed in rather than read again: the caller has just listed
// this directory, so a second read could only fail in ways the first already
// would have — an error branch no caller could reach.
func (g *Generator) loadMarkdownFiles(dir string, entries []os.DirEntry) []models.Page {
	var pages []models.Page
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if page, ok := g.loadMarkdownEntry(dir, entry); ok {
			pages = append(pages, page)
		}
	}
	return pages
}

// loadMarkdownEntry parses one file into a page, or reports that it is not one.
//
// Extracted so the recursive walk and the flat read share it exactly: two
// copies of "which files count and what happens to them" is how the two paths
// would drift, and the drift is what #211 was.
func (g *Generator) loadMarkdownEntry(dir string, entry os.DirEntry) (models.Page, bool) {
	{
		entryPath := filepath.Join(dir, entry.Name())

		if !strings.HasSuffix(entry.Name(), ".md") {
			return models.Page{}, false
		}
		// content_exclude opts a file out of being treated as a page (#74).
		// Checked BEFORE parsing: a file that is data rather than content — a
		// sample documenting another tool's front-matter format, say — may have
		// front matter that is valid for its own purpose and unparseable as a
		// page. status: draft cannot help, because the failure happens while
		// unmarshalling, before any status field is read.
		if g.excludedFromContent(entryPath) {
			return models.Page{}, false
		}

		page, err := parser.ParseMarkdownFile(entryPath)
		if err != nil {
			g.skipped.recordUnparsed(entryPath, err)
			return models.Page{}, false
		}
		// Frontmatter with no status line is a draft by rule, and the one draft
		// nobody chose — so it is named rather than dropped in silence (#274).
		if page.Status == "" {
			g.skipped.recordNoStatus(dir, entry.Name())
		}
		if page.Status == "publish" {
			page.SourceDir = dir
			page.SourceFile = entry.Name() // original filename e.g. "AUTHENTICATION.md"
			// auto_excerpt fills the excerpt from the opening paragraph for
			// content that has no "## Excerpt" section (GO-057, opt-in).
			if g.config.AutoExcerpt && page.Excerpt == "" {
				page.Excerpt = parser.DeriveExcerpt(page.Content)
			}
			page.Slug = g.normalizeSlug(page.Slug, entry.Name())

			// Use file modification time as fallback for missing dates
			if page.Date.IsZero() || page.Modified.IsZero() {
				if info, err := entry.Info(); err == nil {
					if page.Date.IsZero() {
						page.Date, page.DateFromFile = info.ModTime(), true
					}
					if page.Modified.IsZero() {
						page.Modified, page.ModifiedFromFile = info.ModTime(), true
					}
				}
			}

			return *page, true
		}
	}
	return models.Page{}, false
}

// loadPostsDir loads posts from the folders under dir, and — when flat_posts is
// set — from dir itself (#211).
func (g *Generator) loadPostsDir(dir string) ([]models.Page, error) {
	var posts []models.Page

	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return posts, nil
		}
		return nil, err
	}

	// A file at the top level was read by nobody and reported by nothing. Off
	// by default because loading it is a behaviour change for any site that has
	// one; loud either way, because silence is what made this cost an hour.
	if g.config.FlatPosts {
		posts = append(posts, g.loadMarkdownFiles(dir, entries)...)
	} else {
		warnSkippedFlatPosts(dir, g.config.Quiet)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		categoryDir := filepath.Join(dir, entry.Name())
		categoryPosts, err := g.loadMarkdownDir(categoryDir)
		if err != nil {
			fmt.Printf("   ⚠️  Warning: failed to load category %s: %v\n", entry.Name(), err)
			continue
		}
		posts = append(posts, categoryPosts...)
	}

	return posts, nil
}

// loadTemplates loads HTML templates
func (g *Generator) loadTemplates() error {
	templatePath := filepath.Join(g.config.TemplatesDir, g.config.Template)

	pageLinks := g.buildPageLinks()
	funcs := g.buildTemplateFuncs(pageLinks)

	// Components share the theme's helpers: a component is markup the site's
	// author wrote, so it gets what a partial gets (GO-093).
	if err := g.loadComponents(funcs); err != nil {
		return err
	}
	// The output registry needs the theme's helpers too: a custom format is a
	// template (GO-092).
	if err := g.loadOutputs(funcs); err != nil {
		return err
	}
	// Hooks rebuild the markdown renderer, so they load before any content is
	// converted (GO-099).
	if err := g.loadRenderHooks(funcs); err != nil {
		return err
	}

	// Non-Go engine (pongo2/mustache/handlebars): load the theme's own templates
	// through the selected engine instead of html/template. No Go defaults are
	// scaffolded — alt-engine themes must ship templates in that engine's syntax
	// (GO-007).
	if g.config.Engine != "" && !strings.EqualFold(g.config.Engine, engine.EngineGo) {
		return g.loadEngineTemplates(templatePath, funcs)
	}

	if err := g.ensureTemplates(templatePath); err != nil {
		return err
	}

	tmpl, err := template.New("").Funcs(funcs).ParseGlob(filepath.Join(templatePath, htmlGlobPattern))
	if err != nil {
		return fmt.Errorf("parsing templates: %w", err)
	}
	warnShellTemplates(tmpl, g.config.Quiet)
	g.warnTemplateScriptContext(templatePath)

	// Also load templates from the layouts/ and partials/ subdirectories when
	// they exist. partials/ is part of the documented theme structure and holds
	// the {{define}} blocks a theme shares between roles (header, footer, head);
	// it was listed in docs/TEMPLATES.md but never parsed, so those defines were
	// silently unavailable (DOC-014).
	for _, sub := range []string{"layouts", "partials"} {
		subPath := filepath.Join(templatePath, sub, htmlGlobPattern)
		files, _ := filepath.Glob(subPath)
		if len(files) == 0 {
			continue
		}
		if tmpl, err = tmpl.ParseGlob(subPath); err != nil {
			return fmt.Errorf("parsing %s templates: %w", sub, err)
		}
	}

	g.tmpl = tmpl
	g.shortcodeBase = shortcodeBaseOf(tmpl, g.shortcodeFuncMap())
	return nil
}

// shortcodeBaseOf takes the copy of the theme set that shortcode templates are
// parsed into (#254).
//
// A shortcode used to be parsed as a set of one file, so `{{ template "card" }}`
// failed with `no such template` and a block both a page template and a
// shortcode needed had to be written twice. Parsing into a copy of the theme's
// namespace makes every partial reachable, and a copy — not the set itself —
// means a shortcode redefining a name cannot damage the theme.
//
// The shortcode func map is layered on top rather than replacing the theme's:
// a partial calls the theme's functions, so removing them would break the very
// thing this exists to allow.
func shortcodeBaseOf(tmpl *template.Template, funcs template.FuncMap) *template.Template {
	if tmpl == nil {
		return nil
	}
	clone, err := tmpl.Clone()
	if err != nil {
		// Only possible if the set has already rendered, which cannot happen at
		// load time. Shortcodes then parse standalone, exactly as before.
		return nil
	}
	return clone.Funcs(funcs)
}

// loadEngineTemplates parses every theme template (root + layouts/) through the
// configured non-Go engine, keyed by base filename (GO-007).
func (g *Generator) loadEngineTemplates(templatePath string, funcs template.FuncMap) error {
	eng, err := engine.New(g.config.Engine)
	if err != nil {
		return err
	}
	g.engine = eng
	g.engineTmpls = make(map[string]engine.Template)

	patterns := []string{
		filepath.Join(templatePath, htmlGlobPattern),
		filepath.Join(templatePath, "layouts", htmlGlobPattern),
	}
	loaded := 0
	for _, pat := range patterns {
		files, _ := filepath.Glob(pat)
		for _, f := range files {
			t, perr := eng.ParseFile(f, funcs)
			if perr != nil {
				return fmt.Errorf("parsing %s template %s: %w", eng.Name(), filepath.Base(f), perr)
			}
			g.engineTmpls[filepath.Base(f)] = t
			loaded++
		}
	}
	if loaded == 0 {
		return fmt.Errorf("no %s templates found in %s (alt-engine themes must ship their own templates)", eng.Name(), templatePath)
	}
	return nil
}

// renderWithEngine renders a named template via the configured non-Go engine (GO-007).
func (g *Generator) renderWithEngine(templateName, outputPath string, data interface{}, page *models.Page, isPost bool) error {
	t, ok := g.engineTmpls[templateName]
	if !ok {
		// Mirror html/template's message so existing fallback logic keeps working.
		return fmt.Errorf("no such template %q", templateName)
	}
	// Render into memory so the per-file transforms produce one write (PERF-005).
	var buf bytes.Buffer
	if err := t.Execute(&buf, g.prepAltData(data)); err != nil {
		return err
	}
	out := buf.String()
	if strings.HasSuffix(strings.ToLower(outputPath), ".html") {
		themeLD := strings.Contains(out, "application/ld+json")
		out = g.transformHTMLPage(out, page, isPost)
		out = g.injectViewAlternates(out, outputPath)
		out = g.injectStructuredData(out, structuredDataOf(data), themeLD)
		g.noteEmptyCanonical(outputPath, out)
	}
	// #nosec G306 -- Web content files need to be world-readable
	return os.WriteFile(outputPath, []byte(out), 0644)
}

// prepAltData adapts the Go template context for non-Go engines: template.HTML
// values become plain strings and the raw-markdown Content field is pre-rendered
// to HTML (alt engines have no safeHTML function). Non-map data passes through
// unchanged so archive structs still work via reflection (GO-007).
func (g *Generator) prepAltData(data interface{}) interface{} {
	m, ok := data.(map[string]interface{})
	if !ok {
		return data
	}
	out := make(map[string]interface{}, len(m))
	for k, v := range m {
		// Root .Content is already rendered upstream (#127); sanitize it
		// defensively (idempotent, no re-conversion) so --sanitize-html still
		// holds for pongo2/mustache/handlebars, whichever form it arrives in.
		if k == "Content" {
			switch cv := v.(type) {
			case template.HTML:
				out[k] = g.sanitizeHTML(string(cv))
			case string:
				out[k] = g.sanitizeHTML(cv)
			default:
				out[k] = v
			}
			continue
		}
		// Other template.HTML values become plain strings for the alt engine,
		// which has no safeHTML function.
		if hv, isHTML := v.(template.HTML); isHTML {
			out[k] = string(hv)
			continue
		}
		out[k] = v
	}
	return out
}

// buildPageLinks creates a map of page titles to URLs for autolinking
func (g *Generator) buildPageLinks() map[string]string {
	pageLinks := make(map[string]string)
	for _, p := range g.siteData.Pages {
		pageLinks[strings.TrimSpace(p.Title)] = p.GetURL()
		pageLinks[stdhtml.UnescapeString(strings.TrimSpace(p.Title))] = p.GetURL()
	}
	for _, p := range g.siteData.Posts {
		pageLinks[strings.TrimSpace(p.Title)] = p.GetURL()
		pageLinks[stdhtml.UnescapeString(strings.TrimSpace(p.Title))] = p.GetURL()
	}
	return pageLinks
}

// buildMdLinkMap creates a map of .md filename variants to final output URLs.
// Priority order: exact SourceFile match > lowercase SourceFile > slug variants.
// This ensures that the actual filename on disk (e.g. "AUTHENTICATION.md") is always
// preferred over slug-derived names, so slug and filename can differ independently.
// buildMdLinkMap indexes every recognizable .md link key to its per-language
// URLs. Language-aware (i18n §13): translated variants of the same filename or
// slug no longer overwrite each other — the renderer picks the right language
// at rewrite time. First writer wins per (key, language), so the map is
// deterministic across builds (pages, then posts, in load order).
func (g *Generator) buildMdLinkMap() map[string]map[string]string {
	mdLinks := make(map[string]map[string]string)
	add := func(key, lang, url string) {
		if key == "" {
			return
		}
		byLang := mdLinks[key]
		if byLang == nil {
			byLang = make(map[string]string)
			mdLinks[key] = byLang
		}
		if _, exists := byLang[lang]; !exists {
			byLang[lang] = url
		}
	}
	allPages := append(g.siteData.Pages, g.siteData.Posts...)
	for _, p := range allPages {
		url := p.GetURL()
		lang := p.Lang // "" in single-language builds

		addAll := func(key string) {
			add(key, lang, url)
			// Enrich the key with the whole translation group, so a link written
			// against any variant's filename/slug resolves in every language (§13).
			for _, tr := range p.Translations {
				add(key, tr.Lang, tr.URL)
			}
		}

		// 1. Actual source filename — highest priority (e.g. "AUTHENTICATION.md")
		if p.SourceFile != "" {
			addAll(p.SourceFile)
			addAll(strings.ToLower(p.SourceFile))
		}

		// 2. Slug-derived variants — fallback when SourceFile not available (e.g. mddb source)
		addAll(p.Slug + ".md")
		addAll(strings.ToUpper(p.Slug) + ".md")
		addAll(p.Slug)
	}
	return mdLinks
}

// resolveMdLink picks the URL for one link key given the rendering language
// (i18n §13): the requested-language translation wins; otherwise the
// content-fallback chain (fallback_languages → default language) applies only
// when content_fallback is enabled. Returns ok=false when unresolvable.
func (g *Generator) resolveMdLink(byLang map[string]string, lang string) (string, bool) {
	if len(byLang) == 0 {
		return "", false
	}
	if url, ok := byLang[lang]; ok {
		return url, true
	}
	if g.config.I18n.ContentFallback {
		chain := append([]string{}, g.config.I18n.FallbackLanguages[lang]...)
		chain = append(chain, g.config.DefaultLanguage)
		for _, candidate := range chain {
			if url, ok := byLang[candidate]; ok {
				return url, true
			}
		}
	}
	return "", false
}

// mdLinkSuffixRe captures a language suffix in a link filename (about.en.md).
var mdLinkSuffixRe = regexp.MustCompile(`\.([a-z]{2}(?:-[A-Z]{2})?)\.md$`)

// explicitMdLinkLang detects an explicit language choice embedded in the link
// itself (e.g. "about.en.md" from a Polish page): such links keep the author's
// language instead of the rendering language (§13 "preserve explicit links").
func (g *Generator) explicitMdLinkLang(base, fallback string) string {
	m := mdLinkSuffixRe.FindStringSubmatch(base)
	if m == nil {
		return fallback
	}
	if _, ok := ssgi18n.Language(g.siteData.Languages, m[1]); ok {
		return m[1]
	}
	return fallback
}

// rewriteMdLinks replaces relative .md hrefs in HTML with final output URLs.
// Handles: href="file.md", href="./file.md", href="../dir/file.md", each with
// an optional "#anchor" or "?query" suffix which is carried over to the
// rewritten URL — a deep link between two documents used not to match at all
// and silently shipped as a dead .md href (GO-056). Rendering language comes
// from g.currentLang (set before each page render); unresolved multilingual
// targets warn once per (link, language) and are left as-is.
//
// The rewritten URL goes through pretty_urls, so the rewriter and
// check_redirects agree about the same link (#107). They did not: the rewriter
// emitted "/contributing.html" and the checker then correctly reported it as a
// link the host redirects — a disagreement the author could not fix in the
// Markdown without giving up the feature.
var mdLinkRe = regexp.MustCompile(`href="([^"#?]*\.md)([#?][^"]*)?"`)

func (g *Generator) rewriteMdLinks(html string, mdLinkMap map[string]map[string]string) string {
	return mdLinkRe.ReplaceAllStringFunc(html, func(match string) string {
		// match is itself a match of mdLinkRe, so every group is present.
		parts := mdLinkRe.FindStringSubmatch(match)
		// An absolute URL to another host is not an in-repository link, however
		// it ends (#107). Without this check, a link to the file's own history
		// on GitHub — .../content/site/pages/privacy.md — was matched on its
		// basename and rewritten to the very page containing it. check_links
		// passes, because the target exists, so nothing reported it.
		if !isInternalRef(parts[1]) {
			return match
		}
		// parts[1] is the .md path, parts[2] the "#anchor"/"?query" tail (may be "").
		base := filepath.Base(parts[1])
		suffix := parts[2]
		lang := g.explicitMdLinkLang(base, g.currentLang)
		if url, ok := g.resolveMdLink(mdLinkMap[base], lang); ok {
			return `href="` + g.config.PrettyURLs.ServedURL(url) + suffix + `"`
		}
		// Try without .md extension
		noExt := strings.TrimSuffix(base, ".md")
		if url, ok := g.resolveMdLink(mdLinkMap[noExt], lang); ok {
			return `href="` + g.config.PrettyURLs.ServedURL(url) + suffix + `"`
		}
		g.warnMdLink(base, lang, mdLinkMap)
		return match // no match — leave as-is
	})
}

// mdLinkTextRe matches an anchor whose entire visible text is a bare filename
// ending in ".md" (optionally with a directory path), e.g.
// <a href="/configuration/">CONFIGURATION.md</a>. Prose, inline code
// (<code>…</code>) and code blocks never match: the text must start right after
// the opening tag with filename characters only.
var mdLinkTextRe = regexp.MustCompile(`(<a\b[^>]*>)([A-Za-z0-9][\w./-]*)\.md(</a>)`)

// stripMdLinkText removes the ".md" suffix from link text that is exactly a
// filename, so `[CONFIGURATION.md](CONFIGURATION.md)` reads as "CONFIGURATION"
// after publish without editing the source (GO-075).
func stripMdLinkText(html string) string {
	return mdLinkTextRe.ReplaceAllString(html, `${1}${2}${3}`)
}

// warnMdLink reports a .md link whose target translation is missing (i18n §13),
// once per (link, language) to avoid flooding the build log.
func (g *Generator) warnMdLink(base, lang string, mdLinkMap map[string]map[string]string) {
	if !g.config.I18n.Enabled || len(mdLinkMap[base]) == 0 {
		return // plain unknown link: keep the historical silent pass-through
	}
	key := base + "\x00" + lang
	g.renderMu.Lock()
	if g.mdLinkWarned == nil {
		g.mdLinkWarned = map[string]bool{}
	}
	if g.mdLinkWarned[key] {
		g.renderMu.Unlock()
		return
	}
	g.mdLinkWarned[key] = true
	g.renderMu.Unlock()
	fmt.Printf("   ⚠️  link %q has no %q translation (enable i18n.content_fallback or add the translation)\n", base, lang)
}

// buildTemplateFuncs creates the template function map
func (g *Generator) buildTemplateFuncs(pageLinks map[string]string) template.FuncMap {
	mdLinkMap := g.buildMdLinkMap()
	// One render pipeline, reused for the safeHTML helper AND for pre-rendering
	// root .Content (#127), so both paths agree byte-for-byte.
	g.renderContentFn = g.tmplSafeHTML(pageLinks, mdLinkMap)
	funcs := template.FuncMap{
		"safeHTML": g.safeHTMLValue,
		// {{ listen .Page }}: the article's MP3 player, or the browser
		// read-aloud button, or nothing (1.8.65).
		"listen": g.listenBlock,
		// API pages from code (GO-109), for themes of your own.
		"apiHref": g.tmplAPIHref,
		"apiType": g.tmplAPIType,
		// raw emits a string as HTML with no processing at all — the plain
		// template.HTML cast. safeHTML is NOT that: in a page template it renders
		// Markdown, which is right for .Content and wrong for markup coming from
		// data. Inlining SVG geometry through safeHTML wrapped it in a <p>, which
		// is invalid inside <svg>, so the icon silently did not draw (#83).
		"feed":                 g.tmplFeedItems,
		"concat":               tmplConcat,
		"flatten":              tmplFlatten,
		"raw":                  tmplRaw,
		"html":                 tmplRaw, // alias, for themes that expect this name
		"decodeHTML":           tmplDecodeHTML,
		"formatDate":           tmplFormatDate,
		"utc":                  tmplUTC,
		"formatDatePL":         tmplFormatDatePL,
		"getCategoryName":      g.tmplGetCategoryName,
		"getCategorySlug":      g.tmplGetCategorySlug,
		"isValidCategory":      g.tmplIsValidCategory,
		"getAuthorName":        g.tmplGetAuthorName,
		"authorURL":            g.tmplAuthorURL, // /author/ian-zane/ ("" when unknown)
		"getURL":               tmplGetURL,
		"getCanonical":         tmplGetCanonical,
		"hasValidCategories":   g.tmplHasValidCategories,
		"thumbnailFromYoutube": tmplThumbnailFromYoutube,
		"stripShortcodes":      tmplStripShortcodes,
		"stripHTML":            tmplStripHTML,
		"recentPosts":          g.tmplRecentPosts,
		"default":              tmplDefault,
		"dict":                 tmplDict,
		"toJSON":               tmplToJSON, // marshal a value to inline JSON (config blobs, JSON-LD)
		"int":                  tmplInt,    // "3" → 3, so a shortcode attribute can count (#253)
		"float":                tmplFloat,
		"add":                  tmplAdd, // arithmetic for themes (TPL-003)
		"sub":                  tmplSub,
		"mul":                  tmplMul,
		"div":                  tmplDiv,
		"t":                    g.translationValue,
		"hasTranslation":       func(lang string, page any) bool { return g.translationURL(lang, page) != "" },
		"translationURL":       g.translationURL,
		"languageURL":          g.languageURL,
		"localizeDate":         g.localizeDate,
		"duration":             tmplDuration,             // ISO 8601 → "1 hr 25 min" (1.8.72)
		"formatNumber":         g.tmplFormatNumber,       // 111381 → "111,381" (#358)
		"consentModeDefault":   g.tmplConsentModeDefault, // Consent Mode default <script>, any theme

		// Collection helpers (v1.8.3): the collection is the FINAL argument so
		// helpers chain in pipelines — see docs/TEMPLATE_HELPERS.md.
		"where":   tmplWhere,
		"filter":  tmplFilter,
		"sort":    tmplSortBy,
		"first":   tmplFirst,
		"last":    tmplLast,
		"limit":   tmplLimit,
		"offset":  tmplOffset,
		"groupBy": tmplGroupBy,
		"uniq":    tmplUniq,
		"uniqBy":  tmplUniqBy,
		"reverse": tmplReverse,
		"slice":   tmplSliceOf, // NOTE: overrides Go's builtin slice(str,i,j)
		"append":  tmplAppend,  // build a derived collection (#96)
		"pluck":   tmplPluck,
		"indexBy": tmplIndexBy,

		// Conditional helpers (v1.8.3).
		"in":         tmplIn,
		"notIn":      tmplNotIn,
		"contains":   tmplContains,
		"startsWith": strings.HasPrefix,
		"endsWith":   strings.HasSuffix,
		"hasPrefix":  strings.HasPrefix, // Hugo-compatible aliases (v1.8.5)
		"hasSuffix":  strings.HasSuffix,
		// Without these a theme could test for a suffix but not remove one, so
		// stripping ".html" was impossible in a template (#103).
		"trimPrefix": strings.TrimPrefix,
		"trimSuffix": strings.TrimSuffix,
		"matches":    tmplMatches,
		"isNil":      tmplIsNil,
		"isEmpty":    tmplIsEmpty,
		"ternary":    tmplTernary,

		// Content helpers (v1.8.3): wrappers over the generic ones.
		"latest":     tmplLatest,
		"published":  tmplPublished,
		"byTag":      tmplByTag,
		"byCategory": g.tmplByCategory,
		"byAuthor":   g.tmplByAuthor,
		// `relatedIn`, not `related` (#99): both were registered as "related" and
		// the merge below silently won, so this one was unreachable while the
		// docs described it. `related` keeps the behaviour that actually ran —
		// renaming that instead would break every theme written against what
		// works — and the collection form gets a name of its own.
		"relatedIn": tmplRelated,
	}
	// Image-processing helpers (imageInfo/Resize/Crop/Process/Filter/SrcSet).
	mergeTemplateFuncs(funcs, g.imageFuncs())
	// Taxonomy helpers (taxonomies/taxonomy/taxonomyTerms/pageTerms/termURL/
	// hasTerm/pagesByTerm) — taxonomies-feature.md.
	mergeTemplateFuncs(funcs, g.taxonomyFuncs())
	// External-source helpers (getExternal/getExternalMeta).
	mergeTemplateFuncs(funcs, g.externalFuncs())
	// Declared relations, and their inverse (GO-096).
	mergeTemplateFuncs(funcs, g.relationFuncs())
	// Related-posts helpers (related/relatedFromMddb), #1.8.16.
	mergeTemplateFuncs(funcs, g.relatedFuncs())
	// Letter case: upper/lower/title (#280).
	mergeTemplateFuncs(funcs, stringCaseFuncs())
	return funcs
}

// mergeTemplateFuncs copies extra into funcs, reporting a name that is already
// taken (#99).
//
// These merges run after the map literal, so a duplicate name silently replaced
// whatever the literal registered — that is how two different `related`
// functions came to share one name, with the documented three-argument form
// unreachable and every post failing to render with an arity error. A theme
// author saw "wrong number of args", and the build reported success with no
// post pages at all.
//
// A collision here is an SSG bug rather than anything a site can cause, so this
// says so loudly instead of failing the build: a warning names the helper, and
// the last registration still wins, which is the behaviour that already
// existed.
func mergeTemplateFuncs(funcs template.FuncMap, extra map[string]interface{}) {
	for name, fn := range extra {
		if _, taken := funcs[name]; taken {
			fmt.Printf("   ⚠️  template helper %q is registered twice — the later one wins; please report this at https://github.com/spagu/ssg/issues\n", name)
		}
		funcs[name] = fn
	}
}

// tmplDefault returns the default value if the given value is empty
func tmplDefault(defaultVal, val interface{}) interface{} {
	if val == nil || val == "" || val == 0 {
		return defaultVal
	}
	return val
}

// tmplDict creates a map from key-value pairs for template use
func tmplDict(values ...interface{}) (map[string]interface{}, error) {
	if len(values)%2 != 0 {
		return nil, fmt.Errorf("dict requires even number of arguments")
	}
	dict := make(map[string]interface{}, len(values)/2)
	for i := 0; i < len(values); i += 2 {
		key, ok := values[i].(string)
		if !ok {
			return nil, fmt.Errorf("dict keys must be strings")
		}
		dict[key] = values[i+1]
	}
	return dict, nil
}

// tmplSafeHTML returns the safeHTML template function
func (g *Generator) tmplSafeHTML(pageLinks map[string]string, mdLinkMap map[string]map[string]string) func(string) template.HTML {
	return func(s string) template.HTML {
		// Shortcode output comes from author-controlled templates, not untrusted
		// content: swap it for placeholder tokens so it survives the sanitizer
		// while raw HTML in the content itself does not (SEC-014/GO-037).
		var protected []string
		protect := func(html string) string {
			if g.sanitizer == nil || html == "" {
				return html
			}
			protected = append(protected, html)
			return fmt.Sprintf("ssg-protected-%d-token", len(protected)-1)
		}
		// Components first, and with their own syntax: `{{< name … >}}` cannot
		// be confused with `{{name}}`, so a page using neither is untouched and
		// a page using both gets both (GO-093).
		s = g.renderComponents(s, protect)
		s = g.processShortcodesWith(s, func(sc Shortcode) string { return protect(g.renderShortcode(sc)) })
		if g.sanitizer != nil {
			s = processWPShortcodesWith(s, protect) // [youtube]/[embed] iframes (GO-037)
		}
		s = cleanMarkdownArtifacts(s)
		if !g.config.NoAutolinkLists {
			s = autolinkListItems(s, pageLinks)
		}
		s = g.replaceTOCMarker(s)
		s = g.convertMarkdownToHTML(s)
		s = fixMediaPaths(s, g.siteData.Media)
		if g.config.RewriteMdLinks {
			s = g.rewriteMdLinks(s, mdLinkMap)
		}
		if g.config.StripMdLinkText {
			s = stripMdLinkText(s)
		}
		s = g.applyLinkRewrites(s)
		if g.sanitizer != nil {
			s = g.sanitizer.Sanitize(s) // FE-005 / SEC-003: strip XSS from untrusted content
			for i, html := range protected {
				s = strings.Replace(s, fmt.Sprintf("ssg-protected-%d-token", i), html, 1)
			}
		}
		// After the sanitizer: the links are this build's own markup (#364).
		s = g.addHeadingAnchors(s)
		return template.HTML(s) // #nosec G203 -- rendered markdown (optionally sanitized, FE-005)
	}
}

// safeHTMLValue is the safeHTML template helper. It renders a raw-Markdown
// string through the content pipeline, and lets an already-rendered
// template.HTML value pass through untouched — so both
// {{ .Post.Content | safeHTML }} (a string) and {{ .Content | safeHTML }} (the
// pre-rendered root value) work instead of the second raising a type error (#127).
func (g *Generator) safeHTMLValue(v interface{}) template.HTML {
	switch s := v.(type) {
	case template.HTML:
		return s // already rendered — pass through
	case string:
		if g.renderContentFn != nil {
			return g.renderContentFn(s)
		}
		return template.HTML(s) // #nosec G203 -- before funcs are wired; SSG renders user markdown
	case fmt.Stringer:
		return g.safeHTMLValue(s.String())
	default:
		// Unknown types are escaped rather than trusted as markup.
		return template.HTML(template.HTMLEscapeString(fmt.Sprint(v))) // #nosec G203 -- escaped
	}
}

// sanitizeHTML applies the configured HTML sanitizer when enabled (SEC-014).
func (g *Generator) sanitizeHTML(s string) string {
	if g.sanitizer == nil {
		return s
	}
	return g.sanitizer.Sanitize(s)
}

// Static content-cleanup patterns, compiled once (PERF-006).
var (
	mdStarLineRe = regexp.MustCompile(`(?m)^\s*\*\*\s*$`)
	mdBoldRe     = regexp.MustCompile(`\*\*(.*?)\*\*`)
)

// cleanMarkdownArtifacts removes markdown artifacts and fixes bolding
func cleanMarkdownArtifacts(s string) string {
	// Both patterns need a "**" somewhere. Asking first is a scan for two bytes
	// against a regex walk of the whole document, and on a corpus that has none
	// the difference is most of this function (#270).
	if !strings.Contains(s, "**") {
		return s
	}
	s = mdStarLineRe.ReplaceAllString(s, "")
	return mdBoldRe.ReplaceAllString(s, "<strong>$1</strong>")
}

// autolinkListItems converts list items matching page titles to links. Lines
// inside fenced or indented code blocks are never touched: a changelog quoting
// `- Documentation` in a YAML example had it turned into a Markdown link, which
// the code block then displayed literally (#305).
func autolinkListItems(s string, pageLinks map[string]string) string {
	lines := strings.Split(s, "\n")
	code := codeBlockLines(lines)
	for i, line := range lines {
		if code[i] {
			continue
		}
		content := extractListItemContent(line)
		if content != "" {
			lines[i] = linkifyListItem(line, content, pageLinks)
		}
	}
	return strings.Join(lines, "\n")
}

// extractListItemContent extracts content from a list item line
func extractListItemContent(line string) string {
	trimmed := strings.TrimSpace(line)
	if strings.HasPrefix(trimmed, "- ") {
		return strings.TrimSpace(trimmed[2:])
	}
	if strings.HasPrefix(trimmed, "* ") {
		return strings.TrimSpace(trimmed[2:])
	}
	return ""
}

// linkifyListItem converts list item content to a link if matching page exists
func linkifyListItem(line, content string, pageLinks map[string]string) string {
	if url, ok := pageLinks[content]; ok {
		return strings.Replace(line, content, fmt.Sprintf("[%s](%s)", content, url), 1)
	}
	unescaped := stdhtml.UnescapeString(content)
	if url, ok := pageLinks[unescaped]; ok {
		return strings.Replace(line, content, fmt.Sprintf("[%s](%s)", content, url), 1)
	}
	return line
}

// convertMarkdownToHTML converts markdown content to HTML using the generator's
// configured renderer (footnotes/highlighting/heading-IDs per config).
func (g *Generator) convertMarkdownToHTML(s string) string {
	// Normalise AI "smart" punctuation to ASCII before anything else, so the
	// cleanup reaches HTML, feeds and the search index alike (GO-086). CJK and
	// other scripts are untouched.
	s = g.cleanSpecialChars(s)
	// Fenced ```math blocks become $$ display math before conversion, so the
	// KaTeX injection gate and browser auto-render both see them (GO-055).
	if g.config.Math {
		s = mathFencesToDisplay(s)
	}
	// Fenced ```mermaid blocks become <pre class="mermaid"> so goldmark passes
	// the diagram source through verbatim and the runtime renders it (GO-073).
	if g.config.Mermaid {
		s = mermaidFencesToHTML(s)
	}
	// Memoized per exact source: feeds, search index, JSON output and both
	// page-format paths reuse one conversion instead of 6–8 (PERF-004).
	if g.mdCache != nil {
		g.mdMu.Lock()
		html, ok := g.mdCache[s]
		g.mdMu.Unlock()
		if ok {
			g.profile.Count("markdown cache hits", 1)
			return html
		}
	}
	// The same answer kept by an earlier build. Reading it costs a hash and a
	// small file where converting costs an order of magnitude more (#270).
	if html, ok := g.lookupMarkdownCache(s); ok {
		g.rememberMarkdown(s, html)
		g.profile.Count("markdown cache hits (disk)", 1)
		return html
	}
	md := g.md
	if md == nil {
		md = buildMarkdown(g.config)
	}
	// Conversion runs outside the lock so different content converts in parallel;
	// a rare double-convert of the same string is harmless (identical output).
	var buf bytes.Buffer
	if err := md.Convert([]byte(s), &buf); err != nil {
		fmt.Printf("   ⚠️  Warning: markdown conversion failed: %v\n", err)
		return s
	}
	out := buf.String()
	g.rememberMarkdown(s, out)
	g.countConversion()
	g.storeMarkdownCache(s, out)
	return out
}

// rememberMarkdown memoizes one answer for the rest of this build, whether it
// was converted here or read back from the cache.
func (g *Generator) rememberMarkdown(source, html string) {
	if g.mdCache == nil {
		return
	}
	g.mdMu.Lock()
	g.mdCache[source] = html
	g.mdMu.Unlock()
}

// countConversion records that this build did the work, which is what the
// profile's "markdown conversions" means: a cache hit is not a conversion, and
// counting it as one would make the cache look like it changed nothing.
func (g *Generator) countConversion() {
	g.mdMu.Lock()
	g.mdConversions++
	g.mdMu.Unlock()
	g.profile.Count("markdown conversions", 1)
}

// tocHTML builds a table of contents from the headings in markdown source, using
// the same auto-generated anchor IDs goldmark emits, up to toc_depth (AX-002).
// Returns a flat <ul> with per-level classes (toc-h1..toc-h6) for CSS indentation.
func (g *Generator) tocHTML(mdSource string) template.HTML {
	maxDepth := g.config.TOCDepth
	if maxDepth <= 0 {
		maxDepth = 3
	}
	src := []byte(mdSource)
	doc := g.md.Parser().Parse(text.NewReader(src))

	var b strings.Builder
	count := 0
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		h, ok := n.(*ast.Heading)
		if !ok || h.Level > maxDepth {
			return ast.WalkContinue, nil
		}
		id := ""
		if v, ok := h.AttributeString("id"); ok {
			if idBytes, ok := v.([]byte); ok {
				id = string(idBytes)
			}
		}
		fmt.Fprintf(&b, `<li class="toc-h%d"><a href="#%s">%s</a></li>`,
			h.Level, stdhtml.EscapeString(id), stdhtml.EscapeString(nodeText(h, src))) // #nosec G104
		count++
		return ast.WalkContinue, nil
	})
	if count == 0 {
		return ""
	}
	return template.HTML(`<ul class="toc">` + b.String() + `</ul>`) // #nosec G203 -- id/text escaped above
}

// nodeText concatenates the plain text of an AST node's inline children, using the
// non-deprecated Text.Segment API (AX-002).
func nodeText(n ast.Node, src []byte) string {
	var b strings.Builder
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		if t, ok := c.(*ast.Text); ok {
			b.Write(t.Segment.Value(src))
		} else {
			b.WriteString(nodeText(c, src))
		}
	}
	return b.String()
}

// tocContext returns the .TOC value: populated only when toc is enabled (AX-002).
func (g *Generator) tocContext(mdSource string) template.HTML {
	if !g.config.TOC {
		return ""
	}
	return g.tocHTML(mdSource)
}

// tocMarkerRe matches the [toc] placeholder that expands to a table of contents.
var tocMarkerRe = regexp.MustCompile(`(?i)\[toc\]`)

// replaceTOCMarker replaces a [toc] marker in content with the generated TOC.
// The marker is explicit author intent, so it works regardless of the toc config.
func (g *Generator) replaceTOCMarker(s string) string {
	if !tocMarkerRe.MatchString(s) {
		return s
	}
	toc := string(g.tocHTML(tocMarkerRe.ReplaceAllString(s, "")))
	// Surround the injected HTML block with blank lines so goldmark treats it as a
	// standalone block and keeps parsing the markdown that follows (otherwise the
	// rest of the document is swallowed into one raw-HTML block).
	return tocMarkerRe.ReplaceAllString(s, "\n\n"+toc+"\n\n")
}

// shortcodeNameRe matches {{shortcode_name}} markers (PERF-006).
var shortcodeNameRe = regexp.MustCompile(`\{\{(\w+)\}\}`)

// processShortcodesWith replaces {{shortcode_name}} with HTML from a pluggable
// renderer, so the sanitizing pipeline can wrap shortcode output in protected
// tokens (SEC-014). When ShortcodeBrackets is enabled, also replaces
// [shortcode_name] for defined shortcodes only.
func (g *Generator) processShortcodesWith(content string, render func(Shortcode) string) string {
	// Match {{shortcode_name}} pattern
	content = shortcodeNameRe.ReplaceAllStringFunc(content, func(match string) string {
		name := match[2 : len(match)-2]
		sc, ok := g.shortcodeMap[name]
		if !ok {
			return "" // Remove undefined shortcodes
		}
		sc.Raw = match
		return render(sc)
	})

	// Match bracket shortcodes (only defined shortcodes, opt-in)
	if g.config.ShortcodeBrackets && len(g.shortcodeMap) > 0 {
		content = g.processBracketShortcodesWith(content, render)
	}

	return content
}

// processBracketShortcodesWith handles WordPress-style bracket shortcodes:
//   - [name] — simple self-closing
//   - [name attr="val" attr2="val2"] — with attributes
//   - [name]inner content[/name] — with inner content
//   - [name attr="val"]inner content[/name] — with both
//
// Regexes are precompiled per shortcode in New() (PERF-006).
func (g *Generator) processBracketShortcodesWith(content string, render func(Shortcode) string) string {
	// Process each defined shortcode by name (avoids backreference limitation in Go regexp)
	for name, baseSc := range g.shortcodeMap {
		g.renderMu.Lock()
		res, ok := g.bracketRes[name]
		g.renderMu.Unlock()
		if !ok {
			// Generators built as struct literals (tests) miss New()'s precompile.
			res = compileBracketRes(name)
			g.renderMu.Lock()
			if g.bracketRes == nil {
				g.bracketRes = make(map[string]bracketShortcodeRes)
			}
			g.bracketRes[name] = res
			g.renderMu.Unlock()
		}
		// First: closing-tag with optional attrs [name ...]...[/name]
		content = res.closing.ReplaceAllStringFunc(content, func(match string) string {
			// match is itself a match, so both groups are present.
			parts := res.closing.FindStringSubmatch(match)
			sc := g.shortcodeWithOverrides(baseSc, parts[1], parts[2])
			sc.Raw = match
			return render(sc)
		})

		// Second: self-closing with attrs [name attr="val"]
		content = res.selfAttrs.ReplaceAllStringFunc(content, func(match string) string {
			// match is itself a match, so the group is present.
			parts := res.selfAttrs.FindStringSubmatch(match)
			sc := g.shortcodeWithOverrides(baseSc, parts[1], "")
			sc.Raw = match
			return render(sc)
		})

		// Third: simple [name]
		content = res.simple.ReplaceAllStringFunc(content, func(match string) string {
			sc := baseSc
			sc.Raw = match
			return render(sc)
		})
	}

	return content
}

// shortcodeWithOverrides creates a copy of a shortcode with inline attributes and inner content applied
func (g *Generator) shortcodeWithOverrides(base Shortcode, attrStr, innerContent string) Shortcode {
	sc := base
	sc.InnerContent = strings.TrimSpace(innerContent)
	sc.Attrs = parseShortcodeAttrs(attrStr)
	return sc
}

// shortcodeAttrRe matches key="value" attribute pairs (PERF-006).
var shortcodeAttrRe = regexp.MustCompile(`(\w+)="([^"]*)"`)

// parseShortcodeAttrs extracts key="value" pairs from an attribute string
func parseShortcodeAttrs(s string) map[string]string {
	attrs := make(map[string]string)
	for _, m := range shortcodeAttrRe.FindAllStringSubmatch(s, -1) {
		attrs[m[1]] = m[2]
	}
	return attrs
}

// renderShortcode renders a single shortcode to HTML using its template file.
// Parsed templates are cached for the build, so a shortcode used on every page
// costs one disk read and one parse instead of thousands (PERF-002).
func (g *Generator) renderShortcode(sc Shortcode) string {
	if sc.Template == "" {
		return g.shortcodeFailed(sc, fmt.Sprintf("shortcode %q has no template defined", sc.Name))
	}

	templatePath := filepath.Join(g.config.TemplatesDir, g.config.Template, sc.Template)

	g.renderMu.Lock()
	tmpl, cached := g.shortcodeTmpls[templatePath]
	g.renderMu.Unlock()
	if !cached { // production precompiles these in New(); this path is the test fallback
		tmpl = g.parseShortcodeTemplate(templatePath)
		g.renderMu.Lock()
		if g.shortcodeTmpls == nil { // struct-literal generators (tests) skip New()
			g.shortcodeTmpls = make(map[string]*template.Template)
		}
		g.shortcodeTmpls[templatePath] = tmpl // nil is cached too: warn once, not per page
		g.renderMu.Unlock()
	}
	if tmpl == nil {
		return g.shortcodeFailed(sc, fmt.Sprintf("shortcode %q: template %s could not be loaded", sc.Name, templatePath))
	}

	// Site variables are supplied here rather than stored on the configured
	// shortcode, so one map is shared by every invocation (issue #37). The data
	// namespaces ride along for the same reason (#254).
	sc.Vars = g.config.Variables
	sc.SiteData = g.data
	sc.ExternalData = g.externalData

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, sc); err != nil {
		return g.shortcodeFailed(sc, fmt.Sprintf("shortcode %q: %v", sc.Name, err))
	}

	return buf.String()
}

// shortcodeFailed records a shortcode that could not be rendered and returns
// what takes its place in the page, per shortcode_errors:
//
//   - "" / "drop" (default, unchanged since before issue #37): nothing, so a
//     site that already tolerates a failing shortcode keeps its exact output.
//   - "keep" / "strict": the shortcode's raw source, which keeps the failure
//     visible — a page that quietly lost its payment widget looks fine, one
//     showing `[stripe_form]` does not — and survives HTML minification, which
//     an HTML comment would not.
func (g *Generator) shortcodeFailed(sc Shortcode, msg string) string {
	fmt.Printf("   ⚠️  Warning: %s\n", msg)
	g.renderMu.Lock()
	g.shortcodeFailures = append(g.shortcodeFailures, msg)
	g.renderMu.Unlock()
	switch g.config.ShortcodeErrors {
	case "keep", "strict":
		return sc.Raw
	default:
		return ""
	}
}

// shortcodeErrorCheck fails the build when shortcode_errors is "strict" and any
// shortcode failed to render. Rendering is sequential, so the slice needs no
// lock; messages are already deduplicated per template by the parse cache.
func (g *Generator) shortcodeErrorCheck() error {
	if g.config.ShortcodeErrors != "strict" || len(g.shortcodeFailures) == 0 {
		return nil
	}
	return fmt.Errorf("shortcode_errors: strict — %d shortcode(s) failed to render:\n   - %s",
		len(g.shortcodeFailures), strings.Join(g.shortcodeFailures, "\n   - "))
}

// parseShortcodeTemplate loads one shortcode template from disk; nil on failure.
func (g *Generator) parseShortcodeTemplate(templatePath string) *template.Template {
	if _, err := os.Stat(templatePath); os.IsNotExist(err) {
		fmt.Printf("   ⚠️  Warning: shortcode template not found: %s\n", templatePath)
		return nil
	}
	name := filepath.Base(templatePath)
	if set := g.shortcodeSet(); set != nil {
		parsed, err := set.ParseFiles(templatePath)
		if err != nil {
			fmt.Printf("   ⚠️  Warning: shortcode template parse error: %v\n", err)
			return nil
		}
		// ParseFiles returns the SET; the shortcode is the template the file
		// defined. Executing that one runs the shortcode while leaving the
		// theme's partials reachable through the shared namespace.
		if t := parsed.Lookup(name); t != nil {
			return t
		}
	}
	tmpl, err := template.New(name).Funcs(g.shortcodeFuncMap()).ParseFiles(templatePath)
	if err != nil {
		fmt.Printf("   ⚠️  Warning: shortcode template parse error: %v\n", err)
		return nil
	}
	return tmpl
}

// shortcodeSet returns a private copy of the theme namespace for one shortcode
// to be parsed into, or nil when there is no theme set to copy — a bare
// generator in a test, or an alt-engine theme, where shortcodes parse standalone
// as they always did.
func (g *Generator) shortcodeSet() *template.Template {
	if g.shortcodeBase == nil {
		return nil
	}
	clone, err := g.shortcodeBase.Clone()
	if err != nil {
		return nil
	}
	return clone
}

// shortcodeFuncMap returns template functions available in shortcode templates
func (g *Generator) shortcodeFuncMap() template.FuncMap {
	funcs := template.FuncMap{
		"raw":  tmplRaw,
		"html": tmplRaw,
		"safeHTML": func(s string) template.HTML {
			return template.HTML(s) // #nosec G203 -- shortcode content is author-controlled
		},
		"decodeHTML":      tmplDecodeHTML,
		"formatDate":      tmplFormatDate,
		"utc":             tmplUTC,
		"formatDatePL":    tmplFormatDatePL,
		"getCategoryName": g.tmplGetCategoryName,
		"getCategorySlug": g.tmplGetCategorySlug,
		"isValidCategory": g.tmplIsValidCategory,
		"getAuthorName":   g.tmplGetAuthorName,
		"authorURL":       g.tmplAuthorURL,
		"stripShortcodes": tmplStripShortcodes,
		"stripHTML":       tmplStripHTML,
		"duration":        tmplDuration,
		"formatNumber":    g.tmplFormatNumber,
		"default":         tmplDefault,
		"dict":            tmplDict,
		"int":             tmplInt,
		"float":           tmplFloat,
		"add":             tmplAdd,
		"sub":             tmplSub,
		"mul":             tmplMul,
		"div":             tmplDiv,

		// Safe, deterministic conditional helpers (v1.8.3). Collection helpers
		// that depend on site-wide data stay normal-template-only by design.
		//
		// That reason expired with #254: `.SiteData` and `.ExternalData` are in
		// scope now, so a shortcode has collections of its own to work on and no
		// way to work on them. The whole set is admitted — the collection is the
		// final argument in each, so they chain in a pipeline exactly as they do
		// in a page template.
		"where":      tmplWhere,
		"filter":     tmplFilter,
		"sort":       tmplSortBy,
		"first":      tmplFirst,
		"last":       tmplLast,
		"limit":      tmplLimit,
		"offset":     tmplOffset,
		"groupBy":    tmplGroupBy,
		"uniq":       tmplUniq,
		"uniqBy":     tmplUniqBy,
		"reverse":    tmplReverse,
		"pluck":      tmplPluck,
		"indexBy":    tmplIndexBy,
		"concat":     tmplConcat,
		"flatten":    tmplFlatten,
		"slice":      tmplSliceOf,
		"append":     tmplAppend,
		"in":         tmplIn,
		"notIn":      tmplNotIn,
		"contains":   tmplContains,
		"startsWith": strings.HasPrefix,
		"endsWith":   strings.HasSuffix,
		"hasPrefix":  strings.HasPrefix, // Hugo-compatible aliases (v1.8.5)
		"hasSuffix":  strings.HasSuffix,
		// Without these a theme could test for a suffix but not remove one, so
		// stripping ".html" was impossible in a template (#103).
		"trimPrefix": strings.TrimPrefix,
		"trimSuffix": strings.TrimSuffix,
		"matches":    tmplMatches,
		"isNil":      tmplIsNil,
		"isEmpty":    tmplIsEmpty,
		"ternary":    tmplTernary,
	}
	// Image-processing helpers — shortcodes are a primary use case for them.
	for name, fn := range g.imageFuncs() {
		funcs[name] = fn
	}
	// External-source helpers (read-only), so `getExternal` really does work
	// in every context as EXTERNAL_SOURCES.md promises (DOC-016).
	for name, fn := range g.externalFuncs() {
		funcs[name] = fn
	}
	// The same case helpers a page template has (#280).
	mergeTemplateFuncs(funcs, stringCaseFuncs())
	return funcs
}

func tmplDecodeHTML(s string) string {
	return stdhtml.UnescapeString(s)
}

// defaultDateLayout is what formatDate uses when the template gives no layout.
const defaultDateLayout = "2 January 2006"

// tmplFormatDate renders a date, optionally in a given layout (#98).
//
//	{{ formatDate .Date }}                {{/* 13 May 2017 */}}
//	{{ formatDate .Date "2006-01-02" }}   {{/* 2017-05-13 */}}
//
// It previously formatted nothing: every non-string fell through to
// Sprintf("%v"), and Page.Date is a time.Time, so themes rendered Go's debug
// form — "2017-05-13 20:36:46 +0000 UTC" — including inside datetime
// attributes, where it is not valid HTML. formatDatePL took a time.Time and
// formatted it properly, so a Polish theme looked right while an English one
// did not, which is what kept this hidden.
//
// A zero time renders empty rather than "1 January 0001": a page with no date
// should show nothing, not a placeholder that looks like data.
//
// Strings are still passed through unchanged, which is the one part of the
// documented behaviour that always held — a theme handing over a
// pre-formatted date keeps working.
func tmplFormatDate(value interface{}, layout ...string) string {
	l := defaultDateLayout
	if len(layout) > 0 && strings.TrimSpace(layout[0]) != "" {
		l = layout[0]
	}
	switch v := value.(type) {
	case string:
		return v
	case time.Time:
		return formatTimeOrEmpty(v, l)
	case *time.Time:
		if v == nil {
			return ""
		}
		return formatTimeOrEmpty(*v, l)
	case nil:
		return ""
	}
	return fmt.Sprintf("%v", value)
}

// formatTimeOrEmpty renders t, or nothing at all if it carries no date.
func formatTimeOrEmpty(t time.Time, layout string) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(layout)
}

func tmplFormatDatePL(t time.Time) string {
	months := []string{
		"", "stycznia", "lutego", "marca", "kwietnia", "maja", "czerwca",
		"lipca", "sierpnia", "września", "października", "listopada", "grudnia",
	}
	return fmt.Sprintf("%d %s %d", t.Day(), months[t.Month()], t.Year())
}

func (g *Generator) tmplGetCategoryName(id int) string {
	if cat, ok := g.siteData.Categories[id]; ok {
		return cat.Name
	}
	return ""
}

func (g *Generator) tmplGetCategorySlug(id int) string {
	if cat, ok := g.siteData.Categories[id]; ok {
		return cat.Slug
	}
	return ""
}

// tmplIsValidCategory reports whether a category id names a real subject rather
// than the exporter's catch-all term. It resolves the id against the site's
// categories (#243); an id no category table knows is left alone.
func (g *Generator) tmplIsValidCategory(id int) bool {
	cat, ok := g.siteData.Categories[id]
	return !ok || !models.IsCatchAllCategory(cat)
}

// tmplGetAuthorName returns an author's display name, or "" when there is
// none. It takes the author id a post carries (as before), or the page itself:
// then a plain frontmatter "author: Jane Doe" that matches no registered
// author is returned as written, the same rule the generated JSON-LD uses
// (authorDisplayName). A theme can then omit the author instead of printing an
// empty name.
func (g *Generator) tmplGetAuthorName(author any) string {
	if id, ok := author.(int); ok {
		return g.siteData.Authors[id].Name // the zero Author for an unknown id: ""
	}
	if p, ok := pageFromAny(author); ok {
		return g.authorDisplayName(p)
	}
	return ""
}

func tmplGetURL(p models.Page) string {
	return p.GetURL()
}

func tmplGetCanonical(p models.Page, domain string) string {
	return p.GetCanonical(domain)
}

func (g *Generator) tmplHasValidCategories(p models.Page) bool {
	return p.HasCategoriesOtherThanCatchAll(g.siteData.Categories)
}

// Template helper patterns, compiled once (PERF-006).
var (
	stripYoutubeRe = regexp.MustCompile(`\[youtube\][^\[]*\[/youtube\]`)
	stripEmbedRe   = regexp.MustCompile(`\[embed\][^\[]*\[/embed\]`)
	stripHTMLRe    = regexp.MustCompile(`<[^>]*>`)
)

func tmplThumbnailFromYoutube(s string) string {
	matches := wpVideoShortcodeRes[0].FindStringSubmatch(s)
	if len(matches) >= 2 {
		return fmt.Sprintf("https://img.youtube.com/vi/%s/hqdefault.jpg", matches[1])
	}
	return ""
}

func tmplStripShortcodes(s string) string {
	s = stripYoutubeRe.ReplaceAllString(s, "")
	s = stripEmbedRe.ReplaceAllString(s, "")
	return strings.TrimSpace(s)
}

func tmplStripHTML(s string) string {
	return strings.TrimSpace(stripHTMLRe.ReplaceAllString(s, ""))
}

func (g *Generator) tmplRecentPosts(n int) []models.Page {
	// GO-008: clamp both ends so a negative n (e.g. {{recentPosts -1}}) cannot
	// panic with a slice-bounds-out-of-range.
	if n < 0 {
		n = 0
	}
	if n > len(g.siteData.Posts) {
		n = len(g.siteData.Posts)
	}
	return g.siteData.Posts[:n]
}

// ensureTemplates creates default templates if they don't exist
func (g *Generator) ensureTemplates(templatePath string) error {
	if err := g.ensureDir(templatePath); err != nil {
		return err
	}

	// Check if HTML templates exist
	entries, _ := os.ReadDir(templatePath)
	hasHTMLTemplates := false
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".html") {
			hasHTMLTemplates = true
			break
		}
	}
	if hasHTMLTemplates {
		return nil
	}

	// Bundled starter theme first (DOC-013): extract the full embedded tree
	// (HTML + assets) so the CLI honours the README promise for simple/krowy.
	if ok, err := scaffoldEmbeddedTheme(g.config.Template, templatePath); err != nil {
		return err
	} else if ok {
		fmt.Printf("   📦 Extracted embedded theme %q into %s\n", g.config.Template, templatePath)
		return nil
	}

	// Create default templates
	// base.html is deliberately absent. It used to be written here beside four
	// templates that each carry their own <!DOCTYPE>…</html>, and nothing
	// included it — its {{template "content"}} referred to blocks none of them
	// define, so it could not have rendered even on purpose. What it did do was
	// read as "this is the layout": an editor changes the footer there, nothing
	// happens, and the real footer is in four other files. An MCP agent edited
	// it twice before anyone noticed (#208).
	//
	// A file that cannot work and looks authoritative is worse than a missing
	// one, so it is gone rather than repaired: making the four extend it would
	// be a different theme, and the scaffold's job is to be replaced.
	templates := map[string]string{
		"partials.html":  partialsTemplate,
		indexHTMLName:    indexTemplate,
		pageHTMLName:     pageTemplate,
		postHTMLName:     postTemplate,
		categoryHTMLName: categoryTemplate,
	}

	for name, content := range templates {
		path := filepath.Join(templatePath, name)
		// #nosec G306 -- Web content files need to be world-readable
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			return fmt.Errorf("creating template %s: %w", name, err)
		}
	}
	// The templates link a stylesheet and a script; write them, or the scaffold
	// ships a site that renders unstyled with two 404s in the console (#172).
	if err := writeScaffoldAssets(templatePath); err != nil {
		return err
	}

	fmt.Printf("   📝 Created default templates in %s\n", templatePath)
	return nil
}

// generateSite generates all HTML files
// renderContent renders every page and post, grouped by language so the shared
// site view is set once per language (setLanguageContext) and stays constant
// while that language's items render in parallel on the worker pool. Non-i18n
// sites are a single "" batch. Output is identical to the sequential build —
// each item writes its own file; only the render-time caches are shared, and
// they are mutex-guarded (BUILD-PARALLEL).
func (g *Generator) renderContent() {
	workers := g.config.BuildWorkers
	if workers < 1 {
		workers = 1
	}
	// Warm the shared image processor once so no page races on its lazy init.
	g.imageProcessor()
	for _, lang := range distinctLangs(g.siteData.Pages, g.siteData.Posts) {
		g.setLanguageContext(lang)
		// The page whose address posts_page names is not written: the listing
		// takes that URL, the way the source CMS renders its loop in place of
		// the assigned page's content (#150). Reported once, not silently.
		pages := languagePages(g.siteData.Pages, lang)
		if owner := g.postsPageOwner(pages, lang); owner != nil {
			g.reportPostsPageCollision(owner)
			pages = withoutPage(pages, *owner)
		}
		g.parallelRender(pages, workers, func(p models.Page) {
			if err := g.generatePage(p); err != nil {
				g.recordRenderFailure("page", p.Slug, err)
			}
		})
		g.parallelRender(languagePages(g.siteData.Posts, lang), workers, func(p models.Page) {
			if err := g.generatePost(p); err != nil {
				g.recordRenderFailure("post", p.Slug, err)
			}
		})
	}
}

// setLanguageContext points the shared site view at one language before that
// language's items render. Called once per batch (sequentially), so the per-page
// render — which reads currentLang and Site.Language/LanguagePages/Posts through
// template helpers — runs in parallel without racing on them.
func (g *Generator) setLanguageContext(lang string) {
	g.currentLang = lang
	if !g.config.I18n.Enabled {
		return
	}
	if l, ok := ssgi18n.Language(g.siteData.Languages, lang); ok {
		g.siteData.Language = l
	}
	g.siteData.LanguagePages = languagePages(g.siteData.Pages, lang)
	g.siteData.LanguagePosts = languagePages(g.siteData.Posts, lang)
}

// parallelRender runs fn over items on a bounded worker pool. workers <= 1 (or a
// single item) renders inline, preserving the exact sequential path.
func (g *Generator) parallelRender(items []models.Page, workers int, fn func(models.Page)) {
	if workers <= 1 || len(items) <= 1 {
		for _, it := range items {
			fn(it)
		}
		return
	}
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup
	for _, it := range items {
		wg.Add(1)
		sem <- struct{}{}
		go func(it models.Page) {
			defer wg.Done()
			defer func() { <-sem }()
			fn(it)
		}(it)
	}
	wg.Wait()
}

// distinctLangs returns the sorted set of languages present across pages and
// posts, so every item lands in exactly one language batch (non-i18n: [""]).
func distinctLangs(pages, posts []models.Page) []string {
	set := map[string]bool{}
	for _, p := range pages {
		set[p.Lang] = true
	}
	for _, p := range posts {
		set[p.Lang] = true
	}
	return sortedKeys(set)
}

func (g *Generator) generateSite() error {
	outputPath := g.config.OutputDir
	if err := g.ensureDir(outputPath); err != nil {
		return err
	}

	// Generate index page
	if err := g.generateIndex(); err != nil {
		return fmt.Errorf("generating index: %w", err)
	}

	// Render pages and posts, per language, on a worker pool (BUILD-PARALLEL).
	g.renderContent()
	if err := g.finishRender(); err != nil {
		return err
	}

	// Category archives are now driven by the registry as a folded built-in (#44);
	// see renderFoldedBuiltin. Sitemap/feeds still use their own category paths.

	// Series landing pages (AX-005) are now driven by the registry as a folded
	// built-in (#44); see renderFoldedBuiltin.

	// Tag archives (BLOG-004) are now driven by the registry as a folded built-in
	// (#44); see renderFoldedBuiltin. g.tagSlugs is populated there before the
	// sitemap/feeds run.

	// Author archives (BLOG-005) are now folded into generateTaxonomies, the single
	// taxonomy driver (#44); g.authorSlugs is populated there.

	// Generate every taxonomy archive — folded built-ins (category, tag, series,
	// author) and custom taxonomies — from one registry-driven entry point.
	if err := g.generateTaxonomies(); err != nil {
		return fmt.Errorf("generating taxonomies: %w", err)
	}

	// Date archives (/YYYY/, /YYYY/MM/, /YYYY/MM/DD/) run after the taxonomies,
	// so a listing that yields to real content sees the whole output tree. Opt-in
	// via date_archives; until #159 the key was accepted and nothing ran.
	if err := g.generateDateArchives(); err != nil {
		return fmt.Errorf("generating date archives: %w", err)
	}

	// A custom post type's own section — /realizacje/ — which the source CMS
	// renders from has_archive and which is therefore in no export (#165).
	if err := g.generateTypeArchives(); err != nil {
		return fmt.Errorf("generating content-type archives: %w", err)
	}

	// Alias stubs are written last, once every real page exists. Writing them
	// during the parallel render made the "collides with an existing page" check
	// a race against a half-written output tree: the warning appeared or not
	// depending on scheduling, and two pages claiming the same alias raced to
	// write the same file (BUILD-PARALLEL follow-up).
	g.flushAliasStubs()

	return nil
}

// Pager carries pagination state to the index template (BLOG-003). Zero value
// (Total 1) represents an un-paginated single index page.
type Pager struct {
	Current int    // 1-based current page
	Total   int    // total number of pages
	PerPage int    // posts per page
	PrevURL string // "" on the first page
	NextURL string // "" on the last page
	// Pages is every page with its address, in order (#156). Prev/next is
	// enough for "← →" and not enough for the control most themes draw: a
	// reader on page six reaches page two by clicking 2, not by stepping back
	// four times. A template cannot build these itself — PrevURL and NextURL
	// are opaque, and deriving /page/4/ from them means guessing a URL shape
	// that language prefixes and posts_page already change.
	Pages []PagerPage
}

// PagerPage is one entry of a numbered pagination control.
type PagerPage struct {
	Number   int
	URL      string
	Current  bool
	Ellipsis bool // a gap in a windowed control, drawn as "…"
}

// Window returns the pages a long control shows: the first, the last, and
// radius pages either side of the current one, with an Ellipsis entry standing
// in for each gap — the shape WordPress draws, so a migrated theme's
// .page-numbers markup keeps working. A run short enough to show whole comes
// back whole.
//
// It is a method so a theme chooses: {{range .Pager.Pages}} for every page,
// {{range .Pager.Window 2}} for the windowed form.
func (p Pager) Window(radius int) []PagerPage {
	if radius < 0 {
		radius = 0
	}
	var out []PagerPage
	for _, page := range p.Pages {
		near := page.Number <= 1 || page.Number >= p.Total ||
			(page.Number >= p.Current-radius && page.Number <= p.Current+radius)
		if near {
			out = append(out, page)
			continue
		}
		// One ellipsis per gap, not one per hidden page.
		if len(out) > 0 && !out[len(out)-1].Ellipsis {
			out = append(out, PagerPage{Ellipsis: true})
		}
	}
	return out
}

// withPages fills Pages using the caller's own URL builder, so every pager
// spells addresses the way the listing that owns it does.
func (p Pager) withPages(url func(n int) string) Pager {
	p.Pages = make([]PagerPage, 0, p.Total)
	for n := 1; n <= p.Total; n++ {
		p.Pages = append(p.Pages, PagerPage{Number: n, URL: url(n), Current: n == p.Current})
	}
	return p
}

// generateIndex generates the main index.html, paginated into /page/N/ when
// paginate > 0 (BLOG-003). With paginate == 0 the behaviour is unchanged: a single
// index page listing every post.
func (g *Generator) generateIndex() error {
	if g.config.I18n.Enabled {
		for _, lang := range g.siteData.Languages {
			g.currentLang = lang.Code
			g.siteData.Language = lang
			g.siteData.LanguagePages = languagePages(g.siteData.Pages, lang.Code)
			g.siteData.LanguagePosts = languagePages(g.siteData.Posts, lang.Code)
			prefix := ssgi18n.Prefix(lang.Code, g.config.DefaultLanguage, g.config.I18n)
			prefix, generate := g.indexTarget(prefix, lang.Code)
			if !generate {
				continue
			}
			if err := g.generateLanguageIndex(g.siteData.LanguagePosts, prefix); err != nil {
				return err
			}
		}
		return nil
	}
	prefix, generate := g.indexTarget("", "")
	if !generate {
		return nil
	}
	return g.generateLanguageIndex(g.siteData.Posts, prefix)
}

// indexTarget resolves where one language's post listing is written, honouring
// a content page that claims the site root (#129).
func (g *Generator) indexTarget(langPrefix, lang string) (prefix string, generate bool) {
	front := rootPage(g.siteData.Pages, lang, langPrefix)
	prefix, ok := g.postsListingPrefix(langPrefix, front != nil)
	g.reportFrontPage(front, prefix, ok)
	return prefix, ok
}

// listingTarget is indexTarget without the report: where a language's post
// listing is written, for the listings that name each other (#321).
func (g *Generator) listingTarget(lang string) (string, bool) {
	langPrefix := g.languagePrefix(lang)
	return g.postsListingPrefix(langPrefix, rootPage(g.siteData.Pages, lang, langPrefix) != nil)
}

func (g *Generator) generateLanguageIndex(posts []models.Page, prefix string) error {
	per := g.config.Paginate
	root := filepath.Join(g.config.OutputDir, prefix)
	if err := g.ensureDir(root); err != nil {
		return err
	}
	g.recordPostsListing(prefix)

	if per <= 0 || len(posts) <= per {
		return g.renderIndexPage(posts, Pager{Current: 1, Total: 1, PerPage: per},
			filepath.Join(root, indexHTMLName))
	}

	total := (len(posts) + per - 1) / per
	for page := 1; page <= total; page++ {
		start := (page - 1) * per
		end := start + per
		if end > len(posts) {
			end = len(posts)
		}
		pager := Pager{Current: page, Total: total, PerPage: per}
		if page > 1 {
			pager.PrevURL = pageURLWithPrefix(prefix, page-1)
		}
		if page < total {
			pager.NextURL = pageURLWithPrefix(prefix, page+1)
		}
		pager = pager.withPages(func(n int) string { return pageURLWithPrefix(prefix, n) })

		outPath := filepath.Join(root, indexHTMLName)
		if page > 1 {
			outPath = filepath.Join(root, "page", fmt.Sprintf("%d", page), indexHTMLName)
			if err := g.ensureParent(outPath); err != nil {
				return err
			}
		}
		if err := g.renderIndexPage(posts[start:end], pager, outPath); err != nil {
			return err
		}
	}
	return nil
}

// recordPostsListing notes that a post listing is being written under prefix, so
// generateSitemap can name it (#244). Only the first page is recorded: the
// paginated tail is deliberately left out of the sitemap, the hub page is not.
func (g *Generator) recordPostsListing(prefix string) {
	if g.postsListings == nil {
		g.postsListings = make(map[string]string)
	}
	lang := ""
	if g.config.I18n.Enabled {
		lang = g.currentLang
	}
	g.postsListings[strings.Trim(prefix, "/")] = lang
}

// pageURLWithPrefix returns the URL for paginated index page n under prefix
// (page 1 is the section root; an empty prefix means the site root).
func pageURLWithPrefix(prefix string, n int) string {
	root := "/"
	if prefix != "" {
		root += strings.Trim(prefix, "/") + "/"
	}
	if n <= 1 {
		return root
	}
	return fmt.Sprintf("%spage/%d/", root, n)
}

// renderIndexPage renders one index page with the given posts and pager.
func (g *Generator) renderIndexPage(posts []models.Page, pager Pager, outPath string) error {
	pages := g.siteData.Pages
	if g.config.I18n.Enabled {
		pages = g.siteData.LanguagePages
	}
	listing := g.listingTranslations()
	data := struct {
		Site             *models.SiteData
		Posts            []models.Page
		Pages            []models.Page
		Domain           string
		Vars             map[string]interface{}
		Data             map[string]interface{}
		ExternalData     map[string]interface{}
		ExternalDataMeta map[string]externalsource.Metadata
		Pager            Pager
		HomePagesLimit   int
		HomePostsLimit   int
		// The front page renders from its own struct rather than the page map,
		// so every field a theme may read has to be named here too — a footer
		// in a shared partial is on the front page as much as anywhere (#186).
		BuildTime time.Time
		// SSG names the ssg that built the site, beside BuildTime (#338).
		SSG SSGInfo
		// Modified is the newest lastmod of the listed posts (#339).
		Modified time.Time
		// Lang, for the same reason. A theme writing <html lang="{{.Lang}}">
		// needs it on every view or on none, and the front page is the one
		// document that must not be mislabelled: it is the most linked (#208).
		Lang string
		// The head a theme writes for itself, as pages have it (#321): this
		// pager page's canonical, the listing in every language, and the
		// site's description.
		CanonicalURL string
		Translations []Translation
		Hreflang     template.HTML
		Description  string
		// The listing as an ItemList, and on the site's front listing the
		// Organization behind the site (1.8.72).
		StructuredData []map[string]interface{}
	}{
		Site:             g.siteData,
		Posts:            posts,
		Pages:            pages,
		Domain:           g.config.Domain,
		Vars:             g.config.Variables,
		Data:             g.data,
		ExternalData:     g.externalData,
		ExternalDataMeta: g.externalMeta,
		Pager:            pager,
		HomePagesLimit:   effectiveHomeLimit(g.config.HomePagesLimit, len(pages)),
		HomePostsLimit:   effectiveHomeLimit(g.config.HomePostsLimit, len(posts)),
		BuildTime:        g.buildTime,
		SSG:              g.ssgInfo(),
		Modified:         g.newestLastmod(posts),
		Lang:             g.currentLang,
		CanonicalURL:     g.servedCanonical(*g.indexPageContext(outPath)),
		Translations:     listing,
		Hreflang:         g.hreflangHTML(listing),
		Description:      g.siteData.Description,
		StructuredData:   g.indexStructuredData(outPath, posts),
	}
	// Render with a page context so the SEO block applies (#109). Without one,
	// `if page != nil` in the render transform skipped OpenGraph, JSON-LD and
	// hreflang for the home page entirely — the page a crawler reaches first,
	// and the only sensible home for site-level structured data. It also left
	// derivedLD's WebSite branch unreachable, since the sole page that selects
	// it never arrived. Feed autodiscovery had the same shape and was fixed for
	// feeds alone in #86.
	return g.renderPageTemplate(indexHTMLName, outPath, data, g.indexPageContext(outPath), false)
}

// indexPageContext synthesises the page record the home page never had.
//
// Link carries the index's own URL rather than always "/", so a paginated
// /page/2/ declares itself and is not canonicalised onto the first page.
func (g *Generator) indexPageContext(outPath string) *models.Page {
	rel, err := filepath.Rel(g.config.OutputDir, outPath)
	if err != nil {
		rel = indexHTMLName
	}
	link := "/" + filepath.ToSlash(filepath.Dir(rel)) + "/"
	if link == "/./" {
		link = "/"
	}
	// The root listing is named by the domain; a site wanting a better name
	// sets `name` in the home entry of schema_defaults, which outranks this.
	// A listing posts_page moved is named after the page at its address (#442).
	return &models.Page{Title: g.listingTitle(link), Type: "page", Link: link}
}

// getOutputPaths returns one or more output file paths based on PageFormat config.
// "directory" (default): slug/index.html
// "flat": slug.html
// "both": slug/index.html AND slug.html
// Special case: "404" always generates 404.html in root for Cloudflare Pages/Netlify compatibility
// ensureWithinOutput verifies that the resolved output path stays within the
// configured OutputDir. Defense-in-depth against path traversal from untrusted
// slug/link values (e.g. from a remote mddb server) — complements the
// sanitization in models.Page.GetOutputPath (SEC-001).
func (g *Generator) ensureWithinOutput(p string) error {
	root := filepath.Clean(g.config.OutputDir)
	clean := filepath.Clean(p)
	if clean != root && !strings.HasPrefix(clean, root+string(os.PathSeparator)) {
		return fmt.Errorf("output path %q escapes output directory %q", p, root)
	}
	return nil
}

func (g *Generator) getOutputPaths(subPath string) []string {
	// Special handling for 404 page - always generate as flat file for static hosting compatibility
	if subPath == "404" {
		return []string{filepath.Join(g.config.OutputDir, "404.html")}
	}

	// The front page is index.html at the root whatever page_format says: "flat"
	// would otherwise write a file literally called ".html" (#129).
	if isRootOutputPath(subPath) {
		return []string{filepath.Join(g.config.OutputDir, indexHTMLName)}
	}

	// A frontmatter `link:` that already names a file is final — page_format has
	// nothing left to decide. Suffixing it produced "validator.html.html" under
	// flat, and a directory literally named "validator.html/" under directory (#81).
	if models.HasPageExtension(subPath) {
		return []string{filepath.Join(g.config.OutputDir, subPath)}
	}

	switch g.config.PageFormat {
	case "flat":
		return []string{filepath.Join(g.config.OutputDir, subPath+".html")}
	case "both":
		return []string{
			filepath.Join(g.config.OutputDir, subPath, indexHTMLName),
			filepath.Join(g.config.OutputDir, subPath+".html"),
		}
	default: // "directory" or empty
		return []string{filepath.Join(g.config.OutputDir, subPath, indexHTMLName)}
	}
}

// generatePage generates a single page
func (g *Generator) generatePage(page models.Page) error {
	// A page that resolves to the site root IS the front page (#129): it is
	// written to index.html, and the post listing moved to posts_page (or was
	// not generated) before this ran. But only the ONE page rootPage picked —
	// a second claimant would overwrite it, and which document a site leads
	// with would be decided by render order (#234).
	outputSubPath := page.GetOutputPath()
	if g.isLanguageRootPage(page) && !g.isDesignatedFrontPage(page) {
		fmt.Printf("   ⚠️  Skipping page '%s' (slug: %s) — the site root already belongs to the front page (#234)\n",
			page.Title, page.Slug)
		fmt.Printf("      Hint: give it a real path in 'link', or remove the extra link: \"/\"\n")
		return nil
	}

	// Convert page to flat map with Extra fields at top level
	data := g.pageToTemplateData(page, false)
	// The front page carries the site's Organization, as the post listing
	// does when it is the one at the root (#442).
	if blocks := g.frontPageStructuredData(page); blocks != nil {
		data[structuredDataKey] = blocks
	}

	// A page that asked to paginate gets page 1's slice and pager in its
	// ordinary context; pages 2..N are written after it (#267).
	chunks := g.pageChunks(page)
	if len(chunks) > 0 {
		applyChunk(data, chunks[0])
	}

	// Use custom layout/template if specified, otherwise default to page.html.
	// Decided once: it depends on the page, not on which of its paths is written.
	templateName := pageHTMLName
	if page.Layout != "" {
		templateName = g.layoutTemplateName(page.Layout)
	} else if page.Template != "" {
		templateName = page.Template + ".html"
	}

	for _, outputPath := range g.getOutputPaths(outputSubPath) {
		if err := g.writePageAt(page, outputPath, templateName, data); err != nil {
			return err
		}
	}

	if len(chunks) > 1 {
		if err := g.renderPagedTail(page, chunks, templateName); err != nil {
			return err
		}
	}

	g.writeAliasStubs(page)
	g.runPostPageHook(page)
	return nil
}

// writePageAt renders one of a page's output paths, with the assets that sit
// beside it. page_format: both gives a page two, which is why this is a loop's
// body rather than the page's whole story.
func (g *Generator) writePageAt(page models.Page, outputPath, templateName string, data map[string]interface{}) error {
	// Reject any path that escapes the output directory (SEC-001).
	if err := g.ensureWithinOutput(outputPath); err != nil {
		return err
	}
	// What this page's output depends on, recorded for the next build whether
	// or not this one is incremental (GO-094).
	g.recordPageOutput(page, outputPath)
	if g.skipUnchanged(outputPath) {
		return nil
	}
	outputDir := filepath.Dir(outputPath)
	if err := g.ensureDir(outputDir); err != nil {
		return err
	}

	// Co-located assets go only to the directory-style path, to avoid duplicates.
	if page.SourceDir != "" && strings.HasSuffix(outputPath, indexHTMLName) {
		// Its only failure is creating outputDir, which ensureDir above has
		// just done; a file that cannot be copied is reported inside.
		_ = g.copyColocatedAssets(page.SourceDir, outputDir, page.Content)
	}

	// Render + per-file transforms (SEO/math/relative/prettify/minify) in a
	// single write (PERF-005).
	if err := g.renderPageOrFallback(templateName, outputPath, data, page); err != nil {
		return err
	}
	g.writePageOutputs(page, outputPath)
	return nil
}

// renderPageOrFallback renders through the page's chosen template, falling back
// to page.html when that template does not exist — a layout named in
// frontmatter is a request, and a missing one should not lose the page.
func (g *Generator) renderPageOrFallback(templateName, outputPath string, data map[string]interface{}, page models.Page) error {
	err := g.renderPageTemplate(templateName, outputPath, data, &page, false)
	if err == nil {
		return nil
	}
	if !strings.Contains(err.Error(), "no such template") && !strings.Contains(err.Error(), "is undefined") {
		return err
	}
	return g.renderPageTemplate(pageHTMLName, outputPath, data, &page, false)
}

// runPostPageHook runs post_page hooks for a rendered page (PLAT-001). Failures are
// non-fatal — a page hook should not abort the whole build — and are logged.
func (g *Generator) runPostPageHook(page models.Page) {
	if len(g.config.Hooks["post_page"]) == 0 {
		return
	}
	if err := g.runHooks("post_page", map[string]string{"SSG_PAGE_PATH": page.GetOutputPath()}); err != nil {
		fmt.Printf("   ⚠️  post_page hook: %v\n", err)
	}
}

// generatePost generates a single post
func (g *Generator) generatePost(post models.Page) error {
	// Same guard as generatePage: a post whose link has no path resolves to an
	// empty output path and would silently overwrite the homepage (GO-023).
	outputSubPath := post.GetOutputPath()
	if outputSubPath == "" || outputSubPath == "." {
		fmt.Printf("   ⚠️  Skipping post '%s' (slug: %s) - would overwrite main index.html\n", post.Title, post.Slug)
		fmt.Printf("      Hint: Change the 'link' field in frontmatter or use a different slug\n")
		return nil
	}

	// Convert post to flat map with Extra fields at top level
	data := g.pageToTemplateData(post, true)

	outputPaths := g.getOutputPaths(outputSubPath)
	for _, outputPath := range outputPaths {
		// Reject any path that escapes the output directory (SEC-001).
		if err := g.ensureWithinOutput(outputPath); err != nil {
			return err
		}
		g.recordPageOutput(post, outputPath)
		if g.skipUnchanged(outputPath) {
			continue
		}
		outputDir := filepath.Dir(outputPath)
		if err := g.ensureDir(outputDir); err != nil {
			return err
		}

		// Copy co-located assets only to the directory-style path (avoid duplicates)
		if post.SourceDir != "" && strings.HasSuffix(outputPath, indexHTMLName) {
			// Its only failure is creating outputDir, which ensureDir above has
			// just done; a file that cannot be copied is reported inside.
			_ = g.copyColocatedAssets(post.SourceDir, outputDir, post.Content)
		}

		// Render + per-file transforms in a single write (PERF-005).
		if err := g.renderPageTemplate(postHTMLName, outputPath, data, &post, true); err != nil {
			return err
		}
		g.writePageOutputs(post, outputPath)
	}

	g.writeAliasStubs(post)
	g.runPostPageHook(post)
	return nil
}

// writeAliasStubs records each alias of a page: a 301 for the _redirects file
// (GO-063) and, unless alias_stubs is off, a meta-refresh stub for non-Cloudflare
// hosts (SEO-002). Alias paths are sanitized and confined to the output root
// (SEC-001); aliases are excluded from the sitemap because they are not real
// pages.
//
// It only records — flushAliasStubs writes the files once rendering is done. It
// runs on the render worker pool, where writing immediately made the "collides
// with an existing page" check race a half-written output tree.
func (g *Generator) writeAliasStubs(page models.Page) {
	if len(page.Aliases) == 0 {
		return
	}
	target := page.GetURL()
	// Site-wide alias_stubs default, overridable per page via frontmatter
	// alias_stubs: emit only the 301 (no duplicate copy) or force the stub (#65).
	writeStub := !g.config.AliasStubsOff
	if page.AliasStubs != nil {
		writeStub = *page.AliasStubs
	}
	for _, alias := range page.Aliases {
		rel := models.SanitizeRelPath(alias)
		if g.config.I18n.Enabled && page.LangPrefix != "" {
			rel = models.SanitizeRelPath(page.LangPrefix + "/" + rel)
		}
		if rel == "" || rel == "." {
			continue
		}
		// Record the alias as a 301 for the _redirects file (GO-063), and queue
		// its stub for flushAliasStubs. Both are guarded: this runs on the
		// parallel render pool.
		g.aliasMu.Lock()
		g.aliasRedirects = append(g.aliasRedirects, RedirectRule{From: "/" + rel, To: target, Status: 301})
		if writeStub {
			g.aliasStubs = append(g.aliasStubs, aliasStubReq{alias: alias, rel: rel, target: target})
		}
		g.aliasMu.Unlock()
	}
}

// writeAliasStub writes one meta-refresh stub page for an alias, confined to
// the output root and skipped when it would collide with a real page (SEO-002).
// aliasStubReq is one alias stub queued during rendering (BUILD-PARALLEL).
type aliasStubReq struct {
	alias, rel, target string
}

// flushAliasStubs writes the alias stubs collected during rendering. It runs
// after every real page exists, so the collision check below is meaningful, and
// it walks the requests in a fixed order so duplicate aliases resolve the same
// way on every build.
func (g *Generator) flushAliasStubs() {
	g.aliasMu.Lock()
	reqs := append([]aliasStubReq(nil), g.aliasStubs...)
	g.aliasMu.Unlock()

	sort.Slice(reqs, func(i, j int) bool {
		if reqs[i].rel != reqs[j].rel {
			return reqs[i].rel < reqs[j].rel
		}
		return reqs[i].target < reqs[j].target
	})
	written := make(map[string]bool, len(reqs))
	for _, r := range reqs {
		// First request for a path wins; with the sort above that is deterministic
		// rather than whichever worker happened to finish first.
		if written[r.rel] {
			fmt.Printf("   ⚠️  Alias %q declared more than once; keeping the first target\n", r.alias)
			continue
		}
		written[r.rel] = true
		g.writeAliasStub(r.alias, r.rel, r.target)
	}
}

func (g *Generator) writeAliasStub(alias, rel, target string) {
	outPath := filepath.Join(g.config.OutputDir, rel, indexHTMLName)
	if strings.HasSuffix(strings.ToLower(rel), ".html") {
		outPath = filepath.Join(g.config.OutputDir, rel)
	}
	if err := g.ensureWithinOutput(outPath); err != nil {
		fmt.Printf("   ⚠️  Skipping unsafe alias %q: %v\n", alias, err)
		return
	}
	if _, err := os.Stat(outPath); err == nil {
		fmt.Printf("   ⚠️  Alias %q collides with an existing page; skipping\n", alias)
		return
	}
	if err := g.ensureParent(outPath); err != nil {
		fmt.Printf("   ⚠️  Alias %q: %v\n", alias, err)
		return
	}
	// Alias stubs get the same per-file transforms as rendered pages (PERF-005),
	// matching the former tree-walk behaviour (minify/prettify/relative links).
	stub := g.transformHTMLPage(aliasStubHTML(target), nil, false)
	// #nosec G306 -- Web content files need to be world-readable
	if err := os.WriteFile(outPath, []byte(stub), 0644); err != nil {
		fmt.Printf("   ⚠️  Alias %q: %v\n", alias, err)
	}
}

// servedCanonical returns the page's canonical URL as the host will answer it
// (#103).
//
// pretty_urls fed link checking only, so a site on a host that strips
// extensions published canonical tags, og:url and a sitemap naming URLs that
// 308 — the one thing a canonical tag must not do. It is invisible locally,
// because resolution against the output directory is not how the host answers,
// and check_redirects made it easier to miss by reporting the links *between*
// pages while staying silent about each page's own declared identity.
//
// Feed entries deliberately keep the raw canonical: a reader keys an item on
// its id, so rewriting those would re-deliver every post already read.
func (g *Generator) servedCanonical(page models.Page) string {
	return g.servedURL(page.GetCanonical(g.config.Domain))
}

// pageCanonical is the canonical a page declares: the URL it names (front
// matter or content_map `canonical:`, #473), else its own served URL.
//
// og:url, .CanonicalURL and the JSON-LD url read it, so they agree with the
// <link rel="canonical"> a theme writes. The sitemap, feeds, breadcrumbs and
// hreflang keep servedCanonical: they list the address the page is served at.
func (g *Generator) pageCanonical(page models.Page) string {
	if declared := page.DeclaredCanonical(g.config.Domain); declared != "" {
		return declared
	}
	return g.servedCanonical(page)
}

// warnPrettyURLMismatch reports the one combination this release makes newly
// dangerous (#103).
//
// pretty_urls used to feed link checking only, so `true` on a host that does
// not append a trailing slash was merely a wrong suggestion in a report. Now it
// decides the canonical tag, og:url and the sitemap, so the same setting
// publishes URLs the host will redirect. Cloudflare Pages strips the extension
// and adds no slash, so `strip-slash` plus a Cloudflare deploy is provably the
// wrong pairing and is worth saying out loud rather than leaving to be noticed
// in a crawl report weeks later.
func (g *Generator) warnPrettyURLMismatch() {
	if g.config.PrettyURLs != models.PrettyStripSlash {
		return
	}
	if !strings.EqualFold(strings.TrimSpace(g.config.Deploy), "cloudflare") {
		return
	}
	fmt.Println("   ⚠️  pretty_urls is strip-slash (the meaning of `true`), but Cloudflare Pages serves /page.html at /page with no trailing slash.")
	fmt.Println("       Canonical tags, og:url and sitemap entries will name URLs Pages redirects. Use `pretty_urls: strip`.")
}

// servedURL applies the host's URL handling to an absolute site URL.
func (g *Generator) servedURL(raw string) string {
	if !g.config.PrettyURLs.Enabled() {
		return raw
	}
	prefix := "https://" + g.config.Domain
	if !strings.HasPrefix(raw, prefix) {
		return raw
	}
	return prefix + g.config.PrettyURLs.ServedURL(strings.TrimPrefix(raw, prefix))
}

// buildOpenGraph renders OpenGraph + Twitter Card + JSON-LD markup for a page (SEO-003).
func (g *Generator) buildOpenGraph(page models.Page, isPost bool) string {
	return g.socialMeta(page, isPost) + g.buildJSONLD(page, isPost)
}

// socialMeta renders the OpenGraph and Twitter Card tags alone, so the
// structured data can be decided on its own (#349).
func (g *Generator) socialMeta(page models.Page, isPost bool) string {
	title := page.Title
	desc := page.Description
	url := g.pageCanonical(page)
	ogType := "website"
	if isPost {
		ogType = "article"
	}
	// HTML-escape attribute values. Go's %q backslash-escapes inner quotes,
	// which HTML parsers read as end-of-attribute — an attribute-injection
	// vector via untrusted titles/descriptions (SEC-015).
	var b strings.Builder
	fmt.Fprintf(&b, `<meta property="og:title" content="%s">`+"\n", stdhtml.EscapeString(title))
	if desc != "" {
		fmt.Fprintf(&b, `<meta property="og:description" content="%s">`+"\n", stdhtml.EscapeString(desc))
	}
	fmt.Fprintf(&b, `<meta property="og:type" content="%s">`+"\n", stdhtml.EscapeString(ogType))
	if !page.IsNotFound() { // the error page has no address of its own (#333)
		fmt.Fprintf(&b, `<meta property="og:url" content="%s">`+"\n", stdhtml.EscapeString(url))
	}
	if page.Locale != "" {
		fmt.Fprintf(&b, `<meta property="og:locale" content="%s">`+"\n", stdhtml.EscapeString(strings.ReplaceAll(page.Locale, "-", "_")))
		for _, tr := range page.Translations {
			if !tr.IsCurrent && tr.Locale != "" {
				fmt.Fprintf(&b, `<meta property="og:locale:alternate" content="%s">`+"\n", stdhtml.EscapeString(strings.ReplaceAll(tr.Locale, "-", "_")))
			}
		}
	}
	image := pageImage(page)
	if image != "" {
		fmt.Fprintf(&b, `<meta property="og:image" content="%s">`+"\n", stdhtml.EscapeString(g.socialURL(image)))
		b.WriteString(g.ogCardSizeMeta(page))
	}
	fmt.Fprintf(&b, `<meta name="twitter:card" content="summary_large_image">`+"\n")
	fmt.Fprintf(&b, `<meta name="twitter:title" content="%s">`+"\n", stdhtml.EscapeString(title))
	if desc != "" {
		fmt.Fprintf(&b, `<meta name="twitter:description" content="%s">`+"\n", stdhtml.EscapeString(desc))
	}
	// twitter:image mirrors og:image so summary_large_image cards render the
	// featured image; both stay as authored and are extension-rewritten to the
	// emitted .webp by the webp reference pass, same as in-content <img> (#64).
	if image != "" {
		fmt.Fprintf(&b, `<meta name="twitter:image" content="%s">`+"\n", stdhtml.EscapeString(g.socialURL(image)))
	}
	return b.String()
}

// aliasStubHTML returns a minimal redirect page (meta-refresh + canonical +
// noindex) pointing at target (SEO-002).
func aliasStubHTML(target string) string {
	esc := template.HTMLEscapeString(target)
	return "<!doctype html>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n" +
		"<meta http-equiv=\"refresh\" content=\"0; url=" + esc + "\">\n" +
		"<link rel=\"canonical\" href=\"" + esc + "\">\n" +
		"<meta name=\"robots\" content=\"noindex\">\n<title>Redirecting…</title>\n</head>\n" +
		"<body>Redirecting to <a href=\"" + esc + "\">" + esc + "</a>.</body>\n</html>\n"
}

// generateCategories generates category listing pages
func (g *Generator) generateCategories() error {
	categoryPosts := make(map[int][]models.Page)

	for _, post := range g.siteData.Posts {
		for _, catID := range post.Categories {
			categoryPosts[catID] = append(categoryPosts[catID], post)
		}
	}

	for catID, posts := range categoryPosts {
		cat, ok := g.siteData.Categories[catID]
		if !ok {
			continue
		}

		sorted := sortPostsByDate(posts)

		// Sanitize the category slug so a malicious value cannot escape the
		// output directory, then verify the final path (SEC-001).
		// A nested category renders where the source site served it —
		// /category/<parent>/<child>/ — and the flat path it used to occupy
		// becomes a redirect, so links that survived the migration still land
		// on the archive (#138).
		// The address the source site serves this archive at, which the export
		// records in `link` — a site that dropped WordPress's /category/ base
		// serves /realizacje/<term>/, and building /category/realizacje/<term>/
		// 404s every archive link the migrated content carries (#143). Falls
		// back to the built-in category/<parent>/<child> layout (#138).
		archivePath := models.CategoryArchivePath(cat, g.siteData.Categories, "category")
		defaultPath := "category/" + models.SanitizeRelPath(cat.Slug)
		if archivePath != defaultPath {
			g.addArchiveRedirect(defaultPath, archivePath)
		}
		catSlug := strings.TrimPrefix(archivePath, "category/")
		// Explicit content wins over the auto category archive (GO-050).
		if owner, taken := g.archiveURLOwner("category", catSlug); taken {
			fmt.Printf("   ⚠️  Skipping auto category archive /category/%s/: %s already owns that URL\n", catSlug, owner)
			continue
		}
		outputPath := filepath.Join(g.config.OutputDir, filepath.FromSlash(archivePath), indexHTMLName)
		if err := g.ensureWithinOutput(outputPath); err != nil {
			fmt.Printf("   ⚠️  Warning: skipping category %q with unsafe slug: %v\n", cat.Slug, err)
			continue
		}
		// A category archive is paginated exactly like every other term archive
		// (#149): `paginate` used to apply to the index only, so a migrated
		// site's /category/blog/ shipped 205 articles in one file while
		// /category/blog/page/2/ did not exist. One chunk per page, each
		// carrying its own pager.
		for _, chunk := range paginateTerm(sorted, g.archivePerPage(), "/"+archivePath+"/") {
			pagePath := outputPath
			if chunk.Pager.Current > 1 {
				pagePath = filepath.Join(g.config.OutputDir, filepath.FromSlash(archivePath),
					"page", fmt.Sprintf("%d", chunk.Pager.Current), indexHTMLName)
			}
			if err := g.ensureParent(pagePath); err != nil {
				return err
			}
			data := g.archiveData("category", cat.Name, cat, chunk.Posts, chunk.Pager, g.currentLang, archivePath)
			if err := g.renderTemplate(categoryHTMLName, pagePath, data); err != nil {
				fmt.Printf("   ⚠️  Warning: failed to generate category %s: %v\n", cat.Slug, err)
				break
			}
			// Only a written archive may reach the sitemap (#228): a render
			// failure above breaks out before this line, and a term that never
			// enters this loop was never rendered at all.
			if chunk.Pager.Current == 1 {
				if g.categoryArchives == nil {
					g.categoryArchives = make(map[int]string)
				}
				g.categoryArchives[catID] = archivePath
			}
		}
	}

	return nil
}

// archivePerPage is how many posts an archive page holds. `paginate` is the
// site-wide setting; 0 means "one page", which is what an unpaginated site has
// always produced.
func (g *Generator) archivePerPage() int {
	if g.config.Paginate > 0 {
		return g.config.Paginate
	}
	return 0
}

// executedByFileName lists the template names ssg executes directly by file
// name; a define-shell under one of these names is almost certainly a theme
// bug worth flagging (GO-051).
var executedByFileName = []string{
	indexHTMLName, postHTMLName, pageHTMLName, categoryHTMLName,
	tagHTMLName, seriesHTMLName, authorHTMLName,
	"taxonomy.html", "taxonomy-term.html", "archive.html",
}

// layoutTemplateName resolves frontmatter `layout: <name>` to a parsed template
// name. ParseGlob registers a template under its BASE filename, so a theme's
// layouts/blog.html is parsed as "blog.html" — looking only for
// "layouts/blog.html" matched nothing, and the page fell back to page.html
// without a word, which made the documented layout feature impossible to use
// (GO-058). Both spellings are accepted, path form first, so a theme that
// already writes {{define "layouts/blog.html"}} keeps working.
func (g *Generator) layoutTemplateName(layout string) string {
	pathForm := "layouts/" + layout + ".html"
	if g.tmpl == nil {
		return pathForm
	}
	for _, name := range []string{pathForm, layout + ".html"} {
		if g.tmpl.Lookup(name) != nil {
			return name
		}
	}
	return pathForm // unresolved: the caller still falls back to page.html
}

// warnShellTemplates flags theme files that ssg executes by file name but
// whose body is empty because the file only holds {{define}} blocks for OTHER
// names — e.g. author.html copied from category.html with the define still
// reading "category.html". Such shells silently fall back (GO-051); the
// warning tells the author how to activate the file.
func warnShellTemplates(tmpl *template.Template, quiet bool) {
	if quiet || tmpl == nil {
		return
	}
	for _, name := range executedByFileName {
		t := tmpl.Lookup(name)
		if t == nil || t.Tree == nil || t.Tree.Root == nil {
			continue
		}
		if strings.TrimSpace(t.Tree.Root.String()) == "" {
			fmt.Printf("   ⚠️  Template file %s only contains {{define}} blocks for other names — "+
				"rename a define to %q to activate it (falling back for now)\n", name, name)
		}
	}
}

// renderTemplate renders a template to a file, dispatching to the configured
// non-Go engine when one is active (GO-007).
func (g *Generator) renderTemplate(templateName, outputPath string, data interface{}) error {
	return g.renderPageTemplate(templateName, outputPath, data, nil, false)
}

// contentContextValue returns the template-context value for root .Content: the
// page Markdown rendered to final HTML through the same pipeline as safeHTML, so
// a theme printing {{ .Content }} gets rendered output rather than raw Markdown
// (#127). The pipeline sanitizes when --sanitize-html is on, so the rendered
// value is safe to mark as HTML (SEC-014). Before the funcs are wired (or in a
// bare Generator) it falls back to the raw cast.
func (g *Generator) contentContextValue(content string) interface{} {
	if g.renderContentFn != nil {
		return g.renderContentFn(content) // rendered (and sanitized when enabled)
	}
	// Fallback before the funcs are wired (bare Generator): with the sanitizer
	// on, hand back a plain string so a theme printing {{ .Content }} auto-escapes
	// raw untrusted HTML rather than trusting it (SEC-014).
	if g.sanitizer != nil {
		return content
	}
	return template.HTML(content) // #nosec G203 -- SSG intentionally renders user's markdown as HTML
}

// pageToTemplateData converts a Page to a map for templates, flattening Extra fields to top level
// This allows templates to use {{.dupa}} instead of {{.Page.Extra.dupa}}
func (g *Generator) pageToTemplateData(page models.Page, isPost bool) map[string]interface{} {
	// The language context (currentLang, Site.Language/LanguagePages/Posts) is set
	// once per language batch by setLanguageContext before that language's pages
	// render, so this function only READS the shared site view — which is what
	// makes per-page rendering safe to run in parallel (BUILD-PARALLEL).
	data := map[string]interface{}{
		"Site":             g.siteData,
		"Domain":           g.config.Domain,
		"Vars":             g.config.Variables,
		"Data":             g.data,
		"ExternalData":     g.externalData,
		"ExternalDataMeta": g.externalMeta,
		// i18n (PLAT-005)
		"Languages":       g.config.Languages,
		"DefaultLanguage": g.config.DefaultLanguage,
		"Translations":    g.currentTranslations(page),
		"Hreflang":        g.hreflangTags(page),
		// Standard Page fields
		"ID":       page.ID,
		"Title":    page.Title,
		"Slug":     page.Slug,
		"Date":     g.pageDate(page, page.Date),     // rendered in the configured zone (I18N-001)
		"Modified": g.pageDate(page, page.Modified), // rendered in the configured zone (I18N-001)
		// HasDate / HasModified: the author wrote it, as opposed to a file
		// mtime or store timestamp standing in (#500).
		"HasDate":     page.HasDate(),
		"HasModified": page.HasModified(),
		// LastModified is the page's sitemap <lastmod> — the Git commit date
		// under lastmod_from_git, else the written modified or date — so a theme
		// can print the date the sitemap claims. .Modified keeps meaning the
		// front matter's own, because themes test it to show "updated" (#519).
		"LastModified": g.pageDate(page, g.sitemapLastmod(page)),
		"Status":       page.Status,
		"Type":         page.Type,
		"Link":         page.Link,
		// IsFrontPage lets a theme write the front page's own <title> — the
		// site's name and tagline — instead of "Home - Site" on the most linked
		// document it has. The generator already knows this; a template had to
		// guess by comparing .Link against "/" and hope no language prefix or
		// custom home slug was in play (#141).
		"IsFrontPage": isRootOutputPath(page.GetOutputPath()),
		// The structured data ssg would inject, already merged in precedence
		// order (site-wide < derived < schema_defaults < frontmatter). A theme
		// that writes any JSON-LD of its own turns auto-injection off for the
		// whole page, which used to mean a hand-written FAQPage block silently
		// took the section's Recipe down with it (#158). Emitting it beside the
		// hand-written one — `{{ toJSON .Schema }}` — is the supported way to
		// have both, without reimplementing the merge in the theme.
		"Schema": g.mergedSchema(page, isPost),
		// The derived trail, ready for {{ toJSON .BreadcrumbSchema }} in a
		// theme that writes its JSON-LD by hand; nil where there is none (#351).
		"BreadcrumbSchema": g.breadcrumbLD(page),
		// When this build ran — one value for the whole build, honouring
		// SOURCE_DATE_EPOCH. `© 2007-{{.BuildTime.Year}}` is the case that
		// hits every site at once, on the same night (#186).
		"BuildTime": g.buildTime,
		"SSG":       g.ssgInfo(), // which ssg built it (#338)
		// The readers' comments a migration brought across, threaded and in
		// the order they were written (#142). Empty for a page that has none.
		"Comments":       g.commentsFor(page),
		"Author":         page.Author,
		"Categories":     page.Categories,
		"Excerpt":        page.Excerpt,
		"Content":        g.contentContextValue(page.Content),
		"URLFormat":      page.URLFormat,
		"PageFormat":     page.PageFormat,
		"SourceDir":      page.SourceDir,
		"Description":    page.Description,
		"Keywords":       page.Keywords,
		"Lang":           page.Lang,
		"Locale":         page.Locale,
		"TranslationKey": page.TranslationKey,
		"Canonical":      page.DeclaredCanonical(g.config.Domain),
		"Robots":         page.Robots,
		"Sitemap":        page.Sitemap,
		"FeaturedImage":  page.FeaturedImage,
		// The drawn share card and the source a page was built from, which
		// TEMPLATES.md lists beside FeaturedImage; the flat map lacked both,
		// so `{{.OGCard}}` was empty in page templates (#395).
		"OGCard":         page.OGCard,
		"ExternalSource": page.ExternalSource,
		"Tags":           page.Tags,
		"Category":       page.Category,
		"Layout":         page.Layout,
		"Template":       page.Template,
		// Computed metadata (BLOG-006 / AX-004 / AX-002)
		"WordCount":   page.WordCount,
		"ReadingTime": page.ReadingTime,
		"HasMath":     page.HasMath,
		"TOC":         g.tocContext(page.Content),
		// Series navigation (AX-005)
		"Series": page.Series,
		// .Sticky lets a theme mark the pinned post the way the source CMS did
		// (WordPress writes a `sticky` post class), so a migrated listing looks
		// right rather than merely being ordered right (#155).
		"Sticky":          page.Sticky,
		"SeriesPrevURL":   page.SeriesPrevURL,
		"SeriesPrevTitle": page.SeriesPrevTitle,
		"SeriesNextURL":   page.SeriesNextURL,
		"SeriesNextTitle": page.SeriesNextTitle,
		// URL helpers
		"URL":          page.GetURL(),
		"CanonicalURL": g.pageCanonical(page),
		"OutputPath":   page.GetOutputPath(),
	}

	// Keep backward compatibility - include Page/Post struct
	if isPost {
		data["Post"] = page
	} else {
		data["Page"] = page
	}

	// Flatten Extra fields to top level for direct access like {{.dupa}}
	for key, value := range page.Extra {
		// Don't overwrite standard fields
		if _, exists := data[key]; !exists {
			data[key] = value
		}
	}

	return data
}

// copyAssets copies static assets (CSS, JS, images) to output
func (g *Generator) copyAssets() error {
	templatePath := filepath.Join(g.config.TemplatesDir, g.config.Template)

	// Copy CSS
	if err := g.copyDir(filepath.Join(templatePath, "css"), filepath.Join(g.config.OutputDir, "css")); err != nil {
		if !os.IsNotExist(err) {
			return err
		}
	}

	// Copy JS
	if err := g.copyDir(filepath.Join(templatePath, "js"), filepath.Join(g.config.OutputDir, "js")); err != nil {
		if !os.IsNotExist(err) {
			return err
		}
	}

	// Copy Images
	if err := g.copyDir(filepath.Join(templatePath, "images"), filepath.Join(g.config.OutputDir, "images")); err != nil {
		if !os.IsNotExist(err) {
			return err
		}
	}

	// Copy media from content source
	sourcePath := filepath.Join(g.config.ContentDir, g.config.Source)
	mediaSourcePath := filepath.Join(sourcePath, "media")
	mediaOutputPath := filepath.Join(g.config.OutputDir, "media")

	if err := g.copyDir(mediaSourcePath, mediaOutputPath); err != nil {
		if !os.IsNotExist(err) {
			fmt.Printf("   ⚠️  Warning: couldn't copy media: %v\n", err)
		}
	} else {
		fmt.Printf("   🖼️  Copied media files\n")
	}

	return nil
}

// copyStaticDir copies the project's static directory verbatim into the output
// directory. Every file and subdirectory (e.g. downloads/, assets/, scripts/,
// styles/, manifest.json) is copied recursively, fixing #8 where only a fixed
// subset of static assets reached the output. A missing directory is a no-op so
// the step is safe for sites that do not use one.
func (g *Generator) copyStaticDir() error {
	// static_dir is optional and may not exist; static_sources must still run, so
	// the two are sequenced here rather than chained off the first one's success.
	if err := g.copyStaticDirOnly(); err != nil {
		return err
	}
	return g.copyStaticSources()
}

func (g *Generator) copyStaticDirOnly() error {
	staticDir := g.config.StaticDir
	if staticDir == "" {
		staticDir = defaultStaticDir
	}

	info, err := os.Stat(staticDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // no static/ directory — nothing to copy
		}
		return err
	}
	if !info.IsDir() {
		return nil // a file named "static" is not a passthrough directory
	}

	if err := g.copyDir(staticDir, g.config.OutputDir); err != nil {
		return err
	}

	if !g.config.Quiet {
		fmt.Printf("   📦 Copied static/ directory (%s) to output\n", staticDir)
	}
	return nil
}

// copyStaticSources copies each extra verbatim root declared in static_sources
// (#84), after static_dir, so a later entry wins on a collision — the same
// last-writer rule static_dir already has over theme assets.
//
// One static_dir is not enough when the files a site publishes verbatim already
// live elsewhere in the repository and are not copies: a specification read by
// the validator, the test suite and CI at the repo root, which must also keep
// resolving at stable public URLs. The alternatives are committing a second copy
// that drifts, or a staging script every contributor has to know about.
//
// A source may be a directory or a single file, and `dest` places it under a
// prefix in the output.
func (g *Generator) copyStaticSources() error {
	for _, src := range g.config.StaticSources {
		if err := g.copyStaticSource(src); err != nil {
			return err
		}
	}
	return nil
}

// copyStaticSource publishes one extra passthrough root.
//
// An entry names a thing to publish, so it keeps its own name by default:
// `path: xml` serves /xml/..., which is the point — those URLs already exist
// and must keep resolving. `dest:` places it somewhere else, and `dest: "."`
// spreads a directory's contents at the output root, the way static_dir does.
func (g *Generator) copyStaticSource(src models.StaticSource) error {
	path := strings.TrimSpace(src.Path)
	if path == "" {
		return nil
	}
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Printf("   ⚠️  static_sources: %s does not exist, skipping\n", path)
			return nil
		}
		return err
	}
	dest := g.staticSourceDest(src, path)
	if err := g.copyInto(path, dest, info.IsDir()); err != nil {
		return err
	}
	g.recordStaticSitemapEntry(src, dest)
	if !g.config.Quiet {
		fmt.Printf("   📦 Copied static source %s to output\n", path)
	}
	return nil
}

// staticSourceDest is where one entry lands in the output tree.
func (g *Generator) staticSourceDest(src models.StaticSource, path string) string {
	rel := strings.TrimSpace(src.Dest)
	if rel == "" {
		rel = filepath.Base(path)
	}
	dest := g.config.OutputDir
	if d := models.SanitizeRelPath(rel); d != "" && d != "." {
		dest = filepath.Join(dest, d)
	}
	return dest
}

// copyInto copies a directory or a single file to dest, making the parent for
// the file case — a directory copy makes its own.
func (g *Generator) copyInto(path, dest string, isDir bool) error {
	if isDir {
		return g.copyDir(path, dest)
	}
	if err := g.ensureParent(dest); err != nil {
		return err
	}
	return g.copyFile(path, dest)
}

// copyDir copies a directory recursively
func (g *Generator) copyDir(src, dst string) error {
	if err := g.ensureDir(dst); err != nil {
		return err
	}

	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			if err := g.copyDir(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			if err := g.copyFile(srcPath, dstPath); err != nil {
				return err
			}
		}
	}

	return nil
}

// copyFile copies a single file, stripping image metadata on the way (#176).
//
// Derivatives lose EXIF for free — the encoders write only pixels — but an
// ORIGINAL is published byte for byte, and a migration copies a whole media
// library across. A photo straight from a phone carries GPS coordinates and a
// serial number, so a site can publish the author's home address without anyone
// choosing to.
func (g *Generator) copyFile(src, dst string) error {
	if g.stripImageMetadata() && isJPEGPath(src) {
		return g.copyStrippedJPEG(src, dst)
	}
	srcFile, err := os.Open(src) // #nosec G304 -- CLI tool reads user's content files
	if err != nil {
		return err
	}
	defer func() { _ = srcFile.Close() }()

	dstFile, err := os.Create(dst) // #nosec G304 -- CLI tool creates user's output files
	if err != nil {
		return err
	}
	defer func() { _ = dstFile.Close() }()

	_, err = io.Copy(dstFile, srcFile)
	return err
}

// stripImageMetadata reports whether published images should lose their
// metadata. On unless a site asks to keep it — a photography portfolio showing
// camera settings is a real case, and it is the one that has thought about it.
func (g *Generator) stripImageMetadata() bool {
	switch strings.ToLower(strings.TrimSpace(g.config.ImageMetadata)) {
	case "keep", "preserve":
		return false
	default:
		return true
	}
}

// isJPEGPath reports whether a file is one this can strip. JPEG only: it is a
// marker-segment format, so the removal is exact rather than a re-encode that
// would cost quality.
func isJPEGPath(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg":
		return true
	}
	return false
}

// copyStrippedJPEG publishes a JPEG without its metadata segments. A file that
// cannot be parsed is copied exactly as it arrived: a corrupted image is worse
// than one carrying a location.
func (g *Generator) copyStrippedJPEG(src, dst string) error {
	data, err := os.ReadFile(src) // #nosec G304 -- CLI tool reads user's content files
	if err != nil {
		return err
	}
	cleaned := images.StripJPEGMetadata(data)
	if len(cleaned) != len(data) {
		g.recordStrippedImage()
	}
	// #nosec G306 G703 -- Web content files need to be world-readable; dst is
	// the build's own output path for a file from the site's content tree.
	return os.WriteFile(dst, cleaned, 0644)
}

// recordStrippedImage counts one cleaned image for the build's report.
func (g *Generator) recordStrippedImage() {
	g.sanitizeMu.Lock()
	defer g.sanitizeMu.Unlock()
	g.strippedImages++
}

// contentAssetExts is every file type published as a co-located asset:
// images, audio and video, documents and archives, and the data files a page
// may draw itself from (#444). docs/CONTENT.md lists them for site authors.
var contentAssetExts = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".svg": true,
	".webp": true, ".ico": true, ".bmp": true, ".tiff": true, ".avif": true,
	".mp4": true, ".webm": true, ".ogg": true, ".mp3": true, ".wav": true,
	".pdf": true, ".zip": true, ".tar": true, ".gz": true,
	".json": true, ".csv": true, ".txt": true, ".xml": true,
}

// isContentAsset returns true if the file is a non-markdown content asset (image, etc.)
func isContentAsset(name string) bool {
	return contentAssetExts[strings.ToLower(filepath.Ext(name))]
}

// copyColocatedAssets copies non-markdown files from a content source directory
// to the corresponding output directory of the generated page/post
func (g *Generator) copyColocatedAssets(sourceDir, outputDir, content string) error {
	names := g.colocatedAssetNames(sourceDir, content)
	copied := 0
	for _, name := range names {
		srcPath := filepath.Join(sourceDir, name)
		dstPath := filepath.Join(outputDir, name)

		if err := g.ensureDir(outputDir); err != nil {
			return err
		}

		if err := g.copyFile(srcPath, dstPath); err != nil {
			fmt.Printf("   ⚠️  Warning: couldn't copy co-located asset %s: %v\n", name, err)
			continue
		}
		copied++
	}

	if copied > 0 && !g.config.Quiet {
		fmt.Printf("   📎 Copied %d co-located asset(s) from %s\n", copied, filepath.Base(sourceDir))
	}

	return nil
}

// colocatedAssetNames selects the files beside a page that it actually
// references — the one rule both the copy and the dependency graph must apply,
// which is why it lives here rather than twice.
//
// PERF-007: a post's SourceDir is its whole category directory, so copying every
// asset would duplicate them into every sibling post's output dir (O(posts ×
// assets) I/O and disk bloat). Only assets named in the content are taken.
func (g *Generator) colocatedAssetNames(sourceDir, content string) []string {
	var names []string
	for _, name := range g.assetCandidates(sourceDir) {
		if strings.Contains(content, name) {
			names = append(names, name)
		}
	}
	return names
}

// assetDirEntries returns sourceDir's listing, reading it from disk at most once
// per build (PERF-012). Posts in one category share a SourceDir, so the previous
// per-post os.ReadDir scanned the same directory once for every post in it —
// quadratic, and the single largest cost in a large build. Returns nil when the
// directory cannot be read, which callers treat as "nothing to copy". A failed
// read is memoized too, so a missing directory is not re-stat'ed per post.
func (g *Generator) assetDirEntries(sourceDir string) []os.DirEntry {
	g.assetDirsMu.Lock()
	defer g.assetDirsMu.Unlock()
	if entries, ok := g.assetDirs[sourceDir]; ok {
		return entries
	}
	entries, err := os.ReadDir(sourceDir)
	if err != nil {
		entries = nil
	}
	if g.assetDirs == nil {
		g.assetDirs = map[string][]os.DirEntry{}
	}
	g.assetDirs[sourceDir] = entries
	return entries
}

// assetCandidates is the memoized list of files in a directory that could be a
// page's co-located asset: not a directory, not Markdown, and of a type the
// build publishes.
//
// Filtering once per DIRECTORY rather than once per page is the whole point.
// A post's SourceDir is its entire category directory, so on a five-thousand
// post site the unfiltered walk was five thousand entries examined for every
// one of five thousand pages — twenty-five million suffix checks to discover,
// usually, that there are no assets at all (#270).
func (g *Generator) assetCandidates(sourceDir string) []string {
	g.assetNamesMu.Lock()
	defer g.assetNamesMu.Unlock()
	if names, ok := g.assetNames[sourceDir]; ok {
		return names
	}
	var names []string
	for _, entry := range g.assetDirEntries(sourceDir) {
		if entry.IsDir() || strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		if isContentAsset(entry.Name()) {
			names = append(names, entry.Name())
		}
	}
	if g.assetNames == nil {
		g.assetNames = map[string][]string{}
	}
	g.assetNames[sourceDir] = names
	return names
}

// Media-path rewrite patterns, compiled once instead of per rendered page;
// wpSrcURLre replaces the per-image regex + full-document rescan that made this
// O(images × content) per post (PERF-006).
var (
	wpImageIDRe       = regexp.MustCompile(`wp-image-(\d+)`)
	wpSrcURLRe        = regexp.MustCompile(`(src=["'])(https?://[^"']*\.(?:jpg|jpeg|png|gif|webp))(["'])`)
	mediaSrcRe        = regexp.MustCompile(`((?:src|href|srcset)=["'])media/`)
	mediaThumbRe      = regexp.MustCompile(`(/media/\d+_[^"'\s]+)-\d+x\d+(\.(?:jpg|jpeg|png|gif|webp))`)
	mediaSrcsetSizeRe = regexp.MustCompile(`(/media/\d+_[^"'\s,]+)-\d+x\d+(\.(?:jpg|jpeg|png|gif|webp))\s+(\d+w)`)
)

// buildWPMediaReplacements maps media filenames (sans extension) referenced via
// wp-image-ID classes in content to their local /media/ paths.
func buildWPMediaReplacements(content string, media map[int]models.MediaItem) map[string]string {
	replacements := map[string]string{}
	// Every match carries the regexp's one group.
	for _, match := range wpImageIDRe.FindAllStringSubmatch(content, -1) {
		var id int
		_, _ = fmt.Sscanf(match[1], "%d", &id)
		mediaItem, ok := media[id]
		if !ok {
			continue
		}
		// Get the filename from the media item
		filename := filepath.Base(mediaItem.MediaDetails.File)
		// Guard against empty/short media filenames: filepath.Base("") == "."
		// so filename[:len-4] would panic (slice bounds out of range).
		// Strip the extension safely instead (GO-001).
		nameNoExt := strings.TrimSuffix(filename, filepath.Ext(filename))
		if nameNoExt == "" || nameNoExt == "." {
			continue
		}
		replacements[nameNoExt] = fmt.Sprintf("/media/%d_%s", id, filename)
	}
	return replacements
}

// fixMediaPaths converts relative media paths to absolute paths
// and fixes WordPress thumbnail URLs to point to local files
func fixMediaPaths(content string, media map[int]models.MediaItem) string {
	// First, fix WordPress absolute URLs using wp-image-ID class
	// Pattern: wp-image-1048 ... src="http://...krowy.net/..." -> src="/media/1048_filename.jpg"
	replacements := buildWPMediaReplacements(content, media)
	if len(replacements) > 0 && strings.Contains(content, "src=") {
		// One pass over all src URLs; each candidate URL is matched against the
		// known media filenames (PERF-006: no per-image full-document rescans).
		content = wpSrcURLRe.ReplaceAllStringFunc(content, func(m string) string {
			// m is itself a match, so all three groups are present.
			parts := wpSrcURLRe.FindStringSubmatch(m)
			for nameNoExt, localPath := range replacements {
				if strings.Contains(parts[2], nameNoExt) {
					return parts[1] + localPath + parts[3]
				}
			}
			return m
		})
	}

	// Every rewrite below is a WordPress-migration fixup, and every one of them
	// needs the literal "media/" to be in the document at all. Asking first
	// costs a substring scan; not asking costs four regex walks of every
	// document on the site, which on a corpus with no media is the single
	// largest thing the load phase does (#270).
	if strings.Contains(content, "media/") {
		// Fix src/href/srcset="media/..." to ".../media/..."
		content = mediaSrcRe.ReplaceAllString(content, `${1}/media/`)

		// Fix URLs in srcset attribute (multiple entries separated by comma).
		// A fixed string, so a plain replace does it without a regex at all.
		content = strings.ReplaceAll(content, ", media/", ", /media/")

		// Remove WordPress thumbnail size suffixes from media paths
		// e.g., /media/1048_IMG_0316_p-300x225.jpg -> /media/1048_IMG_0316_p.jpg
		content = mediaThumbRe.ReplaceAllString(content, `${1}${2}`)

		// Also handle srcset entries with size descriptors
		// e.g., /media/1048_file-300x225.jpg 300w -> /media/1048_file.jpg 300w
		content = mediaSrcsetSizeRe.ReplaceAllString(content, `${1}${2} ${3}`)
	}

	// Process WordPress shortcodes
	content = processShortcodes(content)

	return content
}

// WordPress video shortcode patterns, compiled once (PERF-006).
var wpVideoShortcodeRes = []*regexp.Regexp{
	// [youtube]URL[/youtube]
	regexp.MustCompile(`\[youtube\]\s*(?:https?://)?(?:www\.)?(?:youtube\.com/watch\?v=|youtu\.be/)([a-zA-Z0-9_-]+)\s*\[/youtube\]`),
	// [embed]URL[/embed]
	regexp.MustCompile(`\[embed\]\s*(?:https?://)?(?:www\.)?(?:youtube\.com/watch\?v=|youtu\.be/)([a-zA-Z0-9_-]+)\s*\[/embed\]`),
}

// youtubeEmbedHTML renders the iframe embed for a YouTube video ID.
func youtubeEmbedHTML(videoID string) string {
	return fmt.Sprintf(`<div class="video-container"><iframe width="560" height="315" src="https://www.youtube.com/embed/%s" title="YouTube video" frameborder="0" allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share" allowfullscreen></iframe></div>`, videoID)
}

// processShortcodes converts WordPress shortcodes to HTML
func processShortcodes(content string) string {
	return processWPShortcodesWith(content, func(html string) string { return html })
}

// processWPShortcodesWith converts WordPress video shortcodes to HTML, passing
// each embed through emit so the sanitizing pipeline can protect it (GO-037).
func processWPShortcodesWith(content string, emit func(string) string) string {
	// Both patterns start with a literal bracket. A document with none cannot
	// match either, and asking is a byte scan against two regex walks (#270).
	if !strings.Contains(content, "[") {
		return content
	}
	for _, re := range wpVideoShortcodeRes {
		content = re.ReplaceAllStringFunc(content, func(match string) string {
			// match is itself a match of re, so the ID group is present.
			submatches := re.FindStringSubmatch(match)
			return emit(youtubeEmbedHTML(submatches[1]))
		})
	}
	return content
}

// excludeFromSitemap returns true if a page should be excluded from sitemap.xml.
// Excluded: the error page (#333), pages with robots containing "noindex",
// layout "redirect", or sitemap "no".
func excludeFromSitemap(page models.Page) bool {
	if page.IsNotFound() {
		return true
	}
	if strings.Contains(strings.ToLower(page.Robots), "noindex") {
		return true
	}
	if page.Layout == "redirect" {
		return true
	}
	if models.SitemapOptOut(page.Sitemap) {
		return true
	}
	return false
}

// generateSitemap creates sitemap.xml
// lastModFor computes the sitemap <lastmod> for a page: the git commit date of
// its source file when lastmod_from_git is enabled (SEO-004), otherwise the
// frontmatter modified date, falling back to the publish date.
func (g *Generator) lastModFor(p models.Page) time.Time {
	if g.config.LastmodFromGit {
		if t, ok := g.gitLastMod(p); ok {
			return t
		}
	}
	if !p.Modified.IsZero() {
		return p.Modified
	}
	return p.Date
}

// gitLastMod returns the last commit date of a page's source file. It fails
// gracefully (ok=false) outside a git repository, for untracked files, or for
// content with no source file (e.g. mddb). Instead of spawning one `git log`
// per page (an N+1 that costs minutes on large sites), a single history scan
// builds a path→date map on first use (PERF-001).
func (g *Generator) gitLastMod(p models.Page) (time.Time, bool) {
	if p.SourceFile == "" {
		return time.Time{}, false
	}
	return g.gitLastModForFile(filepath.Join(p.SourceDir, p.SourceFile))
}

// gitLastModForFile is the same lookup for any source file on disk, so a
// document the generator copied rather than rendered can carry a truthful
// <lastmod> too (#255).
func (g *Generator) gitLastModForFile(path string) (time.Time, bool) {
	if path == "" {
		return time.Time{}, false
	}
	g.gitOnce.Do(func() { g.gitRoot, g.gitTimes = loadGitLastModTimes() })
	if len(g.gitTimes) == 0 {
		return time.Time{}, false
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return time.Time{}, false
	}
	rel, err := filepath.Rel(g.gitRoot, abs)
	if err != nil {
		return time.Time{}, false
	}
	t, ok := g.gitTimes[filepath.ToSlash(rel)]
	return t, ok
}

// loadGitLastModTimes runs one `git log --name-only` pass over the repository
// and returns its top-level directory plus a map of repo-relative file path →
// most recent commit date (PERF-001). Both git invocations use fixed arguments
// and never go through a shell; failures degrade to an empty map.
func loadGitLastModTimes() (string, map[string]time.Time) {
	// #nosec G204 -- fixed args, never a shell
	rootOut, err := exec.Command("git", "rev-parse", "--show-toplevel").Output() // NOSONAR S4036: git is intentionally resolved from PATH (portable across systems), reviewed
	if err != nil {
		return "", nil
	}
	root := strings.TrimSpace(string(rootOut))

	// -c core.quotepath=off keeps non-ASCII paths literal in the output.
	// #nosec G204 -- fixed args, never a shell
	cmd := exec.Command("git", "-c", "core.quotepath=off", "log", "--format=%cI", "--name-only") // NOSONAR S4036: reviewed, see above
	out, err := cmd.Output()
	if err != nil {
		return "", nil
	}

	times := make(map[string]time.Time)
	var current time.Time
	haveDate := false
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if t, err := time.Parse(time.RFC3339, line); err == nil {
			current = t
			haveDate = true
			continue
		}
		// git log walks newest-first: the first date seen for a path is its last modification.
		if haveDate {
			if _, seen := times[line]; !seen {
				times[line] = current
			}
		}
	}
	return root, times
}

func (g *Generator) generateSitemap() error {
	if err := g.validateSitemapSpecs(); err != nil {
		return err
	}
	return g.writeSitemaps(g.collectSitemapEntries())
}

// writeSitemaps plans and writes the sitemap files for entries.
func (g *Generator) writeSitemaps(entries []sitemapEntry) error {
	g.normaliseLastmods(entries)
	files, index := g.planSitemaps(entries)
	g.sitemapWritten = g.sitemapWritten[:0]
	if len(files) > sitemapIndexLimit {
		return fmt.Errorf("sitemaps: %d files, more than the %d one index may name", len(files), sitemapIndexLimit)
	}
	for _, f := range files {
		path := filepath.Join(g.config.OutputDir, filepath.FromSlash(f.path))
		if err := g.ensureWithinOutput(path); err != nil {
			return fmt.Errorf("sitemaps: %w", err)
		}
		if err := g.ensureParent(path); err != nil {
			return err
		}
		// #nosec G306 -- Web content files need to be world-readable
		if err := os.WriteFile(path, g.renderURLSet(f.entries), 0644); err != nil {
			return err
		}
		g.sitemapWritten = append(g.sitemapWritten, f.path)
	}
	if !index {
		return nil
	}
	// #nosec G306 -- Web content files need to be world-readable
	return os.WriteFile(filepath.Join(g.config.OutputDir, defaultSitemapName),
		g.renderSitemapIndex(files), 0644)
}

// collectSitemapEntries gathers every URL the site publishes, in the order the
// file has always listed them: the front page, the post listing, the documents
// the build copied, pages, posts, then the archives.
//
// Order is preserved deliberately. It is what makes a small site's sitemap.xml
// byte-identical to the one earlier releases wrote, which the golden corpora
// check on every build.
func (g *Generator) collectSitemapEntries() []sitemapEntry {
	var entries []sitemapEntry

	// Homepage — judged against the file actually served at "/", which is the root
	// index.html. A page slugged "index" also emits "/index/"; reading the
	// homepage's verdict from that duplicate dropped the site root whenever a
	// theme marked the duplicate noindex (#88).
	skipHomepage := false
	for _, page := range g.siteData.Pages {
		if (page.Slug == "" || page.Slug == "index") && g.excludesFromSitemapAt(page, indexHTMLName) {
			skipHomepage = true
			break
		}
	}
	// The addresses the front-page entry claims, so a document that resolves to
	// one of them is not listed a second time below (#219). Only when that entry
	// was actually written: if it was suppressed, nothing has claimed the root.
	claimed := map[string]bool{}
	if !skipHomepage {
		homes := g.homepageLocs()
		for _, home := range homes {
			claimed[home.href] = true
			entries = append(entries, sitemapEntry{
				loc: home.href, alternates: g.homeAlternates(home, homes),
				changefreq: "daily", priority: "1.0", kind: kindHome,
			})
		}
	}

	// The post listing — /blog/ on a site using posts_page (#244). It is a real
	// rendered document with its own title and pagination, and the hub every
	// post links back to, but it belongs to neither Pages nor Posts, so nothing
	// below would ever name it. On the site root it is already covered by the
	// front-page entry above, which is why this went unnoticed until a site
	// moved its listing off the root.
	entries = append(entries, g.postsListingEntries(claimed)...)

	// Documents the build copied rather than rendered, where the site said so
	// (#255) — a verbatim SPA or spec viewer is a page to a crawler.
	entries = append(entries, g.staticSourceEntries(claimed)...)

	entries = append(entries, g.documentEntries(g.siteData.Pages, claimed, "0.8", kindPage)...)
	entries = append(entries, g.documentEntries(g.siteData.Posts, claimed, "0.6", kindPost)...)

	// Categories (archives suppressed by an explicit page stay out too, GO-050)
	entries = append(entries, g.categoryEntries()...)

	// Tag archives (BLOG-004)
	if g.taxonomySitemapEnabled("tag") {
		for _, slug := range sortedValues(g.tagSlugs) {
			entries = append(entries, g.archivePathEntries("tag/"+slug, kindTag)...)
		}
	}

	// Series landing pages (AX-005). Written and linked since the feature
	// existed, and in no sitemap until #261.
	if g.taxonomySitemapEnabled("series") {
		for _, slug := range sortedValues(g.seriesSlugs) {
			entries = append(entries, g.archivePathEntries("series/"+slug, kindSeries)...)
		}
	}

	// Author archives (BLOG-005); `taxonomies.author.sitemap: false` drops them (#503)
	if !g.authorSitemapOff {
		for _, slug := range sortedValues(g.authorSlugs) {
			entries = append(entries, g.archivePathEntries("author/"+slug, kindAuthor)...)
		}
	}

	// Custom taxonomy indexes + term archives (taxonomies-feature.md)
	entries = append(entries, g.taxonomyEntries()...)

	// The hubs above date themselves from what they list (#339).
	g.dateHubs(entries)
	return entries
}

// documentEntries turns pages or posts into entries, skipping the ones excluded
// by their own output and the ones another section already claimed.
func (g *Generator) documentEntries(docs []models.Page, claimed map[string]bool, priority string, kind sitemapKind) []sitemapEntry {
	out := make([]sitemapEntry, 0, len(docs))
	for _, doc := range docs {
		loc := g.servedCanonical(doc)
		if g.excludesFromSitemap(doc) || claimed[loc] {
			continue
		}
		out = append(out, sitemapEntry{
			loc:        loc,
			alternates: g.sitemapAlternates(doc),
			lastmod:    g.sitemapLastmod(doc),
			changefreq: g.pageChangefreq(doc, "monthly"),
			priority:   g.pagePriority(doc, priority),
			kind:       kind,
			source:     doc.SourceDir,
			section:    doc.Section,
			external:   doc.ExternalSource,
		})
	}
	return out
}

// archivePathEntries is the sitemap entry for an archive served at an arbitrary
// path — which is what a category with its own link has (#143) — or none when
// the archive's own rendered HTML says noindex (#503). The verdict is the one
// every other page gets (renderedExcludesItself); archives are written before
// the sitemap, so the answer is on disk. Paginated tails are never listed.
func (g *Generator) archivePathEntries(path string, kind sitemapKind) []sitemapEntry {
	trimmed := strings.Trim(path, "/")
	if g.renderedExcludesItself(models.Page{}, trimmed) {
		return nil
	}
	return []sitemapEntry{archiveEntry(fmt.Sprintf("https://%s/%s/", g.config.Domain, trimmed), kind)}
}

// writeSitemapCategories appends the category archive entries, skipping the
// exporter's catch-all term.
//
// It reads what generateCategories recorded, so the file can only name
// documents the build wrote. Iterating siteData.Categories instead advertised
// every declared term: one with no posts has no archive, so its entry 404ed,
// and one served away from /category/ by its link (#143) was named at the
// default path its archive does not live at (#228). Suppressed archives
// (GO-050) never enter the record, so no ownership re-check is needed here.
func (g *Generator) categoryEntries() []sitemapEntry {
	if !g.taxonomySitemapEnabled("category") {
		return nil
	}
	paths := make([]string, 0, len(g.categoryArchives))
	for catID, path := range g.categoryArchives {
		if g.isCatchAllCategory(catID) {
			continue
		}
		paths = append(paths, path)
	}
	sort.Strings(paths)
	out := make([]sitemapEntry, 0, len(paths))
	for _, path := range paths {
		out = append(out, g.archivePathEntries(path, kindCategory)...)
	}
	return out
}

// isCatchAllCategory resolves a category id and applies the one catch-all rule
// (#243). An id the site's category table does not know is not a catch-all:
// nothing here can say what it is, and dropping it would repeat the guess that
// caused the bug.
func (g *Generator) isCatchAllCategory(id int) bool {
	cat, ok := g.siteData.Categories[id]
	return ok && models.IsCatchAllCategory(cat)
}

// taxonomySitemapEnabled reports whether a taxonomy's archives may be listed in
// sitemap.xml (#259).
//
// `taxonomies: { tag: { sitemap: false } }` parsed, validated and did nothing:
// category, tag and series are folded built-ins whose entries are written by the
// legacy loops here, and only writeTaxonomySitemap consulted def.Sitemap — the
// one place that skips folded built-ins by design, to avoid listing them twice.
// So the check existed exactly where it could not reach them.
//
// The cost was not theoretical: on a site whose theme marked tag archives
// noindex, `sitemap: false` was the documented way to stop advertising them, an
// Ahrefs crawl reported 23 "noindex page in sitemap", and the archives were made
// indexable instead — a real change to a site, chosen because the setting that
// expressed the intent was inert.
//
// A name the registry does not define — `author`, which is driven outside it
// (#44) — keeps the behaviour it always had.
func (g *Generator) taxonomySitemapEnabled(name string) bool {
	if g.taxonomies == nil {
		return true
	}
	def, ok := g.taxonomies.Definitions[name]
	if !ok {
		return true
	}
	return def.Sitemap
}

// sortedValues returns the deduplicated, sorted values of a string map.
func sortedValues(m map[string]string) []string {
	seen := make(map[string]bool, len(m))
	var out []string
	for _, v := range m {
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	sort.Strings(out)
	return out
}

// generateFeeds writes an Atom feed at the site root plus one per category and tag
// when feeds are enabled (BLOG-002). Item count is capped by feed_items (default 20);
// feed_full_content switches between rendered content and the excerpt/summary.
func (g *Generator) generateFeeds() error {
	if !g.config.Feed {
		return nil
	}
	g.log("📰 Generating Atom feeds...")
	limit := g.config.FeedItems
	if limit <= 0 {
		limit = 20
	}
	base := httpsScheme + g.config.Domain
	if g.config.I18n.Enabled {
		for _, lang := range g.siteData.Languages {
			posts := languagePages(g.siteData.Posts, lang.Code)
			prefix := ssgi18n.Prefix(lang.Code, g.config.DefaultLanguage, g.config.I18n)
			rel := feedFileName
			rootURL := "/"
			if prefix != "" {
				rel = filepath.Join(prefix, feedFileName)
				rootURL = "/" + prefix + "/"
			}
			if err := g.writeFeed(rel, g.builtinFeedTitle(lang.Name), base+rootURL, posts, limit); err != nil {
				return err
			}
		}
		return g.generateTaxonomyFeeds(limit)
	}

	if err := g.writeFeed(feedFileName, g.builtinFeedTitle(""), base+"/", g.siteData.Posts, limit); err != nil {
		return err
	}

	if err := g.writeCategoryFeeds(base, limit); err != nil {
		return err
	}

	tagPosts := make(map[string][]models.Page)
	for _, p := range g.siteData.Posts {
		for _, tag := range p.Tags {
			tagPosts[tag] = append(tagPosts[tag], p)
		}
	}
	for name, slug := range g.tagSlugs {
		rel := filepath.Join("tag", slug, feedFileName)
		if err := g.writeFeed(rel, name, base+"/tag/"+slug+"/", tagPosts[name], limit); err != nil {
			return err
		}
	}
	return g.generateTaxonomyFeeds(limit)
}

// writeCategoryFeeds writes one Atom feed per category, beside the archive it
// belongs to.
//
// It reads what generateCategories actually wrote, the same record the sitemap
// consumes since #228, rather than re-deriving a path from the slug (#246).
// Deriving it put the feed at /category/<slug>/ for a category served away from
// /category/ by its own link (#143) and for a nested one (#138): a feed file in a
// directory holding no archive, whose <link> names a URL the archive does not
// live at, so a reader following it from the archive finds nothing. Reading the
// record also means a term whose archive was suppressed (GO-050) or failed to
// render no longer gets a feed, which is the rule the taxonomy registry already
// applies to every non-folded taxonomy.
func (g *Generator) writeCategoryFeeds(base string, limit int) error {
	catPosts := make(map[int][]models.Page)
	for _, p := range g.siteData.Posts {
		for _, id := range p.Categories {
			catPosts[id] = append(catPosts[id], p)
		}
	}
	ids := make([]int, 0, len(g.categoryArchives))
	for id := range g.categoryArchives {
		ids = append(ids, id)
	}
	// Deterministic order: a build must write the same files in the same order
	// twice (BUILD-PARALLEL).
	sort.Ints(ids)
	for _, id := range ids {
		cat, ok := g.siteData.Categories[id]
		if !ok || models.IsCatchAllCategory(cat) {
			continue
		}
		archivePath := strings.Trim(g.categoryArchives[id], "/")
		if archivePath == "" {
			continue
		}
		rel := filepath.Join(filepath.FromSlash(archivePath), feedFileName)
		if err := g.writeFeed(rel, cat.Name, base+"/"+archivePath+"/", catPosts[id], limit); err != nil {
			return err
		}
	}
	return nil
}

// writeFeed renders an Atom 1.0 feed for up to limit newest posts and writes it to
// relPath under the output directory (BLOG-002). All text is XML-escaped.
// Chronological, not pinned: a feed says what was published when (#155).
func (g *Generator) writeFeed(relPath, title, altURL string, posts []models.Page, limit int) error {
	ordered := sortPostsChronologically(posts)
	if len(ordered) > limit {
		ordered = ordered[:limit]
	}
	updated := time.Time{}
	for _, p := range ordered {
		if m := g.lastModFor(p); m.After(updated) {
			updated = m
		}
	}

	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	sb.WriteString(`<feed xmlns="http://www.w3.org/2005/Atom"`)
	if len(ordered) > 0 && ordered[0].Locale != "" {
		fmt.Fprintf(&sb, ` xml:lang="%s"`, stdhtml.EscapeString(ordered[0].Locale))
	}
	sb.WriteString(">\n")
	fmt.Fprintf(&sb, "  <title>%s</title>\n", stdhtml.EscapeString(title))
	fmt.Fprintf(&sb, "  <link href=\"%s\" rel=\"alternate\"/>\n", stdhtml.EscapeString(altURL))
	fmt.Fprintf(&sb, "  <link href=\"%s\" rel=\"self\"/>\n", stdhtml.EscapeString(httpsScheme+g.config.Domain+"/"+filepath.ToSlash(relPath)))
	fmt.Fprintf(&sb, "  <id>%s</id>\n", stdhtml.EscapeString(altURL))
	if !updated.IsZero() {
		fmt.Fprintf(&sb, "  <updated>%s</updated>\n", updated.UTC().Format(time.RFC3339))
	}
	for _, p := range ordered {
		g.writeFeedEntry(&sb, p)
	}
	sb.WriteString("</feed>\n")

	outPath := filepath.Join(g.config.OutputDir, filepath.FromSlash(relPath))
	if err := g.ensureWithinOutput(outPath); err != nil {
		return err
	}
	if err := g.ensureParent(outPath); err != nil {
		return err
	}
	// #nosec G306 -- Web content files need to be world-readable
	return os.WriteFile(outPath, []byte(sb.String()), 0644)
}

// writeFeedEntry appends one Atom <entry> for a post (BLOG-002).
func (g *Generator) writeFeedEntry(sb *strings.Builder, p models.Page) {
	canonical := p.GetCanonical(g.config.Domain)
	sb.WriteString("  <entry>\n")
	fmt.Fprintf(sb, "    <title>%s</title>\n", stdhtml.EscapeString(p.Title))
	fmt.Fprintf(sb, "    <link href=\"%s\"/>\n", stdhtml.EscapeString(canonical))
	fmt.Fprintf(sb, "    <id>%s</id>\n", stdhtml.EscapeString(canonical))
	if !p.Date.IsZero() {
		fmt.Fprintf(sb, "    <published>%s</published>\n", p.Date.UTC().Format(time.RFC3339))
	}
	if m := g.lastModFor(p); !m.IsZero() {
		fmt.Fprintf(sb, "    <updated>%s</updated>\n", m.UTC().Format(time.RFC3339))
	}
	if g.config.FeedFullContent {
		htmlBody, _ := g.feedBody(p, true)
		fmt.Fprintf(sb, "    <content type=\"html\">%s</content>\n", stdhtml.EscapeString(htmlBody))
	} else {
		summary := p.Excerpt
		if summary == "" {
			summary = tmplStripHTML(g.convertMarkdownToHTML(p.Content))
			// Truncate by runes, not bytes — a byte slice can cut a multibyte
			// character in half and emit invalid UTF-8 into the feed (GO-021).
			if utf8.RuneCountInString(summary) > 300 {
				summary = string([]rune(summary)[:300])
			}
		}
		fmt.Fprintf(sb, "    <summary>%s</summary>\n", stdhtml.EscapeString(summary))
	}
	sb.WriteString("  </entry>\n")
}

// generateRobots creates robots.txt
// RobotsRule is one User-agent block for a custom robots.txt (GO-089).
type RobotsRule struct {
	UserAgent  string
	Allow      []string
	Disallow   []string
	CrawlDelay int
}

func (g *Generator) generateRobots() error {
	content := renderRobots(g.config.RobotsRules, g.config.Domain)
	// #nosec G306 -- Web content files need to be world-readable
	return os.WriteFile(filepath.Join(g.config.OutputDir, "robots.txt"), []byte(content), 0644)
}

// renderRobots builds robots.txt from explicit per-crawler rules, or the
// historical permissive default when none are configured. The Sitemap line is
// always appended so search and AI crawlers can discover the index.
func renderRobots(rules []RobotsRule, domain string) string {
	var b strings.Builder
	if len(rules) == 0 {
		b.WriteString("User-agent: *\nAllow: /\n")
	} else {
		for i, r := range rules {
			ua := strings.TrimSpace(r.UserAgent)
			if ua == "" {
				ua = "*"
			}
			if i > 0 {
				b.WriteString("\n")
			}
			fmt.Fprintf(&b, "User-agent: %s\n", ua)
			for _, a := range r.Allow {
				fmt.Fprintf(&b, "Allow: %s\n", a)
			}
			for _, d := range r.Disallow {
				fmt.Fprintf(&b, "Disallow: %s\n", d)
			}
			if r.CrawlDelay > 0 {
				fmt.Fprintf(&b, "Crawl-delay: %d\n", r.CrawlDelay)
			}
		}
	}
	fmt.Fprintf(&b, "\nSitemap: %s%s/sitemap.xml\n", httpsScheme, strings.TrimSuffix(domain, "/"))
	return b.String()
}

// generateNotFound writes a minimal 404.html when the site does not already
// have one (#102).
//
// Static hosts fall back to index.html for any unmatched path when no 404.html
// is present, and answer 200 while doing it — so every dead URL becomes, to a
// crawler, a live page duplicating the home page. That is the worst available
// SEO outcome and it was the out-of-the-box behaviour for a first-class deploy
// target.
//
// A theme or a page owns this if it wants to: a page slugged "404" already
// renders to /404.html, and this only fills the gap when nothing did. Set
// not_found_off to suppress it entirely, mirroring robots_off.
func (g *Generator) generateNotFound() error {
	path := filepath.Join(g.config.OutputDir, "404.html")
	if _, err := os.Stat(path); err == nil {
		return nil // the site provides its own
	}
	// notFoundText always returns a title — the English copy is the floor, not
	// an optional case — so there is nothing to guard against here.
	doc := renderNotFound(g.notFoundText())
	// This document is written directly rather than through transformHTMLPage,
	// so it must ask for the registration itself (#224). A dead URL is where a
	// visiting agent most needs searchPosts: it is the one page whose whole
	// purpose is that the reader wanted something else. A site providing its
	// own 404 rendered through the pipeline and already has it.
	if g.config.WebMCP {
		doc = injectWebMCP(doc, g.webmcpIndexURL(nil), g.webmcpAPIURL())
	}
	// #nosec G306 -- Web content files need to be world-readable
	return os.WriteFile(path, []byte(doc), 0644)
}

// generateCloudflareFiles creates _headers and _redirects files for Cloudflare
// Pages: configurable headers (GO-064) and the redirects engine (GO-063).
func (g *Generator) generateCloudflareFiles() error {
	// host_files: false (#308). Cloudflare Pages and Netlify read these two
	// files; every other host publishes them as ordinary files anyone can
	// fetch, which is noise at best and a map of the site's rules at worst.
	if g.config.NoHostFiles {
		return g.generateWorkerFiles()
	}
	if err := g.generateHeadersFile(); err != nil {
		return err
	}
	if err := g.generateRedirectsFile(); err != nil {
		return err
	}
	return g.generateWorkerFiles()
}

// HTML/CSS/JS minification patterns, compiled once (PERF-006).
var (
	minIgnoreBlockRe = regexp.MustCompile(`(?s)<!--\s*htmlmin:ignore\s*-->(.*?)<!--\s*/htmlmin:ignore\s*-->`)
	// Whitespace-sensitive elements minification must never touch (GO-022):
	// <pre>/<textarea> render whitespace, <script>/<style> may break semantically.
	minPreserveTagRe = regexp.MustCompile(`(?is)<pre\b[^>]*>.*?</pre>|<textarea\b[^>]*>.*?</textarea>|<script\b[^>]*>.*?</script>|<style\b[^>]*>.*?</style>`)
	minHTMLCommentRe = regexp.MustCompile(`<!--[\s\S]*?-->`)
	minTagGapRe      = regexp.MustCompile(`>\s+<`)
	minMultiSpaceRe  = regexp.MustCompile(`\s{2,}`)
	// Structural delimiters: whitespace on either side of these is never
	// significant, so both sides go.
	minCSSSpacesRe = regexp.MustCompile(`\s*([{};,])\s*`)
	// A colon is not one of them. Whitespace BEFORE it can be the descendant
	// combinator — `.prose :where(p)` selects a paragraph inside .prose, while
	// `.prose:where(p)` selects an element that is both, which is nothing —
	// and the rules still parse afterwards, so nothing errors and the styling
	// is simply gone (#222). Only the space after a colon is removed, which is
	// where the compression was anyway: declarations are written `color: red`,
	// not `color :red`.
	minCSSColonRe     = regexp.MustCompile(`:[ \t]+`)
	minJSEmptyLinesRe = regexp.MustCompile(`\n\s*\n`)
	minIntraSpaceRe   = regexp.MustCompile(`[ \t]{2,}`)
)

// minifyCSSFile removes unnecessary whitespace and comments from CSS
func minifyCSSFile(path string) error {
	content, err := os.ReadFile(path) // #nosec G304 -- CLI tool reads user's output files
	if err != nil {
		return err
	}

	s := string(content)
	// Remove CSS comments, leaving any inside a string alone — `content: "/*"`
	// is legal CSS and the regex this replaced could not tell them apart (#106).
	s = stripComments(s, styleCSS, false)
	// Remove newlines
	s = strings.ReplaceAll(s, "\n", "")
	s = strings.ReplaceAll(s, "\r", "")
	// Remove spaces around ; { } , and after :
	s = minCSSSpacesRe.ReplaceAllString(s, "$1")
	s = minCSSColonRe.ReplaceAllString(s, ":")
	// Collapse multiple spaces
	s = minMultiSpaceRe.ReplaceAllString(s, " ")
	s = strings.TrimSpace(s)

	// #nosec G306,G703 -- Web content files need to be world-readable, CLI tool writes user's output
	return os.WriteFile(path, []byte(s), 0644)
}

// minifyJSFile removes unnecessary whitespace and comments from JS
func minifyJSFile(path string) error {
	content, err := os.ReadFile(path) // #nosec G304 -- CLI tool reads user's output files
	if err != nil {
		return err
	}

	s := string(content)
	// Comments only — a scanner rather than a regex, so `/*` inside a string,
	// template literal or regex literal is left where it is (#106).
	s = stripComments(s, styleJS, false)
	// Remove empty lines
	s = minJSEmptyLinesRe.ReplaceAllString(s, "\n")
	// Trim
	s = strings.TrimSpace(s)

	// #nosec G306,G703 -- Web content files need to be world-readable, CLI tool writes user's output
	return os.WriteFile(path, []byte(s), 0644)
}

// minifyAssetFile minifies a CSS/JS file. Without source maps it uses the given
// full minifier. With source maps (BLOG-007/GO-004) it uses the line-preserving
// minifier and writes an accurate v3 map next to the file. Empty inputs are left
// untouched so no dangling map is produced.
func (g *Generator) minifyAssetFile(path string, full func(string) error, linePreserving func(string) string) error {
	if !g.config.SourceMap {
		return full(path)
	}
	original, err := os.ReadFile(path) // #nosec G304 -- CLI tool reads user's output files
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(original)) == "" {
		return nil
	}
	minified := linePreserving(string(original))
	return writeWithSourceMap(path, string(original), minified)
}

// minifyCSSLinePreserving strips comments and collapses intra-line whitespace but
// keeps one output line per input line, so the emitted source map is exact.
func minifyCSSLinePreserving(s string) string {
	s = stripComments(s, styleCSS, true)
	lines := strings.Split(s, "\n")
	for i, ln := range lines {
		lines[i] = strings.TrimRight(minIntraSpaceRe.ReplaceAllString(ln, " "), " \t")
	}
	return strings.Join(lines, "\n")
}

// minifyJSLinePreserving strips comments and collapses intra-line whitespace while
// keeping the line count stable, so the emitted source map is exact.
func minifyJSLinePreserving(s string) string {
	s = stripComments(s, styleJS, true)
	lines := strings.Split(s, "\n")
	for i, ln := range lines {
		lines[i] = strings.TrimRight(minIntraSpaceRe.ReplaceAllString(ln, " "), " \t")
	}
	return strings.Join(lines, "\n")
}

// sourceMapV3 is the Source Map Revision 3 document embedded next to minified assets.
type sourceMapV3 struct {
	Version        int      `json:"version"`
	File           string   `json:"file"`
	Sources        []string `json:"sources"`
	SourcesContent []string `json:"sourcesContent"`
	Names          []string `json:"names"`
	Mappings       string   `json:"mappings"`
}

// writeWithSourceMap overwrites path with the (line-preserving) minified content
// plus a sourceMappingURL comment, and writes the companion <base>.map embedding
// the original source with an exact identity line mapping.
func writeWithSourceMap(path, original, minified string) error {
	base := filepath.Base(path)
	mapName := base + ".map"
	lineCount := strings.Count(minified, "\n") + 1

	sm := sourceMapV3{
		Version:        3,
		File:           base,
		Sources:        []string{base + "?source"},
		SourcesContent: []string{original},
		Names:          []string{},
		Mappings:       identityLineMappings(lineCount),
	}
	// Strings, a slice of them and an int: encoding cannot fail.
	mapJSON, _ := json.Marshal(sm)

	comment := "js"
	if strings.EqualFold(filepath.Ext(path), ".css") {
		comment = "css"
	}
	var out string
	if comment == "css" {
		out = minified + "\n/*# sourceMappingURL=" + mapName + " */\n"
	} else {
		out = minified + "\n//# sourceMappingURL=" + mapName + "\n"
	}

	// #nosec G306 -- Web content files need to be world-readable
	if err := os.WriteFile(path, []byte(out), 0644); err != nil {
		return err
	}
	// #nosec G306 -- source maps are served alongside assets
	return os.WriteFile(filepath.Join(filepath.Dir(path), mapName), mapJSON, 0644)
}

// identityLineMappings builds VLQ mappings where generated line i maps to source
// line i at column 0 (valid because minification is line-preserving). Line 0 is
// [0,0,0,0]="AAAA"; each later line advances the source line by one: "AACA".
func identityLineMappings(lineCount int) string {
	if lineCount <= 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("AAAA")
	for i := 1; i < lineCount; i++ {
		b.WriteString(";AACA")
	}
	return b.String()
}

// fingerprintIfRequested runs the terminal cache-busting pass when enabled (ASSET-001).
func (g *Generator) fingerprintIfRequested() error {
	if !g.config.Fingerprint {
		return nil
	}
	g.log("🔏 Fingerprinting assets...")
	return g.fingerprintAssets()
}

// fingerprintAssets renames CSS/JS to name.<hash8>.ext, rewrites references inside
// HTML and CSS (url()/@import), and writes assets-manifest.json (ASSET-001). CSS is
// hashed after any CSS it @imports so dependency references stay valid. Hashes are
// content-derived, so two identical builds yield byte-identical names (determinism).
func (g *Generator) fingerprintAssets() error {
	jsFiles, cssFiles, err := g.collectFingerprintAssets()
	if err != nil {
		return err
	}

	manifest := make(map[string]string) // original rel path → hashed rel path
	byBasename := make(map[string]string)

	// Every asset after the assets it references — JS imports and CSS @import
	// and url() alike — so each reference is rewritten to a name that already
	// exists (#309).
	ordered, err := g.fingerprintOrder(append(jsFiles, cssFiles...))
	if err != nil {
		return err
	}
	for _, path := range ordered {
		if err := g.fingerprintOne(path, manifest, byBasename); err != nil {
			return err
		}
	}

	// Rewrite references inside every generated HTML file.
	if err := g.rewriteHTMLAssetRefs(byBasename); err != nil {
		return err
	}

	// A map of strings: encoding cannot fail.
	mj, _ := json.MarshalIndent(manifest, "", "  ")
	// #nosec G306 -- manifest is public build metadata served with the site
	return os.WriteFile(filepath.Join(g.config.OutputDir, "assets-manifest.json"), mj, 0644)
}

// fingerprintedName matches an asset this step has already renamed
// (name.<hash8>.ext). The dev server uses the same shape to decide what may be
// cached immutably (cmd/ssg/server.go), so it is the project's existing
// convention for "this name carries a fingerprint", not a new guess.
var fingerprintedName = regexp.MustCompile(`\.[0-9a-f]{8}\.(css|js)$`)

// collectFingerprintAssets returns the JS and CSS files under the output dir,
// sorted for deterministic processing.
//
// Output from a previous build is skipped and deleted rather than hashed again
// (#95). This step reads the output directory, so without that check a rebuild
// into a directory that was not cleaned treats its own last output as fresh
// input: style.<hash>.css becomes style.<hash>.<hash>.css while the original
// lingers, and the HTML is rewritten to a name that no longer matches what the
// pages reference. --clean hid it by emptying the directory first, which is why
// it only appeared on rebuilds — and why --watch, whose rebuilds are in place,
// hit it on every save.
//
// Removing the leftovers also bounds the directory: it previously accumulated
// every historical hash of every asset forever. Only files the manifest claims
// are removed — the name pattern alone is not proof of authorship, so it skips
// rather than deletes.
//
// Deletion goes through an os.Root on the output directory, and symlinks are
// skipped, so a manifest entry can never remove a file outside the output.
func (g *Generator) collectFingerprintAssets() (js, css []string, err error) {
	stale := g.previousFingerprints()
	root, err := os.OpenRoot(g.config.OutputDir)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = root.Close() }()
	err = fs.WalkDir(root.FS(), ".", func(rel string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// A hidden directory is a tool's, not the site's: `wrangler pages
		// dev`, started by --watch, keeps its bundles in <output>/.wrangler and
		// rewrites them while the build runs. Hashing them published nothing,
		// and one vanishing mid-walk failed the rebuild halfway, leaving every
		// page linking the unhashed stylesheet.
		if d.IsDir() && rel != "." && strings.HasPrefix(d.Name(), ".") {
			return fs.SkipDir
		}
		if !d.Type().IsRegular() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(rel))
		if ext != ".js" && ext != ".css" {
			return nil
		}
		// The manifest is authoritative: it names exactly what the last build
		// wrote, so those files are safe to delete.
		if stale[rel] {
			_ = root.Remove(rel)
			return nil
		}
		full := filepath.Join(g.config.OutputDir, filepath.FromSlash(rel))
		// Without a manifest the name pattern is all there is, and it can be
		// wrong: a theme may legitimately ship app.deadbeef.js. So this only
		// skips — never deletes. Skipping is enough to stop the double-hash,
		// and leaving the file alone means references to it still resolve,
		// whichever of the two it turns out to be.
		if fingerprintedName.MatchString(full) {
			return nil
		}
		if ext == ".js" {
			js = append(js, full)
		} else {
			css = append(css, full)
		}
		return nil
	})
	sort.Strings(js)
	sort.Strings(css)
	return js, css, err
}

// previousFingerprints reads the manifest left by an earlier build and returns
// the hashed paths it produced, so they can be told apart from this build's
// fresh assets. A missing or unreadable manifest is not an error: it only means
// the name pattern above carries the whole job.
func (g *Generator) previousFingerprints() map[string]bool {
	raw, err := os.ReadFile(filepath.Join(g.config.OutputDir, "assets-manifest.json")) // #nosec G304 -- CLI reads its own output
	if err != nil {
		return nil
	}
	var m map[string]string
	if json.Unmarshal(raw, &m) != nil {
		return nil
	}
	out := make(map[string]bool, len(m))
	for _, hashed := range m {
		out[hashed] = true
	}
	return out
}

// fingerprintOne hashes a single asset (after rewriting references to assets that
// were already hashed), renames it and records the mapping.
func (g *Generator) fingerprintOne(path string, manifest, byBasename map[string]string) error {
	content, err := os.ReadFile(path) // #nosec G304 -- CLI tool reads user's output files
	if err != nil {
		return err
	}
	s := rewriteAssetRefs(string(content), byBasename, siteHosts(g.config.Domain))

	sum := sha256.Sum256([]byte(s))
	hash := hex.EncodeToString(sum[:])[:8]

	base := filepath.Base(path)
	ext := filepath.Ext(base)
	hashedBase := strings.TrimSuffix(base, ext) + "." + hash + ext
	hashedPath := filepath.Join(filepath.Dir(path), hashedBase)

	// #nosec G306,G703 -- CLI writes its own output; hashedPath derived from a local Walk, not attacker-controlled
	if err := os.WriteFile(hashedPath, []byte(s), 0644); err != nil {
		return err
	}
	if hashedPath != path {
		_ = os.Remove(path)
	}

	rel, _ := filepath.Rel(g.config.OutputDir, path)
	hashedRel, _ := filepath.Rel(g.config.OutputDir, hashedPath)
	manifest[filepath.ToSlash(rel)] = filepath.ToSlash(hashedRel)
	byBasename[base] = hashedBase
	return nil
}

// rewriteHTMLAssetRefs updates asset references in every generated HTML file.
// The rewriter (and its regexes) is built once for the whole walk instead of
// once per file per asset (PERF-003).
func (g *Generator) rewriteHTMLAssetRefs(byBasename map[string]string) error {
	rw := newAssetRefRewriter(byBasename, siteHosts(g.config.Domain))
	return filepath.Walk(g.config.OutputDir, func(path string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() || !strings.EqualFold(filepath.Ext(path), ".html") {
			return err
		}
		content, e := os.ReadFile(path) // #nosec G304,G122 -- CLI reads its own output; path from local Walk
		if e != nil {
			return e
		}
		out := rw.rewriteHTML(string(content))
		if out == string(content) {
			return nil
		}
		// #nosec G306,G703,G122 -- CLI writes its own output; path from local Walk
		return os.WriteFile(path, []byte(out), 0644)
	})
}

// assetRefRewriter holds precompiled basename regexes so the fingerprint walk
// compiles each pattern once instead of per file per asset (PERF-003).
type assetRefRewriter struct {
	res      []*regexp.Regexp
	repl     []string
	ownHosts []string // the site's hosts; an absolute URL elsewhere is never rewritten (#316)
}

// newAssetRefRewriter compiles one regex per known asset basename, longest-first
// for deterministic, non-overlapping replacement (ASSET-001).
func newAssetRefRewriter(byBasename map[string]string, ownHosts []string) *assetRefRewriter {
	bases := make([]string, 0, len(byBasename))
	for b := range byBasename {
		bases = append(bases, b)
	}
	sort.Slice(bases, func(i, j int) bool { return len(bases[i]) > len(bases[j]) })
	rw := &assetRefRewriter{
		res:      make([]*regexp.Regexp, 0, len(bases)),
		repl:     make([]string, 0, len(bases)),
		ownHosts: ownHosts,
	}
	for _, base := range bases {
		rw.res = append(rw.res, regexp.MustCompile(`([/"'(=])`+regexp.QuoteMeta(base)+`([)"'?#\s])`))
		rw.repl = append(rw.repl, `${1}`+byBasename[base]+`${2}`)
	}
	return rw
}

// rewrite replaces each known asset basename with its hashed basename when it
// appears as a URL/path segment (bounded by a delimiter), covering href/src
// attributes, CSS url() and @import.
func (rw *assetRefRewriter) rewrite(s string) string {
	for i, re := range rw.res {
		s = rw.replaceOwn(s, re, rw.repl[i])
	}
	return s
}

// replaceOwn replaces every match of re that is not part of an absolute URL
// on another host (#316).
func (rw *assetRefRewriter) replaceOwn(s string, re *regexp.Regexp, repl string) string {
	matches := re.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return s
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		// m[3] is the end of the leading delimiter, where the name starts.
		if rw.foreignURLAt(s, m[3]) {
			continue
		}
		b.WriteString(s[last:m[0]])
		b.Write(re.ExpandString(nil, repl, s, m))
		last = m[1]
	}
	b.WriteString(s[last:])
	return b.String()
}

// rewriteAssetRefs is the one-shot form used while hashing assets, where the
// basename map still grows between calls.
func rewriteAssetRefs(s string, byBasename map[string]string, ownHosts []string) string {
	if len(byBasename) == 0 {
		return s
	}
	return newAssetRefRewriter(byBasename, ownHosts).rewrite(s)
}

// mermaidVersion pins the mermaid release injected for diagram pages (GO-073).
const mermaidVersion = "11.16.0"

// injectMermaidAssets adds the mermaid.js ES module and an initializer before
// </body>, so <pre class="mermaid"> blocks render as diagrams. Loaded only on
// pages that contain a diagram (mermaidHTMLString gate). theme selects a
// built-in mermaid theme; background, when set, boxes each diagram on a solid
// panel so it stays legible on dark chrome (GO-079). src, when set, replaces the
// CDN address of the module (#496).
func injectMermaidAssets(html, theme, background, src string) string {
	opts := "startOnLoad:true"
	if theme != "" {
		opts += ",theme:" + jsStringLiteral(theme)
	}
	body := `<script type="module">import mermaid from ` + jsStringLiteral(mermaidModuleURL(src)) +
		`;mermaid.initialize({` + opts + `});</script>`
	if background != "" {
		body = `<style>pre.mermaid{background:` + stdhtml.EscapeString(background) +
			`;padding:1rem;border-radius:.5rem;overflow-x:auto}</style>` + body
	}
	if i := strings.LastIndex(html, "</body>"); i >= 0 {
		return html[:i] + body + "\n" + html[i:]
	}
	return html + body
}

// jsStringLiteral renders s as a safe double-quoted JavaScript string literal for
// inlining into an inline <script> (used for the mermaid theme name).
func jsStringLiteral(s string) string {
	b, _ := json.Marshal(s)
	// json.Marshal escapes <, > and & as < etc. by default, which is exactly
	// what we want inside <script>; the result is a valid JS string literal.
	return string(b)
}

// katexVersion pins the KaTeX release injected for math pages (AX-004).
const katexVersion = "0.16.11"

// injectKatexAssets adds the KaTeX stylesheet to <head> and the KaTeX + auto-render
// scripts plus an init call before </body>. Display math uses $$…$$ and inline math
// uses \(…\) to avoid clashing with currency ($). Loaded with crossorigin; for
// production, self-host or add SRI (documented in README). src, when set, is a
// KaTeX dist/ directory that replaces the CDN (#496).
func injectKatexAssets(html, src string) string {
	base := attrValue(katexBaseURL(src))
	head := `<link rel="stylesheet" href="` + base + `katex.min.css" crossorigin="anonymous">`
	body := `<script defer src="` + base + `katex.min.js" crossorigin="anonymous"></script>` +
		`<script defer src="` + base + `contrib/auto-render.min.js" crossorigin="anonymous"></script>` +
		`<script>document.addEventListener("DOMContentLoaded",function(){renderMathInElement(document.body,` +
		`{delimiters:[{left:"$$",right:"$$",display:true},{left:"\\(",right:"\\)",display:false}]});});</script>`

	if i := strings.LastIndex(html, "</head>"); i >= 0 {
		html = html[:i] + head + "\n" + html[i:]
	} else {
		html = head + "\n" + html
	}
	if i := strings.LastIndex(html, "</body>"); i >= 0 {
		html = html[:i] + body + "\n" + html[i:]
	} else {
		html += body
	}
	return html
}

// reportStructuredMeta names documents whose meta carries a printed Go value
// instead of data (#154). The value was lost before it was stored, so nothing
// here can recover it — but a build that says "post `x`: meta field `faq` looks
// like a stringified Go value" costs one line, where the silence costs an
// afternoon of reading a template that is not at fault.
func (g *Generator) reportStructuredMeta(docs []mddb.Document) {
	if g.config.Quiet {
		return
	}
	for _, doc := range docs {
		for _, w := range doc.StructuredMetaWarnings() {
			fmt.Printf("   ⚠️  document %q: %s\n", doc.Key, w.Message())
		}
	}
}

// warnTemplateScriptContext names a theme file whose <title> sits inside a
// script block, where html/template escapes values as JavaScript and they
// render quoted (#152), and a `.Extra` lookup of front matter the parser keeps
// in its own field, which is always empty (#416). Read from the theme's own
// files rather than the parsed tree, because the defect is about where the
// tags are, which parsing discards.
func (g *Generator) warnTemplateScriptContext(templatePath string) {
	if g.config.Quiet {
		return
	}
	for _, sub := range []string{"", "layouts", "partials"} {
		files, _ := filepath.Glob(filepath.Join(templatePath, sub, htmlGlobPattern))
		for _, file := range files {
			src, err := os.ReadFile(file) // #nosec G304 -- the theme this build was pointed at
			if err != nil {
				continue
			}
			for _, f := range checkTemplateScriptContext(filepath.Base(file), string(src)) {
				fmt.Printf("   ⚠️  %s\n", f.Message())
			}
			for _, f := range checkTemplateExtraKeys(filepath.Base(file), string(src)) {
				fmt.Printf("   ⚠️  %s\n", f.Message())
			}
		}
	}
}
