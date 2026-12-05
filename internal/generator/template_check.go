package generator

import (
	"fmt"
	"sort"
	"strings"
)

// templateCheckMode resolves check_templates (#487): warn by default, which
// keeps what a site already relied on (a failing page is reported and the
// build goes on); "off" silences the report; "strict" fails the build. The
// global --strict wins like it does for every check.
func (g *Generator) templateCheckMode() string {
	switch g.config.CheckTemplates {
	case "":
		return g.resolveMode("warn")
	case "off":
		return g.resolveMode("")
	}
	return g.resolveMode(g.config.CheckTemplates)
}

// resetRenderFailures starts a build with no recorded failures (#487).
func (g *Generator) resetRenderFailures() {
	g.renderFailMu.Lock()
	g.renderFailures = nil
	g.renderFailMu.Unlock()
}

// recordRenderFailure notes a page or post that did not render. It is called
// from the render worker pool. A broken page is never written in any mode;
// "warn" prints the warning as it happens, "strict" holds it for the one
// error that lists every failure, "off" keeps it silent (#487).
func (g *Generator) recordRenderFailure(kind, slug string, err error) {
	msg := fmt.Sprintf("%s %s: %v", kind, slug, err)
	g.renderFailMu.Lock()
	g.renderFailures = append(g.renderFailures, msg)
	g.renderFailMu.Unlock()
	if g.templateCheckMode() == "warn" {
		fmt.Printf("   ⚠️  Warning: failed to generate %s\n", msg)
	}
}

// finishRender closes the render phase: under strict it returns one error
// naming every page and post that failed, so an author fixes them in one
// pass; otherwise it hands the messages to OnTemplateErrors (#487).
func (g *Generator) finishRender() error {
	g.renderFailMu.Lock()
	failed := append([]string(nil), g.renderFailures...)
	g.renderFailMu.Unlock()
	mode := g.templateCheckMode()
	if len(failed) == 0 || mode == "" {
		return nil
	}
	sort.Strings(failed)
	if mode == "strict" {
		return fmt.Errorf("%d page(s) failed to render (check_templates: strict):\n  - %s",
			len(failed), strings.Join(failed, "\n  - "))
	}
	if g.config.OnTemplateErrors != nil {
		g.config.OnTemplateErrors(failed)
	}
	return nil
}
