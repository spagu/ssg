package generator

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spagu/ssg/internal/models"
)

// brokenSite is a generator whose page and post layouts both fail at
// execution, with two pages and one post to render (#487).
func brokenSite(t *testing.T, mode string) *Generator {
	t.Helper()
	g := newTestGen(t, `{{define "page.html"}}`+failingTmpl+`{{end}}{{define "post.html"}}`+failingTmpl+`{{end}}`)
	g.config.CheckTemplates = mode
	g.siteData.Pages = []models.Page{{Slug: "b-page"}, {Slug: "a-page"}}
	g.siteData.Posts = []models.Page{{Slug: "a-post"}}
	return g
}

// TestTemplateCheckMode: the key's values, with --strict overriding.
func TestTemplateCheckMode(t *testing.T) {
	cases := []struct {
		value  string
		strict bool
		want   string
	}{{"", false, "warn"}, {"warn", false, "warn"}, {"off", false, ""}, {"strict", false, "strict"}, {"off", true, "strict"}}
	for _, c := range cases {
		g := newTestGen(t, "")
		g.config.CheckTemplates, g.config.Strict = c.value, c.strict
		if got := g.templateCheckMode(); got != c.want {
			t.Errorf("check_templates %q strict=%v = %q, want %q", c.value, c.strict, got, c.want)
		}
	}
}

// TestRenderFailureWarnByDefault: today's behaviour is kept — warnings, no
// error, nothing written for the broken pages — and OnTemplateErrors gets the
// sorted list once (#487).
func TestRenderFailureWarnByDefault(t *testing.T) {
	g := brokenSite(t, "")
	var got []string
	g.config.OnTemplateErrors = func(m []string) { got = m }
	out := captureGeneratorStdout(t, func() {
		g.renderContent()
		if err := g.finishRender(); err != nil {
			t.Errorf("warn must not fail the build: %v", err)
		}
	})
	if !strings.Contains(out, "failed to generate page a-page") || !strings.Contains(out, "failed to generate post a-post") {
		t.Errorf("warnings missing:\n%s", out)
	}
	if len(got) != 3 || !strings.HasPrefix(got[0], "page a-page:") || !strings.HasPrefix(got[2], "post a-post:") {
		t.Errorf("OnTemplateErrors = %q", got)
	}
	if _, err := os.Stat(filepath.Join(g.config.OutputDir, "a-page.html")); err == nil {
		t.Error("a broken page must not be written")
	}
}

// TestRenderFailureOffIsSilent: no warning, no callback, no error.
func TestRenderFailureOffIsSilent(t *testing.T) {
	g := brokenSite(t, "off")
	g.config.OnTemplateErrors = func([]string) { t.Error("off must not call the callback") }
	out := captureGeneratorStdout(t, func() {
		g.renderContent()
		if err := g.finishRender(); err != nil {
			t.Errorf("off must not fail: %v", err)
		}
	})
	if strings.Contains(out, "failed to generate") {
		t.Errorf("off must stay silent:\n%s", out)
	}
}

// TestRenderFailureStrictListsEveryPage: one error names all failures.
func TestRenderFailureStrictListsEveryPage(t *testing.T) {
	g := brokenSite(t, "strict")
	g.config.OnTemplateErrors = func([]string) { t.Error("strict fails instead of calling back") }
	var err error
	captureGeneratorStdout(t, func() {
		g.renderContent()
		err = g.finishRender()
	})
	if err == nil {
		t.Fatal("strict must fail the build")
	}
	for _, want := range []string{"3 page(s)", "page a-page:", "page b-page:", "post a-post:", "check_templates: strict"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error lacks %q:\n%v", want, err)
		}
	}
}

// TestRenderFailureNoneAndNoCallback: a clean build, and a warn build whose
// caller set no callback, both finish without error; a new build forgets the
// last one's failures.
func TestRenderFailureNoneAndNoCallback(t *testing.T) {
	g := newTestGen(t, "")
	if err := g.finishRender(); err != nil {
		t.Fatal(err)
	}
	captureGeneratorStdout(t, func() { g.recordRenderFailure("page", "x", errors.New("boom")) })
	if err := g.finishRender(); err != nil {
		t.Fatalf("warn without callback: %v", err)
	}
	g.resetRenderFailures()
	if len(g.renderFailures) != 0 {
		t.Error("resetRenderFailures must clear the list")
	}
}

// TestGenerateSiteStopsOnStrictRenderFailure: generateSite returns the strict
// error before it writes anything that depends on the missing pages (#487).
func TestGenerateSiteStopsOnStrictRenderFailure(t *testing.T) {
	g := newTestGen(t, `{{define "index.html"}}ok{{end}}{{define "page.html"}}`+failingTmpl+`{{end}}`)
	g.config.CheckTemplates = "strict"
	g.siteData.Pages = []models.Page{{Slug: "a-page"}}
	var err error
	captureGeneratorStdout(t, func() { err = g.generateSite() })
	if err == nil || !strings.Contains(err.Error(), "page a-page:") {
		t.Fatalf("generateSite error = %v", err)
	}
}
