// Runs public/poll.js against a fake page built like partials/poll.html and
// partials/poll-strip.html, a fake fetch and a fake Turnstile.
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { pathToFileURL } from "node:url";
import { runInNewContext } from "node:vm";
import { el } from "./fake-dom.ts";
import type { El } from "./fake-dom.ts";

const FILE = join(import.meta.dirname, "..", "public", "poll.js");
const SOURCE = readFileSync(FILE, "utf8");

export type Reply = { status: number; body?: unknown } | "network";

export interface PageOptions {
  lang?: string;
  search?: string;
  config?: string; // the text of <script id="ssg-poll-config">
  stored?: Record<string, string>;
  storageThrows?: boolean;
  get?: Reply;
  posts?: Reply[];
  turnstile?: "loaded" | "tag" | "none"; // already on the page, its script still loading, or absent
  widgetKey?: string; // a .cf-turnstile[data-sitekey] elsewhere on the page
  sitekey?: string | null; // the section's data-sitekey; null drops it
  customEvent?: boolean;
  intl?: boolean;
  loading?: boolean;
}

export interface FakeTurnstile {
  rendered: { container: El; opts: Record<string, any> }[];
  resets: unknown[];
  render(container: El, opts: Record<string, any>): string;
  reset(id: unknown): void;
}

export const ANSWERS = ["Lower transport costs", "Warehouse automation", "Better planning, less stock"];

export function page(o: PageOptions = {}) {
  const inputs = ANSWERS.map((_, i) => el("input", { type: "radio", name: "choice", value: String(i) }));
  const form = el("form", { "data-poll-form": "" }, [
    el("fieldset", {}, [
      el("legend", { "data-poll-msg": "legend" }, [], "Choose one answer"),
      ...ANSWERS.map((a, i) => el("label", { class: "ssg-poll-answer" }, [inputs[i], el("span", { "data-poll-answer": "" }, [], ` ${a} `)])),
    ]),
    el("div", { "data-poll-captcha": "" }),
    el("button", { type: "submit", "data-poll-submit": "", "data-poll-msg": "vote", disabled: "" }, [], "Vote"),
  ]);
  const attrs: Record<string, string> = { "data-ssg-poll": "ep-91", id: "poll" };
  if (o.sitekey !== null) attrs["data-sitekey"] = o.sitekey ?? "0xPOLL";
  const section = el("section", attrs, [
    form,
    el("ol", { "data-poll-results": "", hidden: "" }),
    el("p", { "data-poll-total": "", hidden: "" }),
    el("p", { "data-poll-status": "", role: "status" }),
  ]);
  const link = el("a", { href: "#poll", "data-poll-msg": "stripAnswer" }, [], "Answer the poll ↓");
  const strip = el("p", { "data-ssg-poll-strip": "ep-91" }, [el("span", {}, [], "Question?"), link]);
  const head = el("head");
  const body = el("body", {}, [strip, section]);
  if (o.config !== undefined) body.appendChild(el("script", { id: "ssg-poll-config" }, [], o.config));
  if (o.turnstile === "tag") head.appendChild(el("script", { src: "https://challenges.cloudflare.com/turnstile/v0/api.js" }));
  if (o.widgetKey) body.appendChild(el("div", { class: "cf-turnstile", "data-sitekey": o.widgetKey }));
  const root = el("html", { lang: o.lang ?? "en" }, [head, body]);

  const ts: FakeTurnstile = {
    rendered: [],
    resets: [],
    render(container, opts) {
      this.rendered.push({ container, opts });
      return `w${this.rendered.length}`;
    },
    reset(id) {
      this.resets.push(id);
    },
  };
  const stored: Record<string, string> = { ...(o.stored ?? {}) };
  const window: Record<string, unknown> = {
    localStorage: {
      getItem: (k: string) => {
        if (o.storageThrows) throw new Error("denied");
        return k in stored ? stored[k] : null;
      },
      setItem: (k: string, v: string) => {
        if (o.storageThrows) throw new Error("denied");
        stored[k] = v;
      },
    },
  };
  if (o.turnstile === "loaded") window.turnstile = ts;
  const fetches: { url: string; init?: any }[] = [];
  const posts = [...(o.posts ?? [])];
  const reply = (r: Reply | undefined) =>
    r === "network" || r === undefined
      ? Promise.reject(new Error("offline"))
      : Promise.resolve({ ok: r.status < 300, status: r.status, json: () => (r.body === undefined ? Promise.reject(new Error("no json")) : Promise.resolve(r.body)) });
  const docListeners: Record<string, () => void> = {};
  const events: { type: string; detail: any; bubbles: boolean }[] = [];
  const warnings: unknown[] = [];
  const document = {
    readyState: o.loading ? "loading" : "complete",
    documentElement: root,
    head,
    getElementById: (id: string) => root.querySelector(`[id="${id}"]`),
    querySelector: (sel: string) => root.querySelector(sel),
    querySelectorAll: (sel: string) => root.querySelectorAll(sel),
    createElement: (tag: string) => el(tag),
    addEventListener: (t: string, fn: () => void) => void (docListeners[t] = fn),
  };
  root.addEventListener("ssg:poll", (e: any) => events.push({ type: e.type, detail: JSON.parse(JSON.stringify(e.detail)), bubbles: e.bubbles }));
  const ctx: Record<string, unknown> = {
    document,
    window,
    location: { search: o.search ?? "" },
    console: { warn: (...a: unknown[]) => warnings.push(a) },
    URLSearchParams,
    JSON,
    Object,
    Array,
    Number,
    String,
    Math,
    Promise,
    Error,
    encodeURIComponent,
    fetch: (url: string, init?: any) => {
      fetches.push({ url, init });
      return init?.method === "POST" ? reply(posts.shift()) : reply(o.get);
    },
  };
  ctx.Intl = o.intl === false ? undefined : Intl;
  if (o.customEvent !== false) {
    ctx.CustomEvent = class {
      type: string;
      detail: unknown;
      bubbles: boolean;
      constructor(t: string, init: { detail: unknown; bubbles: boolean }) {
        this.type = t;
        this.detail = init.detail;
        this.bubbles = init.bubbles;
      }
    };
  }
  runInNewContext(SOURCE, ctx, { filename: pathToFileURL(FILE).href });

  const submit = () => form.dispatchEvent({ type: "submit", preventDefault() {} } as never);
  const focus = () => form.dispatchEvent({ type: "focusin" } as never);
  // loadScript finishes loading the Turnstile script poll.js waits for.
  const loadScript = (ok = true) => {
    const s = head.children.at(-1)!;
    if (ok) window.turnstile = ts;
    for (const fn of s.listeners[ok ? "load" : "error"] ?? []) fn({});
  };
  const ready = () => docListeners.DOMContentLoaded?.();
  return { section, form, inputs, link, head, window, ts, stored, fetches, events, warnings, submit, focus, loadScript, ready };
}

export const settle = () => new Promise((r) => setTimeout(r, 5));
