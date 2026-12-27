// DoH configuration, online DNS diagnostics & setup guide page.
// The address is derived from the preview origin; /resolve and /dns-query are
// served deterministically by the preview fixture.
import { createServer } from "node:http";
import { readFile } from "node:fs/promises";
import { dirname, join, normalize, resolve, sep } from "node:path";
import { fileURLToPath } from "node:url";

const moduleRoot = resolve(dirname(fileURLToPath(import.meta.url)), "../../../..");
const types = {
  ".html": "text/html; charset=utf-8",
  ".js": "text/javascript; charset=utf-8",
  ".css": "text/css; charset=utf-8",
};

const FIXTURE_RECORDS = {
  "example.com:A": {
    Status: 0,
    TC: false,
    RD: true,
    RA: true,
    AD: true,
    CD: false,
    Question: [{ name: "example.com.", type: 1 }],
    Answer: [
      { name: "example.com.", type: 1, TTL: 300, data: "93.184.216.34" },
    ],
  },
  "example.com:AAAA": {
    Status: 0,
    TC: false,
    RD: true,
    RA: true,
    AD: true,
    CD: false,
    Question: [{ name: "example.com.", type: 28 }],
    Answer: [{ name: "example.com.", type: 28, TTL: 300, data: "2001:db8:1234:5678::1" }],
  },
  "dns.google:AAAA": {
    Status: 0,
    TC: false,
    RD: true,
    RA: true,
    AD: true,
    CD: false,
    Question: [{ name: "dns.google.", type: 28 }],
    Answer: [
      { name: "dns.google.", type: 28, TTL: 600, data: "2001:4860:4860::8888" },
      { name: "dns.google.", type: 28, TTL: 600, data: "2001:4860:4860::8844" },
    ],
  },
};

// Minimal valid DNS wire response for example.com IN A (93.184.216.34, TTL 300).
const SAMPLE_WIRE_RESPONSE = Buffer.from([
  0x00, 0x00, 0x81, 0x80, 0x00, 0x01, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00,
  0x07, 0x65, 0x78, 0x61, 0x6d, 0x70, 0x6c, 0x65, 0x03, 0x63, 0x6f, 0x6d, 0x00,
  0x00, 0x01, 0x00, 0x01,
  0xc0, 0x0c, 0x00, 0x01, 0x00, 0x01, 0x00, 0x00, 0x01, 0x2c, 0x00, 0x04,
  93, 184, 216, 34,
]);

export const id = "doh";

export const scenes = [
  {
    name: "endpoint",
    title: "解析地址与诊断台",
    run: async (ui) => {
      await ui.waitFor("#doh-url");
      await ui.waitFor("#copy-doh-url");
      await ui.waitFor("#theme-toggle");
      await ui.waitFor("#diag-domain");
      await ui.waitFor(".doh-platform-tabs");
      await ui.waitFor(".doh-help > summary");
    },
  },
  {
    name: "diagnose",
    title: "在线 DNS 诊断结果",
    run: async (ui) => {
      await ui.waitFor("#diag-self-test");
      await ui.click("#diag-self-test");
      await ui.click("#diag-submit");
      await ui.waitFor("#diag-self-test-result [data-state=success]");
      await ui.waitFor("#diag-results:not([hidden])");
      await ui.waitFor("#diag-tbody tr");
    },
  },
  {
    name: "dual-stack",
    title: "同时查询 IPv4 与 IPv6",
    run: async (ui) => {
      await ui.fill("#diag-type", "A+AAAA");
      await ui.submit("#diag-form");
      await ui.waitFor("#diag-tbody tr:nth-child(2)");
      await ui.waitFor("#diag-copy-all:not([hidden])");
    },
  },
  {
    name: "guides",
    title: "多平台配置向导",
    run: async (ui) => {
      await ui.waitFor("#tab-android");
      await ui.click("#tab-android");
      await ui.waitFor("#panel-android:not([hidden])");
    },
  },
];

export async function startPreview({ root = moduleRoot } = {}) {
  const base = join(root, "plugins/doh/static");
  const server = createServer(async (request, response) => {
    try {
      const url = new URL(request.url, "http://127.0.0.1");
      if (url.pathname === "/favicon.ico") {
        response.writeHead(204);
        return response.end();
      }
      if (url.pathname === "/resolve") {
        const name = (url.searchParams.get("name") || "example.com").toLowerCase().replace(/\.$/, "");
        const type = (url.searchParams.get("type") || "A").toUpperCase();
        const key = `${name}:${type}`;
        const payload = FIXTURE_RECORDS[key] || {
          Status: 0,
          TC: false,
          RD: true,
          RA: true,
          AD: false,
          CD: false,
          Question: [{ name: `${name}.`, type: 1 }],
          Answer: [{ name: `${name}.`, type: 1, TTL: 300, data: "93.184.216.34" }],
        };
        response.writeHead(200, {
          "Content-Type": "application/dns-json; charset=utf-8",
          "Cache-Control": "max-age=300",
        });
        return response.end(JSON.stringify(payload));
      }
      if (url.pathname === "/dns-query") {
        response.writeHead(200, {
          "Content-Type": "application/dns-message",
          "Cache-Control": "max-age=300",
        });
        return response.end(SAMPLE_WIRE_RESPONSE);
      }
      const relative = url.pathname === "/" ? "index.html" : decodeURIComponent(url.pathname.slice(1));
      const file = normalize(join(base, relative));
      if (!file.startsWith(base + sep) && file !== base) {
        response.writeHead(403, { "Content-Type": "text/plain; charset=utf-8" });
        return response.end("forbidden\n");
      }
      const body = await readFile(file).catch(() => null);
      if (!body) {
        response.writeHead(404, { "Content-Type": "text/plain; charset=utf-8" });
        return response.end("404 page not found\n");
      }
      const extension = file.slice(file.lastIndexOf("."));
      response.writeHead(200, {
        "Content-Type": types[extension] || "application/octet-stream",
        "Cache-Control": "no-store",
      });
      response.end(body);
    } catch (error) {
      response.writeHead(500, { "Content-Type": "text/plain; charset=utf-8" });
      response.end(error.message);
    }
  });
  await new Promise((resolveListen) => server.listen(0, "127.0.0.1", resolveListen));
  return {
    url: `http://127.0.0.1:${server.address().port}/`,
    close: async () => {
      server.closeAllConnections?.();
      await new Promise((resolveClose) => server.close(resolveClose));
    },
  };
}
