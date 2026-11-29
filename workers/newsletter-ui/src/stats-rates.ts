// Rates as shares of messages sent (#469), and where a rate stands against a
// configured limit. The one place the API computes either: the panel formats
// what it gets (public/js/models/rates.js does the same sum for the counts the
// campaign list already carries).

// rateOf is n / sent as a ratio (0.0157 = 1.57 %), or null when there is no
// rate to give: nothing sent, or no count (a transport that reports none).
// Never NaN or Infinity.
export const rateOf = (n: number | null, sent: number): number | null => (n === null || !(sent > 0) ? null : n / sent);

export type Level = "ok" | "close" | "over";

// CLOSE_SHARE: a rate at 80 % of its limit or more is "close".
export const CLOSE_SHARE = 0.8;

// levelOf places a rate against a limit given in percent: "over" at or above
// it, "close" from CLOSE_SHARE of it, else "ok"; null without a rate or limit.
export function levelOf(rate: number | null, limitPercent: number | null): Level | null {
  if (rate === null || limitPercent === null) return null;
  const limit = limitPercent / 100;
  if (rate >= limit) return "over";
  return rate >= CLOSE_SHARE * limit ? "close" : "ok";
}
