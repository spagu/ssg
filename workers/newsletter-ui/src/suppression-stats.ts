// GET {base}/api/stats/suppressions?days=30|90|365 — the suppression list in
// numbers, for the panel's chart. Counts only.
//
//   total, byReason   suppressions now, by reason
//   softCounting      addresses with soft bounces below the limit (not blocked)
//   series            one entry per UTC day, oldest first, ending today: the
//                     suppressions created that day, by reason
//
// Like the subscriber stats, the series reads what the table holds now: a
// lifted suppression no longer counts on the day it was created.
//
//   tests             (#469) the suppressions of NEWSLETTER_TEST_ADDRESSES, by
//                     reason: kept out of total, byReason and series, so a
//                     provider's test complaint never reads as a real one.
//                     Unset → {total: 0, byReason: all 0} and nothing changes.

import { json } from "./lib";
import type { RouteContext } from "./router";
import { STAT_DAYS } from "./subscriber-stats";
import { REASONS } from "./suppression-admin";
import { TEST_SQL, reportingConfig, testPatterns } from "./stats-config";

const zeroes = () => Object.fromEntries(REASONS.map((r) => [r, 0])) as Record<string, number>;

export async function suppressionStats({ env, url }: RouteContext): Promise<Response> {
  const days = Number(url.searchParams.get("days") ?? "30");
  if (!STAT_DAYS.includes(days)) return json({ error: "invalid_days", detail: "days must be 30, 90 or 365" }, 400);
  const db = env.NEWSLETTER_DB;

  const patterns = JSON.stringify(testPatterns(reportingConfig(env).testAddresses));
  const { results: groups } = await db
    .prepare(`SELECT reason, ${TEST_SQL("email")} AS test, COUNT(*) AS n FROM suppressions GROUP BY reason, test`)
    .bind(patterns)
    .all<{ reason: string; test: number; n: number }>();
  const byReason = zeroes();
  const tests = { total: 0, byReason: zeroes() };
  let total = 0;
  for (const g of groups) {
    const into = g.test ? tests.byReason : byReason;
    if (g.test) tests.total += g.n;
    else total += g.n;
    into[g.reason] = (into[g.reason] ?? 0) + g.n;
  }
  const soft = (await db.prepare("SELECT COUNT(*) AS n FROM soft_bounces").first<{ n: number }>()) as { n: number };

  const today = new Date();
  today.setUTCHours(0, 0, 0, 0);
  const first = new Date(today.getTime() - (days - 1) * 86_400_000).toISOString();
  const { results: perDay } = await db
    .prepare(`SELECT substr(created_at, 1, 10) AS day, reason, COUNT(*) AS n FROM suppressions WHERE created_at >= ? AND NOT ${TEST_SQL("email")} GROUP BY day, reason`)
    .bind(first, patterns)
    .all<{ day: string; reason: string; n: number }>();
  const byDay = new Map<string, Record<string, number>>();
  for (const r of perDay) {
    const d = byDay.get(r.day) ?? zeroes();
    d[r.reason] = (d[r.reason] ?? 0) + r.n;
    byDay.set(r.day, d);
  }
  const series = [];
  for (let i = 0; i < days; i++) {
    const day = new Date(Date.parse(first) + i * 86_400_000).toISOString().slice(0, 10);
    series.push({ day, ...(byDay.get(day) ?? zeroes()) });
  }
  return json({ days, total, byReason, softCounting: Number(soft.n), series, tests });
}
