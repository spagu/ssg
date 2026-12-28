package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/spagu/ssg/internal/models"
	"github.com/spagu/ssg/internal/modules"
)

// frontMatter parses a `poll:` block the way the Markdown parser fills Extra.
func frontMatter(t *testing.T, src string) map[string]interface{} {
	t.Helper()
	var all map[string]interface{}
	if err := yaml.Unmarshal([]byte(src), &all); err != nil {
		t.Fatal(err)
	}
	return all
}

func pollPage(t *testing.T, file, src string) models.Page {
	return models.Page{SourceDir: "content/posts", SourceFile: file, Extra: frontMatter(t, src)}
}

const episode = `poll:
  id: "2026-12-episode-91"
  question: "What is your logistics priority for 2027?"
  note: "Open until Sunday 3 January."
  closes: 2027-01-03T23:00:00Z
  answers:
    - "Lower transport costs"
    - "Warehouse automation"
    - "Better planning, less stock"
`

func pollBuild(t *testing.T, cfg Config, pages, posts []models.Page) (string, string, error) {
	t.Helper()
	cfg.OutputDir = t.TempDir()
	cfg.ConfigPath = "site.yaml"
	g := &Generator{config: cfg, siteData: &models.SiteData{Pages: pages, Posts: posts}}
	out, err := capture(t, g.generateWorkerFiles)
	return cfg.OutputDir, out, err
}

func pollWorkers() []WorkerConfig {
	return []WorkerConfig{{Name: "poll", Dir: filepath.Join(templates, "poll")}}
}

// TestPollRegistryFromFrontMatter (#520): the polls the pages declare, once
// per id, sorted, next to the function that imports them.
func TestPollRegistryFromFrontMatter(t *testing.T) {
	en := pollPage(t, "episode-91.md", episode)
	pl := pollPage(t, "odcinek-91.pl.md", episode) // the Polish version shares the poll
	page := models.Page{Slug: "about", Extra: frontMatter(t, "poll:\n  id: topics\n  question: Next topic?\n  closes: \"2027-02-01T10:00:00+01:00\"\n  answers: [A, 2027]\n")}
	out, printed, err := pollBuild(t, Config{Workers: pollWorkers()}, []models.Page{page}, []models.Page{en, pl, {Slug: "plain"}})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(out, "functions", pollRegistryFile))
	if err != nil {
		t.Fatal(err)
	}
	want := `{
  "format": 1,
  "polls": [
    {
      "id": "2026-12-episode-91",
      "answers": 3,
      "closes": "2027-01-03T23:00:00Z"
    },
    {
      "id": "topics",
      "answers": 2,
      "closes": "2027-02-01T09:00:00Z"
    }
  ]
}
`
	if string(data) != want {
		t.Errorf("registry:\n%s", data)
	}
	if !strings.Contains(printed, "polls valid") || !strings.Contains(printed, "functions/_ssg-polls.json (2 poll(s))") {
		t.Errorf("output:\n%s", printed)
	}
	// Bundled by wrangler with the function; never uploaded as a static asset.
	for _, f := range publicFiles(t, out) {
		if strings.Contains(f, pollRegistryFile) {
			t.Errorf("%s is public", f)
		}
	}
}

// TestPollRegistryOnlyWithThePollWorker: other workers, or none, write nothing.
func TestPollRegistryOnlyWithThePollWorker(t *testing.T) {
	posts := []models.Page{pollPage(t, "a.md", episode)}
	for _, workers := range [][]WorkerConfig{nil, {{Name: "contact", Dir: filepath.Join(templates, "contact-form")}}} {
		out, _, err := pollBuild(t, Config{Workers: workers}, nil, posts)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(out, "functions", pollRegistryFile)); !os.IsNotExist(err) {
			t.Errorf("workers %v: registry written (%v)", workers, err)
		}
	}
}

// TestPollRegistryWithoutPolls: the worker alone gets an empty list, so the
// endpoint says unknown_poll, not not_configured.
func TestPollRegistryWithoutPolls(t *testing.T) {
	out, _, err := pollBuild(t, Config{Workers: pollWorkers()}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(out, "functions", pollRegistryFile))
	if string(data) != "{\n  \"format\": 1,\n  \"polls\": []\n}\n" {
		t.Errorf("registry %s", data)
	}
}

// TestPollRegistryWarnings: each problem is named with its file, the poll is
// left out, and a strict build fails.
func TestPollRegistryWarnings(t *testing.T) {
	bad := map[string]string{
		"a-short.md":     "poll: {id: a, question: Q, answers: [one]}",
		"b-noid.md":      "poll: {question: Q, answers: [x, y]}",
		"c-noq.md":       "poll: {id: c, answers: [x, y]}",
		"d-closes.md":    "poll: {id: d, question: Q, answers: [x, y], closes: soon}",
		"e-badid.md":     "poll: {id: \"e/../x\", question: Q, answers: [x, y]}",
		"f-dup.md":       "poll: {id: g, question: Q, answers: [x, y, z]}",
		"g-first.md":     "poll: {id: g, question: Q, answers: [x, y]}",
		"h-list.md":      "poll: [a, b]",
		"i-many.md":      "poll: {id: i, question: Q, answers: [" + strings.Repeat("x,", 20) + "x]}",
		"j-empty.md":     "poll: {id: j, question: Q, answers: [x, \"\"]}",
		"k-nested.md":    "poll: {id: k, question: Q, answers: [x, [y]]}",
		"l-long-a.md":    "poll: {id: l, question: Q, answers: [x, " + strings.Repeat("y", pollMaxAnswer+1) + "]}",
		"m-long-q.md":    "poll: {id: m, question: " + strings.Repeat("q", pollMaxQuestion+1) + ", answers: [x, y]}",
		"n-long-note.md": "poll: {id: n, question: Q, note: " + strings.Repeat("n", pollMaxNote+1) + ", answers: [x, y]}",
		"o-closes.md":    "poll: {id: o, question: Q, answers: [x, y], closes: 5}",
		"p-nozone.md":    "poll: {id: p, question: Q, answers: [x, y], closes: \"2027-01-03T23:00:00\"}",
	}
	var posts []models.Page
	for file, src := range bad {
		posts = append(posts, pollPage(t, file, src))
	}
	out, printed, err := pollBuild(t, Config{Workers: pollWorkers()}, nil, posts)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"a-short.md → poll: answers needs at least 2 entries",
		"b-noid.md → poll: id is missing",
		"c-noq.md → poll: question is missing",
		`d-closes.md → poll: closes "soon" is not an RFC 3339 time`,
		`e-badid.md → poll: id "e/../x" may hold only`,
		`g-first.md → poll "g" is also declared in content/posts/f-dup.md with 3 answers`,
		"h-list.md → poll: the value is not a map",
		"i-many.md → poll: answers has 21 entries, at most 20",
		"j-empty.md → poll: answer 2 is empty or not text",
		"k-nested.md → poll: answer 2 is empty or not text",
		"l-long-a.md → poll: answer 2 is longer than 200",
		"m-long-q.md → poll: question is longer than 300",
		"n-long-note.md → poll: note is longer than 500",
		"o-closes.md → poll: closes 5 is not an RFC 3339 time",
		`p-nozone.md → poll: closes "2027-01-03T23:00:00" is not`,
	} {
		if !strings.Contains(printed, want) {
			t.Errorf("missing %q in:\n%s", want, printed)
		}
	}
	data, _ := os.ReadFile(filepath.Join(out, "functions", pollRegistryFile))
	if !strings.Contains(string(data), `"id": "g",`) || strings.Count(string(data), `"id"`) != 1 {
		t.Errorf("only the first g is kept:\n%s", data)
	}
	if _, _, err := pollBuild(t, Config{Workers: pollWorkers(), Strict: true}, nil, posts); err == nil || !strings.Contains(err.Error(), "15 poll problem(s)") {
		t.Errorf("strict build: %v", err)
	}
}

// TestPollRegistryNameTaken: a worker shipping a file of the registry's name
// is refused rather than overwritten.
func TestPollRegistryNameTaken(t *testing.T) {
	other := t.TempDir()
	if err := os.MkdirAll(filepath.Join(other, "functions"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, "functions", pollRegistryFile), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	workers := append(pollWorkers(), WorkerConfig{Name: "other", Dir: other})
	if _, _, err := pollBuild(t, Config{Workers: workers}, nil, nil); err == nil || !strings.Contains(err.Error(), "poll registry") {
		t.Errorf("err = %v", err)
	}
}

// TestPollRegistryUnwritable: an output that cannot take the file fails the
// build with the reason.
func TestPollRegistryUnwritable(t *testing.T) {
	workers := []modules.Worker{{Key: "worker", Dir: filepath.Join(templates, "poll")}}
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	taken := t.TempDir() // the registry's path is a directory
	if err := os.MkdirAll(filepath.Join(taken, "functions", pollRegistryFile), 0o750); err != nil {
		t.Fatal(err)
	}
	for _, out := range []string{file, taken} {
		g := &Generator{config: Config{OutputDir: out, Quiet: true}, siteData: &models.SiteData{}}
		if err := g.writePollRegistry(workers, nil); err == nil || !strings.Contains(err.Error(), "poll registry") {
			t.Errorf("%s: err = %v", out, err)
		}
	}
}

// TestPollClosesFromATimestamp: a front matter format that hands over a parsed
// time (TOML, a YAML tag) gives the same UTC string as the text form.
func TestPollClosesFromATimestamp(t *testing.T) {
	at := time.Date(2027, 1, 4, 0, 30, 0, 0, time.FixedZone("CET", 3600))
	if got, problem := pollCloses(at); got != "2027-01-03T23:30:00Z" || problem != "" {
		t.Errorf("pollCloses = %q, %q", got, problem)
	}
}

// TestPollRegistryAfterABrokenModulesList: the module registry's error stops
// the build before the poll registry is written.
func TestPollRegistryAfterABrokenModulesList(t *testing.T) {
	cfg := Config{Workers: pollWorkers(), Modules: []modules.Ref{{ID: "x", URL: "https://example.com/x"}}}
	out, _, err := pollBuild(t, cfg, nil, nil)
	if err == nil {
		t.Fatal("a modules: entry off this host is an error")
	}
	if _, err := os.Stat(filepath.Join(out, "functions", pollRegistryFile)); !os.IsNotExist(err) {
		t.Errorf("registry written after the error (%v)", err)
	}
}
