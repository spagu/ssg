// Declared cookies and storage keys: removal when a category is not granted,
// and the [data-cookie-table] policy table rendered from the same lists.
import { test } from "node:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import assert from "node:assert/strict";
import { FakeEl, harness } from "./consent-harness.ts";

const categories = [
  { id: "necessary", required: true, cookies: [{ name: "session" }] },
  {
    id: "analytics",
    cookies: [
      { name: "_ga*", provider: "Example Analytics", purpose: "Counts visits", duration: "2 years" },
      { name: "_gid" },
      { name: "legacy_stat", path: "/shop", domain: "stats.example.com" },
    ],
    storage: ["stat:*", "statKey"],
  },
  { id: "marketing", cookies: [{ name: "_ad" }], storage: ["adKey"] },
];
const base = { geoMode: "always", categories };
const names = (ws: { name: string }[]) => [...new Set(ws.map((w) => w.name))].sort();

test("a stored necessary-only choice expires the declared cookies of the other categories", async () => {
  const h = await harness({
    config: base, stored: { c: ["necessary"] },
    cookies: ["_ga_ABC=1", "_gid=2", "_ad=3", "session=4", "foreign=5"],
  });
  assert.deepEqual(names(h.writes), ["_ad", "_ga_ABC", "_gid"]);
  assert.ok(h.jar.has("session") && h.jar.has("foreign") && h.jar.has("ssg_consent"));
});

test("wildcard and exact entries: only matching names are touched", async () => {
  const h = await harness({
    config: base, stored: { c: ["necessary"] }, cookies: ["_ga=1", "_gat=2", "_gid=3", "_gidx=4", "ga_=5"],
  });
  assert.deepEqual(names(h.writes), ["_ga", "_gat", "_gid"]);
  assert.ok(h.jar.has("_gidx") && h.jar.has("ga_"));
});

test("each cookie is expired on host-only, host and every parent domain, path /", async () => {
  const h = await harness({
    config: base, stored: { c: ["necessary"] }, cookies: ["_gid=1"], hostname: "a.www.example.com",
  });
  const got = h.writes.filter((w) => w.name === "_gid").map((w) => `${w.path}|${w.domain}`);
  assert.deepEqual(got, ["/|", "/|a.www.example.com", "/|.www.example.com", "/|.example.com"]);
  assert.ok(h.writes.every((w) => w.expired));
});

test("the entry's own domain and path are added", async () => {
  const h = await harness({
    config: base, stored: { c: ["necessary"] }, cookies: ["legacy_stat=1"], hostname: "www.example.com",
  });
  const got = h.writes.map((w) => `${w.path}|${w.domain}`);
  assert.ok(got.includes("/shop|stats.example.com"));
  assert.ok(got.includes("/|stats.example.com"));
  assert.ok(got.includes("/shop|.example.com"));
});

test("a single-label host and an IP address have no parent domains", async () => {
  for (const hostname of ["localhost", "127.0.0.1"]) {
    const h = await harness({ config: base, stored: { c: ["necessary"] }, cookies: ["_gid=1"], hostname });
    assert.deepEqual(h.writes.map((w) => w.domain), ["", hostname]);
  }
});

test("a granted category keeps its cookies; a name shared with a granted category is protected", async () => {
  const shared = [
    { id: "necessary", required: true },
    { id: "analytics", cookies: [{ name: "uid" }, { name: "_ga*" }] },
    { id: "marketing", cookies: [{ name: "uid" }, { name: "_ad" }] },
  ];
  const h = await harness({
    config: { geoMode: "always", categories: shared }, stored: { c: ["necessary", "analytics"] },
    cookies: ["uid=1", "_ga_X=2", "_ad=3"],
  });
  assert.deepEqual(names(h.writes), ["_ad"]);
  assert.ok(h.jar.has("uid") && h.jar.has("_ga_X"));
});

test("a required category is never cleaned, even if listed twice", async () => {
  const cats = [
    { id: "necessary", required: true, cookies: [{ name: "keep" }] },
    { id: "analytics", cookies: [{ name: "keep" }] },
  ];
  const h = await harness({
    config: { geoMode: "always", categories: cats }, stored: { c: ["necessary"] }, cookies: ["keep=1"],
  });
  assert.equal(h.writes.length, 0);
});

test("the banner's own cookie is never removed, even when declared", async () => {
  const cats = [{ id: "necessary", required: true }, { id: "analytics", cookies: [{ name: "ssg_*" }] }];
  const h = await harness({
    config: { geoMode: "always", categories: cats }, stored: { c: ["necessary"] }, cookies: ["ssg_other=1"],
  });
  assert.deepEqual(names(h.writes), ["ssg_other"]);
  assert.ok(h.jar.has("ssg_consent"));
});

test("a bare * pattern matches nothing", async () => {
  const cats = [{ id: "necessary", required: true }, { id: "analytics", cookies: [{ name: "*" }], storage: ["*"] }];
  const h = await harness({
    config: { geoMode: "always", categories: cats }, stored: { c: ["necessary"] },
    cookies: ["a=1"], local: { x: "1" },
  });
  assert.equal(h.writes.length, 0);
  assert.equal(h.local.length, 1);
});

test("storage keys: exact and prefix removed from both stores, others and granted ones kept", async () => {
  const h = await harness({
    config: base, stored: { c: ["necessary"] },
    local: { "stat:a": "1", statKey: "1", adKey: "1", other: "1" },
    session: { "stat:b": "1", other: "1" },
  });
  assert.deepEqual(Object.keys(h.local.data), ["other"]);
  assert.deepEqual(Object.keys(h.session.data), ["other"]);
});

test("storage of a granted category is kept", async () => {
  const h = await harness({
    config: base, stored: { c: ["necessary", "analytics"] }, local: { statKey: "1", adKey: "1" },
  });
  assert.deepEqual(Object.keys(h.local.data), ["statKey"]);
});

test("blocked storage access does not throw and cookies are still handled", async () => {
  const h = await harness({
    config: base, stored: { c: ["necessary"] }, storageThrows: true, cookies: ["_gid=1"],
  });
  assert.deepEqual(names(h.writes), ["_gid"]);
});

test("every shipped language has the table headers and the GPC note", () => {
  const src = readFileSync(join(import.meta.dirname, "..", "public", "cookie-consent.js"), "utf8");
  for (const key of ["colName", "colProvider", "colPurpose", "colDuration", "gpcNote"]) {
    assert.equal(src.split(key + ":").length - 1, 5, key);
  }
});

test("an explicit reject removes declared cookies; accept all removes none", async () => {
  const reject = await harness({ config: base, cookies: ["_gid=1", "_ad=2", "session=3"] });
  assert.equal(reject.writes.length, 0, "nothing is removed before a choice");
  reject.click("reject");
  assert.deepEqual(names(reject.writes.filter((w) => w.expired)), ["_ad", "_gid"]);
  assert.ok(reject.jar.has("session"));

  const accept = await harness({ config: base, cookies: ["_gid=1", "_ad=2"] });
  accept.click("accept");
  assert.equal(accept.writes.filter((w) => w.expired).length, 0);
});

test("withdrawing a granted category on a later choice removes its cookies", async () => {
  const h = await harness({
    config: base, stored: { c: ["necessary", "analytics"] }, cookies: ["_ga_1=1"],
  });
  assert.equal(h.writes.length, 0);
  (h.window.ssgConsent as { open(): void }).open();
  h.click("reject");
  assert.deepEqual(names(h.writes.filter((w) => w.expired)), ["_ga_1"]);
});

test("without declared cookies or storage nothing is written on load or choice", async () => {
  const h = await harness({
    config: { geoMode: "always", categories: [{ id: "necessary", required: true }, { id: "analytics" }] },
    stored: { c: ["necessary"] }, cookies: ["_ga=1"],
  });
  assert.equal(h.writes.length, 0);
});

// ── policy table ─────────────────────────────────────────────────────────

test("renders one captioned table per category that has cookies, with scoped headers", async () => {
  const host = new FakeEl("div");
  await harness({ config: base, hosts: [host] });
  const tables = host.all("table");
  assert.equal(tables.length, 3);
  assert.deepEqual(tables.map((t) => t.all("caption")[0].textContent), [
    "Strictly necessary", "Analytics", "Marketing",
  ]);
  const heads = tables[1].all("th");
  assert.deepEqual(heads.map((h) => h.textContent), ["Name", "Provider", "Purpose", "Duration"]);
  assert.ok(heads.every((h) => h.attrs.scope === "col"));
  const first = tables[1].all("tbody")[0].children[0].all("td").map((c) => c.textContent);
  assert.deepEqual(first, ["_ga*", "Example Analytics", "Counts visits", "2 years"]);
  const second = tables[1].all("tbody")[0].children[1].all("td").map((c) => c.textContent);
  assert.deepEqual(second, ["_gid", "—", "—", "—"]);
});

test("categories without cookies get no table; rendering again replaces the content", async () => {
  const host = new FakeEl("div");
  host.appendChild(new FakeEl("p"));
  const cats = [{ id: "necessary", required: true }, { id: "analytics", cookies: [{ name: "a" }] }];
  await harness({ config: { geoMode: "always", categories: cats }, hosts: [host] });
  assert.equal(host.all("table").length, 1);
  assert.equal(host.all("p").length, 0);
});

test("hostile config values stay text: never parsed as markup", async () => {
  const host = new FakeEl("div");
  const evil = '<img src=x onerror="alert(1)"><script>x</script>';
  const cats = [{ id: "analytics", cookies: [{ name: evil, provider: evil, purpose: evil, duration: evil }] }];
  await harness({ config: { geoMode: "always", categories: cats }, hosts: [host] });
  assert.equal(host.all("img").length + host.all("script").length, 0);
  assert.equal(host.all("td")[0].textContent, evil);
  assert.equal(host.all("td")[2].textContent, evil);
  assert.ok(!host.all("td").some((td) => td.innerHTML !== ""), "innerHTML is never used");
});

test("table headers are translated and the page without the element is untouched", async () => {
  const none = await harness({ config: base, hosts: [] });
  assert.equal(none.writes.length, 0);
  const host = new FakeEl("div");
  const i18n = { en: { colName: "Cookie" } };
  await harness({ config: { ...base, i18n }, hosts: [host] });
  assert.equal(host.all("th")[0].textContent, "Cookie");
});
