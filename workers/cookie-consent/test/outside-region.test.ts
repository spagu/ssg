// outsideRegion: what the banner client does where geoMode "edge" says the
// banner is not required. Run from the repository root:
//
//   node --test 'workers/cookie-consent/test/*.test.ts'
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { runInNewContext } from "node:vm";

const client = readFileSync(join(import.meta.dirname, "..", "public", "cookie-consent.js"), "utf8");

interface Opts {
  config: Record<string, unknown>;
  geo?: { required: boolean } | "fail";
  stored?: string[];
}

// harness drives the script with a fake DOM and a fake fetch, and records the
// ordered log of effects: consent update, DOM event, gated script activation,
// banner and cookie write. Fetch URLs are kept separately.
async function harness(o: Opts) {
  const events: string[] = [];
  const dataLayer: unknown[] = [];
  const gated = {
    attributes: [
      { name: "type", value: "text/plain" },
      { name: "data-consent-category", value: "analytics" },
    ],
    text: "",
    getAttribute(n: string) { return this.attributes.find((a) => a.name === n)?.value ?? null; },
    parentNode: { replaceChild: () => events.push("activate") },
  };
  let cookie = o.stored
    ? "ssg_consent=" + encodeURIComponent(JSON.stringify({ v: "1", t: Date.now(), c: o.stored }))
    : "";
  const makeEl = (): Record<string, unknown> => ({
    setAttribute() {}, text: "", innerHTML: "", addEventListener() {},
    querySelectorAll: () => [], querySelector: () => null,
  });
  const document = {
    readyState: "complete",
    get cookie() { return cookie; },
    set cookie(v: string) { cookie = v; events.push("cookieWrite"); },
    documentElement: { getAttribute: () => "en" },
    body: { appendChild: () => events.push("banner") },
    getElementById: () => ({ textContent: JSON.stringify(o.config) }),
    querySelector: () => null,
    querySelectorAll: () => [gated],
    createElement: makeEl,
    addEventListener() {},
    dispatchEvent: () => events.push("domEvent"),
  };
  const window: Record<string, unknown> = {
    dataLayer,
    gtag: (...a: unknown[]) => {
      if (a[0] === "consent") events.push("consentUpdate");
    },
  };
  const fetches: string[] = [];
  const fetch = (url: string) => {
    fetches.push(url);
    if (url === "/api/consent/geo") {
      if (o.geo === "fail") return Promise.reject(new Error("down"));
      return Promise.resolve({ ok: true, json: () => Promise.resolve(o.geo ?? { required: true }) });
    }
    return Promise.resolve({ ok: true });
  };
  runInNewContext(client, {
    window, document, fetch, location: { protocol: "https:" }, console,
    CustomEvent: class { type: string; constructor(type: string) { this.type = type; } },
  });
  await new Promise((r) => setImmediate(r));
  return {
    events, fetches,
    granted: (c: string) => (window.ssgConsent as { granted(c: string): boolean }).granted(c),
  };
}

const edge = { geoMode: "edge", logEndpoint: "/api/consent/log" };

test("grant outside the region: signal, then activation, nothing stored or logged, no banner", async () => {
  const h = await harness({ config: { ...edge, outsideRegion: "grant" }, geo: { required: false } });
  // No cookieWrite and no banner in the log; consent update precedes activation (#489).
  assert.deepEqual(h.events, ["consentUpdate", "domEvent", "activate"]);
  assert.equal(h.fetches.includes("/api/consent/log"), false);
});

test("ssgConsent.granted is true for every category in the implied state", async () => {
  const h = await harness({ config: { ...edge, outsideRegion: "grant" }, geo: { required: false } });
  assert.equal(h.granted("analytics"), true);
  assert.equal(h.granted("marketing"), true);
  assert.equal(h.granted("unknown"), false);
});

for (const [name, config] of [
  ["default", edge],
  ["deny", { ...edge, outsideRegion: "deny" }],
  ["an unknown value", { ...edge, outsideRegion: "maybe" }],
] as const) {
  test(`${name} outside the region: nothing activates, no banner`, async () => {
    const h = await harness({ config, geo: { required: false } });
    assert.deepEqual(h.events, []);
    assert.equal(h.granted("analytics"), false);
  });
}

test("grant where the banner is required: banner shown, nothing implied", async () => {
  const h = await harness({ config: { ...edge, outsideRegion: "grant" }, geo: { required: true } });
  assert.deepEqual(h.events, ["banner"]);
  assert.equal(h.granted("analytics"), false);
});

test("grant with a failing geo endpoint still fails safe to the banner", async () => {
  const h = await harness({ config: { ...edge, outsideRegion: "grant" }, geo: "fail" });
  assert.deepEqual(h.events, ["banner"]);
});

test("a stored choice wins over outsideRegion grant", async () => {
  const h = await harness({
    config: { ...edge, outsideRegion: "grant" }, geo: { required: false }, stored: ["necessary"],
  });
  // Only the stored necessary-only choice is re-signalled; analytics stays gated.
  assert.deepEqual(h.events, ["consentUpdate", "domEvent"]);
  assert.equal(h.granted("analytics"), false);
  assert.ok(!h.fetches.includes("/api/consent/geo"));
});

test("geoMode always ignores outsideRegion", async () => {
  const h = await harness({ config: { geoMode: "always", outsideRegion: "grant" } });
  assert.deepEqual(h.events, ["banner"]);
  assert.equal(h.fetches.length, 0);
  assert.equal(h.granted("analytics"), false);
});
