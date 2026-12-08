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
├── public/cookie-consent.js       the banner (served from your site root)
├── public/cookie-consent.css      its styles
├── wrangler.snippet.toml          optional CONSENT_LOG KV + [vars] stub for `ssg new wrangler`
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
everywhere with no Function at all. Drop `logEndpoint` to skip the audit record.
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

To find tags that slipped past the gate, build with `check_consent: warn`: it
lists every script or iframe in the built HTML that loads from another origin
without `data-consent-category` (see the configuration reference).

## 4. The policy page

Copy `cookie-policy.md` into your content and edit the tables to list your
actual services. Its **Manage cookies** button reopens the dialog.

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
