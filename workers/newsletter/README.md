# newsletter worker

A newsletter or waitlist sign-up for an SSG site: addresses in Cloudflare D1,
Turnstile on the form, consent recorded with its wording, one-click unsubscribe
(RFC 8058), optional double opt-in. Scaffold it with `ssg new worker newsletter`.

It collects the list; sending the newsletter is the job of its companion,
[`newsletter-ui`](../newsletter-ui/README.md) — a standalone Worker on the same
D1 database with a panel, campaigns, a send engine and bounce handling
(`ssg new worker newsletter-ui`). Without it, export the confirmed
subscribers as CSV and mail them with whatever you already use — each row
carries the unsubscribe URL that mailer needs.

Deliberate choices:

- **No enumeration.** Every accepted sign-up gets the same answer — new address,
  pending, confirmed or previously unsubscribed — so the form cannot be used to
  find out who is on the list.
- **Consent with its words.** The consent box is required, and the record keeps
  the exact text the visitor agreed to and when (GDPR Art. 7(1): you must be
  able to *demonstrate* consent, not just claim it).
- **Unsubscribing never needs a page view — and never happens by accident.**
  Mailbox providers POST the one-click request; a reader following the link gets
  a page with one button. A plain GET changes nothing, because mail scanners
  fetch every link in a message.
- **No email in any URL.** Confirm and unsubscribe links carry a random 43-
  character token stored per subscriber.
- **IP and User-Agent only as salted hashes**, and only when a salt is set.
- **Works without JavaScript.** The form is a plain HTML form; `newsletter.js`
  only enhances it.

## Files

```
workers/newsletter/
├── schema.sql                                 the D1 table + indexes
├── wrangler.snippet.toml                      D1 binding + [vars] stub for `ssg new wrangler`
├── functions/api/newsletter/index.ts          POST sign-up
├── functions/api/newsletter/confirm.ts        GET page + POST confirm (double opt-in)
├── functions/api/newsletter/unsubscribe.ts    GET page + POST unsubscribe (RFC 8058)
├── functions/api/newsletter/admin.ts          GET counts / CSV, POST purge
├── functions/api/newsletter/preview.ts        GET the sign-up path for newsletter-ui (#494)
├── functions/api/newsletter/_*.ts             shared modules (not routes)
├── functions/api/newsletter/_purge.ts         the retention purge, one period per status
├── functions/api/newsletter/_transport.ts     mail: Resend → MailChannels → SMTP, one interface
├── functions/api/newsletter/_smtp*.ts         the SMTP client (cloudflare:sockets)
├── functions/api/newsletter/_mime.ts          message checks + MIME rendering
├── functions/api/newsletter/_mail.ts          sends the confirmation and the welcome mail
├── functions/api/newsletter/_mail-render.ts   builds both mails from built-in and site texts
├── functions/api/newsletter/_mail-templates*.ts  reads and checks NEWSLETTER_MAIL_TEMPLATES
├── functions/api/newsletter/_page-brand.ts    the file's "page" section: colours, font, header of the pages
├── functions/api/newsletter/_signup-pages.ts  the five pages of the sign-up path (endpoints and preview)
├── functions/api/newsletter/_signup-preview.ts  the whole path for one language, with the logged lines
├── functions/api/newsletter/_signup-checks.ts the checklist over the texts file (confirm_ask, buttons)
├── functions/api/newsletter/_layout.ts        the campaign frame: copy of newsletter-ui's render-layout.ts
├── functions/api/newsletter/_escape.ts        HTML escaping (escapeHtml as in newsletter-ui)
├── functions/api/newsletter/_session-verifier.ts  `auth` sessions: byte-identical copy of workers/auth/portable/
├── public/newsletter-form.html                the form snippet (also a demo page)
├── public/newsletter.js                       optional progressive enhancement
└── test/                                      Node tests (not deployed; see *Tests*)
```

`public/` is served from the site root: `/newsletter.js`, and the demo at
`/newsletter-form.html` (marked `noindex`).

## 1. Create the database

```sh
npx wrangler d1 create ssg-newsletter
# paste the id into workers/newsletter/wrangler.snippet.toml (uncomment the block)
```

The worker **creates its table on first use**, so the binding — D1 bound as
`NEWSLETTER_DB` — is the only step.
To apply the schema by hand instead:
`npx wrangler d1 execute ssg-newsletter --file=workers/newsletter/schema.sql --remote`.
`ssg new wrangler` folds the binding stub into your `wrangler.toml`.

**Migrations.** `schema.sql` is version 1 and every statement is
`IF NOT EXISTS`, so re-applying it is safe. A later version that adds a column
does it with a guarded `ALTER TABLE` in `_schema.ts` (as the comments worker
did for `parent_id`) and lists it in the file's header. If you run
`wrangler d1 migrations`, copy `schema.sql` to `migrations/0001_newsletter.sql`.

## 2. Wire it into `.ssg.yaml`

```yaml
workers:
  - name: newsletter
    dir: workers/newsletter
    routes_include: [/api/newsletter, /api/newsletter/*]
```

## 3. Put the form on a page

Copy the marked block from `public/newsletter-form.html` into your theme. Fill
in `language`, `source_page` and `tags` per page, and your public Turnstile site
key. Keep the hidden `consent_text` identical to the visible consent label — it
is what gets stored (with JavaScript on, `newsletter.js` reads the label itself).

Without JavaScript the browser posts the form and gets a `303` to the thank-you
URL. With `newsletter.js`, the form posts JSON and the result appears in its
`aria-live` status region, in the page's language (`<html lang>`): English,
Polish, Hindi, German and French ship built in. Override strings or add a
language like the other SSG widgets:

```html
<script id="ssg-newsletter-config" type="application/json">
  { "defaultLang": "en", "i18n": { "en": { "ok": "Welcome aboard!" } } }
</script>
```

### The `ssg:newsletter` event

With `newsletter.js`, every sign-up outcome is also announced as a bubbling
`CustomEvent` named `ssg:newsletter`, dispatched on the form **before**
`form.reset()` (so the email is still readable). Use it to show your own thank-you
panel or to push to analytics instead of watching the form reset.

| Outcome | `event.detail` |
|---|---|
| Success | `{ ok: true, confirm: <bool>, email: "<trimmed address>" }` (`confirm` is true when double opt-in mail was sent) |
| Rejected (non-2xx, or `ok: false` in the body) | `{ ok: false, status: <HTTP status>, error: "<code>" }`, e.g. `invalid_email`, `consent_required`, `captcha_failed`; `"error"` when the body has no code |
| Network error | `{ ok: false, status: 0, error: "network" }` |

```js
document.addEventListener("ssg:newsletter", function (e) {
  var d = e.detail;
  if (d.ok) {
    document.querySelector("#thanks").hidden = false;
    (window.dataLayer = window.dataLayer || []).push({ event: "newsletter_signup", confirm: d.confirm });
  }
});
```

Where `CustomEvent` is missing the event is skipped; the form works as before.

Turnstile's own `api.js` must load either way — the token comes from it.

## The API

| Endpoint | Does |
|---|---|
| `POST /api/newsletter` | sign up. JSON, or `application/x-www-form-urlencoded` / multipart from a form |
| `GET /api/newsletter/confirm?token=` | localised page with a *Confirm* button (double opt-in) |
| `POST /api/newsletter/confirm?token=` | `pending` → `confirmed` |
| `GET /api/newsletter/unsubscribe?token=` | localised page with an *Unsubscribe* button |
| `POST /api/newsletter/unsubscribe?token=` | unsubscribes; `List-Unsubscribe=One-Click` gets a bare `200` |
| `GET /api/newsletter/admin` | counts by status and language (admin) |
| `GET /api/newsletter/admin?format=csv` | export; `&status=pending\|confirmed\|unsubscribed\|all`, default `confirmed` |
| `POST /api/newsletter/admin` `{"action":"purge"}` | run the retention purge now (admin) |

Sign-up fields: `email`, `consent` (`true`/`yes`/`on`/`1`), `consent_text`,
`language`, `source_page`, `tags` (a list, repeated fields, or comma-separated),
and the Turnstile token as `cf-turnstile-response` or `token`. A JSON caller
gets `{"ok":true,"confirm":<double opt-in on?>}` or `{"error":"<code>"}` with
`invalid_email`, `consent_required`, `captcha_failed` or `not_configured`. A
form post that fails gets a short localised page instead.

The confirm and unsubscribe pages speak the subscriber's stored language, then
the browser's `Accept-Language`, then English. Links never act on a GET.

## Single or double opt-in

Without a mail transport it is **single opt-in**: a valid sign-up is `confirmed`
at once. That means anyone can put any address on the list (Turnstile only stops
bots doing it in bulk). In Germany and for many senders elsewhere, double opt-in
is the expected standard.

Set `NEWSLETTER_MAIL_FROM` and **one** transport and every new or returning
sign-up is `pending` until the confirmation link is followed:

- `NEWSLETTER_RESEND_API_KEY` — Resend; or
- `NEWSLETTER_MAILCHANNELS_API_KEY` — MailChannels Email API; or
- `NEWSLETTER_SMTP_HOST` (+ user and password) — your own mail server, see
  [Mail transports](#mail-transports).

**Mail settings that can never send are refused, not ignored.** When
`NEWSLETTER_MAIL_FROM` is set and the chosen transport is SMTP with a setting
no server could fix — port `25`, a port that is not a number or outside
1–65535, `NEWSLETTER_SMTP_USER` without `NEWSLETTER_SMTP_PASSWORD`, an invalid
`NEWSLETTER_SMTP_HELO` — the sign-up endpoint answers `not_configured` (`503`
JSON, or the localized error page for a form post) and logs why
(`newsletter: sign-up refused, double opt-in is configured but cannot send:
smtp: …`). It does not fall back to single opt-in, which would confirm
addresses without proof of consent, and it does not store sign-ups that would
stay `pending` forever. Installs with a Resend or MailChannels key, and
installs with no mail settings at all, behave exactly as before.
`transportProblem(env)` in `_transport.ts` answers the question (a string
saying what is wrong, or `null`) without connecting.

The names are prefixed on purpose, with no fallback to contact-form's
`RESEND_API_KEY`: a shared key set for another template must not switch this
flow on unnoticed. A pending address gets at most one confirmation mail per 15
minutes, so the public form cannot be used to flood someone's inbox.

Re-submitting a **confirmed** address changes nothing (an unauthenticated request
must not rewrite someone's entry). Re-submitting a pending or unsubscribed one is
a fresh sign-up: new consent, `unsubscribed_at` cleared, same token.

## Your own confirmation mail, pages and welcome mail

By default the confirmation mail is a short plain-text message with fixed
wording, the page after a confirm says "Thank you — your subscription is
confirmed.", and nothing is sent after the confirm. All three can carry the
site's own texts, per language, from one JSON file among the site's static
files. The same file can replace the texts of the page behind the mail's link
and of the unsubscribe pages, and give every page of this template the site's
colours, font and a header such as a logo (see *The look of the pages*):

```toml
[vars]
NEWSLETTER_MAIL_TEMPLATES = "/newsletter-mails.json"
```

Put the file in the site's `static_dir` (default `static/`, so
`static/newsletter-mails.json`): ssg copies it verbatim to the output root and
it is deployed with the site. The worker reads it through the Pages `ASSETS` binding, which every
Pages Function has; there is nothing to add to `wrangler.toml`. It is read on
each sign-up and for each page the template shows (confirm, unsubscribe, the
error page of a plain form post), so a new deployment's file is used at once.
The one-click unsubscribe `POST` of a mailbox provider has no page and reads
nothing.

**The file is public**, like any static file: anyone can open
`https://example.com/newsletter-mails.json`. It holds no secrets — the
confirm and unsubscribe links are filled in per reader when a mail is sent.

### The file

Keys are languages this template speaks (`en`, `pl`, `hi`, `de`, `fr`), each
holding up to six sections, plus one site-wide `page` section (see *The look
of the pages*). Every key is optional. A complete example for one language:

```json
{
  "en": {
    "confirm": {
      "subject": "One click to get the Example Kitchen letter",
      "preheader": "Confirm your address and the first recipes arrive on Friday.",
      "text": "Hi,\n\nthanks for signing up at Example Kitchen. Please confirm your address:\n{{confirm_url}}\n\nIf this wasn't you, ignore this mail.",
      "html": "<p>Hi,</p><p>thanks for signing up at Example Kitchen. Please confirm your address:</p><p><a href=\"{{confirm_url}}\" style=\"display:inline-block;padding:12px 20px;background:#174ea6;color:#ffffff;border-radius:6px;text-decoration:none;\">Yes, send me the letter</a></p>"
    },
    "confirm_ask": {
      "title": "One more click",
      "text": "Confirm, and the first recipes arrive on Friday.",
      "button": "Yes, send me the letter"
    },
    "confirmed": {
      "title": "You're on the list",
      "html": "<p>Thank you. The first letter comes on Friday morning, with three recipes to start with.</p>"
    },
    "welcome": {
      "subject": "Welcome to Example Kitchen",
      "preheader": "Three recipes to start with",
      "text": "Hello from the kitchen!\n\nHere are three recipes to start with: https://example.com/recipes/\n\nTo stop getting the letter: {{unsubscribe_url}}",
      "html": "<p>Hello from the kitchen!</p><p>Here are <a href=\"https://example.com/recipes/\">three recipes to start with</a>.</p>"
    },
    "unsubscribe_ask": {
      "title": "Leaving the Example Kitchen letter?",
      "text": "One click and no further letters are sent.",
      "button": "Unsubscribe me"
    },
    "unsubscribed": {
      "title": "You are unsubscribed",
      "html": "<p>No further letters will be sent. The recipes stay on the site.</p>"
    }
  }
}
```

| Section | Keys | Variables |
|---|---|---|
| `confirm` | `subject`, `preheader`, `text`, `html` | `{{confirm_url}}` |
| `confirm_ask` | `title`, `text`, `html`, `button`, `html_after` | none |
| `confirmed` | `title`, `html` | none |
| `welcome` | `subject`, `preheader`, `text`, `html` | `{{unsubscribe_url}}` |
| `unsubscribe_ask` | `title`, `text`, `html`, `button`, `html_after` | none |
| `unsubscribed` | `title`, `html` | none |

### How each part falls back

- **Every key on its own.** A missing key uses the built-in text of that
  language: a file with only `en.confirm.subject` changes only the English
  subject. A language missing from the file uses that language's built-in
  texts — never another language's custom ones. Keys and languages the
  template does not know are ignored; an empty value counts as missing.
- **`confirm.text` and `confirm.html` must contain `{{confirm_url}}`.** A part
  without it is not sent: the built-in text takes its place, and there is no
  HTML part. A warning is logged
  (`newsletter: the custom html has no {{confirm_url}}, the built-in one is used`).
  A confirmation mail without its link never leaves.
- **HTML is optional.** Only `html`: the text part stays the built-in one.
  Only `text`: no HTML part is sent, as before. The `preheader` (the line mail
  apps show next to the subject) is a hidden line at the top of the HTML part,
  so it has an effect only when there is an HTML part.
- **The HTML part goes out in the same frame as `newsletter-ui`'s campaigns**
  (light and dark scheme, system fonts, 600 px column). The confirmation's
  footer says why the reader got the mail and that ignoring it means no
  subscription; it is built in, in all five languages. The frame has no logo
  or colour settings of its own: put a logo or a styled button in your HTML,
  with inline styles.
- **The welcome mail is sent only when `welcome.subject` and at least one of
  `welcome.text` / `welcome.html` exist for the reader's language.** Like a
  campaign, its text part and its HTML footer always end with why the reader
  gets it and an unsubscribe link, and the message carries
  `List-Unsubscribe` and `List-Unsubscribe-Post: List-Unsubscribe=One-Click`
  (the unsubscribe endpoint accepts the RFC 8058 one-click POST). Use
  `{{unsubscribe_url}}` to place the link in your own text as well. With only
  `welcome.html`, the text part is the preheader (or the subject) and that
  footer — write a `text` too for readers whose mail app shows only text.
- **`confirmed.title` / `confirmed.html`** replace the heading and the
  paragraph of the page shown after a successful confirm and when a confirmed
  reader opens the link again.
- **`confirm_ask`** is the page behind the confirmation mail's link, the one
  with the button: `title` replaces the heading, `button` the button's label,
  and `text` the paragraph. `html` takes the paragraph's place as written (an
  HTML fragment, like `confirmed.html`); with both, `html` is used.
  `html_after` is an HTML fragment placed below the button, for a line such
  as "Not you? Close this page." `title`, `text` and `button` are plain text
  and are escaped. The form and its address are the template's own and
  cannot be changed.
- **`unsubscribe_ask`** is the same for the page behind an unsubscribe link,
  and **`unsubscribed.title` / `unsubscribed.html`** replace the heading and
  the paragraph of the page after unsubscribing (and when an unsubscribed
  reader opens the link again).
- The pages for a link that is not valid any more, for a sign-up that is not
  available, and for a plain form post that failed keep their built-in texts;
  they take the site's look.

### The look of the pages

A `page` section at the top level of the file, next to the languages, applies
to every page this template renders: both ask pages, "confirmed",
"unsubscribed", the invalid-link page and the error pages.

```json
{
  "page": {
    "light": { "text": "#3e2723", "background": "#fff8e1", "button": "#6d4c41", "button_text": "#ffffff", "heading": "#4e342e", "link": "#5d4037" },
    "dark": { "text": "#efebe9", "background": "#3e2723", "button": "#ffcc80", "button_text": "#3e2723" },
    "font": "Georgia, 'Noto Serif', serif",
    "header": "<svg role=\"img\" aria-label=\"Example Kitchen\" width=\"48\" height=\"48\" viewBox=\"0 0 48 48\"><circle cx=\"24\" cy=\"24\" r=\"20\" fill=\"currentColor\"/></svg>"
  },
  "en": { "confirm_ask": { "button": "Yes, send me the letter" } }
}
```

| Key | Value |
|---|---|
| `light`, `dark` | the colours of each scheme: `text`, `background`, `button`, `button_text`, `heading`, `link`, each `#rrggbb` or `#rgb` |
| `font` | a CSS `font-family` list (letters, digits, spaces, commas, quotes, hyphens; at most 300 characters). It replaces the system font stack; sizes stay |
| `header` | an HTML fragment placed above the heading on every page, at most 100 000 characters |

- **Every colour on its own.** A colour that is not set stays the built-in
  one of that scheme (`heading` and `link` take the text colour). A colour set
  only under `light` is not used in the dark scheme, and the other way round:
  a reader whose device asks for dark gets the built-in dark value of that
  colour unless `dark` sets its own. Set a colour in both to have it in both.
- **Contrast is checked, not enforced.** Text, heading and link against the
  background and the button's label against the button are measured for both
  schemes as the page will show them. A pair below 4.5:1 (WCAG 2.2 AA, 1.4.3)
  is logged each time the file is read
  (`newsletter: NEWSLETTER_MAIL_TEMPLATES page.light: text #aaa on background #ffffff has a contrast of 2.3:1, …`)
  and still used.
- **The header is for a logo as inline SVG or text.** The pages' Content
  Security Policy loads no remote image, font or script, so an `<img>`
  pointing at a URL shows nothing unless `NEWSLETTER_PAGE_IMG_SRC` allows
  its origin (see *Images on the pages*). Give an SVG logo a `role="img"` and an
  `aria-label`. `fill="currentColor"` follows the text colour in both schemes.
- **Web fonts are not loaded** for the same reason: `font` chooses among the
  fonts the reader's device has.
- A value that does not fit (a colour that is not hex, a `font` with other
  characters, a non-string) refuses the whole file, like any other wrong
  shape, with one warning naming the key. Unknown keys are ignored.
- **The mails are not changed by `page`.** The HTML mail frame keeps its own
  colours; style a mail in its `html`, with inline styles.
- **Size images in your own mail HTML inline (#488).** Your `html` is used as
  written, so nothing sizes its images for you, and many mail clients drop the
  frame's `<style>` block: an image then shows at its own size and one wide
  photo makes the mail wider than a phone. Give each image
  `width="100%" style="display:block;width:100%;max-width:100%;height:auto;border:0;"`
  and no `width`/`height` of its own, or a fixed `width` of 300 or less for a
  small logo. Campaigns of `newsletter-ui` are sized this way by the renderer.
- Without a `page` section the pages are the built-in ones, byte for byte.

### Images on the pages

By default the pages load no image at all (`default-src 'none'`), which is
why a logo has to be inline SVG. `NEWSLETTER_PAGE_IMG_SRC` names where the
pages may load images from:

```toml
[vars]
NEWSLETTER_PAGE_IMG_SRC = "self https://img.example.com"
```

- `self` is this site; every other entry is an `https://` origin (scheme and
  host, optionally a port; no path, no wildcard). Entries are separated by
  spaces or commas, at most 20. They become the pages'
  `img-src 'self' https://img.example.com`; scripts, frames, fonts and
  everything else stay blocked.
- It applies to every page of this template, so `<img>` works in
  `page.header`, `confirm_ask.html`, `confirmed.html` and the others. Give
  each image `width`, `height` and `alt`.
- A value that is not `self` or such an origin is not used at all: one warning
  (`newsletter: NEWSLETTER_PAGE_IMG_SRC not used, the pages load no images: …`)
  and the pages stay without images.
- **What it changes for readers:** a server named here sees the reader's IP
  address and browser when a page is shown. It does not see the reader's
  token: the pages send no `Referer`. `data:` URLs are not allowed; a small
  image inline is an inline SVG, as before.

### One click instead of two (`NEWSLETTER_CONFIRM_ON_OPEN`)

The link in the confirmation mail opens a page with a button, and the
sign-up is confirmed only when the button is pressed. That second click is
there on purpose: mail scanners and link previewers fetch every URL in a
message, and a link that confirmed by itself would confirm addresses nobody
clicked for. It also costs confirmations: some readers stop at the page.

```toml
[vars]
NEWSLETTER_CONFIRM_ON_OPEN = "script"
```

With `script` the same page is served, with the same form, plus one fixed
line of script that presses the button as soon as a browser shows the page.
The reader clicks once, in the mail, and lands on the "confirmed" page.

- **The link itself still changes nothing.** The confirm happens on the
  `POST` the reader's browser sends, exactly as before; the welcome mail is
  still sent once.
- **A client that fetches the link without running script does not
  confirm.** That is how most scanners and previewers work. One that opens
  links in a full browser and runs their script does confirm; with this
  setting on, such a scanner can confirm an address its owner never clicked
  for. Unset, that cannot happen. Decide which matters more for your list.
- **Without script** (blocked, or a text browser) the page is the ordinary
  one: the button is there and works.
- The page's Content-Security-Policy allows that one script by its SHA-256
  hash (`script-src 'sha256-…'`) and no other: script in your own `html`
  fragments still does not run. Only this page carries it; the unsubscribe
  pages never post by themselves.
- Going back to the page with the browser's Back button does not post again.
- Any other value, `get` included, is not used: one warning, and the page
  asks for the click. Confirming on the `GET` itself is not offered.

### Seeing the path before readers do (`NEWSLETTER_PREVIEW_KEY`)

A mistake in the file is silent for the reader — one wrong value and the whole
path is the built-in one again, with no welcome mail — and a low contrast is
used as written. Both are only logged. The **Sign-up path** screen of the
[newsletter-ui](../newsletter-ui/README.md#sign-up-path-494) panel shows the
whole path as a reader gets it, per language, in the light and the dark
scheme: the confirmation mail with its subject, the page behind its link, the
"confirmed" page, the welcome mail (or that it is not sent), the unsubscribe
question and answer, and the page for a link that is not valid any more.
Above them: whether the file is in use or the exact line that says why not,
every colour pair below 4.5:1, whether `NEWSLETTER_CONFIRM_ON_OPEN` is on, a
language with its own `confirm` but no `confirm_ask`, a language whose mail
button and page button say different things, and every line this template
would log on the path. A button sends the two mails to the admin as a test.

This template renders that preview itself, with the same functions its
endpoints answer with, from the file and the settings of this deployment —
which the panel, a separate Worker, does not have. The panel asks for it:

```
GET /api/newsletter/preview?lang=pl
Authorization: Bearer <NEWSLETTER_PREVIEW_KEY>
```

Set the same key, at least 32 characters, in the Pages project and in
newsletter-ui (both as a secret):

```sh
openssl rand -base64 32                                   # one value for both
npx wrangler pages secret put NEWSLETTER_PREVIEW_KEY      # the site's Pages project
cd workers/newsletter-ui && npx wrangler secret put NEWSLETTER_PREVIEW_KEY
```

- Without the key the endpoint does not exist (404); a key shorter than 32
  characters is refused (503); a wrong one is a 401.
- It is read-only: no database query, no mail. The links in the preview carry
  a token no subscriber has (`preview-not-a-subscriber-token`, not even the
  shape of a real one), so following one — from the preview or from a test
  mail — ends on the "not valid any more" page and changes nothing.
- The page behind the mail's link is made **without** the one-click script,
  so a preview never posts; the answer says whether readers get it.
- Each page keeps its own `Content-Security-Policy` (returned with it), so
  the panel shows a remote image only where `NEWSLETTER_PAGE_IMG_SRC` allows it.
- A page that speaks to an unknown token (step 7) speaks the reader's
  language here; for a real reader it follows the browser's language.

### When the welcome mail is sent

Once, from the confirm `POST` whose update moved the address from `pending` to
`confirmed`: the update is conditional on the status, so of two simultaneous
clicks only one sends it, and opening the link again later sends nothing. It
needs the same settings as the confirmation mail (a sender and a usable
transport), goes out after the page is answered, and a failure is only logged
(`newsletter welcome mail: …`); the reader sees the confirmed page either way.
**With double opt-in off there is no welcome mail**: an address that was never
verified gets no mail from this template.

### Limits and safety

- The file may be at most 256 KiB; `subject`, `title`, `button` at most 200
  characters, `preheader` 300, `text` 20 000, `html` and `html_after`
  100 000. A subject,
  preheader, title or button with a line break or control character is
  refused.
- `NEWSLETTER_MAIL_TEMPLATES` must be a path on this site starting with a
  single `/` (no `https://`, no `//`, no query). Anything wrong — a bad path, a
  file that is missing, too big, not JSON or of the wrong shape, a non-string
  value — makes the worker log one warning
  (`newsletter: NEWSLETTER_MAIL_TEMPLATES not used, the built-in texts are: …`)
  and use the built-in texts for that request. A sign-up or a confirm never
  fails because of the file.
- **Your HTML is not sanitized**: it is your own file, served from your own
  site. Only the values filled into `{{confirm_url}}` and `{{unsubscribe_url}}`
  are escaped (as written in the text part). No link in these mails is
  tracked, rewritten or given UTM parameters.
- **Every page keeps its strict Content-Security-Policy**
  (`default-src 'none'; style-src 'unsafe-inline'`): in `confirmed.html`, the
  other pages' `html` and `page.header`, inline `style` attributes and inline
  SVG work, but remote images, fonts, scripts and frames are not loaded.
  Two settings widen it, each for one thing: `NEWSLETTER_PAGE_IMG_SRC`
  (images) and `NEWSLETTER_CONFIRM_ON_OPEN` (one fixed script on the confirm
  page).
- Mails sent from `newsletter-ui` (re-sending a confirmation to pending
  subscribers) still use the built-in wording. To send a branded mail to
  pending subscribers from the panel, write a campaign to the `pending`
  audience there.

Not tried on a live deployment: rendering of the HTML part in individual mail
apps, and the effect of any of this on where a mail is filed.

## Mail transports

The confirmation mail goes through the first transport configured, in this
order: **Resend → MailChannels → SMTP**. The order is fixed on purpose: a site
that already has a Resend or MailChannels key keeps sending through it, even
after SMTP settings are added next to it. Every transport gets the same
message, and a message is refused — never repaired — when an address, the
subject, the sender name or a header holds a CR or LF (header injection).

**SMTP** talks to your own server (or any provider's submission port) over a
Cloudflare TCP socket (`cloudflare:sockets`). To run that server yourself,
`services/smtp-relay` is a ready Postfix image (465/587, login, DKIM); its
guide covers the IP, PTR, port 25, SPF/DKIM/DMARC and testing:
[docs/SMTP-SERVER.md](../../docs/SMTP-SERVER.md).

| Port | Connection |
|---|---|
| `465` | TLS from the first byte |
| `587` (default) | plain, then `STARTTLS`; any other port is treated the same way |
| `25` | refused with a message — Cloudflare blocks outbound port 25 |

TLS is required: a server on 587 that does not offer `STARTTLS` gets no
password and no mail. Login uses `AUTH PLAIN`, or `AUTH LOGIN` when only that
is offered; leave `NEWSLETTER_SMTP_USER` unset for a server that relays without
login. Each command waits at most 10 seconds for a reply. A `4xx` reply, a
dropped connection or a timeout counts as temporary, a `5xx` as permanent; the
log line names the SMTP code and the step (`smtp 550 at RCPT TO: …`).

Messages are UTF-8, `text/plain` (or `multipart/alternative` with an HTML
part), quoted-printable, with RFC 2047 encoded subject and sender name,
`Message-ID` and `Date`. `EHLO` names the sender's domain unless
`NEWSLETTER_SMTP_HELO` says otherwise.

A message may carry an optional `idempotencyKey` (1–256 visible ASCII
characters; the confirmation mail sends none). Resend receives it as the
`Idempotency-Key` header and, by its documentation, sends a message at most
once per key within 24 hours. The MailChannels Email API documents no such
mechanism, so it is not sent there. Over SMTP the key becomes a deterministic
`Message-ID` — a hint some receivers de-duplicate on, not a guarantee.
Without a key every request is byte for byte what it was before.
`honoursIdempotencyKey(env)` says whether the configured transport itself
guarantees the de-duplication (Resend only).

A message may also carry optional `tags`, an object of name → value pairs
(the confirmation mail sends none). Only Resend receives them, as its `tags`
list `[{name, value}]`, and Resend returns them in each webhook event about
the message. `newsletter-ui` uses this to attribute bounces to a campaign.
MailChannels and SMTP leave tags out: no header, no change to the request or
the MIME text. Names and values must follow Resend's rule (ASCII letters,
digits, `_`, `-`, at most 256 characters). A message that breaks the rule is
refused on every transport, so it is valid or invalid whichever transport
sends it. Without tags, or with an empty object, every request is byte for
byte what it was before.

Resend refuses a keyed request with `409` in two documented cases, told
apart by the error `name` in the JSON body: `invalid_idempotent_request` (the
key was used in the last 24 hours with a different payload — a message under
it was already accepted) returns `{ok: true, duplicate: true}`, so a caller
that reads only `ok` treats it as sent; `concurrent_idempotent_requests` (a
request with this key is still in progress) and any other or unreadable `409`
are temporary. A request without a key reads a `409` as before (permanent).

Whether `cloudflare:sockets` is available to Pages Functions could not be
verified: Cloudflare's [TCP sockets](https://developers.cloudflare.com/workers/runtime-apis/tcp-sockets/)
page documents `connect()` for Workers and says nothing about Pages Functions
(checked 2026-11-13), and no live deployment was tried for this release. If
the import fails, the worker logs it once and the confirmation mail is not
sent (sign-ups still work, as `pending`). The same page confirms that port 25
is blocked and that connections to Cloudflare's own IP ranges are refused.
`newsletter-ui` is a Worker, where sockets are documented.

**Deliverability is the mail server's job.** It signs DKIM, and for a
newsletter that signature must cover `List-Unsubscribe` and
`List-Unsubscribe-Post` (RFC 8058) — check the server's list of signed
headers. SPF and DMARC belong to the sender domain's DNS: the server that
sends must be allowed by SPF, and the DKIM domain must align with the `From`
domain for DMARC.

## Sending: the RFC 8058 headers

`newsletter-ui` adds these headers to every campaign message by itself. If you
mail the CSV with another tool, put the row's `unsubscribe_url` in every
message:

```
List-Unsubscribe: <https://example.com/api/newsletter/unsubscribe?token=YOUR_ROWS_TOKEN>
List-Unsubscribe-Post: List-Unsubscribe=One-Click
```

Gmail and Yahoo require one-click unsubscribe from bulk senders, and RFC 8058
requires the message's DKIM signature to cover both headers. The provider then
POSTs `List-Unsubscribe=One-Click` to the URL itself when the reader clicks its
Unsubscribe button.

## Admin

`GET /api/newsletter/admin` with HTTP Basic (`NEWSLETTER_ADMIN_PASSWORD`):

```sh
curl -u :"$NEWSLETTER_ADMIN_PASSWORD" https://example.com/api/newsletter/admin
# {"total":3,"byStatus":{"pending":0,"confirmed":2,"unsubscribed":1},"byLanguage":{"pl":{…}}}
curl -u :"$NEWSLETTER_ADMIN_PASSWORD" -o list.csv 'https://example.com/api/newsletter/admin?format=csv'
```

Or put `/api/newsletter/admin*` behind **Cloudflare Access** and set
`NEWSLETTER_ACCESS_TEAM` + `NEWSLETTER_ACCESS_AUD`; the worker then verifies the
Access JWT instead of a password, exactly as the comments worker does. Or use
**accounts of the `auth` worker** (below). The CSV
is UTF-8 with a BOM (so Excel shows Polish and Hindi correctly), and any cell
starting with `=`, `+`, `-` or `@` is prefixed with `'` so a spreadsheet cannot
run it as a formula. This export does not know the suppression list (bounces,
complaints, erasures) kept by the `newsletter-ui` worker — if you run it, mail
from its `GET {base}/api/subscribers.csv` instead, which leaves suppressed
addresses out.

### Who can do what

Three ways in, checked in this order: **Cloudflare Access → `auth` →
password**. The first one configured decides.

| Mode | Set | Permissions | Which to choose |
|---|---|---|---|
| Shared password | secret `NEWSLETTER_ADMIN_PASSWORD` | everything | one person — the simplest setup |
| Cloudflare Access | `NEWSLETTER_ACCESS_TEAM` + `_AUD` | everything | you already run Cloudflare Zero Trust |
| `auth` accounts | `NEWSLETTER_AUTH_*` | each account's own | several people, or different permissions |

The password is a first-class mode and stays one. More than one person, more
than one panel, or different permissions → see the `auth` worker
([which mode to choose](../../docs/WORKERS.md#admin-sign-in-which-mode-to-choose)).

**Known limitation of the password mode: no brute-force limit.** This
template does not count failed passwords on `/api/newsletter/admin`, so
nothing slows down someone guessing it. Use a long random password
(`openssl rand -base64 24`), and add a limit in front: the
[`rate-limit`](../rate-limit/README.md) template (its middleware covers the
admin endpoint like every other Function), Cloudflare Access, or `auth`, whose
sign-in locks an address and an IP after repeated failures. (`newsletter-ui`
has its own per-IP lockout.)

With `auth` the worker checks the session cookie of the `auth` worker on the
same host locally, with its public key
(`functions/api/newsletter/_session-verifier.ts`, a byte-identical copy of
`workers/auth/portable/session-verifier.ts`, guarded by
`test/auth-copies.test.ts`). The variables are the ones `newsletter-ui` reads
— one set serves both:

| Variable | Meaning |
|---|---|
| `NEWSLETTER_AUTH_ISSUER` | required: the `iss` to accept, e.g. `https://example.com/api/auth` |
| `NEWSLETTER_AUTH_LOGIN_URL` | required: where a browser without a session is sent, e.g. `/auth/login` |
| `NEWSLETTER_AUTH_PUBLIC_KEY` or `NEWSLETTER_AUTH_JWKS_URL` | exactly one: the public key (recommended) or `/api/auth/jwks` |
| `NEWSLETTER_AUTH_AUDIENCE` | optional: the `aud` to accept; default the request's host |

| Route | Permission |
|---|---|
| `GET /api/newsletter/admin` (counts) | `newsletter:read` |
| `GET /api/newsletter/admin?format=csv` | `newsletter:export` |
| `POST /api/newsletter/admin {"action":"purge"}` | `newsletter:settings` |
| `GET /api/newsletter/module`, `/module/summary` | `newsletter:read` |

A missing permission answers `403 {"error": "forbidden", "permission": "…"}`;
no session `401` (a browser page: a redirect to the login page); an
incomplete `NEWSLETTER_AUTH_*` set `503 {"error": "not_configured", "detail":
"…"}` — never a fall-back to the password. The purge, the one state-changing
admin request, must come from the site's own origin when it rides on the
session cookie (`Origin` / `Sec-Fetch-Site`; a service token in
`Authorization: Bearer` needs neither). With Access or the password nothing
changed. The public endpoints — sign-up, confirm, unsubscribe — never look at
any of this.

**Switching from the password:** set the `NEWSLETTER_AUTH_*` variables, deploy,
check, then **remove the password**: `npx wrangler pages secret delete
NEWSLETTER_ADMIN_PASSWORD`. While `auth` is configured it is not accepted (it
would bypass every permission), but if the `auth` variables were ever removed
it would quietly become the way in again; nothing removes it for you.

## Retention

`NEWSLETTER_RETENTION_DAYS = "30"` deletes `pending` and `unsubscribed` rows
untouched (`updated_at`) for 30 days; confirmed subscribers are never purged.
`0` (the default) keeps everything.

The two statuses usually need different periods: an unconfirmed sign-up is of
no use after a few weeks, while an unsubscribed row is the record that consent
was withdrawn. Each has its own variable, which wins over
`NEWSLETTER_RETENTION_DAYS` for that status:

| Var | Deletes | Counted from |
|---|---|---|
| `NEWSLETTER_PENDING_RETENTION_DAYS` | `pending` rows | the latest of the sign-up (`created_at`), the last consent (`consent_at`) and the last confirmation mail (`confirm_sent_at`) |
| `NEWSLETTER_UNSUBSCRIBED_RETENTION_DAYS` | `unsubscribed` rows | `unsubscribed_at` (`updated_at` when it is empty) |

Unset or empty, a status falls back to `NEWSLETTER_RETENTION_DAYS` and its
`updated_at` rule, so a project that sets neither sees no change. `0` keeps
that status forever, even when `NEWSLETTER_RETENTION_DAYS` is set; so does any
value that is not a whole number (`-1`, `30d`), so a typo never deletes rows.

```toml
NEWSLETTER_PENDING_RETENTION_DAYS = "30"         # unconfirmed sign-ups: 30 days after the last mail
NEWSLETTER_UNSUBSCRIBED_RETENTION_DAYS = "1095"  # unsubscribes: 3 years after the unsubscribe
```

The clocks matter for imported lists: an import stamps `updated_at` with the
import day, so under `NEWSLETTER_RETENTION_DAYS` an unsubscribe from years ago
counts from the day it was imported. `NEWSLETTER_UNSUBSCRIBED_RETENTION_DAYS`
counts from the unsubscribe itself.

The purge runs lazily after sign-up, confirm and unsubscribe writes, at most
hourly per isolate. A quiet site can run it from cron:

```sh
curl -u :"$NEWSLETTER_ADMIN_PASSWORD" -H 'content-type: application/json' \
     -d '{"action":"purge"}' https://example.com/api/newsletter/admin
```

Purging an unsubscribed row also deletes the record that the person left; keep
the window long enough to answer a complaint.

## Behind the rate-limit worker

The sign-up is a public `POST`, so bound it with the `rate-limit` template:

```sh
ssg new worker rate-limit
cp workers/rate-limit/functions/_middleware.ts workers/newsletter/functions/
```

Set `RATE_LIMIT_SKIP = "/api/newsletter/unsubscribe"`. One-click unsubscribes
come from the mailbox provider's servers, a few IPs for thousands of readers;
counted per IP they would hit the cap and be refused with a `429` the provider
may never retry. `newsletter.js` shows a "too many attempts" message on `429`.

## Config / secrets

`wrangler pages secret put <NAME>`:

| Secret | Purpose |
|---|---|
| `NEWSLETTER_TURNSTILE_SECRET` | verifies the sign-up token (required; falls back to the shared `TURNSTILE_SECRET` when unset) |
| `NEWSLETTER_HASH_SALT` | salt for the IP / User-Agent hashes; unset ⇒ neither is stored |
| `NEWSLETTER_ADMIN_PASSWORD` | admin endpoint password (unless Cloudflare Access or `auth` is used) |
| `NEWSLETTER_RESEND_API_KEY` | optional — double opt-in via Resend |
| `NEWSLETTER_MAILCHANNELS_API_KEY` | optional — double opt-in via MailChannels |
| `NEWSLETTER_SMTP_PASSWORD` | optional — the SMTP login password |
| `NEWSLETTER_PREVIEW_KEY` | optional — the key newsletter-ui sends to `GET /api/newsletter/preview` for its *Sign-up path* screen (#494); the same value, at least 32 characters, in both (see *Seeing the path before readers do*). Unset: no preview endpoint (404) |

`[vars]`:

| Var | Effect |
|---|---|
| `NEWSLETTER_THANKS_URL` | where a form post goes: `/{lang}/thanks/`, or a JSON map `{"en":"/thanks/","pl":"/pl/dziekujemy/","default":"/thanks/"}`. Unset: back to the sign-up page at `#newsletter-thanks` |
| `NEWSLETTER_RETENTION_DAYS` | purge pending/unsubscribed rows after N days (`0` = keep) |
| `NEWSLETTER_PENDING_RETENTION_DAYS` | purge pending rows N days after the last sign-up or confirmation mail; unset = `NEWSLETTER_RETENTION_DAYS`, `0` = keep (see *Retention*) |
| `NEWSLETTER_UNSUBSCRIBED_RETENTION_DAYS` | purge unsubscribed rows N days after the unsubscribe; unset = `NEWSLETTER_RETENTION_DAYS`, `0` = keep |
| `NEWSLETTER_MAIL_FROM` | sender for confirmation mail; with a transport, enables double opt-in |
| `NEWSLETTER_MAIL_FROM_NAME` | optional sender display name |
| `NEWSLETTER_MAIL_TEMPLATES` | optional — a path on this site, e.g. `/newsletter-mails.json`: the site's own confirmation mail, page texts, welcome mail, and the pages' colours, font and header (see *Your own confirmation mail, pages and welcome mail*). Unset: the built-in texts, as before |
| `NEWSLETTER_PAGE_IMG_SRC` | optional — where the template's pages may load images from: `self` and `https://` origins, space-separated, e.g. `self https://img.example.com` (see *Images on the pages*). Unset: no image is loaded, as before |
| `NEWSLETTER_CONFIRM_ON_OPEN` | optional — `script`: the confirm page presses its own button when a browser shows it, so the reader clicks once (see *One click instead of two*, which says what this means for mail scanners). Unset: the page asks for the click, as before |
| `NEWSLETTER_SMTP_HOST` | your mail server; used only when no Resend or MailChannels key is set |
| `NEWSLETTER_SMTP_PORT` | `465` (TLS) or `587` (STARTTLS, the default); `25` or a non-number makes sign-ups answer `not_configured` |
| `NEWSLETTER_SMTP_USER` | SMTP login (with the `NEWSLETTER_SMTP_PASSWORD` secret) |
| `NEWSLETTER_SMTP_HELO` | optional `EHLO` name; default: the domain of `NEWSLETTER_MAIL_FROM` |
| `NEWSLETTER_ACCESS_TEAM`, `NEWSLETTER_ACCESS_AUD` | Cloudflare Access for the admin endpoint |
| `NEWSLETTER_AUTH_ISSUER`, `_LOGIN_URL`, `_PUBLIC_KEY` or `_JWKS_URL`, `_AUDIENCE` | accounts of the `auth` worker for the admin endpoint ("Who can do what"); shared with `newsletter-ui` |

Prefer `NEWSLETTER_TURNSTILE_SECRET` over the shared `TURNSTILE_SECRET`: every
worker in one Pages project reads the same environment — see
[docs/WORKERS-SECRETS.md](https://github.com/spagu/ssg/blob/main/docs/WORKERS-SECRETS.md#one-project-one-environment-prefix-your-secrets).

## Backward compatibility

An install deployed before 1.9.8 keeps working after the template is updated,
with no migration and no new setting:

- the `subscribers` table is the same schema v1, and nothing in this round
  alters, indexes or drops it (`newsletter-ui` included);
- every endpoint answers as before — status codes, headers, JSON bodies, the
  HTML pages byte for byte, the CSV header row and cell rules — and leaves the
  same rows behind;
- an install with only a Resend key, or only a MailChannels key, sends the
  confirmation mail with a byte-identical provider request.

Two behaviours changed on purpose, both only for settings that did nothing
before: an SMTP host next to `NEWSLETTER_MAIL_FROM` now makes sign-ups double
opt-in through SMTP (it used to be ignored, so sign-ups were confirmed at
once), and SMTP settings that can never send make sign-ups answer
`not_configured` (see *Single or double opt-in*). The provider name in two log
lines changed too (`resend returned 500` where it said `provider returned
500`).

`NEWSLETTER_MAIL_TEMPLATES` (#472) changes nothing while it is unset: the
same confirmation mail, the same pages, no welcome mail. The page texts and
the `page` section (#475) are new keys of that file: a file written before
them gives the same mails and pages as before. With the setting on, the file
is now also read for the ask pages, the unsubscribe pages and the error pages
(it used to be read on a sign-up and a confirm only).
`NEWSLETTER_PAGE_IMG_SRC` and `NEWSLETTER_CONFIRM_ON_OPEN` (#475) change
nothing while unset: the same Content-Security-Policy, no script on any page.
`NEWSLETTER_PREVIEW_KEY` (#494) adds one endpoint, `/api/newsletter/preview`,
which does not exist while the key is unset; the pages it shows are made by
the functions the endpoints use, which now live in `_signup-pages.ts` and
answer byte for byte as before.

The `compat-*` tests enforce this: they run every endpoint scenario against
the current code and compare the answers with `test/compat-golden.json`,
recorded from the 1.9.7 release.

## Tests

The mail code is tested against an in-memory SMTP server and a fake `fetch`;
the endpoints run on a real SQLite database (`node:sqlite`, the engine D1 is
built on). Node 23.6 or newer runs the TypeScript directly; nothing to
install. From the repository root (or `make test-workers` for every
template):

```sh
node --import ./workers/newsletter/test/resolve.mjs --test 'workers/newsletter/test/*.test.ts'
```

`_transport.ts`, `_smtp.ts`, `_smtpwire.ts` and `_mime.ts` import nothing
else from this worker, so they can be copied unchanged into another template.

`test/compat-*.test.ts` pin the answers of 1.9.7 byte for byte and never
change. `test/auth.test.ts` runs every admin route against no session, a
session without its permission, exactly it and the owner;
`test/auth-copies.test.ts` keeps the verifier copy identical to
`workers/auth/portable/` and runs that worker's verifier suites against it.
`_layout.ts` and `_escape.ts` are guarded from the other side:
`workers/newsletter-ui/test/layout-copies.test.ts` fails when they drift from
`newsletter-ui`'s `render-layout.ts` / `escapeHtml`.

## Privacy notes

Stored per subscriber: the email, status, language, source page, tags, the
consent text and time, timestamps, the link token and — only with a salt — the
salted hashes of IP and User-Agent. Say so in your privacy policy, with the
retention you chose. What the worker deletes, and when, is set by the
*Retention* variables: unconfirmed sign-ups after
`NEWSLETTER_PENDING_RETENTION_DAYS` from the last sign-up or confirmation mail,
unsubscribed rows (the record that consent was withdrawn) after
`NEWSLETTER_UNSUBSCRIBED_RETENTION_DAYS` from the unsubscribe, either falling
back to `NEWSLETTER_RETENTION_DAYS`. The purge never deletes a confirmed
subscriber. With no retention set, it deletes nothing. The hashes exist to spot one source signing up hundreds of
addresses, not to identify anyone; the admin export leaves them out. The pages
the worker renders send no `Referer` (their URL carries a token), are not cached
and are marked `noindex`.

## Module manifest

`module.json` describes this template as a module (see [docs/WORKER-MODULES.md](../../docs/WORKER-MODULES.md)): its name and description in five languages, the permissions its admin surface distinguishes, and how to switch it off. It is a description only — no secrets, no configuration.

| Permission | Allows |
|---|---|
| `newsletter:read` | View subscribers, counts, campaigns and statistics. |
| `newsletter:export` | Download subscribers as CSV and export one person's data. |
| `newsletter:settings` | Maintenance: test the SMTP connection and run the retention purge now. |

With the shared password or Cloudflare Access whoever passes may do everything; with `auth` each action needs its permission (*Who can do what*).

It also serves the manifest at `GET /api/newsletter/module`, behind the same gate as `/api/newsletter/admin` (Cloudflare Access, an `auth` session holding `newsletter:read`, or `NEWSLETTER_ADMIN_PASSWORD`). The route imports `functions/api/newsletter/_module.ts`, a generated copy of `module.json` (Pages Functions cannot read files at runtime) — edit `module.json` and keep the copy identical.

### Summary

`GET /api/newsletter/module/summary` answers the module summary (format in [docs/WORKER-MODULES.md](../../docs/WORKER-MODULES.md#the-summary-endpoint)): subscribers `confirmed`, `pending` and `unsubscribed`, and the configuration problems that refuse sign-ups — `no_database`, `no_turnstile_secret`, `mail_unusable` (double opt-in is configured but the transport can never send; the text names why, e.g. SMTP port 25, never a password), `access_incomplete`. No attention items: this template has no panel to link to. One `GROUP BY` (the one `/api/newsletter/admin` answers), behind the same gate, refusing exactly as that endpoint does. `newsletter-ui` reads the same table and reports the same `confirmed` and `pending` numbers; when both are deployed, a home page shows `newsletter-ui`'s summary. With Cloudflare Access, let the Access application cover `/api/newsletter/module*` too.
