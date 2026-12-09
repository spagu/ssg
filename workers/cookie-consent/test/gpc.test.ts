// Global Privacy Control: gpc "honor" removes gpcCategories from every grant.
import { test } from "node:test";
import assert from "node:assert/strict";
import { harness } from "./consent-harness.ts";

const categories = [
  { id: "necessary", required: true },
  { id: "analytics" },
  { id: "marketing" },
  { id: "preferences" },
];
const honor = { geoMode: "always", gpc: "honor", categories };

test("accept all with GPC honoured grants everything except marketing", async () => {
  const h = await harness({ config: honor, gpc: true });
  h.click("accept");
  assert.deepEqual(h.storedValue().c, ["necessary", "analytics", "preferences"]);
  assert.equal(h.api().granted("marketing"), false);
  assert.equal(h.api().granted("analytics"), true);
  assert.deepEqual(h.activated, []); // the gated script is a marketing one
});

test("the log record carries the effective categories", async () => {
  const h = await harness({ config: { ...honor, logEndpoint: "/api/consent/log" }, gpc: true });
  h.click("accept");
  const log = h.fetches.find((f) => f.url === "/api/consent/log");
  assert.deepEqual(log?.body?.categories, ["necessary", "analytics", "preferences"]);
});

test("gpcCategories overrides the default list", async () => {
  const h = await harness({ config: { ...honor, gpcCategories: ["analytics", "marketing"] }, gpc: true });
  h.click("accept");
  assert.deepEqual(h.storedValue().c, ["necessary", "preferences"]);
});

test("a required category in gpcCategories is still granted", async () => {
  const h = await harness({ config: { ...honor, gpcCategories: ["necessary"] }, gpc: true });
  h.click("accept");
  assert.ok(h.storedValue().c.includes("necessary"));
});

test("a non-array gpcCategories falls back to marketing", async () => {
  const h = await harness({ config: { ...honor, gpcCategories: "marketing" }, gpc: true });
  h.click("accept");
  assert.deepEqual(h.storedValue().c, ["necessary", "analytics", "preferences"]);
});

test("a stored choice that includes marketing is filtered but not rewritten", async () => {
  const h = await harness({
    config: honor, gpc: true, stored: { c: ["necessary", "marketing", "analytics"] },
  });
  assert.equal(h.api().granted("marketing"), false);
  assert.equal(h.api().granted("analytics"), true);
  assert.deepEqual(h.activated, []);
  assert.deepEqual(h.storedValue().c, ["necessary", "marketing", "analytics"]);
  assert.equal(h.rawWrites.length, 0, "the cookie is not written on reapply");
});

test("Consent Mode is updated as denied for the blocked category", async () => {
  const h = await harness({ config: honor, gpc: true, stored: { c: ["necessary", "marketing"] } });
  const layer = h.window.dataLayer as { consent?: string[] }[];
  assert.deepEqual([...(layer.find((e) => e.consent)?.consent ?? [])], ["necessary"]);
});

test("outsideRegion grant excludes the blocked categories from the implied grant", async () => {
  const h = await harness({
    config: { ...honor, geoMode: "edge", outsideRegion: "grant" }, gpc: true, geo: { required: false },
  });
  assert.equal(h.api().granted("analytics"), true);
  assert.equal(h.api().granted("preferences"), true);
  assert.equal(h.api().granted("marketing"), false);
  assert.deepEqual(h.activated, []);
  assert.equal(h.rawWrites.length, 0);
});

test("the dialog shows blocked toggles off, disabled and with the translated note", async () => {
  const h = await harness({ config: honor, gpc: true });
  const html = h.dialogs[0].innerHTML;
  assert.match(html, /data-cat="marketing" disabled>/);
  assert.match(html, /data-cat="analytics" >/);
  assert.match(html, /Global Privacy Control/);
  assert.equal(html.split("ssg-cc-gpc").length - 1, 1);
});

test("the dialog note follows the page language", async () => {
  const h = await harness({
    config: { ...honor, defaultLang: "xx", i18n: { en: { gpcNote: "GPC is on." } } }, gpc: true,
  });
  assert.match(h.dialogs[0].innerHTML, /GPC is on\./);
});

test("ssgConsent.gpc is true only when honoured and signalled", async () => {
  assert.equal((await harness({ config: honor, gpc: true })).api().gpc, true);
  assert.equal((await harness({ config: honor, gpc: false })).api().gpc, false);
  assert.equal((await harness({ config: honor })).api().gpc, false, "no navigator at all");
  assert.equal((await harness({ config: { ...honor, gpc: "ignore" }, gpc: true })).api().gpc, false);
});

test("gpc ignore (default): everything is granted as before, even with the signal", async () => {
  for (const config of [{ geoMode: "always", categories }, { ...honor, gpc: "ignore" }]) {
    const h = await harness({ config, gpc: true });
    assert.doesNotMatch(h.dialogs[0].innerHTML, /ssg-cc-gpc/);
    h.click("accept");
    assert.deepEqual(h.storedValue().c, ["necessary", "analytics", "marketing", "preferences"]);
    assert.equal(h.api().granted("marketing"), true);
  }
});

test("gpc honor without the signal changes nothing", async () => {
  const h = await harness({ config: honor, gpc: false });
  h.click("accept");
  assert.equal(h.storedValue().c.length, 4);
});

test("GPC with a marketing cookie declared: the cookie is removed on load", async () => {
  const cats = [
    { id: "necessary", required: true },
    { id: "marketing", cookies: [{ name: "_ad" }] },
  ];
  const h = await harness({
    config: { geoMode: "always", gpc: "honor", categories: cats }, gpc: true,
    stored: { c: ["necessary", "marketing"] }, cookies: ["_ad=1"],
  });
  assert.ok(h.writes.some((w) => w.name === "_ad" && w.expired));
});
