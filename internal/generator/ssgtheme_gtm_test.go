package generator

import (
	"strings"
	"testing"
)

// gtmHead builds the docs-nav fixture with the given theme variables and
// returns the HTML of one page.
func gtmHead(t *testing.T, vars map[string]interface{}) string {
	t.Helper()
	return buildDocsNavSite(t, vars)["install"]
}

const gtmGatedLoader = `<script type="text/plain" data-consent-category="analytics">`

// gtmDefaultMarker identifies the Consent Mode v2 default call.
const gtmDefaultMarker = `gtag('consent', 'default'`

// gtmBanner is a minimal cookie_consent value.
func gtmBanner() map[string]interface{} {
	return map[string]interface{}{"mode": "opt-in"}
}

// TestSSGThemeGTMConsentModeBasic: unset, "basic" and unknown values all keep
// the gated loader and emit no consent default of their own.
func TestSSGThemeGTMConsentModeBasic(t *testing.T) {
	unset := gtmHead(t, map[string]interface{}{"gtm_id": "GTM-TEST123", "cookie_consent": gtmBanner()})
	if !strings.Contains(unset, gtmGatedLoader) || strings.Contains(unset, gtmDefaultMarker) {
		t.Fatalf("unset must stay gated without a default:\n%s", unset)
	}
	for _, mode := range []string{"basic", "bogus", ""} {
		got := gtmHead(t, map[string]interface{}{"gtm_id": "GTM-TEST123", "cookie_consent": gtmBanner(), "gtm_consent_mode": mode})
		if got != unset {
			t.Errorf("gtm_consent_mode %q must render exactly like unset", mode)
		}
	}
}

// TestSSGThemeGTMConsentModeAdvanced: the default-deny script precedes a real,
// ungated loader, and there is no noscript iframe.
func TestSSGThemeGTMConsentModeAdvanced(t *testing.T) {
	got := gtmHead(t, map[string]interface{}{
		"gtm_id": "GTM-TEST123", "gtm_consent_mode": "advanced", "cookie_consent": gtmBanner(),
	})
	def := strings.Index(got, gtmDefaultMarker)
	loader := strings.Index(got, "googletagmanager.com/gtm.js")
	if def < 0 || loader < 0 || def > loader {
		t.Fatalf("default-deny must precede the loader (default=%d loader=%d)", def, loader)
	}
	for _, want := range []string{"wait_for_update: 500", "ad_storage: 'denied'", "ad_user_data: 'denied'",
		"ad_personalization: 'denied'", "analytics_storage: 'denied'", "'GTM-TEST123'"} {
		if !strings.Contains(got, want) {
			t.Errorf("advanced output lacks %s", want)
		}
	}
	if strings.Contains(got, gtmGatedLoader) {
		t.Error("advanced loader must not be text/plain gated")
	}
	if strings.Contains(got, "ns.html") || strings.Contains(got, "<noscript><iframe") {
		t.Error("no noscript iframe expected")
	}
}

// TestSSGThemeGTMConsentModeAdvancedWithoutBanner: no banner, so the loader
// runs directly exactly as before and no default is added.
func TestSSGThemeGTMConsentModeAdvancedWithoutBanner(t *testing.T) {
	plain := gtmHead(t, map[string]interface{}{"gtm_id": "GTM-TEST123"})
	adv := gtmHead(t, map[string]interface{}{"gtm_id": "GTM-TEST123", "gtm_consent_mode": "advanced"})
	if adv != plain {
		t.Error("advanced without cookie_consent must equal the default output")
	}
	if strings.Contains(adv, gtmDefaultMarker) || strings.Contains(adv, gtmGatedLoader) {
		t.Error("advanced without banner must not add a default or gate the loader")
	}
}

// TestSSGThemeGTMConsentModeAdvancedWithGtag: the gtag block already sets the
// default, so the advanced block does not repeat it.
func TestSSGThemeGTMConsentModeAdvancedWithGtag(t *testing.T) {
	got := gtmHead(t, map[string]interface{}{
		"gtm_id": "GTM-TEST123", "gtag": "G-TEST12345", "gtm_consent_mode": "advanced", "cookie_consent": gtmBanner(),
	})
	if n := strings.Count(got, gtmDefaultMarker); n != 1 {
		t.Errorf("consent default emitted %d times, want 1", n)
	}
	if strings.Contains(got, gtmGatedLoader) || !strings.Contains(got, "googletagmanager.com/gtm.js") {
		t.Error("loader must be real and present")
	}
}
