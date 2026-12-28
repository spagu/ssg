// Lets Node run the worker's TypeScript as Pages bundles it: the functions
// import each other without a file extension ("./_lib"), which esbuild
// resolves and Node does not. Register it with --import:
//
//   node --import ./workers/poll/test/resolve.mjs --test 'workers/poll/test/*.test.ts'
//
// The registry (functions/_ssg-polls.json) exists only in a site build's
// output. While POLL_REGISTRY_FILE names a file, the registry import resolves
// to it, so a test can run the bundled path; unset, the import fails as it
// does in a deploy built without the registry.
import { registerHooks } from "node:module";
import { pathToFileURL } from "node:url";

registerHooks({
  resolve(specifier, context, next) {
    if (specifier.endsWith("/_ssg-polls.json") && process.env.POLL_REGISTRY_FILE) {
      return { url: pathToFileURL(process.env.POLL_REGISTRY_FILE).href, format: "json", shortCircuit: true };
    }
    try {
      return next(specifier, context);
    } catch (err) {
      if (specifier.startsWith(".") && !/\.[cm]?[jt]s$/.test(specifier)) return next(specifier + ".ts", context);
      throw err;
    }
  },
});
