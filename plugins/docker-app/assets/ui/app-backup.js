// docker-app backup center, S3 repository pool, snapshot restore with Compose diff & app backup tab.
const backupAgentName = (agentID) => {
  const known = agentsCache.find((agent) => agent && agent.id === agentID);
  return known ? agentDisplayName(known) : (agentID || "—");
};

const onlineBackupAgents = () => agentsCache.filter((agent) => isAgentOnline(agent));

let backupCenterState = { repositories: [], default_repository_id: "", records: [], records_error: "" };
let backupCenterTab = "snapshots";
let backupCenterFilters = { query: "", repo: "", app: "" };
let backupCenterSeq = 0;
let backupCenterAgentOverride = "";
let backupCenterReturn = null;
const backupRepoInlineStatus = new Map();
let backupRepoEditingID = "";
let backupRepoIdTouched = false;
let restoreRecord = null;
let restoreSubmitting = false;

const pickBackupExecutionAgent = (preferredAgentID = "") => {
  const online = onlineBackupAgents();
  if (!online.length) return "";
  const candidates = [backupCenterAgentOverride, preferredAgentID, selectedAgentID].filter(Boolean);
  for (const id of candidates) {
    if (online.some((agent) => agent.id === id)) return id;
  }
  return online[0].id;
};

const isBackupCenterS3Tab = (tab = backupCenterTab) => tab === "snapshots" || tab === "repos";

const syncBackupCenterAgentPicker = () => {
  const online = onlineBackupAgents();
  const s3Tab = isBackupCenterS3Tab();
  if (backupCenterOfflineNotice) backupCenterOfflineNotice.hidden = !s3Tab || online.length > 0;
  if (!backupCenterAgent || !backupCenterAgentWrap) return;
  backupCenterAgent.replaceChildren();
  online.forEach((agent) => {
    const option = document.createElement("option");
    option.value = agent.id;
    option.textContent = agentDisplayName(agent);
    backupCenterAgent.append(option);
  });
  const active = pickBackupExecutionAgent();
  if (active) backupCenterAgent.value = active;
  backupCenterAgentWrap.hidden = !s3Tab || online.length <= 1;
};

const backupRecordSummary = (record) => [
  formatBackupTime(record.created),
  formatBackupSize(record.size_bytes),
  record.repository_name || record.repository_id || "",
].filter(Boolean).join(" · ");

const syncRestoreSubmitState = () => {
  if (!restoreConfirm || !restoreRecord) return;
  const agentID = restoreAgent ? String(restoreAgent.value || "").trim() : "";
  const needsConfirm = restoreRecord.app_exists === true;
  const typed = restoreConfirmInput ? restoreConfirmInput.value.trim() : "";
  const confirmed = !needsConfirm || typed === restoreRecord.app_id;
  restoreConfirm.disabled = restoreSubmitting || !agentID || !confirmed;
};

const renderRestoreAgentOptions = (preferredAgentID = "", preserveSelection = false) => {
  if (!restoreAgent) return;
  const previous = preserveSelection ? restoreAgent.value : "";
  restoreAgent.replaceChildren();
  const online = [];
  const offline = [];
  agentsCache.forEach((agent) => {
    if (isAgentOnline(agent)) online.push(agent);
    else offline.push(agent);
  });
  const ordered = [...online, ...offline];
  ordered.forEach((agent) => {
    const option = document.createElement("option");
    option.value = agent.id;
    const isOnline = isAgentOnline(agent);
    const engine = cachedEngine(agent.id);
    const suffix = !isOnline
      ? "（离线）"
      : engine?.ready
        ? "（Docker 就绪）"
        : engine && !engine.ready
          ? "（Docker 未就绪）"
          : "（在线）";
    option.textContent = `${agentDisplayName(agent)} · ${agent.id}${suffix}`;
    option.disabled = !isOnline;
    restoreAgent.append(option);
  });
  if (!online.length) {
    const empty = document.createElement("option");
    empty.value = "";
    empty.textContent = "当前没有在线节点";
    restoreAgent.append(empty);
  }
  const desired = [previous, preferredAgentID, selectedAgentID].find((id) => id && online.some((a) => a.id === id))
    || (online[0]?.id || "");
  restoreAgent.value = desired;
  syncRestoreAgentHint();
  syncRestoreSubmitState();
};

const syncRestoreAgentHint = () => {
  if (!restoreAgentHint) return;
  const id = restoreAgent ? String(restoreAgent.value || "").trim() : "";
  if (!id) {
    restoreAgentHint.textContent = "需要至少一台在线且 Docker 就绪的节点来执行恢复。";
    return;
  }
  const engine = cachedEngine(id);
  if (engine?.ready) {
    restoreAgentHint.textContent = `目标节点 Docker${engine.version ? ` ${engine.version}` : ""} 已就绪，支持直接恢复（包括 0 应用的新节点）。`;
  } else if (engine && !engine.ready) {
    restoreAgentHint.textContent = "目标节点 Docker 未就绪，请先安装或启动 Docker，或选择其他就绪节点。";
  } else {
    restoreAgentHint.textContent = "恢复会在目标节点重建工作区、恢复命名卷并启动应用（支持 0 应用新节点）。";
  }
};

const openRestoreDialog = (record) => {
  if (!record || !restoreDialog || typeof restoreDialog.showModal !== "function") return;
  if (restoreDialog.open) return;
  if (record.repository_missing) {
    showStatus("该快照所属的 S3 仓库已被删除，无法执行恢复。", true);
    return;
  }
  restoreRecord = record;
  restoreSubmitting = false;
  if (restoreFeedback) { restoreFeedback.hidden = true; restoreFeedback.textContent = ""; }
  if (restoreCopy) {
    restoreCopy.textContent = record.app_exists
      ? `将从 S3 仓库恢复应用 ${record.app_id} 并替换当前运行实例。`
      : `应用 ${record.app_id} 当前不在集群中，将直接恢复为新托管应用。`;
  }
  if (restoreSummary) {
    restoreSummary.replaceChildren();
    const addItem = (label, value, badgeText) => {
      const dt = document.createElement("dt");
      dt.textContent = label;
      const dd = document.createElement("dd");
      dd.append(document.createTextNode(value));
      if (badgeText) {
        const badge = document.createElement("span");
        badge.className = "ui-badge ui-badge--warning ui-badge--plain";
        badge.style.marginLeft = "0.4rem";
        badge.textContent = badgeText;
        dd.append(badge);
      }
      restoreSummary.append(dt, dd);
    };
    addItem("应用 ID", record.app_id, record.app_exists ? "" : "已删除");
    addItem("S3 仓库", record.repository_name || record.repository_id || "—");
    addItem("创建时间", formatBackupTime(record.created));
    addItem("归档大小", formatBackupSize(record.size_bytes));
    if (record.note) addItem("备注", record.note);
  }
  const renderRestoreComposeDiff = (currentCompose, snapshotCompose, appExists) => {
    const restoreDiff = document.querySelector("#restore-diff");
    if (!restoreDiff) return;
    restoreDiff.replaceChildren();
    const snap = redactComposeText(String(snapshotCompose || "").trim());
    const cur = redactComposeText(String(currentCompose || "").trim());
    if (!snap) {
      restoreDiff.append(buildDiffSectionNode("compose.yaml（快照差异预览）", [], {
        note: "该历史快照未包含 Compose 预览（由旧版本创建），恢复时将直接还原归档内的 compose.yaml。",
        badge: "无预览",
      }));
      restoreDiff.hidden = false;
      return;
    }
    if (!appExists || !cur) {
      const addedLines = computeLineDiff("", snap);
      restoreDiff.append(buildDiffSectionNode("compose.yaml（待恢复快照预览）", addedLines, { redactCompose: true }));
      restoreDiff.hidden = false;
      return;
    }
    const diffLines = computeLineDiff(cur, snap);
    if (diffLines.length) {
      restoreDiff.append(buildDiffSectionNode("compose.yaml（当前 → 快照变更预览）", diffLines, { redactCompose: true }));
    } else {
      restoreDiff.append(buildDiffSectionNode("compose.yaml（当前 → 快照变更预览）", [], {
        note: "当前应用与目标快照的 compose.yaml 内容一致，恢复将主要还原工作区文件与数据卷。",
        badge: "无变更",
      }));
    }
    restoreDiff.hidden = false;
  };

  const existingAppObj = (detailApp && detailApp.id === record.app_id)
    ? detailApp
    : lastApps.find((item) => item && item.id === record.app_id);
  renderRestoreComposeDiff(existingAppObj?.compose || "", record.compose_preview || "", record.app_exists === true);
  if (record.app_exists === true && record.compose_preview && !existingAppObj?.compose) {
    panelJSON(`api/apps/${encodeURIComponent(record.app_id)}`).then((payload) => {
      if (restoreDialog?.open && restoreRecord?.id === record.id && payload?.app?.compose) {
        renderRestoreComposeDiff(payload.app.compose, record.compose_preview, true);
      }
    }).catch(() => {});
  }
  const overwrite = record.app_exists === true;
  if (restoreFreshNote) restoreFreshNote.hidden = overwrite;
  if (restoreOverwriteBox) restoreOverwriteBox.hidden = !overwrite;
  if (restoreOverwriteDesc && overwrite) {
    restoreOverwriteDesc.textContent = `集群中已存在同名应用 ${record.app_id}。恢复将停止并覆盖其工作区与命名卷数据，无法撤销。`;
  }
  if (restoreConfirmInput) {
    restoreConfirmInput.value = "";
    restoreConfirmInput.placeholder = `输入 ${record.app_id} 以确认覆盖`;
  }
  if (restoreConfirm) {
    restoreConfirm.textContent = overwrite ? "确认覆盖并恢复" : "开始恢复";
    restoreConfirm.className = overwrite ? "ui-btn ui-btn--danger" : "ui-btn";
  }
  renderRestoreAgentOptions(record.origin_agent_id, false);
  openDialog(restoreDialog, restoreAgent);
  const onlineIDs = onlineBackupAgents().map((agent) => agent.id);
  if (onlineIDs.length) {
    probeEngines(onlineIDs, () => {
      if (restoreDialog.open && restoreRecord) renderRestoreAgentOptions(record.origin_agent_id, true);
    });
  }
};

const closeRestoreDialog = () => {
  if (restoreDialog?.open) restoreDialog.close();
  restoreRecord = null;
  restoreSubmitting = false;
};

if (restoreAgent) {
  restoreAgent.addEventListener("change", () => {
    syncRestoreAgentHint();
    syncRestoreSubmitState();
  });
}
if (restoreConfirmInput) {
  restoreConfirmInput.addEventListener("input", syncRestoreSubmitState);
}
if (restoreCancel) {
  restoreCancel.addEventListener("click", () => {
    if (!restoreSubmitting) closeRestoreDialog();
  });
}
if (restoreDialog) {
  restoreDialog.addEventListener("cancel", (event) => {
    if (restoreSubmitting) { event.preventDefault(); return; }
    restoreRecord = null;
  });
}
if (restoreForm) {
  restoreForm.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (restoreSubmitting || !restoreRecord) return;
    const record = restoreRecord;
    const targetAgentID = restoreAgent ? String(restoreAgent.value || "").trim() : "";
    if (!targetAgentID) {
      if (restoreFeedback) { restoreFeedback.hidden = false; restoreFeedback.textContent = "请选择一台在线且 Docker 就绪的目标节点。"; }
      return;
    }
    const confirmToken = record.app_exists ? (restoreConfirmInput ? restoreConfirmInput.value.trim() : "") : "";
    if (record.app_exists && confirmToken !== record.app_id) {
      if (restoreFeedback) { restoreFeedback.hidden = false; restoreFeedback.textContent = `请输入应用 ID「${record.app_id}」以确认覆盖恢复。`; }
      restoreConfirmInput?.focus();
      return;
    }
    restoreSubmitting = true;
    if (restoreFeedback) { restoreFeedback.hidden = true; restoreFeedback.textContent = ""; }
    if (restoreConfirm) { restoreConfirm.disabled = true; restoreConfirm.textContent = "正在恢复…"; }
    if (restoreCancel) restoreCancel.disabled = true;
    const targetLabel = `节点 ${backupAgentName(targetAgentID)} · 应用 ${record.app_id}`;
    showStatus(`正在恢复 ${record.app_id} 到 ${backupAgentName(targetAgentID)}…`, false, "running");
    try {
      const payload = await sendPluginJSON("api/backup/restore", {
        record_id: record.id,
        target_agent_id: targetAgentID,
        confirm: confirmToken,
      });
      if (payload.task) {
        restoreSubmitting = false;
        closeRestoreDialog();
        trackAsyncTask(payload.task, {
          onComplete: async (done) => {
            if (done.status === "succeeded") {
              if (primarySection === "automation" || view === "backup-center") {
                await loadBackupCenter();
                loadAutomationSchedules();
                void renderWorkspace().catch(() => {});
              } else {
                await renderWorkspace().catch(() => {});
              }
              showStatus(`${targetLabel}：已恢复备份并启动应用。`, false);
            } else {
              showStatus(`${targetLabel}：${done.error || "恢复失败"}`, true);
            }
          },
        });
        showStatus("任务已提交至后台执行，可继续操作控制台。", false);
        return;
      }
      if (payload.backup_center) backupCenterState = payload.backup_center;
      restoreSubmitting = false;
      closeRestoreDialog();
      const message = `${targetLabel}：已恢复备份并启动应用。`;
      if (view === "backup-center") {
        renderBackupCenter();
        showStatus(message, false);
      } else {
        try {
          if (await renderWorkspace() === false) throw new Error("节点或详情未能刷新");
          showStatus(message, false);
        } catch (refreshError) {
          showStatus(`${message}但页面刷新失败：${refreshError.message}`, true, "partial");
        }
      }
    } catch (error) {
      restoreSubmitting = false;
      if (restoreFeedback) { restoreFeedback.hidden = false; restoreFeedback.textContent = error.message; }
      if (restoreConfirm) restoreConfirm.textContent = record.app_exists ? "确认覆盖并恢复" : "开始恢复";
      syncRestoreSubmitState();
      showStatus(`${targetLabel}：${error.message}`, true);
    } finally {
      if (restoreCancel) restoreCancel.disabled = false;
    }
  });
}

const runBackupDelete = async (record) => {
  if (busy || !record) return;
  const localOnly = record.repository_missing === true;
  const agentID = localOnly ? "" : pickBackupExecutionAgent(record.origin_agent_id);
  if (!localOnly && !agentID) {
    showStatus("当前没有在线节点可用于删除远端 S3 备份对象，请等待节点上线后重试。", true);
    return;
  }
  const trigger = document.activeElement;
  const backupBusyRoot = view === "backup-center" ? backupCenterView : backupPanel;
  setScopeBusy("backup", backupBusyRoot, true);
  busyFocusTarget = trigger;
  try {
    if (!(await askConfirm({
      title: localOnly ? "清理失效备份记录" : "删除备份快照",
      body: localOnly
        ? `应用 ${record.app_id}\n该快照所属 S3 仓库已被删除，本次仅清理本地失效记录：\n${backupRecordSummary(record)}`
        : `应用 ${record.app_id}\n将同时删除 S3 远端归档、元数据文件与本地记录：\n${backupRecordSummary(record)}\n删除后不可恢复。取消不会更改备份。`,
      confirm: localOnly ? "清理记录" : "删除",
      cancel: "取消",
      danger: true,
    }))) { showStatus("已取消，备份未更改。", false); return; }
    showStatus("正在删除备份…", false, "running");
    const payload = await sendPluginJSON("api/backup/delete", {
      record_id: record.id,
      confirm: record.app_id,
      agent_id: agentID,
      local_only: localOnly,
    });
    if (payload.backup_center) backupCenterState = payload.backup_center;
    const message = localOnly ? `已清理应用 ${record.app_id} 的失效备份记录。` : `已删除应用 ${record.app_id} 的备份快照。`;
    if (view === "backup-center") {
      renderBackupCenter();
      showStatus(message, false);
    } else {
      try {
        if (await renderWorkspace() === false) throw new Error("备份列表未能刷新");
        showStatus(message, false);
      } catch (refreshError) {
        showStatus(`${message}但页面刷新失败：${refreshError.message}`, true, "partial");
      }
    }
  } catch (error) {
    showStatus(error.message, true);
  } finally {
    setScopeBusy("backup", backupBusyRoot, false);
  }
};

const runBackup = async (app, form) => {
  if (!app) return;
  if (!isAppNodeReady(app)) {
    showStatus("目标节点离线或未就绪，写操作已禁用。", true);
    return;
  }
  const repoSelect = form ? form.querySelector("#backup-repo-select") : null;
  const noteInput = form ? form.querySelector("#backup-note-input") : null;
  const stopToggle = form ? form.querySelector("#backup-stop-consistency") : null;
  const submitBtn = form ? form.querySelector("#backup-run") : null;
  const repositoryID = repoSelect ? String(repoSelect.value || "").trim() : "";
  const note = noteInput ? String(noteInput.value || "").trim() : "";
  const stopForConsistency = Boolean(stopToggle && stopToggle.checked);
  const hostBinds = [...new Set(Array.from(document.querySelectorAll("#backup-scope-card input[name=host_binds]:checked"), (box) => box.value))];
  if (!repositoryID) {
    showStatus("请先选择一个 S3 备份仓库。", true);
    return;
  }
  const target = `节点 ${agentDisplayName(effectiveAgentFor(app)) || app.agent_id || ""} · 应用 ${app.id}`;
  if (submitBtn) submitBtn.disabled = true;
  try {
    showStatus("正在提交备份任务到后台…", false, "running");
    const payload = await sendPluginJSON("api/backup/run", {
      app_id: app.id,
      repository_id: repositoryID,
      note,
      ...(stopForConsistency ? { stop_for_consistency: true } : {}),
      ...(hostBinds.length ? { host_binds: hostBinds } : {}),
    });
    if (noteInput) noteInput.value = "";
    if (payload.task) {
      trackAsyncTask(payload.task, {
        onComplete: async (done) => {
          if (done.status === "succeeded") {
            if (primarySection === "automation" || view === "backup-center") {
              await loadBackupCenter();
              void renderWorkspace().catch(() => {});
            } else {
              await renderWorkspace().catch(() => {});
            }
            showStatus(`${target}：备份已完成。`, false);
          } else {
            showStatus(`${target}：${done.error || "备份失败"}`, true);
          }
        },
      });
      showStatus("任务已提交至后台执行，可继续操作控制台。", false);
      return;
    }
    if (payload.backup_center) backupCenterState = payload.backup_center;
    const record = payload.backup_record;
    const message = `${target}：已创建备份${record ? `（${formatBackupSize(record.size_bytes)}）` : ""}。`;
    try {
      if (await renderWorkspace() === false) throw new Error("备份列表未能刷新");
      showStatus(message, false);
    } catch (refreshError) {
      showStatus(`${message}但页面刷新失败：${refreshError.message}`, true, "partial");
    }
  } catch (error) {
    showStatus(`${target}：${error.message}`, true);
  } finally {
    if (submitBtn) submitBtn.disabled = false;
  }
};

const renderBackupScopeCard = (scope) => {
  const card = document.createElement("section");
  card.className = "backup-scope-card";
  card.id = "backup-scope-card";
  const head = document.createElement("div");
  head.className = "backup-card-head";
  const title = document.createElement("p");
  title.className = "backup-form-title";
  title.textContent = "本次备份范围";
  const relativeBinds = Array.isArray(scope?.relative_binds) ? scope.relative_binds : [];
  const namedVolumes = Array.isArray(scope?.named_volumes) ? scope.named_volumes : [];
  const skippedHostBinds = Array.isArray(scope?.skipped_host_binds) ? scope.skipped_host_binds : [];
  const includedCount = (scope?.compose === false ? 0 : 1) + relativeBinds.length + namedVolumes.length;
  const badge = document.createElement("span");
  badge.className = scope?.error
    ? "ui-badge ui-badge--danger ui-badge--plain"
    : "ui-badge ui-badge--success ui-badge--plain";
  badge.textContent = scope?.error ? "配置冲突" : `包含 ${includedCount} 项`;
  head.append(title, badge);
  card.append(head);

  if (scope?.error) {
    const errNode = document.createElement("p");
    errNode.className = "resource-error";
    errNode.setAttribute("role", "alert");
    errNode.textContent = scope.error;
    card.append(errNode);
  }

  const list = document.createElement("ul");
  list.className = "backup-scope-list";
  const addScopeItem = ({ icon, text, code, tag, tagClass, skipped = false }) => {
    const li = document.createElement("li");
    li.className = "backup-scope-item";
    if (skipped) li.dataset.skipped = "true";
    const mark = document.createElement("span");
    mark.className = "backup-scope-item__mark";
    mark.append(iconNode(icon));
    const copy = document.createElement("span");
    copy.className = "backup-scope-item__copy";
    if (text) copy.append(document.createTextNode(text));
    if (code) {
      const codeEl = document.createElement("code");
      codeEl.textContent = code;
      copy.append(codeEl);
    }
    const tagNode = document.createElement("span");
    tagNode.className = `ui-badge ui-badge--plain backup-scope-item__tag ${tagClass || ""}`.trim();
    tagNode.textContent = tag;
    li.append(mark, copy, tagNode);
    list.append(li);
    return { li, mark, tagNode };
  };

  addScopeItem({
    icon: "check",
    text: "工作区与配置",
    code: "compose.yaml",
    tag: "包含",
    tagClass: "ui-badge--success",
  });
  relativeBinds.forEach((bind) => {
    addScopeItem({
      icon: "check",
      text: bind.service ? `${bind.service}` : "",
      code: bind.target ? `${bind.source} → ${bind.target}` : bind.source,
      tag: "相对挂载",
      tagClass: "ui-badge--success",
    });
  });
  namedVolumes.forEach((vol) => {
    addScopeItem({
      icon: "check",
      text: vol.service ? `${vol.service}` : "",
      code: vol.target ? `${vol.source} → ${vol.target}` : vol.source,
      tag: "命名卷",
      tagClass: "ui-badge--info",
    });
  });
  const hostRows = [];
  skippedHostBinds.forEach((bind) => {
    const { li, mark, tagNode } = addScopeItem({
      icon: "alert",
      text: bind.service ? `${bind.service}` : "",
      code: bind.target ? `${bind.source} → ${bind.target}` : bind.source,
      tag: "已跳过宿主机挂载",
      tagClass: "ui-badge--warning",
      skipped: true,
    });
    const box = document.createElement("input");
    box.type = "checkbox";
    box.name = "host_binds";
    box.value = bind.source;
    box.disabled = !bind.source?.startsWith("/") || /^\/+$/u.test(bind.source);
    box.setAttribute("aria-label", "备份宿主机挂载 " + bind.source);
    mark.replaceWith(box);
    hostRows.push({ li, box, tagNode });
    box.addEventListener("change", () => {
      for (const row of hostRows) {
        if (row.box.value !== box.value) continue;
        row.box.checked = box.checked;
        row.li.dataset.skipped = String(!box.checked);
        row.tagNode.textContent = box.checked ? "宿主机挂载" : "已跳过宿主机挂载";
        row.tagNode.classList.toggle("ui-badge--warning", !box.checked);
        row.tagNode.classList.toggle("ui-badge--success", box.checked);
      }
      if (!scope?.error) badge.textContent = `包含 ${includedCount + hostRows.filter((row) => row.box.checked).length} 项`;
    });
  });
  card.append(list);
  if (hostRows.length || relativeBinds.length || namedVolumes.length) {
    const hint = document.createElement("p");
    hint.className = "hint";
    if (hostRows.length) hint.append("宿主机挂载默认跳过。勾选后将上传到所选仓库，恢复到独立工作区。");
    hint.append("备份数据库文件前，请勾选停服以保证一致性。");
    card.append(hint);
  }

  if (!relativeBinds.length && !namedVolumes.length && !skippedHostBinds.length && !scope?.error) {
    const note = document.createElement("p");
    note.className = "hint";
    note.textContent = "当前 Compose 未声明额外挂载卷，仅打包工作区文件与 compose.yaml。";
    card.append(note);
  }
  return card;
};

const renderSnapshotTable = (records, { showAppColumn = false } = {}) => {
  const wrap = document.createElement("div");
  wrap.className = "backup-table-wrap";
  const table = document.createElement("table");
  table.className = "ui-table backup-list";
  const thead = document.createElement("thead");
  const headRow = document.createElement("tr");
  const columns = showAppColumn
    ? ["应用", "备注", "时间", "大小", "S3 仓库", "来源节点", "操作"]
    : ["时间", "备注", "大小", "S3 仓库", "来源节点", "操作"];
  columns.forEach((label) => {
    const th = document.createElement("th");
    th.scope = "col";
    th.textContent = label;
    headRow.append(th);
  });
  thead.append(headRow);
  table.append(thead);

  const tbody = document.createElement("tbody");
  records.forEach((record) => {
    const row = document.createElement("tr");
    row.dataset.record = record.id || "";
    row.dataset.appId = record.app_id || "";

    if (showAppColumn) {
      const appCell = document.createElement("td");
      appCell.dataset.label = "应用";
      const appWrap = document.createElement("div");
      appWrap.className = "backup-cell-app";
      const appName = document.createElement("strong");
      appName.textContent = record.app_id || "—";
      appWrap.append(appName);
      if (record.app_exists === false) {
        const deletedBadge = document.createElement("span");
        deletedBadge.className = "ui-badge ui-badge--warning ui-badge--plain";
        deletedBadge.textContent = "已删除";
        appWrap.append(deletedBadge);
      }
      appCell.append(appWrap);
      row.append(appCell);
    }

    const noteCell = document.createElement("td");
    noteCell.dataset.label = "备注";
    const noteDiv = document.createElement("div");
    noteDiv.className = record.note ? "backup-cell-note" : "backup-cell-note backup-cell-note--empty";
    noteDiv.textContent = record.note || "—";
    if (record.note) noteDiv.title = record.note;
    noteCell.append(noteDiv);

    const timeCell = document.createElement("td");
    timeCell.dataset.label = "时间";
    timeCell.textContent = formatBackupTime(record.created);

    const sizeCell = document.createElement("td");
    sizeCell.dataset.label = "大小";
    sizeCell.textContent = formatBackupSize(record.size_bytes);

    const repoCell = document.createElement("td");
    repoCell.dataset.label = "S3 仓库";
    const repoWrap = document.createElement("span");
    repoWrap.className = "backup-cell-repo";
    repoWrap.append(document.createTextNode(record.repository_name || record.repository_id || "—"));
    if (record.repository_missing) {
      const missBadge = document.createElement("span");
      missBadge.className = "ui-badge ui-badge--danger ui-badge--plain";
      missBadge.textContent = "仓库已删除";
      repoWrap.append(missBadge);
    }
    repoCell.append(repoWrap);

    const agentCell = document.createElement("td");
    agentCell.dataset.label = "来源节点";
    agentCell.textContent = backupAgentName(record.origin_agent_id);

    const actionsCell = document.createElement("td");
    actionsCell.className = "backup-cell-actions";
    actionsCell.dataset.label = "操作";
    const restore = actionButton({ id: "backup-restore" }, "ui-btn ui-btn--secondary ui-btn--sm", "恢复");
    restore.dataset.record = record.id || "";
    if (record.repository_missing) {
      restore.disabled = true;
      restore.title = "所属 S3 仓库已删除，无法恢复";
    }
    restore.addEventListener("click", () => { if (!busy) openRestoreDialog(record); });
    const remove = actionButton({ id: "backup-delete" }, "ui-btn ui-btn--danger-soft ui-btn--sm", record.repository_missing ? "清理记录" : "删除");
    remove.dataset.record = record.id || "";
    remove.addEventListener("click", () => { if (!busy) runBackupDelete(record); });
    actionsCell.append(restore, remove);

    if (showAppColumn) row.append(noteCell, timeCell, sizeCell, repoCell, agentCell, actionsCell);
    else row.append(timeCell, noteCell, sizeCell, repoCell, agentCell, actionsCell);
    tbody.append(row);
  });
  table.append(tbody);
  wrap.append(table);
  return wrap;
};

const renderBackup = (app) => {
  if (!backupPanel) return;
  const owner = `${app.agent_id}/${app.id}`;
  backupPanel.replaceChildren();
  backupPanel.dataset.owner = owner;
  const pool = app.backup || null;
  const repositories = Array.isArray(pool?.repositories) ? pool.repositories : [];
  const records = Array.isArray(app.backups) ? app.backups : [];

  const head = document.createElement("div");
  head.className = "section-head";
  const headCopy = document.createElement("div");
  const kicker = document.createElement("p");
  kicker.className = "section-kicker";
  kicker.textContent = "BACKUP";
  const title = document.createElement("h3");
  title.textContent = "应用备份";
  const headCopyLine = document.createElement("p");
  headCopyLine.className = "section-copy";
  headCopyLine.textContent = "将工作区、Compose 和数据卷备份到 S3 仓库，可按需勾选宿主机挂载。";
  headCopy.append(kicker, title, headCopyLine);

  const headActions = document.createElement("div");
  headActions.className = "backup-section-actions";
  if (typeof openMigrateWizard === "function") {
    const migrateBtn = document.createElement("button");
    migrateBtn.type = "button";
    migrateBtn.id = "app-backup-migrate";
    migrateBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
    migrateBtn.dataset.action = "migrate";
    migrateBtn.append(iconNode("route"), document.createTextNode("迁移至其他节点"));
    const avail = typeof getMigrationAvailability === "function"
      ? getMigrationAvailability(app)
      : { available: false, reason: "需要至少一台其他在线节点才可执行跨节点迁移。" };
    migrateBtn.disabled = busy || !isAppNodeReady(app) || !avail.available;
    if (!avail.available && avail.reason) migrateBtn.title = avail.reason;
    migrateBtn.addEventListener("click", () => { if (!busy) openMigrateWizard(app); });
    headActions.append(migrateBtn);
  }
  if (typeof openBundleExportDialog === "function") {
    const bundleBtn = document.createElement("button");
    bundleBtn.type = "button";
    bundleBtn.id = "app-backup-export-bundle";
    bundleBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
    bundleBtn.dataset.action = "export-bundle";
    bundleBtn.append(iconNode("download"), document.createTextNode("导出本地配置包"));
    bundleBtn.addEventListener("click", () => { if (!busy) openBundleExportDialog(app); });
    headActions.append(bundleBtn);
  }
  const manageRepos = document.createElement("button");
  manageRepos.type = "button";
  manageRepos.id = "app-backup-manage-repos";
  manageRepos.className = "ui-btn ui-btn--secondary ui-btn--sm";
  manageRepos.append(iconNode("cloud"), document.createTextNode("管理 S3 仓库"));
  manageRepos.addEventListener("click", () => { if (!busy) openBackupCenter("repos"); });
  const retry = actionButton({ id: "refresh-backup" }, "ui-btn ui-btn--secondary ui-btn--sm", "刷新备份");
  retry.prepend(iconNode("refresh"));
  retry.addEventListener("click", () => { if (!busy) showDetail(app.id, "backup"); });
  headActions.append(manageRepos, retry);
  head.append(headCopy, headActions);
  backupPanel.append(head);

  if (app.backups_error) {
    const error = document.createElement("p");
    error.className = "resource-error";
    error.setAttribute("role", "alert");
    error.textContent = app.backups_error;
    backupPanel.append(error);
  }
  if (!pool) {
    const empty = document.createElement("p");
    empty.className = "hint";
    empty.textContent = "备份服务不可用，请确认插件宿主连接后刷新重试。";
    backupPanel.append(empty);
    return;
  }

  const grid = document.createElement("div");
  grid.className = "backup-app-grid";
  grid.append(renderBackupScopeCard(app.backup_scope || { compose: true }));

  const runCard = document.createElement("section");
  runCard.className = "backup-run-card";
  const runHead = document.createElement("div");
  runHead.className = "backup-card-head";
  const runTitle = document.createElement("p");
  runTitle.className = "backup-form-title";
  runTitle.textContent = "立即备份";
  runHead.append(runTitle);
  runCard.append(runHead);

  if (!repositories.length) {
    const cta = document.createElement("div");
    cta.className = "backup-repo-empty-cta";
    const ctaTitle = document.createElement("strong");
    ctaTitle.textContent = "尚未配置 S3 备份仓库";
    const ctaDesc = document.createElement("p");
    ctaDesc.textContent = "支持 AWS S3、Cloudflare R2、MinIO 及内网 HTTP S3 存储。添加仓库后即可一键备份并跨节点恢复。";
    const ctaBtn = document.createElement("button");
    ctaBtn.type = "button";
    ctaBtn.id = "backup-setup-repo";
    ctaBtn.className = "ui-btn ui-btn--sm";
    ctaBtn.append(iconNode("plus"), document.createTextNode("配置 S3 仓库"));
    ctaBtn.addEventListener("click", () => { if (!busy) openBackupCenter("repos"); });
    const ctaActions = document.createElement("div");
    ctaActions.className = "backup-repo-empty-actions";
    ctaActions.append(ctaBtn);
    if (typeof openBundleExportDialog === "function") {
      const localBtn = document.createElement("button");
      localBtn.type = "button";
      localBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
      localBtn.append(iconNode("download"), document.createTextNode("导出本地配置包（无需 S3）"));
      localBtn.addEventListener("click", () => { if (!busy) openBundleExportDialog(app); });
      ctaActions.append(localBtn);
    }
    cta.append(ctaTitle, ctaDesc, ctaActions);
    runCard.append(cta);
  } else {
    const runForm = document.createElement("form");
    runForm.className = "backup-run-form";
    runForm.id = "backup-run-form";

    const repoField = document.createElement("label");
    repoField.className = "ui-field";
    repoField.append("目标 S3 仓库");
    const repoSelect = document.createElement("select");
    repoSelect.className = "ui-select";
    repoSelect.id = "backup-repo-select";
    repoSelect.name = "repository_id";
    repositories.forEach((repo) => {
      const option = document.createElement("option");
      option.value = repo.id;
      const tags = [];
      if (repo.is_default) tags.push("默认");
      if (repo.plaintext_http) tags.push("HTTP");
      if (!repo.credentials_configured) tags.push("缺少凭证");
      option.textContent = `${repo.name || repo.id} · ${repo.bucket}${tags.length ? `（${tags.join(" / ")}）` : ""}`;
      repoSelect.append(option);
    });
    if (pool.default_repository_id && repositories.some((repo) => repo.id === pool.default_repository_id)) {
      repoSelect.value = pool.default_repository_id;
    }
    repoField.append(repoSelect);

    const noteField = document.createElement("label");
    noteField.className = "ui-field";
    noteField.append("备份备注（可选）");
    const noteInput = document.createElement("input");
    noteInput.className = "ui-input";
    noteInput.id = "backup-note-input";
    noteInput.name = "note";
    noteInput.maxLength = 160;
    noteInput.autocomplete = "off";
    noteInput.placeholder = "例如：版本升级前快照";
    noteField.append(noteInput);

    const footer = document.createElement("div");
    footer.className = "backup-run-form__footer";
    const hint = document.createElement("span");
    hint.className = "hint";
    hint.textContent = "备份上传成功后会自动清理节点临时归档，释放磁盘空间。";
    const submit = document.createElement("button");
    submit.type = "submit";
    submit.className = "ui-btn ui-btn--sm";
    submit.id = "backup-run";
    submit.dataset.action = "backup-run";
    submit.append(iconNode("database"), document.createTextNode("立即备份"));
    const backupWritable = !isFleetMode() || isAppNodeReady(app);
    if (app.backup_scope?.error || !backupWritable) submit.disabled = true;
    if (!backupWritable) {
      repoSelect.disabled = true;
      noteInput.disabled = true;
      submit.title = "目标节点离线或未就绪，写操作已禁用";
    }
    const stopWrap = document.createElement("label");
    stopWrap.className = "ui-switch";
    const stopInput = document.createElement("input");
    stopInput.type = "checkbox";
    stopInput.className = "ui-switch__input";
    stopInput.id = "backup-stop-consistency";
    stopInput.name = "stop_for_consistency";
    stopInput.role = "switch";
    const stopTrack = document.createElement("span");
    stopTrack.className = "ui-switch__track";
    stopTrack.setAttribute("aria-hidden", "true");
    const stopLabel = document.createElement("span");
    stopLabel.className = "ui-switch__label";
    stopLabel.textContent = "备份前停服以保证数据一致性（归档完成后自动拉起）";
    stopWrap.append(stopInput, stopTrack, stopLabel);
    if (!backupWritable) stopInput.disabled = true;

    footer.append(hint, submit);

    runForm.append(repoField, noteField, stopWrap, footer);
    runForm.addEventListener("submit", (event) => {
      event.preventDefault();
      if (!busy && isAppNodeReady(app)) runBackup(app, runForm);
    });
    runCard.append(runForm);
  }
  grid.append(runCard);
  backupPanel.append(grid);

  const listHead = document.createElement("div");
  listHead.className = "backup-list-head";
  const listTitle = document.createElement("p");
  listTitle.className = "backup-form-title";
  listTitle.textContent = "本应用快照";
  const listMeta = document.createElement("button");
  listMeta.type = "button";
  listMeta.className = "ui-btn ui-btn--ghost ui-btn--sm";
  listMeta.textContent = `共 ${records.length} 条 · 前往备份中心`;
  listMeta.addEventListener("click", () => { if (!busy) openBackupCenter("snapshots"); });
  listHead.append(listTitle, listMeta);
  backupPanel.append(listHead);

  if (records.length) {
    backupPanel.append(renderSnapshotTable(records, { showAppColumn: false }));
  } else {
    const empty = document.createElement("p");
    empty.className = "hint backup-empty";
    empty.textContent = "还没有这个应用的备份快照。";
    backupPanel.append(empty);
  }
};

// ── Backup Center & S3 Repository Pool ─────────────────────────────────

const slugifyRepoID = (value) => String(value || "")
  .toLowerCase()
  .replace(/[^a-z0-9]+/g, "-")
  .replace(/^-+|-+$/g, "")
  .slice(0, 48);

const syncRepoHttpWarning = () => {
  if (!backupRepoHttpWarning || !backupRepoEndpoint) return;
  const val = backupRepoEndpoint.value.trim().toLowerCase();
  backupRepoHttpWarning.hidden = !val.startsWith("http://");
};

const showRepoTestResult = (message, tone = "info") => {
  if (!backupRepoTestResult) return;
  backupRepoTestResult.textContent = message || "";
  backupRepoTestResult.hidden = !message;
  backupRepoTestResult.dataset.tone = tone;
};

const populateRepoTestAgentSelect = (preferred = "") => {
  const online = onlineBackupAgents();
  const hasOnline = online.length > 0;
  if (backupRepoOfflineNotice) backupRepoOfflineNotice.hidden = hasOnline;
  if (backupRepoTest) {
    backupRepoTest.disabled = !hasOnline;
    backupRepoTest.title = hasOnline ? "" : "请选择或等待在线节点后再测试连接";
  }
  if (!backupRepoTestAgent || !backupRepoTestAgentWrap) return;
  backupRepoTestAgent.replaceChildren();
  online.forEach((agent) => {
    const option = document.createElement("option");
    option.value = agent.id;
    option.textContent = `${agentDisplayName(agent)}（${agent.id}）`;
    backupRepoTestAgent.append(option);
  });
  if (preferred && !online.some((agent) => agent.id === preferred)) {
    backupRepoTestAgent.append(new Option(backupAgentName(preferred) + "（离线）", preferred));
  }
  backupRepoTestAgent.value = preferred || pickBackupExecutionAgent();
  backupRepoTestAgentWrap.hidden = backupRepoTestAgent.options.length <= 1;
};

const openBackupRepoDialog = (repo = null) => {
  if (!backupRepoDialog || typeof backupRepoDialog.showModal !== "function") return;
  if (backupRepoDialog.open) return;
  backupRepoEditingID = repo ? String(repo.id || "") : "";
  backupRepoIdTouched = Boolean(repo);
  clearFormFieldFeedback(backupRepoForm);
  showFormFeedback(backupRepoForm, "");
  showRepoTestResult("");
  if (backupRepoDialogTitle) backupRepoDialogTitle.textContent = repo ? `编辑 S3 仓库 · ${repo.name || repo.id}` : "添加 S3 备份仓库";
  if (backupRepoName) backupRepoName.value = repo?.name || "";
  if (backupRepoID) {
    backupRepoID.value = repo?.id || "";
    backupRepoID.readOnly = Boolean(repo);
  }
  if (backupRepoEndpoint) backupRepoEndpoint.value = repo?.endpoint || "";
  if (backupRepoBucket) backupRepoBucket.value = repo?.bucket || "";
  if (backupRepoRegion) backupRepoRegion.value = repo?.region || "";
  if (backupRepoPrefix) backupRepoPrefix.value = repo?.prefix || "";
  if (backupRepoAK) backupRepoAK.value = "";
  if (backupRepoSK) backupRepoSK.value = "";
  const hasCreds = Boolean(repo?.credentials_configured);
  if (backupRepoAKLabel) backupRepoAKLabel.textContent = hasCreds ? "Access Key ID（留空保持不变）" : "Access Key ID";
  if (backupRepoSKLabel) backupRepoSKLabel.textContent = hasCreds ? "Secret Access Key（留空保持不变）" : "Secret Access Key";
  if (backupRepoAK) backupRepoAK.placeholder = hasCreds ? "已配置，留空保持不变" : "填写 Access Key";
  if (backupRepoSK) backupRepoSK.placeholder = hasCreds ? "已配置，留空保持不变" : "填写 Secret Key";
  if (backupRepoCredsHint) {
    backupRepoCredsHint.textContent = hasCreds
      ? "当前已保存凭证。留空将保持原凭证不变；同时填写新密钥可原地轮换凭证。"
      : "凭证写入宿主受管 Secret 存储，绝不明文落盘或回显。";
  }
  if (backupRepoDefault) {
    const onlyRepo = (backupCenterState.repositories || []).length === (repo ? 1 : 0);
    backupRepoDefault.checked = onlyRepo || repo?.is_default === true;
    backupRepoDefault.disabled = onlyRepo;
    backupRepoDefault.closest("label").title = onlyRepo ? "只有一个仓库时自动设为默认仓库" : "";
  }
  populateRepoTestAgentSelect(repo?.test_agent_id);
  syncRepoHttpWarning();
  backupRepoDialog.hidden = false;
  openDialog(backupRepoDialog, backupRepoName);
};

const closeBackupRepoDialog = () => {
  if (backupRepoDialog?.open) backupRepoDialog.close();
  if (backupRepoDialog) backupRepoDialog.hidden = true;
  backupRepoEditingID = "";
};

const readRepoFormPayload = () => ({
  id: String(backupRepoID?.value || "").trim(),
  name: String(backupRepoName?.value || "").trim(),
  endpoint: String(backupRepoEndpoint?.value || "").trim(),
  region: String(backupRepoRegion?.value || "").trim(),
  bucket: String(backupRepoBucket?.value || "").trim(),
  prefix: String(backupRepoPrefix?.value || "").trim(),
  test_agent_id: backupRepoTestAgent?.value || "",
  is_default: Boolean(backupRepoDefault?.checked),
  access_key_id: String(backupRepoAK?.value || "").trim(),
  secret_access_key: String(backupRepoSK?.value || "").trim(),
});

const testBackupRepositoryForm = async () => {
  if (busy || !backupRepoForm) return;
  showFormFeedback(backupRepoForm, "");
  const payload = readRepoFormPayload();
  if (!payload.endpoint || !payload.bucket) {
    showRepoTestResult("请先填写 S3 端点 URL 和 Bucket。", "error");
    return;
  }
  const hasAnyCred = Boolean(payload.access_key_id || payload.secret_access_key);
  if (hasAnyCred && !(payload.access_key_id && payload.secret_access_key)) {
    showRepoTestResult("请同时填写 Access Key ID 与 Secret Access Key。", "error");
    return;
  }
  if (!backupRepoEditingID && !hasAnyCred) {
    showRepoTestResult("新建仓库测试连接前，请先填写 Access Key 与 Secret Key。", "error");
    return;
  }
  const agentID = onlineBackupAgents().some((agent) => agent.id === payload.test_agent_id)
    ? payload.test_agent_id : pickBackupExecutionAgent();
  if (!agentID) {
    showRepoTestResult("当前没有在线节点可用于测试 S3 连通性，请等待节点上线后重试。", "error");
    return;
  }
  if (backupRepoTest) backupRepoTest.disabled = true;
  showRepoTestResult(`正在通过节点 ${backupAgentName(agentID)} 测试连接…`, "info");
  try {
    await sendPluginJSON("api/backup/repositories/test", {
      agent_id: agentID,
      repository_id: backupRepoEditingID || "",
      endpoint: payload.endpoint,
      region: payload.region,
      bucket: payload.bucket,
      prefix: payload.prefix,
      access_key_id: payload.access_key_id,
      secret_access_key: payload.secret_access_key,
    });
    showRepoTestResult("连接测试通过，Bucket 与凭证校验成功。", "success");
  } catch (error) {
    showRepoTestResult(error.message || "连接测试失败。", "error");
  } finally {
    if (backupRepoTest) backupRepoTest.disabled = onlineBackupAgents().length === 0;
  }
};

const saveBackupRepositoryForm = async () => {
  if (busy || !backupRepoForm) return;
  clearFormFieldFeedback(backupRepoForm);
  showFormFeedback(backupRepoForm, "");
  const payload = readRepoFormPayload();
  if (!payload.name) {
    showFieldFeedback(backupRepoName, "请填写仓库名称。");
    backupRepoName?.focus();
    return;
  }
  if (!payload.id || !/^[a-z0-9](?:[a-z0-9-]{0,46}[a-z0-9])?$/.test(payload.id)) {
    showFieldFeedback(backupRepoID, "仓库标识仅支持小写字母、数字和连字符（1-48 位）。");
    backupRepoID?.focus();
    return;
  }
  if (!payload.endpoint || !/^https?:\/\/\S+$/i.test(payload.endpoint)) {
    showFieldFeedback(backupRepoEndpoint, "请填写有效的 http:// 或 https:// S3 端点 URL。");
    backupRepoEndpoint?.focus();
    return;
  }
  if (!payload.bucket) {
    showFieldFeedback(backupRepoBucket, "请填写 Bucket 名称。");
    backupRepoBucket?.focus();
    return;
  }
  const hasAnyCred = Boolean(payload.access_key_id || payload.secret_access_key);
  if (hasAnyCred && !(payload.access_key_id && payload.secret_access_key)) {
    showFormFeedback(backupRepoForm, "请同时填写 Access Key ID 与 Secret Access Key。");
    return;
  }
  if (!backupRepoEditingID && !hasAnyCred) {
    showFormFeedback(backupRepoForm, "新建 S3 仓库必须填写 Access Key ID 与 Secret Access Key。");
    backupRepoAK?.focus();
    return;
  }
  if (backupRepoSubmit) { backupRepoSubmit.disabled = true; backupRepoSubmit.textContent = "正在保存…"; }
  try {
    const response = await sendPluginJSON("api/backup/repositories", payload);
    if (response.backup_center) backupCenterState = response.backup_center;
    backupRepoInlineStatus.delete(payload.id);
    closeBackupRepoDialog();
    renderBackupCenter();
    showStatus(`已保存 S3 仓库「${payload.name}」。`, false);
  } catch (error) {
    showFormFeedback(backupRepoForm, error.message || "保存仓库失败。");
  } finally {
    if (backupRepoSubmit) { backupRepoSubmit.disabled = false; backupRepoSubmit.textContent = "保存仓库"; }
  }
};

const testSavedBackupRepository = async (repo) => {
  if (busy || !repo) return;
  const agentID = pickBackupExecutionAgent(repo.test_agent_id);
  if (!agentID) {
    showStatus("当前没有在线节点可用于测试 S3 连接。", true);
    return;
  }
  backupRepoInlineStatus.set(repo.id, { tone: "info", text: `正在通过节点 ${backupAgentName(agentID)} 测试连接…` });
  renderBackupCenterRepos();
  try {
    await sendPluginJSON("api/backup/repositories/test", {
      agent_id: agentID,
      repository_id: repo.id,
      endpoint: "",
      region: "",
      bucket: "",
      prefix: "",
      access_key_id: "",
      secret_access_key: "",
    });
    backupRepoInlineStatus.set(repo.id, { tone: "success", text: "连接测试通过，Bucket 可正常访问。" });
    showStatus(`仓库「${repo.name || repo.id}」连接正常。`, false);
  } catch (error) {
    backupRepoInlineStatus.set(repo.id, { tone: "error", text: error.message || "连接测试失败" });
    showStatus(`仓库「${repo.name || repo.id}」测试失败：${error.message}`, true);
  } finally {
    renderBackupCenterRepos();
  }
};

const syncBackupRepository = async (repo) => {
  if (busy || !repo) return;
  const agentID = pickBackupExecutionAgent(repo.test_agent_id);
  if (!agentID) {
    showStatus("当前没有在线节点可用于同步远端 S3 备份。", true);
    return;
  }
  const trigger = document.activeElement;
  setScopeBusy("backup-repo", backupCenterView, true);
  busyFocusTarget = trigger;
  backupRepoInlineStatus.set(repo.id, { tone: "info", text: `正在通过节点 ${backupAgentName(agentID)} 扫描远端元数据…` });
  renderBackupCenterRepos();
  try {
    showStatus(`正在同步仓库「${repo.name || repo.id}」…`, false, "running");
    const payload = await sendPluginJSON(`api/backup/repositories/${encodeURIComponent(repo.id)}/sync`, {
      agent_id: agentID,
    });
    if (payload.backup_center) backupCenterState = payload.backup_center;
    const sync = payload.sync || {};
    const summary = `同步完成：新增 ${sync.added || 0} 条，已存在 ${sync.existing || 0} 条${sync.skipped ? `，跳过 ${sync.skipped} 条` : ""}。`;
    backupRepoInlineStatus.set(repo.id, { tone: "success", text: summary });
    renderBackupCenter();
    showStatus(`仓库「${repo.name || repo.id}」${summary}`, false);
  } catch (error) {
    backupRepoInlineStatus.set(repo.id, { tone: "error", text: error.message || "同步失败" });
    renderBackupCenterRepos();
    showStatus(`同步失败：${error.message}`, true);
  } finally {
    setScopeBusy("backup-repo", backupCenterView, false);
  }
};

const syncFilteredOrAllRepositories = async () => {
  if (isScopeBusy("backup-repo")) return;
  const repos = Array.isArray(backupCenterState.repositories) ? backupCenterState.repositories : [];
  if (!repos.length) {
    showStatus("尚未配置 S3 仓库，请先添加仓库。", true);
    return;
  }
  const targets = backupCenterFilters.repo
    ? repos.filter((repo) => repo.id === backupCenterFilters.repo)
    : repos;
  if (!targets.length) return;
  if (!onlineBackupAgents().length) {
    showStatus("当前没有在线节点可用于同步远端 S3 备份。", true);
    return;
  }
  const trigger = document.activeElement;
  setScopeBusy("backup-repo", backupCenterView, true);
  busyFocusTarget = trigger;
  let totalAdded = 0;
  let totalExisting = 0;
  let totalSkipped = 0;
  const failures = [];
  try {
    showStatus(`正在同步 ${targets.length} 个 S3 仓库…`, false, "running");
    for (const repo of targets) {
      try {
        const agentID = pickBackupExecutionAgent(repo.test_agent_id);
        const payload = await sendPluginJSON(`api/backup/repositories/${encodeURIComponent(repo.id)}/sync`, {
          agent_id: agentID,
        });
        if (payload.backup_center) backupCenterState = payload.backup_center;
        const sync = payload.sync || {};
        totalAdded += Number(sync.added || 0);
        totalExisting += Number(sync.existing || 0);
        totalSkipped += Number(sync.skipped || 0);
        backupRepoInlineStatus.set(repo.id, {
          tone: "success",
          text: `同步完成：新增 ${sync.added || 0} 条，已存在 ${sync.existing || 0} 条${sync.skipped ? `，跳过 ${sync.skipped} 条` : ""}。`,
        });
      } catch (error) {
        failures.push(`${repo.name || repo.id}：${error.message}`);
        backupRepoInlineStatus.set(repo.id, { tone: "error", text: error.message || "同步失败" });
      }
    }
    renderBackupCenter();
    if (failures.length) {
      showStatus(`部分仓库同步失败（${failures.join("；")}）。已新增 ${totalAdded} 条快照。`, true, "partial");
    } else {
      showStatus(`同步完成：新增 ${totalAdded} 条，已存在 ${totalExisting} 条${totalSkipped ? `，跳过 ${totalSkipped} 条` : ""}。`, false);
    }
  } finally {
    setScopeBusy("backup-repo", backupCenterView, false);
  }
};

const setDefaultBackupRepository = async (repo) => {
  if (isScopeBusy("backup-repo") || !repo || repo.is_default) return;
  const trigger = document.activeElement;
  setScopeBusy("backup-repo", backupCenterView, true);
  busyFocusTarget = trigger;
  try {
    const payload = await sendPluginJSON("api/backup/repositories", {
      id: repo.id,
      name: repo.name,
      endpoint: repo.endpoint,
      region: repo.region || "",
      bucket: repo.bucket,
      prefix: repo.prefix || "",
      is_default: true,
      access_key_id: "",
      secret_access_key: "",
    });
    if (payload.backup_center) backupCenterState = payload.backup_center;
    renderBackupCenter();
    showStatus(`已将「${repo.name || repo.id}」设为默认备份仓库。`, false);
  } catch (error) {
    showStatus(error.message, true);
  } finally {
    setScopeBusy("backup-repo", backupCenterView, false);
  }
};

const deleteBackupRepository = async (repo) => {
  if (isScopeBusy("backup-repo") || !repo) return;
  const trigger = document.activeElement;
  const recordCount = Number(repo.record_count || 0);
  const recordWarning = recordCount > 0
    ? `\n警告：当前有 ${recordCount} 条本地备份记录仍引用该仓库。删除此仓库后，将无法通过该仓库恢复这些快照或删除其远端 S3 备份文件。`
    : "";
  setScopeBusy("backup-repo", backupCenterView, true);
  busyFocusTarget = trigger;
  try {
    if (!(await askConfirm({
      title: "删除 S3 备份仓库",
      body: `确认移除仓库「${repo.name || repo.id}」（${repo.endpoint} / ${repo.bucket}）？\n此操作会吊销该仓库凭证并从配置中移除，不会删除远端 S3 Bucket 中已有的备份文件。${recordWarning}`,
      confirm: "删除仓库",
      cancel: "取消",
      danger: true,
    }))) { showStatus("已取消，仓库未更改。", false); return; }
    const payload = await sendPluginDelete(`api/backup/repositories/${encodeURIComponent(repo.id)}`);
    if (payload.backup_center) backupCenterState = payload.backup_center;
    backupRepoInlineStatus.delete(repo.id);
    renderBackupCenter();
    showStatus(`已删除 S3 仓库「${repo.name || repo.id}」。`, false);
  } catch (error) {
    showStatus(error.message, true);
  } finally {
    setScopeBusy("backup-repo", backupCenterView, false);
  }
};

const renderBackupCenterSnapshots = () => {
  if (!backupSnapshotsPanel) return;
  backupSnapshotsPanel.replaceChildren();
  const repos = Array.isArray(backupCenterState.repositories) ? backupCenterState.repositories : [];
  const records = Array.isArray(backupCenterState.records) ? backupCenterState.records : [];

  if (backupCenterState.records_error) {
    const err = document.createElement("p");
    err.className = "resource-error";
    err.setAttribute("role", "alert");
    err.textContent = backupCenterState.records_error;
    backupSnapshotsPanel.append(err);
  }

  const toolbar = document.createElement("div");
  toolbar.className = "backup-snapshots-toolbar";

  const searchWrap = document.createElement("div");
  searchWrap.className = "backup-snapshots-search";
  const searchIcon = document.createElement("span");
  searchIcon.className = "backup-snapshots-search__icon";
  searchIcon.append(iconNode("search"));
  const searchInputEl = document.createElement("input");
  searchInputEl.id = "backup-snapshot-search";
  searchInputEl.className = "ui-input";
  searchInputEl.type = "search";
  searchInputEl.placeholder = "搜索应用 ID、备注、仓库或节点…";
  searchInputEl.setAttribute("aria-label", "搜索备份快照");
  searchInputEl.value = backupCenterFilters.query;
  searchWrap.append(searchIcon, searchInputEl);

  const filters = document.createElement("div");
  filters.className = "backup-snapshots-filters";

  const repoSelect = document.createElement("select");
  repoSelect.id = "backup-snapshot-repo-filter";
  repoSelect.className = "ui-select";
  repoSelect.setAttribute("aria-label", "按仓库筛选");
  const allRepoOpt = document.createElement("option");
  allRepoOpt.value = "";
  allRepoOpt.textContent = "全部 S3 仓库";
  repoSelect.append(allRepoOpt);
  repos.forEach((repo) => {
    const opt = document.createElement("option");
    opt.value = repo.id;
    opt.textContent = repo.name || repo.id;
    repoSelect.append(opt);
  });
  if (repos.some((r) => r.id === backupCenterFilters.repo)) repoSelect.value = backupCenterFilters.repo;
  else backupCenterFilters.repo = "";

  const appIDs = [...new Set(records.map((rec) => rec.app_id).filter(Boolean))].sort();
  const appSelect = document.createElement("select");
  appSelect.id = "backup-snapshot-app-filter";
  appSelect.className = "ui-select";
  appSelect.setAttribute("aria-label", "按应用筛选");
  const allAppOpt = document.createElement("option");
  allAppOpt.value = "";
  allAppOpt.textContent = "全部应用";
  appSelect.append(allAppOpt);
  appIDs.forEach((id) => {
    const sample = records.find((rec) => rec.app_id === id);
    const opt = document.createElement("option");
    opt.value = id;
    opt.textContent = sample && sample.app_exists === false ? `${id}（已删除）` : id;
    appSelect.append(opt);
  });
  if (appIDs.includes(backupCenterFilters.app)) appSelect.value = backupCenterFilters.app;
  else backupCenterFilters.app = "";

  const hasOnlineAgent = onlineBackupAgents().length > 0;
  const syncBtn = document.createElement("button");
  syncBtn.type = "button";
  syncBtn.id = "backup-center-sync-btn";
  syncBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
  syncBtn.disabled = !repos.length || !hasOnlineAgent;
  if (!hasOnlineAgent) syncBtn.title = "请选择或等待在线节点后再同步远端备份";
  syncBtn.append(iconNode("refresh"), document.createTextNode("同步远端备份"));
  syncBtn.addEventListener("click", () => syncFilteredOrAllRepositories());

  filters.append(repoSelect, appSelect, syncBtn);
  toolbar.append(searchWrap, filters);
  backupSnapshotsPanel.append(toolbar);

  const tableHost = document.createElement("div");
  backupSnapshotsPanel.append(tableHost);

  const paintFilteredSnapshots = () => {
    tableHost.replaceChildren();
    const q = backupCenterFilters.query.trim().toLocaleLowerCase();
    const filtered = records.filter((rec) => {
      if (backupCenterFilters.repo && rec.repository_id !== backupCenterFilters.repo) return false;
      if (backupCenterFilters.app && rec.app_id !== backupCenterFilters.app) return false;
      if (q) {
        const hay = [
          rec.app_id,
          rec.note,
          rec.repository_name,
          rec.repository_id,
          rec.origin_agent_id,
          backupAgentName(rec.origin_agent_id),
          rec.object_key,
        ].filter(Boolean).join(" ").toLocaleLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });

    if (filtered.length) {
      tableHost.append(renderSnapshotTable(filtered, { showAppColumn: true }));
      return;
    }

    if (!repos.length && !records.length) {
      const empty = document.createElement("section");
      empty.className = "ui-empty";
      const icon = document.createElement("span");
      icon.className = "ui-empty__icon";
      icon.append(iconNode("cloud", "ui-icon ui-icon--lg"));
      const title = document.createElement("h3");
      title.className = "ui-empty__title";
      title.textContent = "先添加一个 S3 备份仓库";
      const desc = document.createElement("p");
      desc.className = "ui-empty__desc";
      desc.textContent = "配置 S3 仓库后即可备份任意应用，或从现有 Bucket 同步历史快照实现灾备恢复。";
      const actions = document.createElement("div");
      actions.className = "ui-empty__actions";
      const addBtn = document.createElement("button");
      addBtn.type = "button";
      addBtn.className = "ui-btn";
      addBtn.append(iconNode("plus"), document.createTextNode("添加 S3 仓库"));
      addBtn.addEventListener("click", () => openBackupRepoDialog(null));
      actions.append(addBtn);
      empty.append(icon, title, desc, actions);
      tableHost.append(empty);
      return;
    }

    const empty = document.createElement("p");
    empty.className = "hint backup-empty";
    empty.textContent = records.length
      ? "没有匹配当前筛选条件的备份快照。"
      : "当前还没有备份快照，可在应用详情的「备份」页发起备份，或点击上方「同步远端备份」导入 S3 已有快照。";
    tableHost.append(empty);
  };

  searchInputEl.addEventListener("input", () => {
    backupCenterFilters.query = searchInputEl.value;
    paintFilteredSnapshots();
  });
  repoSelect.addEventListener("change", () => {
    backupCenterFilters.repo = repoSelect.value;
    paintFilteredSnapshots();
  });
  appSelect.addEventListener("change", () => {
    backupCenterFilters.app = appSelect.value;
    paintFilteredSnapshots();
  });
  paintFilteredSnapshots();
};

const renderBackupCenterRepos = () => {
  if (!backupReposPanel) return;
  backupReposPanel.replaceChildren();
  const repos = Array.isArray(backupCenterState.repositories) ? backupCenterState.repositories : [];

  if (!repos.length) {
    const empty = document.createElement("section");
    empty.className = "ui-empty";
    const icon = document.createElement("span");
    icon.className = "ui-empty__icon";
    icon.append(iconNode("cloud", "ui-icon ui-icon--lg"));
    const title = document.createElement("h3");
    title.className = "ui-empty__title";
    title.textContent = "还没有 S3 备份仓库";
    const desc = document.createElement("p");
    desc.className = "ui-empty__desc";
    desc.textContent = "支持最多 16 个命名 S3 仓库（AWS S3、Cloudflare R2、MinIO、内网 HTTP S3 等），凭证按仓库独立隔离。";
    const actions = document.createElement("div");
    actions.className = "ui-empty__actions";
    const addBtn = document.createElement("button");
    addBtn.type = "button";
    addBtn.className = "ui-btn";
    addBtn.append(iconNode("plus"), document.createTextNode("添加第一个 S3 仓库"));
    addBtn.addEventListener("click", () => openBackupRepoDialog(null));
    actions.append(addBtn);
    empty.append(icon, title, desc, actions);
    backupReposPanel.append(empty);
    return;
  }

  const grid = document.createElement("div");
  grid.className = "backup-repo-grid";
  repos.forEach((repo) => {
    const card = document.createElement("article");
    card.className = "ui-card backup-repo-card";
    card.dataset.repoId = repo.id;
    card.dataset.default = repo.is_default ? "true" : "false";

    const head = document.createElement("div");
    head.className = "backup-repo-card__head";
    const identity = document.createElement("div");
    identity.className = "backup-repo-card__identity";
    const name = document.createElement("strong");
    name.textContent = repo.name || repo.id;
    const idCode = document.createElement("code");
    idCode.textContent = repo.id;
    identity.append(name, idCode);

    const badges = document.createElement("div");
    badges.className = "backup-repo-card__badges";
    if (repo.is_default) {
      const defBadge = document.createElement("span");
      defBadge.className = "ui-badge ui-badge--info ui-badge--plain";
      defBadge.textContent = "默认仓库";
      badges.append(defBadge);
    }
    if (repo.plaintext_http) {
      const httpBadge = document.createElement("span");
      httpBadge.className = "ui-badge ui-badge--warning ui-badge--plain";
      httpBadge.textContent = "内网 HTTP 明文";
      badges.append(httpBadge);
    }
    const credBadge = document.createElement("span");
    credBadge.className = repo.credentials_configured
      ? "ui-badge ui-badge--success ui-badge--plain"
      : "ui-badge ui-badge--danger ui-badge--plain";
    credBadge.textContent = repo.credentials_configured ? "凭证已配置" : "缺少凭证";
    badges.append(credBadge);
    head.append(identity, badges);

    const meta = document.createElement("dl");
    meta.className = "backup-repo-meta";
    const addMeta = (label, value, mono = false) => {
      const dt = document.createElement("dt");
      dt.textContent = label;
      const dd = document.createElement("dd");
      if (mono) dd.className = "is-mono";
      dd.textContent = value;
      meta.append(dt, dd);
    };
    addMeta("端点", repo.endpoint || "—", true);
    addMeta("存储路径", `${repo.bucket || ""}${repo.prefix ? `/${repo.prefix}` : ""}`, true);
    addMeta("Region", repo.region || "自动 / 留空");
    if (repo.test_agent_id) addMeta("测试连接节点", backupAgentName(repo.test_agent_id));
    addMeta("快照数", `${repo.record_count || 0} 条`);

    card.append(head, meta);

    const inlineState = backupRepoInlineStatus.get(repo.id);
    if (inlineState?.text) {
      const note = document.createElement("p");
      note.className = "backup-repo-inline-status";
      note.dataset.tone = inlineState.tone || "info";
      note.textContent = inlineState.text;
      card.append(note);
    }

    const hasOnlineAgent = onlineBackupAgents().length > 0;
    const actions = document.createElement("div");
    actions.className = "backup-repo-actions";
    const syncBtn = document.createElement("button");
    syncBtn.type = "button";
    syncBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
    syncBtn.dataset.repoAction = "sync";
    syncBtn.disabled = !hasOnlineAgent;
    if (!hasOnlineAgent) syncBtn.title = "请选择或等待在线节点";
    syncBtn.append(iconNode("refresh"), document.createTextNode("同步远端备份"));
    syncBtn.addEventListener("click", () => syncBackupRepository(repo));

    const testBtn = document.createElement("button");
    testBtn.type = "button";
    testBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
    testBtn.dataset.repoAction = "test";
    testBtn.disabled = !hasOnlineAgent;
    if (!hasOnlineAgent) testBtn.title = "请选择或等待在线节点";
    testBtn.append(iconNode("pulse"), document.createTextNode("测试连接"));
    testBtn.addEventListener("click", () => testSavedBackupRepository(repo));

    actions.append(syncBtn, testBtn);
    if (!repo.is_default) {
      const defBtn = document.createElement("button");
      defBtn.type = "button";
      defBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
      defBtn.dataset.repoAction = "set-default";
      defBtn.textContent = "设为默认";
      defBtn.addEventListener("click", () => setDefaultBackupRepository(repo));
      actions.append(defBtn);
    }

    const editBtn = document.createElement("button");
    editBtn.type = "button";
    editBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
    editBtn.dataset.repoAction = "edit";
    editBtn.textContent = "编辑";
    editBtn.addEventListener("click", () => openBackupRepoDialog(repo));

    const delBtn = document.createElement("button");
    delBtn.type = "button";
    delBtn.className = "ui-btn ui-btn--danger-soft ui-btn--sm";
    delBtn.dataset.repoAction = "delete";
    delBtn.textContent = "删除";
    delBtn.addEventListener("click", () => deleteBackupRepository(repo));

    actions.append(editBtn, delBtn);
    card.append(actions);
    grid.append(card);
  });
  backupReposPanel.append(grid);
};

const setBackupCenterTab = (tab) => {
  const valid = new Set(["snapshots", "repos", "schedules", "autoupdate", "notifications"]);
  backupCenterTab = valid.has(tab) ? tab : "snapshots";
  const s3Tab = isBackupCenterS3Tab(backupCenterTab);
  if (backupCenterTabs) {
    backupCenterTabs.querySelectorAll("[data-backup-tab]").forEach((button) => {
      const selected = button.dataset.backupTab === backupCenterTab;
      button.setAttribute("aria-selected", String(selected));
      button.tabIndex = selected ? 0 : -1;
    });
    const activeTabBtn = backupCenterTabs.querySelector(`[data-backup-tab="${backupCenterTab}"]`);
    if (activeTabBtn && backupCenterTabs.scrollWidth > backupCenterTabs.clientWidth + 1
      && typeof activeTabBtn.scrollIntoView === "function") {
      activeTabBtn.scrollIntoView({ block: "nearest", inline: "nearest" });
    }
    if (typeof syncTabScrollCues === "function") syncTabScrollCues(backupCenterTabs);
  }
  const schedulesPanel = document.querySelector("#backup-center-schedules");
  const autoupdatePanel = document.querySelector("#backup-center-autoupdate");
  const notificationsPanel = document.querySelector("#backup-center-notifications");
  if (backupSnapshotsPanel) backupSnapshotsPanel.hidden = backupCenterTab !== "snapshots";
  if (backupReposPanel) backupReposPanel.hidden = backupCenterTab !== "repos";
  if (schedulesPanel) schedulesPanel.hidden = backupCenterTab !== "schedules";
  if (autoupdatePanel) autoupdatePanel.hidden = backupCenterTab !== "autoupdate";
  if (notificationsPanel) notificationsPanel.hidden = backupCenterTab !== "notifications";
  if (backupRepoAdd) {
    backupRepoAdd.hidden = !s3Tab;
    const primary = backupCenterTab === "repos" || (backupCenterState.repositories || []).length === 0;
    backupRepoAdd.className = primary ? "ui-btn ui-btn--sm" : "ui-btn ui-btn--secondary ui-btn--sm";
  }
  syncBackupCenterAgentPicker();
  if ((backupCenterTab === "schedules" || backupCenterTab === "autoupdate") && typeof loadAutomationSchedules === "function") {
    loadAutomationSchedules();
  }
  if (backupCenterTab === "notifications" && typeof loadNotificationChannels === "function") {
    loadNotificationChannels();
  }
  if (view === "backup-center") syncLocation();
};

const renderBackupCenter = () => {
  syncBackupCenterAgentPicker();
  const repos = Array.isArray(backupCenterState.repositories) ? backupCenterState.repositories : [];
  const records = Array.isArray(backupCenterState.records) ? backupCenterState.records : [];
  if (backupCenterTabs) {
    const snapLabel = backupCenterTabs.querySelector('#backup-tab-snapshots > span');
    const repoLabel = backupCenterTabs.querySelector('#backup-tab-repos > span');
    if (snapLabel) {
      if (records.length > 0) snapLabel.dataset.count = String(records.length);
      else delete snapLabel.dataset.count;
    }
    if (repoLabel) {
      if (repos.length > 0) repoLabel.dataset.count = String(repos.length);
      else delete repoLabel.dataset.count;
    }
  }
  setBackupCenterTab(backupCenterTab);
  renderBackupCenterSnapshots();
  renderBackupCenterRepos();
};

const loadBackupCenter = async () => {
  const seq = ++backupCenterSeq;
  try {
    const payload = await panelJSON("api/backup/center");
    if (seq !== backupCenterSeq) return false;
    backupCenterState = payload.backup_center || { repositories: [], default_repository_id: "", records: [] };
    renderBackupCenter();
    if (typeof updateWorkspaceFreshness === "function") updateWorkspaceFreshness(new Date(), { section: "automation" });
    return true;
  } catch (error) {
    if (seq !== backupCenterSeq) return false;
    showStatus(error.message || "读取备份中心失败。", true);
    renderBackupCenter();
    return false;
  }
};

const openBackupCenter = async (tab = "snapshots") => {
  if (busy) return;
  if (view !== "backup-center" && !(await confirmLeaveEditor())) return;
  if (primarySection === "resources" && typeof resourcesView?.deactivate === "function") resourcesView.deactivate();
  if (primarySection === "activity" && typeof activityView?.deactivate === "function") activityView.deactivate();
  const fromDetail = view === "detail" && selectedAppID
    ? { appID: selectedAppID, section: detailSection || "overview" }
    : null;
  if (view !== "backup-center") backupCenterReturn = fromDetail;
  advanceNavigation();
  stopLogPolling();
  closeCreate();
  filesWorkspace.unbind();
  view = "backup-center";
  primarySection = "automation";
  syncPrimaryNavUI();
  const validBackupTabs = new Set(["snapshots", "repos", "schedules", "autoupdate", "notifications"]);
  backupCenterTab = validBackupTabs.has(tab) ? tab : "snapshots";
  if (sectionResourcesEl) sectionResourcesEl.hidden = true;
  if (sectionActivityEl) sectionActivityEl.hidden = true;
  syncDeployToggleVisibility();
  if (workspaceNode) workspaceNode.hidden = true;
  if (contextNode) contextNode.hidden = true;
  if (engineGuide) engineGuide.hidden = true;
  if (workspaceStaleNode) workspaceStaleNode.hidden = true;
  if (backupCenterView) backupCenterView.hidden = false;
  if (typeof renderWorkspaceFreshness === "function") renderWorkspaceFreshness();
  syncLocation();
  renderBackupCenter();
  backupCenterTitle?.focus();
  await loadBackupCenter();
};

const leaveBackupCenter = async () => {
  if (busy || view !== "backup-center") return;
  advanceNavigation();
  const returnTo = backupCenterReturn;
  backupCenterReturn = null;
  view = "list";
  primarySection = "apps";
  syncPrimaryNavUI();
  if (backupCenterView) backupCenterView.hidden = true;
  if (returnTo && selectedAgentID) {
    restoreTarget = { app: returnTo.appID, section: returnTo.section };
  }
  syncLocation();
  try {
    await renderWorkspace();
  } catch (error) {
    showStatus(error.message, true);
  }
};

const openAutomationDefault = () => setPrimarySection("automation", { tab: "snapshots" });
if (backupCenterRefresh) {
  backupCenterRefresh.addEventListener("click", () => {
    if (busy) return;
    if (backupCenterTab === "schedules" || backupCenterTab === "autoupdate") {
      loadAutomationSchedules();
    } else if (backupCenterTab === "notifications") {
      if (typeof loadNotificationChannels === "function") loadNotificationChannels();
    } else {
      loadBackupCenter();
    }
  });
}
if (backupRepoAdd) {
  backupRepoAdd.addEventListener("click", () => { if (!busy) openBackupRepoDialog(null); });
}
if (backupCenterAgent) {
  backupCenterAgent.addEventListener("change", () => {
    backupCenterAgentOverride = backupCenterAgent.value || "";
  });
}
if (backupCenterTabs) {
  backupCenterTabs.querySelectorAll("[data-backup-tab]").forEach((button) => {
    button.addEventListener("click", () => setBackupCenterTab(button.dataset.backupTab));
  });
}
if (backupRepoClose) backupRepoClose.addEventListener("click", closeBackupRepoDialog);
if (backupRepoCancel) backupRepoCancel.addEventListener("click", closeBackupRepoDialog);
if (backupRepoDialog) {
  backupRepoDialog.addEventListener("cancel", (event) => {
    event.preventDefault();
    closeBackupRepoDialog();
  });
}
if (backupRepoName) {
  backupRepoName.addEventListener("input", () => {
    clearFieldFeedback(backupRepoName);
    if (!backupRepoEditingID && !backupRepoIdTouched && backupRepoID) {
      backupRepoID.value = slugifyRepoID(backupRepoName.value);
    }
  });
}
if (backupRepoID) {
  backupRepoID.addEventListener("input", () => {
    backupRepoIdTouched = true;
    clearFieldFeedback(backupRepoID);
  });
}
if (backupRepoEndpoint) {
  backupRepoEndpoint.addEventListener("input", () => {
    clearFieldFeedback(backupRepoEndpoint);
    syncRepoHttpWarning();
  });
}
if (backupRepoBucket) {
  backupRepoBucket.addEventListener("input", () => clearFieldFeedback(backupRepoBucket));
}
if (backupRepoTest) {
  backupRepoTest.addEventListener("click", () => testBackupRepositoryForm());
}
if (backupRepoForm) {
  backupRepoForm.addEventListener("submit", (event) => {
    event.preventDefault();
    saveBackupRepositoryForm();
  });
}
