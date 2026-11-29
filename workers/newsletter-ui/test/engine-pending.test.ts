// A campaign to pending subscribers (#468): the engine mails pending rows
// only, minus suppressions, at the same rate; {{confirm_url}} carries each
// reader's own token and is never rewritten; confirm_sent_at is set for the
// mails that left, as the built-in confirmation mail does.
import { test } from "node:test";
import assert from "node:assert/strict";
import { verdictOf } from "../src/engine-recipients.ts";
import type { Facts } from "../src/engine-recipients.ts";
import { suppressionKey } from "../src/suppress.ts";
import { addCampaign, addSubscribers, campaignRow, engineEnv, fakeMailer, pump, sendRows, subId } from "./engine-fixtures.ts";

const PENDING = '{"status":"pending","languages":[],"tags":[],"tagMode":"any"}';
const BODY = "Still with us? [Yes, keep me]({{confirm_url}}) · [blog]({{site_url}}/blog/)";

const confirmSentAt = (env: Awaited<ReturnType<typeof engineEnv>>, id: string) =>
  (env.NEWSLETTER_DB.sqlite.prepare("SELECT confirm_sent_at FROM subscribers WHERE id = ?").get(id) as { confirm_sent_at: string | null }).confirm_sent_at;

test("pending segment: pending rows only, suppressions skipped, confirm link per reader, confirm_sent_at for sent mails", async () => {
  const env = await engineEnv(3, { NEWSLETTER_TRACK_CLICKS: "true", NEWSLETTER_UI_BASE: "/newsletter-admin" });
  addSubscribers(env.NEWSLETTER_DB, 4, 4, { status: "pending" });
  const now = new Date().toISOString();
  const hash = await suppressionKey(`${subId(5)}@example.com`);
  env.NEWSLETTER_DB.sqlite.prepare("INSERT INTO suppressions (email_hash, email, reason, created_at, updated_at) VALUES (?, ?, 'hard', ?, ?)").run(hash, `${subId(5)}@example.com`, now, now);
  const id = addCampaign(env.NEWSLETTER_DB, { segment: PENDING, body: BODY });
  // sub-00006 is refused permanently: no mail left, so no confirm_sent_at.
  const mailer = fakeMailer((m) => (m.to === `${subId(6)}@example.com` ? { ok: false, temporary: false, detail: "550 no such user" } : { ok: true }));
  await pump(env, { open: mailer.open });

  const c = campaignRow(env.NEWSLETTER_DB, id);
  assert.equal(c.status, "sent");
  assert.deepEqual([c.total_count, c.sent_count, c.failed_count], [3, 2, 1]);
  assert.deepEqual(mailer.sent.map((m) => m.to).sort((a, b) => a.localeCompare(b)), [`${subId(4)}@example.com`, `${subId(7)}@example.com`]);
  const m = mailer.sent.find((x) => x.to === `${subId(4)}@example.com`);
  const link = `https://example.com/api/newsletter/confirm?token=${encodeURIComponent(`tok-${subId(4)}`.padEnd(43, "x"))}`;
  assert.ok(m?.html?.includes(link) && m.text.includes(link), "the reader's own confirm link, not a click redirect");
  assert.ok(m?.html?.includes("/newsletter-admin/hooks/c/"), "other links are still counted");
  assert.ok(m?.text.includes("/api/newsletter/unsubscribe?token="), "the unsubscribe footer stays");

  assert.ok(confirmSentAt(env, subId(4)) && confirmSentAt(env, subId(7)));
  assert.equal(confirmSentAt(env, subId(5)), null, "suppressed: never mailed");
  assert.equal(confirmSentAt(env, subId(6)), null, "refused: no mail left");
  assert.equal(confirmSentAt(env, subId(1)), null, "confirmed rows are not in the segment");
  const rows = sendRows(env.NEWSLETTER_DB, id).map((r) => `${r.subscriber_id}:${r.status}`);
  assert.deepEqual(rows, [`${subId(4)}:sent`, `${subId(6)}:failed`, `${subId(7)}:sent`]);
});

test("pending segment: who confirms while the batch runs is skipped at the last check (not_pending)", async () => {
  const env = await engineEnv(0);
  addSubscribers(env.NEWSLETTER_DB, 2, 1, { status: "pending" });
  const id = addCampaign(env.NEWSLETTER_DB, { segment: PENDING, body: BODY });
  // While the first mail is being sent, the second reader confirms elsewhere.
  const confirm = () => env.NEWSLETTER_DB.sqlite.prepare("UPDATE subscribers SET status = 'confirmed' WHERE id = ?").run(subId(2));
  const mailer = fakeMailer((_m, i) => (i === 0 && confirm(), { ok: true }));
  await pump(env, { open: mailer.open });
  assert.deepEqual(mailer.sent.map((m) => m.to), [`${subId(1)}@example.com`]);
  const rows = sendRows(env.NEWSLETTER_DB, id).map((r) => `${r.subscriber_id}:${r.status}:${r.error}`);
  assert.deepEqual(rows, [`${subId(1)}:sent:null`, `${subId(2)}:skipped:not_pending`]);
  assert.equal(confirmSentAt(env, subId(2)), null, "markConfirmSent never touches a confirmed row");
  assert.equal(campaignRow(env.NEWSLETTER_DB, id).status, "sent");
});

test("verdictOf: the wanted status decides, confirmed by default", () => {
  const facts = (sub: string | null): Facts => ({ campaign_status: "sending", sub_status: sub, consent_at: null, reason: null, x_email: null, x_updated: null });
  assert.deepEqual(verdictOf(facts("pending"), "sending"), { go: false, skip: "not_confirmed" });
  assert.deepEqual(verdictOf(facts("confirmed"), "sending"), { go: true });
  assert.deepEqual(verdictOf(facts("pending"), "sending", "pending"), { go: true });
  assert.deepEqual(verdictOf(facts("confirmed"), "sending", "pending"), { go: false, skip: "not_pending" });
  assert.deepEqual(verdictOf(facts("unsubscribed"), "sending", "pending"), { go: false, skip: "not_pending" });
});
