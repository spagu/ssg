// The sign-up path as a reader gets it (#494): the two mails and the five
// pages, from the site's own texts and settings, rendered by the `newsletter`
// template on the site; above them what decides them, the checklist, and the
// lines the worker logs. A test send mails the two mails to the admin.
//
// The frames each load their own document (api/signup-preview/frame) with
// the page's own Content-Security-Policy, in an empty sandbox: nothing in them
// runs, posts or navigates the panel, and the preview changes nothing.

import { href } from "../core/router.js";
import { h, mount } from "../core/vnode.js";
import { sentMails, testTarget } from "../models/signup.js";
import { busy, errorBlock, loading, pageHead } from "./ui.js";
import { checksCard, logCard, stateCard, stepFigure } from "./signup-parts.js";

// testBox: "send these two mails to me" — to the signed-in address in `auth`
// mode, else to an address typed here (as a campaign's test send).
export function testBox(app, p, lang) {
  const { t, api } = app;
  if (!app.can("signupTest")) return null;
  const count = sentMails(p.steps);
  const target = testTarget(app.me);
  const refs = {};
  const send = async (e) => {
    const to = target ?? refs.to.value.trim();
    if (!target && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(to)) return app.notify(t("test.badTo"), "critical");
    const r = await busy(app, e.currentTarget, () => api.post("signup-preview/test", { language: lang, to }));
    if (r) app.notify(t("signup.test.done", { count: r.sent.length, to: r.to }));
  };
  return h(
    "section",
    { class: "card", "aria-labelledby": "signup-test" },
    h("h2", { id: "signup-test" }, t("signup.test")),
    h("p", null, t("signup.test.lead", { count })),
    target ? null : h("div", { class: "field" }, h("label", { for: "signup-to" }, t("test.to")), h("input", { id: "signup-to", type: "email", autocomplete: "email", ref: (el) => (refs.to = el) })),
    h("button", { type: "button", class: "btn btn-primary", disabled: !p.doubleOptIn, on: { click: send } }, target ? t("signup.test.me", { to: target }) : t("signup.test.go")),
    p.doubleOptIn ? null : h("p", { class: "hint" }, t("signup.test.off")),
  );
}

// languageField: the language the path is shown in; a change is a new address.
function languageField(app, p) {
  return h(
    "div",
    { class: "field inline" },
    h("label", { for: "signup-lang" }, app.t("preview.language")),
    h(
      "select",
      { id: "signup-lang", on: { change: (e) => app.go(href("signup", {}, { lang: e.target.value })) } },
      p.languages.map((l) => h("option", { value: l, selected: l === p.language }, app.has(`pref.lang.${l}`) ? app.t(`pref.lang.${l}`) : l)),
    ),
  );
}

// content is the whole view for one answer.
export function content(app, p) {
  const { t } = app;
  return [
    pageHead(app, t("signup.title"), { lead: t("signup.lead"), actions: languageField(app, p) }),
    h("div", { class: "settings-grid" }, stateCard(app, p), checksCard(app, p), logCard(app, p), testBox(app, p, p.language)),
    h("h2", { class: "signup-steps-title" }, t("signup.steps", { language: app.has(`pref.lang.${p.language}`) ? t(`pref.lang.${p.language}`) : p.language })),
    h("div", { class: "signup-steps" }, p.steps.map((s, i) => stepFigure(app, s, i + 1, p.language))),
  ];
}

// load asks for the path in `lang`; a language the site's template does not
// speak (the panel's own may be one) falls back to English.
export async function load(api, lang) {
  try {
    return await api.get("signup-preview", { lang });
  } catch (e) {
    if (e.code !== "invalid_language" || lang === "en") throw e;
    return api.get("signup-preview", { lang: "en" });
  }
}

export default async function signup(app, root, r) {
  const { t, api } = app;
  mount(root, [pageHead(app, t("signup.title"), { lead: t("signup.lead") }), loading(app)]);
  try {
    mount(root, content(app, await load(api, r.query.lang || app.lang)));
  } catch (e) {
    mount(root, [pageHead(app, t("signup.title")), errorBlock(app, e, () => signup(app, root, r))]);
  }
}
