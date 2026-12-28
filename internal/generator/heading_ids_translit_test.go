package generator

import (
	"bytes"
	"strings"
	"testing"
)

const translitDoc = "## Zażółć gęślą jaźń\n\n## Łódź i Kraków\n\n## Łódź i Kraków\n\n## [Żółw](/x/) i *Œuvre*\n\n## Привет\n"

func renderHeadings(t *testing.T, translit bool) (g *Generator, html string) {
	t.Helper()
	g = &Generator{config: Config{TOCDepth: 3, SlugTransliterate: translit}}
	g.md = buildMarkdown(g.config)
	var buf bytes.Buffer
	if err := g.md.Convert([]byte(translitDoc), &buf); err != nil {
		t.Fatal(err)
	}
	return g, buf.String()
}

// #524: with slug_transliterate on, heading ids fold Latin diacritics like
// label slugs do; duplicates are numbered after the fold.
func TestHeadingIDsFollowSlugTransliterate(t *testing.T) {
	_, html := renderHeadings(t, true)
	for _, want := range []string{
		`id="zazolc-gesla-jazn"`, `id="lodz-i-krakow"`, `id="lodz-i-krakow-1"`,
		`id="zolw-i-oeuvre"`, `id="heading"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in:\n%s", want, html)
		}
	}
}

// The default keeps goldmark's ids: non-ASCII letters are dropped.
func TestHeadingIDsDefaultUnchanged(t *testing.T) {
	_, html := renderHeadings(t, false)
	for _, want := range []string{`id="za-gl-ja"`, `id="d-i-krakw"`, `id="d-i-krakw-1"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in:\n%s", want, html)
		}
	}
	if strings.Contains(html, "zazolc") {
		t.Error("default must not transliterate")
	}
}

// The table of contents reads the same ids as the rendered headings.
func TestTOCFollowsTransliteratedHeadingIDs(t *testing.T) {
	g, _ := renderHeadings(t, true)
	toc := string(g.tocHTML(translitDoc))
	for _, want := range []string{`href="#zazolc-gesla-jazn"`, `href="#lodz-i-krakow-1"`} {
		if !strings.Contains(toc, want) {
			t.Errorf("toc missing %s in %s", want, toc)
		}
	}
}
