package generator

import (
	"strings"
)

// Built-in llms.txt wording, used when neither the config nor the site's
// metadata says anything (#498).
const (
	llmsDefaultSummary     = "Markdown copies of every page, for language models and agents."
	llmsDefaultPageSection = "Documentation"
	llmsDefaultPostSection = "Posts"
)

// firstLine returns the first value that is not blank, collapsed to one line:
// every run of whitespace, newlines included, becomes a single space, because a
// title or summary must stay on one line of llms.txt (#498).
func firstLine(values ...string) string {
	for _, v := range values {
		if l := strings.Join(strings.Fields(v), " "); l != "" {
			return l
		}
	}
	return ""
}

// llmsHeader renders the top of llms.txt: the H1, the blockquote summary and
// the optional free Markdown details (#498).
func (g *Generator) llmsHeader() string {
	cfg := g.config.LLMsTxt
	var siteTitle, siteDescription string
	if g.siteData != nil {
		siteTitle, siteDescription = g.siteData.Title, g.siteData.Description
	}
	var b strings.Builder
	b.WriteString("# " + firstLine(cfg.Title, siteTitle, g.config.Domain) + "\n\n")
	b.WriteString("> " + firstLine(cfg.Summary, siteDescription, llmsDefaultSummary) + "\n")
	if details := strings.TrimSpace(cfg.Details); details != "" {
		b.WriteString("\n" + details + "\n")
	}
	return b.String()
}
