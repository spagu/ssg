// Inline sizing of campaign images (#488): the rendered mail fits a phone with
// and without its <style> block, for Markdown and HTML bodies alike; an image
// the author sized small keeps its size.
import { test } from "node:test";
import assert from "node:assert/strict";
import { blockingOf, imageRules } from "../src/image-gate-rules.ts";
import { imagesOf } from "../src/image-check.ts";
import { renderMessage } from "../src/render.ts";
import type { CampaignContent } from "../src/render.ts";
import { fluidImages, phoneSafe } from "../src/render-images.ts";
import { sanitizeHtml, serialize } from "../src/sanitize.ts";
import { call, mailEnv } from "./campaign-fixtures.ts";
import { IMG, create, net, schedule, withNet } from "./image-gate-fixtures.ts";

const SITE = { url: "https://example.com", host: "example.com" };
const to = { email: "reader@example.com", language: "en", token: "A".repeat(43) };
const render = (body: string, bodyFormat: CampaignContent["bodyFormat"]) => renderMessage({ subject: "S", body, bodyFormat, textOverride: null }, to, SITE).html;
const imgTag = (html: string) => html.match(/<img[^>]*>/)![0];
const FLUID = 'width="100%" style="display:block;width:100%;max-width:100%;height:auto;border:0;"';

test("a Markdown image is sized inline: it fits with and without the <style> block", () => {
  const html = render("![A cake](https://img.example.net/cake.png)", "markdown");
  assert.equal(imgTag(html), `<img src="https://img.example.net/cake.png" alt="A cake" ${FLUID}>`);
  const noStyle = html.replace(/<style>[\s\S]*?<\/style>/, "");
  assert.equal(imgTag(noStyle), imgTag(html), "the sizing does not live in <style>");
  assert.match(html, /img\{max-width:100%;height:auto\}/, "the stylesheet rule stays as a fallback");
});

test("an HTML image: the author's wide width and height are removed", () => {
  const tag = imgTag(render('<img src="https://img.example.net/a.png" alt="a" width="1200" height="800" title="t">', "html"));
  assert.equal(tag, `<img src="https://img.example.net/a.png" alt="a" title="t" ${FLUID}>`);
});

test("an image the author sized small (up to 300 px) keeps its fixed size", () => {
  const tag = imgTag(render('<img src="https://img.example.net/l.png" alt="logo" width="120" height="40">', "html"));
  assert.equal(tag, '<img src="https://img.example.net/l.png" alt="logo" width="120" height="40" style="max-width:100%;height:auto;border:0;">');
  assert.match(imgTag(render('<img src="https://img.example.net/l.png" alt="l" width="300">', "html")), /width="300" style="max-width/);
  assert.match(imgTag(render('<img src="https://img.example.net/l.png" alt="l" width="301">', "html")), /width="100%"/);
  assert.match(imgTag(render('<img src="https://img.example.net/l.png" alt="l" width="0">', "html")), /width="100%"/);
  assert.match(imgTag(render('<img src="https://img.example.net/l.png" alt="l" height="50">', "html")), /^<img src="[^"]*" alt="l" width="100%"/);
});

test("fluidImages: nested images are sized, other nodes and the input are untouched", () => {
  const tree = sanitizeHtml('<p>text <a href="https://example.com/"><img src="https://img.example.net/a.png" width="900"></a></p>');
  const before = serialize(tree);
  const out = serialize(fluidImages(tree));
  assert.match(out, /<a href="https:\/\/example.com\/"><img src="https:\/\/img.example.net\/a.png" width="100%" style="display:block/);
  assert.match(out, /^<p>text /);
  assert.equal(serialize(tree), before);
});

test("the sanitizer keeps style and a percent width on images only when reading the worker's own mail", () => {
  const raw = '<img src="https://img.example.net/a.png" width="100%" style="width:100%" onerror="x"><p style="color:red">t</p>';
  assert.equal(serialize(sanitizeHtml(raw)), '<img src="https://img.example.net/a.png"><p>t</p>');
  assert.equal(serialize(sanitizeHtml(raw, true)), '<img src="https://img.example.net/a.png" width="100%" style="width:100%"><p>t</p>');
  assert.equal(serialize(sanitizeHtml('<img src="https://img.example.net/a.png" width="1e3%">', true)), '<img src="https://img.example.net/a.png">');
});

test("phoneSafe and the check see the rendered mail: every rendered image passes", () => {
  const html = render(['<img src="https://img.example.net/a.png" alt="a">', '<img src="https://img.example.net/b.png" alt="b" width="1200">', '<img src="https://img.example.net/c.png" alt="c" width="90">'].join("\n"), "html");
  assert.deepEqual(imagesOf(html).map((i) => i.fluid), [true, true, true]);
  assert.equal(phoneSafe([["width", "1200"]]), false);
});

test("the width rule: blocks not_fluid, needs no store, and a rendered campaign schedules", async () => {
  const rules = imageRules({ NEWSLETTER_IMAGES_REQUIRE: "width" } as never).rules;
  assert.deepEqual(rules, ["width"]);
  const item = { url: "u", alt: "a", stored: false, probe: null, problems: ["not_fluid" as const] };
  assert.deepEqual(blockingOf(item, rules), ["not_fluid"]);
  assert.deepEqual(blockingOf(item, ["alt"]), []);
  const env = mailEnv({ NEWSLETTER_IMAGES_REQUIRE: "width" });
  const c = await create(env, `<img src="${IMG}/w.png" alt="w" width="1200">`, "html");
  const n = net();
  assert.equal((await withNet(n, () => schedule(env, c.id))).status, 200);
  assert.deepEqual(n.calls, [], "width needs no network");
  const report = await withNet(net(), () => call(env, "GET", `/${c.id}/images`));
  assert.deepEqual([report.body.rules, report.body.items[0].problems, report.body.items[0].blocking], [["width"], [], []]);
});
