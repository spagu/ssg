// Where the sign-up path preview (#494) comes from: the `newsletter` template
// on the site renders it — GET {NEWSLETTER_SITE_URL}/api/newsletter/preview —
// because only the template knows the site's texts file and its own settings
// (NEWSLETTER_MAIL_TEMPLATES, NEWSLETTER_PAGE_IMG_SRC,
// NEWSLETTER_CONFIRM_ON_OPEN), and its rendering stays in one place. This
// worker asks with the key both share, NEWSLETTER_PREVIEW_KEY; its own admin's
// permission is checked by the route, before anything is asked.
//
// Every failure is a JSON answer saying what to set or deploy; nothing here
// throws.

import type { Env } from "./lib";
import { json } from "./lib";
import { siteOf } from "./render";

// MIN_KEY mirrors the template's preview.ts: the shortest key it accepts.
export const MIN_KEY = 32;
export const PREVIEW_TIMEOUT_MS = 10_000;
export const PREVIEW_PATH = "/api/newsletter/preview";

// The parts of the template's answer this worker reads; the rest is passed on.
export interface MailStep {
  id: string;
  kind: "mail";
  sent: boolean;
  subject?: string;
  text?: string;
  html?: string | null;
  headers?: Record<string, string>;
}
export interface PageStep {
  id: string;
  kind: "page";
  status: number;
  csp: string;
  html: string;
}
export type Step = MailStep | PageStep;
export interface SignupPreview {
  language: string;
  steps: Step[];
  [more: string]: unknown;
}

const KEY_DETAIL = `set NEWSLETTER_PREVIEW_KEY to the same value (at least ${MIN_KEY} characters) in this worker and in the site's Pages project`;
const failed = (error: string, detail: string, status = 502): Response => json({ error, detail }, status);

// What the site's answer means when it is not the preview.
function refused(status: number, body: { error?: unknown; detail?: unknown } | null): Response {
  if (status === 404) return failed("preview_missing", `the site answered 404 at ${PREVIEW_PATH}: deploy the newsletter template of ssg 1.9.22 or later and ${KEY_DETAIL}`);
  if (status === 401) return failed("preview_key_mismatch", `the site refused the key: ${KEY_DETAIL}`);
  const detail = typeof body?.detail === "string" ? `: ${body.detail}` : "";
  return failed("preview_failed", `the site answered ${status} at ${PREVIEW_PATH}${detail}`);
}

const isPreview = (v: unknown): v is SignupPreview =>
  typeof v === "object" && v !== null && Array.isArray((v as SignupPreview).steps) && typeof (v as SignupPreview).language === "string";

// loadSignupPreview asks the site for the path in `lang` (passed on as given;
// the template names the languages it speaks when it refuses one).
export async function loadSignupPreview(env: Env, lang: string, fetchFn: typeof fetch = fetch): Promise<SignupPreview | Response> {
  const site = siteOf(env);
  if (!site) return failed("no_site_url", "set NEWSLETTER_SITE_URL to the site's https:// origin (where the newsletter template runs)", 503);
  const key = env.NEWSLETTER_PREVIEW_KEY ?? "";
  if (key.length < MIN_KEY) return failed("no_preview_key", KEY_DETAIL, 503);
  const url = `${site.url}${PREVIEW_PATH}?lang=${encodeURIComponent(lang)}`;
  let res: Response;
  try {
    res = await fetchFn(url, { headers: { authorization: `Bearer ${key}`, accept: "application/json" }, redirect: "manual", signal: AbortSignal.timeout(PREVIEW_TIMEOUT_MS) });
  } catch (e) {
    return failed("site_unreachable", `${url}: ${e instanceof Error ? e.message : String(e)}`);
  }
  const body: unknown = await res.json().catch(() => null);
  if (res.status === 400) return json(body, 400); // an unknown language: the template's own words
  if (res.status !== 200) return refused(res.status, body as { detail?: unknown } | null);
  return isPreview(body) ? body : failed("preview_failed", `the site's answer at ${PREVIEW_PATH} is not a preview`);
}
