package generator

import (
	"reflect"
	"strings"
	"testing"
)

func TestConsentDefaultsBasics(t *testing.T) {
	g := &Generator{config: Config{Quiet: true}}
	if got := g.consentDefaults(nil); got.Wait != 0 || got.Elsewhere != "denied" || got.Regions != nil {
		t.Errorf("nil vars: %+v", got)
	}
	if got := g.consentDefaults(map[string]interface{}{}); got.Wait != 0 {
		t.Errorf("no banner must not wait: %+v", got)
	}
	got := g.consentDefaults(map[string]interface{}{"cookie_consent": map[string]interface{}{"mode": "opt-in"}})
	if got.Wait != 500 {
		t.Errorf("banner default wait = %d", got.Wait)
	}
}

func TestConsentDefaultsWait(t *testing.T) {
	g := &Generator{config: Config{Quiet: true}}
	cases := []struct {
		in   interface{}
		want int
	}{
		{1200, 1200}, {int64(300), 300}, {float64(250), 250}, {" 700 ", 700}, {0, 0},
		{-1, 500}, {10001, 500}, {1.5, 500}, {"abc", 500}, {true, 500},
	}
	for _, c := range cases {
		got := g.consentDefaults(map[string]interface{}{
			"cookie_consent": true, "consent_wait_for_update": c.in,
		})
		if got.Wait != c.want {
			t.Errorf("wait %v -> %d, want %d", c.in, got.Wait, c.want)
		}
	}
	// Explicit value without a banner is honoured.
	if got := g.consentDefaults(map[string]interface{}{"consent_wait_for_update": 800}); got.Wait != 800 {
		t.Errorf("explicit wait without banner = %d", got.Wait)
	}
	// nil value is treated as unset.
	if got := g.consentDefaults(map[string]interface{}{"consent_wait_for_update": nil}); got.Wait != 0 {
		t.Errorf("nil wait = %d", got.Wait)
	}
}

func TestConsentDefaultsRegionsAndFlags(t *testing.T) {
	g := &Generator{config: Config{Quiet: true}}
	want := []string{"ES", "US-AK", "GB-ENG"}
	for name, in := range map[string]interface{}{
		"list":    []interface{}{"es", " US-AK ", "gb-eng", "ES", ""},
		"strings": []string{"ES", "US-AK", "GB-ENG"},
		"csv":     "ES, us-ak ,GB-ENG",
	} {
		got := g.consentDefaults(map[string]interface{}{"consent_regions": in})
		if !reflect.DeepEqual(got.Regions, want) {
			t.Errorf("%s: %v", name, got.Regions)
		}
	}
	bad := g.consentDefaults(map[string]interface{}{"consent_regions": []interface{}{"ES", "'});alert(1);//", "</script>", "USA", "E", 5}})
	if !reflect.DeepEqual(bad.Regions, []string{"ES"}) {
		t.Errorf("invalid codes kept: %v", bad.Regions)
	}
	if got := g.consentDefaults(map[string]interface{}{"consent_regions": 42}); got.Regions != nil {
		t.Errorf("non-list kept: %v", got.Regions)
	}
	for in, want := range map[interface{}]string{"granted": "granted", " GRANTED ": "granted", "denied": "denied", "bogus": "denied", nil: "denied"} {
		got := g.consentDefaults(map[string]interface{}{"consent_default_elsewhere": in})
		if got.Elsewhere != want {
			t.Errorf("elsewhere %v -> %s", in, got.Elsewhere)
		}
	}
	flags := []struct {
		in   interface{}
		want bool
	}{
		{true, true}, {false, false}, {nil, false}, {"yes", true}, {"no", false}, {"true", true},
		{map[string]interface{}{"a": 1}, true}, {map[string]interface{}{}, false},
		{[]interface{}{1}, true}, {[]interface{}{}, false}, {3, true},
	}
	for _, c := range flags {
		got := g.consentDefaults(map[string]interface{}{"url_passthrough": c.in, "ads_data_redaction": c.in})
		if got.URLPassthrough != c.want || got.AdsDataRedaction != c.want {
			t.Errorf("flag %v -> %+v", c.in, got)
		}
	}
}

// Warnings are printed unless the build is quiet.
func TestConsentDefaultsWarns(t *testing.T) {
	g := &Generator{config: Config{}}
	g.consentDefaults(map[string]interface{}{
		"consent_wait_for_update": -5, "consent_regions": []interface{}{"nope"}, "consent_default_elsewhere": "maybe",
	})
	g.consentDefaults(map[string]interface{}{"consent_regions": 1})
}

func TestConsentSnippetRendering(t *testing.T) {
	banner := map[string]interface{}{"mode": "opt-in"}
	got := gtmHead(t, map[string]interface{}{
		"gtag": "G-TEST12345", "cookie_consent": banner,
		"consent_regions": []interface{}{"ES", "US-AK"}, "consent_default_elsewhere": "granted",
		"url_passthrough": true, "ads_data_redaction": true, "consent_wait_for_update": 800,
	})
	for _, want := range []string{`region: ["ES","US-AK"]`, "wait_for_update: 800", "ad_storage: 'granted'",
		"gtag('set', 'url_passthrough', true)", "gtag('set', 'ads_data_redaction', true)"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q", want)
		}
	}
	if n := strings.Count(got, gtmDefaultMarker); n != 2 {
		t.Errorf("want regional + global default, got %d", n)
	}
	iDef, iSet := strings.LastIndex(got, gtmDefaultMarker), strings.Index(got, "url_passthrough")
	iJS, iCfg := strings.Index(got, "gtag('js'"), strings.Index(got, "gtag('config'")
	if iDef >= iSet || iSet >= iJS || iJS >= iCfg {
		t.Errorf("order must be default, set, js, config: %d %d %d %d", iDef, iSet, iJS, iCfg)
	}
	if first := strings.Index(got, "region:"); first > strings.LastIndex(got, gtmDefaultMarker) {
		t.Error("regional default must precede the global one")
	}
}

func TestConsentSnippetGtagOrderAndNoBanner(t *testing.T) {
	got := gtmHead(t, map[string]interface{}{"gtag": "G-TEST12345"})
	if strings.Index(got, gtmDefaultMarker) > strings.Index(got, "gtag('js'") {
		t.Error("default must precede gtag('js')")
	}
	if strings.Contains(got, "wait_for_update") || strings.Contains(got, "region:") ||
		strings.Contains(got, "url_passthrough") || strings.Contains(got, "ads_data_redaction") {
		t.Error("no banner and no options: plain denied default only")
	}
	withBanner := gtmHead(t, map[string]interface{}{"gtag": "G-TEST12345", "cookie_consent": map[string]interface{}{"mode": "opt-in"}})
	if !strings.Contains(withBanner, "wait_for_update: 500") {
		t.Error("banner must add wait_for_update 500")
	}
}

func TestConsentSnippetNeverRendersRawValues(t *testing.T) {
	evil := "ES'});alert(1);//"
	got := gtmHead(t, map[string]interface{}{
		"gtm_id": "GTM-TEST123", "gtm_consent_mode": "advanced", "cookie_consent": map[string]interface{}{"mode": "opt-in"},
		"consent_regions":           []interface{}{evil, "ES", "</script><script>alert(2)</script>"},
		"consent_default_elsewhere": "granted');alert(3);//",
	})
	if strings.Contains(got, "alert(") {
		t.Fatalf("raw value reached the page:\n%s", got)
	}
	if !strings.Contains(got, `region: ["ES"]`) || !strings.Contains(got, "ad_storage: 'denied'") {
		t.Error("valid region kept and unknown elsewhere falls back to denied")
	}
}

// gcm builds variables with the settings in cookie_consent.googleConsentMode.
func gcm(settings map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{"cookie_consent": map[string]interface{}{"mode": "opt-in", "googleConsentMode": settings}}
}

func TestConsentModeObjectAndAliases(t *testing.T) {
	g := &Generator{config: Config{Quiet: true}}
	got := g.consentDefaults(gcm(map[string]interface{}{
		"waitForUpdate": 900, "regions": []interface{}{"es"}, "defaultOutsideRegions": "granted",
		"urlPassthrough": true, "adsDataRedaction": true,
	}))
	want := ConsentDefaults{Wait: 900, Regions: []string{"ES"}, Elsewhere: "granted", URLPassthrough: true, AdsDataRedaction: true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("object: %+v", got)
	}
	// The object wins over an alias; an alias fills a key the object leaves out.
	vars := gcm(map[string]interface{}{"waitForUpdate": 900})
	vars["consent_wait_for_update"] = 100
	vars["url_passthrough"] = true
	got = g.consentDefaults(vars)
	if got.Wait != 900 || !got.URLPassthrough {
		t.Errorf("precedence: %+v", got)
	}
	// YAML decoders may hand back interface-keyed maps.
	legacy := map[string]interface{}{"cookie_consent": map[interface{}]interface{}{
		"googleConsentMode": map[interface{}]interface{}{"waitForUpdate": 300},
	}}
	if got := g.consentDefaults(legacy); got.Wait != 300 {
		t.Errorf("interface-keyed map: %+v", got)
	}
	if _, ok := asStringMap("nope"); ok {
		t.Error("string is not a map")
	}
}

func TestTmplConsentModeDefault(t *testing.T) {
	g := &Generator{config: Config{Quiet: true, Variables: gcm(map[string]interface{}{
		"regions": []interface{}{"ES", "US-AK"}, "urlPassthrough": true,
	})}}
	s := string(g.tmplConsentModeDefault())
	for _, want := range []string{"<script>", "</script>", `region: ["ES","US-AK"]`, "wait_for_update: 500",
		"gtag('set', 'url_passthrough', true)", "function gtag()"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in\n%s", want, s)
		}
	}
	if strings.Index(s, "region:") > strings.LastIndex(s, "gtag('consent', 'default'") {
		t.Error("regional default must come first")
	}
}

// A theme of its own gets the same output by calling the helper.
func TestConsentModeDefaultViaObjectInTheme(t *testing.T) {
	got := gtmHead(t, map[string]interface{}{
		"gtag": "G-TEST12345",
		"cookie_consent": map[string]interface{}{"googleConsentMode": map[string]interface{}{
			"regions": []interface{}{"ES"}, "adsDataRedaction": true, "waitForUpdate": 700,
		}},
	})
	for _, want := range []string{`region: ["ES"]`, "wait_for_update: 700", "ads_data_redaction"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q", want)
		}
	}
}
