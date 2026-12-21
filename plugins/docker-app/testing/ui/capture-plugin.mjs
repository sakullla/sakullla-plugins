// Docker app v0.5.0 4-section console scenes over in-memory fixtures.
// The shared runner owns the browser, viewport, and gallery.
import { createServer } from "node:http";
import { readFile } from "node:fs/promises";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { UI_ASSETS, assetContentType } from "./assets.mjs";
import { createOperationsState, handleOperationsRequest } from "./fixtures/operations.mjs";
import { createResourcesState, handleResourcesRequest } from "./fixtures/resources.mjs";
import { createV050State, handleV050Request } from "./fixtures/v050.mjs";
import { agents, engineFor, makeApp, convertDockerRunFixture, detectPortConflictsFixture } from "./fixtures/workspace.mjs";

const moduleRoot = resolve(dirname(fileURLToPath(import.meta.url)), "../../../..");

// The workspace is ready once the status filter and the rows are both rendered
// and the filter has marked its active segment.
const openWorkspace = async (ui) => {
  await ui.waitFor("#primary-nav .primary-nav__tab");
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
    title: "应用列表（卡片视图）",
    run: async (ui) => {
      await openWorkspace(ui);
      await ui.waitFor("#deploy-toggle");
      await ui.waitFor("#app-list .app-card .micro-stat");
    },
  },
  {
    name: "apps-table",
    title: "应用列表（表格视图）",
    run: async (ui) => {
      await openWorkspace(ui);
      await ui.click('#view-mode-switch [data-view-mode="table"]');
      await ui.waitFor("#app-table-body tr");
    },
  },
  {
    name: "topology",
    title: "入口与端口反代拓扑",
    run: async (ui) => {
      await openWorkspace(ui);
      await ui.click('#view-mode-switch [data-view-mode="topology"]');
      await ui.waitFor("#app-topology-wrap .topology-view");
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
    name: "deploy",
    title: "部署应用与向导",
    run: async (ui) => {
      await openWorkspace(ui);
      await ui.waitFor("#deploy-toggle");
      await ui.click("#deploy-toggle");
      await ui.waitFor("#create-form");
      await ui.waitFor("#create-mode-switch");
    },
  },
  {
    name: "resources",
    title: "节点与资源",
    run: async (ui) => {
      await openWorkspace(ui);
      await ui.click("#nav-tab-resources");
      await ui.waitFor("#resources-disk-metrics .ui-metric");
      await ui.waitFor("#resources-panel-images .resources-table tbody tr");
    },
  },
  {
    name: "unmanaged",
    title: "发现未纳管容器",
    run: async (ui) => {
      await openWorkspace(ui);
      await ui.click("#nav-tab-resources");
      await ui.waitFor("#res-tab-unmanaged");
      await ui.click("#res-tab-unmanaged");
      await ui.waitFor("#resources-panel-unmanaged .unmanaged-card");
    },
  },
  {
    name: "automation",
    title: "自动化与定时策略",
    run: async (ui) => {
      await openWorkspace(ui);
      await ui.click("#nav-tab-automation");
      await ui.waitFor("#backup-tab-schedules");
      await ui.click("#backup-tab-schedules");
      await ui.waitFor("#schedule-backup-default-form");
    },
  },
  {
    name: "notifications",
    title: "通知告警渠道",
    run: async (ui) => {
      await openWorkspace(ui);
      await ui.click("#nav-tab-automation");
      await ui.waitFor("#backup-tab-notifications");
      await ui.click("#backup-tab-notifications");
      await ui.waitFor("#notify-add-channel");
      await ui.waitFor("#notify-channel-list .notify-channel-card");
    },
  },
  {
    name: "activity",
    title: "活动与后台任务",
    run: async (ui) => {
      await openWorkspace(ui);
      await ui.evaluate('fetch("/__capture/seed-task", { method: "POST" }).then((r) => r.json())');
      await ui.click("#nav-tab-activity");
      await ui.waitFor("#activity-search");
      await ui.waitFor("#activity-active-list .activity-active-card");
      await ui.waitFor("#activity-history-body tr");
    },
  },
  {
    name: "detail",
    title: "应用概览与单服务控制",
    run: async (ui) => {
      await openDetail(ui, "overview");
      await ui.waitFor("#detail-overview .overview-service-lifecycle");
    },
  },
  {
    name: "inspect",
    title: "脱敏容器详情",
    run: async (ui) => {
      await openDetail(ui, "overview");
      await ui.waitFor('#detail-overview [data-service-inspect="web"]');
      await ui.click('#detail-overview [data-service-inspect="web"]');
      await ui.waitFor("#inspect-dialog[open]");
      await ui.waitFor("#inspect-body .inspect-container-card");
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
    title: "服务日志诊断",
    run: async (ui) => {
      await openDetail(ui, "logs");
      await ui.waitFor("#logs-service");
      await ui.waitFor("#logs-view .log-line");
    },
  },
];

export async function startPreview({ root = moduleRoot } = {}) {
  const assets = new URL("../../assets/ui/", import.meta.url);
  const operations = createOperationsState();
  const resources = createResourcesState();
  const v050 = createV050State();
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
      if (url.pathname === "/__capture/seed-task" && request.method === "POST") {
        v050.holdTasks = true;
        if (!v050.activeTasks.length) {
          v050.createTask({
            kind: "backup.run",
            source: "manual",
            app_id: "alpha",
            agent_id: "node-a",
            summary: "备份 alpha 到 primary-s3",
            stage: "uploading",
            progress: 64,
            cancelable: true,
          });
        }
        return json({ accepted: true });
      }
      if (url.pathname === "/" || url.pathname === "/index.html") {
        operations.reset();
        operations.apps[0].meta = {
          app_id: "alpha",
          display_name: "Alpha Gateway",
          group: "web",
          tags: ["prod", "edge"],
          note: "Primary web stack",
          pinned: true,
        };
        operations.apps.push(makeApp("bravo", "node-b", {
          services: ["web"],
          service_images: [{ name: "web", image: "nginx:1.27", tag: "1.27", runtime_state: "running", health: "healthy", runtime_text: "Up 3 hours (healthy)" }],
          runtime_probe: "ok",
          runtime_summary: "1/1 服务运行中",
          meta: { app_id: "bravo", group: "media", tags: ["stream"] },
        }));
        resources.reset();
        resources.logs.db = "2026-12-07T09:00:00Z database system is ready to accept connections\n";
        v050.reset();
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
      if (await handleV050Request({ url, request, response, json, state: v050, apps: operations.apps, record })) return;
      if (/\/(files|files\/download|logs|http-rule|http-rule-delete)$/.test(url.pathname) && await handleResourcesRequest({ url, request, response, json, state: resources, record })) return;
      if (await handleOperationsRequest({ url, request, json, state: operations, record, v050 })) return;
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
