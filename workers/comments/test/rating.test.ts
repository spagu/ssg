// Optional star ratings on comments (#533): the column and its migration, the
// POST rules (1–5, whole numbers, top-level comments only, checked before any
// query or Turnstile), what GET returns with and without ?rating=1 (each
// approved comment's stars and the page's rating) and the admin list. Run from
// the repository root:
//   node --import ./workers/comments/test/resolve.mjs --test 'workers/comments/test/*.test.ts'
import { test, beforeEach, afterEach } from "node:test";
import assert from "node:assert/strict";
import { DatabaseSync } from "node:sqlite";
import * as comments from "../functions/api/comments/index.ts";
import * as admin from "../functions/api/comments/admin.ts";
import { ensureSchema, MIGRATIONS } from "../functions/api/comments/_schema.ts";
import { PASSWORD, basic, call, postComment, sqliteD1 } from "./harness.ts";

const PAGE = "/blog/recipe/";
const realFetch = globalThis.fetch;
let turnstile: string[];

beforeEach(() => {
  turnstile = [];
  // Turnstile's siteverify: the token "ok" passes.
  globalThis.fetch = (async (_url: string, init: { body: FormData }) => {
    turnstile.push(String(init.body.get("response")));
    return Response.json({ success: init.body.get("response") === "ok" });
  }) as typeof fetch;
});
afterEach(() => {
  globalThis.fetch = realFetch;
});

const envWith = (db = sqliteD1()) => ({ COMMENTS_DB: db, TURNSTILE_SECRET: "secret", COMMENTS_ADMIN_PASSWORD: PASSWORD });

const post = (env: unknown, fields: Record<string, unknown>) => postComment(comments.onRequestPost as never, env, fields);

// get reads the page as the widget does with "rating": true (rating = true),
// or as a client that does not ask for ratings.
const get = async (env: ReturnType<typeof envWith>, rating = true) =>
  JSON.parse((await call(comments.onRequestGet as never, { path: `/api/comments?url=${encodeURIComponent(PAGE)}${rating ? "&rating=1" : ""}`, env })).body);

const stored = (env: ReturnType<typeof envWith>) =>
  env.COMMENTS_DB.sqlite.prepare("SELECT author, parent_id, stars FROM comments ORDER BY created_at, author").all().map((r) => ({ ...r }));

const approveAll = (env: ReturnType<typeof envWith>) => env.COMMENTS_DB.sqlite.exec("UPDATE comments SET status = 'approved'");

// realD1 runs every statement on the given database, batches included, so the
// schema code runs end to end; failAlter makes every ALTER throw.
function realD1(sqlite: DatabaseSync, failAlter?: Error) {
  const statement = (sql: string) => {
    const stmt = {
      bind: () => stmt,
      run: async () => {
        if (failAlter && sql.startsWith("ALTER")) throw failAlter;
        sqlite.exec(sql);
        return { success: true };
      },
    };
    return stmt;
  };
  return {
    prepare: statement,
    batch: async (list: { run: () => Promise<unknown> }[]) => {
      for (const s of list) await s.run();
      return [];
    },
  };
}

// preRatingTable is a table from before ratings. It already has parent_id, so
// that migration meets a duplicate column while the stars one adds its column.
function preRatingTable() {
  const old = new DatabaseSync(":memory:");
  old.exec(`CREATE TABLE comments (id TEXT PRIMARY KEY, url TEXT NOT NULL, author TEXT NOT NULL, email TEXT,
    body TEXT NOT NULL, status TEXT NOT NULL DEFAULT 'pending', created_at TEXT NOT NULL, ip_hash TEXT,
    user_agent TEXT, avatar_hash TEXT, parent_id TEXT)`);
  return old;
}
const columnsOf = (db: DatabaseSync) => db.prepare("PRAGMA table_info(comments)").all().map((c) => c.name);

// The next two run first, while this file's per-isolate schema cache is empty.
test("a migration that fails for another reason than a duplicate column is retried by the next request", async () => {
  const old = preRatingTable();
  await assert.rejects(ensureSchema({ COMMENTS_DB: realD1(old, new Error("D1 overloaded")) } as never), /D1 overloaded/);
  assert.ok(!columnsOf(old).includes("stars"));
});

test("a database made before ratings gets the stars column, its 1–5 check and the rating index", async () => {
  const old = preRatingTable();
  await ensureSchema({ COMMENTS_DB: realD1(old) } as never);
  assert.deepEqual(columnsOf(old).slice(-2), ["parent_id", "stars"]);
  assert.deepEqual(MIGRATIONS.map((m) => m.split(" ")[0]), ["parent_id", "stars"]);
  assert.throws(() => old.exec("INSERT INTO comments (id, url, author, body, created_at, stars) VALUES ('x', '/', 'a', 'b', 't', 6)"), /CHECK/);
  const indexes = old.prepare("PRAGMA index_list(comments)").all().map((i) => i.name);
  assert.ok(indexes.includes("idx_comments_rating"), String(indexes));
});

test("a comment may carry 1–5 stars; without them it is stored as before", async () => {
  const env = envWith();
  assert.deepEqual(await post(env, { stars: 4 }), { status: 201, body: { ok: true, status: "pending" } });
  assert.equal((await post(env, { author: "Bo", email: "bo@example.com" })).status, 201);
  assert.equal((await post(env, { author: "Cy", email: "cy@example.com", stars: null })).status, 201);
  assert.deepEqual(stored(env), [
    { author: "Ann", parent_id: null, stars: 4 },
    { author: "Bo", parent_id: null, stars: null },
    { author: "Cy", parent_id: null, stars: null },
  ]);
});

test("bad stars, and stars on a reply, are refused before any query or Turnstile", async () => {
  const env = envWith();
  const queries: string[] = [];
  const db = env.COMMENTS_DB;
  const counted = { ...env, COMMENTS_DB: { ...db, prepare: (sql: string) => { queries.push(sql); return db.prepare(sql); } } };
  for (const stars of [0, 6, 4.5, "4", true, [5], {}]) {
    assert.deepEqual(await post(counted, { stars }), { status: 422, body: { error: "stars must be a whole number from 1 to 5" } }, JSON.stringify(stars));
  }
  assert.deepEqual(await post(counted, { stars: 5, parentId: "any" }), { status: 422, body: { error: "a reply cannot carry a rating" } });
  assert.deepEqual(queries, []);
  assert.deepEqual(turnstile, []);
  assert.deepEqual(stored(env), []);
});

test("GET ?rating=1 gives each approved comment's stars and the page's rating", async () => {
  const env = envWith();
  let page = await get(env);
  assert.deepEqual(page.rating, { count: 0, average: null });

  await post(env, { author: "Ann", email: "a@example.com", stars: 5 });
  await post(env, { author: "Bo", email: "b@example.com", stars: 4 });
  await post(env, { author: "Cy", email: "c@example.com" });
  page = await get(env);
  assert.deepEqual(page.rating, { count: 0, average: null }, "pending comments do not count");

  approveAll(env);
  await post(env, { author: "Di", email: "d@example.com", stars: 1 }); // still pending
  page = await get(env);
  assert.deepEqual(page.rating, { count: 2, average: 4.5 });
  assert.deepEqual(page.comments.map((c: { author: string; stars: number | null }) => [c.author, c.stars]).sort(), [["Ann", 5], ["Bo", 4], ["Cy", null]]);

  // A reply to an approved comment cannot rate, so it never counts either.
  const top = page.comments.find((c: { author: string }) => c.author === "Ann");
  assert.equal((await post(env, { author: "Ed", email: "e@example.com", parentId: top.id })).status, 201);
  approveAll(env);
  page = await get(env);
  assert.deepEqual(page.rating, { count: 3, average: 3.33 }, "Di's 1 star is approved now; Ed's reply adds nothing");
});

test("without ?rating=1 GET answers exactly as before ratings, with one query", async () => {
  const env = envWith();
  await post(env, { author: "Ann", email: "a@example.com", stars: 5 });
  approveAll(env);
  const queries: string[] = [];
  const db = env.COMMENTS_DB;
  const counted = { ...env, COMMENTS_DB: { ...db, prepare: (sql: string) => { queries.push(sql); return db.prepare(sql); } } };
  const page = await get(counted as never, false);
  assert.deepEqual(Object.keys(page), ["url", "count", "comments", "closed"]);
  assert.deepEqual(Object.keys(page.comments[0]), ["id", "author", "body", "created_at", "avatar_hash", "parent_id"]);
  assert.equal(queries.length, 1);
});

test("the page's rating reads only the partial rating index, never the comment rows", () => {
  const env = envWith();
  const plan = env.COMMENTS_DB.sqlite.prepare(`EXPLAIN QUERY PLAN SELECT COUNT(*) AS count, AVG(stars) AS average FROM comments
       WHERE url = ? AND status = 'approved' AND parent_id IS NULL AND stars IS NOT NULL`).all(PAGE).map((r) => String(r.detail));
  assert.deepEqual(plan, ["SEARCH comments USING COVERING INDEX idx_comments_rating (url=? AND status=? AND parent_id=? AND stars>?)"]);
});

test("the admin list shows a rating only on comments that carry one", async () => {
  const env = envWith();
  await post(env, { author: "Ann", email: "a@example.com", stars: 3 });
  await post(env, { author: "Bo", email: "b@example.com" });
  const res = await call(admin.onRequestGet as never, { path: "/api/comments/admin", headers: { authorization: basic(PASSWORD) }, env });
  const list = JSON.parse(res.body).comments as Record<string, unknown>[];
  const byAuthor = Object.fromEntries(list.map((c) => [c.author, c]));
  assert.equal(byAuthor.Ann.stars, 3);
  assert.ok(!("stars" in byAuthor.Bo), "an unrated comment's answer is unchanged");
});
