import { strict as assert } from "node:assert";
import { test } from "node:test";
import { loadPlugins, openScene, settle, waitFor, withBrowser } from "../../../../testing/ui/audit-runtime.mjs";

const plugin = (await loadPlugins()).find((item) => item.id === "accelerator-sources");

test("convert commands, recover catalog pages and prepare exactly one validated pack on slow links", { timeout: 90000 }, async () => {
  await withBrowser(async (browser) => {
    const { driver, page, close } = await openScene(browser, plugin, "usage");
    const read = (selector, prop = "textContent") => page.evaluate(`document.querySelector(${JSON.stringify(selector)})[${JSON.stringify(prop)}]`);
    const search = async (value) => {
      await driver.fill("#query", value);
      await driver.submit("#search-form");
    };
    const pack = () => driver.submit("#offline-form");
    const waitText = (selector, text) => waitFor(page,
      `document.querySelector(${JSON.stringify(selector)}).textContent.includes(${JSON.stringify(text)})`,
      selector + " " + text, 7500);
    try {
      for (const [command, expected] of [
        ["git clone --depth 2 -b stable github.com/cli/cli", /git clone --depth 2 -b stable .*\/github.com\/cli\/cli\.git/],
        ["pip install 'requests>=2.0'", /pip install "requests>=2\.0" -i /],
        ["huggingface.co/spaces/demo/project", /huggingface.co hf download --repo-type space demo\/project/],
        ["podman pull --platform=linux/arm64 nginx:RC", /podman pull --platform[= ]linux\/arm64 .*nginx:RC/],
      ]) {
        await driver.fill("#convert-input", command);
        await driver.waitFor("#convert-snippet");
        assert.match(await read("#convert-result"), expected, command);
      }
      await driver.fill("#convert-input", "https://github.com/cli/cli/releases/download/v1/app?secret=sample");
      await driver.click("#convert-copy");
      await settle(page);
      assert.equal(await page.evaluate("JSON.stringify(localStorage).includes('secret=sample')"), false);

      await page.evaluate(`(() => {
        const clipboardData = new DataTransfer();
        clipboardData.setData("text/plain", "nginx:RC\\n\\nunsupported text\\ngithub.com/cli/cli");
        document.querySelector("#convert-input").dispatchEvent(new ClipboardEvent("paste", { clipboardData, cancelable: true }));
      })()`);
      await driver.waitFor("#batch-skipped-badge");
      assert.match(await read("#batch-skipped-note"), /第 3 行/);
      await driver.click("#batch-skipped-badge");
      assert.equal(await page.evaluate("document.activeElement.value.slice(document.activeElement.selectionStart,document.activeElement.selectionEnd)"), "unsupported text");
      await driver.fill("#batch-input", "nginx:stable\n".repeat(200));
      await driver.fill("#batch-input", "redis:latest");
      await waitText("#batch-result", "redis:latest");
      assert.doesNotMatch(await read("#batch-result"), /nginx/);

      await driver.click("#view-mirrors");
      // Intentionally ignore signal cancellation in the transport. Even these
      // late responses must never replace the latest search or a changed pack.
      await page.evaluate(`(() => {
        const originFetch = window.fetch.bind(window);
        window.requests = [];
        window.fetch = async (url, options = {}) => {
          const { pathname, searchParams } = new URL(url, location.href);
          if (!["/api/search", "/api/tags", "/api/offline/prepare"].includes(pathname)) return originFetch(url, options);
          const row = { pathname, signal: options.signal, body: JSON.parse(options.body || "null") };
          requests.push(row);
          const hold = () => new Promise((resolve) => { row.release = resolve; });
          const query = searchParams.get("q") || searchParams.get("image");
          const pageNumber = searchParams.get("page");
          if (pathname === "/api/offline/prepare") {
            await hold();
            return Response.json({ validated: true, download_url: "/api/offline/" + "a".repeat(48),
              expires_at: "2024-05-16T00:01:00Z", platforms: ["linux/arm64"], layer_bytes: 32768 },
              { headers: { Date: "Thu, 16 May 2024 00:00:00 GMT" } });
          }
          if (query === "slow" || query === "stale") await hold();
          if (pathname === "/api/search") return Response.json({ count: 12, next: pageNumber === "1" ? "page=2" : null,
            results: [{ repo_name: query + pageNumber, is_official: true, pull_count: 13 }] });
          return Response.json({ count: 40, next: pageNumber === "1" ? "page=2" : null,
            results: [{ name: "RC" + pageNumber, full_size: 1000, images: [{ architecture: "arm64" }] }] });
        };
      })()`);
      await search("stale");
      await driver.submit("#search-form");
      assert.equal(await page.evaluate("requests.length"), 1);
      await search("nginx");
      await waitText("#results", "nginx1");
      assert.equal(await page.evaluate("requests[0].signal.aborted"), true);
      await page.evaluate("requests[0].release()");
      await settle(page);
      assert.doesNotMatch(await read("#results"), /stale/);
      await driver.click("#results-more");
      await waitText("#results", "nginx2");
      await driver.click("#results-prev");
      await waitText("#results", "nginx1");
      assert.equal(await page.evaluate("requests.length"), 3, "return to cached page");
      await driver.click("#results .result-card");
      await waitText("#tag-results", "RC1");
      await driver.click("#tags-more");
      await waitText("#tag-results", "RC2");
      await driver.click("#tag-results .tag-chip");
      assert.equal(await read("#images", "value"), "nginx1:RC2");
      await waitText("#sr-status", "已加入 nginx1:RC2");
      assert.equal(await read("#toast", "hidden"), true, "a selection should not cover the next tag");
      assert.equal(await read("#tag-results .tag-chip", "ariaPressed"), "true");
      await driver.click("#pack-jump");
      assert.equal(await page.evaluate("document.activeElement.id"), "offline-heading");
      await driver.click("#tag-results .tag-chip");
      assert.equal(await read("#images", "value"), "");
      await waitText("#sr-status", "已移出 nginx1:RC2");
      assert.equal(await read("#toast", "hidden"), true);
      await driver.click("#tags-back");
      await driver.waitFor("#results .result-card");
      assert.equal(await page.evaluate("requests.length"), 5);
      await search("slow");
      await waitText("#results", "仍在等待");
      await driver.click("#stop-load");
      assert.equal(await page.evaluate("requests.at(-1).signal.aborted"), true);
      await page.evaluate("requests.at(-1).release()");
      await settle(page);
      assert.equal(await read("#search-button", "disabled"), false);
      assert.doesNotMatch(await read("#results"), /slow1/);
      await driver.fill("#images", "nginx\ndocker.io/library/nginx:latest\nnginx:RC\nnginx:rc");
      await pack();
      await driver.waitFor("#pack-error");
      await driver.click("#pack-summary button");
      assert.equal(await read("#images", "value"), "nginx\nnginx:RC\nnginx:rc");
      await driver.fill("#platform", "linux/arm64");
      await pack();
      await pack();
      await waitText("#download", "正在等待");
      assert.equal(await page.evaluate("requests.filter(r=>r.body).length"), 1);
      assert.deepEqual(await page.evaluate("requests.at(-1).body"), {
        images: ["nginx", "nginx:RC", "nginx:rc"], validate: true,
        strict_platform: true, platform: "linux/arm64", compressed_layers: true,
      });
      await driver.click("#pack-cancel");
      await page.evaluate("requests.at(-1).release()");
      await settle(page);
      assert.equal(await read("#download"), "");
      assert.equal(await read("#images", "value"), "nginx\nnginx:RC\nnginx:rc");
      await pack();
      await driver.click("#pack-edit");
      await driver.fill("#images", "alpine:3");
      assert.equal(await page.evaluate("requests.at(-1).signal.aborted"), true);
      await page.evaluate("requests.at(-1).release()");
      await settle(page);
      assert.equal(await read("#download"), "");
      await pack();
      await page.evaluate("requests.at(-1).release()");
      await driver.waitFor("#download a[href]");
      assert.equal(await read("#pack-submit", "hidden"), true);
      assert.match(await read(".download-expiry"), /(?:1:00|0:5\d)/, "uses server time even if the user's clock is far ahead");
      await driver.click("#locale-toggle");
      assert.match(await read(".download-expiry"), /Expires in (?:1:00|0:5\d)/);
      await driver.click("#locale-toggle");
      await pack();
      assert.equal(await page.evaluate("requests.filter(r=>r.body).length"), 3);
      await page.evaluate(`(() => {
        const now = performance.now();
        performance.now = () => now + 61000;
        document.querySelector("#download a").click();
        delete performance.now;
      })()`);
      assert.equal(await read("#download a", "ariaDisabled"), "true", "prevent expired clicks before the next timer tick");
      assert.match(await read(".download-expiry"), /已过期/);
      await driver.click("#compressed-layers");
      assert.equal(await read("#download"), "");
      await driver.waitFor("#pack-submit");
      await driver.click("#locale-toggle");
      for (const width of [280, 320, 390, 768, 1440]) {
        await page.send("Emulation.setDeviceMetricsOverride", { width, height: 900, deviceScaleFactor: 1, mobile: false });
        await driver.click("#view-mirrors");
        assert.equal(await page.evaluate("document.documentElement.scrollWidth <= innerWidth + 1"), true, width + "/images");
        assert.equal(await page.evaluate("document.querySelector('#pack-edit').offsetTop === document.querySelector('#pack-clear').offsetTop"), true, width + "/group pack actions");
        await driver.click("#view-usage");
        await driver.click("#mode-single");
        for (const ecosystem of ["docker", "github", "hf", "npm", "pypi", "goproxy", "cargo", "all"]) {
          await driver.click(`[data-cap-tab="${ecosystem}"]`);
          assert.equal(await page.evaluate("document.documentElement.scrollWidth <= innerWidth + 1"), true, width + "/" + ecosystem);
        }
      }
    } finally {
      await close();
    }
  });
});
