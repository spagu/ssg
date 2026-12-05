// The parts of the sign-up path view (#494): the state above the frames, the
// checklist, the lines the worker logs, and one step with its two frames.
// Each returns a node tree; views/signup.js puts them together.

import { h } from "../core/vnode.js";
import { SCHEMES, frameSrc, textsState } from "../models/signup.js";

const flag = (app, on, key) => h("span", { class: `flag ${on ? "on" : "off"}` }, app.t(key));
const code = (v) => h("code", null, v);
const lines = (list) => h("pre", { class: "mono signup-log", tabindex: "0" }, list.join("\n"));

function factList(rows) {
  return h("dl", { class: "facts" }, rows.map(([k, v]) => [h("dt", null, k), h("dd", null, v)]));
}

// texts: whether the site's file is in use, or the line that says why not.
function textsFact(app, texts) {
  const state = textsState(texts);
  if (state === "unset") return h("span", { class: "flag off" }, app.t("signup.texts.unset"));
  if (state === "used") return h("span", null, code(texts.path), " ", flag(app, true, "signup.texts.used"));
  return h("div", null, h("span", { class: "flag off bad" }, app.t("signup.texts.refused")), lines([texts.refused]));
}

// stateCard: the settings that decide what a reader gets.
export function stateCard(app, p) {
  const { t } = app;
  return h(
    "section",
    { class: "card", "aria-labelledby": "signup-state" },
    h("h2", { id: "signup-state" }, t("signup.state")),
    factList([
      [t("signup.texts"), textsFact(app, p.texts)],
      [t("signup.contrast"), p.contrast.length ? h("div", null, h("span", { class: "bad" }, t("signup.contrast.low", { count: p.contrast.length })), lines(p.contrast)) : flag(app, true, "signup.contrast.ok")],
      [t("signup.oneClick"), h("span", null, flag(app, p.confirmOnOpen, p.confirmOnOpen ? "set.on" : "set.off"), " ", t(p.confirmOnOpen ? "signup.oneClick.on" : "signup.oneClick.off"))],
      [t("signup.doubleOptIn"), p.doubleOptIn ? flag(app, true, "set.on") : h("span", { class: "flag off bad" }, t("signup.doubleOptIn.off"))],
      [t("signup.images"), p.imgSrc ? code(p.imgSrc) : flag(app, false, "signup.images.none")],
    ]),
  );
}

// checksCard: the two things the issue's checklist asks about, per language.
export function checksCard(app, p) {
  const { t } = app;
  const { confirmWithoutAsk, buttonMismatch } = p.checks;
  const found = confirmWithoutAsk.length + buttonMismatch.length;
  return h(
    "section",
    { class: "card", "aria-labelledby": "signup-checks" },
    h("h2", { id: "signup-checks" }, t("signup.checks")),
    found ? null : h("p", null, flag(app, true, "signup.checks.none")),
    confirmWithoutAsk.length ? h("p", null, t("signup.checks.noAsk", { languages: confirmWithoutAsk.join(", ") })) : null,
    buttonMismatch.length
      ? h("ul", { class: "signup-mismatch" }, buttonMismatch.map((m) => h("li", null, t("signup.checks.button", { language: m.language, mail: m.mail, page: m.page }))))
      : null,
  );
}

// logCard: every line the worker would log on this path, word for word.
export function logCard(app, p) {
  const { t } = app;
  return h(
    "section",
    { class: "card", "aria-labelledby": "signup-log" },
    h("h2", { id: "signup-log" }, t("signup.log")),
    p.warnings.length ? lines(p.warnings) : h("p", null, flag(app, true, "signup.log.none")),
  );
}

// caption: the step's number and name, and a mail's subject or "not sent".
function caption(app, step, n) {
  const { t } = app;
  const name = h("strong", null, `${n}. ${t(`signup.step.${step.id}`)}`);
  if (step.kind === "page") return h("figcaption", null, name, step.status === 200 ? null : h("span", { class: "muted" }, ` · HTTP ${step.status}`));
  if (!step.sent) return h("figcaption", null, name);
  return h("figcaption", null, name, h("span", null, " · ", t("signup.subject"), " ", h("q", null, step.subject)), step.html ? null : h("span", { class: "muted" }, ` · ${t("signup.textOnly")}`));
}

// stepFigure: one step, in the light and the dark scheme side by side, each in
// a phone-wide frame that runs nothing (an empty sandbox).
export function stepFigure(app, step, n, lang) {
  const { t } = app;
  const notSent = step.kind === "mail" && !step.sent;
  return h(
    "figure",
    { class: "card signup-step" },
    caption(app, step, n),
    notSent
      ? h("p", { class: "callout warning" }, t("signup.notSent"))
      : h(
          "div",
          { class: "signup-frames" },
          SCHEMES.map((scheme) =>
            h(
              "div",
              { class: "signup-frame-box" },
              h("p", { class: "signup-scheme" }, t(`signup.scheme.${scheme}`)),
              h("iframe", {
                src: frameSrc(lang, step.id, scheme),
                sandbox: "",
                title: t("signup.frame", { step: t(`signup.step.${step.id}`), scheme: t(`signup.scheme.${scheme}`) }),
                class: `signup-frame scheme-${scheme}`,
                width: "390",
                height: "560",
                loading: "lazy",
                referrerpolicy: "no-referrer",
              }),
            ),
          ),
        ),
  );
}
