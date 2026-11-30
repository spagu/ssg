// Cloudflare Pages Function: double opt-in confirmation.
//   GET  /api/newsletter/confirm?token=…  a localised page with one button
//   POST /api/newsletter/confirm?token=…  pending → confirmed
//
// The link in the confirmation mail is the GET. Confirming takes the extra
// click on purpose: corporate mail scanners and link previewers fetch every URL
// in a message, and a GET that confirmed would complete a sign-up somebody
// else made for this address — the very thing double opt-in exists to prevent.
//
// The "confirmed" page and the optional welcome mail can carry the site's own
// texts (NEWSLETTER_MAIL_TEMPLATES, #472). The welcome mail goes out only from
// the POST whose UPDATE moved the row from pending to confirmed: the UPDATE is
// conditional on the status, so of two simultaneous POSTs only one changes the
// row, and a confirmed row is answered before any mail is considered.

import { isToken, unsubscribeBase } from "./_lib";
import type { Env } from "./_lib";
import { ensureSchema } from "./_schema";
import { findBy, confirm, purgeExpired } from "./_store";
import { STRINGS, pickLang } from "./_i18n";
import type { Strings } from "./_i18n";
import { action, message, page } from "./_pages";
import { sendWelcome } from "./_mail";
import { loadMailTemplates } from "./_mail-templates-load";
import type { PageText } from "./_mail-templates";

// lookup resolves the token and the language its page should speak.
async function lookup(request: Request, env: Env) {
  const url = new URL(request.url);
  const token = url.searchParams.get("token");
  const row = isToken(token) ? await findBy(env, "token", token) : null;
  const lang = pickLang(request, row?.language);
  return { url, token, row, lang, t: STRINGS[lang] };
}

// confirmed is the page after a confirm: the site's own heading and HTML
// fragment when it wrote them (the page's CSP still applies to the fragment),
// the built-in ones otherwise.
function confirmed(lang: string, t: Strings, custom?: PageText): Response {
  const title = custom?.title ?? t.confirmTitle;
  return custom?.html === undefined ? message(lang, title, t.confirmDone) : page(lang, title, custom.html);
}

export const onRequestGet: PagesFunction<Env> = async ({ request, env }) => {
  if (!env.NEWSLETTER_DB) {
    const lang = pickLang(request);
    return message(lang, STRINGS[lang].confirmTitle, STRINGS[lang].not_configured, 503);
  }
  await ensureSchema(env);
  const { url, token, row, lang, t } = await lookup(request, env);
  if (row?.status === "confirmed") return confirmed(lang, t, (await loadMailTemplates(env, request))?.[lang]?.confirmed);
  // Unknown, purged, or unsubscribed since: an old confirmation link must not
  // quietly re-subscribe someone who has left.
  if (!row || row.status !== "pending") return message(lang, t.confirmTitle, t.invalid, 404);
  return action(lang, t.confirmTitle, t.confirmAsk, t.confirmButton, `${url.pathname}?token=${token}`);
};

export const onRequestPost: PagesFunction<Env> = async ({ request, env, waitUntil }) => {
  if (!env.NEWSLETTER_DB) {
    const lang = pickLang(request);
    return message(lang, STRINGS[lang].confirmTitle, STRINGS[lang].not_configured, 503);
  }
  await ensureSchema(env);
  const { row, lang, t } = await lookup(request, env);
  if (row?.status === "confirmed") return confirmed(lang, t, (await loadMailTemplates(env, request))?.[lang]?.confirmed);
  if (!row || !(await confirm(env, row.token))) return message(lang, t.confirmTitle, t.invalid, 404);
  waitUntil(purgeExpired(env).then(() => undefined));
  const custom = (await loadMailTemplates(env, request))?.[lang];
  waitUntil(sendWelcome(env, row.email, lang, unsubscribeBase(new URL(request.url).origin) + row.token, custom?.welcome));
  return confirmed(lang, t, custom?.confirmed);
};
