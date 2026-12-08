// ssgConsent.granted() and id() follow the validity of the stored choice.
import { test } from "node:test";
import assert from "node:assert/strict";
import { harness } from "./consent-harness.ts";

const categories = [{ id: "necessary", required: true }, { id: "analytics" }];
const DAY = 24 * 60 * 60 * 1000;

test("a valid stored choice is granted and its id is exposed", async () => {
  const h = await harness({ config: { geoMode: "always", categories }, stored: { c: ["necessary", "analytics"], id: "abc" } });
  assert.equal(h.api().granted("analytics"), true);
  assert.equal(h.api().id(), "abc");
});

test("a choice stored under another policy version is not granted", async () => {
  const h = await harness({ config: { geoMode: "always", version: "2", categories }, stored: { c: ["necessary", "analytics"], id: "abc", v: "1" } });
  assert.equal(h.dialogs.length, 1, "the banner asks again");
  assert.equal(h.api().granted("analytics"), false);
  assert.equal(h.api().id(), null);
});

test("an expired stored choice is not granted", async () => {
  const h = await harness({ config: { geoMode: "always", expiryDays: 10, categories }, stored: { c: ["necessary", "analytics"], id: "abc", t: Date.now() - 11 * DAY } });
  assert.equal(h.dialogs.length, 1);
  assert.equal(h.api().granted("analytics"), false);
  assert.equal(h.api().id(), null);
});
