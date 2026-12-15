import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import vm from 'node:vm';
import { fileURLToPath } from 'node:url';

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
