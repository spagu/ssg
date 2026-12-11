package generator

// Tests for #514 (a date without an offset is the author's local time in the
// page's zone) and #515 (default dated URLs and date archives use that same
// zoned calendar day).

import (
	"testing"
	"time"

	"github.com/spagu/ssg/internal/models"
)

// zonedPostGen finalizes one post with the given front-matter date string.
func zonedPostGen(t *testing.T, cfg Config, lang, date string) (*Generator, models.Page) {
	t.Helper()
	g := newTestGen(t, "")
	cfg.OutputDir, cfg.Domain = g.config.OutputDir, "example.com"
	g.config = cfg
	g.siteLoc, g.langLocs = resolveLocations(cfg)
	pf := models.Page{Title: "Hello", Slug: "hello", Type: "post", Status: "publish", Lang: lang}
	parsed, local, ok := models.ParseDateZone(date)
	if !ok {
		t.Fatalf("unparseable test date %q", date)
	}
	pf.Date, pf.DateLocal = parsed, local
	g.siteData.Posts = []models.Page{pf}
	if err := g.finalizeLoadedContent(); err != nil {
		t.Fatal(err)
	}
	return g, g.siteData.Posts[0]
}

func TestZonelessDateKeepsAuthorsDayWestOfUTC(t *testing.T) {
	g, p := zonedPostGen(t, Config{Timezone: "America/New_York"}, "", "2024-01-01")
	if got := p.Date.Format("2006-01-02 15:04"); got != "2024-01-01 00:00" {
		t.Errorf(".Date = %s, want 2024-01-01 00:00", got)
	}
	if got := p.GetURL(); got != "/2024/01/01/hello/" {
		t.Errorf("URL = %s, want /2024/01/01/hello/", got)
	}
	if got := g.pageDate(p, p.Date).Day(); got != 1 {
		t.Errorf("pageDate day = %d, want 1 (idempotent)", got)
	}
	got := collectDateArchives(g.siteData.Posts, depthDay)
	seen := map[string]bool{}
	for _, a := range got {
		seen[a.Path] = true
	}
	if !seen["2024"] || !seen["2024/01/01"] || seen["2023"] {
		t.Errorf("archives = %v, want 2024 and 2024/01/01 only", seen)
	}
}

func TestZonelessTimeKeepsWallClockEastOfUTC(t *testing.T) {
	_, p := zonedPostGen(t, Config{Timezone: "Europe/Warsaw"}, "", "2024-01-01 00:30")
	if got := p.Date.Format("15:04"); got != "00:30" {
		t.Errorf("wall clock = %s, want 00:30", got)
	}
}

func TestExplicitOffsetIsConvertedToSiteZone(t *testing.T) {
	g, p := zonedPostGen(t, Config{Timezone: "Europe/Warsaw"}, "", "2023-12-31T23:30:00Z")
	if got := p.GetURL(); got != "/2024/01/01/hello/" {
		t.Errorf("URL = %s, want /2024/01/01/hello/", got)
	}
	for _, a := range collectDateArchives(g.siteData.Posts, depthYear) {
		if a.Path != "2024" {
			t.Errorf("archive %s, want 2024 only", a.Path)
		}
	}
}

func TestNoTimezoneLeavesDatesUTC(t *testing.T) {
	_, p := zonedPostGen(t, Config{}, "", "2024-01-01 00:30")
	if p.Date.Location() != time.UTC || p.Date.Format("2006-01-02 15:04") != "2024-01-01 00:30" {
		t.Errorf("Date = %v, want unchanged UTC", p.Date)
	}
	if got := p.GetURL(); got != "/2024/01/01/hello/" {
		t.Errorf("URL = %s", got)
	}
}

func TestLanguageTimezoneWinsForZonelessDates(t *testing.T) {
	cfg := Config{Timezone: "Europe/Warsaw", LanguageTimezones: map[string]string{"en": "America/New_York"}}
	_, p := zonedPostGen(t, cfg, "en", "2024-01-01")
	if p.Date.Location().String() != "America/New_York" || p.Date.Day() != 1 {
		t.Errorf("Date = %v, want 2024-01-01 in New York", p.Date)
	}
}

func TestPermalinkTokensAgreeWithDefaultURL(t *testing.T) {
	g, p := zonedPostGen(t, Config{Timezone: "America/New_York", Permalinks: map[string]string{"post": "/:year/:month/:day/:slug/"}}, "", "2024-01-01")
	if p.PermalinkPath != "2024/01/01/hello" {
		t.Errorf("PermalinkPath = %q", p.PermalinkPath)
	}
	_ = g
}

func TestMovedDateURLGetsAlias(t *testing.T) {
	// The default URL of a zone-less date always used the written day, so it
	// does not move and needs no redirect.
	_, p := zonedPostGen(t, Config{Timezone: "America/New_York"}, "", "2024-01-01")
	if len(p.Aliases) != 0 {
		t.Errorf("Aliases = %v, want none", p.Aliases)
	}
	_, q := zonedPostGen(t, Config{Timezone: "Europe/Warsaw"}, "", "2023-12-31T23:30:00Z")
	if q.GetURL() != "/2024/01/01/hello/" {
		t.Fatalf("URL = %s", q.GetURL())
	}
	// Old default URL was the parsed (UTC) calendar day.
	if len(q.Aliases) != 1 || q.Aliases[0] != "/2023/12/31/hello/" {
		t.Errorf("Aliases = %v, want [/2023/12/31/hello/]", q.Aliases)
	}
}

func TestMovedDateURLAliasSkipsTakenAddress(t *testing.T) {
	g := newTestGen(t, "")
	g.config.Timezone = "Europe/Warsaw"
	g.siteLoc, g.langLocs = resolveLocations(g.config)
	moved := models.Page{Title: "A", Slug: "a", Type: "post", Date: utcNewYearHalfHourBefore}
	other := models.Page{Title: "B", Slug: "a", Type: "post", Date: time.Date(2023, 12, 31, 12, 0, 0, 0, time.UTC)}
	g.siteData.Posts = []models.Page{moved, other}
	if err := g.finalizeLoadedContent(); err != nil {
		t.Fatal(err)
	}
	if got := g.siteData.Posts[0].Aliases; len(got) != 0 {
		t.Errorf("alias %v would shadow the other post", got)
	}
}

func TestMovedDateURLAliasWithPermalinkAndI18n(t *testing.T) {
	g := newTestGen(t, "")
	g.config.Timezone = "America/New_York"
	g.config.Permalinks = map[string]string{"post": "/:year/:month/:day/:slug/"}
	g.config.I18n.Enabled = true
	g.siteLoc, g.langLocs = resolveLocations(g.config)
	// Zone-less 2024-01-01: the permalink tokens used to say 2023/12/31.
	g.siteData.Posts = []models.Page{{Title: "A", Slug: "a", Type: "post",
		Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), DateLocal: true}}
	_ = g.finalizeLoadedContent()
	if got := g.siteData.Posts[0].Aliases; len(got) != 1 || got[0] != "/2023/12/31/a/" {
		t.Errorf("Aliases = %v", got)
	}
}
