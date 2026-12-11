// The banner client (public/cookie-consent.js) run against a minimal fake DOM.
// Run from the repository root:
//
//   node --test 'workers/cookie-consent/test/*.test.ts'
//
// #489: a gated script that calls gtag('config', …) runs the moment it is
// inserted, so the Consent Mode update must reach the dataLayer before any
// gated script is activated.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { runInNewContext } from "node:vm";

const client = readFileSync(join(import.meta.dirname, "..", "public", "cookie-consent.js"), "utf8");

// fakeScript is a <script type="text/plain"> whose activation is recorded in
// the dataLayer, the way an inline gtag('config', …) would land there.
function fakeScript(category: string, dataLayer: unknown[]) {
  const attrs = [
    { name: "type", value: "text/plain" },
    { name: "data-consent-category", value: category },
  ];
  const node = {
    attributes: attrs,
    text: "",
    getAttribute: (n: string) => attrs.find((a) => a.name === n)?.value ?? null,
    parentNode: {
      replaceChild: () => dataLayer.push(["config", category]),
    },
  };
  return node;
}

function run(stored: string[], withGtag = true) {
  const dataLayer: unknown[] = [];
  const cookie = "ssg_consent=" + encodeURIComponent(JSON.stringify({ v: "1", t: Date.now(), c: stored }));
  const gated = fakeScript("analytics", dataLayer);
  const document = {
    readyState: "complete",
    cookie,
    documentElement: { getAttribute: () => "en" },
    getElementById: () => null,
    querySelectorAll: () => [gated],
    createElement: () => ({ setAttribute() {}, text: "" }),
    addEventListener() {},
    dispatchEvent() {},
  };
  const window: Record<string, unknown> = { dataLayer };
  if (withGtag) window.gtag = (...args: unknown[]) => dataLayer.push(args);
  runInNewContext(client, {
    window, document, location: { protocol: "https:" },
    CustomEvent: class { type: string; constructor(type: string) { this.type = type; } },
    console,
  });
  return withGtag ? dataLayer : { dataLayer, window };
}

test("a stored choice updates Consent Mode before gated scripts run (#489)", () => {
  const layer = run(["necessary", "analytics"]) as unknown[];
  const update = layer.findIndex((e) => Array.isArray(e) && e[0] === "consent" && e[1] === "update");
  const config = layer.findIndex((e) => Array.isArray(e) && e[0] === "config");
  assert.ok(update >= 0, "consent update sent");
  assert.ok(config >= 0, "gated analytics script activated");
  assert.ok(update < config, `consent update at ${update} must come before the gated script at ${config}`);
  assert.equal((layer[update] as [string, string, Record<string, string>])[2].analytics_storage, "granted");
});

test("a category not granted leaves its script gated", () => {
  const layer = run(["necessary"]) as unknown[];
  assert.equal(layer.findIndex((e) => Array.isArray(e) && e[0] === "config"), -1);
});

// The theme may not define gtag (Tag Manager only): the client falls back to
// the standard shim, so the update still reaches the dataLayer.
test("without a page gtag the client installs the standard shim and still sends the update", () => {
  const { dataLayer, window } = run(["necessary", "analytics"], false) as { dataLayer: unknown[]; window: Record<string, unknown> };
  assert.equal(typeof window.gtag, "function");
  const update = dataLayer.find((e) => e && (e as ArrayLike<unknown>)[0] === "consent") as ArrayLike<unknown>;
  assert.ok(update, "consent update queued in the dataLayer");
  assert.equal(update[1], "update");
  assert.equal((update[2] as Record<string, string>).analytics_storage, "granted");
  assert.equal((update[2] as Record<string, string>).ad_storage, "denied");
});

test("a page-defined gtag is kept, not replaced by the shim", () => {
  const dataLayer: unknown[] = [];
  const own = (...args: unknown[]) => dataLayer.push(["own", ...args]);
  const document = {
    readyState: "complete",
    cookie: "ssg_consent=" + encodeURIComponent(JSON.stringify({ v: "1", t: Date.now(), c: ["necessary"] })),
    documentElement: { getAttribute: () => "en" },
    getElementById: () => null,
    querySelectorAll: () => [],
    createElement: () => ({ setAttribute() {}, text: "" }),
    addEventListener() {},
    dispatchEvent() {},
  };
  const window: Record<string, unknown> = { dataLayer, gtag: own };
  runInNewContext(client, {
    window, document, location: { protocol: "https:" },
    CustomEvent: class { type: string; constructor(type: string) { this.type = type; } },
    console,
  });
  assert.equal(window.gtag, own);
  assert.ok(dataLayer.some((e) => Array.isArray(e) && e[0] === "own" && e[1] === "consent"));
});
