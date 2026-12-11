package generator

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spagu/ssg/internal/externalsource"
	"github.com/spagu/ssg/internal/models"
)

// mustBeXML fails unless doc parses completely with encoding/xml and carries an
// escaped ampersand (#513: a bare "&" in a URL made the whole feed unreadable).
func mustBeXML(t *testing.T, name, doc string) {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(doc))
	for {
		if _, err := dec.Token(); err != nil {
			if err.Error() == "EOF" {
				break
			}
			t.Fatalf("%s is not valid XML: %v\n%s", name, err, doc)
		}
	}
	if !strings.Contains(doc, "&amp;") {
		t.Errorf("%s has no escaped ampersand:\n%s", name, doc)
	}
}

// TestBuiltinAtomFeedEscapesURLs: a slug "q&a" ends up in the entry link and
// id, which must both be entity-escaped.
func TestBuiltinAtomFeedEscapesURLs(t *testing.T) {
	g := newTestGen(t, "")
	g.config.Domain = "example.com"
	posts := []models.Page{{
		Slug: "q&a", Title: "Q and A", Type: "post", Status: "publish",
		Date: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
	}}
	if err := g.writeFeed("feed.xml", "Q&A", "https://example.com/?a=1&b=2", posts, 10); err != nil {
		t.Fatalf("writeFeed: %v", err)
	}
	b, err := os.ReadFile(filepath.Join(g.config.OutputDir, "feed.xml"))
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	mustBeXML(t, "feed.xml", doc)
	for _, want := range []string{
		`<link href="https://example.com/?a=1&amp;b=2" rel="alternate"/>`,
		`<id>https://example.com/?a=1&amp;b=2</id>`,
		`q&amp;a`,
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("feed.xml missing %q:\n%s", want, doc)
		}
	}
}

// TestDeclaredFeedsEscapeURLs: a declared feed aggregating an external item at
// https://example.com/?p=1&utm_source=rss, in Atom and RSS, with paging links.
func TestDeclaredFeedsEscapeURLs(t *testing.T) {
	g := newTestGen(t, "")
	g.config.Domain = "example.com"
	g.externalData = map[string]interface{}{
		"ext": map[string]interface{}{"items": []interface{}{
			map[string]interface{}{
				"id": "https://example.com/?p=1&utm_source=rss", "url": "https://example.com/?p=1&utm_source=rss",
				"title": "External", "summary": "s", "tags": []string{"a&b"},
				"published": time.Date(2026, 8, 3, 0, 0, 0, 0, time.UTC),
			},
		}},
	}
	g.siteData.Posts = []models.Page{{
		Slug: "q&a", Title: "Own", Type: "post", Status: "publish",
		Date: time.Date(2026, 8, 4, 0, 0, 0, 0, time.UTC),
	}}
	agg := []models.FeedInput{{Source: "ext"}}
	g.config.Feeds = []models.FeedSpec{
		{Path: "/planet.xml", Title: "Planet", Aggregate: agg},
		{Path: "/planet-rss.xml", Title: "Planet", Format: "rss", Aggregate: agg},
	}
	if err := g.generateDeclaredFeeds(); err != nil {
		t.Fatalf("generateDeclaredFeeds: %v", err)
	}
	for _, rel := range []string{"planet.xml", "planet-rss.xml"} {
		b, err := os.ReadFile(filepath.Join(g.config.OutputDir, rel))
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		doc := string(b)
		mustBeXML(t, rel, doc)
		if !strings.Contains(doc, "https://example.com/?p=1&amp;utm_source=rss") {
			t.Errorf("%s lost the external URL:\n%s", rel, doc)
		}
	}
}

// TestRenderFeedsEscapeEveryLink: self, alternate and all four RFC 5005 links
// carry a "&" and a quote, in both formats.
func TestRenderFeedsEscapeEveryLink(t *testing.T) {
	u := func(s string) string { return "https://example.com/" + s + `?a=1&b="2"` }
	page := feedPage{
		title: "T", selfURL: u("self"), altURL: u("alt"),
		firstURL: u("first"), lastURL: u("last"), prevURL: u("prev"), nextURL: u("next"),
		items: []externalsource.FeedItem{{
			ID: u("id"), URL: u("item"), Title: "i", Tags: []string{`a"b&c`},
			Published: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		}},
	}
	g := newTestGen(t, "")
	for name, doc := range map[string]string{"atom": renderAtomFeed(g, page), "rss": renderRSSFeed(g, page)} {
		mustBeXML(t, name, doc)
		if strings.Count(doc, "&amp;b=&#34;2&#34;") < 6 {
			t.Errorf("%s: every link must be escaped:\n%s", name, doc)
		}
	}
}

// TestFeedAutodiscoveryEscapesAttributes: the <link rel="alternate"> tags are
// HTML attributes, escaped the same way.
func TestFeedAutodiscoveryEscapesAttributes(t *testing.T) {
	g := newTestGen(t, "")
	g.config.Domain = "example.com"
	g.config.Feed = true
	g.config.Feeds = []models.FeedSpec{{Path: "/a&b/feed.xml", Title: `Tom & "Jerry"`}}
	out := g.feedAutodiscoveryLinks("")
	if strings.Contains(out, `\"`) || !strings.Contains(out, `title="Tom &amp; &#34;Jerry&#34;"`) {
		t.Errorf("attributes not HTML-escaped:\n%s", out)
	}
}
