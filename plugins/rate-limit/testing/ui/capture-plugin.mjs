// Rate-Limit Security Console deterministic preview fixture and capture scenes.
// The shared runner owns the browser, viewport, themes, and gallery.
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

const agents = [
  { id: "edge-hk", name: "edge-hk", online: true, status: "online" },
  { id: "edge-tyo", name: "edge-tyo", online: true, status: "online" },
];

const entries = [
  {
    entry: { node_id: "edge-hk", kind: "http", id: "rule-http-api", token: "tok-http-1" },
    desired: { version: { revision: 3, instance_version: 2 }, settings: { default_mode: "enforce" } },
    node: { phase: "applied", generation: "gen-03" },
  },
  {
    entry: { node_id: "edge-hk", kind: "http", id: "rule-http-media", token: "tok-http-2" },
    desired: { version: { revision: 3, instance_version: 2 }, settings: { entry_mode: "observe" } },
    node: { phase: "applied", generation: "gen-03" },
  },
  {
    entry: { node_id: "edge-tyo", kind: "l4", id: "rule-l4-relay", token: "tok-l4-1" },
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
  {
    code: "rate_limit.observed",
    action: "observe",
    disposition: "observe",
    reason: "http_global_bucket_threshold",
    site: "media.example.test",
    path: "/stream/chunk-04.ts",
    rule_id: "rule-http-media",
    agent_id: "edge-hk",
    created_at: "2026-10-17T08:09:30Z",
    digest: "a9b8c7d6e5f43210",
    context: {
      instance_id: "rl-inst-1",
      entry_id: "rule-http-media",
      node_id: "edge-hk",
      generation: "gen-03",
      source_address: "203.0.113.17",
      mode: "observe",
      reason: "rate_limited",
    },
  },
];

export const id = "rate-limit";
export const themeMode = "host";

export const scenes = [
  {
    name: "overview",
    title: "概览与预设",
    run: async (ui) => {
      await ui.waitFor('#rl-app[data-ready="true"]');
      await ui.waitFor("#view-overview #preset-grid .rl-preset-card");
      await ui.waitFor("#overview-summary-body tr");
    },
  },
  {
    name: "limits",
    title: "限流参数",
    run: async (ui) => {
      await ui.waitFor('#rl-app[data-ready="true"]');
      await ui.click("#tab-limits");
      await ui.waitFor("#view-limits #http-source-rate");
      await ui.waitFor("#http-global-rate");
      await ui.waitFor("#l4-source-rate");
    },
  },
  {
    name: "diagnostics",
    title: "入口与诊断",
    run: async (ui) => {
      await ui.waitFor('#rl-app[data-ready="true"]');
      await ui.click("#tab-diagnostics");
      await ui.waitFor("#entries-body tr");
      await ui.waitFor("#events-body tr");
    },
  },
  {
    name: "diagnostics-empty",
    title: "空诊断状态",
    run: async (ui) => {
      await ui.waitFor('#rl-app[data-ready="true"]');
      await ui.click("#tab-diagnostics");
      await ui.waitFor("#entries-body tr");
      await ui.fill("#entry-search", "no-matching-entry");
      await ui.fill("#event-search", "no-matching-event");
      await ui.waitFor("#entries-empty");
      await ui.waitFor("#events-empty");
    },
  },
];

export async function startPreview({ root = moduleRoot } = {}) {
  const staticRoot = join(root, "plugins/rate-limit/assets/ui");
  let currentConfig = defaultConfig();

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
      if (url.pathname === "/panel-api/agents") {
        return json(200, { agents });
      }
      if (url.pathname === "/api/state") {
        const includeEntries = url.searchParams.get("include_entries") !== "false";
        const includeEvents = url.searchParams.get("include_events") !== "false";
        const includePolicy = url.searchParams.get("include_policy") !== "false";
        const agentId = (url.searchParams.get("agent_id") || "").trim();
        const disposition = (url.searchParams.get("disposition") || "").trim().toLowerCase();

        const filteredEvents = events.filter((ev) => {
          if (agentId && ev.agent_id !== agentId) return false;
          if (disposition && String(ev.disposition || "").toLowerCase() !== disposition) return false;
          return true;
        });

        return json(200, {
          ready: true,
          config: currentConfig,
          presets,
          policy: includePolicy
            ? {
                instance_id: "rl-inst-1",
                stage: { kind: "rate" },
                desired: { version: { revision: 3, instance_version: 2 }, settings: { default_mode: "enforce" } },
              }
            : undefined,
          entries: includeEntries ? entries : [],
          entries_available: includeEntries,
          events: includeEvents && agentId ? filteredEvents : [],
          events_available: includeEvents && Boolean(agentId),
          issues: [],
          access: { can_read: true, can_write: true },
        });
      }
      if (url.pathname === "/api/config" && request.method === "POST") {
        let raw = "";
        for await (const chunk of request) raw += chunk;
        currentConfig = JSON.parse(raw || "{}");
        return json(200, {
          ready: true,
          config: currentConfig,
          presets,
          entries: [],
          events: [],
          issues: [],
          access: { can_read: true, can_write: true },
        });
      }
      if (url.pathname === "/api/reset" && request.method === "POST") {
        currentConfig = defaultConfig();
        return json(200, {
          ready: true,
          config: currentConfig,
          presets,
          entries: [],
          events: [],
          issues: [],
          access: { can_read: true, can_write: true },
        });
      }

      const relative = url.pathname === "/" ? "index.html" : decodeURIComponent(url.pathname.slice(1));
      const file = normalize(join(staticRoot, relative));
      if (!file.startsWith(staticRoot + sep) && file !== staticRoot) {
        return json(403, { error: "forbidden" });
      }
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
    url: `http://127.0.0.1:${server.address().port}/?agent_id=edge-hk`,
    close: async () => {
      server.closeAllConnections?.();
      await new Promise((resolveClose) => server.close(resolveClose));
    },
  };
}
