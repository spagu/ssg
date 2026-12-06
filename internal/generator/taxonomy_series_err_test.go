package generator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spagu/ssg/internal/models"
	"github.com/spagu/ssg/internal/taxonomy"
)

// A series archive that cannot be written stops the taxonomy driver instead
// of leaving the series map half filled (#503 coverage).
func TestRenderFoldedBuiltinSeriesError(t *testing.T) {
	g := newTestGen(t, `{{define "category.html"}}<html><body>{{.Name}}</body></html>{{end}}`)
	// A file where the series/ directory has to go makes the write fail.
	if err := os.WriteFile(filepath.Join(g.config.OutputDir, "series"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	g.siteData.Posts = []models.Page{{Title: "One", Slug: "one", Series: "Alpha"}}
	if err := g.renderFoldedBuiltin(taxonomy.Definition{Name: "series"}); err == nil {
		t.Fatal("an unwritable series archive must fail")
	}
	if g.seriesSlugs != nil {
		t.Errorf("seriesSlugs = %v after a failed render, want unset", g.seriesSlugs)
	}
}
