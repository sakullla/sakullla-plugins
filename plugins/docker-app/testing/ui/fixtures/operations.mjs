import { makeApp, makeBackupRecord, makeBackupRepo, makeDiskUsage } from "./workspace.mjs";

const services = () => [
  { name:"web", image:"nginx:1.27", tag:"1.27", update:true, default_tag:"1.28", candidates:[{tag:"1.28"},{tag:"2.0",major:true}], lock:"", lock_options:[{id:"minor",label:"1.x",constraint:"^1.27"}], ignored:["1.26"], runtime_state:"running", health:"healthy", runtime_text:"Up 2 hours (healthy)" },
  { name:"db", image:"postgres:16", tag:"16", update:true, default_tag:"17", candidates:[{tag:"17",major:true}], lock:"", lock_options:[{id:"current",label:"16.x",constraint:"^16.0"}], ignored:[], runtime_state:"running", health:"healthy", runtime_text:"Up 2 hours (healthy)" },
];
const actions = (history = true) => [
  {id:"stop",label:"停止"},{id:"restart",label:"重启"},{id:"update",label:"更新"},
  ...(history ? [{id:"rollback",label:"回滚"}] : []),{id:"delete",label:"删除"},
];

const alphaMounts = () => [
  { service: "web", source: "./docs", target: "/usr/share/nginx/html", kind: "relative", workspace_path: "docs" },
  { service: "web", source: "./compose.yaml", target: "/etc/compose.yaml", kind: "relative", workspace_path: "compose.yaml" },
  { service: "db", source: "pgdata", target: "/var/lib/postgresql/data", kind: "named" },
  { service: "web", source: "/var/log/nginx", target: "/var/log/nginx", kind: "host" },
];

const alphaBackupScope = () => ({
  compose: true,
  relative_binds: [
    { service: "web", source: "./docs", target: "/usr/share/nginx/html" },
  ],
  named_volumes: [
    { service: "db", source: "pgdata", target: "/var/lib/postgresql/data" },
  ],
  skipped_host_binds: [
    { service: "web", source: "/var/log/nginx", target: "/var/log/nginx" },
  ],
});

const seedBackupRepos = () => [
  makeBackupRepo("primary-s3", {
    name: "主存储 S3",
    endpoint: "https://s3.example.test",
    region: "us-east-1",
    bucket: "backups",
    prefix: "docker-app",
    is_default: true,
  }),
  makeBackupRepo("lan-minio", {
    name: "内网 MinIO",
    endpoint: "http://192.168.1.20:9000",
    region: "",
    bucket: "app-vault",
    prefix: "prod",
    is_default: false,
    plaintext_http: true,
  }),
];

const seedBackups = () => [
  makeBackupRecord("alpha-20261022T080910Z", "alpha", {
    origin_agent_id: "node-a",
    repository_id: "primary-s3",
    repository_name: "主存储 S3",
    object_key: "docker-app/alpha/alpha-20261022T080910Z.tar.zst",
    created: "2026-10-22T08:09:10Z",
    size_bytes: 1048576,
    note: "升级前快照",
    compose_preview: "services:\n  web:\n    image: nginx:1.26-alpine\n    ports:\n      - \"8080:80\"\n",
  }),
  makeBackupRecord("legacy-20261020T060000Z", "legacy-wiki", {
    app_exists: false,
    origin_agent_id: "node-a",
    repository_id: "lan-minio",
    repository_name: "内网 MinIO",
    object_key: "prod/legacy-wiki/legacy-20261020T060000Z.tar.zst",
    created: "2026-10-20T06:00:00Z",
    size_bytes: 3145728,
    note: "下线归档",
    compose_preview: "services:\n  wiki:\n    image: requarks/wiki:2\n    ports:\n      - \"3000:3000\"\n",
  }),
];

const seedRemoteBackups = () => ({
  "primary-s3": [
    makeBackupRecord("alpha-20261022T080910Z", "alpha", {
      origin_agent_id: "node-a",
      repository_id: "primary-s3",
      repository_name: "主存储 S3",
      created: "2026-10-22T08:09:10Z",
      size_bytes: 1048576,
      note: "升级前快照",
    }),
    makeBackupRecord("ghost-20261025T120000Z", "ghost-blog", {
      app_exists: false,
      origin_agent_id: "node-b",
      repository_id: "primary-s3",
      repository_name: "主存储 S3",
      object_key: "docker-app/ghost-blog/ghost-20261025T120000Z.tar.zst",
      created: "2026-10-25T12:00:00Z",
      size_bytes: 4194304,
      note: "远端导入快照",
    }),
  ],
  "lan-minio": [
    makeBackupRecord("legacy-20261020T060000Z", "legacy-wiki", {
      app_exists: false,
      origin_agent_id: "node-a",
      repository_id: "lan-minio",
      repository_name: "内网 MinIO",
      object_key: "prod/legacy-wiki/legacy-20261020T060000Z.tar.zst",
      created: "2026-10-20T06:00:00Z",
      size_bytes: 3145728,
      note: "下线归档",
    }),
  ],
});

const seedApps = () => [
  makeApp("alpha", "node-a", {
    services:["web","db"],
    service_images:services(),
    mounts: alphaMounts(),
    backup_scope: alphaBackupScope(),
    actions:actions(),
    rollback_image: "nginx:1.26",
    rollback_compose: "services:\n  web:\n    image: nginx:1.26\n    ports:\n      - \"8080:80\"\n",
    rules:[{ref:"entry-alpha",domain:"alpha.example.test",port:8080,enabled:true}],
  }),
  makeApp("single", "node-a", {
    service_images:[services()[0]],
    actions:actions(false),
    backup_scope: { compose: true, relative_binds: [], named_volumes: [], skipped_host_binds: [] },
  }),
  makeApp("steady", "node-a", {
    service_images:[{...services()[0], candidates:[], default_tag:"", update:false, lock:"^1.27"}],
    actions:[{id:"stop",label:"停止"},{id:"delete",label:"删除"}],
    backup_scope: { compose: true, relative_binds: [], named_volumes: [], skipped_host_binds: [] },
  }),
];

export const createOperationsState = () => {
  const state = { reset() {
    Object.assign(this, {
      apps:seedApps(), calls:[], applied:[], listError:false, actionError:"", failApps:{}, previewRisks:{}, deleteMode:"", riskDigests:[], previewError:false,
      asyncUpdates:false, pendingImageUpdate:null, imageUpdatePolls:0,
      cleanupPreview:{preview:true,empty:false,status:"success",images:"闲置镜像 120 MB",builder_cache:"构建缓存 80 MB",usage:makeDiskUsage()},
      cleanupPreviewByAgent:{},
      cleanupResult:{accepted:true,status:"success",images_status:"success",builder_cache_status:"success",images:"已释放 120 MB",builder_cache:"已释放 80 MB"},
      backupRepos:seedBackupRepos(),
      backups:seedBackups(),
      remoteBackups:seedRemoteBackups(),
      backupError:false,
      backupActionError:"",
      backupSettingsError:"",
      backupTestError:"",
      backupSyncError:"",
      asyncBackups:false,
    });
  }};
  state.reset();
  return state;
};

const sortNewestFirst = (records) => [...records].sort((left, right) => {
  const a = Date.parse(left.created || "") || 0;
  const b = Date.parse(right.created || "") || 0;
  if (a !== b) return b - a;
  return String(right.id || "").localeCompare(String(left.id || ""));
});

const normalizeDefaultRepos = (repos, targetID = "", wantDefault = null) => {
  if (!repos.length) return [];
  const next = repos.map((repo) => ({
    ...repo,
    plaintext_http: String(repo.endpoint || "").trim().toLowerCase().startsWith("http://"),
  }));
  if (targetID && wantDefault === true) {
    next.forEach((repo) => { repo.is_default = repo.id === targetID; });
    return next;
  }
  if (targetID && wantDefault === false) {
    const target = next.find((repo) => repo.id === targetID);
    if (target) target.is_default = false;
  }
  const firstDefault = next.find((repo) => repo.is_default);
  if (!firstDefault) {
    const fallback = next.find((repo) => repo.id !== targetID) || next[0];
    if (fallback) fallback.is_default = true;
  } else {
    next.forEach((repo) => { repo.is_default = repo.id === firstDefault.id; });
  }
  return next;
};

export const projectBackupCenter = (state) => {
  const appIDs = new Set(state.apps.map((app) => app.id));
  const rawRecords = state.backupError ? [] : sortNewestFirst(state.backups);
  const counts = new Map();
  for (const rec of rawRecords) {
    counts.set(rec.repository_id, (counts.get(rec.repository_id) || 0) + 1);
  }
  const repoMap = new Map();
  const repositories = state.backupRepos.map((repo) => {
    const projected = {
      ...repo,
      plaintext_http: String(repo.endpoint || "").trim().toLowerCase().startsWith("http://"),
      record_count: counts.get(repo.id) || 0,
    };
    repoMap.set(projected.id, projected);
    return projected;
  });
  const defaultRepo = repositories.find((repo) => repo.is_default) || repositories[0] || null;
  const records = rawRecords.map((rec) => {
    const repo = repoMap.get(rec.repository_id);
    return {
      ...rec,
      app_exists: appIDs.has(rec.app_id),
      repository_name: repo ? repo.name : rec.repository_id,
      repository_missing: !repo,
    };
  });
  return {
    repositories,
    default_repository_id: defaultRepo ? defaultRepo.id : "",
    records,
    records_error: state.backupError ? "备份记录读取失败，请刷新后重试" : "",
  };
};

const decorateApp = (state, app) => {
  if (!app) return app;
  const center = projectBackupCenter(state);
  return {
    ...app,
    backup: {
      repository_count: center.repositories.length,
      default_repository_id: center.default_repository_id,
      repositories: center.repositories,
    },
    backup_scope: app.backup_scope || { compose: true, relative_binds: [], named_volumes: [], skipped_host_binds: [] },
    backups: center.records_error ? [] : center.records.filter((rec) => rec.app_id === app.id),
    backups_error: center.records_error,
  };
};

export async function handleOperationsRequest({url,request,json,state,record,v050}) {
  if (url.pathname === "/api/apps" && request.method === "GET") {
    const agentID = url.searchParams.get("agent_id");
    const list = agentID ? state.apps.filter((app) => app.agent_id === agentID) : state.apps;
    if (state.listError === "partial") json({apps:list,error:"入口信息读取失败，应用数据已保留。"});
    else if (state.listError) json({error:"列表刷新失败。"},500);
    else json({apps:list});
    return true;
  }
  if (url.pathname === "/api/disk-cleanup" && request.method === "GET") {
    const agentID = url.searchParams.get("agent_id") || "node-a";
    if (state.previewError) json({error:"无法读取磁盘占用。"},500);
    else json({cleanup:state.cleanupPreviewByAgent?.[agentID] || state.cleanupPreview});
    return true;
  }
  if (url.pathname === "/api/backup/center" && request.method === "GET") {
    json({ backup_center: projectBackupCenter(state) });
    return true;
  }
  if (url.pathname === "/api/backup/repositories" && request.method === "GET") {
    const center = projectBackupCenter(state);
    json({ backup_center: center });
    return true;
  }
  if (/^\/api\/backup\/repositories\/[^/]+$/.test(url.pathname) && request.method === "DELETE") {
    const repoID = decodeURIComponent(url.pathname.split("/")[4] || "");
    record.action = "backup-repo-delete";
    state.calls.push({ id: repoID, action: "backup-repo-delete", body: {} });
    if (state.backupSettingsError) { json({ error: state.backupSettingsError }, 500); return true; }
    if (!state.backupRepos.some((repo) => repo.id === repoID)) {
      json({ error: "指定的 S3 备份仓库不存在或已被删除" }, 404);
      return true;
    }
    state.backupRepos = normalizeDefaultRepos(state.backupRepos.filter((repo) => repo.id !== repoID));
    json({ accepted: true, backup_center: projectBackupCenter(state) });
    return true;
  }
  if (/^\/api\/apps\/[^/]+$/.test(url.pathname) && request.method === "GET") {
    const app = state.apps.find((app) => app.id === decodeURIComponent(url.pathname.split("/")[3]));
    json(app ? {app:decorateApp(state, app)} : {error:"应用已不存在。"},app ? 200 : 404);
    return true;
  }
  if (request.method !== "POST" || !url.pathname.startsWith("/api/")) return false;
  let raw = "";
  for await (const chunk of request) raw += chunk;
  let body = raw ? JSON.parse(raw) : {};
  if (url.pathname === "/api/disk-cleanup") {
    state.calls.push({id:body.agent_id || "node-a",action:"disk-cleanup",body});
    json(state.cleanupResult === null ? {accepted:true} : {cleanup:state.cleanupResult});
    return true;
  }
  if (url.pathname === "/api/apps/preview") {
    const items = state.previewRisks?.[body.id] || [];
    json({ preview: { digest: items.length ? `risk-${body.id}` : "ok", items } });
    return true;
  }
  if (url.pathname === "/api/deploy-jobs" || url.pathname === "/api/apps") {
    const id = String(body.id || "").trim();
    const agentID = String(body.agent_id || "node-a").trim();
    state.calls.push({ id, action: "deploy", body });
    const existing = state.apps.find((a) => a.id === id);
    const created = existing ? { ...existing, compose: body.compose || existing.compose, env: body.env ?? existing.env, auto_update: Boolean(body.auto_update) } : {
      id,
      name: id,
      agent_id: agentID,
      compose: body.compose || "",
      env: body.env || "",
      auto_update: Boolean(body.auto_update),
      status: "运行中",
      version: "nginx:1.27-alpine",
      actions: [{ id: "stop", label: "停止" }, { id: "restart", label: "重启" }, { id: "delete", label: "删除" }],
      service_images: [{ name: "app", image: "nginx:1.27-alpine", tag: "1.27-alpine", update: false }],
      rules: [],
    };
    state.apps = [...state.apps.filter((a) => a.id !== id), created];
    json({
      apps: state.apps,
      deploy: { app_id: id, phase: "succeeded", message: "部署完成。", logs: "Compose 已应用。\n" },
    });
    return true;
  }
  if (url.pathname === "/api/backup/repositories") {
    record.action = "backup-repo-save";
    state.calls.push({ id: body.id || "", action: "backup-repo-save", body });
    if (state.backupSettingsError) { json({ error: state.backupSettingsError }, 500); return true; }
    const existingIndex = state.backupRepos.findIndex((repo) => repo.id === body.id);
    const existing = existingIndex >= 0 ? state.backupRepos[existingIndex] : null;
    const hasNewCreds = Boolean(body.access_key_id && body.secret_access_key);
    if (!existing && !hasNewCreds) {
      json({ error: "新建 S3 仓库必须填写 Access Key 和 Secret Key" }, 400);
      return true;
    }
    const nextRepo = makeBackupRepo(body.id, {
      name: body.name || body.id,
      endpoint: body.endpoint || "",
      region: body.region || "",
      bucket: body.bucket || "",
      prefix: body.prefix || "",
      test_agent_id: body.test_agent_id ?? existing?.test_agent_id ?? "",
      is_default: body.is_default !== undefined ? Boolean(body.is_default) : (existing ? existing.is_default : state.backupRepos.length === 0),
      credentials_configured: hasNewCreds || Boolean(existing?.credentials_configured),
    });
    const list = [...state.backupRepos];
    if (existingIndex >= 0) list[existingIndex] = nextRepo;
    else list.push(nextRepo);
    state.backupRepos = normalizeDefaultRepos(list, nextRepo.id, body.is_default !== undefined ? Boolean(body.is_default) : null);
    const center = projectBackupCenter(state);
    const saved = center.repositories.find((repo) => repo.id === nextRepo.id) || nextRepo;
    json({ accepted: true, repository: saved, backup_center: center });
    return true;
  }
  if (url.pathname === "/api/backup/repositories/test") {
    record.action = "backup-repo-test";
    state.calls.push({ id: body.repository_id || body.endpoint || "", action: "backup-repo-test", body });
    if (state.backupTestError) { json({ error: state.backupTestError }, 502); return true; }
    if (!body.agent_id) { json({ error: "请选择或等待在线节点后重试" }, 409); return true; }
    json({ accepted: true, ok: true });
    return true;
  }
  if (/^\/api\/backup\/repositories\/[^/]+\/sync$/.test(url.pathname)) {
    const repoID = decodeURIComponent(url.pathname.split("/")[4] || "");
    record.action = "backup-repo-sync";
    state.calls.push({ id: repoID, action: "backup-repo-sync", body });
    if (state.backupSyncError) { json({ error: state.backupSyncError }, 502); return true; }
    if (!state.backupRepos.some((repo) => repo.id === repoID)) {
      json({ error: "指定的 S3 备份仓库不存在或已被删除" }, 404);
      return true;
    }
    const remote = Array.isArray(state.remoteBackups?.[repoID]) ? state.remoteBackups[repoID] : [];
    const existingIDs = new Set(state.backups.map((rec) => rec.id));
    let added = 0;
    let existing = 0;
    const synced = [];
    for (const item of remote) {
      if (existingIDs.has(item.id)) {
        existing += 1;
      } else {
        state.backups.push({ ...item });
        existingIDs.add(item.id);
        added += 1;
      }
      synced.push(item);
    }
    state.backups = sortNewestFirst(state.backups);
    const center = projectBackupCenter(state);
    json({
      accepted: true,
      sync: { repository_id: repoID, added, existing, skipped: 0, records: synced },
      backup_center: center,
    });
    return true;
  }
  if (url.pathname === "/api/backup/run") {
    record.action = "backup-run";
    state.calls.push({ id: body.app_id || "", action: "backup-run", body });
    if (state.backupActionError) { json({ error: state.backupActionError }, 500); return true; }
    const app = state.apps.find((item) => item.id === body.app_id);
    if (!app) { json({ error: "应用不存在，无法发起备份" }, 404); return true; }
    const repo = state.backupRepos.find((item) => item.id === body.repository_id)
      || state.backupRepos.find((item) => item.is_default)
      || state.backupRepos[0];
    if (!repo) { json({ error: "尚未配置 S3 备份仓库，请先在备份中心添加仓库" }, 409); return true; }
    const now = new Date(Date.now() + state.backups.length * 1000).toISOString();
    const stamp = now.replace(/[-:]/g, "").replace(/\.\d{3}Z$/, "Z");
    const recID = `${app.id}-${stamp}`;
    const created = makeBackupRecord(recID, app.id, {
      app_exists: true,
      origin_agent_id: app.agent_id,
      repository_id: repo.id,
      repository_name: repo.name,
      object_key: `${repo.prefix ? `${repo.prefix}/` : ""}${app.id}/${recID}.tar.zst`,
      created: now,
      size_bytes: 2097152,
      note: String(body.note || "").trim(),
    });
    if (state.asyncBackups && v050) {
      const task = v050.createTask({
        kind: "backup.run",
        source: "manual",
        app_id: app.id,
        agent_id: app.agent_id,
        summary: `Backup ${app.id}`,
        stage: "archiving",
        progress: 35,
        onComplete: () => {
          state.backups = sortNewestFirst([created, ...state.backups]);
        },
      });
      json({ accepted: true, task }, 202);
      return true;
    }
    state.backups = sortNewestFirst([created, ...state.backups]);
    const center = projectBackupCenter(state);
    const projected = center.records.find((item) => item.id === recID) || created;
    json({ accepted: true, backup_record: projected, backup_center: center });
    return true;
  }
  if (url.pathname === "/api/backup/restore") {
    record.action = "backup-restore";
    const found = state.backups.find((item) => item.id === body.record_id);
    state.calls.push({ id: found?.app_id || body.record_id || "", action: "backup-restore", body });
    if (!found) { json({ error: "备份记录不存在，请刷新列表" }, 404); return true; }
    const existingApp = state.apps.find((item) => item.id === found.app_id);
    if (existingApp && body.confirm !== found.app_id) {
      json({ error: "覆盖现有同名应用前，请输入应用 ID 确认" }, 400);
      return true;
    }
    if (state.backupActionError) { json({ error: state.backupActionError }, 500); return true; }
    const targetAgent = String(body.target_agent_id || "").trim() || found.origin_agent_id || "node-a";
    const restoredApp = existingApp
      ? { ...existingApp, agent_id: targetAgent, status: "运行中" }
      : makeApp(found.app_id, targetAgent, {
          status: "运行中",
          backup_scope: { compose: true, relative_binds: [], named_volumes: [], skipped_host_binds: [] },
        });
    if (state.asyncBackups && v050) {
      const task = v050.createTask({
        kind: "backup.restore",
        source: "manual",
        app_id: restoredApp.id,
        agent_id: targetAgent,
        summary: `Restore ${restoredApp.id}`,
        stage: "restoring",
        progress: 40,
        onComplete: () => {
          state.apps = [...state.apps.filter((item) => item.id !== restoredApp.id), restoredApp];
        },
      });
      json({ accepted: true, task }, 202);
      return true;
    }
    state.apps = [...state.apps.filter((item) => item.id !== restoredApp.id), restoredApp];
    const center = projectBackupCenter(state);
    json({
      accepted: true,
      apps: state.apps.filter((item) => item.agent_id === targetAgent),
      app: decorateApp(state, restoredApp),
      backup_center: center,
    });
    return true;
  }
  if (url.pathname === "/api/backup/delete") {
    record.action = "backup-delete";
    const found = state.backups.find((item) => item.id === body.record_id);
    state.calls.push({ id: found?.app_id || body.record_id || "", action: "backup-delete", body });
    if (!found) { json({ error: "备份记录不存在，请刷新列表" }, 404); return true; }
    if (body.confirm !== found.app_id) { json({ error: "删除备份前，请输入应用 ID 确认" }, 400); return true; }
    if (state.backupActionError) { json({ error: state.backupActionError }, 500); return true; }
    state.backups = state.backups.filter((item) => item.id !== body.record_id);
    json({ accepted: true, backup_center: projectBackupCenter(state) });
    return true;
  }

  const [, , , encoded, action] = url.pathname.split("/");
  const id = decodeURIComponent(encoded || "");
  const app = state.apps.find((app) => app.id === id);
  record.action = action;
  if (!app) { json({error:"应用已不存在。"},404); return true; }
  const job = action === "update" && url.searchParams.get("job");
  if (job) {
    if (job !== state.pendingImageUpdate?.id) { json({error:"更新任务不存在。"},404); return true; }
    state.imageUpdatePolls += 1;
    if (state.imageUpdatePolls === 1) { json({update_job:job},202); return true; }
    body = state.pendingImageUpdate.body;
    state.pendingImageUpdate = null;
  } else {
    state.calls.push({id,action,body});
    if (action === "update" && state.asyncUpdates && body.services?.length && url.searchParams.get("async") === "1") {
      state.pendingImageUpdate = {id:"fixture-update",body};
      json({update_job:state.pendingImageUpdate.id},202);
      return true;
    }
  }
  if (state.actionError) { json({error:state.actionError},500); return true; }
  if (state.failApps && state.failApps[id]) { json({error:state.failApps[id]},500); return true; }
  if (action === "update") {
    if (state.riskDigests.length) {
      if (body.confirm === state.riskDigests[0]) state.riskDigests.shift();
      if (state.riskDigests.length) {
        const digest = state.riskDigests[0];
        json({error:"请确认当前风险摘要。",preview:{digest,items:[{kind:"host-mount",target:`fixture-${digest}`}] }},409);
        return true;
      }
    }
    for (const selected of body.services || []) {
      const service = app.service_images.find((service) => service.name === selected.name);
      service.tag = selected.tag;
      service.image = `${service.image.split(":")[0]}:${selected.tag}`;
      service.update = false;
    }
    for (const [name, lock] of Object.entries(body.locks || {})) app.service_images.find((service) => service.name === name).lock = lock;
    for (const ignored of body.ignore || []) {
      const service = app.service_images.find((service) => service.name === ignored.service);
      service.ignored = ignored.clear ? service.ignored.filter((tag) => tag !== ignored.tag) : [...new Set([...service.ignored,ignored.tag])];
    }
    if (body.services?.length && !app.actions.some((action) => action.id === "rollback")) app.actions.push({id:"rollback",label:"回滚"});
    app.version = app.service_images[0].image;
  } else if (action === "rollback") {
    if (!app.actions.some((item) => item.id === "rollback")) { json({error:"没有可回滚的部署记录。"},409); return true; }
    app.version = "nginx:1.26";
    app.service_images[0].image = app.version;
  } else if (action === "delete") {
    if (state.deleteMode === "rules-failed") { json({error:"HTTP 规则删除失败，请检查规则是否仍存在和目标 Agent 状态"},500); return true; }
    app.rules = [];
    if (state.deleteMode === "after-rules") { json({error:"入口规则已按宿主结果删除，但应用仍在。请刷新后重试删除应用"},500); return true; }
    if (state.deleteMode === "app-failed") { json({error:"删除应用失败，请检查目标 Agent 的 Docker 状态和 Compose 工作目录"},500); return true; }
    state.apps = state.apps.filter((item) => item !== app);
  } else if (["start","stop","restart"].includes(action)) {
    app.status = action === "stop" ? "已停止" : "运行中";
    app.actions = app.actions.filter((item) => !["start","stop"].includes(item.id));
    app.actions.unshift({id:action === "stop" ? "start" : "stop",label:action === "stop" ? "启动" : "停止"});
  } else { json({error:"Unexpected fixture action"},400); return true; }
  state.applied.push({id,action,body});
  json({apps:state.apps});
  return true;
}
