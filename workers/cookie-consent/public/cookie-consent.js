/*
 * ssg cookie consent — GDPR / ePrivacy / UK PECR compliant, dependency-free.
 *
 * Design points that make it compliant rather than decorative:
 *   - PRIOR consent: a non-necessary <script type="text/plain"
 *     data-consent-category="analytics"> does not run until its category is
 *     granted. Nothing non-essential fires before a choice.
 *   - Reject is as easy as accept: "Reject all" sits beside "Accept all".
 *   - No pre-ticked boxes: non-necessary toggles start off, except a category
 *     the site owner set to mode "opt-out" for the visitor's country.
 *   - Withdrawable: any [data-cookie-settings] element (or ssgConsent.open())
 *     reopens the dialog to change or revoke.
 *   - Expiry + versioning: consent is re-asked after expiryDays or when the
 *     policy version changes.
 *   - Google Consent Mode v2 signals and a `ssg:consent` event are emitted so
 *     tag managers react to the choice.
 *
 * Configuration is an inline JSON tag the page renders:
 *   <script id="ssg-consent-config" type="application/json">{...}</script>
 * See the worker README for the full schema.
 */
(function () {
  "use strict";

  var COOKIE = "ssg_consent";

  // Categories treated as granted for this page view only (outsideRegion
  // "grant"). In memory: never stored, never logged.
  var implied = [];

  // Opt-out categories that apply to this visitor while no valid choice is
  // stored: their dialog toggles start on. Emptied by an explicit choice.
  var optOutIds = [];

  var DEFAULTS = {
    version: "1",
    policyUrl: "/cookie-policy/",
    position: "bottom", // "bottom" (default) | "top" | "center"
    geoMode: "always", // "always" | "edge" (calls /api/consent/geo)
    geoEndpoint: "/api/consent/geo",
    outsideRegion: "deny", // "deny" | "grant": what runs where geoMode "edge" says no banner
    logEndpoint: "", // optional; POST a proof-of-consent record
    statsEndpoint: "", // optional; POST anonymous banner counts, e.g. "/api/consent/stats"
    expiryDays: 180,
    gpc: "ignore", // "ignore" | "honor": treat navigator.globalPrivacyControl as a refusal
    gpcCategories: ["marketing"], // categories never granted while gpc is honoured
    defaultLang: "en",
    categories: [
      { id: "necessary", required: true },
      { id: "analytics" },
      { id: "marketing" },
    ],
    i18n: {},
  };

  var STRINGS = {
    en: {
      title: "We value your privacy",
      body: "We use cookies to run this site and, with your consent, to measure traffic and improve it. You can accept, reject, or choose per category.",
      acceptAll: "Accept all", rejectAll: "Reject all", save: "Save choices",
      manage: "Manage cookies", policy: "Cookie policy", close: "Close",
      necessary: "Strictly necessary", necessary_d: "Required for the site to work. Always on.",
      analytics: "Analytics", analytics_d: "Helps us understand how the site is used.",
      marketing: "Marketing", marketing_d: "Used to personalise ads and measure campaigns.",
      preferences: "Preferences", preferences_d: "Remembers choices like language or region.",
      colName: "Name", colProvider: "Provider", colPurpose: "Purpose", colDuration: "Duration",
      gpcNote: "Off: your browser sends a Global Privacy Control signal.",
    },
    pl: {
      title: "Szanujemy Twoją prywatność",
      body: "Używamy plików cookie do działania strony i — za Twoją zgodą — do pomiaru ruchu i ulepszeń. Możesz zaakceptować, odrzucić lub wybrać per kategoria.",
      acceptAll: "Akceptuj wszystkie", rejectAll: "Odrzuć wszystkie", save: "Zapisz wybór",
      manage: "Ustawienia cookie", policy: "Polityka cookie", close: "Zamknij",
      necessary: "Niezbędne", necessary_d: "Wymagane do działania strony. Zawsze włączone.",
      analytics: "Analityczne", analytics_d: "Pomagają zrozumieć, jak korzystasz ze strony.",
      marketing: "Marketingowe", marketing_d: "Personalizacja reklam i pomiar kampanii.",
      preferences: "Preferencje", preferences_d: "Zapamiętują wybory, np. język lub region.",
      colName: "Nazwa", colProvider: "Dostawca", colPurpose: "Cel", colDuration: "Czas przechowywania",
      gpcNote: "Wyłączone: Twoja przeglądarka wysyła sygnał Global Privacy Control.",
    },
    de: {
      title: "Ihre Privatsphäre ist uns wichtig",
      body: "Wir verwenden Cookies für den Betrieb der Website und – mit Ihrer Einwilligung – zur Messung und Verbesserung. Sie können akzeptieren, ablehnen oder je Kategorie wählen.",
      acceptAll: "Alle akzeptieren", rejectAll: "Alle ablehnen", save: "Auswahl speichern",
      manage: "Cookie-Einstellungen", policy: "Cookie-Richtlinie", close: "Schließen",
      necessary: "Unbedingt erforderlich", necessary_d: "Für den Betrieb nötig. Immer aktiv.",
      analytics: "Statistik", analytics_d: "Hilft zu verstehen, wie die Website genutzt wird.",
      marketing: "Marketing", marketing_d: "Personalisierte Werbung und Kampagnenmessung.",
      preferences: "Präferenzen", preferences_d: "Merkt sich Optionen wie Sprache oder Region.",
      colName: "Name", colProvider: "Anbieter", colPurpose: "Zweck", colDuration: "Speicherdauer",
      gpcNote: "Aus: Ihr Browser sendet ein Global-Privacy-Control-Signal.",
    },
    fr: {
      title: "Nous respectons votre vie privée",
      body: "Nous utilisons des cookies pour faire fonctionner le site et, avec votre consentement, pour mesurer l'audience et l'améliorer. Vous pouvez accepter, refuser ou choisir par catégorie.",
      acceptAll: "Tout accepter", rejectAll: "Tout refuser", save: "Enregistrer",
      manage: "Gérer les cookies", policy: "Politique cookies", close: "Fermer",
      necessary: "Strictement nécessaires", necessary_d: "Requis au fonctionnement. Toujours actifs.",
      analytics: "Mesure d'audience", analytics_d: "Aide à comprendre l'usage du site.",
      marketing: "Marketing", marketing_d: "Personnalisation des publicités et mesure.",
      preferences: "Préférences", preferences_d: "Mémorise des choix comme la langue.",
      colName: "Nom", colProvider: "Fournisseur", colPurpose: "Finalité", colDuration: "Durée",
      gpcNote: "Désactivé : votre navigateur envoie un signal Global Privacy Control.",
    },
    hi: {
      title: "हम आपकी निजता का सम्मान करते हैं",
      body: "हम इस साइट को चलाने के लिए कुकीज़ का उपयोग करते हैं और, आपकी सहमति से, ट्रैफ़िक मापने और साइट को बेहतर बनाने के लिए भी। आप सभी स्वीकार कर सकते हैं, अस्वीकार कर सकते हैं, या हर श्रेणी के लिए अलग से चुन सकते हैं।",
      acceptAll: "सभी स्वीकार करें", rejectAll: "सभी अस्वीकार करें", save: "चुनाव सहेजें",
      manage: "कुकी सेटिंग्स", policy: "कुकी नीति", close: "बंद करें",
      necessary: "अत्यंत आवश्यक", necessary_d: "साइट के काम करने के लिए ज़रूरी। हमेशा चालू।",
      analytics: "एनालिटिक्स", analytics_d: "यह समझने में मदद करती हैं कि साइट का उपयोग कैसे होता है।",
      marketing: "मार्केटिंग", marketing_d: "विज्ञापनों को वैयक्तिकृत करने और अभियानों को मापने के लिए।",
      preferences: "प्राथमिकताएँ", preferences_d: "भाषा या क्षेत्र जैसे विकल्प याद रखती हैं।",
      colName: "नाम", colProvider: "प्रदाता", colPurpose: "उद्देश्य", colDuration: "अवधि",
      gpcNote: "बंद: आपका ब्राउज़र Global Privacy Control संकेत भेज रहा है।",
    },
  };

  // ── config + storage ─────────────────────────────────────────────────────

  function readConfig() {
    var el = document.getElementById("ssg-consent-config");
    var cfg = Object.assign({}, DEFAULTS);
    if (el) {
      try {
        Object.assign(cfg, JSON.parse(el.textContent || "{}"));
      } catch (e) {
        console.warn("ssg-consent: invalid config JSON", e);
      }
    }
    return cfg;
  }

  function lang(cfg) {
    var html = (document.documentElement.getAttribute("lang") || "").slice(0, 2).toLowerCase();
    var pick = STRINGS[html] ? html : cfg.defaultLang;
    var base = STRINGS[pick] || STRINGS.en;
    return Object.assign({}, base, (cfg.i18n && cfg.i18n[pick]) || {});
  }

  function getStored() {
    var m = document.cookie.match(/(?:^|;\s*)ssg_consent=([^;]+)/);
    if (!m) return null;
    try {
      return JSON.parse(decodeURIComponent(m[1]));
    } catch (e) {
      return null;
    }
  }

  // The stored value is {v, t, c} plus an optional id (the consent record id).
  // Values written before the id existed have no `id` and stay valid.
  function setStored(cfg, granted, id) {
    var value = { v: cfg.version, t: Date.now(), c: granted };
    if (id) value.id = id;
    var maxAge = cfg.expiryDays * 24 * 60 * 60;
    document.cookie =
      COOKIE + "=" + encodeURIComponent(JSON.stringify(value)) +
      ";path=/;max-age=" + maxAge + ";samesite=lax" +
      (location.protocol === "https:" ? ";secure" : "");
  }

  function storedIsValid(cfg, stored) {
    if (!stored || stored.v !== cfg.version) return false;
    var ageDays = (Date.now() - (stored.t || 0)) / (24 * 60 * 60 * 1000);
    return ageDays < cfg.expiryDays;
  }

  // ── effects: gate scripts, signal tag managers, log ──────────────────────

  function activateScripts(granted) {
    var nodes = document.querySelectorAll('script[type="text/plain"][data-consent-category]');
    nodes.forEach(function (old) {
      if (granted.indexOf(old.getAttribute("data-consent-category")) === -1) return;
      var s = document.createElement("script");
      for (var i = 0; i < old.attributes.length; i++) {
        var a = old.attributes[i];
        if (a.name === "type") continue;
        s.setAttribute(a.name, a.value);
      }
      s.text = old.text;
      old.parentNode.replaceChild(s, old);
    });
  }

  function signal(granted) {
    var on = function (cat) { return granted.indexOf(cat) !== -1 ? "granted" : "denied"; };
    window.dataLayer = window.dataLayer || [];
    // The standard gtag shim: a page whose theme never defined gtag (Tag Manager
    // only, or no Google tag at all) still gets the Consent Mode update queued
    // in the dataLayer, where a tag loaded later reads it. A page that defines
    // its own gtag keeps it; the shim is only a fallback.
    if (typeof window.gtag !== "function") {
      window.gtag = function () { window.dataLayer.push(arguments); };
    }
    window.gtag("consent", "update", {
      analytics_storage: on("analytics"),
      ad_storage: on("marketing"),
      ad_user_data: on("marketing"),
      ad_personalization: on("marketing"),
      personalization_storage: on("preferences"),
    });
    window.dataLayer.push({ event: "ssg_consent_update", consent: granted });
    document.dispatchEvent(new CustomEvent("ssg:consent", { detail: { granted: granted } }));
  }

  function logConsent(cfg, granted, id) {
    if (!cfg.logEndpoint) return;
    try {
      var body = { categories: granted, version: cfg.version };
      if (id) body.id = id;
      fetch(cfg.logEndpoint, {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify(body),
        keepalive: true,
      }).catch(function () {});
    } catch (e) { /* best-effort; never blocks the choice */ }
  }

  // apply records an actual CHOICE: persist it, un-gate scripts, signal the tag
  // manager, and write the audit entry. Called only from the banner buttons /
  // Escape — never on a plain page load.
  //
  // signal goes before activateScripts (#489): a gated script that calls
  // gtag('config', …) runs the moment it is inserted, so the Consent Mode
  // update has to be in the dataLayer first, or the tag sends its first hit
  // under the denied state.
  // stat posts one anonymous banner event ("shown", "accept_all", "reject_all",
  // "custom", "reopened") to cfg.statsEndpoint. The body is the event name and
  // the policy version, nothing else: no id, no cookie value, no categories.
  // Opt-in, best-effort, never blocks the choice; "shown" goes out once a page.
  var statShown = false;
  function stat(cfg, event) {
    if (!cfg.statsEndpoint) return;
    if (event === "shown") {
      if (statShown) return;
      statShown = true;
    }
    try {
      fetch(cfg.statsEndpoint, {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({ event: event, version: String(cfg.version) }),
        keepalive: true,
      }).catch(function () {});
    } catch (e) { /* best-effort; never blocks the choice */ }
  }

  // statChoice classifies what the visitor asked for: every optional category,
  // none of them (Escape included), or anything between.
  function statChoice(cfg, requested) {
    var optional = categoryIds(cfg).filter(function (id) { return onlyNecessary(cfg).indexOf(id) === -1; });
    var on = optional.filter(function (id) { return requested.indexOf(id) !== -1; }).length;
    stat(cfg, on === 0 ? "reject_all" : on === optional.length ? "accept_all" : "custom");
  }

  function apply(cfg, requested) {
    var granted = applyGpc(cfg, requested);
    var previous = getStored();
    var id = cfg.logEndpoint ? recordId(previous) : "";
    var withdrawn = withdrawnWithReload(cfg, previousGrants(cfg, previous), granted);
    implied = []; // an explicit choice ends the implied grant
    optOutIds = [];
    setStored(cfg, granted, id);
    signal(granted);
    removeDeclared(cfg, granted);
    activateScripts(granted);
    logConsent(cfg, granted, id);
    statChoice(cfg, requested);
    // Scripts that already ran cannot be stopped from outside: reload so the
    // page starts again without them. The log request uses keepalive, so it
    // survives the navigation.
    if (withdrawn && typeof location.reload === "function") location.reload();
  }

  // previousGrants lists what was in effect before an explicit choice: the
  // stored choice when it is still valid, plus categories implied for this page
  // view (outsideRegion "grant").
  function previousGrants(cfg, previous) {
    var list = storedIsValid(cfg, previous) ? applyGpc(cfg, previous.c || []) : [];
    return list.concat(implied.filter(function (id) { return list.indexOf(id) === -1; }));
  }

  // withdrawnWithReload reports whether the new choice removes a category that
  // was in effect before and that asks for a reload: every category when the
  // top-level reloadOnRevoke is true, otherwise those that set it themselves.
  function withdrawnWithReload(cfg, before, granted) {
    return before.some(function (id) {
      if (granted.indexOf(id) !== -1) return false;
      return cfg.reloadOnRevoke === true || cfg.categories.some(function (c) {
        return c.id === id && c.reloadOnRevoke === true;
      });
    });
  }

  // reapply re-establishes an already-stored choice on each page load: activate
  // the gated scripts and re-signal Consent Mode (both are per-page), but do NOT
  // re-store (which would slide the expiry to "last visit") and do NOT log (which
  // would append an audit entry on every single pageview, not per consent event).
  function reapply(cfg, requested) {
    var granted = applyGpc(cfg, requested);
    signal(granted);
    removeDeclared(cfg, granted);
    activateScripts(granted);
    return granted;
  }

  // ── Global Privacy Control ───────────────────────────────────────────────
  //
  // With gpc: "honor" and navigator.globalPrivacyControl === true, the
  // categories in gpcCategories (default ["marketing"]) are never granted,
  // whatever the visitor clicked or an old stored choice says. Required
  // categories are never affected.

  function gpcActive(cfg) {
    return cfg.gpc === "honor" && typeof navigator !== "undefined" &&
      !!navigator && navigator.globalPrivacyControl === true;
  }

  function gpcBlocked(cfg) {
    if (!gpcActive(cfg)) return [];
    var list = Array.isArray(cfg.gpcCategories) ? cfg.gpcCategories : DEFAULTS.gpcCategories;
    return list.filter(function (id) {
      return !cfg.categories.some(function (c) { return c.id === id && c.required; });
    });
  }

  // applyGpc returns `granted` unchanged (same array) when nothing is blocked.
  function applyGpc(cfg, granted) {
    var blocked = gpcBlocked(cfg);
    if (!blocked.length) return granted;
    return granted.filter(function (id) { return blocked.indexOf(id) === -1; });
  }

  // ── consent record id ────────────────────────────────────────────────────

  // newId returns a random id from the platform CSPRNG, or "" when there is
  // none. Math.random is never used: the id is a reference, not a secret, but a
  // predictable one could be guessed or collided on purpose.
  function newId() {
    try {
      if (typeof crypto === "undefined" || !crypto) return "";
      if (typeof crypto.randomUUID === "function") return crypto.randomUUID();
      if (typeof crypto.getRandomValues === "function") {
        var bytes = new Uint8Array(16);
        crypto.getRandomValues(bytes);
        var hex = "";
        for (var i = 0; i < bytes.length; i++) hex += (bytes[i] < 16 ? "0" : "") + bytes[i].toString(16);
        return hex;
      }
    } catch (e) { /* no id rather than a weak one */ }
    return "";
  }

  // recordId keeps one id per visitor record: a stored choice (valid or not, an
  // expired one still identifies the same record) lends its id when it passes
  // the rule the server applies (string, at most 64 of [A-Za-z0-9-]); otherwise
  // a new one is generated.
  function recordId(previous) {
    var old = previous && previous.id;
    if (typeof old === "string" && old.length <= 64 && /^[A-Za-z0-9-]+$/.test(old)) return old;
    return newId();
  }

  // ── declared cookies and storage: removal ────────────────────────────────
  //
  // A category may declare `cookies` ({name, provider, purpose, duration,
  // domain, path}) and `storage` (key names). A trailing "*" is a prefix
  // wildcard. Only declared names are ever touched, never the banner's own
  // cookie, and never a name that a granted or required category also declares.

  function nameOf(entry) {
    var n = typeof entry === "string" ? entry : entry && entry.name;
    return typeof n === "string" ? n : "";
  }

  // matches reports whether `name` equals the pattern or, for "prefix*", starts
  // with the prefix. A bare "*" matches nothing: it would wipe everything.
  function matches(pattern, name) {
    if (!pattern || pattern === "*") return false;
    if (pattern.charAt(pattern.length - 1) === "*") return name.indexOf(pattern.slice(0, -1)) === 0;
    return pattern === name;
  }

  function matchesAny(patterns, name) {
    return patterns.some(function (p) { return matches(p, name); });
  }

  // declaredEntries lists {entry, name} of `kind` ("cookies" | "storage") for
  // categories that are (keep=true) or are not (keep=false) in effect granted.
  function declaredEntries(cfg, granted, kind, keep) {
    var out = [];
    cfg.categories.forEach(function (c) {
      var kept = !!c.required || granted.indexOf(c.id) !== -1;
      if (kept !== keep || !Array.isArray(c[kind])) return;
      c[kind].forEach(function (entry) {
        var name = nameOf(entry);
        if (name) out.push({ entry: entry, name: name });
      });
    });
    return out;
  }

  // parentDomains("a.b.example.com") -> [".b.example.com", ".example.com"].
  // Single labels and IP addresses have none.
  function parentDomains(host) {
    if (!host || /^[\d.]+$/.test(host) || host.indexOf(":") !== -1) return [];
    var parts = host.split(".");
    var out = [];
    for (var i = 1; i < parts.length - 1; i++) out.push("." + parts.slice(i).join("."));
    return out;
  }

  function cookieNames() {
    return String(document.cookie || "").split(";").map(function (kv) {
      return kv.split("=")[0].replace(/^\s+/, "");
    }).filter(function (n) { return n; });
  }

  function expireCookie(name, path, domain) {
    document.cookie = name + "=;expires=Thu, 01 Jan 1970 00:00:00 GMT;max-age=0;path=" + path +
      (domain ? ";domain=" + domain : "");
  }

  function expireEverywhere(name, entry) {
    var host = typeof location !== "undefined" && location ? String(location.hostname || "") : "";
    var domains = [""].concat(host ? [host] : [], parentDomains(host));
    if (entry && typeof entry.domain === "string" && entry.domain) domains.push(entry.domain);
    var paths = ["/"];
    if (entry && typeof entry.path === "string" && entry.path && entry.path !== "/") paths.push(entry.path);
    paths.forEach(function (p) {
      domains.forEach(function (d) { expireCookie(name, p, d); });
    });
  }

  function removeCookies(cfg, granted) {
    var drop = declaredEntries(cfg, granted, "cookies", false);
    if (!drop.length) return;
    var protect = declaredEntries(cfg, granted, "cookies", true).map(function (d) { return d.name; });
    cookieNames().forEach(function (name) {
      if (name === COOKIE || matchesAny(protect, name)) return;
      drop.forEach(function (d) {
        if (matches(d.name, name)) expireEverywhere(name, d.entry);
      });
    });
  }

  function storageOf(kind) {
    try { return window[kind] || null; } catch (e) { return null; } // access can throw
  }

  function removeStorageKeys(store, drop, protect) {
    var keys = [];
    for (var i = 0; i < store.length; i++) keys.push(store.key(i));
    keys.forEach(function (key) {
      if (typeof key !== "string" || matchesAny(protect, key)) return;
      if (matchesAny(drop, key)) store.removeItem(key);
    });
  }

  function removeStorage(cfg, granted) {
    var drop = declaredEntries(cfg, granted, "storage", false).map(function (d) { return d.name; });
    if (!drop.length) return;
    var protect = declaredEntries(cfg, granted, "storage", true).map(function (d) { return d.name; });
    ["localStorage", "sessionStorage"].forEach(function (kind) {
      var store = storageOf(kind);
      if (!store) return;
      try { removeStorageKeys(store, drop, protect); } catch (e) { /* blocked storage: nothing to remove */ }
    });
  }

  function removeDeclared(cfg, granted) {
    removeCookies(cfg, granted);
    removeStorage(cfg, granted);
  }

  // ── policy table: [data-cookie-table] ────────────────────────────────────
  //
  // Rendered from the same `cookies` lists. Every value is set with
  // textContent, never innerHTML, so a hostile config string stays text.

  function textEl(tag, text, attrs) {
    var el = document.createElement(tag);
    el.textContent = text;
    Object.keys(attrs || {}).forEach(function (k) { el.setAttribute(k, attrs[k]); });
    return el;
  }

  function tableFor(c, t) {
    var table = document.createElement("table");
    table.appendChild(textEl("caption", t[c.id] || c.id));
    var head = document.createElement("tr");
    ["colName", "colProvider", "colPurpose", "colDuration"].forEach(function (k) {
      head.appendChild(textEl("th", t[k], { scope: "col" }));
    });
    var thead = document.createElement("thead");
    thead.appendChild(head);
    table.appendChild(thead);
    var tbody = document.createElement("tbody");
    c.cookies.forEach(function (e) {
      var row = document.createElement("tr");
      ["name", "provider", "purpose", "duration"].forEach(function (k) {
        var v = e && e[k];
        row.appendChild(textEl("td", typeof v === "string" && v ? v : "—"));
      });
      tbody.appendChild(row);
    });
    table.appendChild(tbody);
    return table;
  }

  function renderTables(cfg, t) {
    var withCookies = cfg.categories.filter(function (c) {
      return Array.isArray(c.cookies) && c.cookies.some(nameOf);
    });
    if (!withCookies.length) return;
    document.querySelectorAll("[data-cookie-table]").forEach(function (host) {
      host.textContent = "";
      withCookies.forEach(function (c) {
        var section = document.createElement("section");
        section.setAttribute("class", "ssg-cc-table");
        section.appendChild(tableFor(c, t));
        host.appendChild(section);
      });
    });
  }

  // ── consent model per category: mode + jurisdictions ─────────────────────
  //
  // A non-required category with mode "opt-out" is granted for the page view
  // when it applies to the visitor and no valid choice is stored. Anything else
  // is opt-in. `jurisdictions`: a missing key or an empty array means everywhere;
  // an array of ISO 3166-1 alpha-2 codes means those countries; any other value
  // means nowhere (fail safe). A category with a list needs the visitor's
  // country; an unknown country matches nothing.

  // countryOf returns an upper-case two-letter code, or "" for anything the
  // edge uses for "no real country" ("", "XX", "T1") or a malformed value.
  function countryOf(value) {
    var c = typeof value === "string" ? value.replace(/^\s+|\s+$/g, "").toUpperCase() : "";
    return /^[A-Z]{2}$/.test(c) && c !== "XX" ? c : "";
  }

  function jurisdictionMatches(c, country) {
    if (c.jurisdictions === undefined) return true;
    if (!Array.isArray(c.jurisdictions)) return false;
    if (!c.jurisdictions.length) return true;
    if (!country) return false;
    return c.jurisdictions.some(function (code) { return countryOf(code) === country; });
  }

  function optOutFor(cfg, country) {
    return cfg.categories.filter(function (c) {
      return !c.required && c.mode === "opt-out" && jurisdictionMatches(c, countryOf(country));
    }).map(function (c) { return c.id; });
  }

  // ── UI ───────────────────────────────────────────────────────────────────

  function categoryIds(cfg) {
    return cfg.categories.map(function (c) { return c.id; });
  }

  function allGranted(cfg) { return categoryIds(cfg); }

  function onlyNecessary(cfg) {
    return cfg.categories.filter(function (c) { return c.required; }).map(function (c) { return c.id; });
  }

  function buildDialog(cfg, t, onDone) {
    var wrap = document.createElement("div");
    var pos = cfg.position === "top" || cfg.position === "center" ? cfg.position : "bottom";
    wrap.className = "ssg-cc ssg-cc--" + pos;
    wrap.setAttribute("role", "dialog");
    wrap.setAttribute("aria-modal", "true");
    wrap.setAttribute("aria-labelledby", "ssg-cc-title");

    var blocked = gpcBlocked(cfg);
    var rows = cfg.categories.map(function (c) {
      var label = t[c.id] || c.id;
      var desc = t[c.id + "_d"] || "";
      var checked = c.required ? "checked disabled" : "";
      if (!c.required && optOutIds.indexOf(c.id) !== -1) checked = "checked";
      var note = "";
      if (blocked.indexOf(c.id) !== -1) { // GPC: off and not switchable
        checked = "disabled";
        note = '<small class="ssg-cc-gpc">' + t.gpcNote + "</small>";
      }
      return (
        '<label class="ssg-cc-cat">' +
        '<input type="checkbox" data-cat="' + c.id + '" ' + checked + ">" +
        "<span><strong>" + label + "</strong><small>" + desc + "</small>" + note + "</span>" +
        "</label>"
      );
    }).join("");

    wrap.innerHTML =
      '<div class="ssg-cc-box">' +
      '<h2 id="ssg-cc-title">' + t.title + "</h2>" +
      "<p>" + t.body + ' <a href="' + cfg.policyUrl + '">' + t.policy + "</a>.</p>" +
      '<div class="ssg-cc-cats">' + rows + "</div>" +
      '<div class="ssg-cc-actions">' +
      '<button type="button" class="ssg-cc-btn ssg-cc-secondary" data-act="reject">' + t.rejectAll + "</button>" +
      '<button type="button" class="ssg-cc-btn ssg-cc-secondary" data-act="save">' + t.save + "</button>" +
      '<button type="button" class="ssg-cc-btn ssg-cc-primary" data-act="accept">' + t.acceptAll + "</button>" +
      "</div></div>";

    wrap.addEventListener("click", function (e) {
      var act = e.target && e.target.getAttribute && e.target.getAttribute("data-act");
      if (!act) return;
      var granted;
      if (act === "accept") granted = allGranted(cfg);
      else if (act === "reject") granted = onlyNecessary(cfg);
      else granted = readToggles(wrap, cfg);
      apply(cfg, granted);
      close(wrap);
      if (onDone) onDone(granted);
    });
    // One document-level handler per open dialog, removed again by close():
    // Escape and the Tab focus trap both have to see keys pressed while focus
    // is anywhere, including on the page behind after a stray click.
    onKey = function (e) {
      if (e.key === "Escape") {
        // Escape saves only necessary — never a silent "accept all".
        apply(cfg, onlyNecessary(cfg));
        close(wrap);
      } else if (e.key === "Tab") {
        trapTab(wrap, e);
      }
    };
    document.addEventListener("keydown", onKey);
    return wrap;
  }

  // ── focus management (ARIA APG modal dialog pattern) ─────────────────────
  //
  // role="dialog" + aria-modal="true" promises assistive technology that the
  // page behind is inert. Keyboard focus has to keep that promise too: Tab and
  // Shift+Tab cycle inside the dialog, and closing it hands focus back to
  // whatever opened it, so a keyboard user is not dropped at the top of the page.

  var FOCUSABLE =
    'a[href], area[href], button, input, select, textarea, iframe, ' +
    '[tabindex]:not([tabindex="-1"]), [contenteditable="true"]';

  var onKey = null; // the open dialog's keydown handler, removed on close
  var returnFocus = null; // the element focused before the dialog opened

  // focusables lists the dialog's tabbable elements in DOM order, skipping
  // disabled controls (the always-on "necessary" toggle), elements opted out
  // with tabindex="-1", and anything not rendered.
  function focusables(wrap) {
    return Array.prototype.filter.call(wrap.querySelectorAll(FOCUSABLE), function (el) {
      if (el.disabled || el.getAttribute("tabindex") === "-1") return false;
      return !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
    });
  }

  // trapTab wraps Tab from the last element to the first and Shift+Tab from
  // the first to the last. Focus that has escaped the dialog (a click on the
  // page behind) is pulled back in on the next Tab.
  function trapTab(wrap, e) {
    var items = focusables(wrap);
    if (!items.length) { e.preventDefault(); return; }
    var first = items[0];
    var last = items[items.length - 1];
    var active = document.activeElement;
    var inside = wrap.contains(active);
    if (e.shiftKey && (!inside || active === first)) {
      e.preventDefault();
      last.focus();
    } else if (!e.shiftKey && (!inside || active === last)) {
      e.preventDefault();
      first.focus();
    }
  }

  // restoreFocus returns focus to the opener, but only if it is still on the
  // page and is something real — focusing <body> or a detached node does
  // nothing useful and can scroll the page.
  function restoreFocus() {
    var el = returnFocus;
    returnFocus = null;
    if (!el || el === document.body || el === document.documentElement) return;
    if (!document.documentElement.contains(el) || typeof el.focus !== "function") return;
    el.focus();
  }

  function readToggles(wrap, cfg) {
    var granted = onlyNecessary(cfg);
    wrap.querySelectorAll('input[data-cat]:checked').forEach(function (i) {
      var id = i.getAttribute("data-cat");
      if (granted.indexOf(id) === -1) granted.push(id);
    });
    return granted;
  }

  // open shows the dialog. `opener` is the element that asked for it (a
  // [data-cookie-settings] link); without one, whatever had focus is used.
  // Passing it explicitly matters on Safari, which does not focus a link on click.
  function open(cfg, t, opener) {
    if (document.querySelector(".ssg-cc")) return;
    returnFocus = opener || document.activeElement;
    var stored = getStored();
    var dlg = buildDialog(cfg, t);
    document.body.appendChild(dlg);
    // Pre-check previously granted categories when reopening.
    if (stored && stored.c) {
      var shown = applyGpc(cfg, stored.c);
      dlg.querySelectorAll('input[data-cat]').forEach(function (i) {
        if (shown.indexOf(i.getAttribute("data-cat")) !== -1) i.checked = true;
      });
    }
    // preventScroll: the dialog is appended at the end of <body>, and before
    // its fixed positioning applies (CSS not loaded yet) a plain focus()
    // scrolls the page down to it on first visit (#399). The dialog is fixed,
    // so it is visible wherever the page stays.
    var first = dlg.querySelector("button");
    if (first) first.focus({ preventScroll: true });
  }

  function close(wrap) {
    if (onKey) document.removeEventListener("keydown", onKey);
    onKey = null;
    if (wrap && wrap.parentNode) wrap.parentNode.removeChild(wrap);
    restoreFocus();
  }

  // ── boot ───────────────────────────────────────────────────────────────

  // needBanner calls done(show, outside, country). outside is true only when
  // the geo endpoint answered that the banner is not required for this visitor
  // and no choice is stored: the one case outsideRegion applies to. country is
  // the geo answer's country, "" when there was no geo call or it failed.
  function needBanner(cfg, done) {
    if (storedIsValid(cfg, getStored())) return done(false, false, "");
    if (cfg.geoMode !== "edge") return done(true, false, "");
    fetch(cfg.geoEndpoint, { headers: { accept: "application/json" } })
      .then(function (r) { return r.ok ? r.json() : { required: true }; })
      .then(function (d) { return d && typeof d === "object" ? d : { required: true }; })
      .then(function (d) {
        done(!!d.required, !d.required, countryOf(d.country));
      }, function () { done(true, false, ""); }); // fail safe: ask rather than skip
  }

  function boot() {
    var cfg = readConfig();
    var t = lang(cfg);

    // Re-apply an already-stored choice on every load (activate gated scripts,
    // re-signal), so consent persists across pages without re-asking — but
    // without re-storing or re-logging it (see reapply).
    var stored = getStored();
    if (storedIsValid(cfg, stored)) reapply(cfg, stored.c || onlyNecessary(cfg));
    renderTables(cfg, t);

    // Public API + a "manage cookies" hook for any element. granted() and id()
    // only trust a stored choice that is still valid (version, expiry).
    window.ssgConsent = {
      open: function () { open(cfg, t); },
      granted: function (cat) {
        var s = getStored();
        if (storedIsValid(cfg, s) && s.c && applyGpc(cfg, s.c).indexOf(cat) !== -1) return true;
        return implied.indexOf(cat) !== -1;
      },
      // The reference of the visitor's last explicit choice, or null (no
      // logEndpoint, no CSPRNG, a choice stored before ids existed, or a
      // choice that is no longer valid).
      id: function () {
        var s = getStored();
        return storedIsValid(cfg, s) && typeof s.id === "string" && s.id ? s.id : null;
      },
      gpc: gpcActive(cfg),
      categories: categoryIds(cfg),
    };
    document.addEventListener("click", function (e) {
      var el = e.target && e.target.closest && e.target.closest("[data-cookie-settings]");
      if (el) { e.preventDefault(); stat(cfg, "reopened"); open(cfg, t, el); }
    });

    needBanner(cfg, function (show, outside, country) {
      var list = [];
      if (outside && cfg.outsideRegion === "grant") {
        list = allGranted(cfg);
      } else if (!storedIsValid(cfg, getStored())) {
        // opt-out categories that apply here: granted without a choice, and
        // their dialog toggles start on.
        optOutIds = optOutFor(cfg, country);
        list = applyGpc(cfg, optOutIds);
      }
      // signal, then activate (#489); no store, no log. GPC-blocked
      // categories are left out of the implied grant.
      if (list.length) implied = reapply(cfg, list);
      if (show) { stat(cfg, "shown"); open(cfg, t); }
    });
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", boot);
  } else {
    boot();
  }
})();
