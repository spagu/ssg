// A campaign to pending subscribers (#468) through the API: the segment's
// status, {{confirm_url}} allowed there only (and required there), the
// preview and the test send with the preview token, the recipient count.
import { test } from "node:test";
import assert from "node:assert/strict";
import { PREVIEW_TOKEN, hasConfirm } from "../src/campaign-actions.ts";
import { call, fakeFetch, mailEnv } from "./campaign-fixtures.ts";

type Env = ReturnType<typeof mailEnv>;
const CONFIRM = `https://example.com/api/newsletter/confirm?token=${PREVIEW_TOKEN}`;
const PENDING = { status: "pending", languages: [], tags: [], tagMode: "any" };
const create = async (env: Env, body: Record<string, unknown>) => (await call(env, "POST", "", { subject: "Still with us?", ...body })).body;

test("segment.status: stored and answered; anything but confirmed / pending refused; absent = confirmed", async () => {
  const env = mailEnv();
  const c = await create(env, { body: "[Yes]({{confirm_url}})", segment: { status: "pending" } });
  assert.deepEqual(c.segment, PENDING);
  const bad = await call(env, "POST", "", { segment: { status: "unsubscribed" } });
  assert.deepEqual([bad.status, bad.body.error, bad.body.detail], [400, "invalid_input", 'segment.status must be "confirmed" or "pending"']);
  // A segment stored before #468 has no status: it is read as confirmed.
  env.NEWSLETTER_DB.sqlite.prepare("UPDATE campaigns SET segment = ? WHERE id = ?").run('{"languages":[],"tags":[],"tagMode":"any"}', c.id);
  assert.equal((await call(env, "GET", `/${c.id}`)).body.segment.status, "confirmed");
});

test("preview and test send: {{confirm_url}} renders with the preview token; recipients are the pending ones", async () => {
  const env = mailEnv();
  const c = await create(env, { body: "[Yes, keep me]({{confirm_url}})", segment: { status: "pending" } });
  const p = await call(env, "POST", `/${c.id}/preview`, {});
  assert.equal(p.status, 200);
  assert.ok(hasConfirm(p.body, CONFIRM), "both parts carry the dummy confirm link");
  assert.deepEqual(p.body.recipients, { total: 1, byLanguage: { en: 1 } });
  const f = fakeFetch();
  try {
    const t = await call(env, "POST", `/${c.id}/test`, { to: "me@example.com" });
    assert.equal(t.status, 200);
    assert.ok(String(f.calls[0].body.html).includes(CONFIRM));
  } finally {
    f.restore();
  }
});

test("schedule: {{confirm_url}} only to pending subscribers, and a pending campaign must carry it", async () => {
  const env = mailEnv();
  const outside = await create(env, { body: "[Yes]({{confirm_url}})" });
  const r1 = await call(env, "POST", `/${outside.id}/schedule`, {});
  assert.deepEqual([r1.status, r1.body.error], [400, "confirm_url_not_pending"]);
  const inSubject = await create(env, { subject: "{{confirm_url}}", body: "Hi" });
  assert.equal((await call(env, "POST", `/${inSubject.id}/schedule`, {})).body.error, "confirm_url_not_pending");

  const without = await create(env, { body: "Hello", segment: { status: "pending" } });
  const r2 = await call(env, "POST", `/${without.id}/schedule`, {});
  assert.deepEqual([r2.status, r2.body.error], [400, "missing_confirm_url"]);
  // A hand-written text version without the link leaves the text part without it.
  const textless = await create(env, { body: "[Yes]({{confirm_url}})", textOverride: "Plain words", segment: { status: "pending" } });
  assert.equal((await call(env, "POST", `/${textless.id}/schedule`, {})).body.error, "missing_confirm_url");

  const ok = await create(env, { body: "[Yes]({{confirm_url}})", textOverride: "Yes: {{confirm_url}}", segment: { status: "pending" } });
  const r3 = await call(env, "POST", `/${ok.id}/schedule`, {});
  assert.equal(r3.status, 200);
  assert.deepEqual([r3.body.status, r3.body.recipients.total], ["scheduled", 1]);
});

test("schedule: an empty pending segment names its status", async () => {
  const env = mailEnv();
  const c = await create(env, { body: "[Yes]({{confirm_url}})", segment: { status: "pending", tags: ["offers"] } });
  const r = await call(env, "POST", `/${c.id}/schedule`, {});
  assert.deepEqual([r.status, r.body.error, r.body.detail], [400, "empty_segment", "no pending subscriber matches the segment"]);
});

test("hasConfirm: the html and the text part are each required", () => {
  const m = { subject: "", html: CONFIRM, text: CONFIRM, headers: {} };
  assert.equal(hasConfirm(m, CONFIRM), true);
  assert.equal(hasConfirm({ ...m, html: "" }, CONFIRM), false);
  assert.equal(hasConfirm({ ...m, text: "" }, CONFIRM), false);
});
