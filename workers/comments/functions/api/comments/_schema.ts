// Runtime schema self-init. A leading underscore keeps this file out of the
// Pages route table — it is imported by the handlers, never served.
//
// The worker creates its D1 table (and indexes) on first use, so binding the D1
// database is the ONLY setup step — no manual `wrangler d1 execute`. Every
// statement is IF NOT EXISTS, so it is a no-op once the table exists, and it
// runs at most once per isolate (the promise is cached).
//
// Keep these statements in sync with schema.sql, which stays as the canonical
// schema for anyone who prefers to apply it by hand.

import { Env } from "./_lib";

const STATEMENTS = [
  `CREATE TABLE IF NOT EXISTS comments (
     id          TEXT PRIMARY KEY,
     url         TEXT NOT NULL,
     author      TEXT NOT NULL,
     email       TEXT,
     body        TEXT NOT NULL,
     status      TEXT NOT NULL DEFAULT 'pending',
     created_at  TEXT NOT NULL,
     ip_hash     TEXT,
     user_agent  TEXT,
     avatar_hash TEXT,
     parent_id   TEXT,
     stars       INTEGER CHECK (stars BETWEEN 1 AND 5)
   )`,
  `CREATE INDEX IF NOT EXISTS idx_comments_url_status ON comments (url, status, created_at)`,
  `CREATE INDEX IF NOT EXISTS idx_comments_status ON comments (status, created_at)`,
  // Who moderated what (GO-136, _events.ts): a new table, so databases created
  // before it get it here — no existing column changes.
  `CREATE TABLE IF NOT EXISTS comment_events (
     id          TEXT PRIMARY KEY,
     comment_id  TEXT,
     action      TEXT NOT NULL,
     actor       TEXT NOT NULL,
     mode        TEXT NOT NULL,
     detail      TEXT,
     created_at  TEXT NOT NULL
   )`,
  `CREATE INDEX IF NOT EXISTS idx_comment_events_comment ON comment_events (comment_id, created_at)`,
];

// Columns added to databases created before them, in order (see ensureSchema).
export const MIGRATIONS = ["parent_id TEXT", "stars INTEGER CHECK (stars BETWEEN 1 AND 5)"];

// Statements that need a migrated column, run after MIGRATIONS. The rating
// index is partial: it holds only rated, approved, top-level rows, so a page's
// count and average read one entry per rating (see pageRating in index.ts).
const AFTER_MIGRATIONS = [
  `CREATE INDEX IF NOT EXISTS idx_comments_rating ON comments (url, status, parent_id, stars)
     WHERE status = 'approved' AND parent_id IS NULL AND stars IS NOT NULL`,
];

let ready: Promise<void> | null = null;

// ensureSchema creates the table + indexes once per isolate, then runs any
// column migrations. Idempotent, cached so the common path pays nothing after
// the first request. On failure it clears the cache so a later request retries.
export function ensureSchema(env: Env): Promise<void> {
  if (!ready) {
    ready = (async () => {
      await env.COMMENTS_DB.batch(STATEMENTS.map((s) => env.COMMENTS_DB.prepare(s)));
      // SQLite has no "ADD COLUMN IF NOT EXISTS". A duplicate-column error means
      // the table already has it (or a concurrent first request just added it);
      // any other error is real and rethrown, so the next request retries
      // instead of the isolate running without the column.
      for (const column of MIGRATIONS) {
        try {
          await env.COMMENTS_DB.prepare(`ALTER TABLE comments ADD COLUMN ${column}`).run();
        } catch (e) {
          if (!/duplicate column/i.test(String(e))) throw e;
        }
      }
      await env.COMMENTS_DB.batch(AFTER_MIGRATIONS.map((s) => env.COMMENTS_DB.prepare(s)));
    })().catch((e) => {
      ready = null;
      throw e;
    });
  }
  return ready;
}
