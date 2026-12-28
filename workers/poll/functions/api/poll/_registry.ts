// The poll registry the site build writes: every poll the site's pages
// declare in front matter, with its number of answers and closing time. The
// endpoint accepts votes only for these, so a poll is declared once, in the
// page. A leading underscore keeps this file out of the Pages route table.
//
// The build writes functions/_ssg-polls.json when workers/poll is in the
// site's workers: list (internal/generator/poll_registry.go). Pages Functions
// cannot read files at run time, so the file is imported and wrangler bundles
// it. The import is dynamic and caught, as core does with its module
// registry: a deploy built without it (the template copied by hand, an older
// ssg) still bundles, and the endpoint answers 503 not_configured.

import { isPollId } from "./_input";

export const REGISTRY_FORMAT = 1;
// MAX_ANSWERS matches the build's limit; a longer list is not a poll.
export const MAX_ANSWERS = 20;

export interface Poll {
  id: string;
  answers: number;
  closes: number | null; // milliseconds since the epoch; null = never
}

export type Polls = Map<string, Poll>;

const isObject = (v: unknown): v is Record<string, unknown> => typeof v === "object" && v !== null && !Array.isArray(v);

let override: { value: unknown } | null = null;

// useRegistry replaces the bundled registry (tests; undefined restores it).
export function useRegistry(value?: unknown): void {
  override = value === undefined ? null : { value };
}

const MISSING = Symbol("registry missing");

// importRegistry is the one place that names the file. The try/catch must
// stay lexically around the import: that is what makes esbuild (wrangler)
// leave an unresolvable import for run time instead of failing the build.
async function importRegistry(): Promise<unknown> {
  if (override) return override.value;
  try {
    // @ts-ignore -- the file exists only in a site build's output, never here.
    const mod = (await import("../../_ssg-polls.json", { with: { type: "json" } })) as { default: unknown };
    return mod.default;
  } catch {
    return MISSING;
  }
}

// readPoll checks one entry; a malformed one is left out, so only that poll
// answers unknown_poll.
function readPoll(raw: unknown): Poll | null {
  if (!isObject(raw) || !isPollId(raw.id)) return null;
  const answers = raw.answers;
  if (typeof answers !== "number" || !Number.isInteger(answers) || answers < 2 || answers > MAX_ANSWERS) return null;
  let closes: number | null = null;
  if (raw.closes !== undefined && raw.closes !== null) {
    closes = typeof raw.closes === "string" ? Date.parse(raw.closes) : Number.NaN;
    if (Number.isNaN(closes)) return null;
  }
  return { id: raw.id, answers, closes };
}

// readRegistry turns the file into a lookup, or null when it cannot be used:
// not a registry, or a format newer than this worker reads.
export function readRegistry(raw: unknown): Polls | null {
  if (!isObject(raw) || !Number.isInteger(raw.format) || (raw.format as number) > REGISTRY_FORMAT) return null;
  if (!Array.isArray(raw.polls)) return null;
  const polls: Polls = new Map();
  for (const entry of raw.polls) {
    const poll = readPoll(entry);
    if (poll) polls.set(poll.id, poll);
  }
  return polls;
}

// loadPolls returns the site's polls, or null when this deploy has no usable
// registry (the reason is logged: the response only says not_configured).
export async function loadPolls(): Promise<Polls | null> {
  const raw = await importRegistry();
  if (raw === MISSING) {
    console.error("poll: functions/_ssg-polls.json is not in this deploy — list workers/poll under workers: in .ssg.yaml and deploy the output of ssg build");
    return null;
  }
  const polls = readRegistry(raw);
  if (!polls) console.error("poll: functions/_ssg-polls.json is not a registry this worker reads — rebuild the site with the ssg release this template came with");
  return polls;
}

export const isOpen = (poll: Poll, now: number): boolean => poll.closes === null || now < poll.closes;
