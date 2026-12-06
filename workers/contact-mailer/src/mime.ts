// The raw message the send_email binding takes (#501): RFC 5322 headers and a
// single text/plain part, built by one pure function.
//
// Every header value goes through cleanHeader first, so a CR or LF in a
// visitor's subject, name or address can never start a header of its own
// (header injection). Non-ASCII text is written as RFC 2047 encoded words and
// the body as base64, so the whole message is 7-bit and survives any relay.

import { domainOf, isAddress } from "./address";

export interface MailParts {
  from: string;
  to: string;
  replyTo?: { email: string; name?: string };
  subject: string;
  text: string;
  date: Date;
  // The unique left-hand part of the Message-ID, e.g. crypto.randomUUID().
  id: string;
}

const CRLF = "\r\n";
// The longest encoded-word RFC 2047 allows is 75 characters; 45 bytes of text
// encode to 60 base64 characters, which with "=?UTF-8?B?" and "?=" is 72.
const WORD_BYTES = 45;
const BODY_LINE = 76;

const encoder = new TextEncoder();
const toBase64 = (bytes: Uint8Array): string => btoa(String.fromCharCode(...bytes));

// cleanHeader turns every run of control characters (CR, LF, tab, NUL, DEL
// and the C1 range) into one space and trims the result.
export function cleanHeader(value: string): string {
  return value.replace(/[\u0000-\u001f\u007f-\u009f]+/g, " ").trim();
}

// encodeWord returns value unchanged when it is printable ASCII, otherwise as
// UTF-8 base64 encoded words of at most 75 characters, folded onto
// continuation lines. A character is never split between two words.
export function encodeWord(value: string): string {
  if (/^[\x20-\x7e]*$/.test(value)) return value;
  const words: string[] = [];
  let chunk: number[] = [];
  for (const ch of value) {
    const bytes = encoder.encode(ch);
    if (chunk.length + bytes.length > WORD_BYTES) {
      words.push(chunk.splice(0));
    }
    chunk.push(...bytes);
  }
  words.push(chunk);
  return words.map((w) => `=?UTF-8?B?${toBase64(Uint8Array.from(w))}?=`).join(`${CRLF} `);
}

// formatAddress writes an address with an optional display name: a quoted
// string for ASCII names, encoded words for the rest.
export function formatAddress(email: string, name = ""): string {
  const clean = cleanHeader(name);
  if (!clean) return email;
  const display = /^[\x20-\x7e]*$/.test(clean) ? `"${clean.replace(/["\\]/g, "\\$&")}"` : encodeWord(clean);
  return `${display} <${email}>`;
}

// rfc5322Date writes date as "Sun, 06 Dec 2026 09:05:07 +0000".
const rfc5322Date = (date: Date): string => date.toUTCString().replace(/GMT$/, "+0000");

// base64Body encodes text with CRLF line breaks and wraps it at 76 characters.
function base64Body(text: string): string {
  const b64 = toBase64(encoder.encode(text.replace(/\r?\n/g, CRLF)));
  return (b64.match(new RegExp(`.{1,${BODY_LINE}}`, "g")) ?? []).join(CRLF);
}

// buildMessage writes the complete raw message. A Reply-To whose address is
// not a plain valid address is left out rather than written half-cleaned.
export function buildMessage(p: MailParts): string {
  const headers = [`From: ${p.from}`, `To: ${p.to}`];
  if (p.replyTo && isAddress(p.replyTo.email)) headers.push(`Reply-To: ${formatAddress(p.replyTo.email, p.replyTo.name)}`);
  headers.push(
    `Subject: ${encodeWord(cleanHeader(p.subject))}`,
    `Date: ${rfc5322Date(p.date)}`,
    `Message-ID: <${cleanHeader(p.id)}@${domainOf(p.from)}>`,
    "MIME-Version: 1.0",
    "Content-Type: text/plain; charset=utf-8",
    "Content-Transfer-Encoding: base64",
  );
  return headers.join(CRLF) + CRLF + CRLF + base64Body(p.text) + CRLF;
}
