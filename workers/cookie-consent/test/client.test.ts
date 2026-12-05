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

function run(stored: string[]) {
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
  const window: Record<string, unknown> = {
    dataLayer,
    gtag: (...args: unknown[]) => dataLayer.push(args),
  };
  runInNewContext(client, {
    window, document, location: { protocol: "https:" },
    CustomEvent: class { type: string; constructor(type: string) { this.type = type; } },
    console,
  });
  return dataLayer;
}

test("a stored choice updates Consent Mode before gated scripts run (#489)", () => {
  const layer = run(["necessary", "analytics"]);
  const update = layer.findIndex((e) => Array.isArray(e) && e[0] === "consent" && e[1] === "update");
  const config = layer.findIndex((e) => Array.isArray(e) && e[0] === "config");
  assert.ok(update >= 0, "consent update sent");
  assert.ok(config >= 0, "gated analytics script activated");
  assert.ok(update < config, `consent update at ${update} must come before the gated script at ${config}`);
  assert.equal((layer[update] as [string, string, Record<string, string>])[2].analytics_storage, "granted");
});

test("a category not granted leaves its script gated", () => {
  const layer = run(["necessary"]);
  assert.equal(layer.findIndex((e) => Array.isArray(e) && e[0] === "config"), -1);
});
