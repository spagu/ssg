// The site's own mail and page texts (#472): the file's validation
// (_mail-templates.ts) and how it is read (_mail-templates-load.ts). Run from
// the repository root:
//   node --import ./workers/newsletter/test/resolve.mjs --test 'workers/newsletter/test/*.test.ts'
import { test } from "node:test";
import assert from "node:assert/strict";
import { parseTemplates } from "../functions/api/newsletter/_mail-templates.ts";
import { MAX_TEMPLATE_BYTES, loadMailTemplates } from "../functions/api/newsletter/_mail-templates-load.ts";
import { quietly } from "./fakes.ts";
import { FILE, PATH, TEMPLATES, assets } from "./templates-fixtures.ts";

const REQUEST = new Request("https://example.com/api/newsletter", { method: "POST" });

test("a complete file is kept as written", () => {
  assert.deepEqual(parseTemplates(TEMPLATES), TEMPLATES);
});

test("unknown keys and languages are dropped, blank values count as absent", () => {
  const got = parseTemplates(JSON.parse(JSON.stringify({
    pl: { confirm: { subject: "S", extra: 1, text: "  " }, other: {}, welcome: { html: "" } },
    es: { confirm: 5 },
    note: "ignored",
  }).replace('"note"', '"__proto__":{"confirm":5},"note"')));
  assert.deepEqual(got, { pl: { confirm: { subject: "S" }, welcome: {} } });
});

test("anything that does not fit is refused as a whole, saying what", () => {
  const cases: [unknown, RegExp][] = [
    [[], /not a JSON object/],
    [null, /not a JSON object/],
    [{ en: "x" }, /^en is not an object/],
    [{ en: { confirm: [] } }, /^en\.confirm is not an object/],
    [{ de: { welcome: { subject: 3 } } }, /^de\.welcome\.subject is not a string/],
    [{ fr: { confirm: { subject: "a\r\nBcc: x@example.com" } } }, /^fr\.confirm\.subject contains a line break/],
    [{ hi: { confirmed: { title: "a\u007fb" } } }, /^hi\.confirmed\.title contains a line break or control/],
    [{ en: { confirm: { subject: "x".repeat(201) } } }, /^en\.confirm\.subject is longer than 200/],
    [{ en: { confirm_ask: { button: "x".repeat(201) } } }, /^en\.confirm_ask\.button is longer than 200/],
    [{ pl: { unsubscribe_ask: { button: "a\nb" } } }, /^pl\.unsubscribe_ask\.button contains a line break/],
    [{ en: { confirm_ask: { html_after: "x".repeat(100_001) } } }, /html_after is longer than 100000/],
    [{ pl: { unsubscribed: "x" } }, /^pl\.unsubscribed is not an object/],
    [{ en: { confirm: { preheader: "x".repeat(301) } } }, /preheader is longer than 300/],
    [{ en: { welcome: { text: "x".repeat(20_001) } } }, /text is longer than 20000/],
    [{ en: { confirmed: { html: "x".repeat(100_001) } } }, /html is longer than 100000/],
  ];
  for (const [raw, want] of cases) assert.match(String(parseTemplates(raw)), want);
  // Line breaks are fine in the bodies.
  assert.deepEqual(parseTemplates({ en: { confirm: { text: "a\nb {{confirm_url}}" } } }), { en: { confirm: { text: "a\nb {{confirm_url}}" } } });
});

test("unset: nothing is read", async () => {
  const a = assets({ [PATH]: FILE });
  assert.equal(await loadMailTemplates({ ASSETS: a } as never, REQUEST), null);
  assert.equal(a.fetched.length, 0);
});

test("the file is read through ASSETS from this site", async () => {
  const a = assets({ [PATH]: FILE });
  const { result, warnings } = await quietly(() => loadMailTemplates({ ASSETS: a, NEWSLETTER_MAIL_TEMPLATES: PATH } as never, REQUEST));
  assert.deepEqual(result, { texts: TEMPLATES });
  assert.deepEqual(a.fetched, [`https://example.com${PATH}`]);
  assert.deepEqual(warnings, []);
});

test("every failure is one warning and the built-in texts", async () => {
  const big = "x".repeat(MAX_TEMPLATE_BYTES + 1);
  const cases: [string, Record<string, unknown>, RegExp][] = [
    ["https://example.com/m.json", {}, /is not a path on this site/],
    ["//example.net/m.json", {}, /is not a path on this site/],
    ["/\\example.net/m.json", {}, /is not a path on this site/],
    ["/m.json?x=1", {}, /is not a path on this site/],
    [PATH, { ASSETS: undefined }, /ASSETS binding is not available/],
    ["/missing.json", {}, /\/missing\.json answered 404/],
    [PATH, { file: new Response("{}", { headers: { "content-length": String(MAX_TEMPLATE_BYTES + 1) } }) }, /larger than 262144 bytes/],
    [PATH, { file: big }, /larger than 262144 bytes/],
    [PATH, { file: "{not json" }, /is not valid JSON/],
    [PATH, { file: '{"en":{"confirm":{"subject":1}}}' }, /: en\.confirm\.subject is not a string/],
    [PATH, { file: () => { throw new Error("boom"); } }, /reading \/newsletter-mails\.json failed: boom/],
    [PATH, { file: () => { throw "odd"; } }, /failed: odd/],
  ];
  for (const [path, over, want] of cases) {
    const files = "file" in over ? { [PATH]: over.file as string } : { [PATH]: FILE };
    const env = { ASSETS: assets(files), NEWSLETTER_MAIL_TEMPLATES: path, ...over };
    const { result, warnings } = await quietly(() => loadMailTemplates(env as never, REQUEST));
    assert.equal(result, null, path);
    assert.equal(warnings.length, 1, path);
    assert.match(warnings[0], /^newsletter: NEWSLETTER_MAIL_TEMPLATES not used, the built-in texts are: /);
    assert.match(warnings[0], want);
  }
});
