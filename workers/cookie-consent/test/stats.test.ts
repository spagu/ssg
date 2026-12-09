// functions/api/consent/stats.ts: anonymous banner counts written to an
// Analytics Engine dataset. Strict input, three blobs, never an id.
import { test } from "node:test";
import assert from "node:assert/strict";
import * as stats from "../functions/api/consent/stats.ts";

interface Point { blobs: string[]; doubles: number[]; indexes: string[] }

// call posts `raw` with a fake dataset and returns the response and the points.
async function call(raw: string, opts: { binding?: boolean; country?: string } = {}) {
  const points: Point[] = [];
  const env = opts.binding === false ? {} : { CONSENT_STATS: { writeDataPoint: (p: Point) => { points.push(p); } } };
  const request = new Request("https://example.com/api/consent/stats", { method: "POST", body: raw });
  if (opts.country !== undefined) Object.defineProperty(request, "cf", { value: { country: opts.country } });
  const res = await (stats.onRequestPost as unknown as (c: unknown) => Promise<Response>)({ request, env });
  return { res, points };
}

const body = (event: unknown, version: unknown = "1") => JSON.stringify({ event, version });

for (const event of ["shown", "accept_all", "reject_all", "custom", "reopened"]) {
  test(`${event} writes one data point and answers 204`, async () => {
    const { res, points } = await call(body(event, "2.1"));
    assert.equal(res.status, 204);
    assert.equal(res.headers.get("cache-control"), "no-store");
    assert.deepEqual(points, [{ blobs: [event, "2.1", ""], doubles: [1], indexes: [event] }]);
  });
}

test("the country comes from the edge", async () => {
  const { points } = await call(body("shown"), { country: "DE" });
  assert.deepEqual(points[0].blobs, ["shown", "1", "DE"]);
});

test("only the three blobs, one double and one index are stored", async () => {
  const raw = JSON.stringify({ event: "custom", version: "1", id: "abc", categories: ["analytics"], ua: "x" });
  const { points } = await call(raw, { country: "FR" });
  assert.deepEqual(Object.keys(points[0]).sort(), ["blobs", "doubles", "indexes"]);
  assert.equal(points[0].blobs.length, 3);
  assert.equal(JSON.stringify(points[0]).includes("abc"), false);
  assert.equal(JSON.stringify(points[0]).includes("analytics"), false);
});

for (const [name, event] of [
  ["an unknown name", "click"], ["a number", 1], ["null", null], ["an empty string", ""], ["different case", "Shown"],
] as const) {
  test(`${name} as event is a 400 and stores nothing`, async () => {
    const { res, points } = await call(body(event));
    assert.equal(res.status, 400);
    assert.equal(res.headers.get("cache-control"), "no-store");
    assert.equal(points.length, 0);
  });
}

test("a missing event is a 400", async () => {
  assert.equal((await call(JSON.stringify({ version: "1" }))).res.status, 400);
});

for (const [name, version] of [
  ["33 characters", "a".repeat(33)], ["a space", "1 2"], ["markup", "<b>"], ["a number", 3], ["null", null], ["empty", ""],
] as const) {
  test(`a bad version (${name}) is stored as "" and still counted`, async () => {
    const { res, points } = await call(body("shown", version));
    assert.equal(res.status, 204);
    assert.equal(points[0].blobs[1], "");
  });
}

test("a 32-character version is kept", async () => {
  const v = "a".repeat(32);
  assert.equal((await call(body("shown", v))).points[0].blobs[1], v);
});

test("a missing version is stored as an empty string", async () => {
  assert.equal((await call(JSON.stringify({ event: "shown" }))).points[0].blobs[1], "");
});

for (const [name, raw] of [["not JSON", "{"], ["an empty body", ""]] as const) {
  test(`${name} is a 400`, async () => {
    const { res, points } = await call(raw);
    assert.equal(res.status, 400);
    assert.equal(points.length, 0);
  });
}

for (const [name, raw] of [["an array", "[]"], ["null", "null"], ["a string", '"shown"'], ["a number", "5"]] as const) {
  test(`${name} instead of an object is a 400`, async () => {
    assert.equal((await call(raw)).res.status, 400);
  });
}

test("a body over 512 bytes is a 413 before parsing", async () => {
  const { res, points } = await call("x".repeat(513));
  assert.equal(res.status, 413);
  assert.equal(res.headers.get("cache-control"), "no-store");
  assert.equal(points.length, 0);
});

test("the cap counts bytes, not characters", async () => {
  assert.equal((await call("é".repeat(300))).res.status, 413);
});

test("a body of exactly 512 bytes is parsed", async () => {
  const pad = " ".repeat(512 - body("shown").length);
  const { res } = await call(body("shown") + pad);
  assert.equal(res.status, 204);
});

test("without the binding the endpoint answers 204 and stores nothing", async () => {
  const { res } = await call(body("shown"), { binding: false });
  assert.equal(res.status, 204);
  assert.equal(res.headers.get("cache-control"), "no-store");
});

test("without the binding a bad request is still rejected", async () => {
  assert.equal((await call("{", { binding: false })).res.status, 400);
});

test("only POST is exported, as in log.ts", () => {
  assert.deepEqual(Object.keys(stats), ["onRequestPost"]);
});
