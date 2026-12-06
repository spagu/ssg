package generator

import (
	"strings"
	"testing"
	"time"

	"github.com/spagu/ssg/internal/models"
)

// TestInvalidDateWarnings: file or slug named, value quoted, repeats once (#500).
func TestInvalidDateWarnings(t *testing.T) {
	pages := []models.Page{
		{SourceDir: "content/posts", SourceFile: "a.md", InvalidDates: []string{`modified: "soon"`, `modified: "soon"`}},
		{Slug: "from-store", InvalidDates: []string{`date: "x"`}},
		{Slug: "clean"},
	}
	got := invalidDateWarnings(pages)
	if len(got) != 2 {
		t.Fatalf("got %d warnings: %v", len(got), got)
	}
	if !strings.HasPrefix(got[0], `content/posts/a.md: modified: "soon"`) || !strings.HasPrefix(got[1], `from-store: date: "x"`) {
		t.Errorf("unexpected warnings: %v", got)
	}
}

// TestReportInvalidDates prints for a loud build and stays silent when quiet (#500).
func TestReportInvalidDates(t *testing.T) {
	g := newTestGen(t, "")
	g.siteData.Pages = []models.Page{{Slug: "p", InvalidDates: []string{`date: "x"`}}}
	g.reportInvalidDates()
	g.config.Quiet = true
	g.reportInvalidDates()
}

// TestHasModifiedInTemplateData: the page context and the page value both say
// whether the author wrote the date (#500).
func TestHasModifiedInTemplateData(t *testing.T) {
	g := newTestGen(t, "")
	now := time.Now()
	set := g.pageToTemplateData(models.Page{Type: "post", Slug: "a", Date: now, Modified: now}, false)
	if set["HasModified"] != true || set["HasDate"] != true {
		t.Errorf("authored dates must report true: %v %v", set["HasDate"], set["HasModified"])
	}
	fallback := g.pageToTemplateData(models.Page{Type: "post", Slug: "b", Date: now, Modified: now, DateFromFile: true, ModifiedFromFile: true}, false)
	if fallback["HasModified"] != false || fallback["HasDate"] != false {
		t.Errorf("fallbacks must report false: %v %v", fallback["HasDate"], fallback["HasModified"])
	}
}
