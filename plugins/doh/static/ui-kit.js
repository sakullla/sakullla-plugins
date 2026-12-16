/* Sakullla plugin UI kit — theme resolution and small shared behaviours.
   No framework, no external requests. Exposes window.NREUI.
   The script is loaded synchronously in <head> so the theme is applied
   before the first paint. */
(function (global) {
  "use strict";

  var HOST_THEMES = ["fresh-green", "sakura-day", "sakura-night", "neko-dark", "business"];
  var DARK_THEMES = { "sakura-night": true, "neko-dark": true, "dark": true };
  var LEGACY_THEMES = {
    sakura: "sakura-day",
    midnight: "sakura-night",
    cyberpunk: "sakura-day",
    "sakura-night": "sakura-night",
    "neko-dark": "neko-dark"
  };
  var STORAGE_KEY = "theme";
  var LOCALE_STORAGE_KEY = "nre_locale";
  var SUPPORTED_LOCALES = ["zh-CN", "en-US"];
  var root = document.documentElement;
  var media = null;
  var listenersBound = false;
  var currentLocale = "zh-CN";
  var localeMessages = { "zh-CN": {}, "en-US": {} };
  var localeListeners = [];
  var phraseExact = {};
  var phrasePatterns = [];
  var hasPhrases = false;
  var phraseObserver = null;
  var isTranslatingDom = false;
  var originalDocTitle = null;
  var originalTextMap = typeof WeakMap === "function" ? new WeakMap() : null;
  var originalAttrMap = typeof WeakMap === "function" ? new WeakMap() : null;
  var CJK_RE = /[\u4e00-\u9fff]/;
  var PHRASE_ATTRS = ["placeholder", "title", "aria-label", "data-label-show", "data-label-hide"];
  var SKIP_TEXT_TAGS = { SCRIPT: true, STYLE: true, NOSCRIPT: true, CODE: true, PRE: true, TEXTAREA: true, SVG: true };

  function isHostTheme(value) {
    return HOST_THEMES.indexOf(value) !== -1;
  }

  function safeGet(key) {
    if (!key) return null;
    try {
      return global.localStorage.getItem(key);
    } catch (_error) {
      return null;
    }
  }

  function safeSet(key, value) {
    if (!key) return;
    try {
      global.localStorage.setItem(key, value);
    } catch (_error) {
      /* Storage can be unavailable in privacy modes. */
    }
  }

  function prefersDark() {
    try {
      return Boolean(global.matchMedia && global.matchMedia("(prefers-color-scheme: dark)").matches);
    } catch (_error) {
      return false;
    }
  }

  function normalizeHostTheme(raw, dark) {
    var value = String(raw || "").trim();
    if (LEGACY_THEMES[value]) value = LEGACY_THEMES[value];
    if (isHostTheme(value)) return value;
    if (value === "light" || value === "dark") return value;
    return dark ? "dark" : "light";
  }

  function normalizeStandaloneTheme(raw, dark) {
    var value = String(raw || "").trim();
    if (LEGACY_THEMES[value]) value = LEGACY_THEMES[value];
    if (value === "light" || value === "dark") return value;
    if (isHostTheme(value)) return DARK_THEMES[value] ? "dark" : "light";
    return dark ? "dark" : "light";
  }

  function themeFamily(theme) {
    return DARK_THEMES[theme] ? "dark" : "light";
  }

  function mode() {
    return root.getAttribute("data-theme-mode") === "host" ? "host" : "standalone";
  }

  function standaloneKey() {
    return root.getAttribute("data-theme-key") || "";
  }

  function standaloneLocaleKey() {
    var explicit = root.getAttribute("data-locale-key");
    if (explicit) return explicit;
    var themeKey = standaloneKey();
    if (!themeKey) return "";
    if (/\.theme$/.test(themeKey)) return themeKey.replace(/\.theme$/, ".locale");
    return themeKey + ".locale";
  }

  function normalizeLocale(raw) {
    var value = String(raw || "").trim().toLowerCase().replace(/_/g, "-");
    if (!value) return "";
    if (value === "en" || value.indexOf("en-") === 0) return "en-US";
    if (value === "zh" || value.indexOf("zh-") === 0) return "zh-CN";
    return "";
  }

  function browserLanguage() {
    try {
      if (global.navigator) {
        if (global.navigator.languages && global.navigator.languages.length) {
          return String(global.navigator.languages[0] || "");
        }
        return String(global.navigator.language || "");
      }
    } catch (_error) {
      /* Ignore navigator access errors. */
    }
    return "";
  }

  function resolveLocale(options) {
    options = options || {};
    var currentMode = options.mode || mode();
    var primary = normalizeLocale(options.raw);
    if (primary) return { locale: primary, source: "storage" };
    if (currentMode === "standalone") {
      var fallback = normalizeLocale(options.fallbackRaw);
      if (fallback) return { locale: fallback, source: "shared-storage" };
    }
    var lang = typeof options.browserLang === "string" ? options.browserLang : browserLanguage();
    var detected = normalizeLocale(lang);
    return { locale: detected || "zh-CN", source: detected ? "browser" : "default" };
  }

  function currentRawLocale() {
    return mode() === "host" ? safeGet(LOCALE_STORAGE_KEY) : safeGet(standaloneLocaleKey());
  }

  function isEn() {
    return currentLocale === "en-US";
  }

  function pickText(zh, en) {
    return currentLocale === "en-US" ? (en !== undefined ? en : zh) : zh;
  }

  function formatParams(template, params) {
    var text = String(template == null ? "" : template);
    if (!params || typeof params !== "object") return text;
    return text.replace(/\{([a-zA-Z0-9_.-]+)\}/g, function (match, name) {
      if (Object.prototype.hasOwnProperty.call(params, name) && params[name] !== undefined && params[name] !== null) {
        return String(params[name]);
      }
      return match;
    });
  }

  function lookupMessage(key) {
    if (!key) return null;
    var active = localeMessages[currentLocale];
    if (active && Object.prototype.hasOwnProperty.call(active, key)) return active[key];
    var fallback = localeMessages["zh-CN"];
    if (fallback && Object.prototype.hasOwnProperty.call(fallback, key)) return fallback[key];
    return null;
  }

  function translate(key, paramsOrFallback, maybeParams) {
    var found = lookupMessage(key);
    var params = null;
    var fallbackText = key;
    if (typeof paramsOrFallback === "string") {
      fallbackText = paramsOrFallback;
      params = maybeParams && typeof maybeParams === "object" ? maybeParams : null;
    } else if (paramsOrFallback && typeof paramsOrFallback === "object") {
      params = paramsOrFallback;
    }
    var template = found !== null ? found : fallbackText;
    return formatParams(template, params);
  }

  function syncLocaleToggles() {
    var nodes = document.querySelectorAll("[data-ui-locale-toggle]");
    var english = isEn();
    for (var i = 0; i < nodes.length; i += 1) {
      var node = nodes[i];
      node.setAttribute("aria-pressed", english ? "true" : "false");
      var label = english ? "切换为简体中文" : "Switch to English";
      node.setAttribute("aria-label", label);
      node.setAttribute("title", label);
      if (node.getAttribute("data-ui-locale-label") !== "custom") {
        node.textContent = english ? "中文" : "EN";
      }
    }
  }

  function shouldSkipTextNode(node) {
    if (!node || !node.parentElement) return true;
    var el = node.parentElement;
    if (el.hasAttribute("data-i18n")) return true;
    while (el && el !== root) {
      if (el.hasAttribute("data-i18n-ignore")) return true;
      if (SKIP_TEXT_TAGS[el.tagName] && !el.hasAttribute("data-i18n-allow")) return true;
      el = el.parentElement;
    }
    return false;
  }

  function translatePhrase(raw) {
    if (!hasPhrases || typeof raw !== "string" || !raw) return raw;
    if (!CJK_RE.test(raw) && !Object.prototype.hasOwnProperty.call(phraseExact, raw.trim())) return raw;
    var leadMatch = raw.match(/^\s*/);
    var trailMatch = raw.match(/\s*$/);
    var leading = leadMatch ? leadMatch[0] : "";
    var trailing = trailMatch ? trailMatch[0] : "";
    var core = raw.slice(leading.length, raw.length - trailing.length);
    if (!core) return raw;
    if (Object.prototype.hasOwnProperty.call(phraseExact, core)) {
      return leading + phraseExact[core] + trailing;
    }
    var collapsed = core.replace(/\s+/g, " ");
    if (collapsed !== core && Object.prototype.hasOwnProperty.call(phraseExact, collapsed)) {
      return leading + phraseExact[collapsed] + trailing;
    }
    var next = collapsed;
    for (var i = 0; i < phrasePatterns.length; i += 1) {
      var rule = phrasePatterns[i];
      next = next.replace(rule[0], rule[1]);
    }
    if (next !== collapsed) {
      return leading + next + trailing;
    }
    return raw;
  }

  function applyPhraseToTextNode(node) {
    if (shouldSkipTextNode(node)) return;
    var current = node.nodeValue;
    if (!current || !current.trim()) return;
    var source = current;
    if (originalTextMap && originalTextMap.has(node)) {
      var saved = originalTextMap.get(node);
      if (CJK_RE.test(current)) {
        originalTextMap.set(node, current);
        source = current;
      } else {
        source = saved;
      }
    } else if (CJK_RE.test(current) && originalTextMap) {
      originalTextMap.set(node, current);
    }
    var translated = translatePhrase(source);
    if (translated !== current) {
      node.nodeValue = translated;
    }
  }

  function applyPhraseToElementAttrs(el) {
    if (!el || !el.getAttribute || el.hasAttribute("data-i18n-ignore")) return;
    if (el.tagName === "SCRIPT" || el.tagName === "STYLE") return;
    var saved = originalAttrMap ? originalAttrMap.get(el) : null;
    for (var i = 0; i < PHRASE_ATTRS.length; i += 1) {
      var attr = PHRASE_ATTRS[i];
      if (!el.hasAttribute(attr)) continue;
      if (attr === "placeholder" && el.hasAttribute("data-i18n-placeholder")) continue;
      if (attr === "title" && el.hasAttribute("data-i18n-title")) continue;
      if (attr === "aria-label" && el.hasAttribute("data-i18n-aria-label")) continue;
      var current = el.getAttribute(attr);
      if (!current) continue;
      var source = current;
      if (saved && Object.prototype.hasOwnProperty.call(saved, attr)) {
        if (CJK_RE.test(current)) {
          saved[attr] = current;
          source = current;
        } else {
          source = saved[attr];
        }
      } else if (CJK_RE.test(current) && originalAttrMap) {
        if (!saved) {
          saved = {};
          originalAttrMap.set(el, saved);
        }
        saved[attr] = current;
      }
      var translated = translatePhrase(source);
      if (translated !== current) {
        el.setAttribute(attr, translated);
      }
    }
  }

  function applyPhraseTree(scope) {
    if (!hasPhrases || !isEn()) return;
    var target = scope && scope.nodeType ? scope : (document.body || root);
    if (!target) return;
    isTranslatingDom = true;
    try {
      if (target === document || target === document.body || target === root) {
        var titleEl = document.querySelector("title");
        if (titleEl && !titleEl.hasAttribute("data-i18n")) {
          if (originalDocTitle === null && CJK_RE.test(document.title)) {
            originalDocTitle = document.title;
          }
          var nextTitle = translatePhrase(originalDocTitle !== null ? originalDocTitle : document.title);
          if (nextTitle !== document.title) document.title = nextTitle;
        }
      }
      if (target.nodeType === 3) {
        applyPhraseToTextNode(target);
        return;
      }
      if (target.nodeType === 1) {
        applyPhraseToElementAttrs(target);
      }
      if (document.createTreeWalker) {
        var walker = document.createTreeWalker(target, 4, null);
        var textNode = walker.nextNode();
        while (textNode) {
          applyPhraseToTextNode(textNode);
          textNode = walker.nextNode();
        }
      }
      if (target.querySelectorAll) {
        var all = target.querySelectorAll("*");
        for (var i = 0; i < all.length; i += 1) {
          applyPhraseToElementAttrs(all[i]);
        }
      }
    } finally {
      isTranslatingDom = false;
    }
  }

  function restorePhraseTree() {
    if (!hasPhrases) return;
    isTranslatingDom = true;
    try {
      if (originalDocTitle !== null && !document.querySelector("title[data-i18n]")) {
        document.title = originalDocTitle;
      }
      var target = document.body || root;
      if (!target) return;
      if (originalTextMap && document.createTreeWalker) {
        var walker = document.createTreeWalker(target, 4, null);
        var textNode = walker.nextNode();
        while (textNode) {
          if (originalTextMap.has(textNode)) {
            textNode.nodeValue = originalTextMap.get(textNode);
          }
          textNode = walker.nextNode();
        }
      }
      if (originalAttrMap && target.querySelectorAll) {
        var all = target.querySelectorAll("*");
        for (var i = 0; i < all.length; i += 1) {
          var el = all[i];
          var saved = originalAttrMap.get(el);
          if (!saved) continue;
          for (var attr in saved) {
            if (Object.prototype.hasOwnProperty.call(saved, attr) && el.hasAttribute(attr)) {
              el.setAttribute(attr, saved[attr]);
            }
          }
        }
      }
    } finally {
      isTranslatingDom = false;
    }
  }

  function syncPhraseObserver() {
    if (phraseObserver) {
      phraseObserver.disconnect();
      phraseObserver = null;
    }
    if (!hasPhrases || !isEn() || typeof global.MutationObserver !== "function" || !document.body) return;
    phraseObserver = new global.MutationObserver(function (mutations) {
      if (isTranslatingDom || !isEn()) return;
      for (var i = 0; i < mutations.length; i += 1) {
        var m = mutations[i];
        if (m.type === "characterData") {
          applyPhraseTree(m.target);
        } else if (m.type === "attributes" && m.target && m.target.nodeType === 1) {
          isTranslatingDom = true;
          try { applyPhraseToElementAttrs(m.target); } finally { isTranslatingDom = false; }
        } else if (m.type === "childList" && m.addedNodes) {
          for (var j = 0; j < m.addedNodes.length; j += 1) {
            applyPhraseTree(m.addedNodes[j]);
          }
        }
      }
    });
    phraseObserver.observe(document.body, {
      childList: true,
      subtree: true,
      characterData: true,
      attributes: true,
      attributeFilter: PHRASE_ATTRS
    });
  }

  function registerPhrases(spec) {
    if (!spec || typeof spec !== "object") return;
    var exact = spec.exact || (spec.patterns ? null : spec);
    if (exact && typeof exact === "object") {
      for (var key in exact) {
        if (Object.prototype.hasOwnProperty.call(exact, key)) {
          phraseExact[key] = exact[key];
          hasPhrases = true;
        }
      }
    }
    if (Array.isArray(spec.patterns)) {
      for (var i = 0; i < spec.patterns.length; i += 1) {
        var rule = spec.patterns[i];
        if (Array.isArray(rule) && rule.length >= 2) {
          phrasePatterns.push([rule[0], rule[1]]);
          hasPhrases = true;
        }
      }
    }
    if (document && document.body && isEn()) {
      applyPhraseTree(document.body);
      syncPhraseObserver();
    }
  }

  function applyTranslations(scope) {
    var container = scope || document;
    if (root) {
      root.setAttribute("lang", currentLocale);
      root.setAttribute("data-locale", currentLocale);
    }
    if (!container || !container.querySelectorAll) return;
    var titleEl = container === document ? document.querySelector("title[data-i18n]") : null;
    if (titleEl) {
      var titleVal = lookupMessage(titleEl.getAttribute("data-i18n"));
      if (titleVal !== null) document.title = titleVal;
    }
    var textNodes = container.querySelectorAll("[data-i18n]");
    for (var i = 0; i < textNodes.length; i += 1) {
      var el = textNodes[i];
      if (el.tagName === "TITLE") continue;
      var val = lookupMessage(el.getAttribute("data-i18n"));
      if (val !== null) el.textContent = val;
    }
    var attrMap = [
      ["data-i18n-placeholder", "placeholder"],
      ["data-i18n-title", "title"],
      ["data-i18n-aria-label", "aria-label"],
      ["data-i18n-show-label", "data-label-show"],
      ["data-i18n-hide-label", "data-label-hide"]
    ];
    for (var a = 0; a < attrMap.length; a += 1) {
      var dataAttr = attrMap[a][0];
      var targetAttr = attrMap[a][1];
      var nodes = container.querySelectorAll("[" + dataAttr + "]");
      for (var j = 0; j < nodes.length; j += 1) {
        var node = nodes[j];
        var attrVal = lookupMessage(node.getAttribute(dataAttr));
        if (attrVal !== null) node.setAttribute(targetAttr, attrVal);
      }
    }
    var valueNodes = container.querySelectorAll("[data-i18n-value]");
    for (var k = 0; k < valueNodes.length; k += 1) {
      var vNode = valueNodes[k];
      var vVal = lookupMessage(vNode.getAttribute("data-i18n-value"));
      if (vVal !== null) vNode.value = vVal;
    }
    if (hasPhrases) {
      if (isEn()) {
        applyPhraseTree(container === document ? document.body : container);
        syncPhraseObserver();
      } else {
        syncPhraseObserver();
        if (container === document) restorePhraseTree();
      }
    }
    syncLocaleToggles();
    syncToggles(root ? root.getAttribute("data-theme-family") || "light" : "light");
  }

  function notifyLocaleListeners() {
    for (var i = 0; i < localeListeners.length; i += 1) {
      try {
        localeListeners[i](currentLocale);
      } catch (_error) {
        /* Listener errors must not break locale updates. */
      }
    }
  }

  function applyLocale(locale, silent) {
    var normalized = normalizeLocale(locale) || "zh-CN";
    var changed = normalized !== currentLocale;
    currentLocale = normalized;
    if (root) {
      root.setAttribute("lang", currentLocale);
      root.setAttribute("data-locale", currentLocale);
    }
    if (document && document.body) {
      applyTranslations(document);
    }
    if (changed && !silent) {
      notifyLocaleListeners();
    }
    return currentLocale;
  }

  function applyLocaleFromStorage() {
    var currentMode = mode();
    var resolved = resolveLocale({
      mode: currentMode,
      raw: currentRawLocale(),
      fallbackRaw: currentMode === "standalone" ? safeGet(LOCALE_STORAGE_KEY) : null,
      browserLang: browserLanguage()
    });
    var changed = resolved.locale !== currentLocale;
    currentLocale = resolved.locale;
    if (root) {
      root.setAttribute("lang", currentLocale);
      root.setAttribute("data-locale", currentLocale);
    }
    if (document && document.body) {
      applyTranslations(document);
    }
    if (changed) {
      notifyLocaleListeners();
    }
    return resolved;
  }

  function setLocale(locale, options) {
    options = options || {};
    var normalized = normalizeLocale(locale);
    if (!normalized) return false;
    var currentMode = mode();
    if (currentMode === "host") {
      if (options.persist !== false && options.allowHost) {
        safeSet(LOCALE_STORAGE_KEY, normalized);
      }
    } else if (options.persist !== false) {
      var key = standaloneLocaleKey();
      if (key) safeSet(key, normalized);
    }
    applyLocale(normalized, Boolean(options.silent));
    return true;
  }

  function toggleLocale() {
    var next = currentLocale === "en-US" ? "zh-CN" : "en-US";
    return setLocale(next);
  }

  function registerMessages(bundle) {
    if (!bundle || typeof bundle !== "object") return;
    if (bundle["zh-CN"] || bundle["en-US"]) {
      var zhMap = bundle["zh-CN"] || {};
      var enMap = bundle["en-US"] || {};
      for (var zk in zhMap) {
        if (Object.prototype.hasOwnProperty.call(zhMap, zk)) localeMessages["zh-CN"][zk] = zhMap[zk];
      }
      for (var ek in enMap) {
        if (Object.prototype.hasOwnProperty.call(enMap, ek)) localeMessages["en-US"][ek] = enMap[ek];
      }
    } else {
      for (var key in bundle) {
        if (!Object.prototype.hasOwnProperty.call(bundle, key)) continue;
        var entry = bundle[key];
        if (Array.isArray(entry) && entry.length >= 2) {
          localeMessages["zh-CN"][key] = entry[0];
          localeMessages["en-US"][key] = entry[1];
        } else if (entry && typeof entry === "object") {
          if (entry["zh-CN"] !== undefined) localeMessages["zh-CN"][key] = entry["zh-CN"];
          if (entry["en-US"] !== undefined) localeMessages["en-US"][key] = entry["en-US"];
        }
      }
    }
    if (document && document.body) {
      applyTranslations(document);
    }
  }

  function onLocaleChange(listener) {
    if (typeof listener !== "function") return function () {};
    localeListeners.push(listener);
    return function () {
      var index = localeListeners.indexOf(listener);
      if (index !== -1) localeListeners.splice(index, 1);
    };
  }

  function getLocale() {
    return currentLocale;
  }

  function resolveTheme(options) {
    options = options || {};
    var host = options.mode === "host";
    var dark = typeof options.dark === "boolean" ? options.dark : prefersDark();
    var theme = host
      ? normalizeHostTheme(options.raw, dark)
      : normalizeStandaloneTheme(options.raw, dark);
    return { theme: theme, family: themeFamily(theme) };
  }

  function applyTheme(theme) {
    var family = themeFamily(theme);
    root.setAttribute("data-theme", theme);
    root.setAttribute("data-theme-family", family);
  }

  function currentRaw() {
    return mode() === "host" ? safeGet(STORAGE_KEY) : safeGet(standaloneKey());
  }

  function applyFromStorage() {
    var raw = currentRaw();
    var resolved = resolveTheme({ mode: mode(), raw: raw, dark: prefersDark() });
    applyTheme(resolved.theme);
    syncToggles(resolved.family);
    return resolved;
  }

  function setTheme(theme, options) {
    options = options || {};
    var value = String(theme || "").trim();
    if (value !== "light" && value !== "dark") return false;
    if (mode() === "host" && !options.allowHost) return false;
    applyTheme(value);
    if (standaloneKey()) safeSet(standaloneKey(), value);
    syncToggles(themeFamily(value));
    return true;
  }

  function toggleTheme() {
    var next = root.getAttribute("data-theme-family") === "dark" ? "light" : "dark";
    return setTheme(next);
  }

  function syncToggles(family) {
    var nodes = document.querySelectorAll("[data-ui-theme-toggle]");
    for (var i = 0; i < nodes.length; i += 1) {
      var node = nodes[i];
      node.setAttribute("aria-pressed", family === "dark" ? "true" : "false");
      var isAuto = node.getAttribute("data-ui-auto-aria-label") === "true";
      if (isAuto || (!node.getAttribute("aria-label") && !node.getAttribute("title"))) {
        node.setAttribute("data-ui-auto-aria-label", "true");
        node.setAttribute("aria-label", family === "dark"
          ? pickText("切换到浅色主题", "Switch to light theme")
          : pickText("切换到深色主题", "Switch to dark theme"));
      }
    }
  }

  function bindThemeListeners() {
    if (listenersBound) return;
    listenersBound = true;

    global.addEventListener("storage", function (event) {
      var key = mode() === "host" ? STORAGE_KEY : standaloneKey();
      if (key && (event.key === key || event.key === null)) applyFromStorage();
      var localeKey = mode() === "host" ? LOCALE_STORAGE_KEY : standaloneLocaleKey();
      if (event.key === LOCALE_STORAGE_KEY || (localeKey && event.key === localeKey) || event.key === null) {
        applyLocaleFromStorage();
      }
    });

    try {
      media = global.matchMedia("(prefers-color-scheme: dark)");
      var onChange = function () {
        if (mode() === "host" && currentRaw()) return;
        if (mode() === "standalone" && standaloneKey() && currentRaw()) return;
        applyFromStorage();
      };
      if (media.addEventListener) media.addEventListener("change", onChange);
      else if (media.addListener) media.addListener(onChange);
    } catch (_error) {
      media = null;
    }

    document.addEventListener("click", function (event) {
      var localeToggle = event.target.closest ? event.target.closest("[data-ui-locale-toggle]") : null;
      if (localeToggle) {
        event.preventDefault();
        toggleLocale();
        return;
      }
      var toggle = event.target.closest ? event.target.closest("[data-ui-theme-toggle]") : null;
      if (toggle) {
        event.preventDefault();
        toggleTheme();
        return;
      }
      var passwordToggle = event.target.closest ? event.target.closest("[data-ui-password-toggle]") : null;
      if (passwordToggle) {
        handlePasswordToggle(passwordToggle, event);
      }
    });
  }

  function handlePasswordToggle(toggle, event) {
    if (toggle.disabled) return;
    var input = null;
    var targetId = toggle.getAttribute("aria-controls") || toggle.getAttribute("data-ui-password-toggle");
    if (targetId) input = document.getElementById(targetId);
    if (!input) {
      var group = toggle.closest ? toggle.closest(".ui-input-group") : null;
      if (group) input = group.querySelector("input");
    }
    if (!input) return;
    if (event) event.preventDefault();
    var showing = input.type === "password";
    input.type = showing ? "text" : "password";
    toggle.setAttribute("aria-pressed", showing ? "true" : "false");
    var showLabel = toggle.getAttribute("data-label-show") || pickText("显示密码", "Show password");
    var hideLabel = toggle.getAttribute("data-label-hide") || pickText("隐藏密码", "Hide password");
    if (toggle.hasAttribute("aria-label") || toggle.hasAttribute("data-label-show") || toggle.hasAttribute("data-label-hide")) {
      toggle.setAttribute("aria-label", showing ? hideLabel : showLabel);
    }
    if (toggle.hasAttribute("title") || toggle.hasAttribute("data-label-show") || toggle.hasAttribute("data-label-hide")) {
      toggle.setAttribute("title", showing ? hideLabel : showLabel);
    }
    if (typeof global.CustomEvent === "function") {
      toggle.dispatchEvent(new global.CustomEvent("ui-password-toggle", {
        bubbles: true,
        detail: { visible: showing, input: input }
      }));
    }
  }

  function focusable(container) {
    return container.querySelectorAll(
      'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'
    );
  }

  function openDialog(target) {
    var dialog = typeof target === "string" ? document.querySelector(target) : target;
    if (!dialog || !dialog.showModal) return null;
    dialog._uiTrigger = document.activeElement;
    if (!dialog.open) dialog.showModal();
    var nodes = focusable(dialog);
    if (nodes.length) nodes[0].focus();
    return dialog;
  }

  function closeDialog(target) {
    var dialog = typeof target === "string" ? document.querySelector(target) : target;
    if (!dialog || !dialog.close) return;
    if (dialog.open) dialog.close();
    if (dialog._uiTrigger && dialog._uiTrigger.focus) dialog._uiTrigger.focus();
  }

  function initDialogs() {
    var dialogs = document.querySelectorAll("dialog[data-ui-dialog]");
    for (var i = 0; i < dialogs.length; i += 1) {
      (function (dialog) {
        if (dialog._uiBound) return;
        dialog._uiBound = true;
        dialog.addEventListener("close", function () {
          if (dialog._uiTrigger && dialog._uiTrigger.focus) dialog._uiTrigger.focus();
        });
        dialog.addEventListener("click", function (event) {
          if (event.target === dialog) closeDialog(dialog);
        });
      })(dialogs[i]);
    }
  }

  function initTabs(scope) {
    var rootNode = scope || document;
    var lists = rootNode.querySelectorAll('[role="tablist"][data-ui-tabs]');
    for (var i = 0; i < lists.length; i += 1) {
      (function (list) {
        if (list._uiTabBound) return;
        list._uiTabBound = true;
        var tabs = Array.prototype.slice.call(list.querySelectorAll('[role="tab"]'));
        if (!tabs.length) return;
        function activate(index) {
          var tab = tabs[(index + tabs.length) % tabs.length];
          if (!tab) return;
          tabs.forEach(function (item) {
            item.setAttribute("tabindex", item === tab ? "0" : "-1");
          });
          tab.focus();
          tab.click();
        }
        tabs.forEach(function (tab, index) {
          tab.setAttribute("tabindex", tab.getAttribute("aria-selected") === "true" ? "0" : "-1");
          tab.addEventListener("keydown", function (event) {
            if (event.key === "ArrowRight" || event.key === "ArrowDown") {
              event.preventDefault();
              activate(index + 1);
            } else if (event.key === "ArrowLeft" || event.key === "ArrowUp") {
              event.preventDefault();
              activate(index - 1);
            } else if (event.key === "Home") {
              event.preventDefault();
              activate(0);
            } else if (event.key === "End") {
              event.preventDefault();
              activate(tabs.length - 1);
            }
          });
        });
      })(lists[i]);
    }
  }

  function toast(message, tone) {
    if (!message) return null;
    var region = document.querySelector(".ui-toast-region");
    if (!region) {
      region = document.createElement("div");
      region.className = "ui-toast-region";
      region.setAttribute("role", "status");
      region.setAttribute("aria-live", "polite");
      document.body.appendChild(region);
    }
    var node = document.createElement("div");
    node.className = "ui-toast" + (tone ? " ui-toast--" + tone : "");
    node.textContent = String(message);
    region.appendChild(node);
    global.setTimeout(function () {
      node.remove();
    }, 4500);
    return node;
  }

  function copyText(text) {
    var value = String(text || "");
    if (!value) return Promise.resolve(false);
    if (global.navigator && global.navigator.clipboard && global.navigator.clipboard.writeText) {
      return global.navigator.clipboard.writeText(value).then(
        function () { return true; },
        function () { return fallbackCopy(value); }
      );
    }
    return Promise.resolve(fallbackCopy(value));
  }

  function fallbackCopy(value) {
    try {
      var area = document.createElement("textarea");
      area.value = value;
      area.className = "ui-sr-only";
      document.body.appendChild(area);
      area.focus();
      area.select();
      var ok = document.execCommand("copy");
      area.remove();
      return Boolean(ok);
    } catch (_error) {
      return false;
    }
  }

  function setBusy(button, busy) {
    if (!button) return;
    if (busy) {
      button.setAttribute("aria-busy", "true");
      button.disabled = true;
    } else {
      button.removeAttribute("aria-busy");
      button.disabled = false;
    }
  }

  function fieldError(input, message) {
    if (!input) return;
    var field = input.closest(".ui-field") || input.parentElement;
    if (!field) return;
    var error = field.querySelector(".ui-error-text");
    if (!error) {
      error = document.createElement("p");
      error.className = "ui-error-text";
      error.setAttribute("role", "alert");
      field.appendChild(error);
    }
    if (!error.id) error.id = "ui-error-" + Math.random().toString(36).slice(2, 10);
    error.textContent = String(message || "");
    input.setAttribute("aria-invalid", "true");
    input.setAttribute("aria-describedby", error.id);
  }

  function clearFieldError(input) {
    if (!input) return;
    var field = input.closest(".ui-field") || input.parentElement;
    if (!field) return;
    var error = field.querySelector(".ui-error-text");
    if (error) error.textContent = "";
    input.removeAttribute("aria-invalid");
    input.removeAttribute("aria-describedby");
  }

  function confirmAction(options) {
    options = options || {};
    if (!document.body || !global.HTMLDialogElement) return Promise.resolve(global.confirm(options.message || pickText("确认执行？", "Confirm action?")));
    return new Promise(function (resolve) {
      var dialog = document.createElement("dialog");
      dialog.className = "ui-dialog";
      dialog.setAttribute("data-ui-dialog", "");
      var title = options.title || pickText("确认操作", "Confirm");
      var message = options.message || "";
      var confirmLabel = options.confirmLabel || pickText("确认", "Confirm");
      var cancelLabel = options.cancelLabel || pickText("取消", "Cancel");
      var danger = options.tone === "danger";
      dialog.innerHTML =
        '<div class="ui-dialog__head"><div><h2 class="ui-dialog__title"></h2>' +
        '<p class="ui-dialog__desc"></p></div></div>' +
        '<div class="ui-dialog__footer"><button type="button" class="ui-btn ui-btn--secondary" data-ui-cancel></button>' +
        '<button type="button" class="ui-btn ' + (danger ? "ui-btn--danger" : "") + '" data-ui-confirm></button></div>';
      dialog.querySelector(".ui-dialog__title").textContent = title;
      dialog.querySelector(".ui-dialog__desc").textContent = message;
      dialog.querySelector("[data-ui-cancel]").textContent = cancelLabel;
      dialog.querySelector("[data-ui-confirm]").textContent = confirmLabel;
      document.body.appendChild(dialog);
      function finish(value) {
        if (dialog.open) dialog.close();
        dialog.remove();
        resolve(Boolean(value));
      }
      dialog.querySelector("[data-ui-cancel]").addEventListener("click", function () { finish(false); });
      dialog.querySelector("[data-ui-confirm]").addEventListener("click", function () { finish(true); });
      dialog.addEventListener("cancel", function (event) {
        event.preventDefault();
        finish(false);
      });
      dialog.addEventListener("click", function (event) {
        if (event.target === dialog) finish(false);
      });
      openDialog(dialog);
    });
  }

  function init() {
    bindThemeListeners();
    applyFromStorage();
    applyLocaleFromStorage();
    initDialogs();
    initTabs(document);
  }

  var i18nApi = {
    STORAGE_KEY: LOCALE_STORAGE_KEY,
    SUPPORTED: SUPPORTED_LOCALES.slice(),
    normalize: normalizeLocale,
    resolveLocale: resolveLocale,
    getLocale: getLocale,
    setLocale: setLocale,
    toggleLocale: toggleLocale,
    applyFromStorage: applyLocaleFromStorage,
    register: registerMessages,
    registerPhrases: registerPhrases,
    translatePhrase: translatePhrase,
    t: translate,
    pick: pickText,
    isEn: isEn,
    apply: applyTranslations,
    onChange: onLocaleChange
  };

  global.NREUI = {
    HOST_THEMES: HOST_THEMES.slice(),
    mode: mode,
    resolveTheme: resolveTheme,
    applyTheme: applyTheme,
    applyFromStorage: applyFromStorage,
    setTheme: setTheme,
    toggleTheme: toggleTheme,
    i18n: i18nApi,
    openDialog: openDialog,
    closeDialog: closeDialog,
    initDialogs: initDialogs,
    initTabs: initTabs,
    toast: toast,
    copyText: copyText,
    setBusy: setBusy,
    fieldError: fieldError,
    clearFieldError: clearFieldError,
    confirm: confirmAction
  };

  /* Apply immediately, before stylesheets paint. */
  applyFromStorage();
  applyLocaleFromStorage();

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", init, { once: true });
  } else {
    init();
  }
})(window);
