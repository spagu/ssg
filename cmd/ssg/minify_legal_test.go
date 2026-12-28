package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spagu/ssg/internal/config"
)

// minify_keep_legal_comments: unset and true keep licence comments, only an
// explicit false drops them (#523).
func TestCreateGeneratorConfigLegalComments(t *testing.T) {
	for name, tc := range map[string]struct {
		yaml string
		drop bool
	}{
		"unset": {"minify_css: true\n", false},
		"true":  {"minify_css: true\nminify_keep_legal_comments: true\n", false},
		"false": {"minify_css: true\nminify_keep_legal_comments: false\n", true},
	} {
		path := filepath.Join(t.TempDir(), ".ssg.yaml")
		if err := os.WriteFile(path, []byte(tc.yaml), 0o600); err != nil {
			t.Fatal(err)
		}
		cfg, err := config.Load(path)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := createGeneratorConfig(cfg).DropLegalComments; got != tc.drop {
			t.Errorf("%s: DropLegalComments = %v, want %v", name, got, tc.drop)
		}
	}
}
