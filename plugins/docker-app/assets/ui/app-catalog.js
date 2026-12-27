// docker-app catalog/inventory orchestration, fleet view, batch lifecycle, batch update & disk cleanup.
const paintSectionCounts = (app) => {
  if (!detailNav) return;
  const rules = Array.isArray(app.rules) ? app.rules : [];
  const records = Array.isArray(app.backups) ? app.backups : [];
  const counts = {
    http: app.rules_error ? 0 : rules.length,
    backup: app.backups_error ? 0 : records.length,
  };
  detailNav.querySelectorAll("[data-section]").forEach((tab) => {
    const label = tab.querySelector("span");
    if (!label) return;
    const count = counts[tab.dataset.section] || 0;
    if (count > 0) label.dataset.count = String(count);
    else delete label.dataset.count;
  });
};

const paintDetail = (app, composeRevision) => {
  const appChanged = !detailApp || detailApp.id !== app.id;
  if (appChanged || detailApp?.agent_id !== app.agent_id) filesWorkspace.unbind();
  detailApp = app;
  selectedAppID = app.id;
  markSelectedApp(app.id);
  const displayTitle = app.meta?.display_name || app.name || app.id;
  if (detailTitle) {
    if (app.meta?.display_name) detailTitle.textContent = app.meta.display_name;
    else detailTitle.textContent = app.name || app.id;
  }
  const detailMark = document.querySelector("#detail-mark");
  if (detailMark) {
    if (window.DockerAppCatalog) {
      window.DockerAppCatalog.applyAppIconNode(detailMark, app);
    } else {
      const mark = appMark(displayTitle);
      detailMark.textContent = mark.letters;
      detailMark.dataset.tone = mark.tone;
    }
  }
  document.querySelector("#detail-context").textContent = [agentDisplayName(effectiveAgentFor(app)) || app.agent_id, app.id].filter(Boolean).join(" · ");
  const detailOperable = isAppNodeReady(app);
  if (composeSubmit) {
    composeSubmit.disabled = busy || (isFleetMode() && !detailOperable);
    composeSubmit.title = isFleetMode() && !detailOperable ? "目标节点离线或未就绪，写操作已禁用" : "";
  }
  if (detailStatus) {
    const hasUpdate = app.notice === "有新版本" || app.status === "有新版本";
    const status = app.status && app.status !== "有新版本" ? app.status : (hasUpdate ? "有新版本" : "");
    detailStatus.textContent = status;
    detailStatus.hidden = !status;
    if (status) detailStatus.dataset.status = status;
    else delete detailStatus.dataset.status;
  }
  const openURL = firstEnabledRuleURL(app);
  if (detailOpen) {
    detailOpen.hidden = !openURL;
    const openLabel = detailOpen.querySelector("span");
    if (openLabel) openLabel.textContent = "打开";
    else detailOpen.textContent = "打开";
    if (openURL) detailOpen.setAttribute("href", openURL);
    else detailOpen.removeAttribute("href");
  }
  if (detailDomain) {
    const rule = (Array.isArray(app.rules) ? app.rules : []).find((item) => item.enabled !== false && String(item.domain || "").trim());
    const domain = rule ? String(rule.domain || "").trim() : "";
    detailDomain.hidden = !domain;
    detailDomain.textContent = domain ? displayHost(openURL || domain) : "";
    if (openURL) detailDomain.setAttribute("href", openURL);
    else if (domain) detailDomain.setAttribute("href", /^https?:\/\//i.test(domain) ? domain : `https://${domain}`);
    else detailDomain.removeAttribute("href");
  }
  const actionsByID = new Map((Array.isArray(app.actions) ? app.actions : []).map((action) => [action.id, action]));
  [
    ["start", detailStart],
    ["stop", detailStop],
    ["restart", detailRestart],
  ].forEach(([id, button]) => {
    if (!button) return;
    const action = actionsByID.get(id);
    button.hidden = !action;
    if (!action) return;
    const label = action.label || id;
    const span = button.querySelector("span");
    if (span) span.textContent = label;
    else button.textContent = label;
    if (isFleetMode() && !detailOperable) {
      button.disabled = true;
      button.title = "目标节点离线或未就绪，写操作已禁用";
    } else if (!busy) {
      button.disabled = false;
      button.title = "";
    }
  });
  // R4: the header keeps a single filled primary — open when the app has an
  // entry, otherwise the lifecycle action the API actually allows.
  setDetailPrimary(openURL ? "open" : actionsByID.has("restart") ? "restart" : actionsByID.has("start") ? "start" : "");
  if (typeof renderDetailMetaBar === "function") renderDetailMetaBar(app);
  paintSectionCounts(app);
  renderOverview(app);
  if (composeFilledFor !== app.id) fillCompose(app, composeRevision);
  renderHTTP(app);
  renderBackup(app);
  fillLogServices(app);
  if (isAppBusyLocal(app.id)) applyAppBusyDOM(app.id, true);
  if (appChanged) {
    setLogsFullscreen(false);
    resetLogsFilters();
    resetLogsTerminal();
  }
  scheduleImageRefresh([app]);
};

const setDetailSection = async (section) => {
  const navigation = navigationSnapshot();
  const next = appReadOnly && ["files", "logs"].includes(section) ? "overview" : section || "overview";
  const previousSection = detailSection;
  if (next !== "files" && !(await filesWorkspace.confirmLeave())) return false;
  if (!navigationCurrent(navigation)) return false;
  if (next !== detailSection) advanceNavigation();
  if (detailSection === "logs" && next !== "logs") {
    setLogsFullscreen(false);
    stopLogPolling();
  }
  detailSection = next;
  if (view === "detail") syncLocation();
  document.querySelectorAll("[data-section-panel]").forEach((panel) => {
    panel.hidden = panel.getAttribute("data-section-panel") !== next;
  });
  if (detailNav) {
    detailNav.querySelectorAll("[data-section]").forEach((button) => {
      const selected = button.dataset.section === next;
      button.setAttribute("aria-current", selected ? "page" : "false");
      button.setAttribute("aria-selected", String(selected));
      button.tabIndex = selected ? 0 : -1;
    });
    // R11: a scrolling tab strip keeps the active entry in view, including
    // when a section is restored from the URL or moved to with the keyboard.
    const activeTab = detailNav.querySelector(`[data-section="${next}"]`);
    if (activeTab && detailNav.scrollWidth > detailNav.clientWidth + 1
      && typeof activeTab.scrollIntoView === "function") {
      activeTab.scrollIntoView({ block: "nearest", inline: "nearest" });
    }
    if (typeof syncTabScrollCues === "function") syncTabScrollCues(detailNav);
  }
  if (next === "files" && detailApp) filesWorkspace.bind(detailApp);
  if (next === "compose") {
    paintCodeEditor(detailComposeInput);
    paintCodeEditor(detailEnvInput);
    if (detailApp && typeof schedulePreflight === "function") {
      schedulePreflight("compose", true);
    }
  }
  if (next === "logs") {
    if (pendingLogService && logsService && Array.from(logsService.options).some((opt) => opt.value === pendingLogService)) {
      logsService.value = pendingLogService;
      pendingLogService = "";
    }
    if (previousSection !== "logs") logsPaused = false;
    if (logsPause) {
      logsPause.textContent = logsPaused ? "继续" : "暂停";
      logsPause.setAttribute("aria-pressed", String(logsPaused));
    }
    if (logsRefresh) logsRefresh.dataset.action = "logs";
    startLogPolling();
  }
  return true;
};

// R2: the current application and section stay addressable so a reload returns to them.
const syncLocation = () => {
  const url = new URL(window.location.href);
  if (selectedAgentID) url.searchParams.set("agent_id", selectedAgentID);
  else url.searchParams.delete("agent_id");
  if (primarySection === "automation" || view === "backup-center") {
    url.searchParams.delete("view");
    url.searchParams.delete("app");
    url.searchParams.set("section", "automation");
    url.searchParams.set("tab", backupCenterTab || "snapshots");
  } else if (primarySection === "resources") {
    url.searchParams.delete("view");
    url.searchParams.delete("app");
    url.searchParams.set("section", "resources");
    const resTab = typeof resourcesView?.getActiveTab === "function" ? resourcesView.getActiveTab() : "";
    if (resTab) url.searchParams.set("tab", resTab);
    else url.searchParams.delete("tab");
  } else if (primarySection === "activity") {
    url.searchParams.delete("view");
    url.searchParams.delete("app");
    url.searchParams.delete("tab");
    url.searchParams.set("section", "activity");
  } else if (view === "detail" && selectedAppID) {
    url.searchParams.delete("view");
    url.searchParams.delete("tab");
    url.searchParams.set("app", selectedAppID);
    url.searchParams.set("section", detailSection || "overview");
  } else {
    url.searchParams.delete("view");
    url.searchParams.delete("tab");
    url.searchParams.delete("app");
    url.searchParams.delete("section");
  }
  if (url.href !== window.location.href) window.history.replaceState({}, "", url);
};

let inventoryReturn = null;
const inventoryFocus = (id) => {
  const active = document.activeElement;
  const row = active?.closest(".app-card, [data-app-row], [data-topology-app]");
  if (!id && !row) return null;
  return {
    id: id || row.dataset.id || row.dataset.appRow || row.dataset.topologyApp,
    action: active?.dataset.action || active?.dataset.topologyAction || "",
    topologyKey: active?.dataset.topologyKey,
    checkbox: active?.matches('input[type="checkbox"]'),
    scroll: window.scrollY,
  };
};

const restoreInventoryFocus = (saved, returning = false) => {
  if (!saved || view !== "list" || primarySection !== "apps") return;
  const key = CSS.escape(saved.id);
  const action = CSS.escape(saved.action);
  let target;
  if (appViewMode === "topology") {
    const match = `[data-topology-app="${key}"]`;
    const entry = saved.topologyKey ? `[data-topology-key="${CSS.escape(saved.topologyKey)}"]` : "";
    target = appTopologyWrap.querySelector(`${match}[data-topology-action="${action}"]${entry}`) || appTopologyWrap.querySelector(match);
  } else {
    const row = appViewMode === "table"
      ? appTableBody.querySelector(`[data-app-row="${key}"]`)
      : listNode.querySelector(`.app-card[data-id="${key}"]`);
    if (row && !row.hidden) {
      const control = row.querySelector(saved.checkbox ? 'input[type="checkbox"]' : `[data-action="${action}"]`);
      target = control?.getClientRects().length && !control.disabled ? control : row;
    }
  }
  if (!target?.getClientRects().length) {
    if (returning) showStatus("原应用已不在当前列表，请检查筛选条件或刷新。", false);
    searchInput.focus();
    return;
  }
  if (returning) window.scrollTo({ top: saved.scroll, behavior: "instant" });
  target.focus({ preventScroll: true });
  const rect = target.getBoundingClientRect();
  if (returning && (rect.bottom < 90 || rect.top > window.innerHeight - 76)) target.scrollIntoView({ block: "center" });
};

const leaveDetail = async ({ force } = {}) => {
  if (view === "backup-center" || primarySection === "automation") return false;
  const navigation = navigationSnapshot();
  const leavingAppID = selectedAppID;
  if (!force && !(await confirmLeaveEditor())) return false;
  if (!navigationCurrent(navigation)) return false;
  advanceNavigation();
  setLogsFullscreen(false);
  stopLogPolling();
  if (typeof abortOverviewDiagnostics === "function") abortOverviewDiagnostics();
  resetLogsFilters();
  resetLogsTerminal();
  clearPreflight("compose");
  filesWorkspace.unbind();
  view = "list";
  selectedAppID = "";
  detailApp = null;
  detailSection = "overview";
  logsPaused = false;
  logsLoaded = false;
  composeFilledFor = "";
  filesMountedFor = "";
  markSelectedApp(listSelectionID);
  syncLocation();
  showStatus("", false);
  renderIdleOverview(lastApps);
  syncListPanel();
  if (!force) restoreInventoryFocus(inventoryReturn || { id: leavingAppID, action: "detail", scroll: 0 }, true);
  if (force && leavingAppID && !lastApps.some((app) => app.id === leavingAppID) && !listPanel.hidden) {
    showStatus("应用已不存在。", true);
    searchInput.focus();
  }
  inventoryReturn = null;
  return true;
};

const showDetail = async (appID, section, composeRevision = composeDraft.revision) => {
  const forceRefresh = pendingDetailForceRefresh;
  pendingDetailForceRefresh = false;
  const snapshot = contextSnapshot();
  const previousNavigation = navigationSnapshot();
  if (appID !== selectedAppID && !(await confirmLeaveEditor())) return;
  if (!navigationCurrent(previousNavigation)) return;
  const quiet = view === "detail" && selectedAppID === appID;
  if (!quiet && detailInFlight === appID) return;
  advanceNavigation();
  const navigation = navigationSnapshot();
  const request = ++detailRequest;
  const trigger = listNode.querySelector(`[data-id="${appID}"] [data-action="detail"]`);
  const origin = view === "list" ? inventoryFocus(appID) : null;
  const loadingMessage = `正在读取 ${appID} 的详情…`;
  detailInFlight = appID;
  if (!quiet) {
    if (trigger) {
      trigger.disabled = true;
      trigger.textContent = "加载中…";
      trigger.setAttribute("aria-busy", "true");
    }
    showStatus(loadingMessage, false);
  }
  try {
    const payload = forceRefresh
      ? await panelJSON(`api/apps/${encodeURIComponent(appID)}?refresh=1`)
      : await panelJSON(`api/apps/${encodeURIComponent(appID)}`);
    if (!navigationCurrent(navigation) || request !== detailRequest) return;
    const app = payload.app;
    if (!app) throw Object.assign(new Error("应用已不存在。"), { status: 404 });
    if (app.id !== appID || (snapshot.agent !== ALL_NODES_ID && app.agent_id !== snapshot.agent)) throw new Error("应用与当前节点不匹配，请刷新列表。");
    if (origin) inventoryReturn = origin;
    view = "detail";
    listSelectionID = appID;
    syncLocation();
    closeCreate();
    paintDetail(app, composeRevision);
    if (!(await setDetailSection(section || detailSection || "overview"))) return;
    syncListPanel();
    if (previousNavigation.view !== "detail" || previousNavigation.app !== appID) {
      detailTitle?.focus();
    }
    return !app.rules_error;
  } catch (error) {
    if (!navigationCurrent(navigation) || request !== detailRequest) return;
    const missing = error.status === 404 || error.message === "app is unknown";
    if (view === "detail" && selectedAppID === appID
      && (composeDraft.revision !== composeRevision || activeDrafts().some((item) => item.active && item.draft?.dirty))) {
      showFormFeedback(composeForm, "详情刷新失败，已保留当前编辑。", "failed");
      showStatus(missing ? "应用已不存在，当前编辑已保留。" : "详情刷新失败，当前编辑已保留。", true);
      return false;
    }
    await leaveDetail({ force: true });
    showStatus(missing ? "应用已不存在。" : error.message, true);
    return false;
  } finally {
    if (detailInFlight === appID && request === detailRequest) detailInFlight = "";
    if (!quiet && trigger) {
      trigger.textContent = "详情";
      trigger.removeAttribute("aria-busy");
      trigger.disabled = busy;
      if (busy) trigger.dataset.beforeBusy = "false";
    }
    if (!quiet && request === detailRequest && statusNode.textContent === loadingMessage) showStatus("", false);
  }
};

const renderGuide = (engine) => {
  const command = engine?.command || {};
  if (engineScript) engineScript.textContent = command.script || OFFICIAL_INSTALL_SCRIPT;
  const daemonJSON = command.daemon_json || "";
  if (daemonNode) daemonNode.textContent = daemonJSON;
  if (daemonWrap) daemonWrap.hidden = !daemonJSON;
};

const showUnreadyGuide = (engine) => {
  if (engine?.state !== "missing") {
    showContext("detection-failed");
    return;
  }
  const viewState = engine && engine.ready !== true
    ? engine
    : { ready: false, command: engine?.command || { script: OFFICIAL_INSTALL_SCRIPT } };
  lastEngine = viewState;
  engineReady = false;
  if (deployToggle) deployToggle.hidden = true;
  if (diskCleanup) diskCleanup.hidden = true;
  if (workspaceNode) workspaceNode.hidden = true;
  if (view === "detail") leaveDetail({ force: true });
  renderGuide(viewState);
  renderEngineBadge(viewState);
  showContext(executionFaceUnavailable(viewState) ? "execution-unavailable" : "unready");
};

const executionFaceUnavailable = (engine) => agentOnline && engine?.state === "report-offline";

const showContext = (which) => {
  if (primarySection !== "apps") {
    if (contextNode) contextNode.hidden = true;
    if (engineGuide) engineGuide.hidden = true;
    return;
  }
  document.querySelector("#app-detection-failed").hidden = which !== "detection-failed";
  document.querySelector("#app-node-denied").hidden = which !== "denied";
  if (nodeEmpty) nodeEmpty.hidden = which !== "empty";
  if (undeployedNode) undeployedNode.hidden = which !== "undeployed";
  if (offlineNode) offlineNode.hidden = which !== "offline";
  if (executionUnavailableNode) executionUnavailableNode.hidden = which !== "execution-unavailable";
  if (engineGuide) engineGuide.hidden = which !== "unready";
  if (contextNode) contextNode.hidden = !["empty", "undeployed", "offline", "execution-unavailable", "detection-failed", "denied"].includes(which);
};

let imageRefreshTimer = null;
let imageRefreshAgent = "";
let imageRefreshAttempts = 0;
const appHasPendingImageListing = (app) => Boolean(
  app && (app.image_checking || serviceImages(app).some((service) => service.listing === "pending")),
);
const scheduleImageRefresh = (apps) => {
  clearTimeout(imageRefreshTimer);
  imageRefreshTimer = null;
  if (listNode.dataset.stale === "true") return;
  if (imageRefreshAgent !== selectedAgentID) {
    imageRefreshAgent = selectedAgentID;
    imageRefreshAttempts = 0;
  }
  if (!apps.some(appHasPendingImageListing)) {
    imageRefreshAttempts = 0;
    return;
  }
  if (imageRefreshAttempts >= 24) return;
  const delay = imageRefreshAttempts < 8 ? 1500 : imageRefreshAttempts < 16 ? 2500 : 4000;
  const snapshot = contextSnapshot();
  imageRefreshTimer = setTimeout(async () => {
    imageRefreshTimer = null;
    if (!contextCurrent(snapshot) || document.visibilityState === "hidden") return;
    if (busy || !createPanel.hidden || primarySection !== "apps" || view === "backup-center" || (view === "detail" && detailSection !== "overview")) { scheduleImageRefresh(apps); return; }
    imageRefreshAttempts += 1;
    const navigation = navigationSnapshot();
    if (imageRefreshAbortController) imageRefreshAbortController.abort();
    const controller = new AbortController();
    imageRefreshAbortController = controller;
    try {
      if (view === "detail") {
        await showDetail(selectedAppID, detailSection);
      } else {
        const payload = snapshot.agent === ALL_NODES_ID
          ? await panelJSON("api/apps", { signal: controller.signal })
          : await panelJSON(`api/apps?agent_id=${encodeURIComponent(snapshot.agent)}`, { signal: controller.signal });
        if (!navigationCurrent(navigation)) return;
        renderApps(payload.apps, { received: true });
        syncListPanel();
      }
    } catch (error) {
      if (isAbortError(error)) return;
      if (navigationCurrent(navigation)) scheduleImageRefresh(apps);
    } finally {
      if (imageRefreshAbortController === controller) imageRefreshAbortController = null;
    }
  }, delay);
};

const statusFilters = [["fault", "异常"], ["publishing", "发布中"], ["unknown", "状态未知"], ["attention", "需关注"]];
const inventorySelect = document.querySelector("#app-filter");
for (const [value, label] of statusFilters) inventorySelect.add(new Option(label, value));

let inventoryRecords = [];
const visibleAppIDs = new Set();
const applyInventoryFilter = ({ syncControls = true } = {}) => {
  const query = searchInput.value.trim().toLocaleLowerCase();
  const terms = query ? query.split(/\s+/) : [];
  const counts = new Map();
  const count = (key) => counts.set(key, (counts.get(key) || 0) + 1);
  const filter = document.querySelector("#app-filter")?.value || "all";
  const groupFilter = document.querySelector("#app-group-filter")?.value || "all";
  const nodeFilter = isFleetMode() ? fleetNodeFilter : "all";
  visibleAppIDs.clear();
  let visibleRunning = 0;
  for (const row of inventoryRecords) {
    if (nodeFilter !== "all" && row.app.agent_id !== nodeFilter) continue;
    if (groupFilter !== "all" && row.group !== groupFilter) continue;
    if (!terms.every((term) => row.search.includes(term))) continue;
    count("all");
    count(row.bucket);
    if (row.updateAvailable) count("updates");
    if (row.fleetRank === "attention") count("attention");
    const matches = filter === "all" || filter === row.bucket
      || filter === "updates" && row.updateAvailable
      || filter === "attention" && row.fleetRank === "attention";
    if (!matches) continue;
    visibleAppIDs.add(row.app.id);
    if (row.fleetRank === "running") visibleRunning += 1;
  }
  const visible = visibleAppIDs.size;
  const visibleAttention = visible - visibleRunning;
  const rows = inventoryRecords;
  const target = appViewMode === "table" ? appTableBody : listNode;
  for (const row of target.children) {
    const id = row.dataset.appRow || row.dataset.id;
    if (!id) continue;
    const hidden = !visibleAppIDs.has(id);
    if (row.hidden !== hidden) row.hidden = hidden;
  }
  const grouped = !query && filter === "all" && nodeFilter === "all" && groupFilter === "all";
  listNode.querySelectorAll(".fleet-group").forEach((group) => {
    const count = group.dataset.group === "attention" ? visibleAttention : visibleRunning;
    group.hidden = !grouped || count === 0;
    const num = group.querySelector("b");
    if (num) num.textContent = String(count);
  });
  document.querySelector("#app-no-results").hidden = !rows.length || visible > 0;
  if (syncControls) syncAppsViewMode(visible > 0);
  if (inventoryChipsNode) {
    inventoryChipsNode.querySelectorAll("[data-filter]").forEach((chip) => {
      const key = chip.dataset.filter;
      const value = counts.get(key) || 0;
      const number = chip.querySelector("b");
      if (number.textContent !== String(value)) {
        number.textContent = String(value);
        chip.setAttribute("aria-label", `${chip.dataset.label}：${value} 个应用`);
        chip.dataset.hot = String((key === "updates" || key === "fault") && value > 0);
      }
      chip.setAttribute("aria-pressed", String(key === filter));
    });
  }
  if (fleetSummaryNode) {
    fleetSummaryNode.querySelectorAll("[data-node-filter]").forEach((chip) => {
      chip.setAttribute("aria-pressed", String(chip.dataset.nodeFilter === nodeFilter));
    });
  }
  const summary = document.querySelector("#inventory-summary");
  summary.parentElement.hidden = grouped || !visible;
  summary.textContent = grouped ? "" : `${visible} / ${rows.length}`;
  if (syncControls) syncBatchUI();
};
const searchInput = document.querySelector("#app-search");
const searchClear = document.querySelector("#app-search-clear");
const clearFilters = document.createElement("button");
clearFilters.type = "button";
clearFilters.className = "ui-btn ui-btn--secondary ui-btn--sm";
clearFilters.textContent = "清除筛选";
const resetInventoryFilters = () => {
  searchInput.value = "";
  syncSearchClear();
  inventorySelect.value = "all";
  fleetNodeFilter = "all";
  appGroupFilter.value = "all";
  appGroupFilter.dispatchEvent(new Event("change"));
  searchInput.focus();
};
clearFilters.addEventListener("click", resetInventoryFilters);
document.querySelector("#inventory-reset").addEventListener("click", resetInventoryFilters);
document.querySelector("#app-no-results").append(" ", clearFilters);

const syncSearchClear = () => {
  if (searchClear) searchClear.hidden = !(searchInput && searchInput.value);
};
searchInput?.addEventListener("input", () => { syncSearchClear(); applyInventoryFilter(); });
searchInput.addEventListener("keydown", (event) => {
  if (event.isComposing || event.ctrlKey || event.altKey || event.metaKey) return;
  if (event.key !== "Enter" && event.key !== "ArrowDown") return;
  event.preventDefault();
  const first = appViewMode === "topology"
    ? appTopologyWrap.querySelector("[data-topology-app]:not(:disabled)")
    : appViewMode === "table"
      ? appTableBody.querySelector("tr[data-app-row]:not([hidden])")
      : listNode.querySelector(".app-card:not([hidden])");
  if (first?.getClientRects().length) {
    first.focus({ preventScroll: true });
    first.scrollIntoView({ block: "nearest" });
  }
});
searchClear?.addEventListener("click", () => {
  if (!searchInput) return;
  searchInput.value = "";
  syncSearchClear();
  applyInventoryFilter();
  searchInput.focus();
});
document.querySelector("#app-filter")?.addEventListener("change", applyInventoryFilter);
document.querySelector("#empty-deploy")?.addEventListener("click", () => { if (!busy) deployToggle?.click(); });
document.addEventListener("keydown", (event) => {
  const isDown = event.key === "ArrowDown" || event.key === "j";
  const isUp = event.key === "ArrowUp" || event.key === "k";
  if (!isDown && !isUp) return;
  if (event.ctrlKey || event.metaKey || event.altKey || event.isComposing) return;
  if (document.querySelector("dialog[open]")) return;
  if (typeof primarySection !== "undefined" && primarySection !== "apps") return;
  const target = event.target;
  if (!(target instanceof HTMLElement) || target.matches("input, textarea, select") || target.isContentEditable) return;
  const isJK = event.key === "j" || event.key === "k";
  // In detail view, only Arrow keys move between cards while focus is inside #app-list.
  if (view !== "list") {
    if (isJK || !target.closest("#app-list")) return;
  }
  if (appViewMode === "topology") return;
  const inTable = typeof appViewMode !== "undefined" && appViewMode === "table";
  const items = inTable
    ? [...document.querySelectorAll("#app-table-body tr[data-app-row]")].filter((row) => !row.hidden)
    : [...listNode.querySelectorAll(".app-card")].filter((row) => !row.hidden);
  if (!items.length) return;
  const owner = inTable ? target.closest("tr[data-app-row]") : target.closest(".app-card");
  const current = owner ? items.indexOf(owner) : -1;
  if (!isJK && current < 0 && !target.closest(inTable ? "#app-table-body" : "#app-list")) return;
  event.preventDefault();
  const next = current < 0
    ? items[isDown ? 0 : items.length - 1]
    : items[Math.min(items.length - 1, Math.max(0, current + (isDown ? 1 : -1)))];
  next.focus();
  next.scrollIntoView({ block: "nearest" });
});
document.addEventListener("keydown", (event) => {
  if (event.key !== "/" || event.ctrlKey || event.metaKey || event.altKey || event.isComposing) return;
  if (document.querySelector("dialog[open]")) return;
  if (typeof primarySection !== "undefined" && primarySection !== "apps") return;
  const target = event.target;
  const editable = target instanceof HTMLElement
    && (target.matches("input, textarea, select") || target.isContentEditable);
  const input = view === "detail" && detailSection === "logs" ? logsSearchInput : searchInput;
  if (editable || !input?.getClientRects().length) return;
  event.preventDefault();
  input.focus();
  input.select();
});
document.addEventListener("keydown", (event) => {
  if (event.key !== "Escape" || event.ctrlKey || event.metaKey || event.altKey || event.isComposing) return;
  if (document.querySelector("dialog[open]")) return;
  if (logsFullscreen) {
    event.preventDefault();
    setLogsFullscreen(false);
    return;
  }
  if (busy) return;
  const target = event.target;
  if (target instanceof HTMLElement && (target.matches("input, textarea, select") || target.isContentEditable)) return;
  if (view === "backup-center") {
    event.preventDefault();
    setPrimarySection("apps");
    return;
  }
  if (view !== "detail") return;
  event.preventDefault();
  leaveDetail();
});

// T1: actionable idle overview for the list view.
const appBucket = (app) => {
  if (isFleetMode() && !isAppNodeReady(app)) return "unknown";
  const status = String(app?.status || "").trim();
  if (status === "异常" || status === "部分异常") return "fault";
  if (status === "发布中") return "publishing";
  if (appRuntimeUnavailable(app)) return "unknown";
  if (status === "运行中") return "running";
  if (status === "已停止") return "stopped";
  return "unknown";
};
const appStatusLabel = (app) => appBucket(app) === "unknown" ? "状态未知" : app.status;
const appHasUpdate = (app) => Boolean(app) && (
  app.notice === "有新版本"
  || app.status === "有新版本"
  || serviceImages(app).some((service) => service.update)
);
// Rank known faults before optional updates, even on pinned stacks.
const fleetRank = (app) => {
  const bucket = appBucket(app);
  if (bucket === "fault") return 0;
  if (appHasUpdate(app)) return 1;
  return bucket === "running" ? 3 : 2;
};
const sortFleet = (apps) => [...apps].sort((left, right) => (
  fleetRank(left) - fleetRank(right)
  || Number(Boolean(right.meta?.pinned)) - Number(Boolean(left.meta?.pinned))
  || String(left.name || left.id).localeCompare(String(right.name || right.id), "zh")
));
const attentionApps = (apps) => sortFleet(Array.isArray(apps) ? apps : []).filter((app) => fleetRank(app) < 3);

const renderIdleOverview = (apps) => {
  if (!detailIdle) return;
  const list = Array.isArray(apps) ? apps : [];
  const attention = attentionApps(list);
  const agent = selectedAgent();
  detailIdle.replaceChildren();

  const head = document.createElement("header");
  head.className = "idle-head";
  head.dataset.tone = attention.length ? "attention" : (list.length ? "calm" : "empty");
  const title = document.createElement("h2");
  if (!list.length) {
    title.textContent = "从第一份 Compose 开始";
  } else {
    const figure = document.createElement("span");
    figure.className = "idle-figure";
    figure.textContent = String(attention.length || list.length);
    const label = document.createElement("span");
    label.className = "idle-figure-label";
    label.textContent = attention.length ? "个需要处理" : "个运行中";
    title.append(figure, label);
  }
  const desc = document.createElement("p");
  desc.className = "idle-desc";
  desc.textContent = attention.length
    ? "更新、停止、异常和发布中的应用排在左侧最上面。点一条就开始处理。"
    : (list.length ? "没有需要处理的应用。从左侧点开任意一个，或部署新的 Compose。" : "部署一个应用后，停止、更新和异常会集中出现在这里。");
  head.append(title, desc);

  const attentionSection = document.createElement("section");
  attentionSection.className = "idle-panel idle-panel--attention";
  const attentionHead = document.createElement("div");
  attentionHead.className = "idle-panel-head";
  const attentionTitle = document.createElement("h3");
  attentionTitle.textContent = "需要关注";
  const attentionCount = document.createElement("span");
  attentionCount.className = "idle-count";
  attentionCount.textContent = String(attention.length);
  attentionHead.append(attentionTitle, attentionCount);
  attentionSection.append(attentionHead);

  if (attention.length) {
    const rows = document.createElement("div");
    rows.className = "idle-list";
    const shown = attention.slice(0, 8);
    shown.forEach((app) => {
      const button = document.createElement("button");
      button.type = "button";
      button.className = "idle-app";
      const update = appHasUpdate(app);
      const dot = document.createElement("span");
      dot.className = "app-signal";
      const rank = fleetRank(app);
      dot.dataset.tone = rank === 1 ? "update" : appBucket(app) === "publishing" ? "publishing" : "stopped";
      const copy = document.createElement("span");
      copy.className = "idle-app__copy";
      const name = document.createElement("strong");
      name.textContent = app.name || app.id;
      const meta = document.createElement("span");
      meta.className = "idle-app__meta";
      const domain = firstEnabledRuleURL(app);
      meta.textContent = domain ? displayHost(domain) : (update ? "有新版本" : (app.status || "已停止"));
      copy.append(name, meta);
      const flag = document.createElement("span");
      flag.className = "idle-app__flag";
      flag.dataset.tone = rank === 0 ? "danger" : update ? "warning" : "muted";
      flag.textContent = update ? `${appStatusLabel(app)} · 可更新` : appStatusLabel(app);
      button.append(dot, copy, flag);
      button.addEventListener("click", () => { if (!busy) showDetail(app.id, "overview"); });
      rows.append(button);
    });
    attentionSection.append(rows);
    if (attention.length > shown.length) {
      const more = document.createElement("p");
      more.className = "idle-more";
      more.textContent = `还有 ${attention.length - shown.length} 个，在左侧「需要关注」里。`;
      attentionSection.append(more);
    }
  } else {
    const empty = document.createElement("p");
    empty.className = "idle-empty";
    empty.textContent = list.length ? "没有需要处理的应用。" : "还没有应用，先部署一个。";
    attentionSection.append(empty);
  }

  const grid = document.createElement("div");
  grid.className = "idle-grid";

  const nodePanel = document.createElement("section");
  nodePanel.className = "idle-panel";
  const nodeTitle = document.createElement("h3");
  nodeTitle.textContent = "节点";
  const facts = document.createElement("dl");
  facts.className = "idle-facts";
  const addFact = (label, value) => {
    const dt = document.createElement("dt");
    dt.textContent = label;
    const dd = document.createElement("dd");
    dd.textContent = value;
    facts.append(dt, dd);
  };
  addFact("节点", isFleetMode() ? `全部节点（${agentsCache.length} 台）` : (agentDisplayName(agent) || "未选择"));
  addFact("引擎", isFleetMode() ? `${readyAgents().length}/${agentsCache.length} 已就绪` : (lastEngine?.version ? `Docker ${lastEngine.version}` : (engineReady ? "Docker 已就绪" : "状态未知")));
  addFact("应用", `${list.length} 个`);
  nodePanel.append(nodeTitle, facts);

  const quickPanel = document.createElement("section");
  quickPanel.className = "idle-panel";
  const quickTitle = document.createElement("h3");
  quickTitle.textContent = "快速开始";
  const quickCopy = document.createElement("p");
  quickCopy.className = "idle-desc";
  quickCopy.textContent = "部署新的 Compose 应用，或清理节点上不再使用的镜像。";
  const canOperate = !appReadOnly && (isFleetMode() ? readyAgents().length > 0 : Boolean(selectedAgentID && engineReady && agentOnline));
  const quickActions = document.createElement("div");
  quickActions.className = "idle-actions";
  if (canOperate) {
    const deploy = document.createElement("button");
    deploy.type = "button";
    deploy.className = "ui-btn ui-btn--secondary";
    deploy.textContent = "部署应用";
    deploy.addEventListener("click", () => { if (!busy) deployToggle?.click(); });
    const cleanup = document.createElement("button");
    cleanup.type = "button";
    cleanup.className = "ui-btn ui-btn--secondary";
    cleanup.textContent = "清理磁盘";
    cleanup.addEventListener("click", () => { if (!busy) diskCleanup?.click(); });
    quickActions.append(deploy, cleanup);
  } else {
    const note = document.createElement("p");
    note.className = "idle-desc";
    note.textContent = "当前节点尚不可操作：请选择节点，并确认 Docker 引擎已就绪、节点在线后再部署应用或清理磁盘。";
    quickActions.append(note);
  }
  quickPanel.append(quickTitle, quickCopy, quickActions);

  grid.append(nodePanel, quickPanel);
  detailIdle.append(head, attentionSection, grid);
};

const fleetGroup = (id, label, count) => {
  const group = document.createElement("div");
  group.className = "fleet-group";
  group.dataset.group = id;
  const name = document.createElement("span");
  name.textContent = label;
  const num = document.createElement("b");
  num.textContent = String(count);
  group.append(name, num);
  return group;
};

const renderRuntimeProbeBanner = (apps) => {
  if (!runtimeProbeBanner || !runtimeProbeCopy) return;
  const list = Array.isArray(apps) ? apps : [];
  const unavailable = list.filter(appRuntimeUnavailable);
  if (!unavailable.length) {
    runtimeProbeBanner.hidden = true;
    return;
  }
  runtimeProbeCopy.textContent = unavailable.length === 1
    ? `${unavailable[0].name || unavailable[0].id} 实时状态暂不可用（显示上次已知状态）。${unavailable[0].runtime_error || ""}`.trim()
    : `${unavailable.length} 个应用的实时状态暂不可用（显示上次已知状态），可重试探测。`;
  runtimeProbeBanner.hidden = false;
};

const renderFleetSummary = (apps) => {
  if (!fleetSummaryNode) return;
  if (!isFleetMode()) {
    fleetSummaryNode.hidden = true;
    fleetSummaryNode.replaceChildren();
    return;
  }
  const list = Array.isArray(apps) ? apps : [];
  const totalNodes = agentsCache.length;
  const onlineList = agentsCache.filter(isAgentOnline);
  const readyList = readyAgents();
  const issueNodes = agentsCache.filter((agent) => {
    if (!isAgentOnline(agent)) return true;
    const engine = cachedEngine(agent.id);
    return !engine || engine.ready !== true;
  });
  const runningCount = list.filter((app) => appBucket(app) === "running").length;
  const updateCount = list.filter((app) => appHasUpdate(app)).length;
  const attentionCount = attentionApps(list).length;
  const anomalyCount = list.filter((app) => appBucket(app) === "fault").length;
  const unknownCount = list.filter((app) => appBucket(app) === "unknown").length;

  fleetSummaryNode.replaceChildren();
  const grid = document.createElement("div");
  grid.className = "ui-metric-grid fleet-metrics";
  const addMetric = (label, value, hint, tone) => {
    const card = document.createElement("div");
    card.className = "ui-metric";
    if (tone) card.dataset.tone = tone;
    const lbl = document.createElement("span");
    lbl.className = "ui-metric__label";
    lbl.textContent = label;
    const val = document.createElement("span");
    val.className = "ui-metric__value";
    val.textContent = value;
    const sub = document.createElement("span");
    sub.className = "ui-metric__hint";
    sub.textContent = hint;
    sub.title = hint;
    card.append(lbl, val, sub);
    grid.append(card);
  };
  addMetric(
    "在线节点",
    `${onlineList.length} / ${totalNodes}`,
    `${readyList.length} 台 Docker 已就绪`,
    onlineList.length === totalNodes && totalNodes > 0 ? "success" : onlineList.length > 0 ? "warning" : "danger",
  );
  addMetric("托管应用", String(list.length), `${runningCount} 运行中 · ${unknownCount} 状态未知`, "primary");
  addMetric(
    "需关注应用",
    String(attentionCount),
    `${updateCount} 可更新 · ${anomalyCount} 异常`,
    attentionCount > 0 ? "warning" : "success",
  );
  addMetric(
    "离线 / 异常节点",
    String(issueNodes.length),
    issueNodes.length ? issueNodes.map((a) => agentDisplayName(a)).join("、") : "全部节点状态正常",
    issueNodes.length > 0 ? "danger" : "success",
  );
  fleetSummaryNode.append(grid);

  if (issueNodes.length) {
    const alert = document.createElement("div");
    alert.className = "fleet-node-alert";
    alert.setAttribute("role", "status");
    alert.append(iconNode("alert"));
    const copy = document.createElement("p");
    const details = issueNodes.map((agent) => {
      if (!isAgentOnline(agent)) return `${agentDisplayName(agent)}（离线）`;
      const engine = cachedEngine(agent.id);
      return `${agentDisplayName(agent)}（${!engine || engine.state === "detection-failed" ? "检测失败" : "Docker 未就绪"}）`;
    }).join("、");
    copy.textContent = `以下节点不可写操作：${details}。在线就绪节点上的应用仍可正常管理。`;
    alert.append(copy);
    fleetSummaryNode.append(alert);
  }

  const chips = document.createElement("div");
  chips.className = "fleet-node-chips";
  chips.setAttribute("role", "group");
  chips.setAttribute("aria-label", "按节点筛选");
  const countsByNode = new Map();
  list.forEach((app) => {
    const id = app.agent_id || "";
    countsByNode.set(id, (countsByNode.get(id) || 0) + 1);
  });
  const appendChip = (id, text, count, { online = true, ready = true, showDot = false } = {}) => {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "fleet-node-chip";
    btn.dataset.nodeFilter = id;
    btn.dataset.online = String(online);
    btn.dataset.ready = String(ready);
    btn.setAttribute("aria-pressed", String(fleetNodeFilter === id));
    if (showDot) {
      const dot = document.createElement("span");
      dot.className = "fleet-node-chip__dot";
      dot.setAttribute("aria-hidden", "true");
      btn.append(dot);
    }
    const label = document.createElement("span");
    label.textContent = text;
    const num = document.createElement("span");
    num.className = "fleet-node-chip__count";
    num.textContent = String(count);
    btn.append(label, num);
    btn.addEventListener("click", () => {
      fleetNodeFilter = id;
      applyInventoryFilter();
    });
    chips.append(btn);
  };
  appendChip("all", "全部节点", list.length);
  agentsCache.forEach((agent) => {
    const online = isAgentOnline(agent);
    const engine = cachedEngine(agent.id);
    const ready = online && Boolean(engine && engine.ready === true);
    appendChip(agent.id, agentDisplayName(agent), countsByNode.get(agent.id) || 0, { online, ready, showDot: true });
  });
  fleetSummaryNode.append(chips);
  fleetSummaryNode.hidden = false;
};

const syncBatchUI = () => {
  const inList = view === "list" && Boolean(selectedAgentID);
  const hasApps = lastApps.length > 0;
  const hasOperable = !appReadOnly && (isFleetMode() ? readyAgents().length > 0 : Boolean(selectedAgentID && engineReady && agentOnline));
  const updatableApps = lastApps.filter((app) => appHasUpdate(app));
  if (batchModeToggle) {
    batchModeToggle.hidden = !inList || !hasApps || !hasOperable;
    batchModeToggle.setAttribute("aria-pressed", String(batchMode));
  }
  if (batchUpdateToggle) {
    batchUpdateToggle.hidden = !inList || !updatableApps.length || !hasOperable;
  }
  if (batchMode && (!inList || !hasApps)) {
    batchMode = false;
    batchSelected.clear();
  }
  // Prune selections for apps no longer in lastApps.
  const validIDs = new Set(lastApps.map((app) => app.id));
  Array.from(batchSelected).forEach((id) => {
    if (!validIDs.has(id)) batchSelected.delete(id);
  });
  if (listPanel) listPanel.dataset.batchMode = String(batchMode);
  if (batchBar) batchBar.hidden = !batchMode || !inList;
  if (batchCount) {
    const hidden = [...batchSelected].filter((id) => !visibleAppIDs.has(id)).length;
    batchCount.textContent = `已选 ${batchSelected.size} 项` + (hidden ? `（含 ${hidden} 项已隐藏）` : "");
  }
  const disabled = busy || batchSubmitting || batchSelected.size === 0;
  [batchStart, batchRestart, batchStop].forEach((btn) => {
    if (btn) btn.disabled = disabled;
  });
  if (batchClear) batchClear.disabled = busy || batchSelected.size === 0;
  if (listNode) {
    listNode.querySelectorAll(".app-card").forEach((card) => {
      const id = card.dataset.id || "";
      const checked = batchMode && batchSelected.has(id);
      card.dataset.batchSelected = String(checked);
      const wrap = card.querySelector("[data-batch-check]");
      const box = card.querySelector("[data-batch-checkbox]");
      if (wrap) wrap.hidden = !batchMode;
      if (box) box.checked = checked;
    });
  }
  const tableBody = document.querySelector("#app-table-body");
  const selectAllBox = document.querySelector("#app-table-select-all");
  if (tableBody) {
    let visibleOperable = 0;
    let visibleChecked = 0;
    tableBody.querySelectorAll("tr[data-app-row]").forEach((tr) => {
      const id = tr.dataset.appRow || "";
      const cb = tr.querySelector('input[type="checkbox"][data-table-batch-checkbox]');
      const checked = batchSelected.has(id);
      if (cb) {
        cb.checked = checked;
        if (!tr.hidden && !cb.disabled) {
          visibleOperable += 1;
          if (checked) visibleChecked += 1;
        }
      }
      tr.dataset.batchSelected = String(batchMode && checked);
    });
    if (selectAllBox) {
      selectAllBox.disabled = busy || visibleOperable === 0;
      selectAllBox.checked = visibleOperable > 0 && visibleChecked === visibleOperable;
      selectAllBox.indeterminate = visibleChecked > 0 && visibleChecked < visibleOperable;
    }
  }
};

const toggleBatchApp = (appID, forceValue) => {
  if (!appID) return;
  const next = typeof forceValue === "boolean" ? forceValue : !batchSelected.has(appID);
  if (next) batchSelected.add(appID);
  else batchSelected.delete(appID);
  syncBatchUI();
};

const exitBatchMode = () => {
  batchMode = false;
  batchSelected.clear();
  syncBatchUI();
};

const renderBatchResult = ({ title, items = [], tone = "info", running = false, retryAction = null } = {}) => {
  if (!batchResult) return;
  if (!title && !items.length) {
    batchResult.hidden = true;
    batchResult.replaceChildren();
    return;
  }
  batchResult.dataset.tone = tone;
  batchResult.replaceChildren();
  const head = document.createElement("div");
  head.className = "batch-result__head";
  const heading = document.createElement("p");
  heading.className = "batch-result__title";
  heading.textContent = title || "";
  head.append(heading);
  if (!running) {
    const headActions = document.createElement("div");
    headActions.className = "batch-result__actions";
    const failedItems = items.filter((entry) => entry && entry.status === "failed");
    if (failedItems.length > 0 && typeof retryAction === "function") {
      const retryBtn = document.createElement("button");
      retryBtn.type = "button";
      retryBtn.className = "ui-btn ui-btn--secondary ui-btn--sm batch-result__retry";
      retryBtn.dataset.action = "batch-retry-failed";
      retryBtn.append(iconNode("refresh"), document.createTextNode("仅重试失败项"));
      retryBtn.addEventListener("click", () => {
        if (!busy) retryAction(failedItems);
      });
      headActions.append(retryBtn);
    }
    const closeBtn = document.createElement("button");
    closeBtn.type = "button";
    closeBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
    closeBtn.textContent = "关闭结果";
    closeBtn.addEventListener("click", () => renderBatchResult());
    headActions.append(closeBtn);
    head.append(headActions);
  }
  batchResult.append(head);
  if (items.length) {
    const list = document.createElement("ul");
    list.className = "batch-result__list";
    items.forEach((entry) => {
      const li = document.createElement("li");
      li.className = "batch-result__item";
      li.dataset.status = entry.status || "failed";
      const main = document.createElement("div");
      main.className = "batch-result__item-main";
      const name = document.createElement("strong");
      name.textContent = entry.name || entry.id;
      const badge = document.createElement("span");
      badge.className = "service-runtime-badge ui-badge";
      badge.dataset.tone = entry.status === "succeeded" ? "success" : entry.status === "skipped" ? "warning" : entry.status === "running" ? "muted" : "danger";
      badge.textContent = entry.status === "succeeded" ? "成功" : entry.status === "skipped" ? "跳过" : entry.status === "running" ? "执行中…" : "失败";
      main.append(name, badge);
      if (isFleetMode() && entry.nodeName) {
        const nodeTag = document.createElement("span");
        nodeTag.className = "app-card-node";
        nodeTag.textContent = entry.nodeName;
        main.append(nodeTag);
      }
      li.append(main);
      if (entry.reason) {
        const reason = document.createElement("span");
        reason.className = "batch-result__reason";
        reason.textContent = entry.reason;
        reason.title = entry.reason;
        li.append(reason);
      }
      list.append(li);
    });
    batchResult.append(list);
  }
  batchResult.hidden = false;
};

let batchSubmitting = false;
const runBatchLifecycle = async (action, explicitAppIDs = null) => {
  if (batchSubmitting) return;
  batchSubmitting = true;
  syncBatchUI();
  try {
    await submitBatchLifecycle(action, explicitAppIDs);
  } finally {
    batchSubmitting = false;
    syncBatchUI();
  }
};

const submitBatchLifecycle = async (action, explicitAppIDs) => {
  const snapshot = contextSnapshot();
  const isRetry = Array.isArray(explicitAppIDs) && explicitAppIDs.length > 0;
  if (busy || (!isRetry && !batchSelected.size)) return;
  const labels = { start: "启动", stop: "停止", restart: "重启" };
  const label = labels[action] || action;
  const targetIDs = isRetry ? new Set(explicitAppIDs) : batchSelected;
  const picked = lastApps.filter((app) => targetIDs.has(app.id));
  if (!picked.length) return;
  const operable = picked.filter((app) => isAppNodeReady(app));
  const skipped = picked.filter((app) => !isAppNodeReady(app));
  if (!operable.length) {
    showStatus("所选应用所属节点均离线或未就绪，无法执行批量操作。", true);
    return;
  }
  const skippedItems = skipped.map((app) => ({
    id: app.id,
    name: app.meta?.display_name || app.name || app.id,
    nodeName: agentDisplayName(agentByID(app.agent_id)) || app.agent_id || "",
    status: "skipped",
    reason: "所属节点离线或未就绪",
  }));
  const hiddenIDs = new Set(picked.filter((app) => !visibleAppIDs.has(app.id)).map((app) => app.id));
  const danger = action === "stop";
  if (!isRetry || danger || picked.some((app) => hiddenIDs.has(app.id))) {
    const names = operable.slice(0, 8).map((app) => app.name || app.id).join("、") + (operable.length > 8 ? ` 等 ${operable.length} 个` : "");
    const detailHint = action === "stop"
      ? "停止后所选应用将暂停提供服务。"
      : action === "restart"
        ? "重启期间应用可能短暂不可用。"
        : "将启动所选应用的所有服务。";
    const skipLine = skipped.length ? `\n另外 ${skipped.length} 个应用所属节点不可用，将自动跳过。` : "";
    const ok = await askConfirm({
      title: `确认批量${label}`,
      impact: picked.map((app) => ({
        label: `${agentDisplayName(agentByID(app.agent_id)) || app.agent_id} · ${app.id}`,
        detail: (hiddenIDs.has(app.id) ? "当前筛选已隐藏 · " : "") + (isAppNodeReady(app) ? label : "跳过，节点不可用"),
        tone: hiddenIDs.has(app.id) || !isAppNodeReady(app) ? "warning" : "info",
      })),
      body: `将对 ${operable.length} 个应用执行${label}：${names}\n${detailHint}${skipLine}\n单个应用失败不会中断其余应用，取消不会更改应用。`,
      confirm: `批量${label}`,
      cancel: "取消",
      danger,
    });
    if (!ok) {
      showStatus("已取消批量操作。", false, "cancelled");
      return;
    }
  }
  if (!contextCurrent(snapshot) || operable.some((app) => !lastApps.some((item) => item.id === app.id && item.agent_id === app.agent_id && isAppNodeReady(item)))) {
    showStatus("操作对象已变化，请重新选择应用。", true);
    return;
  }
  try {
    const batchPayload = await sendPluginJSON("api/apps/batch", {
      action,
      app_ids: operable.map((app) => app.id),
    });
    if (batchPayload.task) {
      if (contextCurrent(snapshot)) exitBatchMode();
      trackAsyncTask(batchPayload.task, {
        onComplete: async (done) => {
          if (!contextCurrent(snapshot) || primarySection !== "apps" || view !== "list" || !createPanel.hidden) return;
          pendingForceRefresh = true;
          await renderWorkspace().catch(() => {});
          if (!contextCurrent(snapshot)) return;
          const rawItems = Array.isArray(done.items) ? done.items : [];
          const mappedItems = rawItems.map((it) => {
            const found = lastApps.find((a) => a && a.id === it.app_id);
            const nodeName = found ? (agentDisplayName(agentByID(found.agent_id)) || found.agent_id || "") : "";
            return {
              id: it.app_id || "",
              name: found?.meta?.display_name || found?.name || it.app_id || "",
              nodeName,
              status: it.status === "succeeded" ? "succeeded" : it.status === "skipped" ? "skipped" : "failed",
              reason: it.error || "",
            };
          });
          mappedItems.push(...skippedItems);
          const failedCount = mappedItems.filter((r) => r.status === "failed").length;
          if (mappedItems.length) {
            const succeededCount = mappedItems.filter((r) => r.status === "succeeded").length;
            const skippedCount = mappedItems.filter((r) => r.status === "skipped").length;
            const summaryText = `批量${label}完成：成功 ${succeededCount}，失败 ${failedCount}${skippedCount ? `，跳过 ${skippedCount}` : ""}`;
            renderBatchResult({
              title: summaryText,
              items: mappedItems,
              tone: failedCount > 0 ? (succeededCount > 0 ? "warning" : "danger") : "success",
              retryAction: failedCount > 0 ? (failed) => runBatchLifecycle(action, failed.map((f) => f.id)) : null,
            });
          }
          if (done.status === "succeeded") {
            showStatus(done.summary || `批量${label}完成。`, false);
          } else {
            showStatus(done.error || done.summary || `批量${label}未全部成功。`, true, "partial");
          }
        },
      });
      showStatus("任务已提交至后台执行，可继续操作控制台。", false);
      return;
    }
    throw new Error("未收到任务确认");
  } catch (batchErr) {
    // Replay as individual requests only when the old endpoint explicitly rejected the batch.
    if (batchErr?.status !== 404 && batchErr?.status !== 405) {
      showStatus(batchErr.status ? batchErr.message : "批量操作结果待核实，请先到活动与任务查看。", true);
      return;
    }
  }
  if (!contextCurrent(snapshot)) return;
  setScopeBusy("batch", document.querySelector("#batch-bar"), true, `正在批量${label} ${operable.length} 个应用…`);
  const results = skippedItems;
  try {
    for (let index = 0; index < operable.length; index += 1) {
      const app = operable[index];
      const nodeName = agentDisplayName(agentByID(app.agent_id)) || app.agent_id || "";
      renderBatchResult({
        title: `正在批量${label}（${index + 1}/${operable.length}）：${app.name || app.id}…`,
        items: [...results, { id: app.id, name: app.name || app.id, nodeName, status: "running", reason: "" }],
        tone: "info",
        running: true,
      });
      try {
        await sendPluginJSON(`api/apps/${encodeURIComponent(app.id)}/${action}`, {});
        results.push({ id: app.id, name: app.name || app.id, nodeName, status: "succeeded", reason: "" });
      } catch (error) {
        results.push({ id: app.id, name: app.name || app.id, nodeName, status: "failed", reason: error.message || "执行失败" });
      }
    }
    const succeededCount = results.filter((r) => r.status === "succeeded").length;
    const failedCount = results.filter((r) => r.status === "failed").length;
    const skippedCount = results.filter((r) => r.status === "skipped").length;
    const summaryText = `批量${label}完成：成功 ${succeededCount}，失败 ${failedCount}${skippedCount ? `，跳过 ${skippedCount}` : ""}`;
    const tone = failedCount > 0 ? (succeededCount > 0 ? "warning" : "danger") : "success";
    exitBatchMode();
    try {
      pendingForceRefresh = true;
      await renderWorkspace();
    } catch (_refreshError) {
      // Keep per-app batch results visible even if workspace refresh fails.
    }
    renderBatchResult({
      title: summaryText,
      items: results,
      tone,
      retryAction: failedCount > 0 ? (failed) => runBatchLifecycle(action, failed.map((f) => f.id)) : null,
    });
    showStatus(summaryText, failedCount > 0, failedCount > 0 ? (succeededCount > 0 ? "partial" : "failed") : "succeeded");
  } finally {
    setScopeBusy("batch", document.querySelector("#batch-bar"), false);
  }
};

const appHasStaticRisk = (app) => {
  if (!app) return false;
  if (requiresRiskConfirm(app.preview) || requiresRiskConfirm(app.risk_preview)) return true;
  if (Array.isArray(app.mounts) && app.mounts.some((m) => m && m.kind === "host")) return true;
  if (app.compose && /^\s*(privileged:\s*true|cap_add:)/m.test(String(app.compose))) return true;
  return false;
};

const classifyBatchUpdateApp = (app) => {
  const nodeName = agentDisplayName(agentByID(app.agent_id)) || app.agent_id || "";
  if (!isAppNodeOnline(app)) return { kind: "skipped", app, nodeName, reason: "所属节点离线" };
  if (!isAppNodeReady(app)) return { kind: "skipped", app, nodeName, reason: "所属节点 Docker 未就绪" };
  if (app.status === "发布中") return { kind: "skipped", app, nodeName, reason: "正在发布中" };
  if (!(Array.isArray(app.actions) && app.actions.some((a) => a.id === "update"))) {
    return { kind: "skipped", app, nodeName, reason: "当前状态不支持更新" };
  }
  if (appHasStaticRisk(app)) {
    return { kind: "skipped", app, nodeName, reason: "包含高风险配置（如宿主机挂载或特权），需人工确认" };
  }
  const services = serviceImages(app).filter((svc) => svc.update);
  if (!services.length) {
    return { kind: "skipped", app, nodeName, reason: "候选版本未就绪，请进入详情核对" };
  }
  const targets = [];
  const majorServices = [];
  for (const svc of services) {
    const candidates = Array.isArray(svc.candidates) ? svc.candidates : [];
    const defaultTag = String(svc.default_tag || (candidates[0] && candidates[0].tag) || "").trim();
    const chosen = candidates.find((c) => c.tag === defaultTag) || candidates[0] || null;
    if (!chosen || !chosen.tag) {
      return { kind: "skipped", app, nodeName, reason: `服务 ${svc.name} 缺少明确目标版本` };
    }
    if (chosen.major === true) {
      majorServices.push(`${svc.name} → ${chosen.tag}`);
      continue;
    }
    targets.push({
      name: svc.name,
      tag: chosen.tag,
      from: svc.tag || svc.image || "",
      fromTag: svc.tag || "",
      image: svc.image || "",
    });
  }
  if (majorServices.length) {
    return { kind: "skipped", app, nodeName, reason: `跨主版本升级（${majorServices.join("、")}），需人工单独处理` };
  }
  if (!targets.length) {
    return { kind: "skipped", app, nodeName, reason: "没有可自动更新的安全候选" };
  }
  return { kind: "safe", app, nodeName, services: targets };
};

const pollAsyncAppUpdate = async (app, services, extra = {}) => {
  const path = `api/apps/${encodeURIComponent(app.id)}/update`;
  let payload = await sendPluginJSON(`${path}?async=1`, { services, ...extra });
  if (payload.update_job) {
    const statusPath = `${path}?job=${encodeURIComponent(payload.update_job)}`;
    const deadline = Date.now() + 210_000;
    while (payload.update_job && Date.now() < deadline) {
      await new Promise((resolve) => setTimeout(resolve, 1500));
      try {
        payload = await sendPluginJSON(statusPath, {});
      } catch (error) {
        if (!(error instanceof TypeError) && (error.hasMessage || ![502, 503, 504].includes(error.status))) throw error;
      }
    }
    if (payload.update_job) throw new Error("暂未收到镜像更新结果，请刷新详情核对");
  }
  return payload;
};

let batchUpdatePlan = { safe: [], skipped: [] };
let batchUpdateOpening = false;

const formatPreviewRiskReason = (preview) => {
  const labels = { privileged: "特权模式", "host-mount": "宿主机挂载", capability: "额外内核能力" };
  const kinds = Array.from(new Set(
    (Array.isArray(preview?.items) ? preview.items : [])
      .map((item) => labels[item?.kind] || item?.kind)
      .filter(Boolean),
  ));
  return kinds.length
    ? `包含高风险配置（${kinds.join("、")}），需人工确认`
    : "包含高风险配置，需人工确认";
};

const probeBatchUpdateRisks = async (candidates) => {
  const safe = [];
  const risky = [];
  if (!candidates.length) return { safe, risky };
  const outcomes = new Array(candidates.length);
  let cursor = 0;
  const workerCount = Math.min(4, candidates.length);
  const workers = Array.from({ length: workerCount }, async () => {
    while (cursor < candidates.length) {
      const idx = cursor;
      cursor += 1;
      const item = candidates[idx];
      try {
        const resp = await sendPluginJSON("api/apps/preview", { id: item.app.id });
        if (requiresRiskConfirm(resp.preview)) {
          outcomes[idx] = {
            kind: "skipped",
            app: item.app,
            nodeName: item.nodeName,
            reason: formatPreviewRiskReason(resp.preview),
          };
          continue;
        }
      } catch (_error) {
        // Fallback: server-side HTTP 409 risk check still protects execution in runBatchUpdate.
      }
      outcomes[idx] = item;
    }
  });
  await Promise.all(workers);
  outcomes.forEach((entry) => {
    if (!entry) return;
    if (entry.kind === "safe") safe.push(entry);
    else risky.push(entry);
  });
  return { safe, risky };
};

const syncBatchUpdateConfirm = () => {
  if (!batchUpdateConfirm) return;
  const checkedCount = batchUpdateSafeList
    ? batchUpdateSafeList.querySelectorAll('input[data-batch-update-app]:checked').length
    : 0;
  batchUpdateConfirm.disabled = batchUpdateRunning || checkedCount === 0;
  batchUpdateConfirm.textContent = `开始批量更新 (${checkedCount})`;
};

const openBatchUpdateDialog = async () => {
  if (busy || batchUpdateOpening || !batchUpdateDialog || batchUpdateDialog.open) return;
  batchUpdateOpening = true;
  let safe = [];
  let skipped = [];
  try {
    const updatable = lastApps.filter((app) => appHasUpdate(app));
    const localSafe = [];
    updatable.forEach((app) => {
      const item = classifyBatchUpdateApp(app);
      if (item.kind === "safe") localSafe.push(item);
      else skipped.push(item);
    });
    const needRepos = !Array.isArray(backupCenterState.repositories) || backupCenterState.repositories.length === 0;
    const reposHydratePromise = needRepos
      ? panelJSON("api/backup/repositories").then((repoPayload) => {
        if (repoPayload?.backup_center) {
          backupCenterState = repoPayload.backup_center;
        } else if (Array.isArray(repoPayload?.repositories)) {
          backupCenterState = { ...backupCenterState, repositories: repoPayload.repositories };
        }
      }).catch(() => {})
      : Promise.resolve();
    if (localSafe.length) {
      showStatus("正在预检批量更新候选风险…", false, "running");
      const [probed] = await Promise.all([probeBatchUpdateRisks(localSafe), reposHydratePromise]);
      safe = probed.safe;
      skipped = [...probed.risky, ...skipped];
      showStatus("", false);
    } else {
      await reposHydratePromise;
    }
  } finally {
    batchUpdateOpening = false;
  }
  if (busy || batchUpdateDialog.open) return;
  batchUpdatePlan = { safe, skipped };
  batchUpdateRunning = false;

  if (batchUpdateSafeCount) batchUpdateSafeCount.textContent = String(safe.length);
  if (batchUpdateSafeList) {
    batchUpdateSafeList.replaceChildren();
    if (!safe.length) {
      const empty = document.createElement("p");
      empty.className = "files-dialog-copy";
      empty.textContent = "当前没有可自动执行的安全候选；请查看下方需人工处理的跳过项。";
      batchUpdateSafeList.append(empty);
    } else {
      safe.forEach((item) => {
        const row = document.createElement("div");
        row.className = "batch-update-row";
        row.dataset.appId = item.app.id;
        const pick = document.createElement("label");
        pick.className = "batch-update-row__pick";
        const box = document.createElement("input");
        box.type = "checkbox";
        box.checked = true;
        box.name = `batch-update-${item.app.id}`;
        box.dataset.batchUpdateApp = item.app.id;
        box.addEventListener("change", syncBatchUpdateConfirm);
        const copy = document.createElement("div");
        copy.className = "batch-update-row__copy";
        const title = document.createElement("div");
        title.className = "batch-update-row__title";
        const strong = document.createElement("strong");
        strong.textContent = item.app.name || item.app.id;
        title.append(strong);
        if (isFleetMode() && item.nodeName) {
          const badge = document.createElement("span");
          badge.className = "app-card-node";
          badge.textContent = item.nodeName;
          title.append(badge);
        }
        const meta = document.createElement("span");
        meta.className = "batch-update-row__meta";
        meta.textContent = item.services.map((s) => `${s.name}: ${s.from ? `${s.from} → ` : ""}${s.tag}`).join(" · ");
        copy.append(title, meta);
        pick.append(box, copy);
        const status = document.createElement("span");
        status.className = "batch-update-row__status service-runtime-badge ui-badge";
        status.dataset.tone = "muted";
        status.textContent = "待更新";
        row.append(pick, status);
        if (typeof mountReleaseNotesPreview === "function") {
          const noteServices = item.services.filter((s) => s && s.image && s.tag);
          if (noteServices.length) {
            const notesWrap = document.createElement("div");
            notesWrap.className = "batch-update-row__notes";
            noteServices.forEach((s) => {
              const host = document.createElement("div");
              host.className = "update-release-notes";
              mountReleaseNotesPreview(host, {
                image: s.image,
                fromTag: s.fromTag || s.from || "",
                toTag: s.tag,
                serviceName: noteServices.length > 1 ? s.name : "",
              });
              notesWrap.append(host);
            });
            row.append(notesWrap);
          }
        }
        batchUpdateSafeList.append(row);
      });
    }
  }
  if (batchUpdateSkippedSection && batchUpdateSkippedCount && batchUpdateSkippedList) {
    batchUpdateSkippedCount.textContent = String(skipped.length);
    batchUpdateSkippedSection.hidden = skipped.length === 0;
    batchUpdateSkippedList.replaceChildren();
    skipped.forEach((item) => {
      const row = document.createElement("div");
      row.className = "batch-update-row";
      row.dataset.skipped = "true";
      const copy = document.createElement("div");
      copy.className = "batch-update-row__copy";
      const title = document.createElement("div");
      title.className = "batch-update-row__title";
      const strong = document.createElement("strong");
      strong.textContent = item.app.name || item.app.id;
      title.append(strong);
      if (isFleetMode() && item.nodeName) {
        const badge = document.createElement("span");
        badge.className = "app-card-node";
        badge.textContent = item.nodeName;
        title.append(badge);
      }
      const meta = document.createElement("span");
      meta.className = "batch-update-row__meta";
      meta.textContent = item.reason;
      copy.append(title, meta);
      const status = document.createElement("span");
      status.className = "batch-update-row__status service-runtime-badge ui-badge";
      status.dataset.tone = "warning";
      status.textContent = "跳过";
      row.append(copy, status);
      batchUpdateSkippedList.append(row);
    });
  }
  if (batchUpdateProgress) {
    batchUpdateProgress.hidden = true;
    batchUpdateProgress.textContent = "";
  }
  if (batchUpdateCancel) {
    batchUpdateCancel.textContent = safe.length ? "取消" : "关闭";
    batchUpdateCancel.disabled = false;
  }
  if (batchUpdateConfirm) {
    batchUpdateConfirm.hidden = safe.length === 0;
  }
  const buBackupBox = document.querySelector("#batch-update-backup-box");
  const buBackupBefore = document.querySelector("#batch-update-backup-before");
  const buBackupRepo = document.querySelector("#batch-update-backup-repo");
  const repos = Array.isArray(backupCenterState.repositories) ? backupCenterState.repositories : [];
  if (buBackupBox) {
    buBackupBox.hidden = safe.length === 0 || repos.length === 0;
    if (buBackupBefore) buBackupBefore.checked = false;
    if (buBackupRepo) {
      buBackupRepo.replaceChildren();
      repos.forEach((r) => {
        const opt = document.createElement("option");
        opt.value = r.id;
        opt.textContent = `${r.name || r.id} (${r.bucket})`;
        buBackupRepo.append(opt);
      });
      if (backupCenterState.default_repository_id && repos.some((r) => r.id === backupCenterState.default_repository_id)) {
        buBackupRepo.value = backupCenterState.default_repository_id;
      }
      buBackupRepo.hidden = true;
    }
  }
  syncBatchUpdateConfirm();
  openDialog(batchUpdateDialog, safe.length ? batchUpdateCancel : batchUpdateClose);
};

const runBatchUpdate = async () => {
  if (batchUpdateRunning || !batchUpdateDialog?.open) return;
  const checkedIDs = new Set(
    Array.from(batchUpdateSafeList?.querySelectorAll('input[data-batch-update-app]:checked') || [])
      .map((input) => input.dataset.batchUpdateApp),
  );
  const selected = batchUpdatePlan.safe.filter((item) => checkedIDs.has(item.app.id));
  if (!selected.length) {
    if (batchUpdateProgress) {
      batchUpdateProgress.hidden = false;
      batchUpdateProgress.textContent = "请至少勾选一个安全候选应用。";
    }
    return;
  }
  batchUpdateRunning = true;
  setScopeBusy("batch-update", batchUpdateDialog, true, `正在批量更新 ${selected.length} 个应用…`);
  batchUpdateSafeList?.querySelectorAll("input").forEach((input) => { input.disabled = true; });
  if (batchUpdateConfirm) batchUpdateConfirm.disabled = true;
  if (batchUpdateCancel) batchUpdateCancel.disabled = true;
  if (batchUpdateClose) batchUpdateClose.disabled = true;

  const summaryItems = batchUpdatePlan.skipped.map((item) => ({
    id: item.app.id,
    name: item.app.name || item.app.id,
    nodeName: item.nodeName,
    status: "skipped",
    reason: item.reason,
  }));

  try {
    for (let index = 0; index < selected.length; index += 1) {
      const item = selected[index];
      const row = batchUpdateSafeList?.querySelector(`.batch-update-row[data-app-id="${CSS.escape(item.app.id)}"]`);
      const badge = row?.querySelector(".batch-update-row__status");
      if (badge) {
        badge.dataset.tone = "muted";
        badge.textContent = "更新中…";
      }
      if (batchUpdateProgress) {
        batchUpdateProgress.hidden = false;
        batchUpdateProgress.textContent = `进度 ${index + 1}/${selected.length}：正在更新 ${item.app.name || item.app.id}…`;
      }
      try {
        const buBackupBefore = document.querySelector("#batch-update-backup-before");
        const buBackupRepo = document.querySelector("#batch-update-backup-repo");
        const extra = (buBackupBefore && buBackupBefore.checked)
          ? { backup_before_update: true, ...(buBackupRepo?.value ? { backup_repository_id: buBackupRepo.value } : {}) }
          : {};
        await pollAsyncAppUpdate(item.app, item.services.map((s) => ({ name: s.name, tag: s.tag })), extra);
        if (badge) {
          badge.dataset.tone = "success";
          badge.textContent = "已更新";
        }
        summaryItems.push({ id: item.app.id, name: item.app.name || item.app.id, nodeName: item.nodeName, status: "succeeded", reason: "" });
      } catch (error) {
        if (requiresRiskConfirm(error.preview)) {
          const reason = "需要高风险配置确认，已跳过（请到应用详情手动更新）";
          if (badge) {
            badge.dataset.tone = "warning";
            badge.textContent = "跳过（高风险）";
          }
          summaryItems.push({ id: item.app.id, name: item.app.name || item.app.id, nodeName: item.nodeName, status: "skipped", reason });
        } else {
          const reason = error.message || "更新失败";
          if (badge) {
            badge.dataset.tone = "danger";
            badge.textContent = "失败";
            badge.title = reason;
          }
          summaryItems.push({ id: item.app.id, name: item.app.name || item.app.id, nodeName: item.nodeName, status: "failed", reason });
        }
      }
    }
    const succeededCount = summaryItems.filter((r) => r.status === "succeeded").length;
    const skippedCount = summaryItems.filter((r) => r.status === "skipped").length;
    const failedCount = summaryItems.filter((r) => r.status === "failed").length;
    const summaryText = `批量更新完成：成功 ${succeededCount}，跳过 ${skippedCount}，失败 ${failedCount}`;
    if (batchUpdateProgress) {
      batchUpdateProgress.hidden = false;
      batchUpdateProgress.textContent = summaryText;
    }
    try {
      pendingForceRefresh = true;
      await renderWorkspace();
    } catch (_refreshError) {
      // Keep result summary visible even if refresh fails.
    }
    renderBatchResult({
      title: summaryText,
      items: summaryItems,
      tone: failedCount > 0 ? "danger" : skippedCount > 0 ? "warning" : "success",
      retryAction: failedCount > 0 ? (failed) => retryFailedBatchUpdates(failed.map((f) => f.id)) : null,
    });
    showStatus(summaryText, failedCount > 0, failedCount > 0 ? (succeededCount > 0 ? "partial" : "failed") : "succeeded");
  } finally {
    batchUpdateRunning = false;
    setScopeBusy("batch-update", batchUpdateDialog, false);
    if (batchUpdateConfirm) batchUpdateConfirm.hidden = true;
    if (batchUpdateCancel) {
      batchUpdateCancel.textContent = "关闭";
      batchUpdateCancel.disabled = false;
    }
    if (batchUpdateClose) batchUpdateClose.disabled = false;
  }
};

const retryFailedBatchUpdates = async (failedIDs) => {
  if (busy || batchUpdateRunning || !Array.isArray(failedIDs) || !failedIDs.length) return;
  const idSet = new Set(failedIDs);
  const items = batchUpdatePlan.safe.filter((entry) => entry && entry.app && idSet.has(entry.app.id));
  if (!items.length) return;
  batchUpdateRunning = true;
  setScopeBusy("batch", batchResult, true, `正在批量更新 ${items.length} 个应用…`);
  const results = [];
  try {
    for (let index = 0; index < items.length; index += 1) {
      const item = items[index];
      renderBatchResult({
        title: `正在批量更新（${index + 1}/${items.length}）：${item.app.name || item.app.id}…`,
        items: [...results, { id: item.app.id, name: item.app.name || item.app.id, nodeName: item.nodeName, status: "running", reason: "" }],
        tone: "info",
        running: true,
      });
      try {
        await pollAsyncAppUpdate(item.app, item.services.map((s) => ({ name: s.name, tag: s.tag })), {});
        results.push({ id: item.app.id, name: item.app.name || item.app.id, nodeName: item.nodeName, status: "succeeded", reason: "" });
      } catch (error) {
        results.push({ id: item.app.id, name: item.app.name || item.app.id, nodeName: item.nodeName, status: "failed", reason: error.message || "更新失败" });
      }
    }
    const succeededCount = results.filter((r) => r.status === "succeeded").length;
    const failedCount = results.filter((r) => r.status === "failed").length;
    const summaryText = `批量更新完成：成功 ${succeededCount}，跳过 0，失败 ${failedCount}`;
    try {
      pendingForceRefresh = true;
      await renderWorkspace();
    } catch (_refreshError) {
      // Keep result summary visible even if refresh fails.
    }
    renderBatchResult({
      title: summaryText,
      items: results,
      tone: failedCount > 0 ? "danger" : "success",
      retryAction: failedCount > 0 ? (failed) => retryFailedBatchUpdates(failed.map((f) => f.id)) : null,
    });
    showStatus(summaryText, failedCount > 0, failedCount > 0 ? (succeededCount > 0 ? "partial" : "failed") : "succeeded");
  } finally {
    batchUpdateRunning = false;
    setScopeBusy("batch", batchResult, false);
  }
};

if (batchModeToggle) {
  batchModeToggle.addEventListener("click", () => {
    if (busy) return;
    batchMode = !batchMode;
    if (!batchMode) batchSelected.clear();
    syncBatchUI();
  });
}
if (batchExit) batchExit.addEventListener("click", exitBatchMode);
if (batchClear) {
  batchClear.addEventListener("click", () => {
    batchSelected.clear();
    syncBatchUI();
  });
}
if (batchSelectAll) {
  batchSelectAll.addEventListener("click", () => {
    for (const app of lastApps) {
      if (visibleAppIDs.has(app.id) && isAppNodeReady(app)) batchSelected.add(app.id);
    }
    syncBatchUI();
  });
}
if (batchStart) batchStart.addEventListener("click", () => runBatchLifecycle("start"));
if (batchRestart) batchRestart.addEventListener("click", () => runBatchLifecycle("restart"));
if (batchStop) batchStop.addEventListener("click", () => runBatchLifecycle("stop"));
if (batchUpdateToggle) batchUpdateToggle.addEventListener("click", () => openBatchUpdateDialog());
if (batchUpdateClose) {
  batchUpdateClose.addEventListener("click", () => {
    if (!batchUpdateRunning && batchUpdateDialog?.open) batchUpdateDialog.close("cancel");
  });
}
if (batchUpdateCancel) {
  batchUpdateCancel.addEventListener("click", () => {
    if (!batchUpdateRunning && batchUpdateDialog?.open) batchUpdateDialog.close("cancel");
  });
}
if (batchUpdateDialog) {
  batchUpdateDialog.addEventListener("cancel", (event) => {
    if (batchUpdateRunning) event.preventDefault();
  });
  batchUpdateDialog.addEventListener("close", () => {
    if (typeof abortReleaseNotesRequests === "function") abortReleaseNotesRequests();
  });
}
if (batchUpdateForm) {
  batchUpdateForm.addEventListener("submit", (event) => {
    event.preventDefault();
    runBatchUpdate();
  });
}
if (runtimeProbeRetry) {
  runtimeProbeRetry.addEventListener("click", () => {
    if (!busy) refreshWorkspace({ forceRefresh: true });
  });
}

const appUpdateDeltaInfo = (app) => {
  const updatable = serviceImages(app).filter((svc) => svc.update);
  const parts = [];
  let singleDelta = "";
  updatable.forEach((svc) => {
    const candidates = Array.isArray(svc.candidates) ? svc.candidates : [];
    const digestCandidate = candidates.find((c) => c && c.digest);
    const toTag = String(svc.default_tag || (candidates[0] && candidates[0].tag) || svc.latest || "").trim();
    const rawImg = String(svc.image || "").trim();
    const imgTag = rawImg.includes(":") ? rawImg.slice(rawImg.lastIndexOf(":") + 1) : "";
    const fromTag = String(svc.tag || imgTag || "").trim();
    let delta = "";
    if (digestCandidate) {
      delta = "digest";
    } else if (fromTag && toTag && fromTag !== toTag) {
      delta = `${fromTag} → ${toTag}`;
    } else if (toTag) {
      delta = `→ ${toTag}`;
    }
    if (delta) {
      parts.push(svc.name ? `${svc.name}: ${delta}` : delta);
      if (updatable.length === 1) singleDelta = delta;
    }
  });
  const offered = Array.isArray(app?.actions) ? app.actions : [];
  const updateAction = offered.find((a) => a && a.id === "update") || null;
  return {
    hasUpdate: appHasUpdate(app),
    shortDelta: singleDelta && singleDelta.length <= 16 ? singleDelta : "",
    tooltip: parts.join(" · "),
    action: updateAction,
  };
};

const triggerAppUpdate = (app) => {
  if (!app || busy || isAppBusyLocal(app.id)) return;
  if (!isAppNodeReady(app)) {
    showStatus("目标节点离线或未就绪，写操作已禁用。", true);
    return;
  }
  const offered = Array.isArray(app.actions) ? app.actions : [];
  const updateAction = offered.find((a) => a && a.id === "update");
  if (updateAction) {
    runAppAction(app, updateAction);
  } else {
    showDetail(app.id, "overview");
  }
};

const appFailureContext = (app) => {
  if (!app || (app.status !== "异常" && app.status !== "部分异常") || appRuntimeUnavailable(app)) return null;
  const services = serviceImages(app);
  const failing = services.find((svc) => {
    const st = String(svc.runtime_state || "").trim().toLowerCase();
    const hl = String(svc.health || "").trim().toLowerCase();
    return ["exited", "dead", "failed", "unhealthy", "missing", "restarting"].includes(st)
      || hl === "unhealthy"
      || Number(svc.exit_code || 0) > 0;
  }) || null;
  return {
    serviceName: failing?.name || "",
    exitCode: Number(failing?.exit_code || 0),
    health: String(failing?.health || "").trim().toLowerCase(),
    runtimeText: String(failing?.runtime_text || "").trim(),
    summary: String(app.runtime_summary || app.runtime_error || "").trim(),
  };
};

const openAppLogs = (app, serviceName = "") => {
  if (!app || busy) return;
  pendingLogService = serviceName || "";
  showDetail(app.id, "logs");
};

const buildInlineFailureElement = (app, failure, { compact = false } = {}) => {
  const displayName = app.meta?.display_name || app.name || app.id;
  const wrap = document.createElement("div");
  wrap.className = compact ? "app-failure-inline app-failure-inline--table" : "app-failure-inline";
  wrap.dataset.tone = app.status === "异常" ? "danger" : "warning";

  const body = document.createElement("span");
  body.className = "app-failure-inline__body";
  body.append(iconNode("alert"));
  const tipParts = [];
  if (failure.summary) {
    const sumSpan = document.createElement("span");
    sumSpan.className = "app-failure-inline__text";
    sumSpan.textContent = failure.summary;
    body.append(sumSpan);
    tipParts.push(failure.summary);
  } else if (failure.serviceName) {
    const svc = document.createElement("code");
    svc.className = "app-failure-inline__svc";
    svc.textContent = failure.serviceName;
    body.append(svc);
    tipParts.push(failure.serviceName);
  }
  if (failure.exitCode > 0) {
    const codeSpan = document.createElement("span");
    codeSpan.className = "app-failure-inline__reason";
    codeSpan.textContent = `异常退出(${failure.exitCode})`;
    body.append(codeSpan);
    tipParts.push(`Exit ${failure.exitCode}`);
  } else if (failure.health === "unhealthy") {
    const healthSpan = document.createElement("span");
    healthSpan.className = "app-failure-inline__reason";
    healthSpan.textContent = "健康检查异常";
    body.append(healthSpan);
    tipParts.push("unhealthy");
  }
  if (failure.runtimeText) {
    if (!failure.summary) {
      const rtSpan = document.createElement("span");
      rtSpan.className = "app-failure-inline__text";
      rtSpan.textContent = failure.runtimeText;
      body.append(rtSpan);
    }
    tipParts.push(failure.runtimeText);
  }
  if (tipParts.length) body.title = tipParts.join(" · ");

  const logsBtn = document.createElement("button");
  logsBtn.type = "button";
  logsBtn.className = "ui-btn ui-btn--ghost ui-btn--sm app-failure-logs-btn";
  logsBtn.dataset.action = "failure-logs";
  logsBtn.textContent = "查看日志";
  logsBtn.setAttribute("aria-label", `查看 ${displayName} 日志`);
  logsBtn.addEventListener("click", (event) => {
    event.stopPropagation();
    openAppLogs(app, failure.serviceName);
  });

  wrap.append(body, logsBtn);
  return wrap;
};

// Keep interruption-prone actions in an inline disclosure, never under a clipped popup.
const groupSecondaryActions = (row, actions, displayName) => {
  const buttons = actions.querySelectorAll('[data-action="restart"], [data-action="stop"], [data-action="edit-meta"]');
  if (!buttons.length) return;
  const toggle = document.createElement("button");
  toggle.type = "button";
  toggle.className = "ui-btn ui-btn--ghost ui-btn--sm";
  toggle.dataset.action = "more";
  toggle.textContent = "更多";
  toggle.setAttribute("aria-label", `${displayName} 更多操作`);
  const panel = document.createElement("div");
  panel.className = "app-secondary-actions";
  panel.setAttribute("role", "group");
  panel.setAttribute("aria-label", `${displayName} 更多操作`);
  for (const button of buttons) {
    if (button.classList.contains("ui-btn--icon")) {
      button.classList.remove("ui-btn--icon");
      button.append(document.createTextNode({ restart: "重启", stop: "停止", "edit-meta": "编辑元信息" }[button.dataset.action]));
    }
    panel.append(button);
  }
  const setExpanded = (open) => {
    panel.hidden = !open;
    toggle.setAttribute("aria-expanded", String(open));
    toggle.textContent = open ? "收起" : "更多";
  };
  setExpanded(false);
  toggle.addEventListener("click", (event) => {
    event.stopPropagation();
    setExpanded(panel.hidden);
  });
  row.addEventListener("keydown", (event) => {
    if (event.key === "Escape" && !panel.hidden) {
      event.stopPropagation();
      setExpanded(false);
      toggle.focus();
    }
  });
  actions.append(toggle);
  if (row.matches("tr")) actions.parentElement.append(panel);
  else row.append(panel);
};

const enhanceAppCard = (card, app) => {
  if (!card || !app) return card;
  const displayName = app.meta?.display_name || app.name || app.id;
  const nodeOperable = isAppNodeReady(app);

  // 1. Ensure long app names carry hover tooltip.
  const nameNode = card.querySelector("[data-app-name]");
  if (nameNode) nameNode.title = displayName;

  // 2. Make the "可更新" badge an interactive trigger opening #update-dialog.
  const updateHint = card.querySelector("[data-update-hint]");
  if (updateHint && updateHint.parentNode) {
    const deltaInfo = appUpdateDeltaInfo(app);
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "app-card-status app-update-trigger ui-badge ui-badge--warning ui-badge--plain";
    btn.dataset.status = "有新版本";
    btn.dataset.updateHint = "";
    btn.dataset.action = "update-badge";
    const lbl = document.createElement("span");
    lbl.className = "app-update-trigger__label";
    lbl.textContent = "可更新";
    btn.append(lbl);
    if (deltaInfo.shortDelta && !card.querySelector(".app-card-version[data-state=outdated]") && !app.service_images?.length) {
      const deltaSpan = document.createElement("span");
      deltaSpan.className = "app-update-trigger__delta";
      deltaSpan.textContent = deltaInfo.shortDelta;
      btn.append(deltaSpan);
    }
    btn.setAttribute("aria-label", `更新 ${displayName}`);
    if (isFleetMode() && !nodeOperable) {
      btn.disabled = true;
      btn.title = "目标节点离线或未就绪，写操作已禁用";
    } else if (deltaInfo.tooltip) {
      btn.title = `${displayName} · ${deltaInfo.tooltip}`;
    } else {
      btn.title = `更新 ${displayName}`;
    }
    btn.addEventListener("click", (event) => {
      event.stopPropagation();
      triggerAppUpdate(app);
    });
    updateHint.replaceWith(btn);
  }

  // 3. Actionable inline failure context with direct log jump.
  const failure = appFailureContext(app);
  const runtimeNode = card.querySelector("[data-app-runtime]");
  if (runtimeNode && failure) {
    runtimeNode.replaceChildren(buildInlineFailureElement(app, failure));
    runtimeNode.classList.add("app-card-runtime--actionable");
    runtimeNode.dataset.tone = app.status === "异常" ? "danger" : "warning";
    runtimeNode.hidden = false;
  }

  // 4. Clickable & copyable exposed domain/URL pill.
  const urlNode = card.querySelector("[data-app-url]");
  if (urlNode && !app.rules_error) {
    const urls = [];
    (Array.isArray(app.rules) ? app.rules : []).forEach((rule) => {
      if (!rule || rule.enabled === false) return;
      const href = publicURLFromRule(rule);
      if (href && !urls.includes(href)) urls.push(href);
    });
    if (urls.length) {
      urlNode.replaceChildren();
      urlNode.classList.add("app-card-url--interactive");
      const primaryURL = urls[0];
      const pill = document.createElement("a");
      pill.className = "app-card-url-pill";
      pill.href = primaryURL;
      pill.target = "_blank";
      pill.rel = "noopener noreferrer";
      pill.title = primaryURL;
      const iconWrap = document.createElement("span");
      iconWrap.className = "app-card-url-icon";
      iconWrap.setAttribute("aria-hidden", "true");
      iconWrap.append(iconNode("globe"));
      const hostText = document.createElement("span");
      hostText.className = "app-card-url-text";
      hostText.textContent = displayHost(primaryURL);
      const ext = iconNode("external");
      ext.classList.add("app-card-url-ext");
      pill.append(iconWrap, hostText, ext);
      pill.addEventListener("click", (event) => event.stopPropagation());
      urlNode.append(pill);

      if (urls.length > 1) {
        const more = document.createElement("span");
        more.className = "app-card-url-more";
        more.textContent = `+${urls.length - 1}`;
        more.title = urls.map(displayHost).join("\n");
        urlNode.append(more);
      }

      const copyBtn = document.createElement("button");
      copyBtn.type = "button";
      copyBtn.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm app-card-url-copy";
      copyBtn.dataset.action = "copy-url";
      copyBtn.setAttribute("aria-label", "复制入口域名");
      copyBtn.title = "复制入口域名";
      copyBtn.append(iconNode("copy"));
      copyBtn.addEventListener("click", async (event) => {
        event.stopPropagation();
        try {
          await copyText(primaryURL);
        } catch (err) {
          showStatus(err.message || "复制失败", true);
        }
      });
      urlNode.append(copyBtn);
      urlNode.hidden = false;
      // The way in belongs beside the ports, not on a row of its own.
      const portNode = card.querySelector("[data-app-ports]");
      if (portNode) {
        const endpoints = document.createElement("div");
        endpoints.className = "app-card-endpoints";
        portNode.replaceWith(endpoints);
        endpoints.append(portNode, urlNode);
      }
    }
  }

  // 5. Add 1-click "日志" quick action cleanly alongside .app-card-actions in a unified footer.
  const actionsHost = card.querySelector(".app-card-actions");
  if (actionsHost && !card.querySelector(".app-card-footer")) {
    const footer = document.createElement("div");
    footer.className = "app-card-footer";
    const quickOps = document.createElement("div");
    quickOps.className = "app-card-quick-ops";
    const logsBtn = document.createElement("button");
    logsBtn.type = "button";
    logsBtn.className = "ui-btn ui-btn--ghost ui-btn--sm app-card-logs-btn";
    logsBtn.dataset.action = "quick-logs";
    logsBtn.title = "快速日志";
    logsBtn.setAttribute("aria-label", `快速查看 ${displayName} 日志`);
    const logsLabel = document.createElement("span");
    logsLabel.textContent = "日志";
    logsBtn.append(iconNode("terminal"), logsLabel);
    logsBtn.addEventListener("click", (event) => {
      event.stopPropagation();
      if (typeof openQuickLogsDrawer === "function") openQuickLogsDrawer(app);
      else openAppLogs(app);
    });
    quickOps.append(logsBtn);
    actionsHost.parentNode.insertBefore(footer, actionsHost);
    footer.append(quickOps, actionsHost);
    groupSecondaryActions(card, actionsHost, displayName);
  }

  return card;
};

const renderInventoryRows = () => {
  inventoryRecords = lastApps.map(inventoryRecord);
  if (appViewMode !== "table") appTableBody.replaceChildren();
  if (appViewMode !== "topology") appTopologyWrap.replaceChildren();
  if (appViewMode !== "cards") {
    listNode.replaceChildren();
    if (appViewMode === "table") renderAppsTable(lastApps);
    return;
  }
  const grouped = appSortMode === "attention" && inventoryRecords.length > 3;
  const attention = grouped ? inventoryRecords.filter((record) => record.fleetRank === "attention") : [];
  const running = grouped ? inventoryRecords.filter((record) => record.fleetRank === "running") : inventoryRecords;
  const card = (record) => enhanceAppCard(renderApp(record.app, record), record.app);
  const nodes = [];
  if (attention.length && running.length) nodes.push(fleetGroup("attention", "需要关注", attention.length));
  nodes.push(...attention.map(card));
  if (attention.length && running.length) nodes.push(fleetGroup("running", "运行中", running.length));
  nodes.push(...running.map(card));
  listNode.replaceChildren(...nodes);
};

const renderApps = (apps, { received = false, refreshStats = false } = {}) => {
  const focus = inventoryFocus();
  const expandedIDs = new Set(Array.from(
    document.querySelectorAll('[data-action="more"][aria-expanded="true"]'),
    (button) => button.closest(".app-card, [data-app-row]"),
  ).map((row) => row.dataset.id || row.dataset.appRow));
  const sorted = typeof sortAppsByPreference === "function"
    ? sortAppsByPreference(Array.isArray(apps) ? apps : [])
    : sortFleet(Array.isArray(apps) ? apps : []);
  const list = sorted;
  lastApps = list;
  renderInventoryRows();
  if (typeof syncAppGroupFilterOptions === "function") syncAppGroupFilterOptions(list);
  scheduleImageRefresh(list);
  countNode.hidden = list.length === 0;
  countNode.textContent = `${list.length} 个`;
  markSelectedApp(view === "detail" ? selectedAppID : listSelectionID);
  renderFleetSummary(list);
  if (typeof renderNodeHealthStrip === "function") renderNodeHealthStrip(list);
  renderRuntimeProbeBanner(list);
  renderInventoryChips(list);
  renderFleetFocus(list);
  renderIdleOverview(list);
  applyInventoryFilter({ syncControls: false });
  syncListPanel();
  for (const id of expandedIDs) {
    const selector = appViewMode === "table" ? `[data-app-row="${CSS.escape(id)}"]` : `.app-card[data-id="${CSS.escape(id)}"]`;
    document.querySelector(`${selector} [data-action="more"]`)?.click();
  }
  busyApps.forEach((id) => applyAppBusyDOM(id, true));
  restoreInventoryFocus(focus);
  if (received && list.length) {
    void hydrateAppStats(refreshStats);
    updateWorkspaceFreshness();
  } else if (!list.length) {
    resetAppStats();
    updateWorkspaceFreshness(null, { clear: true });
  }
};

const renderFleetFocus = () => {
  const node = document.querySelector("#fleet-focus");
  if (!node) return;
  node.hidden = true;
  node.textContent = "";
};

// A one-line read on the node: how many apps run, how many can be updated.
const renderInventoryChips = (apps) => {
  if (!inventoryChipsNode) return;
  const list = Array.isArray(apps) ? apps : [];
  if (!list.length) {
    inventoryChipsNode.hidden = true;
    inventoryChipsNode.replaceChildren();
    return;
  }
  const running = list.filter((app) => appBucket(app) === "running").length;
  const updates = list.filter((app) => appHasUpdate(app)).length;
  const stopped = list.filter((app) => appBucket(app) === "stopped").length;
  const activeFilter = inventorySelect.value;
  const extra = statusFilters.map(([value, label]) => {
    const count = list.filter((app) => value === "attention" ? fleetRank(app) < 3 : appBucket(app) === value).length;
    return [value, value, label, count];
  }).filter(([, value, , count]) => value !== "attention" && (activeFilter === value || count));
  const groups = [
    ["total", "all", "全部", list.length],
    ...extra,
    ["running", "running", "运行中", running],
    ["updates", "updates", "可更新", updates],
    ["stopped", "stopped", "已停止", stopped],
  ];

  inventoryChipsNode.replaceChildren(...groups.map(([tone, filter, label, value]) => {
    const chip = document.createElement("button");
    chip.type = "button";
    chip.className = "inventory-chip";
    chip.dataset.tone = tone;
    chip.dataset.filter = filter;
    if (filter === "running") chip.dataset.healthKey = filter;
    chip.dataset.label = label;
    chip.dataset.hot = (filter === "updates" || filter === "fault") && value > 0 ? "true" : "false";
    chip.setAttribute("aria-pressed", String(filter === activeFilter));
    chip.setAttribute("aria-label", `${label}：${value} 个应用`);
    const count = document.createElement("b");
    count.textContent = String(value);
    const copy = document.createElement("span");
    copy.className = "inventory-chip__label";
    copy.textContent = label;
    chip.append(count, copy);
    chip.addEventListener("click", () => {
      const select = document.querySelector("#app-filter");
      if (!select) return;
      select.value = select.value === filter ? "all" : filter;
      applyInventoryFilter();
    });
    return chip;
  }));
  inventoryChipsNode.hidden = false;
};

const renderEngineBadge = (engine) => {
  if (!engineStatus) return;
  if (!selectedAgentID) {
    engineStatus.hidden = true;
    return;
  }
  if (isFleetMode()) {
    const readyCount = readyAgents().length;
    const total = agentsCache.length;
    engineReady = readyCount > 0;
    agentOnline = agentsCache.some(isAgentOnline);
    engineStatus.dataset.fleet = "true";
    engineStatus.hidden = total === 0 || readyCount === total;
    engineStatus.dataset.ready = readyCount > 0 ? "true" : "false";
    engineStatus.textContent = readyCount > 0 ? `${readyCount}/${total} 台节点就绪` : "暂无可用节点";
    return;
  }
  delete engineStatus.dataset.fleet;
  engineStatus.hidden = false;
  if (!agentOnline) {
    engineReady = false;
    engineStatus.dataset.ready = "false";
    engineStatus.textContent = "节点离线";
    return;
  }
  if (!engine) {
    engineReady = false;
    engineStatus.dataset.ready = "false";
    engineStatus.textContent = "无法检测 Docker 状态";
    return;
  }
  engineReady = engine.ready === true;
  if (engine.state === "detection-failed") {
    engineStatus.dataset.ready = "false";
    engineStatus.textContent = "无法检测 Docker 状态";
    return;
  }
  engineStatus.dataset.ready = engineReady ? "true" : "false";
  if (executionFaceUnavailable(engine)) {
    engineStatus.textContent = "暂时无法执行";
    return;
  }
  if (engineReady) {
    engineStatus.textContent = engine.version ? `Docker 引擎 ${engine.version} 已就绪` : "Docker 引擎已就绪";
    engineStatus.hidden = true;
    return;
  }
  engineStatus.textContent = "尚未安装 Docker";
};

// R10: a failed read keeps the rows that were already on screen and says so.
// A different node never reuses them, so the old node cannot look new.
const workspaceStaleNode = document.querySelector("#app-stale");
const workspaceStaleCopy = document.querySelector("#app-stale-copy");
const workspaceStaleRetry = document.querySelector("#app-stale-retry");

const clearWorkspaceStale = () => {
  if (workspaceStaleNode) workspaceStaleNode.hidden = true;
  delete listNode.dataset.stale;
};

const showWorkspaceStale = (message) => {
  if (!workspaceStaleNode || !workspaceStaleCopy) return;
  workspaceStaleCopy.textContent = message;
  workspaceStaleNode.hidden = false;
  listNode.dataset.stale = "true";
};

const forgetWorkspace = () => {
  lastRenderedAgentID = "";
  lastEngine = null;
  engineReady = false;
  workspaceNode.hidden = true;
  abortRuntimeStatusInFlight();
  imageRefreshAbortController?.abort();
  conditionalApiCache?.clear();
  clearWorkspaceStale();
  if (isFleetMode()) engineCache.clear();
  else engineCache.delete(selectedAgentID);
  renderApps([]);
  if (typeof syncAutomationViewApps === "function") syncAutomationViewApps();
  if (view === "detail") leaveDetail({ force: true });
};

const retainWorkspaceAfterFailure = (error, previous) => {
  const retained = Array.isArray(previous) ? previous : [];
  const transient = !error?.status || [408, 429].includes(error.status) || error.status >= 500;
  if (isAbortError(error) || error?.denied || !transient || primarySection !== "apps") return false;
  if (!selectedAgentID || lastRenderedAgentID !== selectedAgentID || !agentOnline || !retained.length) return false;
  engineReady = false;
  resetAppStats();
  workspaceNode.hidden = false;
  showWorkspaceStale(`刷新失败，显示上次读取的 ${retained.length} 个应用。请重试后再操作。`);
  if (sectionFreshness.apps) sectionFreshness.apps.stale = true;
  renderWorkspaceFreshness();
  renderApps(retained);
  if (view === "detail") showStatus("刷新失败，请重试后再操作。", true);
  return true;
};

const handleWorkspaceListError = (error) => {
  if (error.denied) {
    forgetWorkspace();
    showContext("denied");
    return false;
  }
  if (retainWorkspaceAfterFailure(error, lastApps)) return false;
  throw error;
};

const mergeRuntimePatchIntoApp = (app, patch) => {
  if (!app || !patch) return app;
  const byService = new Map(
    (Array.isArray(patch.service_images) ? patch.service_images : [])
      .filter((item) => item && item.name)
      .map((item) => [item.name, item]),
  );
  const nextServices = Array.isArray(app.service_images)
    ? app.service_images.map((svc) => {
      const update = svc && svc.name ? byService.get(svc.name) : null;
      if (!update) return svc;
      return {
        ...svc,
        runtime_state: update.runtime_state || "",
        health: update.health || "",
        runtime_text: update.runtime_text || "",
        exit_code: update.exit_code || 0,
      };
    })
    : app.service_images;
  return {
    ...app,
    status: patch.status || app.status,
    runtime_probe: patch.runtime_probe || "",
    runtime_summary: patch.runtime_summary || "",
    runtime_error: patch.runtime_error || "",
    runtime_checking: Boolean(patch.runtime_checking),
    actions: Array.isArray(patch.actions) && patch.actions.length ? patch.actions : app.actions,
    service_images: nextServices,
  };
};

const hydrateAppsRuntime = async ({ seq, snapshot, apps, forceRefresh = false, retryAttempt = 0 }) => {
  const list = Array.isArray(apps) ? apps : [];
  if (!forceRefresh && !list.some((app) => app && app.runtime_checking)) return;
  const agentKey = snapshot.agent || ALL_NODES_ID;
  const basePath = agentKey === ALL_NODES_ID
    ? "api/apps/runtime-status"
    : `api/apps/runtime-status?agent_id=${encodeURIComponent(agentKey)}`;
  const path = forceRefresh
    ? `${basePath}${basePath.includes("?") ? "&" : "?"}refresh=1`
    : basePath;
  let entry = runtimeStatusInFlight.get(path);
  if (entry && entry.controller.signal.aborted) {
    runtimeStatusInFlight.delete(path);
    entry = null;
  }
  if (!entry) {
    if (runtimeStatusAbortController) {
      if (runtimeStatusInFlightPath) {
        runtimeStatusInFlight.delete(runtimeStatusInFlightPath);
      }
      runtimeStatusAbortController.abort();
      runtimeStatusAbortController = null;
      runtimeStatusInFlightPath = "";
    }
    const controller = new AbortController();
    const nextEntry = { controller, promise: null };
    nextEntry.promise = panelJSON(path, { signal: controller.signal })
      .finally(() => {
        if (runtimeStatusInFlight.get(path) === nextEntry) runtimeStatusInFlight.delete(path);
        if (runtimeStatusAbortController === controller) {
          runtimeStatusAbortController = null;
          runtimeStatusInFlightPath = "";
        }
      });
    runtimeStatusAbortController = controller;
    runtimeStatusInFlightPath = path;
    runtimeStatusInFlight.set(path, nextEntry);
    entry = nextEntry;
  }
  try {
    const payload = await entry.promise;
    if (seq !== workspaceSeq || !contextCurrent(snapshot)) return;
    const updates = Array.isArray(payload && payload.runtime) ? payload.runtime : [];
    if (!updates.length) return;
    const byID = new Map(updates.map((item) => [item.id, item]));
    const merged = lastApps.map((app) => (byID.has(app.id) ? mergeRuntimePatchIntoApp(app, byID.get(app.id)) : app));
    renderApps(merged);
    // Calm background self-heal when ultra-high latency / packet loss caused a
    // transient unavailable probe on an online node.
    const hasTransientUnavailable = updates.some((item) => item && item.runtime_probe === "unavailable" && !String(item.runtime_error || "").includes("离线"));
    if (hasTransientUnavailable && retryAttempt < 2 && document.visibilityState !== "hidden") {
      if (runtimeRetryTimer) clearTimeout(runtimeRetryTimer);
      const delay = retryAttempt === 0 ? 4000 : 8000;
      runtimeRetryTimer = setTimeout(() => {
        runtimeRetryTimer = null;
        if (seq !== workspaceSeq || !contextCurrent(snapshot) || busy) return;
        void hydrateAppsRuntime({ seq, snapshot, apps: lastApps, forceRefresh: true, retryAttempt: retryAttempt + 1 });
      }, delay);
    }
  } catch (error) {
    if (isAbortError(error) || seq !== workspaceSeq || !contextCurrent(snapshot)) return;
  }
};

const renderFleetWorkspace = async ({ seq, snapshot, navigation, keepDetailID, keepDetailApp, keepSection, composeRevision, forceRefresh, signal }) => {
  if (primarySection === "apps") {
    showContext("");
    workspaceNode.hidden = false;
  } else {
    workspaceNode.hidden = true;
  }
  const onlineIDs = agentsCache.filter(isAgentOnline).map((agent) => agent.id);
  if (forceRefresh) {
    onlineIDs.forEach((id) => engineCache.delete(id));
  }
  // Display the authorized inventory as soon as it arrives. Jobs on an
  // unverified node stay disabled. Coalesce progress updates from fast peers.
  let displayed = false;
  let paintTimer = null;
  const onProgress = () => {
    if (!displayed || paintTimer || seq !== workspaceSeq) return;
    paintTimer = setTimeout(() => {
      paintTimer = null;
      if (signal?.aborted || seq !== workspaceSeq || !contextCurrent(snapshot) || listNode.dataset.stale === "true") return;
      agentPicker.refresh();
      renderEngineBadge(null);
      renderApps(lastApps);
    }, 100);
  };
  void probeEngines(onlineIDs, null, { signal, force: forceRefresh, onProgress });
  let payload;
  try {
    payload = await panelJSON(forceRefresh ? "api/apps?refresh=1" : "api/apps", { signal });
  } catch (error) {
    if (isAbortError(error) || seq !== workspaceSeq || !navigationCurrent(navigation)) return;
    workspaceAbortController?.abort();
    return handleWorkspaceListError(error);
  }
  if (seq !== workspaceSeq || !contextCurrent(snapshot)) return;
  displayed = true;
  clearWorkspaceStale();
  lastRenderedAgentID = snapshot.agent;
  agentOnline = agentsCache.some(isAgentOnline);
  engineReady = readyAgents().length > 0;
  agentPicker.refresh();
  renderEngineBadge(null);
  const deployedSet = new Set(agentsCache.map((agent) => agent.id));
  const fleetApps = (Array.isArray(payload.apps) ? payload.apps : []).filter((app) => !deployedSet.size || !app.agent_id || deployedSet.has(app.agent_id));
  renderApps(fleetApps, { received: true, refreshStats: forceRefresh });
  if (typeof syncAutomationViewApps === "function") syncAutomationViewApps();
  if (!forceRefresh) {
    void hydrateAppsRuntime({ seq, snapshot, apps: fleetApps });
  }
  if (primarySection !== "apps") {
    workspaceNode.hidden = true;
    return !payload.error;
  }
  if (!navigationCurrent(navigation) || detailApp !== keepDetailApp) return;
  if (payload.error) showStatus(payload.error, true);
  if (keepDetailID) {
    const stillThere = fleetApps.some((app) => app.id === keepDetailID);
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
  }
  syncListPanel();
  return !payload.error;
};

const loadAgents = async () => {
  const [payload, plugin] = await Promise.all([
    panelJSON("/panel-api/agents"),
    panelJSON("/panel-api/plugins/docker-app"),
  ]);
  const remotes = Array.isArray(payload.agents)
    ? payload.agents.filter((agent) => agent && agent.is_local !== true && agent.mode !== "local")
    : [];
  const deployed = new Set();
  const instances = Array.isArray(plugin.instances) ? plugin.instances : [];
  instances.forEach((instance) => {
    const targets = Array.isArray(instance && instance.targets) ? instance.targets : [];
    targets.forEach((target) => {
      const id = String(target || "").trim();
      if (id) deployed.add(id);
    });
  });
  agentsCache = remotes.filter((agent) => deployed.has(agent.id));
  const params = new URLSearchParams(window.location.search);
  const requested = params.get("agent_id") || "";
  selectedAgentID = (requested === ALL_NODES_ID && agentsCache.length >= 2)
    ? ALL_NODES_ID
    : agentsCache.some((agent) => agent.id === requested)
      ? requested
      : (agentsCache.length === 1 ? agentsCache[0].id : "");
  agentPicker.refresh(selectedAgentID);
  const requestedApp = params.get("app") || "";
  const requestedSection = params.get("section") || "";
  const requestedView = params.get("view") || "";
  const requestedTab = params.get("tab") || "";
  const validAutoTabs = new Set(["snapshots", "repos", "schedules", "autoupdate", "notifications"]);
  const validResTabs = new Set(["images", "volumes", "networks", "unmanaged"]);
  if (requestedView === "backup-center" || (!requestedApp && requestedSection === "automation")) {
    restoreTarget = {
      primarySection: "automation",
      backupCenter: true,
      tab: validAutoTabs.has(requestedTab) ? requestedTab : "snapshots",
    };
  } else if (!requestedApp && requestedSection === "resources") {
    restoreTarget = {
      primarySection: "resources",
      tab: validResTabs.has(requestedTab) ? requestedTab : "images",
    };
  } else if (!requestedApp && requestedSection === "activity") {
    restoreTarget = { primarySection: "activity" };
  } else {
    restoreTarget = requestedApp && selectedAgentID
      ? { app: requestedApp, section: requestedSection || "overview" }
      : null;
  }
};

agentPicker.onChange = async (value) => {
  if (busy) { agentPicker.setValue(selectedAgentID); return; }
  if (primarySection === "apps" && !(await confirmLeaveEditor())) {
    agentPicker.setValue(selectedAgentID);
    return;
  }
  exitBatchMode();
  renderBatchResult();
  fleetNodeFilter = "all";
  if (view === "detail") leaveDetail({ force: true });
  contextVersion += 1;
  resetAppStats();
  selectedAgentID = String(value || "");
  listSelectionID = "";
  document.querySelector("#app-search").value = "";
  syncSearchClear();
  document.querySelector("#app-filter").value = "all";
  syncLocation();
  closeCreate();
  try {
    if (primarySection === "resources") {
      resourcesView.activate();
      void renderWorkspace().catch(() => {});
    } else if (primarySection === "automation" || view === "backup-center") {
      await loadBackupCenter();
      await loadAutomationSchedules();
      if (backupCenterTab === "notifications" && typeof loadNotificationChannels === "function") {
        await loadNotificationChannels();
      }
      void renderWorkspace().then(() => syncDeployToggleVisibility()).catch(() => {});
    } else if (primarySection === "activity") {
      await activityView.refresh();
      void renderWorkspace().catch(() => {});
    } else {
      await renderWorkspace();
    }
  } catch (error) {
    showStatus(error.message, true);
  }
};

const selectAgent = async (value) => {
  agentPicker.setValue(value);
  await agentPicker.onChange(value);
};

const refreshWorkspace = async ({ forceRefresh = true } = {}) => {
  if (busy) return;
  if (primarySection === "resources") {
    await resourcesView.refresh(forceRefresh);
    return;
  }
  if (primarySection === "automation" || view === "backup-center") {
    await loadBackupCenter();
    await loadAutomationSchedules();
    if (backupCenterTab === "notifications" && typeof loadNotificationChannels === "function") {
      await loadNotificationChannels();
    }
    return;
  }
  if (primarySection === "activity") {
    await activityView.refresh();
    return;
  }
  if (!(await confirmLeaveEditor())) return;
  composeFilledFor = "";
  const snapshot = contextSnapshot();
  try {
    pendingForceRefresh = forceRefresh;
    await renderWorkspace();
  } catch (error) {
    if (isAbortError(error) || !contextCurrent(snapshot)) return;
    showStatus(error.message, true);
  }
};

document.querySelector("#workspace-refresh")?.addEventListener("click", () => refreshWorkspace({ forceRefresh: true }));
if (workspaceStaleRetry) workspaceStaleRetry.addEventListener("click", () => refreshWorkspace({ forceRefresh: true }));

if (deployToggle) {
  deployToggle.addEventListener("click", () => {
    if (!selectedAgentID) {
      showStatus("请先选择一台节点。", true);
      return;
    }
    if (isFleetMode()) {
      if (!readyAgents().length) {
        showStatus("当前没有在线且 Docker 已就绪的节点，不能部署。", true);
        return;
      }
      openCreate();
      return;
    }
    if (!agentOnline) {
      showStatus("该节点离线，不能部署。", true);
      return;
    }
    if (!engineReady) {
      showUnreadyGuide(lastEngine);
      showStatus("引擎未就绪，请先在该节点本机安装 Docker。", true);
      return;
    }
    openCreate();
  });
}

const diskCleanupStatusLabel = (status) => {
  switch (String(status || "").trim()) {
    case "success":
      return "完成";
    case "partial":
      return "部分成功";
    case "failed":
      return "失败";
    case "skipped":
      return "未执行";
    default:
      return String(status || "").trim();
  }
};

const diskCleanupFailureKindLabel = (kind) => {
  switch (String(kind || "").trim()) {
    case "docker-unavailable":
      return "无法连接目标节点的 Docker，请确认 Docker 已启动后重试";
    case "readonly-stats":
      return "读取节点磁盘占用失败，请稍后重试";
    default:
      return "";
  }
};

const diskCleanupPreviewFailed = (cleanup) => {
  if (!cleanup) return false;
  const kind = String(cleanup.failure_kind || "").trim();
  return cleanup.status === "failed" || kind === "docker-unavailable" || kind === "readonly-stats";
};

const formatDiskCleanupPreviewFailure = (cleanup) => {
  const kind = diskCleanupFailureKindLabel(cleanup && cleanup.failure_kind);
  const detail = String((cleanup && (cleanup.images || cleanup.builder_cache)) || "").trim();
  if (kind && detail && detail !== kind) return `${kind}\n${detail}`;
  return kind || "读取节点磁盘占用失败，请稍后重试";
};

const summarizeCleanupDetail = (text) => {
  const raw = String(text || "").trim();
  if (!raw) return "";
  if (!/sha256:|untagged:|deleted:|deprecated|deleted images|flag --/i.test(raw)) return raw;
  const untagged = (raw.match(/^\s*untagged:/gim) || []).length;
  const reclaimed = raw.match(/total reclaimed space:\s*(\S+)/i)?.[1] || raw.match(/total:\s*(\S+)/i)?.[1] || "";
  const zero = !reclaimed || /^0(b|ib)?$/i.test(reclaimed);
  const parts = [];
  if (untagged) parts.push(`已清理 ${untagged} 个闲置镜像`);
  if (reclaimed && !zero) parts.push(`回收 ${reclaimed}`);
  else if (reclaimed && untagged) parts.push(`回收 ${reclaimed}`);
  else if (!untagged) parts.push("没有可回收空间");
  return parts.join("，");
};

const formatDiskCleanupBody = (cleanup) => {
  if (diskCleanupPreviewFailed(cleanup)) {
    return formatDiskCleanupPreviewFailure(cleanup);
  }
  const policy = "以下为估算值。只会删除无标签且未被容器使用的闲置镜像；构建缓存会留下至少 2GB；数据卷不受影响。";
  if (!cleanup || cleanup.empty) {
    return `${policy}\n\n没有可清理的闲置镜像或构建缓存。关闭不会更改节点。`;
  }
  const chunks = [];
  const images = summarizeCleanupDetail(cleanup.images);
  const cache = summarizeCleanupDetail(cleanup.builder_cache);
  if (images) chunks.push(`镜像（估算值）\n${images}`);
  if (cache) chunks.push(`构建缓存（估算值）\n${cache}`);
  const lead = `${policy} 取消不会更改节点。`;
  return chunks.length ? `${lead}\n\n${chunks.join("\n\n")}` : lead;
};

const formatDiskCleanupResult = (cleanup) => {
  if (!cleanup) return "未返回磁盘清理结果，请刷新检查节点状态。";
  if (cleanup.unchanged) return "已取消，未清理节点磁盘。";
  const overall = diskCleanupStatusLabel(cleanup.status) || "未知";
  const imageState = diskCleanupStatusLabel(cleanup.images_status) || "未知";
  const builderState = diskCleanupStatusLabel(cleanup.builder_cache_status) || "未知";
  const imageDetail = summarizeCleanupDetail(cleanup.images);
  const builderDetail = summarizeCleanupDetail(cleanup.builder_cache);
  const lines = [];
  if (cleanup.empty) lines.push("没有可清理项。");
  else if (overall === "完成") lines.push("清理完成。");
  else lines.push(`清理${overall}。`);
  lines.push(imageDetail ? `镜像：${imageState}。${imageDetail}` : `镜像：${imageState}`);
  lines.push(builderDetail ? `构建缓存：${builderState}。${builderDetail}` : `构建缓存：${builderState}`);
  if (cleanup.status === "partial") {
    const failed = [];
    const completed = [];
    if (cleanup.images_status === "failed") failed.push("镜像");
    else if (cleanup.images_status === "success") completed.push("镜像");
    if (cleanup.builder_cache_status === "failed") failed.push("构建缓存");
    else if (cleanup.builder_cache_status === "success") completed.push("构建缓存");
    if (failed.length) {
      const other = completed.length ? `${completed.join("、")}已完成。` : "另一步未完成。";
      lines.push(`失败阶段：${failed.join("、")}。${other}`);
    }
  }
  return lines.join("\n");
};

const renderDiskCleanupMetrics = (cleanup) => {
  if (!diskCleanupMetrics) return;
  diskCleanupMetrics.replaceChildren();
  const usage = cleanup && cleanup.usage ? cleanup.usage : null;
  const imagesInfo = usage && usage.images ? usage.images : null;
  const cacheInfo = usage && usage.build_cache ? usage.build_cache : null;
  const containersInfo = usage && usage.containers ? usage.containers : null;
  const volumesInfo = usage && usage.local_volumes ? usage.local_volumes : null;

  const cards = [
    {
      category: "images",
      label: "镜像",
      tone: "primary",
      value: imagesInfo ? (imagesInfo.size || "0B") : (summarizeCleanupDetail(cleanup?.images) || (cleanup?.empty ? "0B" : "估算中")),
      hint: imagesInfo
        ? `共 ${imagesInfo.total || 0} 个（活跃 ${imagesInfo.active || 0}）· 可回收 ${imagesInfo.reclaimable || "0B"}`
        : "仅清理无标签且未使用的闲置镜像",
    },
    {
      category: "build_cache",
      label: "构建缓存",
      tone: "warning",
      value: cacheInfo ? (cacheInfo.size || "0B") : (summarizeCleanupDetail(cleanup?.builder_cache) || (cleanup?.empty ? "0B" : "估算中")),
      hint: cacheInfo
        ? `共 ${cacheInfo.total || 0} 项（活跃 ${cacheInfo.active || 0}）· 可回收 ${cacheInfo.reclaimable || "0B"}`
        : "保留至少 2GB 缓存后清理其余部分",
    },
    {
      category: "containers",
      label: "容器",
      tone: "",
      value: containersInfo ? (containersInfo.size || "0B") : "仅展示",
      hint: containersInfo
        ? `共 ${containersInfo.total || 0} 个（运行 ${containersInfo.active || 0}）· 仅展示不删除`
        : "仅展示占用，不自动删除容器",
    },
    {
      category: "local_volumes",
      label: "本地卷",
      tone: "",
      value: volumesInfo ? (volumesInfo.size || "0B") : "仅展示",
      hint: volumesInfo
        ? `共 ${volumesInfo.total || 0} 个（使用中 ${volumesInfo.active || 0}）· 仅展示不删除`
        : "数据卷不受影响，不自动删除",
    },
  ];
  cards.forEach((item) => {
    const card = document.createElement("div");
    card.className = "ui-metric";
    card.dataset.category = item.category;
    if (item.tone) card.dataset.tone = item.tone;
    const lbl = document.createElement("span");
    lbl.className = "ui-metric__label";
    lbl.textContent = item.label;
    const val = document.createElement("span");
    val.className = "ui-metric__value";
    val.textContent = item.value;
    const hint = document.createElement("span");
    hint.className = "ui-metric__hint";
    hint.textContent = item.hint;
    card.append(lbl, val, hint);
    diskCleanupMetrics.append(card);
  });
  diskCleanupMetrics.hidden = false;
};

const renderDiskCleanupResult = (cleanup, state) => {
  if (!diskCleanupResult) return;
  diskCleanupResult.replaceChildren();
  diskCleanupResult.dataset.state = state || "succeeded";
  const head = document.createElement("div");
  head.className = "disk-cleanup-result__head";
  const title = document.createElement("h4");
  title.className = "disk-cleanup-result__title";
  const overall = diskCleanupStatusLabel(cleanup.status) || "未知";
  title.textContent = cleanup.unchanged
    ? "已取消，未清理节点磁盘"
    : cleanup.empty
      ? "没有可清理项"
      : overall === "完成"
        ? "磁盘清理完成"
        : `磁盘清理${overall}`;
  const overallBadge = document.createElement("span");
  overallBadge.className = "service-runtime-badge ui-badge";
  overallBadge.dataset.tone = state === "succeeded" ? "success" : state === "partial" ? "warning" : state === "cancelled" ? "muted" : "danger";
  overallBadge.textContent = overall;
  head.append(title, overallBadge);
  diskCleanupResult.append(head);

  const rows = document.createElement("div");
  rows.className = "disk-cleanup-result__rows";
  const appendRow = (name, rawStatus, rawDetail) => {
    const row = document.createElement("div");
    row.className = "disk-cleanup-result__row";
    const left = document.createElement("div");
    const strong = document.createElement("strong");
    strong.textContent = name;
    left.append(strong);
    const detailText = summarizeCleanupDetail(rawDetail);
    if (detailText) {
      const p = document.createElement("p");
      p.className = "disk-cleanup-result__detail";
      p.textContent = detailText;
      left.append(p);
    }
    const badge = document.createElement("span");
    badge.className = "service-runtime-badge ui-badge";
    badge.dataset.tone = rawStatus === "success" ? "success" : rawStatus === "failed" ? "danger" : "muted";
    badge.textContent = diskCleanupStatusLabel(rawStatus) || "未知";
    row.append(left, badge);
    rows.append(row);
  };
  appendRow("镜像", cleanup.images_status, cleanup.images);
  appendRow("构建缓存", cleanup.builder_cache_status, cleanup.builder_cache);
  diskCleanupResult.append(rows);

  const beforeUsage = cleanup.before_usage || null;
  const afterUsage = cleanup.after_usage || null;
  const delta = cleanup.usage_delta || null;
  if ((beforeUsage && afterUsage) || (delta && (delta.total_reclaimed_text || delta.total_reclaimed_bytes > 0))) {
    const compare = document.createElement("div");
    compare.className = "disk-cleanup-compare";
    const compareHead = document.createElement("div");
    compareHead.className = "disk-cleanup-compare__head";
    const compareTitle = document.createElement("strong");
    compareTitle.textContent = "清理前后空间对比";
    compareHead.append(compareTitle);
    const totalText = delta?.total_reclaimed_text
      || (delta?.total_reclaimed_bytes > 0 ? formatFileSize(delta.total_reclaimed_bytes) : "");
    if (totalText) {
      const totalBadge = document.createElement("span");
      totalBadge.className = "ui-badge ui-badge--success";
      totalBadge.textContent = `实际释放 ${totalText}`;
      compareHead.append(totalBadge);
    }
    compare.append(compareHead);

    if (beforeUsage && afterUsage) {
      const cats = [
        { label: "镜像", before: beforeUsage.images, after: afterUsage.images, freed: delta?.images_bytes || 0 },
        { label: "构建缓存", before: beforeUsage.build_cache, after: afterUsage.build_cache, freed: delta?.build_cache_bytes || 0 },
        { label: "容器", before: beforeUsage.containers, after: afterUsage.containers, freed: delta?.containers_bytes || 0 },
        { label: "本地卷", before: beforeUsage.local_volumes, after: afterUsage.local_volumes, freed: delta?.local_volumes_bytes || 0 },
      ];
      const grid = document.createElement("div");
      grid.className = "disk-cleanup-compare__grid";
      cats.forEach(({ label, before, after, freed }) => {
        const card = document.createElement("div");
        card.className = "disk-cleanup-compare__item";
        const k = document.createElement("span");
        k.className = "disk-cleanup-compare__label";
        k.textContent = label;
        const bText = before ? (before.size || formatFileSize(before.size_bytes || 0)) : "—";
        const aText = after ? (after.size || formatFileSize(after.size_bytes || 0)) : "—";
        const v = document.createElement("strong");
        v.className = "disk-cleanup-compare__val";
        v.textContent = `${bText} → ${aText}`;
        card.append(k, v);
        if (freed > 0) {
          const f = document.createElement("span");
          f.className = "disk-cleanup-compare__freed";
          f.textContent = `-${formatFileSize(freed)}`;
          card.append(f);
        }
        grid.append(card);
      });
      compare.append(grid);
    }
    diskCleanupResult.append(compare);
  }

  if (cleanup.status === "partial") {
    const failed = [];
    const completed = [];
    if (cleanup.images_status === "failed") failed.push("镜像");
    else if (cleanup.images_status === "success") completed.push("镜像");
    if (cleanup.builder_cache_status === "failed") failed.push("构建缓存");
    else if (cleanup.builder_cache_status === "success") completed.push("构建缓存");
    if (failed.length) {
      const note = document.createElement("p");
      note.className = "disk-cleanup-result__note";
      const other = completed.length ? `${completed.join("、")}已完成。` : "另一步未完成。";
      note.textContent = `失败阶段：${failed.join("、")}。${other}`;
      diskCleanupResult.append(note);
    }
  }
  diskCleanupResult.hidden = false;
};

const closeDiskCleanupDialog = () => {
  if (diskCleanupState.running) return;
  diskCleanupState.seq += 1;
  diskCleanupState.preview = null;
  diskCleanupState.loading = false;
  if (diskCleanupDialog) {
    if (diskCleanupDialog.open) diskCleanupDialog.close("cancel");
    diskCleanupDialog.hidden = true;
  }
};

const loadDiskCleanupPreview = async (agentID) => {
  const targetID = String(agentID || "").trim();
  const seq = ++diskCleanupState.seq;
  diskCleanupState.agentID = targetID;
  diskCleanupState.preview = null;
  diskCleanupState.loading = true;
  const targetName = agentDisplayName(agentByID(targetID)) || targetID || "未选择节点";
  if (diskCleanupContext) diskCleanupContext.textContent = `目标节点：${targetName}`;
  if (diskCleanupLoading) diskCleanupLoading.hidden = false;
  if (diskCleanupError) { diskCleanupError.hidden = true; diskCleanupError.textContent = ""; }
  if (diskCleanupMetrics) diskCleanupMetrics.hidden = true;
  if (diskCleanupScope) diskCleanupScope.hidden = true;
  if (diskCleanupEmpty) diskCleanupEmpty.hidden = true;
  if (diskCleanupResult) diskCleanupResult.hidden = true;
  if (diskCleanupConfirm) { diskCleanupConfirm.hidden = true; diskCleanupConfirm.disabled = true; }
  if (diskCleanupCancel) diskCleanupCancel.textContent = "取消";
  if (diskCleanupRefresh) diskCleanupRefresh.disabled = true;

  if (!targetID) {
    diskCleanupState.loading = false;
    if (diskCleanupLoading) diskCleanupLoading.hidden = true;
    if (diskCleanupError) {
      diskCleanupError.textContent = "当前没有在线且 Docker 已就绪的目标节点。";
      diskCleanupError.hidden = false;
    }
    return;
  }
  try {
    const payload = await panelJSON(`api/disk-cleanup?agent_id=${encodeURIComponent(targetID)}`);
    if (seq !== diskCleanupState.seq) return;
    const previewed = payload.cleanup;
    if (!previewed) throw new Error("未获得磁盘清理预览，请重试。");
    if (diskCleanupPreviewFailed(previewed)) throw new Error(formatDiskCleanupPreviewFailure(previewed));
    diskCleanupState.preview = previewed;
    renderDiskCleanupMetrics(previewed);
    if (diskCleanupScope) diskCleanupScope.hidden = false;
    const empty = previewed.empty === true;
    if (diskCleanupEmpty) diskCleanupEmpty.hidden = !empty;
    if (diskCleanupConfirm) {
      diskCleanupConfirm.hidden = empty;
      diskCleanupConfirm.disabled = empty;
    }
    if (diskCleanupCancel) diskCleanupCancel.textContent = empty ? "知道了" : "取消";
  } catch (error) {
    if (seq !== diskCleanupState.seq) return;
    if (diskCleanupError) {
      diskCleanupError.textContent = error.message || "读取节点磁盘占用失败，请稍后重试";
      diskCleanupError.hidden = false;
    }
    if (diskCleanupConfirm) {
      diskCleanupConfirm.hidden = true;
      diskCleanupConfirm.disabled = true;
    }
    if (diskCleanupCancel) diskCleanupCancel.textContent = "关闭";
  } finally {
    if (seq === diskCleanupState.seq) {
      diskCleanupState.loading = false;
      if (diskCleanupLoading) diskCleanupLoading.hidden = true;
      if (diskCleanupRefresh) diskCleanupRefresh.disabled = false;
    }
  }
};

const applyDiskCleanup = async () => {
  if (diskCleanupState.running || diskCleanupState.loading) return;
  const previewed = diskCleanupState.preview;
  const agentID = diskCleanupState.agentID;
  const empty = !previewed || previewed.empty === true;
  if (!agentID || empty || diskCleanupPreviewFailed(previewed)) return;
  const target = agentDisplayName(agentByID(agentID)) || agentID;
  diskCleanupState.running = true;
  setScopeBusy("disk-cleanup", diskCleanupDialog, true, `正在清理节点 ${target}…`);
  if (diskCleanupConfirm) diskCleanupConfirm.disabled = true;
  if (diskCleanupCancel) diskCleanupCancel.disabled = true;
  if (diskCleanupClose) diskCleanupClose.disabled = true;
  if (diskCleanupRefresh) diskCleanupRefresh.disabled = true;
  if (diskCleanupAgent) diskCleanupAgent.disabled = true;
  if (diskCleanupError) { diskCleanupError.hidden = true; diskCleanupError.textContent = ""; }
  try {
    const result = await sendPluginJSON("api/disk-cleanup", { agent_id: agentID, confirm: true });
    const cleanup = result.cleanup;
    if (!cleanup || !["success", "partial", "failed"].includes(cleanup.status)) {
      throw new Error("未获得可确认的清理结果，请刷新检查节点状态。");
    }
    const steps = [cleanup.images_status, cleanup.builder_cache_status];
    const allDone = steps.every((step) => step === "success" || step === "skipped");
    const state = cleanup.unchanged ? "cancelled" : cleanup.status === "partial" ? "partial" : cleanup.status === "success" && allDone ? "succeeded" : "failed";
    renderDiskCleanupResult(cleanup, state);
    if (diskCleanupConfirm) diskCleanupConfirm.hidden = true;
    if (diskCleanupCancel) diskCleanupCancel.textContent = "关闭";
    showStatus(`节点 ${target}\n${formatDiskCleanupResult(cleanup)}`, state === "partial" || state === "failed", state);
  } catch (error) {
    if (diskCleanupError) {
      diskCleanupError.textContent = error.message || "磁盘清理失败，请重试。";
      diskCleanupError.hidden = false;
    }
    if (diskCleanupConfirm && diskCleanupState.preview && !diskCleanupState.preview.empty && !diskCleanupPreviewFailed(diskCleanupState.preview)) {
      diskCleanupConfirm.hidden = false;
      diskCleanupConfirm.disabled = false;
    }
    showStatus(error.message, true);
  } finally {
    diskCleanupState.running = false;
    setScopeBusy("disk-cleanup", diskCleanupDialog, false);
    if (diskCleanupCancel) diskCleanupCancel.disabled = false;
    if (diskCleanupClose) diskCleanupClose.disabled = false;
    if (diskCleanupRefresh) diskCleanupRefresh.disabled = false;
    if (diskCleanupAgent) diskCleanupAgent.disabled = false;
  }
};

const runDiskCleanup = async (preferredAgentID = "") => {
  if (busy || !selectedAgentID || !diskCleanupDialog || diskCleanupDialog.open) return;
  let targetAgentID = selectedAgentID;
  if (isFleetMode()) {
    const ready = readyAgents();
    if (!ready.length) {
      showStatus("当前没有在线且 Docker 已就绪的节点，无法清理磁盘。", true);
      return;
    }
    const preferred = (preferredAgentID && ready.some((a) => a.id === preferredAgentID))
      ? preferredAgentID
      : (fleetNodeFilter !== "all" ? fleetNodeFilter : "");
    targetAgentID = populateReadyAgentSelect(diskCleanupAgent, preferred);
    if (diskCleanupAgentWrap) diskCleanupAgentWrap.hidden = false;
  } else {
    if (preferredAgentID && preferredAgentID !== selectedAgentID) {
      const prefAgent = agentByID(preferredAgentID);
      if (prefAgent && isAgentOnline(prefAgent)) {
        targetAgentID = preferredAgentID;
      }
    }
    if (targetAgentID === selectedAgentID && (!agentOnline || !engineReady)) {
      showStatus("当前节点无法清理磁盘，请检查节点状态。", true);
      return;
    }
    if (diskCleanupAgentWrap) diskCleanupAgentWrap.hidden = true;
  }
  diskCleanupDialog.hidden = false;
  openDialog(diskCleanupDialog, diskCleanupCancel || diskCleanupClose);
  await loadDiskCleanupPreview(targetAgentID);
};

if (diskCleanupAgent) {
  diskCleanupAgent.addEventListener("change", () => {
    if (!diskCleanupState.running && diskCleanupDialog?.open) {
      loadDiskCleanupPreview(diskCleanupAgent.value);
    }
  });
}
if (diskCleanupRefresh) {
  diskCleanupRefresh.addEventListener("click", () => {
    if (!diskCleanupState.running && diskCleanupState.agentID) {
      loadDiskCleanupPreview(diskCleanupState.agentID);
    }
  });
}
if (diskCleanupConfirm) diskCleanupConfirm.addEventListener("click", () => applyDiskCleanup());
if (diskCleanupCancel) {
  diskCleanupCancel.addEventListener("click", () => {
    if (diskCleanupState.running) return;
    const hadResult = diskCleanupResult && !diskCleanupResult.hidden;
    closeDiskCleanupDialog();
    if (!hadResult) showStatus("已取消，未清理节点磁盘。", false, "cancelled");
  });
}
if (diskCleanupClose) {
  diskCleanupClose.addEventListener("click", () => {
    if (diskCleanupState.running) return;
    const hadResult = diskCleanupResult && !diskCleanupResult.hidden;
    closeDiskCleanupDialog();
    if (!hadResult) showStatus("已取消，未清理节点磁盘。", false, "cancelled");
  });
}
if (diskCleanupDialog) {
  diskCleanupDialog.addEventListener("cancel", (event) => {
    event.preventDefault();
    if (diskCleanupState.running) return;
    const hadResult = diskCleanupResult && !diskCleanupResult.hidden;
    closeDiskCleanupDialog();
    if (!hadResult) showStatus("已取消，未清理节点磁盘。", false, "cancelled");
  });
}

if (diskCleanup) {
  diskCleanup.addEventListener("click", () => {
    runDiskCleanup();
  });
}

const requestCloseCreate = async () => {
  if (busy || !(await confirmDiscardDrafts(["create"]))) return;
  closeCreate();
  deployToggle?.focus();
};
if (createCancel) createCancel.addEventListener("click", requestCloseCreate);
if (createBack) createBack.addEventListener("click", requestCloseCreate);
if (createPanel) {
  createPanel.addEventListener("cancel", (event) => {
    event.preventDefault();
    requestCloseCreate();
  });
}

const templateRoot = createTemplates || createPanel;
if (templateRoot) {
  templateRoot.addEventListener("click", (event) => {
    const button = event.target instanceof HTMLElement ? event.target.closest("[data-template]") : null;
    if (!button) return;
    applyCreateTemplate(button.dataset.template);
  });
}

if (detailBack) {
  detailBack.addEventListener("click", () => {
    leaveDetail();
  });
}

[
  ["start", detailStart],
  ["stop", detailStop],
  ["restart", detailRestart],
].forEach(([id, button]) => {
  if (!button) return;
  button.addEventListener("click", (event) => {
    event.preventDefault();
    event.stopPropagation();
    if (!detailApp || busy) return;
    const action = (Array.isArray(detailApp.actions) ? detailApp.actions : []).find((item) => item.id === id);
    if (action) runAppAction(detailApp, action);
  });
});

if (detailNav) {
  detailNav.querySelectorAll("[data-section]").forEach((button) => {
    button.addEventListener("click", () => {
      if (view !== "detail") return;
      setDetailSection(button.dataset.section);
    });
  });
}

if (logsRefresh) {
  logsRefresh.dataset.action = "logs";
  logsRefresh.addEventListener("click", () => {
    if (view === "detail" && detailSection === "logs") fetchLogs();
  });
}

if (logsPause) {
  logsPause.addEventListener("click", () => {
    if (view !== "detail" || detailSection !== "logs") return;
    logsPaused = !logsPaused;
    logsPause.textContent = logsPaused ? "继续" : "暂停";
    logsPause.setAttribute("aria-pressed", logsPaused ? "true" : "false");
    if (logsPaused) {
      stopLogPolling();
      setLogsState(logsLoaded ? "已暂停，显示上次快照" : "已暂停，尚未获得快照", logsView?.dataset.error === "true");
    } else {
      startLogPolling();
    }
  });
}

if (logsFollow) {
  syncLogsFollow();
  logsFollow.addEventListener("click", () => {
    if (view !== "detail" || detailSection !== "logs") return;
    // The resulting scroll is ours, not the reader's.
    logsScrollingByReader = false;
    logsFollowing = !logsFollowing;
    syncLogsFollow();
    if (logsFollowing) scrollLogsToEnd({ smooth: true });
    setLogsState(logsFollowing ? "正在跟随最新日志" : "已暂停跟随，滚动到底部可恢复", false);
  });
}

let logsUserScrollTimer = null;
const markLogsUserScroll = () => {
  logsScrollingByReader = true;
  clearTimeout(logsUserScrollTimer);
  logsUserScrollTimer = setTimeout(() => { logsScrollingByReader = false; }, 600);
};
if (logsShell) {
  logsShell.addEventListener("wheel", markLogsUserScroll, { passive: true });
  logsShell.addEventListener("touchmove", markLogsUserScroll, { passive: true });
  logsShell.addEventListener("pointerdown", markLogsUserScroll);
  logsShell.addEventListener("keydown", (event) => {
    if (["PageUp", "PageDown", "Home", "End", "ArrowUp", "ArrowDown"].includes(event.key)) markLogsUserScroll();
  });
  logsShell.addEventListener("scroll", () => {
    if (view !== "detail" || detailSection !== "logs") return;
    // A new snapshot also moves the scroll position; only a reader gesture is
    // allowed to pause or resume following.
    if (!logsScrollingByReader) return;
    const nearEnd = logsShell.scrollHeight - logsShell.scrollTop - logsShell.clientHeight <= 48;
    if (nearEnd === logsFollowing) return;
    logsFollowing = nearEnd;
    syncLogsFollow();
  });
}

if (logsCopy) {
  logsCopy.addEventListener("click", async () => {
    const text = logsSnapshotText();
    if (!text) {
      showStatus("当前没有可复制的日志。", true);
      return;
    }
    try {
      await copyText(text);
    } catch (error) {
      showStatus(error.message, true);
    }
  });
}

if (logsCopyFull) {
  logsCopyFull.addEventListener("click", async () => {
    const text = logsFullPlainText();
    if (!text) {
      showStatus("当前没有可复制的完整日志。", true);
      return;
    }
    try {
      await copyText(text);
    } catch (error) {
      showStatus(error.message, true);
    }
  });
}

if (logsDownload) {
  logsDownload.addEventListener("click", () => {
    const text = logsSnapshotText();
    if (!text) {
      showStatus("当前没有可下载的日志。", true);
      return;
    }
    const filtered = logsFilterActive();
    downloadTextFile(logsFileName(filtered), text);
    showStatus(filtered ? "已下载当前筛选后的日志快照。" : "已下载当前日志快照。", false);
  });
}

if (logsDownloadFull) {
  logsDownloadFull.addEventListener("click", () => {
    const text = logsFullPlainText();
    if (!text) {
      showStatus("当前没有可下载的完整日志。", true);
      return;
    }
    downloadTextFile(logsFileName(false), text);
    showStatus("已下载完整日志快照。", false);
  });
}

if (logsWrapBtn) {
  syncLogsWrap();
  logsWrapBtn.addEventListener("click", () => {
    logsWrap = !logsWrap;
    syncLogsWrap();
    if (typeof saveLogPrefs === "function") saveLogPrefs();
  });
}

if (logsFullscreenBtn) {
  logsFullscreenBtn.addEventListener("click", () => {
    if (view !== "detail" || detailSection !== "logs") return;
    setLogsFullscreen(!logsFullscreen);
  });
}

if (logsSearchInput) {
  logsSearchInput.addEventListener("input", () => {
    logsSearchQuery = logsSearchInput.value || "";
    logsActiveMatchIndex = -1;
    paintLogsView();
  });
  logsSearchInput.addEventListener("keydown", (event) => {
    if (event.key === "Enter" && !event.isComposing) {
      event.preventDefault();
      jumpLogsMatch(event.shiftKey ? -1 : 1);
    }
  });
}

if (logsRegexBtn) {
  logsRegexBtn.addEventListener("click", () => {
    logsSearchRegex = !logsSearchRegex;
    logsActiveMatchIndex = -1;
    paintLogsView();
  });
}

if (logsMatchPrev) {
  logsMatchPrev.addEventListener("click", () => { jumpLogsMatch(-1); });
}

if (logsMatchNext) {
  logsMatchNext.addEventListener("click", () => { jumpLogsMatch(1); });
}

if (logsMatchesOnlyBtn) {
  logsMatchesOnlyBtn.addEventListener("click", () => {
    logsMatchesOnly = !logsMatchesOnly;
    logsActiveMatchIndex = -1;
    paintLogsView();
  });
}

if (logsLevelFilterNode) {
  logsLevelFilterNode.addEventListener("click", (event) => {
    const btn = event.target instanceof HTMLElement ? event.target.closest("[data-logs-level]") : null;
    if (!btn) return;
    logsLevelFilter = btn.dataset.logsLevel || "all";
    logsActiveMatchIndex = -1;
    paintLogsView();
  });
}

if (logsFilterClear) {
  logsFilterClear.addEventListener("click", () => {
    resetLogsFilters();
    paintLogsView();
    logsSearchInput.focus();
  });
}

if (logsService) {
  logsService.addEventListener("change", () => {
    if (view === "detail" && detailSection === "logs") startLogPolling();
  });
}

document.addEventListener("visibilitychange", () => {
  if (document.visibilityState === "hidden") {
    stopLogPolling();
    return;
  }
  if (view === "detail" && detailSection === "logs" && !logsPaused) startLogPolling();
});

if (copyScript) {
  copyScript.addEventListener("click", async () => {
    try {
      await copyText(engineScript ? engineScript.textContent : "");
    } catch (error) {
      showStatus(error.message, true);
    }
  });
}

if (copyDaemon) {
  copyDaemon.addEventListener("click", async () => {
    try {
      await copyText(daemonNode ? daemonNode.textContent : "");
    } catch (error) {
      showStatus(error.message, true);
    }
  });
}

const showFormFeedback = (form, message, state = "failed") => {
  const node = form.querySelector("[data-form-feedback]");
  node.textContent = message;
  node.hidden = !message;
  node.dataset.state = state;
  node.setAttribute("role", state === "failed" ? "alert" : "status");
};
// Field-level validation feedback: the kit error text renders next to the
// control that failed, and the control points at it through aria-describedby.
// Unknown submission failures keep the form-level alert.
const fieldErrorMessage = (field) => field.name === "id"
  ? (field.validity.valueMissing ? "请填写应用 ID。" : "应用 ID 需为 1–64 位小写字母或数字，连字符只能用于中间。")
  : "请填写 Compose YAML。";
const fieldErrorID = (form, field) => `field-error-${form.id || "form"}-${field.name}`;
const clearFieldFeedback = (field) => {
  const form = field.form;
  if (!form) return;
  const id = fieldErrorID(form, field);
  document.getElementById(id)?.remove();
  field.removeAttribute("aria-invalid");
  if (field.getAttribute("aria-describedby") === id) {
    if (field === idInput) field.setAttribute("aria-describedby", "create-id-hint");
    else field.removeAttribute("aria-describedby");
  }
};
const clearFormFieldFeedback = (form) => {
  if (!form) return;
  form.querySelectorAll('[aria-describedby^="field-error-"]').forEach(clearFieldFeedback);
};
const showFieldFeedback = (field, message) => {
  const form = field.form;
  if (!form) return;
  const id = fieldErrorID(form, field);
  let error = document.getElementById(id);
  if (!error) {
    error = document.createElement("p");
    error.id = id;
    error.className = "ui-error-text";
    error.setAttribute("role", "alert");
    const container = field.closest(".ui-field, .code-field");
    if (container) container.insertAdjacentElement("afterend", error);
    else field.insertAdjacentElement("afterend", error);
  }
  error.textContent = message;
  field.setAttribute("aria-invalid", "true");
  field.setAttribute("aria-describedby", id);
};
