package generator

import (
	"path/filepath"
	"strings"
	"testing"
)

// consentRun runs check_consent in the given mode over one page and returns
// what it printed and whether the build would fail.
func consentRun(t *testing.T, mode string, allow []string, page string) (string, error) {
	t.Helper()
	g := newTestGen(t, "")
	g.config.CheckConsent = mode
	g.config.CheckConsentAllow = allow
	writeOut(t, g, "p/index.html", "<html><head>"+page+"</head><body></body></html>")
	return capture(t, g.checkConsentIfRequested)
}

// TestCheckConsentReportsUngated pins every rule that reports.
func TestCheckConsentReportsUngated(t *testing.T) {
	cases := map[string]struct{ page, want string }{
		"https script":    {`<script src="https://cdn.example.net/a.js"></script>`, "p/index.html → script cdn.example.net — not gated by data-consent-category"},
		"protocol script": {`<script src="//cdn.example.net/a.js"></script>`, "script cdn.example.net"},
		"module script":   {`<script type="module" src="https://cdn.example.net/a.mjs"></script>`, "script cdn.example.net"},
		"js type":         {`<script type="text/javascript" src="http://cdn.example.net:8080/a.js"></script>`, "script cdn.example.net"},
		"iframe":          {`<iframe src="https://embed.example.org/v"></iframe>`, "iframe embed.example.org"},
		"pixel":           {`<img src="https://px.example.net/t.gif" width="1" height="1">`, "img px.example.net"},
		"inline gtm":      {`<script>var u='https://www.googletagmanager.com/gtm.js'</script>`, "script googletagmanager.com"},
		"inline ga":       {`<script>load('//www.google-analytics.com/analytics.js')</script>`, "script google-analytics.com"},
		"uppercase host":  {`<script src="https://CDN.Example.NET/a.js"></script>`, "script cdn.example.net"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			out, err := consentRun(t, "warn", nil, tc.page)
			if err != nil || !strings.Contains(out, tc.want) {
				t.Errorf("want %q, err %v:\n%s", tc.want, err, out)
			}
		})
	}
}

// TestCheckConsentSkips pins everything that must stay quiet.
func TestCheckConsentSkips(t *testing.T) {
	cases := map[string]string{
		"gated script":    `<script src="https://cdn.example.net/a.js" data-consent-category="analytics"></script>`,
		"gated text":      `<script type="text/plain" data-consent-category="analytics" src="https://cdn.example.net/a.js"></script>`,
		"gated iframe":    `<iframe src="https://embed.example.org/v" data-consent-category="marketing"></iframe>`,
		"gated pixel":     `<img src="https://px.example.net/t.gif" width="1" height="1" data-consent-category="marketing">`,
		"gated inline":    `<script type="text/plain" data-consent-category="analytics">load('googletagmanager.com')</script>`,
		"same origin":     `<script src="https://example.com/a.js"></script><script src="//EXAMPLE.com:443/b.js"></script>`,
		"relative":        `<script src="/a.js"></script><script src="a.js"></script><iframe src="/embed"></iframe>`,
		"no src":          `<iframe></iframe><iframe src=""></iframe>`,
		"json":            `<script type="application/json" src="https://cdn.example.net/a.json"></script>`,
		"ld json":         `<script type="application/ld+json">{"url":"https://www.googletagmanager.com"}</script>`,
		"importmap":       `<script type="importmap">{"imports":{"a":"https://cdn.example.net/a.js"}}</script>`,
		"speculation":     `<script type="speculationrules">{"prefetch":[{"urls":["https://cdn.example.net/"]}]}</script>`,
		"consent default": `<script>window.dataLayer=window.dataLayer||[];gtag('consent','default',{analytics_storage:'denied'});</script>`,
		"empty inline":    `<script></script>`,
		"image":           `<img src="https://img.example.net/a.png" width="640" height="480"><img src="https://img.example.net/b.png" width="1">`,
		"relative pixel":  `<img src="/t.gif" width="1" height="1">`,
		"not a url":       `<script src="http://[bad"></script>`,
		"other scheme":    `<iframe src="javascript:void(0)"></iframe><iframe src="httpx://a.example.net/"></iframe>`,
	}
	for name, page := range cases {
		t.Run(name, func(t *testing.T) {
			out, err := consentRun(t, "strict", nil, page)
			if err != nil || strings.Contains(out, "not gated") {
				t.Errorf("must be quiet, err %v:\n%s", err, out)
			}
		})
	}
}

// TestCheckConsentAllowList: exact names and the *.suffix form are skipped, and
// a name outside the list is still reported.
func TestCheckConsentAllowList(t *testing.T) {
	page := `<script src="https://cdn.example.net/a.js"></script>` +
		`<script src="https://static.example.org/a.js"></script>` +
		`<iframe src="https://other.example.org/v"></iframe>` +
		`<script>x('googletagmanager.com')</script>`
	out, err := consentRun(t, "warn", []string{" CDN.example.net ", "*.example.org", ""}, page)
	if err != nil || strings.Contains(out, "cdn.example.net") || strings.Contains(out, "example.org") {
		t.Errorf("allowed hosts reported, err %v:\n%s", err, out)
	}
	if !strings.Contains(out, "googletagmanager.com") {
		t.Errorf("the vendor outside the list must still be reported:\n%s", out)
	}
	out, _ = consentRun(t, "warn", []string{"googletagmanager.com"}, page)
	if strings.Contains(out, "googletagmanager.com — not gated") {
		t.Errorf("an allowed inline vendor must be quiet:\n%s", out)
	}
	// The suffix form never matches the bare domain or a lookalike.
	out, _ = consentRun(t, "warn", []string{"*.example.org"}, `<script src="https://example.org/a.js"></script><script src="https://badexample.org/a.js"></script>`)
	if !strings.Contains(out, "script example.org") || !strings.Contains(out, "script badexample.org") {
		t.Errorf("*.example.org must match subdomains only:\n%s", out)
	}
}

// TestCheckConsentDedupe: the same tag and host twice on a page is one finding,
// while another page, tag or host is its own.
func TestCheckConsentDedupe(t *testing.T) {
	g := newTestGen(t, "")
	g.config.CheckConsent = "warn"
	same := `<script src="https://cdn.example.net/a.js"></script><script src="https://cdn.example.net/b.js"></script>` +
		`<iframe src="https://cdn.example.net/f"></iframe>`
	writeOut(t, g, "a.html", same)
	writeOut(t, g, "b.html", same)
	out, err := capture(t, g.checkConsentIfRequested)
	if err != nil || strings.Count(out, "script cdn.example.net") != 2 || strings.Count(out, "iframe cdn.example.net") != 2 {
		t.Errorf("want 2 script and 2 iframe findings, err %v:\n%s", err, out)
	}
}

// TestCheckConsentModes: off prints nothing, warn never fails, strict fails
// with the count, --strict implies strict, and a clean site says so.
func TestCheckConsentModes(t *testing.T) {
	page := `<script src="https://cdn.example.net/a.js"></script>`
	if out, err := consentRun(t, "", nil, page); err != nil || out != "" {
		t.Errorf("off must be silent, err %v:\n%s", err, out)
	}
	if out, err := consentRun(t, "warn", nil, page); err != nil || !strings.Contains(out, "not gated") {
		t.Errorf("warn must report without failing, err %v:\n%s", err, out)
	}
	if _, err := consentRun(t, "strict", nil, page); err == nil || !strings.Contains(err.Error(), "1 ") {
		t.Errorf("strict must fail with a count, got %v", err)
	}
	g := newTestGen(t, "")
	g.config.Strict = true
	writeOut(t, g, "i.html", page)
	if _, err := capture(t, g.checkConsentIfRequested); err == nil {
		t.Error("--strict must imply strict")
	}
	out, err := consentRun(t, "warn", nil, `<script src="/a.js"></script>`)
	if err != nil || !strings.Contains(out, "every third-party") {
		t.Errorf("a clean site says so, err %v:\n%s", err, out)
	}
}

// TestCheckConsentMissingOutput: a missing output tree is an error, like the
// sibling checks.
func TestCheckConsentMissingOutput(t *testing.T) {
	g := newTestGen(t, "")
	g.config.CheckConsent = "warn"
	g.config.OutputDir += "/missing"
	if _, err := capture(t, g.checkConsentIfRequested); err == nil {
		t.Error("a missing output directory must fail")
	}
}

// TestSiteHost: the domain may carry a scheme, port or path.
func TestSiteHost(t *testing.T) {
	for in, want := range map[string]string{
		"example.com": "example.com", "https://Example.com/blog": "example.com",
		"example.com:8080": "example.com", "": "", "http://[bad": "",
	} {
		if got := siteHost(in); got != want {
			t.Errorf("siteHost(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestCheckConsentStrictFailsTheBuild: in strict mode an ungated script stops
// Generate itself, not only the check run on its own.
func TestCheckConsentStrictFailsTheBuild(t *testing.T) {
	tmp := t.TempDir()
	mustWrite(t, filepath.Join(tmp, "content", "site", "metadata.json"), `{}`)
	mustWrite(t, filepath.Join(tmp, "content", "site", "pages", "tracked.md"),
		"---\ntitle: Tracked\nslug: tracked\nstatus: publish\ntype: page\n---\n\nBody.\n")
	tmplDir := filepath.Join(tmp, "templates", "simple")
	writeSimpleTemplates(t, tmplDir)
	mustWrite(t, filepath.Join(tmplDir, "page.html"),
		`{{define "page.html"}}<html><head><script src="https://cdn.example.net/a.js"></script></head><body></body></html>{{end}}`)
	gen, err := New(Config{Source: "site", Template: "simple", Domain: "example.com",
		ContentDir: filepath.Join(tmp, "content"), TemplatesDir: filepath.Join(tmp, "templates"),
		OutputDir: filepath.Join(tmp, "output"), Quiet: true, CheckConsent: "strict"})
	if err != nil {
		t.Fatal(err)
	}
	if err := gen.Generate(); err == nil {
		t.Error("an ungated script passed a strict consent check")
	}
}
