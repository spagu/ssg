package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spagu/ssg/internal/config"
	"github.com/spagu/ssg/internal/generator"
)

// TestReportRebuilt (#487): a clean rebuild reloads browsers; a rebuild with
// pages that failed to render shows the overlay instead, so the reload does not
// wipe the message.
func TestReportRebuilt(t *testing.T) {
	setReloadHub(newLiveReloadHub())
	defer func() { setReloadHub(nil) }()
	ch := currentReloadHub().subscribe()

	reportRebuilt(&config.Config{Quiet: true}, nil)
	if msg := <-ch; !strings.Contains(msg, "event: reload") {
		t.Fatalf("clean rebuild must reload: %q", msg)
	}

	reportRebuilt(&config.Config{Quiet: true}, []string{"page a: boom", "post b: bang"})
	msg := <-ch
	if !strings.Contains(msg, "event: builderror") || !strings.Contains(msg, "2 page(s) failed to render") ||
		!strings.Contains(msg, "page a: boom") || !strings.Contains(msg, "post b: bang") {
		t.Fatalf("template errors must reach the overlay: %q", msg)
	}
	select {
	case extra := <-ch:
		t.Fatalf("no reload may follow the overlay: %q", extra)
	default:
	}

	// Without -q both rebuilds also say so on the console.
	out, _ := captureStdout(func() error {
		reportRebuilt(&config.Config{}, nil)
		reportRebuilt(&config.Config{}, []string{"page a: boom"})
		return nil
	})
	if !strings.Contains(out, "Rebuilt successfully") || !strings.Contains(out, "1 page(s) that failed to render") {
		t.Errorf("console output = %q", out)
	}
}

// TestRebuildOnChangeTemplateError (#487): a page layout that fails at
// execution does not stop the watch server; the rebuild still ends and the
// overlay event carries the page and its error.
func TestRebuildOnChangeTemplateError(t *testing.T) {
	tmpDir := t.TempDir()
	sourceDir := filepath.Join(tmpDir, "content", "src")
	for _, dir := range []string{filepath.Join(sourceDir, "pages"), filepath.Join(sourceDir, "posts")} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{
		filepath.Join(sourceDir, "metadata.json"):     `{"categories":[],"media":[],"users":[]}`,
		filepath.Join(sourceDir, "pages", "about.md"): "---\ntitle: About\nslug: about\nstatus: publish\ntype: page\n---\n\nHi\n",
	}
	templateDir := filepath.Join(tmpDir, "templates", "tmpl")
	if err := os.MkdirAll(templateDir, 0755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"base.html":     `<!DOCTYPE html><html><body>{{.Content}}</body></html>`,
		"index.html":    `{{define "content"}}I{{end}}`,
		"page.html":     `{{define "page.html"}}{{index 1 0}}{{end}}`,
		"post.html":     `{{define "content"}}Po{{end}}`,
		"category.html": `{{define "content"}}C{{end}}`,
	} {
		files[filepath.Join(templateDir, name)] = content
	}
	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	genCfg := generator.Config{
		Source: "src", Template: "tmpl", Domain: "d.com",
		ContentDir: filepath.Join(tmpDir, "content"), TemplatesDir: filepath.Join(tmpDir, "templates"),
		OutputDir: filepath.Join(tmpDir, "output"), Quiet: false,
	}

	setReloadHub(newLiveReloadHub())
	defer func() { setReloadHub(nil) }()
	ch := currentReloadHub().subscribe()
	rebuildOnChange(genCfg, &config.Config{OutputDir: genCfg.OutputDir})
	if msg := <-ch; !strings.Contains(msg, "event: builderror") || !strings.Contains(msg, "page about:") {
		t.Fatalf("overlay event = %q", msg)
	}
}
