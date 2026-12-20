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

const setLogsState = (text, isError) => {
  if (!logsStatus) return;
  logsStatus.textContent = text;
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
  return rows.map((row) => (row.textContent === " " ? "" : row.textContent)).join("\n");
};

const logsFullPlainText = () => {
  if (!logsRawText) return "";
  return stripLogControls(logsRawText.replace(/\n$/, ""));
};

const logsFilterActive = () => Boolean(
  logsLevelFilter !== "all" || (logsSearchQuery && logsMatchesOnly && !compileLogsMatcher().invalid)
);

const logsFileName = (filtered = false) => {
  const app = detailApp ? detailApp.id : "app";
  const rawService = logsService && logsService.value ? logsService.value : "logs";
  const service = rawService === ALL_SERVICES_LOG_TARGET ? "all-services" : rawService;
  return `${app}-${service}${filtered ? "-filtered" : ""}.log`;
};

const escapeLogRegExp = (value) => String(value || "").replace(/[.*+?^${}()|[\]\\]/g, "\\$&");

const compileLogsMatcher = () => {
  const query = logsSearchQuery;
  if (!query) return { regex: null, invalid: false };
  try {
    const source = logsSearchRegex ? query : escapeLogRegExp(query);
    return { regex: new RegExp(source, "gi"), invalid: false };
  } catch (_error) {
    return { regex: null, invalid: true };
  }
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
  const controls = /\x1b(?:\[([0-?]*)([ -/]*)([@-~])|\][^\x07\x1b]*(?:\x07|\x1b\\|$)|[@-_])|[\x00-\x08\x0b-\x1f\x7f]/g;
  let start = 0;
  for (const match of line.matchAll(controls)) {
    append(line.slice(start, match.index));
    start = match.index + match[0].length;
    if (match[3] !== "m" || match[2] || !/^[\d;]*$/.test(match[1])) continue;
    const codes = match[1].split(";").map((value) => Number(value || 0));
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
  }
  append(line.slice(start));
};

const syncLogsMatchNav = () => {
  const hasQuery = Boolean(logsSearchQuery);
  const total = logsMatchedRows.length;
  if (logsMatchCount) {
    if (!hasQuery || (logsRegexError && !logsRegexError.hidden)) {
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
    logsMatchPrev.hidden = !hasQuery;
    logsMatchPrev.disabled = total === 0;
  }
  if (logsMatchNext) {
    logsMatchNext.hidden = !hasQuery;
    logsMatchNext.disabled = total === 0;
  }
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
    logsScrollingByReader = false;
    logsFollowing = false;
    syncLogsFollow();
    if (typeof target.scrollIntoView === "function") target.scrollIntoView({ block: "center" });
  }
  syncLogsMatchNav();
};

const syncLogsFilterControls = (totalLines, shownLines) => {
  const filtered = logsFilterActive();
  if (logsTruncatedBanner) logsTruncatedBanner.hidden = !logsTruncated;
  if (logsFilterBanner && logsFilterSummary) {
    if (filtered && totalLines > 0) {
      logsFilterSummary.textContent = `当前已启用筛选（展示 ${shownLines} / ${totalLines} 行），可按需复制或下载筛选视图或完整快照。`;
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
  if (logsRegexError) logsRegexError.hidden = !invalid;
  if (logsSearchInput) {
    if (invalid) logsSearchInput.setAttribute("aria-invalid", "true");
    else logsSearchInput.removeAttribute("aria-invalid");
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
  let shownLines = 0;
  let lastErrorRow = null;
  lines.forEach((line, idx) => {
    const plain = stripLogControls(line);
    const lower = plain.toLowerCase();
    let level = "";
    if (/\b(error|fatal|panic|fail|failed|exception|err)\b/.test(lower)) { level = "error"; counts.error += 1; }
    else if (/\b(warn|warning)\b/.test(lower)) { level = "warn"; counts.warn += 1; }
    else if (/\b(ready|started|listening)\b/.test(lower)) { level = "ok"; }
    else if (/\b(debug|trace)\b/.test(lower)) { level = "debug"; }
    else if (/\binfo\b/.test(lower)) { level = "info"; }

    // Advance ANSI state even for filtered-out lines so cross-line colors stay faithful.
    const lineHasANSI = line.includes("\x1b") || Object.keys(ansi).length > 0;
    const row = document.createElement("span");
    row.className = "log-line";
    row.dataset.line = String(idx + 1);
    if (level) row.dataset.level = level;

    let searchHit = false;
    if (regex) {
      regex.lastIndex = 0;
      const probe = regex.exec(plain);
      searchHit = Boolean(probe && probe[0].length > 0);
      regex.lastIndex = 0;
    }

    const levelVisible = logsLevelFilter === "all" || level === logsLevelFilter;
    const searchVisible = !regex || !logsMatchesOnly || searchHit;
    const visible = levelVisible && searchVisible;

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

    if (!visible) return;
    shownLines += 1;
    if (level === "error") lastErrorRow = row;
    if (searchHit) logsMatchedRows.push(row);
    frag.append(row);
  });
  logsView.replaceChildren(frag);
  const jumpErrorBtn = document.querySelector("#logs-jump-error");
  if (jumpErrorBtn) {
    jumpErrorBtn.hidden = !lastErrorRow;
    jumpErrorBtn.onclick = () => {
      if (!lastErrorRow || !lastErrorRow.isConnected) return;
      logsFollowing = false;
      syncLogsFollow();
      lastErrorRow.scrollIntoView({ block: "center" });
      lastErrorRow.classList.add("is-current-match");
      setTimeout(() => lastErrorRow?.classList.remove("is-current-match"), 1600);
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
  logsSearchRegex = false;
  logsMatchesOnly = false;
  logsLevelFilter = "all";
  logsMatchedRows = [];
  logsActiveMatchIndex = -1;
  if (logsSearchInput) {
    logsSearchInput.value = "";
    logsSearchInput.removeAttribute("aria-invalid");
  }
  if (logsRegexError) logsRegexError.hidden = true;
  syncLogsFilterControls(0, 0);
  syncLogsMatchNav();
};

const resetLogsTerminal = () => {
  logsSeq += 1;
  logsLoaded = false;
  logsSnapshotKey = "";
  logsRawText = "";
  logsTruncated = false;
  logsUnreadCount = 0;
  logsSelectionPaused = false;
  logsPendingRawText = null;
  logsPendingTruncated = false;
  logsMatchedRows = [];
  logsActiveMatchIndex = -1;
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
  setLogsState("", false);
};
const logsContextCurrent = () => detailApp && view === "detail" && detailSection === "logs";
const scheduleNextLogPoll = () => {
  if (logsTimer) { clearTimeout(logsTimer); logsTimer = null; }
  if (!logsContextCurrent() || logsPaused || document.visibilityState === "hidden") return;
  if (!(logsService && logsService.value)) return;
  const delay = logsFailures > 0
    ? Math.min(30000, LOG_REFRESH_MS * Math.pow(2, Math.min(logsFailures, 3)))
    : LOG_REFRESH_MS;
  logsTimer = setTimeout(() => {
    logsTimer = null;
    fetchLogs();
  }, delay);
};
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
  const key = `${selectedAgentID}/${appID}/${service}/${logsTail}/${logsSince}/${logsTimestamps}/${logsColor}`;
  if (logsSnapshotKey !== key) { resetLogsTerminal(); logsSnapshotKey = key; }
  const serviceLabel = service === ALL_SERVICES_LOG_TARGET ? "全部服务" : service;
  logsContext.textContent = `节点 ${agentDisplayName(effectiveAgentFor(detailApp)) || detailApp.agent_id || ""} · 应用 ${appID} · 服务 ${serviceLabel} · 最近 ${logsTail} 行 · 每 4 秒读取快照`;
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
      ...(logsTimestamps ? { timestamps: true } : {}),
      ...(logsColor ? { color: true } : {}),
    };
    const payload = await sendPluginJSON(`api/apps/${encodeURIComponent(appID)}/logs`, reqBody, { signal: logsAbortController.signal });
    if (!current()) return;
    logsFailures = 0;
    const nextRaw = payload.logs || "";
    const nextTruncated = Boolean(payload.logs_truncated);
    if (logsLegacyBanner) logsLegacyBanner.hidden = !payload.logs_legacy_fallback;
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
    if (logsLoaded && !logsFollowing && changed) {
      logsUnreadCount += lineDelta || 1;
    }
    logsPendingRawText = null;
    logsPendingTruncated = false;
    logsRawText = payload.logs || "";
    logsTruncated = nextTruncated;
    logsView.textContent = payload.logs || "";
    logsView.dataset.error = "false";
    logsLoaded = true;
    paintLogsView();
    // A fresh snapshot keeps following the reader who was at the end.
    if (logsFollowing) {
      logsUnreadCount = 0;
      scrollLogsToEnd();
    }
    syncLogsJumpLatest();
    setLogsState(`${logsPaused ? "已暂停自动刷新" : "自动刷新"} · 最近读取 ${formatCompactTime(new Date(), { timeOnly: true, seconds: true })}`, false);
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
  if (view !== "detail" || detailSection !== "logs" || logsPaused || document.visibilityState === "hidden") return;
  logsFailures = 0;
  fetchLogs();
};
logsTailSelect?.addEventListener("change", () => {
  logsTail = Math.max(10, Number(logsTailSelect.value) || 200);
  if (logsContextCurrent()) startLogPolling();
});
logsSinceSelect?.addEventListener("change", () => {
  logsSince = String(logsSinceSelect.value || "");
  if (logsContextCurrent()) startLogPolling();
});
logsTimestampsBtn?.addEventListener("click", () => {
  logsTimestamps = !logsTimestamps;
  logsTimestampsBtn.setAttribute("aria-pressed", String(logsTimestamps));
  if (logsContextCurrent()) startLogPolling();
});
logsColorBtn?.addEventListener("click", () => {
  logsColor = !logsColor;
  logsColorBtn.setAttribute("aria-pressed", String(logsColor));
  if (logsContextCurrent()) startLogPolling();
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
