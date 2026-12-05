package config

import (
	"fmt"
	"net/url"
	"strings"
)

// validateAssetSrc checks a mermaid_src / math_src value (#496). Empty means
// "use the built-in CDN location" and is always valid. Anything else must be a
// site-relative path ("/js/mermaid/mermaid.esm.min.mjs") or an http(s) URL, and
// must not carry characters that could leave the HTML attribute or JavaScript
// string the value is written into.
func validateAssetSrc(key, v string) error {
	if v == "" {
		return nil
	}
	if strings.ContainsAny(v, "\"'`<>\\ \t\r\n") || strings.ContainsFunc(v, isControlRune) {
		return fmt.Errorf("%s: %q contains a quote, bracket, backslash, whitespace or control character", key, v)
	}
	if strings.HasPrefix(v, "/") {
		if strings.HasPrefix(v, "//") {
			return fmt.Errorf("%s: %q is protocol-relative; use a path starting with a single / or an http(s) URL", key, v)
		}
		return nil
	}
	u, err := url.Parse(v)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("%s: %q must be a site-relative path starting with / or an http(s) URL", key, v)
	}
	return nil
}

// isControlRune reports ASCII control characters.
func isControlRune(r rune) bool { return r < 0x20 || r == 0x7f }

// validateAssetSources validates both keys; the first problem wins (#496).
func (c *Config) validateAssetSources() error {
	if err := validateAssetSrc("mermaid_src", c.MermaidSrc); err != nil {
		return err
	}
	return validateAssetSrc("math_src", c.MathSrc)
}
