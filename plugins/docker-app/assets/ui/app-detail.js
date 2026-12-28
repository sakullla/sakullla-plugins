// docker-app lifecycle actions, rollback diff, update dialog, app cards, detail overview & HTTP ingress.
const actionButton = (action, className, label) => {
  const button = document.createElement("button");
  button.type = "button";
  button.className = className;
  button.dataset.action = action.id;
  button.textContent = label;
  return button;
};

const runAppAction = async (app, action) => {
  if (isAppBusyLocal(app?.id)) return;
  const trigger = document.activeElement;
  if (action.id === "configure") { await showDetail(app.id, "compose"); return; }
  if (action.id === "logs") { await showDetail(app.id, "logs"); return; }
  const policy = action.id === "service-policy";
  if (!policy && !(app.actions || []).some((item) => item.id === action.id)) return;
  if (policy && !serviceImages(app).some((service) => service.name === action.service)) return;
  if (["update", "rollback", "delete"].includes(action.id) && !(await confirmLeaveEditor())) return;
  if (!isAppNodeReady(app)) {
    showStatus("目标节点离线或未就绪，写操作已禁用。", true);
    return;
  }
  const target = `节点 ${agentDisplayName(effectiveAgentFor(app)) || app.agent_id || ""} · 应用 ${app.id}`;
  setAppBusy(app.id, true);
  busyFocusTarget = trigger;
  try {
    if (action.id === "delete") {
      const rules = Array.isArray(app.rules) ? app.rules : [];
      const svcViews = serviceImages(app);
      const svcNames = svcViews.length
        ? svcViews.map((item) => item.name)
        : (Array.isArray(app.services) && app.services.length ? app.services.filter(Boolean) : [app.id]);
      const mounts = Array.isArray(app.mounts) && app.mounts.length
        ? app.mounts
        : parseComposeVolumes(app.compose).map((v) => ({
          source: v.source,
          target: v.target,
          kind: v.source.startsWith("./") || v.source.startsWith("../") ? "relative" : v.source.startsWith("/") ? "host" : "named",
        }));
      const relativeMounts = mounts.filter((m) => m.kind === "relative");
      const namedMounts = mounts.filter((m) => m.kind === "named");
      const impact = [
        {
          tone: "warning",
          label: "服务与容器",
          detail: `停止并移除 ${svcNames.length} 个服务（${svcNames.slice(0, 4).join("、")}${svcNames.length > 4 ? ` 等 ${svcNames.length} 个` : ""}）`,
        },
        rules.length
          ? {
            tone: "danger",
            label: "HTTP 入口",
            detail: `先删除宿主上的 ${rules.length} 条入口规则（${rules.map((rule) => rule.domain || rule.ref).join("、")}），删除后无法恢复`,
          }
          : {
            tone: "info",
            label: "HTTP 入口",
            detail: "无关联 HTTP 入口",
          },
        relativeMounts.length
          ? {
            tone: "danger",
            label: "工作区数据",
            detail: `删除应用工作区及 ${relativeMounts.length} 个相对挂载目录（${relativeMounts.slice(0, 3).map((m) => m.source).join("、")}），无法撤销`,
          }
          : {
            tone: "danger",
            label: "工作区数据",
            detail: "删除应用工作区与 Compose 编排文件，无法撤销",
          },
      ];
      if (namedMounts.length) {
        impact.push({
          tone: "info",
          label: "命名卷",
          detail: `保留 ${namedMounts.length} 个 Docker 命名卷（${namedMounts.slice(0, 3).map((m) => m.source).join("、")}），不会被自动清除`,
        });
      }
      const entries = rules.length ? `\n当前显示的入口：${rules.map((rule) => rule.domain || rule.ref).join("、")}` : "";
      const removeVolumes = Boolean(action.removeVolumes);
      if (!(await askConfirm({
        title: "删除应用",
        body: `${target}\n先删除宿主上的关联 HTTP 规则，再停止容器并删除应用工作区。规则清理失败会中止应用删除；规则删除后若应用删除失败，已删除的入口不会恢复。${entries}`,
        impact,
        requireToken: removeVolumes ? app.id : "",
        tokenLabel: removeVolumes ? `输入应用 ID「${app.id}」以确认删除持久化数据` : "",
        confirm: "删除", cancel: "取消", danger: true,
      }))) { showStatus("已取消，应用未更改。", false); return; }
      reportActionResult(await postAppAction(app, "delete", { confirm: app.id }), `${target}：已删除应用。`);
      return;
    }
    if (action.id === "rollback") {
      const rawCurrentCompose = String(app.compose || "").trim();
      const currentCompose = redactComposeText(rawCurrentCompose);
      let targetCompose = String(app.rollback_compose || "").trim();
      if (!targetCompose && rawCurrentCompose && app.rollback_image) {
        targetCompose = redactComposeText(rawCurrentCompose.replace(/^(\s*image:\s*)(.+)$/m, `$1${app.rollback_image}`));
      } else if (targetCompose) {
        targetCompose = redactComposeText(targetCompose);
      }
      let rollbackDiffNode = null;
      if (currentCompose && targetCompose) {
        const lines = computeLineDiff(currentCompose, targetCompose);
        rollbackDiffNode = lines.length
          ? buildDiffSectionNode("compose.yaml（回滚预览）", lines, { redactCompose: true })
          : buildDiffSectionNode("compose.yaml（回滚预览）", [], {
            note: app.rollback_image
              ? `Compose 文本一致，将回滚镜像摘要至 ${app.rollback_image}。`
              : "Compose 文本一致，将按服务端历史记录恢复上一镜像摘要。",
            badge: "摘要回滚",
          });
      } else {
        rollbackDiffNode = buildDiffSectionNode("compose.yaml（回滚预览）", [], {
          note: app.rollback_image
            ? `将回滚至历史镜像版本：${app.rollback_image}`
            : "将按服务端记录恢复至上一部署版本（未含完整 Compose 差异）。",
          badge: "版本回滚",
        });
      }
      if (!(await askConfirm({
        title: "回滚应用",
        body: `${target}\n当前镜像：${appVersion(app)}\n目标：${app.rollback_image ? `${app.rollback_image}（服务端记录的上一部署版本）` : "服务端记录的上一部署版本"}。将重新创建应用服务，期间可能短暂不可用。取消不会更改应用。`,
        diff: rollbackDiffNode,
        confirm: "回滚", cancel: "取消", danger: true,
      }))) { showStatus("已取消，应用未更改。", false); return; }
    }
    if (action.id === "update" || policy) {
      const payload = await askServiceUpdate(app, { service: action.service, policyOnly: policy });
      if (!payload) { showStatus("已取消，应用未更改。", false); return; }
      const result = await postAppActionWithRisk(app, "update", payload);
      reportActionResult(result, `${target}：${payload.services?.length ? "已更新所选服务。" : "已保存版本策略。"}`);
      return;
    }
    const messages = { start: "已启动应用。", stop: "已停止应用。", restart: "已重启应用。", rollback: "已回滚应用。" };
    reportActionResult(await postAppAction(app, action.id), `${target}：${messages[action.id] || "已执行操作。"}`);
  } catch (error) {
    // This is the plugin's existing public, server-authoritative deletion stage.
    const partial = error.message.startsWith("入口规则已按宿主结果删除") ||
      error.message.startsWith("Docker 操作已完成，但应用状态保存失败") ||
      error.message.startsWith("已更新部分服务");
    showStatus(`${target}：${error.message}`, true, partial ? "partial" : "failed");
  } finally {
    setAppBusy(app.id, false);
  }
};

const serviceImages = (app) => (Array.isArray(app.service_images) ? app.service_images.filter((item) => item && item.name) : []);

const askServiceUpdate = async (app, options = {}) => {
  const services = serviceImages(app).filter((service) => !options.service || service.name === options.service);
  if (!updateDialog || typeof updateDialog.showModal !== "function") {
    if (options.policyOnly) return Promise.resolve(null);
    const selected = services.filter((item) => item.update && item.default_tag).map((item) => ({ name: item.name, tag: item.default_tag }));
    if (!selected.length) return Promise.resolve(null);
    const lines = selected.map((item) => `${item.name} → ${item.tag}`).join("\n");
    return Promise.resolve(window.confirm(`确认更新 ${app.id}？\n${lines}\n取消不会改 compose。`) ? { services: selected } : null);
  }
  if (updateDialog.open) return Promise.resolve(null);
  if (dialogClosures.has(updateDialog)) await dialogClosures.get(updateDialog);
  const appBackupRepos = Array.isArray(app?.backup?.repositories) ? app.backup.repositories : [];
  const cachedBackupRepos = Array.isArray(backupCenterState.repositories) ? backupCenterState.repositories : [];
  if (!options.policyOnly && !appBackupRepos.length && !cachedBackupRepos.length) {
    try {
      const repoPayload = await panelJSON("api/backup/repositories");
      if (repoPayload?.backup_center) {
        backupCenterState = repoPayload.backup_center;
      } else if (Array.isArray(repoPayload?.repositories)) {
        backupCenterState = {
          ...backupCenterState,
          repositories: repoPayload.repositories,
          ...(repoPayload.default_repository_id !== undefined
            ? { default_repository_id: repoPayload.default_repository_id }
            : {}),
        };
      }
    } catch {
      // Best-effort hydration: keep update dialog usable when backup repositories fail to load.
    }
    if (updateDialog.open) return null;
  }
  updateDialog.dataset.mode = options.policyOnly ? "policy" : "update";
  document.querySelector("#update-title").textContent = options.policyOnly ? "版本策略" : "更新服务镜像";
  updateConfirm.textContent = options.policyOnly ? "保存策略" : "更新所选服务";
  const digestRefresh = services.some((item) => Array.isArray(item.candidates) && item.candidates.some((candidate) => candidate.digest));
  if (updateCopy) {
    const context = `${agentDisplayName(effectiveAgentFor(app)) || app.agent_id || ""} / ${app.id}`;
    updateCopy.textContent = options.policyOnly
      ? `${context} · 设置允许的版本范围和忽略项。保存策略不会更新运行镜像。`
      : `${context} · ${digestRefresh ? "同名 tag 有新的镜像内容。" : ""}选择要更新的服务和目标版本，确认后重新创建对应服务。`;
  }
  if (updateServices) {
    updateServices.replaceChildren();
    services.forEach((service) => {
      updateServices.append(renderUpdateServiceRow(service, options));
    });
    if (!services.length) {
      const empty = document.createElement("p");
      empty.className = "files-dialog-copy";
      empty.textContent = "没有可更新的服务镜像。";
      updateServices.append(empty);
    }
  }
  const updateBackupBox = document.querySelector("#update-backup-box");
  const updateBackupBefore = document.querySelector("#update-backup-before");
  const updateBackupRepo = document.querySelector("#update-backup-repo");
  const availRepos = appBackupRepos.length
    ? appBackupRepos
    : (Array.isArray(backupCenterState.repositories) ? backupCenterState.repositories : []);
  const defaultRepoID = app?.backup?.default_repository_id || backupCenterState.default_repository_id || "";
  if (updateBackupBox) {
    updateBackupBox.hidden = Boolean(options.policyOnly) || availRepos.length === 0;
    if (updateBackupBefore) updateBackupBefore.checked = false;
    if (updateBackupRepo) {
      updateBackupRepo.replaceChildren();
      availRepos.forEach((r) => {
        const opt = document.createElement("option");
        opt.value = r.id;
        opt.textContent = `${r.name || r.id} (${r.bucket})`;
        updateBackupRepo.append(opt);
      });
      if (defaultRepoID && availRepos.some((r) => r.id === defaultRepoID)) {
        updateBackupRepo.value = defaultRepoID;
      }
      updateBackupRepo.hidden = true;
    }
  }
  return new Promise((resolve) => {
    const onClose = () => {
      if (updateDialog.returnValue !== "ok") {
        resolve(null);
        return;
      }
      const payload = collectUpdatePayload();
      if (!payload || (!payload.services && !payload.ignore && !payload.locks)) {
        resolve(null);
        return;
      }
      resolve(payload);
    };
    updateDialog.addEventListener("close", onClose, { once: true });
    openDialog(updateDialog, updateDialog.querySelector('button[value="cancel"]'));
  });
};

const renderServiceLockSelect = (service) => {
  const options = Array.isArray(service.lock_options) ? service.lock_options : [];
  if (!options.length && !service.lock) return null;
  const lockLabel = document.createElement("label");
  lockLabel.className = "update-lock";
  lockLabel.append("锁定");
  const lock = document.createElement("select");
  lock.name = `lock-${service.name}`;
  const none = document.createElement("option");
  none.value = "";
  none.textContent = "未锁定";
  if (!service.lock) none.selected = true;
  lock.append(none);
  options.forEach((item) => {
    const option = document.createElement("option");
    option.value = item.constraint || "";
    option.textContent = item.label || item.id;
    if (service.lock && item.constraint === service.lock) option.selected = true;
    lock.append(option);
  });
  if (service.lock && !options.some((item) => item.constraint === service.lock)) {
    const custom = document.createElement("option");
    custom.value = service.lock;
    custom.textContent = service.lock;
    custom.selected = true;
    lock.append(custom);
  }
  lockLabel.append(lock);
  return lockLabel;
};

const persistedIgnoredTags = (service) => (Array.isArray(service.ignored) ? service.ignored.filter(Boolean) : []);

const serviceListingCopy = {
  pending: "正在列出仓库版本",
  failed: "暂时无法列出仓库版本",
  current: "已是该 tag 当前镜像",
};

const serviceImageStatus = (service) => {
  const candidates = Array.isArray(service.candidates) ? service.candidates : [];
  const versionState = String(service.version_state || "").trim();
  const latest = String(service.latest || "").trim();
  const version = String(service.version || "").trim();
  const digestCandidate = candidates.find((candidate) => candidate.digest);
  // The control plane resolves the release line of the repository, so a pinned
  // tag can say "up to date" and a moving tag can name the release it runs.
  if (versionState === "outdated") {
    return { state: "outdated", text: latest ? `可升级到 ${latest}` : "有可用新版本" };
  }
  // A published digest that the node does not run yet is the more actionable
  // fact, so it wins over the release the tag already points at.
  if (digestCandidate) return { state: "outdated", text: "镜像有新 digest" };
  if (versionState === "current") {
    return { state: "ready", text: version ? `已是最新 ${version}` : "已是最新版本" };
  }
  if (versionState === "floating") {
    if (version) return { state: "release", text: `当前 ${version}` };
    return { state: "release", text: "跟随浮动标签" };
  }
  if (service.update) {
    const tag = candidates.find((candidate) => candidate.tag)?.tag || "";
    return { state: "outdated", text: tag ? `可升级到 ${tag}` : "有允许候选" };
  }
  const message = String(service.message || "").trim();
  if (message) {
    const pending = service.listing === "pending" || message === serviceListingCopy.pending;
    const failed = service.listing === "failed" || message === serviceListingCopy.failed;
    return { state: pending ? "pending" : (failed || service.unknown ? "unknown" : "empty"), text: message };
  }
  if (service.listing === "pending") return { state: "pending", text: serviceListingCopy.pending };
  if (service.listing === "failed" || service.unknown) return { state: "unknown", text: serviceListingCopy.failed };
  return { state: "empty", text: "" };
};

const renderIgnoredClearControls = (service, { buttons = false } = {}) => persistedIgnoredTags(service).map((tag) => {
  if (buttons) {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "ui-btn ui-btn--ghost ui-btn--sm";
    button.dataset.tag = tag;
    button.textContent = `取消忽略 ${tag}`;
    return button;
  }
  const label = document.createElement("label");
  label.className = "inline-check";
  const box = document.createElement("input");
  box.type = "checkbox";
  box.name = `clear-ignore-${service.name}`;
  box.dataset.tag = tag;
  box.dataset.clearIgnore = "true";
  label.append(box, `取消忽略 ${tag}`);
  return label;
});

const renderUpdateServiceRow = (service, options = {}) => {
  const row = document.createElement("section");
  row.className = "update-service";
  row.dataset.service = service.name;
  row.dataset.lock = service.lock || "";
  row.dataset.policy = String(!!options.policyOnly);
  const candidates = Array.isArray(service.candidates) ? service.candidates : [];
  const defaultTag = service.default_tag || (candidates[0] && candidates[0].tag) || "";
  const checked = !options.policyOnly && service.update === true && !!defaultTag;
  if (!candidates.length) row.dataset.empty = "true";
  const head = document.createElement("div");
  head.className = "update-service-head";
  const pick = document.createElement("label");
  pick.className = "update-service-pick";
  const selectBox = document.createElement("input");
  selectBox.type = "checkbox";
  selectBox.name = `update-${service.name}`;
  selectBox.checked = checked;
  selectBox.disabled = candidates.length === 0;
  selectBox.hidden = !!options.policyOnly;
  selectBox.setAttribute("aria-label", `更新 ${service.name}`);
  const identity = document.createElement("span");
  identity.className = "update-service-identity";
  const title = document.createElement("strong");
  title.textContent = service.name;
  const current = document.createElement("span");
  current.className = "update-current";
  current.textContent = `当前：${service.image || service.tag || "未知版本"}`;
  identity.append(title);
  pick.append(selectBox, identity);
  head.append(pick);
  const latest = String(service.latest || "").trim();
  if (latest && latest !== service.tag) {
    const release = document.createElement("span");
    release.className = "update-current";
    release.textContent = `仓库最新：${latest}`;
    head.append(release);
  }
  const body = document.createElement("div");
  body.className = "update-service-body";
  const flow = document.createElement("div");
  flow.className = "update-flow";
  flow.append(current);
  const arrow = document.createElement("span");
  arrow.className = "update-arrow";
  arrow.textContent = "→";
  flow.append(arrow);
  const target = document.createElement("div");
  target.className = "update-target";
  const targetLabel = document.createElement("span");
  targetLabel.className = "update-target-label";
  targetLabel.textContent = "将更新到";
  if (!candidates.length) {
    const empty = document.createElement("p");
    empty.className = "update-empty";
    empty.textContent = serviceImageStatus(service).text || "没有允许的候选";
    target.append(targetLabel, empty);
  } else {
    const select = document.createElement("select");
    select.name = `target-${service.name}`;
    candidates.forEach((candidate) => {
      const option = document.createElement("option");
      option.value = candidate.tag;
      if (candidate.digest) option.textContent = `${candidate.tag}（新 digest）`;
      else if (candidate.release) option.textContent = `${candidate.tag}（固定版本）`;
      else option.textContent = candidate.major ? `${candidate.tag}（主版本）` : candidate.tag;
      if (candidate.major) option.dataset.major = "true";
      if (candidate.digest) option.dataset.digest = "true";
      if (candidate.release) option.dataset.release = "true";
      if (candidate.tag === defaultTag) option.selected = true;
      select.append(option);
    });
    target.append(targetLabel, select);
    if (candidates.length >= 20) {
      const note = document.createElement("p");
      note.className = "hint";
      note.textContent = "只列出较新的 20 个版本。";
      target.append(note);
    }
    if (!options.policyOnly && typeof mountReleaseNotesPreview === "function" && service.image) {
      const notesHost = document.createElement("div");
      notesHost.className = "update-release-notes";
      body.dataset.hasReleaseNotes = "true";
      const refreshNotes = () => {
        const chosenTag = select.value || defaultTag;
        if (chosenTag) {
          mountReleaseNotesPreview(notesHost, {
            image: service.image,
            fromTag: service.tag || "",
            toTag: chosenTag,
          });
        }
      };
      select.addEventListener("change", refreshNotes);
      body._releaseNotesHost = notesHost;
      refreshNotes();
    }
  }
  target.hidden = !!options.policyOnly;
  arrow.hidden = !!options.policyOnly;
  flow.append(target);
  const tools = document.createElement("div");
  tools.className = "update-tools";
  const ignore = document.createElement("label");
  ignore.className = "inline-check";
  const ignoreBox = document.createElement("input");
  ignoreBox.type = "checkbox";
  ignoreBox.name = `ignore-${service.name}`;
  ignoreBox.disabled = !defaultTag;
  ignore.append(ignoreBox, "忽略此版本");
  ignoreBox.addEventListener("change", () => {
    if (ignoreBox.checked) selectBox.checked = false;
  });
  selectBox.addEventListener("change", () => { if (selectBox.checked) ignoreBox.checked = false; });
  tools.append(ignore);
  const lockSelect = renderServiceLockSelect(service);
  if (lockSelect) tools.append(lockSelect);
  renderIgnoredClearControls(service).forEach((node) => tools.append(node));
  body.append(flow);
  if (body._releaseNotesHost) body.append(body._releaseNotesHost);
  if (options.policyOnly) body.append(tools);
  else {
    const advanced = document.createElement("details");
    advanced.className = "update-policies";
    const summary = document.createElement("summary");
    summary.textContent = "版本范围与忽略设置";
    advanced.append(summary, tools);
    body.append(advanced);
  }
  row.append(head, body);
  return row;
};

const collectUpdatePayload = () => {
  if (!updateServices) return null;
  const services = [];
  const ignore = [];
  const locks = {};
  updateServices.querySelectorAll(".update-service").forEach((row) => {
    const name = row.dataset.service;
    const selected = row.querySelector(`input[name="update-${name}"]`);
    const target = row.querySelector(`select[name="target-${name}"]`);
    const ignored = row.querySelector(`input[name="ignore-${name}"]`);
    const lock = row.querySelector(`select[name="lock-${name}"]`);
    const tag = target ? String(target.value || "").trim() : "";
    if (row.dataset.policy !== "true" && selected && selected.checked && tag) services.push({ name, tag });
    if (ignored && ignored.checked && tag) ignore.push({ service: name, tag });
    row.querySelectorAll(`input[data-clear-ignore="true"]`).forEach((box) => {
      const clearTag = String(box.dataset.tag || "").trim();
      if (box.checked && clearTag) ignore.push({ service: name, tag: clearTag, clear: true });
    });
    if (lock && lock.value !== (row.dataset.lock || "")) locks[name] = lock.value;
  });
  const payload = {};
  if (services.length) payload.services = services;
  if (ignore.length) payload.ignore = ignore;
  if (Object.keys(locks).length) payload.locks = locks;
  const backupBefore = document.querySelector("#update-backup-before");
  const backupRepo = document.querySelector("#update-backup-repo");
  if (backupBefore && backupBefore.checked && services.length) {
    payload.backup_before_update = true;
    if (backupRepo && backupRepo.value) payload.backup_repository_id = backupRepo.value;
  }
  return payload;
};

const actionGroups = (app, options = {}) => {
  const apiActions = Array.isArray(app.actions) ? app.actions : [];
  const primary = document.createElement("div");
  primary.className = "app-actions app-actions-primary";
  const secondary = document.createElement("div");
  secondary.className = "app-actions app-actions-secondary";
  const danger = document.createElement("div");
  danger.className = "app-actions app-actions-danger";
  apiActions.forEach((action) => {
    if (action.id === "configure") return;
    if (action.id === "logs") return;
    if (options.card && action.id !== "update") return;
    if (options.overview && (action.id === "start" || action.id === "stop" || action.id === "restart")) return;
    const isPrimary = action.id === "start" || action.id === "stop" || action.id === "restart" || action.id === "update";
    const isDelete = action.id === "delete";
    const button = actionButton(
      action,
      isDelete ? "ui-btn ui-btn--danger-soft ui-btn--sm" : (isPrimary ? "ui-btn ui-btn--sm" : "ui-btn ui-btn--secondary ui-btn--sm"),
      action.label || action.id,
    );
    button.addEventListener("click", (event) => {
      event.stopPropagation();
      runAppAction(app, action);
    });
    if (isDelete) danger.append(button);
    else if (isPrimary) primary.append(button);
    else secondary.append(button);
  });
  return [primary, secondary, danger].filter((group) => group.childNodes.length);
};

const publicURLFromRule = (rule) => {
  if (!rule || rule.enabled === false) return "";
  const domain = String(rule.domain || "").trim();
  if (!domain) return "";
  try {
    const parsed = new URL(/^https?:\/\//i.test(domain) ? domain : `https://${domain}`);
    if (parsed.username || parsed.password) return "";
    parsed.search = "";
    parsed.hash = "";
    const path = parsed.pathname && parsed.pathname !== "/" ? parsed.pathname.replace(/\/$/, "") : "";
    return `${parsed.protocol}//${parsed.host}${path}`;
  } catch (_error) {
    if (/^https?:\/\//i.test(domain)) return domain.replace(/\/$/, "");
    return `https://${domain}`;
  }
};

const backendPortFromRule = (rule) => {
  const port = Number(rule && rule.port);
  if (port > 0 && port <= 65535) return port;
  const backend = String((rule && rule.backend) || "");
  const match = backend.match(/:(\d{1,5})\s*$/);
  if (!match) return 0;
  const parsed = Number(match[1]);
  return parsed > 0 && parsed <= 65535 ? parsed : 0;
};

const firstEnabledRuleURL = (app) => {
  if (app.rules_error) return "";
  const rules = Array.isArray(app.rules) ? app.rules : [];
  for (const rule of rules) {
    const openURL = publicURLFromRule(rule);
    if (openURL) return openURL;
  }
  return "";
};

const appMark = (id) => {
  const text = String(id || "?").replace(/[^a-z0-9\u4e00-\u9fff]/gi, "") || "?";
  const letters = text.slice(0, text.charCodeAt(0) > 127 ? 1 : 2).toUpperCase();
  let hash = 0;
  for (let i = 0; i < text.length; i += 1) hash = (hash * 33 + text.charCodeAt(i)) >>> 0;
  return { letters, tone: String(hash % 6) };
};

const displayHost = (url) => {
  try {
    const parsed = new URL(url);
    return parsed.host + (parsed.pathname && parsed.pathname !== "/" ? parsed.pathname.replace(/\/$/, "") : "");
  } catch (_error) {
    return String(url || "").replace(/^https?:\/\//i, "");
  }
};

const markSelectedApp = (appID) => {
  if (!listNode) return;
  listNode.querySelectorAll(".app-card").forEach((card) => {
    const selected = Boolean(appID) && card.dataset.id === appID;
    card.dataset.selected = String(selected);
    if (selected) card.setAttribute("aria-current", "true");
    else card.removeAttribute("aria-current");
  });
};

// Card shortcuts carry the same line icons as the detail header; the label
// stays the button's only text.
const cardActionIcons = { start: "play", update: "download", restart: "refresh", stop: "stop" };

// Keep the filter index independent of the mounted view. Building hidden
// cards for a table (or both for topology) doubles the work on slow devices.
const inventoryRecord = (app) => {
  const nodeName = agentDisplayName(agentByID(app.agent_id)) || app.agent_id || "";
  const ruleDomains = (Array.isArray(app.rules) ? app.rules : []).flatMap((rule) => [rule && rule.domain, rule && rule.host, publicURLFromRule(rule)]).filter(Boolean);
  const metaParts = app.meta ? [app.meta.display_name, app.meta.group, app.meta.note, ...(Array.isArray(app.meta.tags) ? app.meta.tags : [])] : [];
  const ports = appPorts(app);
  const services = serviceImages(app);
  const search = [
    app.name, app.id, nodeName, app.agent_id, ...metaParts, ...ruleDomains, app.version,
    ...ports.map((port) => ":" + port),
    ...services.flatMap((service) => [service.name, service.image]),
  ].filter(Boolean).join(" ").toLocaleLowerCase();
  return {
    app, nodeName, ports, services, search,
    group: String(app.meta?.group || ""),
    updateAvailable: appHasUpdate(app),
    bucket: appBucket(app),
    fleetRank: fleetRank(app) < 3 ? "attention" : "running",
  };
};

const renderApp = (app, record) => {
  const source = appCardTemplate && appCardTemplate.content.querySelector(".app-card");
  const card = source ? source.cloneNode(true) : document.createElement("article");
  card.className = "ui-card app-card";
  card.dataset.id = app.id;
  card.dataset.agentId = app.agent_id || "";
  card.dataset.status = appStatusLabel(app);
  const { nodeName, ports, services } = record;
  const nodeOperable = isAppNodeReady(app);
  if (isFleetMode() && !nodeOperable) card.dataset.nodeOffline = "true";
  card.dataset.search = record.search;
  card.dataset.group = record.group;
  card.dataset.updateAvailable = String(record.updateAvailable);
  card.dataset.bucket = record.bucket;
  card.dataset.fleetRank = record.fleetRank;
  card.dataset.batchSelected = String(batchMode && batchSelected.has(app.id));
  card.tabIndex = 0;
  const batchCheckWrap = card.querySelector("[data-batch-check]");
  const batchCheckbox = card.querySelector("[data-batch-checkbox]");
  if (batchCheckWrap && batchCheckbox) {
    batchCheckWrap.hidden = !batchMode;
    batchCheckbox.checked = batchSelected.has(app.id);
    batchCheckbox.disabled = !nodeOperable;
    batchCheckbox.setAttribute("aria-label", `选择 ${app.name || app.id}`);
    batchCheckWrap.addEventListener("click", (event) => event.stopPropagation());
    batchCheckbox.addEventListener("change", (event) => {
      event.stopPropagation();
      toggleBatchApp(app.id, batchCheckbox.checked);
    });
  }
  const metaStrip = card.querySelector("[data-app-meta]");
  if (metaStrip) {
    metaStrip.replaceChildren();
    const meta = app.meta || null;
    if (meta?.pinned) {
      const pb = document.createElement("span");
      pb.className = "app-meta-chip app-meta-chip--pin";
      pb.textContent = "已置顶";
      metaStrip.append(pb);
    }
    if (meta?.group) {
      const gb = document.createElement("span");
      gb.className = "app-meta-chip app-meta-chip--group";
      gb.textContent = `分组：${meta.group}`;
      metaStrip.append(gb);
    }
    metaStrip.hidden = metaStrip.childElementCount === 0;
  }
  const statsNode = card.querySelector("[data-app-stats]");
  if (statsNode && typeof renderAppMicroStats === "function") {
    renderAppMicroStats(statsNode, app);
  }
  const nameNode = card.querySelector("[data-app-name]");
  if (nameNode) nameNode.textContent = app.meta?.display_name || app.name || app.id;
  const markNode = card.querySelector("[data-app-mark]");
  if (markNode) {
    if (window.DockerAppCatalog) {
      window.DockerAppCatalog.applyAppIconNode(markNode, app);
    } else {
      const mark = appMark(app.name || app.id);
      markNode.textContent = mark.letters;
      markNode.dataset.tone = mark.tone;
    }
  }
  const hasUpdate = record.updateAvailable;
  const statusHook = card.querySelector("[data-app-status]");
  if (statusHook) {
    const status = appStatusLabel(app);
    delete statusHook.dataset.updateHint;
    statusHook.hidden = !status;
    statusHook.textContent = status;
    if (status) statusHook.dataset.status = status;
    else delete statusHook.dataset.status;
    if (hasUpdate && statusHook.parentNode) {
      const notice = document.createElement("p");
      notice.className = "app-card-status ui-badge";
      notice.dataset.status = "有新版本";
      notice.dataset.updateHint = "";
      notice.textContent = "可更新";
      statusHook.parentNode.append(notice);
    }
    if (statusHook.parentNode && typeof renderAnomalyBadges === "function") {
      renderAnomalyBadges(statusHook.parentNode, app);
    }
  }
  const openURL = firstEnabledRuleURL(app);
  const serviceCount = services.length || (Array.isArray(app.services) ? app.services.filter(Boolean).length : 0);
  const showRuntimeNotice = appRuntimeUnavailable(app)
    || Boolean(app.runtime_summary && (app.status === "部分异常" || app.status === "异常"));
  const imagePreviewLimit = showRuntimeNotice ? 1 : 2;
  const imageNode = card.querySelector("[data-app-image]");
  if (imageNode) {
    const version = appVersion(app);
    const images = services.length ? services : (version && version !== "未解析镜像" ? [{ image: version }] : []);
    imageNode.replaceChildren();
    images.slice(0, imagePreviewLimit).forEach((service) => {
      const shown = service.image || service.current || version;
      if (!shown || shown === "未解析镜像") return;
      const row = document.createElement("div");
      row.className = "app-card-image-row";
      if (service.name) {
        const serviceName = document.createElement("span");
        serviceName.className = "app-card-service";
        serviceName.textContent = service.name;
        serviceName.title = service.name;
        row.append(serviceName);
      }
      const image = document.createElement("span");
      image.className = "app-card-image";
      image.textContent = shown;
      image.title = shown;
      row.append(image);
      const versionStatus = serviceImageStatus(service);
      if (versionStatus.text) image.title = `${shown} · ${versionStatus.text}`;
      if (versionStatus.text && ["unknown", "pending"].includes(versionStatus.state)) {
        const badge = document.createElement("span");
        badge.className = "app-card-version";
        badge.dataset.state = versionStatus.state || "empty";
        badge.textContent = versionStatus.text;
        badge.title = versionStatus.text;
        row.append(badge);
      }
      imageNode.append(row);
    });
    if (images.length > imagePreviewLimit) {
      const remaining = document.createElement("p");
      remaining.className = "app-card-services-more";
      remaining.textContent = `另有 ${images.length - imagePreviewLimit} 个服务`;
      imageNode.append(remaining);
    }
    imageNode.hidden = imageNode.childElementCount === 0;
  }
  const runtimeNode = card.querySelector("[data-app-runtime]");
  if (runtimeNode) {
    if (appRuntimeUnavailable(app)) {
      runtimeNode.textContent = "实时状态暂不可用（显示上次已知状态）";
      runtimeNode.title = app.runtime_error || runtimeNode.textContent;
      runtimeNode.dataset.tone = app.status === "运行中" ? "muted" : "warning";
      runtimeNode.hidden = false;
    } else if (app.runtime_summary && (app.status === "部分异常" || app.status === "异常")) {
      runtimeNode.textContent = app.runtime_summary;
      runtimeNode.title = app.runtime_summary;
      runtimeNode.dataset.tone = app.status === "异常" ? "danger" : "warning";
      runtimeNode.hidden = false;
    } else {
      runtimeNode.textContent = "";
      runtimeNode.hidden = true;
    }
  }
  const portNode = card.querySelector("[data-app-ports]");
  if (portNode) {
    portNode.replaceChildren();
    if (isFleetMode() && app.agent_id) {
      const nodeBadge = document.createElement("span");
      nodeBadge.className = "app-card-node";
      nodeBadge.dataset.appNode = app.agent_id;
      if (!nodeOperable) nodeBadge.dataset.offline = "true";
      nodeBadge.textContent = nodeOperable ? nodeName : `${nodeName}（不可操作）`;
      nodeBadge.title = `所属节点：${nodeName}`;
      portNode.append(nodeBadge);
    }
    const shownPorts = ports.slice(0, 3);
    shownPorts.forEach((port) => {
      const bit = document.createElement("span");
      bit.className = "app-port";
      bit.textContent = `:${port}`;
      bit.title = `已发布端口 ${port}`;
      portNode.append(bit);
    });
    if (ports.length > shownPorts.length) {
      const more = document.createElement("span");
      more.className = "app-port app-port-more";
      more.textContent = `+${ports.length - shownPorts.length}`;
      more.title = ports.slice(shownPorts.length).map((port) => `:${port}`).join(" ");
      portNode.append(more);
    }
    if (!ports.length) {
      const empty = document.createElement("span");
      empty.className = "app-port app-port-empty";
      empty.textContent = "无发布端口";
      portNode.append(empty);
    }
    if (app.runtime_summary && app.status === "运行中") {
      const runInfo = document.createElement("span");
      runInfo.className = "app-port app-port-count";
      runInfo.textContent = app.runtime_summary;
      portNode.append(runInfo);
    } else if (serviceCount > 1) {
      const count = document.createElement("span");
      count.className = "app-port app-port-count";
      count.textContent = `${serviceCount} 个服务`;
      portNode.append(count);
    }
    portNode.hidden = false;
  }
  const urlNode = card.querySelector("[data-app-url]");
  if (urlNode) {
    urlNode.replaceChildren();
    const hosts = [];
    if (app.rules_error) hosts.push("入口读取失败");
    else {
      (Array.isArray(app.rules) ? app.rules : []).forEach((rule) => {
        const forced = rule ? { ...rule, enabled: true } : null;
        const label = displayHost(publicURLFromRule(forced) || "");
        if (label && !hosts.includes(label)) hosts.push(label);
      });
    }
    if (!hosts.length) urlNode.hidden = true;
    else {
      const icon = document.createElement("span");
      icon.className = "app-card-url-icon";
      icon.setAttribute("aria-hidden", "true");
      icon.append(iconNode("globe"));
      const text = document.createElement("span");
      text.className = "app-card-url-text";
      const visibleHosts = hosts.slice(0, 2);
      text.textContent = visibleHosts.join(" · ") + (hosts.length > 2 ? ` +${hosts.length - 2}` : "");
      text.title = hosts.join("\n");
      urlNode.append(icon, text);
      urlNode.hidden = false;
    }
  }
  const detailButton = card.querySelector('[data-action="detail"]');
  // From the wide-screen rail, switching applications keeps the open section.
  const openDetail = () => { if (!busy && !detailButton?.disabled) showDetail(app.id, view === "detail" ? detailSection : "overview"); };
  const actionsHost = card.querySelector(".app-card-actions");
  const offered = new Map((Array.isArray(app.actions) ? app.actions : []).map((item) => [item.id, item]));
  const addShortcut = (action) => {
    if (!actionsHost || !action || !detailButton) return;
    const button = document.createElement("button");
    button.type = "button";
    button.className = "ui-btn ui-btn--secondary ui-btn--sm";
    button.dataset.action = action.id;
    button.textContent = action.label || action.id;
    const icon = cardActionIcons[action.id];
    if (icon) button.prepend(iconNode(icon));
    if (isFleetMode() && !nodeOperable) {
      button.disabled = true;
      button.title = "目标节点离线或未就绪，写操作已禁用";
    }
    button.addEventListener("click", (event) => {
      event.stopPropagation();
      runAppAction(app, action);
    });
    actionsHost.insertBefore(button, detailButton);
  };
  if (actionsHost && openURL && detailButton) {
    const link = document.createElement("a");
    link.className = "ui-btn ui-btn--secondary ui-btn--sm";
    link.dataset.action = "open";
    link.href = openURL;
    link.target = "_blank";
    link.rel = "noopener noreferrer";
    link.textContent = "打开";
    link.append(iconNode("external"));
    link.addEventListener("click", (event) => event.stopPropagation());
    actionsHost.insertBefore(link, detailButton);
  }
  addShortcut(offered.get("start"));
  addShortcut(offered.get("restart"));
  addShortcut(offered.get("stop"));
  if (actionsHost && detailButton && typeof openAppMetaDialog === "function") {
    const metaBtn = document.createElement("button");
    metaBtn.type = "button";
    metaBtn.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm";
    metaBtn.dataset.action = "edit-meta";
    metaBtn.title = "编辑元信息";
    metaBtn.setAttribute("aria-label", `编辑 ${app.meta?.display_name || app.name || app.id} 元信息`);
    metaBtn.append(iconNode("edit"));
    metaBtn.addEventListener("click", (event) => {
      event.stopPropagation();
      if (!busy) openAppMetaDialog(app);
    });
    actionsHost.insertBefore(metaBtn, detailButton);
  }
  if (detailButton) {
    detailButton.textContent = "详情";
    detailButton.addEventListener("click", (event) => {
      event.stopPropagation();
      openDetail();
    });
  }
  card.addEventListener("click", (event) => {
    if (event.target.closest("button, a, input, label")) return;
    if (batchMode && view === "list") {
      if (nodeOperable) toggleBatchApp(app.id);
      return;
    }
    openDetail();
  });
  card.addEventListener("keydown", (event) => {
    if (event.target !== card) return;
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      if (batchMode && view === "list") {
        if (nodeOperable) toggleBatchApp(app.id);
        return;
      }
      openDetail();
    }
  });
  return card;
};

const fillCompose = (app, revision = composeDraft.revision) => {
  const owner = `${app.agent_id}/${app.id}`;
  // A refresh may start while clean and finish after typing. Neither a delayed
  // collection nor a same-app detail response may turn those edits into a baseline.
  if (composeDraftOwner === owner && (composeDraft.dirty || composeDraft.revision !== revision)) {
    showFormFeedback(composeForm, "已刷新应用状态，保留当前未提交的编辑。", "info");
    return;
  }
  clearFormFieldFeedback(composeForm);
  if (detailComposeInput) {
    detailComposeInput.value = app.compose || "";
    paintCodeEditor(detailComposeInput);
  }
  if (detailEnvInput) {
    detailEnvInput.value = app.env || "";
    paintCodeEditor(detailEnvInput);
  }
  if (detailAutoUpdateInput) detailAutoUpdateInput.checked = app.auto_update === true;
  if (composeDraftOwner !== owner) showComposeActions(false);
  composeFilledFor = app.id;
  composeDraftOwner = owner;
  envEditors.compose.syncFromTextarea({ initial: true });
  clearPreflight("compose");
  composeDraft.capture();
  updateDraftIndicators();
};

// Detail header interactive update badge trigger.
if (detailUpdateBadge) {
  detailUpdateBadge.addEventListener("click", () => {
    if (!detailApp || busy || isAppBusyLocal(detailApp.id)) return;
    if (isFleetMode() && !isAppNodeReady(detailApp)) return;
    runAppAction(detailApp, { id: "update" });
  });
}

const syncDetailUpdateBadge = (app) => {
  if (!detailUpdateBadge) return;
  const hasUpdate = Boolean(app && appHasUpdate(app));
  const canUpdate = Boolean(app && (app.actions || []).some((item) => item.id === "update"));
  detailUpdateBadge.hidden = !(hasUpdate && canUpdate);
  if (detailUpdateBadge.hidden) return;
  const operable = isAppNodeReady(app);
  detailUpdateBadge.disabled = isFleetMode() && !operable;
  detailUpdateBadge.title = isFleetMode() && !operable
    ? "目标节点离线或未就绪，写操作已禁用"
    : "服务镜像有可用更新，点击打开更新弹窗";
  detailUpdateBadge.setAttribute("aria-label", detailUpdateBadge.title);
};

const formatInspectDigest = (raw) => {
  const value = String(raw || "").trim();
  if (!value) return "";
  if (value.startsWith("sha256:") && value.length > 19) {
    return `${value.slice(0, 19)}…`;
  }
  return value.length > 22 ? `${value.slice(0, 22)}…` : value;
};

let inspectRequest = null;
const inspectDialog = document.querySelector("#inspect-dialog");
const closeInspect = () => {
  if (inspectDialog?.open) inspectDialog.close();
};
document.querySelector("#inspect-close")?.addEventListener("click", closeInspect);
document.querySelector("#inspect-done")?.addEventListener("click", closeInspect);
inspectDialog?.addEventListener("close", () => {
  if (inspectDialog.open) return;
  inspectRequest?.abort();
  inspectRequest = null;
  inspectDialog.hidden = true;
  document.querySelector("#inspect-body")?.replaceChildren();
  document.querySelector("#inspect-jump-nav")?.replaceChildren();
});

async function openDetailInspectDrawer(app, serviceName) {
  const dialog = document.querySelector("#inspect-dialog");
  const body = document.querySelector("#inspect-body");
  const context = document.querySelector("#inspect-context");
  const jumpNav = document.querySelector("#inspect-jump-nav");
  const closeBtn = document.querySelector("#inspect-close");
  const doneBtn = document.querySelector("#inspect-done");
  if (!dialog || !body || !app) return;
  inspectRequest?.abort();
  const controller = new AbortController();
  inspectRequest = controller;
  const current = () => inspectRequest === controller && dialog.open;
  if (context) context.textContent = `${app.meta?.display_name || app.id} / ${serviceName}`;
  if (jumpNav) {
    jumpNav.replaceChildren();
    jumpNav.hidden = true;
  }
  body.replaceChildren();
  const loading = document.createElement("p");
  loading.className = "hint";
  loading.textContent = "加载中…";
  body.append(loading);
  dialog.hidden = false;
  openDialog(dialog, closeBtn || doneBtn);

  const makeCopyBtn = (label, value) => {
    const copyBtn = document.createElement("button");
    copyBtn.type = "button";
    copyBtn.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm inspect-copy-btn";
    copyBtn.setAttribute("aria-label", `复制${label}`);
    copyBtn.title = `复制${label}`;
    copyBtn.append(iconNode("copy"));
    copyBtn.addEventListener("click", async () => {
      try {
        await copyText(value);
        showStatus(`已复制${label}`, false);
      } catch (err) {
        showStatus(err.message || "当前环境无法复制", true);
      }
    });
    return copyBtn;
  };

  try {
    const payload = await panelJSON(`api/apps/${encodeURIComponent(app.id)}/inspect?service=${encodeURIComponent(serviceName)}`, { signal: controller.signal });
    if (!current()) return;
    const res = payload.inspect || { supported: false, containers: [] };
    body.replaceChildren();

    const secBanner = document.createElement("div");
    secBanner.className = "inspect-security-banner";
    secBanner.append(iconNode("shield"), document.createTextNode("环境变量键名仅展示，明文值已由 Agent 代理层剥离，绝不回传控制面或浏览器。"));
    body.append(secBanner);

    if (res.supported === false) {
      const hint = document.createElement("p");
      hint.className = "overview-runtime-notice";
      hint.dataset.tone = "warning";
      hint.textContent = "目标节点暂不支持容器详情（Inspect），请升级 Agent。";
      body.append(hint);
      return;
    }

    const containers = Array.isArray(res.containers) ? res.containers : [];
    if (!containers.length) {
      const empty = document.createElement("p");
      empty.className = "hint";
      empty.textContent = "没有找到该服务的运行容器。";
      body.append(empty);
      return;
    }

    const sectionAnchors = {};
    const registerAnchor = (key, node) => {
      if (!sectionAnchors[key] && node) sectionAnchors[key] = node;
    };

    const composeCmd = `docker compose -p ${app.id} ps`;

    containers.forEach((c, idx) => {
      const card = document.createElement("section");
      card.className = "inspect-container-card";
      if (idx === 0) registerAnchor("overview", card);

      const head = document.createElement("div");
      head.className = "inspect-container-head";
      const title = document.createElement("strong");
      title.textContent = c.name || c.id;
      const badges = document.createElement("div");
      badges.className = "inspect-container-badges";
      const stBadge = document.createElement("span");
      stBadge.className = c.state === "running" ? "ui-badge ui-badge--success" : "ui-badge ui-badge--warning";
      stBadge.textContent = c.status || c.state || "unknown";
      badges.append(stBadge);
      if (c.oom_killed) {
        const oom = document.createElement("span");
        oom.className = "ui-badge ui-badge--danger";
        oom.textContent = "OOMKilled";
        badges.append(oom);
      }
      if (c.health) {
        const hb = document.createElement("span");
        hb.className = c.health === "healthy" ? "ui-badge ui-badge--success" : "ui-badge ui-badge--warning";
        hb.textContent = c.health;
        badges.append(hb);
      }
      head.append(title, badges);
      card.append(head);

      if (idx === 0) {
        const cliBar = document.createElement("div");
        cliBar.className = "inspect-cli-bar";
        const cliLabel = document.createElement("span");
        cliLabel.className = "inspect-cli-bar__label";
        cliLabel.textContent = "排查命令";
        const cliCode = document.createElement("code");
        cliCode.className = "inspect-cli-bar__code";
        cliCode.textContent = composeCmd;
        cliCode.title = composeCmd;
        cliBar.append(cliLabel, cliCode, makeCopyBtn("排查命令", composeCmd));
        card.append(cliBar);
      }

      const kv = document.createElement("dl");
      kv.className = "inspect-kv-grid";
      const addKV = (k, v, { mono = false, copyValue = "", wide = false, fullTitle = "" } = {}) => {
        if (v === undefined || v === null || v === "") return;
        const item = document.createElement("div");
        item.className = wide ? "inspect-kv-item inspect-kv-item--wide" : "inspect-kv-item";
        const dt = document.createElement("dt");
        dt.textContent = k;
        const dd = document.createElement("dd");
        if (mono) dd.className = "inspect-kv-mono";
        const valSpan = document.createElement("span");
        valSpan.className = wide ? "inspect-kv-val inspect-kv-val--wrap" : "inspect-kv-val";
        valSpan.textContent = String(v);
        if (fullTitle || copyValue) valSpan.title = fullTitle || copyValue;
        dd.append(valSpan);
        if (copyValue) dd.append(makeCopyBtn(k, copyValue));
        item.append(dt, dd);
        kv.append(item);
      };
      addKV("容器 ID", String(c.id || "").slice(0, 12), { mono: true, copyValue: String(c.id || "") });
      addKV("镜像", c.image, { mono: true, copyValue: String(c.image || "") });
      addKV("镜像摘要", formatInspectDigest(c.image_id), { mono: true, copyValue: String(c.image_id || ""), fullTitle: String(c.image_id || "") });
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

      // Port Mappings
      if (Array.isArray(c.ports) && c.ports.length) {
        const sec = document.createElement("div");
        sec.className = "inspect-section";
        registerAnchor("ports", sec);
        const h = document.createElement("h4");
        h.className = "inspect-subhead";
        h.textContent = "端口映射";
        sec.append(h);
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
          if (p.host_port) li.append(makeCopyBtn("端口映射", `${hostStr}:${p.container_port || ""}`));
          ul.append(li);
        });
        sec.append(ul);
        card.append(sec);
      }

      // Mounts
      if (Array.isArray(c.mounts) && c.mounts.length) {
        const sec = document.createElement("div");
        sec.className = "inspect-section";
        registerAnchor("mounts", sec);
        const h = document.createElement("h4");
        h.className = "inspect-subhead";
        h.textContent = "挂载点";
        sec.append(h);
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
        sec.append(ul);
        card.append(sec);
      }

      // Networks
      if (Array.isArray(c.networks) && c.networks.length) {
        const sec = document.createElement("div");
        sec.className = "inspect-section";
        registerAnchor("networks", sec);
        const h = document.createElement("h4");
        h.className = "inspect-subhead";
        h.textContent = "网络配置";
        sec.append(h);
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
          if (n.ip_address) li.append(makeCopyBtn(`网络 ${n.name || ""} IP`, n.ip_address));
          ul.append(li);
        });
        sec.append(ul);
        card.append(sec);
      }

      // Environment keys only
      const envSec = document.createElement("div");
      envSec.className = "inspect-section";
      registerAnchor("env", envSec);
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
      envSec.append(envHeadRow);

      let envSearchInput = null;
      if (keys.length > 0) {
        envSearchInput = document.createElement("input");
        envSearchInput.type = "search";
        envSearchInput.className = "ui-input inspect-env-search";
        envSearchInput.placeholder = "筛选环境变量键名…";
        envSearchInput.setAttribute("aria-label", "筛选环境变量键名");
        envSearchInput.autocomplete = "off";
        envSec.append(envSearchInput);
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
      envSec.append(envWrap);
      card.append(envSec);

      // Healthcheck Log
      if (Array.isArray(c.health_log) && c.health_log.length) {
        const sec = document.createElement("div");
        sec.className = "inspect-section";
        registerAnchor("health", sec);
        const h = document.createElement("h4");
        h.className = "inspect-subhead";
        h.textContent = "健康检查记录";
        sec.append(h);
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
        sec.append(ul);
        card.append(sec);
      }

      body.append(card);
    });

    // Populate sticky quick-jump section pills
    if (jumpNav) {
      const jumpItems = [
        { key: "overview", label: "概览" },
        { key: "ports", label: "端口" },
        { key: "mounts", label: "挂载" },
        { key: "networks", label: "网络" },
        { key: "env", label: "环境变量" },
        { key: "health", label: "健康检查" },
      ];
      const pillButtons = [];
      jumpItems.forEach(({ key, label }, i) => {
        const target = sectionAnchors[key] || null;
        const btn = document.createElement("button");
        btn.type = "button";
        btn.className = "inspect-jump-pill";
        btn.dataset.inspectJump = key;
        btn.textContent = label;
        btn.disabled = !target;
        if (i === 0 && target) btn.setAttribute("aria-current", "true");
        if (target) {
          btn.addEventListener("click", () => {
            pillButtons.forEach((other) => other.removeAttribute("aria-current"));
            btn.setAttribute("aria-current", "true");
            const reduced = window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
            target.scrollIntoView({ behavior: reduced ? "auto" : "smooth", block: "start" });
          });
        }
        pillButtons.push(btn);
        jumpNav.append(btn);
      });
      jumpNav.hidden = false;
    }
  } catch (err) {
    if (!current() || isAbortError(err)) return;
    body.replaceChildren();
    const errP = document.createElement("p");
    errP.className = "form-feedback";
    errP.textContent = err.message || "读取容器详情失败";
    body.append(errP);
  } finally {
    if (inspectRequest === controller) inspectRequest = null;
  }
}

const renderDetailServiceActionBar = (app, service, nodeOperable, handlers = {}) => {
  const actionBar = document.createElement("div");
  actionBar.className = "overview-service-bar";
  const disabled = isFleetMode() && !nodeOperable;
  const rawState = String(service?.runtime_state || "").trim().toLowerCase();
  const probeUnavailable = appRuntimeUnavailable(app);

  const primaryCluster = document.createElement("div");
  primaryCluster.className = "overview-service-ops-primary";

  const lifecycle = document.createElement("div");
  lifecycle.className = "overview-service-lifecycle";

  const makeLifecycleBtn = ({ action, label, icon, cls }) => {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = cls;
    btn.dataset.serviceAction = action;
    btn.dataset.serviceName = service.name;
    btn.append(iconNode(icon), document.createTextNode(label));
    btn.disabled = disabled;
    if (disabled) btn.title = "目标节点离线或未就绪，写操作已禁用";
    btn.addEventListener("click", () => {
      if (typeof runSingleServiceAction === "function") runSingleServiceAction(app, service.name, action);
    });
    return btn;
  };

  const isRunningLike = !probeUnavailable && (rawState === "running" || rawState === "starting" || rawState === "restarting" || rawState === "unhealthy");
  const isStoppedLike = !probeUnavailable && (rawState === "exited" || rawState === "dead" || rawState === "created" || rawState === "missing" || rawState === "paused");

  if (isRunningLike) {
    lifecycle.append(makeLifecycleBtn({ action: "restart", label: "重启", icon: "refresh", cls: "ui-btn ui-btn--secondary ui-btn--sm" }));
  } else if (isStoppedLike) {
    lifecycle.append(makeLifecycleBtn({ action: "start", label: "启动", icon: "play", cls: "ui-btn ui-btn--secondary ui-btn--sm overview-service-btn--start" }));
  } else {
    lifecycle.append(
      makeLifecycleBtn({ action: "start", label: "启动", icon: "play", cls: "ui-btn ui-btn--secondary ui-btn--sm" }),
      makeLifecycleBtn({ action: "restart", label: "重启", icon: "refresh", cls: "ui-btn ui-btn--secondary ui-btn--sm" }),
    );
  }
  primaryCluster.append(lifecycle);

  const logsJump = actionButton({ id: "service-logs" }, "ui-btn ui-btn--secondary ui-btn--sm", "日志");
  logsJump.title = "查看日志";
  logsJump.dataset.service = service.name;
  logsJump.prepend(iconNode("terminal"));
  logsJump.addEventListener("click", () => { if (!busy) openServiceLogs(service.name); });
  primaryCluster.append(logsJump);

  const inspectBtn = document.createElement("button");
  inspectBtn.type = "button";
  inspectBtn.className = "ui-btn ui-btn--secondary ui-btn--sm overview-service-inspect-btn";
  inspectBtn.dataset.serviceInspect = service.name;
  inspectBtn.title = "容器详情";
  inspectBtn.append(iconNode("search"), document.createTextNode("详情"));
  inspectBtn.addEventListener("click", () => openDetailInspectDrawer(app, service.name));
  primaryCluster.append(inspectBtn);

  if (service.update && (service.candidates || []).length && (app.actions || []).some((action) => action.id === "update")) {
    const updateBtn = actionButton({ id: "service-update" }, "ui-btn ui-btn--secondary ui-btn--sm overview-service-btn--update", "更新");
    updateBtn.title = "更新此服务";
    updateBtn.dataset.service = service.name;
    updateBtn.prepend(iconNode("download"));
    if (disabled) {
      updateBtn.disabled = true;
      updateBtn.title = "目标节点离线或未就绪，写操作已禁用";
    }
    updateBtn.addEventListener("click", () => runAppAction(app, { id: "update", service: service.name }));
    primaryCluster.append(updateBtn);
  }

  const secondaryCluster = document.createElement("div");
  secondaryCluster.className = "overview-service-actions overview-service-ops-secondary";

  if (isRunningLike || (!isStoppedLike && probeUnavailable)) {
    secondaryCluster.append(makeLifecycleBtn({ action: "stop", label: "停止", icon: "stop", cls: "ui-btn ui-btn--danger-soft ui-btn--sm" }));
  }
  secondaryCluster.append(makeLifecycleBtn({ action: "recreate", label: "重建", icon: "layers", cls: "ui-btn ui-btn--ghost ui-btn--sm" }));

  const manage = actionButton({ id: "service-policy" }, "ui-btn ui-btn--ghost ui-btn--sm", "版本策略");
  manage.dataset.service = service.name;
  if (disabled) {
    manage.disabled = true;
    manage.title = "目标节点离线或未就绪，写操作已禁用";
  }
  manage.addEventListener("click", () => {
    if (typeof handlers.onPolicy === "function") handlers.onPolicy();
    else saveServicePolicy(app, service.name);
  });
  secondaryCluster.append(manage);

  const more = document.createElement("button");
  more.type = "button";
  more.className = "ui-btn ui-btn--ghost ui-btn--sm overview-service-more";
  more.dataset.serviceMore = service.name;
  more.textContent = "更多";
  more.setAttribute("aria-label", `${service.name} · 更多`);
  secondaryCluster.id = `service-more-${service.name}`;
  more.setAttribute("aria-controls", secondaryCluster.id);
  const expand = (open) => {
    more.setAttribute("aria-expanded", String(open));
    secondaryCluster.hidden = !open;
  };
  expand(false);
  if (handlers.notes?.childElementCount) secondaryCluster.prepend(handlers.notes);
  more.addEventListener("click", () => expand(secondaryCluster.hidden));
  actionBar.addEventListener("keydown", (event) => {
    if (event.key !== "Escape" || secondaryCluster.hidden) return;
    event.preventDefault();
    event.stopPropagation();
    expand(false);
    more.focus();
  });
  primaryCluster.append(more);
  actionBar.append(primaryCluster, secondaryCluster);
  return actionBar;
};

// R4: the overview is a fact band, the service images (the only place image
// updates and version policies live), compact entry/storage/backup blocks and a
// separate danger area. Destructive operations never sit beside the everyday ones.
const paintOverviewUsage = (facts, app) => {
  const [cpu, mem] = facts.querySelectorAll("dd");
  if (!cpu || !mem) return;
  const usage = typeof appAggregateStats === "function" ? appAggregateStats(app) : null;
  const usageKey = `${app.agent_id || selectedAgentID || ""}/${app.id}`;
  const usageNode = (value, limit, series, tone, minPeak) => {
    const wrap = document.createElement("span");
    wrap.className = "overview-usage";
    const text = document.createElement("span");
    text.textContent = value;
    wrap.append(text);
    if (limit) {
      const note = document.createElement("small");
      note.textContent = `/ ${limit}`;
      wrap.append(note);
    }
    const samples = statsRing ? statsRing.get(`${usageKey}:${series}`) : [];
    if (window.DockerAppUX && samples.length >= 2) {
      const spark = document.createElement("span");
      spark.className = "overview-usage__spark";
      spark.innerHTML = window.DockerAppUX.renderSparklineSVG(samples, { width: 72, height: 22, tone, minPeak });
      wrap.append(spark);
    }
    return wrap;
  };
  if (!usage) {
    cpu.textContent = "—";
    mem.textContent = "—";
    return;
  }
  cpu.replaceChildren(usageNode(`${usage.cpu.toFixed(1)}%`, "", "cpu", "primary", 15));
  mem.replaceChildren(usageNode(
    usage.memBytes > 0 ? formatFileSize(usage.memBytes) : `${usage.memPct.toFixed(1)}%`,
    usage.memBytes > 0 && usage.memLimit > 0 ? formatFileSize(usage.memLimit) : "",
    "mem", "accent", 64,
  ));
};

// A delayed metrics response must not reopen diagnostics, rebuild service
// controls or discard expanded sections and keyboard focus.
const patchOverviewMetrics = (app) => {
  const facts = overviewPanel?.querySelector(".overview-facts");
  if (!facts) return;
  paintOverviewUsage(facts, app);
  overviewPanel.querySelectorAll(".overview-service[data-metric-service]").forEach((item) => {
    const old = item.querySelector(".overview-service-stats");
    if (!old) return;
    const replacement = renderServiceStatsRow(app, item.dataset.metricService);
    const hadFocus = old.contains(document.activeElement);
    old.replaceWith(replacement);
    if (hadFocus) (replacement.querySelector("button") || item.querySelector("[data-service-more]"))?.focus({ preventScroll: true });
  });
};

const renderOverview = (app) => {
  syncDetailUpdateBadge(app);
  if (!overviewPanel) return;
  overviewPanel.replaceChildren();
  const serviceViews = serviceImages(app);
  const services = serviceViews.length
    ? serviceViews.map((item) => item.name)
    : (Array.isArray(app.services) ? app.services.filter(Boolean) : []);
  const ports = appPorts(app);
  const rules = Array.isArray(app.rules) ? app.rules : [];
  const volumes = parseComposeVolumes(app.compose);
  const agent = effectiveAgentFor(app);
  const nodeOperable = isAppNodeReady(app);
  const version = appVersion(app);
  const image = splitImage(version);
  const restart = parseComposeScalar(app.compose, "restart");
  const user = parseComposeScalar(app.compose, "user");
  const hasUpdate = app.notice === "有新版本" || app.status === "有新版本";
  const statusValue = app.status && app.status !== "有新版本" ? app.status : (hasUpdate ? "有新版本" : "已停止");
  const actions = Array.isArray(app.actions) ? app.actions : [];
  const actionFor = (id) => actions.find((action) => action.id === id) || null;

  if (appRuntimeUnavailable(app)) {
    const notice = document.createElement("div");
    notice.className = "overview-runtime-notice";
    notice.dataset.tone = statusValue === "运行中" ? "muted" : "warning";
    notice.setAttribute("role", "status");
    const copy = document.createElement("div");
    copy.className = "overview-runtime-notice__copy";
    copy.append(iconNode("alert"));
    const copyBody = document.createElement("div");
    const heading = document.createElement("strong");
    heading.textContent = "实时状态暂不可用（显示上次已知状态）";
    const desc = document.createElement("p");
    desc.textContent = app.runtime_error || "暂时无法连接目标节点探测容器状态，请稍后重试。";
    copyBody.append(heading, desc);
    copy.append(copyBody);
    const retry = document.createElement("button");
    retry.type = "button";
    retry.className = "ui-btn ui-btn--secondary ui-btn--sm";
    retry.dataset.action = "retry-runtime";
    retry.append(iconNode("refresh"), document.createTextNode("重试探测"));
    retry.addEventListener("click", () => { if (!busy) refreshWorkspace({ forceRefresh: true }); });
    notice.append(copy, retry);
    overviewPanel.append(notice);
  } else if ((statusValue === "部分异常" || statusValue === "异常") && app.runtime_summary) {
    const notice = document.createElement("div");
    notice.className = "overview-runtime-notice";
    notice.dataset.tone = statusValue === "异常" ? "danger" : "warning";
    notice.setAttribute("role", "status");
    const copy = document.createElement("div");
    copy.className = "overview-runtime-notice__copy";
    copy.append(iconNode("alert"));
    const copyBody = document.createElement("div");
    const heading = document.createElement("strong");
    heading.textContent = statusValue === "部分异常" ? "部分容器异常" : "容器运行异常";
    const desc = document.createElement("p");
    desc.textContent = app.runtime_summary;
    copyBody.append(heading, desc);
    copy.append(copyBody);
    const retry = document.createElement("button");
    retry.type = "button";
    retry.className = "ui-btn ui-btn--secondary ui-btn--sm";
    retry.dataset.action = "retry-runtime";
    retry.append(iconNode("refresh"), document.createTextNode("刷新状态"));
    retry.addEventListener("click", () => { if (!busy) refreshWorkspace({ forceRefresh: true }); });
    notice.append(copy, retry);
    overviewPanel.append(notice);
  }

  if (isFleetMode() && !nodeOperable) {
    const notice = document.createElement("div");
    notice.className = "overview-runtime-notice";
    notice.dataset.tone = "danger";
    notice.setAttribute("role", "status");
    const copy = document.createElement("div");
    copy.className = "overview-runtime-notice__copy";
    copy.append(iconNode("alert"));
    const copyBody = document.createElement("div");
    const heading = document.createElement("strong");
    heading.textContent = "目标节点离线或 Docker 未就绪";
    const desc = document.createElement("p");
    desc.textContent = "当前仅可查看应用配置与状态，启停、更新与保存等写操作已禁用。";
    copyBody.append(heading, desc);
    copy.append(copyBody);
    notice.append(copy);
    overviewPanel.append(notice);
  }

  // A single fact band replaces the four statistic cards that used to push the
  // service list below the fold.
  const diagSlot = document.createElement("div");
  diagSlot.id = "overview-diagnostics-slot";
  diagSlot.className = "overview-diagnostics-slot";
  diagSlot.hidden = true;
  overviewPanel.append(diagSlot);
  if (typeof loadOverviewDiagnostics === "function") {
    loadOverviewDiagnostics(app, diagSlot);
  }

  const facts = document.createElement("dl");
  facts.className = "overview-facts";
  const addFact = (label, value, options = {}) => {
    const fact = document.createElement("div");
    fact.className = "overview-fact";
    const term = document.createElement("dt");
    term.textContent = label;
    const detail = document.createElement("dd");
    if (options.node) detail.append(options.node);
    else detail.textContent = value;
    fact.append(term, detail);
    facts.append(fact);
  };
  addFact("CPU", "—");
  addFact("内存", "—");
  paintOverviewUsage(facts, app);
  addFact("发布端口", ports.length ? ports.map((port) => `:${port}`).join(" ") : "无");
  addFact("HTTP 入口", app.rules_error ? "读取失败" : String(rules.length));
  overviewPanel.append(facts);

  // Detail metadata is consolidated inside #detail-meta-bar in the detail header.

  const sheet = document.createElement("div");
  sheet.className = "overview-sheet";
  const mainColumn = document.createElement("div");
  mainColumn.className = "overview-column";
  const railColumn = document.createElement("div");
  railColumn.className = "overview-column overview-column--rail";
  sheet.append(mainColumn, railColumn);

  const addBlock = (title, column, icon) => {
    const block = document.createElement("section");
    block.className = "overview-block";
    const heading = document.createElement("h3");
    const headingIcon = document.createElement("span");
    headingIcon.className = "overview-block__icon";
    headingIcon.append(iconNode(icon));
    const headingText = document.createElement("span");
    headingText.textContent = title;
    heading.append(headingIcon, headingText);
    const grid = document.createElement("dl");
    grid.className = "overview-grid";
    block.append(heading, grid);
    column.append(block);
    return block;
  };
  const rows = (block) => block.querySelector(".overview-grid");
  const addRow = (grid, label, value, options = {}) => {
    const dt = document.createElement("dt");
    dt.textContent = label;
    const dd = document.createElement("dd");
    if (options.node) dd.append(options.node);
    else dd.textContent = value;
    if (options.title) dd.title = options.title;
    if (options.mono) dd.classList.add("overview-mono");
    if (options.wide) {
      dt.classList.add("overview-grid__wide");
      dd.classList.add("overview-grid__wide");
    }
    grid.append(dt, dd);
  };

  const servicesBlock = document.createElement("section");
  servicesBlock.className = "overview-block overview-block--services";
  const servicesHeadRow = document.createElement("div");
  servicesHeadRow.className = "overview-block__head";
  const servicesHeading = document.createElement("h3");
  const servicesHeadingIcon = document.createElement("span");
  servicesHeadingIcon.className = "overview-block__icon";
  servicesHeadingIcon.append(iconNode("layers"));
  const servicesHeadingText = document.createElement("span");
  servicesHeadingText.textContent = "服务镜像";
  const servicesHeadingCount = document.createElement("span");
  servicesHeadingCount.className = "overview-block__count";
  servicesHeadingCount.textContent = String(serviceViews.length || services.length || 1);
  servicesHeading.append(servicesHeadingIcon, servicesHeadingText, servicesHeadingCount);
  // Image updates and version policies stay inside this block: the service rows
  // are the only image entry, so the detail header and the page bottom never
  // repeat them as a second primary action.
  const groups = actionGroups(app, { overview: true });
  if (isFleetMode() && !nodeOperable) {
    groups.forEach((group) => {
      group.querySelectorAll("button").forEach((btn) => {
        btn.disabled = true;
        btn.title = "目标节点离线或未就绪，写操作已禁用";
      });
    });
  }
  const groupByClass = (name) => groups.find((group) => group.classList.contains(name)) || null;
  const updateGroup = groupByClass("app-actions-primary");
  const secondaryGroup = groupByClass("app-actions-secondary");
  const dangerGroup = groupByClass("app-actions-danger");
  const servicesTools = document.createElement("div");
  servicesTools.className = "overview-services-tools";
  if (updateGroup) {
    updateGroup.classList.add("overview-services-update");
    const updateButton = updateGroup.querySelector('[data-action="update"]');
    if (updateButton) {
      updateButton.textContent = "更新镜像";
      // R1: the header carries the single filled primary of the detail view, so
      // the image update stays the emphasised secondary entry of this block.
      updateButton.classList.add("ui-btn--secondary");
    }
    servicesTools.append(updateGroup);
  }
  if (secondaryGroup) {
    secondaryGroup.classList.add("overview-services-secondary");
    servicesTools.append(secondaryGroup);
  }
  if (servicesTools.childNodes.length) servicesHeadRow.append(servicesHeading, servicesTools);
  else servicesHeadRow.append(servicesHeading);
  servicesBlock.append(servicesHeadRow);

  const imageNode = document.createElement("div");
  imageNode.className = "overview-image";
  const imageMark = document.createElement("span");
  imageMark.className = "overview-image__mark";
  imageMark.append(iconNode("container"));
  const imageCopy = document.createElement("span");
  imageCopy.className = "overview-image__copy";
  const imageName = document.createElement("span");
  imageName.className = "overview-mono";
  imageName.textContent = image.name;
  imageName.title = version;
  imageCopy.append(imageName);
  imageNode.append(imageMark, imageCopy, copyIconButton(version, "主镜像"));
  if (image.digest) {
    const digest = chip(image.digest.slice(0, 12));
    digest.className = "chip app-version";
    digest.title = version;
    imageNode.append(digest);
  }

  if (serviceViews.length) {
    const list = document.createElement("div");
    list.className = "overview-services";
    serviceViews.forEach((service) => {
      const item = document.createElement("article");
      item.className = "overview-service";
      item.dataset.metricService = service.name;
      const versionState = String(service.version_state || "").trim();
      if (versionState) item.dataset.versionState = versionState;

      // Tier 1: service identity + inline runtime/health state + image + policy notes + version flag
      const head = document.createElement("div");
      head.className = "overview-service-head";
      const identity = document.createElement("div");
      identity.className = "overview-service__identity";

      const titleRow = document.createElement("div");
      titleRow.className = "overview-service__title-row";
      const name = document.createElement("strong");
      name.textContent = service.name;
      titleRow.append(name);

      const runtimeRow = document.createElement("div");
      runtimeRow.className = "overview-service-runtime";
      const rtMeta = runtimeStateMeta(service.runtime_state, service.health, service.exit_code);
      if (rtMeta) {
        const rtBadge = document.createElement("span");
        rtBadge.className = "service-runtime-badge ui-badge";
        rtBadge.dataset.runtimeState = rtMeta.state;
        rtBadge.dataset.tone = rtMeta.tone;
        rtBadge.textContent = rtMeta.label;
        runtimeRow.append(rtBadge);
      } else if (appRuntimeUnavailable(app)) {
        const rtBadge = document.createElement("span");
        rtBadge.className = "service-runtime-badge ui-badge";
        rtBadge.dataset.runtimeState = "unknown";
        rtBadge.dataset.tone = "muted";
        rtBadge.textContent = "状态未知";
        runtimeRow.append(rtBadge);
      }
      const healthMeta = serviceHealthMeta(service.health);
      if (healthMeta) {
        const hBadge = document.createElement("span");
        hBadge.className = "service-health-badge ui-badge";
        hBadge.dataset.health = healthMeta.health;
        hBadge.dataset.tone = healthMeta.tone;
        hBadge.textContent = healthMeta.label;
        if (healthMeta.health === "healthy") hBadge.classList.add("ui-sr-only");
        runtimeRow.append(hBadge);
      }
      const rtText = String(service.runtime_text || "").trim();
      const exitDetail = service.exit_code && !rtText.includes(String(service.exit_code)) ? `退出码 ${service.exit_code}` : "";
      const summaryText = [rtText, exitDetail].filter(Boolean).join(" · ");
      if (summaryText) {
        const statusText = document.createElement("span");
        statusText.className = "service-runtime-text";
        statusText.textContent = summaryText;
        statusText.title = summaryText;
        runtimeRow.append(statusText);
      }
      if (runtimeRow.childNodes.length) titleRow.append(runtimeRow);
      identity.append(titleRow);

      const imageRow = document.createElement("div");
      imageRow.className = "overview-service__image-row";
      const imageNameNode = document.createElement("span");
      imageNameNode.className = "overview-mono";
      imageNameNode.textContent = service.image || service.tag || "未解析镜像";
      imageRow.append(imageNameNode);
      const serviceImage = service.image || service.tag || "";
      if (serviceImage) imageRow.append(copyIconButton(serviceImage, `镜像 ${service.name}`, "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm overview-service-copy"));
      const releaseUrl = service.release_url || (window.DockerAppCatalog ? window.DockerAppCatalog.releaseUrlForImage(serviceImage) : "");
      if (releaseUrl) {
        const relLink = document.createElement("a");
        relLink.className = "overview-release-link";
        relLink.href = releaseUrl;
        relLink.target = "_blank";
        relLink.rel = "noopener noreferrer";
        relLink.title = "查看上游镜像版本与发布说明";
        relLink.append(document.createTextNode("上游版本"), iconNode("external"));
        imageRow.append(relLink);
      }
      identity.append(imageRow);

      const tools = document.createElement("div");
      tools.className = "overview-service-tools";
      const latest = String(service.latest || "").trim();
      if (latest && latest !== service.tag) {
        const release = document.createElement("p");
        release.className = "service-policy-summary";
        release.textContent = `仓库最新：${latest}`;
        tools.append(release);
      }
      if (service.lock) {
        const currentPolicy = document.createElement("p");
        currentPolicy.className = "service-policy-summary";
        currentPolicy.textContent = `锁定：${service.lock}`;
        tools.append(currentPolicy);
      }
      const ignored = persistedIgnoredTags(service);
      if (ignored.length) {
        const ignoreLine = document.createElement("p");
        ignoreLine.className = "service-policy-summary";
        ignoreLine.textContent = `忽略：${ignored.join("、")}`;
        tools.append(ignoreLine);
      }
      const candidateTags = (service.candidates || []).map((candidate) => candidate.tag).filter(Boolean);
      if (candidateTags.length) {
        const candidates = document.createElement("p");
        candidates.className = "service-candidates";
        const label = document.createElement("span");
        label.textContent = "候选：";
        candidates.append(label);
        candidateTags.slice(0, 3).forEach((tag) => {
          const code = document.createElement("code");
          code.textContent = tag;
          candidates.append(code);
        });
        if (candidateTags.length > 3) {
          const more = document.createElement("span");
          more.textContent = `还有 ${candidateTags.length - 3} 个，在版本策略中选择`;
          candidates.append(more);
        }
        tools.append(candidates);
      }

      head.append(identity);
      const status = serviceImageStatus(service);
      if (status.text && status.state !== "ready") {
        const flag = document.createElement("p");
        flag.className = "overview-service-flag";
        flag.dataset.state = status.state;
        flag.textContent = status.text;
        head.append(flag);
      }
      item.append(head);

      // Inline diagnostic callout for unhealthy / exited / failing services
      const rawRtState = String(service.runtime_state || "").trim().toLowerCase();
      const rawHealth = String(service.health || "").trim().toLowerCase();
      const exitCode = Number(service.exit_code || 0);
      const isAttentionService = !appRuntimeUnavailable(app) && (
        rawRtState === "exited"
        || rawRtState === "dead"
        || rawRtState === "unhealthy"
        || rawRtState === "restarting"
        || rawHealth === "unhealthy"
        || exitCode !== 0
      );
      if (isAttentionService) {
        item.dataset.serviceHealth = "attention";
        const diag = document.createElement("div");
        diag.className = "overview-service-diag";
        diag.dataset.tone = (rawRtState === "restarting") ? "warning" : "danger";
        diag.setAttribute("role", "status");
        const diagCopy = document.createElement("div");
        diagCopy.className = "overview-service-diag__copy";
        diagCopy.append(iconNode("alert"));
        const diagText = document.createElement("div");
        const diagTitle = document.createElement("strong");
        if (rawHealth === "unhealthy" || rawRtState === "unhealthy") {
          diagTitle.textContent = "健康检查未通过";
        } else if (rawRtState === "restarting") {
          diagTitle.textContent = "容器正在重启循环";
        } else if (exitCode !== 0) {
          diagTitle.textContent = `容器异常退出（退出码 ${exitCode}）`;
        } else if (rawRtState === "dead") {
          diagTitle.textContent = "容器处于故障状态";
        } else {
          diagTitle.textContent = "容器已退出运行";
        }
        diagText.append(diagTitle);
        if (summaryText) {
          const detailLine = document.createElement("span");
          detailLine.className = "overview-service-diag__detail";
          detailLine.textContent = summaryText;
          diagText.append(detailLine);
        }
        diagCopy.append(diagText);
        const diagLogs = document.createElement("button");
        diagLogs.type = "button";
        diagLogs.className = "ui-btn ui-btn--danger-soft ui-btn--sm overview-service-diag__cta";
        diagLogs.append(iconNode("terminal"), document.createTextNode("查看日志"));
        diagLogs.addEventListener("click", () => { if (!busy) openServiceLogs(service.name); });
        diag.append(diagCopy, diagLogs);
        item.append(diag);
      }

      // Tier 2: aligned CPU / MEM / Net / Block / PIDs metrics strip
      if (typeof renderServiceStatsRow === "function") {
        const statsBar = renderServiceStatsRow(app, service.name);
        if (statsBar) item.append(statsBar);
      }

      // Tier 3: cleanly separated primary operational actions vs secondary/destructive actions
      item.append(renderDetailServiceActionBar(app, service, nodeOperable, {
        notes: tools,
        onPolicy: () => saveServicePolicy(app, service.name),
      }));
      list.append(item);
    });
    servicesBlock.append(list);
  } else {
    const imageCard = document.createElement("div");
    imageCard.className = "overview-image-card";
    imageCard.append(imageNode);
    const serviceCopy = document.createElement("p");
    serviceCopy.className = "service-policy-summary";
    serviceCopy.textContent = `服务：${services.length ? services.join(" · ") : app.id}`;
    imageCard.append(serviceCopy);
    servicesBlock.append(imageCard);
  }
  if (!actionFor("rollback")) {
    const history = document.createElement("p");
    history.className = "hint rollback-unavailable";
    history.textContent = "当前没有可用的回滚操作；有上一部署记录且节点可执行时才能回滚。";
    servicesBlock.append(history);
  }
  mainColumn.append(servicesBlock);

  const maintain = addBlock("配置与维护", mainColumn, "edit");
  rows(maintain).remove();
  const run = addBlock("运行参数", railColumn, "pulse");
  if (app.runtime_summary) addRow(rows(run), "容器状态", app.runtime_summary);
  if (restart) addRow(rows(run), "重启策略", restart);
  if (user) addRow(rows(run), "容器用户", user);
  addRow(rows(run), "自动更新", app.auto_update === true ? "已开启" : "默认关闭");
  if (hasUpdate) addRow(rows(run), "更新", "镜像有新版本");
  const configActions = document.createElement("div");
  configActions.className = "overview-config-actions";
  if (typeof openQuickConfigDrawer === "function") {
    const quickCfgBtn = document.createElement("button");
    quickCfgBtn.type = "button";
    quickCfgBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
    quickCfgBtn.dataset.action = "quick-config";
    quickCfgBtn.append(iconNode("edit"), document.createTextNode("快捷配置"));
    quickCfgBtn.disabled = busy || !nodeOperable;
    quickCfgBtn.addEventListener("click", () => { if (!busy) openQuickConfigDrawer(app); });
    configActions.append(quickCfgBtn);
  }
  if (typeof openRevisionsDrawer === "function") {
    const revBtn = document.createElement("button");
    revBtn.type = "button";
    revBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
    revBtn.dataset.action = "revisions";
    revBtn.append(iconNode("pulse"), document.createTextNode("版本历史"));
    revBtn.addEventListener("click", () => { if (!busy) openRevisionsDrawer(app); });
    configActions.append(revBtn);
  }
  const lintBtn = document.createElement("button");
  lintBtn.type = "button";
  lintBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
  lintBtn.dataset.action = "compose-lint";
  lintBtn.append(iconNode("shield"), document.createTextNode("配置体检"));
  lintBtn.addEventListener("click", () => {
    if (busy) return;
    setDetailSection("compose");
    const preflightEl = document.querySelector("#compose-preflight");
    if (preflightEl && typeof preflightEl.scrollIntoView === "function") {
      requestAnimationFrame(() => preflightEl.scrollIntoView({ block: "nearest" }));
    }
  });
  configActions.append(lintBtn);
  const cloneBtn = document.createElement("button");
  cloneBtn.type = "button";
  cloneBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
  cloneBtn.dataset.action = "clone";
  cloneBtn.append(iconNode("copy"), document.createTextNode("克隆应用"));
  cloneBtn.disabled = busy || !(agentsCache.some((item) => isAgentOnline(item)) || (!isFleetMode() && agentOnline && engineReady));
  cloneBtn.addEventListener("click", () => { if (!busy) openCloneApp(app); });
  const exportYamlBtn = document.createElement("button");
  exportYamlBtn.type = "button";
  exportYamlBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
  exportYamlBtn.dataset.action = "export-compose";
  exportYamlBtn.append(iconNode("download"), document.createTextNode("导出 compose.yaml"));
  exportYamlBtn.addEventListener("click", () => { if (!busy) exportAppCompose(app); });
  const exportEnvBtn = document.createElement("button");
  exportEnvBtn.type = "button";
  exportEnvBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
  exportEnvBtn.dataset.action = "export-env";
  exportEnvBtn.append(iconNode("download"), document.createTextNode("导出 .env"));
  exportEnvBtn.addEventListener("click", () => { if (!busy) exportAppEnv(app); });
  configActions.append(cloneBtn, exportYamlBtn, exportEnvBtn);
  if (typeof openBundleExportDialog === "function") {
    const bundleBtn = document.createElement("button");
    bundleBtn.type = "button";
    bundleBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
    bundleBtn.dataset.action = "export-bundle";
    bundleBtn.append(iconNode("download"), document.createTextNode("导出配置包"));
    bundleBtn.addEventListener("click", () => { if (!busy) openBundleExportDialog(app); });
    configActions.append(bundleBtn);
  }
  if (typeof openMigrateWizard === "function") {
    const migrateBtn = document.createElement("button");
    migrateBtn.type = "button";
    migrateBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
    migrateBtn.dataset.action = "migrate";
    migrateBtn.append(iconNode("route"), document.createTextNode("迁移至其他节点"));
    const migrateAvail = typeof getMigrationAvailability === "function"
      ? getMigrationAvailability(app)
      : { available: false, reason: "需要至少一台其他在线节点才可执行跨节点迁移。" };
    migrateBtn.disabled = busy || !nodeOperable || !migrateAvail.available;
    if (!migrateAvail.available && migrateAvail.reason) {
      migrateBtn.title = migrateAvail.reason;
    }
    migrateBtn.addEventListener("click", () => { if (!busy) openMigrateWizard(app); });
    configActions.append(migrateBtn);
  }
  maintain.append(configActions);

  const net = addBlock("HTTP 入口", railColumn, "globe");
  if (app.rules_error) addRow(rows(net), "读取状态", app.rules_error);
  if (rules.length) {
    const list = document.createElement("div");
    list.className = "overview-links";
    rules.forEach((rule) => {
      const domain = String(rule.domain || "").trim();
      const openURL = rule.enabled === false ? "" : firstEnabledRuleURL({ rules: [rule] });
      const entry = document.createElement("div");
      entry.className = "overview-rule";
      entry.dataset.enabled = rule.enabled === false ? "false" : "true";
      const mark = document.createElement("span");
      mark.className = "overview-rule__icon";
      mark.append(iconNode("globe"));
      entry.append(mark);
      if (openURL) {
        const link = document.createElement("a");
        link.href = openURL;
        link.target = "_blank";
        link.rel = "noopener noreferrer";
        link.className = "http-rule-open";
        link.textContent = displayHost(openURL) || domain || openURL;
        entry.append(link);
      } else {
        const span = document.createElement("span");
        span.className = "overview-rule__domain";
        span.textContent = domain ? `${domain}${rule.enabled === false ? "（已停用）" : ""}` : "未命名入口";
        entry.append(span);
      }
      list.append(entry);
    });
    addRow(rows(net), "域名", "", { node: list, wide: true });
  } else if (!app.rules_error) {
    addRow(rows(net), "域名", "未配置 HTTP 入口");
  }

  const store = addBlock("存储", railColumn, "database");
  const mounts = Array.isArray(app.mounts) && app.mounts.length
    ? app.mounts
    : volumes.map((volume) => ({ source: volume.source, target: volume.target, kind: "" }));
  const mountKindLabel = (kind) => (kind === "relative" ? "工作区" : kind === "named" ? "命名卷" : kind === "host" ? "宿主机" : "");
  if (mounts.length) {
    const list = document.createElement("ul");
    list.className = "overview-mounts";
    mounts.forEach((mount) => {
      const item = document.createElement("li");
      const src = document.createElement("span");
      src.className = "overview-mono";
      src.textContent = mount.source;
      item.append(src);
      if (mount.target) {
        const arrow = document.createElement("span");
        arrow.className = "overview-arrow";
        arrow.textContent = "→";
        const dst = document.createElement("span");
        dst.className = "overview-mono";
        dst.textContent = mount.target;
        item.append(arrow, dst);
      }
      const kindText = mountKindLabel(mount.kind);
      if (kindText) {
        const tag = document.createElement("span");
        tag.className = "overview-mount-kind";
        tag.dataset.kind = mount.kind;
        tag.textContent = kindText;
        item.append(tag);
      }
      list.append(item);
    });
    addRow(rows(store), "数据卷", "", { node: list, wide: true });
  } else {
    addRow(rows(store), "数据卷", "无数据卷");
  }

  const backup = app.backup || null;
  const records = Array.isArray(app.backups) ? app.backups : [];
  const repositories = Array.isArray(backup?.repositories) ? backup.repositories : [];
  const defaultRepo = repositories.find((repo) => repo.id === backup?.default_repository_id)
    || repositories.find((repo) => repo.is_default)
    || repositories[0]
    || null;
  const backupBlock = addBlock("备份摘要", railColumn, "database");
  const poolSummary = !backup
    ? "备份服务不可用"
    : repositories.length
      ? `${repositories.length} 个 S3 仓库${defaultRepo ? `（默认：${defaultRepo.name || defaultRepo.id}）` : ""}`
      : "未配置 S3 仓库";
  addRow(rows(backupBlock), "仓库池", poolSummary);
  addRow(rows(backupBlock), "快照", app.backups_error ? "读取失败" : `${records.length} 条`);
  const latestBackup = records[0] || null;
  addRow(rows(backupBlock), "最近", latestBackup
    ? `${formatBackupTime(latestBackup.created)} · ${formatBackupSize(latestBackup.size_bytes)}`
    : app.backups_error ? "读取失败" : "还没有备份记录");
  const backupActions = document.createElement("div");
  backupActions.className = "overview-backup-actions";
  const manageBackups = document.createElement("button");
  manageBackups.type = "button";
  manageBackups.className = "ui-btn ui-btn--secondary ui-btn--sm overview-backup-link";
  manageBackups.textContent = "管理备份";
  manageBackups.addEventListener("click", () => { if (!busy) setDetailSection("backup"); });
  backupActions.append(manageBackups);
  if (backup && repositories.length === 0) {
    const setupRepo = document.createElement("button");
    setupRepo.type = "button";
    setupRepo.className = "ui-btn ui-btn--ghost ui-btn--sm";
    setupRepo.textContent = "配置 S3 仓库";
    setupRepo.addEventListener("click", () => { if (!busy) openBackupCenter("repos"); });
    backupActions.append(setupRepo);
  }
  backupBlock.append(backupActions);

  overviewPanel.append(sheet);

  if (dangerGroup) {
    const danger = document.createElement("section");
    danger.className = "overview-danger";
    danger.setAttribute("aria-label", "危险区");
    const dangerCopy = document.createElement("div");
    dangerCopy.className = "overview-danger__copy";
    const dangerTitle = document.createElement("h3");
    dangerTitle.textContent = "危险区";
    const dangerText = document.createElement("p");
    dangerText.className = "overview-danger-copy";
    dangerText.textContent = "删除会先清理关联 HTTP 入口，再停止容器并删除应用工作区，且无法撤销。";
    dangerCopy.append(dangerTitle, dangerText);
    danger.append(dangerCopy, dangerGroup);
    overviewPanel.append(danger);
  }
};
const runHTTPAction = async (app, action, body, form) => {
  if (isScopeBusy("http") || (!isFleetMode() && selectedAgentID !== app.agent_id) || !isAppNodeReady(app)) return;
  const deleting = action === "http-rule-delete";
  const trigger = document.activeElement;
  setScopeBusy("http", httpPanel, true);
  busyFocusTarget = trigger;
  try {
    const target = deleting ? body.domain : `${body.domain} → 发布端口 ${body.port}`;
    if (!(await askConfirm({
      title: deleting ? "删除入口" : "添加入口",
      body: `节点 ${agentDisplayName(effectiveAgentFor(app)) || app.agent_id || ""} · 应用 ${app.id}\n${target}\n${deleting ? "删除后此入口停止提供访问。" : "确认将此域名绑定到所选发布端口。"}取消不会更改规则。`,
      confirm: deleting ? "删除" : "创建", cancel: "取消", danger: deleting,
    }))) { showStatus("已取消，规则未更改。", false); return; }
    const payload = deleting ? {rule_ref:body.rule_ref} : {domain:body.domain,port:body.port};
    await sendPluginJSON(`api/apps/${encodeURIComponent(app.id)}/${action}`, payload);
    form?.reset();
    const message = deleting ? "已删除 HTTP 规则。" : "已创建 HTTP 规则。";
    showStatus(message, false);
    try {
      if (await renderWorkspace() === false) throw new Error("入口或应用信息未能刷新");
      showStatus(message, false);
    } catch (error) { showStatus(`${message}但页面刷新失败：${error.message}`, true, "partial"); }
  } catch (error) {
    const feedback = httpPanel.querySelector("#http-feedback");
    if (feedback) { feedback.hidden = false; feedback.textContent = error.message; }
    showStatus(error.message, true);
  } finally { setScopeBusy("http", httpPanel, false); }
};

// R8: the domain and port are checked next to their own fields, so an invalid
// entry never reaches the host and a host failure keeps the typed values.
const ingressDomainProblem = (value) => {
  const raw = String(value || "").trim();
  if (!raw) return "请填写入口域名，例如 app.example.com。";
  if (/\s/.test(raw)) return "入口域名不能包含空格。";
  const lower = raw.toLocaleLowerCase();
  let host = raw;
  if (lower.startsWith("https://")) host = raw.slice(8);
  else if (lower.startsWith("http://")) host = raw.slice(7);
  else if (raw.includes("://")) return "入口域名只支持 http:// 或 https:// 前缀。";
  host = host.split(/[/?#]/, 1)[0];
  if (!host) return "请填写入口域名，例如 app.example.com。";
  if (host.includes("@")) return "入口域名不能包含账号信息。";
  if (host.length > 253) return "入口域名过长，最多 253 个字符。";
  if (/^\[[0-9a-fA-F:.]+\](?::\d+)?$/.test(host)) return "";
  const hostName = host.split(":")[0];
  const labels = hostName.split(".");
  const valid = hostName.length > 0 && hostName.length <= 253 && labels.every((label) => /^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$/i.test(label));
  if (!valid) return "入口域名格式不正确，例如 app.example.com。";
  return "";
};

const renderHTTP = (app) => {
  if (!httpPanel) return;
  const owner = `${app.agent_id}/${app.id}`;
  const draft = httpPanel.dataset.owner === owner ? {
    domain:httpPanel.querySelector('input[name="domain"]')?.value || "",
    port:httpPanel.querySelector('select[name="port"]')?.value || "",
  } : null;
  httpPanel.replaceChildren();
  httpPanel.dataset.owner = owner;
  const ports = appPorts(app);
  const rules = Array.isArray(app.rules) ? app.rules : [];

  const head = document.createElement("div");
  head.className = "section-head";
  const headCopy = document.createElement("div");
  const kicker = document.createElement("p");
  kicker.className = "section-kicker";
  kicker.textContent = "INGRESS";
  const title = document.createElement("h3");
  title.textContent = "HTTP 入口";
  const headCopyLine = document.createElement("p");
  headCopyLine.className = "section-copy";
  headCopyLine.textContent = "每个域名绑定一个已发布端口，规则可以单独打开、复制或删除。";
  headCopy.append(kicker, title, headCopyLine);
  const retry = actionButton({id:"refresh-http"}, "ui-btn ui-btn--secondary ui-btn--sm", "刷新入口");
  retry.prepend(iconNode("refresh"));
  retry.addEventListener("click", () => { if (!busy) showDetail(app.id, "http"); });
  head.append(headCopy, retry);
  httpPanel.append(head);

  const feedback = document.createElement("p");
  feedback.id = "http-feedback";
  feedback.className = "resource-error";
  feedback.setAttribute("role", "alert");
  feedback.textContent = app.rules_error || "";
  feedback.hidden = !app.rules_error;
  httpPanel.append(feedback);

  if (rules.length) {
    const ruleList = document.createElement("ul");
    ruleList.className = "http-rules";
    rules.forEach((rule) => {
      const item = document.createElement("li");
      item.dataset.ruleRef = rule.ref || "";
      item.dataset.enabled = rule.enabled === false ? "false" : "true";
      const mark = document.createElement("span");
      mark.className = "http-rule-mark";
      mark.append(iconNode(rule.enabled === false ? "close" : "globe"));
      const main = document.createElement("div");
      main.className = "http-rule-main";
      const identity = document.createElement("div");
      identity.className = "http-rule-identity";
      const label = document.createElement("strong");
      label.textContent = rule.domain || "未命名入口";
      identity.append(label);
      const backendPort = backendPortFromRule(rule);
      if (backendPort) identity.append(chip(`发布端口 ${backendPort}`));
      const state = chip(rule.enabled === false ? "已停用" : "已启用");
      state.dataset.state = rule.enabled === false ? "off" : "on";
      identity.append(state);
      main.append(identity);
      const openURL = publicURLFromRule(rule);
      const target = document.createElement("p");
      target.className = "http-rule-target";
      target.textContent = openURL ? `访问目标：${openURL}` : "已停用，不提供访问链接";
      main.append(target);
      const actions = document.createElement("div");
      actions.className = "http-rule-actions";
      if (openURL) {
        const link = document.createElement("a");
        link.className = "http-rule-open";
        link.href = openURL;
        link.target = "_blank";
        link.rel = "noopener noreferrer";
        link.textContent = "打开";
        actions.append(link);
      }
      if (rule.domain) actions.append(copyIconButton(rule.domain, "入口域名"));
      if (rule.ref) {
        const deleteRule = actionButton({id:"delete-http"}, "ui-btn ui-btn--danger-soft ui-btn--sm", "删除");
        if (isFleetMode() && !isAppNodeReady(app)) {
          deleteRule.disabled = true;
          deleteRule.title = "目标节点离线或未就绪，写操作已禁用";
        }
        deleteRule.addEventListener("click", () => runHTTPAction(app, "http-rule-delete", {rule_ref:rule.ref,domain:rule.domain || rule.ref}));
        actions.append(deleteRule);
      }
      item.append(mark, main, actions);
      ruleList.append(item);
    });
    httpPanel.append(ruleList);
  } else if (!app.rules_error) {
    const empty = document.createElement("p");
    empty.className = "http-empty";
    empty.append(iconNode("globe"));
    empty.append(document.createTextNode("还没有 HTTP 入口。配置域名后可从外网访问这个应用。"));
    httpPanel.append(empty);
  }

  if (ports.length) {
    const form = document.createElement("form");
    form.className = "http-form";
    form.id = "http-rule-form";
    // Field-level messages replace the browser bubble so the reason stays next
    // to the control it belongs to.
    form.noValidate = true;
    const formCopy = document.createElement("div");
    formCopy.className = "http-form-copy";
    const formTitle = document.createElement("p");
    formTitle.className = "http-form-title";
    formTitle.textContent = "添加入口";
    const formHint = document.createElement("p");
    formHint.className = "hint";
    formHint.textContent = "把域名绑定到一个已发布端口。保存后会创建宿主 HTTP 规则。";
    formCopy.append(formTitle, formHint);
    const portField = document.createElement("div");
    portField.className = "ui-field";
    const portLabel = document.createElement("label");
    portLabel.textContent = "发布端口";
    portLabel.htmlFor = "http-rule-port";
    const portSelect = document.createElement("select");
    portSelect.className = "ui-select";
    portSelect.id = "http-rule-port";
    portSelect.name = "port";
    ports.forEach((port) => {
      const option = document.createElement("option");
      option.value = String(port); option.textContent = String(port);
      portSelect.append(option);
    });
    if (draft && ports.some((port) => String(port) === draft.port)) portSelect.value = draft.port;
    portField.append(portLabel, portSelect);
    const domainField = document.createElement("div");
    domainField.className = "ui-field";
    const domainLabel = document.createElement("label");
    domainLabel.textContent = "入口域名";
    domainLabel.htmlFor = "http-rule-domain";
    const domain = document.createElement("input");
    domain.className = "ui-input";
    domain.id = "http-rule-domain";
    domain.name = "domain";
    domain.required = true;
    domain.autocomplete = "off";
    domain.spellcheck = false;
    domain.placeholder = "app.example.com";
    domain.value = draft?.domain || "";
    domainField.append(domainLabel, domain);
    const submit = document.createElement("button");
    submit.type = "submit";
    submit.className = "ui-btn ui-btn--sm";
    submit.textContent = "添加入口";
    submit.prepend(iconNode("plus"));
    const httpWritable = !isFleetMode() || isAppNodeReady(app);
    if (!httpWritable) {
      portSelect.disabled = true;
      domain.disabled = true;
      submit.disabled = true;
      submit.title = "目标节点离线或未就绪，写操作已禁用";
    }
    const fields = document.createElement("div");
    fields.className = "http-form-fields";
    fields.append(portField, domainField, submit);
    form.append(formCopy, fields);
    domain.addEventListener("input", () => clearFieldFeedback(domain));
    form.addEventListener("submit", (event) => {
      event.preventDefault();
      if (busy || !isAppNodeReady(app)) return;
      clearFormFieldFeedback(form);
      const problem = ingressDomainProblem(domain.value);
      if (problem) {
        showFieldFeedback(domain, problem);
        domain.focus();
        return;
      }
      const chosen = String(portSelect.value || "");
      if (!ports.some((port) => String(port) === chosen)) {
        showFieldFeedback(portSelect, "请选择一个已发布的端口。");
        portSelect.focus();
        return;
      }
      runHTTPAction(app, "http-rule", {domain:domain.value.trim(),port:Number(chosen)}, form);
    });
    httpPanel.append(form);
  } else {
    const hint = document.createElement("p");
    hint.className = "hint http-no-ports";
    hint.textContent = "没有发布端口，暂不能添加入口。";
    httpPanel.append(hint);
  }
};
const formatBackupSize = (size) => {
  const value = Number(size);
  if (!Number.isFinite(value) || value < 0) return "";
  if (value < 1024) return `${value} B`;
  if (value < 1024 ** 2) return `${(value / 1024).toFixed(1)} KiB`;
  if (value < 1024 ** 3) return `${(value / 1024 ** 2).toFixed(1)} MiB`;
  return `${(value / 1024 ** 3).toFixed(2)} GiB`;
};

const formatCompactTime = (input, { seconds = false, timeOnly = false } = {}) => {
  if (input === null || input === undefined || input === "") return "";
  let d = null;
  if (input instanceof Date) {
    d = input;
  } else {
    const ts = parseAgentTime(input);
    d = ts ? new Date(ts) : new Date(input);
  }
  if (!d || Number.isNaN(d.getTime())) return String(input || "");
  const pad = (n) => String(n).padStart(2, "0");
  const hh = pad(d.getHours());
  const mm = pad(d.getMinutes());
  const ss = pad(d.getSeconds());
  const timePart = seconds ? `${hh}:${mm}:${ss}` : `${hh}:${mm}`;
  if (timeOnly) return timePart;
  const yyyy = d.getFullYear();
  const mo = pad(d.getMonth() + 1);
  const dd = pad(d.getDate());
  return `${yyyy}-${mo}-${dd} ${timePart}`;
};
window.DockerAppFormatCompactTime = formatCompactTime;

const formatBackupTime = (created) => formatCompactTime(created);
