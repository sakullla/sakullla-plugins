import { strict as assert } from "node:assert";
import { test } from "node:test";
import { loadPlugins, openScene, settle, waitFor, withBrowser } from "../../../../testing/ui/audit-runtime.mjs";

const plugin = (await loadPlugins()).find((item) => item.id === "waf");
const exercise = (name, scene, run) => test(name, { timeout: 60000 }, async () => {
  await withBrowser(async (browser) => {
    const { driver, page, close } = await openScene(browser, plugin, scene);
    const wait = (condition) => waitFor(page, condition, condition, 8000);
    try {
      await page.evaluate(`(() => {
        window.uncaught = [];
        window.addEventListener("unhandledrejection", e => window.uncaught.push(String(e.reason)));
        window.addEventListener("error", e => window.uncaught.push(String(e.message)));
      })()`);
      await run({ driver, page, wait });
      await settle(page);
      assert.deepEqual(await page.evaluate("window.uncaught"), []);
    } finally { await close(); }
  });
});

exercise("duplicate filters share a read, stale errors disappear and slow bans do not hold up rules", "overview", async ({ page, wait }) => {
  await page.evaluate(`(() => {
    const real = window.fetch.bind(window);
    window.totals = { entries: 0, adaptive: 0 };
    window.fetch = async (path, opts) => {
      const url = new URL(path,location.href);
      if (url.pathname.endsWith("/entries")) {
        window.totals.entries++;
        if (url.searchParams.get("q")==="previous") {
          window.oldSignal = opts.signal;
          await new Promise(resolve => window.releaseOld=resolve);
          throw new Error("obsolete request");
        }
        return Response.json({ ready:true, entries:[], entries_page:{page:1,page_size:12,total:0} });
      }
      if (url.pathname.endsWith("/adaptive-ban")) window.totals.adaptive++;
      if (url.pathname.endsWith("/bans")) {
        window.banSignal = opts.signal;
        await new Promise(resolve => window.releaseBans=resolve);
        return Response.json({ready:true,bans:[{source_address:"192.0.2.31"}]});
      }
      return real(path,opts);
    };
    appState.entryFilter.q="previous";
    window.held=Promise.all(Array.from({length:16},()=>loadEntries()));
  })()`);
  await wait("Boolean(window.releaseOld)");
  assert.equal(await page.evaluate("window.totals.entries"), 1);
  await page.evaluate('appState.entryFilter.q="current"; loadEntries()');
  assert.equal(await page.evaluate("window.oldSignal.aborted"), true);
  await page.evaluate("window.releaseOld(); window.held");
  assert.equal(await page.evaluate("appState.entries.length"), 0);
  assert.equal(await page.evaluate("document.querySelector('#app-status').textContent.includes('obsolete')"), false);
  await page.evaluate('window.rates=loadRateLimitsAndBans();true');
  await wait("window.releaseBans && appState.rateRules.items.length > 0");
  assert.equal(await page.evaluate("window.totals.adaptive"), 0);
  await page.evaluate('agentsCache.push({id:"second",online:true});agentPicker.onChange("second");true');
  await wait("selectedAgentID === 'second' && window.banSignal.aborted && appState.overview");
  await page.evaluate("window.releaseBans();window.rates");
  assert.equal(await page.evaluate("appState.bans.items.length"), 0);
});

exercise("a lost settings response is reconciled once and a stale overview cannot reverse the switch", "overview", async ({ driver, page, wait }) => {
  await page.evaluate(`(() => {
    const real = window.fetch.bind(window);
    const base = { ...appState.overview,web_enabled:true,ip_enabled:true };
    window.updates = [];
    window.reads = 0;
    window.fetch = async (path,opts) => {
      const url = new URL(path,location.href);
      if (url.pathname.endsWith("/overview") && url.searchParams.get("section")==="controls") {
        if (++window.reads===1) {
          window.oldOverview = opts.signal;
          await new Promise(resolve=>window.resumeOverview=resolve);
          return Response.json(base);
        }
        await new Promise(resolve=>window.resumeVerification=resolve);
        return Response.json({...base,web_enabled:false});
      }
      if (url.pathname.endsWith("/settings") && opts.method==="PUT") {
        window.updates.push(JSON.parse(opts.body));
        return new Response('{"web_enabled":');
      }
      return real(path,opts);
    };
    window.firstOverview = loadOverview();
  })()`);
  await wait("Boolean(window.resumeOverview)");
  await driver.click("#web-switch");
  await driver.click("#confirm-accept");
  await wait("Boolean(window.resumeVerification)");
  assert.equal(await page.evaluate("window.oldOverview.aborted && document.querySelector('#web-switch').disabled"), true);
  assert.equal(await page.evaluate("!document.querySelector('#app-loading').hidden && document.querySelector('#app-loading').textContent.includes('正在核对 Web 防护')"), true);
  assert.equal(await page.evaluate("document.querySelector('#app-status').hidden && document.querySelector('#refresh-state').disabled"), true);
  // Navigation stays available, but a second save cannot overtake the
  // read which determines whether the first one took effect.
  assert.equal(await page.evaluate("appState.writePending && document.querySelector('#save-global-settings').disabled"), true);
  assert.equal(await page.evaluate(`apiJSON("api/settings", {method:"PUT",body:{ip_enabled:false}}).then(()=>false,()=>true)`), true);
  await page.evaluate("window.resumeOverview();window.firstOverview");
  await page.evaluate("window.resumeVerification();true");
  await wait("!appState.switchPending && !document.querySelector('#web-switch').disabled");
  assert.equal(await page.evaluate("document.querySelector('#web-switch').getAttribute('aria-checked')"), "false");
  assert.equal(await page.evaluate("document.querySelector('#ip-switch').getAttribute('aria-checked')"), "true");
  assert.equal(await page.evaluate("appState.writePending"), false);
  assert.equal(await page.evaluate("document.querySelector('#app-loading').hidden && !document.querySelector('#refresh-state').disabled"), true);
  assert.equal(await page.evaluate("document.querySelector('#app-status').dataset.tone"), "success");
  assert.match(await page.evaluate("document.querySelector('#app-status').textContent"), /已核对.*Web 防护已关闭/);
  assert.deepEqual(await page.evaluate("window.updates"), [{ web_enabled: false }]);
  assert.equal(await page.evaluate("window.reads"), 2);
});

exercise("slow switches report the verified state, keep uncertain controls locked and recover on refresh", "overview", async ({page, driver, wait}) => {
  await page.evaluate(`(() => {
    const real = window.fetch.bind(window);
    const base = { ...appState.overview, web_enabled:true, ip_enabled:true };
    window.writes = [];
    window.reads = 0;
    window.fetch = async (path,opts) => {
      const url = new URL(path,location.href);
      if (url.pathname.endsWith("/overview") && url.searchParams.get("section")==="controls") {
        const n = ++window.reads;
        if (n===2) throw new TypeError("offline");
        return Response.json({...base,ip_enabled:n<3});
      }
      if (url.pathname.endsWith("/settings") && opts.method==="PUT") {
        window.writes.push(JSON.parse(opts.body));
        if (window.writes.length===1) await new Promise(resolve=>window.finishSave=resolve);
        return new Response("", {status:504});
      }
      return real(path,opts);
    };
  })()`);
  await driver.click("#ip-switch");
  await driver.click("#confirm-accept");
  await wait("Boolean(window.finishSave)");
  assert.equal(await page.evaluate("!document.querySelector('#app-loading').hidden && document.querySelector('#app-loading').textContent.includes('正在关闭 IP 访问控制')"), true);
  await page.evaluate("setLoading(false); document.querySelector('#web-switch').click()");
  assert.equal(await page.evaluate("document.querySelector('#app-loading').hidden"), false);
  await page.evaluate("window.finishSave();true");
  await wait("!appState.switchPending && window.reads===1");
  assert.equal(await page.evaluate("document.querySelector('#app-status').dataset.tone"), "warning");
  assert.match(await page.evaluate("document.querySelector('#app-status').textContent"), /IP 访问控制仍开启/);
  assert.equal(await page.evaluate("stageEnabled('ip') && stageEnabled('web')"), true);

  await driver.click("#ip-switch");
  await driver.click("#confirm-accept");
  await wait("!appState.switchPending && appState.staleOverview");
  assert.equal(await page.evaluate("document.querySelector('#ip-switch').disabled && document.querySelector('#web-switch').disabled && !document.querySelector('#refresh-state').disabled"), true);
  assert.match(await page.evaluate("document.querySelector('#ip-stage-summary').textContent"), /未确认.*刷新/);
  await driver.click("#refresh-state");
  await wait("!appState.staleOverview && !document.querySelector('#ip-switch').disabled");
  assert.equal(await page.evaluate("!stageEnabled('ip') && stageEnabled('web') && document.querySelector('#app-status').hidden"), true);
  assert.deepEqual(await page.evaluate("window.writes"), [{ip_enabled:false},{ip_enabled:false}]);
  assert.equal(await page.evaluate("window.reads"),3);
});

exercise("confirmation fits the message and stays usable on a short phone screen", "overview", async ({page, driver}) => {
  for (const [width,height] of [[390,844],[280,568],[568,200]]) {
    await page.send("Emulation.setDeviceMetricsOverride",{width,height,deviceScaleFactor:1,mobile:false});
    await driver.click("#web-switch");
    await settle(page);
    const dialog = await page.evaluate(`(() => {
      const prompt = document.querySelector('#confirm-dialog');
      const button = document.querySelector('#confirm-accept');
      button.scrollIntoView({block:'nearest'});
      const box = prompt.getBoundingClientRect();
      const action = button.getBoundingClientRect();
      return { height:box.height, fits:box.left>=0 && box.right<=innerWidth && prompt.scrollWidth<=prompt.clientWidth,
        usable:action.top>=0 && action.bottom<=innerHeight, scope:prompt.innerText.includes("所有节点") };
    })()`);
    assert.ok(dialog.fits && dialog.usable && dialog.scope, JSON.stringify(dialog));
    if (height>500) assert.ok(dialog.height < height * 0.6, JSON.stringify(dialog));
    await driver.click("#confirm-cancel");
  }
  assert.equal(await page.evaluate("stageEnabled('web') && !appState.switchPending"), true);
});

exercise("a refused switch cannot turn a matching read into write success", "overview", async ({page,driver,wait}) => {
  await page.evaluate(`(() => {
    const real=window.fetch.bind(window);
    const base={...appState.overview};
    window.saveAttempts=0;
    window.fetch=async (path,opts) => {
      const url = new URL(path,location.href);
      if (url.pathname.endsWith("/settings") && opts.method==="PUT") {
        window.saveAttempts++;
        return new Response("",{status:403});
      }
      if (url.pathname.endsWith("/overview") && url.searchParams.get("section")==="controls") {
        return Response.json({...base,web_enabled:false,access:{can_write:false}});
      }
      return real(path,opts);
    };
  })()`);
  await driver.click("#web-switch");
  await driver.click("#confirm-accept");
  await wait("window.saveAttempts && !appState.switchPending");
  assert.equal(await page.evaluate("window.saveAttempts"),1);
  assert.equal(await page.evaluate("document.querySelector('#app-status').dataset.tone"),"danger");
  assert.match(await page.evaluate("document.querySelector('#app-status').textContent"),/无权/);
  assert.equal(await page.evaluate("!stageEnabled('web') && document.querySelector('#web-switch').disabled && document.querySelector('#ip-switch').disabled"),true);
});

exercise("an IP editor can write only after both the selected entry and its own rules arrive", "ip-entry", async ({ driver, page, wait }) => {
  const first = "entry-token-000000000001";
  const second = "entry-token-000000000002";
  await page.evaluate(`(() => {
    const real = window.fetch.bind(window);
    window.writes = [];
    window.fetch = async (path,opts) => {
      const url = new URL(path,location.href);
      if (opts.method==="POST") window.writes.push(path);
      if (url.searchParams.get("section")==="entry") window.selectedParams = Object.fromEntries(url.searchParams);
      if (url.searchParams.get("section")==="entries" && window.brokenList) return Response.json({ready:true});
      if (url.searchParams.get("entry_token")==="${second}") {
        if (window.partial) return Response.json({ready:true,entry:{},issues:["入口规则不可用"]});
        window.oldEntry = opts.signal;
        await new Promise(resolve=>window.resumeEntry=resolve);
        return Response.json({ready:true,entry:{},entry_overlay:{rules:[{id:"other",selector:{type:"ip",value:"192.0.2.47"}}]}});
      }
      if (window.refused && url.pathname.endsWith("/ip/state")) return Response.json({}, {status:403});
      return real(path,opts);
    };
  })()`);
  await driver.fill("#entry-select", second);
  await wait("Boolean(window.resumeEntry)");
  const selected = await page.evaluate("window.selectedParams");
  assert.deepEqual([selected.node_id, selected.entry_kind, selected.entry_id, selected.entry_token], ["edge", "tcp-rule", "2", second]);
  assert.equal(await page.evaluate("document.querySelector('#entry-controls').disabled && document.querySelector('#entry-controls').hidden"), true);
  assert.equal(await page.evaluate("document.querySelector('#entry-rules').textContent.includes('198.51.100.8')"), false);
  await driver.fill("#entry-select", first);
  await wait(`document.querySelector('#entry-controls').dataset.entryToken === '${first}'`);
  assert.equal(await page.evaluate("window.oldEntry.aborted"), true);
  await page.evaluate("window.resumeEntry();true");
  await settle(page);
  assert.equal(await page.evaluate("document.querySelector('#entry-rules').textContent.includes('192.0.2.47')"), false);
  await page.evaluate("window.partial=true");
  await driver.fill("#entry-select", second);
  await wait("document.querySelector('#entry-hint').textContent.includes('未能加载')");
  assert.equal(await page.evaluate("document.querySelector('#entry-controls').disabled"), true);
  assert.deepEqual(await page.evaluate("window.writes"), []);
  await page.evaluate("window.partial=false; window.brokenList=true");
  await driver.click("#entry-retry");
  await wait("document.querySelector('#entry-hint').textContent.includes('未能读取入口列表')");
  assert.equal(await page.evaluate("document.querySelector('#entry-select').disabled && document.querySelector('#entry-controls').hidden"), true);
  await page.evaluate("window.brokenList=false; window.fetchBeforeRetry=window.fetch; window.fetch=(path,opts)=>new URL(path,location.href).searchParams.get('section')==='entries' ? Response.json({ready:true,entries:[]}) : window.fetchBeforeRetry(path,opts); true");
  await driver.click("#entry-retry");
  await wait("document.querySelector('#ip-tab-entry').dataset.ready==='true' && document.querySelector('#entry-retry').hidden");
  assert.equal(await page.evaluate("document.querySelector('#entry-select').options.length"), 1);
  await page.evaluate("window.refused=true;openIPPanel({force:true})");
  assert.equal(await page.evaluate("document.querySelector('#view-ip #workspace').hidden && !document.querySelector('#view-ip #denied-state').hidden"), true);
});

exercise("slow activity and live bans do not block controls or replace newer settings", "overview", async ({page,wait}) => {
  await page.evaluate(`(() => {
    const real = window.fetch.bind(window);
    window.calls=[];
    window.fetch = async (path,opts) => {
      const url = new URL(path,location.href);
      const section = url.searchParams.get("section");
      if (!url.pathname.endsWith("/overview")) return real(path,opts);
      window.calls.push(section);
      if (section==="controls") return Response.json({ready:true,web_enabled:true,ip_enabled:false});
      if (section==="activity") {
        await new Promise(resolve => window.activityDone=resolve);
        return Response.json({ready:true,events_available:false,web_enabled:false,ip_enabled:true});
      }
      if (section==="bans") {
        await new Promise(resolve => window.banDone=resolve);
        return Response.json({ready:true,bans_available:true,active_bans_count:3,ip_enabled:true});
      }
      throw new Error("unscoped overview");
    };
    resetNodeData();
    window.refresh=refreshWorkspace();
  })()`);
  await wait("window.activityDone && window.banDone && !document.querySelector('#refresh-state').disabled");
  assert.equal(await page.evaluate("document.querySelector('#web-switch').disabled || document.querySelector('#ip-switch').disabled"), false);
  assert.equal(await page.evaluate("document.querySelector('#stat-deny').textContent"), "—");
  await page.evaluate("window.activityDone(); true");
  await wait("document.querySelector('#recent-events-empty').textContent.includes('暂不可用')");
  assert.equal(await page.evaluate("document.querySelector('#stat-deny').textContent"), "—");
  await page.evaluate("window.banDone(); true");
  await wait("appState.banCount===3");
  assert.deepEqual(await page.evaluate("[stageEnabled('web'),stageEnabled('ip')]"), [true,false]);
  assert.deepEqual(await page.evaluate("window.calls.sort()"), ["activity","bans","controls"]);
  await page.evaluate("window.calls=[]; appState.view='ip'; loadOverview()");
  assert.deepEqual(await page.evaluate("window.calls"), ["controls"]);
});

exercise("an incomplete success cannot enable protection or erase lists, a denial clears node data", "overview", async ({page,wait}) => {
  await page.evaluate("loadEntries()");
  const rows = await page.evaluate("appState.entries.length");
  assert.ok(rows > 0);
  await page.evaluate(`(() => {
    appState.overview.web_enabled = false;
    renderSwitches();
    window.fetch = async () => Response.json({ready:true});
  })()`);
  await page.evaluate("Promise.all([loadOverview(),loadEntries()])");
  assert.equal(await page.evaluate("appState.entries.length"), rows);
  assert.equal(await page.evaluate("document.querySelector('#web-switch').disabled && !stageEnabled('web')"), true);
  await page.evaluate("window.fetch=async()=>Response.json({},{status:403});loadEntries()");
  await wait("!document.querySelector('#app-denied').hidden");
  assert.equal(await page.evaluate("!appState.overview && !appState.activity && !appState.entries.length && !appState.events.items.length && !appState.bans.items.length"),true);
  assert.equal(await page.evaluate("document.querySelector('#recent-events').childElementCount"),0);
});

exercise("an earlier dialog close cannot cancel the next confirmation", "overview", async ({page, wait}) => {
  await page.evaluate(`(() => {
    window.answers = [];
    const dialog = document.querySelector("#confirm-dialog");
    confirmAction({title:"First"}).then(value => window.answers.push(value));
    dialog.close();
    confirmAction({title:"Second"}).then(value => window.answers.push(value));
    dialog.dispatchEvent(new Event("close"));
  })()`);
  await wait("window.answers.length > 0");
  assert.deepEqual(await page.evaluate("window.answers"), [false]);
  await page.evaluate('document.querySelector("#confirm-accept").click()');
  await wait("window.answers.length===2");
  assert.deepEqual(await page.evaluate("window.answers"), [false, true]);
});

exercise("settings fail closed and late presets preserve custom values and edits", "overview", async ({page,wait,driver}) => {
  await page.evaluate(`(() => {
    const real = window.fetch.bind(window);
    window.settingsReads = 0;
    appState.presets = [];
    window.fetch = async (path, opts) => {
      const url = new URL(path, location.href);
      if (url.pathname.endsWith("/settings") && opts.method === "GET") {
        if (++window.settingsReads === 1) return Response.json({ready:true});
        const data = await (await real(path, opts)).json();
        return Response.json({...data, body_inspect_max_bytes:13721, block_response:{status_code:451}});
      }
      if (url.pathname.endsWith("/presets")) {
        await new Promise(resolve=>window.releasePresets=resolve);
      }
      return real(path, opts);
    };
  })()`);
  await page.evaluate("openSettingsDrawer()");
  assert.equal(await page.evaluate("document.querySelector('#settings-drawer').open"), false);
  await page.evaluate("Promise.all(Array.from({length:8}, () => openSettingsDrawer()))");
  assert.equal(await page.evaluate("window.settingsReads"), 2);
  await wait("document.querySelector('#settings-drawer').open && window.releasePresets");
  await driver.fill("#cfg-threshold","7");
  await page.evaluate("window.releasePresets();true");
  await wait("document.querySelector('#preset-grid').children.length>0");
  assert.deepEqual(await page.evaluate(`["cfg-threshold","cfg-body-bytes","cfg-block-status"].map(id=>document.getElementById(id).value)`),
    ["7","13721","451"]);
  await page.evaluate("window.fetch=async()=>Response.json({},{status:403});loadEntries()");
  await wait("!document.querySelector('#settings-drawer').open && !document.querySelector('#app-denied').hidden");
  assert.equal(await page.evaluate("appState.settings===null && !appState.presets.length"), true);
});

exercise("switching nodes cancels a pending simulation and clears previous request contents", "overview", async ({page, driver, wait}) => {
  await driver.click("#tab-simulator");
  await driver.fill("#sim-host", "first.example.test");
  await driver.fill("#sim-body", "first body");
  await page.evaluate(`(() => {
    const real = window.fetch.bind(window);
    window.fetch=async(path,opts)=>{
      if (new URL(path,location.href).pathname.endsWith("/simulate")) {
        window.simSignal = opts.signal;
        await new Promise(resolve=>window.finishSim=resolve);
        return Response.json({ready:true,action:"deny"});
      }
      return real(path,opts);
    };
  })()`);
  await driver.click("#sim-submit");
  await wait("Boolean(window.finishSim)");
  await page.evaluate(`agentsCache.push({id:"second",online:true});agentPicker.onChange("second");true`);
  await wait("window.simSignal.aborted && selectedAgentID==='second' && appState.overview");
  await page.evaluate("window.finishSim();true");
  await wait("!document.querySelector('#sim-submit').disabled");
  assert.equal(await page.evaluate(`!appState.simResult && !appState.simRequest &&
    !document.querySelector("#sim-host").value && !document.querySelector("#sim-body").value &&
    document.querySelector("#sim-result").hidden`), true);
});

exercise("IP switches distinguish a disabled stage from saved rules and a pending deployment", "ip-entry", async ({page,wait}) => {
  await page.evaluate("appState.overview.ip_enabled=false;renderSwitches()");
  assert.deepEqual(await page.evaluate(`["entry-phase","applied-mode","entry-generation"].map(k=>document.getElementById(k).textContent)`),
    ["已关闭","",""]);
  assert.equal(await page.evaluate(`document.querySelector("#entry-enforce").getAttribute("aria-pressed")`), "true");
  await page.evaluate(`(() => {
    appState.overview.ip_enabled=true;
    renderSwitches();
    const real=window.fetch.bind(window);
    window.fetch=async(path,opts)=>{
      const response=await real(path,opts);
      if (new URL(path,location.href).searchParams.get("section")!=="entries") return response;
      const data=await response.json();
      data.entry.node.applied.settings.entry_mode="observe";
      return Response.json(data);
    };
    return openIPPanel({force:true});
  })()`);
  await wait("document.querySelector('#entry-phase').textContent==='等待同步'");
  assert.equal(await page.evaluate("document.querySelector('#applied-mode').textContent"), "当前观察");
});

exercise("node pages keep the last verified entry on delay or failure and only inspect the selected target", "ip-entry", async ({page,driver,wait}) => {
  const first = "entry-token-000000000001";
  const second = "entry-token-000000000002";
  await page.evaluate(`(() => {
    const real = window.fetch.bind(window);
    window.pages = [];
    window.inspected = [];
    window.unwanted = [];
    window.slow = true;
    window.fetch = async (path, opts) => {
      const url = new URL(path, location.href);
      const q = url.searchParams;
      if (opts.method === "POST" || /\\/agents\\/.*\\/.*rules$/.test(url.pathname)) window.unwanted.push(url.pathname);
      if (q.get("section") === "entry") window.inspected.push(q.get("entry_token"));
      if (q.get("section") !== "entries") return real(path,opts);
      const after = q.get("after");
      window.pages.push([q.get("projection"),q.get("node_id"),after]);
      if (window.refuse) return Response.json({}, {status:403});
      if (!after) return Response.json({ready:true,entries:[
        {entry:{node_id:"edge",kind:"http-rule",id:"1",token:"${first}"},label:"HTTP · media.example"}
      ],next:"http-rule/1"});
      if (window.slow) {
        await new Promise(resolve => window.finishPage=resolve);
        return Response.json({}, {status:503});
      }
      const entry = {node_id:"edge",kind:"tcp-rule",id:"2",token:"${second}"};
      return Response.json({ready:true,entries:[{entry,label:"TCP · [::1]:443"}],next:window.loop?"http-rule/1":""});
    };
    return openIPPanel({force:true});
  })()`);
  const view = () => page.evaluate(`(() => {
    const id = name => document.getElementById("entry-"+name);
    return [id("page").textContent, id("select").value, id("controls").dataset.entryToken || "",
      id("prev").disabled, id("next").disabled, id("controls").disabled];
  })()`);
  assert.deepEqual(await view(), ["第 1 页", first, first, true, false, false]);
  assert.match(await page.evaluate("document.querySelector('#entry-select').innerText"), /media\.example/);
  await driver.click("#entry-next");
  await wait("Boolean(window.finishPage)");
  await page.evaluate("document.querySelector('#entry-next').click()");
  assert.deepEqual(await view(), ["第 1 页", first, first, true, true, true]);
  await page.evaluate("window.slow=false;window.finishPage();true");
  await wait("!document.querySelector('#entry-next').disabled");
  assert.deepEqual(await view(), ["第 1 页", first, first, true, false, false]);
  await page.evaluate("window.loop=true;document.querySelector('#entry-next').click()");
  await wait("!document.querySelector('#entry-next').disabled");
  assert.deepEqual(await view(), ["第 1 页", first, first, true, false, false]);
  await page.evaluate("window.loop=false;document.querySelector('#entry-next').click()");
  await wait("!document.querySelector('#entry-prev').disabled");
  assert.deepEqual(await view(), ["第 2 页", "", "", false, true, true]);
  assert.doesNotMatch(await page.evaluate("document.querySelector('#entry-select').innerText"), /media\.example/);
  await driver.fill("#entry-select",second);
  await wait(`document.querySelector('#entry-controls').dataset.entryToken==='${second}'`);
  assert.deepEqual(await page.evaluate("window.inspected"), [first, second]);
  await driver.click("#entry-prev");
  await wait("!document.querySelector('#entry-next').disabled");
  assert.deepEqual(await view(), ["第 1 页", "", "", true, false, true]);
  assert.deepEqual(await page.evaluate("window.pages"), [null,"http-rule/1","http-rule/1","http-rule/1",null].map(after=>["targets","edge",after]));
  assert.deepEqual(await page.evaluate("window.unwanted"), []);
  await page.evaluate("window.refuse=true;document.querySelector('#entry-next').click()");
  await wait("!document.querySelector('#view-ip #denied-state').hidden");
  assert.equal(await page.evaluate("document.querySelector('#entry-select').options.length"), 0);
});

exercise("managed listener labels use one scoped lookup without fetching plugin details", "ip-entry", async ({page,driver,wait}) => {
  await driver.fill("#entry-select", "");
  await page.evaluate(`(() => {
    const real = window.fetch.bind(window);
    window.labelCalls=[];
    window.fetch=async(path,opts)=>{
      const url = new URL(path,location.href);
      if (url.searchParams.get("section")==="entries") {
        return Response.json({ready:true,entries:["tcp","udp"].map(kind=>({
          entry:{node_id:"edge",kind:"plugin-"+kind,id:"listener-"+kind,token:"opaque-target-"+kind}
        }))});
      }
      if (url.pathname.startsWith("/panel-api/plugins")) {
        window.labelCalls.push(url.pathname+url.search);
        return Response.json({instance_labels:{"listener-tcp":"TLS","listener-udp":"DNS"}});
      }
      return real(path,opts);
    };
    return openIPPanel({force:true});
  })()`);
  await wait("document.querySelector('#entry-select').innerText.includes('DNS')");
  assert.match(await page.evaluate("document.querySelector('#entry-select').innerText"), /TLS/);
  assert.deepEqual(await page.evaluate("window.labelCalls"), ["/panel-api/plugins?view=instance-labels&node_id=edge"]);
});

exercise("a site write is single flight and a lost reply reconciles without replaying it", "scope", async ({page,driver,wait}) => {
  await page.evaluate(`(() => {
    const real = window.fetch.bind(window);
    window.changes=[];
    window.listReads=0;
    window.fetch=async(path,opts)=>{
      const url = new URL(path,location.href);
      if (opts.method==="PUT" && url.pathname.endsWith("/overlay")) {
        window.changes.push(JSON.parse(opts.body));
        await new Promise(resolve=>window.finishChange=resolve);
        throw new Error("lost response");
      }
      if (url.pathname.endsWith("/entries")) window.listReads++;
      return real(path,opts);
    };
  })()`);
  await driver.click('#entry-list tr:first-child [data-entry-switch="off"]');
  await driver.click("#confirm-accept");
  await wait("Boolean(window.finishChange)");
  await page.evaluate("quickSwitchEntryMode(appState.entries[0], 'observe')");
  assert.equal(await page.evaluate("document.querySelector('#entries-all-deny').disabled"), true);
  await page.evaluate("window.finishChange();true");
  await wait("!appState.entryMutation");
  assert.equal(await page.evaluate("window.listReads"), 1);
  assert.equal(await page.evaluate("window.changes.length"), 1);
  assert.deepEqual(await page.evaluate("window.changes[0].overlay"), {
    mode:"off",profile:"strict",anomaly_threshold:3,disabled_groups:["scanner_ua"],
  });
});

exercise("unprotected shortcut, selected filter and result count agree", "overview", async ({page,driver,wait}) => {
  await driver.click("#attention-list button:first-child");
  await wait("appState.view === 'scope' && appState.entries.length === 1");
  assert.equal(await page.evaluate("document.querySelector('#entry-mode-filter').value"), "skip");
  assert.equal(await page.evaluate("appState.entries[0].attached"), false);
  assert.match(await page.evaluate("document.querySelector('#entry-total-meta').innerText"), /^1 /);
  await driver.fill("#entry-mode-filter", "");
  await wait("appState.entries.length === 4");
});

exercise("late permissions and rebuilt event actions cannot enable a read-only change", "overview", async ({page,driver,wait}) => {
  await page.evaluate(`(() => {
    const fetchOriginal = window.fetch.bind(window);
    window.writes = [];
    window.fetch = async (path, opts) => {
      if (opts?.method && opts.method !== "GET") {
        window.writes.push(path);
        return Response.json({error: "denied"}, {status: 403});
      }
      const response = await fetchOriginal(path, opts);
      if (!response.ok || !String(path).startsWith("api/")) return response;
      const payload = await response.json();
      payload.access = {can_read:true,can_write:false};
      return Response.json(payload);
    };
    return loadOverview();
  })()`);
  const locked = (selectors) => page.evaluate(`(() => {
    const controls = [...document.querySelectorAll(${JSON.stringify(selectors)})];
    return controls.length > 0 && controls.every(el => el.matches(":disabled"));
  })()`);
  assert.equal(await locked("#web-switch,#ip-switch"), true);
  await driver.click("#tab-events");
  await driver.waitFor("#event-list button");
  await driver.click("#event-list button");
  await driver.waitFor("#event-dialog[open]");
  assert.equal(await locked("#event-exclusion-toggle,#event-create-exclusion,#event-exclude-path,#event-exclude-group,#event-to-ip"), true);
  await page.evaluate("closeModal(document.querySelector('#event-dialog'))");
  await driver.click("#tab-scope");
  await driver.waitFor("#entry-list [data-overlay-edit]");
  assert.equal(await locked("#entries-all-deny,[data-entry-switch]"), true);
  await driver.click("#entry-list [data-overlay-edit]");
  await driver.waitFor("#overlay-dialog[open]");
  assert.equal(await locked("#ov-mode,#ov-save-btn,#ov-disabled-groups input"), true);
  await page.evaluate("closeModal(document.querySelector('#overlay-dialog'))");
  await driver.click("#tab-rules");
  await driver.waitFor("#managed-list [data-rule-override]");
  await driver.click("#managed-list [data-toggle-rule]");
  assert.equal(await locked("#managed-list [data-rule-override], [data-group-mode]"), true);
  await driver.click("#tab-ip");
  await wait("document.querySelector('#readonly-badge').hidden === false");
  assert.equal(await locked("#save,#default-action"), true);
  assert.deepEqual(await page.evaluate("window.writes"), []);
});

exercise("slow overlay saves freeze the target and fields, then restore unrelated reads", "scope", async ({page,driver,wait}) => {
  await page.evaluate(`(() => {
    const real = window.fetch.bind(window);
    window.updates=[];
    window.fetch=async(path,opts)=>{
      if (opts.method === "PUT" && String(path).includes("/overlay?")) {
        window.updates.push(JSON.parse(opts.body));
        await new Promise(resolve=>window.releaseOverlay=resolve);
        return Response.json({ready:true});
      }
      return real(path,opts);
    };
  })()`);
  await driver.click("#entry-list [data-overlay-edit]");
  await driver.waitFor("#overlay-dialog[open]");
  await driver.fill("#ov-mode", "observe");
  await driver.click("#ov-save-btn");
  await wait("window.releaseOverlay && appState.writePending");
  assert.equal(await page.evaluate("document.querySelector('#ov-mode').disabled && document.querySelector('#ov-save-btn').disabled"), true);
  await page.evaluate("document.querySelector('#overlay-form').requestSubmit();agentPicker.onChange('other');true");
  assert.equal(await page.evaluate("selectedAgentID"), "edge");
  assert.equal(await page.evaluate("window.updates.length"), 1);
  await page.evaluate("window.releaseOverlay();true");
  await wait("!appState.writePending && !document.querySelector('#overlay-dialog').open && !requests.has('entries')");
  assert.equal(await page.evaluate("document.querySelector('#ov-mode').disabled || document.querySelector('#entries-all-observe').disabled"), false);
  assert.equal(await page.evaluate("window.updates[0].overlay.mode"), "observe");
});

exercise("a failed managed override restores the previous selection and an ambiguous reply triggers a read", "rules", async ({page,driver,wait}) => {
  await page.evaluate(`(() => {
    const real = window.fetch.bind(window);
    window.attempts=0;
    window.verifications=0;
    window.fetch=async(path,opts)=>{
      if (!String(path).startsWith("api/managed-rules")) return real(path,opts);
      if (opts.method === "PUT") {
        window.attempts++;
        return window.attempts === 1 ? Response.json({error:"invalid"}, {status:400}) : Response.json({});
      }
      window.verifications++;
      return real(path,opts);
    };
  })()`);
  const selector = "#managed-list tr:first-child [data-rule-override]";
  const selected = () => page.evaluate(`document.querySelector(${JSON.stringify(selector)}).value`);
  const before = await selected();
  await driver.fill(selector, before === "off" ? "observe" : "off");
  await wait("window.attempts === 1 && !appState.writePending");
  assert.equal(await selected(), before);
  assert.equal(await page.evaluate("window.verifications"), 0);
  await driver.fill(selector, before === "observe" ? "deny" : "observe");
  await wait("window.verifications === 1 && !requests.has('managed-rules')");
  assert.equal(await selected(), before);
  assert.equal(await page.evaluate("window.attempts"), 2);
});

exercise("closing settings cancels a late preset preview without opening another dialog", "overview", async ({page,driver,wait}) => {
  await driver.click("#open-settings-btn");
  await driver.waitFor("#settings-drawer [data-preset-id]");
  await page.evaluate(`(() => {
    const real = window.fetch.bind(window);
    window.presetsApplied = 0;
    window.fetch=async(path,opts)=>{
      if (!String(path).includes("presets/apply")) return real(path,opts);
      const body = JSON.parse(opts.body);
      if (!body.dry_run) window.presetsApplied++;
      window.previewSignal = opts.signal;
      await new Promise(done => window.finishPreview = done);
      return Response.json({ready:true, dry_run:true, preset:{id:body.preset_id}, preview:{
        profile:"balanced",default_mode:"observe",body_inspect_max_bytes:8192
      }});
    };
  })()`);
  await driver.click("#settings-drawer [data-preset-id]");
  await wait("Boolean(window.finishPreview)");
  await page.evaluate("closeModal(document.querySelector('#settings-drawer'))");
  await wait("window.previewSignal.aborted");
  await page.evaluate("window.finishPreview();true");
  await settle(page);
  assert.equal(await page.evaluate("document.querySelector('#confirm-dialog').open"), false);
  assert.equal(await page.evaluate("window.presetsApplied"), 0);
});

exercise("IP events share a slow read, release stale filters and show partial results without loading service lists", "ip-global", async ({page,driver,wait}) => {
  await page.evaluate(`(() => {
    const real=window.fetch.bind(window);
    window.eventQueries=[];
    window.otherReads=[];
    window.fetch=async (path,opts)=>{
      const url = new URL(path,location.href);
      const params = url.searchParams;
      if (params.get("section")!=="events") {
        window.otherReads.push(url.pathname);
        return real(path,opts);
      }
      const filter=params.get("path");
      window.eventQueries.push([filter,params.get("include_entries"),params.get("node_id")]);
      if (window.denied) return Response.json({}, {status:403});
      if (filter) {
        window.filterSignal = opts.signal;
        await new Promise(resolve=>window.finishEvent=resolve);
      }
      return Response.json({ready:true,issues:["部分诊断事件暂时不可用"],events:[{
        agent_id:"edge",site:filter?"old.example":"media.example",path:filter||"/stream",
        code:"ip.rule_match",disposition:"observe",source_address:"192.0.2.9",created_at:new Date().toISOString()
      }]});
    };
  })()`);
  await driver.click('[data-tab="events"]');
  await wait("document.querySelector('#events').innerText.includes('media.example')");
  assert.match(await page.evaluate("document.querySelector('#event-retention').textContent"),/部分事件/);
  await page.evaluate(`(() => {
    const input = document.querySelector("#ip-event-path");
    input.value="/old";
    input.dispatchEvent(new Event("change"));
    input.dispatchEvent(new Event("change"));
    document.querySelector("#events-refresh").click();
  })()`);
  await wait("Boolean(window.finishEvent)");
  assert.equal(await page.evaluate("document.querySelector('#events-refresh').disabled"),true);
  await page.evaluate(`(() => {
    const input = document.querySelector("#ip-event-path");
    input.value="";
    input.dispatchEvent(new Event("input"));
  })()`);
  await wait("window.filterSignal.aborted && document.querySelector('#events').innerText.includes('media.example')");
  await page.evaluate("window.finishEvent();true");
  await settle(page);
  assert.deepEqual(await page.evaluate("window.eventQueries"),[null,"/old",null].map(path=>[path,"false","edge"]));
  assert.deepEqual(await page.evaluate("window.otherReads"),[]);
  assert.doesNotMatch(await page.evaluate("document.querySelector('#events').innerText"),/old\.example/);
  await page.evaluate("window.denied=true;document.querySelector('#events-refresh').click()");
  await wait("!document.querySelector('#view-ip #denied-state').hidden");
  assert.equal(await page.evaluate("document.querySelector('#events').childElementCount"),0);
});

exercise("a stale IP draft survives a conflict without overwriting a newer configuration", "ip-global", async ({page,driver,wait}) => {
  await page.evaluate(`(() => {
    const real = window.fetch.bind(window);
    window.submits = [];
    window.reloads = 0;
    window.fetch = async (path, opts) => {
      const url = new URL(path,location.href);
      if (url.pathname.endsWith("/api/ip/config")) {
        window.submits.push(JSON.parse(opts.body));
        return Response.json({error:"策略已更新，请刷新后核对修改。"},{status:409});
      }
      if (url.pathname.endsWith("/api/ip/state") && !url.searchParams.has("section")) {
        window.reloads++;
        const data = await (await real(path,opts)).json();
        data.policy.desired.version = {revision:8,instance_version:3};
        data.config.rules = [];
        return Response.json(data);
      }
      return real(path,opts);
    };
  })()`);
  await driver.fill("#default-action", "allow");
  await driver.click("#save");
  await wait("document.querySelector('#draft-status').textContent.includes('草稿已保留') && !document.querySelector('#discard').disabled");
  assert.deepEqual(await page.evaluate("window.submits.map(s => s.expected_version)"), [{revision:7,instance_version:2}]);
  assert.equal(await page.evaluate("window.reloads"), 1);
  assert.equal(await page.evaluate("document.querySelector('#default-action').value"), "allow");
  assert.equal(await page.evaluate("document.querySelector('#save').disabled"), true);
  await driver.click("#discard");
  await wait("document.querySelector('#save-bar').hidden");
  assert.equal(await page.evaluate("document.querySelector('#default-action').value"), "deny");
  assert.equal(await page.evaluate("document.querySelectorAll('#rules [data-remove]').length"), 0);
});

exercise("a lost IP entry acknowledgement triggers one targeted read and honors a new enforced default", "ip-entry", async ({page,driver,wait}) => {
  await page.evaluate(`(() => {
    const real = window.fetch.bind(window);
    window.changes = [];
    window.rechecks = [];
    window.fetch = async (path, opts) => {
      const url = new URL(path,location.href);
      if (url.pathname.endsWith("/api/ip/entry-mode")) {
        window.changes.push(JSON.parse(opts.body));
        throw new TypeError("network failure");
      }
      if (url.pathname.endsWith("/api/ip/state")) {
        window.rechecks.push(url.searchParams.get("entry_token"));
        const data = await (await real(path,opts)).json();
        data.entry.desired.settings.default_mode = "enforce";
        data.entry.desired.version = {revision:8,instance_version:3};
        return Response.json(data);
      }
      return real(path,opts);
    };
  })()`);
  await driver.click("#entry-observe");
  await wait("document.querySelector('#status').textContent.includes('已重新读取入口') && !document.querySelector('#entry-controls').disabled");
  assert.deepEqual(await page.evaluate("window.changes.map(c => [c.mode,c.expected_version])"), [["observe",{revision:7,instance_version:2}]]);
  assert.deepEqual(await page.evaluate("window.rechecks"), ["entry-token-000000000001"]);
  assert.equal(await page.evaluate("document.querySelector('#entry-observe').disabled"), true);
  assert.equal(await page.evaluate("document.querySelector('#entry-enforce').getAttribute('aria-pressed')"), "true");
});
