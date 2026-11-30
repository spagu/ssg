package models

import "testing"

// TestDeclaredCanonical (#473): a site path is resolved against the domain, an
// absolute or protocol-relative URL is used as written, and no value means the
// page is its own canonical.
func TestDeclaredCanonical(t *testing.T) {
	for in, want := range map[string]string{
		"":                                "",
		"/www/nginx/":                     "https://example.com/www/nginx/",
		"https://example.org/www/nginx/":  "https://example.org/www/nginx/",
		"//cdn.example.org/www/nginx/":    "//cdn.example.org/www/nginx/",
		"https://example.com/net/curl/?a": "https://example.com/net/curl/?a",
	} {
		if got := (Page{Canonical: in}).DeclaredCanonical("example.com"); got != want {
			t.Errorf("DeclaredCanonical(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestSitemapOptOut (#473): the one value front matter and content_map share.
func TestSitemapOptOut(t *testing.T) {
	for in, want := range map[string]bool{"no": true, "NO": true, "No": true, "": false, "false": false, "yes": false} {
		if got := SitemapOptOut(in); got != want {
			t.Errorf("SitemapOptOut(%q) = %v, want %v", in, got, want)
		}
	}
}
