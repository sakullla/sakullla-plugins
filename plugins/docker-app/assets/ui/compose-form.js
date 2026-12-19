// Multi-Service Visual Form Wizard <-> Compose YAML, Template Assistant & Custom Template Library for docker-app.
(() => {
  const SUPPORTED_SERVICE_KEYS = new Set([
    "image",
    "container_name",
    "restart",
    "command",
    "ports",
    "volumes",
    "environment",
    "depends_on",
    "networks",
  ]);
  const SUPPORTED_TOP_KEYS = new Set(["services", "networks"]);

  const quoteYaml = (val) => {
    const s = String(val ?? "").trim();
    if (!s) return '""';
    if (/^[A-Za-z0-9._/@:+${}-]+$/.test(s) && !/^(true|false|yes|no|on|off|null|~)$/i.test(s)) {
      return s;
    }
    return JSON.stringify(s);
  };

  const quoteEnvOrArg = (val) => {
    const s = String(val ?? "");
    if (!s) return '""';
    if (/^[A-Za-z0-9._/@:+=${}\-*,]+$/.test(s) && !/^(true|false|yes|no|on|off|null|~)$/i.test(s) && !s.startsWith("-")) {
      return s;
    }
    return JSON.stringify(s);
  };

  const unquoteScalar = (raw) => {
    const s = String(raw ?? "").trim();
    if (s.length >= 2 && s.startsWith('"') && s.endsWith('"')) {
      try {
        return JSON.parse(s);
      } catch {
        return s.slice(1, -1);
      }
    }
    if (s.length >= 2 && s.startsWith("'") && s.endsWith("'")) {
      return s.slice(1, -1).replace(/''/g, "'");
    }
    return s;
  };

  const stripYamlComment = (line) => {
    let inSingle = false;
    let inDouble = false;
    for (let i = 0; i < line.length; i += 1) {
      const ch = line[i];
      if (ch === "'" && !inDouble) inSingle = !inSingle;
      else if (ch === '"' && !inSingle) {
        if (i === 0 || line[i - 1] !== "\\") inDouble = !inDouble;
      } else if (ch === "#" && !inSingle && !inDouble && (i === 0 || /\s/.test(line[i - 1]))) {
        return line.slice(0, i);
      }
    }
    return line;
  };

  const parsePortEntry = (entry) => {
    const raw = String(entry || "").trim();
    if (!raw) return null;
    let body = raw;
    let proto = "";
    const protoMatch = body.match(/\/(tcp|udp)$/i);
    if (protoMatch) {
      proto = protoMatch[1].toLowerCase();
      body = body.slice(0, -protoMatch[0].length);
    }
    const parts = body.split(":");
    if (parts.length === 2) {
      return { host: parts[0].trim(), container: parts[1].trim(), proto };
    }
    if (parts.length === 3) {
      return { host: `${parts[0].trim()}:${parts[1].trim()}`, container: parts[2].trim(), proto };
    }
    return null;
  };

  const formatPortEntry = (p) => {
    const host = String(p?.host || "").trim();
    const container = String(p?.container || "").trim();
    if (!host || !container) return "";
    const proto = String(p?.proto || "").trim().toLowerCase();
    const suffix = (proto === "tcp" || proto === "udp") && !/\/(tcp|udp)$/i.test(container) ? `/${proto}` : "";
    return `${host}:${container}${suffix}`;
  };

  const parseVolumeEntry = (entry) => {
    const raw = String(entry || "").trim();
    const idx = raw.indexOf(":");
    if (idx <= 0) return null;
    const host = raw.slice(0, idx).trim();
    const rest = raw.slice(idx + 1).trim();
    if (!rest) return null;
    const modeIdx = rest.lastIndexOf(":");
    if (modeIdx > 0) {
      const maybeMode = rest.slice(modeIdx + 1).trim();
      const target = rest.slice(0, modeIdx).trim();
      if (/^(ro|rw|z|Z)(,(ro|rw|z|Z))*$/.test(maybeMode) && target) {
        return { host, container: target, mode: maybeMode };
      }
      return null;
    }
    return { host, container: rest, mode: "" };
  };

  const formatVolumeEntry = (v) => {
    const host = String(v?.host || "").trim();
    const container = String(v?.container || "").trim();
    if (!host || !container) return "";
    const mode = String(v?.mode || "").trim();
    return mode ? `${host}:${container}:${mode}` : `${host}:${container}`;
  };

  const defaultService = (name = "web") => ({
    name,
    image: "",
    container_name: "",
    restart: "unless-stopped",
    command: "",
    commandMode: "string",
    ports: [],
    volumes: [],
    environment: [],
    depends_on: [],
    networks: [],
  });

  const normalizeServiceList = (state) => {
    if (Array.isArray(state?.services) && state.services.length > 0) {
      return state.services;
    }
    return [{
      name: state?.service || "web",
      image: state?.image || "",
      container_name: state?.container_name || "",
      restart: state?.restart || "unless-stopped",
      command: state?.command || "",
      commandMode: state?.commandMode || "string",
      ports: Array.isArray(state?.ports) ? state.ports : [],
      volumes: Array.isArray(state?.volumes) ? state.volumes : [],
      environment: Array.isArray(state?.environment) ? state.environment : [],
      depends_on: Array.isArray(state?.depends_on) ? state.depends_on : [],
      networks: Array.isArray(state?.networks) ? state.networks : [],
    }];
  };

  const formToYaml = (state) => {
    const services = normalizeServiceList(state);
    const lines = ["services:"];
    const usedNames = new Set();
    const declaredNetworks = new Set(
      (Array.isArray(state?.networks) ? state.networks : [])
        .map((n) => String(n || "").trim())
        .filter(Boolean),
    );

    services.forEach((rawSvc, idx) => {
      let name = String(rawSvc?.name || (idx === 0 ? "web" : `service-${idx + 1}`))
        .trim()
        .toLowerCase()
        .replace(/[^a-z0-9_.-]/g, "-") || `service-${idx + 1}`;
      if (usedNames.has(name)) {
        let suffix = 2;
        while (usedNames.has(`${name}-${suffix}`)) suffix += 1;
        name = `${name}-${suffix}`;
      }
      usedNames.add(name);

      lines.push(`  ${name}:`);
      const image = String(rawSvc?.image || "").trim();
      if (image) lines.push(`    image: ${quoteYaml(image)}`);
      const containerName = String(rawSvc?.container_name || "").trim();
      if (containerName) lines.push(`    container_name: ${quoteYaml(containerName)}`);
      const restart = String(rawSvc?.restart || "").trim();
      if (restart && restart !== "none") lines.push(`    restart: ${restart}`);

      const rawCommand = String(rawSvc?.command || "").trim();
      if (rawCommand) {
        const cmdLines = rawCommand.split(/\r?\n/).map((l) => l.trim()).filter(Boolean);
        if (rawSvc?.commandMode === "list" || cmdLines.length > 1) {
          lines.push("    command:");
          cmdLines.forEach((arg) => lines.push(`      - ${quoteEnvOrArg(arg)}`));
        } else {
          lines.push(`    command: ${rawCommand}`);
        }
      }

      const envRows = (Array.isArray(rawSvc?.environment) ? rawSvc.environment : [])
        .map((e) => ({
          key: String(e?.key || "").trim(),
          value: e?.value === undefined || e?.value === null ? "" : String(e.value),
          hasValue: e?.hasValue !== false,
        }))
        .filter((e) => e.key);
      if (envRows.length) {
        lines.push("    environment:");
        envRows.forEach((e) => {
          const item = e.hasValue ? `${e.key}=${e.value}` : e.key;
          lines.push(`      - ${quoteEnvOrArg(item)}`);
        });
      }

      const ports = (Array.isArray(rawSvc?.ports) ? rawSvc.ports : [])
        .map(formatPortEntry)
        .filter(Boolean);
      if (ports.length) {
        lines.push("    ports:");
        ports.forEach((p) => lines.push(`      - ${JSON.stringify(p)}`));
      }

      const volumes = (Array.isArray(rawSvc?.volumes) ? rawSvc.volumes : [])
        .map(formatVolumeEntry)
        .filter(Boolean);
      if (volumes.length) {
        lines.push("    volumes:");
        volumes.forEach((v) => lines.push(`      - ${JSON.stringify(v)}`));
      }

      const deps = (Array.isArray(rawSvc?.depends_on) ? rawSvc.depends_on : [])
        .map((d) => String(d || "").trim())
        .filter((d) => d && d !== name);
      if (deps.length) {
        lines.push("    depends_on:");
        [...new Set(deps)].forEach((d) => lines.push(`      - ${d}`));
      }

      const svcNets = (Array.isArray(rawSvc?.networks) ? rawSvc.networks : [])
        .map((n) => String(n || "").trim())
        .filter(Boolean);
      if (svcNets.length) {
        lines.push("    networks:");
        [...new Set(svcNets)].forEach((n) => {
          lines.push(`      - ${n}`);
          declaredNetworks.add(n);
        });
      }
    });

    if (declaredNetworks.size > 0) {
      lines.push("networks:");
      Array.from(declaredNetworks).forEach((net) => {
        lines.push(`  ${net}: {}`);
      });
    }

    return `${lines.join("\n")}\n`;
  };

  // Parse multi-service Compose YAML covering common orchestration fields.
  // Truly advanced directives (deploy, cap_add, devices, anchors, etc.) return
  // supported: false so switching modes never silently drops user YAML.
  const yamlToForm = (rawText) => {
    const text = String(rawText || "").trim();
    if (!text) {
      const initialSvc = {
        ...defaultService("web"),
        ports: [{ host: "8080", container: "80", proto: "" }],
      };
      return {
        supported: true,
        state: {
          services: [initialSvc],
          networks: [],
          service: initialSvc.name,
          image: initialSvc.image,
          restart: initialSvc.restart,
          ports: initialSvc.ports,
          volumes: initialSvc.volumes,
        },
      };
    }

    const lines = text.replace(/\r\n/g, "\n").split("\n");
    const unsupported = [];
    const services = [];
    const topNetworks = [];
    let topSection = "";
    let currentService = null;
    let currentKey = "";
    let currentKeyIndent = -1;
    let currentNetworkName = "";

    for (const rawLine of lines) {
      const stripped = stripYamlComment(rawLine);
      if (!stripped.trim() || /^\s*#/.test(rawLine)) continue;
      const trimmed = stripped.trim();
      if (/^---$|^\.\.\.$/.test(trimmed)) continue;
      if (/(?:^|\s)[&*][A-Za-z0-9_-]+|<<\s*:/.test(trimmed)) {
        unsupported.push("yaml-anchors");
        continue;
      }

      const indent = stripped.match(/^(\s*)/)[1].length;

      if (indent === 0) {
        const m = trimmed.match(/^([A-Za-z0-9_.-]+):\s*(.*)$/);
        if (!m) {
          unsupported.push(trimmed.slice(0, 32));
          continue;
        }
        const key = m[1];
        const rest = m[2].trim();
        if (!SUPPORTED_TOP_KEYS.has(key)) {
          unsupported.push(key);
          topSection = "";
          currentService = null;
          currentKey = "";
          continue;
        }
        if (rest && rest !== "{}") {
          unsupported.push(key);
          topSection = "";
          continue;
        }
        topSection = key;
        currentService = null;
        currentKey = "";
        currentNetworkName = "";
        continue;
      }

      if (topSection === "networks") {
        if (indent === 2) {
          const m = trimmed.match(/^([A-Za-z0-9_.-]+):\s*(.*)$/);
          if (!m) {
            unsupported.push("networks");
            continue;
          }
          const rest = m[2].trim();
          if (rest && rest !== "{}" && rest !== "null") {
            unsupported.push("networks");
            continue;
          }
          currentNetworkName = m[1];
          if (!topNetworks.includes(currentNetworkName)) topNetworks.push(currentNetworkName);
          continue;
        }
        unsupported.push("networks-options");
        continue;
      }

      if (topSection !== "services") {
        if (!unsupported.length) unsupported.push(trimmed.slice(0, 32));
        continue;
      }

      if (indent === 2) {
        const m = trimmed.match(/^([A-Za-z0-9_.-]+):\s*(.*)$/);
        if (!m) {
          unsupported.push(trimmed.slice(0, 32));
          continue;
        }
        const rest = m[2].trim();
        if (rest && rest !== "{}") {
          unsupported.push(m[1]);
          continue;
        }
        currentService = defaultService(m[1]);
        currentService.restart = "none";
        services.push(currentService);
        currentKey = "";
        currentKeyIndent = -1;
        continue;
      }

      if (indent === 4 && currentService) {
        const m = trimmed.match(/^([A-Za-z0-9_.-]+):\s*(.*)$/);
        if (!m) {
          unsupported.push(trimmed.slice(0, 32));
          continue;
        }
        const key = m[1];
        const rawVal = m[2].trim();
        if (!SUPPORTED_SERVICE_KEYS.has(key)) {
          unsupported.push(key);
          currentKey = "";
          continue;
        }
        if (key === "image") {
          currentService.image = unquoteScalar(rawVal);
          currentKey = "";
        } else if (key === "container_name") {
          currentService.container_name = unquoteScalar(rawVal);
          currentKey = "";
        } else if (key === "restart") {
          currentService.restart = unquoteScalar(rawVal) || "none";
          currentKey = "";
        } else if (key === "command") {
          if (rawVal) {
            if (rawVal.startsWith("[")) {
              try {
                const parsedArr = JSON.parse(rawVal.replace(/'/g, '"'));
                if (Array.isArray(parsedArr)) {
                  currentService.command = parsedArr.map(String).join("\n");
                  currentService.commandMode = "list";
                } else {
                  unsupported.push("command");
                }
              } catch {
                unsupported.push("command");
              }
            } else if (rawVal === "|" || rawVal === ">" || rawVal === "|-" || rawVal === ">-") {
              unsupported.push("command-multiline");
            } else {
              currentService.command = unquoteScalar(rawVal);
              currentService.commandMode = "string";
            }
            currentKey = "";
          } else {
            currentService.commandMode = "list";
            currentKey = "command";
            currentKeyIndent = indent;
          }
        } else if (key === "ports" || key === "volumes" || key === "environment" || key === "depends_on" || key === "networks") {
          if (rawVal === "[]" || rawVal === "{}") {
            currentKey = "";
          } else if (rawVal) {
            if (rawVal.startsWith("[") && rawVal.endsWith("]") && (key === "depends_on" || key === "networks")) {
              const items = rawVal.slice(1, -1).split(",").map((s) => unquoteScalar(s)).filter(Boolean);
              if (key === "depends_on") currentService.depends_on.push(...items);
              else currentService.networks.push(...items);
              currentKey = "";
            } else {
              unsupported.push(key);
              currentKey = "";
            }
          } else {
            currentKey = key;
            currentKeyIndent = indent;
          }
        }
        continue;
      }

      if (indent >= 6 && currentService && currentKey && indent > currentKeyIndent) {
        if (currentKey === "ports") {
          const m = trimmed.match(/^-\s+(.+)$/);
          if (!m) { unsupported.push("ports"); continue; }
          const parsed = parsePortEntry(unquoteScalar(m[1]));
          if (!parsed) { unsupported.push("ports"); continue; }
          currentService.ports.push(parsed);
          continue;
        }
        if (currentKey === "volumes") {
          const m = trimmed.match(/^-\s+(.+)$/);
          if (!m) { unsupported.push("volumes"); continue; }
          const parsed = parseVolumeEntry(unquoteScalar(m[1]));
          if (!parsed) { unsupported.push("volumes"); continue; }
          currentService.volumes.push(parsed);
          continue;
        }
        if (currentKey === "command") {
          const m = trimmed.match(/^-\s+(.+)$/);
          if (!m) { unsupported.push("command"); continue; }
          const arg = unquoteScalar(m[1]);
          currentService.command = currentService.command ? `${currentService.command}\n${arg}` : arg;
          currentService.commandMode = "list";
          continue;
        }
        if (currentKey === "depends_on") {
          const listMatch = trimmed.match(/^-\s+(.+)$/);
          if (listMatch) {
            const dep = unquoteScalar(listMatch[1]);
            if (dep) currentService.depends_on.push(dep);
            continue;
          }
          const mapMatch = trimmed.match(/^([A-Za-z0-9_.-]+):\s*(.*)$/);
          if (mapMatch && (!mapMatch[2].trim() || mapMatch[2].trim() === "{}")) {
            currentService.depends_on.push(mapMatch[1]);
            continue;
          }
          unsupported.push("depends_on-condition");
          continue;
        }
        if (currentKey === "networks") {
          const listMatch = trimmed.match(/^-\s+(.+)$/);
          if (listMatch) {
            const net = unquoteScalar(listMatch[1]);
            if (net) currentService.networks.push(net);
            continue;
          }
          const mapMatch = trimmed.match(/^([A-Za-z0-9_.-]+):\s*(.*)$/);
          if (mapMatch && (!mapMatch[2].trim() || mapMatch[2].trim() === "{}")) {
            currentService.networks.push(mapMatch[1]);
            continue;
          }
          unsupported.push("networks-config");
          continue;
        }
        if (currentKey === "environment") {
          const listMatch = trimmed.match(/^-\s+(.+)$/);
          if (listMatch) {
            const rawItem = unquoteScalar(listMatch[1]);
            const eq = rawItem.indexOf("=");
            if (eq > 0) {
              currentService.environment.push({
                key: rawItem.slice(0, eq).trim(),
                value: rawItem.slice(eq + 1),
                hasValue: true,
              });
            } else if (rawItem) {
              currentService.environment.push({ key: rawItem.trim(), value: "", hasValue: false });
            }
            continue;
          }
          const mapMatch = trimmed.match(/^([A-Za-z_][A-Za-z0-9_]*):\s*(.*)$/);
          if (mapMatch) {
            currentService.environment.push({
              key: mapMatch[1],
              value: unquoteScalar(mapMatch[2]),
              hasValue: true,
            });
            continue;
          }
          unsupported.push("environment");
          continue;
        }
      }

      unsupported.push(trimmed.slice(0, 32));
    }

    const first = services[0] || defaultService("web");
    const state = {
      services: services.length ? services : [first],
      networks: topNetworks,
      service: first.name,
      image: first.image,
      restart: first.restart,
      ports: first.ports,
      volumes: first.volumes,
    };

    if (unsupported.length > 0 || services.length === 0) {
      return {
        supported: false,
        unsupportedKeys: [...new Set(unsupported)],
        state,
      };
    }
    return { supported: true, state };
  };

  const stripEnvValuesToKeys = (rawEnv) => {
    const keys = [];
    const seen = new Set();
    String(rawEnv || "").split(/\r?\n/).forEach((line) => {
      const trimmed = line.trim();
      if (!trimmed || trimmed.startsWith("#")) return;
      const m = trimmed.match(/^(?:export\s+)?([A-Za-z_][A-Za-z0-9_]*)\s*=/);
      if (m && !seen.has(m[1])) {
        seen.add(m[1]);
        keys.push(m[1]);
      }
    });
    return keys.sort();
  };

  const formatEnvPlaceholders = (keys) => (Array.isArray(keys) ? keys : [])
    .filter((k) => /^[A-Za-z_][A-Za-z0-9_]*$/.test(String(k || "").trim()))
    .map((k) => `${k.trim()}=`)
    .join("\n");

  const parseEnvForWizard = (rawEnv) => {
    const rows = [];
    const comments = [];
    String(rawEnv || "").split(/\r?\n/).forEach((line) => {
      const trimmed = line.trim();
      if (!trimmed) return;
      if (trimmed.startsWith("#")) {
        comments.push(line);
        return;
      }
      const m = line.match(/^\s*(?:export\s+)?([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(.*)$/);
      if (m) {
        let val = m[2];
        if ((val.startsWith('"') && val.endsWith('"') && val.length >= 2)
          || (val.startsWith("'") && val.endsWith("'") && val.length >= 2)) {
          val = val.slice(1, -1);
        }
        rows.push({ key: m[1], value: val });
      } else {
        comments.push(line);
      }
    });
    return { rows, comments };
  };

  const serializeEnvFromWizard = (rows, comments = []) => {
    const lines = [...comments];
    (Array.isArray(rows) ? rows : []).forEach(({ key, value }) => {
      const k = String(key || "").trim();
      if (!k) return;
      const v = String(value ?? "");
      const needsQuote = /[\s#"']/.test(v);
      const formatted = needsQuote ? `"${v.replace(/\\/g, "\\\\").replace(/"/g, '\\"')}"` : v;
      lines.push(`${k}=${formatted}`);
    });
    return lines.length ? `${lines.join("\n")}\n` : "";
  };

  // Cryptographically secure random secret / password generator (zero external dependencies).
  const generateStrongSecret = (length = 24, mode = "alnum") => {
    const alphabet = mode === "path"
      ? "abcdefghijklmnopqrstuvwxyz0123456789"
      : "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789";
    const size = Math.max(12, Math.min(64, Number(length) || 24));
    const bytes = new Uint8Array(size * 2);
    if (typeof crypto !== "undefined" && typeof crypto.getRandomValues === "function") {
      crypto.getRandomValues(bytes);
    } else {
      for (let i = 0; i < bytes.length; i += 1) bytes[i] = Math.floor(Math.random() * 256);
    }
    const maxUnbiased = Math.floor(256 / alphabet.length) * alphabet.length;
    let out = "";
    for (let i = 0; i < bytes.length && out.length < size; i += 1) {
      if (bytes[i] < maxUnbiased) {
        out += alphabet[bytes[i] % alphabet.length];
      }
    }
    while (out.length < size) {
      out += alphabet[bytes[out.length % bytes.length] % alphabet.length];
    }
    return mode === "path" ? `/${out}` : out;
  };

  const ENV_HINTS = [
    { re: /PASSWORD|PASSWD|PASS$/i, kind: "secret", desc: "登录/数据库强密码（建议随机生成）" },
    { re: /SECRET|TOKEN|API_KEY|ACCESS_KEY|SIGNING_KEY|ENCRYPTION_KEY/i, kind: "secret", desc: "安全密钥或访问令牌（建议随机生成）" },
    { re: /BACKEND_PATH|ADMIN_PATH|SECRET_PATH/i, kind: "path", desc: "隐藏管理/接口随机路径（防止扫描）" },
    { re: /DOMAIN|EXTERNAL_URL|_URL$/i, kind: "url", desc: "对外访问域名或完整 URL" },
    { re: /HOSTS?$/i, kind: "host", desc: "允许访问的主机名列表" },
    { re: /USER(NAME)?$/i, kind: "text", desc: "初始用户名或数据库账号" },
    { re: /_DB$|DATABASE/i, kind: "text", desc: "默认数据库名称" },
    { re: /^TZ$/i, kind: "text", desc: "容器时区（如 Asia/Shanghai）" },
  ];

  const describeEnvKey = (key) => {
    const k = String(key || "").trim();
    for (const rule of ENV_HINTS) {
      if (rule.re.test(k)) return { kind: rule.kind, desc: rule.desc };
    }
    return { kind: "text", desc: "自定义环境变量" };
  };

  const extractComposeHostPorts = (composeText) => {
    const ports = [];
    const seen = new Set();
    const lines = String(composeText || "").split(/\r?\n/);
    for (const line of lines) {
      const m = line.match(/^\s*-\s*["']?(?:[0-9a-fA-F.:]+:)?(\d{2,5}):(\d{1,5}(?:\/(?:tcp|udp))?)["']?\s*$/);
      if (m) {
        const hostPort = Number(m[1]);
        if (hostPort >= 1 && hostPort <= 65535 && !seen.has(hostPort)) {
          seen.add(hostPort);
          ports.push(hostPort);
        }
      }
    }
    return ports;
  };

  const suggestFreePort = (preferred, occupiedSet) => {
    const used = occupiedSet instanceof Set ? occupiedSet : new Set();
    let candidate = Math.max(1024, Math.min(65000, Number(preferred) || 8080));
    if (!used.has(candidate)) return candidate;
    for (let offset = 1; offset <= 2000; offset += 1) {
      const next = candidate + offset;
      if (next <= 65535 && !used.has(next)) return next;
    }
    return candidate + 1;
  };

  const replaceComposeHostPort = (composeText, oldPort, newPort) => {
    const from = String(oldPort);
    const to = String(newPort);
    if (!from || !to || from === to) return String(composeText || "");
    const re = new RegExp(`(^\\s*-\\s*["']?(?:[0-9a-fA-F.:]+:)?)${from}(:\\d{1,5}(?:\\/(?:tcp|udp))?["']?\\s*$)`, "gm");
    return String(composeText || "").replace(re, `$1${to}$2`);
  };

  const formatUnsupportedFieldLabel = (key) => {
    const s = String(key || "").trim();
    if (!s) return "";
    if (s === "yaml-anchors") return "YAML 锚点/引用（& / * / <<）";
    if (s === "depends_on-condition") return "带 condition 的 depends_on";
    if (s === "networks-options" || s === "networks-config") return "自定义网络驱动/参数";
    if (s === "command-multiline") return "多行块级 command";
    return s;
  };

  const PAIR_SPECS = {
    port: {
      leftHeader: "宿主机端口",
      rightHeader: "容器端口",
      sep: ":",
      leftPlaceholder: "8080",
      rightPlaceholder: "80",
      leftAria: "宿主机端口",
      rightAria: "容器端口",
    },
    volume: {
      leftHeader: "宿主机相对路径",
      rightHeader: "容器内路径",
      sep: ":",
      leftPlaceholder: "./data",
      rightPlaceholder: "/app/data",
      leftAria: "宿主机相对路径",
      rightAria: "容器内路径",
    },
    svcenv: {
      leftHeader: "服务变量名",
      rightHeader: "变量值或 ${VAR}",
      sep: "=",
      leftPlaceholder: "TZ",
      rightPlaceholder: "Asia/Shanghai",
      leftAria: "服务环境变量名",
      rightAria: "服务环境变量值",
    },
    env: {
      leftHeader: "变量名",
      rightHeader: "变量值",
      sep: "=",
      leftPlaceholder: "APP_ENV",
      rightPlaceholder: "production",
      leftAria: "环境变量名",
      rightAria: "环境变量值",
    },
  };

  const mountCreateFormWizard = (deps) => {
    const {
      modeSwitch,
      yamlPane,
      formPane,
      warningBox,
      warningResetBtn,
      warningBackBtn,
      serviceTabs,
      addServiceBtn,
      removeServiceBtn,
      serviceInput,
      containerNameInput,
      imageInput,
      restartSelect,
      commandInput,
      dependsOnInput,
      networksInput,
      topNetworksInput,
      portsList,
      addPortBtn,
      volumesList,
      addVolumeBtn,
      serviceEnvList,
      addServiceEnvBtn,
      envList,
      addEnvBtn,
      composeInput,
      envInput,
      onSyncYaml,
      onSyncEnv,
    } = deps;

    if (!modeSwitch || !formPane || !composeInput) {
      return {
        setMode() {},
        getMode: () => "yaml",
        reset() {},
        syncFromYaml() {},
      };
    }

    let mode = "yaml";
    let preservedEnvComments = [];
    let syncingEnv = false;
    let syncingYamlFromForm = false;
    let formProtected = false;
    let pendingTargetMode = "form";
    let servicesState = [defaultService("web")];
    let topNetworksState = [];
    let activeServiceIdx = 0;

    const setYamlControlsDisabled = (disabled) => {
      [
        serviceInput,
        containerNameInput,
        imageInput,
        restartSelect,
        commandInput,
        dependsOnInput,
        networksInput,
        topNetworksInput,
        addServiceBtn,
        addPortBtn,
        addVolumeBtn,
        addServiceEnvBtn,
      ].forEach((el) => {
        if (el) el.disabled = disabled;
      });
      if (removeServiceBtn) {
        removeServiceBtn.disabled = disabled || servicesState.length <= 1;
      }
      [serviceTabs, portsList, volumesList, serviceEnvList].forEach((container) => {
        if (!container) return;
        container.querySelectorAll("input, select, button").forEach((el) => {
          el.disabled = disabled;
        });
      });
    };

    const syncPairHeader = (container, kind) => {
      if (!container) return;
      const hasRows = container.querySelectorAll(".wizard-pair-row").length > 0;
      let header = container.querySelector(":scope > .wizard-pair-header");
      if (!hasRows) {
        if (header) header.remove();
        return;
      }
      if (!header) {
        const spec = PAIR_SPECS[kind] || PAIR_SPECS.port;
        header = document.createElement("div");
        header.className = "wizard-pair-header";
        header.setAttribute("aria-hidden", "true");
        const left = document.createElement("span");
        left.textContent = spec.leftHeader;
        const sep = document.createElement("span");
        sep.className = "wizard-pair-sep";
        sep.textContent = spec.sep;
        const right = document.createElement("span");
        right.textContent = spec.rightHeader;
        const act = document.createElement("span");
        header.append(left, sep, right, act);
        container.prepend(header);
      }
    };

    const addPairRow = (container, kind, initial = {}) => {
      if (!container) return;
      const spec = PAIR_SPECS[kind] || PAIR_SPECS.port;
      const row = document.createElement("div");
      row.className = "wizard-pair-row";
      row.dataset.wizardPair = kind;

      const leftInput = document.createElement("input");
      leftInput.type = "text";
      leftInput.className = "ui-input";
      leftInput.dataset.wizardField = (kind === "env" || kind === "svcenv") ? "env_key" : `${kind}_host`;
      leftInput.autocomplete = "off";
      leftInput.spellcheck = false;
      leftInput.value = (kind === "env" || kind === "svcenv") ? (initial.key || "") : (initial.host || "");
      leftInput.placeholder = spec.leftPlaceholder;
      leftInput.setAttribute("aria-label", spec.leftAria);

      const sep = document.createElement("span");
      sep.className = "wizard-pair-sep";
      sep.textContent = spec.sep;
      sep.setAttribute("aria-hidden", "true");

      const rightInput = document.createElement("input");
      rightInput.type = "text";
      rightInput.className = "ui-input";
      rightInput.dataset.wizardField = (kind === "env" || kind === "svcenv") ? "env_value" : `${kind}_target`;
      rightInput.autocomplete = "off";
      rightInput.spellcheck = false;
      if (kind === "port") {
        const protoSuffix = initial.proto && !/\/(tcp|udp)$/i.test(initial.container || "") ? `/${initial.proto}` : "";
        rightInput.value = `${initial.container || ""}${protoSuffix}`;
      } else if (kind === "env" || kind === "svcenv") {
        rightInput.value = initial.value ?? "";
      } else {
        rightInput.value = initial.container || "";
      }
      rightInput.placeholder = spec.rightPlaceholder;
      rightInput.setAttribute("aria-label", spec.rightAria);

      const onChange = kind === "env" ? syncWizardEnvToTextarea : syncFormToYaml;
      leftInput.addEventListener("input", onChange);
      rightInput.addEventListener("input", onChange);

      row.append(leftInput, sep, rightInput);

      if (kind === "volume") {
        const modeSelect = document.createElement("select");
        modeSelect.className = "ui-select wizard-volume-mode";
        modeSelect.dataset.wizardField = "volume_mode";
        modeSelect.setAttribute("aria-label", "挂载权限");
        [
          { value: "", label: "默认" },
          { value: "ro", label: "只读 :ro" },
          { value: "rw", label: "读写 :rw" },
        ].forEach((opt) => {
          const el = document.createElement("option");
          el.value = opt.value;
          el.textContent = opt.label;
          modeSelect.append(el);
        });
        if (initial.mode && !["", "ro", "rw"].includes(initial.mode)) {
          const customOpt = document.createElement("option");
          customOpt.value = initial.mode;
          customOpt.textContent = `:${initial.mode}`;
          modeSelect.append(customOpt);
        }
        modeSelect.value = initial.mode || "";
        modeSelect.addEventListener("change", onChange);
        row.append(modeSelect);
      }

      if (kind === "env") {
        const hintMeta = describeEnvKey(initial.key || "");
        if (hintMeta.kind === "secret" || hintMeta.kind === "path") {
          const genBtn = document.createElement("button");
          genBtn.type = "button";
          genBtn.className = "ui-btn ui-btn--secondary ui-btn--sm wizard-gen-secret";
          genBtn.textContent = "随机生成";
          genBtn.title = "生成密码学安全的随机强密钥";
          genBtn.addEventListener("click", () => {
            rightInput.value = generateStrongSecret(24, hintMeta.kind === "path" ? "path" : "alnum");
            onChange();
          });
          row.append(genBtn);
        }
      }

      const removeBtn = document.createElement("button");
      removeBtn.type = "button";
      removeBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
      removeBtn.textContent = "删除";
      removeBtn.addEventListener("click", () => {
        row.remove();
        syncPairHeader(container, kind);
        onChange();
      });

      row.append(removeBtn);
      container.append(row);
      syncPairHeader(container, kind);
    };

    const readActiveServiceFromInputs = () => {
      const readPortRows = () => Array.from(portsList ? portsList.querySelectorAll(".wizard-pair-row") : []).map((row) => {
        const inputs = row.querySelectorAll("input");
        const host = inputs[0] ? inputs[0].value.trim() : "";
        let container = inputs[1] ? inputs[1].value.trim() : "";
        let proto = "";
        const pm = container.match(/\/(tcp|udp)$/i);
        if (pm) {
          proto = pm[1].toLowerCase();
          container = container.slice(0, -pm[0].length);
        }
        return { host, container, proto };
      });
      const readVolumeRows = () => Array.from(volumesList ? volumesList.querySelectorAll(".wizard-pair-row") : []).map((row) => {
        const inputs = row.querySelectorAll("input");
        const modeSel = row.querySelector('select[data-wizard-field="volume_mode"]');
        return {
          host: inputs[0] ? inputs[0].value.trim() : "",
          container: inputs[1] ? inputs[1].value.trim() : "",
          mode: modeSel ? modeSel.value : "",
        };
      });
      const readSvcEnvRows = () => Array.from(serviceEnvList ? serviceEnvList.querySelectorAll(".wizard-pair-row") : []).map((row) => {
        const inputs = row.querySelectorAll("input");
        return {
          key: inputs[0] ? inputs[0].value.trim() : "",
          value: inputs[1] ? inputs[1].value : "",
          hasValue: true,
        };
      });
      const prev = servicesState[activeServiceIdx] || defaultService("web");
      const rawCmd = commandInput ? commandInput.value : prev.command;
      const depsVal = dependsOnInput
        ? dependsOnInput.value.split(/[,，\s]+/).map((s) => s.trim()).filter(Boolean)
        : prev.depends_on;
      const netsVal = networksInput
        ? networksInput.value.split(/[,，\s]+/).map((s) => s.trim()).filter(Boolean)
        : prev.networks;
      return {
        name: serviceInput ? serviceInput.value.trim() || prev.name || "web" : prev.name,
        image: imageInput ? imageInput.value.trim() : prev.image,
        container_name: containerNameInput ? containerNameInput.value.trim() : prev.container_name,
        restart: restartSelect ? restartSelect.value : prev.restart,
        command: rawCmd,
        commandMode: rawCmd.includes("\n") ? "list" : (prev.commandMode === "list" && rawCmd === prev.command ? "list" : "string"),
        ports: readPortRows(),
        volumes: readVolumeRows(),
        environment: serviceEnvList ? readSvcEnvRows() : prev.environment,
        depends_on: depsVal,
        networks: netsVal,
      };
    };

    const readFormState = () => {
      if (servicesState[activeServiceIdx]) {
        servicesState[activeServiceIdx] = readActiveServiceFromInputs();
      }
      if (topNetworksInput) {
        topNetworksState = topNetworksInput.value.split(/[,，\s]+/).map((s) => s.trim()).filter(Boolean);
      }
      return {
        services: servicesState,
        networks: topNetworksState,
      };
    };

    const renderServiceTabs = () => {
      if (!serviceTabs) return;
      serviceTabs.replaceChildren();
      servicesState.forEach((svc, idx) => {
        const btn = document.createElement("button");
        btn.type = "button";
        btn.className = "ui-segmented__btn wizard-service-tab";
        btn.dataset.wizardServiceIdx = String(idx);
        btn.setAttribute("aria-pressed", String(idx === activeServiceIdx));
        btn.textContent = svc.name || `service-${idx + 1}`;
        btn.addEventListener("click", () => {
          if (idx === activeServiceIdx) return;
          if (servicesState[activeServiceIdx]) {
            servicesState[activeServiceIdx] = readActiveServiceFromInputs();
          }
          activeServiceIdx = idx;
          renderActiveServiceInputs();
          renderServiceTabs();
        });
        serviceTabs.append(btn);
      });
      if (removeServiceBtn) {
        removeServiceBtn.disabled = servicesState.length <= 1;
      }
    };

    const renderActiveServiceInputs = () => {
      const svc = servicesState[activeServiceIdx] || defaultService("web");
      if (serviceInput) serviceInput.value = svc.name || "web";
      if (containerNameInput) containerNameInput.value = svc.container_name || "";
      if (imageInput) imageInput.value = svc.image || "";
      if (restartSelect) restartSelect.value = svc.restart || "unless-stopped";
      if (commandInput) commandInput.value = svc.command || "";
      if (dependsOnInput) dependsOnInput.value = (svc.depends_on || []).join(", ");
      if (networksInput) networksInput.value = (svc.networks || []).join(", ");
      if (topNetworksInput) topNetworksInput.value = topNetworksState.join(", ");

      if (portsList) {
        portsList.replaceChildren();
        (svc.ports || []).forEach((p) => addPairRow(portsList, "port", p));
        syncPairHeader(portsList, "port");
      }
      if (volumesList) {
        volumesList.replaceChildren();
        (svc.volumes || []).forEach((v) => addPairRow(volumesList, "volume", v));
        syncPairHeader(volumesList, "volume");
      }
      if (serviceEnvList) {
        serviceEnvList.replaceChildren();
        (svc.environment || []).forEach((e) => addPairRow(serviceEnvList, "svcenv", e));
        syncPairHeader(serviceEnvList, "svcenv");
      }
    };

    const readEnvRows = () => Array.from(envList ? envList.querySelectorAll(".wizard-pair-row") : []).map((row) => {
      const inputs = row.querySelectorAll("input");
      return {
        key: inputs[0] ? inputs[0].value.trim() : "",
        value: inputs[1] ? inputs[1].value : "",
      };
    });

    const fillEnvFromTextarea = () => {
      if (!envList || !envInput) return;
      const parsed = parseEnvForWizard(envInput.value);
      preservedEnvComments = parsed.comments;
      envList.replaceChildren();
      parsed.rows.forEach((row) => addPairRow(envList, "env", row));
      syncPairHeader(envList, "env");
    };

    const syncWizardEnvToTextarea = () => {
      if ((mode !== "form" && mode !== "split") || !envInput) return;
      syncingEnv = true;
      try {
        const serialized = serializeEnvFromWizard(readEnvRows(), preservedEnvComments);
        envInput.value = serialized;
        if (typeof onSyncEnv === "function") onSyncEnv(serialized);
      } finally {
        syncingEnv = false;
      }
    };

    const fillFormState = (state) => {
      servicesState = normalizeServiceList(state).map((s) => ({
        ...defaultService(s.name || "web"),
        ...s,
        ports: Array.isArray(s.ports) ? s.ports.map((p) => ({ ...p })) : [],
        volumes: Array.isArray(s.volumes) ? s.volumes.map((v) => ({ ...v })) : [],
        environment: Array.isArray(s.environment) ? s.environment.map((e) => ({ ...e })) : [],
        depends_on: Array.isArray(s.depends_on) ? [...s.depends_on] : [],
        networks: Array.isArray(s.networks) ? [...s.networks] : [],
      }));
      topNetworksState = Array.isArray(state?.networks) ? [...state.networks] : [];
      if (activeServiceIdx >= servicesState.length) activeServiceIdx = 0;
      renderServiceTabs();
      renderActiveServiceInputs();
      fillEnvFromTextarea();
    };

    const syncFormToYaml = () => {
      if ((mode !== "form" && mode !== "split") || formProtected) return;
      const state = readFormState();
      const activeTab = serviceTabs?.querySelector(`[data-wizard-service-idx="${activeServiceIdx}"]`);
      if (activeTab && servicesState[activeServiceIdx]) {
        activeTab.textContent = servicesState[activeServiceIdx].name || `service-${activeServiceIdx + 1}`;
      }
      const yaml = formToYaml(state);
      syncingYamlFromForm = true;
      composeInput.value = yaml;
      if (typeof onSyncYaml === "function") onSyncYaml(yaml);
      syncingYamlFromForm = false;
    };

    const syncGridLayout = () => {
      const grid = document.querySelector("#create-composer-grid");
      if (grid) grid.dataset.layout = mode;
    };

    const updateModeButtons = () => {
      modeSwitch.querySelectorAll("[data-create-mode]").forEach((btn) => {
        btn.setAttribute("aria-pressed", String(btn.dataset.createMode === mode));
      });
      syncGridLayout();
    };

    const updateWarningCopy = (unsupportedKeys) => {
      if (!warningBox) return;
      const p = warningBox.querySelector("p");
      if (!p) return;
      const labels = (Array.isArray(unsupportedKeys) ? unsupportedKeys : [])
        .map(formatUnsupportedFieldLabel)
        .filter(Boolean);
      if (labels.length) {
        p.textContent = `当前 YAML 包含可视化表单暂不支持的高级字段（${labels.join("、")}）。为避免丢失配置，请留在 YAML 模式编辑，或主动重置为表单。`;
      } else {
        p.textContent = "当前 YAML 缺少有效的 services 定义，请留在 YAML 模式编辑或重置为表单。";
      }
    };

    const setFormProtected = (nextProtected, unsupportedKeys = [], { keepWarning = false } = {}) => {
      formProtected = Boolean(nextProtected);
      if (formPane) {
        if (formProtected) {
          formPane.dataset.protected = "true";
          formPane.setAttribute("aria-disabled", "true");
        } else {
          delete formPane.dataset.protected;
          formPane.removeAttribute("aria-disabled");
        }
      }
      setYamlControlsDisabled(formProtected);
      if (formProtected) {
        pendingTargetMode = mode === "split" ? "split" : "form";
        updateWarningCopy(unsupportedKeys);
        if (warningBox) warningBox.hidden = false;
      } else if (!keepWarning && warningBox) {
        warningBox.hidden = true;
      }
    };

    const setMode = (nextMode, { forceReset = false } = {}) => {
      const target = nextMode === "form" ? "form" : (nextMode === "split" ? "split" : "yaml");
      const codeCol = document.querySelector("#create-code-column");
      if (target === "yaml") {
        mode = "yaml";
        setFormProtected(false);
        if (formPane) formPane.hidden = true;
        if (yamlPane) yamlPane.hidden = false;
        if (codeCol) codeCol.hidden = false;
        updateModeButtons();
        if (window.DockerAppEditor) window.DockerAppEditor.paintCodeEditor(composeInput);
        return;
      }

      const parsed = yamlToForm(composeInput.value);
      if (!parsed.supported && !forceReset) {
        setFormProtected(false, [], { keepWarning: true });
        pendingTargetMode = target;
        updateWarningCopy(parsed.unsupportedKeys);
        if (warningBox) warningBox.hidden = false;
        mode = "yaml";
        if (formPane) formPane.hidden = true;
        if (yamlPane) yamlPane.hidden = false;
        if (codeCol) codeCol.hidden = false;
        updateModeButtons();
        return;
      }
      setFormProtected(false);
      fillFormState(parsed.state);
      mode = target;
      if (formPane) formPane.hidden = false;
      if (yamlPane) yamlPane.hidden = target === "form";
      if (codeCol) codeCol.hidden = target === "form";
      updateModeButtons();
      if (target === "split" && window.DockerAppEditor) window.DockerAppEditor.paintCodeEditor(composeInput);
    };

    modeSwitch.addEventListener("click", (event) => {
      const btn = event.target.closest("[data-create-mode]");
      if (!btn) return;
      setMode(btn.dataset.createMode);
    });
    warningResetBtn?.addEventListener("click", () => {
      setFormProtected(false);
      setMode(pendingTargetMode || "form", { forceReset: true });
      syncFormToYaml();
    });
    warningBackBtn?.addEventListener("click", () => {
      setFormProtected(false);
      setMode("yaml");
    });

    addServiceBtn?.addEventListener("click", () => {
      if (formProtected) return;
      if (servicesState[activeServiceIdx]) {
        servicesState[activeServiceIdx] = readActiveServiceFromInputs();
      }
      const existing = new Set(servicesState.map((s) => s.name));
      let nextName = "worker";
      if (existing.has(nextName)) {
        let idx = 2;
        while (existing.has(`service-${idx}`)) idx += 1;
        nextName = `service-${idx}`;
      }
      servicesState.push(defaultService(nextName));
      activeServiceIdx = servicesState.length - 1;
      renderServiceTabs();
      renderActiveServiceInputs();
      syncFormToYaml();
      serviceInput?.focus();
    });

    removeServiceBtn?.addEventListener("click", () => {
      if (formProtected) return;
      if (servicesState.length <= 1) return;
      servicesState.splice(activeServiceIdx, 1);
      activeServiceIdx = Math.max(0, activeServiceIdx - 1);
      renderServiceTabs();
      renderActiveServiceInputs();
      syncFormToYaml();
    });

    serviceInput?.addEventListener("input", syncFormToYaml);
    containerNameInput?.addEventListener("input", syncFormToYaml);
    imageInput?.addEventListener("input", syncFormToYaml);
    restartSelect?.addEventListener("change", syncFormToYaml);
    commandInput?.addEventListener("input", syncFormToYaml);
    dependsOnInput?.addEventListener("input", syncFormToYaml);
    networksInput?.addEventListener("input", syncFormToYaml);
    topNetworksInput?.addEventListener("input", syncFormToYaml);
    addPortBtn?.addEventListener("click", () => { if (!formProtected) addPairRow(portsList, "port"); });
    addVolumeBtn?.addEventListener("click", () => { if (!formProtected) addPairRow(volumesList, "volume"); });
    addServiceEnvBtn?.addEventListener("click", () => { if (!formProtected) addPairRow(serviceEnvList, "svcenv"); });
    addEnvBtn?.addEventListener("click", () => addPairRow(envList, "env"));

    composeInput?.addEventListener("input", () => {
      if (mode === "split" && !syncingYamlFromForm) {
        const parsed = yamlToForm(composeInput.value);
        if (parsed.supported) {
          setFormProtected(false);
          fillFormState(parsed.state);
        } else {
          setFormProtected(true, parsed.unsupportedKeys);
        }
      }
    });
    envInput?.addEventListener("input", () => {
      if ((mode === "form" || mode === "split") && !syncingEnv) {
        fillEnvFromTextarea();
      }
    });

    return {
      setMode,
      getMode: () => mode,
      isProtected: () => formProtected,
      reset() {
        setFormProtected(false);
        preservedEnvComments = [];
        servicesState = [defaultService("web")];
        topNetworksState = [];
        activeServiceIdx = 0;
        if (portsList) portsList.replaceChildren();
        if (volumesList) volumesList.replaceChildren();
        if (serviceEnvList) serviceEnvList.replaceChildren();
        if (envList) envList.replaceChildren();
        setMode("yaml");
      },
      syncFromYaml() {
        if (mode === "form" || mode === "split") {
          const parsed = yamlToForm(composeInput.value);
          if (parsed.supported) {
            setFormProtected(false);
            fillFormState(parsed.state);
          } else if (mode === "split") {
            setFormProtected(true, parsed.unsupportedKeys);
          } else {
            setMode("yaml");
          }
        }
      },
    };
  };

  window.DockerAppComposeForm = {
    formToYaml,
    yamlToForm,
    stripEnvValuesToKeys,
    formatEnvPlaceholders,
    parseEnvForWizard,
    serializeEnvFromWizard,
    generateStrongSecret,
    describeEnvKey,
    extractComposeHostPorts,
    suggestFreePort,
    replaceComposeHostPort,
    mountCreateFormWizard,
  };
})();
