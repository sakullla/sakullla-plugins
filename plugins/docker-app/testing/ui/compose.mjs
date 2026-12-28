import assert from "node:assert/strict";
import { mkdir, writeFile } from "node:fs/promises";
import { join } from "node:path";
import { setTimeout as delay } from "node:timers/promises";

export async function runCompose({ page, test, navigate, hold, requests, state, v050, capture, eventually, outputDir }) {
  const yaml = 'services:\n  web:\n    image: nginx:1.27\n';
  const draftYAML = 'services:\n  draft:\n    image: nginx:1.28\n';
  const value = (selector) => page.evaluate(`document.querySelector(${JSON.stringify(selector)}).value`);
  const text = (selector) => page.evaluate(`document.querySelector(${JSON.stringify(selector)}).textContent`);
  const fill = async (selector, content) => {
    await page.evaluate(`document.querySelector(${JSON.stringify(selector)}).scrollIntoView({ block: "center" })`);
    await page.click(selector);
    await page.evaluate(`(() => {const el=document.querySelector(${JSON.stringify(selector)}); if (document.activeElement !== el) el.focus();})()`);
    await page.evaluate("document.activeElement.select()");
    await page.send("Input.insertText", { text: content });
  };
  const reset = async () => {
    Object.assign(state, { previewError:"", saveError:"", listError:false, detailError:false, risk:false, riskItems:null, yamlError:null, portConflicts:null, fileError:false, fileListError:false, asyncDeploy:null, deployStatusHandler:null, deployStatusCalls:0, pendingDeployApp:null });
    await navigate("?agent_id=node-a"); await page.waitVisible('[data-id="alpha"]');
  };
  const create = async () => { await page.click("#deploy-toggle"); await page.waitVisible("#create-form"); };
  const detail = async () => {
    await page.click('[data-id="alpha"] [data-action="detail"]'); await page.waitVisible("#app-detail");
    await page.click('#detail-nav [data-section="compose"]'); await page.waitVisible("#compose-form");
  };
  const confirm = async (ok) => {
    await page.waitVisible("#confirm-dialog");
    await page.click(ok ? "#confirm-ok" : "#confirm-cancel");
    await eventually(async () => !(await page.visible("#confirm-dialog")), "confirmation closed");
    await page.evaluate("new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)))");
  };
  const confirmRisk = async (ok) => {
    await page.waitVisible("#risk-confirm-dialog");
    await page.click(ok ? "#risk-confirm-ok" : "#risk-confirm-cancel");
    await eventually(async () => !(await page.visible("#risk-confirm-dialog")), "risk confirmation closed");
    await page.evaluate("new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)))");
  };
  const confirmDiff = async (ok) => {
    await page.waitVisible("#compose-diff-dialog");
    await page.click(ok ? "#compose-diff-confirm" : "#compose-diff-cancel");
    await eventually(async () => !(await page.visible("#compose-diff-dialog")), "diff confirmation closed");
    await page.evaluate("new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)))");
  };
  const closeDeployProgress = async () => {
    if (await page.visible("#deploy-progress-close")) {
      await page.click("#deploy-progress-close");
      await eventually(async () => !(await page.visible("#deploy-progress")), "deploy progress closed");
    }
  };
  const formState = async (form, expected) => eventually(
    () => page.evaluate(`document.querySelector(${JSON.stringify(form + " [data-form-feedback]")}).dataset.state === ${JSON.stringify(expected)}`),
    `${form} reports ${expected}`);
  const fieldState = (form, name) => page.evaluate(`(() => {
    const field = document.querySelector(${JSON.stringify(form)} + ' [name="' + ${JSON.stringify(name)} + '"]');
    const id = field.getAttribute("aria-describedby") || "";
    const error = id ? document.getElementById(id) : null;
    const box = field.closest(".ui-field, .code-field");
    return { invalid: field.getAttribute("aria-invalid"), described: Boolean(error && id),
      message: error ? error.textContent : "", adjacent: Boolean(error && box && error.previousElementSibling === box) };
  })()`);

  await test("scrolling Compose keeps the application title and tabs clear of editor text", async () => {
    try {
      for (const width of [1440, 1025, 1024, 390]) {
        await page.send("Emulation.setDeviceMetricsOverride", {width, height:720, deviceScaleFactor:1, mobile:false});
        await navigate("?agent_id=node-a&app=alpha&section=compose");
        await page.waitVisible('#compose-form textarea[name="compose"]');
        const layout = await page.evaluate(`(async () => {
          const head = document.querySelector('#app-detail .detail-head');
          const bar = document.querySelector('.app-commandbar');
          const editor = document.querySelector('#compose-form textarea[name="compose"]');
          window.scrollBy({top:editor.getBoundingClientRect().top - 64, behavior:'instant'});
          await new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)));
          const box = head.getBoundingClientRect();
          const code = editor.getBoundingClientRect();
          const tab = document.querySelector('#tab-compose');
          const rect = tab.getBoundingClientRect();
          return {scroll:scrollY, top:box.top, barBottom:bar.getBoundingClientRect().bottom,
            overlaps:box.bottom > code.top && code.bottom > box.top,
            background:getComputedStyle(head).backgroundColor, canvas:getComputedStyle(bar).backgroundColor,
            clickable:tab.contains(document.elementFromPoint(rect.left + rect.width / 2, rect.top + rect.height / 2))};
        })()`);
        assert.ok(layout.scroll > 0, "the editor must be scrolled");
        if (width > 1024) {
          const shot = await page.send("Page.captureScreenshot", {format:"png", captureBeyondViewport:false});
          await mkdir(outputDir, {recursive:true});
          await writeFile(join(outputDir, `compose-scroll-${width}.png`), Buffer.from(shot.data, "base64"));
          assert.ok(layout.overlaps && layout.top >= layout.barBottom - 1 && layout.clickable, `sticky tabs remain usable: ${JSON.stringify(layout)}`);
          assert.equal(layout.background, layout.canvas, "pinned header must cover the scrolling editor with the page canvas");
        } else {
          assert.equal(layout.overlaps, false, "the narrow header scrolls away with the page");
        }
      }
    } finally {
      await page.send("Emulation.setDeviceMetricsOverride", {width:1440, height:1000, deviceScaleFactor:1, mobile:false});
    }
  });

  await test("saved secrets open masked and advice stays compact while high risk is visible", async () => {
    const saved = "# retained comment\nPUBLIC_NAME=example\nAPP_TOKEN=fixture-only\n";
    state.savedEnv = saved;
    state.engineCheck = { supported:true, valid:true };
    state.findings = [{code:"missing_restart", severity:"warning", service:"web", message:"服务 web 未设置重启策略", fixable:true, fix_action:"add_restart_policy"}];
    try {
      await reset(); await detail();
      const input = '#compose-form [data-env-key="APP_TOKEN"] .env-kv-value-wrap input';
      assert.equal(await page.visible(input), true, "protected table is visible on first load");
      assert.equal(await page.evaluate(`document.querySelector('${input}').type`), "password");
      assert.equal(await page.visible('#compose-form textarea[name="env"]'), false);
      await page.click('[data-env-mode-group="compose"] [data-env-mode="raw"]');
      assert.equal(await value('#compose-form textarea[name="env"]'), saved);
      await page.click("#detail-back"); await page.waitVisible("#app-list");
      assert.equal(await page.visible("#confirm-dialog"), false, "viewing a value must not dirty the draft");
      await detail();
      assert.equal(await page.visible(input), true, "reopening remasks the value");
      await fill('#compose-form textarea[name="compose"]', draftYAML);
      await page.waitVisible('#compose-preflight [data-kind="engine-check-ok"]');
      const collapsed = await page.evaluate(`(() => {
        const panel = document.querySelector("#compose-preflight .lint-panel");
        return !panel.open && panel.offsetHeight === panel.querySelector("summary").offsetHeight;
      })()`);
      assert.ok(collapsed, "advisory findings take up just the summary row");
      await capture("compose-advice", 1440);
      await page.click("#compose-preflight summary");
      await page.waitVisible('#compose-preflight details[open] [data-lint-fix]');
      assert.equal((await text("#compose-preflight .lint-item")).match(/web/g)?.length, 1);
      await page.click("#compose-preflight summary");
      state.findings.push({code:"privileged", severity:"high", service:"web", message:"服务 web 开启特权模式"});
      await fill('#compose-form textarea[name="compose"]', yaml);
      await page.waitVisible('#compose-preflight details[open] .lint-item[data-severity="high"]');
      assert.equal(await page.evaluate('document.querySelector("#compose-preflight .lint-item").dataset.severity'), "high");
      await capture("compose-risk", 390);
      assert.equal(await page.evaluate('getComputedStyle(document.querySelector("#detail-app-switcher")).appearance'), "none");
      assert.equal(await value('#compose-form textarea[name="env"]'), saved);
    } finally {
      delete state.savedEnv;
      delete state.findings;
      delete state.engineCheck;
    }
  });

  await test("complete deployment editor, template protection and node context", async () => {
    await reset(); await create();
    assert.match(await text("#create-context"), /节点 A/);
    assert.equal(await page.evaluate(`document.querySelector('#create-form input[name="auto_update"]').checked`), false);
    await page.click("#create-templates-toggle");
    await page.click('[data-template="site"]');
    assert.match(await value('#create-form textarea[name="compose"]'), /nginx/);
    await fill('#create-form input[name="id"]', "draft-template");
    await fill('#create-form textarea[name="compose"]', draftYAML);
    assert.equal(await page.visible("#create-templates-body"), false);
    assert.match(await text("#create-source-note"), /静态站点/);
    await page.click("#create-templates-toggle");
    await page.click('[data-template="media"]'); await confirm(false);
    assert.equal(await value('#create-form textarea[name="compose"]'), draftYAML);
    await page.click('[data-template="media"]'); await confirm(true);
    assert.match(await value('#create-form textarea[name="compose"]'), /jellyfin/);
    assert.equal(await value('#create-form input[name="id"]'), "draft-template");
    await capture("deployment", 1440); await capture("deployment", 375);
    await page.click("#create-back"); await confirm(false);
    assert.ok(await page.visible("#create-form"));
  });

  await test("deployment dirty navigation, refresh and browser unload protection", async () => {
    await reset(); await create();
    await fill('#create-form input[name="id"]', "navigation-draft");
    await fill('#create-form textarea[name="compose"]', draftYAML);
    for (const trigger of [() => page.click("#create-cancel"), () => page.key("Escape")]) {
      await trigger(); await confirm(false);
      assert.ok(await page.visible("#create-form"));
      assert.equal(await value('#create-form textarea[name="compose"]'), draftYAML);
      assert.equal(await value("#agent-select"), "node-a");
    }
    const previous = page.javascriptDialogs.length;
    await navigate("?agent_id=node-a");
    assert.ok(page.javascriptDialogs.slice(previous).includes("beforeunload"), "dirty document requests native unload confirmation");
    await page.waitVisible('[data-id="alpha"]');
    await create(); await fill('#create-form textarea[name="compose"]', yaml);
    await page.click("#create-cancel"); await confirm(true);
    assert.equal(await page.visible("#create-form"), false);
    await page.selectAgent("node-b"); await page.waitVisible('[data-id="bravo"]');
    assert.equal(await value("#agent-select"), "node-b");
    assert.equal(await page.visible("#create-form"), false);
  });

  await test("template search respects category and Enter focuses a result without deploying", async () => {
    await reset(); await create();
    const previews = state.previewCount;
    await page.click("#create-templates-toggle");
    await fill("#create-template-search", "immich");
    await page.click('[data-template-category="data"]');
    assert.equal(await page.visible('[data-template="immich"]'), false);
    assert.equal(await text('[data-template-category="data"] .ui-segmented__count'), "0");
    await page.click('[data-template-category="media"]');
    await page.click("#create-template-search");
    await page.key("Enter");
    assert.equal(await page.evaluate("document.activeElement.dataset.template"), "immich");
    assert.equal(await value('#create-form textarea[name="compose"]'), "");
    assert.equal(state.previewCount, previews);
    await page.click("#create-cancel");
  });

  await test("required and invalid Compose feedback preserves inputs", async () => {
    await reset(); await create();
    const previews = state.previewCount;
    await page.click("#create-submit"); await formState("#create-form", "failed");
    assert.equal(state.previewCount, previews, "missing required input must not issue preview");
    const idError = await fieldState("#create-form", "id");
    assert.equal(idError.invalid, "true", "missing application id is marked invalid");
    assert.equal(idError.described, true, "application id points at its inline error");
    assert.equal(idError.adjacent, true, "application id error renders beside the field");
    assert.match(idError.message, /应用 ID/);
    const composeError = await fieldState("#create-form", "compose");
    assert.equal(composeError.invalid, "true", "missing Compose YAML is marked invalid");
    assert.equal(composeError.described, true, "Compose YAML points at its inline error");
    assert.equal(composeError.adjacent, true, "Compose YAML error renders beside the field");
    assert.match(composeError.message, /Compose YAML/);
    for (const id of ["Bad_Name", "-bad", "bad-", "a".repeat(65)]) {
      await fill("#create-app-id", id);
      await page.click("#create-submit");
      assert.equal((await fieldState("#create-form", "id")).invalid, "true");
      assert.equal(state.previewCount, previews);
    }
    await fill("#create-app-id", "a".repeat(64));
    assert.equal(await page.evaluate("document.querySelector('#create-app-id').checkValidity()"), true);
    assert.equal(await page.evaluate("document.querySelector('#create-app-id').getAttribute('aria-describedby')"), "create-id-hint");
    await fill('#create-form input[name="id"]', "invalid-compose");
    await fill('#create-form textarea[name="compose"]', "invalid yaml");
    await page.click("#create-submit"); await formState("#create-form", "failed");
    assert.equal((await fieldState("#create-form", "id")).invalid, null, "valid retry clears the inline id error");
    await eventually(() => state.previewCount === previews + 1, "invalid Compose preview completed");
    assert.equal(await value('#create-form textarea[name="compose"]'), "invalid yaml");
    await fill('#create-form textarea[name="compose"]', 'services:\n  web:\n    image: nginx\n    environment:\n      VALUE: ${REQUIRED_VALUE:?required}\n');
    await page.click("#create-submit"); await eventually(() => text("#create-feedback").then((message) => message.includes("环境变量")), "required environment feedback");
    await closeDeployProgress();
    assert.match(await value('#create-form textarea[name="compose"]'), /REQUIRED_VALUE/);
  });

  await test("template deployment succeeds with automatic updates off", async () => {
    await reset(); await create();
    await page.click("#create-templates-toggle");
    await page.click('[data-template="site"]');
    await fill('#create-form input[name="id"]', "template-site");
    const saves = state.saveCount;
    await page.click("#create-submit"); await page.waitVisible('[data-id="template-site"]');
    await closeDeployProgress();
    assert.equal(state.saveCount, saves + 1);
    assert.equal(state.lastSave.auto_update, false);
    assert.match(state.lastSave.compose, /nginx:1.27/);
    assert.equal(await page.visible("#create-form"), false);
  });

  await test("failed deployment retains env without browser persistence", async () => {
    await reset(); await create();
    const env = "FIXTURE_VALUE=memory-only-marker";
    await fill('#create-form input[name="id"]', "failed-save");
    await fill('#create-form textarea[name="compose"]', yaml);
    await fill('#create-form textarea[name="env"]', env);
    state.saveError = "节点部署失败，请稍后重试。";
    await page.click("#create-submit"); await formState("#create-form", "failed");
    await closeDeployProgress();
    assert.equal(await value('#create-form textarea[name="env"]'), env);
    assert.equal(await value('#create-form textarea[name="compose"]'), yaml);
    assert.equal(state.lastSave.agent_id, "node-a");
    assert.equal(state.lastSave.env, env);
    assert.equal(await page.evaluate(`JSON.stringify([Object.entries(localStorage),Object.entries(sessionStorage)]).includes('memory-only-marker')`), false);
    assert.equal((await text("#app-status")).includes("memory-only-marker"), false);
  });

  await test("busy confirmation sends once and success survives refresh failure", async () => {
    await reset(); await create();
    await fill('#create-form input[name="id"]', "saved-once");
    await fill('#create-form textarea[name="compose"]', yaml);
    await fill('#create-form textarea[name="env"]', "FIXTURE_VALUE=memory-only-marker");
    state.risk = true;
    const saves = state.saveCount;
    const pending = hold("/api/apps/preview");
    await page.click("#create-submit"); await eventually(() => pending.seen, "preview held");
    assert.equal(await page.evaluate(`document.querySelector('#create-submit').disabled`), true);
    assert.equal(await page.evaluate(`document.querySelector('.agent-search-select__trigger').disabled`), false, "scoped form busy does not lock top bar");
    // Enter in the disabled form cannot submit a second request.
    await page.key("Enter");
    pending.release(); await page.waitVisible("#risk-confirm-dialog");
    await confirmRisk(false);
    assert.equal(state.saveCount, saves);
    assert.equal(await value('#create-form textarea[name="env"]'), "FIXTURE_VALUE=memory-only-marker");
    await page.click("#create-submit"); await page.waitVisible("#risk-confirm-dialog");
    state.listError = true;
    await confirmRisk(true);
    await eventually(() => page.evaluate(`document.querySelector('#app-status').dataset.state === 'partial'`), "success with refresh failure");
    await closeDeployProgress();
    assert.equal(state.saveCount, saves + 1);
    assert.match(await text("#app-status"), /已部署.*刷新失败/);
    assert.equal(await value('#create-form textarea[name="env"]'), "");
    assert.equal(await page.visible("#create-form"), false);
    state.listError = false;
    await page.click("#workspace-refresh"); await page.waitVisible('[data-id="saved-once"]');
    assert.equal(state.saveCount, saves + 1, "refresh never repeats submission");
  });

  await test("Compose draft survives section changes and cancelled leaving or refresh", async () => {
    await reset(); await detail();
    await fill('#compose-form textarea[name="compose"]', draftYAML);
    await page.click('#detail-nav [data-section="overview"]');
    await page.click('#detail-nav [data-section="compose"]');
    assert.equal(await value('#compose-form textarea[name="compose"]'), draftYAML);
    for (const trigger of [() => page.click("#detail-back"), () => page.click("#workspace-refresh"), () => page.selectAgent("node-b")]) {
      await trigger(); await confirm(false);
      assert.equal(await value('#compose-form textarea[name="compose"]'), draftYAML);
      assert.equal(await value("#agent-select"), "node-a");
      assert.ok(await page.visible("#compose-form"));
    }
    await capture("compose-editor", 1440); await capture("compose-editor", 375);
    await page.click("#workspace-refresh"); await confirm(true); await page.waitVisible("#compose-form");
    await eventually(() => value('#compose-form textarea[name="compose"]').then((v) => v !== draftYAML), "confirmed refresh replaces draft");
  });

  await test("code editors indent with Tab and save Compose with Ctrl+S", async () => {
    await reset(); await create();
    await fill('#create-form textarea[name="compose"]', yaml);
    await page.evaluate(`(() => {
      const node = document.querySelector('#create-form textarea[name="compose"]');
      node.focus();
      node.setSelectionRange(0, 0);
    })()`);
    await page.key("Tab");
    assert.equal(await value('#create-form textarea[name="compose"]'), `  ${yaml}`, "Tab inserts a two-space indent");
    assert.ok(await page.evaluate(`document.activeElement.matches('#create-form textarea[name="compose"]')`), "Tab keeps focus in the editor");
    await page.key("Tab", {shift:true});
    assert.equal(await value('#create-form textarea[name="compose"]'), yaml);
    assert.ok(await page.evaluate(`document.activeElement.matches('#create-form textarea[name="compose"]')`), "Shift+Tab keeps focus in the editor");
    await page.click("#create-cancel"); await confirm(true); await page.waitVisible("#app-list");
    await detail();
    await fill('#compose-form textarea[name="compose"]', draftYAML);
    await page.key("s", {ctrl:true});
    await confirmDiff(true);
    await formState("#compose-form", "succeeded");
    await closeDeployProgress();
    assert.equal(state.lastSave.compose, draftYAML);
  });

  await test("Compose failures retain env; successful save persists env and resets baseline", async () => {
    await reset(); await detail();
    await fill('#compose-form textarea[name="compose"]', draftYAML);
    await fill('#compose-form textarea[name="env"]', "FIXTURE_VALUE=compose-memory-marker");
    state.saveError = "保存失败，请检查配置。";
    await page.click("#compose-submit"); await confirmDiff(true); await formState("#compose-form", "failed");
    await closeDeployProgress();
    assert.equal(await value('#compose-form textarea[name="env"]'), "FIXTURE_VALUE=compose-memory-marker");
    state.saveError = ""; state.listError = true;
    const saves = state.saveCount;
    await page.click("#compose-submit"); await confirmDiff(true); await formState("#compose-form", "partial");
    await closeDeployProgress();
    assert.equal(state.saveCount, saves + 1);
    assert.equal(await value('#compose-form textarea[name="env"]'), "FIXTURE_VALUE=compose-memory-marker");
    assert.equal(await page.visible("#compose-dirty"), false);
    state.listError = false;
    const alphaRefreshes = requests.filter((r) => r.path === "/api/apps/alpha" && r.refresh === "1").length;
    await page.click("#workspace-refresh");
    await eventually(async () => (await page.evaluate(`document.querySelector('#app-stale')?.hidden === true`)) && requests.filter((r) => r.path === "/api/apps/alpha" && r.refresh === "1").length > alphaRefreshes, "refresh cleared stale banner");
    await page.waitVisible("#compose-form");
    await eventually(() => page.evaluate(`document.querySelector('#compose-submit')?.disabled === false`), "compose submit ready");
    await fill('#compose-form textarea[name="env"]', "");
    await page.click("#compose-submit"); await confirmDiff(true); await eventually(() => state.saveCount === saves + 2, "second save with blank env");
    assert.equal(state.lastSave.env, "", "blank env is forwarded for server-side reuse");
    await eventually(() => page.evaluate(`document.querySelector('#app-status').dataset.state === 'succeeded'`), "save success feedback");
    await closeDeployProgress();
    assert.equal(await value('#compose-form textarea[name="env"]'), "FIXTURE_VALUE=compose-memory-marker", "detail refresh restores reused env");
    await page.click("#detail-back"); await page.waitVisible("#app-list");
    assert.equal(await page.visible("#confirm-dialog"), false, "successful baseline needs no discard confirmation");
  });

  await test("edits made during list or detail refresh keep their values and dirty baseline", async () => {
    for (const [path, failure] of [["/api/apps?agent_id=node-a&refresh=1", false], ["/api/apps/alpha?refresh=1", false], ["/api/apps/alpha?refresh=1", true]]) {
      await reset(); await detail();
      const pending = hold(path);
      await page.click("#workspace-refresh"); await eventually(() => pending.seen, `held refresh ${path}`);
      const fresh = 'services:\n  freshdraft:\n    image: nginx:1.29\n';
      const env = "FIXTURE_REFRESH=retain-in-memory";
      await fill('#compose-form textarea[name="compose"]', fresh);
      await fill('#compose-form textarea[name="env"]', env);
      await page.click('#compose-form label.ui-switch');
      const enabled = await page.evaluate(`document.querySelector('#compose-form input[name="auto_update"]').checked`);
      const saves = state.saveCount;
      state.detailError = failure;
      pending.release(); await delay(150);
      assert.equal(await value('#compose-form textarea[name="compose"]'), fresh, `YAML remains after ${path}`);
      assert.equal(await value('#compose-form textarea[name="env"]'), env, `env remains after ${path}`);
      assert.equal(await page.evaluate(`document.querySelector('#compose-form input[name="auto_update"]').checked`), enabled);
      assert.ok(await page.visible("#compose-dirty"), "late response must not capture the new draft as saved");
      assert.equal(await page.visible("#confirm-dialog"), false, "preserving the newer input needs no prompt");
      assert.equal(state.saveCount, saves);
      await page.click("#detail-back"); await confirm(false);
      assert.equal(await value('#compose-form textarea[name="compose"]'), fresh);
      assert.equal(await value('#compose-form textarea[name="env"]'), env);
    }
  });

  await test("late file read cannot replace a newer file draft", async () => {
    await reset(); await detail();
    await page.click('#detail-nav [data-section="files"]'); await page.waitVisible('[data-path="config.txt"]');
    const pending = hold("/api/apps/alpha/files");
    await page.click('[data-path="config.txt"] .files-name'); await eventually(() => pending.seen, "held old file read");
    await page.click("#files-new-text"); await page.waitVisible("#files-new-dialog");
    await fill("#files-new-name", "draft.txt");
    await page.click('#files-new-form button[type="submit"]'); await page.waitVisible("#files-editor");
    await fill("#files-editor textarea", "new file draft\n");
    pending.release(); await delay(150);
    assert.equal(await value("#files-editor textarea"), "new file draft\n");
    assert.match(await text("#files-editor-name"), /draft.txt/);
    assert.ok(await page.visible("#files-dirty"));
  });

  await test("older reads cannot invalidate a pending Compose save or confirmation", async () => {
    for (const [oldPath, phase, outcome] of [
      ["/api/apps?agent_id=node-a&refresh=1", "save", "success"],
      ["/api/apps/alpha?refresh=1", "save", "success"],
      ["/api/apps?agent_id=node-a&refresh=1", "preview", "success"],
      ["/api/apps/alpha?refresh=1", "confirmation", "success"],
      ["/api/apps?agent_id=node-a&refresh=1", "confirmation", "cancel"],
      ["/api/apps/alpha?refresh=1", "save", "failure"],
    ]) {
      await reset(); await detail();
      const oldRead = hold(oldPath);
      await page.click("#workspace-refresh"); await eventually(() => oldRead.seen, "old refresh held before save");
      await fill('#compose-form textarea[name="compose"]', 'services:\n  saved:\n    image: nginx:1.30\n');
      const draftEnv = `FIXTURE_SAVE=${phase}-${outcome}-${oldPath}`;
      await fill('#compose-form textarea[name="env"]', draftEnv);
      const saves = state.saveCount;
      const write = hold("/api/deploy-jobs");
      const preview = phase === "preview" ? hold("/api/apps/preview") : null;
      state.risk = phase === "confirmation";
      state.saveError = outcome === "failure" ? "保存失败，请稍后重试。" : "";
      await page.click("#compose-submit");
      if (phase === "preview") {
        await eventually(() => preview.seen, "save preview held");
        oldRead.release(); await delay(150);
        preview.release();
        await confirmDiff(true);
      } else if (phase === "confirmation") {
        await confirmDiff(true);
        await page.waitVisible("#risk-confirm-dialog");
        oldRead.release(); await delay(150);
        await confirmRisk(outcome !== "cancel");
      } else {
        await confirmDiff(true);
        await eventually(() => write.seen, "save response held");
        oldRead.release(); await delay(150);
      }
      if (outcome !== "cancel") await eventually(() => write.seen, "one save request reached server");
      write.release();
      await eventually(() => page.evaluate(`document.querySelector('#compose-submit').disabled === false`), "save controls restored");
      await closeDeployProgress();
      assert.equal(state.saveCount, saves + (outcome === "cancel" ? 0 : 1));
      if (outcome === "success") {
        assert.equal(await value('#compose-form textarea[name="env"]'), draftEnv, `successful env restore with old ${oldPath} during ${phase}`);
        assert.equal(await page.visible("#compose-dirty"), false);
        await eventually(() => page.evaluate(`document.querySelector('#app-status').dataset.state === "succeeded"`), "save feedback after list refresh");
        assert.match(await text("#app-status"), /已更新/);
      } else {
        assert.equal(await value('#compose-form textarea[name="env"]'), draftEnv);
        assert.ok(await page.visible("#compose-dirty"), `unsaved env stays dirty with old ${oldPath} during ${phase}/${outcome}`);
        await formState("#compose-form", outcome === "cancel" ? "cancelled" : "failed");
      }
    }
  });

  await test("deployment and file saves also supersede older workspace reads", async () => {
    await reset(); await detail();
    const oldList = hold("/api/apps?agent_id=node-a&refresh=1");
    await page.click("#workspace-refresh"); await eventually(() => oldList.seen, "old list held before deployment");
    await page.click("#detail-back");
    await create();
    await fill('#create-form input[name="id"]', "overlap-deploy");
    await fill('#create-form textarea[name="compose"]', yaml);
    await fill('#create-form textarea[name="env"]', "FIXTURE_SAVE=deployment-memory");
    const saves = state.saveCount;
    const deployment = hold("/api/deploy-jobs");
    await page.click("#create-submit"); await eventually(() => deployment.seen, "deployment response held");
    oldList.release(); await delay(150);
    assert.ok(await page.visible("#create-form"));
    assert.equal(await page.evaluate(`document.querySelector('#create-submit').disabled`), true);
    deployment.release(); await page.waitVisible('[data-id="overlap-deploy"]');
    await closeDeployProgress();
    await eventually(() => page.evaluate(`document.querySelector('#app-status').dataset.state === 'succeeded'`), "deployment success");
    assert.equal(state.saveCount, saves + 1);
    assert.equal(await value('#create-form textarea[name="env"]'), "");
    assert.equal(await page.visible("#create-dirty"), false);

    await reset(); await detail();
    await page.click('#detail-nav [data-section="files"]'); await page.waitVisible('[data-path="config.txt"]');
    await page.click('[data-path="config.txt"] .files-name'); await page.waitVisible("#files-editor");
    const oldDetail = hold("/api/apps/alpha?refresh=1");
    await page.click("#workspace-refresh"); await eventually(() => oldDetail.seen, "old detail held before file save");
    await fill("#files-editor textarea", "file saved during refresh\n");
    const writes = requests.filter((request) => request.action === "write").length;
    const fileSave = hold("/api/apps/alpha/files");
    await page.click("#files-save"); await eventually(() => fileSave.seen, "file save held");
    oldDetail.release(); await delay(150);
    fileSave.release();
    await eventually(() => page.evaluate(`document.querySelector('#files-save').disabled === false`), "file controls restored");
    assert.equal(state.file, "file saved during refresh\n");
    assert.equal(requests.filter((request) => request.action === "write").length, writes + 1);
    assert.equal(await page.visible("#files-dirty"), false);
    assert.equal(await page.evaluate(`document.querySelector('#app-status').dataset.state`), "succeeded");
    assert.match(await text("#files-editor-name"), /config.txt/);
  });

  await test("file editing uses the shared draft guard and failed saves retain input", async () => {
    await reset(); await detail();
    await page.click('#detail-nav [data-section="files"]'); await page.waitVisible('[data-path="config.txt"]');
    await page.click('[data-path="config.txt"] .files-name'); await page.waitVisible("#files-editor");
    await fill("#files-editor textarea", "file draft\n");
    await page.click("#detail-back"); await confirm(false);
    assert.equal(await value("#files-editor textarea"), "file draft\n");
    await page.click('#detail-nav [data-section="compose"]'); await confirm(false);
    assert.ok(await page.visible("#files-editor"));
    state.fileError = true;
    await page.click("#files-save"); await eventually(() => text("#app-status").then((v) => v.includes("文件保存失败")), "file failure");
    assert.equal(await value("#files-editor textarea"), "file draft\n");
    state.fileError = false;
    state.fileListError = true;
    await page.click("#files-save"); await eventually(() => state.file === "file draft\n", "file saved");
    await eventually(() => page.evaluate(`document.querySelector('#files-save').disabled === false`), "file save controls restored");
    assert.equal(await page.evaluate(`document.querySelector('#app-status').dataset.state`), "partial");
    assert.equal(await page.visible("#files-dirty"), false);
    state.fileListError = false;
    await page.click("#detail-back"); await page.waitVisible("#app-list");
    assert.equal(await page.visible("#confirm-dialog"), false);
    assert.equal(requests.filter((r) => /install|configure$/.test(r.path)).length, 0);
  });

  await test("docker run converter extracts secrets to .env, auto-fills app id, warns on unknown flags and preserves edits on error", async () => {
    await reset(); await create();
    await fill('#create-form textarea[name="compose"]', draftYAML);
    await page.click("#docker-run-summary");
    await page.waitVisible("#docker-run-input");
    // Error preserves existing Compose editor contents.
    await fill("#docker-run-input", 'docker run --name "unclosed nginx:1.27');
    await page.click("#docker-run-convert");
    await page.waitVisible("#docker-run-error");
    assert.match(await text("#docker-run-error"), /引号/);
    assert.equal(await value('#create-form textarea[name="compose"]'), draftYAML, "existing Compose draft survives conversion error");

    // Multi-line sudo docker run with sensitive env and unknown flag.
    const cmd = [
      "sudo docker container run -d \\",
      "  --name demo-run \\",
      "  -p 8089:80 \\",
      "  -v ./data:/data \\",
      "  -e DB_PASSWORD=super-secret-value \\",
      "  -e APP_MODE=prod \\",
      "  --restart unless-stopped \\",
      "  --custom-unknown=foo \\",
      "  nginx:1.27",
    ].join("\n");
    await fill("#docker-run-input", cmd);
    await page.click("#docker-run-convert");
    await confirm(false);
    assert.equal(await value('#create-form textarea[name="compose"]'), draftYAML);
    await page.click("#docker-run-convert");
    await confirm(true);
    await eventually(() => page.evaluate(`!document.querySelector('#docker-run-panel').open`), "successful conversion collapses the source");
    await eventually(async () => (await value('#create-form input[name="id"]')) === "demo-run", "app_id auto-filled from --name");
    const convertedCompose = await value('#create-form textarea[name="compose"]');
    const convertedEnv = await value('#create-form textarea[name="env"]');
    assert.match(convertedCompose, /nginx:1\.27/);
    assert.match(convertedCompose, /\$\{DB_PASSWORD\}/, "sensitive variable referenced in compose");
    assert.equal(convertedCompose.includes("super-secret-value"), false, "secret value never stays in compose");
    assert.match(convertedEnv, /DB_PASSWORD=super-secret-value/, "sensitive variable extracted to .env");
    await page.waitVisible("#docker-run-warnings");
    const warningsText = await text("#docker-run-warnings");
    assert.match(warningsText, /--custom-unknown/);
    assert.equal(warningsText.includes("super-secret-value"), false, "warnings never leak secret values");
    await page.click("#create-cancel"); await confirm(true);
  });

  await test("dual-mode .env KV editor masks secrets, preserves comments, and autofills missing Compose variables", async () => {
    await reset(); await detail();
    await fill('#compose-form textarea[name="compose"]', 'services:\n  web:\n    image: nginx:1.27\n    environment:\n      DB_PASSWORD: ${DB_PASSWORD:?missing}\n      API_TOKEN: ${API_TOKEN:?need token}\n      MODE: ${APP_MODE:-prod}\n');
    await fill('#compose-form textarea[name="env"]', "# Keep this comment\nDB_PASSWORD=top-secret\n");
    // Switch to KV table mode.
    await page.click('[data-env-mode-group="compose"] [data-env-mode="kv"]');
    await page.waitVisible('[data-env-editor="compose"] .env-kv-row');
    assert.match(await text('[data-env-editor="compose"] [data-env-preserved]'), /无损保留 1 行/);
    const pwdInputSel = '[data-env-editor="compose"] .env-kv-row[data-env-key="DB_PASSWORD"] .env-kv-value-wrap input';
    const pwdToggleSel = '[data-env-editor="compose"] .env-kv-row[data-env-key="DB_PASSWORD"] [data-ui-password-toggle]';
    assert.equal(await page.evaluate(`document.querySelector(${JSON.stringify(pwdInputSel)}).type`), "password", "sensitive env key defaults to masked password input");
    await page.click(pwdToggleSel);
    assert.equal(await page.evaluate(`document.querySelector(${JSON.stringify(pwdInputSel)}).type`), "text", "reveal button shows sensitive value");
    await page.click(pwdToggleSel);
    assert.equal(await page.evaluate(`document.querySelector(${JSON.stringify(pwdInputSel)}).type`), "password", "second toggle re-masks sensitive value");

    // Variable strip shows defined, defaulted, and missing_required, and autofills API_TOKEN.
    await page.waitVisible("#compose-env-vars");
    const varsSummary = await text("#compose-env-vars");
    assert.match(varsSummary, /已定义 1/);
    assert.match(varsSummary, /默认值 1/);
    assert.match(varsSummary, /缺失必填 1/);
    assert.ok(await page.visible('#compose-env-vars .env-var-chip[data-var-name="API_TOKEN"][data-status="missing_required"]'));
    await page.click('[data-env-autofill="compose"]');
    await page.waitVisible('[data-env-editor="compose"] .env-kv-row[data-env-key="API_TOKEN"]');
    // Switching back to raw mode keeps comment + autofilled key losslessly.
    await page.click('[data-env-mode-group="compose"] [data-env-mode="raw"]');
    const rawEnv = await value('#compose-form textarea[name="env"]');
    assert.match(rawEnv, /# Keep this comment/);
    assert.match(rawEnv, /DB_PASSWORD=top-secret/);
    assert.match(rawEnv, /API_TOKEN=/);
  });

  await test("pre-flight diagnostics, Compose diff secret redaction, and structured risk confirm dialog", async () => {
    await reset(); await detail();
    // 1) YAML syntax error pre-flight with line number.
    state.yamlError = { line: 4, column: 5, message: "mapping values are not allowed in this context" };
    await fill('#compose-form textarea[name="compose"]', "services:\n  web:\n    image: nginx:1.27\n    bad: : yaml\n");
    await page.waitVisible('#compose-preflight .preflight-alert[data-kind="yaml-error"]');
    assert.match(await text('#compose-preflight .preflight-alert[data-kind="yaml-error"]'), /第 4 行/);

    await page.click('#compose-preflight [data-kind="yaml-error"] button');
    assert.equal(await page.evaluate(`document.activeElement.value.slice(document.activeElement.selectionStart, document.activeElement.selectionEnd).trim()`), "bad: : yaml");
    // 2) Same-node port conflict pre-flight (port 8080 conflicts with beta on node-a) without blocking submit.
    state.yamlError = null;
    await fill('#compose-form textarea[name="compose"]', 'services:\n  web:\n    image: nginx:1.28\n    ports:\n      - "8080:80"\n');
    await fill('#compose-form textarea[name="env"]', "DB_PASSWORD=redact-me-value\nPUBLIC_HOST=alpha.test\n");
    await page.waitVisible('#compose-preflight .preflight-alert[data-kind="port-conflict"]');
    assert.match(await text('#compose-preflight .preflight-alert[data-kind="port-conflict"]'), /8080.*beta/);

    // 3) Submit opens #compose-diff-dialog with redacted .env secrets; cancel keeps edits.
    state.risk = true;
    state.riskItems = [
      { kind: "privileged", target: "web" },
      { kind: "host-mount", target: "/etc/ssl:/etc/ssl" },
    ];
    await page.click("#compose-submit");
    await page.waitVisible("#compose-diff-dialog");
    const diffText = await text("#compose-diff-content");
    assert.match(diffText, /compose\.yaml/);
    assert.match(diffText, /nginx:1\.28/);
    assert.match(diffText, /DB_PASSWORD=/);
    assert.equal(diffText.includes("redact-me-value"), false, "sensitive .env value must be masked in diff preview");
    await capture("compose-diff", 1440);
    await confirmDiff(false);
    assert.equal(await value('#compose-form textarea[name="env"]'), "DB_PASSWORD=redact-me-value\nPUBLIC_HOST=alpha.test\n");

    // 4) Confirm diff -> structured #risk-confirm-dialog groups privileged & host-mount -> confirm deploys.
    const saves = state.saveCount;
    await page.click("#compose-submit");
    await confirmDiff(true);
    await page.waitVisible("#risk-confirm-dialog");
    assert.ok(await page.visible('#risk-confirm-groups .risk-group[data-kind="privileged"]'));
    assert.ok(await page.visible('#risk-confirm-groups .risk-group[data-kind="host-mount"]'));
    await capture("risk-confirm-structured", 1440);
    await confirmRisk(true);
    await eventually(() => state.saveCount === saves + 1, "confirmed risk deployment saved");
    await closeDeployProgress();
  });

  await test("categorized offline templates, app clone to target node, local file import and export", async () => {
    await reset(); await create();
    // Categorized offline templates retain classic IDs and offer extra offline categories.
    await page.click("#create-templates-toggle");
    await page.click('#create-template-categories [data-template-category="data"]');
    const dataCount = await page.evaluate(`document.querySelectorAll('#create-template-list [data-template]').length`);
    assert.ok(dataCount >= 1, "database/cache category renders offline starter templates");
    await page.click('#create-template-categories [data-template-category="all"]');
    for (const id of ["site", "media", "files", "blank"]) {
      assert.ok(await page.visible(`#create-template-list [data-template="${id}"]`), `classic template ${id} stays available`);
    }
    // Verify .ui-switch is used for auto_update.
    assert.ok(await page.evaluate(`Boolean(document.querySelector('#create-form label.ui-switch input.ui-switch__input[name="auto_update"]'))`), "auto_update uses .ui-switch");

    // Local file import populates compose.yaml via hidden file input.
    if (outputDir) {
      await mkdir(outputDir, { recursive: true });
      const importPath = join(outputDir, "imported-compose.yaml");
      await writeFile(importPath, "services:\n  imported:\n    image: caddy:2\n");
      const root = await page.send("DOM.getDocument", {});
      const input = await page.send("DOM.querySelector", { nodeId: root.root.nodeId, selector: "#create-import-compose-input" });
      await page.send("DOM.setFileInputFiles", { nodeId: input.nodeId, files: [importPath] });
      await eventually(async () => (await value('#create-form textarea[name="compose"]')).includes("caddy:2"), "local YAML file imported");
    }
    await page.click("#create-cancel"); await confirm(true);

    // Clone app from detail Compose tab onto node-b, rejecting duplicate ID.
    await detail();
    assert.equal(await page.visible("#compose-export-yaml"), false);
    await page.click("#compose-more");
    await page.waitVisible("#compose-export-yaml");
    await page.key("Escape");
    assert.ok(await page.evaluate('document.activeElement.id === "compose-more" && document.querySelector("#compose-more-actions").hidden'));
    await page.key("Enter");
    await page.click("#compose-export-yaml");
    await page.click("#compose-clone-app");
    await page.waitVisible("#create-form");
    assert.match(await text("#app-create-title"), /克隆应用.*alpha/);
    assert.equal(await page.visible("#create-agent-wrap"), true, "clone drawer shows target node picker");
    await fill('#create-form input[name="id"]', "alpha");
    await page.click("#create-submit");
    await formState("#create-form", "failed");
    assert.match(await text("#create-feedback"), /不同的新应用 ID/);

    await fill('#create-form input[name="id"]', "alpha-clone");
    await page.evaluate(`(() => { const sel = document.querySelector('#create-agent'); sel.value = 'node-b'; sel.dispatchEvent(new Event('change', {bubbles:true})); })()`);
    // Switching target node re-runs pre-flight for node-b (updating same-node conflict check to bravo).
    await eventually(() => text("#create-preflight").then((t) => t.includes("bravo")), "node-b pre-flight updates port conflict to bravo");
    const saves = state.saveCount;
    await page.click("#create-submit");
    await eventually(() => state.saveCount === saves + 1, "cloned app deployed");
    await closeDeployProgress();
    assert.equal(state.lastSave.id, "alpha-clone");
    assert.equal(state.lastSave.agent_id, "node-b");
  });

  await test("multi-service visual form wizard & template assistant sync YAML, generate secrets, suggest free ports, and guard advanced YAML", async () => {
    await reset();
    await create();

    // 1. Multi-service template (Immich) & Vaultwarden work seamlessly in Visual Form / Split mode + Template Assistant!
    await page.click("#create-templates-toggle");
    await page.click('#create-template-categories [data-template-category="media"]');
    await page.waitVisible('#create-template-list [data-template="immich"]');
    await page.click('#create-template-list [data-template="immich"]');
    await page.waitVisible("#create-template-assistant");
    // Generate cryptographically random strong secret via template assistant.
    await page.waitVisible('[data-generate-secret-for="DB_PASSWORD"]');
    await page.click('[data-generate-secret-for="DB_PASSWORD"]');
    const generatedEnv = await value('#create-form textarea[name="env"]');
    assert.match(generatedEnv, /DB_PASSWORD=[A-Za-z0-9]{24}/, "template assistant generates strong 24-char secret");

    // Switch multi-service template to visual form without warning!
    await page.click('#create-mode-switch [data-create-mode="form"]');
    await page.waitVisible("#create-wizard-pane");
    assert.equal(await page.visible("#create-form-warning"), false, "multi-service template opens cleanly in visual form");
    assert.equal(await page.evaluate(`document.querySelectorAll('#wizard-service-tabs .wizard-service-tab').length`), 3, "all 3 services loaded as tabs");

    // Add a 4th service and verify round-trip back to YAML.
    await page.click("#wizard-add-service");
    await fill("#wizard-service-name", "frontend");
    await fill("#wizard-image", "nginx:1.27-alpine");
    await page.click("#wizard-add-port");
    await page.evaluate(`(() => {
      const rows = document.querySelectorAll('#wizard-ports-list .wizard-pair-row');
      const last = rows[rows.length - 1];
      const inputs = last.querySelectorAll('input');
      inputs[0].value = '8080'; inputs[0].dispatchEvent(new Event('input', { bubbles: true }));
      inputs[1].value = '80'; inputs[1].dispatchEvent(new Event('input', { bubbles: true }));
    })()`);
    await page.click('#create-mode-switch [data-create-mode="yaml"]');
    await page.waitVisible("#create-yaml-pane");
    const generated = await value('#create-form textarea[name="compose"]');
    assert.match(generated, /frontend:/);
    assert.match(generated, /image: nginx:1\.27-alpine/);
    assert.match(generated, /"8080:80"/);
    assert.match(generated, /immich-server:/);

    // Port 8080 conflicts with existing alpha app -> template assistant suggests a free port and applies it in one click!
    await page.waitVisible('[data-suggest-port-from="8080"]');
    const suggestedPort = await page.evaluate(`document.querySelector('[data-suggest-port-from="8080"]').dataset.suggestPortTo`);
    await page.click('[data-suggest-port-from="8080"]');
    const updatedYaml = await value('#create-form textarea[name="compose"]');
    assert.match(updatedYaml, new RegExp(`"${suggestedPort}:80"`), "one-click free port suggestion rewrites compose host port");

    // Truly advanced directives (cap_add / deploy) still trigger protection warning instead of silently dropping config.
    const advancedYaml = 'services:\n  web:\n    image: nginx:1.27\n    cap_add:\n      - NET_ADMIN\n';
    await fill('#create-form textarea[name="compose"]', advancedYaml);
    await page.click('#create-mode-switch [data-create-mode="form"]');
    await page.waitVisible("#create-form-warning");
    assert.equal(await page.visible("#create-wizard-pane"), false, "advanced YAML stays protected");
    await page.click("#create-form-back-yaml");
    assert.equal(await value('#create-form textarea[name="compose"]'), advancedYaml, "YAML preserved verbatim");

    // Split mode must ALSO protect advanced YAML when typed in YAML pane, never silently overwriting on form input!
    const simpleYaml = 'services:\n  web:\n    image: nginx:1.27\n    ports:\n      - "8089:80"\n';
    await fill('#create-form textarea[name="compose"]', simpleYaml);
    await page.click('#create-mode-switch [data-create-mode="split"]');
    await page.waitVisible("#create-wizard-pane");
    assert.equal(await page.visible("#create-form-warning"), false, "supported YAML opens cleanly in split mode");
    const splitAdvancedYaml = 'services:\n  web:\n    image: nginx:1.27\n    ports:\n      - "8089:80"\n    healthcheck:\n      test: ["CMD", "curl", "-f", "http://localhost"]\n';
    await fill('#create-form textarea[name="compose"]', splitAdvancedYaml);
    await page.waitVisible("#create-form-warning");
    assert.match(await text("#create-form-warning"), /healthcheck/, "split warning names unsupported directive");
    assert.equal(await page.evaluate(`document.querySelector('#create-wizard-pane').dataset.protected`), "true", "split form enters protected state");
    assert.equal(await page.evaluate(`document.querySelector('#wizard-image').disabled`), true, "split form inputs disabled while protected");
    // Even programmatic form input events must not overwrite compose YAML while protected.
    await page.evaluate(`(() => {
      const img = document.querySelector('#wizard-image');
      img.value = 'nginx:overwritten';
      img.dispatchEvent(new Event('input', { bubbles: true }));
    })()`);
    assert.equal(await value('#create-form textarea[name="compose"]'), splitAdvancedYaml, "split mode never silently overwrites advanced YAML");
    // Removing the unsupported directive in YAML pane automatically unlocks split sync.
    await fill('#create-form textarea[name="compose"]', simpleYaml);
    await eventually(async () => !(await page.visible("#create-form-warning")), "removing advanced directive clears split warning");
    assert.equal(await page.evaluate(`document.querySelector('#wizard-image').disabled`), false, "split form inputs re-enabled once YAML is supported");
    // Re-entering advanced directive and explicitly clicking Reset applies form reset cleanly.
    await fill('#create-form textarea[name="compose"]', splitAdvancedYaml);
    await page.waitVisible("#create-form-warning");
    await page.click("#create-form-force-reset");
    await eventually(async () => !(await page.visible("#create-form-warning")), "explicit reset clears warning");
    assert.doesNotMatch(await value('#create-form textarea[name="compose"]'), /healthcheck/, "explicit reset overwrites YAML as requested");

    // Unmanaged container port conflicts returned by POST /api/apps/preview surface in #create-template-assistant with free-port suggestion.
    state.portConflicts = [
      { port: 8089, app_id: "legacy-nginx", status: "运行中", running: true, unmanaged: true },
    ];
    await fill('#create-form textarea[name="compose"]', simpleYaml);
    await page.waitVisible('#create-template-assistant [data-conflict-source="unmanaged"]');
    const assistantText = await text("#create-template-assistant");
    assert.match(assistantText, /未纳管容器.*legacy-nginx/, "template assistant identifies unmanaged container port conflict");
    await page.waitVisible('[data-suggest-port-from="8089"]');
    const unmanagedSuggested = await page.evaluate(`document.querySelector('[data-suggest-port-from="8089"]').dataset.suggestPortTo`);
    await page.click('[data-suggest-port-from="8089"]');
    state.portConflicts = [];
    assert.match(await value('#create-form textarea[name="compose"]'), new RegExp(`"${unmanagedSuggested}:80"`), "clicking unmanaged suggestion rewrites host port");

    // Verify en-US translation has no shadowed patterns or CJK leakage for advanced YAML warning (including anchor labels) & unmanaged port conflict.
    await page.evaluate(`window.NREUI.i18n.setLocale("en-US")`);
    state.portConflicts = [
      { port: 8089, app_id: "legacy-nginx", status: "运行中", running: true, unmanaged: true },
    ];
    const anchorYaml = 'x-base: &base\n  restart: always\nservices:\n  web:\n    <<: *base\n    image: nginx:1.27\n    ports:\n      - "8089:80"\n';
    await fill('#create-form textarea[name="compose"]', anchorYaml);
    await page.waitVisible("#create-form-warning");
    await page.waitVisible('#create-template-assistant [data-conflict-source="unmanaged"]');
    await page.evaluate(`new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)))`);
    const enWarning = await text("#create-form-warning");
    const enAssistant = await text("#create-template-assistant");
    const enPreflight = await text("#create-preflight");
    assert.doesNotMatch(enWarning, /[\u4e00-\u9fff]/, `en-US form warning must not leak Chinese: ${enWarning}`);
    assert.match(enWarning, /YAML anchors\/aliases/, `en-US form warning translates anchor label: ${enWarning}`);
    assert.doesNotMatch(enAssistant, /[\u4e00-\u9fff]/, `en-US template assistant must not leak Chinese: ${enAssistant}`);
    assert.doesNotMatch(enPreflight, /[\u4e00-\u9fff]/, `en-US preflight alert must not leak Chinese: ${enPreflight}`);
    state.portConflicts = null;
    await page.evaluate(`window.NREUI.i18n.setLocale("zh-CN")`);

    await page.click("#create-cancel");
    await confirm(true);
  });

  await test("custom template load failures offer retry and preserve the search", async () => {
    v050.reset();
    await reset(); await create();
    await page.click("#create-templates-toggle");
    await fill("#create-template-search", "sample");
    v050.templateReadError = true;
    try {
      await page.click('[data-template-category="custom"]');
      await page.waitVisible("#create-template-list button");
      assert.match(await text("#create-template-list"), /重试/);
    } finally {
      v050.templateReadError = false;
    }
    v050.templates = [{id: "first", name: "Sample"}, {id: "other", name: "Other"}];
    await page.click("#create-template-list button");
    await page.waitVisible('[data-custom-template-id="first"]');
    assert.equal(await page.visible('[data-custom-template-id="other"]'), false);
    assert.equal(await value("#create-template-search"), "sample");
    await page.click("#create-cancel");
  });

  await test("custom templates strip secret values on save, apply placeholders, and delete cleanly", async () => {
    v050.reset();
    await reset();
    await create();
    await fill('#create-form textarea[name="compose"]', 'services:\n  api:\n    image: node:22-alpine\n    environment:\n      - API_SECRET=${API_SECRET}\n');
    await fill('#create-form textarea[name="env"]', "API_SECRET=ultra-secret-value\n");
    await page.click("#create-save-template");
    await page.waitVisible("#save-template-dialog");
    await fill("#save-template-name", "My Node API");
    await fill("#save-template-desc", "Reusable node starter");
    await page.click("#save-template-submit");
    await eventually(async () => !(await page.visible("#save-template-dialog")), "template saved");
    const savedCall = v050.calls.find((c) => c.action === "template-save");
    assert.ok(savedCall, "POST /api/templates called");
    assert.deepEqual(savedCall.body.env_keys, ["API_SECRET"], "only env_keys sent to template store");
    assert.equal(JSON.stringify(savedCall.body).includes("ultra-secret-value"), false, "secret value stripped before saving template");

    await fill('#create-form textarea[name="compose"]', "");
    await fill('#create-form textarea[name="env"]', "");
    await page.click("#create-templates-toggle");
    await page.click('#create-template-categories [data-template-category="custom"]');
    await page.waitVisible('#create-template-list [data-custom-template-id="my-node-api"]');
    await page.click('#create-template-list [data-custom-template-id="my-node-api"] .template-card-copy');
    assert.match(await value('#create-form textarea[name="compose"]'), /node:22-alpine/);
    assert.equal(await value('#create-form textarea[name="env"]'), "API_SECRET=", "applying custom template inserts key-only placeholder");
    assert.equal(await page.visible("#create-templates-body"), false);
    await page.click("#create-templates-toggle");
    // Edit custom template via edit mode (PUT /api/templates/:id).
    await page.click('#create-template-list [data-custom-template-id="my-node-api"] .custom-template-edit');
    await page.waitVisible("#save-template-dialog");
    await fill("#save-template-desc", "Updated node starter");
    await page.click("#save-template-submit");
    await eventually(async () => !(await page.visible("#save-template-dialog")), "template edit saved");
    assert.match(await text('#create-template-list [data-custom-template-id="my-node-api"]'), /Updated node starter/);
    // Delete custom template asks for confirmation; cancel keeps it, confirm deletes it.
    await page.click('#create-template-list [data-custom-template-id="my-node-api"] .custom-template-delete');
    await confirm(false);
    assert.equal(await page.visible('#create-template-list [data-custom-template-id="my-node-api"]'), true, "cancel preserves custom template");
    await page.click('#create-template-list [data-custom-template-id="my-node-api"] .custom-template-delete');
    await confirm(true);
    await eventually(async () => !(await page.visible('#create-template-list [data-custom-template-id="my-node-api"]')), "custom template deleted");
    await page.click("#create-cancel");
    await confirm(true);
  });

  await test("editor renders line-number gutter, highlights YAML error line, and supports Ctrl+F find/replace", async () => {
    await reset();
    await detail();
    state.yamlError = { line: 3, column: 2, message: "bad indentation" };
    await fill('#compose-form textarea[name="compose"]', "services:\n  web:\n    image: nginx:1.27\n    restart: always\n");
    await eventually(() => page.evaluate(`document.querySelectorAll('#compose-form .code-editor__gutter .code-editor__ln').length >= 4`), "line numbers rendered");
    await eventually(() => page.evaluate(`Boolean(document.querySelector('#compose-form .code-editor__ln.is-error[data-line="3"]'))`), "error line highlighted in gutter");
    state.yamlError = null;

    // Trigger Ctrl+F inside compose editor to open find & replace bar.
    await page.click('#compose-form textarea[name="compose"]');
    await page.key("f", { ctrl: true });
    await page.waitVisible('#compose-form .code-editor__findbar');
    await fill('#compose-form .code-editor__find-input', "nginx:1.27");
    assert.match(await text('#compose-form .code-editor__find-count'), /1 \/ 1/);
    await page.key("Enter");
    assert.equal(await page.evaluate(`document.activeElement?.classList?.contains('code-editor__find-input')`), true, "Enter in findbar keeps focus inside find input");
    await fill('#compose-form .code-editor__replace-input', "nginx:1.28");
    await page.click('#compose-form .code-editor__findbar [data-find-action="replace"]');
    assert.match(await value('#compose-form textarea[name="compose"]'), /nginx:1\.28/, "replace updates editor text");
    await page.click('#compose-form .code-editor__find-input');
    await page.key("Escape");
    await eventually(async () => !(await page.visible('#compose-form .code-editor__findbar')), "Escape closes findbar");
  });

  await test("one-stop HTTP ingress deploys without rollback on rule failure and succeeds on retry", async () => {
    state.httpRuleCalls = [];
    state.httpRuleError = "网关规则冲突，请重试";
    await reset();
    await create();
    await fill('#create-form input[name="id"]', "ingress-app");
    await fill('#create-form textarea[name="compose"]', 'services:\n  web:\n    image: nginx:1.27\n    ports:\n      - "8095:80"\n');
    await page.click("#create-ingress-panel summary");
    await page.waitVisible("#create-ingress-domain");
    await page.click("#create-ingress-panel label.ui-switch");
    await fill("#create-ingress-domain", "onestop.example.test");
    await page.click("#create-submit");
    await eventually(() => page.visible("#deploy-progress-close"), "deploy finished");
    await closeDeployProgress();
    // App remains deployed (non-rollback) while retry banner appears for failed ingress.
    await page.waitVisible('[data-id="ingress-app"]');
    await page.waitVisible("#ingress-retry-banner");
    assert.match(await text("#ingress-retry-copy"), /网关规则冲突/);
    assert.equal(state.httpRuleCalls.length, 1);

    // Retry succeeds and clears banner.
    state.httpRuleError = "";
    await page.click("#ingress-retry-btn");
    await eventually(async () => !(await page.visible("#ingress-retry-banner")), "ingress retry succeeded and hid banner");
    assert.equal(state.httpRuleCalls.length, 2);
    assert.deepEqual(state.httpRuleCalls[1].body, { domain: "onestop.example.test", port: 8095 });
  });

  await test("unified async deploy task center tracks in #task-dock, survives reload, reopens modal, and completes via polling", async () => {
    v050.reset();
    await reset();
    await detail();
    let allowFinish = false;
    state.asyncDeploy = {
      phase: "pulling",
      message: "正在拉取镜像…",
      logs: "web Pulling\nweb Downloading 12MB/40MB\n",
    };
    state.deployStatusHandler = () => (allowFinish
      ? { phase: "succeeded", message: "部署完成。", logs: "web Pulling\nweb Pulled\nContainer web Started\n" }
      : { phase: "pulling", message: "正在拉取镜像…", logs: "web Pulling\nweb Downloading 28MB/40MB\n" });

    await fill('#compose-form textarea[name="compose"]', draftYAML);
    await page.click("#compose-submit");
    await confirmDiff(true);
    await page.waitVisible("#deploy-progress");
    await page.waitVisible("#deploy-progress-hide");
    assert.match(await text("#deploy-progress-log"), /web Pulling/);
    assert.equal(await page.visible("#deploy-progress-close"), false, "close button stays hidden while deploy is active");

    // Minimize deploy to background: dialog closes, unified #task-dock-list shows deploy task + log tail, top bar stays unlocked.
    await page.click("#deploy-progress-hide");
    await eventually(async () => !(await page.visible("#deploy-progress")), "deploy progress minimized");
    await page.waitVisible("#task-dock");
    await page.waitVisible('#task-dock-list .task-dock-item[data-task-kind="app.deploy"][data-app-id="alpha"]');
    const dockText = await text("#task-dock-list");
    const deployProgressBar = '#task-dock-list [data-task-kind="app.deploy"] .task-dock-progress';
    assert.equal(await page.visible(deployProgressBar), false, "deployment phases are not measured percentages");
    assert.match(dockText, /alpha/);
    assert.match(dockText, /web (Pulling|Downloading)/, "task dock displays deploy log tail");
    assert.equal(await page.evaluate(`document.querySelector('#workspace-refresh').disabled`), false, "minimizing deploy releases local busy state");
    assert.equal(await page.evaluate(`document.querySelector('.agent-search-select__trigger').disabled`), false, "node picker stays usable while deploy runs in background");

    // Unrelated workspace navigation remains interactive while minimized deploy stays docked.
    await page.click('#detail-nav [data-section="overview"]');
    await page.waitVisible('#detail-overview');
    assert.equal(await page.visible('#task-dock-list .task-dock-item[data-task-kind="app.deploy"][data-app-id="alpha"]'), true, "deploy task stays visible while browsing other sections");

    // Reload browser mid-deploy: unified Activity & Tasks / #task-dock seamlessly reconnects!
    await navigate("?agent_id=node-a");
    await page.waitVisible('#task-dock-list .task-dock-item[data-task-kind="app.deploy"][data-app-id="alpha"]');
    // Reopen deploy progress dialog directly from unified #task-dock and allow completion.
    assert.equal(await page.visible(deployProgressBar), false, "reconnected deployment also shows its phase only");
    await page.click('#task-dock-list [data-open-deploy-task="alpha"]');
    await page.waitVisible("#deploy-progress");
    allowFinish = true;
    await eventually(() => page.visible("#deploy-progress-close"), "reconnected deploy finishes via polling");
    assert.ok(state.deployStatusCalls >= 1, "deploy status polling fetched updates");
    assert.match(await text("#deploy-progress-title"), /部署完成/);
    assert.match(await text("#deploy-progress-log"), /Container web Started/);
    await closeDeployProgress();
    await eventually(() => page.evaluate(`document.querySelector('#app-status').dataset.state === 'succeeded'`), "deploy completion status reported");
  });
}
