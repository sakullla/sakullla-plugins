// Accelerator-sources scenes and the deterministic catalog/offline preview.
// The shared runner owns the browser, viewport, and gallery.
import { createServer } from "node:http";
import { readFile } from "node:fs/promises";
import { extname, join, normalize, sep, dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { setTimeout as delay } from "node:timers/promises";

const moduleRoot = resolve(dirname(fileURLToPath(import.meta.url)), "../../../..");
const types = { ".html": "text/html; charset=utf-8", ".js": "text/javascript; charset=utf-8", ".css": "text/css; charset=utf-8", ".svg": "image/svg+xml" };
const day = 24 * 3600 * 1000;
const stamp = (daysAgo) => new Date(Date.UTC(2026, 9, 17) - daysAgo * day).toISOString();

const repositories = [
  { repo_name: "nginx", short_description: "Official build of Nginx.", star_count: 21034, pull_count: 12_400_000_000, is_official: true },
  { repo_name: "nginxinc/nginx-unprivileged", short_description: "Unprivileged NGINX Dockerfiles", star_count: 186, pull_count: 1_020_000_000, is_official: false },
  { repo_name: "bitnami/nginx", short_description: "Bitnami container image for NGINX", star_count: 197, pull_count: 640_000_000, is_official: false },
  { repo_name: "nginx/nginx-ingress", short_description: "NGINX and NGINX Plus Ingress Controllers for Kubernetes", star_count: 98, pull_count: 1_000_000_000, is_official: false },
  { repo_name: "nginx/unit", short_description: "This repository is retired, use the Docker official images.", star_count: 64, pull_count: 18_000_000, is_official: false },
  { repo_name: "linuxserver/nginx", short_description: "An Nginx container, brought to you by LinuxServer.io.", star_count: 212, pull_count: 96_000_000, is_official: false },
  { repo_name: "redis", short_description: "Redis is the world's fastest data platform for caching, vector search, and NoSQL databases.", star_count: 13140, pull_count: 8_100_000_000, is_official: true },
  { repo_name: "alpine", short_description: "A minimal Docker image based on Alpine Linux with a complete package index and only 5 MB in size!", star_count: 11380, pull_count: 9_300_000_000, is_official: true },
];

const mockSources = {
  allow_auth_passthrough: false,
  registries: [
    { id: "docker.io", name: "docker.io" },
    { id: "ghcr.io", name: "ghcr.io" },
    { id: "gcr.io", name: "gcr.io" },
    { id: "quay.io", name: "quay.io" },
    { id: "registry.k8s.io", name: "registry.k8s.io" },
    { id: "mcr.microsoft.com", name: "mcr.microsoft.com" },
    { id: "nvcr.io", name: "nvcr.io" },
    { id: "lscr.io", name: "lscr.io" },
    { id: "public.ecr.aws", name: "public.ecr.aws" },
    { id: "registry.gitlab.com", name: "registry.gitlab.com" },
  ],
  ecosystems: [
    { id: "docker", label: "Docker", kind: "registry", hosts: ["docker.io", "ghcr.io", "gcr.io", "quay.io", "registry.k8s.io", "mcr.microsoft.com", "nvcr.io", "lscr.io", "public.ecr.aws", "registry.gitlab.com"] },
    { id: "github", label: "GitHub", kind: "proxy", prefixes: ["/github/", "/github.com/"], hosts: ["github.com", "api.github.com", "codeload.github.com", "raw.githubusercontent.com", "gist.github.com", "gist.githubusercontent.com", "objects.githubusercontent.com", "release-assets.githubusercontent.com", "github.githubassets.com"] },
    { id: "huggingface", label: "Hugging Face", kind: "proxy", prefixes: ["/huggingface/", "/huggingface.co/"], hosts: ["huggingface.co"] },
    { id: "npm", label: "npm", kind: "proxy", prefixes: ["/npm/", "/registry.npmjs.org/"], hosts: ["registry.npmjs.org"] },
    { id: "pypi", label: "PyPI", kind: "proxy", prefixes: ["/pypi/", "/pypi.org/", "/files.pythonhosted.org/"], hosts: ["pypi.org", "files.pythonhosted.org"] },
    { id: "goproxy", label: "Go Proxy", kind: "proxy", prefixes: ["/goproxy/", "/proxy.golang.org/", "/sum.golang.org/"], hosts: ["proxy.golang.org", "sum.golang.org"] },
    { id: "cargo", label: "Cargo", kind: "proxy", prefixes: ["/cargo/", "/index.crates.io/", "/static.crates.io/"], hosts: ["index.crates.io", "static.crates.io"] },
  ],
  probe_targets: ["docker", "github", "huggingface", "npm", "pypi", "goproxy", "cargo"],
};

const mockProbe = {
  checked_at: "2026-10-17T00:00:00Z",
  cached: false,
  results: [
    { id: "docker", label: "Docker", ok: true, status_code: 401, latency_ms: 82 },
    { id: "github", label: "GitHub", ok: true, status_code: 200, latency_ms: 118 },
    { id: "huggingface", label: "Hugging Face", ok: true, status_code: 200, latency_ms: 215 },
    { id: "npm", label: "npm", ok: true, status_code: 200, latency_ms: 96 },
    { id: "pypi", label: "PyPI", ok: true, status_code: 200, latency_ms: 145 },
    { id: "goproxy", label: "Go Proxy", ok: true, status_code: 200, latency_ms: 340 },
    { id: "cargo", label: "Cargo", ok: true, status_code: 200, latency_ms: 162 },
  ],
};

const tagNames = ["latest", "stable", "mainline", "alpine", "alpine-slim", "1.27", "1.27.3", "1.27.3-alpine", "1.27-alpine", "1.26", "1.26.2", "1.26-alpine", "stable-alpine", "mainline-alpine", "bookworm", "perl", "otel", "1.25", "1.25.5", "1.24"];
const images = [{ architecture: "amd64", os: "linux" }, { architecture: "arm64", os: "linux", variant: "v8" }, { architecture: "arm", os: "linux", variant: "v7" }];

const tagsFor = (page, size) => {
  const all = tagNames.map((name, index) => ({ name, full_size: 18_000_000 + index * 1_350_000, last_updated: stamp(index * 3 + 1), tag_status: "active", images }));
  const start = (page - 1) * size;
  return { count: all.length, next: start + size < all.length ? `page=${page + 1}` : null, previous: null, results: all.slice(start, start + size) };
};

async function startMockServer({ root, port = 0, latency = 0, csp }) {
  const staticRoot = join(root, "plugins/accelerator-sources/web/static");
  const requests = [];
  const held = new Set();
  const plans = new Map();
  const broken = (list) => list.some((item) => /^fail|(^|\/)fail/.test(item));
  const server = createServer(async (request, response) => {
    const url = new URL(request.url, "http://mock.local");
    const path = url.pathname;
    requests.push({ method: request.method, path, query: Object.fromEntries(url.searchParams) });
    const json = (status, body, extraHeaders = {}) => {
      response.writeHead(status, { "Content-Type": "application/json", ...extraHeaders });
      response.end(request.method === "HEAD" ? undefined : JSON.stringify(body));
    };
    try {
      if (path === "/api/sources") {
        return json(200, mockSources);
      }
      if (path === "/api/probe") {
        if (latency) await delay(latency);
        return json(200, mockProbe);
      }
      if (path.startsWith("/api/")) {
        if (latency) await delay(latency);
        const query = url.searchParams.get("q") || url.searchParams.get("image") || "";
        if (query.startsWith("hold")) {
          held.add(response);
          response.on("close", () => held.delete(response));
          return;
        }
        if (query.startsWith("fail") && (path === "/api/search" || path === "/api/tags")) return json(502, { error: "catalog upstream failed" });
      }
      if (path === "/api/search") {
        const term = (url.searchParams.get("q") || "").trim().toLowerCase();
        if (!term) return json(400, { error: "search query is required" });
        const page = Number(url.searchParams.get("page") || 1);
        const size = Number(url.searchParams.get("page_size") || 25);
        const matches = term === "none" ? [] : repositories.filter((item) => item.repo_name.includes(term) || term.length < 3);
        const results = (matches.length ? matches : term === "none" ? [] : repositories).map((item) => ({ ...item, repo_owner: "", is_automated: false }));
        const start = (page - 1) * size;
        return json(200, { count: results.length, next: start + size < results.length ? "next" : null, previous: null, results: results.slice(start, start + size) });
      }
      if (path === "/api/tags") {
        const image = (url.searchParams.get("image") || "").trim();
        if (!image || /[@:]/.test(image)) return json(400, { error: "valid Docker Hub image is required" });
        if (image === "empty/none") return json(200, { count: 0, next: null, results: [] });
        const page = Number(url.searchParams.get("page") || 1);
        const size = Number(url.searchParams.get("page_size") || 25);
        return json(200, tagsFor(page, size));
      }
      if (path === "/api/offline/prepare") {
        if (request.method !== "POST") return json(405, { error: "offline prepare requires POST" });
        let raw = "";
        for await (const chunk of request) raw += chunk;
        const body = JSON.parse(raw || "{}");
        const list = Array.isArray(body.images) ? body.images : [];
        if (list.length === 0 || list.length > 16) return json(400, { error: "offline request requires 1-16 images" });
        if (body.validate && broken(list)) {
          const issues = list.filter((image) => broken([image])).map((image) => ({image, code:"IMAGE_NOT_FOUND", error:"image or tag not found"}));
          return json(404, { ...issues[0], issues });
        }
        const token = (plans.size + 1).toString(16).padStart(48, "0");
        plans.set(token, list);
        return json(200, { validated: Boolean(body.validate), platforms: list.map(() => body.platform || "linux/amd64"), layer_bytes: 104857600, download_url: `/api/offline/${token}`, expires_at: new Date(Date.now() + 5 * 60 * 1000).toISOString() });
      }
      if (path.startsWith("/api/offline")) {
        const token = path.slice("/api/offline/".length);
        const list = path === "/api/offline" ? url.searchParams.getAll("image") : plans.get(token);
        if (!list) return json(404, { error: "download token not found" });
        if (broken(list)) return json(404, { code: "IMAGE_NOT_FOUND", error: "image or tag not found" }, { "X-Accelerator-Error-Code": "IMAGE_NOT_FOUND" });
        if (request.method === "GET" && token) plans.delete(token);
        response.writeHead(200, { "Content-Type": "application/x-tar", "Content-Disposition": 'attachment; filename="images.tar"' });
        return response.end(request.method === "HEAD" ? undefined : Buffer.alloc(1024));
      }
      const relative = path === "/" ? "index.html" : decodeURIComponent(path.slice(1));
      const file = normalize(join(staticRoot, relative));
      if (!file.startsWith(staticRoot + sep)) return json(403, { error: "forbidden" });
      const body = await readFile(file).catch(() => null);
      if (!body) {
        response.writeHead(404, { "Content-Type": "text/plain; charset=utf-8" });
        return response.end("404 page not found\n");
      }
      response.writeHead(200, {
        "Content-Type": types[extname(file)] || "application/octet-stream",
        "Cache-Control": "no-store",
        "Content-Security-Policy": csp,
        "Referrer-Policy": "no-referrer",
        "X-Content-Type-Options": "nosniff",
      });
      response.end(body);
    } catch (error) {
      json(500, { error: error.message });
    }
  });
  await new Promise((resolveListen) => server.listen(port, "127.0.0.1", resolveListen));
  return {
    url: `http://127.0.0.1:${server.address().port}/`,
    requests,
    close: async () => {
      for (const response of held) response.destroy();
      server.closeAllConnections?.();
      await new Promise((resolveClose) => server.close(resolveClose));
    },
  };
}

// TestWebEmbeddedPageAndAssets compares this fixture to the SDK headers
// emitted by the real handler. The preview itself needs only Node.
const previewCSP = "default-src 'self'; script-src 'self'; style-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'";

export const id = "accelerator-sources";

export const scenes = [
  { name: "usage", title: "用法首页", run: async () => {} },
  {
    name: "usage-probe",
    title: "用法 · 上游连通性测速",
    run: async (ui) => {
      await ui.click("#probe-btn");
      await ui.waitFor("#probe-results .accel-probe-chip");
    },
  },
  {
    name: "convert-github",
    title: "链接转换 · GitHub 发行包",
    run: async (ui) => { await ui.fill("#convert-input", "https://github.com/cli/cli/releases/download/v2.62.0/gh_2.62.0_linux_amd64.tar.gz"); },
  },
  {
    name: "convert-repo",
    title: "链接转换 · 仓库克隆",
    run: async (ui) => { await ui.fill("#convert-input", "https://github.com/cli/cli"); },
  },
  {
    name: "convert-docker",
    title: "链接转换 · 镜像引用",
    run: async (ui) => { await ui.fill("#convert-input", "ghcr.io/home-assistant/home-assistant:stable"); },
  },
  {
    name: "convert-unsupported",
    title: "链接转换 · 不支持的域名",
    run: async (ui) => { await ui.fill("#convert-input", "https://example.com/files/archive.zip"); },
  },
  {
    name: "convert-batch",
    title: "链接转换 · 批量模式",
    run: async (ui) => {
      await ui.click("#mode-batch");
      await ui.click("#batch-sample");
      await ui.waitFor("#batch-snippet:not([hidden])");
    },
  },
  { name: "mirrors", title: "镜像工作台", run: async (ui) => { await ui.view("mirrors"); } },
  {
    name: "mirrors-loading",
    title: "镜像 · 搜索加载中",
    settle: false,
    run: async (ui) => {
      await ui.view("mirrors");
      await ui.fill("#query", "hold");
      await ui.submit("#search-form");
      await ui.waitFor("#results .ui-loading");
      await delay(350);
    },
  },
  {
    name: "mirrors-browse",
    title: "镜像 · 搜索结果与标签",
    run: async (ui) => {
      await ui.view("mirrors");
      await ui.fill("#query", "nginx");
      await ui.submit("#search-form");
      await ui.waitFor("#results .result-card");
      await ui.click("#results .result-card");
      await ui.waitFor("#tag-results .tag-chip");
      await ui.click("#tag-results .tag-chip:nth-of-type(1)");
      await ui.click("#tag-results .tag-chip:nth-of-type(4)");
      await ui.evaluate("window.scrollTo(0, 0)");
    },
  },
  {
    name: "mirrors-ready",
    title: "镜像 · 离线包已就绪",
    run: async (ui) => {
      await ui.view("mirrors");
      await ui.fill("#images", "alpine:latest\nlibrary/nginx:stable\nghcr.io/home-assistant/home-assistant:stable");
      await ui.submit("#offline-form");
      await ui.waitFor("#download a");
    },
  },
  {
    name: "mirrors-error",
    title: "镜像 · 上游错误",
    run: async (ui) => {
      await ui.view("mirrors");
      await ui.fill("#query", "fail");
      await ui.submit("#search-form");
      await ui.fill("#images", "alpine:latest\nfail/unknown:1");
      await ui.submit("#offline-form");
      await ui.waitFor("#download .ui-error-state");
    },
  },
];

export async function startPreview({ root = moduleRoot } = {}) {
  const server = await startMockServer({ root, csp: previewCSP });
  return { url: server.url, close: () => server.close() };
}
