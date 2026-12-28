package generator

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spagu/ssg/internal/models"
)

// gitDatedGen is a generator with lastmod_from_git on and the commit history
// already loaded: content/a.md was last committed at gitDate.
func gitDatedGen(t *testing.T, gitDate time.Time) (*Generator, string) {
	t.Helper()
	g := newTestGen(t, "")
	g.config.LastmodFromGit = true
	root := t.TempDir()
	g.gitOnce.Do(func() {
		g.gitRoot = root
		g.gitTimes = map[string]time.Time{"content/a.md": gitDate}
	})
	return g, filepath.Join(root, "content")
}

func ldDateModified(t *testing.T, ld map[string]interface{}) string {
	t.Helper()
	s, _ := ld["dateModified"].(string)
	return s
}

// TestLastModifiedTemplateField: .LastModified is the sitemap's <lastmod>, Git
// date first, while .Modified keeps meaning the front matter's own (#519).
func TestLastModifiedTemplateField(t *testing.T) {
	gitDate := time.Date(2026, 5, 6, 7, 8, 9, 0, time.UTC)
	g, dir := gitDatedGen(t, gitDate)

	page := models.Page{Title: "A", Slug: "a", SourceDir: dir, SourceFile: "a.md"}
	data := g.pageToTemplateData(page, false)
	if got := data["LastModified"].(time.Time); !got.Equal(gitDate) {
		t.Errorf(".LastModified = %v, want the commit date %v", got, gitDate)
	}
	if got := data["Modified"].(time.Time); !got.IsZero() {
		t.Errorf(".Modified changed meaning: %v", got)
	}

	// Without a Git date it falls back the way the sitemap does: the date.
	pub := time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)
	undated := models.Page{Title: "B", Slug: "b", SourceDir: dir, SourceFile: "b.md", Date: pub}
	if got := g.pageToTemplateData(undated, false)["LastModified"].(time.Time); !got.Equal(pub) {
		t.Errorf(".LastModified = %v, want the date %v", got, pub)
	}

	// Nothing known, nothing invented.
	bare := models.Page{Title: "C", Slug: "c"}
	if got := g.pageToTemplateData(bare, false)["LastModified"].(time.Time); !got.IsZero() {
		t.Errorf(".LastModified invented %v", got)
	}
}

// TestPageJSONLDDateModified: a page's injected JSON-LD carries the sitemap's
// <lastmod> as dateModified, and a page with no date has none (#519).
func TestPageJSONLDDateModified(t *testing.T) {
	gitDate := time.Date(2026, 5, 6, 7, 8, 9, 0, time.UTC)
	g, dir := gitDatedGen(t, gitDate)

	page := models.Page{Title: "A", Slug: "a", SourceDir: dir, SourceFile: "a.md"}
	ld := g.derivedLD(page, false, "https://example.com/a/")
	if got := ldDateModified(t, ld); got != "2026-05-06T07:08:09Z" {
		t.Errorf("dateModified = %q, want the commit date", got)
	}
	if _, ok := ld["datePublished"]; ok {
		t.Error("a page gained datePublished")
	}

	bare := models.Page{Title: "C", Slug: "c"}
	if _, ok := g.derivedLD(bare, false, "https://example.com/c/")["dateModified"]; ok {
		t.Error("an undated page gained dateModified")
	}

	// lastmod_from_git off: a page dated in its front matter gets that date.
	g.config.LastmodFromGit = false
	pub := time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)
	dated := models.Page{Title: "D", Slug: "d", SourceDir: dir, SourceFile: "a.md", Date: pub}
	if got := ldDateModified(t, g.derivedLD(dated, false, "https://example.com/d/")); got != "2025-01-02T00:00:00Z" {
		t.Errorf("dateModified = %q, want the front matter date", got)
	}
	// A date that is only the file's modification time is not one.
	fromFile := models.Page{Title: "E", Slug: "e", Date: pub, DateFromFile: true}
	if _, ok := g.derivedLD(fromFile, false, "https://example.com/e/")["dateModified"]; ok {
		t.Error("a file mtime became dateModified")
	}
}

// TestPostJSONLDDateModifiedFromGit: a post without a written modified date
// takes the Git date when it is newer than the publish date; a written
// modified date still wins (#519).
func TestPostJSONLDDateModifiedFromGit(t *testing.T) {
	gitDate := time.Date(2026, 5, 6, 7, 8, 9, 0, time.UTC)
	g, dir := gitDatedGen(t, gitDate)
	pub := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	canonical := "https://example.com/p/"

	post := models.Page{Title: "P", Slug: "p", SourceDir: dir, SourceFile: "a.md", Date: pub}
	if got := ldDateModified(t, g.derivedLD(post, true, canonical)); got != "2026-05-06T07:08:09Z" {
		t.Errorf("dateModified = %q, want the commit date", got)
	}

	// A file mtime standing in for modified loses to the commit date too.
	mtime := models.Page{Title: "P", Slug: "p", SourceDir: dir, SourceFile: "a.md", Date: pub,
		Modified: pub.AddDate(0, 0, 1), ModifiedFromFile: true}
	if got := ldDateModified(t, g.derivedLD(mtime, true, canonical)); got != "2026-05-06T07:08:09Z" {
		t.Errorf("dateModified = %q, want the commit date over the mtime", got)
	}

	// A written modified date is the author's word.
	written := pub.AddDate(0, 1, 0)
	authored := models.Page{Title: "P", Slug: "p", SourceDir: dir, SourceFile: "a.md", Date: pub, Modified: written}
	if got := ldDateModified(t, g.derivedLD(authored, true, canonical)); got != "2026-02-01T00:00:00Z" {
		t.Errorf("dateModified = %q, want the front matter modified", got)
	}

	// A commit older than the publish date (an import) does not move it back.
	late := models.Page{Title: "P", Slug: "p", SourceDir: dir, SourceFile: "a.md", Date: gitDate.AddDate(0, 1, 0)}
	if got := ldDateModified(t, g.derivedLD(late, true, canonical)); got != "2026-06-06T07:08:09Z" {
		t.Errorf("dateModified = %q, want the publish date", got)
	}
}

// TestLastModifiedFromRealGit: the whole path with a real repository, so the
// template field, the JSON-LD and the sitemap read the same commit.
func TestLastModifiedFromRealGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	repo := t.TempDir()
	run := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_AUTHOR_DATE=2026-03-04T05:06:07Z",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com", "GIT_COMMITTER_DATE=2026-03-04T05:06:07Z")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q")
	run("config", "commit.gpgsign", "false")
	mustWrite(t, filepath.Join(repo, "content", "about.md"), "x")
	run("add", ".")
	run("commit", "-q", "-m", "c1")
	t.Chdir(repo)

	g := newTestGen(t, "")
	g.config.LastmodFromGit = true
	page := models.Page{Title: "About", Slug: "about", SourceDir: "content", SourceFile: "about.md"}
	want := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)

	if got := g.sitemapLastmod(page); !got.Equal(want) {
		t.Fatalf("sitemap lastmod = %v, want %v", got, want)
	}
	if got := g.pageToTemplateData(page, false)["LastModified"].(time.Time); !got.Equal(want) {
		t.Errorf(".LastModified = %v, want %v", got, want)
	}
	if ld := g.buildJSONLD(page, false); !strings.Contains(ld, `"dateModified":"2026-03-04T05:06:07Z"`) {
		t.Errorf("JSON-LD has no commit date:\n%s", ld)
	}
}
