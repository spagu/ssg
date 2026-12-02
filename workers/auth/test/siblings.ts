// #477: some auth tests read the module.json of other templates (newsletter-ui, comments,
// designer-ui, ...). In the ssg repository they are always next to workers/auth; a site that
// scaffolded only `auth` has none of them, and those tests are skipped with a visible reason,
// as the copy checks are. In the repository a missing sibling is never skipped: the test runs
// and fails loudly, so a renamed or removed template cannot silence it.
import { existsSync } from "node:fs";

const WORKERS = new URL("../../", import.meta.url);

// siblingsSkip: false when the tests may run (every named template has a module.json next to
// workers/auth, or this is the ssg repository: cmd/ssg/ beside workers/), otherwise the skip reason.
export function siblingsSkip(names: readonly string[], workers: URL = WORKERS): string | false {
  const absent = names.filter((n) => !existsSync(new URL(`${n}/module.json`, workers)));
  if (!absent.length || existsSync(new URL("../cmd/ssg/", workers))) return false;
  return `${absent.map((n) => `workers/${n}`).join(", ")} not next to workers/auth (scaffolded alone): check not run`;
}
