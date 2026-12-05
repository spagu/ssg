# newsletter-ui API reference

Every route, its body and its answer. The machine-readable description is
[`../openapi.yaml`](../openapi.yaml) (OpenAPI 3.1); `test/openapi.test.ts`
fails when it and `src/routes.ts` drift apart. The [README](../README.md)
explains what the worker does; this file is the reference. Import, sending
and bounces have their own pages: [IMPORT.md](IMPORT.md),
[SENDING.md](SENDING.md), [BOUNCES.md](BOUNCES.md).

All paths are under the base path (`NEWSLETTER_UI_BASE`, default
`/newsletter-admin`). Everything under `/api/` needs admin authentication
(Cloudflare Access, an `auth` session or the password — [ACCESS.md](ACCESS.md)),
the route's permission (`x-permission` in `openapi.yaml`; every one is held
with Access or the password) and, for any method other than `GET`/`HEAD`, the
header `x-newsletter-admin: 1` (else `403`). Errors are `{"error": "<snake_case_code>", "detail": "…"}`; list
endpoints answer `{items, nextCursor}` — pass `nextCursor` back as `cursor`
until it is `null`.

Answers any `/api/` route can give: `401` (no or wrong credentials; with
`auth`, `{"error": "unauthorized", "reason": "no_session" | "expired" |
"invalid_session"}`, and a page request is redirected to the login page), `403`
(CSRF header missing, a cross-origin request with `auth`, Access denied, or
`{"error": "forbidden", "permission": "<name>"}`), `404` / `405` (no such route / method,
with `allow`), `429` (the `RATE_LIMITER` binding or the failed-login lockout,
with `retry-after`), `500 internal error` (the details go to the log, never to
the answer), `503` (no admin auth configured, the database unreachable, or the
`subscribers` table missing — `{"error": "newsletter not installed", "hint":
"…"}`; `/api/health`, `/api/module`, `/api/module/summary` and `/api/settings*` answer without the table).

## Health

| Method | Path | Answer |
|---|---|---|
| `GET` | `/api/health` | `{ok, schemaVersion, subscribersTable, auth: "access" \| "basic", bindings: {queue, rateLimiter, assets}, webhookActivity, hint?}`; `webhookActivity` = `{lastReceivedAt, last24h, last7d, reportsByWebhook, lastCampaignStartedAt, warning: "no_webhook_since_campaign" \| null}`, the two windows as `{delivered, hard, soft, complaint, other}` counts — totals only ([BOUNCES.md](BOUNCES.md#webhook-health)) |
| `GET` | `/api/module` | `module.json` as is: the module manifest (`id`, `contract`, `version`, `kind`, `title`, `description`, `panel`, `nav`, `permissions`, `endpoints`, `disable`) — see [docs/WORKER-MODULES.md](../../../docs/WORKER-MODULES.md) |
| `GET` | `/api/module/summary` | The module summary: `{contract, generatedAt, metrics: [{key, label, value}] (confirmed, pending, campaignsInProgress, suppressed), attention: [{severity: "action" \| "warning" \| "info", text, href}], problems: [{code, text}], series?: {label, points: [{day, value}]}}` — counts only, every text in en/pl/hi/de/fr, `href` a panel path such as `/#/campaigns?status=paused`; at most three D1 statements; without the `subscribers` table the problem `no_subscribers_table` and no series — see [docs/WORKER-MODULES.md](../../../docs/WORKER-MODULES.md#the-summary-endpoint) |

## Subscribers

Responses never contain a subscriber's `token`, `ip_hash` or `ua_hash`.

| Method | Path | Does |
|---|---|---|
| `GET` | `/api/subscribers` | list: `{items, nextCursor}`, newest first; `status`, `language`, `tag`, `q` (part of the address), `limit` (default 50, max 200), `cursor` |
| `GET` | `/api/subscribers/:id` | one person: record, consent text and time, `sends` (with campaign subject), `suppression` |
| `PATCH` | `/api/subscribers/:id` | `{"tags": [...] or "a,b", "language": "pl" or null}`; any other field is `400 field_not_editable` |
| `POST` | `/api/subscribers/:id/unsubscribe` | manual unsubscribe, the same field changes as the public link; `{ok, changed, subscriber}` |
| `DELETE` | `/api/subscribers/:id` | GDPR erasure (below); `{ok, erased}` |
| `GET` | `/api/subscribers/:id/export` | GDPR access: everything stored about the person, as a JSON download |
| `GET` | `/api/subscribers.csv` | the list as CSV; `status=confirmed` (default) \| `pending` \| `unsubscribed` \| `all` |
| `POST` | `/api/import/preview` | what an import would do; writes nothing ([IMPORT.md](IMPORT.md)) |
| `POST` | `/api/import` | the import ([IMPORT.md](IMPORT.md)) |
| `GET` | `/api/stats/subscribers` | `days=30\|90\|365`: `{days, total, byStatus, byLanguage, series: [{day, signups, unsubscribes}]}` |

A subscriber in a list is `{id, email, status, language, tags, sourcePage,
createdAt, updatedAt, confirmedAt, unsubscribedAt}`; the detail adds
`consentText, consentAt, confirmSentAt, sends: [{campaignId, subject, status,
attempts, error, claimedAt, sentAt}], suppression: {reason, source, count,
createdAt, updatedAt} | null`.

Errors: `400` (`invalid_status`, `invalid_language`, `invalid_tag(s)`,
`invalid_limit`, `invalid_cursor`, `invalid_body`, `field_not_editable`,
`invalid_days`), `404 not_found`.

**Status.** An admin cannot set a status. Unsubscribing is the only change,
and nobody but the subscriber can make a row `confirmed` — except an import
that states where the consent was given.

**Erasure.** `DELETE` removes the row and the person's `campaign_sends` in one
transaction and writes a suppression with reason `manual`, source `erasure`
and **no address** — only its SHA-256. Afterwards the address is in no table
in clear text, and an import cannot bring it back. A suppression that had
kept the address (a bounce) loses it.

**CSV export.** The same columns, order and safety as the `newsletter`
template's `?format=csv` (UTF-8 BOM, CRLF, formula cells prefixed with `'`,
`unsubscribe_url` per row pointing at `/api/newsletter/unsubscribe` on
`NEWSLETTER_SITE_URL`, the origin the mails link to; only while that is unset
or not `https://` on the request's origin), but suppressed addresses are left out, with the send engine's
fresh-consent rule — the file lists exactly who a campaign would mail. The
`newsletter` template's own export (`/api/newsletter/admin?format=csv`) does
not know the suppression list: mail from this export instead.

**Stats.** Counts only. The series covers `days` UTC days ending today and
reads the table as it is: an erased person is no longer a sign-up, and a
re-subscribed person keeps their first `created_at`.

## Campaigns

| Method + path | Body | Answer |
|---|---|---|
| `GET /api/campaigns?status=&cursor=&limit=` | — | `{items, nextCursor}`, newest first, bodies omitted; `limit` 1–100 (50); each item also has `clicks`, `hardBounces`, `complaints` (#469; the bounce counts as in `/stats`, `null` when nothing names a campaign) |
| `POST /api/campaigns` | any writable field | `201` the campaign (a `draft`) |
| `GET /api/campaigns/:id` | — | the campaign |
| `PATCH /api/campaigns/:id` | writable fields | the campaign; `409 not_draft` unless `draft` |
| `DELETE /api/campaigns/:id` | — | `204`; `409 not_deletable` unless `draft`/`cancelled` (its send records and click links go too) |
| `POST /api/campaigns/:id/duplicate` | — | `201` a new draft with the same content, sender, segment |
| `POST /api/campaigns/:id/preview` | `{language?}` (default `en`) | `{subject, html, text, headers, recipients: {total, byLanguage}}` |
| `POST /api/campaigns/:id/test` | `{to, language?}` | `{ok: true, transport}`; `429 test_limit`; `502 send_failed`; `503 no_site_url` / `no_transport` / `transport_unusable` |
| `POST /api/campaigns/:id/schedule` | `{at?}` (ISO 8601; omitted or past = now) | the campaign + `recipients` |
| `POST /api/campaigns/:id/unschedule` · `pause` · `resume` · `cancel` | — | the campaign; `409 invalid_transition` |

A campaign is `{id, subject, body, bodyFormat, textOverride, fromEmail,
fromName, segment, status, scheduledAt, startedAt, finishedAt, totalCount,
sentCount, failedCount, sourcePost, createdAt, updatedAt}`.

Writable fields: `subject` (one line, ≤ 250), `body` (≤ 256 KiB),
`bodyFormat` (`markdown` | `html`), `textOverride` (string or `null`; blank =
`null`), `fromEmail`, `fromName` (`null` = `NEWSLETTER_MAIL_FROM` /
`NEWSLETTER_MAIL_FROM_NAME`), `segment`
(`{status: "confirmed" | "pending", languages: [], tags: [], tagMode: "any" | "all"}`). Errors are
`{error, detail}`: `invalid_json`, `invalid_input`, `unknown_variable`,
`not_found`, and for test and schedule also `no_site_url` / `no_transport` /
`transport_unusable` (503), `no_sender`, `empty_subject`, `empty_body`,
`missing_unsubscribe`, `confirm_url_not_pending`, `missing_confirm_url`,
`empty_segment` (400). With `NEWSLETTER_IMAGES_REQUIRE`
set, schedule also answers `409 image_check_failed`, `409 campaign_changed`
and `503 image_rules_unusable` ([below](#requiring-images-to-pass)). With a
content rule set, schedule also answers `409 content_check_failed` and
`503 content_rules_invalid` ([below](#content-rules)), checked before the
image rules.

**States.** `draft → scheduled → sending → sent`, `sending ⇄ paused`,
`scheduled → draft` (unschedule), and `scheduled | sending | paused →
cancelled`. `sent` and `cancelled` are final; any other move is
`409 invalid_transition`. Every move is one guarded `UPDATE … WHERE status =
<from>`, so of two concurrent requests exactly one wins. Only a `draft` can
be edited. Resume only flips `paused → sending`; the engine picks the work up.

**Segment.** `status` is `confirmed` (the default) or `pending`; nothing
else is accepted, and a segment stored without it (every campaign before
1.9.18) is `confirmed`. A `pending` segment is a re-permission campaign
([below](#a-campaign-as-the-confirmation-mail)). `languages` match the stored value;
a bare language also matches its regions (`pt` → `pt`, `pt-BR`). `tags` match
whole tags only (`news` never matches `newsletter`); `any` = at least one,
`all` = every one.

**Variables.** `{{unsubscribe_url}}`, `{{confirm_url}}`, `{{language}}`,
`{{site_url}}`, in the subject, body and text override. Any other `{{…}}` is
refused when saving (`400 unknown_variable`), so it can never become an empty
string in a mail. `{{confirm_url}}` is saved in any draft but scheduled only
in a `pending` campaign (`400 confirm_url_not_pending` elsewhere).

**What a reader gets.** One renderer serves preview, test send and the real
send, so the preview is exactly the mail:

- the body, Markdown rendered and then — like an HTML body — passed through an
  allowlist sanitizer: only `p br hr h1–h6 strong b em i u s del sup sub small
  span div blockquote pre code ul ol li a img table thead tbody tr th td`;
  `script`, `style`, `iframe`, `form`, `svg`… are removed with their content;
  no `style`, `class` or `on*` attributes; links `https:` / `mailto:` only,
  images `https:` only (anything else is unwrapped or dropped);
- a plain-text part made from the same sanitized content (links as
  `text (url)`), unless `textOverride` is set;
- a footer with the unsubscribe link, in the reader's language (en, pl, hi,
  de, fr; others get en), appended to both parts always;
- a minimal layout: inline styles, system fonts, `lang` attribute, light and
  dark colours meeting WCAG 2.2 AA, no remote resources of its own;
- headers `List-Unsubscribe: <{site}/api/newsletter/unsubscribe?token=…>`,
  `List-Unsubscribe-Post: List-Unsubscribe=One-Click` (RFC 8058, handled by the
  `newsletter` template), `List-Id: <newsletter.{host}>`, `Precedence: bulk`.

Preview and test mails use a token no subscriber has, so trying their
unsubscribe link changes nothing.

**Markdown.** Supported: `#` headings, paragraphs (two trailing spaces or `\`
= line break), `>` quotes, one-level `-`/`*`/`+` and `1.` lists, fenced code,
`---` rules, `**strong**`, `*em*`/`_em_`, `~~strike~~`, `` `code` ``,
`[text](url "title")`, `![alt](url)`, `<https://…>` and bare `https://` links,
`\` escapes. Not supported: setext headings, indented code, nested lists,
tables, reference links. HTML inside Markdown is shown as text; set
`bodyFormat: "html"` to write HTML.

**Test sends** go through the configured transport, subject prefixed
`[TEST] `, at most 10 per hour for the whole worker (an attempt counts even if
the transport fails; a refusal before sending — no transport, unusable SMTP
settings — does not). The counter is one row in `settings`
(`campaign_test_sends`); the window opens with the first test send.

### A campaign as the confirmation mail

A campaign with `segment.status: "pending"` goes to pending subscribers only
(an import without proof of consent creates them). It is the confirmation
mail written as a newsletter: `{{confirm_url}}` is the reader's link to the
`newsletter` template's `GET /api/newsletter/confirm?token=…` on
`NEWSLETTER_SITE_URL`, built by the same function as the built-in
confirmation mail ([below](#confirmation-mail-for-pending-subscribers)).

- **The link is required.** Scheduling refuses a pending campaign whose
  rendered mail lacks the confirm link in the HTML part or in the text part
  (`400 missing_confirm_url`). A hand-written text version needs it too. A
  mail to unconfirmed addresses with no way to confirm has no purpose. The
  unsubscribe footer and `List-Unsubscribe` are added as in any campaign.
- **Preview and test send** render `{{confirm_url}}` with the preview token
  (as `{{unsubscribe_url}}`), so trying the link confirms nobody.
- **Sending** is the engine's, as for any campaign: suppressions, the send
  rate, the ledger, bounces, the breaker, pause and the per-campaign stats.
  The last check before each message wants `pending`: someone who confirmed
  or left meanwhile is `skipped` with `not_pending`. `confirm_sent_at` is
  set for each mail the transport accepted, as the built-in confirmation does
  (it also starts the 15-minute throttle of the single re-send). That is one
  extra D1 write per message, for pending campaigns only. The segment does
  not look at `confirm_sent_at`: a pending campaign mails every pending row
  it matches, and afterwards `POST /api/subscribers/confirmations` (which
  takes only rows never mailed) leaves the mailed rows alone.
- **Not counted as a click.** The confirm link carries the reader's token, so
  it is never rewritten for click counting or UTM tagging, like the
  unsubscribe link. Confirmations show up as subscribers moving from
  `pending` to `confirmed`.

## Send engine

| Method + path | Answer |
|---|---|
| `GET /api/engine/status` | `{campaigns: [Progress…], deadLetters: {count, lastAt}, uncertainTotal, rate: {perMinute, minute, used}, batchSize, staleMinutes, maxAttempts, queue}` — `campaigns` are those `sending` or `paused`; `uncertainTotal` counts uncertain sends across all campaigns, finished ones included |
| `GET /api/campaigns/:id/progress` | `Progress`; `404 not_found` |
| `GET /api/campaigns/:id/uncertain?limit=50&cursor=…` | `{items: [{subscriberId, email, claimedAt, safeResend}], nextCursor, transport, safeResend}` — `limit` 1–200 (`400 invalid_limit`); `email` is null for a subscriber erased since; `404 not_found` |
| `POST /api/campaigns/:id/uncertain/resend` | body `{ids?: string[]}` (1–1000; omitted = all) → `{resent, ranges, safeResend}`; `400 invalid_ids`; `404`; `409 not_resendable` (cancelled, or never started) |
| `POST /api/campaigns/:id/uncertain/dismiss` | body `{ids?: string[]}` → `{dismissed}` — the rows become `skipped` with `error: "dismissed"`; `400 invalid_ids`; `404` |

`Progress` is `{id, subject, status, total, sent, failed, skipped, claimed,
uncertain, remaining, error, startedAt, finishedAt}`: `total` is counted when
the campaign starts, `claimed` is being sent or waiting for a retry, `skipped`
left the list (or was suppressed, or was dismissed) before their turn,
`uncertain` was in flight when its consumer died ([SENDING.md](SENDING.md)),
`remaining = total − sent − failed − skipped − uncertain` (never below 0),
`error` is why the engine paused the campaign. All numbers come from the
tables; a queue cannot be asked what it holds.

## Campaign statistics

| Method | Path | Answer |
|---|---|---|
| `GET` | `/api/campaigns/:id/stats` | `{id, subject, status, recipients: {total, sent, failed, skipped, pending, uncertain}, bounces: {hard, soft, complaints, attribution: "exact" \| "none", detail}, unsubscribes: {count, windowDays, attribution: "time-window"}, clicks: {tracking, total, links: [{linkId, url, clicks}]}, timing: {scheduledAt, startedAt, finishedAt, durationSeconds}}`; 404 `not_found` |
| `GET` | `/api/stats/campaigns?limit=10&cursor=…&days=&group=` | `{items: [{id, subject, status, total, sent, failed, skipped, pending, uncertain, unsubscribes, clicks, bounces: {hard, soft, complaints}, startedAt, finishedAt, durationSeconds}], nextCursor, windowDays}` — started campaigns, newest first, `limit` 1–50 (400 `invalid_limit` / `invalid_cursor`); `days=30\|90\|365` keeps those started in the period (400 `invalid_days`); `group=subject` (400 `invalid_group` otherwise) answers one item per subject instead: `{subject, count, campaigns: [{id, status, startedAt, uncertain}], total, sent, failed, skipped, pending, uncertain, unsubscribes, clicks, bounces, firstStartedAt, lastStartedAt, links: [{linkId, url, clicks}]}` — the waves added up, links summed by link id, newest latest wave first; its cursor is `{lastStartedAt}~{subject as JSON}` |
| `GET` | `/api/stats/overview?days=30\|90\|365` | `{days, campaigns, sent, clicks: {tracking, total, rate, links: [{linkId, url, clicks, campaigns}], skipHosts}, bounces: {hard, hardRate, complaints, complaintRate}, tests: {configured, hard, complaints}, senderHealth: {days: 30, sent, bounce: {count, rate, limitPercent, level}, complaint: {…}, problem}}` (#469) — see below; 400 `invalid_days` |
| `GET` / `HEAD` | `/hooks/c/:campaign/:link` | public: 302 to the link's stored target (`GET` counts one click, `HEAD` does not); 404 for any pair not stored |

What these numbers mean, and what is deliberately not counted, is in the
README's "Statistics and privacy".

`/api/stats/overview` (#469): `campaigns` and `sent` are the campaigns
started in the period and their sent messages; `clicks` those campaigns'
clicks, `links` the 10 most clicked summed by link id (links to
`skipHosts` are never counted). `bounces` are the transports' hard-bounce
and complaint suppressions created in the period (sources `smtp`, `resend`,
`mailchannels`; one per address; not imports, not the admin), with
`NEWSLETTER_TEST_ADDRESSES` counted in `tests` instead. A rate is a ratio of
`sent` (`0.0157` = 1.57 %), `null` when nothing was sent. `senderHealth` is
the same over the last 30 days whatever `days` is; `limitPercent` is
`NEWSLETTER_BOUNCE_RATE_LIMIT` / `NEWSLETTER_COMPLAINT_RATE_LIMIT` (`null`
unset), `level` is `over` at or above it, `close` from 80 % of it, `ok`
below, `null` without a limit or a rate; `problem` says why a reporting
variable cannot be read (it is then ignored). Every read is an index range
bounded by the period (`idx_campaigns_started`, `idx_suppressions_created`,
schema version 10) or the `click_links` primary key.

## Campaign from a post

| Method + path | Body | Answer |
|---|---|---|
| `GET /api/feed/posts` | — | `{items: [{guid, title, link, summary, published, language, campaign}], nextCursor: null, feedUrl}` — up to 50, feed order (ssg: newest first); `campaign` = `{id, status}` of the newest campaign made from the post, else `null` |
| `POST /api/campaigns/from-post` | `{guid, confirm?}` | `201` the draft; `409 already_exists` `{id}` when a campaign was made from this post before, unless `confirm: true`; `404 post_not_found` |

The draft is subject = title, body = excerpt + link, segment language = the
post's language. It is never sent or scheduled by itself, and nothing happens
on publish.

- **The feed:** `NEWSLETTER_FEED_URL` — an absolute `https://` URL or a path
  on the site; unset = `/feed.xml` on `NEWSLETTER_SITE_URL`'s origin, which is
  where ssg's `feed: true` writes the Atom feed (a multilingual site has
  `/pl/feed.xml` etc. — point the variable at the one you want). RSS 2.0 and
  Atom are read; JSON Feed is not.
- **Fetch rules:** `https:` only; the host must be the site's or exactly the
  host of `NEWSLETTER_FEED_URL`; redirects are followed by hand (at most 3) and
  only to those hosts over `https:`; 10 s timeout; 2 MiB cap (read as a
  stream, cut off); an XML content type (`…xml`, `rss`, `atom`); the charset
  from the header or the XML declaration, decoded strictly. A feed that
  declares XML entities is refused (nothing is ever expanded). Any violation =
  `{error, detail}` and no draft: `no_feed_url`, `feed_not_https` (503),
  `feed_unavailable`, `feed_redirect`, `feed_content_type`, `feed_too_large`,
  `unsupported_charset`, `invalid_feed` (502).
- **The draft** goes through the same validation as `POST /api/campaigns`
  (`createDraft` in `src/campaign-crud.ts`): a title holding `{{…}}` is refused
  with `400 unknown_variable`, as a hand-written one would be. The excerpt
  (≤ 500 characters, HTML removed) and the title are Markdown-escaped, so a
  post's `*`, `[`, `{{` stay text. A title over 250 characters is shortened.
  `campaigns.source_post` holds the post's guid (RSS `<guid>` / Atom `<id>`,
  else the link).

## Confirmation mail for pending subscribers

An import without proof of consent leaves rows `pending`, and the `newsletter`
template mails a confirmation only at sign-up. These routes send it:

| Method + path | Body | Answer |
|---|---|---|
| `POST /api/subscribers/confirmations` | `{after?}` | `{sent, failed, skipped, failures: [{id, detail, temporary}], remaining, next}`; call again with `{after: next}` while `next` is not `null` |
| `POST /api/subscribers/:id/confirmation` | — | `{ok: true, transport}`; `404`; `409 not_pending` / `suppressed`; `429 confirm_throttled` with `retry-after`; `502 send_failed` |

- **The mail is the template's:** the same subject and text per language (en,
  pl, hi, de, fr by the subscriber's stored language; others get en), the
  link `{NEWSLETTER_SITE_URL}/api/newsletter/confirm?token=…`, sender
  `NEWSLETTER_MAIL_FROM` / `_NAME`. The strings are a copy in
  `src/confirm-strings.ts`; `test/confirm-copies.test.ts` fails when it drifts
  from the template's `_i18n.ts` (skipped, with a reason, when the template is
  not next to this directory).
- **Who:** the batch mails `pending` subscribers never mailed
  (`confirm_sent_at IS NULL`), in id order, at most `NEWSLETTER_CONFIRM_BATCH`
  (default 10, never more than the send rate) per call. Suppressed addresses
  are skipped. `next` moves past failed and skipped rows, so one bad address
  never blocks the rest; a fresh pass (no `after`) retries them. `remaining`
  counts what is left after `next`.
- **Bookkeeping:** `confirm_sent_at` is set only for a mail the transport
  accepted, and it starts the template's 15-minute re-send throttle, which the
  single re-send honours.
- **Rate:** both routes take from the send engine's per-minute budget
  (`send_rate`), so confirmations and campaigns together never exceed
  `NEWSLETTER_SEND_RATE`; with the minute used up the answer is
  `429 rate_limited` with `retry-after`. Unused budget is given back.
- Requires `NEWSLETTER_SITE_URL`, `NEWSLETTER_MAIL_FROM` and a usable
  transport: `503 no_site_url` / `no_sender` / `no_transport` /
  `transport_unusable` otherwise.

## Suppression list

| Method + path | Body → answer |
|---|---|
| `GET /api/suppressions` | `?reason=hard\|soft\|complaint\|manual&q=&cursor=&limit=` → `{items: [{emailHash, email, reason, count, source, createdAt, updatedAt}], nextCursor}`, newest change first; `q` matches kept addresses only (an erased one has none) |
| `POST /api/suppressions` | `{email, reason?: manual (default) \| hard \| complaint}` → `201 {suppression}`, `200` when it was already there (the stronger reason stays) |
| `DELETE /api/suppressions/:hash` | `204`; a `complaint` needs the body `{"confirm": true}`, else `409 confirm_required`; `404` |
| `POST /api/suppressions/import/preview` | a CSV (as the subscriber import: `text/csv` or `{"csv": "…"}`) → `{total, counts: {new, duplicate, existing, invalid}, sample, invalid}`; writes nothing |
| `POST /api/suppressions/import` | the same, written → plus `imported` |
| `GET /api/stats/suppressions` | `?days=30\|90\|365` → `{days, total, byReason, softCounting, series: [{day, hard, soft, complaint, manual}], tests: {total, byReason}}` (suppressions created per UTC day); the suppressions of `NEWSLETTER_TEST_ADDRESSES` (#469) are in `tests` only, not in `total`, `byReason` or `series` |
| `POST /hooks/resend` | Resend's webhook, signed → `{ok, applied, duplicate, ignored}` |
| `POST /hooks/mailchannels` | MailChannels' webhook, signed → the same |

With `NEWSLETTER_HOOK_FROM_DOMAINS` set, an event whose sender domain is not on
the list (or has no readable sender) is counted in `ignored` and changes
nothing; a value that is not a list of plain domains makes both hooks answer
`503 hook_misconfigured` after the signature check
([BOUNCES.md](BOUNCES.md#several-sites-on-one-provider-account)).

How the list fills itself, and how to register the webhooks:
[BOUNCES.md](BOUNCES.md).

## Campaign images

Only with the R2 binding `NEWSLETTER_ASSETS`; without it every route in the
first table answers `404 assets_disabled` (the pre-send check below works
without it). With a binding but no usable `https` base for image URLs the three
`/api/assets` routes answer `503 assets_misconfigured {detail}`; the public
`/hooks/a/:key` route does not check the base.
Behaviour and configuration: [README](../README.md#campaign-images).

| Method + path | Body → answer |
|---|---|
| `POST /api/assets` | the raw image as the body (JPEG, PNG or WebP, decided by its bytes) → `201 {key, url, type, bytes, width, height, metadata, createdAt}` (`key` = `<sha256 hex>.jpg\|png\|webp` of the stored bytes; `width`/`height` from the header or `null`; `metadata` = Exif/XMP present); `200` with the stored record for a file already stored; `400 empty_body`, `413 too_large` (over `NEWSLETTER_ASSETS_MAX_BYTES`), `415 unsupported_type` |
| `GET /api/assets` | `?cursor=&limit=` → `{items: [{…the record, inUse}], nextCursor}`, newest first; `limit` 1–200, default 50; `inUse` = some campaign's body or text version contains the key; `400 invalid_limit` / `invalid_cursor` |
| `DELETE /api/assets/:key` | `204` (the row and the R2 object); `409 asset_in_use` while any campaign, whatever its status, contains the key; `404 not_found` for a key that is not a stored name or has no row |
| `GET` / `HEAD` `/hooks/a/:key` | public: the image with its stored `content-type`, `cache-control: public, max-age=31536000, immutable`, `x-content-type-options: nosniff`, `etag`, and the same headers for `HEAD`; `304` on a matching `If-None-Match`; `404 not_found` for any name the store does not write or an object that is gone, `404 assets_disabled` without the binding; nothing about the request is read or stored |

With the optional Images binding `NEWSLETTER_IMAGES`, the upload answer also
carries `resize: {resized, maxWidth, original: {width, height, bytes}, error}`:
`resized` = the stored file is a copy capped at `maxWidth` pixels (same type;
`key`, `bytes`, `width`, `height` and `metadata` describe the stored copy);
`error` = `transform_failed` or `unexpected_output` when the original was
stored although it is wider, else `null`. Without the binding the field is
absent and the answer is the record alone.

Upload and delete record `asset.upload` / `asset.delete` in the audit trail.
All four work without the `subscribers` table.

### Pre-send image check

Works with the store on or off; needs `NEWSLETTER_SITE_URL`. By itself it
warns and nothing is stored; `NEWSLETTER_IMAGES_REQUIRE` makes chosen findings
refuse scheduling ([below](#requiring-images-to-pass)).

| Method + path | Answer |
|---|---|
| `GET /api/campaigns/:id/images` | `?language=` (default `en`) → `{items: [{url, alt, stored, probe, problems}], checked, skipped}`; `400 invalid_input` (`language` is not a language code) / `unknown_variable`, `404 not_found`, `503 no_site_url` |

- `items`: one per `<img>` of the mail rendered for `language`, in order.
  `alt` is `null` when missing; `stored` = the URL starts with the store's
  base (always `false` with the store off).
- `problems`: `not_stored` (store on with a usable address, image elsewhere), `no_alt` (missing or
  blank alt), `not_fluid` (#488: no width a phone can take: not `width="100%"`,
  not an inline `width:100%`, not a fixed width up to 300 px; `max-width` and
  `min-width` do not count), `unreachable` (the probe did not get `200` with an `image/*`
  type).
- `probe`: `null` when not probed, else `{via: "fetch" | "store", ok,
  status, contentType, error, agent}`; `status` is the last HTTP status seen
  (`null` without an answer); `contentType` is the last `content-type`
  header or `null`; `error` is `timeout`, `fetch_failed`, `not_https`,
  `too_many_redirects`, `not_image` or `null`; `ok` is `true` only for a
  `200` with an `image/*` type; `agent` names the proxy token whose request
  failed (`GoogleImageProxy`, `YahooMailProxy`) and is `null` when it
  passed. `via: "store"` (an image this worker serves, judged from the R2
  object) has `status` `200` or `404` (no object), `agent` `null`, and
  `fetch_failed` when R2 could not be read; it does not prove a proxy gets
  through the zone's bot rules.
- `checked` / `skipped`: distinct URLs probed / not probed (at most 8 per
  call).
- With `NEWSLETTER_IMAGES_REQUIRE` set (absent otherwise, so the unset answer
  is the 1.9.15 one): `rules` (the enforced rules), `rulesProblem` (why they
  cannot be applied, or `null`) and, per item, `blocking` — the problems that
  refuse scheduling, which can include `not_probed` (beyond the 8 probed
  images while `load` is enforced; `problems` never has it here). `blocking`
  is `[]` while `rulesProblem` is set: the configuration, not the image,
  stops scheduling then.

### Requiring images to pass

`NEWSLETTER_IMAGES_REQUIRE` = any of `alt` (refuses `no_alt`), `store`
(`not_stored`), `width` (`not_fluid`), `load` (`unreachable`, `not_probed`), separated by commas or
spaces, any case. It gates `POST /api/campaigns/:id/schedule` only; test
sends, draft saves, resume and the send engine are never gated (why:
[README](../README.md#requiring-images-to-pass)). The schedule route checks the
mail rendered in the campaign's first segment language (else `en`), as the
panel's check does, after every other validation and before the state moves.

| Answer | Body | When |
|---|---|---|
| `409 image_check_failed` | `{error, detail, items, rules}` — `items` in the shape of the check's items, only the failing images, each with only its enforced problems (`problems` = `blocking`); `rules` the enforced list | an image breaks an enforced rule; the campaign stays a draft, unchanged |
| `409 campaign_changed` | `{error, detail}` | the draft was saved while its images were checked; check and schedule again |
| `503 image_rules_unusable` | `{error, detail}` | an unknown word, or `store` while the store is off or has no usable address; every schedule is refused until it is fixed |

A network failure while probing (`timeout`, `fetch_failed`) refuses the
schedule like a failed image; trying again is the remedy.

## Content rules

`NEWSLETTER_BANNED_PHRASES`, `NEWSLETTER_BLOCKED_IMAGE_PATTERNS` and
`NEWSLETTER_UTM_STRICT` (#449), all off unless set. What each matches, and
what it does not: [README](../README.md#content-rules). A malformed
`NEWSLETTER_TRACK_SKIP_HOSTS` (#464, an entry that is not a plain host name)
is reported and refused here too: `503 content_rules_invalid` from both
routes below, its reason in `rules.problem`; links to a skipped host are
never a `utm_conflict` ([README](../README.md#links-sent-as-written)).

| Method + path | Answer |
|---|---|
| `GET /api/campaigns/:id/content-check` | `?language=` (default `en`) → `{findings, rules}`; read permission, changes nothing; with no rule set `{findings: [], rules}` without rendering; `400 invalid_input` / `unknown_variable`, `404 not_found`, `503 content_rules_invalid` / `no_site_url` |
| `POST /api/campaigns/:id/schedule` | runs the same check (in the segment's first language, else `en`) after the content checks and before the image rules: `409 {error: "content_check_failed", detail, findings}`, the campaign stays a draft; `503 {error: "content_rules_invalid", detail}` while the configuration cannot be honoured |

A finding is `{rule, where, value, …}`:

| `rule` | `where` | `value` | more |
|---|---|---|---|
| `banned_phrase` | `subject` \| `body` \| `text` | the phrase as configured | `match` (first occurrence as written in the mail), `count` |
| `blocked_image` | `body` | the image URL | `pattern` (the configured pattern it contains) |
| `utm_conflict` | `body` \| `text` | the link as written | `host` (the tagged host), `parameters` (its `utm_*` names as written) |

`rules` (also `GET /api/settings` → `contentRules`) is
`{active, bannedPhrases, blockedImagePatterns, utmStrict, problem}`: counts and
switches, never the phrase list. Saving, previews and test sends are never
gated; resume and re-sending uncertain sends are not either (the content was
checked when the campaign was scheduled and cannot be edited since).

## Sign-up path

The `newsletter` template on `NEWSLETTER_SITE_URL` renders these (`GET /api/newsletter/preview`, key `NEWSLETTER_PREVIEW_KEY` in both workers); nothing is read from or written to the subscribers table (#494).

| Method + path | Permission | Answer |
|---|---|---|
| `GET /api/signup-preview?lang=` | `newsletter:read` | `{language, languages, texts: {path, used, refused}, contrast, warnings, confirmOnOpen, doubleOptIn, imgSrc, checks: {confirmWithoutAsk, buttonMismatch: [{language, mail, page}]}, steps}` — `refused` and `contrast` are the template's log lines word for word, `warnings` every distinct line it would log on the path; each step is `{id, kind: "page", status}` or `{id, kind: "mail", sent, subject?, html?}` (`html`: whether the mail has an HTML part), in the order `confirmMail`, `confirmAsk`, `confirmed`, `welcomeMail`, `unsubscribeAsk`, `unsubscribed`, `invalidLink`; `400 invalid_input` / the template's `invalid_language {detail}`; `502 preview_missing`, `preview_key_mismatch`, `preview_failed`, `site_unreachable {detail}`; `503 no_site_url`, `no_preview_key` |
| `GET /api/signup-preview/frame?lang=&step=&scheme=light\|dark` | `newsletter:read` | the step as `text/html`, with the page's own Content-Security-Policy (`frame-ancestors 'self'`, the site's origin added where `img-src` says `'self'`) or, for a mail, `default-src 'none'; style-src 'unsafe-inline'; img-src https: data:; …`; `X-Frame-Options: SAMEORIGIN`; the `prefers-color-scheme` queries of its style elements decided by `scheme`; a plain-text mail as a `<pre>` document; `400 invalid_input`, `404 not_found` / `not_sent`, and the errors above |
| `POST /api/signup-preview/test {language?, to?}` | `newsletter:send` | `{ok, to, sent: ["confirmMail", "welcomeMail"?], transport}` — the mails as the preview shows them, `[TEST] ` in the subject; `to` is the signed-in account's address in `auth` mode, else the body's; `400 invalid_to` / `invalid_input`; `429 test_limit` (one of the ten test sends an hour); `502 send_failed {detail, temporary, sent}`; `503` as the confirmation routes; audit `signup.test` |

Both reads work without the `subscribers` table.

## Settings

| Method + path | Answer |
|---|---|
| `GET /api/settings` | `{transport, transportProblem, sender: {email, name}, siteUrl, siteUrlValid, keys: {resend, mailchannels}, smtp: {host, port, user, passwordSet, helo} \| null, engine: {rate, batchSize, staleMinutes, maxAttempts, queue, deadLetterQueue}, clicks: {tracking, unsubscribeWindowDays, skipHosts, skipHostsProblem}, utm: {enabled, source, hosts}, bounces: {softLimit}, reporting: {bounceRateLimit, complaintRateLimit, testAddresses, problem}, webhooks: {resend, mailchannels, fromDomains, fromDomainsProblem}, assets: {enabled, baseUrl, maxBytes, maxWidth, problem}, imageRules: {rules, problem}, contentRules: {active, bannedPhrases, blockedImagePatterns, utmStrict, problem}, feedUrl, confirmBatch, importMaxRows, auth, base, schemaVersion, webhookActivity}` — secrets only as booleans; `webhookActivity` as in `/api/health`; `transportProblem` says why the configured transport can never send (SMTP on port 25, a port that is not a number, a user without a password, a bad EHLO name), else `null`; `imageRules` is `NEWSLETTER_IMAGES_REQUIRE` read: the enforced rules (`[]` when unset) and why they cannot be applied, else `null`; `contentRules` is the content rules read ([above](#content-rules)); `clicks.skipHosts` is `NEWSLETTER_TRACK_SKIP_HOSTS` read, lower-cased (`[]` when unset), and `clicks.skipHostsProblem` why an entry is not a plain host name (scheduling then answers `503 content_rules_invalid`), else `null`; `webhooks.fromDomains` is `NEWSLETTER_HOOK_FROM_DOMAINS` read, lower-cased (`[]` when unset), and `webhooks.fromDomainsProblem` why it cannot be applied (both hooks then answer `503`), else `null`; `reporting` (#469) is `NEWSLETTER_BOUNCE_RATE_LIMIT` / `NEWSLETTER_COMPLAINT_RATE_LIMIT` in percent (`null` unset or unreadable) and `NEWSLETTER_TEST_ADDRESSES` lower-cased, `reporting.problem` why a value cannot be read — it is ignored, sending never depends on it |
| `POST /api/settings/smtp-test` | opens a session with the configured SMTP server exactly as a send would (greeting, EHLO, STARTTLS, AUTH) and closes it without sending: `{ok, transport, stage, tls: "implicit" \| "starttls", authenticated, reply, detail?}` — `reply` is what the *server* said (the client's lines, AUTH included, are never recorded); `409 not_smtp` for an HTTP provider or no transport; `503 transport_unusable` for settings that can never work (no test-send budget used); counts against the 10 test sends per hour (`429 test_limit`) |

Both work without the `subscribers` table. The panel never asks for, stores
or shows the SMTP password: it is a `wrangler secret`.

## Who is calling, and the audit trail

| Method + path | Permission | Answer |
|---|---|---|
| `GET /api/me` | a session | `{mode: "password" \| "access" \| "auth", user: {id, email} \| null, permissions: "all" \| ["newsletter:…"], loginUrl?, logoutUrl?, refreshUrl?}` — the last three in `auth` mode only; `permissions` lists this module's permissions the token grants, wildcards expanded |
| `GET /api/audit?actor=&action=&cursor=&limit=` | `newsletter:settings` | `{items: [{id, at, mode, actor: {id, email} \| null, action, target, status}], nextCursor}`, newest first; `actor` matches an account id or address, or `password` / `access`; `action` exactly; `400 invalid_limit` / `invalid_cursor` |

Both work without the `subscribers` table. Which action each route records,
and why a target is never an address: [ACCESS.md](ACCESS.md#the-audit-trail).
