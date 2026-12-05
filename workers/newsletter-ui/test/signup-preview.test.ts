// #494: the sign-up path overview (the template's answer, steps without their
// HTML) and the test send of its two mails — to the signed-in account in
// `auth` mode, to a typed address otherwise — through the whole pipeline.
import { test } from "node:test";
import assert from "node:assert/strict";
import { handleFetch } from "../src/app.ts";
import { TEST_LIMIT, takeTestSend } from "../src/campaign-limit.ts";
import { ensureSchema } from "../src/schema.ts";
import { authEnv, session } from "./auth-fixtures.ts";
import { PASSWORD, fakeCtx, makeEnv, req } from "./fakes.ts";
import { KEY, PREVIEW, SITE, withSite } from "./signup-fixtures.ts";

const B = "/newsletter-admin/api/signup-preview";
const MAIL = { NEWSLETTER_SITE_URL: SITE, NEWSLETTER_PREVIEW_KEY: KEY, NEWSLETTER_MAIL_FROM: "news@example.com", NEWSLETTER_RESEND_API_KEY: "re_test" };
const env = (over: Record<string, unknown> = {}) => makeEnv({ ...MAIL, ...over });
type Env = ReturnType<typeof env>;

async function call(e: Env, method: string, path = "", body?: unknown) {
  const init: RequestInit & { auth: string } = { method, auth: PASSWORD };
  if (body !== undefined) init.body = JSON.stringify(body);
  const res = await handleFetch(req(B + path, init), e as never, fakeCtx() as never);
  return { status: res.status, body: await res.json() };
}

test("overview: the template's answer with each step outlined, no HTML or text", async () => {
  await withSite(async (_, calls) => {
    const r = await call(env(), "GET", "?lang=pl");
    assert.equal(r.status, 200);
    assert.deepEqual(r.body.checks, PREVIEW.checks);
    assert.deepEqual(r.body.texts, PREVIEW.texts);
    assert.deepEqual(r.body.steps, [
      { id: "confirmMail", kind: "mail", sent: true, subject: "Potwierdź zapis", html: true },
      { id: "confirmAsk", kind: "page", status: 200 },
      { id: "confirmed", kind: "page", status: 200 },
      { id: "welcomeMail", kind: "mail", sent: true, subject: "Witaj", html: false },
      { id: "unsubscribeAsk", kind: "page", status: 200 },
      { id: "unsubscribed", kind: "page", status: 200 },
      { id: "invalidLink", kind: "page", status: 404 },
    ]);
    assert.equal(calls.length, 1);
    assert.equal((await call(env(), "GET")).status, 200, "no lang: en");
    assert.equal(calls[1].url, `${SITE}/api/newsletter/preview?lang=en`);
    assert.deepEqual(await call(env(), "GET", "?lang=%3Cx%3E"), { status: 400, body: { error: "invalid_input", detail: "lang must be a language code" } });
  });
  await withSite(async () => {
    const r = await call(env(), "GET", "?lang=pl");
    assert.deepEqual(r.body.steps[3], { id: "welcomeMail", kind: "mail", sent: false });
  }, { ...PREVIEW, steps: PREVIEW.steps.map((s) => (s.id === "welcomeMail" ? { id: s.id, kind: "mail", sent: false } : s)) });
  assert.equal((await call(env({ NEWSLETTER_PREVIEW_KEY: undefined }), "GET")).body.error, "no_preview_key");
});

test("test send: both mails, [TEST] in the subject, as the preview shows them, to a typed address", async () => {
  await withSite(async (sent) => {
    const e = env();
    const r = await call(e, "POST", "/test", { to: "me@example.com", language: "pl" });
    assert.deepEqual(r, { status: 200, body: { ok: true, to: "me@example.com", sent: ["confirmMail", "welcomeMail"], transport: "resend" } });
    assert.deepEqual(sent.map((m) => [m.to, m.subject]), [["me@example.com", "[TEST] Potwierdź zapis"], ["me@example.com", "[TEST] Witaj"]]);
    assert.equal(sent[0].html, PREVIEW.steps[0].html);
    assert.equal(sent[1].html, undefined, "a text-only mail stays text-only");
    assert.deepEqual(sent[1].headers, (PREVIEW.steps[3] as { headers: object }).headers);
    const audit = e.NEWSLETTER_DB.sqlite.prepare("SELECT action, status FROM admin_audit").all().map((x) => ({ ...x }));
    assert.deepEqual(audit, [{ action: "signup.test", status: 200 }]);
    assert.equal(e.NEWSLETTER_DB.sqlite.prepare("SELECT COUNT(*) AS n FROM subscribers").get()!.n, 0, "no subscriber row");
  });
});

test("test send: in auth mode the signed-in account's address, whatever `to` says", async () => {
  await withSite(async (sent) => {
    const e = authEnv(MAIL);
    const request = await session(`${B}/test`, ["newsletter:send"], { method: "POST", body: JSON.stringify({ to: "other@example.com" }) });
    const res = await handleFetch(request, e as never, fakeCtx() as never);
    assert.equal(res.status, 200);
    assert.equal((await res.json()).to, "ada@example.com");
    assert.deepEqual(sent.map((m) => m.to), ["ada@example.com", "ada@example.com"]);
    const reader = await session(`${B}/test`, ["newsletter:read"], { method: "POST", body: "{}" });
    assert.equal((await handleFetch(reader, e as never, fakeCtx() as never)).status, 403, "sending needs newsletter:send");
  });
});

test("test send: refused before anything is sent, with the reason", async () => {
  await withSite(async (sent) => {
    assert.equal((await call(env(), "POST", "/test", {})).body.error, "invalid_to");
    assert.equal((await call(env(), "POST", "/test", "not json")).body.error, "invalid_to");
    assert.equal((await call(env(), "POST", "/test", { to: "nobody" })).body.error, "invalid_to");
    assert.deepEqual((await call(env(), "POST", "/test", { to: "me@example.com", language: 7 })).status, 400);
    const noTransport = await call(env({ NEWSLETTER_RESEND_API_KEY: undefined }), "POST", "/test", { to: "me@example.com" });
    assert.deepEqual([noTransport.status, noTransport.body.error], [503, "no_transport"]);
    const noKey = await call(env({ NEWSLETTER_PREVIEW_KEY: "x" }), "POST", "/test", { to: "me@example.com" });
    assert.deepEqual([noKey.status, noKey.body.error], [503, "no_preview_key"]);
    const full = env();
    await ensureSchema(full as never);
    for (let i = 0; i < TEST_LIMIT; i++) await takeTestSend(full as never);
    const limited = await call(full, "POST", "/test", { to: "me@example.com" });
    assert.deepEqual([limited.status, limited.body.error], [429, "test_limit"]);
    assert.equal(sent.length, 0);
  });
});

test("test send: a refused mail stops the rest and says which left", async () => {
  await withSite(
    async (sent) => {
      const r = await call(env(), "POST", "/test", { to: "me@example.com" });
      assert.equal(r.status, 502);
      assert.equal(r.body.error, "send_failed");
      assert.deepEqual(r.body.sent, ["confirmMail"]);
      assert.equal(sent.length, 2);
    },
    PREVIEW,
    (n) => (n === 1 ? Response.json({ id: "msg" }) : Response.json({ message: "nope" }, { status: 422 })),
  );
});
