// Consent model per category: `mode` ("opt-in" | "opt-out") and `jurisdictions`.
// Run from the repository root:
//
//   node --test 'workers/cookie-consent/test/*.test.ts'
import { test } from "node:test";
import assert from "node:assert/strict";
import { harness } from "./consent-harness.ts";

const cats = (stat: Record<string, unknown>) => [
  { id: "necessary", required: true },
  { id: "analytics" },
  { id: "statistics", ...stat },
];
const edge = { geoMode: "edge", logEndpoint: "/api/consent/log" };
const base = { gatedCategory: "statistics" };
const toggleOn = (h: { dialogs: { innerHTML: string }[] }) =>
  /data-cat="statistics" checked>/.test(h.dialogs[0].innerHTML);
const reopen = (h: { window: Record<string, unknown> }) => (h.window.ssgConsent as { open(): void }).open();

test("opt-out without jurisdictions applies everywhere, with no geo call", async () => {
  const h = await harness({ ...base, config: { geoMode: "always", logEndpoint: "/l", categories: cats({ mode: "opt-out" }) } });
  assert.equal(h.api().granted("statistics"), true);
  assert.equal(h.api().granted("analytics"), false);
  assert.equal(h.fetches.length, 0);
  assert.deepEqual(h.activated, ["statistics"]);
});

test("opt-in is the default and an unknown mode is opt-in", async () => {
  for (const mode of [undefined, "opt-in", "maybe", 1, null]) {
    const h = await harness({ ...base, config: { geoMode: "always", categories: cats({ mode }) } });
    assert.equal(h.api().granted("statistics"), false, String(mode));
    assert.deepEqual(h.order, ["banner"]);
    assert.equal(toggleOn(h), false);
  }
});

test("implied grant: signal before activation, then the banner; nothing stored, nothing logged", async () => {
  const h = await harness({ ...base, config: { geoMode: "always", logEndpoint: "/api/consent/log", categories: cats({ mode: "opt-out" }) } });
  assert.deepEqual(h.order, ["signal", "activate", "banner"]);
  assert.equal(h.writes.length, 0);
  assert.equal(h.jar.has("ssg_consent"), false);
  assert.equal(h.fetches.some((f) => f.url === "/api/consent/log"), false);
});

test("the banner is shown and the opt-out toggle starts on; opt-in toggles stay off", async () => {
  const h = await harness({ ...base, config: { geoMode: "always", categories: cats({ mode: "opt-out" }) } });
  assert.equal(h.dialogs.length, 1);
  assert.equal(toggleOn(h), true);
  assert.equal(/data-cat="analytics" >/.test(h.dialogs[0].innerHTML), true);
});

test("jurisdictions: matching country applies (case-insensitive)", async () => {
  for (const list of [["GB"], ["gb", "DE"], [" gb "]]) {
    const h = await harness({ ...base, config: { ...edge, categories: cats({ mode: "opt-out", jurisdictions: list }) }, geo: { required: true, country: "GB" } });
    assert.equal(h.api().granted("statistics"), true, JSON.stringify(list));
    assert.equal(toggleOn(h), true);
  }
});

test("jurisdictions: a lower-case country from the edge still matches", async () => {
  const h = await harness({ ...base, config: { ...edge, categories: cats({ mode: "opt-out", jurisdictions: ["GB"] }) }, geo: { required: true, country: "gb" } });
  assert.equal(h.api().granted("statistics"), true);
});

test("jurisdictions: another country is opt-in", async () => {
  const h = await harness({ ...base, config: { ...edge, categories: cats({ mode: "opt-out", jurisdictions: ["GB"] }) }, geo: { required: true, country: "DE" } });
  assert.equal(h.api().granted("statistics"), false);
  assert.deepEqual(h.order, ["banner"]);
  assert.equal(toggleOn(h), false);
});

for (const country of ["", "XX", "T1", undefined, "GBR", "1B"]) {
  test(`jurisdictions: unknown country (${String(country)}) is opt-in`, async () => {
    const h = await harness({ ...base, config: { ...edge, categories: cats({ mode: "opt-out", jurisdictions: ["GB", "XX", "T1", ""] }) }, geo: { required: true, country } });
    assert.equal(h.api().granted("statistics"), false);
    assert.deepEqual(h.order, ["banner"]);
  });
}

test("jurisdictions: a failing geo call is opt-in and the banner is shown", async () => {
  const h = await harness({ ...base, config: { ...edge, categories: cats({ mode: "opt-out", jurisdictions: ["GB"] }) }, geo: "fail" });
  assert.equal(h.api().granted("statistics"), false);
  assert.deepEqual(h.order, ["banner"]);
});

test("jurisdictions with geoMode always: opt-in, no second network call", async () => {
  const h = await harness({ ...base, config: { geoMode: "always", categories: cats({ mode: "opt-out", jurisdictions: ["GB"] }) } });
  assert.equal(h.api().granted("statistics"), false);
  assert.equal(h.fetches.length, 0);
});

test("an opt-out without jurisdictions applies with geoMode edge and any country", async () => {
  const h = await harness({ ...base, config: { ...edge, categories: cats({ mode: "opt-out" }) }, geo: { required: true, country: "DE" } });
  assert.equal(h.api().granted("statistics"), true);
  assert.equal(h.fetches.filter((f) => f.url === "/api/consent/geo").length, 1);
});

test("empty jurisdictions means everywhere; a malformed value means nowhere", async () => {
  const geo = { required: true, country: "GB" };
  const empty = await harness({ ...base, config: { ...edge, categories: cats({ mode: "opt-out", jurisdictions: [] }) }, geo });
  assert.equal(empty.api().granted("statistics"), true);
  for (const bad of ["GB", null, 5, { GB: 1 }, true]) {
    const h = await harness({ ...base, config: { ...edge, categories: cats({ mode: "opt-out", jurisdictions: bad }) }, geo });
    assert.equal(h.api().granted("statistics"), false, JSON.stringify(bad));
  }
  const junk = await harness({ ...base, config: { ...edge, categories: cats({ mode: "opt-out", jurisdictions: [5, null, {}] }) }, geo });
  assert.equal(junk.api().granted("statistics"), false);
});

test("reject all stores the opt-out category off, and that wins on the next load", async () => {
  const config = { geoMode: "always", categories: cats({ mode: "opt-out" }) };
  const h = await harness({ ...base, config });
  h.click("reject");
  assert.deepEqual(h.storedValue().c, ["necessary"]);
  assert.equal(h.api().granted("statistics"), false);
  const next = await harness({ ...base, config, stored: { c: h.storedValue().c } });
  assert.equal(next.api().granted("statistics"), false);
  assert.deepEqual(next.activated, []);
  assert.equal(next.dialogs.length, 0);
});

test("Escape-equivalent and save: the toggles decide, accept all grants", async () => {
  const config = { geoMode: "always", categories: cats({ mode: "opt-out" }) };
  const on = await harness({ ...base, config });
  (on.dialogs[0] as unknown as { querySelectorAll: () => unknown[] }).querySelectorAll =
    () => [{ getAttribute: () => "statistics" }];
  on.click("save");
  assert.deepEqual(on.storedValue().c, ["necessary", "statistics"]);
  const off = await harness({ ...base, config });
  off.click("save"); // the fake dialog reports no checked toggle
  assert.deepEqual(off.storedValue().c, ["necessary"]);
  const all = await harness({ ...base, config });
  all.click("accept");
  assert.deepEqual(all.storedValue().c, ["necessary", "analytics", "statistics"]);
});

test("a stored rejection wins; a stored grant is reapplied once", async () => {
  const config = { ...edge, categories: cats({ mode: "opt-out" }) };
  const rejected = await harness({ ...base, config, stored: { c: ["necessary"] }, geo: { required: true, country: "GB" } });
  assert.equal(rejected.api().granted("statistics"), false);
  assert.equal(rejected.fetches.some((f) => f.url === "/api/consent/geo"), false);
  const granted = await harness({ ...base, config, stored: { c: ["necessary", "statistics"] } });
  assert.equal(granted.api().granted("statistics"), true);
  assert.deepEqual(granted.activated, ["statistics"]);
});

test("reopening after a stored choice does not pre-check the opt-out toggle", async () => {
  const h = await harness({ ...base, config: { geoMode: "always", categories: cats({ mode: "opt-out" }) } });
  h.click("reject");
  reopen(h);
  assert.equal(/data-cat="statistics" checked/.test(h.dialogs[1].innerHTML), false);
});

test("not required + outsideRegion deny: the applicable opt-out is granted, no banner", async () => {
  const config = { ...edge, outsideRegion: "deny", categories: cats({ mode: "opt-out", jurisdictions: ["US"] }) };
  const h = await harness({ ...base, config, geo: { required: false, country: "US" } });
  assert.equal(h.api().granted("statistics"), true);
  assert.equal(h.api().granted("analytics"), false);
  assert.deepEqual(h.order, ["signal", "activate"]);
  assert.equal(h.writes.length, 0);
  const other = await harness({ ...base, config, geo: { required: false, country: "CA" } });
  assert.equal(other.api().granted("statistics"), false);
  assert.deepEqual(other.order, []);
});

test("outsideRegion grant grants everything, opt-out or not", async () => {
  const h = await harness({ ...base, config: { ...edge, outsideRegion: "grant", categories: cats({ mode: "opt-out", jurisdictions: ["GB"] }) }, geo: { required: false, country: "US" } });
  assert.equal(h.api().granted("statistics"), true);
  assert.equal(h.api().granted("analytics"), true);
});

test("GPC removes an opt-out gpcCategory: not granted, not activated, toggle off", async () => {
  const config = { geoMode: "always", gpc: "honor", gpcCategories: ["statistics"], categories: cats({ mode: "opt-out" }) };
  const h = await harness({ ...base, config, gpc: true });
  assert.equal(h.api().granted("statistics"), false);
  assert.deepEqual(h.activated, []);
  assert.equal(/data-cat="statistics" checked/.test(h.dialogs[0].innerHTML), false);
  const ignored = await harness({ ...base, config: { ...config, gpc: "ignore" }, gpc: true });
  assert.equal(ignored.api().granted("statistics"), true);
});

test("a required category ignores mode", async () => {
  const config = { geoMode: "always", categories: [{ id: "necessary", required: true, mode: "opt-out" }, { id: "analytics" }] };
  const h = await harness({ ...base, config });
  assert.deepEqual(h.order, ["banner"]);
  assert.equal(h.api().granted("necessary"), false);
});

test("reloadOnRevoke: rejecting an implied opt-out category reloads", async () => {
  const config = { geoMode: "always", reloadOnRevoke: true, categories: cats({ mode: "opt-out" }) };
  const h = await harness({ ...base, config });
  h.click("reject");
  assert.equal(h.reloads(), 1);
  const keep = await harness({ ...base, config });
  keep.click("accept");
  assert.equal(keep.reloads(), 0);
});
