import { UI_ASSETS, assetContentType, FIXTURE_ASSET_CSP } from "./assets.mjs";
import assert from "node:assert/strict";
import { createServer } from "node:http";
import { spawn } from "node:child_process";
import { access, readFile, mkdtemp, mkdir, writeFile, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { dirname, resolve, join } from "node:path";
import { fileURLToPath } from "node:url";
import { setTimeout as delay } from "node:timers/promises";
import { createHash } from "node:crypto";
import { agents, makeApp, longApp, engineFor, makeDiskUsage, convertDockerRunFixture, detectPortConflictsFixture } from "./fixtures/workspace.mjs";
import { runCompose } from "./compose.mjs";
import { runOperations } from "./operations.mjs";
import { runResources } from "./resources.mjs";
import { runExperience } from "./experience.mjs";
import { runAll } from "./all.mjs";
import { runHost } from "./host.mjs";
import { createResourcesState, handleResourcesRequest } from "./fixtures/resources.mjs";
import { createOperationsState, handleOperationsRequest, projectBackupCenter } from "./fixtures/operations.mjs";
import { createV050State, handleV050Request } from "./fixtures/v050.mjs";

const here = dirname(fileURLToPath(import.meta.url));
const repo = resolve(here, "../../../..");
const assets = resolve(here, "../../assets/ui");
const suite = process.argv[process.argv.indexOf("--suite") + 1];
if (!["workspace", "compose", "operations", "resources", "experience", "all", "host"].includes(suite)) throw new Error(`Suite ${suite || "<missing>"} is not implemented; no tests were run.`);

if (suite === "all") {
  try { await runAll({runner:fileURLToPath(import.meta.url),repo,assets}); }
  catch (error) { console.error(error.message); process.exitCode = 1; }
  process.exit(process.exitCode || 0);
}

async function eventually(check, description, timeout = 10000) {
  const until = Date.now() + timeout;
  do {
    if (await check()) return;
    await delay(40);
  } while (Date.now() < until);
  throw new Error(`Timed out: ${description}`);
}

async function findBrowser() {
  const candidates = [process.env.NRE_UI_BROWSER,
    "C:/Program Files/Google/Chrome/Application/chrome.exe",
    "C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe",
    "/usr/bin/chromium", "/usr/bin/chromium-browser", "/usr/bin/google-chrome",
    "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"].filter(Boolean);
  for (const candidate of candidates) {
    try { await access(candidate); return candidate; } catch { /* Try next actual executable. */ }
  }
  throw new Error("No browser found. Set NRE_UI_BROWSER to a Chromium/Chrome/Edge executable. Nothing was verified.");
}

class Page {
  constructor(socket) {
    this.socket = socket; this.id = 0; this.pending = new Map(); this.errors = []; this.navigations = 0; this.javascriptDialogs = [];
    socket.addEventListener("message", ({ data }) => {
      const message = JSON.parse(data);
      const pending = this.pending.get(message.id);
      if (pending) {
        this.pending.delete(message.id);
        clearTimeout(pending.timer);
        if (message.error) pending.reject(new Error(JSON.stringify(message.error)));
        else pending.resolve(message.result);
      }
      if (message.method === "Runtime.exceptionThrown") this.errors.push(message.params.exceptionDetails.text);
      if (message.method === "Page.frameNavigated" && !message.params.frame.parentId) this.navigations += 1;
      if (message.method === "Page.javascriptDialogOpening") {
        this.javascriptDialogs.push(message.params.type);
        if (message.params.type === "beforeunload") this.send("Page.handleJavaScriptDialog", {accept:true});
      }
    });
  }
  send(method, params = {}, sessionId) {
    const id = ++this.id;
    return new Promise((resolve, reject) => {
      const timer = setTimeout(() => { this.pending.delete(id); reject(new Error(`CDP timeout: ${method}`)); }, 15000);
      this.pending.set(id, { resolve, reject, timer });
      this.socket.send(JSON.stringify({ id, method, params, ...(sessionId ? {sessionId} : {}) }));
    });
  }
  async evaluate(expression) {
    const result = await this.send("Runtime.evaluate", { expression, awaitPromise: true, returnByValue: true });
    if (result.exceptionDetails) throw new Error(JSON.stringify(result.exceptionDetails));
    return result.result.value;
  }
  async click(selector) {
    // Drawer transitions and async refreshes can move or replace the target.
    // Wait for two stable frames before dispatching a single real click.
    const point = await this.evaluate(`(async () => {
      const selector = ${JSON.stringify(selector)};
      const deadline = performance.now() + 4000;
      let previous, x, y, hit;
      do {
        await new Promise(requestAnimationFrame);
        const node = document.querySelector(selector);
        if (node && !node.disabled && node.getClientRects().length) {
          if (previous !== node) node.scrollIntoView({block: "center", behavior: "instant"});
          const rect = node.getBoundingClientRect();
          const cx = rect.x + rect.width / 2, cy = rect.y + rect.height / 2;
          hit = document.elementFromPoint(cx, cy);
          if (previous === node && x === cx && y === cy && node.contains(hit)) return {x, y};
          previous = node;
          x = cx;
          y = cy;
        } else {
          previous = null;
        }
      } while (performance.now() < deadline);
      throw new Error("Unstable or unreachable control: " + selector + " (hit " + hit?.tagName + "#" + hit?.id + ")");
    })()`);
    await this.send("Input.dispatchMouseEvent", { type: "mousePressed", button: "left", clickCount: 1, ...point });
    await this.send("Input.dispatchMouseEvent", { type: "mouseReleased", button: "left", clickCount: 1, ...point });
  }
  async key(key, {shift = false, ctrl = false, meta = false} = {}) {
    const code = key === " " ? "Space" : /^[a-zA-Z]$/.test(key) ? `Key${key.toUpperCase()}` : key;
    const keyCode = {Escape:27,Enter:13,Tab:9,ArrowLeft:37,ArrowUp:38,ArrowRight:39,ArrowDown:40," ":32,s:83,S:83,f:70,F:70}[key] || 0;
    const modifiers = (ctrl ? 2 : 0) | (meta ? 4 : 0) | (shift ? 8 : 0);
    // Chromium needs the carriage return to dispatch a native button click.
    const text = key === "Enter" ? "\r" : "";
    await this.send("Input.dispatchKeyEvent", {type:"keyDown",key,code,windowsVirtualKeyCode:keyCode,modifiers,text});
    await this.send("Input.dispatchKeyEvent", {type:"keyUp",key,code,windowsVirtualKeyCode:keyCode,modifiers});
  }
  visible(selector) { return this.evaluate(`!!document.querySelector(${JSON.stringify(selector)})?.getClientRects().length`); }
  waitVisible(selector) { return eventually(() => this.visible(selector), `visible ${selector}`); }
  async selectAgent(id) {
    await this.click(".agent-search-select__trigger");
    const name = id === "__all__" ? "全部节点" : agents.find((agent) => agent.id === id)?.name;
    // Locate the rendered option by its user-visible name; no application internals.
    const index = await this.evaluate(`Array.from(document.querySelectorAll('.agent-search-select__option')).findIndex(n => n.querySelector('.agent-search-select__option-name')?.textContent === ${JSON.stringify(name)})`);
    assert.ok(index >= 0, `node option ${id}`);
    await this.click(`.agent-search-select__option:nth-child(${index + 1})`);
  }
}

if (suite === "host") {
  try { await runHost({Page,eventually,findBrowser,repo,assets}); }
  catch (error) { console.error(error.message); process.exitCode = 1; }
  process.exit(process.exitCode || 0);
}

const requests = [];
const operationsState = createOperationsState();
const resourcesState = createResourcesState();
const v050State = createV050State();
const composeState = { previewError: "", saveError: "", listError: false, risk: false, riskItems: null, yamlError: null, portConflicts: null, previewCount: 0, saveCount: 0, lastSave: null, file: "original\n", fileError: false, fileListError: false, httpRuleError: "", httpRuleCalls: [], asyncDeploy: null, deployStatusHandler: null, deployStatusCalls: 0, pendingDeployApp: null };
const gates = new Map();
// The workspace suite uses this to prove a failed refresh keeps the rows that
// were already on screen instead of clearing the list.
let workspaceListError = false;
let runtimeStatusPayload = null;
let apps = [makeApp("alpha"), makeApp("beta"), longApp, makeApp("bravo", "node-b")];
const appSummary = ({compose: _compose, env: _env, ...summary}) => summary;
const server = createServer(async (request, response) => {
  try {
    const url = new URL(request.url, "http://fixture.invalid");
    const record = { method: request.method, path: url.pathname, agent: url.searchParams.get("agent_id"), refresh: url.searchParams.get("refresh") };
    requests.push(record);
    const gate = gates.get(url.pathname + url.search);
    if (gate) { gate.seen = true; await gate.promise; }
    const json = (payload, status = 200) => { response.writeHead(status, { "Content-Type": "application/json" }); response.end(JSON.stringify(payload)); };
    if (url.pathname === "/panel-api/agents") return json({ agents });
    if (url.pathname === "/panel-api/plugins/docker-app") return json({ instances: [{ targets: agents.map((a) => a.id) }] });
    if (url.pathname === "/api/engine") {
      const id = record.agent;
      return id === "denied" ? json({ error: "无权访问" }, 403) : json({ engine: engineFor(id) });
    }
    const currentApps = suite === "operations" ? operationsState.apps : suite === "resources" ? resourcesState.apps : apps;
    if (await handleV050Request({url, request, response, json, state: v050State, apps: currentApps, record})) return;
    if (suite === "resources" && await handleResourcesRequest({url, request, response, json, state:resourcesState, record})) return;
    if (suite === "operations" && await handleOperationsRequest({url, request, json, state:operationsState, record, v050: v050State})) return;
    if (suite === "experience" && url.pathname === "/api/backup/center" && request.method === "GET") {
      return json({ backup_center: projectBackupCenter(operationsState) });
    }
    if (suite === "experience" && url.pathname.endsWith("/files") && request.method === "POST") {
      return await handleResourcesRequest({url, request, response, json, state:resourcesState, record});
    }
    if (suite === "compose" && request.method === "POST") {
      let raw = "";
      for await (const chunk of request) raw += chunk;
      const body = raw ? JSON.parse(raw) : {};
      if (url.pathname === "/api/compose/convert-run") {
        const converted = convertDockerRunFixture(body.command);
        if (converted.error) return json({ error: converted.error }, 422);
        return json(converted);
      }
      if (url.pathname === "/api/apps/preview") {
        composeState.previewCount += 1;
        if (composeState.previewError) return json({ error: composeState.previewError }, 422);
        if (composeState.yamlError || !body.compose?.includes("services:")) {
          const yamlErr = composeState.yamlError || { line: 1, column: 1, message: "Compose YAML 无效，请检查服务配置。" };
          return json({ error: yamlErr.message || "Compose YAML 无效，请检查服务配置。", yaml_error: yamlErr }, 422);
        }
        const portConflicts = Array.isArray(composeState.portConflicts)
          ? composeState.portConflicts
          : detectPortConflictsFixture(body.compose, body.agent_id, body.id, apps);
        const riskItems = composeState.risk
          ? (Array.isArray(composeState.riskItems) ? composeState.riskItems : [{ kind: "privileged", target: "web" }])
          : [];
        return json({ preview: { digest: "fixture-digest", items: riskItems }, port_conflicts: portConflicts,
          lint_findings: composeState.findings, compose_engine_check: composeState.engineCheck });
      }
      if (url.pathname === "/api/apps" || url.pathname === "/api/deploy-jobs") {
        if (url.pathname === "/api/deploy-jobs" && body.action === "status") {
          composeState.deployStatusCalls += 1;
          const next = typeof composeState.deployStatusHandler === "function"
            ? composeState.deployStatusHandler(body)
            : { phase: "succeeded", message: "部署完成。", logs: "Compose 已应用。\n" };
          if (composeState.activeDeployTaskId) {
            const task = v050State.activeTasks.find((t) => t.id === composeState.activeDeployTaskId);
            if (task) {
              task.stage = next.phase || task.stage;
              task.progress = next.phase === "succeeded" ? 100 : next.phase === "starting" ? 75 : 45;
              if (next.logs) task.log_tail = next.logs;
              if (["succeeded", "failed", "cancelled"].includes(next.phase)) {
                v050State.finishTask(task.id, next.phase === "succeeded" ? "succeeded" : next.phase === "cancelled" ? "canceled" : "failed", next.error || "");
                composeState.activeDeployTaskId = "";
              }
            }
          }
          if (next.phase === "succeeded" && composeState.pendingDeployApp) {
            const pending = composeState.pendingDeployApp;
            composeState.pendingDeployApp = null;
            apps = [...apps.filter((item) => item.id !== pending.id), pending];
          }
          return json({ deploy: { app_id: body.id, ...next } });
        }
        if (url.pathname === "/api/deploy-jobs" && body.action === "cancel") {
          composeState.pendingDeployApp = null;
          if (composeState.activeDeployTaskId) {
            v050State.finishTask(composeState.activeDeployTaskId, "canceled", "任务已取消");
            composeState.activeDeployTaskId = "";
          }
          return json({ deploy: { app_id: body.id, phase: "cancelled", message: "已停止这次部署。", logs: "" } });
        }
        composeState.saveCount += 1;
        composeState.lastSave = body;
        if (composeState.saveError) return json({error:composeState.saveError}, 422);
        if (body.compose.includes("REQUIRED_VALUE") && !body.env.includes("REQUIRED_VALUE=")) return json({error:"缺少必需环境变量，请填写 .env。"}, 422);
        const existing = apps.find((item) => item.id === body.id);
        const app = makeApp(body.id, body.agent_id, {
          compose:body.compose, env:body.env || existing?.env || "", auto_update:body.auto_update,
        });
        if (url.pathname === "/api/deploy-jobs" && composeState.asyncDeploy) {
          composeState.pendingDeployApp = app;
          v050State.holdTasks = true;
          const task = v050State.createTask({
            kind: "app.deploy",
            source: "manual",
            app_id: app.id,
            agent_id: app.agent_id,
            summary: `部署应用 ${app.id}`,
            stage: composeState.asyncDeploy.phase || "pulling",
            progress: 45,
            log_tail: composeState.asyncDeploy.logs || "",
            cancelable: true,
          });
          composeState.activeDeployTaskId = task.id;
          return json({ deploy: { app_id: app.id, ...composeState.asyncDeploy }, task });
        }
        apps = [...apps.filter((item) => item.id !== body.id), app];
        return json({apps:[appSummary(app)], deploy:{app_id:app.id, phase:"succeeded", message:"部署完成。", logs:"Compose 已应用。\n"}});
      }
      if (url.pathname.endsWith("/http-rule")) {
        const appID = decodeURIComponent(url.pathname.split("/")[3] || "");
        composeState.httpRuleCalls.push({ id: appID, body });
        if (composeState.httpRuleError) return json({ error: composeState.httpRuleError }, 500);
        const app = apps.find((item) => item.id === appID);
        if (app) app.rules = [...(app.rules || []), { ref: `rule-${composeState.httpRuleCalls.length}`, domain: body.domain, port: body.port, enabled: true }];
        return json({ accepted: true, apps: apps.map(appSummary) });
      }
      if (url.pathname.endsWith("/files")) {
        record.action = body.action;
        if (body.action === "list") return stateFileList();
        function stateFileList() {
          if (composeState.fileListError) return json({error:"目录读取失败。"},500);
          return json({path:".",entries:[{name:"config.txt",path:"config.txt",dir:false,size:composeState.file.length,mod_time:"2026-10-22T08:09:10Z"}]});
        }
        if (body.action === "read") return json({path:body.path || "config.txt",content:composeState.file,size:composeState.file.length,mod_time:"2026-10-22T08:09:10Z"});
        if (composeState.fileError) return json({error:"文件保存失败。"},500);
        if (body.action === "write") { composeState.file = body.content; return json({accepted:true}); }
      }
    }
    if (url.pathname === "/api/apps") {
      if (suite === "compose" && composeState.listError) return json({error:"列表读取失败。"}, 500);
      if (suite === "workspace" && workspaceListError) return json({error:"列表读取失败。"}, 500);
      const list = record.agent ? apps.filter((app) => app.agent_id === record.agent) : apps;
      return json({ apps: list.map(appSummary) });
    }
    if (url.pathname === "/api/apps/runtime-status") {
      if (Array.isArray(runtimeStatusPayload)) {
        return json({ runtime: runtimeStatusPayload });
      }
      const list = record.agent ? apps.filter((app) => app.agent_id === record.agent) : apps;
      return json({
        runtime: list.map((app) => ({
          id: app.id,
          agent_id: app.agent_id,
          status: app.status,
          runtime_probe: app.runtime_probe || "ok",
          runtime_summary: app.runtime_summary || "",
          runtime_error: app.runtime_error || "",
          runtime_checking: false,
          service_images: (app.service_images || []).map((svc) => ({
            name: svc.name,
            runtime_state: svc.runtime_state || "",
            health: svc.health || "",
            runtime_text: svc.runtime_text || "",
            exit_code: svc.exit_code || 0,
          })),
        })),
      });
    }
    if (url.pathname === "/api/disk-cleanup") {
      if (request.method === "GET") {
        return json({ cleanup: { preview: true, empty: false, status: "success", images: "闲置镜像 120 MB", builder_cache: "构建缓存 80 MB", usage: makeDiskUsage() } });
      }
      return json({ cleanup: { accepted: true, status: "success", images_status: "success", builder_cache_status: "success", images: "已释放 120 MB", builder_cache: "已释放 80 MB" } });
    }
    if ((suite === "experience" || suite === "workspace") && request.method === "POST" && url.pathname === "/api/apps/preview") {
      return json({ preview: { digest: `${suite}-preview`, items: [] }, port_conflicts: [], lint_findings: [] });
    }
    if (suite === "experience" && request.method === "POST" && url.pathname === "/api/apps/alpha/logs") {
      return json({ logs: "2026-12-05T07:30:00Z snapshot\nalpha | ready\n\x1b[2;30;47mANSI details\x1b[0m\n" });
    }
    if (suite === "workspace" && request.method === "POST" && /^\/api\/apps\/[^/]+\/logs$/.test(url.pathname)) {
      let raw = "";
      for await (const chunk of request) raw += chunk;
      const body = raw ? JSON.parse(raw) : {};
      record.service = body.service;
      return json({ logs: `${body.service || "web"} | runtime log line\n` });
    }
    if (request.method === "POST" && url.pathname === "/api/apps/alpha/delete") {
      apps = apps.filter((app) => app.id !== "alpha");
      return json({ accepted: true });
    }
    if (request.method === "POST" && url.pathname === "/api/apps/beta/delete") return json({ error: "应用删除失败，请重试。" }, 500);
    if (/^\/api\/apps\/[^/]+$/.test(url.pathname)) {
      if (suite === "compose" && composeState.detailError) return json({error:"详情读取失败。"}, 500);
      const id = decodeURIComponent(url.pathname.split("/").pop());
      const app = apps.find((item) => item.id === id);
      if (!app) return json({ app: null }, 404);
      if (suite === "compose" && id === "alpha" && composeState.savedEnv !== undefined) {
        return json({ app: { ...app, env: composeState.savedEnv } });
      }
      if (suite === "experience") {
        const center = projectBackupCenter(operationsState);
        const resApp = resourcesState.apps.find((item) => item.id === id);
        return json({
          app: {
            ...app,
            mounts: resApp?.mounts || [],
            backup: {
              repository_count: center.repositories.length,
              default_repository_id: center.default_repository_id,
              repositories: center.repositories,
            },
            backup_scope: operationsState.apps.find((item) => item.id === id)?.backup_scope || { compose: true, relative_binds: [], named_volumes: [], skipped_host_binds: [] },
            backups: center.records.filter((rec) => rec.app_id === id),
            backups_error: "",
          },
        });
      }
      return json({ app });
    }
    if (request.method !== "GET") return json({ error: "Unexpected mutation in workspace suite" }, 500);
    if (url.pathname === "/theme-frame.html" || url.pathname === "/theme-writer.html") {
      response.writeHead(200,{"Content-Type":"text/html"});
      response.end(url.pathname === "/theme-frame.html" ? '<!doctype html><html data-theme="sakura-night"><body style="margin:0"><script>localStorage.setItem("theme","sakura-night")</script><iframe title="Theme fixture" src="/?agent_id=node-a" style="width:100%;height:100vh;border:0"></iframe></body></html>' : '<!doctype html><title>Host theme fixture</title>');
      return;
    }
    const name = url.pathname === "/" ? "index.html" : url.pathname.slice(1);
    if (!UI_ASSETS.includes(name)) { response.writeHead(404); response.end(); return; }
    response.writeHead(200, { "Content-Type": assetContentType(name), "Content-Security-Policy": FIXTURE_ASSET_CSP });
    response.end(await readFile(join(assets, name)));
  } catch (error) { response.writeHead(500); response.end(String(error)); }
});

function hold(path) {
  const gate = { seen: false };
  gate.promise = new Promise((resolve) => { gate.release = () => { gates.delete(path); resolve(); }; });
  gate.detach = () => gates.delete(path);
  gates.set(path, gate);
  return gate;
}

const evidence = { kind: "fixture-browser", suite, results: [], started_at: new Date().toISOString() };
const output = resolve(repo, `dist/docker-app-ui-validation/${suite}.json`);
let browser, profile, page;
try {
  await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));
  const origin = `http://127.0.0.1:${server.address().port}`;
  const executable = await findBrowser();
  profile = await mkdtemp(join(tmpdir(), "nre-ui-browser-"));
  const browserArgs = [
    "--headless=new",
    "--lang=zh-CN",
    ...(process.getuid?.() === 0 ? ["--no-sandbox"] : []),
    "--no-first-run",
    "--no-default-browser-check",
    "--disable-background-networking",
    "--remote-debugging-port=0",
    `--user-data-dir=${profile}`,
    "about:blank",
  ];
  browser = spawn(executable, browserArgs, {
    stdio: "ignore",
    windowsHide: true,
    env: { ...process.env, LANG: "zh_CN.UTF-8", LC_ALL: "zh_CN.UTF-8" },
  });
  browser.on("error", (error) => { evidence.browser_error = error.message; });
  let port;
  await eventually(async () => { try { port = (await readFile(join(profile, "DevToolsActivePort"), "utf8")).split("\n")[0]; return !!port; } catch { return false; } }, "browser debugging port");
  const targets = await (await fetch(`http://127.0.0.1:${port}/json/list`)).json();
  const socket = new WebSocket(targets.find((target) => target.type === "page").webSocketDebuggerUrl);
  await new Promise((resolve, reject) => { socket.addEventListener("open", resolve, { once: true }); socket.addEventListener("error", reject, { once: true }); });
  page = new Page(socket);
  await page.send("Runtime.enable"); await page.send("Page.enable");
  await page.send("Network.enable"); await page.send("Network.setCacheDisabled", { cacheDisabled: true });
  const currentUA = await page.evaluate("navigator.userAgent");
  await page.send("Emulation.setUserAgentOverride", {
    userAgent: currentUA,
    acceptLanguage: "zh-CN,zh;q=0.9",
  });
  await page.send("Emulation.setDeviceMetricsOverride", { width: 1440, height: 1000, deviceScaleFactor: 1, mobile: false });
  const test = async (name, run) => { await run(); evidence.results.push({ name, status: "passed" }); console.log(`PASS ${name}`); };
  const navigate = async (query = "") => {
    const previous = page.navigations;
    await page.send("Page.navigate", { url: origin + "/" + query });
    await eventually(() => page.navigations > previous, "new document committed");
    await eventually(() => page.evaluate(`document.querySelector('#app-loading')?.hidden === true`), "page loaded");
  };

  const capture = async (name, width = 1440) => {
    await page.send("Emulation.setDeviceMetricsOverride", {width, height:1000, deviceScaleFactor:1, mobile:false});
    await page.evaluate("window.scrollTo(0, 0)");
    const bounds = await page.evaluate(`(() => {
      const detail = document.querySelector('#app-detail');
      if (!detail?.getClientRects().length) return null;
      const head = detail.querySelector('.detail-head').getBoundingClientRect();
      const nav = detail.querySelector('.detail-nav').getBoundingClientRect();
      const context = detail.querySelector('#detail-context').getBoundingClientRect();
      return {headBottom:head.bottom, navTop:nav.top, navBottom:nav.bottom, contextTop:context.top, contextBottom:context.bottom, headTop:head.top};
    })()`);
    // The section tabs live inside the identity header: they sit below the
    // context line and end within the header, so neither is clipped or covered.
    if (bounds) assert.ok(bounds.navTop >= bounds.contextBottom - 1 && bounds.navBottom <= bounds.headBottom + 1 && bounds.contextTop >= bounds.headTop, `detail context and navigation must not be clipped: ${JSON.stringify(bounds)}`);
    const shot = await page.send("Page.captureScreenshot", {format:"png", captureBeyondViewport:false});
    const ref = `dist/docker-app-ui-validation/${suite}/${name}-${width}.png`;
    await mkdir(dirname(resolve(repo, ref)), {recursive:true});
    await writeFile(resolve(repo, ref), Buffer.from(shot.data, "base64"));
    const theme = await page.evaluate("document.documentElement.dataset.theme");
    const screenshot = {ref, width, theme, scenario:`fixture-${name}`};
    (evidence.screenshots ||= []).push(screenshot);
    return screenshot;
  };
  if (suite === "workspace") {
    const closeDraft = async () => {
      await page.click("#create-cancel");
      await eventually(async () => (await page.visible("#confirm-dialog")) || !(await page.visible("#create-form")), "close deployment or confirm discard");
      if (await page.visible("#confirm-dialog")) await page.click("#confirm-ok");
      await eventually(async () => !(await page.visible("#create-form")), "deployment closed");
    };
  await test("detail request immediately shows progress and reports failures", async () => {
    await navigate("?agent_id=node-a"); await page.waitVisible('[data-id="alpha"]');
    const pending = hold("/api/apps/alpha");
    try {
      await page.click('[data-id="alpha"] [data-action="detail"]');
      await eventually(() => pending.seen, "detail request pending");
      assert.equal(await page.evaluate(`document.querySelector('[data-id="alpha"] [data-action="detail"]').textContent`), "加载中…");
      assert.match(await page.evaluate(`document.querySelector('#app-status').textContent`), /正在读取.*alpha/);
    } finally { pending.release(); }
    await page.waitVisible("#app-detail");
    assert.equal(await page.evaluate(`document.querySelector('#app-status').hidden`), true);
    await page.click("#detail-back");
    assert.equal(await page.evaluate(`document.querySelector('[data-id="alpha"] [data-action="detail"]').disabled`), false);
    const original = apps;
    const missing = hold("/api/apps/alpha");
    try {
      await page.click('[data-id="alpha"] [data-action="detail"]');
      await eventually(() => missing.seen, "missing detail pending");
      apps = apps.filter(app => app.id !== "alpha");
      missing.release();
      await eventually(() => page.evaluate(`document.querySelector('#app-status').dataset.state === 'failed'`), "detail failure shown");
      assert.match(await page.evaluate(`document.querySelector('#app-status').textContent`), /应用已不存在/);
      assert.equal(await page.evaluate(`document.querySelector('[data-id="alpha"] [data-action="detail"]').disabled`), false);
    } finally { apps = original; missing.release(); }
  });

  await test("saved CPU and memory sorts apply after delayed stats without reopening rows or refetching", async () => {
    const original = apps;
    apps = [makeApp("alpha", "node-a"), makeApp("beta", "node-a")];
    try {
      for (const [mode, sort] of [["cards", "cpu"], ["table", "mem"]]) {
        await page.evaluate(`localStorage.setItem('nre.docker-app.view_mode', '${mode}');
          localStorage.setItem('nre.docker-app.list_prefs', JSON.stringify({sortMode:'${sort}', sortDir:'desc'}))`);
        const gate = hold("/api/apps/stats?agent_id=node-a");
        const firstRequest = requests.length;
        // Only the active layout may own rows, including while stats are pending.
        const expected = (ids) => mode === "cards" ? [ids, []] : [[], ids];
        const order = () => page.evaluate(`[
          [...document.querySelectorAll('#app-list .app-card')].map(row => row.dataset.id),
          [...document.querySelectorAll('#app-table-body tr')].map(row => row.dataset.appRow)
        ]`);
        const row = mode === "cards" ? '[data-id="beta"]' : '[data-app-row="beta"]';
        try {
          await navigate("?agent_id=node-a");
          await eventually(() => gate.seen, "metrics pending");
          assert.deepEqual(await order(), expected(["alpha", "beta"]));
          await page.click(row + ' [data-action="more"]');
          await page.evaluate(`document.querySelector('${row} [data-action="restart"]').focus()`);
        } finally { gate.release(); }
        await page.waitVisible(row + " .micro-stat");
        assert.deepEqual(await order(), expected(["beta", "alpha"]), sort);
        assert.equal(await page.evaluate(`document.activeElement.matches('${row} [data-action="restart"]')`), true);
        assert.equal(await page.visible(row + ' [data-action="stop"]'), true);
        await page.click(`[data-view-mode="${mode === "cards" ? "table" : "cards"}"]`);
        assert.deepEqual(await order(), expected(["beta", "alpha"]).reverse(), "switching preserves metric order and releases the old layout");
        assert.equal(requests.slice(firstRequest).filter((r) => r.path === "/api/apps/stats").length, 1);
      }
    } finally {
      apps = original;
      await page.evaluate("localStorage.removeItem('nre.docker-app.view_mode'); localStorage.removeItem('nre.docker-app.list_prefs')");
    }
  });

  await test("multi-service rows stay one line and keep images searchable", async () => {
    const original = apps;
    apps = [makeApp("sample", "node-a", {
      version:"example/gateway:v1.2.3", services:["gateway", "worker"], ports:[8765],
      service_images:[{name:"gateway",image:"example/gateway:v1.2.3"},{name:"worker",image:"example/worker:latest"}],
    })];
    try {
      await navigate("?agent_id=node-a"); await page.waitVisible('[data-id="sample"]');
      for (const width of [1440, 375]) {
        await page.send("Emulation.setDeviceMetricsOverride", {width,height:1000,deviceScaleFactor:1,mobile:false});
        const layout = await page.evaluate(`(() => {
          const card = document.querySelector('.app-card');
          const r = card.getBoundingClientRect();
          return {search:card.dataset.search, images:card.querySelectorAll('.app-card-image').length, height:r.height, rem:parseFloat(getComputedStyle(document.documentElement).fontSize),
            actions:[...card.querySelectorAll('.app-card-actions button:not([data-action="edit-meta"])')].filter(n=>n.getClientRects().length).map(n=>n.textContent),
            hasEditMeta:Boolean(card.querySelector('.app-secondary-actions button[data-action="edit-meta"]')),
            overflow:document.documentElement.scrollWidth > document.documentElement.clientWidth};
        })()`);
        assert.match(layout.search, /example\/gateway:v1\.2\.3/, "gateway image stays searchable from the row");
        assert.match(layout.search, /example\/worker:latest/, "worker image stays searchable from the row");
        assert.equal(layout.images, 2, "both service versions stay on the card");
        assert.ok(layout.height < layout.rem * 16, `a multi-service app stays one card: ${layout.height}`);
        assert.equal(layout.overflow, false);
        assert.equal(layout.hasEditMeta, true, "quick metadata edit button is present on card");
        assert.deepEqual(layout.actions, ["详情", "更多"]);
        await page.click('[data-id="sample"] [data-action="more"]');
        assert.equal(await page.visible('[data-id="sample"] [data-action="stop"]'), true);
        assert.equal(await page.visible('[data-id="sample"] [data-action="restart"]'), true);
        await page.key("Escape");
        assert.equal(await page.visible('[data-id="sample"] [data-action="stop"]'), false);
        assert.equal(await page.evaluate("document.activeElement.dataset.action"), "more");
        await capture("multi-service-card", width);
      }
    } finally { apps = original; }
  });

  await test("every application row keeps one structure and no inline primary action", async () => {
    const original = apps;
    apps = [
      makeApp("row-running", "node-a", { rules:[{id:"run-entry",enabled:true,domain:"run.example.test",port:8080}] }),
      makeApp("row-stopped", "node-a", { status:"已停止", rules:[{id:"stop-entry",enabled:true,domain:"stop.example.test",port:8080}], actions:[{id:"start",label:"启动"},{id:"delete",label:"删除"}] }),
      makeApp("row-updatable", "node-a", { notice:"有新版本", actions:[{id:"update",label:"更新"},{id:"stop",label:"停止"}] }),
    ];
    try {
      await navigate("?agent_id=node-a"); await page.waitVisible('[data-id="row-running"]');
      const snapshot = await page.evaluate(`(() => {
        const brand = (node) => !(node.classList.contains('ui-btn--secondary') || node.classList.contains('ui-btn--ghost') || node.classList.contains('ui-btn--danger'));
        const rows = [...document.querySelectorAll('#app-list .app-card')];
        return {
          rows: rows.map((row) => ({id:row.dataset.id, status:row.dataset.status, bucket:row.dataset.bucket,
            actions:[...row.querySelectorAll('.app-card-actions button:not([data-action="edit-meta"]), .app-card-actions a')].filter((node) => node.getClientRects().length).map((node) => node.textContent.trim()),
            primaries:[...row.querySelectorAll('.app-card-actions button')].filter((node) => node.getClientRects().length && brand(node)).length,
            updateHint:Boolean(row.querySelector('[data-update-hint]'))})),
          primaries:[...document.querySelectorAll('.ui-btn')].filter((node) => node.getClientRects().length && brand(node)).map((node) => node.textContent.trim()),
        };
      })()`);
      assert.deepEqual(snapshot.rows.map((row) => row.actions), [["详情","更多"],["打开","启动","详情","更多"],["打开","详情","更多"]], `cards keep the shortcut for the state they are in: ${JSON.stringify(snapshot.rows)}`);
      assert.deepEqual(snapshot.rows.map((row) => row.primaries), [0,0,0], `rows never carry a filled primary: ${JSON.stringify(snapshot.rows)}`);
      assert.deepEqual(snapshot.rows.map((row) => row.bucket), ["running","stopped","running"]);
      assert.equal(snapshot.rows.find((row) => row.id === "row-stopped").updateHint, false, "a stopped app without candidates shows no update hint");
      assert.equal(snapshot.rows.find((row) => row.id === "row-updatable").updateHint, true, "only an available candidate produces the update hint");
      assert.deepEqual(snapshot.primaries, ["部署应用"], `the list view keeps exactly one filled primary: ${JSON.stringify(snapshot.primaries)}`);
    } finally { apps = original; }
  });

  await test("inventory chips count exactly the rows each filter shows", async () => {
    const original = apps;
    apps = [
      makeApp("state-running", "node-a"),
      makeApp("state-publishing", "node-a", { status:"发布中", actions:[{id:"delete",label:"删除"}] }),
      makeApp("state-stopped", "node-a", { status:"已停止", actions:[{id:"start",label:"启动"}] }),
      makeApp("state-updatable", "node-a", { meta: { pinned: true }, notice:"有新版本", actions:[{id:"update",label:"更新"}] }),
      makeApp("state-anomaly", "node-a", { status:"异常", notice:"有新版本" }),
    ];
    try {
      await navigate("?agent_id=node-a"); await page.waitVisible('[data-id="state-running"]');
      const read = () => page.evaluate(`(() => ({
        chips:Object.fromEntries([...document.querySelectorAll('#inventory-chips .inventory-chip')].map((chip) => [chip.dataset.filter, Number(chip.querySelector('b').textContent)])),
        rows:[...document.querySelectorAll('#app-list .app-card')].map((row) => ({id:row.dataset.id, bucket:row.dataset.bucket, visible:row.getClientRects().length > 0})),
      }))()`);
      const pick = async (filter) => {
        await page.evaluate(`(() => { const select = document.querySelector('#app-filter'); select.value = ${JSON.stringify(filter)}; select.dispatchEvent(new Event('change', {bubbles:true})); })()`);
        return read();
      };
      const all = await read();
      assert.deepEqual(all.chips, {all:5, running:2, updates:2, stopped:1, fault:1, publishing:1}, `counts cover the applications without filing publishing as stopped: ${JSON.stringify(all.chips)}`);
      assert.deepEqual(all.rows.filter((row) => row.bucket === "publishing").map((row) => row.id), ["state-publishing"], "a publishing app gets its own bucket");
      assert.equal(all.rows[0].id, "state-anomaly", "a pinned update does not bury an active fault");
      for (const filter of ["running","updates","stopped","fault","publishing"]) {
        const state = await pick(filter);
        const shown = state.rows.filter((row) => row.visible).map((row) => row.id);
        assert.equal(shown.length, state.chips[filter], `the ${filter} chip (${state.chips[filter]}) matches ${shown.length} filtered rows`);
      }
      await pick("all");
    } finally { apps = original; }
  });

  await test("search covers application, service, image and HTTP domain", async () => {
    const original = apps;
    apps = [
      makeApp("domain-alpha", "node-a", { rules:[{id:"alpha-entry",enabled:true,domain:"alpha.example.test",port:8080}] }),
      makeApp("domain-beta", "node-a", { status:"已停止", rules:[{id:"beta-entry",enabled:false,domain:"beta.example.test",port:8080}], actions:[{id:"start",label:"启动"}] }),
    ];
    try {
      await navigate("?agent_id=node-a"); await page.waitVisible('[data-id="domain-alpha"]');
      const search = async (query) => {
        await page.evaluate(`(() => { const input = document.querySelector('#app-search'); input.value = ${JSON.stringify(query)}; input.dispatchEvent(new Event('input', {bubbles:true})); })()`);
        return page.evaluate(`[...document.querySelectorAll('#app-list .app-card')].filter((row) => row.getClientRects().length).map((row) => row.dataset.id)`);
      };
      assert.deepEqual(await search("alpha.example.test"), ["domain-alpha"], "an enabled HTTP domain is searchable");
      assert.deepEqual(await search("beta.example.test"), ["domain-beta"], "a disabled entry's domain stays searchable");
      assert.deepEqual(await search("nginx"), ["domain-beta","domain-alpha"], "image text stays searchable, with the app that needs attention first");
      assert.deepEqual(await search("NGINX   :8080 alpha"), ["domain-alpha"]);
      assert.equal(await page.evaluate("document.querySelector('#inventory-chips [data-filter=stopped] b').textContent"), "0");
      await page.click("#app-search");
      await page.key("Enter");
      assert.equal(await page.evaluate("document.activeElement.dataset.id"), "domain-alpha");
      await page.click("#inventory-reset");
      assert.equal(await page.evaluate("document.activeElement.id"), "app-search");
      assert.equal(await page.evaluate("document.querySelector('#inventory-chips [data-filter=stopped] b').textContent"), "1");
      assert.deepEqual(await search("missing-image"), []);
      await page.click("#app-no-results button");
      assert.equal(await page.evaluate("document.activeElement.id"), "app-search");
      assert.equal(await page.evaluate("document.querySelector('#app-search').value"), "");
      await page.click("#batch-mode-toggle");
      await page.click("#batch-select-all");
      await search("domain-alpha");
      assert.match(await page.evaluate("document.querySelector('#batch-count').textContent"), /已选 2 项.*1 项已隐藏/);
      await page.click("#batch-restart");
      await page.waitVisible("#confirm-dialog");
      assert.match(await page.evaluate("document.querySelector('#confirm-impact').textContent"), /domain-beta.*隐藏/);
      await page.click("#confirm-cancel");
      await page.click("#batch-exit");
      await search("");
      await page.evaluate(`(() => { const sort = document.querySelector('#app-sort'); sort.value = 'name'; sort.dispatchEvent(new Event('change')); })()`);
      assert.deepEqual(await search("nginx"), ["domain-alpha", "domain-beta"], "manual card sort is not regrouped by attention");
      for (const width of [1440, 768, 390]) {
        await page.send("Emulation.setDeviceMetricsOverride", { width, height:900, deviceScaleFactor:1, mobile:false });
        await search("domain-alpha");
        await page.click('[data-view-mode="table"]');
        const target = '[data-app-row="domain-alpha"] [data-action="detail"]';
        await page.click(target);
        await page.waitVisible("#detail-back");
        await page.click("#detail-back");
        await page.waitVisible(target);
        assert.equal(await page.evaluate(`document.activeElement.matches('${target}')`), true);
        assert.equal(await page.evaluate("document.querySelector('#app-search').value"), "domain-alpha");
        assert.equal(await page.visible('[data-app-row="domain-beta"]'), false);
        await page.click('[data-view-mode="cards"]');
      }
      await page.evaluate("localStorage.removeItem('nre.docker-app.list_prefs')");
      await page.send("Emulation.setDeviceMetricsOverride", { width:1440, height:900, deviceScaleFactor:1, mobile:false });
    } finally { apps = original; }
  });

  await test("an empty node keeps an actionable work area instead of a blank column", async () => {
    const original = apps;
    apps = [];
    try {
      // The idle work area is a desktop surface: below 1024px the list owns the screen.
      await page.send("Emulation.setDeviceMetricsOverride", {width:1440,height:900,deviceScaleFactor:1,mobile:false});
      await navigate("?agent_id=node-a"); await page.waitVisible("#app-empty");
      const workArea = await page.evaluate(`(() => {
        const panel = document.querySelector('#detail-idle');
        const brand = (node) => !(node.classList.contains('ui-btn--secondary') || node.classList.contains('ui-btn--ghost') || node.classList.contains('ui-btn--danger'));
        const actions = [...panel.querySelectorAll('.idle-actions button')].filter((node) => node.getClientRects().length);
        return {
          visible:Boolean(panel.getClientRects().length),
          sections:[...panel.querySelectorAll('.idle-panel h3')].map((node) => node.textContent.trim()),
          actions:actions.map((node) => node.textContent.trim()),
          primaries:actions.filter(brand).length,
          emptyGuide:Boolean(document.querySelector('#app-empty').getClientRects().length),
          chipsHidden:document.querySelector('#inventory-chips').hidden,
        };
      })()`);
      assert.equal(workArea.visible, true, "the idle overview stays visible when the node has no applications");
      assert.equal(workArea.emptyGuide, true, "the list column still offers the empty-state guide");
      assert.deepEqual(workArea.sections, ["需要关注","节点","快速开始"], `the work area keeps its three regions: ${JSON.stringify(workArea.sections)}`);
      assert.deepEqual(workArea.actions, ["部署应用","清理磁盘"], `at least two actionable entries: ${JSON.stringify(workArea.actions)}`);
      assert.equal(workArea.primaries, 0, "the empty work area adds no second filled primary");
      assert.equal(workArea.chipsHidden, true, "no status band without applications");
      await capture("empty-node-work-area", 1440);
    } finally { apps = original; }
  });

  await test("returning from detail keeps the list selection and focus", async () => {
    await navigate("?agent_id=node-a"); await page.waitVisible('[data-id="alpha"]');
    await page.click('[data-id="alpha"] [data-action="detail"]'); await page.waitVisible("#app-detail");
    assert.equal(await page.evaluate(`document.querySelector('[data-id="alpha"]').dataset.selected`), "true", "the opened row is marked selected");
    await page.click("#detail-back"); await page.waitVisible("#app-list");
    const restored = await page.evaluate(`({selected:document.querySelector('[data-id="alpha"]').dataset.selected, current:document.querySelector('[data-id="alpha"]').getAttribute('aria-current'), focus:document.activeElement && document.activeElement.dataset ? document.activeElement.dataset.action || "" : ""})`);
    assert.equal(restored.selected, "true", "the row keeps its selection marker after returning");
    assert.equal(restored.current, "true", "the selection survives as aria-current");
    assert.equal(restored.focus, "detail", "focus returns to the row action");
  });

  await test("a reload restores the current application and section", async () => {
    await page.send("Emulation.setDeviceMetricsOverride", {width:1440,height:900,deviceScaleFactor:1,mobile:false});
    await navigate("?agent_id=node-a"); await page.waitVisible('[data-id="alpha"]');
    await page.click('[data-id="alpha"] [data-action="detail"]'); await page.waitVisible("#app-detail");
    await page.click('#detail-nav [data-section="compose"]'); await page.waitVisible("#compose-form textarea");
    const addressed = await page.evaluate(`location.search`);
    assert.match(addressed, /[?&]app=alpha(&|$)/, `the detail target is addressable: ${addressed}`);
    assert.match(addressed, /[?&]section=compose(&|$)/, `the open section is addressable: ${addressed}`);
    const documents = page.navigations;
    await page.send("Page.reload", {ignoreCache:true});
    await eventually(() => page.navigations > documents, "the reload commits a new document");
    await eventually(async () => {
      try {
        return await page.evaluate(`document.querySelector('#app-detail')?.getClientRects().length > 0 && document.querySelector('[data-section-panel="compose"]')?.getClientRects().length > 0`);
      } catch (_error) { return false; }
    }, "the reload restores the application and its section");
    assert.equal(await page.evaluate(`document.querySelector('#detail-title').textContent`), "alpha");
    assert.equal(await page.evaluate(`document.querySelector('[data-id="alpha"]').dataset.selected`), "true", "the restored row is marked selected");
    await page.click("#detail-back"); await page.waitVisible("#app-list");
    const cleared = await page.evaluate(`location.search`);
    assert.ok(!/[?&]app=/.test(cleared), `returning to the list drops the detail target: ${cleared}`);
  });
  await test("node menu keeps search, filters and names visible beside the navigation", async () => {
    const original = agents.map(agent=>({...agent}));
    Object.assign(agents[0], {name:"debian-jnp12",last_seen_at:new Date().toISOString()});
    Object.assign(agents[1], {name:"zouter-hk",last_seen_at:new Date().toISOString()});
    try {
      for (const width of [1440, 961, 960, 721, 375]) {
        await page.send("Emulation.setDeviceMetricsOverride", {width,height:1000,deviceScaleFactor:1,mobile:false});
        await navigate("?agent_id=node-a"); await page.click('.agent-search-select__trigger');
        await eventually(()=>page.visible('[data-agent-id="node-a"] .agent-search-select__engine'), "node engine badges loaded");
        const layout = await page.evaluate(`(async () => {
          const dropdown = document.querySelector('.agent-search-select__dropdown');
          await Promise.all(dropdown.getAnimations().map(animation => animation.finished));
          const menu = dropdown.getBoundingClientRect();
          const pane = document.querySelector('.console-main-wrap').getBoundingClientRect();
          const trigger = document.querySelector('.agent-search-select__trigger').getBoundingClientRect();
          const name = document.querySelector('[data-agent-id="node-a"] .agent-search-select__option-name');
          const hits = [dropdown.querySelector('input'), dropdown.querySelector('[data-status]'), name, dropdown.querySelector('[data-sort]')].every(el => {
            const rect = el.getBoundingClientRect();
            return el.contains(document.elementFromPoint(rect.left + 5, rect.top + rect.height / 2));
          });
          return {left:menu.left,right:menu.right,width:menu.width,client:document.documentElement.clientWidth,paneLeft:pane.left,triggerLeft:trigger.left,hits,nameHeight:name.getBoundingClientRect().height,lineHeight:parseFloat(getComputedStyle(name).lineHeight),nameWidth:name.clientWidth,nameScroll:name.scrollWidth};
        })()`);
        assert.ok(layout.left >= 0 && layout.right <= layout.client, `menu stays within viewport: ${JSON.stringify(layout)}`);
        assert.ok(layout.left >= layout.paneLeft && layout.hits, `sidebar must not clip menu controls at ${width}: ${JSON.stringify(layout)}`);
        assert.ok(Math.abs(layout.left - layout.triggerLeft) <= 1, "menu opens from the same edge as the node selector");
        if (width >= 721) assert.ok(layout.width >= 400, "desktop dropdown is wider than the compact trigger");
        assert.ok(layout.nameHeight <= layout.lineHeight + 1 && layout.nameScroll <= layout.nameWidth, `ordinary node names fit on one line at ${width}: ${JSON.stringify(layout)}`);
        await capture("node-menu", width);
      }
      await page.send("Emulation.setDeviceMetricsOverride", {width:740,height:320,deviceScaleFactor:1,mobile:false});
      const landscape = await page.evaluate(`(() => {
        const menu = document.querySelector('.agent-search-select__dropdown');
        menu.scrollTop = menu.scrollHeight;
        const sort = menu.querySelector('[data-sort]');
        const rect = sort.getBoundingClientRect();
        return {
          bottom: menu.getBoundingClientRect().bottom,
          navTop: document.querySelector('.console-sidebar').getBoundingClientRect().top,
          reachable: sort.contains(document.elementFromPoint(rect.left + 5, rect.top + rect.height / 2))
        };
      })()`);
      assert.ok(landscape.bottom <= landscape.navTop && landscape.reachable, `bottom navigation must not cover sorting: ${JSON.stringify(landscape)}`);
      await page.click('.agent-search-select__sort [data-sort="name"]');
      await page.key("Escape");
      assert.ok(await page.evaluate(`document.activeElement.matches('.agent-search-select__trigger[aria-expanded="false"]')`));
      await page.key("Enter");
      await page.waitVisible('.agent-search-select__search-input');
      await page.send("Input.insertText", {text:"zouter"});
      await page.key("ArrowDown");
      assert.equal(await page.evaluate("document.activeElement.dataset.agentId"), "node-b");
      await page.key("Enter");
      await page.waitVisible('[data-id="bravo"]');
      assert.equal(await page.evaluate("document.querySelector('#agent-select').value"), "node-b");
    } finally {
      agents.splice(0, agents.length, ...original);
      await page.send("Emulation.setDeviceMetricsOverride", {width:1440,height:1000,deviceScaleFactor:1,mobile:false});
    }
  });
  await test("background image checks update the card without reloading the page", async () => {
    const original = apps;
    const writesBefore = requests.filter((request) => request.method !== "GET").length;
    apps = [makeApp("sample", "node-a", {image_checking:true})];
    try {
      await navigate("?agent_id=node-a"); await page.waitVisible('[data-id="sample"]');
      apps = [makeApp("sample", "node-a", {notice:"有新版本",actions:[{id:"update",label:"更新"}]})];
      await eventually(() => page.visible('[data-id="sample"] [data-update-hint]'), "background result appears on the card");
      assert.equal(await page.visible("#app-detail"), false);
      assert.equal(requests.filter(request=>request.method!=="GET").length, writesBefore, "a background image check writes nothing");
    } finally { apps = original; }
  });

  await test("image check refresh does not show a second detail loading banner", async () => {
    const original = apps;
    apps = [makeApp("sample", "node-a", {image_checking:true})];
    try {
      await navigate("?agent_id=node-a"); await page.waitVisible('[data-id="sample"]');
      await page.click('[data-id="sample"] [data-action="detail"]'); await page.waitVisible("#app-detail");
      assert.equal(await page.evaluate(`document.querySelector('#app-status').hidden`), true);
      apps = [makeApp("sample", "node-a", {notice:"有新版本",actions:[{id:"update",label:"更新"}]})];
      await eventually(() => page.visible('#detail-overview [data-action="update"]'), "quiet detail refresh");
      assert.doesNotMatch(await page.evaluate(`document.querySelector('#app-status').textContent || ""`), /正在读取/);
      assert.equal(await page.evaluate(`document.querySelector('[data-id="sample"] [data-action="detail"]').textContent`), "详情");
      assert.ok(requests.filter((request) => request.path === "/api/apps/sample").length >= 2, "background check still refetches detail");
    } finally { apps = original; }
  });

  await test("no selection and explicit node states", async () => {
    await navigate(); await page.waitVisible("#app-node-empty");
    await page.selectAgent("node-a"); await page.waitVisible('[data-id="alpha"]');
    assert.equal(await page.evaluate(`document.querySelector('#engine-status').dataset.ready`), "true");
    await page.selectAgent("failed"); await page.waitVisible("#app-detection-failed");
    assert.equal(await page.evaluate(`document.querySelector('#engine-status').dataset.ready`), "false", "ready-to-failed transition clears the success state");
    for (const [id, panel] of [["offline", "#app-offline"], ["unavailable", "#app-execution-unavailable"], ["failed", "#app-detection-failed"], ["denied", "#app-node-denied"], ["missing", "#engine-guide"]]) {
      await page.selectAgent(id); await page.waitVisible(panel);
      assert.equal(await page.visible("#engine-guide"), id === "missing", `install guide only for confirmed missing: ${id}`);
      assert.equal(await page.visible("#app-workspace"), false);
    }
    assert.equal(requests.filter((r) => r.path === "/api/apps" && ["offline", "unavailable", "failed", "denied", "missing"].includes(r.agent)).length, 0);
  });

  await test("zero, one, many apps and deployment/detail paths", async () => {
    await page.selectAgent("node-a"); await page.waitVisible('[data-id="alpha"]');
    assert.equal(await page.evaluate(`document.querySelectorAll('#app-list .app-card').length`), 3);
    assert.ok(await page.visible("#deploy-toggle"));
    assert.equal(await page.evaluate(`document.querySelector('#engine-status').hidden`), true);
    assert.equal(await page.evaluate(`document.querySelector('#engine-status').dataset.ready`), "true");
    assert.ok(await page.evaluate(`document.querySelector('.agent-search-select__engine')?.textContent === '引擎就绪'`), "ready engine stays on the picker");
    assert.equal(await page.evaluate(`document.querySelector('#app-list').textContent.includes('27.1.1')`), false);
    await page.click('[data-id="alpha"] [data-action="detail"]'); await page.waitVisible("#app-detail");
    assert.match(await page.evaluate(`document.querySelector('#detail-context').textContent`), /节点 A.*alpha/);
    await page.click("#detail-back"); await page.waitVisible("#app-list");
    await page.selectAgent("node-b"); await page.waitVisible('[data-id="bravo"]');
    assert.equal(await page.evaluate(`document.querySelectorAll('#app-list .app-card').length`), 1);
    apps = apps.filter((app) => app.agent_id !== "node-b");
    await page.click("#workspace-refresh"); await page.waitVisible("#app-empty");
    await page.click("#deploy-toggle"); await page.waitVisible("#create-form");
    await closeDraft();
    apps.push(makeApp("bravo", "node-b"));
  });

  await test("old detail cannot replace a new app or node", async () => {
    await page.selectAgent("node-a"); await page.waitVisible('[data-id="alpha"]');
    const first = hold("/api/apps/alpha");
    await page.click('[data-id="alpha"] [data-action="detail"]');
    await eventually(() => first.seen, "held alpha detail");
    await page.click('[data-id="beta"] [data-action="detail"]'); await page.waitVisible("#app-detail");
    first.release(); await delay(150);
    assert.equal(await page.evaluate(`document.querySelector('#detail-title').textContent`), "beta");
    await page.click("#detail-back");
    const second = hold("/api/apps/alpha");
    await page.click('[data-id="alpha"] [data-action="detail"]'); await eventually(() => second.seen, "held node A detail");
    await page.selectAgent("node-b"); await page.waitVisible('[data-id="bravo"]');
    second.release(); await delay(150);
    assert.equal(await page.visible("#app-detail"), false);
    assert.equal(await page.visible('[data-id="alpha"]'), false);
  });

  await test("late engine and list responses preserve current node", async () => {
    const engine = hold("/api/engine?agent_id=node-a");
    await page.selectAgent("node-a"); await eventually(() => engine.seen, "held engine");
    await page.selectAgent("node-b"); await page.waitVisible('[data-id="bravo"]');
    engine.release(); await delay(150);
    assert.equal(await page.evaluate(`document.querySelector('#agent-select').value`), "node-b");
    assert.equal(await page.visible('[data-id="alpha"]'), false);
    const list = hold("/api/apps?agent_id=node-a");
    await page.selectAgent("node-a"); await eventually(() => list.seen, "held list");
    await page.selectAgent("node-b"); await page.waitVisible('[data-id="bravo"]');
    list.release(); await delay(150);
    assert.equal(await page.visible('[data-id="alpha"]'), false);
  });

  await test("late detail cannot replace a deployment page or clear its input", async () => {
    await page.selectAgent("node-a"); await page.waitVisible('[data-id="alpha"]');
    const pending = hold("/api/apps/alpha");
    await page.click('[data-id="alpha"] [data-action="detail"]');
    await eventually(() => pending.seen, "held detail before deployment navigation");
    await page.click("#deploy-toggle"); await page.waitVisible("#create-form");
    const draft = 'services:\n  draft:\n    image: nginx:1.27\n';
    await page.click('#create-form input[name="id"]');
    await page.send("Input.insertText", { text: "draft-race" });
    await page.click('#create-form textarea[name="compose"]');
    await page.send("Input.insertText", { text: draft });
    pending.release(); await delay(150);
    assert.ok(await page.visible("#create-form"), "deployment must remain visible after the old detail responds");
    assert.equal(await page.visible("#app-detail"), false);
    assert.equal(await page.evaluate(`document.querySelector('#create-form input[name="id"]').value`), "draft-race");
    assert.equal(await page.evaluate(`document.querySelector('#create-form textarea[name="compose"]').value`), draft);
    assert.equal(requests.filter((r) => r.method !== "GET" && r.path !== "/api/apps/preview").length, 0);
    await closeDraft();
  });

  await test("long labels and all actions stay separate across representative widths", async () => {
    await page.selectAgent("node-a"); await page.waitVisible('[data-id="alpha"]');
    for (const width of [375, 721, 768, 1024, 1440]) {
      await page.send("Emulation.setDeviceMetricsOverride", { width, height: 900, deviceScaleFactor: 1, mobile: false });
      assert.ok(await page.evaluate(`document.documentElement.scrollWidth <= document.documentElement.clientWidth + 1`), `no page overflow at ${width}`);
      const grid = await page.evaluate(`(() => {
        const cards = Array.from(document.querySelectorAll('#app-list .app-card')).map((node) => Math.round(node.getBoundingClientRect().top));
        const rows = new Set(cards).size;
        const refresh = document.querySelector('#workspace-refresh').getBoundingClientRect();
        const picker = document.querySelector('.agent-search-select__trigger').getBoundingClientRect();
        return {count: cards.length, rows, refreshWidth: refresh.width, pickerWidth: picker.width};
      })()`);
      assert.ok(grid.refreshWidth < grid.pickerWidth, `refresh is not a stretched primary at ${width}: ${JSON.stringify(grid)}`);
      assert.ok(grid.rows >= Math.ceil(grid.count / 3), `applications stay in a compact card wall at ${width}: ${JSON.stringify(grid)}`);
      const bounds = await page.evaluate(`(() => {
        const client = document.documentElement.clientWidth;
        return {client, scroll: document.documentElement.scrollWidth, controls: Array.from(document.querySelectorAll('.agent-search-select__trigger, #deploy-toggle, #workspace-refresh, #app-list .app-card')).map(n => {
          const r = n.getBoundingClientRect(); return {id:n.id || n.className, left:r.left, right:r.right, height:r.height};
        })};
      })()`);
      assert.ok(bounds.controls.every((r) => r.left >= 0 && r.right <= bounds.client), `all controls within ${width}px: ${JSON.stringify(bounds)}`);
      const contents = await page.evaluate(`(() => {
        const card = document.querySelector(${JSON.stringify(`[data-id="${longApp.id}"]`)});
        const rects = (selector) => Array.from(card.querySelectorAll(selector)).filter(n => n.getClientRects().length).map(n => {
          const r = n.getBoundingClientRect();
          return {text:n.textContent, action:n.dataset.action || "", left:r.left, right:r.right, top:r.top, bottom:r.bottom};
        });
        return {labels:rects('.app-card-title-row, .app-card-meta, .app-port, .app-card-url'), buttons:rects('.app-card-actions button, .app-card-actions a')};
      })()`);
      assert.deepEqual(contents.buttons.filter((button) => button.action !== "edit-meta").map((button) => button.text), ["打开", "详情", "更多"]);
      const overlaps = (a, b) => a.left < b.right && a.right > b.left && a.top < b.bottom && a.bottom > b.top;
      for (const label of contents.labels) {
        for (const button of contents.buttons) assert.equal(overlaps(label, button), false, `label/action overlap at ${width}: ${JSON.stringify({ label, button })}`);
      }
      contents.buttons.forEach((button, index) => {
        for (const other of contents.buttons.slice(index + 1)) assert.equal(overlaps(button, other), false, `actions overlap at ${width}`);
      });
      bounds.contents = contents;
      (evidence.layout ||= []).push({ width, ...bounds });
      await page.evaluate("window.scrollTo(0, 0)");
      const screenshot = await page.send("Page.captureScreenshot", { format: "png", captureBeyondViewport: false });
      const screenshotRef = `dist/docker-app-ui-validation/workspace/list-${width}.png`;
      await mkdir(dirname(resolve(repo, screenshotRef)), { recursive: true });
      await writeFile(resolve(repo, screenshotRef), Buffer.from(screenshot.data, "base64"));
      (evidence.screenshots ||= []).push({ ref: screenshotRef, width, theme: "light", scenario: "fixture-list" });
      await page.click(`[data-id="${longApp.id}"] [data-action="detail"]`); await page.waitVisible("#app-detail");
      assert.equal(await page.evaluate(`document.querySelector('#detail-title').textContent`), longApp.id);
      assert.ok(await page.evaluate(`document.documentElement.scrollWidth <= document.documentElement.clientWidth + 1`), `detail does not overflow at ${width}`);
      await page.click("#detail-back");
    }
  });

  await test("pending workspace refresh never restores detail over a newer navigation", async () => {
    for (const destination of ["create", "cancel-create", "list", "beta", "node-b", "compose"]) {
      await navigate("?agent_id=node-a"); await page.waitVisible('[data-id="alpha"]');
      await page.click('[data-id="alpha"] [data-action="detail"]'); await page.waitVisible("#app-detail");
      const pending = hold("/api/apps?agent_id=node-a&refresh=1");
      await page.click("#workspace-refresh"); await eventually(() => pending.seen, `held detail refresh for ${destination}`);
      if (destination === "compose") {
        await page.click('#detail-nav [data-section="compose"]');
      } else {
        await page.click("#detail-back");
        if (destination === "create" || destination === "cancel-create") {
          await page.click("#deploy-toggle"); await page.waitVisible("#create-form");
          await page.click('#create-form input[name="id"]');
          await page.send("Input.insertText", { text: "refresh-draft" });
          await page.click('#create-form textarea[name="compose"]');
          await page.send("Input.insertText", { text: "services:\n  draft:\n    image: nginx:1.27\n" });
          if (destination === "cancel-create") await closeDraft();
        } else if (destination === "beta") {
          // A newer list refresh supplies the next application while the first stays held.
          gates.delete("/api/apps?agent_id=node-a&refresh=1");
          await page.evaluate(`window.previousBeta = document.querySelector('[data-id="beta"]')`);
          await page.click("#workspace-refresh");
          await eventually(() => page.evaluate("!window.previousBeta.isConnected"), "new list replaces the retained cards");
          await page.waitVisible('[data-id="beta"]');
          await page.click('[data-id="beta"] [data-action="detail"]'); await page.waitVisible("#app-detail");
        } else if (destination === "node-b") {
          await page.selectAgent("node-b"); await page.waitVisible('[data-id="bravo"]');
        }
      }
      const detailReads = requests.filter((r) => r.path === "/api/apps/alpha").length;
      pending.release(); await delay(150);
      assert.equal(requests.filter((r) => r.path === "/api/apps/alpha").length, detailReads, `stale refresh must not issue a new alpha detail read after ${destination}`);
      if (destination === "create") {
        assert.ok(await page.visible("#create-form"));
        assert.equal(await page.visible("#app-detail"), false);
        assert.equal(await page.evaluate(`document.querySelector('#create-form input[name="id"]').value`), "refresh-draft");
        assert.equal(await page.evaluate(`document.querySelector('#create-form textarea[name="compose"]').value`), "services:\n  draft:\n    image: nginx:1.27\n");
      } else if (destination === "beta") {
        assert.equal(await page.evaluate(`document.querySelector('#detail-title').textContent`), "beta");
      } else if (destination === "compose") {
        assert.ok(await page.visible("#compose-form"));
        assert.equal(await page.evaluate(`document.querySelector('#detail-title').textContent`), "alpha");
      } else {
        assert.equal(await page.visible("#app-detail"), false, `detail stays closed after ${destination}`);
        assert.equal(await page.visible("#create-form"), false);
        if (destination === "node-b") assert.equal(await page.evaluate(`document.querySelector('#agent-select').value`), "node-b");
      }
    }
    assert.equal(requests.filter((r) => r.method !== "GET" && r.path !== "/api/apps/preview").length, 0, "refresh and navigation never mutate");
    await navigate("?agent_id=node-a"); await page.waitVisible('[data-id="alpha"]');
  });

  await test("confirmation Escape and cancel never mutate", async () => {
    await page.click('[data-id="alpha"] [data-action="detail"]'); await page.waitVisible("#app-detail");
    for (const dismiss of ["cancel", "escape", "cancel"]) {
      await page.click('#detail-overview [data-action="delete"]'); await page.waitVisible("#confirm-dialog");
      assert.equal(await page.evaluate(`document.activeElement.id`), "confirm-cancel");
      assert.equal(await page.evaluate(`document.querySelector('#app-status').dataset.state`), "confirming");
      if (dismiss === "escape") await page.key("Escape"); else await page.click("#confirm-cancel");
      await eventually(async () => !(await page.visible("#confirm-dialog")), "dialog closed");
      await eventually(() => page.evaluate(`document.querySelector('#app-status').dataset.state === 'cancelled' && !document.querySelector('.agent-search-select__trigger').disabled`), "cancellation finished");
      assert.equal(await page.evaluate(`document.activeElement.dataset.action`), "delete");
    }
    assert.equal(requests.filter((r) => r.method !== "GET" && r.path !== "/api/apps/preview").length, 0, "workspace navigation and cancelled dialogs issue zero mutations");
  });

  await test("scoped per-app busy isolates target app while keeping nav/search/other apps interactive", async () => {
    const deletion = hold("/api/apps/alpha/delete");
    await page.click('#detail-overview [data-action="delete"]'); await page.waitVisible("#confirm-dialog");
    await page.click("#confirm-ok"); await eventually(() => deletion.seen, "confirmed deletion");
    assert.equal(await page.evaluate(`document.querySelector('#app-detail')?.dataset.appBusy`), "true", "target app detail is locally busy");
    assert.equal(await page.evaluate(`document.querySelector('#detail-overview [data-action="delete"]')?.disabled`), true, "target app action is disabled while in flight");
    assert.equal(await page.evaluate(`document.querySelector('.agent-search-select__trigger').disabled`), false, "node picker stays interactive");
    assert.equal(await page.evaluate(`document.querySelector('#app-search').disabled`), false, "search input stays interactive");
    assert.equal(await page.evaluate(`document.querySelector('#nav-tab-resources').disabled`), false, "top navigation stays interactive");
    assert.equal(await page.evaluate(`document.querySelector('#app-list .app-card[data-id="beta"] button')?.disabled`), false, "other app cards stay interactive");
    assert.equal(await page.evaluate(`document.querySelector('#app-status').dataset.state`), "running");
    deletion.release(); await page.waitVisible('[data-id="beta"]');
    await eventually(() => page.evaluate(`document.querySelector('#app-status').dataset.state === 'succeeded'`), "success feedback");
    assert.equal(await page.evaluate(`Boolean(document.querySelector('#app-detail')?.dataset.appBusy)`), false);
    await page.click('[data-id="beta"] [data-action="detail"]'); await page.waitVisible("#app-detail");
    await page.click('#detail-overview [data-action="delete"]'); await page.waitVisible("#confirm-dialog");
    await page.key("Escape"); await eventually(async () => !(await page.visible("#confirm-dialog")), "reopened dialog cancelled");
    await eventually(() => page.evaluate(`!document.querySelector('#app-detail')?.dataset.appBusy`), "cancelled operation controls restored");
    assert.equal(requests.filter((r) => r.method === "POST" && r.path !== "/api/apps/preview").length, 1);
    await page.click('#detail-overview [data-action="delete"]'); await page.waitVisible("#confirm-dialog"); await page.click("#confirm-ok");
    await eventually(() => page.evaluate(`document.querySelector('#app-status').dataset.state === 'failed'`), "failure feedback");
    assert.match(await page.evaluate(`document.querySelector('#app-status').textContent`), /删除失败/);
    assert.equal(requests.filter((r) => r.method === "POST" && r.path !== "/api/apps/preview").length, 2);
  });
  await test("detail keeps one primary, one danger area and the image update entry", async () => {
    const original = apps;
    apps = [makeApp("detail-shell", "node-a", {
      service_images:[{name:"web",image:"nginx:1.27",tag:"1.27",update:true,default_tag:"1.28",candidates:[{tag:"1.28"}],ignored:[]}],
      actions:[{id:"update",label:"更新"},{id:"stop",label:"停止"},{id:"restart",label:"重启"},{id:"rollback",label:"回滚"},{id:"delete",label:"删除"}],
      rules:[{ref:"entry",enabled:true,domain:"detail.example.test",port:8080}],
    })];
    try {
      await navigate("?agent_id=node-a"); await page.waitVisible('[data-id="detail-shell"]');
      await page.click('[data-id="detail-shell"] [data-action="detail"]'); await page.waitVisible("#app-detail");
      assert.equal(await page.evaluate(`document.activeElement.id`), "detail-title", "opening the detail moves focus to its heading");
      const shell = await page.evaluate(`(() => {
        const head = document.querySelector('.detail-head-actions');
        const filled = (node) => !(node.classList.contains('ui-btn--secondary') || node.classList.contains('ui-btn--ghost') || node.classList.contains('ui-btn--danger-soft') || node.classList.contains('ui-btn--danger'));
        const visible = (node) => node.getClientRects().length > 0;
        const detail = document.querySelector('#app-detail');
        const deletes = [...detail.querySelectorAll('[data-action="delete"]')];
        const updates = [...detail.querySelectorAll('[data-action="update"]')];
        return {
          headPrimaries:[...head.querySelectorAll('.ui-btn')].filter((node) => visible(node) && filled(node)).map((node) => node.textContent.trim()),
          stopClass:document.querySelector('#detail-stop').className,
          deleteCount:deletes.length,
          deleteInDanger:deletes.length > 0 && deletes.every((node) => Boolean(node.closest('.overview-danger'))),
          updateInServices:updates.length === 1 && updates.every((node) => Boolean(node.closest('.overview-block--services'))),
          overviewPrimaries:[...detail.querySelectorAll('#detail-overview .ui-btn')].filter((node) => visible(node) && filled(node)).map((node) => node.textContent.trim()),
          stopShape:(() => {
            const a = getComputedStyle(document.querySelector('#detail-stop'));
            const b = getComputedStyle(document.querySelector('#detail-restart'));
            const stop = document.querySelector('#detail-stop');
            return {
              base:stop.classList.contains('ui-btn'),
              same:[a.borderRadius, a.paddingTop, a.paddingLeft, a.fontSize, a.display].join('|') === [b.borderRadius, b.paddingTop, b.paddingLeft, b.fontSize, b.display].join('|'),
            };
          })(),
          rollbackInServices:[...detail.querySelectorAll('[data-action="rollback"]')].every((node) => Boolean(node.closest('.overview-block--services'))),
          facts:detail.querySelectorAll('#detail-overview .overview-facts .overview-fact').length,
          serviceRows:detail.querySelectorAll('#detail-overview .overview-service').length,
        };
      })()`);
      assert.deepEqual(shell.headPrimaries, ["打开"], `the detail header keeps exactly one filled primary: ${JSON.stringify(shell)}`);
      assert.match(shell.stopClass, /ui-btn--danger-soft/, "stop stays a secondary danger action");
      assert.equal(shell.deleteCount, 1, `delete appears once: ${JSON.stringify(shell)}`);
      assert.equal(shell.deleteInDanger, true, "delete lives in the danger area");
      assert.equal(shell.updateInServices, true, "the service image block is the only image update entry");
      assert.deepEqual(shell.overviewPrimaries, [], `the detail header keeps the only filled primary: ${JSON.stringify(shell)}`);
      assert.equal(shell.stopShape.base, true, "stop keeps the kit button base class");
      assert.equal(shell.stopShape.same, true, `stop keeps the header control shape instead of native styling: ${JSON.stringify(shell.stopShape)}`);
      assert.equal(shell.rollbackInServices, true, "rollback stays with the service images");
      assert.equal(shell.facts, 4, "the fact band replaces the statistic cards");
      assert.equal(shell.serviceRows, 1);
      assert.equal(await page.evaluate(`document.querySelectorAll('#detail-overview .overview-stats').length`), 0, "no statistic cards remain");
      await page.click("#detail-back"); await page.waitVisible("#app-list");
      assert.equal(await page.evaluate(`document.activeElement.closest("[data-id]")?.dataset.id`), "detail-shell", "returning restores focus on the application row");
    } finally { apps = original; }
  });

  await test("HTTP ingress reports invalid domains and ports beside their fields without a request", async () => {
    const original = apps;
    apps = [makeApp("http-target", "node-a", { ports:[8080], rules:[{ref:"entry-http",domain:"http.example.test",port:8080,enabled:true}], actions:[{id:"stop",label:"停止"},{id:"delete",label:"删除"}] })];
    try {
    await navigate("?agent_id=node-a"); await page.waitVisible('[data-id="http-target"]');
    await page.click('[data-id="http-target"] [data-action="detail"]'); await page.waitVisible("#app-detail");
    await page.click('#detail-nav [data-section="http"]'); await page.waitVisible(".http-form");
    const ruleChrome = await page.evaluate(`(() => {
      const row = document.querySelector('#detail-http .http-rules li');
      if (!row) return null;
      const open = row.querySelector('.http-rule-actions a.http-rule-open');
      return {
        open:open ? open.getAttribute('href') : "",
        copy:Boolean(row.querySelector('.http-rule-actions button[aria-label="复制入口域名"]')),
        remove:Boolean(row.querySelector('.http-rule-actions [data-action="delete-http"]')),
        enabled:row.dataset.enabled,
        port:row.textContent.includes('8080'),
      };
    })()`);
    assert.deepEqual([ruleChrome?.open, ruleChrome?.copy, ruleChrome?.remove, ruleChrome?.enabled, ruleChrome?.port], ["https://http.example.test", true, true, "true", true], `the entry row keeps open, copy and delete: ${JSON.stringify(ruleChrome)}`);
    const posts = () => requests.filter((r) => r.method === "POST").length;
    const before = posts();
    const typeDomain = (value) => page.evaluate(`(() => {const field=document.querySelector('.http-form input[name="domain"]'); field.value=${JSON.stringify(value)}; field.dispatchEvent(new Event('input',{bubbles:true}));})()`);
    const submit = () => page.click('.http-form button[type="submit"]');
    const fieldError = () => page.evaluate(`document.querySelector('#http-rule-form .ui-error-text')?.textContent || ''`);
    for (const [value, expected] of [["", /请填写入口域名/], ["bad domain.test", /不能包含空格/], ["http://bad_host.test", /格式不正确/], ["ftp://app.example.test", /只支持 http/]]) {
      await typeDomain(value);
      await submit();
      await eventually(async () => expected.test(await fieldError()), `field error for ${JSON.stringify(value)}`);
      assert.equal(await page.evaluate(`document.querySelector('.http-form input[name="domain"]').getAttribute('aria-invalid')`), "true", `domain is marked invalid for ${JSON.stringify(value)}`);
      assert.equal(await page.evaluate(`document.querySelector('#confirm-dialog').open`), false, "nothing is confirmed for an invalid domain");
    }
    await typeDomain("app.example.test");
    await page.evaluate(`(() => {const field=document.querySelector('.http-form select[name="port"]'); field.value=''; field.dispatchEvent(new Event('change',{bubbles:true}));})()`);
    await submit();
    await eventually(async () => /已发布的端口/.test(await fieldError()), "port error beside the port field");
    assert.equal(posts(), before, "invalid forms never reach the host");
    assert.equal(await page.evaluate(`document.querySelector('.http-form input[name="domain"]').value`), "app.example.test", "the typed domain survives the failed validation");
    } finally { apps = original; }
  });

  await test("the loading skeleton repeats the workspace layout", async () => {
    const pending = hold("/panel-api/agents");
    try {
      await page.send("Page.navigate", { url: origin + "/?agent_id=node-a" });
      await eventually(() => page.evaluate(`document.querySelector('#app-loading')?.hidden === false`), "loading state visible");
      const layout = await page.evaluate(`(() => {
        const loading = document.querySelector('#app-loading');
        const panel = loading.querySelector('.deck-skeleton__panel');
        const stage = loading.querySelector('.deck-skeleton__stage');
        return {
          width: Math.round(loading.getBoundingClientRect().width),
          panel: Math.round(panel.getBoundingClientRect().width),
          stage: Math.round(stage.getBoundingClientRect().width),
          rows: loading.querySelectorAll('.deck-skeleton__row').length,
          head: Boolean(loading.querySelector('.deck-skeleton__head')),
        };
      })()`);
      assert.ok(layout.head, "the skeleton reserves the workspace head");
      assert.ok(layout.rows >= 3, `the skeleton reserves at least three application rows: ${JSON.stringify(layout)}`);
      assert.ok(layout.panel > 0 && layout.panel <= layout.width, `the catalog skeleton fills the page without overflowing: ${JSON.stringify(layout)}`);
      await capture("loading-skeleton", 1440);
    } finally {
      pending.release();
    }
    await eventually(() => page.evaluate(`document.querySelector('#app-loading')?.hidden === true`), "workspace replaces the skeleton");
  });

  await test("failed refresh keeps the last rows and marks them stale", async () => {
    const original = apps;
    apps = [makeApp("stale-a", "node-a"), makeApp("stale-b", "node-a"), makeApp("stale-c", "node-a")];
    try {
      await navigate("?agent_id=node-a"); await page.waitVisible('[data-id="stale-a"]');
      workspaceListError = true;
      try {
        await page.click("#workspace-refresh");
        await eventually(() => page.evaluate(`document.querySelector('#app-stale')?.hidden === false`), "stale banner shown");
        const state = await page.evaluate(`(() => ({
          rows: document.querySelectorAll('#app-list .app-card').length,
          stale: document.querySelector('#app-list').dataset.stale,
          copy: document.querySelector('#app-stale-copy').textContent,
          toast: document.querySelector('#app-status').hidden,
          retry: document.querySelector('#app-stale-retry').getBoundingClientRect().height,
        }))()`);
        assert.equal(state.rows, 3, `previous rows stay on screen: ${JSON.stringify(state)}`);
        assert.equal(state.stale, "true", "the list is marked as old data");
        assert.match(state.copy, /刷新失败/);
        assert.ok(state.retry > 0, "the stale banner offers a retry control");
        assert.equal(state.toast, true, "the banner carries the message without a duplicate toast");
        await capture("stale-refresh", 1440);
      } finally {
        workspaceListError = false;
      }
      await page.click("#app-stale-retry");
      await page.waitVisible('[data-id="stale-a"]');
      await eventually(() => page.evaluate(`document.querySelector('#app-stale').hidden === true && document.querySelector('#app-list').dataset.stale !== 'true'`), "retry clears the stale marker");
      assert.equal(await page.evaluate(`document.querySelectorAll('#app-list .app-card').length`), 3, "retry restores live rows");
    } finally {
      apps = original;
    }
  });

  await test("live container runtime, partial anomaly, probe-unavailable retry and service log jump", async () => {
    const original = apps;
    apps = [
      makeApp("rt-degraded", "node-a", {
        status: "部分异常",
        runtime_probe: "ok",
        runtime_summary: "1/2 服务运行中 · db 已退出 (137)",
        services: ["web", "db"],
        service_images: [
          { name: "web", image: "nginx:1.27", tag: "1.27", runtime_state: "running", health: "healthy", runtime_text: "Up 2 hours (healthy)" },
          { name: "db", image: "postgres:16", tag: "16", runtime_state: "exited", health: "unhealthy", runtime_text: "Exited (137) 2 minutes ago", exit_code: 137 },
        ],
      }),
      makeApp("rt-unavailable", "node-a", {
        status: "运行中",
        runtime_probe: "unavailable",
        runtime_error: "探测超时",
        services: ["web"],
        service_images: [{ name: "web", image: "nginx:1.27", tag: "1.27" }],
      }),
    ];
    try {
      await navigate("?agent_id=node-a");
      await page.waitVisible('[data-id="rt-degraded"]');
      const cardInfo = await page.evaluate(`(() => {
        const card = document.querySelector('[data-id="rt-degraded"]');
        const r = card.getBoundingClientRect();
        return {
          status: card.querySelector('[data-app-status]')?.textContent?.trim() || '',
          runtime: card.querySelector('[data-app-runtime]')?.textContent?.trim() || '',
          height: r.height,
          rem: parseFloat(getComputedStyle(document.documentElement).fontSize),
          probeBanner: document.querySelector('#runtime-probe-banner')?.hidden === false,
          probeCopy: document.querySelector('#runtime-probe-copy')?.textContent || '',
        };
      })()`);
      assert.equal(cardInfo.status, "部分异常");
      assert.match(cardInfo.runtime, /db 已退出/);
      assert.ok(cardInfo.height < cardInfo.rem * 16, `card height stays bounded: ${cardInfo.height}`);
      assert.equal(cardInfo.probeBanner, true, "probe-unavailable banner is shown");
      assert.match(cardInfo.probeCopy, /实时状态暂不可用.*探测超时/);
      const unavailableCard = await page.evaluate(`(() => {
        const card = document.querySelector('[data-id="rt-unavailable"]');
        return {
          status: card?.dataset.status || '',
          bucket: card?.dataset.bucket || '',
          fleetRank: card?.dataset.fleetRank || '',
          tone: card?.querySelector('[data-app-runtime]')?.dataset.tone || '',
          stoppedChip: document.querySelector('.inventory-chip[data-filter="stopped"] b')?.textContent?.trim() || '',
        };
      })()`);
      assert.equal(unavailableCard.status, "状态未知", "an unavailable probe is not counted as healthy");
      assert.equal(unavailableCard.bucket, "unknown", "transient probe unavailable does not count as stopped");
      assert.equal(unavailableCard.fleetRank, "attention", "a stale report is visible for investigation");
      assert.equal(unavailableCard.tone, "muted", "transient probe unavailable uses neutral muted tone");
      assert.equal(unavailableCard.stoppedChip, "0", "neither faults nor stale reports are counted as stopped");

      // Retry probe clears the banner once the node responds with ok.
      apps[1] = { ...apps[1], runtime_probe: "ok", runtime_summary: "1/1 服务运行中", runtime_error: "" };
      const refreshBefore = requests.filter((r) => r.path === "/api/apps" && r.refresh === "1").length;
      await page.click("#runtime-probe-retry");
      await eventually(() => requests.filter((r) => r.path === "/api/apps" && r.refresh === "1").length > refreshBefore, "retry issues ?refresh=1");
      await page.waitVisible('[data-id="rt-degraded"]');
      await eventually(() => page.evaluate(`document.querySelector('#runtime-probe-banner')?.hidden === true`), "retry probe hides banner");

      // Overview renders per-service runtime/health badges and jumps directly to service logs.
      await page.click('[data-id="rt-degraded"] [data-action="detail"]');
      await page.waitVisible("#app-detail");
      const svcInfo = await page.evaluate(`Array.from(document.querySelectorAll('#detail-overview .overview-service')).map((row) => ({
        name: row.querySelector('strong')?.textContent?.trim(),
        rt: row.querySelector('.service-runtime-badge')?.textContent?.trim(),
        health: row.querySelector('.service-health-badge')?.textContent?.trim(),
        text: row.querySelector('.service-runtime-text')?.textContent?.trim(),
        hasLogJump: Boolean(row.querySelector('[data-action="service-logs"]')),
      }))`);
      assert.equal(svcInfo.length, 2);
      assert.equal(svcInfo[0].name, "web");
      assert.match(svcInfo[0].health, /健康/);
      assert.equal(svcInfo[1].name, "db");
      assert.match(svcInfo[1].rt, /退出/);
      assert.match(svcInfo[1].health, /健康检查异常/);
      assert.match(svcInfo[1].text, /137/);
      assert.ok(svcInfo.every((s) => s.hasLogJump), "every service row provides a 查看日志 shortcut");

      await page.click('#detail-overview [data-action="service-logs"][data-service="db"]');
      await page.waitVisible("#logs-view");
      await eventually(() => page.evaluate(`document.querySelector('#logs-service')?.value === 'db' && document.querySelector('#logs-view')?.textContent?.includes('db | runtime log line')`), "service log jump loads db logs");
      await capture("runtime-degraded-detail", 1440);
      await page.click("#detail-back");

      // Stale-while-revalidate async hydration: GET /api/apps returns immediately with runtime_checking=true,
      // then /api/apps/runtime-status incrementally updates cards.
      apps = [
        makeApp("rt-swr", "node-a", {
          status: "运行中",
          runtime_checking: true,
          services: ["web"],
          service_images: [{ name: "web", image: "nginx:1.27", tag: "1.27" }],
        }),
      ];
      runtimeStatusPayload = [
        {
          id: "rt-swr",
          agent_id: "node-a",
          status: "运行中",
          runtime_probe: "ok",
          runtime_summary: "1/1 运行中",
          runtime_checking: false,
          service_images: [{ name: "web", runtime_state: "running", health: "healthy", runtime_text: "Up 5m (healthy)" }],
        },
      ];
      const rtBefore = requests.filter((r) => r.path === "/api/apps/runtime-status").length;
      await navigate("?agent_id=node-a");
      await page.waitVisible('[data-id="rt-swr"]');
      await eventually(() => requests.filter((r) => r.path === "/api/apps/runtime-status").length > rtBefore, "SWR list hydrates via /api/apps/runtime-status");
      await eventually(() => page.evaluate(`document.querySelector('[data-id="rt-swr"] .app-port-count')?.textContent?.includes('1/1 运行中')`), "runtime-status patches card summary");

      // Regression: aborting an in-flight /api/apps/runtime-status during a workspace re-render
      // for the same node must synchronously clear runtimeStatusInFlight so the newer render
      // issues a fresh request instead of reusing the just-aborted promise.
      const rtGate = hold("/api/apps/runtime-status?agent_id=node-a");
      const rtCountBeforeRace = requests.filter((r) => r.path === "/api/apps/runtime-status").length;
      await navigate("?agent_id=node-a");
      await page.waitVisible('[data-id="rt-swr"]');
      await eventually(() => rtGate.seen, "first runtime-status request is in flight");
      // Trigger a second workspace render for the exact same node while the first request is still held.
      await page.selectAgent("node-a");
      await eventually(() => requests.filter((r) => r.path === "/api/apps/runtime-status").length >= rtCountBeforeRace + 2, "second render issues a fresh runtime-status request instead of reusing aborted promise");
      rtGate.release();
      await eventually(() => page.evaluate(`document.querySelector('[data-id="rt-swr"] .app-port-count')?.textContent?.includes('1/1 运行中')`), "second render hydrates card summary after release");
    } finally {
      runtimeStatusPayload = null;
      apps = original;
    }
  });

  await test("all-nodes fleet view aggregates metrics, node badges, filters, detail return, and deploy/cleanup target selectors", async () => {
    const original = apps;
    apps = [makeApp("alpha", "node-a"), makeApp("bravo", "node-b")];
    try {
    await navigate("?agent_id=node-a");
    await page.waitVisible('[data-id="alpha"]');
    await page.selectAgent("__all__");
    await page.waitVisible("#fleet-summary .ui-metric-grid");
    await page.waitVisible('[data-id="alpha"]');
    await page.waitVisible('[data-id="bravo"]');
    assert.ok(requests.some((r) => r.path === "/api/apps" && r.agent === null), "fleet mode requests GET /api/apps without agent_id");
    const fleet = await page.evaluate(`(() => ({
      metrics: document.querySelectorAll('#fleet-summary .ui-metric').length,
      alertText: document.querySelector('#fleet-summary .fleet-node-alert')?.textContent || '',
      alphaNode: document.querySelector('[data-id="alpha"] .app-card-node')?.textContent?.trim() || '',
      bravoNode: document.querySelector('[data-id="bravo"] .app-card-node')?.textContent?.trim() || '',
      overflow: document.documentElement.scrollWidth > document.documentElement.clientWidth,
    }))()`);
    assert.equal(fleet.metrics, 4, "fleet summary shows 4 metric cards");
    assert.match(fleet.alertText, /离线节点/, "fleet alert lists offline nodes");
    assert.equal(fleet.alphaNode, "节点 A");
    assert.equal(fleet.bravoNode, "节点 B");
    assert.equal(fleet.overflow, false);
    await capture("fleet-overview", 1440);

    // Filter by node chip.
    await page.click('.fleet-node-chip[data-node-filter="node-b"]');
    assert.equal(await page.visible('[data-id="bravo"]'), true);
    assert.equal(await page.visible('[data-id="alpha"]'), false);
    await page.click('.fleet-node-chip[data-node-filter="all"]');
    assert.equal(await page.visible('[data-id="alpha"]'), true);

    // Entering detail and returning preserves fleet view.
    await page.click('[data-id="bravo"] [data-action="detail"]');
    await page.waitVisible("#app-detail");
    assert.match(await page.evaluate(`document.querySelector('#detail-context').textContent`), /节点 B.*bravo/);
    await page.click("#detail-back");
    await page.waitVisible("#fleet-summary");
    assert.equal(await page.evaluate(`document.querySelector('#agent-select').value`), "__all__");

    // Deploy drawer shows target ready-node selector in fleet mode.
    await page.click("#deploy-toggle");
    await page.waitVisible("#create-form");
    assert.equal(await page.visible("#create-agent-wrap"), true);
    const deployTargets = await page.evaluate(`Array.from(document.querySelectorAll('#create-agent option:not([disabled])')).map((o) => o.value)`);
    assert.equal(await page.evaluate('document.querySelector("#create-agent").value'), "", "never silently default to the first node");
    assert.deepEqual(deployTargets, ["node-a", "node-b"], "deploy target picker offers only online ready nodes");
    assert.equal(await page.evaluate(`document.querySelector('#create-agent option[value="offline"]')?.disabled`), true, "offline node is disabled in deploy target picker");
    await closeDraft();

    // Disk Cleanup drawer offers target ready-node switcher in fleet mode.
    await page.click("#disk-cleanup");
    await page.waitVisible("#disk-cleanup-dialog");
    assert.equal(await page.visible("#disk-cleanup-agent-wrap"), true);
    await page.evaluate(`(() => { const sel = document.querySelector('#disk-cleanup-agent'); sel.value = 'node-b'; sel.dispatchEvent(new Event('change', {bubbles:true})); })()`);
    await eventually(() => page.evaluate(`document.querySelector('#disk-cleanup-context')?.textContent?.includes('节点 B')`), "disk cleanup switches target node");
    await eventually(() => requests.some((r) => r.path === "/api/disk-cleanup" && r.agent === "node-b"), "disk cleanup preview request reaches node B");
    await eventually(() => page.evaluate("!diskCleanupState.loading && diskCleanupState.agentID === 'node-b'"), "node B preview settles before clicking its footer");
    await page.click("#disk-cleanup-cancel");
    await eventually(async () => !(await page.visible("#disk-cleanup-dialog")), "disk cleanup closed");
    } finally {
      apps = original;
    }
  });

  await test("4-section primary navigation supports mouse click and ArrowLeft/ArrowRight roving tabindex", async () => {
    await navigate("?agent_id=node-a");
    await page.waitVisible("#primary-nav");
    const initTabs = await page.evaluate(`Array.from(document.querySelectorAll('#primary-nav [data-primary-nav]')).map((b) => ({
      nav: b.dataset.primaryNav, selected: b.getAttribute('aria-selected'), tabIndex: b.tabIndex,
    }))`);
    assert.deepEqual(initTabs, [
      { nav: "apps", selected: "true", tabIndex: 0 },
      { nav: "resources", selected: "false", tabIndex: -1 },
      { nav: "automation", selected: "false", tabIndex: -1 },
      { nav: "activity", selected: "false", tabIndex: -1 },
    ]);
    await page.click("#nav-tab-resources");
    await page.waitVisible("#section-resources");
    assert.equal(await page.visible("#app-workspace"), false);
    await page.click("#nav-tab-automation");
    await page.waitVisible("#backup-center-view");
    await page.click("#nav-tab-activity");
    await page.waitVisible("#section-activity");
    await page.click("#nav-tab-apps");
    await page.waitVisible("#app-workspace");
    // Keyboard roving tabindex with ArrowRight / ArrowLeft on #primary-nav (auto-activating via data-ui-tabs).
    await page.evaluate(`document.querySelector('#nav-tab-apps').focus()`);
    await page.key("ArrowRight");
    await page.waitVisible("#section-resources");
    assert.equal(await page.evaluate(`document.activeElement?.id`), "nav-tab-resources", "ArrowRight moves roving focus and activates resources tab");
    assert.equal(await page.evaluate(`document.querySelector('#nav-tab-resources').tabIndex`), 0);
    assert.equal(await page.evaluate(`document.querySelector('#nav-tab-apps').tabIndex`), -1);
    await page.key("ArrowLeft");
    await page.waitVisible("#app-workspace");
    assert.equal(await page.evaluate(`document.activeElement?.id`), "nav-tab-apps", "ArrowLeft moves focus back to apps tab");
    await page.key("ArrowLeft");
    await page.waitVisible("#section-activity");
    assert.equal(await page.evaluate(`document.activeElement?.id`), "nav-tab-activity", "ArrowLeft wraps around to activity tab");
    await page.click("#nav-tab-apps");
    await page.waitVisible("#app-workspace");
  });

  await test("dual card/table views, inline CPU/Mem micro-bars, app meta edit, group filter and multi-sort work end-to-end", async () => {
    const original = apps;
    v050State.reset();
    apps = [
      makeApp("alpha", "node-a", {
        meta: { app_id: "alpha", display_name: "Alpha Gateway", group: "web", tags: ["edge", "public"], note: "Main ingress", pinned: false },
      }),
      makeApp("beta", "node-a", {
        meta: { app_id: "beta", display_name: "Beta Worker", group: "data", tags: ["queue"], note: "Background worker", pinned: false },
      }),
    ];
    try {
      await navigate("?agent_id=node-a");
      await page.waitVisible('[data-id="alpha"] .micro-stat');
      // Verify CPU/Mem micro-bars render on cards.
      const cardStats = await page.evaluate(`document.querySelector('[data-id="alpha"] [data-app-stats]')?.textContent || ''`);
      assert.match(cardStats, /CPU.*MEM/, `card renders CPU and MEM micro-bars: ${cardStats}`);

      // Switch to compact table view and verify rows + persistence.
      await page.click('#view-mode-switch [data-view-mode="table"]');
      await page.waitVisible("#app-table-body tr");
      assert.equal(await page.visible("#app-list"), false, "card wall hides in table view");
      assert.equal(await page.evaluate(`document.querySelectorAll('#app-table-body tr').length`), 2);
      assert.equal(await page.evaluate(`localStorage.getItem('nre.docker-app.view_mode')`), "table");

      // Group filter narrows table rows cleanly.
      await page.evaluate(`(() => { const s = document.querySelector('#app-group-filter'); s.value = 'web'; s.dispatchEvent(new Event('change', { bubbles: true })); })()`);
      assert.equal(await page.evaluate(`document.querySelectorAll('#app-table-body tr:not([hidden])').length`), 1);
      await page.evaluate(`(() => { const s = document.querySelector('#app-group-filter'); s.value = 'all'; s.dispatchEvent(new Event('change', { bubbles: true })); })()`);
      assert.equal(await page.evaluate(`document.querySelectorAll('#app-table-body tr:not([hidden])').length`), 2);

      // Sort by CPU descending places higher-CPU beta before alpha.
      await page.evaluate(`(() => { const s = document.querySelector('#app-sort'); s.value = 'cpu'; s.dispatchEvent(new Event('change', { bubbles: true })); })()`);
      const sortedRows = await page.evaluate(`Array.from(document.querySelectorAll('#app-table-body tr')).map((r) => r.dataset.appRow)`);
      assert.deepEqual(sortedRows, ["beta", "alpha"], `CPU sort orders highest CPU first: ${JSON.stringify(sortedRows)}`);

      // Switch back to card view and edit App Meta from detail overview.
      await page.click('#view-mode-switch [data-view-mode="cards"]');
      await page.waitVisible('#app-list [data-id="alpha"]');
      await page.click('[data-id="alpha"] [data-action="detail"]');
      await page.waitVisible("#overview-edit-meta");
      await page.click("#overview-edit-meta");
      await page.waitVisible("#app-meta-dialog");
      await page.evaluate(`(() => {
        const set = (sel, v) => { const el = document.querySelector(sel); el.value = v; el.dispatchEvent(new Event('input', { bubbles: true })); };
        set('#app-meta-display-name', 'Alpha Edge');
        set('#app-meta-group', 'infra');
        set('#app-meta-tags', 'core, tls');
        set('#app-meta-note', 'Updated note');
        document.querySelector('#app-meta-pinned').checked = true;
      })()`);
      await page.click("#app-meta-submit");
      await eventually(async () => !(await page.visible("#app-meta-dialog")), "app meta dialog closed");
      assert.ok(v050State.calls.some((c) => c.action === "meta" && c.id === "alpha" && c.body.group === "infra" && c.body.pinned === true));
      assert.equal(await page.evaluate(`document.querySelector('#detail-title')?.textContent?.trim() || ''`), "Alpha Edge", "detail title displays custom display_name");
      assert.equal(await page.evaluate(`document.querySelector('.overview-meta-card')`), null, "redundant overview meta card removed");
      assert.match(await page.evaluate(`document.querySelector('#detail-meta-bar')?.textContent || ''`), /已置顶.*分组：infra.*#core/);
      await page.click("#detail-back");
      await page.waitVisible("#app-list");
    } finally {
      await page.evaluate(`localStorage.removeItem('nre.docker-app.view_mode')`);
      apps = original;
    }
  });
  } else if (suite === "compose") {
    await runCompose({page, test, navigate, hold, requests, state:composeState, v050:v050State, capture, eventually, outputDir:resolve(repo,"dist/docker-app-ui-validation/compose")});
  } else if (suite === "operations") {
    await runOperations({page, test, navigate, hold, requests, state:operationsState, v050:v050State, capture, eventually});
  } else if (suite === "resources") {
    await runResources({page, test, navigate, hold, requests, state:resourcesState, v050:v050State, capture, eventually, outputDir:resolve(repo,"dist/docker-app-ui-validation/resources")});
  } else {
    // Give the attention shortcut an actionable update. Healthy workspaces
    // omit the zero-count control entirely.
    apps[0] = { ...apps[0], notice: "有新版本" };
    await runExperience({page,test,navigate,capture,eventually,origin,v050:v050State});
  }
  assert.deepEqual(page.errors, [], "no uncaught page exceptions");
  evidence.status = "passed";
  evidence.browser = executable;
  const hash = createHash("sha256");
  for (const name of UI_ASSETS) hash.update(await readFile(join(assets, name)));
  evidence.assets_sha256 = hash.digest("hex");
} catch (error) {
  if (page) {
    evidence.failure_context = await page.evaluate(`({title:document.querySelector('#detail-title')?.textContent,section:document.querySelector('#detail-nav [aria-current="page"]')?.dataset.section,status:document.querySelector('#app-status')?.textContent,fileSelection:document.querySelector('#files-editor-name')?.textContent,fileEditorHidden:document.querySelector('#files-editor')?.hidden,focus:document.activeElement?.id})`).catch(() => null);
    evidence.last_requests = requests.slice(-12);
  }
  evidence.status = "failed"; evidence.error = error.stack; process.exitCode = 1; console.error(error);
} finally {
  evidence.finished_at = new Date().toISOString();
  await mkdir(dirname(output), { recursive: true });
  await writeFile(output, JSON.stringify(evidence, null, 2) + "\n");
  for (const gate of gates.values()) gate.release();
  if (page) {
    try { await page.send("Browser.close"); } catch { /* Browser may already be closed. */ }
    page.socket.close();
  }
  if (browser && browser.exitCode === null) browser.kill();
  server.closeAllConnections(); server.close();
  // Delete only the exact temporary profile created by this invocation.
  if (profile?.startsWith(join(tmpdir(), "nre-ui-browser-"))) {
    await rm(profile, { recursive: true, force: true, maxRetries: 8, retryDelay: 200 }).catch(() => {});
  }
}
