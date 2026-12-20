import { createHash } from "node:crypto";
import { makeApp } from "./workspace.mjs";

const FIXTURE_MTIME = "2026-10-22T08:09:10Z";
const MAX_TEXT_BYTES = 1048576;
const MAX_BINARY_BYTES = 32 * 1024 * 1024;
const DEFAULT_CHUNK_SIZE = 512 * 1024;

const INTERNAL_EXACT = new Set([
  "backups",
  "backup-staging",
  ".nre-used-images",
  ".nre-published-images",
]);

const isInternalEntry = (name) => INTERNAL_EXACT.has(name)
  || name.startsWith(".nre-files-")
  || name.startsWith(".nre-upload-");

const toBuffer = (value) => {
  if (Buffer.isBuffer(value)) return value;
  if (value instanceof Uint8Array) return Buffer.from(value.buffer, value.byteOffset, value.byteLength);
  return Buffer.from(String(value ?? ""), "utf8");
};

const looksBinary = (buf) => {
  if (buf.includes(0)) return true;
  const decoded = buf.toString("utf8");
  if (decoded.includes("\ufffd")) return true;
  let bad = 0;
  const limit = Math.min(decoded.length, 4096);
  for (let i = 0; i < limit; i += 1) {
    const code = decoded.charCodeAt(i);
    if (code < 9 || (code > 13 && code < 32) || code === 127) bad += 1;
  }
  return bad >= 8;
};

const invalidRelativePath = (value, { allowRoot = true } = {}) => {
  const path = String(value || "").trim().replace(/\\/g, "/");
  if (!path) return true;
  if (!allowRoot && path === ".") return true;
  if (path.startsWith("/") || path.startsWith("~") || path.includes("..") || path.includes(":")) return true;
  return false;
};

const alphaMounts = () => [
  { service: "web", source: "./docs", target: "/usr/share/nginx/html", kind: "relative", workspace_path: "docs" },
  { service: "web", source: "./compose.yaml", target: "/etc/compose.yaml", kind: "relative", workspace_path: "compose.yaml" },
  { service: "db", source: "pgdata", target: "/var/lib/postgresql/data", kind: "named" },
  { service: "web", source: "/var/log/nginx", target: "/var/log/nginx", kind: "host" },
];

export function createResourcesState() {
  const state = { reset() {
    Object.assign(this, {
      files: new Map([
        [".", null],
        ["docs", null],
        ["docs/config.txt", "initial text\n"],
        ["backups", null],
        ["backup-staging", null],
        [".nre-used-images", "internal\n"],
        [".nre-upload-tmp", "temp\n"],
        ["compose.yaml", "services:\n  web:\n    image: nginx:1.27\n"],
        ["settings.json", '{\n  "port": 8080,\n  "enabled": true\n}\n'],
        ["script.sh", "#!/bin/sh\nexport APP_MODE=\"prod\"\necho \"$APP_MODE\"\n"],
        ["root.txt", "root text\n"],
        ["binary.bin", Buffer.from([0x00, 0x62, 0x69, 0x6e, 0x61, 0x72, 0x79, 0xff, 0xfe])],
        ["large.txt", "x".repeat(1048577)],
      ]),
      calls: [],
      logsCalls: [],
      uploads: new Map(),
      uploadSeq: 0,
      uploadChunkSize: DEFAULT_CHUNK_SIZE,
      abortedUploads: [],
      readError: false,
      writeError: false,
      uploadChunkError: false,
      downloadError: false,
      downloadGate: null,
      listError: false,
      listErrorOwner: "",
      listErrorAfterMkdir: false,
      rulesError: false,
      rulesWriteError: false,
      rulesErrorAfterWrite: false,
      logs: {
        web: "\x1b[1;34mweb ready\x1b[0m\n\x1b[32mGET / 200\x1b[0m\n\x1b[33mcache warming\x1b[0m\n",
        worker: "worker ready\n",
      },
      logsError: false,
      logsTruncated: false,
      logsOptionsSupported: true,
      logsLegacyFallback: false,
      apps: [
        makeApp("alpha", "node-a", {
          ports: [8080, 9090],
          services: ["web", "worker"],
          mounts: alphaMounts(),
          rules: [
            { ref: "web-entry", domain: "http://web.example.test/media", port: 8080, enabled: true },
            { ref: "api-entry", domain: "https://api.example.test", port: 9090, enabled: true },
            { ref: "disabled-entry", domain: "disabled.example.test", port: 9090, enabled: false },
          ],
        }),
        makeApp("no-ports", "node-a", { ports: [], services: [], compose: "services:\n  web:\n    image: nginx\n", rules: [] }),
        makeApp("bravo", "node-b"),
      ],
    });
    this.filesByOwner = new Map([
      ["node-a/alpha", this.files],
      ["node-b/bravo", new Map([[".", null], ["root.txt", "bravo original\n"]])],
      ["node-a/no-ports", new Map([[".", null], ["root.txt", "other application original\n"]])],
    ]);
  }};
  state.reset();
  return state;
}

const ensureParentDirs = (files, filePath) => {
  const parts = filePath.split("/");
  let acc = "";
  for (let i = 0; i < parts.length - 1; i += 1) {
    acc = acc ? `${acc}/${parts[i]}` : parts[i];
    if (!files.has(acc)) files.set(acc, null);
  }
};

export async function handleResourcesRequest({ url, request, response, json, state, record }) {
  const project = (app) => (state.rulesError ? { ...app, rules: [], rules_error: "HTTP 规则列表读取失败，请重试。" } : app);
  if (url.pathname === "/api/apps" && request.method === "GET") {
    const agentID = url.searchParams.get("agent_id");
    const list = agentID ? state.apps.filter((app) => app.agent_id === agentID) : state.apps;
    json({
      apps: list.map(project),
      ...(state.rulesError ? { error: "HTTP 规则列表读取失败，请重试。" } : {}),
    });
    return true;
  }
  if (url.pathname === "/api/apps/preview" && request.method === "POST") {
    let raw = "";
    for await (const chunk of request) raw += chunk;
    const body = raw ? JSON.parse(raw) : {};
    state.calls.push({ id: body.id || "", action: "preview", body });
    json({
      preview: { digest: "res-preview", items: [] },
      port_conflicts: [],
      variables: [],
      lint_findings: Array.isArray(state.previewLintFindings) ? state.previewLintFindings : [],
      compose_engine_check: state.previewEngineCheck || null,
    });
    return true;
  }
  if (!url.pathname.startsWith("/api/apps/")) return false;
  const parts = url.pathname.split("/");
  const id = decodeURIComponent(parts[3] || "");
  const action = parts.slice(4).join("/");
  const app = state.apps.find((item) => item.id === id);
  if (!app) { json({ error: "应用已不存在。" }, 404); return true; }
  if (request.method === "GET" && !action) { json({ app: project(app) }); return true; }
  if (request.method !== "POST") return false;
  let raw = "";
  for await (const chunk of request) raw += chunk;
  const body = raw ? JSON.parse(raw) : {};
  record.action = body.action || action;
  state.calls.push({ id, action, body });

  if (action === "logs") {
    state.logsCalls.push({
      service: body.service,
      tail: body.tail,
      since: body.since,
      until: body.until,
      timestamps: Boolean(body.timestamps),
      color: Boolean(body.color),
      at: Date.now(),
    });
    const formatLogs = (rawText) => {
      let out = String(rawText || "");
      if (body.timestamps && out) {
        out = out.split("\n").map((line) => {
          if (!line || /^\d{4}-\d{2}-\d{2}T/.test(line)) return line;
          return `2026-12-07T10:00:00Z ${line}`;
        }).join("\n");
      }
      return out;
    };
    if (state.logsError) {
      json({ error: "日志读取失败，请重试。" }, 500);
    } else if (body.service === "__all__") {
      let merged = state.logs.__all__;
      if (merged === undefined) {
        const chunks = [];
        for (const svc of app.services || []) {
          const text = String(state.logs[svc] || "").replace(/\n$/, "");
          if (!text) continue;
          for (const line of text.split("\n")) chunks.push(`${svc} | ${line}`);
        }
        merged = chunks.length ? `${chunks.join("\n")}\n` : "";
      }
      json({
        logs: formatLogs(merged),
        logs_truncated: Boolean(state.logsTruncated),
        logs_options_supported: state.logsOptionsSupported !== false,
        logs_legacy_fallback: Boolean(state.logsLegacyFallback),
        logs_until_unsupported: Boolean(state.logsUntilUnsupported),
      });
    } else {
      json({
        logs: formatLogs(state.logs[body.service] || ""),
        logs_truncated: Boolean(state.logsTruncated),
        logs_options_supported: state.logsOptionsSupported !== false,
        logs_legacy_fallback: Boolean(state.logsLegacyFallback),
        logs_until_unsupported: Boolean(state.logsUntilUnsupported),
      });
    }
    return true;
  }

  if (action === "files/download") {
    const owner = `${app.agent_id}/${app.id}`;
    const files = state.filesByOwner.get(owner);
    const filePath = String(body.path || "").trim();
    if (invalidRelativePath(filePath, { allowRoot: false })) {
      json({ error: "只能使用应用工作区内的相对路径" }, 400);
      return true;
    }
    if (state.downloadError) {
      json({ error: "文件下载失败。" }, 500);
      return true;
    }
    if (!files || !files.has(filePath)) {
      json({ error: "文件不存在" }, 404);
      return true;
    }
    const stored = files.get(filePath);
    if (stored === null) {
      json({ error: "路径是目录" }, 400);
      return true;
    }
    const buf = toBuffer(stored);
    if (buf.length > MAX_BINARY_BYTES) {
      json({ error: "文件超过 32MiB 上限" }, 400);
      return true;
    }
    const filename = filePath.split("/").pop() || "download";
    if (!response) {
      json({ content: buf.toString("utf8") });
      return true;
    }
    response.writeHead(200, {
      "Content-Type": "application/octet-stream",
      "Content-Length": String(buf.length),
      "Content-Disposition": `attachment; filename="${filename.replace(/["\\\r\n]/g, "")}"`,
      "X-Content-Type-Options": "nosniff",
    });
    if (state.downloadGate) {
      const firstHalf = buf.subarray(0, Math.min(buf.length, Math.max(1, Math.floor(buf.length / 2))));
      const rest = buf.subarray(firstHalf.length);
      if (firstHalf.length) response.write(firstHalf);
      const gate = state.downloadGate;
      gate.seen = true;
      await gate.promise;
      if (!response.destroyed) {
        if (rest.length) response.write(rest);
        response.end();
      }
      return true;
    }
    response.end(buf);
    return true;
  }

  if (action === "files") {
    const owner = `${app.agent_id}/${app.id}`;
    const files = state.filesByOwner.get(owner);
    const filePath = String(body.path || "").trim();
    const allowRoot = !["rename", "upload-init", "upload-chunk", "upload-commit", "upload-abort"].includes(body.action);
    if (invalidRelativePath(filePath, { allowRoot })) {
      json({ error: "只能使用应用工作区内的相对路径" }, 400);
      return true;
    }
    if (body.action === "list") {
      if (state.listError || state.listErrorOwner === owner) { json({ error: "目录读取失败。" }, 500); return true; }
      if (filePath !== "." && files.has(filePath) && files.get(filePath) !== null) {
        json({ error: "路径不是目录" }, 400);
        return true;
      }
      const prefix = filePath === "." ? "" : `${filePath}/`;
      const entries = [...files.entries()]
        .filter(([name]) => name !== filePath && name.startsWith(prefix) && !name.slice(prefix.length).includes("/"))
        .map(([name, content]) => ({
          name: name.slice(prefix.length),
          path: name,
          dir: content === null,
          size: content === null ? undefined : toBuffer(content).length,
          mod_time: FIXTURE_MTIME,
        }))
        .filter((entry) => !isInternalEntry(entry.name))
        .sort((left, right) => {
          if (left.dir !== right.dir) return left.dir ? -1 : 1;
          return left.name.localeCompare(right.name, undefined, { sensitivity: "base" });
        });
      json({ path: filePath, entries });
      return true;
    }
    if (body.action === "read") {
      if (state.readError) { json({ error: "文件读取失败。" }, 500); return true; }
      if (!files.has(filePath)) { json({ error: "文件不存在" }, 404); return true; }
      const stored = files.get(filePath);
      if (stored === null) { json({ error: "路径是目录" }, 400); return true; }
      const buf = toBuffer(stored);
      if (buf.length > MAX_TEXT_BYTES) {
        json({ path: filePath, size: buf.length, mod_time: FIXTURE_MTIME, too_large: true });
        return true;
      }
      if (looksBinary(buf)) {
        json({ path: filePath, size: buf.length, mod_time: FIXTURE_MTIME, binary: true });
        return true;
      }
      json({ path: filePath, content: buf.toString("utf8"), size: buf.length, mod_time: FIXTURE_MTIME });
      return true;
    }
    if (body.action === "upload-init") {
      if (state.writeError) { json({ error: "文件写入失败。" }, 500); return true; }
      const size = Number(body.size);
      if (!Number.isFinite(size) || size < 0) { json({ error: "上传文件大小无效" }, 400); return true; }
      if (size > MAX_BINARY_BYTES) { json({ error: "文件超过 32MiB 上限" }, 400); return true; }
      const uploadID = `upl-${++state.uploadSeq}`;
      state.uploads.set(uploadID, {
        id: uploadID,
        owner,
        path: filePath,
        expectedSize: size,
        offset: 0,
        chunks: [],
      });
      json({ accepted: true, upload_id: uploadID, chunk_size: state.uploadChunkSize || DEFAULT_CHUNK_SIZE });
      return true;
    }
    if (body.action === "upload-chunk") {
      if (state.writeError || state.uploadChunkError) { json({ error: "上传分片写入失败。" }, 500); return true; }
      const session = state.uploads.get(body.upload_id);
      if (!session || session.owner !== owner || session.path !== filePath) {
        json({ error: "上传会话不存在或已过期" }, 404);
        return true;
      }
      if (Number(body.offset) !== session.offset) {
        json({ error: "上传分片偏移量不匹配" }, 400);
        return true;
      }
      const chunk = Buffer.from(String(body.data || ""), "base64");
      if (chunk.length > DEFAULT_CHUNK_SIZE) {
        json({ error: "上传分片超过 512KiB 上限" }, 400);
        return true;
      }
      session.chunks.push(chunk);
      session.offset += chunk.length;
      json({ accepted: true, upload_id: session.id, offset: session.offset });
      return true;
    }
    if (body.action === "upload-commit") {
      if (state.writeError) { json({ error: "文件写入失败。" }, 500); return true; }
      const session = state.uploads.get(body.upload_id);
      if (!session || session.owner !== owner || session.path !== filePath) {
        json({ error: "上传会话不存在或已过期" }, 404);
        return true;
      }
      const full = Buffer.concat(session.chunks);
      if (full.length !== Number(body.size) || full.length !== session.expectedSize) {
        state.uploads.delete(session.id);
        json({ error: "上传文件大小校验失败" }, 400);
        return true;
      }
      if (body.sha256) {
        const actual = createHash("sha256").update(full).digest("hex");
        if (actual !== String(body.sha256).toLowerCase()) {
          state.uploads.delete(session.id);
          json({ error: "上传文件校验和不匹配" }, 400);
          return true;
        }
      }
      ensureParentDirs(files, filePath);
      files.set(filePath, full);
      state.uploads.delete(session.id);
      json({ accepted: true, path: filePath, size: full.length, mod_time: FIXTURE_MTIME });
      return true;
    }
    if (body.action === "upload-abort") {
      state.uploads.delete(body.upload_id);
      state.abortedUploads.push(body.upload_id);
      json({ accepted: true });
      return true;
    }
    if (state.writeError) { json({ error: "文件写入失败。" }, 500); return true; }
    if (body.action === "rename") {
      const targetPath = String(body.target || "").trim();
      if (invalidRelativePath(targetPath, { allowRoot: false })) {
        json({ error: "只能使用应用工作区内的相对路径" }, 400);
        return true;
      }
      if (!files.has(filePath)) { json({ error: "源文件或目录不存在" }, 404); return true; }
      if (files.has(targetPath)) { json({ error: "目标路径已存在" }, 409); return true; }
      if (files.get(filePath) === null && targetPath.startsWith(`${filePath}/`)) {
        json({ error: "不能将目录移动到其自身子目录中" }, 400);
        return true;
      }
      ensureParentDirs(files, targetPath);
      const moved = [];
      for (const [name, content] of [...files.entries()]) {
        if (name === filePath) {
          moved.push([targetPath, content]);
          files.delete(name);
        } else if (name.startsWith(`${filePath}/`)) {
          moved.push([`${targetPath}${name.slice(filePath.length)}`, content]);
          files.delete(name);
        }
      }
      for (const [nextName, content] of moved) files.set(nextName, content);
      json({ accepted: true });
      return true;
    }
    if (body.action === "mkdir") {
      ensureParentDirs(files, filePath);
      files.set(filePath, null);
      if (state.listErrorAfterMkdir) state.listError = true;
    } else if (body.action === "write") {
      ensureParentDirs(files, filePath);
      files.set(filePath, body.content);
    } else if (body.action === "delete") {
      for (const name of [...files.keys()]) {
        if (name === filePath || name.startsWith(`${filePath}/`)) files.delete(name);
      }
    } else {
      json({ error: "Unknown fixture file operation" }, 400);
      return true;
    }
    json({ accepted: true });
    return true;
  }

  if (action === "http-rule" || action === "http-rule-delete") {
    if (state.rulesWriteError) { json({ error: action === "http-rule" ? "入口创建失败。" : "入口删除失败。" }, 500); return true; }
    if (action === "http-rule") app.rules.push({ ref: "created-entry", domain: body.domain, port: body.port, enabled: true });
    else app.rules = app.rules.filter((rule) => rule.ref !== body.rule_ref);
    if (state.rulesErrorAfterWrite) state.rulesError = true;
    json({ apps: state.apps.map(project) });
    return true;
  }
  json({ error: "Unexpected resource fixture action" }, 400);
  return true;
}
