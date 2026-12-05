package modules

import (
	"os"
	"path/filepath"
	"testing"
)

// #491: a worker template with a manifest and no functions/ is assets-only.
func TestAssetsOnly(t *testing.T) {
	mk := func(manifest, fns bool) string {
		dir := t.TempDir()
		if manifest {
			if err := os.WriteFile(filepath.Join(dir, ManifestFile), []byte("{}"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if fns {
			if err := os.MkdirAll(filepath.Join(dir, "functions"), 0o750); err != nil {
				t.Fatal(err)
			}
		}
		return dir
	}
	if !AssetsOnly(mk(true, false)) {
		t.Error("template without functions/ is not assets-only")
	}
	if AssetsOnly(mk(true, true)) {
		t.Error("template with functions/ reported assets-only")
	}
	if AssetsOnly(mk(false, false)) {
		t.Error("bare directory reported assets-only")
	}
}
