package externalsource

// content_map.sitemap, canonical and robots (#473): a record can leave the
// sitemap, name another page as its canonical and carry a robots directive,
// as front matter lets a page written by hand.

import (
	"strings"
	"testing"
)

// TestMapRecordsIndexingFields: a field, a template and a constant each reach
// the page field front matter sets; unmapped records keep them empty.
func TestMapRecordsIndexingFields(t *testing.T) {
	m := ContentMap{Title: "name", Slug: "{{.sku}}"}
	m.Canonical = "canonicalPath"
	m.Sitemap = "{{if .canonicalPath}}no{{end}}"
	m.Robots = "=noarchive"
	imp, warnings, err := MapRecords(mappedSource(m), []interface{}{
		map[string]interface{}{"sku": "D-1", "name": "Duplicate", "canonicalPath": "/www/nginx/"},
		map[string]interface{}{"sku": "O-1", "name": "Original", "canonicalPath": ""},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 0 {
		t.Errorf("warnings = %v", warnings)
	}
	dup, orig := imp.Posts[0], imp.Posts[1]
	if dup.Canonical != "/www/nginx/" || dup.Sitemap != "no" || dup.Robots != "noarchive" {
		t.Errorf("duplicate = canonical %q sitemap %q robots %q", dup.Canonical, dup.Sitemap, dup.Robots)
	}
	if orig.Canonical != "" || orig.Sitemap != "" || orig.Robots != "noarchive" {
		t.Errorf("original = canonical %q sitemap %q robots %q", orig.Canonical, orig.Sitemap, orig.Robots)
	}
	for _, only := range []ContentMap{{Canonical: "c"}, {Sitemap: "=no"}, {Robots: "=noindex"}} {
		if only.Empty() {
			t.Errorf("%+v is not empty", only)
		}
	}
}

// TestMapRecordsSitemapValueNotUnderstood: a value front matter would ignore
// is still ignored, and said so, since a record's value is usually computed.
func TestMapRecordsSitemapValueNotUnderstood(t *testing.T) {
	m := ContentMap{Title: "name", Slug: "{{.sku}}", Sitemap: "hide"}
	imp, warnings, err := MapRecords(mappedSource(m), []interface{}{
		map[string]interface{}{"sku": "A", "name": "A", "hide": "false"},
		map[string]interface{}{"sku": "B", "name": "B", "hide": "NO"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "record 1") ||
		!strings.Contains(warnings[0], `content_map.sitemap: "false"`) {
		t.Errorf("warnings = %v", warnings)
	}
	if imp.Posts[0].Sitemap != "false" || imp.Posts[1].Sitemap != "NO" {
		t.Errorf("values are kept as written: %q %q", imp.Posts[0].Sitemap, imp.Posts[1].Sitemap)
	}
}

// TestMapRecordsEdges covers the branches the field tests do not reach: data
// that is not a list of records, an empty term list, a template that fails
// while running, and a source name whose hash overflows.
func TestMapRecordsEdges(t *testing.T) {
	if _, _, err := MapRecords(mappedSource(productMap()), "not records"); err == nil {
		t.Error("a string is not a list of records")
	}
	m := ContentMap{Title: "name", Taxonomies: map[string]string{"tag": "tags"}}
	imp, _, err := MapRecords(mappedSource(m), []interface{}{
		map[string]interface{}{"name": "A", "tags": []interface{}{}},
	})
	if err != nil || len(imp.Posts[0].TaxonomiesFM) != 0 {
		t.Errorf("an empty term list adds no taxonomy: %v %v", imp, err)
	}
	if _, err := renderRecordTemplate(map[string]interface{}{"x": []interface{}{}}, "{{index .x 3}}"); err == nil {
		t.Error("an index out of range fails the template")
	}
	if id := recordID(strings.Repeat("z", 64), 0); id <= 0 {
		t.Errorf("recordID = %d, want positive", id)
	}
}
