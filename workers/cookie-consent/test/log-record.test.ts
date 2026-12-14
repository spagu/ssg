// functions/api/consent/log.ts: what a stored record holds, how long it is
// kept, and the opt-in Turnstile check, which may skip the audit write but
// never rejects the visitor's choice.
import { test, mock, afterEach } from "node:test";
import assert from "node:assert/strict";
import { onRequestPost } from "../functions/api/consent/log.ts";

interface Put { value: Record<string, unknown>; ttl: number }
const IP = "192.0.2.7";

afterEach(() => mock.restoreAll());

// call posts a consent with the given env and headers; `kv: false` leaves the
// CONSENT_LOG binding out.
async function call(opts: {
  body?: unknown; env?: Record<string, string>; headers?: Record<string, string>; country?: string; kv?: boolean;
} = {}) {
  const puts: Put[] = [];
  const put = async (_key: string, value: string, o: { expirationTtl: number }) => {
    puts.push({ value: JSON.parse(value), ttl: o.expirationTtl });
  };
  const request = new Request("https://example.com/api/consent/log", {
    method: "POST", headers: opts.headers, body: JSON.stringify(opts.body ?? { categories: ["analytics"], version: "2" }),
  });
  if (opts.country) Object.defineProperty(request, "cf", { value: { country: opts.country } });
  const env = { ...(opts.kv === false ? {} : { CONSENT_LOG: { put } }), ...opts.env };
  const res = await (onRequestPost as unknown as (c: unknown) => Promise<Response>)({ request, env });
  return { status: res.status, out: (await res.json()) as Record<string, unknown>, puts };
}

// siteverify replaces fetch with a Turnstile answer and records the forms sent.
function siteverify(success: boolean): FormData[] {
  const forms: FormData[] = [];
  mock.method(globalThis, "fetch", async (_url: string, init: { body: FormData }) => {
    forms.push(init.body);
    return Response.json({ success });
  });
  return forms;
}

test("country and user agent are stored, the IP is not, without a salt", async () => {
  const { puts } = await call({ country: "PL", headers: { "cf-connecting-ip": IP, "user-agent": "UA/1" } });
  assert.equal(puts[0].value.country, "PL");
  assert.equal(puts[0].value.ua, "UA/1");
  assert.equal(puts[0].value.ipHash, "", "an unsalted hash is reversible, so none is kept");
  assert.equal(JSON.stringify(puts[0].value).includes(IP), false);
});

test("with a salt the IP is kept as SHA-256(salt + IP)", async () => {
  const { puts } = await call({ env: { CONSENT_IP_SALT: "s" }, headers: { "cf-connecting-ip": IP } });
  const digest = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(`s${IP}`));
  assert.equal(puts[0].value.ipHash, Buffer.from(digest).toString("hex"));
});

test("with a salt but no client IP the hash stays empty", async () => {
  assert.equal((await call({ env: { CONSENT_IP_SALT: "s" } })).puts[0].value.ipHash, "");
});

test("retention is 365 days unless CONSENT_RETENTION_DAYS is a number", async () => {
  const day = 24 * 60 * 60;
  assert.equal((await call()).puts[0].ttl, 365 * day);
  assert.equal((await call({ env: { CONSENT_RETENTION_DAYS: "30" } })).puts[0].ttl, 30 * day);
  assert.equal((await call({ env: { CONSENT_RETENTION_DAYS: "soon" } })).puts[0].ttl, 365 * day);
});

test("input is bounded: 20 categories of 40 characters, a 40-character version", async () => {
  const { puts } = await call({ body: { categories: Array(30).fill("c".repeat(99)), version: "v".repeat(99) } });
  assert.deepEqual(puts[0].value.categories, Array(20).fill("c".repeat(40)));
  assert.equal(puts[0].value.version, "v".repeat(40));
});

test("malformed categories and version fall back to none and \"1\"", async () => {
  const { puts } = await call({ body: { categories: "analytics", version: 3 } });
  assert.deepEqual(puts[0].value.categories, []);
  assert.equal(puts[0].value.version, "1");
});

test("without the KV binding the request is acknowledged as not stored", async () => {
  const { status, out } = await call({ kv: false });
  assert.equal(status, 200);
  assert.deepEqual(out, { ok: true, stored: false });
});

test("a secret with no token: nothing stored, the reason is logged and returned", async () => {
  const warn = mock.method(console, "warn", () => {});
  const forms = siteverify(true);
  const { status, out, puts } = await call({ env: { CONSENT_TURNSTILE_SECRET: "k" } });
  assert.equal(status, 200);
  assert.deepEqual(out, { ok: true, stored: false, reason: "turnstile token missing" });
  assert.equal(puts.length, 0);
  assert.equal(forms.length, 0);
  assert.equal(warn.mock.callCount(), 1);
});

test("a verified token stores the record and forwards the client IP", async () => {
  const forms = siteverify(true);
  const { out, puts } = await call({
    body: { categories: ["analytics"], token: "t" }, env: { CONSENT_TURNSTILE_SECRET: "k" }, headers: { "cf-connecting-ip": IP },
  });
  assert.deepEqual(out, { ok: true, stored: true });
  assert.equal(puts.length, 1);
  assert.deepEqual(Object.fromEntries(forms[0]), { secret: "k", response: "t", remoteip: IP });
});

test("a refused token skips the write but still answers 200", async () => {
  const forms = siteverify(false);
  const { status, out, puts } = await call({ body: { token: "t" }, env: { CONSENT_TURNSTILE_SECRET: "k" } });
  assert.equal(status, 200);
  assert.deepEqual(out, { ok: true, stored: false, reason: "turnstile verification failed" });
  assert.equal(puts.length, 0);
  assert.equal(forms[0].has("remoteip"), false);
});

// Every worker in a Pages project shares one environment (#325).
test("the shared TURNSTILE_SECRET does not turn verification on", async () => {
  const { out } = await call({ env: { TURNSTILE_SECRET: "k" } });
  assert.deepEqual(out, { ok: true, stored: true });
});
