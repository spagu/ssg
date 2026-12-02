// Copy guard for templates that carry the portable session verifier (CONTRACT.md, "Make your
// worker a consumer"). A template is scaffolded alone and cannot import from workers/auth, so it
// holds byte-identical copies; this test helper fails when a copy drifts from its source, and
// skips with a visible reason when workers/auth is not next to the template.
//
// Use: copy this file into your template's test/ directory as auth-copy-guard.ts (it guards
// itself too), then add one test file, e.g. test/auth-copies.test.ts:
//
//   import { guardCopies } from "./auth-copy-guard.ts";
//   guardCopies(import.meta.url, {
//     "../functions/api/comments/_session-verifier.ts": "session-verifier.ts",
//     "./auth-copy-guard.ts": "copy-guard.ts",
//   });
//
// Keys are the copies, relative to that test file; values are file names in workers/auth/portable/.
// By default the test file sits in workers/<template>/test/ (the source is found at ../../auth/portable/).
// A consumer elsewhere passes where the source is, relative to the test file, e.g. from apps/api/test/:
//   guardCopies(import.meta.url, pairs, { sourceDir: "../../../workers/auth/portable/" });
import { test } from "node:test";
import { existsSync, readFileSync } from "node:fs";

export const SOURCE_DIR = "../../auth/portable/";

export interface CopyCheck {
  skip: string | false; // the reason the check cannot run, or false
  problems: string[]; // one line per missing or drifted copy
}

// CopyOptions: sourceDir is workers/auth/portable/ relative to the test file (ends with "/").
export interface CopyOptions {
  sourceDir?: string;
}

// sourceName: how messages name the source. The default keeps its familiar name; any other
// directory is named as given, so a skip or a problem says where the guard actually looked.
const sourceName = (sourceDir: string) => (sourceDir === SOURCE_DIR ? "workers/auth/portable/" : sourceDir);

// compareCopies reads every pair and reports, without asserting (testable on its own).
export function compareCopies(testUrl: string, pairs: Record<string, string>, { sourceDir = SOURCE_DIR }: CopyOptions = {}): CopyCheck {
  const source = new URL(sourceDir, testUrl);
  const where = sourceName(sourceDir);
  if (!existsSync(source)) {
    const missing = sourceDir === SOURCE_DIR ? "workers/auth is not next to this template (scaffolded alone)" : `${where} is not there (relative to this test file)`;
    return { skip: `${missing}: portable verifier copies not checked`, problems: [] };
  }
  const problems: string[] = [];
  for (const [copy, name] of Object.entries(pairs)) {
    const copyUrl = new URL(copy, testUrl);
    const original = readFileSync(new URL(name, source));
    if (!existsSync(copyUrl)) problems.push(`${copy} is missing — copy ${where}${name} there`);
    else if (!readFileSync(copyUrl).equals(original)) problems.push(`${copy} differs from ${where}${name} — copy it again, never edit a copy`);
  }
  return { skip: false, problems };
}

// assertNoProblems throws one error listing every problem.
export function assertNoProblems(problems: string[]): void {
  if (problems.length) throw new Error(problems.join("\n"));
}

// guardCopies registers one node:test test: it fails listing every drifted copy, or is skipped
// with the reason when the source is not there. options as for compareCopies.
export function guardCopies(testUrl: string, pairs: Record<string, string>, options: CopyOptions = {}): void {
  const { skip, problems } = compareCopies(testUrl, pairs, options);
  test(`portable auth copies are byte-identical to ${sourceName(options.sourceDir ?? SOURCE_DIR)}`, { skip }, () => assertNoProblems(problems));
}
