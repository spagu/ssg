package config

import (
	"os"
	"path/filepath"
	"testing"
)

// templateDir lays out a worker template: a module.json, and a functions/
// tree when fns is set.
func templateDir(t *testing.T, fns bool) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "module.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if fns {
		if err := os.MkdirAll(filepath.Join(dir, "functions"), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// #490/#491: which workers ship only their public/ files.
func TestWorkerAssetsOnly(t *testing.T) {
	cases := []struct {
		name string
		w    WorkerConfig
		want bool
	}{
		{"explicit assets", WorkerConfig{Mode: "assets", Dir: templateDir(t, true)}, true},
		{"template without functions", WorkerConfig{Dir: templateDir(t, false)}, true},
		{"template with functions", WorkerConfig{Dir: templateDir(t, true)}, false},
		{"explicit functions", WorkerConfig{Mode: "functions", Dir: templateDir(t, false)}, false},
		{"bare functions tree", WorkerConfig{Dir: t.TempDir()}, false},
		{"remote source, no dir yet", WorkerConfig{Source: "https://example.com/w.zip"}, false},
	}
	for _, c := range cases {
		if got := c.w.AssetsOnly(); got != c.want {
			t.Errorf("%s: AssetsOnly = %v, want %v", c.name, got, c.want)
		}
	}
}

// An assets-only worker starts no watch runner; next to a functions worker
// the runner follows the functions worker.
func TestWatchDefaultsSkipAssetsWorkers(t *testing.T) {
	cfg := &Config{Workers: []WorkerConfig{{Name: "cc", Mode: "assets", Dir: templateDir(t, false)}}}
	ApplyWorkerWatchDefaults(cfg)
	if cfg.WatchRunner != "" {
		t.Errorf("WatchRunner = %q for an assets-only site, want none", cfg.WatchRunner)
	}
	if got := cfg.RunnableWorkers(); len(got) != 0 {
		t.Errorf("RunnableWorkers = %v, want none", got)
	}

	cfg = &Config{OutputDir: "public", Workers: []WorkerConfig{
		{Name: "cc", Mode: "assets", Dir: templateDir(t, false)},
		{Name: "comments", Dir: templateDir(t, true)},
	}}
	ApplyWorkerWatchDefaults(cfg)
	if cfg.WatchRunner != "npx wrangler pages dev ." || cfg.WatchRunnerDir != "public" {
		t.Errorf("runner = %q in %q, want pages dev in the output", cfg.WatchRunner, cfg.WatchRunnerDir)
	}
	if got := cfg.RunnableWorkers(); len(got) != 1 || got[0].Name != "comments" {
		t.Errorf("RunnableWorkers = %v, want only comments", got)
	}
}
