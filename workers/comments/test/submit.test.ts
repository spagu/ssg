// The public endpoint's refusals that have nothing to do with ratings: a body
// that is not JSON, a closed thread, a second pending comment from the same
// person, and a reply to a comment that is not there. Run from the repository
// root:
//   node --import ./workers/comments/test/resolve.mjs --test 'workers/comments/test/*.test.ts'
import { test, beforeEach, afterEach } from "node:test";
import assert from "node:assert/strict";
import * as comments from "../functions/api/comments/index.ts";
import { call, postComment, sqliteD1 } from "./harness.ts";

const realFetch = globalThis.fetch;
beforeEach(() => {
  globalThis.fetch = (async () => Response.json({ success: true })) as typeof fetch;
});
afterEach(() => {
  globalThis.fetch = realFetch;
});

const envWith = (extra: Record<string, string> = {}) => ({ COMMENTS_DB: sqliteD1(), TURNSTILE_SECRET: "secret", ...extra });
const post = (env: unknown, fields: Record<string, unknown>, raw?: string) => postComment(comments.onRequestPost as never, env, fields, raw);

test("a body that is not JSON is a 400", async () => {
  assert.deepEqual(await post(envWith(), {}, "{not json"), { status: 400, body: { error: "invalid JSON" } });
});

test("a thread past its close window refuses comments and says it is closed", async () => {
  const env = envWith({ COMMENTS_CLOSE_AFTER_DAYS: "30" });
  env.COMMENTS_DB.sqlite.exec(`INSERT INTO comments (id, url, author, body, status, created_at)
    VALUES ('old', '/blog/recipe/', 'Ann', 'Hi', 'approved', '2020-01-01T00:00:00.000Z')`);
  assert.deepEqual(await post(env, {}), { status: 403, body: { error: "comments closed" } });
  const res = await call(comments.onRequestGet as never, { path: "/api/comments?url=%2Fblog%2Frecipe%2F", env });
  assert.equal(JSON.parse(res.body).closed, true);
});

test("one pending comment per person per page", async () => {
  const env = envWith();
  assert.equal((await post(env, {})).status, 201);
  assert.deepEqual(await post(env, { email: "ANN@example.com" }), {
    status: 429, body: { error: "you already have a comment awaiting review on this page" },
  });
});

test("a reply to a comment that is not approved on this page is a 400", async () => {
  assert.deepEqual(await post(envWith(), { parentId: "missing" }), {
    status: 400, body: { error: "the comment you're replying to is no longer available" },
  });
});
