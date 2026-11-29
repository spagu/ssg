// #469: GET /api/stats/overview — the period's sends, clicks and reported
// bounces, test addresses apart, the 30-day sender health against the
// configured limits — and the query plans: every read an index range or a
// primary key, bounded by the period.
import { test } from "node:test";
import assert from "node:assert/strict";
import { addCampaign, engineEnv } from "./engine-fixtures.ts";
import type { EngineEnv } from "./engine-fixtures.ts";
import type { FakeD1 } from "./fakes.ts";
import { api } from "./subscriber-seed.ts";
import { TOP_LINKS } from "../src/stats-overview.ts";

const ago = (days: number) => new Date(Date.now() - days * 86_400_000).toISOString();

function started(d1: FakeD1, id: string, daysAgo: number, sent: number, subject = id) {
  addCampaign(d1, { id, subject, status: "sent", started_at: ago(daysAgo), finished_at: ago(daysAgo) });
  d1.sqlite.prepare("UPDATE campaigns SET sent_count = ?, total_count = ? WHERE id = ?").run(sent, sent, id);
}

const link = (d1: FakeD1, campaign: string, id: string, url: string, clicks: number) =>
  d1.sqlite.prepare("INSERT INTO click_links (campaign_id, link_id, url, clicks, created_at) VALUES (?, ?, ?, ?, ?)").run(campaign, id, url, clicks, ago(1));

let n = 0;
function suppressed(d1: FakeD1, email: string | null, reason: string, source: string, daysAgo: number) {
  d1.sqlite
    .prepare("INSERT INTO suppressions (email_hash, email, reason, count, source, created_at, updated_at) VALUES (?, ?, ?, 1, ?, ?, ?)")
    .run(`h${++n}`, email, reason, source, ago(daysAgo), ago(daysAgo));
}

// The world: W1 and W2 are two waves 3 and 2 days ago (1000 + 400 sent), O is
// 60 days old (500 sent), D a draft. Reports inside 30 days: 2 hard (resend,
// smtp), 1 complaint (mailchannels); outside: 1 hard 45 days ago. Not reports:
// an import and an admin hard bounce, a soft one. Test addresses: 1 hard,
// 2 complaints (one a +label variant).
async function world(over: Record<string, unknown> = {}) {
  const env = await engineEnv(0, over);
  const d1 = env.NEWSLETTER_DB;
  started(d1, "W1", 3, 1000, "Autumn");
  started(d1, "W2", 2, 400, "Autumn");
  started(d1, "O", 60, 500, "Summer");
  addCampaign(d1, { id: "D", status: "draft", scheduled_at: null });
  link(d1, "W1", "1111111111111111", "https://example.com/a", 30);
  link(d1, "W2", "1111111111111111", "https://example.com/a", 12);
  link(d1, "W1", "2222222222222222", "https://example.com/b", 5);
  link(d1, "W2", "3333333333333333", "https://example.com/never", 0);
  link(d1, "O", "4444444444444444", "https://example.com/old", 99);
  suppressed(d1, "gone@example.com", "hard", "resend", 1);
  suppressed(d1, "full@example.com", "hard", "smtp", 10);
  suppressed(d1, "angry@example.com", "complaint", "mailchannels", 5);
  suppressed(d1, "old@example.com", "hard", "resend", 45);
  suppressed(d1, "imported@example.com", "hard", "import", 1);
  suppressed(d1, "typed@example.com", "hard", "admin", 1);
  suppressed(d1, "soft@example.com", "soft", "resend", 1);
  suppressed(d1, "bounced@test.example", "hard", "resend", 1);
  suppressed(d1, "complained@test.example", "complaint", "resend", 1);
  suppressed(d1, "complained+wave2@test.example", "complaint", "resend", 1);
  suppressed(d1, null, "complaint", "resend", 1);
  return env;
}

const get = async (env: EngineEnv, path: string) => {
  const res = await api(env, "GET", path);
  return { status: res.status, body: await res.json() };
};

test("overview, 30 days: sends, clicks by link, reports, nothing configured", async () => {
  const env = await world();
  const { status, body } = await get(env, "/api/stats/overview");
  assert.equal(status, 200);
  assert.equal(body.days, 30);
  assert.equal(body.campaigns, 2);
  assert.equal(body.sent, 1400);
  assert.deepEqual(body.clicks, {
    tracking: false,
    total: 47,
    rate: 47 / 1400,
    links: [
      { linkId: "1111111111111111", url: "https://example.com/a", clicks: 42, campaigns: 2 },
      { linkId: "2222222222222222", url: "https://example.com/b", clicks: 5, campaigns: 1 },
    ],
    skipHosts: [],
  });
  // No test addresses listed: the provider's test reports count like any other.
  assert.deepEqual(body.bounces, { hard: 3, hardRate: 3 / 1400, complaints: 4, complaintRate: 4 / 1400 });
  assert.deepEqual(body.tests, { configured: false, hard: 0, complaints: 0 });
  assert.deepEqual(body.senderHealth, {
    days: 30,
    sent: 1400,
    bounce: { count: 3, rate: 3 / 1400, limitPercent: null, level: null },
    complaint: { count: 4, rate: 4 / 1400, limitPercent: null, level: null },
    problem: null,
  });
  assert.doesNotMatch(JSON.stringify(body), /@example|@test/, "no address in the answer");
});

test("overview: test addresses apart, limits judged, skipped hosts named, 90 days", async () => {
  const env = await world({
    NEWSLETTER_TEST_ADDRESSES: "bounced@test.example complained@test.example",
    NEWSLETTER_BOUNCE_RATE_LIMIT: "0.25",
    NEWSLETTER_COMPLAINT_RATE_LIMIT: "0.08",
    NEWSLETTER_TRACK_CLICKS: "on",
    NEWSLETTER_TRACK_SKIP_HOSTS: "shop.example",
  });
  const b30 = (await get(env, "/api/stats/overview?days=30")).body;
  assert.deepEqual(b30.bounces, { hard: 2, hardRate: 2 / 1400, complaints: 2, complaintRate: 2 / 1400 });
  assert.deepEqual(b30.tests, { configured: true, hard: 1, complaints: 2 });
  assert.equal(b30.clicks.tracking, true);
  assert.deepEqual(b30.clicks.skipHosts, ["shop.example"]);
  // 2 / 1400 = 0.143 %: at 57 % of 0.25 → ok; 0.143 % against 0.08 → over.
  assert.equal(b30.senderHealth.bounce.level, "ok");
  assert.equal(b30.senderHealth.bounce.limitPercent, 0.25);
  assert.equal(b30.senderHealth.complaint.level, "over");

  const b90 = (await get(env, "/api/stats/overview?days=90")).body;
  assert.equal(b90.campaigns, 3);
  assert.equal(b90.sent, 1900);
  assert.equal(b90.clicks.total, 146);
  assert.equal(b90.clicks.links[0].url, "https://example.com/old");
  assert.deepEqual(b90.bounces, { hard: 3, hardRate: 3 / 1900, complaints: 2, complaintRate: 2 / 1900 });
  assert.equal(b90.senderHealth.days, 30, "sender health is always the last 30 days");
  assert.equal(b90.senderHealth.sent, 1400);
  assert.equal(b90.senderHealth.bounce.count, 2);
});

test("overview: nothing sent gives no rate; a bad setting is a problem, not a failure", async () => {
  const env = await engineEnv(0, { NEWSLETTER_BOUNCE_RATE_LIMIT: "4%", NEWSLETTER_TEST_ADDRESSES: "nope" });
  const { status, body } = await get(env, "/api/stats/overview?days=365");
  assert.equal(status, 200);
  assert.equal(body.sent, 0);
  assert.equal(body.clicks.rate, null);
  assert.deepEqual(body.bounces, { hard: 0, hardRate: null, complaints: 0, complaintRate: null });
  assert.deepEqual(body.senderHealth.bounce, { count: 0, rate: null, limitPercent: null, level: null });
  assert.match(body.senderHealth.problem, /NEWSLETTER_BOUNCE_RATE_LIMIT.*"4%"; NEWSLETTER_TEST_ADDRESSES/);
  assert.deepEqual(body.tests, { configured: false, hard: 0, complaints: 0 });
  for (const bad of ["7", "x", ""]) {
    const r = await get(env, "/api/stats/overview?days=" + bad);
    assert.equal(r.status, 400, bad);
    assert.equal(r.body.error, "invalid_days");
  }
});

test("overview: at most TOP_LINKS links, most clicked first", async () => {
  const env = await engineEnv(0);
  const d1 = env.NEWSLETTER_DB;
  started(d1, "A", 1, 10);
  for (let i = 0; i < TOP_LINKS + 3; i++) link(d1, "A", String(i).padStart(16, "0"), `https://example.com/${i}`, i + 1);
  const { body } = await get(env, "/api/stats/overview");
  assert.equal(body.clicks.links.length, TOP_LINKS);
  assert.equal(body.clicks.links[0].clicks, TOP_LINKS + 3);
  assert.equal(body.clicks.total, ((TOP_LINKS + 3) * (TOP_LINKS + 4)) / 2, "the total counts every link");
});

// planOf explains a statement the worker sent (parameters unbound: EXPLAIN
// does not run it).
const planOf = (d1: FakeD1, sql: string): string =>
  d1.sqlite
    .prepare(`EXPLAIN QUERY PLAN ${sql}`)
    .all()
    .map((r) => String((r as { detail: string }).detail))
    .join(" | ");

test("query plans: the overview reads index ranges and primary keys only", async () => {
  const env = await world({ NEWSLETTER_TEST_ADDRESSES: "@test.example" });
  const d1 = env.NEWSLETTER_DB;
  d1.calls.length = 0;
  await get(env, "/api/stats/overview?days=90");
  const mine = [...new Set(d1.calls.filter((s) => /FROM (campaigns|suppressions|click_links)/.test(s) && !/schema_meta|sqlite_master/.test(s)))];
  assert.equal(mine.length, 3, mine.join("\n"));
  const plans = mine.map((s) => [s.replace(/\s+/g, " ").slice(0, 70), planOf(d1, s)]);
  for (const [sql, plan] of plans) {
    assert.doesNotMatch(plan, /\bSCAN (campaigns|suppressions|click_links)\b/, `${sql}\n→ ${plan}`);
  }
  const all = plans.map((p) => p[1]).join("\n");
  assert.match(all, /SEARCH campaigns USING COVERING INDEX idx_campaigns_started \(started_at>\?\)|SEARCH campaigns USING INDEX idx_campaigns_started \(started_at>\?\)/);
  assert.match(all, /SEARCH suppressions USING INDEX idx_suppressions_created \(created_at>\?\)/);
  assert.match(all, /SEARCH click_links USING INDEX sqlite_autoindex_click_links_1 \(campaign_id=\?\)/);
  if (process.env.PRINT_PLANS) for (const [sql, plan] of plans) console.log(`${sql}\n  → ${plan}`);
});

test("suppression stats: test addresses kept out of the totals and the series, counted apart", async () => {
  const plain = (await get(await world(), "/api/stats/suppressions")).body;
  assert.equal(plain.total, 11);
  assert.deepEqual(plain.tests, { total: 0, byReason: { hard: 0, soft: 0, complaint: 0, manual: 0 } }, "unset: nothing changes");
  const env = await world({ NEWSLETTER_TEST_ADDRESSES: "@test.example" });
  const { body } = await get(env, "/api/stats/suppressions");
  assert.equal(body.total, 8);
  assert.deepEqual(body.byReason, { hard: 5, soft: 1, complaint: 2, manual: 0 });
  assert.deepEqual(body.tests, { total: 3, byReason: { hard: 1, soft: 0, complaint: 2, manual: 0 } });
  const added = (k: string) => body.series.reduce((n: number, d: Record<string, number>) => n + d[k], 0);
  assert.deepEqual([added("hard"), added("soft"), added("complaint")], [4, 1, 2], "the 45-day-old one is outside, the tests are out");
  const d1 = env.NEWSLETTER_DB;
  d1.calls.length = 0;
  await get(env, "/api/stats/suppressions");
  const series = d1.calls.find((s) => /substr\(created_at/.test(s)) as string;
  assert.match(planOf(d1, series), /SEARCH suppressions USING INDEX idx_suppressions_created \(created_at>\?\)/, "the series is an index range now");
});
