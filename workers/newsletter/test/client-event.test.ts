// newsletter.js dispatches `ssg:newsletter` on the form for each sign-up
// outcome (#506), before form.reset(). Run from the repository root:
//
//   node --import ./workers/newsletter/test/resolve.mjs --test 'workers/newsletter/test/*.test.ts'
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { runInNewContext } from "node:vm";

const client = readFileSync(join(import.meta.dirname, "..", "public", "newsletter.js"), "utf8");

type Response = { ok: boolean; status: number; body?: unknown } | "network";

// submit runs the script against a one-form fake DOM and submits it once.
async function submit(response: Response, hasCustomEvent = true) {
  const log: { type: string; detail?: any; bubbles?: boolean }[] = [];
  let submitHandler: (e: unknown) => void = () => {};
  const form: any = {
    action: "https://example.com/api/newsletter",
    getAttribute: () => null,
    addEventListener: (_t: string, h: (e: unknown) => void) => { submitHandler = h; },
    reportValidity: () => true,
    querySelector: (sel: string) => (sel === "[data-nl-status]" ? { textContent: "" } : null),
    reset: () => log.push({ type: "reset" }),
    dispatchEvent: (ev: any) => { log.push({ type: ev.type, detail: JSON.parse(JSON.stringify(ev.detail)), bubbles: ev.bubbles }); return true; },
  };
  const document = {
    readyState: "complete",
    documentElement: { getAttribute: () => "en" },
    getElementById: () => null,
    querySelectorAll: () => [form],
  };
  class FakeFormData {
    get(k: string) { return k === "email" ? "  reader@example.com " : ""; }
    getAll() { return []; }
  }
  const fetch = () => response === "network"
    ? Promise.reject(new Error("offline"))
    : Promise.resolve({
        ok: response.ok,
        status: response.status,
        json: () => (response.body === undefined ? Promise.reject(new Error("no json")) : Promise.resolve(response.body)),
      });
  const ctx: Record<string, unknown> = {
    document, location: { pathname: "/" }, window: {}, console, fetch, FormData: FakeFormData, Object,
  };
  if (hasCustomEvent) {
    ctx.CustomEvent = class { type: string; detail: unknown; bubbles: boolean;
      constructor(t: string, init: any) { this.type = t; this.detail = init.detail; this.bubbles = init.bubbles; } };
  }
  runInNewContext(client, ctx);
  submitHandler({ preventDefault() {} });
  await new Promise((r) => setTimeout(r, 20));
  return log;
}

test("success dispatches a bubbling event with the trimmed email before reset", async () => {
  const log = await submit({ ok: true, status: 200, body: { ok: true } });
  assert.deepEqual(log.map((l) => l.type), ["ssg:newsletter", "reset"]);
  assert.equal(log[0].bubbles, true);
  assert.deepEqual(log[0].detail, { ok: true, confirm: false, email: "reader@example.com" });
});

test("success with double opt-in reports confirm: true", async () => {
  const log = await submit({ ok: true, status: 200, body: { ok: true, confirm: true } });
  assert.equal(log[0].detail.confirm, true);
});

test("a failed response reports status and error, and does not reset", async () => {
  const log = await submit({ ok: false, status: 400, body: { ok: false, error: "invalid_email" } });
  assert.deepEqual(log.map((l) => l.type), ["ssg:newsletter"]);
  assert.deepEqual(log[0].detail, { ok: false, status: 400, error: "invalid_email" });
});

test("a failure without a body error falls back to \"error\"", async () => {
  const log = await submit({ ok: false, status: 500 });
  assert.deepEqual(log[0].detail, { ok: false, status: 500, error: "error" });
});

test("a 200 with ok: false in the body is a failure", async () => {
  const log = await submit({ ok: true, status: 200, body: { ok: false, error: "captcha_failed" } });
  assert.deepEqual(log[0].detail, { ok: false, status: 200, error: "captcha_failed" });
});

test("a network error reports status 0 and error \"network\"", async () => {
  const log = await submit("network");
  assert.deepEqual(log.map((l) => l.type), ["ssg:newsletter"]);
  assert.deepEqual(log[0].detail, { ok: false, status: 0, error: "network" });
});

test("without CustomEvent the sign-up still works and resets", async () => {
  const log = await submit({ ok: true, status: 200, body: { ok: true } }, false);
  assert.deepEqual(log.map((l) => l.type), ["reset"]);
});
