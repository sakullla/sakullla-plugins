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

test("SNI port sharing wizard flow, TCP+SNI to UDP edit, capability rejection copy, and refresh recovery", async (t) => {
  const preview = await startPreview({});
  t.after(preview.close);
  const browser = await launch({});
  t.after(browser.close);
  const page = await browser.openPage();
  const run = page.evaluate;

  await setViewport(page, 1440, 900);
  await page.send("Page.navigate", { url: preview.url });
  await until(() => run("document.querySelectorAll('#map-list .map-card').length === 2"), "mappings loaded");

  // Intercept POST /api/mappings and /update to inspect payloads and test capability error handling
  await run(`(() => {
    const origFetch = window.fetch;
    window.__submitted = [];
    window.__nextPostError = null;
    window.fetch = async (url, opts) => {
      const urlStr = String(url);
      if (opts && opts.method === 'POST' && (urlStr.endsWith('api/mappings') || urlStr.includes('/update'))) {
        const body = JSON.parse(opts.body || '{}');
        window.__submitted.push({ url: urlStr, body });
        if (window.__nextPostError) {
          const err = window.__nextPostError;
          window.__nextPostError = null;
          return new Response(JSON.stringify({ error: err.message }), {
            status: err.status,
            headers: { 'Content-Type': 'application/json' },
          });
        }
        const current = await origFetch('api/mappings');
        const payload = await current.json();
        return new Response(JSON.stringify(payload), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        });
      }
      return origFetch(url, opts);
    };
  })()`);

  // 1. Create a second TCP SNI mapping on port 8443 (already occupied by map-web with sni_hosts=["web.example.com"])
  await run("document.querySelector('#create-toggle').click()");
  await until(() => run("document.querySelector('#mapping-dialog').open && !document.querySelector('#wizard-next').disabled"), "create dialog ready");
  await run(`(() => {
    // Select edge-hk (same entry as map-web) explicitly
    document.querySelector('[data-agent-picker="entry"] .agent-search-select__trigger').click();
    const entryOpt = Array.from(document.querySelectorAll('[data-agent-picker="entry"] .agent-search-select__option'))
      .find((el) => el.textContent.includes('edge-hk') || el.textContent.includes('香港入口'));
    entryOpt.click();
    document.querySelector('#map-listen-port').value = '8443';
    document.querySelector('#wizard-next').click();
  })()`);
  assert.equal(await run("document.querySelector('input[name=\"entry_agent_id\"]').value"), "edge-hk");
  // Step 1 MUST advance to Step 2 because existing port-8443 mapping uses SNI
  await until(() => run("!document.querySelector('#wizard-step-2').hidden"), "step 1 should advance to step 2 on SNI-occupied TCP port");

  // Select exit node (home) and advance to Step 3
  await run(`(() => {
    document.querySelector('[data-agent-picker="exit"] .agent-search-select__trigger').click();
    const exitOpt = Array.from(document.querySelectorAll('[data-agent-picker="exit"] .agent-search-select__option'))
      .find((el) => el.textContent.includes('home') || el.textContent.includes('家庭出口'));
    exitOpt.click();
    document.querySelector('#wizard-next').click();
  })()`);
  assert.equal(await run("document.querySelector('input[name=\"exit_agent_id\"]').value"), "home");
  await until(() => run("!document.querySelector('#wizard-step-3').hidden"), "step 2 should advance to step 3");

  // Fill backend but leave SNI empty -> submit blocked at Step 3 with SNI field marked invalid
  await run(`(() => {
    document.querySelector('#map-backend-host').value = '10.0.0.20';
    document.querySelector('#map-backend-port').value = '8443';
    document.querySelector('#form-submit').click();
  })()`);
  assert.equal(await run("!document.querySelector('#wizard-step-3').hidden"), true, "empty SNI conflict should stay on Step 3");
  assert.equal(await run("document.querySelector('#map-sni-hosts').getAttribute('aria-invalid')"), "true");
  assert.equal(await run("window.__submitted.length"), 0);

  // Overlapping SNI host (web.example.com) -> blocked at Step 3
  await run(`(() => {
    document.querySelector('#map-sni-hosts').value = 'web.example.com';
    document.querySelector('#form-submit').click();
  })()`);
  assert.equal(await run("document.querySelector('#map-sni-hosts').getAttribute('aria-invalid')"), "true");
  assert.equal(await run("window.__submitted.length"), 0);

  // Simulate host capability rejection (HTTP 400 with l4.rule.acl.v1) when submitting a disjoint SNI host
  await run(`(() => {
    window.__nextPostError = {
      status: 400,
      message: 'host runtime rejected the request: host rejected the l4.rule operation: plugin host resource request is invalid: target agent does not support l4.rule.acl.v1',
    };
    document.querySelector('#map-sni-hosts').value = 'api.example.com';
    document.querySelector('#form-submit').click();
  })()`);
  await until(() => run("!document.querySelector('#wizard-error').hidden"), "capability rejection error shown");
  const capErr = await run("document.querySelector('#wizard-error').textContent.trim()");
  assert.match(capErr, /l4\.rule\.acl\.v1|节点版本暂不支持/);
  assert.doesNotMatch(capErr, /宿主反向通道暂时不可用/);

  // Now submit cleanly without injected error -> succeeds with disjoint SNI host
  await run("document.querySelector('#form-submit').click()");
  await until(() => run("!document.querySelector('#mapping-dialog').open"), "disjoint SNI mapping submitted");
  const lastSubmitted = await run("window.__submitted[window.__submitted.length - 1].body");
  assert.deepEqual(lastSubmitted.sni_hosts, ["api.example.com"]);

  // 2. Edit existing TCP+SNI mapping (map-web) and convert to UDP -> must not deadlock on disabled SNI fields
  await run("document.querySelectorAll('#map-list .map-card')[0].querySelector('.map-actions button').click()");
  await until(() => run("document.querySelector('#mapping-dialog').open && !document.querySelector('#wizard-next').disabled"), "edit dialog ready");
  await run(`(() => {
    const proto = document.querySelector('#map-protocol');
    proto.value = 'udp';
    proto.dispatchEvent(new Event('change', { bubbles: true }));
    document.querySelector('#wizard-steps [data-step-jump="3"]').click();
  })()`);
  await until(() => run("!document.querySelector('#wizard-step-3').hidden"), "jumped to step 3");
  assert.equal(await run("document.querySelector('#map-sni-hosts').disabled"), true, "SNI input must be disabled for UDP");
  await run("document.querySelector('#form-submit').click()");
  await until(() => run("!document.querySelector('#mapping-dialog').open"), "TCP+SNI -> UDP edit submitted without deadlock");
  const udpSubmitted = await run("window.__submitted[window.__submitted.length - 1].body");
  assert.equal(udpSubmitted.protocol, "udp");
  assert.equal(udpSubmitted.sni_hosts, undefined, "UDP payload must omit sni_hosts");
  assert.equal(udpSubmitted.sni_default, undefined, "UDP payload must omit sni_default");

  // 3. Top-bar Refresh button recovers workspace after initial load failure
  await page.send("Page.addScriptToEvaluateOnNewDocument", {
    source: `(() => {
      const origFetch = window.fetch;
      let failOnce = true;
      window.fetch = async (url, opts) => {
        if (failOnce && String(url).endsWith('api/mappings') && (!opts || !opts.method || opts.method === 'GET')) {
          failOnce = false;
          return new Response(JSON.stringify({ error: 'mapping state store is unavailable' }), {
            status: 503,
            headers: { 'Content-Type': 'application/json' },
          });
        }
        return origFetch(url, opts);
      };
    })()`,
  });
  await page.send("Page.navigate", { url: preview.url });
  await until(() => run("Boolean(document.querySelector('#map-unavailable')) && !document.querySelector('#map-unavailable').hidden && document.querySelector('#map-workspace').hidden"), "initial load error visible");
  await run("document.querySelector('#refresh-btn').click()");
  await until(() => run("document.querySelector('#map-unavailable')?.hidden === true && document.querySelector('#map-workspace')?.hidden === false && document.querySelectorAll('#map-list .map-card').length === 2"), "refresh button restored workspace");

  // 4. Unknown (timed-out) channel must not falsely claim "unsupported by node", and 504 probe shows timeout copy
  await page.send("Page.addScriptToEvaluateOnNewDocument", {
    source: `(() => {
      const origFetch = window.fetch;
      window.fetch = async (url, opts) => {
        const path = String(url);
        if (path.endsWith('api/mappings') && (!opts || !opts.method || opts.method === 'GET')) {
          return new Response(JSON.stringify({
            access: { can_write: true },
            mappings: [{
              id: 'timeout-map',
              name: 'timeout-svc',
              entry_agent_id: 'edge-hk',
              exit_agent_id: 'home-nas',
              protocol: 'tcp',
              listen_host: '0.0.0.0',
              listen_port: 58766,
              backend_host: '127.0.0.1',
              backend_port: 8765,
              enabled: true,
              channel_state: 'unknown',
              last_error: 'timeout: context deadline exceeded',
            }],
          }), { status: 200, headers: { 'Content-Type': 'application/json' } });
        }
        if (path.includes('/probe') && opts && opts.method === 'POST') {
          return new Response(JSON.stringify({ error: 'host operation timed out' }), {
            status: 504,
            headers: { 'Content-Type': 'application/json' },
          });
        }
        return origFetch(url, opts);
      };
    })()`,
  });
  await page.send("Page.navigate", { url: preview.url });
  await until(() => run("document.querySelectorAll('#map-list .map-card').length === 1"), "timeout mapping card rendered");
  const telText = await run("document.querySelector('#map-list .map-card .map-telemetry').textContent");
  assert.match(telText, /状态查询失败|Status unavailable/);
  assert.doesNotMatch(telText, /当前节点暂不支持|Unsupported by node/);
  const kpiConnsSub = await run("document.querySelector('#kpi-conns-sub').textContent");
  assert.match(kpiConnsSub, /超时|暂不可用|Channel status unavailable/);
  assert.doesNotMatch(kpiConnsSub, /节点版本暂不支持|Metrics unavailable on current node/);
  await run("Array.from(document.querySelectorAll('#map-list .map-card .map-actions button')).find(b => /检测|Probe/.test(b.textContent)).click()");
  await until(() => run("Boolean(document.querySelector('#map-toasts .ui-toast')) && /超时|timed out/i.test(document.querySelector('#map-toasts .ui-toast').textContent)"), "504 probe toast reports timeout");
});
