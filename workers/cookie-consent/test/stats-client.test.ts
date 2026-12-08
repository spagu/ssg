// public/cookie-consent.js: statsEndpoint posts anonymous banner events. The
// shared harness has no click/keydown listeners on document, so this file
// builds a small page of its own (reusing the harness FakeEl).
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { runInNewContext } from "node:vm";
import { FakeEl } from "./consent-harness.ts";

const client = readFileSync(join(import.meta.dirname, "..", "public", "cookie-consent.js"), "utf8");

interface Call { url: string; init?: { method?: string; keepalive?: boolean; headers?: Record<string, string>; body?: string } }

async function page(config: Record<string, unknown>, o: { failStats?: boolean; throwStats?: boolean; geo?: boolean } = {}) {
  const calls: Call[] = [];
  const dialogs: FakeEl[] = [];
  const listeners: Record<string, (e: unknown) => void> = {};
  const jar = new Map<string, string>();
  const document = {
    readyState: "complete",
    get cookie() { return [...jar].map(([k, v]) => `${k}=${v}`).join("; "); },
    set cookie(raw: string) { jar.set(raw.split("=")[0], raw.split(";")[0].split("=").slice(1).join("=")); },
    documentElement: { getAttribute: () => "en" },
    body: { appendChild: (el: FakeEl) => { dialogs.push(el); } },
    getElementById: () => ({ textContent: JSON.stringify(config) }),
    querySelector: (sel: string) => (sel === ".ssg-cc" ? dialogs.at(-1) ?? null : null),
    querySelectorAll: () => [],
    createElement: (tag: string) => new FakeEl(tag),
    addEventListener: (type: string, fn: (e: unknown) => void) => { listeners[type] = fn; },
    removeEventListener: (type: string) => { delete listeners[type]; },
    dispatchEvent() {},
  };
  const fetch = (url: string, init?: Call["init"]) => {
    calls.push({ url, init });
    if (url === "/api/consent/geo") return Promise.resolve({ ok: true, json: () => Promise.resolve({ required: o.geo ?? true }) });
    if (o.throwStats) throw new Error("sync");
    if (o.failStats) return Promise.reject(new Error("offline"));
    return Promise.resolve({ ok: true });
  };
  runInNewContext(client, {
    window: { dataLayer: [] }, document, fetch, console, Uint8Array,
    location: { protocol: "https:", hostname: "www.example.com", reload() {} },
    CustomEvent: class { type: string; constructor(t: string) { this.type = t; } },
  });
  await new Promise((r) => setImmediate(r));
  const stats = () => calls.filter((c) => c.url === "/api/consent/stats");
  const events = () => stats().map((c) => JSON.parse(c.init!.body!).event);
  const act = async (a: string) => {
    dialogs.at(-1)!.listeners.click({ target: { getAttribute: () => a } });
    await new Promise((r) => setImmediate(r));
  };
  const reopen = async () => {
    listeners.click({ target: { closest: () => ({}) }, preventDefault() {} });
    await new Promise((r) => setImmediate(r));
  };
  const escape = async () => { listeners.keydown({ key: "Escape" }); await new Promise((r) => setImmediate(r)); };
  return { calls, dialogs, stats, events, act, reopen, escape, listeners };
}

const on = { geoMode: "always", statsEndpoint: "/api/consent/stats", version: "7" };

test("off by default: no request at all", async () => {
  const p = await page({ geoMode: "always" });
  await p.act("accept");
  assert.equal(p.calls.length, 0);
});

test("shown goes out once when the dialog opens on load", async () => {
  const p = await page(on);
  assert.deepEqual(p.events(), ["shown"]);
  const c = p.stats()[0];
  assert.equal(c.init?.method, "POST");
  assert.equal(c.init?.keepalive, true);
  assert.equal(c.init?.headers?.["content-type"], "application/json");
});

test("the body is exactly event and version", async () => {
  const p = await page(on);
  await p.act("accept");
  for (const c of p.stats()) assert.deepEqual(Object.keys(JSON.parse(c.init!.body!)).sort(), ["event", "version"]);
  assert.deepEqual(JSON.parse(p.stats()[1].init!.body!), { event: "accept_all", version: "7" });
});

test("accept all, reject all and a mixed save", async () => {
  const a = await page(on);
  await a.act("accept");
  assert.deepEqual(a.events(), ["shown", "accept_all"]);
  const r = await page(on);
  await r.act("reject");
  assert.deepEqual(r.events(), ["shown", "reject_all"]);
  const s = await page(on);
  s.dialogs[0].all("input"); // toggles are not in the fake DOM: an empty save is none
  await s.act("save");
  assert.deepEqual(s.events(), ["shown", "reject_all"]);
});

test("a save with some categories granted is custom", async () => {
  const p = await page({ ...on, categories: [{ id: "necessary", required: true }, { id: "analytics" }, { id: "marketing" }] });
  const dlg = p.dialogs[0];
  dlg.querySelectorAll = ((sel: string) => sel.includes(":checked")
    ? [{ getAttribute: () => "analytics" }] : []) as never;
  await p.act("save");
  assert.deepEqual(p.events(), ["shown", "custom"]);
});

test("a save with every optional category granted is accept_all", async () => {
  const p = await page(on);
  p.dialogs[0].querySelectorAll = ((sel: string) => sel.includes(":checked")
    ? [{ getAttribute: () => "analytics" }, { getAttribute: () => "marketing" }] : []) as never;
  await p.act("save");
  assert.deepEqual(p.events(), ["shown", "accept_all"]);
});

test("Escape counts as reject_all", async () => {
  const p = await page(on);
  await p.escape();
  assert.deepEqual(p.events(), ["shown", "reject_all"]);
});

test("reopening through data-cookie-settings sends reopened, not shown", async () => {
  const p = await page({ ...on });
  await p.act("accept");
  await p.reopen();
  assert.deepEqual(p.events(), ["shown", "accept_all", "reopened"]);
});

test("reopening after a choice does not send a second shown", async () => {
  const p = await page(on);
  await p.act("reject");
  const again = p.events().filter((e) => e === "shown").length;
  await p.reopen();
  assert.equal(p.events().filter((e) => e === "shown").length, again);
});

test("a failing fetch does not break the choice", async () => {
  const p = await page(on, { failStats: true });
  await p.act("accept");
  assert.equal(p.dialogs.length, 1);
  assert.equal(p.listeners.keydown, undefined, "the dialog closed and its key handler is gone");
});

test("a fetch that throws synchronously does not break the choice", async () => {
  const p = await page(on, { throwStats: true });
  assert.equal(p.dialogs.length, 1, "the banner still opened");
  await p.act("accept");
  assert.equal(p.listeners.keydown, undefined, "the choice was applied and the dialog closed");
});

test("an implied grant (outsideRegion grant) sends nothing", async () => {
  const p = await page({ ...on, geoMode: "edge", outsideRegion: "grant" }, { geo: false });
  assert.equal(p.stats().length, 0);
  assert.equal(p.dialogs.length, 0);
});

test("edge mode shows the banner and counts it when the region requires one", async () => {
  const p = await page({ ...on, geoMode: "edge" }, { geo: true });
  assert.deepEqual(p.events(), ["shown"]);
});
