-- D1 schema for the ssg poll worker (schema version 1).
-- The worker creates this table on first use (functions/api/poll/_store.ts),
-- so applying the file by hand is optional. Keep the two in sync. To apply it:
--   npx wrangler d1 execute <database> --file=workers/poll/schema.sql --remote
--
-- One row per vote and nothing about the voter: no address, no cookie, no IP.

CREATE TABLE IF NOT EXISTS poll_votes (
  id         TEXT PRIMARY KEY,   -- uuid
  poll_id    TEXT NOT NULL,      -- the poll's id from the page's front matter
  choice     INTEGER NOT NULL,   -- the answer's position, counting from 0
  site       TEXT NOT NULL,      -- the host the vote came from, e.g. "example.com"
  source     TEXT,               -- the page's utm_source, when it had one
  created_at TEXT NOT NULL       -- ISO 8601, UTC
);
CREATE INDEX IF NOT EXISTS idx_poll_votes_poll ON poll_votes (poll_id, choice);
