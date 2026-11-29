// #469: staged sends grouped by subject (GET /api/stats/campaigns?group=subject),
// the period filter, bounces on every item, the campaign list's clicks and
// bounces, and the query plans of those reads.
import { test } from "node:test";
import assert from "node:assert/strict";
import { addCampaign, engineEnv } from "./engine-fixtures.ts";
import type { EngineEnv } from "./engine-fixtures.ts";
import type { FakeD1 } from "./fakes.ts";
import { api } from "./subscriber-seed.ts";
import { parseGroupCursor } from "../src/stats-groups.ts";

const ago = (days: number, minutes = 0) => new Date(Date.now() - days * 86_400_000 + minutes * 60_000).toISOString();

function wave(d1: FakeD1, id: string, subject: string, daysAgo: number, minutes = 0) {
  addCampaign(d1, { id, subject, status: "sent", started_at: ago(daysAgo, minutes), finished_at: ago(daysAgo, minutes + 5) });
  d1.sqlite.prepare("UPDATE campaigns SET total_count = 2, sent_count = 2 WHERE id = ?").run(id);
}

function person(d1: FakeD1, id: string) {
  d1.sqlite
    .prepare(
      `INSERT INTO subscribers (id, email, status, language, tags, consent_text, consent_at, token, created_at, updated_at)
       VALUES (?, ?, 'confirmed', 'en', '', 'yes', ?, ?, ?, ?)`,
    )
    .run(id, `${id}@example.com`, ago(100), `tok-${id}`.padEnd(43, "x"), ago(100), ago(100));
}

const sent = (d1: FakeD1, campaign: string, subscriber: string, status = "sent") =>
  d1.sqlite
    .prepare("INSERT INTO campaign_sends (campaign_id, subscriber_id, status, attempts, claimed_at, sent_at) VALUES (?, ?, ?, 1, ?, ?)")
    .run(campaign, subscriber, status, ago(3), status === "sent" ? ago(3) : null);

const link = (d1: FakeD1, campaign: string, id: string, url: string, clicks: number) =>
  d1.sqlite.prepare("INSERT INTO click_links (campaign_id, link_id, url, clicks, created_at) VALUES (?, ?, ?, ?, ?)").run(campaign, id, url, clicks, ago(1));

const bounced = (d1: FakeD1, campaign: string, source: string, kind: string, count: number) =>
  d1.sqlite.prepare("INSERT INTO campaign_bounces (campaign_id, source, kind, count, updated_at) VALUES (?, ?, ?, ?, ?)").run(campaign, source, kind, count, ago(1));

// Three waves of "Autumn" 3 days ago, one "Summer" 50 days ago, a draft.
async function world(over: Record<string, unknown> = {}) {
  const env = await engineEnv(0, over);
  const d1 = env.NEWSLETTER_DB;
  for (const p of ["p1", "p2", "p3", "p4", "p5", "p6", "p7"]) person(d1, p);
  wave(d1, "W1", "Autumn", 3, 0);
  wave(d1, "W2", "Autumn", 3, 30);
  wave(d1, "W3", "Autumn", 3, 60);
  wave(d1, "S", "Summer", 50);
  addCampaign(d1, { id: "D", subject: "Draft", status: "draft", scheduled_at: null });
  sent(d1, "W1", "p1");
  sent(d1, "W1", "p2");
  sent(d1, "W2", "p3");
  sent(d1, "W2", "p4", "failed");
  sent(d1, "W3", "p5");
  sent(d1, "W3", "p6", "uncertain");
  sent(d1, "S", "p7");
  // p1 unsubscribed a day after W1: attributed to W1.
  d1.sqlite.prepare("UPDATE subscribers SET status = 'unsubscribed', unsubscribed_at = ? WHERE id = 'p1'").run(ago(2));
  link(d1, "W1", "1111111111111111", "https://example.com/a", 10);
  link(d1, "W2", "1111111111111111", "https://example.com/a", 4);
  link(d1, "W3", "2222222222222222", "https://example.com/b", 4);
  link(d1, "S", "1111111111111111", "https://example.com/a", 50);
  bounced(d1, "W1", "resend", "hard", 2);
  bounced(d1, "W2", "smtp", "hard", 1);
  bounced(d1, "W2", "resend", "complaint", 1);
  return env;
}

const get = async (env: EngineEnv, path: string) => {
  const res = await api(env, "GET", path);
  return { status: res.status, body: await res.json() };
};

test("grouped by subject: one item per email, waves added up, links summed by id", async () => {
  const env = await world();
  const { status, body } = await get(env, "/api/stats/campaigns?group=subject");
  assert.equal(status, 200);
  assert.equal(body.nextCursor, null);
  assert.equal(body.windowDays, 14);
  assert.deepEqual(body.items.map((g: { subject: string }) => g.subject), ["Autumn", "Summer"]);
  const autumn = body.items[0];
  assert.equal(autumn.count, 3);
  assert.deepEqual(autumn.campaigns.map((c: { id: string; uncertain: number }) => [c.id, c.uncertain]), [["W1", 0], ["W2", 0], ["W3", 1]], "oldest wave first");
  assert.deepEqual(
    [autumn.total, autumn.sent, autumn.failed, autumn.skipped, autumn.pending, autumn.uncertain, autumn.unsubscribes, autumn.clicks],
    [6, 4, 1, 0, 0, 1, 1, 18],
  );
  assert.deepEqual(autumn.bounces, { hard: 3, soft: 0, complaints: 1 });
  assert.equal(autumn.firstStartedAt, autumn.campaigns[0].startedAt);
  assert.equal(autumn.lastStartedAt, autumn.campaigns[2].startedAt);
  assert.deepEqual(autumn.links, [
    { linkId: "1111111111111111", url: "https://example.com/a", clicks: 14 },
    { linkId: "2222222222222222", url: "https://example.com/b", clicks: 4 },
  ]);
  assert.deepEqual(body.items[1].links, [{ linkId: "1111111111111111", url: "https://example.com/a", clicks: 50 }], "another email's links stay its own");
});

test("grouped: the period, pages with a cursor, null bounces without attribution", async () => {
  const env = await world();
  const recent = (await get(env, "/api/stats/campaigns?group=subject&days=30")).body;
  assert.deepEqual(recent.items.map((g: { subject: string }) => g.subject), ["Autumn"]);
  const p1 = (await get(env, "/api/stats/campaigns?group=subject&limit=1")).body;
  assert.deepEqual(p1.items.map((g: { subject: string }) => g.subject), ["Autumn"]);
  assert.match(p1.nextCursor, /^\d{4}-.*Z~"Autumn"$/);
  const p2 = (await get(env, "/api/stats/campaigns?group=subject&limit=1&cursor=" + encodeURIComponent(p1.nextCursor))).body;
  assert.deepEqual(p2.items.map((g: { subject: string }) => g.subject), ["Summer"]);
  assert.equal(p2.nextCursor, null);
  for (const bad of ["x", "~\"A\"", "not-a-date~\"A\"", "2026-01-01T00:00:00.000Z~A", "2026-01-01T00:00:00.000Z~1"]) {
    const r = await get(env, "/api/stats/campaigns?group=subject&cursor=" + encodeURIComponent(bad));
    assert.equal(r.status, 400, bad);
    assert.equal(r.body.error, "invalid_cursor");
  }
  assert.equal((await get(env, "/api/stats/campaigns?group=language")).body.error, "invalid_group");
  assert.equal((await get(env, "/api/stats/campaigns?days=7")).body.error, "invalid_days");
  // MailChannels attributes nothing: a wave without rows has no count, not a zero.
  const mc = await world({ NEWSLETTER_RESEND_API_KEY: undefined, NEWSLETTER_MAILCHANNELS_API_KEY: "mc" });
  const g = (await get(mc, "/api/stats/campaigns?group=subject")).body.items;
  assert.deepEqual(g[1].bounces, { hard: null, soft: null, complaints: null });
  assert.deepEqual(g[0].bounces, { hard: 3, soft: 0, complaints: 1 }, "rows that exist still count");
  assert.deepEqual(parseGroupCursor(null), null);
  // No transport at all attributes nothing either.
  const none = await world({ NEWSLETTER_RESEND_API_KEY: undefined });
  const list = (await get(none, "/api/campaigns")).body.items;
  assert.equal(list.find((c: { id: string }) => c.id === "S").hardBounces, null);
  // Links with equal clicks are ordered by URL.
  none.NEWSLETTER_DB.sqlite.prepare("UPDATE click_links SET clicks = 4 WHERE campaign_id = 'W1'").run();
  const tie = (await get(none, "/api/stats/campaigns?group=subject&days=30")).body.items[0].links;
  assert.deepEqual(tie.map((l: { url: string; clicks: number }) => [l.url, l.clicks]), [["https://example.com/a", 8], ["https://example.com/b", 4]]);
  none.NEWSLETTER_DB.sqlite.prepare("UPDATE click_links SET clicks = 0 WHERE campaign_id = 'W2'").run();
  const even = (await get(none, "/api/stats/campaigns?group=subject&days=30")).body.items[0].links;
  assert.deepEqual(even.map((l: { url: string }) => l.url), ["https://example.com/a", "https://example.com/b"]);
});

test("ungrouped: the period filter, bounces on every item", async () => {
  const env = await world();
  const { body } = await get(env, "/api/stats/campaigns?days=30");
  assert.deepEqual(body.items.map((c: { id: string }) => c.id), ["W3", "W2", "W1"]);
  assert.deepEqual(body.items.map((c: { bounces: unknown }) => c.bounces), [
    { hard: 0, soft: 0, complaints: 0 },
    { hard: 1, soft: 0, complaints: 1 },
    { hard: 2, soft: 0, complaints: 0 },
  ]);
  assert.equal((await get(env, "/api/stats/campaigns?days=365")).body.items.length, 4);
});

test("campaign list: clicks, hard bounces and complaints on every row, drafts included", async () => {
  const env = await world();
  const { body } = await get(env, "/api/campaigns");
  const by = Object.fromEntries(body.items.map((c: Record<string, unknown>) => [c.id, [c.clicks, c.hardBounces, c.complaints]]));
  assert.deepEqual(by, { W1: [10, 2, 0], W2: [4, 1, 1], W3: [4, 0, 0], S: [50, 0, 0], D: [0, 0, 0] });
  assert.equal(body.items[0].sentCount, 2, "the existing fields stay");
  const mc = await world({ NEWSLETTER_RESEND_API_KEY: undefined, NEWSLETTER_MAILCHANNELS_API_KEY: "mc" });
  const rows = (await get(mc, "/api/campaigns")).body.items;
  assert.deepEqual(rows.find((c: { id: string }) => c.id === "S"), { ...rows.find((c: { id: string }) => c.id === "S"), hardBounces: null, complaints: null });
});

const planOf = (d1: FakeD1, sql: string): string =>
  d1.sqlite
    .prepare(`EXPLAIN QUERY PLAN ${sql}`)
    .all()
    .map((r) => String((r as { detail: string }).detail))
    .join(" | ");

test("query plans: grouped stats and the list figures use indexes, never a table scan", async () => {
  const env = await world();
  const d1 = env.NEWSLETTER_DB;
  d1.calls.length = 0;
  await get(env, "/api/stats/campaigns?group=subject&days=30");
  await get(env, "/api/campaigns");
  const mine = [...new Set(d1.calls.filter((s) => /FROM (campaigns|click_links|campaign_bounces)\b/.test(s) && !/^SELECT \* FROM campaigns/.test(s)))];
  const plans = mine.map((s) => [s.replace(/\s+/g, " ").slice(0, 80), planOf(d1, s)]);
  for (const [sql, plan] of plans) assert.doesNotMatch(plan, /\bSCAN (campaigns|click_links|campaign_bounces)\b/, `${sql}\n→ ${plan}`);
  const all = plans.map((p) => p[1]).join("\n");
  assert.match(all, /SEARCH campaigns USING INDEX idx_campaigns_started \(started_at>\?\)/);
  assert.match(all, /SEARCH campaign_bounces USING INDEX sqlite_autoindex_campaign_bounces_1 \(campaign_id=\?\)/);
  assert.match(all, /SEARCH click_links USING INDEX sqlite_autoindex_click_links_1 \(campaign_id=\?\)/);
  if (process.env.PRINT_PLANS) for (const [sql, plan] of plans) console.log(`${sql}\n  → ${plan}`);
});
