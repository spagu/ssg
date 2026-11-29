// Rates as shares of messages sent (#469) — the one helper the panel uses to
// compute and write them, in the campaign list, the Overview and its charts.
// The API's own rates (GET /api/stats/overview) are the same sum; nothing
// sent → no rate at all, never "NaN %" or "∞ %".

// rate(n, sent) → n / sent, or null when there is nothing to divide (nothing
// sent) or no count (null: the transport reports none).
export const rate = (n, sent) => (n === null || n === undefined || !(Number(sent) > 0) ? null : Number(n) / Number(sent));

// Small rates matter (a complaint limit is a fraction of a percent), so up to
// two decimals — "0.08 %", "1.57 %", "12 %".
const formats = new Map();
function percentFormat(locale) {
  if (!formats.has(locale)) formats.set(locale, new Intl.NumberFormat(locale, { style: "percent", maximumFractionDigits: 2 }));
  return formats.get(locale);
}

// rateText(fmt, r) → "1.57%", or "—" for no rate.
export const rateText = (fmt, r) => (r === null || r === undefined || !Number.isFinite(r) ? "—" : percentFormat(fmt.locale).format(r));

// countRate(fmt, n, sent) → "22 (1.57%)"; "22" with nothing sent; "—" with no count.
export function countRate(fmt, n, sent) {
  if (n === null || n === undefined) return "—";
  const r = rate(n, sent);
  return r === null ? fmt.number(n) : `${fmt.number(n)} (${rateText(fmt, r)})`;
}

// LEVEL_CLASS: a sender-health level → the callout's class (colour is never
// the only signal: the level is also written out, models/overview.js).
export const LEVEL_CLASS = { ok: "ok", close: "warning", over: "critical" };
