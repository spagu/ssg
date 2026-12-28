// A minimal DOM for running public/comments.js under node:vm: elements with
// attributes, children, text, listeners and the `hidden`/`id` properties the
// widget uses, and a document with the widget's mount point and config. Only
// what the widget touches; anything else is absent on purpose, so a widget
// change that needs more fails here first.
import { readFileSync } from "node:fs";
import { Script, createContext } from "node:vm";
import { fileURLToPath } from "node:url";

const SOURCE = new URL("../public/comments.js", import.meta.url);

export class FakeElement {
  tagName: string;
  attributes = new Map<string, string>();
  children: FakeElement[] = [];
  parentNode: FakeElement | null = null;
  listeners = new Map<string, ((e: unknown) => void)[]>();
  dispatched: { type: string; detail: unknown; bubbles: boolean }[] = [];
  ownText = "";
  value = "";
  disabled = false;

  constructor(tag: string) {
    this.tagName = tag.toUpperCase();
  }
  setAttribute(k: string, v: unknown) { this.attributes.set(k, String(v)); }
  getAttribute(k: string) { return this.attributes.has(k) ? this.attributes.get(k)! : null; }
  hasAttribute(k: string) { return this.attributes.has(k); }
  get id() { return this.getAttribute("id") ?? ""; }
  set id(v: string) { this.setAttribute("id", v); }
  get className() { return this.getAttribute("class") ?? ""; }
  set className(v: string) { this.setAttribute("class", v); }
  get hidden() { return this.attributes.has("hidden"); }
  set hidden(v: boolean) { if (v) this.setAttribute("hidden", ""); else this.attributes.delete("hidden"); }
  get textContent(): string { return this.ownText + this.children.map((c) => c.textContent).join(""); }
  set textContent(v: string) { this.children = []; this.ownText = v; }
  appendChild(child: FakeElement) {
    child.parentNode = this;
    this.children.push(child);
    return child;
  }
  replaceChild(next: FakeElement, old: FakeElement) {
    this.children[this.children.indexOf(old)] = next;
    next.parentNode = this;
    old.parentNode = null;
  }
  addEventListener(type: string, fn: (e: unknown) => void) {
    this.listeners.set(type, [...(this.listeners.get(type) ?? []), fn]);
  }
  dispatchEvent(e: { type: string; detail: unknown; bubbles: boolean }) {
    // JSON copy: the detail comes from the vm realm, whose prototypes differ.
    this.dispatched.push({ type: e.type, detail: JSON.parse(JSON.stringify(e.detail)), bubbles: e.bubbles });
    return true;
  }
  click() { (this.listeners.get("click") ?? []).forEach((fn) => fn({})); }
  submit() { (this.listeners.get("submit") ?? []).forEach((fn) => fn({ preventDefault() {} })); }
  querySelector() { return null; } // no Turnstile widget in these tests
  // all returns every descendant matching a class name.
  all(cls: string): FakeElement[] {
    const own = this.className.split(" ").includes(cls) ? [this] : [];
    return own.concat(...this.children.map((c) => c.all(cls)));
  }
  one(cls: string): FakeElement { return this.all(cls)[0]; }
}

export interface Reply { ok: boolean; status: number; body: unknown }

// mountWidget runs comments.js once against a page whose GET answers `page`
// and whose POST answers `reply` ("network" rejects). It returns the root, the
// requests made and a settle() that waits for the promise chains.
export function mountWidget(opts: {
  config: Record<string, unknown> | string; // a string is the raw config text
  page: unknown; // "network" rejects the GET
  pending?: string; // a stored pending-comment record for this page
  loading?: boolean; // the document is still loading: mount on DOMContentLoaded
  turnstileLoaded?: boolean; // the Turnstile script is already on the page
  published?: string;
  reply?: Reply | "network";
  lang?: string;
  customEvent?: boolean;
  throwingListener?: boolean;
}) {
  const root = new FakeElement("div");
  root.setAttribute("data-url", "/blog/recipe/");
  if (opts.published) root.setAttribute("data-published", opts.published);
  if (opts.throwingListener) root.dispatchEvent = () => { throw new Error("listener failed"); };
  const config = new FakeElement("script");
  config.textContent = typeof opts.config === "string" ? opts.config : JSON.stringify(opts.config);
  const head = new FakeElement("head");
  const requests: { url: string; init?: { method?: string; body?: string } }[] = [];
  const respond = (body: unknown, ok = true, status = 200) =>
    Promise.resolve({ ok, status, json: () => Promise.resolve(body), text: () => Promise.resolve(JSON.stringify(body)) });
  const fetch = (url: string, init?: { method?: string; body?: string }) => {
    requests.push({ url, init });
    if (init?.method !== "POST") return opts.page === "network" ? Promise.reject(new Error("offline")) : respond(opts.page);
    const reply = opts.reply ?? { ok: true, status: 201, body: { ok: true, status: "pending" } };
    if (reply === "network") return Promise.reject(new Error("offline"));
    return respond(reply.body, reply.ok, reply.status);
  };
  const docListeners: (() => void)[] = [];
  const turnstileResets: number[] = [];
  const document = {
    readyState: opts.loading ? "loading" : "complete",
    addEventListener: (_type: string, fn: () => void) => docListeners.push(fn),
    head,
    documentElement: { getAttribute: () => opts.lang ?? "en" },
    getElementById: (id: string) => (id === "ssg-comments" ? root : id === "ssg-comments-config" ? config : null),
    createElement: (tag: string) => new FakeElement(tag),
    querySelector: () => (opts.turnstileLoaded ? new FakeElement("script") : null),
  };
  const storage = new Map<string, string>();
  if (opts.pending) storage.set("ssgc-pending:/blog/recipe/", opts.pending);
  const ctx: Record<string, unknown> = {
    document, fetch, console: { warn: () => undefined }, Date, JSON, Object, location: { pathname: "/" },
    window: { turnstile: { reset: () => { turnstileResets.push(1); throw new Error("not rendered"); } } },
    localStorage: { getItem: (k: string) => storage.get(k) ?? null, setItem: (k: string, v: string) => storage.set(k, v), removeItem: (k: string) => storage.delete(k) },
  };
  if (opts.customEvent !== false) {
    ctx.CustomEvent = class {
      type: string; detail: unknown; bubbles: boolean;
      constructor(type: string, init: { detail: unknown; bubbles: boolean }) { this.type = type; this.detail = init.detail; this.bubbles = init.bubbles; }
    };
  }
  // A real filename lets --experimental-test-coverage count the widget's lines.
  new Script(readFileSync(SOURCE, "utf8"), { filename: fileURLToPath(SOURCE) }).runInContext(createContext(ctx));
  const settle = () => new Promise((r) => setTimeout(r, 10));
  const loaded = () => docListeners.forEach((fn) => fn());
  return { root, head, requests, settle, storage, loaded, turnstileResets };
}
