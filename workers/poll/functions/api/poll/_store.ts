// The votes table. A leading underscore keeps this file out of the Pages route
// table — it is imported, never served.
//
// One row per vote and nothing about the voter: the poll, the answer's
// position, the host it came from, an optional utm_source and the time. The
// table is created on first use, so binding the database is the only setup
// step; keep the statements in sync with schema.sql.

import type { Poll } from "./_registry";

const STATEMENTS = [
  `CREATE TABLE IF NOT EXISTS poll_votes (
     id         TEXT PRIMARY KEY,
     poll_id    TEXT NOT NULL,
     choice     INTEGER NOT NULL,
     site       TEXT NOT NULL,
     source     TEXT,
     created_at TEXT NOT NULL
   )`,
  `CREATE INDEX IF NOT EXISTS idx_poll_votes_poll ON poll_votes (poll_id, choice)`,
];

// One promise per database and isolate; a failure is forgotten so the next
// request retries.
const ready = new WeakMap<D1Database, Promise<void>>();

export function ensureSchema(db: D1Database): Promise<void> {
  let p = ready.get(db);
  if (!p) {
    p = db.batch(STATEMENTS.map((s) => db.prepare(s))).then(() => undefined);
    void p.catch(() => ready.delete(db));
    ready.set(db, p);
  }
  return p;
}

export interface Tally {
  total: number;
  counts: number[];
}

// tally counts the votes of poll by answer. Rows for a position the poll no
// longer has (its list was shortened after votes came in) are not counted.
export async function tally(db: D1Database, poll: Poll): Promise<Tally> {
  const { results } = await db
    .prepare("SELECT choice, COUNT(*) AS n FROM poll_votes WHERE poll_id = ?1 GROUP BY choice")
    .bind(poll.id)
    .all<{ choice: number; n: number }>();
  const counts = new Array<number>(poll.answers).fill(0);
  for (const row of results) {
    if (row.choice >= 0 && row.choice < poll.answers) counts[row.choice] = Number(row.n);
  }
  return { total: counts.reduce((a, b) => a + b, 0), counts };
}

export interface NewVote {
  pollId: string;
  choice: number;
  site: string;
  source: string | null;
}

export async function addVote(db: D1Database, vote: NewVote, now: Date): Promise<void> {
  await db
    .prepare("INSERT INTO poll_votes (id, poll_id, choice, site, source, created_at) VALUES (?1, ?2, ?3, ?4, ?5, ?6)")
    .bind(crypto.randomUUID(), vote.pollId, vote.choice, vote.site, vote.source, now.toISOString())
    .run();
}
