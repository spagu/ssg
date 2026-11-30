package generator

// content_map.canonical and content_map.sitemap (#473): a record that
// duplicates another page names it as canonical and leaves the sitemap, and
// og:url, .CanonicalURL and the JSON-LD url agree with that canonical.

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/spagu/ssg/internal/models"
)

// canonicalSite is mappedTaxonomySite with SEO on, a post template that writes
// the canonical the way a theme would, and the #473 fields mapped.
func canonicalSite(t *testing.T, sitemap string) Config {
	t.Helper()
	cfg := mappedTaxonomySite(t, `[
		{"origin":"www/nginx","slug":"f-nginx","maintainerTerm":"a@example.com","canonicalPath":""},
		{"origin":"dragonfly/nginx","slug":"d-nginx","maintainerTerm":"a@example.com","canonicalPath":"/www/nginx/"}
	]`)
	mustWrite(t, filepath.Join(cfg.TemplatesDir, "simple", "post.html"),
		`{{define "post.html"}}<html><head><title>{{.Title}}</title>`+
			`<link rel="canonical" href="{{.CanonicalURL}}"></head>`+
			`<body>fm:{{.Canonical}}|url:{{.CanonicalURL}}</body></html>{{end}}`)
	src := cfg.ExternalSources.Sources["ports"]
	src.ContentMap.Canonical = "canonicalPath"
	src.ContentMap.Sitemap = sitemap
	cfg.ExternalSources.Sources["ports"] = src
	cfg.SEO = true
	return cfg
}

// TestMappedCanonicalAndSitemap: the duplicate leaves every sitemap file,
// split ones included, and every URL ssg derives from its canonical names the
// original; the original stays its own canonical and in its sitemap.
func TestMappedCanonicalAndSitemap(t *testing.T) {
	cfg := canonicalSite(t, "{{if .canonicalPath}}no{{end}}")
	cfg.Sitemaps = []models.SitemapSpec{
		{Path: "/sitemap-dragonfly.xml", Prefix: models.PathList{"/dragonfly/"}},
		{Path: "/sitemap-www.xml", Prefix: models.PathList{"/www/"}},
	}
	buildSiteFixture(t, cfg)
	read := func(name ...string) string {
		return mustRead(t, filepath.Join(append([]string{cfg.OutputDir}, name...)...))
	}

	files, _ := filepath.Glob(filepath.Join(cfg.OutputDir, "sitemap*.xml"))
	if len(files) < 2 {
		t.Fatalf("sitemap files = %v", files)
	}
	for _, name := range files {
		if s := mustRead(t, name); strings.Contains(s, "/dragonfly/nginx/") {
			t.Errorf("%s lists the duplicate:\n%s", name, s)
		}
	}
	if s := read("sitemap-www.xml"); !strings.Contains(s, "<loc>https://example.com/www/nginx/</loc>") {
		t.Errorf("the original stays in its sitemap:\n%s", s)
	}

	dup := read("dragonfly", "nginx", "index.html")
	want := "https://example.com/www/nginx/"
	for _, part := range []string{
		`<meta property="og:url" content="` + want + `">`,
		`"url":"` + want + `"`,
		"fm:" + want + "|url:" + want,
		`<link rel="canonical" href="` + want + `">`,
	} {
		if !strings.Contains(dup, part) {
			t.Errorf("duplicate page lacks %s:\n%s", part, dup)
		}
	}
	orig := read("www", "nginx", "index.html")
	if !strings.Contains(orig, `og:url" content="`+want+`"`) || !strings.Contains(orig, "fm:|url:"+want) {
		t.Errorf("the original is its own canonical:\n%s", orig)
	}
}

// TestMappedCanonicalKeepsTheSitemapEntry: a foreign canonical alone does not
// take a record out of the sitemap; sitemap_prune_canonical does, from the
// canonical the page was rendered with.
func TestMappedCanonicalKeepsTheSitemapEntry(t *testing.T) {
	cfg := canonicalSite(t, "")
	buildSiteFixture(t, cfg)
	if s := mustRead(t, filepath.Join(cfg.OutputDir, "sitemap.xml")); !strings.Contains(s, "/dragonfly/nginx/") {
		t.Errorf("without sitemap or pruning the record stays:\n%s", s)
	}

	cfg = canonicalSite(t, "")
	cfg.SitemapPruneCanonical = true
	buildSiteFixture(t, cfg)
	s := mustRead(t, filepath.Join(cfg.OutputDir, "sitemap.xml"))
	if strings.Contains(s, "/dragonfly/nginx/") || !strings.Contains(s, "/www/nginx/") {
		t.Errorf("sitemap_prune_canonical drops the duplicate only:\n%s", s)
	}
}

// TestFrontMatterCanonicalPath: front matter `canonical:` goes through the same
// resolution, so a hand-written page with a site path gets an absolute
// canonical and an og:url that agrees with it.
func TestFrontMatterCanonicalPath(t *testing.T) {
	cfg := newSiteFixture(t, `{"categories":[],"media":[],"users":[]}`, map[string]string{
		"pages/copy.md": "---\ntitle: Copy\nslug: copy\nstatus: publish\ntype: page\ncanonical: /original/\nrobots: noarchive\n---\n\nCopy.\n",
	}, func(name string) string {
		if name != "page.html" {
			return `<html><body>x</body></html>`
		}
		return `<html><head><title>x</title><link rel="canonical" href="{{or .Canonical .CanonicalURL}}"></head><body>x</body></html>`
	})
	cfg.SEO = true
	buildSiteFixture(t, cfg)
	out := mustRead(t, filepath.Join(cfg.OutputDir, "copy", "index.html"))
	if !strings.Contains(out, `og:url" content="https://example.com/original/"`) ||
		!strings.Contains(out, `rel="canonical" href="https://example.com/original/"`) {
		t.Errorf("front matter canonical path:\n%s", out)
	}
}
