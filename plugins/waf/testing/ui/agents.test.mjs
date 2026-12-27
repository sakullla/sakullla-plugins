import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { test } from "node:test";
import { createContext, runInContext } from "node:vm";

const script = await readFile(
  new URL("../../assets/ui/app.js", import.meta.url),
  "utf8",
);
const uiKitScript = await readFile(
  new URL("../../assets/ui/ui-kit.js", import.meta.url),
  "utf8",
);
const agents = [
  { id: "local", name: "本机", is_local: true, mode: "local", online: true },
  { id: "remote", name: "远程", online: false },
  { id: "uninstalled", name: "未安装", online: true },
];

async function load({
  instances = [],
  pluginOverrides = {},
  requested = "",
  status = 200,
} = {}) {
  const requests = [];
  const context = createContext({
    URLSearchParams, AbortController, DOMException, setTimeout, clearTimeout,
    document: {
      querySelector: () => null,
      querySelectorAll: () => [],
      documentElement: { getAttribute: () => "light", setAttribute() {} },
    },
    window: { location: { search: `?agent_id=${requested}` } },
    fetch: async (path) => {
      requests.push(path);
      const isPlugin = path === "/panel-api/plugins/waf";
      const code = isPlugin ? status : 200;
      return {
        ok: code === 200,
        status: code,
        json: async () =>
          isPlugin ? { instances, ...pluginOverrides } : { agents },
      };
    },
  });
  // Run the real page logic without automatically starting the UI.
  runInContext(script.replace(/start\(\);\s*$/, ""), context);
  await runInContext("loadAgents()", context);
  const result = JSON.parse(
    runInContext(
      "JSON.stringify({ ids: agentsCache.map(agent => agent.id), selected: selectedAgentID })",
      context,
    ),
  );
  return { ...result, requests };
}

test("only installed targets are selectable, including local and offline nodes", async () => {
  const result = await load({
    instances: [{ targets: ["local", "remote"] }],
    requested: "local",
  });
  assert.deepEqual(result.ids, ["local", "remote"]);
  assert.equal(result.selected, "local");
  assert.deepEqual(result.requests.sort(), [
    "/panel-api/agents",
    "/panel-api/plugins/waf",
  ]);
});

test("an uninstalled URL target cannot bypass deployment filtering", async () => {
  const result = await load({
    instances: [{ targets: ["local", "remote"] }],
    requested: "uninstalled",
  });
  assert.equal(result.selected, "");
});

test("a single installed node is selected after filtering", async () => {
  const result = await load({
    instances: [{ targets: ["local"] }],
    requested: "uninstalled",
  });
  assert.deepEqual(result.ids, ["local"]);
  assert.equal(result.selected, "local");
});

test("missing or malformed instances never expose all host nodes", async () => {
  for (const instances of [[], null, {}, [null, {}, { targets: null }]]) {
    const result = await load({ instances, requested: "local" });
    assert.deepEqual(result.ids, []);
    assert.equal(result.selected, "");
  }
});

test("targets from multiple instances are merged without duplicates or unknown nodes", async () => {
  const result = await load({
    instances: [
      { targets: ["local", "remote"] },
      { targets: ["local", "unknown", null, ""] },
    ],
  });
  assert.deepEqual(result.ids, ["local", "remote"]);
});

test("deployment lookup errors propagate instead of falling back to all nodes", async () => {
  for (const status of [403, 503]) {
    await assert.rejects(load({ status }), (error) => error.status === status);
  }
});

test("automatic policy face exposes host nodes even when instance targets are empty", async () => {
  const result = await load({
    instances: [{ id: "waf-default", targets: [] }],
    pluginOverrides: {
      package: {
        runtime: {
          kind: "rpc-service",
          host_scope: "control-plane",
          policy: {
            kind: "wasm-policy",
            host_scope: "agent",
          },
        },
      },
      target_eligibility: {
        agent_targets_allowed: false,
      },
    },
    requested: "remote",
  });
  assert.deepEqual(result.ids, ["local", "remote", "uninstalled"]);
  assert.equal(result.selected, "remote");
});

test("active agent_statuses and published_entries contribute selectable nodes", async () => {
  const result = await load({
    instances: [{ id: "waf-default", targets: [] }],
    pluginOverrides: {
      agent_statuses: [
        { agent_id: "local", target_scope: "active" },
        { agent_id: "uninstalled", target_scope: "inactive" },
      ],
      published_entries: [{ agent_id: "remote", rule_id: 1 }],
    },
  });
  assert.deepEqual(result.ids, ["local", "remote"]);
});

test("formatEventTime follows active locale and failureCopy preserves informative non-CJK errors", async () => {
  const makeEnv = (locale) => {
    const context = createContext({
      URLSearchParams,
      Intl,
      document: {
        querySelector: () => null,
        querySelectorAll: () => [],
        documentElement: {
          getAttribute: (name) =>
            name === "data-locale" || name === "lang" ? locale : "light",
          setAttribute() {},
        },
      },
      window: { location: { search: "" } },
      fetch: async () => ({ ok: true, status: 200, json: async () => ({}) }),
    });
    runInContext(script.replace(/start\(\);\s*$/, ""), context);
    return context;
  };

  const enCtx = makeEnv("en-US");
  const enTime = runInContext(
    'formatEventTime("2026-10-17T08:12:00Z")',
    enCtx,
  );
  assert.equal(/[\u4e00-\u9fff]/.test(enTime), false);
  assert.match(enTime, /2026/);

  const msg = runInContext(
    'failureCopy({ status: 503, message: "Upstream policy unavailable." }).desc',
    enCtx,
  );
  assert.ok(
    msg.includes("Upstream policy unavailable."),
    "non-CJK server errors must not be dropped by CJK regex gating",
  );
});

test("en-US composite phrases and Go control-plane errors translate with zero CJK leaks", () => {
  const attrs = new Map([["data-theme-mode", "host"]]);
  const rootEl = {
    getAttribute: (name) => (attrs.has(name) ? attrs.get(name) : null),
    setAttribute: (name, value) => attrs.set(name, String(value)),
    hasAttribute: (name) => attrs.has(name),
    removeAttribute: (name) => attrs.delete(name),
  };
  const store = new Map([["nre_locale", "en-US"]]);
  const sandbox = {
    URLSearchParams,
    Intl,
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
    setTimeout,
    clearTimeout,
    localStorage: {
      getItem: (k) => (store.has(k) ? store.get(k) : null),
      setItem: (k, v) => store.set(k, String(v)),
      removeItem: (k) => store.delete(k),
    },
    navigator: { language: "en-US", languages: ["en-US"] },
    matchMedia: () => ({ matches: false, addEventListener() {} }),
    addEventListener() {},
    document: {
      documentElement: rootEl,
      body: null,
      readyState: "complete",
      querySelector: () => null,
      querySelectorAll: () => [],
      addEventListener() {},
    },
    location: { search: "" },
    fetch: async () => ({ ok: true, status: 200, json: async () => ({}) }),
  };
  sandbox.window = sandbox;
  const ctx = createContext(sandbox);
  runInContext(uiKitScript, ctx);
  runInContext(script.replace(/start\(\);\s*$/, ""), ctx);

  const cases = [
    ["节点：选择节点", "Node: Select node"],
    ["后端 · 未配置", "Backend · Unconfigured"],
    [
      "暂时无法管理 Web 防火墙。请稍后重试；若持续失败，请联系管理员。",
      "WAF management is temporarily unavailable. Please try again later.",
    ],
    [
      "请先选择一台节点。请重新加载；若问题持续，请联系管理员。",
      "Please select a node first. Please reload the page.",
    ],
    [
      "HTTP 入口不存在。 部分入口可能已更新，请检查当前状态。",
      "HTTP entry does not exist. Some entries may have been updated; please check current status.",
    ],
    ["Web 防火墙设置无效。", "Invalid WAF settings."],
    ["只能切换为观察或拦截。", "Mode can only be switched to observe or deny."],
    ["自定义规则无效。", "Invalid custom rule."],
    ["分页或筛选参数无效。", "Invalid pagination or filter parameters."],
    ["还没有 HTTP 入口。", "No HTTP entries yet."],
    ["规则 ID 未上报（请升级节点 Agent）", "Rule ID not reported (upgrade node Agent)"],
    ["检测原因未上报（旧版节点 Agent）", "Reason not reported (legacy node Agent)"],
    ["纯模拟测试，不会产生真实拦截事件或修改运行状态", "Dry-run only: produces no real events or state changes"],
    ["频控与临时封禁基于节点本地原子状态生效，不跨节点同步。", "Rate limits and temporary bans use node-local atomic state and do not sync across nodes."],
    ["节点当前离线或不支持实时封禁状态查询。", "Node is currently offline or does not support live ban inspection."],
    ["排除此路径", "Exclude Path"],
    ["排除规则组", "Exclude Group"],
    ["排除此规则", "Exclude Rule"],
    ["跳过指定规则组（均留空时跳过全部后续检查）", "Skip Specific Rule Groups (leave both blank to skip all remaining checks)"],
    ["原始视图", "Raw View"],
    ["预校验通过：新增 2 · 更新 1 · 跳过 0 · 导入后总计 10", "Dry-run OK: +2 added · 1 updated · 0 skipped · 10 total after import"],
  ];
  for (const [src, expected] of cases) {
    const out = runInContext(
      `window.NREUI.i18n.translatePhrase(${JSON.stringify(src)})`,
      ctx,
    );
    assert.equal(out, expected, `unexpected translation for ${src}`);
    assert.equal(
      /[\u4e00-\u9fff]/.test(out),
      false,
      `en-US translation leaked CJK for ${src}: ${out}`,
    );
  }
});

test("legacy events without rule_id keep path exclusion enabled and avoid contradictory copy", () => {
  const context = createContext({
    URLSearchParams,
    document: {
      querySelector: () => null,
      querySelectorAll: () => [],
      documentElement: { getAttribute: () => "zh-CN", setAttribute() {} },
    },
    window: { location: { search: "" } },
    fetch: async () => ({ ok: true, status: 200, json: async () => ({}) }),
  });
  runInContext(script.replace(/start\(\);\s*$/, ""), context);

  const legacyEvent = {
    site: "emby.example.com",
    path: "/emby/Items/42?fields=Overview",
    source_address: "203.0.113.5",
    digest: "",
    rule_id: "",
    reason: "",
    disposition: "observe",
  };
  const state = JSON.parse(
    runInContext(
      `JSON.stringify({
        legacy: isLegacyMissingRuleEvent(${JSON.stringify(legacyEvent)}),
        excl: eventDetailExclusionState(${JSON.stringify(legacyEvent)}),
        reason: reasonLabel("", ${JSON.stringify(legacyEvent)}),
      })`,
      context,
    ),
  );
  assert.equal(state.legacy, true);
  assert.equal(state.excl.canExcludeRule, false);
  assert.equal(state.excl.canExcludePath, true);
  assert.equal(state.excl.prefillPath, "/emby/Items/42");
  assert.equal(state.reason, "检测原因未上报（旧版节点 Agent）");
});

test("buildOverlayPayload emits canonical streamlined EntryOverlay fields only", () => {
  const context = createContext({
    URLSearchParams,
    document: {
      querySelector: () => null,
      querySelectorAll: () => [],
      documentElement: { getAttribute: () => "zh-CN", setAttribute() {} },
    },
    window: { location: { search: "" } },
    fetch: async () => ({ ok: true, status: 200, json: async () => ({}) }),
  });
  runInContext(script.replace(/start\(\);\s*$/, ""), context);

  const payload = JSON.parse(
    runInContext(
      `JSON.stringify(buildOverlayPayload({
        mode: "off",
        profile: "strict",
        anomaly_threshold: 3,
        body_inspect_max_bytes: 32768,
        body_truncated_action: "deny",
        truncated_body_action: "observe_skip",
        disabled_groups: ["xss", "sqli", "invalid_group"],
        exclusions: [{ id: "legacy" }],
        rate_rules: [{ id: "legacy" }],
        rule_overrides: { x: { mode: "off" } },
        block_response: { status_code: 403, message: "Blocked" },
      }))`,
      context,
    ),
  );
  assert.equal(payload.mode, "off");
  assert.equal(payload.profile, "strict");
  assert.equal(payload.anomaly_threshold, 3);
  assert.equal(payload.body_inspect_max_bytes, 32768);
  assert.equal(payload.body_truncated_action, "deny");
  assert.deepEqual(payload.disabled_groups, ["xss", "sqli"]);
  assert.deepEqual(payload.block_response, { status_code: 403, message: "Blocked" });
  assert.equal("truncated_body_action" in payload, false);
  assert.equal("exclusions" in payload, false);
  assert.equal("rate_rules" in payload, false);
  assert.equal("rule_overrides" in payload, false);
});

test("parseCurlOrHttp parses cURL commands and raw HTTP requests cleanly", () => {
  const context = createContext({
    URL,
    URLSearchParams,
    document: {
      querySelector: () => null,
      querySelectorAll: () => [],
      documentElement: { getAttribute: () => "zh-CN", setAttribute() {} },
    },
    window: { location: { search: "" } },
    fetch: async () => ({ ok: true, status: 200, json: async () => ({}) }),
  });
  runInContext(script.replace(/start\(\);\s*$/, ""), context);

  const curlRes = JSON.parse(
    runInContext(
      `JSON.stringify(parseCurlOrHttp("curl -X POST 'https://api.example.com/v1/login?ref=1' -H 'User-Agent: sqlmap' -d 'user=admin'"))`,
      context,
    ),
  );
  assert.equal(curlRes.method, "POST");
  assert.equal(curlRes.host, "api.example.com");
  assert.equal(curlRes.path, "/v1/login");
  assert.equal(curlRes.query, "ref=1");
  assert.equal(curlRes.headers, "User-Agent: sqlmap");
  assert.equal(curlRes.body, "user=admin");

  const rawHttpRes = JSON.parse(
    runInContext(
      `JSON.stringify(parseCurlOrHttp("GET /search?q=1 HTTP/1.1\\nHost: web.example.com\\nUser-Agent: test\\n\\n"))`,
      context,
    ),
  );
  assert.equal(rawHttpRes.method, "GET");
  assert.equal(rawHttpRes.host, "web.example.com");
  assert.equal(rawHttpRes.path, "/search");
  assert.equal(rawHttpRes.query, "q=1");
  assert.equal(rawHttpRes.headers, "User-Agent: test");
});
