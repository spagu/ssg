// Cloudflare Pages Function: double opt-in confirmation.
//   GET  /api/newsletter/confirm?token=…  a localised page with one button
//   POST /api/newsletter/confirm?token=…  pending → confirmed
//
// The link in the confirmation mail is the GET. Confirming takes the extra
// click on purpose: corporate mail scanners and link previewers fetch every URL
// in a message, and a GET that confirmed would complete a sign-up somebody
// else made for this address — the very thing double opt-in exists to prevent.
//
// Both pages and the optional welcome mail can carry the site's own texts
// (NEWSLETTER_MAIL_TEMPLATES, #472 and #475), and every page its look. The welcome mail goes out only from
// the POST whose UPDATE moved the row from pending to confirmed: the UPDATE is
// conditional on the status, so of two simultaneous POSTs only one changes the
// row, and a confirmed row is answered before any mail is considered.

import { isToken, unsubscribeBase } from "./_lib";
import type { Env } from "./_lib";
import { ensureSchema } from "./_schema";
import { findBy, confirm, purgeExpired } from "./_store";
import { STRINGS, pickLang } from "./_i18n";
import { message } from "./_pages";
import { sendWelcome } from "./_mail";
import { loadMailTemplates } from "./_mail-templates-load";
import { pageLook } from "./_page-brand";
import { confirmAskPage, confirmOnOpen, confirmedPage, invalidLinkPage } from "./_signup-pages";

// lookup resolves the token, the language its page should speak, and the
// site's own texts for that language and look for the page.
async function lookup(request: Request, env: Env) {
  const url = new URL(request.url);
  const token = url.searchParams.get("token");
  const row = isToken(token) ? await findBy(env, "token", token) : null;
  const lang = pickLang(request, row?.language);
  const site = await loadMailTemplates(env, request);
  return { url, token, row, lang, custom: site?.texts[lang], brand: pageLook(env, site?.page) };
}

const notConfigured = async (request: Request, env: Env): Promise<Response> => {
  const lang = pickLang(request);
  return message(lang, STRINGS[lang].confirmTitle, STRINGS[lang].not_configured, 503, pageLook(env, (await loadMailTemplates(env, request))?.page));
};

export const onRequestGet: PagesFunction<Env> = async ({ request, env }) => {
  if (!env.NEWSLETTER_DB) return notConfigured(request, env);
  await ensureSchema(env);
  const { url, token, row, lang, custom, brand } = await lookup(request, env);
  if (row?.status === "confirmed") return confirmedPage(lang, custom, brand);
  // Unknown, purged, or unsubscribed since: an old confirmation link must not
  // quietly re-subscribe someone who has left.
  if (!row || row.status !== "pending") return invalidLinkPage(lang, "confirm", brand);
  return confirmAskPage(lang, `${url.pathname}?token=${token}`, custom, brand, confirmOnOpen(env));
};

export const onRequestPost: PagesFunction<Env> = async ({ request, env, waitUntil }) => {
  if (!env.NEWSLETTER_DB) return notConfigured(request, env);
  await ensureSchema(env);
  const { row, lang, custom, brand } = await lookup(request, env);
  if (row?.status === "confirmed") return confirmedPage(lang, custom, brand);
  if (!row || !(await confirm(env, row.token))) return invalidLinkPage(lang, "confirm", brand);
  waitUntil(purgeExpired(env).then(() => undefined));
  waitUntil(sendWelcome(env, row.email, lang, unsubscribeBase(new URL(request.url).origin) + row.token, custom?.welcome));
  return confirmedPage(lang, custom, brand);
};
