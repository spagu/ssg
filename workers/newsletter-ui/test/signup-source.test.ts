// #494: the panel asks the `newsletter` template on the site for the sign-up
// path, with the key both share; every way that can fail is an answer saying
// what to set or deploy.
import { test } from "node:test";
import assert from "node:assert/strict";
import { PREVIEW_PATH, loadSignupPreview } from "../src/signup-source.ts";
import { KEY, PREVIEW, SITE, sitePreview } from "./signup-fixtures.ts";

const env = (over: Record<string, unknown> = {}) => ({ NEWSLETTER_SITE_URL: SITE, NEWSLETTER_PREVIEW_KEY: KEY, ...over }) as never;
const answer = async (r: unknown) => {
  assert.ok(r instanceof Response, "an error answer");
  return { status: r.status, body: await r.json() };
};
const always = (res: () => Response) => (async () => res()) as typeof fetch;

test("source: asks the site's preview path with the key, and passes the answer on", async () => {
  const site = sitePreview();
  const got = await loadSignupPreview(env(), "pl", site.fetchFn);
  assert.deepEqual(got, PREVIEW);
  assert.deepEqual(site.calls, [{ url: `${SITE}${PREVIEW_PATH}?lang=pl`, auth: `Bearer ${KEY}` }]);
});

test("source: no site URL, no key or a short one are configuration answers, without a request", async () => {
  const site = sitePreview();
  const noSite = await answer(await loadSignupPreview(env({ NEWSLETTER_SITE_URL: undefined }), "en", site.fetchFn));
  assert.deepEqual([noSite.status, noSite.body.error], [503, "no_site_url"]);
  for (const key of [undefined, "short"]) {
    const r = await answer(await loadSignupPreview(env({ NEWSLETTER_PREVIEW_KEY: key }), "en", site.fetchFn));
    assert.deepEqual([r.status, r.body.error], [503, "no_preview_key"]);
    assert.match(r.body.detail, /at least 32 characters/);
  }
  assert.equal(site.calls.length, 0);
});

test("source: what the site answers instead of a preview is named", async () => {
  const cases: [Response | Error, number, string, RegExp][] = [
    [new Response("nope", { status: 404 }), 502, "preview_missing", /ssg 1\.9\.22 or later/],
    [Response.json({ error: "unauthorized" }, { status: 401 }), 502, "preview_key_mismatch", /the same value/],
    [Response.json({ error: "preview_key_too_short", detail: "NEWSLETTER_PREVIEW_KEY must be at least 32 characters" }, { status: 503 }), 502, "preview_failed", /answered 503 .*: NEWSLETTER_PREVIEW_KEY must be/],
    [new Response("<html>oops</html>", { status: 500 }), 502, "preview_failed", /answered 500 at \/api\/newsletter\/preview$/],
    [new Response("<html>not json</html>", { status: 200 }), 502, "preview_failed", /is not a preview/],
    [Response.json({ steps: "no" }), 502, "preview_failed", /is not a preview/],
    [new Error("connection refused"), 502, "site_unreachable", /connection refused/],
  ];
  for (const [res, status, error, detail] of cases) {
    const fetchFn = (async () => {
      if (res instanceof Error) throw res;
      return res;
    }) as typeof fetch;
    const r = await answer(await loadSignupPreview(env(), "en", fetchFn));
    assert.deepEqual([r.status, r.body.error], [status, error], error);
    assert.match(r.body.detail, detail, error);
  }
  const thrown = await answer(await loadSignupPreview(env(), "en", (async () => Promise.reject("plain")) as typeof fetch));
  assert.match(thrown.body.detail, /: plain$/);
});

test("source: a language the template does not speak is its own 400, passed on", async () => {
  const body = { error: "invalid_language", detail: "lang must be one of en, pl" };
  const r = await answer(await loadSignupPreview(env(), "xx", always(() => Response.json(body, { status: 400 }))));
  assert.deepEqual(r, { status: 400, body });
});
