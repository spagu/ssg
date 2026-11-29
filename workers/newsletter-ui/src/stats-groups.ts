// Staged sends (#469): GET /api/stats/campaigns?group=subject. One email sent
// in waves is several campaigns with the same subject; grouped, each item is
// that email with its waves' figures added up — sent, bounces, unsubscribes,
// clicks — and its links summed by link id. Read-only, at query time: nothing
// is stored about a group.
//
// A link id is a pure function of the link as written (click-track.ts), so the
// same body carries the same ids in every wave; with UTM tagging the stored
// target is tagged with the subject's slug, which is the same in every wave
// too. Summing by id therefore adds a link's clicks across its waves.
//
// The subject is the whole key: two different emails that share a subject
// (a weekly issue always called "Newsletter") are one group. `days` bounds the
// read to campaigns started in the period (the Overview passes it).

import { campaignsBounces } from "./stats-bounces";
import type { BounceCounts } from "./stats-bounces";
import { headlines } from "./stats-headline";
import type { Headline } from "./stats-headline";
import type { Env } from "./lib";

interface Row {
  id: string;
  subject: string;
  status: string;
  total_count: number;
  started_at: string;
  finished_at: string | null;
}

export interface GroupPage {
  first: string | null; // ISO lower bound on started_at, or null for every started campaign
  limit: number;
  cursor: [string, string] | null; // [lastStartedAt, subject] of the previous page's last group
}

const SUMS = ["total", "sent", "failed", "skipped", "pending", "uncertain", "unsubscribes", "clicks"] as const;

// parseGroupCursor reads "{lastStartedAt}~{JSON subject}"; undefined = not one this endpoint wrote.
export function parseGroupCursor(raw: string | null): [string, string] | null | undefined {
  if (raw === null) return null;
  const at = raw.indexOf("~");
  if (at < 1 || Number.isNaN(Date.parse(raw.slice(0, at)))) return undefined;
  try {
    const subject = JSON.parse(raw.slice(at + 1));
    return typeof subject === "string" ? [raw.slice(0, at), subject] : undefined;
  } catch {
    return undefined;
  }
}

// addBounces sums per kind; a group whose every wave reports nothing (null) stays null.
function addBounces(list: BounceCounts[]): BounceCounts {
  const sum = (k: keyof BounceCounts) => (list.every((b) => b[k] === null) ? null : list.reduce((n, b) => n + (b[k] ?? 0), 0));
  return { hard: sum("hard"), soft: sum("soft"), complaints: sum("complaints") };
}

// linksOf sums the waves' links by id, most clicked first.
function linksOf(rows: { link_id: string; url: string; clicks: number }[]) {
  const by = new Map<string, { linkId: string; url: string; clicks: number }>();
  for (const r of rows) {
    const l = by.get(r.link_id) ?? { linkId: r.link_id, url: r.url, clicks: 0 };
    l.clicks += Number(r.clicks);
    by.set(r.link_id, l);
  }
  return [...by.values()].sort((a, b) => b.clicks - a.clicks || a.url.localeCompare(b.url));
}

// subjectGroups answers one page of groups, newest latest wave first.
export async function subjectGroups(env: Env, windowDays: number, p: GroupPage) {
  const db = env.NEWSLETTER_DB;
  const since = p.first === null ? "started_at IS NOT NULL" : "started_at >= ?";
  const lower = p.first === null ? [] : [p.first];
  const { results: groups } = await db
    .prepare(
      `SELECT subject, MAX(started_at) AS last_at FROM campaigns WHERE ${since} GROUP BY subject
       ${p.cursor ? "HAVING (MAX(started_at), subject) < (?, ?)" : ""} ORDER BY last_at DESC, subject DESC LIMIT ?`,
    )
    .bind(...lower, ...(p.cursor ?? []), p.limit + 1)
    .all<{ subject: string; last_at: string }>();
  const page = groups.slice(0, p.limit);
  const subjects = page.map((g) => g.subject);
  const { results: rows } = await db
    .prepare(
      `SELECT id, subject, status, total_count, started_at, finished_at FROM campaigns
       WHERE ${since} AND subject IN (SELECT value FROM json_each(?)) ORDER BY started_at, id`,
    )
    .bind(...lower, JSON.stringify(subjects))
    .all<Row>();
  const ids = rows.map((r) => r.id);
  const numbers = await headlines(env, new Map(rows.map((r) => [r.id, Number(r.total_count)])), windowDays);
  const bounces = await campaignsBounces(env, ids);
  const { results: links } = await db
    .prepare("SELECT campaign_id, link_id, url, clicks FROM click_links WHERE campaign_id IN (SELECT value FROM json_each(?))")
    .bind(JSON.stringify(ids))
    .all<{ campaign_id: string; link_id: string; url: string; clicks: number }>();
  const items = page.map((g) => {
    const waves = rows.filter((r) => r.subject === g.subject);
    const figures = waves.map((w) => numbers.get(w.id) as Headline);
    const sums = Object.fromEntries(SUMS.map((k) => [k, figures.reduce((n, f) => n + f[k], 0)]));
    const mine = new Set(waves.map((w) => w.id));
    return {
      subject: g.subject,
      count: waves.length,
      campaigns: waves.map((w, i) => ({ id: w.id, status: w.status, startedAt: w.started_at, uncertain: figures[i].uncertain })),
      ...sums,
      bounces: addBounces(waves.map((w) => bounces.get(w.id) as BounceCounts)),
      firstStartedAt: waves[0].started_at,
      lastStartedAt: g.last_at,
      links: linksOf(links.filter((l) => mine.has(l.campaign_id))),
    };
  });
  const last = page[page.length - 1];
  const nextCursor = groups.length > p.limit ? `${last.last_at}~${JSON.stringify(last.subject)}` : null;
  return { items, nextCursor };
}
