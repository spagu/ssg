package generator

import "testing"

// TestMinifyHTMLKeepsInlineSpace pins that whitespace between inline elements
// collapses to one space instead of vanishing (#497).
func TestMinifyHTMLKeepsInlineSpace(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"issue", `<li><strong>Phone:</strong> <a href="tel:123">123</a></li>`, `<li><strong>Phone:</strong> <a href="tel:123">123</a></li>`},
		{"em b", "<p><em>a</em> <b>b</b></p>", "<p><em>a</em> <b>b</b></p>"},
		{"newline run", "<p><span>x</span>\n  <a>y</a></p>", "<p><span>x</span> <a>y</a></p>"},
		{"text and inline", "<p>see <b>this</b> now <i>x</i></p>", "<p>see <b>this</b> now <i>x</i></p>"},
		{"block trimmed", "<p>a</p>\n<p>b</p>", "<p>a</p><p>b</p>"},
		{"block then inline", "<div>\n  <span>a</span>\n</div>", "<div><span>a</span></div>"},
		{"comment gap", "<b>a</b> <!-- c --> <i>b</i>", "<b>a</b> <i>b</i>"},
		{"doctype", "<!DOCTYPE html>\n<html>", "<!DOCTYPE html><html>"},
		{"pre untouched", "<pre>a  <b>x</b>\n\n <i>y</i></pre>", "<pre>a  <b>x</b>\n\n <i>y</i></pre>"},
		{"textarea untouched", "<textarea> <b> </b>  </textarea>", "<textarea> <b> </b>  </textarea>"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := minifyHTMLString(tc.in, nil); got != tc.want {
				t.Errorf("got %q want %q", got, tc.want)
			}
		})
	}
	if got := tagNameAt("<", 0); got != "" {
		t.Errorf("tagNameAt at end = %q", got)
	}
	if got := tagNameAt("</", 0); got != "" {
		t.Errorf("tagNameAt close at end = %q", got)
	}
}
