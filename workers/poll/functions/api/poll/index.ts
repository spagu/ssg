// Cloudflare Pages Function: one-question polls.
//   GET  /api/poll?id=<poll>                       → {id, open, total, counts}
//   POST /api/poll {id, choice, token, source?}    → the same, after the vote
//
// `choice` is the answer's position, counting from 0 as `counts` does. Only
// polls in the build's registry are accepted (_registry.ts). Errors are
// {error: code}: 400 invalid_body, 403 captcha_failed, 404 unknown_poll,
// 409 closed (with the final counts), 422 invalid_choice, 503 not_configured.
//
// Nothing identifies the voter: no address, no cookie, no IP — not even
// towards Turnstile. A browser remembers its own answer in localStorage; that
// is poll.js, not this endpoint.

import { database, json, turnstileSecret, verifyTurnstile } from "./_lib";
import type { Env } from "./_lib";
import { isChoice, isPollId, readJSON, readVote } from "./_input";
import { isOpen, loadPolls } from "./_registry";
import type { Poll } from "./_registry";
import { addVote, ensureSchema, tally } from "./_store";

type ErrorCode = "invalid_body" | "captcha_failed" | "unknown_poll" | "closed" | "invalid_choice" | "not_configured";

const STATUS: Record<ErrorCode, number> = {
  invalid_body: 400,
  captcha_failed: 403,
  unknown_poll: 404,
  closed: 409,
  invalid_choice: 422,
  not_configured: 503,
};

const fail = (code: ErrorCode, extra: Record<string, unknown> = {}): Response => json({ error: code, ...extra }, STATUS[code]);

// state is the answer both methods give: the poll, whether it takes votes,
// and the counts by answer.
async function state(db: D1Database, poll: Poll, now: number) {
  await ensureSchema(db);
  return { id: poll.id, open: isOpen(poll, now), ...(await tally(db, poll)) };
}

// lookup resolves the database and the poll, or the error that stops the
// request. Configuration comes first: on a broken deploy every poll is
// "unknown", which would send a site owner looking in the wrong place.
async function lookup(env: Env, id: unknown): Promise<{ db: D1Database; poll: Poll } | Response> {
  const db = database(env);
  const polls = db ? await loadPolls() : null;
  if (!db || !polls) return fail("not_configured");
  const poll = isPollId(id) ? polls.get(id) : undefined;
  return poll ? { db, poll } : fail("unknown_poll");
}

export const onRequestGet: PagesFunction<Env> = async ({ request, env }) => {
  const found = await lookup(env, new URL(request.url).searchParams.get("id"));
  if (found instanceof Response) return found;
  return json(await state(found.db, found.poll, Date.now()));
};

export const onRequestPost: PagesFunction<Env> = async ({ request, env }) => {
  const body = await readJSON(request);
  const vote = body && readVote(body);
  if (!vote) return fail("invalid_body");
  const secret = turnstileSecret(env);
  if (!secret) return fail("not_configured");
  const found = await lookup(env, vote.id);
  if (found instanceof Response) return found;
  const { db, poll } = found;

  // A closed poll answers with its final result, so a page left open past
  // the closing time can show it instead of an error.
  const now = Date.now();
  if (!isOpen(poll, now)) return fail("closed", await state(db, poll, now));
  if (!isChoice(vote.choice, poll.answers)) return fail("invalid_choice");
  if (!vote.token || !(await verifyTurnstile(secret, vote.token))) return fail("captcha_failed");

  await ensureSchema(db);
  await addVote(db, { pollId: poll.id, choice: vote.choice, site: new URL(request.url).host, source: vote.source }, new Date(now));
  return json(await state(db, poll, now));
};
