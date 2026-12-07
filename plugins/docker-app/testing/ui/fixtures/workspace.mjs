// Deliberately synthetic data. These fixtures are never host acceptance evidence.
export const agents = [
  { id: "node-a", name: "节点 A", online: true },
  { id: "node-b", name: "节点 B", online: true },
  { id: "offline", name: "离线节点", online: false },
  { id: "missing", name: "缺少 Docker", online: true },
  { id: "unavailable", name: "执行不可用", online: true },
  { id: "denied", name: "无权限节点", online: true },
  { id: "failed", name: "检测失败节点", online: true },
];

export const makeApp = (id, agent = "node-a", overrides = {}) => ({
  id, agent_id: agent, name: id, status: "运行中", version: "nginx:1.27",
  compose: 'services:\n  web:\n    image: nginx:1.27\n    ports:\n      - "8080:80"\n',
  services: ["web"], ports: [8080], rules: [],
  actions: [{ id: "stop", label: "停止" }, { id: "restart", label: "重启" }, { id: "delete", label: "删除" }],
  ...overrides,
});

export const makeBackupRepo = (id = "primary-s3", overrides = {}) => {
  const endpoint = overrides.endpoint ?? "https://s3.example.test";
  return {
    id,
    name: id === "primary-s3" ? "主存储 S3" : id,
    endpoint,
    region: "us-east-1",
    bucket: "backups",
    prefix: "docker-app",
    is_default: id === "primary-s3",
    plaintext_http: String(endpoint).trim().toLowerCase().startsWith("http://"),
    credentials_configured: true,
    record_count: 0,
    ...overrides,
  };
};

export const makeBackupRecord = (id, app = "alpha", overrides = {}) => ({
  id,
  app_id: app,
  app_exists: true,
  origin_agent_id: "node-a",
  repository_id: "primary-s3",
  repository_name: "主存储 S3",
  repository_missing: false,
  object_key: `docker-app/${app}/${id}.tar.zst`,
  created: "2026-10-22T08:09:10Z",
  size_bytes: 1048576,
  note: "",
  ...overrides,
});

export const longApp = makeApp("long-application-" + "identity-".repeat(8), "node-a", {  version: "registry.example.test/" + "namespace/".repeat(14) + "image:release-2026",
  services: ["web", "database", "cache"], ports: [8080, 8081, 9000, 9001, 9002, 9003],
  rules: [{ id: "long-entry", enabled: true, domain: "long-app.example.test", port: 8080 }],
  actions: [{ id: "update", label: "更新" }, { id: "stop", label: "停止" }, { id: "delete", label: "删除" }],
});

export const engineFor = (id) => ({
  agent_id: id, state: id === "missing" ? "missing" : id === "unavailable" ? "report-offline" : id === "failed" ? "detection-failed" : "ready",
  online: !["unavailable", "failed"].includes(id), ready: !["missing", "unavailable", "failed"].includes(id),
  ...(!["missing", "unavailable", "failed"].includes(id) ? { version: "27.1.1" } : {}),
  ...(id === "missing" ? { command: { script: "curl -fsSL https://get.docker.com | sh" } } : {}),
});

export const makeDiskUsage = (overrides = {}) => ({
  images: { total: 8, active: 3, size: "1.4GB", reclaimable: "320MB (22%)" },
  containers: { total: 4, active: 3, size: "48MB", reclaimable: "12MB (25%)" },
  local_volumes: { total: 5, active: 4, size: "2.1GB", reclaimable: "240MB (11%)" },
  build_cache: { total: 14, active: 0, size: "2.8GB", reclaimable: "820MB (29%)" },
  ...overrides,
});

const SENSITIVE_KEY_RE = /(password|passwd|secret|token|api[_-]?key|access[_-]?key|private[_-]?key|auth)/i;
const VALID_APP_ID_RE = /^[a-z0-9](?:[a-z0-9-]{0,62}[a-z0-9])?$/;

const tokenizeShell = (input) => {
  const normalized = String(input || "")
    .replace(/\r\n?/g, "\n")
    .split("\n")
    .filter((line) => !/^\s*#/.test(line))
    .join("\n")
    .replace(/\\\s*\n/g, " ");
  const tokens = [];
  let current = "";
  let quote = "";
  let inToken = false;
  for (let i = 0; i < normalized.length; i += 1) {
    const ch = normalized[i];
    if (quote) {
      if (ch === "\\" && quote === '"' && i + 1 < normalized.length) {
        current += normalized[++i];
      } else if (ch === quote) {
        quote = "";
      } else {
        current += ch;
      }
      continue;
    }
    if (ch === "'" || ch === '"') {
      quote = ch;
      inToken = true;
      continue;
    }
    if (ch === "\\" && i + 1 < normalized.length) {
      current += normalized[++i];
      inToken = true;
      continue;
    }
    if (/\s/.test(ch)) {
      if (inToken) {
        tokens.push(current);
        current = "";
        inToken = false;
      }
      continue;
    }
    current += ch;
    inToken = true;
  }
  if (quote) return { error: "命令中存在未闭合的引号，请检查后重试。" };
  if (inToken) tokens.push(current);
  return { tokens };
};

export const convertDockerRunFixture = (command) => {
  const parsed = tokenizeShell(command);
  if (parsed.error) return { error: parsed.error };
  const tokens = parsed.tokens;
  let i = 0;
  if (tokens[i] === "sudo") i += 1;
  if (tokens[i] !== "docker") return { error: "请粘贴以 docker run 开头的命令。" };
  i += 1;
  if (tokens[i] === "container") i += 1;
  if (tokens[i] !== "run") return { error: "仅支持转换 docker run 命令。" };
  i += 1;

  let name = "";
  let restart = "";
  let privileged = false;
  const ports = [];
  const volumes = [];
  const envs = [];
  const envFileLines = [];
  const warnings = [];
  let image = "";
  const cmdArgs = [];

  const takeValue = (flag, inline) => {
    if (inline !== null) return inline;
    if (i + 1 >= tokens.length) return null;
    i += 1;
    return tokens[i];
  };

  for (; i < tokens.length; i += 1) {
    const tok = tokens[i];
    if (image) {
      cmdArgs.push(tok);
      continue;
    }
    if (!tok.startsWith("-") || tok === "-") {
      image = tok;
      continue;
    }
    if (tok === "-d" || tok === "--detach" || tok === "-i" || tok === "-t" || tok === "-it" || tok === "-ti" || tok === "--rm") {
      continue;
    }
    if (tok === "--privileged") {
      privileged = true;
      continue;
    }
    const eq = tok.indexOf("=");
    const flag = eq > 0 ? tok.slice(0, eq) : tok;
    const inline = eq > 0 ? tok.slice(eq + 1) : null;
    if (flag === "--name") {
      name = takeValue(flag, inline) || "";
    } else if (flag === "-p" || flag === "--publish") {
      const val = takeValue(flag, inline);
      if (val) ports.push(val);
    } else if (flag === "-v" || flag === "--volume") {
      const val = takeValue(flag, inline);
      if (val) volumes.push(val);
    } else if (flag === "-e" || flag === "--env") {
      const val = takeValue(flag, inline);
      if (val) {
        const idx = val.indexOf("=");
        if (idx > 0) {
          const k = val.slice(0, idx);
          const v = val.slice(idx + 1);
          if (SENSITIVE_KEY_RE.test(k)) {
            envFileLines.push(`${k}=${v}`);
            envs.push(`${k}=\${${k}}`);
          } else {
            envs.push(`${k}=${v}`);
          }
        } else {
          envs.push(`${val}=\${${val}}`);
        }
      }
    } else if (flag === "--restart") {
      restart = takeValue(flag, inline) || "";
    } else {
      warnings.push(`未自动转换参数 ${flag}${inline !== null ? "=<已省略>" : ""}，请手动核对。`);
    }
  }
  if (!image) return { error: "未能在命令中解析出容器镜像名称。" };
  const svcName = VALID_APP_ID_RE.test(name) ? name : "app";
  const lines = ["services:", `  ${svcName}:`, `    image: ${image}`];
  if (restart) lines.push(`    restart: ${restart}`);
  if (privileged) lines.push("    privileged: true");
  if (ports.length) {
    lines.push("    ports:");
    for (const p of ports) lines.push(`      - "${p}"`);
  }
  if (volumes.length) {
    lines.push("    volumes:");
    for (const v of volumes) lines.push(`      - "${v}"`);
  }
  if (envs.length) {
    lines.push("    environment:");
    for (const e of envs) lines.push(`      - ${e}`);
  }
  if (cmdArgs.length) {
    lines.push(`    command: ${JSON.stringify(cmdArgs)}`);
  }
  return {
    app_id: VALID_APP_ID_RE.test(name) ? name : "",
    compose: `${lines.join("\n")}\n`,
    env: envFileLines.length ? `${envFileLines.join("\n")}\n` : "",
    warnings,
  };
};

export const extractPublishedPortsFixture = (compose) => {
  const ports = new Set();
  const lines = String(compose || "").split("\n");
  for (const line of lines) {
    const match = line.match(/^\s*-\s*["']?(?:[0-9a-fA-F.:]+:)?(\d{1,5}):\d{1,5}(?:\/[a-z]+)?["']?\s*$/);
    if (match) {
      const port = Number(match[1]);
      if (port > 0 && port <= 65535) ports.add(port);
    }
  }
  return [...ports];
};

export const detectPortConflictsFixture = (compose, agentID, currentAppID, appsList) => {
  if (!agentID || !Array.isArray(appsList)) return [];
  const wanted = extractPublishedPortsFixture(compose);
  if (!wanted.length) return [];
  const conflicts = [];
  for (const other of appsList) {
    if (!other || other.agent_id !== agentID || other.id === currentAppID) continue;
    const otherPorts = Array.isArray(other.ports) ? other.ports : [];
    for (const port of wanted) {
      if (otherPorts.includes(port)) {
        conflicts.push({
          port,
          app_id: other.id,
          status: other.status || "运行中",
          running: other.status === "运行中" || other.status === "部分异常",
        });
      }
    }
  }
  return conflicts;
};
