package generator

// Archives obey the rule every other page already follows: a URL whose own
// rendered HTML says noindex is not listed in sitemap.xml (#503).

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/spagu/ssg/internal/taxonomy"
)

const (
	noindexHead = `<html><head><meta name="robots" content="noindex, follow"><title>x</title></head><body><p>x</p></body></html>`
	indexHead   = `<html><head><title>x</title></head><body><p>x</p></body></html>`
)

// noindexArchiveSite builds a post with a category, a tag, an author and a
// custom "audience" term. noindex names the templates whose output says
// noindex; authorNoindex does the same for author.html, written beside them.
func noindexArchiveSite(t *testing.T, noindex map[string]bool, authorNoindex bool, tx map[string]taxonomy.DefinitionConfig) string {
	t.Helper()
	cfg := newSiteFixture(t, `{"categories":[{"id":2,"name":"News","slug":"news"}],"media":[],`+
		`"users":[{"id":1,"name":"Ed","slug":"ed"}]}`,
		map[string]string{
			"posts/news/one.md": "---\ntitle: One\nslug: one\nstatus: publish\ntype: post\n" +
				"date: 2024-01-02\ncategories: [News]\ntags: [alpha]\naudience: [devs]\nauthor: 1\n---\n\nBody.\n",
		}, func(name string) string {
			if noindex[name] {
				return noindexHead
			}
			return indexHead
		})
	body := indexHead
	if authorNoindex {
		body = noindexHead
	}
	mustWrite(t, filepath.Join(cfg.TemplatesDir, "simple", "author.html"), `{{define "author.html"}}`+body+`{{end}}`)
	cfg.Taxonomies = tx
	cfg.Paginate = 1
	buildSiteFixture(t, cfg)
	return mustRead(t, filepath.Join(cfg.OutputDir, "sitemap.xml"))
}

func assertListed(t *testing.T, sitemap string, listed bool, locs ...string) {
	t.Helper()
	for _, loc := range locs {
		if got := strings.Contains(sitemap, loc); got != listed {
			t.Errorf("%s listed = %v, want %v:\n%s", loc, got, listed, sitemap)
		}
	}
}

// audienceOn declares the custom taxonomy the fixture post carries.
func audienceOn() map[string]taxonomy.DefinitionConfig {
	return map[string]taxonomy.DefinitionConfig{"audience": {}}
}

// TestNoindexArchivesLeftOutOfSitemap: the category and custom archives whose
// templates say noindex are dropped; the ones that do not stay.
func TestNoindexArchivesLeftOutOfSitemap(t *testing.T) {
	sitemap := noindexArchiveSite(t, map[string]bool{"category.html": true, "taxonomy.html": true}, false, audienceOn())
	assertListed(t, sitemap, false, "/category/news/", "/audience/")
	assertListed(t, sitemap, true, "/tag/alpha/", "/author/ed/")

	sitemap = noindexArchiveSite(t, map[string]bool{"tag.html": true}, true, audienceOn())
	assertListed(t, sitemap, false, "/tag/alpha/", "/author/ed/")
	assertListed(t, sitemap, true, "/category/news/")
}

// TestNoindexArchivePaginationNotListed: page 2 of an archive is a tail the
// sitemap never lists, so a noindex archive cannot leak one either.
func TestNoindexArchivePaginationNotListed(t *testing.T) {
	sitemap := noindexArchiveSite(t, map[string]bool{"tag.html": true}, false, nil)
	assertListed(t, sitemap, false, "/tag/alpha/page/")
}

// TestTagSitemapFalseWithIndexableTheme: the explicit switch still works.
func TestTagSitemapFalseWithIndexableTheme(t *testing.T) {
	off := false
	sitemap := noindexArchiveSite(t, nil, false, map[string]taxonomy.DefinitionConfig{"tag": {Sitemap: &off}})
	assertListed(t, sitemap, false, "/tag/alpha/")
	assertListed(t, sitemap, true, "/category/news/", "/author/ed/")
}

// TestAuthorSitemapFalse drops the author archives, and only those.
func TestAuthorSitemapFalse(t *testing.T) {
	off := false
	sitemap := noindexArchiveSite(t, nil, false, map[string]taxonomy.DefinitionConfig{"author": {Sitemap: &off}})
	assertListed(t, sitemap, false, "/author/ed/")
	assertListed(t, sitemap, true, "/category/news/", "/tag/alpha/")
}

// TestAuthorTaxonomyUnsupportedKeyFails: anything but sitemap is an error.
func TestAuthorTaxonomyUnsupportedKeyFails(t *testing.T) {
	cfg := newSiteFixture(t, `{"categories":[],"media":[],"users":[]}`, nil, nil)
	cfg.Taxonomies = map[string]taxonomy.DefinitionConfig{"author": {Path: "writers"}}
	gen, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	err = gen.Generate()
	if err == nil || !strings.Contains(err.Error(), "taxonomies.author only supports sitemap") {
		t.Fatalf("err = %v", err)
	}
}
