// GET and POST /api/poll on a real SQLite database and a stubbed Turnstile.
// Run from the repository root:
//   node --import ./workers/poll/test/resolve.mjs --test 'workers/poll/test/*.test.ts'
import { afterEach, beforeEach, test } from "node:test";
import assert from "node:assert/strict";
import { onRequestGet, onRequestPost } from "../functions/api/poll/index.ts";
import { useRegistry } from "../functions/api/poll/_registry.ts";
import { ensureSchema } from "../functions/api/poll/_store.ts";
import { rows, sqliteD1 } from "./sqlite-d1.ts";
import type { SqliteD1 } from "./sqlite-d1.ts";

const REGISTRY = {
  format: 1,
  polls: [
    { id: "2026-12-episode-91", answers: 3, closes: "2999-01-01T00:00:00Z" },
    { id: "done", answers: 2, closes: "2000-01-01T00:00:00Z" },
    { id: "forever", answers: 2 },
  ],
};

const realFetch = globalThis.fetch;
const realError = console.error;
let turnstile: { success?: boolean; throws?: boolean };
let verified: string[];
let logs: string[];
let d1: SqliteD1;

beforeEach(() => {
  turnstile = { success: true };
  verified = [];
  logs = [];
  d1 = sqliteD1();
  useRegistry(REGISTRY);
  console.error = (...a: unknown[]) => void logs.push(a.join(" "));
  globalThis.fetch = (async (_url: string, init: RequestInit) => {
    const form = init.body as FormData;
    verified.push(`${form.get("secret")}:${form.get("response")}:${form.has("remoteip")}`);
    if (turnstile.throws) throw new Error("network down");
    return new Response(JSON.stringify({ success: turnstile.success }));
  }) as typeof fetch;
});

afterEach(() => {
  globalThis.fetch = realFetch;
  console.error = realError;
  useRegistry();
});

const ENV = () => ({ POLL_DB: d1, POLL_TURNSTILE_SECRET: "ts" });
type Ctx = Parameters<typeof onRequestPost>[0];

async function call(handler: typeof onRequestPost, request: Request, env: Record<string, unknown> = ENV()) {
  const res = await handler({ request, env } as unknown as Ctx);
  return { status: res.status, cache: res.headers.get("cache-control"), body: await res.json() };
}

const get = (id: string | null, env?: Record<string, unknown>) =>
  call(onRequestGet, new Request(`https://example.com/api/poll${id === null ? "" : `?id=${encodeURIComponent(id)}`}`), env);

const vote = (body: unknown, env?: Record<string, unknown>) =>
  call(
    onRequestPost,
    new Request("https://example.com/api/poll", {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: typeof body === "string" ? body : JSON.stringify(body),
    }),
    env,
  );

const OK = { id: "2026-12-episode-91", choice: 1, token: "tok", source: "newsletter" };

test("GET: an open poll without votes, never cached", async () => {
  const r = await get("2026-12-episode-91");
  assert.equal(r.status, 200);
  assert.equal(r.cache, "no-store");
  assert.deepEqual(r.body, { id: "2026-12-episode-91", open: true, total: 0, counts: [0, 0, 0] });
});

test("POST: a vote is stored and the counts come back", async () => {
  const first = await vote(OK);
  assert.equal(first.status, 200);
  assert.deepEqual(first.body, { id: "2026-12-episode-91", open: true, total: 1, counts: [0, 1, 0] });
  await vote({ ...OK, choice: 0, source: undefined });
  const r = await get("2026-12-episode-91");
  assert.deepEqual(r.body, { id: "2026-12-episode-91", open: true, total: 2, counts: [1, 1, 0] });
  const stored = rows(d1);
  assert.equal(stored.length, 2);
  assert.deepEqual({ ...stored[0], created_at: "" }, { poll_id: "2026-12-episode-91", choice: 1, site: "example.com", source: "newsletter", created_at: "" });
  assert.equal(stored[1].source, null);
  assert.match(String(stored[0].created_at), /^\d{4}-\d\d-\d\dT/);
  // The token goes to Siteverify with the secret and without the visitor's address.
  assert.deepEqual(verified, ["ts:tok:false", "ts:tok:false"]);
});

test("POST: a source that is not a plain label is dropped, the vote kept", async () => {
  await vote({ ...OK, source: "<script>" });
  assert.equal(rows(d1)[0].source, null);
});

test("a poll without a closing time stays open", async () => {
  assert.equal((await get("forever")).body.open, true);
});

test("a closed poll: GET says so, POST answers 409 with the final counts and stores nothing", async () => {
  assert.deepEqual((await get("done")).body, { id: "done", open: false, total: 0, counts: [0, 0] });
  const r = await vote({ ...OK, id: "done", choice: 0 });
  assert.equal(r.status, 409);
  assert.deepEqual(r.body, { error: "closed", id: "done", open: false, total: 0, counts: [0, 0] });
  assert.deepEqual(verified, []);
});

test("unknown or malformed poll ids are 404", async () => {
  assert.deepEqual(await get("nope"), { status: 404, cache: "no-store", body: { error: "unknown_poll" } });
  assert.equal((await get(null)).status, 404);
  assert.equal((await get("../etc")).status, 404);
  assert.equal((await vote({ ...OK, id: "nope" })).status, 404);
});

test("POST: answers out of range or not a whole number are 422", async () => {
  for (const choice of [3, -1, 1.5, "1", null]) {
    const r = await vote({ ...OK, choice });
    assert.deepEqual([r.status, r.body], [422, { error: "invalid_choice" }], `choice ${JSON.stringify(choice)}`);
  }
  assert.deepEqual(verified, []);
});

test("POST: a missing or refused token is 403 and stores nothing", async () => {
  assert.equal((await vote({ ...OK, token: "" })).status, 403);
  assert.equal((await vote({ ...OK, token: 7 })).status, 403);
  turnstile = { success: false };
  assert.deepEqual((await vote(OK)).body, { error: "captcha_failed" });
  turnstile = { throws: true };
  assert.equal((await vote(OK)).status, 403);
  await ensureSchema(d1 as unknown as D1Database);
  assert.deepEqual(rows(d1), []);
});

test("POST: bodies that are not a vote are 400", async () => {
  for (const body of ["not json", "[1]", "null", JSON.stringify({ choice: 1 }), JSON.stringify({ id: "" })]) {
    assert.deepEqual((await vote(body)).body, { error: "invalid_body" }, body);
  }
  const form = new Request("https://example.com/api/poll", { method: "POST", body: "id=x&choice=1" });
  assert.equal((await call(onRequestPost, form)).status, 400);
});

test("not configured: no database, no secret or no registry is 503", async () => {
  assert.deepEqual((await get("forever", {})).body, { error: "not_configured" });
  assert.equal((await vote(OK, { POLL_DB: d1 })).status, 503);
  useRegistry({ format: 2, polls: [] });
  assert.equal((await get("forever")).status, 503);
  assert.match(logs.join("\n"), /not a registry this worker reads/);
});

test("the newsletter's database and secrets serve the poll when its own are unset", async () => {
  assert.equal((await vote(OK, { NEWSLETTER_DB: d1, NEWSLETTER_TURNSTILE_SECRET: "nl" })).status, 200);
  assert.equal((await vote(OK, { NEWSLETTER_DB: d1, TURNSTILE_SECRET: "shared", NEWSLETTER_TURNSTILE_SECRET: "nl" })).status, 200);
  assert.deepEqual(verified, ["nl:tok:false", "shared:tok:false"]);
});

test("votes are counted per poll; rows for answers a poll no longer has are ignored", async () => {
  await vote(OK);
  await vote({ ...OK, id: "forever", choice: 1 });
  d1.sqlite.exec("INSERT INTO poll_votes VALUES ('x', 'forever', 5, 'example.com', NULL, '2026-01-01T00:00:00Z')");
  assert.deepEqual((await get("forever")).body, { id: "forever", open: true, total: 1, counts: [0, 1] });
});

test("a failed schema set-up is retried on the next request", async () => {
  let fail = true;
  const real = d1.batch;
  d1.batch = async (list) => {
    if (fail) throw new Error("D1 unavailable");
    return real(list);
  };
  await assert.rejects(get("forever"), /D1 unavailable/);
  fail = false;
  assert.equal((await get("forever")).status, 200);
});
