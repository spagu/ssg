# Upgrading

Every release is a drop-in replacement unless this page says otherwise. Replace
the binary, rebuild, and the site you had is the site you get.

Where that is not true — where a default changed, a flag moved, or a setting
started meaning something new — it is listed below, with the version it landed
in and what to do about it. Of the 67 releases so far, 54 need nothing at
all, which is why this page is organised by **what changed**, not by release
number: a section per version would be mostly empty and would bury the handful
that matter.

## The compatibility promise

A setting that stops being the right way to do something keeps working. It is
not removed in the release that replaces it — it starts warning in the build
log, naming what to use instead, and stays accepted for roughly five releases
after that. So an upgrade never fails silently: either it just works, or the
build tells you what to change while still producing your site.

Deprecation warnings are worth reading rather than filtering out. They are the
only notice you get, and they expire.

## How to upgrade

The install method decides the command; none of them need the site touched.

```bash
# One-liner (Linux/macOS) — same command installs and upgrades
curl -sSL https://raw.githubusercontent.com/spagu/ssg/main/install.sh | bash

# Debian/Ubuntu, if you added the apt repository
sudo apt update && sudo apt install --only-upgrade ssg

# macOS
brew upgrade ssg

# Docker — pull the tag you want rather than reusing a cached latest
docker pull ghcr.io/spagu/ssg:latest
```

Confirm what you actually have before and after, because a stale binary earlier
in `PATH` is the most common reason an upgrade appears to do nothing:

```bash
ssg --version
```

Full release notes for every version live in
[CHANGELOG.md](https://github.com/spagu/ssg/blob/main/CHANGELOG.md). This page
covers only the steps; the changelog covers everything else.

## What applies to you

<div class="upgrade-picker" hidden>
  <label for="upgrade-from"><strong>I am upgrading from</strong></label>
  <select id="upgrade-from">
    <option value="">— choose your current version —</option>
    <optgroup label="1.9.x">
      <option value="1.9.8">1.9.8 — 2026-11-13</option>
      <option value="1.9.7">1.9.7 — 2026-11-11</option>
      <option value="1.9.6">1.9.6 — 2026-11-10</option>
      <option value="1.9.5">1.9.5 — 2026-11-09</option>
      <option value="1.9.4">1.9.4 — 2026-11-09</option>
      <option value="1.9.3">1.9.3 — 2026-11-09</option>
      <option value="1.9.2">1.9.2 — 2026-11-08</option>
      <option value="1.9.1">1.9.1 — 2026-11-08</option>
      <option value="1.9.0">1.9.0 — 2026-11-08</option>
    </optgroup>
    <optgroup label="1.8.x">
      <option value="1.8.85">1.8.85 — 2026-10-30</option>
      <option value="1.8.84">1.8.84 — 2026-10-30</option>
      <option value="1.8.83">1.8.83 — 2026-10-30</option>
      <option value="1.8.82">1.8.82 — 2026-10-28</option>
      <option value="1.8.81">1.8.81 — 2026-10-24</option>
      <option value="1.8.80">1.8.80 — 2026-10-24</option>
      <option value="1.8.79">1.8.79 — 2026-10-24</option>
      <option value="1.8.78">1.8.78 — 2026-10-22</option>
      <option value="1.8.77">1.8.77 — 2026-10-22</option>
      <option value="1.8.76">1.8.76 — 2026-10-21</option>
      <option value="1.8.75">1.8.75 — 2026-10-21</option>
      <option value="1.8.74">1.8.74 — 2026-10-21</option>
      <option value="1.8.73">1.8.73 — 2026-10-20</option>
      <option value="1.8.72">1.8.72 — 2026-10-12</option>
      <option value="1.8.71">1.8.71 — 2026-10-11</option>
      <option value="1.8.70">1.8.70 — 2026-10-05</option>
      <option value="1.8.69">1.8.69 — 2026-10-03</option>
      <option value="1.8.68">1.8.68 — 2026-10-02</option>
      <option value="1.8.67">1.8.67 — 2026-10-02</option>
      <option value="1.8.66">1.8.66 — 2026-10-02</option>
      <option value="1.8.65">1.8.65 — 2026-10-02</option>
      <option value="1.8.64">1.8.64 — 2026-09-30</option>
      <option value="1.8.63">1.8.63 — 2026-09-25</option>
      <option value="1.8.62">1.8.62 — 2026-09-14</option>
      <option value="1.8.61">1.8.61 — 2026-09-11</option>
      <option value="1.8.60">1.8.60 — 2026-09-11</option>
      <option value="1.8.59">1.8.59 — 2026-09-08</option>
      <option value="1.8.58">1.8.58 — 2026-09-08</option>
      <option value="1.8.57">1.8.57 — 2026-09-07</option>
      <option value="1.8.56">1.8.56 — 2026-09-06</option>
      <option value="1.8.55">1.8.55 — 2026-09-02</option>
      <option value="1.8.54">1.8.54 — 2026-09-01</option>
      <option value="1.8.53">1.8.53 — 2026-09-01</option>
      <option value="1.8.52">1.8.52 — 2026-08-27</option>
      <option value="1.8.51">1.8.51 — 2026-08-25</option>
      <option value="1.8.50">1.8.50 — 2026-08-25</option>
      <option value="1.8.49">1.8.49 — 2026-08-24</option>
      <option value="1.8.48">1.8.48 — 2026-08-24</option>
      <option value="1.8.47">1.8.47 — 2026-08-21</option>
      <option value="1.8.46">1.8.46 — 2026-08-20</option>
      <option value="1.8.45">1.8.45 — 2026-08-19</option>
      <option value="1.8.44">1.8.44 — 2026-08-18</option>
      <option value="1.8.43">1.8.43 — 2026-08-17</option>
      <option value="1.8.42">1.8.42 — 2026-08-17</option>
      <option value="1.8.41">1.8.41 — 2026-08-16</option>
      <option value="1.8.40">1.8.40 — 2026-08-16</option>
      <option value="1.8.39">1.8.39 — 2026-08-16</option>
      <option value="1.8.38">1.8.38 — 2026-08-16</option>
      <option value="1.8.37">1.8.37 — 2026-08-16</option>
      <option value="1.8.36">1.8.36 — 2026-08-16</option>
      <option value="1.8.35">1.8.35 — 2026-08-15</option>
      <option value="1.8.34">1.8.34 — 2026-08-14</option>
      <option value="1.8.33">1.8.33 — 2026-08-14</option>
      <option value="1.8.32">1.8.32 — 2026-08-14</option>
      <option value="1.8.31">1.8.31 — 2026-08-13</option>
      <option value="1.8.30">1.8.30 — 2026-08-13</option>
      <option value="1.8.29">1.8.29 — 2026-08-12</option>
      <option value="1.8.28">1.8.28 — 2026-08-12</option>
      <option value="1.8.27">1.8.27 — 2026-08-12</option>
      <option value="1.8.26">1.8.26 — 2026-08-11</option>
      <option value="1.8.25">1.8.25 — 2026-08-11</option>
      <option value="1.8.24">1.8.24 — 2026-08-10</option>
      <option value="1.8.23">1.8.23 — 2026-08-08</option>
      <option value="1.8.22">1.8.22 — 2026-08-08</option>
      <option value="1.8.21">1.8.21 — 2026-08-07</option>
      <option value="1.8.20">1.8.20 — 2026-08-07</option>
      <option value="1.8.19">1.8.19 — 2026-08-06</option>
      <option value="1.8.18">1.8.18 — 2026-08-04</option>
      <option value="1.8.17">1.8.17 — 2026-08-04</option>
      <option value="1.8.16">1.8.16 — 2026-08-02</option>
      <option value="1.8.15">1.8.15 — 2026-08-01</option>
      <option value="1.8.14">1.8.14 — 2026-08-01</option>
      <option value="1.8.13">1.8.13 — 2026-07-24</option>
      <option value="1.8.12">1.8.12 — 2026-07-22</option>
      <option value="1.8.11">1.8.11 — 2026-07-22</option>
      <option value="1.8.10">1.8.10 — 2026-07-21</option>
      <option value="1.8.9">1.8.9 — 2026-07-21</option>
      <option value="1.8.8">1.8.8 — 2026-07-20</option>
      <option value="1.8.7">1.8.7 — 2026-07-15</option>
      <option value="1.8.6">1.8.6 — 2026-07-15</option>
      <option value="1.8.5">1.8.5 — 2026-07-15</option>
      <option value="1.8.4">1.8.4 — 2026-07-14</option>
      <option value="1.8.3">1.8.3 — 2026-07-14</option>
      <option value="1.8.2">1.8.2 — 2026-07-11</option>
      <option value="1.8.1">1.8.1 — 2026-07-11</option>
      <option value="1.8.0">1.8.0 — 2026-07-10</option>
    </optgroup>
    <optgroup label="1.7.x">
      <option value="1.7.15">1.7.15 — 2026-07-09</option>
      <option value="1.7.14">1.7.14 — 2026-07-08</option>
      <option value="1.7.13">1.7.13 — 2026-04-08</option>
      <option value="1.7.12">1.7.12 — 2026-04-08</option>
      <option value="1.7.11">1.7.11 — 2026-04-08</option>
      <option value="1.7.10">1.7.10 — 2026-04-06</option>
      <option value="1.7.9">1.7.9 — 2026-04-06</option>
      <option value="1.7.8">1.7.8 — 2026-04-06</option>
      <option value="1.7.7">1.7.7 — 2026-04-01</option>
      <option value="1.7.6">1.7.6 — 2026-04-01</option>
      <option value="1.7.4">1.7.4 — 2026-04-01</option>
      <option value="1.7.3">1.7.3 — 2026-03-31</option>
      <option value="1.7.2">1.7.2 — 2026-03-31</option>
      <option value="1.7.1">1.7.1 — 2026-03-31</option>
      <option value="1.7.0">1.7.0 — 2026-03-05</option>
    </optgroup>
    <optgroup label="1.6.x">
      <option value="1.6.2">1.6.2 — 2026-03-05</option>
      <option value="1.6.1">1.6.1 — 2026-03-05</option>
      <option value="1.6.0">1.6.0 — 2026-03-05</option>
    </optgroup>
    <optgroup label="1.5.x">
      <option value="1.5.4">1.5.4 — 2026-02-04</option>
      <option value="1.5.3">1.5.3 — 2026-02-04</option>
      <option value="1.5.2">1.5.2 — 2026-02-03</option>
      <option value="1.5.1">1.5.1 — 2026-02-03</option>
      <option value="1.5.0">1.5.0 — 2026-02-03</option>
    </optgroup>
    <optgroup label="1.4.x">
      <option value="1.4.9">1.4.9 — 2026-01-29</option>
      <option value="1.4.8">1.4.8 — 2026-01-29</option>
      <option value="1.4.7">1.4.7 — 2026-01-29</option>
      <option value="1.4.6">1.4.6 — 2026-01-23</option>
      <option value="1.4.5">1.4.5 — 2026-01-23</option>
      <option value="1.4.4">1.4.4 — 2026-01-18</option>
      <option value="1.4.3">1.4.3 — 2026-01-18</option>
      <option value="1.4.2">1.4.2 — 2026-01-18</option>
      <option value="1.4.1">1.4.1 — 2026-01-18</option>
      <option value="1.4.0">1.4.0 — 2026-01-18</option>
    </optgroup>
    <optgroup label="1.3.x">
      <option value="1.3.4">1.3.4 — 2026-01-17</option>
      <option value="1.3.3">1.3.3 — 2026-01-17</option>
      <option value="1.3.2">1.3.2 — 2026-01-17</option>
      <option value="1.3.1">1.3.1 — 2026-01-17</option>
      <option value="1.3.0">1.3.0 — 2026-01-17</option>
    </optgroup>
    <optgroup label="1.2.x">
      <option value="1.2.0">1.2.0 — 2026-01-16</option>
    </optgroup>
    <optgroup label="1.1.x">
      <option value="1.1.0">1.1.0 — 2026-01-13</option>
    </optgroup>
    <optgroup label="1.0.x">
      <option value="1.0.0">1.0.0 — 2026-01-13</option>
    </optgroup>
  </select>
  <p class="upgrade-count" role="status"></p>
</div>

Pick your current version and the list below narrows to the steps between it and
today. Without JavaScript the selector stays hidden and every step is shown,
which is a longer read but never a wrong one.

<div class="upgrade-steps">

<!--
  The version numbers below are historical facts: each names the release a
  change actually landed in, and the selector filters on data-since. A bulk
  find-replace during a version bump has rewritten them once already, which made
  the guide claim the wrong release and the filter show the wrong steps. Add new
  entries; never renumber existing ones.
-->


<div class="upgrade-step" data-since="1.9.26">

### 1.9.26 — feed URLs are XML-escaped; from source, Go 1.27.5

Atom and RSS feeds now write `&` in any URL as `&amp;` (a post slug such as
`q&a`, or an aggregated item at `https://example.com/?p=1&utm_source=rss`
used to make the whole feed invalid XML). Feeds without such URLs are
byte-for-byte unchanged. The binary, package and image are built with
**Go 1.27.5**, which fixes six standard-library advisories; building ssg from
source needs 1.27.5. The sitemap `<lastmod>` is cut in UTC and can be written
as a full datetime with `sitemap_lastmod_format: datetime` (#509).

**Sites with `timezone:` (or `language_timezones:`) may see dates and URLs
change** (#514, #515). A front-matter date without an offset
(`date: 2024-01-01`) used to be read as UTC and then converted, so with
`America/New_York` a template showed 31 December; it is now the author's local
time and stays 1 January. A date with an offset or `Z` is converted into the
zone, as before. The default `/yyyy/mm/dd/slug/` post URL and the date archives
now follow the same zone (they used the raw UTC date), so some posts move one
day. The old address of every moved post is added as an alias and redirects to
the new one, except where another page now owns it. Check `git diff` of the
output or run with `--check-links` before deploying. Sites without `timezone:`
are unchanged.

</div>

<div class="upgrade-step" data-since="1.9.25">

### 1.9.25 — `--strict` also runs `check_consent`; cookie-consent gains opt-in keys

Replace the binary. `check_consent` is off by default and nothing changes for a build without it. A build run with `--strict` now also fails on a third-party script or iframe that has no `data-consent-category`: gate it, list its host in `check_consent_allow`, or fix it before relying on `--strict` in CI.

The cookie-consent worker understands new keys: `cookies` and `storage` per category (cleanup of declared cookies on reject or withdrawal, and a table for `data-cookie-table`), `gpc` / `gpcCategories` (Global Privacy Control) and, with `logEndpoint`, a consent record id. None is set by default, so an existing config behaves and writes exactly as before. A copy of the worker already in your project is not updated by the binary: re-scaffold or copy `public/cookie-consent.js`, `public/cookie-consent.css` and `functions/api/consent/log.ts` to use them. The opt-in `statsEndpoint` (anonymous banner counts, no visitor id) additionally needs `functions/api/consent/stats.ts` and a `CONSENT_STATS` Analytics Engine binding. See [workers/cookie-consent/README.md](../workers/cookie-consent/README.md).

With `geoMode: edge`, a visitor whose country the edge cannot resolve (empty, `XX`, `T1`) now sees the banner, and `ssgConsent.granted()` returns `false` for an expired or outdated choice. Re-copy `public/cookie-consent.js` and `functions/api/consent/geo.ts` to get both.

A category may also set `mode: opt-out` and `jurisdictions` (country codes) to be granted by default, until the visitor rejects it, where the banner client applies it; both keys are opt-in and nothing changes without them (re-copy `public/cookie-consent.js` to use them).

`outsideRegion: grant` runs gated scripts without a banner where `geoMode: edge` says none is required (default `deny`, as before). In ssgtheme, `variables.gtm_consent_mode: advanced` loads Tag Manager ungated behind a Consent Mode v2 default of `denied` (default `basic`, the gated loader, as before).

</div>

<div class="upgrade-step" data-since="1.9.24">

### 1.9.24 — a new build warning about immutable CSS and JS

Replace the binary. Output is unchanged. If `fingerprint` is off and the default `_headers` is written, the build now warns (#505) that `/css/*` and `/js/*` are served immutable for a year while an edited file keeps its URL. Set `fingerprint: true` to fix it; overriding `Cache-Control` under `headers:` also silences it, but a proxied Cloudflare zone only passes a shorter `max-age` through when its Browser Cache TTL is "Respect Existing Headers".

</div>

<div class="upgrade-step" data-since="1.9.23">

### 1.9.23 — replace the binary; check dates, archive `noindex` and `workers:`

Replace the binary. The first three points can change your output or stop a
build that passed on 1.9.22; the rest is optional.

- Dates (#500): a `date` or `modified` without seconds (`2026-12-06T18:40+00:00`) is now read instead of ignored, so such a page no longer falls back to the file's modification time; its `.Date`/`.Modified`, feeds, JSON-LD and sitemap `<lastmod>` show the value you wrote. A date that still cannot be read prints a warning with the file and the value. Templates can use `.HasModified` / `.HasDate` to show a date only when the author set it.
- Sitemap (#503): if your theme renders `noindex` on category, tag, series, author or custom taxonomy archives, they leave `sitemap.xml` after the upgrade, as the page itself asks not to be indexed. Remove the `noindex` from the template to keep them listed; use `taxonomies.<category|tag|series|author>.sitemap: false` to drop indexable archives.
- If `newsletter-ui`, `editor-ui`, `designer-ui` or `contact-mailer` is listed under `workers:`, the build now stops with instructions, as before 1.9.21: remove the entry and deploy that Worker with `npx wrangler deploy`.
- `headers:` (#502): existing configs give the same `_headers`, except that a header with an empty value in a new pattern is no longer written as `Name: ` and empty blocks are left out. To drop one default header (for example when the host adds its own `X-Frame-Options`), give it the value `null` or `""` instead of `headers_defaults_off: true`.
- `contact-form` (#501): nothing changes without a `MAILER` binding. To send through Email Routing: enable it on the zone and verify the destination address; set `destination_address`, `MAIL_TO` and `MAIL_FROM` (on the zone's domain) in `workers/contact-mailer/wrangler.toml`; run `npx wrangler deploy` there first; then add `[[services]] binding = "MAILER" service = "ssg-contact-mailer"` to the Pages project's `wrangler.toml` and deploy the site.

</div>

<div class="upgrade-step" data-since="1.9.22">

### 1.9.22 — replace the binary; check `.html/` links, `--strict` builds and `llms.txt`

Replace the binary. Read the points about `.html/` links, `--strict`,
`--name=false` flags and `llms.txt` if they apply to your site; the rest is
optional.

- A `link` (front matter or `content_map.link`) ending in `.html/` (#495) gets a different file layout: `x/name.html` becomes `x/name.html/index.html`, and custom outputs move from `x/name.<ext>` to `x/name.html/<suffix>`. Canonical and sitemap URLs do not change, as they already named the directory. Links without a trailing slash are unaffected. `--check-links` now also checks sitemap entries, so it can report entries that point at a missing file.
- `check_templates` (#487): nothing changes by default (`warn`). A build run with `--strict` now also fails on pages whose template fails to execute; fix those pages (the build lists them all) before relying on `--strict` in CI. Under `--watch` such pages show in the browser overlay.
- `--deploy=cloudflare` with Direct Upload (#492) makes a few requests to the new deployment URL after the upload to check that `_headers` was applied, which can add up to about 15 s when the rules are not seen. A missing header prints a warning on stderr even with `--quiet`; the exit code does not change. A runner that cannot reach the deployment URL prints a "could not check" line instead.
- `newsletter-ui` (#488): content images in campaigns are now sized inline (`width="100%"` plus an inline style), and an author's own `width`/`height` on an image is removed unless the width is 300 or less. Images narrower than the column are scaled up to the column width; to keep a small image at its size, give it a `width` of 300 or less. The image check adds the problem code `not_fluid` (a warning), and `NEWSLETTER_IMAGES_REQUIRE` accepts `width`; with it unset nothing else changes. Custom mail templates (`NEWSLETTER_MAIL_TEMPLATES`) are used as written, so their own HTML should size images the same way.
- `newsletter` + `newsletter-ui` (#494): to use the "Sign-up path" screen, deploy both templates from 1.9.22 and set one shared secret of at least 32 characters in both: `npx wrangler pages secret put NEWSLETTER_PREVIEW_KEY` for the site's Pages project, and `npx wrangler secret put NEWSLETTER_PREVIEW_KEY` in `workers/newsletter-ui`. Without the key nothing changes and the screen says what to set. `NEWSLETTER_SITE_URL` must be set in `newsletter-ui`, as before. The panel's CSP gains `frame-src 'self'`.
- `mermaid_src`, `math_src` (#496): optional, empty by default, pages unchanged. To stop loading mermaid and KaTeX from the CDN, put the whole mermaid `dist/` directory and the KaTeX `dist/` directory (with `fonts/`) under `static/`, then set `mermaid_src` to the path of `mermaid.esm.min.mjs` and `math_src` to the KaTeX directory.
- `minify_html` (#497): minified HTML can be one space longer wherever two inline elements were separated by whitespace in the source; that restores the spacing the page shows unminified. `--name=false` on any on/off flag now takes effect: a script that passed it and relied on it being ignored now gets the option turned off.
- `llms.txt` (#498): the file now opens with the site title and description (config `title`/`description`, else `metadata.json`) instead of the domain and a fixed sentence, which stay as the fallback when both are empty. To keep the old header, set `llms_txt.title` to the domain and `llms_txt.summary` to "Markdown copies of every page, for language models and agents." Check anything that reads the first lines of `llms.txt`, such as a `post_build` hook that rewrites them.

</div>

<div class="upgrade-step" data-since="1.9.21">

### 1.9.21 — update the cookie-consent banner; optional `mode: assets`

Replace the binary.

- `cookie-consent` (#489): copy the new `public/cookie-consent.js` from the
  template (`ssg new worker cookie-consent` into a scratch directory, or the
  file from the release) over your site's copy. The banner now sends the
  Consent Mode update before it activates gated scripts, so a gated GA4
  `config` or GTM loader counts its first page_view. A gated script that
  waited for the `ssg:consent` event of the same choice should read
  `ssgConsent.granted('analytics')` instead. A site that called
  `gtag('consent','update', …)` itself inside the gated script as a
  workaround can drop that call.
- `workers:` (#490): a site that needs only a worker's client files can set
  `mode: assets` on its entry; the output then has no `functions/` and no
  `_routes.json`.
- A worker directory with a `module.json` and no `functions/` (#491) used to
  be copied into the output as `functions/`. It now gives only its `public/`
  files. If you deployed such a site, the stale `functions/` files disappear
  from the next deploy.

</div>

<div class="upgrade-step" data-since="1.9.20">

### 1.9.20 — nothing to do; optional worker settings

Replace the binary. A `redirects:` rule that leads to a worker's panel, such
as `/admin/` to `/core/`, no longer prints a warning that its target does not
exist (#478).

Optional, all off until set. A deployed template gets these by updating its
files from the new template and deploying; no table changes.

- `newsletter` template (#475): new keys in the `NEWSLETTER_MAIL_TEMPLATES`
  file. `confirm_ask`, `unsubscribe_ask` and `unsubscribed` per language, and
  a site-wide `page` section with the pages' colours, font and a header. A
  file written for 1.9.19 gives the same mails and pages. With the setting
  on, the file is now also read for the ask, unsubscribe and error pages.
  Two new variables: `NEWSLETTER_PAGE_IMG_SRC` lets the pages load images
  from this site and named `https://` origins, and
  `NEWSLETTER_CONFIRM_ON_OPEN = "script"` confirms with the one click in the
  mail. Read *One click instead of two* in the template's README before
  turning the second one on: it says what it means for mail scanners.
- `designer-ui` template (#481): `DESIGNER_TOKENS_FILE` names the `.css` file
  holding the theme's tokens when it is not called `tokens.css`.
- `auth` template (#479, #480): the portable verifier exports `denial()`, and
  the copy guard takes `{ sourceDir }`. Every template that carries a copy of
  the verifier has the new copy: update the templates together, as their
  copy checks compare them byte for byte.
- `auth`, `core` templates (#477): their tests pass when scaffolded without
  the sibling templates.

</div>

<div class="upgrade-step" data-since="1.9.19">

### 1.9.19 — check pages that set `canonical:`

Replace the binary.

- **`og:url`, `.CanonicalURL` and the JSON-LD `url` follow `canonical:`
  (#473).** If a page sets `canonical:` in front matter, these three now name
  that canonical; before, they named the page's own URL. A canonical written
  as a site path (`/a/`) is absolute in `.Canonical`. Old revisions under
  `versions:` name the latest revision. Nothing to change unless a theme
  relied on `.CanonicalURL` being the page's own URL: use
  `.Page.GetCanonical .Domain` for that. Pages without `canonical:` are
  unchanged.

Optional, all off until set:

- `content_map.sitemap`, `content_map.canonical`, `content_map.robots`
  (#473): see [External sources](EXTERNAL_SOURCES.md).
- `newsletter` template: `NEWSLETTER_MAIL_TEMPLATES` (#472), your own
  confirmation mail, "confirmed" page and welcome mail. A deployed template
  gets it by updating its files from the new template and deploying; the
  `subscribers` table is unchanged.

</div>

<div class="upgrade-step" data-since="1.9.18">

### 1.9.18 — nothing to do; worker templates only

Replace the binary. The generator itself is unchanged; the release carries a
newer `newsletter-ui` template. A deployed worker gets the changes by updating
its files from the new template and deploying.

- **Schema version 10** (`newsletter-ui`): two indexes on the worker's own
  tables (`idx_campaigns_started`, `idx_suppressions_created`). The worker
  adds them itself on its first request after the deploy; nothing to run. The
  `subscribers` table is unchanged.
- **Send batches read their id range only (#470).** Before, each batch read
  every confirmed subscriber, which on D1 counts as rows read; a send to a
  list of a few thousand could use up a day's allowance on a plan with a
  daily read limit. No setting to change.
- **`unsubscribe_url` in the CSV export (#467)** now uses
  `NEWSLETTER_SITE_URL`. If the panel runs on another host than the site,
  files exported earlier carry links to the panel's host: export again.
- **API:** every campaign's `segment` now carries `status` (`"confirmed"` for
  every existing campaign), and `GET /api/campaigns` items gain `clicks`,
  `hardBounces` and `complaints`. Fields were only added.

Optional, all off until set:

- A campaign to pending subscribers with `{{confirm_url}}` (#468): choose
  "pending" as the segment's status in the editor.
- `NEWSLETTER_BOUNCE_RATE_LIMIT`, `NEWSLETTER_COMPLAINT_RATE_LIMIT` (percent,
  no defaults, #469): limits for the Overview's sender-health card. A value
  that is not a percentage is named in the settings and ignored.
- `NEWSLETTER_TEST_ADDRESSES` (#469): addresses or `@domain` entries left out
  of the Overview's counts and rates.

See [its README](../workers/newsletter-ui/README.md#configuration).

</div>

<div class="upgrade-step" data-since="1.9.17">

### 1.9.17 — nothing to do; worker templates only

Replace the binary. The generator itself is unchanged; the release carries
newer `newsletter` and `newsletter-ui` templates. A deployed worker gets the
changes by updating its files from the new template and deploying. No schema
change in either worker.

Optional, all off until set:

- `NEWSLETTER_PENDING_RETENTION_DAYS` and
  `NEWSLETTER_UNSUBSCRIBED_RETENTION_DAYS` (`newsletter`, #465): a retention
  period per status. Unset, `NEWSLETTER_RETENTION_DAYS` applies to both as
  before. `0`, or a value that is not a whole number, keeps that status
  forever, even with `NEWSLETTER_RETENTION_DAYS` set. See
  [its README](../workers/newsletter/README.md).
- `NEWSLETTER_HOOK_FROM_DOMAINS` (`newsletter-ui`, #463): webhook events whose
  sender domain is not on the list are acknowledged and not applied, for
  several sites on one provider account.
- `NEWSLETTER_TRACK_SKIP_HOSTS` (`newsletter-ui`, #464): links to these hosts
  are sent as written, with no click redirect and no UTM parameters.

If you set one of the last two: a value the worker cannot use (an entry that
is not a plain domain or host name) is refused, not guessed. A bad
`NEWSLETTER_HOOK_FROM_DOMAINS` makes both webhook endpoints answer `503`
until it is fixed, so the provider retries; a bad
`NEWSLETTER_TRACK_SKIP_HOSTS` refuses every schedule with a `503`. The
settings name the problem. See
[its README](../workers/newsletter-ui/README.md#configuration).

</div>

<div class="upgrade-step" data-since="1.9.16">

### 1.9.16 — nothing to do; worker templates only

Replace the binary. The generator itself is unchanged apart from dependency
updates; the release carries a newer `newsletter-ui` template, and the mail
module shared by `newsletter`, `newsletter-ui` and `auth` gained an optional
field. A deployed `newsletter-ui` gets the changes by updating the worker's
files from the new template and deploying. `newsletter` and `auth` need no
redeploy for this release.

Optional, all off until set; see
[its README](../workers/newsletter-ui/README.md#configuration):

- `NEWSLETTER_IMAGES_REQUIRE` (`alt`, `store`, `load`): scheduling is refused
  while an image of the mail breaks a chosen rule (#448).
- `NEWSLETTER_BANNED_PHRASES`, `NEWSLETTER_BLOCKED_IMAGE_PATTERNS`,
  `NEWSLETTER_UTM_STRICT`: scheduling is refused while the content breaks a
  configured rule (#449).

If you set one of them: a value the worker cannot use (an unknown word, a
rule that needs the image store while it is off) refuses every schedule with
a `503` until it is fixed. The dashboard and the settings name the problem.

Changes that apply without a setting, once the worker is updated:

- **Schema version 9** is applied on the first request. It adds three tables
  of counts; `subscribers` is not touched.
- **Resend bounces (#461).** A permanent bounce of subtype `General` now
  suppresses the address. Before, it was ignored.
- **Bounces per campaign and the breaker (#460).** With the Resend transport,
  campaign messages carry a `newsletter_campaign` tag. Bounces and complaints
  for them are counted for the campaign, and hard bounces reported by webhook
  can pause a campaign that is still sending, under
  `NEWSLETTER_BOUNCE_BREAKER_MIN` and `NEWSLETTER_BOUNCE_BREAKER_PERCENT`. If
  you raised the percentage for the send-time breaker, it now governs webhook
  bounces too.
- **Webhook health (#460).** Subscribe the provider's `delivered` event
  beside the bounce and complaint events, so Settings can show that webhooks
  arrive. Without it a quiet list looks like a broken webhook.
- A campaign message first attempted before the update and retried within 24
  hours after it is answered by Resend as already accepted, because the
  request now differs under the same idempotency key. The worker records it
  as sent; nothing is sent twice.

</div>

<div class="upgrade-step" data-since="1.9.15">

### 1.9.15 — nothing to do; one new tag if `marketing.logo` is set

Replace the binary. No setting or migration is needed.

- **A site with `marketing.logo` and `seo: true` gets one more tag in every
  page's head:** `<meta property="og:logo">`, with the logo's absolute address.
  Before, the logo was used only in the `Organization` block. A theme that
  writes `og:logo` itself keeps its own. To leave the tag out, write it in the
  theme with the value you want; there is no switch.

Optional: `newsletter-ui` can store campaign images and serve them from their
own address (#446). It is off until an R2 bucket is bound as
`NEWSLETTER_ASSETS`. A deployed `newsletter-ui` gets it by updating the
worker's files from the new template and deploying; see
[its README](../workers/newsletter-ui/README.md#campaign-images).

</div>

<div class="upgrade-step" data-since="1.9.14">

### 1.9.14 — nothing to do; check three things if they apply

Replace the binary. No setting or migration is needed. Check these:

- **Data files beside a page are now published.** A `.json`, `.csv`, `.txt` or
  `.xml` file directly beside a Markdown page or post is copied to its output
  when the page's text mentions its filename (#444). Before, such a file was
  skipped. If a page names a file you did not want public, move it out of the
  content directory or stop naming it.
- **With `seo: true`, the `Organization` block now also sits on a static front
  page.** When `posts_page` moves the post listing, the page at the site root
  carries it, and its template gets it as `.StructuredData` (#442). Before, no
  page did. It is still added only where the theme wrote no JSON-LD itself.
- **A post listing moved by `posts_page` has a new name.** Its `WebPage.name`,
  last breadcrumb step and page title context were the domain; they now use the
  title of the page at that address, else the address (`posts_page: ports`
  gives "Ports"). Check a theme or a test that matched the old value.

Optional: `newsletter-ui` can tag links to your site with `utm_*` parameters.
Set `NEWSLETTER_UTM=on` (default off); see
[its README](../workers/newsletter-ui/README.md#configuration).

</div>

<div class="upgrade-step" data-since="1.9.9">

### 1.9.9 — nothing to do; check a few things if they apply

Replace the binary. Nothing needs a new setting or a migration: the new
`auth` and `core` workers do nothing until you scaffold, deploy and configure
them, every existing worker keeps its shared password and Cloudflare Access
exactly as they were, and a site without a `core` worker gets no new output
files. Check these, if they apply:

- **A page or static file at a path a worker's `public/` also ships now stops
  the build** (#420), naming both files. Before, the worker's copy silently
  replaced yours. With the new `core` worker this means a page of your own
  at `/core/`; with `comments`, a file of your own at
  `/comments-admin.html`, `/comments-admin.js`, `/comments-admin.css` or
  `/comments-admin-tokens.css`. Give your page another `link:`/`slug:`, or
  leave the worker out. A byte-identical file is not a clash.
- **`comments` or `newsletter` behind Cloudflare Access: scripts that write.**
  A `POST` to `/api/comments/admin` or `/api/comments/import` now needs the
  header `x-ssg-auth: 1`; the `newsletter` purge must carry this site's
  `Origin` (or `Sec-Fetch-Site: same-origin`). The panels send these
  already; a cron or script calling through an Access service token must add
  them, or it gets `403`. Password mode is unchanged.
- **`comments`: a customised `comments-admin.html`.** The page's script and
  styles moved into `comments-admin.js`, `comments-admin.css` and
  `comments-admin-tokens.css`, and the page carries a strict CSP. A copy you
  edited keeps working only if it loads those files; start again from the
  template's page.
- **`newsletter-ui` creates one table**, `admin_audit` (schema version 6), on
  its first request, and from then on records every state-changing admin
  request. `subscribers` is untouched. `NEWSLETTER_AUDIT_RETENTION_DAYS`
  (365) sets how long rows are kept.
- **The panels ask for `/core/nav.js` and `/core/theme.css`.** Without the
  `core` worker both answer 404 and nothing changes on the page.

Optional, when you want them:

- **Several people, or different permissions per person:** deploy `auth`
  (`ssg new worker auth`, then [its README](../workers/auth/README.md)), set
  `AUTH_MFA_KEY` and enrol every owner in a second factor, invite the
  others, then set `<PREFIX>_AUTH_ISSUER`, `<PREFIX>_AUTH_LOGIN_URL` and
  `<PREFIX>_AUTH_PUBLIC_KEY` on each worker that should accept those
  sessions. While any `<PREFIX>_AUTH_*` variable is set, that worker's shared
  password is refused; delete the password secret once `auth` works.
- **One admin home for every panel:** `ssg new worker core`, add it to
  `workers:`, list a standalone `newsletter-ui` under `modules:`, and pick
  one of its three sign-in modes. `admin_theme:` gives the panels the site's
  colours.

Which sign-in to choose: [WORKERS.md](WORKERS.md#admin-sign-in-which-mode-to-choose);
a walk-through: [ADMIN-GUIDE.md](ADMIN-GUIDE.md).

</div>

<div class="upgrade-step" data-since="1.9.8">

### 1.9.8 — nothing to do, unless you list a standalone Worker under `workers:`

Replace the binary. A `newsletter` install needs no migration and no new
setting: its table, its endpoints and its mail requests are unchanged (a test
suite compares them with 1.9.7). Two things, if they apply:

- **A directory under `worker:` / `workers:` that has its own
  `wrangler.toml`, no `functions/` and no `pages_build_output_dir` now stops
  the build.** It is a standalone Worker; before, its files were copied into
  the site's `functions/` and became public routes. Deploy it with
  `npx wrangler deploy` from its directory and remove it from the config.
- **`newsletter` with SMTP settings.** With `NEWSLETTER_MAIL_FROM` set, an
  `NEWSLETTER_SMTP_HOST` now switches on double opt-in through that server,
  and SMTP settings that can never send (port 25, a port that is not a
  number, a user without a password) make sign-ups answer `not_configured`.
  Both settings are new in this release, so only a site that had set them in
  advance is affected.

To send the newsletter from Cloudflare, see the new `newsletter-ui` template
(`ssg new worker newsletter-ui`).

</div>

<div class="upgrade-step" data-since="1.9.7">

### 1.9.7 — upgrade; from source, Go 1.27.4

Replace the binary, package or image: it is built with Go 1.27.4, which fixes
an HTTP/1 server crash in `net/http` (GO-2026-6859). `ssg --http` and
`ssg mcp --listen` were exposed to it. Building ssg from source now needs
**Go 1.27.4**.

If the build warns that a template looks up `"schema"` or `"alias_stubs"` in
`.Extra`, that part of your theme has been broken since 1.8.85: see that
step below and read the field the warning names.

</div>

<div class="upgrade-step" data-since="1.9.1">

### 1.9.1 — nothing to do

Replace the binary. `ssg --version` prints a second line naming the license.
A script that reads only the first line is unaffected. A script that takes the
last word of the whole output should read the first line only, for example
`ssg --version | head -1`. The first line of a build log now ends with the
license identifier (`🧱 ssg 1.9.1 · BUSL-1.1`).

</div>

<div class="upgrade-step" data-since="1.9.0">

### 1.9.0 — read the license change

**The license changes from BSD-3-Clause to the Business Source License 1.1.**
Nothing is charged: production use stays free. A non-commercial site has no
condition at all; a commercial site keeps the "Built with ssg" notice, which
ssg now writes for you. Only selling ssg itself (hosting it as a service,
bundling it in a paid product, white-labelling) needs a commercial license. Your content and your sites are yours. Each version becomes
BSD-3-Clause four years after its release. Versions up to 1.8.85 stay BSD. If
your organisation cannot accept BUSL, pin `v1.8.85`. Everything else is in
[LICENSING.md](LICENSING.md).

What changes in the output: every page gains `<meta name="generator">` and, at
the end of `<body>`, `<p class="ssg-attribution">Built with <a href="https://ssg.tradik.com/">ssg</a></p>`.
To put it in your footer instead, write it there and mark the element with
`data-ssg-attribution`; the generated one then disappears. Style the generated
one via `.ssg-attribution`. `attribution: false` removes it — freely on a
non-commercial site, under a commercial license on a commercial one.

A few more things, if they apply:

- **An MDDB build now sanitizes its content.** Rendered HTML from MDDB goes
  through the same UGC policy as `sanitize_html`, so `<script>`, `style`
  attributes and unlisted embeds are stripped. If the server holds only your
  own content and pages relied on raw HTML, set `mddb.trusted: true` (or pass
  `--mddb-trusted`) to get the old output back.
- **`webp_keep_original: true` keeps share cards on the original.**
  `og:image` and `twitter:image` point at the `.png`/`.jpg` again, as they did
  for theme-written URLs before 1.8.77. Pages, srcsets and JSON-LD still use WebP.
- **`online_theme` can be pinned and checked.** Nothing changes unless you
  set it: `repo@ref` fetches a tag or commit, `online_theme_sha256` verifies the
  archive. The build now prints a warning, with the sum, when a theme is not
  verified. The GitHub Action checks the ssg binary against
  `checksums.sha256` and fails on a mismatch.
- **A `sitemaps:` entry with an unknown `source:` now stops the build.** It
  used to write nothing and say the file matched no URLs. `source:` now also
  accepts an `external_sources` name, and the new `prefix:` selects by URL
  path; fix the typo, or use `prefix:` for what the old name was meant to
  select.
- **`mem_limit` / `--mem-limit` applies to every command**, not only `--http`,
  and a value that is not a size stops the command instead of being ignored
  with a warning. In a container without a configured limit, ssg now sets a
  soft limit at 90% of the cgroup's `memory.max`; `resources: {memory: none}`
  turns that off. See [Running on a small machine](CONFIGURATION.md#running-on-a-small-machine-resources).
- **A `noindex` page at `/` now stops the build.** Since 1.8.x such a page
  replaced the theme's home page and shipped it noindex. WordPress exports
  often carry the old static front page that way. Remove its `link:` to keep
  the theme's home page, or remove the `noindex` to keep it as the front page.
- **`markdown_publish` skips the pages the site hides.** `noindex`,
  `sitemap: no`, redirects and the 404 page lose their `.md` copy and their
  `llms.txt` line. A page that needs its copy can list `outputs: [html,
  markdown]`.
- **Touch icons and favicons stay PNG under `webp: true`.** The PNG is
  published even in replace mode, and its `<link>` is not rewritten.

</div>

<div class="upgrade-step" data-since="1.8.85">

### 1.8.85 — check three things

Replace the binary. Two fixes can change what you see:

- **contact-form worker:** set `CONTACT_RESEND_API_KEY` or
  `CONTACT_MAILCHANNELS_API_KEY` (and `CONTACT_TO`, `CONTACT_FROM`). Without a
  key the form now answers 503 instead of failing at the mail provider. An
  old `RESEND_API_KEY` keeps working and now actually sends.
- **SQL sources with `mode: content` and several queries** need
  `transform.select` naming the query whose rows become pages; such a source
  used to build one broken page and is now refused at config time.
- **Themes (breaking):** `schema` and `alias_stubs` are no longer in
  `.Extra`. `index .Page.Extra "schema"` (or `.Post.Extra`, or
  `.Extra.alias_stubs`) now returns nothing, without an error, and the
  template's fallback renders. Read `.Page.Schema` / `.Post.Schema` and
  `.Page.AliasStubs` instead. From 1.9.7 the build warns about each such
  lookup (#416).

Image helper variants (`resize`, `srcset`, `picture`) without a quality of
their own are re-encoded once, at your `webp_quality` / `avif_quality` (60 / 45
by default) instead of the old 82 / 80 — smaller files; set the qualities to
keep the old look. `ssg cache clean --dry` now really is a dry run, and
`${NAME}` works in `dsn`/`auth`.

</div>

<div class="upgrade-step" data-since="1.8.84">

### 1.8.84 — nothing to do

Replace the binary. `format: google-merchant` for `feeds:` is new; existing
feeds are unchanged. A page with `featured_image` and a site with
`marketing.og_image` now carries one `og:image`, the page's own, instead of
both; the palette's `theme-color` follows the same rule. A taxonomy with
`outputs:` now links its formats from the page's `<head>`; a theme that added those links by hand keeps working, because
a link already present is not added again.

</div>

<div class="upgrade-step" data-since="1.8.83">

### 1.8.83 — nothing to do

Replace the binary. Taxonomy `outputs` and `web_push` are new and off by
default, so a site that sets neither builds exactly as before. To add browser
notifications, see the `web-push` worker's README.

</div>

<div class="upgrade-step" data-since="1.8.82">

### 1.8.82 — nothing to do

A security release: `golang.org/x/net` 0.62.0 fixes a slow path in the HTML
parser that every build runs. Replace the binary. `heading_anchors` is new and
off by default, so a site that does not set it builds exactly as before.

</div>

<div class="upgrade-step" data-since="1.8.81">

### 1.8.81 — nothing to do

The unread-content warning no longer lists Markdown that `content_exclude`
names. `mddb.sources` is new; a config without it reads its one collection as
before. `mcp.oauth` is new: without it the MCP endpoint authenticates as before,
and a `401` now also carries `WWW-Authenticate: Bearer`. Nothing in the built
site changes.

</div>

<div class="upgrade-step" data-since="1.8.80">

### 1.8.80 — nothing to do

`formatNumber` is a new template function; nothing changes until a theme uses it.

</div>

<div class="upgrade-step" data-since="1.8.79">

### 1.8.79 — nothing to do

A custom output a page did not get is no longer linked from its `<head>`. The
link pointed at a file that was never written, so nothing that worked goes
away. The sitemap hints are new and opt-in: without them every entry reads as
before.

</div>

<div class="upgrade-step" data-since="1.8.78">

### 1.8.78 — nothing to do

A theme that writes its own JSON-LD gets ssg's `BreadcrumbList` (and the
`FAQPage` of a page with `faq:`) beside it again, unless it writes one of its
own. A theme that wrote `og:title` and JSON-LD gets them for the first time.
To write the trail yourself, `{{ toJSON .BreadcrumbSchema }}` has it.

</div>

<div class="upgrade-step" data-since="1.8.77">

### 1.8.77 — check two things in your `<head>`

- **`og:image`, `twitter:image` and the JSON-LD `image`** are now absolute
  (`https://example.com/card.png`). Nothing to do; social cards that showed no
  image show it now.
- **A theme that writes its own JSON-LD but no `og:title`** no longer gets
  ssg's JSON-LD beside it (it still gets the Open Graph tags). This also
  dropped the `BreadcrumbList`; 1.8.78 adds it back (#351).

A full-content feed now carries absolute URLs in its posts' HTML.

</div>

<div class="upgrade-step" data-since="1.8.76">

### 1.8.76 — a build may now stop on a collision

A build without i18n that has two documents at one address — two pages, a
page and a post, a page and an external-source record — now stops with an
error naming both, where it used to write one and drop the other without a
word. If your build stops here after the upgrade, a page was missing from
your site: give one of the two a distinct `link:` or `slug:`.

A page made from an external source's record takes its taxonomy terms from
`content_map.taxonomies` alone again, as before 1.8.73. A `field:` you set on
a taxonomy to work around the doubled terms can go.

</div>

<div class="upgrade-step" data-since="1.8.75">

### 1.8.75 — nothing to do

`build.json` and the component assets' directory are written readable by
other users, like every other output file. A `chmod` you added to work around
the 403 can go.

</div>

<div class="upgrade-step" data-since="1.8.74">

### 1.8.74 — upgrade; from source, Go 1.27.3

Replace the binary, package or image: it is built with Go 1.27.3, which fixes
a certificate check in `crypto/x509` (GO-2026-6809). Building ssg from source
now needs **Go 1.27.3**.

`sitemap.xml` changes in three ways: the front page, listings and archives
gain a `<lastmod>` (the newest of what they list); a document whose
frontmatter has no `date` or `modified` — and a `static_sources` document git
cannot date — loses the `<lastmod>` it took from its file's modification time;
and an index entry for a file without dates loses its build-time `<lastmod>`.
A URL with `&` or non-ASCII characters is now written escaped. To keep a
`<lastmod>` on such a document, give it a `date` in frontmatter or turn on
`lastmod_from_git`.

</div>

<div class="upgrade-step" data-since="1.8.73">

### 1.8.73 — two things in your output change

Both are fixes, and both change what a build writes:

- **Breadcrumbs** (`seo: true`, or a theme that prints the derived JSON-LD):
  a step whose URL has no page behind it is gone, and the steps that remain
  carry the page's title instead of the titled slug. A trail that pointed at
  `/posts/` on a site without that page loses the step. To keep a step, point
  it at a page that exists with `breadcrumbs.sections.<segment>.url`.
- **`sitemap.xml`** no longer lists the page slugged `404`. Nothing to do; the
  `robots: noindex` you may have added to keep it out can stay.

</div>

<div class="upgrade-step" data-since="1.8.72">

### 1.8.72 — check your recipes' structured data

Everything new in 1.8.72 is opt-in, except one thing that applies to pages
whose structured data is a **Recipe**. ssg now fills `recipeCategory` from the
page's categories. It also fills `recipeIngredient` and `recipeInstructions`
from the post's "Ingredients" and "Method" sections when `schema:` has
neither. A value in `schema:` still wins, so a site that already wrote all
three sees no change. One that left them out now publishes them. Check one
recipe with your search engine's rich-result test after the upgrade.

With `seo: true`, listings, archives and the front page gain JSON-LD
(`ItemList`, `ProfilePage`, `Organization`) where the theme wrote none.

A page rendered as AMP (`<html amp>` or `<html ⚡>`) no longer gets ssg's
injected head, analytics, feed links, component assets or scripts, which made
it invalid AMP. A theme that relied on them on an AMP page adds what AMP
allows itself.

</div>

<div class="upgrade-step" data-since="1.8.71">

### 1.8.71 — upgrade now; from source, Go 1.27.2

A security release, and nothing in a site changes. Replace the binary,
package or image. Building ssg from source now needs **Go 1.27.2**: the
`go` directive asks for it, so an older Go fetches 1.27.2 itself unless
`GOTOOLCHAIN=local` stops it.

</div>

<div class="upgrade-step" data-since="1.8.70">

### 1.8.70 — check three things if they apply

**A non-default language with `link: "/en/"` and no `posts_page`.** That page
is now the language's front page. Before, the post listing was also written to
`/en/`, and render order decided which one the site served. Now the page wins
and that language's listing is not generated. Set `posts_page: blog` to keep
it, at `/en/blog/`.

**A render hook path that exists both in the theme and in the project.**
`render_hooks:` paths are now looked up in the theme first. If
`templates/<theme>/hooks/image.html` and `hooks/image.html` both exist, the
theme's copy is used. Give the project's copy an absolute path, or remove the
one you do not want.

**Worker templates you copied with `ssg new worker`** keep working: the shared
`TURNSTILE_SECRET` is still read as a fallback. The cookie-consent log no
longer checks Turnstile unless you set `CONSENT_TURNSTILE_SECRET`, so a site
that sets the shared secret for another worker stores consent records again.
Re-run `ssg new worker cookie-consent` (or copy the changed files) to get the
focus fix and the Hindi strings.

Everything else in 1.8.70 is new and opt-in.

</div>

<div class="upgrade-step" data-since="1.8.69">

### 1.8.69 — nothing to do

Documentation from code (`api_docs:`) is off until you configure it, and a
site without it builds exactly as before. ssgtheme gains three layouts
(`api-index`, `api-module`, `api-symbol`) that only API pages use.

The live examples, OpenAPI pages and the `apidoc` theme are also opt-in
(`playground:`, `openapi:`, `template: apidoc`). Their scripts and styles are
added only to pages that contain an example or a REST operation.

</div>

<div class="upgrade-step" data-since="1.8.67">

### 1.8.67 — nothing to do

The first `--watch` or `--incremental` build after the upgrade is a full one,
because the dependency graph is now tied to the ssg binary that wrote it.

</div>

<div class="upgrade-step" data-since="1.8.66">

### 1.8.66 — the MP3 player becomes the Listen button

If you use `tts:`, an article's MP3 is now offered through the same compact
Listen button as the browser voice, next to the date or reading time, instead
of the full-width `<audio>` bar under the title. To keep the bar:

```yaml
listen:
  player: full
```

A theme of your own can mark where the button goes with
`<span data-ssg-listen-slot></span>`. Without a slot it still goes after the
first `</h1>`.

</div>

<div class="upgrade-step" data-since="1.8.65">

### 1.8.65 — nothing to do

Reading articles aloud (`listen:` and `tts:`) is off until you turn it on, and
the output of every site is unchanged until then.

</div>

<div class="upgrade-step" data-since="1.8.64">

### 1.8.64 — a `domain` with a path moves the links too, and linked headings get GitHub's ids

**A `domain` with a path now prefixes every link.** If your `domain` is
`<host>/<path>`, the canonical URLs, sitemap and robots.txt already used that
path, and now every root-relative link, image, stylesheet and `url()` in the
output does too. This is what a site served under that path needs. If yours is
served from the root and the path in `domain` was only for canonicals, set
`base_path: /` to keep the links as they were. A site whose `domain` is a bare
host is unaffected.

**Headings that contain a link, code or inline HTML get a new id.** It is now
the id the heading would have without the markup, which is what GitHub
computes: `## [1.2.0] - 2026-09-30` is `#120---2026-09-30`, not
`#1-2-0-2026-09-30`. The old id is kept on an empty `<span>` at the start of the
heading, so links to it still land. Plain headings are unchanged.

**`_headers`: the HTML blocks start with `! Cache-Control`.** It removes the
asset policy from a page whose URL sits under `/css/`, `/js/`, `/images/` or
`/media/`, which Cloudflare used to send joined to the page policy. With
`deploy: netlify` the line is not written.

**List items inside code blocks are no longer turned into links.**

</div>

<div class="upgrade-step" data-since="1.8.63">

### 1.8.63 — HTML pages revalidate, on every URL shape

**The default `_headers` HTML rule changed value and reach.** Pages are now sent
`Cache-Control: public, max-age=0, must-revalidate` instead of
`public, max-age=3600`, and a new `/*/` block applies it to the URLs a
`page_format: directory` site actually serves (`/blog/`, `/tag/go/`). Until now
those URLs matched no cache rule at all, so they got whatever the platform or
the zone defaulted to. A correction or a takedown now shows on the next request
after a deploy. To keep the hour, override the three blocks:

```yaml
headers:
  /*.html: { Cache-Control: "public, max-age=3600" }
  /*/:     { Cache-Control: "public, max-age=3600" }
  /:       { Cache-Control: "public, max-age=3600" }
```

**`ssg migrate` names the engine's own error.** A failed run now ends with
wpexporter's `Error:` line (a DNS failure, a refused connection) instead of
advice to upgrade an engine that is already current. The upgrade advice appears
only when the engine rejected a flag. A script that matched the old
`If the failure names an unknown flag` text should match `wpexporter failed:`.

**Symlinks in the output directory are skipped.** The `<picture>` pass, the
output checks (`check_images`, `check_meta` and the rest) and fingerprinting now
work through the output directory without following symlinks. A symlinked page
used to be rewritten *at its target*, which could be outside the output. ssg
never writes symlinks itself, so this only matters if you add them to the output
by hand.

</div>

<div class="upgrade-step" data-since="1.8.62">

### 1.8.62 — a header allows your own origin, overrides merge, and checks see more

**`Permissions-Policy` allows the site itself.** The default `/*` block now
sends `geolocation=(self), microphone=(self), camera=(self)` where it sent
`()`. The empty list disabled those APIs for your own pages too, so a "use my
location" button was refused without the visitor ever seeing a prompt. Framed
third parties are still blocked, and the browser still asks. If you want the old
policy, set it back:

```yaml
headers:
  /*:
    Permissions-Policy: "geolocation=(), microphone=(), camera=()"
```

**A `headers:` override merges into the default block instead of replacing
it.** The example above now changes one header and keeps the other four. If you
had restated all of them, the output is the same. If you left a header out *to
remove it*, it now stays: give it an empty value (`X-XSS-Protection: ""`) to
remove it.

**`check_links` reads stylesheets.** `url()` and `@import` in every `.css` file
of the output are checked like an `href`, resolved against the stylesheet. A
site with `check_links: strict` or `strict: true` whose CSS names a file that
does not exist now fails, with the stylesheet and line in the report. The
bundled themes pass.

**`strict: true` also fails on frontmatter that is not valid YAML.** Such a file
was always left out of the site; it is now listed with the likely cause in every
build, and fails a strict one. The usual fix is quoting a value that contains a
colon.

**A missing `metadata.json` no longer fails a build.** It is treated as empty
and the build says so in one line. A `source:` that names no directory still
fails.

**Analytics.** An `analytics_ids` value containing `XXXX` (a placeholder such as
`GTM-XXXXXXX`) is no longer rendered. And a page that merely *mentions* an id —
a cookie notice listing `_ga_<id>` — now gets the tag; only an id inside a
`<script>` counts as the theme having wired it.

**Output that changes without a config change**, all fixes: sitemap alternates
for front pages and post listings on multilingual sites; the feed
autodiscovery link names the page's language feed and the built-in feed takes
`title:` as its name; the generated 404 uses the default language; a page
slugged `404` has `/404.html` as its canonical; root `.Translations` sets
`IsCurrent`.

</div>

<div class="upgrade-step" data-since="1.8.60">

### 1.8.60 — `--watch` rebuilds less, and one external-source mode is stricter

**`outputs:` grew a second shape.** The flat list you have means exactly what it
meant. A map per content type is new, and so are the `txt` format and
`outputs_custom`. `markdown_publish: true` is unchanged.

**The new frontmatter keys are additive.** `relations:`, `version:`,
`version_of:` and `outputs:` do nothing unless a file uses them, and they stay
readable at `.Extra.*` as well, so a template already reading `.Extra.version`
keeps working. One behaviour to know if you adopt versions: superseded pages
gain a canonical pointing at the latest.

**Render hooks are opt-in by config.** Without `render_hooks:` the Markdown
renderer is untouched and the output is byte for byte what it was. With one, the
named node kind is rendered by your template instead. See docs/RENDER_HOOKS.md.

**Components are opt-in by a directory.** If your project has a `components/`
directory it is now loaded (see docs/COMPONENTS.md); if it does not, nothing
changes. One thing to know either way: content that quotes `{{< something >}}`
is safe — an unknown call is left as written, and calls inside code blocks are
not calls.

**A new flag, off by default.** `ssg --http --watch --edit` opens the browser
editor (docs/EDITING.md). Nothing changes for a build that does not pass it: the
theme attributes it uses are stripped from every published page, which the
golden corpora check.

**One validation is stricter, deliberately.** An external source with
`mode: content` that is not a CMS used to load and silently stay data. It now
needs a `content_map` and is refused without one, because with GO-098 that mode
finally does what it says. If you have such a source, either add the mapping
(docs/EXTERNAL_SOURCES.md, "Records as pages") or drop the `mode: content` line
that was doing nothing.

**`--watch` now rebuilds incrementally.** After its hash check says something
changed, it renders only the pages that change can reach, instead of the whole
site. The output is the same tree either way — a property test asserts that byte
for byte over random sequences of edits — so there is nothing to change in a
project. What you will notice is a line naming the decision, either
`🧩 Incremental: 1 changed file(s) affect 1 output(s)` or `🧩 Full build: …`
with the reason.

A build is full whenever the answer is not certain: a changed template or
partial, a changed config, a file the last build never saw, `--clean`, or
content from MDDB, external sources or a CMS import. `ssg graph` prints which of
those applies to your site, and `ssg --incremental` asks for the same narrowing
in a one-shot build. The graph lives in `.ssg-cache/graph/`, is listed by
`ssg cache stats`, and deleting it costs one full build. See docs/INCREMENTAL.md.

If you script around the watcher's output, note that `ssg profile page /url/`
now ends with a `built from` list read from that graph, where it used to say the
dependency tree required GO-094.

**Otherwise purely additive.** `ssg config view|set|unset` reads and edits the config from
the command line. One behaviour change worth knowing: the MCP `designer_config_set`
tool now writes through the same editor, which splices the change into the text
instead of re-encoding the document — so an edited config keeps its blank lines
and comment alignment where it used to lose them. Nothing about which keys that
tool may write has changed.

`--profile` (or `profile: text`) reports where the build's
time went, and `--profile=json` writes `build-profile.json` beside the project
for `ssg profile page /url/` and for CI to archive. Off by default, and it
changes no output.

`ssg mcp` gains `site_dependencies`, which answers what a page was built from
or what editing a file rebuilds. It reads `.ssg-cache/graph/` rather than the
published site graph, so it needs no configuration beyond a completed build,
and dependencies stay out of the public `site-graph.json` on purpose.

`site_graph: true` publishes a `site-graph.json` describing
the whole site and adds `site_*` tools to `ssg mcp`; off by default. Under the
hood `routes.json` and `llms.txt` are now derived from that same model — their
output is byte-identical, which the golden corpora check.

A content page may now carry `paginate:` in its frontmatter
and be written as `/slug/`, `/slug/page/2/`, … through its own layout, with
`.Pager` and `.Posts` in scope. A page that does not set it renders exactly as
before, and `paginate` in the site config keeps meaning what it meant for the
generated listings. The golden baseline is byte-identical.

One thing to know if you write a shared layout: `.Pager` is nil on an ordinary
page, so guard it — `{{ with .Pager }}…{{ end }}` — the way `category.html`
already does.

</div>

<div class="upgrade-step" data-since="1.8.59">

### 1.8.59 — shorter meta descriptions, and comments that survive minification

**Your meta descriptions may get shorter, and that is the fix.** A page with no
`excerpt:` of its own gets one derived from its first paragraph, and that was
capped at 200 characters while ssg's own `check_meta` flags anything over 160.
The cap is 160 now, so the default path passes the default check. If you were
relying on the longer form, set `excerpt:` explicitly — it is unchanged and
still wins.

**If you emit a host directive through `safeHTML`, check it is in your output.**
It was being deleted by `minify_html`, so `<!--email_off-->` and friends worked
locally and vanished in production. They survive now. If you worked around it
with `<!--htmlmin:ignore-->`, that still works and you can drop it. A host that
reads a directive ssg does not know about:

```yaml
minify_html_keep_comments: [acme:begin, acme:end]
```

**You can finally declare a social card without a migration.** `marketing:` is a
config block:

```yaml
marketing:
  og_image: "/img/card.png"     # 1200×630
  og_site_name: "Example"
```

Values win over anything `ssg migrate` recorded, field by field. If you use
`ssgtheme`, it now emits `og:image` and `twitter:image` from a page's
`featured_image` or that default — **and drops `twitter:card` to `summary` when
there is no image anywhere**, which is a visible change if you had it set to
`summary_large_image` with nothing to show. Set `marketing.og_image` to get the
large card back.

</div>

<div class="upgrade-step" data-since="1.8.58">

### 1.8.58 — two settings start doing what they said, and the sitemap can be split

**Nothing to configure.** Both changes make an existing setting take effect, so
the only sites that see a difference are the ones that had already asked for it.

**`taxonomies: { tag: { sitemap: false } }` now works.** It parsed and did
nothing on the built-in `category` and `tag`, so if you set it and moved on,
those archives have been in your `sitemap.xml` ever since — and they will
disappear from it on this build. That is the behaviour you asked for; if you had
worked around the old bug by making the archives indexable, you can undo that.
`archive` is still the separate switch that decides whether an archive is written
at all, and `author` is not configurable this way.

**A site using `series:` gains sitemap entries.** Series archives have always
been written and linked, and were in no sitemap — the only built-in taxonomy
with no code path listing it. They appear now, one entry per series, honouring
`taxonomies: { series: { sitemap: false } }` if you would rather they did not.
Nothing else about them changes.

**Sub-sitemaps are new and entirely opt-in.** `sitemaps:` declares files with
their own selection and turns `sitemap.xml` into the index; `sitemap_max_urls`
lowers the per-file ceiling. A site that sets neither writes exactly the file it
wrote before, byte for byte. The one behaviour that changed without asking: a
site whose sitemap exceeded **50,000 URLs** was publishing a file crawlers
reject, and is now split and indexed instead. See
[CONFIGURATION.md](CONFIGURATION.md#splitting-the-sitemap-sitemaps-sitemap_max_urls).

**A `static_sources` entry with `sitemap: true` now carries a `<lastmod>`.** It
never did, because the date came only from git. It now falls back to the source
file's modification time.

**A new warning may appear if you use `lastmod_from_git`:**

```text
   ⚠️  lastmod_from_git is on, but git could not date app/index.html — using the file's modification time instead
      git has to be on PATH; a strictly confined snap cannot see the host's copy.
```

If you see it, your sitemap dates have **not** been coming from Git — they were
falling back all along, silently. The usual cause is running ssg from the snap,
which cannot see `git` at all. Switch to the DEB, the tarball or the Docker image
on a site that depends on commit dates.

</div>

<div class="upgrade-step" data-since="1.8.57">

### 1.8.57 — one file may change shape, and three things become possible

**Nothing to configure**, and nothing that was working stops.

**`_routes.json` may lose rules — deliberately.** Cloudflare rejects a routes
file whose rules overlap, so a rule already covered by a splat in the same list
is now folded into it: `/api/contact` and `/api/consent/*` beside `/api/*` are
published as `/api/*` alone. The build names what it absorbed. If your site
deployed before, it still deploys and routes identically; if it did **not**
deploy — *"Overlapping rules found"* — this is the fix, and you can drop the
workaround of repeating every specific route on the middleware worker.

**Three things a theme could not do before.** All additive; no existing template
changes meaning.

- `int` and `float` convert a string to a number, so `[reviews limit="3"]` can
  feed `first (int .Attrs.limit)`. `add`/`sub`/`mul`/`div` also accept a numeric
  string now, so `{{ add 1 .Attrs.offset }}` works with no conversion.
- A shortcode can read `.SiteData` (the `data/` files) and `.ExternalData`, call
  the theme's partials with `{{ template "card" . }}`, and use the collection
  helpers. **`.Data` inside a shortcode is unchanged** — it is still the
  `shortcodes:` entry's own `data:` map, which is why the site-wide tree arrived
  under a different name.
- A `static_sources` entry takes `sitemap: true` (and an optional `priority`),
  which lists a verbatim HTML document in `sitemap.xml`. Opt-in: nothing you
  publish today is listed unless you ask.

**If a comment you wrote is missing from your output, it always was.**
`html/template` strips HTML comments while parsing, which silently removed
Cloudflare's `<!--email_off-->`, SSI/ESI markers and anything similar. This
release documents it rather than changing it; emit such a comment through
`safeHTML`:

```gotemplate
{{ "<!--email_off-->" | safeHTML }}
```

</div>

<div class="upgrade-step" data-since="1.8.56">

### 1.8.56 — your sitemap gains entries, `id 1` stops being special, and empty canonicals get reported

**Nothing to configure.** Three fixes change what a rebuild publishes, and each
one adds something that was missing rather than taking anything away.

**`sitemap.xml` now names the post listing.** A site using `posts_page: blog`
publishes `/blog/` — a real, indexable document, and usually the most linked
page after the home page — and the sitemap never mentioned it. It appears now,
at priority `0.9`, first page only. A listing whose rendered HTML says `noindex`
still stays out. Without `posts_page` nothing changes: the listing is the site
root, which the front-page entry already named.

**Category id 1 is an ordinary id.** The sitemap, the per-category Atom feeds
and the `isValidCategory` / `hasValidCategories` template helpers all used to
skip category **id 1**, on the assumption that it is WordPress's *Uncategorized*.
Any exporter numbering categories from 1 puts a real term there, and that term's
archive was rendered and linked but silently absent from the sitemap and given
no feed. The catch-all is now recognised by what it is — slug or name
`uncategorized`, `bez-kategorii` and their translations — so:

- an archive at id 1 gains a sitemap entry and a `feed.xml`;
- a catch-all term at any id loses them, if it had them;
- `{{ if hasValidCategories . }}` in a theme starts rendering the category block
  for posts filed only under a real id-1 category, and stops for posts filed only
  under a catch-all that used to slip through on a different id.

If your `metadata.json` was renumbered to work around the old behaviour, you can
put the ids back.

**A category feed moves if its archive is not at `/category/<slug>/`.** The
per-category feeds were addressed by slug while the archive is written where the
source site served it, so a category with its own `link:` had its feed at
`/category/<slug>/feed.xml` next to no archive. The feed now sits beside the
archive — `/projects-archive/feed.xml`, `/category/rooms/kitchens/feed.xml` — and
a term whose archive was never rendered no longer gets one. Only sites using
category `link:` or nested categories see any file move; if you linked a feed URL
by hand, check it.

**A new warning may appear, and it is worth reading.** Every build now says so
when a page ships `<link rel="canonical" href=""/>`, or an empty `og:url` or
`twitter:url`:

```text
   ⚠️  10 page(s) name their own URL with an empty value
      category/air-conditioning/index.html → <link rel="canonical">, og:url
```

It is a warning, never a build failure, and it needs no configuration. If it
fires on your archives, the canonical fix above is the answer; elsewhere it means
a template names a value its context does not carry.

**Archives carry `.CanonicalURL`.** Themes had no way to get an archive's own
URL, so `<link rel="canonical" href="{{ .CanonicalURL }}"/>` in `category.html`
silently rendered `href=""` — Go templates resolve a missing map key to empty. If
your archives shipped an empty canonical, this release fills it in with no theme
change. Themes reconstructing the URL by hand can drop that code; the built-in
value is the path the archive was actually written to, which is also right for a
category with its own `link:` and for a nested one. `authorURL` is new alongside
it, for bylines that were hardcoding `/author/<slug>/`.

</div>

<div class="upgrade-step" data-since="1.8.47">

### 1.8.47 — check one thing if you run `ssg mcp --listen`

**Nothing to configure**, and the golden baseline is byte-identical. Two changes
are worth a minute of attention, though.

**The MCP endpoint is now always authenticated.** `ssg mcp --listen=…` mints a
bearer token when neither `--token` nor `$SSG_MCP_TOKEN` supplies one —
including on a loopback listener, which used to be the one case that got none.
If you were relying on an unauthenticated loopback endpoint, your client now
needs the token; read it from the startup line, or better, set it yourself:

```sh
SSG_MCP_TOKEN=… ssg mcp --listen=127.0.0.1:7823 --no-stdio
```

A minted token is new on every start, so a long-running deployment should set
the variable rather than copy a printed value. The startup line says which
happened — *"Minted for this run"* means the secret you thought you passed did
not arrive, and in a supervised deployment that is the line to alert on.

**The preview now serves your `_redirects` and `_headers`.** `ssg --http` reads
both files out of the output directory, so a redirect finally answers locally
the way it will in production. Two consequences on a site that has rules:

- a path covered by a redirect rule now redirects in the preview instead of
  serving the file that sits there, matching Cloudflare Pages;
- the default `_headers` caches `/` and `/*.html` for an hour, so the preview
  reports that too. Pages carrying the live-reload script are exempt.

If you would rather the preview not honour a rule, the rule is the thing to
change — the preview is now telling you what the deployment will do.

</div>

<div class="upgrade-step" data-since="1.8.46">

### 1.8.46 — nothing to do

Built with Go 1.27 and a little less work per page. No configuration, no output
change: the golden baseline is byte-identical.

</div>

<div class="upgrade-step" data-since="1.8.45">

### 1.8.45 — two defaults changed, and both change output

Nothing to configure, but **two things are now on by default** and both alter
what is published. Neither touches a site that was already clean — the golden
baseline is byte-identical across every corpus — but a site carrying either
problem will see its output change:

- **Invisible characters are removed from generated HTML.** Zero-width spaces,
  bidi overrides, tag characters, soft hyphens and exotic-width spaces. If your
  content deliberately publishes one *outside* a code block, it will now be
  taken out; put it in a code span, or set `sanitize_output: off`. Run a build
  first — it reports exactly what it would remove, and `sanitize_output: warn`
  reports without changing anything.
- **EXIF, IPTC and XMP are stripped from published JPEGs.** If you publish
  photographs and want their camera settings visible, set
  `image_metadata: keep`. Otherwise this removes GPS coordinates and serial
  numbers you probably did not mean to publish.

`ssg mcp` also speaks the 2026-07-28 protocol shape now, **alongside** the older
one. A client that has not moved is answered exactly as before; nothing to do.

</div>

<div class="upgrade-step" data-since="1.8.44">

### 1.8.44 — nothing to do

`ssg mcp` still speaks stdio by default and still declares the version a client
asks for; the network transport runs only with `--listen`. The migrate flags are
additive. The one visible change is that a **newly scaffolded** theme now
contains `css/style.css` and `js/main.js` — files its templates always linked and
nothing wrote. An existing theme is untouched: an asset already on disk is never
overwritten, so a theme you have edited keeps its own stylesheet.

If you have been living with an unstyled scaffolded site, delete the theme
directory and rebuild to get the new one, or copy the two files across.

</div>

<div class="upgrade-step" data-since="1.8.43">

### 1.8.43 — nothing to do

`ssg daemon` is new and runs nothing unless you write a `.ssg_projects` file, and
the build may now report Markdown it never read — a directory under your source
that is neither `pages/` nor `posts/`. That report names the `content_sources:`
block that loads it. Nothing that was building stops building, and nothing that
was silent starts failing.

</div>

<div class="upgrade-step" data-since="1.8.42">

### 1.8.42 — `repair` and `check_markup` may report pages they used to pass

Nothing to configure. Two things can newly speak up, and in both cases what they
report has been shipping:

- **`ssg repair` now finds fenced markup**, not only indented markup. A page
  whose exported body carries a stray code fence renders as source from that line
  on, and `repair` used to walk past it. `ssg repair` (dry run) tells you which
  pages; `ssg repair --fix` removes the fence markers and leaves the markup, the
  same shape as the existing dedent. A fence you wrote on purpose — ```` ```html ````,
  or any fence in a prose document — is never touched.
- **`check_markup` names the cause**, "indented as code" or "fenced as code". On
  `check_markup: strict` a page with a swallowing fence now fails the build where
  it previously passed. Drop to `warn` if you need the build green while you fix
  the sources.

**`type_archives` is new and off**, so a custom post type's section is not built
unless you ask — with one exception worth knowing: if your
`content/<source>/metadata.json` carries `custom_types[].has_archive`, the
archives it declares are built automatically. **wpexporter 1.8.15 writes it**, so
re-exporting a migrated site gives you those sections without touching the
config. On an older export, declare them yourself:

```yaml
type_archives:
  realizacje: true
```

</div>

<div class="upgrade-step" data-since="1.8.41">

### 1.8.41 — check your `domain` if the build now warns about it

Nothing to change unless your `domain` carries a scheme or a trailing slash. If
it does, the build now says so and corrects it:

```
⚠️  domain "https://example.com" is not a bare host — using "example.com".
```

**The URLs your site publishes will change** — from `https://https://example.com/…`
to `https://example.com/…` in the canonical tag, `og:url`, the sitemap, the
JSON-LD `@id` and the feed. That is the correction, not a regression: the old
ones were never reachable addresses. Worth knowing anyway, because a sitemap
already submitted to Search Console carried them.

Fix the value in `.ssg.yaml` (or the positional argument) to silence the
warning:

```yaml
domain: "example.com"   # not https://example.com
```

A port (`example.com:8080`) and a subdirectory deploy (`example.com/blog`) are
left alone — the first is part of the host, the second is deliberate.

</div>

<div class="upgrade-step" data-since="1.8.40">

### 1.8.40 — `check_schema` may report pages it used to pass

Nothing to change unless you use `schema_defaults` **and** your theme writes
JSON-LD of its own. If it does, `check_schema` will now name every page in a
section whose declared `@type` reached the output nowhere — which is most likely
a real gap that has been shipping, not a new false positive: a theme that emits
any `application/ld+json` block turns auto-injection off for the whole page.

Emit the derived data beside your own block:

```gotemplate
<script type="application/ld+json">{{ toJSON .Schema }}</script>
{{ partial "schema-faq" . }}
```

`.Schema` is new in this release: the merged structured data SSG would have
injected, in precedence order, so the theme does not have to rebuild it.

On `check_schema: strict` this turns a previously passing build into a failing
one. If you need the build green before you can fix the theme, drop to
`check_schema: warn` for the interim — the finding is the same, it just does not
stop the build.

</div>

<div class="upgrade-step" data-since="1.8.39">

### 1.8.39 — the front page honours pinned posts, and date archives exist

Two things that were supposed to work in earlier releases now do, so output can
change **for sites that asked for them**:

- **A pinned post moves to the top of the front page** and of `.Site.Posts`. In
  1.8.38 it already led every category and tag archive; it stood wherever its
  date fell on the front page. If your theme marks the pinned entry with
  `{{if .Sticky}}`, it will now appear first there too. A site with no
  `sticky: true` in any post is byte-identical.
- **`date_archives: true` starts writing `/YYYY/` and `/YYYY/MM/`.** The key was
  accepted and nothing was generated, so a site that set it has been building
  without those pages. They appear on the next build. A page of your own that
  already owns such a URL keeps it, and the build says so. If you do not want
  them, remove the key — the default is `false`.
- **Feeds go back to chronological order.** Pinning reached `/feed/` in 1.8.38,
  which WordPress does not do. Nothing to change; a pinned older post simply
  stops appearing at the top of the feed.

Nothing to do for the engine change: `ssg migrate` now runs the newest wpexporter
it can reach. Snap users who want an engine ahead of the snap's rebuild cadence
can install one into their home directory and it will be used:

```bash
go install github.com/tradik/wpexporter/cmd/wpexporter@latest
```

`--engine /path/to/wpexporter` (or `SSG_WPEXPORTER`) picks one explicitly.

</div>

<div class="upgrade-step" data-since="1.8.38">

### 1.8.38 — `ssg migrate` needs wpexporter 1.8.11

An older engine is now refused before the migration starts, instead of producing
an export that looks complete and is not. **Snap users: nothing to do** —
`snap refresh static-site-generator` carries a current engine. Otherwise:

```bash
go install github.com/tradik/wpexporter/cmd/wpexporter@latest
```

Nothing else in this release requires action: pinned posts, the numbered pager
and the `<title>`-in-`<script>` warning are all additive.

</div>

<div class="upgrade-step" data-since="1.8.37">

### 1.8.37 — paginated category archives, and posts_page takes its address

If you set `paginate`, category archives are now paginated too: an archive with
more posts than the page size grows `/category/<slug>/page/2/` and so on, where
before it was one long file. **Nothing to do** — the archive's first page keeps
its address; a site without `paginate` is untouched.

If you set `posts_page` **and** have a page document at that same address, the
listing now takes the URL and the page is not written. That is what WordPress
does with its assigned "Posts page", and the build names both documents so you
can rename the page or change the key if you wanted the page instead.

</div>

<div class="upgrade-step" data-since="1.8.36">

### 1.8.36 — the dev server stops inventing directory indexes

A directory with no `index.html` now answers **404** instead of listing its file
names. That matches every host this project deploys to; the listing only ever
appeared locally, and it made a missing page look like a working one. Nothing to
do — unless you relied on browsing `output/` through the dev server, in which
case use a file manager or `ls`.

Date archives (`/YYYY/`, `/YYYY/MM/`) are **opt-in**: set `date_archives: true`
to publish them. Existing sites are untouched.

</div>

<div class="upgrade-step" data-since="1.8.35">

### 1.8.35 — category archives follow the source site's own address

If your `metadata.json` records a `link` for a category (every WordPress
migration does), its archive now renders at that address rather than under
`/category/`. **This changes archive URLs for migrated sites** — which is the
point: those are the addresses the content, the menu and the search results
already point at. The built-in path is emitted as a 301, so nothing that
pointed at the old form breaks. A site whose categories carry no `link` is
untouched.

The bundled themes now render `.Site.Menus.primary` when a migration brought
navigation across, and the comment thread on posts. Your own theme is
unaffected; both are opt-in by virtue of being in the theme you choose.

</div>

<div class="upgrade-step" data-since="1.8.34">

### 1.8.34 — nested categories move to their real address

A category with a `parent` now renders at `/category/<parent>/<child>/`, the
address WordPress served, instead of a flat `/category/<child>/`. **If your
`metadata.json` nests categories, those archive URLs change** — the flat path
is emitted as a 301 in `_redirects`, so existing links keep working on hosts
that honour it (Cloudflare Pages, Netlify). A site whose categories are all
top-level is untouched.

### 1.8.34 — migrated sites can keep their navigation

`ssg migrate` now accepts `--auth-user`/`--auth-pass` (or `--auth-token`) and
brings the source site's menus with the content — WordPress refuses them to an
anonymous caller, which is why migrated sites came up with no navigation at
all. **Nothing to do** for an existing site; to gain the navigation, re-run the
migration with credentials (an application password).

Themes read menus as `.Site.Menus.<location>`. The bundled themes start
rendering them in 1.8.35 — a theme file is read by whichever ssg you run, so it
may only use fields the previous release already had; your own theme can use
them now.

</div>

<div class="upgrade-step" data-since="1.8.33">

### 1.8.33 — comments migrate, and the dev server takes the next free port

`--content` now accepts **`comments`** for real: with **wpexporter 1.8.5 or
newer** they land in `content/<source>/comments.json`, addressed by page URL.
Older engines do not know `--no-comments`, so a `--content` selection that
leaves comments out will fail against them — **upgrade wpexporter** alongside
ssg (`snap refresh wpexporter`, or `go install
github.com/tradik/wpexporter/cmd/wpexporter@latest`).

While you are there: `--content` opts every **unlisted** kind out. If your
migration command says `--content pages,posts,media`, it has been leaving the
theme's own post types *and* the comments behind. The full list:

```bash
ssg migrate wordpress https://example.com --content pages,posts,media,custom,comments
```

`--http` no longer stops when the port is taken: it walks forward (8888 → 8889
→ …) and prints where it landed. **Nothing to do** — but a script that assumed
the exact port should read the announced address, or pin the port by freeing it
first.

</div>

<div class="upgrade-step" data-since="1.8.32">

### 1.8.32 — a migration takes only the media the content uses

`ssg migrate` now downloads the files your pages and posts actually reference
(featured images and in-content media, with their size variants) instead of the
source site's entire media library — which on a long-lived WordPress holds every
crop of every upload plus the leftovers of removed plugins.

**Nothing to do** for a site you have already migrated: this changes what a new
migration fetches, not what is on disk. Re-running one will pull fewer files
than before; pass **`--all-media`** to keep the old behaviour.

</div>

<div class="upgrade-step" data-since="1.8.31">

### 1.8.31 — builds now report unrenderable markup

`check_markup` is on (`warn`) by default — the only check that is. It names
source Markdown whose markup is indented four columns or more, which
CommonMark renders as a literal code block, so the visitor reads `</div>`
instead of the page. **You may see new warnings on content you have had for
months**; they describe what your site already serves. Fix them with
`ssg repair --fix`, or silence the check with `check_markup: ""` (or
`--no-check-markup`). It never fails a build unless you set `strict`.

Nothing else changes: `title`, `description` and `colors` are new optional
config keys, and `ssg migrate` filling them in only ever writes keys your
config does not already have.

</div>

<div class="upgrade-step" data-since="1.8.30">

### 1.8.30 — migrated sites keep their menus, and tracking stays opt-in

`ssg migrate --content …` no longer disables the site's metadata: tags, users
and menus now always ship (exclude them with `no-menus` / `no-tags` /
`no-users`). If a migration of yours came up without navigation, re-run it.

The tracking ids a migration records are rendered only when you set
`analytics: true` — they are never injected because content moved.

</div>

<div class="upgrade-step" data-since="1.8.29">

### 1.8.29 — the snap carries the migration engine

`ssg migrate wordpress` works in the snap out of the box: the engine
(`wpexporter`) ships inside it, because strict confinement cannot reach the
host's copy. **Do nothing** beyond `snap refresh static-site-generator`.

</div>

<div class="upgrade-step" data-since="1.8.28">

### 1.8.28 — `migrate` becomes a reserved subcommand

`ssg migrate <provider> <url>` migrates a live site into an SSG project
([docs/MIGRATE.md](MIGRATE.md)). **Do nothing** — unless a content source
directory of yours is literally named `migrate`: the bare positional form
`ssg migrate <template> <domain>` now runs the subcommand instead, so build
that source with `--source=migrate`.

</div>

<div class="upgrade-step" data-since="1.8.27">

### 1.8.27 — the AI cache moved under .ssg-cache/

All disk caches now live under one root: `.ssg-cache/images/`,
`.ssg-cache/external-sources/` and — newly — `.ssg-cache/ai/` (previously
`.ai-cache/`). **Do nothing**: existing AI answers are found in the old
location and adopted by copy, so nothing is re-generated and no generated
text changes. Image cache keys are unchanged (golden-tested) — no
reconversion happens on upgrade.

Two follow-ups, both optional:

- If you **committed `.ai-cache/`** for reproducible CI builds, keep it —
  it stays readable. New answers land in `.ssg-cache/ai/`; commit that path
  going forward (or set `ai.cache_dir` explicitly to keep one location).
- Once a build has run, `.ai-cache/` contents are duplicated and the old
  directory can be deleted: `ssg cache stats` shows it as `ai (legacy)`
  while it exists.

New CLI for all of it: `ssg cache stats`, `ssg cache clean
[--namespace=images|external-sources|ai]`, `ssg cache gc [--dry]`.

</div>

<div class="upgrade-step" data-since="1.8.26">

### 1.8.26 — `{{ .Content }}` renders, and frontmatter `excerpt:` is read

Two long-standing bugs are fixed, and each shows up as a diff rather than an error:

**Root `.Content` now renders.** In `page.html`/`post.html` the root `.Content`
was raw Markdown wrapped as HTML, so a theme printing `{{ .Content }}` shipped
literal `## headings` and `**bold**`, while `{{ .Content | safeHTML }}` raised a
type error. Now `.Content` is the rendered HTML and `safeHTML` also accepts an
already-rendered value, so both forms work. The bundled themes use
`{{ .Post.Content | safeHTML }}` and are unaffected; a theme that carried the
workaround keeps working.

**Frontmatter `excerpt:` is read.** A frontmatter `excerpt:` used to vanish into
`Extra` and never reach `page.Excerpt` — empty meta descriptions, card summaries
and feed summaries on WordPress migrations. It now fills the excerpt (a `##
Excerpt` section still wins), and `auto_excerpt` derives one from content that
opens with a raw-HTML block.

**Do nothing** — but expect summaries, meta descriptions and feed entries that
were blank to gain text. If you had worked around the empty excerpt by writing a
`## Excerpt` section, that section still takes precedence.

On the snap, `webp: true` now works under strict confinement (cwebp is bundled) —
refresh the snap.

</div>

<div class="upgrade-step" data-since="1.8.25">

### 1.8.25 — the dev server reloads the browser itself

`ssg --http --watch` now injects a tiny live-reload client into every served
page: after a successful rebuild the tab refreshes on its own, and a failed
build shows an error bar with the message instead of silently serving the stale
page. Nothing is written to `output/` for this — the script is added only to the
served HTML, never to the files on disk or to the published `.md` copies.

**Do nothing** — it is a development convenience and production output is
unchanged. Pass `--no-auto-reload` (or set `auto_reload: false`) if you would
rather refresh by hand.

The rest of 1.8.25 is opt-in and needs no action: `markdown_publish` (a Markdown
copy of every page plus `llms.txt`, for AI agents), `clean_special_chars`,
`output_encoding`, `robots_rules` and the home-page card limits are all off or
default-compatible until you enable them — see
[CONFIGURATION.md](CONFIGURATION.md) and [AI-AGENTS.md](AI-AGENTS.md).

</div>

<div class="upgrade-step" data-since="1.8.24">

### 1.8.24 — the home page now emits structured data

`seo: true` injects JSON-LD, OpenGraph and hreflang for posts and pages, but the
index was rendered without a page context, so the SEO block was skipped there
entirely — the page a crawler reaches first had none of it, and the `WebSite`
type it was supposed to carry was unreachable code.

**Do nothing**, but expect a diff: your home page gains a JSON-LD block, an
`og:url` and a canonical it did not have. If you were injecting those from your
own theme, check you are not now emitting them twice — SSG skips its own block
when the page already provides one, so a theme that emits `og:title` is left
alone.

Site-wide `schema:` defaults reach the home page for the first time too.

</div>

<div class="upgrade-step" data-since="1.8.23">

### 1.8.23 — rebuild if you minify JavaScript

`--minify-js` stripped comments with a regex, which cannot tell a comment from
the same characters inside a string. So this

```js
function f() { return "/*" + "x" + "*/"; }
```

minified to `return "";` — the scan ran from the `/*` in the first literal to
the `*/` in the third and took the closing quote with it. **The damaged output
often still parses**, so the build reported success and nothing in it warned.

**If you use `--minify-js` (or `--minify-all`), rebuild and redeploy.** Anything
already published may be silently altered, and the shapes most at risk are
vendored libraries — a CSS-comment parser holds `/*` and `*/` in strings, which
is how this was found. Grepping your deployed JS for an unterminated string is
not practical; rebuilding is.

**If you disabled JS minification to avoid this, you can turn it back on.**

CSS was affected the same way (`content: "/*"` is legal), and is fixed too.

</div>

<div class="upgrade-step" data-since="1.8.23">

### 1.8.23 — `.md` link rewriting got narrower and follows `pretty_urls`

Three things changed, all of them output:

**Absolute URLs are no longer rewritten.** Any href ending in `.md` used to be
matched on its filename, so a link to a page's own history on a code host became
a link to the page containing it. `check_links` passed, because the target
existed. **Check any external `.md` link you have** — it was pointing at the
wrong place and now points where you wrote it.

**Rewritten links follow `pretty_urls`.** With `pretty_urls: strip` a rewritten
`[CONTRIBUTING.md](./CONTRIBUTING.md)` now emits `/contributing`, not
`/contributing.html`. If `check_redirects` was reporting those, it will stop.

**`check_orphans` stops reporting false orphans.** With `pretty_urls` set and a
nav linking `/validator`, every page was reported as an orphan while
`check_links` resolved the same links. If you switched the check off because of
that noise, it is worth switching back on.

**Do nothing** for any of these — they are corrections. The first is the one to
look at, because it changed where a link goes.

</div>

<div class="upgrade-step" data-since="1.8.22">

### 1.8.22 — `related`'s three-argument form is now `relatedIn`

Two different functions were registered under the name `related`, and the
two-argument one won. So the three-argument form the reference documented never
ran: a theme using it failed with *"wrong number of args for related"*, every
post was skipped, and the build still reported success — which on a first build
reads as though the content never loaded.

**If you use `related page n`, do nothing** — that is the form that always ran,
and it is unchanged. **If you followed the old reference and passed a
collection**, the name is now `relatedIn`:

```gotemplate
{{ .Site.Posts | relatedIn .Page 3 }}
```

The two rank differently, which is why both survive rather than one being
dropped: `related` scores shared tags and keywords over the site's own posts,
`relatedIn` scores shared tags (3) > categories (2) > same author (1) over the
collection you hand it.

</div>

<div class="upgrade-step" data-since="1.8.22">

### 1.8.22 — `formatDate` actually formats

It never did: every non-string fell through to Go's `%v`, and `Page.Date` is a
`time.Time`, so themes rendered `2017-05-13 20:36:46 +0000 UTC` — including
inside `datetime` attributes, where it is not valid HTML.

**Your dates will change appearance.** The default is now `13 May 2017`, and a
layout is accepted:

```gotemplate
{{ formatDate .Date }}                {{/* 13 May 2017 */}}
{{ formatDate .Date "2006-01-02" }}   {{/* 2017-05-13 */}}
```

A zero date now renders empty instead of `1 January 0001`. Strings are still
passed through untouched, so a theme that pre-formats its dates is unaffected.

</div>

<div class="upgrade-step" data-since="1.8.22">

### 1.8.22 — a `404.html` is generated

Static hosts answer an unmatched path by falling back to `index.html` **with a
`200`** unless the output contains a `404.html`, so every dead URL read to a
crawler as another live copy of the home page.

**Do nothing** — a minimal one is generated, and a page slugged `404` still
takes precedence. If you deliberately want none:

```yaml
not_found_off: true
```

Note the new file in your output; a deploy diff will show it once.

</div>

<div class="upgrade-step" data-since="1.8.22">

### 1.8.22 — `pretty_urls` now decides what a page says about itself

It used to feed link checking only, so a site on a host that strips extensions
published canonical tags, `og:url`, JSON-LD and a sitemap naming URLs that
`308` — the one thing a canonical must not do. Those now name the URL the host
actually answers.

**Check which host you have.** `pretty_urls: true` still means what it always
meant — strip `.html` *and* add a trailing slash. Cloudflare Pages does **not**
add the slash, so on Pages the accurate setting is:

```yaml
pretty_urls: strip        # /docs/intro.html → /docs/intro
```

| Value | Host behaviour |
|---|---|
| `false` / `off` | Serves files literally |
| `strip` | Drops `.html`, no trailing slash (Cloudflare Pages) |
| `true` / `strip-slash` | Drops `.html`, adds the slash |

If you leave `true` on a host that does not add the slash, your canonical tags
will name URLs that redirect — the situation this release exists to fix. Feed
entry IDs deliberately keep the raw form, so subscribers are not re-delivered
every post.

</div>

<div class="upgrade-step" data-since="1.8.22">

### 1.8.22 — the bundled theme reads `variables.gtm_id`

`ssgtheme` had the Tag Manager container ID hardcoded, so using GTM meant
editing the theme — which put the ID in the theme rather than the site, lost it
on every theme update, and made two sites sharing the theme impossible.

**If you edited the theme to insert your container ID, move it to the config**,
or Tag Manager will stop loading:

```yaml
variables:
  gtm_id: GTM-XXXXXXX
```

When `variables.cookie_consent` is also set the loader is consent-gated rather
than live, since the container request is itself a third-party call made before
any choice.

</div>

<div class="upgrade-step" data-since="1.8.18">

### 1.8.18 — `sitemap.xml` drops pages marked `noindex`

A page whose rendered HTML carries a `noindex` robots directive is no longer
listed in the sitemap. Submitting a URL you have asked search engines to ignore
is a contradiction, so the two now agree.

**Do nothing** unless you were relying on those URLs being listed for something
other than search — a link checker or a warm-up crawler reading `sitemap.xml`
will see fewer URLs than before.

In the same release, `seo: true` fills a missing meta description from the
front-matter excerpt instead of leaving it out. If you deliberately shipped
pages with no description, they now have one.

</div>

<div class="upgrade-step" data-since="1.8.17">

### 1.8.17 — builds render in parallel by default

Rendering now uses a worker pool sized to the machine. Output is byte-identical
to the sequential build, which is enforced by `make determinism` on every
change, so this is a speed change and not an output change.

**Do nothing.** If you need the old behaviour — a constrained CI box, or
debugging — turn it off:

```bash
ssg --workers=0 …          # or build_workers: 0 in the config
```

Unset means "one worker per CPU"; `0` means sequential; any other number is
taken exactly.

</div>

<div class="upgrade-step" data-since="1.8.15">

### 1.8.15 — `rewrite_md_links` defaults to on

A relative `.md` link in your content is rewritten to the final output URL. It
had to be switched on before; now it is on unless you switch it off.

**Do nothing** in almost every case: a raw `.md` link in a built site either
404s or serves the Markdown source, so the old default was rarely what anyone
wanted. Opt out only if you were deliberately shipping `.md` links:

```yaml
rewrite_md_links: false
```

The rewriting itself did not change — only whether it runs by default.

</div>

<div class="upgrade-step" data-since="1.8.7">

### 1.8.7 — `seo_off` does what it says again

Between 1.8.2 and 1.8.6, `seo_off` and `--seo-off` were accepted but did
nothing, because SEO injection had become opt-in and there was nothing left to
turn off. From 1.8.7 the key is honoured again and forces SEO off.

**Check for a stale `seo_off: true`** left in a config from before 1.8.2. It was
harmless for five releases and is not any more: combined with `seo: true` it
wins, and your OpenGraph tags disappear.

Also in this release, every value flag accepts both spellings — `--flag=value`
and `--flag value` — which undoes the 1.8.1 restriction below.

</div>

<div class="upgrade-step" data-since="1.8.2">

### 1.8.2 — SEO injection became opt-in

**This is the one most likely to surprise you.** The generator-level OpenGraph,
Twitter and JSON-LD partial is off by default. SSG will not rewrite your
rendered `<head>` unless asked.

The reasoning is that SEO injection *modifies your HTML*, unlike the sitemap and
`robots.txt`, which write separate files and stay on. Anything that edits your
markup should be something you asked for.

**If you relied on automatic OpenGraph tags, turn them back on:**

```yaml
seo: true
```

```bash
ssg --seo …
```

Skip this and the build still succeeds — it simply stops emitting the tags, so
the symptom shows up later as bare link previews on social platforms rather than
as a failure at build time. It is worth checking one page's `<head>` after
upgrading.

</div>

<div class="upgrade-step" data-since="1.8.1">

### 1.8.1 — boolean and simple string flags wanted `--flag=value`

For six releases, boolean and simple string options had to be written joined:
`--flag=value`, not `--flag value`.

**Applies only if you are landing on 1.8.1 through 1.8.6.** Going to 1.8.7 or
later, both spellings work and there is nothing to do.

</div>

<div class="upgrade-step" data-since="1.8.0">

### 1.8.0 — the mddb API key is not sent over plaintext

The HTTP client refuses to attach `Authorization: Bearer` over `http://` to a
non-loopback host; `https://` and loopback addresses are unaffected. The gRPC
client picks transport security from the scheme — `grpcs://` and `https://` get
TLS, `grpc://` and `http://` do not, a bare host gets TLS unless it is loopback
— and likewise refuses to send a key over an insecure channel to a non-loopback
host.

**If your mddb URL is `http://` on a remote host, move it to `https://`** (or
`grpcs://`). The key is otherwise dropped, and mddb answers as if you were
unauthenticated — so the failure looks like missing content, not like an auth
error.

Local development against `127.0.0.1` or `localhost` keeps working untouched.

</div>

<div class="upgrade-step" data-since="1.7.15">

### 1.7.15 — the dev server binds loopback only

The built-in server listens on `127.0.0.1` instead of `0.0.0.0`. A development
server reachable from the whole network by default is a hazard, so exposing it
is now a deliberate act.

**If you reached the dev server from another machine** — a phone on the same
Wi-Fi, a container, a colleague — say so explicitly:

```bash
ssg --http --host=0.0.0.0 --port=8888 …
```

There is a matching `host:` config key, defaulting to `127.0.0.1`.

</div>

<div class="upgrade-step" data-since="1.7.14">

### 1.7.14 — Go 1.26.5 or newer to build from source

The module's `go` directive was raised to go1.26.5 to pick up a `crypto/tls` fix
(GO-2026-5856).

**Only affects building from source.** Released binaries, packages, the Docker
image and the GitHub Action are all built for you and carry no toolchain
requirement.

</div>

<div class="upgrade-step" data-since="1.3.1">

### 1.3.1 — WebP conversion needs the `cwebp` binary

1.3.0 briefly used a native Go library; 1.3.1 went back to `cwebp`, which is
what makes static builds and cross-compilation possible without CGO.

**Install the WebP tools** if you generate WebP images:

```bash
sudo apt install webp      # Debian/Ubuntu
brew install webp          # macOS
```

From 1.3.4 the GitHub Action installs them for you, so Action users can skip
this.

</div>

</div>

## Everything else

The releases not listed above changed nothing you have to act on: new features
you can ignore, fixes, performance work, security hardening internal to SSG, and
documentation. They are still worth skimming in the
[changelog](https://github.com/spagu/ssg/blob/main/CHANGELOG.md) — features
arrive far more often than steps do.

## If an upgrade goes wrong

Releases are not deleted. Every previous version stays downloadable from the
[releases page](https://github.com/spagu/ssg/releases), so going back is a
matter of installing the older binary. Your content and config are untouched by
an upgrade, so a rollback needs no cleanup.

If a build breaks in a way this page does not explain, that is a bug worth
reporting rather than working around —
[open an issue](https://github.com/spagu/ssg/issues) with the version you came
from, the version you went to, and what the build printed.

<style>
.upgrade-picker { margin: 2rem 0; }
.upgrade-picker select { display: block; margin-top: 0.5rem; padding: 0.5rem; max-width: 22rem; width: 100%; }
.upgrade-count { margin-top: 0.5rem; font-weight: 600; }
.upgrade-step[hidden] { display: none; }
</style>

<script>
/* Progressive enhancement: the picker is hidden until this runs, so with no
   JavaScript every step is shown and the page is still complete and correct.
   Filtering only ever hides steps that do not apply. */
(function () {
  var picker = document.querySelector('.upgrade-picker');
  var select = document.getElementById('upgrade-from');
  var count = document.querySelector('.upgrade-count');
  var steps = Array.prototype.slice.call(document.querySelectorAll('.upgrade-step'));
  if (!picker || !select || !steps.length) return;

  /* Compare dotted numeric versions of any length — 1.7.8.1 sorts after 1.7.8
     and before 1.7.9, so a shorter version is not treated as larger. */
  function cmp(a, b) {
    var x = a.split('.').map(Number), y = b.split('.').map(Number);
    for (var i = 0; i < Math.max(x.length, y.length); i++) {
      var d = (x[i] || 0) - (y[i] || 0);
      if (d) return d < 0 ? -1 : 1;
    }
    return 0;
  }

  function apply() {
    var from = select.value;
    if (!from) {
      steps.forEach(function (s) { s.hidden = false; });
      count.textContent = '';
      return;
    }
    var shown = 0;
    steps.forEach(function (s) {
      /* A step applies when it landed after the version you are on. */
      var applies = cmp(s.getAttribute('data-since'), from) > 0;
      s.hidden = !applies;
      if (applies) shown++;
    });
    count.textContent = shown === 0
      ? 'Nothing to do — upgrading from ' + from + ' is a drop-in replacement.'
      : shown + (shown === 1 ? ' step applies' : ' steps apply') + ' when upgrading from ' + from + '.';
  }

  select.addEventListener('change', apply);
  picker.hidden = false;
})();
</script>

## 1.9.26: Consent Mode default comes first, and is a helper

In the ssgtheme, `variables.gtag` used to emit the Consent Mode default after
`gtag('js')` and without `wait_for_update`. Google's gtag.js guide requires the
default before any config, so it is now written first by the new built-in
`{{ consentModeDefault }}` helper, with `wait_for_update: 500` when
`cookie_consent` is configured. Nothing becomes less strict: the default is
still `denied` for all four signals. Sites without a banner see only the
reordering. Optional settings go in `variables.cookie_consent.googleConsentMode`
(`waitForUpdate`, `regions`, `defaultOutsideRegions`, `urlPassthrough`,
`adsDataRedaction`), all off or unchanged by default; the top-level variables
`consent_wait_for_update`, `consent_regions`, `consent_default_elsewhere`,
`url_passthrough` and `ads_data_redaction` are aliases.

A site with its own theme can replace a hand-written
`gtag('consent', 'default', ...)` with `{{ consentModeDefault }}`; nothing
changes unless you do. If a site overrides `partials/chrome.html`, take the
`{{ consentModeDefault }}` calls from the new one. The banner client
(`public/cookie-consent.js`) now installs the standard `gtag` shim when the page
defines none; re-copy it to get that.
