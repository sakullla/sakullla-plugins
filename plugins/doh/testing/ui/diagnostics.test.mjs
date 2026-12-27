import { strict as assert } from "node:assert";
import { test } from "node:test";
import { loadPlugins, openScene, pressKey, settle, waitFor, withBrowser } from "../../../../testing/ui/audit-runtime.mjs";

const plugin = (await loadPlugins()).find((item) => item.id === "doh");

test("connection probes, DNS results and recovery on slow links", { timeout: 60000 }, async () => {
  await withBrowser(async (browser) => {
    const { driver, page, close } = await openScene(browser, plugin, "endpoint");
    const read = (selector) => page.evaluate(`document.querySelector(${JSON.stringify(selector)}).textContent.trim()`);
    const lookup = async (name, type = "A") => {
      await driver.fill("#diag-domain", name);
      await driver.fill("#diag-type", type);
      await driver.submit("#diag-form");
    };
    const loaded = () => driver.waitFor("#diag-results:not([hidden])");
    try {
      await driver.click("#preview-https-btn");
      assert.match(await read("#doh-url"), /^https:/);
      assert.match(await read("#http-message"), /HTTP 连接/);
      await lookup("dns.google", "AAAA");
      await loaded();
      assert.match(await read("#diag-tbody"), /2001:4860:4860::8844/);
      assert.equal(await read("#diag-raw-pre"), "");
      await driver.click("#diag-raw-details summary");
      await waitFor(page, "document.querySelector('#diag-raw-pre').textContent.includes('Question')", "raw response");
      await driver.click("#diag-copy-all");
      await page.evaluate(`(() => {
        const original = window.fetch;
        window.requests = [];
        window.probe = "held";
        window.fetch = async (url, options) => {
          const target = new URL(url);
          const name = target.searchParams.get("name");
          requests.push({url,signal:options.signal});
          if (target.pathname.endsWith("/dns-query")) {
            if (probe === "held") await new Promise((resolve) => { window.releaseWire = resolve; });
            if (probe === "invalid") return new Response(new Uint8Array(12), {headers: {"Content-Type":"application/dns-message"}});
            if (probe === "stall") return new Promise((resolve, reject) => {
              options.signal.addEventListener("abort", () => reject(options.signal.reason), {once:true});
            });
          }
          if (!name || name === "example.com") return original(url, options);
          if (name === "offline.example") throw new TypeError("offline");
          const type = ({ A: 1, AAAA: 28, PTR: 12 })[target.searchParams.get("type")] || 1;
          const record = { name: name + ".", type, TTL: 60, data: type === 28 ? "2001:db8::20" : type === 12 ? "router.example." : "192.0.2.20" };
          if (name === "dual.example" && type === 28 && !window.releaseV6) {
            await new Promise((resolve) => { window.releaseV6 = resolve; });
            return new Response("", { status: 504 });
          }
          const payload = { Status: 0, Question: [{name:name + ".", type}], Answer:[record] };
          if (name === "stale.example") await new Promise((resolve) => { window.releaseStale = resolve; });
          if (name === "slow.example") await new Promise((resolve) => { window.releaseSlow = resolve; });
          if (name === "recover.example" && type === 1 && !window.servfail) {
            window.servfail = true;
            payload.Status = 2;
            delete payload.Answer;
          }
          if (name === "empty.example") delete payload.Answer;
          if (name === "missing.example") { payload.Status = 3; delete payload.Answer; payload.Authority = [record]; }
          if (name === "many.example") payload.Answer = Array.from({length:57},(_,i)=>({...record,data:"192.0.2."+i}));
          if (name === "wrong.example") payload.Question[0].name = "bad.example.";
          if (name === "broken.example") payload.Status = 2;
          if (name === "large.example") return new Response("x".repeat(1048577),{headers:{"Content-Type":"application/dns-json"}});
          return Response.json(payload);
        };
      })()`);
      await driver.click("#diag-self-test");
      await driver.waitFor("#diag-self-test-result [data-state=success]");
      assert.equal(await page.evaluate("requests.length"), 2);
      assert.equal(await page.evaluate("requests.every(item=>item.url.startsWith(location.origin + '/'))"), true);
      assert.match(await read("#diag-self-test-result"), /仅测试 HTTP/);
      await page.evaluate("releaseWire()");
      await waitFor(page, "document.querySelectorAll('#diag-self-test-result [data-state=success]').length===2", "both probes");
      assert.match(await read("#diag-tbody"), /2001:4860:4860::8844/);
      await page.evaluate("probe='invalid'");
      await driver.click("#diag-self-test");
      await driver.waitFor("#diag-self-test-result [data-state=error]");
      await waitFor(page, "document.querySelector('#diag-self-test').textContent==='测试连接'", "probe retry ready");
      await page.evaluate("probe='stall'");
      await driver.click("#diag-self-test");
      await driver.click("#diag-self-test");
      assert.equal(await page.evaluate("requests.at(-2).signal.aborted"), true);
      assert.equal(await read("#diag-self-test-result"), "");

      await lookup("stale.example");
      await driver.submit("#diag-form");
      assert.equal(await page.evaluate("requests.filter(item=>item.url.includes('stale.example')).length"), 1);
      await lookup("new.example");
      await loaded();
      assert.equal(await page.evaluate("requests.at(-2).signal.aborted"), true);
      await page.evaluate("releaseStale()");
      await settle(page);
      assert.match(await read("#diag-tbody"), /new\.example/);

      await lookup("slow.example");
      await waitFor(page, "document.querySelector('#diag-status-badge').textContent.includes('等待')", "slow feedback", 6000);
      await page.evaluate("document.querySelector('#diag-domain').focus()");
      await pressKey(page, "Escape");
      await page.evaluate("releaseSlow()");
      await settle(page);
      assert.equal(await page.evaluate("requests.at(-1).signal.aborted && document.querySelector('#diag-results').hidden"), true);
      assert.equal(await page.evaluate("document.querySelector('#diag-domain').value"), "slow.example");
      await lookup("empty.example");
      await driver.waitFor("#diag-empty:not([hidden])");
      assert.match(await read("#diag-empty-title"), /没有此类型/);
      await lookup("missing.example");
      await loaded();
      assert.match(await read("#diag-empty-title"), /不存在/);
      assert.match(await read("#diag-tbody"), /权威段/);
      await lookup("broken.example");
      await loaded();
      assert.match(await read("#diag-empty-title"), /SERVFAIL/);
      for (const [name, message] of [
        ["wrong.example", /匹配/],
        ["offline.example", /连接中断/],
        ["large.example", /过大/],
        ["https://invalid", /请输入域名/],
      ]) {
        await lookup(name);
        await driver.waitFor("#diag-error:not([hidden])");
        assert.match(await read("#diag-error-text"), message);
      }
      await lookup("dual.example", "A+AAAA");
      await loaded();
      assert.match(await read("#diag-tbody"), /192\.0\.2\.20/);
      assert.match(await read("#diag-meta"), /AAAA.*查询/);
      assert.equal(await page.evaluate("document.querySelector('#diag-form').getAttribute('aria-busy')"), "true");
      await page.evaluate("releaseV6()");
      await driver.waitFor("#diag-retry:not([hidden])");
      assert.match(await read("#diag-error-text"), /AAAA.*504/);
      assert.match(await read("#diag-retry"), /AAAA/);
      await driver.click("#diag-retry");
      await waitFor(page, "document.querySelector('#diag-tbody').rows.length===2", "dual-stack recovery");
      assert.match(await read("#diag-tbody"), /2001:db8::20/);
      assert.deepEqual(await page.evaluate("requests.filter(x=>x.url.includes('dual.example')).map(x=>new URL(x.url).searchParams.get('type'))"), ["A","AAAA","AAAA"]);
      await driver.click("#diag-raw-details summary");
      await waitFor(page, "document.querySelector('#diag-raw-pre').textContent.includes('AAAA')", "both raw replies");
      assert.equal(await page.evaluate("JSON.parse(document.querySelector('#diag-raw-pre').textContent).AAAA.Question[0].type"), 28);
      await lookup("recover.example", "A+AAAA");
      await driver.waitFor("#diag-retry:not([hidden])");
      assert.match(await read("#diag-error-text"), /SERVFAIL/);
      await driver.click("#diag-retry");
      await waitFor(page, "document.querySelector('#diag-tbody').rows.length===2", "retry only SERVFAIL family");
      assert.deepEqual(await page.evaluate("requests.filter(x=>x.url.includes('recover.example')).map(x=>new URL(x.url).searchParams.get('type'))"), ["A","AAAA","A"]);
      for (const [ip, reverse] of [
        ["192.0.2.35", "35.2.0.192.in-addr.arpa"],
        ["[2001:db8::1]", "1." + "0.".repeat(23) + "8.b.d.0.1.0.0.2.ip6.arpa"],
        ["35.2.0.192.in-addr.arpa.", "35.2.0.192.in-addr.arpa"],
      ]) {
        await lookup(ip, "PTR");
        await loaded();
        assert.match(await read("#diag-tbody"), /router\.example/);
        assert.equal(await page.evaluate("new URL(requests.at(-1).url).searchParams.get('name')"), reverse);
      }
      const beforeBad = await page.evaluate("requests.length");
      for (const bad of ["fe80::1%zone", "127.0.0.999", "01.2.3.4", "[::1]:443"]) {
        await lookup(bad, "PTR");
        await driver.waitFor("#diag-error:not([hidden])");
        assert.match(await read("#diag-error-text"), /IPv6/);
      }
      assert.equal(await page.evaluate("requests.length"), beforeBad);
      await lookup("many.example");
      await loaded();
      assert.equal(await page.evaluate("document.querySelector('#diag-tbody').rows.length"), 25);
      await driver.click("#diag-next");
      await driver.click("#diag-next");
      assert.equal(await page.evaluate("document.querySelector('#diag-tbody').rows.length"), 7);
      assert.match(await read("#diag-tbody"), /192\.0\.2\.56/);
      assert.equal(await page.evaluate("document.querySelectorAll('#diag-recent button').length<=4"), true);
      await driver.click("#diag-forget");
      assert.equal(await read("#diag-recent"), "");
      assert.equal(await page.evaluate("JSON.stringify(localStorage).includes('many.example')"), false);
      await driver.click("#locale-toggle");
      assert.match(await read("#diag-meta"), /57 answers/);
      assert.match(await read("#http-message"), /preview/i);
      for (const width of [280, 320, 390, 768, 1440]) {
        await page.send("Emulation.setDeviceMetricsOverride", { width, height: 900, deviceScaleFactor: 1, mobile: false });
        for (const platform of ["apple", "windows", "browsers", "android", "cli"]) {
          await driver.click("#tab-" + platform);
          assert.equal(await page.evaluate("document.documentElement.scrollWidth <= innerWidth + 1"), true, width + "/" + platform);
        }
      }
    } finally {
      await close();
    }
  });
});
