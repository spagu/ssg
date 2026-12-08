// Consent record id: generated on an explicit choice when logEndpoint is set,
// kept in the stored value and sent with the log POST.
import { test } from "node:test";
import assert from "node:assert/strict";
import { harness } from "./consent-harness.ts";

const categories = [{ id: "necessary", required: true }, { id: "analytics" }];
const logged = { geoMode: "always", logEndpoint: "/api/consent/log", categories };
const UUID = "11111111-2222-4333-8444-555555555555";

test("randomUUID is used when available: stored, logged, exposed", async () => {
  const h = await harness({ config: logged, crypto: "uuid" });
  assert.equal(h.api().id(), null);
  h.click("accept");
  assert.equal(h.storedValue().id, UUID);
  assert.equal(h.api().id(), UUID);
  const log = h.fetches.find((f) => f.url === "/api/consent/log");
  assert.equal(log?.body?.id, UUID);
  assert.deepEqual(log?.body?.categories, ["necessary", "analytics"]);
});

test("getRandomValues is the fallback and yields 32 hex characters", async () => {
  const h = await harness({ config: logged, crypto: "values" });
  h.click("reject");
  assert.equal(h.storedValue().id, "ab".repeat(16));
});

test("no crypto at all: no id anywhere, and the choice still works", async () => {
  const h = await harness({ config: logged, crypto: "none" });
  h.click("accept");
  assert.equal("id" in h.storedValue(), false);
  assert.equal(h.api().id(), null);
  const log = h.fetches.find((f) => f.url === "/api/consent/log");
  assert.equal(log && "id" in (log.body ?? {}), false);
  assert.deepEqual(h.storedValue().c, ["necessary", "analytics"]);
});

test("a crypto that throws yields no id", async () => {
  const bad = await harness({ config: logged, crypto: "throws" });
  bad.click("accept");
  assert.equal(bad.api().id(), null);
});

test("without logEndpoint no id is generated", async () => {
  const h = await harness({ config: { geoMode: "always", categories }, crypto: "uuid" });
  h.click("accept");
  assert.equal("id" in h.storedValue(), false);
  assert.equal(h.fetches.length, 0);
});

test("a value stored before ids existed stays valid", async () => {
  const h = await harness({ config: logged, stored: { c: ["necessary", "analytics"] }, crypto: "uuid" });
  assert.equal(h.dialogs.length, 0, "no banner: the old value is accepted");
  assert.equal(h.api().granted("analytics"), true);
  assert.equal(h.api().id(), null);
  assert.equal(h.rawWrites.length, 0);
});

test("a stored id is kept on load and a new explicit choice replaces it", async () => {
  const h = await harness({ config: logged, stored: { c: ["necessary"], id: "old-id" }, crypto: "uuid" });
  assert.equal(h.api().id(), "old-id");
  (h.window.ssgConsent as { open(): void }).open();
  h.click("accept");
  assert.equal(h.api().id(), UUID);
});

test("a non-string id in the stored value is ignored", async () => {
  const h = await harness({ config: logged, stored: { c: ["necessary"], id: 5 as never } });
  assert.equal(h.api().id(), null);
});
