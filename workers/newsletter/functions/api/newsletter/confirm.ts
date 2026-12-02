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
import type { Strings } from "./_i18n";
import { action, message, result } from "./_pages";
import { sendWelcome } from "./_mail";
import { loadMailTemplates } from "./_mail-templates-load";
import { pageLook } from "./_page-brand";

// lookup resolves the token, the language its page should speak, and the
// site's own texts for that language and look for the page.
async function lookup(request: Request, env: Env) {
  const url = new URL(request.url);
  const token = url.searchParams.get("token");
  const row = isToken(token) ? await findBy(env, "token", token) : null;
  const lang = pickLang(request, row?.language);
  const site = await loadMailTemplates(env, request);
  return { url, token, row, lang, t: STRINGS[lang], custom: site?.texts[lang], brand: pageLook(env, site?.page) };
}

// confirmOnOpen reads NEWSLETTER_CONFIRM_ON_OPEN. "script" makes the ask page
// post its own form on load: one click for a reader, and still nothing for a
// client that fetches the link without running script, as most mail scanners
// do. Any other value is named and ignored — confirming on the GET itself is
// not offered.
function confirmOnOpen(env: Env): boolean {
  const mode = (env.NEWSLETTER_CONFIRM_ON_OPEN ?? "").trim().toLowerCase();
  if (mode === "" || mode === "script") return mode === "script";
  console.warn(`newsletter: NEWSLETTER_CONFIRM_ON_OPEN not used, the page asks for the click: ${JSON.stringify(mode)} is not "script"`);
  return false;
}

const notConfigured = async (request: Request, env: Env): Promise<Response> => {
  const lang = pickLang(request);
  return message(lang, STRINGS[lang].confirmTitle, STRINGS[lang].not_configured, 503, pageLook(env, (await loadMailTemplates(env, request))?.page));
};

const done = (t: Strings) => ({ title: t.confirmTitle, text: t.confirmDone });

export const onRequestGet: PagesFunction<Env> = async ({ request, env }) => {
  if (!env.NEWSLETTER_DB) return notConfigured(request, env);
  await ensureSchema(env);
  const { url, token, row, lang, t, custom, brand } = await lookup(request, env);
  if (row?.status === "confirmed") return result(lang, done(t), custom?.confirmed, brand);
  // Unknown, purged, or unsubscribed since: an old confirmation link must not
  // quietly re-subscribe someone who has left.
  if (!row || row.status !== "pending") return message(lang, t.confirmTitle, t.invalid, 404, brand);
  const builtIn = { title: t.confirmTitle, text: t.confirmAsk, button: t.confirmButton };
  return action(lang, builtIn, `${url.pathname}?token=${token}`, custom?.confirm_ask, brand, confirmOnOpen(env));
};

export const onRequestPost: PagesFunction<Env> = async ({ request, env, waitUntil }) => {
  if (!env.NEWSLETTER_DB) return notConfigured(request, env);
  await ensureSchema(env);
  const { row, lang, t, custom, brand } = await lookup(request, env);
  if (row?.status === "confirmed") return result(lang, done(t), custom?.confirmed, brand);
  if (!row || !(await confirm(env, row.token))) return message(lang, t.confirmTitle, t.invalid, 404, brand);
  waitUntil(purgeExpired(env).then(() => undefined));
  waitUntil(sendWelcome(env, row.email, lang, unsubscribeBase(new URL(request.url).origin) + row.token, custom?.welcome));
  return result(lang, done(t), custom?.confirmed, brand);
};
