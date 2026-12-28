# poll worker

One question with a few answers, shown after a post or a page: the reader picks
an answer, presses the button and sees the result straight away. Votes are
kept in Cloudflare D1, every vote passes Turnstile, and nothing about the voter
is stored. Scaffold it with `ssg new worker poll`.

The poll is declared once, in the page's front matter. When the site is built,
ssg reads every `poll:` block and writes the list of polls next to the
function, so the endpoint accepts votes only for polls the pages show, only for
answers they list, and only until they close.

## Rules it keeps

- **A link never votes.** A newsletter can link to `/posts/episode-91/?o=2#poll`:
  the second answer is pre-selected, and the vote is sent only when the reader
  presses the button. Mail scanners open every link in a message, so a link
  that voted would count the scanners.
- **Anonymous.** A vote is the poll, the answer's position, the host, an
  optional `utm_source` and the time. No email address, no IP address, no
  cookie. The browser keeps its own answer in `localStorage`, only to show the
  result instead of a second form, so the poll does not need a consent banner.
- **Turnstile on every vote.** The Turnstile script is loaded when the reader
  first uses the form. If the page already loads it (the newsletter form does),
  that copy and its site key are used.
- **Only known polls.** The endpoint accepts the polls in the build's list, with
  their number of answers and closing time. A closed poll keeps its page and
  shows the final result without a form.
- **Votes store the answer's position.** Fixing a typo in an answer is safe;
  reordering answers after votes have come in moves those votes to other
  answers. Two language versions of a page can share one poll id, and so one
  result, as long as their answers are in the same order.

## Install

1. Scaffold the template and add it to `.ssg.yaml`:

   ```sh
   ssg new worker poll
   ```

   ```yaml
   workers:
     - name: poll
       dir: workers/poll
       routes_include: [/api/poll]
   ```

2. Bind a D1 database. A site that runs the `newsletter` template needs nothing
   new: when `POLL_DB` is not bound, the poll uses `NEWSLETTER_DB` and adds its
   one table next to `subscribers`. Otherwise create a database and bind it as
   `POLL_DB` (see `wrangler.snippet.toml`). The table is created on first use;
   `schema.sql` has the same statements if you prefer to apply them yourself.

3. Set the Turnstile secret:

   ```sh
   wrangler pages secret put POLL_TURNSTILE_SECRET
   ```

   Without it, the shared `TURNSTILE_SECRET` is used, then
   `NEWSLETTER_TURNSTILE_SECRET`, so a site whose newsletter form already uses
   Turnstile can serve both forms with one site key and one secret.

4. Copy `partials/poll.html` (and, if you want the strip under the title,
   `partials/poll-strip.html`) into your theme's `partials/` directory, then
   call them in the post and page templates:

   ```html
   <h1>{{ .Page.Title }}</h1>
   {{ template "poll-strip" . }}
   …
   {{ .Content }}
   {{ template "poll" . }}
   ```

   Both render nothing on a page without `poll:`. In `poll.html`, replace
   `0xYOUR_SITE_KEY` with your Turnstile site key, or remove the attribute to
   use the site key of a Turnstile widget already on the page. The partial
   loads `/poll.css` and `/poll.js`, which the build copies from `public/`.

5. Build and deploy the output. The build prints
   `poll registry → functions/_ssg-polls.json (N poll(s))`.

## Declare a poll

In the front matter of a post or a page:

```yaml
poll:
  id: "2026-12-episode-91"
  question: "What is your logistics priority for 2027?"
  note: "Open until Sunday 3 January."   # optional, shown under the question
  closes: "2027-01-03T23:00:00Z"         # optional, RFC 3339 with a zone
  answers:
    - "Lower transport costs"
    - "Warehouse automation"
    - "Better planning, less stock"
```

| Key | Required | Rules |
|---|---|---|
| `id` | yes | Letters, digits, `-` and `_`, starting with a letter or digit, at most 64 characters. Stays the same for the life of the poll: the votes are filed under it |
| `question` | yes | At most 300 characters |
| `answers` | yes | 2 to 20 entries, each at most 200 characters |
| `note` | no | At most 500 characters |
| `closes` | no | An RFC 3339 time with a zone (`Z` or `+01:00`). From that moment the poll shows its final result and the endpoint refuses votes. Without it the poll stays open |

The build warns about a `poll:` block it cannot use and leaves that poll out of
the list, so its form answers "This poll is not available": a missing `id` or
`question`, an id outside the rules, fewer than two answers, a `closes` that is
not RFC 3339, a text over its limit, or the same id on two pages with a
different number of answers or a different closing time. With `strict: true`
these warnings fail the build.

## On the page

`poll.js` asks `/api/poll?id=…` for the poll's state when the page loads. It
shows the form while the poll is open and this browser has not voted, and the
result otherwise: a percentage and a bar per answer, the reader's own answer
marked "(your answer)", and the number of votes. Percentages are whole numbers
that add up to 100 (largest remainder). After a vote, the live region reads the
thanks and the result aloud.

The strip under the title links to `#poll`. Once this browser has voted, or the
poll has closed, its link reads "See the poll results". Without JavaScript the
link still jumps to the poll, and the poll says that voting needs JavaScript.

### Messages and settings

The script's texts follow `<html lang>` and come in English, Polish, Hindi,
German and French. Change single texts, add a language or set the site key
with a config block anywhere on the page:

```html
<script id="ssg-poll-config" type="application/json">
{
  "defaultLang": "en",
  "sitekey": "0x4AAAAAAA…",
  "endpoint": "/api/poll",
  "i18n": {
    "en": { "vote": "Send my answer", "votes": { "one": "{n} reader", "other": "{n} readers" } },
    "es": { "vote": "Votar", "thanks": "Gracias por votar." }
  }
}
</script>
```

The keys are `legend`, `vote`, `sending`, `choose`, `thanks`, `closed`,
`mine`, `votes` (plural forms by `Intl.PluralRules` category), `results`,
`stripAnswer`, `stripResults` and the error codes `captcha_failed`,
`invalid_choice`, `unknown_poll`, `rate_limited` and `error`. The texts in the
partials marked `data-poll-msg` are replaced by these, so translate them here,
not in the partials.

### Reacting to a vote

The poll's `<section>` dispatches a bubbling `ssg:poll` event, the way
`newsletter.js` dispatches `ssg:newsletter`:

```js
document.addEventListener("ssg:poll", (e) => {
  // e.detail: { ok: true, id, choice } or { ok: false, id, status, error }
  if (e.detail.ok) window.dataLayer?.push({ event: "poll_vote", poll: e.detail.id });
});
```

`choice` counts from 0. `error` is the endpoint's code, `network` when the
request failed, or `error` for anything else.

### Styling

`poll.css` reads these custom properties; set them on `.ssg-poll` and
`.ssg-poll-strip` (or `:root`) to match your theme:

| Property | Light | Dark | Used for |
|---|---|---|---|
| `--ssg-poll-fg` | `#202124` | `#e8eaed` | text |
| `--ssg-poll-bg` | `#ffffff` | `#202124` | background |
| `--ssg-poll-muted` | `#3c4043` | `#bdc1c6` | note, vote count |
| `--ssg-poll-accent` | `#174ea6` | `#8ab4f8` | button, bars, strip edge |
| `--ssg-poll-accent-fg` | `#ffffff` | `#202124` | button text |
| `--ssg-poll-border` | `#5f6368` | `#9aa0a6` | the poll's frame |
| `--ssg-poll-track` | `#e8eaed` | `#3c4043` | the empty part of a bar |
| `--ssg-poll-radius` | `.375rem` | `.375rem` | corners |

The defaults meet WCAG 2.2 AA contrast in both schemes. Answers, the button and
the strip's link are at least 44 px high, focus is shown with a 3 px outline,
and the reader's answer is marked in words, not only by colour.

## Endpoint

| Request | Answer |
|---|---|
| `GET /api/poll?id=<poll>` | `200 {"id", "open", "total", "counts": [n, …]}` |
| `POST /api/poll` with JSON `{"id", "choice", "token", "source"?}` | the same, after the vote |

`choice` is the answer's position counting from 0, as in `counts`; `token` is
the Turnstile token; `source` is an optional label such as the page's
`utm_source` (letters, digits, `.`, `_`, `~`, `-`, at most 64; anything else is
dropped). Every answer carries `cache-control: no-store`. The body must be JSON
and at most 4 KiB; the endpoint sends no CORS headers, so other sites cannot
post to it from a browser.

| Status | `error` | When |
|---|---|---|
| 400 | `invalid_body` | not JSON, not an object, over 4 KiB, or no `id` |
| 403 | `captcha_failed` | no token, or Turnstile refused it |
| 404 | `unknown_poll` | the id is not in the build's list |
| 409 | `closed` | the poll has closed; the body also holds the final `id`, `open`, `total` and `counts` |
| 422 | `invalid_choice` | `choice` is not a whole number below the number of answers |
| 503 | `not_configured` | no D1 binding, no Turnstile secret, or no `functions/_ssg-polls.json` in the deploy (the log says which) |

To bound how often the endpoint can be called, add the
[`rate-limit`](../rate-limit/README.md) worker: it covers `/api/` by default,
and the script shows its `429` as "Too many attempts".

## Data

One table, `poll_votes`:

| Column | Holds |
|---|---|
| `id` | a random UUID |
| `poll_id` | the poll's id |
| `choice` | the answer's position, from 0 |
| `site` | the host the vote came from |
| `source` | the `source` sent with the vote, or `NULL` |
| `created_at` | ISO 8601, UTC |

To read the results outside the page:

```sh
npx wrangler d1 execute <database> --remote \
  --command "SELECT poll_id, choice, COUNT(*) FROM poll_votes GROUP BY poll_id, choice"
```

## Files

```text
workers/poll/
├── functions/api/poll/index.ts       GET state, POST vote
├── functions/api/poll/_registry.ts   reads functions/_ssg-polls.json (written by the build)
├── functions/api/poll/_store.ts      the poll_votes table
├── functions/api/poll/_input.ts      body limits, id and field rules
├── functions/api/poll/_lib.ts        bindings, Turnstile
├── public/poll.js                    the page script
├── public/poll.css                   the styles
├── partials/poll.html                the poll, for the theme's partials/
├── partials/poll-strip.html          the optional strip under the title
├── schema.sql                        the table, for applying by hand
├── wrangler.snippet.toml             D1 binding and secret for `ssg new wrangler`
└── test/                             Node tests (not deployed)
```

## Tests

Node 23.6 or newer runs the TypeScript directly; nothing to install. From the
repository root (or `make test-workers` for every template):

```sh
node --import ./workers/poll/test/resolve.mjs --test 'workers/poll/test/*.test.ts'
```

The endpoint runs on a real SQLite database (`node:sqlite`) with Turnstile
stubbed; `poll.js` runs against a small fake DOM.
