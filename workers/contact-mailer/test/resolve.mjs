// Lets Node run the worker's TypeScript as wrangler bundles it (#501): the
// modules import each other without a file extension ("./mime"), which esbuild
// resolves and Node does not, and `cloudflare:email` exists only in the
// Workers runtime — here it resolves to the stand-in next to this file.
// Register it with --import, from the repository root:
//
//   node --import ./workers/contact-mailer/test/resolve.mjs --test 'workers/contact-mailer/test/*.test.ts'
import { registerHooks } from "node:module";

const emailStandIn = new URL("./cloudflare-email.mjs", import.meta.url).href;

registerHooks({
  resolve(specifier, context, next) {
    if (specifier === "cloudflare:email") return { url: emailStandIn, shortCircuit: true };
    try {
      return next(specifier, context);
    } catch (err) {
      if (specifier.startsWith(".") && !/\.[cm]?[jt]s$/.test(specifier)) return next(specifier + ".ts", context);
      throw err;
    }
  },
});
