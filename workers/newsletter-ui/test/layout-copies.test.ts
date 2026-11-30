// The `newsletter` template sends its confirmation and welcome mails (#472) in
// the same frame as campaigns, through copies it carries (a scaffolded
// template cannot import from this worker):
//   _layout.ts  = src/render-layout.ts, with only its import pointed at _escape.ts;
//   _escape.ts  = holds src/render-entities.ts's escapeHtml, word for word.
// This fails when a copy drifts. In a scaffolded copy without
// workers/newsletter next to it, it is skipped with a reason.
import { test } from "node:test";
import assert from "node:assert/strict";
import { existsSync, readFileSync } from "node:fs";

const COPIES = new URL("../../newsletter/functions/api/newsletter/", import.meta.url);
const SRC = new URL("../src/", import.meta.url);
const skip = existsSync(COPIES) ? false : "workers/newsletter is not next to this worker (scaffolded alone): frame copies not compared";

const read = (base: URL, name: string): string => readFileSync(new URL(name, base), "utf8");

test("the newsletter template's _layout.ts is render-layout.ts with only its import changed", { skip }, () => {
  const original = read(SRC, "render-layout.ts");
  const importLine = 'import { escapeHtml } from "./render-entities";';
  assert.ok(original.includes(importLine), "render-layout.ts no longer imports escapeHtml as the guard expects — update the guard");
  const expected = original.replace(importLine, 'import { escapeHtml } from "./_escape";');
  assert.equal(read(COPIES, "_layout.ts"), expected, "copy src/render-layout.ts to workers/newsletter/functions/api/newsletter/_layout.ts again (import from ./_escape)");
});

test("the newsletter template's _escape.ts carries render-entities.ts's escapeHtml word for word", { skip }, () => {
  const block = /\/\/ escapeHtml makes[\s\S]*?\nexport function escapeHtml[\s\S]*?\n}\n/;
  const original = block.exec(read(SRC, "render-entities.ts"))?.[0];
  assert.ok(original, "escapeHtml not found in render-entities.ts — update the guard");
  assert.ok(read(COPIES, "_escape.ts").includes(original), "copy escapeHtml from src/render-entities.ts to _escape.ts again");
});
