// Query plans of the per-batch reads (#470), on the real schema: the
// `newsletter` template's schema.sql (with its (status, …) indexes) plus this
// worker's tables. Each batch of a send used to walk every row of a status
// through a status index, filter the id range afterwards and sort in a
// temporary B-tree — a whole-list read per 10 recipients. The engine is run
// for real and the statements it sent are explained, so a later change to
// the SQL cannot bring the old plan back unnoticed.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { confirmBatch } from "../src/confirm.ts";
import { countRecipients } from "../src/engine-recipients.ts";
import { countSegment } from "../src/segment.ts";
import type { Segment } from "../src/segment.ts";
import { ensureSchema } from "../src/schema.ts";
import { fakeD1, makeEnv } from "./fakes.ts";
import type { FakeD1 } from "./fakes.ts";
import { addCampaign, addSubscribers, fakeMailer, pump } from "./engine-fixtures.ts";
import type { EngineEnv } from "./engine-fixtures.ts";

const NEWSLETTER_SCHEMA = readFileSync(new URL("../../newsletter/schema.sql", import.meta.url), "utf8");

async function realEnv(): Promise<EngineEnv> {
  const d1 = fakeD1();
  d1.sqlite.exec(NEWSLETTER_SCHEMA);
  const env = makeEnv({
    NEWSLETTER_DB: d1,
    NEWSLETTER_SITE_URL: "https://example.com",
    NEWSLETTER_MAIL_FROM: "news@example.com",
    NEWSLETTER_RESEND_API_KEY: "re_test",
  }) as EngineEnv;
  await ensureSchema(env as never);
  addSubscribers(d1, 300, 1);
  addSubscribers(d1, 60, 301, { status: "pending", language: "pl" });
  addSubscribers(d1, 300, 361);
  d1.sqlite.exec("UPDATE subscribers SET tags = 'news' WHERE CAST(substr(id, 5) AS INTEGER) % 3 = 0");
  return env;
}

const planOf = (d1: FakeD1, sql: string): string =>
  d1.sqlite
    .prepare(`EXPLAIN QUERY PLAN ${sql}`)
    .all()
    .map((r) => String((r as { detail: string }).detail))
    .join(" | ");

// assertIdWalk: the plan reads the primary key's range, never a status index,
// and needs no sort of its own.
function assertIdWalk(d1: FakeD1, sql: string) {
  const plan = planOf(d1, sql);
  assert.match(plan, /SEARCH s\w* USING INDEX sqlite_autoindex_subscribers_1 \(id>\?/, `${sql}\n→ ${plan}`);
  assert.doesNotMatch(plan, /idx_subscribers_|TEMP B-TREE|SCAN s/, `${sql}\n→ ${plan}`);
}

const sentLike = (d1: FakeD1, re: RegExp): string[] => [...new Set(d1.calls.filter((s) => re.test(s)))];

const BATCH = /^SELECT id, email, language, token, consent_at FROM subscribers s\s+WHERE .*id > \? AND id <= \?/s;
const CURSOR = /^SELECT id FROM subscribers WHERE .* AND id > \? ORDER BY id LIMIT \?$/s;

for (const segment of [
  { status: "confirmed", languages: [], tags: [], tagMode: "any" },
  { status: "confirmed", languages: ["en"], tags: ["news"], tagMode: "all" },
  { status: "pending", languages: ["pl"], tags: ["news"], tagMode: "any" },
] as Segment[]) {
  test(`#470: batch recipients and plan cursor walk the id range (${JSON.stringify(segment)})`, async () => {
    const env = await realEnv();
    const d1 = env.NEWSLETTER_DB;
    const body = segment.status === "pending" ? "[Yes]({{confirm_url}})" : "Hello";
    addCampaign(d1, { segment: JSON.stringify(segment), body });
    const mailer = fakeMailer();
    await pump(env, { open: mailer.open });
    assert.ok(mailer.sent.length > 0, "the campaign was sent");
    const batch = sentLike(d1, BATCH);
    const cursor = sentLike(d1, CURSOR);
    assert.equal(batch.length, 1);
    assert.equal(cursor.length, 1);
    assertIdWalk(d1, batch[0]);
    assertIdWalk(d1, cursor[0]);
  });
}

test("#470: the confirmation batch walks the id range; its counts keep the status index", async () => {
  const env = await realEnv();
  const d1 = env.NEWSLETTER_DB;
  const mailer = fakeMailer();
  const res = await confirmBatch(env as never, "", mailer.open);
  assert.equal(res.status, 200);
  const [pick] = sentLike(d1, /^SELECT id, email, language, token, consent_at FROM subscribers s WHERE .*ORDER BY id LIMIT \?$/s);
  assertIdWalk(d1, pick);
  const [remaining] = sentLike(d1, /^SELECT COUNT\(\*\) AS n FROM subscribers s WHERE/);
  assert.match(planOf(d1, remaining), /USING INDEX idx_subscribers_/);
});

test("#470: counts without an id range still use a status index, not a table scan", async () => {
  const env = await realEnv();
  const d1 = env.NEWSLETTER_DB;
  const segment: Segment = { status: "pending", languages: ["pl"], tags: [], tagMode: "any" };
  assert.equal((await countSegment(env as never, segment)).total, 60);
  assert.equal(await countRecipients(env as never, segment), 60);
  for (const sql of sentLike(d1, /^SELECT .*COUNT\(\*\).* FROM subscribers s? ?WHERE/s)) {
    const plan = planOf(d1, sql);
    assert.match(plan, /USING (COVERING )?INDEX idx_subscribers_/, `${sql}\n→ ${plan}`);
    assert.doesNotMatch(plan, /SCAN s/, plan);
  }
});
