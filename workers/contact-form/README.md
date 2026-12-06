# contact-form worker

A Cloudflare Pages Function that receives a contact / job-application form,
verifies a Turnstile token and sends the message by email through Cloudflare
Email Routing (via the [`contact-mailer`](../contact-mailer/README.md) Worker),
Resend or the MailChannels Email API. No npm dependencies; `ssg --deploy cloudflare`
publishes the `functions/` tree through `wrangler pages deploy`.

## Config

Add to your `.ssg.yaml`:

```yaml
worker:
  dir: workers/contact-form
  mode: functions
  routes_include:
    - /api/*
```

## Files

```text
workers/contact-form/
├── functions/api/contact.ts   POST /api/contact: form → Turnstile → mail
├── functions/api/_mail.ts     MAILER / Resend / MailChannels delivery (not routed)
├── wrangler.snippet.toml      secret list for `ssg new wrangler`
└── test/                      node --test suite
```

## Secrets

```sh
wrangler pages secret put CONTACT_TURNSTILE_SECRET
# one mail provider is required — the MAILER binding (below), or:
wrangler pages secret put CONTACT_TO
wrangler pages secret put CONTACT_FROM
wrangler pages secret put CONTACT_RESEND_API_KEY        # Resend
wrangler pages secret put CONTACT_MAILCHANNELS_API_KEY  # or MailChannels
```

| Secret | Required | Purpose |
|---|---|---|
| `CONTACT_TURNSTILE_SECRET` | yes | Turnstile secret for this form (falls back to `TURNSTILE_SECRET`) |
| `MAILER` | — | service binding (not a secret) to the [`contact-mailer`](../contact-mailer/README.md) Worker, which sends through Cloudflare Email Routing |
| `CONTACT_TO` | without `MAILER` | inbox the messages go to |
| `CONTACT_FROM` | without `MAILER` | sender address, verified with your mail provider |
| `CONTACT_RESEND_API_KEY` | without `MAILER`, one of the two | send through [Resend](https://resend.com) |
| `CONTACT_MAILCHANNELS_API_KEY` | without `MAILER`, one of the two | send through the MailChannels Email API (`X-Api-Key` header) |
| `RESEND_API_KEY` | no | legacy Resend key, read only when neither prefixed key is set |

### Providers and their order

The first provider configured is used; a refused message is not retried
through the next one:

1. **`MAILER`** — a service binding to the `contact-mailer` Worker, which sends
   through Cloudflare Email Routing to one verified address (#501). It holds
   the sender and recipient itself, so `CONTACT_TO` and `CONTACT_FROM` are not
   needed. Pages Functions cannot declare a `send_email` binding, which is why
   the sending happens in that separate Worker. Bind it in the Pages project's
   `wrangler.toml` (the `wrangler.snippet.toml` carries the block commented
   out), after deploying the mailer — see
   [its README](../contact-mailer/README.md#setup):

   ```toml
   [[services]]
   binding = "MAILER"
   service = "ssg-contact-mailer"
   ```

2. **`CONTACT_RESEND_API_KEY`** — Resend.
3. **`CONTACT_MAILCHANNELS_API_KEY`** — the MailChannels Email API. Keyless
   sending through MailChannels for Cloudflare Workers is no longer available
   (it ended in 2024), so this key is required for this provider; a project set
   up from older notes without it has no provider.
4. **`RESEND_API_KEY`** — the legacy Resend key.

With no provider at all, or (without `MAILER`) no `CONTACT_TO` /
`CONTACT_FROM`, the form answers `503 {"error":"contact form mail not
configured: …"}` and logs `contact form: mail not configured: …` with the
reason — before the Turnstile check, so a visitor's token is never spent on a
form that cannot send. A provider error, including an error answer from
`contact-mailer`, answers `502 {"error":"send failed"}` and logs the status.

### Who receives the visitor's data

The visitor's name, email address and message go to the provider in use: with
`MAILER`, to Cloudflare Email Routing (and from there to the destination
mailbox's provider); with a key, to Resend or MailChannels, which deliver to
`CONTACT_TO`. The form itself stores nothing.

Upgrading: the unprefixed `RESEND_API_KEY` used to do nothing (the Resend path
shipped commented out). It is now honoured as a Resend fallback, so a project
that already set it starts sending through Resend. Prefer
`CONTACT_RESEND_API_KEY`; the shared name is read last, so a `RESEND_API_KEY`
meant for another worker never overrides this form's MailChannels key.

`CONTACT_TURNSTILE_SECRET` is this form's own Turnstile secret. When it is
unset the form falls back to the shared `TURNSTILE_SECRET`, so a project set up
before the prefix existed keeps working unchanged. Prefer the prefixed name:
every worker in one Pages project sees the same environment, and an unprefixed
secret meant for one template is read by all of them — see
[docs/WORKERS-SECRETS.md](https://github.com/spagu/ssg/blob/main/docs/WORKERS-SECRETS.md#one-project-one-environment-prefix-your-secrets).

## Front-end

Post a `multipart/form-data` body to `/api/contact` with `name`, `email`,
`message` and the Turnstile-injected `cf-turnstile-response` field.

## Tests

From the repository root (Node 23.6+ strips the TypeScript types itself):

```sh
node --import ./workers/contact-form/test/resolve.mjs --test --experimental-test-coverage 'workers/contact-form/test/*.test.ts'
```

## Module manifest

`module.json` describes this template as a module (see [docs/WORKER-MODULES.md](../../docs/WORKER-MODULES.md)): its name and description in five languages, and how to switch it off. It is a description only — no secrets, no configuration.

There is no admin surface to put a manifest endpoint behind, so the template ships the file only; the build reads it into the module registry when the site has the [`core`](../core/README.md) worker.
