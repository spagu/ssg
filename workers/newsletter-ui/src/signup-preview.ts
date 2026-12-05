// The sign-up path preview (#494): what a new reader gets — the confirmation
// mail, the page behind its link, the "confirmed" page, the welcome mail, the
// unsubscribe question and answer, the page for a link that is not valid any
// more — rendered by the `newsletter` template on the site (signup-source.ts).
//
//   GET  /api/signup-preview?lang=pl   the state above the frames: whether the
//        texts file is in use or why not, the colour pairs below 4.5:1, the
//        one-click setting, the checks, every line the worker would log, and
//        the steps without their HTML (each frame loads its own, signup-frame.ts)
//   POST /api/signup-preview/test {language, to?}   the two mails, "[TEST] "
//        in the subject, to the signed-in account's address (`auth` mode) or
//        to `to` (password and Access modes, where the panel knows no address)
//
// Nothing here writes a subscriber or reads one: the links in the mails carry
// the template's preview token, which no subscriber has.

import type { Admin } from "./auth";
import { readJson } from "./campaign-model";
import { takeTestSend } from "./campaign-limit";
import { confirmReady } from "./confirm-mail";
import { json } from "./lib";
import { isAddress } from "./mail/_mime";
import { sendMail, transportOf } from "./mail/_transport";
import type { RouteContext } from "./router";
import { loadSignupPreview } from "./signup-source";
import type { MailStep, Step } from "./signup-source";

// A language as the template names one ("pl"); the template decides which exist.
const LANGUAGE = /^[a-z]{2,3}(-[a-z0-9]{2,8})?$/i;

// outline is a step without its HTML and text: the frames fetch those.
function outline(step: Step) {
  if (step.kind === "page") return { id: step.id, kind: step.kind, status: step.status };
  return step.sent ? { id: step.id, kind: step.kind, sent: true, subject: step.subject, html: typeof step.html === "string" } : { id: step.id, kind: step.kind, sent: false };
}

// GET /api/signup-preview?lang=pl
export async function signupOverview({ env, url }: RouteContext): Promise<Response> {
  const lang = url.searchParams.get("lang") || "en";
  if (!LANGUAGE.test(lang)) return json({ error: "invalid_input", detail: "lang must be a language code" }, 400);
  const preview = await loadSignupPreview(env, lang);
  if (preview instanceof Response) return preview;
  return json({ ...preview, steps: preview.steps.map(outline) });
}

const sentMail = (s: Step): s is MailStep & { sent: true } => s.kind === "mail" && s.sent;

// POST /api/signup-preview/test {language?, to?} → {ok, to, sent: [step ids], transport}
export async function signupTest({ request, env, admin }: RouteContext): Promise<Response> {
  const b = (await readJson(request)) ?? {};
  const to = (admin as Admin).user?.email || b.to; // never null on an /api/ route
  if (typeof to !== "string" || !isAddress(to)) {
    return json({ error: "invalid_to", detail: "to must be an email address (in auth mode the signed-in account's address is used)" }, 400);
  }
  const language = b.language ?? "en";
  if (typeof language !== "string" || !LANGUAGE.test(language)) return json({ error: "invalid_input", detail: "language must be a language code" }, 400);
  const ready = confirmReady(env);
  if (ready instanceof Response) return ready;
  const preview = await loadSignupPreview(env, language);
  if (preview instanceof Response) return preview;
  if (!(await takeTestSend(env))) return json({ error: "test_limit", detail: "at most 10 test sends per hour" }, 429, { "retry-after": "3600" });
  const sent: string[] = [];
  for (const m of preview.steps.filter(sentMail)) {
    const result = await sendMail(env, { to, subject: `[TEST] ${m.subject}`, text: String(m.text), html: m.html ?? undefined, headers: m.headers });
    if (!result.ok) return json({ error: "send_failed", detail: result.detail, temporary: result.temporary, sent }, 502);
    sent.push(m.id);
  }
  return json({ ok: true, to, sent, transport: transportOf(env) });
}
