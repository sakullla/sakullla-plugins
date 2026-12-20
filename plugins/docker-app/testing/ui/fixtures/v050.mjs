// Shared in-memory v0.5.0 mock fixtures for preview.mjs, capture-plugin.mjs,
// and Chromium browser suites (run.mjs). Synthetic data only — never host acceptance.
import { makeDiskUsage } from "./workspace.mjs";

const FIXED_TIME = "2026-10-22T08:10:00Z";

const seedNodeResources = (agentID) => ({
  agent_id: agentID,
  supported: true,
  details_supported: true,
  observed_at: FIXED_TIME,
  stale: false,
  refreshing: false,
  disk_usage: makeDiskUsage(),
  images: [
    {
      id: "sha256:111111111111aaaa",
      repository: "nginx",
      tag: "1.27",
      ref: "nginx:1.27",
      size: "187MB",
      size_bytes: 187 * 1024 * 1024,
      created_since: "2 weeks ago",
      in_use: true,
      dangling: false,
    },
    {
      id: "sha256:222222222222bbbb",
      repository: "postgres",
      tag: "16",
      ref: "postgres:16",
      size: "432MB",
      size_bytes: 432 * 1024 * 1024,
      created_since: "3 weeks ago",
      in_use: true,
      dangling: false,
    },
    {
      id: "sha256:333333333333cccc",
      repository: "alpine",
      tag: "3.19",
      ref: "alpine:3.19",
      size: "7.8MB",
      size_bytes: 7800000,
      created_since: "1 month ago",
      in_use: false,
      dangling: false,
    },
    {
      id: "sha256:444444444444dddd",
      repository: "<none>",
      tag: "<none>",
      ref: "sha256:444444444444dddd",
      size: "64MB",
      size_bytes: 64 * 1024 * 1024,
      created_since: "5 days ago",
      in_use: false,
      dangling: true,
    },
  ],
  volumes: [
    {
      name: "alpha_pgdata",
      driver: "local",
      scope: "local",
      managed_app: "alpha",
      in_use: true,
    },
    {
      name: "orphan_cache",
      driver: "local",
      scope: "local",
      managed_app: "",
      in_use: false,
    },
  ],
  networks: [
    {
      id: "net111111111aaa",
      name: "alpha_default",
      driver: "bridge",
      scope: "local",
      internal: false,
      ipv6: false,
      managed_app: "alpha",
    },
    {
      id: "net222222222bbb",
      name: "bridge",
      driver: "bridge",
      scope: "local",
      internal: false,
      ipv6: false,
      managed_app: "",
    },
  ],
});

const seedUnmanaged = (agentID) => ({
  agent_id: agentID,
  supported: true,
  observed_at: FIXED_TIME,
  stale: false,
  groups: [
    {
      key: "compose:legacy-blog",
      name: "legacy-blog",
      kind: "compose",
      suggested_app_id: "legacy-blog",
      total_count: 1,
      running_count: 1,
      published_ports: [8085],
      images: ["ghost:5-alpine"],
      containers: [
        {
          id: "abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890",
          short_id: "abcdef123456",
          name: "legacy-blog-web-1",
          image: "ghost:5-alpine",
          state: "running",
        },
      ],
    },
    {
      key: "standalone:standalone-redis",
      name: "standalone-redis",
      kind: "standalone",
      suggested_app_id: "standalone-redis",
      total_count: 1,
      running_count: 1,
      published_ports: [6379],
      images: ["redis:7.4-alpine"],
      containers: [
        {
          id: "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
          short_id: "1234567890ab",
          name: "standalone-redis",
          image: "redis:7.4-alpine",
          state: "running",
        },
      ],
    },
  ],
});

const seedSchedules = () => ({
  backup_default: {
    enabled: true,
    cron: "0 3 * * *",
    repository_id: "primary-s3",
    keep_last: 7,
    max_age_days: 30,
    stop_for_consistency: false,
  },
  backup_apps: {},
  backup_last_runs: {
    alpha: {
      last_run_at: FIXED_TIME,
      last_status: "succeeded",
      last_error: "",
    },
  },
  auto_update: {
    enabled: true,
    interval_hours: 6,
    delay_hours: 24,
    window_start: "02:00",
    window_end: "05:00",
    backup_before_update: true,
    last_check_at: FIXED_TIME,
  },
  auto_update_apps: {},
});

const seedActivities = () => [
  {
    id: "act-deploy-alpha",
    kind: "app.deploy",
    source: "manual",
    status: "succeeded",
    stage: "completed",
    progress: 100,
    app_id: "alpha",
    agent_id: "node-a",
    summary: "部署应用 alpha 完成",
    started_at: "2026-10-22T07:55:00Z",
    updated_at: "2026-10-22T07:55:12Z",
    finished_at: "2026-10-22T07:55:12Z",
    duration_ms: 12000,
  },
  {
    id: "act-sched-backup",
    kind: "scheduled.backup",
    source: "schedule",
    status: "succeeded",
    stage: "completed",
    progress: 100,
    app_id: "alpha",
    agent_id: "node-a",
    summary: "定时备份应用 alpha 完成",
    started_at: "2026-10-22T03:00:00Z",
    updated_at: "2026-10-22T03:00:18Z",
    finished_at: "2026-10-22T03:00:18Z",
    duration_ms: 18400,
  },
  {
    id: "act-auto-update-skip",
    kind: "auto.update",
    source: "schedule",
    status: "skipped",
    stage: "skipped",
    progress: 0,
    app_id: "alpha",
    agent_id: "node-a",
    summary: "自动更新 alpha 已跳过（新镜像发布延迟保护 24 小时）",
    started_at: "2026-10-22T02:15:00Z",
    updated_at: "2026-10-22T02:15:03Z",
    finished_at: "2026-10-22T02:15:03Z",
    duration_ms: 3100,
  },
];

const seedTemplates = () => [
  {
    id: "starter-caddy",
    name: "Caddy HTTPS Proxy",
    description: "Reverse proxy with env placeholders",
    category: "web",
    compose: 'services:\n  caddy:\n    image: caddy:2-alpine\n    ports:\n      - "8088:80"\n    environment:\n      - CADDY_ADMIN_TOKEN=${CADDY_ADMIN_TOKEN}\n',
    env_keys: ["CADDY_ADMIN_TOKEN"],
    updated_at: FIXED_TIME,
  },
];

const readJSONBody = async (request) => {
  let raw = "";
  for await (const chunk of request) raw += chunk;
  return raw ? JSON.parse(raw) : {};
};

const buildStatsForApps = (agentID, apps, state) => {
  const agentApps = (apps || []).filter((a) => !agentID || a.agent_id === agentID);
  const byAgent = {};
  const agents = agentID ? [agentID] : [...new Set(agentApps.map((a) => a.agent_id).filter(Boolean))];
  for (const aid of agents) {
    if (state.statsSupported === false) {
      byAgent[aid] = { agent_id: aid, available: false, supported: false, unsupported_reason: "legacy_agent", apps: {} };
      continue;
    }
    const appMap = {};
    const list = agentApps.filter((a) => a.agent_id === aid);
    list.forEach((app, idx) => {
      if (app.status === "已停止") return;
      const svcs = (app.services && app.services.length ? app.services : ["web"]).map((svc, sIdx) => ({
        service: svc,
        available: true,
        cpu_percent: Number((2.4 + idx * 3.1 + sIdx * 1.7).toFixed(1)),
        mem_usage: `${48 + idx * 32 + sIdx * 24} MiB`,
        mem_usage_bytes: (48 + idx * 32 + sIdx * 24) * 1024 * 1024,
        mem_limit_bytes: 512 * 1024 * 1024,
        mem_percent: Number((((48 + idx * 32 + sIdx * 24) / 512) * 100).toFixed(1)),
        net_io: "12.4MB / 4.2MB",
        block_io: "1.8MB / 0B",
        pids: 6 + sIdx * 3,
      }));
      appMap[app.id] = { app_id: app.id, services: svcs };
    });
    byAgent[aid] = {
      agent_id: aid,
      available: true,
      supported: true,
      observed_at: FIXED_TIME,
      stale: Boolean(state.statsStale),
      apps: appMap,
    };
  }
  return byAgent;
};

export function createV050State() {
  const state = {
    reset() {
      Object.assign(this, {
        calls: [],
        statsCalls: [],
        statsSupported: true,
        statsError: false,
        statsStale: false,
        serviceActionSupported: true,
        serviceActionError: "",
        inspectSupported: true,
        inspectError: "",
        resourcesDetailsSupported: true,
        resourcesError: false,
        unmanagedSupported: true,
        unmanagedError: false,
        nodeResourcesByAgent: {
          "node-a": seedNodeResources("node-a"),
          "node-b": seedNodeResources("node-b"),
        },
        unmanagedByAgent: {
          "node-a": seedUnmanaged("node-a"),
          "node-b": { agent_id: "node-b", supported: true, observed_at: FIXED_TIME, stale: false, groups: [] },
        },
        schedules: seedSchedules(),
        templates: seedTemplates(),
        appMeta: {},
        activeTasks: [],
        activities: seedActivities(),
        taskSeq: 0,
        asyncBatch: false,
        holdTasks: false,
        autoCompleteTasksOnPoll: 1,
        taskPollCounts: new Map(),
      });
    },
    createTask(spec) {
      const id = `task-${++this.taskSeq}`;
      const now = new Date().toISOString();
      const task = {
        id,
        kind: spec.kind || "apps.batch",
        source: spec.source || "manual",
        status: "running",
        stage: spec.stage || "running",
        progress: spec.progress ?? 25,
        app_id: spec.app_id || "",
        agent_id: spec.agent_id || "",
        summary: spec.summary || "Background task",
        log_tail: spec.log_tail || "",
        cancelable: spec.cancelable !== false,
        started_at: now,
        updated_at: now,
        items: spec.items || [],
        _onComplete: spec.onComplete || null,
      };
      this.activeTasks.unshift(task);
      this.taskPollCounts.set(id, 0);
      return { ...task, _onComplete: undefined };
    },
    finishTask(id, status = "succeeded", error = "") {
      const idx = this.activeTasks.findIndex((t) => t.id === id);
      if (idx < 0) return;
      const [task] = this.activeTasks.splice(idx, 1);
      const done = {
        ...task,
        status,
        stage: status === "succeeded" ? "completed" : status,
        progress: status === "succeeded" ? 100 : (task.progress || 0),
        error: error || "",
        cancelable: false,
        updated_at: new Date().toISOString(),
        finished_at: new Date().toISOString(),
        duration_ms: 1400,
      };
      delete done._onComplete;
      delete done._failError;
      this.activities.unshift(done);
      this.taskPollCounts.delete(id);
    },
    advanceTasks() {
      if (this.holdTasks) return;
      const stillActive = [];
      for (const task of this.activeTasks) {
        const polls = (this.taskPollCounts.get(task.id) || 0) + 1;
        this.taskPollCounts.set(task.id, polls);
        if (polls >= (this.autoCompleteTasksOnPoll || 1)) {
          const done = {
            ...task,
            status: task._failError ? "failed" : "succeeded",
            stage: task._failError ? "failed" : "completed",
            progress: task._failError ? task.progress : 100,
            error: task._failError || "",
            updated_at: new Date().toISOString(),
            finished_at: new Date().toISOString(),
            duration_ms: 1400,
          };
          if (typeof task._onComplete === "function") {
            try { task._onComplete(done); } catch { /* ignore */ }
          }
          delete done._onComplete;
          delete done._failError;
          this.activities.unshift(done);
          this.taskPollCounts.delete(task.id);
        } else {
          task.progress = Math.min(85, (task.progress || 25) + 30);
          task.updated_at = new Date().toISOString();
          stillActive.push(task);
        }
      }
      this.activeTasks = stillActive;
    },
  };
  state.reset();
  return state;
}

const stripPrivateTask = (t) => {
  const { _onComplete, _failError, ...pub } = t;
  return pub;
};

export async function handleV050Request({ url, request, json, state, apps, record }) {
  const path = url.pathname;
  const method = request.method;

  // 1) GET /api/apps/stats
  if (path === "/api/apps/stats" && method === "GET") {
    const agentID = url.searchParams.get("agent_id") || "";
    state.statsCalls.push({ agentID, refresh: url.searchParams.get("refresh") === "1", at: Date.now() });
    if (state.statsError) {
      json({ error: "节点资源指标读取失败。" }, 500);
      return true;
    }
    const stats = buildStatsForApps(agentID, apps, state);
    json({ stats, ...(agentID && stats[agentID] ? { node_stats: stats[agentID] } : {}) });
    return true;
  }

  // 2) POST /api/apps/{id}/service-action
  const svcActMatch = path.match(/^\/api\/apps\/([^/]+)\/service-action$/);
  if (svcActMatch && method === "POST") {
    const appID = decodeURIComponent(svcActMatch[1]);
    const body = await readJSONBody(request);
    record.action = "service-action";
    state.calls.push({ id: appID, action: "service-action", body });
    if (state.serviceActionError) {
      json({ error: state.serviceActionError }, 500);
      return true;
    }
    const app = (apps || []).find((a) => a.id === appID);
    if (!app) {
      json({ error: "应用已不存在。" }, 404);
      return true;
    }
    if (state.serviceActionSupported === false) {
      json({
        accepted: false,
        service_action: { app_id: appID, service: body.service, action: body.action, supported: false, unsupported_reason: "legacy_agent" },
      });
      return true;
    }
    const svc = (app.service_images || []).find((s) => s.name === body.service);
    if (svc) {
      if (body.action === "stop") {
        svc.runtime_state = "exited";
        svc.health = "";
        svc.runtime_text = "Exited (0) just now";
      } else {
        svc.runtime_state = "running";
        svc.health = "healthy";
        svc.runtime_text = "Up just now (healthy)";
      }
    }
    state.activities.unshift({
      id: `act-svc-${++state.taskSeq}`,
      kind: "service.action",
      source: "manual",
      status: "succeeded",
      stage: "completed",
      progress: 100,
      app_id: appID,
      agent_id: app.agent_id,
      service: body.service,
      summary: `${body.service} ${body.action}`,
      started_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
      finished_at: new Date().toISOString(),
      duration_ms: 420,
    });
    json({
      accepted: true,
      service_action: { app_id: appID, service: body.service, action: body.action, supported: true, accepted: true },
    });
    return true;
  }

  // 3) GET/POST /api/apps/{id}/inspect
  const inspectMatch = path.match(/^\/api\/apps\/([^/]+)\/inspect$/);
  if (inspectMatch && (method === "GET" || method === "POST")) {
    const appID = decodeURIComponent(inspectMatch[1]);
    const serviceName = url.searchParams.get("service") || "web";
    state.calls.push({ id: appID, action: "inspect", service: serviceName });
    if (state.inspectError) {
      json({ error: state.inspectError }, 500);
      return true;
    }
    const app = (apps || []).find((a) => a.id === appID);
    if (!app) {
      json({ error: "应用已不存在。" }, 404);
      return true;
    }
    if (state.inspectSupported === false) {
      json({ inspect: { supported: false, unsupported_reason: "legacy_agent", containers: [] } });
      return true;
    }
    const svc = (app.service_images || []).find((s) => s.name === serviceName);
    json({
      inspect: {
        supported: true,
        containers: [
          {
            id: "a1b2c3d4e5f60718293a4b5c6d7e8f90",
            name: `${appID}-${serviceName}-1`,
            image: svc?.image || app.version || "nginx:1.27",
            image_id: "sha256:111111111111aaaa22222222",
            state: svc?.runtime_state || "running",
            status: svc?.runtime_text || "Up 2 hours (healthy)",
            health: svc?.health || "healthy",
            started_at: FIXED_TIME,
            restart_policy: "unless-stopped",
            restart_count: 0,
            exit_code: 0,
            oom_killed: false,
            working_dir: "/app",
            user: "1000:1000",
            entrypoint: ["/docker-entrypoint.sh"],
            cmd: ["nginx", "-g", "daemon off;"],
            memory_limit: 536870912,
            nano_cpus: 1000000000,
            ports: [
              { container_port: "80", protocol: "tcp", host_ip: "0.0.0.0", host_port: String((app.ports || [8080])[0] || 8080) },
            ],
            health_log: [
              { start: "2026-10-22T08:09:00Z", end: "2026-10-22T08:09:01Z", exit_code: 0, output: "HTTP/1.1 200 OK" },
            ],
            networks: [
              { name: `${appID}_default`, ip_address: "172.24.0.2", gateway: "172.24.0.1" },
            ],
            mounts: [
              { type: "bind", source: "./docs", destination: "/usr/share/nginx/html", rw: true },
            ],
            env_keys: ["APP_ENV", "DB_PASSWORD", "API_SECRET_KEY"],
          },
        ],
      },
    });
    return true;
  }

  // 4) GET/PUT/POST /api/apps/{id}/meta
  const metaMatch = path.match(/^\/api\/apps\/([^/]+)\/meta$/);
  if (metaMatch && ["GET", "PUT", "POST"].includes(method)) {
    const appID = decodeURIComponent(metaMatch[1]);
    const app = (apps || []).find((a) => a.id === appID);
    if (!app) {
      json({ error: "应用已不存在。" }, 404);
      return true;
    }
    if (method === "GET") {
      json({ app_meta: state.appMeta[appID] || app.meta || { app_id: appID } });
      return true;
    }
    const body = await readJSONBody(request);
    record.action = "meta";
    state.calls.push({ id: appID, action: "meta", body });
    const saved = {
      app_id: appID,
      display_name: String(body.display_name || "").trim(),
      group: String(body.group || "").trim(),
      tags: Array.isArray(body.tags) ? body.tags.slice(0, 8) : [],
      note: String(body.note || "").trim(),
      pinned: Boolean(body.pinned),
    };
    state.appMeta[appID] = saved;
    app.meta = saved;
    json({ accepted: true, app_meta: saved });
    return true;
  }

  // 5) GET /api/nodes/resources
  if (path === "/api/nodes/resources" && method === "GET") {
    const agentID = url.searchParams.get("agent_id") || "node-a";
    state.calls.push({ id: agentID, action: "nodes-resources", refresh: url.searchParams.get("refresh") === "1" });
    if (state.resourcesError) {
      json({ error: "读取节点资源失败，请重试。" }, 500);
      return true;
    }
    if (!state.nodeResourcesByAgent[agentID]) {
      state.nodeResourcesByAgent[agentID] = seedNodeResources(agentID);
    }
    const snap = {
      ...state.nodeResourcesByAgent[agentID],
      details_supported: state.resourcesDetailsSupported !== false,
    };
    json({ node_resources: snap });
    return true;
  }

  // 6) POST /api/nodes/images/remove
  if (path === "/api/nodes/images/remove" && method === "POST") {
    const body = await readJSONBody(request);
    const agentID = body.agent_id || "node-a";
    record.action = "image-remove";
    state.calls.push({ id: agentID, action: "image-remove", body });
    const snap = state.nodeResourcesByAgent[agentID] || seedNodeResources(agentID);
    const target = snap.images.find((img) => img.ref === body.image || `${img.repository}:${img.tag}` === body.image || img.id === body.image);
    if (!target) {
      json({ error: "镜像不存在" }, 404);
      return true;
    }
    if (target.in_use || state.imageRemoveInUse) {
      json({
        accepted: false,
        image_remove: { supported: true, accepted: false, in_use: true, message: "镜像正被容器使用，拒绝强制删除" },
        error: "镜像正被容器使用，拒绝强制删除",
      }, 409);
      return true;
    }
    snap.images = snap.images.filter((img) => img !== target);
    state.activities.unshift({
      id: `act-rm-img-${++state.taskSeq}`,
      kind: "node.image.remove",
      source: "manual",
      status: "succeeded",
      stage: "completed",
      progress: 100,
      agent_id: agentID,
      summary: `Removed unused image ${body.image}`,
      started_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
      finished_at: new Date().toISOString(),
      duration_ms: 350,
    });
    json({ accepted: true, image_remove: { supported: true, accepted: true, image: body.image } });
    return true;
  }

  // 7) GET /api/nodes/unmanaged
  if (path === "/api/nodes/unmanaged" && method === "GET") {
    const agentID = url.searchParams.get("agent_id") || "node-a";
    state.calls.push({ id: agentID, action: "nodes-unmanaged" });
    if (state.unmanagedError) {
      json({ error: "扫描未纳管容器失败，请重试。" }, 500);
      return true;
    }
    if (state.unmanagedSupported === false) {
      json({ unmanaged: { agent_id: agentID, supported: false, unsupported_reason: "legacy_agent", groups: [] } });
      return true;
    }
    const snap = state.unmanagedByAgent[agentID] || { agent_id: agentID, supported: true, observed_at: FIXED_TIME, stale: false, groups: [] };
    json({ unmanaged: snap });
    return true;
  }

  // 8) POST /api/nodes/unmanaged/draft
  if (path === "/api/nodes/unmanaged/draft" && method === "POST") {
    const body = await readJSONBody(request);
    record.action = "unmanaged-draft";
    state.calls.push({ id: body.agent_id || "node-a", action: "unmanaged-draft", body });
    const name = body.project_name || "imported-app";
    const isRedis = name.includes("redis");
    const compose = isRedis
      ? 'services:\n  redis:\n    image: redis:7.4-alpine\n    ports:\n      - "6379:6379"\n    environment:\n      - REDIS_PASSWORD=${REDIS_PASSWORD}\n    restart: unless-stopped\n'
      : 'services:\n  web:\n    image: ghost:5-alpine\n    ports:\n      - "8085:2368"\n    environment:\n      - DB_PASSWORD=${DB_PASSWORD}\n    restart: unless-stopped\n';
    const env = isRedis ? "REDIS_PASSWORD=\n" : "DB_PASSWORD=\n";
    json({
      unmanaged_draft: {
        supported: true,
        suggested_app_id: name.replace(/[^a-z0-9-]/g, "-"),
        container_ids: body.container_ids || [],
        compose,
        env,
        warnings: ["Environment variable values were stripped by Agent; fill required values in .env before deploying."],
        port_conflicts: isRedis ? [6379] : [8085],
      },
    });
    return true;
  }

  // 9) POST /api/nodes/unmanaged/stop
  if (path === "/api/nodes/unmanaged/stop" && method === "POST") {
    const body = await readJSONBody(request);
    record.action = "unmanaged-stop";
    state.calls.push({ id: body.agent_id || "node-a", action: "unmanaged-stop", body });
    if (!body.confirm) {
      json({ error: "需要显式确认后才能停止未纳管容器" }, 400);
      return true;
    }
    const snap = state.unmanagedByAgent[body.agent_id || "node-a"];
    if (snap) {
      const stopSet = new Set(body.container_ids || []);
      snap.groups.forEach((g) => {
        g.containers.forEach((c) => {
          if (stopSet.has(c.id)) c.state = "exited";
        });
        g.running_count = g.containers.filter((c) => c.state === "running").length;
      });
    }
    json({
      accepted: true,
      container_stop: { supported: true, accepted: true, stopped: body.container_ids || [], failed: [] },
    });
    return true;
  }

  // 10) /api/schedules & subroutes
  if (path === "/api/schedules") {
    if (method === "GET") {
      json({ schedules: state.schedules });
      return true;
    }
    if (method === "PUT" || method === "POST") {
      const body = await readJSONBody(request);
      state.schedules = { ...state.schedules, ...body };
      json({ accepted: true, schedules: state.schedules });
      return true;
    }
  }
  if (path === "/api/schedules/backup/default" && (method === "PUT" || method === "POST")) {
    const body = await readJSONBody(request);
    record.action = "schedule-backup-default";
    state.calls.push({ action: "schedule-backup-default", body });
    state.schedules.backup_default = { ...state.schedules.backup_default, ...body };
    json({ accepted: true, schedules: state.schedules });
    return true;
  }
  const schedBackupAppMatch = path.match(/^\/api\/schedules\/backup\/apps\/([^/]+)$/);
  if (schedBackupAppMatch) {
    const appID = decodeURIComponent(schedBackupAppMatch[1]);
    if (method === "PUT" || method === "POST") {
      const body = await readJSONBody(request);
      state.calls.push({ id: appID, action: "schedule-backup-app", body });
      state.schedules.backup_apps[appID] = body;
      json({ accepted: true, schedules: state.schedules });
      return true;
    }
    if (method === "DELETE") {
      state.calls.push({ id: appID, action: "schedule-backup-app-delete" });
      delete state.schedules.backup_apps[appID];
      json({ accepted: true, schedules: state.schedules });
      return true;
    }
  }
  if (path === "/api/schedules/auto-update" && (method === "PUT" || method === "POST")) {
    const body = await readJSONBody(request);
    record.action = "schedule-autoupdate";
    state.calls.push({ action: "schedule-autoupdate", body });
    state.schedules.auto_update = { ...state.schedules.auto_update, ...body };
    json({ accepted: true, schedules: state.schedules });
    return true;
  }
  const schedAutoAppMatch = path.match(/^\/api\/schedules\/auto-update\/apps\/([^/]+)$/);
  if (schedAutoAppMatch) {
    const appID = decodeURIComponent(schedAutoAppMatch[1]);
    if (method === "PUT" || method === "POST") {
      const body = await readJSONBody(request);
      state.calls.push({ id: appID, action: "schedule-autoupdate-app", body });
      state.schedules.auto_update_apps[appID] = body;
      json({ accepted: true, schedules: state.schedules });
      return true;
    }
    if (method === "DELETE") {
      state.calls.push({ id: appID, action: "schedule-autoupdate-app-delete" });
      delete state.schedules.auto_update_apps[appID];
      json({ accepted: true, schedules: state.schedules });
      return true;
    }
  }

  // 11) POST /api/automation/check-updates
  if (path === "/api/automation/check-updates" && method === "POST") {
    const body = await readJSONBody(request);
    record.action = "automation-check-updates";
    state.calls.push({ action: "automation-check-updates", body });
    if (url.searchParams.get("async") === "1") {
      const task = state.createTask({
        kind: "automation.check",
        source: "manual",
        summary: "Check & apply safe image updates",
        stage: "checking",
        progress: 30,
      });
      json({ accepted: true, task }, 202);
      return true;
    }
    const items = (apps || []).slice(0, 3).map((app) => ({
      app_id: app.id,
      status: app.notice ? "available" : "up_to_date",
      safe_candidates: app.notice ? [{ name: "web", tag: "1.28" }] : [],
      delayed_services: [],
      skipped_reasons: [],
    }));
    json({
      accepted: true,
      update_check: {
        checked_at: new Date().toISOString(),
        checked_apps: items.length,
        updates_available: items.filter((i) => i.status === "available").length,
        applied: 0,
        items,
      },
    });
    return true;
  }

  // 12) GET /api/activities
  if (path === "/api/activities" && method === "GET") {
    state.advanceTasks();
    const status = url.searchParams.get("status") || "";
    const source = url.searchParams.get("source") || "";
    const kind = url.searchParams.get("kind") || "";
    const appID = url.searchParams.get("app_id") || "";
    const limit = Number(url.searchParams.get("limit") || 100);
    const match = (r) =>
      (!status || r.status === status) &&
      (!source || r.source === source) &&
      (!kind || r.kind === kind) &&
      (!appID || r.app_id === appID);
    const active_tasks = state.activeTasks.map(stripPrivateTask);
    const activities = state.activities.filter(match).slice(0, limit > 0 ? limit : 100);
    json({ active_tasks, activities });
    return true;
  }

  // 13) /api/tasks/{id} and /api/tasks/{id}/cancel
  const taskCancelMatch = path.match(/^\/api\/tasks\/([^/]+)\/cancel$/);
  if (taskCancelMatch && method === "POST") {
    const taskID = decodeURIComponent(taskCancelMatch[1]);
    record.action = "task-cancel";
    state.calls.push({ id: taskID, action: "task-cancel" });
    const idx = state.activeTasks.findIndex((t) => t.id === taskID);
    if (idx < 0) {
      json({ error: "任务不存在或已结束" }, 404);
      return true;
    }
    const [removed] = state.activeTasks.splice(idx, 1);
    const canceled = {
      ...stripPrivateTask(removed),
      status: "canceled",
      stage: "canceled",
      error: "任务已取消",
      updated_at: new Date().toISOString(),
      finished_at: new Date().toISOString(),
    };
    state.activities.unshift(canceled);
    json({ accepted: true, task: canceled });
    return true;
  }
  const taskGetMatch = path.match(/^\/api\/tasks\/([^/]+)$/);
  if (taskGetMatch && method === "GET") {
    const taskID = decodeURIComponent(taskGetMatch[1]);
    const found = state.activeTasks.find((t) => t.id === taskID) || state.activities.find((t) => t.id === taskID);
    if (!found) {
      json({ error: "任务不存在" }, 404);
      return true;
    }
    json({ task: stripPrivateTask(found) });
    return true;
  }

  // 14) /api/templates and /api/templates/{id}
  if (path === "/api/templates") {
    if (method === "GET") {
      json({ templates: state.templates });
      return true;
    }
    if (method === "POST") {
      const body = await readJSONBody(request);
      record.action = "template-save";
      state.calls.push({ id: body.id || "", action: "template-save", body });
      const id = String(body.id || `tpl-${Date.now().toString(36)}`).trim();
      const saved = {
        id,
        name: String(body.name || id).trim(),
        description: String(body.description || "").trim(),
        category: String(body.category || "custom").trim(),
        compose: String(body.compose || ""),
        env_keys: Array.isArray(body.env_keys) ? body.env_keys : [],
        updated_at: new Date().toISOString(),
      };
      state.templates = [saved, ...state.templates.filter((t) => t.id !== id)];
      json({ accepted: true, template: saved, templates: state.templates });
      return true;
    }
  }
  const tplMatch = path.match(/^\/api\/templates\/([^/]+)$/);
  if (tplMatch) {
    const tplID = decodeURIComponent(tplMatch[1]);
    if (method === "GET") {
      const found = state.templates.find((t) => t.id === tplID);
      if (!found) {
        json({ error: "模板不存在" }, 404);
        return true;
      }
      json({ template: found });
      return true;
    }
    if (method === "PUT" || method === "POST") {
      const body = await readJSONBody(request);
      record.action = "template-save";
      state.calls.push({ id: tplID, action: "template-save", body });
      const saved = {
        id: tplID,
        name: String(body.name || tplID).trim(),
        description: String(body.description || "").trim(),
        category: String(body.category || "custom").trim(),
        compose: String(body.compose || ""),
        env_keys: Array.isArray(body.env_keys) ? body.env_keys : [],
        updated_at: new Date().toISOString(),
      };
      state.templates = [saved, ...state.templates.filter((t) => t.id !== tplID)];
      json({ accepted: true, template: saved, templates: state.templates });
      return true;
    }
    if (method === "DELETE") {
      record.action = "template-delete";
      state.calls.push({ id: tplID, action: "template-delete" });
      state.templates = state.templates.filter((t) => t.id !== tplID);
      json({ accepted: true, templates: state.templates });
      return true;
    }
  }

  // 15) POST /api/apps/batch
  if (path === "/api/apps/batch" && method === "POST") {
    if (!state.asyncBatch) {
      // Return 404 so legacy sequential batch fallback tests stay deterministic.
      json({ error: "Not found" }, 404);
      return true;
    }
    const body = await readJSONBody(request);
    record.action = "apps-batch";
    state.calls.push({ action: "apps-batch", body });
    const ids = Array.isArray(body.app_ids) ? body.app_ids : [];
    const items = ids.map((id) => ({ app_id: id, status: "running" }));
    const task = state.createTask({
      kind: "apps.batch",
      source: "manual",
      summary: `Batch ${body.action} (${ids.length})`,
      stage: `batch-${body.action}`,
      progress: 35,
      items,
      onComplete: (done) => {
        done.items = ids.map((id) => ({ app_id: id, status: "succeeded", summary: "completed" }));
      },
    });
    json({ accepted: true, task }, 202);
    return true;
  }

  // 16) R1/R7 GET /api/nodes/resources/inspect
  if (path === "/api/nodes/resources/inspect" && method === "GET") {
    const agentID = url.searchParams.get("agent_id") || "node-a";
    const kind = url.searchParams.get("kind") || "volume";
    const name = url.searchParams.get("name") || "";
    state.calls.push({ action: "resource-inspect", agent_id: agentID, kind, name });
    if (state.resourceInspectUnsupported) {
      json({ resource_inspect: { agent_id: agentID, kind, name, supported: false, found: false, unsupported_reason: "legacy_agent" } });
      return true;
    }
    if (kind === "volume") {
      json({
        resource_inspect: {
          agent_id: agentID,
          kind: "volume",
          name,
          supported: true,
          found: true,
          volume: {
            name,
            driver: "local",
            scope: "local",
            mountpoint: `/var/lib/docker/volumes/${name}/_data`,
            created_at: "2026-12-10T08:00:00Z",
            labels: { "com.docker.compose.project": "alpha" },
            options: { device: "/mnt/data", password: "***" },
          },
        },
      });
      return true;
    }
    json({
      resource_inspect: {
        agent_id: agentID,
        kind: "network",
        name,
        supported: true,
        found: true,
        network: {
          id: "net111222333444",
          name,
          driver: "bridge",
          scope: "local",
          created: "2026-12-10T08:00:00Z",
          internal: false,
          attachable: true,
          subnets: [{ subnet: "172.24.0.0/16", gateway: "172.24.0.1" }],
          containers: [{ id: "abc123456789", name: "alpha-web-1", ipv4_address: "172.24.0.2/16", mac_address: "02:42:ac:18:00:02" }],
        },
      },
    });
    return true;
  }

  // 17) R3 GET /api/apps/{id}/diagnostics
  const diagMatch = path.match(/^\/api\/apps\/([^/]+)\/diagnostics$/);
  if (diagMatch && method === "GET") {
    const appID = decodeURIComponent(diagMatch[1]);
    state.calls.push({ id: appID, action: "diagnostics" });
    const report = typeof state.diagnosticsFor === "function"
      ? state.diagnosticsFor(appID)
      : (state.diagnosticsByApp?.[appID] || {
        app_id: appID,
        agent_id: "node-a",
        healthy: true,
        observed_at: new Date().toISOString(),
        findings: [],
      });
    json({ diagnostics: report });
    return true;
  }

  // 18) R4 GET /api/apps/{id}/quick-config & POST /api/apps/{id}/quick-config/apply-draft
  const quickCfgMatch = path.match(/^\/api\/apps\/([^/]+)\/quick-config$/);
  if (quickCfgMatch && method === "GET") {
    const appID = decodeURIComponent(quickCfgMatch[1]);
    state.calls.push({ id: appID, action: "quick-config" });
    const services = Array.isArray(state.quickConfigServices)
      ? state.quickConfigServices
      : [{
        name: "web",
        image: "nginx:1.27",
        ports: ["8080:80"],
        restart: "unless-stopped",
        cpus: "1",
        memory_limit: "512m",
        environment: [{ key: "DB_PASSWORD", sensitive: true, masked: true, has_value: true, in_env_file: true }],
      }];
    json({
      quick_config: {
        app_id: appID,
        supported: true,
        services,
      },
    });
    return true;
  }
  const quickCfgApplyMatch = path.match(/^\/api\/apps\/([^/]+)\/quick-config\/apply-draft$/);
  if (quickCfgApplyMatch && method === "POST") {
    const appID = decodeURIComponent(quickCfgApplyMatch[1]);
    const body = await readJSONBody(request);
    state.calls.push({ id: appID, action: "quick-config-apply", body });
    const svc = body.services?.[0] || {};
    const nextCompose = `services:\n  web:\n    image: ${svc.image || "nginx:1.27"}\n    restart: ${svc.restart || "unless-stopped"}\n    mem_limit: ${svc.memory_limit || "512m"}\n    ports:\n      - "${(svc.ports && svc.ports[0]) || "8080:80"}"\n`;
    json({
      lint_fix: { compose: nextCompose, env: "DB_PASSWORD=kept\n" },
      preview: { digest: "qc-digest", items: [] },
      lint_findings: [],
    });
    return true;
  }

  // 19) R4 GET /api/apps/{id}/revisions & POST /api/apps/{id}/revisions/rollback
  const revMatch = path.match(/^\/api\/apps\/([^/]+)\/revisions$/);
  if (revMatch && method === "GET") {
    const appID = decodeURIComponent(revMatch[1]);
    state.calls.push({ id: appID, action: "revisions" });
    const items = state.revisionsByApp?.[appID] || [
      {
        id: "rev-2",
        version: 2,
        app_id: appID,
        created_at: "2026-12-19T12:00:00Z",
        actor: "admin",
        source: "edit",
        summary: "调整端口与副本",
        compose: "services:\n  web:\n    image: nginx:1.28\n    ports:\n      - \"8081:80\"\n",
        env_keys: ["DB_PASSWORD"],
      },
      {
        id: "rev-1",
        version: 1,
        app_id: appID,
        created_at: "2026-12-18T12:00:00Z",
        actor: "admin",
        source: "deploy",
        summary: "初始部署",
        compose: "services:\n  web:\n    image: nginx:1.27\n    ports:\n      - \"8080:80\"\n",
        env_keys: ["DB_PASSWORD"],
      },
    ];
    json({ revisions: items });
    return true;
  }
  const revRbMatch = path.match(/^\/api\/apps\/([^/]+)\/revisions\/rollback$/);
  if (revRbMatch && method === "POST") {
    const appID = decodeURIComponent(revRbMatch[1]);
    const body = await readJSONBody(request);
    state.calls.push({ id: appID, action: "revisions-rollback", body });
    json({ accepted: true, revision: { id: body.revision_id || "rev-1", version: body.version || 1 } });
    return true;
  }

  // 20) R4 POST /api/compose/lint-fix & POST /api/compose/import-url & GET /api/images/release-notes
  if (path === "/api/compose/lint-fix" && method === "POST") {
    const body = await readJSONBody(request);
    state.calls.push({ action: "lint-fix", body });
    let nextCompose = String(body.compose || "");
    let nextEnv = String(body.env || "");
    let count = 0;
    if ((body.action === "extract_plaintext_secrets" || body.action === "all") && nextCompose.includes("DB_PASSWORD=secret123")) {
      nextCompose = nextCompose.replace("DB_PASSWORD=secret123", "DB_PASSWORD=${DB_PASSWORD}");
      nextEnv = `${nextEnv}${nextEnv && !nextEnv.endsWith("\n") ? "\n" : ""}DB_PASSWORD=secret123\n`;
      count += 1;
    }
    if ((body.action === "add_restart_policy" || body.action === "all") && !nextCompose.includes("restart:")) {
      nextCompose = nextCompose.replace("image:", "restart: unless-stopped\n    image:");
      count += 1;
    }
    json({
      lint_fix: { compose: nextCompose, env: nextEnv, applied_count: count },
      lint_findings: [],
      variables: nextEnv.includes("DB_PASSWORD=") ? [{ name: "DB_PASSWORD", present: true, required: true }] : [],
    });
    return true;
  }
  if (path === "/api/compose/import-url" && method === "POST") {
    const body = await readJSONBody(request);
    state.calls.push({ action: "import-url", body });
    const raw = String(body.url || "");
    if (!raw.startsWith("https://") || raw.includes("127.0.0.1") || raw.includes("169.254.169.254")) {
      json({ error: "远程 URL 被安全策略拒绝：仅允许公开 HTTPS 链接，禁止访问环回、内网或云元数据地址" }, 400);
      return true;
    }
    const normalized = raw.replace("https://github.com/", "https://raw.githubusercontent.com/").replace("/blob/", "/");
    json({
      imported_compose: {
        source_url: raw,
        normalized_url: normalized,
        compose: "services:\n  imported:\n    image: nginx:1.27-alpine\n    restart: unless-stopped\n    ports:\n      - \"8099:80\"\n",
        variables: [],
        lint_findings: [],
      },
    });
    return true;
  }
  if (path === "/api/images/release-notes" && method === "GET") {
    const image = url.searchParams.get("image") || "";
    const from = url.searchParams.get("from") || "";
    const to = url.searchParams.get("to") || "";
    state.calls.push({ action: "release-notes", image, from, to });
    json({
      release_notes: {
        image,
        from_tag: from,
        to_tag: to,
        version_span: from && to ? `${from} → ${to}` : to,
        major_upgrade: to.startsWith("2."),
        available: true,
        cached: false,
        source_repo: "nginx/nginx",
        release_url: "https://github.com/nginx/nginx/releases",
        summary: "Bug fixes and security hardening for HTTP/3.",
        releases: [{ tag: to || "1.28", name: `Release ${to || "1.28"}`, summary: "Security fixes and performance improvements." }],
      },
    });
    return true;
  }

  return false;
}
