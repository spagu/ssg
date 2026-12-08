// functions/api/consent/log.ts: the optional consent record id is validated
// and stored; an invalid one is dropped and never rejects the request.
import { test } from "node:test";
import assert from "node:assert/strict";
import { onRequestPost } from "../functions/api/consent/log.ts";

// call posts `body` with a fake KV and returns the response plus what was put.
async function call(body: unknown, raw?: string) {
  const puts: { key: string; value: Record<string, unknown> }[] = [];
  const env = {
    CONSENT_LOG: { put: async (key: string, value: string) => { puts.push({ key, value: JSON.parse(value) }); } },
  };
  const request = new Request("https://example.com/api/consent/log", {
    method: "POST", body: raw ?? JSON.stringify(body),
  });
  const res = await (onRequestPost as unknown as (c: unknown) => Promise<Response>)({ request, env });
  return { res, puts };
}

const ok = { categories: ["necessary"], version: "1" };

test("a valid id is stored on the record", async () => {
  const id = "11111111-2222-4333-8444-555555555555";
  const { res, puts } = await call({ ...ok, id });
  assert.equal(res.status, 200);
  assert.equal(puts[0].value.id, id);
  assert.deepEqual(puts[0].value.categories, ["necessary"]);
});

test("a 64-character id is accepted, 65 is dropped", async () => {
  assert.equal((await call({ ...ok, id: "a".repeat(64) })).puts[0].value.id, "a".repeat(64));
  assert.equal("id" in (await call({ ...ok, id: "a".repeat(65) })).puts[0].value, false);
});

for (const [name, id] of [
  ["a character outside [A-Za-z0-9-]", "abc_def"],
  ["markup", "<b>x</b>"],
  ["a space", "a b"],
  ["an empty string", ""],
  ["a number", 12],
  ["an object", { a: 1 }],
  ["null", null],
] as const) {
  test(`${name} drops the id but still stores the record and answers 200`, async () => {
    const { res, puts } = await call({ ...ok, id });
    assert.equal(res.status, 200);
    assert.equal(puts.length, 1);
    assert.equal("id" in puts[0].value, false);
  });
}

test("a request without an id keeps the record shape unchanged", async () => {
  const { puts } = await call(ok);
  assert.deepEqual(Object.keys(puts[0].value).sort(), ["categories", "country", "ipHash", "ts", "ua", "version"]);
});

test("two records with the same id are separate KV entries", async () => {
  const puts: { key: string; value: Record<string, unknown> }[] = [];
  const env = { CONSENT_LOG: { put: async (key: string, value: string) => { puts.push({ key, value: JSON.parse(value) }); } } };
  const post = () => (onRequestPost as unknown as (c: unknown) => Promise<Response>)({
    request: new Request("https://example.com/api/consent/log", { method: "POST", body: JSON.stringify({ ...ok, id: "same-id" }) }),
    env,
  });
  await post();
  await post();
  assert.equal(puts.length, 2);
  assert.notEqual(puts[0].key, puts[1].key);
  assert.equal(puts[0].value.id, "same-id");
  assert.equal(puts[1].value.id, "same-id");
  assert.equal(puts[0].key.includes("same-id"), false, "the key is ts + uuid; the id is a field");
});

test("invalid JSON is still a 400", async () => {
  assert.equal((await call(null, "{")).res.status, 400);
});
