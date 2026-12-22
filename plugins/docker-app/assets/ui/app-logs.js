// docker-app container logs diagnostics terminal, ANSI renderer, search/regex & polling.
const fillLogServices = (app) => {
  const services = Array.isArray(app.services) ? app.services : [];
  const previous = logsService ? logsService.value : "";
  if (!logsService) return;
  logsService.replaceChildren();
  if (services.length > 1) {
    const allOption = document.createElement("option");
    allOption.value = ALL_SERVICES_LOG_TARGET;
    allOption.textContent = "全部服务";
    logsService.append(allOption);
  }
  services.forEach((name) => {
    const option = document.createElement("option");
    option.value = name;
    option.textContent = name;
    logsService.append(option);
  });
  const allowed = (val) => val && (services.includes(val) || (services.length > 1 && val === ALL_SERVICES_LOG_TARGET));
  if (pendingLogService && allowed(pendingLogService)) {
    logsService.value = pendingLogService;
    pendingLogService = "";
  } else if (allowed(previous)) {
    logsService.value = previous;
  } else if (services.length) {
    logsService.value = services[0];
  }
};

const openServiceLogs = async (serviceName) => {
  const name = String(serviceName || "").trim();
  if (!name) return;
  pendingLogService = name;
  if (logsService && Array.from(logsService.options).some((opt) => opt.value === name)) {
    logsService.value = name;
    pendingLogService = "";
  }
  await setDetailSection("logs");
};

const stopLogPolling = () => {
  logsSeq += 1;
  if (logsTimer) {
    clearTimeout(logsTimer);
    logsTimer = null;
  }
  if (logsAbortController) {
    logsAbortController.abort();
    logsAbortController = null;
  }
  logsInFlight = false;
};

let logsLastRead = "";
const logsOptionsToggle = document.querySelector("#logs-options-toggle");
const logsOptions = document.querySelector("#logs-options");
const logsOptionsSummary = document.querySelector("#logs-options-summary");
const syncLogOptions = () => {
  const active = [];
  if (logsTail !== 200) active.push(logsTailSelect.selectedOptions[0]?.textContent);
  if (logsSince) active.push(logsSinceSelect.selectedOptions[0]?.textContent);
  if (logsUntil) active.push(`截止 ${logsUntilSelect.selectedOptions[0]?.textContent}`);
  if (logsTimestamps) active.push(logsTimestampsBtn.textContent);
  if (logsColor) active.push(logsColorBtn.textContent);
  if (logsJsonMode) active.push(logsJsonBtn.textContent);
  if (logsRefreshMs !== LOG_REFRESH_MS) active.push(logsRefreshIntervalSelect.selectedOptions[0]?.textContent);
  if (logsExcludeQuery) active.push(`排除：${logsExcludeQuery}`);
  logsOptionsSummary.replaceChildren();
  for (const label of active) {
    if (logsOptionsSummary.childNodes.length) logsOptionsSummary.append(" · ");
    const option = document.createElement("span");
    option.textContent = label;
    logsOptionsSummary.append(option);
  }
  logsOptionsSummary.hidden = !logsOptions.hidden || !active.length;
};
logsOptionsToggle.addEventListener("click", () => {
  logsOptions.hidden = !logsOptions.hidden;
  logsOptionsToggle.setAttribute("aria-expanded", String(!logsOptions.hidden));
  logsOptionsToggle.textContent = logsOptions.hidden ? "更多选项" : "收起选项";
  syncLogOptions();
});

const setLogsState = (text, isError) => {
  if (!logsStatus) return;
  syncLogOptions();
  logsStatus.textContent = logsLastRead && isError ? `${text} · 最近读取 ${logsLastRead}` : text;
  logsStatus.dataset.error = isError ? "true" : "false";
};

// R7: following the newest line is explicit. The toggle and the scroll
// position agree, so reading back through the buffer never jumps.
let logsUnreadCount = 0;
let logsSelectionPaused = false;
let logsPendingRawText = null;
let logsPendingTruncated = false;

const countLogLines = (text) => {
  const norm = String(text || "").replace(/\n$/, "");
  return norm ? norm.split("\n").length : 0;
};

const hasLogsSelection = () => {
  if (!logsView || typeof window.getSelection !== "function") return false;
  const sel = window.getSelection();
  if (!sel || sel.isCollapsed || sel.rangeCount === 0) return false;
  const anchor = sel.anchorNode;
  const focus = sel.focusNode;
  return Boolean((anchor && logsView.contains(anchor)) || (focus && logsView.contains(focus)));
};

const isLogsScrolledUp = () => {
  if (!logsShell) return false;
  return (logsShell.scrollHeight - logsShell.scrollTop - logsShell.clientHeight) > 48;
};

const syncLogsJumpLatest = () => {
  if (!logsJumpLatestBtn) return;
  const shouldShow = Boolean(
    logsContextCurrent()
    && logsLoaded
    && (logsRawText || logsPendingRawText)
    && (!logsFollowing || logsUnreadCount > 0 || logsSelectionPaused)
    && (isLogsScrolledUp() || logsUnreadCount > 0 || logsSelectionPaused),
  );
  logsJumpLatestBtn.hidden = !shouldShow;
  if (!shouldShow) return;
  logsJumpLatestBtn.textContent = logsUnreadCount > 0
    ? `↓ 跳转最新（+${logsUnreadCount} 行）`
    : "↓ 跳转最新";
};

const flushPendingLogsSnapshot = () => {
  if (logsPendingRawText === null) return false;
  logsRawText = logsPendingRawText;
  logsTruncated = logsPendingTruncated;
  logsPendingRawText = null;
  logsPendingTruncated = false;
  if (logsView) {
    logsView.textContent = logsRawText;
    logsView.dataset.error = "false";
  }
  paintLogsView();
  return true;
};

const syncLogsFollow = () => {
  if (logsFollowing) {
    logsSelectionPaused = false;
    logsUnreadCount = 0;
    flushPendingLogsSnapshot();
  }
  if (logsFollow) {
    logsFollow.setAttribute("aria-pressed", String(logsFollowing));
    logsFollow.textContent = logsFollowing ? "跟随最新" : "已暂停跟随";
  }
  syncLogsJumpLatest();
};

const syncLogsWrap = () => {
  if (logsWrapBtn) {
    logsWrapBtn.setAttribute("aria-pressed", String(logsWrap));
    logsWrapBtn.textContent = logsWrap ? "自动换行" : "单行滚动";
  }
  if (logsView) logsView.classList.toggle("logs-terminal--nowrap", !logsWrap);
};

const setLogsFullscreen = (next) => {
  const target = Boolean(next);
  if (logsFullscreen === target) return;
  logsFullscreen = target;
  if (logsPanel) logsPanel.classList.toggle("is-fullscreen", logsFullscreen);
  document.body.classList.toggle("logs-fullscreen-open", logsFullscreen);
  if (logsFullscreenBtn) {
    logsFullscreenBtn.setAttribute("aria-pressed", String(logsFullscreen));
    logsFullscreenBtn.setAttribute("aria-label", logsFullscreen ? "退出全屏日志" : "全屏查看日志");
    logsFullscreenBtn.title = logsFullscreen ? "退出全屏日志（Esc）" : "全屏查看日志";
    const iconUse = logsFullscreenBtn.querySelector("use");
    if (iconUse) iconUse.setAttribute("href", logsFullscreen ? "#i-minimize" : "#i-maximize");
    const span = logsFullscreenBtn.querySelector("span");
    if (span) span.textContent = logsFullscreen ? "退出全屏" : "全屏";
  }
};

const scrollLogsToEnd = ({ smooth = false } = {}) => {
  if (!logsShell) return;
  const behavior = smooth && !window.matchMedia("(prefers-reduced-motion: reduce)").matches ? "smooth" : "auto";
  if (typeof logsShell.scrollTo === "function") logsShell.scrollTo({ top: logsShell.scrollHeight, behavior });
  else logsShell.scrollTop = logsShell.scrollHeight;
};

const LOG_CONTROLS_RE = /\x1b(?:\[([0-?]*)([ -/]*)([@-~])|\][^\x07\x1b]*(?:\x07|\x1b\\|$)|[@-_])|[\x00-\x08\x0b-\x1f\x7f]/g;
const stripLogControls = (text) => String(text || "").replace(LOG_CONTROLS_RE, "");

// R7: the terminal paints one block-level row per line, so the painted DOM has
// no line breaks of its own. Copy and download rebuild the snapshot row by row,
// which keeps the line breaks and timestamps the reader sees and never carries
// terminal styling into the clipboard or the downloaded log file.
const logsSnapshotText = () => {
  if (!logsView) return "";
  const rows = Array.from(logsView.querySelectorAll(".log-line"));
  if (!rows.length) return "";
  return rows.map((row) => (row.dataset.copyText !== undefined ? row.dataset.copyText : (row.textContent === " " ? "" : row.textContent))).join("\n");
};

const logsFullPlainText = () => {
  if (!logsRawText) return "";
  return stripLogControls(logsRawText.replace(/\n$/, ""));
};

const logsFilterActive = () => Boolean(
  logsLevelFilter !== "all"
  || (logsExcludeQuery && !compileLogsExcludeMatcher().invalid)
  || (logsSearchQuery && logsMatchesOnly && !compileLogsMatcher().invalid)
);

const logsFileName = (filtered = false) => {
  const app = detailApp ? detailApp.id : "app";
  const rawService = logsService && logsService.value ? logsService.value : "logs";
  const service = rawService === ALL_SERVICES_LOG_TARGET ? "all-services" : rawService;
  return `${app}-${service}${filtered ? "-filtered" : ""}.log`;
};

const escapeLogRegExp = (value) => String(value || "").replace(/[.*+?^${}()|[\]\\]/g, "\\$&");

const compileLogsPattern = (query) => {
  if (!query) return { regex: null, invalid: false };
  try {
    const source = logsSearchRegex ? query : escapeLogRegExp(query);
    return { regex: new RegExp(source, "gi"), invalid: false };
  } catch (_error) {
    return { regex: null, invalid: true };
  }
};

const compileLogsMatcher = () => compileLogsPattern(logsSearchQuery);
const compileLogsExcludeMatcher = () => compileLogsPattern(logsExcludeQuery);

const parseKeyValueQuery = (query) => {
  if (!query || logsSearchRegex) return null;
  const idx = query.indexOf("=");
  if (idx <= 0 || idx === query.length - 1) return null;
  const key = query.slice(0, idx).trim();
  const val = query.slice(idx + 1).trim();
  if (!key || !val || /\s/.test(key)) return null;
  return { key: key.toLowerCase(), value: val.toLowerCase() };
};

const extractStructuredJsonLine = (plain, _allServicesMode) => {
  let service = "";
  let prefixTime = "";
  let rest = String(plain || "");
  const leadingTime = rest.match(/^(\d{4}-\d{2}-\d{2}[T ][\d:.Z+-]+)\s+(.*)$/);
  if (leadingTime) {
    prefixTime = leadingTime[1];
    rest = leadingTime[2];
  }
  const svcMatch = rest.match(/^([A-Za-z0-9_.-]+)\s*\|\s?(.*)$/);
  if (svcMatch) {
    service = svcMatch[1];
    rest = svcMatch[2];
  }
  const timeMatch = rest.match(/^(\d{4}-\d{2}-\d{2}[T ][\d:.Z+-]+)\s+(.*)$/);
  if (timeMatch) {
    prefixTime = timeMatch[1];
    rest = timeMatch[2];
  }
  const trimmed = rest.trim();
  if (!trimmed.startsWith("{") || !trimmed.endsWith("}")) return null;
  try {
    const parsed = JSON.parse(trimmed);
    if (!parsed || typeof parsed !== "object" || Array.isArray(parsed)) return null;
    return { service, prefixTime, obj: parsed };
  } catch (_err) {
    return null;
  }
};

const formatJsonScalarValue = (val) => {
  if (val === null) return "null";
  if (val === undefined) return "";
  if (typeof val === "string") return val;
  if (typeof val === "number" || typeof val === "boolean") return String(val);
  try {
    return JSON.stringify(val);
  } catch (_err) {
    return String(val);
  }
};

const jsonObjMatchesKV = (obj, kv) => {
  if (!obj || !kv) return false;
  for (const [k, v] of Object.entries(obj)) {
    if (k.toLowerCase() === kv.key) {
      const formatted = formatJsonScalarValue(v).toLowerCase();
      if (formatted === kv.value || formatted.includes(kv.value)) return true;
    }
  }
  return false;
};

const detectJsonLogLevel = (obj) => {
  const raw = String(obj.level ?? obj.severity ?? obj.lvl ?? "").trim().toLowerCase();
  if (!raw) return "";
  if (/^(error|err|fatal|panic|crit|critical|emerg)$/.test(raw)) return "error";
  if (/^(warn|warning)$/.test(raw)) return "warn";
  if (/^(debug|trace)$/.test(raw)) return "debug";
  if (/^(info|notice)$/.test(raw)) return "info";
  return "";
};

const applyLogFieldFilter = (key, rawVal) => {
  const val = formatJsonScalarValue(rawVal).trim();
  if (!key || !val) return;
  const token = `${key}=${val}`;
  logsSearchRegex = false;
  logsSearchQuery = token;
  if (logsSearchInput) logsSearchInput.value = token;
  logsActiveMatchIndex = -1;
  paintLogsView();
};

const logsExpandedJsonLines = new Set();

const renderJsonLogRow = (row, parsed, regex, lineKey) => {
  const { service, prefixTime, obj } = parsed;
  row.classList.add("log-line--json");
  const head = document.createElement("span");
  head.className = "log-json-head";

  const toggleBtn = document.createElement("button");
  toggleBtn.type = "button";
  toggleBtn.className = "log-json-toggle";
  const expanded = logsExpandedJsonLines.has(lineKey);
  toggleBtn.setAttribute("aria-expanded", String(expanded));
  toggleBtn.setAttribute("aria-label", expanded ? "收起 JSON 详情" : "展开 JSON 详情");
  toggleBtn.textContent = expanded ? "▾" : "▸";
  head.append(toggleBtn);

  if (service) {
    const badge = document.createElement("span");
    badge.className = "log-service-badge";
    badge.dataset.tone = serviceBadgeTone(service);
    appendHighlightedText(badge, service, regex);
    head.append(badge);
  }

  const timeVal = prefixTime || formatJsonScalarValue(obj.time ?? obj.ts ?? obj.timestamp ?? "");
  if (timeVal) {
    const stamp = document.createElement("span");
    stamp.className = "log-time";
    appendHighlightedText(stamp, timeVal, regex);
    head.append(stamp);
  }

  const lvlRaw = obj.level ?? obj.severity ?? obj.lvl;
  if (lvlRaw !== undefined && lvlRaw !== null && String(lvlRaw).trim() !== "") {
    const lvlKey = obj.level !== undefined ? "level" : (obj.severity !== undefined ? "severity" : "lvl");
    const lvlText = String(lvlRaw).trim();
    const lvlBtn = document.createElement("button");
    lvlBtn.type = "button";
    lvlBtn.className = "log-json-pill log-json-pill--level";
    lvlBtn.dataset.level = detectJsonLogLevel(obj) || "info";
    lvlBtn.dataset.logJsonFilter = `${lvlKey}=${lvlText}`;
    lvlBtn.title = `点击按 ${lvlKey}=${lvlText} 筛选`;
    appendHighlightedText(lvlBtn, lvlText, regex);
    lvlBtn.addEventListener("click", (e) => {
      e.stopPropagation();
      applyLogFieldFilter(lvlKey, lvlText);
    });
    head.append(lvlBtn);
  }

  const msgVal = obj.msg ?? obj.message ?? "";
  if (msgVal !== undefined && msgVal !== null && String(msgVal) !== "") {
    const msgSpan = document.createElement("span");
    msgSpan.className = "log-json-msg";
    appendHighlightedText(msgSpan, formatJsonScalarValue(msgVal), regex);
    head.append(msgSpan);
  }

  const skipKeys = new Set(["level", "severity", "lvl", "msg", "message", "time", "ts", "timestamp"]);
  const priorityKeys = ["status", "err", "error", "module", "component", "service", "method", "path", "code"];
  const allExtraKeys = Object.keys(obj).filter((k) => !skipKeys.has(k));
  allExtraKeys.sort((a, b) => {
    const ia = priorityKeys.indexOf(a.toLowerCase());
    const ib = priorityKeys.indexOf(b.toLowerCase());
    if (ia !== -1 || ib !== -1) return (ia === -1 ? 99 : ia) - (ib === -1 ? 99 : ib);
    return 0;
  });

  allExtraKeys.slice(0, 4).forEach((key) => {
    const valText = formatJsonScalarValue(obj[key]);
    const chipBtn = document.createElement("button");
    chipBtn.type = "button";
    chipBtn.className = "log-json-pill";
    chipBtn.dataset.logJsonFilter = `${key}=${valText}`;
    chipBtn.title = `点击按 ${key}=${valText} 筛选`;
    const kEl = document.createElement("span");
    kEl.className = "log-json-pill__k";
    kEl.textContent = `${key}=`;
    const vEl = document.createElement("span");
    vEl.className = "log-json-pill__v";
    appendHighlightedText(vEl, valText.length > 48 ? `${valText.slice(0, 48)}…` : valText, regex);
    chipBtn.append(kEl, vEl);
    chipBtn.addEventListener("click", (e) => {
      e.stopPropagation();
      applyLogFieldFilter(key, valText);
    });
    head.append(chipBtn);
  });

  if (allExtraKeys.length > 4) {
    const more = document.createElement("span");
    more.className = "log-json-more";
    more.textContent = `+${allExtraKeys.length - 4}`;
    head.append(more);
  }

  row.append(head);

  const detail = document.createElement("div");
  detail.className = "log-json-detail";
  detail.hidden = !expanded;

  const populateDetail = () => {
    if (detail.childElementCount > 0) return;
    const dl = document.createElement("dl");
    dl.className = "log-json-kv";
    Object.entries(obj).forEach(([k, v]) => {
      const dt = document.createElement("dt");
      dt.textContent = k;
      const dd = document.createElement("dd");
      const valText = formatJsonScalarValue(v);
      const valBtn = document.createElement("button");
      valBtn.type = "button";
      valBtn.className = "log-json-kv__btn";
      valBtn.dataset.logJsonFilter = `${k}=${valText}`;
      valBtn.title = `点击按 ${k}=${valText} 筛选`;
      appendHighlightedText(valBtn, valText, regex);
      valBtn.addEventListener("click", (e) => {
        e.stopPropagation();
        applyLogFieldFilter(k, valText);
      });
      dd.append(valBtn);
      dl.append(dt, dd);
    });
    detail.append(dl);
  };

  if (expanded) populateDetail();

  const toggleExpand = () => {
    const next = detail.hidden;
    if (next) {
      logsExpandedJsonLines.add(lineKey);
      populateDetail();
    } else {
      logsExpandedJsonLines.delete(lineKey);
    }
    detail.hidden = !next;
    toggleBtn.setAttribute("aria-expanded", String(next));
    toggleBtn.setAttribute("aria-label", next ? "收起 JSON 详情" : "展开 JSON 详情");
    toggleBtn.textContent = next ? "▾" : "▸";
  };

  toggleBtn.addEventListener("click", (e) => {
    e.stopPropagation();
    toggleExpand();
  });
  head.addEventListener("click", (e) => {
    if (e.target instanceof HTMLElement && e.target.closest("button")) return;
    toggleExpand();
  });

  row.append(detail);
};

const serviceBadgeTone = (serviceName) => {
  const name = String(serviceName || "");
  let hash = 0;
  for (let i = 0; i < name.length; i += 1) hash = ((hash * 31) + name.charCodeAt(i)) >>> 0;
  return String(hash % 6);
};

const appendHighlightedText = (parent, text, regex, styleFn) => {
  if (!text) return false;
  if (!regex) {
    if (styleFn) {
      const span = document.createElement("span");
      span.textContent = text;
      styleFn(span);
      parent.append(span);
    } else {
      parent.append(document.createTextNode(text));
    }
    return false;
  }
  regex.lastIndex = 0;
  let matched = false;
  let lastIndex = 0;
  let m;
  while ((m = regex.exec(text)) !== null) {
    const piece = m[0];
    if (piece.length === 0) {
      regex.lastIndex = m.index + 1;
      if (regex.lastIndex > text.length) break;
      continue;
    }
    matched = true;
    if (m.index > lastIndex) {
      const before = text.slice(lastIndex, m.index);
      if (styleFn) {
        const span = document.createElement("span");
        span.textContent = before;
        styleFn(span);
        parent.append(span);
      } else {
        parent.append(document.createTextNode(before));
      }
    }
    const mark = document.createElement("mark");
    mark.className = "log-hit";
    mark.textContent = piece;
    if (styleFn) styleFn(mark);
    parent.append(mark);
    lastIndex = m.index + piece.length;
  }
  if (lastIndex < text.length) {
    const tail = text.slice(lastIndex);
    if (styleFn) {
      const span = document.createElement("span");
      span.textContent = tail;
      styleFn(span);
      parent.append(span);
    } else {
      parent.append(document.createTextNode(tail));
    }
  }
  return matched;
};

const logPalette = ["#1e293b", "#f87171", "#4ade80", "#facc15", "#60a5fa", "#e879f9", "#22d3ee", "#e2e8f0", "#94a3b8", "#fca5a5", "#86efac", "#fde68a", "#93c5fd", "#f0abfc", "#67e8f9", "#ffffff"];
const logIndexedColor = (index) => {
  if (index < 16) return logPalette[index];
  if (index >= 232) return `rgb(${Array(3).fill(8 + (index - 232) * 10).join(",")})`;
  const value = index - 16;
  const channel = (n) => n ? 55 + n * 40 : 0;
  return `rgb(${channel(Math.floor(value / 36))},${channel(Math.floor(value / 6) % 6)},${channel(value % 6)})`;
};
const applyLogSGR = (params, state) => {
  const codes = params.split(";").map((value) => Number(value || 0));
  for (let i = 0; i < codes.length; i++) {
    const code = codes[i];
    if (code === 0) { for (const key of Object.keys(state)) delete state[key]; }
    else if (code === 1) state.bold = true;
    else if (code === 2) state.dim = true;
    else if (code === 3) state.italic = true;
    else if (code === 4) state.underline = true;
    else if (code === 22) { delete state.bold; delete state.dim; }
    else if (code === 23) delete state.italic;
    else if (code === 24) delete state.underline;
    else if (code === 39) delete state.fg;
    else if (code === 49) delete state.bg;
    else if (code >= 30 && code <= 37) state.fg = logPalette[code - 30];
    else if (code >= 90 && code <= 97) state.fg = logPalette[code - 90 + 8];
    else if (code >= 40 && code <= 47) state.bg = logPalette[code - 40];
    else if (code >= 100 && code <= 107) state.bg = logPalette[code - 100 + 8];
    else if (code === 38 || code === 48) {
      const key = code === 38 ? "fg" : "bg";
      const mode = codes[++i];
      const size = mode === 5 ? 1 : mode === 2 ? 3 : 0;
      const values = codes.slice(i + 1, i + 1 + size);
      if (size && values.length === size && values.every((n) => Number.isInteger(n) && n >= 0 && n <= 255)) {
        state[key] = mode === 5 ? logIndexedColor(values[0]) : `rgb(${values.join(",")})`;
      }
      i += size;
    }
  }
};

const advanceLogANSIState = (line, state) => {
  if (!line || !line.includes("\x1b")) return;
  for (const match of line.matchAll(LOG_CONTROLS_RE)) {
    if (match[3] !== "m" || match[2] || !/^[\d;]*$/.test(match[1])) continue;
    applyLogSGR(match[1], state);
  }
};

const appendLogANSI = (node, line, state, highlightRegex = null) => {
  const applyStyle = (el) => {
    if (state.fg) el.style.color = state.fg;
    if (state.bg) el.style.backgroundColor = state.bg;
    if (state.bold) el.style.fontWeight = "700";
    if (state.dim) el.style.opacity = "0.7";
    if (state.italic) el.style.fontStyle = "italic";
    if (state.underline) el.style.textDecoration = "underline";
  };
  const append = (text) => {
    if (!text) return;
    appendHighlightedText(node, text, highlightRegex, applyStyle);
  };
  // Only SGR changes presentation. OSC links, cursor movement and other
  // terminal commands are discarded; log content always stays a text node.
  let start = 0;
  for (const match of line.matchAll(LOG_CONTROLS_RE)) {
    append(line.slice(start, match.index));
    start = match.index + match[0].length;
    if (match[3] !== "m" || match[2] || !/^[\d;]*$/.test(match[1])) continue;
    applyLogSGR(match[1], state);
  }
  append(line.slice(start));
};

const syncLogsMatchNav = () => {
  const hasQuery = Boolean(logsSearchQuery);
  const total = logsMatchedRows.length;
  if (logsMatchCount) {
    if (!hasQuery || logsSearchInput?.getAttribute("aria-invalid") === "true") {
      logsMatchCount.hidden = true;
      logsMatchCount.textContent = "";
    } else {
      logsMatchCount.hidden = false;
      logsMatchCount.textContent = total > 0
        ? `命中 ${logsActiveMatchIndex + 1} / ${total}`
        : "0 条匹配";
    }
  }
  if (logsMatchPrev) {
    logsMatchPrev.hidden = total === 0;
    logsMatchPrev.disabled = total === 0;
  }
  if (logsMatchNext) {
    logsMatchNext.hidden = total === 0;
    logsMatchNext.disabled = total === 0;
  }
};

// Scroll the terminal independently so the search controls stay in reach.
const revealLogRow = (row) => {
  logsScrollingByReader = false;
  logsFollowing = false;
  if (logsShell) {
    const viewport = logsShell.getBoundingClientRect();
    const line = row.getBoundingClientRect();
    logsShell.scrollTop += line.top - viewport.top - Math.max(0, (viewport.height - line.height) / 2);
  }
  syncLogsFollow();
  row.scrollIntoView({ block: "nearest", inline: "nearest" });
};

const jumpLogsMatch = (delta) => {
  if (!logsMatchedRows.length) return;
  if (logsActiveMatchIndex >= 0 && logsMatchedRows[logsActiveMatchIndex]) {
    logsMatchedRows[logsActiveMatchIndex].classList.remove("is-current-match");
  }
  logsActiveMatchIndex = (logsActiveMatchIndex + delta + logsMatchedRows.length) % logsMatchedRows.length;
  const target = logsMatchedRows[logsActiveMatchIndex];
  if (target) {
    target.classList.add("is-current-match");
    revealLogRow(target);
  }
  syncLogsMatchNav();
};

const syncLogsFilterControls = (totalLines, shownLines) => {
  syncLogOptions();
  const filtered = logsFilterActive();
  if (logsTruncatedBanner) logsTruncatedBanner.hidden = !logsTruncated;
  if (logsFilterBanner && logsFilterSummary) {
    if (filtered) {
      logsFilterSummary.textContent = `已筛选 ${shownLines} / ${totalLines} 行`;
      logsFilterBanner.hidden = false;
    } else {
      logsFilterSummary.textContent = "";
      logsFilterBanner.hidden = true;
    }
  }
  if (logsCopy) logsCopy.textContent = filtered ? "复制筛选" : "复制";
  if (logsCopyFull) logsCopyFull.hidden = !filtered;
  if (logsDownload) logsDownload.textContent = filtered ? "下载筛选" : "下载";
  if (logsDownloadFull) logsDownloadFull.hidden = !filtered;
  if (logsLevelFilterNode) {
    logsLevelFilterNode.querySelectorAll("[data-logs-level]").forEach((btn) => {
      btn.setAttribute("aria-pressed", String(btn.dataset.logsLevel === logsLevelFilter));
    });
  }
  if (logsRegexBtn) logsRegexBtn.setAttribute("aria-pressed", String(logsSearchRegex));
  if (logsMatchesOnlyBtn) logsMatchesOnlyBtn.setAttribute("aria-pressed", String(logsMatchesOnly));
  if (logsContextLinesSelect) {
    logsContextLinesSelect.hidden = !logsMatchesOnly;
    logsContextLinesSelect.value = String(logsContextLines);
  }
  if (logsJsonBtn) logsJsonBtn.setAttribute("aria-pressed", String(logsJsonMode));
};

const updateLogsLevelCounts = (counts) => {
  if (!logsLevelFilterNode) return;
  ["all", "error", "warn"].forEach((key) => {
    const node = logsLevelFilterNode.querySelector(`[data-logs-level-count="${key}"]`);
    if (node) node.textContent = String(counts[key] || 0);
  });
};

const paintLogsView = () => {
  if (!logsView) return;
  const raw = logsRawText;
  const { regex, invalid } = compileLogsMatcher();
  const { regex: excludeRegex, invalid: excludeInvalid } = compileLogsExcludeMatcher();
  const kvQuery = parseKeyValueQuery(logsSearchQuery);
  const anyInvalid = invalid || excludeInvalid;
  if (logsRegexError) {
    logsRegexError.hidden = !anyInvalid;
    if (anyInvalid) {
      const message = invalid && excludeInvalid ? "搜索和排除的正则表达式均无效"
        : excludeInvalid ? "排除正则表达式无效，请检查更多选项" : "搜索正则表达式无效";
      if (logsRegexError.textContent !== message) logsRegexError.textContent = message;
    }
  }
  if (logsSearchInput) {
    if (invalid) logsSearchInput.setAttribute("aria-invalid", "true");
    else logsSearchInput.removeAttribute("aria-invalid");
  }
  if (logsExcludeInput) {
    if (excludeInvalid) logsExcludeInput.setAttribute("aria-invalid", "true");
    else logsExcludeInput.removeAttribute("aria-invalid");
  }
  const previousMatchIndex = logsActiveMatchIndex;
  logsMatchedRows = [];
  logsActiveMatchIndex = -1;
  syncLogsWrap();
  if (!raw) {
    logsView.replaceChildren();
    updateLogsLevelCounts({ all: 0, error: 0, warn: 0 });
    syncLogsFilterControls(0, 0);
    syncLogsMatchNav();
    if (logsEmpty) {
      logsEmpty.textContent = "当前服务的快照没有日志。";
      logsEmpty.hidden = !logsLoaded;
    }
    return;
  }
  const allServicesMode = logsService && logsService.value === ALL_SERVICES_LOG_TARGET;
  const frag = document.createDocumentFragment();
  const ansi = {};
  const lines = raw.replace(/\n$/, "").split("\n");
  const counts = { all: lines.length, error: 0, warn: 0 };

  // Pass 1: classify each line (level, JSON structure, exclude, search match)
  const metaList = lines.map((line, idx) => {
    const plain = stripLogControls(line);
    const parsedJson = (logsJsonMode || kvQuery) ? extractStructuredJsonLine(plain, allServicesMode) : null;
    const lower = plain.toLowerCase();
    let level = parsedJson ? detectJsonLogLevel(parsedJson.obj) : "";
    if (!level) {
      if (/\b(error|fatal|panic|fail|failed|exception|err)\b/.test(lower)) level = "error";
      else if (/\b(warn|warning)\b/.test(lower)) level = "warn";
      else if (/\b(ready|started|listening)\b/.test(lower)) level = "ok";
      else if (/\b(debug|trace)\b/.test(lower)) level = "debug";
      else if (/\binfo\b/.test(lower)) level = "info";
    }
    if (level === "error") counts.error += 1;
    else if (level === "warn") counts.warn += 1;

    let excluded = false;
    if (excludeRegex) {
      excludeRegex.lastIndex = 0;
      const probe = excludeRegex.exec(plain);
      excluded = Boolean(probe && probe[0].length > 0);
      excludeRegex.lastIndex = 0;
    }

    let searchHit = false;
    if (regex) {
      regex.lastIndex = 0;
      const probe = regex.exec(plain);
      searchHit = Boolean(probe && probe[0].length > 0);
      regex.lastIndex = 0;
      if (!searchHit && kvQuery && parsedJson) {
        searchHit = jsonObjMatchesKV(parsedJson.obj, kvQuery);
      }
    }

    const levelVisible = logsLevelFilter === "all" || level === logsLevelFilter;
    const directVisible = !excluded && levelVisible && (!regex || !logsMatchesOnly || searchHit);
    return { idx, line, plain, parsedJson, level, excluded, searchHit, directVisible, isContext: false };
  });

  // Pass 1b: apply ±context lines when Matches-Only mode is active
  if (logsMatchesOnly && regex && logsContextLines > 0) {
    const hitIndices = [];
    metaList.forEach((m) => {
      if (m.directVisible && m.searchHit) hitIndices.push(m.idx);
    });
    hitIndices.forEach((center) => {
      const start = Math.max(0, center - logsContextLines);
      const end = Math.min(metaList.length - 1, center + logsContextLines);
      for (let i = start; i <= end; i += 1) {
        if (!metaList[i].directVisible && !metaList[i].excluded) {
          metaList[i].isContext = true;
        }
      }
    });
  }

  let shownLines = 0;
  let lastErrorRow = null;
  metaList.forEach((item) => {
    const { idx, line, parsedJson, level, searchHit, directVisible, isContext } = item;
    const visible = directVisible || isContext;

    // Advance ANSI state even for filtered-out lines so cross-line colors stay faithful.
    const lineHasANSI = line.includes("\x1b") || Object.keys(ansi).length > 0;
    const row = document.createElement("span");
    row.className = isContext ? "log-line log-line--context" : "log-line";
    row.dataset.line = String(idx + 1);
    if (level) row.dataset.level = level;

    if (logsJsonMode && parsedJson) {
      if (line.includes("\x1b")) advanceLogANSIState(line, ansi);
      row.dataset.copyText = item.plain;
      renderJsonLogRow(row, parsedJson, regex, `${idx}:${item.plain.slice(0, 64)}`);
    } else {
      const svcMatch = allServicesMode ? line.match(/^([A-Za-z0-9_.-]+)\s*\|\s?(.*)$/) : null;
      if (svcMatch) {
        const badge = document.createElement("span");
        badge.className = "log-service-badge";
        badge.dataset.tone = serviceBadgeTone(svcMatch[1]);
        appendHighlightedText(badge, svcMatch[1], regex);
        const sep = document.createElement("span");
        sep.className = "log-service-sep";
        sep.textContent = " | ";
        const body = document.createElement("span");
        const rest = svcMatch[2];
        if (rest.includes("\x1b") || Object.keys(ansi).length > 0) {
          appendLogANSI(body, rest || " ", ansi, regex);
        } else {
          const time = rest.match(/^(\d{4}-\d{2}-\d{2}[T ][\d:.Z+-]+)\s*(.*)$/);
          if (time) {
            const stamp = document.createElement("span");
            stamp.className = "log-time";
            appendHighlightedText(stamp, `${time[1]} `, regex);
            const msg = document.createElement("span");
            appendHighlightedText(msg, time[2], regex);
            body.append(stamp, msg);
          } else {
            appendHighlightedText(body, rest, regex);
          }
        }
        row.append(badge, sep, body);
      } else if (lineHasANSI) {
        appendLogANSI(row, line || " ", ansi, regex);
      } else {
        const time = line.match(/^(\d{4}-\d{2}-\d{2}[T ][\d:.Z+-]+)\s*(.*)$/);
        if (time) {
          const stamp = document.createElement("span");
          stamp.className = "log-time";
          appendHighlightedText(stamp, `${time[1]} `, regex);
          const rest = document.createElement("span");
          appendHighlightedText(rest, time[2], regex);
          row.append(stamp, rest);
        } else if (regex) {
          appendHighlightedText(row, line || " ", regex);
        } else {
          row.textContent = line || " ";
        }
      }
    }

    if (!visible) return;
    shownLines += 1;
    if (level === "error") lastErrorRow = row;
    if (searchHit && directVisible) logsMatchedRows.push(row);
    frag.append(row);
  });
  logsView.replaceChildren(frag);
  const jumpErrorBtn = document.querySelector("#logs-jump-error");
  if (jumpErrorBtn) {
    jumpErrorBtn.hidden = !lastErrorRow;
    jumpErrorBtn.onclick = () => {
      if (!lastErrorRow || !lastErrorRow.isConnected) return;
      revealLogRow(lastErrorRow);
      lastErrorRow.classList.add("is-latest-error");
      setTimeout(() => lastErrorRow.classList.remove("is-latest-error"), 1600);
    };
  }
  if (logsMatchedRows.length) {
    logsActiveMatchIndex = previousMatchIndex >= 0
      ? Math.min(previousMatchIndex, logsMatchedRows.length - 1)
      : 0;
    logsMatchedRows[logsActiveMatchIndex].classList.add("is-current-match");
  }
  updateLogsLevelCounts(counts);
  syncLogsFilterControls(lines.length, shownLines);
  syncLogsMatchNav();
  if (logsEmpty) {
    if (shownLines === 0) {
      logsEmpty.textContent = lines.length > 0 ? "当前筛选条件下没有匹配的日志行。" : "当前服务的快照没有日志。";
      logsEmpty.hidden = false;
    } else {
      logsEmpty.hidden = true;
    }
  }
};

const resetLogsFilters = () => {
  logsSearchQuery = "";
  logsExcludeQuery = "";
  logsSearchRegex = false;
  logsMatchesOnly = false;
  logsContextLines = 0;
  logsLevelFilter = "all";
  logsMatchedRows = [];
  logsActiveMatchIndex = -1;
  if (logsSearchInput) {
    logsSearchInput.value = "";
    logsSearchInput.removeAttribute("aria-invalid");
  }
  if (logsExcludeInput) {
    logsExcludeInput.value = "";
    logsExcludeInput.removeAttribute("aria-invalid");
  }
  if (logsContextLinesSelect) {
    logsContextLinesSelect.value = "0";
    logsContextLinesSelect.hidden = true;
  }
  if (logsRegexError) logsRegexError.hidden = true;
  syncLogsFilterControls(0, 0);
  syncLogsMatchNav();
};

const syncLogsUntilControl = () => {
  const agentID = detailApp ? (detailApp.agent_id || selectedAgentID || "") : "";
  const unsupported = Boolean(agentID && logsUntilUnsupportedAgents.has(agentID));
  if (logsUntilSelect) {
    logsUntilSelect.disabled = unsupported;
    if (unsupported) {
      logsUntilSelect.value = "";
      logsUntil = "";
      logsUntilSelect.title = "目标节点 Agent 版本较旧，暂不支持 --until 截止时间参数";
    } else {
      logsUntilSelect.removeAttribute("title");
    }
  }
  if (logsUntilBanner) logsUntilBanner.hidden = !unsupported;
};

const resetLogsTerminal = () => {
  logsSeq += 1;
  logsLoaded = false;
  logsLastRead = "";
  if (logsLegacyBanner) logsLegacyBanner.hidden = true;
  logsSnapshotKey = "";
  logsRawText = "";
  logsTruncated = false;
  logsUnreadCount = 0;
  logsSelectionPaused = false;
  logsPendingRawText = null;
  logsPendingTruncated = false;
  logsMatchedRows = [];
  logsActiveMatchIndex = -1;
  logsExpandedJsonLines.clear();
  logsFollowing = true;
  syncLogsFollow();
  if (logsView) { logsView.textContent = ""; logsView.dataset.error = "false"; }
  if (logsEmpty) logsEmpty.hidden = true;
  if (logsTruncatedBanner) logsTruncatedBanner.hidden = true;
  if (logsFilterBanner) logsFilterBanner.hidden = true;
  if (logsJumpLatestBtn) logsJumpLatestBtn.hidden = true;
  if (logsShell) logsShell.scrollTop = 0;
  updateLogsLevelCounts({ all: 0, error: 0, warn: 0 });
  syncLogsMatchNav();
  syncLogsUntilControl();
  setLogsState("", false);
};
const logsContextCurrent = () => detailApp && view === "detail" && detailSection === "logs";
const effectiveLogRefreshMs = () => (VALID_LOG_REFRESH_MS.includes(logsRefreshMs) ? logsRefreshMs : LOG_REFRESH_MS);
const scheduleNextLogPoll = () => {
  if (logsTimer) { clearTimeout(logsTimer); logsTimer = null; }
  const interval = effectiveLogRefreshMs();
  if (!logsContextCurrent() || logsPaused || interval <= 0 || document.visibilityState === "hidden") return;
  if (!(logsService && logsService.value)) return;
  const delay = logsFailures > 0
    ? Math.min(30000, interval * Math.pow(2, Math.min(logsFailures, 3)))
    : interval;
  logsTimer = setTimeout(() => {
    logsTimer = null;
    fetchLogs();
  }, delay);
};
const currentLogSnapshotKey = () => [
  detailApp?.agent_id || selectedAgentID, detailApp?.id, logsService?.value,
  logsTail, logsSince, logsUntil, logsTimestamps, logsColor,
].join("/");
const fetchLogs = async () => {
  if (!logsContextCurrent() || document.visibilityState === "hidden" || logsInFlight) return;
  const service = logsService ? logsService.value : "";
  if (!service) {
    resetLogsTerminal();
    setLogsState("没有可查看的服务", false);
    stopLogPolling();
    return;
  }
  const appID = detailApp.id;
  const agentID = detailApp.agent_id || selectedAgentID || "";
  syncLogsUntilControl();
  const key = currentLogSnapshotKey();
  if (logsSnapshotKey !== key) { resetLogsTerminal(); logsSnapshotKey = key; }
  const serviceLabel = service === ALL_SERVICES_LOG_TARGET ? "全部服务" : service;
  const interval = effectiveLogRefreshMs();
  const pollLabel = interval > 0 ? `每 ${interval / 1000} 秒读取快照` : "手动刷新模式";
  logsContext.textContent = `节点 ${agentDisplayName(effectiveAgentFor(detailApp)) || detailApp.agent_id || ""} · 应用 ${appID} · 服务 ${serviceLabel} · 最近 ${logsTail} 行 · ${pollLabel}`;
  const seq = ++logsSeq;
  const context = contextSnapshot();
  const current = () => seq === logsSeq && contextCurrent(context) && logsContextCurrent() && detailApp.id === appID && logsService.value === service;
  logsInFlight = true;
  if (logsAbortController) logsAbortController.abort();
  logsAbortController = new AbortController();
  setLogsState(logsLoaded ? "正在刷新，显示上次快照" : "正在读取日志快照…", false);
  try {
    const reqBody = {
      service,
      tail: logsTail,
      ...(logsSince ? { since: logsSince } : {}),
      ...(logsUntil ? { until: logsUntil } : {}),
      ...(logsTimestamps ? { timestamps: true } : {}),
      ...(logsColor ? { color: true } : {}),
    };
    const payload = await sendPluginJSON(`api/apps/${encodeURIComponent(appID)}/logs`, reqBody, { signal: logsAbortController.signal });
    if (!current()) return;
    logsFailures = 0;
    logsLastRead = formatCompactTime(new Date(), { timeOnly: true, seconds: true });
    const nextRaw = payload.logs || "";
    const nextTruncated = Boolean(payload.logs_truncated);
    if (logsLegacyBanner) logsLegacyBanner.hidden = !payload.logs_legacy_fallback;
    if (payload.logs_until_unsupported && agentID) {
      logsUntilUnsupportedAgents.add(agentID);
      syncLogsUntilControl();
      logsSnapshotKey = currentLogSnapshotKey();
    }
    const prevRaw = logsPendingRawText !== null ? logsPendingRawText : logsRawText;
    const lineDelta = Math.max(0, countLogLines(nextRaw) - countLogLines(prevRaw));
    const changed = nextRaw !== prevRaw;
    if (logsLoaded && hasLogsSelection()) {
      logsSelectionPaused = true;
      logsFollowing = false;
      logsPendingRawText = nextRaw;
      logsPendingTruncated = nextTruncated;
      if (changed) logsUnreadCount += lineDelta || 1;
      syncLogsFollow();
      setLogsState("已选中文本，暂停自动滚动", false);
      return;
    }
    if (logsLoaded && !logsFollowing) {
      if (changed) logsUnreadCount += lineDelta || 1;
      logsPendingRawText = nextRaw;
      logsPendingTruncated = nextTruncated;
      syncLogsJumpLatest();
      setLogsState(`已暂停跟随 · 最近读取 ${logsLastRead}`, false);
      return;
    }
    logsPendingRawText = null;
    logsPendingTruncated = false;
    logsRawText = payload.logs || "";
    logsTruncated = nextTruncated;
    if (!logsLoaded) logsView.textContent = payload.logs || "";
    logsView.dataset.error = "false";
    logsLoaded = true;
    paintLogsView();
    // A fresh snapshot keeps following the reader who was at the end.
    if (logsFollowing) {
      logsUnreadCount = 0;
      scrollLogsToEnd();
    }
    syncLogsJumpLatest();
    const modeLabel = interval <= 0 ? "手动刷新模式" : (logsPaused ? "已暂停自动刷新" : "自动刷新");
    setLogsState(`${modeLabel} · 最近读取 ${logsLastRead}`, false);
  } catch (error) {
    if (isAbortError(error) || !current()) return;
    logsFailures += 1;
    logsView.dataset.error = "true";
    setLogsState(logsLoaded ? "自动刷新失败，已保留上次快照" : "日志读取失败，请重试", true);
    if (!logsLoaded) showStatus(error.message, true);
  } finally {
    if (seq === logsSeq) {
      logsInFlight = false;
      logsAbortController = null;
      scheduleNextLogPoll();
    }
  }
};
const startLogPolling = () => {
  stopLogPolling();
  if (view !== "detail" || detailSection !== "logs" || document.visibilityState === "hidden") return;
  // A deliberate service or range change requests one new snapshot even when
  // automatic polling is paused. scheduleNextLogPoll respects the pause.
  if (logsPaused && logsSnapshotKey === currentLogSnapshotKey()) return;
  logsFailures = 0;
  fetchLogs();
};

// Sync persisted log preferences to DOM controls on startup.
const syncLogPrefsControls = () => {
  if (logsTailSelect) logsTailSelect.value = String(logsTail);
  if (logsTimestampsBtn) logsTimestampsBtn.setAttribute("aria-pressed", String(logsTimestamps));
  if (logsColorBtn) logsColorBtn.setAttribute("aria-pressed", String(logsColor));
  if (logsJsonBtn) logsJsonBtn.setAttribute("aria-pressed", String(logsJsonMode));
  if (logsRefreshIntervalSelect) logsRefreshIntervalSelect.value = String(logsRefreshMs);
  syncLogsWrap();
  syncLogOptions();
};
syncLogPrefsControls();

logsTailSelect?.addEventListener("change", () => {
  logsTail = Math.max(10, Number(logsTailSelect.value) || 200);
  saveLogPrefs();
  if (logsContextCurrent()) startLogPolling();
});
logsSinceSelect?.addEventListener("change", () => {
  logsSince = String(logsSinceSelect.value || "");
  if (logsContextCurrent()) startLogPolling();
});
logsUntilSelect?.addEventListener("change", () => {
  logsUntil = String(logsUntilSelect.value || "");
  if (logsContextCurrent()) startLogPolling();
});
logsTimestampsBtn?.addEventListener("click", () => {
  logsTimestamps = !logsTimestamps;
  logsTimestampsBtn.setAttribute("aria-pressed", String(logsTimestamps));
  saveLogPrefs();
  if (logsContextCurrent()) startLogPolling();
});
logsColorBtn?.addEventListener("click", () => {
  logsColor = !logsColor;
  logsColorBtn.setAttribute("aria-pressed", String(logsColor));
  saveLogPrefs();
  if (logsContextCurrent()) startLogPolling();
});
logsJsonBtn?.addEventListener("click", () => {
  logsJsonMode = !logsJsonMode;
  logsJsonBtn.setAttribute("aria-pressed", String(logsJsonMode));
  saveLogPrefs();
  paintLogsView();
});
logsRefreshIntervalSelect?.addEventListener("change", () => {
  const next = Number(logsRefreshIntervalSelect.value);
  logsRefreshMs = VALID_LOG_REFRESH_MS.includes(next) ? next : LOG_REFRESH_MS;
  saveLogPrefs();
  if (logsContextCurrent()) {
    if (logsRefreshMs === 0) {
      stopLogPolling();
      setLogsState("手动刷新模式", false);
    } else if (!logsPaused) {
      scheduleNextLogPoll();
      setLogsState(`自动刷新 · 每 ${logsRefreshMs / 1000} 秒`, false);
    }
  }
});
logsExcludeInput?.addEventListener("input", () => {
  logsExcludeQuery = logsExcludeInput.value || "";
  logsActiveMatchIndex = -1;
  paintLogsView();
});
logsContextLinesSelect?.addEventListener("change", () => {
  const val = Number(logsContextLinesSelect.value);
  logsContextLines = (val === 2 || val === 5) ? val : 0;
  logsActiveMatchIndex = -1;
  paintLogsView();
});

if (logsJumpLatestBtn) {
  logsJumpLatestBtn.addEventListener("click", () => {
    if (!logsContextCurrent()) return;
    if (hasLogsSelection()) window.getSelection()?.removeAllRanges();
    logsSelectionPaused = false;
    logsUnreadCount = 0;
    logsScrollingByReader = false;
    logsFollowing = true;
    syncLogsFollow();
    scrollLogsToEnd({ smooth: true });
    setLogsState("正在跟随最新日志", false);
  });
}

if (logsShell) {
  logsShell.addEventListener("scroll", () => {
    if (!logsContextCurrent()) return;
    if (logsFollowing && !isLogsScrolledUp()) {
      logsUnreadCount = 0;
    }
    syncLogsJumpLatest();
  }, { passive: true });
}

document.addEventListener("selectionchange", () => {
  if (!logsContextCurrent() || !logsLoaded) return;
  if (hasLogsSelection()) {
    if (!logsSelectionPaused || logsFollowing) {
      logsSelectionPaused = true;
      logsFollowing = false;
      syncLogsFollow();
      setLogsState("已选中文本，暂停自动滚动", false);
    }
    return;
  }
  if (logsSelectionPaused) {
    logsSelectionPaused = false;
    if (logsPendingRawText !== null) {
      const prevTop = logsShell ? logsShell.scrollTop : 0;
      flushPendingLogsSnapshot();
      if (logsShell && !logsFollowing) logsShell.scrollTop = prevTop;
    }
    syncLogsJumpLatest();
  }
});

// R4: one visual primary in the detail header; stopping stays a soft danger
// action and the remaining lifecycle actions read as secondaries. The kit's
// control shape lives on `.ui-btn`, so every header control keeps that base
// class and only gains or drops a variant.
const setDetailPrimary = (primary) => {
  [
    ["open", detailOpen],
    ["start", detailStart],
    ["restart", detailRestart],
    ["stop", detailStop],
  ].forEach(([id, node]) => {
    if (!node) return;
    const filled = id === primary;
    node.classList.add("ui-btn");
    if (id === "stop") node.classList.toggle("ui-btn--danger-soft", !filled);
    else node.classList.toggle("ui-btn--secondary", !filled);
    node.dataset.primary = String(filled);
  });
};

// Tabs carry how many entries and records sit behind them. The count lives on
// the label as data so the tab's accessible name and text stay unchanged.
