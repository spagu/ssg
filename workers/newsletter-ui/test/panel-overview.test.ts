// #469: the panel's rates, the Overview's mail and sender-health cards, the
// grouped campaigns chart, warnings from groups and the Settings facts —
// without a DOM (the trees h() returns).
import { test } from "node:test";
import assert from "node:assert/strict";
import { find, findAll, text } from "../public/js/core/vnode.js";
import { createI18n } from "../public/js/core/i18n.js";
import { createFormat } from "../public/js/core/format.js";
import en from "../public/js/strings/en.js";
import pl from "../public/js/strings/pl.js";
import { LEVEL_CLASS, countRate, rate, rateText } from "../public/js/models/rates.js";
import { campaignsFigure, healthCard, mailCard, reportingFacts } from "../public/js/models/overview.js";
import { warnings } from "../public/js/models/dashboard.js";

const fmt = createFormat("en-GB", "UTC");
const { t } = createI18n("en", { en }, {}, fmt.number);
const ctx = { t, fmt };

test("rates: share of sent, two decimals, a dash for no rate, never NaN or Infinity", () => {
  assert.equal(rate(22, 1400), 22 / 1400);
  assert.equal(rate(0, 0), null);
  assert.equal(rate(3, null), null);
  assert.equal(rate(null, 10), null);
  assert.equal(rate(undefined, 10), null);
  assert.equal(rateText(fmt, 22 / 1400), "1.57%");
  assert.equal(rateText(fmt, 0.0008), "0.08%");
  assert.equal(rateText(fmt, null), "—");
  assert.equal(rateText(fmt, undefined), "—");
  assert.equal(rateText(fmt, Infinity), "—");
  assert.equal(rateText(createFormat("pl", "UTC"), 0.0157), "1,57%");
  assert.equal(countRate(fmt, 22, 1400), "22 (1.57%)");
  assert.equal(countRate(fmt, 3, 0), "3", "nothing sent: the count alone");
  assert.equal(countRate(fmt, null, 10), "—");
  assert.equal(countRate(fmt, undefined, 10), "—");
  assert.deepEqual(LEVEL_CLASS, { ok: "ok", close: "warning", over: "critical" });
});

const overview = (over: Record<string, unknown> = {}) => ({
  days: 30,
  campaigns: 2,
  sent: 1400,
  clicks: { tracking: true, total: 47, rate: 47 / 1400, links: [{ linkId: "1", url: "https://example.com/a", clicks: 42, campaigns: 2 }], skipHosts: [] },
  bounces: { hard: 3, hardRate: 3 / 1400, complaints: 0, complaintRate: 0 },
  tests: { configured: false, hard: 0, complaints: 0 },
  ...over,
});
const subs = { series: [{ day: "2026-11-01", signups: 3, unsubscribes: 7 }, { day: "2026-11-02", signups: 0, unsubscribes: 7 }] };
const dd = (node: unknown) => findAll(node as never, (n) => n.tag === "dd").map((n) => text(n));
const notes = (node: unknown) => findAll(node as never, (n) => n.props?.class === "note").map((n) => text(n));

test("mail card: counts with rates, unsubscribes from the series, notes, the top links", () => {
  const card = mailCard({ ...ctx, overview: overview(), subs });
  assert.equal(text(find(card, (n) => n.tag === "h2")), "Mail sent in the last 30 days");
  assert.deepEqual(dd(card), ["2", "1,400", "47 (3.36%)", "3 (0.21%)", "0 (0%)", "14 (1%)"]);
  assert.equal(notes(card).length, 2, "the click note and the bounce note");
  assert.match(notes(card)[0], /^Clicks count requests/);
  assert.match(text(card), /example\.com\/a/, "the links with their shortUrl labels");

  const off = mailCard({
    ...ctx,
    overview: overview({ sent: 0, campaigns: 0, clicks: { tracking: false, total: 0, rate: null, links: [], skipHosts: ["shop.example", "docs.example"] }, tests: { configured: true, hard: 1, complaints: 2 } }),
    subs,
  });
  assert.deepEqual(dd(off), ["0", "0", "off", "3", "0", "14", "1 hard bounces, 2 complaints"]);
  const n = notes(off);
  assert.match(n[0], /Click counting is off/);
  assert.equal(n[1], "Links to shop.example and docs.example are sent as written, so their clicks are never counted.");
  assert.equal(n.at(-1), "Nothing was sent in this period, so there are no rates.");
  assert.equal(find(off, (x) => x.tag === "figure"), null, "no click chart with counting off and nothing counted");
  // Counting off now but clicks counted earlier: the figure still shows them.
  const earlier = mailCard({ ...ctx, overview: overview({ clicks: { tracking: false, total: 5, rate: 5 / 1400, links: [], skipHosts: [] } }), subs });
  assert.equal(dd(earlier)[2], "5 (0.36%)");
});

const check = (count: number, level: string | null, limitPercent: number | null) => ({ count, rate: null, limitPercent, level });

test("health card: the level in words and as the border, limits or their absence, a problem shown", () => {
  const card = healthCard({ ...ctx, health: { days: 30, sent: 1400, bounce: check(2, "ok", 4), complaint: check(2, "over", 0.08), problem: null } });
  assert.equal(text(find(card, (n) => n.tag === "h2")), "Sender health, last 30 days");
  const items = findAll(card, (n) => n.tag === "li");
  assert.deepEqual(items.map((i) => i.props.class), ["callout ok", "callout critical"]);
  assert.equal(text(items[0]), "Hard bounces: 0.14% — within the limit2 of 1,400 messages · limit 4%");
  assert.equal(text(items[1]), "Complaints: 0.14% — at or over the limit2 of 1,400 messages · limit 0.08%");
  assert.match(text(card), /sees only this site's mail/);
  assert.equal(find(card, (n) => n.props?.class === "callout warning"), null);

  const unset = healthCard({ ...ctx, health: { days: 30, sent: 0, bounce: check(0, null, null), complaint: check(0, "close", 0.08), problem: "NEWSLETTER_BOUNCE_RATE_LIMIT must be …" } });
  const li = findAll(unset, (n) => n.tag === "li");
  assert.equal(li[0].props.class, "callout info", "no limit: no amber, no red");
  assert.equal(text(li[0]), "Hard bounces: —0 of 0 messages · no limit set (NEWSLETTER_BOUNCE_RATE_LIMIT)");
  assert.equal(li[1].props.class, "callout warning");
  assert.match(text(li[1]), /close to the limit/);
  const both = healthCard({ ...ctx, health: { days: 30, sent: 5, bounce: check(0, null, null), complaint: check(0, null, null), problem: null } });
  assert.match(text(findAll(both, (n) => n.tag === "li")[1]), /no limit set \(NEWSLETTER_COMPLAINT_RATE_LIMIT\)/);
  assert.match(text(find(unset, (n) => n.props?.class === "callout warning" && n.tag === "p")), /cannot be read, so it is ignored .*NEWSLETTER_BOUNCE_RATE_LIMIT must be/);
});

test("campaigns chart: a group of waves is one row with its waves, rates in the table", () => {
  const group = {
    subject: "Autumn", count: 8, campaigns: [], total: 5700, sent: 5600, failed: 50, skipped: 40, uncertain: 10, unsubscribes: 28, clicks: 560,
    bounces: { hard: 22, soft: 1, complaints: 1 }, lastStartedAt: "2026-11-20T18:00:00Z",
  };
  const single = { id: "b", subject: "B", total: 10, sent: 0, failed: 0, skipped: 0, uncertain: 0, unsubscribes: 0, clicks: 0, startedAt: "2026-11-01T00:00:00Z" };
  const fig = campaignsFigure({ ...ctx, list: { items: [group, single] } });
  assert.match(text(fig), /Autumn · 8 waves/);
  const rows = find(fig, (n) => n.tag === "tbody").children;
  const cells = (r: unknown) => (r as { children: unknown[] }).children.map((c) => text(c as never));
  assert.deepEqual(cells(rows[0]), ["Autumn · 8 waves", "20 Nov 2026", "5,600", "50", "40", "10", "28 (0.5%)", "560 (10%)", "22 (0.39%)", "1 (0.02%)"]);
  assert.deepEqual(cells(rows[1]), ["B", "1 Nov 2026", "0", "0", "0", "0", "0", "0", "—", "—"], "nothing sent: counts only; no bounce figures: a dash");
});

test("warnings: an uncertain wave of a group links to that wave", () => {
  const settings = { transport: "smtp", siteUrlValid: true, sender: { email: "news@example.com" }, engine: { queue: true }, webhooks: {} };
  const w = warnings({
    settings,
    engine: { campaigns: [], deadLetters: { count: 0 } },
    campaigns: [{ subject: "Autumn", campaigns: [{ id: "w1", uncertain: 0 }, { id: "w2", uncertain: 3 }] }, { id: "c", subject: "Old", uncertain: 1 }],
  });
  assert.deepEqual(w.map((x) => [x.key, x.vars.subject, x.href]), [
    ["warn.uncertain", "Autumn", "#/campaigns/w2?tab=uncertain"],
    ["warn.uncertain", "Old", "#/campaigns/c?tab=uncertain"],
  ]);
});

test("settings facts: limits in percent or none, test addresses, a problem", () => {
  const rows = reportingFacts(ctx, { bounceRateLimit: 4, complaintRateLimit: null, testAddresses: ["@example.org", "bounced@example.com"], problem: "x is wrong" });
  assert.deepEqual(rows.map(([k, v]) => [k, text(v as never)]), [
    ["Hard-bounce rate limit", "4%"],
    ["Complaint rate limit", "None set: the rates are shown without a limit"],
    ["Test addresses kept out of the counts", "@example.org, bounced@example.com"],
    ["Reporting settings that cannot be read", "x is wrong"],
  ]);
  const none = reportingFacts(ctx, { bounceRateLimit: null, complaintRateLimit: 0.08, testAddresses: [], problem: null });
  assert.equal(none.length, 3);
  assert.equal(text(none[1][1] as never), "0.08%");
  assert.equal(text(none[2][1] as never), "None");
});

test("translations: the new plural and placeholder keys read in Polish", () => {
  const p = createI18n("pl", { en, pl }, {}, createFormat("pl", "UTC").number).t;
  assert.equal(p("campChart.waves", { count: 5 }), "5 fal");
  assert.equal(p("campChart.waves", { count: 3 }), "3 fale");
  assert.equal(p("health.of", { count: 2, sent: "1400" }), "2 z 1400 wiadomości");
});
