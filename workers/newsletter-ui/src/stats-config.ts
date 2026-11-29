// What the reporting reads from the configuration (#469). Never part of the
// send path: a value that cannot be read is reported as a settings problem
// (GET /api/settings → reporting.problem, the Settings view, the sender-health
// card) and the setting is treated as unset — sending never stops over it.
//
//   NEWSLETTER_BOUNCE_RATE_LIMIT     the hard-bounce rate the operator's mail
//   NEWSLETTER_COMPLAINT_RATE_LIMIT  provider allows, in percent ("4", "0.08").
//                                    No built-in default: unset, the sender-
//                                    health card shows the rates without a line.
//   NEWSLETTER_TEST_ADDRESSES        a provider's test addresses, commas or
//                                    spaces: "bounced@example.com" (with its
//                                    "+label" variants) or "@example.com" (the
//                                    whole domain). Their suppressions are kept
//                                    out of the counts and rates, and counted
//                                    apart. No built-in list.

import type { Env } from "./lib";

export interface ReportingConfig {
  bounceRateLimit: number | null; // percent, as configured
  complaintRateLimit: number | null; // percent, as configured
  testAddresses: string[]; // lower case, distinct, as listed
  problem: string | null;
}

const PERCENT = /^\d+(\.\d+)?$/;
const DOMAIN = /^[a-z0-9-]+(\.[a-z0-9-]+)+$/;
const LOCAL = /^[^\s@,]+$/;
const SHOWN = 5; // entries quoted in the problem; the rest are counted

// limitOf reads one percentage: above 0, at most 100. Unset → null, no problem.
function limitOf(name: string, raw: string | undefined, problems: string[]): number | null {
  const v = (raw ?? "").trim();
  if (!v) return null;
  const n = Number(v);
  if (PERCENT.test(v) && n > 0 && n <= 100) return n;
  problems.push(`${name} must be a percentage above 0 and at most 100, such as 4 or 0.08, not "${v.slice(0, 40)}"`);
  return null;
}

// isTestEntry: "@domain" or "local@domain", with a domain of two labels or more.
function isTestEntry(e: string): boolean {
  const at = e.lastIndexOf("@");
  if (at < 0 || !DOMAIN.test(e.slice(at + 1))) return false;
  return at === 0 || LOCAL.test(e.slice(0, at));
}

function testAddressesOf(raw: string | undefined, problems: string[]): string[] {
  const good = new Set<string>();
  const bad: string[] = [];
  for (const entry of (raw ?? "").split(/[\s,]+/).filter(Boolean)) {
    const e = entry.toLowerCase();
    if (isTestEntry(e)) good.add(e);
    else bad.push(entry);
  }
  if (bad.length) {
    const quoted = bad.slice(0, SHOWN).map((b) => `"${b.slice(0, 40)}"`);
    if (bad.length > SHOWN) quoted.push(`and ${bad.length - SHOWN} more`);
    problems.push(`NEWSLETTER_TEST_ADDRESSES must list addresses (name@example.com) or whole domains (@example.com), not ${quoted.join(", ")}`);
  }
  return [...good];
}

// reportingConfig reads the three variables. The valid parts apply even when
// another part is a problem.
export function reportingConfig(env: Env): ReportingConfig {
  const problems: string[] = [];
  const bounceRateLimit = limitOf("NEWSLETTER_BOUNCE_RATE_LIMIT", env.NEWSLETTER_BOUNCE_RATE_LIMIT, problems);
  const complaintRateLimit = limitOf("NEWSLETTER_COMPLAINT_RATE_LIMIT", env.NEWSLETTER_COMPLAINT_RATE_LIMIT, problems);
  const testAddresses = testAddressesOf(env.NEWSLETTER_TEST_ADDRESSES, problems);
  return { bounceRateLimit, complaintRateLimit, testAddresses, problem: problems.length ? problems.join("; ") : null };
}

// LIKE patterns (ESCAPE '\') matching the listed test addresses: an address
// and its "+label" variants, or every address of a listed domain.
const escapeLike = (s: string): string => s.replace(/[\\%_]/g, (c) => `\\${c}`);
export function testPatterns(entries: string[]): string[] {
  return entries.flatMap((e) => {
    const at = e.lastIndexOf("@");
    const domain = escapeLike(e.slice(at));
    if (at === 0) return [`%${domain}`];
    const local = escapeLike(e.slice(0, at));
    return [`${local}${domain}`, `${local}+%${domain}`];
  });
}

// TEST_SQL(column) is 1 when `column` is a listed test address, for a query
// that binds JSON.stringify(testPatterns(...)) once in its place. No pattern
// (the variable unset) → 0 for every row.
export const TEST_SQL = (column: string): string => `EXISTS (SELECT 1 FROM json_each(?) p WHERE ${column} LIKE p.value ESCAPE '\\')`;
