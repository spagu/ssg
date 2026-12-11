# ssgtheme

The documentation theme shipped with SSG. It renders this repository's own
`docs/` folder (`make site`) and doubles as the reference for how a theme is
put together: shared chrome in `partials/`, tokens separated from components,
no external requests.

```text
templates/ssgtheme/
├── index.html          # homepage: hero + documentation cards + latest posts
├── page.html           # a guide
├── post.html           # a post, with tags and series navigation
├── category.html       # category/tag/author/series archives
├── partials/
│   └── chrome.html     # sc-head, sc-header, sc-footer — the shared markup
├── css/
│   ├── tokens.css      # design tokens only (colour, type, space, motion)
│   └── style.css       # layout and components; imports tokens.css
└── js/
    └── main.js         # progressive enhancement: menu, colour scheme
```

## Design system

The visual language is the [Tradik design system](https://designstyles.tradik.com/).
`tokens.css` mirrors that system's published stylesheet 1:1 — token names and
values included — so a lookup there is valid here: the ink and accent ramps,
signal and surface colours, the `--color-bg-*` / `--color-fg-*` /
`--color-border-*` semantic sets, the three typefaces, the fluid type scale,
the 4 px spacing grid, radius, elevation, motion and breakpoints.

Two additions are marked in the file as theme-local: the dark scheme (upstream
ships light only) and `--color-hero-wash`.

The components follow the same system: hairline `--color-border-subtle`
borders, `--color-bg-subtle` surfaces, whole-card links that lift 2 px on
hover without a shadow, navigation that marks the current page with an accent
underline rather than a filled pill, and an **inverse** code block.

### Colour

| Role | Light | Dark | Contrast |
|---|---|---|---|
| `--color-fg-primary` | `#0F172A` | `#F8FAFC` | 17.9:1 / 16.9:1 — AAA |
| `--color-fg-secondary` | `#334155` | `#E2E8F0` | 10.4:1 / 13.4:1 — AAA |
| `--color-fg-muted` | `#5D6B80` | `#94A3B8` | 5.4:1 / 6.9:1 on the page, 4.9:1 / 5.7:1 on sunken panels — AA |
| `--color-fg-accent` | `#0050A6` | `#99BFEB` | 7.8:1 / 9.1:1 — AA body |
| `--color-fg-danger` | `#B42318` | `#FDA29B` | 6.6:1 / 8.4:1 — AA body |

Dark mode is not a second palette: surfaces walk down the same ink ramp and
links move up the same accent ramp, because `accent-500` on a dark surface fails
contrast. Both are declared twice on purpose — once under
`@media (prefers-color-scheme: dark)` for the OS preference, once under
`:root[data-theme="dark"]` for the header toggle, so an explicit choice wins in
both directions.

### Typography

`Geist` for UI and body, `Instrument Serif` for display, `Geist Mono` for code —
the system's own faces, loaded from Google Fonts by two tags in
`partials/chrome.html`. Delete those two tags to make the theme issue **zero**
external requests: every family has a full system fallback stack
(`system-ui`, `Georgia`, `ui-monospace`), so the layout is unchanged and only
the faces differ.

Sizes are the system's nine fluid `clamp()` steps; nothing in `style.css`
hard-codes a font size.

### Spacing, radius, motion

Every length comes from a token (`--space-*`, `--radius-*`). Motion is capped at
200 ms and disabled entirely under `prefers-reduced-motion: reduce`.

Images, video and embeds inside an article body (`.prose`) have rounded
corners from `--radius-media` (default `--radius-lg`, 12 px); set it to `0` for
square media. Status badges are left as they are.

## Accessibility (WCAG 2.2)

- All body text meets AAA, all other text and UI meets AA, in both schemes.
- Interactive targets are at least 40 px tall (2.5 rem) — target size AA needs
  24 px, so there is margin to spare.
- Visible focus ring on every focusable element (`:focus-visible`, 3 px), a
  skip link, and `aria-current="page"` on the active navigation entry.
- The mobile menu and colour-scheme toggle carry `aria-expanded` /
  `aria-pressed`; Escape closes the menu and returns focus to its button.
- Nothing depends on JavaScript to be readable or navigable.
- Over a hero photograph the copy keeps its ratios by construction: the scrim
  is a horizontal gradient, heaviest under the text column. Measured on the
  built page, the heading reads 16.3:1 and the lead paragraph 8.7:1 (5.8:1 over
  the brightest patch of the photo) — AA throughout, AAA for the heading.

## Analytics

`partials/chrome.html` contains a Google Tag Manager snippet with the
placeholder container `GTM-XXXXXXX`. It is inert until replaced: the loader
returns early while the ID still contains `XXXXXXX`, so no request is made and
no consent banner is required until you opt in.

`variables.gtm_id` renders the loader for a real container. Next to
`variables.cookie_consent`, `variables.gtm_consent_mode` picks the behaviour:
`basic` (default, and the reading of any other value) ships the loader as
`type="text/plain" data-consent-category="analytics"`, so it starts after the
visitor accepts. `advanced` renders a script that sets the Consent Mode v2
default (all four signals `denied`, `wait_for_update: 500`) and then the
ungated loader: the container is requested before any choice and its tags
follow the consent state, which the banner updates. When `variables.gtag` is
set it already provides the default and it is not repeated. There is never a
`<noscript>` iframe. Whether `advanced` fits a site is for its owner to decide.

### Consent Mode defaults

The `gtag` and `gtm_id` (`advanced`) paths call the built-in
`{{ consentModeDefault }}` helper, which writes the Consent Mode v2 default as
its own inline script, before `gtag('js')`, any `gtag('config')` and the Tag
Manager loader, as Google's gtag.js guide requires. It defines `dataLayer` and
`gtag`, then the default (all four signals `denied`), then optional
`gtag('set', ...)` calls. Settings live in
`variables.cookie_consent.googleConsentMode`:

```yaml
variables:
  cookie_consent:
    mode: opt-in
    googleConsentMode:
      waitForUpdate: 500            # ms, 0..10000; default 500 with a banner
      regions: [ES, US-AK]          # ISO 3166-1/2; denied default scoped to them
      defaultOutsideRegions: denied # or granted: the default after the regional one
      urlPassthrough: true
      adsDataRedaction: true
```

Without a banner there is no `wait_for_update` (nothing will send an update).
The older top-level variables `consent_wait_for_update`, `consent_regions`,
`consent_default_elsewhere`, `url_passthrough` and `ads_data_redaction` are
aliases, read only for a key the object leaves out. Rendered for the example:

```js
gtag('consent', 'default', { ad_storage: 'denied', ad_user_data: 'denied',
  ad_personalization: 'denied', analytics_storage: 'denied',
  wait_for_update: 500, region: ["ES","US-AK"] });
gtag('consent', 'default', { ad_storage: 'denied', ad_user_data: 'denied',
  ad_personalization: 'denied', analytics_storage: 'denied',
  wait_for_update: 500 });
gtag('set', 'url_passthrough', true);
gtag('set', 'ads_data_redaction', true);
```

Region codes are validated against the ISO shape and written as JSON; other
values are dropped with a build warning. With no setting the output is the
unchanged default, now placed first, plus `wait_for_update: 500` on the `gtag`
path when a banner is configured.

## Template contract

`sc-head` takes a dict, everything else takes the page context:

```gotemplate
{{ template "sc-head" (dict
    "Title" (printf "%s — %s" .Page.Title .Domain)
    "Desc" .Page.Excerpt
    "Canonical" (printf "/%s/" .Page.Slug)
    "OgType" "article"
    "Ctx" .) }}
{{ template "sc-header" . }}
{{ template "sc-footer" . }}
```

`Canonical` is a site-relative path, which `sc-head` prefixes with the domain.
An archive passes `"CanonicalURL" .CanonicalURL` instead — the absolute URL the
generator wrote the archive to, which is the only value that stays right for a
category served away from `/category/` by its own `link:` or nested under a
parent. Pass one or the other; `CanonicalURL` wins when both are present.

Two partials render one entry of a list and leave the `<li>` to the caller:
`sc-docs-nav-link` (a guide in the docs sidebar; it takes
`(dict "P" page "Current" slug "Labels" map)`) and `sc-doc-card` (a guide as a
card on the home page; it takes the page). Each renders only its `<a>`, so a
call goes inside the list item of its own list:

```gotemplate
<ul class="cards">
    {{ range .Site.Pages }}
<li>{{ template "sc-doc-card" . }}</li>
{{ end }}
</ul>
```

Before 1.9.13 both partials emitted the `<li>` themselves; a customised copy
of the theme that calls them must now add it. The `<li>` starts the line, as
the partials used to print it, so with `pretty_html` the page is byte for byte
the same; without it, only lines that held nothing but whitespace are gone.
Keeping every `<li>` inside its
`<ul>` in the source also lets an HTML checker that reads the template as
plain HTML see the list structure.

Files in `partials/` are parsed into the same template set as the theme root,
so these define names are callable from any role template. See
[docs/TEMPLATES.md](../../docs/TEMPLATES.md#template-loading-and-sharing).

## Post layout

`post.html` lays the article out beside a **related-posts** column on screens
wide enough for both. Prose stays capped at its measure — roughly 70 characters
— so the space to its right is filled with a second thing rather than by
widening the text.

The column comes from the built-in `related` helper, which ranks posts by shared
tags and keywords in memory and needs no configuration or network:

```gotemplate
{{ with related .Post 6 }}…{{ end }}
```

A post with nothing related renders no aside at all, and the grid pins the
article and the comments section to the first column so the layout does not
shift when that happens. Below 1100px the aside stacks under the article, which
is also its source order.

## Site configuration the theme reads

| Variable | Effect |
|---|---|
| `variables.logo` | Brand mark beside the site name, resized at build time (header 36 px, footer 48 px tall). **Must carry its own alpha** — a logo saved on a white plate shows as a white box in dark mode. Rendered as PNG so a site without `cwebp` still builds. |
| `variables.hero_image` | Optional homepage hero photograph, resized to 1920/900 WebP and laid under a scrim that keeps the copy at AA/AAA contrast. Unset ⇒ a plain hero. |
| `variables.nav` | Header navigation: a list of `{label, url}`. Fixed and hand-picked — the footer carries the full guide directory, so the bar stays one line however many guides exist. |
| `variables.github_repo` | `owner/name`; enables the header star count, fetched client-side and hidden when GitHub does not answer or the repository has no stars |
| `variables.version` | Shown as `SSG vX.Y.Z` beside the navigation, linking to that release |
| `variables.repository_url` | Footer and hero links; defaults to the SSG repository |
| `variables.docs_nav_order` | Guide slugs in reading order for the sidebar's single "Guides" list; guides not listed follow, by title |
| `variables.docs_nav_groups` | Optional. A list of `{title, pages: [slug, …]}`: a guide's sidebar shows only the group it belongs to, with an "Other sections" line linking to each other group's first page (the phone bar names the group), and the home page gives each group its own section (with `id`, `eyebrow`, `lead`, and `url` + `more` for a link to the group's overview). A guide no group names joins the first group. When set, it replaces `docs_nav_order`; without it the sidebar and home page render as before. A group may add `headings` (slug → text): the sidebar starts a short list under that small heading before the named guide, so a long group reads as a few lists; the home page and footer still read the flat `pages`. The footer lists each group's first five guides with an "All …" link, the three newest posts, and project links |
| `variables.docs_nav_labels` | Optional. A map of slug → short name used in the docs sidebar only, for guides whose full title is too long for it (`workers-secrets: Secrets and variables`). The page keeps its full title as its heading, in search results and on the home page cards |

**The sidebar on narrow screens.** Below 1000 px, where the guide list would
sit above the article, it folds behind a sticky "Documentation / *current
page*" bar under the header. The bar is a real button (`aria-expanded`,
`aria-controls`); it opens the list as a scrollable overlay with focus on the
current guide and the rest of the page `inert`; Escape, a tap outside or
picking a guide closes it and focus returns to the bar. A class set by the
existing inline `<head>` script (`sc-js`) folds it before first paint, so the
open list never flashes; without JavaScript, or if `js/main.js` fails to load,
the list stays open as before. Wide screens are unchanged.

```yaml
variables:
  logo: logo.png          # assets/logo.png — transparent PNG
  hero_image: river.jpg   # assets/river.jpg
  github_repo: spagu/ssg
  version: "1.9.26"
  nav:
    - label: Docs
      url: /#documentation
    - label: GitHub
      url: https://github.com/spagu/ssg
  docs_nav_groups:
    - title: Core guides
      id: documentation          # the section id on the home page
      pages: [install, content, configuration]
    - title: Workers & modules
      url: /workers/
      more: Every worker and service
      pages: [workers, workers-configuration, smtp-server, smtp-server-dns]
      headings:                  # small headings inside the sidebar list
        workers: Basics
        smtp-server: SMTP server
  docs_nav_labels:               # shorter names, sidebar only
    workers-configuration: Configuration
    smtp-server-dns: DNS
```

## Using it

```bash
ssg my-content ssgtheme example.com          # any content source
make site                                    # this repository's docs/
make site-watch                              # rebuild + serve on change
```
