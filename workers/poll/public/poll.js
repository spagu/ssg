/*
 * ssg poll — the page side of workers/poll, dependency-free.
 *
 * Enhances every <section data-ssg-poll="<id>"> (partials/poll.html) and every
 * strip <p data-ssg-poll-strip="<id>"> (partials/poll-strip.html). It asks
 * /api/poll for the poll's state, shows the form or the result, and sends a
 * vote only when the visitor presses the button: a link such as
 * /post/?o=2#poll pre-selects the second answer and never votes, because mail
 * scanners open every link in a message.
 *
 * Nothing identifies the voter. This browser keeps its own answer in
 * localStorage, only to show the result instead of a second form.
 *
 * Optional config, as for the other ssg widgets:
 *   <script id="ssg-poll-config" type="application/json">
 *     { "defaultLang": "en", "endpoint": "/api/poll", "sitekey": "0x…",
 *       "i18n": { "en": { "vote": "Send my answer" } } }
 *   </script>
 */
(function () {
  "use strict";

  var STRINGS = {
    en: {
      legend: "Choose one answer", vote: "Vote", sending: "Sending your vote…", choose: "Choose an answer first.",
      thanks: "Thank you for voting.", closed: "This poll is closed.", mine: "your answer",
      votes: { one: "{n} vote", other: "{n} votes" }, results: "Results",
      stripAnswer: "Answer the poll ↓", stripResults: "See the poll results",
      captcha_failed: "The anti-spam check did not pass. Please try again.",
      invalid_choice: "That answer is not on the list.", unknown_poll: "This poll is not available.",
      rate_limited: "Too many attempts. Please wait a minute and try again.",
      error: "Something went wrong. Please try again later.",
    },
    pl: {
      legend: "Wybierz jedną odpowiedź", vote: "Głosuj", sending: "Wysyłam głos…", choose: "Najpierw wybierz odpowiedź.",
      thanks: "Dziękujemy za głos.", closed: "Ankieta jest zamknięta.", mine: "Twoja odpowiedź",
      votes: { one: "{n} głos", few: "{n} głosy", many: "{n} głosów", other: "{n} głosu" }, results: "Wyniki",
      stripAnswer: "Odpowiedz na ankietę ↓", stripResults: "Zobacz wyniki ankiety",
      captcha_failed: "Weryfikacja antyspamowa nie powiodła się. Spróbuj ponownie.",
      invalid_choice: "Tej odpowiedzi nie ma na liście.", unknown_poll: "Ta ankieta jest niedostępna.",
      rate_limited: "Zbyt wiele prób. Odczekaj minutę i spróbuj ponownie.",
      error: "Coś poszło nie tak. Spróbuj ponownie później.",
    },
    hi: {
      legend: "एक जवाब चुनें", vote: "वोट दें", sending: "आपका वोट भेजा जा रहा है…", choose: "पहले एक जवाब चुनें।",
      thanks: "वोट देने के लिए धन्यवाद।", closed: "यह पोल बंद हो चुका है।", mine: "आपका जवाब",
      votes: { one: "{n} वोट", other: "{n} वोट" }, results: "नतीजे",
      stripAnswer: "पोल का जवाब दें ↓", stripResults: "पोल के नतीजे देखें",
      captcha_failed: "स्पैम-रोधी जाँच सफल नहीं हुई। कृपया फिर से प्रयास करें।",
      invalid_choice: "यह जवाब सूची में नहीं है।", unknown_poll: "यह पोल उपलब्ध नहीं है।",
      rate_limited: "बहुत अधिक प्रयास। कृपया एक मिनट रुककर फिर से प्रयास करें।",
      error: "कुछ गड़बड़ हो गई। कृपया बाद में फिर से प्रयास करें।",
    },
    de: {
      legend: "Wählen Sie eine Antwort", vote: "Abstimmen", sending: "Ihre Stimme wird gesendet…", choose: "Bitte wählen Sie zuerst eine Antwort.",
      thanks: "Vielen Dank für Ihre Stimme.", closed: "Diese Umfrage ist beendet.", mine: "Ihre Antwort",
      votes: { one: "{n} Stimme", other: "{n} Stimmen" }, results: "Ergebnis",
      stripAnswer: "Zur Umfrage ↓", stripResults: "Ergebnis der Umfrage ansehen",
      captcha_failed: "Die Spam-Prüfung ist fehlgeschlagen. Bitte versuchen Sie es erneut.",
      invalid_choice: "Diese Antwort steht nicht zur Auswahl.", unknown_poll: "Diese Umfrage ist nicht verfügbar.",
      rate_limited: "Zu viele Versuche. Bitte warten Sie eine Minute.",
      error: "Etwas ist schiefgelaufen. Bitte versuchen Sie es später erneut.",
    },
    fr: {
      legend: "Choisissez une réponse", vote: "Voter", sending: "Envoi de votre vote…", choose: "Choisissez d'abord une réponse.",
      thanks: "Merci pour votre vote.", closed: "Ce sondage est clos.", mine: "votre réponse",
      votes: { one: "{n} vote", other: "{n} votes" }, results: "Résultats",
      stripAnswer: "Répondre au sondage ↓", stripResults: "Voir les résultats du sondage",
      captcha_failed: "La vérification anti-spam a échoué. Réessayez.",
      invalid_choice: "Cette réponse ne figure pas dans la liste.", unknown_poll: "Ce sondage n'est pas disponible.",
      rate_limited: "Trop de tentatives. Patientez une minute avant de réessayer.",
      error: "Une erreur est survenue. Réessayez plus tard.",
    },
  };
  var TURNSTILE = "https://challenges.cloudflare.com/turnstile/v0/api.js";

  function readConfig() {
    var el = document.getElementById("ssg-poll-config");
    if (!el) return {};
    try {
      return JSON.parse(el.textContent || "{}");
    } catch (e) {
      console.warn("ssg-poll: invalid config JSON", e);
      return {};
    }
  }

  // strings follows <html lang> (or the element's own lang), then defaultLang,
  // then English; i18n.<lang> overrides single keys.
  function strings(cfg, el) {
    var tag = (el.getAttribute("lang") || document.documentElement.getAttribute("lang") || "").slice(0, 2).toLowerCase();
    var i18n = cfg.i18n || {};
    var pick = STRINGS[tag] || i18n[tag] ? tag : cfg.defaultLang || "en";
    var t = Object.assign({}, STRINGS.en, STRINGS[pick] || {}, i18n[pick] || {});
    t.lang = pick;
    return t;
  }

  // localize puts the messages into every [data-poll-msg] inside root.
  function localize(root, t) {
    root.querySelectorAll("[data-poll-msg]").forEach(function (el) {
      var text = t[el.getAttribute("data-poll-msg")];
      if (typeof text === "string") el.textContent = text;
    });
  }

  function countText(t, n) {
    var rule = typeof Intl === "object" && Intl.PluralRules ? new Intl.PluralRules(t.lang).select(n) : "other";
    return (t.votes[rule] || t.votes.other).replace("{n}", String(n));
  }

  // percentages: whole numbers that add up to 100 (largest remainder); ties
  // go to the earlier answer.
  function percentages(counts) {
    var total = counts.reduce(function (a, b) { return a + b; }, 0);
    if (!total) return counts.map(function () { return 0; });
    var out = counts.map(function (c) { return Math.floor((c * 100) / total); });
    var left = 100 - out.reduce(function (a, b) { return a + b; }, 0);
    counts.map(function (c, i) { return { i: i, rest: (c * 100) % total }; })
      .sort(function (a, b) { return b.rest - a.rest || a.i - b.i; })
      .slice(0, left)
      .forEach(function (r) { out[r.i] += 1; });
    return out;
  }

  function remembered(id) {
    try {
      var v = window.localStorage.getItem("ssg-poll:" + id);
      return v === null ? null : Number(v);
    } catch (e) { return null; }
  }

  function remember(id, choice) {
    try { window.localStorage.setItem("ssg-poll:" + id, String(choice)); } catch (e) { /* storage off: the form shows again next time */ }
  }

  // loadTurnstile resolves with window.turnstile, adding the script only when
  // the page has none: a newsletter form's script on the same page is reused.
  var turnstileLoading = null;
  function loadTurnstile() {
    if (window.turnstile) return Promise.resolve(window.turnstile);
    if (!turnstileLoading) {
      turnstileLoading = new Promise(function (resolve, reject) {
        var s = document.querySelector('script[src^="' + TURNSTILE + '"]');
        var add = !s;
        if (add) s = document.createElement("script");
        s.addEventListener("load", function () { return window.turnstile ? resolve(window.turnstile) : reject(new Error("turnstile")); });
        s.addEventListener("error", function () { turnstileLoading = null; reject(new Error("turnstile")); });
        if (add) { s.src = TURNSTILE; s.async = true; document.head.appendChild(s); }
      });
    }
    return turnstileLoading;
  }

  function siteKey(cfg, section) {
    var widget = document.querySelector(".cf-turnstile[data-sitekey]");
    return section.getAttribute("data-sitekey") || cfg.sitekey || (widget && widget.getAttribute("data-sitekey")) || "";
  }

  // announce tells the page how a vote ended (a bubbling ssg:poll event, as
  // newsletter.js sends ssg:newsletter); a throwing listener cannot break the poll.
  function announce(section, detail) {
    if (typeof CustomEvent !== "function") return;
    try { section.dispatchEvent(new CustomEvent("ssg:poll", { bubbles: true, detail: detail })); } catch (e) { /* listener error */ }
  }

  // showResults replaces the form with the counts: a percentage and a bar per
  // answer, this browser's answer marked in words, not by colour alone.
  function showResults(ui, state, mine) {
    var pct = percentages(state.counts);
    var list = ui.results;
    list.replaceChildren();
    ui.labels.forEach(function (label, i) {
      if (i >= pct.length) return;
      var li = document.createElement("li");
      li.className = "ssg-poll-row" + (i === mine ? " is-mine" : "");
      var name = document.createElement("span");
      name.className = "ssg-poll-label";
      name.textContent = label + (i === mine ? " (" + ui.t.mine + ")" : "");
      var value = document.createElement("span");
      value.className = "ssg-poll-pct";
      value.textContent = pct[i] + "%";
      var bar = document.createElement("span");
      bar.className = "ssg-poll-bar";
      bar.setAttribute("aria-hidden", "true");
      var fill = document.createElement("span");
      fill.className = "ssg-poll-fill";
      fill.style.width = pct[i] + "%";
      bar.appendChild(fill);
      li.append(name, value, bar);
      list.appendChild(li);
    });
    ui.form.hidden = true;
    list.hidden = false;
    ui.total.hidden = false;
    ui.total.textContent = (state.open ? "" : ui.t.closed + " ") + countText(ui.t, state.total);
    document.querySelectorAll('[data-ssg-poll-strip="' + ui.id + '"] [data-poll-msg]').forEach(function (a) {
      a.textContent = ui.t.stripResults;
    });
    return ui.labels.slice(0, pct.length).map(function (l, i) { return l + " " + pct[i] + "%"; }).join(", ");
  }

  // preselect ticks the answer a link names (?o=2 is the second), never voting.
  function preselect(ui) {
    var o = Number(new URLSearchParams(location.search).get("o"));
    var input = ui.inputs[o - 1];
    if (input) input.checked = true;
  }

  function enhance(section, cfg) {
    var ui = {
      id: section.getAttribute("data-ssg-poll"),
      t: strings(cfg, section),
      form: section.querySelector("[data-poll-form]"),
      button: section.querySelector("[data-poll-submit]"),
      results: section.querySelector("[data-poll-results]"),
      total: section.querySelector("[data-poll-total]"),
      status: section.querySelector("[data-poll-status]"),
      captcha: section.querySelector("[data-poll-captcha]"),
      inputs: Array.prototype.slice.call(section.querySelectorAll('input[name="choice"]')),
      labels: [],
    };
    ui.labels = Array.prototype.map.call(section.querySelectorAll("[data-poll-answer]"), function (el) { return el.textContent.trim(); });
    var endpoint = cfg.endpoint || "/api/poll";
    var source = new URLSearchParams(location.search).get("utm_source") || "";
    var say = function (msg) { ui.status.textContent = msg; };
    var widget = null, captchaReady = null, token = "", choice = null, pending = false;
    localize(section, ui.t);
    preselect(ui);

    function finish(res, body) {
      if (res.ok && body.counts) {
        remember(ui.id, choice);
        say(ui.t.thanks + " " + ui.t.results + ": " + showResults(ui, body, choice));
        announce(section, { ok: true, id: ui.id, choice: choice });
        return;
      }
      if (res.status === 409 && body.counts) say(ui.t.closed + " " + ui.t.results + ": " + showResults(ui, body, null));
      else say(res.status === 429 ? ui.t.rate_limited : ui.t[body.error] || ui.t.error);
      ui.button.disabled = false;
      announce(section, { ok: false, id: ui.id, status: res.status, error: body.error || "error" });
    }

    function send() {
      var tok = token;
      token = "";
      pending = false;
      fetch(endpoint, {
        method: "POST",
        headers: { "content-type": "application/json", accept: "application/json" },
        body: JSON.stringify({ id: ui.id, choice: choice, token: tok, source: source }),
      })
        .then(function (res) {
          return res.json().catch(function () { return {}; }).then(function (body) { finish(res, body); });
        })
        .catch(function () { finish({ ok: false, status: 0 }, { error: "network" }); })
        .then(function () {
          try { window.turnstile.reset(widget); } catch (e) { /* the next token comes from a fresh challenge */ }
        });
    }

    // captcha renders the Turnstile widget once, on first use of the form;
    // every token it hands over is used for at most one vote.
    function captcha() {
      if (!captchaReady) {
        captchaReady = loadTurnstile().then(function (ts) {
          widget = ts.render(ui.captcha, {
            sitekey: siteKey(cfg, section),
            appearance: "interaction-only",
            language: ui.t.lang,
            callback: function (tok) { token = tok; if (pending) send(); },
            "expired-callback": function () { token = ""; },
            "error-callback": function () {
              if (pending) { pending = false; finish({ ok: false, status: 0 }, { error: "captcha_failed" }); }
            },
          });
        });
        captchaReady.catch(function () { captchaReady = null; });
      }
      return captchaReady;
    }

    ui.form.addEventListener("focusin", function () { captcha().catch(function () { /* retried on submit */ }); });
    ui.form.addEventListener("submit", function (e) {
      e.preventDefault();
      var picked = ui.inputs.filter(function (i) { return i.checked; })[0];
      if (!picked) return say(ui.t.choose);
      choice = Number(picked.value);
      ui.button.disabled = true;
      pending = true;
      say(ui.t.sending);
      captcha().then(
        function () { if (pending && token) send(); },
        function () { pending = false; finish({ ok: false, status: 0 }, { error: "captcha_failed" }); },
      );
    });

    fetch(endpoint + "?id=" + encodeURIComponent(ui.id), { headers: { accept: "application/json" } })
      .then(function (res) { return res.ok ? res.json() : null; })
      .catch(function () { return null; })
      .then(function (state) {
        var mine = remembered(ui.id);
        if (state && state.counts && (!state.open || mine !== null)) showResults(ui, state, mine);
        else ui.button.disabled = false;
      });
  }

  function boot() {
    var cfg = readConfig();
    document.querySelectorAll("[data-ssg-poll-strip]").forEach(function (p) { localize(p, strings(cfg, p)); });
    document.querySelectorAll("[data-ssg-poll]").forEach(function (s) { enhance(s, cfg); });
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", boot);
  } else {
    boot();
  }
})();
