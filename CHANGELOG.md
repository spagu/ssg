# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.9.28] - 2026-12-28

### Added

- **A `poll` worker template: one question per page, answered with one click, the result shown at once (#520).** Declare `poll:` (`id`, `question`, `answers`, optional `note` and `closes`) in a page's front matter; `partials/poll.html` shows it after the content and the optional `partials/poll-strip.html` links to it from under the title. `GET /api/poll?id=` returns `{id, open, total, counts}`, `POST /api/poll` records a vote after Turnstile. Votes go to D1 (`POLL_DB`, or the newsletter's `NEWSLETTER_DB`) with no address, IP or cookie, a link such as `?o=2#poll` only pre-selects an answer, a closed poll shows its final result, and `poll.js` (en, pl, hi, de, fr) dispatches `ssg:poll` on every vote.
- **The build writes the list of polls the poll worker accepts (#520).** With `workers/poll` in `workers:`, ssg collects every `poll:` block into `functions/_ssg-polls.json` (id, number of answers, closing time), so a poll is declared once, in the page. It warns about a missing `id` or `question`, an id outside letters, digits, `-` and `_`, fewer than 2 or more than 20 answers, an invalid `closes`, over-long texts, and one id declared with different answers on two pages; `strict: true` fails the build on them.
- **comments: optional star ratings on the comment form, and hooks for themes (#533, PR #534 by @pkudel4).** With `"rating": true` in the widget config, a top-level comment may carry 1–5 stars: five toggle buttons (`aria-pressed`, labels such as "4 out of 5", filled ★ and outline ☆, 44 px targets, hidden while replying), shown beside the comment once it is approved, with strings in English, Polish, German and French. `POST /api/comments` takes an optional whole-number `stars` and refuses anything else, or stars on a reply, with `422` before any lookup or Turnstile call. `GET /api/comments?url=…&rating=1` adds each comment's `stars` and the page's `rating: {count, average}` over approved top-level comments, ready for a page's `aggregateRating`; without `rating=1` the answer and its single query are unchanged. The moderation panel shows a comment's stars. A nullable `comments.stars` column (1–5 check) and a partial index are added on first use to existing databases. Every rendered comment carries `data-id`, and a successful post dispatches `ssg:comment-posted` on the widget root with `{url, parentId}`.
- **Templates get the page's Git last-modified date as `.LastModified` (#519).** It holds the same date the sitemap writes as `<lastmod>`: the source file's last commit under `lastmod_from_git`, else the front matter's `modified`, else its `date`, and it is zero when none is known. `.Modified` keeps its meaning. The bundled theme's "Updated" line now uses it, so it no longer shows a file's modification time.
- **Minified CSS and JS keep licence comments (#523).** `minify_css` and `minify_js`, and bundles built from them, keep block comments that start with `/*!` and comments that contain `@license` or `@preserve`, so third-party copyright notices stay with the file. `minify_keep_legal_comments: false` removes every comment as before.

### Fixed

- **`minify_css` no longer changes quoted strings (#522).** Whitespace inside `"…"` and `'…'` was collapsed, and spaces next to `:`, `;`, `,`, `{` and `}` were removed, so `content: ": "` became `content:":"` and `[data-x="one  two"]` stopped matching its element. Quoted strings and the inside of an unquoted `url(...)` are now copied byte for byte, also with `sourcemap: true`. Other output is unchanged.
- **Heading ids follow `slug_transliterate` (#524).** With the switch on, Markdown heading ids fold Latin diacritics like label slugs do (`## Zażółć gęślą jaźń` → `id="zazolc-gesla-jazn"`, `## Łódź i Kraków` → `id="lodz-i-krakow"`), and the table of contents, `heading_anchors` and `#fragment` link checks follow. Off by default, where ids are unchanged. The rule for building heading ids (non-ASCII letters, duplicate numbering, explicit ids) is documented in `docs/CONTENT.md`.
- **comments: the "Replying to …" banner no longer shows before a reply or after Cancel**, and the form's focus ring in dark mode is `#7cb3ff` (it was below 3:1 against the dark background).

### Changed

- **Injected JSON-LD writes `dateModified` on pages, not only posts (#519).** It is the page's sitemap `<lastmod>`, so with `lastmod_from_git` the commit date now reaches structured data. A post without a written `modified` takes the Git commit date when it is later than `date`. Pages with no date are unchanged.
- **Dependencies updated.** `golang.org/x/crypto` 0.62.0, `github.com/yuin/goldmark` 1.8.8, `github.com/quic-go/quic-go` 0.67.0. Container images build on Alpine 3.25.1 and the current `golang:1.27.5-alpine` image. CI uses `golangci-lint-action` 10.0.0 and `action-gh-release` 3.1.0.

## [1.9.27] - 2026-12-14

### Fixed

- **A `check_links_ignore` entry ending in `/` also covers the path without the slash (#517).** With `check_links_ignore: [/m/ports/]`, a link to `/m/ports` was still reported as broken while `/m/ports/` and everything below it was skipped. The entry now covers the directory in both spellings, including full URLs on the site's own `domain`.

### Security

- **golang.org/x modules and gRPC updated.** `x/crypto` 0.61.0, `x/image` 0.49.0, `x/net` 0.65.0, `x/text` 0.45.0, `google.golang.org/grpc` 1.86.0. The gosec tool module used in CI moves from `x/net` 0.62.0, which is affected by GO-2026-7051 and GO-2026-7052, to 0.65.0, and from `x/crypto` 0.58.0 to 0.61.0. `govulncheck` reported nothing for the ssg binary before the update.

### Changed

- **CI runs the story script tests** (`make test-story`), which were local only.
- **cookie-consent: the consent log endpoint is fully tested**: IP hashing, retention, input limits and the optional Turnstile check. No change in behaviour.

## [1.9.26] - 2026-12-11

### Added

- **`consentModeDefault` template helper: Consent Mode "advanced" per Google's gtag.js guide, for any theme.** `{{ consentModeDefault }}` writes the default `<script>` (dataLayer, `gtag`, all four signals `denied`) to be placed before the Google tag / Tag Manager loader. Options live in `variables.cookie_consent.googleConsentMode`: `waitForUpdate` (ms, default 500 with a banner), `regions` (ISO 3166-1/2 codes; a `denied` regional default followed by a global one), `defaultOutsideRegions` (`denied` default, or `granted`), `urlPassthrough`, `adsDataRedaction`. Values are validated and written as literals; invalid ones warn and region codes that are not ISO-shaped are dropped. The ssgtheme's `gtag` and `gtm_id` (`advanced`) blocks now call it, so the default comes before `gtag('js')`/`gtag('config')` and carries `wait_for_update` with a banner. The docs state the gated vs ungated loader trade-off as a fact.
- **cookie-consent: standard `gtag` shim.** When the page defines no `gtag`, the banner client installs `dataLayer.push(arguments)` so the Consent Mode update still reaches the dataLayer. A page-defined `gtag` is kept.

- **`sitemap_lastmod_format: date | datetime` (#509).** `date` (default, output unchanged) writes `<lastmod>` as `YYYY-MM-DD`; `datetime` writes the full W3C datetime in UTC (`2026-12-09T17:19:47Z`) for sites that update many times a day. It applies to URL entries, sitemap index entries and hubs alike.
- **`utc` template helper.** `{{ formatDate (utc .Modified) "2006-01-02" }}` prints a date in UTC, so a "Last update" on the page agrees with the sitemap. Accepts `time.Time` and `*time.Time`.

### Fixed

- **sitemap `<lastmod>` is now cut in UTC, not in the zone the date came with (#509).** A `modified: 2026-12-10T01:19:47+08:00` is 2026-12-09 in UTC, but the sitemap wrote `2026-12-10`, a date in the future until the next morning. The page entries, the sitemap index and the hubs (home, listings, taxonomy terms) are all affected; `lastmod_from_git` uses the commit author's offset and is now normalised the same way.
- **A `<lastmod>` later than the build time is clamped to the build time and reported.** A wrong clock or a typo in frontmatter gives the same symptom; the build prints one warning with the count.
- **Atom and RSS feeds escape every URL (#513).** Attributes were written with Go's `%q` (string quoting, not XML escaping) and the Atom `<id>` was not escaped at all, so a `&` in a URL (a slug such as `q&a`, an aggregated item at `https://example.com/?p=1&utm_source=rss`) made the whole feed invalid XML. The built-in feed, declared Atom and RSS feeds (alternate, self, RFC 5005 paging links, item links, `<id>`, category terms) and the `<link rel="alternate">` autodiscovery tags now use the same `html.EscapeString` as the RSS `<link>`/`<guid>`. Feeds without such characters are unchanged; tests parse every generated feed with `encoding/xml`.
- **A date without an offset is the author's local time in the page's zone (#514).** With `timezone:` set, `date: 2024-01-01` was parsed as UTC and converted, so `America/New_York` showed 31 December and `/:year/:month/:day/` gave `/2023/12/31/`; `2024-01-01 00:30` in `Europe/Warsaw` showed 01:30. Values without an offset keep their wall clock in the page's zone (language zone, else site zone); values with an offset or `Z` are converted. Front matter, MDDB metadata and `content_map` record dates share one parser (`models.ParseDateZone`) and one place that applies the zone. Without `timezone:` nothing changes. **Behaviour change** for sites with `timezone:`: dates and permalink URLs of posts written without an offset can move; see UPGRADING.
- **Default dated post URLs and date archives use the site zone (#515).** `/yyyy/mm/dd/slug/` and the year/month/day archives were cut from the raw UTC date while permalink tokens and template `.Date` used the zone, so one post could carry two different days. All of them now use the same zoned date. **Behaviour change** for sites with `timezone:`: some post URLs move one day; the old URL is added to the page's aliases (redirect) unless another page owns it.
- **`content=` attributes are no longer double-escaped.** The `--seo` meta description fill and the edit-mode `ssg:source`/`ssg:type` markers wrote values with `%q` over `html.EscapeString`, so a backslash was doubled; they now write `"%s"` over the escape.

### Security

- **Go 1.27.5 (six standard-library advisories reported by govulncheck on 1.27.4).** `go` directive of the module, `services/tts-server` and the gosec tool module, the CI `GO_VERSION`, both Dockerfiles (tag and digest) and the documented minimum are raised to 1.27.5.

## [1.9.25] - 2026-12-09

### Added

- **cookie-consent: `outsideRegion` decides what runs where the banner is not required.** With `geoMode: "edge"`, a visitor outside the countries listed by `/api/consent/geo` and without a stored choice got no banner and no analytics. The new client key `outsideRegion` is `"deny"` by default (unchanged: nothing activates) or `"grant"`: every category counts as granted for that page view, the Consent Mode update / `ssg_consent_update` / `ssg:consent` signal goes out first and the gated scripts are activated afterwards. `grant` stores no cookie and calls no log endpoint, `ssgConsent.granted()` reports `true`, an explicit choice made through `data-cookie-settings` is stored and wins, unknown values behave as `"deny"`, and `geoMode: "always"` ignores the key. See [workers/cookie-consent/README.md](workers/cookie-consent/README.md).
- **`gtm_consent_mode` theme variable for ssgtheme.** `basic` (default, output unchanged) keeps the Tag Manager loader gated behind the cookie banner. `advanced`, next to `cookie_consent`, renders a real script that sets the Consent Mode v2 default (`ad_storage`, `ad_user_data`, `ad_personalization`, `analytics_storage` denied, `wait_for_update: 500`) before an ungated loader; tags in the container follow the consent state, and the container request is made before any choice. Any other value behaves as `basic`; without `cookie_consent` nothing changes. When `gtag` is set its default is not repeated.
- **`check_consent` reports third-party scripts and iframes that no consent gate holds back.** `check_consent: warn | strict` (`--check-consent[=warn|strict]`, off by default; `--strict` implies `strict`) reads the built HTML and lists, once per page, tag and host, every executable `<script src>`, `<iframe src>` and 1x1 `<img>` that loads from a host other than `domain` and has no `data-consent-category`, plus inline scripts that name `googletagmanager.com` or `google-analytics.com`. Scripts of type `text/plain`, `application/json`, `application/ld+json`, `importmap` and `speculationrules` are skipped, and so is an inline Consent Mode default-deny snippet. `check_consent_allow` lists hostnames (exact, or `*.example.com` for subdomains) the author declares as not needing consent. The check sees markup only: not what a loaded script does at run time, nor which cookies get set.
- **cookie-consent: declared cookies with cleanup on withdrawal and a generated policy table.** A category may carry `cookies` (`{ name, provider, purpose, duration, domain, path }`, `name` may end in `*`) and `storage` (key names). When a choice, or a stored choice on page load, does not grant a category, the banner expires its declared cookies on the host, the host with `Domain`, every parent domain and the entry's own `domain`/`path`, and removes the declared `localStorage`/`sessionStorage` keys. Only declared names are touched; `ssg_consent` and names of granted or `required` categories never are. `HttpOnly` and third-party cookies cannot be removed from script. An element with `data-cookie-table` is filled with one captioned table per category (headers translated in all five shipped languages, values inserted as text); `cookie-policy.md` shows it.
- **cookie-consent: `gpc` honours Global Privacy Control.** `"honor"` (default `"ignore"`) with `navigator.globalPrivacyControl === true` removes `gpcCategories` (default `["marketing"]`) from every grant: Accept all, the implied grant of `outsideRegion: "grant"` and a stored choice (filtered on load, the cookie is not rewritten). The dialog shows those toggles off and disabled with a translated note; `ssgConsent.gpc` reports whether the signal is honoured.
- **cookie-consent: consent record id.** With `logEndpoint` set, an explicit choice gets a random id (`crypto.randomUUID()`, else `getRandomValues`, else none), kept in the stored value (old values without it stay valid), sent in the log POST and exposed as `ssgConsent.id()`. A later choice reuses the id of the stored one, valid or not, when it passes the server's rule, so one visitor's changes share one id; each event stays its own KV entry (key `<ts>-<uuid>`, `id` is a field). `/api/consent/log` stores it as `id` only when it is a string of at most 64 characters from `[A-Za-z0-9-]`; otherwise it is dropped and the request is not rejected. All three are opt-in: without the new keys nothing changes. See [workers/cookie-consent/README.md](workers/cookie-consent/README.md).
- **cookie-consent: `reloadOnRevoke` reloads the page after a withdrawal.** Opt-in (default `false`; a category may set it too, to limit the reload to itself). When an explicit choice removes a category that the previous valid stored choice, or the implied grant of `outsideRegion: "grant"`, had granted, the banner stores the choice, sends the signal, removes declared cookies, fires the log request (already `keepalive`) and calls `location.reload()`, because scripts that already ran cannot be stopped. Never on page load and never when nothing was withdrawn.
- **cookie-consent: `statsEndpoint` counts banner views and answers without a visitor id.** Opt-in (default `""`, off; value `/api/consent/stats`, needs the Functions). The banner posts `{ "event", "version" }` only: `shown` (the dialog opened by itself, once per page load), `accept_all`, `reject_all` (Escape included), `custom`, and `reopened` (through `data-cookie-settings`); nothing for the implied grant of `outsideRegion: "grant"`. The new `POST /api/consent/stats` validates strictly (512 bytes, closed event list, version `[A-Za-z0-9._-]` up to 32) and writes one Workers Analytics Engine data point (`CONSENT_STATS`: event, version, country) without IP, user agent or id; without the binding it answers 204 and stores nothing. Counts are sampled and per page load, not per visitor. The README gives the SQL for totals, per day and consent rate. See [workers/cookie-consent/README.md](workers/cookie-consent/README.md).
- **cookie-consent: `mode` and `jurisdictions` set the consent model per category and country.** A category may set `mode: "opt-out"` (default `"opt-in"`, unknown values are opt-in, `required` categories ignore it) and `jurisdictions`, a list of ISO 3166-1 alpha-2 codes where the mode applies (omitted or empty: everywhere; a value that is not a list: nowhere, so opt-in). For a visitor it applies to and with no valid stored choice, the category is granted for the page view without a choice, with the mechanics of `outsideRegion: "grant"`: signal first, then activation, nothing stored or logged, `gpc: "honor"` still applies. The banner is still shown where required and the toggle starts on; Reject all and Escape store it off, and a valid stored choice always wins. With `geoMode: "edge"` and `outsideRegion: "deny"`, an applicable opt-out category is also granted where the banner is not required. The country comes from the existing geo call; with `geoMode: "always"`, a failed call or an unknown country (`""`, `XX`, `T1`) a category with `jurisdictions` stays opt-in. Opt-in keys: nothing changes without them. See [workers/cookie-consent/README.md](workers/cookie-consent/README.md).

### Changed

- **Dependencies:** `github.com/pkg/sftp` 1.13.12 → 1.13.13 (#485), `golang.org/x/crypto` 0.59.0 → 0.60.0, `golang.org/x/net` 0.63.0 → 0.64.0, `modernc.org/sqlite` 1.63.0 → 1.64.0.

### Fixed

- **cookie-consent: a visitor whose country the edge cannot resolve now gets the banner.** `/api/consent/geo` answered `required: false` for an empty country, `XX` (unknown) and `T1` (Tor), so with `geoMode: "edge"` no banner was shown. It now answers `required: true` for those, also when `CONSENT_COUNTRIES` is set; `CONSENT_ALWAYS` still wins. The response shape is unchanged.
- **cookie-consent: `ssgConsent.granted()` and `ssgConsent.id()` follow the validity of the stored choice.** After a policy `version` change or after `expiryDays`, the banner asked again while `granted('analytics')` still returned `true`. Both now ignore a stored choice that is no longer valid; the implied grant of `outsideRegion: "grant"` and GPC filtering are unchanged.

## [1.9.24] - 2026-12-08

### Added

- **`newsletter.js` dispatches an `ssg:newsletter` event on sign-up success and failure (#506).** A bubbling `CustomEvent` fires on the form before `form.reset()`: `{ ok: true, confirm, email }` on success, `{ ok: false, status, error }` when the worker refuses, and `{ ok: false, status: 0, error: "network" }` on a network error. A page can show its own panel or push to a dataLayer without watching the form reset. Nothing changes for pages that do not listen. See [workers/newsletter/README.md](workers/newsletter/README.md).

### Fixed

- **A build warns when immutable CSS and JS ship without `fingerprint` (#505).** The default `_headers` serves `/css/*` and `/js/*` as `public, max-age=31536000, immutable`; without `fingerprint: true` an edited file keeps its URL and browsers keep the old copy. The build now prints one warning when that default is written and `fingerprint` is off; it stays silent with `fingerprint: true`, with `host_files: false`, and when `headers:` replaces or removes `Cache-Control` for those paths. docs/DEPLOYMENT.md names `fingerprint: true` as the reliable fix and notes that a `headers:` override reaches browsers on a proxied Cloudflare zone only when its Browser Cache TTL is "Respect Existing Headers".

## [1.9.23] - 2026-12-06

### Added

- **The contact form can send through Cloudflare Email Routing (#501).** A new standalone worker template, `workers/contact-mailer`, holds the `send_email` binding, which Pages Functions cannot declare; the form reaches it through a `MAILER` service binding. When `MAILER` is bound it is used before `CONTACT_RESEND_API_KEY` and `CONTACT_MAILCHANNELS_API_KEY`, and `CONTACT_TO` / `CONTACT_FROM` are not needed. The mailer sends to one verified destination address, puts the visitor in `Reply-To`, encodes non-ASCII subjects and names (RFC 2047), writes `Date` and `Message-ID`, and strips control characters from every header value. With no provider configured the form answers `503` and the message now names `MAILER` too. The contact-form README now says that keyless MailChannels sending for Workers ended in 2024. See [workers/contact-mailer/README.md](workers/contact-mailer/README.md).

### Fixed

- **`date` and `modified` accept ISO 8601 timestamps without seconds, an unreadable value is reported, and templates get `.HasDate` / `.HasModified` (#500).** `2026-12-06T18:40+00:00`, `…T18:40Z`, `…T18:40` and `2026-12-06 18:40` used to be dropped without a word, so `.Modified` silently became the file's modification time. They now parse in front matter, MDDB metadata and `content_map` records alike, through one shared parser. A `date` or `modified` that is present but still cannot be read prints a warning naming the file (or MDDB document) and the value, once per value; the fallback itself is unchanged. `.HasDate` and `.HasModified` are true only when the author wrote the date, on the page context and on every item of `.Site.Posts` / `.Site.Pages`, so a theme can show "last changed" only when it is real. docs/CONTENT.md lists the accepted formats and the fallback; docs/TEMPLATES.md says `.Modified` may be that fallback.
- **`headers:` can leave out a single header, and the docs say what the build does (#502).** A header whose value is `null` (YAML `~` or `null`, JSON `null`) or `""` (the only form in TOML) is left out of that pattern's block, a default included: `X-Frame-Options: null` under `/*` drops the default `DENY` for a host that adds its own. A pattern has always been merged with the default block of the same pattern, not replaced as the docs said; header names compare case-insensitively and a configured value wins over a default. A block left with no header is not written, an empty value in a new pattern is no longer written as `Name: `, and a `"! Name"` entry now also survives in a merged default block. docs/DEPLOYMENT.md, docs/CONFIGURATION.md, the man page and the config schema describe exactly this.
- **Archives whose page says `noindex` are left out of `sitemap.xml`; `taxonomies.author.sitemap` (#503).** The documented rule that the sitemap never lists a page whose rendered HTML says `noindex` now covers archives too: categories, tags, series, authors and the terms and index of custom taxonomies. They used to be listed even when the theme rendered `<meta name="robots" content="noindex">` for them, a contradictory signal to crawlers. `taxonomies.author.sitemap: false` leaves author archives out; `author` takes only that key, any other stops the build with a clear error (before, `taxonomies.author` was refused as a reserved path). `sitemap: false` on the built-in `category`, `tag` and `series` is now documented.
- **A standalone Worker under `workers:` is refused again.** Since 1.9.21 (#491) a worker directory with a `module.json` and no `functions/` was treated as assets-only, so a standalone Worker with its own `wrangler.toml` (`newsletter-ui`, `editor-ui`, `designer-ui`, `contact-mailer`) was copied as assets instead of refused, and its panel's `public/` files were published on the site. The build stops with the standalone-Worker message again.

## [1.9.22] - 2026-12-05

### Added

- **A page that fails to render can fail the build: `check_templates` (#487).** A template execution error, such as `.URL` on a `models.Page` inside `range .Site.Posts`, used to print one warning while the build ended with exit 0 and the page missing or stale. `check_templates: off | warn | strict` now sets what happens. `warn` (the default) keeps today's behaviour; `strict` collects every page and post that failed in the build and fails once with the whole list and a non-zero exit; `off` prints nothing. A broken page is never written in any mode, and `--strict` implies `strict`. Under `--watch` the failures appear in the browser overlay that already shows build errors (in `warn` and `strict`), and the watch server keeps running. docs/TEMPLATES.md now says that items of `.Site.Posts` and `.Site.Pages` are `models.Page`, so inside a `range` the address is `.GetURL`; `.URL` exists only on the page context.
- **The newsletter panel shows the sign-up path as a reader gets it (#494).** A new "Sign-up path" screen in `newsletter-ui` shows the seven steps per language, in phone-wide frames, in the light and the dark scheme: the confirmation mail with its subject, the page behind its link, the "confirmed" page, the welcome mail (or that it is not sent), the unsubscribe question, the "unsubscribed" page and the page for a link that is no longer valid. Above them it shows whether the texts file is in use or the exact line the worker logs when it refuses it, every colour pair below 4.5:1, whether `NEWSLETTER_CONFIRM_ON_OPEN` is on, languages with `confirm` but no `confirm_ask`, languages whose mail button and page button differ, and every line the worker would log. "Send these mails to me" sends both mails as a test (`newsletter:send`, audited as `signup.test`, counted with campaign test sends). The `newsletter` template renders the preview itself at the new `GET /api/newsletter/preview`, with the same functions its endpoints use, behind a key both workers share (`NEWSLETTER_PREVIEW_KEY`, at least 32 characters; without it the endpoint answers 404). The preview reads and writes no subscriber, never posts (frames are sandboxed and the page behind the mail's link is shown without the one-click script), and each frame keeps its page's own Content-Security-Policy. Pages and mails readers get are unchanged byte for byte.
- **`mermaid_src` and `math_src` load the diagram and math libraries from the site (#496).** With `mermaid: true` and `math: true` the pages loaded mermaid and KaTeX from a fixed CDN host, so a site that otherwise loads nothing from a third party made one such request on every page with a diagram or a formula. `mermaid_src` now names the address the mermaid module is imported from (for example `/js/mermaid/mermaid.esm.min.mjs`), and `math_src` names a KaTeX `dist/` directory (for example `/js/katex/`) from which the stylesheet and both scripts are read. A value must be a site-relative path starting with `/` or an http(s) URL; anything else stops the build with an error naming the key. ssg does not copy the libraries: the whole mermaid `dist/` directory (the module imports its chunks by relative path) and the KaTeX `dist/` directory with its `fonts/` have to be placed there, for example under `static/`. With both keys empty the output is byte-identical to before; the CDN host then has to be allowed in the Content-Security-Policy and named in a privacy notice.
- **`llms.txt` has a header you can set, and by default it says what the site is (#498).** A new `llms_txt:` block takes `title` (the H1), `summary` (the one-line blockquote), `details` (free Markdown written as-is after it) and `sections.page` / `sections.post` (the headings, default `Documentation` and `Posts`). With no block, the H1 is the site title and the blockquote the site description (from the config, otherwise `metadata.json`); the domain and the sentence about Markdown copies are used only when those are empty. Line breaks in `title` and `summary` collapse to a space. See [docs/AI-AGENTS.md](docs/AI-AGENTS.md).

### Fixed

- **`newsletter-ui`: campaign images fit a phone even when the client drops `<style>` (#488).** Every content image of a rendered campaign, Markdown or HTML, now carries its own sizing: `width="100%"` and `style="display:block;width:100%;max-width:100%;height:auto;border:0;"`, and the author's own `width`/`height` are removed, so one 1200 px photo no longer makes the mail wider than the screen. An image the author sized small (an explicit `width` of 300 or less: a logo, a portrait, a signature) keeps its fixed size and gets `max-width:100%;height:auto`. The `img{…}` rule in the layout's `<style>` stays as a fallback. The pre-send image check has a new problem code, `not_fluid` (an image of the mail as it would go out with no phone-safe width: not `width="100%"`, not an inline `width:100%`, not a fixed width up to 300 px; `max-width` and `min-width` do not count), shown in the panel in all five languages, and `NEWSLETTER_IMAGES_REQUIRE` accepts a new word, `width`, that makes scheduling refuse on it.
- **Cloudflare Direct Upload sends `_headers`, `_redirects`, `_routes.json` and `_worker.js` as file parts, and reports rules it does not see applied (#492).** Each control file now goes to the deployment request as a multipart file part named after itself, the way `wrangler pages deploy` sends them; before it was a plain form field. Whether that difference made a deployment ignore its `_headers` is not confirmed. After the upload ssg requests the first concrete path of `_headers` (`/*` as `/`) on the deployment URL, retrying for about 15 seconds, and prints a warning on stderr, also with `--quiet`, naming the header and path when it is missing. The check never fails the deploy. See "Checking which control files were applied" in [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md).
- **A link ending in `/` is a directory, even when its last segment ends in `.html` (#495).** `link: "/openbsd/www/player.html/"` was written as the flat file `openbsd/www/player.html` and its custom output as `openbsd/www/player.json`, while the canonical URL and the sitemap named `…/player.html/`. It is now `player.html/index.html`, with each custom output's suffix inside it (`player.html/index.json`). A link without the trailing slash (`/player.html`) is still a file. The link check also resolves every sitemap `<loc>` against the output, and a URL ending in `/` no longer counts as resolved by a file of that name, so a canonical or sitemap entry with no file behind it is reported as a broken link (an error under `check_links: strict`).
- **`minify_html` keeps the space between two inline elements, and `--minify-html=false` turns the option off (#497).** `<strong>Phone:</strong> <a href="tel:123">123</a>` was minified to `</strong><a …>` and read "Phone:123". A run of whitespace between two inline elements (`a`, `b`, `em`, `span`, `strong`, `img` and the other phrasing elements) now collapses to one space instead of being deleted; whitespace next to block-level tags is still trimmed, and `<pre>`, `<textarea>`, `<script>` and `<style>` are untouched. Separately, on/off flags given as `--name=false` or `--name=true` were ignored (only the bare `--name` worked), so a flag could not turn off what the config file turned on. Every on/off flag now takes `=true` and `=false`, and an explicit flag wins over the config file in both directions. With `minify_all: true`, `--minify-html=false` (or `--minify-css=false`, `--minify-js=false`) turns off that part only, and `--minify-all=false` turns off all three.

## [1.9.21] - 2026-12-05

### Added

- **`workers:` entries take `mode: assets` (#490).** The build copies the
  worker's `public/` files to the output and nothing else: no `functions/`,
  no route of its own, and no `_routes.json` when every worker is an assets
  worker. The output stays a static site, so `--deploy=cloudflare` keeps the
  Direct Upload path, and `--watch` starts no wrangler runner and generates
  no `wrangler.toml` for it. Meant for the cookie-consent banner with
  `geoMode: always` and no `logEndpoint`, which calls no endpoint. The files
  still come from the worker directory and keep picking up `ssg new worker`
  updates. See [docs/WORKERS-CONFIGURATION.md](docs/WORKERS-CONFIGURATION.md).

### Fixed

- **`cookie-consent`: the Consent Mode update goes out before gated scripts
  run (#489).** The banner activated `type="text/plain"` scripts first and
  sent `gtag('consent','update', …)` after, so a gated
  `gtag('config', 'G-…')` or a gated GTM loader ran under the denied state and
  GA4 counted the first page_view as denied. The update, the
  `ssg_consent_update` dataLayer event and the `ssg:consent` DOM event now go
  first, on a choice and on every page with a stored choice. A gated script no
  longer sees the `ssg:consent` event of the choice that activated it; it can
  read `ssgConsent.granted(…)`. The client has its first tests
  (`workers/cookie-consent/test/`, in `make test-workers`).
- **A worker template without `functions/` is no longer copied as
  `functions/` (#491).** With no `mode`, a worker directory that has a
  `module.json` and no `functions/` directory used to land in the output as
  `functions/`, its README, manifest and `public/` files included. It is now
  treated as `mode: assets` and the build says so. A bare Functions tree (no
  `module.json`) given as `dir` is still copied as before.

## [1.9.20] - 2026-12-02

### Added

- **`newsletter`: the template's pages in the site's own words and look
  (#475).** `NEWSLETTER_MAIL_TEMPLATES` takes new optional keys. Per
  language: `confirm_ask` (`title`, `text` or `html`, `button`) for the page
  behind the confirmation mail's link, `unsubscribe_ask` (same keys) for the
  page behind an unsubscribe link, and `unsubscribed` (`title`, `html`) for
  the page after unsubscribing. Site-wide: a `page` section with the colours
  of the light and the dark scheme (`text`, `background`, `button`,
  `button_text`, `heading`, `link`, hex), a `font` family list and a `header`
  HTML fragment shown above the heading, e.g. an inline SVG logo. It applies
  to every page the template renders, the invalid-link and error pages
  included. A colour set for one scheme is not carried into the other. Colour
  pairs below 4.5:1 (WCAG 2.2 AA) are logged and still used. The pages'
  Content-Security-Policy is unchanged, so remote images and web fonts are
  not loaded. The HTML mail frame is not affected by `page`. Without the new
  keys nothing changes: the pages are the same byte for byte. With the
  setting on, the file is now also read for the ask, unsubscribe and error
  pages; the one-click unsubscribe `POST` reads nothing. A wrong value in
  `page` refuses the whole file with one warning, like any other wrong shape.
  `confirm_ask` and `unsubscribe_ask` also take `html_after`, a fragment
  below the button.
  See [workers/newsletter/README.md](workers/newsletter/README.md).
- **`newsletter`: `NEWSLETTER_CONFIRM_ON_OPEN = "script"` (#475).** Optional
  one-click confirmation. The page behind the mail's link is the same page
  with the same form, plus one fixed script that submits the form when a
  browser shows it; the Content-Security-Policy allows that script by its
  hash and no other. The `GET` still changes nothing and the confirm is still
  the `POST`. A client that fetches the link without running script does not
  confirm; one that runs script does, which is why this is off by default.
  Without script the button works as before. Any other value, `get`
  included, is ignored with a warning.
- **`newsletter`: `NEWSLETTER_PAGE_IMG_SRC` (#475).** Optional image sources
  for the template's pages: `self` and `https://` origins, which become the
  pages' `img-src`. Everything else stays blocked. A wrong value is ignored
  as a whole with a warning. Unset: no image is loaded, as before. A server
  named there sees the reader's IP address; the pages send no `Referer`, so
  it does not see the token.
- **`designer-ui`: `DESIGNER_TOKENS_FILE` (#481).** Optional: the repository
  path of the `.css` file that holds the theme's design tokens, for a theme
  that keeps them in the `:root` rule of its main stylesheet instead of a
  file named `tokens.css`. It must be a `.css` file inside the theme folder.
  When set it is the only file read; a wrong value is shown on the Colours
  and fonts tab with the path and the reason, and no other file is read in
  its place. Saving changes only the values of the edited declarations.
  Unset: the lookup is as before. `GET api/theme` gains `tokensFile`.
  Contrast pairs now also skip a `colour-` prefix in token names, as they
  did `color-`. The README states the lookup order and the naming rule.
- **`auth`: `denial()` next to `denied()` (#480).** The portable session
  verifier exports the decision behind `denied` as data (`Denial`: a redirect
  with its `location`, or an error with `status`, `headers`, `error` and
  `reason` or `detail`), for a consumer that wraps errors in its own
  envelope. The shape is part of contract v1 (CONTRACT.md). `denied` and
  `loginRedirect` answer the same bytes as before. Every template's copy of
  the verifier is updated.
- **`auth`: the copy guard takes a source directory (#479).**
  `guardCopies` and `compareCopies` accept `{ sourceDir }`, relative to the
  test file, for a consumer that is not at `workers/<template>/test/`. The
  default and its messages are unchanged.

### Fixed

- **`auth`, `core`: the templates' tests pass in a site that scaffolded them
  alone (#477).** Tests that read a sibling template (`comments`,
  `newsletter-ui`, `newsletter`, `designer-ui`, `editor-ui`) now skip with a
  reason naming the missing template. In this repository they never skip.
- **A redirect to a worker's panel no longer warns that its target does not
  exist (#478).** `_redirects` is written before the workers' `public/`
  files are copied, so a rule such as `/admin/` to `/core/` was reported as
  pointing at nothing. The check now also counts what a configured worker's
  `public/` provides.

### Documentation

- **`core`: why the base path is fixed and how another path leads to it
  (#478).** The panel stays at `/core/` and the API at `/api/core/*`: other
  templates load `/core/nav.js` and `/core/theme.css` from static HTML, and
  Pages Functions take their routes from the directory layout. The README
  gives the supported way to serve the home under another address, a
  `redirects:` rule in `.ssg.yaml`.

## [1.9.19] - 2026-11-30

### Added

- **`content_map.sitemap`, `content_map.canonical` and `content_map.robots`
  (#473).** A record mapped to a page can now carry front matter's
  `sitemap:`, `canonical:` and `robots:`, read like the other fields (a
  field, a `=constant` or a template over the record). `sitemap: no` (any
  case) keeps the record out of every sitemap file, split `sitemaps:` files
  included; any other non-empty value is ignored, as in front matter, and
  the build warns about it for the record. `canonical` takes an absolute URL
  or a site path, which is resolved against `domain`. A canonical pointing
  elsewhere does not remove the record from the sitemap by itself; map
  `sitemap`, or use `sitemap_prune_canonical`. Empty values change nothing.
- **`newsletter`: own confirmation mail, "confirmed" page and welcome mail
  (#472).** New optional `NEWSLETTER_MAIL_TEMPLATES`: a path on the site
  (e.g. `/newsletter-mails.json`) to one JSON file among the site's static
  files, read through the Pages `ASSETS` binding on each sign-up and confirm.
  Per language (en, pl, hi, de, fr) and key by key, it can replace the
  confirmation mail's subject, preheader, text and HTML (`{{confirm_url}}`),
  the heading and HTML of the page after a confirm, and add a welcome mail
  (subject, preheader, text, HTML, `{{unsubscribe_url}}`) sent once, from the
  confirm that moved the address from pending to confirmed. HTML parts go out
  in the same frame as `newsletter-ui`'s campaigns (`_layout.ts`, a guarded
  copy of `render-layout.ts`); the confirmation's footer says why the reader
  got it, the welcome mail ends like a campaign with the reason and the
  unsubscribe link and carries `List-Unsubscribe` and `List-Unsubscribe-Post`.
  A custom text or HTML part without `{{confirm_url}}` is not sent (the
  built-in text is); a missing, oversized (over 256 KiB), invalid or wrongly
  shaped file is one warning and the built-in texts, never a failed sign-up
  or confirm. The file is public like any static file; the site's HTML is not
  sanitized (link values are escaped); the "confirmed" page keeps its strict
  CSP, so remote images and scripts in it do not load. No link is tracked or
  rewritten. No welcome mail with double opt-in off. Unset, everything is as
  before, byte for byte (compat suite). Not included: logo or colour settings
  for the frame, Markdown, and the confirmations `newsletter-ui` re-sends
  (still the built-in wording). Not tried on a live deployment.

### Changed

- **`og:url`, `.CanonicalURL` and the JSON-LD `url` follow `canonical:`
  (#473).** They named the page's own URL even when front matter set another
  canonical, so a page carried two answers. A canonical given as a site path
  (`/a/`) is now absolute in `.Canonical` too. Old revisions under `versions:`
  get the same treatment and name the latest revision. Pages without
  `canonical:` are unchanged. The sitemap `<loc>`, feeds, breadcrumbs and
  hreflang still use the page's own address. `base_path` and `pretty_urls`
  are not applied to an explicit canonical.

## [1.9.18] - 2026-11-29

Worker templates only (`newsletter-ui`); the generator is unchanged.

### Added

- **`newsletter-ui`: a campaign as the confirmation mail for pending
  subscribers (#468).** A segment takes `status: "pending"` (default
  `confirmed`; stored segments without it are unchanged), and the variable
  `{{confirm_url}}` is the `newsletter` template's confirm link for each
  reader. Scheduling refuses `{{confirm_url}}` outside a pending campaign
  (`400 confirm_url_not_pending`) and a pending campaign whose HTML or text
  part lacks it (`400 missing_confirm_url`). Sending respects suppressions,
  the send rate, bounces, the breaker and statistics like any campaign; it
  sets `confirm_sent_at` for each accepted mail and skips whoever confirmed or
  left meanwhile (`not_pending`). The confirm link is never click-counted or
  UTM-tagged. Preview and test send use a dummy token. The editor has the
  status choice, in en, pl, hi, de and fr. Not tried on a live deployment.
- **`newsletter-ui`: clicks and rates on the Overview and the campaign list
  (#469).** `GET /api/stats/overview?days=` gives the period's campaigns, sent
  messages, clicks and top links, and reported hard bounces and complaints,
  each with its share of messages sent; the Overview shows them, with a note
  when links to `NEWSLETTER_TRACK_SKIP_HOSTS` are not counted. The campaign
  list (`GET /api/campaigns`) gains `clicks`, `hardBounces` and `complaints`,
  shown with rates. `GET /api/stats/campaigns` takes `days=` and
  `group=subject`, which shows a staged send as one email with its waves added
  up (campaigns sharing a subject are one group); the Overview's campaigns
  chart uses it. No rate is shown when nothing was sent. Not included:
  unsubscribes in the list rows (their attribution reads every send of every
  campaign on the page) and a clicks-per-day chart (clicks are stored as
  counters without a time).
- **`newsletter-ui`: a sender-health card with operator-set limits (#469).**
  `NEWSLETTER_BOUNCE_RATE_LIMIT` and `NEWSLETTER_COMPLAINT_RATE_LIMIT`
  (percent, no defaults) are compared with the 30-day hard-bounce and
  complaint rates: "close" from 80% of a limit, "over" at or above it, with
  the level written out. Unset, the card shows the rates alone. A value that
  is not a percentage is shown in the settings (`reporting.problem`) and
  ignored; sending is never affected. The worker sees only this site's mail.
- **`newsletter-ui`: test addresses kept out of the figures (#469).**
  `NEWSLETTER_TEST_ADDRESSES` lists addresses (their `+label` variants match)
  or `@domain` entries; their suppressions are left out of the Overview's
  counts and rates and of the `/api/stats/suppressions` totals, and reported
  separately as `tests`. Per-campaign bounce counts cannot exclude them (they
  store no address).

### Changed

- **`newsletter-ui`: schema version 10** adds `idx_campaigns_started` and
  `idx_suppressions_created` on the worker's own tables, so the Overview's
  period reads are index ranges. The worker applies it itself; `subscribers`
  is unchanged.
- **`newsletter-ui`: every campaign's `segment` carries `status`** in API
  responses (`"confirmed"` for existing campaigns).

### Fixed

- **`newsletter-ui`: a send batch no longer reads the whole subscribers list
  (#470).** The batch read and the plan cursor walk the primary-key id range
  instead of the `newsletter` template's status indexes, which made every
  batch read all confirmed rows and sort them; on D1 one send to a few
  thousand addresses could use up a daily row-read limit, after which every
  query, click redirects included, was refused. The batch of the built-in
  confirmation mails reads the same way. Counts keep the status index. A test
  checks the query plans against the template's real `schema.sql`; rows read
  on a live D1 were measured by the reporter, not by this project.
- **`newsletter-ui`: the CSV export's `unsubscribe_url` points at the site
  (#467).** It used the panel's host, which gives dead links when the panel
  runs on another host; it now uses `NEWSLETTER_SITE_URL` and falls back to
  the request's origin only when that is unset or not https. The README
  describes the "panel on another host, only `{base}/hooks*` on the site"
  layout and what `auth` accounts need there.

## [1.9.17] - 2026-11-27

Worker templates only; the generator is unchanged.

### Added

- **`newsletter`: a retention period per status (#465).**
  `NEWSLETTER_PENDING_RETENTION_DAYS` deletes unconfirmed sign-ups that many
  days after the latest of sign-up, consent and confirmation mail.
  `NEWSLETTER_UNSUBSCRIBED_RETENTION_DAYS` deletes unsubscribed rows that many
  days after `unsubscribed_at` (`updated_at` when it is empty), so imported
  history ages from the day of the unsubscribe, not the day of the import.
  Unset, `NEWSLETTER_RETENTION_DAYS` applies as before, counted from
  `updated_at`. `0`, or a value that is not a whole number, keeps that status
  forever. Confirmed subscribers are never deleted. No schema change.
- **`newsletter-ui`: webhook events from other sender domains can be ignored
  (#463).** `NEWSLETTER_HOOK_FROM_DOMAINS` lists the sender domains whose
  events this worker applies. A verified event from another domain, or with no
  readable sender, is acknowledged with `200` and writes nothing: no
  suppression, no unsubscribe, no soft-bounce reset, no webhook-activity
  count. The match is exact and case-insensitive, with no subdomain matching.
  It covers the Resend hook (`data.from`) and the MailChannels hook (`email`);
  the MailChannels field was read from the provider's schema and not checked
  against a live delivery. A list with an entry that is not a plain domain
  makes both hooks answer `503 hook_misconfigured` until fixed. Unset, nothing
  changes. `GET /api/settings` gains `webhooks.fromDomains` and
  `webhooks.fromDomainsProblem`; the Settings view shows them.
- **`newsletter-ui`: links to chosen hosts are sent as written (#464).**
  `NEWSLETTER_TRACK_SKIP_HOSTS` lists hosts whose links get no click redirect,
  no `click_links` row and no UTM parameters; a subdomain matches its parent
  entry. Skipping wins over `NEWSLETTER_UTM_HOSTS` and the site's own host,
  and skipped links do not count toward the 100 tracked links of a campaign.
  Preview, test send and the real send show the same addresses. An entry that
  is not a plain host name refuses scheduling with `503
  content_rules_invalid` until fixed; a campaign already scheduled still
  sends, with the valid entries applied. Unset, mail is byte-identical to
  before. `GET /api/settings` gains `clicks.skipHosts` and
  `clicks.skipHostsProblem`. Skipped links are not listed in a campaign's
  click statistics.

### Fixed

- **`newsletter`: an absurdly large `NEWSLETTER_RETENTION_DAYS` no longer
  makes the purge throw.** Periods are capped at 1,000,000 days, which deletes
  nothing.

## [1.9.16] - 2026-11-26

### Documentation

- **What a one-shot build reads (#452).** New page `docs/BUILD-INPUTS.md`: the
  settings that cause a network request (none is made without one of them),
  every environment variable a build reads or sets, the configuration sources
  (a theme directory is not one), and the programs a build starts from `PATH`.
  No behaviour changes.

### Added

- **`newsletter-ui`: bounces and complaints are counted per campaign (#460).**
  Attribution is exact, never by address and time. It covers SMTP refusals
  while sending, and Resend webhook events through the `newsletter_campaign`
  tag every campaign message now carries. MailChannels reports name no
  campaign and stay unattributed, as do messages sent before the upgrade.
  `GET /api/campaigns/:id/stats` gains `bounces.attribution` (`exact` or
  `none`) and the campaign view shows hard, soft and complaint counts.
- **`newsletter-ui`: webhook bounces feed the bounce circuit breaker (#460).**
  Hard bounces reported by webhook for a campaign that is still sending count
  toward `NEWSLETTER_BOUNCE_BREAKER_MIN` / `_PERCENT`, over the campaign's
  messages sent since the last trip, and pause it. A report for a campaign
  that is paused or finished changes the counts only. No new variable.
- **`newsletter-ui`: webhook health (#460).** Verified webhook events,
  `delivered` included, are counted per hour and kept for 8 days, as totals
  with no addresses. `webhookActivity` in `GET /api/health`,
  `GET /api/settings` and the Settings view gives the last arrival, the counts
  for 24 hours and 7 days, and a warning when no webhook has arrived since the
  last campaign started. Schema version 9 adds `campaign_bounces`,
  `hook_breaker` and `hook_activity`; `subscribers` is untouched.
- **`newsletter` mail module: optional `MailMessage.tags` (#460).** Sent only
  by the Resend transport, as its `tags` list; the other transports ignore
  them. A message without tags produces the same request as before. The copies
  in `newsletter-ui` and `auth` are refreshed.
- **`newsletter-ui`: the image check can refuse scheduling (#448).**
  `NEWSLETTER_IMAGES_REQUIRE` takes any of `alt`, `store`, `load`. Unset,
  nothing changes: the check only warns, and every response is what it was.
  - `alt`: an image with no alt text, an empty one, or one of only
    whitespace or invisible characters. `store`: an image outside the image
    store. `load`: an image that does not answer `200` with an image type to
    the probe; an image beyond the 8 probed per check fails as `not_probed`.
  - Only `POST {base}/api/campaigns/:id/schedule` is refused, with
    `409 image_check_failed` and the failing images. The campaign stays a
    draft. Saving and a test send are never refused. A campaign scheduled
    before the switch was set is not checked again.
  - A draft saved while its images were being checked answers
    `409 campaign_changed` instead of scheduling unchecked content.
  - An unknown word, or `store` without a usable image store, is a
    configuration problem: scheduling answers `503 image_rules_unusable`
    until it is fixed, and the settings, the module summary and the
    dashboard report it.
  - The panel says which rules are enforced, marks the problems that block
    scheduling, and shows a refusal in the Schedule dialog. See "Requiring
    images to pass" in `workers/newsletter-ui/README.md`.
- **`newsletter-ui`: content rules checked before scheduling (#449).** All
  off until configured.
  - `NEWSLETTER_BANNED_PHRASES`: phrases separated by `|`, matched as whole
    words without regard to case, in the subject, the text of the body (with
    link texts and alt texts) and the hand-written text version. Addresses
    are not scanned. At most 200 phrases of 100 characters.
  - `NEWSLETTER_BLOCKED_IMAGE_PATTERNS`: substrings separated by `|` that an
    image address must not contain. At most 50 of 200 characters.
  - `NEWSLETTER_UTM_STRICT=on`, with `NEWSLETTER_UTM` on: a link to a host
    the worker tags that already carries a `utm_*` parameter is a finding.
    Without it such a link is left as written, as before. Nothing is
    rewritten.
  - A finding refuses `POST {base}/api/campaigns/:id/schedule` with
    `409 content_check_failed` and the findings. Saving and a test send are
    never refused. A value over the bounds, or `NEWSLETTER_UTM_STRICT` on
    with `NEWSLETTER_UTM` off, answers `503 content_rules_invalid`.
  - New: `GET {base}/api/campaigns/:id/content-check`, `contentRules` and
    `imageRules` in `GET {base}/api/settings`, a "Content rules" card in the
    campaign editor. The configured lists are never returned, only counts
    and the phrases or patterns that matched. See "Content rules" in
    `workers/newsletter-ui/README.md`.
- **`newsletter-ui` local preview takes `NEWSLETTER_*` variables from the
  shell**, so a switch can be tried without editing a file.

### Changed

- **`newsletter-ui`: campaign stats `bounces` (#460).** With the SMTP or
  Resend transport `hard`, `soft` and `complaints` are numbers instead of
  `null`. No field was removed.
- **Dependencies.** `golang.org/x/net` 0.63.0, `modernc.org/sqlite` 1.63.0,
  `github.com/tdewolff/parse/v2` 2.25.0, `github.com/go-sql-driver/mysql`
  1.10.2, `lukechampine.com/blake3` 1.5.3; in CI `actions/setup-go` 7.1.0 and
  `ossf/scorecard-action` 2.6.0.
- **`newsletter-ui`: Polish panel strings corrected by a native speaker
  (#450).** 21 strings: "we wrangler.toml", "proxy obrazów poczty", plural
  forms and wording.
- **`newsletter-ui`: the Schedule dialog stays open while the request runs.**
  A refusal is shown in the dialog; Cancel and Escape do nothing until the
  answer has arrived. A wrong date or time also keeps the dialog open
  (before, it closed with a notice).

### Fixed

- **`newsletter-ui`: permanent Resend bounces of subtype `General` were
  ignored (#461).** The provider's advice text mentions "reputation", which
  matched the sender-problem words, so the address was never suppressed. The
  classifier now reads `bounce.diagnosticCode`, the receiving server's reply,
  first: its status code decides hard, soft (`5.2.2`) or sender problem.
  Without one, a permanent `General`, `NoEmail` or `Suppressed` bounce is hard.
- **`newsletter-ui`: `delivered` webhooks left no trace (#460)**, so a working
  webhook looked the same as a broken one until the first bounce.
- **`newsletter-ui`: an image whose alt text was only an invisible character
  passed the image check.** A zero-width space, a joiner or a soft hyphen
  alone now counts as no alt text.

## [1.9.15] - 2026-11-25

### Added

- **`og:logo` from `marketing.logo`.** With `seo: true`, a site that declares
  `marketing.logo` gets `<meta property="og:logo">` on every page, with the
  absolute address, unless the theme wrote the tag itself. `og:logo` is not
  part of the Open Graph protocol, but link-preview checkers report it as
  missing. A site with `marketing.logo` set now has one more tag in its head.
  See "The site's social card" in `docs/CONFIGURATION.md`.
- **`newsletter-ui`: campaign images, uploaded in the panel and served from
  their own address (#446).** Optional, switched on by binding an R2 bucket
  as `NEWSLETTER_ASSETS`; without it nothing changes and the mail is byte
  for byte what it was.
  - The campaign editor uploads JPEG, PNG or WebP (decided by the file's
    bytes; default cap 2 MiB, `NEWSLETTER_ASSETS_MAX_BYTES`, at most 10 MiB)
    and inserts the image with a required alt text. A file is stored once,
    under the SHA-256 of its bytes.
  - Images are served from `NEWSLETTER_ASSETS_URL` (for example an R2 custom
    domain), or by the worker at `{base}/hooks/a/<key>` when that is unset.
    Requests for images are not counted or stored.
  - An image that any campaign uses, a draft included, cannot be deleted.
  - With the `NEWSLETTER_IMAGES` binding, an upload wider than
    `NEWSLETTER_ASSETS_MAX_WIDTH` (default 1200) is stored as a narrower
    copy in the same format; if the transformation fails, the original is
    stored.
  - "Check images" on a campaign lists the images of the mail without alt
    text, outside the store, or not answering `200` to a request made like a
    mail image proxy's. It warns and never blocks sending, and works without
    the store. A pass does not prove that a firewall lets the real proxies
    through.
  - New: `POST`/`GET {base}/api/assets`, `DELETE {base}/api/assets/:key`,
    `GET {base}/api/campaigns/:id/images`, the table `assets` (schema
    versions 7 and 8; `subscribers` is not touched), `assets` in
    `GET {base}/api/settings`. Not verified against a live Cloudflare
    account: the R2 and Images bindings. See "Campaign images" in
    `workers/newsletter-ui/README.md`.

### Changed

- **The documentation site has share images.** `docs-site.yaml` now turns on
  `og_cards` (a card per guide and post) and sets `marketing.og_image` (home
  page and listings) and `marketing.logo`. Before, its pages had no `og:image`
  and posted as text-only links.

### Fixed

- **`newsletter-ui`: "Send a test" and "Schedule…" pressed with unsaved
  changes saved the draft and then did nothing.** The save reported no
  result, which the two buttons read as a failure. They now go on after the
  save.
- **`newsletter-ui`: `openapi.yaml` was not valid YAML.** An unquoted
  `Authorization: Bearer` in a description stopped parsers; it is quoted.

## [1.9.14] - 2026-11-24

### Added

- **Data files beside a page are published as co-located assets (#444).**
  `.json`, `.csv`, `.txt` and `.xml` files next to a Markdown page or post
  are now copied to its output directory, like images, audio, video, PDFs
  and archives. The rule is unchanged: only files directly beside the
  Markdown file, and only when the page's text mentions the filename. An
  existing site that has such a file beside a page which names it now
  publishes that file. See "Assets and static files" in `docs/CONTENT.md`.
- **`newsletter-ui` can tag links to the site with UTM parameters (#443).**
  With `NEWSLETTER_UTM=on` (default off) links whose host is the site's
  (`NEWSLETTER_SITE_URL`, plus `NEWSLETTER_UTM_HOSTS`) get `utm_source`
  (`NEWSLETTER_UTM_SOURCE`, default `newsletter`), `utm_medium=email`,
  `utm_campaign` (a slug of the subject) and `utm_content` (the click
  counter's link id). Links with their own `utm_*`, other hosts, the
  unsubscribe link, `mailto:` links, images and the confirmation mail are
  left alone. The preview and the test send show the tagged links, and the
  settings API reports `utm: {enabled, source, hosts}`. See "Statistics and
  privacy" in `workers/newsletter-ui/README.md`.

### Fixed

- **The `Organization` JSON-LD is on the page at the site root (#442).**
  With `seo: true` the block built from `marketing.og_site_name`,
  `marketing.logo` and `marketing.social_profiles` now sits on whatever is
  served at `/`: the post listing, or the static front page when
  `posts_page` moved the listing elsewhere (before, no page carried it
  then). Templates of that front page get it as `.StructuredData`. It is
  still injected only where the theme wrote no JSON-LD of its own.
- **A post listing moved by `posts_page` is named after its address
  (#442).** The `WebPage` name, the last `BreadcrumbList` step and the
  listing's page title context were the domain. They now use the title of
  the page at that address, else the address itself (`posts_page: ports`
  gives "Ports"). The listing at the site root keeps the domain.

## [1.9.13] - 2026-11-23

### Added

- **`--domain=HOST` sets the domain for one build (#439).** The flag (also
  `--domain HOST`) overrides `domain:` from the config file and the positional
  domain, so one config can build a staging and a production site. `domain:`
  may also take its value from the environment as `$NAME` or `${NAME}`; an
  unset or empty variable stops the build with an error that names it. A
  domain that comes from the flag or the environment must be a valid host.
  Canonical URLs, `og:url`, the sitemap and the feeds follow the resolved
  domain. A config with a literal domain builds exactly as before. See "One
  config, several domains" in `docs/CONFIGURATION.md`.

### Fixed

- **`pretty_html` no longer removes blank lines inside `<pre>` and
  `<textarea>` (#438).** Code blocks keep their empty lines. The content of
  `<pre>`, `<textarea>`, `<script>` and `<style>` now comes out exactly as
  written, including whitespace-only lines and CRLF line endings. Blank lines
  and trailing spaces between HTML elements are still removed.
- **`title:`, `description:` and `colors:` from the config apply on every
  build (#440).** A site built from `content_sources` alone, or from mddb,
  ignored them, so the home page's `.Description` and `.Site.Description`
  were empty and `check_meta: strict` failed. The config still wins over
  `metadata.json`, and `metadata.json` still fills in what the config leaves
  empty.

### Changed

- **ssgtheme: `sc-docs-nav-link` and `sc-doc-card` render only their link.**
  The caller now wraps each in `<li>`, so every list item sits inside its
  list in the template source (SonarCloud
  `Web:ItemTagNotWithinContainerTagCheck`, which failed the quality gate).
  Rendered pages do not change. A customised copy of the theme that calls
  either partial must add the `<li>` itself.
- `ssg new wrangler` strips the scheme and trailing slash from the domain
  before it derives the project name, as watch mode already did.

## [1.9.12] - 2026-11-21

### Security

- **The ssg Docker image is built with the current `golang` image digest**
  (#434).
- **`examples/ebook-shop/scripts/seed.sh` no longer pipes a download straight
  into an interpreter.** Each API response is stored first and then parsed,
  and the SKU reaches Python as an argument instead of being spliced into its
  source. This closes two OpenSSF Scorecard "pinned dependencies" alerts.

- **External JWTs are checked strictly in `auth` (#435).** A token must
  carry `exp`, `iat` (no older than 5 minutes by default), `iss`, `aud` and a
  `jti` that works only once. `alg: none`, algorithms outside the configured
  list, and HS256 next to a public key are refused (RFC 8725). The key comes
  from configuration only, never from the token's `jku`/`jwk` headers. Failed
  tokens count against a per-IP lockout, and a role that needs a second
  factor still asks for it. A role mapping that reaches a role with an
  administrative permission (`*`, `auth:…`, an erase, a wildcard), directly or
  through a group, stops the method with `503 jwt_misconfigured` unless
  `AUTH_JWT_ALLOW_ADMIN_ROLES=on`.

### Added

- **`auth` signs people in with a JWT from a login system the site already
  runs (#435).** `POST /api/auth/jwt` checks the token once and turns it into
  a normal `auth` session: listed in the admin panel, revocable, and audited
  as `jwt:<issuer>`. It is off until `AUTH_JWT_ISSUER`, `AUTH_JWT_AUDIENCE`
  and one key source (a JWKS URL, a static public key, or an HS256 secret of
  at least 32 bytes) are set. Unknown people are refused by default
  (`AUTH_JWT_UNKNOWN=invite` or `create` changes that), and
  `AUTH_JWT_ROLE_MAP` maps the issuer's roles claim to `auth` roles and
  groups. Each sign-in adds and removes only what the mapping gave, never the
  owner role, and audits it as `roles_synced`. See
  `workers/auth/docs/EXTERNAL-JWT.md` and the new "Using an existing identity
  system" section of the `auth` README. The module manifest is 1.4.0.
- **An existing `auth` account can connect its identity at the external
  issuer (#435).** With `AUTH_JWT_LINK_URL` set, the account page shows
  **Connect <issuer>**, a link to the issuer's page. That page posts a token
  to `POST /api/auth/jwt/link`, which checks it like a sign-in but links
  nothing. The signed-in person then confirms on `/auth/jwt/link`, a form of
  this origin only, with a recent sign-in (or a recent second factor). The
  waiting identity lives five minutes and works once, and the link is
  audited as `method_linked`.
- **The login and account pages explain the external JWT refusals (#435).**
  `jwt_failed`, `jwt_unavailable`, `jwt_not_linked`, `jwt_email_unusable` and
  `jwt_link_expired` have a sentence of their own in English and Polish; the
  other languages keep the generic text.

### Changed

- **The Cloudflare Access bridge and the external issuer share one key
  cache, one sign-in path and one group-sync helper** in `auth`. Access
  behaves as before (#435).
- **ssgtheme: shorter, grouped docs sidebar and a wider desktop page.** A
  `docs_nav_groups` entry may name `headings` (slug → text), which splits the
  sidebar's list under small headings, and `variables.docs_nav_labels` (slug →
  text) gives a guide a shorter name in the sidebar only; the page keeps its
  full title. Without either, the sidebar renders as before. From 1280 px the
  container is 88rem wide instead of 72rem, guides get a 60rem column for
  their tables and code, and posts a 50rem one with the related-posts column
  kept at sidebar width. Phones and tablets are unchanged. The docs site uses
  both: five headings and short names in each section.

- **Docs reorganised: the core generator apart from the workers.** The
  worker parts of `docs/CONFIGURATION.md` moved to their own pages, and
  `CONFIGURATION.md` keeps a short paragraph and a link where each was:
  `endpoints:` → `docs/SERVER-ENDPOINTS.md`; `worker:`/`workers:`,
  `modules:`/`check_modules` and `web_push:` → `docs/WORKERS-CONFIGURATION.md`
  (merged with the matching prose from `WORKERS.md`); `admin_theme:` /
  `check_admin_theme` → `docs/ADMIN-THEME.md`. `docs/WORKERS.md` is now the
  entry point: a list of all 16 worker templates and the two services
  (`smtp-relay`, `tts-server`), how each runs, its admin panel and sign-in
  modes, with links to its README and guide (`ecommerce` was missing from the
  old list). Its secrets tables moved to `docs/WORKERS-SECRETS.md` and local
  development, deploying and topologies to `docs/WORKERS-DEPLOYMENT.md`. Every
  link to a moved section was updated. On the docs site the sidebar and the
  home page show two groups, "Core guides" and "Workers & modules", and the
  header has a Workers entry; `ssgtheme` gained an optional
  `variables.docs_nav_groups` for this (without it, the sidebar and home page
  render as before).

### Fixed

- **Docs navigation on phones (`ssgtheme`).** Below 1000 px the guide list no
  longer sits above every guide, forty-odd links before the first line. It
  folds into a "Documentation / *current page*" bar that stays under the
  header while scrolling; a tap opens the list as a scrollable overlay with
  focus on the current guide and the rest of the page inert, and Escape, a
  tap outside or picking a guide closes it, returning focus to the bar. It is
  folded before first paint, so the open list never flashes; without
  JavaScript the list stays open as before. Wide screens are unchanged. Between
  768 and 1000 px the header's brand no longer runs into the first link.

- **`ssg --http` answers a missing path with the site's `404.html` (#432).**
  Status 404, body of `<output>/404.html` as `text/html`, HEAD included, as
  static hosts do. Under `base_path` this applies inside the prefix; without a
  `404.html` the plain-text 404 stays. With `gzip: true` that response now
  carries `Content-Encoding: gzip` and its `Cache-Control` (before, the body
  was compressed and the header missing).
- **`site-graph.json` leaves out what `sitemap.xml` leaves out (#433).** The
  404 page, `noindex`, `sitemap: no` and redirect pages are no longer listed,
  so the 404 page no longer carries a canonical URL that does not exist. The
  graph, `llms.txt` and the sitemap share one rule, which means `llms.txt`
  now also skips a page that only the theme's rendered HTML marks `noindex`.
  `routes.json` still lists every route. `docs/AI-AGENTS.md` now says that
  `llms.txt` links to `/<page>/index.md` and that the flat `/<page>.md` copy
  is always written.
- **`pretty_urls` documented with all its values (#436).** The
  `docs/CONFIGURATION.md` table and the "Links the host redirects" section
  described a boolean. They now list `off`/`false`, `strip` and
  `strip-slash`/`true`, give what each one serves and redirects, and say that
  the value also decides canonical tags, `og:url`, JSON-LD and sitemap `<loc>`,
  and that a wrong value raises no warning unless `deploy: cloudflare` is set.

## [1.9.11] - 2026-11-15

### Security

- **The ssg Docker image runs on Alpine 3.24.4** (was an older 3.24
  digest). Tag and digest are both pinned, as before.
- **The designer's look preview, hardened after review:** a token value
  holding `//` (such as `image-set("//host/x.png")`, which loads from another
  host) is refused; a page at the 2 MB limit is read piece by piece instead of
  needing more than a Worker's 128 MB; the latest-post feed is read in linear
  time; each page the preview reads is capped by plan (`DESIGNER_PLAN`: 256 KiB
  on Free, 2 MB on Paid) and each fetch has 10 seconds (`upstream_timeout`,
  504) (GO-188).

### Added

- **Preview the site's look before publishing (designer-ui).** Under
  Colours and fonts, **Preview** shows the home page, the latest post or any
  path of the site with the unpublished colour and font tokens applied,
  light or dark, full or phone width. The worker fetches the public page
  without your credentials (no redirect off the host, at most 256 KiB on
  Free and 2 MB on Paid), removes
  every script, event handler and `javascript:` address, and serves it at
  `{base}/api/preview` with its own policy (no scripts, `sandbox`, framed by
  the panel only) for a sandboxed frame. Templates and settings are not
  previewed; fonts the site serves itself need `Access-Control-Allow-Origin`
  to appear. Nothing changes for existing deployments (GO-188;
  docs/DESIGNER.md, "Preview before publishing").
- **The editor and designer panels can use Workers Paid limits.** Set
  `EDITOR_PLAN = "paid"` (`editor-ui`) or `DESIGNER_PLAN = "paid"`
  (`designer-ui`) in `wrangler.toml` on a Workers Paid account and one
  publication may carry 50 files, 10 MiB per file and 20 MiB in all (Free:
  10 files, 2 MiB), with up to 125 requests to GitHub per call and a 28 MiB
  request body. Unset or `"free"` keeps today's limits, so existing
  deployments change nothing; any other value answers `503 bad_plan` on
  every path, naming the variable. `api/health`, `api/site` and `api/media`
  report the active plan and its limits, and the editor's image checks use
  them (GO-186; docs/EDITOR-OPERATIONS.md, "Limits per Cloudflare plan").
- **The shop's UCP checkout can be run through the official UCP conformance
  suite.** `SHOP_UCP_TEST_MODE = "true"` (off by default) accepts what the
  suite sends: an `http://` agent profile and order-event URL, its test
  payment handler (`mock_payment_handler`: `success_token` delivers the
  product without payment, `fail_token` is `payment_failed`) and
  `POST /testing/simulate-shipping/{id}` behind the new
  `SHOP_UCP_SIMULATION_SECRET` secret (add `/testing/*` to `routes_include`).
  The mode is refused — every UCP route answers 503 — next to a live Stripe
  key or Google Pay `PRODUCTION`; the API key stays required. Use it on a
  test deployment only. The run and what still fails, with the reasons:
  docs/UCP-OPERATIONS.md, "The conformance suite" (GO-187).
- **UCP Get Order.** `GET /api/shop/ucp/orders/{id}` returns the full order
  a UCP checkout placed (order.md), behind the same API key; any other order
  is `not_found` (GO-187).
- **`availability: unknown` in the ACP feed.** A page or feed whose
  `availability` (or `merchant.availability`) says `unknown` is written as
  `unknown` in the ACP feed, which OpenAI's product feed accepts; the
  Google Merchant row of the same product stays `in_stock`, as before, and
  is now counted in the "state no availability" warning. Nothing changes
  for any other value (GO-187).
- **Your own SMTP server for the newsletter (`services/smtp-relay`).** A
  Postfix 3.11 image on Alpine 3.24.4 for linux/amd64, linux/arm64 and
  linux/arm/v7 that the `newsletter` and `newsletter-ui` SMTP transport can
  send through: ports 465 (implicit TLS) and 587 (STARTTLS), a login required
  on both, OpenDKIM signing that covers `List-Unsubscribe` and
  `List-Unsubscribe-Post`, and `RELAY_MODE` `direct` (recipients' MX),
  `smarthost` (for networks that block port 25) or `hold` (accept and keep,
  for testing). It refuses to start without a valid certificate, relays only
  for the logged-in sender's own domains, never listens on port 25, and
  reloads itself when the certificate is renewed. Settings come from
  environment variables, passwords from files. With a docker compose file,
  a smoke test (TLS, login, open-relay test, DKIM verification), its own
  workflow publishing `ghcr.io/spagu/ssg-smtp-relay` and
  `tradik/ssg-smtp-relay` (Docker Hub) from tags
  `smtp-relay-vX.Y.Z` (`make smtp-relay-image`, `make smtp-relay-test`), and
  a native install for Raspberry Pi OS with systemd units from the same
  templates. Guides: docs/SMTP-SERVER.md (requirements: static IP, PTR,
  outbound port 25, firewall, connecting the Worker, testing, risks),
  docs/SMTP-SERVER-DNS.md (SPF, DKIM, DMARC) and docs/SMTP-SERVER-PI.md
  (GO-189).

### Changed

- **A service token's commits in the designer panel are signed like the
  editor's.** `designer-ui` now authors them `service account <id>` at
  `<id>@service-account.invalid` (before: `service <id>` at
  `<id>@service.invalid`), the format `editor-ui` already used. Commits made
  by people are unchanged. If a script or a history filter matches the old
  address, match `@service-account.invalid` instead; older commits keep
  theirs. The two panels now share one copy of their common worker code
  (gate, operations, request pipeline, repository, MCP endpoint,
  configuration files): `editor-ui` is the source and `designer-ui` holds
  byte-identical copies checked by a test (GO-185). Nothing else changes in
  either panel's answers.
- **Every UCP checkout response carries `payment`.** It is
  `{"instruments": []}` until the platform has paid (before: left out). The
  field is optional in the protocol and platforms read it back on update;
  nothing to do (GO-187).

## [1.9.10] - 2026-11-15

### Security

- **Configuration keys that read files or add third-party scripts are no
  longer plain.** The configuration schema now classes
  `shortcodes[].template`, `render_hooks` and `outputs_custom[].template`
  (ssg reads these files wherever they point, so `/proc/self/environ` or
  `.git/config` could be published as a page), and `analytics` and
  `analytics_ids` (a tag id runs its owner's JavaScript on every page) as
  `executes`. Changing them through the designer panel needs
  `designer-ui:advanced`. A `template:` set through the settings overlay must
  be one folder name.
- **Redirect rules cannot be smuggled in through an alias.** A front-matter
  alias or a `redirects:` entry containing a space or a line break could write
  extra rules into `_redirects`, such as a site-wide redirect. Such entries
  are now dropped with a warning naming them. Valid entries are written
  exactly as before.
- **`auth` always treats the editor and designer write permissions as
  sensitive.** `designer-ui:theme`, `designer-ui:advanced` and
  `editor-ui:publish` reach a service token only with the owner's
  `allowSensitive`, also when `AUTH_KNOWN_PERMISSIONS` does not list those
  modules. `editor-ui:publish` is sensitive because ssg renders raw HTML in
  Markdown: an article can carry a script that runs, on the site's own
  origin, for every administrator who opens it.
- **Keys that can send visitors elsewhere are no longer plain.** `redirects`,
  `link_rewrites`, `domain` and `modules[].url` are now `executes` in the
  configuration schema: a `_redirects` rule, a rewritten link, the site's
  domain or a module's base path can point people at another host, and a
  redirect over `/api/auth/*` could imitate the login page. Builds are
  unchanged — the class only decides who may change a key in the designer
  panel. **What changes:** changing these four through designer-ui now needs
  `designer-ui:advanced`; someone who edited them with `designer-ui:settings`
  alone needs that permission added, or edits `.ssg.yaml` in the repository.
  The panel shows `domain` and `redirects` with their English description,
  as it does every other non-plain key.
- **A page can no longer be silently replaced by a file ssg generates.** A
  front-matter `link:` that names a file (`/robots.txt`, `/sitemap.xml`,
  `/search-index.json`, a feed) used to lose to the file ssg writes there
  afterwards, or to a file of the same name in `static/`: the build was green
  and the site served something other than the page. That now stops the build
  with `output collision at /robots.txt: <page> and the robots.txt this build
  generates …`, as two pages at one address already do (#346). Naming such a
  file in `link:` stays allowed: a page at `/robots.txt` with `robots_off:
  true`, or at `/search-index.json` without `search_index`, builds as before,
  and HTML pages are not affected. **What to do if your build now stops
  here:** that page was never published — set a different `link:` on it, or
  turn the generated file off (`robots_off`, `sitemap_off`, …) if the page is
  meant to be that file, or remove the file from `static/`.
- **Request bodies of editor-ui and designer-ui are read with a running
  limit.** A body sent without `Content-Length` (chunked) was read whole
  before its size was compared with the 8 MB limit. It is now read as a
  stream and abandoned at 8 MB with the same `413 too_large` answer; the
  limit is unchanged, and is counted in bytes as the declared length always
  was. A body that is not UTF-8 is refused as invalid JSON, as the MCP
  endpoints already did.
- **`ssg config view --effective` masks every secret key the schema knows.**
  The list of keys it masked was written by hand and missed `tts.api_key`,
  `workers[].auth.token`/`password`/`value`, `endpoints[].password`,
  `notifications[].headers` and `ai.models.*.key`. Masking now follows the
  configuration schema: every key of class `secret`, in list elements and map
  values too. Every key masked before is still masked. **What changes:** more
  values read `«redacted — read it from the file or the environment»` in that
  view; `ssg config view` without `--effective` still prints the file as
  written.

- **gosec 2.30.0 in CI, and OpenTelemetry 1.47.0 in its tool module**
  (GHSA-q7gw-24fr-5p69, Dependabot alert 6). The module that pins the gosec
  build for CI and `make security` (`.github/tools/gosec`) pulled
  `go.opentelemetry.io/otel/trace` 1.45.0, where attribute values made of
  U+FFFD runes bypass `AttributeValueLengthLimit`. Only the CI scanner's own
  build used it — the ssg binary never did. gosec 2.29.0 → 2.30.0 and the
  OpenTelemetry modules → 1.47.0; `make security` reports no findings with
  the new gosec.

### Fixed

- **The development server prints its address before it starts serving.**
  The "Starting HTTP server at …" line came from the server's own goroutine
  and could race a caller that redirects standard output around the start
  (the race detector caught it in a `ssg migrate --http` test). The line is
  now printed first, on the caller's side; the text is unchanged.

- **`picostore` product pages name the book's author in the Book JSON-LD.**
  The theme read `author` from `.Extra`, but `author` is a reserved
  front-matter key, so every book said `"author": {"name": ""}`.
  `getAuthorName` now also takes a page and returns a plain `author: "Jane
  Doe"` as written; a book without an author gets no author object.

- **Shop: the buyer gets an invoice link for an ordinary web order.** An
  order paid through the Stripe or PayPal webhook, or marked paid in the
  panel, emailed the download links but no invoice, because only the order
  key's hash is stored. Fulfilment now issues a key for the invoice alone,
  mails it once and keeps only its hash (migration 7, `invoices.link_hash`).
  The thank-you page shows "Your invoice" once the order is paid
  (`invoiceUrl` in the status answer, carrying back the key the page sent).
- **Shop panel: invoices open from the order screen.** Each invoice and
  credit note is a link that saves the same page the buyer sees, from the
  new `GET /api/shop/admin/invoices/:number` (`ecommerce:read` in `auth`
  mode), ready to open and print.
- **Shop panel: "Export CSV" works with the shared password.** It was a
  plain link, so the download left without the password (which the panel
  keeps in memory only) and the browser cancelled a 401. It is now fetched
  with the panel's credentials and saved; it shows only to accounts with
  `ecommerce:export`.
- **Shop panel: the Payments screen shows `wrangler pages secret put` and
  the missing secret names as code**, not as text between literal backticks.
- **`picostore` checkout and header in light mode.** "Pay with PayPal" was
  white text on a transparent button over the light summary box; it is now
  an outline button (9.0:1 light, 5.7:1 dark; border 7.8:1 and 4.2:1). The
  basket count was Indigo 900 on Indigo 700 (1.5:1) in light mode; it is
  white (9.0:1), and Indigo 900 on Indigo 200 (5.7:1) in dark. The basket
  and scheme icons are inline SVG instead of an emoji that showed as a
  missing glyph without an emoji font; the "Built with ssg" line has the
  footer's side margins at 360 px; a product's description no longer runs
  on from the "Delivery" row.
- **Shop README lists the Stripe webhook events the shop handles** —
  `checkout.session.async_payment_succeeded` and `async_payment_failed`
  instead of `payment_intent.payment_failed`, which nothing handles; a test
  keeps the README, the Payments screen and the handler in step.
- **`picostore` links that look like buttons are announced as links.**
  "Details", "Checkout", "Back to the basket" and "Keep browsing" carried
  `role="button"`, which tells a screen reader to expect a button that the
  Space key presses; a link answers only Enter. They now use the theme's
  `.ps-button` class, drawn with Pico's own button variables (rendered
  pixel-identical in light and dark).
- **SonarCloud findings on the 1.9.10 code** (reliability and security
  rating): un-awaited promises in the shop and the shop panel are marked
  as deliberate (each function reports its own failures); comma
  expressions in the editor's key handlers are plain statements; sorts and
  `reduce` calls state their comparator and start value; a regular
  expression's alternation is grouped (same matches, proven by a test).
  The editor's git blob id keeps SHA-1, which is what git names objects
  by, in a named function that says so.
- **Muted text in `ssgtheme` meets WCAG 2.2 AA on sunken panels.**
  `--color-fg-muted` was `#64748b`: 4.76:1 on the page, but 4.29:1 on
  `--color-bg-sunken`, below the 4.5:1 AA needs for body text. It is now
  `#5d6b80` (5.41:1 on the page, 4.88:1 on sunken panels); dark mode was
  already compliant (5.71:1). Found by the designer panel's own contrast check.

- **`ssg mcp` answers as the MCP 2026-07-28 revision specifies** (#427).
  `server/discover` names its list `supportedVersions`; the old
  `protocolVersions` field is still sent for this release, so a client that
  reads it keeps working, and will then be removed. The `-32022` error carries
  `requested` beside `supported`. Over HTTP a modern request with an unknown
  method gets `404` and one with an unsupported version `400`, each with its
  JSON-RPC error; initialize-era requests keep getting `200` exactly as
  before. Deliberately unchanged: an `initialize` still echoes the client's
  version — the lifecycle only recommends answering an unknown one with a
  supported version, and older clients rely on the echo.

- **A Markdown file that starts with a byte order mark keeps its
  frontmatter.** Some Windows editors save UTF-8 with a BOM before the opening
  `---`. ssg read the first line as `\ufeff---`, treated the file as having no
  frontmatter, published the YAML as body text and took the title from the
  first heading instead. A BOM at the very start is now dropped before
  parsing; one later in the text stays content. A site with such files gets
  their real titles, slugs and dates from this release on — which can move
  those pages to the URLs their frontmatter always asked for.

- **A scaffolded worker template passes its own tests** (#423). The manifest
  and summary tests import the module reader from `workers/`, which `ssg new
  worker` did not write, and the copy guard asserted a drifted copy even when
  `workers/auth` was not there to compare with. `ssg new worker` now writes
  the four shared files (`workers/module-manifest.ts`,
  `module-summary-kit.ts`, `module.schema.json`, `module-summary.schema.json`)
  when they are missing — an existing copy is never overwritten, only named
  on stderr when it differs — and the guard's test skips, saying why, outside
  this repository. Checked by scaffolding each of `newsletter`,
  `newsletter-ui`, `comments`, `core`, `auth`, `web-push` and
  `republish-trigger` into an empty project and running its suite: no
  failures. The printed `worker:` block is unchanged.

- **Posts and docs fit a phone screen in `ssgtheme`.** The post and docs
  layouts are grids whose single column on narrow screens was `1fr`, and a
  bare `1fr` column is never narrower than its widest unbreakable content: one
  long code line or URL made the whole article — text, headings, comment form
  — wider than the screen. The column is now `minmax(0, 1fr)`; code blocks
  scroll inside their own box. All 150 pages of the docs site fit 360 and 390
  pixels wide.
- **The Listen button stays hidden where it cannot work** (#417). It arrives
  with `hidden` and its script shows it only when the page has an MP3 or the
  browser can speak; `ssgtheme` gave the button a `display`, which beats the
  browser's own `[hidden]` rule, so readers without speech synthesis saw a
  button that did nothing. The theme now restates `[hidden]` for the Listen,
  Print and Cook mode buttons, and the docs tell theme authors to do the same.

### Added

- **A shop for a static site: the `ecommerce` worker template, the
  `picostore` theme and the `examples/ebook-shop` example site.** ssg builds
  the product pages. The worker runs the parts a static site cannot:
  - **Selling:** the basket, checkout with Stripe or PayPal, payment
    webhooks checked by signature and time window, fulfilment, download
    links from R2, and HTML invoices numbered without gaps (credit notes on
    refunds).
  - **Prices and VAT:** prices are gross, kept in minor units, with a VAT
    table per country.
  - **Panel:** an admin panel at `/ecommerce-admin/` for orders, payments,
    products and settings.
  - **Sign-in:** the same three modes as the other panels — Cloudflare
    Access, `auth` accounts with `ecommerce:*` permissions, or a shared password.
    The shop's own accounts from the earlier `ecommerce` branch are gone.
  - **`core`:** the shop appears on the admin home page with a summary of
    orders to handle and failed payments.
  - **Tests:** the template is tested with `node --test` and needs no npm
    packages.
  - **ssg sells nothing.** Payment accounts and contracts with providers are
    the shop owner's.

  Scaffold it with `ssg new worker ecommerce` and start from
  `examples/ebook-shop`. Guide: the blog post "A Shop on a Static Site" and
  `workers/ecommerce/README.md`.

- **Edit content and design in the browser: two new worker templates,
  `editor-ui` and `designer-ui`.** Both are standalone Workers. They read
  the site from its GitHub repository and publish each change as one commit
  on the configured branch, and the site's CI builds it as after any push.
  Setup is three things: the repository, a repository token held as a Worker
  secret (never in `.ssg.yaml`), and the `auth` worker.
  - **Sign-in.** Both work **only with `auth`**: every publication has an
    author and needs a permission. There is no shared-password or Access-only
    mode, and without a complete `*_AUTH_*` set every request gets 503.
  - **`editor-ui`** offers:
    - the site's Markdown articles in a Markdown editor with a button bar,
      list continuation, a preview and a frontmatter form;
    - images pasted from the clipboard, checked by their bytes and named by
      content, committed together with the article;
    - drafts kept in the browser, a conflict screen when someone else
      changed the file, and history with restore;
    - an Insert list of the site's components, shortcodes and blocks;
    - articles stored in MDDB as an optional second source.
  - **`designer-ui`** shows **every configuration key** from ssg's schema,
    grouped and searchable, and writes changes to the `.ssg.designer.json`
    overlay. Keys that run code, deploy, read files or send visitors
    elsewhere need `designer-ui:advanced`. It also has colours and fonts
    with live WCAG 2.2 contrast checks, and the theme's files. Settings and
    files go out as one commit.
  - **Without the panels.** Both have a REST API (OpenAPI in each template)
    and an MCP endpoint, so an assistant or a script can work through a
    service token of `auth`. `editor-ui:publish`, `designer-ui:theme` and
    `designer-ui:advanced` are sensitive: a service token gets them only
    with the owner's permission.
  - **Not built in this version:** pull requests and preview deployments,
    GitLab or Forgejo, a live preview of the site's look.
  - **Docs:** `docs/EDITOR.md`, `docs/EDITOR-API.md`,
    `docs/EDITOR-OPERATIONS.md`, `docs/DESIGNER.md`, and the guide "Edit and
    Design in the Browser" on the blog. Scaffold with
    `ssg new worker editor-ui` / `designer-ui`.
- **A module can declare a permission sensitive** (`"sensitive": true` in
  `module.json`, optional; the manifest contract stays 1). `auth` withholds
  such a permission from service tokens unless the owner allowed it.
- **`ssg init` writes `.dev.vars`, `.dev.vars.*` and `.wrangler/` into the
  new site's `.gitignore`.** They hold a Worker's local secrets and state
  under `wrangler dev`.

- **Every configuration key, described, and a settings overlay.**
  `ssg config schema` prints every configuration key as JSON: path, type,
  default, description, form group and class (`plain`; `executes` for
  commands, deployment, servers, programs and directories the build reads;
  `secret` for credentials). It is built from ssg's own config types, and a
  test fails on any key without an entry. A `.ssg.designer.json` beside a YAML
  config is laid over it at load time: mappings merge, lists and other values
  replace, `null` removes a key. An unknown key, a wrong type, invalid JSON or
  a literal value in a secret key stops the build, naming the key. Sources in
  order: defaults, `include:` files, the config file, the overlay, flags.
  Without the file nothing changes. `--watch` rebuilds when the overlay
  changes, and `ssg config view --effective` names the keys it set. The
  designer allow-list of `ssg mcp` now comes from the schema; its keys, kinds
  and descriptions are unchanged.
- **One checklist for writing your own module**:
  [docs/MODULE-REQUIREMENTS.md](docs/MODULE-REQUIREMENTS.md) says what a
  worker must contain to work with `core` (the shared navigation and the
  admin home page) and with `auth` (one sign-in, a permission per action) —
  what the two give your worker in return, then three levels of requirements, each rule linked to the format that defines it. Until now the
  rules were spread over the manifest, contract and `core` documents.
- **`slug_transliterate: true` keeps Latin letters in slugs** (#426). The
  slugs ssg makes from labels — tag, series and custom taxonomy terms,
  authors, categories an extra content source names, pages
  built from external-source records, story pages —
  kept only `a–z` and `0–9`, so "Zażółć gęślą jaźń" became `za-g-l-ja` and
  "Straße" `stra-e`. With the switch on, diacritics are dropped (Unicode NFD)
  and letters NFD leaves whole are folded by a small table (`ł → l`,
  `ß → ss`, `æ → ae`, `œ → oe`, `ø → o`, `đ`/`ð → d`, `þ → th`, `ı → i`,
  `ħ → h`, `ŀ → l`, `ĳ → ij`, `ŧ → t`): `zazolc-gesla-jazn`, `strasse`.
  Other scripts are not romanised and slug to nothing, as before. Off by
  default: existing sites build byte for byte as they did. When on, every
  archive whose slug moved gets a 301 from its old URL in `_redirects`, and a
  record page an alias (301 plus a stub). Slugs from file names and `slug:`
  front matter never went through this rule and do not change. The editor-ui
  worker proposes file names with the same rule when the site sets the key;
  both test against one table, `internal/models/testdata/slug-translit.json`.
- **A product feed for the Agentic Commerce Protocol: `format: acp`**
  (#197). A declared feed writes JSON Lines in the field names of OpenAI's
  product feed schema, one row per `Product` (or per variant of a
  `ProductGroup`) in the pages' `schema:` JSON-LD — the same reading as the
  `google-merchant` feed — with the seller block from the feed's `acp:` key
  and per-page `acp:` front matter. Without `acp.seller_name`,
  `acp.target_countries` or `acp.store_country` the build stops and names
  them; a row missing title, description, url, brand, image or price is left
  out. Guides: [docs/ACP.md](docs/ACP.md) and
  [docs/ACP-OPERATIONS.md](docs/ACP-OPERATIONS.md).
- **UCP attributes on the Merchant feed: `ucp:` on a `google-merchant`
  feed.** It adds Google's Universal Commerce Protocol attributes —
  `native_commerce` with `checkout_eligibility`, `merchant_item_id`,
  `item_group_title`, `variant_option`, `consumer_notice` — and writes
  checkout eligibility `FALSE` for pre-orders, used or refurbished items and
  offers with no returns, or where a page sets
  `merchant.checkout_eligibility: false`. Without `ucp:` the Merchant feed is
  byte for byte what it was. Guides: [docs/UCP.md](docs/UCP.md) and
  [docs/UCP-OPERATIONS.md](docs/UCP-OPERATIONS.md).
- **`check_acp` / `--check-acp` and `check_ucp` / `--check-ucp`** (`""`,
  `warn`, `strict`; `--strict` sets both to strict) name each problem in
  those feeds by source file, feed, item and field: missing required
  fields, a price without a currency, an availability no page states,
  malformed or mismatched amounts, duplicate ids, product or policy URLs that
  do not resolve in the output (ACP); restricted products, consumer notices
  and variant groups Google would not accept (UCP). With a check off the
  build prints one line when there is something to see. **A feed that comes
  out with no rows is a finding too**, naming the feed and the likely cause —
  no selected page has a `schema:` Product (plain `sku:`/`price:` front
  matter gives no row), or every product lacks a required field: `warn`
  reports it, `strict` fails the build, and with the check off the build
  prints one line. These feeds are new in this release, so no existing
  build changes. `examples/ebook-shop` now declares both feeds, from a
  `schema:` Product on each book with a PNG cover beside the SVG one.
- **ACP and UCP checkouts in the shop worker** (`workers/ecommerce`), both
  off until switched on (404 on every route; 503 when switched on with a
  setting missing). ACP (`SHOP_ACP_*`): `POST /api/shop/acp/checkout_sessions`,
  `GET`/`POST …/{id}`, `POST …/{id}/complete` and `…/{id}/cancel`, ACP
  release `2026-04-17`, bearer token, payment with a Stripe Shared Payment
  Token, signed `order_create` and `order_update` events.
  UCP (`SHOP_UCP_*`): the business profile at `/.well-known/ucp` and
  `POST /api/shop/ucp/checkout-sessions`, `GET`/`PUT …/{id}`,
  `POST …/{id}/complete` and `…/{id}/cancel`, UCP release `2026-04-08`,
  `X-API-Key`, Google Pay tokenized for Stripe, order events signed with
  RFC 9421 HTTP Message Signatures (ES256). Prices, tax and fulfilment come
  from the storefront's own code; orders carry the channel `acp` or `ucp`.
  Tested against fakes written from the published documents, never against
  a live platform, Google Pay or Stripe. What each specification left open
  and what the code chose: `workers/ecommerce/ACP.md` and
  `workers/ecommerce/UCP.md`.
- **`workers/ecommerce/acp-feed-push/`**, a standalone Worker with one Cron
  Trigger that fetches the published ACP feed and sends it unchanged to a
  platform that wants it pushed (`ACP_FEED_SOURCE_URL`,
  `ACP_FEED_TARGET_URL`, `ACP_FEED_METHOD`, the `ACP_FEED_TOKEN` secret). It
  refuses an empty feed and one above `ACP_FEED_MAX_BYTES`, and logs one
  JSON line per run without paths or the token. It does not speak the
  protocol's own Feed API.

### Changed

- **`ssg mcp` no longer lets an assistant change `templates_dir` or
  `static_dir`.** Both name directories the build reads, and `static_dir` is
  copied verbatim into the public output: `static_dir: .` set through
  `designer_config_set` would publish the whole repository, `.ssg.yaml`
  included. They now answer like any key outside the allow-list (46 keys
  remain). **If you relied on this**, set them in `.ssg.yaml` or with
  `ssg config set`; nothing else about `designer_config_set` changes.

- **The `ssgtheme` home page leads with `Static site generator for agent-native
  publishing`** and replaces the earlier marketing copy with concrete descriptions
  of the Markdown/`llms.txt`/`site-graph.json`/WebMCP/ACP/UCP outputs, build
  speed, SQL/API sources, API docs and edge workers.
- **No GitHub Action runs on Node 20 any more.** The snap build and publish
  call `snapcraft` directly instead of snapcore's actions, which still declare
  Node 20; every other action already declared Node 24. The key-generation
  scripts of the `auth` and `web-push` workers now say Node 24 or later.

## [1.9.9] - 2026-11-14

### Added

- **`auth`: accounts for the people who run the site's panels.** A new,
  optional Pages Functions template (`ssg new worker auth`, D1 database
  `AUTH_DB`). Until now a panel was either one shared password or Cloudflare
  Access, and neither knew who did what. With `auth` every person has an
  account, and every account has its own permissions.
  - *Invitations are the only way in.* The first owner is created once with a
    bootstrap secret; everyone else is invited by e-mail (or by a one-time
    link you pass on when no mail transport is set) with roles no wider than
    the inviter's own. Nobody can sign up.
  - *Ways to sign in*, each switched on by its own variables: a password
    (PBKDF2-SHA256), Google, Microsoft, Apple, GitHub and Facebook (OpenID
    Connect or OAuth 2.0 with PKCE; the identity is the provider's account id,
    and an address only opens an invitation when the provider says it is
    verified), and Cloudflare Access as one more method, with identity from
    Access and permissions from `auth`. Each person picks their methods and
    may add or remove one; the last cannot be removed. Methods can be
    narrowed per role and per address domain.
  - *Roles, groups, permissions.* A permission is `worker:action`
    (`comments:moderate`, `newsletter:send`, `newsletter:erase`); a role is a
    set of them; people and groups get roles. Built-in roles: `owner`,
    `newsletter-editor`, `newsletter-viewer`, `comments-moderator`. The last
    active owner cannot be removed, blocked or demoted by any route.
  - *Sessions.* A short access token signed with ES256 in a `__Host-` cookie
    (10 minutes by default), a refresh token that rotates on every use and
    revokes the whole session when an old one comes back, "log out" and "log
    out everywhere", password change and reset links, failed-login locks per
    address and per IP, optional Turnstile, CSRF checks that also cover plain
    HTML forms. The public key is published as a JWKS; the signing key
    rotates with two public keys side by side.
  - *A second factor*: authenticator apps (TOTP, with a QR code drawn by the
    worker), one-time backup codes and passkeys (WebAuthn). Required by
    default for `owner` and for any role that can send, erase or administer
    (`AUTH_MFA_ROLES` changes that), asked for again before sensitive changes
    (step-up), with recovery by another owner and a one-time break-glass
    secret for a sole owner. **It is off until `AUTH_MFA_KEY` is set** — see
    Security below.
  - *Service accounts and machine tokens* for CI, cron and scripts: a long
    secret shown once, exchanged at `POST /api/auth/token` for a short access
    token that the other workers check like a person's. Each token has an
    expiry and may be narrower than its account's roles.
  - *Pages and a panel*: sign-in, "Your panels" and account pages that work
    without JavaScript, and an admin panel at `/auth/admin/` (people,
    invitations, groups, roles, an access matrix, sessions, service
    accounts, Access group mappings, the audit log and the worker's status).
    English, Polish, Hindi, German and French, light and dark, WCAG 2.2 AA,
    a strict CSP, nothing loaded from another origin.
  - *An audit log* of sign-ins, refusals and every administrative change,
    kept `AUTH_AUDIT_RETENTION_DAYS` (365) days, with a CSV export.
- **One sign-in for every panel: the portable session verifier.** Other
  workers do not call `auth` on each request. They carry a byte-for-byte copy
  of one import-free file (`workers/auth/portable/session-verifier.ts`, a
  test in each template keeps it identical) that checks the token locally
  with the public key. `workers/auth/docs/CONTRACT.md` describes the token,
  the cookies, every refusal and its HTTP answer, and the order of admin
  modes, **Access → `auth` → password**, so your own worker can accept the
  same sessions.
- **The `auth` mode in five existing templates**, each switched on only by
  its own `<PREFIX>_AUTH_*` variables:
  - `comments`: `comments:read`, `comments:moderate`, `comments:delete`,
    `comments:import`; the panel shows who is signed in and only the actions
    the account may use; every approve, spam, delete, purge and import is
    recorded in a new `comment_events` table (who, what, which comment, in
    which mode).
  - `newsletter`: counts need `newsletter:read`, the CSV `newsletter:export`,
    the purge `newsletter:settings`.
  - `newsletter-ui`: every route of its API names its permission
    (`newsletter:read`, `:edit`, `:send`, `:import`, `:export`, `:erase`,
    `:suppress`, `:settings`) and a test fails for a route that does not;
    the panel reads `GET {base}/api/me` and hides what the account cannot
    use. A new **Activity** view and `GET {base}/api/audit` show the audit
    trail: every state-changing admin request, with who, what, on which id
    (never an address) and the answer.
  - `web-push` and `republish-trigger`: a service token holding
    `web-push:notify` / `republish-trigger:run` opens `notify` /
    `republish`, next to the shared key, which keeps working.
- **`core`: the site's modules, one admin home and one navigation.** A new,
  optional Pages Functions template (`ssg new worker core`). It knows which
  modules the site runs from a registry the build writes, and asks each one
  how it is.
  - *The admin home page* at `/core/`: what needs attention across all
    modules (comments waiting, a campaign the send engine paused, uncertain
    sends), a card per module with its state and numbers, and the site's
    basics (the build report, the sign-in mode, configuration problems,
    module versions).
  - *The shared navigation*: one line in a panel's HTML
    (`/core/nav.js`) gives it a bar linking every panel the person may
    open. `comments`, `newsletter-ui`, the `auth` panel and the home page
    use it; without `core` it does not appear.
  - *Module management* with the optional `CORE_DB` database: order,
    visibility, labels per language and notes, a status history, a change log
    and settings export and import. Hiding a module is cosmetic, and the page
    says how to really switch one off.
  - *Panel theming*: `admin_theme:` in `.ssg.yaml` (a name, a logo, a main
    colour and an accent, font stacks and same-host font files). The build
    derives a light and a dark palette in which every pair meets WCAG 2.2
    contrast, adjusts a colour that cannot and says so, and writes
    `/core/theme.css`. The **Appearance** view shows the result.
  - The same three sign-in modes as the other panels. `core` is not a
    security boundary: it never proxies a request or authorizes anything for
    a module, asks modules only on its own host and forwards only the
    caller's own credential.
- **Module manifests and summaries in every template.** Each template has a
  `module.json`: its name and description in five languages, its panel,
  navigation entries, the permissions its admin surface distinguishes, and
  how to really switch it off (format: `workers/module.schema.json`, guide:
  `docs/WORKER-MODULES.md`). `comments`, `newsletter`, `newsletter-ui`, `auth`
  and `core` serve it at `…/api/module` behind their own admin check, and all
  but `core` serve a summary at `…/api/module/summary`: a few counts, things
  that need attention and configuration problems, never personal data.
- **ssg: the module registry and the panels' look.** With `core` in
  `workers:` the build checks every bundled worker's `module.json` and writes
  `functions/_ssg-modules.json`, which the core function bundles and which is
  never served. New keys: `modules:` (`id`, `url`, optional `dir`) declares a
  standalone Worker such as `newsletter-ui`; `check_modules` (`off`, `warn`,
  `strict`; default `warn`) reports invalid manifests, duplicate ids and
  colliding paths; `admin_theme:` (above); `check_admin_theme` (default
  `warn`) reports a logo or font file missing from the output, a `tokens:`
  override that breaks contrast, and `admin_theme` without `core`. When
  `workers/core` exists, `ssg new worker` prints one more line on how the new
  template joins the registry.
- **`make test-workers` runs every template that has tests**: `comments`,
  `auth`, `core`, `republish-trigger`, `web-push`, `contact-form`,
  `newsletter`, `newsletter-ui`, and the cross-template test of every
  manifest and summary.

New settings, all optional unless a README says otherwise:

- `auth` — vars: `AUTH_ISSUER`, `AUTH_AUDIENCE`, `AUTH_PREVIOUS_PUBLIC_KEY`,
  `AUTH_TOKEN_MINUTES`, `AUTH_SESSION_DAYS`, `AUTH_REFRESH_GRACE_SECONDS`,
  `AUTH_PBKDF2_ITERATIONS`, `AUTH_PASSWORD_MIN`, `AUTH_PASSWORD_MAX`,
  `AUTH_PASSWORD_LOGIN`, `AUTH_LOCK_ACCOUNT_FAILURES`, `AUTH_LOCK_IP_FAILURES`,
  `AUTH_LOCK_BASE_SECONDS`, `AUTH_LOCK_MAX_SECONDS`, `AUTH_TURNSTILE_AFTER`,
  `AUTH_TURNSTILE_SITE_KEY`, `AUTH_LOGIN_URL`, `AUTH_AFTER_LOGIN_URL`,
  `AUTH_KNOWN_PERMISSIONS`, `AUTH_INVITE_HOURS`, `AUTH_RESET_MINUTES`,
  `AUTH_ROLE_METHODS`, `AUTH_RECENT_SIGNIN_MINUTES`, `AUTH_MFA_ROLES`,
  `AUTH_STEP_UP_MINUTES`, `AUTH_SERVICE_TOKEN_MAX_DAYS`,
  `AUTH_SERVICE_ACCESS_MINUTES`, `AUTH_AUDIT_RETENTION_DAYS`,
  `AUTH_GOOGLE_CLIENT_ID`, `AUTH_MICROSOFT_CLIENT_ID`, `AUTH_MICROSOFT_TENANT`,
  `AUTH_APPLE_CLIENT_ID`, `AUTH_APPLE_TEAM_ID`, `AUTH_APPLE_KEY_ID`,
  `AUTH_GITHUB_CLIENT_ID`, `AUTH_FACEBOOK_CLIENT_ID`,
  `AUTH_FACEBOOK_API_VERSION`, `AUTH_<PROVIDER>_ALLOWED_DOMAINS`,
  `AUTH_ACCESS_TEAM`, `AUTH_ACCESS_AUD`, `AUTH_ACCESS_LINK_BY_EMAIL`,
  `AUTH_ACCESS_AUTO_CREATE`, `AUTH_ACCESS_DEFAULT_ROLE`,
  `AUTH_ACCESS_ALLOWED_DOMAINS`, `AUTH_MAIL_FROM`, `AUTH_MAIL_FROM_NAME`,
  `AUTH_SMTP_HOST`, `AUTH_SMTP_PORT`, `AUTH_SMTP_USER`, `AUTH_SMTP_HELO`;
  secrets: `AUTH_SIGNING_KEY` (required), `AUTH_BOOTSTRAP_TOKEN`,
  `AUTH_HASH_SALT`, `AUTH_TURNSTILE_SECRET` (falls back to
  `TURNSTILE_SECRET`), `AUTH_MFA_KEY`, `AUTH_MFA_KEY_PREVIOUS`,
  `AUTH_MFA_RESET_TOKEN`, `AUTH_GOOGLE_CLIENT_SECRET`,
  `AUTH_MICROSOFT_CLIENT_SECRET`, `AUTH_GITHUB_CLIENT_SECRET`,
  `AUTH_FACEBOOK_CLIENT_SECRET`, `AUTH_APPLE_PRIVATE_KEY`,
  `AUTH_RESEND_API_KEY`, `AUTH_MAILCHANNELS_API_KEY`, `AUTH_SMTP_PASSWORD`;
  binding: `AUTH_DB` (D1, required).
- `core` — vars: `CORE_LOGIN_MAX_FAILURES`, `CORE_LOGIN_WINDOW_MINUTES`,
  `CORE_AUTH_ISSUER`, `CORE_AUTH_LOGIN_URL`, `CORE_AUTH_PUBLIC_KEY` or
  `CORE_AUTH_JWKS_URL`, `CORE_AUTH_AUDIENCE`, `CORE_ACCESS_TEAM`,
  `CORE_ACCESS_AUD`, `CORE_PROBE_TIMEOUT_MS`, `CORE_STATUS_DEADLINE_MS`,
  `CORE_STATUS_CACHE_SECONDS`, `CORE_BUILD_REPORT_PATH`, `CORE_HISTORY_DAYS`,
  `CORE_CHANGES_DAYS`; secret: `CORE_ADMIN_PASSWORD`; bindings: `CORE_DB`
  (D1) and `CORE_LOGIN_LIMITER` (rate limit).
- `comments` — `COMMENTS_AUTH_ISSUER`, `COMMENTS_AUTH_LOGIN_URL`,
  `COMMENTS_AUTH_PUBLIC_KEY` or `COMMENTS_AUTH_JWKS_URL`,
  `COMMENTS_AUTH_AUDIENCE`.
- `newsletter` and `newsletter-ui` (one set serves both) —
  `NEWSLETTER_AUTH_ISSUER`, `NEWSLETTER_AUTH_LOGIN_URL`,
  `NEWSLETTER_AUTH_PUBLIC_KEY` or `NEWSLETTER_AUTH_JWKS_URL`,
  `NEWSLETTER_AUTH_AUDIENCE`; `newsletter-ui` also
  `NEWSLETTER_AUDIT_RETENTION_DAYS`.
- `web-push` — `PUSH_AUTH_ISSUER`, `PUSH_AUTH_LOGIN_URL`,
  `PUSH_AUTH_PUBLIC_KEY` or `PUSH_AUTH_JWKS_URL`, `PUSH_AUTH_AUDIENCE`.
- `republish-trigger` — `REPUBLISH_AUTH_ISSUER`, `REPUBLISH_AUTH_LOGIN_URL`,
  `REPUBLISH_AUTH_PUBLIC_KEY` or `REPUBLISH_AUTH_JWKS_URL`,
  `REPUBLISH_AUTH_AUDIENCE`.
- `.ssg.yaml` — `modules:`, `check_modules`, `admin_theme:`,
  `check_admin_theme`.

- **`check_links_ignore`** in `.ssg.yaml`: site paths the link check skips,
  exact (`/core/nav.js`) or a prefix ending in `/`. For references that are
  optional by design — a worker panel loading the `core` worker's files when
  it is deployed.

### Changed

- **A site or worker without the new settings behaves as before.** The
  shared password stays a first-class mode in every worker and nothing warns
  about it; `auth` and `core` switch on only when you deploy them and set
  their variables. Without a `core` worker the build writes nothing new: no
  module registry and no theme (the golden corpora pin the output; the one
  change to a built site is `ssgtheme`'s rounded media, below). The
  backward-compatibility suites of `newsletter` and `newsletter-ui` from
  1.9.8 pass unedited; new suites pin the 1.9.8 answers of the `comments`
  admin endpoints, `web-push`'s `notify` and `republish-trigger`'s key
  check. The exceptions, all deliberate:
  - **With a `<PREFIX>_AUTH_*` variable set, the shared password is refused**
    in `comments`, `newsletter`, `newsletter-ui` and `core`: accepting it
    would bypass every permission. A partly set group answers `503` naming
    what is missing and never falls back to the password. Delete the password
    secret when you switch, so removing the variables later does not quietly
    bring it back. (`web-push` and `republish-trigger` keep accepting their
    key next to service tokens: it opens one action only.)
  - **Cloudflare Access mode now checks CSRF on writes** in `comments` and
    `newsletter`. Access lets through any request that carries its cookie,
    and the browser attaches that cookie by itself. In `comments`, a `POST`
    to the admin or import endpoint needs `x-ssg-auth: 1` (the panel sends
    it); in `newsletter`, the purge must come from the site's own origin
    (`Origin` or `Sec-Fetch-Site: same-origin`). A script that writes through
    Access with a service token must now send the header or the origin.
  - **The `comments` moderation page** moved its script and styles into
    files (`comments-admin.js`, `comments-admin.css`,
    `comments-admin-tokens.css`) and carries a strict CSP of its own: nothing
    inline, nothing from another origin. Links are readable in dark mode
    (they kept the light theme's blue before), and the sign-in form goes away
    after sign-in instead of staying above the queue.
  - **`newsletter-ui` keeps an audit trail in every mode**, in a new table
    `admin_audit` on its D1 database (schema version 6, created by itself;
    `subscribers` is still untouched). In password and Access mode it records
    `password` or the Access address as the actor.
  - **The panels ask for `/core/nav.js` and `/core/theme.css`.** `comments`
    and `newsletter-ui` load them from the site root; without `core` both
    answer 404 and the page looks as before.
  - **New read-only routes** behind each template's existing admin check:
    `/api/comments/module`, `/api/comments/module/summary` and
    `/api/comments/admin/whoami`; `/api/newsletter/module` and
    `/api/newsletter/module/summary`; `{base}/api/module`,
    `{base}/api/module/summary`, `{base}/api/me` and `{base}/api/audit` in
    `newsletter-ui`. With Cloudflare Access, extend the Access application to
    `/api/comments/module*` and `/api/newsletter/module*` if `core` should
    read them.
  - **`ssg new worker` writes one more file**, `module.json`, in every
    template. What it prints is unchanged, except the one extra line when
    `workers/core` exists.
  - **A worker's public file that lands on a file the build wrote stops the
    build** (#420, under Fixed).
- **`ssgtheme` rounds the corners of images in article bodies.** Images,
  video and embeds inside `.prose` (posts, pages, docs) take their radius from
  the new `--radius-media` token (12 px by default; `0` restores square
  corners). Status badges are not rounded.

### Fixed

- **`build_report: true` writes `build.json`** (#421). In `.ssg.yaml` the
  boolean was taken as a file name, so the report landed in a file called
  `true` (and `false` wrote one called `false`). `true`, `yes` and `on` now
  mean the default `build.json`, like the bare `--build-report` flag;
  `false`, `no` and `off` mean no report. Any other value is still the file
  name.
- **A worker's public file no longer replaces a page silently** (#420). A
  worker's `public/` files are copied after everything else, and only a clash
  between two workers was caught: a page at `/core/` would have been replaced
  by the `core` worker's `/core/index.html` without a word. Now a worker file
  that lands on any file this build wrote (a page, a static file, a generated
  file) stops the build and names both, as two pages at one address do. A
  byte-identical file is not a clash, and neither is a worker's own copy left
  in the output by an earlier build.
- **No more false "imports npm package" warnings** (#419). The build read
  `from "…"` anywhere in a worker's source as an import, so a property or
  variable named `from` next to a string warned (seven times across the
  shipped templates, for example in the newsletter's mail modules). Only
  `import … from` and `export … from` statements are inspected now; a test
  scans every shipped template.
- **`comments` and `newsletter` behind Cloudflare Access refuse cross-site
  writes.** A page on another site could make a signed-in moderator's
  browser delete comments or run an import (and, in `newsletter`, the purge).
  See Changed.
- **A comment URL with a tab or a newline no longer becomes a link to another
  host** in the moderation panel. Browsers drop those characters, so
  `/\t/evil.example` read as `//evil.example`. Such URLs are refused when a
  comment is submitted or imported.
- **`newsletter-ui`'s password lockout holds under parallel guesses.** A
  burst of requests could all pass the lock before the first failure was
  written, and concurrent failures could overwrite each other's count. The
  count is now one atomic update, and the right password sent after the
  limit is refused like a wrong one until the lock ends.
- **Found and fixed in the new code before release.** The sign-in's `next`
  parameter would have redirected to another host for `/.//evil.example.com`
  (dot segments collapse to `//`); it is now checked again after
  normalisation. The independent security review of `auth` and `core` also
  found, and this release fixes: a rotated refresh token that still counted
  as a session on some routes; lockouts that a burst of parallel requests
  could pass; an `auth:admin` who could take owner rights away from
  co-owners; reset links, owner invitations and Access group mappings that
  needed no fresh second factor; a verified provider address that matched
  another invitation after lower-casing; a service token that anyone could
  lock out by its public id; and two parallel removals of an owner's last two
  factors. Each has a regression test.

### Security

- **Read the threat model and the review before you deploy `auth`.**
  `workers/auth/docs/THREAT-MODEL.md` says what `auth` protects, from whom,
  and what is out of scope (same-origin XSS among it).
  `workers/auth/docs/SECURITY-REVIEW.md` lists every attack tried, every
  finding with its severity, fix and test, and what could not be tested
  (real D1 concurrency, real identity providers). No finding is open above
  Informational.
- **Passwords are hashed with PBKDF2-SHA256 at 100 000 iterations**
  (`AUTH_PBKDF2_ITERATIONS`). That is the most Cloudflare's production
  runtime accepts, below the current OWASP guidance of 600 000, so locks per
  address and per IP, a 12-character minimum and the second factor make up
  for it. One sign-in took about 9 ms of CPU in a local measurement on a fast
  desktop, close to the Workers Free plan's 10 ms per request, so **use
  Workers Paid for production** (`workers/auth/docs/SECURITY.md` has the
  numbers and sources). The stored hash records its cost, so a higher value
  later re-hashes each account at its next sign-in.
- **The second factor is off until `AUTH_MFA_KEY` is set.** Without it an
  owner signs in with a password alone. Set the secret before inviting
  anyone, and have every owner enrol at once: an owner with no factor yet
  can enrol on a first-factor sign-in, so whoever holds that password could
  enrol first and gain the owner role.
- **Known limit, older than this release:** `comments` and `newsletter` in
  shared-password mode have no brute-force limit. Put them behind the
  `rate-limit` template, Cloudflare Access or `auth`. `core` and
  `newsletter-ui` lock an IP address out after repeated failures.
- **Service tokens follow the second-factor policy.** A role that people may
  use only after a second factor (by default any role with a sensitive
  permission or a `…:send`; see `AUTH_MFA_ROLES`) gives a machine nothing
  unless the token's `allowSensitive`, set by an owner, lists it. This holds
  even with the second factor switched off, and it is worked out at every
  token exchange, so a token whose role later gains such a permission loses
  that role's permissions at its next exchange. Give a script a narrow role
  of its own (`workers/auth/docs/SERVICE-TOKENS.md`).

## [1.9.8] - 2026-11-13

### Added

- **Your own mail server for the newsletter.** The `newsletter` template's
  confirmation mail can now go through any SMTP server, next to Resend and
  MailChannels. Port 465 uses TLS from the first byte; 587 (the default)
  upgrades with STARTTLS, and a server that does not offer it gets no password
  and no mail. Login is `AUTH PLAIN` or `AUTH LOGIN`. Port 25 is refused,
  because Cloudflare blocks it. The first transport configured wins, in the
  order Resend → MailChannels → SMTP, so a site that already has a provider
  key keeps sending through it. New settings: `NEWSLETTER_SMTP_HOST`,
  `NEWSLETTER_SMTP_PORT`, `NEWSLETTER_SMTP_USER`, `NEWSLETTER_SMTP_HELO`
  (vars) and `NEWSLETTER_SMTP_PASSWORD` (secret).
- **`newsletter-ui`: send the newsletter from your own Cloudflare account.**
  A new template, `ssg new worker newsletter-ui`: a standalone Worker on the
  `newsletter` template's D1 database, deployed with `npx wrangler deploy`.
  It is a separate Worker because Pages Functions have no cron trigger and
  no queue consumer, and a campaign needs both.
  - *A panel in the browser* under `/newsletter-admin/` (configurable), in
    English, Polish, Hindi, German and French, light and dark, WCAG 2.2 AA,
    with nothing loaded from another origin. Behind Cloudflare Access or a
    password, with a per-IP lockout after failed logins and a CSRF header on
    every change.
  - *Subscribers*: list, search, edit tags and language, unsubscribe, GDPR
    export and erasure, a CSV export that leaves suppressed addresses out,
    and an import that reads lists exported from common mailing tools as they
    are (delimiter, encoding, columns, statuses and dates are detected, and
    the preview shows what each row will become). An import never undoes an
    unsubscribe and never touches an existing row. A pending import can be
    sent the template's own confirmation mail.
  - *Campaigns*: Markdown or HTML, a segment by language and tags, a preview
    that is exactly the mail, test sends, scheduling, pause, resume, cancel,
    and a draft made from a post on the site's feed.
  - *Sending*: a cron trigger and a queue send the list in batches at a rate
    you set, through the same three transports. Each reader gets a campaign
    at most once. If a consumer dies mid-send, that one message is shown as
    *uncertain* for you to re-send or dismiss; it is never repeated by
    itself. A batch where most addresses bounce pauses the campaign instead
    of suppressing the list.
  - *Bounces and complaints* come from the SMTP reply, from signed Resend
    and MailChannels webhooks, or from a CSV. They fill a suppression list
    that every send obeys.
  - *Statistics* are counts per campaign, plus optional click counts per
    link. There is no open pixel and nothing that points at a person.
  - The whole API is described in OpenAPI 3.1 (`openapi.yaml`); a test keeps
    it in step with the routes.

  New settings, all optional except where the README says otherwise:
  `NEWSLETTER_UI_BASE`, `NEWSLETTER_SITE_URL`,
  `NEWSLETTER_AUTH_MAX_FAILURES`, `NEWSLETTER_AUTH_WINDOW_MINUTES`,
  `NEWSLETTER_SEND_RATE`, `NEWSLETTER_SEND_BATCH`,
  `NEWSLETTER_SEND_STALE_MINUTES`, `NEWSLETTER_SEND_MAX_ATTEMPTS`,
  `NEWSLETTER_BOUNCE_BREAKER_MIN`, `NEWSLETTER_BOUNCE_BREAKER_PERCENT`,
  `NEWSLETTER_DEAD_LETTER_QUEUE`, `NEWSLETTER_SOFT_BOUNCE_LIMIT`,
  `NEWSLETTER_TRACK_CLICKS`, `NEWSLETTER_UNSUBSCRIBE_WINDOW_DAYS`,
  `NEWSLETTER_FEED_URL`, `NEWSLETTER_CONFIRM_BATCH`,
  `NEWSLETTER_IMPORT_MAX_ROWS` (vars);
  `NEWSLETTER_RESEND_WEBHOOK_SECRET` and
  `NEWSLETTER_MAILCHANNELS_WEBHOOK_KEY` (secrets); the bindings
  `NEWSLETTER_QUEUE`, `RATE_LIMITER` and `ASSETS`. It reads the
  `newsletter` template's existing names for everything they share:
  `NEWSLETTER_DB`, `NEWSLETTER_ADMIN_PASSWORD`, `NEWSLETTER_ACCESS_TEAM`,
  `NEWSLETTER_ACCESS_AUD`, `NEWSLETTER_HASH_SALT`, `NEWSLETTER_MAIL_FROM`,
  `NEWSLETTER_MAIL_FROM_NAME`, the provider keys and the SMTP settings.
- **Worker tests in `make test-workers` and in CI.** The target now runs the
  `newsletter` and `newsletter-ui` suites too. A new `Workers` workflow runs
  it on pull requests that change `workers/`, in one job; main and tag runs
  do not repeat it.

### Changed

- **`newsletter`: an SMTP host next to a sender now means double opt-in.**
  Before, `NEWSLETTER_SMTP_HOST` did not exist, so a site with
  `NEWSLETTER_MAIL_FROM` and an SMTP host but no provider key confirmed
  sign-ups at once. Now they stay `pending` until the confirmation link sent
  through that server is followed.
- **`newsletter`: mail settings that can never send are refused.** With
  `NEWSLETTER_MAIL_FROM` set and SMTP chosen on port 25, a port that is not a
  number, a user without a password or an invalid EHLO name, the sign-up
  answers `not_configured` (503) and logs why. It does not fall back to
  single opt-in, which would confirm addresses without proof of consent.
- **The build refuses a standalone Worker under `worker:` / `workers:`.** A
  directory with its own `wrangler.toml`, no `functions/` and no
  `pages_build_output_dir` (as `newsletter-ui` is) stops the build with a
  message saying to deploy it with `npx wrangler deploy`. Copied into the
  site's `functions/`, its sources and tests would have become public routes.
- **`ssg new worker` prints deploy steps for such a template** instead of a
  `worker:` block; for the ten Pages Functions templates it prints exactly
  what it did before.
- **Existing `newsletter` installs need no migration.** The `subscribers`
  table is unchanged, and nothing in this release alters, indexes or drops it.
  A new backward-compatibility suite runs every endpoint scenario (sign-up as
  JSON and as a form with each error, single and double opt-in, sign-up again
  when confirmed, pending or unsubscribed, confirm, unsubscribe including
  RFC 8058 one-click, admin counts, the CSV for each status, purge). It
  checks the answers against those recorded from 1.9.7: status, headers,
  JSON, the HTML pages byte for byte, the CSV header row and cells, and the
  rows left behind. Only the two changes above differ. A site with only a
  Resend key or only a MailChannels key sends a byte-identical provider
  request. `newsletter-ui` is run against the table exactly as 1.9.7 created
  it: every route, the cron, a whole campaign, an import, a webhook and an
  erasure leave its definition untouched. The ten earlier worker templates
  scaffold byte for byte as before. Two log lines name the provider now
  (`resend returned 500` where they said `provider returned 500`).
## [1.9.7] - 2026-11-11

### Fixed

- **Slide labels and card kickers are readable with a dark brand colour**
  (#411). In the presentation, the label above a photo's caption and the
  title card's kicker used the raw accent over the dark caption gradient.
  With `theme.accent: "#00695c"` that came to about 2:1. They now use
  `--story-accent-on-dark`: the accent mixed 35% with white, about 8:1 there.
  `theme.accent_on_dark` sets it outright, as `accent_text` does for text on
  the paper.
- **The end of an article clears story mode's buttons** (#413). The floating
  controls and the time left covered the page's footer and the "Built with
  ssg" notice. A page with story mode now has room under its body: 5rem, and
  7.5rem on a phone, where the buttons can wrap to two rows.
- **The GitHub Action and the docs site build through an Ubuntu mirror
  outage.** On 2026-11-11, `azure.archive.ubuntu.com` stopped resolving on
  GitHub's runners for over an hour, and every job that installed `cwebp`
  with apt failed. `scripts/install-cwebp.sh` now tries apt first and then
  falls back to Google's libwebp 1.6.0 release, pinned by SHA-256. AVIF has no
  fallback: ssg skips the format with a warning.
- **A theme still reading `schema` or `alias_stubs` from `.Extra` gets a
  warning** (#416). 1.8.85 (#378) took both keys out of `.Extra`, and its
  entry did not say this breaks such a theme: the lookup comes back empty, the
  template's fallback renders, and the build passes. In the reported case an
  in-page video player became a plain link on 86 posts for two weeks. The
  build now names the file and line of every such lookup and the field to
  read instead (`.Post.Schema`, `.Page.AliasStubs`). The 1.8.85 entry and
  UPGRADING now mark it as breaking for themes. A record field of another
  parsed name (`title`, `date`) in `.Extra` is legitimate and not reported.
- **RPM packages build with rpm 4.20.** The release runner's rpm now builds
  in `BUILD/<name>-<version>-build`, so the binary copied to `BUILD/` was not
  found and the tag's release stopped. The binary now goes through `SOURCES`.
  The RPM header also said `License: MIT`; it is `BUSL-1.1`, as for every
  release since 1.9.0.
- **`ssg profile` reports one memory reading per build.** Peak RSS and GC
  cycles were read again on every report, so the text summary and
  `ssg-profile.json` of one build could disagree, and two writes of one
  report differed whenever a GC ran in between. `Finish` now takes the reading
  once, at the end of the build, as it does the total time.

### Security

- **Go 1.27.4** (GO-2026-6859). Go 1.27.3's `net/http` could crash an HTTP/1
  server through a `MaxBytesReader` header race. govulncheck finds it
  reachable from `ssg --http`, `ssg mcp --listen` and every outbound request.
  ssg is now built with Go 1.27.4, and the `go` directive asks for it, so
  building from source needs Go 1.27.4 (see UPGRADING). The Docker images use
  `golang:1.27.4-alpine`.

### Dependencies

- `docker/login-action` 4.7.0 → 4.8.0 in the Docker workflow (#414).
- `softprops/action-gh-release` 3.0.3 → 3.0.4 in CI (#415).

## [1.9.6] - 2026-11-10

### Added

- **Music volume in story mode.** The settings panel (the gear button) has a
  *Music volume* slider. The reader's level is kept in their browser and wins
  over the configured one. `story.music_volume` sets the default level for
  tracks without their own `volume` (0.4 when neither is set). While the
  narrator speaks, the music still drops to `narrator.duck` of the current
  level, and moving the slider mid-sentence keeps it lowered. New label:
  `labels.music`.
- **`story.figures: all`: any photo in the article becomes a slide** (#407).
  This covers a photo inside a paragraph of text and a bare `<img>`, as
  Markdown and WordPress content has them. Its caption is the `<em>` right
  after it, or its alt text. `figures: true` (the default) still takes only
  `<figure>`s and paragraphs holding nothing but a photo. The docs now say
  that the Presentation button needs at least one slide.
- **An assistant can turn on the features added since 1.8.16** (#410).
  `designer_config_set` (MCP) now also accepts:
  - switches: `story`, `listen`, `print`, `cook_mode`, `heading_anchors`,
    `og_cards`, `breadcrumbs`;
  - publishing for agents: `markdown_publish`, `site_graph`, `webmcp`,
    `search_index`, `outputs`;
  - `image_formats`, `clean_special_chars`, `autolink_list_items`,
    `strip_md_link_text`;
  - the share identity, key by key: `marketing.og_site_name`, `og_image`,
    `twitter_site`, `theme_color`, `logo`, `favicon`, `apple_touch_icon`.

  A switch writes `<key>.enabled`, so the feature's other settings stay as the
  author wrote them; a key already written as `listen: true` stays a scalar.
  Lists are given comma-separated (`"webp,avif"`). A list never replaces a
  mapping (`outputs:` per content type): that write is refused.
  `marketing.verification` (search-console tokens) stays refused. `webp`
  stays on the list.

### Fixed

- **The title card's photo loads on staging** (#408). `og:image` is absolute
  on the production domain. On any other host (a staging copy,
  `ssg --http`, before a DNS move), the presentation now loads the same path
  from the host the page is on. A card photo that still fails falls back to
  the first slide. `byline: auto` takes the `<time>` inside the meta line
  when there is one, instead of the whole line with its links.
- **The settings panel opens above the presentation's photo and sponsor
  strip.** Opened from the presentation's bar, the voice, speed and subtitles
  panel was cut off under both.

### Changed

- Dependencies: quic-go 0.65.0, golang.org/x/image 0.48.0, x/text 0.44.0,
  x/sync 0.25.0, x/sys 0.50.0.

## [1.9.5] - 2026-11-09

### Added

- **`web_stories.background_audio`: a soundtrack for Web Stories** (#403).
  - It is a site path (a file in `static/`) or a URL, rendered as
    `amp-story background-audio`. Viewers hear it after tapping the speaker.
  - A post's `story_audio:` front matter overrides it, and
    `story_audio: false` makes that post's story silent. A post's own story
    mode `audio` track for the day comes before it.
  - `StoryContext` gains `.BackgroundAudio` for themes with their own
    `story.html`.

### Fixed

- **`web_stories.publisher_logo` accepts a path from the project root**
  (#402): `assets/logo.png` now works as well as `logo.png`. When the logo is
  not found, the warning lists the directories it looked in. It used to say the
  file was "not an image of this site", which sent you looking for a
  file-format problem. The docs now say how the path is resolved.

Story mode (#405, found while switching it on for a live site):

- **The buttons fit on a phone.** The labelled controls were 504px wide at
  390px and ran off the left edge. Below 700px they now show only their icons,
  keep their names for screen readers, and wrap inside the gutters.
- **Accent-coloured text meets WCAG contrast.** The widget's big number used
  the brand accent on the paper, which is 2.5:1 for a typical orange. It now
  uses `--story-accent-text`, which defaults to the accent mixed half with
  black. `theme.accent_text` sets it outright, and `theme` keys in snake_case
  now reach their custom property.
- **Widget text uses the widget's colours.** A site's own `p`/`h3` colours
  (light grey for a dark page) no longer apply on the widget's light paper.
- **A narrator without a voice no longer jumps to the end.** In a browser
  with no working speech voice, each utterance ended at once and the
  presentation raced to its closing card. The narrator now gives up when its
  first utterance fails or does not start within 4 s: it stops, hands the pace
  back to the slideshow timer, and stops starting with the presentation.
- **Landmarks and names.** Everything story mode adds sits in one named region.
  The photo stage has a name before its first photograph. Widgets are notes,
  not unnamed `<aside>` landmarks.
- **`check_links` accepts `.webp` and `.avif` references** that the post-build
  image pass will write from a `.jpg` or `.png` already in the output, as a
  Web Story's logo and promotion images from `story:` settings do. The check
  runs before that pass, so it reported them as broken.

## [1.9.4] - 2026-11-09

### Added

- **Story mode** (`story:`, [docs/STORY.md](docs/STORY.md)). Articles become
  a reading companion and a fullscreen presentation. Everything runs in the
  page's own scripts, written once to `/assets/ssg-story/`.
  - **Reading:** a reading bar with the time left, a photo stage that follows
    the paragraph being read, and widgets anchored to passages (tips, numbers,
    quotes, a recipe card with ticks and a step counter).
  - **Presentation:** fullscreen slides with title and closing cards, a header
    and a footer for promotions or an ad, autoplay, transitions, and gestures
    like phone stories.
  - **Narrator:** the browser's voice, with the paragraph highlighted,
    subtitles, and the reader's choice of voice and speed.
  - **Music:** chosen by date window (`MM-DD`, full dates for moving feasts, a
    playlist in random order), quieter while the narrator speaks.
  - **Sharing:** the Web Share API with a menu fallback, `#story=N` deep links,
    `ssg-story` events, `dataLayer` analytics and Media Session.
  - **Settings layers:** a page's settings are the site's, then every
    `story.rules` entry that matches it (by category, tags, section or text),
    then `<name>.story.yaml` beside the post, then its `story:` front matter.
    `slides`, `widgets`, `figure_skip` and `hide` add up across layers.
    `story: false` keeps a post out. Keys may be `snake_case` or `camelCase`.
- **Pronunciation rules for the narrator.** Built-in sets for Polish and
  British English: units, spoons and cups, °C, ranges, fractions and
  abbreviations. Sites and posts add rules in `narrator.pronounce` or turn one
  off with `null`.
  - The syntax covers plural forms in CLDR order (`gram|gramy|gramów|grama`)
    and numbers in words in the noun's gender (`{num:jedna|dwie}`: "1 łyżeczka"
    is read "jedna łyżeczka", "2 min" is read "dwie minuty").
  - The page and the subtitles keep the written text. Abbreviations the rules
    know no longer end a sentence.
  - The browser's engine and the Go engine run the same tests: `make
    test-story` and `go test`.
- **Narrated Web Stories:** `web_stories.narration: true` records each page's
  text (title, captions, link) through `tts:`, with the same pronunciation
  rules. Each page moves on when its recording ends (`auto-advance-after`).
  Recordings are cached by text and voice, and a failed page keeps AMP's
  default timing.
- **Web Stories take what AMP allows from the post's `story:` settings:** the
  header's logo on every page, widgets flying in over the photographs, the
  footer's promotions rotating by CSS plus a page listing them, today's music,
  and the recipe's `recipeIngredient` as an "Ingredients" panel (never the
  method). A post without `story:` gets none of this. New i18n keys:
  `web_stories.ingredients` and `web_stories.recommended`.
- `tts.Duration`: the playing time of an MP3, counted from its frame headers.
- `make test-story` runs the story scripts' tests (Node).

### Changed

- **Web Stories support landscape** (`supports-landscape`). On a desktop screen
  a story fills the window instead of a phone-shaped column. This changes the
  output of every story.

## [1.9.3] - 2026-11-09

### Fixed

- **WebP rewriting reaches lazy-load attributes** (#400). With `webp: true`,
  `data-src`, `data-srcset` and `data-bg` follow their image to `.webp` like
  `src` and `srcset` do, so images a script promotes later (a carousel slide,
  a lightbox, a lazy loader) no longer stay on the `.jpg`, and templates no
  longer need to hard-code `.webp` names. As with every other reference, a
  value moves only when its `.webp` was actually written; other prefixed
  attributes (`data-original`, `x-src`) stay untouched. This changes output for
  sites using those attributes.
- **The cookie-consent dialog no longer scrolls the page when it opens**
  (#399). Focus moves to its first button with `preventScroll`. Before the
  stylesheet applies, the dialog sits at the end of `<body>`, and a plain
  `focus()` scrolled a first visit to the bottom of the page.
- **A tag publishes its release again.** v1.9.2 built its binaries but skipped
  the DEB and RPM packages, the GitHub release and the Homebrew tap: those jobs
  relied on the implicit `success()`, which counts the checks skipped by the
  1.9.2 *Already tested* gate as not successful. They now check the result of
  the job they need directly. v1.9.2 shipped as Docker and Snap only; 1.9.3 is
  the first release with the tested-once pipeline end to end.

## [1.9.2] - 2026-11-08

### Fixed

- **A hook whose program is missing stops the build before it renders**
  (#397). Every `pre_build` and `post_build` hook's program is looked up first.
  A `post_build` hook that called a missing program used to fail only after
  every page had rendered. In the snap, the error now says why: strict
  confinement hides programs installed on the host (`node`, `python`), whatever
  `PATH` says, and names the install methods that can run them. `post_page`
  hooks keep their non-fatal behaviour and carry the same explanation when they
  fail. The snap detection the migrate engine search and the upgrade hint
  already did is now one package, `internal/snapenv`, used by all three.

### Changed

- **CI tests a release once, not three times.** A release used to run Test,
  Lint and the TTS server checks on the pull request, again on the merge commit
  pushed to `main`, and a third time on the tag at that commit. A new
  `already-tested` step (`.github/actions/already-tested`) checks whether the
  pushed merge commit's PR head passed those checks on the same code — `main`
  may differ only in files CI ignores (docs, blog, `*.md`). When it did, the
  `main` and tag runs skip them, and a tag goes straight to building the
  release. The GitHub Action tests (`test-action.yml`) skip the same way. The
  Security Scan still runs on `main`, whose SARIF upload refreshes the default
  branch's code-scanning alerts. Only check runs created by GitHub Actions
  count, and a failed lookup runs the checks.

## [1.9.1] - 2026-11-08

### Added

- **The license is named next to the version.** `ssg --version` prints a
  second line, `License: Business Source License 1.1 (BUSL-1.1)`. The first
  line is unchanged, so scripts that read it still work. The new
  `ssg --license` prints the terms in a few lines and points at `LICENSE` and
  `docs/LICENSING.md`. The help text, the hint a bare `ssg` prints, and the
  first line of a build log (`🧱 ssg 1.9.1 · BUSL-1.1`) name it too. Someone
  who installed `latest` sees the change from BSD without reading the
  repository.

### Fixed

- **`{{.OGCard}}` is set in page templates** (#395). The card was drawn and
  stored on the page, but the flat map a page template receives copied
  `FeaturedImage` and not `OGCard`. A theme that writes its own `og:image` got
  an empty value on pages and fell back to the site-wide image, so the drawn
  cards were never referenced. Posts and `.Page.OGCard` were not affected.
  `.ExternalSource`, documented in the same table, was missing from the map
  too and is set now.

### Changed

- **Dependencies:** `go-jose/v4` 4.1.9, `pgx/v5` 5.12.0, `goldmark` 1.8.7,
  `modernc.org/sqlite` 1.62.0 (`modernc.org/libc` 1.80.1), and the `golang:1.27.3-alpine`
  builder image at its new digest. Replaces Dependabot PRs #387–#391.

## [1.9.0] - 2026-11-08

### Changed

- **License: Business Source License 1.1** replaces BSD-3-Clause from this
  version on. Production use stays free of charge. A non-commercial site has no
  further condition; a commercial site — a business, a shop, paid advertising,
  a site built for a client — keeps the "Built with ssg" notice, unless a
  commercial license says otherwise. Offering ssg itself — as a hosted service,
  inside a paid product, as a white-labelled copy — needs a commercial license;
  building sites for clients does not, and redistributing ssg under the license
  stays free. Your content and the sites you generate are yours. Each version becomes
  BSD-3-Clause again four years after its release (1.9.0 on 2030-10-31). There
  is no price list; the launch grant is free for everyone, and a later change
  can apply to later versions only. Versions up to 1.8.85 remain BSD-3-Clause.
  The reasons, the FAQ and how to arrange a commercial license are in
  [docs/LICENSING.md](docs/LICENSING.md). The SPDX identifier (`BUSL-1.1`) is
  updated in the Docker image labels, the snap, the RPM spec, the Homebrew
  formula and the FreeBSD/OpenBSD port Makefiles; the GitHub Action and
  `install.sh` print one line about the license after installing.
- **`mem_limit` is now an alias of `resources.memory`** and applies to every
  command, not only the server; an invalid size stops the command (it was a
  warning). `--mem-limit` writes `resources.memory`, so the flag beats the file.
  Default worker pools follow `GOMAXPROCS` instead of the raw CPU count, which
  is the same number unless a CPU limit is in effect.

### Added

- **`attribution`** (default `true`) writes `<meta name="generator" content="ssg">` into every page's head and `Built with <a href="https://ssg.tradik.com/">ssg</a>`
  before `</body>`, unless the theme has a notice of its own (an element with
  `data-ssg-attribution`, or any link to the project page). AMP pages and web
  stories are exempt, redirect stubs get the meta tag only. `attribution: false`
  removes both; a non-commercial site may, a commercial one under a commercial
  license only. The bundled
  `apidoc` and `ssgtheme` mark their existing footer credit, so they render as
  before; every other theme gains the notice at the end of `<body>`, styled
  through `.ssg-attribution`. The golden corpora are re-baselined for it.
- **`mddb.trusted`** (`--mddb-trusted`, default `false`). An MDDB build now
  runs rendered content through the HTML sanitizer unless the server is marked
  trusted, so a compromised or shared MDDB server cannot plant `<script>` in the
  generated pages (SEC-003). `sanitize_html: true` still forces the sanitizer.
  **Output changes** for an MDDB site that relied on raw HTML: set
  `mddb.trusted: true` to keep it.
- **Pinned and verified online themes** (SEC-005). `online_theme` accepts
  `repo@ref` for GitHub and GitLab, fetching that tag, branch or commit instead
  of the moving main branch. `online_theme_sha256` (`--online-theme-sha256`,
  action input `online-theme-sha256`) is the archive's expected SHA-256: a
  mismatch stops the build before anything is extracted. Without it the build
  warns and prints the sum it saw.
- **`og_cards`**: a social preview card for every page without a
  `featured_image`. Each card shows the title, the category and the site's name,
  1200×630 PNG (or JPEG), drawn at build time in pure Go with no browser and no
  service. Off by default, and the site states the look: `text_color` and
  `background` (or `background_image`) are required, otherwise the build stops
  naming the missing key. Optional: accent colour, font, overlay, logo, format.
  The build warns when contrast is under WCAG AA. Cards
  are cached in `.ssg-cache/ogcards/`, and the file name carries the card's key,
  so a changed title is a new URL that the platforms fetch again. With `seo:
  true` the card becomes `og:image`, `twitter:image` and the JSON-LD `image`,
  with `og:image:width`/`height`. Themes read it as `.Page.OGCard`, and
  `ssgtheme` uses it. The `webp`/`avif` passes skip the card directory (new
  `SkipDirs` option), because previews must stay PNG/JPEG. See
  [docs/CONFIGURATION.md](docs/CONFIGURATION.md#a-card-for-every-page-og_cards).
- **The GitHub Action verifies the ssg binary** against the release's
  `checksums.sha256` before extracting it, as `install.sh` already did; a
  mismatch or a missing entry fails the step (SEC-005).
- **`sitemaps:` and `feeds:` select by external source and by URL prefix**
  (#386). `source:` also names an `external_sources` entry: a `mode: content`
  page now records the source it was built from (`Page.ExternalSource`), so a
  site generated from records can give each source its own sitemap. `prefix:`
  (a path or a list) matches the URL path after `base_path` and any language
  prefix, whole segments only, so `/net/` does not claim `/netbsd/x/`; it works
  for every kind of URL. A `source:` that is neither a content folder nor an
  external source now fails the build instead of writing nothing. See
  [docs/CONFIGURATION.md](docs/CONFIGURATION.md#splitting-the-sitemap-sitemaps-sitemap_max_urls).
- **`resources:` — a CPU and memory ceiling for every command** (#384):
  build, `--watch`, `--http`, `ssg mcp`, `ssg daemon`, `ssg migrate`.
  `cpu` (`--cpu-limit`) caps `GOMAXPROCS` and every worker pool, `build_workers`
  included, so the external encoders stay inside it; `memory` (`--mem-limit`) is
  a soft limit for the whole process; `gc_percent` (`--gc-percent`) sets the
  collector's headroom. Without a configured memory ssg fits 90% of a cgroup v2
  `memory.max`; `memory: none` opts out. The effective limits are printed once
  at startup (on stderr for `ssg mcp`). `--profile` now reports peak RSS and
  GC cycles (`memory` in `build-profile.json`). New package
  `internal/resources`. See
  [docs/CONFIGURATION.md](docs/CONFIGURATION.md#running-on-a-small-machine-resources).

### Fixed

- **`webp_keep_original` keeps share cards on the original** (#385). Since
  1.8.77 the site's own absolute URLs are rewritten to `.webp`, which also caught
  a theme's hard-coded `og:image`/`twitter:image` `.png` even though the PNG is
  still published. With `webp_keep_original: true` those two metas are no
  longer rewritten — some link-preview consumers (LinkedIn's Post Inspector
  among them) do not render WebP. Page images, srcsets and JSON-LD still move to
  WebP; replace mode (the default) is unchanged.
- **Platform icons stay PNG under `webp: true`** (#392). The WebP pass
  rewrote `<link rel="apple-touch-icon">` to the `.webp` sibling. In replace
  mode it also deleted the PNG. iOS and iPadOS take only a PNG touch icon,
  so the home-screen icon broke. Icons are now neither converted nor
  re-pointed. That covers what pages link as `icon`, `shortcut icon`,
  `apple-touch-icon(-precomposed)` or `mask-icon`, and the `icons` listed in a
  web app manifest (linked, or `manifest.webmanifest` / `site.webmanifest` /
  `manifest.json` at the root). The same PNG used as an `<img>` stays PNG
  too. A `.webp` left by an earlier build no longer attracts the link.
- **`markdown_publish` leaves out the pages the site keeps out of search**
  (#393). A `robots: noindex` page, a `sitemap: no` page, a redirect and the 404
  page get no Markdown copy, no `text/markdown` alternate and no `llms.txt`
  line. That is the sitemap's own rule. A page whose own `outputs:` lists
  `markdown` still gets its copy, but `llms.txt` does not list it while it says
  `noindex`.
- **A `noindex` page no longer takes over the home page silently** (#394). A
  page at `/` replaces the theme's home page since #129. A WordPress export
  often keeps the old static front page as `link: "https://example.com/"` with
  `robots: noindex`, so an upgraded site shipped a noindexed home page with no
  warning. The build now stops and names the file: remove its `link:` to keep
  the theme's home page, or remove the `noindex` to make it the front page. A
  root redirect and the old `sitemap: "no"` workaround still pass. The
  front-page line now reads `🏠 Front page: home.md — replaces the theme's home
  page`.

### Security

- **`golang.org/x/crypto` v0.58.1-0.20261009181718-2f1f834330b2** — drops the
  unmaintained `openpgp` package (GO-2026-5932). ssg never imported it;
  govulncheck now reports no findings at module level either.

## [1.8.85] - 2026-10-30

Fixes from the documentation audit of 1.8.84: the docs were checked against
the code, and these are the places where the code was wrong.

### Fixed

- **`ssg cache clean --dry` no longer deletes** (#373). `--dry` was parsed and
  then ignored, so asking what `clean` would remove removed it — paid TTS and AI
  results included. It now reports `would remove N entries` and leaves the
  cache alone, like `cache gc --dry`.
- **CLI flags** (#374). `ssg mcp` takes `--listen`, `--token`, `--allow-origin`
  and `--role` as `--flag value` as well as `--flag=value`, like every other
  value flag. A bare `--check-markup` is accepted (it means `warn`, the
  default) instead of being reported as unknown. `--seo-off` is described as
  what it is — it turns off a config's `seo: true` — and a hint for
  `ssg migrate --no-custom-types`, a flag ssg accepts, is gone.
- **Image helpers use the site's `webp_quality` / `avif_quality`** (#375).
  `resize`, `srcset` and `picture` output used the image package's own
  defaults (WebP 82, AVIF 80) instead of the configured qualities and the
  pipeline's 60/45. The configured quality is now part of the cache key, so
  changing it regenerates the helper variants that set no quality of their own
  (they are re-encoded once). Cached AVIF variants are checked from their
  header instead of with a decoder Go does not have, so `avifenc` no longer
  runs on every build. A static GIF with `format: auto` is published as PNG
  instead of failing, and the `<picture>` fallback `<img>` carries its own
  `srcset` (`.FallbackSrcSet`).
- **External sources: `${NAME}` secrets, SQL rows as pages, full format list**
  (#376). `dsn` and the `auth` secret fields resolve `"${NAME}"` like `"$NAME"`;
  a malformed reference such as `"${NAME"` is refused with a message naming
  both spellings instead of looking up the wrong variable. A SQL source with
  `mode: content` now produces one page per row (it produced one broken
  record), and `transform.select` works on SQL sources and picks the query
  whose rows become pages — required when there are several queries. The
  "unsupported format" error lists every format, `changelog` and `feed`
  included.
- **A custom taxonomy index renders on themes without `taxonomy.html`** (#377).
  The index fell back to `archive.html` → `category.html` with a context that
  had no `.Category`, `.Posts`, `.Kind`, `.Name` or `.Pager`, so a site on
  `simple` (or `krowy`, or `apidoc`) that added `taxonomies: {technology: {}}`
  failed with "can't evaluate field Category". The index now carries those
  fields too (the taxonomy as `.Category`, an empty `.Posts`, a one-page
  `.Pager`), and `simple` ships `taxonomy.html` and `taxonomy-term.html`, the
  latter with the term's own canonical instead of `/category/<slug>/`.
- **Front matter the parser reads stays out of `.Extra`** (#378). **Breaking
  for themes:** `index .Page.Extra "schema"` (or `.Post.Extra`) is now empty,
  without an error; read `.Page.Schema` / `.Post.Schema` and
  `.Page.AliasStubs` instead (noted in 1.9.7, #416). `schema` and
  `alias_stubs` were parsed and also copied into `Extra`, so they reached the
  template root a second time. The list of known keys is now built from the
  front-matter struct itself, so a new field cannot leak again. `--watch` also
  watches `resume.file`, which can live outside every watched directory.
- **The contact-form worker sends mail again** (#379). It called MailChannels
  without an API key, which MailChannels no longer accepts from Workers, and
  its Resend branch was commented out. Like the newsletter worker it now takes
  `CONTACT_RESEND_API_KEY` or `CONTACT_MAILCHANNELS_API_KEY` (sent as
  `X-Api-Key`) and answers a clear 503 when neither — or `CONTACT_TO` /
  `CONTACT_FROM` — is set, before spending the visitor's Turnstile token. The
  old `RESEND_API_KEY` still works as a Resend fallback, read last. Its tests
  run with `make test-workers`.
- **The GitHub Action resolves `version: latest` without the API** (#382). It
  asked the REST API, which rate-limits unauthenticated calls from shared
  runner IPs; the answer then had no `tag_name`, and `pipefail` ended the step
  before its error message, so the job failed in milliseconds with no cause.
  The action now follows the `releases/latest` redirect and, if that fails,
  says so and suggests pinning `version`.
- **CI** (#380). The coverage gate is 97%, for the module and per package — the
  floor every package has met since 1.8.82 — instead of 96%. The release notes
  name the snap correctly: `snap install static-site-generator`.

## [1.8.84] - 2026-10-30

### Added

- **Google Merchant Center product feed** (#196). `feeds:` takes
  `format: google-merchant` and writes the selected pages' products as RSS 2.0
  in the `g:` namespace, which Google fetches on its own schedule. Rows come
  from the merged JSON-LD each page already gets, so a page with valid
  `Product` + `Offer` data needs no extra authoring. `id` is the `sku`, then
  `merchant.id` in front matter, then the URL (with a warning, because a
  changed slug is a new product to Google). Schema.org availability and
  condition are mapped to Google's values; a `ProductGroup` gives one row per
  variant with a shared `item_group_id`. A page's `merchant:` front matter and
  the feed's `merchant:` defaults fill what the JSON-LD does not say. Products
  Google would reject are left out with a warning, and the feed is not
  advertised to feed readers.

### Fixed

- **Taxonomy pages announce their formats** (#370). Since 1.8.83 a taxonomy
  writes its `outputs_custom` formats beside its pages, but only content pages
  carried the `<link rel="alternate">` for them, so a client that discovers the
  API from the page could not find `/license/index.json`. The taxonomy index
  and page 1 of each term — where the file is written — now announce every
  format that has a MIME type and was actually written, the way content pages
  do. A format the theme already links is not announced twice, and the link
  follows `base_path`. The formats are now written before the page, so a
  template error in a format no longer leaves a link to a missing file.
- **One `og:image` per page** (#371). `marketing.og_image` is the fallback for
  pages with no image of their own, but the marketing block could not see the
  `og:image` the SEO block had just written from the page's `featured_image`,
  so such a page carried two. It now gets only its own; a page without an image
  still gets the site's. The palette's `theme-color` follows the same rule.

## [1.8.83] - 2026-10-30

### Added

- **Custom output formats beside taxonomy pages** (#367). A custom taxonomy
  takes `outputs:` — or `outputs_index:` / `outputs_term:` for one of the two
  views — and every listed `outputs_custom` format is written beside the
  taxonomy index (`/license/index.json`) and each term archive
  (`/license/mit/index.json`). The template gets the view's data as a map:
  `.Taxonomy` and `.Terms` on the index, `.Taxonomy`, `.Term` and `.Posts` on a
  term, plus `.Site`, `.Domain`, `.Vars` and the theme's helpers, so one
  template can serve both with `{{if .Term}}`. A paginated term writes the
  format once, beside page 1, with every post of the term. Built-in formats and
  unknown names are skipped with a warning. The default stays HTML only.
- **Web Push notifications about new posts** (#368). A new worker template,
  `ssg new worker web-push`: subscriptions in D1, and `POST /api/push/notify`,
  gated by a key and called from CI after a deploy, reads the feed (Atom, RSS
  or JSON Feed) and sends one notification per new post. The first call only
  records the newest post, so turning it on does not announce the archive.
  Encryption (RFC 8291) and VAPID (RFC 8292) use WebCrypto only, subscriptions
  a push service reports gone are removed, and only known push services are
  accepted as endpoints. `web_push: true` in the site config writes
  `manifest.webmanifest` (iOS needs it) and puts the manifest link and the
  subscribe script in every page's head; the theme adds only the button.
  `make test-workers` runs the worker's tests.

### Changed

- `heading_anchors` and `web_push` share one decoder for the "switch or
  mapping" form of a setting. Behaviour is unchanged.

### Dependencies

- `docker/login-action` 4.6.0 → 4.7.0 in the Docker workflow (#366).

## [1.8.82] - 2026-10-28

### Added

- **`heading_anchors`: a self-link on each heading** (#364). With
  `heading_anchors: true`, every `h1`–`h3` that has an id gets
  `<a class="heading-anchor" href="#id" aria-label="Link to the section …">#</a>`,
  written at build time, so it works without JavaScript, crawlers see it, and
  every theme gets it. A mapping sets `levels`, `symbol`, `class` and `label`.
  The links go into the page body only; the table of contents, search index,
  feeds and read-aloud audio never see the symbol. TEMPLATES.md now also
  explains how a theme script should look up an id that starts with a digit.

### Security

- **`golang.org/x/net` v0.61.0 → v0.62.0** for GO-2026-6860, quadratic time
  when the HTML parser coalesces text nodes. ssg calls `html.Parse` on every
  page it writes (the output checks), so a page with crafted content could
  slow the build to a crawl. Also GO-2026-6866 in the same package, which ssg
  does not call. Upgrade.

### Fixed

- **MCP OAuth key discovery names the real problem.** When the issuer's RFC
  8414 metadata named a different issuer, the error reported the 404 from the
  OpenID Connect address tried next. It now reports the mismatch.

### Tests

- Every package is back at or above 97% statement coverage (the generated
  protobuf code aside). New tests cover failure paths: unreadable deploy
  output, a network that is down, archive entries that do not open or inflate,
  unreadable component files, external-source config refusals and a truncated
  image source.

### Dependencies

- `google.golang.org/grpc` v1.84.0 → v1.85.0, `modernc.org/sqlite` v1.60.1 →
  v1.61.0, `github.com/pkg/sftp` v1.13.11 → v1.13.12; the locked gosec tool
  module gets the same `x/net` and `grpc`.

## [1.8.81] - 2026-10-24

### Added

- **`mddb.sources`: several MDDB collections in one build, each filtered on the
  server** (#361). Each source names a `collection`, a metadata `filter` sent
  to MDDB as `filterMeta` (`{ visibility: [public] }`), a `type` (`page` or
  `post`) and a `section`. MDDB applies the filter, so private documents are
  never downloaded and cannot leak into the build directory or the search
  index. The section is the key `schema_defaults`, `language_sections`,
  `output_encoding_sections` and a declared feed's `source:` already match.
  Watch mode checks every listed collection. A config without `sources`, and
  `--mddb-collection`, read one collection as before.

- **OAuth 2.1 for `ssg mcp --listen`** (#362). With `mcp.oauth` (`issuer`,
  `resource`, `scopes`, optional `jwks_url`) the Streamable HTTP endpoint is an
  OAuth 2.1 resource server, as the MCP authorization specification describes.
  It publishes Protected Resource Metadata (RFC 9728), answers `401` with a
  `WWW-Authenticate` challenge pointing at it, and accepts access tokens only
  when they are signed with the issuer's keys (asymmetric algorithms only),
  unexpired, have an audience naming this server (RFC 8707) and carry the
  scopes. A valid token without a required scope gets `403
  insufficient_scope`. Keys are discovered through RFC 8414 or OpenID Connect
  discovery and cached. A client that only offers OAuth sign-in can now
  connect. The static `--token` keeps working beside OAuth, and no token is
  minted when OAuth is on.

### Changed

- **A `401` from the MCP endpoint carries `WWW-Authenticate: Bearer`**, as RFC
  6750 asks, with or without OAuth (#362).

### Dependencies

- `github.com/go-jose/go-jose/v4` v4.1.4 → v4.1.6, now a direct dependency for
  verifying access tokens (#362).

### Fixed

- **The unread-content warning respects `content_exclude`** (#360). A build
  warned about Markdown that `content_exclude:` leaves out on purpose and
  advised adding it back with `content_sources:`, which would publish a file
  the site chose not to. Excluded files are no longer counted: a directory
  whose Markdown is all excluded is not reported, and a partly excluded one
  shows only the files that are not.

## [1.8.80] - 2026-10-24

Numbers for readers: a template can group digits the way the page's
language does.

### Added
- **`{{ formatNumber 111381 }}`** (#358) prints `111,381`. Digits are grouped
  the way the page's language groups them, falling back to the site's
  `default_language` and then English: `111 381` in Polish (with a no-break
  space), `111.381` in German, `1,11,381` in Hindi (Indian grouping).
  `formatNumber n " "` sets the separator yourself. Ints, floats (JSON
  numbers) and numeric strings are accepted, and a whole float prints without
  a decimal part.

## [1.8.79] - 2026-10-24

A page announces only the output formats it was actually written in, and a
page can set its own sitemap change frequency and priority.

### Added
- **Sitemap hints per page** (#356). `sitemap_changefreq` and
  `sitemap_priority`, in front matter, in a source's `content_map` (a
  constant such as `"=daily"`, or a field or template) and in mddb metadata,
  set a page's `<changefreq>` and `<priority>`. A value the protocol does not
  allow is reported and the default kept. Unset, every page keeps today's
  `monthly` and its type's priority. Google ignores both, but Bing and other
  crawlers read them.

### Fixed
- **A custom output that renders nothing is no longer announced** (#355). A
  format whose template produced nothing for a page already wrote no file,
  but the page's `<head>` still linked to it as `rel="alternate"`, so a
  strict `check_links` failed the build on the missing file. Pages that
  cannot opt out through front matter, such as API pages and the post
  listing, were hit too. Each format is now rendered once, when the head is
  built: an empty result means no link and no file, and the written file is
  the same render.

### Security and dependencies
- `github.com/tdewolff/parse/v2` 2.8.20 (the JavaScript reader of `api_docs`)
  and `github.com/quic-go/quic-go` 0.64.1.
- The locked gosec CI builds (`.github/tools/gosec`) moves to
  `google.golang.org/grpc` 1.84.0. 1.83.1 had a denial of service in xDS
  servers (GHSA, high). It was a build tool's dependency, never in ssg.

## [1.8.78] - 2026-10-22

### Fixed
- 🍞 **A theme's own JSON-LD dropped the breadcrumb** (#351). Since 1.8.77
  (#349) a theme that writes `application/ld+json` gets no derived JSON-LD,
  and with ssg's main entity went the `BreadcrumbList` and the `FAQPage` from
  `faq:`, which no template could put back. Both describe where the page sits
  and what it answers, not what it is, so they are added beside the theme's
  block again unless the theme wrote one of that type.

### Added
- **`.BreadcrumbSchema`** in page and post templates: the derived trail as
  data, for `{{ toJSON .BreadcrumbSchema }}` in a theme that writes its own.

## [1.8.77] - 2026-10-22

### Fixed
- 🧾 **JSON-LD doubled beside a theme's own** (#349). With `seo: true`, a
  theme that wrote `application/ld+json` but no `og:title` got ssg's JSON-LD
  injected anyway, because the check sat only in the other branch: a port page
  shipped its theme's SoftwareApplication and ssg's BlogPosting for the same
  page. The social tags and the structured data are now decided apart, each
  added only when the theme wrote none, as documented.
- 🖼️ **A site-relative `og:image`** (#350). `marketing.og_image: /card.png`
  and a page's `featured_image` were written as given, and Facebook, LinkedIn,
  Slack, Mastodon and X fetch `og:image` without resolving it, so links posted
  as bare text. `og:image`, `twitter:image` and the JSON-LD `image` are written
  absolute against `domain`. The WebP pass now recognises the site's own
  absolute URLs, so such an image still follows its file to `.webp`.
- 📰 **Relative URLs in full-content feeds** (#347). With `full_content`,
  a feed carried each post's HTML as it is on the page, so `/images/a.svg`
  and `img/b.png` stayed relative. RSS 2.0 gives item content no base URI, so
  readers that do not guess one showed broken images and dead links; Atom
  readers resolved a document-relative path against the feed's directory, not
  the post's. Every relative `src`, `href`, `srcset`, `poster` and `url()` in
  feed content is now made absolute against the post's own address, as Hugo
  and Jekyll do. The rewriting is the one `base_path` already used, now shared.

### Added
- 🏷️ **`content_map.schema`** (#349): the structured data of every record of a
  source, the way frontmatter `schema:` works for a page written by hand. A
  record has no directory for `schema_defaults` to match.

## [1.8.76] - 2026-10-21

### Fixed
- 💥 **Two documents at one address replaced each other silently** (#346).
  Without i18n nothing compared output paths: a content page and an
  external-source record with the same `link:`, or two records, went to one
  `index.html`, one of them was lost, and link checking stayed green because
  the address existed. Every build now stops on it and names both documents,
  with a hint to give one a distinct `link:` or `slug:`. A second page at the
  site root keeps its warning-and-skip (#234), and an alias that meets a page
  is still not written; in neither is anything lost.

### Changed
- ⬆️ `actions/upload-artifact` 7.0.1 → 7.0.2 in CI (retries on HTTP 429;
  #330).
- 🏷️ **A mapped taxonomy added to the record's own field instead of
  replacing it** (#344). Since 1.8.73 a page made from a record carries the
  whole record in `.Extra`, and taxonomies also read their terms from a field
  named like the taxonomy there. A record with a raw `maintainer` and a
  normalised `maintainerTerm` mapped with `content_map.taxonomies` got both,
  and two spellings slugify erases failed the build on the collision; a record
  whose mapped field was empty on purpose still got the raw one. For a mapped
  record the mapping is again the only source of its terms, as it is for the
  title and the rest, and a taxonomy the mapping does not name takes nothing
  from the record. Templates still see every field.

## [1.8.75] - 2026-10-21

### Fixed
- 🔓 **`build.json` was private** (#342). `build_report:` wrote the report
  with mode `0600`, so a web server running as another user answered `/build.json`
  with 403 while serving every page beside it. It is `0644` now, in a directory
  made like every other output directory. The same mistake in the directory
  that component assets are copied to (`0750`) is fixed too: their CSS and JS
  answered 403 the same way.
- 🧪 A test builds a site with the features that write their own files and
  checks that every file in the output is readable, and every directory
  enterable, by other users, so the next one is caught in CI.

## [1.8.74] - 2026-10-21

Which ssg built the site, in the site; a sitemap held to Google's guidelines, hubs dated; and Go 1.27.3 for a crypto/x509 fix.

### Added
- 🏷️ **`.SSG.Version` in templates** (#338). Every view that has
  `.BuildTime` (pages, posts, the front listing, archives, taxonomy indexes)
  names the ssg that built it, for a footer or `<meta name="generator">`.
- 📊 **`build_report:` / `--build-report[=FILE]`** (#338). Once the last page
  is out, and before the `post_build` hooks, ssg writes a JSON report beside
  the pages: version, start, finish, duration, `.html` pages and files written,
  and the content by type. A bare flag writes `build.json`. Sites no longer
  time the build and count `*.html` in shell.

### Fixed
- 🗺️ **`<lastmod>` on the pages that list others** (#339). The front page,
  post listings, category, tag, series and author archives, taxonomy indexes
  and terms had none, though they are the URLs a crawler should revisit most.
  Each now takes the newest lastmod of what it lists, and templates get it as
  `.Modified` for `dateModified`.
- 🧮 **A JSON number in a `content_map` template** (#340) printed as
  `1.761638001e+09`, so a timestamp mapped through `"{{.ts}}"` was no date and
  the page silently lost its `<lastmod>`. Whole numbers print as whole
  numbers in mapping templates, and a `modified` that does not parse is now
  warned about, as `date` always was.
- 📐 **Sitemaps against Google's guidelines.** A `<loc>` is entity-escaped (a
  canonical with `&` wrote invalid XML) and percent-encoded outside ASCII; a
  file is split at 50 MB as well as at 50,000 URLs; more files than an index
  may name fails the build; an index entry no longer falls back to the build
  time when its file has no dates. Tests cover each limit and rule.
- 🕰️ **No `<lastmod>` from a file's modification time.** A document without
  `date`/`modified`, and a copied `static_sources` document git cannot date,
  took its file's modification time — which a fresh clone sets to the clone,
  so in CI every such page claimed to change on every build, the kind of
  date Google stops trusting. Like Hugo and jekyll-sitemap, the sitemap now
  uses git, then the frontmatter's `modified`, then `date`, and leaves the
  field out when nobody wrote a date. Ordering, templates and feeds keep the
  fallback.
- 🔢 **`ssg --version` after `go install`** (#337). A binary installed with
  `go install github.com/spagu/ssg/cmd/ssg@v1.8.73` said `ssg version dev`,
  because only release builds stamp the version with `-ldflags`. When nothing
  was stamped, ssg now reads the version Go recorded in the binary; a build
  of a modified checkout reports its tag with `+dirty`.

### Security
- 🔐 **Go 1.27.3.** 1.27.2's `crypto/x509` trusts compromised intermediate
  certificates (GO-2026-6809), which govulncheck finds reachable through every
  TLS connection ssg makes. Release builds, the Docker image and the
  tts-server image are built with 1.27.3; building from source needs it.

### Dependencies
- `ossf/scorecard-action` 2.4.4 → 2.5.0 (#334) and `actions/download-artifact`
  8.0.1 → 8.0.2 (#331) in CI.

## [1.8.73] - 2026-10-20

Breadcrumbs that only point at pages that exist, an error page that stays out
of the sitemap, and records from an external source that keep all their
fields.

### Fixed
- 🍞 **Breadcrumb steps without a page** (#335). The derived JSON-LD
  `BreadcrumbList` linked every URL segment, whether or not the build wrote a
  page there, and titled it from the slug: a post at `/posts/my-article/` on a
  site whose listing lives at `/blog/` got a "Posts" step pointing at a 404,
  and a Polish site got English labels with the diacritics stripped. A step
  now names a document the build writes (a page, a post listing, a taxonomy,
  type or date archive) with that document's title, or is left out and the
  positions renumbered. Under i18n the trail starts at the language's home.
- 🚫 **The error page in `sitemap.xml`** (#333). A page slugged `404` was
  listed like content; on Cloudflare Pages the URL redirects to a `200` "not
  found" page that Search Console reports as a soft 404. It is never listed
  now, whatever its `robots:`. With `seo: true` the injected head marks it
  `noindex` and gives it no `og:url`, hreflang or breadcrumb.
- 🔗 **`.CanonicalURL` on taxonomy indexes.** Every other archive has had it
  since #245; a shared `<head>` reading it on `/technology/` failed the build.

### Added
- ⚙️ **`breadcrumbs:`.** `home` names the first step, `sections` renames a
  URL segment's step or points it elsewhere (`posts: {name: "Baza wiedzy",
  url: /baza-wiedzy/}`), `breadcrumbs: false` emits none.
- 🏷️ **`.Page.IsNotFound`**, true on the error page, so a theme can mark it
  `noindex` and leave out canonical, hreflang and `og:url` without testing the
  slug.
- 🧾 **A mapped record's fields in `.Extra`.** A page made from an external
  source with `content_map` carries its whole record at the root and in
  `.Page.Extra` / `.Post.Extra`, the way custom frontmatter does, so a template
  can show the fields the mapping did not pick.

## [1.8.72] - 2026-10-12

Recipes get their category from the post's categories, and `check_schema`
can point out the recommended Recipe properties a rich result shows.

### Added
- 🍰 **`recipeCategory` from categories.** A page whose structured data is a
  `Recipe`, from `schema_defaults` or its own `schema:`, gets `recipeCategory`
  from its categories: one category as a string, several as a list. A section
  default or the page's own value still wins.
- 🥣 **Ingredients and method from the post.** A Recipe whose `schema:` has
  no `recipeIngredient` or `recipeInstructions` gets them from the post's
  "Ingredients" and "Method" sections. Section names are recognised in
  English, Polish, German, French, Spanish and Italian, in ATX or bold
  headings, with lists, numbered lists or `**Step N**` paragraphs.
  `recipe_headings` adds a site's own names.
- ❓ **`faq:` → FAQPage.** Questions and answers in front matter become an
  `FAQPage` block beside the page's structured data.
- 🗂️ **Listings, authors and the site as structured data** (with `seo:
  true`): every listing and archive is an `ItemList`; an author archive is a
  `ProfilePage` with a `Person`; the front listing names the `Organization`
  from `marketing:` (name, logo, social profiles as `sameAs`). Themes with
  their own JSON-LD get the blocks as `.StructuredData`.
- 🖨️ **Print / PDF button** (`print:`). It opens the browser's print
  dialog, which offers "Save as PDF", and adds a print stylesheet:
  - **Hidden:** the header, navigation, footer, sidebars, forms, comments,
    buttons, cookie banners and anything marked `[data-ssg-noprint]`.
  - **Printed:** the article at full width with images kept whole, the
    address after each external link, and a footer line with the page URL and
    the print date.
  - **Print recipe:** on Recipe pages this button prints only a compact card
    with the title, yield and times, ingredients and numbered steps, built
    from the page's structured data.
  The button goes into `<span data-ssg-print-slot></span>` or after the first
  `</h1>`. Off by default. See
  [docs/PRINT_AND_COOK_MODE.md](docs/PRINT_AND_COOK_MODE.md).
- 👩‍🍳 **Cook Mode** (`cook_mode: true`), on Recipe pages with ingredients
  and steps.
  - **Screens:** a full-screen dialog with an ingredient checklist, one
    large-text screen per step, then a finish screen.
  - **Moving:** Next/Back, arrow keys, swipes or taps.
  - **While cooking:** the screen stays awake (Screen Wake Lock), and progress
    is kept per page with a "Start over" button.
  - **Accessibility:** modal, focus trapped, Escape closes it, focus returns to
    the button, progress is announced in a live region.
  The recipe is embedded in the page, so the dialog makes no request.
- The bundled themes (simple, imd, krowy, ssgtheme) have print and cook slots
  beside the listen slot. Empty slots are removed, so output is unchanged with
  the features off.
- 📱 **Google Web Stories** (`web_stories:`). Each selected post with a
  featured image becomes a standalone AMP story at `/web-stories/<slug>/`.
  - **Pages:** a cover (featured image and title); up to `pages` full-bleed
    photos from the post, captioned with hooks (tags, a Recipe's "Ready in
    1 hr 25 min" or "Makes 16 servings", the excerpt, never the method); and
    a last page linking to the article.
  - **Images:** cut by ssg's own pipeline (poster 640×853, pages 720×1280,
    logo 192×192), WebP when the site publishes WebP, and cached.
  - **Hub:** `/web-stories/` lists them. Stories and the hub are in the
    sitemap and stay out of listings, feeds and the search index.
  - **Themes:** link a post to its story with
    `<span data-ssg-story-slot></span>`, or override the template with
    `story.html`.
  Needs `publisher_logo`. Posts without a story are reported once per build.
  See [docs/WEB_STORIES.md](docs/WEB_STORIES.md).
- 📄 **Résumé from Schema Resume** (`resume:`). A CV kept as one
  [Schema Resume](https://schema-resume.org) JSON document becomes a page of
  the site, at `/cv/` by default, that renders in any theme.
  - **Page:** the body is Markdown generated from the document. The layout is
    `resume`, so a theme can ship `resume.html` and read the document from
    `.Page.Extra.resume`.
  - **Structured data:** a `ProfilePage` whose `Person` carries jobTitle,
    worksFor, hasOccupation, alumniOf, hasCredential, knowsAbout,
    knowsLanguage, award and sameAs.
  - **Source:** published beside the page as `resume.json` and announced with
    `<link rel="alternate" type="application/json">`.
  - **Privacy:** e-mail, phone and street address stay out of the page, the
    JSON-LD and `resume.json` unless `resume.contact: true`.
  - **Checks:** a missing `basics.name` fails the build; malformed dates, URLs
    and e-mails are warnings.
  New example `examples/resume/` and golden corpus `resume`. See
  [docs/RESUME.md](docs/RESUME.md).
- ⏱️ **`{{ duration "PT1H25M" }}`** → `1 hr 25 min`, in the page's language
  (en, pl, de, fr, es, it).
- **`check_schema_recommended: true`** adds advice to `check_schema`: the
  recommended Recipe properties a rich result shows (`description`,
  `nutrition`, `recipeCategory`, `recipeCuisine`, `recipeYield`, and
  `totalTime` or `cookTime`). It never fails a strict build.

### Changed
- Pages rendered as AMP (`<html amp>` / `<html ⚡>`) no longer get ssg's
  injected head, analytics, feed links, component assets, listen button,
  KaTeX, mermaid or WebMCP scripts, any of which made them invalid AMP.
  Minifying and prettifying still apply.

## [1.8.71] - 2026-10-11

A security release. Go 1.27.2 and golang.org/x/net v0.61.0 fix 13 advisories
that ssg's own code reaches.

### Security
- **Go 1.27.2** for every build: binaries, packages, the Docker image and the
  TTS server image. 1.27.1's standard library has 12 advisories that `govulncheck`
  shows ssg's code calling:
  - HTTP/2 in `net/http` (GO-2026-6603, -6610, -6611, -6612, -6617): the
    preview server and every remote fetch;
  - `net/http` (GO-2026-6605, -6609, -6613) and `net/textproto` (GO-2026-6608);
  - `crypto/tls` (GO-2026-6607);
  - `html/template` (GO-2026-6599, -6600): every page ssg renders;
  - `os` (GO-2026-6604).
  The `go` directive is now 1.27.2, so a build from source cannot pick up
  the vulnerable toolchain.
- **golang.org/x/net v0.61.0** (from v0.59.0) for the same HTTP/2 fixes in the
  library ssg imports directly (GO-2026-6617 and others).
- Also updated: `golang.org/x/image` v0.47.0, `golang.org/x/text` v0.43.0,
  `golang.org/x/sys` v0.49.0, `golang.org/x/sync` v0.24.0, and govulncheck
  v1.9.0 in CI.

## [1.8.70] - 2026-10-05

Fixes from building a multilingual marketing site: each language's own front
page, hreflang and canonicals on post listings, theme-relative render hooks,
a warning when the snap writes into its private /tmp, and a newsletter
sign-up Worker template.

### Added
- 🌐 **A front page per language** (#319). A page whose `link:` names its
  language's root (`/en/`, `/pl/`) is that language's front page, just as
  `link: "/"` is for the default language. Its post listing moves to
  `posts_page` (`/en/blog/`) or is not generated, so it no longer fights the
  page for `en/index.html`. The build names every language's front page. Two
  languages claiming `/` get an error that says how to name each root.
- 🔗 **Post listings know their languages** (#321). The listing context has
  what a page's has:
  - `.Lang`;
  - `.CanonicalURL`, per pager page;
  - `.Translations`, the listing in every language with `IsCurrent`;
  - `.Hreflang`, with `x-default`;
  - `.Description`.
  A theme's own `<head>` no longer rebuilds hreflang from the prefix rules.
- `watch_runner: none` (#326) keeps a configured worker for builds and deploys
  but starts no runner in `--watch`.
- 📮 **`ssg new worker newsletter`** (#323): a newsletter or waitlist sign-up
  stored in D1.
  - **Sign-up:** `POST /api/newsletter` takes JSON or a plain form post. A form
    post gets a 303 to `NEWSLETTER_THANKS_URL`, with a `{lang}` placeholder or
    a per-language map. The email is validated, consent is required and its
    wording stored, Turnstile is verified, and new and existing addresses get
    the same answer.
  - **Confirm and unsubscribe:** RFC 8058 one-click unsubscribe. The localised
    pages (en, pl, hi, de, fr) never act on a GET, because mail scanners follow
    links. Double opt-in is optional, through Resend or MailChannels.
  - **Admin and privacy:** counts and CSV export behind a password or
    Cloudflare Access, a retention purge, and IP and User-Agent kept only as
    salted hashes.
  - **Form:** works without JavaScript; the optional script adds an
    `aria-live` status.
- rate-limit: `RATE_LIMIT_SKIP` exempts path prefixes from the limit. The
  newsletter's one-click unsubscribe needs it, because mailbox providers send
  those POSTs from a few shared addresses.
- cookie-consent: built-in Hindi (`hi`) strings (#324).

### Fixed
- **Render hooks are found in the theme** (#320). `render_hooks: {image:
  hooks/image.html}` reads `templates/<theme>/hooks/image.html` first, then
  the working directory as before. A missing hook names both paths tried.
- **The snap's private `/tmp`** (#322). The snap build warns when the output,
  content or templates directory is under `/tmp` or `/var/tmp`, which strict
  confinement replaces with private copies. Before, the build reported success
  and the files were nowhere on the host.
- **A watch runner that is not installed** (#326), such as `npx` in the Docker
  image, which has no Node. The build gets one clear note saying the static
  preview works, `/api/*` Functions are not served, and how to get them or turn
  the runner off. It used to print "Failed to start" on every start.
- **A shared `TURNSTILE_SECRET` silently turned off the cookie-consent audit
  log** (#325). Each worker now reads its own secret first:
  `CONTACT_TURNSTILE_SECRET`, `COMMENTS_TURNSTILE_SECRET` or
  `NEWSLETTER_TURNSTILE_SECRET`, falling back to `TURNSTILE_SECRET`, so
  existing projects keep working. cookie-consent checks Turnstile only when its
  own `CONSENT_TURNSTILE_SECRET` is set. If that is set and a request carries
  no token, the response says why and a warning is logged.
- **The cookie-consent dialog keeps keyboard focus** (#324). Tab and Shift+Tab
  stay inside the dialog (the ARIA APG modal pattern), and closing it returns
  focus to the element that opened it.
- contact-form answers 503 "not configured" instead of 403 when it has no
  Turnstile secret.
- **comments: `COMMENTS_RETENTION_DAYS` now deletes old records** (#327). It
  was documented but never implemented. Spam and pending comments older than
  `N` days are purged after new comments, at most hourly, and
  `{"action":"purge"}` on the admin endpoint runs the purge now. Approved
  comments are never deleted.

## [1.8.69] - 2026-10-03

API documentation from code and from OpenAPI. A site can now publish the
reference for a JavaScript or TypeScript package, and for a REST API with a
"Try it" console, next to its guides: same theme, same search, same link
checking, and cross-links in both directions. There is also a new
documentation theme, `apidoc`.

### Added
- 📚 **`api_docs:` — reference pages from code** (GO-103..GO-112, GO-114).
  ssg reads a package's entry points (`exports`, `module`, `main`), follows its
  re-exports, and documents what it exports from their doc comments. JavaScript
  is read in pure Go (no Node). Packages that ship TypeScript declarations are
  read from their `.d.ts` files. The result:
  - a package page with its README;
  - a page per module, with an anchor for each function, type, enum and variable;
  - a page per class and interface;
  - source links pinned to the commit (`source_url`, `source_ref: auto`);
  - pages that work in every theme through `page.html`, with richer
    `api-index`, `api-module` and `api-symbol` layouts in ssgtheme (package
    tree and breadcrumbs).
- 🔗 **Doc comments understood**: summary and body in Markdown, `@param` and
  `@returns` with TypeScript-syntax types, `@typedef`/`@property`,
  `@callback`, `@template`, `@example`, `@deprecated`, `@see`, `@since`,
  `@internal`/`@beta`/`@alpha`/`@experimental`, and `{@link}`/`{@linkcode}`.
  A link is resolved in the comment's own module first, then by a unique name
  across the whole API; an ambiguous name is not guessed.
- 🧬 **`api.json`**: the whole model as data, with stable IDs, types as trees
  that point at documented symbols, a fixed order (two builds give identical
  bytes) and a versioned JSON Schema (`docs/api-model.schema.json`).
- ✅ **`check_api: warn|strict`** reports:
  - exports without a description;
  - undescribed parameters;
  - `@deprecated` without a replacement;
  - examples that are not code;
  - dead `{@link}`s;
  - code the reader could not parse.
- 🤖 **For agents**: MCP tools `api_search`, `api_symbol` and `api_module`, and
  WebMCP `findSymbol`/`getSymbol` in the browser. API pages are also in
  `search-index.json`, `llms.txt` and `markdown_publish`.
- `{{ apiHref }}` and `{{ apiType }}` template functions for themes of your own;
  `examples/api-docs`, also a golden corpus.
- 🐹 **Go, PHP and Python** (GO-119..GO-121): `api_docs` reads them too,
  with nothing to install. Go uses the standard library's parser and doc
  reader: packages, types with methods, enums from typed constants, generics,
  `[Name]` links, and `Example` functions. PHP and Python have built-in
  declaration scanners:
  - PHP: namespaces, classes, traits, enums, PHPDoc, `use` resolution;
  - Python: `__all__`, decorators, dataclasses, enums, and Google, NumPy and
    reST docstrings.
  The language comes from `language:` or from `go.mod`, `composer.json` or
  `pyproject.toml`. Declarations are shown in the language's own syntax
  (`func Parse(src string) error`, `def tokenize(text: str) -> list[Token]`).
  A link resolves within its own package first when several packages share a
  name, and a Go enum constant resolves by its own name. The include/exclude
  glob filter is now shared by every reader.
- ▶️ **Live examples** (GO-116): with `playground:` set to the package as an
  ES module, every JavaScript `@example` gets an editor with Run and Reset.
  The code runs in a sandboxed frame with its own origin, so it cannot read
  the page, its cookies or its storage. `import` from the package works, as do
  its exports as plain names, and console output and errors show below it.
- 🌐 **REST API docs from OpenAPI** (GO-117): `api_docs: - openapi:
  openapi.yaml` (3.0 or 3.1, YAML or JSON) gives:
  - a front page with servers, authentication and every endpoint by tag;
  - a page per tag with its operations: parameters, request body, responses
    and examples, either from the file or built from the schema;
  - a page of schemas.
  Local `$ref`s are followed and recursive schemas are linked, not expanded.
  `check_api` reports broken refs, undeclared path parameters, operations with
  no responses, unknown security schemes and duplicate `operationId`s.
- 🧪 **Try it** (GO-118): a console under every operation. Pick the server,
  fill in the parameters and body, and enter an API key, bearer token or
  Basic credentials; it shows the status, time, headers, body and the request
  as `curl`. Credentials stay in the page's memory: they are never stored and
  never shown in the `curl` command. `try_it: false` turns it off.
- 📘 **`apidoc` theme** (GO-115), built into the binary: guides and references
  in one sidebar with the current package's tree, search over
  `search-index.json` (`/`), an "On this page" column, breadcrumbs, and light
  and dark schemes. Google palette, Public Sans and JetBrains Mono, WCAG 2.2
  AA, with measured ratios in its README. Branding comes from settings every
  theme reads:
  - the logo, favicon and social profiles, with their marks, from `marketing:`;
  - brand colours from `colors:`;
  - your own header links (`variables.nav`, optionally with an icon);
  - a repository icon (`repository_url`).
  The footer says "Built with SSG" with a link, and `ssg_credit: false`
  removes it. `examples/api-docs` now uses the theme and documents a library
  and its REST service side by side.

See [docs/API_DOCS.md](docs/API_DOCS.md) and
[docs/REST_API_DOCS.md](docs/REST_API_DOCS.md).

## [1.8.68] - 2026-10-02

### Fixed
- 🔏 **Fingerprinting rewrites references, not text** (#316). A fingerprinted
  file name was replaced wherever it appeared in a page: in prose ("the bundle
  (dist/app.js) is…"), in a `<pre>` snippet, and in URLs on other hosts that
  merely end in the same name. A copyable jsDelivr one-liner then pointed at
  `app.c9c8999c.js`, which exists only on the site, and readers copied a 404.
  In HTML, names are now rewritten only in URL attributes, `<style>` and
  `<script>` blocks, and anywhere, including inside CSS and JS, an absolute URL
  on another host is left alone. Unquoted attribute values (`href=js/app.js`)
  are now rewritten too.

## [1.8.67] - 2026-10-02

### Fixed
- 🧩 **An upgrade makes the next incremental build full.** The dependency graph
  checked only its own format, so after installing a new ssg, `--watch`
  reported "Incremental: nothing changed" and kept serving every page as the
  previous release had rendered it. A new feature, such as 1.8.66's Listen
  button, stayed invisible until a content or template file changed. The ssg
  binary is now a recorded input, so a different binary, release or
  development build, plans a full build. The graph format moves to schema 2, so
  graphs written by older releases are discarded once.

## [1.8.66] - 2026-10-02

### Changed
- 🔈 **One small Listen button for both ways, next to the reading time.** The
  MP3 player used to be the browser's full-width `<audio>` bar under the title.
  Now an article with an MP3 gets the same compact speaker-icon button as one
  read by the browser voice, and the button plays the file. The bundled themes
  hold a `<span data-ssg-listen-slot></span>` beside the date or reading time
  and ssg fills it. A slot that gets nothing is removed, so output is unchanged
  with the feature off, and older ssg releases just leave the empty span.
  `listen.player: full` brings the `<audio>` bar back. Without JavaScript, a
  page with an MP3 shows a "Listen (MP3)" link.

## [1.8.65] - 2026-10-02

Articles you can listen to, two ways: with the reader's own browser voice, or
as an MP3 made once at build time by a text-to-speech API.

### Added
- 🔊 **`listen:` — a "Listen" button** that reads the article with the
  visitor's browser voice (Web Speech API). It costs nothing and nothing leaves
  the device. It picks the most natural voice the browser has for the page's
  language (Edge "Natural", Chrome "Google", Apple "Enhanced") instead of the
  default, and `listen.voice` names a preferred one. It reads one paragraph at a time (Chrome stops one long utterance
  after about 15 seconds), toggles stop with `aria-pressed`, and stays hidden
  where the API is missing. `sections` picks posts, pages or both.
- 🎙️ **`tts:` — an MP3 of each article at build time** through `generic` (ssg's
  own contract), `openai`, `elevenlabs` or `google`. Code blocks are not read.
  Long articles are split under the provider's limit and joined. A `jingle_url`
  is fetched once and played first. Every MP3 is cached in `.ssg-cache/tts` by
  provider, voice, language, jingle and text, so a rebuild pays only for
  articles whose words changed.
- 🛡️ **When the TTS API is down**: per-request `timeout`, `retries` with
  exponential backoff and `Retry-After` (429/5xx/network only), and a `breaker`
  that stops calling the API for the rest of the build after N failures in a
  row. `on_failure` then gives the page its last good MP3 (`stale`, default),
  nothing (`skip`), or stops the build (`fail`, also under `strict`). A page
  without audio still gets the browser button.
- 📻 **`tts.feed: true`** writes `podcast.xml`: RSS 2.0 with enclosures and
  iTunes tags, for podcast apps.
- 🧩 **Placement**: the block goes after the first `</h1>` of each selected
  page, in any theme, unless `listen.auto: false`. A theme that wants it
  elsewhere calls `{{ listen .Post }}`, which renders the player, the button or
  nothing. The bundled themes rely on the automatic placement, so they still
  work with older ssg releases that do not know the function. `.AudioURL` and
  `.AudioLength` are on every page.
- 🐳 **`services/tts-server/`**: a self-hostable TTS API in Go with Docker,
  docker compose and Swagger UI. It implements the `generic` contract, so a site
  can be tested against it locally.
- `ssg cache` lists and cleans the new `tts` namespace.

See [docs/AUDIO.md](docs/AUDIO.md).

### Fixed
- 🔏 **Fingerprinting skips hidden directories in the output.** `--watch` starts
  `wrangler pages dev`, which keeps its bundles in `<output>/.wrangler` and
  rewrites them during the build. They were hashed too, and one vanishing
  mid-walk failed the rebuild halfway, so the preview served pages linking an
  unhashed stylesheet that no longer existed.

## [1.8.64] - 2026-09-30

Six reports from building two real sites, one of them a GitHub project page,
and the header question 1.8.63 left open. Most were workarounds somebody had
already shipped: a page retitled so a changelog line stopped becoming a link,
fingerprinting turned off because a module import 404ed, release reference
links deleted so anchors matched GitHub.

### Added
- 📁 **`base_path`: sites served under a path** (#306). A GitHub project page at
  `https://<user>.github.io/<repo>/` put the path into canonicals, the sitemap
  and robots.txt through `domain`, while every link in the pages still pointed
  at the host's root. `check_links: strict` reported 338 false breaks on one such
  site. The base path is now taken from `domain`, or set with `base_path`, and
  one pass over the finished output prefixes every root-relative `href`, `src`,
  `srcset`, `action`, `poster`, alias-redirect target and CSS `url()`. The search
  index and the WebMCP script carry prefixed URLs. `check_links` resolves
  through the base path and reports a root-relative link outside it as broken.
  `ssg --http` serves the site under the path, redirects `/` there, and prints
  that address.
- 🧾 **`host_files: false`** (#308) stops writing `_headers` and `_redirects`,
  which every host other than Cloudflare Pages and Netlify serves as ordinary
  public files.
- 🚀 **A complete GitHub Pages recipe** in DEPLOYMENT.md (#307): a pinned ssg
  release with its checksum verified, a build job with `contents: read`,
  `upload-pages-artifact` v5, and a deploy job holding `pages: write` and
  `id-token: write` alone.

### Fixed
- 🧩 **Fingerprinting orders assets by what they import** (#309). A file is
  rewritten with the hashed names known when it is hashed, and JS was hashed in
  path order, so `playground.js` importing `presets.js` shipped
  `import … from "./presets.js"`, a 404. Assets are now hashed dependencies
  first, for JS imports and CSS `@import`/`url()` alike, at any depth. A
  reference cycle is named in the build log.
- #️⃣ **Headings with a link get GitHub's id** (#310). `## [1.2.0] - 2026-09-30`
  with a reference definition got `1-2-0-2026-09-30`; without the definition,
  `120---2026-09-30`, as on GitHub. A heading with a link, code or inline HTML
  now gets the id it would have without the markup. The old id stays on an
  empty anchor inside the heading, so existing links still land.
- 📝 **List-item autolinks leave code blocks alone** (#305). `- Documentation`
  inside a fenced or indented code block became `[Documentation](/docs/)`,
  which the block then showed literally. It is now documented, and
  `autolink_list_items: false` turns it off.
- 🧷 **The preview joins repeated headers, as Cloudflare does** (#304). When two
  `_headers` blocks match and set one header, Cloudflare sends both values
  joined with `, `; the preview sent the first. It now joins them and honours
  `! Name` detach lines.
- 🗂️ **A page under an asset prefix gets one Cache-Control** (#304). A page at
  `/media/` matched `/media/*` as well as `/*/`, and was sent the one-year
  `immutable` policy joined to the revalidate one. The HTML blocks now start with
  `! Cache-Control`. With `deploy: netlify` that line is left out, since Netlify
  has no such syntax.

### Changed
- ⚠️ **Behaviour changes to check before upgrading** are in
  docs/UPGRADING.md. A `domain` that carries a path now prefixes every link in
  the output with it. Headings containing a link, code or inline HTML get a new
  id, and the old one is kept on an anchor. `_headers` HTML blocks carry
  `! Cache-Control`.
- ⬆️ Dependencies: `modernc.org/sqlite` 1.59.0 → 1.60.1, `modernc.org/libc`
  1.75.7 → 1.77.1, `dlclark/regexp2/v2` 2.2.1 → 2.8.0, `dustin/go-humanize`
  1.1.0, `klauspost/cpuid/v2` 2.4.0, `ncruces/go-strftime` 1.1.0, genproto
  2026-09-28; the `golang:1.27.1-alpine` builder image digest.

## [1.8.63] - 2026-09-25

Two reports, a security pass and a snap that shipped a graphics stack. The
Snap Store flagged libxml2 in a package that never parses XML. The cause was
cwebp: Ubuntu's `webp` package brings an OpenGL viewer with it, and that
viewer brought in Mesa, LLVM and libxml2.

### Fixed
- 🗂️ **Directory-format pages get a cache policy, and it revalidates** (#290).
  The default `_headers` HTML rule matched `/*.html` and `/`, but patterns match
  the request path, and a `page_format: directory` site is requested as
  `/blog/`. Only the front page was covered; every other page took whatever the
  platform or zone chose, and on one site a withdrawn post kept answering `200`
  from the edge for a week. A `/*/` block now covers directory URLs, and all
  three blocks send `public, max-age=0, must-revalidate` instead of an hour. A
  deploy is atomic, so a cached page is only worth a conditional request.
  DEPLOYMENT.md now covers the second half of a takedown: purging the cache.
- 🧯 **`ssg migrate` reports the engine's real error** (#289). Every wpexporter
  failure ended with advice to upgrade the engine, including DNS failures and
  refused connections, on engines newer than required. The cause was a screen
  earlier, above cobra's usage dump. The run's output is now kept (quietly too).
  The failure ends with the engine's own `Error:` line, and the upgrade advice
  appears only when the engine rejected a flag.

### Security
- 🔀 **The preview's redirect replay can no longer send a visitor off the
  site.** The splat is the request's own text, so `/old/* /:splat` asked for
  `/old//evil.example/` built the protocol-relative `//evil.example/`. A
  destination the rule wrote as site-relative now stays site-relative. A rule
  that names a host keeps it. (gosec G710)
- 🔗 **Output walks go through `os.Root`.** The `<picture>` pass, the output
  checks and the fingerprint cleanup used to follow symlinks in the output tree.
  So a symlinked page was rewritten at its target outside the output, and a
  manifest entry could delete there. They now skip symlinks and cannot leave the
  output directory. (gosec G122)
- 🛡️ **gosec is a gate.** The 12 findings the tree carried are fixed (above) or
  annotated with why they do not apply: paths the operator passed on the command
  line, and the name of an environment variable. CI now fails on a new finding
  instead of only reporting it.
- 📦 **The snap no longer bundles Mesa, LLVM, ICU or libxml2.** cwebp is built
  from libwebp 1.6.0 with only JPEG and PNG input, instead of staging Ubuntu's
  `webp` package. That package's OpenGL viewer pulled in 50 packages, which the
  Snap Store then reported as outdated. The snap workflow now fails if any of
  them come back, and checks that cwebp, avifenc and ssg run.

### Changed
- 🔁 **The weekly snap rebuild publishes.** It exists to pick up a newer
  wpexporter and patched Ubuntu packages, but it built and discarded the result,
  so the store kept outdated libraries until the next release. It now rebuilds
  the latest release tag and publishes that. It also refreshes the apt index
  first: the 2026-09-21 run failed on both architectures fetching a package the
  archive had already replaced.
- ⚠️ **Behaviour changes to check before upgrading** — each is in
  docs/UPGRADING.md. HTML pages are sent `max-age=0, must-revalidate` instead
  of an hour, and the new `/*/` block extends that to directory URLs. A failed
  migration is worded differently. Output walks skip symlinked files.
- ⬆️ Dependencies: `google.golang.org/grpc` 1.83.2 → 1.84.0 (#299),
  `github.com/quic-go/quic-go` 0.62.0 → 0.63.0, and the `alpine:3.24` runtime
  image digest (#294).

## [1.8.62] - 2026-09-14

Fourteen reports, eleven of them from building one three-language site by hand.
None of them broke a build outright; each one cost time because the build said
nothing, or said something that was not true.

### Added
- 🔠 **`upper`, `lower` and `title` template helpers** (#280), named as Hugo
  names them, in page and shortcode templates. A language switcher renders
  `EN PL RO` from the codes themselves instead of carrying an if/else per
  language, which is the hardcoding the i18n config exists to avoid. CSS
  `text-transform` was never a substitute: it changes the glyphs, not the
  accessible name, and it cannot reach an attribute.
- 🧭 **An unknown `posts_per_page` names the key it meant** (#278). The warning
  said "check the spelling", and the spelling was right: it is another
  generator's name for `paginate`, which the configuration table did not list
  beside `posts_page`. It does now, and `per_page`, `pagination` and
  `pager_size` get the same answer.
- 🎨 **`check_links` follows `url()` and `@import` in stylesheets** (#286).
  Rename a self-hosted font and the build stayed green while every page fell
  back to another face — a missing `@font-face` source is not an error in any
  browser. Every `.css` file in the output is now read, its references resolved
  against the stylesheet as a browser resolves them, and a missing one reported
  as `broken link in css/site.css:12 → /fonts/inter.woff2`. `data:`, external
  URLs and `#fragment` filters are skipped, as in HTML.

### Fixed
- 🔇 **A page dropped for a missing `status:` is named** (#274). Files with
  frontmatter but no status line were drafts by rule and dropped in silence: ten
  pages on disk, "Loaded 0 pages", nothing else. The build now lists them per
  directory after the counts. A status deliberately set to `draft` stays quiet,
  because that one was a decision; nothing about what is published changes.
- 🧾 **Unparseable frontmatter names its cause, and fails under `strict`**
  (#279). A description with a colon in it — natural to write, invalid unquoted
  YAML — dropped the page with YAML's "mapping values are not allowed in this
  context" and a build that exited 0. The file is now listed with the likely
  cause and the fix (quote the value), and `strict: true` fails the build on it.
  Outside strict the page is still left out, as before.
- 📂 **A site without `metadata.json` builds** (#277). A hand-made site has no
  categories, authors or exported media, and its first build failed with a raw
  `open …: no such file or directory`. A missing file is now an empty set, with
  one line naming the file and the empty JSON that silences it. A `source:` that
  names no directory still fails, and now says which key to check, rather than
  building an empty site.
- 🌐 **Root `.Translations` marks the current language** (#275). It was the
  translation group's shared slice, so every entry had `IsCurrent: false` and a
  switcher built from it highlighted nothing, while `.Page.Translations`
  worked. Both spellings now agree.
- 🗺️ **The sitemap carries language alternates for the front pages and the post
  listings** (#281). On an `en`/`pl`/`ro` site these were the six entries
  without `xhtml:link`, while the front page's own HTML listed all three
  languages. A front page takes the alternates of the page that resolves there;
  `/blog/`, `/pl/blog/` and `/ro/blog/` are each other's.
- 📰 **Feed autodiscovery follows the page's language, under the site's name**
  (#282). Every page advertised `/feed.xml`, so subscribing from `/pl/` got the
  English posts — and with `prefix_default_language` a file that was never
  written. A page now offers its own language's feed. The built-in feed and its
  link are titled after `title:` where the site sets one, instead of the domain.
- 🗣️ **The generated 404 speaks the default language** (#283). It used whichever
  language the build rendered last, so a UK site with Polish and Romanian
  translations served British visitors a Romanian 404, and adding a language
  could change it again.
- 🔗 **A page slugged `404` addresses `/404.html`** (#284). It was written there,
  but its canonical, `og:url` and hreflang named `/404/`, a directory nobody
  wrote, so `check_links: strict` failed the build on the page's own head. A
  `link:` in frontmatter still wins.
- 📊 **The analytics line says what the build does** (#276). An id declared in
  `analytics_ids:` renders on its own, as documented, but the log told the
  operator to set `analytics: true` for it. The line now reports each id as
  rendered, a placeholder, or waiting for the flag. A placeholder — four `X` in
  a row, as in `GTM-XXXXXXX` — is no longer injected into every page, so a
  config can commit the key before the real container exists.
- 🍪 **A page that mentions a tracking id still gets the tag** (#285). The
  "already wired by the theme" test looked for the id anywhere in the page, so
  a cookie notice listing GA4's `_ga_<id>` cookie — the page that documents the
  tracking — was the one page shipped without it. Only an id inside a
  `<script>` element counts as wiring now.
- 📍 **`Permissions-Policy` no longer disables geolocation, camera and
  microphone for the site itself** (#287). `geolocation=()` refused
  `navigator.geolocation` on the site's own pages without ever showing the
  visitor a prompt, in `ssg --http` and in production alike, and nothing in the
  build pointed at the header. The default is now `(self)`, which still blocks
  every framed third party.
- 🧱 **A `headers:` override merges into the built-in block** (#287). It used to
  replace it, so changing one policy meant restating four security headers, and
  forgetting one dropped `X-Frame-Options` silently. A header you name takes
  your value, `""` removes it, the rest keep their defaults.

### Changed
- ⚠️ **Behaviour changes to check before upgrading** — each is in
  docs/UPGRADING.md. A missing `metadata.json` no longer fails a build.
  `strict: true` now also fails on unparseable frontmatter, and `check_links`
  strict on a stylesheet naming a missing file. An `analytics_ids` value
  containing `XXXX` is no longer rendered. `Permissions-Policy` defaults to
  `(self)`. A `headers:` override that left a header out to remove it now keeps
  it — use `""`. The built-in feed's title uses `title:` rather than the domain
  when one is set.
- 📖 CONFIGURATION.md documents `paginate` beside `posts_page`, the placeholder
  rule for analytics ids, that a declared `static_dir` which does not exist is
  skipped, and the per-language autodiscovery link. CONTENT.md, I18N.md,
  TEMPLATES.md, TEMPLATE_HELPERS.md, DEPLOYMENT.md, UPGRADING.md and the
  manpage (`--strict`, `--check-links`) follow.

## [1.8.61] - 2026-09-11

### Added
- ✏️ **`make site-edit`** serves this project's own documentation with the
  browser editor on (GO-102), beside `make site-watch`. The quickest way to see
  what a client would: click a heading, change it, and find the edit on a branch.

### Fixed
- 📦 **The Snap builds again, on both architectures.** v1.8.60's amd64 job failed
  three times inside the LXD container snapcraft launches: it had no working
  route to `archive.ubuntu.com`, so fetching the `webp` and `libavif-bin`
  stage-packages hung for a quarter of an hour and failed. `--destructive-mode`
  builds on the runner instead, whose network GitHub keeps working — but
  snapcraft then installs the part's build-snaps on the host, as the
  unprivileged `runner` user, which cannot install a snap. The job installs the
  Go snap itself first, with the privileges it does have.

  Two lessons from the same incident are now in the workflow. The matrix does
  not `fail-fast`, because for v1.8.60 amd64's failure would have cancelled the
  arm64 build that was about to publish successfully. And a `workflow_dispatch`
  publishes only from `main`: from a branch it builds and stops, which is the
  only way to test a change to this workflow without putting the result in front
  of every user.

- 🔍 **The SonarCloud quality gate stops failing on a decision already made.**
  `docker:S8431` wants a tag or a digest on a `FROM` line, never both, and both
  is deliberate: the digest makes the build reproducible, the tag lets
  Dependabot see a newer image and open the bump. Every pull request that
  touched the Dockerfile re-reported it as new code. `sonar-project.properties`
  records the exemption, with the reasoning, where a reviewer can see it —
  rather than in a dashboard click nobody can read later.

### Changed
- 📖 The README's Make-target table covers what a developer actually reaches
  for — the golden baseline and its re-record, determinism, the documentation
  site, version sync, packaging and release — where it listed eight of
  thirty-seven. `make help` remains the complete list.
- 📖 `--markdown-cache` appears in `--help`; it was documented in the manpage
  and the guides but not where the flag is discovered.

## [1.8.60] - 2026-09-11

### Changed
- 🧪 **Every package now meets the 96% coverage floor** (TEST-001). The gate in
  CI measures the repository as a whole, which a handful of packages at 99–100%
  were carrying: `internal/parser` sat at 87.4%, `cmd/ssg` at 91.3%, and
  `internal/sitegraph`, `internal/daemon`, `internal/config`, `internal/fetch`
  and `internal/engine` between 93% and 96%.

  Writing the tests found four real defects rather than confirming the code was
  fine, which is the argument for the floor: `outputs:` written as a mapping
  became a format literally named `map[html:true]`; `ssg config set` refused to
  write the first key into an empty file; a credential in a URL survived into a
  transport error message; and `runMddbWatchLoop` had no way to stop, unlike the
  file watcher beside it. Each is listed on its own below.

  `main()` is now a two-line shell over `run(args) (int, bool)`, so the startup
  sequence — which subcommand claims the arguments, whether a refused edit-mode
  combination stops before anything is written, whether a failed build is fatal
  — is testable instead of sealed behind `os.Exit`.

  CI now enforces the floor **per package** as well as on the module total, so
  the average cannot be propped up by the packages that are already at 100%.
  The module now sits at 97.5%.

  One consequence worth knowing: `internal/webp` measured four points lower in
  CI than on a developer's machine, because the tests that drive `cwebp` and
  `avifenc` skip when those are not installed. The conversion paths are now
  exercised with stand-in encoders as well, so the number is the same
  everywhere. The tests against the real tools stay: what they check — that the
  encoder accepts the arguments we build — a stub cannot.

- ⚡ **A 5 000-post build got 19% faster, and not by caching anything** (#270).
  GO-094 left an open question: rendering is a fifth of a warm build, so what is
  the rest? `--profile-pprof`, added in the same release, answered it — **53% of
  the build's CPU was regular expressions**, and goldmark's parser was 3%.

  They were WordPress-migration fixups: rewriting `media/` paths, stripping
  thumbnail suffixes, expanding `[youtube]` shortcodes. Every one of them walked
  every document on the site, whether or not the document contained anything
  they could match. They are now behind a substring check, and one of them —
  a pattern for the fixed string `, media/` — is a plain replace. A corpus with
  no media pays a byte scan where it used to pay four regex walks per document.

  A second finding beside it: `colocatedAssetNames` filtered a post's whole
  category directory once per page. A post's source directory is that whole
  directory, so five thousand posts meant twenty-five million entry checks to
  discover, usually, that there are no assets at all. The filtered list is now
  computed once per directory.

  Together: **1.70 s → 1.37 s** on the 5 000-post corpus, output byte-identical,
  golden corpora and determinism unchanged.

- 💾 **`markdown_cache`, off by default, and the measurements that say why**
  (#270). Keeping converted Markdown between builds looked like the obvious win:
  conversion is a pure function of its input, and a micro-benchmark put it at
  108 µs per post — 540 ms across five thousand of them.

  That reasoning was wrong, and worth writing down: the micro-benchmark was
  serial and the phase is parallel. Conversion spreads across every core;
  reading a cache back does not. Measured on the same corpus:

  | Machine | Without the cache | With it |
  |---|---|---|
  | 32 cores | 1.44 s | 1.39 s |
  | 4 cores | 1.45 s | 1.41 s |
  | 2 cores | 1.74 s | 1.58 s |

  It costs disk equal to the size of the content — 79 MB for that corpus — to
  buy 3% on a workstation and 9% on a small runner. So it ships as an option
  rather than a default, for the one case it was built for: continuous
  integration with two cores and a cache carried between runs.

  The key covers the source, the renderer's settings and the **goldmark version
  the binary was built with**, so a dependency upgrade invalidates every entry
  without anybody remembering to. A build with render hooks never uses it at
  all: a hook is a template and a template can call the build's helpers, so its
  output can depend on the whole site, and a key over one document would be a
  lie. A test asserts a warm cache produces the same tree as a cold one, byte
  for byte.

  GO-094's "under a second at 5 000 posts" is still not met, and now for a
  reason nothing in this area can fix: at 1.37 s the remaining time is reading
  five thousand files and parsing them.

### Added
- 🧩 **`--incremental`: rebuild only what a change reaches, and `ssg graph` to
  see why** (GO-094). The watch loop has had one increment of this since
  PLAT-006: it hashes the content tree and skips a rebuild when nothing changed
  by a byte. Every real change then cost a full build — every page, every
  archive, every aggregate — so a one-word fix to one post re-rendered five
  thousand of them.

  A dependency graph is recorded by **every** build, incremental or not: a graph
  is only useful if it describes the build that actually ran, and one written
  only when asked goes stale the first time it is not. It lives in
  `.ssg-cache/graph/graph.json`, `ssg cache stats` lists it, and deleting it
  costs one full build.

  The rule the whole design rests on is the one PLAT-006 wrote down: **an
  uncertain dependency means rebuild everything.** A graph that misses an edge
  produces a stale page with a green build, which is exactly the class of silent
  failure the 1.8.55–1.8.59 week was made of. So a changed template or partial,
  a changed config, a file the last build never saw, `--clean`, or content from
  MDDB, external sources or a CMS import each rebuild the whole site, and each
  says which of those applied. Being wrong here is worse than being slow.

  `--incremental` is on by default under `--watch`, where the alternative is a
  full build on every save; a one-shot build stays full unless asked, because a
  build nobody is waiting on should be the simple one.

  **What it does not do is as important.** Every build still loads all the
  content and computes every aggregate — archives, taxonomies, the sitemap, the
  site graph — from the full set. Incremental only skips *writing* pages whose
  bytes cannot have changed. That is why an incremental build and a full one
  produce the same tree, and a property test asserts exactly that: a random
  sequence of edits, applied to a site rebuilt whole and a site rebuilt
  incrementally, byte for byte identical at every step.

  A page's co-located assets are edges of their own, so an image replaced in
  place refreshes the copy beside the page — a stale picture under a green
  build is the same failure as a stale page.

  Measured honestly on a 5 000-post corpus, editing one post: 268 pages
  rendered instead of 5 251, and the wall clock barely moves. Rendering is a
  quarter of a warm build; loading content is half of it, and 540 ms of that is
  Markdown conversion the graph cannot remove because a listing may show any
  page's body. Caching that conversion between builds is
  [#270](https://github.com/spagu/ssg/issues/270). Until then this is worth
  having for watch latency and for very large sites, which is what the ticket's
  own re-verification predicted.

- 🕸️ **`ssg graph [file]`** answers the two questions a build log cannot: what a
  change rebuilds, and why a build cannot be narrowed. With no argument it
  prints the size of the last build's graph, or the reasons this site's builds
  are always full. With a path it prints the outputs that file reaches, or the
  reason a change to it means everything. `--json` for a script, `--dot` for
  `dot -Tsvg`, which is how a fan-out is seen rather than counted.

  The graph holds pages, not aggregates: listings, feeds and the sitemap are
  computed from the whole site on every build and never skipped, which
  `ssg graph` says so the count is not read as "and nothing else changes".

  `ssg profile page /url/` now ends with the inputs the page was built from,
  read from that graph. It used to say the dependency tree required GO-094.

- 🐛 **`outputs:` written as a mapping no longer invents a format.** A page
  whose frontmatter said `outputs: {html: true}` — the wrong shape, but one
  people write — had that mapping rendered with `%v` and passed on as a format
  named `map[html:true]`. A mapping or a list is not a scalar, and a line the
  parser cannot read is now ignored rather than turned into a value nobody
  typed (GO-096).

- 🐛 **`ssg config set` writes the first key into an empty config.** A freshly
  created or comments-only `.ssg.yaml` was refused as "not a YAML mapping",
  which is true and useless: the command was unusable exactly when someone was
  starting out. A file holding a list or a scalar is still refused, because
  writing a key into it would lose what it held. `SetYAMLKey`, the filler that
  must never invent a document, keeps its stricter contract (GO-101).

- 🐛 **The MDDB watch loop can be stopped.** `runWatchLoop` beside it has taken
  a stop channel since #191; this one had no exit at all, so nothing but the
  process could own it. Both now end the same way.

- 🔒 **A credential in a URL no longer reaches an error message** (found while
  raising coverage). `safeURL` has always stripped the query string and the
  userinfo from the address this package reports. The `*url.Error` the HTTP
  client returns builds its own message from the raw URL and redacts only the
  userinfo *password*, so on a transport failure — a timeout, a refused
  connection — a `?token=…` arrived unredacted one clause later in the same
  line, and from there into a log or a CI transcript. The cause is now unwrapped
  and reported without the address. `errors.Is` still finds
  `context.DeadlineExceeded`, because that is what the wrapper forwarded anyway.

- 🤖 **`site_dependencies` over MCP** (GO-095 phase 3): what a page was built
  from, or what editing a file will rebuild. "What breaks if I change this
  partial?" was previously a grep and a guess.

  It is the one part of the site model deliberately kept **out** of the public
  `site-graph.json`. Pages, links, taxonomies and redirects all follow from the
  published HTML, so publishing them costs nothing; which template rendered a
  page and which data file it read is the shape of the project, not of the
  site, and it stays in `.ssg-cache/`. The tool is therefore available without
  `site_graph: true` — every build records a dependency graph.

  Three shapes of answer: with no argument, how large the graph is and whether
  this site's builds can be narrowed at all; with `url`, one page's inputs
  grouped by kind; with `path`, the outputs a change reaches or the reason it
  rebuilds everything. Every page answer carries the caveat, because a site fed
  by external sources or MDDB records fewer edges than it really has, and an
  agent has to know that before treating a list as complete.

- 📄 **A content page can paginate a listing it renders itself** (#267).
  `paginate` split every *generated* listing — the post index and each archive
  — and nothing a person wrote: a page had no `.Pager`, and a template can
  slice `.Site.Posts` but cannot write a second file, so `/blog/page/2/` was a
  404 whatever it linked to. The page that needs it is the one that renders a
  listing **and something else** — on the reporting site an aggregated planet
  feed above 27 of the site's own posts — which is exactly why it is a page and
  not the generated listing, and why `posts_page` (which hands the URL to the
  generator) was no answer. The only route left was paging in the browser: a
  client-side answer to a static-site question.

  A page now opts in from its own frontmatter — `paginate: 10`, or the mapping
  form with `over: posts|pages`, `size` and a `source:` root matched the way
  `feeds:` does. The build writes `/blog/`, `/blog/page/2/`, … through the
  page's own layout; every page of it gets `.Posts` and `.Pager` in the same
  shape an archive gets, so one pager partial serves both. Pages 2..N render
  from a copy of the page whose `Link` is that address, so the canonical in
  context **and** the `og:url`/JSON-LD the SEO pass derives from the page name
  page N — the mistake #245 fixed for archives is not reintroduced. Only page 1
  enters the sitemap and owns the `.md`/`.json` outputs and aliases; a page
  whose `link:` names a file is rendered whole, with a warning that says why.
  Nothing changes for a page that does not ask.

- ✎ **Editing a page's body in the browser, and four AI actions** (GO-102,
  phases 2 and 3). Phase 1 edited frontmatter, where the field a click means is
  written on the element clicked. The body is the hard half, and the hazard is
  the one the ticket named first: the HTML on screen went through Markdown
  rendering, shortcode expansion, SEO injection, link rewriting, sanitisation
  and minification, and none of that has an inverse.

  So a click does not search the file for its text. The source is split into
  the blocks Markdown is made of, each block's plain text is compared with the
  clicked text after normalising what the build changes — collapsed whitespace,
  smart quotes, dashes, ellipses — and the edit proceeds only when exactly one
  block matches. The save then goes through `content_edit`, whose contract is
  the same rule one level down. Two independent checks of one property, because
  what they prevent is a green save that changed the wrong paragraph.

  The panel shows the **Markdown source**, not the render: editing a render
  means a lossy round trip back, and an author seeing `**bold**` is seeing what
  is in the file.

  With a model configured, four buttons propose a shorter excerpt (to the same
  160 characters `--check-meta` measures), a title of at most 60, alt text for
  an image, or a translation. An action **proposes and never saves** — the
  answer lands in the field and the save is still the author's — and the key
  never reaches the browser: the dev server calls the model exactly as the
  build does.

- 🕸️ **Site graph phase 2: which pages use which component** (GO-095). Each page
  in `site-graph.json` now lists the components it renders, and `ssg mcp` gains
  `site_components` — which inverts the question, because the graph stores it
  per page and the person about to change a component asks it per component.

  It is read from the page's source rather than from a tally of the build, and
  that has a useful consequence: a call with a bad prop still counts. The page
  whose call is broken is exactly the one whose author needs to see it.

- 📄 **One page, several representations** (GO-092). Two mechanisms did this
  already and did not know about each other: `outputs: [html, json]` wrote an
  `index.json` from one global list, and `markdown_publish: true` wrote the
  Markdown copy through a completely separate switch. A site could publish JSON
  for everything or nothing, Markdown for everything or nothing, and could not
  say "my reference pages also publish plain text" at all.

  `outputs:` now takes a map per content type as well as the flat list it has
  always taken, gains a `txt` format, and accepts formats a site defines with a
  template of its own. Every non-HTML representation is announced in the page's
  `<head>`. `markdown_publish` keeps working as the name for the Markdown
  output, flat sibling and `llms.txt` included.

  Custom formats render through **text/template**, not html/template, and that
  is not an implementation detail: contextual HTML escaping turned an XML
  declaration into `&lt;?xml`. A custom format is by definition not HTML, so it
  owns its escaping and gets `xmlEscape`. That is also why there is no built-in
  XML output — a generic one would have to invent a schema.

  Feeds are deliberately not outputs: RSS is a representation of a collection,
  and a one-item per-page feed is nothing anyone can subscribe to.

- 🧭 **Content dimensions: named relations, document versions, outputs per
  page** (GO-096). Most of what this ticket asked for already existed — type,
  language, taxonomy, source — because a custom taxonomy *is* a dimension.
  Three things did not.

  **Relations were hard-coded.** A page could be in a series, have a
  translation, or be "related" by a heuristic; it could not say
  `supersedes: [api-auth-v3]`, even though the author is the only one who knows
  it. `relations:` names them, they resolve to pages, `relationsOf` and its
  inverse `relatedBy` render them, and they become edges in `site-graph.json`.
  A relation naming nothing follows `check_links`.

  **A version was a number in `.Extra`.** `version:` and `version_of:` now group
  a document's revisions: the highest is the latest and every earlier one
  canonicalises to it. Without that a document's own old revisions compete with
  it for the same query, which is a real cost paid quietly by exactly the kind
  of site that versions its documentation. `versions.noindex_old` is opt-in and
  also drops them from the sitemap, through the rule that already drops any
  noindex page rather than through a second switch. URLs are never rewritten.

  **Outputs were site-wide.** `outputs:` in frontmatter overrides them per page,
  in both directions.

  The trap this avoided is worth naming: adding these keys to the parser's
  known fields would have taken them out of `.Extra` and silently broken every
  template already reading `.Extra.version` — the mechanism of #115, in
  reverse. They are read from the raw frontmatter instead, so both accesses
  return the same value. `audience:` needed no code at all: it is a custom
  taxonomy, and the recipe is now in the docs.

- 🪝 **Render hooks: a template decides the markup for one node kind** (GO-099).
  Everything this build did to rendered content, it did with regular
  expressions over finished HTML. That can only change what is already there,
  and the gap it could not close is the one that matters most: **an image
  written in Markdown came out bare** — no `srcset`, no width, no height, no
  `loading="lazy"`, because the responsive pipeline was reachable only from
  templates. A site migrated from WordPress has hundreds of content images that
  skipped it. There was also no policy for external links at all, and
  `rel="noopener"` is a security property rather than a nicety.

  `render_hooks:` maps a node kind — image, link, heading, code, table,
  blockquote — to a template, registered with goldmark as a node renderer. The
  context is complete rather than approximate: `.Text` and `.Inner` arrive
  already rendered, so `[**bold** link](/x)` reaches a link hook as markup; a
  heading gets the anchor the build already computed, so it cannot disagree
  with the table of contents; a code hook gets the highlighted block in
  `.Rendered` to **wrap** rather than replace.

  Two details found while building it. A lone image is unwrapped from its
  paragraph when an image hook is set, because `<p><figure>…</figure></p>` is
  markup no browser agrees about and a caption is the first thing anyone writes
  such a hook for. And a hook that fails at render time writes nothing and says
  so, rather than falling back to markup that looks almost right.

  Without hooks nothing is registered and the output is goldmark's own, byte
  for byte — which the golden corpora check. The regular expressions this
  replaces stay where they are, to be retired one at a time.

- 🧩 **Typed content components** (GO-093). A shortcode is an entry in the site
  config: a fixed name rendering fixed data. `{{gallery}}` renders the one
  gallery the config describes, and a second gallery means a second config
  entry — there was no way to say "this one, with these pictures, three across"
  from inside the content that wanted it.

  A component is a directory with a contract: `component.yaml` declaring its
  props (type, required, default, enum), `template.html` rendering them, and an
  optional `assets/` copied and linked **only on the pages that used it**.
  Content calls one as `{{< youtube id="6hLDZ6HL0rw" ratio="4x3" >}}`.

  The schema is the point. It makes a component usable without reading its
  template, checkable before the page ships, and generatable by an agent: every
  build publishes `components.json` — the props, their types, what is required,
  and the shortest call that would validate.

  Two decisions about what is *not* a call. A call naming a component the site
  does not have is **left in the page as written**, under every error policy,
  because documentation quoting a call is the ordinary case; the legacy
  `{{name}}` form deletes what it does not recognise, and doing that to prose
  would be a silent loss. And a call inside a code fence or backticks is not a
  call at all — otherwise a component could not be documented on the site that
  has it. A call to a component that *does* exist, made wrongly, follows
  `shortcode_errors`, with a message naming the prop, the reason and the call.

  `{{name}}` and `[name]` are untouched and not deprecated; the golden corpora
  confirm a site without components builds byte for byte as before.

- 📊 **`analytics_ids`: a tag manager a site can actually install** (FE-001).
  The only way to get a tracking id into a build was for a migration's crawl to
  have found one, so a site written by hand could not run Google Tag Manager at
  all without editing a theme. `analytics_ids: {gtm: GTM-XXXXXXX}` declares it,
  and declaring it is the consent `analytics: true` asks for.

  Two defects surfaced while wiring it, both fixed. **GTM was half installed:**
  the vendor needs a script in `<head>` and an iframe right after `<body>`, and
  only the first was ever emitted — a visitor with JavaScript off, or a
  consent-mode setup that defers the script, was counted by neither.
  **Tracking rode inside the SEO pass**, so a site with `seo: false` got none
  despite having consented, and a site with both flags on still had an
  untracked home page and untracked archives — the pages an analytics report is
  mostly about. The two were always separate decisions; only the code had them
  tangled. Every bundled theme now carries a comment in its head pointing at
  the config, so there is no theme edit to make.

- ✎ **`--edit`: editing frontmatter in the browser** (GO-102, phase 1). The dev
  server already served the site and reloaded it after every rebuild; the MCP
  server could already read a document, change one passage of it, validate the
  result and commit it. What was missing between them was a client a person can
  click.

  `ssg --http --watch --edit` turns the preview into an editor. Clicking a
  region a theme marked with `data-ssg-edit="frontmatter:title"` opens that
  field's control — built from `content_schemas`, so an `enum` is a menu of its
  values and a `date` is a date picker — and a save is written to the Markdown
  file, rebuilt, reloaded, and committed to a git branch of its own. Never to
  the checked-out branch.

  **The theme's attributes never reach a published page.** A build without
  `--edit` strips them byte for byte, which the golden corpora check, so
  `ssgtheme`, `simple` and `krowy` can carry them without a production site
  shipping the scaffolding of a tool it is not running.

  Security is the design rather than a follow-up: the token lives in a header
  and not a cookie, `--edit` needs `--http --watch`, a non-loopback address
  without a token refuses to start, and editing runs in the MCP content role,
  through the same tools an assistant calls — no new tool, no second
  authorisation layer, one place that decides what a path may be. `mcp.Git`
  gained an explicit local mode so a save can reach a branch without a forge
  token; `ssg mcp` still exposes no git tools until an operator configures one.

  Editing body text is phase two, and is deliberately not guessed at: finding a
  paragraph in the source is what `content_edit`'s exactly-once rule is for.

- 📇 **Records as pages: `content_map` for file, HTTP and SQL sources**
  (GO-098). The pieces were all here and did not meet. Seven input formats
  already parsed into records; a CMS import already merged into the site
  through one path that gives imported documents the same URLs, taxonomies and
  outputs as native content; and `mode: content` already passed validation for
  every source type — while doing nothing unless the source was a CMS database.
  The documentation promised it for a Payload API that could not do it.

  `content_map` supplies the one thing a tool cannot guess: which record field
  is the title, and which is the body. A CSV of products becomes a page per
  row, with its own URL, taxonomy archives, sitemap entry and `.md` output. A
  value is a field path, a `=constant`, or a `{{.template}}` over the record;
  `content_format: text` escapes prose that is not Markdown; `content_errors`
  chooses warn or strict, and two records mapping to one slug stop the build
  whatever the policy, because two pages at one URL loses one of them.

  `mode: content` without a `content_map` is now refused with an explanation
  instead of quietly doing nothing, and the Payload example in the docs says
  what actually works. Mapped sources stay available as `.ExternalData` too.

- ⚙️ **`ssg config view|set|unset`: editing the config from the command line**
  (GO-101). An assistant could change a handful of presentation settings through
  MCP; a person had no way to change anything without opening an editor. The
  engine behind that tool only reached top-level keys, so the settings that are
  actually nested — `taxonomies.audience.multiple`, `headers."/css/*".Cache-Control`
  — were out of reach for both.

  Both now go through one editor that walks dotted paths, quoted segments and
  list positions. Values are typed as they read (`true`, `8080`, `[a,b,c]`),
  with `--string` and `--json` for the rest. `view --effective` shows the value
  after defaults and normalisation, which is what the generator actually uses.

  **The file keeps its shape.** The old editor re-encoded the YAML document:
  comments and key order survived, but every blank line between sections did
  not, and trailing comments were re-aligned — changing one setting rewrote
  three hundred lines of this project's own config. The edit is now spliced
  into the text at the position the parser found, so one setting changed is one
  line changed and the comment stays in its column. That fixes the MCP path too.

  An edit that would break the config is validated in a scratch file first, so
  the original is never written and never needs rolling back. `view --effective`
  redacts every credential-bearing key: that view resolves `$VAR` references,
  and printing it whole would put a live secret on the terminal.

- ⏱️ **`--profile`: where the build's time actually goes** (GO-097). Every phase
  of a build passed through one seam that logged what it was about to do and
  measured nothing, so the only number ssg reported about its own work was a
  markdown-conversion counter. A site whose build had grown slow had nowhere to
  look; the answer lived in a blog post about one machine.

  `--profile` (or `profile: text`) prints the phases in the order they ran,
  summing to the total and including the steps after generation — images,
  archives, deployment — plus the counters the build already kept and the ten
  slowest pages. `--profile=json` also writes `build-profile.json` **beside the
  project, never into the output**: a build's timings are the project's
  business, not part of the site. `ssg profile page /url/` then answers for one
  page. `--profile-pprof=DIR` writes cpu.prof/heap.prof for `go tool pprof`.

  Measuring costs about 120 ns per page against a page that takes milliseconds
  to render, and changes no output byte — the golden corpora check it. The
  dependency tree `ssg profile page` would like to show is named as requiring
  the incremental build graph (GO-094) rather than invented.

- 🕸️ **`site_graph`: one model of the published site, for agents and tools**
  (GO-095, phase 1). The build computed every fact about the site — every
  page and its address, every taxonomy term, every redirect, every translation
  pair, every link on every page — and exposed them as four partial manifests
  grown one at a time (`routes.json`, `search-index.json`, `llms.txt`,
  `sitemap.xml`), each a different slice, each able to drift. The link checker
  parsed every output page and discarded the result once validated. An agent
  learning what the site contained scanned directories.

  `site_graph: true` publishes `site-graph.json`: pages, sections, taxonomies,
  links (page / asset / external), redirects and translations, stamped with
  the build's version and a content hash that ignores the clock. Above 10,000
  pages it shards to JSON Lines. `ssg mcp` gains a read-only **site** section
  — `site_pages`, `site_page`, `site_links`, `site_taxonomies`,
  `site_redirects` — answering from the last build and naming it.

  **The design decision that matters:** the graph is the superset and the old
  manifests are views of it. `routes.json` and `llms.txt` are now generated
  *from* the in-memory graph whether or not the artifact is written, and the
  golden corpora prove they did not change by a byte. The link checker and the
  graph share one parse of the output. What a page was rendered from stays out
  of the public file — the project's structure is not the site's content.
  Phases 2–3 (components, dependencies) wait on GO-093 and GO-094.

### Fixed
- 🖼️ **`marketing:` in a YAML config did not load** — a regression in 1.8.59's
  #264. `models.Marketing` carried json tags only (it had only ever been read
  from `metadata.json`), so the YAML decoder mapped its fields by lowercased
  name: `og_site_name` was reported as an unknown key and `og_image` was
  silently dropped. The feature shipped; the config path to it did not work.
  Caught by this project's own docs-site build one release later, which is
  one release too late — the tests set the struct directly and never loaded it
  through a file. Every field now carries `yaml` and `toml` tags matching the
  json names, and `marketing:` is loaded through all three formats in tests.

### Security
- 🔏 **`install.sh` verifies what it installs** (SEC-013). The one-liner
  downloaded a tarball and moved it into `/usr/local/bin` with `sudo` on the
  strength of nothing but the URL: no checksum, `set -e` alone, and `curl`
  without `--fail`, so a 404 page could be handed to `tar`. Every release has
  published `checksums.sha256` beside its binaries since the release workflow
  existed; the installer now fetches it and refuses on a mismatch **before**
  `sudo` is ever asked for. Also `set -euo pipefail`, HTTPS-only with an HTTP
  error treated as an error, and `install -m 0755` in place of `mv` + `chmod`.
  Tested live against v1.8.59, positive and negative.
- 🔎 **gosec runs in CI** (OPS-008). The Security Scan job ran govulncheck —
  known advisories in the dependency graph — and no static analysis of this
  project's own code, despite 54 `#nosec` annotations that only make sense
  under a scanner. gosec v2.29.0 now runs on every push with results as SARIF
  in the Security tab. `-no-fail` is deliberate for this release: the tree
  carries 12 reviewed findings, and turning the scanner on must not be the
  commit that turns CI red. Gating on a clean baseline is the follow-up.

### Changed
- 🧹 **Two audit findings about surface nobody used** (GO-044, GO-045).
  `MddbClient.Get` and its `GetRequest` are gone: no production call site ever
  reached them, and an interface that promises what nothing uses is a claim
  nobody checks. `engine.GoEngine` stays, with the reason written down — it is
  the reference implementation that keeps the Engine interface honest, and
  routing the default render path through it would re-render every existing
  site through a second code path for no behaviour anyone asked for. The
  "write-only" fields on `Category`, `MediaItem` and the MDDB wire types are
  theme-facing API and a faithful description of a server response
  respectively; both are now documented as such, in docs/TEMPLATES.md and in
  the types themselves, rather than removed.

- 🧱 **CI and packaging hygiene from the audit** (OPS-012, OPS-014, OPS-015,
  OPS-017, TEST-002): every CI job declares `permissions` explicitly rather
  than inheriting them; the runtime image builds its user, its working
  directory and its one runtime package in a single layer, with `/site`
  created owned by `ssg` instead of `chown -R`'d afterwards (6 `RUN` layers →
  4); the dev server in `docker-compose.yml` is published on the host's
  loopback only, where `"8888:8888"` had exposed it to the LAN; the example
  Cloudflare Pages workflow pins `actions/checkout` to a SHA, as an example to
  copy should; and the **96 % coverage floor is enforced** in CI rather than
  reported — computed the way `codecov.yml` computes it, without the generated
  protobuf. Codecov stays advisory.

## [1.8.59] - 2026-09-08

### Fixed
- ✂️ **`minify_html` deleted the host directives 1.8.57 told themes to emit**
  (#263). The minifier kept exactly one shape of comment — the conditional
  `<!--[if …]>` — so the `safeHTML` remedy #256 documented worked with
  minification off and silently did nothing with it on, which is how most
  production builds run. Not cosmetic: a page carrying a `mailto:` without
  `<!--email_off-->` has it rewritten by Cloudflare Email Obfuscation into a
  `/cdn-cgi/l/email-protection` link whose bare endpoint answers 404, reported
  by a crawl from every page of five sites carrying an address. Minification now
  follows the rule its own CSS and JS scanners follow — where it is unsure, keep
  the comment — with a default list covering conditional comments, `email_off`,
  SSI, ESI, Google and Yandex regions, plus `minify_html_keep_comments` for a
  host that invents another. An ordinary comment is still removed.
- 🖼️ **A site could not declare a default `og:image` without a WordPress
  migration** (#264). The site-wide fallback existed in `marketingSnippet` and
  was reachable only through the `metadata.json` an `ssg migrate` crawl writes,
  so a documentation site — where no page has a hero photograph and every page
  wants the project's card — had no way in. An Ahrefs crawl reported *Open Graph
  tags incomplete* on all 20 sampled pages of this project's own site. `marketing:`
  is a config block now, winning field by field over a migration's values (the
  precedence `title` already follows) and merging maps per key so one added
  token does not drop three found ones. `ssgtheme` emits `og:image` and
  `twitter:image` from the page's `featured_image` or that default, and drops
  `twitter:card` to `summary` when there is no image at all rather than claiming
  `summary_large_image` with nothing to show.
- 📏 **A derived excerpt could never pass ssg's own meta check** (#265).
  `ExcerptMaxRunes` was 200 while `defaultDescriptionMax` was 160, so the
  default path failed the default check on every page that wrote no `excerpt:`
  of its own — and the comment claiming 200 is "short enough that search engines
  do not truncate mid-thought" was simply false. Thirteen of eighteen pages on
  this project's documentation site were over, found by a third-party crawl
  rather than by the build. They are one number now: the generator's check
  imports the parser's constant, so they cannot drift apart again. Sites relying
  on derived excerpts get shorter meta descriptions and shorter card summaries;
  the golden corpora do not move, because their prose was already inside the
  window.

## [1.8.58] - 2026-09-08

### Added
- 🗺️ **Sub-sitemaps and a sitemap index** (`sitemaps:`, `sitemap_max_urls`).
  One `sitemap.xml` holding everything answers neither of the two questions a
  growing site asks. sitemaps.org caps a single file at **50,000 URLs** (and
  50 MB uncompressed), and a build over that limit used to write it anyway — a
  file every crawler rejects, with nothing said. And Search Console reports
  indexing coverage **per submitted sitemap**, so "how much of the blog is
  indexed" was unanswerable while the blog shared a file with everything else.

  Size needs no configuration: a set over the ceiling is split into numbered
  files and `sitemap.xml` becomes the `<sitemapindex>` naming them.
  `sitemap_max_urls` only lowers the ceiling, never raises it.

  Structure is declared, in the shape `feeds:` already uses:

  ```yaml
  sitemaps:
    - path: /sitemap-blog.xml
      source: blog
    - path: /sitemap-archives.xml
      include: [categories, tags, authors]
  ```

  Selection is a **partition**, not a set of views: a URL lands in the first
  spec that matches it, so nothing is listed twice, and whatever matches none is
  written to `sitemap-main.xml` rather than dropped. An unknown `include:` name
  fails the build instead of writing an empty file. `robots.txt` is unchanged —
  it points at `/sitemap.xml`, which is now the index, exactly as the protocol
  expects, so a site already submitted needs no resubmission.

  **A site that asks for none of this is untouched**: one file, no index, byte
  for byte what earlier releases wrote — which the golden corpora check on every
  build. Internally the sitemap is now assembled as entries and rendered once,
  rather than nine functions appending to one buffer; splitting and routing both
  need the set in hand before any of it is written.

### Fixed
- 🏷️ **`taxonomies: { tag: { sitemap: false } }` was accepted and silently
  ignored** (#259). `category`, `tag` and `series` are folded built-ins whose
  sitemap entries are written by the legacy loops, and only
  `writeTaxonomySitemap` consulted `def.Sitemap` — the one place that skips
  folded built-ins by design, to avoid listing them twice. So the check lived
  exactly where it could not reach them: the setting parsed, validated, and did
  nothing, while `archive: false` beside it worked. The cost was real: on a site
  whose theme marked its tag archives `noindex`, an Ahrefs crawl reported 23
  *noindex page in sitemap*, `sitemap: false` was the documented remedy, and
  because it was inert the archives were made indexable instead — a site changed
  to fit a setting that could not take effect. Both loops now ask the registry.
  `author` is driven outside it (#44) and is unchanged.
- 📚 **Series archives were written and linked but reached no sitemap at all**
  (#261). `category`, `tag` and `series` are folded built-ins, which the registry
  skips when writing the sitemap because they are meant to be listed by their own
  legacy loop — and series had no legacy loop to be skipped to. There was no
  `g.seriesSlugs` and nothing else named them, so the archive of every series a
  site publishes, linked from every post in it, was absent from the file the site
  uses to state its own structure. Same family as #228, #244 and #255, and the
  exact inverse of #259 above: there `sitemap: false` could not turn a built-in's
  entries off, here `sitemap: true` never turned them on. `generateSeries` now
  records what it wrote — only written archives, so a slug that cannot be formed
  or a URL an explicit page owns (GO-050) stays out — and the sitemap lists them,
  honouring `taxonomies: { series: { sitemap: … } }`. **This adds URLs to the
  sitemap of any site using series**, which is the intended change; the golden
  baselines move by exactly that one line.
- 📅 **A `static_sources` sitemap entry never got a `<lastmod>`** (#260, a
  regression in the #255 work shipped yesterday). The date was emitted only when
  `lastmod_from_git` was on **and** git could answer — a page in the same build
  keeps its date because it falls back to frontmatter `modified`, then `date`,
  and a copied document has no frontmatter to fall back to. So on a build where
  git says nothing, 16 of 18 entries carried a date and the verbatim document
  carried none. It now falls back to the file's own modification time, which is
  what the filesystem knows about a document with no frontmatter.

  **The build also says when git could not answer**, once per build. That
  silence is what cost the reporter an afternoon: the setting was on, the pages
  had dates, and nothing distinguished "git worked" from "git was never there".
  The commonest cause is not a broken repository but an invisible `git` — a
  strictly confined **snap** sees only its own rootfs, and this snap bundles
  `cwebp` and `avifenc` for exactly that reason but not `git`, so
  `lastmod_from_git` cannot reach a repository from the snap at all. Now
  documented in [docs/CONTENT.md](docs/CONTENT.md#dates).

## [1.8.57] - 2026-09-07

### Fixed
- ☁️ **`_routes.json` could be written with overlapping rules, which Cloudflare
  rejects at deploy time** (#252). The union of every worker's routes collapsed
  exact duplicates (GO-081) but not overlapping ones, so the arrangement
  `docs/WORKERS.md` recommends — a middleware worker beside route-owning workers
  — produced a site that could not be published at all: *"Overlapping rules
  found"*, after the upload, on a build that was green and passed every check.
  Saying less did not avoid it either, since a worker with no `routes_include`
  defaults to `/api/*`, exactly the value that overlaps. A rule already covered
  by a splat in the same list is now folded into it — `/api/contact` and
  `/api/consent/*` beside `/api/*` become `/api/*` — with `include` and
  `exclude` normalised separately, and the build says which rules were absorbed.
  It also spends fewer of the 100 rules Cloudflare allows. The generator writes
  this file itself, so it can simply not write an invalid one — the argument of
  #247, one step earlier.
- 🗺️ **A `static_sources` HTML document could never enter `sitemap.xml`**
  (#255). A copied root never becomes a `models.Page`, so no branch of
  `generateSitemap` could reach it. On schema-resume.org the hand-authored CV
  editor at `/editor/` — 17 internal inlinks, the most-linked page after the
  home page, in the nav of every page — was reported by an Ahrefs crawl as
  *indexable page not in sitemap*. This is the inverse of #244: there the
  document was rendered and belonged to no collection, here it is a real
  document the generator never rendered. A `static_sources` entry now takes
  `sitemap: true` (and an optional `priority`), since the site already declares
  the file and the generator cannot tell a document from an asset by looking. A
  directory entry resolves to the `index.html` at its root; a non-document is a
  warning rather than a sitemap line; `noindex` still keeps a document out; and
  `lastmod_from_git` reads the **source** file's history.

### Added
- 🔢 **`int` and `float` template helpers** (#253). Every shortcode attribute
  arrives as a string, and the helpers that would consume one want a number:
  `first`/`limit`/`offset` take an int, `filter "rating" "ge"` compares
  numerically. There was nothing in between — `add 0 .Attrs.limit` failed with
  *both arguments must be numbers* — so a shortcode could take a numeric option
  only by hardcoding it or writing a bounded `if eq $s "1"` chain. `int` returns
  an `int` rather than an int64 precisely so `first (int .Attrs.limit)` works;
  a value that is not a number is a template error, never a silent 0. `add`,
  `sub`, `mul` and `div` now accept a numeric string directly as well, so the
  arithmetic set works on attributes without conversion.
- 🧩 **Shortcodes can read the site's data, call theme partials and use the
  collection helpers** (#254). A shortcode was parsed as a set of one file and
  executed against itself, which made the one thing a shortcode is for —
  placing a data-driven block where the author wants it — impossible: no `data/`
  files, `{{ template "card" }}` failing with *no such template*, and no
  `filter`/`sort`/`first`. Three changes, one theme: `.SiteData` and
  `.ExternalData` join `.Vars` in scope (all three are site-wide, which is the
  reasoning by which `.Vars` was already there); each shortcode is parsed into a
  private copy of the theme's namespace, so every partial is reachable and a
  `{{ define }}` in a shortcode cannot change what a page renders; and the
  collection helpers are admitted, the reason for excluding them having expired.
  `.Page`, `.Site` and `.Posts` stay out, unchanged. **`.SiteData`, not
  `.Data`**: inside a shortcode `.Data` has always meant the `shortcodes:`
  entry's own `data:` map, and repointing it would break every theme using it.

### Documentation
- ✂️ **HTML comments are stripped by the template engine** (#256). `html/template`
  removes comments while parsing — long-standing and reasonable, and silent — so
  a theme could not emit one and every comment-based host directive vanished
  with it: Cloudflare's `<!--email_off-->`, SSI/ESI markers, CDN and
  tag-manager markers. On a specification site that meant every example address
  in the JSON samples served as the literal text `[email protected]`, and six
  pages linking to a 404 under `/cdn-cgi/l/`. The mechanism was always there —
  `{{ "<!--email_off-->" | safeHTML }}` — but nothing connected "my comment
  disappeared" to "the engine removed it". Now written down in
  [docs/TEMPLATES.md](docs/TEMPLATES.md) beside the partials notes and in the
  `safeHTML` entry of
  [docs/TEMPLATE_HELPERS.md](docs/TEMPLATE_HELPERS.md).

### Changed
- ⬆️ **Dependency bumps**: `goldmark` 1.8.5 → 1.8.6, `modernc.org/sqlite`
  1.57.0 → 1.58.0, and `docker/setup-qemu-action` to its current v4 digest.

## [1.8.56] - 2026-09-06

### Fixed
- 🗺️ **The post listing was never in `sitemap.xml`** (#244). `generateSitemap`
  wrote the home page, pages, posts and every archive — but not the listing
  itself, which belongs to none of those collections and is written by
  `generateIndex`. On a site using `posts_page`, `/blog/` is a real rendered
  document with its own title and pagination, the hub every post links back to,
  and it was absent from the one file the site uses to state its own structure.
  Found on a production site via an Ahrefs crawl: *indexable page not in
  sitemap*, with 21 internal inlinks — the most-linked page after the home page.
  The listing is now named at priority 0.9, first page only (the paginated tail
  is left out on purpose), honouring `noindex` like every other document. On the
  site root nothing changes: the front-page entry already covered it, which is
  why this went unnoticed until a site moved its listing off the root.
- 🏷️ **Category id 1 was assumed to be "Uncategorized", so a real category
  there vanished from the sitemap and got no feed** (#243). Three places — the
  sitemap, the per-category Atom feeds and `HasValidCategories` — restated
  `id == 1` as "skip this", a convention that lives in WordPress's database and
  not in exported data. On a production migration id 1 was *Air Conditioning*,
  carrying two of the site's three posts: the archive was rendered and linked
  from every post in it, and crawlers reached it with nothing in the sitemap
  pointing there. This is the inverse of #228 and fails just as silently — green
  build, clean `check_links`. The catch-all term now names itself: one rule, in
  `models.IsCatchAllCategory`, matching slug or name against `uncategorized`,
  `bez-kategorii` and their translations, asked by all four call sites (the
  `isValidCategory` helper restated it too) so they cannot drift apart again.
- 📰 **Per-category Atom feeds were written at `/category/<slug>/`, ignoring
  where the archive actually lives** (#246). The feed path was derived from the
  slug while the archive is written at `models.CategoryArchivePath` — so a
  category served away from `/category/` by its own `link:` (#143) and a nested
  one (#138) each got a feed file in a directory holding no archive, whose
  `<link>` named a URL the archive does not live at. The feeds now read the
  record of what `generateCategories` wrote, the same source the sitemap has
  consumed since #228, so the feed sits beside its archive wherever that is. A
  term whose archive was suppressed (GO-050) or failed to render no longer gets
  a feed either — the rule the taxonomy registry already applies to every
  non-folded taxonomy.
- 🔗 **Archive templates had no canonical, so themes shipped
  `<link rel="canonical" href=""/>` on every archive** (#245). Pages and posts
  carry `.CanonicalURL`; `archiveData` — shared by category, tag, author, series,
  date and custom-taxonomy views — carried no canonical and no helper produced
  one. A theme reaching for the name it already uses elsewhere got a missing map
  key, which Go templates resolve to empty rather than failing: on one migrated
  site all ten archives shipped an empty canonical, plus empty `og:url` and
  `twitter:url`, to production. Archives now carry `.CanonicalURL`, built from
  the path the archive was actually written to — which is the only thing that
  survives a category served away from `/category/` by its own `link:` (#143)
  and a nested category at `/category/<parent>/<child>/` (#138), the two shapes a
  template cannot reconstruct from `.Category.Slug`. Page 2 canonicalises to
  itself rather than claiming to be page 1.

### Added
- 🔍 **Every build reports an empty canonical** (#247). `<link rel="canonical"
  href=""/>`, and an empty `og:url` or `twitter:url` beside it, is wrong for
  every site and was reported by nothing: the build succeeds, `check_links` is
  clean — there is no link to follow — and `check_meta` looks at the title and
  the description. It is how #245 stayed invisible until a third-party crawl of a
  live site was read by hand, weeks later. The finished HTML of every rendered
  document is now checked as it is written, whichever template engine produced
  it, and the build names the files:

  ```text
     ⚠️  10 page(s) name their own URL with an empty value
        category/air-conditioning/index.html → <link rel="canonical">, og:url
  ```

  No mode and no configuration to turn it on: a canonical that *disagrees* with
  the permalink needs judgement and stays behind `sitemap_prune_canonical`, an
  empty one needs none. It stays a warning — the site is publishable, and a build
  that refused to finish over a theme bug would be worked around rather than
  fixed.
- ✍️ **`authorURL`** template helper (#245). The author archive is driven outside
  the taxonomy registry (#44), so `termURL` cannot name it and a byline had to
  hardcode `/author/<slug>/` and guess the slug rule — which is how an author
  archive ended up an orphan on a live site: published, in the sitemap, linked
  from nowhere. `authorURL` applies the generator's own slug rule and accepts
  what a template actually holds: the author id a post carries, the post itself,
  an author record or a display name.

### Changed
- 🐹 **Go 1.27.1** (from 1.27.0) across the `go` directive, CI and the
  `golang:1.27.1-alpine` build image, digest-pinned as before.
- ⬆️ **Dependency bumps**: `quic-go` 0.61.0 → 0.62.0, `grpc` 1.83.1 → 1.83.2,
  `mustache` 1.4.0 → 1.4.2, and `softprops/action-gh-release` v3.0.2 → v3.0.3.
  `kr/pretty` is held at 0.3.1: `go mod tidy` would have selected 0.3.0 through
  quic-go's new test dependency, and a bump that quietly downgrades something
  else is not a bump.

### Deprecated
- `models.Page.HasValidCategories()` now reports plain membership and is
  deprecated in favour of `HasCategoriesOtherThanCatchAll(cats)`, which resolves
  the ids it is judging. Without the site's category table there is nothing for
  the old method to recognise the catch-all term by, and the id it used to guess
  from was the bug in #243. The `hasValidCategories` template helper already
  resolves them, so themes need no change.

## [1.8.55] - 2026-09-02

### Fixed
- 🏠 **A query-only link ("/?cpt=123") claimed the site root and overwrote the
  front page** (#234). A WordPress export can address a custom-type entry
  entirely in the query string; taking that link's empty path at face value
  resolved it to the root, and on a real migration two gallery entries rendered
  over the home document — the build finished green, reported the right front
  page, and shipped a site leading with a stray gallery. Two repairs: a link
  whose meaning is all query names a dynamic address a static build cannot
  serve, so the page now falls back to its slug-derived path instead of
  claiming the root; and the root may now be written only by the page the
  front-page report names — a second `link: "/"` claimant is skipped with a
  warning instead of winning by render order. GO-023 guarded posts against
  this; #129 necessarily removed the page-side guard so a page could BE the
  front page, and this restores it one page narrower.
- 👀 **`--watch` ignored `static_dir`, so editing a stylesheet or a picture
  rebuilt nothing** (#235). The watcher covered content, templates, data and
  `content_sources` — not the static roots, which are where the files somebody
  edits most often while watching live actually live, and since 1.8.51 also
  where the MCP media tools write. The edit then appeared alongside the next
  unrelated template change, which was worse than failing plainly. `static_dir`
  and every `static_sources` root are now watched.

### Changed
- 💸 **CI builds each release binary once, not four times** (#232). The
  eleven-target Build Binaries matrix ran on every PR and every push to main,
  compiling dev-versioned binaries nobody publishes — four full matrix runs per
  release cycle before the one that ships — and the DEB and RPM jobs then
  recompiled the linux targets a third and fourth time at the tag. Now: the
  matrix runs on tags only; a PR gets a cross-compile check instead (one cached
  `go build` per GOOS, seconds, no artifacts); DEB and RPM download the build
  job's artifacts, which also makes the packaged binaries provably the same
  bytes as the released tarballs; and the Docker image rebuilds on a PR only
  when the image definition itself changes — code changes are already compiled
  and tested by CI. Roughly 50 of ~65 compile jobs per release cycle gone, and
  most of the cost of an ordinary PR with them.

## [1.8.54] - 2026-09-01

### Fixed
- 🗺️ **`sitemap.xml` advertised category archives the build never wrote** (#228).
  The renderer creates an archive only for a category that has posts, but the
  sitemap iterated the declared metadata — so a term nobody posted in got an
  entry that 404s, and a term served away from `/category/` by its own link
  (#143) was named at the default path its archive does not live at. Found live
  on a production site as *4XX page in sitemap*, critical. The sitemap now
  consumes a record of what `generateCategories` actually wrote — a term with
  no posts, a suppressed archive (GO-050) or a failed render never enters it,
  and a linked term is named at the path it serves. Tags and authors were
  already safe: their sitemap source only ever contained rendered archives.
- 🔗 **`check_links` never validated absolute own-domain URLs — so broken
  canonicals sailed through strict builds** (#229). A canonical is always
  absolute, and the checker exempted everything starting `http(s)://` as
  external — exactly the reference class three production sites shipped broken,
  after a theme hardcoded `/category/<slug>/` into a template that also renders
  tag and author archives. An absolute URL on the site's own domain is now
  rewritten to its path form and validated like any relative link; foreign
  hosts stay exempt and the checker still never touches the network.
  **Deliberate behaviour change:** a strict build that silently carried such a
  reference now fails — every one it reports is a dead link crawlers were
  already hitting.
- 📖 **The install guide never mentioned WSL, where the snap can fail to start.**
  The snap is strictly confined, so snapd must build a private mount namespace
  for it — which WSL's kernel does not always permit, most often right after a
  `snap refresh` leaves the previous revision's namespace behind. The failure
  reads `cannot preserve mount namespace … Invalid argument`, comes from snapd
  before ssg runs at all, and gives no hint that the packaging is the problem.
  [docs/INSTALL.md](docs/INSTALL.md) now names the symptom, gives the commands
  that clear a stale namespace, notes that snapd needs `systemd=true` in
  `/etc/wsl.conf`, and points WSL users at the DEB, which has none of these
  moving parts.

## [1.8.53] - 2026-09-01

### Added
- 🧭 **`webmcp: true` — the built site declares its own tools to a browser agent**
  (#224). A static site already knows its index, its taxonomy and its canonical
  URLs at build time, and until now threw that away: an agent opening the
  published site had to infer all of it from HTML. With this on, every rendered
  document — posts, pages, archives, taxonomy listings, the home page and
  `404.html` — registers four tools through the browser's `navigator.modelContext`
  API: `searchPosts`, `listByTag`, `getDocument` and `navigate`. `navigate`
  refuses any URL the site did not publish, so an agent can move a reader around
  this site and nowhere else. The tools answer from `search-index.json`, so the
  switch turns `search_index` on rather than shipping four tools that throw on
  first call; with `i18n` on, each page reads the index in its own language.
  **This is not `ssg mcp`** — that serves the author's assistant and writes
  files, this is a property of the output serving the visitor's agent.
  WebMCP is a W3C Community Group Draft, so the feature is off by default, the
  script feature-detects and does nothing where the API is absent, the index is
  fetched on first tool call rather than at page load, and a theme shipping its
  own registration keeps it. A site that does not ask for it is unchanged byte
  for byte. `--webmcp`, documented in [docs/AI-AGENTS.md](docs/AI-AGENTS.md).

### Fixed
- 📝 **The comment on `protocolVersion` described a server that no longer exists.**
  It still claimed `2026-07-28` was deliberately unimplemented and pointed at
  #174 as open work; #174 shipped in 1.8.45 and the server has spoken both eras
  since. The constant is unchanged and correct — it is the initialize-era
  fallback for a client that names no version — but the reasoning around it now
  says so, and points at `supportedVersions` in `modern.go` for the full list.

## [1.8.52] - 2026-08-27

### Added
- 🚦 **`ssg new worker rate-limit` — a request budget for the deployed Functions**
  (#220). Every template that writes something — `contact-form` sends email,
  `comments` accepts writes, `cookie-consent` logs — is a public,
  unauthenticated endpoint, and nothing bounded how often it could be called.
  Turnstile raises the cost of abuse without capping it: a solved token can be
  replayed inside its validity window, and Turnstile is optional anyway.
  `rate_limit` in `.ssg.yaml` only ever covered the built-in preview server.

  It ships as `functions/_middleware.ts`, so it wraps whatever else is in the
  project, including routes added later, without either side knowing about the
  other. The default backend is the Workers Rate Limiting binding — exact, free,
  nothing to provision. KV is a documented fallback rather than an equal option:
  it is eventually consistent, so a burst arriving at several points of presence
  at once can overshoot the cap, which is precisely the shape a spam run takes.

  Three decisions the report asked to have pinned down, and each is now asserted
  by a test rather than left to be rediscovered:

  - **Fail open by default.** Losing a real enquiry costs more than letting one
    extra message through — but that is wrong for anything moving money, so
    `RATE_LIMIT_FAIL = "closed"` exists and the choice is per project.
  - **A rejected request is not counted.** Otherwise a bot locks a real visitor
    out of a shared address indefinitely, and `cf-connecting-ip` buckets a whole
    office or CGNAT together, so shared addresses are the normal case.
  - **The `429` carries `Retry-After` and `Cache-Control: no-store`** — the first
    so a well-behaved client backs off, the second because a cached 429 would
    answer somebody else's request.

  With no backend bound it is a no-op: an unconfigured project behaves exactly as
  it did, because a limiter that turns visitors away for want of configuration is
  worse than no limiter.

### Fixed
- 🎨 **`minify_css` no longer changes what a selector means** (#222). It stripped
  whitespace on both sides of every `:`, and a space *before* a colon is the
  descendant combinator: `.prose :where(p)` — a paragraph inside `.prose` —
  became `.prose:where(p)`, an element that is both, which is nothing.

  The rules still parsed, so nothing errored and nothing warned; the styling was
  simply gone. A Tailwind stylesheet using `@tailwindcss/typography` emits its
  whole ruleset as `.prose :where(…)`, so after minification `prose` styled
  nothing at all and the page rendered as unstyled running text — which is why
  it took a while to notice. `.panel :hover` had it worse than most: it silently
  became `.panel:hover`, styling the panel instead of its descendants.

  Only the space *after* a colon is removed now, which is where the compression
  was anyway — declarations are written `color: red`, not `color :red`. The
  source-map path was never affected: it only collapses runs of whitespace.
- 🗂️ **The media tools can see a migrated site's pictures** (#218). They shipped
  knowing one root, `static/` — the theme's own, and usually near-empty on the
  sites they were built for. Everything an export brings across lives under the
  content source and is published at `/media/…`, so on a migrated site
  `media_list` said "nothing" while the site served hundreds of images, and
  `media_replace /media/images/team.jpg` said "not there" — the one call that
  answers "change the picture on the about page" without touching content.

  Media are now addressed **the way the site serves them**, across every root the
  build publishes verbatim: the static directory, each `static_sources` entry,
  and the content source's `media/`. The owner does not know a picture is stored
  under a content source; they know it is `/media/images/team.jpg`.

  A new file goes to the root serving the prefix it was addressed under, so an
  upload to `/media/…` lands beside the site's other pictures instead of starting
  a second media tree in `static/`. The longest prefix wins, because every root
  is under `/` and a first-match search would send every `/media/` upload to the
  theme's directory. Project-relative paths still work; a path under no
  publishing root is refused and told where media live, rather than being
  silently resolved into the first root that could hold it.

  The reference check that guards `media_delete` used to derive the served path
  by chopping the first segment — right for `static/`, wrong for a content
  source, so a `/media/` picture three pages used looked unreferenced. It now
  asks the root that holds the file.
- 🗺️ **A front page is listed once in `sitemap.xml`** (#219). A document claiming
  the root with `link: "/"` appeared twice — once as the generated front-page
  entry at `priority 1.0`, once as an ordinary page at `0.8` — so the sitemap
  contradicted itself about the site's most important URL. The guard against this
  keyed on the page's *slug*, which is why `link: "/"` walked past it; it now
  keys on the address, which covers every way a document can come to be the front
  page. The `sitemap: "no"` workaround is no longer needed, and still means what
  it says.

## [1.8.51] - 2026-08-25

### Added
- 🖼️ **`media_*` — the pictures a site serves, changeable over MCP** (#214).
  "Change the picture on the about page" is the most ordinary request after "fix
  this text", and the answer was that the assistant could not: the content tools
  handle Markdown, `designer_write` is text, and nothing touched a file. A hosted
  setup putting `ssg mcp` behind a token had no way to add uploads without a side
  channel, which would break the property that every change goes through the same
  audited tools.

  `media_list`, `media_upload`, `media_replace` and `media_delete`, from base64
  bytes or a URL the server downloads. Both roles get them, because a photograph
  is neither purely presentation nor purely content. `media_replace` keeps the
  path, so every page using an image changes at once with no content edits.

  Three rules, each of them a mistake already made once here:

  - **The bytes decide, not the name.** A shell script called `photo.png` is
    refused. That is SEC-013, which the AVIF pass forgot a release later (#198).
  - **A URL is fetched through the guard external sources use**, which resolves
    the host itself and refuses private and loopback addresses, so DNS changing
    between check and connection cannot reach one either. A server that downloads
    whatever it is told to is a proxy into the network it runs on.
    `mcp.media_allow_private` opts in, off by default.
  - **A referenced file cannot be deleted**, and the refusal names the pages that
    point at it. A broken image is worse than an unused file.

  JPEG, PNG, GIF and WebP only — the formats the image pipeline can process, so
  an upload is a file the build can resize, convert and check. SVG is
  deliberately outside that set: it is XML that can carry script, served from the
  site's own origin, and "it is an image" is the reasoning that makes it
  dangerous.
- 🏷️ **The site's name and description are settable over MCP** (#212).
  `designer_config_read` listed only rendering switches, so asking an assistant
  to change the site title dead-ended: the only MCP-reachable answer was
  hardcoding the string into every template, duplicating it across four files.

  `title` and `description` join the writable set. The boundary is unchanged and
  the test for it is not "is this about rendering" but: does the key carry a
  secret, move the deployment, change what the server does, or change what a URL
  is? The site's own name fails all four. `language` and `author` were suggested
  alongside and are deliberately absent — neither exists as a top-level key, and
  `default_language`, which does, drives i18n and URL prefixes, so the same rule
  refuses it.

  **The scaffold theme now reads `.Site.Title`.** Making a key settable achieves
  nothing if no default theme reads it: before this, `title` wrote cleanly into
  the config and changed nothing on the page — the same trap as the `base.html`
  of #208, which looked authoritative and did nothing. The `<title>`, meta
  description, hero heading and logo are the site's name; the canonical URL and
  the copyright line keep the host, because that is what they are. With no
  `title` configured the domain stands in, so an existing site is unchanged.

  The bundled `simple` theme had the same gap and is fixed with it (#213). That
  was filed as a separate job on the assumption it would move the golden
  baseline — the corpora build with `simple` — but they configure no site name,
  so the fallback renders the domain and all four corpora are byte-identical.
  Checking beat assuming.

### Changed
- 🧱 **`simple` stopped repeating its whole document four times** (#216). Each of
  the four page templates carried a complete `<!DOCTYPE>`…`</html>` — the same
  head, header, nav and footer — so changing the footer meant changing it in
  four files, and changing three of them was a silent inconsistency. The same
  shape as the scaffold's orphaned `base.html` in #208, minus the file that
  looked authoritative.

  The skeleton now lives once in `partials.html` as `site-open` / `site-close`,
  and each page template wraps its own `<main>` in it. Go templates cannot
  dispatch `{{template}}` on a computed name, so this is a skeleton the pages
  wrap themselves in rather than a base they extend — which is why the original
  `base.html` could never have worked.

  **The output is byte-identical.** Not "the tests still pass": the corpus was
  built before and after and compared file by file, and the one difference the
  first attempt produced — a stray blank line at a seam — was fixed rather than
  recorded as a new baseline. A restructure that changes no output is the only
  kind that needs no argument.

  311 lines became 237, and the duplication SonarCloud was failing the gate on
  is gone rather than excluded from measurement.

  The scaffold theme had the same shape and gets the same treatment: it now
  writes a `partials.html` holding the skeleton, which also answers what #208
  left open. That issue removed a `base.html` nothing included, on the grounds
  that making the four templates extend it would be a different theme — the
  pattern that actually works in Go templates, a skeleton pages wrap themselves
  in, is what was missing then.

### Fixed
- 🔗 **The scaffold's post canonical pointed at a URL that does not exist**
  (#217). It built the link by hand — `https://{{.Domain}}/{{.Post.Slug}}/` —
  while a post renders wherever `post_url_format` says, and the default is
  dated. So a scaffolded site published `output/2024/01/02/post/index.html`
  declaring its canonical to be `https://example.com/post/`: every post telling
  search engines the authoritative copy of itself lives at a 404. Worse than no
  canonical, which at least leaves the crawler with the URL it fetched.

  It survived because `page.html` had the same hand-built shape and happens to
  agree with how pages are addressed — it was wrong in one of the two places,
  and the wrong one is the one with dates in it. Both now call
  `GetCanonical`, which is what the bundled theme has always used, and an
  explicit `.Canonical` still wins.

  Found by diffing the rendered output before and after the restructure above,
  not by reading the templates.
- 🇬🇧 **`simple`, the theme `ssg init` writes, is in English** (#213). It shipped
  Polish copy — `Strona główna`, `Witamy na stronie`, `Najnowsze wpisy`,
  `Czytaj więcej` — and declared `<html lang="pl">` outright, so a fresh
  `ssg init` anywhere produced a site that greeted visitors in Polish and told
  screen readers it was Polish, whatever language it was actually in. It is
  presented as the neutral default; now it reads as one.

  The language attribute follows the document, as the scaffold's has since #208,
  rather than being hardcoded in the other direction.

  **This moves the golden baseline**, because the strings are in the output —
  the only such change in this release. The recorded manifests are updated in
  the same commit, and the diff was read before it was recorded: every line of
  it is one of the seven translated phrases or the language attribute, across
  nine files and nothing else.

## [1.8.50] - 2026-08-25

### Added
- 📂 **`flat_posts`, and a build that names what it skips** (#211). A Markdown
  file directly in `posts/` is not loaded — documented in
  [CONTENT.md](docs/CONTENT.md), and true since forever — but the build said
  nothing about it, so a skipped post was indistinguishable from a frontmatter
  problem. Pages at the top level of `pages/` load fine, which is what makes it
  look like one: the reporter bisected `id`, `link`, date quoting and category
  shapes before finding the folder depth was the whole difference.

  Worse, **`ssg init` scaffolded its example post exactly there**, so every
  fresh site began with a post its own build ignored, and a hosted "create a
  site" flow built on `ssg init` produced sites whose blog was empty.

  Two halves, both fixed. `flat_posts: true` loads them where they are — off by
  default, because those files have always been skipped and loading one unasked
  would publish a page nobody asked to publish, which is worse than the bug.
  With it off the build names the files and both remedies. And `ssg init` now
  writes the key into the config it scaffolds, so a fresh site builds with the
  post it was given.

  The switch changes where the loader looks, not what it publishes: the
  `status: publish` gate is unchanged, so the only files that can appear are
  ones that already asked to be published.
- 🧭 **`designer_find` uses the vectors it was given** (#207). The MDDB backend
  only ever asked `/v1/fts`, so a collection carrying embeddings was searched
  lexically anyway: "how the navigation looks on phones" found nothing unless
  those words appeared in the code — which is the one class of question the
  backend gets configured for, since identifiers and colours are already
  answered by the local scan. The vectors were computed and never consulted.

  It now asks `/v1/hybrid-search` for **which** documents matter and `/v1/fts`
  for **where**. Two calls per query, deliberately: hybrid results carry no
  highlights and no line ranges at all, so switching to them alone would have
  undone #203 one release later — every hit back to a real file beside no
  location, with nothing for an anchored edit to anchor to.

  A document the vectors ranked but the keywords did not match is reported with
  its line marked unknown rather than guessed. A collection without embeddings
  declines once, is remembered, and behaves exactly as before. If the keyword
  half fails while hybrid succeeded, the ranking is still returned without
  positions; only both halves failing is an error.

### Fixed
- 🚦 **The generated 404 speaks the site's language** (#209). It always said
  `404 — page not found` under `lang="en"`, so a Polish site served an English
  404 to real visitors — and on a static host that page answers every dead URL,
  which after a migration is what every old link produces.

  The attribute was never the bug: `lang` describes the language of the content,
  and the content was English, so printing `pl` over it would have made a screen
  reader switch voice for words that had not changed. The copy is what was
  wrong, so it now comes from the i18n catalog (`not_found.title`,
  `not_found.body` with a `{{site}}` placeholder, `not_found.home`) and the page
  is labelled with whichever language it actually used.

  All three keys or none: a page with two translated lines, one English one and
  `lang="pl"` is worse than a wholly English page, because the mislabelled part
  is exactly the part a screen reader gets wrong. A site with no catalog is
  unchanged and says nothing about it — a warning per string, on every build,
  about copy the author never wrote would be noise.
- 🌍 **The scaffold theme declares the document's own language** (#208). It
  hardcoded `<html lang="en">` in five places, so a migrated Polish site told
  browsers, screen readers and search engines it was English — however clearly
  its own export said otherwise, with `lang: pl` on every document. It now
  prints the page's language, falling back to the site default and to `en` only
  when nothing says otherwise.

  The front page needed a fix of its own: it renders from an anonymous struct
  rather than the page map, so `{{.Lang}}` there is not an empty value but
  `can't evaluate field Lang` — a hard error on the most linked document the
  site has. Same surface as #186, a week apart. The regression test is a full
  Polish build that checks every rendered document, and it fails with exactly
  that error without the fix.

  The generated `404.html` is deliberately left in English and tracked as #209:
  its copy is English, so declaring another language over it would mislead a
  screen reader rather than help it. That one needs translated strings, not an
  attribute.
- 🪤 **The scaffold no longer writes a `base.html` nothing includes** (#208).
  `page.html`, `post.html`, `index.html` and `category.html` each carry their
  own `<!DOCTYPE>`…`</html>`, and nothing referenced `base.html` — its
  `{{template "content"}}` named blocks none of them define, so it could not
  have rendered even on purpose. What it did do was read as *the layout*: an
  editor changes the footer there, nothing happens, and the real footer is in
  four other files. An MCP agent edited it twice before anyone noticed.

  Removed rather than repaired: making the four extend it would be a different
  theme, and the scaffold's job is to be replaced. A file that cannot work and
  looks authoritative is worse than a missing one.

## [1.8.49] - 2026-08-24

### Fixed
- ✂️ **A line is no longer treated as a unit of size** (#204, #205). `designer_find`
  and `designer_edit` reported context by line — the matched lines, the changed
  line, a few either side. On a minified stylesheet a line *is* the file, so
  three colour changes across two minified files cost 40–50k tokens: the exact
  cost the anchored edit was built to remove, back through a side door. Migrated
  themes are where this lands, since many WordPress sites ship their CSS and JS
  already minified and a migration keeps what it fetched.

  A match on a line longer than 400 characters now comes back as a window of
  ±160 characters with a column range — `static/css/site.css:1:9834-9859` — so a
  one-line file yields a one-line answer of a few hundred bytes and an anchored
  edit still has an exact target. Whatever is omitted is stated, and every
  fragment is capped whatever produced it. Lines stay the right unit for source
  that has lines: the switch keys on the length of the line in hand, not on the
  file's name, so a hand-written stylesheet with one enormous selector list is
  treated the same and a minified file with short lines is not punished for what
  it is called.

  The window snaps to rune boundaries in both directions. Slicing UTF-8 at an
  offset that is not a boundary is how a tool corrupts text instead of trimming
  it — the same mistake as #199, one week apart, in unrelated code.
- 🔑 **The MDDB API key goes in the header MDDB reads it from** (#202). ssg sent
  it as `Authorization: Bearer`, and MDDB's HTTP middleware takes whatever
  follows `Bearer ` and validates it as a JWT — the `X-API-Key` path is reached
  only when there is no bearer value at all. So a correct key was parsed as a
  token, refused, and came back as `401 invalid token`, which sends the reader
  off to check a key that was right all along.

  Every request from `ssg mddb push-theme` and from `designer_find`'s MDDB
  backend failed this way. The feature could not work with an API key at all.
  A credential shaped like a JWT still travels as a bearer token, so the
  long-lived-JWT workaround people reached for keeps working.

  The test that should have caught this asserted `Bearer test-api-key` — the bug
  written down as a requirement — against a fake that ignored auth entirely. The
  fake now refuses what MDDB refuses, so a credential in the wrong header fails a
  test the way it fails a deployment.
- 📍 **`designer_find`'s MDDB backend reports where the match is** (#203). It
  printed lines 1–5 of the document: a real file beside a made-up location, which
  is worse than the local scan it was meant to improve on, because the agent's
  next step is an anchored edit and there was nothing to anchor to. It now asks
  for highlights and reports each one's own line range, so a document matching in
  two places gives two loci. Against a server predating MDDB 2.12.0's line ranges
  it says the line is unknown rather than inventing one.

### Added
- 🔓 **`mddb.allow_http` / `mcp.search.mddb_allow_http`** (#201). An API key was
  refused over plaintext `http://` to anything but loopback — right on the
  internet, blind on a private network, where `http://mddb:11023` is the same
  trust boundary as loopback spelled with a service name. The only escape was a
  private CA mounted into every container that runs ssg, plus `SSL_CERT_FILE` in
  each environment: an hour of certificate ceremony to encrypt a link between two
  processes on one host. The same opt-in `external_sources` already take, off by
  default, and the refusal now names the setting that would change it.

## [1.8.48] - 2026-08-24

### Added
- 🔔 **`ssg self-update-check`, and a build that says what built it** (#193).

  Two gaps that compounded. A build's first line was `🔄 Loading content...` and
  nothing in the output named the version, so a CI log from last month gave no
  way to tell whether the binary changed or the site did. And there was no way
  to learn a newer release existed short of visiting the releases page — across
  six install methods, so "am I current?" had six different answers and you had
  to know which one was yours.

  Every build now opens with `🧱 ssg 1.8.48` (silent under `--quiet`), and:

  ```
  $ ssg self-update-check
  🧱 ssg 1.8.30 (installed via snap)
  🆕 A newer release is out: 1.8.48 (you have 1.8.30)
     https://github.com/spagu/ssg/releases/tag/v1.8.48

     Upgrade with:
       sudo snap refresh static-site-generator
  ```

  The command is the one for *your* install, worked out from where the running
  executable actually sits rather than from the operating system: a Homebrew ssg
  on Linux is still Homebrew's, a snap is detected by the executable living under
  `$SNAP` (the variable alone proves nothing — it is exported to every process a
  snap starts), and a binary copied into `/usr/bin` by hand is nobody's to
  upgrade, so that one is sent to the releases page rather than handed an `apt`
  command that would not move it.

  What it deliberately does not do: **it never updates anything** — rewriting
  your own binary asks for more trust than a static site generator should — and
  **it never runs on its own**. A build makes no network request; a generator
  that phones home on every run is slow, breaks air-gapped and CI environments,
  and reports on something nobody asked about. Exit 0 whether or not an update
  exists, so it is safe in a script; exit 1 only when the check could not be made.

  A version that does not parse — `dev`, a source build — compares as older than
  any release, so such a build is told what the newest release is rather than
  being declared current. A version *ahead* of the newest release is told so and
  left alone.
- 🧪 **Fuzz targets for the parsers that read bytes ssg did not write** —
  `orientationFromTIFF`, `stripJPEG`, `sanitizeHTML` and `verbatimSpans`. All
  four run over content a migration pulled from someone else's server, so
  malformed input is the normal case rather than a hypothetical, and a panic in
  a build is a build that stops on a file the operator cannot easily remove from
  somebody else's export. The image parsers survived ~105 million executions
  between them without a finding; the sanitiser did not — see below. CI runs a
  short fuzz pass on every push so the corpus keeps growing.
- ✅ **`ssg mddb push-theme` validates before it writes** (#192). The render side
  already recognises a Go-stringified structure and names the document and the
  field; the producer side was silent, so a bad value was stored successfully and
  surfaced at the *next* render — another machine, possibly weeks later, naming a
  document whose author had moved on. MDDB 2.12.0 added the same lint to
  `/v1/validate`, and ssg now asks before storing. A warning is reported, never
  fatal — MDDB does not fail validation on one either, because
  `map[answer:… question:…]` is a valid string. `mcp.search.mddb_validate: false` or
  `--no-validate` opts a large batch out of the extra round trip, and a server
  older than 2.12.0 is detected once and skipped silently rather than complained
  about per document.

### Security
- 🔤 **The sanitiser no longer rewrites bytes it has no opinion about** (#199),
  found by its own new fuzz target in under a second. A file that is not valid
  UTF-8 — a Latin-1 export, a truncated sequence, a byte a scraper mangled — came
  out with every offending byte replaced by U+FFFD, **while reporting zero
  removals**: `caf\xe9` became `caf` plus a replacement character, and the build
  said it had cleaned nothing. Ranging a string yields `RuneError` for each
  invalid byte, and writing that rune back substitutes three bytes for one.
  Encoding belongs to `output_encoding`; this function removes invisible
  characters and nothing else, so an invalid byte now passes through untouched.

  The same root caused a worse defect in `verbatimSpans`, which lowercased the
  document with `strings.ToLower` to find tags — also substituting U+FFFD, so
  every offset it found was computed in a string of a different length from the
  one those offsets are used against. `<pre \x88</pre>` (12 bytes) produced a
  protected span of `[0,14)`, past the end of the document. Folding ASCII only is
  length-preserving by construction and loses nothing, since tag names are ASCII.

  Worth recording that the first fix was incomplete — it guarded one path and not
  the protected-`<code>` branch beside it — and the fuzz target found the gap
  immediately, on the fixed code. That is the argument for keeping these in CI
  rather than running them once.
- 🖼️ **The AVIF pass no longer trusts a file extension** (#198). ssg closed this
  hole deliberately once: `image.Decode` dispatches on magic bytes, not on the
  name, and importing `github.com/disintegration/imaging` registers the BMP and
  TIFF decoders too — so a crafted TIFF called `photo.png` decodes, and then
  panics in imaging's scanner (CVE-2023-36308, **no fixed release upstream**).
  `internal/images` therefore checks the *decoded* format against an allowlist
  before any transform touches the pixels (SEC-013).

  The AVIF pass added in 1.8.46 selected its sources by extension and handed
  them straight to `imaging.Open`, so it skipped that check entirely. The
  allowlist is now exported and used by both packages — a second copy of the
  list is a second thing to forget — and a source whose real format is outside
  it is refused before imaging sees it. The regression test writes a real TIFF
  named `.png` and fails without the guard.

  Impact was a crashed build rather than anything worse, but `ssg migrate` pulls
  media from a site the operator does not control, which is the case the
  original mitigation was written for.

### Changed
- 📌 **Docker base images pinned by digest, with Dependabot to keep them
  current.** A tag is a moving target — `golang:1.27.0-alpine` is not the same
  bytes this week as last — so a digest is what makes the build reproducible.
  A digest nobody updates is worse than a tag, though: the image stops receiving
  security patches and nothing says so. The pin and the new
  `.github/dependabot.yml` (docker, gomod, github-actions) are one decision, not
  two. Digests verified against the registry, not copied from a suggestion.
- Edited four MCP, migration and preview articles for direct, natural prose;
  checked their technical claims against the implementation, tests and platform
  documentation; and aligned their filenames with the existing lowercase
  kebab-case blog convention. Their published slugs remain unchanged.

### Fixed
- 🔇 **`--quiet` is quiet** (#194). `--help` promised "only exit codes" and a
  quiet build still printed four lines to stdout — the content-loading counts,
  the one function in the build that had no `Quiet` guard while all its siblings
  did. It made the flag unusable for what it exists for: a build inside a script
  that captures stdout, a cron job whose output becomes an email, a `ssg daemon`
  project whose logs are aggregated. Found while adding the startup version line
  above, which obeys `--quiet` and made the four sitting under it obvious.


## [1.8.47] - 2026-08-21

### Added
- 🔎 **`designer_find` / `content_find` — where something lives, without reading
  the files** (#190). The MCP toolset was list / read / write, so answering
  "where is the page background set?" meant listing the theme and reading files
  until the line turned up. Measured on a migrated site that was ~10k tokens for
  a one-line CSS change, most of it spent locating the line.

  ```jsonc
  designer_find { "query": "background" }
  → static/css/style.css:4-8
      body {
        background: #ffffff;
        color: var(--ink);
      }
  ```

  The returned range is the anchor `designer_edit` needs, so find → edit is two
  calls with no read between them. The query is a case-insensitive regular
  expression when it is valid syntax and a literal otherwise, so pasting a CSS
  fragment with an unbalanced bracket returns an answer rather than a syntax
  error. Overlapping context windows merge; files over 512 KB are skipped,
  because a minified bundle matches everything and helps nobody. Each section
  searches only its own directories — the find tools are not a way around the
  confinement the read and write tools enforce.

- 🗂️ **`ssg mddb push-theme`, and an MDDB-backed search behind the find tools**
  (#190). A local scan matches text; it cannot answer a question phrased as a
  sentence, because that is a search problem. `mcp.search.mddb_*` points the
  find tools at an MDDB collection's full-text search, and `ssg mddb push-theme`
  is what fills it: every template and asset upserted under its project-relative
  path, with `kind`, `size` and a SHA-256 checksum as metadata, and any document
  whose file has vanished deleted. It reconciles rather than appends, so running
  it twice changes nothing the second time.

  The index is consulted **first and never required**: on an error or an empty
  answer the local scan still runs. A search backend that is down degrades the
  answer, it does not take the ability to edit the site down with it. The client
  gained `Add`, `Delete` and `FTS` for this — it could only read before, which
  is why nothing could keep a collection in step with a theme.

- ✂️ **`designer_edit` / `content_edit` — anchored partial edits** (#187). The
  write contract was full-file replacement. Safe, but it priced an edit by the
  size of the *file*: changing one CSS value on a real migrated site meant
  reading 4 812 bytes, writing 4 812 back, and reading them again to check —
  ~4 300 tokens of file traffic for one line.

  ```jsonc
  designer_edit { "path": "static/css/style.css",
                  "old": "  background: #fff;", "new": "  background: #0b1220;" }
  ```

  `old` is matched byte for byte, indentation included, and must appear
  **exactly once**: zero matches or several is a refusal that names the count,
  so nothing fuzzy lands and nothing half-applies. The reply carries the changed
  lines with their neighbours and line numbers, which **is** the verification —
  there is no re-read. An empty `new` deletes. Arguments are no longer trimmed
  on this path, or an indented anchor could not match the text it names. The
  full writes remain for new files and real rewrites.

- 🕰️ **`.BuildTime` in templates** (#186). There was no way to render the build
  date — most visibly the current year — so `© 2007-2026` went stale the night
  the year turned, on every site at once. The alternatives were a hand-edit each
  January or a client-side script for one number on an otherwise static page.

  ```gotemplate
  © 2007-{{ .BuildTime.Year }} {{ .Domain }}
  ```

  It is a value read **once per build**, not a function that reads the clock on
  every call: two pages of one build can never straddle midnight and disagree.
  It honours **`SOURCE_DATE_EPOCH`**, so a CI job or a distribution package that
  pins it still gets a build that is a pure function of its input, while a plain
  build gets the real clock. A malformed value is ignored rather than fatal —
  the variable is usually set by a surrounding toolchain the site owner does not
  control, and someone else's typo should not break their deploy.
- 🌍 **`language_sections` — a language for a content section, not for every
  page** (#182). A page could declare its own `lang:` and `languages:` /
  `default_language:` said what the site had; there was no way to say
  "everything under this directory is German" in one place.

  Migrated sites are where that bites. A bilingual WordPress site keeps its
  languages in `/de/` and `/fr/` and says so nowhere a page carries — the
  language was a plugin's property of the *section*, not a field on the post — so
  an export produces a few hundred documents with no `lang` at all. The
  alternatives were writing it into every file, which the next export overwrites,
  or hand-editing after every build. A migration is not a one-off: it is run
  again whenever the source changes.

  ```yaml
  language_sections:
    de: de
    fr/blog: fr
    home: en
  ```

  The spelling is the one the configuration already uses for
  `output_encoding_sections` and `schema_defaults`: keyed by content directory,
  longest prefix wins, `home` for the site root — one prefix convention in the
  project rather than three, and the resolver is now literally shared between all
  three rather than copied a third time. Precedence is a page's own `lang:`, then
  its section, then `default_language`. A section naming a language `languages:`
  does not declare warns **once for the section**, not once per file beneath it.

  The assignment happens before translation grouping, `LangPrefix` and hreflang,
  so everything downstream sees it — and a page that already carries an explicit
  `link:` keeps that URL whole, so an export that wrote `link: /de/impressum/`
  does not become `/de/de/impressum/`.
- 🔀 **The built-in server serves the `_redirects` and `_headers` it generates**
  (#181). `ssg` writes both files on every build and the documentation is clear
  that Cloudflare Pages and Netlify serve them as they stand — the preview read
  neither. So a site carrying fifty redirects from an old CMS, which is the
  normal case after a migration since every one of them is a URL somebody else
  published, served all fifty as 404s locally, and the first anyone knew about
  whether the rules were right was production. Redirects are the part of a
  migration whose absence is invisible from the inside: the new site looks
  perfect and everybody arriving from the old one gets a 404.

  It also split the preview from the deployment in a way nothing else here does.
  `endpoints:` went deliberately the other way — the built-in server runs the
  same declaration the platform compiles — and that is exactly what makes them
  testable. Nothing new is declared to close this; serving the file is reading
  what is there.

  **Cloudflare Pages semantics, named rather than averaged**: redirect rules are
  evaluated before static assets, so a rule shadows a file at the same path;
  order is honoured and the first match wins. Exact paths, `/old/*` splats with
  `:splat`, `:placeholder` segments, `301`/`302`/`303`/`307`/`308`, and `410`
  answered with no `Location`. A `!` force marker parses and is inert here. A
  malformed line is skipped with one warning naming it and the rest of the file
  stays live — a file the build wrote must never be one the server refuses to
  start over.

  `_headers` had the same gap and is fixed with it: a matching pattern's headers
  are applied, first matching value winning per name, and **the file wins over
  the server's own security headers** because that is what the deployed site
  serves. One consequence stated plainly: the default `_headers` caches `/` and
  `/*.html` for an hour, so the preview now does too — pages carrying the
  live-reload script are exempted, since a reload served from the cache would
  show the previous build.

  Both tables are re-read after every rebuild, not only on a config reload, and
  swapped whole on the same atomic-pointer pattern as the endpoint routes
  (#180): a request sees the rules from before the rebuild or the ones from
  after it, never a half-parsed file.
- 🔁 **One process for preview, MCP and the filesystem** (#184) —
  `ssg mcp --http --watch --listen=7823` now serves the preview, serves the MCP
  endpoint, and rebuilds on both kinds of change: a mutation arriving through
  MCP, and a file edited by anything else. `--watch` was already accepted here
  and read by nothing: parseFlags put it in the config and the mcp path never
  looked, so an edit from a human editor open beside the agent, an `rsync` or a
  CMS export left the preview stale indefinitely.

  It is the same watch, not a second one: the same polling loop, the same
  per-file signature cache, the same content-signature gate that skips
  touch-only events. An edited config file is reloaded and its `endpoints:`
  republished onto the running preview (#180) without dropping the port.

  The workaround it replaces — `--watch-runner="ssg mcp --listen=…"` — is one
  command line but still two processes, and two independent builders over one
  output directory with nothing serialising them.

### Fixed
- 🧹 **A watcher no longer outlives the command that started it** (#191).
  `ssg migrate --watch` started the watch loop with `go runWatchLoop(…)` and
  never stopped it. In normal use the process parks until Ctrl+C so nothing
  showed; under test the caller returns, and the goroutine kept rebuilding for
  the rest of the process — into whatever working directory the process had by
  then. Under `go test -shuffle=on` that was the repository itself: a full
  generated site appearing in `cmd/ssg/`, roughly one run in sixteen.

  The watcher's lifetime is now its owner's lifetime. The deeper problem was a
  test whose isolation came from *another* test's `t.Chdir`; that passes for a
  reason unrelated to what it asserts, so CI now also runs `go test -shuffle=on`
  and an ordering dependency cannot come back quietly.
- 🏁 **The command has one diagnostic sink, and the tests stop assigning
  `os.Stderr`** (#188). Every warning went to `fmt.Fprintf(os.Stderr, …)`, and
  the tests asserting on those messages captured them by assigning `os.Stderr` —
  a standard-library package variable that the goroutines this command leaves
  running (the HTTP/3 listener, the autocert helper, the watch loop, a server
  reporting a dead listener) read to write diagnostics of their own. A data
  race, and `-race` caught it about one CI run in ten, always in whichever test
  happened to be running when an earlier test's goroutine finally spoke. It
  failed this release's own PR.

  The 90-odd writers now go through `errf`/`errln`, reading a sink under a lock
  — the seam `serverErrf` already established for server errors, applied to the
  command as a whole — and the capture helper swaps that sink instead. Nobody
  writes `os.Stderr` any more, so the race has no subject. Twenty shuffled
  `-race` rounds, which failed twice before, now pass. `cmd.Stderr = os.Stderr`
  still hands a child process the real file. No message changed.
- 🧊 **A preview no longer caches anything** (#185). `--watch` refreshed the page
  and kept the previous build's stylesheet: HTML was served `no-cache`, but
  everything else got `public, max-age=3600` — and since the preview began
  honouring the generated `_headers` earlier in this release, `/css/*` and
  `/js/*` were served `public, max-age=31536000, immutable`, which a browser
  will not revalidate at all. Content edits appeared, style edits did not.

  `--watch --http` and `ssg mcp --http` now stamp every response `no-cache` and
  strip the browser's `If-None-Match` / `If-Modified-Since`, so a rebuilt asset
  is on screen after a reload. The rewrite happens as the response is committed
  rather than before it, because the file server and the `_headers` rules both
  write `Cache-Control` after any outer middleware has run — the last word is
  the only one that counts. `Expires` and `Pragma` go with it, since either
  outranks `Cache-Control` in an HTTP/1.0 cache. Endpoints keep their stricter
  `no-store`, and a server for published output is untouched.
- 🔁 **The live-reload hub is installed atomically.** It was a plain package
  variable: whichever command is starting up writes it — a build, `ssg migrate`,
  `ssg mcp` — while `buildServerHandler` reads it on another goroutine. A data
  race the `-race` suite caught intermittently, and one no amount of ordering
  inside a single command could fix, because the goroutine doing the reading
  belongs to a different one.
- 🔒 **Two rebuilds can no longer run at once**, which was true before any
  watcher existed. The Streamable HTTP transport gives every request its own
  goroutine, so two concurrent `tools/call` already rebuilt the same output tree
  at the same time — and the stdout capture that keeps build noise out of the
  JSON-RPC channel swaps a process-wide `os.Stdout` while doing it. Every
  rebuild in `ssg mcp` now passes through one mutex, whichever source triggered
  it. Asserted under `-race` with eight goroutines and a high-water counter that
  must never read 2.

### Changed
- 📦 **Dependencies upgraded**: pongo2/v6 v6.0.0 → v6.1.0, jlaffaye/ftp v0.2.1 →
  v0.2.2, pkg/sftp v1.13.10 → v1.13.11, quic-go v0.60.0 → v0.61.0, ulikunitz/xz
  v0.5.15 → v0.5.16, goldmark v1.8.2 → v1.8.5, golang.org/x/crypto v0.54.0 →
  v0.55.0, golang.org/x/net v0.57.0 → v0.58.0, grpc v1.82.1 → v1.83.1, protobuf
  v1.36.11 → v1.36.12, modernc.org/sqlite v1.53.0 → v1.57.0 (four minors, with
  modernc.org/libc v1.73.4 → v1.74.4 behind it).

  **goldmark renders the site's Markdown, so its bump is the one that had to be
  proved rather than assumed**: all four golden corpora — 67 files across the
  taxonomy, dynamic, multilingual and external fixtures — are byte-identical
  after it, as is the 917-file determinism stress corpus. `govulncheck` reports
  no vulnerability this code calls; the single module-level finding is
  GO-2026-5932 (`golang.org/x/crypto/openpgp` is unmaintained), which has no fix
  and which nothing here imports.

### Security
- 🔑 **Every `ssg mcp --listen` endpoint gets a bearer token, and the token can
  come from the environment** (#183). Two gaps that met in the worst place: the
  deployment the documentation itself recommends.

  Minting used to be conditional on the listener being **off** loopback — but
  `docs/MCP_TRANSPORTS.md` tells you to bind loopback and let a reverse proxy own
  the public address, with `--token="$SSG_MCP_TOKEN"`. An unset variable expands
  to an empty argument; the address is loopback; nothing was minted; and the
  startup line read *"No token — loopback only"* about a server that writes files
  and runs git and was, at that moment, reachable from the internet. Nothing
  failed, and the reassuring message was the wrong one. A token now costs nothing
  on a listener nobody proxies — the client is being configured anyway — so there
  is no longer a configuration without one.

  The token also resolves from **`$SSG_MCP_TOKEN`** when `--token` is absent, the
  flag winning when both are set. A command line is in `ps`, in the shell
  history, in every container inspection and in the supervisor's own log; `ssg`
  already takes that position for `mcp.git.token`, whose documentation says to
  always use `$ENV`. The variable name is the one the docs were already using.

  A minted token now says so — *"Minted for this run — set SSG_MCP_TOKEN to keep
  it stable across restarts"* — which is the line to alert on in a supervised
  deployment: it means the secret you thought you passed did not arrive. A
  machine that cannot mint refuses to serve rather than serving openly.
- 🧪 **The stderr capture used by 19 tests no longer truncates or hangs.** It
  read once into a 4096-byte buffer *after* the code under test had returned:
  a longer message came back silently truncated, so an assertion on its tail
  passed or failed for the wrong reason — and a message past a pipe's ~64 KB
  blocked the writer on something nobody was draining, hanging the test rather
  than failing it. It now drains on a goroutine, which is what `captureStdout`
  in the MCP path already did. The remaining hazard — swapping a process-global
  while other goroutines write to it — needs injected writers and is tracked in
  #188.
- 🧹 **The golden and determinism scripts say what they actually run.** The
  corpus build read `--source/--template/--domain`, which ssg does not accept:
  it warned three times per run, declined to consume the values, and the three
  orphans landed as positionals in exactly the right order. It worked by
  accident and described an interface that does not exist. The invocation is
  unchanged — only its spelling — and the corpora stay byte-identical.


## [1.8.46] - 2026-08-20

### Changed
- 🐹 **Built with and targeting Go 1.27.0** (from 1.26.6), with golangci-lint
  pinned to v2.13.1 — the first release built on 1.27, and the reason the
  language directive could move at all: the linter refuses to analyse a target
  newer than the Go it was built with.

  **Measured rather than assumed**: on a 2,000-post corpus the median and
  minimum build times are identical between 1.26.7 and 1.27.0. Go 1.27's headline
  gains — up to 30% on sub-80-byte allocations, faster `compress/flate`, faster
  JSON unmarshal — are real, but a profile of that build is **68% syscalls**, so
  a ~1% CPU improvement is below the measurement noise here. The bump is taken
  for the security and stdlib currency it brings, not for a speedup this
  workload can show.
- 🔀 **The endpoint proxy uses `ReverseProxy.Rewrite`** instead of the
  `Director` field Go deprecated. Not cosmetic: `Director` sees only the
  outbound request, so a proxy built on it forwards whatever `X-Forwarded-*`
  headers the client sent; `Rewrite` receives both requests and strips them,
  which is the reason the replacement exists. Surfaced by targeting 1.27.

### Added
- 🖼️ **`image_formats` — a site-level way to ask for AVIF** (#178). AVIF has been
  reachable since #43, but only from a template helper, per call: a site could
  not simply ask for it, so a hosted builder exposing ssg's settings had no key
  to write, and a migrated WordPress site full of camera JPEGs kept paying for
  them. `image_formats: [avif, webp]` publishes a derivative per format at every
  `image_sizes` width and wraps the `<img>` in a `<picture>` offering AVIF
  first — the `<img>` itself is never modified, so a browser that understands
  neither source gets exactly what it always got.

  Measured on this pipeline with a 1600×1000 photograph: **271 KB WebP → 123 KB
  AVIF, 55% smaller**, matching what the report saw on its own image. The cost
  is real too and is stated rather than glossed: encoding is roughly **four
  times** slower (0.27 s → 1.03 s for one image and its two responsive widths),
  which is exactly why WebP stays the default and this is opt-in. `avif_quality`
  (45) sits below `webp_quality` because AVIF holds detail where WebP softens.

  Also `--image-formats` / `--avif-quality` on the CLI, and an `image-formats`
  input on the GitHub Action which **installs the AVIF encoder only when asked
  for it** — `libavif-bin` pulls a set of codecs, and a workflow that did not
  request AVIF should not pay for either the download or the encode time.

  **A format whose encoder is missing is skipped with a warning and the build
  carries on** — the rule the AVIF helper already followed. A build that failed
  here would make the format unusable on exactly the machines least likely to
  have the tool.

### Fixed
- 🔌 **A running server follows its config file** (#180) — `--watch` reloaded
  `.ssg.yaml` and rebuilt the site, but the HTTP server was wired once at
  startup and kept the endpoint list it read then. Adding an `endpoints:` route
  to a running preview rebuilt the site and still answered 404, and the only
  ways out were restarting the process or, under `ssg daemon`, restarting a
  project whose entry had not changed — which takes its port down with it.

  The report came from the daemon, but the defect was the server's: a plain
  `ssg --watch --http` had it too, so the fix is where the routes are wired and
  both are cured at once. The swap is a pointer store, not a restart: the
  listener, the connections and the port are untouched, and a request sees the
  old routing table or the new one, never a half-built one.
- ⚡ **Output directories are created once per build, not once per page**
  — every page called `os.MkdirAll` on its parent, and `MkdirAll` walks
  the path statting each component whether or not it exists. A site with 2,000
  posts under one tree repeated that for every one of them. The generator now
  remembers what it created, including ancestors, so a sibling written next
  costs nothing. Worth about 2.5% of the median build; the remaining `mkdirat`
  cost is inherent — the default `page_format: directory` genuinely needs one
  directory per page, and that is a layout choice rather than a defect.

## [1.8.45] - 2026-08-19

### Added
- 🧹 **`sanitize_output` — invisible characters no longer reach published HTML**
  (#176), **on by default**. Content arrives from a CMS export, a word
  processor, a chat window or a clipboard carrying characters that render as
  nothing and break things: a zero-width space splits a word for `Ctrl+F`, for
  the site's own search index and for a screen reader, so a visitor searching a
  page for a word plainly on it finds nothing; a bidi override makes text render
  in a different order than it is stored, which can make a link's visible text
  disagree with where it goes. None of it is authored on purpose and all of it
  survives a migration. The build removes it and says what it took.

  Default on because the failure is invisible in every sense — nothing renders,
  nothing warns, and the symptom is never traced back to the cause. **The
  restraint is the design**: never inside `<pre>`, `<code>`, `<script>`,
  `<style>` or `<textarea>`, because a page documenting these characters is
  exactly the one a careless pass would ruin; a *leading* BOM is a BOM; and a
  single non-breaking space is typography between a number and its unit, so only
  a run of them is collapsed. `warn` reports without changing; `off` does
  neither.
- 🧼 **`image_metadata` — EXIF, IPTC and XMP are stripped from published
  images** (#176), **on by default**. A photo straight from a phone carries GPS
  coordinates, a serial number and often the owner's name; a migration copies a
  whole media library across, so a site could publish an author's home address
  without anyone choosing to. Derivatives never carried it — the encoders write
  only pixels — but originals were published byte for byte. The colour profile
  and JFIF density are kept (dropping the first shifts every colour), and a file
  that cannot be parsed is published exactly as it arrived, because a corrupted
  image is worse than one carrying a location. `image_metadata: keep` for a
  portfolio that shows camera settings on purpose.
- 🔌 **MCP speaks the 2026-07-28 shape as well as the initialize-based one**
  (#174) — `server/discover` advertising the supported revisions, per-request
  `_meta` carrying the protocol version and client identity, `resultType` on
  every result, `ttlMs`/`cacheScope` on `tools/list` so a client can cache
  instead of poll, and `UnsupportedProtocolVersionError` (`-32022`) listing what
  is supported. Over HTTP, the mirrored `Mcp-Method`/`Mcp-Name` headers are
  validated against the body — an intermediary routing on the header while the
  server executes on the body is how a request ends up somewhere it was not
  authorised for — rejected with `HeaderMismatch` (`-32020`), with the
  `=?base64?…?=` sentinel decoded first so a non-ASCII tool name does not look
  like an attack.

  **Both eras run side by side.** That revision changed the protocol rather than
  extending it, and a server that adopts it by abandoning the older shape
  strands every client that has not moved: a request declaring a version in
  `_meta` is answered in the new shape, one that does not is answered exactly as
  before — verified by a test asserting the older result grows no new fields.

## [1.8.44] - 2026-08-18

### Added
- 🌐 **`ssg mcp --listen` — the MCP server over Streamable HTTP** (#173) —
  `ssg mcp` spoke stdio only, which is a local contract: the client launches the
  process and owns its standard streams. It could not serve an assistant running
  anywhere else. The endpoint is `/mcp`, one POST per JSON-RPC message, and it
  runs **alongside** stdio — protocol semantics are identical on either, because
  a transport is a binding rather than a dialect. Streamable HTTP is the current
  network transport; the HTTP+SSE transport of `2024-11-05` is deprecated in the
  specification and is not implemented.

  The specification's security rules are enforced rather than offered, because
  this server writes files and runs git: **`Origin` is validated** (`403`
  otherwise — without it any page the operator visits can drive a local MCP
  server by DNS rebinding, while a request with no `Origin` is a non-browser
  client and is allowed), **binding is localhost by default** (a bare
  `--listen=7823` means `127.0.0.1`), and **a bearer token is minted and printed
  automatically** whenever the listener is not on loopback. `--no-stdio` serves
  the endpoint alone; `GET` and `DELETE` answer `405`, being the session and
  standalone-stream mechanics of earlier revisions. See
  [docs/MCP_TRANSPORTS.md](docs/MCP_TRANSPORTS.md).
- 🔧 **`--user-agent`, `--rate-limit` and `--engine-arg` on `ssg migrate`**
  (#171) — a site behind bot protection came back empty, and the engine
  diagnosed it exactly, naming `--user-agent` and `--rate-limit`. That advice was
  printed inside a run `ssg migrate` had no way to act on: the operator was told
  to try a flag by a tool they were not running, and the tool they were running
  could not pass it on. Both flags now reach the engine, and **`--engine-arg`**
  is the general form — repeatable, verbatim, applied after everything ssg
  derives, so the next engine flag does not need a release of ssg to become
  reachable.

### Fixed
- 🎨 **The scaffolded theme ships the stylesheet and script it links** (#172) —
  every scaffolded template carried `/css/style.css` and `/js/main.js`, and
  nothing wrote either. The site built, the pages were right, the links worked,
  and a browser rendered unstyled HTML with two 404s in its console while the
  build reported success — nothing caught it, because the link checker walks
  internal links and a missing stylesheet is not one. This is the ordinary
  outcome whenever a migration's theme step is skipped or fails, so the operator's
  first thought was that the migration lost the site's design rather than that the
  scaffold never had one. Both files are now written beside the templates that
  ask for them: self-contained, system fonts only, WCAG-AA contrast in light and
  dark, and a nav toggle that reports its state. An asset already on disk is
  never overwritten. (The reporter named the stylesheet; the script had the same
  defect.)

### Changed
- 🔌 **`ssg mcp` declares protocol version `2025-06-18`** instead of
  `2024-11-05` — the newest revision whose semantics it actually speaks, and the
  one that introduced the `MCP-Protocol-Version` header the HTTP transport
  carries. It deliberately does not claim `2026-07-28`, the current revision:
  that one removed the `initialize` handshake outright, made `server/discover`
  mandatory and requires a `resultType` on every result, and declaring a shape a
  server does not implement is a lie a client acts on. Adopting it is tracked in
  #174. A client's requested version is still echoed back.

## [1.8.43] - 2026-08-17

### Added
- 🛠️ **`ssg daemon` — several projects watched by one process** (#169) —
  `ssg --watch` serves one project, so four sites meant four terminals, four
  scrollbacks and four things to remember to restart. `.ssg_projects` declares
  them once, each with its own directory, config, port and flags, and
  `ssg daemon` keeps them all running.

  **Editing the projects file reloads the fleet in place.** A project whose
  settings did not change keeps running and keeps its port; only what actually
  changed is restarted, and a newly added project does not interrupt the others
  — otherwise "reload" would be a restart wearing a different word. `SIGHUP`
  reloads on demand; a projects file that no longer parses leaves everything
  running rather than stopping four sites over a typo. A project that exits by
  itself is restarted, one that will not start is named and skipped so the rest
  come up, and stopping signals a project's whole process group so a
  `watch_runner` child releases the port too. `--once` prints what would run and
  exits, which checks a projects file in CI. Each project is an ordinary
  `ssg --watch` in its own directory — the daemon adds supervision, not a second
  way to build a site. See [docs/DAEMON.md](docs/DAEMON.md).

### Fixed
- 🗂️ **Markdown the build never read is now reported** (#168) — a build reads
  `pages/` and `posts/` and nothing else, so a `products/` directory an export
  left behind was not skipped so much as never looked at. A shop reported 282
  product documents on disk against a log reading "Loaded 71 pages, 4 posts",
  with no output and no word. The build now names each unread directory, its file
  count, and the `content_sources:` block that loads it — which builds each
  document at the address its `link:` names. Worth saying plainly: **the `type:`
  front matter was not the cause**, as the report reasonably assumed. A document
  with any unknown type inside `pages/` builds normally; the directory was the
  whole story, and acting on the wrong cause means editing 282 files for nothing.

### Changed
- ⚙️ **Every workflow forces Node 24, and every pinned action is current** —
  `actions/checkout` and `actions/upload-artifact` were still on the v4 line,
  which targets the deprecated Node 20 runtime, and four of the seven workflows
  carried no `FORCE_JAVASCRIPT_ACTIONS_TO_NODE24`. Both are fixed: all pins move
  to their current releases (checkout v7.0.1, upload-artifact v7.0.1, setup-go
  v7.0.0, codecov v7.0.0, scorecard v2.4.4, gh-release v3.0.2 — itself the Node
  24 move — login-action v4.6.0, codeql-bundle v2.26.3), and every workflow now
  carries the env, not only the ones that build a release: a scheduled security
  scan failing quietly when Node 20 is removed is the worst place to find out.

## [1.8.42] - 2026-08-17

### Added
- 🗂️ **`type_archives` — a custom post type's own section** (#165) — a migration
  brings a WordPress custom post type across as a folder of documents, each at
  the address the source served. What it cannot bring across is the type's
  archive: `/realizacje/` is not a document anywhere, it is a listing WordPress
  renders from `has_archive`. So the entries built, the site's own menu linked to
  the section, and the section answered 404. `type_archives: {realizacje: true}`
  builds it with `category.html`, `Kind: "type"` and `.ContentType`, paginated by
  `paginate` like a category archive.

  It cannot be inferred from the content, and that is not caution: on the site
  that reported this, one custom type serves its section and **the source 404s at
  the other**, so a folder of documents is evidence of nothing. An export that
  records `has_archive` in `metadata.json` therefore answers for itself and needs
  no configuration — `custom_types[].has_archive` is read, `false` is honoured,
  and a `false` in `type_archives` overrules the export. `custom_types[].archive_link`
  moves the listing when the source did not serve it at the type's own slug:
  WordPress lets `has_archive` **be** a slug, so a type called `realizacje` can
  publish its archive at `/nasze-prace/`, and building it at `/realizacje/` would
  put the section where nothing links while the real address stayed a 404.
  **wpexporter 1.8.15 writes both fields** (tradik/wpexporter#64), so a migrated
  project gets its sections with no configuration at all. Empty
  (the default) builds nothing, so no existing site changes. A hand-written page
  that owns the URL keeps it.

### Fixed
- 🧱 **`ssg repair` finds fenced markup, not only indented markup** (#166) —
  `repair` reported a site clean while its front page carried a grey code box a
  screen and a half tall, full of `</div>` and `<section class="elementor-section
  …">`. The cause is the other way Markdown swallows markup: one code fence the
  exporter emitted around a plugin's `<template>`, mid-`<div>`, after which the
  document renders as source. `repair` looked only for four-column indentation
  and walked past it. Both are now found and both are fixed — the indented blocks
  dedented, the swallowing fence markers removed — and `check_markup` names which
  of the two it saw on every build.

  A fence an author meant is never touched. Only two shapes are reported: one
  that never closes before the end of the document whose content carries markup,
  and a fence with **no language** holding markup in a document that carries raw
  markup outside it as well. A deliberate ```` ```html ```` sample, and a bare
  fence in a prose document, both come back byte-identical.

## [1.8.41] - 2026-08-16

### Fixed
- 🌐 **A `domain` carrying a scheme no longer publishes `https://https://…`**
  (#162) — `domain` is the host alone and the canonical builder prepends
  `https://` unconditionally, so `domain: "https://example.com"` reached the
  canonical tag, `og:url`, the sitemap, the JSON-LD `@id` and the feed as
  `https://https://example.com/…` — every address whose entire purpose is being
  a correct absolute URL, and every one of them unread by a human after a build.
  Nothing warned. It is an easy mistake: `ssg migrate wordpress
  https://example.com` takes a full URL one line away in the same docs, and that
  URL is the site being migrated. A scheme and trailing slashes are now stripped
  and the correction is reported once, naming both values:

  ```
  ⚠️  domain "https://example.com" is not a bare host — using "example.com".
  ```

  Stripping rather than failing keeps every existing site building; `--quiet`
  suppresses the message and never the fix. A port (`example.com:8080`) and a
  subdirectory deploy (`example.com/blog`) are left exactly as configured — the
  first is part of the host and the second is deliberate.

## [1.8.40] - 2026-08-16

### Added
- 🧩 **`.Schema` — the structured data SSG would inject, available to templates**
  (#158) — SEO injection is gated on what the theme emitted: **one hand-written
  `application/ld+json` block turns auto-injection off for the whole page**. A
  theme with an `FAQPage` partial therefore lost whatever `schema_defaults`
  declared for that section, and the only way to keep both was to reimplement
  the precedence merge (site-wide < derived < section < frontmatter) in the
  theme. `.Schema` is that merged object; `{{ toJSON .Schema }}` emits it beside
  a hand-written block, or inside an `@graph` with it.

### Fixed
- 🔎 **`check_schema` reports a type a section promised and never emitted**
  (#158) — it validated the JSON-LD a page emitted and said nothing about the
  JSON-LD a page failed to emit. A recipe site shipped **zero** `Recipe` markup
  for three days while `check_schema: warn` reported "structured data carries
  every required property" — truthfully, because the theme's own complete
  `FAQPage` block was all it could see, and that block was what suppressed the
  Recipe in the first place. The check now asks the question one level up: when
  `schema_defaults` declares an `@type` for a section, a page in that section
  that carries it nowhere is reported, with the cause and both ways out named.
  Sibling blocks, a top-level array and an `@graph` all satisfy it — the shapes
  Google's own guidance produces. A section whose `@type` is a list promises
  nothing specific and is not checked; a site without `schema_defaults` sees no
  change.

## [1.8.39] - 2026-08-16

### Fixed
- 📌 **A pinned post now leads the front page too** (#155, reopened) — 1.8.38 put
  the fix in `sortPostsByDate`, whose own comment calls it "the single sort used
  by every collection/archive renderer". It was not: the front page renders
  `g.siteData.Posts` directly, and that slice was ordered once at load time by a
  separate date-only comparator. So a pinned post led every archive and stood
  **sixth of ten** on the front page of the same site. The load-time sort is now
  that one sort, which fixes the front page, `.Site.Posts` — the slice a theme's
  "recent posts" block ranges over, and which had the same bug — and every
  listing built from either. A site that pins nothing is byte-identical.
- 📅 **`date_archives: true` actually generates the archives** (#159) — the key
  was accepted, documented and covered by tests, and nothing in the build called
  the function that writes them: `generateDateArchives` had no caller outside the
  test files, so `/YYYY/` and `/YYYY/MM/` were never written in any released
  build. The key being recognised meant there was no "unknown configuration key"
  warning either, so the build looked like it had honoured the setting. Opt-in
  and unchanged for everyone else; a page that already owns such a URL still
  keeps it.

### Changed
- 🔧 **`ssg migrate` runs the newest wpexporter it can reach** (#160) — it used
  to take the first one on `PATH`, which inside the snap is always the bundled
  copy, so an engine the operator installed was never used and every engine fix
  waited for the next snap rebuild. Now: **`--engine PATH`** (or
  `SSG_WPEXPORTER`) chooses one outright — and a named binary that cannot be run
  is an error naming it, never a silent fall back to a different engine —
  otherwise ssg takes the highest version among `PATH` and, inside the snap, the
  bundled copy together with `~/go/bin`, `~/.local/bin` and `~/bin`. Strict
  confinement turns out to permit executing a real binary under the user's home
  directory, so `go install …/cmd/wpexporter@latest` is picked up immediately;
  the *wpexporter snap* still cannot be run from a snap-installed ssg (a snap
  cannot execute another snap) and is now reported as skipped instead of
  silently ignored. The bundled engine remains a floor: an older host copy never
  displaces it.
- 🔎 **A foreign `$SNAP` is no longer mistaken for ours** — `$SNAP` is set for
  every snap process, including the Go snap that builds ssg, so a non-snap ssg
  launched from such a shell believed it was confined. Confinement is now decided
  by whether the running executable actually lives under `$SNAP`.
- 📰 **Feeds are chronological again** — pinning reaching `/feed/` was an
  unintended side effect of 1.8.38. WordPress applies stickiness to the blog
  query and not to feeds, and a pinned older post at the top of an Atom feed
  resurfaces in subscribers' readers as though it were new. Listings pin; feeds
  report what was published when.

## [1.8.38] - 2026-08-16

### Added
- 🔢 **`.Pager.Pages` — numbered pagination** (#156) — a pager carried only its
  neighbours, which draws "← →" and not the control most themes have: a reader
  on page six reached page two by stepping back four times. Every page now
  arrives with its number, address and whether it is current, so a theme renders
  the source site's own `.page-numbers` markup. **`.Pager.Window N`** returns the
  windowed form — first, last, N either side of the current page, with an
  ellipsis entry per gap — which is what WordPress draws. A template could not
  build these itself: `PrevURL`/`NextURL` are opaque, and deriving `/page/4/`
  from them means guessing a URL shape that `posts_page` and language prefixes
  already change. `Current`, `Total`, `PerPage`, `PrevURL` and `NextURL` are
  untouched.

### Changed
- ⚙️ **`ssg migrate` requires wpexporter 1.8.11 or newer** — every export it asks
  for depends on that engine: the SSG section markers, the media scope, custom
  post types, comments, and the fixes to ordered lists, term slugs, post-loop
  pages and shortcode expansion released through 1.8.11. An older one is refused
  **before anything is written** — not after the project is scaffolded and, in
  live mode, the server is up — naming the version found and the two ways
  forward. A version banner ssg cannot parse is reported and the run continues:
  a wrapper or a fork printing something else is not proof of an old engine, and
  blocking a working setup over a formatting difference would be worse than the
  risk. The per-flag gate that this replaces (comments, 1.8.5) is gone with it.

### Fixed
- 🔍 **A `<title>` inside a `<script>` block is named** (#152) — Go's
  html/template escapes by *context*: a `<script …>` start tag opens a
  JavaScript context that runs to its end tag, and every value interpolated
  inside it is escaped as a JS value, which for text means a `"quoted"` string.
  A scraped theme whose inline analytics block lost its end tag therefore
  rendered `<title>"Artisans of Taste" - "…"</title>` while the same expression
  in the body came out clean — with byte-clean config, byte-clean metadata and a
  template that looks right in isolation. Finding that cost a full day. The build
  now says it, with the lines: *`<title>` on line 3 is inside a `<script>` block
  (opened line 2, closed line 4) — html/template escapes values there as
  JavaScript, so they render quoted.* The escaping itself is correct and
  unchanged: in a real script context those quotes are what keep a value from
  breaking out of its string.
- 📌 **A pinned post leads the listing** (#155) — WordPress lets an editor pin a
  post to the top of the blog and the export carries `sticky: true`, but the
  generator never read the field, so listings sorted by date alone and the
  pinned post landed wherever its date put it: sixth of ten on the site that
  reported it, while the source showed it first. Pinned posts now come first —
  in their own date order among themselves — on the index, the posts page and
  term archives, which is what the source CMS does. The flag also reaches
  templates as **`.Sticky`**, so a theme can mark that post the way WordPress
  marks it with a `sticky` class. A site that pins nothing keeps the order it
  has always had.


## [1.8.37] - 2026-08-16

### Fixed
- ⚓ **Heading anchors come from the heading's text, not its markup** (#153) — a
  heading wrapped in `<strong>` or a coloured `<span>` got
  `id="span-stylecolor-ffff00strongwhy-baby-swimmingstrong"`, because goldmark
  derives auto-ids from the raw source line. The anchor a reader, a table of
  contents or an inbound link expects is `#why-baby-swimming`. Headings holding
  markup are ordinary in CMS content — 15 to 37 on the front page alone of each
  of six migrated sites. Plain headings keep their existing ids bit-for-bit, so
  anchors on existing sites stay valid; the rule now covers inline HTML the way
  it already covered links and images (#26).
- 🚩 **An option ssg does not accept is named rather than ignored** (#152) —
  `--output=public` reads like it should work (the config key is `output_dir`),
  and the build wrote to `output/` and said nothing, which looks like the flag
  was honoured and the site landed elsewhere. Unknown options now warn and, when
  there is an obvious neighbour, suggest it: *Unknown option --output — ignored
  (did you mean --output-dir?)*. It warns rather than fails, so a script passing
  an option a future ssg will understand keeps working. The check reads the
  parsers' own tables, so a new flag cannot drift out of it.
- 🧱 **Structured frontmatter survives the MDDB content source** (#154,
  tradik/mddb#187) — MDDB stores meta as a flat `key → []string` by design, so a
  `faq:` list of objects or a `schema:` object can only travel as a string.
  Neither end worked: a producer that JSON-encoded correctly still handed the
  theme a JSON *string*, and one that stringified a Go map stored
  `map[answer:… question:…]`, which made **every post** fail with
  `can't evaluate field question in type interface {}` — an error pointing at
  the theme rather than at the field. ssg now decodes JSON-shaped meta values
  into the shape a template can range over, and names the document and field
  when a value is a printed Go map, which cannot be recovered. A value that is
  neither arrives exactly as before.
- 📚 **`paginate` now applies to category archives** (#149) — it paginated the
  index and left every category whole, so a migrated site's `/category/blog/`
  shipped 205 articles in one file while `/category/blog/page/2/` did not exist.
  Category archives are chunked exactly like every other term archive, each page
  carrying its own pager. A site without `paginate` still gets one file per
  archive, unchanged.
- 📰 **`posts_page` wins over a page of the same address, and says so** (#150) —
  WordPress's "Posts page" *is* a page: the admin assigns an existing one and
  WordPress renders the loop in its place. An export carries both faithfully, and
  ssg wrote the page at `/blog/` while writing the listing's *second* page to
  `/blog/page/2/` — so page one of a listing served an empty document and page
  two served the listing. Two of six sites in one batch hit it. The setting now
  wins, matching the source CMS and what the operator asked for, and the build
  names both documents instead of silently choosing.
- 📦 **The snap's bundled exporter can no longer go stale unnoticed** (#148) —
  it is built from the exporter's latest release *at build time*, so a fix
  released downstream reached nobody until ssg was rebuilt. The Snap workflow now
  also runs weekly, which puts a ceiling on how far behind the bundled engine can
  drift; the migration report already names the engine and where it came from.


## [1.8.36] - 2026-08-16

### Fixed
- 🧩 **An archive no longer vanishes over one missing field** (#145) — every
  archive view (category, tag, author, series, custom taxonomy) now arrives with
  the same set of keys, passed as a map. A template reading a field this kind
  does not fill gets nil instead of a hard error, so `{{if .Pager}}` is
  expressible and one theme file can legitimately render four kinds of archive.
  Six migrated sites had lost **every** category, tag and author archive to a
  single `.Pager` reference, with only a warning per term in a long log.
- 📄 **Archives carry their `Pager`** (#145) — it was computed per chunk and
  simply never handed to the template, so a paginated archive could only ever
  show its first page. Unpaginated archives get a truthful one-page pager rather
  than a zero value that renders as "page 0 of 0".
- 🕳️ **A missing page looks missing in the dev server** (#146) — a directory
  with no `index.html` used to answer **200** with a `<pre>` list of file names;
  posts with dated permalinks live in `/2014/05/`, so a missing date archive
  looked like a working page serving 776 bytes of filenames. It now answers
  **404**, the way every host this project deploys to does.

### Tests
- 🧪 **The approve-then-PR flow is tested end to end** — `openGitHubPR` had no
  coverage at all: it hardcoded the API host, so the request, the auth header
  and every failure path could only be exercised by opening a real pull request.
  A base-URL seam makes all of it testable against a local server. Also covered:
  the date-archive guards, `loadMetadata`'s failure paths, `ssg migrate`'s own
  flag forms and the tar writer's entry kinds.
- 📊 **Coverage now measures the code this project writes** — `codecov.yml`
  excludes `internal/mddb/proto`, 2,760 statements of protoc output that nobody
  maintains and nobody should test. Counting it put the reported number ~16
  points below the truth and made the metric move when the schema changed rather
  than when the code did. Hand-written code sits at **96.4%**.

### Added
- 📅 **Date archives** (#146) — `date_archives: true` generates `/YYYY/`,
  `/YYYY/MM/` (and `/YYYY/MM/DD/` where the permalink structure carries the day)
  from the posts already loaded, rendered by `category.html` with `Kind: "date"`
  and a label a theme can title the page with ("May 2014"). WordPress publishes
  these and links to them from every byline, widget and sitemap — on one migrated
  site they were 60 of 477 sitemap URLs. **Opt-in**: a site that never had these
  URLs does not grow them because it upgraded, and real content that already owns
  such a path keeps it. `ssg migrate` turns the key on, because a migrated site's
  own content links to them.


## [1.8.35] - 2026-08-15

### Added
- 💬 **Migrated comments are rendered** (#142) — `comments.json` reached the
  project and stopped there: counted in the report, then ignored. The generator
  now loads it and hands each page its own thread as **`.Comments`**, nested by
  parent and in the order the comments were written. Matching is a lookup on the
  URL the export recorded, not a heuristic. The bundled `simple` theme renders
  the thread on posts. They are rendered statically because that is what they
  are — historical and closed; accepting NEW comments stays the comments
  worker's job.
- 🏠 **`.IsFrontPage`** (#141) — a theme could not tell it was rendering the
  front page, so the site's most-linked document came out titled "Home - Site"
  while the source served the site's own name and tagline. The generator already
  knew; now the template data says so, instead of a theme comparing `.Link`
  against `"/"` and hoping no language prefix is in play.
- 🧭 **The bundled themes render the site's navigation** — deferred from 1.8.34
  on purpose: a theme file is read by whichever ssg the reader runs, so it may
  only use fields the *previous* release already had. 1.8.34 shipped
  `.Site.Menus`, so the themes can use it now.
- ⚙️ **The migration report names the engine that ran** (#140) — including
  `(bundled with the snap)`, the one line that explains why refreshing the
  host's `wpexporter` changed nothing.

### Fixed
- 🗂️ **Category archives honour the address the source site serves them at**
  (#143) — WordPress lets a site drop the `/category/` base, and many do. The
  export records each term's real address in `link`; ssg ignored it and built
  `/category/<term>/`, so every archive link in every post's meta line, in the
  menu and in the breadcrumbs was a 404 on the migrated site. Archives now
  render where the source serves them and **the built-in path becomes a 301**.
  A site whose export carries no `link` keeps the layout it has always had.


## [1.8.34] - 2026-08-14

### Added
- 🧭 **A migrated site keeps its navigation** (#132) — menus are the one part of
  a site that cannot be derived from its content: nothing in a page records
  which menu it belonged to, in what order, or under what label. WordPress
  gates them behind `edit_theme_options`, so `ssg migrate` now takes
  **`--auth-user`/`--auth-pass`** or **`--auth-token`** and forwards them to the
  engine — never writing them into `.ssg.yaml`, which is a file people commit.
  Menus reach templates as **`.Site.Menus.<location>`** (or `.<slug>`), with
  `.Tree` giving the entries nested and ordered as the source site rendered
  them; an item whose parent is missing is promoted rather than dropped, and a
  tangled parent chain cannot hide entries. The bundled themes will render the
  `primary` menu from **1.8.35**: a theme file on disk is also read by an OLDER
  binary — the GitHub Action downloads a released ssg — and a field that binary
  does not know is a hard template error, not a blank nav, so the theme can only
  use a field the previous release already had.
- 🗂️ **The theme's own post types are selectable** (#130) — `--custom-types
  cpt_services,cpt_team` picks them, `--no-custom-types` skips them.

### Fixed
- 🗂️ **Nested categories render where the source site served them** (#138) —
  WordPress nests categories and serves a child at
  `/category/<parent>/<child>/`; ssg flattened it to `/category/<child>/`, so
  every surviving link — a menu copied from the old theme, a bookmark, a search
  result — hit a 404 while the content sat one path away. The nesting was
  already in `metadata.json` and was being dropped at render time. Archives now
  follow the parent chain, and **the old flat path becomes a 301** so nothing
  that already points at it breaks. A taxonomy with no nesting is untouched: the
  same URLs, no redirects.

- 🚑 **`--content` no longer kills the migration on a current engine** (#137) —
  1.8.33 made `comments` a selectable kind, so any `--content` list that did not
  name it emitted `--no-comments`, a flag that arrives in **wpexporter 1.8.5**
  (unreleased; 1.8.4 is current, including the copy bundled in the snap). Every
  selective migration died with `unknown flag: --no-comments` **after** the
  project was scaffolded and, in live mode, after the server was up. The engine's
  version is now read once and the flag sent only to an engine that knows it;
  otherwise the comments come along and the report says so. An unreadable version
  banner counts as old: skipping a flag costs a line, sending an unknown one costs
  the run.

### Changed
- 🔎 **A site that arrives without navigation says why** (#132) — an export with
  no menus used to end in a clean-looking summary, leaving the operator to
  discover the missing nav in the browser. The report now names the cause and
  the fix, and distinguishes an anonymous run from one whose credentials were
  accepted but returned nothing.


## [1.8.33] - 2026-08-14

What a migration was still leaving on the old site — the readers' comments —
and the dev server giving up on a port instead of taking the next one.

### Added
- 💬 **Migrations carry the site's comments** (#134) — `--content …,comments`
  was accepted and then reported as undeliverable, so every migration left the
  one content a site owner did not write and cannot re-create behind. With
  wpexporter 1.8.5+ the kind is real: comments land in
  `content/<source>/comments.json`, addressed by **page URL** rather than by a
  WordPress post ID that means nothing after a migration, sorted so a reply
  never precedes the comment it answers — the shape the
  [comments worker](docs/WORKERS.md)'s D1 table expects. The migration report
  states how many arrived.
- 🔌 **The dev server takes the next free port instead of giving up** (#135) —
  `--port 8889` with something already on 8889 ended the run with `bind:
  address already in use` *after* the site had been generated, which for
  `ssg migrate --watch --http` meant migrating the whole site again. The port is
  now a preference: the server walks forward (8889 → 8890 → …, up to 64 ports)
  and announces where it landed. `--port=0` still means "any free port", and the
  claim happens before the address is printed, so `ssg migrate` and `ssg mcp`
  never announce a port they did not get. Failures a different port cannot fix —
  an unusable `--host`, a privileged port — still stop immediately.
- 🔧 **`ssg migrate` accepts `--host` and `--port`** (#135) — live mode *is* the
  dev server, but `migrate` parses its own flags, so `--watch --http --port
  8889` was rejected as an unknown flag after the project had already been
  scaffolded. A port that is not a number is reported rather than quietly
  falling back to 8888.

### Changed
- 🧭 **`--content` says what it costs** (#134) — the help and
  [docs/MIGRATE.md](docs/MIGRATE.md) now state that naming `--content` at all
  opts every *unlisted* kind out, which is how `--content pages,posts,media`
  quietly left a theme's own post types and the readers' comments behind. And
  passing wpexporter's own flags (`--no-custom-types`, `--no-comments`) to
  `ssg migrate` is answered with the `--content` equivalent instead of a bare
  "unknown flag".

### Security
- 🔐 **golang.org/x/image 0.45.0** (was 0.44.0) — GO-2026-6222; govulncheck
  reports it reachable from this code, which decodes user images on every build
  with `webp`/`avif` output or responsive variants. `golang.org/x/text` came
  along to 0.41.0 as its dependency.

### Tests
- 🧪 `internal/migrate` back to **100%** — the port walk's fallbacks (a listener
  whose address is not TCP, an unparseable one, an unchanged port) and the
  "recognised but undeliverable kind" path, which went dormant when comments
  gained a real export. It is exercised by declaring such a kind for the length
  of a test, so the machinery that keeps the next one from being dropped in
  silence stays honest instead of rotting until someone needs it.

## [1.8.32] - 2026-08-14

### Changed
- 🖼️ **Migrations download only the media the content points at** (#130) — a
  WordPress library keeps every crop of every image ever uploaded, plus whatever
  a since-removed plugin left behind, so a migration that took all of it copied
  gigabytes the new site never links to. Featured images and in-content media
  still arrive (with their size variants); **`--all-media`** takes the whole
  library, as before.

### Fixed
- 🧮 **An `analytics` block with unusual values no longer fails the build**
  (#131) — a migrated site did not build *at all*: wpexporter reports every id
  it finds per vendor, so `"analytics": {"google_tag_manager": ["GTM-…"]}` met a
  `map[string]string`, and since metadata.json is read before anything else the
  whole build died — no pages, no posts, no menu — over an optional block that
  renders only when `analytics: true`. An export may report a vendor's id as a
  list (the same container found in the head and again in a plugin's footer) or
  as a number, so the block is now read leniently: the first usable id per
  vendor wins, a value that cannot be read as an id is dropped, and only a
  malformed block — one that is not an object — is an error. A tracking id the
  generator does not understand is not worth a site that does not build.


## [1.8.31] - 2026-08-13

### Added
- 🩹 **`ssg repair`** — finds source Markdown whose markup is indented four
  columns or more, which CommonMark renders as a literal code block, and with
  `--fix` rewrites it in place. This is what a WordPress page builder leaves
  behind: Elementor indents its nested `<div>`s with tabs, the exporter turns
  `</p>` into a blank line, the blank line ends the HTML block — and the visitor
  reads `</div>` in monospace down the middle of the page while the build reports
  success. Dry run by default (exit 1 on findings, so CI can gate on it); front
  matter, fenced code blocks and list continuations are never touched.
- 🔎 **`check_markup`** reports the same defect on every build, naming the source
  file and line. It is the one check that is **on by default** (`warn`): the
  others weigh a judgement call, while this one reports content that provably
  does not render as written. Silent when there is nothing to report. Turn it off
  with `check_markup: ""` or `--no-check-markup`; `strict` fails the build.
- 🪪 **`title`, `description` and `colors` configuration keys**, reaching
  templates as `.Site.Title`, `.Site.Description` and `.Site.Colors.<role>`. The
  palette is also emitted as CSS custom properties (`--ssg-color-primary`, …) on
  `:root`, and stands in for `<meta name="theme-color">` when neither the theme
  nor the export declared one. Values crawled from another site are validated
  before they reach the stylesheet.
- 🚚 **`ssg migrate` completes the config from the export.** After the fetch it
  reads `metadata.json` and fills in `title`, `description`, `timezone` and
  `colors` — what the source site says about itself, which the migration already
  collected and then dropped on the floor. It only ever fills in keys the config
  does not have, so an author's decision is never overwritten, and the file is
  edited as a YAML document, so comments and key order survive. The first build
  of a migrated site now carries its own name and palette. Needs wpexporter
  1.8.2+ for the palette; earlier exports simply have no colours to read.

- 📦 **`ssg migrate` stopped hauling the whole media library (#130).** It now
  passes `--relevant-media-only`, so a migration takes the files the content
  actually references: on one real site 359 files / 12 MB instead of 5,255 /
  197 MB, of which only 74 were ever referenced — and ssg generates its own
  responsive variants anyway. `--all-media` opts back into everything.
- 🧩 **`--content custom`** selects the post types a theme or plugin registered
  (Services, Portfolio, Team — wpexporter 1.8.2+). They are content, so a
  `--content` list that does not name them turns them off like any other kind
  (#130).

### Security
- 🔐 **Go 1.26.6** (was 1.26.5) — govulncheck reports seven standard-library
  advisories reachable from this code on 1.26.5, among them GO-2026-5972
  (`encoding/asn1`, reached through `ssh.ParsePrivateKey` in the SFTP deploy)
  and GO-2026-5026 (`net/http` punycode handling, reached by every outbound
  request: MDDB, theme downloads, the proxy endpoint). All are fixed in 1.26.6.
  Building from source now needs Go 1.26.6 or newer.

### Fixed
- 🔇 **A config that could not be completed said nothing** — when `ssg migrate`
  found the site's title, description or palette but failed to write them back
  (a read-only config, a full disk), it reported no keys applied and no reason,
  leaving the operator to look for values the file never got. The failure is now
  named on stderr; the migration itself still succeeds.
- 📄 **Migrated pages that rendered their own markup as text.** The root cause is
  in the exporter (fixed in wpexporter 1.8.2), but existing content is repaired
  in place with `ssg repair --fix` rather than requiring a re-migration.


## [1.8.30] - 2026-08-13

### Fixed
- 🧭 **`--content` no longer strips a migrated site of its navigation** —
  `ssg migrate wordpress <url> --content pages,posts,media` used to disable
  menus, tags and users too (anything not listed), so the site came up without
  a menu, without category names and without authors. Site **metadata** (tags,
  users, menus) now always ships; `--content` selects *content*. Drop it
  explicitly with `no-menus` / `no-tags` / `no-users`.
- 👁️ **`ssg mcp --http` actually serves the site** — the flag was parsed into
  the config and then ignored, so an assistant reworked a theme nobody could
  look at. The preview now starts with the MCP server, announces its address on
  stderr (stdout belongs to JSON-RPC) and refreshes on every MCP rebuild —
  including the build-error overlay.
- 🔤 **HTML entities in titles, excerpts and descriptions** — a WordPress
  export carries them legitimately (the REST API serves `title.rendered` as
  HTML), so "Domowe Kino &#8211; Warszawa" reached `<title>`, meta
  descriptions, og:title, feeds and JSON-LD verbatim. Plain-text frontmatter
  fields are now entity-decoded at parse time. Body markup is untouched: there
  the entities are the author's.

### Added
- 🎯 **The site's marketing wiring now survives a migration** — `metadata.json`
  may carry `marketing` (favicon, apple-touch-icon, theme colour, `og:site_name`,
  default `og:image`, `twitter:site`, social profiles, search-console and
  business-manager verification tokens) and `analytics` (GTM, GA4, …), written
  by wpexporter's crawl. ssg loads both, exposes them to templates as
  `.Site.Marketing` / `.Site.Analytics`, and — with `seo: true` — injects the
  icons, social defaults and verification tags the theme did not already
  provide. Tracking snippets need the new **`analytics: true`** key: running
  third-party JavaScript on every page is the site owner's decision, not a side
  effect of migrating content. The build prints one line naming what it
  inherited.

### Changed
- 🎯 **Migrations now ask wpexporter (≥ 1.8.1) for the SSG format** —
  `--ssg-sections` emits the `## Excerpt` / `## Content` markers this parser
  reads and drops the leading H1 that duplicated every page's title, and
  `--assisted-crawl` fills `metadata.json`'s `marketing` and `analytics`
  blocks (GTM/GA4 ids, verification tokens, social profiles, favicon,
  og:image) — data a migration cannot reconstruct afterwards. Skip the extra
  crawl with **`--no-crawl`**.
- 🤖 **Migration and `ssg mcp` now print how to connect an assistant** — the
  MCP server speaks stdio, so the client launches it; "run `ssg mcp`" left
  people with a server nobody talked to. Both now print the registration line
  (`claude mcp add ssg -- ssg mcp`) and a Claude Desktop JSON snippet carrying
  the project directory.

## [1.8.29] - 2026-08-12

### Fixed
- 📦 **`ssg migrate wordpress` in the snap** (#114) — the snap now bundles the
  `wpexporter` engine, so migration works out of the box after
  `snap refresh static-site-generator`. Previously it always failed with
  "wpexporter not found in PATH" even when the tool was installed on the host:
  strict confinement sees only the snap's own rootfs, and installing the
  `wpexporter` snap cannot help either, because a snap may not execute another
  snap (`cannot join mount namespace of pid 1`). Same treatment `cwebp` already
  gets for WebP output.
- 📝 **Wrong install command** — the missing-engine error and
  [docs/MIGRATE.md](docs/MIGRATE.md) pointed at
  `go install github.com/tradik/wpexporter@latest`, which cannot work: the
  module root is not a main package. The correct path is
  `github.com/tradik/wpexporter/cmd/wpexporter@latest`. Inside a snap the
  message no longer suggests installing anything by hand — it says the engine
  ships with the snap and the snap needs refreshing.

## [1.8.28] - 2026-08-12

### Added
- 🚚 **`ssg migrate <provider> <url>`** (GO-100) — one command from a live site
  to a working SSG project. The built-in `wordpress` provider orchestrates
  [wpexporter](https://github.com/tradik/wpexporter) (discovered on `PATH`
  like `cwebp`; a missing binary explains how to install it), scaffolds the
  project when none exists (never overwriting files), pulls the selected
  `--content` kinds (`pages,posts,media,tags,users,menus,products`) into the
  native content model and builds. With **`--watch --http`** the migration
  runs LIVE: the server starts first and prints its address, content lands
  incrementally while auto-reload shows the site filling up in the browser,
  and the final report points at `ssg mcp` for an AI-driven template rebuild.
  Requested-but-unsupported kinds (`comments`) are reported as skipped, never
  silently dropped. See [docs/MIGRATE.md](docs/MIGRATE.md).

### Fixed
- 🛡️ **`migrate` no longer falls through to positional arguments** — before,
  `ssg migrate wordpress https://example.com` was silently parsed as
  `<source> <template> <domain>`, pretended to build and started the server
  on a nonexistent project. The verb is now fully claimed; a source directory
  literally named `migrate` still builds via `--source=migrate`.

### Tests
- 📈 Project coverage raised from 76.8% to 79.9% (owner's orders: +2pp) —
  branch-level tests across `cmd/ssg` (live-reload hub and SSE, server
  access-control and TLS listener modes, form-endpoint delivery failures,
  cache CLI error paths, archive error paths, bare `--check-*` flags),
  `internal/generator`, `internal/fetch`, `internal/config`,
  `internal/externalsource`, `internal/endpoints`, `internal/images` and
  `internal/mcp`; new `internal/migrate` lands at 98.8%.

## [1.8.27] - 2026-08-12

### Added
- 🗃️ **Unified build cache** (GO-091) — one engine (`internal/cache`) under every
  disk cache, one root (`.ssg-cache/`), and a new CLI: **`ssg cache stats`**
  (entries/size per namespace), **`ssg cache clean [--namespace=X]`** and
  **`ssg cache gc [--dry]`** (reclaims expired external-source entries; image GC
  stays with `--images-gc`, which owns the build manifest). External-source
  cache writes are now atomic (temp+rename), so a crash mid-write can no longer
  leave a torn payload. The AI cache moved from `.ai-cache/` to
  `.ssg-cache/ai/` with a read-fallback and **migrate-by-copy** — existing AI
  results are preserved byte-for-byte, never regenerated. Image cache keys are
  golden-tested and unchanged: no reconversion storm on upgrade.

## [1.8.26] - 2026-08-11

### Fixed
- 🔗 **markdown_publish flat URLs** (#116) — posts carrying a flat `link:
  /slug.html` (typical of a WordPress export) now publish a `/slug.md` twin,
  appear in `llms.txt`, and get a `<head>` alternate pointing at that file
  instead of a non-existent `index.md`. No more self-reported "broken link →
  index.md" warnings; the alternate is suppressed when no Markdown copy exists.
- ✂️ **frontmatter `excerpt:`** (#115) — a frontmatter `excerpt:` now reaches
  `page.Excerpt` (section `## Excerpt` still wins, then frontmatter, then
  `auto_excerpt`), so migrated content stops shipping empty meta descriptions,
  card summaries and feed summaries. `auto_excerpt` also derives a summary from
  content that opens with a raw-HTML block (e.g. WordPress `<p class="wp-block…">`).
- 🖼️ **root `.Content` renders** (#118) — in page/post templates `.Content` is
  now the rendered HTML, so `{{ .Content }}` no longer ships raw Markdown; and
  `safeHTML` accepts an already-rendered `template.HTML` value, so both
  `{{ .Content | safeHTML }}` and `{{ .Post.Content | safeHTML }}` work.
  Sanitisation (`--sanitize-html`) is preserved.
- 📦 **snap: WebP under strict confinement** (#114) — the snap now bundles
  `cwebp` (and `avifenc`) via `stage-packages`, so `webp: true` works without the
  host's tools, which strict confinement hides. The missing-tool error explains
  the snap case.

- 🏷️ **GitHub Action `@v1` stale** (#120) — the release workflow now re-points the
  floating major tag (`v1`) to each release's commit, so `spagu/ssg@v1` always
  ships the current `action.yml`. Inputs added later (e.g. `config`) are no longer
  silently dropped for `@v1` users.

### Documentation
- **Template helpers** (#117) — corrected `sortBy` → `sort` in the engine-support
  table; documented that `sort` needs a slice or string-keyed map and pointed
  int-keyed taxonomy maps (`.Site.Categories`) at `taxonomyTerms`; documented the
  `search-index.json` schema.

## [1.8.25] - 2026-08-11

### Added
- 🤖 **Markdown for agents** (`markdown_publish`, GO-085) — publishes a clean
  Markdown copy of every page in both agent-friendly locations (`/page/index.md`
  and the flat `/page.md`), links it from the page `<head>` as a `text/markdown`
  alternate, and writes a root `llms.txt` index. SSG is Markdown-native, so the
  published copy is the authored source, not an HTML round-trip — ideal for
  language models and agents (including ChatGPT Search) that consume Markdown.
- 🧹 **`clean_special_chars`** (GO-086) — normalises the "smart" Unicode AI tools
  emit (curly quotes, en/em dashes, ellipsis, non-breaking and zero-width
  spaces) to plain ASCII across all rendered content. Targets a fixed Western
  allowlist only: **Chinese, Japanese, Korean and every other script — and CJK's
  own full-width punctuation — pass through untouched.** Opt-in.
- 🔤 **`output_encoding` / `output_encoding_sections`** (GO-087) — choose the
  text-output encoding (`utf-8` default, `utf-16le`, `utf-16be` with BOM),
  globally or per content section (longest-prefix, like `schema_defaults`). All
  encodings are Unicode, so CJK round-trips losslessly.
- 🗂️ **`home_pages_limit` / `home_posts_limit`** (GO-088) — cap the guide and
  post cards on the home page (default 6) with a "see all" link, so the landing
  page stays uncluttered.
- 🕷️ **`robots_rules`** (GO-089) — explicit per-crawler `robots.txt` directives,
  so a site can spell out its policy for AI and search crawlers (GPTBot,
  OAI-SearchBot, Googlebot…). Empty keeps the allow-all default.

## [1.8.24] - 2026-08-10

### Added
- 🧩 **`check_schema`** (#111) — validates the JSON-LD each page emits against the
  properties search engines require, alongside the existing `check_*` validators
  and with the same `warn`/`strict` modes. Incomplete structured data is
  rejected silently from the author's side: the build succeeds, the page ships,
  the rich result never appears, and the feedback arrives weeks later in Search
  Console. Nested objects are checked too — an `Offer` missing `priceCurrency`
  invalidates the `Product` around it. An unrecognised `@type` passes silently,
  so the generality `schema:` exists for is not taken away, and only required
  properties are checked, because warning about optional ones trains people to
  ignore the warning.
- 🏷️ **`schema_defaults`** (#110) — structured-data defaults per content section,
  so a section carries its `@type` without every file repeating it. Site-wide
  `schema:` cannot: it applies to every page, so a home-page
  `SoftwareApplication` would stop each post being a `BlogPosting`. That left the
  type to be written into each file — a hundred recipes meant a hundred copies.
  Keys match the page's directory relative to the source folder by prefix,
  longest first (the same rule as `link_rewrites`), with `home` reserved for the
  site root. Precedence: `schema:` < derived < `schema_defaults` < frontmatter —
  section defaults outrank the derived type because overriding it is the point,
  while a page's own `schema:` still wins over its section.

### Changed
- 🧭 **The guide sidebar follows the reading path** — it listed pages in
  `.Site.Pages` order, which is by title, so "SSG Installation Guide" landed in
  the middle. Order now comes from `variables.docs_nav_order`; a guide missing
  from that list still appears, after the ordered ones, so a new file is never
  hidden by forgetting to add it.

### Documentation
- 🖼️ **Themes get a gallery** — `docs/TEMPLATES.md` is split into the themes you
  can use as they are and how to write one. The four bundled themes are cards
  with real screenshots, built and captured from this repository, and `imd` is
  listed at all for the first time. Downloading a theme gets its own section,
  including that an archive laid out under `layouts/` — the conventional Hugo
  shape — is converted during extraction.
- 🧭 **A sidebar on every guide** — landing on a guide from search left no way to
  reach the others except returning to the home page: the header carries a
  hand-picked few and the full set existed only in the index card grid. Built
  from `.Site.Pages`, so a new file appears with no edit, and the current page
  carries `aria-current`.
- 🏷️ **Three flags reached `--help`** — `--strict`, `--route-manifest` and
  `--notify` were accepted by the parser but absent from the help output, so the
  only way to find them was the source. Errors in this CLI point at `--help`,
  which makes an unlisted flag effectively absent. Found by auditing the parser
  against the help text; the reverse direction and all 198 config keys, 66
  template helpers and 5 subcommands came back clean.
- 📄 **`toJSON` documented** — the helper `ssgtheme` uses to hand a config block
  to a client script, and the one pattern the cookie-consent worker recommends.

### Changed
- 🧱 **Home page rewritten** — the H1 leads with the category and project name
  rather than a tagline, since it is the page's one indexable heading; the
  benefit line moves directly beneath it. A three-pillar section covers build
  speed, direct database reads and build-time AI, each with a figure that is
  checkable from this repository. `Install` joins the navigation in second
  place — it is the first thing a new visitor does.

### Documentation
- 🤖 **`docs/MCP.md`** — a reference for the `ssg mcp` server aimed at AI agents:
  both roles with every tool and its CAN/CANNOT contract, the presentation-key
  allow-list, watch mode as the feedback loop, and the branch → commit → PR
  write-back. MCP was previously described only inside the configuration
  reference and a blog post, so an agent had no page to read before deciding
  whether the server could do what it needed.

### Fixed
- 🏠 **The home page emitted no structured data** (#109) — `seo: true` injects
  JSON-LD, OpenGraph and hreflang for posts and pages, but the render transform
  applies the SEO block only when a page context exists and the index was
  rendered without one. So the page a crawler reaches first, and the only
  sensible home for site-level types, had nothing — and `derivedLD`'s `WebSite`
  branch was unreachable, since the sole page that selects it never arrived.
  Site-wide `schema:` defaults did not reach the home page either. The same
  shape was fixed for feed autodiscovery in #86; this closes it for SEO. A
  paginated `/page/2/` declares its own URL rather than being canonicalised onto
  page one.

## [1.8.23] - 2026-08-08

### Fixed
- 🧨 **`--minify-js` deleted code inside string literals** (#106) — comment
  stripping was a pair of regexes, which cannot tell a comment from the same
  characters in a string. `return "/*" + "x" + "*/"` minified to `return ""`:
  the scan started at the `/*` in the first literal and ran to the `*/` in the
  third, taking the closing quote with it. That example still parses, so the
  build reported success and the behaviour changed silently; on a vendored
  bundle whose CSS-comment parser holds `/*` in strings, the output had an
  unterminated string and the browser refused the file — with minify,
  fingerprint and every `check_*` validator passing. Replaced with a scanner
  that tracks strings, template literals (including `${}`) and regex literals,
  and that keeps a comment whenever it cannot be sure. CSS gets the same
  treatment, since `content: "/*"` is legal there.
- 🔗 **`rewrite_md_links` rewrote absolute external URLs** (#107) — any href
  ending in `.md` was matched on its basename, so a link to a page's own history
  on GitHub became a link to the page containing it. `check_links` passes, since
  the target exists, so nothing reported it. Links with a scheme or a `//`
  prefix are now left alone: an absolute URL to another host cannot be an
  in-repository link.
- 🧭 **`rewrite_md_links` and `check_orphans` ignored `pretty_urls`** (#107) —
  the same gap #103 closed for canonicals. The rewriter emitted `.html` while
  `check_redirects` correctly reported that link as one the host redirects, and
  the author could not fix it in the Markdown without abandoning the feature.
  `check_orphans` compared the pre-normalisation path, so with `pretty_urls:
  strip` a nav linking `/validator` left every page reported as an orphan while
  `check_links` resolved the very same links.

## [1.8.22] - 2026-08-08

### Fixed
- 🔗 **`pretty_urls` did not reach what a page says about itself** (#103) — it
  fed link checking only, so a site on a host that strips extensions published
  canonical tags, `og:url`, JSON-LD and a sitemap naming URLs that `308` — the
  one thing a canonical must not do. Invisible locally, because resolving
  against the output directory is not how the host answers, and easy to miss
  because `check_redirects` reported the links *between* pages while staying
  silent about each page's own declared identity. It now also decides those.
  Feed entry IDs deliberately keep the raw form: a reader keys an item on its
  id, so rewriting them would re-deliver every post already read.
- 🧭 **`pretty_urls` assumed a trailing slash** (#103) — Cloudflare Pages strips
  `.html` and adds **no** slash, so the target `check_redirects` suggested was
  itself a URL Pages would redirect. It is now a mode: `off`, `strip` (Pages) or
  `strip-slash`. **`true` and `false` keep meaning exactly what they meant** —
  `true` is `strip-slash` — so no existing config changes behaviour by being
  re-read. Building with `deploy: cloudflare` and `strip-slash` warns, because
  that pairing now publishes canonicals the host redirects.
- 📅 **`formatDate` formatted nothing** (#98) — every non-string fell through to
  `Sprintf("%v")`, and `Page.Date` is a `time.Time`, so themes rendered Go's
  debug form (`2017-05-13 20:36:46 +0000 UTC`) — including inside `datetime`
  attributes, where it is not valid HTML. `formatDatePL` took a `time.Time` and
  formatted it properly, so a Polish theme looked right while an English one did
  not, which is what kept it hidden. It now formats, takes an optional layout
  (`{{ formatDate .Date "2006-01-02" }}`), and renders a zero time as empty
  rather than `1 January 0001`. Strings are still passed through unchanged.
- 🔗 **`related` was registered twice under one name** (#99) — two different
  functions shared the key and the merge after the map literal silently won, so
  the documented three-argument form was unreachable and every post failed to
  render with an arity error, while the build still reported success and simply
  had no post pages. `related` keeps the two-argument behaviour that actually
  ran; the collection form is now `relatedIn`. Helper merges report a name that
  is already taken, so this cannot recur silently.
- 🚦 **`410` redirects are dropped by Cloudflare Pages** (#102) — `410` is a
  Netlify extension; Pages honours 301/302/303/307/308 only and ignores the rest
  without a word, so the path keeps answering `200` while the rule reads as
  handled. Building with `deploy: cloudflare` now warns. `303` was also missing
  from the accepted set, so a valid rule drew an "unsupported status" warning.
  The docs said `301/302/307/308/410` for every platform; corrected.
- 🔏 **`fingerprint` double-hashed assets when the output was not cleaned**
  (#95) — the step reads the output directory, so a rebuild treated its own
  previous output as fresh input: `style.<hash>.css` became
  `style.<hash>.<hash>.css` while the original lingered, and the HTML was
  rewritten to a name the pages no longer referenced. `--clean` hid it by
  emptying the directory first, which is why it only showed on rebuilds — and
  why `--watch`, whose rebuilds are in place, hit it on every save. The
  previous build's `assets-manifest.json` now identifies its own output, which
  is removed rather than hashed again; this also bounds a directory that
  otherwise kept every historical hash of every asset forever. A name matching
  `name.<hash8>.ext` with no manifest to confirm it is skipped but **not**
  deleted, since a theme may legitimately ship such a name.

### Added
- ⚙️ **A `config` input for the GitHub Action** (#104) — the action exposed the
  three positional arguments and a subset of flags, with no way to say "use the
  `.ssg.yaml` I already have". Everything a real site keeps there — `redirects`,
  `worker`, `variables`, the `check_*` validators — has no input equivalent, so
  the action could not build a config-driven site at all, and the mismatch only
  surfaced after writing a workflow that quietly ignored half the configuration
  and deployed anyway. With `config` set, `source`/`template`/`domain` become
  optional; flags are passed through so the CLI resolves precedence.
- ✂️ **`trimPrefix` / `trimSuffix`** (#103) — a theme could test for an affix but
  not remove one, so stripping `.html` was impossible inside a template.
- 🚧 **A generated `404.html`** (#102) — static hosts answer an unmatched path
  by falling back to `index.html` **with a `200`** unless the output has a
  `404.html`, so every dead URL read to a crawler as another live copy of the
  home page. That was the out-of-the-box behaviour for a first-class deploy
  target, and a migration trap: `next export` generates one, so a site moving to
  SSG lost proper 404s silently. A page slugged `404` still takes precedence;
  `not_found_off: true` (or `--not-found-off`) suppresses it.
- 🧩 **`append`** (#96) — add values to a list, so a theme can build a derived
  collection. `slice` only ever made a literal, which left an ordinary
  requirement — "list the sub-pages of this section" — with no direct
  expression in a Go template. The collection may be the first or the last
  argument, so both `append $kids .` and `$kids | append .` work; the input is
  never mutated. Available in shortcode templates too.
- 🔤 **`filter` gained `hasPrefix`, `hasSuffix` and `matches`** (#96) — these
  existed as standalone helpers but could not be used as filter predicates, so
  selecting pages under a path had to fall back to `contains`, which is
  substring-wise and also matches `/not-special/`. Applied to a non-string
  field they report the mistake instead of answering false.
- 🏷️ **`variables.gtm_id`** (#101) — the Tag Manager container ID was hardcoded
  in `ssgtheme`, which made it part of the theme rather than the site: lost on a
  theme update, and impossible to differ between two sites sharing a theme. It
  now mirrors `variables.gtag`. When `variables.cookie_consent` is also set the
  loader ships as `type="text/plain" data-consent-category="analytics"` so the
  consent worker starts it only after the visitor accepts — the container
  request is itself a third-party call, so a site running a banner should not be
  making it beforehand.

### Documentation
- 📚 **Four gaps that each required reading the Go source** (#100) — `.Author`
  is an `int` and `.Categories` is `[]int` (metadata IDs) while `.Tags` is
  `[]string` and `.Category` is a `string`, so the obvious template renders
  `2 · 3, 4`; the types and the `getAuthorName`/`getCategoryName` resolvers are
  now in the table. There is no `urlize`/`slugify`, and the taxonomy helpers
  were absent from the helper reference — both now cross-referenced. The
  built-in taxonomy names are `category`, `tag` and `series` (singular, not the
  frontmatter field names), and an unknown name returns `""` rather than an
  error. `variables.cookie_consent` is documented as the supported integration
  point it already was.

### Documentation
- 📈 **`docs/UPGRADING.md`** — every version-to-version step in one page, with a
  picker that narrows the list to what applies between your current version and
  today. Organised by what changed rather than by release, because 53 of the 63
  releases so far need no action and a section per version would bury the ten
  that do. The picker is progressive enhancement: without JavaScript it stays
  hidden and every step is shown.

## [1.8.21] - 2026-08-07

### Added
- 🔗 **`feed_autodiscovery: false`** — keep publishing feeds but stop injecting
  `<link rel="alternate">` into the HTML, for a theme that wants control over the
  links' order, titles or which feeds are advertised. A theme emitting its own
  feed link already suppressed injection; this is the explicit form, so the
  behaviour no longer depends on SSG noticing what the theme happened to render.
  Default `true` — existing sites are unaffected.
- 🧩 **`feed` template helper, plus `concat` and `flatten`** (#91) — a site could
  publish an aggregated feed but not *show* one. The merge, filters, dedupe,
  ordering and provenance labels were all computed, but only the feed writer
  could see them, and a template had no way to compose two collections
  (`slice a b` builds a list *of* two lists and nothing unnests it) — so an HTML
  page fell back to one section per source, the "two lists printed one after the
  other" that is not a merge. `feed "<path-or-name>"` returns a declared feed's
  items, so page and feed come from one computation and cannot drift; `concat`
  and `flatten` are the general tools, useful well beyond feeds.

### Fixed
- 📚 **Declared feeds were undocumented, and the config table was corrupted** (#92).
  `feeds:`, RSS output and the per-feed `title` appeared nowhere a reader would
  look: the table described `feed` as Atom-only and `--help` agreed, so someone
  reasonably concluded RSS was unsupported and wrote a converter instead. The
  sections added in 1.8.20 also broke the table they were inserted into — the
  `feed` row lost its description to the row below it — and **12 table rows across
  the docs carried an unescaped `|` inside inline code**, which splits a cell and
  shifts every column after it. Table repaired, pipes escaped, `--help` now points
  at `feeds:`, and two things are stated explicitly: a declared feed can be
  *named*, and SSG injects the autodiscovery tags itself so a theme must not
  hand-write them.

- 🐛 **`format: feed` rejected every feed fetched over HTTP** (#90) — the format
  was added to the parser but not to the transport's content-type allowlist, so
  `accepted[format]` was `nil` and a real feed was refused before parsing. It
  blocked the headline feature of 1.8.20 outright: SSG could not read a feed it
  had generated itself. `format: changelog` (1.8.18) had the same gap. Both now
  list their content types — `feed` deliberately spanning Atom, RSS and JSON,
  since the parser detects the format from the payload and the transport gate
  must not be narrower than the parser. The tests covered the parser but used
  `type: file`, which never touches this gate; there is now a check that **every**
  supported format has an entry, so the class of bug cannot recur.

## [1.8.20] - 2026-08-07

### Added
- ↪️ **`check_redirects` + `pretty_urls` — links that only resolve through a host
  redirect** (#87). `check_links` resolves against the output directory, which is
  not how a host answers, so a link can pass and still cost every visitor a round
  trip; one `.html` link in a shared footer puts the whole site through one.
  `pretty_urls` describes the host — it strips `.html` and appends a trailing
  slash — and makes link checking agree in **both** directions: `check_links`
  stops reporting `/docs/swagger` broken when the host serves it from
  `swagger.html`, and `check_redirects` reports the reverse with the destination
  named. Off for a plain object store, where the extensionless form is a genuine
  404 rather than a redirect, and the check then skips with a message rather than
  reporting shapes the host never rewrites.

- 🌍 **Feeds can now be read as well as written — and merged** (#89). `format: feed`
  on an external source accepts **Atom 1.0, RSS 2.0 or JSON Feed 1.1** and
  normalizes all three into one shape, with dates parsed into real timestamps.
  The format is detected from the payload rather than the declaration, since a
  `.xml` URL may be either and a redirect can change what arrives. A declared feed
  can then **aggregate** several inputs — other sites' feeds *and your own posts*
  — into one published feed: sorted newest first, deduplicated by URL, each item
  carrying a **provenance label** emitted as a category so an aggregate can be
  grouped by where things came from. Filters run **per source first, then
  feed-wide**, because what counts as noise depends on the feed it came from and
  that context disappears once everything is merged; `words` match the title and
  summary, `tags` match categories, and exclusion beats inclusion. `paginate:`
  splits a large archive into RFC 5005 `rel="next"`/`"prev"` linked pages, with
  page one keeping the declared path so a subscribed URL never moves.

- 📰 **`feeds:` — as many syndication feeds as a site needs, each with its own
  selection and format** (#86). `feed: true` publishes one Atom feed of every
  post, plus one per language and per taxonomy term; that is all-or-nothing, so a
  site with several content roots cannot offer "just the blog", and "the three
  tags that mean *release*" needs three subscriptions. A declared feed chooses
  **what goes in** (`source` folder, `categories`, `tags`, `type` — optional and
  combined with AND), **where it is written** (`path`) and **in what format**:
  **Atom 1.0**, **RSS 2.0** or **JSON Feed 1.1**, alongside per-feed `items` and
  `full_content` overrides. `feed: true` behaviour is unchanged.

### Fixed
- 📚 **`external_sources` examples were missing the `sources:` level** — wording
  introduced with `format: changelog` in 1.8.18. Sources live under
  `external_sources.sources:`, so the documented example, copied literally,
  produced `unknown configuration key` warnings and loaded nothing.

- 🗺️ **Excluding a page no longer drops every URL it emitted** (#88) — a regression
  from the 1.8.18 sitemap work. Exclusion was decided per **page** and read from a
  single output file, so a source emitting more than one URL had all of them
  judged by that one verdict. A page slugged `index` emits both `/` and `/index/`,
  so a theme marking the duplicate `noindex` — or canonicalising it away under
  `sitemap_prune_canonical` — silently removed **the site root** from
  `sitemap.xml`, which is far worse than the duplicate it was fixing. Each `<loc>`
  is now judged against the file actually served at that URL: `/` against the root
  `index.html`, `/index/` against `index/index.html`. Before 1.8.18 a theme-set
  `noindex` did not affect the sitemap at all, so this could not happen.

- 🔗 **Feed autodiscovery now covers every feed, and every page** (#86). One
  `<link rel="alternate">` per published feed, with its own MIME type and title —
  a reader offering a choice reads exactly those links, so advertising four feeds
  behind a single Atom link hid three of them. The links were also injected by
  the SEO block, which only runs for pages carrying a page context, so the **site
  homepage — the first place a reader or subscription tool looks — advertised no
  feed at all**. A theme that provides its own link is still left alone.

## [1.8.19] - 2026-08-06

### Added
- 🧩 **`raw` (alias `html`) template helper** (#83) — a plain `template.HTML` cast
  for markup that comes from data: inline SVG, a pre-rendered snippet, an embedded
  config blob. `safeHTML` is not interchangeable: in a page template it runs the
  **Markdown pipeline** (right for `.Content`), while the shortcode func map
  defines it as a bare cast — the same name meaning two things. Passing SVG
  geometry through it wrapped the fragment in a `<p>`, which is invalid inside
  `<svg>`, so the icon silently did not draw.
- 📦 **`static_sources:`** (#84) — more than one verbatim passthrough root,
  mirroring `content_sources:`. One `static_dir` forces either a committed
  duplicate that drifts or a staging script every contributor has to know about,
  which is untenable when the files a site publishes already live elsewhere in the
  repository and are read there by tests and CI. Each entry keeps its own name so
  existing public URLs keep resolving (`path: xml` serves `/xml/…`); `dest:` places
  it elsewhere and `dest: "."` spreads a directory's contents at the output root,
  the way `static_dir` behaves. Copied after `static_dir`; a later entry wins.

### Fixed
- 🔗 **`link:` no longer has `page_format` appended to it** (#81) — a page whose
  frontmatter set `link: /validator.html` was written to `validator.html.html`
  under `page_format: flat`, and to a directory literally named `validator.html/`
  under `directory`, with the sitemap advertising `/validator.html/`. `link` is
  documented as the highest-precedence URL source, so a path that already names a
  file is now final: no second extension, no trailing slash. Links without an
  extension are unchanged, and a dot that is not an extension (`/spec/v1.0`) is
  still a directory.
- 📚 **`bundles:` documentation named paths that cannot work** (#79) — the example
  used bare filenames, but bundle names and sources resolve against the **output
  root**. Following it literally reported every source missing and wrote an empty
  bundle, which reads as a broken theme rather than a config mistake.
- 📚 **The theme-vs-generator SEO precedence is now documented** (#80) — `seo` is
  not all-or-nothing. A theme that emits its own Open Graph tags (to control
  `og:image`) still gets JSON-LD generated from frontmatter. Undocumented, that
  reads as "provide OG and you are on your own", so theme authors hand-write
  structured data SSG would have produced.
- 📚 **`TEMPLATES.md` implied the field table applies under `.Page`/`.Post`** (#82)
  — wording introduced in 1.8.17. It does not: `.URL`, `.CanonicalURL`,
  `.OutputPath`, `.TOC` and `.Hreflang` are computed for the template root and have
  no struct field behind them, so `.Page.TOC` fails at render, the page is skipped
  with a warning, and on a first build it looks like the content never loaded. The
  guide now separates root-only from nested values, gives the method equivalents
  (`.Page.GetCanonical .Domain`) and documents `.Extra` as the accessor for custom
  frontmatter.

## [1.8.18] - 2026-08-04

### Fixed
- 🔗 **`simple` theme: the canonical URL ignored the permalink scheme** — `post.html`
  and `page.html` hardcoded `https://<domain>/<slug>/`, so every post on a
  date-based permalink (the default) advertised a canonical pointing at a URL that
  does not exist: `/test-post/` for a page served at `/2025/01/01/test-post/`.
  Both now use the model's own `GetCanonical`, which follows the configured
  permalink scheme, and still honour an explicit frontmatter `canonical:`. Found
  while testing #78: pruning the sitemap on canonical mismatch silently dropped
  real posts, and the theme — not the check — was wrong.

### Added
- 🔎 **Three build-time checks over the generated HTML**, in the same shape as
  `check_links` (off / `warn` / `strict`, escalated by `strict: true`). Each
  targets a failure that is invisible today because the generator did exactly what
  it was told.
  - **`--check-images` / `check_images`** (#75) reports images with **no `alt`
    attribute**. It never generates alt text: an invented description reads as
    authoritative while being wrong, which is worse for a screen-reader user than
    silence. `alt=""` is the correct treatment for a decorative image and stays
    silent; `strict-decorative` opts into reviewing those too.
  - **`--check-meta` / `check_meta`** (#76) requires a non-empty `<title>` and meta
    description on indexable pages, skipping `noindex`. Catches the whole-site
    failure where a theme interpolates a field that is always empty and every page
    ships a blank tag. Title and description **lengths** are advisory notes, never
    build failures, and the ranges are configurable via **`meta_limits`** —
    `title_min`/`title_max`/`description_min`/`description_max`, where unset means
    the built-in default and an explicit `0` disables that bound.
  - **`--check-orphans` / `check_orphans`** (#77) reports indexable pages nothing
    links to. Only `<a href>` counts — every page links to itself through
    `<link rel="canonical">`, so counting all references would make nothing an
    orphan; self-links, `noindex` pages and the site root are ignored.
- 🧹 **`content_exclude`** (#74) — globs for Markdown under `content_dir` that must
  not be loaded as a page. Matched **before** parsing, so a data file whose front
  matter is valid for its own purpose but unparseable as a page is skipped cleanly
  instead of warning and being silently dropped. `status: draft` cannot help there,
  because the failure happens while unmarshalling, before any status is read.
  `**` crosses directory separators; the full path, the content-relative path and
  the bare filename are all matched.

### Changed
- 🏷️ **`seo: true` now fills in a missing meta description** from the front-matter
  `description:` (#76). Nothing is invented — the author already wrote it, it just
  never reached the output. An existing but **empty** tag is rewritten in place
  rather than joined by a second one, since two description tags with a blank first
  is worse than the problem being fixed.
- 🗺️ **`sitemap.xml` no longer lists pages whose rendered HTML says `noindex`**
  (#78). The sitemap asks a crawler to index a URL the page itself declines, which
  search consoles report as an error. No configuration needed: the sitemap is
  written after rendering, so the answer is on disk wherever the `noindex` came
  from — front matter or theme. Pages whose canonical points at a **different** URL
  are kept by default and pruned only with **`sitemap_prune_canonical: true`**: a
  canonical disagreeing with the permalink is far more often a theme bug than a
  deliberate exclusion, and the shipped `simple` theme is itself an example, so
  pruning on it by default would silently drop real posts.

### Fixed
- 🎲 **`TestRenderParallelDeterministic` was intermittently failing** — it built
  its corpus twice, once per worker count, so the two builds read source files
  with different mtimes. A post with no explicit `modified:` takes its feed
  `<updated>` from that mtime, so whenever the two writes straddled a second
  boundary the feeds differed and the test failed on a difference it was never
  meant to measure. It blocked the 1.8.17 release tag. The corpus is now written
  once and both builds read it, leaving the worker count as the only variable;
  200 runs plus 60 under `-race` are clean (it previously failed roughly 1 run in
  30 under `-race`).

## [1.8.17] - 2026-08-04

### Changed
- ⚡ **Builds are up to 5.25x faster on large sites** (PERF-012 / PERF-013) — two
  costs that only showed up at scale. `copyColocatedAssets` listed a post's
  category directory **once per post**, so N posts sharing a directory did N
  scans of an N-entry directory: on a 2000-post corpus that single `os.ReadDir`
  was two thirds of the whole build. It is now read once per directory and shared
  (mutex-guarded for parallel render). `ComputeReadingStats` then became the
  largest cost at ~48%: it stripped markup with `regexp.ReplaceAllString` and
  called `strings.Fields`, running the regex engine over every page and
  allocating two throwaway strings per page just to count words. A single-pass
  scanner does it **7.8x faster with zero allocations** (was 47KB / 15 allocs per
  page), pinned to the original regex by a test over the awkward shapes plus 4000
  random inputs. Measured best-of-3 on an M2: 2000 posts 2.96s → 0.95s, 5000
  posts 12.07s → 2.30s, with the per-post cost now flat (~0.46ms) instead of
  climbing. Output is unchanged — golden byte-identical on all four corpora.
- 🎲 **`make determinism`** — builds every corpus sequentially and on a full
  worker pool, then compares the output trees file by file, so shared render
  state missing a lock or an ordering fails the build instead of surfacing as a
  bug report months later. It carries its own stress corpus (300 aliased posts
  with `link_rewrites`), because the shipped corpora are too small for the
  scheduler to vary — verified by re-introducing the fixed bugs: the shipped
  corpora alone caught none of them, the stress corpus catches the `_redirects`
  ordering and the lost-alias regressions. It complements `go test -race` rather
  than replacing it; the `link_rewrites` memo race is the reverse case, caught by
  `-race` while the output survives. **`make golden` and `make determinism` now
  both run in CI** — neither did before, which is how those bugs shipped.
- ⏱️ **`make bench`** — a new `scripts/bench-build.sh` generates a fixed-seed
  synthetic corpus (100/500/2000 posts by default, configurable) and reports build
  time per page, so throughput claims are reproducible on your own hardware.

### Fixed
- 📄 **`dynamic-taxonomies` and `external-sources` examples shipped broken output**
  — both post templates read `.Page.*`, but posts receive their model under
  `.Post`, so every generated post had an empty `<title>`, an empty `<h1>` and
  empty taxonomy footers. Both also printed `{{.Content}}`, which is the **raw
  Markdown source** — `safeHTML` is the helper that converts it — so readers got
  unrendered Markdown. Fixed in both examples, and the docs that let this happen
  are clearer: `docs/TEMPLATES.md` now spells out `.Page` in `page.html` vs
  `.Post` in `post.html` and warns that the mismatch fails silently, and
  `docs/TEMPLATE_HELPERS.md` describes `safeHTML` as what renders a Markdown body
  rather than merely an escaping escape hatch.
- 🔒 **Two more parallel-render races, found by auditing the whole render tree**
  after the alias bug below. `link_rewrites` memoized its sorted prefix list with
  an unguarded check-then-write, and it runs on the worker pool (the `safeHTML`
  template helper calls it during `ExecuteTemplate`), so concurrent pages raced on
  the slice header and could rewrite links against a torn or empty prefix list —
  intermittently masked depending on whether an earlier sequential render warmed
  the memo. The shared image processor had the same unguarded lazy init, kept
  correct only by a warm-up call placed before the pool. Both now build under a
  `sync.Once`. Alias stub files also moved out of the pool: writing them during
  rendering made the "alias collides with an existing page" check a race against a
  half-written output tree, so the warning appeared or not depending on timing and
  two pages claiming the same alias raced to write the same file. They are now
  recorded during rendering and written afterwards in sorted order, once every
  real page exists.
- 🐛 **Frontmatter `aliases:` silently lost redirects, and `_redirects` was not
  reproducible** — a regression from parallel rendering (1.8.15). Pages render on
  a worker pool, and each one appended its aliases to a shared slice with no
  synchronization: concurrent appends raced on the slice header and **dropped
  entries** (a 200-alias reproduction recorded only 170), so a migrated site
  could ship missing 301s without any warning. The arrival order was also
  scheduler-dependent, so identical content produced a **different `_redirects`
  file on every build** — 10 builds of the same site gave 9 distinct outputs.
  The append is now mutex-guarded and the collected aliases are sorted before
  emitting, so the file is byte-identical across builds and worker counts. The
  existing corpora never caught this because none of them use aliases; a test now
  drives the concurrent path directly and pins the ordering.
- 🔖 **`make version-sync` now covers every file that states the version** — the
  Docker image (build arg + OCI label), the man page, the install docs, the docs
  site and the theme README were bumped by hand each release, so `man/ssg.1`
  drifted a release behind and `--check` reported everything in sync. All five are
  now synced and, because CI already runs the check, drift in any of them fails
  the build. Patterns are anchored per line and require a semver, so a bump can
  never wander into neighbouring keys (`docs-site.yaml`'s analytics
  `version: "1"`) or into prose — a blog sentence naming the release that
  introduced a feature is a historical fact, not a version to sync.
- 📝 **Corrected a historical range in `snap/snapcraft.yaml`** — the note about
  the Snap Store freeze said it ran "through 1.8.16"; it was extended by each
  release's find-and-replace even though the fix landed in **1.8.13**. It now
  reads 1.8.6 → 1.8.12, with both it and the equivalent note in `homebrew.yml`
  marked as history that must not be bumped.

## [1.8.16] - 2026-08-02

### Added
- 📋 **`format: changelog` — a `CHANGELOG.md` as structured data** (#69) — a local
  file source with `format: changelog` parses the Keep-a-Changelog convention into
  `.ExternalData.<name>.versions`, `.latest` (first released version) and
  `.unreleased`, each with `version` / `date` / `released`, `sections` keyed by the
  lowercased `###` heading (`added`, `fixed`, …) and a flat `entries` list. Every
  entry is split into `title` (the leading bold run, rendered), `html` (the rest),
  `full`, `marker` (leading emoji) and `text` (raw Markdown), so a "What's New"
  panel is a `range` over the file you already edit at release time — no pre-build
  script, nothing to go stale. Both `## [1.8.16] - 2026-08-02` and
  `## 1.8.16 - 2026-08-02` headings parse; `-`/`*` bullets and wrapped entries are
  handled.
- 🔌 **`ssg mcp` — development MCP server (designer + content manager)** — a
  Model Context Protocol server over stdio that lets an AI assistant work on the
  site live during development, in two clearly-scoped roles: **designer**
  (`designer_*` — templates, partials, CSS, theme assets; cannot touch content or
  delete) and **content manager** (`content_*` — create/update/fix/delete
  Markdown; cannot touch templates or write non-Markdown). Every tool description
  states what the model can and cannot do, an always-present `help` tool restates
  the whole contract, and by default each change **rebuilds the site** — errors
  come back as the tool result so the assistant fixes its own mistakes.
  `--role=designer|content` exposes one role; `--no-watch` disables rebuilds. With
  `mcp.git` configured (account + `$ENV` token) the assistant also gets a safe
  **git write-back flow**: `git_new_branch` → edit → `git_commit` → human reviews
  → `git_open_pr` — edits never land on the base branch, only the
  content/template directories are staged, and the PR is opened only after
  explicit human approval. Without a token the `git_*` tools are not exposed.
  The designer additionally owns the **presentation keys in the config file**
  (`designer_config_read` / `designer_config_set`): a narrow allow-list — theme,
  mermaid, syntax highlighting, math, TOC, minification, fingerprinting,
  pagination, WebP — while every other key (secrets, deployment, server,
  endpoints, hooks, content and URL structure) is refused by construction. Edits
  preserve the file's comments and key order, and a change that leaves the
  configuration invalid is rolled back automatically.
- 🔗 **Related-posts template helpers** — `{{ range related . 5 }}` returns the
  posts most related to the current page by shared **tags and keywords** (ranked
  by overlap, then recency, then slug — deterministic, reads the already-loaded
  content, no network). `{{ range relatedFromMddb . 5 }}` does the same by
  querying the **mddb** corpus (a live `Search` filtered by the page's
  tags/keywords), so it can surface articles beyond the pages built into this
  site. See `examples/related-posts/` for the keyword, mddb and embeddings/vector
  approaches.
- ✉️ **Comments worker: email on a new comment** — set `COMMENTS_MAIL_URL` /
  `COMMENTS_MAIL_FROM` / `COMMENTS_MAIL_TO` (plus `COMMENTS_MAIL_KEY` for a bearer
  token) and the worker emails a moderation notice whenever a **non-spam** comment
  lands. Delivery is a JSON `POST` of `{from, to, subject, text}` — the shape
  providers like Resend accept, or point it at your own relay — sent in the
  background (`waitUntil`) so it never delays the submitter, with gateway errors
  logged rather than fatal. Spam is filtered silently and never mailed; unset ⇒
  no email.
- 📣 **Post-publish notifications** — announce each newly published (or changed)
  post to webhook destinations you define (`notifications:`), pointing them at a
  platform API, an automation service or your own endpoint; they receive the post
  as JSON `{slug, title, url, excerpt, date, tags}`. A **committed state file**
  (`notify_state`, default `.ssg-notifications.json`) dedupes on a content hash,
  so a post fires **once** — again only when its content changes — and it never
  sends unless you pass `--notify`, so dev builds stay quiet. Header secrets use
  `$ENV`; the delivery transport refuses private/loopback ranges at dial time
  (SSRF-hardened) unless `allow_private` is set; a failed destination retries next
  run.
- 🤖 **`[ai …]` content shortcode — ask an AI at build time** — a two-layer
  setup: **models** under `ai.models` are endpoints (url, `$ENV` key, model id,
  optional base system prompt, params), and **agents** under `ai.agents` are roles
  built on a model that layer a persona plus user-defined **`rules`** (constraints
  they must follow) and **`skills`** (jobs they apply). Ask from inside content
  with `[ai agent="writer" question="…" ifs="lang == en" fallback="…"]`, or invoke
  a bare model with `model="…"`. The answer is fetched **once** and
  **content-addressed cached** (`ai.cache_dir`, default `.ai-cache`) keyed by the
  effective request, so a build is deterministic and only re-queries when the
  question, model, rules, skills or params change — commit the cache and CI
  rebuilds identically with no key and no network. `ifs` is an optional guard over
  the page's fields with `AND`/`OR` and `==`/`!=`/`contains`/`>`/`<`/`>=`/`<=`;
  when it is false, or the query fails, the `fallback` text is used. Precedence is
  explicit agent → explicit model → `ai.default_agent` → `ai.default_model` → sole
  agent → sole model. Keys are read from the environment, never literals.

### Fixed
- 👀 **`--watch` now watches the configuration file** (#70) — editing `.ssg.yaml`
  during a watch session reloads the configuration and rebuilds with the new
  settings. Previously the watcher observed only content and templates and kept
  building from the configuration loaded at startup, so a changed theme or option
  silently did nothing until a restart — with no hint that it had been ignored.
  Command-line flags still take precedence over the file, exactly as at startup.
  A config edit that leaves the file unparseable is reported and the **last good
  configuration is kept running**, so a half-saved file never kills the session.
  The startup line now names every watched input, e.g. `👀 Watching for changes in
  content, templates, data, config (.ssg.yaml)...`.

## [1.8.15] - 2026-08-01

### Added
- ⚡ **Parallel page/post rendering (`--workers`)** — the HTML render loop, not
  just WebP conversion, now runs on the worker pool, so a content-heavy site
  publishes much faster (on the docs site here, `--workers=8` roughly halved the
  build). Pages are grouped by language and the shared site view is set **once**
  per language, so multilingual output stays correct; the render-time caches
  (markdown-conversion memo, shortcode templates, missing-translation warnings)
  are mutex-guarded, with the expensive markdown conversion kept outside the lock
  so it still parallelises. Output is byte-for-byte identical to a sequential
  build — verified with the race detector and the golden harness on every corpus.
  `build_workers` / `--workers=N` governs both render and WebP: unset = one per
  CPU, `N` = exactly N, `0` = off (sequential).

### Changed
- 🔗 **`rewrite_md_links` is now on by default** — a relative `.md` link in
  content is rewritten to its final output URL out of the box, since a raw `.md`
  link otherwise 404s or serves the source file. Set `rewrite_md_links: false` to
  opt out; the rewriting behaviour itself is unchanged.

## [1.8.14] - 2026-08-01

### Added
- ⚡ **Parallel builds (`--workers`)** — the build was fully sequential; WebP image
  conversion now runs on a worker pool, so an image-heavy site publishes several
  times faster on a multi-core machine. `build_workers` / `--workers=N`: unset
  uses the whole machine (one worker per CPU), `N` caps it (e.g. `--workers=2` on
  a shared box), `--workers=0` turns parallelism off (sequential). Each image is
  independent, so the output is byte-identical whatever the count — verified with
  the race detector and the golden harness. (The HTML-render loop stays sequential
  for now; it threads mutable per-language state through the template context, so
  parallelising it safely is a separate, race-audited change.)
- 🔌 **Portable server endpoints, self-hosted first** (#63, foundation) — a new
  vendor-neutral `endpoints:` block declares small server behaviours once, and the
  built-in server (`--http`) runs them natively in the single Go binary — no
  external runtime, works behind nginx/Caddy or the existing Docker image. Two
  types to start: `redirect` (a request-time 3xx, the dynamic complement to the
  static `_redirects`) and `proxy` (forward to an upstream, keeping its key
  server-side). The proxy resolves and vets the upstream IP itself and **refuses
  loopback/private ranges at dial time** — the same SSRF / DNS-rebinding guard the
  external-source client uses — with `allow_private: true` to opt in to a genuine
  self-hosted upstream. Pure-static builds are unaffected (empty `endpoints:` is a
  no-op).
  - **Platform adapters (plugin per file).** Set `endpoints_platform` and the
    build compiles the *same* `endpoints:` into a platform's functions — no
    rewrite. Three adapters: **Cloudflare** Pages Functions (`functions/<path>.js`,
    the same tree hand-written workers use, so there's no parallel mechanism),
    **Netlify** Functions v2 (each declares its own route, no `_redirects`
    wiring), and **Vercel** Edge Functions + a generated `vercel.json`. Each
    adapter is a self-contained, self-registering file, so a new target is one
    file. So an endpoint deploys unchanged to self-hosted, Cloudflare, Netlify or
    Vercel.
  - **`form` primitive.** A `form` endpoint accepts a `POST`ed submission, drops
    bots via a `honeypot` field, and delivers the collected `fields` as JSON to a
    `to` webhook (kept server-side), then `redirect`s the browser (or returns a
    small JSON ok). Works self-hosted (same SSRF-guarded delivery as `proxy`) and
    compiles to all three platforms — a contact form without a SaaS.
  - **`auth` guard.** An `auth` endpoint protects its `path` as a prefix with HTTP
    Basic auth (constant-time compare, password from an env var — never a literal),
    covering both endpoints and static files beneath it. Runs on the built-in
    server; adapters skip it (use the platform's own access control). The
    `worker:` migration is the remaining piece of this epic.
- 📋 **Content contracts: frontmatter schemas, strict mode, route manifest** (#62)
  — declare per-type frontmatter contracts in `content_schemas` (required fields
  plus `string`/`int`/`bool`/`date`/`url`/`list`/`enum` field rules) and the build
  validates every post and page against its type's schema, reporting each
  violation with file, field and reason. Violations warn by default; `strict`
  (or `--strict`) turns them — and internal link checking — into hard build
  failures, so a missing `author` or a renamed slug that orphans a link fails the
  build instead of shipping. `route_manifest` (or `--route-manifest`) writes
  `routes.json`: a sorted, deduplicated list of every generated route (posts,
  pages, and category/tag/series/author/custom-taxonomy archives) with its type,
  title, source and language — a machine-readable contract external tooling can
  diff. All opt-in; a plain build is unchanged.
- 🤖 **AI-first JSON-LD structured data** (#61) — with `seo` on, every page now
  emits richer Schema.org Linked Data derived from existing frontmatter with zero
  extra config, so AI agents and answer engines get machine-readable data without
  running JavaScript. Content types map correctly — blog posts → `BlogPosting`
  (with `headline`, `datePublished`/`dateModified`, `author`, `keywords` from
  tags, `mainEntityOfPage`), the home page → `WebSite`, other pages → `WebPage`
  (previously every non-post was mislabelled `WebSite`) — and every non-home page
  also gets a `BreadcrumbList` from its URL. Two override layers deep-merge over
  the derived data (most specific wins): site-wide `schema:` in the config (for a
  publisher/Organization on every page) and per-page `schema:` in frontmatter.
  `</script>` in any field is escaped, so untrusted titles can't break out.
- 🔀 **Per-page `alias_stubs` — 301 instead of a duplicate copy** (#65) — an
  `aliases:` entry has always emitted a `301` into `_redirects`; by default it
  *also* writes a meta-refresh stub copy (a fallback for hosts without server
  redirects). The site-wide `alias_stubs: false` that suppresses those stubs is
  now overridable **per page** in frontmatter, so a migrated legacy slug can
  consolidate to its canonical with a pure `301` (no 200-serving duplicate for
  crawlers) while the rest of the site keeps its stubs — or the reverse. The
  `301` is emitted either way.
- 📈 **ssgtheme: Google Analytics 4 (gtag.js), consent-aware** — set
  `variables.gtag: "G-XXXXXXXXXX"` and the theme injects gtag.js with **Consent
  Mode v2**: every storage type defaults to `denied`, and when the cookie-consent
  banner is present its `signal()` flips `analytics_storage` to `granted` once
  the visitor accepts. No `variables.gtag` → nothing is emitted (the theme stays
  generic; the measurement ID lives in the site config, never the shared theme).
- 💬 **Threaded replies on comments** (GO-084) — readers can reply to a
  top-level comment (one level deep). The widget shows a **Reply** button, nests
  replies under their parent, and the worker validates the parent is an approved
  top-level comment on the same page before storing it. A `parent_id` column is
  added automatically (auto-migrated on existing databases). Replies are
  moderated like any comment. New i18n strings (Reply / Replying to… / Cancel).
- 🚦 **One pending comment per person per thread** (GO-083) — a visitor who
  already has a comment awaiting review on a page can't stack up more (`429`);
  they can add another once theirs is moderated (approved, spam, or deleted).
  Keyed on the now-required email, case-insensitively, per URL. The widget also
  **hides the form after you post and keeps it hidden until your comment is
  approved** (remembered client-side per URL, with a 14-day fallback), instead of
  re-showing an empty form.
- 🗄️ **Comments worker self-initialises its D1 schema** (GO-083) — the worker
  creates its `comments` table (and indexes) on first use, so binding the D1
  database is the only setup step — no manual `wrangler d1 execute`. The
  statements are `IF NOT EXISTS` and run once per isolate, so it's a no-op
  thereafter; `schema.sql` stays for anyone who prefers to apply it by hand.
- 📥 **Import WordPress comments** (GO-083) — `workers/comments/tools/wordpress-comments.sh`
  (bash + `curl` + `jq`, no plugin) pulls comments from a WordPress site's public
  REST API and converts them to the import JSON, building each comment's URL from
  its post slug (`URL_TEMPLATE`, default `/blog/{slug}/`). It can print the JSON
  or `--post` it directly (chunked). Documented in the worker README, including
  the WXR-export fallback for pending/spam comments and emails.
- ✉️ **Comment email is now required** (GO-083) — the comment form marks email
  `required` and the worker rejects a submission without a valid email (`422`).
  Bulk import still treats email as optional (historical data). The i18n labels
  drop "optional" in all four languages.

- 🔐 **Docs site: Turnstile keys from GitHub secrets** (GO-082) — the docs-site
  deploy workflow now injects the Turnstile **site key** into the config from a
  GitHub secret at build time (the committed test key stays when it's unset), and
  pushes the **secret key** (plus optional moderation password / IP salt) onto
  the Pages project via `wrangler pages secret put`, so no keys live in the repo.
  The comments worker README documents the pattern, including that a D1 binding
  is a project setting rather than a secret.

### Changed
- ♻️ **Built-in taxonomies unified onto the registry** (#44) — the built-in
  `category`, `tag`, `series` and `author` archives are now driven by the single
  taxonomy registry (`generateTaxonomies`) instead of four separate top-level
  pipelines, so there is one place that renders every taxonomy. Output is
  **byte-for-byte identical** (verified by the `make golden` equivalence harness
  across the corpus, dynamic, multilingual and external fixtures): built-ins keep
  their legacy-compatible rendering — no taxonomy index page, no i18n path prefix,
  single-page archives, the `tag.html`→`category.html` template fallback, and
  skip-not-fail URL collisions. No user-facing change; a `Folded` definition flag
  marks a built-in migrated onto the registry.

### Fixed
- 🐛 **Social preview images follow the WebP conversion** (#64) — with `webp` in
  its default replace mode the original `.jpg`/`.png` is removed after
  conversion, but `og:image` (and the new `twitter:image` / JSON-LD `image`) kept
  pointing at the deleted file, so every share preview 404'd. The WebP reference
  pass now rewrites those social-image references to the emitted `.webp`, same as
  in-content `<img>`. SEO injection also now emits `twitter:image` and a JSON-LD
  `image` from `featured_image` (previously only `og:image`), so one field drives
  the whole preview. Absolute (`https://…`) references are still left untouched;
  use `webp_keep_original` for hardcoded ones.
- 🐛 **Moderation panel no longer double-prompts for auth** (GO-084) — the admin
  `401` carried a `WWW-Authenticate: Basic` header, so the browser popped its
  native login dialog on top of the panel's own password field. The header is
  gone (curl `-u` sends the credential proactively and doesn't need it), leaving
  just the panel's field.
- 🐛 **Docs site: widget assets no longer cached for a year** (GO-083) — a
  worker's client files (`/comments.js`, `/cookie-consent.js`, …) sit at the site
  root and are updated in place, but were served with the default one-year
  immutable asset cache, so a browser kept a stale copy (e.g. an old form label)
  long after a deploy. The docs-site config now serves them revalidating
  (etag-checked) via a `headers:` override, so updates propagate on the next
  visit. Any site with in-place-updated worker assets should do the same.
- 🐛 **Comments worker fails clean when D1 isn't bound** (GO-083) — every D1-backed
  endpoint (`GET`/`POST`/admin/import) now returns a JSON `503 comments not
  configured` instead of throwing a raw Cloudflare `500` when the `COMMENTS_DB`
  binding is missing. The widget also parses the response defensively, so a
  server error no longer shows as a misleading "network error".
- 🐛 **`ssg --deploy=cloudflare` now ships Pages Functions** (GO-082) — when the
  output has a `functions/` tree, SSG deploys via `wrangler pages deploy`, but it
  ran `wrangler pages deploy <output-dir>` from the current directory. wrangler
  compiles the `functions/` tree relative to its **working directory**, not the
  deploy-dir argument, so it uploaded the static assets *without* the Functions:
  the API then served `/api/*` as static (GET → 200 HTML, POST → 405) and every
  worker endpoint (comments, cookie-consent geo/log, …) was silently dead. SSG
  now runs wrangler **from** the output directory and deploys `.`, so the
  Functions are compiled and shipped. (Same working-directory rule already fixed
  for `--watch` in 1.8.13.)

### Documentation
- 📄 **TEMPLATES.md: theme asset output URLs** (#59) — documents that a theme's
  `css/`, `js/` and `images/` directories are copied to `output/css`, `output/js`
  and `output/images` (referenced as `/css/…`, `/js/…`, `/images/…`), that
  `media/` comes from the content source rather than the theme, and that a
  `static_dir` file overwrites a colliding theme asset (static is copied last).
  Previously a theme author had to read the generator source to learn this.

## [1.8.13] - 2026-07-24

### Added
- 🔑 **Comments moderation behind Cloudflare Access (SSO/JWT)** (GO-081) — an
  alternative to the shared moderation password: set `COMMENTS_ACCESS_TEAM` and
  `COMMENTS_ACCESS_AUD`, put `/comments-admin.html` and `/api/comments/admin*`
  behind a Cloudflare Access application, and the worker verifies the signed JWT
  Access forwards (signature against your team's JWKS, audience, issuer, expiry)
  instead of a password. Moderators sign in through your IdP; the panel detects
  the Access session and skips its own login. No shared secret to store or
  rotate. The password path still works when Access isn't configured.
- ⏱️ **Configurable fetch: `timeout`, `retries`, `retry_delay`, `on_error`**
  (GO-081) — a remote `include:` (and remote worker `source:`) previously had a
  fixed 30s timeout, no retry, and any failure hard-failed the build. Each remote
  include can now set its own `timeout`, `retries` (default 3), `retry_delay`
  (default 5s) and `on_error` (`fail`, the default, or `warn` to continue without
  it). A transient failure (network error, HTTP 429/5xx) is retried; a 4xx is
  not. Absent keys use the defaults, so existing configs keep working.
- 🚀 **`republish-trigger` worker** (GO-080) — one authenticated webhook,
  `POST /api/republish`, that fires a CI build on **GitHub**, **GitLab** or
  **Gitea**, so a headless-CMS "published" webhook, a cron or a `curl` redeploys
  the site without touching the repo. The caller proves itself with a shared
  `REPUBLISH_KEY` (constant-time check, header or query); the provider token
  stays server-side. GitHub uses `workflow_dispatch` (or `repository_dispatch`),
  GitLab a pipeline trigger token, Gitea a workflow dispatch — self-hosted hosts
  via `REPUBLISH_API_BASE`. GET is off unless opted in, and an optional KV
  binding debounces bursts into one build (`429` inside the window). Scaffold
  with `ssg new worker republish-trigger`.
- 🔒 **Auto-close idle comment threads** (GO-078) — a new
  `COMMENTS_CLOSE_AFTER_DAYS` var stops a thread accepting comments once that
  many days have passed since its last activity (the newest comment, or the
  post's publish date while it has none). Active discussions stay open; a post
  nobody has touched for a month locks itself. `GET /api/comments` reports
  `"closed"`, the widget then hides the form and shows a localised "Comments are
  closed" notice (existing comments stay visible), and `POST` returns `403
  comments closed` — checked before spending a Turnstile verification. The theme
  renders the post's publish date so empty old threads close too. `0`/unset
  keeps the previous always-open behaviour.
- 📥 **Bulk comment import** (GO-078) — an admin-only `POST /api/comments/import`
  takes normalised JSON (an array of `{url, author, body, email?, created_at?,
  status?}`) so a migration from Disqus, WordPress, Commento or a spreadsheet
  converts to one shape and posts once. Idempotent — each id is a content hash
  inserted with `INSERT OR IGNORE`, so re-running a file adds nothing new;
  invalid rows are skipped and counted, not fatal; up to 1000 per request.
  Imported comments default to `approved`. The moderation panel gains an
  **Import comments** box (file or paste) so it needs no curl.
- 🎨 **Mermaid diagram theme + background** (GO-079) — two new options,
  `mermaid_theme` (mermaid's built-in `default`/`neutral`/`dark`/`forest`/`base`)
  and `mermaid_background` (any CSS colour), tune diagram legibility. Diagrams
  are transparent by default, so on dark site chrome they were hard to read;
  `mermaid_background` boxes each one on a solid panel (padding + rounded
  corners), and `mermaid_theme` picks a matching palette. Both only affect pages
  that actually contain a diagram. The docs site now uses a white panel.
- 🌐 **Comments widget speaks the page's language** (GO-078) — the `comments`
  reader widget is now translated (en/pl/de/fr), picking the language from
  `<html lang>` exactly like the cookie banner, so a post in Polish gets a Polish
  form. A `comments.i18n` config block overrides any string or adds a language
  without editing the worker.
- 🧩 **Config includes: split `.ssg.yaml` across files** (GO-076) — a config can
  `include:` other YAML files from a **path or a URL**, so a project's config
  splits into focused pieces (shared defaults in a base, each worker its own
  file). Base-first merge: includes are merged in listed order, then the main
  file overlays on top and always wins. Maps merge recursively; lists of maps
  that carry a `name` merge **by name** (so each file can contribute one
  `workers:`/`content_sources:` entry without clobbering the others); other
  lists replace. Cycles are rejected, diamonds allowed. Remote includes take an
  optional `auth:` (`bearer`/`basic`/`header`) whose secret fields must
  reference environment variables.
- 🧰 **Several workers: the `workers:` list** (GO-076) — the singular `worker:`
  becomes a plural list of **independent** worker definitions, each with its own
  `routes`, `wrangler_config`, a free-form per-worker `config:` block, and an
  optional remote `source:` (a GitHub/GitLab repo or `.zip`, fetched into `dir`
  with the same `auth:` model). The singular `worker:` still works unchanged.
  Because Cloudflare Pages serves one `functions/` tree per project, the
  workers' functions merge into it and their routes combine — and two workers
  claiming the same output file is a **hard error**, never a silent overwrite.
- 🧩 **Wrangler config generator** (GO-077) — a project that uses workers needs
  a `wrangler.toml` for `wrangler pages dev`/`deploy`. SSG now writes a starter
  one when none exists — automatically on `--watch`, or on demand via
  `ssg new wrangler` — deriving `name` from the domain and
  `pages_build_output_dir` from the output dir, and appending each worker's own
  `wrangler.snippet.toml` (its bindings/vars, e.g. cookie-consent's optional
  `CONSENT_LOG` KV). An existing config is never overwritten.
- 🔧 **`--watch` serves Functions correctly for Pages** (GO-077) — a
  functions-mode worker now runs `wrangler pages dev .` **from the output
  directory** (where SSG copies the `functions/`), so pages and Functions serve
  together; the previous `wrangler dev` from the worker dir did not serve the
  static site. A prebuilt `mode: worker` is unchanged.
- 🎛️ **`toJSON` template helper + cookie-consent on the docs site** (TPL-004) —
  a `toJSON` helper emits a value as inline JSON (config blobs, JSON-LD),
  correctly once inside a `<script>` (it returns `template.JS`, so html/template
  does not double-encode it). ssgtheme renders the cookie-consent banner from a
  `variables.cookie_consent` block, and the SSG documentation site now dogfoods
  the worker. The banner's position is configurable — `bottom` (default), `top`
  or `center`.
- 💬 **`comments` worker** (GO-078) — comments for a site (blogs especially),
  stored in Cloudflare D1, scaffolded with `ssg new worker comments`. No
  accounts: a name, an optional email (avatar hash only), a body. Turnstile on
  submit, a heuristic spam score (or Akismet when a key is set), and every new
  comment held `pending` until an admin approves it in a password-protected
  panel. For compliance the row keeps a **salted hash** of the IP plus the
  user-agent — the raw IP is never stored. Ships a dependency-free reader widget
  and a moderation page; JS rendering by default, static baking documented.
- 🐛 **Scaffold shared worker modules** (GO-078) — `EmbeddedWorkers` now uses
  `//go:embed all:workers`, so a Pages Function's shared `_`-prefixed module
  (which go:embed's default rule would drop) ships with the scaffold. Without
  it, comments' `_lib.ts` was silently missing and the functions failed to
  build.
- 🍪 **`cookie-consent` worker** (GO-076) — a GDPR / ePrivacy / UK-PECR consent
  banner scaffolded with `ssg new worker cookie-consent`. Prior consent
  (non-essential `<script type="text/plain" data-consent-category>` tags stay
  inert until granted), reject as prominent as accept, edge geo-gating (shown in
  the EEA and UK by default, `GET /api/consent/geo`), granular categories,
  versioned/expiring consent, a "manage cookies" reopen hook, i18n (en/pl/de/fr),
  Google Consent Mode v2 signals, and an optional Turnstile-verified audit log
  (`POST /api/consent/log`) that stores the IP only as a salted hash. Ships a
  starter `cookie-policy.md` the user edits to list their services. The banner
  js/css live in the worker's `public/`, now served from the site root.
- 📦 **A worker's `public/` is served as static assets** (GO-076) — each worker
  can ship client-side files (a consent banner's js/css) under `public/`, copied
  to the output root at build with the same cross-worker collision guard as its
  functions.
- 🔐 **`internal/fetch`** (GO-076) — shared, hardened, authenticated fetch
  (bounded client, size caps, path-escape-guarded zip extraction, env-only
  secrets) behind config includes and remote worker sources.

### Fixed
- 🐛 **A worker without `routes_include` is no longer left unrouted** (GO-081) —
  the implicit `/api/*` default was applied only to the *combined* route list,
  so a worker that omitted `routes_include` next to one that set its own (e.g.
  `/consent/*`) never got routed and its Functions were never invoked. The
  default is now per-worker, and duplicate routes are collapsed so they don't
  count twice against the Cloudflare rule cap.
- 🐛 **A remote worker `source:` without a name is rejected** (GO-081) — two
  unnamed sources both vendored into `workers/worker`, so the second silently
  reused the first's files; a source now requires a `name` or an explicit `dir`.
- 🐛 **A failed worker fetch no longer poisons later builds** (GO-081) — a remote
  archive now extracts into a staging dir and is renamed into place only on full
  success, so a mid-extraction failure can't leave a half-populated directory
  that the next build reuses as if complete.
- 🐛 **Generated `wrangler.toml` name is always Cloudflare-valid** (GO-081) —
  `wranglerName` now prefixes a digit-leading domain (`1password.com`) so the
  name starts with a letter, and caps it at Cloudflare's 58-character limit.
- 🔒 **Comments auto-close could be bypassed with a forged `published`** (GO-081)
  — the close check took `max(lastComment, clientPublished)`, so a raw POST with
  a far-future `published` out-voted a years-old last comment and kept a closed
  thread open. The newest comment (server-side) now governs; the client-supplied
  publish date anchors only an empty thread (where forging it merely allows a
  first comment on an old-but-empty post).
- 🔒 **Comment IP hash is no longer stored unsalted** (GO-081) — `sha256(ip)`
  without a salt is reversible across the 2³² IPv4 space, defeating the
  "raw IP never recoverable" guarantee. With no `COMMENTS_IP_SALT` /
  `CONSENT_IP_SALT` set, the comments and consent-log workers now store no hash
  at all instead of a false-safe one.
- 🔒 **Open redirect via a stored comment URL** (GO-081) — `normaliseURL`
  rejected `//…` but accepted `/\evil.com`, which a browser resolves to
  `https://evil.com/`; a moderator clicking the link in the panel was sent
  off-site. Backslashes are now rejected.
- 🐛 **Bulk import wasn't idempotent for items without `created_at`** (GO-081) —
  the row id hashed the `now()` default, so re-importing such an export inserted
  duplicates; it now hashes the caller-provided timestamp (empty when absent).
- 🐛 **Consent audit log written on every pageview** (GO-081) — the banner
  re-ran the full apply (store + log) on each page load for a returning visitor,
  so the audit log grew by one entry per pageview and the cookie's expiry slid
  to "last visit". Re-applying a stored choice now only re-activates scripts and
  re-signals Consent Mode; storing and logging happen only on an actual choice.
- 🔒 **Hardening** (GO-081) — the moderation panel no longer reveals itself on a
  `503` "not configured" (only on a real sign-in); the consent-log endpoint caps
  the number/length of submitted categories; and both constant-time secret
  compares now fold the length difference in rather than returning early, so a
  configured secret's length can't leak through timing.
- 🔒 **Auth credential no longer leaks across a redirect** (GO-081) — the shared
  authed fetch (YAML `include:` URLs and remote worker `source:`) followed
  redirects while forwarding the credential: Go re-sends a custom auth header
  (the `header` auth type, e.g. `X-Api-Key`) to *any* redirect target and only
  drops `Authorization` across a different domain, so a configured server could
  `302` a private-source token to another host. The client now strips the
  credential (custom header, `Authorization`, `Cookie`) on any redirect that
  leaves the original origin or downgrades https→http. Also: `safeURL` now
  redacts URL userinfo (`https://<token>@host/…`), not just the query string, so
  a token embedded in a URL can't surface in an error message.
- 🐛 **Duplicate `name` in a merged config list no longer corrupts it** (GO-081)
  — `mergeNamedLists` dropped the first of two same-named entries and emitted the
  second twice; it now merges a repeated name in place.
- 🐛 **Bogus "imports npm package" warning on multi-line imports** (GO-080) — the
  worker npm-import scan read `import {` line by line, so a `import {\n … } from
  "./_lib"` (as in the comments worker) was mis-reported as importing a package
  literally named `"import {"`. It now inspects the `from "…"` clause across line
  breaks: relative/builtin/URL imports are silent and a genuine bare npm
  specifier is still flagged with its real name — even when the import spans
  several lines (previously such an import was missed entirely).


## [1.8.12] - 2026-07-22

### Added
- 🔗 **`strip_md_link_text`** (GO-075) — drops the `.md` from a link's visible
  text when that text is a bare filename, at publish time, so
  `[CONFIGURATION.md](CONFIGURATION.md)` reads as "CONFIGURATION". Only anchor
  text that is exactly a filename is touched — prose, inline code and code
  blocks are left alone, and the source `.md` files are never modified.
  Complements `rewrite_md_links`. The documentation site enables it.
- 📊 **Mermaid diagrams** (GO-073) — with `mermaid: true`, a ```` ```mermaid ````
  fence is rewritten to a `<pre class="mermaid">` block before rendering (so the
  diagram source passes through verbatim instead of being HTML-escaped — the
  reason such fences previously failed to parse) and the mermaid.js runtime is
  injected **only on pages that contain a diagram**, mirroring the page-scoped
  KaTeX approach. Off by default: a mermaid fence stays a plain code block.
- 🔢 **Line numbers for code highlighting** (GO-074) — `highlight_line_numbers:
  true` prefixes every Chroma-highlighted block with line numbers (requires
  `highlight: true`).

### Changed
- The documentation site (`docs-site.yaml`) now enables `highlight`,
  `highlight_line_numbers` and `mermaid`, so guide and blog code blocks are
  coloured with line numbers and their diagrams render.

## [1.8.11] - 2026-07-22

### Added
- 🖼️ **AVIF output + `imagePicture` helper** (GO-070, closes #43) — the image
  pipeline now encodes AVIF through the optional `avifenc` tool (from libavif),
  mirroring the existing `cwebp` approach: no CGO, the binary stays static, a
  missing tool is a descriptive error. The new `imagePicture` template helper
  emits a `<picture>` with format fallback — one `<source>` per format
  (avif/webp/jpeg…) in declared order, each with its own responsive `srcset`,
  and an `<img>` fallback carrying `width`/`height` for zero CLS. A format whose
  encoder is absent is **skipped with a warning, not a build failure**, so the
  same template works on a machine without `avifenc`/`cwebp`. `.HTML` returns
  ready markup; `.Sources`/`.Fallback` expose the parts. Documented in
  `docs/IMAGES.md`.
- 🧭 **`ssg init`** (GO-071) — scaffolds a ready-to-build project in the current
  directory (config, a content source tree with a sample page and post, a
  `static/` folder and a `.gitignore`) **without overwriting any existing
  file**: every file already present is kept and reported, so it is safe to run
  in a populated directory. Optional source name and `--domain`.
- 🗂️ **Per-taxonomy `paginate`** (GO-072, part of #44) — a taxonomy definition
  can set its own `paginate:` page size, overriding the global `paginate` for
  that taxonomy's term archives (0 = fall back to the global value). A site with
  400 tags and 12 categories can now paginate each differently. Documented in
  `docs/TAXONOMIES.md`.
- 🔀 **Redirects engine** (GO-063) — a `redirects:` config section now generates
  a real Cloudflare Pages / Netlify `_redirects` file (previously it was written
  empty). Rules support exact paths, `/old/*` splats with `:splat`, and status
  `301`/`302`/`307`/`308`/`410`. Frontmatter `aliases:` are added as `301`s
  automatically, and exact chains `A → B → C` are flattened to `A → C` at build
  time (with cycle detection) so visitors take one hop, not several — the
  chained-redirect SEO penalty. Validation warns on duplicate sources, wildcard
  shadowing, `:splat` without a `*`, missing targets and the Cloudflare rule
  caps, never failing the build. `alias_stubs: false` keeps only the `_redirects`
  301s and drops the meta-refresh stub pages. Empty by default — existing sites
  are unchanged.
- 📥 **`ssg import redirects`** (GO-067) — converts a Next.js `redirects()` rule
  set into a ready-to-paste `redirects:` YAML block. Reads a JSON dump
  (`--from-json`, the reliable path) or heuristically parses a
  `next.config.(js|ts|mjs)`. Next.js path syntax (`/:slug*`) is translated to
  `_redirects` syntax (`/*` → `:splat`), `permanent` maps to 301/302, and any
  entry it cannot read (conditional `has`/`missing`, template literals,
  regex-constrained params) is reported — never silently dropped.
- ⚡ **Cloudflare Pages Functions / Worker integration** (GO-065) — a `worker:`
  section wires a Functions directory (or a prebuilt `_worker.js`) into the
  build output and generates `_routes.json`, so transactional endpoints (Stripe,
  contact/job forms, dynamic pricing, server-side conversions) live beside the
  static site. Deploy is automatic: a `functions/` tree deploys via `wrangler
  pages deploy`, `mode: worker` via pure-Go Direct Upload. `--watch` defaults its
  runner to `wrangler dev` so preview and Functions run together. No JS bundler —
  Pages builds Functions from source.
- 🧰 **`ssg new worker <template>`** (GO-066) — scaffolds batteries-included
  Pages Functions templates (no npm dependencies): `contact-form` (Turnstile +
  MailChannels/Resend), `stripe-checkout` (Checkout Session + webhook signature
  verification), `dynamic-price` (KV/API price lookup + client snippet) and
  `conversions-proxy` (server-side Meta CAPI with hashed PII).
- 🧱 **Configurable `_headers`** (GO-064) — a `headers:` section overrides or
  extends the generated Cloudflare Pages header blocks per path pattern;
  `headers_defaults_off` drops the built-in security/cache blocks. Empty config
  reproduces the historical output byte-for-byte (locked by a regression test).
- 📗 **Payload CMS build-time recipe** (GO-068) — documented in
  `docs/EXTERNAL_SOURCES.md`: pull Payload's REST API into `.ExternalData` via
  the existing `http` connector, no new adapter needed.

### Fixed
- 📝 **`docs/DEPLOYMENT.md` claimed aliases became `301`s in `_redirects`** — the
  code only wrote meta-refresh stubs (GO-069). The redirects engine (GO-063)
  makes the claim true; the docs now describe the real mechanism.
- 🧩 **`layout:` in frontmatter never selected the layout** (GO-058) — the
  lookup asked for the template named `layouts/<name>.html`, but `ParseGlob`
  registers a template under its **base** filename, so `layouts/blog.html` is
  parsed as `blog.html`. Nothing matched, and the page fell back to `page.html`
  without a warning: the documented feature could not work unless the theme
  happened to write `{{ define "layouts/blog.html" }}`. Both spellings now
  resolve, path form first, so existing themes are unaffected.

## [1.8.10] - 2026-07-21

### Added
- 📚 **`content_sources`: Markdown from more than one place** (CONTENT-002) —
  a site is no longer limited to one `content/<source>/` tree. `content_sources`
  lists extra flat Markdown roots (loaded recursively), each merged as pages or
  posts and optionally filed under one category, which is created when the
  loaded metadata does not define it. Sources join the site before finalize, so
  they get the same URL, permalink, i18n, taxonomy and collision treatment as
  native content; watch mode watches them; the image pipeline resolves images
  beside them. With at least one extra source the primary `source` — and its
  `metadata.json` — becomes optional, so a site can consist of a `docs/` folder
  alone. CLI: repeatable `--content-source=DIR`. Empty by default, so
  single-source builds are unchanged.
- 🎨 **Bundled `ssgtheme` documentation theme** — cards, guide layout, archive
  and post templates, a colour-scheme switch, an optional hero photograph
  rendered through SSG's own image pipeline, and shared chrome in `partials/`.
  Design tokens mirror the [Tradik design system](https://designstyles.tradik.com/)
  1:1; all text meets WCAG 2.2 AA and body text AAA in both schemes. The
  repository's own docs build with it via `make site` / `make site-watch`.
- 🔗 **`link_rewrites`** (LINK-002) — maps an href prefix in content to a
  replacement, so documentation links to repository files the site never
  publishes (`../examples/`, a sample config) point at the repository instead
  of 404ing. Longest matching prefix wins.
- 🔤 **`auto_excerpt`** (GO-057) — derives a missing excerpt from the content's
  opening paragraph (capped at 200 characters on a word boundary, skipping
  headings, fenced code, tables, quotes, images and Liquid guards), so cards,
  feeds and meta descriptions are not blank for documents written without a
  `## Excerpt` section. Off by default: it changes those texts on an existing
  site.
- ➗ **Arithmetic template helpers `add` / `sub` / `mul` / `div`** (TPL-003) —
  Go templates have none, so a theme could not split a list into columns or
  compute "page N of M" without preprocessing in Go. Integer operands give
  integer results (`div 7 2` → `3`); a float operand gives a float. Division by
  zero and non-numeric arguments are template errors, not silent infinities.
- 🔣 **Site variables reach shortcode templates** (issue #37) — `{{$.Vars.key}}`
  / `{{.Vars.key}}` now resolve inside a shortcode template, the same spelling
  page templates use. Previously the template context was the `Shortcode`
  struct alone, so `$.Vars.anything` was a template error that silently removed
  the whole shortcode from the page while the build still exited 0.
- 🚨 **`shortcode_errors` / `--shortcode-errors=drop|keep|strict`** (issue #37)
  — chooses what a shortcode that fails to render leaves behind. `drop`
  (default) keeps today's behaviour, so existing sites build byte-identically.
  `keep` leaves the shortcode's raw source (`{{promo}}`, `[promo a="b"]`) in
  the page, making the gap visible — a page that quietly lost its payment
  widget looks fine, one showing `[stripe_form]` does not — and unlike an HTML
  comment it survives minification. `strict` additionally fails the build after
  the render step, listing every shortcode that failed.

- 🚀 **Documentation site published to Cloudflare Pages** — `ssg.tradik.com` is
  built by `.github/workflows/docs-site.yml` from `docs/` via `content_sources`,
  using the `ssg` binary from the commit being deployed. `shortcode_errors:
  strict` plus `--check-links=strict` gate the upload, so a broken shortcode or
  a dead internal link fails the run instead of publishing a hole. The workflow
  creates the Pages project and attaches the custom domain on its first run, so
  setup is two repository secrets and nothing in the dashboard.

### Removed
- 🧹 **Jekyll GitHub Pages workflow** — it built the whole repository root as a
  Jekyll site and had been failing on every push; the documentation site is now
  built by SSG itself. The `{% raw %}` guards that existed only for Jekyll are
  gone from `docs/`, where they had started leaking into rendered excerpts.

### Fixed
- 🔗 **`.md` links with an anchor were never rewritten** (GO-056) — the rewrite
  pattern required the href to *end* in `.md`, so `CONFIGURATION.md#section`
  silently shipped as a dead link to a file that does not exist in the output,
  while the same link without an anchor worked. Anchors and query strings are
  now carried across to the rewritten URL.
- 📄 **Plain Markdown files were untitled** (GO-057) — a file without
  frontmatter had no title, so it appeared blank in every listing, navigation
  menu and `<title>`. The title now falls back to the document's own first
  heading (ATX or Setext). Frontmatter still wins.
- 🧩 **`partials/` was documented but never parsed** (DOC-014) — the theme
  structure in `docs/TEMPLATES.md` has always listed `partials/`, yet only the
  theme root and `layouts/` were parsed, so defines placed there were silently
  unavailable. `partials/*.html` now joins the same template set.

### Changed
- 🩺 **A misconfigured build says what is wrong** (UX-002) — an unknown YAML key
  is reported by name and ignored instead of vanishing (a config written for a
  newer ssg no longer looks like a missing value), and missing required
  settings are named along with the config file that was read and what it
  provided, instead of printing usage alone.

### Documentation
- 📘 **Template loading and sharing** (DOC-014) — `docs/TEMPLATES.md` now states
  which directories are parsed into the template set, how a theme shares its
  chrome through `partials/` + `dict`, what `base.html` actually is, and which
  theme directories are copied to the output.
- 📘 **Extra content sources and inferred values** — `docs/CONTENT.md` documents
  `content_sources` and the title/excerpt derivation rules; `docs/CONFIGURATION.md`
  documents `content_sources`, `link_rewrites`, `auto_excerpt` and the two new
  diagnostics; `docs/TEMPLATE_HELPERS.md` documents the arithmetic helpers.
- 📘 **Shortcode template scope** (issue #37) — `docs/TEMPLATES.md` now states
  what a shortcode template can see (`.Name`…`.Tags`, `.Data`, `.Attrs`,
  `.InnerContent`, `.Vars`) and what it cannot (`.Page`, `.Site`, `.Posts` —
  one instance may render on many pages), with the failure modes table.

## [1.8.9] - 2026-07-21

### Added
- 🗂️ **Watch-runner config paths** (GO-054) — the runner's own config file no
  longer has to sit in the project root: `--wrangler-config=FILE` and
  `--workerd-config=FILE` point the emulator at a config kept anywhere (e.g.
  `deploy/wrangler.toml`) and select that runner in the process, so
  `--wrangler`/`--workerd` become optional and flag order does not matter.
  `--watch-runner-config=FILE` is the runner-agnostic spelling for use with a
  custom `--watch-runner`, and `watch_runner_config` is the config-file key.
  `wrangler` and custom runners receive it as `--config <path>`, `workerd` as
  its positional config argument. A missing file warns instead of failing, and
  the spawned command line is now echoed on start.
- 📁 **Watch-runner working directory** (issue #35) — `--wrangler-dir=DIR`,
  `--workerd-dir=DIR` and `--watch-runner-dir=DIR` (config key
  `watch_runner_dir`) start the emulator in another directory, so a monorepo
  Worker in `booking/apps/api/` no longer fails with *"Missing entry-point to
  Worker script or to assets directory"* when `ssg` runs from the repo root. A
  relative runner config is anchored to ssg's own working directory first, so
  `--wrangler-dir` and `--wrangler-config` combine; a non-existent directory
  aborts the runner without killing the build.
- 🔤 **Environment variables in `external_sources`** (GO-055, issue #35) —
  `url`, `headers` and `query` now expand `$NAME`/`${NAME}` **inline**
  (`url: "$MY_API_BASE/api/accommodations"`), so one config switches between
  production and a local Worker instead of being generated per environment.
  `$$` is a literal `$`, and a `$` not followed by a variable name stays
  literal. `dsn`/`auth` keep the stricter whole-value form.
- 🧯 **Optional sources survive unset variables** (issue #35) — a source with
  `required: false` whose config references an unset (or empty) variable is now
  **skipped with a warning** instead of aborting the build, so a shared config
  can carry env-driven sources not everyone sets up. Required sources still
  fail, naming the variable.
- 🔓 **`allow_http` / `allow_private` in `external_sources.defaults`**
  (issue #35) — previously per-source only, and silently ignored under
  `defaults`. A source can still override either. The rejection message now
  says where the key may live.

### Changed
- 🎯 **`allowed_hosts` entries may carry a port** (issue #35) — `127.0.0.1:8787`
  now matches only that port instead of being rejected outright; entries
  without a port keep matching the host on any port. The error message states
  the rule.

### Security
- 🛡️ **Image decode format allowlist** (SEC-013) — `image.Decode` dispatches on
  magic bytes, and importing `disintegration/imaging` transitively registers the
  TIFF/BMP decoders, so a crafted TIFF renamed `photo.png` could reach imaging's
  transforms — the path that panics in CVE-2023-36308 (GHSA-q7pp-wcgr-pffx, no
  fixed upstream release). Decoded formats are now checked against
  jpeg/png/gif/webp before any pixel work, in both the image processor and
  `imageInfo`. `govulncheck` reported the vulnerable symbol as uncalled; this
  removes the residual path rather than relying on that.

## [1.8.8] - 2026-07-20

### Added
- ⚡ **Watch Runner Support** — added support for spawning background watch runners (emulators) alongside the file watch loop: `--wrangler` (executes `npx wrangler dev`), `--workerd` (executes `workerd serve`), or `--watch-runner="cmd"` (runs any custom command). Automatically coordinates execution and handles process output/cleanup.

### Fixed
- 🗂️ **Enriched YAML parsing errors** (issue #31) — if a YAML data file under `data/` fails to parse, `ssg` now scans the file for space-preceded hash characters (` #`) and prints precise line-number diagnostic hints to help debug unquoted comment issues.
- 🍺 **Homebrew tap was never updated after v1.7.14** (OPS-012) — the CI step
  authenticated to `spagu/homebrew-tap` with `AUTHORIZATION: bearer <PAT>`,
  which GitHub's git-over-HTTPS endpoint rejects with 401 (it expects Basic
  auth; that an invalid header also breaks *anonymous* clones of a public repo
  is what made this look like an expired token). Now uses
  `basic base64(x-access-token:<PAT>)`, the same form `actions/checkout` uses.
- 🔊 **Silent tap failures are now loud** (OPS-012) — tap publishing moved out
  of the `release` job into `.github/workflows/homebrew.yml`, which **fails**
  on a missing token, a failed clone/push, or missing checksums, and writes the
  outcome to the job summary. Previously every failure path was
  `::warning::` + `exit 0`, so releases from v1.7.15 through v1.8.7 reported
  success while Homebrew users stayed on 1.7.14 for a week.

### Added
- 🔁 **Manually runnable tap publish** (OPS-012) — `.github/workflows/homebrew.yml`
  accepts `workflow_dispatch` with a version input, so a failed tap publish is
  repaired by re-running that one workflow instead of cutting a new tag.
  Re-running the *release* is not a fix: it rebuilds the binaries and changes
  their published SHA-256 sums.

### Changed
- 🔖 `scripts/sync-version.sh` now syncs and drift-checks the **download URLs**
  in `packaging/brew/ssg.rb`, not just its `version` field — the old check
  passed while the file claimed `version "1.8.6"` with v1.7.13 URLs.
  Checksums stay owned by the workflow; they exist only after a release builds.

## [1.8.7] - 2026-07-15

Completion of 15 unfinished-feature findings from the 2026-07-15 audit round
(GO-053…GO-062, DOC-013…DOC-016, FE-011): half-wired flags, silent
degradations, and documentation that promised more than the code delivered.

### Added
- 📦 **Embedded starter themes** (DOC-013) — `simple` and `krowy` are now
  compiled into the binary with `go:embed` and extracted (HTML **and** assets)
  on first use, so `ssg my-blog simple example.com` finally matches the README
  Quick Start without a repository checkout. Unknown themes still scaffold the
  generic starter.
- 🧹 **Image-cache garbage collection** (GO-057) — `--images-gc`
  (`images_gc: true`) prunes cache entries the finished build no longer
  references; `--images-gc-dry` reports what it would reclaim. Runs after
  generation and never fails the build.
- 🔀 **HTTP external-source pagination** (GO-062) — `pagination:` per source
  with `mode: page` (incrementing query param) or `mode: link` (`Link
  rel="next"`), `per_page`, `start_page`, and a `max_pages` guard (default 10,
  max 1000). Pages aggregate into one JSON array; hitting the cap warns.
- 💬 **Movable Type comment import** (GO-058) — `movable_type.include_comments:
  true` imports visible (`comment_visible = 1`) comments into each entry's
  `.Extra["comments"]`. Previously the option hard-failed as "deferred".

### Changed
- 🧩 **Every value flag accepts both `--flag=value` and `--flag value`**
  (GO-053) — the space form used to leak silently into positional arguments, so
  `--deploy cloudflare` quietly skipped the deploy. Both spellings now share one
  parser; unexpected positionals warn, and a value flag with no value warns.
- 🎛️ **Alt-engine helper parity** (GO-054) — pongo2 exposes the SSG FuncMap as
  real filters and Handlebars as real helpers (reflection adapter); Mustache
  reports its logic-less limitation once. Helpers an engine cannot express fail
  loudly instead of the old passthrough/ignore/`recover` silence. New support
  matrix in `docs/TEMPLATES.md`.
- 🔢 **Fenced `` ```math `` blocks render** (GO-055) — they are rewritten to
  `$$…$$` display math before conversion, so detection and KaTeX injection
  agree. Docs corrected: inline `\(…\)` is not supported.
- 🔊 **Loud TLS/HTTP-3 degradations** (GO-056) — `--http3` without TLS, and
  incomplete TLS pairs (`--tls-auto` without `--tls-domain`, cert without key),
  now warn instead of silently serving plain HTTP.
- ⚙️ **`seo_off` honoured** (GO-059) — the deprecated config key now forces SEO
  off with a deprecation warning instead of being a silent no-op.
- 🧰 **`getExternal`/`getExternalMeta` work in shortcode templates** (DOC-016).

### Fixed
- 🔒 **Generic scaffold no longer leaks to Google Fonts** (FE-011) — the
  fallback template used a system font stack; no external CDN, neutral English
  copy, `lang="en"` (was Polish text with a `fonts.googleapis.com` link,
  contradicting the project's own privacy rule).
- 🗺️ **Cloudflare deploy error names the real flag** (GO-060) —
  `--deploy-project` instead of the non-existent `--cf-project`.
- 📖 **Docs/CLI discoverability** (DOC-014/DOC-015) — `--feed`, `--toc`,
  `--highlight`, `--paginate`, `--languages`, `--outputs`, `--check-links` and
  more are now in `--help` and the man page; README deploy table fixes
  (`VERCEL_ORG_ID` optional, SFTP needs `SSH_USERNAME`); Action `version`
  output documented.

### Removed
- 🧟 **13 dead legacy transform helpers** (GO-061) — the pre-PERF-005 tree-walk
  functions (`minifyOutput`, `injectSEO`, `convertToRelativeLinks`, … and
  one-shot `contentSignature`) were reachable only from tests; removed, with
  their tests re-pointed at the live string transforms.

## [1.8.6] - 2026-07-15

Fixes for the two open WordPress-migration issues.

### Fixed
- 🔗 **Heading anchor ids derive from visible text** (#26) — a heading
  containing a Markdown link leaked the href into its auto id
  (`### [Ian Zane](/authors/ian-zane/) — Generalist` →
  `id="ian-zaneauthorsian-zane--generalist"`). Link/image-bearing headings now
  get `slugify(visible text)` (`id="ian-zane-generalist"`), de-duplicated with
  `-N` suffixes; the TOC uses the same ids. **Backward compatible:** plain
  headings keep goldmark's ids bit-for-bit, so existing anchors never change —
  only the malformed link-bearing ids do.
- 🏷️ **Numeric WordPress tag ids resolve via metadata.json** (#27) —
  `tags: [1691]` produced a raw `/tag/1691/` archive even when the export's
  `tags` collection carried the term. Numeric tag values now resolve to the
  term name (like `author:` resolves via `users`), and those id-resolved tags
  archive under the export's canonical slug. **Backward compatible:**
  hand-written tag names keep their historical derived slugs, and unknown
  ids/plain names pass through unchanged — pre-1.8.6 tag URLs never move.

## [1.8.5] - 2026-07-15

Author-archive safety, define-shell template fallback and Hugo-compatible
string helpers (GO-050/GO-051).

### Fixed
- 🛡️ **Explicit content wins over auto archives** — a page/post/alias that
  already owns `/author/<slug>/`, `/category/…`, `/tag/…` or `/series/…` used
  to be **silently overwritten** by the auto-generated archive (archives render
  last). The archive is now skipped with a build warning, and suppressed
  archives stay out of the sitemap and slug maps used for feeds.
- 🛡️ **Define-shell templates no longer render blank pages** — copying
  `category.html` to `author.html` in a `{{define}}`-based theme left the
  define name unchanged, and the whitespace-only file-level template rendered
  a **blank archive**. Shells are now treated as absent (the category.html
  fallback applies, matching pre-1.8 behaviour) and the build prints a warning
  telling the author to rename the define. Applies to every template executed
  by file name (index/post/page/category/tag/series/author/taxonomy*).

### Added
- 🖼️ **Non-destructive WebP mode** — `webp_keep_original: true`
  (`--webp-keep-original`, action input `webp-keep-original`) emits each
  `.webp` NEXT TO its original instead of replacing it, so themes with
  hardcoded `.png`/`.jpg` references (favicons, logos, `og:image`) keep
  working while rewritten `<img>` references serve WebP. The default remains
  the historical replace-in-place behaviour.
- 🎬 **GitHub Action traceability** — the resolved ssg version is logged on
  every run (a `::notice::` when `version: latest` was used) and exposed as
  the `version` output; docs now recommend pinning `version:` for production
  deploys.
- 🧩 `hasPrefix` / `hasSuffix` template helpers — Hugo-compatible aliases of
  `startsWith` / `endsWith` (also in shortcode templates).
- 📖 Author archives documented in `docs/CONTENT.md`: the `users` block in
  `metadata.json`, `author:` accepting ID/name/slug, posts-only listings, the
  `author.html` → `category.html` fallback, the reserved `author` path and the
  new collision rule. (Migrating the author archive onto the generic taxonomy
  registry remains a documented deferred item.)

## [1.8.4] - 2026-07-14

Full internationalisation (audit/i18n-feature.md), dynamic taxonomies
(audit/taxonomies-feature.md), unified external sources
(audit/ssg-external-sources-implementation-plan.md) and built-in server access
control. Everything is opt-in; builds using none of it are byte-for-byte
unchanged.

### Added
- 🔌 **External sources — one registry** (`external_sources:`) exposing every
  source as `.ExternalData.<name>` (+ `.ExternalDataMeta`, `getExternal`/
  `getExternalMeta` helpers) with deterministic ordering, bounded concurrency,
  required/optional semantics, a unified error model (source/type/stage, never
  credentials) and env-only secrets (`"$VAR"`; literals rejected). `.Data`
  unchanged. Guide: `docs/EXTERNAL_SOURCES.md` + `examples/external-sources/`.
- 🔌 **File connector** — YAML/JSON/TOML/CSV/XML with transport-independent
  parsers, template-friendly XML mapping, size caps, sha256 checksums and the
  `transform.select` dot-path unwrapper.
- 🔌 **HTTP connector** — hardened client (HTTPS default, host allowlist with
  wildcards, private/loopback IPs blocked at dial time → DNS-rebinding safe,
  5-redirect cap with re-validation, response size limits, content-type
  validation, query-free identifiers), bearer/basic/header auth, retries with
  backoff on 5xx/429; shared disk cache (`<hash>.body` + `<hash>.meta.json`,
  TTL + stale-if-error, corruption eviction), offline mode with
  `fail_on_cache_miss`. CLI: `--offline`, `--refresh-external-sources`,
  `--clear-external-cache`, `--external-source=NAME`.
- 🔌 **SQL connector** — MySQL/MariaDB (go-sql-driver), PostgreSQL (pgx),
  SQLite (pure-Go modernc.org/sqlite); queries only in config, statically
  validated read-only (single SELECT/WITH statement), per-query `max_rows`
  (exceeding errors instead of truncating), query timeouts, DSNs scrubbed from
  errors.
- 🔌 **CMS adapters** — WordPress (posts/pages/custom post types, users,
  taxonomies → dynamic-taxonomy map, custom fields → `.Extra`, media), Drupal
  8-11 (nodes, bodies, vocabularies, users, `path_alias` preserved as links,
  dynamic `node__field_*` discovery) and Movable Type (released entries/pages,
  authors, categories, tags, assets). `mode: content` merges imports into the
  site before finalize (native URL/translation/taxonomy/collision treatment);
  `mode: data` feeds only `.ExternalData`.
- 🔒 **Server access control** (config-only) — `server_auth: basic` (users as
  `login:$PASS_ENV`, constant-time compare) or `jwt` (HS256 bearer tokens,
  single-algorithm by construction, exp/nbf honoured), `ip_allowlist`/
  `ip_blocklist` (IPs/CIDRs, checked before anything else), `rate_limit`/
  `rate_burst` per-IP token bucket (429 + Retry-After). X-Forwarded-For is
  deliberately not trusted.
- 🏷️ **Dynamic taxonomies** — declare any number of classifications in
  `taxonomies:`; `category`/`tag`/`series` are auto-registered and keep their
  legacy URLs, templates and feeds. Per-taxonomy config: `label/singular/path/
  field/multiple/archive/feed/sitemap/template/term_template/sort/
  case_sensitive/slugify/generate_empty`; names validated, paths unique,
  `author`/`page`/language codes reserved.
- 🏷️ **Frontmatter sources with priority** — generic `taxonomies:` map >
  configured direct field > legacy fields; multi-value merge + dedupe,
  single-value conflicts fail the build; generic `tag`/`series` values sync
  back onto the legacy pipelines.
- 🏷️ **Term normalization** — whitespace-collapsed, Unicode case-insensitive
  identity (opt-out via `case_sensitive`), first-seen display name, slug
  collisions and archive-vs-page URL collisions fail the build.
- 🏷️ **Term metadata** — `data/taxonomies/<name>.yaml`: display name, slug,
  description, `weight` (for `sort: weight`), free-form `data`;
  `generate_empty` renders metadata-only terms.
- 🏷️ **Archives** — `/technology/` index + `/technology/go/` term pages with
  template fallback chains (`taxonomy-<name>.html` → `taxonomy.html` →
  `archive.html` → `category.html`; `-term` variants for terms), pagination
  (`/page/N/`), i18n language buckets and prefixes.
- 🏷️ **Integrations** — sitemap entries (`sitemap: true`), Atom feed per term
  (`feed: true`), `taxonomies` map in the search index and JSON output.
- 🏷️ **Template helpers** — `taxonomies`, `taxonomy`, `taxonomyTerms`,
  `pageTerms`, `termURL`, `hasTerm`, `pagesByTerm`.
- 🏷️ Example project `examples/dynamic-taxonomies/` + guide `docs/TAXONOMIES.md`.
- 🌍 **i18n core** — expanded language config (`code/locale/name/timezone`) next
  to the legacy compact list; startup validation (duplicate codes, unknown
  default, bad timezones, policy values, fallback cycles) fails the build with
  descriptive errors. `translation_key` frontmatter (or a deterministic
  path-derived key) groups content variants; duplicates fail/warn per policy;
  output-path collisions (pages + aliases) fail the build.
- 🌍 **Language-aware routing** — configurable `prefix_default_language`;
  prefix logic centralised in `internal/i18n.Prefix` and applied to pages,
  posts, aliases, home pages, pagination, feeds, search indexes and JSON output.
- 🌍 **Translation dictionaries** — YAML/JSON catalogs in `i18n/` with nested
  keys, named `{{placeholder}}` interpolation, per-language fallback chains and
  `missing_translation` policies (warn default, error/empty/fallback).
- 🌍 **Template helpers** — `t`, `hasTranslation`, `translationURL`,
  `languageURL`, `localizeDate`; context: `.Site.Language/.Languages/
  .DefaultLanguage/.LanguagePages/.LanguagePosts`, `.Page.Lang/.Locale/
  .TranslationKey/.Translations` (with `IsCurrent`).
- 🌍 **SEO** — dynamic `<html lang>`, per-translation canonical, hreflang with
  `x-default` (falling back to the default-language root when a group has no
  default variant), sitemap XHTML alternates, `og:locale`+`og:locale:alternate`,
  JSON-LD `inLanguage`.
- 🌍 **Language-aware `.md` links (§13)** — the rewriter resolves the
  active-language translation, preserves explicit `file.<lang>.md` links,
  applies the `content_fallback` chain only when enabled, warns once per
  missing translation, and is deterministic (the previous flat map picked a
  random language for translated filenames).
- 🌍 Example project `examples/multilingual-site/` + full guide `docs/I18N.md`.

### Deferred (documented, follow-up phases)
- Language-scoped LEGACY taxonomy pages (categories/tags/authors/series remain
  cross-language; custom taxonomies ARE language-scoped), language selector +
  `t` labels in the built-in themes (output `<html lang>` is corrected at
  render time), localized month names in `localizeDate`, plural rules.
- Taxonomies: hierarchical terms, term aliases/redirects, translated term
  names, custom `path`/`template` overrides for the built-in
  category/tag/series pipelines, author archive on the generic registry.
- External sources (phase 7): Ghost/Strapi/Contentful/Sanity/Notion/Airtable/
  Google Sheets/GitHub/GitLab adapters, Drupal 7, Movable Type comments,
  direct-URL helpers (`getJSON`/`getCSV`/`getXML`), file-source `watch`,
  example CMS projects with seed scripts; MDDB on the connector interface.
- Server auth: SSO and LDAP (deliberately out of scope — too heavy for the
  built-in server), RS256/JWKS token verification.

## [1.8.3] - 2026-07-14

Template query language, SCSS, accessibility and a performance batch
(PERF-004/005/007/008). All new features are opt-in; performance changes keep
output byte-equivalent for generated pages.

### Added
- ✨ **Template collection & conditional helpers** — Go templates can now query
  content in pipelines (collection is always the last argument):
  `where` `filter` (eq/ne/gt/ge/lt/le/contains/notContains/in/notIn) `sort`
  `first` `last` `limit` `offset` `groupBy` `uniq` `uniqBy` `reverse` `slice`
  `pluck` `indexBy`; conditionals `in` `notIn` `contains` `startsWith`
  `endsWith` `matches` (cached RE2) `isNil` `isEmpty` `ternary`; content
  wrappers `latest` `published` `byTag` `byCategory` `byAuthor` `related`.
  Generic over structs/pointers/maps via reflection, never mutate input, never
  panic — invalid usage fails the render with a descriptive error. Safe subset
  also exposed to shortcode templates. Note: registering `slice` overrides Go's
  builtin sub-slicing. Full reference: `docs/TEMPLATE_HELPERS.md`.
- 🎨 **SCSS/Sass compilation (ASSET-003)** — `--scss` / `scss: true` compiles
  `*.scss` → `*.css` via the optional dart-sass CLI before bundling/minify
  (partials `_*.scss` resolve via `@use`; all `.scss` sources are removed from
  the output). Missing binary skips the step with a warning (cwebp philosophy);
  `--sass-binary=` overrides PATH lookup; paths hardened per SEC-011.
- 🖼️ **Image processing in templates** (`audit/images-processing-feature.md`) —
  `imageInfo`, `imageResize` (scale/fit_width/fit_height/fit/fill), `imageCrop`
  (explicit rect, 9 anchors + compass aliases, focal points), `imageFilter`
  (grayscale/invert/sepia/brightness/contrast/saturation/gamma/blur/sharpen/
  opacity), `imageProcess` (ordered pipeline) and `imageSrcSet` (responsive
  variants). Deterministic content-addressed cache (`.ssg-cache/images/`) with
  atomic publishing into `processed_images/`; EXIF orientation normalized and
  metadata stripped; path traversal/symlink escapes rejected; decompression-bomb
  limits; animated GIFs error instead of silently flattening. JPEG/PNG pure Go
  (disintegration/imaging); WebP via the optional cwebp tool. Available in theme
  AND shortcode templates. Reference: `docs/IMAGES.md`.
- ♿ **Skip-links (FE-004, WCAG 2.2 2.4.1)** — every theme (krowy, simple, imd,
  engine examples, ananke, embedded defaults) gains a visually-hidden
  "Skip to content" link before the navigation plus `:focus-visible` outlines.

### Performance
- ⚡ **Markdown render cache (PERF-004)** — each unique markdown body is
  converted by goldmark exactly once per build; feeds, search index, JSON
  output and both page-format paths reuse the memo (verified by a
  conversion-counter test).
- ⚡ **Single-write HTML pipeline (PERF-005)** — SEO block, KaTeX injection,
  relative links, prettify and HTML minification are applied in memory at
  render time, so each page is written once instead of being re-read/re-written
  by up to 8 tree-walks. Only genuinely global passes remain (bundling, CSS/JS
  minify, fingerprint, link check). Behaviour note: HTML copied verbatim from
  `static/` is no longer post-processed (matching its documented contract).
- ⚡ **Co-located assets only where referenced (PERF-007)** — a post's category
  directory assets are copied only into posts that actually reference them by
  filename, eliminating O(posts × assets) duplication and output-dir bloat.
- ⚡ **Watch-mode signature cache (PERF-008)** — the content signature streams
  file hashes (no whole-file loads) and caches them per path keyed by
  size+mtime, so a change event re-hashes only what changed; touch-only events
  still skip rebuilds (PLAT-006 semantics preserved).

## [1.8.2] - 2026-07-11

### Changed
- ⚠️ **SEO injection is now opt-in (`--seo` / `seo: true`)** — the generator-level
  OpenGraph/Twitter/JSON-LD partial is **off by default**, so `ssg` never rewrites your
  rendered `<head>` unless you ask. This aligns SEO with the project's opt-in philosophy
  (it *modifies* your HTML, unlike sitemap/robots which write separate files). **Behaviour
  change:** sites that relied on automatic OG tags must now pass `--seo`. The legacy
  `--seo-off` flag and `seo_off` config key are still accepted as deprecated no-ops.

### Docs
- 📚 **Greatly expanded README** for both humans and AI agents: a new "Project & Content
  Structure" section (annotated directory tree, `pages/` vs `posts/<subfolder>/` rules,
  `metadata.json` shape, minimal end-to-end example), a complete **Frontmatter Reference**
  table, richer argument/path-resolution docs, and a "Common Recipes (task → command)"
  cheat-sheet.

## [1.8.1] - 2026-07-11

Server-hardening and packaging release. The built-in server gains optional public-facing
capabilities (TLS, HTTP/2, HTTP/3, compression, limits); the build gains extra archive
formats. Every addition is opt-in; default behaviour (plain HTTP dev server, ZIP) is unchanged.

### Added
- ✨ **Optional server TLS** — `--tls-cert=`/`--tls-key=` (manual PEM) or `--tls-auto` +
  `--tls-domain=` (automatic Let's Encrypt via `autocert`). HTTP/2 is negotiated
  automatically over TLS (ALPN).
- ✨ **HTTP/3 (QUIC)** — `--http3` serves HTTP/3 alongside HTTP/2 and advertises it via
  `Alt-Svc` (requires TLS; `github.com/quic-go/quic-go/http3`).
- ✨ **Server hardening middlewares** — `--gzip` (content compression), security headers
  (`X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, HSTS under TLS),
  cache-control (immutable for fingerprinted assets, `no-cache` for HTML), `--max-conns=N`
  (connection cap via `netutil.LimitListener`), `--mem-limit=SIZE` (runtime GC soft limit).
- ✨ **tar.gz / tar.xz archive output** — `--targz` and `--tarxz` alongside `--zip`
  (`archive/tar` + `compress/gzip`; `github.com/ulikunitz/xz`).
- ✨ **HTML sanitization (FE-005)** — `--sanitize-html` / `sanitize_html: true` runs raw
  HTML in markdown through the bluemonday UGC policy.
- ✨ **Timezone-aware dates (I18N-001)** — `timezone: Europe/Warsaw` / `--timezone=` renders
  content dates (permalink `:year/:month/:day` tokens, `Date`/`Modified` template context)
  in an IANA zone; `language_timezones:` overrides it per content language. The IANA db is
  embedded (`time/tzdata`) so static/Windows builds resolve zones. Empty = previous
  behaviour (no conversion).
- 🚀 **Native deploy (`--deploy=`)** — SSG publishes the output tree itself, no external
  CLI. Providers: **Cloudflare Pages** (Direct Upload API — blake3 manifest, upload only
  what changed), **GitHub Pages** (force-push to `gh-pages`), **Netlify** (digest deploy
  API), **Vercel** (files + deployments API), **FTP**, and **SFTP/SSH** (host-key verified
  against `known_hosts`). Flags `--deploy-project`/`--deploy-branch`/`--deploy-target`; all
  secrets come from the environment, never the config file. Runs after build + webp/zip.
- 🧱 **ARM improvements** — `linux/arm/v7` (GOARM=7) release binary + Docker platform;
  multi-arch cross-compile via buildx `TARGETARCH`/`TARGETVARIANT`.
- 🔤 **Template engines documented as shipping** — README/CLI now correctly list pongo2,
  mustache and handlebars as supported (they render the theme's own templates; GO-007).

### Changed
- ♻️ **Flag parsing refactor** — boolean and simple string `--flag=value` options are now
  table-driven; the value switch is split into focused helpers (resolves SonarCloud
  S1479/S3776/S1192, keeps each function under the complexity budget).
- ♻️ **`build()` split** into `runWebP` / `runArchives` / `runDeploy` helpers.

### Fixed
- 🔧 **OPS-009** — homebrew tap push uses an `http.extraheader` auth header instead of
  embedding the token in the remote URL.
- 🔧 **OPS-011** — CI/Docker workflows add a `concurrency:` group (cancel in-progress for
  branches, never for tags).
- 🔧 **OPS-013** — pinned tool versions (golangci-lint v2.12.2, govulncheck v1.3.0).
- 🔧 **FE-002** — theme muted-text colours raised to WCAG 2.2 AA (`krowy` 5.72:1,
  `simple` 5.65:1).
- 🔧 **FE-006 / FE-008** — OpenGraph/meta locale corrected to `en_US` / `en-US`; schema
  description de-hardcoded to `{{.Domain}}`.
- 🔒 **SonarCloud S5445** — the autocert cache (Let's Encrypt private keys) no longer falls
  back to the shared, world-predictable system temp dir; it uses per-user cache/home paths.
- 🔒 **SEC-014** — `--sanitize-html` now holds on every render path: alt engines
  (pongo2/mustache/handlebars), full-content feeds and raw `{{.Content}}` (plain string →
  auto-escape when the sanitizer is on). Trusted shortcode output ([youtube]/[embed],
  custom shortcodes) survives sanitization via token protection (GO-037); hostile iframes
  in content do not.
- 🔒 **SEC-015** — generator SEO meta tags HTML-escape attribute values (Go `%q` allowed
  attribute injection through titles/descriptions).
- 🔧 **GO-033** — `Alt-Svc` (HTTP/3 advertisement) is built from the configured port instead
  of quic-go's `SetQUICHeaders` (which needs a live listener); present from the first TCP
  response; `TestAltSvcMiddleware` green again.
- 🔧 **GO-012/019/020/034** — server: `--gzip` no longer corrupts Range requests;
  `--max-conns` enforced in `--tls-auto` mode too; `--tls-domain=a.com,b.com` split into a
  proper autocert whitelist; autocert `:80` bind failures logged; IPv6 `--host` handled via
  `net.JoinHostPort`.
- 🔧 **GO-013/014/015/030/031/041 (mddb)** — `--mddb-lang` actually filters (HTTP body +
  client-side; gRPC proto has no lang field → client-side); single-element
  tags/categories/aliases no longer dropped; pagination survives a missing/malformed
  `X-Total-Count` and server-clamped page sizes; gRPC string IDs normalized (`asInt`);
  `AddedAt==0` no longer becomes 1970-01-01 and dates are pinned UTC (reproducible URLs);
  checksum query URL-escaped.
- 🔧 **GO-016/017/032/038 (webp)** — uppercase extensions (`Photo.JPG`) convert correctly;
  originals deleted only when the .webp exists; reference rewriting is scoped to local
  attribute/`url()` refs with existing targets (CDN URLs and prose untouched, `.HTML`/`.CSS`
  processed); srcset includes the full-size original (RIFF-header width parser, no new
  deps); `data-src` and self-closing `<img/>` are safe.
- 🔧 **GO-021/022/023/037 (generator)** — feed summaries truncate by runes (valid UTF-8);
  `--minify-html` preserves `<pre>/<textarea>/<script>/<style>`; a post whose `link` has no
  path no longer overwrites the homepage; `--sanitize-html` no longer deletes video embeds.
- 🔧 **GO-024/025/035/036/018/046 (CLI)** — ZIP/tar output `Close` errors propagate (no more
  corrupt archives reported as success); watch mode no longer loses edits made during a
  rebuild; symlinks archive correctly as symlink entries; space-separated flag values are
  not miscounted as positional args; `--mddb-watch` (boolean form) works; vacuous
  `handleConfigSkip` removed.
- 🔧 **GO-026/027/039 (parser)** — frontmatter delimiter tolerant of trailing spaces/CRLF;
  code-fence tracking (no more eaten `# comment` lines or hijacked `## Content-…` headings);
  10 MB line buffer (base64 data-URIs parse); unclosed frontmatter is a clear error, not a
  silent empty page.
- 🔧 **GO-028/029/040 (themes)** — `.tar.gz` theme URLs rejected up-front with a clear
  message; zip prefix stripped only when truly common to all entries (no more flattened
  layouts); `main`→`master` branch fallback for GitHub/GitLab archives; extraction `Close`
  errors propagate.
- 🧹 **GO-042/043** — dead code removed: `mddb.ErrorResponse`, `models.Metadata.ExportedAt`,
  unread `generator.Config` copies (`ImageSizes*`, `Mddb.Watch*`).

### Performance
- ⚡ **PERF-001** — `--lastmod-from-git` runs one `git log --name-only` scan (path→date map)
  instead of one `git log` process per page/feed entry (minutes saved at 1k+ posts).
- ⚡ **PERF-002** — shortcode templates are parsed once per build and cached (previously
  stat+read+parse per occurrence per page).
- ⚡ **PERF-003** — fingerprint reference rewriting precompiles its regexes once per walk
  (was O(pages × assets) compiles + rescans).
- ⚡ **PERF-006** — ~25 hot-path regexes hoisted to package level; `fixMediaPaths` rewrites
  WordPress image URLs in a single pass (was a fresh regex + full-document rescan per image).
- ⚡ **PERF-009/010/011** — link-checker target memoization; mddb metadata fetched with the
  configured batch size (was hardcoded 100 → 10× fewer round trips); srcset variant stats
  and width decodes memoized per build.

### Docs
- 📚 **DOC-001** — `docs/STYLES.md` documents theme palettes with contrast ratios.
- 📚 **DOC-006** — `SECURITY.md` Supported Versions refreshed to the 1.8.x line.

### Testing
- ✅ Coverage raised on the packages below 96%: `cmd/ssg` 65→80%, `internal/webp` 92→96.5%,
  `internal/generator` 89→91.7%, `internal/theme` 94.8→95.5%. Added server, archive, mddb
  (mock-server), sanitizer and WebP responsive-variant tests.
- ✅ New `internal/deploy` package tested with mock HTTP servers (Cloudflare/Netlify/Vercel),
  a local bare-repo git push (GitHub Pages), manifest/hash and URL/credential unit tests.

## [1.8.0] - 2026-07-10

Feature release from the post-1.7.x roadmap (`audit/roadmap/`) plus audit fixes. Every new
feature is opt-in behind a config flag; default behaviour is unchanged.

### Added
- ✨ **Configurable permalinks (SEO-001)** — `permalinks:` per content type with tokens
  `:year :month :day :slug :category` (e.g. `/:year/:month/:slug/`); flags
  `--permalink-post=` / `--permalink-page=`. Empty = current date/slug behaviour.
- ✨ **Frontmatter aliases (SEO-002)** — `aliases: [/old/path/]` emits meta-refresh +
  canonical + `noindex` redirect stubs, excluded from the sitemap; collisions are skipped.
- ✨ **`--lastmod-from-git` (SEO-004)** — sitemap `<lastmod>` from each source file's last
  git commit, with graceful fallback outside git or for mddb content.
- ✨ **Reading time / word count (BLOG-006)** — `.WordCount` and `.ReadingTime` exposed to
  all engines (markup stripped; 200 wpm, rounded up).
- ✨ **Pagination (BLOG-003)** — `paginate: N` / `--paginate=N` splits the index into
  `/page/N/` and adds a `.Pager` (Current/Total/PerPage/PrevURL/NextURL). `0` = disabled.
- ✨ **Working source maps (BLOG-007 / GO-004)** — `--sourcemap` now truly emits v3
  `*.js.map` / `*.css.map` (line-preserving minification → exact mappings); the flag is no
  longer a no-op.
- ✨ **Asset fingerprinting (ASSET-001)** — `fingerprint: true` / `--fingerprint`:
  sha256 → `name.<hash8>.ext`, `assets-manifest.json`, reference rewrite in HTML and
  CSS (`url()`/`@import`), deterministic across builds. Terminal asset step.
- ✨ **Responsive images (ASSET-004)** — `image_sizes: [480,960,1600]` emits WebP variants
  (no upscaling) and `<img srcset>`/`sizes`; `--image-sizes=` / `--image-sizes-attr=`.
- ✨ **Math rendering (AX-004)** — `math: true` / `--math` detects `$$…$$` / ```` ```math ````
  and injects KaTeX only on pages that use it (`.HasMath` exposed).
- ✨ **Series (AX-005)** — `series:` frontmatter → `/series/{slug}/` landing pages
  (`series.html`, fallback `category.html`) and `.SeriesPrev*/.SeriesNext*` navigation.
- ✨ **Data files (PLAT-002)** — `data/*.yaml|*.json` loaded into `.Data.*` (nested by
  subdirectory); `data_dir:` / `--data-dir=`.
- ✨ **Build hooks (PLAT-001)** — `hooks:` `pre_build` / `post_build` / `post_page` exec
  hooks (argv-split, no shell, 60 s timeout, trusted local config only), context via env
  `SSG_OUTPUT_DIR` / `SSG_PHASE` / `SSG_PAGE_PATH`.
- ✨ **i18n / multilingual (PLAT-005)** — `languages:` + `default_language:` produce
  language-prefixed output (`/en/…`) with `.Translations`, `.Hreflang`, `.Languages`
  context and `hreflang`/`x-default` alternates.
- ✨ **Incremental watch (PLAT-006)** — `--watch` now gates rebuilds on a content
  signature, skipping touch-only (mtime-but-not-bytes) events; any real change still
  triggers a full, correct rebuild.
- ✨ **Single source of version truth (DOC-005)** — `VERSION` file + `scripts/sync-version.sh`
  (`--check`) + Makefile `-X main.Version`; the version propagates into every packaging
  manifest (FreeBSD/OpenBSD/deb/rpm/brew/install.sh).
- ✨ **Collection renderer + archives (BLOG-001/004/005)** — shared archive renderer powers
  `/tag/{slug}/` and `/author/{slug}/` listings (`tag.html`/`author.html`, fallback
  `category.html`), included in the sitemap.
- ✨ **Atom feeds (BLOG-002)** — `feed: true` writes `feed.xml` at the root and per
  category/tag; `feed_items` / `feed_full_content`. Closes the FE-010 feed gap.
- ✨ **Generator SEO partial (SEO-003)** — OpenGraph + Twitter Card + JSON-LD (Article/WebSite)
  injected into pages lacking their own OG tags, plus feed + hreflang links; `seo_off` opts out.
- ✨ **Internal link checker (SEO-005)** — `--check-links[=warn|strict]` validates internal
  href/src against the output tree (no network); strict fails the build.
- ✨ **Syntax highlighting (AX-001)** — `highlight: true` renders code blocks via Chroma;
  `highlight_style`.
- ✨ **Table of contents (AX-002)** — `toc: true` exposes `.TOC`; `[toc]` expands inline;
  `toc_depth`; anchors use goldmark auto heading IDs.
- ✨ **Footnotes (AX-003)** — goldmark footnote syntax (`[^1]`) is enabled by default.
- ✨ **Asset bundling (ASSET-002)** — `bundles:` concatenates CSS/JS groups before
  minify/fingerprint.
- ✨ **Output formats & search (PLAT-003/PLAT-004)** — `outputs: [html, json]` writes a
  per-page `index.json`; `search_index: true` writes `search-index.json` for client-side search.
- ✨ **Alternate template engines (GO-007)** — `--engine=pongo2|mustache|handlebars` now
  render for real; themes must be authored in that engine's syntax.

### Security
- 🔒 **mddb API key not sent over plaintext (SEC-007)** — the HTTP client refuses to attach
  `Authorization: Bearer` over `http://` to a non-loopback host (https:// / loopback allowed).
- 🔒 **gRPC transport security (SEC-004)** — the gRPC client selects TLS from the scheme
  (`grpcs://`/`https://` → TLS; `grpc://`/`http://` → insecure; bare host → TLS unless
  loopback) and refuses to send an API key over an insecure channel to a non-loopback host.

### Fixed
- 🐛 **No-frontmatter files no longer silently dropped (GO-009)** — a `.md` file without an
  opening `---` is treated as published content instead of yielding empty output.
- 🐛 **`datetime` attribute leading space (FE-009)** — `<time datetime>` in the krowy/imd
  themes no longer emits `datetime=" 2026-…"` (invalid machine date).
- 🐛 **Hugo theme conversion wired (GO-010)** — `--online-theme` now converts a downloaded
  Hugo theme's `layouts/`+`static/`+`assets/` into the SSG layout; dead `ToMetadata` removed.
- 🐛 **Dead/broken `base.html` removed (FE-007)** — the unused krowy/simple `base.html` (with
  invalid `{{template " description"}}` names) are gone.

### Privacy / DevOps / Docs
- 🔏 **No Google Fonts CDN (FE-003)** — first-party themes drop external font requests and
  use a system font stack (no visitor IP leak to Google).
- 🐳 **Container hardening** — `docker-compose.yml` gains log caps, healthchecks and
  resource limits/reservations via a YAML anchor (OPS-003); the Dockerfile gains a
  `HEALTHCHECK` (OPS-004); every CI job gets `timeout-minutes` (OPS-007).
- 📚 **Docs/Makefile** — README deb/rpm versions and INSTALL.md artifact links corrected and
  made version-resilient (DOC-002/DOC-004); complete `.PHONY` and demo targets on
  `test-content` (DOC-007/DOC-008); CHANGELOG compare links (DOC-011); `make security`
  target running gosec + govulncheck (DOC-012).

### Removed
- 🧹 **`LICENSE.md` duplication (DOC-010)** — `LICENSE.md` is now a pointer to the canonical
  `LICENSE` (BSD-3-Clause).

## [1.7.15] - 2026-07-09

Audit hardening round: 5 security + 3 correctness fixes from the local audit backlog.

### Security
- 🔒 **Decompression-bomb total limit (SEC-006)** — theme extraction now enforces a
  cumulative size cap (500 MB), a per-file cap (100 MB) and an entry-count cap (10 000)
  in addition to bounding the download itself, so a malicious archive can no longer
  exhaust disk/memory.
- 🔒 **Theme download timeout & redirect cap (SEC-008)** — `theme.Download` uses a bounded
  `http.Client` (30 s timeout, ≤5 redirects) instead of `http.DefaultClient`, preventing
  hangs and redirect-loop SSRF-lite.
- 🔒 **Bounded mddb response reads (SEC-009)** — every mddb HTTP body is wrapped in an
  `io.LimitReader` (64 MB payloads, 64 KB error bodies) so a hostile/broken server cannot
  exhaust memory via `io.ReadAll`/streaming decode.
- 🔒 **Archive file permissions clamped (SEC-010)** — extracted files/dirs use fixed safe
  modes (`0644`/`0755`) instead of trusting `f.Mode()` from the archive.
- 🔒 **Dev server binds loopback by default (SEC-012)** — the built-in server now listens on
  `127.0.0.1` instead of `0.0.0.0`; exposing on all interfaces requires an explicit
  `--host=0.0.0.0` (new `--host` flag / `host:` config, default `127.0.0.1`).

### Fixed
- 🐛 **`sitemap: no` honored for file content (GO-003)** — the `sitemap` frontmatter field
  is now parsed for file-based pages (previously only mddb set it), so `sitemap: no`
  correctly excludes a page from `sitemap.xml`.
- 🐛 **`--sourcemap` is no longer a silent no-op (GO-004)** — the flag now prints a clear
  "not yet implemented" notice and the help text is truthful.
- 🐛 **`recentPosts` negative-count panic fixed (GO-008)** — `{{recentPosts -1}}` no longer
  panics with slice-bounds-out-of-range; the count is clamped at both ends.

## [1.7.14] - 2026-07-08

### Security
- 🔒 **Go toolchain bumped to 1.26.5 (GO-2026-5856)** — go1.26.4's `crypto/tls`
  is affected by an Encrypted Client Hello privacy leak (reachable via the dev
  server, mddb client, and theme downloader). Pinned `GO_VERSION` and the
  Dockerfile builder image to 1.26.5, where it is fixed. `govulncheck` is clean.
- 🔒 **Path traversal / arbitrary write via slug/link hardened (SEC-001)** — output
  sub-paths derived from `slug`/`link` (fully controlled by a remote `mddb` server) are
  now sanitized (`models.SanitizeRelPath`), and every page/post/category write is verified
  to stay within the output directory (`ensureWithinOutput`). Malicious values such as
  `../../../etc/...` can no longer escape the output directory.
- 🔒 **Script injection in the GitHub composite action closed (SEC-002)** — `action.yml`
  no longer interpolates `${{ inputs.* }}` inside `run:` blocks. All inputs are passed via
  `env:` and referenced as quoted shell variables; build flags are assembled as a bash
  array; `version`/`webp-quality`/`engine` are validated. Prevents RCE on the runner.
- 🔒 **CI/CD supply-chain hardening (OpenSSF Scorecard)** — resolves the open code-scanning
  alerts:
  - **Token-Permissions** — added least-privilege top-level `permissions: contents: read`
    to every workflow that lacked one (`ci.yml`, `docker.yml`, `snap.yml`, `test-action.yml`);
    jobs that need more (release, GHCR push) elevate locally.
  - **Pinned-Dependencies** — every third-party GitHub Action is now pinned to a full commit
    SHA with a `# vX` comment (Dependabot still updates them), across all six workflows.
  - **Binary-Artifacts** — removed the 21 MB compiled `ssg` binary that was committed to the
    repository and added `/ssg`, `/ssg-*` to `.gitignore` and `.dockerignore`.
- 🔒 **Module toolchain floor raised to go1.26.5** — `go.mod`'s `go` directive is now
  `1.26.5`, so any build (not just CI/Docker) uses the toolchain where GO-2026-5856
  (`crypto/tls` ECH leak) and GO-2026-4970 (`os`) are fixed. `govulncheck ./...` is clean.
- 🔒 **cwebp argument-injection hardened (SEC-011)** — image paths passed to the `cwebp`
  binary are now prefixed with `./` when relative, so a file named like `-o.png` can no
  longer be interpreted as a `cwebp` flag.

### Added
- ✨ **`static/` passthrough directory (`--static-dir`, `static_dir:`)** — a project-level
  static directory is now copied verbatim into the output during generation.

### Fixed
- 🐛 **Panic in `fixMediaPaths` on empty media file (GO-001)** — an empty
  `MediaDetails.File` previously caused `filename[:len-4]` to panic (slice bounds out of
  range) and crash the whole build. The filename is now trimmed with `filepath.Ext` and
  empty names are skipped safely.
- 🐛 **mddb media details were dropped (GO-006)** — `extractMediaFromDoc` now populates
  `MediaDetails.file/width/height`, so mddb-sourced media has correct paths (this was the
  root cause of GO-001).
- 🐛 **`--engine` flag no longer silently ignored (GO-002)** — only the Go
  (`html/template`) engine is wired into rendering. Requesting `pongo2`/`mustache`/
  `handlebars` now fails fast with a clear "not yet implemented" error instead of silently
  rendering with Go. Help text and the action input description updated accordingly.
- 🐛 **gRPC connection leak in watch mode fixed (GO-005)** — `MddbClient` now exposes
  `Close()` (HTTP no-op, gRPC closes the connection) and `loadContentFromMddb` defers it.
  A fresh client is created on every `Generate()`, so `--mddb-watch` rebuilds no longer
  leak `*grpc.ClientConn` connections and goroutines.
- 🐛 **All `static/` files and subdirectories now reach the output (#8)** — previously only a
  fixed subset was emitted, so directories like `downloads/`, `assets/`, `scripts/`, `styles/`
  and files like `manifest.json` were silently dropped. The generator now copies the entire
  `static/` tree (configurable via `--static-dir` / `static_dir:`, default `static`) verbatim
  to the output. A missing directory is a no-op, so existing sites are unaffected.

## [1.7.13] - 2026-04-08

### Fixed
- 🐛 **Shortcode templates now have FuncMap** — `safeHTML`, `decodeHTML`, `getCategoryName`, `getAuthorName`, and other template functions are now available in shortcode templates (fixes #11)
  - `{{.InnerContent | safeHTML}}` works correctly — HTML is no longer auto-escaped
  - All standard template functions available: `formatDate`, `formatDatePL`, `stripHTML`, `default`, `dict`, etc.

## [1.7.12] - 2026-04-08

### Added
- ✨ **Bracket shortcodes with attributes and closing tags** - WordPress-style shortcode syntax (requires `shortcode_brackets: true`)
  - `[name attr="val"]` — self-closing with inline attributes, available as `{{.Attrs.key}}` in template
  - `[name]content[/name]` — closing tag with inner content, available as `{{.InnerContent}}` in template
  - `[name attr="val"]content[/name]` — combined attributes and inner content
  - Config-defined fields (Title, Text, Url, etc.) remain available alongside inline attrs
  - Unknown shortcodes are left untouched (no silent removal)

## [1.7.11] - 2026-04-08

### Added
- ✨ **Flexible author and category fields** - Frontmatter `author` and `categories` now accept both integer IDs and string values
  - `author: 3` (int ID) — works as before
  - `author: "Jan Kowalski"` (name) — resolved to ID via author name lookup
  - `author: "jan-kowalski"` (slug) — resolved to ID via author slug lookup
  - `categories: [1, 5]` (int IDs) — works as before
  - `categories: ["Humor", "Technology"]` (names) — resolved to IDs via category name/slug lookup
  - Numeric strings (e.g., `author: "42"`) are parsed as integers automatically
  - Resolution is case-insensitive
  - Same flexibility works for MDDB content source
  - Unresolved string values (no matching author/category found) are silently ignored
- ✨ **WordPress-style bracket shortcodes** - opt-in via `shortcode_brackets: true`
  - Enables `[shortcode_name]` syntax alongside existing `{{shortcode_name}}`
  - Only defined shortcodes are matched — unknown `[tags]` are left untouched
  - Disabled by default to avoid conflicts with markdown link syntax

## [1.7.10] - 2026-04-06

### Added
- ✨ **Rewrite `.md` links to final URLs** - opt-in via `rewrite_md_links: true` (closes #5)
- ✨ **Sitemap exclusion** - pages/posts with `robots: "noindex"`, `layout: "redirect"`, or `sitemap: "no"` are excluded from `sitemap.xml` (closes #7)
  - Rewrites `href="AUTHENTICATION.md"` → `href="/authentication/"` based on actual slug
  - Handles relative prefixes `./file.md`, `../dir/file.md` — only base filename is matched
  - Priority: exact source filename > lowercase > slug-derived
  - Unknown `.md` links are left untouched
  - Disabled by default to avoid breaking sites serving raw `.md` files
- ✨ **Auto-derive slug from filename** - when no `slug:` in frontmatter, derived from filename
  - `AUTHENTICATION.md` without slug → slug `authentication` → `/authentication/`
- ✨ **`preserve_slug_case` option** - control URL casing for slugs derived from filenames
  - Default (`false`): lowercased — `API.md` → `/api/`
  - `preserve_slug_case: true` — original case kept — `API.md` → `/API/`

### Fixed
- Fix sitemap: use file modification time when `date`/`modified` fields are empty instead of writing `0001-01-01`
- Fix template fallback detection for custom page layouts

## [1.7.9] - 2026-04-06

### Added
- ✨ **Configurable pages and posts paths** - Override default `pages/` and `posts/` subdirectory names via config
  - `pages_path: "docs"` — read static pages from `content/{source}/docs/` instead of `pages/`
  - `posts_path: "articles"` — read posts from `content/{source}/articles/` instead of `posts/`
  - Default behaviour (`pages/` and `posts/`) is preserved when not set

## [1.7.8] - 2026-04-06

### Added
- ✨ **Template variables** - Define custom variables in `.ssg.yaml` available in all templates as `{{.Vars.key}}`
  - Flat and nested structures supported: `{{.Vars.gtm}}`, `{{.Vars.api.endpoint}}`
  - Values starting with `$` are resolved from OS environment variables at build time (e.g. `"$GTM_CODE"`)
  - All variables automatically exported as environment variables with `SSG_` prefix (e.g. `SSG_GTM`, `SSG_API_ENDPOINT`)
  - Available in every template context: index, page, post, category

## [1.7.7] - 2026-04-01

### Added
- ✨ **Skip minification for specific elements** - Use `<!-- htmlmin:ignore -->` comments (fixes #2)
  - Wrap content with `<!-- htmlmin:ignore -->...<!-- /htmlmin:ignore -->` to preserve whitespace
  - Perfect for Mermaid.js diagrams, code blocks, and pre-formatted content
  - Multiple ignore blocks supported in a single file

## [1.7.6] - 2026-04-01

### Fixed
- 🐛 **Pages directory now supports subdirectories** - Recursive scanning of `pages/` directory (fixes #1)
  - `content/pages/docs/intro.md` → `/docs/intro/`
  - `content/pages/docs/advanced/guide.md` → `/docs/advanced/guide/`
  - Works for both pages and posts (via category subdirectories)

## [1.7.4] - 2026-04-01

### Fixed
- 🐛 **Markdown parser fallback mode** - Content without `## Excerpt` or `## Content` markers is now properly parsed
  - Previously, markdown files without explicit section markers would have empty content
  - Now all content after frontmatter is treated as content when no markers are present

## [1.7.3] - 2026-03-31

### Added
- ✨ **Dynamic MDDB metadata fields with top-level access** - Custom metadata fields are flattened to template root
  - Use `{{.dupa}}` directly instead of `{{.Extra.dupa}}` or `{{.Page.Extra.dupa}}`
  - All standard Page fields also available at root: `{{.Title}}`, `{{.Content}}`, `{{.Slug}}`, etc.
  - Backward compatible: `{{.Page.Title}}` and `{{.Post.Title}}` still work
  - URL helpers at root level: `{{.URL}}`, `{{.CanonicalURL}}`, `{{.OutputPath}}`
- ✨ **Additional SEO fields from MDDB** - Now extracts: `description`, `keywords`, `lang`, `canonical`, `robots`, `featured_image`, `tags`, `category`, `layout`, `template`

## [1.7.2] - 2026-03-31

### Added
- 🔗 **Page output format** (`--page-format` / `page_format`) - Control how HTML files are generated
  - `directory` (default): `slug/index.html` - clean URLs with trailing slash
  - `flat`: `slug.html` - direct HTML files (e.g., `/docs/introduction.html`)
  - `both`: generates both formats for maximum compatibility
  - Works for both pages and posts
  - Config file option: `page_format: "flat"`

### Documentation
- 📖 Updated README.md with complete MDDB gRPC and watch mode documentation
- 📖 Updated man page with all MDDB options (protocol, watch, batch-size)
- 📖 Updated docs/INSTALL.md to require Go 1.26

## [1.7.1] - 2026-03-31

### Added
- 📎 **Co-located content assets** - Images and media files placed alongside Markdown content files are automatically copied to the corresponding output directory
  - Place `entry-image.png` next to `entry.md` and reference it with `![](entry-image.png)`
  - Supports: PNG, JPG, JPEG, GIF, SVG, WebP, ICO, BMP, TIFF, AVIF, MP4, WebM, OGG, MP3, WAV, PDF, ZIP
  - Works for both pages and posts
- 📖 **Man page** - Comprehensive `ssg.1` man page with full documentation of all options, configuration, and examples
  - Installed automatically via `make install`, DEB, and RPM packages

### Changed
- ⬆️ **Go dependencies updated** - All modules bumped to latest versions
  - goldmark v1.7.16 → v1.8.2
  - grpc v1.79.1 → v1.79.3
  - golang.org/x/net v0.48.0 → v0.52.0
  - golang.org/x/sys v0.39.0 → v0.42.0
  - golang.org/x/text v0.32.0 → v0.35.0
- 🐳 **Docker image updated**
  - Go builder: 1.25 → 1.26
  - Alpine runtime: 3.19 → 3.23
- 🔧 **GitHub Actions updated to latest versions**
  - codecov/codecov-action v4 → v5
  - docker/setup-qemu-action v3 → v4
  - docker/setup-buildx-action v3 → v4
  - docker/login-action v3 → v4
  - docker/metadata-action v5 → v6
  - docker/build-push-action v5 → v7
  - actions/upload-artifact v4 → v7
  - actions/download-artifact v4 → v8
  - github/codeql-action v3 → v4
- 📦 **Snap package updated** - base core22 → core24, platforms syntax
- 🔒 **Security** - Added gosec `#nosec` annotations for all G703/G122 false positives

## [1.7.0] - 2026-03-05

### Added
- ✨ **MDDB gRPC Support** - Optional gRPC connection alongside HTTP
  - CLI flag: `--mddb-protocol=grpc` (default: `http`)
  - YAML config: `mddb.protocol: "grpc"`
  - gRPC port: 11024 (HTTP: 11023)
  - Uses protobuf for faster serialization
  - Full gRPC API generated from MDDB proto file
- ✨ **MDDB Watch Mode** - Auto-rebuild on content changes
  - CLI flags: `--mddb-watch`, `--mddb-watch-interval=SEC`
  - YAML config: `mddb.watch: true`, `mddb.watch_interval: 30`
  - Polls collection checksum and rebuilds when content changes
  - Works with both HTTP and gRPC protocols

### Changed
- Refactored MDDB client to use interface pattern (supports HTTP and gRPC implementations)

## [1.6.2] - 2026-03-05

### Added
- ✨ **MDDB Batch Size** - Configurable batch size for pagination
  - CLI flag: `--mddb-batch-size=N` (default: 1000)
  - YAML config: `mddb.batch_size`
  - Removed hardcoded 1000 limit in `GetByType` - now fetches all documents with pagination

## [1.6.1] - 2026-03-05

### Fixed
- 🐛 **MDDB Client** - Aligned with actual MDDB API format
  - `contentMd` instead of `content`
  - `meta` (arrays) instead of `metadata`
  - `addedAt`/`updatedAt` (unix timestamps) instead of ISO dates
  - `X-Total-Count` header for pagination
  - `/v1/get` returns document directly (no wrapper)
  - `/v1/search` returns array directly
- 🐛 **Install Script** - Fixed download URL pattern for release assets

## [1.6.0] - 2026-03-05

### Added
- ✨ **MDDB Content Source** - Fetch markdown content from [MDDB](https://github.com/tradik/mddb) server
  - Single document fetch via `/v1/get` endpoint
  - Bulk fetch via `/v1/search` endpoint with pagination
  - CLI flags: `--mddb-url`, `--mddb-collection`, `--mddb-key`, `--mddb-lang`, `--mddb-timeout`
  - YAML config support:
    ```yaml
    mddb:
      enabled: true
      url: "http://localhost:8080"
      collection: "blog"
      lang: "en_US"
    ```
  - Automatic conversion of MDDB documents to pages/posts
  - Support for categories, media, and users collections

## [1.5.4] - 2026-02-04

### Added
- ✨ **Configurable shortcodes** - Define reusable content snippets in config
  - Use `{{shortcode_name}}` syntax in markdown content
  - Each shortcode requires a template file (no built-in HTML)
  - Template variables: `{{.Name}}`, `{{.Title}}`, `{{.Text}}`, `{{.URL}}`, `{{.Logo}}`, `{{.Legal}}`, `{{.Data}}`
  - Define in `.ssg.yaml`:
    ```yaml
    shortcodes:
      - name: "promo"
        template: "shortcodes/banner.html"
        title: "Special Offer"
        text: "Get 50% off!"
        url: "https://example.com"
    ```

## [1.5.3] - 2026-02-04

### Added
- ✨ **Relative links conversion** (`--relative-links` / `relative_links: true`)
  - Converts absolute URLs with site domain to relative links
  - Supports `href`, `src`, `action` attributes and `url()` in inline styles
  - Works with https, http, and protocol-relative URLs
  - Preserves external links to other domains

## [1.5.2] - 2026-02-03

### Fixed
- 🐛 **Pretty HTML now reliably removes ALL blank lines** - Refactored algorithm for better reliability
  - Uses line-by-line processing instead of regex for more predictable results
  - Handles CRLF and mixed line endings (Windows compatibility)
  - Added tests for CRLF and mixed line ending scenarios

## [1.5.1] - 2026-02-03

### Fixed
- 🐛 **Link field always takes priority** - If a post has `link` in frontmatter, it's used regardless of `post_url_format` setting
  - `post_url_format` is now a fallback when `link` is not present

## [1.5.0] - 2026-02-03

### Added
- ✨ **Configurable post URL format** (`--post-url-format` / `post_url_format`)
  - `date` (default): `/YYYY/MM/DD/slug/` - date-based URLs
  - `slug`: `/slug/` - SEO-friendly slug-only URLs
  - `link` field from frontmatter **always** takes priority
  - Config file option: `post_url_format: "slug"`

## [1.4.9] - 2026-01-29

### Fixed
- 🐛 **Pretty HTML now removes ALL blank lines** - Improved `--pretty-html` to fully clean HTML output
  - Previously only collapsed 3+ blank lines to 1 blank line
  - Now removes ALL empty/blank lines for truly clean HTML
  - Added comprehensive tests for config file parsing (`pretty_html: true`)

## [1.4.8] - 2026-01-29

### Changed
- 🔒 **Code quality improvements** - Refactored high-complexity functions and fixed all security scanner warnings
  - Reduced cyclomatic complexity in `main()`, `parseFlags()`, `Generate()`, `loadTemplates()`, `ParseMarkdownFile()`
  - Added documented `#nosec` comments for all 41 gosec false positives (CLI tool with trusted inputs)
  - All quality checks pass: golangci-lint, gosec, gocyclo (<15)

### Added
- 🛡️ **OpenSSF Scorecard badge** - Security posture visibility in README

## [1.4.7] - 2026-01-29

### Added
- ✨ **Pretty HTML output** (`--pretty-html`) - Clean up generated HTML without minification
  - Removes excessive blank lines (collapses to max 1 between elements)
  - Removes whitespace-only lines
  - Removes trailing whitespace from lines
  - Keeps readable formatting, not aggressive like minify
  - Also available as `--pretty` shorthand
  - Config file option: `pretty_html: true`

## [1.4.6] - 2026-01-23

### Fixed
- 🐛 **Homepage overwriting prevention** - Pages with `link` field pointing to root URL no longer overwrite the main index.html
  - Generator now skips pages that would generate to root path with a warning
  - Displays hint to change the `link` field or use a different slug
  - Fixes: imd.agency frontpage showing raw content instead of designed homepage template

## [1.4.5] - 2026-01-23

### Fixed
- 🐛 **WordPress metadata parsing** - Handle `width`/`height` as string or int
  - Added `FlexInt` type for flexible JSON unmarshaling
  - Fixes: `json: cannot unmarshal string into Go struct field .media.media_details.width of type int`

## [1.4.4] - 2026-01-18

### Changed
- 📝 **Complete README overhaul** - Hugo-style comprehensive documentation
  - Added detailed Overview section
  - "What Can You Build?" guide with use cases
  - Key Capabilities table
  - Development Workflow documentation
  - Asset Processing details
  - Reorganized Features into categories

## [1.4.3] - 2026-01-18

### Fixed
- 🔧 **Example workflow moved** - `example-deploy.yml` moved to `examples/workflows/`
  - No longer runs on every push to main
  - Users copy it to their own `.github/workflows/`

### Added
- 📁 **Examples directory** - `examples/workflows/` with complete workflow templates
- 📝 Examples README with usage instructions

## [1.4.2] - 2026-01-18

### Fixed
- 🐳 **Docker build optimization** - Only builds on full semver tags (v1.4.2), not major version alias (v1)
- 📄 **Jekyll compatibility** - Escaped Liquid syntax in README.md for GitHub Pages

### Changed
- 🔧 **Code quality** - Refactored main() to reduce cyclomatic complexity (25 → 18)
- 📝 Added LICENSE.md for better Go Report Card detection

## [1.4.1] - 2026-01-18

### Added
- ✅ **Test coverage** for new packages:
  - `engine`: 61.6% coverage
  - `config`: 79.2% coverage
  - `theme`: 26.1% coverage
- 📝 **SECURITY.md** - Security policy and best practices
- 👥 **CONTRIBUTORS.md** - Contribution guidelines
- 🎨 **Template examples** for all engines (pongo2, mustache, handlebars)

### Changed
- 🔄 Updated all dependencies to latest versions
- 📦 Updated GitHub Action with `engine` and `online-theme` inputs

## [1.4.0] - 2026-01-18

### Added
- 🔧 **Multiple template engines** - choose your preferred syntax:
  - `--engine=go` (default) - Go templates
  - `--engine=pongo2` - Jinja2/Django-like templates
  - `--engine=mustache` - Mustache templates
  - `--engine=handlebars` - Handlebars templates
- 🌍 **Online theme download** (`--online-theme=URL`):
  - Download Hugo themes from GitHub/GitLab
  - Support for direct ZIP URLs
  - Auto-extraction to templates directory

### Documentation
- Added comprehensive Template Engines section
- Template syntax comparison for all engines
- Examples for using online themes

## [1.3.4] - 2026-01-17

### Changed
- 📦 **WebP tools now installed automatically** in GitHub Action
  - No need to manually install `cwebp`
  - Works on Linux and macOS runners

## [1.3.3] - 2026-01-17

### Fixed
- 🐛 **Raw binaries now included in releases** - direct download works:
  - `curl -sL .../ssg-linux-amd64 -o ssg` ✅
  - `curl -sL .../ssg-darwin-arm64 -o ssg` ✅
  - `curl -sL .../ssg-windows-amd64.exe -o ssg.exe` ✅
- Fixed CI release job to include all artifact types (archives + raw binaries)

## [1.3.2] - 2026-01-17

### Fixed
- 🔧 **Simplified release asset naming** - removed version from filenames for easier downloads
  - Archives now named `ssg-linux-amd64.tar.gz` instead of `ssg-1.3.1-linux-amd64.tar.gz`
  - Raw binaries also available: `ssg-linux-amd64` (no extension)
- 🐛 Fixed GitHub Action download URL to match new asset naming
- ✅ Added HTTP status and content validation for binary downloads

## [1.3.1] - 2026-01-17

### Added
- 🐳 **Docker support** - minimal Alpine-based image (~15MB)
  - Multi-arch builds: `linux/amd64` and `linux/arm64`
  - Published to GitHub Container Registry: `ghcr.io/spagu/ssg`
  - Docker Compose configuration included
- 🔄 Docker CI workflow for automatic image builds

### Changed
- Reverted to `cwebp` for WebP conversion to support static builds and cross-compilation (removed CGO dependency)
- Changed license to BSD 3-Clause
- ⚡ **GitHub Action now downloads pre-built binary** instead of building from source (much faster!)
  - Added `version` input to specify SSG version
  - Added `minify` and `clean` inputs

### Documentation
- Added Docker installation and usage examples
- Updated GitHub Actions versioning documentation
- Updated License badge
- Added Code of Conduct

## [1.3.0] - 2026-01-17

### Added
- 🌐 **Built-in HTTP server** (`--http` flag) - no need for external Python/Node server
- 🔌 **Custom port** (`--port=PORT`) - default: 8888
- 👀 **Watch mode** (`--watch` flag) - auto-rebuild on file changes (with error recovery)
- 📄 **Config file support** (`--config`) - load settings from YAML, TOML, or JSON
  - Auto-detects `.ssg.yaml`, `.ssg.toml`, `.ssg.json`
  - All CLI flags available in config file
- 🖼️ **WebP conversion** (`--webp`) - requires `cwebp` installed
  - `--webp-quality=N` - compression level 1-100 (default: 60)
- 📝 `stripHTML` template function for clean meta descriptions
- 🧹 **Clean build** (`--clean`) - clean output directory before build
- 🔇 **Quiet mode** (`--quiet`, `-q`) - suppress output, only exit codes
- 🗺️ **Sitemap control** (`--sitemap-off`) - disable sitemap.xml generation
- 🤖 **Robots control** (`--robots-off`) - disable robots.txt generation
- 🗜️ **Minification options**:
  - `--minify-all` - minify HTML, CSS, and JS
  - `--minify-html` - minify only HTML
  - `--minify-css` - minify only CSS
  - `--minify-js` - minify only JS
- 🗂️ **Source maps** (`--sourcemap`) - include source maps in output
- ℹ️ **Version flag** (`--version`, `-v`) - show version info
- ❓ **Help flag** (`--help`, `-h`) - show usage help
- 📦 **Multi-platform packages**:
  - Debian/Ubuntu: `.deb` packages (amd64, arm64)
  - Fedora/RHEL: `.rpm` packages (x86_64, aarch64)
  - Ubuntu Snap: `snap` package
  - macOS Homebrew: `brew install spagu/tap/ssg`
  - FreeBSD/OpenBSD: Port Makefiles
- 🔧 Quick install script (`install.sh`)
- 📖 Comprehensive installation documentation (`docs/INSTALL.md`)

### Changed
- Refactored build logic into reusable function for watch mode
- WebP conversion now uses native Go library (removed `cwebp` dependency)
- Config package for loading settings from files

### Fixed
- Page title overlapping with fixed navigation header
- Text width constrained by `max-width: 65ch` now fills container properly

## [1.2.0] - 2026-01-16

### Added
- 🎬 **GitHub Actions support** - Use SSG as a step in GitHub Actions workflows
- 📋 `action.yml` - Composite action definition with full input/output configuration
- 🔄 CI/CD workflows:
  - `ci.yml` - Test, lint, build, and release pipeline
  - `test-action.yml` - Tests for the GitHub Action itself
  - `example-deploy.yml` - Example Cloudflare Pages deployment workflow
- 📦 Automatic artifact uploads for all platforms
- 🏷️ Automatic release creation from version tags (v*)
- 🧪 Test content for CI validation
- 📂 **Custom directory paths**:
  - `--content-dir=PATH` - specify custom content directory
  - `--templates-dir=PATH` - specify custom templates directory  
  - `--output-dir=PATH` - specify custom output directory
- 😈 **FreeBSD support** - builds for FreeBSD amd64 and arm64
- 🗓️ **Flexible date parsing** - supports multiple formats:
  - RFC3339: `2025-01-01T12:00:00Z`
  - Datetime: `2025-01-01T12:00:00`
  - Date only: `2025-01-01`
  - And more formats

### Changed
- Improved cross-platform build matrix (8 targets now)
- All platforms now include arm64 builds:
  - Linux: amd64, arm64
  - FreeBSD: amd64, arm64
  - macOS: amd64, arm64
  - Windows: amd64, arm64
- Enhanced output path configuration via action inputs

### Fixed
- Date parsing now handles simple `YYYY-MM-DD` format correctly
- Fixed "same file" error in GitHub Action when testing locally with `uses: ./`
- Code cleanup: Fixed unhandled error returns (golangci-lint errcheck)

### Documentation
- Updated README with GitHub Actions usage examples
- Added workflow examples for Cloudflare Pages deployment
- Added CLI options documentation
- Added status badges for Code Quality, Coverage, and Project Stats

## [1.1.0] - 2026-01-13

### Added
- 🖼️ WebP image conversion (`--webp` flag) - reduces image sizes by ~70%
- 📦 ZIP deployment package (`--zip` flag) for Cloudflare Pages
- ☁️ Cloudflare Pages support with `_headers` and `_redirects` files
- 📊 Markdown table support (GFM extension)
- 🔗 Automatic media path fixing (relative to absolute)
- 🗺️ Sitemap.xml generation
- 🤖 robots.txt generation
- 🔐 SEO meta tags (Open Graph, Twitter Card, Schema.org JSON-LD)

### Changed
- Improved image path handling in HTML and CSS files
- Better srcset handling for responsive images

### Fixed
- Fixed relative media paths in href attributes
- Fixed srcset image extensions when using --webp

## [1.0.0] - 2026-01-13

### Added
- 🚀 Initial release of SSG (Static Site Generator)
- 📝 Markdown parser with YAML frontmatter support
- 🎨 Two templates: **simple** (dark) and **krowy** (green/farm theme)
- 📄 Page generation with SEO-friendly URLs
- 📝 Post generation with category support
- 📁 Category listing pages
- 🖼️ Media file copying
- 📱 Responsive design for both templates
- ♿ WCAG 2.2 color contrast compliance
- 🧪 Unit tests for parser and generator
- 📖 Comprehensive documentation
- 🔧 Makefile with colored output and help

### Templates
- **simple**: Modern dark theme with glassmorphism, purple gradient accents, micro-animations
- **krowy**: Light green farm theme inspired by krowy.net, natural colors, cow emoji logo

### Technical
- Go 1.25+ required
- Single binary output
- Dependencies: gopkg.in/yaml.v3, github.com/yuin/goldmark
- Cross-platform build support (Linux, macOS, Windows)

<!-- Compare links (DOC-011) -->
[Unreleased]: https://github.com/spagu/ssg/compare/v1.9.28...HEAD
[1.9.28]: https://github.com/spagu/ssg/compare/v1.9.27...v1.9.28
[1.9.27]: https://github.com/spagu/ssg/compare/v1.9.26...v1.9.27
[1.9.26]: https://github.com/spagu/ssg/compare/v1.9.25...v1.9.26
[1.9.25]: https://github.com/spagu/ssg/compare/v1.9.24...v1.9.25
[1.9.24]: https://github.com/spagu/ssg/compare/v1.9.23...v1.9.24
[1.9.23]: https://github.com/spagu/ssg/compare/v1.9.22...v1.9.23
[1.9.22]: https://github.com/spagu/ssg/compare/v1.9.21...v1.9.22
[1.9.21]: https://github.com/spagu/ssg/compare/v1.9.20...v1.9.21
[1.9.20]: https://github.com/spagu/ssg/compare/v1.9.19...v1.9.20
[1.9.19]: https://github.com/spagu/ssg/compare/v1.9.18...v1.9.19
[1.9.18]: https://github.com/spagu/ssg/compare/v1.9.17...v1.9.18
[1.9.17]: https://github.com/spagu/ssg/compare/v1.9.16...v1.9.17
[1.9.16]: https://github.com/spagu/ssg/compare/v1.9.15...v1.9.16
[1.9.15]: https://github.com/spagu/ssg/compare/v1.9.14...v1.9.15
[1.9.14]: https://github.com/spagu/ssg/compare/v1.9.13...v1.9.14
[1.9.13]: https://github.com/spagu/ssg/compare/v1.9.12...v1.9.13
[1.9.12]: https://github.com/spagu/ssg/compare/v1.9.11...v1.9.12
[1.9.11]: https://github.com/spagu/ssg/compare/v1.9.10...v1.9.11
[1.9.10]: https://github.com/spagu/ssg/compare/v1.9.9...v1.9.10
[1.9.9]: https://github.com/spagu/ssg/compare/v1.9.8...v1.9.9
[1.9.8]: https://github.com/spagu/ssg/compare/v1.9.7...v1.9.8
[1.9.7]: https://github.com/spagu/ssg/compare/v1.9.6...v1.9.7
[1.9.6]: https://github.com/spagu/ssg/compare/v1.9.5...v1.9.6
[1.9.5]: https://github.com/spagu/ssg/compare/v1.9.4...v1.9.5
[1.9.4]: https://github.com/spagu/ssg/compare/v1.9.3...v1.9.4
[1.9.3]: https://github.com/spagu/ssg/compare/v1.9.2...v1.9.3
[1.9.2]: https://github.com/spagu/ssg/compare/v1.9.1...v1.9.2
[1.9.1]: https://github.com/spagu/ssg/compare/v1.9.0...v1.9.1
[1.9.0]: https://github.com/spagu/ssg/compare/v1.8.85...v1.9.0
[1.8.85]: https://github.com/spagu/ssg/compare/v1.8.84...v1.8.85
[1.8.84]: https://github.com/spagu/ssg/compare/v1.8.83...v1.8.84
[1.8.83]: https://github.com/spagu/ssg/compare/v1.8.82...v1.8.83
[1.8.82]: https://github.com/spagu/ssg/compare/v1.8.81...v1.8.82
[1.8.81]: https://github.com/spagu/ssg/compare/v1.8.80...v1.8.81
[1.8.80]: https://github.com/spagu/ssg/compare/v1.8.79...v1.8.80
[1.8.79]: https://github.com/spagu/ssg/compare/v1.8.78...v1.8.79
[1.8.78]: https://github.com/spagu/ssg/compare/v1.8.77...v1.8.78
[1.8.77]: https://github.com/spagu/ssg/compare/v1.8.76...v1.8.77
[1.8.76]: https://github.com/spagu/ssg/compare/v1.8.75...v1.8.76
[1.8.75]: https://github.com/spagu/ssg/compare/v1.8.74...v1.8.75
[1.8.74]: https://github.com/spagu/ssg/compare/v1.8.73...v1.8.74
[1.8.73]: https://github.com/spagu/ssg/compare/v1.8.72...v1.8.73
[1.8.72]: https://github.com/spagu/ssg/compare/v1.8.71...v1.8.72
[1.8.71]: https://github.com/spagu/ssg/compare/v1.8.70...v1.8.71
[1.8.70]: https://github.com/spagu/ssg/compare/v1.8.69...v1.8.70
[1.8.69]: https://github.com/spagu/ssg/compare/v1.8.68...v1.8.69
[1.8.68]: https://github.com/spagu/ssg/compare/v1.8.67...v1.8.68
[1.8.67]: https://github.com/spagu/ssg/compare/v1.8.66...v1.8.67
[1.8.66]: https://github.com/spagu/ssg/compare/v1.8.65...v1.8.66
[1.8.65]: https://github.com/spagu/ssg/compare/v1.8.64...v1.8.65
[1.8.64]: https://github.com/spagu/ssg/compare/v1.8.63...v1.8.64
[1.8.63]: https://github.com/spagu/ssg/compare/v1.8.62...v1.8.63
[1.8.62]: https://github.com/spagu/ssg/compare/v1.8.61...v1.8.62
[1.8.61]: https://github.com/spagu/ssg/compare/v1.8.60...v1.8.61
[1.8.60]: https://github.com/spagu/ssg/compare/v1.8.59...v1.8.60
[1.8.59]: https://github.com/spagu/ssg/compare/v1.8.58...v1.8.59
[1.8.58]: https://github.com/spagu/ssg/compare/v1.8.57...v1.8.58
[1.8.57]: https://github.com/spagu/ssg/compare/v1.8.56...v1.8.57
[1.8.56]: https://github.com/spagu/ssg/compare/v1.8.55...v1.8.56
[1.8.55]: https://github.com/spagu/ssg/compare/v1.8.54...v1.8.55
[1.8.54]: https://github.com/spagu/ssg/compare/v1.8.53...v1.8.54
[1.8.53]: https://github.com/spagu/ssg/compare/v1.8.52...v1.8.53
[1.8.52]: https://github.com/spagu/ssg/compare/v1.8.51...v1.8.52
[1.8.51]: https://github.com/spagu/ssg/compare/v1.8.50...v1.8.51
[1.8.50]: https://github.com/spagu/ssg/compare/v1.8.49...v1.8.50
[1.8.49]: https://github.com/spagu/ssg/compare/v1.8.48...v1.8.49
[1.8.48]: https://github.com/spagu/ssg/compare/v1.8.47...v1.8.48
[1.8.47]: https://github.com/spagu/ssg/compare/v1.8.46...v1.8.47
[1.8.46]: https://github.com/spagu/ssg/compare/v1.8.45...v1.8.46
[1.8.45]: https://github.com/spagu/ssg/compare/v1.8.44...v1.8.45
[1.8.44]: https://github.com/spagu/ssg/compare/v1.8.43...v1.8.44
[1.8.43]: https://github.com/spagu/ssg/compare/v1.8.42...v1.8.43
[1.8.42]: https://github.com/spagu/ssg/compare/v1.8.41...v1.8.42
[1.8.41]: https://github.com/spagu/ssg/compare/v1.8.40...v1.8.41
[1.8.40]: https://github.com/spagu/ssg/compare/v1.8.39...v1.8.40
[1.8.39]: https://github.com/spagu/ssg/compare/v1.8.38...v1.8.39
[1.8.38]: https://github.com/spagu/ssg/compare/v1.8.37...v1.8.38
[1.8.37]: https://github.com/spagu/ssg/compare/v1.8.36...v1.8.37
[1.8.36]: https://github.com/spagu/ssg/compare/v1.8.35...v1.8.36
[1.8.35]: https://github.com/spagu/ssg/compare/v1.8.34...v1.8.35
[1.8.34]: https://github.com/spagu/ssg/compare/v1.8.33...v1.8.34
[1.8.33]: https://github.com/spagu/ssg/compare/v1.8.32...v1.8.33
[1.8.32]: https://github.com/spagu/ssg/compare/v1.8.31...v1.8.32
[1.8.31]: https://github.com/spagu/ssg/compare/v1.8.30...v1.8.31
[1.8.30]: https://github.com/spagu/ssg/compare/v1.8.29...v1.8.30
[1.8.29]: https://github.com/spagu/ssg/compare/v1.8.28...v1.8.29
[1.8.28]: https://github.com/spagu/ssg/compare/v1.8.27...v1.8.28
[1.8.27]: https://github.com/spagu/ssg/compare/v1.8.26...v1.8.27
[1.8.26]: https://github.com/spagu/ssg/compare/v1.8.25...v1.8.26
[1.8.25]: https://github.com/spagu/ssg/compare/v1.8.24...v1.8.25
[1.8.24]: https://github.com/spagu/ssg/compare/v1.8.23...v1.8.24
[1.8.23]: https://github.com/spagu/ssg/compare/v1.8.22...v1.8.23
[1.8.22]: https://github.com/spagu/ssg/compare/v1.8.21...v1.8.22
[1.8.21]: https://github.com/spagu/ssg/compare/v1.8.20...v1.8.21
[1.8.20]: https://github.com/spagu/ssg/compare/v1.8.19...v1.8.20
[1.8.19]: https://github.com/spagu/ssg/compare/v1.8.18...v1.8.19
[1.8.18]: https://github.com/spagu/ssg/compare/v1.8.17...v1.8.18
[1.8.17]: https://github.com/spagu/ssg/compare/v1.8.16...v1.8.17
[1.8.16]: https://github.com/spagu/ssg/compare/v1.8.15...v1.8.16
[1.8.15]: https://github.com/spagu/ssg/compare/v1.8.14...v1.8.15
[1.8.14]: https://github.com/spagu/ssg/compare/v1.8.13...v1.8.14
[1.8.13]: https://github.com/spagu/ssg/compare/v1.8.12...v1.8.13
[1.8.12]: https://github.com/spagu/ssg/compare/v1.8.11...v1.8.12
[1.8.11]: https://github.com/spagu/ssg/compare/v1.8.10...v1.8.11
[1.8.10]: https://github.com/spagu/ssg/compare/v1.8.9...v1.8.10
[1.8.9]: https://github.com/spagu/ssg/compare/v1.8.8...v1.8.9
[1.8.8]: https://github.com/spagu/ssg/compare/v1.8.7...v1.8.8
[1.8.7]: https://github.com/spagu/ssg/compare/v1.8.5...v1.8.7
[1.8.5]: https://github.com/spagu/ssg/compare/v1.8.4...v1.8.5
[1.8.4]: https://github.com/spagu/ssg/compare/v1.8.3...v1.8.4
[1.8.3]: https://github.com/spagu/ssg/compare/v1.8.2...v1.8.3
[1.8.2]: https://github.com/spagu/ssg/compare/v1.8.1...v1.8.2
[1.8.1]: https://github.com/spagu/ssg/compare/v1.8.0...v1.8.1
[1.8.0]: https://github.com/spagu/ssg/compare/v1.7.15...v1.8.0
[1.7.15]: https://github.com/spagu/ssg/compare/v1.7.14...v1.7.15
[1.7.14]: https://github.com/spagu/ssg/compare/v1.7.13...v1.7.14
[1.7.13]: https://github.com/spagu/ssg/compare/v1.7.12...v1.7.13
[1.7.12]: https://github.com/spagu/ssg/compare/v1.7.11...v1.7.12
[1.7.11]: https://github.com/spagu/ssg/compare/v1.7.10...v1.7.11
[1.7.10]: https://github.com/spagu/ssg/compare/v1.7.9...v1.7.10
[1.7.9]: https://github.com/spagu/ssg/compare/v1.7.8...v1.7.9
[1.7.8]: https://github.com/spagu/ssg/compare/v1.7.7...v1.7.8
[1.7.7]: https://github.com/spagu/ssg/compare/v1.7.6...v1.7.7
[1.7.6]: https://github.com/spagu/ssg/compare/v1.7.4...v1.7.6
[1.7.4]: https://github.com/spagu/ssg/compare/v1.7.3...v1.7.4
[1.7.3]: https://github.com/spagu/ssg/compare/v1.7.2...v1.7.3
[1.7.2]: https://github.com/spagu/ssg/compare/v1.7.1...v1.7.2
[1.7.1]: https://github.com/spagu/ssg/compare/v1.7.0...v1.7.1
[1.7.0]: https://github.com/spagu/ssg/compare/v1.6.2...v1.7.0
[1.6.2]: https://github.com/spagu/ssg/compare/v1.6.1...v1.6.2
[1.6.1]: https://github.com/spagu/ssg/compare/v1.6.0...v1.6.1
[1.6.0]: https://github.com/spagu/ssg/compare/v1.5.4...v1.6.0
[1.5.4]: https://github.com/spagu/ssg/compare/v1.5.1...v1.5.4
[1.5.1]: https://github.com/spagu/ssg/compare/v1.5.0...v1.5.1
[1.5.0]: https://github.com/spagu/ssg/compare/v1.4.9...v1.5.0
[1.4.9]: https://github.com/spagu/ssg/compare/v1.4.8...v1.4.9
[1.4.8]: https://github.com/spagu/ssg/compare/v1.4.5...v1.4.8
[1.4.5]: https://github.com/spagu/ssg/compare/v1.4.4...v1.4.5
[1.4.4]: https://github.com/spagu/ssg/compare/v1.4.3...v1.4.4
[1.4.3]: https://github.com/spagu/ssg/compare/v1.4.2...v1.4.3
[1.4.2]: https://github.com/spagu/ssg/compare/v1.4.1...v1.4.2
[1.4.1]: https://github.com/spagu/ssg/compare/v1.4.0...v1.4.1
[1.4.0]: https://github.com/spagu/ssg/compare/v1.3.4...v1.4.0
[1.3.4]: https://github.com/spagu/ssg/compare/v1.3.3...v1.3.4
[1.3.3]: https://github.com/spagu/ssg/compare/v1.3.2...v1.3.3
[1.3.2]: https://github.com/spagu/ssg/compare/v1.3.1...v1.3.2
[1.3.1]: https://github.com/spagu/ssg/compare/v1.2.0...v1.3.1
[1.2.0]: https://github.com/spagu/ssg/releases/tag/v1.2.0
