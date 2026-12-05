package main

import (
	"testing"

	"github.com/spagu/ssg/internal/config"
)

// TestBoolFlagValueBeatsConfig pins that an explicit --name=false turns off a
// config value, and --name=true / bare --name turn it on (#497).
func TestBoolFlagValueBeatsConfig(t *testing.T) {
	cfg := &config.Config{MinifyHTML: true}
	if !parseBoolFlags("--minify-html=false", cfg) || cfg.MinifyHTML {
		t.Fatalf("--minify-html=false left MinifyHTML = %v", cfg.MinifyHTML)
	}
	if !parseBoolFlags("--minify-html=true", cfg) || !cfg.MinifyHTML {
		t.Fatal("--minify-html=true did not enable")
	}
	cfg.MinifyHTML = false
	if !parseBoolFlags("--minify-html", cfg) || !cfg.MinifyHTML {
		t.Fatal("bare --minify-html did not enable")
	}
	if parseBoolFlags("--minify-html=maybe", cfg) || !cfg.MinifyHTML {
		t.Fatal("an unparsable value must be left alone")
	}
	if parseBoolFlags("--no-such-flag=false", cfg) {
		t.Fatal("unknown flag was handled")
	}
}

// TestMinifyFlagOffBeatsMinifyAll: minify_all must not switch a part back on
// that a flag turned off, and --minify-all=false turns all three off (#497).
func TestMinifyFlagOffBeatsMinifyAll(t *testing.T) {
	cfg := &config.Config{MinifyAll: true}
	parseBoolFlags("--minify-html=false", cfg)
	applyMinifyAll(cfg)
	if cfg.MinifyHTML || !cfg.MinifyCSS || !cfg.MinifyJS || cfg.MinifyAll {
		t.Fatalf("html=%v css=%v js=%v all=%v, want only HTML off", cfg.MinifyHTML, cfg.MinifyCSS, cfg.MinifyJS, cfg.MinifyAll)
	}

	cfg = &config.Config{MinifyAll: true, MinifyHTML: true, MinifyCSS: true, MinifyJS: true}
	parseBoolFlags("--minify-all=false", cfg)
	applyMinifyAll(cfg)
	if cfg.MinifyHTML || cfg.MinifyCSS || cfg.MinifyJS || cfg.MinifyAll {
		t.Fatal("--minify-all=false left something minified")
	}

	// Without minify_all an off flag touches nothing else.
	cfg = &config.Config{MinifyCSS: true}
	parseBoolFlags("--minify-html=false", cfg)
	if !cfg.MinifyCSS || cfg.MinifyHTML {
		t.Fatal("an off flag without minify_all changed another option")
	}
	// An off flag for a non-minify option leaves minify_all alone.
	cfg = &config.Config{MinifyAll: true}
	parseBoolFlags("--seo=false", cfg)
	if !cfg.MinifyAll {
		t.Fatal("an unrelated off flag dropped minify_all")
	}
}
