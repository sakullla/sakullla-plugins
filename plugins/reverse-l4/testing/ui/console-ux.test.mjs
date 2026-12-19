import assert from "node:assert/strict";
import test from "node:test";
import { launch, until } from "../../../../testing/ui/browser.mjs";
import { startPreview } from "./capture-plugin.mjs";

const setViewport = (page, width, height = 900) =>
  page.send("Emulation.setDeviceMetricsOverride", {
    width,
    height,
    deviceScaleFactor: 1,
    mobile: width <= 480,
  });

test("console KPI, search/filter/sort, card-table switch, clone, probe local loading, and responsive layout", async (t) => {
  const preview = await startPreview({});
  t.after(preview.close);
  const browser = await launch({});
  t.after(browser.close);
  const page = await browser.openPage();
  const run = page.evaluate;

  await setViewport(page, 1440, 900);
  await page.send("Page.navigate", { url: preview.url });
  await until(() => run("document.querySelectorAll('#map-list .map-card').length === 2"), "two mapping cards");

  // 1. KPI summary reflects telemetry from fixture
  const kpi = await run(`({
    total: document.querySelector('#kpi-total')?.textContent?.trim(),
    online: document.querySelector('#kpi-online')?.textContent?.trim(),
    conns: document.querySelector('#kpi-conns')?.textContent?.trim(),
    traffic: document.querySelector('#kpi-traffic')?.textContent?.trim(),
    freshness: document.querySelector('#map-freshness')?.textContent?.trim(),
  })`);
  assert.equal(kpi.total, "2");
  assert.equal(kpi.online, "1");
  assert.equal(kpi.conns, "14");
  assert.match(kpi.traffic, /MB/);
  assert.ok(kpi.freshness.length > 0, "freshness indicator should be populated");

  // 2. Search & filter & reset
  await run(`(() => {
    const s = document.querySelector('#map-search');
    s.value = 'dns';
    s.dispatchEvent(new Event('input', { bubbles: true }));
  })()`);
  assert.equal(await run("document.querySelectorAll('#map-list .map-card').length"), 1);

  await run(`(() => {
    const s = document.querySelector('#map-search');
    s.value = 'nonexistent-xyz';
    s.dispatchEvent(new Event('input', { bubbles: true }));
  })()`);
  assert.equal(await run("!document.querySelector('#map-filter-empty').hidden"), true);
  await run("document.querySelector('#filter-reset').click()");
  assert.equal(await run("document.querySelectorAll('#map-list .map-card').length"), 2);

  // 3. Card <-> Table view switch
  await run("document.querySelector('#view-table').click()");
  await until(() => run("document.querySelectorAll('#map-table tbody tr').length === 2"), "table rows");
  assert.equal(await run("document.querySelector('#map-list').hidden"), true);
  assert.equal(await run("document.querySelector('#map-table-wrap').hidden"), false);

  // Check 390px mobile horizontal overflow in table & card views
  await setViewport(page, 390, 900);
  const mobileTableOverflow = await run("document.documentElement.scrollWidth <= window.innerWidth");
  assert.equal(mobileTableOverflow, true, "390px table view must not overflow document width");
  await run("document.querySelector('#view-card').click()");
  await until(() => run("document.querySelectorAll('#map-list .map-card').length === 2"), "card view restored");
  const mobileCardOverflow = await run("document.documentElement.scrollWidth <= window.innerWidth");
  assert.equal(mobileCardOverflow, true, "390px card view must not overflow document width");
  await setViewport(page, 1440, 900);

  // 4. Local per-card loading during probe does NOT freeze other cards
  await run(`(() => {
    const origFetch = window.fetch;
    window.releaseProbe = null;
    window.fetch = async (url, opts) => {
      if (String(url).includes('/probe')) {
        await new Promise((resolve) => { window.releaseProbe = resolve; });
      }
      return origFetch(url, opts);
    };
  })()`);
  await run(`(() => {
    const firstCard = document.querySelectorAll('#map-list .map-card')[0];
    const buttons = Array.from(firstCard.querySelectorAll('.map-actions button'));
    buttons[1].click(); // Probe button
  })()`);
  await until(() => run("document.querySelectorAll('#map-list .map-card')[0].getAttribute('aria-busy') === 'true'"), "card 0 busy");
  const isolation = await run(`(() => {
    const cards = document.querySelectorAll('#map-list .map-card');
    const card0Busy = cards[0].getAttribute('aria-busy') === 'true';
    const card1EditDisabled = cards[1].querySelector('.map-actions button').disabled;
    const searchDisabled = document.querySelector('#map-search').disabled;
    return { card0Busy, card1EditDisabled, searchDisabled };
  })()`);
  assert.deepEqual(isolation, { card0Busy: true, card1EditDisabled: false, searchDisabled: false });
  await run("window.releaseProbe && window.releaseProbe()");
  await until(() => run("document.querySelectorAll('#map-list .map-card')[0].getAttribute('aria-busy') === null"), "probe finished");

  // 5. Clone pre-fills config and suggests non-conflicting port
  await run(`(() => {
    const firstCard = document.querySelectorAll('#map-list .map-card')[0];
    const buttons = Array.from(firstCard.querySelectorAll('.map-actions button'));
    buttons[2].click(); // Clone button
  })()`);
  await until(() => run("document.querySelector('#mapping-dialog').open"), "clone dialog open");
  const clonedPort = await run("document.querySelector('#map-listen-port').value");
  assert.notEqual(clonedPort, "8443", "clone should suggest a free listen port instead of colliding 8443");
  await run("document.querySelector('#form-cancel').click()");
  await until(() => run("!document.querySelector('#mapping-dialog').open"), "clone dialog closed");
});

test("wizard keyboard nav, Enter step advance, trigger error ring, aria-describedby preservation, relay reorder/dup, readonly, and live i18n", async (t) => {
  const preview = await startPreview({});
  t.after(preview.close);
  const browser = await launch({});
  t.after(browser.close);
  const page = await browser.openPage();
  const run = page.evaluate;

  await setViewport(page, 1440, 900);
  await page.send("Page.navigate", { url: preview.url });
  await until(() => run("document.querySelectorAll('#map-list .map-card').length === 2"), "mappings loaded");

  // Open create dialog
  await run("document.querySelector('#create-toggle').click()");
  await until(() => run("document.querySelector('#mapping-dialog').open && !document.querySelector('#wizard-next').disabled"), "create dialog ready");

  // Missing entry node puts aria-invalid on visible trigger button, NOT only hidden input
  await run("document.querySelector('#wizard-next').click()");
  assert.equal(await run("document.querySelector('[data-agent-picker=\"entry\"] .agent-search-select__trigger').getAttribute('aria-invalid')"), "true");

  // Trigger invalid listen_host then clear: #map-listen-host must keep listen-host-hint in aria-describedby
  await run(`(() => {
    const lh = document.querySelector('#map-listen-host');
    lh.value = '127.0.0.1:80';
  })()`);
  // Select entry via keyboard: open dropdown, ArrowDown, Enter
  await run("document.querySelector('[data-agent-picker=\"entry\"] .agent-search-select__trigger').click()");
  await until(() => run("!document.querySelector('[data-agent-picker=\"entry\"] .agent-search-select__dropdown').hidden"), "dropdown open");
  // Pressing Escape in dropdown closes ONLY dropdown, keeping dialog open
  await run(`document.querySelector('[data-agent-picker="entry"] .agent-search-select__search-input').dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))`);
  assert.equal(await run("document.querySelector('[data-agent-picker=\"entry\"] .agent-search-select__dropdown').hidden"), true);
  assert.equal(await run("document.querySelector('#mapping-dialog').open"), true, "Escape inside picker must not close dialog");

  // Reopen, ArrowDown + Enter selects entry agent
  await run("document.querySelector('[data-agent-picker=\"entry\"] .agent-search-select__trigger').click()");
  await run(`(() => {
    const input = document.querySelector('[data-agent-picker="entry"] .agent-search-select__search-input');
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true, cancelable: true }));
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true }));
  })()`);
  assert.ok(await run("document.querySelector('input[name=\"entry_agent_id\"]').value.length > 0"), "keyboard Enter should select agent");

  // Invalid listen_host rejected; after fixing, aria-describedby still contains listen-host-hint
  await run("document.querySelector('#map-listen-port').value = '9445'");
  await run("document.querySelector('#wizard-next').click()");
  assert.equal(await run("document.querySelector('#map-listen-host').getAttribute('aria-invalid')"), "true");
  assert.match(await run("document.querySelector('#map-listen-host').getAttribute('aria-describedby') || ''"), /listen-host-hint/);

  // Fix listen_host and press Enter in Step 1 -> advances to Step 2 instead of submitting
  await run("document.querySelector('#map-listen-host').value = '0.0.0.0'");
  await run(`document.querySelector('#map-listen-port').dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true }))`);
  await until(() => run("!document.querySelector('#wizard-step-2').hidden"), "Enter in step 1 advances to step 2");
  assert.match(await run("document.querySelector('#map-listen-host').getAttribute('aria-describedby') || ''"), /listen-host-hint/);

  // Relay chain: add two hops, pick same listener -> duplicate warning shown; swap up/down works
  await run("document.querySelector('#relay-add').click(); document.querySelector('#relay-add').click();");
  await run(`(() => {
    const triggers = document.querySelectorAll('#relay-hops .agent-search-select__trigger');
    triggers[0].click();
    document.querySelectorAll('#relay-hops .relay-hop')[0].querySelectorAll('.agent-search-select__option')[0].click();
    triggers[1].click();
    document.querySelectorAll('#relay-hops .relay-hop')[1].querySelectorAll('.agent-search-select__option')[0].click();
  })()`);
  assert.equal(await run("!document.querySelector('#relay-dup-warning').hidden"), true, "duplicate relay warning must appear");

  // Change second hop to another listener and test Move Up
  await run(`(() => {
    const rows = document.querySelectorAll('#relay-hops .relay-hop');
    rows[1].querySelector('.agent-search-select__trigger').click();
    rows[1].querySelectorAll('.agent-search-select__option')[1].click();
  })()`);
  assert.equal(await run("document.querySelector('#relay-dup-warning').hidden"), true);
  const beforeOrder = await run("Array.from(document.querySelectorAll('#relay-hops input[data-relay-hop]')).map(i => i.value)");
  await run("document.querySelectorAll('#relay-hops .relay-hop')[1].querySelector('.map-relay-up').click()");
  const afterOrder = await run("Array.from(document.querySelectorAll('#relay-hops input[data-relay-hop]')).map(i => i.value)");
  assert.deepEqual(afterOrder, [beforeOrder[1], beforeOrder[0]], "move up must swap relay hop order");

  // Live i18n switch while dialog is open updates dialog title & description
  await run(`(() => {
    localStorage.setItem('nre_locale', 'en-US');
    window.dispatchEvent(new StorageEvent('storage', { key: 'nre_locale', newValue: 'en-US' }));
  })()`);
  const enTitle = await run("document.querySelector('#map-form-title').textContent.trim()");
  const enDesc = await run("document.querySelector('#map-form-desc').textContent.trim()");
  assert.equal(enTitle, "New Mapping");
  assert.doesNotMatch(enDesc, /[\u4e00-\u9fff]/);

  // Read-only mode hides create button, shows readonly badge, disables write actions
  await page.send("Page.navigate", { url: `${preview.url}?fixture=readonly` });
  await until(() => run("document.querySelectorAll('#map-list .map-card').length === 2"), "readonly mappings loaded");
  const roState = await run(`({
    createHidden: document.querySelector('#create-toggle').hidden,
    readonlyVisible: !document.querySelector('#readonly-badge').hidden,
    editDisabled: document.querySelector('#map-list .map-card .map-actions button').disabled,
  })`);
  assert.deepEqual(roState, { createHidden: true, readonlyVisible: true, editDisabled: true });
});
