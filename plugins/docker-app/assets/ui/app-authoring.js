// docker-app Compose & .env authoring, preflight diagnostics, templates, docker-run converter & create drawer.
mountCodeEditor(composeInput);
mountCodeEditor(envInput);
mountCodeEditor(detailComposeInput);
mountCodeEditor(detailEnvInput);
document.querySelector("#create-find-btn")?.addEventListener("click", () => openEditorFindBar(composeInput));
document.querySelector("#compose-find-btn")?.addEventListener("click", () => openEditorFindBar(detailComposeInput));
if (createForm) {
  createForm.addEventListener("reset", () => {
    requestAnimationFrame(() => {
      paintCodeEditor(composeInput);
      paintCodeEditor(envInput);
    });
  });
}

// Draft baselines live only in this document, including optional .env values.
const makeDraft = (read, restore) => ({
  baseline: read(),
  revision: 0,
  touch() { this.revision += 1; },
  get dirty() { return JSON.stringify(read()) !== JSON.stringify(this.baseline); },
  capture(value = read()) { this.baseline = value; this.touch(); },
  discard() { this.touch(); restore(this.baseline); },
});
const readComposeForm = (form) => Object.fromEntries(Array.from(form.elements)
  .filter((field) => field.name).map((field) => [field.name, field.type === "checkbox" ? field.checked : field.value]));
const restoreComposeForm = (form, values) => {
  Object.entries(values).forEach(([name, value]) => {
    const field = form.elements.namedItem(name);
    if (!field) return;
    if (field.type === "checkbox") field.checked = value;
    else { field.value = value; if (field.tagName === "TEXTAREA") paintCodeEditor(field); }
  });
  updateDraftIndicators();
  const scope = form === createForm ? "create" : "compose";
  if (typeof envEditors !== "undefined" && envEditors[scope]) {
    envEditors[scope].syncFromTextarea();
  }
  if (scope === "create" && typeof createWizardController !== "undefined" && createWizardController) {
    createWizardController.syncFromYaml();
  }
  if (typeof clearPreflight === "function") clearPreflight(scope);
};
const createDraft = makeDraft(() => readComposeForm(createForm), (value) => restoreComposeForm(createForm, value));
const composeDraft = makeDraft(() => readComposeForm(composeForm), (value) => restoreComposeForm(composeForm, value));
let fileDraft = null;
const activeDrafts = () => [
  { id: "create", label: "部署", draft: createDraft, active: !createPanel.hidden },
  { id: "compose", label: "Compose", draft: composeDraft, active: view === "detail" },
  { id: "file", label: "文件", draft: fileDraft, active: filesEditorOpen },
];
const updateDraftIndicators = () => {
  const createDirtyEl = document.querySelector("#create-dirty");
  const composeDirtyEl = document.querySelector("#compose-dirty");
  if (createDirtyEl) createDirtyEl.hidden = !createDraft.dirty;
  if (composeDirtyEl) composeDirtyEl.hidden = !composeDraft.dirty;
  if (createForm) createForm.dataset.dirty = String(createDraft.dirty);
  if (composeForm) composeForm.dataset.dirty = String(composeDraft.dirty);
};
const confirmDiscardDrafts = async (ids = ["create", "compose", "file"], { discard = true } = {}) => {
  const dirty = activeDrafts().filter((item) => ids.includes(item.id) && item.active && item.draft?.dirty);
  if (!dirty.length) return true;
  const ok = await askConfirm({
    title: "改动尚未保存",
    body: `${dirty.map((item) => item.label).join("、")}有未保存的输入。丢弃后继续，取消则保留输入和当前位置。`,
    confirm: "丢弃", cancel: "取消", danger: true,
  });
  if (!ok) return false;
  if (discard) dirty.forEach((item) => item.draft.discard());
  updateDraftIndicators();
  return true;
};
const confirmLeaveEditor = () => confirmDiscardDrafts();

// Dual-mode .env editor (raw text <-> lossless KV table with sensitive masking)
// and live ${VAR} reference status strip + one-click autofill.
const preflightState = {
  create: { timer: 0, seq: 0, controller: null, portConflicts: [], agentID: "" },
  compose: { timer: 0, seq: 0, controller: null, portConflicts: [], agentID: "" },
};

const preflightNodeFor = (scope) => (scope === "create" ? createPreflight : composePreflight);

const clearPreflight = (scope) => {
  const state = preflightState[scope];
  if (state) {
    clearTimeout(state.timer);
    state.timer = 0;
    state.seq += 1;
    if (state.controller) { state.controller.abort(); state.controller = null; }
    state.portConflicts = [];
    state.agentID = "";
  }
  setEditorErrorLine(scope === "create" ? composeInput : detailComposeInput, 0);
  const node = preflightNodeFor(scope);
  if (node) {
    node.replaceChildren();
    node.hidden = true;
  }
  if (scope === "create" && typeof renderTemplateAssistant === "function") {
    renderTemplateAssistant();
  }
};

const preflightJump = (scope, field, line = 0) => {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "ui-btn ui-btn--secondary ui-btn--sm";
  button.textContent = "转入 YAML 编辑";
  button.addEventListener("click", () => {
    if (scope === "create") createWizardController?.setMode("yaml");
    field.focus();
    if (line > 0) {
      const rows = field.value.split("\n");
      const offset = rows.slice(0, line - 1).reduce((total, row) => total + row.length + 1, 0);
      field.setSelectionRange(offset, offset + (rows[line - 1]?.length || 0));
      field.scrollTop = Math.max(0, (line - 3) * parseFloat(getComputedStyle(field).lineHeight));
    }
    field.scrollIntoView({ block: "nearest" });
  });
  return button;
};

const renderPreflight = (scope, { yamlError = null, portConflicts = null, lintFindings = null, engineCheck = null } = {}) => {
  const targetField = scope === "create" ? composeInput : detailComposeInput;
  setEditorErrorLine(targetField, yamlError && yamlError.line > 0 ? yamlError.line : 0);
  const conflicts = Array.isArray(portConflicts) ? portConflicts : [];
  const findings = Array.isArray(lintFindings) ? lintFindings : [];
  const state = preflightState[scope];
  if (state) {
    state.portConflicts = conflicts;
    state.agentID = preflightTargetAgent(scope);
  }
  const node = preflightNodeFor(scope);
  if (!node) {
    if (scope === "create" && typeof renderTemplateAssistant === "function") renderTemplateAssistant();
    return;
  }
  const expanded = node.querySelector("details.lint-panel")?.open;
  node.replaceChildren();
  const hasEngineCheck = Boolean(engineCheck);
  if (!yamlError && !conflicts.length && !findings.length && !hasEngineCheck) {
    node.hidden = true;
    if (scope === "create" && typeof renderTemplateAssistant === "function") renderTemplateAssistant();
    return;
  }
  if (yamlError && (yamlError.message || yamlError.line)) {
    const alert = document.createElement("div");
    alert.className = "preflight-alert";
    alert.dataset.tone = "danger";
    alert.dataset.kind = "yaml-error";
    alert.append(iconNode("alert"));
    const body = document.createElement("div");
    body.className = "preflight-alert__body";
    const strong = document.createElement("strong");
    strong.textContent = yamlError.line > 0
      ? `YAML 语法错误（第 ${yamlError.line} 行${yamlError.column > 0 ? `，第 ${yamlError.column} 列` : ""}）`
      : "YAML 语法预检异常";
    const msg = document.createElement("span");
    msg.textContent = yamlError.message || "请检查 Compose YAML 缩进与结构。";
    body.append(strong, msg, preflightJump(scope, targetField, yamlError.line));
    alert.append(body);
    node.append(alert);
  }
  if (conflicts.length) {
    const alert = document.createElement("div");
    alert.className = "preflight-alert";
    alert.dataset.tone = "warning";
    alert.dataset.kind = "port-conflict";
    alert.append(iconNode("alert"));
    const body = document.createElement("div");
    body.className = "preflight-alert__body";
    const strong = document.createElement("strong");
    strong.textContent = "同节点宿主机端口冲突预警（不阻断显式提交）";
    const list = document.createElement("ul");
    list.className = "preflight-alert__list";
    conflicts.forEach((conflict) => {
      const li = document.createElement("li");
      const statusLabel = conflict.status || (conflict.running ? "运行中" : "已停止");
      li.textContent = conflict.unmanaged
        ? `端口 ${conflict.port} 已被同节点未纳管容器 ${conflict.app_id}（${statusLabel}）占用`
        : `端口 ${conflict.port} 已被同节点应用 ${conflict.app_id}（${statusLabel}）声明占用`;
      list.append(li);
    });
    body.append(strong, list, preflightJump(scope, targetField));
    alert.append(body);
    node.append(alert);
  }
  if (typeof renderComposeLintAndEngine === "function") {
    renderComposeLintAndEngine(scope, { lintFindings: findings, engineCheck, container: node, expanded });
  }
  node.hidden = node.childElementCount === 0;
  if (scope === "create" && typeof renderTemplateAssistant === "function") {
    renderTemplateAssistant();
  }
};

const preflightTargetAgent = (scope) => {
  if (scope === "compose") return detailApp ? effectiveAgentIDFor(detailApp) : "";
  if (createAgentWrap && !createAgentWrap.hidden && createAgentSelect) {
    return String(createAgentSelect.value || "").trim();
  }
  return isFleetMode() ? "" : selectedAgentID;
};

const runPreflightNow = async (scope) => {
  const state = preflightState[scope];
  if (!state) return;
  const composeField = scope === "create" ? composeInput : detailComposeInput;
  const envField = scope === "create" ? envInput : detailEnvInput;
  if (!composeField) return;
  const compose = composeField.value || "";
  const env = envField ? envField.value || "" : "";
  if (!compose.trim()) {
    clearPreflight(scope);
    return;
  }
  if (state.controller) state.controller.abort();
  const controller = new AbortController();
  state.controller = controller;
  const seq = ++state.seq;
  const id = scope === "compose"
    ? (detailApp ? detailApp.id : "")
    : (idInput ? idInput.value.trim() : "");
  const agentID = preflightTargetAgent(scope);
  try {
    const res = await sendPluginJSON("api/apps/preview", {
      id,
      agent_id: agentID,
      compose,
      env,
    }, { signal: controller.signal });
    if (seq !== state.seq) return;
    renderPreflight(scope, {
      yamlError: res.yaml_error || null,
      portConflicts: res.port_conflicts || [],
      lintFindings: res.lint_findings || [],
      engineCheck: res.compose_engine_check || null,
    });
    if (Array.isArray(res.variables) && envEditors[scope]) {
      envEditors[scope].renderVariables(res.variables);
    }
  } catch (error) {
    if (error.name === "AbortError" || seq !== state.seq) return;
    if (error.yamlError || (Array.isArray(error.portConflicts) && error.portConflicts.length) || (Array.isArray(error.lintFindings) && error.lintFindings.length) || error.composeEngineCheck) {
      renderPreflight(scope, {
        yamlError: error.yamlError || null,
        portConflicts: error.portConflicts || [],
        lintFindings: error.lintFindings || [],
        engineCheck: error.composeEngineCheck || null,
      });
    } else {
      renderPreflight(scope, {});
    }
    if (Array.isArray(error.variables) && envEditors[scope]) {
      envEditors[scope].renderVariables(error.variables);
    }
  } finally {
    if (state.controller === controller) state.controller = null;
  }
};

const schedulePreflight = (scope, immediate = false) => {
  if (appReadOnly) return;
  const state = preflightState[scope];
  if (!state) return;
  clearTimeout(state.timer);
  state.timer = 0;
  state.seq += 1;
  state.controller?.abort();
  const composeField = scope === "create" ? composeInput : detailComposeInput;
  if (!composeField || !composeField.value.trim()) {
    clearPreflight(scope);
    return;
  }
  if (immediate) {
    runPreflightNow(scope);
    return;
  }
  state.timer = setTimeout(() => {
    state.timer = 0;
    runPreflightNow(scope);
  }, 420);
};

const buildEnvPasswordToggleButton = () => {
  const btn = document.createElement("button");
  btn.type = "button";
  btn.className = "ui-input-group__btn";
  btn.setAttribute("data-ui-password-toggle", "");
  btn.setAttribute("aria-pressed", "false");
  btn.setAttribute("data-label-show", "显示变量值");
  btn.setAttribute("data-label-hide", "隐藏变量值");
  btn.setAttribute("aria-label", "显示变量值");
  btn.title = "显示变量值";
  const showIcon = document.createElement("span");
  showIcon.setAttribute("data-ui-password-icon", "show");
  showIcon.setAttribute("aria-hidden", "true");
  showIcon.append(iconNode("eye"));
  const hideIcon = document.createElement("span");
  hideIcon.setAttribute("data-ui-password-icon", "hide");
  hideIcon.setAttribute("aria-hidden", "true");
  hideIcon.append(iconNode("eye-off"));
  btn.append(showIcon, hideIcon);
  return btn;
};

const createEnvEditorController = (scope, form, composeField, envField, varsNode) => {
  const card = form ? form.querySelector(`[data-env-editor="${scope}"]`) : null;
  if (!card || !envField) {
    return {
      mode: "raw",
      setMode: () => {},
      syncFromTextarea: () => {},
      renderVariables: () => {},
    };
  }
  const rawPane = card.querySelector('[data-env-pane="raw"]');
  const kvPane = card.querySelector('[data-env-pane="kv"]');
  const kvList = card.querySelector("[data-env-kv-list]");
  const preservedNote = card.querySelector("[data-env-preserved]");
  const addButton = card.querySelector("[data-env-add]");
  const modeButtons = Array.from(card.querySelectorAll("[data-env-mode]"));
  let mode = "raw";
  let entries = [];
  let trailingNewline = false;

  const touchScope = () => {
    (scope === "create" ? createDraft : composeDraft).touch();
    updateDraftIndicators();
    renderVariables();
    schedulePreflight(scope);
  };

  const commitEntriesToTextarea = () => {
    envField.value = serializeDotEnvEntries(entries, trailingNewline);
    paintCodeEditor(envField);
    touchScope();
  };

  const buildValueCell = (entry) => {
    const sensitive = isSensitiveEnvName(entry.key);
    const wrap = document.createElement("div");
    wrap.className = sensitive ? "ui-input-group env-kv-value-wrap" : "env-kv-value-wrap";
    wrap.dataset.sensitive = sensitive ? "true" : "false";
    const valInput = document.createElement("input");
    valInput.className = "ui-input";
    valInput.type = sensitive ? "password" : "text";
    valInput.autocomplete = sensitive ? "new-password" : "off";
    valInput.readOnly = appReadOnly;
    valInput.spellcheck = false;
    valInput.value = entry.value;
    valInput.placeholder = sensitive ? "敏感值（默认掩码）" : "变量值";
    valInput.setAttribute("aria-label", entry.key ? `${entry.key} 的值` : "变量值");
    valInput.addEventListener("input", () => {
      entry.value = valInput.value;
      entry.dirty = true;
      commitEntriesToTextarea();
    });
    wrap.append(valInput);
    if (sensitive) wrap.append(buildEnvPasswordToggleButton());
    return { wrap, valInput };
  };

  const renderKVRows = ({ focusKey = "" } = {}) => {
    if (!kvList) return;
    kvList.replaceChildren();
    const preservedLines = entries.filter((entry) => entry.kind === "raw" && entry.text.trim() !== "");
    if (preservedNote) {
      if (preservedLines.length) {
        preservedNote.textContent = `已无损保留 ${preservedLines.length} 行注释或自定义语句，切换回原始文本不会丢失。`;
        preservedNote.hidden = false;
      } else {
        preservedNote.textContent = "";
        preservedNote.hidden = true;
      }
    }
    const kvEntries = entries.filter((entry) => entry.kind === "kv");
    if (!kvEntries.length) {
      const empty = document.createElement("p");
      empty.className = "env-kv-empty";
      empty.textContent = "当前没有环境变量。点击下方「新增变量」添加，或一键补齐 Compose 缺失变量。";
      kvList.append(empty);
      return;
    }
    let focusTarget = null;
    kvEntries.forEach((entry) => {
      const row = document.createElement("div");
      row.className = "env-kv-row";
      row.dataset.envKey = entry.key || "";
      const keyInput = document.createElement("input");
      keyInput.className = "ui-input";
      keyInput.type = "text";
      keyInput.spellcheck = false;
      keyInput.autocomplete = "off";
      keyInput.readOnly = appReadOnly;
      keyInput.value = entry.key;
      keyInput.placeholder = "VARIABLE_NAME";
      keyInput.setAttribute("aria-label", "变量名");
      let valueCell = buildValueCell(entry);
      if (focusKey && entry.key === focusKey) focusTarget = valueCell.valInput;
      keyInput.addEventListener("input", () => {
        const wasSensitive = isSensitiveEnvName(entry.key);
        entry.key = keyInput.value;
        entry.dirty = true;
        row.dataset.envKey = entry.key;
        const nowSensitive = isSensitiveEnvName(entry.key);
        if (wasSensitive !== nowSensitive) {
          const nextCell = buildValueCell(entry);
          valueCell.wrap.replaceWith(nextCell.wrap);
          valueCell = nextCell;
        } else {
          valueCell.valInput.setAttribute("aria-label", entry.key ? `${entry.key} 的值` : "变量值");
        }
        commitEntriesToTextarea();
      });
      const removeBtn = document.createElement("button");
      removeBtn.type = "button";
      removeBtn.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm";
      removeBtn.setAttribute("aria-label", `删除变量 ${entry.key || ""}`.trim());
      removeBtn.title = "删除变量";
      removeBtn.append(iconNode("trash"));
      removeBtn.addEventListener("click", () => {
        const idx = entries.indexOf(entry);
        if (idx >= 0) entries.splice(idx, 1);
        renderKVRows();
        commitEntriesToTextarea();
      });
      row.append(keyInput, valueCell.wrap);
      if (!appReadOnly) row.append(removeBtn);
      kvList.append(row);
    });
    if (focusTarget) focusTarget.focus();
  };

  const syncFromTextarea = ({ focusKey = "", initial = false } = {}) => {
    const parsed = parseDotEnvEntries(envField.value || "");
    entries = parsed.entries;
    trailingNewline = parsed.trailingNewline;
    if (initial) {
      const sensitive = entries.some((entry) => entry.kind === "kv" && entry.value && isSensitiveEnvName(entry.key));
      showPane(sensitive ? "kv" : "raw");
    }
    if (mode === "kv") renderKVRows({ focusKey });
    renderVariables();
  };

  const showPane = (nextMode) => {
    const target = nextMode === "kv" ? "kv" : "raw";
    mode = target;
    modeButtons.forEach((button) => {
      button.setAttribute("aria-pressed", String(button.dataset.envMode === target));
    });
    if (rawPane) rawPane.hidden = target !== "raw";
    if (kvPane) kvPane.hidden = target !== "kv";
    if (target === "raw") kvList?.replaceChildren();
  };

  const setMode = (nextMode) => {
    showPane(nextMode);
    if (mode === "kv") {
      syncFromTextarea();
    } else {
      paintCodeEditor(envField);
    }
  };

  const autofillMissingVariables = (missingVars) => {
    if (!Array.isArray(missingVars) || !missingVars.length) return;
    const existing = parseDotEnvMap(envField.value || "");
    const toAdd = missingVars.filter((item) => item && item.name && !existing.has(item.name));
    if (!toAdd.length) {
      // If a required variable already exists with empty value, focus it in KV mode or textarea.
      const firstEmpty = missingVars[0]?.name || "";
      if (mode === "kv") renderKVRows({ focusKey: firstEmpty });
      else envField.focus();
      return;
    }
    const current = envField.value || "";
    const prefix = current && !current.endsWith("\n") ? "\n" : "";
    const appended = toAdd.map((item) => `${item.name}=${item.default ? formatDotEnvValue(item.default) : ""}`).join("\n");
    envField.value = `${current}${prefix}${appended}\n`;
    paintCodeEditor(envField);
    syncFromTextarea({ focusKey: toAdd[0].name });
    touchScope();
    showStatus(`已补齐 ${toAdd.length} 个缺失变量到 .env。`, false);
  };

  const renderVariables = (serverVariables) => {
    if (!varsNode) return;
    const list = Array.isArray(serverVariables) && serverVariables.length
      ? serverVariables
      : analyzeComposeVariablesLocal(composeField ? composeField.value : "", envField.value || "");
    if (!list.length) {
      varsNode.replaceChildren();
      varsNode.hidden = true;
      return;
    }
    const counts = { defined: 0, defaulted: 0, missing_required: 0, missing_optional: 0 };
    list.forEach((item) => { if (counts[item.status] !== undefined) counts[item.status] += 1; });
    const missing = list.filter((item) => item.status === "missing_required" || item.status === "missing_optional");
    varsNode.replaceChildren();
    const head = document.createElement("div");
    head.className = "env-vars-head";
    const summary = document.createElement("span");
    const title = document.createElement("strong");
    title.textContent = `Compose 变量引用（${list.length}）`;
    const parts = [];
    if (counts.defined) parts.push(`已定义 ${counts.defined}`);
    if (counts.defaulted) parts.push(`默认值 ${counts.defaulted}`);
    if (counts.missing_required) parts.push(`缺失必填 ${counts.missing_required}`);
    if (counts.missing_optional) parts.push(`未定义 ${counts.missing_optional}`);
    summary.append(title, document.createTextNode(parts.length ? ` · ${parts.join(" · ")}` : ""));
    head.append(summary);
    if (missing.length) {
      const fillBtn = document.createElement("button");
      fillBtn.type = "button";
      fillBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
      fillBtn.setAttribute("data-env-autofill", scope);
      fillBtn.textContent = "补齐缺失变量";
      fillBtn.addEventListener("click", () => { if (!busy) autofillMissingVariables(missing); });
      head.append(fillBtn);
    }
    const chipWrap = document.createElement("div");
    chipWrap.className = "env-vars-list";
    const stateLabel = {
      defined: "已定义",
      defaulted: "默认值",
      missing_required: "缺失必填",
      missing_optional: "未定义",
    };
    list.forEach((item) => {
      const chipNode = document.createElement("span");
      chipNode.className = "env-var-chip";
      chipNode.dataset.status = item.status;
      chipNode.dataset.varName = item.name;
      if (item.sensitive) chipNode.dataset.sensitive = "true";
      const label = document.createElement("span");
      label.textContent = item.name;
      const stateNode = document.createElement("span");
      stateNode.className = "env-var-chip__state";
      stateNode.textContent = stateLabel[item.status] || item.status;
      chipNode.append(label, stateNode);
      if (item.message) chipNode.title = item.message;
      else if (item.default && !item.sensitive && !isSensitiveEnvName(item.name)) chipNode.title = `默认值：${item.default}`;
      chipWrap.append(chipNode);
    });
    varsNode.append(head, chipWrap);
    varsNode.hidden = false;
  };

  modeButtons.forEach((button) => {
    button.addEventListener("click", () => {
      if (busy) return;
      setMode(button.dataset.envMode);
    });
  });

  if (addButton) {
    addButton.addEventListener("click", () => {
      if (busy) return;
      const entry = { kind: "kv", prefix: "", key: "", value: "", originalLine: null, dirty: true };
      entries.push(entry);
      renderKVRows();
      const rows = kvList ? kvList.querySelectorAll(".env-kv-row input") : [];
      if (rows.length >= 2) rows[rows.length - 2].focus();
    });
  }

  return {
    get mode() { return mode; },
    setMode,
    syncFromTextarea,
    renderVariables,
  };
};

const envEditors = {
  create: createEnvEditorController("create", createForm, composeInput, envInput, createEnvVars),
  compose: createEnvEditorController("compose", composeForm, detailComposeInput, detailEnvInput, composeEnvVars),
};

[createForm, composeForm].forEach((form) => {
  const scope = form === createForm ? "create" : "compose";
  const changed = (event) => {
    const field = event?.target;
    if (field?.type === "file") return; // File reads touch the draft only after replacement.
    // KV inputs commit directly to textarea and already call touch/preflight.
    if (field instanceof HTMLElement && field.closest('[data-env-pane="kv"]')) return;
    (form === createForm ? createDraft : composeDraft).touch();
    updateDraftIndicators();
    if (field === composeInput || field === envInput || field === detailComposeInput || field === detailEnvInput) {
      envEditors[scope]?.renderVariables();
      schedulePreflight(scope);
    }
  };
  form.addEventListener("input", changed);
  form.addEventListener("change", changed);
});
window.addEventListener("beforeunload", (event) => {
  if (!activeDrafts().some((item) => item.active && item.draft?.dirty)) return;
  event.preventDefault();
  event.returnValue = "";
});

const TEMPLATE_SVG = {
  site: '<svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linejoin="round"><rect x="3" y="4" width="14" height="12" rx="2"/><path d="M3 8h14"/></svg>',
  media: '<svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linejoin="round"><rect x="3" y="4" width="14" height="12" rx="2"/><path d="M8.2 7.2 13.2 10 8.2 12.8z" fill="currentColor" stroke="none"/></svg>',
  files: '<svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linejoin="round"><path d="M3.5 7.5V6A1.5 1.5 0 0 1 5 4.5h3l1.5 2H15A1.5 1.5 0 0 1 16.5 8v7A1.5 1.5 0 0 1 15 16.5H5A1.5 1.5 0 0 1 3.5 15z"/></svg>',
  data: '<svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linejoin="round"><ellipse cx="10" cy="5.5" rx="6" ry="2.2"/><path d="M4 5.5v4.5c0 1.2 2.7 2.2 6 2.2s6-1 6-2.2V5.5"/><path d="M4 10v4.5c0 1.2 2.7 2.2 6 2.2s6-1 6-2.2V10"/></svg>',
  tools: '<svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M3 10h3.5l2-5 3 10 2-5H17"/></svg>',
  blank: '<svg viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"><path d="M10 5.5v9M5.5 10h9"/></svg>',
};

const markCreateTemplate = (name) => {
  selectedTemplateName = name || "blank";
  const root = createTemplates || createPanel;
  if (!root) return;
  root.querySelectorAll("[data-template]").forEach((button) => {
    const pressed = button.dataset.template === selectedTemplateName;
    button.setAttribute("aria-pressed", pressed ? "true" : "false");
    const card = button.closest(".template-card");
    if (card && card !== button) card.dataset.selected = String(pressed);
  });
};

const createTemplateSearch = document.querySelector("#create-template-search");
const createTemplatePreview = document.querySelector("#create-template-preview");
let previewedTemplateId = "";

const normalizeRepoName = (rawImage) => {
  let ref = String(rawImage || "").trim().toLowerCase();
  if (!ref) return "";
  const at = ref.indexOf("@");
  if (at >= 0) ref = ref.slice(0, at);
  const slash = ref.lastIndexOf("/");
  const colon = ref.lastIndexOf(":");
  if (colon > slash) ref = ref.slice(0, colon);
  return ref.replace(/^docker\.io\/(library\/)?/, "").replace(/^library\//, "");
};

const isTemplateDeployedOnTarget = (tpl) => {
  if (!tpl || tpl.id === "blank") return false;
  const targetAgent = preflightTargetAgent("create");
  const apps = Array.isArray(lastApps) ? lastApps : [];
  const tplRepo = normalizeRepoName(parseImage(tpl.compose || ""));
  return apps.some((app) => {
    if (!app) return false;
    if (targetAgent && app.agent_id && app.agent_id !== targetAgent) return false;
    if (tpl.defaultAppId && app.id === tpl.defaultAppId) return true;
    if (!tplRepo) return false;
    const svcs = serviceImages(app);
    if (svcs.some((s) => normalizeRepoName(s.image) === tplRepo)) return true;
    return normalizeRepoName(app.version || parseImage(app.compose || "")) === tplRepo;
  });
};

const renderTemplatePreviewPanel = (templateId) => {
  if (!createTemplatePreview) return;
  const tpl = COMPOSE_TEMPLATES[templateId];
  const syncExpanded = (activeId) => {
    createTemplateList?.querySelectorAll("[data-template-preview]").forEach((btn) => {
      btn.setAttribute("aria-expanded", String(Boolean(activeId) && btn.dataset.templatePreview === activeId));
    });
  };
  if (!tpl || templateId === "blank") {
    previewedTemplateId = "";
    createTemplatePreview.replaceChildren();
    createTemplatePreview.hidden = true;
    syncExpanded("");
    return;
  }
  previewedTemplateId = templateId;
  syncExpanded(templateId);
  createTemplatePreview.replaceChildren();

  const head = document.createElement("div");
  head.className = "template-preview__head";
  const titleWrap = document.createElement("div");
  titleWrap.className = "template-preview__title";
  const strong = document.createElement("strong");
  strong.textContent = `模板预览：${tpl.name}`;
  const desc = document.createElement("span");
  desc.className = "hint";
  desc.textContent = tpl.desc || "";
  titleWrap.append(strong, desc);
  const actions = document.createElement("div");
  actions.className = "template-preview__actions";
  const applyBtn = document.createElement("button");
  applyBtn.type = "button";
  applyBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
  applyBtn.dataset.templatePreviewApply = templateId;
  applyBtn.textContent = "一键套用";
  applyBtn.addEventListener("click", () => applyCreateTemplate(templateId));
  const hideBtn = document.createElement("button");
  hideBtn.type = "button";
  hideBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
  hideBtn.textContent = "收起";
  hideBtn.addEventListener("click", () => renderTemplatePreviewPanel(""));
  actions.append(applyBtn, hideBtn);
  head.append(titleWrap, actions);

  const ports = parsePublishedPorts(tpl.compose || "");
  const mounts = parseComposeVolumes(tpl.compose || "");
  const envKeys = Array.from(new Set(
    [...(tpl.compose || "").matchAll(/\$\{([A-Za-z_][A-Za-z0-9_]*)(?:[:?-][^}]*)?\}/g)].map((m) => m[1]),
  ));

  const grid = document.createElement("dl");
  grid.className = "template-preview__grid";
  const addInfo = (label, value) => {
    const dt = document.createElement("dt");
    dt.textContent = label;
    const dd = document.createElement("dd");
    dd.textContent = value;
    grid.append(dt, dd);
  };
  addInfo("默认端口", ports.length ? ports.map((p) => `:${p}`).join("、") : "无");
  addInfo("挂载目录", mounts.length ? mounts.map((m) => `${m.source} → ${m.target}`).join("；") : "无");
  addInfo("环境变量", envKeys.length ? envKeys.join("、") : "无必填变量");

  createTemplatePreview.append(head, grid);
  createTemplatePreview.hidden = false;
};

const templateMatches = (template, query) => {
  if (!query) return true;
  const text = [template.id, template.name, template.desc, template.description, template.category]
    .filter(Boolean).join(" ").toLowerCase();
  return query.split(/\s+/).every((term) => text.includes(term));
};

const templateIDs = (category, query) => {
  const ids = query && category === "all" ? Object.keys(COMPOSE_TEMPLATES) : TEMPLATE_CATEGORY_ORDER[category];
  return ids.filter((id) => COMPOSE_TEMPLATES[id] && templateMatches(COMPOSE_TEMPLATES[id], query));
};

const syncTemplateCategoryCounts = (query) => {
  if (!createTemplateCategories) return;
  createTemplateCategories.querySelectorAll("[data-template-category]").forEach((button) => {
    const cat = button.dataset.templateCategory;
    const count = cat === "custom"
      ? (customTemplatesCache || []).filter((tpl) => templateMatches(tpl, query)).length
      : templateIDs(cat, query).length;
    let badge = button.querySelector(".ui-segmented__count");
    if (!badge) {
      badge = document.createElement("span");
      badge.className = "ui-segmented__count";
      button.append(badge);
    }
    badge.hidden = cat === "custom" && !customTemplatesLoaded;
    badge.textContent = String(count);
  });
};

const renderCreateTemplates = (category = activeTemplateCategory) => {
  activeTemplateCategory = (category === "custom" || TEMPLATE_CATEGORY_ORDER[category]) ? category : "all";
  const query = String(createTemplateSearch?.value || "").trim().toLowerCase();
  syncTemplateCategoryCounts(query);
  if (createTemplateCategories) {
    createTemplateCategories.querySelectorAll("[data-template-category]").forEach((button) => {
      button.setAttribute("aria-pressed", String(button.dataset.templateCategory === activeTemplateCategory));
    });
  }
  if (!createTemplateList) return;
  createTemplateList.replaceChildren();
  if (activeTemplateCategory === "custom") {
    if (typeof renderCustomTemplatesInto === "function") {
      renderCustomTemplatesInto(createTemplateList, query);
    }
    return;
  }
  const filteredIds = templateIDs(activeTemplateCategory, query);
  if (!filteredIds.length) {
    const empty = document.createElement("p");
    empty.className = "hint";
    empty.textContent = "没有匹配的应用模板，试试其他关键词或直接手写 YAML。";
    createTemplateList.append(empty);
    return;
  }
  filteredIds.forEach((id) => {
    const template = COMPOSE_TEMPLATES[id];
    if (!template) return;
    const isSelected = selectedTemplateName === id;
    const card = document.createElement("div");
    card.className = "template-card";
    card.dataset.selected = String(isSelected);

    const mainBtn = document.createElement("button");
    mainBtn.type = "button";
    mainBtn.className = "template-card__main";
    mainBtn.dataset.template = id;
    mainBtn.setAttribute("aria-pressed", String(isSelected));
    const iconWrap = document.createElement("span");
    iconWrap.className = "template-card-icon";
    iconWrap.dataset.kind = template.kind || "container";
    const spec = window.DockerAppCatalog?.ICONS?.[template.kind];
    if (spec?.tone) iconWrap.dataset.iconTone = spec.tone;
    iconWrap.setAttribute("aria-hidden", "true");
    iconWrap.innerHTML = window.DockerAppCatalog
      ? window.DockerAppCatalog.renderIconSVG(template.kind || "container")
      : (TEMPLATE_SVG[template.kind] || TEMPLATE_SVG.site);
    const copy = document.createElement("span");
    copy.className = "template-card-copy";
    const titleRow = document.createElement("span");
    titleRow.className = "template-card-title-row";
    const strong = document.createElement("strong");
    strong.textContent = template.name || id;
    titleRow.append(strong);
    if (isTemplateDeployedOnTarget(template)) {
      const deployed = document.createElement("span");
      deployed.className = "template-card-deployed";
      deployed.textContent = "已部署";
      titleRow.append(deployed);
    }
    const desc = document.createElement("span");
    desc.textContent = template.desc || "";
    copy.append(titleRow, desc);
    mainBtn.append(iconWrap, copy);
    card.append(mainBtn);
    if (id !== "blank") {
      const previewBtn = document.createElement("button");
      previewBtn.type = "button";
      previewBtn.className = "template-card-preview-btn";
      previewBtn.dataset.templatePreview = id;
      previewBtn.setAttribute("aria-expanded", String(previewedTemplateId === id));
      previewBtn.textContent = "预览";
      previewBtn.title = `预览 ${template.name} 默认端口、挂载与变量`;
      previewBtn.addEventListener("click", (ev) => {
        ev.preventDefault();
        ev.stopPropagation();
        renderTemplatePreviewPanel(previewedTemplateId === id ? "" : id);
      });
      card.append(previewBtn);
    }
    createTemplateList.append(card);
  });
};
createTemplateSearch?.addEventListener("input", () => {
  if (createTemplatesBody?.hidden && createTemplateSearch.value.trim()) {
    syncCreateTemplatesCollapsed(false);
  }
  renderTemplatePreviewPanel("");
  renderCreateTemplates(activeTemplateCategory);
});
createTemplateSearch?.addEventListener("keydown", (event) => {
  if (event.isComposing || event.key !== "Enter") return;
  event.preventDefault();
  createTemplateList.querySelector("[data-template], [data-custom-template-id]")?.focus();
});

const createTemplatesToggle = document.querySelector("#create-templates-toggle");
const createTemplatesBody = document.querySelector("#create-templates-body");
const createSourceNote = document.querySelector("#create-source-note");
const createImportPanels = document.querySelectorAll(".create-sources details");
const beginImport = (scope) => {
  const revision = (scope === "create" ? createDraft : composeDraft).revision;
  const navigation = navigationVersion;
  return () => !busy && navigationVersion === navigation &&
    (scope === "create" ? createDraft : composeDraft).revision === revision;
};

const allowDraftReplacement = async (scope, fields, current = beginImport(scope)) => {
  if (!current()) return false;
  const form = scope === "create" ? createForm : composeForm;
  const draft = scope === "create" ? createDraft : composeDraft;
  const labels = { compose: "Compose YAML", env: ".env", id: "应用 ID", auto_update: "自动更新" };
  const values = readComposeForm(form);
  if (!fields.some((key) => values[key] !== draft.baseline[key])) return true;
  const ok = await askConfirm({
    title: "替换当前配置？",
    body: `将替换 ${fields.map((key) => labels[key]).join("、")}。取消可保留当前输入。`,
    confirm: "替换", cancel: "取消", danger: true,
  });
  return ok && current();
};

const finishCreateSource = (source, keep = "") => {
  syncCreateTemplatesCollapsed(true);
  for (const panel of createImportPanels) panel.open = false;
  if (keep !== "bundle") resetBundleImportPanel();
  if (keep !== "run") resetDockerRunPanel();
  if (keep !== "url") resetUrlImportPanel();
  if (keep !== "template") markCreateTemplate("blank");
  renderTemplatePreviewPanel("");
  createSourceNote.textContent = `已填充：${source} · 请核对配置后部署`;
  createSourceNote.hidden = false;
  createWizardController?.setMode("yaml");
  createWizardController?.syncFromYaml();
  composeInput.focus({ preventScroll: true });
  createSourceNote.scrollIntoView({ block: "nearest" });
  composeInput.scrollIntoView({ block: "nearest" });
};
const syncCreateTemplatesCollapsed = (collapsed) => {
  if (!createTemplatesBody || !createTemplatesToggle) return;
  const isCollapsed = Boolean(collapsed);
  createTemplatesBody.hidden = isCollapsed;
  if (createTemplates) createTemplates.dataset.collapsed = String(isCollapsed);
  createTemplatesToggle.setAttribute("aria-expanded", String(!isCollapsed));
  const toggleLabel = createTemplatesToggle.querySelector("strong") || createTemplatesToggle;
  toggleLabel.textContent = isCollapsed ? "应用模板" : "收起模板";
  if (!isCollapsed) for (const panel of createImportPanels) panel.open = false;
};
if (createTemplatesToggle && createTemplatesBody) {
  createTemplatesToggle.addEventListener("click", () => {
    syncCreateTemplatesCollapsed(!createTemplatesBody.hidden);
    if (!createTemplatesBody.hidden && window.matchMedia("(pointer: fine)").matches) createTemplateSearch.focus();
  });
}

for (const panel of createImportPanels) {
  panel.addEventListener("toggle", () => {
    if (panel.open) syncCreateTemplatesCollapsed(true);
  });
}

if (createTemplateCategories) {
  createTemplateCategories.addEventListener("click", (event) => {
    const btn = event.target instanceof HTMLElement ? event.target.closest("[data-template-category]") : null;
    if (!btn || busy) return;
    renderTemplatePreviewPanel("");
    renderCreateTemplates(btn.dataset.templateCategory);
  });
}

const applyCreateTemplate = async (name) => {
  const template = COMPOSE_TEMPLATES[name];
  if (!template || !composeInput || busy) return;
  if (!(await allowDraftReplacement("create", template.env === undefined ? ["compose"] : ["compose", "env"]))) return;
  if (idInput && !idInput.value.trim() && template.defaultAppId) {
    idInput.value = template.defaultAppId;
  }
  composeInput.value = template.compose || "";
  if (envInput && template.env !== undefined) {
    envInput.value = template.env;
    paintCodeEditor(envInput);
    envEditors.create.syncFromTextarea();
  }
  createDraft.touch();
  paintCodeEditor(composeInput);
  markCreateTemplate(name);
  updateDraftIndicators();
  envEditors.create.renderVariables();
  schedulePreflight("create", true);
  if (typeof syncCreateIngressPorts === "function") syncCreateIngressPorts();
  if (typeof renderTemplateAssistant === "function") renderTemplateAssistant();
  finishCreateSource(template.name || name, "template");
};

// docker run -> Compose/.env converter panel inside Deploy drawer.
const resetDockerRunPanel = () => {
  if (dockerRunInput) dockerRunInput.value = "";
  if (dockerRunError) { dockerRunError.textContent = ""; dockerRunError.hidden = true; }
  if (dockerRunWarnings) { dockerRunWarnings.replaceChildren(); dockerRunWarnings.hidden = true; }
  if (dockerRunPanel) dockerRunPanel.open = false;
};

const renderDockerRunWarnings = (warnings) => {
  if (!dockerRunWarnings) return;
  dockerRunWarnings.replaceChildren();
  const items = Array.isArray(warnings) ? warnings.filter(Boolean) : [];
  if (!items.length) {
    dockerRunWarnings.hidden = true;
    return;
  }
  const heading = document.createElement("strong");
  heading.textContent = `转换完成，有 ${items.length} 项未完全转换或需人工核对的参数：`;
  const ul = document.createElement("ul");
  items.forEach((msg) => {
    const li = document.createElement("li");
    li.textContent = String(msg);
    ul.append(li);
  });
  dockerRunWarnings.append(heading, ul);
  dockerRunWarnings.hidden = false;
};

const convertDockerRunCommand = async () => {
  if (!dockerRunInput || busy) return;
  const command = dockerRunInput.value || "";
  if (dockerRunError) { dockerRunError.textContent = ""; dockerRunError.hidden = true; }
  if (dockerRunWarnings) { dockerRunWarnings.replaceChildren(); dockerRunWarnings.hidden = true; }
  if (!command.trim()) {
    if (dockerRunError) {
      dockerRunError.textContent = "请输入 docker run 命令后再转换。";
      dockerRunError.hidden = false;
    }
    dockerRunInput.focus();
    return;
  }
  if (dockerRunConvert) dockerRunConvert.disabled = true;
  try {
    const current = beginImport("create");
    const res = await sendPluginJSON("api/compose/convert-run", { command });
    if (!dockerRunPanel.open || command !== dockerRunInput.value ||
      !(await allowDraftReplacement("create", ["compose", "env"], current))) return;
    if (composeInput) {
      composeInput.value = res.compose || "";
      paintCodeEditor(composeInput);
    }
    if (envInput) {
      envInput.value = res.env || "";
      paintCodeEditor(envInput);
      envEditors.create.syncFromTextarea();
    }
    if (idInput && !idInput.value.trim() && res.app_id) {
      idInput.value = res.app_id;
    }
    renderDockerRunWarnings(res.warnings);
    createDraft.touch();
    updateDraftIndicators();
    envEditors.create.renderVariables();
    preflightState.create.portConflicts = [];
    preflightState.create.agentID = preflightTargetAgent("create");
    if (typeof renderTemplateAssistant === "function") renderTemplateAssistant();
    schedulePreflight("create", true);
    if (typeof syncCreateIngressPorts === "function") syncCreateIngressPorts();
    finishCreateSource("docker run", "run");
    showStatus("已将 docker run 转换为 Compose 配置。", false);
  } catch (error) {
    // Preserve existing editor inputs on conversion error.
    if (dockerRunError) {
      dockerRunError.textContent = error.message || "docker run 转换失败，请检查命令格式。";
      dockerRunError.hidden = false;
    }
  } finally {
    if (dockerRunConvert) dockerRunConvert.disabled = busy;
  }
};

if (dockerRunConvert) {
  dockerRunConvert.addEventListener("click", () => { convertDockerRunCommand(); });
}
if (dockerRunClear) {
  dockerRunClear.addEventListener("click", () => {
    if (dockerRunInput) dockerRunInput.value = "";
    if (dockerRunError) { dockerRunError.textContent = ""; dockerRunError.hidden = true; }
    if (dockerRunWarnings) { dockerRunWarnings.replaceChildren(); dockerRunWarnings.hidden = true; }
    dockerRunInput?.focus();
  });
}

// Local file import for compose.yaml and .env (with 1MiB size + strict UTF-8 guard).
const bindLocalFileImport = (button, input, targetField, scope, label) => {
  if (!button || !input || !targetField) return;
  const form = scope === "create" ? createForm : composeForm;
  button.addEventListener("click", () => {
    if (busy) return;
    input.value = "";
    input.click();
  });
  input.addEventListener("change", async () => {
    const file = input.files && input.files[0];
    input.value = "";
    if (!file) return;
    if (file.size > MAX_CONFIG_BYTES) {
      showFormFeedback(form, `${label}文件超过 1MiB 上限，无法导入。`);
      return;
    }
    try {
      const current = beginImport(scope);
      const buffer = await file.arrayBuffer();
      const text = new TextDecoder("utf-8", { fatal: true }).decode(buffer);
      if (text.includes("\u0000")) {
        showFormFeedback(form, `${label}文件包含无效二进制控制字符，无法导入。`);
        return;
      }
      if (!(await allowDraftReplacement(scope, [targetField.name], current))) return;
      targetField.value = text;
      paintCodeEditor(targetField);
      if (targetField === envInput || targetField === detailEnvInput) {
        envEditors[scope]?.syncFromTextarea();
      } else {
        envEditors[scope]?.renderVariables();
      }
      (scope === "create" ? createDraft : composeDraft).touch();
      updateDraftIndicators();
      schedulePreflight(scope, true);
      if (scope === "create" && targetField === composeInput) {
        finishCreateSource(file.name);
        syncCreateIngressPorts();
      }
      showFormFeedback(form, `已导入 ${file.name}。`, "info");
    } catch (_error) {
      showFormFeedback(form, `${label}文件不是有效的 UTF-8 文本，无法导入。`);
    }
  });
};

bindLocalFileImport(createImportCompose, createImportComposeInput, composeInput, "create", "Compose");
bindLocalFileImport(createImportEnv, createImportEnvInput, envInput, "create", ".env");
bindLocalFileImport(composeImportCompose, composeImportComposeInput, detailComposeInput, "compose", "Compose");
bindLocalFileImport(composeImportEnv, composeImportEnvInput, detailEnvInput, "compose", ".env");

const exportAppCompose = (app, rawOverride) => {
  if (!app) return;
  const text = rawOverride !== undefined ? rawOverride : (app.compose || "");
  if (!text.trim()) {
    showStatus("当前没有可导出的 compose.yaml 内容。", true);
    return;
  }
  downloadTextFile(`${app.id}-compose.yaml`, text);
  showStatus("已导出 compose.yaml。", false);
};

const exportAppEnv = (app, rawOverride) => {
  if (!app) return;
  const text = rawOverride !== undefined ? rawOverride : (app.env || "");
  if (!text.trim()) {
    showStatus("当前应用没有可导出的 .env 内容。", true);
    return;
  }
  downloadTextFile(`${app.id}.env`, text);
  showStatus("已导出 .env。", false);
};

const openCreate = async (options = {}) => {
  if (appReadOnly) return;
  const cloneSource = options && options.cloneSource ? options.cloneSource : null;
  if (cloneSource || isFleetMode()) {
    const snapshot = contextSnapshot();
    const onlineIDs = agentsCache.filter((agent) => isAgentOnline(agent)).map((agent) => agent.id);
    if (onlineIDs.length) {
      await probeEngines(onlineIDs);
      if (!contextCurrent(snapshot)) return;
    }
    if (!readyAgents().length) {
      showStatus(cloneSource
        ? "当前没有在线且 Docker 已就绪的节点，无法克隆部署。"
        : "当前没有在线且 Docker 已就绪的节点，无法部署。", true);
      return;
    }
  } else if (!engineReady || !agentOnline) {
    return;
  }
  if (view === "detail" && !(await leaveDetail())) return;
  advanceNavigation();
  cloneSourceID = cloneSource ? String(cloneSource.id || "").trim() : "";
  if (createTitle) createTitle.textContent = cloneSource ? `克隆应用 · ${cloneSource.id}` : "部署应用";
  if (createSubmit) createSubmit.textContent = cloneSource ? "克隆并部署" : "部署";
  if (idInput) {
    idInput.value = "";
    idInput.readOnly = false;
    idInput.placeholder = cloneSource ? `${cloneSource.id}-copy` : "media";
  }
  if (composeInput) {
    composeInput.value = cloneSource ? (cloneSource.compose || "") : "";
    paintCodeEditor(composeInput);
  }
  if (envInput) {
    envInput.value = cloneSource ? (cloneSource.env || "") : "";
    paintCodeEditor(envInput);
  }
  if (autoUpdateInput) autoUpdateInput.checked = cloneSource ? cloneSource.auto_update === true : false;
  let targetName = agentDisplayName(selectedAgent());
  if (createAgentWrap && createAgentSelect) {
    if (isFleetMode() || cloneSource) {
      const preferred = cloneSource
        ? cloneSource.agent_id
        : (fleetNodeFilter !== "all" ? fleetNodeFilter : "");
      const chosen = populateReadyAgentSelect(createAgentSelect, preferred);
      createAgentWrap.hidden = false;
      targetName = agentDisplayName(agentByID(chosen)) || chosen || "未选择节点";
    } else {
      createAgentSelect.replaceChildren();
      createAgentWrap.hidden = true;
    }
  }
  resetDockerRunPanel();
  if (typeof resetUrlImportPanel === "function") resetUrlImportPanel();
  if (typeof resetBundleImportPanel === "function") resetBundleImportPanel();
  renderTemplatePreviewPanel("");
  createSourceNote.hidden = true;
  createSourceNote.textContent = "";
  if (createTemplateSearch) createTemplateSearch.value = "";
  syncCreateTemplatesCollapsed(true);
  renderCreateTemplates("all");
  markCreateTemplate("blank");
  envEditors.create.setMode("raw");
  envEditors.create.syncFromTextarea();
  if (typeof createWizardController !== "undefined" && createWizardController) {
    createWizardController.reset();
  }
  clearPreflight("create");
  createDraft.capture();
  updateDraftIndicators();
  if (typeof syncCreateIngressPorts === "function") syncCreateIngressPorts();
  if (typeof renderTemplateAssistant === "function") renderTemplateAssistant();
  document.querySelector("#create-context").textContent = cloneSource
    ? `克隆自 ${cloneSource.id} · 目标节点：${targetName}`
    : `目标节点：${targetName}`;
  showFormFeedback(createForm, "");
  clearFormFieldFeedback(createForm);
  createPanel.hidden = false;
  openDialog(createPanel, idInput);
  syncListPanel();
  if (cloneSource) schedulePreflight("create", true);
  if (idInput) idInput.focus();
};

const openCloneApp = async (sourceApp) => {
  if (!sourceApp || busy) return;
  const source = {
    id: sourceApp.id,
    agent_id: sourceApp.agent_id,
    compose: detailComposeInput && view === "detail" && detailSection === "compose"
      ? detailComposeInput.value
      : (sourceApp.compose || ""),
    env: detailEnvInput && view === "detail" && detailSection === "compose"
      ? detailEnvInput.value
      : (sourceApp.env || ""),
    auto_update: detailAutoUpdateInput && view === "detail" && detailSection === "compose"
      ? detailAutoUpdateInput.checked
      : sourceApp.auto_update === true,
  };
  await openCreate({ cloneSource: source });
};

if (composeCloneApp) {
  composeCloneApp.addEventListener("click", () => {
    if (detailApp && !busy) openCloneApp(detailApp);
  });
}
const composeMore = document.querySelector("#compose-more");
const composeMoreActions = document.querySelector("#compose-more-actions");
const showComposeActions = (open) => {
  composeMoreActions.hidden = !open;
  composeMore.setAttribute("aria-expanded", String(open));
  composeMore.querySelector("span").textContent = open ? "收起" : "更多";
};
composeMore.addEventListener("click", () => showComposeActions(composeMoreActions.hidden));
composeMore.parentElement.addEventListener("keydown", (event) => {
  if (event.key !== "Escape" || composeMoreActions.hidden) return;
  event.preventDefault();
  event.stopPropagation();
  showComposeActions(false);
  composeMore.focus();
});

if (composeExportYaml) {
  composeExportYaml.addEventListener("click", () => {
    if (detailApp && !busy) exportAppCompose(detailApp, detailComposeInput ? detailComposeInput.value : detailApp.compose);
  });
}
if (composeExportEnv) {
  composeExportEnv.addEventListener("click", () => {
    if (detailApp && !busy) exportAppEnv(detailApp, detailEnvInput ? detailEnvInput.value : detailApp.env);
  });
}

if (createAgentSelect) {
  createAgentSelect.addEventListener("change", () => {
    if (!createAgentWrap || createAgentWrap.hidden) return;
    const chosen = agentByID(createAgentSelect.value);
    const ctx = document.querySelector("#create-context");
    if (ctx) {
      const nodeLabel = agentDisplayName(chosen) || createAgentSelect.value || "未选择节点";
      ctx.textContent = cloneSourceID
        ? `克隆自 ${cloneSourceID} · 目标节点：${nodeLabel}`
        : `目标节点：${nodeLabel}`;
    }
    preflightState.create.portConflicts = [];
    preflightState.create.agentID = preflightTargetAgent("create");
    if (typeof renderTemplateAssistant === "function") renderTemplateAssistant();
    schedulePreflight("create", true);
  });
}

const closeCreate = () => {
  if (createPanel && !createPanel.hidden) advanceNavigation();
  cloneSourceID = "";
  if (createForm) createForm.reset();
  if (createAgentWrap) createAgentWrap.hidden = true;
  resetDockerRunPanel();
  if (typeof resetUrlImportPanel === "function") resetUrlImportPanel();
  if (typeof resetBundleImportPanel === "function") resetBundleImportPanel();
  clearPreflight("create");
  envEditors.create.setMode("raw");
  envEditors.create.syncFromTextarea();
  if (typeof createWizardController !== "undefined" && createWizardController) {
    createWizardController.reset();
  }
  if (createTemplateAssistant) {
    createTemplateAssistant.replaceChildren();
    createTemplateAssistant.hidden = true;
  }
  createDraft.capture();
  updateDraftIndicators();
  if (idInput) {
    idInput.readOnly = false;
    idInput.placeholder = "media";
  }
  if (createTitle) createTitle.textContent = "部署应用";
  if (createSubmit) createSubmit.textContent = "部署";
  if (createPanel) {
    if (createPanel.open) createPanel.close();
    createPanel.hidden = true;
  }
  renderCreateTemplates("all");
  markCreateTemplate("blank");
  requestAnimationFrame(() => {
    paintCodeEditor(composeInput);
    paintCodeEditor(envInput);
  });
  syncListPanel();
};

const canDeployNow = () => {
  if (appReadOnly || !selectedAgentID) return false;
  if (isFleetMode()) return readyAgents().length > 0;
  return Boolean(agentOnline && engineReady);
};

const syncDeployToggleVisibility = () => {
  if (!deployToggle) return;
  deployToggle.hidden = !canDeployNow();
};

const syncDetailAppSwitcher = () => {
  const wrap = document.querySelector("#detail-switcher-wrap");
  const select = document.querySelector("#detail-app-switcher");
  if (!wrap || !select) return;
  const inDetail = view === "detail" && lastApps.length > 1;
  wrap.hidden = !inDetail;
  if (!inDetail) return;
  select.replaceChildren();
  lastApps.forEach((item) => {
    const opt = document.createElement("option");
    opt.value = item.id;
    const name = item.meta?.display_name || item.name || item.id;
    const nodeSuffix = isFleetMode() && item.agent_id ? ` · ${agentDisplayName(agentByID(item.agent_id)) || item.agent_id}` : "";
    opt.textContent = `${name}${nodeSuffix}`;
    select.append(opt);
  });
  if (selectedAppID) select.value = selectedAppID;
};
document.querySelector("#detail-app-switcher")?.addEventListener("change", (event) => {
  const nextID = event.target.value;
  if (nextID && nextID !== selectedAppID && !busy) {
    showDetail(nextID, detailSection || "overview");
  }
});

const syncListPanel = () => {
  const hasApps = lastApps.length > 0;
  const inDetail = view === "detail";
  const inApps = primarySection === "apps";
  if (!inApps && workspaceNode) workspaceNode.hidden = true;
  if (emptyNode) emptyNode.hidden = inDetail || !selectedAgentID || (!isFleetMode() && !engineReady) || hasApps;
  // Immersive full-width detail: hide the inventory list & header while inspecting an app.
  if (listPanel) listPanel.hidden = inDetail;
  if (detailPanel) detailPanel.hidden = !inDetail;
  if (detailIdle) detailIdle.hidden = inDetail || !selectedAgentID || hasApps;
  if (workspaceNode) workspaceNode.dataset.view = inDetail ? "detail" : "list";
  if (workspaceHead) workspaceHead.hidden = inDetail;
  if (inventoryChipsNode) inventoryChipsNode.hidden = !hasApps;
  const canOperate = canDeployNow();
  syncDeployToggleVisibility();
  if (diskCleanup) diskCleanup.hidden = !canOperate;
  syncDetailAppSwitcher();
  syncBatchUI();
  if (typeof syncAppsViewMode === "function") syncAppsViewMode(hasApps && document.querySelector("#app-no-results")?.hidden !== false);
};

const parsePublishedPorts = (compose) => {
  const ports = [];
  const seen = new Set();
  const mapping = /(?:^|[\s,[])(?:['"]?)(?:\d{1,3}(?:\.\d{1,3}){3}:)?(\d{1,5}):(\d{1,5})(?:\/[A-Za-z0-9]+)?(?:['"]?)/g;
  String(compose || "").split(/\r?\n/).forEach((line) => {
    const published = line.match(/published:\s*['"]?(\d{1,5})['"]?/);
    if (published) {
      const port = Number(published[1]);
      if (port > 0 && port <= 65535 && !seen.has(port)) {
        seen.add(port);
        ports.push(port);
      }
    }
    mapping.lastIndex = 0;
    const match = mapping.exec(line);
    if (match) {
      const port = Number(match[1]);
      if (port > 0 && port <= 65535 && !seen.has(port)) {
        seen.add(port);
        ports.push(port);
      }
    }
  });
  return ports;
};

const parseImage = (compose) => {
  const match = String(compose || "").match(/^\s*image:\s*['"]?([^\s'"]+)['"]?\s*$/m);
  return match ? match[1] : "";
};

const parseComposeScalar = (compose, key) => {
  const match = String(compose || "").match(new RegExp(`^\\s*${key}:\\s*['"]?([^\\s'"]+)['"]?\\s*$`, "m"));
  return match ? match[1] : "";
};

const parseComposeVolumes = (compose) => {
  const volumes = [];
  const seen = new Set();
  String(compose || "").split(/\r?\n/).forEach((line) => {
    const match = line.match(/^\s*-\s*['"]?([^:'"\s]+):([^:'"\s]+)(?::[^'"]+)?['"]?\s*$/);
    if (!match) return;
    const source = match[1];
    const target = match[2];
    if (/^\d+$/.test(source) && /^\d+$/.test(target)) return;
    const key = `${source}:${target}`;
    if (seen.has(key)) return;
    seen.add(key);
    volumes.push({ source, target });
  });
  return volumes;
};

const chip = (text) => {
  const node = document.createElement("span");
  node.className = "chip";
  node.textContent = text;
  return node;
};

const appPorts = (app) => (Array.isArray(app.ports) && app.ports.length ? app.ports : parsePublishedPorts(app.compose));
const appVersion = (app) => app.version || parseImage(app.compose) || "未解析镜像";

const splitImage = (value) => {
  const text = String(value || "");
  const at = text.indexOf("@sha256:");
  if (at > 0) return { name: text.slice(0, at), digest: text.slice(at + 8) };
  return { name: text, digest: "" };
};

const shortVersion = (value) => {
  const parts = splitImage(value);
  if (parts.digest) {
    const short = parts.digest.slice(0, 12);
    return `${parts.name}@${short}${parts.digest.length > 12 ? "…" : ""}`;
  }
  if (parts.name.length > 36) return `${parts.name.slice(0, 34)}…`;
  return parts.name;
};

const cardImage = (value) => {
  const name = splitImage(value).name;
  if (!name || name === "未解析镜像") return "";
  if (name.length > 42) return `${name.slice(0, 40)}…`;
  return name;
};

const appendAppChips = (chips, app, options = {}) => {
  if (!options.omitStatus && app.status && app.status !== "有新版本") {
    const statusChip = chip(app.status);
    statusChip.className = "chip app-status";
    statusChip.dataset.status = app.status;
    chips.append(statusChip);
  }
  if (app.notice === "有新版本" || app.status === "有新版本") {
    const noticeChip = chip("有新版本");
    noticeChip.className = "chip app-status-update";
    chips.append(noticeChip);
  }
  const version = appVersion(app);
  const versionChip = chip(shortVersion(version));
  versionChip.className = "chip app-version";
  versionChip.title = version;
  chips.append(versionChip);
  const ports = appPorts(app);
  if (ports.length) ports.forEach((port) => chips.append(chip(`:${port}`)));
  else chips.append(chip("无发布端口"));
};

const copyText = async (text) => {
  const value = String(text || "");
  if (!value) return;
  if (navigator.clipboard && navigator.clipboard.writeText) {
    await navigator.clipboard.writeText(value);
  } else {
    throw new Error("当前环境无法复制");
  }
  showStatus("已复制。", false);
};

const copyIconButton = (value, label, className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm") => {
  const button = document.createElement("button");
  button.type = "button";
  button.className = className;
  button.title = `复制${label}`;
  button.setAttribute("aria-label", `复制${label}`);
  button.append(iconNode("copy"));
  button.addEventListener("click", (event) => {
    event.stopPropagation();
    copyText(value).catch((error) => showStatus(error.message, true));
  });
  return button;
};

const postAppAction = async (app, action, body = {}) => {
  const path = `api/apps/${encodeURIComponent(app.id)}/${action}`;
  const updateImages = action === "rollback" || (action === "update" && body.services?.length > 0);
  const lifecycle = ["start", "stop", "restart", "delete"].includes(action);
  let payload = await sendPluginJSON(updateImages || lifecycle ? `${path}?async=1` : path, body);
  if (lifecycle && payload.task?.id) {
    const id = payload.task.id;
    trackAsyncTask(payload.task);
    const deadline = Date.now() + 250_000;
    while (Date.now() < deadline) {
      await new Promise((resolve) => setTimeout(resolve, 1500));
      try {
        payload = await panelJSON(`api/tasks/${encodeURIComponent(id)}`);
      } catch (error) {
        if (error instanceof TypeError || [502, 503, 504].includes(error.status)) continue;
        throw error;
      }
      if (payload.task?.id !== id) break;
      if (payload.task.status === "succeeded") break;
      if (["failed", "canceled", "skipped"].includes(payload.task.status)) {
        throw new Error(payload.task.error || "操作未完成，请查看活动与任务。");
      }
    }
    if (payload.task?.id !== id || payload.task.status !== "succeeded") {
      throw new Error("暂未收到节点确认，请到活动与任务查看结果，避免重复提交。");
    }
  }
  if (updateImages && payload.update_job) {
    const statusPath = `${path}?job=${encodeURIComponent(payload.update_job)}`;
    const deadline = Date.now() + 210_000;
    showStatus(action === "rollback" ? `正在回滚应用 ${app.id} 的镜像…` : `正在更新应用 ${app.id} 的镜像…`, false);
    while (payload.update_job && Date.now() < deadline) {
      await new Promise((resolve) => setTimeout(resolve, 1500));
      try {
        payload = await sendPluginJSON(statusPath, {});
      } catch (error) {
        if (!(error instanceof TypeError) && (error.hasMessage || ![502, 503, 504].includes(error.status))) throw error;
      }
    }
    if (payload.update_job) throw new Error("暂未收到镜像更新结果，请刷新应用详情查看状态。");
  }
  closeCreate();
  if (action === "delete" && selectedAppID === app.id) await leaveDetail({ force: true });
  try {
    if (await renderWorkspace() === false) throw new Error("节点或详情未能刷新");
    return { payload };
  } catch (error) {
    return { payload, refreshError: error.message };
  }
};
const reportActionResult = (result, message) => {
  if (!result) return;
  if (result.refreshError) showStatus(`${message}但页面刷新失败：${result.refreshError}`, true, "partial");
  else showStatus(message, false);
};
const postAppActionWithRisk = async (app, action, body = {}) => {
  let next = { ...body };
  for (let attempt = 0; attempt < 3; attempt += 1) {
    try {
      return await postAppAction(app, action, next);
    } catch (error) {
      if (action !== "update" || !requiresRiskConfirm(error.preview)) throw error;
      const digest = error.preview?.digest;
      if (!digest || digest === next.confirm) throw new Error("风险确认已失效，请重新打开版本操作。");
      if (attempt === 2) throw new Error("风险摘要持续变化，请刷新应用后重新确认。");
      if (!(await confirmComposeRisk(error.preview, app))) return null;
      next = { ...body, confirm: digest };
    }
  }
  throw new Error("风险摘要持续变化，请刷新应用后重新确认。");
};
const saveServicePolicy = (app, service) => runAppAction(app, { id: "service-policy", label: "管理版本策略", service });

const MAX_WORKSPACE_FILE_BYTES = 1048576;
const MAX_WORKSPACE_BINARY_BYTES = 32 * 1024 * 1024;
const WORKSPACE_TRANSFER_CHUNK_BYTES = 512 * 1024;
const workspacePathError = "只能使用应用工作区内的相对路径";

const relativeWorkspacePath = (value) => {
  const path = String(value || "").trim().replace(/\\/g, "/");
  if (!path || path.includes("..")) return "";
  if (path.startsWith("/") || path.startsWith("~")) return "";
  if (/^[a-zA-Z]:\//.test(path)) return "";
  return path;
};

const joinWorkspacePath = (dir, name) => {
  const leaf = String(name || "").trim().replace(/\\/g, "/");
  if (!leaf || leaf.includes("/") || leaf.includes("..") || leaf === ".") return "";
  const base = relativeWorkspacePath(dir);
  if (!base || base === ".") return leaf;
  return `${base}/${leaf}`;
};

const parentWorkspacePath = (path) => {
  const relative = relativeWorkspacePath(path);
  if (!relative || relative === ".") return ".";
  const index = relative.lastIndexOf("/");
  if (index <= 0) return ".";
  return relative.slice(0, index);
};

const looksLikeText = (value) => {
  if (typeof value !== "string" || value.includes("\u0000")) return false;
  let bad = 0;
  const limit = Math.min(value.length, 4096);
  for (let i = 0; i < limit; i += 1) {
    const code = value.charCodeAt(i);
    if (code < 9 || (code > 13 && code < 32) || code === 127) bad += 1;
  }
  return bad < 8;
};

const downloadTextFile = (filename, content) => {
  const blob = new Blob([content], { type: "text/plain;charset=utf-8" });
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = filename || "file.txt";
  link.click();
  URL.revokeObjectURL(url);
};

const downloadBlobFile = (filename, blob) => {
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = filename || "download";
  link.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
};

const bytesToBase64 = (bytes) => {
  const slice = 0x8000;
  let binary = "";
  for (let i = 0; i < bytes.length; i += slice) {
    binary += String.fromCharCode(...bytes.subarray(i, Math.min(i + slice, bytes.length)));
  }
  return btoa(binary);
};

const sha256Hex = async (buffer) => {
  if (!globalThis.crypto?.subtle?.digest) return "";
  try {
    const digest = await crypto.subtle.digest("SHA-256", buffer);
    return Array.from(new Uint8Array(digest), (byte) => byte.toString(16).padStart(2, "0")).join("");
  } catch (_error) {
    return "";
  }
};

const formatFileSize = (size) => {
  const value = Number(size);
  if (!Number.isFinite(value) || value < 0) return "";
  if (value < 1024) return `${value} B`;
  if (value < 1024 ** 2) return `${(value / 1024).toFixed(1)} KiB`;
  if (value < 1024 ** 3) return `${(value / 1024 ** 2).toFixed(1)} MiB`;
  return `${(value / 1024 ** 3).toFixed(1)} GiB`;
};

const formatFileTime = (value) => {
  const ts = parseAgentTime(value);
  if (!ts) return "";
  const date = new Date(ts);
  const pad = (num) => String(num).padStart(2, "0");
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`;
};

const editorLangFor = (name) => {
  const lower = String(name || "").toLowerCase();
  const base = lower.split("/").pop() || lower;
  if (base.endsWith(".yml") || base.endsWith(".yaml")) return "yaml";
  if (base === ".env" || base.endsWith(".env") || base.includes(".env.")) return "env";
  if (base.endsWith(".json")) return "json";
  if (base.endsWith(".ini") || base.endsWith(".conf") || base.endsWith(".cfg") || base.endsWith(".toml")) return "ini";
  if (base.endsWith(".sh") || base.endsWith(".bash") || base.endsWith(".zsh")) return "shell";
  if (base.endsWith(".md") || base.endsWith(".markdown")) return "markdown";
  return "text";
};

const postAppFiles = async (app, body, options = {}) => {
  const path = relativeWorkspacePath(body.path);
  if (!path) throw new Error(workspacePathError);
  const payload = { action: body.action, path };
  if (Object.prototype.hasOwnProperty.call(body, "target")) {
    const target = relativeWorkspacePath(body.target);
    if (!target || target === ".") throw new Error(workspacePathError);
    payload.target = target;
  }
  if (Object.prototype.hasOwnProperty.call(body, "content")) payload.content = body.content;
  if (Object.prototype.hasOwnProperty.call(body, "upload_id")) payload.upload_id = body.upload_id;
  if (Object.prototype.hasOwnProperty.call(body, "size")) payload.size = body.size;
  if (Object.prototype.hasOwnProperty.call(body, "offset")) payload.offset = body.offset;
  if (Object.prototype.hasOwnProperty.call(body, "data")) payload.data = body.data;
  if (Object.prototype.hasOwnProperty.call(body, "sha256") && body.sha256) payload.sha256 = body.sha256;
  return sendPluginJSON(`api/apps/${encodeURIComponent(app.id)}/files`, payload, options);
};

const makeAbortError = () => {
  const error = new Error("Aborted");
  error.name = "AbortError";
  return error;
};

const sleepWithAbort = (ms, signal) => new Promise((resolve, reject) => {
  if (signal?.aborted) { reject(makeAbortError()); return; }
  const timer = setTimeout(() => {
    if (signal) signal.removeEventListener("abort", onAbort);
    resolve();
  }, ms);
  const onAbort = () => {
    clearTimeout(timer);
    reject(makeAbortError());
  };
  if (signal) signal.addEventListener("abort", onAbort, { once: true });
});

const isTransientTransferError = (err) => {
  if (!err || err.name === "AbortError" || err.cancelled) return false;
  const status = Number(err.status || 0);
  return status === 0 || status === 408 || status === 429 || status >= 500;
};

const downloadWorkspaceFile = async (app, path, filename, onProgress, options = {}) => {
  const relative = relativeWorkspacePath(path);
  if (!relative || relative === ".") throw new Error(workspacePathError);
  const { signal } = options;
  if (signal?.aborted) throw makeAbortError();
  let response = null;
  let lastErr = null;
  for (let attempt = 0; attempt <= 2; attempt += 1) {
    try {
      response = await fetch(`api/apps/${encodeURIComponent(app.id)}/files/download`, {
        method: "POST",
        credentials: "same-origin",
        headers: {
          ...panelAuthHeaders(),
          "X-NRE-Operation-Key": newOperationKey(),
        },
        body: JSON.stringify({ path: relative }),
        ...(signal ? { signal } : {}),
      });
      if (response.ok || (response.status >= 400 && response.status < 500 && response.status !== 408 && response.status !== 429)) {
        break;
      }
      lastErr = Object.assign(new Error("下载文件失败"), { status: response.status });
      if (attempt < 2) await sleepWithAbort(600 * (attempt + 1), signal);
    } catch (err) {
      if (err?.name === "AbortError") throw err;
      lastErr = err;
      if (attempt < 2) await sleepWithAbort(600 * (attempt + 1), signal);
      else throw err;
    }
  }
  if (!response) throw lastErr || new Error("下载文件失败");
  if (!response.ok) {
    const payload = await response.json().catch(() => ({}));
    throw new Error(payload.error || payload.message || "下载文件失败");
  }
  const total = Number(response.headers.get("Content-Length") || 0);
  if (response.body && typeof response.body.getReader === "function") {
    const reader = response.body.getReader();
    const onAbort = () => { reader.cancel().catch(() => {}); };
    if (signal) signal.addEventListener("abort", onAbort, { once: true });
    const chunks = [];
    let received = 0;
    try {
      while (true) {
        if (signal?.aborted) throw makeAbortError();
        const { done, value } = await reader.read();
        if (signal?.aborted) throw makeAbortError();
        if (done) break;
        if (value) {
          chunks.push(value);
          received += value.byteLength;
          if (typeof onProgress === "function") onProgress(received, total);
        }
      }
    } finally {
      if (signal) signal.removeEventListener("abort", onAbort);
    }
    if (signal?.aborted) throw makeAbortError();
    downloadBlobFile(filename || relative.split("/").pop(), new Blob(chunks, { type: "application/octet-stream" }));
    return;
  }
  const blob = await response.blob();
  if (signal?.aborted) throw makeAbortError();
  downloadBlobFile(filename || relative.split("/").pop(), blob);
};
