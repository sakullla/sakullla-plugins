import assert from "node:assert/strict";
import { createServer } from "node:http";
import { access, readFile, mkdir, mkdtemp, writeFile, rm } from "node:fs/promises";
import { resolve, dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { tmpdir } from "node:os";
import { spawn } from "node:child_process";
import { setTimeout as delay } from "node:timers/promises";
import { createHash } from "node:crypto";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "../../../..");
const assets = join(root, "plugins/waf/assets/ui");
const output = join(root, "dist/waf-ip-ui");
const digest = "sha256:" + "a".repeat(64);
const configDefault = () => ({
  schema: "sakullla.ip-policy/v1",
  default_action: "allow",
  datasets: [],
  province_whitelist: [],
  rules: [],
});
let config = configDefault(),
  failBinding = false,
  failImport = false,
  entryRules = [],
  received = [],
  stateDelay = 0,
  writeDelay = 0,
  failState = false,
  deniedState = false;
const provinces = [
  { name: "北京市", classification: "cn-11" },
  { name: "广东省", classification: "cn-44" },
  { name: "广西壮族自治区", classification: "cn-45" },
];
const agents = [
  {
    id: "node-a",
    name: "香港节点",
    status: "online",
    last_seen_at: "2026-09-07T12:00:00Z",
    last_seen_ip: "192.0.2.1",
  },
  {
    id: "node-b",
    name: "洛杉矶节点",
    status: "offline",
    last_seen_at: "2026-09-06T12:00:00Z",
  },
  { id: "foreign-node", name: "不属于本插件的节点", status: "online" },
];
const entries = [
  {
    entry: {
      node_id: "node-a",
      kind: "http-rule",
      id: "1",
      token: "entry-token-000000000001",
    },
  },
  {
    entry: {
      node_id: "node-a",
      kind: "tcp-rule",
      id: "2",
      token: "entry-token-000000000002",
    },
  },
  {
    entry: {
      node_id: "node-b",
      kind: "udp-rule",
      id: "3",
      token: "entry-token-000000000003",
    },
  },
];
const version = {
  index_bytes: 1048576,
  digest,
  revision: "2026 年 9 月",
  source_id: "province-source",
  license_url: "https://example.test/license",
  coverage: { ipv4: "full", ipv6: "partial" },
};
let sources = [
  {
    source: {
      id: "province-source",
      name: "中国省份数据库",
      format: "geo-mmdb",
      url: "https://example.test/data.mmdb",
      license_url: "https://example.test/license",
    },
    current_digest: digest,
  },
];
const calls = [];
const server = createServer(async (req, res) => {
  try {
    const url = new URL(req.url, "http://localhost"),
      path = url.pathname;
    const json = (body, status = 200) => {
      res.writeHead(status, { "Content-Type": "application/json" });
      res.end(JSON.stringify(body));
    };
    let body = {};
    if (req.method === "POST" || req.method === "PUT") {
      const chunks = [];
      for await (const c of req) chunks.push(c);
      if (path.endsWith("/uploads")) {
        const bytes = Buffer.concat(chunks);
        return json({
          artifact_digest:
            "sha256:" + createHash("sha256").update(bytes).digest("hex"),
        });
      }
      body = JSON.parse(Buffer.concat(chunks).toString() || "{}");
      received.push({ path, body });
    }
    calls.push({ path, query: Object.fromEntries(url.searchParams) });
    if (path.endsWith("/api/overview")) return json({ ready: true, access: { can_write: true }, ip_enabled: true, web_enabled: true, coverage: { total: 1, observe: 1 } });
    if (path === "/panel-api/agents") return json({ agents });
    if (path === "/panel-api/plugins/waf")
      return json({
        instances: [{ targets: ["node-a", "node-b"] }],
        agent_statuses: [],
        package: { runtime: {} },
      });
    if (path.endsWith("/l4-rules"))
      return json({
        rules: [
          {
            id: 2,
            protocol: "tcp",
            name: "游戏入口",
            listen_host: "0.0.0.0",
            listen_port: 25565,
          },
          {
            id: 3,
            protocol: "udp",
            name: "DNS 服务",
            listen_host: "0.0.0.0",
            listen_port: 5353,
          },
        ],
      });
    if (path.match(/^\/panel-api\/agents\/[^/]+\/rules$/))
      return json({
        rules: [{ id: 1, frontend_url: "https://media.example.test" }],
      });
    if (path.endsWith("/api/ip/state")) {
      if (failState) {
        res.destroy();
        return;
      }
      if (deniedState) return json({ error: "没有访问权限" }, 403);
      const flagEnabled = (key) => {
        const raw = (url.searchParams.get(key) || "").trim().toLowerCase();
        return raw === "" || (raw !== "false" && raw !== "0");
      };
      const includeEntries = flagEnabled("include_entries");
      const includeDatasets = flagEnabled("include_datasets");
      const includeEvents = flagEnabled("include_events");
      const token = url.searchParams.get("entry_token"),
        selected = token ? entries.find((e) => e.entry.token === token) : undefined;
      const policy = {
        desired: {
          settings: { default_mode: "observe" },
          version: { revision: 7, instance_version: 2 },
        },
      };
      const data = {
        ready: true,
        config,
        policy,
        access: { can_read: true, can_write: true },
        entries: includeEntries ? entries : [],
        entry: selected
          ? {
              ...policy,
              entry: selected.entry,
              node: {
                phase: "active",
                applied: policy.desired,
                generation: "trusted-generation",
              },
            }
          : undefined,
        entry_overlay: selected
          ? {
              schema: "sakullla.ip-policy-overlay/v1",
              rules: entryRules,
            }
          : undefined,
        provinces,
        issues: [],
        events: includeEvents
          ? Array.from({ length: 12 }, (_, i) => ({
              code: "ip.rule_match",
              disposition: "deny",
              reason: "rule_matched",
              created_at: `2026-10-17T08:${String(i).padStart(2, "0")}:00Z`,
              path: i === 0 ? "/api/v1/login" : "/media/stream/" + i,
              context: {
                node_id: url.searchParams.get("node_id"),
                entry_id: "1",
                source_address: "192.0.2." + i,
              },
            }))
          : [],
        datasets: includeDatasets
          ? config.datasets.map((d) => ({
              definition: d,
              versions: [version],
              status: { phase: "active", applied: digest },
              classifications: [],
            }))
          : [],
        bindings: includeDatasets
          ? config.datasets.map((d) => ({
              source_id: d.source_id,
              desired: { spec: { version_digest: digest } },
            }))
          : [],
      };
      if (stateDelay) await delay(stateDelay);
      return json(data);
    }
    if (path === "/panel-api/datasets") return json({ sources });
    if (req.method === "PUT" && path.startsWith("/panel-api/datasets/")) {
      sources.push({ source: body.source, retrieval: body.retrieval });
      return json({ stored: true });
    }
    if (path === "/panel-api/datasets/control" && body.action === "import")
      return failImport
        ? json({ error: "文件格式无法识别" }, 400)
        : json({ stored: true });
    if (
      path === "/panel-api/datasets/control" &&
      body.action === "delete-source" &&
      body.source_id.startsWith("source-")
    ) {
      sources = sources.filter((s) => s.source.id !== body.source_id);
      return json({ stored: true });
    }
    if (path === "/panel-api/datasets/control")
      return json(
        { message: "dataset resource is referenced or retained" },
        409,
      );
    if (path.endsWith("/catalog")) {
      if (!url.searchParams.get("version_digest"))
        return json({ versions: [version] });
      return json({
        classifications: provinces.map((p) => ({
          classification: { kind: "region", name: p.classification },
          display_name: p.name,
          coverage: {
            ipv4: "full",
            ipv6: p.classification === "cn-11" ? "none" : "partial",
          },
        })),
        next_cursor: "",
      });
    }
    if (path.endsWith("/api/ip/binding")) {
      if (failBinding) return json({ error: "版本校验失败，原配置保留" }, 409);
      if (writeDelay) await delay(writeDelay);
      config = body.binding.config;
      return json({ stored: true });
    }
    if (path.endsWith("/api/ip/config")) {
      if (writeDelay) await delay(writeDelay);
      config = body.config;
      return json({ stored: true });
    }
    if (path.endsWith("/api/ip/entry-rules")) {
      if (writeDelay) await delay(writeDelay);
      entryRules = body.rules;
      return json({ stored: true });
    }
    if (path.endsWith("/api/ip/entry-mode")) {
      if (writeDelay) await delay(writeDelay);
      if (body.reset) entryRules = [];
      return json({ stored: true });
    }
    if (path.endsWith("/api/ip/dataset")) {
      if (body.dataset.source) sources.push({ source: body.dataset.source });
      return json({ stored: true });
    }
    const requested = path.split("/").pop() || "index.html";
    const file = ["app.js", "style.css", "ip.js", "ip.css", "ui-kit.js", "ui-kit.css", "index.html"].includes(requested)
      ? requested
      : "index.html";
    res.writeHead(200, {
      "Content-Type": file.endsWith(".js")
        ? "text/javascript"
        : file.endsWith(".css")
          ? "text/css"
          : "text/html",
    });
    res.end(await readFile(join(assets, file)));
  } catch (e) {
    res.writeHead(500);
    res.end(JSON.stringify({ error: e.message }));
  }
});
await new Promise((r) => server.listen(0, "127.0.0.1", r));
const url =
  "http://127.0.0.1:" + server.address().port + "/panel-api/plugins/waf/?agent_id=node-a&view=ip";
if (process.argv.includes("--serve")) {
  console.log(url);
  await new Promise(() => {});
}
const temp = await mkdtemp(join(tmpdir(), "ip-policy-ui-"));
let browser, socket;
const checks = [];
const until = async (fn, label, ms = 12000) => {
  const end = Date.now() + ms;
  while (Date.now() < end) {
    if (await fn()) return;
    await delay(50);
  }
  throw new Error("Timed out: " + label);
};
try {
  const candidates = [
    process.env.NRE_UI_BROWSER,
    "/usr/bin/chromium",
    "/usr/bin/chromium-browser",
    "/usr/bin/google-chrome",
    "C:/Program Files/Google/Chrome/Application/chrome.exe",
    "C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe",
  ].filter(Boolean);
  let executable = candidates[candidates.length - 1];
  for (const candidate of candidates) {
    try {
      await access(candidate);
      executable = candidate;
      break;
    } catch {
      /* Try next browser candidate. */
    }
  }
  browser = spawn(
    executable,
    [
      "--headless=new",
      "--lang=zh-CN",
      "--no-sandbox",
      "--disable-gpu",
      "--remote-debugging-port=0",
      "--user-data-dir=" + temp,
      "about:blank",
    ],
    {
      windowsHide: true,
      stdio: "ignore",
      env: { ...process.env, LANG: "zh_CN.UTF-8", LC_ALL: "zh_CN.UTF-8" },
    },
  );
  let port;
  await until(async () => {
    try {
      port = (await readFile(join(temp, "DevToolsActivePort"), "utf8")).split(
        "\n",
      )[0];
      return !!port;
    } catch {
      return false;
    }
  }, "browser startup");
  const page = await (
    await fetch(
      "http://127.0.0.1:" + port + "/json/new?about:blank",
      { method: "PUT" },
    )
  ).json();
  socket = new WebSocket(page.webSocketDebuggerUrl);
  await new Promise((resolve, reject) => {
    socket.addEventListener("open", resolve, { once: true });
    socket.addEventListener("error", reject, { once: true });
  });
  let next = 0;
  const pending = new Map(),
    errors = [];
  socket.addEventListener("message", ({ data }) => {
    const m = JSON.parse(data);
    if (m.id) {
      const p = pending.get(m.id);
      if (p) {
        pending.delete(m.id);
        m.error
          ? p.reject(new Error(JSON.stringify(m.error)))
          : p.resolve(m.result);
      }
    }
    if (m.method === "Runtime.exceptionThrown")
      errors.push(m.params.exceptionDetails);
  });
  const send = (method, params = {}) =>
    new Promise((resolve, reject) => {
      const id = ++next;
      pending.set(id, { resolve, reject });
      socket.send(JSON.stringify({ id, method, params }));
    });
  const evaluate = async (expression) => {
    const r = await send("Runtime.evaluate", {
      expression,
      awaitPromise: true,
      returnByValue: true,
    });
    if (r.exceptionDetails) throw new Error(JSON.stringify(r.exceptionDetails));
    return r.result.value;
  };
  const click = (selector) =>
    evaluate(
      "(()=>{const n=document.querySelector(" +
        JSON.stringify(selector) +
        ');if(!n||n.matches(":disabled")||!n.getClientRects().length)throw new Error("unreachable control: "+' +
        JSON.stringify(selector) +
        ");n.click();})()",
    );
  const fill = (selector, value) =>
    evaluate(
      "(()=>{const n=document.querySelector(" +
        JSON.stringify(selector) +
        ");n.value=" +
        JSON.stringify(value) +
        ';n.dispatchEvent(new Event("input",{bubbles:true}));n.dispatchEvent(new Event("change",{bubbles:true}));})()',
    );
  const visible = (selector) =>
    evaluate(
      "!!document.querySelector(" +
        JSON.stringify(selector) +
        ")?.getClientRects().length",
    );
  const body = () => evaluate("document.body.innerText");
  const check = async (name, fn) => {
    await fn();
    checks.push({ name, status: "passed" });
    console.log("PASS " + name);
  };
  const chooseNode = async (id) => {
    await click(".agent-search-select__trigger");
    await click('[data-node="' + id + '"]');
    await until(
      async () => (await visible("#workspace")) && !(await body()).includes("正在读取策略状态"),
      "node loaded",
    );
  };
  await send("Runtime.enable");
  await send("Page.enable");
  const currentUA = await evaluate("navigator.userAgent");
  await send("Emulation.setUserAgentOverride", {
    userAgent: currentUA,
    acceptLanguage: "zh-CN,zh;q=0.9",
  });
  await send("Page.navigate", { url });
  await until(async () => await visible("#workspace"), "workspace");
  await check(
    "host themes follow localStorage and dark details use data-theme-family",
    async () => {
      await evaluate('localStorage.setItem("theme", "neko-dark")');
      await send("Page.reload", { ignoreCache: true });
      await until(
        async () =>
          (await evaluate('document.documentElement.getAttribute("data-theme")')) ===
          "neko-dark",
        "dark host theme",
      );
      assert.equal(
        await evaluate('document.documentElement.getAttribute("data-theme-family")'),
        "dark",
      );
      await until(async () => await visible("#workspace"), "dark IP controls");
      const dark = await evaluate('getComputedStyle(document.querySelector("#global-rules")).backgroundColor');
      await evaluate('localStorage.setItem("theme", "light")');
      await send("Page.reload", { ignoreCache: true });
      await until(
        async () =>
          (await evaluate('document.documentElement.getAttribute("data-theme-family")')) ===
          "light",
        "light host theme",
      );
      await until(async () => await visible("#workspace"), "workspace after theme reload");
      assert.notEqual(await evaluate('getComputedStyle(document.querySelector("#global-rules")).backgroundColor'), dark);
    },
  );
  await check(
    "node picker restricts membership and supports name/status filters",
    async () => {
      await click(".agent-search-select__trigger");
      assert.equal(
        await evaluate('document.querySelectorAll("[data-node]").length'),
        2,
      );
      assert.equal((await body()).includes("不属于本插件的节点"), false);
      await click('[data-status="online"]');
      assert.equal(
        await evaluate('document.querySelectorAll("[data-node]").length'),
        1,
      );
      await click('[data-status=""]');
      await fill(".agent-search-select__search-input", "香港");
      assert.equal(
        await evaluate('document.querySelectorAll("[data-node]").length'),
        1,
      );
      await click('[data-node="node-a"]');
      await until(
        async () => (await visible("#workspace")) && !(await body()).includes("正在读取策略状态"),
        "node loaded",
      );
    },
  );
  await check(
    "390 touch targets reach 44px in the node picker and sort field",
    async () => {
      await send("Emulation.setDeviceMetricsOverride", {
        width: 390,
        height: 900,
        deviceScaleFactor: 1,
        mobile: false,
      });
      await click(".agent-search-select__trigger");
      const sizes = await evaluate(`(() => {
        const heights = (selector) =>
          [...document.querySelectorAll(selector)].map((node) =>
            Math.round(node.getBoundingClientRect().height),
          );
        return {
          rows: heights(".agent-search-select__list button"),
          filters: heights(".agent-search-select__filters button"),
          sort: heights(".agent-search-select__sort button"),
        };
      })()`);
      assert.ok(sizes.rows.length > 0, "node options rendered");
      for (const [name, values] of Object.entries(sizes)) {
        assert.ok(values.length > 0, name + " rendered");
        for (const height of values)
          assert.ok(height >= 44, name + " target is " + height + "px");
      }
      await click(".agent-search-select__trigger");
      await send("Emulation.setDeviceMetricsOverride", {
        width: 1440,
        height: 1000,
        deviceScaleFactor: 1,
        mobile: false,
      });
    },
  );
  await check(
    "IP panel uses scoped initial load, with one shared node selector",
    async () => {
      assert.equal(await evaluate('document.querySelectorAll(".agent-search-select").length'), 1);
      assert.match(
        await evaluate('document.querySelector("[data-mode=observe][aria-pressed=true]").textContent'),
        /观察/,
      );
      assert.match(
        await evaluate('document.querySelector("#ip-node-info").textContent'),
        /版本 7/,
      );
      const firstStateCall = calls.find((c) => c.path.endsWith("/api/ip/state"));
      assert.equal(firstStateCall.query.include_entries, "false");
      assert.equal(firstStateCall.query.include_datasets, "false");
      assert.equal(firstStateCall.query.include_events, "false");
    },
  );
  await check("entry labels show domains and ports, not raw IDs", async () => {
    await click('[data-tab="entry"]');
    await until(
      async () =>
        (await evaluate('document.querySelector("#ip-tab-entry").dataset.ready')) ===
        "true",
      "entry tab ready",
    );
    const options = await evaluate(
      'document.querySelector("#entry-select").innerText',
    );
    assert.match(options, /media\.example\.test/);
    assert.match(options, /25565/);
    assert.equal(options.includes("node-a"), false);
    assert.equal(options.includes("DNS 服务"), false);
    assert.equal(await visible("#ip-entry-empty"), true);
    assert.match(
      await evaluate('document.querySelector("#entry-empty-title").textContent'),
      /尚未选择入口/,
    );
    assert.equal(await visible("#entry-controls"), false);
    await fill("#entry-select", "entry-token-000000000001");
    await until(
      async () =>
        (await evaluate(
          'document.querySelector("#entry-controls").dataset.entryReady',
        )) === "true" &&
        !(await evaluate('document.querySelector("#entry-controls").disabled')),
      "entry loaded",
    );
    assert.match(
      await evaluate('document.querySelector("#applied-mode").textContent'),
      /观察/,
    );
    assert.match(
      await evaluate('document.querySelector("#entry-phase").textContent'),
      /已应用/,
    );
    assert.match(
      await evaluate('document.querySelector("#entry-generation").textContent'),
      /版本 7/,
    );
  });
  await check(
    "global draft survives node changes and entry inspection",
    async () => {
      await click('[data-tab="global"]');
      await fill('#rule-form [name="value"]', "192.0.2.8");
      await click("#rule-form button");
      assert.match(
        await evaluate('document.querySelector("#rules").innerText'),
        /192\.0\.2\.8/,
      );
      await chooseNode("node-b");
      await chooseNode("node-a");
      assert.match(
        await evaluate('document.querySelector("#rules").innerText'),
        /192\.0\.2\.8/,
      );
      assert.match(
        await evaluate('document.querySelector("#draft-status").innerText'),
        /未保存/,
      );
    },
  );
  await check(
    "geographic selector hides IP fields and requires real catalog choices",
    async () => {
      await fill('#rule-form [name="type"]', "classification");
      assert.equal(await visible("#rule-form [data-value-field]"), false);
      assert.equal(await visible("#rule-form [data-class-field]"), true);
      assert.equal(await visible("#province-empty"), true);
      await click("#setup-provinces");
      await until(
        async () =>
          (await evaluate('document.querySelector("#ip-tab-data").dataset.ready')) ===
            "true" &&
          (await evaluate(
            '!!document.querySelector(\'#source-select option[value="province-source"]\')',
          )),
        "data tab sources ready",
      );
      assert.equal(await visible("#binding-draft-note"), true);
      await fill("#source-select", "province-source");
      await until(
        async () =>
          await evaluate(
            'document.querySelectorAll("#catalog-classes input").length===3',
          ),
        "classifications loaded",
      );
    },
  );
  await check(
    "failed binding keeps the draft and successful binding enables provinces",
    async () => {
      await click("#select-province-classes");
      failBinding = true;
      await click("#bind");
      await until(
        async () => (await body()).includes("版本校验失败"),
        "binding error",
      );
      assert.equal(config.datasets.length, 0);
      assert.equal(
        await evaluate(
          'document.querySelector("#draft-status").innerText.includes("未保存")',
        ),
        true,
      );
      failBinding = false;
      await click("#bind");
      await until(() => config.datasets.length === 1, "binding saved");
      await until(
        async () =>
          !(await evaluate('document.querySelector("#bind").disabled')),
        "binding complete",
      );
      assert.deepEqual(
        received.filter((r) => r.path.endsWith("/api/ip/binding")).at(-1).body
          .binding.node_ids,
        ["node-a"],
      );
      assert.equal(config.rules.length, 1);
      await click('[data-tab="global"]');
      assert.equal(await visible("#province-empty"), false);
      assert.equal(
        await evaluate(
          'document.querySelectorAll("#provinces input:not(:disabled)").length',
        ),
        3,
      );
      await fill("#province-search", "北京");
      assert.equal(
        await evaluate(
          '[...document.querySelectorAll("#provinces label")].filter((label) => !label.hidden).length',
        ),
        1,
      );
      await fill("#province-search", "");
      assert.equal(
        await evaluate(
          '[...document.querySelectorAll("#provinces label")].filter((label) => !label.hidden).length',
        ),
        3,
      );
      await click("#province-all");
      await click("#save");
      await until(
        () => config.province_whitelist.length === 3,
        "province save",
      );
      await until(
        async () =>
          !(await evaluate('document.querySelector("#save").disabled')),
        "save complete",
      );
    },
  );
  await check(
    "entry writes retain opaque authority and automatic rule IDs",
    async () => {
      await click('[data-tab="entry"]');
      await until(() => evaluate(
        'document.querySelector("#ip-tab-entry").dataset.ready === "true" && !document.querySelector("#entry-select").disabled && !!document.querySelector(\'#entry-select option[value="entry-token-000000000001"]\')',
      ), "current node entry list ready");
      await fill("#entry-select", "entry-token-000000000001");
      await until(
        async () =>
          !(await evaluate(
            'document.querySelector("#entry-controls").disabled',
          )),
        "entry ready",
      );
      await fill('#entry-rule-form [name="value"]', "198.51.100.3");
      await click("#entry-rule-form button");
      await until(() => entryRules.length === 1, "entry saved");
      await until(
        async () =>
          await evaluate(
            '(() => { const tab = document.querySelector("[data-tab=events]"); const del = document.querySelector("#entry-rules [data-remove]"); return Boolean(tab && !tab.disabled && del && !del.disabled && del.getClientRects().length); })()',
          ),
        "entry save complete",
      );
      const request = received
        .filter((r) => r.path.endsWith("/api/ip/entry-rules"))
        .at(-1).body;
      assert.equal(request.entry.token, "entry-token-000000000001");
      assert.match(request.rules[0].id, /^rule-[a-f0-9]+$/);
      assert.equal(config.rules.length, 1);
    },
  );
  await check(
    "entry rule deletion confirms impact, shows progress and reports the result",
    async () => {
      writeDelay = 400;
      await click("#entry-rules [data-remove]");
      assert.equal(await visible("#ip-confirm-dialog"), true);
      assert.match(
        await evaluate('document.querySelector("#confirm-message").textContent'),
        /无法撤销/,
      );
      assert.equal(entryRules.length, 1);
      await click("#confirm-ok");
      await until(
        async () =>
          (await evaluate(
            'document.querySelector("#entry-rules [data-remove]")?.textContent',
          )) === "正在删除…",
        "delete in progress",
      );
      assert.equal(
        await evaluate(
          'document.querySelector("#entry-rules [data-remove]").getAttribute("aria-busy")',
        ),
        "true",
      );
      assert.match(
        await evaluate('document.querySelector("#status").textContent'),
        /正在删除入口规则/,
      );
      await until(() => entryRules.length === 0, "entry rule deleted");
      await until(
        async () =>
          (await evaluate('document.querySelector("#status").textContent')) ===
          "已删除入口规则",
        "delete result",
      );
      assert.equal(
        await evaluate('document.querySelector("#entry-rules [data-remove]")'),
        null,
      );
      await until(
        async () =>
          await evaluate(
            '(() => { const btn = document.querySelector("#entry-rule-form button"); return Boolean(btn && !btn.disabled && btn.getClientRects().length); })()',
          ),
        "entry rule form ready after delete",
      );
      writeDelay = 0;

      // Regression: backdrop dismiss on #ip-confirm-dialog after a prior OK must cancel, never re-confirm.
      await fill('#entry-rule-form [name="value"]', "198.51.100.9");
      await click("#entry-rule-form button");
      await until(() => entryRules.length === 1, "second entry rule saved");
      await until(
        async () =>
          await evaluate(
            '(() => { const el = document.querySelector("#entry-rules [data-remove]"); const tab = document.querySelector("[data-tab=global]"); return Boolean(el && !el.disabled && el.getClientRects().length && tab && !tab.disabled); })()',
          ),
        "entry rule remove ready",
      );
      await click("#entry-rules [data-remove]");
      await until(async () => await evaluate('document.querySelector("#ip-confirm-dialog").open'), "second confirm open");
      await evaluate('document.querySelector("#ip-confirm-dialog").dispatchEvent(new MouseEvent("click", { bubbles: true }))');
      await until(async () => !(await evaluate('document.querySelector("#ip-confirm-dialog").open')), "backdrop closed confirm");
      await delay(150);
      assert.equal(entryRules.length, 1, "backdrop dismiss must not confirm deletion");
      await click("#entry-rules [data-remove]");
      await click("#confirm-ok");
      await until(() => entryRules.length === 0, "cleanup second entry rule");
      await until(
        async () =>
          await evaluate(
            '(() => { const tab = document.querySelector("[data-tab=global]"); return Boolean(tab && !tab.disabled && !document.querySelector("#entry-rules [data-remove]")); })()',
          ),
        "cleanup second entry rule settled",
      );
    },
  );
  await check(
    "adding a geographic classification rule keeps #rule-value enabled after form reset",
    async () => {
      await click('[data-tab="global"]');
      await fill('#rule-form [name="type"]', "classification");
      assert.equal(await evaluate('document.querySelector("#rule-value").disabled'), true);
      const classOption = await evaluate(
        'document.querySelector("#rule-classification option:not([value=\'\'])")?.value || ""',
      );
      assert.ok(classOption, "bound classification option exists");
      await fill('#rule-form [name="classification"]', classOption);
      await click("#rule-form button");
      assert.equal(
        await evaluate('document.querySelector("#rule-form [name=type]").value'),
        "ip",
      );
      assert.equal(
        await evaluate('document.querySelector("#rule-value").disabled'),
        false,
        "#rule-value must be re-enabled after classification rule submit",
      );
      assert.equal(
        await evaluate('document.querySelector("#rule-classification").disabled'),
        true,
      );
      await click("#discard");
    },
  );
  await check(
    "diagnostics reuse recent plugin results with debounced search and detail drawer",
    async () => {
      await click('[data-tab="events"]');
      await until(
        async () => (await body()).includes("第 1 / 2 页"),
        "event page",
      );
      await click("#events-next");
      await until(
        async () => (await body()).includes("第 2 / 2 页"),
        "next page",
      );
      assert.equal(
        await evaluate('document.querySelectorAll("#events tr").length'),
        2,
      );
      assert.equal(
        calls.some((c) => c.path.includes("audit-events")),
        false,
      );
      const q = calls.filter((c) => c.path.endsWith("/api/ip/state")).at(-1).query;
      assert.equal(q.node_id, "node-a");
      assert.equal(q.include_datasets, "false");
      assert.equal(q.include_events, "true");
      assert.match(await body(), /不代表完整历史/);

      await fill("#event-search", "192.0.2.0");
      await until(
        async () =>
          (await evaluate('document.querySelectorAll("#events tr").length')) === 1,
        "debounced event search filtered",
      );
      await click('#events [data-event-detail="0"]');
      await until(
        async () => await evaluate('document.querySelector("#ip-event-dialog").open'),
        "event detail drawer opened",
      );
      const drawerText = await evaluate(
        'document.querySelector("#event-dialog-body").innerText',
      );
      assert.match(drawerText, /192\.0\.2\.0/);
      assert.match(drawerText, /\/api\/v1\/login/);
      assert.match(drawerText, /ip\.rule_match/);
      await click("#ip-event-dialog-close");
      await until(
        async () => !(await evaluate('document.querySelector("#ip-event-dialog").open')),
        "event detail drawer closed",
      );
      await fill("#event-search", "");
      await until(
        async () => (await body()).includes("第 1 / 2 页"),
        "event search cleared",
      );
    },
  );
  await mkdir(output, { recursive: true });
  await check(
    "file import computes integrity automatically and keeps storage bounded",
    async () => {
      await click('[data-tab="data"]');
      await click("#add-source");
      const file = join(temp, "networks.txt");
      const bytes = "192.0.2.0/24\n";
      await writeFile(file, bytes);
      const dom = await send("DOM.getDocument");
      const input = await send("DOM.querySelector", {
        nodeId: dom.root.nodeId,
        selector: '#source-form [name="file"]',
      });
      await send("DOM.setFileInputFiles", {
        nodeId: input.nodeId,
        files: [file],
      });
      await fill('#source-form [name="name"]', "我的网段数据");
      await fill(
        '#source-form [name="license_url"]',
        "https://example.test/license",
      );
      await click('#source-form button[type="submit"]');
      await until(
        async () =>
          !(await evaluate('document.querySelector("#source-dialog").open')),
        "source saved",
      );
      const request = received.find((r) =>
        r.path.startsWith("/panel-api/datasets/source-"),
      );
      assert.equal(request.body.source.refresh_interval_seconds, 0);
      assert.equal(request.body.retrieval.allow_private, false);
      const imported = received.find((r) => r.body.action === "import").body;
      assert.equal(
        imported.candidate.expected_digest,
        "sha256:" + createHash("sha256").update(bytes).digest("hex"),
      );
      assert.equal(
        imported.candidate.expected_digest,
        imported.candidate.artifact_digest,
      );
      assert.equal(
        await evaluate('!!document.querySelector("[name=checksum_url]")'),
        false,
      );
      await until(
        async () =>
          !(await evaluate(
            'document.querySelector("[data-tab=data]").disabled',
          )),
        "source operation complete",
      );
      await fill("#source-select", "province-source");
      await until(
        async () =>
          await evaluate(
            'document.querySelectorAll("#catalog-classes input").length===3',
          ),
        "catalog restored",
      );
      assert.equal(await evaluate(`document.querySelector("#dataset-actions").open`), false);
      await click("#dataset-actions > summary");
      assert.equal(await evaluate(`document.querySelector("#dataset-actions").open`), true);
      assert.equal(await visible("#delete-version"), true);
      await click("#delete-version");
      await click("#confirm-ok");
      await until(
        async () => (await body()).includes("仍被使用或用于回退"),
        "referenced version protected",
      );
      assert.equal(config.datasets.length, 1);
      assert.deepEqual(await evaluate('Object.keys(localStorage).filter((k) => k !== "theme")'), []);
      await until(
        async () =>
          !(await evaluate(
            'document.querySelector("[data-tab=data]").disabled',
          )),
        "delete request complete",
      );
    },
  );
  await check(
    "oversized files are rejected before creating or uploading data",
    async () => {
      await click("#add-source");
      const count = received.length;
      await evaluate(
        '(()=>{const transfer=new DataTransfer();transfer.items.add(new File([new Uint8Array(128*1024*1024+1)],"too-large.mmdb"));const input=document.querySelector("#source-form [name=file]");input.files=transfer.files;input.dispatchEvent(new Event("change"));})()',
      );
      await click('#source-form button[type="submit"]');
      assert.match(
        await evaluate('document.querySelector("#source-error").textContent'),
        /128 MiB/,
      );
      assert.equal(received.length, count);
      await click("#source-close");
      await evaluate('document.querySelector("#source-form").reset()');
    },
  );
  await check(
    "failed imports remove newly created unreferenced sources",
    async () => {
      const count = sources.length;
      failImport = true;
      await click("#add-source");
      const file = join(temp, "invalid.mmdb");
      await writeFile(file, "invalid data");
      const dom = await send("DOM.getDocument"),
        input = await send("DOM.querySelector", {
          nodeId: dom.root.nodeId,
          selector: '#source-form [name="file"]',
        });
      await send("DOM.setFileInputFiles", {
        nodeId: input.nodeId,
        files: [file],
      });
      await click('#source-form button[type="submit"]');
      await until(
        async () => (await body()).includes("文件格式无法识别"),
        "import rejected",
      );
      assert.equal(sources.length, count);
      assert.equal(config.datasets.length, 1);
      assert.ok(
        received.some(
          (r) =>
            r.body.action === "delete-source" &&
            r.body.source_id.startsWith("source-"),
        ),
      );
      await until(
        async () =>
          !(await evaluate('document.querySelector("#source-close").disabled')),
        "import cleanup complete",
      );
      await click("#source-close");
      failImport = false;
    },
  );
  await click("#refresh-state");
  await until(
    async () =>
      (await evaluate('document.querySelector("#status").textContent')) ===
      "状态已更新",
    "clean final preview state",
  );
  await check("sticky save bar supports explicit discard and observable save", async () => {
    await click('[data-tab="global"]');
    assert.equal(
      await evaluate('getComputedStyle(document.querySelector("#save-bar")).position'),
      "static",
      "clean save bar must remain static so it never obscures rules",
    );
    assert.equal(await evaluate('document.querySelector("#discard").hidden'), true);
    const configPostsBefore = received.filter((r) => r.path.endsWith("/api/ip/config")).length;
    await click('[data-mode="enforce"]');
    assert.equal(
      received.filter((r) => r.path.endsWith("/api/ip/config")).length,
      configPostsBefore,
      "clicking mode button must stage draft instead of silently posting",
    );
    assert.equal(
      await evaluate('getComputedStyle(document.querySelector("#save-bar")).position'),
      "sticky",
      "dirty save bar must become sticky once changes are staged",
    );
    assert.equal(await evaluate('document.querySelector("#discard").hidden'), false);
    await fill('#rule-form [name="type"]', "ip");
    await fill('#rule-form [name="value"]', "203.0.113.88");
    await click("#rule-form button");
    assert.match(
      await evaluate('document.querySelector("#rules").innerText'),
      /203\.0\.113\.88/,
    );
    await click("#discard");
    assert.equal(
      await evaluate('getComputedStyle(document.querySelector("#save-bar")).position'),
      "static",
      "discarding draft must return save bar to static",
    );
    assert.equal(await evaluate('document.querySelector("#discard").hidden'), true);
    assert.equal(await evaluate('document.querySelector("#dirty-badge").hidden'), true);
    assert.equal(
      (await evaluate('document.querySelector("#rules").innerText')).includes("203.0.113.88"),
      false,
    );
    assert.match(
      await evaluate('document.querySelector("[data-mode=observe][aria-pressed=true]").textContent'),
      /观察/,
    );

    await fill('#rule-form [name="type"]', "ip");
    await fill('#rule-form [name="value"]', "203.0.113.9");
    await click("#rule-form button");
    assert.equal(
      await evaluate('document.querySelector("#dirty-badge").hidden'),
      false,
    );
    assert.match(
      await evaluate('document.querySelector("#draft-status").textContent'),
      /未保存/,
    );
    writeDelay = 400;
    await click("#save");
    assert.equal(
      await evaluate('document.querySelector("#save").textContent'),
      "正在保存…",
    );
    assert.equal(
      await evaluate('document.querySelector("#save").getAttribute("aria-busy")'),
      "true",
    );
    assert.match(
      await evaluate('document.querySelector("#status").textContent'),
      /正在保存全局配置/,
    );
    await until(
      () => config.rules.some((rule) => rule.selector.value === "203.0.113.9"),
      "draft rule saved",
    );
    await until(
      async () => await evaluate('!!document.querySelector(".ui-toast")'),
      "save toast",
    );
    await until(
      async () => await evaluate('document.querySelector("#dirty-badge").hidden'),
      "dirty cleared",
    );
    await until(
      async () => !(await evaluate('document.querySelector("#save").disabled')),
      "save settled",
    );
    assert.equal(
      await evaluate('document.querySelector("#save").hasAttribute("aria-busy")'),
      false,
    );
    assert.equal(
      await evaluate('document.querySelector("#save").textContent'),
      "保存配置",
    );
    writeDelay = 0;
  });
  await check(
    "refresh and permission failures explain the next step without losing preset copy",
    async () => {
      const loadPreset = (
        await evaluate('document.querySelector("#load-error-desc").textContent')
      ).trim();
      failState = true;
      await click("#refresh-state");
      await until(async () => await visible("#load-error"), "refresh error shown");
      assert.match(
        await evaluate('document.querySelector("#status").textContent'),
        /网络连接失败/,
      );
      const detail = await evaluate(
        'document.querySelector("#load-error-detail").textContent',
      );
      assert.match(detail, /网络连接失败/);
      assert.match(detail, /上次读取的数据/);
      assert.equal(
        (
          await evaluate(
            'document.querySelector("#load-error-desc").textContent',
          )
        ).trim(),
        loadPreset,
      );
      assert.equal(await visible("#rules"), true);
      failState = false;
      await click("#refresh-state");
      await until(
        async () => !(await visible("#load-error")),
        "refresh recovered",
      );

      const deniedPreset = (
        await evaluate('document.querySelector("#denied-desc").textContent')
      ).trim();
      deniedState = true;
      await click("#refresh-state");
      await until(async () => await visible("#denied-state"), "denied shown");
      assert.equal(
        (
          await evaluate('document.querySelector("#denied-desc").textContent')
        ).trim(),
        deniedPreset,
      );
      assert.match(deniedPreset, /联系管理员/);
      assert.match(
        await evaluate('document.querySelector("#status").textContent'),
        /权限/,
      );
      deniedState = false;
      await click("#refresh-state");
      await until(
        async () => !(await visible("#denied-state")),
        "denied recovered",
      );
    },
  );
  await check("390 rule table keeps match source readable", async () => {
    await send("Emulation.setDeviceMetricsOverride", {
      width: 390,
      height: 1000,
      deviceScaleFactor: 1,
      mobile: false,
    });
    await click('[data-tab="global"]');
    assert.equal(
      await evaluate(
        'getComputedStyle(document.querySelector("#global-rules th.ip-type-col")).display',
      ),
      "none",
    );
    assert.equal(
      await evaluate(
        'getComputedStyle(document.querySelector("#global-rules .ip-rule-type-inline")).display',
      ),
      "block",
    );
    const sourceWidth = await evaluate(
      'Math.round(document.querySelector("#global-rules tbody tr td").getBoundingClientRect().width)',
    );
    assert.ok(sourceWidth >= 110, "match source column is " + sourceWidth + "px");
    assert.equal(await visible("#save-bar"), false, "clean state leaves no fixed toolbar");
    await click('[data-mode="enforce"]');
    const saveStatusWidth = await evaluate(
      'Math.round(document.querySelector("#draft-status").getBoundingClientRect().width)',
    );
    assert.ok(saveStatusWidth >= 200, "#draft-status width at 390px is " + saveStatusWidth + "px");
    await click("#discard");
    for (const width of [768, 390]) {
      await send("Emulation.setDeviceMetricsOverride", {
        width,
        height: 1000,
        deviceScaleFactor: 1,
        mobile: false,
      });
      if (width === 768) {
        const headerAlign = await evaluate(`(() => {
          const head = document.querySelector(".waf-topbar").getBoundingClientRect();
          const copy = document.querySelector(".ui-page-head__copy").getBoundingClientRect();
          return { offset: Math.round(copy.left - head.left), headLeft: Math.round(head.left), copyLeft: Math.round(copy.left) };
        })()`);
        assert.ok(
          headerAlign.offset <= 2,
          `768px page header copy must stay left-aligned (offset=${headerAlign.offset}px)`,
        );
      }
      await click('[data-tab="events"]');
      await until(
        async () =>
          (await evaluate('document.querySelectorAll("#events tr").length')) > 0,
        "events rendered at " + width,
      );
      const metrics = await evaluate(`(() => {
        const wrap = document.querySelector("#ip-tab-events .ui-table-wrap");
        const detailBtn = document.querySelector('#events [data-event-detail="0"]');
        const badge = document.querySelector("#events .ip-event-result-col .ui-badge");
        return {
          wrapOverflow: wrap.scrollWidth - wrap.clientWidth,
          detailRight: Math.round(detailBtn.getBoundingClientRect().right),
          viewportWidth: window.innerWidth,
          badgeHeight: Math.round(badge.getBoundingClientRect().height),
        };
      })()`);
      assert.ok(
        metrics.wrapOverflow <= 1,
        `events table wrap overflow at ${width}px: ${metrics.wrapOverflow}px`,
      );
      assert.ok(
        metrics.detailRight <= metrics.viewportWidth,
        `detail button clipped at ${width}px: right=${metrics.detailRight} > ${metrics.viewportWidth}`,
      );
      assert.ok(
        metrics.badgeHeight <= 32,
        `event outcome badge wrapped vertically at ${width}px: height=${metrics.badgeHeight}px`,
      );
    }
    await send("Emulation.setDeviceMetricsOverride", {
      width: 1440,
      height: 1000,
      deviceScaleFactor: 1,
      mobile: false,
    });
  });
  for (const width of [1440, 768, 390]) {
    await send("Emulation.setDeviceMetricsOverride", {
      width,
      height: 1000,
      deviceScaleFactor: 1,
      mobile: false,
    });
    for (const tab of ["global", "entry", "data", "events"]) {
      await click('[data-tab="' + tab + '"]');
      await delay(120);
      assert.ok(
        await evaluate(
          "document.documentElement.scrollWidth<=window.innerWidth",
        ),
        "no horizontal overflow at " + width + "/" + tab,
      );
      const capture = await send("Page.captureScreenshot", {
        format: "png",
        captureBeyondViewport: true,
      });
      await writeFile(
        join(output, tab + "-" + width + ".png"),
        Buffer.from(capture.data, "base64"),
      );
    }
  }
  assert.equal(errors.length, 0, "browser runtime errors");
  await send("Emulation.setDeviceMetricsOverride", {
    width: 1440,
    height: 1000,
    deviceScaleFactor: 1,
    mobile: false,
  });
  await click('[data-tab="data"]');
  await click("#add-source");
  const importCapture = await send("Page.captureScreenshot", { format: "png" });
  await writeFile(
    join(output, "import-dialog.png"),
    Buffer.from(importCapture.data, "base64"),
  );
  await click("#source-close");
  await writeFile(
    join(output, "report.json"),
    JSON.stringify({ status: "passed", checks, screenshots: 13 }, null, 2),
  );
  console.log(
    "UI verification passed: " + checks.length + " checks, 13 screenshots",
  );
} catch (error) {
  console.error(error);
  process.exitCode = 1;
} finally {
  socket?.close();
  browser?.kill();
  server.close();
  await delay(200);
  await rm(temp, {
    recursive: true,
    force: true,
    maxRetries: 5,
    retryDelay: 200,
  }).catch(() => {});
}
