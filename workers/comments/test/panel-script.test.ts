// public/comments-admin.js in a fake DOM: the three admin modes, the list
// (with a comment's stars, #533), the actions, the import and the sign-in
// paths. Run from the repository root:
//   node --import ./workers/comments/test/resolve.mjs --test 'workers/comments/test/*.test.ts'
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { Script, createContext } from "node:vm";
import { fileURLToPath } from "node:url";
import { FakeElement } from "./widget-dom.ts";

const SOURCE = new URL("../public/comments-admin.js", import.meta.url);
const IDS = ["who", "who-name", "notice", "login", "pw", "login-msg", "panel", "list", "import", "import-status", "import-file", "import-json", "import-run", "import-msg"];

// PanelElement adds what the panel uses beyond the widget's needs.
class PanelElement extends FakeElement {
  href = "";
  files: { text: () => Promise<string> }[] | null = null;
  removed = false;
  // The password's <label> and the form's button, made when first asked for.
  private kin = new Map<string, PanelElement>();
  get label() { return this.relative("label"); }
  get button() { return this.relative("button"); }
  private relative(tag: string) {
    if (!this.kin.has(tag)) this.kin.set(tag, new PanelElement(tag));
    return this.kin.get(tag)!;
  }
  remove() { this.removed = true; }
  closest() { return this.label; }
  override querySelector() { return this.button as never; }
}

type Answer = { status: number; body?: unknown } | "network";
type Route = (url: string, init: { method?: string; body?: string; headers?: Record<string, string> }) => Answer;

// openPanel runs the script with fetch answered by route, and returns the
// elements, the requests and the page's navigation.
function openPanel(route: Route) {
  const els = Object.fromEntries(IDS.map((id) => [id, new PanelElement(id === "login" ? "form" : "div")]));
  els.login.hidden = false;
  els.panel.hidden = true;
  const tabs = ["pending", "approved", "spam"].map((s) => { const b = new PanelElement("button"); b.setAttribute("data-status", s); return b; });
  const requests: { url: string; method: string; body?: string; headers?: Record<string, string> }[] = [];
  const assigned: string[] = [];
  const fetch = (url: string, init: { method?: string; body?: string; headers?: Record<string, string> } = {}) => {
    requests.push({ url, method: init.method ?? "GET", body: init.body, headers: init.headers });
    const a = route(url, init);
    if (a === "network") return Promise.reject(new Error("offline"));
    const res = {
      ok: a.status >= 200 && a.status < 300, status: a.status,
      json: () => (a.body === undefined ? Promise.reject(new Error("no json")) : Promise.resolve(a.body)),
      clone: () => res,
    };
    return Promise.resolve(res);
  };
  const document = {
    getElementById: (id: string) => els[id] ?? null,
    createElement: (tag: string) => new PanelElement(tag),
    querySelectorAll: () => tabs,
  };
  const window = { location: { origin: "https://example.com", assign: (u: string) => assigned.push(u) } };
  const ctx = createContext({ document, window, fetch, btoa, URL, JSON, Object, Array, Date, String, Error });
  new Script(readFileSync(SOURCE, "utf8"), { filename: fileURLToPath(SOURCE) }).runInContext(ctx);
  const settle = () => new Promise((r) => setTimeout(r, 10));
  return { els, tabs, requests, assigned, settle };
}

const COMMENTS = {
  status: "pending", count: 2, comments: [
    { id: "c1", url: "/blog/recipe/", author: "Ann", body: "Lovely", status: "pending", created_at: "2026-01-02T00:00:00Z", stars: 4 },
    { id: "c2", url: "/blog/recipe/", author: "Bo", body: "Hm", status: "approved", created_at: "2026-01-03T00:00:00Z" },
  ],
};
const texts = (el: FakeElement, cls: string) => el.all(cls).map((e) => e.textContent);
const buttonsOf = (card: FakeElement) => card.one("c-actions").children;

// The password mode: whoami says nothing useful, the moderator types a password.
const passwordRoute = (list: Answer = { status: 200, body: COMMENTS }): Route => (url) =>
  url.endsWith("/whoami") ? { status: 401, body: {} } : url.startsWith("/api/comments/admin?") ? list : { status: 200, body: { ok: true } };

test("password mode: a rated comment shows its stars, an unrated one none", async () => {
  const p = openPanel(passwordRoute());
  await p.settle();
  p.els.pw.value = "secret";
  p.els.login.submit();
  await p.settle();
  assert.equal(p.els.panel.hidden, false);
  assert.deepEqual(texts(p.els.list, "c-author"), ["Ann", "Bo"]);
  assert.deepEqual(texts(p.els.list, "c-stars"), ["4/5 ★"]);
  const list = p.requests.find((r) => r.url === "/api/comments/admin?status=pending")!;
  assert.equal(list.headers!.authorization, "Basic " + btoa(":secret"));
  assert.deepEqual(p.tabs.map((t) => t.getAttribute("aria-pressed")), ["true", "false", "false"]);
});

test("actions: approve, spam and delete only where they apply, then the list reloads", async () => {
  const p = openPanel(passwordRoute());
  await p.settle();
  p.els.login.submit();
  await p.settle();
  const [pending, approved] = p.els.list.all("c");
  const loads = () => p.requests.filter((r) => r.url === "/api/comments/admin?status=pending").length;
  const before = loads();
  assert.deepEqual(buttonsOf(pending).map((b) => b.textContent), ["Approve", "Spam", "Delete"]);
  assert.deepEqual(buttonsOf(approved).map((b) => b.textContent), ["Spam", "Delete"]);
  buttonsOf(pending)[0].click();
  await p.settle();
  const post = p.requests.find((r) => r.method === "POST")!;
  assert.deepEqual(JSON.parse(post.body!), { id: "c1", action: "approve" });
  assert.equal(loads(), before + 1);
});

test("a failed action enables its button again", async () => {
  const p = openPanel((url, init) => (init.method === "POST" ? "network" : passwordRoute()(url, init)));
  await p.settle();
  p.els.login.submit();
  await p.settle();
  const approve = buttonsOf(p.els.list.one("c"))[0];
  approve.click();
  assert.equal(approve.disabled, true);
  await p.settle();
  assert.equal(approve.disabled, false);
});

test("tabs, an empty list, and the list's error states", async () => {
  let answer: Answer = { status: 200, body: { status: "spam", count: 0, comments: [] } };
  const p = openPanel((url, init) => (url.startsWith("/api/comments/admin?status=spam") ? answer : passwordRoute()(url, init)));
  await p.settle();
  p.tabs[2].click();
  await p.settle();
  assert.equal(p.els.list.textContent, "Nothing here.");
  for (const [a, want] of [[{ status: 401, body: {} }, "Wrong password."], [{ status: 200, body: {} }, "Error loading."], ["network", "Error loading."]] as const) {
    answer = a;
    p.tabs[2].click();
    await p.settle();
    assert.equal(p.els.list.textContent, want);
  }
});

test("the password form reports a wrong password, a server without moderation, and a network error", async () => {
  for (const [a, want] of [[{ status: 401, body: {} }, "Wrong password."], [{ status: 503, body: {} }, "Moderation is not configured on the server."], ["network", "Network error."]] as const) {
    const p = openPanel((url) => (url.endsWith("/whoami") ? { status: 401, body: {} } : a));
    await p.settle();
    p.els.login.submit();
    await p.settle();
    assert.equal(p.els["login-msg"].textContent, want);
  }
});

test("Cloudflare Access: whoami succeeds and the panel opens without a password", async () => {
  const p = openPanel((url) => (url.endsWith("/whoami") ? { status: 200, body: { mode: "access" } } : { status: 200, body: COMMENTS }));
  await p.settle();
  assert.equal(p.els.login.hidden, true);
  assert.equal(p.els.panel.hidden, false);
});

test("auth mode: who is signed in, and only the actions the account may take", async () => {
  const who = { mode: "auth", user: { id: "u1", email: "mod@example.com" }, permissions: ["comments:read", "comments:moderate"] };
  const p = openPanel((url) => (url.endsWith("/whoami") ? { status: 200, body: who } : { status: 200, body: COMMENTS }));
  await p.settle();
  assert.equal(p.els.login.removed, true);
  assert.equal(p.els["who-name"].textContent, "mod@example.com");
  assert.equal(p.els.import.hidden, true);
  assert.deepEqual(buttonsOf(p.els.list.one("c")).map((b) => b.textContent), ["Approve", "Spam"]);
  const list = p.requests.find((r) => r.url.startsWith("/api/comments/admin?"))!;
  assert.deepEqual({ ...list.headers }, { "x-ssg-auth": "1" });
});

test("auth mode without comments:read says which permission is missing", async () => {
  const who = { mode: "auth", user: { id: "u1" }, permissions: [] };
  const p = openPanel(() => ({ status: 200, body: who }));
  await p.settle();
  assert.equal(p.els["who-name"].textContent, "u1");
  assert.equal(p.els.notice.textContent, "Your account is missing the permission comments:read. Ask an administrator to grant it.");
});

test("auth mode: a 403 names the permission, a 401 refreshes once, then goes to the login page", async () => {
  const who = { mode: "auth", user: { id: "u1" }, permissions: ["comments:read", "comments:moderate", "comments:delete", "comments:import"] };
  let listAnswers: Answer[] = [{ status: 403, body: { permission: "comments:read" } }];
  let refresh: Answer = { status: 200, body: {} };
  const p = openPanel((url) => {
    if (url.endsWith("/whoami")) return { status: 200, body: { ...who, login: "/login?next=/comments-admin.html" } };
    if (url === "/api/auth/refresh") return refresh;
    return listAnswers.shift() ?? { status: 200, body: COMMENTS };
  });
  await p.settle();
  assert.match(p.els.notice.textContent, /comments:read/);

  listAnswers = [{ status: 401 }, { status: 200, body: COMMENTS }];
  p.tabs[0].click();
  await p.settle();
  assert.deepEqual(texts(p.els.list, "c-author"), ["Ann", "Bo"], "refreshed and retried");

  listAnswers = [{ status: 401 }, { status: 401 }];
  p.tabs[0].click();
  await p.settle();
  assert.deepEqual(p.assigned, ["/login?next=/comments-admin.html"]);

  refresh = { status: 401 };
  listAnswers = [{ status: 401 }];
  p.tabs[0].click();
  await p.settle();
  assert.equal(p.assigned.length, 2, "a failed refresh goes to the login page");
});

test("probe: an expired auth session refreshes once; a login URL off this site is never followed", async () => {
  for (const [refresh, login, want] of [
    [{ status: 200 }, "/login", []],
    [{ status: 401 }, "/login", ["/login"]],
    [{ status: 401 }, "https://elsewhere.example.net/login", []],
    [{ status: 401 }, "http://[bad", []],
    [{ status: 401 }, "", []],
  ] as const) {
    let whoami = 0;
    const p = openPanel((url) => {
      // After a successful refresh the session is valid: the second whoami opens the panel.
      if (url.endsWith("/whoami")) return whoami++ === 0 ? { status: 401, body: { mode: "auth", login } } : { status: 200, body: { mode: "access" } };
      if (url === "/api/auth/refresh") return refresh as Answer;
      return { status: 200, body: COMMENTS };
    });
    await p.settle();
    assert.deepEqual(p.assigned, want, `${refresh.status} ${login}`);
  }
});

test("probe: a half-configured auth mode says so instead of offering a password", async () => {
  for (const [body, want] of [
    [{ error: "not_configured", detail: "AUTH_JWKS is not set" }, "Sign-in is not available: AUTH_JWKS is not set."],
    [{ error: "auth_unavailable" }, "Sign-in is not available: the sign-in service cannot be reached."],
  ] as const) {
    const p = openPanel(() => ({ status: 503, body }));
    await p.settle();
    assert.equal(p.els.pw.label.hidden, true);
    assert.equal(p.els.login.button.hidden, true);
    assert.equal(p.els["login-msg"].textContent, want);
  }
  const quiet = openPanel(() => ({ status: 500 }));
  await quiet.settle();
  assert.equal(quiet.els["login-msg"].textContent, "", "a body that is not JSON leaves the password form");
  const offline = openPanel(() => "network");
  await offline.settle();
  assert.equal(offline.els.panel.hidden, true);
});

test("import: a file fills the box; bad input is refused before any request", async () => {
  const p = openPanel(passwordRoute());
  await p.settle();
  p.els["import-file"].files = [{ text: () => Promise.resolve('[{"url":"/a/"}]') }];
  (p.els["import-file"].listeners.get("change") ?? []).forEach((fn) => fn({}));
  await p.settle();
  assert.equal(p.els["import-json"].value, '[{"url":"/a/"}]');
  p.els["import-file"].files = [{ text: () => Promise.reject(new Error("unreadable")) }];
  (p.els["import-file"].listeners.get("change") ?? []).forEach((fn) => fn({}));
  await p.settle();
  assert.equal(p.els["import-msg"].textContent, "Cannot read that file.");
  p.els["import-file"].files = null;
  (p.els["import-file"].listeners.get("change") ?? []).forEach((fn) => fn({}));

  const before = p.requests.length;
  for (const [raw, want] of [["  ", "Nothing to import."], ["{bad", /^Invalid JSON: /], ['{"x":1}', "Expected an array or an { items: [...] } object."]] as const) {
    p.els["import-json"].value = raw;
    p.els["import-run"].click();
    if (typeof want === "string") assert.equal(p.els["import-msg"].textContent, want);
    else assert.match(p.els["import-msg"].textContent, want);
  }
  assert.equal(p.requests.length, before);
});

test("import: posts the items with the default status and reports the counts or the error", async () => {
  for (const [answer, want] of [
    [{ status: 200, body: { imported: 2, duplicate: 1, invalid: 0 } }, "Imported 2, 1 already present, 0 skipped."],
    [{ status: 400, body: { error: "too many items" } }, "too many items"],
    [{ status: 500, body: {} }, "Import failed."],
    ["network", "Network error."],
  ] as const) {
    const p = openPanel((url, init) => (url === "/api/comments/import" ? answer as Answer : passwordRoute()(url, init)));
    await p.settle();
    p.els["import-status"].value = "approved";
    p.els["import-json"].value = '{"items":[{"url":"/a/"}]}';
    p.els["import-run"].click();
    await p.settle();
    assert.equal(p.els["import-msg"].textContent, want);
    assert.equal(p.els["import-run"].disabled, false);
    const sent = p.requests.find((r) => r.url === "/api/comments/import")!;
    assert.deepEqual(JSON.parse(sent.body!), { items: [{ url: "/a/" }], defaultStatus: "approved" });
  }
});
