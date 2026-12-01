// Where the theme lives, and the two path policies of designer-ui (README of
// the round, decision 7 — the policy is the only place that decides "may this
// file be touched"):
//
//   - THEME: files under <templates_dir>/<template> with an extension on an
//     explicit list. Nothing else — not the overlay, not .ssg.yaml.
//   - SETTINGS: exactly .ssg.designer.json to write; the config files to read.
//
// The theme folder comes from the configuration (file + overlay), as ssg
// joins it (generator.go: filepath.Join(TemplatesDir, Template)). A theme
// that is not in the repository — built into ssg and extracted at build time,
// or downloaded from online_theme — cannot be edited here, and the answer says
// how to bring it into the repository instead of guessing.

import { checkPath, normalizePath } from "../portable/path-policy";
import type { PathPolicy } from "../portable/path-policy";
import { CONFIG_FILES, OVERLAY_FILE } from "../portable/config-files";
import type { Doc } from "../portable/config-files";
import type { ConfigState } from "./config-read";
import { OpError } from "../portable/ops";

// THEME_EXTENSIONS: text files are read and written as UTF-8, the others as base64.
export const TEXT_EXTENSIONS = [".html", ".css", ".scss", ".js", ".json", ".svg"];
export const BINARY_EXTENSIONS = [".png", ".webp", ".woff2"];
export const THEME_EXTENSIONS = [...TEXT_EXTENSIONS, ...BINARY_EXTENSIONS];

export const SETTINGS_POLICY: PathPolicy = { roots: [], extensions: [], writeFiles: [OVERLAY_FILE], readFiles: CONFIG_FILES };
export const themePolicy = (dir: string): PathPolicy => ({ roots: [dir], extensions: THEME_EXTENSIONS });

// allowedPath: the normalised path a policy lets be written, or 400 saying
// which input (`what`) and why — the only gate on what a publication writes.
export function allowedPath(raw: unknown, policy: PathPolicy, what = "path"): string {
  const v = checkPath(raw, policy, "write");
  if (!v.ok) throw new OpError("path_not_allowed", 400, `${what}: not a file this operation may write (${v.reason})`);
  return v.path;
}

export const isText = (path: string): boolean => TEXT_EXTENSIONS.some((e) => path.toLowerCase().endsWith(e));

export type ThemeLocation =
  | { ok: true; dir: string; template: string }
  | { ok: false; reason: "no_template" | "theme_dir_unknown" | "online_theme"; detail: string; template: string | null };

const text = (v: unknown): string | null => (typeof v === "string" ? v : typeof v === "number" ? String(v) : null);

// themeLocation: the theme folder named by the effective configuration.
export function themeLocation(state: ConfigState, eff: Doc): ThemeLocation {
  for (const key of ["template", "templates_dir", "online_theme"]) {
    if (key in state.unread) return { ok: false, reason: "theme_dir_unknown", template: null, detail: `${state.file}: ${key} is set, but its value could not be read (${state.unread[key]})` };
  }
  if (state.fileProblem && state.format !== null) return { ok: false, reason: "theme_dir_unknown", template: null, detail: state.fileProblem };
  const template = text(eff.template)?.trim() ?? "";
  if (!template) {
    return { ok: false, reason: "no_template", template: null, detail: "template is not set in the configuration (a theme given only on the ssg command line is unknown to the worker); set it in the settings" };
  }
  if (text(eff.online_theme)?.trim()) {
    return { ok: false, reason: "online_theme", template, detail: "the theme is downloaded at build time from online_theme: edit it in its own repository, or copy its files into this repository and remove online_theme" };
  }
  const dirRaw = text(eff.templates_dir) ?? "templates";
  if (dirRaw.startsWith("$")) return { ok: false, reason: "theme_dir_unknown", template, detail: "templates_dir is set from an environment variable at build time" };
  const dir = dirRaw.trim().replace(/^(?:\.\/)+/, "").replace(/\/+$/, "").replace(/^\.$/, ""); // "." = the root
  const v = normalizePath([dir, template].filter(Boolean).join("/"));
  if (!v.ok) return { ok: false, reason: "theme_dir_unknown", template, detail: `templates_dir and template do not name a folder inside the repository (${v.reason})` };
  return { ok: true, dir: v.path, template };
}

// TokensFile: the DESIGNER_TOKENS_FILE setting as the panel needs it — the
// path as configured and, when the panel cannot use it, why (it is then shown
// to the person instead of a silent fall back to the default lookup).
export interface TokensFile { path: string; problem: string | null }

// tokensFileSetting: null when the setting is unset or blank (the panel's own
// lookup applies). Otherwise a repository path of a .css file inside the theme
// folder, judged by the same policy that decides what the theme route may
// write — the panel saves token edits back to this file. Backslashes and
// schemes are refused outright, not normalised: a value that looks like a URL
// or a Windows path is a mistake to show, not to guess at.
export function tokensFileSetting(raw: unknown, dir: string, files: string[]): TokensFile | null {
  if (raw === undefined || raw === null || (typeof raw === "string" && !raw.trim())) return null;
  const path = typeof raw === "string" ? raw.trim() : String(raw);
  const refuse = (problem: string): TokensFile => ({ path, problem });
  if (typeof raw !== "string") return refuse("it is not a text value");
  if (path.includes("\\")) return refuse("use / as the separator, not a backslash");
  if (/^[a-z][a-z0-9+.-]*:/i.test(path)) return refuse("it is a URL, not a path inside the repository");
  const v = checkPath(path, themePolicy(dir), "write");
  if (!v.ok) return refuse(v.reason === "outside_roots" ? `it is not inside the theme folder ${dir}/` : `the path is not allowed (${v.reason})`);
  if (!v.path.toLowerCase().endsWith(".css")) return refuse("it is not a .css file");
  if (!files.includes(v.path)) return refuse(`there is no such file in the theme folder ${dir}/`);
  return { path: v.path, problem: null };
}

// exportHint: how to bring a theme that is not in the repository into it.
export const exportHint = (dir: string, template: string): string =>
  `the theme "${template}" is not in the repository at ${dir}/ — ssg uses its built-in copy and extracts it at build time. ` +
  `To edit it here, run ssg once locally with this configuration (it writes the theme's files to ${dir}/), commit that folder, then reload`;
