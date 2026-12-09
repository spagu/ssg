// reloadOnRevoke: reload the page after an explicit choice that withdraws a
// category that was granted before. Never on load, never on a first grant.
import { test } from "node:test";
import assert from "node:assert/strict";
import { harness } from "./consent-harness.ts";

const categories = [{ id: "necessary", required: true }, { id: "analytics" }, { id: "marketing" }];
const on = { geoMode: "always", reloadOnRevoke: true, logEndpoint: "/api/consent/log", categories };
const reopen = (h: { window: Record<string, unknown> }) => (h.window.ssgConsent as { open(): void }).open();

test("withdrawing a previously granted category reloads, after the log request", async () => {
  const h = await harness({ config: on, stored: { c: ["necessary", "analytics"] } });
  reopen(h);
  h.click("reject");
  assert.equal(h.reloads(), 1);
  const log = h.fetches.find((f) => f.url === "/api/consent/log");
  assert.ok(log, "log request sent before the reload");
  assert.equal(log.keepalive, true);
});

test("a first accept does not reload", async () => {
  const h = await harness({ config: on });
  h.click("accept");
  assert.equal(h.reloads(), 0);
});

test("a first reject with nothing granted before does not reload", async () => {
  const h = await harness({ config: on });
  h.click("reject");
  assert.equal(h.reloads(), 0);
});

test("a choice that only adds categories does not reload", async () => {
  const h = await harness({ config: on, stored: { c: ["necessary"] } });
  reopen(h);
  h.click("accept");
  assert.equal(h.reloads(), 0);
});

test("reapply on page load does not reload", async () => {
  const h = await harness({ config: on, stored: { c: ["necessary", "analytics"] } });
  assert.equal(h.reloads(), 0);
});

test("an outdated stored choice counts as nothing granted before", async () => {
  const h = await harness({ config: { ...on, version: "2" }, stored: { c: ["necessary", "analytics"], v: "1" } });
  h.click("reject");
  assert.equal(h.reloads(), 0);
});

test("a per-category flag limits the reload to that category", async () => {
  const cats = [{ id: "necessary", required: true }, { id: "analytics" }, { id: "marketing", reloadOnRevoke: true }];
  const cfg = { geoMode: "always", categories: cats };
  const a = await harness({ config: cfg, stored: { c: ["necessary", "analytics"] } });
  reopen(a);
  a.click("reject");
  assert.equal(a.reloads(), 0, "analytics has no flag");
  const b = await harness({ config: cfg, stored: { c: ["necessary", "marketing"] } });
  reopen(b);
  b.click("reject");
  assert.equal(b.reloads(), 1);
});

test("an implied grant followed by reject reloads", async () => {
  const h = await harness({ config: { ...on, geoMode: "edge", outsideRegion: "grant" }, geo: { required: false } });
  assert.equal(h.api().granted("analytics"), true);
  reopen(h);
  h.click("reject");
  assert.equal(h.reloads(), 1);
  assert.equal(h.api().granted("analytics"), false, "the implied grant ends with the explicit choice");
});

test("the key off (default) never reloads", async () => {
  const h = await harness({ config: { geoMode: "always", categories }, stored: { c: ["necessary", "analytics"] } });
  reopen(h);
  h.click("reject");
  assert.equal(h.reloads(), 0);
});
