#!/usr/bin/env node
// Headless Chromium E2E test suite for the Rate-Limit dedicated management UI.
import assert from "node:assert/strict";
import { createServer } from "node:http";
import { spawn } from "node:child_process";
import { access, readFile, mkdtemp, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { setTimeout as delay } from "node:timers/promises";

const repo = resolve(dirname(fileURLToPath(import.meta.url)), "../../../..");
const assets = join(repo, "plugins/rate-limit/assets/ui");

async function eventually(check, description, timeout = 10000) {
  const deadline = Date.now() + timeout;
  do {
    if (await check()) return;
    await delay(40);
  } while (Date.now() < deadline);
  throw new Error(`Timed out: ${description}`);
}

async function findBrowser() {
  const candidates = [
    process.env.NRE_UI_BROWSER,
    "/usr/bin/google-chrome",
    "/usr/bin/chromium",
    "/usr/bin/chromium-browser",
    "C:/Program Files/Google/Chrome/Application/chrome.exe",
    "C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe",
    "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
  ].filter(Boolean);
  for (const candidate of candidates) {
    try {
      await access(candidate);
      return candidate;
    } catch {
      /* Try next executable. */
    }
  }
  throw new Error("No Chromium browser found. Set NRE_UI_BROWSER to a valid browser path.");
}

class Page {
  constructor(socket) {
    this.socket = socket;
    this.id = 0;
    this.pending = new Map();
    this.errors = [];
    socket.addEventListener("message", ({ data }) => {
      const msg = JSON.parse(data);
      const pending = this.pending.get(msg.id);
      if (pending) {
        this.pending.delete(msg.id);
        clearTimeout(pending.timer);
        if (msg.error) pending.reject(new Error(JSON.stringify(msg.error)));
        else pending.resolve(msg.result);
      }
      if (msg.method === "Runtime.exceptionThrown") {
        this.errors.push(
          msg.params.exceptionDetails?.exception?.description ||
            msg.params.exceptionDetails?.text ||
            "Runtime exception"
        );
      }
    });
  }

  send(method, params = {}) {
    const id = ++this.id;
    return new Promise((resolveReq, rejectReq) => {
      const timer = setTimeout(() => {
        this.pending.delete(id);
        rejectReq(new Error(`CDP timeout: ${method}`));
      }, 15000);
      this.pending.set(id, { resolve: resolveReq, reject: rejectReq, timer });
      this.socket.send(JSON.stringify({ id, method, params }));
    });
  }

  async evaluate(expression) {
    const result = await this.send("Runtime.evaluate", {
      expression,
      awaitPromise: true,
      returnByValue: true,
    });
    if (result.exceptionDetails) {
      throw new Error(JSON.stringify(result.exceptionDetails));
    }
    return result.result.value;
  }

  async navigate(url) {
    await this.send("Page.navigate", { url });
    await eventually(() => this.evaluate("document.readyState === 'complete'"), "page load");
    await this.evaluate("new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)))");
  }

  async click(selector) {
    const point = await this.evaluate(`(() => {
      const node = document.querySelector(${JSON.stringify(selector)});
      if (!node || node.disabled || !node.getClientRects().length) {
        throw new Error("Unreachable control: " + ${JSON.stringify(selector)});
      }
      node.scrollIntoView({ block: "center" });
      const r = node.getBoundingClientRect();
      return { x: r.x + r.width / 2, y: r.y + r.height / 2 };
    })()`);
    await this.send("Input.dispatchMouseEvent", {
      type: "mousePressed",
      button: "left",
      clickCount: 1,
      ...point,
    });
    await this.send("Input.dispatchMouseEvent", {
      type: "mouseReleased",
      button: "left",
      clickCount: 1,
      ...point,
    });
  }

  async fill(selector, value) {
    await this.evaluate(`(() => {
      const node = document.querySelector(${JSON.stringify(selector)});
      if (!node) throw new Error("Missing input: " + ${JSON.stringify(selector)});
      node.focus();
      node.value = ${JSON.stringify(String(value))};
      node.dispatchEvent(new Event("input", { bubbles: true }));
      node.dispatchEvent(new Event("change", { bubbles: true }));
    })()`);
  }

  async select(selector, value) {
    await this.evaluate(`(() => {
      const node = document.querySelector(${JSON.stringify(selector)});
      if (!node) throw new Error("Missing select: " + ${JSON.stringify(selector)});
      node.value = ${JSON.stringify(String(value))};
      node.dispatchEvent(new Event("change", { bubbles: true }));
    })()`);
  }

  async pressKey(name) {
    const specs = {
      Tab: { key: "Tab", code: "Tab", windowsVirtualKeyCode: 9, nativeVirtualKeyCode: 9 },
      Enter: { key: "Enter", code: "Enter", windowsVirtualKeyCode: 13, nativeVirtualKeyCode: 13, text: "\r" },
      Escape: { key: "Escape", code: "Escape", windowsVirtualKeyCode: 27, nativeVirtualKeyCode: 27 },
    };
    const spec = specs[name];
    assert.ok(spec, `unknown key ${name}`);
    const base = {
      key: spec.key,
      code: spec.code,
      windowsVirtualKeyCode: spec.windowsVirtualKeyCode,
      nativeVirtualKeyCode: spec.nativeVirtualKeyCode,
    };
    await this.send("Input.dispatchKeyEvent", { type: "rawKeyDown", ...base });
    if (spec.text) {
      await this.send("Input.dispatchKeyEvent", {
        type: "char",
        ...base,
        text: spec.text,
        unmodifiedText: spec.text,
      });
    }
    await this.send("Input.dispatchKeyEvent", { type: "keyUp", ...base });
    await delay(40);
  }

  visible(selector) {
    return this.evaluate(
      `Boolean(document.querySelector(${JSON.stringify(selector)})?.getClientRects().length)`
    );
  }

  waitVisible(selector) {
    return eventually(() => this.visible(selector), `visible ${selector}`);
  }
}

const defaultConfig = () => ({
  enabled: true,
  max_keys: 4096,
  http: {
    source: { emission_interval_ns: 100000000, burst: 20 },
    global: { enabled: false, emission_interval_ns: 10000000, burst: 200 },
  },
  l4: {
    source: { emission_interval_ns: 200000000, burst: 10 },
  },
});

const presets = [
  { id: "standard-web", config: defaultConfig() },
  {
    id: "strict-api",
    config: {
      enabled: true,
      max_keys: 8192,
      http: {
        source: { emission_interval_ns: 200000000, burst: 10 },
        global: { enabled: true, emission_interval_ns: 20000000, burst: 100 },
      },
      l4: { source: { emission_interval_ns: 500000000, burst: 5 } },
    },
  },
  {
    id: "high-throughput-media",
    config: {
      enabled: true,
      max_keys: 16384,
      http: {
        source: { emission_interval_ns: 20000000, burst: 100 },
        global: { enabled: false, emission_interval_ns: 2000000, burst: 1000 },
      },
      l4: { source: { emission_interval_ns: 50000000, burst: 40 } },
    },
  },
  {
    id: "l4-guard",
    config: {
      enabled: true,
      max_keys: 8192,
      http: {
        source: { emission_interval_ns: 100000000, burst: 20 },
        global: { enabled: false, emission_interval_ns: 10000000, burst: 200 },
      },
      l4: { source: { emission_interval_ns: 1000000000, burst: 4 } },
    },
  },
];

const entries = [
  {
    entry: { node_id: "edge-hk", kind: "http", id: "rule-http-api", token: "tok-1" },
    desired: { version: { revision: 3, instance_version: 2 }, settings: { default_mode: "enforce" } },
    node: { phase: "applied", generation: "gen-03" },
  },
  {
    entry: { node_id: "edge-tyo", kind: "l4", id: "rule-l4-relay", token: "tok-2" },
    desired: { version: { revision: 2, instance_version: 2 }, settings: { default_mode: "enforce" } },
    node: { phase: "applied", generation: "gen-02" },
  },
];

const events = [
  {
    code: "rate_limit.denied",
    action: "deny",
    disposition: "deny",
    reason: "http_source_bucket_exhausted",
    site: "api.example.test",
    path: "/api/v1/tokens",
    rule_id: "rule-http-api",
    agent_id: "edge-hk",
    created_at: "2026-10-17T08:12:00Z",
    digest: "f1a2b3c4d5e67890",
    context: {
      instance_id: "rl-inst-1",
      entry_id: "rule-http-api",
      node_id: "edge-hk",
      generation: "gen-03",
      source_address: "198.51.100.42",
      mode: "enforce",
      reason: "rate_limited",
    },
  },
];

let config = defaultConfig();
let stateStatus = 0;
let diagStatus = 0;
let canWrite = true;
let stateIssues = [];
let diagIssues = [];
let agentsDelayMs = 0;
const apiCalls = [];
let lastPostedConfig = null;
let resetCount = 0;

const server = createServer(async (req, res) => {
  try {
    const url = new URL(req.url, "http://127.0.0.1");
    const json = (status, body) => {
      res.writeHead(status, { "Content-Type": "application/json; charset=utf-8", "Cache-Control": "no-store" });
      res.end(JSON.stringify(body));
    };

    if (url.pathname === "/panel-api/agents") {
      if (agentsDelayMs > 0) await delay(agentsDelayMs);
      return json(200, {
        agents: [
          { id: "edge-hk", name: "edge-hk", online: true },
          { id: "edge-tyo", name: "edge-tyo", online: true },
        ],
      });
    }

    if (url.pathname === "/api/state") {
      apiCalls.push({ path: url.pathname, query: Object.fromEntries(url.searchParams) });
      const includePolicy = url.searchParams.get("include_policy") !== "false";
      const activeStatus = !includePolicy && diagStatus ? diagStatus : stateStatus;
      if (activeStatus === 403) {
        return json(403, { ready: false, error: "无权管理速率限制。" });
      }
      if (activeStatus === 503) {
        return json(503, { ready: false, error: "暂时无法管理速率限制。" });
      }
      const includeEntries = url.searchParams.get("include_entries") !== "false";
      const includeEvents = url.searchParams.get("include_events") !== "false";
      const agentId = (url.searchParams.get("agent_id") || "").trim();
      const disp = (url.searchParams.get("disposition") || "").trim().toLowerCase();
      const filteredEvents = events.filter(
        (ev) => (!agentId || ev.agent_id === agentId) && (!disp || ev.disposition === disp)
      );
      return json(200, {
        ready: true,
        config,
        presets,
        policy: includePolicy ? { instance_id: "rl-inst-1", stage: { kind: "rate" } } : undefined,
        entries: includeEntries ? entries : [],
        entries_available: includeEntries,
        events: includeEvents && agentId ? filteredEvents : [],
        events_available: includeEvents && Boolean(agentId),
        issues: includePolicy ? stateIssues : diagIssues,
        access: { can_read: true, can_write: canWrite },
      });
    }

    if (url.pathname === "/api/config" && req.method === "POST") {
      let raw = "";
      for await (const chunk of req) raw += chunk;
      const parsed = JSON.parse(raw || "{}");
      lastPostedConfig = parsed;
      config = parsed;
      return json(200, {
        ready: true,
        config,
        presets,
        entries: [],
        events: [],
        issues: [],
        access: { can_read: true, can_write: true },
      });
    }

    if (url.pathname === "/api/reset" && req.method === "POST") {
      resetCount += 1;
      config = defaultConfig();
      return json(200, {
        ready: true,
        config,
        presets,
        entries: [],
        events: [],
        issues: [],
        access: { can_read: true, can_write: true },
      });
    }

    const name = url.pathname === "/" ? "index.html" : url.pathname.slice(1);
    if (!["index.html", "app.js", "style.css", "ui-kit.css", "ui-kit.js"].includes(name)) {
      res.statusCode = 404;
      return res.end();
    }
    const contentTypes = {
      "index.html": "text/html; charset=utf-8",
      "app.js": "text/javascript; charset=utf-8",
      "style.css": "text/css; charset=utf-8",
      "ui-kit.css": "text/css; charset=utf-8",
      "ui-kit.js": "text/javascript; charset=utf-8",
    };
    res.writeHead(200, { "Content-Type": contentTypes[name], "Cache-Control": "no-store" });
    res.end(await readFile(join(assets, name)));
  } catch (error) {
    res.statusCode = 500;
    res.end(error.message);
  }
});

let browser;
let profile;

try {
  await new Promise((r) => server.listen(0, "127.0.0.1", r));
  const origin = `http://127.0.0.1:${server.address().port}`;
  profile = await mkdtemp(join(tmpdir(), "rate-limit-ui-test-"));
  browser = spawn(
    await findBrowser(),
    [
      "--headless=new",
      "--lang=zh-CN",
      ...(process.getuid?.() === 0 ? ["--no-sandbox"] : []),
      "--no-first-run",
      "--no-default-browser-check",
      "--remote-debugging-port=0",
      `--user-data-dir=${profile}`,
      "about:blank",
    ],
    {
      stdio: "ignore",
      windowsHide: true,
      env: { ...process.env, LANG: "zh_CN.UTF-8", LC_ALL: "zh_CN.UTF-8" },
    }
  );

  let debugPort;
  await eventually(async () => {
    try {
      const content = await readFile(join(profile, "DevToolsActivePort"), "utf8");
      debugPort = content.split("\n")[0].trim();
      return Boolean(debugPort);
    } catch {
      return false;
    }
  }, "browser DevTools port");

  const targets = await (await fetch(`http://127.0.0.1:${debugPort}/json/list`)).json();
  const ws = new WebSocket(targets.find((t) => t.type === "page").webSocketDebuggerUrl);
  await new Promise((resOpen, rejOpen) => {
    ws.addEventListener("open", resOpen, { once: true });
    ws.addEventListener("error", rejOpen, { once: true });
  });

  const page = new Page(ws);
  await page.send("Runtime.enable");
  await page.send("Page.enable");
  const currentUA = await page.evaluate("navigator.userAgent");
  await page.send("Emulation.setUserAgentOverride", {
    userAgent: currentUA,
    acceptLanguage: "zh-CN,zh;q=0.9",
  });
  await page.send("Emulation.setDeviceMetricsOverride", {
    width: 1440,
    height: 900,
    deviceScaleFactor: 1,
    mobile: false,
  });

  // 1. Overview & scoped initial fetch
  await page.navigate(`${origin}/?agent_id=edge-hk`);
  await page.waitVisible('#rl-app[data-ready="true"]');
  assert.ok(apiCalls.length >= 1, "expected initial /api/state call");
  assert.equal(apiCalls[0].query.include_entries, "false");
  assert.equal(apiCalls[0].query.include_events, "false");
  assert.equal(await page.evaluate("document.querySelectorAll('#preset-grid .rl-preset-card').length"), 4);
  assert.equal(await page.evaluate("document.querySelectorAll('#overview-summary-body tr').length"), 3);
  assert.equal(await page.visible("#scope-notice"), true);
  console.log("PASS 1: overview render, scoped initial fetch, KPIs, presets, scope banner");

  // 2. Preset apply & Discard draft
  await page.click('[data-preset-id="strict-api"]');
  await page.waitVisible("#dirty-badge");
  assert.equal(await page.evaluate("document.querySelector('#save-btn').disabled"), false);
  assert.equal(await page.evaluate("document.querySelector('#discard-btn').disabled"), false);
  await page.click("#discard-btn");
  await eventually(() => page.evaluate("document.querySelector('#dirty-badge').hidden === true"), "discard clears dirty");
  assert.equal(await page.evaluate("document.querySelector('#save-btn').disabled"), true);
  console.log("PASS 2: preset apply & discard draft bar");

  // 3. Limits Config: rate/unit/burst conversion, validation, max_keys, and Save
  await page.click("#tab-limits");
  await page.waitVisible("#view-limits #http-source-rate");

  // Fractional rate 0.5 req/sec => 2,000,000,000 ns without HTML5 rangeUnderflow
  await page.select("#http-source-unit", "sec");
  await page.fill("#http-source-rate", "0.5");
  assert.equal(
    await page.evaluate("document.querySelector('#http-source-rate').validity.valid"),
    true,
    "fractional rate 0.5 must pass HTML5 validity"
  );
  assert.equal(await page.evaluate("document.querySelector('#http-source-ns').textContent.trim()"), "2000000000 ns");

  // Convert HTTP source to 120 req/min => 500,000,000 ns, burst 15
  await page.select("#http-source-unit", "min");
  await page.fill("#http-source-rate", "120");
  await page.fill("#http-source-burst", "15");
  assert.equal(await page.evaluate("document.querySelector('#http-source-ns').textContent.trim()"), "500000000 ns");

  // Enable HTTP Rule-Global & set 50 req/sec => 20,000,000 ns, burst 80
  await page.click('label[for="http-global-enabled"]');
  await page.select("#http-global-unit", "sec");
  await page.fill("#http-global-rate", "50");
  await page.fill("#http-global-burst", "80");
  assert.equal(await page.evaluate("document.querySelector('#http-global-ns').textContent.trim()"), "20000000 ns");

  // Set L4 source via direct ns unit => 250,000,000 ns, burst 8
  await page.select("#l4-source-unit", "ns");
  await page.fill("#l4-source-rate", "250000000");
  await page.fill("#l4-source-burst", "8");
  assert.equal(await page.evaluate("document.querySelector('#l4-source-ns').textContent.trim()"), "250000000 ns");

  // Validation error blocks Save and clears cleanly
  await page.fill("#cfg-max-keys", "0");
  assert.equal(await page.evaluate("document.querySelector('#cfg-max-keys').getAttribute('aria-invalid')"), "true");
  assert.equal(await page.evaluate("document.querySelector('#save-btn').disabled"), true);

  await page.click('[data-max-keys="8192"]');
  assert.equal(await page.evaluate("document.querySelector('#cfg-max-keys').hasAttribute('aria-invalid')"), false);
  assert.equal(await page.evaluate("document.querySelector('#save-btn').disabled"), false);

  await page.click("#save-btn");
  await eventually(() => page.evaluate("document.querySelector('#dirty-badge').hidden === true"), "save persisted");
  assert.deepEqual(lastPostedConfig, {
    enabled: true,
    max_keys: 8192,
    http: {
      source: { emission_interval_ns: 500000000, burst: 15 },
      global: { enabled: true, emission_interval_ns: 20000000, burst: 80 },
    },
    l4: {
      source: { emission_interval_ns: 250000000, burst: 8 },
    },
  });
  console.log("PASS 3: rate/unit/burst conversion, live canonical ns preview, validation, POST /api/config");

  // 4. Guarded Reset modal keyboard navigation: Tab -> #reset-btn -> Enter -> Escape returns focus -> Confirm reset
  await page.evaluate("document.activeElement && document.activeElement.blur()");
  let reachedReset = false;
  for (let i = 0; i < 15; i += 1) {
    await page.pressKey("Tab");
    const active = await page.evaluate(`(() => {
      const n = document.activeElement;
      if (!n) return null;
      const cs = getComputedStyle(n);
      return {
        id: n.id,
        focusVisible: n.matches(":focus-visible"),
        outline: cs.outlineStyle !== "none" && parseFloat(cs.outlineWidth) > 0,
        shadow: cs.boxShadow && cs.boxShadow !== "none",
      };
    })()`);
    if (active && active.id === "reset-btn") {
      assert.equal(active.focusVisible, true, "#reset-btn must match :focus-visible");
      assert.ok(active.outline || active.shadow, "#reset-btn must have visible focus indicator");
      reachedReset = true;
      break;
    }
  }
  assert.ok(reachedReset, "Tab should reach #reset-btn within 15 hops");

  await page.pressKey("Enter");
  await eventually(() => page.evaluate("Boolean(document.querySelector('#reset-dialog')?.open)"), "reset dialog open");
  assert.equal(
    await page.evaluate("document.querySelector('#reset-dialog').contains(document.activeElement)"),
    true,
    "focus must move inside #reset-dialog"
  );
  assert.equal(
    await page.evaluate("document.querySelector('#reset-summary-list').textContent.includes('Burst')"),
    false,
    "zh-CN Reset dialog summary must not mix English 'Burst'"
  );

  await page.pressKey("Escape");
  await eventually(() => page.evaluate("!document.querySelector('#reset-dialog')?.open"), "reset dialog closed by Escape");
  assert.equal(
    await page.evaluate("document.activeElement?.id"),
    "reset-btn",
    "Escape must return focus to #reset-btn"
  );

  await page.pressKey("Enter");
  await eventually(() => page.evaluate("Boolean(document.querySelector('#reset-dialog')?.open)"), "reset dialog reopened");
  await page.click("#reset-confirm");
  await eventually(() => page.evaluate("!document.querySelector('#reset-dialog')?.open"), "reset confirmed");
  assert.equal(resetCount, 1);
  assert.equal(await page.evaluate("document.querySelector('#cfg-max-keys').value"), "4096");
  console.log("PASS 4: guarded Reset modal Tab/Enter/Escape keyboard cycle + POST /api/reset");

  // 5. Entries & Diagnostics lazy-load, filtering, empty states, save-bar hiding, and event detail drawer
  await page.click("#tab-diagnostics");
  await page.waitVisible("#entries-body tr");
  await page.waitVisible("#events-body tr");
  assert.equal(await page.evaluate("document.querySelector('#save-bar').hidden"), true, "save bar hidden on clean diagnostics tab");
  assert.equal(await page.evaluate("document.querySelectorAll('#entries-body tr').length"), 2);
  assert.equal(await page.evaluate("document.querySelectorAll('#events-body tr').length"), 1);

  await page.click('#events-body tr button');
  await eventually(() => page.evaluate("Boolean(document.querySelector('#event-dialog')?.open)"), "event detail drawer open");
  assert.ok(
    await page.evaluate("document.querySelector('#event-detail-body').textContent.includes('198.51.100.42')"),
    "event detail drawer should display source_address"
  );
  await page.pressKey("Escape");
  await eventually(() => page.evaluate("!document.querySelector('#event-dialog')?.open"), "event detail drawer closed");

  await page.fill("#entry-search", "no-such-entry");
  await page.waitVisible("#entries-empty");
  await page.fill("#event-search", "no-such-event");
  await page.waitVisible("#events-empty");

  // Non-path search keyword must NOT be forwarded as backend `path` filter on refresh
  const callsBeforeRefresh = apiCalls.length;
  await page.click("#refresh-btn");
  await eventually(() => apiCalls.length > callsBeforeRefresh, "diagnostics refresh call");
  assert.equal(apiCalls[apiCalls.length - 1].query.path, undefined, "non-slash query must not be sent as path");
  console.log("PASS 5: entries & diagnostics lazy-load, filters, .ui-empty states, save-bar hidden, event drawer");

  // 6. All 6 kit component categories check (canonical .ui-btn without undefined --primary)
  await page.click("#tab-overview");
  await page.waitVisible("#view-overview");
  const kitCheck = await page.evaluate(`(() => {
    const hasPrimary = Boolean(document.querySelector('.ui-btn:not(.ui-btn--secondary):not(.ui-btn--ghost):not(.ui-btn--danger):not(.ui-btn--danger-soft):not(.ui-btn--icon)'));
    const hasUndefinedPrimary = Boolean(document.querySelector('.ui-btn--primary'));
    const hasInput = Boolean(document.querySelector('.ui-input'));
    const hasTable = Boolean(document.querySelector('.ui-table th'));
    const hasBadge = Boolean(document.querySelector('.ui-badge'));
    const hasDialog = Boolean(document.querySelector('dialog.ui-dialog[data-ui-dialog]'));
    const hasEmpty = Boolean(document.querySelector('.ui-empty .ui-empty__title'));
    return { hasPrimary, hasUndefinedPrimary, hasInput, hasTable, hasBadge, hasDialog, hasEmpty };
  })()`);
  assert.deepEqual(kitCheck, {
    hasPrimary: true,
    hasUndefinedPrimary: false,
    hasInput: true,
    hasTable: true,
    hasBadge: true,
    hasDialog: true,
    hasEmpty: true,
  });
  console.log("PASS 6: all 6 kit component categories present (canonical .ui-btn)");

  // 7. Full en-US i18n check (ZERO CJK leaks across all tabs, dialogs, and degraded backend issues!)
  stateIssues = ["策略状态暂不可用", "入口列表暂不可用"];
  await page.evaluate(`(() => {
    localStorage.setItem("nre_locale", "en-US");
  })()`);
  await page.navigate(`${origin}/?agent_id=edge-hk`);
  await page.waitVisible('#rl-app[data-ready="true"]');

  const inspectEnDom = `(() => {
    const CJK = /[\\u4e00-\\u9fff]/;
    const ATTRS = ["placeholder", "title", "aria-label", "data-label-show", "data-label-hide"];
    const SKIP = new Set(["SCRIPT", "STYLE", "NOSCRIPT", "SVG"]);
    const hits = [];
    if (CJK.test(document.title)) hits.push("title:" + document.title);
    const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
    let node;
    while ((node = walker.nextNode())) {
      const text = (node.nodeValue || "").trim();
      if (!text || !CJK.test(text)) continue;
      let cur = node.parentElement;
      let skip = false;
      while (cur) {
        if (SKIP.has(cur.tagName) || cur.hidden || cur.getAttribute("aria-hidden") === "true") {
          skip = true;
          break;
        }
        const cs = getComputedStyle(cur);
        if (cs.display === "none" || cs.visibility === "hidden") {
          skip = true;
          break;
        }
        cur = cur.parentElement;
      }
      if (!skip) hits.push("text:" + text);
    }
    for (const nodeEl of document.querySelectorAll("*")) {
      if (SKIP.has(nodeEl.tagName)) continue;
      for (const attr of ATTRS) {
        const val = nodeEl.getAttribute(attr);
        if (val && CJK.test(val)) hits.push("attr:" + attr + "=" + val);
      }
    }
    return {
      lang: document.documentElement.getAttribute("lang"),
      locale: document.documentElement.getAttribute("data-locale"),
      hits,
    };
  })()`;

  for (const tabSel of ["#tab-overview", "#tab-limits", "#tab-diagnostics"]) {
    await page.click(tabSel);
    await delay(120);
    const res = await page.evaluate(inspectEnDom);
    assert.equal(res.lang, "en-US", `${tabSel} lang`);
    assert.equal(res.locale, "en-US", `${tabSel} data-locale`);
    assert.deepEqual(res.hits, [], `${tabSel} en-US leaked CJK: ${JSON.stringify(res.hits)}`);
  }

  // Also check Reset dialog in en-US
  await page.click("#reset-btn");
  await eventually(() => page.evaluate("Boolean(document.querySelector('#reset-dialog')?.open)"), "en-US reset dialog");
  const dialogRes = await page.evaluate(inspectEnDom);
  assert.deepEqual(dialogRes.hits, [], `reset-dialog en-US leaked CJK: ${JSON.stringify(dialogRes.hits)}`);
  await page.pressKey("Escape");
  await eventually(() => page.evaluate("!document.querySelector('#reset-dialog')?.open"), "en-US reset dialog close");

  // Live storage event switch back to zh-CN
  await page.evaluate(`(() => {
    localStorage.setItem("nre_locale", "zh-CN");
    window.dispatchEvent(new StorageEvent("storage", { key: "nre_locale", newValue: "zh-CN" }));
  })()`);
  await delay(80);
  assert.equal(await page.evaluate("document.documentElement.getAttribute('data-locale')"), "zh-CN");
  assert.equal(await page.evaluate("document.querySelector('h1').textContent.trim()"), "速率限制");
  stateIssues = [];
  console.log("PASS 7: en-US zero CJK leaks (including degraded backend issues & dialogs) + live locale switch");

  // 8. All 5 host themes verification
  const hostThemes = [
    ["fresh-green", "light"],
    ["sakura-day", "light"],
    ["sakura-night", "dark"],
    ["neko-dark", "dark"],
    ["business", "light"],
  ];
  for (const [theme, expectedFamily] of hostThemes) {
    await page.evaluate(`localStorage.setItem("theme", ${JSON.stringify(theme)})`);
    await page.navigate(`${origin}/?agent_id=edge-hk`);
    await page.waitVisible('#rl-app[data-ready="true"]');
    const themeState = await page.evaluate(`({
      mode: document.documentElement.getAttribute("data-theme-mode"),
      theme: document.documentElement.getAttribute("data-theme"),
      family: document.documentElement.getAttribute("data-theme-family"),
    })`);
    assert.deepEqual(themeState, { mode: "host", theme, family: expectedFamily });
  }
  console.log("PASS 8: all 5 host themes resolved cleanly");

  // 9. Responsive widths (1440, 768, 390): zero horizontal overflow + 390px switch labels stay single-line
  for (const width of [1440, 768, 390]) {
    await page.send("Emulation.setDeviceMetricsOverride", {
      width,
      height: 900,
      deviceScaleFactor: 1,
      mobile: width <= 480,
    });
    await delay(60);
    for (const tabSel of ["#tab-overview", "#tab-limits", "#tab-diagnostics"]) {
      await page.click(tabSel);
      await delay(80);
      const overflow = await page.evaluate(
        "({ scrollWidth: document.documentElement.scrollWidth, innerWidth: window.innerWidth })"
      );
      assert.ok(
        overflow.scrollWidth <= overflow.innerWidth,
        `width=${width} ${tabSel} horizontal overflow: scrollWidth=${overflow.scrollWidth} > innerWidth=${overflow.innerWidth}`
      );
      if (width === 390 && tabSel === "#tab-limits") {
        const switchBoxes = await page.evaluate(`(() => {
          return Array.from(document.querySelectorAll('#view-limits .ui-switch__label')).map((node) => {
            const r = node.getBoundingClientRect();
            return { text: node.textContent.trim(), width: r.width, height: r.height };
          });
        })()`);
        assert.ok(switchBoxes.length >= 2, "expected switch labels on limits tab");
        for (const box of switchBoxes) {
          assert.ok(
            box.height <= 30 && box.width > box.height,
            `390px switch label crushed vertically: ${JSON.stringify(box)}`
          );
        }
      }
    }
  }
  await page.send("Emulation.setDeviceMetricsOverride", {
    width: 1440,
    height: 900,
    deviceScaleFactor: 1,
    mobile: false,
  });
  console.log("PASS 9: responsive layouts at 1440px, 768px, 390px (zero overflow + single-line switch labels)");

  // 10. Diagnostics P1 regressions: preserve policyIssues, surface 503 toast+unavailable, 403 -> denied, agent-discovery race
  stateIssues = ["策略状态暂不可用"];
  diagIssues = [];
  await page.navigate(`${origin}/?agent_id=edge-hk`);
  await page.waitVisible('#rl-app[data-ready="true"]');
  await page.waitVisible("#issues-banner");
  await page.click("#tab-diagnostics");
  await page.waitVisible("#entries-body tr");
  assert.equal(
    await page.evaluate("!document.querySelector('#issues-banner').hidden && document.querySelector('#issues-list').textContent.includes('策略状态暂不可用')"),
    true,
    "diagnostics refresh with include_policy=false must preserve prior policy issues"
  );

  // Diagnostics 503 error -> actionable danger toast + unavailable empty state (not swallowed)
  diagStatus = 503;
  await page.click("#refresh-btn");
  await page.waitVisible(".ui-toast--danger");
  await page.waitVisible("#entries-empty");
  await page.waitVisible("#events-empty");
  assert.ok(
    await page.evaluate("document.querySelector('#entries-empty-title').textContent.includes('暂不可用')"),
    "503 diagnostics failure should mark entries unavailable"
  );

  // Diagnostics 403 -> transitions to denied state
  diagStatus = 403;
  await page.click("#refresh-btn");
  await page.waitVisible("#app-denied");
  diagStatus = 0;
  stateIssues = [];

  // Agent-discovery race: no ?agent_id= in URL, delayed /panel-api/agents while on diagnostics tab
  agentsDelayMs = 250;
  await page.navigate(`${origin}/`);
  await page.waitVisible('#rl-app[data-ready="true"]');
  await page.click("#tab-diagnostics");
  await eventually(
    () => page.evaluate("document.querySelector('#diag-node-select').value === 'edge-hk' && document.querySelectorAll('#events-body tr').length === 1"),
    "delayed agent discovery triggers diagnostics load"
  );
  agentsDelayMs = 0;
  console.log("PASS 10: diagnostics P1 regressions (policyIssues preserved, 503 toast/unavailable, 403 denied, agent-discovery race)");

  // 11. Read-only mode (can_write=false) locks all config controls and prevents dirty/beforeunload
  canWrite = false;
  await page.navigate(`${origin}/?agent_id=edge-hk`);
  await page.waitVisible('#rl-app[data-ready="true"]');
  await page.waitVisible("#readonly-badge");
  await page.click("#tab-limits");
  await page.waitVisible("#view-limits");
  const readonlyCheck = await page.evaluate(`(() => {
    const ids = [
      "cfg-enabled-overview", "cfg-enabled", "cfg-max-keys", "cfg-max-keys-range",
      "http-source-rate", "http-source-unit", "http-source-burst",
      "http-global-enabled", "http-global-rate", "http-global-unit", "http-global-burst",
      "l4-source-rate", "l4-source-unit", "l4-source-burst", "reset-btn", "save-btn", "discard-btn"
    ];
    const notDisabled = ids.filter((id) => !document.getElementById(id)?.disabled);
    const chipsEnabled = Array.from(document.querySelectorAll("[data-max-keys]")).filter((b) => !b.disabled).length;
    const presetsEnabled = Array.from(document.querySelectorAll("[data-preset-id]")).filter((b) => !b.disabled).length;
    const unloadEvent = new Event("beforeunload", { cancelable: true });
    window.dispatchEvent(unloadEvent);
    return { notDisabled, chipsEnabled, presetsEnabled, beforeunloadPrevented: unloadEvent.defaultPrevented };
  })()`);
  assert.deepEqual(readonlyCheck, {
    notDisabled: [],
    chipsEnabled: 0,
    presetsEnabled: 0,
    beforeunloadPrevented: false,
  });
  canWrite = true;
  console.log("PASS 11: read-only mode disables all config inputs/selects/switches/sliders/chips/presets");

  // 12. Initial Error (503) & Denied (403) states
  stateStatus = 503;
  await page.navigate(`${origin}/?agent_id=edge-hk`);
  await page.waitVisible("#app-unavailable");
  stateStatus = 0;
  await page.click("#retry-load");
  await page.waitVisible("#workspace");

  stateStatus = 403;
  await page.navigate(`${origin}/?agent_id=edge-hk`);
  await page.waitVisible("#app-denied");
  stateStatus = 0;
  console.log("PASS 12: initial 503 unavailable + retry recovery & 403 denied guard");

  assert.deepEqual(page.errors, [], `unexpected runtime JS errors: ${JSON.stringify(page.errors)}`);
  console.log("ALL RATE-LIMIT UI CHECKS PASSED");
} finally {
  try {
    browser?.kill("SIGTERM");
  } catch {
    /* ignore */
  }
  if (profile) {
    await rm(profile, { recursive: true, force: true }).catch(() => {});
  }
  server.closeAllConnections?.();
  await new Promise((r) => server.close(r));
}
