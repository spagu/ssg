package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spagu/ssg/internal/models"
)

// TestLinkEndingInSlashIsADirectoryNamedHTML reproduces #495: a link whose last
// segment ends in ".html" but which ends in "/" is a directory. The page, its
// custom output, the canonical and the sitemap all name player.html/.
func TestLinkEndingInSlashIsADirectoryNamedHTML(t *testing.T) {
	dir := t.TempDir()
	tmpl := filepath.Join(dir, "api.json")
	mustWrite(t, tmpl, `{"url":"{{ .Page.GetURL }}"}`)
	cfg := newSiteFixture(t, `{"categories":[],"media":[],"users":[]}`, map[string]string{
		"pages/player.md": "---\ntitle: Player\nslug: player\nstatus: publish\ntype: page\nlink: /openbsd/www/player.html/\n---\n\nA port.\n",
		"pages/flat.md":   "---\ntitle: Flat\nslug: flat\nstatus: publish\ntype: page\nlink: /openbsd/www/flat.html\n---\n\nA file.\n",
	}, nil)
	cfg.Domain = "example.com"
	cfg.CheckLinks = "strict"
	cfg.Outputs = []string{"html", "api"}
	cfg.OutputsCustom = []CustomOutput{{Name: "api", Suffix: "index.json", MIME: "application/json", Template: tmpl}}
	buildSiteFixture(t, cfg)

	out := cfg.OutputDir
	for _, want := range []string{"openbsd/www/player.html/index.html", "openbsd/www/player.html/index.json", "openbsd/www/flat.html"} {
		if info, err := os.Stat(filepath.Join(out, want)); err != nil || info.IsDir() {
			t.Errorf("%s was not written as a file: %v", want, err)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "openbsd/www/player.json")); err == nil {
		t.Error("the custom output followed the .html name out of its directory")
	}
	if sm := mustRead(t, filepath.Join(out, "sitemap.xml")); !strings.Contains(sm, "<loc>https://example.com/openbsd/www/player.html/</loc>") {
		t.Errorf("sitemap:\n%s", sm)
	}
}

// TestSitemapLocWithNoFileIsABrokenLink: the link check follows the sitemap
// to the output tree (#495).
func TestSitemapLocWithNoFileIsABrokenLink(t *testing.T) {
	g := newTestGen(t, "")
	g.config.Domain = "example.com"
	out := g.config.OutputDir
	mustWrite(t, filepath.Join(out, "a", "index.html"), "<html></html>")
	mustWrite(t, filepath.Join(out, "flat.html"), "<html></html>")
	mustWrite(t, filepath.Join(out, "sitemap.xml"), `<urlset>`+
		`<url><loc>https://example.com/a/</loc></url>`+
		`<url><loc>https://example.com/flat.html/</loc></url>`+
		`<url><loc>https://example.com/missing/</loc></url>`+
		`<url><loc>https://example.com/ignored/x/</loc></url>`+
		`<url><loc>https://other.test/x/</loc></url></urlset>`)
	g.sitemapWritten = []string{"sitemap.xml", "gone.xml"}
	g.config.CheckLinksIgnore = []string{"/ignored/"}
	got := g.sitemapBroken()
	if len(got) != 2 || got[0].href != "/flat.html/" || got[1].href != "/missing/" || got[0].from != "sitemap.xml" {
		t.Errorf("broken = %+v", got)
	}
}

// TestSitemapLocOutsideBasePathIsBroken: a loc the host would not serve from
// this site is reported too.
func TestSitemapLocOutsideBasePathIsBroken(t *testing.T) {
	g := newTestGen(t, "")
	g.config.BasePath = "/docs-site"
	mustWrite(t, filepath.Join(g.config.OutputDir, "sitemap.xml"), `<urlset><url><loc>/elsewhere/</loc></url></urlset>`)
	g.sitemapWritten = []string{"sitemap.xml"}
	if got := g.sitemapBroken(); len(got) != 1 {
		t.Errorf("broken = %+v", got)
	}
}

// TestReadSitemapLocsStopsOnBrokenXML keeps what was read before the error.
func TestReadSitemapLocsStopsOnBrokenXML(t *testing.T) {
	p := filepath.Join(t.TempDir(), "s.xml")
	mustWrite(t, p, `<urlset><url><loc>/a/</loc></url><url><loc>/b/`)
	if got := readSitemapLocs(p); len(got) != 1 || got[0] != "/a/" {
		t.Errorf("locs = %v", got)
	}
}

// TestRefTargetExistsDirectoryStyleNeedsADirectory pins the trailing-slash rule.
func TestRefTargetExistsDirectoryStyleNeedsADirectory(t *testing.T) {
	d := t.TempDir()
	mustWrite(t, filepath.Join(d, "f.html"), "x")
	mustWrite(t, filepath.Join(d, "dir", "index.html"), "x")
	mustWrite(t, filepath.Join(d, "bare", "x.txt"), "x")
	for _, c := range []struct {
		target string
		dir    bool
		want   bool
	}{
		{"f.html", false, true}, {"f.html", true, false},
		{"dir", true, true}, {"dir", false, true},
		{"bare", false, false}, {"nope", true, false}, {"nope", false, false},
	} {
		if got := refTargetExists(filepath.Join(d, c.target), c.dir); got != c.want {
			t.Errorf("refTargetExists(%s, %v) = %v", c.target, c.dir, got)
		}
	}
}

// TestDirectoryNamedHTMLModel covers the model side of #495.
func TestDirectoryNamedHTMLModel(t *testing.T) {
	p := models.Page{Type: "page", Slug: "x", Link: "/www/player.html/"}
	if got := p.GetURL(); got != "/www/player.html/" {
		t.Errorf("GetURL = %q", got)
	}
	if got := p.GetCanonical("example.com"); got != "https://example.com/www/player.html/" {
		t.Errorf("GetCanonical = %q", got)
	}
	if got := p.GetOutputPath(); got != "www/player.html/" {
		t.Errorf("GetOutputPath = %q", got)
	}
	g := newTestGen(t, "")
	if paths := g.getOutputPaths(p.GetOutputPath()); len(paths) != 1 || !strings.HasSuffix(filepath.ToSlash(paths[0]), "www/player.html/index.html") {
		t.Errorf("paths = %v", paths)
	}
	flat := models.Page{Type: "page", Slug: "x", Link: "/www/player.html"}
	if flat.GetOutputPath() != "www/player.html" || flat.GetURL() != "/www/player.html" {
		t.Errorf("flat link changed: %q %q", flat.GetOutputPath(), flat.GetURL())
	}
}
