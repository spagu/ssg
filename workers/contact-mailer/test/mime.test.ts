// The raw RFC 5322 message the mailer hands to the send_email binding (#501).
// Run from the repository root:
//   node --import ./workers/contact-mailer/test/resolve.mjs --test 'workers/contact-mailer/test/*.test.ts'
import { test } from "node:test";
import assert from "node:assert/strict";
import { buildMessage, cleanHeader, encodeWord, formatAddress } from "../src/mime.ts";
import { domainOf, isAddress } from "../src/address.ts";

const DATE = new Date(Date.UTC(2026, 11, 6, 9, 5, 7));
const BASE = {
  from: "contact@example.com",
  to: "owner@example.com",
  subject: "Contact form: Ann",
  text: "Hello\nsecond line",
  date: DATE,
  id: "0f1e2d3c-4b5a-6978-8796-a5b4c3d2e1f0",
};

// split parses a raw message into its header lines (unfolded) and body.
function split(raw: string): { headers: Record<string, string>; body: string } {
  const at = raw.indexOf("\r\n\r\n");
  assert.ok(at > 0, "a blank line separates the headers from the body");
  const headers: Record<string, string> = {};
  for (const line of raw.slice(0, at).replace(/\r\n /g, " ").split("\r\n")) {
    const colon = line.indexOf(":");
    headers[line.slice(0, colon)] = line.slice(colon + 2);
  }
  return { headers, body: raw.slice(at + 4) };
}

const decodeWords = (v: string) =>
  v.replace(/=\?UTF-8\?B\?([A-Za-z0-9+/=]+)\?=\s?/g, (_, b64) => Buffer.from(b64, "base64").toString("utf8"));

test("isAddress accepts plain addresses and refuses everything else", () => {
  for (const ok of ["ann@example.com", "a.b+tag@mail.example.com", "x_y-z@example.co.uk", "o'neil@example.com"]) {
    assert.equal(isAddress(ok), true, ok);
  }
  const long = "a".repeat(65) + "@example.com";
  const longer = "a@" + "b".repeat(250) + ".com";
  for (const bad of ["", "ann", "ann@", "@example.com", "ann@example", "a b@example.com", "ann@example.com\r\nBcc: x@example.com",
    "Ann <ann@example.com>", ".ann@example.com", "an..n@example.com", "ann@-example.com", "ann@exa_mple.com", "żółw@example.com", long, longer]) {
    assert.equal(isAddress(bad), false, JSON.stringify(bad));
  }
  assert.equal(isAddress(42 as unknown as string), false);
});

test("domainOf is the part after the last @", () => {
  assert.equal(domainOf("contact@example.com"), "example.com");
});

test("cleanHeader removes CR, LF and other control characters", () => {
  assert.equal(cleanHeader("a\r\nBcc: x@example.com"), "a Bcc: x@example.com");
  assert.equal(cleanHeader("\ttab\u0000nul\u007fdel\u0085nel  "), "tab nul del nel");
  assert.equal(cleanHeader("plain"), "plain");
});

test("encodeWord leaves printable ASCII alone and encodes the rest as UTF-8 words of at most 75 characters", () => {
  assert.equal(encodeWord("Hello there"), "Hello there");
  assert.equal(encodeWord("Zażółć"), "=?UTF-8?B?" + Buffer.from("Zażółć").toString("base64") + "?=");
  const long = "Zażółć gęślą jaźń — ".repeat(6);
  const enc = encodeWord(long);
  const words = enc.split("\r\n ");
  assert.ok(words.length > 1, "a long value is folded into several words");
  for (const w of words) {
    assert.ok(w.length <= 75, `${w.length} > 75`);
    assert.match(w, /^=\?UTF-8\?B\?[A-Za-z0-9+/=]+\?=$/);
  }
  assert.equal(decodeWords(enc.replace(/\r\n /g, "")), long);
  // A four-byte character is never cut in half.
  const emoji = "🙂".repeat(30);
  assert.equal(decodeWords(encodeWord(emoji).replace(/\r\n /g, "")), emoji);
});

test("formatAddress quotes ASCII names, encodes the others, and omits an empty one", () => {
  assert.equal(formatAddress("ann@example.com", ""), "ann@example.com");
  assert.equal(formatAddress("ann@example.com", "Ann Smith"), '"Ann Smith" <ann@example.com>');
  assert.equal(formatAddress("ann@example.com", 'A "q" \\ b'), '"A \\"q\\" \\\\ b" <ann@example.com>');
  assert.equal(formatAddress("ann@example.com", "Łucja"), `=?UTF-8?B?${Buffer.from("Łucja").toString("base64")}?= <ann@example.com>`);
  assert.equal(formatAddress("ann@example.com", "Ann\r\nBcc: x@example.com"), '"Ann Bcc: x@example.com" <ann@example.com>');
});

test("buildMessage writes every header in CRLF lines and a base64 body", () => {
  const raw = buildMessage({ ...BASE, replyTo: { email: "ann@example.com", name: "Ann" } });
  assert.ok(!/[^\r]\n/.test(raw), "every line ends in CRLF");
  assert.ok(raw.endsWith("\r\n"));
  const { headers, body } = split(raw);
  assert.deepEqual(Object.keys(headers), [
    "From", "To", "Reply-To", "Subject", "Date", "Message-ID", "MIME-Version", "Content-Type", "Content-Transfer-Encoding",
  ]);
  assert.equal(headers.From, "contact@example.com");
  assert.equal(headers.To, "owner@example.com");
  assert.equal(headers["Reply-To"], '"Ann" <ann@example.com>');
  assert.equal(headers.Subject, "Contact form: Ann");
  assert.equal(headers.Date, "Sun, 06 Dec 2026 09:05:07 +0000");
  assert.equal(headers["Message-ID"], "<0f1e2d3c-4b5a-6978-8796-a5b4c3d2e1f0@example.com>");
  assert.equal(headers["MIME-Version"], "1.0");
  assert.equal(headers["Content-Type"], "text/plain; charset=utf-8");
  assert.equal(headers["Content-Transfer-Encoding"], "base64");
  assert.equal(Buffer.from(body.replace(/\r\n/g, ""), "base64").toString("utf8"), "Hello\r\nsecond line");
});

test("buildMessage wraps the base64 body at 76 characters", () => {
  const text = "Zażółć gęślą jaźń. ".repeat(40);
  const { body } = split(buildMessage({ ...BASE, text }));
  const lines = body.split("\r\n").filter(Boolean);
  assert.ok(lines.length > 1);
  for (const l of lines.slice(0, -1)) assert.equal(l.length, 76);
  assert.ok(lines.at(-1)!.length <= 76);
  assert.equal(Buffer.from(lines.join(""), "base64").toString("utf8"), text);
  assert.equal(split(buildMessage({ ...BASE, text: "" })).body, "\r\n", "an empty body is one empty line");
});

test("buildMessage encodes a non-ASCII subject and display name", () => {
  const raw = buildMessage({ ...BASE, subject: "Formularz: Łucja Żak", replyTo: { email: "lucja@example.com", name: "Łucja Żak" } });
  assert.match(raw, /^[\x00-\x7f]*$/, "the raw message is 7-bit");
  const { headers } = split(raw);
  assert.equal(decodeWords(headers.Subject), "Formularz: Łucja Żak");
  // decodeWords also eats the space after a word, as RFC 2047 readers do.
  assert.equal(decodeWords(headers["Reply-To"]), "Łucja Żak<lucja@example.com>");
});

test("buildMessage drops an invalid or absent Reply-To", () => {
  for (const replyTo of [undefined, { email: "not an address", name: "X" }, { email: "x@example.com\r\nBcc: y@example.com", name: "X" }]) {
    const { headers } = split(buildMessage({ ...BASE, replyTo }));
    assert.equal(headers["Reply-To"], undefined, JSON.stringify(replyTo));
  }
});

test("header injection through subject, name or address adds no header", () => {
  const raw = buildMessage({
    ...BASE,
    subject: "Hi\r\nBcc: victim@example.com\r\n\r\nspoofed body",
    replyTo: { email: "ann@example.com", name: "Ann\nBcc: victim@example.com" },
  });
  const { headers } = split(raw);
  assert.equal(headers.Bcc, undefined);
  assert.equal(headers.Subject, "Hi Bcc: victim@example.com spoofed body");
  assert.equal(headers["Reply-To"], '"Ann Bcc: victim@example.com" <ann@example.com>');
  assert.equal(raw.split("\r\n\r\n").length, 2, "only one blank line: the header/body separator");
});
