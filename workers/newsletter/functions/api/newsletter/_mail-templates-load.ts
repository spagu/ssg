// Reads the site's own mail and page texts (#472) and the look of its pages
// (#475) from one JSON file among the
// site's static files, through the Pages ASSETS binding. A leading underscore
// keeps this file out of the Pages route table — it is imported, never served.
//
// Unset NEWSLETTER_MAIL_TEMPLATES: nothing is read and every text is the
// built-in one, as before. Anything else that goes wrong — no binding, a path
// that is not a site path, a status other than 200, a file too big, not JSON,
// a wrong shape — is one console.warn and the built-in texts: a sign-up or a
// confirm never fails because of this file. Read per request (sign-ups are
// rare), so a new deployment's file is used at once.

import type { Env } from "./_lib";
import { parseTemplates } from "./_mail-templates";
import type { MailTemplates } from "./_mail-templates";
import { contrastProblems, parseBrand } from "./_page-brand";
import type { PageBrand } from "./_page-brand";

// SiteTemplates is the whole file: the texts per language, and the look of
// the pages (#475) when the file has a "page" section.
export interface SiteTemplates {
  texts: MailTemplates;
  page?: PageBrand;
}

export const MAX_TEMPLATE_BYTES = 256 * 1024;

// A path on this site: one leading "/", no scheme, no "//" (another host), no
// backslash (some parsers read it as "/"), no query, fragment or whitespace.
const SITE_PATH = /^\/(?![/\\])[^\\?#\s]*$/;

// read returns the templates or what went wrong.
async function read(env: Env, request: Request, path: string): Promise<SiteTemplates | string> {
  if (!SITE_PATH.test(path)) return `${JSON.stringify(path)} is not a path on this site (it must start with a single "/")`;
  if (!env.ASSETS) return "the ASSETS binding is not available (not a Pages deployment?)";
  const res = await env.ASSETS.fetch(new Request(new URL(path, request.url)));
  if (res.status !== 200) return `${path} answered ${res.status}`;
  const declared = Number(res.headers.get("content-length") ?? "0");
  if (declared > MAX_TEMPLATE_BYTES) return `${path} is larger than ${MAX_TEMPLATE_BYTES} bytes`;
  const bytes = await res.arrayBuffer();
  if (bytes.byteLength > MAX_TEMPLATE_BYTES) return `${path} is larger than ${MAX_TEMPLATE_BYTES} bytes`;
  let parsed: unknown;
  try {
    parsed = JSON.parse(new TextDecoder().decode(bytes));
  } catch {
    return `${path} is not valid JSON`;
  }
  const texts = parseTemplates(parsed);
  if (typeof texts === "string") return `${path}: ${texts}`;
  const page = parseBrand((parsed as Record<string, unknown>).page);
  if (typeof page === "string") return `${path}: ${page}`;
  return page === undefined ? { texts } : { texts, page };
}

// TemplatesRead is one read of the file and every line it makes the worker
// log, word for word: `contrast` (the file is used anyway) and `refused` (it is
// not, and the built-in texts are). The sign-up path logs them; the panel's
// preview of that path (#494) shows them.
export interface TemplatesRead {
  site: SiteTemplates | null;
  contrast: string[];
  refused: string | null;
}

// readMailTemplates reads the file and names what the worker would log. It
// never throws; unset NEWSLETTER_MAIL_TEMPLATES is no file and no line.
export async function readMailTemplates(env: Env, request: Request): Promise<TemplatesRead> {
  const path = env.NEWSLETTER_MAIL_TEMPLATES;
  if (!path) return { site: null, contrast: [], refused: null };
  let result: SiteTemplates | string;
  try {
    result = await read(env, request, path);
  } catch (e) {
    result = `reading ${path} failed: ${e instanceof Error ? e.message : String(e)}`;
  }
  if (typeof result === "string") return { site: null, contrast: [], refused: `newsletter: NEWSLETTER_MAIL_TEMPLATES not used, the built-in texts are: ${result}` };
  // Low contrast is the site owner's call: said once per read, still used.
  return { site: result, contrast: contrastProblems(result.page ?? {}).map((p) => `newsletter: NEWSLETTER_MAIL_TEMPLATES ${p}`), refused: null };
}

// loadMailTemplates returns the site's templates, or null for the built-in
// texts, and logs what readMailTemplates names. It never throws.
export async function loadMailTemplates(env: Env, request: Request): Promise<SiteTemplates | null> {
  const { site, contrast, refused } = await readMailTemplates(env, request);
  for (const line of contrast) console.warn(line);
  if (refused) console.warn(refused);
  return site;
}
