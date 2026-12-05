// The shape of the site's own mail and page texts (NEWSLETTER_MAIL_TEMPLATES,
// #472) and its validation. A leading underscore keeps this file out of the
// Pages route table — it is imported, never served.
//
// The file is the site owner's, but it is read on every sign-up and confirm,
// so a mistake in it must never stop either: anything that does not fit is
// refused as a whole (the caller then uses the built-in texts) and the reason
// is named. Unknown keys and languages this template does not speak are
// dropped; an empty or blank value counts as absent.

import { STRINGS } from "./_i18n";

// MailText is one mail: every field optional, each falling back to the
// built-in one on its own.
export interface MailText {
  subject?: string;
  preheader?: string;
  text?: string;
  html?: string;
}

// PageText replaces the heading and the paragraph of a page that reports a
// result: "confirmed", and "unsubscribed" (#475).
export interface PageText {
  title?: string;
  html?: string;
}

// AskText replaces the texts of a page asking for one click (#475): its
// heading, its paragraph (text, or html in its place), its button, and an HTML
// fragment below the button.
export interface AskText {
  title?: string;
  text?: string;
  html?: string;
  button?: string;
  html_after?: string;
}

export interface LangTemplates {
  confirm?: MailText;
  confirm_ask?: AskText;
  confirmed?: PageText;
  welcome?: MailText;
  unsubscribe_ask?: AskText;
  unsubscribed?: PageText;
}

export type MailTemplates = Record<string, LangTemplates>;

// Per-field length caps, in characters. A subject, a preheader, a title and a
// button are one line each; a body is a mail, not a site.
const LIMITS: Record<string, number> = { subject: 200, preheader: 300, title: 200, button: 200, text: 20_000, html: 100_000, html_after: 100_000 };
const ONE_LINE = new Set(["subject", "preheader", "title", "button"]);

const SECTIONS: Record<keyof LangTemplates, string[]> = {
  confirm: ["subject", "preheader", "text", "html"],
  confirm_ask: ["title", "text", "html", "button", "html_after"],
  confirmed: ["title", "html"],
  welcome: ["subject", "preheader", "text", "html"],
  unsubscribe_ask: ["title", "text", "html", "button", "html_after"],
  unsubscribed: ["title", "html"],
};

const hasControl = (s: string): boolean => [...s].some((c) => c.charCodeAt(0) < 0x20 || c.charCodeAt(0) === 0x7f);

// Warn takes one line the worker would log about the site's settings. The
// default is the log; the panel's preview of the sign-up path (#494) collects
// the lines instead, word for word.
export type Warn = (line: string) => void;
export const logWarning: Warn = (line) => console.warn(line);

export const isObject = (v: unknown): v is Record<string, unknown> => typeof v === "object" && v !== null && !Array.isArray(v);

// field checks one value: a string, within its cap, and — for a one-line
// field — without control characters (a CR or LF in a subject would make the
// mailer refuse the message, and the confirmation would never leave).
function field(where: string, name: string, value: unknown): string | { problem: string } | undefined {
  if (typeof value !== "string") return { problem: `${where}.${name} is not a string` };
  if (value.trim() === "") return undefined;
  if (value.length > LIMITS[name]) return { problem: `${where}.${name} is longer than ${LIMITS[name]} characters` };
  if (ONE_LINE.has(name) && hasControl(value)) return { problem: `${where}.${name} contains a line break or control character` };
  return value;
}

// section keeps the known fields of one section, or names the first problem.
function section(where: string, names: string[], raw: unknown): Record<string, string> | string {
  if (!isObject(raw)) return `${where} is not an object`;
  const out: Record<string, string> = {};
  for (const name of names) {
    if (!Object.hasOwn(raw, name)) continue;
    const v = field(where, name, raw[name]);
    if (typeof v === "object") return v.problem;
    if (v !== undefined) out[name] = v;
  }
  return out;
}

// parseTemplates validates the per-language part of the parsed JSON file. It
// returns the templates, or a string saying what is wrong with it. The
// site-wide "page" section is not a language and is read by _page-brand.ts.
export function parseTemplates(raw: unknown): MailTemplates | string {
  if (!isObject(raw)) return "the file is not a JSON object";
  const out: MailTemplates = {};
  for (const [lang, perLang] of Object.entries(raw)) {
    if (!Object.hasOwn(STRINGS, lang)) continue;
    if (!isObject(perLang)) return `${lang} is not an object`;
    const t: LangTemplates = {};
    for (const [name, fields] of Object.entries(SECTIONS) as [keyof LangTemplates, string[]][]) {
      if (!Object.hasOwn(perLang, name)) continue;
      const s = section(`${lang}.${name}`, fields, perLang[name]);
      if (typeof s === "string") return s;
      t[name] = s;
    }
    out[lang] = t;
  }
  return out;
}
