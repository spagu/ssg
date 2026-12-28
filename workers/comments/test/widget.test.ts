// public/comments.js in a fake DOM (widget-dom.ts): the optional star rating
// (#533), the data-id and ssg:comment-posted hooks, the reply banner and the
// rest of the widget's paths. Run from the repository root:
//   node --import ./workers/comments/test/resolve.mjs --test 'workers/comments/test/*.test.ts'
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { mountWidget, type FakeElement } from "./widget-dom.ts";

const PAGE = {
  url: "/blog/recipe/", count: 3, closed: false, rating: { count: 1, average: 4 },
  comments: [
    { id: "c1", author: "Ann", body: "Lovely", created_at: "2026-01-02T00:00:00Z", avatar_hash: "abc", parent_id: null, stars: 4 },
    { id: "c2", author: "Bo", body: "Agreed", created_at: "2026-01-03T00:00:00Z", avatar_hash: null, parent_id: "c1", stars: null },
    { id: "c3", author: "Cy", body: "Nice", created_at: "2026-01-04T00:00:00Z", avatar_hash: null, parent_id: null, stars: null },
  ],
};

const stars = (root: FakeElement) => root.all("ssg-comments-star");
const pressed = (root: FakeElement) => stars(root).map((b) => b.getAttribute("aria-pressed") === "true");
const glyphs = (root: FakeElement) => stars(root).map((b) => b.textContent).join("");
const fill = (form: FakeElement) => {
  for (const input of form.children.filter((c) => c.tagName === "INPUT" || c.tagName === "TEXTAREA")) input.value = "x@example.com";
};
const postedBody = (requests: { init?: { method?: string; body?: string } }[]) =>
  JSON.parse(requests.find((r) => r.init?.method === "POST")!.init!.body!);

test("with rating on, GET asks for ratings and top-level comments show their stars", async () => {
  const w = mountWidget({ config: { rating: true }, page: PAGE });
  await w.settle();
  assert.equal(w.requests[0].url, "/api/comments?url=%2Fblog%2Frecipe%2F&rating=1");
  const shown = w.root.all("ssg-comment-stars");
  assert.equal(shown.length, 1, "replies and unrated comments show none");
  assert.equal(shown[0].textContent, "★★★★☆");
  assert.equal(shown[0].getAttribute("aria-label"), "Rated 4 out of 5");
  assert.equal(shown[0].getAttribute("role"), "img");
});

test("with rating off, nothing about ratings is asked for or shown", async () => {
  const w = mountWidget({ config: {}, page: PAGE });
  await w.settle();
  assert.equal(w.requests[0].url, "/api/comments?url=%2Fblog%2Frecipe%2F");
  assert.equal(w.root.all("ssg-comment-stars").length, 0);
  assert.equal(w.root.all("ssg-comments-rating").length, 0);
});

test("every comment carries its id as data-id", async () => {
  const w = mountWidget({ config: {}, page: PAGE });
  await w.settle();
  assert.deepEqual(w.root.all("ssg-comment").map((c) => c.getAttribute("data-id")), ["c1", "c2", "c3"]);
});

test("star buttons: labelled, aria-pressed on the chosen one, a second tap clears", async () => {
  const w = mountWidget({ config: { rating: true }, page: PAGE });
  await w.settle();
  const group = w.root.one("ssg-comments-rating");
  assert.equal(group.getAttribute("role"), "group");
  assert.equal(group.getAttribute("aria-labelledby"), "ssg-comments-rating-label");
  assert.equal(w.root.one("ssg-comments-rating-label").textContent, "Your rating (optional)");
  assert.deepEqual(stars(w.root).map((b) => [b.getAttribute("type"), b.getAttribute("aria-label")]), [
    ["button", "1 out of 5"], ["button", "2 out of 5"], ["button", "3 out of 5"], ["button", "4 out of 5"], ["button", "5 out of 5"],
  ]);
  assert.equal(glyphs(w.root), "☆☆☆☆☆");
  stars(w.root)[3].click();
  assert.deepEqual(pressed(w.root), [false, false, false, true, false]);
  assert.equal(glyphs(w.root), "★★★★☆");
  stars(w.root)[3].click();
  assert.deepEqual(pressed(w.root), [false, false, false, false, false]);
  assert.equal(glyphs(w.root), "☆☆☆☆☆");
});

test("the chosen stars go with the POST; none chosen sends no stars", async () => {
  for (const [tap, want] of [[5, 5], [0, undefined]] as const) {
    const w = mountWidget({ config: { rating: true }, page: PAGE });
    await w.settle();
    const form = w.root.one("ssg-comments-form");
    fill(form);
    if (tap) stars(w.root)[tap - 1].click();
    form.submit();
    await w.settle();
    assert.equal(postedBody(w.requests).stars, want);
  }
});

test("replying hides the stars and drops the choice; cancel brings them back", async () => {
  const w = mountWidget({ config: { rating: true }, page: PAGE });
  await w.settle();
  const banner = w.root.one("ssg-reply-banner");
  const group = w.root.one("ssg-comments-rating");
  assert.equal(banner.hidden, true);
  stars(w.root)[2].click();
  w.root.one("ssg-comment-reply").click();
  assert.equal(banner.hidden, false);
  assert.equal(banner.textContent, "Replying to AnnCancel");
  assert.equal(group.hidden, true);
  assert.deepEqual(pressed(w.root), [false, false, false, false, false]);
  w.root.one("ssg-reply-cancel").click();
  assert.equal(banner.hidden, true);
  assert.equal(group.hidden, false);
});

test("a successful post fires ssg:comment-posted on the root with url and parentId", async () => {
  const w = mountWidget({ config: { rating: true }, page: PAGE });
  await w.settle();
  w.root.one("ssg-comment-reply").click();
  const form = w.root.one("ssg-comments-form");
  fill(form);
  form.submit();
  await w.settle();
  assert.deepEqual(postedBody(w.requests).parentId, "c1");
  assert.equal(postedBody(w.requests).stars, undefined);
  assert.deepEqual(w.root.dispatched, [{ type: "ssg:comment-posted", detail: { url: "/blog/recipe/", parentId: "c1" }, bubbles: true }]);
  assert.equal(w.root.all("ssg-comments-form").length, 0, "the form is replaced by the thank-you notice");
});

test("a top-level post reports parentId null; no event on failure", async () => {
  const ok = mountWidget({ config: {}, page: PAGE });
  await ok.settle();
  fill(ok.root.one("ssg-comments-form"));
  ok.root.one("ssg-comments-form").submit();
  await ok.settle();
  assert.deepEqual(ok.root.dispatched[0].detail, { url: "/blog/recipe/", parentId: null });

  const refused = mountWidget({ config: {}, page: PAGE, reply: { ok: false, status: 422, body: { error: "stars must be a whole number from 1 to 5" } } });
  await refused.settle();
  const form = refused.root.one("ssg-comments-form");
  form.submit();
  await refused.settle();
  assert.deepEqual(refused.root.dispatched, []);
  assert.equal(form.one("ssg-comments-status").textContent, "stars must be a whole number from 1 to 5");

  const offline = mountWidget({ config: {}, page: PAGE, reply: "network" });
  await offline.settle();
  offline.root.one("ssg-comments-form").submit();
  await offline.settle();
  assert.equal(offline.root.one("ssg-comments-status").textContent, "Network error — please try again.");
});

test("no CustomEvent, or a throwing listener, does not break posting", async () => {
  for (const opts of [{ customEvent: false }, { throwingListener: true }]) {
    const w = mountWidget({ config: {}, page: PAGE, ...opts });
    await w.settle();
    w.root.one("ssg-comments-form").submit();
    await w.settle();
    assert.equal(w.root.one("ssg-comments-closed").textContent, "Thanks — your comment is awaiting review.");
  }
});

test("the rating strings follow the page language", async () => {
  const w = mountWidget({ config: { rating: true }, page: PAGE, lang: "pl" });
  await w.settle();
  assert.equal(w.root.one("ssg-comments-rating-label").textContent, "Twoja ocena (opcjonalnie)");
  assert.equal(stars(w.root)[0].getAttribute("aria-label"), "1 na 5");
  assert.equal(w.root.one("ssg-comment-stars").getAttribute("aria-label"), "Ocena: 4 na 5");
});

test("an empty page says so; a failed or refused GET still shows the form", async () => {
  const empty = mountWidget({ config: {}, page: { url: "/blog/recipe/", count: 0, comments: [], closed: false } });
  await empty.settle();
  assert.equal(empty.root.one("ssg-comments-empty").textContent, "No comments yet. Be the first.");
  const refused = mountWidget({ config: {}, page: undefined });
  await refused.settle();
  assert.equal(refused.root.all("ssg-comments-form").length, 1);
  const offline = mountWidget({ config: { turnstileSiteKey: "0xKEY" }, page: "network" });
  await offline.settle();
  assert.equal(offline.root.all("ssg-comments-form").length, 1);
  assert.equal(offline.head.children.length, 1, "the Turnstile script is still loaded");
});

test("a closed thread shows its comments and no form", async () => {
  const w = mountWidget({ config: {}, page: { ...PAGE, closed: true } });
  await w.settle();
  assert.equal(w.root.all("ssg-comments-form").length, 0);
  assert.equal(w.root.one("ssg-comments-closed").textContent, "Comments are closed for this post.");
});

test("Turnstile: the widget div, one script, and a reset after each post", async () => {
  const w = mountWidget({ config: { turnstileSiteKey: "0xKEY" }, page: PAGE, published: "2026-01-01" });
  await w.settle();
  assert.equal(w.requests[0].url, "/api/comments?url=%2Fblog%2Frecipe%2F&published=2026-01-01");
  assert.equal(w.root.one("cf-turnstile").getAttribute("data-sitekey"), "0xKEY");
  assert.equal(w.head.children.length, 1);
  w.root.one("ssg-comments-form").submit();
  await w.settle();
  assert.equal(w.turnstileResets.length, 1, "a reset that throws is ignored");
  const again = mountWidget({ config: { turnstileSiteKey: "0xKEY" }, page: PAGE, turnstileLoaded: true });
  await again.settle();
  assert.equal(again.head.children.length, 0, "an existing script is not added twice");
});

test("a pending comment hides the form until it shows up approved, for 14 days at most", async () => {
  const now = Date.now();
  const waiting = mountWidget({ config: {}, page: PAGE, pending: JSON.stringify({ b: "Still waiting", t: now }) });
  await waiting.settle();
  assert.equal(waiting.root.all("ssg-comments-form").length, 0);

  const approved = mountWidget({ config: {}, page: PAGE, pending: JSON.stringify({ b: "Lovely", t: now }) });
  await approved.settle();
  assert.equal(approved.root.all("ssg-comments-form").length, 1);
  assert.equal(approved.storage.size, 0);

  for (const pending of [JSON.stringify({ b: "Old", t: now - 15 * 864e5 }), "{broken"]) {
    const w = mountWidget({ config: {}, page: PAGE, pending });
    await w.settle();
    assert.equal(w.root.all("ssg-comments-form").length, 1, pending);
  }
});

test("posting remembers the comment as pending", async () => {
  const w = mountWidget({ config: {}, page: PAGE });
  await w.settle();
  const form = w.root.one("ssg-comments-form");
  form.children.find((c) => c.tagName === "TEXTAREA")!.value = "  My comment  ";
  form.submit();
  await w.settle();
  assert.equal(JSON.parse(w.storage.get("ssgc-pending:/blog/recipe/")!).b, "My comment");
});

test("bad config JSON falls back to the defaults; a loading page mounts on DOMContentLoaded", async () => {
  const w = mountWidget({ config: "{not json", page: PAGE, loading: true });
  await w.settle();
  assert.equal(w.requests.length, 0);
  w.loaded();
  await w.settle();
  assert.equal(w.requests[0].url, "/api/comments?url=%2Fblog%2Frecipe%2F");
});

test("a styled element the widget hides has a [hidden] rule, so its display cannot override hidden", () => {
  const css = readFileSync(new URL("../public/comments.css", import.meta.url), "utf8");
  for (const cls of ["ssg-reply-banner", "ssg-comments-rating"]) {
    assert.match(css, new RegExp(`\\.${cls}\\s*\\{[^}]*display:\\s*flex`), cls);
    assert.match(css, new RegExp(`\\.${cls}\\[hidden\\]\\s*\\{\\s*display:\\s*none;`), cls);
  }
});
