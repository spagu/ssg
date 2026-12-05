package generator

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/spagu/ssg/internal/models"
)

// llmsTxtFor renders llms.txt for a config and site identity (#498).
func llmsTxtFor(t *testing.T, cfg Config, site *models.SiteData) string {
	t.Helper()
	tmp := t.TempDir()
	cfg.MarkdownPublish, cfg.OutputDir = true, tmp
	if cfg.Domain == "" {
		cfg.Domain = "example.com"
	}
	g := &Generator{config: cfg, siteData: site}
	if err := g.generateLLMsTxt(); err != nil {
		t.Fatalf("generateLLMsTxt: %v", err)
	}
	return mustRead(t, filepath.Join(tmp, "llms.txt"))
}

func TestLLMsHeader_Defaults(t *testing.T) {
	site := &models.SiteData{Title: "Sample Co", Description: "Plain sample site."}
	txt := llmsTxtFor(t, Config{}, site)
	if !strings.HasPrefix(txt, "# Sample Co\n\n> Plain sample site.\n") {
		t.Errorf("site title and description expected:\n%s", txt)
	}
	txt = llmsTxtFor(t, Config{}, &models.SiteData{})
	if !strings.HasPrefix(txt, "# example.com\n\n> "+llmsDefaultSummary+"\n") {
		t.Errorf("domain and fixed sentence expected:\n%s", txt)
	}
}

func TestLLMsHeader_NilSiteData(t *testing.T) {
	g := &Generator{config: Config{Domain: "example.com"}}
	if got := g.llmsHeader(); !strings.HasPrefix(got, "# example.com\n") {
		t.Errorf("nil site data must fall back:\n%s", got)
	}
}

func TestLLMsHeader_Configured(t *testing.T) {
	cfg := Config{LLMsTxt: models.LLMsTxt{
		Title:    "  Sample\nShop ",
		Summary:  "Line one\r\nline two",
		Details:  "\nServices:\n\n- one\n- two\n",
		Sections: models.LLMsTxtSections{Page: "Services", Post: "News"},
	}}
	site := &models.SiteData{
		Title: "ignored", Description: "ignored",
		Pages: []models.Page{{Title: "Guide", Link: "/guide/"}},
		Posts: []models.Page{{Title: "Update", Link: "/blog/update/"}},
	}
	txt := llmsTxtFor(t, cfg, site)
	for _, want := range []string{
		"# Sample Shop\n\n> Line one line two\n\nServices:\n\n- one\n- two\n",
		"\n## Services\n", "\n## News\n",
	} {
		if !strings.Contains(txt, want) {
			t.Errorf("missing %q:\n%s", want, txt)
		}
	}
	if strings.Contains(txt, "Documentation") || strings.Contains(txt, "ignored") {
		t.Errorf("defaults leaked:\n%s", txt)
	}
}

func TestFirstLine_AllBlank(t *testing.T) {
	if got := firstLine("", " \n\t"); got != "" {
		t.Errorf("got %q, want empty", got)
	}
}
