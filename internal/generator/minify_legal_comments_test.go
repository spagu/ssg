package generator

// Licence notices survive minification (#523): a comment that starts with /*!
// or mentions @license or @preserve stays, unless minify_keep_legal_comments
// is false.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsLegalComment(t *testing.T) {
	for c, want := range map[string]bool{
		"/*! lib 1.0 | MIT */":           true,
		"/**\n * @license MIT\n */":      true,
		"/* @preserve keep me */":        true,
		"// @license Apache-2.0":         true,
		"/* plain */":                    false,
		"// plain":                       false,
		"/* ! not at the start */":       false,
		"/* licensed under @licensed */": true, // contains @license
	} {
		if got := isLegalComment(c); got != want {
			t.Errorf("isLegalComment(%q) = %v, want %v", c, got, want)
		}
	}
}

func TestMinifyCSSKeepsLegalComments(t *testing.T) {
	in := "/*! Example Font — SIL OFL 1.1 — (c) Example Authors */\n.a { color: red; }\n/* gone */\n.b { color: blue; } /* @license MIT */\n"
	want := "/*! Example Font — SIL OFL 1.1 — (c) Example Authors */.a{color:red;}.b{color:blue;}/* @license MIT */"
	if got := minifyCSS(in, true); got != want {
		t.Errorf("kept:\n got %q\nwant %q", got, want)
	}
	if got := minifyCSS(in, false); got != ".a{color:red;}.b{color:blue;}" {
		t.Errorf("dropped: got %q", got)
	}
}

func TestMinifyJSKeepsLegalComments(t *testing.T) {
	in := "/*! example-lib 1.0 | MIT */\nconst s = 1;\n// @license MIT\n// plain\n/* plain */const t = 2;"
	want := "/*! example-lib 1.0 | MIT */\nconst s = 1;\n// @license MIT\nconst t = 2;"
	if got := minifyJS(in, true); got != want {
		t.Errorf("kept:\n got %q\nwant %q", got, want)
	}
	if got := minifyJS(in, false); got != "const s = 1;\nconst t = 2;" {
		t.Errorf("dropped: got %q", got)
	}
	// A legal line comment on the last line, with no newline after it.
	if got := minifyJS("x();\n// @preserve tail", true); got != "x();\n// @preserve tail" {
		t.Errorf("trailing line comment: got %q", got)
	}
}

// TestLinePreservingKeepsLegalComments: with source maps the notice stays and
// the line count does not change, so the map is still exact.
func TestLinePreservingKeepsLegalComments(t *testing.T) {
	css := "/*! a\n   b */\n.a { color: red; }"
	if got := minifyCSSLinePreserving(css, true); got != css {
		t.Errorf("css: got %q", got)
	}
	if got := minifyCSSLinePreserving(css, false); got != "\n\n.a { color: red; }" {
		t.Errorf("css dropped: got %q", got)
	}
	// The JS whitespace pass shortens runs of spaces everywhere, the notice
	// included; the text and its lines stay.
	js := "/*! a\n   b */\nvar x = 1;"
	if got := minifyJSLinePreserving(js, true); got != "/*! a\n b */\nvar x = 1;" {
		t.Errorf("js: got %q", got)
	}
}

// TestMinifyAssetsHonourTheSwitch drives the generator pass, so the config
// field is what decides.
func TestMinifyAssetsHonourTheSwitch(t *testing.T) {
	for _, drop := range []bool{false, true} {
		dir := t.TempDir()
		css := filepath.Join(dir, "a.css")
		js := filepath.Join(dir, "a.js")
		mustWrite(t, css, "/*! css notice */\n.a { color: red; }\n")
		mustWrite(t, js, "/*! js notice */\nvar x = 1;\n")
		g := &Generator{config: Config{OutputDir: dir, MinifyCSS: true, MinifyJS: true, DropLegalComments: drop}}
		if err := g.minifyAssetsOutput(); err != nil {
			t.Fatal(err)
		}
		for path, notice := range map[string]string{css: "css notice", js: "js notice"} {
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(got), notice) == drop {
				t.Errorf("drop=%v: %s = %q", drop, filepath.Base(path), got)
			}
		}
	}
}

// TestMinifyAssetFileMissing: a file that cannot be read is an error, not an
// empty asset.
func TestMinifyAssetFileMissing(t *testing.T) {
	g := &Generator{}
	if err := g.minifyAssetFile(filepath.Join(t.TempDir(), "none.css"), minifyCSS, minifyCSSLinePreserving); err == nil {
		t.Error("expected an error for a missing file")
	}
}
