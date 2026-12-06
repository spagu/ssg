# contact-mailer worker

A small standalone Cloudflare Worker that sends the [`contact-form`](../contact-form/README.md)
worker's messages through **Cloudflare Email Routing** (the `send_email`
binding) to one verified address (#501). It needs no mail API account or key.
No npm dependencies.

Pages Functions cannot declare a `send_email` binding, but they can call a
Worker through a service binding. So the form hands each message to this Worker,
and this Worker holds the `EMAIL` binding:

```text
Pages Function /api/contact --(service binding MAILER)--> contact-mailer --(send_email)--> verified destination
```

`workers_dev = false` and `preview_urls = false` in its `wrangler.toml`: the
Worker has no public URL, so the service binding is the only way in.

## Files

```text
workers/contact-mailer/
├── wrangler.toml      the Worker's own config: EMAIL binding, MAIL_FROM, MAIL_TO
├── module.json        module manifest (docs/WORKER-MODULES.md)
├── src/index.ts       entry point: wraps the raw message in an EmailMessage
├── src/handler.ts     POST handling: method, size and input checks, JSON errors
├── src/mime.ts        the raw RFC 5322 message (pure function)
├── src/address.ts     mail address checks
└── test/              node --test suite
```

## Setup

The order matters: the Pages project's deploy fails while its `MAILER` binding
names a Worker that does not exist yet.

1. **Email Routing** — in the Cloudflare dashboard, enable Email Routing on the
   zone (the site's domain), then add the inbox that should receive the
   messages as a **destination address** and confirm it from the verification
   mail.
2. **`wrangler.toml`** of this Worker — replace the placeholders:
   - `destination_address` and `MAIL_TO`: the verified address (both the same);
   - `MAIL_FROM`: any address on the zone's own domain, for example
     `contact@example.com`. The local part does not need a mailbox.
3. **Deploy this Worker first**, from its directory:

   ```sh
   cd workers/contact-mailer
   npx wrangler deploy
   ```

4. **Bind it in the Pages project.** In the site's `wrangler.toml` (the one
   `ssg new wrangler` writes; the `contact-form` snippet carries this block
   commented out):

   ```toml
   [[services]]
   binding = "MAILER"
   service = "ssg-contact-mailer"
   ```

   then deploy the site. With `MAILER` bound, the form uses it before any mail
   API key, and `CONTACT_TO` / `CONTACT_FROM` are not needed.

There are no secrets to set.

## Request

The form sends one request per message; you do not call this Worker yourself.

```http
POST / HTTP/1.1
content-type: application/json

{"subject": "Contact form: Ann", "text": "From: Ann <ann@example.com>\n\nHello", "replyTo": {"email": "ann@example.com", "name": "Ann"}}
```

| Status | Body | When |
|---|---|---|
| `200` | `{"ok":true}` | handed to Email Routing |
| `400` | `{"error":"…"}` | not JSON, not an object, `subject` (1–300 characters) or `text` (1–32768) missing or too long, `replyTo` not `{email, name}` or a name over 200 characters |
| `405` | `{"error":"method not allowed"}` | anything but `POST` (with `Allow: POST`) |
| `413` | `{"error":"request body too large"}` | body over 64 KiB |
| `500` | `{"error":"mailer not configured"}` | `MAIL_FROM` or `MAIL_TO` unset, still a placeholder or not a plain address, or no `EMAIL` binding; the log names which |
| `500` | `{"error":"send failed"}` | Email Routing refused the message; the reason is in the log only |

A `replyTo` whose address is not a plain valid address is not an error: the
message is sent without a `Reply-To` header.

## The message

`src/mime.ts` writes one `text/plain` part:

- `From` (`MAIL_FROM`), `To` (`MAIL_TO`), and `Reply-To` with the visitor's
  name and address — so replying in the inbox answers the visitor;
- `Subject` and display names as RFC 2047 encoded words when they are not plain
  ASCII;
- `Date`, a `Message-ID` on `MAIL_FROM`'s domain (Email Routing refuses mail
  without one), `MIME-Version: 1.0`,
  `Content-Type: text/plain; charset=utf-8`;
- the body as base64, wrapped at 76 characters, with CRLF line endings
  throughout.

CR, LF and other control characters are removed from every header value, so a
visitor's subject, name or address can never add a header of its own (header
injection).

## Limits

- **One recipient: a verified destination.** Email Routing sends only to
  addresses verified on the account, and `destination_address` pins this
  Worker to one of them. Mail to arbitrary recipients is not possible.
- **The sender is on the zone's domain.** `MAIL_FROM` must use the domain
  Email Routing is enabled on.
- Email Routing's own sending limits apply; see Cloudflare's Email Routing
  documentation.

## Privacy

What goes where when the form uses this Worker:

- The visitor's name, email address and message pass from the Pages Function
  to this Worker and to Email Routing — all three run on Cloudflare — and are
  delivered to the destination mailbox, whose mail provider then holds them.
- No other mail service receives them: with `MAILER` bound, the form does not
  call any mail API.
- The template stores nothing. Its log lines name a configuration problem or
  a refused send; they do not contain the message.

Describe these recipients in the site's privacy policy as they apply to your
setup.

## Tests

From the repository root (Node 23.6+ strips the TypeScript types itself):

```sh
node --import ./workers/contact-mailer/test/resolve.mjs --test --experimental-test-coverage 'workers/contact-mailer/test/*.test.ts'
```

`test/resolve.mjs` maps `cloudflare:email`, which exists only in the Workers
runtime, to a stand-in. The suite is part of `make test-workers`.

## Module manifest

`module.json` describes this template as a module (`kind: worker`, no panel, no
endpoints). It is a description only — no secrets, no configuration.

## Switching it off

Remove the `[[services]]` `MAILER` block from the Pages project and deploy the
site; the form then uses a mail API key if one is set, or answers `503`. Then
delete the Worker with `npx wrangler delete` in this directory.
