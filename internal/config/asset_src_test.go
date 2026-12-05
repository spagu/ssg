package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateAssetSrc(t *testing.T) {
	ok := []string{"", "/js/mermaid/mermaid.esm.min.mjs", "/js/katex/", "https://assets.example.com/katex/", "http://example.com/m.mjs"}
	for _, v := range ok {
		if err := validateAssetSrc("mermaid_src", v); err != nil {
			t.Errorf("%q rejected: %v", v, err)
		}
	}
	bad := []string{`/a"b`, "/a'b", "/a<b", "/a b", "/a\\b", "/a\nb", "/a\x7fb", "//cdn.example.com/x", "js/x.mjs", "ftp://example.com/x", "https://", "http://[::1"}
	for _, v := range bad {
		err := validateAssetSrc("math_src", v)
		if err == nil || !strings.Contains(err.Error(), "math_src") {
			t.Errorf("%q accepted or unnamed: %v", v, err)
		}
	}
}

func TestLoadRejectsBadAssetSrc(t *testing.T) {
	dir := t.TempDir()
	for key, other := range map[string]string{"mermaid_src": "math_src", "math_src": "mermaid_src"} {
		p := filepath.Join(dir, key+".yaml")
		if err := os.WriteFile(p, []byte(key+": \"cdn/x\"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(p); err == nil || !strings.Contains(err.Error(), key) || strings.Contains(err.Error(), other) {
			t.Errorf("%s: %v", key, err)
		}
	}
	p := filepath.Join(dir, "ok.yaml")
	if err := os.WriteFile(p, []byte("mermaid_src: /js/m.mjs\nmath_src: /js/katex/\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(p)
	if err != nil || cfg.MermaidSrc != "/js/m.mjs" || cfg.MathSrc != "/js/katex/" {
		t.Fatalf("%v %+v", err, cfg)
	}
}
