// The mails this template sends: the double opt-in confirmation and the
// optional welcome mail after a confirm (#472). A leading underscore keeps this
// file out of the Pages route table — it is imported, never served.
//
// The transport (Resend, MailChannels or your own SMTP server) is chosen in
// _transport.ts; the messages are built in _mail-render.ts. Both are called
// through waitUntil, so delivery never delays the visitor's response; failures
// are logged, never thrown.

import { doubleOptIn } from "./_lib";
import type { Env } from "./_lib";
import { confirmationMail, welcomeMail } from "./_mail-render";
import { loadMailTemplates } from "./_mail-templates-load";
import type { MailText } from "./_mail-templates";
import { markConfirmSent } from "./_store";
import { sendMail, transportOf } from "./_transport";

// sendConfirmation mails the confirmation link. With a request, the site's own
// texts (NEWSLETTER_MAIL_TEMPLATES) are read; without one, or without that
// setting, the mail is the built-in one.
export async function sendConfirmation(env: Env, to: string, lang: string, confirmURL: string, request?: Request): Promise<void> {
  if (!env.NEWSLETTER_MAIL_FROM || !transportOf(env)) return;
  const custom = request ? (await loadMailTemplates(env, request))?.texts[lang]?.confirm : undefined;
  const result = await sendMail(env, confirmationMail(to, lang, confirmURL, custom));
  if (!result.ok) {
    console.warn(`newsletter mail: ${result.detail}`);
    return;
  }
  // Only a mail that actually left starts the re-send throttle.
  await markConfirmSent(env, to);
}

// sendWelcome mails the site's welcome mail, if it wrote one for this
// language, under the same conditions as the confirmation: double opt-in on
// (a sender and a usable transport). The caller sends it only when its own
// confirm moved the row from pending to confirmed, which happens once.
export async function sendWelcome(env: Env, to: string, lang: string, unsubscribeURL: string, custom?: MailText): Promise<void> {
  if (!doubleOptIn(env)) return;
  const message = welcomeMail(to, lang, unsubscribeURL, custom);
  if (!message) return;
  const result = await sendMail(env, message);
  if (!result.ok) console.warn(`newsletter welcome mail: ${result.detail}`);
}
