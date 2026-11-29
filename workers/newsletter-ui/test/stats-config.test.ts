// #469: the reporting settings (limits, test addresses) and the rate helpers.
import { test } from "node:test";
import assert from "node:assert/strict";
import { DatabaseSync } from "node:sqlite";
import { TEST_SQL, reportingConfig, testPatterns } from "../src/stats-config.ts";
import { CLOSE_SHARE, levelOf, rateOf } from "../src/stats-rates.ts";
import { readyEnv, api } from "./subscriber-seed.ts";

test("limits: unset is null with no problem; a percentage is read as written", () => {
  assert.deepEqual(reportingConfig({} as never), { bounceRateLimit: null, complaintRateLimit: null, testAddresses: [], problem: null });
  const cfg = reportingConfig({ NEWSLETTER_BOUNCE_RATE_LIMIT: " 4 ", NEWSLETTER_COMPLAINT_RATE_LIMIT: "0.08" } as never);
  assert.equal(cfg.bounceRateLimit, 4);
  assert.equal(cfg.complaintRateLimit, 0.08);
  assert.equal(cfg.problem, null);
  assert.equal(reportingConfig({ NEWSLETTER_BOUNCE_RATE_LIMIT: "100" } as never).bounceRateLimit, 100);
});

test("limits: anything else is a problem, and that limit is treated as unset", () => {
  for (const bad of ["0", "0.0", "101", "4%", "-1", "1,5", "abc", ".5"]) {
    const cfg = reportingConfig({ NEWSLETTER_BOUNCE_RATE_LIMIT: bad, NEWSLETTER_COMPLAINT_RATE_LIMIT: "0.1" } as never);
    assert.equal(cfg.bounceRateLimit, null, bad);
    assert.equal(cfg.complaintRateLimit, 0.1, `${bad}: the other limit still applies`);
    assert.match(cfg.problem ?? "", /^NEWSLETTER_BOUNCE_RATE_LIMIT must be a percentage/, bad);
  }
  const both = reportingConfig({ NEWSLETTER_BOUNCE_RATE_LIMIT: "x", NEWSLETTER_COMPLAINT_RATE_LIMIT: "y" } as never);
  assert.match(both.problem ?? "", /BOUNCE.*"x"; NEWSLETTER_COMPLAINT_RATE_LIMIT.*"y"/);
});

test("test addresses: addresses and @domains, lower case, distinct; the rest is a problem", () => {
  const cfg = reportingConfig({ NEWSLETTER_TEST_ADDRESSES: "Bounced@Example.com, @test.example.org complained@example.com bounced@example.com" } as never);
  assert.deepEqual(cfg.testAddresses, ["bounced@example.com", "@test.example.org", "complained@example.com"]);
  assert.equal(cfg.problem, null);
  const bad = reportingConfig({ NEWSLETTER_TEST_ADDRESSES: "ok@example.com nope @nodot a@b@ x@-.. @ y@example 1 2 3" } as never);
  assert.deepEqual(bad.testAddresses, ["ok@example.com"]);
  assert.match(bad.problem ?? "", /^NEWSLETTER_TEST_ADDRESSES must list addresses .* not "nope", "@nodot", "a@b@", "x@-\.\.", "@", and 4 more$/);
  assert.deepEqual(reportingConfig({ NEWSLETTER_TEST_ADDRESSES: " , " } as never).testAddresses, []);
});

test("test patterns: an address with its +label variants, a whole domain, LIKE wildcards literal", () => {
  assert.deepEqual(testPatterns(["bounced@example.com", "@example.org", "a_b%c@example.net"]), [
    "bounced@example.com",
    "bounced+%@example.com",
    "%@example.org",
    "a\\_b\\%c@example.net",
    "a\\_b\\%c+%@example.net",
  ]);
  const db = new DatabaseSync(":memory:");
  // TEST_SQL("?") puts a parameter where the column goes: patterns first, then the address.
  const match = (email: string | null, entries: string[]) =>
    (db.prepare(`SELECT ${TEST_SQL("?")} AS t`).get(JSON.stringify(testPatterns(entries)), email) as { t: number }).t;
  assert.equal(match("bounced@example.com", ["bounced@example.com"]), 1);
  const list = ["bounced@example.com", "@example.org", "a_b@example.net"];
  assert.equal(match("bounced@example.com", list), 1);
  assert.equal(match("bounced+label@example.com", list), 1, "a +label variant");
  assert.equal(match("bounced2@example.com", list), 0);
  assert.equal(match("xbounced@example.com", list), 0);
  assert.equal(match("bounced@example.com.evil.example", list), 0);
  assert.equal(match("anyone@example.org", list), 1, "the whole domain");
  assert.equal(match("anyone@sub.example.org", list), 0, "not its subdomains");
  assert.equal(match("axb@example.net", list), 0, "_ is not a wildcard");
  assert.equal(match("a_b@example.net", list), 1);
  assert.equal(match(null, list), 0, "an erased address is never a test");
  assert.equal(match("bounced@example.com", []), 0, "unset: nothing matches");
});

test("rates: a share of sent, never NaN or Infinity; levels against a limit in percent", () => {
  assert.equal(rateOf(22, 1400), 22 / 1400);
  assert.equal(rateOf(0, 10), 0);
  assert.equal(rateOf(3, 0), null, "nothing sent → no rate");
  assert.equal(rateOf(null, 10), null, "no count → no rate");
  assert.equal(levelOf(null, 4), null);
  assert.equal(levelOf(0.01, null), null);
  assert.equal(levelOf(0.03, 4), "ok");
  assert.equal(levelOf(0.04 * CLOSE_SHARE, 4), "close", "at 80 % of the limit");
  assert.equal(levelOf(0.039, 4), "close");
  assert.equal(levelOf(0.04, 4), "over", "at the limit");
  assert.equal(levelOf(0.0009, 0.08), "over");
  assert.equal(levelOf(0.0007, 0.08), "close");
  assert.equal(levelOf(0.0006, 0.08), "ok");
});

test("GET /api/settings: reporting read, a bad value reported, never a failure", async () => {
  const env = await readyEnv({ NEWSLETTER_COMPLAINT_RATE_LIMIT: "0.08", NEWSLETTER_BOUNCE_RATE_LIMIT: "four", NEWSLETTER_TEST_ADDRESSES: "@example.org" });
  const res = await api(env, "GET", "/api/settings");
  assert.equal(res.status, 200);
  const { reporting } = await res.json();
  assert.equal(reporting.bounceRateLimit, null);
  assert.equal(reporting.complaintRateLimit, 0.08);
  assert.deepEqual(reporting.testAddresses, ["@example.org"]);
  assert.match(reporting.problem, /NEWSLETTER_BOUNCE_RATE_LIMIT/);
});
