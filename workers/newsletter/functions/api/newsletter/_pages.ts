// The small HTML pages the worker renders itself: confirm, unsubscribe, and the
// error page a script-less form post can land on. A leading underscore keeps
// this file out of the Pages route table — it is imported, never served.

import { STRINGS } from "./_i18n";
import { escapeHtml } from "./_escape";
import type { AskText, PageText } from "./_mail-templates";
import { brandCSS } from "./_page-brand";
import type { PageLook } from "./_page-brand";

// Colours (Google palette) meet WCAG 2.2 AA, 4.5:1 for text, in both schemes:
// #202124 on #ffffff and #e8eaed on #202124 for text; buttons are #ffffff on
// #174ea6 (light) and #202124 on #8ab4f8 (dark), both above 7:1.
const STYLE = `
:root{color-scheme:light dark;--fg:#202124;--bg:#fff;--btn:#174ea6;--btn-fg:#fff}
@media (prefers-color-scheme:dark){:root{--fg:#e8eaed;--bg:#202124;--btn:#8ab4f8;--btn-fg:#202124}}
body{margin:0;background:var(--bg);color:var(--fg);font:1.0625rem/1.6 system-ui,-apple-system,"Segoe UI","Noto Sans","Noto Sans Devanagari",sans-serif}
main{max-width:34rem;margin:12vh auto;padding:0 1rem}
h1{font-size:1.5rem;line-height:1.3}
a{color:inherit}
button{font:inherit;padding:.6rem 1.2rem;border:0;border-radius:.375rem;background:var(--btn);color:var(--btn-fg);cursor:pointer}
button:focus-visible,a:focus-visible{outline:3px solid currentColor;outline-offset:3px}`;

// The one script a page of this template can carry (action, submitOnLoad): it
// posts the page's own form. Going back to the page does not post again, so
// the Back button still leaves it. The CSP allows this exact text by its
// SHA-256 and nothing else; a test recomputes the hash.
const FORM_ID = "nl-act";
export const SUBMIT = `if((performance.getEntriesByType("navigation")[0]||{}).type!=="back_forward")document.getElementById("${FORM_ID}").submit()`;
export const SUBMIT_HASH = "sha256-SRBMdiy40WSGdT7EDdYHUw68rzqGPyfwnmdTxXWliAg=";

// page renders a complete, standalone document; bodyHTML is trusted (the
// worker's own markup, or a fragment from the site owner's own file, #472) and
// is inserted as it is. Text from anywhere else goes through message(). The
// site's brand (#475) adds its colours and font after the built-in CSS and its
// header above the heading; without one the page is the built-in one, byte for
// byte. The links on these pages carry a subscriber token in their URL, so the
// response forbids sending it on as a Referer, forbids caching, keeps the page
// out of search results, and allows no script — except, when the caller asks,
// the one SUBMIT script by its hash. Images load only from the sources the
// site set (look.imgSrc); the Referer rule above holds for them too.
export function page(lang: string, title: string, bodyHTML: string, status = 200, look?: PageLook, withSubmit = false): Response {
  const t = STRINGS[lang] || STRINGS.en;
  const brand = look?.brand;
  const csp =
    "default-src 'none'; style-src 'unsafe-inline'; " +
    (look?.imgSrc ? `img-src ${look.imgSrc}; ` : "") +
    (withSubmit ? `script-src '${SUBMIT_HASH}'; ` : "") +
    "form-action 'self'; base-uri 'none'; frame-ancestors 'none'";
  const doc = `<!doctype html>
<html lang="${escapeHtml(lang)}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="robots" content="noindex, nofollow">
<meta name="referrer" content="no-referrer">
<meta name="description" content="${escapeHtml(title)}">
<title>${escapeHtml(title)}</title>
<style>${STYLE}${brandCSS(brand)}</style>
</head>
<body>
<main>
${brand?.header === undefined ? "" : `${brand.header}\n`}<h1>${escapeHtml(title)}</h1>
${bodyHTML}
<p><a href="/">${escapeHtml(t.back)}</a></p>
</main>
</body>
</html>`;
  return new Response(doc, {
    status,
    headers: {
      "content-type": "text/html; charset=utf-8",
      "cache-control": "no-store",
      "referrer-policy": "no-referrer",
      "x-robots-tag": "noindex, nofollow",
      "content-security-policy": csp,
    },
  });
}

const para = (text: string): string => `<p>${escapeHtml(text)}</p>`;

// message is a page with one paragraph.
export function message(lang: string, title: string, text: string, status = 200, look?: PageLook): Response {
  return page(lang, title, para(text), status, look);
}

// result is the page after a change was made ("confirmed", "unsubscribed"):
// the site's own heading and HTML fragment when it wrote them (the page's CSP
// still applies to the fragment), the built-in ones otherwise.
export function result(lang: string, builtIn: { title: string; text: string }, custom?: PageText, look?: PageLook): Response {
  const title = custom?.title ?? builtIn.title;
  return page(lang, title, custom?.html ?? para(builtIn.text), 200, look);
}

// action is a page asking for one click before a change is made. The change
// happens on the POST, never on the GET: mail scanners and link previewers
// fetch every URL in a message, and a GET that acted would unsubscribe — or
// confirm — people who never clicked anything. The site's own heading,
// paragraph (text, or an HTML fragment in its place) and button label replace
// the built-in ones key by key, and its html_after follows the form (#475).
// With submitOnLoad the page posts its own form as soon as a browser runs it
// (SUBMIT): the reader's click on the mail's link is then the only one, while
// the GET still changes nothing and the button stays for a browser without
// script.
export function action(
  lang: string,
  builtIn: { title: string; text: string; button: string },
  postURL: string,
  custom?: AskText,
  look?: PageLook,
  submitOnLoad = false,
): Response {
  const ask = custom?.html ?? para(custom?.text ?? builtIn.text);
  const button = custom?.button ?? builtIn.button;
  const form = `<form method="post"${submitOnLoad ? ` id="${FORM_ID}"` : ""} action="${escapeHtml(postURL)}"><button type="submit">${escapeHtml(button)}</button></form>`;
  const after = custom?.html_after === undefined ? "" : `\n${custom.html_after}`;
  const script = submitOnLoad ? `\n<script>${SUBMIT}</script>` : "";
  return page(lang, custom?.title ?? builtIn.title, `${ask}\n${form}${after}${script}`, 200, look, submitOnLoad);
}
