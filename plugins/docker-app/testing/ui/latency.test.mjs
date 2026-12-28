import { strict as assert } from "node:assert";
import { test } from "node:test";
import { loadPlugins, openScene, settle, waitFor, withBrowser } from "../../../../testing/ui/audit-runtime.mjs";

const plugin = (await loadPlugins()).find((item) => item.id === "docker-app");

test("slow log reads keep one snapshot, bounded pages, full copy and cross-page search", { timeout: 60000 }, async () => {
  await withBrowser(async (browser) => {
    const { driver, page, close } = await openScene(browser, plugin, "logs");
    const wait = (condition) => waitFor(page, condition, condition, 8000);
    try {
      await driver.click("#logs-pause");
      await page.evaluate(`(() => {
        const realFetch = window.fetch;
        window.fixtureLog = Array.from({ length: 1320 }, (_, i) =>
          (i === 2 || i === 1315 ? "ERROR needle " : "INFO row ") + i).join("\\n");
        window.logCalls = [];
        window.fetch = async (path, opts) => {
          if (!String(path).endsWith("/logs")) return realFetch(path, opts);
          window.logCalls.push(JSON.parse(opts.body));
          const tag = "a".repeat(32);
          switch (window.logCalls.length) {
            case 1:
              await new Promise((done) => setTimeout(done, 1700));
              return Response.json({ logs: window.fixtureLog, logs_tag: tag });
            case 2:
              return Response.json({ logs_unchanged: true, logs_tag: tag });
            case 3:
              return Response.json({ logs_unchanged: true, logs_tag: "b".repeat(32) });
            case 4:
              return new Response('{"logs":"incomplete');
            case 5:
              return Response.json({ logs: "fresh\\n", logs_tag: "f".repeat(32) });
            default:
              return Response.json({ logs: "" });
          }
        };
      })()`);
      await Promise.all([driver.click("#logs-refresh"), driver.click("#logs-refresh"), driver.click("#logs-refresh")]);
      await wait("window.logCalls.length === 1 && !logsInFlight");
      assert.equal(await page.evaluate('document.querySelectorAll("#logs-view .log-line").length'), 500);
      assert.equal(await page.evaluate("logsSnapshotText() === window.fixtureLog"), true);
      assert.equal(await page.evaluate("document.querySelector('#logs-view .log-line').dataset.line"), "821");
      await page.evaluate("window.preservedRow = document.querySelector('#logs-view .log-line'); true");
      await driver.click("#logs-refresh");
      await wait("window.logCalls.length === 2 && !logsInFlight");
      assert.equal(await page.evaluate("window.logCalls[1].if_logs_tag"), "a".repeat(32));
      assert.equal(await page.evaluate("window.preservedRow.isConnected"), true, "unchanged logs must not replace DOM");
      await driver.click("#logs-refresh");
      await wait("window.logCalls.length === 3 && !logsInFlight");
      assert.equal(await page.evaluate("logsSnapshotText() === window.fixtureLog"), true, "a mismatched tag cannot clear history");
      await driver.click("#logs-refresh");
      await wait("window.logCalls.length === 4 && !logsInFlight");
      assert.equal(await page.evaluate("window.logCalls[3].if_logs_tag || ''"), "");
      assert.equal(await page.evaluate("logsSnapshotText() === window.fixtureLog"), true, "truncated JSON must not clear history");
      await driver.click("#logs-older");
      assert.equal(await page.evaluate("document.querySelector('#logs-view .log-line').dataset.line"), "321");
      await driver.fill("#logs-search", "needle");
      assert.equal(await page.evaluate("document.querySelector('.is-current-match').dataset.line"), "3");
      await driver.click("#logs-match-next");
      assert.equal(await page.evaluate("document.querySelector('.is-current-match').dataset.line"), "1316");
      await driver.click("#logs-match-prev");
      await driver.click("#logs-jump-error");
      assert.equal(await page.evaluate("document.querySelector('.is-latest-error').dataset.line"), "1316");
      await driver.click("#logs-matches-only");
      assert.equal(await page.evaluate("logsSnapshotText()"), "ERROR needle 2\nERROR needle 1315");
      assert.equal(await page.evaluate("logsFullPlainText() === window.fixtureLog"), true);
      await driver.click("#logs-filter-clear");
      await driver.click("#logs-refresh");
      await wait("window.logCalls.length === 5 && !logsInFlight");
      assert.equal(await page.evaluate("logsSnapshotText() === window.fixtureLog"), true, "reading back holds the previous page");
      await driver.click("#logs-jump-latest");
      assert.equal(await page.evaluate("logsSnapshotText()"), "fresh");
      await driver.click("#logs-refresh");
      await wait("window.logCalls.length === 6 && !logsInFlight");
      assert.equal(await page.evaluate("logsSnapshotText()"), "");
      assert.equal(await page.evaluate("document.querySelector('#logs-pages').hidden"), true);
      await page.evaluate(`(() => {
        logsRawText = "x".repeat(65536);
        logsSearchQuery = "x";
        paintLogsView();
      })()`);
      assert.ok(await page.evaluate("document.querySelectorAll('#logs-view mark').length <= 2048"));
      assert.equal(await page.evaluate("logsSnapshotText().length"), 65536);
    } finally { await close(); }
  });
});

test("late inspect responses and stale validators cannot replace a new selection", { timeout: 60000 }, async () => {
  await withBrowser(async (browser) => {
    const { driver, page, close } = await openScene(browser, plugin, "detail");
    const wait = (condition) => waitFor(page, condition, condition, 8500);
    try {
      await page.evaluate(`(() => {
        const origin = window.fetch.bind(window);
        window.writes = [];
        window.conditional = [];
        window.fetch = async (path, opts) => {
          if (String(path).includes("/inspect?")) {
            if (String(path).endsWith("=web")) {
              window.firstSignal = opts.signal;
              await new Promise((done) => { window.releaseFirst = done; });
              return Response.json({ inspect: { supported: true, containers: [{ id: "stale-web" }] } });
            }
            return Response.json({ inspect: { supported: true, containers: [{ id: "new-db" }] } });
          }
          if (String(path) === "api/apps?agent_id=validator-test") {
            window.conditional.push(opts.headers["If-None-Match"] || "");
            if (window.conditional.length === 1) return Response.json({ apps: ["old"] }, { headers: { ETag: "a" } });
            if (window.conditional.length === 2) {
              await new Promise((done) => { window.release304 = done; });
              return new Response(null, { status: 304 });
            }
            return Response.json({ apps: ["current"] }, { headers: { ETag: "b" } });
          }
          if (String(path).endsWith("/service-action")) {
            window.writes.push(opts.body);
            await new Promise((done) => { window.completeWrite = done; });
            return new Response('{"service_action":', { status: 200 });
          }
          return origin(path, opts);
        };
      })()`);
      await driver.click('[data-service-inspect="web"]');
      await wait("Boolean(window.releaseFirst)");
      await driver.click("#inspect-close");
      await wait("window.firstSignal.aborted");
      await driver.click('[data-service-inspect="db"]');
      await wait("document.querySelector('#inspect-body').textContent.includes('new-db')");
      await page.evaluate("window.releaseFirst()");
      await settle(page);
      assert.equal(await page.evaluate("document.querySelector('#inspect-body').textContent.includes('stale-web')"), false);
      await driver.click("#inspect-close");
      await page.evaluate('panelJSON("api/apps?agent_id=validator-test")');
      await page.evaluate('window.pendingRead = panelJSON("api/apps?agent_id=validator-test"); true');
      await wait("Boolean(window.release304)");
      const restart = '[data-service-action="restart"][data-service-name="web"]';
      await driver.click(restart);
      await driver.click(restart);
      await wait("Boolean(window.completeWrite)");
      assert.equal(await page.evaluate("window.writes.length"), 1);
      await page.evaluate("window.completeWrite()");
      await wait("!busyApps.has('alpha')");
      await page.evaluate("window.release304()");
      assert.deepEqual(await page.evaluate("window.pendingRead"), { apps: ["current"] });
      assert.deepEqual(await page.evaluate("window.conditional"), ["", "a", ""]);
      assert.equal(await page.evaluate("window.writes.length"), 1, "a broken response never replays a write");
      assert.match(await page.evaluate("document.querySelector('#app-status').textContent"), /核对/);
    } finally { await close(); }
  });
});

test("slow engines never block the fleet or leak old stats across node changes", { timeout: 60000 }, async () => {
  await withBrowser(async (browser) => {
    const { page, close } = await openScene(browser, plugin, "apps");
    const wait = (condition) => waitFor(page, condition, condition, 8000);
    try {
      await wait("!statsInFlight && lastApps.length > 0");
      await page.evaluate(`(() => {
        const realFetch = window.fetch.bind(window);
        window.calls = { stats: 0, apps: 0, engines: [] };
        window.fetch = async (path, opts) => {
          const url = new URL(path, location.href);
          if (url.pathname.endsWith("/engine")) {
            const id = url.searchParams.get("agent_id");
            window.calls.engines.push(id);
            if (id === "node-b" && !window.releaseSlow) {
              window.engineSignal = opts.signal;
              await new Promise((res) => { window.releaseSlow = res; });
              return Response.json({ engine: { ready: true, version: "obsolete" } });
            }
          }
          if (url.pathname.endsWith("/stats")) {
            window.calls.stats += 1;
            if (window.delayStats && !window.releaseStats) {
              window.statsSignal = opts.signal;
              await new Promise((res) => { window.releaseStats = res; });
              return Response.json({ stats: { "node-a": { apps: { alpha: { outdated: true } } } } });
            }
          }
          if (url.pathname.endsWith("/apps")) window.calls.apps += 1;
          return realFetch(path, opts);
        };
        window.initialSync = sectionFreshness.apps.observedAt.getTime();
        for (let i = 0; i < 6; i++) renderApps(lastApps);
      })()`);
      assert.equal(await page.evaluate("window.calls.stats"), 0, "repainting a layout must not poll stats");
      assert.equal(await page.evaluate("sectionFreshness.apps.observedAt.getTime() === window.initialSync"), true);
      await page.evaluate("window.delayStats = true; void hydrateAppStats(true); void hydrateAppStats(true); true");
      await wait("Boolean(window.releaseStats)");
      assert.equal(await page.evaluate("window.calls.stats"), 1);
      await page.evaluate("engineCache.clear(); void selectAgent(ALL_NODES_ID); true");
      await wait("Boolean(window.releaseSlow) && lastRenderedAgentID === ALL_NODES_ID && lastApps.length > 0");
      await wait("cachedEngine('node-a')?.ready === true");
      assert.equal(await page.evaluate("window.statsSignal.aborted"), true);
      assert.equal(await page.evaluate("isAppNodeReady({agent_id:'node-b'})"), false);
      assert.equal(await page.evaluate("isAppNodeReady({agent_id:'node-a'})"), true);
      await page.evaluate("window.releaseStats(); true");
      await page.evaluate('selectAgent("node-a")');
      await wait("lastRenderedAgentID === 'node-a' && !statsInFlight");
      assert.equal(await page.evaluate("window.engineSignal.aborted"), true);
      await page.evaluate("window.releaseSlow(); true");
      await settle(page);
      assert.equal(await page.evaluate("engineCache.get('node-b')?.version === 'obsolete'"), false);
      assert.equal(await page.evaluate("Array.from(appStatsMap.values()).some(item => item?.outdated)"), false);
      assert.equal(await page.evaluate("lastApps.every(app => !app.agent_id || app.agent_id === 'node-a')"), true);
    } finally { await close(); }
  });
});

test("node menu shows fast results immediately, skips offline and busy nodes and cancels only its own reads", { timeout: 60000 }, async () => {
  await withBrowser(async (browser) => {
    const { driver, page, close } = await openScene(browser, plugin, "apps");
    const wait = (condition) => waitFor(page, condition, condition, 5000);
    const trigger = ".agent-search-select__trigger";
    try {
      await wait("!statsInFlight && !engineProbes.size");
      await page.evaluate(`(() => {
        const realFetch = window.fetch.bind(window);
        agentsCache = ["primary", "slow", "fast", "offline"].map(id => ({ id, name: id, online: id !== "offline" }));
        engineCache.clear();
        rememberEngine("offline", { ready:true, state:"ready" });
        window.probeCalls = [];
        window.fetch = async (path, opts) => {
          const url = new URL(path, location.href);
          if (!url.pathname.endsWith("/engine")) return realFetch(path, opts);
          const id = url.searchParams.get("agent_id");
          window.probeCalls.push(id);
          if (id === "primary") {
            window.primarySignal = opts.signal;
            await new Promise(done => { window.releasePrimary = done; });
          }
          if (id === "slow" && !window.releaseSlow) {
            window.slowSignal = opts.signal;
            await new Promise(done => { window.releaseSlow = done; });
            return Response.json({ engine:{ ready:false, state:"obsolete" } });
          }
          return Response.json({ engine:{ ready:true, state:"ready" } });
        };
        window.primaryRead = requestEngine("primary", { signal: new AbortController().signal });
      })()`);
      await wait("Boolean(window.releasePrimary)");
      await driver.click(trigger);
      await wait(`Boolean(window.releaseSlow) && document.querySelector('[data-agent-id="fast"] [data-ready="true"]')`);
      assert.deepEqual(await page.evaluate("window.probeCalls.slice().sort()"), ["fast", "primary", "slow"]);
      assert.equal(await page.evaluate(`document.querySelector('[data-agent-id="offline"] [data-ready]') === null`), true);
      await driver.click(trigger);
      await wait("window.slowSignal.aborted && !agentPicker.open");
      assert.equal(await page.evaluate("window.primarySignal.aborted"), false);
      assert.equal(await page.evaluate("document.querySelector('.agent-search-select__list').childElementCount"), 0);
      // The first fetch ignores cancellation until its body arrives. Reopening
      // can retry immediately without waiting for that obsolete response.
      await driver.click(trigger);
      await wait(`document.querySelector('[data-agent-id="slow"] [data-ready="true"]')`);
      await page.evaluate("window.releaseSlow(); window.releasePrimary(); window.primaryRead");
      await settle(page);
      assert.equal(await page.evaluate("cachedEngine('slow')?.ready"), true);
      assert.equal(await page.evaluate("cachedEngine('primary')?.ready"), true);
      assert.deepEqual(await page.evaluate("window.probeCalls.slice().sort()"), ["fast", "primary", "slow", "slow"]);
    } finally { await close(); }
  });
});

test("transient engine failures retain read-only inventory but revoked access clears it", { timeout: 60000 }, async () => {
  await withBrowser(async (browser) => {
    const { page, close } = await openScene(browser, plugin, "apps");
    try {
      await page.evaluate(`(() => {
        const realFetch = window.fetch.bind(window);
        window.mode = "";
        window.fetch = async (path, opts) => {
          const url = new URL(path, location.href);
          if (url.pathname.endsWith("/engine")) {
            window.requestedFresh = url.searchParams.get("refresh");
            if (window.mode === "lost") return Response.json({ engine: { state: "detection-failed", ready: false } });
            if (window.mode === "timeout") return Response.json({}, { status: 504 });
          }
          if (url.pathname.endsWith("/apps") && window.mode === "denied") return Response.json({ error: "denied" }, { status: 403 });
          return realFetch(path, opts);
        };
      })()`);
      const inventory = await page.evaluate("lastApps.map(app => app.id)");
      for (const mode of ["lost", "timeout"]) {
        await page.evaluate(`window.mode=${JSON.stringify(mode)}; refreshWorkspace()`);
        assert.equal(await page.evaluate("window.requestedFresh"), "1");
        assert.deepEqual(await page.evaluate("lastApps.map(app => app.id)"), inventory);
        assert.equal(await page.evaluate("!workspaceStaleNode.hidden && listNode.dataset.stale === 'true'"), true);
        assert.equal(await page.evaluate("lastApps.some(isAppNodeReady)"), false);
        assert.equal(await page.evaluate("sectionFreshness.apps.stale"), true);
        await page.evaluate('window.mode=""; refreshWorkspace()');
        assert.equal(await page.evaluate("workspaceStaleNode.hidden && lastApps.some(isAppNodeReady)"), true);
      }
      await page.evaluate('window.mode="denied"; refreshWorkspace()');
      assert.equal(await page.evaluate("lastApps.length"), 0);
      assert.equal(await page.evaluate("appStatsMap.size"), 0);
      assert.equal(await page.evaluate("document.querySelectorAll('.app-card').length"), 0);
      assert.equal(await page.evaluate("workspaceStaleNode.hidden && !document.querySelector('#app-node-denied').hidden"), true);
    } finally { await close(); }
  });
});

test("request deadlines include a stalled body and never replay a write in legacy WebViews", { timeout: 60000 }, async () => {
  await withBrowser(async (browser) => {
    const { page, close } = await openScene(browser, plugin, "apps");
    try {
      const result = await page.evaluate(`(async () => {
        const original = window.setTimeout.bind(window);
        AbortSignal.any = undefined;
        AbortSignal.timeout = undefined;
        const deadlines = [];
        const calls = [];
        window.setTimeout = (cb,ms,...args) => {
          if (ms === 45000 || ms === 90000) { deadlines.push(ms); return original(cb,25,...args); }
          return original(cb,ms,...args);
        };
        window.fetch = async (path,{signal,method}) => {
          calls.push(method || "GET");
          return { ok: true, status: 200, json: () => new Promise((resolve,reject) => {
            signal.addEventListener("abort", () => reject(new DOMException("Aborted", "AbortError")), {once:true});
          }) };
        };
        const messages = [];
        for (const fn of [() => panelJSON("api/apps?agent_id=wan"), () => sendPluginJSON("api/apps/alpha/restart",{})]) {
          try {await fn();} catch (err) {messages.push([err.status,err.message]);}
        }
        return {messages,calls,deadlines};
      })()`);
      assert.deepEqual(result.calls, ["GET", "POST"]);
      assert.deepEqual(result.deadlines, [45000, 90000]);
      assert.deepEqual(result.messages.map(([status]) => status), [504, 504]);
      assert.match(result.messages[1][1], /核对/);
    } finally { await close(); }
  });
});

test("the quick log drawer renders a bounded tail, copies all matches and releases snapshots on close", { timeout: 60000 }, async () => {
  await withBrowser(async (browser) => {
    const { driver, page, close } = await openScene(browser, plugin, "apps");
    const wait = (condition) => waitFor(page, condition, condition, 8000);
    try {
      await page.evaluate(`(() => {
        const origin = window.fetch.bind(window);
        const tag = "7".repeat(32);
        window.quickBodies = [];
        window.quickRaw = Array.from({length:8000},(_,i)=>i%2 ? "ERROR broken "+i : "INFO line "+i).join("\\n");
        Object.defineProperty(navigator, "clipboard", { configurable:true, value: {writeText:async text => {window.copiedQuick = text;}} });
        window.fetch = async (path,opts) => {
          if (!String(path).endsWith("/logs")) return origin(path,opts);
          window.quickBodies.push(JSON.parse(opts.body));
          if (window.quickBodies.length === 1) return Response.json({logs:window.quickRaw+"\\n",logs_tag:tag,logs_truncated:true});
          if (window.quickBodies.length === 2) return Response.json({logs_tag:tag,logs_unchanged:true,logs_truncated:true});
          window.quickSignal = opts.signal;
          await new Promise(resolve => {window.unblockQuick=resolve});
          return Response.json({logs:"late"});
        };
        void openQuickLogsDrawer(lastApps.find(app=>app.id==="alpha"),"web");
      })()`);
      await wait("quickLogsState.readAt && !quickLogsState.abort");
      assert.deepEqual(await page.evaluate("[quickLogsView.children.length,quickLogsView.firstElementChild.dataset.line,quickLogsView.lastElementChild.dataset.line]"), [500, "7501", "8000"]);
      assert.match(await page.evaluate("quickLogsStatus.textContent"), /500.*截断/);
      await page.evaluate("window.firstQuick = quickLogsView.firstElementChild; true");
      await driver.click("#quick-logs-refresh");
      await wait("window.quickBodies.length===2 && !quickLogsState.abort");
      assert.equal(await page.evaluate("window.quickBodies[1].if_logs_tag"), "7".repeat(32));
      assert.equal(await page.evaluate("window.firstQuick === quickLogsView.firstElementChild"), true);
      await driver.click('[data-qlog-level="error"]');
      await driver.click("#quick-logs-copy");
      await wait("Boolean(window.copiedQuick)");
      assert.equal(await page.evaluate('window.copiedQuick.split("\\n").length'), 4000);
      assert.equal(await page.evaluate("window.copiedQuick.startsWith('ERROR broken 1\\n')"), true);
      await page.evaluate("quickLogsSearch.value='broken 137';quickLogsSearch.dispatchEvent(new Event('input'))");
      assert.equal(await page.evaluate("quickLogsView.firstElementChild.dataset.line"), "138");
      assert.doesNotMatch(await page.evaluate("quickLogsStatus.textContent"), /500 行/);
      await driver.click("#quick-logs-refresh");
      await wait("Boolean(window.quickSignal)");
      await driver.click("#quick-logs-close");
      await wait("window.quickSignal.aborted && !quickLogsState.rawText");
      await page.evaluate("window.unblockQuick(); true");
      await settle(page);
      assert.equal(await page.evaluate("quickLogsView.childElementCount + quickLogsState.lines"), 0);
    } finally { await close(); }
  });
});

test("mobile list has one nav label, both sort directions and reachable filtered selection", { timeout: 60000 }, async () => {
  await withBrowser(async (browser) => {
    const { driver, page, close } = await openScene(browser, plugin, "apps-table", { locale: "en-US" });
    const order = () => page.evaluate("Array.from(document.querySelectorAll('#app-table-body tr'), row => row.dataset.appRow)");
    try {
      for (const width of [280, 390, 768]) {
        await page.send("Emulation.setDeviceMetricsOverride", { width, height: 900, deviceScaleFactor: 1, mobile: false });
        await settle(page);
        const navLabels = await page.evaluate(`Array.from(document.querySelectorAll("#primary-nav [role=tab]"),
          tab => [...tab.querySelectorAll("span:not(.ui-badge)")].filter(el => el.getClientRects().length).map(el => el.textContent))`);
        assert.deepEqual(navLabels, [["Apps"], ["Resources"], ["Backups"], ["Activity"]]);
        assert.equal(await page.evaluate("document.querySelector('#app-table thead').getClientRects().length"), 0);
        await driver.waitFor("#app-sort");
        await driver.fill("#app-sort", "name");
        const ascending = await order();
        assert.ok(ascending.length > 1);
        await driver.fill("#app-sort", "name:desc");
        assert.deepEqual(await order(), ascending.reverse());
      }
      await driver.fill("#app-sort", "cpu:asc");
      assert.equal(await page.evaluate("appSortDir"), "asc");
      assert.equal(await page.evaluate(`sortAppsByPreference([{ id: "absent" }, lastApps.find(app => appAggregateStats(app))]).at(-1).id`), "absent");
      await driver.fill("#app-search", "Alpha");
      await waitFor(page, "visibleAppIDs.size === 1", "filtered apps", 5000);
      await driver.click("#batch-mode-toggle");
      await driver.waitFor("#batch-select-all");
      await driver.click("#batch-select-all");
      assert.deepEqual(await page.evaluate("[...batchSelected]"), ["alpha"]);
      await driver.click("#batch-exit");
      await page.send("Emulation.setDeviceMetricsOverride", { width: 1440, height: 900, deviceScaleFactor: 1, mobile: false });
      await driver.waitFor("#app-table-select-all");
      await driver.click('[data-sort-col="cpu"]');
      assert.equal(await page.evaluate("document.querySelector('#app-sort').value"), "cpu");
    } finally { await close(); }
  });
});

test("host read-only projection survives a late admin response and keeps read tools available", { timeout: 60000 }, async () => {
  await withBrowser(async (browser) => {
    const { driver, page, close } = await openScene(browser, plugin, "apps");
    try {
      await page.evaluate(`(() => {
        const realFetch = window.fetch.bind(window);
        window.writes = [];
        window.fetch = async (path, opts = {}) => {
          if (opts.method && opts.method !== "GET") {
            window.writes.push(path);
            throw new Error("Unexpected privileged request");
          }
          if (String(path).endsWith("slow=1")) {
            await new Promise(resolve => { window.releaseOldAccess = resolve; });
            return Response.json({ access: { can_read: true, can_write: true } });
          }
          const response = await realFetch(path, opts);
          if (!String(path).startsWith("api/") || response.status !== 200) return response;
          const data = await response.json();
          data.access = { can_read: true, can_write: false };
          return Response.json(data);
        };
        window.oldAccess = panelJSON("api/engine?agent_id=node-a&slow=1");
        return panelJSON("api/apps?agent_id=node-a&refresh=1");
      })()`);
      await driver.waitFor("#app-readonly");
      await page.evaluate("window.releaseOldAccess(); window.oldAccess");
      const visible = (selector) => page.evaluate(`Array.from(document.querySelectorAll(${JSON.stringify(selector)})).some(el => el.getClientRects().length)`);
      assert.equal(await visible("#deploy-toggle, #batch-mode-toggle, [data-action=more]"), false);
      assert.equal(await visible("#app-search"), true);
      await driver.click('#app-list [data-id="alpha"] [data-action=detail]');
      await driver.waitFor('[data-service-inspect="web"]');
      assert.equal(await visible("#detail-stop, #tab-files, #tab-logs, [data-service-action]"), false);
      await driver.click('[data-service-inspect="web"]');
      await driver.waitFor("#inspect-close");
      await driver.click("#inspect-close");
      await driver.click("#tab-compose");
      await driver.waitFor("#compose-form");
      assert.equal(await page.evaluate("document.querySelector('#compose-form textarea').readOnly"), true);
      assert.equal(await visible("#compose-submit, #compose-import-compose, #compose-clone-app"), false);
      await page.evaluate(`(() => {
        detailEnvInput.value = "APP_TOKEN=fixture-only";
        envEditors.compose.syncFromTextarea({ initial: true });
      })()`);
      const envRow = '#compose-form [data-env-key="APP_TOKEN"]';
      assert.equal(await visible(envRow + ' input[type="password"]'), true);
      assert.equal(await visible(envRow + ' input:not([readonly]), #compose-form [data-env-add]'), false);
      await driver.click('[data-env-mode-group="compose"] [data-env-mode="raw"]');
      assert.equal(await page.evaluate("detailEnvInput.readOnly && detailEnvInput.value === 'APP_TOKEN=fixture-only'"), true);
      await page.evaluate("detailEnvInput.value = detailApp.env || ''; envEditors.compose.syncFromTextarea({ initial: true })");
      await page.evaluate("document.querySelector('#compose-form').requestSubmit()");
      await page.evaluate('setDetailSection("logs")');
      assert.equal(await page.evaluate("detailSection"), "overview");
      await driver.click("#tab-backup");
      await driver.waitFor("#backup-scope-card");
      assert.equal(await visible(".backup-run-card, .backup-cell-actions button"), false);
      await driver.click("#detail-back");
      await driver.click("#nav-tab-resources");
      await driver.waitFor("#resources-search");
      assert.equal(await visible("#resources-disk-cleanup, .resources-col-action button"), false);
      await driver.click("#nav-tab-automation");
      await driver.click("#backup-tab-schedules");
      await driver.waitFor("#schedule-backup-default-form");
      assert.equal(await visible(".auto-form button"), false);
      assert.equal(await page.evaluate('document.querySelectorAll(".auto-form input:enabled, .auto-form select:enabled").length'), 0);
      await driver.click("#nav-tab-activity");
      await driver.waitFor("#activity-search");
      assert.equal(await page.evaluate('sendPluginJSON("api/apps", {}).catch(err => err.status)'), 403);
      assert.deepEqual(await page.evaluate("window.writes"), []);
    } finally { await close(); }
  });
});
