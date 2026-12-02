package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCoreEntryRedirect (#478): the core worker's base is fixed at /core/;
// the supported way to make another path such as /admin/ lead to it is a
// `redirects:` rule. Built with the real template into an empty output, the
// rule lands in _redirects and the build does not call /core/ missing.
func TestCoreEntryRedirect(t *testing.T) {
	cfg := Config{
		Workers:    []WorkerConfig{{Name: "core", Dir: filepath.Join(templates, "core")}},
		Redirects:  []RedirectRule{{From: "/admin/", To: "/core/", Status: 302}, {From: "/admin", To: "/core/", Status: 302}},
		OutputDir:  t.TempDir(),
		ConfigPath: "site.yaml",
	}
	g := &Generator{config: cfg}
	printed, err := capture(t, g.generateCloudflareFiles)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(cfg.OutputDir, "_redirects"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"/admin/ /core/ 302\n", "/admin /core/ 302\n"} {
		if !strings.Contains(string(data), line) {
			t.Errorf("_redirects lacks %q:\n%s", line, data)
		}
	}
	if _, err := os.Stat(filepath.Join(cfg.OutputDir, "core", "index.html")); err != nil {
		t.Errorf("the redirect's target is not in the output: %v", err)
	}
	if strings.Contains(printed, "does not exist in the output") {
		t.Errorf("a redirect to the core panel is reported missing:\n%s", printed)
	}
}

// TestWorkerPublicServes: a file or directory index in a worker's public/,
// with a query or fragment ignored; a worker without a directory and a path
// no worker ships are not served.
func TestWorkerPublicServes(t *testing.T) {
	dir := publicWorker(t, map[string]string{"panel/index.html": "<p>panel</p>", "x.css": "a{}"})
	g := &Generator{config: Config{Workers: []WorkerConfig{{Name: "bare"}, {Name: "panel", Dir: dir}}}}
	for ref, want := range map[string]bool{
		"/panel/": true, "/panel": true, "/x.css?v=1": true, "/x.css#top": true,
		"/nope/": false, "/x.js": false,
	} {
		if got := g.workerPublicServes(ref); got != want {
			t.Errorf("workerPublicServes(%q) = %v, want %v", ref, got, want)
		}
	}
}
