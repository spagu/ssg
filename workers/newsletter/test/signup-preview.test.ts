// The sign-up path preview (#494): GET /api/newsletter/preview shows the two
// mails and the five pages a reader gets, made by the same functions the
// endpoints answer with. The real handlers walk one reader through the path on
// a real SQLite D1, and the preview must match them byte for byte (with the
// reader's token replaced by the preview's). The preview itself never touches
// the database. Run from the repository root:
//   node --import ./workers/newsletter/test/resolve.mjs --test 'workers/newsletter/test/*.test.ts'
import { test } from "node:test";
import assert from "node:assert/strict";
import { loadHandlers, withWorld } from "./compat-harness.ts";
import type { Handlers, World } from "./compat-harness.ts";
import { onRequestGet as preview } from "../functions/api/newsletter/preview.ts";
import { PREVIEW_TOKEN } from "../functions/api/newsletter/_signup-preview.ts";
import type { MailStep, PageStep, SignupPreview } from "../functions/api/newsletter/_signup-preview.ts";
import { STRINGS } from "../functions/api/newsletter/_i18n.ts";
import { confirmedPage } from "../functions/api/newsletter/_signup-pages.ts";
import { PATH, TEMPLATES, assets } from "./templates-fixtures.ts";
import { BRAND, PAGES } from "./brand-fixtures.ts";

const h: Handlers = await loadHandlers(new URL("../functions/api/newsletter/", import.meta.url).href);
const KEY = "k".repeat(40);
const AUTH = { authorization: `Bearer ${KEY}` };
const FILE = { ...TEMPLATES, ...PAGES, pl: { ...TEMPLATES.pl, ...PAGES.pl } };
// A database the preview must never use: any call throws.
const NO_DB = new Proxy({}, { get: () => { throw new Error("the preview touched the database"); } });

type Env = Record<string, unknown>;
const env = (file: unknown, more: Env = {}): Env => ({
  NEWSLETTER_DB: NO_DB,
  NEWSLETTER_PREVIEW_KEY: KEY,
  NEWSLETTER_MAIL_TEMPLATES: PATH,
  ASSETS: assets({ [PATH]: JSON.stringify(file) }),
  NEWSLETTER_MAIL_FROM: "news@example.com",
  NEWSLETTER_RESEND_API_KEY: "re_key",
  ...more,
});

async function call(e: Env, query = "?lang=pl", headers: Record<string, string> = AUTH) {
  const res = await preview({ request: new Request(`https://example.com/api/newsletter/preview${query}`, { headers }), env: e } as never);
  return { status: res.status, body: (await res.json()) as SignupPreview & { error?: string; detail?: string } };
}
const step = <T extends MailStep | PageStep>(p: SignupPreview, id: string) => p.steps.find((s) => s.id === id) as T;

test("preview endpoint: off without a key, refuses a short key, a missing or wrong key, an unknown language", async () => {
  assert.deepEqual(await call(env(FILE, { NEWSLETTER_PREVIEW_KEY: undefined })), { status: 404, body: { error: "not_found" } });
  const short = await call(env(FILE, { NEWSLETTER_PREVIEW_KEY: "short" }));
  assert.equal(short.status, 503);
  assert.equal(short.body.error, "preview_key_too_short");
  assert.equal((await call(env(FILE), "?lang=pl", {})).status, 401);
  assert.equal((await call(env(FILE), "?lang=pl", { authorization: `Bearer ${KEY}x` })).status, 401);
  const bad = await call(env(FILE), "?lang=xx");
  assert.equal(bad.status, 400);
  assert.match(String(bad.body.detail), /en, pl/);
  const plain = await call(env(FILE), "");
  assert.equal(plain.status, 200);
  assert.equal(plain.body.language, "en");
  assert.deepEqual(plain.body.languages, Object.keys(STRINGS));
});

// walk signs one reader up through the real handlers and returns what they got.
async function walk(w: World, file: unknown, more: Env = {}) {
  Object.assign(w.env, { ASSETS: assets({ [PATH]: JSON.stringify(file) }), NEWSLETTER_MAIL_TEMPLATES: PATH, NEWSLETTER_MAIL_FROM: "news@example.com", NEWSLETTER_RESEND_API_KEY: "re_key", ...more });
  const body = JSON.stringify({ email: "reader@example.com", consent: true, consent_text: "I want the letter", token: "tok", language: "pl" });
  const signup = await w.call(h.signup.onRequestPost, "sign-up", { method: "POST", path: "/api/newsletter", headers: { "content-type": "application/json" }, body });
  const token = w.tokenOf("reader@example.com");
  // A link no row answers speaks the browser's language: this reader's is Polish.
  const page = async (fn: Handlers["confirm"]["onRequestGet"], path: string, method: string) => {
    const waits: Promise<unknown>[] = [];
    const request = new Request(`https://example.com/api/newsletter/${path}`, { method, headers: { "accept-language": "pl" } });
    const res = await fn({ request, env: w.env, waitUntil: (p) => void waits.push(p) });
    await Promise.all(waits);
    return { status: res.status, csp: res.headers.get("content-security-policy"), html: (await res.text()).replaceAll(token, PREVIEW_TOKEN) };
  };
  const pages = {
    confirmAsk: await page(h.confirm.onRequestGet, `confirm?token=${token}`, "GET"),
    confirmed: await page(h.confirm.onRequestPost, `confirm?token=${token}`, "POST"),
    unsubscribeAsk: await page(h.unsubscribe.onRequestGet, `unsubscribe?token=${token}`, "GET"),
    unsubscribed: await page(h.unsubscribe.onRequestPost, `unsubscribe?token=${token}`, "POST"),
    invalidLink: await page(h.confirm.onRequestGet, "confirm?token=none", "GET"),
  };
  return { signup, token, pages };
}

test("preview: the seven steps are what a reader gets, byte for byte", async () => {
  await withWorld(async (w) => {
    const sent: { subject: string; html?: string; text: string }[] = [];
    const real = await walk(w, FILE);
    for (const f of real.signup.fetches.filter((x) => x.url.includes("resend"))) sent.push(JSON.parse(f.body));
    const p = (await call(env(FILE))).body;
    assert.deepEqual(p.steps.map((s) => s.id), ["confirmMail", "confirmAsk", "confirmed", "welcomeMail", "unsubscribeAsk", "unsubscribed", "invalidLink"]);
    const mail = step<MailStep & { sent: true }>(p, "confirmMail");
    assert.equal(mail.subject, sent[0].subject);
    assert.equal(mail.html, String(sent[0].html).replaceAll(real.token, PREVIEW_TOKEN));
    assert.equal(mail.text, sent[0].text.replaceAll(real.token, PREVIEW_TOKEN));
    for (const [id, got] of Object.entries(real.pages)) {
      const s = step<PageStep>(p, id);
      assert.equal(s.html, got.html, id);
      assert.equal(s.status, got.status, id);
      assert.equal(s.csp, got.csp, id);
    }
    const welcome = step<MailStep & { sent: true }>(p, "welcomeMail");
    assert.equal(welcome.subject, "Witaj w Example");
    assert.match(String(welcome.headers["List-Unsubscribe"]), new RegExp(`unsubscribe\\?token=${PREVIEW_TOKEN}>$`));
    assert.deepEqual(p.texts, { path: PATH, used: true, refused: null });
    assert.deepEqual(p.warnings, []);
    assert.equal(p.doubleOptIn, true);
    assert.equal(p.confirmOnOpen, false);
    assert.equal(p.imgSrc, null);
  });
});

test("preview: a refused file names the logged line, and the welcome mail is not sent", async () => {
  const typo = { ...FILE, page: { ...BRAND, light: { ...BRAND.light, button: "brown" } } };
  const p = (await call(env(typo))).body;
  const line = `newsletter: NEWSLETTER_MAIL_TEMPLATES not used, the built-in texts are: ${PATH}: page.light.button is not a colour like #1a2b3c or #abc`;
  assert.deepEqual(p.texts, { path: PATH, used: false, refused: line });
  assert.deepEqual(p.warnings, [line]);
  assert.equal(step<MailStep & { sent: true }>(p, "confirmMail").subject, STRINGS.pl.mailSubject);
  assert.equal(step<MailStep & { sent: true }>(p, "confirmMail").html, null);
  assert.deepEqual(step(p, "welcomeMail"), { id: "welcomeMail", kind: "mail", sent: false });
  assert.deepEqual(p.checks, { confirmWithoutAsk: [], buttonMismatch: [] });
});

test("preview: a pale colour is used and its contrast lines are listed", async () => {
  const pale = { ...FILE, page: { ...BRAND, light: { ...BRAND.light, text: "#c9b8a8" } } };
  const p = (await call(env(pale))).body;
  assert.equal(p.texts.used, true);
  assert.equal(p.contrast.length, 1);
  assert.match(p.contrast[0], /^newsletter: NEWSLETTER_MAIL_TEMPLATES page\.light: text #c9b8a8 on background #fff8e1 has a contrast of 1\.\d:1/);
  assert.deepEqual(p.warnings, p.contrast);
});

test("preview: one-click on shows as a setting, never as a script on the page; wrong settings are named", async () => {
  const on = (await call(env(FILE, { NEWSLETTER_CONFIRM_ON_OPEN: "script", NEWSLETTER_PAGE_IMG_SRC: "self https://img.example.com" }))).body;
  assert.equal(on.confirmOnOpen, true);
  const ask = step<PageStep>(on, "confirmAsk");
  assert.doesNotMatch(ask.html, /<script/);
  assert.doesNotMatch(ask.csp, /script-src/);
  assert.match(ask.csp, /img-src 'self' https:\/\/img\.example\.com;/);
  assert.equal(on.imgSrc, "'self' https://img.example.com");
  const wrong = (await call(env(FILE, { NEWSLETTER_CONFIRM_ON_OPEN: "yes", NEWSLETTER_PAGE_IMG_SRC: "http://img.example.com" }))).body;
  assert.equal(wrong.confirmOnOpen, false);
  assert.ok(wrong.warnings.some((l) => l.startsWith("newsletter: NEWSLETTER_CONFIRM_ON_OPEN not used")));
  assert.ok(wrong.warnings.some((l) => l.startsWith("newsletter: NEWSLETTER_PAGE_IMG_SRC not used")));
});

test("preview: a custom part without its link is dropped and said; single opt-in and no file are reported", async () => {
  const noLink = { pl: { confirm: { subject: "S", text: "no link here", html: "<p>none</p>" } } };
  const p = (await call(env(noLink))).body;
  assert.deepEqual(p.warnings, ["newsletter: the custom text has no {{confirm_url}}, the built-in one is used", "newsletter: the custom html has no {{confirm_url}}, the built-in one is used"]);
  const none = (await call(env(FILE, { NEWSLETTER_MAIL_TEMPLATES: undefined, NEWSLETTER_MAIL_FROM: undefined }))).body;
  assert.deepEqual(none.texts, { path: null, used: false, refused: null });
  assert.equal(none.doubleOptIn, false);
});

test("checks: confirm without confirm_ask, and a mail button that differs from the page button", async () => {
  const p = (await call(env(TEMPLATES))).body;
  assert.deepEqual(p.checks.confirmWithoutAsk, ["pl"]);
  assert.deepEqual(p.checks.buttonMismatch, [{ language: "pl", mail: "Potwierdzam", page: STRINGS.pl.confirmButton }]);
  const same = { pl: { confirm: { html: '<a class="b" href="{{confirm_url}}"><b>Tak,&nbsp;chcę</b>  listy</a>' }, confirm_ask: { button: "Tak, chcę listy" } } };
  assert.deepEqual((await call(env(same))).body.checks, { confirmWithoutAsk: [], buttonMismatch: [] });
  const textOnly = { en: { confirm: { text: "{{confirm_url}}" }, confirm_ask: {} }, de: { confirm_ask: { button: "Ja" } } };
  assert.deepEqual((await call(env(textOnly))).body.checks, { confirmWithoutAsk: [], buttonMismatch: [] });
});

test("signup pages: a language this template does not speak gets the English words", async () => {
  assert.match(await confirmedPage("xx", undefined, {}).text(), new RegExp(`<h1>${STRINGS.en.confirmTitle}</h1>`));
});
