// Reading the registry the site build writes (functions/_ssg-polls.json).
// Run from the repository root:
//   node --import ./workers/poll/test/resolve.mjs --test 'workers/poll/test/*.test.ts'
import { afterEach, test } from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { MAX_ANSWERS, isOpen, loadPolls, readRegistry } from "../functions/api/poll/_registry.ts";

const realError = console.error;
afterEach(() => {
  console.error = realError;
  delete process.env.POLL_REGISTRY_FILE;
});

test("readRegistry: polls by id, closing times in milliseconds", () => {
  const polls = readRegistry({ format: 1, polls: [{ id: "a", answers: 3, closes: "2027-01-03T23:00:00Z" }, { id: "b", answers: 2, closes: null }] });
  assert.deepEqual([...polls!.values()], [
    { id: "a", answers: 3, closes: Date.UTC(2027, 0, 3, 23) },
    { id: "b", answers: 2, closes: null },
  ]);
});

test("readRegistry: a malformed entry is left out, the rest kept", () => {
  const bad = [
    null,
    [],
    { id: "a b", answers: 2 },
    { id: "c", answers: 1 },
    { id: "d", answers: MAX_ANSWERS + 1 },
    { id: "e", answers: 2.5 },
    { id: "f", answers: "2" },
    { id: "g", answers: 2, closes: "soon" },
    { id: "h", answers: 2, closes: 5 },
  ];
  const polls = readRegistry({ format: 1, polls: [...bad, { id: "ok", answers: MAX_ANSWERS }] });
  assert.deepEqual([...polls!.keys()], ["ok"]);
});

test("readRegistry: not a registry, or a newer format, is unusable", () => {
  for (const raw of [null, [], "x", {}, { format: "1", polls: [] }, { format: 2, polls: [] }, { format: 1 }, { format: 1, polls: {} }]) {
    assert.equal(readRegistry(raw), null, JSON.stringify(raw));
  }
});

test("isOpen: before the closing time, or always without one", () => {
  assert.ok(isOpen({ id: "a", answers: 2, closes: null }, Date.now()));
  assert.ok(isOpen({ id: "a", answers: 2, closes: 1000 }, 999));
  assert.ok(!isOpen({ id: "a", answers: 2, closes: 1000 }, 1000));
});

test("loadPolls: without the file in the deploy, null and a log line that says how to fix it", async () => {
  const logs: string[] = [];
  console.error = (...a: unknown[]) => void logs.push(a.join(" "));
  assert.equal(await loadPolls(), null);
  assert.match(logs[0], /_ssg-polls\.json is not in this deploy.*workers\/poll/);
});

test("loadPolls: the file the build bundles", async () => {
  const dir = mkdtempSync(join(tmpdir(), "ssg-poll-"));
  try {
    const file = join(dir, "registry.json");
    writeFileSync(file, JSON.stringify({ format: 1, polls: [{ id: "bundled", answers: 2 }] }));
    process.env.POLL_REGISTRY_FILE = file;
    const polls = await loadPolls();
    assert.deepEqual(polls?.get("bundled"), { id: "bundled", answers: 2, closes: null });
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
});
