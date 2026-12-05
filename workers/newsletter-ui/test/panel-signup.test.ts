// #494: the sign-up path view — the state above the frames, the checklist,
// the logged lines, the seven steps in light and dark frames that run nothing,
// and the test send to the signed-in account or a typed address.
import { test } from "node:test";
import assert from "node:assert/strict";
import { find, findAll, text } from "../public/js/core/vnode.js";
import { createI18n } from "../public/js/core/i18n.js";
import { createFormat } from "../public/js/core/format.js";
import en from "../public/js/strings/en.js";
import pl from "../public/js/strings/pl.js";
import { allows } from "../public/js/models/access.js";
import { frameSrc, sentMails, testTarget, textsState } from "../public/js/models/signup.js";
import { checksCard, logCard, stateCard, stepFigure } from "../public/js/views/signup-parts.js";
import signup, { content, load, testBox } from "../public/js/views/signup.js";
import { fakeDoc } from "./panel-dom.ts";

type Node = { tag: string; props: Record<string, any>; children: unknown[] };
const fmt = createFormat("en-GB", "UTC");
const STEPS = [
  { id: "confirmMail", kind: "mail", sent: true, subject: "Confirm", html: true },
  { id: "confirmAsk", kind: "page", status: 200 },
  { id: "confirmed", kind: "page", status: 200 },
  { id: "welcomeMail", kind: "mail", sent: false },
  { id: "unsubscribeAsk", kind: "page", status: 200 },
  { id: "unsubscribed", kind: "page", status: 200 },
  { id: "invalidLink", kind: "page", status: 404 },
];
const preview = (over: Record<string, unknown> = {}) => ({
  language: "pl",
  languages: ["en", "pl", "xx"],
  texts: { path: "/newsletter-mails.json", used: true, refused: null },
  contrast: [],
  warnings: [],
  confirmOnOpen: false,
  doubleOptIn: true,
  imgSrc: null,
  checks: { confirmWithoutAsk: [], buttonMismatch: [] },
  steps: STEPS,
  ...over,
});
function app(over: Record<string, unknown> = {}) {
  const i18n = createI18n("en", { en, pl }, {}, fmt.number);
  const a: Record<string, any> = { t: i18n.t, has: i18n.has, fmt, lang: "en", me: { mode: "password", user: null, permissions: "all" }, notices: [] as unknown[], gone: [] as string[], ...over };
  a.can = (action: string) => allows(a.me, action);
  a.notify = (m: string, level = "ok") => a.notices.push([m, level]);
  a.go = (h: string) => a.gone.push(h);
  return a;
}
const byTag = (n: unknown, tag: string) => findAll(n as never, (x: Node) => x.tag === tag) as Node[];

test("models: the texts file's state, the frame address, the test target, the mails a test sends", () => {
  assert.equal(textsState({ used: true, refused: null }), "used");
  assert.equal(textsState({ used: false, refused: "newsletter: …" }), "refused");
  assert.equal(textsState({ used: false, refused: null }), "unset");
  assert.equal(frameSrc("pl", "confirmAsk", "dark"), "api/signup-preview/frame?lang=pl&step=confirmAsk&scheme=dark");
  assert.equal(testTarget({ mode: "auth", user: { id: "u", email: "ada@example.com" } }), "ada@example.com");
  assert.equal(testTarget({ mode: "auth", user: { id: "u", email: "" } }), null);
  assert.equal(testTarget({ mode: "password", user: null }), null);
  assert.equal(sentMails(STEPS), 1);
});

test("state card: the file in use, refused with the logged line, or unset; contrast, one click, opt-in, images", () => {
  const used = text(stateCard(app(), preview()));
  assert.match(used, /\/newsletter-mails\.json in use/);
  assert.match(used, /No pair below 4\.5:1/);
  assert.match(used, /off the reader presses the button on step 2/);
  assert.match(used, /none are loaded/);
  const line = "newsletter: NEWSLETTER_MAIL_TEMPLATES not used, the built-in texts are: /x.json: page.light.button is not a colour like #1a2b3c or #abc";
  const refused = stateCard(app(), preview({ texts: { path: "/x.json", used: false, refused: line }, contrast: ["a", "b"], confirmOnOpen: true, doubleOptIn: false, imgSrc: "'self'" }));
  assert.match(text(refused), /Not in use — readers get the built-in texts/);
  assert.equal(text(byTag(refused, "pre")[0]), line);
  assert.equal(text(byTag(refused, "pre")[1]), "a\nb");
  assert.match(text(refused), /Below 4\.5:1 and used anyway \(2\)/);
  assert.match(text(refused), /on a reader.s browser presses the button on step 2 itself/);
  assert.match(text(refused), /Off: no mail goes out at sign-up/);
  assert.match(text(refused), /'self'/);
  assert.match(text(stateCard(app(), preview({ texts: { path: null, used: false, refused: null } }))), /Not set: the built-in texts are used/);
});

test("checklist and log: what was found, or that nothing was", () => {
  assert.match(text(checksCard(app(), preview())), /Nothing to look at/);
  const found = checksCard(app(), preview({ checks: { confirmWithoutAsk: ["pl", "de"], buttonMismatch: [{ language: "pl", mail: "Potwierdzam", page: "Potwierdź" }] } }));
  assert.match(text(found), /\(no confirm_ask\): pl, de/);
  assert.match(text(found), /pl: the mail's button says “Potwierdzam”, the page's button says “Potwierdź”/);
  assert.doesNotMatch(text(found), /Nothing to look at/);
  assert.match(text(checksCard(app(), preview({ checks: { confirmWithoutAsk: [], buttonMismatch: [{ language: "en", mail: "A", page: "B" }] } }))), /en: the mail's button/);
  assert.match(text(logCard(app(), preview())), /Nothing/);
  assert.equal(text(byTag(logCard(app(), preview({ warnings: ["one", "two"] })), "pre")[0]), "one\ntwo");
});

test("steps: two phone-wide frames per step, sandboxed with nothing allowed, each its own address", () => {
  const fig = stepFigure(app(), STEPS[1], 2, "pl");
  const frames = byTag(fig, "iframe");
  assert.equal(frames.length, 2);
  for (const [i, scheme] of ["light", "dark"].entries()) {
    const f = frames[i].props;
    assert.equal(f.sandbox, "", "an empty sandbox: no script, no form, no same-origin");
    assert.equal(f.src, `api/signup-preview/frame?lang=pl&step=confirmAsk&scheme=${scheme}`);
    assert.equal(f.width, "390");
    assert.equal(f.class, `signup-frame scheme-${scheme}`);
    assert.equal(f.referrerpolicy, "no-referrer");
  }
  assert.match(frames[1].props.title, /Page behind the mail's link, Dark scheme/);
  assert.match(text(fig), /^2\. Page behind the mail's link/);
  assert.match(text(stepFigure(app(), STEPS[6], 7, "pl")), /HTTP 404/);
  const mail = text(stepFigure(app(), STEPS[0], 1, "pl"));
  assert.match(mail, /^1\. Confirmation mail · subject: ConfirmLightDark$/);
  assert.match(text(stepFigure(app(), { id: "welcomeMail", kind: "mail", sent: true, subject: "Hi", html: false }, 4, "pl")), /plain text only/);
  const notSent = stepFigure(app(), STEPS[3], 4, "pl");
  assert.equal(byTag(notSent, "iframe").length, 0);
  assert.match(text(notSent), /Not sent: there is no welcome mail for this language/);
});

test("test box: hidden without newsletter:send; the signed-in address in auth mode, a field otherwise", async () => {
  const reader = app({ me: { mode: "auth", user: { id: "u", email: "ada@example.com" }, permissions: ["newsletter:read"] } });
  assert.equal(testBox(reader, preview(), "pl"), null);
  const posted: unknown[] = [];
  const api = { post: async (path: string, body: unknown) => (posted.push([path, body]), { ok: true, to: "ada@example.com", sent: ["confirmMail", "welcomeMail"] }) };
  const sender = app({ api, me: { mode: "auth", user: { id: "u", email: "ada@example.com" }, permissions: ["newsletter:send"] } });
  const box = testBox(sender, preview(), "pl") as Node;
  assert.equal(byTag(box, "input").length, 0);
  const button = byTag(box, "button")[0];
  assert.equal(text(button), "Send to ada@example.com");
  assert.match(text(box), /The mails a reader gets on this path \(1\)/);
  const el = { disabled: false, setAttribute() {}, removeAttribute() {} };
  await button.props.on.click({ currentTarget: el });
  assert.deepEqual(posted, [["signup-preview/test", { language: "pl", to: "ada@example.com" }]]);
  assert.deepEqual(sender.notices, [["Test mails sent to ada@example.com (2). Check that inbox (and its spam folder).", "ok"]]);
});

test("test box: a typed address is checked first; off when double opt-in is off", async () => {
  const posted: unknown[] = [];
  const a = app({ api: { post: async (p: string, b: { to: string }) => (posted.push(b), { ok: true, to: b.to, sent: ["confirmMail"] }) } });
  const box = testBox(a, preview(), "pl") as Node;
  const input = byTag(box, "input")[0];
  const field = { value: " nobody " };
  input.props.ref(field);
  const click = byTag(box, "button")[0].props.on.click;
  const el = { disabled: false, setAttribute() {}, removeAttribute() {} };
  await click({ currentTarget: el });
  assert.deepEqual(a.notices.at(-1), ["Type the address the test should go to.", "critical"]);
  field.value = "me@example.com";
  await click({ currentTarget: el });
  assert.deepEqual(posted, [{ language: "pl", to: "me@example.com" }]);
  const off = testBox(a, preview({ doubleOptIn: false }), "pl") as Node;
  assert.equal(byTag(off, "button")[0].props.disabled, true);
  assert.match(text(off), /Double opt-in is off, so the site sends none of these mails/);
});

test("view: the language field, the cards and seven steps; a language change is a new address", () => {
  const a = app();
  const nodes = content(a, preview()) as Node[];
  const select = find(nodes[0] as never, (x: Node) => x.tag === "select") as Node;
  assert.deepEqual(byTag(select, "option").map((o) => [o.props.value, text(o), o.props.selected]), [["en", "English", false], ["pl", "Polski", true], ["xx", "xx", false]]);
  select.props.on.change({ target: { value: "en" } });
  assert.deepEqual(a.gone, ["#/signup?lang=en"]);
  assert.equal(byTag(nodes[3], "figure").length, 7);
  assert.match(text(nodes[2]), /The path — language: Polski/);
  assert.match(text((content(a, preview({ language: "xx" })) as Node[])[2]), /language: xx/);
});

test("load: a language the template does not speak falls back to English; other failures stand", async () => {
  const asked: string[] = [];
  const api = (fail: { code: string } | null) => ({
    get: async (_: string, q: { lang: string }) => {
      asked.push(q.lang);
      if (fail && q.lang !== "en") throw fail;
      return preview({ language: q.lang });
    },
  });
  assert.equal((await load(api({ code: "invalid_language" }), "xx")).language, "en");
  assert.deepEqual(asked, ["xx", "en"]);
  await assert.rejects(load(api({ code: "preview_missing" }), "pl"), { code: "preview_missing" });
  await assert.rejects(load({ get: async () => Promise.reject({ code: "invalid_language" }) }, "en"), { code: "invalid_language" });
});

test("view: mounted from the answer, or an error with a way to try again", async () => {
  const doc = fakeDoc();
  const saved = (globalThis as { document?: unknown }).document;
  (globalThis as { document?: unknown }).document = doc;
  try {
    const root = doc.createElement("div");
    await signup(app({ api: { get: async () => preview() } }), root, { query: {} });
    assert.equal(root.children.length, 4);
    const err = Object.assign(new Error("x"), { kind: "config", code: "no_preview_key", detail: "set it" });
    const failing = app({ api: { get: async () => Promise.reject(err) } });
    await signup(failing, root, { query: { lang: "pl" } });
    assert.equal(root.children.length, 2);
    failing.api.get = async () => preview();
    const retry = (root.children[1] as { children: { tag: string; listeners: Record<string, ((e: unknown) => unknown)[]> }[] }).children.find((c) => c.tag === "button")!;
    await retry.listeners.click[0]({});
    await new Promise((r) => setTimeout(r, 0));
    assert.equal(root.children.length, 4, "Try again loads the view");
  } finally {
    (globalThis as { document?: unknown }).document = saved;
  }
});
