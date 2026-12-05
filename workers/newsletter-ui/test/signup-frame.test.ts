// #494: each step of the sign-up path as its own document for a sandboxed
// frame — the page's own policy (framed by the panel only), the scheme decided
// in the copy shown, a plain-text mail shown as text.
import { test } from "node:test";
import assert from "node:assert/strict";
import { handleFetch } from "../src/app.ts";
import { CSP } from "../src/lib.ts";
import { MAIL_CSP, forceScheme, frameOf, framedPolicy, textDocument } from "../src/signup-frame.ts";
import type { Step } from "../src/signup-source.ts";
import { PASSWORD, fakeCtx, makeEnv, req } from "./fakes.ts";
import { KEY, PAGE_CSP, PREVIEW, SITE, withSite } from "./signup-fixtures.ts";

const B = "/newsletter-admin";
const env = (over: Record<string, unknown> = {}) => makeEnv({ NEWSLETTER_SITE_URL: SITE, NEWSLETTER_PREVIEW_KEY: KEY, ...over });
const frame = (query: string, e = env()) => handleFetch(req(`${B}/api/signup-preview/frame${query}`, { auth: PASSWORD }), e as never, fakeCtx() as never);

test("forceScheme: the scheme queries in style elements are decided; nothing else changes", () => {
  const html = '<style>a{x}@media (prefers-color-scheme:dark){b{y}}@media screen and ( Prefers-Color-Scheme : LIGHT ){c{z}}</style><p>(prefers-color-scheme:dark)</p><STYLE media="all">@media (prefers-color-scheme: dark){d{w}}</STYLE>';
  assert.equal(
    forceScheme(html, "dark"),
    '<style>a{x}@media (min-width:0px){b{y}}@media screen and (max-width:0px){c{z}}</style><p>(prefers-color-scheme:dark)</p><STYLE media="all">@media (min-width:0px){d{w}}</STYLE>',
  );
  assert.equal(
    forceScheme(html, "light"),
    '<style>a{x}@media (max-width:0px){b{y}}@media screen and (min-width:0px){c{z}}</style><p>(prefers-color-scheme:dark)</p><STYLE media="all">@media (max-width:0px){d{w}}</STYLE>',
  );
});

test("framedPolicy: the page's own policy, framed by the panel, 'self' images also from the site", () => {
  assert.equal(
    framedPolicy(PAGE_CSP, SITE),
    "default-src 'none'; style-src 'unsafe-inline'; img-src 'self' https://example.com; form-action 'self'; base-uri 'none'; frame-ancestors 'self'",
  );
  assert.equal(framedPolicy("default-src 'none'; img-src https://img.example.com;", SITE), "default-src 'none'; img-src https://img.example.com; frame-ancestors 'self'");
  assert.doesNotMatch(framedPolicy(PAGE_CSP, SITE), /script-src/);
});

test("textDocument: the plain-text part, escaped, in both schemes", () => {
  const doc = textDocument("pl", "A <b> & c", "line <1>\nline 2");
  assert.match(doc, /<html lang="pl">/);
  assert.match(doc, /<title>A &lt;b&gt; &amp; c<\/title>/);
  assert.match(doc, /<pre>line &lt;1&gt;\nline 2<\/pre>/);
  assert.match(forceScheme(doc, "dark"), /@media \(min-width:0px\)\{body\{background:#202124;color:#e8eaed\}\}/);
});

test("frameOf: a page, an HTML mail, a text-only mail, a mail not sent", () => {
  const [mail, ask, , welcome] = PREVIEW.steps as Step[];
  const page = frameOf(ask, "dark", "pl", SITE)!;
  assert.match(page.html, /@media \(min-width:0px\)/);
  assert.match(page.csp, /frame-ancestors 'self'$/);
  const html = frameOf(mail, "light", "pl", SITE)!;
  assert.equal(html.csp, MAIL_CSP);
  assert.match(html.html, /@media \(max-width:0px\)/);
  assert.match(frameOf(welcome, "light", "pl", SITE)!.html, /<pre>Dzień dobry<\/pre>/);
  assert.equal(frameOf({ id: "welcomeMail", kind: "mail", sent: false }, "light", "pl", SITE), null);
});

test("frame route: the step's document with its own policy, framed by the panel only", async () => {
  await withSite(async (_, calls) => {
    const res = await frame("?lang=pl&step=confirmAsk&scheme=dark");
    assert.equal(res.status, 200);
    assert.equal(res.headers.get("content-type"), "text/html; charset=utf-8");
    assert.equal(res.headers.get("content-security-policy"), framedPolicy(PAGE_CSP, SITE));
    assert.equal(res.headers.get("x-frame-options"), "SAMEORIGIN");
    assert.equal(res.headers.get("cache-control"), "no-store");
    assert.match(await res.text(), /<button>Potwierdź<\/button>/);
    assert.equal(calls[0].url, `${SITE}/api/newsletter/preview?lang=pl`);
    const mail = await frame("?step=confirmMail&scheme=light");
    assert.equal(mail.headers.get("content-security-policy"), MAIL_CSP);
  });
});

test("frame route: refusals are JSON the frame may show", async () => {
  await withSite(async () => {
    const cases: [string, number, string][] = [
      ["?step=confirmAsk&scheme=sepia", 400, "invalid_input"],
      ["?step=confirmAsk", 400, "invalid_input"],
      ["?step=nope&scheme=light", 404, "not_found"],
    ];
    for (const [q, status, error] of cases) {
      const res = await frame(q);
      assert.deepEqual([res.status, (await res.json()).error], [status, error], q);
      assert.equal(res.headers.get("content-security-policy"), CSP.replace("frame-ancestors 'none'", "frame-ancestors 'self'"));
      assert.equal(res.headers.get("x-frame-options"), "SAMEORIGIN");
    }
  });
  await withSite(async () => {
    const res = await frame("?step=welcomeMail&scheme=light");
    assert.deepEqual([res.status, (await res.json()).error], [404, "not_sent"]);
  }, { ...PREVIEW, steps: PREVIEW.steps.map((s) => (s.id === "welcomeMail" ? { id: s.id, kind: "mail", sent: false } : s)) });
  const noKey = await frame("?step=confirmAsk&scheme=light", env({ NEWSLETTER_PREVIEW_KEY: undefined }));
  assert.deepEqual([noKey.status, (await noKey.json()).error], [503, "no_preview_key"]);
});

test("a framed route without a policy of its own gets the panel's, framed by the panel", async () => {
  const route = { method: "GET", path: "/api/x", handler: () => new Response("<p>x</p>"), needsSubscribers: false, permission: "newsletter:read", framed: true };
  const res = await handleFetch(req(`${B}/api/x`, { auth: PASSWORD }), env() as never, fakeCtx() as never, [route]);
  assert.equal(res.headers.get("content-security-policy"), CSP.replace("frame-ancestors 'none'", "frame-ancestors 'self'"));
});
