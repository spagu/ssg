// The five pages of the sign-up path a reader can land on, put together in one
// place: the confirm endpoint and the unsubscribe endpoint answer with them,
// and the preview of that path (#494) shows the same ones, so what the panel
// shows is what a reader gets. A leading underscore keeps this file out of the
// Pages route table — it is imported, never served.
//
// Each page takes the site's own texts for its language (#472, #475) and the
// look of the pages; without them it is the built-in page.

import type { Env } from "./_lib";
import { STRINGS } from "./_i18n";
import { logWarning } from "./_mail-templates";
import type { LangTemplates, Warn } from "./_mail-templates";
import { action, message, result } from "./_pages";
import type { PageLook } from "./_page-brand";

const stringsOf = (lang: string) => STRINGS[lang] || STRINGS.en;

// confirmOnOpen reads NEWSLETTER_CONFIRM_ON_OPEN. "script" makes the ask page
// post its own form on load: one click for a reader, and still nothing for a
// client that fetches the link without running script, as most mail scanners
// do. Any other value is named (to `warn`) and ignored — confirming on the GET
// itself is not offered.
export function confirmOnOpen(env: Env, warn: Warn = logWarning): boolean {
  const mode = (env.NEWSLETTER_CONFIRM_ON_OPEN ?? "").trim().toLowerCase();
  if (mode === "" || mode === "script") return mode === "script";
  warn(`newsletter: NEWSLETTER_CONFIRM_ON_OPEN not used, the page asks for the click: ${JSON.stringify(mode)} is not "script"`);
  return false;
}

// confirmAskPage is the page behind the confirmation mail's link: it asks for
// the click that confirms (posted to postURL). submitOnLoad adds the one
// script that presses the button (NEWSLETTER_CONFIRM_ON_OPEN).
export function confirmAskPage(lang: string, postURL: string, custom: LangTemplates | undefined, look: PageLook, submitOnLoad: boolean): Response {
  const t = stringsOf(lang);
  return action(lang, { title: t.confirmTitle, text: t.confirmAsk, button: t.confirmButton }, postURL, custom?.confirm_ask, look, submitOnLoad);
}

// confirmedPage is the page after the confirm.
export function confirmedPage(lang: string, custom: LangTemplates | undefined, look: PageLook): Response {
  const t = stringsOf(lang);
  return result(lang, { title: t.confirmTitle, text: t.confirmDone }, custom?.confirmed, look);
}

// unsubscribeAskPage is the page behind an unsubscribe link: it asks for the
// click that unsubscribes (posted to postURL).
export function unsubscribeAskPage(lang: string, postURL: string, custom: LangTemplates | undefined, look: PageLook): Response {
  const t = stringsOf(lang);
  return action(lang, { title: t.unsubTitle, text: t.unsubAsk, button: t.unsubButton }, postURL, custom?.unsubscribe_ask, look);
}

// unsubscribedPage is the page after the unsubscribe.
export function unsubscribedPage(lang: string, custom: LangTemplates | undefined, look: PageLook): Response {
  const t = stringsOf(lang);
  return result(lang, { title: t.unsubTitle, text: t.unsubDone }, custom?.unsubscribed, look);
}

// invalidLinkPage answers a link that is not valid any more (unknown, purged,
// used up), headed as the endpoint it was meant for.
export function invalidLinkPage(lang: string, endpoint: "confirm" | "unsubscribe", look: PageLook): Response {
  const t = stringsOf(lang);
  return message(lang, endpoint === "confirm" ? t.confirmTitle : t.unsubTitle, t.invalid, 404, look);
}
