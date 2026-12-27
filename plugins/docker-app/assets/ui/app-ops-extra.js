// docker-app R2/R3/R4 operational drawers & helpers:
// Quick Logs drawer, Quick Config drawer, Static Security Lint & Engine Check,
// Revision History diff & rollback, Remote Compose URL import, Release Notes preview,
// and Overview Anomaly Smart Diagnostics.

const ANOMALY_BADGE_MAP = {
  oom: { label: "OOM", tone: "danger" },
  unhealthy: { label: "健康检查失败", tone: "danger" },
  crash_loop: { label: "重启循环", tone: "danger" },
  exited_error: { label: "异常退出", tone: "warning" },
  dead: { label: "容器终止", tone: "danger" },
};

const anomalyBadgeMeta = (code) => {
  const key = String(code || "").trim().toLowerCase();
  return ANOMALY_BADGE_MAP[key] || null;
};

const renderAnomalyBadges = (container, app) => {
  if (!container || !app) return;
  const codes = Array.isArray(app.anomaly_badges) ? app.anomaly_badges : [];
  codes.slice(0, 3).forEach((code) => {
    const meta = anomalyBadgeMeta(code);
    if (!meta) return;
    const badge = document.createElement("span");
    badge.className = "ui-badge ui-badge--plain app-anomaly-badge";
    badge.dataset.anomaly = String(code);
    badge.dataset.tone = meta.tone;
    badge.textContent = meta.label;
    container.append(badge);
  });
};

// ── 1. Quick Logs Side Drawer (R2) ────────────────────────────────────────
const quickLogsDialog = document.querySelector("#quick-logs-dialog");
const quickLogsContext = document.querySelector("#quick-logs-context");
const quickLogsService = document.querySelector("#quick-logs-service");
const quickLogsSearch = document.querySelector("#quick-logs-search");
const quickLogsLevelNode = document.querySelector("#quick-logs-level");
const quickLogsRefreshBtn = document.querySelector("#quick-logs-refresh");
const quickLogsCopyBtn = document.querySelector("#quick-logs-copy");
const quickLogsStatus = document.querySelector("#quick-logs-status");
const quickLogsView = document.querySelector("#quick-logs-view");
const quickLogsOpenFull = document.querySelector("#quick-logs-open-full");
const quickLogsClose = document.querySelector("#quick-logs-close");
const quickLogsDone = document.querySelector("#quick-logs-done");

const quickLogsState = {
  app: null,
  tag: "",
  failures: 0,
  clipped: false,
  truncated: false,
  lines: 0,
  rawText: "",
  readAt: "",
  level: "all",
  abort: null,
  timer: null,
  seq: 0,
};

const stopQuickLogsPolling = () => {
  quickLogsState.seq += 1;
  if (quickLogsState.timer) {
    clearTimeout(quickLogsState.timer);
    quickLogsState.timer = null;
  }
  if (quickLogsState.abort) {
    quickLogsState.abort.abort();
    quickLogsState.abort = null;
  }
};

const resetQuickLogs = () => {
  quickLogsState.rawText = "";
  quickLogsState.readAt = "";
  quickLogsState.tag = "";
  quickLogsState.failures = 0;
  quickLogsState.lines = 0;
  quickLogsState.truncated = false;
  quickLogsState.clipped = false;
  if (quickLogsCopyBtn) quickLogsCopyBtn.disabled = true;
  quickLogsView?.replaceChildren();
};

const showQuickLogStatus = () => {
  if (!quickLogsStatus || !quickLogsState.readAt || quickLogsState.failures) return;
  const time = quickLogsState.readAt;
  const clipped = quickLogsState.clipped ? ` · 仅显示最近 ${LOG_PAGE_ROWS} 行` : "";
  quickLogsStatus.textContent = `最近读取 ${time}${clipped}${quickLogsState.truncated ? " · 已按预算截断" : ""}`;
};

// Scan from the tail and stop as soon as the visible page is full. Only
// copying needs the complete filtered snapshot, including older matches.
const quickLogLines = (copyAll = false) => {
  const { rawText: raw, level: filter, lines } = quickLogsState;
  const query = String(quickLogsSearch?.value || "").trim().toLowerCase();
  let end = raw.endsWith("\n") ? raw.length - 1 : raw.length;
  const matches = [];
  for (let i = lines; i > 0; i -= 1) {
    const start = i === 1 ? 0 : raw.lastIndexOf("\n", end - 1) + 1;
    const plain = stripLogControls(raw.slice(start, end));
    end = start - 1;
    if (query && !plain.toLowerCase().includes(query)) continue;
    const level = logLevelOf(plain);
    if (filter !== "all" && level !== filter) continue;
    if (!copyAll && matches.length === LOG_PAGE_ROWS) return { lines: matches.reverse(), clipped: true };
    matches.push(copyAll ? plain : { i, plain, level });
  }
  return { lines: matches.reverse(), clipped: false };
};

const paintQuickLogs = () => {
  if (!quickLogsView) return;
  const { lines, clipped } = quickLogLines();
  quickLogsState.clipped = clipped;
  const frag = document.createDocumentFragment();
  for (const { i, plain, level } of lines) {
    const row = document.createElement("span");
    row.className = "log-line";
    row.dataset.line = String(i);
    if (level) row.dataset.level = level;
    row.textContent = plain || " ";
    frag.append(row);
  }
  if (!lines.length) {
    const empty = document.createElement("span");
    empty.className = "log-line";
    empty.textContent = quickLogsState.rawText ? "当前筛选条件下没有匹配的日志行。" : "暂无日志输出。";
    frag.append(empty);
  }
  quickLogsView.replaceChildren(frag);
  if (quickLogsCopyBtn) quickLogsCopyBtn.disabled = !lines.length;
  showQuickLogStatus();
};

const fetchQuickLogs = async () => {
  const app = quickLogsState.app;
  if (!app || !quickLogsDialog?.open || quickLogsState.abort || document.hidden) return;
  const service = quickLogsService ? quickLogsService.value : "";
  if (!service) {
    resetQuickLogs();
    paintQuickLogs();
    if (quickLogsStatus) quickLogsStatus.textContent = "没有可查看的服务";
    return;
  }
  if (quickLogsState.timer) clearTimeout(quickLogsState.timer);
  quickLogsState.timer = null;
  const controller = new AbortController();
  quickLogsState.abort = controller;
  const seq = ++quickLogsState.seq;
  if (quickLogsStatus) quickLogsStatus.textContent = "正在读取最近日志…";
  try {
    const payload = await sendPluginJSON(
      `api/apps/${encodeURIComponent(app.id)}/logs`,
      { service, tail: 200, ...(quickLogsState.tag ? { if_logs_tag: quickLogsState.tag } : {}) },
      { signal: controller.signal, readOnly: true },
    );
    if (seq !== quickLogsState.seq || !quickLogsDialog?.open) return;
    const shell = quickLogsView?.parentElement;
    const top = shell?.scrollTop || 0;
    const following = shell && shell.scrollHeight - top - shell.clientHeight <= 48;
    const snapshot = resolveLogSnapshot(payload, quickLogsState.tag, quickLogsState.rawText);
    quickLogsState.failures = 0;
    quickLogsState.tag = snapshot.tag;
    quickLogsState.truncated = snapshot.truncated;
    if (quickLogsState.rawText !== snapshot.text || !quickLogsState.readAt) {
      quickLogsState.rawText = snapshot.text;
      quickLogsState.lines = countLogLines(snapshot.text);
      paintQuickLogs();
      if (shell) shell.scrollTop = following ? shell.scrollHeight : top;
    }
    if (quickLogsStatus) {
      const time = typeof formatCompactTime === "function"
        ? formatCompactTime(new Date(), { timeOnly: true, seconds: true })
        : "";
      quickLogsState.readAt = time;
      showQuickLogStatus();
    }
  } catch (err) {
    if (isAbortError(err) || seq !== quickLogsState.seq || !quickLogsDialog?.open) return;
    quickLogsState.tag = "";
    quickLogsState.failures += 1;
    if (err.status === 401 || err.status === 403) {
      resetQuickLogs();
      stopQuickLogsPolling();
    }
    if (quickLogsStatus) quickLogsStatus.textContent = quickLogsState.readAt
      ? `刷新失败，已保留上次快照 · 最近读取 ${quickLogsState.readAt}`
      : "读取日志失败，请重试";
  } finally {
    if (quickLogsState.abort === controller) quickLogsState.abort = null;
    if (seq === quickLogsState.seq && quickLogsDialog?.open) {
      quickLogsState.timer = setTimeout(() => {
        quickLogsState.timer = null;
        fetchQuickLogs();
      }, Math.min(30000, 4000 * (2 ** Math.min(3, quickLogsState.failures))));
    }
  }
};

const closeQuickLogsDrawer = () => {
  stopQuickLogsPolling();
  quickLogsState.app = null;
  if (quickLogsDialog) {
    if (quickLogsDialog.open) quickLogsDialog.close("cancel");
    quickLogsDialog.hidden = true;
  }
};

const openQuickLogsDrawer = async (app, initialService = "") => {
  if (!app || !quickLogsDialog) return;
  stopQuickLogsPolling();
  quickLogsState.app = app;
  resetQuickLogs();
  quickLogsState.level = "all";
  if (quickLogsSearch) quickLogsSearch.value = "";
  if (quickLogsLevelNode) {
    quickLogsLevelNode.querySelectorAll("[data-qlog-level]").forEach((btn) => {
      btn.setAttribute("aria-pressed", String(btn.dataset.qlogLevel === "all"));
    });
  }
  const services = Array.isArray(app.services) && app.services.length
    ? app.services
    : serviceImages(app).map((s) => s.name).filter(Boolean);
  if (quickLogsService) {
    quickLogsService.replaceChildren();
    if (services.length > 1) {
      const allOpt = document.createElement("option");
      allOpt.value = ALL_SERVICES_LOG_TARGET;
      allOpt.textContent = "全部服务";
      quickLogsService.append(allOpt);
    }
    services.forEach((svc) => {
      const opt = document.createElement("option");
      opt.value = svc;
      opt.textContent = svc;
      quickLogsService.append(opt);
    });
    if (initialService && services.includes(initialService)) {
      quickLogsService.value = initialService;
    } else if (services.length > 1) {
      quickLogsService.value = ALL_SERVICES_LOG_TARGET;
    } else if (services.length === 1) {
      quickLogsService.value = services[0];
    }
  }
  const nodeName = agentDisplayName(effectiveAgentFor(app)) || app.agent_id || "";
  if (quickLogsContext) {
    quickLogsContext.textContent = `节点 ${nodeName} · 应用 ${app.meta?.display_name || app.name || app.id}`;
  }
  if (quickLogsView) quickLogsView.replaceChildren();
  quickLogsDialog.hidden = false;
  openDialog(quickLogsDialog, quickLogsSearch || quickLogsClose);
  fetchQuickLogs();
};

quickLogsDialog?.addEventListener("close", () => {
  if (quickLogsDialog.open) return;
  stopQuickLogsPolling();
  resetQuickLogs();
  quickLogsState.app = null;
  quickLogsDialog.hidden = true;
});
document.addEventListener("visibilitychange", () => {
  if (!quickLogsDialog?.open) return;
  if (document.hidden) stopQuickLogsPolling();
  else fetchQuickLogs();
});
quickLogsClose?.addEventListener("click", closeQuickLogsDrawer);
quickLogsDone?.addEventListener("click", closeQuickLogsDrawer);
quickLogsService?.addEventListener("change", () => {
  stopQuickLogsPolling();
  resetQuickLogs();
  fetchQuickLogs();
});
quickLogsSearch?.addEventListener("input", paintQuickLogs);
quickLogsLevelNode?.addEventListener("click", (event) => {
  const btn = event.target instanceof HTMLElement ? event.target.closest("[data-qlog-level]") : null;
  if (!btn) return;
  quickLogsState.level = btn.dataset.qlogLevel || "all";
  quickLogsLevelNode.querySelectorAll("[data-qlog-level]").forEach((b) => {
    b.setAttribute("aria-pressed", String(b.dataset.qlogLevel === quickLogsState.level));
  });
  paintQuickLogs();
});
quickLogsRefreshBtn?.addEventListener("click", fetchQuickLogs);
quickLogsCopyBtn?.addEventListener("click", async () => {
  const text = quickLogLines(true).lines.join("\n");
  if (!text) return;
  try {
    await copyText(text);
    showStatus("已复制快速日志内容。", false);
  } catch (err) {
    showStatus(err?.message || "复制失败", true);
  }
});
quickLogsOpenFull?.addEventListener("click", async () => {
  const app = quickLogsState.app;
  const svc = quickLogsService ? quickLogsService.value : "";
  closeQuickLogsDrawer();
  if (!app) return;
  if (svc) pendingLogService = svc;
  if (typeof setPrimarySection === "function" && primarySection !== "apps") {
    await setPrimarySection("apps");
  }
  await showDetail(app.id, "logs");
});

// ── 2. Static Security Lint & Engine Check + One-Click Fix (R4) ───────────
const LINT_SEVERITY_LABELS = {
  high: "高危",
  warning: "建议",
  info: "提示",
};

const applyComposeLintFixAction = async (scope, action, service = "") => {
  const composeField = scope === "create" ? composeInput : detailComposeInput;
  const envField = scope === "create" ? envInput : detailEnvInput;
  if (!composeField || busy) return;
  try {
    const res = await sendPluginJSON("api/compose/lint-fix", {
      compose: composeField.value || "",
      env: envField ? envField.value || "" : "",
      action,
      service,
    });
    if (res.lint_fix) {
      composeField.value = res.lint_fix.compose || composeField.value;
      paintCodeEditor(composeField);
      if (envField && res.lint_fix.env !== undefined) {
        envField.value = res.lint_fix.env;
        paintCodeEditor(envField);
        envEditors[scope]?.syncFromTextarea();
      }
      (scope === "create" ? createDraft : composeDraft).touch();
      updateDraftIndicators();
      if (Array.isArray(res.variables) && envEditors[scope]) {
        envEditors[scope].renderVariables(res.variables);
      }
      if (scope === "create" && typeof createWizardController !== "undefined" && createWizardController) {
        createWizardController.syncFromYaml();
      }
      schedulePreflight(scope, true);
      const count = Number(res.lint_fix.applied_count || 0);
      showStatus(count > 0 ? `已自动应用 ${count} 项体检修复建议，请审阅 Diff 后保存。` : "没有可自动修改的配置项。", false);
    }
  } catch (err) {
    showStatus(err?.message || "应用体检修复失败", true);
  }
};

const renderComposeLintAndEngine = (scope, { lintFindings = [], engineCheck = null, container = null } = {}) => {
  if (!container) return false;
  let appended = false;

  if (engineCheck) {
    if (!engineCheck.supported) {
      const notice = document.createElement("p");
      notice.dataset.kind = "engine-check-unsupported";
      notice.className = "hint";
      notice.textContent = "节点引擎校验不可用，仅显示本地检查结果。";
      container.append(notice);
      appended = true;
    } else if (engineCheck.valid === false) {
      const alert = document.createElement("div");
      alert.className = "preflight-alert";
      alert.dataset.tone = "danger";
      alert.dataset.kind = "engine-check";
      alert.append(iconNode("alert"));
      const body = document.createElement("div");
      body.className = "preflight-alert__body";
      const strong = document.createElement("strong");
      strong.textContent = "Docker Compose 引擎校验未通过";
      const msg = document.createElement("span");
      msg.textContent = engineCheck.message || "目标节点 Compose v2 引擎报告语法或插值错误。";
      body.append(strong, msg);
      alert.append(body);
      container.append(alert);
      appended = true;
    } else if (engineCheck.supported && engineCheck.valid === true) {
      const okBar = document.createElement("div");
      okBar.className = "preflight-alert preflight-alert--ok";
      okBar.dataset.tone = "success";
      okBar.dataset.kind = "engine-check-ok";
      const strong = document.createElement("strong");
      strong.textContent = "Docker Compose 引擎静默校验通过";
      okBar.append(strong);
      container.append(okBar);
      appended = true;
    }
  }

  const findings = Array.isArray(lintFindings) ? lintFindings : [];
  if (findings.length) {
    const box = document.createElement("section");
    box.className = "lint-panel";
    box.dataset.scope = scope;
    const head = document.createElement("div");
    head.className = "lint-panel__head";
    const titleWrap = document.createElement("div");
    titleWrap.className = "lint-panel__title";
    const strong = document.createElement("strong");
    strong.textContent = `Compose 安全与最佳实践体检（${findings.length} 项）`;
    titleWrap.append(strong);
    head.append(titleWrap);

    const fixableCount = findings.filter((f) => f && f.fixable && f.fix_action).length;
    if (fixableCount >= 2) {
      const fixAllBtn = document.createElement("button");
      fixAllBtn.type = "button";
      fixAllBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
      fixAllBtn.dataset.lintFixAll = scope;
      fixAllBtn.textContent = `一键修复全部（${fixableCount}）`;
      fixAllBtn.addEventListener("click", () => applyComposeLintFixAction(scope, "all", ""));
      head.append(fixAllBtn);
    }
    box.append(head);

    const list = document.createElement("ul");
    list.className = "lint-panel__list";
    findings.forEach((finding) => {
      const li = document.createElement("li");
      li.className = "lint-item";
      li.dataset.severity = finding.severity || "info";
      li.dataset.code = finding.code || "";

      const meta = document.createElement("div");
      meta.className = "lint-item__copy";
      const badge = document.createElement("span");
      badge.className = finding.severity === "high"
        ? "ui-badge ui-badge--danger"
        : finding.severity === "warning"
          ? "ui-badge ui-badge--warning"
          : "ui-badge";
      badge.textContent = LINT_SEVERITY_LABELS[finding.severity] || "提示";
      meta.append(badge);
      if (finding.service) {
        const svc = document.createElement("code");
        svc.className = "lint-item__svc";
        svc.textContent = finding.service;
        meta.append(svc);
      }
      const msg = document.createElement("span");
      msg.className = "lint-item__msg";
      msg.textContent = finding.message || finding.code || "";
      meta.append(msg);
      li.append(meta);

      if (finding.fixable && finding.fix_action) {
        const fixBtn = document.createElement("button");
        fixBtn.type = "button";
        fixBtn.className = "ui-btn ui-btn--secondary ui-btn--sm lint-item__fix";
        fixBtn.dataset.lintFix = finding.fix_action;
        fixBtn.dataset.lintService = finding.service || "";
        fixBtn.textContent = "一键应用建议";
        fixBtn.addEventListener("click", () => applyComposeLintFixAction(scope, finding.fix_action, finding.service || ""));
        li.append(fixBtn);
      }
      list.append(li);
    });
    box.append(list);
    container.append(box);
    appended = true;
  }

  return appended;
};

// ── 3. Quick Config Drawer (R4) ───────────────────────────────────────────
const quickConfigDialog = document.querySelector("#quick-config-dialog");
const quickConfigForm = document.querySelector("#quick-config-form");
const quickConfigContext = document.querySelector("#quick-config-context");
const quickConfigFeedback = document.querySelector("#quick-config-feedback");
const quickConfigContent = document.querySelector("#quick-config-content");
const quickConfigClose = document.querySelector("#quick-config-close");
const quickConfigCancel = document.querySelector("#quick-config-cancel");
const quickConfigSubmit = document.querySelector("#quick-config-submit");
const quickConfigOpenYaml = document.querySelector("#quick-config-open-yaml");

const quickConfigState = {
  app: null,
  snapshot: null,
  abort: null,
  servicesDraft: [],
};

const closeQuickConfigDrawer = () => {
  if (quickConfigState.abort) {
    quickConfigState.abort.abort();
    quickConfigState.abort = null;
  }
  quickConfigState.app = null;
  quickConfigState.snapshot = null;
  quickConfigState.servicesDraft = [];
  if (quickConfigDialog) {
    if (quickConfigDialog.open) quickConfigDialog.close("cancel");
    quickConfigDialog.hidden = true;
  }
};

const renderQuickConfigServices = (focusService = "") => {
  if (!quickConfigContent) return;
  quickConfigContent.replaceChildren();
  const snap = quickConfigState.snapshot;
  if (!snap) return;
  if (snap.supported === false) {
    const warn = document.createElement("div");
    warn.className = "overview-runtime-notice";
    warn.dataset.tone = "warning";
    warn.textContent = snap.unsupported_note || "当前 Compose 使用了复杂 YAML 语法，请转入 YAML 编辑器直接修改。";
    quickConfigContent.append(warn);
    if (quickConfigSubmit) quickConfigSubmit.disabled = true;
    return;
  }
  if (quickConfigSubmit) quickConfigSubmit.disabled = false;

  quickConfigState.servicesDraft.forEach((svc) => {
    const card = document.createElement("section");
    card.className = "ui-card quick-config-service";
    card.dataset.service = svc.name;
    if (focusService && svc.name === focusService) card.dataset.focused = "true";

    const head = document.createElement("div");
    head.className = "quick-config-service__head";
    const title = document.createElement("h4");
    title.textContent = svc.name;
    head.append(title);
    if (svc.complex_structure) {
      const note = document.createElement("span");
      note.className = "ui-badge ui-badge--warning";
      note.textContent = "含复杂 YAML 结构，建议转 YAML 编辑";
      head.append(note);
    }
    card.append(head);

    const grid = document.createElement("div");
    grid.className = "ui-form-grid";

    // Image
    const imageField = document.createElement("label");
    imageField.className = "ui-field ui-field--full";
    imageField.textContent = "镜像与标签";
    const imageInput = document.createElement("input");
    imageInput.className = "ui-input";
    imageInput.type = "text";
    imageInput.spellcheck = false;
    imageInput.value = svc.image || "";
    imageInput.placeholder = svc.initialImage ? "" : "留空保持原样";
    imageInput.disabled = Boolean(svc.complex_structure);
    imageInput.addEventListener("input", () => { svc.image = imageInput.value; });
    imageField.append(imageInput);
    grid.append(imageField);

    // Restart policy
    const restartField = document.createElement("label");
    restartField.className = "ui-field";
    restartField.textContent = "重启策略";
    const restartSelect = document.createElement("select");
    restartSelect.className = "ui-select";
    restartSelect.disabled = Boolean(svc.complex_structure);
    [
      ["", "不修改 / 未设置"],
      ["unless-stopped", "unless-stopped（推荐）"],
      ["always", "always"],
      ["on-failure", "on-failure"],
      ["no", "no"],
    ].forEach(([val, lbl]) => {
      const opt = document.createElement("option");
      opt.value = val;
      opt.textContent = lbl;
      restartSelect.append(opt);
    });
    restartSelect.value = svc.restart || "";
    restartSelect.addEventListener("change", () => { svc.restart = restartSelect.value; });
    restartField.append(restartSelect);
    grid.append(restartField);

    // CPUs
    const cpuField = document.createElement("label");
    cpuField.className = "ui-field";
    cpuField.textContent = "CPU 限额（核）";
    const cpuInput = document.createElement("input");
    cpuInput.className = "ui-input";
    cpuInput.type = "text";
    cpuInput.spellcheck = false;
    cpuInput.placeholder = "如 0.5 或 2";
    cpuInput.value = svc.cpus || "";
    cpuInput.disabled = Boolean(svc.complex_structure);
    cpuInput.addEventListener("input", () => { svc.cpus = cpuInput.value.trim(); });
    cpuField.append(cpuInput);
    grid.append(cpuField);

    // Memory limit
    const memField = document.createElement("label");
    memField.className = "ui-field";
    memField.textContent = "内存上限";
    const memInput = document.createElement("input");
    memInput.className = "ui-input";
    memInput.type = "text";
    memInput.spellcheck = false;
    memInput.placeholder = "如 512m 或 2g";
    memInput.value = svc.memory_limit || "";
    memInput.disabled = Boolean(svc.complex_structure);
    memInput.addEventListener("input", () => { svc.memory_limit = memInput.value.trim(); });
    memField.append(memInput);
    grid.append(memField);

    card.append(grid);

    // Ports editor
    const portsWrap = document.createElement("div");
    portsWrap.className = "quick-config-sub";
    const portsHead = document.createElement("div");
    portsHead.className = "quick-config-sub__head";
    const portsLbl = document.createElement("strong");
    portsLbl.textContent = "端口映射";
    portsHead.append(portsLbl);
    if (svc.complex_ports) {
      const cpNote = document.createElement("span");
      cpNote.className = "hint";
      cpNote.textContent = "含长语法端口映射，请在 YAML 编辑器中修改。";
      portsHead.append(cpNote);
      portsWrap.append(portsHead);
    } else {
      const addPortBtn = document.createElement("button");
      addPortBtn.type = "button";
      addPortBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
      addPortBtn.textContent = "新增端口";
      addPortBtn.disabled = Boolean(svc.complex_structure);
      const portsList = document.createElement("div");
      portsList.className = "quick-config-rows";
      const paintPorts = () => {
        portsList.replaceChildren();
        svc.ports.forEach((portVal, idx) => {
          const row = document.createElement("div");
          row.className = "quick-config-row";
          const inp = document.createElement("input");
          inp.className = "ui-input";
          inp.type = "text";
          inp.spellcheck = false;
          inp.placeholder = "8080:80";
          inp.value = portVal;
          inp.disabled = Boolean(svc.complex_structure);
          inp.addEventListener("input", () => { svc.ports[idx] = inp.value; });
          const del = document.createElement("button");
          del.type = "button";
          del.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm";
          del.setAttribute("aria-label", "删除端口映射");
          del.append(iconNode("trash"));
          del.disabled = Boolean(svc.complex_structure);
          del.addEventListener("click", () => {
            svc.ports.splice(idx, 1);
            paintPorts();
          });
          row.append(inp, del);
          portsList.append(row);
        });
      };
      addPortBtn.addEventListener("click", () => {
        svc.ports.push("");
        paintPorts();
      });
      paintPorts();
      portsHead.append(addPortBtn);
      portsWrap.append(portsHead, portsList);
    }
    card.append(portsWrap);

    // Env editor
    const envWrap = document.createElement("div");
    envWrap.className = "quick-config-sub";
    const envHead = document.createElement("div");
    envHead.className = "quick-config-sub__head";
    const envLbl = document.createElement("strong");
    envLbl.textContent = "环境变量（自动联动 .env）";
    const addEnvBtn = document.createElement("button");
    addEnvBtn.type = "button";
    addEnvBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
    addEnvBtn.textContent = "新增变量";
    addEnvBtn.disabled = Boolean(svc.complex_structure);
    const envList = document.createElement("div");
    envList.className = "quick-config-rows";

    const paintEnvs = () => {
      envList.replaceChildren();
      svc.environment.forEach((entry, idx) => {
        if (entry.delete) return;
        const row = document.createElement("div");
        row.className = "quick-config-row quick-config-row--env";
        const keyInp = document.createElement("input");
        keyInp.className = "ui-input";
        keyInp.type = "text";
        keyInp.spellcheck = false;
        keyInp.placeholder = "VAR_NAME";
        keyInp.value = entry.key || "";
        keyInp.disabled = Boolean(svc.complex_structure);
        keyInp.addEventListener("input", () => {
          entry.key = keyInp.value.trim();
        });

        const valInp = document.createElement("input");
        valInp.className = "ui-input";
        const isSensitive = Boolean(entry.sensitive || isSensitiveEnvName(entry.key));
        valInp.type = isSensitive ? "password" : "text";
        valInp.autocomplete = isSensitive ? "new-password" : "off";
        valInp.spellcheck = false;
        valInp.value = entry.keep_value ? "" : (entry.value || "");
        valInp.placeholder = entry.keep_value
          ? "已配置（留空保持原值）"
          : (isSensitive ? "敏感值（自动存入 .env）" : "变量值");
        valInp.disabled = Boolean(svc.complex_structure);
        valInp.addEventListener("input", () => {
          entry.value = valInp.value;
          entry.keep_value = false;
        });

        const del = document.createElement("button");
        del.type = "button";
        del.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm";
        del.setAttribute("aria-label", `删除环境变量 ${entry.key || ""}`.trim());
        del.append(iconNode("trash"));
        del.disabled = Boolean(svc.complex_structure);
        del.addEventListener("click", () => {
          if (entry.existing || entry.in_env_file || entry.has_value) {
            if (!entry.key && entry.originalKey) entry.key = entry.originalKey;
            entry.delete = true;
          } else {
            svc.environment.splice(idx, 1);
          }
          paintEnvs();
        });
        row.append(keyInp, valInp, del);
        envList.append(row);
      });
    };

    addEnvBtn.addEventListener("click", () => {
      svc.environment.push({ key: "", originalKey: "", value: "", sensitive: false, keep_value: false, existing: false });
      paintEnvs();
    });
    paintEnvs();
    envHead.append(envLbl, addEnvBtn);
    envWrap.append(envHead, envList);
    card.append(envWrap);

    quickConfigContent.append(card);
  });
};

const openQuickConfigDrawer = async (app, focusService = "") => {
  if (!app || !quickConfigDialog) return;
  if (quickConfigState.abort) quickConfigState.abort.abort();
  const controller = new AbortController();
  quickConfigState.abort = controller;
  quickConfigState.app = app;
  quickConfigState.snapshot = null;
  quickConfigState.servicesDraft = [];
  if (quickConfigFeedback) { quickConfigFeedback.textContent = ""; quickConfigFeedback.hidden = true; }
  if (quickConfigContext) {
    quickConfigContext.textContent = `应用 ${app.meta?.display_name || app.name || app.id} · 无损修改常用参数并走标准 Diff 与风险确认`;
  }
  if (quickConfigContent) {
    quickConfigContent.replaceChildren();
    const loading = document.createElement("p");
    loading.className = "hint";
    loading.textContent = "正在解析 Compose 快捷配置…";
    quickConfigContent.append(loading);
  }
  if (quickConfigSubmit) quickConfigSubmit.disabled = true;
  quickConfigDialog.hidden = false;
  openDialog(quickConfigDialog, quickConfigCancel || quickConfigClose);
  try {
    const payload = await panelJSON(`api/apps/${encodeURIComponent(app.id)}/quick-config`, { signal: controller.signal });
    if (quickConfigState.abort !== controller) return;
    const snap = payload.quick_config || { supported: false };
    quickConfigState.snapshot = snap;
    quickConfigState.servicesDraft = (Array.isArray(snap.services) ? snap.services : []).map((svc) => ({
      name: svc.name,
      image: svc.image || "",
      initialImage: svc.image || "",
      ports: Array.isArray(svc.ports) ? [...svc.ports] : [],
      complex_ports: Boolean(svc.complex_ports),
      restart: svc.restart || "",
      cpus: svc.cpus || "",
      memory_limit: svc.memory_limit || "",
      complex_structure: Boolean(svc.complex_structure),
      environment: (Array.isArray(svc.environment) ? svc.environment : []).map((e) => ({
        key: e.key || "",
        originalKey: e.key || "",
        value: e.masked ? "" : (e.value || ""),
        has_value: Boolean(e.has_value),
        sensitive: Boolean(e.sensitive),
        masked: Boolean(e.masked),
        in_env_file: Boolean(e.in_env_file),
        keep_value: Boolean(e.masked && e.has_value),
        existing: true,
        delete: false,
      })),
    }));
    renderQuickConfigServices(focusService);
  } catch (err) {
    if (isAbortError(err)) return;
    if (quickConfigFeedback) {
      quickConfigFeedback.textContent = err?.message || "读取快捷配置失败";
      quickConfigFeedback.hidden = false;
    }
  } finally {
    if (quickConfigState.abort === controller) quickConfigState.abort = null;
  }
};

quickConfigDialog?.addEventListener("close", () => {
  if (quickConfigDialog.open) return;
  if (quickConfigState.abort) {
    quickConfigState.abort.abort();
    quickConfigState.abort = null;
  }
  quickConfigDialog.hidden = true;
});
quickConfigClose?.addEventListener("click", closeQuickConfigDrawer);
quickConfigCancel?.addEventListener("click", closeQuickConfigDrawer);
quickConfigOpenYaml?.addEventListener("click", async () => {
  const app = quickConfigState.app;
  closeQuickConfigDrawer();
  if (app) await showDetail(app.id, "compose");
});
quickConfigForm?.addEventListener("submit", async (event) => {
  event.preventDefault();
  const app = quickConfigState.app;
  if (!app || busy) return;
  if (quickConfigFeedback) { quickConfigFeedback.textContent = ""; quickConfigFeedback.hidden = true; }
  const patches = quickConfigState.servicesDraft
    .filter((svc) => !svc.complex_structure)
    .map((svc) => {
      const nextImage = svc.image.trim();
      const origImage = String(svc.initialImage || "").trim();
      const patch = {
        name: svc.name,
        ...(nextImage !== "" || nextImage !== origImage ? { image: nextImage } : {}),
        restart: svc.restart,
        cpus: svc.cpus,
        memory_limit: svc.memory_limit,
        environment: svc.environment
          .filter((e) => e.key && (e.delete || e.keep_value || e.value !== undefined))
          .map((e) => ({
            key: e.key,
            value: e.keep_value ? "" : (e.value || ""),
            keep_value: Boolean(e.keep_value),
            delete: Boolean(e.delete),
            sensitive: Boolean(e.sensitive || isSensitiveEnvName(e.key)),
            in_env_file: Boolean(e.in_env_file),
          })),
      };
      if (!svc.complex_ports) {
        patch.ports = svc.ports.map((p) => p.trim()).filter(Boolean);
      }
      return patch;
    });
  if (quickConfigSubmit) quickConfigSubmit.disabled = true;
  try {
    const draftRes = await sendPluginJSON(`api/apps/${encodeURIComponent(app.id)}/quick-config/apply-draft`, {
      services: patches,
    });
    const nextCompose = draftRes.lint_fix?.compose || "";
    const nextEnv = draftRes.lint_fix?.env ?? app.env ?? "";
    if (!nextCompose.trim()) {
      throw new Error("未生成有效的 Compose 配置");
    }
    const nextPayload = {
      id: app.id,
      agent_id: app.agent_id,
      compose: nextCompose,
      env: nextEnv,
      auto_update: app.auto_update === true,
    };
    closeQuickConfigDrawer();
    const diffOK = await confirmComposeDiff(app, nextPayload);
    if (!diffOK) return;
    showStatus(`正在应用快捷配置并重新部署 ${app.id}…`, false, "running");
    const deployed = await deployComposePayload(nextPayload);
    if (!deployed) return;
    if (detailApp && detailApp.id === app.id && detailComposeInput) {
      detailComposeInput.value = nextCompose;
      paintCodeEditor(detailComposeInput);
      if (detailEnvInput) {
        detailEnvInput.value = nextEnv;
        paintCodeEditor(detailEnvInput);
        envEditors.compose?.syncFromTextarea();
      }
      composeDraft.capture();
      updateDraftIndicators();
    }
    showStatus(`已应用 ${app.id} 的快捷配置。`, false, "succeeded");
    if (typeof refreshWorkspace === "function") {
      await refreshWorkspace({ forceRefresh: true });
    }
  } catch (err) {
    if (quickConfigDialog?.open && quickConfigFeedback) {
      quickConfigFeedback.textContent = err?.message || "快捷配置生成或保存失败";
      quickConfigFeedback.hidden = false;
    } else {
      showStatus(err?.message || "应用快捷配置失败", true);
    }
  } finally {
    if (quickConfigSubmit && quickConfigDialog?.open) quickConfigSubmit.disabled = false;
  }
});

// ── 4. Version History & Any-Two-Version Diff + Rollback (R4) ─────────────
const revisionsDialog = document.querySelector("#revisions-dialog");
const revisionsContext = document.querySelector("#revisions-context");
const revisionsFeedback = document.querySelector("#revisions-feedback");
const revisionsBaseSelect = document.querySelector("#revisions-base");
const revisionsTargetSelect = document.querySelector("#revisions-target");
const revisionsList = document.querySelector("#revisions-list");
const revisionsDiff = document.querySelector("#revisions-diff");
const revisionsClose = document.querySelector("#revisions-close");
const revisionsDone = document.querySelector("#revisions-done");

const REVISION_SOURCE_LABELS = {
  deploy: "首次部署",
  edit: "编辑保存",
  quick_config: "快捷配置",
  update: "镜像更新",
  rollback: "历史回滚",
  migrate: "跨节点迁移",
};

const revisionsState = {
  app: null,
  items: [],
  abort: null,
};

const closeRevisionsDrawer = () => {
  if (revisionsState.abort) {
    revisionsState.abort.abort();
    revisionsState.abort = null;
  }
  revisionsState.app = null;
  revisionsState.items = [];
  if (revisionsDialog) {
    if (revisionsDialog.open) revisionsDialog.close("cancel");
    revisionsDialog.hidden = true;
  }
};

const resolveRevisionCompose = (key) => {
  if (key === "current") {
    return { label: "当前配置", compose: revisionsState.app?.compose || "" };
  }
  const found = revisionsState.items.find((r) => r.id === key);
  if (!found) return { label: key, compose: "" };
  return { label: `v${found.version}`, compose: found.compose || "" };
};

const paintRevisionsDiff = () => {
  if (!revisionsDiff) return;
  revisionsDiff.replaceChildren();
  const baseKey = revisionsBaseSelect?.value || "";
  const targetKey = revisionsTargetSelect?.value || "";
  if (!baseKey || !targetKey) return;
  const base = resolveRevisionCompose(baseKey);
  const target = resolveRevisionCompose(targetKey);
  const lines = computeLineDiff(base.compose, target.compose);
  if (!lines.length) {
    revisionsDiff.append(buildDiffSectionNode(`${base.label} → ${target.label}`, [], {
      note: "所选两个版本的 compose.yaml 内容完全一致。",
      badge: "无差异",
    }));
  } else {
    revisionsDiff.append(buildDiffSectionNode(`${base.label} → ${target.label}`, lines, { redactCompose: true }));
  }
};

const rollbackToRevision = async (rev) => {
  const app = revisionsState.app;
  if (!app || !rev || busy) return;
  if (revisionsFeedback) { revisionsFeedback.textContent = ""; revisionsFeedback.hidden = true; }
  const ok = await confirmComposeDiff(app, {
    id: app.id,
    agent_id: app.agent_id,
    compose: rev.compose,
    env: "",
    auto_update: app.auto_update === true,
  });
  if (!ok) return;

  const submitRollback = async (confirmDigest = "") => sendPluginJSON(
    `api/apps/${encodeURIComponent(app.id)}/revisions/rollback`,
    {
      revision_id: rev.id,
      version: rev.version,
      ...(confirmDigest ? { confirm: confirmDigest } : {}),
    },
  );

  showStatus(`正在回滚 ${app.id} 至版本 v${rev.version}…`, false, "running");
  try {
    let payload;
    try {
      payload = await submitRollback("");
    } catch (err) {
      if (err && err.status === 409 && err.preview) {
        const riskOK = await confirmComposeRisk(err.preview, { id: app.id, agent_id: app.agent_id });
        if (!riskOK) return;
        payload = await submitRollback(err.preview.digest || "");
      } else {
        throw err;
      }
    }
    closeRevisionsDrawer();
    showStatus(`已将 ${app.id} 回滚至版本 v${rev.version}。`, false, "succeeded");
    if (Array.isArray(payload?.apps) && typeof renderApps === "function") {
      renderApps(payload.apps);
    }
    if (typeof showDetail === "function" && detailApp && detailApp.id === app.id) {
      await showDetail(app.id, detailSection);
    }
  } catch (err) {
    const missing = Array.isArray(err?.variables)
      ? err.variables.filter((v) => v && v.required && !v.present).map((v) => v.name)
      : [];
    const msg = missing.length
      ? `${err.message || "回滚失败"}（缺少变量：${missing.join("、")}）`
      : (err?.message || "回滚至历史版本失败");
    if (revisionsDialog?.open && revisionsFeedback) {
      revisionsFeedback.textContent = msg;
      revisionsFeedback.hidden = false;
    }
    showStatus(msg, true);
  }
};

const paintRevisionsDrawer = () => {
  const items = revisionsState.items;
  if (revisionsBaseSelect && revisionsTargetSelect) {
    revisionsBaseSelect.replaceChildren();
    revisionsTargetSelect.replaceChildren();
    const opts = [
      { value: "current", label: "当前运行配置" },
      ...items.map((r) => ({
        value: r.id,
        label: `v${r.version} · ${REVISION_SOURCE_LABELS[r.source] || r.source} · ${formatCompactTime(r.created_at)}`,
      })),
    ];
    opts.forEach((opt) => {
      const o1 = document.createElement("option");
      o1.value = opt.value;
      o1.textContent = opt.label;
      revisionsBaseSelect.append(o1);
      const o2 = document.createElement("option");
      o2.value = opt.value;
      o2.textContent = opt.label;
      revisionsTargetSelect.append(o2);
    });
    if (items.length >= 1) {
      revisionsBaseSelect.value = items[items.length > 1 ? 1 : 0].id;
      revisionsTargetSelect.value = "current";
    }
  }
  if (revisionsList) {
    revisionsList.replaceChildren();
    if (!items.length) {
      const empty = document.createElement("p");
      empty.className = "hint";
      empty.textContent = "暂无历史修订记录；每次部署、保存 Compose、快捷配置或镜像更新后会自动记录快照。";
      revisionsList.append(empty);
    } else {
      items.forEach((rev) => {
        const row = document.createElement("article");
        row.className = "revision-row";
        row.dataset.revisionId = rev.id;
        row.dataset.version = String(rev.version);

        const info = document.createElement("div");
        info.className = "revision-row__info";
        const top = document.createElement("div");
        top.className = "revision-row__head";
        const ver = document.createElement("strong");
        ver.textContent = `v${rev.version}`;
        const srcBadge = document.createElement("span");
        srcBadge.className = "ui-badge ui-badge--plain";
        srcBadge.textContent = REVISION_SOURCE_LABELS[rev.source] || rev.source || "编辑";
        const time = document.createElement("span");
        time.className = "hint";
        time.textContent = formatCompactTime(rev.created_at);
        top.append(ver, srcBadge, time);
        if (rev.actor) {
          const actor = document.createElement("span");
          actor.className = "hint";
          actor.textContent = rev.actor;
          top.append(actor);
        }
        info.append(top);
        if (rev.summary) {
          const sum = document.createElement("p");
          sum.className = "revision-row__summary";
          sum.textContent = rev.summary;
          info.append(sum);
        }
        if (Array.isArray(rev.env_keys) && rev.env_keys.length) {
          const keys = document.createElement("p");
          keys.className = "revision-row__env-keys";
          keys.textContent = `.env 键名：${rev.env_keys.join("、")}`;
          info.append(keys);
        }

        const acts = document.createElement("div");
        acts.className = "revision-row__actions";
        const diffBtn = document.createElement("button");
        diffBtn.type = "button";
        diffBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
        diffBtn.textContent = "与当前对比";
        diffBtn.addEventListener("click", () => {
          if (revisionsBaseSelect) revisionsBaseSelect.value = rev.id;
          if (revisionsTargetSelect) revisionsTargetSelect.value = "current";
          paintRevisionsDiff();
        });
        const rbBtn = document.createElement("button");
        rbBtn.type = "button";
        rbBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
        rbBtn.dataset.revisionRollback = rev.id;
        rbBtn.textContent = "回滚至此版本";
        rbBtn.disabled = !isAppNodeReady(revisionsState.app);
        rbBtn.addEventListener("click", () => rollbackToRevision(rev));
        acts.append(diffBtn, rbBtn);

        row.append(info, acts);
        revisionsList.append(row);
      });
    }
  }
  paintRevisionsDiff();
};

const openRevisionsDrawer = async (app) => {
  if (!app || !revisionsDialog) return;
  if (revisionsState.abort) revisionsState.abort.abort();
  const controller = new AbortController();
  revisionsState.abort = controller;
  revisionsState.app = app;
  revisionsState.items = [];
  if (revisionsFeedback) { revisionsFeedback.textContent = ""; revisionsFeedback.hidden = true; }
  if (revisionsContext) {
    revisionsContext.textContent = `应用 ${app.meta?.display_name || app.name || app.id} · 保留最近 20 条不含 .env 明文的配置快照`;
  }
  if (revisionsList) {
    revisionsList.replaceChildren();
    const loading = document.createElement("p");
    loading.className = "hint";
    loading.textContent = "正在加载配置版本历史…";
    revisionsList.append(loading);
  }
  if (revisionsDiff) revisionsDiff.replaceChildren();
  revisionsDialog.hidden = false;
  openDialog(revisionsDialog, revisionsDone || revisionsClose);
  try {
    const payload = await panelJSON(`api/apps/${encodeURIComponent(app.id)}/revisions`, { signal: controller.signal });
    if (revisionsState.abort !== controller) return;
    revisionsState.items = Array.isArray(payload.revisions) ? payload.revisions : [];
    paintRevisionsDrawer();
  } catch (err) {
    if (isAbortError(err)) return;
    if (revisionsFeedback) {
      revisionsFeedback.textContent = err?.message || "读取配置版本历史失败";
      revisionsFeedback.hidden = false;
    }
  } finally {
    if (revisionsState.abort === controller) revisionsState.abort = null;
  }
};

revisionsDialog?.addEventListener("close", () => {
  if (revisionsDialog.open) return;
  if (revisionsState.abort) {
    revisionsState.abort.abort();
    revisionsState.abort = null;
  }
  revisionsDialog.hidden = true;
});
revisionsClose?.addEventListener("click", closeRevisionsDrawer);
revisionsDone?.addEventListener("click", closeRevisionsDrawer);
revisionsBaseSelect?.addEventListener("change", paintRevisionsDiff);
revisionsTargetSelect?.addEventListener("change", paintRevisionsDiff);

// ── 5. Remote Compose URL Import in Deploy Drawer (R4) ────────────────────
const urlImportPanel = document.querySelector("#url-import-panel");
const urlImportInput = document.querySelector("#url-import-input");
const urlImportBtn = document.querySelector("#url-import-btn");
const urlImportClear = document.querySelector("#url-import-clear");
const urlImportError = document.querySelector("#url-import-error");
const urlImportInfo = document.querySelector("#url-import-info");

const resetUrlImportPanel = () => {
  if (urlImportInput) urlImportInput.value = "";
  if (urlImportError) { urlImportError.textContent = ""; urlImportError.hidden = true; }
  if (urlImportInfo) { urlImportInfo.textContent = ""; urlImportInfo.hidden = true; }
  if (urlImportPanel) urlImportPanel.open = false;
};

const importComposeFromUrl = async () => {
  if (!urlImportInput || busy) return;
  const rawUrl = urlImportInput.value.trim();
  if (urlImportError) { urlImportError.textContent = ""; urlImportError.hidden = true; }
  if (urlImportInfo) { urlImportInfo.textContent = ""; urlImportInfo.hidden = true; }
  if (!rawUrl) {
    if (urlImportError) {
      urlImportError.textContent = "请输入公开的 HTTPS Compose 文件链接。";
      urlImportError.hidden = false;
    }
    urlImportInput.focus();
    return;
  }
  if (urlImportBtn) urlImportBtn.disabled = true;
  try {
    const current = beginImport("create");
    const payload = await sendPluginJSON("api/compose/import-url", { url: rawUrl });
    const imported = payload.imported_compose;
    if (!imported || !imported.compose) {
      throw new Error("远程文件未包含有效 Compose 内容。");
    }
    if (!urlImportPanel.open || urlImportInput.value.trim() !== rawUrl ||
      !(await allowDraftReplacement("create", ["compose"], current))) return;
    if (composeInput) {
      composeInput.value = imported.compose;
      paintCodeEditor(composeInput);
    }
    createDraft.touch();
    updateDraftIndicators();
    if (Array.isArray(imported.variables) && envEditors.create) {
      envEditors.create.renderVariables(imported.variables);
    }
    schedulePreflight("create", true);
    if (typeof syncCreateIngressPorts === "function") syncCreateIngressPorts();
    if (typeof renderTemplateAssistant === "function") renderTemplateAssistant();
    finishCreateSource("远程 URL", "url");
    showStatus("已导入远程 Compose 草稿，请核对配置后部署。", false);
  } catch (err) {
    if (urlImportError) {
      urlImportError.textContent = err?.message || "导入远程 Compose URL 失败";
      urlImportError.hidden = false;
    }
  } finally {
    if (urlImportBtn) urlImportBtn.disabled = busy;
  }
};

urlImportBtn?.addEventListener("click", importComposeFromUrl);
urlImportClear?.addEventListener("click", () => {
  if (urlImportInput) urlImportInput.value = "";
  if (urlImportError) { urlImportError.textContent = ""; urlImportError.hidden = true; }
  if (urlImportInfo) { urlImportInfo.textContent = ""; urlImportInfo.hidden = true; }
  urlImportInput?.focus();
});

// ── 6. Inline Release Notes Preview inside Update Modal (R4) ──────────────
const releaseNotesControllers = new Set();

const abortReleaseNotesRequests = () => {
  releaseNotesControllers.forEach((ctrl) => ctrl.abort());
  releaseNotesControllers.clear();
};

const renderReleaseNotesBox = (host, report) => {
  host.replaceChildren();
  const box = document.createElement("div");
  box.className = "release-notes-box";
  box.dataset.available = String(Boolean(report?.available));

  const head = document.createElement("div");
  head.className = "release-notes-box__head";
  const title = document.createElement("strong");
  title.textContent = "变更摘要 / Release Notes";
  head.append(title);

  if (report?.version_span) {
    const span = document.createElement("code");
    span.className = "release-notes-box__span";
    span.textContent = report.version_span;
    head.append(span);
  }
  if (report?.major_upgrade) {
    const major = document.createElement("span");
    major.className = "ui-badge ui-badge--warning";
    major.textContent = "跨主版本 · 注意破坏性变更";
    head.append(major);
  }
  if (report?.release_url) {
    const link = document.createElement("a");
    link.className = "overview-release-link";
    link.href = report.release_url;
    link.target = "_blank";
    link.rel = "noopener noreferrer";
    link.append(document.createTextNode("查看 Releases"), iconNode("external"));
    head.append(link);
  }
  box.append(head);

  if (report?.available && report.summary) {
    const summary = document.createElement("p");
    summary.className = "release-notes-box__summary";
    summary.textContent = report.summary;
    box.append(summary);

    const releases = Array.isArray(report.releases) ? report.releases : [];
    if (releases.length > 1) {
      const details = document.createElement("details");
      details.className = "release-notes-box__more";
      const sum = document.createElement("summary");
      sum.textContent = `查看全部 ${releases.length} 个版本说明`;
      details.append(sum);
      const list = document.createElement("ul");
      list.className = "release-notes-box__list";
      releases.forEach((item) => {
        const li = document.createElement("li");
        const ver = document.createElement("strong");
        ver.textContent = item.tag || item.name || "";
        li.append(ver);
        if (item.summary) {
          const text = document.createElement("span");
          text.textContent = `：${item.summary}`;
          li.append(text);
        }
        list.append(li);
      });
      details.append(list);
      box.append(details);
    }
  } else {
    const fallback = document.createElement("p");
    fallback.className = "hint release-notes-box__fallback";
    fallback.textContent = report?.summary || "暂无法自动拉取上游发布说明，可通过右侧链接核对版本差异。";
    box.append(fallback);
  }

  host.append(box);
};

const mountReleaseNotesPreview = (container, { image = "", fromTag = "", toTag = "", serviceName = "" } = {}) => {
  if (!container || !image || !toTag) return;
  container.replaceChildren();
  const details = document.createElement("details");
  details.className = "release-notes-disclosure";
  const summary = document.createElement("summary");
  summary.className = "release-notes-disclosure__summary";
  const baseSpan = fromTag && toTag ? `${fromTag} → ${toTag}` : toTag;
  const spanText = serviceName ? `${serviceName}: ${baseSpan}` : baseSpan;
  summary.textContent = `变更摘要 / Release Notes（${spanText}）`;
  const body = document.createElement("div");
  body.className = "release-notes-disclosure__body";
  details.append(summary, body);
  container.append(details);

  let loaded = false;
  const loadNow = () => {
    if (loaded) return;
    loaded = true;
    const controller = new AbortController();
    releaseNotesControllers.add(controller);
    body.replaceChildren();
    const loading = document.createElement("p");
    loading.className = "hint release-notes-loading";
    loading.textContent = "正在获取版本变更摘要…";
    body.append(loading);

    const qs = new URLSearchParams({ image, from: fromTag || "", to: toTag || "" }).toString();
    panelJSON(`api/images/release-notes?${qs}`, { signal: controller.signal })
      .then((payload) => {
        if (controller.signal.aborted) return;
        renderReleaseNotesBox(body, payload.release_notes || null);
      })
      .catch((err) => {
        if (isAbortError(err) || controller.signal.aborted) return;
        renderReleaseNotesBox(body, {
          available: false,
          version_span: spanText,
          summary: "上游 Release Notes 暂不可达，请核对版本跨度或前往上游仓库查看。",
        });
      })
      .finally(() => {
        releaseNotesControllers.delete(controller);
      });
  };

  details.addEventListener("toggle", () => {
    if (details.open) loadNow();
  });
};

updateDialog?.addEventListener("close", abortReleaseNotesRequests);

// ── 7. Overview Anomaly Smart Diagnostics Card (R3) ───────────────────────
let overviewDiagAbort = null;
let overviewDiagSeq = 0;

const abortOverviewDiagnostics = () => {
  overviewDiagSeq += 1;
  if (overviewDiagAbort) {
    overviewDiagAbort.abort();
    overviewDiagAbort = null;
  }
};

const appNeedsDiagnostics = (app) => {
  if (!app) return false;
  if (app.status === "异常" || app.status === "部分异常") return true;
  if (Array.isArray(app.anomaly_badges) && app.anomaly_badges.length > 0) return true;
  return serviceImages(app).some((svc) => {
    const st = String(svc.runtime_state || "").toLowerCase();
    const h = String(svc.health || "").toLowerCase();
    return st === "unhealthy" || st === "restarting" || st === "dead" || h === "unhealthy" || Number(svc.exit_code || 0) !== 0;
  });
};

const DIAG_ACTION_LABELS = {
  logs: { label: "查看日志", icon: "terminal" },
  quick_config: { label: "快捷配置", icon: "edit" },
  rollback: { label: "回滚历史版本", icon: "pulse" },
  inspect: { label: "容器详情", icon: "search" },
  restart: { label: "重启服务", icon: "refresh" },
  recreate: { label: "重建服务", icon: "layers" },
};

const runDiagnosticAction = (app, action) => {
  if (!app || !action || busy) return;
  const svc = action.service || "";
  switch (action.kind) {
    case "logs":
      if (svc) openServiceLogs(svc);
      else setDetailSection("logs");
      break;
    case "quick_config":
      openQuickConfigDrawer(app, svc);
      break;
    case "rollback":
      openRevisionsDrawer(app);
      break;
    case "inspect":
      if (typeof openDetailInspectDrawer === "function") openDetailInspectDrawer(app, svc);
      break;
    case "restart":
      if (svc && typeof runSingleServiceAction === "function") runSingleServiceAction(app, svc, "restart");
      else runAppAction(app, { id: "restart", label: "重启" });
      break;
    case "recreate":
      if (svc && typeof runSingleServiceAction === "function") runSingleServiceAction(app, svc, "recreate");
      else runAppAction(app, { id: "restart", label: "重启" });
      break;
    default:
      break;
  }
};

const renderDiagnosticsCard = (slotNode, app, report) => {
  if (!slotNode || !slotNode.isConnected) return;
  slotNode.replaceChildren();
  const findings = Array.isArray(report?.findings) ? report.findings : [];
  if (!findings.length || report?.healthy === true) {
    slotNode.hidden = true;
    return;
  }
  const card = document.createElement("section");
  card.id = "overview-diagnostics-card";
  card.className = "ui-card diag-card";
  card.setAttribute("role", "region");
  card.setAttribute("aria-label", "异常容器智能诊断");

  const head = document.createElement("div");
  head.className = "diag-card__head";
  const headCopy = document.createElement("div");
  headCopy.className = "diag-card__title-wrap";
  const title = document.createElement("h3");
  title.append(iconNode("alert"), document.createTextNode(`智能故障诊断（${findings.length} 项）`));
  headCopy.append(title);
  if (report.degraded) {
    const deg = document.createElement("span");
    deg.className = "ui-badge ui-badge--plain";
    deg.textContent = "基础诊断模式（旧版 Agent 降级）";
    headCopy.append(deg);
  }
  const rerunBtn = document.createElement("button");
  rerunBtn.type = "button";
  rerunBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
  rerunBtn.append(iconNode("refresh"), document.createTextNode("重新诊断"));
  rerunBtn.addEventListener("click", () => loadOverviewDiagnostics(app, slotNode, { force: true }));
  head.append(headCopy, rerunBtn);
  card.append(head);

  const list = document.createElement("div");
  list.className = "diag-findings";
  const nodeOperable = isAppNodeReady(app);

  findings.forEach((finding) => {
    const item = document.createElement("article");
    item.className = "diag-finding";
    item.dataset.severity = finding.severity || "warning";
    item.dataset.code = finding.code || "";

    const fHead = document.createElement("div");
    fHead.className = "diag-finding__head";
    const sevBadge = document.createElement("span");
    sevBadge.className = finding.severity === "critical"
      ? "ui-badge ui-badge--danger"
      : finding.severity === "warning"
        ? "ui-badge ui-badge--warning"
        : "ui-badge";
    sevBadge.textContent = finding.severity === "critical" ? "严重" : (finding.severity === "warning" ? "警告" : "提示");
    fHead.append(sevBadge);
    if (finding.service) {
      const svcTag = document.createElement("code");
      svcTag.className = "diag-finding__service";
      svcTag.textContent = finding.service;
      fHead.append(svcTag);
    }
    const fTitle = document.createElement("strong");
    fTitle.textContent = finding.title || finding.code || "运行异常";
    fHead.append(fTitle);
    item.append(fHead);

    if (finding.reason) {
      const reason = document.createElement("p");
      reason.className = "diag-finding__reason";
      reason.textContent = finding.reason;
      item.append(reason);
    }

    const evidence = Array.isArray(finding.evidence) ? finding.evidence.filter(Boolean) : [];
    if (evidence.length) {
      const evList = document.createElement("ul");
      evList.className = "diag-finding__evidence";
      evidence.forEach((ev) => {
        const li = document.createElement("li");
        li.textContent = ev;
        evList.append(li);
      });
      item.append(evList);
    }

    if (finding.log_excerpt) {
      const details = document.createElement("details");
      details.className = "diag-finding__logs";
      const sum = document.createElement("summary");
      sum.textContent = "末尾脱敏错误日志摘录";
      const pre = document.createElement("pre");
      pre.className = "diag-log-excerpt";
      pre.textContent = finding.log_excerpt;
      details.append(sum, pre);
      item.append(details);
    }

    const actions = Array.isArray(finding.actions) ? finding.actions : [];
    if (actions.length) {
      const bar = document.createElement("div");
      bar.className = "diag-finding__actions";
      actions.forEach((act) => {
        const spec = DIAG_ACTION_LABELS[act.kind];
        if (!spec) return;
        const btn = document.createElement("button");
        btn.type = "button";
        btn.className = "ui-btn ui-btn--secondary ui-btn--sm";
        btn.dataset.diagAction = act.kind;
        if (act.service) btn.dataset.diagService = act.service;
        btn.append(iconNode(spec.icon), document.createTextNode(spec.label));
        if (!nodeOperable && (act.kind === "restart" || act.kind === "recreate" || act.kind === "rollback" || act.kind === "quick_config")) {
          btn.disabled = true;
        }
        btn.addEventListener("click", () => runDiagnosticAction(app, act));
        bar.append(btn);
      });
      item.append(bar);
    }

    list.append(item);
  });

  card.append(list);
  slotNode.append(card);
  slotNode.hidden = false;
};

const loadOverviewDiagnostics = async (app, slotNode, { force = false } = {}) => {
  if (!slotNode) return;
  if (!app || (!force && !appNeedsDiagnostics(app))) {
    slotNode.hidden = true;
    return;
  }
  abortOverviewDiagnostics();
  const controller = new AbortController();
  overviewDiagAbort = controller;
  const seq = ++overviewDiagSeq;
  try {
    const payload = await panelJSON(`api/apps/${encodeURIComponent(app.id)}/diagnostics`, { signal: controller.signal });
    if (seq !== overviewDiagSeq || !slotNode.isConnected) return;
    renderDiagnosticsCard(slotNode, app, payload.diagnostics || null);
  } catch (err) {
    if (isAbortError(err) || seq !== overviewDiagSeq) return;
    slotNode.hidden = true;
  } finally {
    if (overviewDiagAbort === controller) overviewDiagAbort = null;
  }
};

// ── 8. Compose Section Header Button Bindings ─────────────────────────────
document.querySelector("#compose-quick-config")?.addEventListener("click", () => {
  if (detailApp && !busy) openQuickConfigDrawer(detailApp);
});
document.querySelector("#compose-revisions-btn")?.addEventListener("click", () => {
  if (detailApp && !busy) openRevisionsDrawer(detailApp);
});
document.querySelector("#compose-export-bundle")?.addEventListener("click", () => {
  if (detailApp && !busy) openBundleExportDialog(detailApp);
});

// ── 9. Cross-Node Migration 3-Step Wizard (R6) ────────────────────────────
const migrateDialog = document.querySelector("#migrate-dialog");
const migrateContext = document.querySelector("#migrate-dialog-context");
const migrateClose = document.querySelector("#migrate-dialog-close");
const migrateFeedback = document.querySelector("#migrate-feedback");
const migrateStepsEl = document.querySelector("#migrate-steps");
const migratePane1 = document.querySelector("#migrate-pane-1");
const migratePane2 = document.querySelector("#migrate-pane-2");
const migratePane3 = document.querySelector("#migrate-pane-3");
const migrateSourceSummary = document.querySelector("#migrate-source-summary");
const migrateTargetAgent = document.querySelector("#migrate-target-agent");
const migrateRepo = document.querySelector("#migrate-repo");
const migrateRepoEmpty = document.querySelector("#migrate-repo-empty");
const migrateOpenReposBtn = document.querySelector("#migrate-open-repos");
const migrateTargetAppId = document.querySelector("#migrate-target-app-id");
const migrateTargetIdHint = document.querySelector("#migrate-target-id-hint");
const migrateNote = document.querySelector("#migrate-note");
const migrateStopConsistency = document.querySelector("#migrate-stop-consistency");
const migrateSwitchIngress = document.querySelector("#migrate-switch-ingress");
const migrateStopSource = document.querySelector("#migrate-stop-source");
const migratePreviewBody = document.querySelector("#migrate-preview-body");
const migrateProgressBody = document.querySelector("#migrate-progress-body");
const migratePrevBtn = document.querySelector("#migrate-prev");
const migrateCancelBtn = document.querySelector("#migrate-cancel");
const migrateNextPreviewBtn = document.querySelector("#migrate-next-preview");
const migrateStartBtn = document.querySelector("#migrate-start");
const migrateOpenActivityBtn = document.querySelector("#migrate-open-activity");
const migrateOpenTargetBtn = document.querySelector("#migrate-open-target");

const MIGRATE_STAGE_META = [
  { key: "preflight", label: "迁移前预检" },
  { key: "backup", label: "创建源节点快照并上传 S3" },
  { key: "restore", label: "目标节点恢复并启动" },
  { key: "switch_ingress", label: "切换关联 HTTP 入口" },
  { key: "stop_source", label: "按需停止源节点旧应用" },
];

const migrateWizardState = {
  app: null,
  step: 1,
  preview: null,
  task: null,
  pollTimer: null,
  pollSeq: 0,
  submitting: false,
  targetAgentID: "",
  targetAppID: "",
};

const getMigrationAvailability = (app) => {
  const all = Array.isArray(agentsCache) ? agentsCache : [];
  if (all.length < 2) {
    return {
      available: false,
      reason: "当前仅部署了单个节点，需要至少 2 台部署节点才可执行跨节点迁移。",
      candidates: [],
    };
  }
  const sourceID = String(app?.agent_id || "");
  const otherOnline = all.filter((item) => item && item.id !== sourceID && isAgentOnline(item));
  if (!otherOnline.length) {
    return {
      available: false,
      reason: "当前没有可用的其他在线节点，无法执行跨节点迁移。",
      candidates: [],
    };
  }
  return { available: true, reason: "", candidates: otherOnline };
};

const stopMigratePolling = () => {
  migrateWizardState.pollSeq += 1;
  if (migrateWizardState.pollTimer) {
    clearTimeout(migrateWizardState.pollTimer);
    migrateWizardState.pollTimer = null;
  }
};

const setMigrateFeedback = (msg = "") => {
  if (!migrateFeedback) return;
  migrateFeedback.textContent = msg;
  migrateFeedback.hidden = !msg;
};

const syncMigrateTargetIdHint = () => {
  if (!migrateTargetIdHint || !migrateWizardState.app) return;
  const raw = String(migrateTargetAppId?.value || "").trim() || migrateWizardState.app.id;
  if (raw === migrateWizardState.app.id) {
    migrateTargetIdHint.textContent = "同名迁移：完成后托管归属切换至目标节点，源节点旧容器保留在未纳管容器中，绝不删除源数据。";
  } else {
    migrateTargetIdHint.textContent = `改名迁移：将在目标节点创建新应用「${raw}」，源应用「${migrateWizardState.app.id}」完整保留。`;
  }
};

const syncMigrateStepUI = () => {
  const step = migrateWizardState.step;
  if (migrateStepsEl) {
    migrateStepsEl.querySelectorAll("[data-migrate-step]").forEach((li) => {
      const n = Number(li.dataset.migrateStep || 0);
      li.dataset.state = n < step ? "done" : (n === step ? "active" : "pending");
      if (n === step) li.setAttribute("aria-current", "step");
      else li.removeAttribute("aria-current");
    });
  }
  if (migratePane1) migratePane1.hidden = step !== 1;
  if (migratePane2) migratePane2.hidden = step !== 2;
  if (migratePane3) migratePane3.hidden = step !== 3;

  const taskStatus = String(migrateWizardState.task?.status || "");
  const isTerminal = ["succeeded", "failed", "canceled", "skipped"].includes(taskStatus);

  if (migratePrevBtn) migratePrevBtn.hidden = step !== 2 || migrateWizardState.submitting;
  if (migrateNextPreviewBtn) {
    migrateNextPreviewBtn.hidden = step !== 1;
    const hasAgent = Boolean(migrateTargetAgent?.value);
    const hasRepo = Boolean(migrateRepo?.value);
    migrateNextPreviewBtn.disabled = migrateWizardState.submitting || !hasAgent || !hasRepo;
  }
  if (migrateStartBtn) {
    migrateStartBtn.hidden = step !== 2;
    migrateStartBtn.disabled = migrateWizardState.submitting || !migrateWizardState.preview?.can_migrate;
  }
  if (migrateCancelBtn) {
    migrateCancelBtn.textContent = step === 3 ? (isTerminal ? "关闭" : "后台运行并关闭") : "取消";
    migrateCancelBtn.disabled = false;
  }
  if (migrateOpenActivityBtn) migrateOpenActivityBtn.hidden = step !== 3;
  if (migrateOpenTargetBtn) migrateOpenTargetBtn.hidden = !(step === 3 && taskStatus === "succeeded");
};

const buildMigratePayload = () => ({
  target_agent_id: String(migrateTargetAgent?.value || "").trim(),
  target_app_id: String(migrateTargetAppId?.value || "").trim() || (migrateWizardState.app?.id || ""),
  repository_id: String(migrateRepo?.value || "").trim(),
  stop_for_consistency: Boolean(migrateStopConsistency?.checked),
  switch_ingress: Boolean(migrateSwitchIngress?.checked),
  stop_source: Boolean(migrateStopSource?.checked),
  note: String(migrateNote?.value || "").trim(),
});

const renderMigratePreview = (preview) => {
  if (!migratePreviewBody) return;
  migratePreviewBody.replaceChildren();
  if (!preview) return;

  const summary = document.createElement("dl");
  summary.className = "restore-summary";
  const addRow = (k, v) => {
    const dt = document.createElement("dt");
    dt.textContent = k;
    const dd = document.createElement("dd");
    dd.textContent = v;
    summary.append(dt, dd);
  };
  const srcNode = agentDisplayName(agentByID(preview.source_agent_id)) || preview.source_agent_id;
  const dstNode = agentDisplayName(agentByID(preview.target_agent_id)) || preview.target_agent_id;
  addRow("源应用 / 节点", `${preview.source_app_id} · ${srcNode}`);
  addRow("目标应用 / 节点", `${preview.target_app_id} · ${dstNode}${preview.same_app_id ? "（同名迁移）" : "（改名迁移）"}`);
  addRow("中转 S3 仓库", preview.repository_name || preview.repository_id || "未配置");
  addRow("目标节点状态", preview.target_agent_ready ? "在线 · Docker 已就绪" : (preview.target_agent_online ? "在线 · Docker 未就绪" : "离线"));
  migratePreviewBody.append(summary);

  const blocking = Array.isArray(preview.blocking_reasons) ? preview.blocking_reasons.filter(Boolean) : [];
  if (blocking.length) {
    const box = document.createElement("div");
    box.className = "migrate-callout migrate-callout--danger";
    box.setAttribute("role", "alert");
    const h = document.createElement("strong");
    h.textContent = "存在阻塞项，暂时无法开始迁移";
    const ul = document.createElement("ul");
    blocking.forEach((reason) => {
      const li = document.createElement("li");
      li.textContent = reason;
      ul.append(li);
    });
    box.append(h, ul);
    migratePreviewBody.append(box);
  }

  const warnings = Array.isArray(preview.warnings) ? preview.warnings.filter(Boolean) : [];
  if (warnings.length) {
    const box = document.createElement("div");
    box.className = "migrate-callout migrate-callout--warning";
    const h = document.createElement("strong");
    h.textContent = "迁移注意事项";
    const ul = document.createElement("ul");
    warnings.forEach((w) => {
      const li = document.createElement("li");
      li.textContent = w;
      ul.append(li);
    });
    box.append(h, ul);
    migratePreviewBody.append(box);
  }

  // Backup scope card
  const scope = preview.backup_scope || {};
  const scopeBox = document.createElement("section");
  scopeBox.className = "migrate-section-card";
  const scopeTitle = document.createElement("h4");
  scopeTitle.textContent = "迁移包含范围";
  const scopeTags = document.createElement("div");
  scopeTags.className = "notify-event-tags";
  const addChip = (text, cls = "app-meta-chip") => {
    const chip = document.createElement("span");
    chip.className = cls;
    chip.textContent = text;
    scopeTags.append(chip);
  };
  addChip("compose.yaml");
  if (preview.has_env) addChip(".env");
  (scope.relative_mounts || []).forEach((m) => addChip(`相对挂载：${m}`));
  (scope.named_volumes || []).forEach((v) => addChip(`命名卷：${v}`, "app-meta-chip app-meta-chip--group"));
  scopeBox.append(scopeTitle, scopeTags);

  const skippedBinds = Array.isArray(scope.skipped_host_binds) ? scope.skipped_host_binds : [];
  if (skippedBinds.length) {
    const skipNote = document.createElement("p");
    skipNote.className = "hint";
    skipNote.textContent = `以下宿主机绝对路径挂载将被跳过，迁移后需在目标节点人工同步：${skippedBinds.join("、")}`;
    scopeBox.append(skipNote);
  }
  migratePreviewBody.append(scopeBox);

  // Port conflicts
  const conflicts = Array.isArray(preview.port_conflicts) ? preview.port_conflicts : [];
  if (conflicts.length) {
    const portBox = document.createElement("section");
    portBox.className = "migrate-section-card";
    const h = document.createElement("h4");
    h.textContent = `目标节点端口冲突（${conflicts.length}）`;
    const ul = document.createElement("ul");
    ul.className = "migrate-plain-list";
    conflicts.forEach((c) => {
      const li = document.createElement("li");
      li.textContent = c.message || `端口 :${c.port} 已被 ${c.app_id || c.container || "其他服务"} 占用`;
      ul.append(li);
    });
    portBox.append(h, ul);
    migratePreviewBody.append(portBox);
  }

  // HTTP ingress rules
  const rulesBox = document.createElement("section");
  rulesBox.className = "migrate-section-card";
  const rulesHead = document.createElement("h4");
  rulesHead.textContent = "关联 HTTP 入口清单";
  rulesBox.append(rulesHead);
  const rules = Array.isArray(preview.http_rules) ? preview.http_rules : [];
  if (preview.http_rules_error) {
    const err = document.createElement("p");
    err.className = "hint";
    err.textContent = preview.http_rules_error;
    rulesBox.append(err);
  } else if (!rules.length) {
    const empty = document.createElement("p");
    empty.className = "hint";
    empty.textContent = "该应用暂无关联 HTTP 入口，无需切换入口。";
    rulesBox.append(empty);
  } else {
    const ul = document.createElement("ul");
    ul.className = "migrate-plain-list";
    rules.forEach((r) => {
      const li = document.createElement("li");
      li.textContent = `${r.domain || r.ref} → 端口 ${r.port || "—"}`;
      ul.append(li);
    });
    rulesBox.append(ul);
  }
  migratePreviewBody.append(rulesBox);
};

const renderMigrateProgress = (task) => {
  if (!migrateProgressBody) return;
  migrateProgressBody.replaceChildren();
  if (!task) return;

  const statusMap = {
    queued: { label: "排队中", cls: "ui-badge ui-badge--primary" },
    running: { label: "进行中", cls: "ui-badge ui-badge--primary" },
    succeeded: { label: "已完成", cls: "ui-badge ui-badge--success" },
    failed: { label: "失败", cls: "ui-badge ui-badge--danger" },
    skipped: { label: "已跳过", cls: "ui-badge ui-badge--warning" },
    canceled: { label: "已取消", cls: "ui-badge ui-badge--warning" },
  };
  const topMeta = statusMap[task.status] || { label: task.status || "进行中", cls: "ui-badge" };

  const head = document.createElement("div");
  head.className = "migrate-progress-head";
  const badge = document.createElement("span");
  badge.className = topMeta.cls;
  badge.textContent = topMeta.label;
  const summary = document.createElement("strong");
  summary.textContent = task.summary || "跨节点迁移任务";
  head.append(badge, summary);
  migrateProgressBody.append(head);

  const progress = Math.max(0, Math.min(100, Number(task.progress || (task.status === "succeeded" ? 100 : 10))));
  const bar = document.createElement("div");
  bar.className = "activity-progress";
  bar.setAttribute("role", "progressbar");
  bar.setAttribute("aria-valuenow", String(progress));
  bar.setAttribute("aria-valuemin", "0");
  bar.setAttribute("aria-valuemax", "100");
  const fill = document.createElement("span");
  fill.style.width = `${progress}%`;
  bar.append(fill);
  migrateProgressBody.append(bar);

  const itemsByKey = new Map();
  (Array.isArray(task.items) ? task.items : []).forEach((it) => {
    if (it?.app_id) itemsByKey.set(it.app_id, it);
  });

  const list = document.createElement("ol");
  list.className = "migrate-stage-list";
  MIGRATE_STAGE_META.forEach((stage) => {
    const it = itemsByKey.get(stage.key);
    const st = it?.status || (task.status === "succeeded" ? "succeeded" : "queued");
    const stInfo = statusMap[st] || { label: st, cls: "ui-badge" };
    const li = document.createElement("li");
    li.className = "migrate-stage-item";
    li.dataset.stage = stage.key;
    li.dataset.status = st;

    const row = document.createElement("div");
    row.className = "migrate-stage-item__row";
    const name = document.createElement("strong");
    name.textContent = stage.label;
    const stBadge = document.createElement("span");
    stBadge.className = stInfo.cls;
    stBadge.textContent = stInfo.label;
    row.append(name, stBadge);
    li.append(row);

    if (it?.summary) {
      const desc = document.createElement("p");
      desc.className = "hint";
      desc.textContent = it.summary;
      li.append(desc);
    }
    if (it?.error) {
      const err = document.createElement("p");
      err.className = "migrate-stage-error";
      err.textContent = it.error;
      li.append(err);
    }
    list.append(li);
  });
  migrateProgressBody.append(list);

  if (task.status === "failed" && task.error) {
    const errBox = document.createElement("div");
    errBox.className = "migrate-callout migrate-callout--danger";
    errBox.setAttribute("role", "alert");
    const p1 = document.createElement("strong");
    p1.textContent = "迁移未完成（源节点数据未被删除）";
    const p2 = document.createElement("p");
    p2.textContent = task.error;
    errBox.append(p1, p2);
    migrateProgressBody.append(errBox);
  } else if (task.status === "succeeded") {
    const okBox = document.createElement("div");
    okBox.className = "migrate-callout migrate-callout--success";
    const p1 = document.createElement("strong");
    p1.textContent = "跨节点迁移已完成";
    const p2 = document.createElement("p");
    p2.textContent = `目标应用 ${migrateWizardState.targetAppID} 已在节点 ${agentDisplayName(agentByID(migrateWizardState.targetAgentID)) || migrateWizardState.targetAgentID} 启动就绪；源节点数据完整保留。`;
    okBox.append(p1, p2);
    migrateProgressBody.append(okBox);
  } else {
    const hint = document.createElement("p");
    hint.className = "hint";
    hint.textContent = "任务已同步至右下角后台任务浮层与活动历史，关闭此窗口不会中断迁移。";
    migrateProgressBody.append(hint);
  }
};

const pollMigrateTask = async (taskID) => {
  if (!taskID || !migrateDialog?.open) return;
  const seq = ++migrateWizardState.pollSeq;
  try {
    const res = await panelJSON(`api/tasks/${encodeURIComponent(taskID)}`);
    if (seq !== migrateWizardState.pollSeq || !migrateDialog?.open) return;
    if (res?.task) {
      migrateWizardState.task = res.task;
      renderMigrateProgress(res.task);
      syncMigrateStepUI();
      if (["succeeded", "failed", "canceled", "skipped"].includes(res.task.status)) {
        return;
      }
    }
  } catch (_) {
    // Keep polling softly; #task-dock also tracks the task.
  }
  if (seq === migrateWizardState.pollSeq && migrateDialog?.open) {
    migrateWizardState.pollTimer = setTimeout(() => pollMigrateTask(taskID), 1200);
  }
};

const closeMigrateWizard = () => {
  stopMigratePolling();
  migrateWizardState.app = null;
  migrateWizardState.preview = null;
  if (migrateDialog?.open) migrateDialog.close();
  if (migrateDialog) migrateDialog.hidden = true;
};

const openMigrateWizard = async (app) => {
  if (!app || !migrateDialog) return;
  const avail = getMigrationAvailability(app);
  if (!avail.available) {
    showStatus(avail.reason, true);
    return;
  }
  stopMigratePolling();
  migrateWizardState.app = app;
  migrateWizardState.step = 1;
  migrateWizardState.preview = null;
  migrateWizardState.task = null;
  migrateWizardState.submitting = false;
  migrateWizardState.targetAgentID = avail.candidates[0]?.id || "";
  migrateWizardState.targetAppID = app.id;
  setMigrateFeedback("");

  if (migrateContext) {
    const srcName = agentDisplayName(agentByID(app.agent_id)) || app.agent_id;
    migrateContext.textContent = `源应用：${app.meta?.display_name || app.id}（${srcName}）`;
  }
  if (migrateSourceSummary) {
    migrateSourceSummary.replaceChildren();
    const add = (k, v) => {
      const dt = document.createElement("dt");
      dt.textContent = k;
      const dd = document.createElement("dd");
      dd.textContent = v;
      migrateSourceSummary.append(dt, dd);
    };
    add("源应用 ID", app.id);
    add("源节点", agentDisplayName(agentByID(app.agent_id)) || app.agent_id);
  }

  // Populate target nodes (all deployed nodes except source).
  if (migrateTargetAgent) {
    migrateTargetAgent.replaceChildren();
    const others = (agentsCache || []).filter((item) => item && item.id !== app.agent_id);
    others.sort((a, b) => Number(isAgentOnline(b)) - Number(isAgentOnline(a)));
    others.forEach((agent) => {
      const opt = document.createElement("option");
      opt.value = agent.id;
      const online = isAgentOnline(agent);
      const eng = cachedEngine(agent.id);
      const statusText = !online ? "（离线）" : (eng?.ready ? "（Docker 就绪）" : "（在线）");
      opt.textContent = `${agentDisplayName(agent)} · ${agent.id}${statusText}`;
      opt.disabled = !online;
      migrateTargetAgent.append(opt);
    });
    if (avail.candidates[0]) migrateTargetAgent.value = avail.candidates[0].id;
  }

  // Load S3 repositories list from app.backup or api/backup/center.
  let repos = Array.isArray(app.backup?.repositories) && app.backup.repositories.length
    ? app.backup.repositories
    : (Array.isArray(backupCenterState?.repositories) ? backupCenterState.repositories : []);
  if (!repos.length) {
    try {
      const center = await panelJSON("api/backup/center");
      if (center?.backup_center) {
        backupCenterState = center.backup_center;
        repos = Array.isArray(center.backup_center.repositories) ? center.backup_center.repositories : [];
      }
    } catch (_) {
      repos = [];
    }
  }
  if (migrateRepo) {
    migrateRepo.replaceChildren();
    repos.forEach((repo) => {
      const opt = document.createElement("option");
      opt.value = repo.id;
      const tags = [];
      if (repo.is_default) tags.push("默认");
      if (!repo.credentials_configured) tags.push("缺少凭证");
      opt.textContent = `${repo.name || repo.id} · ${repo.bucket || ""}${tags.length ? `（${tags.join(" / ")}）` : ""}`;
      migrateRepo.append(opt);
    });
    const defID = app.backup?.default_repository_id || backupCenterState?.default_repository_id || "";
    if (defID && repos.some((r) => r.id === defID)) migrateRepo.value = defID;
    migrateRepo.disabled = !repos.length;
  }
  if (migrateRepoEmpty) migrateRepoEmpty.hidden = repos.length > 0;

  if (migrateTargetAppId) migrateTargetAppId.value = app.id;
  if (migrateNote) migrateNote.value = "";
  if (migrateStopConsistency) migrateStopConsistency.checked = false;
  if (migrateSwitchIngress) migrateSwitchIngress.checked = true;
  if (migrateStopSource) migrateStopSource.checked = false;
  syncMigrateTargetIdHint();
  syncMigrateStepUI();

  migrateDialog.hidden = false;
  openDialog(migrateDialog, migrateTargetAgent);
};

migrateTargetAppId?.addEventListener("input", syncMigrateTargetIdHint);
migrateTargetAgent?.addEventListener("change", syncMigrateStepUI);
migrateRepo?.addEventListener("change", syncMigrateStepUI);
migrateClose?.addEventListener("click", closeMigrateWizard);
migrateCancelBtn?.addEventListener("click", closeMigrateWizard);
migrateDialog?.addEventListener("cancel", (event) => {
  event.preventDefault();
  closeMigrateWizard();
});
migrateOpenReposBtn?.addEventListener("click", () => {
  closeMigrateWizard();
  if (typeof openBackupCenter === "function") openBackupCenter("repos");
});
migratePrevBtn?.addEventListener("click", () => {
  if (migrateWizardState.submitting) return;
  migrateWizardState.step = 1;
  setMigrateFeedback("");
  syncMigrateStepUI();
});

migrateNextPreviewBtn?.addEventListener("click", async () => {
  const app = migrateWizardState.app;
  if (!app || migrateWizardState.submitting) return;
  const payload = buildMigratePayload();
  if (!payload.target_agent_id) {
    setMigrateFeedback("请选择目标在线节点。");
    return;
  }
  if (!payload.repository_id) {
    setMigrateFeedback("请先配置并选择中转 S3 仓库。");
    return;
  }
  setMigrateFeedback("");
  migrateWizardState.submitting = true;
  syncMigrateStepUI();
  try {
    const res = await sendPluginJSON(`api/apps/${encodeURIComponent(app.id)}/migrate/preview`, payload);
    migrateWizardState.preview = res.migration_preview || null;
    migrateWizardState.targetAgentID = payload.target_agent_id;
    migrateWizardState.targetAppID = payload.target_app_id;
    migrateWizardState.step = 2;
    renderMigratePreview(migrateWizardState.preview);
  } catch (err) {
    setMigrateFeedback(err?.message || "迁移预检失败，请稍后重试。");
  } finally {
    migrateWizardState.submitting = false;
    syncMigrateStepUI();
  }
});

migrateStartBtn?.addEventListener("click", async () => {
  const app = migrateWizardState.app;
  if (!app || migrateWizardState.submitting) return;
  const payload = buildMigratePayload();
  setMigrateFeedback("");
  migrateWizardState.submitting = true;
  syncMigrateStepUI();
  try {
    const res = await sendPluginJSON(`api/apps/${encodeURIComponent(app.id)}/migrate`, payload);
    const task = res.task || null;
    migrateWizardState.task = task;
    migrateWizardState.targetAgentID = payload.target_agent_id;
    migrateWizardState.targetAppID = payload.target_app_id;
    migrateWizardState.step = 3;
    renderMigrateProgress(task);
    if (task && typeof trackAsyncTask === "function") {
      trackAsyncTask(task, {
        onDone: async (doneTask) => {
          if (migrateDialog?.open && migrateWizardState.task?.id === doneTask?.id) {
            migrateWizardState.task = doneTask;
            renderMigrateProgress(doneTask);
            syncMigrateStepUI();
          }
          if (doneTask?.status === "succeeded") {
            showStatus(`应用 ${payload.target_app_id} 已迁移至目标节点。`, false);
            try { await renderWorkspace(); } catch (_) {}
          }
        },
      });
    }
    if (task?.id && !["succeeded", "failed", "canceled", "skipped"].includes(task.status)) {
      pollMigrateTask(task.id);
    }
  } catch (err) {
    setMigrateFeedback(err?.message || "启动跨节点迁移失败。");
  } finally {
    migrateWizardState.submitting = false;
    syncMigrateStepUI();
  }
});

migrateOpenActivityBtn?.addEventListener("click", () => {
  closeMigrateWizard();
  if (typeof setPrimarySection === "function") setPrimarySection("activity");
});

migrateOpenTargetBtn?.addEventListener("click", async () => {
  const targetAgent = migrateWizardState.targetAgentID;
  const targetApp = migrateWizardState.targetAppID;
  closeMigrateWizard();
  if (typeof setPrimarySection === "function") await setPrimarySection("apps");
  if (targetAgent && !isFleetMode() && selectedAgentID !== targetAgent && typeof selectAgent === "function") {
    await selectAgent(targetAgent);
    if (selectedAgentID !== targetAgent) return;
  } else if (typeof renderWorkspace === "function") {
    await renderWorkspace();
  }
  if (targetApp && typeof showDetail === "function") {
    await showDetail(targetApp, "overview");
  }
});

// ── 10. Local Config Bundle Export & Import (R6, No-S3) ───────────────────
const bundleExportDialog = document.querySelector("#bundle-export-dialog");
const bundleExportForm = document.querySelector("#bundle-export-form");
const bundleExportContext = document.querySelector("#bundle-export-context");
const bundleExportFeedback = document.querySelector("#bundle-export-feedback");
const bundleModeRedacted = document.querySelector("#bundle-mode-redacted");
const bundleModePlaintext = document.querySelector("#bundle-mode-plaintext");
const bundlePlaintextWarning = document.querySelector("#bundle-plaintext-warning");
const bundlePlaintextConfirm = document.querySelector("#bundle-plaintext-confirm");
const bundleExportClose = document.querySelector("#bundle-export-close");
const bundleExportCancel = document.querySelector("#bundle-export-cancel");
const bundleExportSubmit = document.querySelector("#bundle-export-submit");

let bundleExportApp = null;
let bundleExportBusy = false;

const syncBundleExportUI = () => {
  const includePlain = Boolean(bundleModePlaintext?.checked);
  if (bundlePlaintextWarning) bundlePlaintextWarning.hidden = !includePlain;
  if (!includePlain && bundlePlaintextConfirm) bundlePlaintextConfirm.checked = false;
  if (bundleExportSubmit) {
    bundleExportSubmit.disabled = bundleExportBusy || (includePlain && !bundlePlaintextConfirm?.checked);
  }
};

const closeBundleExportDialog = () => {
  bundleExportApp = null;
  bundleExportBusy = false;
  if (bundleExportDialog?.open) bundleExportDialog.close();
  if (bundleExportDialog) bundleExportDialog.hidden = true;
};

const openBundleExportDialog = (app) => {
  if (!app || !bundleExportDialog) return;
  bundleExportApp = app;
  bundleExportBusy = false;
  if (bundleExportFeedback) {
    bundleExportFeedback.textContent = "";
    bundleExportFeedback.hidden = true;
  }
  if (bundleExportContext) {
    bundleExportContext.textContent = `导出应用「${app.meta?.display_name || app.id}」的本地配置包（含 bundle.json、compose.yaml、meta.json 与 .env）。`;
  }
  if (bundleModeRedacted) bundleModeRedacted.checked = true;
  if (bundleModePlaintext) bundleModePlaintext.checked = false;
  if (bundlePlaintextConfirm) bundlePlaintextConfirm.checked = false;
  syncBundleExportUI();
  bundleExportDialog.hidden = false;
  openDialog(bundleExportDialog, bundleModeRedacted);
};

bundleModeRedacted?.addEventListener("change", syncBundleExportUI);
bundleModePlaintext?.addEventListener("change", syncBundleExportUI);
bundlePlaintextConfirm?.addEventListener("change", syncBundleExportUI);
bundleExportClose?.addEventListener("click", closeBundleExportDialog);
bundleExportCancel?.addEventListener("click", closeBundleExportDialog);
bundleExportDialog?.addEventListener("cancel", (event) => {
  event.preventDefault();
  if (!bundleExportBusy) closeBundleExportDialog();
});

bundleExportForm?.addEventListener("submit", async (event) => {
  event.preventDefault();
  if (!bundleExportApp || bundleExportBusy) return;
  const includePlain = Boolean(bundleModePlaintext?.checked);
  if (includePlain && !bundlePlaintextConfirm?.checked) {
    if (bundleExportFeedback) {
      bundleExportFeedback.textContent = "请先勾选确认框，确认导出包含 .env 明文的配置包。";
      bundleExportFeedback.hidden = false;
    }
    return;
  }
  bundleExportBusy = true;
  if (bundleExportFeedback) {
    bundleExportFeedback.textContent = "";
    bundleExportFeedback.hidden = true;
  }
  syncBundleExportUI();
  try {
    const app = bundleExportApp;
    const response = await fetch(`api/apps/${encodeURIComponent(app.id)}/bundle/export`, {
      method: "POST",
      credentials: "same-origin",
      headers: {
        ...panelAuthHeaders(),
        "X-NRE-Operation-Key": newOperationKey(),
      },
      body: JSON.stringify({ include_env_values: includePlain }),
    });
    if (!response.ok) {
      const errPayload = await response.json().catch(() => ({}));
      throw new Error(errPayload.error || errPayload.message || "导出配置包失败");
    }
    const blob = await response.blob();
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = `${app.id}-bundle.zip`;
    document.body.append(link);
    link.click();
    link.remove();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
    closeBundleExportDialog();
    showStatus(includePlain
      ? `已导出 ${app.id} 本地配置包（包含 .env 明文，请妥善保管）。`
      : `已导出 ${app.id} 本地配置包（脱敏骨架模式，不含密钥明文）。`, false);
  } catch (err) {
    if (bundleExportFeedback) {
      bundleExportFeedback.textContent = err?.message || "导出配置包失败。";
      bundleExportFeedback.hidden = false;
    }
  } finally {
    bundleExportBusy = false;
    syncBundleExportUI();
  }
});

// Local Config Bundle Import inside Deploy Drawer
const bundleImportPanel = document.querySelector("#bundle-import-panel");
const bundleImportFile = document.querySelector("#bundle-import-file");
const bundleImportBtn = document.querySelector("#bundle-import-btn");
const bundleImportClear = document.querySelector("#bundle-import-clear");
const bundleImportError = document.querySelector("#bundle-import-error");
const bundleImportInfo = document.querySelector("#bundle-import-info");

let pendingBundleMeta = null;

const normalizePendingBundleMeta = (raw) => {
  if (!raw || typeof raw !== "object") return null;
  const displayName = String(raw.display_name || "").trim();
  const group = String(raw.group || "").trim();
  const tags = Array.isArray(raw.tags)
    ? raw.tags.map((t) => String(t || "").trim()).filter(Boolean).slice(0, 8)
    : [];
  const note = String(raw.note || "").trim();
  const icon = String(raw.icon || "").trim();
  const pinned = Boolean(raw.pinned);
  if (!displayName && !group && !tags.length && !note && !icon && !pinned) return null;
  return {
    display_name: displayName,
    group,
    tags,
    note,
    icon,
    pinned,
  };
};

const readPendingBundleMeta = () => (
  pendingBundleMeta
    ? { ...pendingBundleMeta, tags: [...pendingBundleMeta.tags] }
    : null
);

const clearPendingBundleMeta = () => {
  pendingBundleMeta = null;
};

const resetBundleImportPanel = () => {
  clearPendingBundleMeta();
  if (bundleImportFile) bundleImportFile.value = "";
  if (bundleImportError) { bundleImportError.textContent = ""; bundleImportError.hidden = true; }
  if (bundleImportInfo) { bundleImportInfo.replaceChildren(); bundleImportInfo.hidden = true; }
  if (bundleImportPanel) bundleImportPanel.open = false;
};

const renderBundleImportInfo = (imported, meta) => {
  if (!bundleImportInfo) return;
  bundleImportInfo.replaceChildren();
  const appendSpan = (text) => {
    if (!text) return;
    const span = document.createElement("span");
    span.textContent = text;
    bundleImportInfo.append(span);
  };
  const appendSep = (sep = " ") => {
    if (bundleImportInfo.childNodes.length) {
      bundleImportInfo.append(document.createTextNode(sep));
    }
  };

  if (Array.isArray(imported.included_files) && imported.included_files.length) {
    appendSpan(`已解析文件：${imported.included_files.join("、")}。`);
  } else {
    appendSpan("配置包已解析。");
  }

  if (meta) {
    const parts = [];
    if (meta.display_name) parts.push(`别名：${meta.display_name}`);
    if (meta.group) parts.push(`分组：${meta.group}`);
    if (meta.tags?.length) parts.push(`标签：${meta.tags.join(", ")}`);
    if (meta.pinned) parts.push("已置顶");
    if (meta.note) parts.push("含备注");
    if (meta.icon) parts.push("含图标");
    if (parts.length) {
      appendSep(" ");
      appendSpan("将同步还原元信息：");
      parts.forEach((part, idx) => {
        appendSep(idx === 0 ? " " : " · ");
        appendSpan(part);
      });
    }
  }

  if (Array.isArray(imported.warnings)) {
    imported.warnings.filter(Boolean).forEach((w) => {
      appendSep(" ");
      appendSpan(String(w));
    });
  }

  appendSep(" ");
  appendSpan("草稿已填充，请审阅并完成预检后手动部署。");
  bundleImportInfo.hidden = false;
};

const arrayBufferToBase64 = (buffer) => {
  const bytes = new Uint8Array(buffer);
  const chunkSize = 0x8000;
  let binary = "";
  for (let i = 0; i < bytes.length; i += chunkSize) {
    binary += String.fromCharCode(...bytes.subarray(i, i + chunkSize));
  }
  return btoa(binary);
};

const importLocalBundleFile = async (file) => {
  if (!file || busy) return;
  const current = beginImport("create");
  if (bundleImportError) { bundleImportError.textContent = ""; bundleImportError.hidden = true; }
  if (file.size > 2 * 1024 * 1024) {
    if (bundleImportError) {
      bundleImportError.textContent = "配置包文件超过 2 MiB 上限，无法导入。";
      bundleImportError.hidden = false;
    }
    return;
  }
  if (bundleImportBtn) bundleImportBtn.disabled = true;
  try {
    const buf = await file.arrayBuffer();
    const encoded = arrayBufferToBase64(buf);
    const res = await sendPluginJSON("api/compose/bundle/import", {
      filename: file.name || "bundle.zip",
      data: encoded,
    });
    const imported = res.imported_bundle || null;
    if (!imported || !imported.compose) {
      throw new Error("配置包未返回有效的 Compose 配置。");
    }
    const replaced = ["compose", "env", "auto_update"];
    if (imported.app_id) replaced.push("id");
    if (!bundleImportPanel.open || !(await allowDraftReplacement("create", replaced, current))) return;
    if (typeof createWizardController !== "undefined" && createWizardController?.setMode) {
      createWizardController.setMode("yaml");
    }
    const idField = createForm?.elements?.namedItem("id");
    if (idField && imported.app_id) idField.value = imported.app_id;
    const targetCompose = typeof composeInput !== "undefined" && composeInput
      ? composeInput
      : createForm?.elements?.namedItem("compose");
    if (targetCompose) {
      targetCompose.value = imported.compose;
      if (typeof paintCodeEditor === "function") paintCodeEditor(targetCompose);
    }
    const targetEnv = createForm?.elements?.namedItem("env");
    if (targetEnv) {
      targetEnv.value = imported.env || "";
      if (typeof paintCodeEditor === "function") paintCodeEditor(targetEnv);
      envEditors?.create?.syncFromTextarea();
    }
    if (Array.isArray(imported.variables) && envEditors?.create?.renderVariables) {
      envEditors.create.renderVariables(imported.variables);
    }
    const autoUpd = createForm?.elements?.namedItem("auto_update");
    if (autoUpd && "checked" in autoUpd) autoUpd.checked = Boolean(imported.auto_update);
    pendingBundleMeta = normalizePendingBundleMeta(imported.meta);
    if (typeof createDraft !== "undefined" && createDraft?.touch) createDraft.touch();
    if (typeof syncCreateIngressPorts === "function") syncCreateIngressPorts();
    if (typeof renderTemplateAssistant === "function") renderTemplateAssistant();
    if (typeof schedulePreflight === "function") schedulePreflight("create", true);
    if (typeof updateDraftIndicators === "function") updateDraftIndicators();

    finishCreateSource("配置包 .zip", "bundle");
    renderBundleImportInfo(imported, pendingBundleMeta);
    showStatus("本地配置包已填充至部署编辑器草稿。", false);
  } catch (err) {
    if (bundleImportError) {
      bundleImportError.textContent = err?.message || "导入本地配置包失败。";
      bundleImportError.hidden = false;
    }
  } finally {
    if (bundleImportBtn) bundleImportBtn.disabled = busy;
    if (bundleImportFile) bundleImportFile.value = "";
  }
};

bundleImportBtn?.addEventListener("click", () => {
  if (!busy) bundleImportFile?.click();
});
bundleImportFile?.addEventListener("change", () => {
  const file = bundleImportFile.files?.[0];
  if (file) importLocalBundleFile(file);
});
bundleImportClear?.addEventListener("click", () => {
  clearPendingBundleMeta();
  if (bundleImportFile) bundleImportFile.value = "";
  if (bundleImportError) { bundleImportError.textContent = ""; bundleImportError.hidden = true; }
  if (bundleImportInfo) { bundleImportInfo.replaceChildren(); bundleImportInfo.hidden = true; }
});
