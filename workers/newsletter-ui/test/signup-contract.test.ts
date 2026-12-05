// #494: the panel reads what the `newsletter` template's preview endpoint
// really answers — the template's own handler stands in for the site, with its
// own test fixtures — and each frame gets that step's document. In a scaffolded
// copy without workers/newsletter next to it, this is skipped with a reason.
import { test } from "node:test";
import assert from "node:assert/strict";
import { existsSync } from "node:fs";
import { loadSignupPreview } from "../src/signup-source.ts";
import type { PageStep } from "../src/signup-source.ts";
import { frameOf } from "../src/signup-frame.ts";
import { KEY, SITE } from "./signup-fixtures.ts";

const TEMPLATE = new URL("../../newsletter/", import.meta.url);
const skip = existsSync(TEMPLATE) ? false : "workers/newsletter is not next to this worker (scaffolded alone): the preview contract is not checked";

test("contract: the template's preview, through the panel's loader, frame by frame", { skip }, async () => {
  const { onRequestGet } = await import(new URL("functions/api/newsletter/preview.ts", TEMPLATE).href);
  const { PATH, TEMPLATES, assets } = await import(new URL("test/templates-fixtures.ts", TEMPLATE).href);
  const siteEnv = { NEWSLETTER_PREVIEW_KEY: KEY, NEWSLETTER_MAIL_TEMPLATES: PATH, ASSETS: assets({ [PATH]: JSON.stringify(TEMPLATES) }), NEWSLETTER_MAIL_FROM: "news@example.com", NEWSLETTER_RESEND_API_KEY: "re_key" };
  const site = (async (url: string, init: RequestInit) => onRequestGet({ request: new Request(url, init), env: siteEnv })) as unknown as typeof fetch;
  const p = await loadSignupPreview({ NEWSLETTER_SITE_URL: SITE, NEWSLETTER_PREVIEW_KEY: KEY } as never, "pl", site);
  assert.ok(!(p instanceof Response), "a preview");
  assert.equal(p.language, "pl");
  assert.deepEqual(p.steps.map((s) => [s.id, s.kind]), [
    ["confirmMail", "mail"], ["confirmAsk", "page"], ["confirmed", "page"], ["welcomeMail", "mail"], ["unsubscribeAsk", "page"], ["unsubscribed", "page"], ["invalidLink", "page"],
  ]);
  for (const step of p.steps) {
    const doc = frameOf(step, "dark", p.language, SITE);
    assert.ok(doc, step.id);
    assert.doesNotMatch(doc.html, /prefers-color-scheme/, `${step.id}: the scheme is decided`);
    assert.doesNotMatch(doc.html, /<script/i, `${step.id}: nothing runs`);
  }
  assert.match((p.steps[1] as PageStep).csp, /^default-src 'none';/);
  assert.deepEqual(p.checks, { confirmWithoutAsk: ["pl"], buttonMismatch: [{ language: "pl", mail: "Potwierdzam", page: "Potwierdzam subskrypcję" }] });
});
