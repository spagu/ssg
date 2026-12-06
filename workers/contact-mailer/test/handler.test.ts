// The mailer's fetch handler (#501): method, size and input checks, JSON
// errors, and what reaches the send_email binding. Run from the repository root:
//   node --import ./workers/contact-mailer/test/resolve.mjs --test 'workers/contact-mailer/test/*.test.ts'
import { afterEach, beforeEach, test } from "node:test";
import assert from "node:assert/strict";
import { handle, MAX_BODY_BYTES, MAX_NAME, MAX_SUBJECT, MAX_TEXT } from "../src/handler.ts";
import type { MailerEnv } from "../src/handler.ts";
import worker from "../src/index.ts";
import { EmailMessage } from "./cloudflare-email.mjs";

type Sent = { from: string; to: string; raw: string };

const realError = console.error;
let logs: string[];
let sent: Sent[];
let failWith: Error | null;

const binding = {
  async send(m: Sent) {
    if (failWith) throw failWith;
    sent.push(m);
  },
};
const ENV: MailerEnv = { MAIL_FROM: "contact@example.com", MAIL_TO: "owner@example.com", EMAIL: binding };
const DEPS = {
  newMessage: (from: string, to: string, raw: string) => ({ from, to, raw }),
  now: () => new Date(Date.UTC(2026, 11, 6)),
  newId: () => "id-1",
};
const MSG = { subject: "Contact form: Ann", text: "Hello", replyTo: { email: "ann@example.com", name: "Ann" } };

beforeEach(() => {
  logs = [];
  sent = [];
  failWith = null;
  console.error = (...a: unknown[]) => void logs.push(a.join(" "));
});

afterEach(() => {
  console.error = realError;
});

function req(body: unknown, init: RequestInit = {}): Request {
  return new Request("https://mailer.internal/send", {
    method: "POST",
    headers: { "content-type": "application/json" },
    body: typeof body === "string" ? body : JSON.stringify(body),
    ...init,
  });
}

async function call(r: Request, env: MailerEnv = ENV) {
  const res = await handle(r, env, DEPS);
  assert.equal(res.headers.get("content-type"), "application/json");
  return { status: res.status, body: (await res.json()) as Record<string, unknown>, res };
}

test("a valid message is built and sent, answering 200", async () => {
  const { status, body } = await call(req(MSG));
  assert.equal(status, 200);
  assert.deepEqual(body, { ok: true });
  assert.equal(sent.length, 1);
  assert.equal(sent[0].from, "contact@example.com");
  assert.equal(sent[0].to, "owner@example.com");
  assert.match(sent[0].raw, /^From: contact@example\.com\r\nTo: owner@example\.com\r\nReply-To: "Ann" <ann@example\.com>\r\n/);
  assert.match(sent[0].raw, /\r\nMessage-ID: <id-1@example\.com>\r\n/);
  assert.match(sent[0].raw, /\r\nDate: Sun, 06 Dec 2026 00:00:00 \+0000\r\n/);
});

test("replyTo is optional and an invalid address is dropped, not refused", async () => {
  const { subject, text } = MSG;
  assert.equal((await call(req({ subject, text }))).status, 200);
  assert.equal((await call(req({ subject, text, replyTo: { email: "nope" } }))).status, 200);
  assert.equal(sent.length, 2);
  for (const s of sent) assert.doesNotMatch(s.raw, /Reply-To/);
});

test("anything but POST answers 405 with Allow", async () => {
  for (const method of ["GET", "PUT", "DELETE"]) {
    const { status, body, res } = await call(new Request("https://mailer.internal/", { method }));
    assert.equal(status, 405);
    assert.equal(res.headers.get("allow"), "POST");
    assert.deepEqual(body, { error: "method not allowed" });
  }
  assert.equal(sent.length, 0);
});

test("an oversized body answers 413, by Content-Length or by what arrives", async () => {
  const declared = req(MSG, { headers: { "content-length": String(MAX_BODY_BYTES + 1) } });
  assert.equal((await call(declared)).status, 413);
  const big = req({ ...MSG, text: "x".repeat(MAX_BODY_BYTES) });
  const { status, body } = await call(big);
  assert.equal(status, 413);
  assert.deepEqual(body, { error: "request body too large" });
  assert.equal(sent.length, 0);
});

test("malformed JSON and wrong shapes answer 400 with a JSON error", async () => {
  const cases: [unknown, RegExp][] = [
    ["{not json", /invalid JSON/],
    ["null", /JSON object/],
    ["[1,2]", /JSON object/],
    [{ text: "t" }, /subject/],
    [{ ...MSG, subject: "" }, /subject/],
    [{ ...MSG, subject: 7 }, /subject/],
    [{ ...MSG, subject: "s".repeat(MAX_SUBJECT + 1) }, /subject/],
    [{ ...MSG, text: "" }, /text/],
    [{ ...MSG, text: "t".repeat(MAX_TEXT + 1) }, /text/],
    [{ ...MSG, replyTo: "ann@example.com" }, /replyTo/],
    [{ ...MSG, replyTo: { email: 5 } }, /replyTo/],
    [{ ...MSG, replyTo: { email: "a@example.com", name: 5 } }, /replyTo/],
    [{ ...MSG, replyTo: { email: "a@example.com", name: "n".repeat(MAX_NAME + 1) } }, /replyTo/],
  ];
  for (const [input, want] of cases) {
    const { status, body } = await call(req(input));
    assert.equal(status, 400, JSON.stringify(input).slice(0, 80));
    assert.match(String(body.error), want);
  }
  assert.equal(sent.length, 0);
});

test("a missing or invalid configuration answers 500 and names the variable only in the log", async () => {
  const cases: [MailerEnv, RegExp][] = [
    [{ ...ENV, MAIL_FROM: undefined }, /MAIL_FROM/],
    [{ ...ENV, MAIL_TO: "<verified-destination@example.com>" }, /MAIL_TO/],
    [{ ...ENV, EMAIL: undefined }, /EMAIL/],
  ];
  for (const [env, want] of cases) {
    logs = [];
    const { status, body } = await call(req(MSG), env);
    assert.equal(status, 500);
    assert.deepEqual(body, { error: "mailer not configured" });
    assert.match(logs.join("\n"), want);
  }
  assert.equal(sent.length, 0);
});

test("a refused send answers 500 without echoing the reason", async () => {
  failWith = new Error("destination address not verified: owner@example.com");
  const { status, body } = await call(req(MSG));
  assert.equal(status, 500);
  assert.deepEqual(body, { error: "send failed" });
  assert.match(logs.join("\n"), /contact-mailer: send failed: Error: destination address not verified/);
});

test("the default clock and id are used when none is injected", async () => {
  const res = await handle(req(MSG), ENV, { newMessage: DEPS.newMessage });
  assert.equal(res.status, 200);
  assert.match(sent[0].raw, /\r\nMessage-ID: <[0-9a-f-]{36}@example\.com>\r\n/);
});

test("the Worker entry point sends an EmailMessage through the EMAIL binding", async () => {
  const res = await worker.fetch(req(MSG), ENV);
  assert.equal(res.status, 200);
  assert.ok(sent[0] instanceof EmailMessage);
  assert.equal(sent[0].from, "contact@example.com");
  assert.equal(sent[0].to, "owner@example.com");
  assert.match(sent[0].raw, /\r\nSubject: Contact form: Ann\r\n/);
});
