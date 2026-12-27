import { ipPreview, ipScenes } from "./ip-preview.mjs";
// Web firewall overview, events, rules, and scope over a fixed node fixture.
// The shared runner owns the browser, viewport, and gallery.
import { createServer } from "node:http";
import { readFile } from "node:fs/promises";
import { dirname, join, normalize, resolve, sep } from "node:path";
import { fileURLToPath } from "node:url";

const moduleRoot = resolve(dirname(fileURLToPath(import.meta.url)), "../../../..");
const types = {
  ".html": "text/html; charset=utf-8",
  ".js": "text/javascript; charset=utf-8",
  ".css": "text/css; charset=utf-8",
};

const agents = [
  { id: "edge", name: "香港边缘", online: true, status: "online", last_seen_at: "2026-10-17T08:00:00Z" },
];

const presets = [
  {
    id: "standard_web",
    name_zh: "标准 Web 防护",
    name_en: "Standard Web Protection",
    desc_zh: "平衡档位（阈值 5），开启前缀静默放行，适合常规反向代理站点与 Web 应用。",
    desc_en: "Balanced profile (threshold 5) with silent prefix body inspection for general web apps.",
    settings: {
      default_mode: "deny",
      profile: "balanced",
      anomaly_threshold: 5,
      body_inspect_max_bytes: 8192,
      body_truncated_action: "allow_silent",
    },
  },
  {
    id: "emby_media",
    name_zh: "Emby 媒体与大文件友好",
    name_en: "Emby Media & Large Upload Friendly",
    desc_zh: "宽松档位（阈值 8），4 KiB 请求体前缀静默检查，避免大文件上传与媒体流误报刷屏。",
    desc_en: "Relaxed profile (threshold 8) with 4 KiB silent body prefix inspection for media streaming.",
    settings: {
      default_mode: "deny",
      profile: "relaxed",
      anomaly_threshold: 8,
      body_inspect_max_bytes: 4096,
      body_truncated_action: "allow_silent",
    },
  },
  {
    id: "api_service",
    name_zh: "API 服务防护",
    name_en: "API Service Protection",
    desc_zh: "平衡档位，32 KiB JSON 请求体检查，开启异常分动态阶梯封禁保护 API 网关。",
    desc_en: "Balanced profile with 32 KiB body inspection and adaptive tiered bans for API services.",
    settings: {
      default_mode: "deny",
      profile: "balanced",
      anomaly_threshold: 5,
      body_inspect_max_bytes: 32768,
      body_truncated_action: "observe_skip",
    },
  },
  {
    id: "strict_admin",
    name_zh: "严格管理后台防护",
    name_en: "Strict Admin Protection",
    desc_zh: "严格档位（阈值 3），64 KiB 全窗口请求体检查，拒绝超窗请求体并开启严格动态封禁。",
    desc_en: "Strict profile (threshold 3) with 64 KiB body inspection and deny on truncated body.",
    settings: {
      default_mode: "deny",
      profile: "strict",
      anomaly_threshold: 3,
      body_inspect_max_bytes: 65536,
      body_truncated_action: "deny",
    },
  },
  {
    id: "observe_audit",
    name_zh: "仅检测审计模式",
    name_en: "Observe Audit Mode",
    desc_zh: "仅观察不拦截，平衡档位 + 16 KiB 请求体窗口，适合新站点上线前排查误报。",
    desc_en: "Detect-only mode with balanced profile and 16 KiB body window for pre-rollout tuning.",
    settings: {
      default_mode: "observe",
      profile: "balanced",
      anomaly_threshold: 5,
      body_inspect_max_bytes: 16384,
      body_truncated_action: "observe_skip",
    },
  },
];

const entries = [
  {
    rule_ref: "1",
    frontend_url: "https://media.example.test",
    backend: "http://192.0.2.10:8000",
    enabled: true,
    attached: true,
    mode: "deny",
    overlay: { mode: "deny", profile: "strict", anomaly_threshold: 3, disabled_groups: ["scanner_ua"] },
  },
  {
    rule_ref: "2",
    frontend_url: "https://api.example.test",
    backend: "http://192.0.2.10:8001",
    enabled: true,
    attached: true,
    mode: "observe",
    overlay: { mode: "observe", profile: "relaxed", anomaly_threshold: 8, body_inspect_max_bytes: 16384 },
  },
  {
    rule_ref: "3",
    frontend_url: "https://files.example.test",
    backend: "http://192.0.2.10:8002",
    enabled: true,
    attached: false,
    mode: "observe",
  },
  {
    rule_ref: "4",
    frontend_url: "https://admin.example.test",
    backend: "http://192.0.2.10:8003",
    enabled: true,
    attached: true,
    mode: "deny",
  },
];

const customRules = [
  {
    id: "protect-admin-path",
    name: "Admin Path CIDR Guard",
    enabled: true,
    priority: 50,
    logic: "all",
    action: "deny",
    conditions: [
      { field: "path", operator: "prefix", value: "/admin" },
      { field: "client_ip", operator: "cidr", value: "10.0.0.0/8", negate: true },
    ],
  },
];

const exclusions = [
  {
    id: "excl-emby-upload",
    entry_id: "1",
    host: "media.example.test",
    path_prefix: "/emby/Items",
    rule_group: "xss",
    enabled: true,
  },
];

const rateRules = [
  {
    id: "login-qps",
    entry_id: "2",
    path_prefix: "/api/login",
    methods: ["POST"],
    qps: 5,
    burst: 10,
    penalty_factor: 2,
    ban_durations_sec: [60, 300],
    action: "deny",
    enabled: true,
  },
];

const events = [
  {
    event_id: "evt-20261017-001",
    request_id: "req-9f8a12c",
    created_at: "2026-10-17T08:12:00Z",
    site: "media.example.test",
    path: "/api/v1/items?id=1",
    method: "GET",
    source_address: "203.0.113.10",
    target: "query",
    category: "sqli",
    score: 8,
    rule_id: "managed-sqli-union",
    rule_ids: "managed-sqli-union",
    matched_sample: "id=1 UNION SELECT 1,2,3",
    reason: "rule_matched",
    disposition: "deny",
    digest: "a19b8b6b57c2f90a",
  },
  {
    event_id: "evt-20261017-002",
    request_id: "req-7b2c44d",
    created_at: "2026-10-17T08:10:00Z",
    site: "api.example.test",
    path: "/search/comments",
    method: "POST",
    source_address: "203.0.113.21",
    target: "body",
    category: "xss",
    score: 5,
    rule_id: "managed-xss-script",
    rule_ids: "managed-xss-script",
    matched_sample: "<script>alert(1)</script>",
    reason: "rule_matched",
    disposition: "observe",
    digest: "b27c91aa10de4412",
  },
  {
    event_id: "evt-20261017-003",
    created_at: "2026-10-17T08:05:00Z",
    site: "files.example.test",
    path: "/uploads/archive.zip",
    method: "POST",
    source_address: "198.51.100.8",
    target: "body",
    category: "lfi",
    rule_id: "managed-path-traversal",
    reason: "body_window_skipped",
    disposition: "observe",
    digest: "c38d02bb21ef5523",
  },
  {
    event_id: "evt-20261017-004",
    created_at: "2026-10-17T08:01:00Z",
    site: "admin.example.test",
    path: "/admin/export",
    method: "GET",
    source_address: "203.0.113.10",
    target: "query",
    category: "sqli",
    score: 8,
    rule_id: "managed-sqli-schema",
    reason: "rule_matched",
    disposition: "deny",
    digest: "d49e13cc32fa6634",
  },
];

const aggregations = {
  top_rules: [
    { key: "managed-sqli-union", count: 12 },
    { key: "managed-xss-script", count: 7 },
    { key: "managed-sqli-schema", count: 5 },
  ],
  top_categories: [
    { key: "sqli", count: 17 },
    { key: "xss", count: 7 },
    { key: "lfi", count: 4 },
  ],
  top_paths: [
    { key: "/api/v1/items?id=1", count: 12 },
    { key: "/search/comments", count: 7 },
    { key: "/admin/export", count: 5 },
  ],
  top_sources: [
    { key: "203.0.113.10", count: 17 },
    { key: "203.0.113.21", count: 7 },
  ],
};

const modeOf = (event) =>
  event.disposition === "deny" ? "deny" : event.reason !== "rule_matched" ? "skip" : "observe";

const paginate = (items, page = 1, size = 12) => {
  const total = items.length;
  const current = Math.min(Number(page) || 1, Math.max(1, Math.ceil(total / size) || 1));
  return { items: items.slice((current - 1) * size, current * size), page: current, page_size: size, total };
};

const readManaged = async (root) => {
  const text = await readFile(join(root, "plugins/waf/rules/managed.rules"), "utf8");
  return text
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
        effective_mode: "deny",
        effective_score: score,
        effective_enabled: true,
        override_mode: "inherit",
      };
    });
};

const buildCategoriesSummary = (managed) => {
  const keys = [
    "sqli",
    "xss",
    "rce",
    "lfi",
    "ssrf",
    "xxe",
    "ssti",
    "sensitive_file",
    "scanner_ua",
    "protocol_anomaly",
  ];
  return keys.map((id) => {
    const list = managed.filter((r) => r.category === id);
    return {
      id,
      total: list.length,
      enabled: list.filter((r) => r.effective_enabled).length,
      overridden: list.filter((r) => r.override_mode && r.override_mode !== "inherit").length,
      group_override: "",
    };
  });
};

export const id = "waf";

export const scenes = [
  ...ipScenes,
  {
    name: "overview",
    title: "防护总览",
    run: async (ui) => {
      await ui.waitFor('#waf-app[data-ready="true"] #view-overview[data-activity="ready"] #stat-deny');
      await ui.waitFor('#web-switch[aria-checked="true"]');
    },
  },
  {
    name: "events",
    title: "安全事件",
    run: async (ui) => {
      await ui.waitFor('#waf-app[data-ready="true"] #tab-events');
      await ui.click("#tab-events");
      await ui.waitFor("#event-list tr");
    },
  },
  ...[
    ["event-detail", "事件详情"],
    ["event-exclusion", "事件放行范围"],
  ].map(([name, title]) => ({
    name, title,
    run: async (ui) => {
      await ui.waitFor('#waf-app[data-ready="true"] #tab-events');
      await ui.click("#tab-events");
      await ui.waitFor("#event-list tr button");
      await ui.click("#event-list tr button");
      await ui.waitFor("#event-dialog[open]");
      if (name === "event-exclusion") {
        await ui.click("#event-exclusion-toggle");
        await ui.waitFor("#event-create-exclusion");
      }
    },
  })),
  {
    name: "rules",
    title: "规则与频控",
    run: async (ui) => {
      await ui.waitFor('#waf-app[data-ready="true"] #tab-rules');
      await ui.click("#tab-rules");
      await ui.waitFor("#managed-list tr");
    },
  },
  {
    name: "scope",
    title: "防护站点",
    run: async (ui) => {
      await ui.waitFor('#waf-app[data-ready="true"] #tab-scope');
      await ui.click("#tab-scope");
      await ui.waitFor("#entry-list tr");
    },
  },
];

export async function startPreview({ root = moduleRoot } = {}) {
  const staticRoot = join(root, "plugins/waf/assets/ui");
  const managed = await readManaged(root);
  const categories = buildCategoriesSummary(managed);

  const server = createServer(async (request, response) => {
    const url = new URL(request.url, "http://127.0.0.1");
    const json = (status, body) => {
      response.writeHead(status, {
        "Content-Type": "application/json; charset=utf-8",
        "Cache-Control": "no-store",
      });
      response.end(JSON.stringify(body));
    };
    try {
      if (url.pathname === "/favicon.ico") {
        response.writeHead(204);
        return response.end();
      }
      if (ipPreview(url, json)) return;
      if (url.pathname === "/panel-api/agents") return json(200, { agents });
      if (url.pathname === "/panel-api/plugins/waf") return json(200, { instances: [{ targets: ["edge"] }] });

      if (url.pathname === "/api/overview") {
        return json(200, {
          ready: true,
          web_enabled: true,
          ip_enabled: true,
          bans_available: true,
          default_mode: "observe",
          profile: "balanced",
          anomaly_threshold: 0,
          effective_anomaly_threshold: 5,
          body_inspect_max_bytes: 8192,
          body_truncated_action: "allow_silent",
          coverage: { total: entries.length, deny: 2, observe: 1, unprotected: 1, disabled: 0 },
          counts: {
            managed_total: managed.length,
            managed_enabled: managed.length,
            managed_overridden: 0,
            custom_total: customRules.length,
            custom_enabled: customRules.length,
            exclusions_total: exclusions.length,
            rate_rules_total: rateRules.length,
            rate_rules_enabled: rateRules.length,
          },
          events_available: true,
          event_summary: { deny: 2, observe: 1, skip: 1 },
          event_aggregations: aggregations,
          recent_events: events,
          presets,
          active_bans_count: 1,
        });
      }

      if (url.pathname === "/api/settings") {
        return json(200, {
          ready: true,
          web_enabled: true,
          ip_enabled: true,
          bans_available: true,
          default_mode: "observe",
          profile: "balanced",
          anomaly_threshold: 0,
          effective_anomaly_threshold: 5,
          body_inspect_max_bytes: 8192,
          body_truncated_action: "allow_silent",
        });
      }

      if (url.pathname === "/api/presets") return json(200, { ready: true, presets });

      if (url.pathname === "/api/entries") {
        const wanted = url.searchParams.get("mode") || "";
        const q = (url.searchParams.get("q") || "").toLowerCase();
        const filtered = entries.filter((e) => {
          const m = !e.enabled ? "disabled" : !e.attached ? "skip" : e.mode;
          return (!wanted || m === wanted) && (!q || JSON.stringify(e).toLowerCase().includes(q));
        });
        const page = paginate(filtered, url.searchParams.get("page") || 1, Number(url.searchParams.get("page_size")) || 12);
        return json(200, {
          ready: true,
          entries: page.items,
          entries_page: page,
          coverage: { total: entries.length, deny: 2, observe: 1, unprotected: 1, disabled: 0 },
        });
      }

      if (url.pathname === "/api/managed-rules") {
        const q = (url.searchParams.get("q") || "").toLowerCase();
        const cat = url.searchParams.get("category") || "";
        const prof = url.searchParams.get("profile") || "";
        const tgt = url.searchParams.get("target") || "";
        const enabled = url.searchParams.get("enabled") || "";
        const filtered = managed.filter(
          (r) =>
            (!cat || r.category === cat) &&
            (!prof || r.min_profile === prof) &&
            (!tgt || r.targets.includes(tgt)) &&
            (!enabled || String(r.effective_enabled) === enabled) &&
            (!q || JSON.stringify(r).toLowerCase().includes(q)),
        );
        const p = paginate(filtered, url.searchParams.get("page") || 1, Number(url.searchParams.get("page_size")) || 20);
        return json(200, { ready: true, ...p, group_overrides: {}, profile: "balanced", categories });
      }

      if (url.pathname === "/api/rules") {
        return json(200, {
          ready: true,
          items: customRules,
          total: customRules.length,
          page: 1,
          page_size: 15,
          quota: { used: customRules.length, limit: 1024 },
        });
      }

      if (url.pathname === "/api/exclusions") {
        return json(200, {
          ready: true,
          items: exclusions,
          total: exclusions.length,
          page: 1,
          page_size: 15,
          quota: { used: exclusions.length, limit: 1024 },
        });
      }

      if (url.pathname === "/api/rate-rules") {
        return json(200, {
          ready: true,
          items: rateRules,
          total: rateRules.length,
          adaptive_ban: { enabled: true, window_sec: 60, score_threshold: 25, violation_threshold: 5, ban_durations_sec: [60, 300, 1800] },
        });
      }

      if (url.pathname === "/api/adaptive-ban") {
        return json(200, {
          ready: true,
          adaptive_ban: { enabled: true, window_sec: 60, score_threshold: 25, violation_threshold: 5, ban_durations_sec: [60, 300, 1800] },
        });
      }

      if (url.pathname === "/api/bans") {
        return json(200, {
          ready: true,
          agent_id: "edge",
          available: true,
          bans: [
            {
              key: "waf:ban:global:203.0.113.10",
              source: "203.0.113.10",
              rule_id: "login-qps",
              reason: "rate_limit_exceeded",
              tier: 1,
              ttl_ms: 145000,
            },
          ],
        });
      }

      if (url.pathname === "/api/events") {
        const modeF = url.searchParams.get("mode") || "";
        const q = (url.searchParams.get("q") || "").toLowerCase();
        const filtered = events.filter(
          (e) => (!modeF || modeOf(e) === modeF) && (!q || JSON.stringify(e).toLowerCase().includes(q)),
        );
        return json(200, {
          ready: true,
          events_available: true,
          events: filtered,
          next_cursor: "",
          total: filtered.length,
          summary: { deny: 2, observe: 1, skip: 1 },
          aggregations,
        });
      }

      if (url.pathname === "/api/simulate" && request.method === "POST") {
        let raw = "";
        for await (const chunk of request) raw += chunk;
        const body = JSON.parse(raw || "{}");
        const isSQLi = /union|select/i.test(`${body.path || ""} ${body.query || ""} ${body.body || ""}`);
        return json(200, {
          ready: true,
          action: isSQLi ? "deny" : "allow",
          disposition: isSQLi ? "deny" : "allow",
          effective_mode: "deny",
          effective_profile: "balanced",
          status_code: isSQLi ? 403 : 200,
          score: isSQLi ? 8 : 0,
          anomaly_threshold: 5,
          reason: isSQLi ? "rule_matched" : "clean",
          matched_sample: isSQLi ? "id=1 UNION SELECT username,[REDACTED]" : "",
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

      const relative = url.pathname === "/" ? "index.html" : decodeURIComponent(url.pathname.slice(1));
      const file = normalize(join(staticRoot, relative));
      if (!file.startsWith(staticRoot + sep) && file !== staticRoot) return json(403, { error: "forbidden" });
      const body = await readFile(file).catch(() => null);
      if (!body) {
        response.writeHead(404, { "Content-Type": "text/plain; charset=utf-8" });
        return response.end("404 page not found\n");
      }
      const extension = file.slice(file.lastIndexOf("."));
      response.writeHead(200, {
        "Content-Type": types[extension] || "application/octet-stream",
        "Cache-Control": "no-store",
      });
      response.end(body);
    } catch (error) {
      json(500, { error: error.message });
    }
  });
  await new Promise((resolveListen) => server.listen(0, "127.0.0.1", resolveListen));
  return {
    url: `http://127.0.0.1:${server.address().port}/?agent_id=edge`,
    close: async () => {
      server.closeAllConnections?.();
      await new Promise((resolveClose) => server.close(resolveClose));
    },
  };
}
