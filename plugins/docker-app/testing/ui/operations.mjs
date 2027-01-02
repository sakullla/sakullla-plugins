import assert from "node:assert/strict";
import { setTimeout as delay } from "node:timers/promises";
import { buildStoredZip } from "./fixtures/v050.mjs";

export async function runOperations({page,test,navigate,hold,state,v050,capture,eventually}) {
  const text = (selector) => page.evaluate(`document.querySelector(${JSON.stringify(selector)}).textContent`);
  const idle = () => eventually(() => page.evaluate(`!document.querySelector('[data-scope-busy="true"], [data-app-busy="true"]')`), "operation controls restored");
  const status = (expected) => eventually(() => page.evaluate(`document.querySelector('#app-status').dataset.state === ${JSON.stringify(expected)}`), `operation ${expected}`);
  const reset = async (id = "alpha") => {
    state.reset(); await navigate("?agent_id=node-a"); await page.waitVisible(`[data-id="${id}"]`);
    await page.click(`[data-id="${id}"] [data-action="detail"]`); await page.waitVisible("#app-detail");
  };
  const dialog = async (id = "confirm") => page.waitVisible(`#${id}-dialog`);
  const close = async (ok, id = "confirm") => {
    await dialog(id);
    const sequence = await page.evaluate(`(() => {
      const dialog = document.querySelector(${JSON.stringify(`#${id}-dialog`)});
      const next = Number(dialog.dataset.testCloseSequence || 0) + 1;
      dialog.addEventListener("close", () => { dialog.dataset.testCloseSequence = String(next); }, {once:true});
      return next;
    })()`);
    await page.click(`#${id}-${ok ? (id === "update" ? "confirm" : "ok") : "cancel"}`);
    await eventually(() => page.evaluate(`Number(document.querySelector(${JSON.stringify(`#${id}-dialog`)}).dataset.testCloseSequence || 0) >= ${sequence}`), "dialog close event");
    await page.evaluate("new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)))");
  };
  const choose = async (selector, value) => {
    await page.evaluate(`(() => {const field=document.querySelector(${JSON.stringify(selector)}); field.value=${JSON.stringify(value)}; field.dispatchEvent(new Event('change',{bubbles:true}));})()`);
  };
  const update = () => page.click('#detail-overview [data-action="update"]');
  const moreServiceOptions = async () => {
    const toggle = '#detail-overview [data-service-more="web"]';
    await page.waitVisible(toggle);
    if (await page.evaluate(`document.querySelector('${toggle}').getAttribute("aria-expanded") !== "true"`)) {
      await page.click(toggle);
    }
  };
  const policy = async () => {
    await moreServiceOptions();
    await page.click('#detail-overview [data-action="service-policy"][data-service="web"]');
  };
  const cancelEsc = async (id = "confirm") => { await dialog(id); await page.key("Escape"); await eventually(async () => !(await page.visible(`#${id}-dialog`)), "Escape closes dialog"); await idle(); };
  const closeRisk = async (ok) => {
    await page.waitVisible("#risk-confirm-dialog");
    const sequence = await page.evaluate(`(() => {
      const dialog = document.querySelector("#risk-confirm-dialog");
      const next = Number(dialog.dataset.testCloseSequence || 0) + 1;
      dialog.addEventListener("close", () => { dialog.dataset.testCloseSequence = String(next); }, {once:true});
      return next;
    })()`);
    await page.click(ok ? "#risk-confirm-ok" : "#risk-confirm-cancel");
    await eventually(() => page.evaluate(`Number(document.querySelector("#risk-confirm-dialog").dataset.testCloseSequence || 0) >= ${sequence}`), "risk dialog closed");
    await page.evaluate("new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)))");
  };
  const waitCleanupLoaded = () => eventually(
    () => page.evaluate(`document.querySelector('#disk-cleanup-dialog')?.open && document.querySelector('#disk-cleanup-loading')?.hidden === true`),
    "disk cleanup preview loaded",
  );
  const closeCleanup = async (via = "cancel") => {
    if (via === "escape") await page.key("Escape");
    else await page.click(via === "close" ? "#disk-cleanup-close" : "#disk-cleanup-cancel");
    await eventually(async () => !(await page.visible("#disk-cleanup-dialog")), "disk cleanup dialog closed");
    await page.evaluate("new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)))");
  };

  await test("view and refresh never update images; lifecycle follows actual actions", async () => {
    await reset(); await page.click("#workspace-refresh");
    await eventually(() => page.visible('#detail-overview [data-action="update"]'), "refreshed detail");
    assert.equal(state.calls.length,0);
    const pending = hold("/api/apps/alpha/stop");
    await page.click("#detail-stop"); await eventually(() => pending.seen, "stop pending");
    assert.equal(await page.evaluate(`document.querySelector('#detail-stop').disabled`),true);
    pending.release(); await status("succeeded"); await idle();
    assert.ok(await page.visible("#detail-start")); assert.equal(await page.visible("#detail-stop"),false);
    await page.click("#detail-start"); await status("succeeded"); await idle();
    await page.click("#detail-restart"); await status("succeeded"); await idle();
    assert.deepEqual(state.applied.map((call) => call.action),["stop","start","restart"]);
  });

  await test("version and policy edits are drafts until confirmation", async () => {
    await reset();
    const overview = await text("#detail-overview");
    for (const word of ["nginx:1.27","候选","忽略"]) assert.ok(overview.includes(word), `overview missing ${word}`);
    assert.equal(overview.includes("锁定：未锁定"), false, "empty lock line is hidden");
    assert.equal(overview.includes("忽略：无"), false, "empty ignore line is hidden");
    assert.equal(await page.evaluate(`document.querySelectorAll('#detail-overview select[name^="lock-"]').length`),0,"overview does not mutate policy on selection");
    await update(); await dialog("update");
    await page.click('input[name="update-db"]');
    await choose('select[name="target-web"]',"2.0");
    await choose('select[name="lock-web"]',"^1.27");
    await capture("versions",1440); await capture("versions",375);
    await close(false,"update"); await idle();
    assert.equal(state.calls.length,0);
    await update(); await dialog("update");
    assert.equal(await page.evaluate(`document.querySelector('input[name="update-db"]').checked`),true);
    assert.equal(await page.evaluate(`document.querySelector('select[name="lock-web"]').value`),"");
    await cancelEsc("update"); assert.equal(state.calls.length,0);
    await update(); await dialog("update");
    await page.click('input[name="update-db"]');
    await close(true,"update"); await status("succeeded"); await idle();
    assert.deepEqual(state.applied[0].body,{services:[{name:"web",tag:"1.28"}]});
    const app = state.apps.find((app) => app.id === "alpha");
    assert.equal(app.service_images[0].image,"nginx:1.28");
    assert.equal(app.service_images[1].image,"postgres:16","unselected service remains unchanged");
  });

  await test("no candidates still permits confirmed policy changes; no history hides rollback", async () => {
    await reset("steady");
    assert.equal(await page.visible('#detail-overview [data-action="update"]'),false);
    assert.equal(await page.visible('#detail-overview [data-action="rollback"]'),false);
    assert.match(await text(".rollback-unavailable"),/当前没有可用/);
    await policy(); await dialog("update");
    assert.equal(await page.evaluate(`document.querySelector('input[name="update-web"]').disabled`),true);
    await choose('select[name="lock-web"]',"");
    await page.click('input[data-clear-ignore="true"]');
    await close(false,"update"); await idle(); assert.equal(state.calls.length,0);
    await policy(); await dialog("update");
    await choose('select[name="lock-web"]',""); await page.click('input[data-clear-ignore="true"]');
    await close(true,"update"); await status("succeeded"); await idle();
    assert.deepEqual(state.applied[0].body,{locks:{web:""},ignore:[{service:"web",tag:"1.26",clear:true}]});
    assert.equal(state.apps.find((app) => app.id === "steady").service_images[0].image,"nginx:1.27");
    await reset("single"); await update(); await close(true,"update"); await status("succeeded"); await idle();
    assert.deepEqual(state.applied[0].body.services,[{name:"web",tag:"1.28"}]);
  });

  await test("floating digest candidates are selectable from app and individual service updates", async () => {
    for (const entry of ["update", "service"]) {
      state.reset();
      state.asyncUpdates = true;
      state.apps[0].service_images[1] = {name:"db", image:"example/worker:latest", tag:"latest", update:true, default_tag:"latest", candidates:[{tag:"latest",digest:true}]};
      await navigate("?agent_id=node-a"); await page.click('[data-id="alpha"] [data-action="detail"]'); await page.waitVisible("#app-detail");
      if (entry === "update") await update();
      else await page.click('#detail-overview [data-action="service-update"][data-service="db"]');
      await dialog("update");
      if (entry === "update") await page.click('input[name="update-web"]');
      assert.equal(await page.evaluate(`document.querySelector('input[name="update-db"]').checked`), true);
      await page.click('select[name="target-db"]'); await page.key("Escape");
      assert.equal(await page.evaluate(`document.querySelector('select[name="target-db"]').value`), "latest");
      await close(true,"update"); await status("running"); await status("succeeded"); await idle();
      assert.deepEqual(state.applied[0].body.services,[{name:"db",tag:"latest"}]);
      assert.equal(state.imageUpdatePolls, 2);
    }
  });

  await test("application rows stay one line when a stack has many services", async () => {
    state.reset();
    const images = Array.from({length:20}, (_, i) => ({name:`service-${i}`,image:`registry.example.test/${"namespace/".repeat(15)}worker-${i}:latest`}));
    Object.assign(state.apps[0], {service_images:images, services:images.map(s => s.name)});
    await navigate("?agent_id=node-a"); await page.waitVisible('[data-id="alpha"]');
    for (const width of [1440,375]) {
      await capture("bounded-services",width);
      const box = await page.evaluate(`(() => {const card=document.querySelector('[data-id="alpha"]'), preview=card.querySelector('[data-app-image]'); return {rows:preview.querySelectorAll('.app-card-image-row').length,height:card.getBoundingClientRect().height,width:card.getBoundingClientRect().width,rem:parseFloat(getComputedStyle(document.documentElement).fontSize),copy:preview.textContent,overflow:document.documentElement.scrollWidth>document.documentElement.clientWidth};})()`);
      assert.equal(box.rows, 2, "a long service list shows two versions and keeps the rest collapsed");
      assert.ok(box.height < box.rem * 19, `card height stays bounded: ${box.height}`);
      assert.ok(box.width <= width);
      assert.equal(box.overflow, false);
      assert.match(box.copy, /另有 18 个服务/);
    }
    await page.click('[data-id="alpha"] [data-action="detail"]'); await page.waitVisible("#app-detail");
    assert.equal(await page.evaluate(`document.querySelectorAll('#detail-overview .overview-service').length`),20);
  });

  await test("version policy cannot accidentally update a service image", async () => {
    await reset(); await policy(); await dialog("update");
    assert.equal(await page.visible('input[name="update-web"]'),false);
    assert.equal(await text("#update-title"),"版本策略");
    assert.equal(await text("#update-confirm"),"保存策略");
    await choose('select[name="lock-web"]',"^1.27");
    await close(true,"update"); await status("succeeded"); await idle();
    assert.deepEqual(state.applied[0].body,{locks:{web:"^1.27"}});
    assert.equal(state.apps[0].service_images[0].image,"nginx:1.27");
  });

  await test("inventory searches services and images and filters status without mutations", async () => {
    state.reset(); state.apps[2].status="已停止";
    await navigate("?agent_id=node-a"); await page.waitVisible('[data-id="alpha"]');
    await page.evaluate(`(() => {const search=document.querySelector('#app-search'); search.value='postgres'; search.dispatchEvent(new Event('input',{bubbles:true}));})()`);
    assert.equal(await page.visible('[data-id="alpha"]'),true);
    assert.equal(await page.visible('[data-id="single"]'),false);
    await page.evaluate(`(() => {const search=document.querySelector('#app-search'); search.value='missing-image'; search.dispatchEvent(new Event('input',{bubbles:true}));})()`);
    assert.equal(await page.visible('#app-no-results'),true);
    await page.evaluate(`(() => {const search=document.querySelector('#app-search'); search.value=''; search.dispatchEvent(new Event('input',{bubbles:true}));})()`);
    await choose('#app-filter','stopped');
    assert.equal(await page.visible('[data-id="steady"]'),true);
    assert.equal(await page.visible('[data-id="alpha"]'),false);
    assert.equal(state.calls.length,0);
    await page.selectAgent('node-b');
    assert.equal(await page.evaluate(`document.querySelector('#app-filter').value`),'all');
  });

  await test("rollback identifies current and prior deployment and cancellation never submits", async () => {
    await reset();
    for (const mode of ["cancel","escape","confirm"]) {
      await page.click('#detail-overview [data-action="rollback"]'); await dialog();
      assert.match(await text("#confirm-body"),/节点.*alpha.*\n当前镜像：.*\n目标：.*上一部署版本/);
      assert.equal(await page.visible("#confirm-diff .compose-diff-block"), true, "rollback confirmation renders Compose diff preview");
      assert.match(await text("#confirm-diff"), /nginx:1\.26/);
      if (mode === "escape") await cancelEsc();
      else await close(mode === "confirm");
      await idle();
      assert.equal(state.applied.length,mode === "confirm" ? 1 : 0);
    }
    assert.equal(state.applied[0].action,"rollback");
    assert.equal(state.apps[0].version,"nginx:1.26");
  });

  await test("restore and rollback Compose diffs redact inline YAML secrets without false diffs and translate cleanly in en-US", async () => {
    state.reset();
    state.apps[0].compose = [
      "services:",
      "  web:",
      "    image: nginx:1.27-alpine",
      "    environment:",
      "      - POSTGRES_PASSWORD=super-secret-db-pass",
      "      API_KEY: demo-api-key-val",
      "      DATABASE_URL: https://admin:super-secret-url@db.internal/app",
    ].join("\n") + "\n";
    state.apps[0].rollback_compose = [
      "services:",
      "  web:",
      "    image: nginx:1.26-alpine",
      "    environment:",
      "      - POSTGRES_PASSWORD=***",
      "      API_KEY: ***",
      "      DATABASE_URL: https://***:***@db.internal/app",
    ].join("\n");
    state.apps[0].rollback_image = "nginx:1.26-alpine";
    state.backups[0].compose_preview = [
      "services:",
      "  web:",
      "    image: nginx:1.27-alpine",
      "    environment:",
      "      - POSTGRES_PASSWORD=***",
      "      API_KEY: ***",
      "      DATABASE_URL: https://***:***@db.internal/app",
    ].join("\n");

    await navigate("?agent_id=node-a"); await page.waitVisible('[data-id="alpha"]');
    await page.click('[data-id="alpha"] [data-action="detail"]'); await page.waitVisible("#app-detail");

    // 1) Rollback diff must redact all inline secrets and show ONLY the real image diff (no false secret diff lines).
    await page.click('#detail-overview [data-action="rollback"]'); await dialog();
    const rbDiff = await text("#confirm-diff");
    for (const leaked of ["super-secret-db-pass", "demo-api-key-val", "super-secret-url"]) {
      assert.equal(rbDiff.includes(leaked), false, `rollback diff must not leak ${leaked}`);
    }
    const rbDelLines = await page.evaluate(`Array.from(document.querySelectorAll('#confirm-diff .compose-diff-line[data-kind="del"]')).map((el) => el.textContent)`);
    const rbAddLines = await page.evaluate(`Array.from(document.querySelectorAll('#confirm-diff .compose-diff-line[data-kind="add"]')).map((el) => el.textContent)`);
    assert.equal(rbDelLines.length, 1, `expected only 1 deleted line (image), got ${JSON.stringify(rbDelLines)}`);
    assert.equal(rbAddLines.length, 1, `expected only 1 added line (image), got ${JSON.stringify(rbAddLines)}`);
    assert.match(rbDelLines[0], /nginx:1\.27-alpine/);
    assert.match(rbAddLines[0], /nginx:1\.26-alpine/);

    // Verify en-US translation of rollback confirmation body has zero Chinese UI leakage.
    await page.evaluate(`window.NREUI.i18n.setLocale("en-US")`);
    await page.evaluate(`new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)))`);
    const enRollbackBody = await text("#confirm-body");
    const enRollbackDiff = await text("#confirm-diff");
    assert.match(enRollbackBody, /Node .+ · App alpha\nCurrent image: .+\nTarget: nginx:1\.26-alpine \(previous server-recorded deployment\)\. App services will be recreated/, `en-US rollback confirm body must translate cleanly: ${enRollbackBody}`);
    assert.doesNotMatch(enRollbackBody.replace("节点 A", ""), /[\u4e00-\u9fff]/, `en-US rollback confirm body must not leak Chinese UI copy: ${enRollbackBody}`);
    assert.doesNotMatch(enRollbackDiff, /[\u4e00-\u9fff]/, `en-US rollback diff must not leak Chinese: ${enRollbackDiff}`);
    await page.evaluate(`window.NREUI.i18n.setLocale("zh-CN")`);
    await page.evaluate(`new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)))`);
    await close(false); await idle();

    // 2) Restore backup diff with matching redacted secrets must report no false diff and never leak plaintext.
    await page.click('#detail-nav [data-section="backup"]'); await page.waitVisible("#backup-scope-card");
    await page.waitVisible('.backup-list [data-action="backup-restore"]');
    await page.click('.backup-list [data-action="backup-restore"]'); await page.waitVisible("#restore-dialog");
    const restoreDiffText = await text("#restore-diff");
    for (const leaked of ["super-secret-db-pass", "demo-api-key-val", "super-secret-url"]) {
      assert.equal(restoreDiffText.includes(leaked), false, `restore diff must not leak ${leaked}`);
    }
    assert.match(restoreDiffText, /无变更/, `unchanged secrets must not produce false diff in restore preview: ${restoreDiffText}`);
    await page.click("#restore-cancel");
    await eventually(async () => !(await page.visible("#restore-dialog")), "restore dialog closed");
    await idle();
  });

  await test("changed server risk digests require fresh confirmation and cancellation applies nothing", async () => {
    await reset(); state.riskDigests = ["risk-a","risk-b"];
    await update(); await close(true,"update"); await page.waitVisible("#risk-confirm-dialog");
    assert.match(await text("#risk-confirm-context"),/节点.*节点 A.*应用 alpha/);
    assert.match(await text("#risk-confirm-groups"),/fixture-risk-a/);
    await closeRisk(true); await page.waitVisible("#risk-confirm-dialog"); assert.match(await text("#risk-confirm-groups"),/fixture-risk-b/);
    await capture("risk-confirm",375); await closeRisk(false); await idle();
    assert.equal(state.applied.length,0);
    assert.deepEqual(state.calls.map((call) => call.body.confirm),[undefined,"risk-a"]);
    state.riskDigests = ["risk-a","risk-b"];
    await update(); await close(true,"update"); await closeRisk(true); await closeRisk(true); await status("succeeded"); await idle();
    assert.equal(state.applied.length,1);
    assert.equal(state.applied[0].body.confirm,"risk-b");
  });

  await test("successful lifecycle actions report a separate refresh failure without resubmission", async () => {
    for (const action of ["stop","restart","update","rollback","delete"]) {
      await reset(); state.listError = true;
      if (["stop","restart"].includes(action)) await page.click(`#detail-${action}`);
      else {
        await page.click(`#detail-overview [data-action="${action}"]`);
        await close(true, action === "update" ? "update" : "confirm");
      }
      await status("partial"); await idle();
      assert.match(await text("#app-status"),/已.*刷新失败/);
      assert.equal(state.applied.length,1);
      assert.equal(state.calls.length,1);
      state.listError = false; await page.click("#workspace-refresh");
      await delay(100); assert.equal(state.calls.length,1);
    }
    await reset(); state.listError = "partial";
    await page.click("#detail-stop"); await status("partial"); await idle();
    assert.match(await text("#app-status"),/已停止.*刷新失败/);
    assert.equal(state.applied.length,1);
    assert.ok(await page.visible("#app-detail"), "usable application data stays visible after a partial read");
  });

  await test("deletion explains linked rules and distinguishes rule, app and partial failures", async () => {
    await reset();
    await page.click('#detail-overview [data-action="delete"]'); await dialog();
    assert.match(await text("#confirm-body"),/关联 HTTP 规则.*\n当前显示的入口：alpha.example.test/);
    await capture("delete-confirm",1440); await close(false); await idle(); assert.equal(state.calls.length,0);
    await page.click('#detail-overview [data-action="delete"]'); await cancelEsc(); assert.equal(state.calls.length,0);
    for (const mode of ["rules-failed","after-rules","app-failed"]) {
      await reset(); state.deleteMode = mode;
      if (mode === "app-failed") state.apps[0].rules = [];
      await page.click('#detail-overview [data-action="delete"]'); await close(true);
      await status(mode === "after-rules" ? "partial" : "failed"); await idle();
      const message = await text("#app-status");
      assert.match(message,mode === "rules-failed" ? /HTTP 规则删除失败/ : mode === "after-rules" ? /规则已.*删除，但应用仍在/ : /删除应用失败/);
      assert.equal(state.apps.some((app) => app.id === "alpha"),true);
      assert.equal(state.applied.length,0);
      if (mode === "rules-failed") assert.equal(state.apps[0].rules.length,1);
      if (mode === "after-rules") assert.equal(state.apps[0].rules.length,0);
    }
  });

  await test("cleanup preview, 4-category metrics, empty state and repeated cancellations never submit", async () => {
    await reset(); await page.click("#detail-back");
    for (const mode of ["empty","cancel","escape","close"]) {
      state.cleanupPreview.empty = mode === "empty";
      await page.click("#disk-cleanup"); await waitCleanupLoaded();
      assert.match(await text("#disk-cleanup-context"),/节点 A/);
      const categories = await page.evaluate(`Array.from(document.querySelectorAll('#disk-cleanup-metrics .ui-metric')).map((card) => ({cat: card.dataset.category, label: card.querySelector('.ui-metric__label')?.textContent?.trim(), value: card.querySelector('.ui-metric__value')?.textContent?.trim()}))`);
      assert.deepEqual(categories.map((c) => c.cat), ["images", "build_cache", "containers", "local_volumes"], "disk cleanup drawer shows all 4 df categories");
      assert.equal(categories[0].value, "1.4GB");
      assert.equal(categories[2].value, "48MB");
      assert.equal(categories[3].value, "2.1GB");
      const scopeCopy = await text("#disk-cleanup-scope");
      assert.match(scopeCopy, /闲置镜像/);
      assert.match(scopeCopy, /构建缓存/);
      assert.match(scopeCopy, /容器与本地数据卷不受影响/);
      assert.doesNotMatch(scopeCopy, /keep-storage|dangling|SIZE |RECLAIMABLE /);
      if (mode === "empty") {
        assert.equal(await page.visible("#disk-cleanup-confirm"), false);
        assert.equal(await page.visible("#disk-cleanup-empty"), true);
      } else {
        assert.equal(await page.visible("#disk-cleanup-confirm"), true);
      }
      await closeCleanup(mode === "empty" ? "cancel" : mode);
      await idle(); assert.equal(state.calls.length,0);
    }
    state.previewError = true;
    await page.click("#disk-cleanup"); await waitCleanupLoaded();
    assert.equal(await page.visible("#disk-cleanup-error"), true);
    assert.match(await text("#disk-cleanup-error"), /无法读取磁盘占用/);
    assert.equal(await page.visible("#disk-cleanup-confirm"), false);
    await closeCleanup("cancel"); await idle();
    assert.equal(state.calls.length,0);
  });

  await test("cleanup step results distinguish partial and success; accepted alone is insufficient", async () => {
    for (const mode of ["partial","success","accepted-only","raw-docker"]) {
      await reset(); await page.click("#detail-back");
      if (mode === "partial") Object.assign(state.cleanupResult,{status:"partial",builder_cache_status:"failed",builder_cache:"缓存清理失败。"});
      if (mode === "accepted-only") state.cleanupResult = null;
      if (mode === "raw-docker") Object.assign(state.cleanupResult,{
        status:"success", images_status:"success", builder_cache_status:"success",
        images:"Deleted Images:\nuntagged: sha256:573fcdfd9eba\ndeleted: sha256:573fcdfd9eba\nTotal reclaimed space: 12MB\n",
        builder_cache:"Flag --keep-storage has been deprecated, keep-storage flag has been changed to reserved-space Total: 0B",
      });
      await page.click("#disk-cleanup"); await waitCleanupLoaded();
      if (mode === "partial") await capture("cleanup-confirm",375);
      await page.click("#disk-cleanup-confirm");
      await status(mode === "partial" ? "partial" : mode === "accepted-only" ? "failed" : "succeeded"); await idle();
      assert.equal(state.calls.length,1);
      assert.deepEqual(state.calls[0].body,{agent_id:"node-a",confirm:true});
      const message = await text("#app-status");
      if (mode === "partial") {
        assert.match(message,/镜像：完成/); assert.match(message,/构建缓存：失败/);
        assert.equal(await page.visible("#disk-cleanup-result"), true);
        assert.match(await text("#disk-cleanup-result"), /构建缓存.*失败/);
      }
      if (mode === "accepted-only") {
        assert.match(message,/未获得可确认的清理结果/);
        assert.equal(await page.visible("#disk-cleanup-error"), true);
      }
      if (mode === "raw-docker") {
        assert.doesNotMatch(message,/sha256:/);
        assert.doesNotMatch(message,/keep-storage/);
        assert.doesNotMatch(message,/deprecated/i);
        assert.match(message,/已清理 1 个闲置镜像/);
        assert.match(message,/回收 12MB/);
      }
      await closeCleanup("cancel");
    }
  });


  const backupSection = async (id = "alpha") => {
    await reset(id);
    await page.click('#detail-nav [data-section="backup"]');
    await page.waitVisible("#backup-scope-card");
  };
  const fill = async (selector, value) => {
    await page.evaluate(`(() => {
      const node = document.querySelector(${JSON.stringify(selector)});
      if (!node) throw new Error('Missing input: ' + ${JSON.stringify(selector)});
      node.scrollIntoView({ block: 'center' });
      node.focus();
      node.value = ${JSON.stringify(value)};
      node.dispatchEvent(new Event('input', { bubbles: true }));
      node.dispatchEvent(new Event('change', { bubbles: true }));
    })()`);
  };
  const closeRestore = async (ok) => {
    await page.waitVisible("#restore-dialog");
    const sequence = await page.evaluate(`(() => {
      const dialog = document.querySelector('#restore-dialog');
      const next = Number(dialog.dataset.testCloseSequence || 0) + 1;
      dialog.addEventListener('close', () => { dialog.dataset.testCloseSequence = String(next); }, {once:true});
      return next;
    })()`);
    await page.click(ok ? "#restore-confirm" : "#restore-cancel");
    await eventually(() => page.evaluate(`Number(document.querySelector('#restore-dialog').dataset.testCloseSequence || 0) >= ${sequence}`), "restore dialog close event");
    await page.evaluate("new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)))");
  };
  const backupCalls = (action) => state.calls.filter((call) => call.action === action);

  await test("app backup tab shows scope preview, multi-s3 selector, note, no node backup, and empty-repo CTA", async () => {
    await reset();
    const overviewCopy = await text("#detail-overview");
    assert.match(overviewCopy, /S3 仓库|2 个|升级前快照|备份/);
    await page.click('#detail-nav [data-section="backup"]');
    await page.waitVisible("#backup-run-form");
    // Complete removal of node-backup and legacy inline settings UI.
    assert.equal(await page.evaluate(`document.querySelector('#backup-destination, #backup-target, #backup-settings-form') === null`), true, "legacy node/settings controls are completely absent");
    assert.doesNotMatch(await text("#detail-backup"), /节点备份|备机节点/);
    // Compose Backup Scope preview shows included items and skipped host binds.
    const scope = await text("#backup-scope-card");
    for (const word of ["compose.yaml", "./docs", "pgdata", "命名卷", "/var/log/nginx", "已跳过宿主机挂载"]) {
      assert.ok(scope.includes(word), `backup scope missing ${word}`);
    }
    assert.equal(await page.evaluate(`document.querySelectorAll('#backup-scope-card [data-skipped="true"]').length`), 1);
    const repoOptions = await page.evaluate(`Array.from(document.querySelectorAll('#backup-repo-select option')).map((o) => o.value)`);
    assert.deepEqual(repoOptions, ["primary-s3", "lan-minio"]);
    assert.equal(await page.evaluate(`document.querySelector('#backup-repo-select').value`), "primary-s3", "default repo is preselected");
    const row = await text('.backup-list tbody tr[data-record="alpha-20261022T080910Z"]');
    for (const word of ["升级前快照", "1.0 MiB", "主存储 S3", "节点 A"]) assert.ok(row.includes(word), `backup row missing ${word}`);
    await choose("#backup-repo-select", "lan-minio");
    await fill("#backup-note-input", "发布前全量快照");
    await page.click("#backup-run"); await status("succeeded"); await idle();
    assert.equal(backupCalls("backup-run").length, 1);
    assert.deepEqual(backupCalls("backup-run")[0].body, { app_id: "alpha", repository_id: "lan-minio", note: "发布前全量快照" });
    await eventually(() => page.evaluate(`document.querySelectorAll('.backup-list tbody tr').length === 2`), "backup list refreshed after run");
    assert.match(await text('.backup-list tbody tr:first-child'), /发布前全量快照.*2\.0 MiB.*内网 MinIO/, "newest snapshot appears first");
    await page.click('#backup-scope-card input[name="host_binds"]');
    assert.equal(await page.evaluate(`document.querySelectorAll('#backup-scope-card [data-skipped="true"]').length`), 0);
    await capture("backup-host-mount", 1440);
    state.backupActionError = "发起备份失败，请检查 S3 备份仓库配置与目标节点状态";
    await page.click("#backup-run"); await status("failed"); await idle();
    assert.equal(backupCalls("backup-run").length, 2);
    assert.deepEqual(backupCalls("backup-run")[1].body.host_binds, ["/var/log/nginx"]);
    state.backupActionError = "";
    // Empty S3 repository pool shows onboarding CTA to Backup Center.
    state.backupRepos = [];
    await page.click('[data-action="refresh-backup"]');
    await page.waitVisible("#backup-setup-repo");
    assert.equal(await page.visible("#backup-run-form"), false);
    await page.click("#backup-setup-repo");
    await page.waitVisible("#backup-center-view");
    assert.equal(await page.evaluate(`document.querySelector('#backup-tab-repos').getAttribute('aria-selected')`), "true");
  });

  await test("backup center filters snapshots, syncs remote S3 metadata, and deletes with confirmation", async () => {
    state.reset();
    await navigate("?agent_id=node-a"); await page.waitVisible('[data-id="alpha"]');
    await page.click("#nav-tab-automation"); await page.waitVisible("#backup-center-view");
    await page.waitVisible('#backup-center-snapshots .backup-list tbody tr[data-record="legacy-20261020T060000Z"]');
    assert.match(await text('#backup-center-snapshots tr[data-record="legacy-20261020T060000Z"]'), /legacy-wiki.*已删除.*内网 MinIO/);
    await capture("backup-center", 1440); await capture("backup-center", 375);
    await fill("#backup-snapshot-search", "下线归档");
    assert.equal(await page.evaluate(`document.querySelectorAll('#backup-center-snapshots .backup-list tbody tr').length`), 1);
    await fill("#backup-snapshot-search", "");
    await choose("#backup-snapshot-repo-filter", "primary-s3");
    assert.equal(await page.evaluate(`document.querySelectorAll('#backup-center-snapshots .backup-list tbody tr').length`), 1);
    await choose("#backup-snapshot-repo-filter", "");
    await choose("#backup-snapshot-app-filter", "legacy-wiki");
    assert.equal(await page.evaluate(`document.querySelectorAll('#backup-center-snapshots .backup-list tbody tr').length`), 1);
    await choose("#backup-snapshot-app-filter", "");
    // Sync remote S3 metadata imports ghost-blog (deleted app) idempotently.
    await page.click("#backup-center-sync-btn"); await status("succeeded"); await idle();
    assert.ok(backupCalls("backup-repo-sync").some((call) => call.id === "primary-s3" && call.body.agent_id === "node-a"));
    await page.waitVisible('#backup-center-snapshots tr[data-record="ghost-20261025T120000Z"]');
    assert.match(await text('#backup-center-snapshots tr[data-record="ghost-20261025T120000Z"]'), /ghost-blog.*已删除.*远端导入快照/);
    // Backup delete confirms before sending server confirm token.
    const targetDelete = '#backup-center-snapshots tr[data-record="alpha-20261022T080910Z"] [data-action="backup-delete"]';
    for (const mode of ["cancel", "escape", "confirm"]) {
      await page.click(targetDelete); await dialog();
      assert.match(await text("#confirm-title"), /删除备份/);
      assert.match(await text("#confirm-body"), /S3 远端归档/);
      if (mode === "escape") await cancelEsc();
      else await close(mode === "confirm");
      await idle();
      assert.equal(backupCalls("backup-delete").length, mode === "confirm" ? 1 : 0, `${mode} dispatch count`);
    }
    assert.deepEqual(backupCalls("backup-delete")[0].body, {
      record_id: "alpha-20261022T080910Z",
      confirm: "alpha",
      agent_id: "node-a",
      local_only: false,
    });
    assert.equal(await page.visible('#backup-center-snapshots tr[data-record="alpha-20261022T080910Z"]'), false);
  });

  await test("S3 repositories support multi-repo CRUD, http plaintext warning, test connection, and zero extra confirm on save", async () => {
    state.reset();
    await navigate("?agent_id=node-a"); await page.waitVisible('[data-id="alpha"]');
    await page.click("#nav-tab-automation"); await page.waitVisible("#backup-center-view");
    await page.click("#backup-tab-repos"); await page.waitVisible('[data-repo-id="primary-s3"]');
    assert.match(await text('[data-repo-id="primary-s3"]'), /默认仓库.*凭证已配置/);
    assert.match(await text('[data-repo-id="lan-minio"]'), /内网 HTTP 明文.*凭证已配置/);
    await page.click("#backup-repo-add"); await page.waitVisible("#backup-repo-dialog");
    assert.equal(await page.visible("#backup-repo-http-warning"), false);
    await fill("#backup-repo-name", "内网备库");
    await fill("#backup-repo-id", "intranet-s3");
    await fill("#backup-repo-endpoint", "http://10.0.0.8:9000");
    assert.equal(await page.visible("#backup-repo-http-warning"), true, "http:// endpoint displays plaintext warning");
    await fill("#backup-repo-endpoint", "https://r2.example.test");
    assert.equal(await page.visible("#backup-repo-http-warning"), false, "https:// endpoint hides plaintext warning");
    await fill("#backup-repo-endpoint", "http://10.0.0.8:9000");
    assert.equal(await page.visible("#backup-repo-http-warning"), true);
    await fill("#backup-repo-bucket", "offsite");
    await fill("#backup-repo-region", "");
    await fill("#backup-repo-prefix", "homelab");
    await fill("#backup-repo-ak", "FIXTUREKEY");
    await fill("#backup-repo-sk", "fixture-secret");
    // Pre-save Test Connection (failure then success).
    state.backupTestError = "无法连接到 S3 端点，请检查地址、端口及节点网络";
    await page.click("#backup-repo-test");
    await eventually(() => page.evaluate(`document.querySelector('#backup-repo-test-result')?.dataset.tone === 'error'`), "test failure shown inline");
    assert.match(await text("#backup-repo-test-result"), /无法连接到 S3 端点/);
    state.backupTestError = "";
    await page.click("#backup-repo-test");
    await eventually(() => page.evaluate(`document.querySelector('#backup-repo-test-result')?.dataset.tone === 'success'`), "test success shown inline");
    assert.match(await text("#backup-repo-test-result"), /连接测试通过/);
    assert.equal(backupCalls("backup-repo-test").length, 2);
    // Save directly without any extra confirm dialog.
    await page.click("#backup-repo-submit");
    await eventually(async () => !(await page.visible("#backup-repo-dialog")), "repo drawer closed on save");
    assert.equal(await page.visible("#confirm-dialog"), false, "saving S3 repository requires zero extra confirmation");
    assert.equal(backupCalls("backup-repo-save").length, 1);
    assert.deepEqual(backupCalls("backup-repo-save")[0].body, {
      id: "intranet-s3", name: "内网备库", endpoint: "http://10.0.0.8:9000", region: "",
      bucket: "offsite", prefix: "homelab", is_default: false, test_agent_id: "node-a",
      access_key_id: "FIXTUREKEY", secret_access_key: "fixture-secret",
    });
    await page.waitVisible('[data-repo-id="intranet-s3"]');
    assert.match(await text('[data-repo-id="intranet-s3"]'), /内网 HTTP 明文/);
    // Set default & test connection on saved repo card.
    await page.click('[data-repo-id="intranet-s3"] [data-repo-action="set-default"]');
    await status("succeeded"); await idle();
    assert.equal(await page.evaluate(`document.querySelector('[data-repo-id="intranet-s3"]').dataset.default`), "true");
    await page.click('[data-repo-id="intranet-s3"] [data-repo-action="test"]');
    await eventually(() => page.evaluate(`document.querySelector('[data-repo-id="intranet-s3"] .backup-repo-inline-status')?.dataset.tone === 'success'`), "saved repo test succeeded");
    // Edit repo leaving AK/SK blank preserves credentials.
    await page.click('[data-repo-id="intranet-s3"] [data-repo-action="edit"]');
    await page.waitVisible("#backup-repo-dialog");
    assert.equal(await page.evaluate(`document.querySelector('#backup-repo-id').readOnly`), true);
    assert.equal(await page.evaluate(`document.querySelector('#backup-repo-ak').value`), "");
    await choose("#backup-repo-test-agent", "node-b");
    await fill("#backup-repo-name", "内网备库 V2");
    await page.click("#backup-repo-submit");
    await eventually(async () => !(await page.visible("#backup-repo-dialog")), "repo edit saved");
    assert.match(await text('[data-repo-id="intranet-s3"]'), /内网备库 V2.*凭证已配置/);
    assert.equal(backupCalls("backup-repo-save").at(-1).body.test_agent_id, "node-b");
    await page.click('[data-repo-id="intranet-s3"] [data-repo-action="test"]');
    await eventually(() => backupCalls("backup-repo-test").at(-1).body.agent_id === "node-b", "saved node used for test");
    await page.click('[data-repo-id="intranet-s3"] [data-repo-action="sync"]');
    await eventually(() => backupCalls("backup-repo-sync").at(-1)?.body.agent_id === "node-b", "saved node used for sync");
    await idle();
    await page.click('[data-repo-id="intranet-s3"] [data-repo-action="edit"]');
    await page.waitVisible("#backup-repo-dialog");
    assert.equal(await page.evaluate("document.querySelector('#backup-repo-test-agent').value"), "node-b");
    await page.click("#backup-repo-cancel");
    // Delete repo confirms before sending DELETE.
    await page.click('[data-repo-id="intranet-s3"] [data-repo-action="delete"]'); await dialog();
    await close(false); await idle();
    assert.equal(backupCalls("backup-repo-delete").length, 0);
    await page.click('[data-repo-id="intranet-s3"] [data-repo-action="delete"]'); await dialog();
    await close(true); await status("succeeded"); await idle();
    assert.equal(backupCalls("backup-repo-delete").length, 1);
    assert.equal(await page.visible('[data-repo-id="intranet-s3"]'), false);
  });

  await test("single-layer restore dialog handles existing-app overwrite confirm and deleted-app zero-app restore", async () => {
    // 1) Existing app overwrite restore from App Backup Tab.
    await backupSection();
    await page.click('.backup-list [data-action="backup-restore"]'); await page.waitVisible("#restore-dialog");
    assert.equal(await page.visible("#restore-diff .compose-diff-block"), true, "restore dialog shows Compose diff preview");
    assert.match(await text("#restore-diff"), /nginx:1\.26-alpine/);
    const agentValues = await page.evaluate(`Array.from(document.querySelectorAll('#restore-agent option:not([disabled])')).map((option) => option.value)`);
    assert.ok(agentValues.includes("node-a") && agentValues.includes("node-b"), `online ready agents including zero-app node-b: ${JSON.stringify(agentValues)}`);
    assert.equal(await page.evaluate(`document.querySelector('#restore-agent option[value="offline"]')?.disabled`), true, "offline agent is disabled");
    assert.equal(await page.visible("#restore-overwrite-box"), true, "existing app requires inline overwrite confirm");
    assert.equal(await page.visible("#restore-fresh-note"), false);
    assert.equal(await page.evaluate(`document.querySelector('#restore-confirm').disabled`), true, "submit stays disabled before typing app ID");
    await fill("#restore-confirm-input", "wrong-app");
    assert.equal(await page.evaluate(`document.querySelector('#restore-confirm').disabled`), true);
    await closeRestore(false); await idle();
    assert.equal(backupCalls("backup-restore").length, 0, "cancelled restore submits nothing");
    await page.click('.backup-list [data-action="backup-restore"]'); await page.waitVisible("#restore-dialog");
    await choose("#restore-agent", "node-b");
    await fill("#restore-confirm-input", "alpha");
    assert.equal(await page.evaluate(`document.querySelector('#restore-confirm').disabled`), false, "exact app ID enables single-layer restore button");
    await capture("restore-overwrite", 375);
    await closeRestore(true);
    assert.equal(await page.visible("#confirm-dialog"), false, "no second confirmation dialog appears");
    await status("succeeded"); await idle();
    assert.deepEqual(backupCalls("backup-restore")[0].body, {
      record_id: "alpha-20261022T080910Z",
      target_agent_id: "node-b",
      confirm: "alpha",
    });

    // 2) Deleted app cross-node restore onto zero-app node-b from Backup Center.
    state.reset();
    await navigate("?agent_id=node-a"); await page.waitVisible('[data-id="alpha"]');
    await page.click("#nav-tab-automation"); await page.waitVisible("#backup-center-view");
    await page.waitVisible('#backup-center-snapshots tr[data-record="legacy-20261020T060000Z"]');
    await page.click('#backup-center-snapshots tr[data-record="legacy-20261020T060000Z"] [data-action="backup-restore"]');
    await page.waitVisible("#restore-dialog");
    assert.equal(await page.visible("#restore-diff .compose-diff-block"), true, "deleted-app restore dialog shows snapshot Compose preview");
    assert.match(await text("#restore-diff"), /requarks\/wiki:2/);
    assert.match(await text("#restore-summary"), /legacy-wiki.*已删除/);
    assert.equal(await page.visible("#restore-fresh-note"), true, "deleted app shows fresh-restore note");
    assert.equal(await page.visible("#restore-overwrite-box"), false, "deleted app does not require overwrite input");
    assert.equal(await page.evaluate(`document.querySelector('#restore-confirm').disabled`), false);
    await choose("#restore-agent", "node-b");
    await closeRestore(true);
    await status("succeeded"); await idle();
    assert.deepEqual(backupCalls("backup-restore")[0].body, {
      record_id: "legacy-20261020T060000Z",
      target_agent_id: "node-b",
      confirm: "",
    });
    assert.equal(state.apps.some((app) => app.id === "legacy-wiki" && app.agent_id === "node-b"), true, "deleted app restored onto zero-app node-b");
    assert.doesNotMatch(await text('#backup-center-snapshots tr[data-record="legacy-20261020T060000Z"]'), /已删除/);
  });
  await test("old refresh cannot change an operation target during confirmation or submission", async () => {
    await reset();
    const oldList = hold("/api/apps?agent_id=node-a&refresh=1");
    await page.click("#workspace-refresh"); await eventually(() => oldList.seen,"old refresh held");
    await page.click('#detail-overview [data-action="delete"]'); await dialog();
    assert.equal(await page.evaluate(`document.querySelector('#app-detail')?.dataset.appBusy`), "true", "target app is locally busy");
    assert.equal(await page.evaluate(`document.querySelector('.agent-search-select__trigger').disabled`), false, "node picker stays non-blocking");
    oldList.release(); await delay(150);
    assert.match(await text("#confirm-body"),/应用 alpha/);
    const deletion = hold("/api/apps/alpha/delete");
    await close(true); await eventually(() => deletion.seen,"deletion held");
    deletion.release(); await status("succeeded"); await idle();
    assert.deepEqual(state.applied.map((call) => [call.id,call.action]),[["alpha","delete"]]);
  });

  await test("batch mode executes start/stop/restart with confirmation and non-blocking per-app results", async () => {
    state.reset();
    await navigate("?agent_id=node-a");
    await page.waitVisible('[data-id="alpha"]');
    await page.click("#batch-mode-toggle");
    await page.waitVisible("#batch-bar");
    await page.click("#batch-select-all");
    assert.equal(await text("#batch-count"), "已选 3 项");
    await page.click("#batch-clear");
    assert.equal(await text("#batch-count"), "已选 0 项");
    assert.equal(await page.evaluate(`document.querySelector('#batch-restart').disabled`), true);
    await page.click("#batch-select-all");
    // Cancel in confirmation dialog mutates nothing.
    await page.click("#batch-restart");
    await close(false); await idle();
    assert.equal(state.calls.length, 0);

    // Simulate 1 app failing while the other 2 succeed without interruption.
    state.failApps = { single: "节点重启超时" };
    await page.click("#batch-restart");
    await close(true);
    await status("partial"); await idle();
    assert.equal(state.calls.filter((c) => c.action === "restart").length, 3, "all 3 selected apps attempted");
    await page.waitVisible("#batch-result");
    const resultText = await text("#batch-result");
    assert.match(resultText, /成功 2，失败 1/);
    assert.match(resultText, /single.*失败.*节点重启超时/);
    await capture("batch-result", 1440);
  });

  await test("safe batch update separates safe candidates from major/risk/offline apps and executes via async polling", async () => {
    state.reset();
    state.asyncUpdates = true;
    // Clear host mount on alpha so it exercises the major-version skip branch cleanly.
    state.apps[0].mounts = [];
    // Add a risky updatable app (flagged by /api/apps/preview) and an offline updatable app.
    state.apps.push({
      ...state.apps[1],
      id: "risky-app",
      name: "risky-app",
      service_images: [{ ...state.apps[1].service_images[0] }],
    });
    state.apps.push({
      ...state.apps[1],
      id: "offline-app",
      name: "offline-app",
      agent_id: "offline",
      service_images: [{ ...state.apps[1].service_images[0] }],
    });
    state.previewRisks = { "risky-app": [{ kind: "host-mount", target: "/etc/hosts:/etc/hosts" }] };

    await navigate("?agent_id=__all__");
    await page.waitVisible('[data-id="single"]');
    await page.waitVisible("#batch-update-toggle");
    await page.click("#batch-update-toggle");
    await page.waitVisible("#batch-update-dialog");

    const safeText = await text("#batch-update-safe-list");
    const skippedText = await text("#batch-update-skipped-list");
    assert.match(safeText, /single/, "non-major non-risk online app is a safe candidate");
    assert.match(skippedText, /alpha.*跨主版本/, "major-version app is skipped");
    assert.match(skippedText, /risky-app.*高风险/, "risk-probed app is skipped");
    assert.match(skippedText, /offline-app.*离线/, "offline-node app is skipped");
    assert.ok(await page.visible('#batch-update-safe-list .release-notes-disclosure'), "batch update safe candidate mounts Release Notes disclosure");
    await page.click('#batch-update-safe-list .release-notes-disclosure summary');
    await eventually(() => page.evaluate(`document.querySelector('#batch-update-safe-list .release-notes-box__summary')?.textContent?.includes('HTTP/3')`), "expanding batch update Release Notes fetches and renders summary");
    await page.click('#batch-update-safe-list .release-notes-disclosure summary'); // re-collapse before screenshot
    await capture("batch-update-dialog", 1440);

    await page.click("#batch-update-confirm");
    await eventually(() => page.evaluate(`document.querySelector('#batch-update-progress')?.textContent?.includes('批量更新完成')`), "batch update completed");
    await idle();
    assert.deepEqual(state.applied.map((c) => c.id), ["single"], "only the safe candidate was updated");
    assert.ok(state.imageUpdatePolls >= 2, "safe batch update used async polling");
    assert.equal(state.apps.find((a) => a.id === "single").version, "nginx:1.28");
    await page.click("#batch-update-cancel");
    await eventually(async () => !(await page.visible("#batch-update-dialog")), "batch update dialog closed");
    await page.waitVisible("#batch-result");
    assert.match(await text("#batch-result"), /成功 1，跳过 3，失败 0/);
  });

  await test("disk metrics link to the actual lists and open read-only cleanup preview", async () => {
    v050.reset();
    state.reset();
    await navigate("?agent_id=node-a");
    await page.waitVisible("#nav-tab-resources");
    await page.click("#nav-tab-resources");
    await page.waitVisible('[data-resource-target="images"]');
    for (const width of [390, 768, 1440]) {
      await page.send("Emulation.setDeviceMetricsOverride", { width, height: 900, deviceScaleFactor: 1, mobile: false });
      await fill("#resources-search", "no-such-image");
      await page.evaluate(`document.querySelector('[data-resource-target="volumes"]').focus()`);
      assert.equal(await page.evaluate("document.activeElement.dataset.resourceTarget"), "volumes");
      await page.key(" ");
      await page.waitVisible("#resources-panel-volumes tbody tr");
      assert.equal(await page.evaluate("document.activeElement.id"), "res-tab-volumes");
      assert.equal(await page.evaluate("document.documentElement.scrollWidth > innerWidth"), false, "resources overflow at " + width);
      await page.click('[data-resource-target="images"]');
      await page.waitVisible("#resources-panel-images .resources-protected-btn[disabled]");
    }
    await page.click('[data-resource-target="unmanaged"]');
    await page.waitVisible("#resources-panel-unmanaged .unmanaged-card");
    await page.click('[data-resource-target="cleanup"]');
    await waitCleanupLoaded();
    await closeCleanup();
    assert.equal(state.applied.length, 0, "disk shortcuts never execute cleanup");
  });

  await test("a late unmanaged scan cannot repopulate a different node after its own scan fails", async () => {
    v050.reset();
    state.reset();
    await navigate("?agent_id=__all__");
    await page.waitVisible('[data-id="single"]');
    await page.click("#nav-tab-resources");
    await page.waitVisible("#resources-agent");
    await page.waitVisible("#resources-panel-images tbody tr");
    const scan = hold("/api/nodes/unmanaged?agent_id=node-a");
    try {
      await page.click("#res-tab-unmanaged");
      await eventually(() => scan.seen, "node A scan pending");
      await page.click("#res-tab-images");
      await choose("#resources-agent", "node-b");
      await eventually(() => v050.calls.some(c => c.action === "nodes-resources" && c.id === "node-b"), "switched to B");
      scan.release();
      await eventually(() => v050.calls.some(c => c.action === "nodes-unmanaged" && c.id === "node-a"), "node A scan returned");
      v050.unmanagedError = true;
      await page.click("#res-tab-unmanaged");
      await page.waitVisible("#resources-error");
      assert.match(await text("#resources-error"), /扫描未纳管容器失败/);
      assert.equal(await page.evaluate("document.querySelector('#resources-agent').value"), "node-b");
      assert.equal(await page.visible("#resources-panel-unmanaged .unmanaged-card"), false);
    } finally {
      scan.release();
      v050.unmanagedError = false;
    }
  });

  await test("automation schedules and auto-update policies persist and run check-updates", async () => {
    v050.reset();
    state.reset();
    v050.schedules.auto_update_apps.alpha = { last_check_at: "2026-01-02T01:00:00Z" };
    v050.schedules.auto_update_apps.single = { enabled: true, delay_hours: 12 };
    await navigate("?agent_id=node-a");
    await page.waitVisible("#nav-tab-automation");
    await page.click("#nav-tab-automation");
    await page.waitVisible("#backup-tab-schedules");
    await page.click("#backup-tab-schedules");
    await page.waitVisible("#schedule-backup-default-form");
    const policyRow = (selector) => page.evaluate(`document.querySelector(${JSON.stringify(selector)}).closest("tr").textContent`);
    assert.match(await policyRow('[data-schedule-edit-backup="alpha"]'), /继承全局策略.*每天 03:00 执行.*不停机备份/);
    for (const width of [390, 768, 1440]) {
      await page.send("Emulation.setDeviceMetricsOverride", { width, height: 900, deviceScaleFactor: 1, mobile: false });
      assert.ok(await page.evaluate(`document.querySelector('[data-schedule-edit-backup="alpha"]').getBoundingClientRect().right <= innerWidth`), "visible policy action at " + width);
    }
    await page.evaluate(`(() => {
      const form = document.querySelector('#schedule-backup-default-form');
      form.querySelector('input[name="cron"]').value = '0 4 * * *';
      form.querySelector('input[name="keep_last"]').value = '14';
      form.querySelector('input[name="stop_for_consistency"]').checked = true;
    })()`);
    await page.click("#schedule-backup-default-save");
    await eventually(() => v050.calls.some((c) => c.action === "schedule-backup-default" && c.body.cron === "0 4 * * *" && c.body.keep_last === 14 && c.body.stop_for_consistency === true), "PUT /api/schedules/backup/default saved");
    assert.match(await text("#schedule-backup-default-form .cron-preview"), /每天 04:00 执行/, "live Cron explainer reflects saved schedule");

    // Per-app backup override dialog saves custom override via PUT /api/schedules/backup/apps/alpha.
    await page.evaluate(`Array.from(document.querySelectorAll('#backup-center-schedules button')).find((b) => b.textContent.trim() === '配置策略')?.click()`);
    await page.waitVisible("#schedule-app-override-dialog[open]");
    await page.evaluate(`(() => {
      const form = document.querySelector('#schedule-override-form');
      form.querySelector('input[name="cron"]').value = '30 2 * * *';
      form.querySelector('input[name="cron"]').dispatchEvent(new Event('input', { bubbles: true }));
      form.querySelector('input[name="host_binds"]').click();
      form.querySelector('input[name="keep_last"]').value = '5';
      form.querySelector('input[name="stop_for_consistency"]').checked = false;
    })()`);
    await page.click("#schedule-override-submit");
    await eventually(async () => !(await page.visible("#schedule-app-override-dialog[open]")), "override dialog closed");
    assert.ok(v050.calls.some((c) => c.action === "schedule-backup-app" && c.id === "alpha" && c.body.cron === "30 2 * * *" && c.body.keep_last === 5 && c.body.host_binds?.[0] === "/var/log/nginx"), "PUT /api/schedules/backup/apps/alpha saved");
    assert.match(await policyRow('[data-schedule-edit-backup="alpha"]'), /自定义策略.*每天 02:30 执行.*不停机备份/);
    assert.match(await policyRow('[data-schedule-edit-backup="single"]'), /继承全局策略.*每天 04:00 执行.*备份前暂停应用/);

    // Switch to Background Auto-Update tab, save policy and run Check Updates Now.
    await page.click("#backup-tab-autoupdate");
    await page.waitVisible("#schedule-autoupdate-form");
    assert.match(await policyRow('[data-schedule-edit-autoupdate="alpha"]'), /继承全局策略/, "recording a check alone does not create an override");
    assert.match(await policyRow('[data-schedule-edit-autoupdate="single"]'), /已开启.*自定义策略.*02:00 – 05:00.*延迟 12 小时/);
    await delay(150);
    await page.evaluate(`(() => {
      const form = document.querySelector('#schedule-autoupdate-form');
      form.querySelector('input[name="delay_hours"]').value = '48';
      form.querySelector('input[name="window_start"]').value = '01:00';
      form.querySelector('input[name="window_end"]').value = '04:00';
    })()`);
    await page.click("#schedule-autoupdate-save");
    await eventually(() => v050.calls.some((c) => c.action === "schedule-autoupdate" && c.body.delay_hours === 48), "PUT /api/schedules/auto-update saved");

    await page.click("#automation-check-updates");
    await page.waitVisible("#automation-check-report");
    assert.match(await text("#automation-check-report"), /巡检完成/);
  });

  await test("unknown progress, pending cancellation and partial results are consistent across task surfaces", async () => {
    v050.reset();
    state.reset();
    v050.holdTasks = true;
    const task = v050.createTask({ kind: "backup.run", summary: "Backup alpha" });
    delete v050.activeTasks[0].progress;
    v050.activities.unshift({
      id: "partial-batch", kind: "apps.batch", status: "failed", source: "manual",
      items: [{ app_id: "alpha", status: "succeeded" }, { app_id: "single", status: "failed", error: "节点离线" }, { app_id: "steady", status: "skipped" }],
    });
    const pending = hold("/api/tasks/" + task.id + "/cancel");
    try {
      await navigate("?agent_id=node-a");
      await page.waitVisible("#task-dock [data-cancel-task]");
      assert.equal(await page.visible("#task-dock .task-dock-progress"), false);
      await page.click("#task-dock [data-cancel-task]");
      await eventually(() => pending.seen, "cancel in flight");
      await page.click("#task-dock-all");
      await page.waitVisible("#activity-active-list [data-cancel-task][disabled]");
      assert.doesNotMatch(await text("#activity-active-list"), /%|已取消/);
      assert.match(await text("#activity-active-list"), /正在取消/);
      await page.evaluate("document.querySelector('#activity-active-list [data-cancel-task]').click()");
      pending.release();
      await eventually(() => page.evaluate("document.querySelector('#activity-active-list').textContent.includes('没有正在执行')"), "cancel confirmed by server");
      assert.equal(v050.calls.filter((c) => c.action === "task-cancel").length, 1);
      assert.match(await text('[data-activity-row="partial-batch"]'), /部分失败/);
      for (const width of [390, 768, 1440]) {
        await page.send("Emulation.setDeviceMetricsOverride", { width, height: 900, deviceScaleFactor: 1, mobile: false });
        assert.ok(await page.evaluate(`document.querySelector('[data-activity-detail="partial-batch"]').getBoundingClientRect().right <= innerWidth`), "visible result action at " + width);
      }
      await page.click('[data-activity-detail="partial-batch"]');
      assert.match(await text('[data-detail-for="partial-batch"]'), /成功 1.*失败 1.*已跳过 1.*节点离线/);
      const slow = hold("/api/activities?source=schedule&limit=100");
      try {
        await choose("#activity-filter-source", "schedule");
        await eventually(() => slow.seen, "schedule filter request held");
        await choose("#activity-filter-source", "manual");
        slow.release();
        await eventually(() => page.evaluate(`document.querySelectorAll('#activity-history-body tr[data-activity-row]').length > 0 && Array.from(document.querySelectorAll('#activity-history-body tr[data-activity-row]')).every(row => row.textContent.includes("手动"))`), "latest filter wins during a slow refresh");
      } finally {
        slow.release();
      }
    } finally {
      pending.release();
      v050.holdTasks = false;
    }
  });

  await test("live deploy updates during a slow activity read preserve other completions and error feedback", async () => {
    await navigate("?agent_id=node-a");
    await page.waitVisible('[data-id="alpha"]');
    const result = await page.evaluate(`(async () => {
      const sectionRoot = document.querySelector("#section-activity").cloneNode(true);
      let resolveRead;
      let completed = 0;
      const view = window.DockerAppActivityView.createActivityView({
        sectionRoot,
        panelJSON: () => new Promise(resolve => { resolveRead = resolve; }),
      });
      const deploy = { id: "A", kind: "app.deploy", status: "running", stage: "pulling", progress: 45 };
      const backup = { id: "B", kind: "backup.run", status: "running", progress: 25 };
      view.trackTask(deploy);
      view.trackTask(backup, { onComplete: () => ++completed });
      view.activate();
      view.updateTask("A", { stage: "starting", log_tail: "Container web Starting" });
      resolveRead({ active_tasks: [deploy], activities: [{ ...backup, status: "succeeded" }] });
      await Promise.resolve();
      const active = sectionRoot.querySelector("#activity-active-list");
      const progress = active.textContent;
      const history = sectionRoot.querySelector("#activity-history-body").textContent;
      const failed = view.refresh();
      view.updateTask("A", { log_tail: "Container web Started" });
      resolveRead(Promise.reject(new Error("offline")));
      await failed;
      const errorVisible = !active.previousElementSibling.hidden;
      view.updateTask("A", { status: "succeeded" });
      view.deactivate();
      return { completed, progress, history, errorVisible };
    })()`);
    assert.equal(result.completed, 1);
    assert.match(result.progress, /正在创建并启动容器/);
    assert.match(result.progress, /Container web Starting/);
    assert.doesNotMatch(result.progress, /拉取新镜像|\d+%/);
    assert.match(result.history, /成功/);
    assert.equal(result.errorVisible, true);
  });

  await test("async backup/restore/batch use non-blocking #task-dock and Activity & Tasks supports filtering and cancel", async () => {
    v050.reset();
    state.reset();
    state.asyncBackups = true;
    v050.asyncBatch = true;
    v050.holdTasks = true;
    try {
      await navigate("?agent_id=node-a");
      await page.waitVisible('[data-id="alpha"]');
      await page.click('[data-id="alpha"] [data-action="detail"]');
      await page.waitVisible("#app-detail");
      await page.click('#detail-nav [data-section="backup"]');
      await page.waitVisible("#backup-run-form");
      await page.click("#backup-run");
      // #task-dock displays active backup task while UI remains completely interactive!
      await page.waitVisible("#task-dock .task-dock-item");
      assert.equal(await page.evaluate(`document.querySelector('.agent-search-select__trigger').disabled`), false, "node selector stays interactive during async backup");
      assert.equal(await page.evaluate(`document.querySelector('#nav-tab-activity').disabled`), false, "navigation stays interactive during async backup");

      // Navigate to Activity & Tasks section while task is running.
      await page.click("#task-dock-all");
      await page.waitVisible("#section-activity");
      await page.waitVisible("#activity-active-list .activity-active-card");
      await page.waitVisible("#activity-history-body tr");
      assert.equal(await page.visible("#task-dock"), false, "#task-dock auto-hides while Activity section is active");

      // Keyword search filters activity history rows.
      await fill("#activity-search", "定时备份");
      await eventually(() => page.evaluate(`document.querySelectorAll('#activity-history-body tr').length === 1`), "activity search narrows history rows");
      await fill("#activity-search", "");

      // Filter activity history by source=schedule.
      await choose("#activity-filter-source", "schedule");
      await eventually(() => page.evaluate(`Array.from(document.querySelectorAll('#activity-history-body tr')).every((r) => r.textContent.includes('定时调度'))`), "filtered by schedule source");
      await choose("#activity-filter-source", "");

      // Cancel the running task from Activity active tasks list.
      await page.click('#activity-active-list .activity-active-card button');
      await eventually(() => v050.calls.some((c) => c.action === "task-cancel"), "POST /api/tasks/{id}/cancel called");
      await eventually(() => page.evaluate(`document.querySelector('#activity-active-list')?.textContent?.includes('没有正在执行')`), "canceled task cleared from active list");

      // Trigger async batch operation from Apps section and let it complete.
      await page.click("#nav-tab-apps");
      await page.waitVisible("#app-workspace");
      if (await page.visible("#detail-back")) await page.click("#detail-back");
      await page.waitVisible("#batch-mode-toggle");
      await page.click("#batch-mode-toggle");
      await page.click("#batch-select-all");
      await page.click("#batch-restart");
      await close(true);
      await page.waitVisible('#task-dock .task-dock-item[data-status="running"]');
      assert.ok(v050.calls.some((c) => c.action === "apps-batch" && c.body.action === "restart"));
      v050.holdTasks = false;
      await eventually(() => page.evaluate(`Boolean(document.querySelector('#task-dock .task-dock-item[data-status="succeeded"]'))`), "async batch task completed in dock", 12000);
    } finally {
      state.asyncBackups = false;
      v050.asyncBatch = false;
      v050.holdTasks = false;
    }
  });

  await test("single-service actions and scrubbed Inspect drawer display env keys only with legacy fallback", async () => {
    v050.reset();
    await reset("alpha");
    await page.waitVisible('#detail-overview [data-service-action="restart"][data-service-name="web"]');
    await page.click('#detail-overview [data-service-action="restart"][data-service-name="web"]');
    await eventually(() => v050.calls.some((c) => c.action === "service-action" && c.id === "alpha" && c.body.service === "web" && c.body.action === "restart"), "single-service restart sent");

    // Legacy Agent fallback displays graceful notice.
    v050.serviceActionSupported = false;
    await eventually(() => page.evaluate(`!document.querySelector('#app-detail').hasAttribute("aria-busy")`), "restart settled");
    await moreServiceOptions();
    await page.key("Escape");
    assert.equal(await page.evaluate(`document.activeElement.dataset.serviceMore`), "web", "escape restores disclosure focus");
    await moreServiceOptions();
    await page.click('#detail-overview [data-service-action="stop"][data-service-name="web"]');
    await eventually(() => text("#app-status").then((t) => /升级 Agent/.test(t)), "legacy service-action warning shown");
    v050.serviceActionSupported = true;

    // Scrubbed Inspect drawer displays ports, health_log, and env_keys only (zero secret values).
    await page.click('#detail-overview [data-service-inspect="web"]');
    await page.waitVisible("#inspect-dialog[open]");
    await page.waitVisible("#inspect-body .inspect-container-card");
    const inspectText = await text("#inspect-body");
    assert.match(inspectText, /环境变量键名仅展示/);
    assert.match(inspectText, /tcp\s*80\s*→\s*0\.0\.0\.0:8080/);
    assert.match(inspectText, /HTTP\/1\.1 200 OK/);
    assert.match(inspectText, /DB_PASSWORD/);
    assert.match(inspectText, /仅键名，已脱敏/);
    await fill("#inspect-body .inspect-env-search", "DB_PASS");
    await eventually(() => page.evaluate(`document.querySelectorAll('#inspect-body .inspect-env-key').length === 1`), "inspect env search filters keys");
    await page.click("#inspect-done");
    await eventually(async () => !(await page.visible("#inspect-dialog[open]")), "inspect dialog closed");
  });

  await test("R5 multi-channel notifications tab enforces zero secret echo, SSRF guard, test delivery, and responsive layout", async () => {
    v050.reset();
    state.reset();
    await navigate("?agent_id=node-a");
    await page.waitVisible("#nav-tab-automation");
    await page.click("#nav-tab-automation");
    await page.waitVisible("#backup-tab-notifications");
    await page.click("#backup-tab-notifications");
    await page.waitVisible("#notify-channel-list .notify-channel-card");

    // Seeded channel displays masked summary & credentials badge, never raw secret.
    const initialListText = await text("#backup-center-notifications");
    assert.match(initialListText, /Ops Webhook/);
    assert.match(initialListText, /已配置凭据/);
    assert.ok(!initialListText.includes("/secret/9f2a"), "raw webhook secret never echoed in card");

    // Open Create channel drawer, inspect 8 channel types and Private LAN risk switch.
    await page.click("#notify-add-channel");
    await page.waitVisible("#notify-channel-dialog[open]");
    const typeCount = await page.evaluate(`document.querySelectorAll('#notify-type option').length`);
    assert.equal(typeCount, 8, "all 8 notification channel types available");

    await choose("#notify-type", "telegram");
    assert.equal(await page.visible("#notify-field-bot-token"), true, "telegram shows bot token field");
    assert.equal(await page.visible("#notify-field-chat-id"), true, "telegram shows chat id field");
    await choose("#notify-type", "ntfy");
    assert.equal(await page.visible("#notify-field-topic"), true, "ntfy shows topic field");
    await choose("#notify-type", "webhook");

    // Toggle private LAN switch reveals security notice.
    assert.equal(await page.visible("#notify-private-warning"), false);
    await page.click(".notify-private-switch");
    assert.equal(await page.visible("#notify-private-warning"), true, "private LAN toggle shows explicit risk warning");
    await page.click(".notify-private-switch");

    // SSRF cloud metadata blocked on pre-save test.
    await fill("#notify-name", "Alert Bot");
    await fill("#notify-webhook-url", "https://169.254.169.254/latest/meta-data/");
    await page.click("#notify-dialog-test");
    await eventually(() => page.evaluate(`!document.querySelector('#notify-test-feedback').hidden && document.querySelector('#notify-test-feedback').dataset.tone === 'error'`), "metadata URL rejected by SSRF check");
    assert.match(await text("#notify-test-feedback"), /安全策略拒绝|169\.254/);
    assert.match(await text("#notify-test-feedback"), /尚未保存/);
    assert.equal(await page.evaluate("document.querySelector('#notify-name').value"), "Alert Bot");

    // Valid HTTPS URL passes pre-save test and saves channel with zero secret echo on re-edit.
    await fill("#notify-webhook-url", "https://hooks.alerts.example/v1/super-secret-token-7788");
    assert.equal(await page.visible("#notify-test-feedback"), false, "editing the draft clears obsolete test feedback");
    await page.click("#notify-dialog-test");
    await eventually(() => page.evaluate(`!document.querySelector('#notify-test-feedback').hidden && document.querySelector('#notify-test-feedback').dataset.tone === 'ok'`), "valid webhook pre-save test succeeds");
    assert.match(await text("#notify-test-feedback"), /尚未保存/);
    assert.doesNotMatch(await text("#notify-test-feedback"), /super-secret-token/);

    await page.click("#notify-dialog-save");
    await eventually(async () => !(await page.visible("#notify-channel-dialog[open]")), "channel dialog closed after save");
    const afterSaveText = await text("#backup-center-notifications");
    assert.match(afterSaveText, /Alert Bot/);
    assert.ok(!afterSaveText.includes("super-secret-token-7788"), "plaintext secret never echoed in list");

    // Re-open Edit keeps secret inputs empty.
    await page.click('.notify-channel-card [data-notify-action="edit"]');
    await page.waitVisible("#notify-channel-dialog[open]");
    assert.equal(await page.evaluate(`document.querySelector('#notify-webhook-url').value`), "", "webhook_url input stays blank on edit (zero plaintext echo)");
    assert.equal(await page.visible("#notify-secret-hint"), true, "secret retention hint visible on edit");
    await page.click("#notify-dialog-cancel");
    await eventually(async () => !(await page.visible("#notify-channel-dialog[open]")), "edit dialog closed");

    // Saved channel test, disable toggle, and delete.
    await page.click('.notify-channel-card [data-notify-action="test"]');
    await eventually(() => page.evaluate(`Boolean(document.querySelector('.notify-inline-status[data-tone="ok"]'))`), "saved channel test succeeded");
    await page.click('.notify-channel-card [data-notify-action="toggle"]');
    await eventually(() => page.evaluate(`document.querySelector('.notify-channel-card')?.dataset.enabled === 'false'`), "channel disabled");
    await page.click('.notify-channel-card [data-notify-action="delete"]');
    await close(true);
    await eventually(() => page.evaluate(`document.querySelectorAll('#notify-channel-list .notify-channel-card').length === 1`), "channel deleted");

    // Responsive check at 390px, 768px, 1440px
    for (const width of [390, 768, 1440]) {
      await page.send("Emulation.setDeviceMetricsOverride", { width, height: 900, deviceScaleFactor: 1, mobile: false });
      const overflow = await page.evaluate(`document.documentElement.scrollWidth > document.documentElement.clientWidth`);
      assert.equal(overflow, false, `notifications view has no horizontal overflow at ${width}px`);
    }
    await page.send("Emulation.setDeviceMetricsOverride", { width: 1440, height: 900, deviceScaleFactor: 1, mobile: false });

    // Deep-link / reload to ?section=automation&tab=notifications must stay on notifications tab
    await navigate("?agent_id=node-a&section=automation&tab=notifications");
    await page.waitVisible("#notify-channel-list .notify-channel-card");
    assert.equal(
      await page.evaluate(`document.querySelector('#backup-tab-notifications')?.getAttribute('aria-selected')`),
      "true",
      "reloading ?section=automation&tab=notifications preserves notifications tab",
    );
  });

  await test("R6 cross-node migration 3-step wizard tracks async stages in #task-dock and local config bundle export/import guards secrets & Zip Slip", async () => {
    v050.reset();
    v050.holdTasks = true;
    try {
      await reset("alpha");

      // 1) Cross-node migration 3-step wizard from Overview
      await page.waitVisible('#detail-overview [data-action="migrate"]');
      await page.click('#detail-overview [data-action="migrate"]');
      await page.waitVisible("#migrate-dialog[open]");
      await choose("#migrate-target-agent", "node-b");
      await fill("#migrate-target-app-id", "alpha-b");
      assert.match(await text("#migrate-target-id-hint"), /改名迁移/);

      await page.click("#migrate-next-preview");
      await page.waitVisible("#migrate-pane-2");
      const previewText = await text("#migrate-preview-body");
      assert.match(previewText, /alpha-b/);
      assert.match(previewText, /迁移包含范围/);
      assert.equal(await page.evaluate(`document.querySelector('#migrate-start').disabled`), false, "start migration enabled when preview passes");

      await page.click("#migrate-start");
      await page.waitVisible("#migrate-pane-3");
      await page.waitVisible('#migrate-progress-body .migrate-stage-item[data-stage="preflight"]');
      await page.waitVisible("#task-dock .task-dock-item");
      assert.ok(v050.calls.some((c) => c.action === "migrate-run" && c.id === "alpha" && c.body.target_app_id === "alpha-b"), "POST /api/apps/alpha/migrate called");

      // Let migration task complete and verify primary CTA (#migrate-open-target) switches node & opens target app in single-node mode.
      v050.holdTasks = false;
      await eventually(() => page.evaluate(`document.querySelector('#migrate-progress-body')?.textContent?.includes('跨节点迁移已完成')`), "migration wizard reaches completed state", 10000);
      await page.waitVisible("#migrate-open-target");
      await page.click("#migrate-open-target");
      await eventually(async () => !(await page.visible("#migrate-dialog[open]")), "migration dialog closed after clicking open target");
      await eventually(
        () => page.evaluate(`new URL(window.location.href).searchParams.get('agent_id') === 'node-b' && document.querySelector('#detail-title')?.textContent?.includes('alpha-b')`),
        "clicking #migrate-open-target in single-node mode switches to node-b and opens migrated target app detail",
        10000,
      );
      assert.ok(!(await text("#app-status")).includes("不匹配"), "no node-mismatch error after opening migrated target app");

      // Switch back to alpha on node-a for bundle export/import checks
      await reset("alpha");

      // 2) Local Config Bundle Export: redacted default + plaintext double-confirmation gate
      await page.click('#detail-overview [data-action="export-bundle"]');
      await page.waitVisible("#bundle-export-dialog[open]");
      assert.equal(await page.evaluate(`document.querySelector('#bundle-mode-redacted').checked`), true, "redacted skeleton is default export mode");
      assert.equal(await page.evaluate(`document.querySelector('#bundle-export-submit').disabled`), false);

      // Switching to plaintext requires explicit double confirmation
      await page.click("#bundle-mode-plaintext");
      assert.equal(await page.visible("#bundle-plaintext-warning"), true, "plaintext warning visible");
      assert.equal(await page.evaluate(`document.querySelector('#bundle-export-submit').disabled`), true, "submit disabled until double-confirm checked");
      await page.click("#bundle-plaintext-confirm");
      assert.equal(await page.evaluate(`document.querySelector('#bundle-export-submit').disabled`), false, "submit enabled after double-confirm");
      await page.click("#bundle-export-submit");
      await eventually(async () => !(await page.visible("#bundle-export-dialog[open]")), "bundle export dialog closed");
      assert.ok(v050.calls.some((c) => c.action === "bundle-export" && c.id === "alpha" && c.body.include_env_values === true), "bundle export sent include_env_values=true after double-confirm");

      // 3) Local Config Bundle Import in Deploy Drawer: rejects Zip Slip & populates valid bundle without auto-deploying
      await page.click("#detail-back");
      await page.waitVisible("#deploy-toggle");
      await page.click("#deploy-toggle");
      await page.waitVisible("#create-form");
      await page.click("#bundle-import-summary");

      const maliciousZipB64 = buildStoredZip([
        { name: "../evil.yaml", content: "services:\n  x:\n    image: alpine\n" },
      ]).toString("base64");
      await page.evaluate(`(() => {
        const bin = atob(${JSON.stringify(maliciousZipB64)});
        const arr = new Uint8Array(bin.length);
        for (let i = 0; i < bin.length; i += 1) arr[i] = bin.charCodeAt(i);
        const dt = new DataTransfer();
        dt.items.add(new File([arr], "evil.zip", { type: "application/zip" }));
        const input = document.querySelector("#bundle-import-file");
        input.files = dt.files;
        input.dispatchEvent(new Event("change", { bubbles: true }));
      })()`);
      await page.waitVisible("#bundle-import-error");
      assert.match(await text("#bundle-import-error"), /路径穿越|不安全/, "Zip Slip archive rejected cleanly");

      const validZipB64 = buildStoredZip([
        { name: "bundle.json", content: JSON.stringify({ version: 1, format: "nre-docker-app-bundle", app_id: "bundle-demo", include_env_values: false, env_keys: ["API_KEY"] }) },
        { name: "meta.json", content: JSON.stringify({ app_id: "bundle-demo", display_name: "Bundle Demo App", group: "media", tags: ["web", "bundle"], note: "restored from zip", icon: "box", pinned: true }) },
        { name: "compose.yaml", content: "services:\n  app:\n    image: nginx:1.27-alpine\n    restart: unless-stopped\n    ports:\n      - \"8088:80\"\n" },
        { name: ".env", content: "# skeleton\nAPI_KEY=\n" },
      ]).toString("base64");
      await page.evaluate(`(() => {
        const bin = atob(${JSON.stringify(validZipB64)});
        const arr = new Uint8Array(bin.length);
        for (let i = 0; i < bin.length; i += 1) arr[i] = bin.charCodeAt(i);
        const dt = new DataTransfer();
        dt.items.add(new File([arr], "bundle-demo.zip", { type: "application/zip" }));
        const input = document.querySelector("#bundle-import-file");
        input.files = dt.files;
        input.dispatchEvent(new Event("change", { bubbles: true }));
      })()`);
      await page.waitVisible("#bundle-import-info");
      assert.equal(await page.evaluate(`document.querySelector('#create-form input[name="id"]').value`), "bundle-demo", "bundle import populates app id");
      assert.match(await page.evaluate(`document.querySelector('#create-form textarea[name="compose"]').value`), /8088:80/, "bundle import populates compose draft");
      const importInfoText = await text("#bundle-import-info");
      assert.match(importInfoText, /脱敏骨架模式|草稿已填充/, "bundle import shows redacted env warning & does not auto-deploy");
      assert.match(importInfoText, /Bundle Demo App/, "bundle import surfaces meta.json summary");
      assert.match(importInfoText, /media/, "bundle import surfaces meta.json group");

      // Deploy the imported bundle draft and verify PUT /api/apps/bundle-demo/meta restores meta.json
      await page.click("#create-submit");
      await eventually(
        () => v050.calls.some((c) => c.action === "meta" && c.id === "bundle-demo" && c.body?.display_name === "Bundle Demo App" && c.body?.group === "media" && c.body?.pinned === true),
        "deploying imported bundle restores meta.json via PUT /api/apps/{id}/meta",
        10000,
      );
      const restoredMetaCall = v050.calls.find((c) => c.action === "meta" && c.id === "bundle-demo");
      assert.deepEqual(restoredMetaCall.body.tags, ["web", "bundle"], "restored meta tags match meta.json");
      assert.equal(restoredMetaCall.body.note, "restored from zip", "restored meta note matches meta.json");
      assert.equal(restoredMetaCall.body.icon, "box", "restored meta icon matches meta.json");

      // 4) Quick en-US i18n check for R5/R6 dynamic & formerly shadowed phrases (mirrors ui-kit.js sequential pattern pass)
      const i18nCheck = await page.evaluate(`(() => {
        const dict = window.DockerAppI18n || { exact: {}, patterns: [] };
        const translate = (input) => {
          if (Object.prototype.hasOwnProperty.call(dict.exact || {}, input)) return dict.exact[input];
          let next = input;
          for (const rule of (dict.patterns || [])) {
            const [re, rep] = rule;
            if (re) next = next.replace(re, rep);
          }
          return next;
        };
        const samples = [
          "应用 alpha 已迁移至目标节点。",
          "已完成",
          "未配置",
          "测试通知发送成功",
          "node-b · node-b（Docker 就绪）",
          "node-b · node-b（在线）",
          "node-b · node-b（离线）",
          "primary-s3 · bucket-a（默认 / 缺少凭证）",
          "primary-s3 · bucket-a（缺少凭证）",
          "端口 :8080 已被 其他服务 占用",
          "此配置包以脱敏骨架模式导出，部署前请补全 .env 中的密钥与必填变量",
          "配置包已解析。",
          "已解析文件：.env、bundle.json、compose.yaml、meta.json。",
          "将同步还原元信息：",
          "别名：Bundle Demo App",
          "分组：media",
          "标签：web, bundle",
          "草稿已填充，请审阅并完成预检后手动部署。",
          "改名迁移将在目标节点创建新应用 \\"alpha-b\\"；源节点应用 \\"alpha\\" 及其数据绝不会被删除",
        ];
        return samples.map((s) => ({ src: s, out: translate(s), hasCJK: /[\\u4e00-\\u9fff]/.test(translate(s)) }));
      })()`);
      for (const item of i18nCheck) {
        assert.equal(item.hasCJK, false, `en-US translation leaked CJK for "${item.src}" -> "${item.out}"`);
      }
      assert.equal(i18nCheck[0].out, "App alpha migrated to target node.", "migration toast not shadowed by generic App $1 pattern");
    } finally {
      v050.holdTasks = false;
    }
  });
}
