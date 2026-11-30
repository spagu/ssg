// The confirmation and welcome mails with the site's own texts (#472):
// _mail-render.ts, and _mail.ts sending them. Run from the repository root:
//   node --import ./workers/newsletter/test/resolve.mjs --test 'workers/newsletter/test/*.test.ts'
import { test } from "node:test";
import assert from "node:assert/strict";
import { confirmationMail, welcomeMail } from "../functions/api/newsletter/_mail-render.ts";
import { sendConfirmation, sendWelcome } from "../functions/api/newsletter/_mail.ts";
import { STRINGS, pickLang } from "../functions/api/newsletter/_i18n.ts";
import { fakeDB, fakeFetch, quietly } from "./fakes.ts";
import { FILE, PATH, TEMPLATES, assets } from "./templates-fixtures.ts";

const CONFIRM = "https://example.com/api/newsletter/confirm?token=a&b";
const UNSUB = "https://example.com/api/newsletter/unsubscribe?token=a&b";
const PRE = (s: string) => `<span style="display:none;max-height:0;overflow:hidden;mso-hide:all;">${s}</span>\n`;

test("without the site's texts the confirmation is the built-in mail, exactly", () => {
  for (const custom of [undefined, {}]) {
    assert.deepEqual(confirmationMail("r@example.com", "de", CONFIRM, custom), {
      to: "r@example.com",
      subject: STRINGS.de.mailSubject,
      text: STRINGS.de.mailBody.replace("{url}", CONFIRM),
    });
  }
  assert.equal(confirmationMail("r@example.com", "xx", CONFIRM).subject, STRINGS.en.mailSubject);
});

test("the site's confirmation: subject, text and an HTML part in the campaign frame", () => {
  const m = confirmationMail("r@example.com", "pl", CONFIRM, TEMPLATES.pl.confirm);
  assert.equal(m.subject, "Potwierdź zapis na Example");
  assert.equal(m.text, `Cześć! Kliknij: ${CONFIRM}`); // raw in the text part
  const html = m.html as string;
  assert.match(html, /^<!doctype html>\n<html lang="pl" dir="ltr">/);
  assert.match(html, /<title>Potwierdź zapis na Example<\/title>/);
  assert.ok(html.includes(`${PRE("Jedno kliknięcie i gotowe")}<p>Cześć!</p><p><a href="https://example.com/api/newsletter/confirm?token=a&amp;b">Potwierdzam</a></p>`));
  assert.ok(html.includes(`<p style="margin:0;">${STRINGS.pl.mailFooter.replace("{site}", "example.com")}</p>`));
  assert.equal(m.headers, undefined);
});

test("one part of the site's own, the rest built in", () => {
  const htmlOnly = confirmationMail("r@example.com", "en", CONFIRM, { html: "<p>{{confirm_url}}</p>" });
  assert.equal(htmlOnly.subject, STRINGS.en.mailSubject);
  assert.equal(htmlOnly.text, STRINGS.en.mailBody.replace("{url}", CONFIRM));
  assert.match(htmlOnly.html as string, /<p>https:\/\/example\.com\/api\/newsletter\/confirm\?token=a&amp;b<\/p>/);
  assert.doesNotMatch(htmlOnly.html as string, /display:none/); // no preheader given
  const textOnly = confirmationMail("r@example.com", "en", CONFIRM, { text: "Go: {{confirm_url}} {url}", preheader: "p" });
  assert.deepEqual(textOnly, { to: "r@example.com", subject: STRINGS.en.mailSubject, text: `Go: ${CONFIRM} {url}` });
});

test("a part without {{confirm_url}} never leaves: built-in text, no HTML part", async () => {
  const { result, warnings } = await quietly(async () => confirmationMail("r@example.com", "fr", CONFIRM, { subject: "S", text: "no link", html: "<p>{url}</p>" }));
  assert.deepEqual(result, { to: "r@example.com", subject: "S", text: STRINGS.fr.mailBody.replace("{url}", CONFIRM) });
  assert.deepEqual(warnings, [
    "newsletter: the custom text has no {{confirm_url}}, the built-in one is used",
    "newsletter: the custom html has no {{confirm_url}}, the built-in one is used",
  ]);
});

test("no welcome mail unless the site wrote a subject and a body", () => {
  for (const custom of [undefined, {}, { subject: "S" }, { text: "t", html: "h" }]) assert.equal(welcomeMail("r@example.com", "en", UNSUB, custom), null);
});

test("the welcome mail: both parts end with the reason and the unsubscribe link, plus one-click headers", () => {
  const m = welcomeMail("r@example.com", "pl", UNSUB, TEMPLATES.pl.welcome);
  assert.ok(m);
  const reason = STRINGS.pl.welcomeReason.replace("{site}", "example.com");
  assert.equal(m.subject, "Witaj w Example");
  assert.equal(m.text, `Dzień dobry! Wypisz się: ${UNSUB}\n\n-- \n${reason}\nWypisz się: ${UNSUB}\n`);
  assert.deepEqual(m.headers, { "List-Unsubscribe": `<${UNSUB}>`, "List-Unsubscribe-Post": "List-Unsubscribe=One-Click" });
  const html = m.html as string;
  assert.ok(html.includes(`${PRE("Na dobry początek")}<p>Dzień dobry!</p>`));
  assert.ok(html.includes(`${reason}<br>\n<a href="https://example.com/api/newsletter/unsubscribe?token=a&amp;b">Wypisz się</a>`));
});

test("a welcome mail with only HTML gets a short text part; {{unsubscribe_url}} is escaped in HTML", () => {
  const m = welcomeMail("r@example.com", "en", UNSUB, { subject: "Hi", html: '<a href="{{unsubscribe_url}}">x</a>' });
  assert.ok(m);
  assert.match(m.text, /^Hi\n\n-- \n/);
  assert.ok((m.html as string).includes('<a href="https://example.com/api/newsletter/unsubscribe?token=a&amp;b">x</a>'));
  const withPre = welcomeMail("r@example.com", "en", UNSUB, { subject: "Hi", preheader: "Short", html: "<p>x</p>" });
  assert.match(withPre?.text ?? "", /^Short\n\n-- \n/);
  const textOnly = welcomeMail("r@example.com", "hi", UNSUB, { subject: "Hi", text: "Hello" });
  assert.equal(textOnly?.html, undefined);
  assert.match(textOnly?.text ?? "", /^Hello\n\n-- \n.*\nसदस्यता छोड़ें: /);
});

test("pickLang: no supported candidate and no header is English", () => {
  assert.equal(pickLang(new Request("https://example.com/"), "xx"), "en");
});

// The sending side, through a Resend stand-in.
const mailEnv = (over: Record<string, unknown> = {}) =>
  ({ NEWSLETTER_DB: fakeDB(), NEWSLETTER_MAIL_FROM: "news@example.com", NEWSLETTER_RESEND_API_KEY: "k", ...over }) as never;
const REQUEST = new Request("https://example.com/api/newsletter", { method: "POST" });

test("sendConfirmation reads the site's texts when given the request", async () => {
  const f = fakeFetch(() => new Response("{}"));
  try {
    await sendConfirmation(mailEnv({ ASSETS: assets({ [PATH]: FILE }), NEWSLETTER_MAIL_TEMPLATES: PATH }), "r@example.com", "pl", CONFIRM, REQUEST);
    const body = f.calls[0].body as { subject: string; html: string };
    assert.equal(body.subject, "Potwierdź zapis na Example");
    assert.match(body.html, /Potwierdzam/);
    // A language the file does not have: that language's built-in mail.
    await sendConfirmation(mailEnv({ ASSETS: assets({ [PATH]: FILE }), NEWSLETTER_MAIL_TEMPLATES: PATH }), "r@example.com", "de", CONFIRM, REQUEST);
    assert.deepEqual(f.calls[1].body, { from: "news@example.com", to: "r@example.com", subject: STRINGS.de.mailSubject, text: STRINGS.de.mailBody.replace("{url}", CONFIRM) });
  } finally {
    f.restore();
  }
});

test("sendWelcome: sent with double opt-in on, a failure only logged, nothing without a mail or a transport", async () => {
  const f = fakeFetch(() => new Response("{}"));
  try {
    await sendWelcome(mailEnv(), "r@example.com", "pl", UNSUB, TEMPLATES.pl.welcome);
    assert.equal((f.calls[0].body as { subject: string }).subject, "Witaj w Example");
    await sendWelcome(mailEnv(), "r@example.com", "pl", UNSUB, undefined);
    await sendWelcome(mailEnv({ NEWSLETTER_RESEND_API_KEY: undefined }), "r@example.com", "pl", UNSUB, TEMPLATES.pl.welcome);
    await sendWelcome(mailEnv({ NEWSLETTER_MAIL_FROM: undefined }), "r@example.com", "pl", UNSUB, TEMPLATES.pl.welcome);
    assert.equal(f.calls.length, 1);
  } finally {
    f.restore();
  }
  const g = fakeFetch(() => new Response("", { status: 500 }));
  try {
    const { warnings } = await quietly(() => sendWelcome(mailEnv(), "r@example.com", "pl", UNSUB, TEMPLATES.pl.welcome));
    assert.deepEqual(warnings, ["newsletter welcome mail: resend returned 500"]);
  } finally {
    g.restore();
  }
});
