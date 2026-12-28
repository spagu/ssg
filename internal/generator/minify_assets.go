package generator

// CSS and JS asset minification (minify_css, minify_js). It runs on files in
// the output after bundling, so bundles go through the same code.
//
// Both minifiers only remove what cannot change meaning: comments (except
// licence notices, #523) and whitespace in code. Quoted strings and the inside
// of an unquoted url() are copied byte for byte (#522).

import (
	"os"
	"regexp"
	"strings"
	"unicode"
)

// CSS/JS minification patterns, compiled once (PERF-006).
var (
	// Structural delimiters: whitespace on either side of these is never
	// significant, so both sides go.
	minCSSSpacesRe = regexp.MustCompile(`\s*([{};,])\s*`)
	// A colon is not one of them. Whitespace BEFORE it can be the descendant
	// combinator — `.prose :where(p)` selects a paragraph inside .prose, while
	// `.prose:where(p)` selects an element that is both, which is nothing —
	// and the rules still parse afterwards, so nothing errors and the styling
	// is simply gone (#222). Only the space after a colon is removed, which is
	// where the compression was anyway: declarations are written `color: red`,
	// not `color :red`.
	minCSSColonRe     = regexp.MustCompile(`:[ \t]+`)
	minJSEmptyLinesRe = regexp.MustCompile(`\n\s*\n`)
	minIntraSpaceRe   = regexp.MustCompile(`[ \t]{2,}`)
	minLineEndSpaceRe = regexp.MustCompile(`[ \t]+\n`)
)

// assetMinifier turns a stylesheet or script into its minified form.
// keepLegal keeps licence comments (see isLegalComment).
type assetMinifier func(s string, keepLegal bool) string

// minifyAssetFile minifies a CSS/JS file in place. Without source maps it uses
// the given full minifier. With source maps (BLOG-007/GO-004) it uses the
// line-preserving minifier and writes an accurate v3 map next to the file.
// Empty inputs are then left untouched so no dangling map is produced.
func (g *Generator) minifyAssetFile(path string, full, linePreserving assetMinifier) error {
	original, err := os.ReadFile(path) // #nosec G304 -- CLI tool reads user's output files
	if err != nil {
		return err
	}
	keepLegal := !g.config.DropLegalComments
	if !g.config.SourceMap {
		// #nosec G306,G703 -- Web content files need to be world-readable, CLI tool writes user's output
		return os.WriteFile(path, []byte(full(string(original), keepLegal)), 0644)
	}
	if strings.TrimSpace(string(original)) == "" {
		return nil
	}
	return writeWithSourceMap(path, string(original), linePreserving(string(original), keepLegal))
}

// minifyCSS removes comments and the whitespace around CSS punctuation.
// Trimming the start of the result only ever cuts code: no verbatim span
// begins with whitespace.
func minifyCSS(s string, keepLegal bool) string {
	s = rewriteCSSCode(stripComments(s, styleCSS, false, keepLegal), squeezeCSS, unicode.IsSpace)
	return strings.TrimLeftFunc(s, unicode.IsSpace)
}

// squeezeCSS removes line breaks and the whitespace around CSS punctuation
// from code, and shortens what is left to single spaces.
func squeezeCSS(code string) string {
	code = strings.ReplaceAll(code, "\n", "")
	code = strings.ReplaceAll(code, "\r", "")
	code = minCSSSpacesRe.ReplaceAllString(code, "$1")
	code = minCSSColonRe.ReplaceAllString(code, ":")
	return minMultiSpaceRe.ReplaceAllString(code, " ")
}

// minifyCSSLinePreserving strips comments and collapses intra-line whitespace
// but keeps one output line per input line, so the emitted source map is exact.
func minifyCSSLinePreserving(s string, keepLegal bool) string {
	return rewriteCSSCode(stripComments(s, styleCSS, true, keepLegal), collapseLineSpace, isBlank)
}

// minifyJS removes comments and empty lines.
func minifyJS(s string, keepLegal bool) string {
	s = stripComments(s, styleJS, false, keepLegal)
	return strings.TrimSpace(minJSEmptyLinesRe.ReplaceAllString(s, "\n"))
}

// minifyJSLinePreserving strips comments and collapses intra-line whitespace
// while keeping the line count stable, so the emitted source map is exact.
func minifyJSLinePreserving(s string, keepLegal bool) string {
	return strings.TrimRight(collapseLineSpace(stripComments(s, styleJS, true, keepLegal)), " \t")
}

// collapseLineSpace shortens runs of spaces and tabs to one space and drops
// them at the end of a line; line breaks stay where they are.
func collapseLineSpace(s string) string {
	return minLineEndSpaceRe.ReplaceAllString(minIntraSpaceRe.ReplaceAllString(s, " "), "\n")
}

// isBlank reports whether r is a space or tab, the whitespace the
// line-preserving minifiers trim at the end of a line.
func isBlank(r rune) bool { return r == ' ' || r == '\t' }
