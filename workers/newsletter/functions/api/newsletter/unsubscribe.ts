// Cloudflare Pages Function: unsubscribe.
//   GET  /api/newsletter/unsubscribe?token=…  a localised page with one button
//   POST /api/newsletter/unsubscribe?token=…  unsubscribes
//
// The POST is RFC 8058 one-click compatible. Put the link in every mail as
//   List-Unsubscribe: <https://example.com/api/newsletter/unsubscribe?token=…>
//   List-Unsubscribe-Post: List-Unsubscribe=One-Click
// and the mailbox provider POSTs `List-Unsubscribe=One-Click` to that URL when
// the reader clicks its own Unsubscribe button. That POST gets a bare 200 — no
// page, nobody is looking at it. The button on the GET page posts the same URL
// and gets a localised confirmation page back.
//
// The GET never unsubscribes by itself: mail scanners fetch every link in a
// message, and a GET that acted would unsubscribe readers who clicked nothing.

import { isToken } from "./_lib";
import type { Env } from "./_lib";
import { ensureSchema } from "./_schema";
import { findBy, unsubscribe, purgeExpired } from "./_store";
import { STRINGS, pickLang } from "./_i18n";
import type { Strings } from "./_i18n";
import { action, message, result } from "./_pages";
import { loadMailTemplates } from "./_mail-templates-load";
import { pageLook } from "./_page-brand";

const plain = (body: string, status: number): Response =>
  new Response(body, { status, headers: { "content-type": "text/plain; charset=utf-8", "cache-control": "no-store" } });

const notConfigured = async (request: Request, env: Env): Promise<Response> => {
  const lang = pickLang(request);
  return message(lang, STRINGS[lang].unsubTitle, STRINGS[lang].not_configured, 503, pageLook(env, (await loadMailTemplates(env, request))?.page));
};

const done = (t: Strings) => ({ title: t.unsubTitle, text: t.unsubDone });

export const onRequestGet: PagesFunction<Env> = async ({ request, env }) => {
  if (!env.NEWSLETTER_DB) return notConfigured(request, env);
  await ensureSchema(env);
  const url = new URL(request.url);
  const token = url.searchParams.get("token");
  const row = isToken(token) ? await findBy(env, "token", token) : null;
  const lang = pickLang(request, row?.language);
  const t = STRINGS[lang];
  const site = await loadMailTemplates(env, request);
  const look = pageLook(env, site?.page);
  const custom = site?.texts[lang];
  if (!row) return message(lang, t.unsubTitle, t.invalid, 404, look);
  if (row.status === "unsubscribed") return result(lang, done(t), custom?.unsubscribed, look);
  const builtIn = { title: t.unsubTitle, text: t.unsubAsk, button: t.unsubButton };
  return action(lang, builtIn, `${url.pathname}?token=${token}`, custom?.unsubscribe_ask, look);
};

export const onRequestPost: PagesFunction<Env> = async ({ request, env, waitUntil }) => {
  // RFC 8058: the body is List-Unsubscribe=One-Click, urlencoded or multipart.
  let oneClick = false;
  try {
    const form = await request.formData();
    oneClick = form.get("List-Unsubscribe") === "One-Click";
  } catch {
    /* no body (the page's button) or an unparseable one: not one-click */
  }
  if (!env.NEWSLETTER_DB) return oneClick ? plain("not configured", 503) : notConfigured(request, env);
  await ensureSchema(env);

  const token = new URL(request.url).searchParams.get("token");
  const row = isToken(token) ? await findBy(env, "token", token) : null;
  if (row) {
    await unsubscribe(env, row.token);
    waitUntil(purgeExpired(env).then(() => undefined));
  }

  // One-click has no page: the site's file is not read for it.
  if (oneClick) return row ? plain("unsubscribed", 200) : plain("unknown token", 404);
  const lang = pickLang(request, row?.language);
  const t = STRINGS[lang];
  const site = await loadMailTemplates(env, request);
  const look = pageLook(env, site?.page);
  return row ? result(lang, done(t), site?.texts[lang]?.unsubscribed, look) : message(lang, t.unsubTitle, t.invalid, 404, look);
};
