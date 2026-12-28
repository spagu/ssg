// A small stand-in for the DOM poll.js touches — elements with attributes,
// children, events and the selectors the script uses — so it runs in Node
// without a browser.

export interface El {
  tag: string;
  attrs: Record<string, string>;
  children: El[];
  parent: El | null;
  listeners: Record<string, ((e: unknown) => void)[]>;
  style: Record<string, string>;
  textContent: string;
  hidden: boolean;
  disabled: boolean;
  checked: boolean;
  value: string;
  className: string;
  [k: string]: unknown;
  getAttribute(k: string): string | null;
  setAttribute(k: string, v: string): void;
  addEventListener(t: string, fn: (e: unknown) => void): void;
  dispatchEvent(e: { type: string }): boolean;
  appendChild(c: El): El;
  append(...c: El[]): void;
  replaceChildren(): void;
  querySelector(sel: string): El | null;
  querySelectorAll(sel: string): El[];
}

// One simple selector: tag, .class and [attr], [attr="v"], [attr^="v"].
function simple(e: El, sel: string): boolean {
  const m = /^([a-z]*)((?:\.[\w-]+)*)((?:\[[^\]]+\])*)$/.exec(sel);
  if (!m) throw new Error(`fake-dom: unsupported selector ${sel}`);
  if (m[1] && e.tag !== m[1]) return false;
  for (const c of m[2].split(".").filter(Boolean)) if (!e.className.split(/\s+/).includes(c)) return false;
  for (const a of m[3].match(/\[[^\]]+\]/g) ?? []) {
    const [, name, op, want] = /^\[([\w-]+)(?:(\^?=)"([^"]*)")?\]$/.exec(a)!;
    const have = e.getAttribute(name);
    if (have === null) return false;
    if (op === "=" && have !== want) return false;
    if (op === "^=" && !have.startsWith(want)) return false;
  }
  return true;
}

// matches handles "a b" (b inside a) as well as a simple selector.
function matches(e: El, sel: string): boolean {
  const parts = sel.split(" ");
  if (!simple(e, parts.at(-1)!)) return false;
  if (parts.length === 1) return true;
  for (let p = e.parent; p; p = p.parent) if (simple(p, parts.slice(0, -1).join(" "))) return true;
  return false;
}

function all(root: El, sel: string): El[] {
  const out: El[] = [];
  const visit = (n: El) => {
    for (const c of n.children) {
      if (matches(c, sel)) out.push(c);
      visit(c);
    }
  };
  visit(root);
  return out;
}

export function el(tag: string, attrs: Record<string, string> = {}, children: El[] = [], text = ""): El {
  const e: El = {
    tag,
    attrs: { ...attrs },
    children: [],
    parent: null,
    listeners: {},
    style: {},
    textContent: text,
    hidden: "hidden" in attrs,
    disabled: "disabled" in attrs,
    checked: false,
    value: attrs.value ?? "",
    className: attrs.class ?? "",
    getAttribute: (k) => (k === "class" ? e.className || null : k in e.attrs ? e.attrs[k] : null),
    setAttribute: (k, v) => void (e.attrs[k] = v),
    addEventListener: (t, fn) => void (e.listeners[t] ??= []).push(fn),
    dispatchEvent: (ev) => {
      for (let n: El | null = e; n; n = n.parent) for (const fn of n.listeners[ev.type] ?? []) fn(ev);
      return true;
    },
    appendChild: (c) => {
      c.parent = e;
      e.children.push(c);
      return c;
    },
    append: (...c) => c.forEach((x) => e.appendChild(x)),
    replaceChildren: () => void (e.children = []),
    querySelector: (sel) => all(e, sel)[0] ?? null,
    querySelectorAll: (sel) => all(e, sel),
  };
  for (const c of children) e.appendChild(c);
  return e;
}

// text collects what a reader would hear from an element: its own text and
// its children's, in order.
export const text = (e: El): string => [e.textContent, ...e.children.map(text)].filter(Boolean).join(" ");
