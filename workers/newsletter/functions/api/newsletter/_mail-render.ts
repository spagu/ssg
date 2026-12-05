// Builds the two mails this template sends — the double opt-in confirmation
// and the optional welcome mail (#472) — from the built-in strings and the
// site's own texts. A leading underscore keeps this file out of the Pages route
// table — it is imported, never served.
//
// The HTML part goes out in the same frame as newsletter-ui's campaigns
// (_layout.ts). The site's HTML is its owner's own file and is not sanitized;
// only the values filled into {{confirm_url}} / {{unsubscribe_url}} are
// escaped. No link in these mails is tracked or rewritten.

import { STRINGS } from "./_i18n";
import type { Strings } from "./_i18n";
import { escapeHtml } from "./_escape";
import { layout } from "./_layout";
import { logWarning } from "./_mail-templates";
import type { MailText, Warn } from "./_mail-templates";
import type { MailMessage } from "./_transport";

// fill puts a link into a custom text: as written in the text part, escaped
// for an attribute or text in the HTML part.
const fill = (s: string, name: string, value: string, html: boolean): string =>
  s.replaceAll(`{{${name}}}`, html ? escapeHtml(value) : value);

// The preheader: the line mail apps show next to the subject, hidden in the
// message itself.
const preheader = (p: string | undefined): string =>
  p ? `<span style="display:none;max-height:0;overflow:hidden;mso-hide:all;">${escapeHtml(p)}</span>\n` : "";

const stringsOf = (lang: string): Strings => STRINGS[lang] || STRINGS.en;
const hostOf = (url: string): string => new URL(url).host;

// withLink keeps a custom part only when it carries the link; otherwise it
// says so (to `warn`) and the part is dropped.
function withLink(part: "text" | "html", value: string | undefined, name: string, warn: Warn): string | undefined {
  if (value === undefined || value.includes(`{{${name}}}`)) return value;
  warn(`newsletter: the custom ${part} has no {{${name}}}, the built-in one is used`);
  return undefined;
}

// confirmationMail: the built-in mail unless the site gives its own parts. A
// text or HTML part without {{confirm_url}} is never sent: the built-in text
// takes its place, and there is no HTML part. `warn` takes the line that says
// so: the log, or the panel's preview of the sign-up path (#494).
export function confirmationMail(to: string, lang: string, confirmURL: string, custom?: MailText, warn: Warn = logWarning): MailMessage {
  const t = stringsOf(lang);
  const subject = custom?.subject ?? t.mailSubject;
  const text = withLink("text", custom?.text, "confirm_url", warn);
  const html = withLink("html", custom?.html, "confirm_url", warn);
  const message: MailMessage = {
    to,
    subject,
    text: text === undefined ? t.mailBody.replace("{url}", confirmURL) : fill(text, "confirm_url", confirmURL, false),
  };
  if (html !== undefined) {
    const footer = `<p style="margin:0;">${escapeHtml(t.mailFooter.replace("{site}", hostOf(confirmURL)))}</p>`;
    const content = preheader(custom?.preheader) + fill(html, "confirm_url", confirmURL, true);
    message.html = layout({ lang, title: subject, content, footer });
  }
  return message;
}

// welcomeMail: sent only when the site wrote one — a subject and a text or
// HTML body; otherwise null. Like a campaign, both parts end with why the
// reader gets it and the unsubscribe link, and the mail carries the RFC 8058
// one-click headers unsubscribe.ts answers.
export function welcomeMail(to: string, lang: string, unsubscribeURL: string, custom?: MailText): MailMessage | null {
  if (!custom?.subject || (custom.text === undefined && custom.html === undefined)) return null;
  const t = stringsOf(lang);
  const reason = t.welcomeReason.replace("{site}", hostOf(unsubscribeURL));
  const body = custom.text === undefined ? (custom.preheader ?? custom.subject) : fill(custom.text, "unsubscribe_url", unsubscribeURL, false);
  const message: MailMessage = {
    to,
    subject: custom.subject,
    text: `${body}\n\n-- \n${reason}\n${t.unsubTitle}: ${unsubscribeURL}\n`,
    headers: { "List-Unsubscribe": `<${unsubscribeURL}>`, "List-Unsubscribe-Post": "List-Unsubscribe=One-Click" },
  };
  if (custom.html !== undefined) {
    const footer = `<p style="margin:0;">${escapeHtml(reason)}<br>\n<a href="${escapeHtml(unsubscribeURL)}">${escapeHtml(t.unsubTitle)}</a></p>`;
    const content = preheader(custom.preheader) + fill(custom.html, "unsubscribe_url", unsubscribeURL, true);
    message.html = layout({ lang, title: custom.subject, content, footer });
  }
  return message;
}
