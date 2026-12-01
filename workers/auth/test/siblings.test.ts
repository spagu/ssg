// #477: tests reading other templates skip only in a site that scaffolded auth without them,
// never in the ssg repository.
import { test } from "node:test";
import assert from "node:assert/strict";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { pathToFileURL } from "node:url";
import { siblingsSkip } from "./siblings.ts";

test("siblingsSkip: runs when the templates are there, skips with their names in a lone site, never skips in the repository", () => {
  const root = mkdtempSync(join(tmpdir(), "auth-siblings-"));
  try {
    const workers = pathToFileURL(join(root, "workers") + "/");
    mkdirSync(join(root, "workers/auth"), { recursive: true });
    mkdirSync(join(root, "workers/comments"), { recursive: true });
    writeFileSync(join(root, "workers/comments/module.json"), "{}");
    assert.equal(siblingsSkip(["comments"], workers), false, "present: runs");
    assert.equal(
      siblingsSkip(["comments", "designer-ui", "newsletter-ui"], workers),
      "workers/designer-ui, workers/newsletter-ui not next to workers/auth (scaffolded alone): check not run",
    );
    mkdirSync(join(root, "cmd/ssg"), { recursive: true });
    assert.equal(siblingsSkip(["designer-ui"], workers), false, "in the repository a missing template fails the test instead");
  } finally {
    rmSync(root, { recursive: true, force: true });
  }
  assert.equal(siblingsSkip(["auth"]), false, "by default it looks next to this workers/auth, which is always there");
});
