package generator

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// assetsWorker lays out a worker template with public/ files and, when fns is
// set, a functions/ tree too.
func assetsWorker(t *testing.T, fns bool) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"module.json":               `{"id":"cookie-consent"}`,
		"README.md":                 "# readme\n",
		"public/cookie-consent.js":  "/* js */\n",
		"public/cookie-consent.css": "/* css */\n",
	}
	if fns {
		files["functions/api/consent/log.ts"] = "export const onRequest = () => new Response('x')\n"
	}
	for rel, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// #490: mode assets copies public/ and nothing else — no functions/, no
// _routes.json — so the output stays a static site.
func TestAssetsModeCopiesPublicOnly(t *testing.T) {
	out := t.TempDir()
	g := &Generator{config: Config{OutputDir: out, Workers: []WorkerConfig{
		{Name: "cookie-consent", Dir: assetsWorker(t, true), Mode: workerModeAssets},
	}}}
	if err := g.generateWorkerFiles(); err != nil {
		t.Fatalf("generateWorkerFiles: %v", err)
	}
	if !pathExists(filepath.Join(out, "cookie-consent.js")) || !pathExists(filepath.Join(out, "cookie-consent.css")) {
		t.Error("public/ assets not copied")
	}
	for _, p := range []string{"functions", "_routes.json"} {
		if pathExists(filepath.Join(out, p)) {
			t.Errorf("%s written for an assets-only worker", p)
		}
	}
}

// #491: a worker template without functions/ and without a mode is
// assets-only; its README and manifest never land in the output.
func TestTemplateWithoutFunctionsDefaultsToAssets(t *testing.T) {
	out := t.TempDir()
	g := &Generator{config: Config{OutputDir: out, Workers: []WorkerConfig{
		{Name: "cookie-consent", Dir: assetsWorker(t, false)},
	}}}
	logged, err := capture(t, g.generateWorkerFiles)
	if err != nil {
		t.Fatalf("generateWorkerFiles: %v", err)
	}
	if pathExists(filepath.Join(out, "functions")) || pathExists(filepath.Join(out, "_routes.json")) {
		t.Error("functions/ or _routes.json written for a template with no functions/")
	}
	if !pathExists(filepath.Join(out, "cookie-consent.js")) {
		t.Error("public/ assets not copied")
	}
	if !strings.Contains(logged, "mode: assets") {
		t.Errorf("no note about mode: assets in %q", logged)
	}
}

// An assets worker next to a functions worker: only the functions worker is
// routed.
func TestAssetsWorkerBesideFunctionsWorker(t *testing.T) {
	out := t.TempDir()
	fn := writeFn(t, t.TempDir(), "comments.ts", "export const onRequest = () => new Response('m')\n")
	g := &Generator{config: Config{OutputDir: out, Workers: []WorkerConfig{
		{Name: "cookie-consent", Dir: assetsWorker(t, true), Mode: workerModeAssets, RoutesInclude: []string{"/api/consent/*"}},
		{Name: "comments", Dir: fn, RoutesInclude: []string{"/api/comments"}},
	}}}
	if err := g.generateWorkerFiles(); err != nil {
		t.Fatalf("generateWorkerFiles: %v", err)
	}
	if pathExists(filepath.Join(out, "functions", "api", "consent")) {
		t.Error("assets worker's functions copied")
	}
	data, err := os.ReadFile(filepath.Join(out, "_routes.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc routesJSON
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Include) != 1 || doc.Include[0] != "/api/comments" {
		t.Errorf("routes include = %v, want only the functions worker's", doc.Include)
	}
}

// A bare functions tree (no functions/ subdir, no module.json) keeps the old
// meaning: the directory itself is the functions tree.
func TestWorkerModeDefaults(t *testing.T) {
	g := &Generator{}
	bare := t.TempDir()
	if m := g.workerMode("", bare, "w"); m != workerModeFunctions {
		t.Errorf("bare dir mode = %q, want functions", m)
	}
	if m := g.workerMode("", assetsWorker(t, true), "w"); m != workerModeFunctions {
		t.Errorf("template with functions/ mode = %q, want functions", m)
	}
	if m := g.workerMode(workerModeWorker, bare, "w"); m != workerModeWorker {
		t.Errorf("explicit mode = %q, want worker", m)
	}
}
