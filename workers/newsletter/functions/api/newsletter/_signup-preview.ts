// The sign-up path as a reader gets it (#494), for one language: the two mails
// and the five pages, made by the very functions the endpoints answer with,
// from the site's own texts file and this deployment's settings, plus every
// line the worker would log about them. A leading underscore keeps this file
// out of the Pages route table — preview.ts serves it to the newsletter-ui
// panel.
//
// Nothing here reads or writes the database: the links carry PREVIEW_TOKEN,
// which no subscriber has, so following one from a preview or a test mail ends
// on the "not valid any more" page and changes nothing. The page behind the
// mail's link is made without the one-click script, so a preview never posts;
// `confirmOnOpen` says whether a reader's browser would.

import { doubleOptIn, unsubscribeBase } from "./_lib";
import type { Env } from "./_lib";
import { STRINGS } from "./_i18n";
import { confirmationMail, welcomeMail } from "./_mail-render";
import { readMailTemplates } from "./_mail-templates-load";
import { pageLook } from "./_page-brand";
import { signupChecks } from "./_signup-checks";
import type { SignupChecks } from "./_signup-checks";
import { confirmAskPage, confirmOnOpen, confirmedPage, invalidLinkPage, unsubscribeAskPage, unsubscribedPage } from "./_signup-pages";
import type { MailMessage } from "./_transport";

// PREVIEW_TOKEN is the token in every preview link: not the shape of a real
// one (isToken refuses it), so it is never even looked up. The same value as
// newsletter-ui's campaign previews.
export const PREVIEW_TOKEN = "preview-not-a-subscriber-token";

export type StepId = "confirmMail" | "confirmAsk" | "confirmed" | "welcomeMail" | "unsubscribeAsk" | "unsubscribed" | "invalidLink";

export type MailStep =
  | { id: StepId; kind: "mail"; sent: true; subject: string; text: string; html: string | null; headers: Record<string, string> }
  | { id: StepId; kind: "mail"; sent: false };

export interface PageStep {
  id: StepId;
  kind: "page";
  status: number;
  csp: string; // the page's own Content-Security-Policy header (page() always sets one)
  html: string;
}

export interface SignupPreview {
  language: string;
  languages: string[];
  texts: { path: string | null; used: boolean; refused: string | null };
  contrast: string[]; // the logged lines about colour pairs below 4.5:1
  warnings: string[]; // every distinct line the worker would log on this path
  confirmOnOpen: boolean;
  doubleOptIn: boolean;
  imgSrc: string | null;
  checks: SignupChecks;
  steps: (MailStep | PageStep)[];
}

const mailStep = (id: StepId, m: MailMessage | null): MailStep =>
  m ? { id, kind: "mail", sent: true, subject: m.subject, text: m.text, html: m.html ?? null, headers: m.headers ?? {} } : { id, kind: "mail", sent: false };

async function pageStep(id: StepId, res: Response): Promise<PageStep> {
  return { id, kind: "page", status: res.status, csp: res.headers.get("content-security-policy") as string, html: await res.text() };
}

// signupPreview builds the path for `lang` (a language this template speaks)
// as the endpoints at request's origin would answer it.
export async function signupPreview(env: Env, request: Request, lang: string): Promise<SignupPreview> {
  const warnings = new Set<string>();
  const warn = (line: string) => void warnings.add(line);
  const read = await readMailTemplates(env, request);
  for (const line of read.contrast) warn(line);
  if (read.refused) warn(read.refused);
  const custom = read.site?.texts[lang];
  const look = pageLook(env, read.site?.page, warn);
  const origin = new URL(request.url).origin;
  const confirmPath = `/api/newsletter/confirm?token=${PREVIEW_TOKEN}`;
  const unsubscribeURL = unsubscribeBase(origin) + PREVIEW_TOKEN;
  const oneClick = confirmOnOpen(env, warn);
  const steps = [
    mailStep("confirmMail", confirmationMail("", lang, origin + confirmPath, custom?.confirm, warn)),
    await pageStep("confirmAsk", confirmAskPage(lang, confirmPath, custom, look, false)),
    await pageStep("confirmed", confirmedPage(lang, custom, look)),
    mailStep("welcomeMail", welcomeMail("", lang, unsubscribeURL, custom?.welcome)),
    await pageStep("unsubscribeAsk", unsubscribeAskPage(lang, unsubscribeURL.slice(origin.length), custom, look)),
    await pageStep("unsubscribed", unsubscribedPage(lang, custom, look)),
    await pageStep("invalidLink", invalidLinkPage(lang, "confirm", look)),
  ];
  return {
    language: lang,
    languages: Object.keys(STRINGS),
    texts: { path: env.NEWSLETTER_MAIL_TEMPLATES || null, used: read.site !== null, refused: read.refused },
    contrast: read.contrast,
    warnings: [...warnings],
    confirmOnOpen: oneClick,
    doubleOptIn: doubleOptIn(env),
    imgSrc: look.imgSrc ?? null,
    checks: signupChecks(read.site?.texts),
    steps,
  };
}
