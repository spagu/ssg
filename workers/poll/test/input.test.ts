// Body limits and field rules of the poll endpoint. Run from the repository root:
//   node --import ./workers/poll/test/resolve.mjs --test 'workers/poll/test/*.test.ts'
import { test } from "node:test";
import assert from "node:assert/strict";
import { MAX_BODY, isChoice, isPollId, readJSON, readVote } from "../functions/api/poll/_input.ts";

const json = { "content-type": "application/json" };

test("readJSON: an object within the limit", async () => {
  const r = new Request("https://example.com/", { method: "POST", headers: json, body: '{"id":"a"}' });
  assert.deepEqual(await readJSON(r), { id: "a" });
});

test("readJSON: a declared length over the limit is refused before reading", async () => {
  const r = new Request("https://example.com/", { method: "POST", headers: { ...json, "content-length": String(MAX_BODY + 1) }, body: "{}" });
  assert.equal(await readJSON(r), null);
});

test("readJSON: a streamed body over the limit is refused while reading", async () => {
  const chunk = new TextEncoder().encode(" ".repeat(1000));
  let sent = 0;
  const body = new ReadableStream({
    pull(c) {
      if (sent++ < 10) c.enqueue(chunk);
      else c.close();
    },
  });
  const r = new Request("https://example.com/", { method: "POST", headers: json, body, duplex: "half" } as RequestInit);
  assert.equal(await readJSON(r), null);
  assert.ok(sent < 10, "reading stopped at the limit");
});

test("readJSON: a body in several chunks is joined", async () => {
  const parts = ['{"id":', '"poll-1"}'].map((s) => new TextEncoder().encode(s));
  const body = new ReadableStream({
    pull(c) {
      const next = parts.shift();
      if (next) c.enqueue(next);
      else c.close();
    },
  });
  const r = new Request("https://example.com/", { method: "POST", headers: json, body, duplex: "half" } as RequestInit);
  assert.deepEqual(await readJSON(r), { id: "poll-1" });
});

test("readJSON: no body, not JSON or not an object", async () => {
  assert.equal(await readJSON(new Request("https://example.com/", { headers: json })), null);
  assert.equal(await readJSON(new Request("https://example.com/")), null);
  assert.equal(await readJSON(new Request("https://example.com/", { method: "POST", body: "{}" })), null);
  for (const body of ["[]", "1", "null", "{"]) {
    assert.equal(await readJSON(new Request("https://example.com/", { method: "POST", headers: json, body })), null, body);
  }
});

test("isPollId: letters, digits, - and _, up to 64", () => {
  for (const ok of ["a", "2026-12-episode-91", "Q_1", "x".repeat(64)]) assert.ok(isPollId(ok), ok);
  for (const bad of ["", "-a", "a b", "a/b", "ä", "x".repeat(65), 1, null]) assert.ok(!isPollId(bad), String(bad));
});

test("readVote: the fields of a vote, the token capped, a bad source dropped", () => {
  assert.deepEqual(readVote({ id: "a", choice: 2, token: " t ", source: "news_letter-1" }), { id: "a", choice: 2, token: "t", source: "news_letter-1" });
  assert.equal(readVote({ id: "a", choice: 0, token: "x".repeat(3000) })?.token.length, 2048);
  assert.deepEqual(readVote({ id: "a", source: "a b" }), { id: "a", choice: undefined, token: "", source: null });
  assert.equal(readVote({ choice: 1 }), null);
  assert.equal(readVote({ id: 5 }), null);
});

test("isChoice: a whole number below the number of answers", () => {
  assert.ok(isChoice(0, 2) && isChoice(1, 2));
  for (const bad of [2, -1, 0.5, "0", null, Number.NaN]) assert.ok(!isChoice(bad, 2), String(bad));
});
