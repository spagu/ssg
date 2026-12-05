// Cloudflare Pages Function: the sign-up path as a reader gets it (#494).
//   GET /api/newsletter/preview?lang=pl
//   Authorization: Bearer <NEWSLETTER_PREVIEW_KEY>
//
// Called by the newsletter-ui panel, server to server, so the panel can show
// the two mails and the five pages this deployment would answer with — from
// the site's own texts file and this deployment's settings, which only this
// side knows — together with what the worker would log about them. The panel
// checks its own admin's permission; this endpoint checks the key both share.
//
// Read-only: no database, no mail, no token of a real subscriber
// (_signup-preview.ts). Without NEWSLETTER_PREVIEW_KEY the endpoint does not
// exist (404); a key shorter than MIN_KEY is refused as a configuration error.

import { json, sha256hex } from "./_lib";
import type { Env } from "./_lib";
import { STRINGS } from "./_i18n";
import { signupPreview } from "./_signup-preview";

// MIN_KEY: the shortest key accepted, in characters — 32 random bytes in
// base64 are 44.
export const MIN_KEY = 32;

// sameKey compares the Authorization header with the expected one through
// their hashes, so the comparison takes the same time wherever they differ.
async function sameKey(header: string | null, key: string): Promise<boolean> {
  return header !== null && (await sha256hex(header)) === (await sha256hex(`Bearer ${key}`));
}

export const onRequestGet: PagesFunction<Env> = async ({ request, env }) => {
  const key = env.NEWSLETTER_PREVIEW_KEY;
  if (!key) return json({ error: "not_found" }, 404);
  if (key.length < MIN_KEY) return json({ error: "preview_key_too_short", detail: `NEWSLETTER_PREVIEW_KEY must be at least ${MIN_KEY} characters` }, 503);
  if (!(await sameKey(request.headers.get("authorization"), key))) return json({ error: "unauthorized" }, 401);
  const lang = new URL(request.url).searchParams.get("lang") || "en";
  if (!Object.hasOwn(STRINGS, lang)) {
    return json({ error: "invalid_language", detail: `lang must be one of ${Object.keys(STRINGS).join(", ")}` }, 400);
  }
  return json(await signupPreview(env, request, lang));
};
