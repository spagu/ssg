package generator

import (
	stdhtml "html"
	"strings"
)

// Where the injected mermaid and KaTeX runtimes come from when the site names
// no location of its own (#496).
const (
	mermaidCDNURL = "https://cdn.jsdelivr.net/npm/mermaid@" + mermaidVersion + "/dist/mermaid.esm.min.mjs"
	katexCDNBase  = "https://cdn.jsdelivr.net/npm/katex@" + katexVersion + "/dist/"
)

// mermaidModuleURL returns the address the mermaid module is imported from:
// the configured mermaid_src, or the pinned CDN release when it is empty (#496).
func mermaidModuleURL(src string) string {
	if src == "" {
		return mermaidCDNURL
	}
	return src
}

// katexBaseURL returns the KaTeX dist/ directory, always with a trailing slash:
// the configured math_src, or the pinned CDN release when it is empty (#496).
func katexBaseURL(src string) string {
	if src == "" {
		return katexCDNBase
	}
	if strings.HasSuffix(src, "/") {
		return src
	}
	return src + "/"
}

// attrValue escapes s for a double-quoted HTML attribute (#496).
func attrValue(s string) string { return stdhtml.EscapeString(s) }

// alreadyMermaid reports whether a page already imports mermaid, from the
// pinned CDN or from the configured mermaid_src (#496).
func alreadyMermaid(page, src string) bool {
	return strings.Contains(page, "mermaid@") || (src != "" && strings.Contains(page, src))
}
