import { ipPreview } from "./ip-preview.mjs";
import assert from "node:assert/strict";
import { createServer } from "node:http";
import { spawn } from "node:child_process";
import { access, readFile, mkdtemp, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { dirname, resolve, join } from "node:path";
import { fileURLToPath } from "node:url";
import { setTimeout as delay } from "node:timers/promises";

async function eventually(check, description, timeout = 10000) {
  const until = Date.now() + timeout;
  do {
    if (await check()) return;
    await delay(40);
  } while (Date.now() < until);
  throw new Error(`Timed out: ${description}`);
}

async function findBrowser() {
  const candidates = [
    process.env.NRE_UI_BROWSER,
    "C:/Program Files/Google/Chrome/Application/chrome.exe",
    "C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe",
    "/usr/bin/chromium",
    "/usr/bin/chromium-browser",
    "/usr/bin/google-chrome",
    "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
  ].filter(Boolean);
  for (const candidate of candidates) {
    try {
      await access(candidate);
      return candidate;
    } catch {
      /* Try next candidate. */
    }
  }
  throw new Error("No browser found. Set NRE_UI_BROWSER to a Chromium/Chrome/Edge executable.");
}

class Page {
  constructor(socket) {
    this.socket = socket;
    this.id = 0;
    this.pending = new Map();
    this.errors = [];
    socket.addEventListener("message", ({ data }) => {
      const message = JSON.parse(data);
      const pending = this.pending.get(message.id);
      if (pending) {
        this.pending.delete(message.id);
        clearTimeout(pending.timer);
        if (message.error) pending.reject(new Error(JSON.stringify(message.error)));
        else pending.resolve(message.result);
      }
      if (message.method === "Runtime.exceptionThrown") {
        this.errors.push(message.params.exceptionDetails.text);
      }
    });
  }
  send(method, params = {}) {
    const id = ++this.id;
    return new Promise((resolve, reject) => {
      const timer = setTimeout(() => {
        this.pending.delete(id);
        reject(new Error(`CDP timeout: ${method}`));
      }, 15000);
      this.pending.set(id, { resolve, reject, timer });
      this.socket.send(JSON.stringify({ id, method, params }));
    });
  }
  async evaluate(expression) {
    const result = await this.send("Runtime.evaluate", {
      expression,
      awaitPromise: true,
      returnByValue: true,
    });
    if (result.exceptionDetails) throw new Error(JSON.stringify(result.exceptionDetails));
    return result.result.value;
  }
  async click(selector) {
    const point = await this.evaluate(`(() => {
      const node = document.querySelector(${JSON.stringify(selector)});
      if (!node || node.disabled || !node.getClientRects().length) throw new Error('Unreachable control: ' + ${JSON.stringify(selector)});
      node.scrollIntoView({block:'center'});
      const r = node.getBoundingClientRect();
      return {x:r.x+r.width/2, y:r.y+r.height/2};
    })()`);
    await this.send("Input.dispatchMouseEvent", { type: "mousePressed", button: "left", clickCount: 1, ...point });
    await this.send("Input.dispatchMouseEvent", { type: "mouseReleased", button: "left", clickCount: 1, ...point });
  }
  async key(key) {
    const keyCode = { Escape: 27, Enter: 13, Tab: 9, ArrowDown: 40, ArrowUp: 38 }[key] || 0;
    await this.send("Input.dispatchKeyEvent", { type: "keyDown", key, code: key, windowsVirtualKeyCode: keyCode });
    await this.send("Input.dispatchKeyEvent", { type: "keyUp", key, code: key, windowsVirtualKeyCode: keyCode });
  }
  visible(selector) {
    return this.evaluate(`!!document.querySelector(${JSON.stringify(selector)})?.getClientRects().length`);
  }
  waitVisible(selector) {
    return eventually(() => this.visible(selector), `visible ${selector}`);
  }
}

const repo = resolve(dirname(fileURLToPath(import.meta.url)), "../../../..");
const assets = join(repo, "plugins/waf/assets/ui");

const agents = [
  { id: "local", name: "本机节点", online: true, is_local: true, last_seen_at: Date.now() },
  { id: "remote", name: "香港边缘节点", online: false },
  { id: "uninstalled", name: "未安装节点", online: true },
];

const managed = (await readFile(join(repo, "plugins/waf/rules/managed.rules"), "utf8"))
  .split(/\r?\n/)
  .filter((line) => line.trim() && !line.trim().startsWith("#"))
  .map((line) => {
    const [id, category, scoreStr, minProfile, targetsStr, view, matchKind, pattern, nameZH, nameEN, descZH, descEN] =
      line.split("\t");
    const targets = String(targetsStr || "path")
      .split(",")
      .map((t) => t.trim())
      .filter(Boolean);
    const score = Number(scoreStr) || 5;
    return {
      id,
      group: category,
      category,
      score,
      min_profile: minProfile || "balanced",
      targets,
      target: targets[0] || "path",
      view: view || "norm",
      match_kind: matchKind || "lit",
      pattern: pattern || "",
      name_zh: nameZH || id,
      name_en: nameEN || id,
      desc_zh: descZH || "",
      desc_en: descEN || "",
    };
  });

const presets = [
  {
    id: "emby_media",
    name_zh: "Emby 媒体与大文件友好",
    name_en: "Emby Media Friendly",
    desc_zh: "宽松档位（阈值 8），4 KiB 请求体前缀静默检查。",
    desc_en: "Relaxed profile (threshold 8) with 4 KiB silent body inspection.",
    settings: {
      default_mode: "deny",
      profile: "relaxed",
      anomaly_threshold: 8,
      body_inspect_max_bytes: 4096,
      body_truncated_action: "allow_silent",
    },
  },
  {
    id: "strict_admin",
    name_zh: "严格管理后台防护",
    name_en: "Strict Admin Protection",
    desc_zh: "严格档位（阈值 3），64 KiB 请求体检查。",
    desc_en: "Strict profile (threshold 3) with 64 KiB body inspection.",
    settings: {
      default_mode: "deny",
      profile: "strict",
      anomaly_threshold: 3,
      body_inspect_max_bytes: 65536,
      body_truncated_action: "deny",
    },
  },
];

let switchDelay = 0;
let settings = {
  web_enabled: true,
  ip_enabled: true,
  default_mode: "observe",
  profile: "balanced",
  anomaly_threshold: 0,
  effective_anomaly_threshold: 5,
  body_inspect_max_bytes: 8192,
  body_truncated_action: "observe_skip",
  block_response: null,
  rule_group_overrides: {},
  rule_overrides: {},
  adaptive_ban: {
    enabled: true,
    window_sec: 120,
    score_threshold: 0,
    violation_threshold: 0,
    slowdown_factor: 0,
    ban_durations_sec: [60, 300],
  },
};

let entries = Array.from({ length: 14 }, (_, i) => ({
  rule_ref: String(i + 1),
  frontend_url: `https://site${i}.example.com`,
  backend: `http://192.0.2.10:${8000 + i}`,
  enabled: true,
  attached: i !== 0,
  mode: i % 2 === 0 ? "deny" : "observe",
  overlay: i === 1 ? { mode: "observe", profile: "balanced", body_inspect_max_bytes: 16384 } : null,
}));

let events = [
  {
    event_id: "evt-20261217-000",
    request_id: "req-abc123",
    created_at: new Date().toISOString(),
    site: "media.example.com",
    path: "/api/content/0",
    method: "POST",
    source_address: "203.0.113.10",
    target: "body",
    category: "sqli",
    score: 8,
    rule_id: "managed-sqli-union",
    matched_sample: "id=1 UNION SELECT 1,2 [REDACTED]",
    reason: "rule_matched",
    disposition: "deny",
  },
  {
    event_id: "evt-20261217-legacy",
    created_at: new Date(Date.now() - 60000).toISOString(),
    site: "emby.example.com",
    path: "/emby/Items/101/Images",
    method: "GET",
    source_address: "198.51.100.77",
    target: "",
    category: "",
    score: 0,
    rule_id: "",
    reason: "",
    disposition: "observe",
  },
];

let custom = [];
let exclusions = [];
let rateRules = [
  {
    id: "multi-method-rl",
    path_prefix: "/api/write",
    methods: ["POST", "PUT"],
    qps: 3,
    burst: 6,
    action: "deny",
    enabled: true,
  },
];
let activeBans = [
  {
    key: "waf:ban:global:203.0.113.99",
    source: "203.0.113.99",
    rule_id: "login-qps",
    reason: "rate_limit_exceeded",
    tier: 2,
    ttl_ms: 185000,
  },
];
let bansOffline = false;
let lastOverlayRequest = null;
const calls = [];

const modeOf = (e) =>
  e.disposition === "deny" ? "deny" : e.reason && e.reason !== "rule_matched" ? "skip" : "observe";

const paginate = (items, page = 1, size = 15) => {
  const total = items.length;
  const current = Math.min(Number(page) || 1, Math.max(1, Math.ceil(total / size) || 1));
  return { items: items.slice((current - 1) * size, current * size), page: current, page_size: size, total };
};

const readBody = async (req) => {
  let raw = "";
  for await (const chunk of req) raw += chunk;
  return JSON.parse(raw || "{}");
};

const server = createServer(async (req, res) => {
  try {
    const url = new URL(req.url, "http://fixture.invalid");
    calls.push({ path: url.pathname, query: Object.fromEntries(url.searchParams), method: req.method });
    const json = (body, status = 200) => {
      res.writeHead(status, { "Content-Type": "application/json; charset=utf-8" });
      res.end(JSON.stringify(body));
    };

    if (ipPreview(url, (code, payload) => json(payload, code))) return;
    if (url.pathname === "/panel-api/agents") return json({ agents });
    if (url.pathname === "/panel-api/plugins/waf") {
      return json({ instances: [{ targets: ["local", "remote"] }] });
    }

    if (url.pathname === "/api/overview") {
      return json({
        ready: true,
        ...settings,
        coverage: { total: entries.length, deny: 6, observe: 7, unprotected: 1, disabled: 0 },
        counts: {
          managed_total: managed.length,
          managed_enabled: managed.length,
          managed_overridden: Object.keys(settings.rule_overrides).length,
          custom_total: custom.length,
          custom_enabled: custom.filter((r) => r.enabled !== false).length,
          exclusions_total: exclusions.length,
          rate_rules_total: rateRules.length,
          rate_rules_enabled: rateRules.length,
        },
        events_available: true,
        event_summary: { deny: 16, observe: 12, skip: 3 },
        event_aggregations: {
          top_categories: [{ key: "sqli", count: 16 }],
          top_rules: [{ key: "managed-sqli-union", count: 16 }],
          top_paths: [{ key: "/api/content/0", count: 9 }],
          top_sources: [{ key: "203.0.113.10", count: 14 }],
        },
        recent_events: events,
        presets,
        bans_available: true,
        active_bans_count: activeBans.length,
      });
    }

    if (url.pathname === "/api/settings") {
      if (req.method === "GET") return json({ ready: true, ...settings });
      const body = await readBody(req);
      if (switchDelay) await new Promise((resolve) => setTimeout(resolve, switchDelay));
      settings = {
        ...settings,
        ...body,
        effective_anomaly_threshold:
          body.anomaly_threshold > 0
            ? body.anomaly_threshold
            : body.profile === "strict"
              ? 3
              : body.profile === "relaxed"
                ? 8
                : 5,
      };
      return json({ ready: true, ...settings });
    }

    if (url.pathname === "/api/presets") return json({ ready: true, presets });
    if (url.pathname === "/api/presets/apply" && req.method === "POST") {
      const body = await readBody(req);
      const p = presets.find((x) => x.id === body.preset_id);
      if (!p) return json({ error: "场景预设不存在。" }, 400);
      if (body.dry_run) return json({ ready: true, dry_run: true, preset: p, preview: { ...p.settings, exclusions_added: 2 } });
      settings = { ...settings, ...p.settings, effective_anomaly_threshold: p.settings.anomaly_threshold };
      return json({ ready: true, preset: p, ...settings });
    }

    if (url.pathname === "/api/entries" && req.method === "GET") {
      const q = (url.searchParams.get("q") || "").toLowerCase();
      const wanted = url.searchParams.get("mode") || "";
      const filtered = entries.filter((e) => {
        const m = !e.enabled ? "disabled" : !e.attached ? "skip" : e.mode;
        return (!wanted || m === wanted) && (!q || JSON.stringify(e).toLowerCase().includes(q));
      });
      const page = paginate(filtered, url.searchParams.get("page") || 1, Number(url.searchParams.get("page_size")) || 12);
      return json({ ready: true, entries: page.items, entries_page: page, coverage: { total: entries.length, deny: 6, observe: 7, unprotected: 1, disabled: 0 } });
    }

    if (url.pathname === "/api/entries/mode-all" && req.method === "POST") {
      const body = await readBody(req);
      entries = entries.map((e) => (e.attached ? { ...e, mode: body.mode } : e));
      return json({ ready: true });
    }

    if (url.pathname.startsWith("/api/entries/") && url.pathname.endsWith("/overlay") && req.method === "PUT") {
      const id = decodeURIComponent(url.pathname.slice("/api/entries/".length, -"/overlay".length));
      const body = await readBody(req);
      lastOverlayRequest = body;
      entries = entries.map((e) =>
        e.rule_ref === id ? { ...e, overlay: body.reset ? null : body.overlay, mode: body.overlay?.mode || e.mode } : e,
      );
      return json({ ready: true, rule_ref: id, overlay: body.overlay });
    }

    if (url.pathname === "/api/managed-rules" && req.method === "GET") {
      const q = (url.searchParams.get("q") || "").toLowerCase();
      const cat = url.searchParams.get("category") || "";
      const enabledF = url.searchParams.get("enabled") || "";
      const overF = url.searchParams.get("overridden") === "true";
      const mapped = managed.map((r) => {
        const ov = settings.rule_overrides[r.id]?.mode || "inherit";
        return { ...r, override_mode: ov, effective_enabled: ov !== "off" };
      });
      const cats = ["sqli", "xss", "rce", "lfi", "ssrf", "xxe", "ssti", "sensitive_file", "scanner_ua", "protocol_anomaly"].map((id) => {
        const list = mapped.filter((r) => r.category === id);
        return {
          id,
          total: list.length,
          enabled: list.filter((r) => r.effective_enabled).length,
          overridden: list.filter((r) => r.override_mode !== "inherit").length,
          group_override: settings.rule_group_overrides[id]?.mode || "",
        };
      });
      const filtered = mapped.filter(
        (r) =>
          (!cat || r.category === cat) &&
          (!enabledF || String(r.effective_enabled) === enabledF) &&
          (!overF || r.override_mode !== "inherit") &&
          (!q || JSON.stringify(r).toLowerCase().includes(q)),
      );
      const p = paginate(filtered, url.searchParams.get("page") || 1, Number(url.searchParams.get("page_size")) || 20);
      return json({ ready: true, ...p, group_overrides: settings.rule_group_overrides, categories: cats });
    }

    if (url.pathname.startsWith("/api/managed-rules/groups/") && req.method === "PUT") {
      const grp = decodeURIComponent(url.pathname.slice("/api/managed-rules/groups/".length));
      const body = await readBody(req);
      if (body.mode === "inherit") delete settings.rule_group_overrides[grp];
      else settings.rule_group_overrides[grp] = { mode: body.mode };
      return json({ ready: true });
    }

    if (url.pathname.startsWith("/api/managed-rules/") && req.method === "PUT") {
      const id = decodeURIComponent(url.pathname.slice("/api/managed-rules/".length));
      const body = await readBody(req);
      if (body.mode === "inherit") delete settings.rule_overrides[id];
      else settings.rule_overrides[id] = { mode: body.mode };
      return json({ ready: true });
    }

    if (url.pathname === "/api/rules") {
      if (req.method === "GET") {
        const p = paginate(custom, url.searchParams.get("page") || 1, 15);
        return json({ ready: true, ...p, quota: { used: custom.length, limit: 1024 } });
      }
      if (req.method === "POST") {
        const body = await readBody(req);
        custom.push(body);
        return json({ ready: true, item: body }, 201);
      }
    }

    if (url.pathname === "/api/rules/import" && req.method === "POST") {
      const body = await readBody(req);
      const list = body.rules || [];
      if (body.dry_run) return json({ ready: true, dry_run: true, added: list.length, updated: 0, skipped: 0, total_after: custom.length + list.length });
      custom.push(...list);
      return json({ ready: true, added: list.length, updated: 0, skipped: 0, total_after: custom.length });
    }

    if (url.pathname.startsWith("/api/rules/")) {
      const id = decodeURIComponent(url.pathname.slice("/api/rules/".length));
      if (req.method === "PUT") {
        const body = await readBody(req);
        custom = custom.map((r) => (r.id === id ? body : r));
        return json({ ready: true, item: body });
      }
      if (req.method === "DELETE") {
        custom = custom.filter((r) => r.id !== id);
        return json({ ready: true });
      }
    }

    if (url.pathname === "/api/exclusions") {
      if (req.method === "GET") {
        const entryId = url.searchParams.get("entry_id") || "";
        const filtered = exclusions.filter((e) => !entryId || e.entry_id === entryId);
        const p = paginate(filtered, url.searchParams.get("page") || 1, 15);
        return json({ ready: true, ...p, quota: { used: exclusions.length, limit: 1024 } });
      }
      if (req.method === "POST") {
        const body = await readBody(req);
        exclusions.push({ ...body, id: body.id || `excl-${exclusions.length + 1}` });
        return json({ ready: true }, 201);
      }
    }

    if (url.pathname.startsWith("/api/exclusions/")) {
      const id = decodeURIComponent(url.pathname.slice("/api/exclusions/".length));
      if (req.method === "PUT") {
        const body = await readBody(req);
        exclusions = exclusions.map((e) => (e.id === id ? body : e));
        return json({ ready: true });
      }
      if (req.method === "DELETE") {
        exclusions = exclusions.filter((e) => e.id !== id);
        return json({ ready: true });
      }
    }

    if (url.pathname === "/api/rate-rules") {
      if (req.method === "GET") return json({ ready: true, items: rateRules, total: rateRules.length, adaptive_ban: settings.adaptive_ban });
      if (req.method === "POST") {
        const body = await readBody(req);
        rateRules.push(body);
        return json({ ready: true, item: body }, 201);
      }
    }

    if (url.pathname.startsWith("/api/rate-rules/")) {
      const id = decodeURIComponent(url.pathname.slice("/api/rate-rules/".length));
      if (req.method === "PUT") {
        const body = await readBody(req);
        rateRules = rateRules.map((r) => (r.id === id ? body : r));
        return json({ ready: true });
      }
      if (req.method === "DELETE") {
        rateRules = rateRules.filter((r) => r.id !== id);
        return json({ ready: true });
      }
    }

    if (url.pathname === "/api/adaptive-ban") {
      if (req.method === "GET") return json({ ready: true, adaptive_ban: settings.adaptive_ban });
      const body = await readBody(req);
      settings.adaptive_ban = body;
      return json({ ready: true, adaptive_ban: body });
    }

    if (url.pathname === "/api/bans") {
      if (bansOffline) return json({ ready: true, available: false, bans: [], error: "节点当前离线或不支持实时封禁状态查询。" });
      return json({ ready: true, available: true, bans: activeBans });
    }

    if (url.pathname === "/api/bans/unban" && req.method === "POST") {
      const body = await readBody(req);
      activeBans = activeBans.filter((b) => b.key !== body.key);
      return json({ ready: true });
    }

    if (url.pathname === "/api/events" && req.method === "GET") {
      const modeF = url.searchParams.get("mode") || "";
      const pathF = (url.searchParams.get("path") || "").toLowerCase();
      const filtered = events.filter(
        (e) => (!modeF || modeOf(e) === modeF) && (!pathF || (e.path || "").toLowerCase().includes(pathF)),
      );
      return json({ ready: true, events_available: true, events: filtered, next_cursor: "", total: filtered.length });
    }

    if (url.pathname === "/api/simulate" && req.method === "POST") {
      const body = await readBody(req);
      const isSQLi = /union|select/i.test(`${body.path} ${body.query} ${body.body}`);
      return json({
        ready: true,
        action: isSQLi ? "deny" : "allow",
        disposition: isSQLi ? "deny" : "allow",
        effective_mode: settings.default_mode,
        effective_profile: settings.profile,
        status_code: isSQLi ? 403 : 200,
        score: isSQLi ? 8 : 0,
        anomaly_threshold: settings.effective_anomaly_threshold,
        reason: isSQLi ? "rule_matched" : "clean",
        matched_sample: isSQLi ? "UNION SELECT username,[REDACTED]" : "",
        matched_rules: isSQLi
          ? [{ rule_id: "managed-sqli-union", source: "managed", category: "sqli", target: "query", score: 8, action: "deny" }]
          : [],
        excluded_by: [],
        normalized: {
          path_decoded: body.path || "/",
          path_canonical: body.path || "/",
          query: (body.query || "").toLowerCase(),
          headers: (body.headers || "").toLowerCase(),
          body: (body.body || "").toLowerCase(),
        },
      });
    }

    const name = url.pathname === "/" ? "index.html" : url.pathname.slice(1);
    if (!["index.html", "app.js", "style.css", "ip.js", "ip.css", "ui-kit.css", "ui-kit.js"].includes(name)) {
      res.statusCode = 404;
      return res.end();
    }
    res.setHeader(
      "Content-Type",
      {
        "index.html": "text/html; charset=utf-8",
        "app.js": "text/javascript; charset=utf-8",
        "ip.js": "text/javascript; charset=utf-8",
        "ip.css": "text/css; charset=utf-8",
        "style.css": "text/css; charset=utf-8",
        "ui-kit.css": "text/css; charset=utf-8",
        "ui-kit.js": "text/javascript; charset=utf-8",
      }[name],
    );
    res.end(await readFile(join(assets, name)));
  } catch (error) {
    res.statusCode = 500;
    res.end(error.message);
  }
});

let browser, page, profile;
try {
  await new Promise((r) => server.listen(0, "127.0.0.1", r));
  const origin = "http://127.0.0.1:" + server.address().port;
  profile = await mkdtemp(join(tmpdir(), "waf-ui-browser-"));
  browser = spawn(
    await findBrowser(),
    [
      "--headless=new",
      "--lang=zh-CN",
      ...(process.getuid?.() === 0 ? ["--no-sandbox"] : []),
      "--no-first-run",
      "--no-default-browser-check",
      "--remote-debugging-port=0",
      "--user-data-dir=" + profile,
      "about:blank",
    ],
    { stdio: "ignore", windowsHide: true, env: { ...process.env, LANG: "zh_CN.UTF-8", LC_ALL: "zh_CN.UTF-8" } },
  );
  let port;
  await eventually(async () => {
    try {
      port = (await readFile(join(profile, "DevToolsActivePort"), "utf8")).split("\n")[0];
      return !!port;
    } catch {
      return false;
    }
  }, "browser");
  const targets = await (await fetch(`http://127.0.0.1:${port}/json/list`)).json();
  const socket = new WebSocket(targets.find((t) => t.type === "page").webSocketDebuggerUrl);
  await new Promise((resolve, reject) => {
    socket.addEventListener("open", resolve, { once: true });
    socket.addEventListener("error", reject, { once: true });
  });
  page = new Page(socket);
  await page.send("Runtime.enable");
  await page.send("Page.enable");
  const currentUA = await page.evaluate("navigator.userAgent");
  await page.send("Emulation.setUserAgentOverride", { userAgent: currentUA, acceptLanguage: "zh-CN,zh;q=0.9" });
  await page.send("Emulation.setDeviceMetricsOverride", { width: 1440, height: 1100, deviceScaleFactor: 1, mobile: false });
  await page.send("Emulation.setEmulatedMedia", {
    features: [{ name: "prefers-reduced-motion", value: "reduce" }],
  });

  const fill = (selector, value) =>
    page.evaluate(
      `(()=>{const n=document.querySelector(${JSON.stringify(selector)});n.value=${JSON.stringify(value)};n.dispatchEvent(new Event("input",{bubbles:true}));n.dispatchEvent(new Event("change",{bubbles:true}));})()`,
    );

  // 1. Uninstalled node rejected -> pick local node -> Overview Cockpit ready
  await page.send("Page.navigate", { url: `${origin}/?agent_id=uninstalled` });
  await page.waitVisible("#app-node-empty");
  await page.click(".agent-search-select__trigger");
  await fill(".agent-search-select__search-input", "本机");
  await page.key("ArrowDown");
  await page.key("Enter");
  await page.waitVisible('#view-overview[data-activity="ready"] #stat-deny');
  assert.equal(await page.evaluate("document.querySelector('#stat-deny').textContent"), "16");
  assert.equal(
    await page.evaluate("document.querySelectorAll('[role=tablist][data-ui-tabs]').length === 3 && document.querySelectorAll('dialog[data-ui-dialog]').length === 11 && new Set([...document.querySelectorAll('[id]')].map(el => el.id)).size === document.querySelectorAll('[id]').length"),
    true,
  );

  // Neither switch may update optimistically or submit a second write while
  // the first one is in flight. Cancel and re-enable must keep saved modes.
  const switches = () => page.evaluate(`["web","ip"].map(k => document.querySelector("#"+k+"-switch").getAttribute("aria-checked"))`);
  assert.deepEqual(await switches(), ["true", "true"]);
  await page.click("#web-switch");
  await page.waitVisible("#confirm-dialog[open]");
  await page.key("Escape");
  await eventually(() => page.evaluate("!document.querySelector('#confirm-dialog').open"), "cancel switch");
  assert.deepEqual(await switches(), ["true", "true"]);
  const priorWrites = calls.filter(c => c.path === "/api/settings" && c.method === "PUT").length;
  switchDelay = 1600;
  await page.click("#web-switch");
  await page.click("#confirm-accept");
  await eventually(() => page.evaluate("document.querySelector('#web-switch').disabled"), "switch pending");
  assert.deepEqual(await switches(), ["true", "true"]);
  await page.evaluate("document.querySelector('#ip-switch').click();document.querySelector('#web-switch').click()");
  await eventually(() => page.evaluate("!document.querySelector('#web-switch').disabled"), "delayed switch");
  assert.deepEqual(await switches(), ["false", "true"]);
  assert.equal(calls.filter(c => c.path === "/api/settings" && c.method === "PUT").length, priorWrites+1);
  switchDelay = 0;
  for (const [kind, expected] of [["ip", ["false","false"]],["web", ["true","false"]],["ip", ["true","true"]]]) {
    await page.click("#"+kind+"-switch");
    await page.click("#confirm-accept");
    await eventually(async () => (await switches()).join() === expected.join(), "switch "+kind);
  }
  assert.equal(settings.default_mode, "observe");
  console.log("PASS independent switches, cancellation, and duplicate suppression on delayed saves");

  // 2. Settings & Scenario Presets Drawer
  await page.click("#open-settings-btn");
  await page.waitVisible("#settings-drawer[open]");
  await fill("#cfg-profile", "strict");
  await page.click("#save-global-settings");
  await eventually(() => page.evaluate("!document.querySelector('#settings-drawer').open && document.querySelector('#app-status').textContent.includes('全局策略已保存')"), "settings saved");

  await page.click("#open-settings-btn");
  await page.waitVisible("#settings-drawer[open]");
  await page.click('[data-preset-id="emby_media"]');
  await page.waitVisible("#confirm-dialog[open]");
  await page.click("#confirm-accept");
  await eventually(() => page.evaluate("!document.querySelector('#confirm-dialog').open && document.querySelector('#app-status').textContent.includes('已应用预设')"), "preset applied");
  console.log("PASS overview cockpit, settings drawer, and scenario presets");

  // 3. Scope & Streamlined Entry Overlay Drawer + Deep Link to Exclusions
  await page.click("#tab-scope");
  await page.waitVisible("#entry-list tr");
  await page.click("#entry-list tr:nth-child(2) [data-overlay-edit]");
  await page.waitVisible("#overlay-dialog[open]");
  await fill("#ov-mode", "deny");
  await fill("#ov-profile", "strict");
  await fill("#ov-threshold", "3");
  await fill("#ov-body-bytes", "32768");
  await fill("#ov-body-trunc", "deny");
  await page.click("#ov-save-btn");
  await eventually(() => page.evaluate("!document.querySelector('#overlay-dialog').open"), "overlay saved");
  assert.equal(lastOverlayRequest.overlay.mode, "deny");
  assert.equal(lastOverlayRequest.overlay.profile, "strict");
  assert.equal(lastOverlayRequest.overlay.body_inspect_max_bytes, 32768);
  assert.equal(lastOverlayRequest.overlay.body_truncated_action, "deny");
  assert.equal("exclusions" in lastOverlayRequest.overlay, false);
  console.log("PASS scope and streamlined entry overlay drawer");

  // 4. Rules: 10-Category Matrix, Overridden Only, Visual IF-THEN Custom Rule Builder, Bulk Import
  await page.click("#tab-rules");
  await page.click(".waf-category-tools summary");
  await page.waitVisible("#managed-category-grid .waf-cat-card");
  assert.equal(await page.evaluate("document.querySelectorAll('#managed-category-grid .waf-cat-card').length"), 10);
  await page.evaluate(`(() => {
    const sel = document.querySelector('#managed-list .waf-managed-row select');
    sel.value = 'off';
    sel.dispatchEvent(new Event('change', { bubbles: true }));
  })()`);
  await eventually(() => Object.values(settings.rule_overrides).some((v) => v.mode === "off"), "managed rule override");
  await page.click("#managed-overridden-only");
  await eventually(() => page.evaluate("document.querySelectorAll('#managed-list .waf-managed-row').length === 1"), "overridden-only filter");

  await page.click("#subtab-custom");
  await page.click("#add-rule");
  await page.waitVisible("#rule-dialog[open]");
  await page.click('[data-rule-template="admin"]');
  assert.equal(await page.evaluate("document.querySelector('#custom-id').value"), "protect-admin-path");
  await page.click("#custom-submit-btn");
  await eventually(() => page.evaluate("!document.querySelector('#rule-dialog').open && document.querySelectorAll('#custom-list tr').length === 1"), "custom rule created from template");

  await page.click("#custom-import-btn");
  await page.waitVisible("#import-dialog[open]");
  await fill("#import-json-input", JSON.stringify({ rules: [{ id: "imported-rule", action: "observe", logic: "all", conditions: [{ field: "path", operator: "prefix", value: "/debug" }] }] }));
  await page.click("#import-dry-run-btn");
  await page.waitVisible("#import-preview-box");
  await page.click("#import-commit-btn");
  await eventually(() => page.evaluate("!document.querySelector('#import-dialog').open && document.querySelectorAll('#custom-list tr').length === 2"), "bulk import committed");
  console.log("PASS 10-category matrix, visual IF-THEN builder templates, and bulk import");

  // 5. Rate Limit, Adaptive Ban, Active Bans Unban & Offline Degraded Banner
  await page.click("#subtab-ratelimit");
  await page.waitVisible("#ratelimit-local-notice");
  await page.waitVisible("#bans-list tr");
  assert.equal(await page.evaluate("document.querySelector('#ab-score-threshold').value"), "0");
  await page.click("#add-rate-rule");
  await page.waitVisible("#rate-rule-dialog[open]");
  await fill("#rr-id", "login-qps");
  await fill("#rr-path-prefix", "/api/login");
  await fill("#rr-qps", "2");
  await fill("#rr-burst", "4");
  await page.click("#rr-submit-btn");
  await eventually(() => page.evaluate("!document.querySelector('#rate-rule-dialog').open && document.querySelectorAll('#rate-rules-list tr').length === 2"), "rate rule added");

  await page.click("#bans-list tr [data-unban]");
  await page.waitVisible("#confirm-dialog[open]");
  await page.click("#confirm-accept");
  await eventually(() => page.evaluate("document.querySelector('#bans-count').textContent === '0'"), "ban unbanned");

  bansOffline = true;
  await page.click("#refresh-bans");
  await page.waitVisible("#bans-degraded-banner");
  bansOffline = false;
  console.log("PASS rate rules, adaptive ban, active bans unban, and offline degraded banner");

  // 6. Events Triage, Legacy Event Graceful 3-Way Exclusion & Replay to Simulator
  await page.click("#tab-events");
  await page.waitVisible("#event-list tr");
  await page.click("#event-list tr:nth-child(2) button");
  await page.waitVisible("#event-dialog[open]");
  const legacyText = await page.evaluate("document.querySelector('#event-detail').textContent");
  assert.ok(legacyText.includes("规则 ID 未上报（请升级节点 Agent）"));
  assert.ok(legacyText.includes("198.51.100.77"));
  const beforePrefill = calls.filter(c => c.path === "/api/ip/config").length;
  await page.click("#event-to-ip");
  await page.waitVisible("#view-ip #rule-value");
  await eventually(() => page.evaluate("document.querySelector('#rule-value').value === '198.51.100.77'"), "prefill exact source IP");
  assert.equal(calls.filter(c => c.path === "/api/ip/config").length, beforePrefill);
  await page.click("#tab-events");
  await page.waitVisible("#event-list tr");
  await page.click("#event-list tr:nth-child(2) button");
  await page.waitVisible("#event-dialog[open]");
  assert.equal(await page.evaluate("document.querySelector('#event-exclusion-options').hidden"), true);
  await page.click("#event-exclusion-toggle");
  await page.waitVisible("#event-exclude-path");
  assert.equal(await page.evaluate("document.querySelector('#event-create-exclusion').hidden"), true);
  assert.match(await page.evaluate("document.querySelector('#event-exclude-path small').textContent"), /跳过全部 Web 检查.*Images/);
  await page.key("Escape");
  await eventually(() => page.evaluate("document.querySelector('#event-dialog').open && document.activeElement.id === 'event-exclusion-toggle' && document.querySelector('#event-exclusion-options').hidden"), "Escape returns to the event");
  await page.click("#event-exclusion-toggle");
  await page.click("#event-exclude-path");
  await page.waitVisible("#exclusion-dialog[open]");
  assert.equal(await page.evaluate("document.querySelector('#excl-path').value"), "/emby/Items/101/Images");
  await page.click("#exclusion-submit-btn");
  await eventually(() => page.evaluate("!document.querySelector('#exclusion-dialog').open"), "legacy path exclusion saved");

  await page.click("#event-list tr:nth-child(1) button");
  await page.waitVisible("#event-dialog[open]");
  await page.click("#event-replay-sim");
  await page.waitVisible("#view-simulator");
  assert.equal(await page.evaluate("document.querySelector('#sim-path').value"), "/api/content/0");
  console.log("PASS events triage, legacy event exclusion, and replay to simulator");

  // 7. Simulator: Paste cURL/HTTP quick-parse + Dry-Run + Live en-US Re-render
  await page.click("#sim-parse-toggle");
  await page.waitVisible("#sim-curl-panel");
  await fill("#sim-curl-input", "curl -X GET 'https://api.example.com/v1/users?id=1%20UNION%20SELECT%201,2' -H 'User-Agent: sqlmap'");
  await page.click("#sim-curl-apply");
  assert.equal(await page.evaluate("document.querySelector('#sim-host').value"), "api.example.com");
  await page.click("#sim-submit");
  await page.waitVisible("#sim-result");
  const simText = await page.evaluate("document.querySelector('#sim-result').textContent");
  assert.ok(simText.includes("managed-sqli-union") && simText.includes("403"));

  await page.evaluate(`(() => {
    localStorage.setItem("nre_locale", "en-US");
    window.dispatchEvent(new StorageEvent("storage", { key: "nre_locale", newValue: "en-US" }));
  })()`);
  await eventually(() => page.evaluate("document.documentElement.getAttribute('data-locale') === 'en-US'"), "switched to en-US");
  const enSimText = await page.evaluate("document.querySelector('#sim-result').textContent");
  assert.equal(/[\u4e00-\u9fff]/.test(enSimText), false, "en-US simulator must not leak CJK: " + enSimText);

  // 8. Mobile 390px zero horizontal overflow
  await page.send("Emulation.setDeviceMetricsOverride", { width: 390, height: 844, deviceScaleFactor: 1, mobile: true });
  await page.click("#tab-overview");
  assert.ok(await page.evaluate("document.documentElement.scrollWidth <= innerWidth"), "mobile overview must not overflow");
  await page.click("#tab-events");
  assert.ok(await page.evaluate("document.documentElement.scrollWidth <= innerWidth"), "mobile events must not overflow");

  assert.deepEqual(page.errors, []);
  console.log("PASS all redesigned WAF Security Console E2E checks with zero page errors");
} catch (error) {
  if (page) {
    console.error("DIAG:", await page.evaluate(`({
      status: document.querySelector('#app-status')?.textContent,
      drawerOpen: document.querySelector('#settings-drawer')?.open,
      errors: [],
    })`), "calls:", calls.slice(-10), "pageErrors:", page.errors);
  }
  throw error;
} finally {
  if (page) {
    try { await page.send("Browser.close"); } catch {}
    page.socket.close();
  }
  if (browser && browser.exitCode === null) browser.kill();
  server.closeAllConnections();
  server.close();
  if (profile && dirname(resolve(profile)) === resolve(tmpdir()) && profile.includes("waf-ui-browser-")) {
    await rm(profile, { recursive: true, force: true }).catch(() => {});
  }
}
