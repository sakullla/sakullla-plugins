import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import vm from 'node:vm';
import { fileURLToPath } from 'node:url';
import { loadPlugins, MAIN_SCENES, openScene, settle, withBrowser } from './audit-runtime.mjs';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const REPO_ROOT = path.resolve(__dirname, '..', '..');
const UI_KIT_PATH = path.join(REPO_ROOT, 'internal', 'ui', 'design-system', 'ui-kit.js');

function loadUIKit({ mode = 'host', themeKey = '', storage = {}, browserLang = 'zh-CN' } = {}) {
  const store = new Map(Object.entries(storage));
  const attrs = new Map([['data-theme-mode', mode]]);
  if (themeKey) attrs.set('data-theme-key', themeKey);
  const windowListeners = new Map();

  const rootEl = {
    lang: '',
    dataset: {},
    getAttribute(name) {
      return attrs.has(name) ? attrs.get(name) : null;
    },
    setAttribute(name, value) {
      attrs.set(name, String(value));
      if (name === 'lang') this.lang = String(value);
    },
    removeAttribute(name) {
      attrs.delete(name);
    },
    hasAttribute(name) {
      return attrs.has(name);
    },
  };

  const doc = {
    documentElement: rootEl,
    body: null,
    title: '',
    readyState: 'complete',
    querySelectorAll() {
      return [];
    },
    querySelector() {
      return null;
    },
    addEventListener() {},
  };

  const localStorage = {
    getItem(key) {
      return store.has(key) ? store.get(key) : null;
    },
    setItem(key, value) {
      store.set(key, String(value));
    },
    removeItem(key) {
      store.delete(key);
    },
  };

  const sandbox = {
    window: null,
    document: doc,
    localStorage,
    navigator: { language: browserLang, languages: [browserLang] },
    matchMedia() {
      return { matches: false, addEventListener() {} };
    },
    addEventListener(type, fn) {
      if (!windowListeners.has(type)) windowListeners.set(type, []);
      windowListeners.get(type).push(fn);
    },
    setTimeout,
    clearTimeout,
    WeakMap,
    Map,
    Set,
    Promise,
    RegExp,
    Object,
    Array,
    String,
    Boolean,
    Number,
    Math,
    console,
  };
  sandbox.window = sandbox;

  const source = fs.readFileSync(UI_KIT_PATH, 'utf8');
  vm.runInNewContext(source, sandbox, { filename: UI_KIT_PATH });
  return {
    NREUI: sandbox.NREUI,
    rootEl,
    store,
    dispatchWindowEvent(type, event) {
      for (const fn of windowListeners.get(type) || []) {
        fn(event);
      }
    },
  };
}

test('host mode reads localStorage.nre_locale and reacts to same-origin storage events', () => {
  const env = loadUIKit({ mode: 'host', storage: { nre_locale: 'en-US' } });
  assert.equal(env.NREUI.i18n.getLocale(), 'en-US');
  assert.equal(env.NREUI.i18n.isEn(), true);
  assert.equal(env.rootEl.getAttribute('lang'), 'en-US');
  assert.equal(env.NREUI.i18n.pick('中文', 'English'), 'English');

  const observed = [];
  env.NREUI.i18n.onChange((locale) => observed.push(locale));

  env.store.set('nre_locale', 'zh-CN');
  env.dispatchWindowEvent('storage', { key: 'nre_locale', newValue: 'zh-CN' });
  assert.equal(env.NREUI.i18n.getLocale(), 'zh-CN');
  assert.equal(env.rootEl.getAttribute('lang'), 'zh-CN');
  assert.deepEqual(observed, ['zh-CN']);

  env.store.set('nre_locale', 'en');
  env.dispatchWindowEvent('storage', { key: 'nre_locale', newValue: 'en' });
  assert.equal(env.NREUI.i18n.getLocale(), 'en-US');
  assert.deepEqual(observed, ['zh-CN', 'en-US']);
});

test('standalone mode follows browser language default and supports manual toggleLocale', () => {
  const env = loadUIKit({
    mode: 'standalone',
    themeKey: 'nre.webdav.theme',
    browserLang: 'en-GB',
  });
  assert.equal(env.NREUI.i18n.getLocale(), 'en-US');
  assert.equal(env.rootEl.getAttribute('lang'), 'en-US');

  env.NREUI.i18n.toggleLocale();
  assert.equal(env.NREUI.i18n.getLocale(), 'zh-CN');
  assert.equal(env.store.get('nre.webdav.locale'), 'zh-CN');

  env.NREUI.i18n.toggleLocale();
  assert.equal(env.NREUI.i18n.getLocale(), 'en-US');
  assert.equal(env.store.get('nre.webdav.locale'), 'en-US');
});

test('registerPhrases and translatePhrase translate exact phrases and regex patterns', () => {
  const env = loadUIKit({ mode: 'host', storage: { nre_locale: 'en-US' } });
  env.NREUI.i18n.registerPhrases({
    exact: { '保存配置': 'Save Configuration' },
    patterns: [[/^共 (\d+) 条记录$/, 'Total $1 records']],
  });
  assert.equal(env.NREUI.i18n.translatePhrase('保存配置'), 'Save Configuration');
  assert.equal(env.NREUI.i18n.translatePhrase('  共 12 条记录  '), '  Total 12 records  ');
});

test('all 9 custom plugin UIs wire NREUI.i18n and rate-limit schema exposes bilingual copy', () => {
  const pluginApps = [
    'plugins/accelerator-sources/web/static/app.js',
    'plugins/cloudflare-dns/ui/app.js',
    'plugins/docker-app/assets/ui/app.js',
    'plugins/doh/static/app.js',
    'plugins/ip-policy/assets/ui/app.js',
    'plugins/reverse-l4/assets/ui/app.js',
    'plugins/shadowsocks-server/assets/ui/app.js',
    'plugins/waf/assets/ui/app.js',
    'plugins/webdav/static/app.js',
  ];
  for (const rel of pluginApps) {
    const content = fs.readFileSync(path.join(REPO_ROOT, rel), 'utf8');
    assert.match(
      content,
      /NREUI\.i18n|registerPhrases|i18n\.register/,
      `${rel} must wire shared NREUI.i18n translations`,
    );
  }

  const schemaText = fs.readFileSync(
    path.join(REPO_ROOT, 'plugins/rate-limit/ui.schema.json'),
    'utf8',
  );
  const schema = JSON.parse(schemaText);
  assert.ok(schema.title || schema.properties, 'rate-limit ui.schema.json must parse cleanly');
  assert.match(schemaText, /Rate Limit|rate limit|Requests|Burst/i, 'rate-limit ui.schema.json should include English copy');
});

test('host mode falls back to browser language when nre_locale is unset and syncToggles refreshes kit-generated aria-labels', () => {
  const hostEn = loadUIKit({ mode: 'host', browserLang: 'en-GB' });
  assert.equal(hostEn.NREUI.i18n.getLocale(), 'en-US');
  assert.equal(hostEn.NREUI.i18n.resolveLocale({ mode: 'host', raw: '', browserLang: 'en-US' }).source, 'browser');
  assert.equal(hostEn.NREUI.i18n.resolveLocale({ mode: 'host', raw: '', browserLang: 'fr-FR' }).locale, 'zh-CN');

  // Verify kit-generated theme toggle aria-label refreshes on locale change without touching custom labels.
  const makeNode = (initial = {}) => {
    const map = new Map(Object.entries(initial));
    return {
      getAttribute(k) { return map.has(k) ? map.get(k) : null; },
      setAttribute(k, v) { map.set(k, String(v)); },
      hasAttribute(k) { return map.has(k); },
      removeAttribute(k) { map.delete(k); },
    };
  };
  const autoToggle = makeNode();
  const customToggle = makeNode({ 'aria-label': 'Custom theme switcher' });
  const store = new Map([['nre_locale', 'zh-CN']]);
  const attrs = new Map([['data-theme-mode', 'standalone'], ['data-theme-key', 'demo.theme']]);
  const rootEl = {
    getAttribute(k) { return attrs.has(k) ? attrs.get(k) : null; },
    setAttribute(k, v) { attrs.set(k, String(v)); },
    hasAttribute(k) { return attrs.has(k); },
    removeAttribute(k) { attrs.delete(k); },
  };
  const doc = {
    documentElement: rootEl,
    body: { querySelectorAll: () => [] },
    readyState: 'complete',
    querySelectorAll(sel) {
      if (sel === '[data-ui-theme-toggle]') return [autoToggle, customToggle];
      return [];
    },
    querySelector() { return null; },
    addEventListener() {},
  };
  const sandbox = {
    window: null,
    document: doc,
    localStorage: {
      getItem: (k) => (store.has(k) ? store.get(k) : null),
      setItem: (k, v) => store.set(k, String(v)),
      removeItem: (k) => store.delete(k),
    },
    navigator: { language: 'zh-CN', languages: ['zh-CN'] },
    matchMedia: () => ({ matches: false, addEventListener() {} }),
    addEventListener() {},
    setTimeout, clearTimeout, WeakMap, Map, Set, Promise, RegExp, Object, Array, String, Boolean, Number, Math, console,
  };
  sandbox.window = sandbox;
  vm.runInNewContext(fs.readFileSync(UI_KIT_PATH, 'utf8'), sandbox, { filename: UI_KIT_PATH });
  assert.equal(autoToggle.getAttribute('aria-label'), '切换到深色主题');
  assert.equal(customToggle.getAttribute('aria-label'), 'Custom theme switcher');
  sandbox.NREUI.i18n.setLocale('en-US');
  assert.equal(autoToggle.getAttribute('aria-label'), 'Switch to dark theme');
  assert.equal(customToggle.getAttribute('aria-label'), 'Custom theme switcher');
});

const CJK_RE = /[\u4e00-\u9fff]/;

// Intentional language-toggle labels and Chinese fixture data values from capture-plugin mocks.
const ALLOWED_CJK_TOKENS = [
  '切换为简体中文',
  '中文',
  '节点 A',
  '节点 B',
  '香港边缘',
  '东京核心',
  '香港节点',
  '洛杉矶节点',
  '香港入口',
  '香港中继',
  '家庭出口',
  '实验室出口',
  '内网 Web',
  '内网 DNS',
  '游戏入口',
  '主存储 S3',
  '内网 MinIO',
  '升级前快照',
  '下线归档',
  '中国省份数据库',
  '广西壮族自治区',
  '北京市',
  '广东省',
  '2026 年 10 月',
];

function stripAllowedCjk(text) {
  let out = String(text || '');
  for (const token of ALLOWED_CJK_TOKENS) {
    out = out.split(token).join('');
  }
  return out;
}

const INSPECT_EN_DOM_EXPR = `(() => {
  const CJK = /[\\u4e00-\\u9fff]/;
  const ATTRS = ["placeholder", "title", "aria-label", "data-label-show", "data-label-hide"];
  const SKIP = new Set(["SCRIPT", "STYLE", "NOSCRIPT", "SVG"]);
  const hits = [];
  if (CJK.test(document.title)) hits.push({ kind: "title", tag: "title", text: document.title });
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  let node;
  while ((node = walker.nextNode())) {
    const text = (node.nodeValue || "").trim();
    if (!text || !CJK.test(text)) continue;
    let el = node.parentElement;
    let skip = false;
    while (el) {
      if (SKIP.has(el.tagName) || el.hidden || el.getAttribute("aria-hidden") === "true") { skip = true; break; }
      const cs = getComputedStyle(el);
      if (cs.display === "none" || cs.visibility === "hidden") { skip = true; break; }
      el = el.parentElement;
    }
    if (!skip) {
      const p = node.parentElement;
      hits.push({ kind: "text", tag: p.tagName.toLowerCase() + (p.id ? "#" + p.id : ""), text });
    }
  }
  for (const el of document.querySelectorAll("*")) {
    if (SKIP.has(el.tagName)) continue;
    for (const attr of ATTRS) {
      const val = el.getAttribute(attr);
      if (val && CJK.test(val)) {
        hits.push({ kind: "attr:" + attr, tag: el.tagName.toLowerCase() + (el.id ? "#" + el.id : ""), text: val });
      }
    }
  }
  const deployLog = document.querySelector("#deploy-progress-log");
  return {
    lang: document.documentElement.getAttribute("lang"),
    locale: document.documentElement.getAttribute("data-locale"),
    deployLogText: deployLog ? deployLog.textContent.trim() : null,
    hits,
  };
})()`;

test('headless Chromium en-US renders all 43 scenes across 9 plugins with zero untranslated Chinese UI copy', { timeout: 120000 }, async () => {
  const plugins = await loadPlugins();
  // Scenes whose deterministic setup polls Chinese copy before switching to en-US via storage event.
  const zhSetupThenSwitch = new Set(['ip-policy/entry', 'reverse-l4/mappings']);
  const leaks = [];
  let checkedScenes = 0;

  await withBrowser(async (browser) => {
    for (const plugin of plugins) {
      for (const scene of plugin.scenes) {
        checkedScenes += 1;
        const key = `${plugin.id}/${scene.name}`;
        const startLocale = zhSetupThenSwitch.has(key) ? 'zh-CN' : 'en-US';
        const opened = await openScene(browser, plugin, scene.name, { theme: 'light', locale: startLocale });
        try {
          if (startLocale === 'zh-CN') {
            await opened.page.evaluate(`(() => {
              localStorage.setItem("nre_locale", "en-US");
              window.dispatchEvent(new StorageEvent("storage", { key: "nre_locale", newValue: "en-US" }));
            })()`);
            await settle(opened.page);
          }
          const res = await opened.page.evaluate(INSPECT_EN_DOM_EXPR);
          assert.equal(res.locale, 'en-US', `${key} should report data-locale="en-US"`);
          assert.equal(res.lang, 'en-US', `${key} should report lang="en-US"`);
          if (plugin.id === 'docker-app' && res.deployLogText !== null) {
            assert.equal(CJK_RE.test(res.deployLogText), false, `${key} #deploy-progress-log leaked Chinese: ${res.deployLogText}`);
          }
          for (const hit of res.hits) {
            const remainder = stripAllowedCjk(hit.text);
            if (CJK_RE.test(remainder)) {
              leaks.push(`${key} [${hit.kind}] <${hit.tag}> ${JSON.stringify(hit.text)}`);
            }
          }
        } finally {
          await opened.close();
        }
      }
    }

    // Verify live storage sync (en-US -> zh-CN -> en-US) and R9 probe-unavailable phrase translation on docker-app.
    const dockerPlugin = plugins.find((p) => p.id === 'docker-app');
    const dockerOpened = await openScene(browser, dockerPlugin, MAIN_SCENES['docker-app'], { theme: 'light', locale: 'en-US' });
    try {
      const r9Check = await dockerOpened.page.evaluate(`(() => {
        const samples = [
          "实时状态暂不可用（显示上次已知状态）",
          "暂时无法连接目标节点探测容器状态，请稍后重试。",
          "alpha 实时状态暂不可用（显示上次已知状态）。timeout",
          "2 个应用的实时状态暂不可用（显示上次已知状态），可重试探测。",
          "正在读取 alpha 的详情…",
          "等待部署日志…",
        ];
        return samples.map((s) => ({ src: s, out: window.NREUI.i18n.translatePhrase(s) }));
      })()`);
      for (const item of r9Check) {
        assert.equal(CJK_RE.test(item.out), false, `docker-app translatePhrase leaked Chinese for ${item.src}: ${item.out}`);
      }
      await dockerOpened.page.evaluate(`(() => {
        localStorage.setItem("nre_locale", "zh-CN");
        window.dispatchEvent(new StorageEvent("storage", { key: "nre_locale", newValue: "zh-CN" }));
      })()`);
      await settle(dockerOpened.page);
      assert.equal(await dockerOpened.page.evaluate('document.documentElement.getAttribute("data-locale")'), 'zh-CN');
      assert.match(await dockerOpened.page.evaluate('document.body.innerText'), /应用|部署/);
    } finally {
      await dockerOpened.close();
    }

    // Verify standalone manual locale toggle on accelerator-sources.
    const accelPlugin = plugins.find((p) => p.id === 'accelerator-sources');
    const accelOpened = await openScene(browser, accelPlugin, MAIN_SCENES['accelerator-sources'], { theme: 'light', locale: 'zh-CN' });
    try {
      assert.equal(await accelOpened.page.evaluate('document.documentElement.getAttribute("data-locale")'), 'zh-CN');
      await accelOpened.driver.click('[data-ui-locale-toggle]');
      await settle(accelOpened.page);
      assert.equal(await accelOpened.page.evaluate('document.documentElement.getAttribute("data-locale")'), 'en-US');
      const convertKind = await accelOpened.page.evaluate('document.querySelector("#convert-kind")?.textContent?.trim()');
      assert.equal(convertKind, 'GitHub File');
    } finally {
      await accelOpened.close();
    }
  });

  assert.equal(checkedScenes, 43, 'must audit all 43 deterministic scenes across 9 plugins');
  assert.deepEqual(leaks, [], `Untranslated Chinese UI strings found in en-US:\n${leaks.join('\n')}`);
});
