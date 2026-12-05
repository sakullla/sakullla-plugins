// Shadowsocks listens, right-side detail drawer, and dataset routing over a fixed node fixture.
// The shared runner owns the browser, viewport, and gallery.
import { createServer } from "node:http";
import { readFile } from "node:fs/promises";
import { dirname, join, normalize, resolve, sep } from "node:path";
import { fileURLToPath } from "node:url";

const moduleRoot = resolve(dirname(fileURLToPath(import.meta.url)), "../../../..");
const types = { ".html": "text/html; charset=utf-8", ".js": "text/javascript; charset=utf-8", ".css": "text/css; charset=utf-8" };

const initialAgents = () => [
  { id: "edge", name: "香港边缘", online: true, status: "online", last_seen_at: "2026-10-17T08:00:00Z", ddns_domain: "ss.example.test" },
  { id: "tokyo", name: "东京核心", online: true, status: "online", last_seen_at: "2026-10-17T07:55:00Z", ddns_domain: "jp.example.test" },
];

const initialExecution = () => ({
  agent_id: "edge",
  online: true,
  ready: true,
  share_host: "ss.example.test",
  share_host_source: "ddns",
  share_host_auto: "ss.example.test",
});

const initialListens = () => [
  {
    id: "listen-8388",
    agent_id: "edge",
    port: 8388,
    protocol: "shadowsocks",
    method: "2022-blake3-aes-128-gcm",
    family: "2022",
    bound: true,
    host_port: "ss.example.test:8388",
    users: [
      {
        id: "acct-alice",
        name: "alice",
        family: "2022",
        method: "2022-blake3-aes-128-gcm",
        enabled: true,
        share_available: true,
        uri: "ss://example@ss.example.test:8388#alice",
        host_port: "ss.example.test:8388",
      },
      {
        id: "acct-bob",
        name: "bob",
        family: "2022",
        method: "2022-blake3-aes-128-gcm",
        enabled: false,
        share_available: false,
        reason: "停用后无法导入",
      },
    ],
  },
  {
    id: "listen-8443",
    agent_id: "edge",
    port: 8443,
    protocol: "anytls",
    family: "anytls",
    certificate_id: 7,
    certificate_domain: "*.example.test",
    bound: true,
    host_port: "ss.example.test:8443",
    users: [
      {
        id: "acct-carol",
        name: "carol",
        family: "anytls",
        enabled: true,
        share_available: true,
        uri: "anytls://secret@ss.example.test:8443/?sni=ss.example.test#carol",
        host_port: "ss.example.test:8443",
      },
    ],
  },
  {
    id: "listen-9443",
    agent_id: "edge",
    port: 9443,
    protocol: "shadowsocks",
    method: "aes-256-gcm",
    family: "classic",
    bound: false,
    host_port: "ss.example.test:9443",
    users: [
      {
        id: "acct-guest",
        name: "guest",
        family: "classic",
        method: "aes-256-gcm",
        enabled: true,
        share_available: false,
        reason: "监听尚未绑定",
      },
    ],
  },
];

const initialRouting = () => ({
  default_action: "direct",
  upstreams: [
    {
      id: "exit-tokyo",
      protocol: "shadowsocks",
      host: "tokyo.example.test",
      port: 443,
      method: "2022-blake3-aes-128-gcm",
      secret_ref: "secret/tokyo",
      secret_version: "v3",
      enabled: true,
      tcp: true,
      udp: true,
    },
    {
      id: "exit-anytls",
      protocol: "anytls",
      host: "sg.example.test",
      port: 8443,
      sni: "sg.example.test",
      secret_ref: "secret/sg",
      secret_version: "v1",
      enabled: true,
      tcp: true,
      udp: false,
    },
  ],
  rules: [
    {
      id: "ai-proxy",
      source_id: "geosite",
      classification: { kind: "domain", name: "category-ai", attributes: [{ name: "!cn", boolean: true }] },
      action: "upstream",
      upstream_id: "exit-tokyo",
    },
    {
      id: "cn-direct",
      source_id: "geoip",
      classification: { kind: "country", name: "cn" },
      action: "direct",
    },
    {
      id: "ads-paused",
      source_id: "geosite",
      classification: { kind: "domain", name: "category-ads-all" },
      action: "reject",
      disabled: true,
    },
  ],
});

const buildRouteStatus = (routing) =>
  (routing.rules || []).map((rule) => {
    if (rule.disabled) {
      return {
        rule_id: rule.id,
        source_id: rule.source_id,
        classification: rule.classification?.name || "",
        action: rule.action,
        exit: "disabled",
        disabled: true,
        failure: "",
        domain_source: "none",
      };
    }
    return {
      rule_id: rule.id,
      source_id: rule.source_id,
      classification: rule.classification?.name || "",
      action: rule.action,
      exit: rule.action === "upstream" ? rule.upstream_id : rule.action,
      domain_source: rule.classification?.kind === "domain" ? "dataset" : "none",
    };
  });

const readJSONBody = async (request) => {
  const chunks = [];
  for await (const chunk of request) chunks.push(chunk);
  if (!chunks.length) return {};
  try {
    return JSON.parse(Buffer.concat(chunks).toString("utf8"));
  } catch {
    return {};
  }
};

export const id = "shadowsocks-server";
export const themeMode = "host";

export const scenes = [
  {
    name: "listens",
    title: "监听与账号",
    run: async (ui) => {
      await ui.waitFor("#listen-list .listen-card");
      await ui.waitFor("#listen-filter");
      await ui.waitFor("#share-host-summary");
      await ui.waitFor("#tab-btn-routing");
    },
  },
  {
    name: "detail",
    title: "监听管理抽屉",
    run: async (ui) => {
      await ui.waitFor("#listen-list .listen-card");
      await ui.click('#listen-list .listen-card[data-id="listen-8388"] .listen-card__manage');
      await ui.waitFor("#listen-detail[open]");
      await ui.waitFor("#detail-users .account");
    },
  },
  {
    name: "routing",
    title: "数据集分流",
    run: async (ui) => {
      await ui.waitFor("#tab-btn-routing");
      await ui.click("#tab-btn-routing");
      await ui.waitFor("#route-rules .route-row");
      await ui.waitFor("#route-default-action");
      await ui.waitFor("#route-rules-table");
    },
  },
];

export async function startPreview({ root = moduleRoot } = {}) {
  const staticRoot = join(root, "plugins/shadowsocks-server/assets/ui");
  const agents = initialAgents();
  const execution = initialExecution();
  let listens = initialListens();
  let routing = initialRouting();

  const server = createServer(async (request, response) => {
    const url = new URL(request.url, "http://127.0.0.1");
    const json = (status, body) => {
      response.writeHead(status, { "Content-Type": "application/json; charset=utf-8", "Cache-Control": "no-store" });
      response.end(JSON.stringify(body));
    };
    try {
      if (url.pathname === "/favicon.ico") {
        response.writeHead(204);
        return response.end();
      }
      if (url.pathname === "/panel-api/agents") return json(200, { agents });
      if (url.pathname === "/panel-api/plugins/shadowsocks-server") return json(200, { instances: [{ targets: ["edge", "tokyo"] }] });
      if (url.pathname === "/api/execution") return json(200, { ready: true, execution, access: { can_read: true, can_write: true } });
      if (url.pathname === "/api/defaults") return json(200, { defaults: { method: "2022-blake3-aes-128-gcm", port: 8389 } });
      if (url.pathname === "/api/public-certificates") return json(200, { ready: true, certificates: [{ id: 7, domain: "*.example.test", enabled: true, material_available: true }] });
      if (url.pathname === "/api/listens" && request.method === "GET") return json(200, { ready: true, listens, access: { can_read: true, can_write: true } });
      if (url.pathname === "/api/routing" && request.method === "GET") {
        return json(200, { ready: true, routing, route_status: buildRouteStatus(routing), remote_sources: [], access: { can_read: true, can_write: true } });
      }
      if (request.method === "POST") {
        const body = await readJSONBody(request);
        if (url.pathname === "/api/routing") {
          routing = {
            ...routing,
            rules: Array.isArray(body.rules) ? body.rules : routing.rules,
            default_action: body.default_action || routing.default_action,
            default_upstream_id: body.default_upstream_id || "",
          };
          return json(200, { ready: true, routing, route_status: buildRouteStatus(routing), access: { can_read: true, can_write: true } });
        }
        if (url.pathname === "/api/upstreams/test") {
          return json(200, { ready: true, test: { reachable: true, rtt_ms: 42 }, access: { can_read: true, can_write: true } });
        }
        const upstreamTestMatch = url.pathname.match(/^\/api\/upstreams\/([^/]+)\/test$/);
        if (upstreamTestMatch) {
          return json(200, { ready: true, test: { reachable: true, rtt_ms: 38 }, access: { can_read: true, can_write: true } });
        }
        const renameMatch = url.pathname.match(/^\/api\/users\/([^/]+)\/rename$/);
        if (renameMatch) {
          const userID = decodeURIComponent(renameMatch[1]);
          const nextName = String(body.name || "").trim();
          if (!nextName) return json(400, { error: "请填写显示名称" });
          let foundListen = null;
          let foundUser = null;
          for (const listen of listens) {
            const user = (listen.users || []).find((item) => item.id === userID);
            if (user) {
              user.name = nextName;
              if (user.uri) user.uri = `${user.uri.split("#")[0]}#${encodeURIComponent(nextName)}`;
              foundListen = listen;
              foundUser = user;
              break;
            }
          }
          if (!foundUser) return json(404, { error: "用户不存在" });
          return json(200, { ready: true, listen: foundListen, user: foundUser, access: { can_read: true, can_write: true } });
        }
        const userActionMatch = url.pathname.match(/^\/api\/users\/([^/]+)\/(enable|disable|rotate|delete)$/);
        if (userActionMatch) {
          const userID = decodeURIComponent(userActionMatch[1]);
          const action = userActionMatch[2];
          for (const listen of listens) {
            const idx = (listen.users || []).findIndex((item) => item.id === userID);
            if (idx >= 0) {
              if (action === "delete") {
                listen.users.splice(idx, 1);
              } else if (action === "enable") {
                listen.users[idx].enabled = true;
                listen.users[idx].share_available = Boolean(listen.bound);
                listen.users[idx].uri ||= `ss://example@${listen.host_port}#${listen.users[idx].name}`;
              } else if (action === "disable") {
                listen.users[idx].enabled = false;
                listen.users[idx].share_available = false;
              }
              return json(200, { ready: true, listen, access: { can_read: true, can_write: true } });
            }
          }
          return json(404, { error: "用户不存在" });
        }
        const listenUpdateMatch = url.pathname.match(/^\/api\/listens\/([^/]+)\/update$/);
        if (listenUpdateMatch) {
          const listenID = decodeURIComponent(listenUpdateMatch[1]);
          const listen = listens.find((item) => item.id === listenID);
          if (!listen) return json(404, { error: "监听不存在" });
          if (body.port) {
            listen.port = Number(body.port);
            listen.host_port = `${execution.share_host}:${listen.port}`;
            (listen.users || []).forEach((user) => {
              user.host_port = listen.host_port;
            });
          }
          if (body.certificate_id) listen.certificate_id = Number(body.certificate_id);
          if (typeof body.padding_scheme === "string") listen.padding_scheme = body.padding_scheme;
          return json(200, { ready: true, listen, access: { can_read: true, can_write: true } });
        }
        if (url.pathname === "/api/share-host") {
          const host = String(body.host || "").trim();
          execution.share_host = host || execution.share_host_auto;
          execution.share_host_source = host ? "override" : "ddns";
          listens = listens.map((listen) => ({
            ...listen,
            host_port: `${execution.share_host}:${listen.port}`,
          }));
          return json(200, { ready: true, execution, access: { can_read: true, can_write: true } });
        }
      }

      const relative = url.pathname === "/" ? "index.html" : decodeURIComponent(url.pathname.slice(1));
      const file = normalize(join(staticRoot, relative));
      if (!file.startsWith(staticRoot + sep) && file !== staticRoot) return json(403, { error: "forbidden" });
      const body = await readFile(file).catch(() => null);
      if (!body) {
        response.writeHead(404, { "Content-Type": "text/plain; charset=utf-8" });
        return response.end("404 page not found\n");
      }
      const extension = file.slice(file.lastIndexOf("."));
      response.writeHead(200, { "Content-Type": types[extension] || "application/octet-stream", "Cache-Control": "no-store" });
      response.end(body);
    } catch (error) {
      json(500, { error: error.message });
    }
  });
  await new Promise((resolveListen) => server.listen(0, "127.0.0.1", resolveListen));
  return {
    url: `http://127.0.0.1:${server.address().port}/?agent_id=edge`,
    close: async () => {
      server.closeAllConnections?.();
      await new Promise((resolveClose) => server.close(resolveClose));
    },
  };
}
