// A D1 stand-in that runs real SQL on node:sqlite (SQLite, the engine D1 is
// built on): the tests check what the endpoint leaves in the table, which a
// recording fake would only repeat back. The same surface as the newsletter
// template's test/sqlite-d1.ts: prepare/bind/first/all/run and batch.
import { DatabaseSync } from "node:sqlite";

type Arg = string | number | bigint | null | Uint8Array;

export function sqliteD1(sqlite = new DatabaseSync(":memory:")) {
  const exec = (sql: string, args: unknown[]) => {
    const stmt = sqlite.prepare(sql);
    const bound = args.map((v) => {
      if (v === undefined) throw new Error("D1_TYPE_ERROR: Type 'undefined' not supported");
      return v as Arg;
    });
    if (stmt.columns().length === 0) {
      const r = stmt.run(...bound);
      return { results: [] as Record<string, unknown>[], meta: { changes: Number(r.changes) } };
    }
    return { results: stmt.all(...bound).map((row) => ({ ...row })), meta: { changes: 0 } };
  };
  const statement = (sql: string, args: unknown[] = []) => ({
    sql,
    args,
    bind: (...a: unknown[]) => statement(sql, a),
    async all() {
      return { success: true, ...exec(sql, args) };
    },
    async run() {
      return { success: true, ...exec(sql, args) };
    },
  });
  return {
    sqlite,
    prepare: (sql: string) => statement(sql),
    async batch(list: ReturnType<typeof statement>[]) {
      sqlite.exec("BEGIN");
      try {
        const out = list.map((s) => ({ success: true, ...exec(s.sql, s.args) }));
        sqlite.exec("COMMIT");
        return out;
      } catch (e) {
        sqlite.exec("ROLLBACK");
        throw e;
      }
    },
  };
}
export type SqliteD1 = ReturnType<typeof sqliteD1>;

// rows lists what the votes table holds, oldest first.
export function rows(d1: SqliteD1): Record<string, unknown>[] {
  return d1.sqlite
    .prepare("SELECT poll_id, choice, site, source, created_at FROM poll_votes ORDER BY created_at, rowid")
    .all()
    .map((r) => ({ ...r }));
}
