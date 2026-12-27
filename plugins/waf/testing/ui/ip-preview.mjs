const digest = "sha256:" + "a".repeat(64);

const provinces = [
  { name: "北京市", classification: "cn-11" },
  { name: "广东省", classification: "cn-44" },
  { name: "广西壮族自治区", classification: "cn-45" },
];

const config = {
  schema: "sakullla.ip-policy/v1",
  default_action: "deny",
  datasets: [
    {
      id: "geo",
      source_id: "province-source",
      name: "中国省份",
      classifications: [
        { id: "beijing", kind: "region", name: "cn-11" },
        { id: "guangdong", kind: "region", name: "cn-44" },
        { id: "guangxi", kind: "region", name: "cn-45" },
      ],
    },
  ],
  province_whitelist: [{ dataset_id: "geo", classification_id: "beijing" }],
  rules: [
    { id: "rule-lab", action: "deny", selector: { type: "cidr", value: "192.0.2.0/24" } },
    { id: "rule-beijing", action: "allow", selector: { type: "classification", dataset_id: "geo", classification_id: "beijing" } },
  ],
};

const entries = [
  { entry: { node_id: "edge", kind: "http-rule", id: "1", token: "entry-token-000000000001" } },
  { entry: { node_id: "edge", kind: "tcp-rule", id: "2", token: "entry-token-000000000002" } },
  { entry: { node_id: "node-b", kind: "udp-rule", id: "3", token: "entry-token-000000000003" } },
];

const entryRules = [
  { id: "entry-rule-1", action: "deny", selector: { type: "ip", value: "198.51.100.8" } },
];

const version = {
  index_bytes: 1048576,
  digest,
  revision: "2026 年 10 月",
  source_id: "province-source",
  license_url: "https://example.test/license",
  coverage: { ipv4: "full", ipv6: "partial" },
};

const sources = [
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

const policy = {
  desired: {
    settings: { default_mode: "observe" },
    version: { revision: 7, instance_version: 2 },
  },
};

const flagEnabled = (params, key) => {
  const raw = (params.get(key) || "").trim().toLowerCase();
  return raw === "" || (raw !== "false" && raw !== "0");
};

const stateFor = (url) => {
  const token = url.searchParams.get("entry_token");
  const node = url.searchParams.get("node_id") || "edge";
  const includeEntries = flagEnabled(url.searchParams, "include_entries");
  const includeDatasets = flagEnabled(url.searchParams, "include_datasets");
  const includeEvents = flagEnabled(url.searchParams, "include_events");
  const selected = token ? entries.find((item) => item.entry.token === token) : undefined;
  return {
    ready: true,
    config,
    policy,
    access: { can_read: true, can_write: true },
    entries: includeEntries ? entries : [],
    entry: selected
      ? {
          desired: { ...policy.desired, settings: { default_mode: "observe", entry_mode: "enforce" } },
          entry: selected.entry,
          node: { phase: "active", applied: { settings: { default_mode: "observe", entry_mode: "enforce" }, version: { revision: 7 } }, generation: "trusted-generation" },
        }
      : undefined,
    entry_overlay: selected
      ? { schema: "sakullla.ip-policy-overlay/v1", rules: entryRules }
      : undefined,
    provinces,
    issues: [],
    events: includeEvents
      ? [0, 1, 2, 3].map((index) => ({
          code: "ip.rule_match",
          disposition: index % 2 === 0 ? "deny" : "observe",
          reason: "rule_matched",
          created_at: `2026-10-17T0${index}:15:00Z`,
          path: index % 2 === 0 ? "/api/v1/login" : "/media/stream",
          context: { node_id: node, entry_id: "1", source_address: `192.0.2.${index + 8}`, rule_id: index % 2 === 0 ? "rule-lab" : "entry-rule-1" },
        }))
      : [],
    datasets: includeDatasets
      ? config.datasets.map((definition) => ({
          definition,
          versions: [version],
          status: { phase: "active", applied: digest },
          classifications: [],
        }))
      : [],
    bindings: includeDatasets
      ? config.datasets.map((definition) => ({
          source_id: definition.source_id,
          desired: { spec: { version_digest: digest } },
        }))
      : [],
  };
};

export const ipScenes = [
  {
    name: "ip-global",
    title: "全局策略",
    run: async (ui) => {
      await ui.waitFor('#waf-app[data-ready="true"] #tab-ip');
      await ui.click("#tab-ip");
      await ui.waitFor('#workspace[data-ready="true"]');
      await ui.waitFor('#ip-tab-global[data-ready="true"]');
      await ui.waitFor("#rules tr");
      await ui.waitFor("#provinces label");
      await ui.waitFor("#default-action");
    },
  },
  {
    name: "ip-entry",
    title: "入口策略",
    run: async (ui) => {
      await ui.waitFor('#waf-app[data-ready="true"] #tab-ip');
      await ui.click("#tab-ip");
      await ui.waitFor('#workspace[data-ready="true"]');
      await ui.click('[data-tab="entry"]');
      await ui.waitFor('#ip-tab-entry[data-ready="true"]');
      await ui.waitFor("#entry-select");
      await ui.evaluate(`(async () => {
        const end = Date.now() + 8000;
        const ready = () => document.querySelector('#entry-select option[value="entry-token-000000000001"]');
        while (Date.now() < end) {
          if (ready()) return;
          await new Promise((resolve) => setTimeout(resolve, 40));
        }
        throw new Error("entry option did not appear");
      })()`);
      await ui.fill("#entry-select", "entry-token-000000000001");
      await ui.waitFor('#entry-controls[data-entry-ready="true"][data-entry-token="entry-token-000000000001"]');
      await ui.waitFor("#entry-rules tr");
    },
  },
  {
    name: "ip-data",
    title: "数据源",
    run: async (ui) => {
      await ui.waitFor('#waf-app[data-ready="true"] #tab-ip');
      await ui.click("#tab-ip");
      await ui.waitFor('#workspace[data-ready="true"]');
      await ui.click('[data-tab="data"]');
      await ui.waitFor('#ip-tab-data[data-ready="true"]');
      await ui.waitFor("#source-select");
      await ui.evaluate(`(async () => {
        const end = Date.now() + 8000;
        while (Date.now() < end) {
          if (document.querySelector('#source-select option[value="province-source"]')) return;
          await new Promise((resolve) => setTimeout(resolve, 40));
        }
        throw new Error("source option did not appear");
      })()`);
      await ui.evaluate(`(() => {
        const select = document.querySelector("#source-select");
        select.value = "province-source";
        select.dispatchEvent(new Event("input", { bubbles: true }));
        select.dispatchEvent(new Event("change", { bubbles: true }));
      })()`);
      await ui.waitFor('#catalog-classes[data-catalog-ready="true"] label');
      await ui.waitFor("#datasets .dataset-card");
      await ui.evaluate(`document.querySelector("#tab-data-tab")?.focus()`);
    },
  },
  {
    name: "ip-events",
    title: "诊断事件",
    run: async (ui) => {
      await ui.waitFor('#waf-app[data-ready="true"] #tab-ip');
      await ui.click("#tab-ip");
      await ui.waitFor('#workspace[data-ready="true"]');
      await ui.click('[data-tab="events"]');
      await ui.waitFor('#ip-tab-events[data-ready="true"]');
      await ui.waitFor("#events tr");
    },
  },
];

export function ipPreview(url, json) {
  const send = (code, data) => { json(code, data); return true; };
      if (/^\/panel-api\/agents\/[^/]+\/rules$/.test(url.pathname)) {
        return send(200, { rules: [{ id: 1, frontend_url: "https://media.example.test" }] });
      }
      if (url.pathname === "/api/ip/state") return send(200, stateFor(url));
      if (url.pathname === "/panel-api/datasets") return send(200, { sources });
      if (url.pathname.endsWith("/catalog")) {
        if (!url.searchParams.get("version_digest")) return send(200, { versions: [version] });
        return send(200, {
          classifications: provinces.map((province) => ({
            classification: { kind: "region", name: province.classification },
            display_name: province.name,
            coverage: { ipv4: "full", ipv6: province.classification === "cn-11" ? "none" : "partial" },
          })),
          next_cursor: "",
        });
      }
  return false;
}
