// Cloudflare Pages Function: comments API.
//   GET  /api/comments?url=/blog/post/   → approved comments for that page
//                                           (&rating=1 adds stars and the page's
//                                           rating: count, average)
//   POST /api/comments                   → submit a comment (Turnstile-verified,
//                                           spam-checked, stored as `pending`),
//                                           optionally with 1–5 `stars`
//
// No accounts: a comment is a name + optional email + body. Identity is kept for
// compliance ("who and what") as a SALTED hash of the IP plus the user-agent —
// the raw IP (PII) is never stored. New comments are held for moderation.

import {
  Env, CommentRow, json, sha256hex, verifyTurnstile, turnstileSecret, normaliseURL,
  isSpam, closeWindowMs, isClosed, purgeExpired,
} from "./_lib";
import { notifyByEmail } from "./_mail";
import { ensureSchema } from "./_schema";

// lastActivity is the newest comment on a thread (approved or pending — a
// held comment is still activity). Null when the thread is empty. Only queried
// when auto-close is on, so the common path keeps its single SELECT.
async function lastActivity(env: Env, url: string): Promise<string | null> {
  const row = await env.COMMENTS_DB.prepare(
    `SELECT MAX(created_at) AS last FROM comments
       WHERE url = ? AND status IN ('approved', 'pending')`,
  ).bind(url).first<{ last: string | null }>();
  return row?.last ?? null;
}

// pageRating is the count and average (two decimals) of the stars on a page's
// approved top-level comments, over the whole thread rather than the 500 rows
// the list returns. The conditions match idx_comments_rating, a partial index
// holding only rated, approved, top-level rows, so D1 reads one index entry per
// rating and never the comments themselves.
async function pageRating(env: Env, url: string): Promise<{ count: number; average: number | null }> {
  const row = (await env.COMMENTS_DB.prepare(
    `SELECT COUNT(*) AS count, AVG(stars) AS average FROM comments
       WHERE url = ? AND status = 'approved' AND parent_id IS NULL AND stars IS NOT NULL`,
  ).bind(url).first<{ count: number; average: number | null }>())!;
  return { count: row.count, average: row.average == null ? null : Math.round(row.average * 100) / 100 };
}

export const onRequestGet: PagesFunction<Env> = async ({ request, env }) => {
  // Fail clean (JSON 503) rather than throwing an unhandled exception (a raw
  // Cloudflare 500) when the D1 binding is missing — e.g. before it's wired.
  if (!env.COMMENTS_DB) return json({ error: "comments not configured" }, 503);
  await ensureSchema(env);

  const params = new URL(request.url).searchParams;
  const url = normaliseURL(params.get("url"));
  if (!url) return json({ error: "a valid ?url= is required" }, 400);

  // `?rating=1` (sent by the widget with "rating": true, or by a build step
  // that wants the page's aggregateRating) adds each comment's `stars` and the
  // page's `rating`. Without it the answer and the queries are what they were
  // before ratings existed.
  const withRating = params.get("rating") === "1";
  const order = env.COMMENTS_ORDER === "oldest" ? "ASC" : "DESC";
  const { results } = await env.COMMENTS_DB.prepare(
    `SELECT id, author, body, created_at, avatar_hash, parent_id${withRating ? ", stars" : ""}
       FROM comments WHERE url = ? AND status = 'approved'
       ORDER BY created_at ${order} LIMIT 500`,
  ).bind(url).all<CommentRow>();

  // Report whether the thread is closed so the widget can hide the form. The
  // publish date (server-rendered into the widget) anchors an empty thread.
  const windowMs = closeWindowMs(env);
  const closed = windowMs > 0 && isClosed(windowMs, await lastActivity(env, url), params.get("published"));

  const page = { url, count: results.length, comments: results, closed };
  return json(withRating ? { ...page, rating: await pageRating(env, url) } : page);
};

interface Body {
  url?: string;
  author?: string;
  email?: string;
  body?: string;
  token?: string; // Turnstile response
  published?: string; // post publish date, anchors auto-close for an empty thread
  parentId?: string; // id of the (approved, top-level) comment this replies to
  stars?: unknown; // optional 1–5 rating; top-level comments only
}

export const onRequestPost: PagesFunction<Env> = async ({ request, env, waitUntil }) => {
  let payload: Body;
  try {
    payload = (await request.json()) as Body;
  } catch {
    return json({ error: "invalid JSON" }, 400);
  }

  // Both bindings are required to accept a comment; fail clean before touching
  // D1 (which the close-check below queries) so a missing binding is a 503, not
  // a raw 500.
  const secret = turnstileSecret(env);
  if (!env.COMMENTS_DB || !secret) {
    return json({ error: "comments not configured" }, 503);
  }
  await ensureSchema(env);

  const url = normaliseURL(payload.url);
  const author = (payload.author || "").trim().slice(0, 80);
  const email = (payload.email || "").trim().slice(0, 254);
  const body = (payload.body || "").trim().slice(0, 5000);
  if (!url || !author || !email || !body) {
    return json({ error: "url, author, email and body are required" }, 422);
  }
  if (!/^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(email)) {
    return json({ error: "a valid email is required" }, 422);
  }

  // An optional rating: a whole number of stars from 1 to 5, given with a
  // top-level comment only (a reply answers a comment, it doesn't rate the
  // page). Absent or null means none. Checked before any query or Turnstile.
  let stars: number | null = null;
  if (payload.stars != null) {
    const s = payload.stars;
    if (typeof s !== "number" || !Number.isInteger(s) || s < 1 || s > 5) {
      return json({ error: "stars must be a whole number from 1 to 5" }, 422);
    }
    if (payload.parentId) {
      return json({ error: "a reply cannot carry a rating" }, 422);
    }
    stars = s;
  }

  // Refuse a closed thread before spending a Turnstile verification.
  const windowMs = closeWindowMs(env);
  if (windowMs > 0 && isClosed(windowMs, await lastActivity(env, url), payload.published || null)) {
    return json({ error: "comments closed" }, 403);
  }

  // One pending comment per person per thread: a visitor who already has a
  // comment awaiting review on this page can't stack up more — they must wait
  // until it's moderated (approved, marked spam, or deleted) before adding
  // another. Keyed on the (now required) email, case-insensitively.
  const pending = await env.COMMENTS_DB.prepare(
    `SELECT 1 FROM comments WHERE url = ? AND lower(email) = ? AND status = 'pending' LIMIT 1`,
  ).bind(url, email.toLowerCase()).first();
  if (pending) {
    return json({ error: "you already have a comment awaiting review on this page" }, 429);
  }

  // A reply must point at an approved, top-level comment on this same page.
  // Replies are one level deep, so the parent itself must have no parent.
  let parentId: string | null = null;
  if (payload.parentId) {
    const parent = await env.COMMENTS_DB.prepare(
      `SELECT 1 FROM comments
         WHERE id = ? AND url = ? AND status = 'approved' AND parent_id IS NULL LIMIT 1`,
    ).bind(payload.parentId, url).first();
    if (!parent) {
      return json({ error: "the comment you're replying to is no longer available" }, 400);
    }
    parentId = payload.parentId;
  }

  const ip = request.headers.get("cf-connecting-ip");
  if (!payload.token || !(await verifyTurnstile(secret, payload.token, ip))) {
    return json({ error: "captcha verification failed" }, 403);
  }

  const ua = request.headers.get("user-agent") || "";
  const spam = await isSpam(env, author, email, body, ip, ua);

  await env.COMMENTS_DB.prepare(
    `INSERT INTO comments
       (id, url, author, email, body, status, created_at, ip_hash, user_agent, avatar_hash, parent_id, stars)
     VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
  ).bind(
    crypto.randomUUID(),
    url,
    author,
    email || null,
    body,
    spam ? "spam" : "pending",
    new Date().toISOString(),
    // Store the IP hash only when a salt is configured: an unsalted sha256(ip)
    // over the 2^32 IPv4 space is trivially precomputable (reversible), which
    // would defeat the "raw IP is never recoverable" guarantee. No salt → store
    // nothing rather than a false-safe hash.
    ip && env.COMMENTS_IP_SALT ? await sha256hex(env.COMMENTS_IP_SALT + ip) : null,
    ua,
    email ? await sha256hex(email.toLowerCase()) : null,
    parentId,
    stars,
  ).run();

  // Email a moderation notice for genuine (non-spam) comments, in the background
  // so delivery never blocks the response (#1.8.16). A no-op unless configured.
  if (!spam) {
    waitUntil(notifyByEmail(env, { url, author, body }));
  }
  // Retention, in the background: a no-op unless COMMENTS_RETENTION_DAYS is set.
  waitUntil(purgeExpired(env).then(() => undefined));

  // Never reveal the spam verdict to the submitter — a spammer must not learn
  // they were filtered. Both paths look like "thanks, awaiting review".
  return json({ ok: true, status: "pending" }, 201);
};
