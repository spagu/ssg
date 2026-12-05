// The site's own look for the pages this template renders (#475): colours for
// the light and the dark scheme, a font stack and a header fragment, from the
// "page" section of NEWSLETTER_MAIL_TEMPLATES. A leading underscore keeps this
// file out of the Pages route table — it is imported, never served.
//
// Nothing here changes a page of a site that sets no "page" section: the CSS
// below is appended after the built-in one, and only for what was set.

import type { Env } from "./_lib";
import { isObject, logWarning } from "./_mail-templates";
import type { Warn } from "./_mail-templates";

// The colours of one scheme. Each is "#rgb" or "#rrggbb"; each is optional.
export interface SchemeColors {
  text?: string;
  background?: string;
  button?: string;
  button_text?: string;
  heading?: string;
  link?: string;
}

export interface PageBrand {
  light?: SchemeColors;
  dark?: SchemeColors;
  font?: string; // a CSS font-family list
  header?: string; // HTML shown above the heading, e.g. an inline SVG logo
}

// PageLook is everything a page takes from the site: the file's "page"
// section and the image sources its Content-Security-Policy allows.
export interface PageLook {
  brand?: PageBrand;
  imgSrc?: string; // the value of img-src; absent = no image is loaded
}

type ColorKey = keyof SchemeColors;
type Scheme = "light" | "dark";

// The CSS variable each colour sets, in the order they are written.
const VARS: Record<ColorKey, string> = {
  text: "--fg",
  background: "--bg",
  button: "--btn",
  button_text: "--btn-fg",
  heading: "--heading",
  link: "--link",
};
const KEYS = Object.keys(VARS) as ColorKey[];

// The built-in palette of _pages.ts; a heading and a link take the text colour.
const BUILT_IN: Record<Scheme, Record<ColorKey, string>> = {
  light: { text: "#202124", background: "#ffffff", button: "#174ea6", button_text: "#ffffff", heading: "var(--fg)", link: "var(--fg)" },
  dark: { text: "#e8eaed", background: "#202124", button: "#8ab4f8", button_text: "#202124", heading: "var(--fg)", link: "var(--fg)" },
};

const HEX = /^#(?:[0-9a-f]{3}|[0-9a-f]{6})$/i;
// A font-family list: names, spaces, commas, quotes and hyphens — nothing that
// could end the declaration or the <style> element.
const FONT = /^[\w ,'"-]+$/;
const MAX_FONT = 300;
const MAX_HEADER = 100_000;
// WCAG 2.2 AA, 1.4.3: the least contrast for text.
const MIN_CONTRAST = 4.5;

// colours keeps the known colours of one scheme, or names the first problem.
function colours(where: string, raw: unknown): SchemeColors | string {
  if (!isObject(raw)) return `${where} is not an object`;
  const out: SchemeColors = {};
  for (const key of KEYS) {
    if (!Object.hasOwn(raw, key)) continue;
    const v = raw[key];
    if (typeof v !== "string") return `${where}.${key} is not a string`;
    if (v.trim() === "") continue;
    if (!HEX.test(v)) return `${where}.${key} is not a colour like #1a2b3c or #abc`;
    out[key] = v;
  }
  return out;
}

// text checks font and header: a string, within its cap; blank counts as absent.
function text(where: string, value: unknown, max: number): string | { problem: string } | undefined {
  if (typeof value !== "string") return { problem: `${where} is not a string` };
  if (value.trim() === "") return undefined;
  if (value.length > max) return { problem: `${where} is longer than ${max} characters` };
  return value;
}

// parseBrand validates the file's "page" section. It returns the brand,
// undefined when there is no such section, or a string saying what is wrong.
export function parseBrand(raw: unknown): PageBrand | string | undefined {
  if (raw === undefined) return undefined;
  if (!isObject(raw)) return "page is not an object";
  const out: PageBrand = {};
  for (const scheme of ["light", "dark"] as Scheme[]) {
    if (!Object.hasOwn(raw, scheme)) continue;
    const c = colours(`page.${scheme}`, raw[scheme]);
    if (typeof c === "string") return c;
    out[scheme] = c;
  }
  for (const [name, max] of [["font", MAX_FONT], ["header", MAX_HEADER]] as ["font" | "header", number][]) {
    if (!Object.hasOwn(raw, name)) continue;
    const v = text(`page.${name}`, raw[name], max);
    if (typeof v === "object") return v.problem;
    if (v !== undefined) out[name] = v;
  }
  if (out.font !== undefined && !FONT.test(out.font)) return "page.font is not a font-family list (letters, digits, spaces, commas, quotes and hyphens)";
  return out;
}

// brandCSS is the CSS appended after the built-in one. A colour set for either
// scheme is written for both — the other scheme keeps its built-in value — so a
// light brand colour never lands on the dark background.
export function brandCSS(brand?: PageBrand): string {
  if (!brand) return "";
  const own: Record<Scheme, SchemeColors> = { light: brand.light ?? {}, dark: brand.dark ?? {} };
  const set = KEYS.filter((k) => own.light[k] !== undefined || own.dark[k] !== undefined);
  const vars = (s: Scheme): string => set.map((k) => `${VARS[k]}:${own[s][k] ?? BUILT_IN[s][k]}`).join(";");
  let css = "";
  if (set.length > 0) css += `\n:root{${vars("light")}}\n@media (prefers-color-scheme:dark){:root{${vars("dark")}}}`;
  if (set.includes("heading")) css += "\nh1{color:var(--heading)}";
  if (set.includes("link")) css += "\na{color:var(--link)}";
  if (brand.font !== undefined) css += `\nbody{font-family:${brand.font}}`;
  return css;
}

// luminance is the relative luminance of a "#rgb" or "#rrggbb" colour (WCAG).
function luminance(hex: string): number {
  const h = hex.length === 4 ? [...hex.slice(1)].map((c) => c + c).join("") : hex.slice(1);
  const [r, g, b] = [0, 2, 4].map((i) => {
    const c = Number.parseInt(h.slice(i, i + 2), 16) / 255;
    return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function contrast(a: string, b: string): number {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (hi + 0.05) / (lo + 0.05);
}

// What is drawn on what: text, heading and link on the background, the
// button's label on the button.
const PAIRS: [ColorKey, ColorKey][] = [
  ["text", "background"],
  ["heading", "background"],
  ["link", "background"],
  ["button_text", "button"],
];

// contrastProblems names every pair of colours, as the page will show them,
// that is below WCAG 2.2 AA (the built-in pairs are all above it). The colours
// are still used: the site owner decides, and is told.
export function contrastProblems(brand: PageBrand): string[] {
  const problems: string[] = [];
  for (const scheme of ["light", "dark"] as Scheme[]) {
    const own = brand[scheme] ?? {};
    const base = BUILT_IN[scheme];
    const shown = (k: ColorKey): string => own[k] ?? (base[k].startsWith("#") ? base[k] : (own.text ?? base.text));
    for (const [front, back] of PAIRS) {
      const ratio = contrast(shown(front), shown(back));
      if (ratio < MIN_CONTRAST) {
        problems.push(`page.${scheme}: ${front} ${shown(front)} on ${back} ${shown(back)} has a contrast of ${ratio.toFixed(1)}:1, below the ${MIN_CONTRAST}:1 of WCAG 2.2 AA`);
      }
    }
  }
  return problems;
}

// An https origin: scheme, host and an optional port, nothing after it.
const ORIGIN = /^https:\/\/[a-z0-9](?:[a-z0-9.-]*[a-z0-9])?(?::\d{1,5})?$/i;
const MAX_SOURCES = 20;

// imgSources reads NEWSLETTER_PAGE_IMG_SRC: "self" and https origins, separated
// by spaces or commas. It returns the img-src value, or undefined when the
// setting is unset or wrong — a wrong one is named in a warning and no image
// source is allowed, rather than some of them. `warn` takes that line: the
// log, or the panel's preview of the sign-up path (#494).
export function imgSources(raw: string | undefined, warn: Warn = logWarning): string | undefined {
  const words = (raw ?? "").split(/[\s,]+/).filter(Boolean);
  if (words.length === 0) return undefined;
  const bad = words.length > MAX_SOURCES ? `more than ${MAX_SOURCES} sources` : words.find((w) => w !== "self" && !ORIGIN.test(w));
  if (bad !== undefined) {
    warn(`newsletter: NEWSLETTER_PAGE_IMG_SRC not used, the pages load no images: ${JSON.stringify(bad)} is not "self" or an origin like https://img.example.com`);
    return undefined;
  }
  return [...new Set(words.map((w) => (w === "self" ? "'self'" : w.toLowerCase())))].join(" ");
}

// pageLook puts the two together for one request.
export function pageLook(env: Env, brand?: PageBrand, warn: Warn = logWarning): PageLook {
  return { brand, imgSrc: imgSources(env.NEWSLETTER_PAGE_IMG_SRC, warn) };
}
