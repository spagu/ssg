package models

import "testing"

// #495: a link ending in "/" names a directory even when its last segment
// ends in .html; without the slash it is still a file.
func TestGetOutputPathDirNamedHTML(t *testing.T) {
	cases := map[string]string{
		"/openbsd/www/player.html/": "openbsd/www/player.html/",
		"/openbsd/www/player.html":  "openbsd/www/player.html",
		"/devel/term.js/":           "devel/term.js",
	}
	for link, want := range cases {
		if got := (Page{Link: link}).GetOutputPath(); got != want {
			t.Errorf("GetOutputPath(%q) = %q, want %q", link, got, want)
		}
	}
}
