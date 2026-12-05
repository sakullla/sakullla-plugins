import assert from "node:assert/strict";
import test from "node:test";
import { launch, until } from "../../../../testing/ui/browser.mjs";
import { startPreview } from "./capture-plugin.mjs";

test("editing reuses catalogs and a slow refresh keeps the dialog stable", async (t) => {
  const preview = await startPreview({});
  t.after(preview.close);
  const browser = await launch({});
  t.after(browser.close);
  const page = await browser.openPage();
  const run = page.evaluate;
  await page.send("Emulation.setDeviceMetricsOverride", { width: 1440, height: 1000, deviceScaleFactor: 1, mobile: false });
  await page.send("Emulation.setEmulatedMedia", { features: [{ name: "prefers-reduced-motion", value: "reduce" }] });
  await page.send("Page.navigate", { url: preview.url });
  await until(() => run("!!document.querySelector('.map-card button')"), "mapping cards");
  const edit = (index) => run(`document.querySelectorAll('.map-card')[${index}].querySelector('button').click()`);
  await run(`window.calls = 0;
    const originalFetch = window.fetch;
    const gate = new Promise(resolve => { window.finishRefresh = resolve; });
    window.fetch = async (...args) => {
      if (String(args[0]).includes('/panel-api/')) { window.calls++; await gate; }
      return originalFetch(...args);
    };`);
  await edit(0);
  assert.equal(await run("window.calls"), 0);
  assert.equal(await run("document.querySelector('#wizard-next').disabled"), false);
  await run("document.querySelector('#form-cancel').click()");
  await run("const now = Date.now.bind(Date); Date.now = () => now() + 60000");
  await edit(0);
  const snapshot = () => run(`(() => {
    const el = s => document.querySelector(s);
    const dialog = el('#mapping-dialog').getBoundingClientRect();
    return {
      label: el('[data-agent-picker=entry] .agent-search-select__label').textContent,
      top: dialog.top, height: dialog.height, fieldTop: el('#map-listen-port').getBoundingClientRect().top,
      loading: !el('#catalog-loading').hidden, nextDisabled: el('#wizard-next').disabled,
      closeDisabled: el('#form-cancel').disabled
    };
  })()`);
  const pending = await snapshot();
  assert.match(pending.label, /香港入口/);
  assert.equal(pending.loading, true);
  assert.equal(pending.closeDisabled, false);
  assert.equal(pending.nextDisabled, true);
  await run("document.querySelector('#form-cancel').click()");
  await edit(1);
  assert.equal(await run("window.calls"), 2);
  await run("const port = document.querySelector('#map-listen-port'); port.focus(); port.value = '8081'");
  await run("Promise.all(document.querySelector('#mapping-dialog').getAnimations().map(a => a.finished)).then(() => true)");
  const before = await snapshot();
  await run("window.finishRefresh()");
  await until(() => run("!document.querySelector('#wizard-next').disabled"), "catalog refresh");
  assert.deepEqual(await snapshot(), { ...before, loading: false, nextDisabled: false });
  assert.equal(await run("document.activeElement === port && port.value === '8081'"), true);
  await run("document.querySelector('#form-cancel').click()");
  assert.equal(await run("document.querySelector('#confirm-dialog').open"), true);
});
