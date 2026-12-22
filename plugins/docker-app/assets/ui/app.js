// docker-app unified deploy task flow, template assistant, multi-service wizard, 4-section workbench & boot.
if (window.NREUI && window.NREUI.i18n && typeof window.NREUI.i18n.registerPhrases === "function") {
  window.NREUI.i18n.registerPhrases(window.DockerAppI18n || { exact: {}, patterns: [] });
}
const deployProgress = document.querySelector("#deploy-progress");
const deployProgressTitle = document.querySelector("#deploy-progress-title");
const deployProgressPhase = document.querySelector("#deploy-progress-phase");
const deployProgressMeta = document.querySelector("#deploy-progress-meta");
const deployProgressLog = document.querySelector("#deploy-progress-log");
const deployProgressHide = document.querySelector("#deploy-progress-hide");
const deployProgressCancel = document.querySelector("#deploy-progress-cancel");
const deployProgressClose = document.querySelector("#deploy-progress-close");
let deployWatch = null;
let deployStartedAt = 0;
let deployPollTimer = 0;
let deployTickTimer = 0;
let deployFailures = 0;
let deployPollInFlight = false;
let deployMinimized = false;
const deployTerminalPhase = (phase) => phase === "succeeded" || phase === "failed" || phase === "cancelled";
const releaseDeployBusy = (watch) => {
  if (watch && watch.ownsBusy) {
    watch.ownsBusy = false;
    setScopeBusy(watch.scope || (watch.updating ? "compose" : "create"), watch.form || null, false);
    if (watch.id) setAppBusy(watch.id, false);
  }
};
const deployElapsed = () => {
  const seconds = Math.max(0, Math.floor((Date.now() - deployStartedAt) / 1000));
  const minutes = Math.floor(seconds / 60);
  const rest = seconds % 60;
  return minutes ? `已进行 ${minutes} 分 ${String(rest).padStart(2, "0")} 秒` : `已进行 ${rest} 秒`;
};
const deployPollDelayMs = (failures) => {
  if (!failures || failures <= 0) return deployMinimized ? 1500 : 1000;
  return Math.min(10000, 1500 * Math.pow(2, Math.min(failures, 3)));
};
const stopDeployTick = () => {
  if (deployTickTimer) {
    clearInterval(deployTickTimer);
    deployTickTimer = 0;
  }
};
const startDeployTick = () => {
  stopDeployTick();
  if (!deployWatch || deployTerminalPhase(deployWatch.phase)) return;
  if (deployProgressMeta) deployProgressMeta.textContent = deployElapsed();
  deployTickTimer = setInterval(() => {
    if (!deployWatch || deployTerminalPhase(deployWatch.phase)) {
      stopDeployTick();
      return;
    }
    if (deployProgressMeta) deployProgressMeta.textContent = deployElapsed();
  }, 1000);
};
const syncDeployActivityTask = (watch, deploy) => {
  if (!watch || !watch.taskID || !deploy || !activityView || typeof activityView.updateTask !== "function") return;
  const terminal = deployTerminalPhase(deploy.phase);
  const patch = {
    stage: deploy.phase || "running",
    updated_at: new Date().toISOString(),
  };
  if (typeof deploy.logs === "string" && deploy.logs.trim()) {
    patch.log_tail = deploy.logs.slice(-4096);
  }
  if (terminal) {
    patch.status = deploy.phase === "succeeded"
      ? "succeeded"
      : deploy.phase === "cancelled"
        ? "canceled"
        : "failed";
    patch.cancelable = false;
    if (deploy.error) patch.error = deploy.error;
    patch.summary = deploy.phase === "succeeded"
      ? `部署应用 ${watch.id} 完成`
      : deploy.phase === "cancelled"
        ? `部署应用 ${watch.id} 已取消`
        : `部署应用 ${watch.id} 失败`;
  }
  activityView.updateTask(watch.taskID, patch);
};
const scheduleDeployPoll = (delayMs) => {
  clearTimeout(deployPollTimer);
  deployPollTimer = 0;
  if (!deployWatch || !deployWatch.accepted || deployTerminalPhase(deployWatch.phase)) return;
  if (document.hidden) return;
  const waitMs = typeof delayMs === "number" ? delayMs : deployPollDelayMs(deployFailures);
  deployPollTimer = setTimeout(pollDeploy, waitMs);
};
const renderDeployProgress = (deploy) => {
  if (!deployProgress || !deploy) return;
  const terminal = deployTerminalPhase(deploy.phase);
  deployProgressTitle.textContent = deploy.phase === "succeeded" ? "部署完成" : deploy.phase === "failed" ? "部署失败" : deploy.phase === "cancelled" ? "部署已停止" : `正在部署 ${deployWatch?.id || ""}`.trim();
  deployProgressPhase.textContent = deploy.error || deploy.message || "";
  deployProgressMeta.textContent = deployElapsed();
  const shell = deployProgressLog.parentElement;
  const nearEnd = !shell || shell.scrollHeight - shell.scrollTop - shell.clientHeight <= 48;
  const incomingLogs = typeof deploy.logs === "string" && deploy.logs.trim() ? deploy.logs : "";
  if (incomingLogs && deployWatch && deployWatch.accepted && deploy.phase !== "preparing") {
    deployWatch.lastLogs = incomingLogs;
  }
  const fallbackLog = deploy.phase === "preparing" ? "等待部署日志…" : "还没有日志。镜像开始拉取后，进度会出现在这里。";
  const displayLogs = incomingLogs || (deployWatch?.accepted ? deployWatch.lastLogs : "") || fallbackLog;
  deployProgressLog.textContent = displayLogs;
  if (nearEnd && shell) shell.scrollTop = shell.scrollHeight;
  deployProgressHide.hidden = terminal || !deployWatch?.accepted;
  deployProgressCancel.hidden = terminal || !deployWatch?.accepted;
  deployProgressClose.hidden = !terminal;
  if (terminal) stopDeployTick();
  syncDeployActivityTask(deployWatch, deploy);
};
const stopDeployWatch = () => {
  clearTimeout(deployPollTimer);
  deployPollTimer = 0;
  stopDeployTick();
  deployMinimized = false;
  if (statusNode) delete statusNode.dataset.deploy;
};
const showDeployDialog = () => {
  if (!deployProgress) return;
  deployMinimized = false;
  if (!deployProgress.open) deployProgress.showModal();
  if (statusNode) delete statusNode.dataset.deploy;
  startDeployTick();
  if (deployWatch?.accepted && !deployTerminalPhase(deployWatch.phase) && !deployPollTimer && !deployPollInFlight) {
    deployFailures = 0;
    scheduleDeployPoll(300);
  }
};
const openDeployTaskModal = (task) => {
  if (!task || !deployProgress) return;
  if (deployWatch && deployWatch.id === task.app_id && (!task.id || !deployWatch.taskID || deployWatch.taskID === task.id)) {
    showDeployDialog();
    return;
  }
  const statusMap = {
    succeeded: "succeeded",
    failed: "failed",
    canceled: "cancelled",
    cancelled: "cancelled",
  };
  const phase = statusMap[task.status] || task.stage || "pulling";
  stopDeployWatch();
  deployStartedAt = task.started_at ? (Date.parse(task.started_at) || Date.now()) : Date.now();
  deployFailures = 0;
  deployWatch = {
    id: task.app_id || "",
    agent_id: task.agent_id || selectedAgentID,
    taskID: task.id || "",
    accepted: true,
    reconnected: true,
    updating: true,
    form: null,
    phase,
    lastLogs: task.log_tail || "",
    ownsBusy: false,
  };
  renderDeployProgress({
    phase,
    message: task.error || task.summary || "",
    logs: task.log_tail || "",
    error: task.error || "",
  });
  showDeployDialog();
};
const hideDeployDialog = () => {
  if (deployWatch && !deployWatch.accepted && !deployTerminalPhase(deployWatch.phase)) return;
  if (deployProgress?.open) deployProgress.close();
  if (!deployWatch || deployTerminalPhase(deployWatch.phase)) return;
  deployMinimized = true;
  if (statusNode) statusNode.dataset.deploy = "active";
  showStatus(`正在部署 ${deployWatch.id}，点击查看进度`, false, "running");
  if (activityView && typeof activityView.expandDock === "function") {
    activityView.expandDock();
  }
  releaseDeployBusy(deployWatch);
};
const finishDeployWatch = async (deploy, updating, watch = deployWatch) => {
  if (watch && deployWatch !== watch) return;
  const activeWatch = watch || deployWatch;
  if (activeWatch?.finished) return;
  if (activeWatch) {
    activeWatch.finished = true;
    activeWatch.phase = deploy.phase;
  }
  stopDeployWatch();
  renderDeployProgress(deploy);
  const form = activeWatch?.form;
  const draft = updating ? composeDraft : createDraft;
  releaseDeployBusy(activeWatch);
  const deployedID = activeWatch?.id || "";
  const sameFormContext = updating
    ? Boolean(
        view === "detail" &&
        deployedID &&
        detailApp?.id === deployedID &&
        (composeFilledFor === deployedID || composeDraftOwner === `${detailApp.agent_id}/${deployedID}`)
      )
    : Boolean(deployedID && createPanel && !createPanel.hidden && createForm?.elements?.id?.value?.trim() === deployedID);
  if (deploy.phase === "succeeded") {
    const pendingIngress = !updating ? activeWatch?.pendingIngress : null;
    const pendingMeta = !updating ? activeWatch?.pendingMeta : null;
    // The persisted configuration becomes the draft baseline before any fallible refresh.
    if (sameFormContext) {
      draft.capture();
      updateDraftIndicators();
      if (updating) composeFilledFor = "";
      else closeCreate();
      showFormFeedback(form, "已保存。", "succeeded");
    }
    showStatus(updating ? "已更新应用。" : "已部署应用。", false);
    let metaRestoreFailed = false;
    if (pendingMeta && deployedID) {
      try {
        await sendPluginJSON(`api/apps/${encodeURIComponent(deployedID)}/meta`, pendingMeta, { method: "PUT" });
      } catch (_) {
        metaRestoreFailed = true;
      }
    }
    let ingressOutcome = null;
    if (pendingIngress && deployedID && typeof applyOneStopIngressAfterDeploy === "function") {
      ingressOutcome = await applyOneStopIngressAfterDeploy(deployedID, pendingIngress);
    }
    try {
      const refreshed = await renderWorkspace();
      if (refreshed === false) throw new Error("节点或详情未能刷新");
      if (ingressOutcome) {
        showStatus(ingressOutcome.message, ingressOutcome.error, ingressOutcome.state);
      } else if (metaRestoreFailed) {
        showStatus("应用已部署，但元信息还原失败，可在应用详情中手动编辑。", true, "partial");
      } else {
        showStatus(updating ? "已更新应用。" : "已部署应用。", false);
      }
    } catch (refreshError) {
      showStatus(`${updating ? "应用已更新" : "应用已部署"}，但列表刷新失败：${refreshError.message}`, true, "partial");
      if (sameFormContext) {
        showFormFeedback(form, "操作已完成，但页面刷新失败。请稍后刷新，无需重复提交。", "partial");
      }
    }
    return;
  }
  if (deploy.phase === "cancelled") {
    if (sameFormContext) showFormFeedback(form, "已停止部署，输入已保留。", "cancelled");
    showStatus("已停止部署。", false, "cancelled");
    return;
  }
  const message = deploy.error || deploy.message || "部署失败";
  if (sameFormContext) showFormFeedback(form, message);
  showStatus(message, true);
};
const pollDeploy = async () => {
  const watch = deployWatch;
  if (!watch || !watch.accepted || deployTerminalPhase(watch.phase)) return;
  if (deployPollInFlight) return;
  deployPollTimer = 0;
  if (document.hidden) return;
  deployPollInFlight = true;
  try {
    const payload = await sendPluginJSON("api/deploy-jobs", { action: "status", id: watch.id, agent_id: watch.agent_id });
    if (deployWatch !== watch || deployTerminalPhase(watch.phase)) return;
    deployFailures = 0;
    const deploy = payload.deploy || {};
    watch.phase = deploy.phase;
    renderDeployProgress(deploy);
    if (deployTerminalPhase(deploy.phase)) {
      await finishDeployWatch(deploy, watch.updating, watch);
      return;
    }
  } catch (error) {
    if (deployWatch !== watch || deployTerminalPhase(watch.phase)) return;
    deployFailures += 1;
    if (deployProgressPhase) {
      deployProgressPhase.textContent = deployFailures >= 3
        ? "暂时读不到进度。部署可能仍在节点上继续。"
        : `正在重试读取进度… ${error.message || ""}`.trim();
    }
    if (deployFailures >= 3) {
      if (deployProgressClose) deployProgressClose.hidden = false;
      releaseDeployBusy(watch);
    }
  } finally {
    deployPollInFlight = false;
  }
  if (deployWatch === watch && !deployTerminalPhase(watch.phase)) {
    scheduleDeployPoll();
  }
};
if (deployProgress) {
  deployProgress.addEventListener("cancel", (event) => {
    event.preventDefault();
    if (deployWatch && !deployWatch.accepted && !deployTerminalPhase(deployWatch.phase)) return;
    hideDeployDialog();
  });
  deployProgressHide?.addEventListener("click", hideDeployDialog);
  deployProgressClose?.addEventListener("click", () => {
    if (deployWatch && !deployTerminalPhase(deployWatch.phase)) {
      hideDeployDialog();
      return;
    }
    deployProgress.close();
  });
  deployProgressCancel?.addEventListener("click", async () => {
    const watch = deployWatch;
    if (!watch || deployTerminalPhase(watch.phase)) return;
    deployProgressCancel.disabled = true;
    try {
      const payload = await sendPluginJSON("api/deploy-jobs", { action: "cancel", id: watch.id, agent_id: watch.agent_id });
      if (deployWatch !== watch || deployTerminalPhase(watch.phase)) return;
      await finishDeployWatch(payload.deploy || { phase: "cancelled", message: "已停止这次部署。" }, watch.updating, watch);
    } catch (error) {
      if (deployWatch === watch && deployProgressPhase) deployProgressPhase.textContent = error.message;
    } finally {
      deployProgressCancel.disabled = false;
    }
  });
  statusNode?.addEventListener("click", () => {
    if (statusNode.dataset.deploy === "active") showDeployDialog();
  });
  document.addEventListener("visibilitychange", () => {
    if (!deployWatch || deployTerminalPhase(deployWatch.phase)) return;
    if (document.hidden) {
      clearTimeout(deployPollTimer);
      deployPollTimer = 0;
      return;
    }
    if (deployProgressMeta) deployProgressMeta.textContent = deployElapsed();
    if (deployWatch.accepted && !deployPollTimer && !deployPollInFlight) {
      scheduleDeployPoll(300);
    }
  });
}
const submitCompose = async (form, updating) => {
  if (busy || (updating && !detailApp)) return;
  clearFormFieldFeedback(form);
  const invalidFields = Array.from(form.elements).filter((field) => field.willValidate && (!field.checkValidity() || (field.required && !field.value.trim())));
  if (invalidFields.length) {
    invalidFields.forEach((field) => showFieldFeedback(field, fieldErrorMessage(field)));
    showFormFeedback(form, invalidFields.length === 1 ? fieldErrorMessage(invalidFields[0]) : "请补全标出的必填字段后再提交。");
    invalidFields[0].focus();
    return;
  }
  const data = new FormData(form);
  const usingCreateSelect = !updating && createAgentWrap && !createAgentWrap.hidden && createAgentSelect;
  const targetAgentID = updating
    ? effectiveAgentIDFor(detailApp)
    : (usingCreateSelect ? String(createAgentSelect.value || "").trim() : selectedAgentID);
  if (usingCreateSelect && !targetAgentID) {
    showFormFeedback(form, "请选择部署节点。", "failed");
    createAgentSelect.focus();
    return;
  }
  const nextApp = {
    id: updating ? detailApp.id : String(data.get("id") || "").trim(),
    agent_id: targetAgentID,
    compose: String(data.get("compose") || ""),
    env: String(data.get("env") || ""),
    auto_update: data.get("auto_update") === "on",
  };
  if (deployWatch && !deployTerminalPhase(deployWatch.phase)) {
    if (nextApp.id === deployWatch.id && nextApp.agent_id === deployWatch.agent_id) {
      showDeployDialog();
      return;
    }
    const activeMsg = `应用 ${deployWatch.id} 正在部署中，请等待当前部署完成或先停止后再部署其他应用。`;
    showFormFeedback(form, activeMsg);
    showStatus(activeMsg, true);
    showDeployDialog();
    return;
  }
  if (!updating && cloneSourceID) {
    if (nextApp.id === cloneSourceID) {
      const msg = "克隆应用必须输入与原应用不同的新应用 ID。";
      if (idInput) showFieldFeedback(idInput, msg);
      showFormFeedback(form, msg);
      idInput?.focus();
      return;
    }
    if (lastApps.some((item) => item && item.id === nextApp.id)) {
      const msg = `应用 ID「${nextApp.id}」已存在，请填写新的应用 ID。`;
      if (idInput) showFieldFeedback(idInput, msg);
      showFormFeedback(form, msg);
      idInput?.focus();
      return;
    }
  }
  const scope = updating ? "compose" : "create";
  if (isScopeBusy(scope) || (updating && isAppBusyLocal(nextApp.id))) return;
  setScopeBusy(scope, form, true, false);
  if (updating && nextApp.id) setAppBusy(nextApp.id, true, false);
  let submitOwnsBusy = true;
  const releaseSubmitBusy = () => {
    if (!submitOwnsBusy) return;
    submitOwnsBusy = false;
    setScopeBusy(scope, form, false);
    if (updating && nextApp.id) setAppBusy(nextApp.id, false);
  };
  showFormFeedback(form, updating ? "正在保存 Compose…" : "正在部署应用…", "running");
  let currentWatch = null;
  try {
    let targetReady = false;
    if (updating) {
      targetReady = isAppNodeReady(detailApp);
    } else if (usingCreateSelect) {
      const agent = agentByID(targetAgentID);
      if (targetAgentID && isAgentOnline(agent)) {
        let engine = cachedEngine(targetAgentID);
        if (!engine) {
          engine = (!isFleetMode() && targetAgentID === selectedAgentID && engineReady)
            ? { ready: true }
            : await probeEngine(targetAgentID);
        }
        targetReady = engine?.ready === true;
      }
    } else {
      targetReady = Boolean(selectedAgentID && agentOnline && engineReady);
    }
    if (!targetAgentID || !targetReady) {
      showFormFeedback(form, "当前节点无法部署，请检查节点状态。");
      releaseSubmitBusy();
      return;
    }
    const previewed = await sendPluginJSON("api/apps/preview", {
      id: nextApp.id,
      agent_id: nextApp.agent_id,
      compose: nextApp.compose,
      env: nextApp.env,
    });
    renderPreflight(scope, {
      yamlError: previewed.yaml_error || null,
      portConflicts: previewed.port_conflicts || [],
      lintFindings: previewed.lint_findings || [],
      engineCheck: previewed.compose_engine_check || null,
    });
    if (Array.isArray(previewed.variables) && envEditors[scope]) {
      envEditors[scope].renderVariables(previewed.variables);
    }
    if (previewed.compose_engine_check?.supported && previewed.compose_engine_check.valid === false) {
      const engineMsg = previewed.compose_engine_check.message
        ? `Docker Compose 引擎校验未通过：${previewed.compose_engine_check.message}`
        : "Docker Compose 引擎校验未通过，请修正配置后重试。";
      showFormFeedback(form, engineMsg);
      showStatus(engineMsg, true);
      releaseSubmitBusy();
      return;
    }
    if (updating && !(await confirmComposeDiff(detailApp, nextApp))) {
      showFormFeedback(form, "已取消，输入已保留。", "cancelled");
      releaseSubmitBusy();
      return;
    }
    if (!(await confirmComposeRisk(previewed.preview, nextApp))) {
      showFormFeedback(form, "已取消，输入已保留。", "cancelled");
      releaseSubmitBusy();
      return;
    }
    const payload = { ...nextApp };
    if (previewed.preview?.digest) payload.confirm = previewed.preview.digest;
    const pendingIngress = !updating && typeof readOneStopIngressIntent === "function" ? readOneStopIngressIntent() : null;
    const pendingMeta = !updating && typeof readPendingBundleMeta === "function" ? readPendingBundleMeta() : null;
    stopDeployWatch();
    currentWatch = { ...payload, updating, form, scope, phase: "preparing", pendingIngress, pendingMeta, ownsBusy: true };
    submitOwnsBusy = false;
    deployWatch = currentWatch;
    deployStartedAt = Date.now();
    deployFailures = 0;
    deployMinimized = false;
    renderDeployProgress({ phase: "preparing", message: "正在连接节点…", logs: "" });
    showDeployDialog();
    const started = await sendPluginJSON("api/deploy-jobs", payload);
    if (deployWatch !== currentWatch) return;
    currentWatch.accepted = true;
    const deploy = started.deploy || { phase: "succeeded", message: "部署完成。", logs: started.error || "" };
    currentWatch.phase = deploy.phase;
    if (!deployTerminalPhase(deploy.phase)) {
      const serverTask = started.task && started.task.id ? started.task : {
        id: `deploy-${payload.id}-${Date.now()}`,
        kind: "app.deploy",
        source: "manual",
        status: "running",
        stage: deploy.phase || "pulling",
        app_id: payload.id,
        agent_id: payload.agent_id,
        summary: `部署应用 ${payload.id}`,
        log_tail: typeof deploy.logs === "string" ? deploy.logs.slice(-4096) : "",
        started_at: new Date().toISOString(),
        cancelable: true,
      };
      currentWatch.taskID = serverTask.id;
      trackAsyncTask(serverTask, {
        onComplete: async (done) => {
          if (deployWatch === currentWatch && !currentWatch.finished) {
            const phase = done.status === "succeeded" ? "succeeded" : done.status === "canceled" ? "cancelled" : "failed";
            await finishDeployWatch({
              phase,
              message: done.summary || "",
              error: done.error || "",
              logs: done.log_tail || currentWatch.lastLogs || "",
            }, updating, currentWatch);
          }
        },
      });
    } else if (started.task && started.task.id) {
      currentWatch.taskID = started.task.id;
    }
    renderDeployProgress(deploy);
    if (deployTerminalPhase(deploy.phase)) {
      await finishDeployWatch(deploy, updating, currentWatch);
      return;
    }
    scheduleDeployPoll(1000);
  } catch (error) {
    if (currentWatch && deployWatch !== currentWatch) {
      releaseDeployBusy(currentWatch);
      return;
    }
    if (
      error.yamlError
      || (Array.isArray(error.portConflicts) && error.portConflicts.length)
      || (Array.isArray(error.lintFindings) && error.lintFindings.length)
      || error.composeEngineCheck
    ) {
      renderPreflight(scope, {
        yamlError: error.yamlError || null,
        portConflicts: error.portConflicts || [],
        lintFindings: error.lintFindings || [],
        engineCheck: error.composeEngineCheck || null,
      });
    }
    showFormFeedback(form, error.message);
    showStatus(error.message, true);
    if (currentWatch && deployWatch === currentWatch) {
      if (!deployTerminalPhase(currentWatch.phase)) currentWatch.phase = "failed";
      stopDeployWatch();
      if (deployProgressPhase) deployProgressPhase.textContent = error.message;
      if (deployProgressHide) deployProgressHide.hidden = true;
      if (deployProgressCancel) deployProgressCancel.hidden = true;
      if (deployProgressClose) deployProgressClose.hidden = false;
      releaseDeployBusy(currentWatch);
    } else if (submitOwnsBusy) {
      releaseSubmitBusy();
    }
  }
};
[ [composeForm, true], [createForm, false] ].forEach(([form, updating]) => {
  form.noValidate = true;
  form.addEventListener("submit", (event) => { event.preventDefault(); submitCompose(form, updating); });
  form.addEventListener("input", (event) => {
    const field = event.target;
    if (field.form === form && field.getAttribute("aria-invalid") === "true") clearFieldFeedback(field);
  });
});
document.addEventListener("keydown", (event) => {
  if (!(event.ctrlKey || event.metaKey) || event.altKey || event.isComposing) return;
  if (event.key !== "s" && event.key !== "S") return;
  const filesEditor = document.querySelector("#files-editor");
  const filesTextPane = document.querySelector("#files-text-pane");
  if (filesEditor && !filesEditor.hidden && (!filesTextPane || !filesTextPane.hidden)) {
    event.preventDefault();
    if (!busy) document.querySelector("#files-save")?.click();
    return;
  }
  if (createPanel && !createPanel.hidden) {
    event.preventDefault();
    if (!busy) createForm?.requestSubmit();
    return;
  }
  if (view === "detail" && detailSection === "compose" && composeForm) {
    event.preventDefault();
    if (!busy) composeForm.requestSubmit();
  }
});

// ============================================================================
// v0.5.0 Console Workbench Orchestration (R2–R12)
// ============================================================================
const primaryNavBar = document.querySelector("#primary-nav-bar");
const primaryNav = document.querySelector("#primary-nav");
const primaryNavActivityBadge = document.querySelector("#primary-nav-activity-badge");
const workspaceFreshnessEl = document.querySelector("#workspace-freshness");
const sectionResourcesEl = document.querySelector("#section-resources");
const sectionActivityEl = document.querySelector("#section-activity");
const taskDockEl = document.querySelector("#task-dock");
const appGroupFilter = document.querySelector("#app-group-filter");
const appSortSelect = document.querySelector("#app-sort");
const viewModeSwitch = document.querySelector("#view-mode-switch");
const appTableWrap = document.querySelector("#app-table-wrap");
const appTableBody = document.querySelector("#app-table-body");

const inspectDialog = document.querySelector("#inspect-dialog");
const inspectContext = document.querySelector("#inspect-context");
const inspectBody = document.querySelector("#inspect-body");
const inspectClose = document.querySelector("#inspect-close");
const inspectDone = document.querySelector("#inspect-done");

const appMetaDialog = document.querySelector("#app-meta-dialog");
const appMetaForm = document.querySelector("#app-meta-form");
const appMetaFeedback = document.querySelector("#app-meta-feedback");
const appMetaClose = document.querySelector("#app-meta-close");
const appMetaCancel = document.querySelector("#app-meta-cancel");
let editingMetaApp = null;

const saveTemplateDialog = document.querySelector("#save-template-dialog");
const saveTemplateForm = document.querySelector("#save-template-form");
const saveTemplateFeedback = document.querySelector("#save-template-feedback");
const saveTemplateClose = document.querySelector("#save-template-close");
const saveTemplateCancel = document.querySelector("#save-template-cancel");
let saveTemplateSource = { compose: "", env: "" };
let customTemplatesCache = [];
let customTemplatesLoaded = false;
let customTemplatesLoading = false;
let customTemplatesFailed = false;

const ingressRetryBanner = document.querySelector("#ingress-retry-banner");
const ingressRetryCopy = document.querySelector("#ingress-retry-copy");
const ingressRetryBtn = document.querySelector("#ingress-retry-btn");
const ingressOpenTabBtn = document.querySelector("#ingress-open-tab");
const ingressRetryDismiss = document.querySelector("#ingress-retry-dismiss");
let failedIngressContext = null;

const createUnmanagedBanner = document.querySelector("#create-unmanaged-banner");
const createUnmanagedWarnings = document.querySelector("#create-unmanaged-warnings");
const createUnmanagedStopBtn = document.querySelector("#create-unmanaged-stop");
const createUnmanagedStopStatus = document.querySelector("#create-unmanaged-stop-status");
let activeUnmanagedImport = null;

const VIEW_MODE_KEY = "nre.docker-app.view_mode";
const LIST_PREFS_KEY = "nre.docker-app.list_prefs";
const VALID_SORT_MODES = ["attention", "name", "status", "cpu", "mem"];
let appViewMode = (() => {
  try {
    const saved = localStorage.getItem(VIEW_MODE_KEY);
    return saved === "table" ? "table" : (saved === "topology" ? "topology" : "cards");
  } catch (_err) {
    return "cards";
  }
})();
const loadListPrefs = () => {
  try {
    const raw = localStorage.getItem(LIST_PREFS_KEY);
    if (!raw) return { sortMode: "attention", sortDir: "asc", group: "all" };
    const parsed = JSON.parse(raw);
    if (!parsed || typeof parsed !== "object") return { sortMode: "attention", sortDir: "asc", group: "all" };
    const sortMode = VALID_SORT_MODES.includes(parsed.sortMode) ? parsed.sortMode : "attention";
    const sortDir = parsed.sortDir === "desc" ? "desc" : "asc";
    const group = typeof parsed.group === "string" && parsed.group.trim() ? parsed.group.trim() : "all";
    return { sortMode, sortDir, group };
  } catch (_err) {
    return { sortMode: "attention", sortDir: "asc", group: "all" };
  }
};
const initialListPrefs = loadListPrefs();
let appSortMode = initialListPrefs.sortMode;
let appSortDir = initialListPrefs.sortDir;
let savedAppGroupFilter = initialListPrefs.group;
if (appSortSelect) appSortSelect.value = appSortMode;
const saveListPrefs = () => {
  try {
    localStorage.setItem(LIST_PREFS_KEY, JSON.stringify({
      sortMode: appSortMode,
      sortDir: appSortDir,
      group: savedAppGroupFilter || "all",
    }));
  } catch (_err) { /* ignore storage errors */ }
};
let primarySection = "apps";
const sectionFreshness = {
  apps: null,
  resources: null,
  automation: null,
  activity: null,
};
let appStatsMap = new Map(); // key: `${agentID}/${appID}` -> AppStatsSnapshot
let nodeStatsStatus = new Map(); // key: agentID -> { available: boolean, supported: boolean, unsupportedReason: string, error: string }
let statsInFlight = false;
let statsAbortController = null;
let statsRequestSeq = 0;
let statsActiveTarget = "";

function renderWorkspaceFreshness() {
  if (!workspaceFreshnessEl) return;
  const entry = sectionFreshness[primarySection] || null;
  if (!entry || !entry.observedAt) {
    workspaceFreshnessEl.hidden = true;
    workspaceFreshnessEl.textContent = "";
    delete workspaceFreshnessEl.dataset.stale;
    return;
  }
  const timeText = formatCompactTime(entry.observedAt, { timeOnly: true, seconds: true });
  const tags = [];
  if (entry.stale) tags.push("缓存快照");
  if (entry.refreshing) tags.push("后台刷新中…");
  workspaceFreshnessEl.textContent = tags.length ? `上次同步 ${timeText} · ${tags.join(" · ")}` : `上次同步 ${timeText}`;
  workspaceFreshnessEl.dataset.stale = String(Boolean(entry.stale));
  workspaceFreshnessEl.hidden = false;
}

function updateWorkspaceFreshness(observedAt = null, staleOrOptions = false) {
  const opts = (staleOrOptions && typeof staleOrOptions === "object")
    ? staleOrOptions
    : { stale: Boolean(staleOrOptions) };
  const targetSection = opts.section || "apps";
  if (opts.clear) {
    sectionFreshness[targetSection] = null;
  } else {
    sectionFreshness[targetSection] = {
      observedAt: observedAt || new Date(),
      stale: Boolean(opts.stale),
      refreshing: Boolean(opts.refreshing),
    };
  }
  renderWorkspaceFreshness();
}

function syncTabScrollCues(navEl) {
  if (!navEl) return;
  const maxScroll = navEl.scrollWidth - navEl.clientWidth;
  if (maxScroll <= 2) {
    navEl.dataset.scrollLeft = "false";
    navEl.dataset.scrollRight = "false";
    return;
  }
  navEl.dataset.scrollLeft = String(navEl.scrollLeft > 4);
  navEl.dataset.scrollRight = String(navEl.scrollLeft < maxScroll - 4);
}

const bindScrollableTabNavs = () => {
  const navs = [
    primaryNav,
    backupCenterTabs,
    document.querySelector("#resources-tabs"),
    detailNav,
  ].filter(Boolean);
  navs.forEach((nav) => {
    nav.addEventListener("scroll", () => syncTabScrollCues(nav), { passive: true });
    syncTabScrollCues(nav);
  });
  window.addEventListener("resize", () => {
    navs.forEach((nav) => syncTabScrollCues(nav));
  }, { passive: true });
};
bindScrollableTabNavs();

function appStatsFor(app) {
  if (!app) return null;
  if (isFleetMode() && !isAppNodeReady(app)) return null;
  const key = `${app.agent_id || selectedAgentID || ""}/${app.id}`;
  return appStatsMap.get(key) || appStatsMap.get(`/${app.id}`) || null;
}

function appAggregateStats(app) {
  const snap = appStatsFor(app);
  if (!snap || !Array.isArray(snap.services) || !snap.services.length) return null;
  const avail = snap.services.filter((s) => s && s.available);
  if (!avail.length) return null;
  let cpu = 0;
  let memBytes = 0;
  let memLimit = 0;
  avail.forEach((s) => {
    cpu += Number(s.cpu_percent || 0);
    memBytes += Number(s.mem_usage_bytes || 0);
    memLimit += Number(s.mem_limit_bytes || 0);
  });
  const memPct = memLimit > 0 ? Math.min(100, (memBytes / memLimit) * 100) : Math.max(...avail.map((s) => Number(s.mem_percent || 0)), 0);
  return { cpu, memBytes, memLimit, memPct };
}

function buildMicroBar(label, pct, text) {
  const wrap = document.createElement("span");
  wrap.className = "micro-stat";
  const lbl = document.createElement("span");
  lbl.className = "micro-stat__label";
  lbl.textContent = label;
  const bar = document.createElement("span");
  bar.className = "micro-stat__bar";
  const fill = document.createElement("span");
  fill.className = "micro-stat__fill";
  const clamped = Math.max(0, Math.min(100, Number(pct || 0)));
  // Keep a minimal hairline indicator when active (> 0) so small values stay legible.
  fill.style.width = `${clamped > 0 && clamped < 4 ? 4 : clamped}%`;
  if (clamped >= 85) fill.dataset.level = "danger";
  else if (clamped >= 65) fill.dataset.level = "warn";
  bar.append(fill);
  const val = document.createElement("span");
  val.className = "micro-stat__value";
  val.textContent = text;
  wrap.append(lbl, bar, val);
  return wrap;
}

function renderAppMicroStats(host, app) {
  if (!host) return;
  host.replaceChildren();
  const agg = appAggregateStats(app);
  if (!agg) {
    const agentKey = app.agent_id || selectedAgentID || "";
    const nodeStatus = nodeStatsStatus.get(agentKey);
    if (app.status === "运行中" && (!isAppNodeReady(app) || nodeStatus?.available === false)) {
      if (nodeStatus && nodeStatus.supported === false) {
        const na = document.createElement("span");
        na.className = "micro-stat--na micro-stat-pill";
        na.textContent = "节点暂不支持实时指标";
        na.title = nodeStatus.error || "当前节点 Agent 版本较旧，升级 Agent 后可查看容器 CPU/内存指标。";
        host.append(na);
        host.hidden = false;
        return;
      }
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "micro-stat--na micro-stat-pill micro-stat-pill--retry";
      btn.append(iconNode("refresh"), document.createTextNode("指标暂不可用 · 重试"));
      btn.title = nodeStatus?.error || "获取容器资源指标失败，点击重试";
      btn.addEventListener("click", (event) => {
        event.stopPropagation();
        void hydrateAppStats(true);
      });
      host.append(btn);
      host.hidden = false;
      return;
    }
    host.hidden = true;
    return;
  }
  const keyPrefix = `${app.agent_id || selectedAgentID || ""}/${app.id}`;
  const cpuBar = buildMicroBar("CPU", agg.cpu, `${agg.cpu.toFixed(1)}%`);
  const memBar = buildMicroBar("MEM", agg.memPct, agg.memBytes > 0 ? formatFileSize(agg.memBytes) : `${agg.memPct.toFixed(1)}%`);
  if (statsRing && window.DockerAppUX) {
    const cpuSamples = statsRing.get(`${keyPrefix}:cpu`);
    if (cpuSamples.length >= 2) {
      const cpuSvg = window.DockerAppUX.renderSparklineSVG(cpuSamples, { width: 44, height: 14, tone: agg.cpu >= 80 ? "danger" : (agg.cpu >= 50 ? "warning" : "primary"), minPeak: 15 });
      if (cpuSvg) {
        const sp = document.createElement("span");
        sp.className = "micro-stat__spark";
        sp.innerHTML = cpuSvg;
        cpuBar.append(sp);
      }
    }
    const memSamples = statsRing.get(`${keyPrefix}:mem`);
    if (memSamples.length >= 2) {
      const memSvg = window.DockerAppUX.renderSparklineSVG(memSamples, { width: 44, height: 14, tone: agg.memPct >= 80 ? "danger" : (agg.memPct >= 50 ? "warning" : "accent"), minPeak: 64 });
      if (memSvg) {
        const sp = document.createElement("span");
        sp.className = "micro-stat__spark";
        sp.innerHTML = memSvg;
        memBar.append(sp);
      }
    }
  }
  host.append(cpuBar, memBar);
  host.hidden = false;
}

function renderServiceStatsRow(app, serviceName) {
  const snap = appStatsFor(app);
  const stat = snap?.services?.find((s) => s && s.service === serviceName) || null;
  const row = document.createElement("div");
  row.className = "overview-service-stats";
  if (!stat || !stat.available) {
    const agentKey = app?.agent_id || selectedAgentID || "";
    const nodeStatus = nodeStatsStatus.get(agentKey);
    const na = document.createElement("span");
    na.className = "micro-stat--na";
    na.textContent = nodeStatus?.supported === false ? "节点 Agent 暂不支持实时指标" : "暂无实时指标";
    if (nodeStatus?.error) na.title = nodeStatus.error;
    row.append(na);
    if (nodeStatus && nodeStatus.supported !== false && isAppNodeReady(app)) {
      const retry = document.createElement("button");
      retry.type = "button";
      retry.className = "ui-btn ui-btn--ghost ui-btn--sm overview-stats-retry";
      retry.append(iconNode("refresh"), document.createTextNode("重试获取"));
      retry.addEventListener("click", () => void hydrateAppStats(true));
      row.append(retry);
    }
    return row;
  }
  const memText = stat.mem_usage || (stat.mem_usage_bytes ? formatFileSize(stat.mem_usage_bytes) : `${(stat.mem_percent || 0).toFixed(1)}%`);
  row.append(
    buildMicroBar("CPU", stat.cpu_percent, `${Number(stat.cpu_percent || 0).toFixed(1)}%`),
    buildMicroBar("MEM", stat.mem_percent, memText),
  );
  const ioChips = [
    stat.net_io ? ["Net", stat.net_io] : null,
    stat.block_io ? ["Block", stat.block_io] : null,
    stat.pids > 0 ? ["PIDs", String(stat.pids)] : null,
  ].filter(Boolean);
  ioChips.forEach(([k, v]) => {
    const chip = document.createElement("span");
    chip.className = "overview-stat-chip";
    const keyEl = document.createElement("span");
    keyEl.className = "overview-stat-chip__k";
    keyEl.textContent = k;
    const valEl = document.createElement("span");
    valEl.className = "overview-stat-chip__v";
    valEl.textContent = v;
    chip.append(keyEl, valEl);
    row.append(chip);
  });
  return row;
}

function clearStatsForAgent(agentID) {
  const prefix = `${agentID}/`;
  for (const key of Array.from(appStatsMap.keys())) {
    if (key.startsWith(prefix)) {
      appStatsMap.delete(key);
      const appID = key.slice(prefix.length);
      if (appID) {
        const owner = lastApps.find((a) => a && a.id === appID);
        if (!owner || !owner.agent_id || owner.agent_id === agentID) {
          appStatsMap.delete(`/${appID}`);
        }
      }
    }
  }
}

// Metrics arrive after the inventory. Reorder existing nodes so filtering,
// expanded actions and keyboard focus survive without another stats read.
function syncMetricOrder() {
  if (appSortMode !== "cpu" && appSortMode !== "mem") return;
  const sorted = sortAppsByPreference(lastApps);
  if (sorted.every((app, index) => app === lastApps[index])) return;
  lastApps = sorted;
  const focused = document.activeElement;
  const reorder = (parent, key) => {
    if (!parent) return;
    const rows = new Map(Array.from(parent.children, (row) => [row.dataset[key], row]));
    let next = parent.firstElementChild;
    for (const app of sorted) {
      const row = rows.get(app.id);
      if (!row) continue;
      if (row === next) next = next.nextElementSibling;
      else if (parent.moveBefore) parent.moveBefore(row, next);
      else parent.insertBefore(row, next);
    }
  };
  reorder(listNode, "id");
  reorder(appTableBody, "appRow");
  if (focused?.isConnected && document.activeElement !== focused) focused.focus({ preventScroll: true });
}

function patchVisibleStatsUI() {
  syncMetricOrder();
  const byID = new Map(lastApps.map((app) => [app.id, app]));
  listNode?.querySelectorAll(".app-card").forEach((card) => {
    const app = byID.get(card.dataset.id);
    const slot = card.querySelector("[data-app-stats]");
    if (app && slot) renderAppMicroStats(slot, app);
  });
  if (appViewMode === "table") {
    appTableBody?.querySelectorAll("tr[data-app-row]").forEach((row) => {
      const app = byID.get(row.dataset.appRow);
      if (app) paintTableStats(row.querySelector(".micro-stats"), app);
    });
  }
  if (view === "detail" && detailSection === "overview" && detailApp) {
    renderOverview(detailApp);
  }
}

async function hydrateAppStats(forceRefresh = false) {
  if (document.visibilityState === "hidden") return;
  if (primarySection !== "apps") return;
  const targetKey = !isFleetMode() && selectedAgentID ? `agent:${selectedAgentID}` : "fleet";
  if (statsInFlight && !forceRefresh && statsActiveTarget === targetKey) return;
  if (statsAbortController) statsAbortController.abort();
  const controller = new AbortController();
  statsAbortController = controller;
  statsInFlight = true;
  statsActiveTarget = targetKey;
  const reqSeq = ++statsRequestSeq;
  const queriedAgents = !isFleetMode() && selectedAgentID
    ? [selectedAgentID]
    : Array.from(new Set(lastApps.map((a) => a?.agent_id).filter(Boolean)));
  try {
    const qs = new URLSearchParams();
    if (!isFleetMode() && selectedAgentID) qs.set("agent_id", selectedAgentID);
    if (forceRefresh) qs.set("refresh", "1");
    const path = `api/apps/stats${qs.toString() ? `?${qs.toString()}` : ""}`;
    const payload = await panelJSON(path, { signal: controller.signal });
    if (reqSeq !== statsRequestSeq) return;
    const statsObj = payload.stats || {};
    const refreshedAgents = new Set([...queriedAgents, ...Object.keys(statsObj)]);
    refreshedAgents.forEach((agentID) => clearStatsForAgent(agentID));
    Object.entries(statsObj).forEach(([agentID, nodeSnap]) => {
      const supported = nodeSnap ? nodeSnap.supported !== false : true;
      const available = Boolean(nodeSnap && nodeSnap.available !== false && supported && !nodeSnap.error);
      nodeStatsStatus.set(agentID, {
        available,
        supported,
        unsupportedReason: nodeSnap?.unsupported_reason || "",
        error: nodeSnap?.error || "",
      });
      if (!nodeSnap || !nodeSnap.apps) return;
      Object.entries(nodeSnap.apps).forEach(([appID, appSnap]) => {
        appStatsMap.set(`${agentID}/${appID}`, appSnap);
        appStatsMap.set(`/${appID}`, appSnap);
        if (statsRing && appSnap && Array.isArray(appSnap.services)) {
          let cpuSum = 0;
          let memMB = 0;
          appSnap.services.forEach((svc) => {
            if (!svc || !svc.available) return;
            cpuSum += Number(svc.cpu_percent || 0);
            memMB += Number(svc.mem_usage_bytes || 0) / (1024 * 1024);
          });
          statsRing.push(`${agentID}/${appID}:cpu`, cpuSum);
          statsRing.push(`${agentID}/${appID}:mem`, memMB);
        }
      });
    });
    if (statsRing && lastApps.length) {
      let totalCpu = 0;
      let totalMemMB = 0;
      let measured = false;
      lastApps.forEach((a) => {
        const agg = appAggregateStats(a);
        if (!agg) return;
        measured = true;
        totalCpu += Number(agg.cpu || 0);
        totalMemMB += Number(agg.memBytes || 0) / (1024 * 1024);
      });
      if (measured) {
        statsRing.push(`node:${targetKey}:cpu`, totalCpu);
        statsRing.push(`node:${targetKey}:mem`, totalMemMB);
      }
    }
    patchVisibleStatsUI();
    if (typeof renderNodeHealthStrip === "function") renderNodeHealthStrip(lastApps);
  } catch (err) {
    if (reqSeq !== statsRequestSeq) return;
    if (!isAbortError(err)) {
      queriedAgents.forEach((agentID) => {
        clearStatsForAgent(agentID);
        nodeStatsStatus.set(agentID, {
          available: false,
          supported: true,
          unsupportedReason: "",
          error: err?.message || "获取容器资源指标失败",
        });
      });
      patchVisibleStatsUI();
      renderNodeHealthStrip(lastApps);
    }
  } finally {
    if (reqSeq === statsRequestSeq) {
      statsInFlight = false;
      statsAbortController = null;
      statsActiveTarget = "";
    }
  }
}

async function runSingleServiceAction(app, serviceName, action) {
  if (!app || !serviceName) return;
  const labels = { start: "启动", stop: "停止", restart: "重启", recreate: "重建" };
  const label = labels[action] || action;
  if (action === "recreate") {
    const confirmed = await askConfirm({
      title: "重建服务容器",
      body: `确定要重建服务「${serviceName}」的容器吗？重建期间该服务将短暂中断，已挂载卷数据会保留。`,
      confirm: "确认重建",
      cancel: "取消",
      danger: true,
    });
    if (!confirmed) return;
  }
  try {
    showStatus(`正在${label}服务 ${serviceName}…`, false, "running");
    const payload = await sendPluginJSON(`api/apps/${encodeURIComponent(app.id)}/service-action`, {
      service: serviceName,
      action,
    });
    if (payload.service_action && payload.service_action.supported === false) {
      showStatus("目标节点 Agent 版本较旧，暂不支持此能力，请升级 Agent。", true);
      return;
    }
    showStatus(`服务 ${serviceName} 已执行${label}。`, false);
    pendingForceRefresh = true;
    await renderWorkspace().catch(() => {});
  } catch (err) {
    showStatus(err.message || `服务 ${serviceName} ${label}失败`, true);
  }
}

function renderServiceLifecycleBar(app, service, nodeOperable) {
  const bar = document.createElement("div");
  bar.className = "overview-service-lifecycle";
  const disabled = isFleetMode() && !nodeOperable;
  const rawState = String(service?.runtime_state || "").trim().toLowerCase();
  const probeUnavailable = appRuntimeUnavailable(app);

  let controls;
  if (!probeUnavailable && (rawState === "running" || rawState === "starting" || rawState === "restarting" || rawState === "unhealthy")) {
    controls = [
      { action: "restart", label: "重启", icon: "refresh", cls: "ui-btn ui-btn--secondary ui-btn--sm" },
      { action: "stop", label: "停止", icon: "stop", cls: "ui-btn ui-btn--danger-soft ui-btn--sm" },
      { action: "recreate", label: "重建", icon: "layers", cls: "ui-btn ui-btn--ghost ui-btn--sm" },
    ];
  } else if (!probeUnavailable && (rawState === "exited" || rawState === "dead" || rawState === "created" || rawState === "missing" || rawState === "paused")) {
    controls = [
      { action: "start", label: "启动", icon: "play", cls: "ui-btn ui-btn--secondary ui-btn--sm overview-service-btn--start" },
      { action: "recreate", label: "重建", icon: "layers", cls: "ui-btn ui-btn--ghost ui-btn--sm" },
    ];
  } else {
    controls = [
      { action: "start", label: "启动", icon: "play", cls: "ui-btn ui-btn--secondary ui-btn--sm" },
      { action: "restart", label: "重启", icon: "refresh", cls: "ui-btn ui-btn--secondary ui-btn--sm" },
      { action: "stop", label: "停止", icon: "stop", cls: "ui-btn ui-btn--danger-soft ui-btn--sm" },
      { action: "recreate", label: "重建", icon: "layers", cls: "ui-btn ui-btn--ghost ui-btn--sm" },
    ];
  }

  controls.forEach(({ action, label, icon, cls }) => {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = cls;
    btn.dataset.serviceAction = action;
    btn.dataset.serviceName = service.name;
    btn.append(iconNode(icon), document.createTextNode(label));
    btn.disabled = disabled;
    btn.addEventListener("click", () => runSingleServiceAction(app, service.name, action));
    bar.append(btn);
  });

  return bar;
}

async function openInspectDrawer(app, serviceName) {
  if (!inspectDialog || !inspectBody || !app) return;
  if (inspectContext) inspectContext.textContent = `${app.meta?.display_name || app.id} / ${serviceName}`;
  inspectBody.replaceChildren();
  const loading = document.createElement("p");
  loading.className = "hint";
  loading.textContent = "加载中…";
  inspectBody.append(loading);
  inspectDialog.hidden = false;
  openDialog(inspectDialog, inspectClose || inspectDone);

  const makeCopyBtn = (label, value) => {
    const copyBtn = document.createElement("button");
    copyBtn.type = "button";
    copyBtn.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm inspect-copy-btn";
    copyBtn.setAttribute("aria-label", `复制${label}`);
    copyBtn.title = `复制${label}`;
    copyBtn.append(iconNode("copy"));
    copyBtn.addEventListener("click", async () => {
      if (await copyText(value)) showStatus(`已复制${label}`, false);
    });
    return copyBtn;
  };

  try {
    const payload = await panelJSON(`api/apps/${encodeURIComponent(app.id)}/inspect?service=${encodeURIComponent(serviceName)}`);
    const res = payload.inspect || { supported: false, containers: [] };
    inspectBody.replaceChildren();

    const secBanner = document.createElement("div");
    secBanner.className = "inspect-security-banner";
    secBanner.append(iconNode("shield"), document.createTextNode("环境变量键名仅展示，明文值已由 Agent 代理层剥离，绝不回传控制面或浏览器。"));
    inspectBody.append(secBanner);

    if (res.supported === false) {
      const hint = document.createElement("p");
      hint.className = "overview-runtime-notice";
      hint.dataset.tone = "warning";
      hint.textContent = "目标节点暂不支持容器详情（Inspect），请升级 Agent。";
      inspectBody.append(hint);
      return;
    }

    const containers = Array.isArray(res.containers) ? res.containers : [];
    if (!containers.length) {
      const empty = document.createElement("p");
      empty.className = "hint";
      empty.textContent = "没有找到该服务的运行容器。";
      inspectBody.append(empty);
      return;
    }

    containers.forEach((c) => {
      const card = document.createElement("section");
      card.className = "inspect-container-card";

      const head = document.createElement("div");
      head.className = "inspect-container-head";
      const title = document.createElement("strong");
      title.textContent = c.name || c.id;
      const badges = document.createElement("div");
      const stBadge = document.createElement("span");
      stBadge.className = c.state === "running" ? "ui-badge ui-badge--success" : "ui-badge ui-badge--warning";
      stBadge.textContent = c.status || c.state || "unknown";
      badges.append(stBadge);
      if (c.oom_killed) {
        const oom = document.createElement("span");
        oom.className = "ui-badge ui-badge--danger";
        oom.textContent = "OOMKilled";
        badges.append(" ", oom);
      }
      if (c.health) {
        const hb = document.createElement("span");
        hb.className = c.health === "healthy" ? "ui-badge ui-badge--success" : "ui-badge ui-badge--warning";
        hb.textContent = c.health;
        badges.append(" ", hb);
      }
      head.append(title, badges);
      card.append(head);

      const kv = document.createElement("dl");
      kv.className = "inspect-kv-grid";
      const addKV = (k, v, { mono = false, copyValue = "", wide = false } = {}) => {
        if (v === undefined || v === null || v === "") return;
        const item = document.createElement("div");
        item.className = wide ? "inspect-kv-item inspect-kv-item--wide" : "inspect-kv-item";
        const dt = document.createElement("dt");
        dt.textContent = k;
        const dd = document.createElement("dd");
        if (mono) dd.className = "inspect-kv-mono";
        const valSpan = document.createElement("span");
        valSpan.textContent = String(v);
        dd.append(valSpan);
        if (copyValue) dd.append(makeCopyBtn(k, copyValue));
        item.append(dt, dd);
        kv.append(item);
      };
      addKV("容器 ID", String(c.id || "").slice(0, 12), { mono: true, copyValue: String(c.id || "") });
      addKV("镜像", c.image, { mono: true, copyValue: String(c.image || "") });
      addKV("镜像摘要", String(c.image_id || "").slice(0, 24), { mono: true, copyValue: String(c.image_id || "") });
      addKV("启动时间", c.started_at ? formatCompactTime(c.started_at, { seconds: true }) : "");
      addKV("重启策略", c.restart_policy);
      addKV("重启次数", String(c.restart_count ?? 0));
      addKV("退出码", String(c.exit_code ?? 0));
      addKV("工作目录", c.working_dir, { mono: true, copyValue: String(c.working_dir || "") });
      addKV("运行用户", c.user, { mono: true });
      const cmdText = [...(c.entrypoint || []), ...(c.cmd || [])].join(" ").trim();
      addKV("启动命令", cmdText, { mono: true, wide: true, copyValue: cmdText });
      if (c.memory_limit > 0) addKV("内存上限", formatFileSize(c.memory_limit));
      if (c.nano_cpus > 0) addKV("CPU 配额", `${(c.nano_cpus / 1e9).toFixed(2)} CPU`);
      card.append(kv);

      // Port Mappings (structured rows + copy)
      if (Array.isArray(c.ports) && c.ports.length) {
        const h = document.createElement("h4");
        h.className = "inspect-subhead";
        h.textContent = "端口映射";
        card.append(h);
        const ul = document.createElement("ul");
        ul.className = "inspect-struct-list";
        c.ports.forEach((p) => {
          const li = document.createElement("li");
          li.className = "inspect-struct-row";
          const main = document.createElement("div");
          main.className = "inspect-struct-main";
          const protoTag = document.createElement("span");
          protoTag.className = "inspect-struct-tag";
          protoTag.textContent = String(p.protocol || "tcp").toLowerCase();
          const containerVal = document.createElement("span");
          containerVal.className = "inspect-struct-val";
          containerVal.textContent = String(p.container_port || "—");
          const arrow = document.createElement("span");
          arrow.className = "inspect-struct-arrow";
          arrow.textContent = "→";
          const hostStr = p.host_port ? `${p.host_ip ? `${p.host_ip}:` : ""}${p.host_port}` : "未发布";
          const hostVal = document.createElement("span");
          hostVal.className = "inspect-struct-val";
          hostVal.textContent = hostStr;
          main.append(protoTag, containerVal, arrow, hostVal);
          li.append(main);
          if (p.host_port) {
            li.append(makeCopyBtn("端口映射", `${hostStr}:${p.container_port || ""}`));
          }
          ul.append(li);
        });
        card.append(ul);
      }

      // Healthcheck Log
      if (Array.isArray(c.health_log) && c.health_log.length) {
        const h = document.createElement("h4");
        h.className = "inspect-subhead";
        h.textContent = "健康检查记录";
        card.append(h);
        const ul = document.createElement("ul");
        ul.className = "unmanaged-container-list inspect-health-log";
        c.health_log.forEach((entry) => {
          const li = document.createElement("li");
          const headLine = document.createElement("div");
          headLine.className = "inspect-health-log__head";
          const timeSpan = document.createElement("span");
          const startStr = entry.start ? formatCompactTime(entry.start, { seconds: true }) : "";
          const endStr = entry.end ? formatCompactTime(entry.end, { timeOnly: true, seconds: true }) : "";
          timeSpan.textContent = startStr && endStr ? `${startStr} – ${endStr}` : (startStr || endStr || "—");
          const codeBadge = document.createElement("span");
          const code = Number(entry.exit_code ?? 0);
          codeBadge.className = code === 0 ? "ui-badge ui-badge--success" : "ui-badge ui-badge--danger";
          codeBadge.textContent = `Exit ${code}`;
          headLine.append(timeSpan, " ", codeBadge);
          li.append(headLine);
          if (entry.output) {
            const out = document.createElement("pre");
            out.className = "inspect-health-log__output";
            out.textContent = String(entry.output).trim();
            li.append(out);
          }
          ul.append(li);
        });
        card.append(ul);
      }

      // Networks (structured rows + copy IP)
      if (Array.isArray(c.networks) && c.networks.length) {
        const h = document.createElement("h4");
        h.className = "inspect-subhead";
        h.textContent = "网络配置";
        card.append(h);
        const ul = document.createElement("ul");
        ul.className = "inspect-struct-list";
        c.networks.forEach((n) => {
          const li = document.createElement("li");
          li.className = "inspect-struct-row";
          const main = document.createElement("div");
          main.className = "inspect-struct-main";
          const nameTag = document.createElement("span");
          nameTag.className = "inspect-struct-tag";
          nameTag.textContent = n.name || "network";
          const ipVal = document.createElement("span");
          ipVal.className = "inspect-struct-val";
          ipVal.textContent = n.ip_address || "—";
          main.append(nameTag, ipVal);
          if (n.gateway) {
            const gwTag = document.createElement("span");
            gwTag.className = "inspect-struct-tag";
            gwTag.textContent = `网关 ${n.gateway}`;
            main.append(gwTag);
          }
          li.append(main);
          if (n.ip_address) {
            li.append(makeCopyBtn(`网络 ${n.name || ""} IP`, n.ip_address));
          }
          ul.append(li);
        });
        card.append(ul);
      }

      // Mounts (structured rows with type & rw/ro badges + copy path)
      if (Array.isArray(c.mounts) && c.mounts.length) {
        const h = document.createElement("h4");
        h.className = "inspect-subhead";
        h.textContent = "挂载点";
        card.append(h);
        const ul = document.createElement("ul");
        ul.className = "inspect-struct-list";
        c.mounts.forEach((m) => {
          const li = document.createElement("li");
          li.className = "inspect-struct-row";
          const main = document.createElement("div");
          main.className = "inspect-struct-main";
          const typeTag = document.createElement("span");
          typeTag.className = "inspect-struct-tag";
          typeTag.textContent = m.type || "bind";
          const rwTag = document.createElement("span");
          rwTag.className = "inspect-struct-tag inspect-struct-rw";
          rwTag.dataset.rw = String(Boolean(m.rw));
          rwTag.textContent = m.rw ? "rw" : "ro";
          const srcVal = document.createElement("span");
          srcVal.className = "inspect-struct-val";
          srcVal.textContent = m.source || m.name || "—";
          const arrow = document.createElement("span");
          arrow.className = "inspect-struct-arrow";
          arrow.textContent = "→";
          const dstVal = document.createElement("span");
          dstVal.className = "inspect-struct-val";
          dstVal.textContent = m.destination || "—";
          main.append(typeTag, rwTag, srcVal, arrow, dstVal);
          li.append(main);
          const mountCopy = m.destination || m.source || m.name || "";
          if (mountCopy) li.append(makeCopyBtn("挂载路径", `${m.source || m.name || ""}:${m.destination || ""}`));
          ul.append(li);
        });
        card.append(ul);
      }

      // Environment keys only (single section-level redaction notice + search filter, no per-key badge)
      const keys = Array.isArray(c.env_keys) ? c.env_keys : [];
      const envHeadRow = document.createElement("div");
      envHeadRow.className = "inspect-env-head";
      const envHead = document.createElement("h4");
      envHead.className = "inspect-subhead";
      envHead.textContent = "环境变量";
      const envMeta = document.createElement("span");
      envMeta.className = "inspect-env-meta";
      envMeta.textContent = `共 ${keys.length} 项 · 仅键名，已脱敏`;
      envHeadRow.append(envHead, envMeta);
      card.append(envHeadRow);

      let envSearchInput = null;
      if (keys.length > 0) {
        envSearchInput = document.createElement("input");
        envSearchInput.type = "search";
        envSearchInput.className = "ui-input inspect-env-search";
        envSearchInput.placeholder = "筛选环境变量键名…";
        envSearchInput.setAttribute("aria-label", "筛选环境变量键名");
        envSearchInput.autocomplete = "off";
        card.append(envSearchInput);
      }

      const envWrap = document.createElement("div");
      envWrap.className = "inspect-env-keys";
      const renderEnvKeys = (filterText = "") => {
        envWrap.replaceChildren();
        const q = String(filterText || "").trim().toLowerCase();
        const matched = q ? keys.filter((k) => String(k).toLowerCase().includes(q)) : keys;
        if (!keys.length) {
          const none = document.createElement("span");
          none.className = "hint";
          none.textContent = "—";
          envWrap.append(none);
          return;
        }
        if (!matched.length) {
          const none = document.createElement("span");
          none.className = "hint";
          none.textContent = "没有匹配的环境变量键名";
          envWrap.append(none);
          return;
        }
        matched.forEach((key) => {
          const pill = document.createElement("span");
          pill.className = "inspect-env-key";
          pill.textContent = key;
          envWrap.append(pill);
        });
      };
      renderEnvKeys("");
      if (envSearchInput) {
        envSearchInput.addEventListener("input", () => renderEnvKeys(envSearchInput.value));
      }
      card.append(envWrap);
      inspectBody.append(card);
    });
  } catch (err) {
    inspectBody.replaceChildren();
    const errP = document.createElement("p");
    errP.className = "form-feedback";
    errP.textContent = err.message || "读取容器详情失败";
    inspectBody.append(errP);
  }
}

inspectDialog?.addEventListener("close", () => { inspectDialog.hidden = true; });
inspectClose?.addEventListener("click", () => { if (inspectDialog?.open) inspectDialog.close(); });
inspectDone?.addEventListener("click", () => { if (inspectDialog?.open) inspectDialog.close(); });

function renderDetailMetaBar(app) {
  const bar = document.querySelector("#detail-meta-bar");
  if (!bar || !app) return;
  bar.replaceChildren();
  const meta = app.meta || {};
  const strip = document.createElement("div");
  strip.className = "app-card-meta-strip detail-meta-bar__chips";
  if (meta.pinned) {
    const p = document.createElement("span");
    p.className = "app-meta-chip app-meta-chip--pin";
    p.textContent = "已置顶";
    strip.append(p);
  }
  if (meta.group) {
    const g = document.createElement("span");
    g.className = "app-meta-chip app-meta-chip--group";
    g.textContent = `分组：${meta.group}`;
    strip.append(g);
  }
  (Array.isArray(meta.tags) ? meta.tags : []).forEach((t) => {
    const tb = document.createElement("span");
    tb.className = "app-meta-chip app-meta-chip--tag";
    tb.textContent = `#${t}`;
    strip.append(tb);
  });
  if (meta.note) {
    const note = document.createElement("span");
    note.className = "detail-meta-bar__note";
    note.textContent = meta.note;
    note.title = meta.note;
    strip.append(note);
  }
  if (strip.childElementCount) bar.append(strip);
  const editBtn = document.createElement("button");
  editBtn.type = "button";
  editBtn.id = "overview-edit-meta";
  editBtn.className = "ui-btn ui-btn--ghost ui-btn--sm detail-meta-bar__edit";
  editBtn.append(iconNode("edit"), document.createTextNode("编辑元信息"));
  editBtn.addEventListener("click", () => openAppMetaDialog(app));
  bar.append(editBtn);
}

function openAppMetaDialog(app) {
  if (!appMetaDialog || !appMetaForm || !app) return;
  editingMetaApp = app;
  const meta = app.meta || {};
  document.querySelector("#app-meta-display-name").value = meta.display_name || "";
  document.querySelector("#app-meta-group").value = meta.group || "";
  const iconSelect = document.querySelector("#app-meta-icon");
  if (iconSelect) {
    if (iconSelect.options.length <= 1 && window.DockerAppCatalog?.ICON_CHOICES) {
      window.DockerAppCatalog.ICON_CHOICES.forEach((choice) => {
        const opt = document.createElement("option");
        opt.value = choice.id;
        opt.textContent = choice.label;
        iconSelect.append(opt);
      });
    }
    iconSelect.value = meta.icon || "";
  }
  document.querySelector("#app-meta-tags").value = Array.isArray(meta.tags) ? meta.tags.join(", ") : "";
  document.querySelector("#app-meta-note").value = meta.note || "";
  document.querySelector("#app-meta-pinned").checked = Boolean(meta.pinned);
  if (appMetaFeedback) { appMetaFeedback.hidden = true; appMetaFeedback.textContent = ""; }
  openDialog(appMetaDialog, document.querySelector("#app-meta-display-name"));
}

appMetaClose?.addEventListener("click", () => { if (appMetaDialog?.open) appMetaDialog.close(); });
appMetaCancel?.addEventListener("click", () => { if (appMetaDialog?.open) appMetaDialog.close(); });
appMetaForm?.addEventListener("submit", async (event) => {
  event.preventDefault();
  if (!editingMetaApp) return;
  const rawTags = String(document.querySelector("#app-meta-tags")?.value || "")
    .split(/[,，]/)
    .map((t) => t.trim())
    .filter(Boolean)
    .slice(0, 8);
  const body = {
    display_name: String(document.querySelector("#app-meta-display-name")?.value || "").trim(),
    group: String(document.querySelector("#app-meta-group")?.value || "").trim(),
    icon: String(document.querySelector("#app-meta-icon")?.value || "").trim(),
    tags: rawTags,
    note: String(document.querySelector("#app-meta-note")?.value || "").trim(),
    pinned: Boolean(document.querySelector("#app-meta-pinned")?.checked),
  };
  try {
    const payload = await sendPluginJSON(`api/apps/${encodeURIComponent(editingMetaApp.id)}/meta`, body, { method: "PUT" });
    if (payload.app_meta) {
      editingMetaApp.meta = payload.app_meta;
      const inList = lastApps.find((a) => a && a.id === editingMetaApp.id);
      if (inList) inList.meta = payload.app_meta;
      if (detailApp && detailApp.id === editingMetaApp.id) {
        detailApp.meta = payload.app_meta;
        if (detailTitle) detailTitle.textContent = detailApp.meta?.display_name || detailApp.name || detailApp.id;
        renderDetailMetaBar(detailApp);
        renderOverview(detailApp);
      }
      renderApps(lastApps);
    }
    if (appMetaDialog?.open) appMetaDialog.close();
    showStatus("应用元信息已保存。", false);
  } catch (err) {
    if (appMetaFeedback) {
      appMetaFeedback.textContent = err.message || "保存元信息失败";
      appMetaFeedback.hidden = false;
    }
  }
});

// ── Dual View (Card / Table), Group Filter & Multi-Sort ───────────────────
const defaultSortDirFor = (mode) => (mode === "cpu" || mode === "mem" ? "desc" : "asc");

function syncTableSortHeaders() {
  const table = document.querySelector("#app-table");
  if (!table) return;
  table.querySelectorAll("thead th[aria-sort]").forEach((th) => {
    th.setAttribute("aria-sort", "none");
  });
  table.querySelectorAll("[data-sort-col]").forEach((btn) => {
    const col = btn.dataset.sortCol;
    const active = appSortMode === col;
    btn.dataset.active = String(active);
    const ind = btn.querySelector(".app-table__sort-ind");
    if (ind) ind.textContent = active ? (appSortDir === "asc" ? "↑" : "↓") : "";
    if (active) {
      const th = btn.closest("th");
      if (th) th.setAttribute("aria-sort", appSortDir === "asc" ? "ascending" : "descending");
    }
  });
}

function sortAppsByPreference(apps) {
  const list = [...apps];
  const dir = appSortDir === "desc" ? -1 : 1;
  if (appSortMode === "name") {
    return list.sort((a, b) => dir * String(a.meta?.display_name || a.name || a.id).localeCompare(String(b.meta?.display_name || b.name || b.id), "zh"));
  }
  if (appSortMode === "status") {
    return list.sort((a, b) => dir * (fleetRank(a) - fleetRank(b) || String(a.status || "").localeCompare(String(b.status || ""), "zh"))
      || String(a.id).localeCompare(String(b.id)));
  }
  if (appSortMode === "cpu") {
    return list.sort((a, b) => dir * ((appAggregateStats(a)?.cpu ?? -1) - (appAggregateStats(b)?.cpu ?? -1)));
  }
  if (appSortMode === "mem") {
    return list.sort((a, b) => dir * ((appAggregateStats(a)?.memBytes ?? -1) - (appAggregateStats(b)?.memBytes ?? -1)));
  }
  return sortFleet(list);
}

function syncAppGroupFilterOptions(apps) {
  if (!appGroupFilter) return;
  const preferred = appGroupFilter.options.length > 1
    ? (appGroupFilter.value || "all")
    : (savedAppGroupFilter || "all");
  const groups = Array.from(new Set((apps || []).map((a) => String(a?.meta?.group || "").trim()).filter(Boolean))).sort();
  appGroupFilter.replaceChildren();
  const allOpt = document.createElement("option");
  allOpt.value = "all";
  allOpt.textContent = "全部分组";
  appGroupFilter.append(allOpt);
  groups.forEach((g) => {
    const opt = document.createElement("option");
    opt.value = g;
    opt.textContent = g;
    appGroupFilter.append(opt);
  });
  appGroupFilter.value = groups.includes(preferred) ? preferred : "all";
}

function paintTableStats(slot, app) {
  renderAppMicroStats(slot, app);
  if (slot.hidden) {
    slot.hidden = false;
    const na = document.createElement("span");
    na.className = "micro-stat--na";
    na.textContent = "—";
    slot.replaceChildren(na);
  }
}

function renderAppsTable(apps) {
  if (!appTableBody) return;
  appTableBody.replaceChildren();
  syncTableSortHeaders();
  (apps || []).forEach((app) => {
    const tr = document.createElement("tr");
    const nodeOperable = isAppNodeReady(app);
    const displayName = app.meta?.display_name || app.name || app.id;
    tr.dataset.appRow = app.id;
    tr.dataset.selected = String(selectedAppID === app.id);
    tr.tabIndex = 0;
    if (isFleetMode() && !nodeOperable) tr.dataset.nodeOffline = "true";

    const checkTd = document.createElement("td");
    checkTd.className = "resources-col-check";
    checkTd.dataset.col = "select";
    const cb = document.createElement("input");
    cb.type = "checkbox";
    cb.dataset.tableBatchCheckbox = "true";
    cb.checked = batchSelected.has(app.id);
    cb.disabled = !nodeOperable;
    cb.setAttribute("aria-label", `选择 ${displayName}`);
    cb.addEventListener("click", (e) => e.stopPropagation());
    cb.addEventListener("change", (e) => {
      e.stopPropagation();
      if (!batchMode) { batchMode = true; }
      toggleBatchApp(app.id, cb.checked);
    });
    checkTd.append(cb);

    const idTd = document.createElement("td");
    idTd.dataset.col = "app";
    const ident = document.createElement("div");
    ident.className = "app-table__identity";
    const title = document.createElement("div");
    title.className = "app-table__title";
    const nameSpan = document.createElement("span");
    nameSpan.className = "app-table__name";
    nameSpan.textContent = displayName;
    nameSpan.title = displayName;
    title.append(nameSpan);
    if (app.meta?.pinned) {
      const pb = document.createElement("span");
      pb.className = "app-meta-chip app-meta-chip--pin";
      pb.textContent = "已置顶";
      title.append(pb);
    }
    if (app.meta?.group) {
      const gb = document.createElement("span");
      gb.className = "app-meta-chip app-meta-chip--group";
      gb.textContent = app.meta.group;
      title.append(gb);
    }
    (Array.isArray(app.meta?.tags) ? app.meta.tags : []).slice(0, 2).forEach((tag) => {
      const tb = document.createElement("span");
      tb.className = "app-meta-chip app-meta-chip--tag";
      tb.textContent = `#${tag}`;
      title.append(tb);
    });
    const sub = document.createElement("span");
    sub.className = "app-table__sub";
    const nodeName = agentDisplayName(agentByID(app.agent_id)) || app.agent_id || "";
    const svcList = serviceImages(app);
    const svcCount = svcList.length || (Array.isArray(app.services) ? app.services.filter(Boolean).length : 0);
    const nodeLabel = isFleetMode() ? (nodeOperable ? nodeName : `${nodeName}（离线）`) : "";
    const primaryImage = svcList[0]?.image || (appVersion(app) !== "未解析镜像" ? appVersion(app) : "");
    const svcLabel = app.runtime_summary && app.status === "运行中"
      ? app.runtime_summary
      : (svcCount > 0 ? `${svcCount} 个服务` : "");
    const subText = [app.id, primaryImage, nodeLabel, svcLabel, app.meta?.note || ""].filter(Boolean).join(" · ");
    sub.textContent = subText;
    sub.title = subText;
    ident.append(title, sub);

    const failure = typeof appFailureContext === "function" ? appFailureContext(app) : null;
    if (failure && typeof buildInlineFailureElement === "function") {
      ident.append(buildInlineFailureElement(app, failure, { compact: true }));
    }
    idTd.append(ident);

    const stTd = document.createElement("td");
    stTd.dataset.col = "status";
    const stWrap = document.createElement("div");
    stWrap.className = "app-table__status-wrap";
    const stBadge = document.createElement("span");
    const st = appStatusLabel(app);
    stBadge.className = st === "运行中" ? "ui-badge ui-badge--success"
      : st === "异常" ? "ui-badge ui-badge--danger"
        : (st === "部分异常" || st === "有新版本") ? "ui-badge ui-badge--warning" : "ui-badge";
    stBadge.textContent = st;
    stWrap.append(stBadge);
    if (typeof renderAnomalyBadges === "function") {
      renderAnomalyBadges(stWrap, app);
    }
    if (appHasUpdate(app)) {
      const deltaInfo = typeof appUpdateDeltaInfo === "function" ? appUpdateDeltaInfo(app) : { shortDelta: "", tooltip: "" };
      const ub = document.createElement("button");
      ub.type = "button";
      ub.className = "ui-badge ui-badge--warning ui-badge--plain app-update-trigger";
      ub.dataset.action = "update-badge";
      const lbl = document.createElement("span");
      lbl.className = "app-update-trigger__label";
      lbl.textContent = "可更新";
      ub.append(lbl);
      if (deltaInfo.shortDelta) {
        const deltaSpan = document.createElement("span");
        deltaSpan.className = "app-update-trigger__delta";
        deltaSpan.textContent = deltaInfo.shortDelta;
        ub.append(deltaSpan);
      }
      ub.setAttribute("aria-label", `更新 ${displayName}`);
      if (!nodeOperable) {
        ub.disabled = true;
        ub.title = "目标节点离线或未就绪，写操作已禁用";
      } else if (deltaInfo.tooltip) {
        ub.title = `${displayName} · ${deltaInfo.tooltip}`;
      } else {
        ub.title = `更新 ${displayName}`;
      }
      ub.addEventListener("click", (e) => {
        e.stopPropagation();
        if (typeof triggerAppUpdate === "function") triggerAppUpdate(app);
      });
      stWrap.append(ub);
    }
    stTd.append(stWrap);

    const resTd = document.createElement("td");
    resTd.dataset.col = "stats";
    const statsSlot = document.createElement("div");
    statsSlot.className = "micro-stats";
    paintTableStats(statsSlot, app);
    resTd.append(statsSlot);

    const portTd = document.createElement("td");
    portTd.dataset.col = "endpoints";
    const portWrap = document.createElement("div");
    portWrap.className = "app-table__endpoints";
    const allPorts = appPorts(app);
    const ports = allPorts.slice(0, 3);
    if (ports.length) {
      const pRow = document.createElement("span");
      pRow.className = "app-table__ports resources-mono";
      pRow.textContent = ports.map((p) => `:${p}`).join(" ") + (allPorts.length > 3 ? ` +${allPorts.length - 3}` : "");
      if (allPorts.length > 3) pRow.title = allPorts.map((p) => `:${p}`).join(" ");
      portWrap.append(pRow);
    }
    const primaryURL = firstEnabledRuleURL(app);
    if (primaryURL) {
      const domainRow = document.createElement("div");
      domainRow.className = "app-table__domain-row";
      const link = document.createElement("a");
      link.className = "app-table__domain";
      link.href = primaryURL;
      link.target = "_blank";
      link.rel = "noopener noreferrer";
      link.textContent = primaryURL.replace(/^https?:\/\//, "");
      link.title = primaryURL;
      link.addEventListener("click", (e) => e.stopPropagation());
      const copyBtn = document.createElement("button");
      copyBtn.type = "button";
      copyBtn.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm app-table__domain-copy";
      copyBtn.dataset.action = "copy-url";
      copyBtn.setAttribute("aria-label", "复制入口域名");
      copyBtn.title = "复制入口域名";
      copyBtn.append(iconNode("copy"));
      copyBtn.addEventListener("click", async (e) => {
        e.stopPropagation();
        try {
          await copyText(primaryURL);
        } catch (err) {
          showStatus(err.message || "复制失败", true);
        }
      });
      domainRow.append(link, copyBtn);
      portWrap.append(domainRow);
    }
    if (!portWrap.childElementCount) {
      const none = document.createElement("span");
      none.className = "micro-stat--na";
      none.textContent = "无发布端口";
      portWrap.append(none);
    }
    portTd.append(portWrap);

    const actTd = document.createElement("td");
    actTd.dataset.col = "actions";
    const acts = document.createElement("div");
    acts.className = "app-table__actions";
    const offered = new Map((Array.isArray(app.actions) ? app.actions : []).map((item) => [item.id, item]));
    const offlineTitle = "目标节点离线或未就绪，写操作已禁用";
    if (primaryURL) {
      const linkBtn = document.createElement("a");
      linkBtn.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm";
      linkBtn.dataset.action = "open";
      linkBtn.href = primaryURL;
      linkBtn.target = "_blank";
      linkBtn.rel = "noopener noreferrer";
      linkBtn.title = "打开";
      linkBtn.setAttribute("aria-label", `打开 ${displayName}`);
      linkBtn.append(iconNode("external"));
      linkBtn.addEventListener("click", (e) => e.stopPropagation());
      acts.append(linkBtn);
    }
    const startAction = offered.get("start");
    if (startAction) {
      const startBtn = document.createElement("button");
      startBtn.type = "button";
      startBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
      startBtn.dataset.action = "start";
      startBtn.append(iconNode("play"), document.createTextNode(startAction.label || "启动"));
      if (!nodeOperable) { startBtn.disabled = true; startBtn.title = offlineTitle; }
      startBtn.addEventListener("click", (e) => {
        e.stopPropagation();
        if (!busy) runAppAction(app, startAction);
      });
      acts.append(startBtn);
    }
    const logsBtn = document.createElement("button");
    logsBtn.type = "button";
    logsBtn.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm app-table__logs-btn";
    logsBtn.dataset.action = "quick-logs";
    logsBtn.title = "快速日志";
    logsBtn.setAttribute("aria-label", `快速查看 ${displayName} 日志`);
    logsBtn.append(iconNode("terminal"));
    logsBtn.addEventListener("click", (e) => {
      e.stopPropagation();
      if (typeof openQuickLogsDrawer === "function") openQuickLogsDrawer(app);
      else if (typeof openAppLogs === "function") openAppLogs(app);
      else if (!busy) showDetail(app.id, "logs");
    });
    acts.append(logsBtn);

    const restartAction = offered.get("restart");
    if (restartAction) {
      const restartBtn = document.createElement("button");
      restartBtn.type = "button";
      restartBtn.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm";
      restartBtn.dataset.action = "restart";
      restartBtn.title = nodeOperable ? (restartAction.label || "重启") : offlineTitle;
      restartBtn.setAttribute("aria-label", `${restartAction.label || "重启"} ${displayName}`);
      restartBtn.append(iconNode("refresh"));
      if (!nodeOperable) restartBtn.disabled = true;
      restartBtn.addEventListener("click", (e) => {
        e.stopPropagation();
        if (!busy) runAppAction(app, restartAction);
      });
      acts.append(restartBtn);
    }
    const stopAction = offered.get("stop");
    if (stopAction) {
      const stopBtn = document.createElement("button");
      stopBtn.type = "button";
      stopBtn.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm app-table__stop-btn";
      stopBtn.dataset.action = "stop";
      stopBtn.title = nodeOperable ? (stopAction.label || "停止") : offlineTitle;
      stopBtn.setAttribute("aria-label", `${stopAction.label || "停止"} ${displayName}`);
      stopBtn.append(iconNode("stop"));
      if (!nodeOperable) stopBtn.disabled = true;
      stopBtn.addEventListener("click", (e) => {
        e.stopPropagation();
        if (!busy) runAppAction(app, stopAction);
      });
      acts.append(stopBtn);
    }
    const metaBtn = document.createElement("button");
    metaBtn.type = "button";
    metaBtn.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm";
    metaBtn.dataset.action = "edit-meta";
    metaBtn.title = "编辑元信息";
    metaBtn.setAttribute("aria-label", `编辑 ${displayName} 元信息`);
    metaBtn.append(iconNode("edit"));
    metaBtn.addEventListener("click", (e) => {
      e.stopPropagation();
      if (!busy) openAppMetaDialog(app);
    });
    acts.append(metaBtn);
    const openBtn = document.createElement("button");
    openBtn.type = "button";
    openBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
    openBtn.dataset.action = "detail";
    openBtn.textContent = "详情";
    openBtn.addEventListener("click", (e) => {
      e.stopPropagation();
      if (!busy) showDetail(app.id, "overview");
    });
    acts.append(openBtn);
    actTd.append(acts);
    groupSecondaryActions(tr, acts, displayName);

    tr.addEventListener("click", () => {
      if (!busy) showDetail(app.id, view === "detail" ? detailSection : "overview");
    });
    tr.addEventListener("keydown", (event) => {
      if (event.target !== tr) return;
      if (event.key === "Enter" || event.key === " ") {
        event.preventDefault();
        if (!busy) showDetail(app.id, view === "detail" ? detailSection : "overview");
      }
    });
    tr.append(checkTd, idTd, stTd, resTd, portTd, actTd);
    appTableBody.append(tr);
  });
  syncBatchUI();
}

const appTopologyWrap = document.querySelector("#app-topology-wrap");
const nodeHealthStrip = document.querySelector("#node-health-strip");

function renderNodeHealthStrip(apps) {
  if (!nodeHealthStrip) return;
  const list = Array.isArray(apps) ? apps : [];
  if (!list.length || isFleetMode() || view === "detail" || appViewMode === "topology") {
    nodeHealthStrip.hidden = true;
    nodeHealthStrip.replaceChildren();
    return;
  }
  const running = list.filter((a) => appBucket(a) === "running").length;
  const updates = list.filter((a) => appHasUpdate(a)).length;
  const attention = list.filter((a) => fleetRank(a) < 3).length;
  const faults = list.filter((a) => appBucket(a) === "fault").length;
  const unknown = list.filter((a) => appBucket(a) === "unknown").length;
  let totalCpu = 0;
  let totalMemBytes = 0;
  let hasStats = false;
  list.forEach((a) => {
    const agg = appAggregateStats(a);
    if (!agg) return;
    hasStats = true;
    totalCpu += Number(agg.cpu || 0);
    totalMemBytes += Number(agg.memBytes || 0);
  });
  const targetKey = `agent:${selectedAgentID || ""}`;
  const cpuSeries = statsRing ? statsRing.get(`node:${targetKey}:cpu`) : [];
  const memSeries = statsRing ? statsRing.get(`node:${targetKey}:mem`) : [];
  const cpuSpark = hasStats && window.DockerAppUX && cpuSeries.length >= 2
    ? window.DockerAppUX.renderSparklineSVG(cpuSeries, { width: 64, height: 20, tone: totalCpu >= 80 ? "danger" : "primary", minPeak: 20 })
    : "";
  const memSpark = hasStats && window.DockerAppUX && memSeries.length >= 2
    ? window.DockerAppUX.renderSparklineSVG(memSeries, { width: 64, height: 20, tone: "accent", minPeak: 128 })
    : "";

  const focusedTile = nodeHealthStrip.contains(document.activeElement) ? document.activeElement.dataset.healthKey : null;
  nodeHealthStrip.innerHTML = `
    <button type="button" class="health-tile" data-health-key="running">
      <span class="health-tile__copy">
        <span class="health-tile__label">运行中应用</span>
        <strong class="health-tile__value health-tile__value--success">${running}<small> / ${list.length}</small></strong>
      </span>
      <span class="health-tile__meta">${unknown ? `${unknown} 个状态未知` : running === list.length ? "全部在线" : `${list.length - running} 个未运行`}</span>
    </button>
    <button type="button" class="health-tile" data-health-key="attention">
      <span class="health-tile__copy">
        <span class="health-tile__label">需关注应用</span>
        <strong class="health-tile__value ${attention ? "health-tile__value--warning" : ""}">${attention}</strong>
      </span>
      <span class="health-tile__meta">${faults} 异常 · ${updates} 可更新</span>
    </button>
    <button type="button" class="health-tile health-tile--metric" data-health-key="cpu" title="按 CPU 占用">
      <span class="health-tile__copy">
        <span class="health-tile__label">容器聚合 CPU</span>
        <strong class="health-tile__value">${hasStats ? `${totalCpu.toFixed(1)}%` : "—"}</strong>
      </span>
      ${cpuSpark ? `<span class="health-tile__spark">${cpuSpark}</span>` : ""}
    </button>
    <button type="button" class="health-tile health-tile--metric" data-health-key="mem" title="按内存占用">
      <span class="health-tile__copy">
        <span class="health-tile__label">容器聚合内存</span>
        <strong class="health-tile__value">${hasStats ? formatFileSize(totalMemBytes) : "—"}</strong>
      </span>
      ${memSpark ? `<span class="health-tile__spark">${memSpark}</span>` : ""}
    </button>
  `;
  nodeHealthStrip.hidden = false;
  syncHealthSelection();
  if (focusedTile) {
    nodeHealthStrip.querySelector('[data-health-key="' + focusedTile + '"]')?.focus({ preventScroll: true });
  }
}

function syncHealthSelection() {
  nodeHealthStrip.querySelectorAll("[data-health-key]").forEach((tile) => {
    const key = tile.dataset.healthKey;
    const metric = key === "cpu" || key === "mem";
    const selected = metric ? appSortMode === key : inventorySelect.value === key;
    tile.setAttribute("aria-pressed", String(selected));
    if (metric) tile.dataset.direction = selected ? appSortDir : "";
  });
}

nodeHealthStrip.addEventListener("click", (event) => {
  const tile = event.target.closest("[data-health-key]");
  if (!tile) return;
  const key = tile.dataset.healthKey;
  if (key === "cpu" || key === "mem") {
    appSortSelect.value = appSortMode === key ? "attention" : key;
    appSortSelect.dispatchEvent(new Event("change"));
    return;
  }
  inventorySelect.value = inventorySelect.value === key ? "all" : key;
  renderInventoryChips(lastApps);
  applyInventoryFilter();
});

function renderAppsTopology(apps) {
  if (!appTopologyWrap || !window.DockerAppUX) return;
  const visibleIDs = new Set(Array.from(listNode.querySelectorAll(".app-card:not([hidden])"), (card) => card.dataset.id));
  const visibleApps = (apps || []).filter((app) => visibleIDs.has(app.id));
  window.DockerAppUX.renderTopologyView(appTopologyWrap, {
    apps: visibleApps,
    agentName: (id) => agentDisplayName(agentByID(id)) || id,
    fleetMode: isFleetMode(),
    formatRuleUrl: (domain) => publicURLFromRule({ domain, enabled: true }),
    onOpenApp: (app, section) => {
      if (!busy && app) showDetail(app.id, section || "overview");
    },
    onConfigureIngress: async (app, port) => {
      if (busy || !app) return;
      pendingIngressPortForApp = { appID: app.id, port };
      await showDetail(app.id, "http");
      const portSelect = document.querySelector('#detail-http select[name="port"]');
      if (portSelect && port) {
        portSelect.value = String(port);
      }
      const domainInput = document.querySelector('#detail-http input[name="domain"]');
      domainInput?.focus();
    },
  });
}

function syncAppsViewMode(hasVisible = true) {
  if (viewModeSwitch) {
    viewModeSwitch.querySelectorAll("[data-view-mode]").forEach((btn) => {
      btn.setAttribute("aria-pressed", String(btn.dataset.viewMode === appViewMode));
    });
  }
  const showTable = appViewMode === "table" && hasVisible && view !== "detail";
  const showTopology = appViewMode === "topology" && hasVisible && view !== "detail";
  if (appTableWrap) appTableWrap.hidden = !showTable;
  if (appTopologyWrap) {
    appTopologyWrap.hidden = !showTopology;
    if (showTopology) renderAppsTopology(lastApps);
  }
  if (listNode) listNode.hidden = showTable || showTopology;
  if (nodeHealthStrip) {
    if (showTopology || appViewMode === "topology") {
      nodeHealthStrip.hidden = true;
    } else if (lastApps.length && !isFleetMode() && view !== "detail") {
      if (nodeHealthStrip.hidden) renderNodeHealthStrip(lastApps);
      else syncHealthSelection();
    }
  }
}

viewModeSwitch?.addEventListener("click", (event) => {
  const btn = event.target.closest("[data-view-mode]");
  if (!btn) return;
  const next = btn.dataset.viewMode;
  appViewMode = next === "table" ? "table" : (next === "topology" ? "topology" : "cards");
  try { localStorage.setItem(VIEW_MODE_KEY, appViewMode); } catch (_err) { /* ignore */ }
  if (appViewMode === "table") renderAppsTable(lastApps);
  applyInventoryFilter();
});
appGroupFilter?.addEventListener("change", () => {
  savedAppGroupFilter = appGroupFilter.value || "all";
  saveListPrefs();
  applyInventoryFilter();
});
appSortSelect?.addEventListener("change", () => {
  appSortMode = appSortSelect.value || "attention";
  appSortDir = defaultSortDirFor(appSortMode);
  saveListPrefs();
  renderApps(lastApps);
});
document.querySelector("#app-table thead")?.addEventListener("click", (event) => {
  const sortBtn = event.target.closest("[data-sort-col]");
  if (!sortBtn) return;
  const col = sortBtn.dataset.sortCol;
  if (!col) return;
  if (appSortMode === col) {
    appSortDir = appSortDir === "asc" ? "desc" : "asc";
  } else {
    appSortMode = col;
    appSortDir = defaultSortDirFor(col);
  }
  if (appSortSelect) appSortSelect.value = appSortMode;
  saveListPrefs();
  renderApps(lastApps);
});
document.querySelector("#app-table-select-all")?.addEventListener("change", (event) => {
  const checked = Boolean(event.target.checked);
  if (!appTableBody) return;
  const rows = Array.from(appTableBody.querySelectorAll("tr[data-app-row]"));
  if (checked && !batchMode) batchMode = true;
  rows.forEach((tr) => {
    if (tr.hidden) return;
    const cb = tr.querySelector('input[type="checkbox"][data-table-batch-checkbox]');
    if (!cb || cb.disabled) return;
    const id = tr.dataset.appRow || "";
    if (!id) return;
    if (checked) batchSelected.add(id);
    else batchSelected.delete(id);
  });
  syncBatchUI();
});

// ── Custom Template Library (R9) ──────────────────────────────────────────
async function loadCustomTemplates() {
  if (customTemplatesLoading) return;
  customTemplatesLoading = true;
  try {
    const payload = await panelJSON("api/templates");
    if (!customTemplatesLoaded) customTemplatesCache = Array.isArray(payload.templates) ? payload.templates : [];
    customTemplatesLoaded = true;
  } catch (_err) {
    customTemplatesFailed = true;
  } finally {
    customTemplatesLoading = false;
  }
  if (activeTemplateCategory === "custom") renderCreateTemplates("custom");
  else syncTemplateCategoryCounts(createTemplateSearch.value.trim().toLowerCase());
}

const CUSTOM_TEMPLATE_CATEGORY_LABELS = {
  custom: "自定义",
  web: "Web",
  media: "媒体与文件",
  data: "数据库与缓存",
  tools: "实用工具",
};
let editingCustomTemplateID = "";

function renderCustomTemplatesInto(container, query) {
  if (!customTemplatesLoaded && customTemplatesFailed) {
    const retry = document.createElement("button");
    retry.type = "button";
    retry.className = "ui-btn ui-btn--secondary";
    retry.textContent = "模板加载失败，点击重试";
    retry.addEventListener("click", () => {
      customTemplatesFailed = false;
      renderCreateTemplates("custom");
      createTemplateSearch.focus();
    });
    container.append(retry);
    return;
  }
  if (!customTemplatesLoaded) {
    const loading = document.createElement("p");
    loading.className = "hint";
    loading.textContent = "加载中…";
    container.append(loading);
    loadCustomTemplates();
    return;
  }
  if (!customTemplatesCache.length) {
    const empty = document.createElement("p");
    empty.className = "hint";
    empty.textContent = "暂无自定义模板，可在 Compose 编辑器或部署抽屉中点击「保存为模板」。";
    container.append(empty);
    return;
  }
  const matches = customTemplatesCache.filter((tpl) => templateMatches(tpl, query));
  if (!matches.length) {
    const empty = document.createElement("p");
    empty.className = "hint";
    empty.textContent = "没有匹配的应用模板，试试其他关键词或直接手写 YAML。";
    container.append(empty);
    return;
  }
  matches.forEach((tpl) => {
    const card = document.createElement("div");
    card.className = "template-card custom-template-card";
    card.dataset.customTemplateId = tpl.id;
    card.setAttribute("role", "button");
    card.tabIndex = 0;

    const copy = document.createElement("span");
    copy.className = "template-card-copy";
    const strong = document.createElement("strong");
    strong.textContent = tpl.name || tpl.id;
    const desc = document.createElement("span");
    const catLabel = CUSTOM_TEMPLATE_CATEGORY_LABELS[tpl.category] || tpl.category || "自定义";
    desc.textContent = tpl.description || ((tpl.env_keys || []).length ? `含 ${tpl.env_keys.length} 个变量占位` : catLabel);
    copy.append(strong, desc);

    const actions = document.createElement("span");
    actions.className = "custom-template-actions";

    const editBtn = document.createElement("button");
    editBtn.type = "button";
    editBtn.className = "ui-btn ui-btn--ghost ui-btn--sm custom-template-edit";
    editBtn.dataset.templateAction = "edit";
    editBtn.setAttribute("aria-label", `编辑 ${tpl.name || tpl.id}`);
    editBtn.textContent = "编辑";
    editBtn.addEventListener("click", (e) => {
      e.stopPropagation();
      openSaveTemplateDialog(tpl.compose || "", "", tpl);
    });

    const delBtn = document.createElement("button");
    delBtn.type = "button";
    delBtn.className = "ui-btn ui-btn--ghost ui-btn--sm custom-template-delete";
    delBtn.dataset.templateAction = "delete";
    delBtn.setAttribute("aria-label", `删除 ${tpl.name || tpl.id}`);
    delBtn.textContent = "删除";
    delBtn.addEventListener("click", async (e) => {
      e.stopPropagation();
      const confirmed = await askConfirm({
        title: "删除自定义模板",
        body: `确定要删除自定义模板「${tpl.name || tpl.id}」吗？删除后无法恢复。`,
        confirm: "确认删除",
        cancel: "取消",
        danger: true,
      });
      if (!confirmed) return;
      try {
        const payload = await sendPluginDelete(`api/templates/${encodeURIComponent(tpl.id)}`);
        customTemplatesCache = Array.isArray(payload.templates) ? payload.templates : customTemplatesCache.filter((t) => t.id !== tpl.id);
        renderCreateTemplates("custom");
        showStatus("已删除自定义模板。", false);
      } catch (err) {
        showStatus(err.message || "删除模板失败", true);
      }
    });
    actions.append(editBtn, delBtn);

    const applyCustom = async () => {
      if (!composeInput || !(await allowDraftReplacement("create", ["compose", "env"]))) return;
      composeInput.value = tpl.compose || "";
      if (envInput) {
        const placeholders = window.DockerAppComposeForm
          ? window.DockerAppComposeForm.formatEnvPlaceholders(tpl.env_keys || [])
          : (tpl.env_keys || []).map((k) => `${k}=`).join("\n");
        envInput.value = placeholders;
        paintCodeEditor(envInput);
        envEditors.create?.syncFromTextarea();
      }
      createDraft.touch();
      paintCodeEditor(composeInput);
      updateDraftIndicators();
      envEditors.create?.renderVariables();
      schedulePreflight("create");
      syncCreateIngressPorts();
      createWizardController?.syncFromYaml();
      finishCreateSource(tpl.name || tpl.id);
    };
    card.addEventListener("click", applyCustom);
    card.addEventListener("keydown", (e) => { if (e.target === card && (e.key === "Enter" || e.key === " ")) { e.preventDefault(); applyCustom(); } });
    card.append(copy, actions);
    container.append(card);
  });
}

function openSaveTemplateDialog(composeText, envText, editingTpl = null) {
  if (!saveTemplateDialog || !saveTemplateForm) return;
  editingCustomTemplateID = editingTpl ? String(editingTpl.id || "").trim() : "";
  saveTemplateSource = { compose: String(composeText || ""), env: String(envText || "") };
  const titleEl = document.querySelector("#save-template-title");
  const submitEl = document.querySelector("#save-template-submit");
  const nameEl = document.querySelector("#save-template-name");
  const catEl = document.querySelector("#save-template-category");
  const descEl = document.querySelector("#save-template-desc");
  const composeWrap = document.querySelector("#save-template-compose-wrap");
  const composeField = document.querySelector("#save-template-compose");
  const envWrap = document.querySelector("#save-template-env-wrap");
  const envKeysField = document.querySelector("#save-template-env-keys");
  if (titleEl) titleEl.textContent = editingCustomTemplateID ? "编辑自定义模板" : "保存自定义模板";
  if (submitEl) submitEl.textContent = editingCustomTemplateID ? "保存修改" : "保存";
  if (nameEl) nameEl.value = editingTpl?.name || "";
  if (catEl) catEl.value = editingTpl?.category || "custom";
  if (descEl) descEl.value = editingTpl?.description || "";
  if (composeWrap && composeField) {
    composeWrap.hidden = !editingCustomTemplateID;
    composeField.value = editingTpl?.compose || "";
  }
  if (envWrap && envKeysField) {
    envWrap.hidden = !editingCustomTemplateID;
    envKeysField.value = Array.isArray(editingTpl?.env_keys) ? editingTpl.env_keys.join(", ") : "";
  }
  if (saveTemplateFeedback) { saveTemplateFeedback.hidden = true; saveTemplateFeedback.textContent = ""; }
  openDialog(saveTemplateDialog, nameEl);
}

document.querySelector("#compose-save-template")?.addEventListener("click", () => {
  openSaveTemplateDialog(detailComposeInput?.value || "", detailEnvInput?.value || "");
});
document.querySelector("#create-save-template")?.addEventListener("click", () => {
  openSaveTemplateDialog(composeInput?.value || "", envInput?.value || "");
});
saveTemplateClose?.addEventListener("click", () => { if (saveTemplateDialog?.open) saveTemplateDialog.close(); });
saveTemplateCancel?.addEventListener("click", () => { if (saveTemplateDialog?.open) saveTemplateDialog.close(); });
saveTemplateForm?.addEventListener("submit", async (event) => {
  event.preventDefault();
  const name = String(document.querySelector("#save-template-name")?.value || "").trim();
  const description = String(document.querySelector("#save-template-desc")?.value || "").trim();
  const category = String(document.querySelector("#save-template-category")?.value || "custom").trim();
  const isEditing = Boolean(editingCustomTemplateID);
  const composeText = isEditing
    ? String(document.querySelector("#save-template-compose")?.value || "")
    : saveTemplateSource.compose;
  if (!name || !composeText.trim()) {
    if (saveTemplateFeedback) {
      saveTemplateFeedback.textContent = "请填写模板名称并确保 Compose 内容非空。";
      saveTemplateFeedback.hidden = false;
    }
    return;
  }
  let envKeys = [];
  if (isEditing) {
    const rawKeys = String(document.querySelector("#save-template-env-keys")?.value || "");
    const normalizedLines = rawKeys
      .split(/[\n,，]+/)
      .map((item) => item.trim())
      .filter(Boolean)
      .map((item) => (item.includes("=") ? item : `${item}=`))
      .join("\n");
    envKeys = window.DockerAppComposeForm
      ? window.DockerAppComposeForm.stripEnvValuesToKeys(normalizedLines)
      : normalizedLines.split("\n").map((line) => line.split("=")[0].trim()).filter(Boolean);
  } else {
    envKeys = window.DockerAppComposeForm
      ? window.DockerAppComposeForm.stripEnvValuesToKeys(saveTemplateSource.env)
      : [];
  }
  const id = isEditing ? editingCustomTemplateID : (slugifyRepoID(name) || `tpl-${Date.now().toString(36)}`);
  try {
    const payload = isEditing
      ? await sendPluginJSON(`api/templates/${encodeURIComponent(id)}`, {
        id,
        name,
        description,
        category,
        compose: composeText,
        env_keys: envKeys,
      }, { method: "PUT" })
      : await sendPluginJSON("api/templates", {
        id,
        name,
        description,
        category,
        compose: composeText,
        env_keys: envKeys,
      });
    if (Array.isArray(payload.templates)) customTemplatesCache = payload.templates;
    else if (payload.template) {
      const idx = customTemplatesCache.findIndex((t) => t.id === payload.template.id);
      if (idx >= 0) customTemplatesCache[idx] = payload.template;
      else customTemplatesCache.push(payload.template);
    }
    customTemplatesLoaded = true;
    editingCustomTemplateID = "";
    if (saveTemplateDialog?.open) saveTemplateDialog.close();
    showStatus(isEditing ? `已更新自定义模板「${name}」（敏感变量值已自动剥离）。` : `已保存自定义模板「${name}」（敏感变量值已自动剥离）。`, false);
    if (activeTemplateCategory === "custom") renderCreateTemplates("custom");
    else syncTemplateCategoryCounts(createTemplateSearch.value.trim().toLowerCase());
  } catch (err) {
    if (saveTemplateFeedback) {
      saveTemplateFeedback.textContent = err.message || "保存模板失败";
      saveTemplateFeedback.hidden = false;
    }
  }
});

// ── Visual Form Wizard & One-Stop HTTP Ingress (R9) ───────────────────────
const createIngressEnabled = document.querySelector("#create-ingress-enabled");
const createIngressPort = document.querySelector("#create-ingress-port");
const createIngressDomain = document.querySelector("#create-ingress-domain");
const createIngressPortCount = document.querySelector("#create-ingress-port-count");

function syncCreateIngressPorts() {
  if (!createIngressPort) return;
  const prev = createIngressPort.value;
  const ports = parsePublishedPorts(composeInput?.value || "");
  if (createIngressPortCount) {
    createIngressPortCount.textContent = ports.length ? `已识别 ${ports.length} 个端口` : "";
    createIngressPortCount.hidden = ports.length === 0;
  }
  createIngressPort.replaceChildren();
  if (!ports.length) {
    const opt = document.createElement("option");
    opt.value = "";
    opt.textContent = "无发布端口";
    createIngressPort.append(opt);
    return;
  }
  ports.forEach((p) => {
    const opt = document.createElement("option");
    opt.value = String(p);
    opt.textContent = `:${p}`;
    createIngressPort.append(opt);
  });
  if (prev && ports.map(String).includes(prev)) createIngressPort.value = prev;
}

composeInput?.addEventListener("input", () => {
  syncCreateIngressPorts();
  renderTemplateAssistant();
});
envInput?.addEventListener("input", () => renderTemplateAssistant());
createAgentSelect?.addEventListener("change", () => renderTemplateAssistant());

const createTemplateAssistant = document.querySelector("#create-template-assistant");
function occupiedPortsForTargetAgent() {
  const targetAgent = (createAgentWrap && !createAgentWrap.hidden && createAgentSelect && createAgentSelect.value)
    ? String(createAgentSelect.value).trim()
    : (isFleetMode() ? "" : selectedAgentID);
  const occupied = new Map();
  (Array.isArray(lastApps) ? lastApps : []).forEach((app) => {
    if (!app) return;
    if (targetAgent && app.agent_id && app.agent_id !== targetAgent) return;
    appPorts(app).forEach((port) => {
      const p = Number(port);
      if (p > 0 && !occupied.has(p)) {
        occupied.set(p, {
          owner: app.meta?.display_name || app.name || app.id,
          unmanaged: false,
        });
      }
    });
  });
  const createPreflightState = typeof preflightState !== "undefined" ? preflightState.create : null;
  const cachedConflicts = (createPreflightState && Array.isArray(createPreflightState.portConflicts)
    && (!targetAgent || !createPreflightState.agentID || createPreflightState.agentID === targetAgent))
    ? createPreflightState.portConflicts
    : [];
  cachedConflicts.forEach((conflict) => {
    const p = Number(conflict?.port);
    if (p > 0 && !occupied.has(p)) {
      const owner = String(conflict.app_id || "").trim() || (conflict.unmanaged ? "未纳管容器" : "已有应用");
      occupied.set(p, {
        owner,
        unmanaged: Boolean(conflict.unmanaged),
      });
    }
  });
  return occupied;
}

function renderTemplateAssistant() {
  if (!createTemplateAssistant || !window.DockerAppComposeForm) return;
  const CF = window.DockerAppComposeForm;
  const composeVal = composeInput?.value || "";
  const envVal = envInput?.value || "";
  const parsedEnv = CF.parseEnvForWizard(envVal);
  const envMap = new Map(parsedEnv.rows.map((r) => [r.key, r.value]));
  const refMatches = [...composeVal.matchAll(/\$\{([A-Za-z_][A-Za-z0-9_]*)(?::[-?][^}]*)?\}/g)];
  const orderedKeys = [];
  const seenKeys = new Set();
  parsedEnv.rows.forEach((r) => { if (r.key && !seenKeys.has(r.key)) { seenKeys.add(r.key); orderedKeys.push(r.key); } });
  refMatches.forEach((m) => { if (m[1] && !seenKeys.has(m[1])) { seenKeys.add(m[1]); orderedKeys.push(m[1]); } });

  const hostPorts = CF.extractComposeHostPorts(composeVal);
  const occupiedMap = occupiedPortsForTargetAgent();
  const occupiedSet = new Set(occupiedMap.keys());
  const portConflicts = hostPorts.filter((p) => occupiedMap.has(p));

  if (!orderedKeys.length && !portConflicts.length) {
    createTemplateAssistant.replaceChildren();
    createTemplateAssistant.hidden = true;
    return;
  }

  createTemplateAssistant.replaceChildren();
  const head = document.createElement("div");
  head.className = "template-assistant__head";
  const title = document.createElement("strong");
  title.textContent = "安装向导辅助";
  const sub = document.createElement("span");
  sub.className = "hint";
  sub.textContent = "自动识别模板变量与宿主端口占用，可一键生成随机强密钥或切换空闲端口。";
  head.append(title, sub);
  createTemplateAssistant.append(head);

  if (portConflicts.length) {
    const portsBox = document.createElement("div");
    portsBox.className = "template-assistant__ports";
    portConflicts.forEach((port) => {
      const entry = occupiedMap.get(port);
      const owner = (entry && entry.owner) || "已有应用";
      const isUnmanaged = Boolean(entry && entry.unmanaged);
      const suggested = CF.suggestFreePort(port, new Set([...occupiedSet, ...hostPorts]));
      const row = document.createElement("div");
      row.className = "template-assistant__port-row";
      if (isUnmanaged) row.dataset.conflictSource = "unmanaged";
      const copy = document.createElement("span");
      copy.textContent = isUnmanaged
        ? `宿主端口 :${port} 已被未纳管容器「${owner}」占用，建议改用空闲端口 :${suggested}`
        : `宿主端口 :${port} 已被「${owner}」占用，建议改用空闲端口 :${suggested}`;
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "ui-btn ui-btn--secondary ui-btn--sm";
      btn.dataset.suggestPortFrom = String(port);
      btn.dataset.suggestPortTo = String(suggested);
      btn.textContent = `改用 :${suggested}`;
      btn.addEventListener("click", () => {
        if (!composeInput) return;
        composeInput.value = CF.replaceComposeHostPort(composeInput.value, port, suggested);
        createDraft.touch();
        paintCodeEditor(composeInput);
        updateDraftIndicators();
        syncCreateIngressPorts();
        createWizardController?.syncFromYaml();
        schedulePreflight("create", true);
        renderTemplateAssistant();
      });
      row.append(copy, btn);
      portsBox.append(row);
    });
    createTemplateAssistant.append(portsBox);
  }

  if (orderedKeys.length) {
    const varsList = document.createElement("div");
    varsList.className = "template-assistant__vars";
    orderedKeys.slice(0, 10).forEach((key) => {
      const meta = CF.describeEnvKey(key);
      const curVal = envMap.has(key) ? envMap.get(key) : "";
      const isPlaceholder = !curVal || /^(change-me|\/replace-with)/i.test(curVal);
      const row = document.createElement("div");
      row.className = "template-assistant__var-row";
      row.dataset.assistantEnvKey = key;

      const info = document.createElement("div");
      info.className = "template-assistant__var-info";
      const nameEl = document.createElement("code");
      nameEl.textContent = key;
      const descEl = document.createElement("span");
      descEl.className = "hint";
      descEl.textContent = meta.desc;
      info.append(nameEl, descEl);

      const actions = document.createElement("div");
      actions.className = "template-assistant__var-actions";
      if (isPlaceholder) {
        const badge = document.createElement("span");
        badge.className = "ui-badge ui-badge--warning";
        badge.textContent = "待填写";
        actions.append(badge);
      } else {
        const badge = document.createElement("span");
        badge.className = "ui-badge ui-badge--success";
        badge.textContent = "已配置";
        actions.append(badge);
      }
      if (meta.kind === "secret" || meta.kind === "path") {
        const genBtn = document.createElement("button");
        genBtn.type = "button";
        genBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
        genBtn.dataset.generateSecretFor = key;
        genBtn.textContent = meta.kind === "path" ? "生成随机路径" : "随机生成强密钥";
        genBtn.addEventListener("click", () => {
          if (!envInput) return;
          const secret = CF.generateStrongSecret(24, meta.kind === "path" ? "path" : "alnum");
          const parsed = CF.parseEnvForWizard(envInput.value);
          const idx = parsed.rows.findIndex((r) => r.key === key);
          if (idx >= 0) parsed.rows[idx].value = secret;
          else parsed.rows.push({ key, value: secret });
          envInput.value = CF.serializeEnvFromWizard(parsed.rows, parsed.comments);
          createDraft.touch();
          paintCodeEditor(envInput);
          envEditors.create?.syncFromTextarea();
          envEditors.create?.renderVariables();
          updateDraftIndicators();
          renderTemplateAssistant();
        });
        actions.append(genBtn);
      }
      row.append(info, actions);
      varsList.append(row);
    });
    createTemplateAssistant.append(varsList);
  }

  createTemplateAssistant.hidden = false;
}

const createWizardController = window.DockerAppComposeForm
  ? window.DockerAppComposeForm.mountCreateFormWizard({
    modeSwitch: document.querySelector("#create-mode-switch"),
    yamlPane: document.querySelector("#create-yaml-pane"),
    formPane: document.querySelector("#create-wizard-pane"),
    warningBox: document.querySelector("#create-form-warning"),
    warningResetBtn: document.querySelector("#create-form-force-reset"),
    warningBackBtn: document.querySelector("#create-form-back-yaml"),
    serviceTabs: document.querySelector("#wizard-service-tabs"),
    addServiceBtn: document.querySelector("#wizard-add-service"),
    removeServiceBtn: document.querySelector("#wizard-remove-service"),
    serviceInput: document.querySelector("#wizard-service-name"),
    containerNameInput: document.querySelector("#wizard-container-name"),
    imageInput: document.querySelector("#wizard-image"),
    restartSelect: document.querySelector("#wizard-restart"),
    commandInput: document.querySelector("#wizard-command"),
    dependsOnInput: document.querySelector("#wizard-depends-on"),
    networksInput: document.querySelector("#wizard-networks"),
    topNetworksInput: document.querySelector("#wizard-top-networks"),
    portsList: document.querySelector("#wizard-ports-list"),
    addPortBtn: document.querySelector("#wizard-add-port"),
    volumesList: document.querySelector("#wizard-volumes-list"),
    addVolumeBtn: document.querySelector("#wizard-add-volume"),
    serviceEnvList: document.querySelector("#wizard-service-env-list"),
    addServiceEnvBtn: document.querySelector("#wizard-add-service-env"),
    envList: document.querySelector("#wizard-env-list"),
    addEnvBtn: document.querySelector("#wizard-add-env"),
    composeInput,
    envInput,
    onSyncYaml: () => {
      createDraft.touch();
      paintCodeEditor(composeInput);
      updateDraftIndicators();
      envEditors.create?.renderVariables();
      schedulePreflight("create");
      syncCreateIngressPorts();
      renderTemplateAssistant();
    },
    onSyncEnv: () => {
      createDraft.touch();
      paintCodeEditor(envInput);
      envEditors.create?.syncFromTextarea();
      envEditors.create?.renderVariables();
      updateDraftIndicators();
      renderTemplateAssistant();
    },
  })
  : null;

function readOneStopIngressIntent() {
  if (!createIngressEnabled || !createIngressEnabled.checked) return null;
  const domain = String(createIngressDomain?.value || "").trim();
  const port = Number(createIngressPort?.value || 0);
  if (!domain || !port) return null;
  return { domain, port };
}

async function applyOneStopIngressAfterDeploy(appID, intent) {
  if (!appID || !intent) return null;
  try {
    await sendPluginJSON(`api/apps/${encodeURIComponent(appID)}/http-rule`, {
      domain: intent.domain,
      port: intent.port,
    });
    failedIngressContext = null;
    if (ingressRetryBanner) ingressRetryBanner.hidden = true;
    const message = `应用 ${appID} 已部署并配置 HTTP 入口 ${intent.domain}。`;
    showStatus(message, false);
    return { message, error: false, state: "succeeded" };
  } catch (err) {
    failedIngressContext = { appID, domain: intent.domain, port: intent.port };
    if (ingressRetryCopy) {
      ingressRetryCopy.textContent = `应用已成功部署，但 HTTP 入口创建失败：${err.message || "请重试"}`;
    }
    if (ingressRetryBanner) ingressRetryBanner.hidden = false;
    const message = `应用 ${appID} 已部署，但 HTTP 入口创建失败（未回滚应用）。`;
    showStatus(message, true, "partial");
    return { message, error: true, state: "partial" };
  }
}

ingressRetryBtn?.addEventListener("click", async () => {
  if (!failedIngressContext) return;
  ingressRetryBtn.disabled = true;
  try {
    const outcome = await applyOneStopIngressAfterDeploy(failedIngressContext.appID, failedIngressContext);
    await renderWorkspace().catch(() => {});
    if (outcome) showStatus(outcome.message, outcome.error, outcome.state);
  } finally {
    ingressRetryBtn.disabled = false;
  }
});
ingressOpenTabBtn?.addEventListener("click", () => {
  if (!failedIngressContext) return;
  const id = failedIngressContext.appID;
  if (ingressRetryBanner) ingressRetryBanner.hidden = true;
  setPrimarySection("apps");
  showDetail(id, "http");
});
ingressRetryDismiss?.addEventListener("click", () => {
  failedIngressContext = null;
  if (ingressRetryBanner) ingressRetryBanner.hidden = true;
});

// Pre-update backup repo select toggle visibility
document.querySelector("#update-backup-before")?.addEventListener("change", (e) => {
  const sel = document.querySelector("#update-backup-repo");
  if (sel) sel.hidden = !e.target.checked;
});
document.querySelector("#batch-update-backup-before")?.addEventListener("change", (e) => {
  const sel = document.querySelector("#batch-update-backup-repo");
  if (sel) sel.hidden = !e.target.checked;
});

// ── Unmanaged Container Import Draft & Controlled Stop (R5) ───────────────
async function openUnmanagedImportDraft({ agentID, group, draft }) {
  activeUnmanagedImport = { agentID, group, draft, stopped: false };
  await setPrimarySection("apps");
  await openCreate();
  if (idInput) idInput.value = draft.suggested_app_id || group.suggested_app_id || "";
  if (createAgentSelect && agentID) createAgentSelect.value = agentID;
  if (composeInput) {
    composeInput.value = draft.compose || "";
    paintCodeEditor(composeInput);
  }
  if (envInput) {
    envInput.value = draft.env || "";
    paintCodeEditor(envInput);
    envEditors.create?.syncFromTextarea();
  }
  createDraft.touch();
  updateDraftIndicators();
  envEditors.create?.renderVariables();
  syncCreateIngressPorts();
  schedulePreflight("create", true);

  if (createUnmanagedBanner) {
    createUnmanagedBanner.hidden = false;
    if (createUnmanagedWarnings) {
      createUnmanagedWarnings.replaceChildren();
      const notes = [...(draft.warnings || [])];
      if (Array.isArray(draft.port_conflicts) && draft.port_conflicts.length) {
        notes.unshift(`检测到宿主机端口冲突：${draft.port_conflicts.map((p) => `:${p}`).join(" ")}。可先停止原容器后再部署，或修改端口映射。`);
      }
      if (notes.length) {
        const ul = document.createElement("ul");
        ul.className = "preflight-alert__list";
        notes.forEach((n) => {
          const li = document.createElement("li");
          li.textContent = n;
          ul.append(li);
        });
        createUnmanagedWarnings.append(ul);
      }
    }
    if (createUnmanagedStopBtn) {
      createUnmanagedStopBtn.hidden = !(Array.isArray(draft.container_ids) && draft.container_ids.length > 0);
      createUnmanagedStopBtn.disabled = false;
    }
    if (createUnmanagedStopStatus) {
      createUnmanagedStopStatus.hidden = true;
      createUnmanagedStopStatus.textContent = "";
    }
  }
}

createUnmanagedStopBtn?.addEventListener("click", async () => {
  if (!activeUnmanagedImport || activeUnmanagedImport.stopped) return;
  const { agentID, draft } = activeUnmanagedImport;
  const ok = await askConfirm({
    title: "停止原未纳管容器",
    body: `确定要停止目标节点上的 ${draft.container_ids.length} 个原容器以释放端口吗？此操作不会删除原容器或数据。`,
    confirm: "停止原容器并切换",
    cancel: "取消",
    danger: true,
  });
  if (!ok) return;
  createUnmanagedStopBtn.disabled = true;
  try {
    const payload = await sendPluginJSON("api/nodes/unmanaged/stop", {
      agent_id: agentID,
      container_ids: draft.container_ids,
      confirm: true,
    });
    if (payload.container_stop && payload.container_stop.supported === false) {
      showStatus("目标节点 Agent 版本较旧，暂不支持此能力，请升级 Agent。", true);
      createUnmanagedStopBtn.disabled = false;
      return;
    }
    activeUnmanagedImport.stopped = true;
    createUnmanagedStopBtn.hidden = true;
    if (createUnmanagedStopStatus) {
      createUnmanagedStopStatus.textContent = "原容器已停止";
      createUnmanagedStopStatus.hidden = false;
    }
    schedulePreflight("create", true);
    showStatus("已停止原容器，现在可以部署接管。", false);
  } catch (err) {
    createUnmanagedStopBtn.disabled = false;
    showStatus(err.message || "停止原容器失败", true);
  }
});

createPanel?.addEventListener("close", () => {
  activeUnmanagedImport = null;
  if (createUnmanagedBanner) createUnmanagedBanner.hidden = true;
  if (createIngressEnabled) createIngressEnabled.checked = false;
  if (createIngressDomain) createIngressDomain.value = "";
  createWizardController?.reset();
});

const scheduleOverrideDialog = document.querySelector("#schedule-app-override-dialog");
document.querySelector("#schedule-override-close")?.addEventListener("click", () => {
  if (scheduleOverrideDialog?.open) scheduleOverrideDialog.close();
});
document.querySelector("#schedule-override-cancel")?.addEventListener("click", () => {
  if (scheduleOverrideDialog?.open) scheduleOverrideDialog.close();
});

// ── 4-Section Primary Navigation & Modular Views Initialization ───────────
const resourcesView = window.DockerAppResourcesView
  ? window.DockerAppResourcesView.createResourcesView({
    root: sectionResourcesEl,
    panelJSON,
    sendPluginJSON,
    iconNode,
    showStatus,
    askConfirm,
    formatFileSize,
    formatTime: formatCompactTime,
    getAgents: () => agentsCache,
    getApps: () => lastApps,
    getSelectedAgentID: () => selectedAgentID,
    isFleetMode,
    isAgentOnline,
    agentDisplayName,
    openDiskCleanup: (agentID) => runDiskCleanup(agentID),
    openUnmanagedImportDraft,
    onOpenApp: async (appID) => {
      if (!appID || busy) return;
      await setPrimarySection("apps");
      await showDetail(appID, "overview");
    },
    onFreshness: (info) => {
      if (!info || !info.observedAt) updateWorkspaceFreshness(null, { section: "resources", clear: true });
      else updateWorkspaceFreshness(info.observedAt, { section: "resources", stale: Boolean(info.stale), refreshing: Boolean(info.refreshing) });
    },
    onTabChange: () => {
      if (primarySection === "resources") syncLocation();
      syncTabScrollCues(document.querySelector("#resources-tabs"));
    },
  })
  : { activate() {}, deactivate() {}, refresh() {} };

const activityView = window.DockerAppActivityView
  ? window.DockerAppActivityView.createActivityView({
    sectionRoot: sectionActivityEl,
    dockRoot: taskDockEl,
    navBadge: primaryNavActivityBadge,
    panelJSON,
    sendPluginJSON,
    showStatus,
    formatTime: formatCompactTime,
    getApps: () => lastApps,
    resolveAgentName: (id) => {
      const agent = agentByID(id);
      return agent ? agentDisplayName(agent) : id;
    },
    onOpenActivitySection: () => setPrimarySection("activity"),
    onOpenDeployTask: (task) => openDeployTaskModal(task),
    onFreshness: (observedAt) => {
      if (observedAt) updateWorkspaceFreshness(observedAt, { section: "activity" });
    },
  })
  : { activate() {}, deactivate() {}, bootstrap() {}, trackTask() {}, refresh() {} };

trackAsyncTask = (task, opts) => activityView.trackTask(task, opts);

const automationView = window.DockerAppAutomationView
  ? window.DockerAppAutomationView.createAutomationView({
    backupSchedulesPanel: document.querySelector("#backup-center-schedules"),
    autoUpdatePanel: document.querySelector("#backup-center-autoupdate"),
    overrideDialog: scheduleOverrideDialog,
    openDialog,
    panelJSON: async (...args) => {
      const res = await panelJSON(...args);
      if (typeof updateWorkspaceFreshness === "function") {
        updateWorkspaceFreshness(new Date(), { section: "automation" });
      }
      return res;
    },
    sendPluginJSON,
    sendPluginDelete,
    showStatus,
    iconNode,
    getApps: () => lastApps,
    getRepositories: () => Array.isArray(backupCenterState.repositories) ? backupCenterState.repositories : [],
    formatTime: formatCompactTime,
    onTrackTask: (task, opts) => trackAsyncTask(task, opts),
    onFreshness: (observedAt) => {
      if (observedAt && typeof updateWorkspaceFreshness === "function") {
        updateWorkspaceFreshness(observedAt, { section: "automation" });
      }
    },
    onOpenReposTab: () => setPrimarySection("automation", { tab: "repos" }),
    onOpenAppCompose: async (appID) => {
      await setPrimarySection("apps");
      if (appID) showDetail(appID, "compose");
    },
  })
  : { load() {}, render() {} };

function syncAutomationViewApps() {
  if ((primarySection === "automation" || view === "backup-center")
    && (backupCenterTab === "schedules" || backupCenterTab === "autoupdate")
    && typeof automationView?.render === "function") {
    automationView.render();
  }
}

function loadAutomationSchedules() {
  return automationView.load();
}

const notificationsView = window.DockerAppNotificationsView
  ? window.DockerAppNotificationsView.createNotificationsView({
    panel: document.querySelector("#backup-center-notifications"),
    dialog: document.querySelector("#notify-channel-dialog"),
    openDialog,
    confirmAction: ({ title, message, confirmLabel, danger }) => askConfirm({
      title,
      body: message,
      confirm: confirmLabel || "确定",
      danger: Boolean(danger),
    }),
    panelJSON: async (...args) => {
      const res = await panelJSON(...args);
      if (typeof updateWorkspaceFreshness === "function") {
        updateWorkspaceFreshness(new Date(), { section: "automation" });
      }
      return res;
    },
    sendPluginJSON,
    sendPluginDelete,
    showStatus,
    iconNode,
    getApps: () => lastApps,
    formatTime: formatCompactTime,
    onCountChange: (count) => {
      const label = document.querySelector("#backup-tab-notifications > span");
      if (!label) return;
      if (count > 0) label.dataset.count = String(count);
      else delete label.dataset.count;
    },
  })
  : { load() {}, render() {}, openCreate() {}, getChannels() { return []; } };

function loadNotificationChannels() {
  return notificationsView.load();
}

function syncPrimaryNavUI() {
  if (primaryNavBar) primaryNavBar.hidden = false;
  if (!primaryNav) return;
  let activeBtn = null;
  primaryNav.querySelectorAll("[data-primary-nav]").forEach((btn) => {
    const active = btn.dataset.primaryNav === primarySection;
    btn.setAttribute("aria-selected", String(active));
    btn.tabIndex = active ? 0 : -1;
    if (active) activeBtn = btn;
  });
  if (activeBtn && primaryNav.scrollWidth > primaryNav.clientWidth + 1
    && typeof activeBtn.scrollIntoView === "function") {
    activeBtn.scrollIntoView({ block: "nearest", inline: "nearest" });
  }
  syncTabScrollCues(primaryNav);
}

async function setPrimarySection(nextSection, options = {}) {
  const valid = new Set(["apps", "resources", "automation", "activity"]);
  const target = valid.has(nextSection) ? nextSection : "apps";
  if (target === primarySection && target !== "automation") {
    syncPrimaryNavUI();
    renderWorkspaceFreshness();
    return;
  }
  if (primarySection === "apps" && target !== "apps" && !(await confirmLeaveEditor())) return;

  if (primarySection === "resources") resourcesView.deactivate();
  if (primarySection === "activity") activityView.deactivate();
  if (primarySection === "apps") stopLogPolling();

  primarySection = target;
  syncPrimaryNavUI();
  renderWorkspaceFreshness();

  if (sectionResourcesEl) sectionResourcesEl.hidden = target !== "resources";
  if (sectionActivityEl) sectionActivityEl.hidden = target !== "activity";

  if (target === "automation") {
    await openBackupCenter(options.tab || backupCenterTab || "snapshots");
    if (typeof syncDeployDockItem === "function") syncDeployDockItem();
    return;
  }
  if (backupCenterView) backupCenterView.hidden = true;
  if (view === "backup-center") {
    view = "list";
    syncLocation();
  }

  if (target === "apps") {
    if (lastRenderedAgentID === selectedAgentID && (isFleetMode() || (agentOnline && engineReady))) {
      showContext("");
      if (workspaceNode) workspaceNode.hidden = false;
      syncDeployToggleVisibility();
      syncListPanel();
      syncLocation();
      if (typeof hydrateAppStats === "function" && lastApps.length > 0) void hydrateAppStats();
    } else {
      await renderWorkspace().catch(() => {});
    }
    if (typeof syncDeployDockItem === "function") syncDeployDockItem();
    return;
  }

  if (workspaceNode) workspaceNode.hidden = true;
  if (contextNode) contextNode.hidden = true;
  if (engineGuide) engineGuide.hidden = true;
  syncDeployToggleVisibility();
  syncLocation();

  if (target === "resources") {
    resourcesView.activate();
    if (options.tab && typeof resourcesView.setTab === "function") {
      await resourcesView.setTab(options.tab);
    }
    syncTabScrollCues(document.querySelector("#resources-tabs"));
  } else if (target === "activity") {
    activityView.activate();
  }
  if (typeof syncDeployDockItem === "function") syncDeployDockItem();
}

primaryNav?.addEventListener("click", (event) => {
  const btn = event.target.closest("[data-primary-nav]");
  if (!btn || busy) return;
  setPrimarySection(btn.dataset.primaryNav);
});

// ── Global Cmd/Ctrl+K Command Palette ─────────────────────────────────────
const commandPalette = window.DockerAppUX
  ? window.DockerAppUX.createCommandPalette({
    dialog: document.querySelector("#command-palette-dialog"),
    input: document.querySelector("#cmdk-input"),
    list: document.querySelector("#cmdk-list"),
    emptyNode: document.querySelector("#cmdk-empty"),
    getItems: (query) => {
      const items = [];
      // 1. Loaded Apps
      (lastApps || []).forEach((app) => {
        const displayName = app.meta?.display_name || app.name || app.id;
        const nodeName = agentDisplayName(agentByID(app.agent_id)) || app.agent_id || "";
        const iconKey = window.DockerAppCatalog ? window.DockerAppCatalog.resolveAppIconKey(app) : "container";
        const iconHtml = window.DockerAppCatalog ? window.DockerAppCatalog.renderIconSVG(iconKey, "ui-icon") : "";
        const stBadge = app.status || "";
        const badgeClass = stBadge === "运行中" ? "ui-badge--success" : (stBadge === "异常" ? "ui-badge--danger" : "ui-badge--neutral");
        items.push({
          group: "应用",
          title: displayName,
          subtitle: [app.id, isFleetMode() ? nodeName : "", app.meta?.group ? `分组：${app.meta.group}` : ""].filter(Boolean).join(" · "),
          keywords: [app.id, displayName, nodeName, ...(app.services || []), ...(app.ports || []).map((p) => `:${p}`)].join(" "),
          iconHtml,
          badge: appHasUpdate(app) ? "可更新" : stBadge,
          badgeClass: appHasUpdate(app) ? "ui-badge--warning" : badgeClass,
          priority: 40,
          run: async () => {
            await setPrimarySection("apps");
            showDetail(app.id, "overview");
          },
        });
        if (query) {
          items.push({
            group: "应用",
            title: `${displayName} · 查看日志`,
            subtitle: `打开 ${app.id} 实时日志诊断台`,
            keywords: `logs 日志 ${app.id} ${displayName}`,
            icon: "i-terminal",
            priority: 25,
            run: async () => {
              await setPrimarySection("apps");
              showDetail(app.id, "logs");
            },
          });
        }
      });

      // 2. Quick Actions & Views
      if (canDeployNow()) {
        items.push({
          group: "快捷操作",
          title: "部署新应用",
          subtitle: "打开精选模板库与分屏 Compose 编排工作台",
          keywords: "deploy new create compose 部署 新建",
          icon: "i-plus",
          priority: 50,
          run: () => deployToggle?.click(),
        });
      }
      items.push(
        {
          group: "快捷操作",
          title: "入口与端口拓扑视图",
          subtitle: "查看 NRE 域名反代映射、未绑定端口与端口冲突",
          keywords: "topology ingress domain port 拓扑 域名 端口 反代",
          icon: "i-route",
          priority: 38,
          run: async () => {
            await setPrimarySection("apps");
            if (view === "detail") await leaveDetail();
            appViewMode = "topology";
            try { localStorage.setItem(VIEW_MODE_KEY, appViewMode); } catch (_err) { /* ignore */ }
            renderAppsTopology(lastApps);
            applyInventoryFilter();
          },
        },
        {
          group: "快捷操作",
          title: "通知告警渠道",
          subtitle: "配置 Webhook、Telegram、Discord、Ntfy、Bark、飞书、企微与钉钉告警",
          keywords: "notifications alert webhook telegram discord ntfy bark feishu wecom dingtalk 通知 告警",
          icon: "i-bell",
          priority: 29,
          run: () => setPrimarySection("automation", { tab: "notifications" }),
        },
        {
          group: "快捷操作",
          title: "刷新当前视图",
          subtitle: "重新探测节点引擎与最新应用状态",
          keywords: "refresh reload 刷新",
          icon: "i-refresh",
          priority: 30,
          run: () => document.querySelector("#workspace-refresh")?.click(),
        },
        {
          group: "快捷操作",
          title: "键盘快捷键",
          subtitle: "查看导航、搜索与编辑快捷键列表",
          keywords: "shortcuts keyboard help 快捷键 帮助",
          icon: "i-command",
          shortcut: "?",
          priority: 26,
          run: () => shortcutHelpModal?.open(),
        },
        {
          group: "工作区",
          title: "应用总览",
          subtitle: "管理节点上的 Compose 应用与状态",
          keywords: "apps 应用",
          icon: "i-container",
          priority: 20,
          run: () => setPrimarySection("apps"),
        },
        {
          group: "工作区",
          title: "节点与资源",
          subtitle: "4 类磁盘清理、镜像/卷/网络与未纳管容器发现",
          keywords: "resources disk images volumes networks unmanaged 资源 磁盘 镜像 未纳管",
          icon: "i-server",
          priority: 20,
          run: () => setPrimarySection("resources"),
        },
        {
          group: "工作区",
          title: "自动化与备份",
          subtitle: "S3 备份仓库池、快照恢复、定时备份与自动更新策略",
          keywords: "backup automation s3 schedule snapshot 备份 自动化 定时",
          icon: "i-database",
          priority: 20,
          run: () => setPrimarySection("automation"),
        },
        {
          group: "工作区",
          title: "活动与任务",
          subtitle: "查看进行中后台任务与运维审计历史",
          keywords: "activity tasks audit 活动 任务",
          icon: "i-pulse",
          priority: 20,
          run: () => setPrimarySection("activity"),
        },
      );

      // 3. Nodes
      if (Array.isArray(agentsCache) && agentsCache.length > 1) {
        items.push({
          group: "切换节点",
          title: "全部节点",
          subtitle: `跨 ${agentsCache.length} 台节点总览所有应用与入口`,
          keywords: "all nodes fleet 全部节点",
          icon: "i-server",
          badge: selectedAgentID === ALL_NODES_ID ? "当前" : "",
          badgeClass: "ui-badge--primary",
          priority: 15,
          run: () => {
            if (selectedAgentID !== ALL_NODES_ID) agentPicker.select(ALL_NODES_ID);
          },
        });
      }
      (agentsCache || []).forEach((agent) => {
        const label = agentDisplayName(agent) || agent.id;
        items.push({
          group: "切换节点",
          title: label,
          subtitle: `节点 ID：${agent.id}`,
          keywords: `node agent 节点 ${label} ${agent.id}`,
          icon: "i-server",
          badge: selectedAgentID === agent.id ? "当前" : "",
          badgeClass: "ui-badge--primary",
          priority: 14,
          run: () => {
            if (selectedAgentID !== agent.id) agentPicker.select(agent.id);
          },
        });
      });

      // 4. Curated Templates (quick install)
      if (canDeployNow() && window.DockerAppCatalog?.TEMPLATES) {
        window.DockerAppCatalog.TEMPLATES.forEach((tpl) => {
          if (tpl.id === "blank") return;
          items.push({
            group: "精选模板",
            title: `一键部署：${tpl.name}`,
            subtitle: tpl.tagline || "",
            keywords: `template install 模板 ${tpl.id} ${tpl.name} ${tpl.tagline} ${tpl.category}`,
            iconHtml: window.DockerAppCatalog.renderIconSVG(tpl.icon || "container", "ui-icon"),
            priority: query ? 28 : 5,
            run: async () => {
              await openCreate();
              await applyCreateTemplate(tpl.id);
            },
          });
        });
      }
      return items;
    },
    onSelect: (item) => {
      if (item && typeof item.run === "function") void item.run();
    },
  })
  : null;

const shortcutHelpModal = window.DockerAppUX && typeof window.DockerAppUX.createShortcutHelpModal === "function"
  ? window.DockerAppUX.createShortcutHelpModal({
    shortcuts: [
      { keys: ["⌘K", "Ctrl+K"], label: "打开全局命令面板" },
      { keys: ["/"], label: "聚焦应用搜索框" },
      { keys: ["j", "k"], label: "在应用列表中上下切换" },
      { keys: ["Enter"], label: "打开当前选中的应用" },
      { keys: ["⌘S", "Ctrl+S"], label: "保存 Compose 或文件编辑" },
      { keys: ["Esc"], label: "关闭当前弹窗或返回列表" },
      { keys: ["?"], label: "打开或关闭快捷键帮助" },
    ],
  })
  : null;

if (!/Mac|iPhone|iPad/.test(navigator.platform)) {
  document.querySelector(".cmdk-trigger__kbd").textContent = "Ctrl K";
}
document.querySelector("#cmdk-trigger")?.addEventListener("click", () => commandPalette?.open());
document.querySelector("#sidebar-cmdk")?.addEventListener("click", () => commandPalette?.open());
document.addEventListener("keydown", (event) => {
  if ((event.metaKey || event.ctrlKey) && !event.altKey && !event.shiftKey && event.key.toLowerCase() === "k") {
    event.preventDefault();
    if (commandPalette?.isOpen()) commandPalette.close();
    else commandPalette?.open();
    return;
  }
  if (event.key === "?" && !event.ctrlKey && !event.metaKey && !event.altKey && !event.isComposing) {
    const target = event.target;
    const editable = target instanceof HTMLElement
      && (target.matches("input, textarea, select") || target.isContentEditable);
    if (editable) return;
    if (shortcutHelpModal?.isOpen()) {
      event.preventDefault();
      shortcutHelpModal.close(true);
      return;
    }
    if (document.querySelector("dialog[open]")) return;
    event.preventDefault();
    shortcutHelpModal?.open();
  }
});

const loadEngine = async () => {
  if (!selectedAgentID) return null;
  const snapshot = contextSnapshot();
  const signal = workspaceAbortController?.signal;
  const payload = await panelJSON(
    `api/engine?agent_id=${encodeURIComponent(snapshot.agent)}`,
    signal ? { signal } : {},
  );
  const engine = payload.engine || null;
  if (contextCurrent(snapshot)) {
    rememberEngine(snapshot.agent, engine);
    agentPicker.refresh();
  }
  return engine;
};

const renderWorkspace = async () => {
  const forceRefresh = pendingForceRefresh;
  pendingForceRefresh = false;
  const inAppsStart = primarySection === "apps";
  if (inAppsStart) clearWorkspaceStale();
  const seq = ++workspaceSeq;
  const signal = resetWorkspaceControllers();
  const snapshot = contextSnapshot();
  const pendingRestore = restoreTarget;
  restoreTarget = null;
  const keepDetailID = inAppsStart ? (view === "detail" ? selectedAppID : (pendingRestore ? pendingRestore.app : "")) : "";
  const keepDetailApp = detailApp;
  const composeRevision = composeDraft.revision;
  const keepSection = view === "detail" ? detailSection : (pendingRestore ? pendingRestore.section : "overview");
  const agent = selectedAgent();
  agentOnline = isFleetMode() ? agentsCache.some(isAgentOnline) : isAgentOnline(agent);
  const preserveSameNode = Boolean(selectedAgentID && selectedAgentID === lastRenderedAgentID && lastApps.length > 0 && agentOnline);
  const cachedReady = !isFleetMode() && selectedAgentID ? cachedEngine(selectedAgentID) : null;
  if (!preserveSameNode || !cachedReady?.ready) {
    engineReady = false;
    lastEngine = null;
  }
  if (inAppsStart) {
    deniedNode.hidden = true;
    unavailableNode.hidden = true;
    if (backupCenterView) backupCenterView.hidden = true;
    if (view === "backup-center") view = "list";
    closeCreate();
    showStatus("", false);
  }
  const navigation = navigationSnapshot();
  if (!preserveSameNode || !inAppsStart) {
    workspaceNode.hidden = true;
    if (!preserveSameNode) {
      emptyNode.hidden = true;
      renderApps([]);
    }
  }
  if (!selectedAgentID) {
    lastRenderedAgentID = "";
    if (view === "detail") leaveDetail({ force: true });
    renderEngineBadge(null);
    if (typeof syncAutomationViewApps === "function") syncAutomationViewApps();
    if (primarySection === "apps") showContext(agentsCache.length ? "empty" : "undeployed");
    return;
  }
  if (isFleetMode()) {
    lastRenderedAgentID = selectedAgentID;
    return await renderFleetWorkspace({ seq, snapshot, navigation, keepDetailID, keepDetailApp, keepSection, composeRevision, forceRefresh, signal });
  }
  if (!agentOnline) {
    lastRenderedAgentID = "";
    workspaceNode.hidden = true;
    renderApps([]);
    if (typeof syncAutomationViewApps === "function") syncAutomationViewApps();
    if (view === "detail") leaveDetail({ force: true });
    renderEngineBadge(null);
    if (primarySection === "apps") showContext("offline");
    return;
  }
  if (primarySection === "apps") showContext("");
  const appsPath = forceRefresh
    ? `api/apps?agent_id=${encodeURIComponent(snapshot.agent)}&refresh=1`
    : `api/apps?agent_id=${encodeURIComponent(snapshot.agent)}`;
  // When this node's engine is already known ready, fire app list in parallel
  // with loadEngine() to eliminate a sequential WAN waterfall without probing
  // /api/apps for unverified, denied, or missing-Docker nodes.
  const knownReadyEngine = cachedEngine(snapshot.agent)?.ready === true;
  const appsPromise = knownReadyEngine
    ? panelJSON(appsPath, { signal }).then(
      (value) => ({ ok: true, value }),
      (error) => ({ ok: false, error }),
    )
    : null;
  let engine = null;
  try {
    engine = await loadEngine();
  } catch (error) {
    if (isAbortError(error) || seq !== workspaceSeq) return;
    lastRenderedAgentID = "";
    workspaceNode.hidden = true;
    renderApps([]);
    if (typeof syncAutomationViewApps === "function") syncAutomationViewApps();
    if (view === "detail") leaveDetail({ force: true });
    renderEngineBadge(null);
    if (primarySection === "apps") {
      showContext(error.denied ? "denied" : "detection-failed");
      if (error.denied) engineStatus.textContent = "无权管理该节点";
    }
    return false;
  }
  if (seq !== workspaceSeq) return;
  lastEngine = engine;
  engineReady = engine?.ready === true;
  renderEngineBadge(engine);
  if (!engineReady) {
    lastRenderedAgentID = "";
    workspaceNode.hidden = true;
    renderApps([]);
    if (typeof syncAutomationViewApps === "function") syncAutomationViewApps();
    if (view === "detail") leaveDetail({ force: true });
    if (primarySection === "apps") {
      renderGuide(engine);
      showContext(executionFaceUnavailable(engine) ? "execution-unavailable" : engine?.state === "missing" ? "unready" : "detection-failed");
    }
    return false;
  }
  if (primarySection === "apps") {
    showContext("");
    workspaceNode.hidden = false;
  } else {
    workspaceNode.hidden = true;
  }
  let payload;
  if (appsPromise) {
    const appsOutcome = await appsPromise;
    if (!appsOutcome.ok) {
      const error = appsOutcome.error;
      if (isAbortError(error) || seq !== workspaceSeq || !navigationCurrent(navigation)) return;
      throw error;
    }
    payload = appsOutcome.value;
  } else {
    try {
      payload = await panelJSON(appsPath, { signal });
    } catch (error) {
      if (isAbortError(error) || seq !== workspaceSeq || !navigationCurrent(navigation)) return;
      throw error;
    }
  }
  if (seq !== workspaceSeq || !contextCurrent(snapshot)) return;
  lastRenderedAgentID = snapshot.agent;
  // Collection data belongs to the node; restoring a detail page also belongs to
  // the exact navigation and detail object that initiated this refresh.
  renderApps(payload.apps);
  if (typeof syncAutomationViewApps === "function") syncAutomationViewApps();
  if (!forceRefresh) {
    void hydrateAppsRuntime({ seq, snapshot, apps: payload.apps });
  }
  if (primarySection !== "apps") {
    workspaceNode.hidden = true;
    return !payload.error;
  }
  if (!navigationCurrent(navigation) || detailApp !== keepDetailApp) return;
  if (payload.error) showStatus(payload.error, true);
  if (keepDetailID) {
    const stillThere = (payload.apps || []).some((app) => app.id === keepDetailID);
    if (!stillThere) {
      if (activeDrafts().some((item) => item.active && item.draft?.dirty)) {
        showStatus("应用已不存在，当前编辑已保留。", true);
        return false;
      }
      showStatus("应用已不存在。", true);
      leaveDetail({ force: true });
      return;
    }
    pendingDetailForceRefresh = forceRefresh;
    const restored = await showDetail(keepDetailID, keepSection, composeRevision);
    return payload.error ? false : restored;
  } else {
    syncListPanel();
    return !payload.error;
  }
};

(async () => {
  try {
    await loadAgents();
    if (primaryNavBar) primaryNavBar.hidden = false;
    syncPrimaryNavUI();
    if (restoreTarget && restoreTarget.primarySection === "automation") {
      const initialTab = restoreTarget.tab || "snapshots";
      restoreTarget = null;
      primarySection = "automation";
      syncPrimaryNavUI();
      await openBackupCenter(initialTab);
      void renderWorkspace().then(() => syncDeployToggleVisibility()).catch(() => {});
    } else if (restoreTarget && restoreTarget.primarySection === "resources") {
      const initialTab = restoreTarget.tab || "images";
      restoreTarget = null;
      await setPrimarySection("resources", { tab: initialTab });
      void renderWorkspace().then(() => syncDeployToggleVisibility()).catch(() => {});
    } else if (restoreTarget && restoreTarget.primarySection === "activity") {
      restoreTarget = null;
      await setPrimarySection("activity");
      void renderWorkspace().then(() => syncDeployToggleVisibility()).catch(() => {});
    } else {
      await renderWorkspace();
    }
    activityView.bootstrap();
    loadingNode.hidden = true;
  } catch (error) {
    loadingNode.hidden = true;
    if (error.denied) deniedNode.hidden = false;
    else {
      unavailableNode.hidden = false;
      unavailableNode.textContent = error.message || unavailableNode.textContent;
    }
  }
})();
