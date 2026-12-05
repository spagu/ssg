// The sign-up path preview (#494), as pure functions over the answer of
// GET api/signup-preview: the state of the texts file, where each frame
// loads from, and where a test send goes.

import { query } from "../core/api.js";

// Each step is shown in both schemes, light first.
export const SCHEMES = ["light", "dark"];

// textsState: "unset" (no NEWSLETTER_MAIL_TEMPLATES: the built-in texts),
// "used", or "refused" (set, but the worker uses the built-in texts — the
// answer's texts.refused says why, as the worker logs it).
export function textsState(texts) {
  if (texts.used) return "used";
  return texts.refused ? "refused" : "unset";
}

// frameSrc: where one step's frame loads from, relative to the panel.
export const frameSrc = (lang, step, scheme) => "api/signup-preview/frame" + query({ lang, step, scheme });

// testTarget: the address a test send goes to without asking — the signed-in
// account's, in `auth` mode; null where the panel knows no address.
export const testTarget = (me) => (me.mode === "auth" && me.user && me.user.email ? me.user.email : null);

// sentMails counts the mails a test send would send (the welcome mail only
// when the site wrote one for the language).
export const sentMails = (steps) => steps.filter((s) => s.kind === "mail" && s.sent).length;
