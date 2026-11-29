// GET {base}/api/stats/overview?days=30|90|365 (#469) — the Overview's mail
// figures for the period, and the sender-health card. Counts and rates only;
// nothing here names a person.
//
//   campaigns, sent  campaigns started in the period and their sent messages
//                    (campaigns.sent_count, recounted from the ledger)
//   clicks           those campaigns' clicks, and their links summed by link
//                    id, most clicked first (top TOP_LINKS); links to
//                    NEWSLETTER_TRACK_SKIP_HOSTS are never counted
//   bounces          hard bounces and complaints the mail system reported in
//                    the period: suppressions created then, with reason hard or
//                    complaint and a transport as source (smtp, resend,
//                    mailchannels — not an import, not the admin). An address
//                    is suppressed once, so a report is one per address.
//   tests            the same reports for NEWSLETTER_TEST_ADDRESSES, which are
//                    kept out of `bounces` and every rate
//   senderHealth     the same over the last 30 days whatever `days` is, against
//                    NEWSLETTER_BOUNCE_RATE_LIMIT / NEWSLETTER_COMPLAINT_RATE_LIMIT
//
// A rate is a count divided by `sent` (a ratio, 0.0157 = 1.57 %), null when
// nothing was sent. The worker sees only this site's mail: on a provider
// account shared with other senders the provider's own rates differ.
//
// Reads: every statement is an index range bounded by the period
// (idx_campaigns_started, idx_suppressions_created) or a primary key
// (click_links) of the period's campaigns — see test/stats-overview.test.ts.

import { trackClicks } from "./click-track";
import { skipHostsConfig } from "./click-skip";
import { json } from "./lib";
import type { Env } from "./lib";
import type { RouteContext } from "./router";
import { TEST_SQL, reportingConfig, testPatterns } from "./stats-config";
import { levelOf, rateOf } from "./stats-rates";
import { STAT_DAYS, firstDay } from "./subscriber-stats";

export const TOP_LINKS = 10;
export const HEALTH_DAYS = 30;

interface Reports {
  hard: number;
  complaints: number;
  tests: { hard: number; complaints: number };
}

const IN_PERIOD = "SELECT id FROM campaigns WHERE started_at >= ?";

async function sentIn(env: Env, first: string): Promise<{ campaigns: number; sent: number }> {
  const r = await env.NEWSLETTER_DB.prepare("SELECT COUNT(*) AS campaigns, COALESCE(SUM(sent_count), 0) AS sent FROM campaigns WHERE started_at >= ?")
    .bind(first)
    .first<{ campaigns: number; sent: number }>();
  const row = r as { campaigns: number; sent: number }; // an aggregate always answers one row
  return { campaigns: Number(row.campaigns), sent: Number(row.sent) };
}

// reportsIn counts the transports' hard-bounce and complaint suppressions
// created from `first` on, test addresses apart.
async function reportsIn(env: Env, first: string, patterns: string): Promise<Reports> {
  const { results } = await env.NEWSLETTER_DB.prepare(
    `SELECT reason, ${TEST_SQL("email")} AS test, COUNT(*) AS n FROM suppressions
     WHERE created_at >= ? AND reason IN ('hard', 'complaint') AND source IN ('smtp', 'resend', 'mailchannels')
     GROUP BY reason, test`,
  )
    .bind(patterns, first)
    .all<{ reason: string; test: number; n: number }>();
  const n = (reason: string, test: number) => Number(results.find((r) => r.reason === reason && r.test === test)?.n ?? 0);
  return { hard: n("hard", 0), complaints: n("complaint", 0), tests: { hard: n("hard", 1), complaints: n("complaint", 1) } };
}

async function clicksIn(env: Env, first: string) {
  const { results } = await env.NEWSLETTER_DB.prepare(
    `SELECT link_id, MIN(url) AS url, SUM(clicks) AS clicks, COUNT(*) AS campaigns FROM click_links
     WHERE campaign_id IN (${IN_PERIOD}) GROUP BY link_id ORDER BY clicks DESC, url`,
  )
    .bind(first)
    .all<{ link_id: string; url: string; clicks: number; campaigns: number }>();
  const total = results.reduce((n, r) => n + Number(r.clicks), 0);
  const links = results
    .filter((r) => Number(r.clicks) > 0)
    .slice(0, TOP_LINKS)
    .map((r) => ({ linkId: r.link_id, url: r.url, clicks: Number(r.clicks), campaigns: Number(r.campaigns) }));
  return { total, links };
}

const judged = (count: number, sent: number, limitPercent: number | null) => {
  const rate = rateOf(count, sent);
  return { count, rate, limitPercent, level: levelOf(rate, limitPercent) };
};

export async function overviewStats({ env, url }: RouteContext): Promise<Response> {
  const days = Number(url.searchParams.get("days") ?? "30");
  if (!STAT_DAYS.includes(days)) return json({ error: "invalid_days", detail: "days must be 30, 90 or 365" }, 400);
  const cfg = reportingConfig(env);
  const patterns = JSON.stringify(testPatterns(cfg.testAddresses));
  const first = firstDay(days);
  const { campaigns, sent } = await sentIn(env, first);
  const reports = await reportsIn(env, first, patterns);
  const clicks = await clicksIn(env, first);
  const healthFirst = firstDay(HEALTH_DAYS);
  const health = days === HEALTH_DAYS ? { sent, reports } : { sent: (await sentIn(env, healthFirst)).sent, reports: await reportsIn(env, healthFirst, patterns) };
  return json({
    days,
    campaigns,
    sent,
    clicks: { tracking: trackClicks(env), total: clicks.total, rate: rateOf(clicks.total, sent), links: clicks.links, skipHosts: skipHostsConfig(env).hosts },
    bounces: {
      hard: reports.hard,
      hardRate: rateOf(reports.hard, sent),
      complaints: reports.complaints,
      complaintRate: rateOf(reports.complaints, sent),
    },
    tests: { configured: cfg.testAddresses.length > 0, ...reports.tests },
    senderHealth: {
      days: HEALTH_DAYS,
      sent: health.sent,
      bounce: judged(health.reports.hard, health.sent, cfg.bounceRateLimit),
      complaint: judged(health.reports.complaints, health.sent, cfg.complaintRateLimit),
      problem: cfg.problem,
    },
  });
}
