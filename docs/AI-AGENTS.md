# Markdown for agents & AI search

SSG is Markdown-native, so it can hand language models and AI crawlers the
*authored Markdown* of every page instead of making them parse rendered HTML.
This guide covers the flags that do it and how they map to Google and ChatGPT.

## `markdown_publish`

```yaml
markdown_publish: true
```

With this on, every page is published a second time as clean Markdown:

- **`/<page>/index.md`** — next to `index.html`, so `https://site/guide/index.md`
  serves the Markdown.
- **`/<page>.md`** — the flat sibling, for agents that append `.md` to a clean
  URL (`https://site/guide.md`).
- A **`<head>` discovery link** on every page:
  `<link rel="alternate" type="text/markdown" href="index.md">`.
- A root **`llms.txt`** index listing every page and pointing at its Markdown
  copy (the [llms.txt](https://llmstxt.org) convention).

Pages the site keeps out of search are left out of all four. That means
`robots: noindex`, `sitemap: no`, redirects and the 404 page, the same rule as
the sitemap (1.9.0). Agents are not sent where crawlers were told not to go.
`llms.txt` also reads the rendered HTML, as the sitemap does: a page that only
its theme marks `noindex` is not listed there either, though its copy is
written.

### The `llms.txt` header (#498)

`llms.txt` opens with an H1 (the site's name), a one-line blockquote (what the
site is), optional free Markdown, and then one list per kind of page. Agents
read the summary first and often quote it, so the header is configurable:

```yaml
llms_txt:
  title: "Sample Shop"        # default: the site title, then the domain
  summary: "Plain description of the shop."  # default: the site description
  details: |                  # optional, written as-is after the summary
    Services: ...
  sections:
    page: "Services"          # default "Documentation"
    post: "News"              # default "Posts"
```

With no `llms_txt:` block the H1 is the site `title` and the blockquote the
site `description` (from the config, otherwise from `metadata.json`). Only when
those are empty does it fall back to the domain and the sentence "Markdown
copies of every page, for language models and agents." Title and summary are
single lines: line breaks collapse to a space. `details` is not touched. Before
1.9.22 the header was always the domain and that sentence.

**Which copy is canonical.** The two files hold the same bytes. `llms.txt`, the
`<head>` link and `outputs.markdown` in `site-graph.json` all point at the
directory form, `/<page>/index.md`. The flat `/<page>.md` exists only so that a
URL typed without its trailing slash still finds the Markdown. It has no switch
of its own: it is written whenever the directory copy is, except for the site
root, which has no slug to hang it on.

The published copy is the Markdown you wrote — an H1 title followed by the body
— not an HTML→Markdown round-trip, so nothing is lost or re-guessed. Listing
pages (the home page, archives) carry no source Markdown and are skipped.

## `webmcp`

```yaml
webmcp: true
```

`markdown_publish` hands an agent the site's *text*. WebMCP hands it the site's
*tools*: the built pages declare callable functions through the browser's
[`navigator.modelContext`](https://github.com/webmachinelearning/webmcp) API, so
an agent that opens the site can ask it questions instead of scraping the DOM.

**This is not `ssg mcp`.** The two are easy to confuse and share nothing but a
name:

| | `ssg mcp` | `webmcp` |
|---|---|---|
| Runs | on the author's machine | in the visitor's browser |
| Serves | the author's assistant | the visitor's agent |
| Can | write files, run git | read what the site already publishes |
| Lives | while you are writing | on the deployed site, forever |

### The tools

Four, registered on every page the build writes — posts, pages, archives,
taxonomy listings, the home page and `404.html`:

| Tool | Answers |
|---|---|
| `searchPosts(query, limit)` | Matching titles, URLs and excerpts, ranked |
| `listByTag(tag)` | Every document carrying that tag |
| `getDocument(url)` | One document's title, excerpt, tags, language and text |
| `navigate(url)` | Opens one of **this site's own** documents |

On a site with `api_docs` ([API_DOCS.md](API_DOCS.md)) two more are registered,
answering from `api.json` (fetched on first call, like the index):

| Tool | Answers |
|---|---|
| `findSymbol(query, limit)` | Documented code symbols whose name contains `query` (default 20) |
| `getSymbol(id)` | One symbol by id: signatures, types, documentation; members as a list |

`navigate` refuses any URL not in the site's own index. An agent can move a
reader around the site it is already on and nowhere else.

### What it costs a visitor without an agent

Nothing measurable. The script is a few kilobytes inline, and it does two
things: check whether `navigator.modelContext` exists, and stop if it does not.
The search index is fetched on the **first tool call**, never at page load — a
reader who has no agent never requests it.

### It brings its own data

The tools answer from `search-index.json`, so `webmcp: true` turns
`search_index` on. Four tools that all throw on first call is worse than no
tools, and that is what shipping the script alone would produce. With `i18n`
enabled each language gets its own index and each page reads the one in its own
language.

### Draft status, and what follows from it

WebMCP is a **W3C Community Group Draft**, not a Recommendation. Chrome
implements `navigator.modelContext`; other engines are engaged in the spec work
without shipped support. So:

- The feature is **off unless you ask for it**, and a site that does not ask is
  unchanged byte for byte.
- The script **feature-detects and exits** where the API is absent, which is
  most visits today. It registers nothing, fetches nothing and touches no DOM.
- A theme that ships its **own** registration keeps it — SSG detects one and
  leaves the document alone rather than registering a second set.

If the API changes shape, the switch is what keeps that from becoming your
problem: turn it off and the site is what it was.

## `components.json`

A site with typed content components publishes its contract at the root:

```json
{
  "schema": 1,
  "components": [
    { "name": "youtube",
      "description": "Embed a video from a privacy-friendly host.",
      "example": "{{< youtube id=\"…\" >}}",
      "props": [
        { "name": "id", "type": "string", "required": true, "description": "The video id." },
        { "name": "ratio", "type": "string", "default": "16x9", "enum": ["16x9", "4x3"] }
      ] }
  ]
}
```

This is the difference between an agent that can write content for a site and
one that can only write prose. Without it, a model generating a page either
avoids the site's own components or invents attributes for them, and nobody
notices until a reader does. With it, the contract is explicit — the types, what
is required, what values an enum allows — and a call that gets it wrong is
caught by the build rather than by a proofreader.

The `example` is the shortest call that would validate: something to copy, not a
grammar to infer. Read it before generating a call; see
[COMPONENTS.md](COMPONENTS.md) for the whole feature.

## `site_graph`

```yaml
site_graph: true
```

`markdown_publish` hands an agent the site's *text*. `site_graph` hands it the
site's *shape*: one JSON document describing every page, section, taxonomy,
link and redirect the build produced, stamped with the build that produced it.

```json
{
  "schema": 1,
  "build": { "version": "1.8.60", "time": "2026-09-10T12:00:00Z", "hash": "3f9c…" },
  "domain": "example.com",
  "pages":      [ { "url": "/blog/hello/", "type": "post", "title": "Hello", "canonical": "https://example.com/blog/hello/",
                    "components": ["youtube"], "relations": [{ "name": "see_also", "url": "/about/" }],
                    "tags": ["go"], "categories": ["News"], "translations": [{ "lang": "pl", "url": "/pl/blog/czesc/" }],
                    "outputs": { "html": "/blog/hello/", "markdown": "https://example.com/blog/hello/index.md" } } ],
  "sections":   [ { "path": "/tag/go/", "kind": "tag", "title": "go" } ],
  "taxonomies": [ { "name": "tag", "path": "tag", "terms": [ { "name": "go", "slug": "go", "url": "/tag/go/", "count": 4 } ] } ],
  "links":      [ { "from": "/blog/hello/", "to": "/about/", "kind": "page" } ],
  "redirects":  [ { "from": "/old", "to": "/blog/hello/", "status": 301 } ]
}
```

Why it exists: an agent working on a site otherwise learns what the site
contains by listing directories and reading files, re-deriving what the build
already knew. The build computes every one of these facts — the link checker
alone parses every output page and extracts every reference, then discards the
result once it has validated it. The graph keeps them.

**One model, several views.** `routes.json` and `llms.txt` are now generated
*from* the same in-memory graph, whether or not `site_graph` is on — so the
manifests cannot drift from each other, and their bytes did not change when
the source of truth moved (the golden corpora are the proof). `search-index.json`
stays a text index; its metadata agrees with the graph, its text is its own.

**Which pages.** `pages` lists the site's content, by the sitemap's rule: the
404 page, `robots: noindex` (in front matter or in the rendered HTML),
`sitemap: no` and redirect pages are left out, as they are from `sitemap.xml`
and `llms.txt`. Links *from* such a page still appear under `links`, because
the file is published; `routes.json` still lists the route.

**What is in it, and what is not.** Everything in the artifact is something the
published HTML already reveals. What a page was rendered *from* — its source
file, its template — is the project's structure rather than the site's content,
and is not published here (it still appears in `routes.json`, which has always
carried it).

**`build`** is how a reader tells fresh from stale. `hash` covers the content,
not the clock: the same site built twice hashes equal, a changed site does not.

**Scale.** Above 10,000 pages the file becomes an index and the page and link
records move to JSON Lines under `site-graph/`, so a consumer can stream one
shard rather than load fifty thousand records to find one.

### Asking the graph over MCP

`ssg mcp` gains a **site** section when it knows the output directory — six
read-only tools that answer from the last build's graph and name the `build`
they answer from, plus one that answers from the dependency graph:

| Tool | Answers |
|---|---|
| `site_pages` | every page, filterable by `type` and `lang`, paged with `limit`/`offset` |
| `site_page` | one page in full, with every link out of it and into it |
| `site_links` | the link graph, filterable by `from`, `to` and `kind` (page, asset, external) |
| `site_taxonomies` | every taxonomy with its terms, archive URLs and counts |
| `site_redirects` | every rule the host will apply |
| `site_components` | which pages use which component — ask before changing one |
| `site_dependencies` | what a page was built from, or what editing a file rebuilds |

"Which pages link to `/pricing/`?" is one call rather than a grep across the
output. "What breaks if I change this partial?" is `site_dependencies`, which
reads `.ssg-cache/graph/` rather than the published artifact: what rendered a
page is the shape of the project, not of the site, so it is not published. The tools are read-only by design: the graph is a model of the site,
not a CMS, and mutation stays with the file-shaped tools that know how.

## `clean_special_chars`

```yaml
clean_special_chars: true
```

AI tools routinely emit "smart" Unicode — curly quotes, en/em dashes, ellipsis
characters, non-breaking and zero-width spaces. This normalises them to plain
ASCII across **all** rendered content (HTML, the published Markdown, feeds and
the search index).

It targets a fixed Western-punctuation allowlist only. **Chinese, Japanese and
Korean text — and CJK's own full-width punctuation (、。（）) — pass through
untouched**, as does every other script. Off by default, because many themes use
this typography deliberately; enable it where the content is known to carry AI
artefacts.

## `output_encoding`

```yaml
output_encoding: utf-8            # utf-8 (default) | utf-16le | utf-16be
output_encoding_sections:        # optional per-section overrides
  legacy: utf-16le
```

Selects the encoding of the text output (HTML pages, published Markdown,
`llms.txt`). UTF-16 output carries a byte-order mark and the HTML `<meta charset>`
is kept in step. Overrides are keyed by content section using the same
longest-prefix rule as `schema_defaults` (`home` is the site root).

Every option is Unicode, so **Chinese/Japanese/Korean and all other scripts
round-trip losslessly** in UTF-8 and UTF-16 alike. Sitemaps, feeds and JSON stay
UTF-8 — their formats standardise on it or carry their own encoding declaration.

## `robots_rules`

```yaml
robots_rules:
  - { user_agent: "*",            allow: ["/"] }
  - { user_agent: GPTBot,         allow: ["/"] }
  - { user_agent: OAI-SearchBot,  allow: ["/"] }
  - { user_agent: Google-Extended, allow: ["/"] }
```

Replaces the default permissive `robots.txt` (`User-agent: * / Allow: /`) with
explicit per-crawler directives, so you can state your policy for AI and search
crawlers. The `Sitemap:` line is always appended. Empty keeps the allow-all
default — SSG never blocks a crawler unless you ask it to.

## Agents that edit the site

Everything above is about agents that *read* a site. Agents that change it
use MCP: `ssg mcp` on a checkout ([MCP.md](MCP.md)), or, on a deployed site
with the optional `editor-ui` and `designer-ui` workers, the remote endpoints
`/editor/mcp` and `/designer/mcp`. Those commit to the site's repository on
each call and accept an `auth` service token exchanged for a 10-minute access
token, so the token's permissions are the only limit on what the agent
publishes ([MCP.md](MCP.md#on-a-deployed-site-the-editor-ui-and-designer-ui-endpoints),
[EDITOR-API.md](EDITOR-API.md)). Articles the agent reads are data written
by people: a model can still be talked into acting on text in them.

## Compatibility: Google vs ChatGPT

The two treat this differently, and the guidance is not the same:

| | Google Search (AI Overviews / AI Mode) | ChatGPT Search & other LLMs |
|---|---|---|
| Reads `llms.txt` / Markdown alternates | **No** — ignored; reads standard HTML | **Yes** — consumes Markdown directly |
| What earns eligibility | Standard indexing + snippet eligibility | Crawlable content it can fetch and read |
| Structured data | Helpful for rich results, **not** an AI lever | Helps disambiguation |

**For Google**, there is no special "AI SEO": ship solid, crawlable, standard
HTML. SSG already covers that surface — `seo` (OpenGraph/Twitter/JSON-LD),
`schema`/`schema_defaults`, canonical tags, `sitemap`, `check_meta`,
`check_images`, `check_orphans`, `hreflang`/i18n, `lastmod_from_git`. `llms.txt`
and Markdown alternates do **not** affect Google ranking (it ignores them).

**For ChatGPT Search and other Markdown-reading agents**, `markdown_publish`
(with `clean_special_chars`) is exactly what helps: they get the clean authored
Markdown and the `llms.txt` index. Keep `robots_rules` from blocking `GPTBot` /
`OAI-SearchBot` (the default allow-all already doesn't).

In short: **standard SEO flags for Google, `markdown_publish` for the LLMs, and
`robots_rules` to state the policy for both.**
