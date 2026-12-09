// functions/api/consent/geo.ts: the banner decision. An unresolved country
// fails safe (banner shown); CONSENT_ALWAYS and CONSENT_COUNTRIES still apply.
import { test } from "node:test";
import assert from "node:assert/strict";
import { onRequestGet } from "../functions/api/consent/geo.ts";

async function call(country: string | undefined, env: Record<string, string> = {}) {
  const request = { cf: country === undefined ? undefined : { country } } as unknown as Request;
  const res = await (onRequestGet as unknown as (c: unknown) => Promise<Response>)({ request, env });
  return (await res.json()) as { country: string; required: boolean };
}

test("an EEA country requires the banner", async () => {
  assert.deepEqual(await call("DE"), { country: "DE", required: true });
});

test("a non-EEA country does not", async () => {
  assert.deepEqual(await call("US"), { country: "US", required: false });
});

for (const [name, country] of [["empty", ""], ["missing cf", undefined], ["XX", "XX"], ["T1", "T1"]] as const) {
  test(`an unresolved country (${name}) requires the banner`, async () => {
    const out = await call(country);
    assert.equal(out.required, true);
    assert.equal(out.country, country ?? "");
  });
}

test("an unresolved country shows the banner even with CONSENT_COUNTRIES set", async () => {
  assert.equal((await call("XX", { CONSENT_COUNTRIES: "DE" })).required, true);
  assert.equal((await call("T1", { CONSENT_COUNTRIES: "DE" })).required, true);
  assert.equal((await call("", { CONSENT_COUNTRIES: "DE" })).required, true);
});

test("CONSENT_COUNTRIES replaces the default, tolerant of case and spaces", async () => {
  const env = { CONSENT_COUNTRIES: " de , fr " };
  assert.equal((await call("DE", env)).required, true);
  assert.equal((await call("FR", env)).required, true);
  assert.equal((await call("PL", env)).required, false);
});

test("CONSENT_ALWAYS requires it everywhere", async () => {
  assert.equal((await call("US", { CONSENT_ALWAYS: "1" })).required, true);
  assert.equal((await call("US", { CONSENT_ALWAYS: "1", CONSENT_COUNTRIES: "DE" })).required, true);
});
