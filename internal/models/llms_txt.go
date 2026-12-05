package models

// LLMsTxt is the `llms_txt:` block: what the header of llms.txt says (#498).
// Every field is optional; an empty one falls back to the site's own title and
// description, then to the built-in wording.
type LLMsTxt struct {
	// Title is the H1: the site's name. Default: the site title, then the domain.
	Title string `yaml:"title" toml:"title" json:"title"`
	// Summary is the blockquote under it. Default: the site description, then a
	// sentence about the Markdown copies.
	Summary string `yaml:"summary" toml:"summary" json:"summary"`
	// Details is free Markdown written as-is after the summary.
	Details string `yaml:"details" toml:"details" json:"details"`
	// Sections renames the headings the pages are listed under.
	Sections LLMsTxtSections `yaml:"sections" toml:"sections" json:"sections"`
}

// LLMsTxtSections names the llms.txt headings by page type (#498).
type LLMsTxtSections struct {
	// Page heads the pages; default "Documentation".
	Page string `yaml:"page" toml:"page" json:"page"`
	// Post heads the posts; default "Posts".
	Post string `yaml:"post" toml:"post" json:"post"`
}
