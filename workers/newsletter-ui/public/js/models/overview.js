// The Overview's mail figures and sender-health card (#469), from
// GET /api/stats/overview, plus the reporting facts of the Settings view.
// Pure: they return h() trees; views/dashboard.js mounts them.

import { h } from "../core/vnode.js";
import { sum } from "../charts/scale.js";
import { clicksFigure } from "./campaign.js";
import { figure } from "../charts/figure.js";
import { hbars } from "../charts/bars.js";
import { legend } from "../charts/svg.js";
import { LEVEL_CLASS, countRate, rate, rateText } from "./rates.js";

export const RESULT_KEYS = ["sent", "failed", "skipped", "uncertain"];

const facts = (rows) => h("dl", { class: "facts" }, rows.map(([k, v]) => [h("dt", null, k), h("dd", null, v)]));

// mailCard: the period's campaigns, sent messages, clicks, reported bounces
// and unsubscribes (from the sign-up series the Overview already has), each
// with its rate; the test addresses apart; the most clicked links.
export function mailCard({ overview: o, subs, t, fmt }) {
  const unsubs = sum(subs.series, "unsubscribes");
  const rows = [
    [t("mail.campaigns"), fmt.number(o.campaigns)],
    [t("mail.sent"), fmt.number(o.sent)],
    [t("col.clicks"), o.clicks.tracking || o.clicks.total ? countRate(fmt, o.clicks.total, o.sent) : t("set.off")],
    [t("stats.hard"), countRate(fmt, o.bounces.hard, o.sent)],
    [t("stats.complaints"), countRate(fmt, o.bounces.complaints, o.sent)],
    [t("series.unsubscribes"), countRate(fmt, unsubs, o.sent)],
  ];
  if (o.tests.configured) rows.push([t("mail.tests"), t("mail.tests.value", { hard: fmt.number(o.tests.hard), complaints: fmt.number(o.tests.complaints) })]);
  const notes = [
    o.clicks.tracking ? t("stats.clickNote") : t("stats.noClicks"),
    o.clicks.skipHosts.length ? t("mail.skipNote", { hosts: fmt.list(o.clicks.skipHosts) }) : null,
    t("mail.bounceNote"),
    o.sent ? null : t("mail.noRates"),
  ];
  return h(
    "section",
    { class: "card mail-period", "aria-labelledby": "mail-title" },
    h("h2", { id: "mail-title" }, t("mail.title", { days: o.days })),
    facts(rows),
    notes.filter(Boolean).map((n) => h("p", { class: "note" }, n)),
    clicksFigure({ stats: { clicks: o.clicks }, t, fmt }),
  );
}

// healthLine: one rate against its limit — the level in words and as the
// callout's border, the count it comes from, the limit or that there is none.
function healthLine(t, fmt, kind, check, sent) {
  const r = rate(check.count, sent);
  const level = check.level;
  const limit = check.limitPercent === null ? t("health.noLimit", { name: `NEWSLETTER_${kind === "bounce" ? "BOUNCE" : "COMPLAINT"}_RATE_LIMIT` }) : t("health.limit", { limit: rateText(fmt, check.limitPercent / 100) });
  return h(
    "li",
    { class: `callout ${LEVEL_CLASS[level] ?? "info"}` },
    h("p", { class: "callout-title" }, t(`health.${kind}`, { rate: rateText(fmt, r) }), level ? ` — ${t(`health.level.${level}`)}` : ""),
    h("p", null, t("health.of", { count: check.count, sent: fmt.number(sent) }), " · ", limit),
  );
}

// healthCard: the rolling 30-day hard-bounce and complaint rates.
export function healthCard({ health, t, fmt }) {
  return h(
    "section",
    { class: "card health", "aria-labelledby": "health-title" },
    h("h2", { id: "health-title" }, t("health.title", { days: health.days })),
    h("p", { class: "muted" }, t("health.lead")),
    health.problem ? h("p", { class: "callout warning" }, t("health.problem", { detail: health.problem })) : null,
    h("ul", { class: "health-list" }, healthLine(t, fmt, "bounce", health.bounce, health.sent), healthLine(t, fmt, "complaint", health.complaint, health.sent)),
  );
}

// reportingFacts: the Settings view's rows for the reporting variables.
export function reportingFacts({ t, fmt }, r) {
  const limit = (v) => (v === null ? h("span", { class: "flag off" }, t("set.reporting.noLimit")) : rateText(fmt, v / 100));
  return [
    [t("set.bounceLimit"), limit(r.bounceRateLimit)],
    [t("set.complaintLimit"), limit(r.complaintRateLimit)],
    [t("set.testAddresses"), r.testAddresses.length ? h("code", null, r.testAddresses.join(", ")) : h("span", { class: "flag off" }, t("set.testAddresses.none"))],
    ...(r.problem ? [[t("set.reporting.problem"), h("span", { class: "flag off bad" }, r.problem)]] : []),
  ];
}

// campaignsFigure: the latest started campaigns, each a stacked bar of its
// recipients (sent / failed / skipped / uncertain), unsubscribes in the label.
// #469: an item may be a group of waves with one subject (count, lastStartedAt,
// bounces summed); the table adds clicks, hard bounces and complaints with
// their rates of sent.
export function campaignsFigure({ list, t, fmt }) {
  const items = list.items;
  const label = (c) => (c.subject || t("campaign.untitled")) + (c.count > 1 ? ` · ${t("campChart.waves", { count: c.count })}` : "");
  const rows = items.map((c) => ({ label: label(c), parts: RESULT_KEYS.map((k) => ({ key: k, value: c[k] })), c }));
  const tableRows = items.map((c) => ({
    ...c,
    subject: label(c),
    startedAt: c.lastStartedAt ?? c.startedAt,
    clicksRate: countRate(fmt, c.clicks, c.sent),
    hardRate: countRate(fmt, c.bounces?.hard ?? null, c.sent),
    complaintRate: countRate(fmt, c.bounces?.complaints ?? null, c.sent),
    unsubsRate: countRate(fmt, c.unsubscribes, c.sent),
  }));
  const sent = sum(items, "sent");
  const largest = Math.max(0, ...items.map((c) => c.total));
  return figure({
    t,
    title: t("campChart.title"),
    summary: items.length ? t("campChart.summary", { count: items.length, sent: fmt.number(sent), largest: fmt.number(largest) }) : t("campChart.none"),
    empty: items.length ? null : t("campChart.empty"),
    legend: legend(RESULT_KEYS.map((k) => ({ key: k, label: t(`result.${k}`) }))),
    plot: hbars({ rows, keys: RESULT_KEYS, valueText: (r) => t("campChart.value", { sent: fmt.number(r.c.sent), unsubs: fmt.number(r.c.unsubscribes) }) }),
    table: {
      columns: [
        { key: "subject", label: t("col.campaign") },
        { key: "startedAt", label: t("col.started"), format: fmt.date },
        ...RESULT_KEYS.map((k) => ({ key: k, label: t(`result.${k}`), numeric: true, format: fmt.number })),
        { key: "unsubsRate", label: t("result.unsubscribes"), numeric: true },
        { key: "clicksRate", label: t("col.clicks"), numeric: true },
        { key: "hardRate", label: t("stats.hard"), numeric: true },
        { key: "complaintRate", label: t("stats.complaints"), numeric: true },
      ],
      rows: tableRows,
    },
  });
}
