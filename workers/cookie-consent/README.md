# cookie-consent worker

A GDPR / ePrivacy / UK-PECR cookie consent banner for an SSG site. Scaffold it
with `ssg new worker cookie-consent`.

It is compliant, not decorative:

- **Prior consent.** A non-essential `<script>` does not run until its category
  is granted (see *Gating scripts* below). Nothing analytics/marketing fires
  before a choice.
- **Reject as easy as accept.** *Reject all* sits beside *Accept all*, same
  size; non-essential toggles start off; Escape saves only the necessary ones.
- **Geo-aware.** Shown in the EEA and the UK by default; override the set or
  force it on everywhere.
- **Withdrawable, versioned, expiring.** Any `data-cookie-settings` element
  reopens the dialog; consent is re-asked after `expiryDays` or a policy
  `version` bump.
- **Keyboard-safe modal.** Per the ARIA APG modal dialog pattern, Tab and
  Shift+Tab cycle inside the dialog instead of escaping to the page behind, and
  closing it (a choice, or Escape) returns focus to the element that opened it —
  a `data-cookie-settings` link, say. Opening it moves focus to its first
  button without scrolling the page.
- **Localised.** English, Polish, German, French and Hindi built in, picked
  from `<html lang>` (falling back to `defaultLang`); `i18n.<lang>` in the
  config overrides single strings or adds a language.
- **Consent Mode v2.** Emits `gtag('consent','update', …)`, a `dataLayer`
  event, and a `ssg:consent` DOM event so tag managers react.
- **Auditable.** An optional endpoint records a proof-of-consent entry (the IP
  is stored only as a salted hash), because the GDPR requires you to be able to
  *demonstrate* consent.

## Files

```
workers/cookie-consent/
├── functions/api/consent/geo.ts   GET  — is the banner required for this visitor?
├── functions/api/consent/log.ts   POST — optional proof-of-consent audit record
├── functions/api/consent/stats.ts POST — optional anonymous banner counts
├── public/cookie-consent.js       the banner (served from your site root)
├── public/cookie-consent.css      its styles
├── wrangler.snippet.toml          optional CONSENT_LOG KV, CONSENT_STATS dataset + [vars] stub for `ssg new wrangler`
└── cookie-policy.md               a starter policy page — edit to list your services
```

`public/` is copied to the site root at build time, so the assets are served at
`/cookie-consent.js` and `/cookie-consent.css`.

## 1. Wire it into `.ssg.yaml`

```yaml
workers:
  - name: cookie-consent
    dir: workers/cookie-consent
    routes_include: [/api/consent/*]
```

Only `/api/consent/*` reaches the Function; every page stays static.

### The banner alone, without Functions (`mode: assets`)

With `geoMode: always` and no `logEndpoint` the banner calls no endpoint, so
the site needs only `public/cookie-consent.js` and `public/cookie-consent.css`.
Since ssg 1.9.21 say so with `mode: assets`:

```yaml
workers:
  - name: cookie-consent
    dir: workers/cookie-consent
    mode: assets
```

The build copies `public/` to the site root and writes no `functions/` and no
`_routes.json`, so the output stays static and `--deploy=cloudflare` keeps the
Direct Upload path. A copy of this directory with `functions/` deleted and no
`mode` is treated the same way. Switching to `geoMode: edge` or setting
`logEndpoint` needs the Functions again: drop `mode: assets`.

## 2. Put the banner on every page

Add this to your theme's `<head>` (once). The JSON is the client config — edit
it, it is not secret:

```html
<link rel="stylesheet" href="/cookie-consent.css">
<script id="ssg-consent-config" type="application/json">
{
  "version": "1",
  "policyUrl": "/cookie-policy/",
  "position": "bottom",
  "geoMode": "edge",
  "expiryDays": 180,
  "logEndpoint": "/api/consent/log",
  "statsEndpoint": "/api/consent/stats",
  "categories": [
    { "id": "necessary", "required": true },
    { "id": "analytics" },
    { "id": "marketing" }
  ]
}
</script>
<script src="/cookie-consent.js" defer></script>
```

`geoMode`: `edge` calls `/api/consent/geo` (needs the worker); `always` shows it
everywhere with no Function at all. Drop `logEndpoint` to skip the audit record
and `statsEndpoint` to skip the banner counts (both default to `""`, off).
When the edge cannot resolve the visitor's country (an empty value, `XX`
unknown or `T1` Tor), `/api/consent/geo` answers `required: true` and the
banner is shown, even with `CONSENT_COUNTRIES` set; `CONSENT_ALWAYS` still
wins over everything.
`position`: `bottom` (default), `top` or `center`.

`outsideRegion` (default `"deny"`) decides what happens with `geoMode: "edge"`
when `/api/consent/geo` answers `required: false` and the visitor has no stored
choice:

| Value | Behaviour |
|-------|-----------|
| `"deny"` | No banner, nothing is activated, no Consent Mode update is sent. Scripts gated with `type="text/plain" data-consent-category` stay inactive. |
| `"grant"` | No banner. Every category counts as granted for this page view: the Consent Mode update, the `ssg_consent_update` dataLayer event and the `ssg:consent` DOM event are sent first, then the gated scripts are activated. `ssgConsent.granted(cat)` returns `true`. |

Any other value behaves as `"deny"`. `grant` stores no consent cookie and calls
no `logEndpoint`, because the visitor made no choice; it is evaluated again on
every page load through the geo call. A visitor can still open the dialog
through a `data-cookie-settings` element: the explicit choice is then stored and
wins from then on. If the geo call fails, the banner is shown as before. With
`geoMode: "always"` the key has no effect. Whether implied consent outside the
listed countries fits a given site is for the site owner to decide; the code
only does what is described here.

### Consent model per category

Every non-required category is opt-in by default. Two optional keys on a
category change that:

| Key | Values | Meaning |
|-----|--------|---------|
| `mode` | `"opt-in"` (default), `"opt-out"` | Any other value is `"opt-in"`. A `required` category ignores it. |
| `jurisdictions` | list of ISO 3166-1 alpha-2 codes, case-insensitive | The countries where the category's `mode` applies. Outside them the category is `"opt-in"`. |

`jurisdictions` omitted, or an empty list, means everywhere. Any other value
that is not a list (a string, `null`, a number, an object) means nowhere: the
category stays opt-in. Entries that are not a two-letter code match nothing.

An opt-out category that applies to the visitor behaves like this:

| Stored choice | Applies here | Banner required | Result |
|---------------|--------------|-----------------|--------|
| valid | any | any | The stored choice wins; if the category was rejected it stays off. No geo call. |
| none | no | any | Opt-in, as for any other category. |
| none | yes | yes | Granted for this page view without a choice: the Consent Mode update, `ssg_consent_update` and `ssg:consent` go out first, then the gated scripts are activated. Nothing is stored or logged. The banner is shown and the category's toggle starts on. |
| none | yes | no (`geoMode: "edge"`, `outsideRegion: "deny"`) | Granted as above, no banner. |
| none | any | no, `outsideRegion: "grant"` | Every category is granted, as described above. |

The grant uses the same in-memory state as `outsideRegion: "grant"`, so
`ssgConsent.granted(cat)` returns `true` for it, `gpc: "honor"` still removes
`gpcCategories`, and with `reloadOnRevoke` rejecting it counts as a withdrawal.
"Reject all" and Escape turn it off and that explicit choice is stored; "Save
choices" stores what the toggles say; "Accept all" grants everything.

The visitor's country comes from `/api/consent/geo` (`{country, required}`),
which is called only with `geoMode: "edge"` and only when no valid choice is
stored. No second request is made. A category with `jurisdictions` is treated
as opt-in when there is no country: `geoMode: "always"`, a failed geo call, or a
country that is empty, `XX` or `T1`. An opt-out category without
`jurisdictions` needs no country and applies everywhere, also with
`geoMode: "always"`.

```json
{
  "geoMode": "edge",
  "categories": [
    { "id": "necessary", "required": true },
    { "id": "analytics" },
    { "id": "statistics", "mode": "opt-out", "jurisdictions": ["GB"] }
  ]
}
```

Here `analytics` is opt-in everywhere; `statistics` is granted by default for
visitors in the United Kingdom until they reject it, and opt-in elsewhere.
Which model a category may use in which country is for the site owner to
determine; the code only does what is described here.

### Or drive it from the config: `variables.cookie_consent`

Literal HTML ties the config to the theme. `ssgtheme` instead reads a config
variable and serialises it, so the settings live in `.ssg.yaml`, the theme stays
generic, and nothing is lost on a theme update:

```yaml
variables:
  cookie_consent:
    version: "1"
    policyUrl: /cookie-policy/
    position: bottom
    geoMode: edge
    expiryDays: 180
    logEndpoint: /api/consent/log
    statsEndpoint: /api/consent/stats
    categories:
      - { id: necessary, required: true }
      - { id: analytics }
      - { id: marketing }
```

```gotemplate
{{ with .Ctx.Vars.cookie_consent }}
<link rel="stylesheet" href="/cookie-consent.css">
<script id="ssg-consent-config" type="application/json">{{ . | toJSON }}</script>
<script src="/cookie-consent.js" defer></script>
{{ end }}
```

The variable is the supported integration point: the whole block disappears when
it is unset, so a theme carrying it works on sites with no banner at all. The
keys are exactly those of the JSON above — `toJSON` passes them through.

## 3. Gating scripts (the compliant part)

> A tag manager's `<noscript>` iframe cannot honour a prior choice at all — it
> fires whenever scripting is off, before any banner can run. A theme that gates
> the loader should omit the iframe rather than ship it live; `ssgtheme` does.

Non-essential tags must not run until consent. Mark them `type="text/plain"`
with the category; the banner activates them once granted:

```html
<script type="text/plain" data-consent-category="analytics"
        src="https://…/analytics.js"></script>
```

For Google, keep Consent Mode's default-deny in a real `<script>` and let the
banner send the update:

```html
<script>
  window.dataLayer = window.dataLayer || [];
  function gtag(){ dataLayer.push(arguments); }
  gtag('consent', 'default', { analytics_storage: 'denied', ad_storage: 'denied' });
</script>
```

On a choice, and on every page load with a stored choice, the banner first
sends the Consent Mode update, the `ssg_consent_update` dataLayer event and
the `ssg:consent` DOM event, and only then activates the gated scripts. A gated
script that calls `gtag('config', 'G-…')` therefore runs with the granted
state, and its first page_view counts in standard reports. Before ssg 1.9.21
the order was the reverse (#489). A gated script cannot see the `ssg:consent`
event of the choice that activated it, as it runs afterwards; read
`ssgConsent.granted('analytics')` there instead.

With the ssgtheme, `variables.gtm_consent_mode: advanced` is an alternative to
gating the Tag Manager loader: the theme renders the Consent Mode v2 default
(denied, `wait_for_update: 500`) and an ungated loader, so the container
request is made before any choice and its tags follow the consent state this
banner updates. The default, `basic`, keeps the gated loader. See
`docs/CONFIGURATION.md` (`gtm_id`).

The banner's `signal()` calls `gtag('consent', 'update', ...)`. When the page
has not defined `gtag`, the client installs the standard shim
(`dataLayer.push(arguments)`), so the update is still queued in the
`dataLayer` for a tag loaded afterwards; a page-defined `gtag` is left alone.

A theme of your own gets the same Consent Mode default by calling the
built-in helper before the Google tag or Tag Manager loader:

```gotemplate
{{ consentModeDefault }}
<script async src="https://www.googletagmanager.com/gtag/js?id=G-…"></script>
```

The helper writes a `<script>` that defines `dataLayer` and `gtag` and sets the
default (`ad_storage`, `ad_user_data`, `ad_personalization`, `analytics_storage`
all `denied`) with `wait_for_update` when a banner is configured. Its options
sit in the banner config, `variables.cookie_consent.googleConsentMode`:
`waitForUpdate` (ms, default 500), `regions` (ISO 3166-2 codes: a denied
default scoped to them, then one without `region`), `defaultOutsideRegions`
(`denied` or `granted`), `urlPassthrough`, `adsDataRedaction`. Values are
validated and written as literals, never as raw text. Replace a hand-written
`gtag('consent', 'default', ...)` with the helper; it must come before any
`gtag('config')` (Google's guide: the order is vital). See
`docs/TEMPLATE_HELPERS.md`.

Two ways to load a Google tag with this banner, a fact about each rather than a
recommendation. A gated loader (`type="text/plain"
data-consent-category="analytics"`) requests nothing until the visitor
accepts, so a visitor who refuses sends no signal at all. An ungated loader
behind a `denied` default requests the tag on every visit and the tag follows
the consent state, so signals (without storage) come from every visitor. Which
fits a site is for its owner to decide.

To find tags that slipped past the gate, build with `check_consent: warn`: it
lists every script or iframe in the built HTML that loads from another origin
without `data-consent-category` (see the configuration reference).

## 4. The policy page

Copy `cookie-policy.md` into your content and edit the tables to list your
actual services. Its **Manage cookies** button reopens the dialog.

## 5. Declared cookies, policy table, GPC and record id

Everything in this section is opt-in. With none of these keys set, the banner
behaves and writes exactly as before.

### Declared cookies and cleanup on withdrawal

A category may declare what it sets:

```json
{ "id": "analytics",
  "cookies": [
    { "name": "_ga*", "provider": "Example Analytics", "purpose": "Counts visits", "duration": "2 years" },
    { "name": "stat_id", "domain": "stats.example.com", "path": "/shop" }
  ],
  "storage": ["stat:*", "statKey"] }
```

| Key | Meaning |
|---|---|
| `cookies[].name` | Cookie name. A trailing `*` is a prefix wildcard (`_ga*` matches `_ga` and `_ga_ABC123`). A bare `*` matches nothing. |
| `cookies[].provider`, `purpose`, `duration` | Free text, shown in the policy table only. |
| `cookies[].domain`, `path` | Extra scope to expire the cookie on, besides the defaults below. |
| `storage` | `localStorage` / `sessionStorage` key names, same `*` rule. |

When a choice does not grant a category (the visitor rejects, or withdraws one
granted before), the banner expires every declared cookie of each non-granted
category: for path `/` (and the entry's `path`), on the current host, on the
host with a `Domain` attribute, on each parent domain (`.example.com` for
`www.example.com`) and on the entry's `domain`. Declared storage keys are
removed from both stores; blocked storage access is ignored. It runs on a
choice and on every page load with a stored choice.

Limits, by design:

- Only declared names are touched. The banner's own `ssg_consent` cookie, and
  any name declared by a granted or `required` category, are never removed.
- Script cannot see or delete `HttpOnly` cookies, nor cookies set for another
  domain (third-party cookies). Those have to be handled by whoever sets them.
- A cookie set again by a script that is still running comes back; the banner
  removes cookies, it does not stop scripts that are already loaded.

#### `reloadOnRevoke`

Scripts that already ran cannot be stopped from outside; the only general way
is to load the page again. With `"reloadOnRevoke": true` (default `false`) an
explicit choice that removes at least one category that was in effect before
makes the banner call `location.reload()`. "In effect before" means the
previously stored choice while it is still valid (version and expiry), or the
categories granted for this page view by `outsideRegion: "grant"`. The reload
comes last: the choice is stored, the Consent Mode signal sent, the declared
cookies removed and the log request fired (it is sent with `keepalive`, so it
survives the navigation). It never happens on page load, nor when nothing was
withdrawn (a first choice with nothing granted before, or a choice that only
adds categories), so there is no reload loop. A category can set
`"reloadOnRevoke": true` itself to limit the reload to withdrawing that
category; the top-level key applies to all categories.

### The policy table: `data-cookie-table`

Put `<div data-cookie-table></div>` on any page. When at least one category
declares `cookies`, the banner fills it with one table per such category
(caption = the category label, columns name / provider / purpose / duration,
`<th scope="col">`). Values are inserted as text, never as markup. Headers are
translated like the rest of the dialog; override them with `i18n.<lang>.colName`,
`colProvider`, `colPurpose`, `colDuration`. Content placed inside the element is
replaced, so it works as the fallback shown without script. `cookie-policy.md`
shows the usage.

### Global Privacy Control: `gpc`

| Key | Default | Meaning |
|---|---|---|
| `gpc` | `"ignore"` | `"honor"` makes the banner act on `navigator.globalPrivacyControl === true`. Anything else ignores the signal. |
| `gpcCategories` | `["marketing"]` | Categories never granted while the signal is honoured. `required` categories are unaffected. |

GPC is a signal the visitor's browser sends; the code reads it and does nothing
else with it. With `"honor"` and the signal present, the listed categories are
removed from every grant: *Accept all*, the implied grant of
`outsideRegion: "grant"`, and a previously stored choice (filtered each time it
is applied; the stored cookie is not rewritten on load). In the dialog their
toggles are off and disabled with a short translated note (`gpcNote`).
`ssgConsent.granted(cat)` reflects the result and `ssgConsent.gpc` is `true`
when the signal is present and honoured.

`ssgConsent.granted(cat)` and `ssgConsent.id()` only trust a stored choice that
is still valid: after a policy `version` change or after `expiryDays` the
banner asks again, `granted()` returns `false` (unless `outsideRegion: "grant"`
implies it for this page view) and `id()` returns `null`.

### Consent record id

With `logEndpoint` set, an explicit choice gets a random id: `crypto.randomUUID()`
when the browser has it, else 32 hex characters from `crypto.getRandomValues`,
else no id (`Math.random` is never used). The id is kept in the stored consent
value (`{ v, t, c, id }`; a value without `id` stays valid), sent in the log
POST, and `ssgConsent.id()` returns it, or `null`, so a page can show the
visitor a reference (`null` once the stored choice is no longer valid). A later
explicit choice reuses the id of the stored one, valid or not (an expired or
outdated choice still identifies the same visitor record), as long as it passes
the server rule below; otherwise a new id is generated. So one visitor's changes
share one id. The server stores it only when it is a string of at most 64
characters from `[A-Za-z0-9-]`; otherwise the field is dropped and the request
is not rejected.

Each event is its own KV entry: the key is the timestamp plus a random UUID
(`<ts>-<uuid>`), not the id, so records with the same id never overwrite each
other. To list one visitor's history, list the namespace and select the entries
whose `id` field equals the reference, ordered by `ts` (keys sort by time).

Fields of one record in the `CONSENT_LOG` KV namespace:

| Field | Content |
|---|---|
| `ts` | ISO timestamp |
| `country` | edge-resolved country |
| `categories` | categories granted |
| `version` | policy version in force |
| `ipHash` | salted SHA-256 of the IP, empty without `CONSENT_IP_SALT` |
| `ua` | user-agent string |
| `id` | consent record id; present only when the client sent a valid one |

### Banner statistics

`statsEndpoint` (default `""`, off; documented value `/api/consent/stats`) makes
the banner post one small JSON event per occurrence, so you can see how often it
was shown and how visitors answered. Like `logEndpoint` it needs the Functions:
it does nothing under `mode: assets`.

The body is always exactly `{ "event": "<name>", "version": "<policy version>" }`,
sent with `fetch` (`POST`, `keepalive`); errors are swallowed and never block the
choice.

| Event | Sent when |
|---|---|
| `shown` | the dialog opens by itself on load because a choice is needed (once per page load; not when the visitor reopens it) |
| `accept_all` | an explicit choice grants every non-required category |
| `reject_all` | an explicit choice grants none of them; Escape counts here, because it saves only the necessary ones |
| `custom` | an explicit choice grants some of them |
| `reopened` | the visitor opens the dialog through a `data-cookie-settings` element |

Nothing is sent for the implied grant of `outsideRegion: "grant"` (no banner was
shown). `accept_all`, `reject_all` and `custom` classify what the visitor asked
for, before Global Privacy Control removes any category.

`POST /api/consent/stats` accepts a JSON object of at most 512 bytes (413
otherwise, before parsing), whose `event` is one of the five names (400
otherwise); `version` is kept when it is at most 32 characters of
`[A-Za-z0-9._-]`, else stored as an empty string. It answers `204` with
`cache-control: no-store`. Like `/api/consent/log` it sets no CORS headers, so a
JSON POST from another origin fails its preflight; it has no Turnstile.

**What is stored.** One Workers Analytics Engine data point per event, written
with `env.CONSENT_STATS.writeDataPoint`. Bind the dataset (see
`wrangler.snippet.toml`):

```toml
[[analytics_engine_datasets]]
binding = "CONSENT_STATS"
dataset = "consent_stats"
```

| Column | Content |
|---|---|
| `blob1` | event name |
| `blob2` | policy version (may be empty) |
| `blob3` | edge-resolved country (may be empty) |
| `double1` | always `1` |
| `index1` | event name |

No IP, no user agent, no cookie value, no consent record id, no categories list
and no visitor identifier is stored. Without the binding the endpoint answers
`204` and stores nothing. Analytics Engine is used because it takes concurrent
writes without read-modify-write, which a KV counter would lose.

**Reading the numbers.** There is no dashboard and no read endpoint; query the
dataset with the Analytics Engine SQL API (`POST` the statement to
`https://api.cloudflare.com/client/v4/accounts/<account-id>/analytics_engine/sql`
with an API token that may read Analytics Engine). Analytics Engine samples at
high volume, so sum `_sample_interval` instead of counting rows.

Totals per event for a date range:

```sql
SELECT blob1 AS event, SUM(_sample_interval) AS total
FROM consent_stats
WHERE timestamp >= toDateTime('2026-12-01 00:00:00')
  AND timestamp <  toDateTime('2027-01-01 00:00:00')
GROUP BY event
ORDER BY total DESC
```

The same per day:

```sql
SELECT toDate(timestamp) AS day, blob1 AS event, SUM(_sample_interval) AS total
FROM consent_stats
WHERE timestamp >= toDateTime('2026-12-01 00:00:00')
  AND timestamp <  toDateTime('2027-01-01 00:00:00')
GROUP BY day, event
ORDER BY day, event
```

Consent rate, `accept_all` divided by `shown`:

```sql
SELECT SUMIf(_sample_interval, blob1 = 'accept_all')
     / SUMIf(_sample_interval, blob1 = 'shown') AS consentRate
FROM consent_stats
WHERE timestamp >= toDateTime('2026-12-01 00:00:00')
  AND timestamp <  toDateTime('2027-01-01 00:00:00')
```

`shown` minus `accept_all`, `reject_all` and `custom` is the number of
banners that got no answer (no interaction). Filter or group by `blob2` for one
policy version and by `blob3` for a country.

**Limits.** Counts are sampled and approximate at high volume. Events are per
page load, not per visitor: a visitor who ignores the banner on five pages
counts five `shown`. Requests blocked by the browser or an extension are not
counted. Whether and how such counting fits your legal basis is for the site
owner to decide; the code only does what is described here.

### What this worker does not do

- It does not produce an IAB TCF string.
- It does not discover cookies automatically. A Pages Function cannot run a
  browser, and script on the page cannot see `HttpOnly` or third-party cookies;
  the lists above are what you declare. The build has a separate check,
  `check_consent`, for what a page loads.

## Config / secrets (all optional)

Set with `wrangler pages secret put <NAME>` or `[vars]` in `wrangler.toml`:

| Name | Effect |
|---|---|
| `CONSENT_COUNTRIES` | comma-separated ISO codes to require it in (replaces the EEA+UK default) |
| `CONSENT_ALWAYS` | `1` requires the banner everywhere |
| `CONSENT_TURNSTILE_SECRET` | if set, the audit endpoint verifies a Turnstile token (anti-flood); never blocks the choice. Only for a custom banner that sends `token` — see below |
| `CONSENT_IP_SALT` | salt for the stored IP hash |
| `CONSENT_RETENTION_DAYS` | audit-record TTL (default 365) |
| `CONSENT_LOG` (KV binding) | where audit records are stored; without it, nothing is written |
| `CONSENT_STATS` (Analytics Engine binding) | where banner counts are written; without it, `/api/consent/stats` stores nothing |

Without any of these the banner still works (client-side, EEA+UK, no audit
log). The audit log needs the `CONSENT_LOG` KV namespace bound to the project.

### Turnstile and the shared `TURNSTILE_SECRET`

The audit endpoint reads **only** `CONSENT_TURNSTILE_SECRET`, never the shared
`TURNSTILE_SECRET`. Every worker in one Pages project sees the same environment,
and the stock `cookie-consent.js` sends no Turnstile token (a challenge in front
of a legally required choice is the wrong trade). Before 1.8.70 the endpoint
read the shared name, so setting it for `contact-form` or `comments` silently
switched verification on here and every consent record was dropped with
`{"ok":true,"stored":false}`.

Set `CONSENT_TURNSTILE_SECRET` only when a custom banner posts a `token` along
with the categories. If it is set and a request arrives without one, the record
is not stored, the response says `"reason":"turnstile token missing"`, and the
Function logs a warning (visible in `wrangler pages deployment tail`) — the
misconfiguration shows up instead of an audit log that quietly stays empty.

## Deploy

`ssg --deploy=cloudflare` ships the functions and the static assets together;
with `mode: assets` there are no functions and it ships a static site.
`ssg new worker` prints the `worker:`/`workers:` block; `--wrangler` runs
`wrangler dev` for local testing.

## Module manifest

`module.json` describes this template as a module (see [docs/WORKER-MODULES.md](../../docs/WORKER-MODULES.md)): its name and description in five languages, and how to switch it off. It is a description only — no secrets, no configuration.

There is no admin surface to put a manifest endpoint behind, so the template ships the file only; the build reads it into the module registry when the site has the [`core`](../core/README.md) worker.
