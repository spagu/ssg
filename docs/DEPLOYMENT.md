# Deployment guide

SSG can package a generated site, publish it directly, or run as a GitHub
Action. Deployment always happens after generation and enabled post-processing,
so providers receive the final output tree.

## The 404 page

Static hosts answer an unmatched path by falling back to the site's
`index.html` — with a `200` — unless the output contains a `404.html`. Every
dead URL then looks to a crawler like another live copy of the home page, which
is why SSG generates a minimal `404.html` when the site does not provide one.

To own it, add a page slugged `404`; it renders to `/404.html` and takes
precedence. To suppress it entirely, set `not_found_off: true`.

That page is the error page, not content: it is never listed in `sitemap.xml`,
whatever its `robots:` says (#333). Listing it advertised a URL that Cloudflare
Pages redirects (`/404.html` → `/404`) to a `200` "not found" page, which
Search Console reports as a soft 404. A theme can test `.Page.IsNotFound` to
mark it `noindex` and leave out canonical, hreflang and `og:url`; with
`seo: true` the injected block already does.
It is left out of `llms.txt` and `site-graph.json` by the same rule (#433);
`routes.json` still lists the route.

The preview behaves like such a host (#432): `ssg --http` answers a path it has
no file for with status `404` and the body of `404.html` (`text/html`), HEAD
included. Under `base_path` that is the site's own page for any missing path
inside the prefix; a path outside it gets the plain-text `404 page not found`,
as it does when the output has no `404.html`.

## Production build

A conservative production command is:

```bash
ssg my-blog simple example.com \
  --clean --minify-all --fingerprint --check-links=strict
```

Review `output/` locally before enabling native deployment. Deployment does not
replace validation of provider configuration, redirects, custom domains or DNS.

## Archives

Archives are written beside the project using the configured domain as their
base filename:

| Configuration | CLI | Output |
|---|---|---|
| `zip: true` | `--zip` | `<domain>.zip` |
| `targz: true` | `--targz` | `<domain>.tar.gz` |
| `tarxz: true` | `--tarxz` | `<domain>.tar.xz` |

Multiple archive formats can be enabled in one build. Archives contain the
output tree and can be uploaded manually to any static host.

## Build cache in CI

Every SSG disk cache lives under one root, `.ssg-cache/` — processed images,
external-source payloads, AI answers and articles read aloud (`tts`). Persisting
that directory between CI runs skips WebP/AVIF reconversion, re-fetching remote
data inside its TTL, re-querying AI models and re-sending every article to a
paid text-to-speech API ([docs/AUDIO.md](AUDIO.md)). With GitHub Actions this is one step, no SSG
configuration at all:

```yaml
- uses: actions/cache@v4
  with:
    path: .ssg-cache
    key: ssg-cache-${{ runner.os }}-${{ hashFiles('content/**', '.ssg.yaml') }}
    restore-keys: ssg-cache-${{ runner.os }}-
```

Entries are content-addressed, so a stale restore is harmless — anything
outdated is simply not referenced, and `ssg cache gc` (or a build with
`--images-gc`) reclaims it. Inspect what the cache holds with
`ssg cache stats`; start fresh with `ssg cache clean`.

## Native deployment model

```yaml
deploy: cloudflare
deploy_project: my-site
deploy_branch: main
deploy_target: ""
```

Equivalent CLI flags are `--deploy`, `--deploy-project`, `--deploy-branch` and
`--deploy-target`.

Secrets are read from environment variables. Do not put tokens, passwords or
private keys in `.ssg.yaml`, Markdown content, command history or a committed
workflow.

| Provider | `deploy` value | Project | Target | Credentials |
|---|---|---|---|---|
| Cloudflare Pages | `cloudflare` | Pages project name | — | `CLOUDFLARE_API_TOKEN`, `CLOUDFLARE_ACCOUNT_ID` |
| GitHub Pages | `github-pages` | — | Git remote; defaults to `origin` | `GITHUB_TOKEN` for HTTPS or normal Git/SSH credentials |
| Netlify | `netlify` | Site ID | — | `NETLIFY_AUTH_TOKEN` |
| Vercel | `vercel` | Project ID/name | — | `VERCEL_TOKEN`; optional `VERCEL_ORG_ID` |
| FTP | `ftp` | — | `ftp://[user@]host[:port]/path` | `FTP_USERNAME`, `FTP_PASSWORD` |
| SFTP | `sftp` | — | `sftp://[user@]host[:port]/path` | SSH environment described below |

Accepted aliases include `cloudflare-pages`, `github`, `gh-pages` and `ssh`,
but canonical names are recommended in durable configuration.

## Cloudflare Pages

Create the Pages project first and use an API token with permission to edit it:

```bash
export CLOUDFLARE_API_TOKEN=...
export CLOUDFLARE_ACCOUNT_ID=...

ssg my-blog simple example.com \
  --deploy=cloudflare \
  --deploy-project=my-site
```

`--deploy-branch` optionally selects the Pages branch. SSG uses Cloudflare's
Direct Upload API, hashes the output manifest and uploads the required files; it
does not require Wrangler. The exception is an output with a `functions/` tree
(a `worker:`/`workers:` entry in `mode: functions`): Direct Upload cannot compile
Pages Functions, so SSG runs `npx wrangler pages deploy` from the output
directory instead, which needs Node.js. A worker in `mode: assets` adds only
its `public/` files and keeps the Direct Upload path — see [WORKERS-DEPLOYMENT.md](WORKERS-DEPLOYMENT.md#deploy).

### Generated `_headers` and `_redirects`

**Every build** writes `_headers` and `_redirects` into the output directory,
whether or not you deploy to Cloudflare Pages. Cloudflare Pages and Netlify
apply them verbatim, so their content is the site's security and caching policy,
and worth knowing before a page appears to go stale. Every other host (GitHub
Pages, S3, nginx) serves them as ordinary files anyone can fetch;
`host_files: false` (1.8.64+) stops writing them. Alias stub pages, which carry
the redirects there, are still written.

When several blocks match one URL and set the same header, Cloudflare **joins**
the values with `, ` rather than taking the first. A line `! Name` in a block
removes that header as set by the other matching blocks. The HTML blocks below
start with `! Cache-Control`: without it a page at `/media/` matched `/media/*`
as well and was sent both the one-year and the revalidate policy, joined. With
`deploy: netlify` the `!` lines are left out, since Netlify has no such syntax.
The preview (`ssg --http`) applies the file the same way.

Security headers, applied to `/*`:

| Header | Value |
|---|---|
| `X-Content-Type-Options` | `nosniff` |
| `X-Frame-Options` | `DENY` |
| `X-XSS-Protection` | `1; mode=block` |
| `Referrer-Policy` | `strict-origin-when-cross-origin` |
| `Permissions-Policy` | `geolocation=(self), microphone=(self), camera=(self)` |

`Permissions-Policy` allows the site's own origin and nothing else: framed
third-party content cannot ask for the location, microphone or camera, and the
site's own pages can, with the browser's prompt. Before 1.8.62 the lists were
empty, which disabled those APIs for the site itself — a page calling
`navigator.geolocation` was refused with no prompt, in `ssg --http` and in
production alike. A site that uses none of them and wants them off everywhere
sets `Permissions-Policy: "geolocation=(), microphone=(), camera=()"`.

Cache policy:

| Path | `Cache-Control` |
|---|---|
| `/css/*`, `/js/*`, `/images/*`, `/media/*` | `public, max-age=31536000, immutable` |
| `/*.html`, `/*/` and `/` | `public, max-age=0, must-revalidate` |

The one-year `immutable` on assets assumes their filenames change when their
contents do. That is exactly what `--fingerprint` and the image pipeline's
content-addressed names guarantee. **Without fingerprinting, a CSS or JS file
edited in place keeps its name and can be served from a browser cache for a
year** — enable `fingerprint: true` for any site that deploys more than once.
It is the only change that works on every host and CDN. The build prints a
warning while the immutable default is written for `/css/*` or `/js/*` and
`fingerprint` is off.

A `headers:` override of `Cache-Control` on those paths (below) changes what the
origin sends, but not necessarily what the browser receives. A proxied
Cloudflare zone applies its Browser Cache TTL to cached static files (CSS, JS,
images) and raises any shorter `max-age` to that value, so the override reaches
browsers only when the zone's Browser Cache TTL is set to "Respect Existing
Headers". HTML is not cached by default and is unaffected.

Pages are matched by the path a visitor requests, so the HTML rule comes in
three shapes: `/*.html` for `page_format: flat`, `/*/` for
`page_format: directory` (where `/blog/` is requested, never
`/blog/index.html`), and the bare `/` for the front page. Before 1.8.63 only
`/*.html` and `/` were written, which on a directory site covered the front page
alone and left every other page to whatever the platform or zone defaulted to.
The value is `max-age=0, must-revalidate` because a deploy is atomic: a cached
page is only worth a conditional request, and anything longer keeps a
correction or a withdrawn page in front of readers for that long.

**Taking a page down is two steps.** A build without the page and a deploy
removes it from the site; it does not remove copies already cached. If the zone
has a Cache Rule or an Edge Cache TTL for HTML (a `s-maxage` in the response
that `_headers` never wrote is the sign), the old page keeps answering `200`
until that TTL runs out. Purge the URL after the deploy — in Cloudflare,
*Caching → Configuration → Purge Cache → Custom Purge* — and check it with a
plain request, not one with a cache-busting query string, which bypasses the
very cache you are checking.

None of this applies while a preview is running. `--watch --http` and
`ssg mcp --http` serve **every** response `Cache-Control: no-cache` and drop the
browser's `If-None-Match` / `If-Modified-Since`, so a rebuilt stylesheet is on
screen after a reload instead of an hour (or a year) later (#185). It is the one
mode where a cache only costs: the file is regenerated seconds after it is
fetched. `no-cache` still permits storing and revalidating — the preview answers
`304` for anything genuinely unchanged.

`_redirects` is generated from two sources (GO-063):

- the `redirects:` config section — explicit rules; and
- frontmatter `aliases:`, emitted as `301`s.

Rules accept exact paths, `/old/*` splats (`:splat` in the destination) and the
status codes `301`, `302`, `307`, `308` and `410`. Exact redirect **chains are
flattened** at build time — `A → B → C` is written as `A → C` and `B → C`, so a
visitor never takes more than one hop (the chained-redirect SEO penalty). By
default each alias also writes a client-side meta-refresh stub page as a
fallback for non-Cloudflare hosts; `alias_stubs: false` keeps only the
`_redirects` entries.

```yaml
redirects:
  - from: /old-pricing
    to: /pricing
    # status defaults to 301
  - from: /blog/*
    to: /articles/:splat
    status: 301
  - from: /discontinued
    to: /
    status: 410
```

Netlify uses the identical `_redirects` format, so the same file works there
unchanged. Vercel needs a `vercel.json` you provide yourself; SSG does not
generate one.

#### The built-in server serves both files

Since 1.8.47, the preview server (`ssg --http`, also under `--watch` and
`ssg mcp --http`) reads `<output>/_redirects` and `<output>/_headers` and
answers with them, re-reading both after every rebuild.
So a redirect can be checked before it is published — which matters most where
it is easiest to get wrong: after a migration, where every rule is a URL
somebody else published, and where a site whose redirects are all broken looks
perfect from the inside.

Nothing new is declared for this. The files are already written on every build;
the server simply reads what is there, the same way `endpoints:` are served from
the same declaration the platform compiles.

**The semantics are Cloudflare Pages'**, because that is what generation targets
first:

- **Redirect rules are evaluated before static assets**, so a rule shadows a
  file sitting at the same path.
- Within the file, **order is honoured and the first match wins** — also
  Netlify's rule. The generator already emits exact rules before wildcard ones
  so a wildcard cannot swallow the specific rules beneath it.
- Exact paths, `/old/*` splats with `:splat`, `:placeholder` segments,
  and `301` / `302` / `303` / `307` / `308` / `410`. A `410` answers `410` with
  no `Location`.
- A `!` force marker parses and is accepted. Under these semantics everything
  shadows already, so it changes nothing locally.
- **A malformed line is skipped with one warning naming it** and the rest of the
  file stays live. A file the build wrote must never be a file the server
  refuses to start over.

For `_headers`, a response whose path matches a pattern gets that block's
headers, first matching value winning per header name — Cloudflare's rule, which
is why the block order in the generated file is deliberate. **The file wins over
the server's own security headers**: that is what the deployed site would serve,
and a preview whose headers differ from production is the gap this closes.

One consequence worth stating: the preview now sends the default `_headers`
HTML policy too (`public, max-age=0, must-revalidate` since 1.8.63; an hour
before it). Pages carrying the live-reload
script are exempted — a reload served from the cache would show the previous
build.

Request order in the built-in server is: `endpoints:` → `_redirects` →
`_headers` → the static tree.

**Importing an existing rule set.** `ssg import redirects` turns a JS
`redirects()` array (as some frameworks export in their config) into the
`redirects:` block above:

```sh
# reliable: from a JSON dump of the array
node -e "import('./next.config.js').then(async c => console.log(JSON.stringify(await c.default.redirects())))" > redirects.json
ssg import redirects --from-json redirects.json

# or parse the config file heuristically
ssg import redirects next.config.ts
```

Entries it cannot translate (conditional `has`/`missing`, template-literal
paths, regex-constrained params) are reported on stderr, never silently
dropped — Cloudflare's `_redirects` cannot express them anyway.

#### Overriding `_headers`

The `headers:` config section overrides or extends the generated blocks per
path pattern. This is what it does, exactly:

- A pattern that matches a built-in block (`/*`, `/css/*`, `/js/*`,
  `/images/*`, `/media/*`, `/*.html`, `/*/`, `/`) is **merged into it**, header
  by header, for every pattern alike — nothing replaces a block. The headers you
  do not mention keep their defaults, so changing one policy does not mean
  restating the others.
- A header you name takes your value over the default of the same name. Names
  match case-insensitively, as HTTP matches them, so `x-frame-options` replaces
  `X-Frame-Options`; your spelling is the one written.
- A header the block lacks is added after the defaults.
- A header whose value is `null` (YAML `~` or `null`, JSON `null`) or `""` is
  **omitted** from the block, whether it is a default or anything else for that
  pattern. TOML has no null: use `""`. A `"! Name"` entry (Cloudflare's detach
  line) is written as is.
- A pattern left with no header writes no block.
- Patterns that match no built-in block are appended, sorted.
- `headers_defaults_off: true` drops all built-in blocks; only your `headers:`
  entries are written.

If the host adds its own `X-Frame-Options`, omit the default so the response
carries one value (#502).

```yaml
headers:
  /*:
    Content-Security-Policy: "default-src 'self'"   # added beside the defaults
    X-XSS-Protection: ""                            # omitted
    X-Frame-Options: null                           # omitted too (YAML/JSON)
  /api/*:
    Access-Control-Allow-Origin: "*"
```

Before 1.8.62 a pattern in `headers:` replaced the whole block.

With an empty `headers:` the file is byte-for-byte what SSG has always
generated.

#### Dynamic endpoints beside the static site

For payments, forms, dynamic pricing or server-side tracking, add a Cloudflare
Pages Function with the `worker:` section — see [WORKERS.md](WORKERS.md). SSG
copies the Function into the output, generates `_routes.json`, and deploys it
(via `wrangler pages deploy` for a `functions/` tree, or Direct Upload for a
prebuilt `_worker.js`).

#### A page still shows its old content

HTML is cached at the edge for an hour. After renaming a page — changing
`post_url_format`, adding a `permalinks` pattern — the **old** URL keeps
answering `200` from cache for up to that hour even though the new deployment
no longer contains it, and the new URL is live immediately. Check with
`curl -sI <url> | grep -i age` before concluding the deploy failed; purge the
cache in the Cloudflare dashboard if you cannot wait.

#### Checking which control files were applied

With `--deploy=cloudflare`, the control files `_headers`, `_redirects`,
`_routes.json` and `_worker.js` are not part of the hashed asset upload. They
are sent once more with the request that creates the deployment, read from the
**root** of the output directory (a `_headers` in a subdirectory is an ordinary
asset). For Pages to pick up `_headers` through this path, the deployment needs:

- a `_headers` at the output root, which every build writes unless
  `host_files: false` is set;
- rules whose patterns match the URLs you check: `/*` matches every path,
  `/robots.txt` only that file, and a URL scheme with a host
  (`https://example.com/*`) only that host;
- a deploy taken by the Direct Upload path. An output with a `functions/` tree
  goes through `wrangler pages deploy`, which reads the same files itself.

Since 1.9.22 each control file is sent as a multipart file part named after
itself (field `_headers`, filename `_headers`), the way `wrangler pages deploy`
sends them; earlier versions sent the text as a plain form field. Whether that
difference explains a deployment that ignored its rules (issue #492) is not
confirmed.

After a Direct Upload, ssg checks the result itself. It takes the first
`_headers` rule with a concrete path — `/*` is requested as `/`, a literal path
such as `/robots.txt` as itself; patterns with `*` elsewhere or `:placeholder`
are skipped — and the first header that rule sets, then requests that path on
the deployment URL the API returned, retrying a few times over about 15 seconds
while the deployment settles. When the header never appears it prints a
warning on stderr, also under `--quiet`:

```text
⚠️  _headers was uploaded but not applied: X-Frame-Options is missing on https://<id>.<project>.pages.dev/ (rule "/"). …
```

The check never fails the deploy, and it is skipped when the output has no
`_headers`, when no rule names a concrete path, and on the wrangler path (which
reports no URL). If the deployment cannot be reached at all, ssg says so in its
normal output instead of warning.

To check by hand, request a few paths from the deployment URL printed after
`Deployed to` and compare the response headers with the rules in the output's
`_headers`:

```bash
curl -sI https://<id>.<project>.pages.dev/ | grep -i -E 'x-frame-options|permissions-policy'
curl -sI https://<id>.<project>.pages.dev/robots.txt | grep -i x-robots-tag
```

Check `_redirects` the same way: `curl -sI <deployment-url>/old-path` should
answer with the rule's status and a `Location` header. Requesting the deployment
URL rather than a custom domain keeps another proxy or cache layer in front of
the project out of the answer.

### This project's own documentation site

`ssg.tradik.com` is built from this repository by
[`.github/workflows/docs-site.yml`](../.github/workflows/docs-site.yml) and is
a working example of everything above:

- The site has **no content tree**. `docs-site.yaml` pulls `docs/` in through
  `content_sources`, so editing a guide is the whole publishing workflow.
- It is built with the `ssg` binary **from the commit being deployed**, not the
  released action, so the site doubles as an integration test of `main` on real
  content — and so it can use configuration keys newer than the last release.
- `shortcode_errors: strict` and `--check-links=strict` gate the deploy: an
  unrenderable shortcode or a dead internal link fails the run, and SSG deploys
  only after a successful generate, so a broken page never reaches the CDN.
- `cwebp` is installed in the runner because the hero image is encoded as WebP
  (from Ubuntu, or from Google's libwebp release when the mirror is down).

Setup is two repository secrets and nothing else:

| Secret / variable | Required | Purpose |
|---|---|---|
| `CLOUDFLARE_API_TOKEN` | yes | *Cloudflare Pages: Edit*. Attaching the custom domain additionally needs *Zone:DNS:Edit* on that zone. |
| `CLOUDFLARE_ACCOUNT_ID` | yes | Account that owns the project |
| `CLOUDFLARE_PAGES_PROJECT` | no | Pages project name (default `ssg-docs`) |
| `DOCS_DOMAIN` | no | Custom domain (default `ssg.tradik.com`) |

The workflow creates the Pages project and attaches the custom domain on its
first run, and leaves both alone afterwards — there is nothing to click in the
dashboard. Domain attachment is deliberately non-fatal: the deployment is
already live on `<project>.pages.dev` by then, and the usual failure is a token
without `Zone:DNS:Edit`, which is a permissions decision rather than a build
problem. The job summary says which of the two happened.

A pull request runs the same build with `--check-links=strict` and stops there:
nothing is created in Cloudflare and nothing is uploaded, but a dead link or an
unrenderable shortcode in a new post fails the check before review rather than
after the merge. Only a push to the default branch deploys.

`workflow_dispatch` only becomes available once the workflow file is on the
default branch, so the first manual run happens after a merge.

## GitHub Pages

```bash
export GITHUB_TOKEN=...

ssg my-blog simple example.com \
  --deploy=github-pages \
  --deploy-target=https://github.com/example/site.git \
  --deploy-branch=gh-pages
```

The target defaults to the current repository's `origin`, and the branch
defaults to `gh-pages`. SSG creates an isolated Git repository inside the output
directory, commits the generated tree and force-pushes a single commit.

> `github-pages` intentionally rewrites the target branch history. Use a branch
> dedicated to generated output, never a source or shared development branch.

For HTTPS remotes, `GITHUB_TOKEN` is passed as an HTTP authorization header and
is not embedded in the remote URL. SSH remotes use the normal Git/SSH setup.
The `git` executable must be available.

### From GitHub Actions, without a `gh-pages` branch

GitHub's current flow builds in one job, uploads the site as a Pages artifact
and deploys it from a second job. Nothing is pushed to a branch, so no job
needs `contents: write`, and `pages: write` / `id-token: write` sit on the
deploy job alone, which is what scanners such as SonarCloud (githubactions:S8233)
ask for. In the repository settings, set **Pages → Source** to **GitHub
Actions** first.

```yaml
# .github/workflows/site.yml
name: Site

on:
  push:
    branches: [main]
  workflow_dispatch:

env:
  FORCE_JAVASCRIPT_ACTIONS_TO_NODE24: true
  # A pinned release and the SHA-256 of its linux-amd64 archive, copied from
  # that release's checksums.sha256. Update both together.
  SSG_VERSION: "1.8.64"
  SSG_SHA256: "<sha256 of ssg-linux-amd64.tar.gz from checksums.sha256>"

permissions: {}

concurrency:
  group: pages
  cancel-in-progress: false

jobs:
  build:
    runs-on: ubuntu-latest
    permissions:
      contents: read
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false

      - name: Install ssg
        run: |
          set -euo pipefail
          archive="ssg-linux-amd64.tar.gz"
          curl --proto '=https' --fail -sSL \
            "https://github.com/spagu/ssg/releases/download/v${SSG_VERSION}/${archive}" \
            -o "${RUNNER_TEMP}/${archive}"
          echo "${SSG_SHA256}  ${RUNNER_TEMP}/${archive}" | sha256sum --check --strict
          tar -xzf "${RUNNER_TEMP}/${archive}" -C "${RUNNER_TEMP}" ssg
          echo "${RUNNER_TEMP}" >> "${GITHUB_PATH}"

      - name: Build
        run: ssg --config ssg.yaml --check-links=strict

      - uses: actions/configure-pages@45bfe0192ca1faeb007ade9deae92b16b8254a0d # v6.0.0

      - uses: actions/upload-pages-artifact@fc324d3547104276b827a68afc52ff2a11cc49c9 # v5.0.0
        with:
          path: output

  deploy:
    needs: build
    runs-on: ubuntu-latest
    permissions:
      pages: write
      id-token: write
    environment:
      name: github-pages
      url: ${{ steps.deployment.outputs.page_url }}
    steps:
      - id: deployment
        uses: actions/deploy-pages@368f82528645a54fb793d4d04e342629a3f51346 # v5.0.1
```

`uses: spagu/ssg@v1` can replace the install step; the pinned archive with
its checksum is for a workflow that should not change when a new release is
tagged. `path:` is the output directory your config writes (`output_dir`).

The matching `ssg.yaml` for a **project page** — one served at
`https://<user>.github.io/<repo>/` — names the path in `domain`, and turns off
the two Cloudflare/Netlify files GitHub Pages would publish as ordinary files:

```yaml
domain: <user>.github.io/<repo>   # base_path /<repo> is taken from here
host_files: false                 # no _headers / _redirects on GitHub Pages
```

A user or organisation page (`https://<user>.github.io/`) or a custom domain
needs neither: it is served from the root. See
[Sites served under a path](#sites-served-under-a-path).

## Sites served under a path

A GitHub project page, a site behind a reverse proxy at `/docs/`, or any other
site that does not own the root of its host is served under a **base path**.
Every root-relative URL the build writes has to start with it: a link to
`/about/` on `https://<user>.github.io/<repo>/` leaves the site.

Set the path in `domain` or in `base_path`:

```yaml
domain: <user>.github.io/<repo>   # base_path is /<repo>
# or, when the canonical host is elsewhere:
base_path: /<repo>
```

`base_path` wins when both are set; `base_path: /` serves from the root even
when `domain` carries a path. With a base path (1.8.64+):

- every root-relative `href`, `src`, `srcset`, `action` and `poster` in the
  output, every `url()` in stylesheets and `<style>` blocks, and the target of
  alias redirect pages is prefixed — whether it came from Markdown, a template,
  a list autolink or a rewritten `.md` link;
- the search index and the WebMCP script carry the prefixed URLs;
- canonical URLs, the sitemap, feeds and `robots.txt` already used `domain`
  with its path, and still do;
- `check_links` resolves `/<repo>/about/` against the output, and reports a
  root-relative link *outside* the base path as broken, because the host will
  not serve it from this site;
- `ssg --http` serves the site under the path too, redirects `/` there and
  answers 404 for anything outside it, as the host will.

URLs built in JavaScript at runtime (`fetch("/data.json")`) cannot be seen by
the build. Write them relative to the page, or read the base path from a
`<link>` or `data-` attribute the build has already prefixed.

## Netlify

```bash
export NETLIFY_AUTH_TOKEN=...

ssg my-blog simple example.com \
  --deploy=netlify \
  --deploy-project=your-site-id
```

`NETLIFY_SITE_ID` may replace `--deploy-project`. SSG declares a digest manifest
through Netlify's deploy API and uploads only files Netlify reports missing.
The Netlify CLI is not required.

## Vercel

```bash
export VERCEL_TOKEN=...
export VERCEL_ORG_ID=...

ssg my-blog simple example.com \
  --deploy=vercel \
  --deploy-project=my-project
```

`VERCEL_PROJECT_ID` may replace `--deploy-project`; `VERCEL_ORG_ID` selects the
team scope and is optional for an unscoped account. SSG uploads content-addressed
files and creates a production deployment. The Vercel CLI is not required.

## FTP

```bash
export FTP_USERNAME=deploy
export FTP_PASSWORD=...

ssg my-blog simple example.com \
  --deploy=ftp \
  --deploy-target=ftp://ftp.example.com/public_html
```

The username may be included in the target URL; otherwise `FTP_USERNAME` is
used, falling back to `anonymous`. The default port is 21. SSG creates remote
directories where possible and uploads every regular output file.

FTP does not encrypt credentials or content. Prefer SFTP when the host supports
it.

## SFTP

Password authentication:

```bash
export SSH_USERNAME=deploy
export SSH_PASSWORD=...

ssg my-blog simple example.com \
  --deploy=sftp \
  --deploy-target=sftp://server.example.com/var/www/site
```

Key authentication:

```bash
export SSH_KEY_FILE="$HOME/.ssh/id_ed25519"
export SSH_KEY_PASSPHRASE=...

ssg my-blog simple example.com \
  --deploy=sftp \
  --deploy-target=sftp://deploy@server.example.com/var/www/site
```

SFTP variables:

| Variable | Meaning |
|---|---|
| `SSH_USERNAME` | Used when the URL has no username |
| `SSH_PASSWORD` | Password authentication; takes priority over a key |
| `SSH_KEY_FILE` | Private key; defaults to `~/.ssh/id_rsa` |
| `SSH_KEY_PASSPHRASE` | Optional encrypted-key passphrase |
| `SSH_KNOWN_HOSTS` | Host database; defaults to `~/.ssh/known_hosts` |

The default port is 22. Host keys are always verified; unknown hosts are
rejected. Add the expected key out of band, for example after independently
checking its fingerprint:

```bash
ssh-keyscan server.example.com >> ~/.ssh/known_hosts
```

## GitHub Action

Use the stable major reference to receive compatible v1 updates:

```yaml
name: Build site

on:
  push:
    branches: [main]

jobs:
  build:
    runs-on: ubuntu-latest
    permissions:
      contents: read
    steps:
      - uses: actions/checkout@v7
      - name: Build with SSG
        id: ssg
        uses: spagu/ssg@v1
        with:
          source: my-blog
          template: simple
          domain: example.com
          clean: "true"
          minify: "true"
```

Pin a full released tag instead of `@v1` when reproducibility is more important
than automatic compatible updates. Use `@main` only to test unreleased changes.

**Pin the binary too.** The action's `version` input defaults to `latest`, so
every deploy silently picks up the newest ssg release the moment it ships —
including behaviour changes. For production sites, pin it:

```yaml
- uses: spagu/ssg@v1
  with:
    version: v1.8.5   # exact ssg release used for the build
```

Since v1.8.5 the action logs the resolved version on every run (a `::notice::`
when `latest` was used) and exposes it as the `version` output, so unpinned
builds are at least traceable.

Since 1.9.0 the action checks the downloaded archive against the release's
`checksums.sha256` before extracting it, as `install.sh` does. A mismatch, or a
release without an entry for the archive, fails the step.

### Building a config-driven site

Point the action at your config file. Everything a real site keeps there —
`redirects:`, `worker:`, `variables:`, the `check_*` validators — has no input
equivalent, so this is the only way the action can build it:

```yaml
- uses: spagu/ssg@v1
  with:
    config: .ssg.yaml
    deploy: cloudflare
    deploy-project: my-site
```

With `config` set, `source`, `template` and `domain` are optional — the config
supplies them, and repeating them here is how the two drift apart. Other inputs
are still passed through as flags; the CLI resolves flag-versus-config
precedence, so a flag wins over the same setting in the file.

### Action inputs

The action intentionally exposes a stable subset of the complete CLI:

| Input | Required | Default | Meaning |
|---|---:|---|---|
| `config` | no | — | Path to `.ssg.yaml`/`.toml`/`.json`. Makes the three below optional |
| `source` | unless `config` | — | Content source name |
| `template` | unless `config` | `simple` | Theme name |
| `domain` | unless `config` | — | Canonical host |
| `version` | no | `latest` | Binary release to download |
| `content-dir` | no | `content` | Content root |
| `templates-dir` | no | `templates` | Theme root |
| `output-dir` | no | `output` | Generated destination |
| `webp` | no | `false` | Enable WebP conversion |
| `webp-quality` | no | `60` | WebP quality |
| `image-formats` | no | empty | Comma-separated formats in preference order, e.g. `avif,webp`; listing `avif` installs the AVIF encoder |
| `webp-keep-original` | no | `false` | Keep the original images beside the `.webp` files |
| `zip` | no | `false` | Create ZIP archive |
| `minify` | no | `false` | Enable all minification |
| `clean` | no | `false` | Clean before build |
| `engine` | no | `go` | Template engine |
| `online-theme` | no | empty | Theme download URL; `repo@ref` pins a tag or commit |
| `online-theme-sha256` | no | empty | Expected SHA-256 of the theme archive; a mismatch fails the build |
| `deploy` | no | empty | Native provider |
| `deploy-project` | no | empty | Provider project/site |
| `deploy-branch` | no | empty | Provider branch |
| `deploy-target` | no | empty | Git/FTP/SFTP target |

On Linux the action installs `cwebp` from Ubuntu's archive. When that mirror
is unreachable, it takes `cwebp` from Google's libwebp release instead, pinned
by version and SHA-256 (`scripts/install-cwebp.sh`, 1.9.7), so a mirror outage
does not stop the build. The AVIF encoder has no such fallback: during an
outage ssg skips AVIF with a warning and still writes WebP.

Inputs are passed through environment variables and validated before being
added to the command argument array.

### Action outputs

| Output | Meaning |
|---|---|
| `output-path` | Generated site directory |
| `zip-file` | ZIP path when `zip` is enabled |
| `zip-size` | ZIP size in bytes |
| `version` | Resolved ssg version used for the build (GO-052) |

Example artifact upload:

```yaml
- uses: actions/upload-pages-artifact@fc324d3547104276b827a68afc52ff2a11cc49c9 # v5.0.0
  with:
    path: ${{ steps.ssg.outputs.output-path }}
```

### Native deployment from Actions

```yaml
- uses: spagu/ssg@v1
  with:
    source: my-blog
    template: simple
    domain: example.com
    clean: "true"
    minify: "true"
    deploy: cloudflare
    deploy-project: my-site
  env:
    CLOUDFLARE_API_TOKEN: ${{ secrets.CLOUDFLARE_API_TOKEN }}
    CLOUDFLARE_ACCOUNT_ID: ${{ secrets.CLOUDFLARE_ACCOUNT_ID }}
```

Provider credentials must be repository or environment secrets referenced in
`env`, not action inputs. A complete example is available at
[examples/workflows/cloudflare-pages.yml](../examples/workflows/cloudflare-pages.yml).

## Deployment checklist

- Run a clean production build.
- Run `--check-links=strict`.
- Inspect generated canonical URLs and redirects.
- Confirm the provider project/site ID.
- Store credentials only in the runtime environment or CI secret store.
- Use a least-privilege token.
- For GitHub Pages, confirm the target is a disposable generated branch.
- For SFTP, verify and pin the server host key.
- Test custom domains, HTTPS and cache headers after publishing.

