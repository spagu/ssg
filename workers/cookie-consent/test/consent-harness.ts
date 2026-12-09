// A richer fake browser for the banner client: a cookie jar that records every
// write, an element tree, Web Storage, navigator and crypto stubs, and a fetch
// recorder. Shared by the cleanup, table, GPC and record-id tests. It is not a
// *.test.ts file, so the Makefile glob does not run it on its own.
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { runInNewContext } from "node:vm";

const client = readFileSync(join(import.meta.dirname, "..", "public", "cookie-consent.js"), "utf8");

export class FakeEl {
  tag: string;
  children: FakeEl[] = [];
  attrs: Record<string, string> = {};
  innerHTML = "";
  parentNode: FakeEl | null = null;
  listeners: Record<string, (e: unknown) => void> = {};
  private text = "";
  constructor(tag: string) { this.tag = tag; }
  get textContent(): string { return this.text + this.children.map((c) => c.textContent).join(""); }
  set textContent(v: string) { this.text = v; this.children = []; }
  setAttribute(k: string, v: string) { this.attrs[k] = v; }
  getAttribute(k: string) { return this.attrs[k] ?? null; }
  appendChild(c: FakeEl) { c.parentNode = this; this.children.push(c); return c; }
  addEventListener(type: string, fn: (e: unknown) => void) { this.listeners[type] = fn; }
  querySelectorAll(): FakeEl[] { return []; }
  querySelector() { return null; }
  all(tag: string): FakeEl[] {
    return this.children.flatMap((c) => [...(c.tag === tag ? [c] : []), ...c.all(tag)]);
  }
}

export interface CookieWrite { name: string; path: string; domain: string; expired: boolean }

export interface Opts {
  config: Record<string, unknown>;
  cookies?: string[]; // "name=value" pairs present before the script runs
  stored?: { c: string[]; id?: string; v?: string; t?: number };
  hostname?: string;
  gpc?: boolean;
  hosts?: FakeEl[]; // elements matching [data-cookie-table]
  local?: Record<string, string>;
  session?: Record<string, string>;
  storageThrows?: boolean;
  crypto?: "uuid" | "values" | "none" | "throws";
  geo?: { required: boolean; country?: string } | "fail";
  gatedCategory?: string; // category of the gated script (default "marketing")
}

export class FakeStorage {
  data: Record<string, string>;
  constructor(data: Record<string, string>) { this.data = { ...data }; }
  get length() { return Object.keys(this.data).length; }
  key(i: number) { return Object.keys(this.data)[i] ?? null; }
  removeItem(k: string) { delete this.data[k]; }
}

// parseWrite reads one document.cookie assignment into the fields tests need.
function parseWrite(raw: string): CookieWrite {
  const parts = raw.split(";").map((p) => p.trim());
  const attr = (n: string) => parts.find((p) => p.toLowerCase().startsWith(n + "="))?.slice(n.length + 1) ?? "";
  return {
    name: parts[0].split("=")[0],
    path: attr("path"),
    domain: attr("domain"),
    expired: /expires=Thu, 01 Jan 1970/.test(raw) || attr("max-age") === "0",
  };
}

export async function harness(o: Opts) {
  const jar = new Map<string, string>();
  for (const c of o.cookies ?? []) jar.set(c.split("=")[0], c.split("=").slice(1).join("="));
  if (o.stored) {
    const value = { v: o.stored.v ?? "1", t: o.stored.t ?? Date.now(), c: o.stored.c, ...(o.stored.id ? { id: o.stored.id } : {}) };
    jar.set("ssg_consent", encodeURIComponent(JSON.stringify(value)));
  }
  const writes: CookieWrite[] = [];
  const rawWrites: string[] = [];
  const gated = {
    attributes: [{ name: "type", value: "text/plain" }, { name: "data-consent-category", value: o.gatedCategory ?? "marketing" }],
    text: "",
    getAttribute(n: string) { return this.attributes.find((a) => a.name === n)?.value ?? null; },
    parentNode: { replaceChild: () => { activated.push(o.gatedCategory ?? "marketing"); order.push("activate"); } },
  };
  const activated: string[] = [];
  const order: string[] = []; // ordered effects: signal, activate, banner
  const dialogs: FakeEl[] = [];
  const events: unknown[] = [];
  const document = {
    readyState: "complete",
    get cookie() { return [...jar].map(([k, v]) => `${k}=${v}`).join("; "); },
    set cookie(raw: string) {
      rawWrites.push(raw);
      const w = parseWrite(raw);
      writes.push(w);
      if (w.expired) jar.delete(w.name);
      else jar.set(w.name, raw.split(";")[0].split("=").slice(1).join("="));
    },
    documentElement: { getAttribute: () => "en" },
    body: { appendChild: (el: FakeEl) => { dialogs.push(el); order.push("banner"); } },
    getElementById: () => ({ textContent: JSON.stringify(o.config) }),
    querySelector: () => null,
    querySelectorAll: (sel: string) => {
      if (sel === "[data-cookie-table]") return o.hosts ?? [];
      return sel.includes("data-consent-category") ? [gated] : [];
    },
    createElement: (tag: string) => new FakeEl(tag),
    addEventListener() {},
    removeEventListener() {},
    dispatchEvent: (e: unknown) => { order.push("signal"); return events.push(e); },
  };
  const local = new FakeStorage(o.local ?? {});
  const session = new FakeStorage(o.session ?? {});
  const window: Record<string, unknown> = { dataLayer: [] };
  if (o.storageThrows) {
    Object.defineProperty(window, "localStorage", { get() { throw new Error("blocked"); } });
    Object.defineProperty(window, "sessionStorage", { get() { throw new Error("blocked"); } });
  } else {
    window.localStorage = local;
    window.sessionStorage = session;
  }
  const fetches: { url: string; body?: Record<string, unknown>; keepalive?: boolean }[] = [];
  let reloads = 0;
  const fetch = (url: string, init?: { body?: string; keepalive?: boolean }) => {
    fetches.push({ url, body: init?.body ? JSON.parse(init.body) : undefined, keepalive: init?.keepalive });
    if (url === "/api/consent/geo" && o.geo === "fail") return Promise.reject(new Error("down"));
    if (url === "/api/consent/geo") return Promise.resolve({ ok: true, json: () => Promise.resolve(o.geo ?? { required: true }) });
    return Promise.resolve({ ok: true });
  };
  const context: Record<string, unknown> = {
    window, document, fetch, console, Uint8Array,
    location: { protocol: "https:", hostname: o.hostname ?? "www.example.com", reload: () => { reloads++; } },
    CustomEvent: class { type: string; constructor(type: string) { this.type = type; } },
  };
  if (o.gpc !== undefined) context.navigator = { globalPrivacyControl: o.gpc };
  if (o.crypto === "uuid") context.crypto = { randomUUID: () => "11111111-2222-4333-8444-555555555555" };
  if (o.crypto === "throws") {
    context.crypto = { randomUUID: () => { throw new Error("no entropy"); } };
  }
  if (o.crypto === "values") {
    context.crypto = { getRandomValues: (b: Uint8Array) => { b.fill(171); return b; } };
  }
  runInNewContext(client, context);
  await new Promise((r) => setImmediate(r));
  const api = () => window.ssgConsent as {
    granted(c: string): boolean; id(): string | null; gpc: boolean;
  };
  // click drives the open dialog's delegated click handler: accept | reject | save.
  const click = (act: string) => {
    const dlg = dialogs[dialogs.length - 1];
    dlg.listeners.click({ target: { getAttribute: () => act } });
  };
  return {
    reloads: () => reloads, order, jar, writes, rawWrites, activated, dialogs, events, fetches, local, session, window, api, click,
    storedValue: () => {
      const v = jar.get("ssg_consent");
      return v ? JSON.parse(decodeURIComponent(v)) : null;
    },
  };
}
