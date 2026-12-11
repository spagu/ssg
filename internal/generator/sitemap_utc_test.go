package generator

// <lastmod> is a UTC instant, never a date in the zone the source carried (#509).

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spagu/ssg/internal/models"
)

// utcBuild is 2026-12-09 18:00 UTC, the build time of the reproduction in #509.
const utcBuildEpoch = "1796839200"

// utcSite builds a one-post site whose post carries `modified`.
func utcSite(t *testing.T, modified string, apply func(cfg *Config)) Config {
	t.Helper()
	t.Setenv("SOURCE_DATE_EPOCH", utcBuildEpoch)
	files := map[string]string{
		"posts/blog/p.md": "---\ntitle: P\nslug: p\nstatus: publish\ntype: post\ndate: 2026-01-01\nmodified: " +
			modified + "\ncategories: [News]\n---\n\nB.\n",
	}
	cfg := newSiteFixture(t, `{"categories":[{"id":2,"name":"News","slug":"news"}],"media":[],"users":[]}`, files, nil)
	if apply != nil {
		apply(&cfg)
	}
	buildSiteFixture(t, cfg)
	return cfg
}

// lastmodOf returns the <lastmod> of the entry whose <loc> ends with suffix.
func lastmodOf(t *testing.T, raw, suffix string) string {
	t.Helper()
	for _, block := range strings.Split(raw, "<url>")[1:] {
		loc := block[strings.Index(block, "<loc>")+5 : strings.Index(block, "</loc>")]
		if !strings.HasSuffix(loc, suffix) {
			continue
		}
		i := strings.Index(block, "<lastmod>")
		if i < 0 {
			return ""
		}
		return block[i+9 : strings.Index(block, "</lastmod>")]
	}
	t.Fatalf("no entry ending %q in:\n%s", suffix, raw)
	return ""
}

// A +08:00 timestamp that is still yesterday in UTC must not publish tomorrow.
func TestLastmodIsCutInUTC(t *testing.T) {
	cfg := utcSite(t, "2026-12-10T01:19:47+08:00", nil)
	raw := mustRead(t, filepath.Join(cfg.OutputDir, "sitemap.xml"))
	for _, suffix := range []string{"/p/", "example.com/", "/category/news/"} {
		if got := lastmodOf(t, raw, suffix); got != "2026-12-09" {
			t.Errorf("%s lastmod = %q, want 2026-12-09 (hub or entry)", suffix, got)
		}
	}
}

// The sitemap index carries the newest entry of each child file, in UTC too.
func TestSitemapIndexLastmodIsUTC(t *testing.T) {
	cfg := utcSite(t, "2026-12-10T01:19:47+08:00", func(cfg *Config) {
		cfg.Sitemaps = []models.SitemapSpec{{Path: "/sitemap-posts.xml", Include: []string{"posts"}}}
	})
	raw := mustRead(t, filepath.Join(cfg.OutputDir, "sitemap.xml"))
	if !strings.Contains(raw, "<sitemapindex") {
		t.Fatalf("want an index:\n%s", raw)
	}
	if strings.Contains(raw, "2026-12-10") || !strings.Contains(raw, "<lastmod>2026-12-09</lastmod>") {
		t.Errorf("index lastmod not in UTC:\n%s", raw)
	}
}

// datetime is the full W3C instant in UTC, on entries and in the index.
func TestLastmodDatetimeFormat(t *testing.T) {
	cfg := utcSite(t, "2026-12-10T01:19:47+08:00", func(cfg *Config) {
		cfg.SitemapLastmodFormat = "datetime"
		cfg.Sitemaps = []models.SitemapSpec{{Path: "/sitemap-posts.xml", Include: []string{"posts"}}}
	})
	index := mustRead(t, filepath.Join(cfg.OutputDir, "sitemap.xml"))
	if !strings.Contains(index, "<lastmod>2026-12-09T17:19:47Z</lastmod>") {
		t.Errorf("index:\n%s", index)
	}
	child := mustRead(t, filepath.Join(cfg.OutputDir, "sitemap-posts.xml"))
	if got := lastmodOf(t, child, "/p/"); got != "2026-12-09T17:19:47Z" {
		t.Errorf("entry lastmod = %q", got)
	}
}

// A lastmod after the build time is cut back to it, and the build says so.
func TestFutureLastmodIsClamped(t *testing.T) {
	cfg := utcSite(t, "2027-06-01T00:00:00Z", func(cfg *Config) { cfg.SitemapLastmodFormat = "datetime" })
	raw := mustRead(t, filepath.Join(cfg.OutputDir, "sitemap.xml"))
	if got := lastmodOf(t, raw, "/p/"); got != "2026-12-09T18:00:00Z" {
		t.Errorf("clamped lastmod = %q, want the build time", got)
	}
}

func TestNormaliseLastmodsWarns(t *testing.T) {
	g := newTestGen(t, "")
	g.buildTime = time.Date(2026, 12, 9, 18, 0, 0, 0, time.UTC)
	entries := []sitemapEntry{
		{loc: "a", lastmod: g.buildTime.Add(time.Hour)},
		{loc: "b", lastmod: g.buildTime.Add(-time.Hour)},
		{loc: "c"},
	}
	out := captureGeneratorStdout(t, func() { g.normaliseLastmods(entries) })
	if !strings.Contains(out, "1 sitemap <lastmod>") || !strings.Contains(out, "build time") {
		t.Errorf("warning = %q", out)
	}
	if !entries[0].lastmod.Equal(g.buildTime) || entries[2].lastmod.IsZero() == false {
		t.Errorf("entries = %+v", entries)
	}
	if entries[1].lastmod.Location() != time.UTC {
		t.Errorf("not converted to UTC")
	}

	// Quiet and clean builds print nothing.
	g.config.Quiet = true
	if out := captureGeneratorStdout(t, func() { g.normaliseLastmods(entries[:1]) }); out != "" {
		t.Errorf("quiet build printed %q", out)
	}
	g.config.Quiet = false
	if out := captureGeneratorStdout(t, func() { g.normaliseLastmods(entries[1:]) }); out != "" {
		t.Errorf("clean build printed %q", out)
	}
}

func TestLastmodLayout(t *testing.T) {
	g := newTestGen(t, "")
	for format, want := range map[string]string{"": sitemapDateLayout, "date": sitemapDateLayout, "bogus": sitemapDateLayout, "datetime": time.RFC3339} {
		g.config.SitemapLastmodFormat = format
		if got := g.lastmodLayout(); got != want {
			t.Errorf("%q -> %q, want %q", format, got, want)
		}
	}
}

func TestTmplUTC(t *testing.T) {
	zone := time.FixedZone("x", 8*3600)
	in := time.Date(2026, 12, 10, 1, 19, 0, 0, zone)
	if got := tmplFormatDate(tmplUTC(in), "2006-01-02"); got != "2026-12-09" {
		t.Errorf("utc(time) = %q", got)
	}
	if got := tmplFormatDate(tmplUTC(&in), "2006-01-02"); got != "2026-12-09" {
		t.Errorf("utc(*time) = %q", got)
	}
	var nilTime *time.Time
	if got := tmplUTC(nilTime); got != nil {
		t.Errorf("utc(nil *time) = %v", got)
	}
	if got := tmplUTC("x"); got != "x" {
		t.Errorf("utc(string) = %v", got)
	}
}
