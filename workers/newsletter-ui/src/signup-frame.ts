// One step of the sign-up path preview (#494) as its own document, for a frame
// in the panel: GET {base}/api/signup-preview/frame?lang=pl&step=confirmAsk&scheme=dark.
//
// Why a document of its own and not srcdoc: a srcdoc frame inherits the
// panel's Content-Security-Policy, which blocks the inline styles every one of
// these pages and mails is made of. Served on its own, each page keeps its own
// policy — the template's header, as a reader gets it, so a remote image shows
// only if NEWSLETTER_PAGE_IMG_SRC allows it — with two changes the panel needs:
// the panel may frame it (frame-ancestors 'self'), and 'self' in img-src also
// means the site, whose page a reader is on. The panel frames it with an empty
// `sandbox`: no script, no form, an opaque origin.
//
// The scheme: the pages and mails choose their colours with
// prefers-color-scheme, so each step is shown twice, with that query decided
// here — `dark` makes the dark rules apply, `light` makes them not apply —
// whatever the admin's own system prefers. Only the copy in the frame is
// changed; readers get the page as it is.

import { json } from "./lib";
import { siteOf } from "./render";
import { escapeHtml } from "./render-entities";
import type { RouteContext } from "./router";
import { loadSignupPreview } from "./signup-source";
import type { MailStep, Step } from "./signup-source";

export type Scheme = "light" | "dark";
export const SCHEMES: readonly Scheme[] = ["light", "dark"];

// A mail has no policy of its own: this one lets the mail's styles apply and
// its https images load, as a mail app showing images would, and nothing else.
export const MAIL_CSP = "default-src 'none'; style-src 'unsafe-inline'; img-src https: data:; base-uri 'none'; form-action 'none'; frame-ancestors 'self'";

// Always true and always false media features for a 390px-wide frame: they
// stand in for the scheme query anywhere it appears, "and"-joined or not.
const ALWAYS = "(min-width:0px)";
const NEVER = "(max-width:0px)";
const SCHEME_QUERY = /\(\s*prefers-color-scheme\s*:\s*(dark|light)\s*\)/gi;

// forceScheme decides prefers-color-scheme in every <style> element of html.
export function forceScheme(html: string, scheme: Scheme): string {
  return html.replace(/(<style\b[^>]*>)([\s\S]*?)(<\/style>)/gi, (_, open: string, css: string, close: string) =>
    open + css.replace(SCHEME_QUERY, (_q, want: string) => (want.toLowerCase() === scheme ? ALWAYS : NEVER)) + close,
  );
}

// framedPolicy is a page's own policy, framed by the panel: frame-ancestors
// 'self' in place of its own, and the site's origin wherever img-src says 'self'.
export function framedPolicy(csp: string, siteUrl: string): string {
  const directives = csp
    .split(";")
    .map((d) => d.trim())
    .filter((d) => d && !/^frame-ancestors\b/i.test(d))
    .map((d) => (/^img-src\b/i.test(d) ? d.replace("'self'", `'self' ${siteUrl}`) : d));
  return [...directives, "frame-ancestors 'self'"].join("; ");
}

// textDocument shows a mail's plain-text part as a mail app does: as written,
// wrapped, in the built-in colours of the template's pages (WCAG 2.2 AA:
// #202124 on #ffffff 16.1:1, #e8eaed on #202124 13.2:1).
export function textDocument(lang: string, subject: string, text: string): string {
  return `<!doctype html>
<html lang="${escapeHtml(lang)}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>${escapeHtml(subject)}</title>
<style>
:root{color-scheme:light dark}
body{margin:0;padding:16px;background:#ffffff;color:#202124;font:15px/1.5 ui-monospace,"SFMono-Regular",Menlo,Consolas,monospace}
pre{margin:0;white-space:pre-wrap;overflow-wrap:anywhere;font:inherit}
@media (prefers-color-scheme:dark){body{background:#202124;color:#e8eaed}}
</style>
</head>
<body><pre>${escapeHtml(text)}</pre></body>
</html>`;
}

// frameOf is the document and policy for one step, or null for a mail that
// is not sent (nothing to show).
export function frameOf(step: Step, scheme: Scheme, lang: string, siteUrl: string): { html: string; csp: string } | null {
  if (step.kind === "page") return { html: forceScheme(step.html, scheme), csp: framedPolicy(step.csp, siteUrl) };
  const mail = step as MailStep;
  if (!mail.sent) return null;
  const html = mail.html ?? textDocument(lang, String(mail.subject), String(mail.text));
  return { html: forceScheme(html, scheme), csp: MAIL_CSP };
}

const isScheme = (v: string | null): v is Scheme => v !== null && (SCHEMES as readonly string[]).includes(v);

// GET /api/signup-preview/frame?lang&step&scheme → text/html with its own policy.
export async function signupFrame({ env, url }: RouteContext): Promise<Response> {
  const scheme = url.searchParams.get("scheme");
  if (!isScheme(scheme)) return json({ error: "invalid_input", detail: "scheme must be light or dark" }, 400);
  const preview = await loadSignupPreview(env, url.searchParams.get("lang") || "en");
  if (preview instanceof Response) return preview;
  const step = preview.steps.find((s) => s.id === url.searchParams.get("step"));
  if (!step) return json({ error: "not_found", detail: "no such step" }, 404);
  // loadSignupPreview answered, so the site URL is set.
  const frame = frameOf(step, scheme, preview.language, (siteOf(env) as { url: string }).url);
  if (!frame) return json({ error: "not_sent", detail: "this mail is not sent" }, 404);
  return new Response(frame.html, { headers: { "content-type": "text/html; charset=utf-8", "content-security-policy": frame.csp } });
}
