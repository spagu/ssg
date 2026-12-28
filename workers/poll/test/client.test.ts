// public/poll.js on a fake page. Run from the repository root:
//   node --import ./workers/poll/test/resolve.mjs --test 'workers/poll/test/*.test.ts'
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { ANSWERS, page, settle } from "./client-harness.ts";
import { text } from "./fake-dom.ts";

const OPEN = { status: 200, body: { id: "ep-91", open: true, total: 0, counts: [0, 0, 0] } };
const AFTER = { status: 200, body: { id: "ep-91", open: true, total: 3, counts: [1, 2, 0] } };

const results = (p: ReturnType<typeof page>) => p.section.querySelector("[data-poll-results]")!;
const status = (p: ReturnType<typeof page>) => p.section.querySelector("[data-poll-status]")!.textContent;
const total = (p: ReturnType<typeof page>) => p.section.querySelector("[data-poll-total]")!;
const button = (p: ReturnType<typeof page>) => p.section.querySelector("[data-poll-submit]")!;

// vote picks an answer, submits and solves the challenge.
async function vote(p: ReturnType<typeof page>, choice = 1) {
  p.inputs[choice].checked = true;
  p.submit();
  await settle();
  if (p.head.children.length && !p.window.turnstile) p.loadScript();
  await settle();
  p.ts.rendered.at(-1)!.opts.callback("tok");
  await settle();
}

test("an open poll the browser has not answered: the form, enabled, in the page's language", async () => {
  const p = page({ lang: "pl", get: OPEN });
  await settle();
  assert.equal(p.fetches[0].url, "/api/poll?id=ep-91");
  assert.equal(button(p).disabled, false);
  assert.equal(button(p).textContent, "Głosuj");
  assert.equal(p.section.querySelector("legend")!.textContent, "Wybierz jedną odpowiedź");
  assert.equal(p.link.textContent, "Odpowiedz na ankietę ↓");
  assert.equal(p.form.hidden, false);
  assert.equal(results(p).hidden, true);
});

test("?o=2 pre-selects the second answer and sends nothing", async () => {
  const p = page({ search: "?o=2", get: OPEN });
  await settle();
  assert.deepEqual(p.inputs.map((i) => i.checked), [false, true, false]);
  assert.equal(p.fetches.length, 1);
  for (const search of ["?o=9", "?o=0", "?o=x"]) {
    const q = page({ search, get: OPEN });
    assert.ok(q.inputs.every((i) => !i.checked), search);
  }
});

test("submitting without an answer asks for one", async () => {
  const p = page({ get: OPEN });
  await settle();
  p.submit();
  assert.equal(status(p), "Choose an answer first.");
  assert.equal(p.fetches.length, 1);
});

test("a vote: Turnstile loaded on first use, one POST, the result with whole percentages", async () => {
  const p = page({ get: OPEN, posts: [AFTER], search: "?utm_source=newsletter" });
  await settle();
  p.focus();
  assert.equal(p.head.children.length, 1, "the script is added on first use of the form");
  assert.equal((p.head.children[0] as any).src, "https://challenges.cloudflare.com/turnstile/v0/api.js");
  await vote(p, 1);
  assert.equal(p.ts.rendered.length, 1);
  assert.equal(p.ts.rendered[0].opts.sitekey, "0xPOLL");
  const post = p.fetches[1];
  assert.equal(post.url, "/api/poll");
  assert.deepEqual(JSON.parse(post.init.body), { id: "ep-91", choice: 1, token: "tok", source: "newsletter" });
  assert.equal(p.form.hidden, true);
  assert.equal(results(p).hidden, false);
  const rows = results(p).children.map(text);
  assert.deepEqual(rows, [`${ANSWERS[0]} 33%`, `${ANSWERS[1]} (your answer) 67%`, `${ANSWERS[2]} 0%`]);
  assert.equal(results(p).children[1].className, "ssg-poll-row is-mine");
  assert.equal(results(p).children[1].children[2].children[0].style.width, "67%");
  assert.equal(total(p).textContent, "3 votes");
  assert.match(status(p), /^Thank you for voting\. Results: Lower transport costs 33%, Warehouse automation 67%/);
  assert.equal(p.stored["ssg-poll:ep-91"], "1");
  assert.deepEqual(p.events, [{ type: "ssg:poll", detail: { ok: true, id: "ep-91", choice: 1 }, bubbles: true }]);
  assert.equal(p.link.textContent, "See the poll results");
  assert.deepEqual(p.ts.resets, ["w1"]);
});

test("a browser that has voted sees the result, its answer marked in words", async () => {
  const p = page({ lang: "de", get: AFTER, stored: { "ssg-poll:ep-91": "0" } });
  await settle();
  assert.equal(p.form.hidden, true);
  assert.equal(text(results(p).children[0]), `${ANSWERS[0]} (Ihre Antwort) 33%`);
  assert.equal(total(p).textContent, "3 Stimmen");
  assert.equal(p.link.textContent, "Ergebnis der Umfrage ansehen");
  assert.equal(status(p), "", "nothing is announced on load");
});

test("a closed poll shows the final result without a form", async () => {
  const p = page({ lang: "pl", get: { status: 200, body: { id: "ep-91", open: false, total: 5, counts: [1, 2, 2] } } });
  await settle();
  assert.equal(p.form.hidden, true);
  assert.equal(total(p).textContent, "Ankieta jest zamknięta. 5 głosów");
  // Largest remainder: 20 + 40 + 40.
  assert.deepEqual(results(p).children.map((r) => r.children[1].textContent), ["20%", "40%", "40%"]);
});

test("a poll that closed while the page was open: 409 shows the final counts", async () => {
  const closed = { status: 409, body: { error: "closed", id: "ep-91", open: false, total: 3, counts: [1, 1, 1] } };
  const p = page({ get: OPEN, posts: [closed], turnstile: "loaded" });
  await settle();
  await vote(p, 2);
  assert.equal(p.form.hidden, true);
  assert.match(status(p), /^This poll is closed\. Results: /);
  // 33.3 each: the spare point goes to the first answer.
  assert.deepEqual(results(p).children.map((r) => r.children[1].textContent), ["34%", "33%", "33%"]);
  assert.deepEqual(p.events[0].detail, { ok: false, id: "ep-91", status: 409, error: "closed" });
  assert.equal(p.stored["ssg-poll:ep-91"], undefined);
});

test("errors keep the form, say what happened and let the visitor try again", async () => {
  const cases: [unknown, string, string][] = [
    [{ status: 403, body: { error: "captcha_failed" } }, "The anti-spam check did not pass. Please try again.", "captcha_failed"],
    [{ status: 429 }, "Too many attempts. Please wait a minute and try again.", "error"],
    [{ status: 404, body: { error: "unknown_poll" } }, "This poll is not available.", "unknown_poll"],
    [{ status: 500, body: {} }, "Something went wrong. Please try again later.", "error"],
    ["network", "Something went wrong. Please try again later.", "network"],
  ];
  for (const [reply, message, code] of cases) {
    const p = page({ get: OPEN, posts: [reply as never], turnstile: "loaded" });
    await settle();
    await vote(p);
    assert.equal(status(p), message);
    assert.equal(button(p).disabled, false);
    assert.equal(p.form.hidden, false);
    assert.equal(p.events[0].detail.error, code);
  }
});

test("a second try waits for a fresh token, then uses it", async () => {
  const p = page({ get: OPEN, posts: [{ status: 403, body: { error: "captcha_failed" } }, AFTER], turnstile: "loaded" });
  await settle();
  await vote(p);
  p.ts.rendered[0].opts["expired-callback"]();
  p.submit();
  await settle();
  assert.equal(p.fetches.length, 2, "no POST without a token");
  p.ts.rendered[0].opts.callback("tok2");
  await settle();
  assert.equal(JSON.parse(p.fetches[2].init.body).token, "tok2");
  p.ts.rendered[0].opts.callback("tok3"); // a token with no vote waiting is kept …
  p.form.hidden = false;
  p.submit(); // … and used by the next submit at once
  await settle();
  assert.equal(JSON.parse(p.fetches[3].init.body).token, "tok3");
  assert.equal(p.ts.rendered.length, 1, "one widget for the page's lifetime");
});

test("Turnstile already on the page is reused: the newsletter's script and site key", async () => {
  const p = page({ get: OPEN, posts: [AFTER], turnstile: "tag", sitekey: null, widgetKey: "0xNEWSLETTER" });
  await settle();
  p.inputs[0].checked = true;
  p.submit();
  assert.equal(p.head.children.length, 1, "no second script");
  p.loadScript();
  await settle();
  assert.equal(p.ts.rendered[0].opts.sitekey, "0xNEWSLETTER");
  assert.equal(p.ts.rendered[0].opts.language, "en");
});

test("the site key from the config, when the section and the page have none", async () => {
  const p = page({ get: OPEN, turnstile: "loaded", sitekey: null, config: '{"sitekey":"0xCFG","endpoint":"/x/poll"}' });
  await settle();
  p.focus();
  await settle();
  assert.equal(p.ts.rendered[0].opts.sitekey, "0xCFG");
  assert.equal(p.fetches[0].url, "/x/poll?id=ep-91");
  const none = page({ get: OPEN, turnstile: "loaded", sitekey: null });
  none.focus();
  await settle();
  assert.equal(none.ts.rendered[0].opts.sitekey, "");
});

test("Turnstile that cannot load or fails its challenge ends the vote with a message", async () => {
  const p = page({ get: OPEN });
  await settle();
  p.inputs[0].checked = true;
  p.submit();
  p.loadScript(false);
  await settle();
  assert.equal(status(p), "The anti-spam check did not pass. Please try again.");
  assert.equal(button(p).disabled, false);
  p.submit(); // a later try loads the script again
  assert.equal(p.head.children.length, 2);
  p.loadScript();
  await settle();
  p.ts.rendered[0].opts["error-callback"]();
  assert.equal(status(p), "The anti-spam check did not pass. Please try again.");
  p.ts.rendered[0].opts["error-callback"](); // nothing pending: nothing to say twice
  assert.equal(p.events.length, 2);
  const loaded = page({ get: OPEN });
  loaded.focus();
  const s = loaded.head.children[0];
  for (const fn of s.listeners.load) fn({}); // a load event without window.turnstile
  await settle();
  assert.equal(loaded.ts.rendered.length, 0);
});

test("a failed state request leaves the form usable", async () => {
  for (const get of ["network", { status: 503, body: { error: "not_configured" } }] as const) {
    const p = page({ get });
    await settle();
    assert.equal(button(p).disabled, false);
    assert.equal(p.form.hidden, false);
  }
});

test("config: invalid JSON is ignored with a warning; i18n overrides; unknown languages fall back", async () => {
  const bad = page({ get: OPEN, config: "{" });
  assert.equal(bad.warnings.length, 1);
  const own = page({ lang: "pl", get: OPEN, config: '{"i18n":{"pl":{"vote":"Wyślij"}}}' });
  assert.equal(button(own).textContent, "Wyślij");
  const xx = page({ lang: "xx", get: OPEN, config: '{"i18n":{"xx":{"vote":"Xote"}}}' });
  assert.equal(button(xx).textContent, "Xote");
  const fallback = page({ lang: "it", get: OPEN, config: '{"defaultLang":"fr"}' });
  assert.equal(button(fallback).textContent, "Voter");
  const empty = page({ lang: "", get: OPEN, config: "" });
  assert.equal(button(empty).textContent, "Vote");
});

test("without Intl, CustomEvent or storage the poll still works", async () => {
  const p = page({ get: OPEN, posts: [{ status: 200, body: { id: "ep-91", open: true, total: 1, counts: [1, 0, 0] } }], turnstile: "loaded", intl: false, customEvent: false, storageThrows: true });
  await settle();
  await vote(p, 0);
  assert.equal(total(p).textContent, "1 votes");
  assert.equal(p.events.length, 0);
  assert.equal(p.form.hidden, true);
});

test("a throwing ssg:poll listener cannot break the poll", async () => {
  const p = page({ get: OPEN, posts: [AFTER], turnstile: "loaded" });
  p.section.dispatchEvent = () => {
    throw new Error("listener");
  };
  await settle();
  await vote(p);
  assert.equal(p.form.hidden, true);
});

test("a widget reset that throws is ignored", async () => {
  const p = page({ get: OPEN, posts: [AFTER], turnstile: "loaded" });
  p.ts.reset = () => {
    throw new Error("no widget");
  };
  await settle();
  await vote(p);
  assert.equal(p.form.hidden, true);
});

test("no votes yet: every answer 0%; a stored answer with fewer counts than answers", async () => {
  const p = page({ get: { status: 200, body: { id: "ep-91", open: false, total: 0, counts: [0, 0] } } });
  await settle();
  assert.deepEqual(results(p).children.map(text), [`${ANSWERS[0]} 0%`, `${ANSWERS[1]} 0%`]);
});

test("a page still loading is enhanced on DOMContentLoaded", async () => {
  const p = page({ get: OPEN, loading: true });
  assert.equal(p.fetches.length, 0);
  p.ready();
  await settle();
  assert.equal(p.fetches.length, 1);
});

test("the partials carry every hook the script looks for", () => {
  const dir = join(import.meta.dirname, "..", "partials");
  const poll = readFileSync(join(dir, "poll.html"), "utf8");
  for (const hook of ["data-ssg-poll=", 'id="poll"', "data-poll-form", "data-poll-captcha", "data-poll-submit", 'name="choice"', "data-poll-answer", "data-poll-results", "data-poll-total", 'data-poll-status role="status" aria-live="polite"', "<fieldset>", "<legend", "<noscript>", '{{define "poll"}}']) {
    assert.ok(poll.includes(hook), `poll.html: ${hook}`);
  }
  const strip = readFileSync(join(dir, "poll-strip.html"), "utf8");
  for (const hook of ["data-ssg-poll-strip=", 'href="#poll"', 'data-poll-msg="stripAnswer"', '{{define "poll-strip"}}']) {
    assert.ok(strip.includes(hook), `poll-strip.html: ${hook}`);
  }
});

test("an override without the plural form a count needs uses its `other` form", async () => {
  const p = page({ get: { status: 200, body: { id: "ep-91", open: false, total: 1, counts: [1, 0, 0] } }, config: '{"i18n":{"en":{"votes":{"other":"votes: {n}"}}}}' });
  await settle();
  assert.equal(total(p).textContent, "This poll is closed. votes: 1");
});
