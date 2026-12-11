package generator

// A verbatim HTML document never becomes a Page, so no branch of the sitemap
// could reach it however heavily the site linked it (#255).

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spagu/ssg/internal/models"
)

// buildStaticSourceSite publishes an SPA the way schema-resume.org does: a
// single hand-authored file, declared verbatim.
func buildStaticSourceSite(t *testing.T, sources func(dir string) []models.StaticSource) (Config, string) {
	t.Helper()
	cfg := newSiteFixture(t, `{"categories":[],"media":[],"users":[]}`,
		map[string]string{
			"pages/about.md": "---\ntitle: About\nslug: about\nstatus: publish\ntype: page\n---\n\nBody.\n",
		}, nil)

	app := filepath.Join(t.TempDir(), "editor")
	mustWrite(t, filepath.Join(app, indexHTMLName), `<html><head><title>Editor</title></head><body><p>app</p></body></html>`)
	mustWrite(t, filepath.Join(app, "app.js"), `console.log("x")`)
	cfg.StaticSources = sources(app)
	buildSiteFixture(t, cfg)
	return cfg, mustRead(t, filepath.Join(cfg.OutputDir, "sitemap.xml"))
}

// TestStaticSourceEntersTheSitemapWhenAsked: the site declares the file already,
// so it can say which of them is a document.
func TestStaticSourceEntersTheSitemapWhenAsked(t *testing.T) {
	cfg, sitemap := buildStaticSourceSite(t, func(dir string) []models.StaticSource {
		return []models.StaticSource{
			{Path: filepath.Join(dir, indexHTMLName), Dest: "editor/" + indexHTMLName, Sitemap: true, Priority: 0.8},
			{Path: filepath.Join(dir, "app.js"), Dest: "editor/app.js"},
		}
	})

	if _, err := os.Stat(filepath.Join(cfg.OutputDir, "editor", indexHTMLName)); err != nil {
		t.Fatalf("fixture did not publish the app: %v", err)
	}
	if !strings.Contains(sitemap, "<loc>https://example.com/editor/</loc>") {
		t.Errorf("the copied document is missing from the sitemap:\n%s", sitemap)
	}
	if !strings.Contains(sitemap, "<priority>0.8</priority>") {
		t.Error("the declared priority is not honoured")
	}
	// The asset beside it is not a document and must not be listed.
	if strings.Contains(sitemap, "app.js") {
		t.Error("an asset reached the sitemap")
	}
}

// TestStaticSourceStaysOutByDefault: most of what a site copies verbatim is an
// asset, so listing is opt-in.
func TestStaticSourceStaysOutByDefault(t *testing.T) {
	_, sitemap := buildStaticSourceSite(t, func(dir string) []models.StaticSource {
		return []models.StaticSource{{Path: filepath.Join(dir, indexHTMLName), Dest: "editor/" + indexHTMLName}}
	})

	if strings.Contains(sitemap, "/editor/") {
		t.Errorf("a copied file was listed without being asked for:\n%s", sitemap)
	}
}

// TestStaticSourceDirectoryUsesItsIndex: a whole directory published verbatim
// is addressed by the document at its root.
func TestStaticSourceDirectoryUsesItsIndex(t *testing.T) {
	_, sitemap := buildStaticSourceSite(t, func(dir string) []models.StaticSource {
		return []models.StaticSource{{Path: dir, Dest: "editor", Sitemap: true}}
	})

	if !strings.Contains(sitemap, "<loc>https://example.com/editor/</loc>") {
		t.Errorf("a directory entry did not resolve to its index:\n%s", sitemap)
	}
	// An unset priority is the 0.8 an ordinary page gets.
	if !strings.Contains(sitemap, "<priority>0.8</priority>") {
		t.Error("the default priority is not the page default")
	}
}

// TestStaticSourceHonoursNoindex: a copied document that marks itself noindex
// keeps itself out, the rule every other entry follows.
func TestStaticSourceHonoursNoindex(t *testing.T) {
	cfg := newSiteFixture(t, `{"categories":[],"media":[],"users":[]}`, nil, nil)
	app := filepath.Join(t.TempDir(), "editor")
	mustWrite(t, filepath.Join(app, indexHTMLName),
		`<html><head><meta name="robots" content="noindex"></head><body><p>app</p></body></html>`)
	cfg.StaticSources = []models.StaticSource{
		{Path: filepath.Join(app, indexHTMLName), Dest: "editor/" + indexHTMLName, Sitemap: true},
	}
	buildSiteFixture(t, cfg)

	if sitemap := mustRead(t, filepath.Join(cfg.OutputDir, "sitemap.xml")); strings.Contains(sitemap, "/editor/") {
		t.Errorf("a noindex document was advertised:\n%s", sitemap)
	}
}

// TestStaticSourceSitemapOnANonDocument: asking to list a stylesheet is a
// mistake, and saying so beats publishing a URL no crawler should index.
func TestStaticSourceSitemapOnANonDocument(t *testing.T) {
	g := newTestGen(t, "")
	g.config.Domain = "example.com"
	css := filepath.Join(g.config.OutputDir, "app.css")
	mustWrite(t, css, "body{}")

	out := captureBuildOutput(t, func() {
		g.recordStaticSitemapEntry(models.StaticSource{Path: "src/app.css", Sitemap: true}, css)
	})
	if !strings.Contains(out, "not an HTML document") {
		t.Errorf("no warning for a non-document:\n%s", out)
	}
	if len(g.staticSitemap) != 0 {
		t.Errorf("a stylesheet was recorded: %v", g.staticSitemap)
	}

	// And a path nothing was written to.
	out = captureBuildOutput(t, func() {
		g.recordStaticSitemapEntry(models.StaticSource{Path: "src/missing", Sitemap: true},
			filepath.Join(g.config.OutputDir, "missing"))
	})
	if !strings.Contains(out, "no HTML document was written") {
		t.Errorf("no warning for a missing document:\n%s", out)
	}
}

// TestStaticSitemapEdges covers the branches an ordinary build does not reach:
// a document another section already claimed, lastmod asked for outside a git
// checkout, and a build with nothing recorded.
func TestStaticSitemapEdges(t *testing.T) {
	g := newTestGen(t, "")
	g.config.Domain = "example.com"
	g.config.LastmodFromGit = true
	page := filepath.Join(g.config.OutputDir, "editor", indexHTMLName)
	mustWrite(t, page, `<html><head><title>E</title></head><body><p>x</p></body></html>`)
	g.recordStaticSitemapEntry(models.StaticSource{Path: page, Sitemap: true},
		filepath.Join(g.config.OutputDir, "editor"))

	// Claimed by an earlier section: listed once, not twice (#219).
	claimed := map[string]bool{"https://example.com/editor/": true}
	sb := renderStaticEntries(g, claimed)
	if sb != "" {
		t.Errorf("a claimed URL was listed again:\n%s", sb)
	}

	// Unclaimed: listed, and lastmod is simply absent outside a git checkout
	// rather than invented.
	sb = renderStaticEntries(g, map[string]bool{})
	if !strings.Contains(sb, "<loc>https://example.com/editor/</loc>") {
		t.Errorf("the entry is missing:\n%s", sb)
	}

	// Nothing recorded, nothing written.
	g.resetStaticSitemap()
	if sb = renderStaticEntries(g, map[string]bool{}); sb != "" {
		t.Errorf("an empty record wrote %q", sb)
	}
	if _, ok := g.gitLastModForFile(""); ok {
		t.Error("an empty path has no commit date")
	}
}

// TestStaticSitemapDatesWithoutGit: when git cannot date a copied document — a
// strictly confined snap sees neither the host's git nor its own — the entry
// has no <lastmod>, and the build says why (#260). 1.8.58 to 1.8.73 used the
// file's modification time instead; as in Hugo and jekyll-sitemap, and as
// Google asks, an untrustworthy date is now left out (1.8.74).
func TestStaticSitemapDatesWithoutGit(t *testing.T) {
	g := newTestGen(t, "")
	g.config.Domain = "example.com"
	g.config.LastmodFromGit = true
	// A source outside any repository: the git lookup can only fail.
	src := filepath.Join(t.TempDir(), indexHTMLName)
	mustWrite(t, src, `<html><head><title>E</title></head><body><p>x</p></body></html>`)
	dest := filepath.Join(g.config.OutputDir, "editor", indexHTMLName)
	mustWrite(t, dest, `<html><head><title>E</title></head><body><p>x</p></body></html>`)
	g.recordStaticSitemapEntry(models.StaticSource{Path: src, Sitemap: true}, dest)

	var sb string
	out := captureBuildOutput(t, func() { sb = renderStaticEntries(g, map[string]bool{}) })

	if strings.Contains(sb, "<lastmod>") {
		t.Errorf("a file's modification time is not a lastmod:\n%s", sb)
	}
	// And the build says why, instead of leaving it to be found by reading XML.
	if !strings.Contains(out, "lastmod_from_git") || !strings.Contains(out, "no <lastmod>") {
		t.Errorf("the missing date was silent:\n%s", out)
	}
	if !strings.Contains(out, "snap") {
		t.Errorf("the commonest cause is not named:\n%s", out)
	}
}

// TestStaticSitemapGitWarningIsOncePerBuild: one line however many documents it
// applies to, and none at all under --quiet.
func TestStaticSitemapGitWarningIsOncePerBuild(t *testing.T) {
	g := newTestGen(t, "")
	g.config.LastmodFromGit = true
	dir := t.TempDir()
	for _, name := range []string{"a", "b", "c"} {
		src := filepath.Join(dir, name+".html")
		mustWrite(t, src, "<html><body>x</body></html>")
		dest := filepath.Join(g.config.OutputDir, name, indexHTMLName)
		mustWrite(t, dest, "<html><body>x</body></html>")
		g.recordStaticSitemapEntry(models.StaticSource{Path: src, Sitemap: true}, dest)
	}

	var sb string
	out := captureBuildOutput(t, func() { sb = renderStaticEntries(g, map[string]bool{}) })
	if n := strings.Count(out, "lastmod_from_git is on"); n != 1 {
		t.Errorf("the warning appeared %d times, want 1:\n%s", n, out)
	}
	if n := strings.Count(sb, "<lastmod>"); n != 0 {
		t.Errorf("%d of 3 documents carry an invented date", n)
	}
}

// TestStaticSitemapNoDateWithoutASource: nothing to stat, no invented date.
func TestStaticSitemapNoDateWithoutASource(t *testing.T) {
	g := newTestGen(t, "")
	if !g.staticLastMod("").IsZero() {
		t.Error("an empty source produced a date")
	}
	if !g.staticLastMod(filepath.Join(t.TempDir(), "missing.html")).IsZero() {
		t.Error("a missing file produced a date")
	}
}

// TestStaticSitemapUsesGitWhenItCanAnswer: the half of #260 that was never
// broken — with the file inside the repository the build runs in, the date comes
// from the commit rather than the filesystem, and nothing is warned about.
//
// It uses one of this package's own tracked files as the source, because
// loadGitLastModTimes reads the repository of the working directory: a scratch
// repo elsewhere is invisible to it, which is itself worth knowing about a
// static_sources path that points outside the project.
func TestStaticSitemapUsesGitWhenItCanAnswer(t *testing.T) {
	g := newTestGen(t, "")
	g.config.LastmodFromGit = true
	src := "static_sitemap.go" // tracked, and beside this test
	if _, ok := g.gitLastModForFile(src); !ok {
		t.Skip("not a git checkout, or git is unavailable")
	}
	dest := filepath.Join(g.config.OutputDir, "app", indexHTMLName)
	mustWrite(t, dest, "<html><body>x</body></html>")
	g.recordStaticSitemapEntry(models.StaticSource{Path: src, Sitemap: true}, dest)

	var sb string
	out := captureBuildOutput(t, func() { sb = renderStaticEntries(g, map[string]bool{}) })
	if !strings.Contains(sb, "<lastmod>") {
		t.Errorf("the commit date is missing:\n%s", sb)
	}
	if strings.Contains(out, "could not date") {
		t.Errorf("git answered, so nothing should be warned about:\n%s", out)
	}
	// The commit date, not today's mtime of a file just written.
	if info, err := os.Stat(src); err == nil {
		gitDate, _ := g.gitLastModForFile(src)
		if !strings.Contains(sb, gitDate.Format("2006-01-02")) {
			t.Errorf("the date is not the commit date (mtime is %s):\n%s",
				info.ModTime().Format("2006-01-02"), sb)
		}
	}
}

// TestStaticSitemapGitWarningRespectsQuiet: --quiet is quiet.
func TestStaticSitemapGitWarningRespectsQuiet(t *testing.T) {
	g := newTestGen(t, "")
	g.config.Quiet = true
	if out := captureBuildOutput(t, func() { g.warnGitLastModUnavailable("x.html") }); out != "" {
		t.Errorf("--quiet printed %q", out)
	}
}

// TestStaticSitemapUnreadableSource: an entry whose source cannot be read is
// listed without a date, and says so rather than looking like #260 again.
func TestStaticSitemapUnreadableSource(t *testing.T) {
	g := newTestGen(t, "")
	dest := filepath.Join(g.config.OutputDir, "app", indexHTMLName)
	mustWrite(t, dest, "<html><body>x</body></html>")

	out := captureBuildOutput(t, func() {
		g.recordStaticSitemapEntry(models.StaticSource{Path: filepath.Join(t.TempDir(), "gone.html"), Sitemap: true}, dest)
	})
	if !strings.Contains(out, "cannot be read") {
		t.Errorf("no warning for an unreadable source:\n%s", out)
	}
	if len(g.staticSitemap) != 1 || g.staticSitemap[0].source != "" {
		t.Errorf("the entry should still be listed, dateless: %+v", g.staticSitemap)
	}
}

// renderStaticEntries renders just the static-source section, which is what the
// tests above used to read straight out of a shared builder.
func renderStaticEntries(g *Generator, claimed map[string]bool) string {
	var sb strings.Builder
	for _, e := range g.staticSourceEntries(claimed) {
		e.writeTo(&sb, sitemapDateLayout)
	}
	return sb.String()
}
