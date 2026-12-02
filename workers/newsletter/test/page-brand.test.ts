// The look of the template's pages (#475): the "page" section's validation,
// the CSS it becomes, the contrast check (_page-brand.ts) and how _pages.ts
// uses it. Run from the repository root:
//   node --import ./workers/newsletter/test/resolve.mjs --test 'workers/newsletter/test/*.test.ts'
import { test } from "node:test";
import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { brandCSS, contrastProblems, imgSources, parseBrand } from "../functions/api/newsletter/_page-brand.ts";
import { SUBMIT, SUBMIT_HASH, action, message, page, result } from "../functions/api/newsletter/_pages.ts";
import { loadMailTemplates } from "../functions/api/newsletter/_mail-templates-load.ts";
import { quietly } from "./fakes.ts";
import { PATH, assets } from "./templates-fixtures.ts";
import { BRAND } from "./brand-fixtures.ts";

const REQUEST = new Request("https://example.com/api/newsletter/confirm");
const load = (file: unknown) =>
  quietly(() => loadMailTemplates({ ASSETS: assets({ [PATH]: JSON.stringify(file) }), NEWSLETTER_MAIL_TEMPLATES: PATH } as never, REQUEST));

test("a complete section is kept as written; no section is no brand", () => {
  assert.deepEqual(parseBrand(BRAND), BRAND);
  assert.equal(parseBrand(undefined), undefined);
});

test("unknown keys are dropped, blank values count as absent", () => {
  const raw = { light: { text: "#ABC", shadow: "#000", link: " " }, dark: {}, font: "", header: "  ", head_style: "x" };
  assert.deepEqual(parseBrand(raw), { light: { text: "#ABC" }, dark: {} });
});

test("anything that does not fit is refused, saying what", () => {
  const cases: [unknown, RegExp][] = [
    [[], /^page is not an object/],
    [null, /^page is not an object/],
    [{ light: "#fff" }, /^page\.light is not an object/],
    [{ dark: { text: 5 } }, /^page\.dark\.text is not a string/],
    [{ light: { button: "red" } }, /^page\.light\.button is not a colour like/],
    [{ light: { background: "#12345" } }, /^page\.light\.background is not a colour/],
    [{ light: { text: "#fff;}body{display:none" } }, /^page\.light\.text is not a colour/],
    [{ font: 1 }, /^page\.font is not a string/],
    [{ font: "x".repeat(301) }, /^page\.font is longer than 300/],
    [{ font: "Georgia;}</style>" }, /^page\.font is not a font-family list/],
    [{ header: [] }, /^page\.header is not a string/],
    [{ header: "x".repeat(100_001) }, /^page\.header is longer than 100000/],
  ];
  for (const [raw, want] of cases) assert.match(String(parseBrand(raw)), want);
});

test("the CSS: only what was set, for both schemes", () => {
  assert.equal(brandCSS(undefined), "");
  assert.equal(brandCSS({}), "");
  assert.equal(brandCSS({ header: "<p>x</p>" }), "");
  // A light-only colour: the dark scheme is written too, with its built-in value.
  assert.equal(
    brandCSS({ light: { background: "#fff8e1", heading: "#6d4c41" } }),
    "\n:root{--bg:#fff8e1;--heading:#6d4c41}\n@media (prefers-color-scheme:dark){:root{--bg:#202124;--heading:var(--fg)}}\nh1{color:var(--heading)}",
  );
  assert.equal(
    brandCSS({ dark: { link: "#8ab4f8" }, font: 'Georgia, "Noto Serif", serif' }),
    '\n:root{--link:var(--fg)}\n@media (prefers-color-scheme:dark){:root{--link:#8ab4f8}}\na{color:var(--link)}\nbody{font-family:Georgia, "Noto Serif", serif}',
  );
  assert.equal(
    brandCSS(BRAND),
    "\n:root{--fg:#3e2723;--bg:#fff8e1;--btn:#6d4c41;--btn-fg:#ffffff;--heading:#4e342e;--link:#5d4037}" +
      "\n@media (prefers-color-scheme:dark){:root{--fg:#efebe9;--bg:#3e2723;--btn:#ffcc80;--btn-fg:#3e2723;--heading:var(--fg);--link:var(--fg)}}" +
      "\nh1{color:var(--heading)}\na{color:var(--link)}\nbody{font-family:Georgia, serif}",
  );
});

test("contrast below WCAG 2.2 AA is named, per scheme and pair", () => {
  assert.deepEqual(contrastProblems({}), []);
  assert.deepEqual(contrastProblems(BRAND), []);
  // Short and long hex, either case, mean the same colour.
  assert.deepEqual(contrastProblems({ light: { text: "#000", background: "#FFF" } }), []);
  assert.deepEqual(contrastProblems({ light: { text: "#aaa" } }), [
    "page.light: text #aaa on background #ffffff has a contrast of 2.3:1, below the 4.5:1 of WCAG 2.2 AA",
    // A heading and a link without their own colour take the text colour.
    "page.light: heading #aaa on background #ffffff has a contrast of 2.3:1, below the 4.5:1 of WCAG 2.2 AA",
    "page.light: link #aaa on background #ffffff has a contrast of 2.3:1, below the 4.5:1 of WCAG 2.2 AA",
  ]);
  // A light background does not reach the dark scheme: only the dark button is wrong here.
  assert.deepEqual(contrastProblems({ light: { background: "#fff8e1" }, dark: { button: "#333333" } }), [
    "page.dark: button_text #202124 on button #333333 has a contrast of 1.3:1, below the 4.5:1 of WCAG 2.2 AA",
  ]);
});

test("the loader: the section is read, low contrast is a warning, a wrong section refuses the file", async () => {
  const ok = await load({ page: BRAND, en: { confirm_ask: { button: "Yes" } } });
  assert.deepEqual(ok.result, { texts: { en: { confirm_ask: { button: "Yes" } } }, page: BRAND });
  assert.deepEqual(ok.warnings, []);

  const pale = await load({ page: { light: { button: "#eeeeee" } } });
  assert.deepEqual(pale.result, { texts: {}, page: { light: { button: "#eeeeee" } } });
  assert.deepEqual(pale.warnings, [
    "newsletter: NEWSLETTER_MAIL_TEMPLATES page.light: button_text #ffffff on button #eeeeee has a contrast of 1.2:1, below the 4.5:1 of WCAG 2.2 AA",
  ]);

  const bad = await load({ page: { light: { text: "blue" } }, en: { confirm: { subject: "S" } } });
  assert.equal(bad.result, null);
  assert.equal(bad.warnings.length, 1);
  assert.match(bad.warnings[0], /not used, the built-in texts are: \/newsletter-mails\.json: page\.light\.text is not a colour/);
});

test("a page without a brand is the built-in page, byte for byte", async () => {
  const plain = await page("en", "T", "<p>x</p>").text();
  assert.equal(await page("en", "T", "<p>x</p>", 200, { brand: {} }).text(), plain);
  assert.equal(await message("en", "T", "x").text(), plain);
  assert.match(plain, /<main>\n<h1>T<\/h1>\n<p>x<\/p>\n/);
  assert.doesNotMatch(plain, /--heading|font-family/);
  // A language the template does not speak: the English "back" link.
  assert.match(await page("xx", "T", "<p>x</p>").text(), /<html lang="xx">[\s\S]*<a href="\/">Back to the site<\/a>/);
});

test("a brand adds its CSS after the built-in one and its header above the heading", async () => {
  const res = message("pl", "T", "a < b", 404, { brand: BRAND });
  assert.equal(res.status, 404);
  const html = await res.text();
  assert.match(html, /outline-offset:3px\}\n:root\{--fg:#3e2723;[^<]*body\{font-family:Georgia, serif\}<\/style>/);
  assert.match(html, /<main>\n<svg role="img" aria-label="Example"><\/svg>\n<h1>T<\/h1>\n<p>a &lt; b<\/p>/);
  assert.match(res.headers.get("content-security-policy") ?? "", /^default-src 'none'; style-src 'unsafe-inline';/);
});

test("ask and result pages: the site's texts key by key, the built-in ones otherwise", async () => {
  const builtIn = { title: "Confirm", text: "Please <confirm>.", button: "OK" };
  const main = async (r: Response) => /<main>\n([\s\S]*?)\n<p><a href="\/">/.exec(await r.text())?.[1];
  const form = (label: string) => `<form method="post" action="/c?token=a&amp;b"><button type="submit">${label}</button></form>`;

  assert.equal(await main(action("en", builtIn, "/c?token=a&b")), `<h1>Confirm</h1>\n<p>Please &lt;confirm&gt;.</p>\n${form("OK")}`);
  assert.equal(
    await main(action("en", builtIn, "/c?token=a&b", { title: "One <step>", text: "Tom & Co.", button: "Yes & go" })),
    `<h1>One &lt;step&gt;</h1>\n<p>Tom &amp; Co.</p>\n${form("Yes &amp; go")}`,
  );
  // html takes the paragraph's place, as written.
  assert.equal(
    await main(action("en", builtIn, "/c?token=a&b", { text: "unused", html: "<p>Hi <b>you</b></p>" })),
    `<h1>Confirm</h1>\n<p>Hi <b>you</b></p>\n${form("OK")}`,
  );

  const done = { title: "Done", text: "Bye & thanks" };
  assert.equal(await main(result("en", done)), "<h1>Done</h1>\n<p>Bye &amp; thanks</p>");
  assert.equal(await main(result("en", done, { title: "Left" })), "<h1>Left</h1>\n<p>Bye &amp; thanks</p>");
  assert.equal(await main(result("en", done, { html: "<p><i>See you</i></p>" }, { brand: BRAND })), '<svg role="img" aria-label="Example"></svg>\n<h1>Done</h1>\n<p><i>See you</i></p>');
});

const CSP = "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'";
const cspOf = (r: Response) => r.headers.get("content-security-policy");

test("image sources: self and https origins, or none at all", async () => {
  assert.equal(imgSources(undefined), undefined);
  assert.equal(imgSources("  "), undefined);
  assert.equal(imgSources("self"), "'self'");
  assert.equal(imgSources("self, https://IMG.example.com  https://img.example.com:8443 self"), "'self' https://img.example.com https://img.example.com:8443");
  const bad = ["http://img.example.com", "https://img.example.com/path", "*", "https://*.example.com", "data:", "'self'", "https://a.example.com; script-src *", Array(21).fill("self").join(" ")];
  for (const raw of bad) {
    const { result: got, warnings } = await quietly(async () => imgSources(raw));
    assert.equal(got, undefined, raw);
    assert.equal(warnings.length, 1, raw);
    assert.match(warnings[0], /^newsletter: NEWSLETTER_PAGE_IMG_SRC not used, the pages load no images: /);
  }
});

test("the CSP: unchanged by default, img-src and the one script only when asked", () => {
  const builtIn = { title: "T", text: "x", button: "OK" };
  assert.equal(cspOf(page("en", "T", "")), CSP);
  assert.equal(cspOf(page("en", "T", "", 200, { brand: BRAND })), CSP);
  assert.equal(cspOf(action("en", builtIn, "/c")), CSP);
  assert.equal(
    cspOf(message("en", "T", "x", 200, { imgSrc: "'self' https://img.example.com" })),
    "default-src 'none'; style-src 'unsafe-inline'; img-src 'self' https://img.example.com; form-action 'self'; base-uri 'none'; frame-ancestors 'none'",
  );
  assert.equal(
    cspOf(action("en", builtIn, "/c", undefined, undefined, true)),
    `default-src 'none'; style-src 'unsafe-inline'; script-src '${SUBMIT_HASH}'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'`,
  );
  // The hash in the policy is the hash of the script on the page.
  assert.equal(SUBMIT_HASH, `sha256-${createHash("sha256").update(SUBMIT).digest("base64")}`);
});

test("submit on load: the form gets an id and the script follows it; html_after sits between", async () => {
  const builtIn = { title: "T", text: "x", button: "OK" };
  const plain = await action("en", builtIn, "/c").text();
  assert.doesNotMatch(plain, /<script|id="nl-act"/);
  const html = await action("en", builtIn, "/c", { html_after: "<p><small>Not you? Close this page.</small></p>" }, undefined, true).text();
  assert.ok(html.includes(`<form method="post" id="nl-act" action="/c"><button type="submit">OK</button></form>\n<p><small>Not you? Close this page.</small></p>\n<script>${SUBMIT}</script>\n<p><a href="/">`));
  assert.equal(html.match(/<script/g)?.length, 1);
  const after = await action("en", builtIn, "/c", { html_after: "<p>After</p>" }).text();
  assert.ok(after.includes("</form>\n<p>After</p>\n<p><a"));
});
