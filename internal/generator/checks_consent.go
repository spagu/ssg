package generator

// check_consent — third-party loads that no consent gate holds back.
//
// A cookie banner only controls what the page hands it: a script written as
// `<script type="text/plain" data-consent-category="analytics" …>` waits for the
// visitor, a plain `<script src="https://other-host/…">` does not. Nothing else
// tells an author which tags slipped through, so this reads the built HTML and
// lists every element that loads from another origin without
// `data-consent-category`. It inspects markup only: it cannot see what a loaded
// script does at run time or which cookies end up set.

import (
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

// consentAttr is the attribute the cookie-consent worker reads.
const consentAttr = "data-consent-category"

// inlineLoaderHosts are the vendor hostnames an inline script is recognised by.
// They are the two the bundled theme and `analytics_ids` emit; there is no wider
// vendor table to reuse.
var inlineLoaderHosts = []string{"googletagmanager.com", "google-analytics.com"}

// checkConsentIfRequested reports ungated third-party scripts, iframes and
// tracking pixels in the built HTML.
func (g *Generator) checkConsentIfRequested() error {
	mode := g.resolveMode(g.config.CheckConsent)
	if mode == "" {
		return nil
	}
	g.log("🍪 Checking consent gates...")

	site := siteHost(g.config.Domain)
	var findings []finding
	err := g.walkOutputHTML(func(rel string, doc *html.Node) {
		seen := map[string]bool{}
		add := func(tag, host string) {
			if seen[tag+" "+host] || hostAllowed(host, g.config.CheckConsentAllow) {
				return
			}
			seen[tag+" "+host] = true
			findings = append(findings, finding{rel, tag + " " + host + " — not gated by " + consentAttr})
		}
		for _, tag := range []string{"script", "iframe", "img"} {
			forEachElement(doc, tag, func(n *html.Node) {
				if _, gated := attr(n, consentAttr); gated {
					return
				}
				for _, host := range ungatedHosts(n, site) {
					add(tag, host)
				}
			})
		}
	})
	if err != nil {
		return err
	}
	sortFindings(findings)
	return g.report(findings, mode, "consent", "every third-party script and iframe is consent-gated",
		"%d third-party element(s) not gated by data-consent-category")
}

// ungatedHosts returns the foreign hosts an element loads from when it is a
// rule's target: an executable script, an iframe, or a 1x1 image.
func ungatedHosts(n *html.Node, site string) []string {
	src, hasSrc := attr(n, "src")
	switch n.Data {
	case "script":
		if !executableScript(n) {
			return nil
		}
		if !hasSrc {
			return inlineVendors(n)
		}
	case "img":
		w, _ := attr(n, "width")
		h, _ := attr(n, "height")
		if strings.TrimSpace(w) != "1" || strings.TrimSpace(h) != "1" {
			return nil
		}
	}
	if host := foreignHost(src, site); host != "" {
		return []string{host}
	}
	return nil
}

// executableScript reports whether the browser would run the script: no type,
// `module`, or a JavaScript MIME type. Data blocks and `text/plain` do not run.
func executableScript(n *html.Node) bool {
	t, _ := attr(n, "type")
	t = strings.ToLower(strings.TrimSpace(t))
	return t == "" || t == "module" || strings.Contains(t, "javascript") || strings.Contains(t, "ecmascript")
}

// inlineVendors returns the loader hostnames an inline script's text names.
func inlineVendors(n *html.Node) []string {
	if n.FirstChild == nil {
		return nil
	}
	text := strings.ToLower(n.FirstChild.Data)
	var out []string
	for _, host := range inlineLoaderHosts {
		if strings.Contains(text, host) {
			out = append(out, host)
		}
	}
	return out
}

// foreignHost returns the lower-case host of an absolute or protocol-relative
// URL when it differs from the site's own, and "" for anything else.
func foreignHost(raw, site string) string {
	raw = strings.TrimSpace(raw)
	if !strings.HasPrefix(raw, "//") && !strings.HasPrefix(strings.ToLower(raw), "http") {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "" && u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	if host == site {
		return ""
	}
	return host
}

// siteHost reduces the configured domain, which may carry a scheme, port or
// path, to a lower-case host name.
func siteHost(domain string) string {
	domain = strings.TrimSpace(domain)
	if !strings.Contains(domain, "//") {
		domain = "//" + domain
	}
	u, err := url.Parse(domain)
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Hostname())
}

// hostAllowed reports whether a host is on check_consent_allow: an exact name,
// or `*.example.com` for any subdomain (not the bare domain).
func hostAllowed(host string, allow []string) bool {
	for _, a := range allow {
		a = strings.ToLower(strings.TrimSpace(a))
		if a == host || (strings.HasPrefix(a, "*.") && strings.HasSuffix(host, a[1:])) {
			return true
		}
	}
	return false
}
