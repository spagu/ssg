package generator

import (
	"encoding/json"
	"fmt"
	"html/template"
	"regexp"
	"strconv"
	"strings"
)

// Consent Mode default snippet (Google's "advanced" gtag.js guide), as a
// built-in template function usable by any theme: {{ consentModeDefault }}.
//
// The settings live in variables.cookie_consent.googleConsentMode, next to the
// banner they belong to:
//
//	cookie_consent:
//	  googleConsentMode:
//	    waitForUpdate: 500          # ms, 0..10000; default 500 with a banner
//	    regions: [ES, US-AK]        # ISO 3166-1/2; denied default scoped to them
//	    defaultOutsideRegions: denied   # or granted; the default after a regional one
//	    urlPassthrough: true
//	    adsDataRedaction: true
//
// The ssgtheme's older top-level variables (consent_wait_for_update,
// consent_regions, consent_default_elsewhere, url_passthrough,
// ads_data_redaction) are read as aliases, only for a key the object leaves
// out. Every value is validated here and written as a JSON/number literal, so
// nothing a site writes reaches the page's JavaScript unchecked.

// defaultConsentWaitMs is the wait_for_update used when a banner is
// configured and no wait is set.
const defaultConsentWaitMs = 500

// maxConsentWaitMs bounds the override; a wait of minutes would hold tags
// back for the whole visit, which is never what the setting is for.
const maxConsentWaitMs = 10000

// consentRegionRe matches an ISO 3166-1 alpha-2 country code optionally
// followed by an ISO 3166-2 subdivision ("ES", "US-AK", "GB-ENG").
var consentRegionRe = regexp.MustCompile(`^[A-Z]{2}(-[A-Z0-9]{1,3})?$`)

// ConsentDefaults holds the validated settings.
type ConsentDefaults struct {
	// Wait is wait_for_update in milliseconds; 0 omits it.
	Wait int
	// Regions scopes a denied default to these ISO 3166-2 codes; empty means
	// one global default.
	Regions []string
	// Elsewhere is the state of the global default that follows a regional
	// one: "denied" or "granted". Only meaningful when Regions is set.
	Elsewhere string
	// URLPassthrough and AdsDataRedaction emit the matching gtag('set') calls.
	URLPassthrough   bool
	AdsDataRedaction bool
}

// consentSettings reads one setting: the googleConsentMode key, else the
// alias variable.
func consentSettings(vars map[string]interface{}, key, alias string) (interface{}, bool) {
	cc, _ := asStringMap(vars["cookie_consent"])
	if gcm, ok := asStringMap(cc["googleConsentMode"]); ok {
		if v, has := gcm[key]; has && v != nil {
			return v, true
		}
	}
	if v, has := vars[alias]; has && v != nil {
		return v, true
	}
	return nil, false
}

// asStringMap converts the map shapes a YAML/JSON decoder produces.
func asStringMap(v interface{}) (map[string]interface{}, bool) {
	switch m := v.(type) {
	case map[string]interface{}:
		return m, true
	case map[interface{}]interface{}:
		out := make(map[string]interface{}, len(m))
		for k, val := range m {
			out[fmt.Sprint(k)] = val
		}
		return out, true
	}
	return nil, false
}

// consentDefaults validates the settings. Invalid values warn and fall back
// to the unchanged behaviour; a region code that is not ISO-shaped is dropped.
func (g *Generator) consentDefaults(vars map[string]interface{}) ConsentDefaults {
	cd := ConsentDefaults{Elsewhere: "denied"}
	if vars == nil {
		return cd
	}
	if consentFlag(vars["cookie_consent"]) {
		cd.Wait = defaultConsentWaitMs
	}
	if raw, ok := consentSettings(vars, "waitForUpdate", "consent_wait_for_update"); ok {
		if ms, valid := parseConsentWait(raw); valid {
			cd.Wait = ms
		} else {
			g.log(fmt.Sprintf("   ⚠️  Warning: googleConsentMode.waitForUpdate %v must be a whole number of milliseconds from 0 to %d — ignored", raw, maxConsentWaitMs))
		}
	}
	if raw, ok := consentSettings(vars, "regions", "consent_regions"); ok {
		cd.Regions = g.parseConsentRegions(raw)
	}
	if raw, ok := consentSettings(vars, "defaultOutsideRegions", "consent_default_elsewhere"); ok {
		switch v := strings.ToLower(strings.TrimSpace(fmt.Sprint(raw))); v {
		case "granted":
			cd.Elsewhere = "granted"
		case "denied":
		default:
			g.log(fmt.Sprintf("   ⚠️  Warning: googleConsentMode.defaultOutsideRegions %q must be denied or granted — using denied", v))
		}
	}
	if raw, ok := consentSettings(vars, "urlPassthrough", "url_passthrough"); ok {
		cd.URLPassthrough = consentFlag(raw)
	}
	if raw, ok := consentSettings(vars, "adsDataRedaction", "ads_data_redaction"); ok {
		cd.AdsDataRedaction = consentFlag(raw)
	}
	return cd
}

// render writes the <script> element. Everything interpolated is a validated
// int, a fixed keyword or a JSON-encoded list of ISO-shaped codes.
func (c ConsentDefaults) render() template.HTML {
	var b strings.Builder
	b.WriteString("<script>\nwindow.dataLayer = window.dataLayer || [];\nfunction gtag() { dataLayer.push(arguments); }\n")
	call := func(state string, regions []string) {
		b.WriteString("gtag('consent', 'default', {\n")
		for _, k := range []string{"ad_storage", "ad_user_data", "ad_personalization", "analytics_storage"} {
			b.WriteString("  " + k + ": '" + state + "',\n")
		}
		if c.Wait > 0 {
			b.WriteString("  wait_for_update: " + strconv.Itoa(c.Wait) + ",\n")
		}
		if len(regions) > 0 {
			j, _ := json.Marshal(regions) // a []string cannot fail to marshal
			b.WriteString("  region: " + string(j) + ",\n")
		}
		b.WriteString("});\n")
	}
	if len(c.Regions) > 0 {
		call("denied", c.Regions)
	}
	state := "denied"
	if len(c.Regions) > 0 && c.Elsewhere == "granted" {
		state = "granted"
	}
	call(state, nil)
	if c.URLPassthrough {
		b.WriteString("gtag('set', 'url_passthrough', true);\n")
	}
	if c.AdsDataRedaction {
		b.WriteString("gtag('set', 'ads_data_redaction', true);\n")
	}
	b.WriteString("</script>")
	return template.HTML(b.String()) // #nosec G203 -- only validated ints, fixed keywords and a JSON list of ISO-shaped codes
}

// tmplConsentModeDefault is {{ consentModeDefault }}: the complete default
// <script>, to be placed before the Google tag or Tag Manager loader.
func (g *Generator) tmplConsentModeDefault() template.HTML {
	return g.consentDefaults(g.config.Variables).render()
}

// consentFlag reads a YAML bool, or the strings "true"/"1"/"yes".
func consentFlag(v interface{}) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		switch strings.ToLower(strings.TrimSpace(x)) {
		case "true", "1", "yes", "on":
			return true
		}
		return false
	case map[string]interface{}:
		return len(x) > 0
	case []interface{}:
		return len(x) > 0
	}
	return true
}

// parseConsentWait accepts an int, a float with no fraction, or a numeric
// string, within 0..maxConsentWaitMs.
func parseConsentWait(raw interface{}) (int, bool) {
	var n int
	switch x := raw.(type) {
	case int:
		n = x
	case int64:
		n = int(x)
	case float64:
		if x != float64(int(x)) {
			return 0, false
		}
		n = int(x)
	case string:
		parsed, err := strconv.Atoi(strings.TrimSpace(x))
		if err != nil {
			return 0, false
		}
		n = parsed
	default:
		return 0, false
	}
	if n < 0 || n > maxConsentWaitMs {
		return 0, false
	}
	return n, true
}

// parseConsentRegions normalises a list (or comma-separated string) of region
// codes: trimmed, upper-cased, de-duplicated, order kept. Anything that is not
// ISO 3166-1/2 shaped is dropped with a warning, so no raw value is rendered.
func (g *Generator) parseConsentRegions(raw interface{}) []string {
	var items []string
	switch x := raw.(type) {
	case string:
		items = strings.Split(x, ",")
	case []string:
		items = x
	case []interface{}:
		for _, it := range x {
			items = append(items, fmt.Sprint(it))
		}
	default:
		g.log("   ⚠️  Warning: variables.consent_regions must be a list of ISO 3166-2 codes — ignored")
		return nil
	}
	seen := map[string]bool{}
	var out []string
	for _, it := range items {
		code := strings.ToUpper(strings.TrimSpace(it))
		if code == "" {
			continue
		}
		if !consentRegionRe.MatchString(code) {
			g.log(fmt.Sprintf("   ⚠️  Warning: variables.consent_regions: %q is not an ISO 3166-2 code — ignored", it))
			continue
		}
		if !seen[code] {
			seen[code] = true
			out = append(out, code)
		}
	}
	return out
}
