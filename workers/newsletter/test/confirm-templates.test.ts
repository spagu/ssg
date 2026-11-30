// The whole double opt-in with the site's own texts (#472), on a real SQLite
// D1 and a recording mail provider: the confirmation mail at sign-up, the
// "confirmed" page, and the welcome mail sent once. Run from the repository root:
//   node --import ./workers/newsletter/test/resolve.mjs --test 'workers/newsletter/test/*.test.ts'
import { test } from "node:test";
import assert from "node:assert/strict";
import { loadHandlers, withWorld } from "./compat-harness.ts";
import type { Handlers, World } from "./compat-harness.ts";
import { STRINGS } from "../functions/api/newsletter/_i18n.ts";
import { FILE, PATH, assets } from "./templates-fixtures.ts";

const h: Handlers = await loadHandlers(new URL("../functions/api/newsletter/", import.meta.url).href);
const RESEND = { NEWSLETTER_MAIL_FROM: "news@example.com", NEWSLETTER_RESEND_API_KEY: "re_key" };
const SIGNUP = { email: "reader@example.com", consent: true, consent_text: "Send me the newsletter", token: "tok", language: "pl" };
const CSP = "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'";

const signup = (w: World) =>
  w.call(h.signup.onRequestPost, "sign-up", { method: "POST", path: "/api/newsletter", headers: { "content-type": "application/json" }, body: JSON.stringify(SIGNUP) });
const confirmGet = (w: World, token: string) => w.call(h.confirm.onRequestGet, "GET", { path: `/api/newsletter/confirm?token=${token}` });
const confirmPost = (w: World, token: string) => w.call(h.confirm.onRequestPost, "POST", { method: "POST", path: `/api/newsletter/confirm?token=${token}` });
const mails = (o: { fetches: { url: string; body: string }[] }) => o.fetches.filter((f) => f.url.includes("resend")).map((f) => JSON.parse(f.body));

function setUp(w: World, file: string | null = FILE) {
  Object.assign(w.env, RESEND, file === null ? {} : { ASSETS: assets({ [PATH]: file }), NEWSLETTER_MAIL_TEMPLATES: PATH });
}

test("sign-up, confirm and welcome with the site's texts", async () => {
  await withWorld(async (w) => {
    setUp(w);
    const [confirmation] = mails(await signup(w));
    assert.equal(confirmation.subject, "Potwierdź zapis na Example");
    assert.match(confirmation.html, /<a href="https:\/\/example\.com\/api\/newsletter\/confirm\?token=[\w-]{43}">Potwierdzam<\/a>/);
    const token = w.tokenOf("reader@example.com");

    // The page asking for the click is unchanged.
    assert.match((await confirmGet(w, token)).body, new RegExp(`h1=${STRINGS.pl.confirmTitle} `));

    const post = await confirmPost(w, token);
    assert.equal(post.status, 200);
    assert.match(post.body, /h1=Jesteś z nami p=Pierwszy list przyjdzie w piątek\.$/);
    assert.deepEqual(post.headers.find(([k]) => k === "content-security-policy"), ["content-security-policy", CSP]);
    const [welcome] = mails(post);
    assert.equal(welcome.subject, "Witaj w Example");
    assert.equal(welcome.to, "reader@example.com");
    assert.equal(welcome.headers["List-Unsubscribe"], `<https://example.com/api/newsletter/unsubscribe?token=${token}>`);
    assert.equal(welcome.headers["List-Unsubscribe-Post"], "List-Unsubscribe=One-Click");

    // Confirmed already: the site's page again, and no second welcome.
    const again = await confirmPost(w, token);
    assert.match(again.body, /h1=Jesteś z nami/);
    assert.deepEqual(mails(again), []);
    assert.match((await confirmGet(w, token)).body, /h1=Jesteś z nami p=Pierwszy list/);
    assert.deepEqual(w.logs, []);
  });
});

test("two simultaneous confirms send one welcome mail", async () => {
  await withWorld(async (w) => {
    setUp(w);
    await signup(w);
    const token = w.tokenOf("reader@example.com");
    const both = await Promise.all([confirmPost(w, token), confirmPost(w, token)]);
    assert.equal(both.flatMap((o) => mails(o)).filter((m) => m.subject === "Witaj w Example").length, 1);
  });
});

test("without the setting: the built-in mail and page, and no welcome mail", async () => {
  await withWorld(async (w) => {
    setUp(w, null);
    const [confirmation] = mails(await signup(w));
    assert.equal(confirmation.subject, STRINGS.pl.mailSubject);
    assert.equal(confirmation.html, undefined);
    const post = await confirmPost(w, w.tokenOf("reader@example.com"));
    assert.match(post.body, new RegExp(`h1=${STRINGS.pl.confirmTitle} p=${STRINGS.pl.confirmDone}`));
    assert.deepEqual(mails(post), []);
  });
});

test("a broken file: one warning per request, the built-in texts, the confirm still works", async () => {
  await withWorld(async (w) => {
    setUp(w, "{broken");
    const [confirmation] = mails(await signup(w));
    assert.equal(confirmation.subject, STRINGS.pl.mailSubject);
    const post = await confirmPost(w, w.tokenOf("reader@example.com"));
    assert.equal(post.status, 200);
    assert.match(post.body, new RegExp(`p=${STRINGS.pl.confirmDone}`));
    assert.deepEqual(mails(post), []);
    assert.equal(w.logs.length, 2);
    for (const l of w.logs) assert.match(l, /^warn: newsletter: NEWSLETTER_MAIL_TEMPLATES not used.*not valid JSON/);
  });
});

test("a failed welcome mail is logged and the reader still sees the confirmed page", async () => {
  await withWorld(async (w) => {
    setUp(w);
    await signup(w);
    w.providerStatus = 500;
    const post = await confirmPost(w, w.tokenOf("reader@example.com"));
    assert.equal(post.status, 200);
    assert.match(post.body, /h1=Jesteś z nami/);
    assert.deepEqual(w.logs, ["warn: newsletter welcome mail: resend returned 500"]);
  });
});
