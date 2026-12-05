// Two checks over the site's own texts (#494) that no single page shows: a
// language whose confirmation mail is the site's own while the page behind its
// link is still the built-in one, and a language whose mail button and page
// button say different things. Neither is an error — the worker uses the file
// as it is — so the panel lists them next to the preview of the sign-up path.
// A leading underscore keeps this file out of the Pages route table.

import { STRINGS } from "./_i18n";
import type { MailTemplates } from "./_mail-templates";

export interface ButtonMismatch {
  language: string;
  mail: string; // the text of the mail's link to {{confirm_url}}
  page: string; // the label of the button on the page behind it
}

export interface SignupChecks {
  confirmWithoutAsk: string[]; // languages with `confirm` but no `confirm_ask`
  buttonMismatch: ButtonMismatch[];
}

const ENTITIES: Record<string, string> = { "&amp;": "&", "&lt;": "<", "&gt;": ">", "&quot;": '"', "&#39;": "'", "&nbsp;": " " };

// visible is an HTML fragment's text as a reader sees it: no tags, the common
// entities decoded, white space collapsed.
const visible = (html: string): string =>
  html
    .replace(/<[^>]*>/g, "")
    .replace(/&(?:amp|lt|gt|quot|#39|nbsp);/g, (e) => ENTITIES[e])
    .replace(/\s+/g, " ")
    .trim();

// The first link whose address carries {{confirm_url}}: the mail's button.
const CONFIRM_LINK = /<a\b[^>]*\bhref\s*=\s*["'][^"']*\{\{confirm_url\}\}[^"']*["'][^>]*>([\s\S]*?)<\/a>/i;

// mailButton is the text of the confirmation mail's link, or null when the
// mail has no HTML part or no such link.
export function mailButton(html: string | undefined): string | null {
  const m = html === undefined ? null : CONFIRM_LINK.exec(html);
  return m ? visible(m[1]) : null;
}

// signupChecks runs both checks over every language of the file, in the
// order this template lists its languages.
export function signupChecks(texts: MailTemplates | undefined): SignupChecks {
  const out: SignupChecks = { confirmWithoutAsk: [], buttonMismatch: [] };
  for (const language of Object.keys(STRINGS)) {
    const own = texts?.[language];
    if (!own?.confirm) continue;
    if (!own.confirm_ask) out.confirmWithoutAsk.push(language);
    const mail = mailButton(own.confirm.html);
    const page = (own.confirm_ask?.button ?? STRINGS[language].confirmButton).replace(/\s+/g, " ").trim();
    if (mail !== null && mail !== page) out.buttonMismatch.push({ language, mail, page });
  }
  return out;
}
