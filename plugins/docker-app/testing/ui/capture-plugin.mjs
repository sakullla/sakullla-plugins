// Docker app inventory and detail sections over the existing in-memory fixtures.
// The shared runner owns the browser, viewport, and gallery.
import { createServer } from "node:http";
import { readFile } from "node:fs/promises";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { UI_ASSETS, assetContentType } from "./assets.mjs";
import { createOperationsState, handleOperationsRequest } from "./fixtures/operations.mjs";
import { createResourcesState, handleResourcesRequest } from "./fixtures/resources.mjs";
import { agents, engineFor, makeApp, convertDockerRunFixture, detectPortConflictsFixture } from "./fixtures/workspace.mjs";

const moduleRoot = resolve(dirname(fileURLToPath(import.meta.url)), "../../../..");

// The workspace is ready once the status filter and the rows are both rendered
// and the filter has marked its active segment. These fixtures always carry
// applications, so the filter is visible here; an empty node would need its
// own scene instead of reusing this helper.
const openWorkspace = async (ui) => {
  await ui.waitFor("#app-list .app-card");
  await ui.waitFor("#inventory-chips .inventory-chip");
  await ui.waitFor('#inventory-chips .inventory-chip[aria-pressed="true"]');
};

const openDetail = async (ui, section) => {
  await openWorkspace(ui);
  await ui.click("#app-list .app-card");
  await ui.waitFor("#detail-overview .overview-facts");
  if (section && section !== "overview") await ui.click(`#detail-nav [data-section="${section}"]`);
};

export const id = "docker-app";

export const scenes = [
  {
    name: "apps",
    title: "应用列表",
    run: async (ui) => {
      await openWorkspace(ui);
      await ui.waitFor("#deploy-toggle");
    },
  },
  {
    name: "fleet",
    title: "全部节点总览",
    run: async (ui) => {
      await openWorkspace(ui);
      await ui.click(".agent-search-select__trigger");
      await ui.waitFor('.agent-search-select__option[data-agent-id="__all__"]');
      await ui.click('.agent-search-select__option[data-agent-id="__all__"]');
      await ui.waitFor("#fleet-summary .ui-metric-grid");
      await ui.waitFor("#app-list .app-card .app-card-node");
    },
  },
  {
    name: "disk-cleanup",
    title: "磁盘清理",
    run: async (ui) => {
      await openWorkspace(ui);
      await ui.waitFor("#disk-cleanup");
      await ui.click("#disk-cleanup");
      await ui.waitFor("#disk-cleanup-dialog[open]");
      await ui.waitFor("#disk-cleanup-metrics .ui-metric");
    },
  },
  {
    name: "deploy",
    title: "部署应用",
    run: async (ui) => {
      await openWorkspace(ui);
      await ui.waitFor("#deploy-toggle");
      await ui.click("#deploy-toggle");
      await ui.waitFor("#create-form");
    },
  },
  {
    name: "backup-center",
    title: "备份中心",
    run: async (ui) => {
      await openWorkspace(ui);
      await ui.waitFor("#backup-center-toggle");
      await ui.click("#backup-center-toggle");
      await ui.waitFor("#backup-center-view");
      await ui.waitFor("#backup-center-snapshots .backup-list tbody tr");
    },
  },
  {
    name: "backup-repos",
    title: "S3 仓库",
    run: async (ui) => {
      await openWorkspace(ui);
      await ui.waitFor("#backup-center-toggle");
      await ui.click("#backup-center-toggle");
      await ui.waitFor("#backup-tab-repos");
      await ui.click("#backup-tab-repos");
      await ui.waitFor("#backup-center-repos .backup-repo-card");
    },
  },
  {
    name: "detail",
    title: "应用概览",
    run: async (ui) => {
      await openDetail(ui, "overview");
    },
  },
  {
    name: "compose",
    title: "Compose",
    run: async (ui) => {
      await openDetail(ui, "compose");
      await ui.waitFor("#compose-form textarea");
    },
  },
  {
    name: "files",
    title: "工作区文件",
    run: async (ui) => {
      await openDetail(ui, "files");
      await ui.waitFor("#files-mounts .files-mount-chip");
      await ui.waitFor("#files-list li");
    },
  },
  {
    name: "logs",
    title: "服务日志",
    run: async (ui) => {
      await openDetail(ui, "logs");
      await ui.waitFor("#logs-view .log-line");
    },
  },
  {
    name: "http",
    title: "HTTP 入口",
    run: async (ui) => {
      await openDetail(ui, "http");
      await ui.waitFor("#detail-http .http-rule-main");
    },
  },
  {
    name: "backup",
    title: "备份",
    run: async (ui) => {
      await openDetail(ui, "backup");
      await ui.waitFor("#backup-scope-card");
      await ui.waitFor("#backup-run-form");
      await ui.waitFor(".backup-list tbody tr");
    },
  },
];

export async function startPreview({ root = moduleRoot } = {}) {
  const assets = new URL("../../assets/ui/", import.meta.url);
  const operations = createOperationsState();
  const resources = createResourcesState();
  const server = createServer(async (request, response) => {
    const json = (value, status = 200) => {
      response.writeHead(status, { "Content-Type": "application/json; charset=utf-8", "Cache-Control": "no-store" });
      response.end(JSON.stringify(value));
    };
    try {
      const url = new URL(request.url, "http://127.0.0.1");
      if (url.pathname === "/favicon.ico") {
        response.writeHead(204);
        return response.end();
      }
      if (url.pathname === "/" || url.pathname === "/index.html") {
        operations.reset();
        operations.apps.push(makeApp("bravo", "node-b", {
          services: ["web"],
          service_images: [{ name: "web", image: "nginx:1.27", tag: "1.27", runtime_state: "running", health: "healthy", runtime_text: "Up 3 hours (healthy)" }],
          runtime_probe: "ok",
          runtime_summary: "1/1 服务运行中",
        }));
        resources.reset();
        resources.logs.db = "2026-12-07T09:00:00Z database system is ready to accept connections\n";
      }
      if (url.pathname === "/panel-api/agents") return json({ agents });
      if (url.pathname === "/panel-api/plugins/docker-app") return json({ instances: [{ targets: ["node-a", "node-b"] }] });
      if (url.pathname === "/api/engine") return json({ engine: engineFor(url.searchParams.get("agent_id")) });
      if (url.pathname === "/api/compose/convert-run" && request.method === "POST") {
        let raw = "";
        for await (const chunk of request) raw += chunk;
        const body = raw ? JSON.parse(raw) : {};
        const converted = convertDockerRunFixture(body.command);
        return converted.error ? json({ error: converted.error }, 422) : json(converted);
      }
      if (url.pathname === "/api/apps/preview" && request.method === "POST") {
        let raw = "";
        for await (const chunk of request) raw += chunk;
        const body = raw ? JSON.parse(raw) : {};
        if (body.compose && !body.compose.includes("services:")) {
          return json({ error: "Compose YAML 无效，请检查服务配置。", yaml_error: { line: 1, column: 1, message: "缺少 services 字段" } }, 422);
        }
        const port_conflicts = detectPortConflictsFixture(body.compose, body.agent_id, body.id, operations.apps);
        return json({ preview: { digest: "capture-preview", items: [] }, port_conflicts });
      }
      resources.apps = operations.apps;
      const record = {};
      if (/\/(files|files\/download|logs|http-rule|http-rule-delete)$/.test(url.pathname) && await handleResourcesRequest({ url, request, response, json, state: resources, record })) return;
      if (await handleOperationsRequest({ url, request, json, state: operations, record })) return;
      const name = url.pathname === "/" ? "index.html" : decodeURIComponent(url.pathname.slice(1));
      if (!UI_ASSETS.includes(name) || request.method !== "GET") return json({ error: "Not found" }, 404);
      const body = await readFile(new URL(name, assets));
      response.writeHead(200, { "Content-Type": assetContentType(name), "Cache-Control": "no-store" });
      response.end(body);
    } catch (error) {
      json({ error: error.message }, 500);
    }
  });
  await new Promise((resolveListen) => server.listen(0, "127.0.0.1", resolveListen));
  return {
    url: `http://127.0.0.1:${server.address().port}/?agent_id=node-a`,
    close: async () => {
      server.closeAllConnections?.();
      await new Promise((resolveClose) => server.close(resolveClose));
    },
  };
}
