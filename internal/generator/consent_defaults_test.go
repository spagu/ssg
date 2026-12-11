package generator

import (
	"reflect"
	"strings"
	"testing"
)

// bare builds variables holding only googleConsentMode, so no banner is implied.
func bare(settings map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{"cookie_consent": map[string]interface{}{"googleConsentMode": settings}}
}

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
		got := g.consentDefaults(gcm(map[string]interface{}{"waitForUpdate": c.in}))
		if got.Wait != c.want {
			t.Errorf("wait %v -> %d, want %d", c.in, got.Wait, c.want)
		}
	}
	// Explicit value without a banner is honoured.
	if got := g.consentDefaults(bare(map[string]interface{}{"waitForUpdate": 800})); got.Wait != 800 {
		t.Errorf("explicit wait without banner = %d", got.Wait)
	}
	// nil value is treated as unset.
	if got := g.consentDefaults(bare(map[string]interface{}{"waitForUpdate": nil})); got.Wait != 500 {
		t.Errorf("nil wait = %d, want the banner default", got.Wait)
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
		got := g.consentDefaults(bare(map[string]interface{}{"regions": in}))
		if !reflect.DeepEqual(got.Regions, want) {
			t.Errorf("%s: %v", name, got.Regions)
		}
	}
	bad := g.consentDefaults(bare(map[string]interface{}{"regions": []interface{}{"ES", "'});alert(1);//", "</script>", "USA", "E", 5}}))
	if !reflect.DeepEqual(bad.Regions, []string{"ES"}) {
		t.Errorf("invalid codes kept: %v", bad.Regions)
	}
	if got := g.consentDefaults(bare(map[string]interface{}{"regions": 42})); got.Regions != nil {
		t.Errorf("non-list kept: %v", got.Regions)
	}
	for in, want := range map[interface{}]string{"granted": "granted", " GRANTED ": "granted", "denied": "denied", "bogus": "denied", nil: "denied"} {
		got := g.consentDefaults(bare(map[string]interface{}{"defaultOutsideRegions": in}))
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
		got := g.consentDefaults(bare(map[string]interface{}{"urlPassthrough": c.in, "adsDataRedaction": c.in}))
		if got.URLPassthrough != c.want || got.AdsDataRedaction != c.want {
			t.Errorf("flag %v -> %+v", c.in, got)
		}
	}
}

// Warnings are printed unless the build is quiet.
func TestConsentDefaultsWarns(t *testing.T) {
	g := &Generator{config: Config{}}
	g.consentDefaults(bare(map[string]interface{}{
		"waitForUpdate": -5, "regions": []interface{}{"nope"}, "defaultOutsideRegions": "maybe",
	}))
	g.consentDefaults(bare(map[string]interface{}{"regions": 1}))
}

func TestConsentSnippetRendering(t *testing.T) {
	vars := gcm(map[string]interface{}{
		"regions": []interface{}{"ES", "US-AK"}, "defaultOutsideRegions": "granted",
		"urlPassthrough": true, "adsDataRedaction": true, "waitForUpdate": 800,
	})
	vars["gtag"] = "G-TEST12345"
	got := gtmHead(t, vars)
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
	vars := gcm(map[string]interface{}{
		"regions":               []interface{}{evil, "ES", "</script><script>alert(2)</script>"},
		"defaultOutsideRegions": "granted');alert(3);//",
	})
	vars["gtm_id"], vars["gtm_consent_mode"] = "GTM-TEST123", "advanced"
	got := gtmHead(t, vars)
	// The banner's own config blob is inert JSON (toJSON escapes <, > and &);
	// the executable scripts must not carry the value.
	if i := strings.Index(got, `id="ssg-consent-config"`); i >= 0 {
		end := strings.Index(got[i:], "</script>")
		got = got[:i] + got[i+end:]
	}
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

func TestConsentModeObject(t *testing.T) {
	g := &Generator{config: Config{Quiet: true}}
	got := g.consentDefaults(gcm(map[string]interface{}{
		"waitForUpdate": 900, "regions": []interface{}{"es"}, "defaultOutsideRegions": "granted",
		"urlPassthrough": true, "adsDataRedaction": true,
	}))
	want := ConsentDefaults{Wait: 900, Regions: []string{"ES"}, Elsewhere: "granted", URLPassthrough: true, AdsDataRedaction: true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("object: %+v", got)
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
