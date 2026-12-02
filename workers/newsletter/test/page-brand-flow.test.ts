// The template's pages with the site's own look and texts (#475), through the
// real handlers on a real SQLite D1: the confirm ask page, the unsubscribe
// pages, the invalid-link, not-configured and form-error pages. Run from the
// repository root:
//   node --import ./workers/newsletter/test/resolve.mjs --test 'workers/newsletter/test/*.test.ts'
import { test } from "node:test";
import assert from "node:assert/strict";
import { loadHandlers, withWorld } from "./compat-harness.ts";
import type { Handlers, World } from "./compat-harness.ts";
import { STRINGS } from "../functions/api/newsletter/_i18n.ts";
import { PATH, assets } from "./templates-fixtures.ts";
import { PAGES } from "./brand-fixtures.ts";

const h: Handlers = await loadHandlers(new URL("../functions/api/newsletter/", import.meta.url).href);
type Fn = Handlers["confirm"]["onRequestGet"];
const SIGNUP = { email: "reader@example.com", consent: true, consent_text: "Send me the newsletter", token: "tok", language: "pl" };
const BRANDED = /--bg:#fff8e1;[^<]*<\/style>[\s\S]*<main>\n<svg role="img" aria-label="Example"><\/svg>\n<h1>/;
const FORM = { "content-type": "application/x-www-form-urlencoded" };

// html runs a handler and returns the whole page, which the harness's summary
// does not keep.
async function html(w: World, handler: Fn, path: string, init: RequestInit = {}, env: Record<string, unknown> = {}) {
  const pending: Promise<unknown>[] = [];
  const res = await handler({ request: new Request(`https://example.com${path}`, init), env: { ...w.env, ...env }, waitUntil: (p) => void pending.push(p) });
  await Promise.all(pending);
  return { status: res.status, body: await res.text() };
}

async function setUp(w: World, file: unknown = PAGES) {
  const a = assets({ [PATH]: JSON.stringify(file) });
  // A mail transport: without one a sign-up is confirmed at once (single opt-in).
  Object.assign(w.env, { ASSETS: a, NEWSLETTER_MAIL_TEMPLATES: PATH, NEWSLETTER_MAIL_FROM: "news@example.com", NEWSLETTER_RESEND_API_KEY: "re_key" });
  await w.call(h.signup.onRequestPost, "sign-up", { method: "POST", path: "/api/newsletter", headers: { "content-type": "application/json" }, body: JSON.stringify(SIGNUP) });
  return { assets: a, token: w.tokenOf("reader@example.com") };
}

test("confirm: the ask page carries the site's texts and look; so do the result and the invalid-link page", async () => {
  await withWorld(async (w) => {
    const { token } = await setUp(w);
    const url = `/api/newsletter/confirm?token=${token}`;
    const ask = await html(w, h.confirm.onRequestGet, url);
    assert.equal(ask.status, 200);
    assert.match(ask.body, BRANDED);
    assert.match(ask.body, /<title>Jeszcze jedno kliknięcie<\/title>/);
    assert.match(ask.body, /<h1>Jeszcze jedno kliknięcie<\/h1>\n<p>Potwierdź, a w piątek przyjdzie pierwszy list\.<\/p>\n<form method="post" action="[^"]+"><button type="submit">Tak, chcę listy<\/button>/);

    // No "confirmed" texts in this file: the built-in ones, in the site's look.
    const done = await html(w, h.confirm.onRequestPost, url, { method: "POST" });
    assert.match(done.body, BRANDED);
    assert.match(done.body, new RegExp(`<h1>${STRINGS.pl.confirmTitle}</h1>\n<p>${STRINGS.pl.confirmDone}</p>`));
    assert.match((await html(w, h.confirm.onRequestGet, url)).body, BRANDED);

    for (const handler of [h.confirm.onRequestGet, h.confirm.onRequestPost]) {
      const invalid = await html(w, handler, "/api/newsletter/confirm?token=nope", { method: handler === h.confirm.onRequestGet ? "GET" : "POST" });
      assert.equal(invalid.status, 404);
      assert.match(invalid.body, BRANDED);
      const off = await html(w, handler, url, { method: handler === h.confirm.onRequestGet ? "GET" : "POST" }, { NEWSLETTER_DB: undefined });
      assert.equal(off.status, 503);
      assert.match(off.body, BRANDED);
    }
    assert.deepEqual(w.logs, []);
  });
});

test("unsubscribe: ask, done and already-done pages carry the site's texts and look", async () => {
  await withWorld(async (w) => {
    const { assets: a, token } = await setUp(w);
    const url = `/api/newsletter/unsubscribe?token=${token}`;
    const ask = await html(w, h.unsubscribe.onRequestGet, url);
    assert.match(ask.body, BRANDED);
    assert.match(ask.body, /<h1>Na pewno\?<\/h1>\n<p>Szkoda, że odchodzisz\.<\/p>\n<form method="post" action="[^"]+"><button type="submit">Wypisz mnie z Example<\/button>/);

    const done = await html(w, h.unsubscribe.onRequestPost, url, { method: "POST" });
    assert.equal(done.status, 200);
    assert.match(done.body, BRANDED);
    assert.match(done.body, /<h1>Do zobaczenia<\/h1>\n<p>Nie wyślemy już nic więcej\.<\/p>/);
    assert.match((await html(w, h.unsubscribe.onRequestGet, url)).body, /<h1>Do zobaczenia<\/h1>/);

    const invalidGet = await html(w, h.unsubscribe.onRequestGet, "/api/newsletter/unsubscribe?token=nope");
    const invalidPost = await html(w, h.unsubscribe.onRequestPost, "/api/newsletter/unsubscribe?token=nope", { method: "POST" });
    for (const invalid of [invalidGet, invalidPost]) {
      assert.equal(invalid.status, 404);
      assert.match(invalid.body, BRANDED);
    }
    const off = await html(w, h.unsubscribe.onRequestGet, url, {}, { NEWSLETTER_DB: undefined });
    assert.equal(off.status, 503);
    assert.match(off.body, BRANDED);

    // One-click (RFC 8058) has no page: the file is not read for it.
    const before = a.fetched.length;
    const oneClick = await html(w, h.unsubscribe.onRequestPost, url, { method: "POST", headers: FORM, body: "List-Unsubscribe=One-Click" });
    assert.deepEqual(oneClick, { status: 200, body: "unsubscribed" });
    assert.equal(a.fetched.length, before);
  });
});

test("the error page of a plain form post is in the site's look; a JSON error reads no file", async () => {
  await withWorld(async (w) => {
    const { assets: a } = await setUp(w);
    const page = await html(w, h.signup.onRequestPost, "/api/newsletter", { method: "POST", headers: FORM, body: "email=nope&language=pl" });
    assert.equal(page.status, 422);
    assert.match(page.body, BRANDED);
    assert.match(page.body, new RegExp(`<h1>${STRINGS.pl.errorTitle}</h1>`));

    const before = a.fetched.length;
    const json = await html(w, h.signup.onRequestPost, "/api/newsletter", { method: "POST", headers: { "content-type": "application/json" }, body: '{"email":"nope"}' });
    assert.deepEqual(json, { status: 422, body: '{"error":"invalid_email"}' });
    assert.equal(a.fetched.length, before);
  });
});

test("a file without the new keys: every page is the built-in one", async () => {
  await withWorld(async (w) => {
    const { token } = await setUp(w, { pl: { confirmed: { title: "Jesteś z nami" } } });
    const ask = await html(w, h.confirm.onRequestGet, `/api/newsletter/confirm?token=${token}`);
    assert.match(ask.body, new RegExp(`<main>\n<h1>${STRINGS.pl.confirmTitle}</h1>\n<p>${STRINGS.pl.confirmAsk}</p>`));
    assert.match(ask.body, new RegExp(`<button type="submit">${STRINGS.pl.confirmButton}</button>`));
    assert.doesNotMatch(ask.body, /--heading|font-family/);
    const unsub = await html(w, h.unsubscribe.onRequestGet, `/api/newsletter/unsubscribe?token=${token}`);
    assert.match(unsub.body, new RegExp(`<main>\n<h1>${STRINGS.pl.unsubTitle}</h1>\n<p>${STRINGS.pl.unsubAsk.replace("?", "\\?")}</p>`));
  });
});

test("NEWSLETTER_CONFIRM_ON_OPEN=script: the ask page posts itself, the GET still changes nothing", async () => {
  await withWorld(async (w) => {
    const { token } = await setUp(w);
    const url = `/api/newsletter/confirm?token=${token}`;
    const ask = await html(w, h.confirm.onRequestGet, url, {}, { NEWSLETTER_CONFIRM_ON_OPEN: " Script " });
    assert.match(ask.body, /<form method="post" id="nl-act" action="[^"]+">[\s\S]*<script>[^<]+<\/script>/);
    assert.match(ask.body, /<button type="submit">Tak, chcę listy<\/button>/);
    assert.equal(w.rows()[0].status, "pending");

    // Other pages of the same deployment carry no script: only the ask page does.
    const invalid = await html(w, h.confirm.onRequestGet, "/api/newsletter/confirm?token=nope", {}, { NEWSLETTER_CONFIRM_ON_OPEN: "script" });
    assert.doesNotMatch(invalid.body, /<script/);
    const unsub = await html(w, h.unsubscribe.onRequestGet, `/api/newsletter/unsubscribe?token=${token}`, {}, { NEWSLETTER_CONFIRM_ON_OPEN: "script" });
    assert.doesNotMatch(unsub.body, /<script/);

    // Confirming on the GET is not offered: the value is named and the page asks.
    const get = await html(w, h.confirm.onRequestGet, url, {}, { NEWSLETTER_CONFIRM_ON_OPEN: "get" });
    assert.doesNotMatch(get.body, /<script/);
    assert.equal(w.rows()[0].status, "pending");
    assert.deepEqual(w.logs, ['warn: newsletter: NEWSLETTER_CONFIRM_ON_OPEN not used, the page asks for the click: "get" is not "script"']);
  });
});

test("NEWSLETTER_PAGE_IMG_SRC reaches every page's policy", async () => {
  await withWorld(async (w) => {
    const { token } = await setUp(w);
    const env = { NEWSLETTER_PAGE_IMG_SRC: "self https://img.example.com" };
    const calls: [Fn, string, RequestInit][] = [
      [h.confirm.onRequestGet, `/api/newsletter/confirm?token=${token}`, {}],
      [h.confirm.onRequestGet, "/api/newsletter/confirm?token=nope", {}],
      [h.unsubscribe.onRequestGet, `/api/newsletter/unsubscribe?token=${token}`, {}],
      [h.unsubscribe.onRequestPost, "/api/newsletter/unsubscribe?token=nope", { method: "POST" }],
      [h.signup.onRequestPost, "/api/newsletter", { method: "POST", headers: FORM, body: "email=nope" }],
      [h.confirm.onRequestPost, `/api/newsletter/confirm?token=${token}`, { method: "POST" }],
    ];
    for (const [handler, path, init] of calls) {
      const res = await handler({ request: new Request(`https://example.com${path}`, init), env: { ...w.env, ...env }, waitUntil: () => undefined });
      assert.match(res.headers.get("content-security-policy") ?? "", /; img-src 'self' https:\/\/img\.example\.com; form-action 'self'/, path);
    }
    for (const off of [h.confirm.onRequestGet, h.unsubscribe.onRequestGet]) {
      const res = await off({ request: new Request("https://example.com/api/newsletter/confirm?token=x"), env: { ...w.env, ...env, NEWSLETTER_DB: undefined }, waitUntil: () => undefined });
      assert.match(res.headers.get("content-security-policy") ?? "", /img-src 'self'/);
    }
  });
});
