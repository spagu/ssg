package generator

// The poll registry (#520): when one of the site's workers is the `poll`
// worker, the build writes the polls its pages declare to
// functions/_ssg-polls.json, which wrangler bundles into the poll function
// and never uploads as a static asset. The same mechanism as the module
// registry (modules_registry.go). Without a poll worker nothing is written,
// so such a build is byte for byte what it was before.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spagu/ssg/internal/models"
	"github.com/spagu/ssg/internal/modules"
)

const (
	// pollWorkerID is the id in the poll template's module.json.
	pollWorkerID = "poll"
	// pollRegistryFile is the registry's name inside the output's functions/
	// tree; functions/api/poll/_registry.ts imports it from there.
	pollRegistryFile = "_ssg-polls.json"
	// pollRegistryFormat is the document's version; the worker refuses a
	// newer one.
	pollRegistryFormat = 1
)

// pollRegistry is the document the worker reads.
type pollRegistry struct {
	Format int         `json:"format"`
	Polls  []pollEntry `json:"polls"`
}

// writeWorkerRegistries writes what the build feeds to workers: the module
// registry for core, the poll registry for poll.
func (g *Generator) writeWorkerRegistries(workers []modules.Worker, seen map[string]string) error {
	if err := g.writeModuleRegistry(workers, seen); err != nil {
		return err
	}
	return g.writePollRegistry(workers, seen)
}

// writePollRegistry writes functions/_ssg-polls.json when a poll worker is
// among workers, reporting problems in the pages' `poll:` blocks as warnings
// (errors in a strict build). A site with the worker and no poll yet gets an
// empty registry, so the endpoint says unknown_poll rather than
// not_configured.
func (g *Generator) writePollRegistry(workers []modules.Worker, seen map[string]string) error {
	poll := false
	for _, w := range workers {
		poll = poll || modules.HasID(w.Dir, pollWorkerID)
	}
	if !poll {
		return nil
	}
	key := "functions/" + pollRegistryFile
	if other, ok := seen[key]; ok {
		return fmt.Errorf("worker %s provides %s, a name the build writes the poll registry to — rename that file", other, key)
	}
	polls, findings := collectPolls(g.pollSources())
	if err := g.report(findings, g.resolveMode("warn"), "poll", "polls valid", "%d poll problem(s)"); err != nil {
		return err
	}
	data, _ := json.MarshalIndent(pollRegistry{Format: pollRegistryFormat, Polls: polls}, "", "  ") // strings and ints: cannot fail
	path := filepath.Join(g.config.OutputDir, filepath.FromSlash(key))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil { // #nosec G301 -- the site output, deployed as is
		return fmt.Errorf("poll registry: %w", err)
	}
	// #nosec G306 -- read by wrangler when it bundles the poll function
	if err := os.WriteFile(path, append(data, '\n'), 0644); err != nil {
		return fmt.Errorf("poll registry: %w", err)
	}
	g.log(fmt.Sprintf("   🗳️  poll registry → %s (%d poll(s))", key, len(polls)))
	return nil
}

// pollSources lists the `poll:` blocks of every page and post, labelled with
// the file each came from (or its slug, for content from elsewhere).
func (g *Generator) pollSources() []pollSource {
	var out []pollSource
	for _, list := range [][]models.Page{g.siteData.Pages, g.siteData.Posts} {
		for _, p := range list {
			raw, ok := p.Extra["poll"]
			if !ok {
				continue
			}
			file := pageSourcePath(p)
			if file == "" {
				file = "slug " + p.Slug
			}
			out = append(out, pollSource{file: file, poll: raw})
		}
	}
	return out
}
