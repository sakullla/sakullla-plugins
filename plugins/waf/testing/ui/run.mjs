import assert from "node:assert/strict";
import { createServer } from "node:http";
import { spawn } from "node:child_process";
import {
  access,
  readFile,
  mkdtemp,
  mkdir,
  writeFile,
  rm,
} from "node:fs/promises";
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
      /* Try next actual executable. */
    }
  }
  throw new Error(
    "No browser found. Set NRE_UI_BROWSER to a Chromium/Chrome/Edge executable. Nothing was verified.",
  );
}

class Page {
  constructor(socket) {
    this.socket = socket;
    this.id = 0;
    this.pending = new Map();
    this.errors = [];
    this.navigations = 0;
    this.javascriptDialogs = [];
    socket.addEventListener("message", ({ data }) => {
      const message = JSON.parse(data);
      const pending = this.pending.get(message.id);
      if (pending) {
        this.pending.delete(message.id);
        clearTimeout(pending.timer);
        if (message.error)
          pending.reject(new Error(JSON.stringify(message.error)));
        else pending.resolve(message.result);
      }
      if (message.method === "Runtime.exceptionThrown")
        this.errors.push(message.params.exceptionDetails.text);
      if (
        message.method === "Page.frameNavigated" &&
        !message.params.frame.parentId
      )
        this.navigations += 1;
      if (message.method === "Page.javascriptDialogOpening") {
        this.javascriptDialogs.push(message.params.type);
        if (message.params.type === "beforeunload")
          this.send("Page.handleJavaScriptDialog", { accept: true });
      }
    });
  }
  send(method, params = {}, sessionId) {
    const id = ++this.id;
    return new Promise((resolve, reject) => {
      const timer = setTimeout(() => {
        this.pending.delete(id);
        reject(new Error(`CDP timeout: ${method}`));
      }, 15000);
      this.pending.set(id, { resolve, reject, timer });
      this.socket.send(
        JSON.stringify({
          id,
          method,
          params,
          ...(sessionId ? { sessionId } : {}),
        }),
      );
    });
  }
  async evaluate(expression) {
    const result = await this.send("Runtime.evaluate", {
      expression,
      awaitPromise: true,
      returnByValue: true,
    });
    if (result.exceptionDetails)
      throw new Error(JSON.stringify(result.exceptionDetails));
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
  async key(key, { shift = false, ctrl = false, meta = false } = {}) {
    const code =
      key === " " ? "Space" : key === "s" || key === "S" ? "KeyS" : key;
    const keyCode =
      {
        Escape: 27,
        Enter: 13,
        Tab: 9,
        ArrowDown: 40,
        ArrowUp: 38,
        " ": 32,
        s: 83,
        S: 83,
      }[key] || 0;
    const modifiers = (ctrl ? 2 : 0) | (meta ? 4 : 0) | (shift ? 8 : 0);
    await this.send("Input.dispatchKeyEvent", {
      type: "keyDown",
      key,
      code,
      windowsVirtualKeyCode: keyCode,
      modifiers,
    });
    await this.send("Input.dispatchKeyEvent", {
      type: "keyUp",
      key,
      code,
      windowsVirtualKeyCode: keyCode,
      modifiers,
    });
  }
  visible(selector) {
    return this.evaluate(
      `!!document.querySelector(${JSON.stringify(selector)})?.getClientRects().length`,
    );
  }
  waitVisible(selector) {
    return eventually(() => this.visible(selector), `visible ${selector}`);
  }
  async selectAgent(id) {
    await this.click(".agent-search-select__trigger");
    const name = agents.find((agent) => agent.id === id)?.name;
    const index = await this.evaluate(
      `Array.from(document.querySelectorAll('.agent-search-select__option')).findIndex(n => n.querySelector('.agent-search-select__option-name')?.textContent === ${JSON.stringify(name)})`,
    );
    assert.ok(index >= 0, `node option ${id}`);
    await this.click(`.agent-search-select__option:nth-child(${index + 1})`);
  }
}

const repo = resolve(dirname(fileURLToPath(import.meta.url)), "../../../..");
const assets = join(repo, "plugins/waf/assets/ui");
const output = join(repo, "dist/waf-ui-validation");

const agents = [
  { id: "local", name: "本机节点", online: true, is_local: true, last_seen_at: Date.now() },
  { id: "remote", name: "香港边缘节点", online: false },
  { id: "uninstalled", name: "未安装节点", online: true },
  ...Array.from({ length: 15 }, (_, i) => ({
    id: "node-" + i,
    name: "已安装节点-" + i,
    online: true,
  })),
];

const managed = (
  await readFile(join(repo, "plugins/waf/rules/managed.rules"), "utf8")
)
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
      needle: pattern || "",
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
    name_en: "Emby Media & Large Upload Friendly",
    desc_zh: "宽松档位（阈值 8），4 KiB 请求体前缀静默检查。",
    desc_en: "Relaxed profile (threshold 8) with 4 KiB silent prefix inspection.",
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

let settings = {
  default_mode: "observe",
  profile: "balanced",
  anomaly_threshold: 0,
  effective_anomaly_threshold: 5,
  body_inspect_max_bytes: 8192,
  body_truncated_action: "observe_skip",
  rule_group_overrides: {},
  rule_overrides: {},
  adaptive_ban: { enabled: false, window_sec: 60, score_threshold: 25, violation_threshold: 5, ban_durations_sec: [60, 300] },
};

let entries = Array.from({ length: 23 }, (_, i) => ({
  rule_ref: String(i + 1),
  frontend_url: "https://media" + i + ".example.com",
  backend: "http://192.0.2.10:" + String(8000 + i),
  enabled: true,
  attached: i !== 0,
  mode: i % 3 === 0 ? "deny" : "observe",
  overlay: null,
}));

// Event 0 is an enriched deny event; Event 1 is a legacy observe event with EMPTY rule_id, EMPTY reason, EMPTY digest, non-empty source_address & path!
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
    rule_ids: "managed-sqli-union",
    matched_sample: "id=1 UNION SELECT 1,2 [REDACTED]",
    reason: "rule_matched",
    disposition: "deny",
    digest: "a19b8b6b57c2f90a",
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
    digest: "",
  },
  ...Array.from({ length: 29 }, (_, idx) => {
    const i = idx + 2;
    return {
      event_id: "evt-20261217-" + i,
      created_at: new Date(Date.now() - i * 60000).toISOString(),
      site: "media.example.com",
      path: "/api/content/" + i,
      method: "GET",
      source_address: "203.0.113." + ((i % 200) + 1),
      target: "query",
      category: "sqli",
      score: 5,
      rule_id: "managed-sqli-union",
      reason: i % 5 === 1 ? "body_window_skipped" : "rule_matched",
      disposition: i % 2 === 0 ? "deny" : "observe",
      digest: "a19b8b6b57c2f90a",
    };
  }),
];

let custom = [];
let exclusions = [];
let rateRules = [];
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
let eventError = false;
let stateDelay = 0;
let stateStatus = 0;
let stateNetwork = false;
let eventsApi404 = false;
const calls = [];
let lastOverlayRequest = null;

const modeOf = (e) =>
  e.disposition === "deny" ? "deny" : e.reason && e.reason !== "rule_matched" ? "skip" : "observe";

const paginate = (items, page = 1, size = 10) => {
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
      res.writeHead(status, { "Content-Type": "application/json" });
      res.end(JSON.stringify(body));
    };

    if (url.pathname === "/panel-api/agents") return json({ agents });
    if (url.pathname === "/panel-api/plugins/waf") {
      return json({
        instances: [{ targets: agents.filter((a) => a.id !== "uninstalled").map((a) => a.id) }],
      });
    }

    if (url.pathname === "/api/state") {
      if (stateDelay) await delay(stateDelay);
      if (stateNetwork) {
        req.destroy();
        return;
      }
      if (stateStatus) return json({ ready: false, error: "暂时无法管理 Web 防火墙。" }, stateStatus);
      const includeEntries = url.searchParams.get("include_entries") !== "false";
      const includeEvents = url.searchParams.get("include_events") !== "false";
      const includeManaged = url.searchParams.get("include_managed") !== "false";
      const payload = {
        ready: true,
        error: "",
        ...settings,
        custom_rules: custom,
        exclusions,
        rate_rules: rateRules,
        presets,
      };
      if (includeManaged) payload.managed_rules = managed;
      if (includeEntries) {
        const filtered = entries.filter(
          (e) =>
            (!url.searchParams.get("entry_mode") ||
              (e.attached ? e.mode : "skip") === url.searchParams.get("entry_mode")) &&
            JSON.stringify(e).toLowerCase().includes((url.searchParams.get("entry_query") || "").toLowerCase()),
        );
        const page = paginate(filtered, url.searchParams.get("entry_page") || 1);
        payload.entries = page.items;
        payload.entries_page = page;
        payload.coverage = { total: 23, deny: 7, observe: 15, unprotected: 1, disabled: 0 };
      }
      if (includeEvents) {
        const filteredEvents = events.filter(
          (e) =>
            (!url.searchParams.get("event_mode") || modeOf(e) === url.searchParams.get("event_mode")) &&
            JSON.stringify(e).toLowerCase().includes((url.searchParams.get("event_query") || "").toLowerCase()),
        );
        const eventPage = paginate(filteredEvents, url.searchParams.get("event_page") || 1);
        payload.events_available = !eventError;
        payload.error = eventError ? "宿主事件记录暂时不可用。" : "";
        payload.events = eventError ? [] : eventPage.items;
        payload.events_page = eventPage;
        payload.recent_events = eventError ? [] : events.slice(0, 5);
        payload.event_summary = eventError ? null : { deny: 16, observe: 12, skip: 3 };
        payload.event_aggregations = eventError
          ? null
          : {
              top_rules: [{ key: "managed-sqli-union", count: 29 }],
              top_categories: [{ key: "sqli", count: 29 }],
              top_paths: [{ key: "/api/content/0", count: 1 }],
              top_sources: [{ key: "203.0.113.10", count: 1 }],
            };
      }
      return json(payload);
    }

    if (url.pathname === "/api/settings" && (req.method === "PUT" || req.method === "POST")) {
      const body = await readBody(req);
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

    if (url.pathname === "/api/presets/apply" && req.method === "POST") {
      const body = await readBody(req);
      const p = presets.find((x) => x.id === body.preset_id);
      if (!p) return json({ error: "场景预设不存在。" }, 400);
      if (body.dry_run) {
        return json({ ready: true, dry_run: true, preset: p, preview: { ...p.settings, exclusions_added: 2 } });
      }
      settings = { ...settings, ...p.settings, effective_anomaly_threshold: p.settings.anomaly_threshold };
      return json({ ready: true, preset: p, ...settings });
    }

    if (url.pathname === "/api/events" && req.method === "GET") {
      if (eventsApi404) return json({ error: "not found" }, 404);
      const q = (url.searchParams.get("q") || "").toLowerCase();
      const cat = url.searchParams.get("category") || "";
      const ruleId = (url.searchParams.get("rule_id") || "").toLowerCase();
      const source = (url.searchParams.get("source") || "").toLowerCase();
      const pathF = (url.searchParams.get("path") || "").toLowerCase();
      const modeF = url.searchParams.get("mode") || "";
      const filtered = events.filter(
        (e) =>
          (!modeF || modeOf(e) === modeF) &&
          (!cat || e.category === cat) &&
          (!ruleId || (e.rule_id || "").toLowerCase().includes(ruleId)) &&
          (!source || (e.source_address || "").toLowerCase().includes(source)) &&
          (!pathF || (e.path || "").toLowerCase().includes(pathF)) &&
          (!q || JSON.stringify(e).toLowerCase().includes(q)),
      );
      const pageItems = filtered.slice(0, 20);
      const pageSummary = { deny: 0, observe: 0, skip: 0 };
      pageItems.forEach((e) => {
        pageSummary[modeOf(e)] += 1;
      });
      return json({
        ready: true,
        events_available: true,
        events: pageItems,
        next_cursor: filtered.length > 20 ? "cursor-page-2" : "",
        total: filtered.length,
        summary: pageSummary,
      });
    }

    if (url.pathname === "/api/managed-rules" && req.method === "GET") {
      const q = (url.searchParams.get("q") || "").toLowerCase();
      const cat = url.searchParams.get("category") || "";
      const prof = url.searchParams.get("profile") || "";
      const tgt = url.searchParams.get("target") || "";
      const enabledF = url.searchParams.get("enabled") || "";
      const filtered = managed
        .map((r) => ({
          ...r,
          override_mode: settings.rule_overrides[r.id]?.mode || "",
          effective_enabled: settings.rule_overrides[r.id]?.mode !== "off",
        }))
        .filter(
          (r) =>
            (!cat || r.category === cat) &&
            (!prof || r.min_profile === prof) &&
            (!tgt || r.targets.includes(tgt)) &&
            (!enabledF || String(r.effective_enabled) === enabledF) &&
            (!q || JSON.stringify(r).toLowerCase().includes(q)),
        );
      const p = paginate(filtered, url.searchParams.get("page") || 1, Number(url.searchParams.get("page_size")) || 25);
      return json({ ready: true, ...p, group_overrides: settings.rule_group_overrides, profile: settings.profile });
    }

    if (url.pathname.startsWith("/api/managed-rules/groups/") && req.method === "PUT") {
      const grp = decodeURIComponent(url.pathname.slice("/api/managed-rules/groups/".length));
      const body = await readBody(req);
      if (body.mode === "inherit") delete settings.rule_group_overrides[grp];
      else settings.rule_group_overrides[grp] = { mode: body.mode };
      return json({ ready: true, group: grp, mode: body.mode, group_overrides: settings.rule_group_overrides });
    }

    if (url.pathname.startsWith("/api/managed-rules/") && req.method === "PUT") {
      const id = decodeURIComponent(url.pathname.slice("/api/managed-rules/".length));
      const body = await readBody(req);
      if (body.mode === "inherit") delete settings.rule_overrides[id];
      else settings.rule_overrides[id] = { mode: body.mode };
      return json({ ready: true, rule_id: id, override: settings.rule_overrides[id] });
    }

    if (url.pathname === "/api/rules") {
      if (req.method === "GET") {
        const q = (url.searchParams.get("q") || "").toLowerCase();
        const filtered = custom.filter((r) => !q || JSON.stringify(r).toLowerCase().includes(q));
        const p = paginate(filtered, url.searchParams.get("page") || 1, Number(url.searchParams.get("page_size")) || 20);
        return json({ ready: true, ...p, quota: { used: custom.length, limit: 1024 } });
      }
      if (req.method === "POST") {
        const body = await readBody(req);
        if (custom.some((r) => r.id === body.id)) return json({ ready: false, error: "自定义规则 ID 已存在。" }, 400);
        custom.push(body);
        return json({ ready: true, item: body, total: custom.length }, 201);
      }
    }

    if (url.pathname === "/api/rules/bulk" && req.method === "POST") {
      const body = await readBody(req);
      const idSet = new Set(body.ids || []);
      if (body.action === "delete") custom = custom.filter((r) => !idSet.has(r.id));
      else custom = custom.map((r) => (idSet.has(r.id) ? { ...r, enabled: body.action === "enable" } : r));
      return json({ ready: true, affected: idSet.size, total: custom.length });
    }

    if (url.pathname === "/api/rules/import" && req.method === "POST") {
      const body = await readBody(req);
      const list = body.rules || body.items || [];
      if (body.dry_run) return json({ ready: true, dry_run: true, added: list.length, updated: 0, skipped: 0, total_after: custom.length + list.length });
      list.forEach((r) => {
        const idx = custom.findIndex((x) => x.id === r.id);
        if (idx >= 0) custom[idx] = r;
        else custom.push(r);
      });
      return json({ ready: true, added: list.length, updated: 0, skipped: 0, total_after: custom.length });
    }

    if (url.pathname === "/api/rules/export" && req.method === "GET") {
      return json({ version: "0.3.0", exported_at: new Date().toISOString(), rules: custom });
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
        return json({ ready: true, deleted: id });
      }
    }

    if (url.pathname === "/api/exclusions") {
      if (req.method === "GET") {
        const p = paginate(exclusions, url.searchParams.get("page") || 1, Number(url.searchParams.get("page_size")) || 20);
        return json({ ready: true, ...p, quota: { used: exclusions.length, limit: 1024 } });
      }
      if (req.method === "POST") {
        const body = await readBody(req);
        if (body.path_prefix && !String(body.path_prefix).startsWith("/")) {
          return json({ ready: false, error: "排除项无效。" }, 400);
        }
        const item = { ...body, id: body.id || `excl-${exclusions.length + 1}` };
        exclusions.push(item);
        return json({ ready: true, exclusions });
      }
      if (req.method === "DELETE") {
        const body = await readBody(req);
        exclusions = exclusions.filter((e) => e.id !== body.id);
        return json({ ready: true });
      }
    }

    if (url.pathname === "/api/exclusions/bulk" && req.method === "POST") {
      const body = await readBody(req);
      const idSet = new Set(body.ids || []);
      if (body.action === "delete") exclusions = exclusions.filter((e) => !idSet.has(e.id));
      else exclusions = exclusions.map((e) => (idSet.has(e.id) ? { ...e, enabled: body.action === "enable" } : e));
      return json({ ready: true, affected: idSet.size, total: exclusions.length });
    }

    if (url.pathname.startsWith("/api/exclusions/")) {
      const id = decodeURIComponent(url.pathname.slice("/api/exclusions/".length));
      if (req.method === "PUT") {
        const body = await readBody(req);
        exclusions = exclusions.map((e) => (e.id === id ? body : e));
        return json({ ready: true, item: body });
      }
      if (req.method === "DELETE") {
        exclusions = exclusions.filter((e) => e.id !== id);
        return json({ ready: true, deleted: id });
      }
    }

    if (url.pathname === "/api/entries/mode" && req.method === "POST") {
      const body = await readBody(req);
      entries = entries.map((e) => (e.rule_ref === body.rule_ref ? { ...e, mode: body.mode } : e));
      return json({ ready: true });
    }

    if (url.pathname === "/api/entries/mode-all" && req.method === "POST") {
      const body = await readBody(req);
      entries = entries.map((e) => ({ ...e, mode: body.mode }));
      return json({ ready: true });
    }

    if (url.pathname.startsWith("/api/entries/") && url.pathname.endsWith("/overlay") && req.method === "PUT") {
      const id = decodeURIComponent(url.pathname.slice("/api/entries/".length, -"/overlay".length));
      const body = await readBody(req);
      lastOverlayRequest = body;
      if (body.overlay && "body_inspect_max_bytes" in body.overlay) {
        return json({ error: "body_inspect_max_bytes is not supported in host entry overlays" }, 400);
      }
      entries = entries.map((e) =>
        e.rule_ref === id ? { ...e, overlay: body.overlay, mode: body.overlay?.mode || e.mode } : e,
      );
      return json({ ready: true, rule_ref: id, overlay: body.overlay });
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
        return json({ ready: true, item: body });
      }
      if (req.method === "DELETE") {
        rateRules = rateRules.filter((r) => r.id !== id);
        return json({ ready: true, deleted: id });
      }
    }

    if (url.pathname === "/api/adaptive-ban" && req.method === "PUT") {
      const body = await readBody(req);
      settings.adaptive_ban = body;
      return json({ ready: true, adaptive_ban: body });
    }

    if (url.pathname === "/api/bans" && req.method === "GET") {
      if (bansOffline) {
        return json({ ready: true, available: false, degraded: true, bans: [], error: "节点当前离线或不支持实时封禁状态查询。" });
      }
      return json({ ready: true, available: true, bans: activeBans });
    }

    if (url.pathname === "/api/bans/unban" && req.method === "POST") {
      const body = await readBody(req);
      activeBans = activeBans.filter((b) => b.key !== body.key);
      return json({ ready: true, deleted: true, key: body.key });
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
    if (!["index.html", "app.js", "style.css", "ui-kit.css", "ui-kit.js"].includes(name)) {
      res.statusCode = 404;
      return res.end();
    }
    res.setHeader(
      "Content-Type",
      {
        "index.html": "text/html; charset=utf-8",
        "app.js": "text/javascript; charset=utf-8",
        "style.css": "text/css",
        "ui-kit.css": "text/css",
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
    {
      stdio: "ignore",
      windowsHide: true,
      env: { ...process.env, LANG: "zh_CN.UTF-8", LC_ALL: "zh_CN.UTF-8" },
    },
  );
  let port;
  await eventually(async () => {
    try {
      port = (await readFile(join(profile, "DevToolsActivePort"), "utf8")).split(String.fromCharCode(10))[0];
      return !!port;
    } catch {
      return false;
    }
  }, "browser");
  const targets = await (await fetch("http://127.0.0.1:" + port + "/json/list")).json();
  const socket = new WebSocket(targets.find((target) => target.type === "page").webSocketDebuggerUrl);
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

  const fill = (selector, value) =>
    page.evaluate(
      "(()=>{const node=document.querySelector(" +
        JSON.stringify(selector) +
        ");node.value=" +
        JSON.stringify(value) +
        ';node.dispatchEvent(new Event("input",{bubbles:true}));node.dispatchEvent(new Event("change",{bubbles:true}));})()',
    );
  const loaded = () =>
    eventually(() => page.evaluate("!document.querySelector('#refresh-state').disabled"), "workspace refresh");

  // 1. Node selection & Overview checks
  await page.send("Page.navigate", { url: origin + "/?agent_id=uninstalled" });
  await page.waitVisible("#app-node-empty");
  assert.equal(calls.some((call) => call.path === "/api/state"), false);
  await page.click(".agent-search-select__trigger");
  await fill("input[type=search]", "本机");
  await page.key("ArrowDown");
  await page.key("Enter");
  await page.waitVisible("#view-overview");
  assert.equal(await page.evaluate("document.querySelector('#stat-deny').textContent"), "16");
  assert.equal(
    await page.evaluate("document.querySelectorAll('[role=tablist][data-ui-tabs]').length === 2 && document.querySelectorAll('dialog[data-ui-dialog]').length === 6"),
    true,
    "tabs and dialogs must wire NREUI kit attributes",
  );

  // 2. Global Settings save + Scenario Preset preview & apply
  await fill("#cfg-profile", "strict");
  await page.click("#save-global-settings");
  await eventually(
    () =>
      page.evaluate(
        "!document.querySelector('#save-global-settings').disabled && !document.querySelector('#refresh-state').disabled && document.querySelector('#app-status').textContent.includes('全局策略已保存')",
      ),
    "settings saved and refreshed",
  );

  await page.click('[data-preset-id="emby_media"]');
  await page.waitVisible("#confirm-dialog");
  assert.ok(
    await page.evaluate("document.querySelector('#confirm-desc').textContent.includes('Emby')"),
    "preset preview dialog shows preset details",
  );
  await page.click("#confirm-accept");
  await eventually(
    () =>
      page.evaluate(
        "!document.querySelector('#confirm-dialog').open && !document.querySelector('#refresh-state').disabled && document.querySelector('#app-status').textContent.includes('已应用预设')",
      ),
    "preset applied and refreshed",
  );
  console.log("PASS overview settings, presets, and top aggregations");

  // 3. Events: Server cursor pagination (/api/events), filter preservation across refresh, Enriched event & Legacy Event!
  await page.click("#tab-events");
  await eventually(
    () => calls.some((c) => c.path === "/api/events" && c.method === "GET"),
    "events tab queries /api/events",
  );
  await page.waitVisible("#event-list tr");

  // Filter by path + mode -> must call GET /api/events and preserve filter across refresh
  const callsBeforeFilter = calls.length;
  await fill("#event-path", "/api/content/0");
  await fill("#event-mode", "deny");
  await eventually(
    () =>
      calls
        .slice(callsBeforeFilter)
        .some(
          (c) =>
            c.path === "/api/events" &&
            c.query.path === "/api/content/0" &&
            c.query.mode === "deny",
        ),
    "events path+mode filter calls /api/events",
  );
  await eventually(() => page.evaluate("document.querySelectorAll('#event-list tr').length === 1"), "filtered to 1 event");
  const callsBeforeRefresh = calls.length;
  await page.click("#refresh-state");
  await loaded();
  assert.ok(
    calls
      .slice(callsBeforeRefresh)
      .some(
        (c) =>
          c.path === "/api/events" &&
          c.query.path === "/api/content/0" &&
          c.query.mode === "deny",
      ),
    "refresh must re-query /api/events with preserved filters",
  );
  assert.equal(await page.evaluate("document.querySelectorAll('#event-list tr').length"), 1);
  // Overview KPI cards & skip attention item MUST preserve global /api/state counts, not filtered /api/events summary!
  assert.equal(await page.evaluate("document.querySelector('#stat-deny').textContent"), "16");
  assert.equal(await page.evaluate("document.querySelector('#stat-observe').textContent"), "12");
  assert.equal(await page.evaluate("document.querySelector('#stat-skip').textContent"), "3");
  assert.ok(
    await page.evaluate("document.querySelector('#attention-list').textContent.includes('存在未完成的请求检查')"),
    "overview skip attention item must remain visible after filtered /api/events refresh",
  );
  await page.click("#event-filter-reset");
  await eventually(() => page.evaluate("document.querySelectorAll('#event-list tr').length >= 2"), "event filters reset");

  await page.click("#event-list tr:nth-child(1) button");
  await page.waitVisible("#event-dialog");
  assert.ok(
    await page.evaluate("document.querySelector('#copy-event-id') !== null && document.querySelector('#event-detail').textContent.includes('evt-20261217-000')"),
    "enriched event detail shows event_id and copy button",
  );
  assert.ok(
    await page.evaluate("document.querySelector('#event-detail').textContent.includes('UNION SELECT')"),
    "enriched event detail shows redacted matched_sample",
  );
  assert.equal(await page.evaluate("!document.querySelector('#event-create-exclusion').disabled && !document.querySelector('#event-exclude-group').disabled && !document.querySelector('#event-exclude-path').disabled"), true);
  await page.key("Escape");
  await eventually(() => page.evaluate("!document.querySelector('#event-dialog').open"), "event dialog closed");

  // Legacy event (row 2): empty rule_id, empty reason, empty digest, non-empty source_address & path
  await page.click("#event-list tr:nth-child(2) button");
  await page.waitVisible("#event-dialog");
  const legacyText = await page.evaluate("document.querySelector('#event-detail').textContent");
  assert.ok(legacyText.includes("规则 ID 未上报（请升级节点 Agent）"), "legacy event displays non-contradictory rule copy");
  assert.ok(legacyText.includes("检测原因未上报（旧版节点 Agent）"), "legacy event displays legacy reason copy");
  assert.ok(legacyText.includes("198.51.100.77"), "legacy event displays source_address even when digest is empty");
  assert.equal(legacyText.includes("未命中具体规则"), false, "legacy event must NOT show contradictory 未命中具体规则");
  assert.equal(await page.evaluate("document.querySelector('#event-exclude-path').disabled"), false, "path exclusion must remain enabled on legacy events");

  // Click Exclude Path on legacy event -> opens exclusion dialog with path prefilled!
  await page.click("#event-exclude-path");
  await page.waitVisible("#rule-dialog");
  assert.equal(await page.evaluate("document.querySelector('#exclusion-path').value"), "/emby/Items/101/Images");
  await page.click("#exclusion-submit-btn");
  await eventually(() => page.evaluate("!document.querySelector('#rule-dialog').open && document.querySelector('#exclusion-count').textContent === '1'"), "legacy path exclusion saved");
  assert.equal(await page.evaluate("document.activeElement && document.activeElement.id"), "add-rule");
  console.log("PASS /api/events cursor & filter preservation, enriched event detail, and legacy-event graceful 3-way exclusion");

  // 4. Managed Rules catalog + enabled filter + Custom Rule allow_skip/skip_groups & cookie/user_agent/raw round-trip + bulk import
  await page.click("#managed-tab");
  await page.waitVisible("#managed-list .managed-group");
  assert.equal(await page.evaluate("document.querySelector('#managed-count').textContent"), String(managed.length));
  // Disable first managed rule and filter by enabled=false
  await page.evaluate(`(() => {
    const sel = document.querySelector("#managed-list .waf-managed-row select");
    sel.value = "off";
    sel.dispatchEvent(new Event("change", { bubbles: true }));
  })()`);
  await eventually(() => Object.values(settings.rule_overrides).some((v) => v.mode === "off"), "managed rule override saved");
  const callsBeforeManagedFilter = calls.length;
  await fill("#managed-enabled", "false");
  await eventually(
    () =>
      calls
        .slice(callsBeforeManagedFilter)
        .some((c) => c.path === "/api/managed-rules" && c.query.enabled === "false"),
    "managed enabled=false filter queried",
  );
  await eventually(() => page.evaluate("document.querySelectorAll('#managed-list .waf-managed-row').length === 1"), "only 1 disabled managed rule shown");
  assert.equal(
    await page.evaluate("document.querySelector('#managed-list details.managed-group')?.open === true"),
    true,
    "filtering solely by #managed-enabled must auto-expand matching category group",
  );
  await fill("#managed-enabled", "");

  await page.click("#custom-tab");
  await page.click("#add-rule");
  await page.waitVisible("#rule-dialog");
  await fill("#custom-id", "skip-trusted-bot");
  await fill("#custom-name", "Skip Trusted Bot XSS");
  await fill("#custom-action", "allow_skip");
  await page.waitVisible("#custom-skip-groups-field");
  await page.evaluate(`(() => {
    const xssCb = document.querySelector('#custom-skip-groups input[value="xss"]');
    const sqliCb = document.querySelector('#custom-skip-groups input[value="sqli"]');
    xssCb.checked = true;
    sqliCb.checked = true;
  })()`);
  await fill("#custom-conditions-list [data-cond-field]", "user_agent");
  await fill("#custom-conditions-list [data-cond-op]", "contains");
  await fill("#custom-conditions-list [data-cond-value]", "TrustedMonitor");
  await page.evaluate("document.querySelector('#custom-conditions-list [data-cond-raw]').checked = true");
  await page.click("#add-condition-btn");
  assert.equal(await page.evaluate("document.querySelectorAll('#custom-conditions-list .waf-condition-row').length"), 2);
  await page.evaluate(`(() => {
    const row = document.querySelectorAll('#custom-conditions-list .waf-condition-row')[1];
    row.querySelector('[data-cond-field]').value = 'cookie';
    row.querySelector('[data-cond-op]').value = 'prefix';
    row.querySelector('[data-cond-value]').value = 'session=';
  })()`);
  await page.click("#custom-submit-btn");
  await eventually(() => page.evaluate("!document.querySelector('#rule-dialog').open && document.querySelector('#custom-count').textContent === '1'"), "allow_skip custom rule created");
  assert.deepEqual(custom[0].skip_groups, ["sqli", "xss"]);
  assert.equal(custom[0].conditions[0].field, "user_agent");
  assert.equal(custom[0].conditions[0].raw, true);
  assert.equal(custom[0].conditions[1].field, "cookie");

  // Re-open Edit dialog and save without changing skip_groups or conditions -> MUST preserve all fields!
  await page.click("#custom-list li:first-child button.ui-btn--secondary");
  await page.waitVisible("#rule-dialog");
  await fill("#custom-name", "Skip Trusted Bot XSS v2");
  await page.click("#custom-submit-btn");
  await eventually(() => page.evaluate("!document.querySelector('#rule-dialog').open"), "allow_skip custom rule edited");
  assert.equal(custom[0].name, "Skip Trusted Bot XSS v2");
  assert.deepEqual(custom[0].skip_groups, ["sqli", "xss"], "editing allow_skip rule must preserve skip_groups");
  assert.equal(custom[0].conditions[0].field, "user_agent", "editing rule must preserve user_agent field");
  assert.equal(custom[0].conditions[0].raw, true, "editing rule must preserve raw flag");
  assert.equal(custom[0].conditions[1].field, "cookie", "editing rule must preserve cookie field");

  // Bulk import dry-run + commit
  await page.click("#custom-import-btn");
  await page.waitVisible("#import-dialog");
  await fill("#import-json-input", JSON.stringify({ rules: [{ id: "imported-rule", action: "observe", conditions: [{ field: "path", operator: "prefix", value: "/debug" }] }] }));
  await page.click("#import-dry-run-btn");
  await page.waitVisible("#import-preview-box");
  assert.ok(await page.evaluate("document.querySelector('#import-preview-box').textContent.includes('预校验通过')"));
  await page.click("#import-commit-btn");
  await eventually(() => page.evaluate("!document.querySelector('#import-dialog').open && document.querySelector('#custom-count').textContent === '2'"), "bulk import committed");
  console.log("PASS managed rules enabled filter, allow_skip/skip_groups/cookie/user_agent/raw round-trip, and bulk import");

  // 5. Scope & Advanced Overlay drawer (verify NO body_inspect_max_bytes sent & lossless round-trip!)
  entries[1].overlay = {
    mode: "observe",
    profile: "balanced",
    exclusions: [{ id: "ov-ex-1", rule_group: "xss", path: "/exact/article", method: "POST", host: "media1.example.com", enabled: false }],
    rate_rules: [{ id: "ov-rr-1", path_prefix: "/api/pub", method: "POST", qps: 5, burst: 10, global_qps: 50, penalty_factor: 2, ban_durations_sec: [60], action: "observe" }],
  };
  await page.click("#tab-scope");
  await page.click("#refresh-state");
  await loaded();
  await page.waitVisible("#entry-list tr");
  await page.click("#entry-list tr:nth-child(2) [data-overlay-edit]");
  await page.waitVisible("#overlay-dialog");
  await fill("#ov-profile", "strict");
  await fill("#ov-threshold", "3");
  await page.click("#ov-save-btn");
  await eventually(() => page.evaluate("!document.querySelector('#overlay-dialog').open"), "overlay saved");
  assert.ok(lastOverlayRequest && lastOverlayRequest.overlay);
  assert.equal("body_inspect_max_bytes" in lastOverlayRequest.overlay, false, "overlay must NOT send body_inspect_max_bytes");
  assert.equal(lastOverlayRequest.overlay.profile, "strict");
  assert.equal(lastOverlayRequest.overlay.exclusions[0].path, "/exact/article", "overlay exact path preserved");
  assert.equal(lastOverlayRequest.overlay.exclusions[0].method, "POST", "overlay exclusion method preserved");
  assert.equal(lastOverlayRequest.overlay.exclusions[0].host, "media1.example.com", "overlay exclusion host preserved");
  assert.equal(lastOverlayRequest.overlay.exclusions[0].enabled, false, "overlay exclusion enabled preserved");
  assert.equal(lastOverlayRequest.overlay.rate_rules[0].action, "observe", "overlay rate rule action preserved");
  assert.equal(lastOverlayRequest.overlay.rate_rules[0].global_qps, 50, "overlay rate rule global_qps preserved");
  assert.equal(lastOverlayRequest.overlay.rate_rules[0].penalty_factor, 2, "overlay rate rule penalty_factor preserved");
  console.log("PASS entry advanced overlay drawer lossless round-trip");

  // 6. Rate-Limiting & Active Bans tab (adaptive ban 0 thresholds + multi-method rate rule round-trip + unban + offline banner)
  settings.adaptive_ban = { enabled: true, window_sec: 120, score_threshold: 0, violation_threshold: 0, slowdown_factor: 0, ban_durations_sec: [60, 300] };
  rateRules = [{ id: "multi-method-rl", path_prefix: "/api/write", methods: ["POST", "PUT"], qps: 3, burst: 6, action: "deny", enabled: true }];
  await page.click("#tab-ratelimit");
  await page.waitVisible("#ratelimit-local-notice");
  await page.waitVisible("#bans-list tr");
  await eventually(() => page.evaluate("document.querySelector('#ab-score-threshold').value === '0' && document.querySelector('#ab-violation-threshold').value === '0'"), "adaptive ban zero thresholds preserved");
  // Edit multi-method rate rule -> preserves methods array
  await page.click("#rate-rules-list tr:first-child button.ui-btn--secondary");
  await page.waitVisible("#rate-rule-dialog");
  await fill("#rr-burst", "8");
  await page.click("#rr-submit-btn");
  await eventually(() => page.evaluate("!document.querySelector('#rate-rule-dialog').open"), "multi-method rate rule edited");
  assert.deepEqual(rateRules[0].methods, ["POST", "PUT"], "editing multi-method rate rule must preserve methods array");

  await page.click("#add-rate-rule");
  await page.waitVisible("#rate-rule-dialog");
  await fill("#rr-id", "login-qps");
  await fill("#rr-path-prefix", "/api/login");
  await fill("#rr-qps", "2");
  await fill("#rr-burst", "4");
  await fill("#rr-ban-durations", "60, 300");
  await page.click("#rr-submit-btn");
  await eventually(() => page.evaluate("!document.querySelector('#rate-rule-dialog').open && document.querySelector('#rate-rule-count').textContent === '2'"), "rate rule added");

  await page.click("#bans-list tr button");
  await page.waitVisible("#confirm-dialog");
  await page.click("#confirm-accept");
  await eventually(() => page.evaluate("document.querySelector('#bans-count').textContent === '0'"), "active ban unbanned");

  bansOffline = true;
  await page.click("#refresh-bans");
  await page.waitVisible("#bans-degraded-banner");
  bansOffline = false;
  console.log("PASS rate-limit rules, adaptive ban 0 thresholds, active bans unban, and offline degraded banner");

  // 7. Dry-Run Simulator tab + live en-US re-render check
  await page.click("#tab-simulator");
  await page.waitVisible("#sim-safety-banner");
  assert.ok(await page.evaluate("document.querySelector('#sim-safety-banner').textContent.includes('纯模拟测试')"));
  await page.click('[data-sim-preset="sqli"]');
  await page.click("#sim-submit");
  await page.waitVisible("#sim-result");
  const simText = await page.evaluate("document.querySelector('#sim-result').textContent");
  assert.ok(simText.includes("managed-sqli-union") && simText.includes("403"), "simulator renders matched rule trace and decision");

  // Live switch to en-US while on simulator tab -> must re-render #sim-result with zero CJK!
  await page.evaluate(`(() => {
    localStorage.setItem("nre_locale", "en-US");
    window.dispatchEvent(new StorageEvent("storage", { key: "nre_locale", newValue: "en-US" }));
  })()`);
  await eventually(() => page.evaluate("document.documentElement.getAttribute('data-locale') === 'en-US'"), "locale switched to en-US");
  const enSimText = await page.evaluate("document.querySelector('#sim-result').textContent");
  assert.equal(/[\u4e00-\u9fff]/.test(enSimText), false, "en-US simulator result must not leak CJK: " + enSimText);
  console.log("PASS dry-run simulator and live en-US re-render");

  // 8. Mobile 390px 5-cell events grid + zero horizontal overflow + en-US unlabeled site check
  events[0].site = "";
  await page.send("Emulation.setDeviceMetricsOverride", { width: 390, height: 844, deviceScaleFactor: 1, mobile: true });
  await page.click("#tab-events");
  await page.waitVisible("#event-list tr");
  assert.ok(await page.evaluate("document.documentElement.scrollWidth<=innerWidth"), "mobile events view must not overflow horizontally");
  const enFirstRow = await page.evaluate("document.querySelector('#event-list tr').textContent");
  assert.equal(/[\u4e00-\u9fff]/.test(enFirstRow), false, "en-US event row must not contain CJK: " + enFirstRow);

  // 9. /api/events HTTP 404 fallback must degrade cleanly once to /api/state without looping or stuck refresh
  eventsApi404 = true;
  const callsBefore404 = calls.length;
  await page.click("#refresh-state");
  await loaded();
  await delay(150);
  const callsAfter404 = calls.slice(callsBefore404);
  assert.equal(
    callsAfter404.filter((c) => c.path === "/api/events").length,
    1,
    "/api/events 404 must be requested once without infinite recursion",
  );
  assert.ok(
    callsAfter404.some((c) => c.path === "/api/state" && c.query.include_events !== "false"),
    "/api/events 404 must fall back to /api/state",
  );
  await page.waitVisible("#event-list tr");
  assert.equal(await page.evaluate("document.querySelector('#refresh-state').disabled"), false, "#refresh-state must not stay disabled after 404 fallback");

  const callsBeforeFallbackFilter = calls.length;
  await fill("#event-mode", "deny");
  await eventually(
    () =>
      calls
        .slice(callsBeforeFallbackFilter)
        .some((c) => c.path === "/api/state" && c.query.event_mode === "deny"),
    "subsequent event filter uses /api/state after 404 fallback",
  );
  assert.equal(
    calls.slice(callsBeforeFallbackFilter).filter((c) => c.path === "/api/events").length,
    0,
    "subsequent event filters must not retry unsupported /api/events",
  );
  eventsApi404 = false;
  console.log("PASS /api/events 404 single-shot fallback without recursion");

  assert.deepEqual(page.errors, []);
  console.log("PASS all WAF v0.3.0 UI E2E checks with zero page errors");
} catch (error) {
  if (page) {
    console.error(
      await page.evaluate(
        "({errors:document.querySelector('#app-status')?.textContent,body:document.body.innerText.slice(0,700)})",
      ),
    );
  }
  throw error;
} finally {
  if (page) {
    try {
      await page.send("Browser.close");
    } catch {}
    page.socket.close();
  }
  if (browser && browser.exitCode === null) browser.kill();
  server.closeAllConnections();
  server.close();
  if (profile && dirname(resolve(profile)) === resolve(tmpdir()) && profile.includes("waf-ui-browser-")) {
    await rm(profile, { recursive: true, force: true, maxRetries: 2, retryDelay: 100 }).catch(() => {});
  }
}
