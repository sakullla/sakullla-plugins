// Activity & Tasks view + Non-blocking Bottom-Right #task-dock (R6, R8, R11, R12)
// for docker-app v0.5.0.
(() => {
  const TERMINAL_STATUSES = new Set(["succeeded", "failed", "skipped", "canceled"]);

  const KIND_LABELS = {
    "backup.run": "备份",
    "backup.prune": "快照清理",
    "backup.restore": "恢复",
    "apps.batch": "批量操作",
    "app.deploy": "部署",
    "app.start": "启动",
    "app.stop": "停止",
    "app.restart": "重启",
    "app.delete": "删除",
    "app.update": "镜像更新",
    "app.rollback": "回滚",
    "app.migrate": "跨节点迁移",
    "auto.update": "自动更新",
    "service.action": "单服务操作",
    "disk.cleanup": "磁盘清理",
    "node.image.remove": "移除镜像",
    "unmanaged.stop": "停止旧容器",
    "automation.check": "更新巡检",
    "scheduled.backup": "定时备份",
    "notification.send": "告警通知",
  };

  const SOURCE_LABELS = {
    manual: "手动",
    schedule: "定时调度",
    system: "系统",
  };

  const STATUS_LABELS = {
    queued: "排队中",
    running: "进行中",
    succeeded: "成功",
    failed: "失败",
    skipped: "已跳过",
    canceled: "已取消",
  };

  const STAGE_LABELS = {
    queued: "排队中",
    running: "执行中",
    completed: "已完成",
    done: "已完成",
    succeeded: "已完成",
    failed: "执行失败",
    skipped: "已跳过",
    canceled: "已取消",
    cancelled: "已取消",
    canceling: "正在取消",
    preparing: "准备中",
    starting: "正在创建并启动容器",
    validating: "校验配置与节点",
    stopping: "暂停应用",
    restarting: "恢复启动应用",
    archiving: "归档数据卷",
    packing: "打包归档",
    uploading: "上传至 S3 仓库",
    downloading: "从 S3 下载快照",
    metadata: "写入快照元数据",
    recording: "保存备份记录",
    restoring: "恢复工作区与数据卷",
    adopting: "应用配置并启动",
    syncing: "同步应用状态",
    pruning: "清理过期快照",
    checking: "检查镜像更新",
    pulling: "拉取新镜像",
    recreating: "重建服务容器",
    "pre-backup": "更新前自动备份",
    "delete-after-rules": "清理入口规则与资源",
    "batch-start": "批量启动中",
    "batch-stop": "批量停止中",
    "batch-restart": "批量重启中",
    "batch-update": "批量更新中",
    "batch-backup": "批量备份中",
    preflight: "迁移前预检",
    backup: "创建源节点快照",
    restore: "目标节点恢复启动",
    switch_ingress: "切换 HTTP 入口",
    stop_source: "停止源节点旧应用",
  };

  const ACTION_VERBS = {
    start: "启动",
    stop: "停止",
    restart: "重启",
    recreate: "重建",
    update: "更新",
    backup: "备份",
  };

  const localizeStage = (rawStage) => {
    const text = String(rawStage || "").trim();
    if (!text) return "";
    const key = text.toLowerCase();
    if (Object.prototype.hasOwnProperty.call(STAGE_LABELS, key)) {
      return STAGE_LABELS[key];
    }
    const batchMatch = key.match(/^batch-([a-z]+)$/);
    if (batchMatch && ACTION_VERBS[batchMatch[1]]) {
      return `批量${ACTION_VERBS[batchMatch[1]]}中`;
    }
    return text;
  };

  const localizeReasonToken = (reason) => {
    const text = String(reason || "").trim();
    if (!text) return "";
    const delayMatch = text.match(/^(?:delay[_ ]guard)[_ ](\d+)h$/i);
    if (delayMatch) return `延迟防雷 ${delayMatch[1]} 小时`;
    if (/^major[_ ]version[_ ]bump$/i.test(text)) return "主版本跨度需人工确认";
    if (/^outside[_ ]window$/i.test(text)) return "不在维护时间窗内";
    if (/^auto[_ ]update[_ ]disabled$/i.test(text)) return "应用未开启自动更新";
    return text;
  };

  const localizeActivitySummary = (rawSummary, rec = null, resolveAppName = null) => {
    const text = String(rawSummary || "").trim();
    const mapApp = (id) => (typeof resolveAppName === "function" && id ? resolveAppName(id) : id);
    if (!text) {
      return (rec && (KIND_LABELS[rec.kind] || rec.kind)) || "—";
    }
    const lower = text.toLowerCase();
    if (lower === "background task") return "后台任务";
    if (lower === "completed" || lower === "succeeded") return "已完成";
    if (lower === "failed") return "失败";
    if (lower === "skipped") return "已跳过";
    if (lower === "canceled" || lower === "cancelled") return "已取消";
    if (lower === "check & apply safe image updates" || lower === "check and apply safe image updates") {
      return "巡检并应用安全镜像更新";
    }

    let m = text.match(/^Backup\s+([^\s]+)\s+to\s+(.+)$/i);
    if (m) return `备份 ${mapApp(m[1])} 至 ${m[2]}`;

    m = text.match(/^Restore\s+([^\s]+)\s+from\s+(.+)$/i);
    if (m) return `从 ${m[2]} 恢复 ${mapApp(m[1])}`;

    m = text.match(/^Deploy\s+([^\s]+)\s+(completed|failed|canceled|cancelled)$/i);
    if (m) {
      const st = m[2].toLowerCase();
      const suffix = st === "completed" ? "部署完成" : st === "failed" ? "部署失败" : "部署已取消";
      return `应用 ${mapApp(m[1])} ${suffix}`;
    }

    m = text.match(/^Scheduled backup\s+([^\s]+)\s+(completed|failed|skipped)$/i);
    if (m) {
      const st = m[2].toLowerCase();
      const suffix = st === "completed" ? "已完成" : st === "failed" ? "失败" : "已跳过";
      return `定时备份 ${mapApp(m[1])} ${suffix}`;
    }

    m = text.match(/^Auto update\s+([^\s]+)\s+skipped(?:\s*\(([^)]+)\))?$/i);
    if (m) {
      const reason = m[2] ? localizeReasonToken(m[2]) : "";
      return reason ? `自动更新 ${mapApp(m[1])} 已跳过（${reason}）` : `自动更新 ${mapApp(m[1])} 已跳过`;
    }

    m = text.match(/^Auto update\s+([^\s]+)\s+(completed|applied|failed)$/i);
    if (m) {
      const st = m[2].toLowerCase();
      const suffix = st === "failed" ? "失败" : st === "applied" ? "已应用" : "已完成";
      return `自动更新 ${mapApp(m[1])} ${suffix}`;
    }

    m = text.match(/^Removed unused image\s+(.+)$/i);
    if (m) return `已移除未使用镜像 ${m[1]}`;

    m = text.match(/^Batch\s+(start|stop|restart|update|backup)\s*\((\d+)\)$/i);
    if (m) {
      const verb = ACTION_VERBS[m[1].toLowerCase()] || m[1];
      return `批量${verb}（${m[2]} 个应用）`;
    }

    m = text.match(/^([A-Za-z0-9_.-]+)\s+(start|stop|restart|recreate)$/i);
    if (m) {
      const verb = ACTION_VERBS[m[2].toLowerCase()] || m[2];
      return `服务 ${m[1]} ${verb}`;
    }

    return text;
  };

  const statusBadgeClass = (status) => {
    if (status === "succeeded") return "ui-badge ui-badge--success";
    if (status === "failed") return "ui-badge ui-badge--danger";
    if (status === "running" || status === "queued") return "ui-badge ui-badge--primary";
    if (status === "skipped" || status === "canceled") return "ui-badge ui-badge--warning";
    return "ui-badge";
  };

  const taskLabel = (task) => {
    if (task.status === "failed" && task.items?.some((item) => item.status === "succeeded")) return "部分失败";
    return STATUS_LABELS[task.status] || task.status || "—";
  };

  const addProgress = (container, badge, task) => {
    // Deployment snapshots carry phase estimates, never measured completion.
    if (task.kind === "app.deploy") return;
    const pct = task.progress;
    if (!Number.isFinite(pct) || pct < 0 || pct > 100) return;
    if (!TERMINAL_STATUSES.has(task.status)) badge.append(` · ${pct}%`);
    const bar = document.createElement("div");
    bar.className = "task-dock-progress";
    bar.setAttribute("aria-hidden", "true");
    const fill = document.createElement("div");
    fill.className = "task-dock-progress__fill";
    fill.dataset.status = task.status;
    fill.style.width = `${pct}%`;
    bar.append(fill);
    container.append(bar);
  };

  const formatDuration = (ms) => {
    const n = Number(ms || 0);
    if (!Number.isFinite(n) || n <= 0) return "—";
    if (n < 1000) return `${n}ms`;
    const sec = Math.round(n / 100) / 10;
    if (sec < 60) return `${sec}s`;
    const min = Math.floor(sec / 60);
    const rem = Math.round(sec % 60);
    return `${min}m ${rem}s`;
  };

  const isCompactViewport = () => Boolean(
    typeof window !== "undefined" && window.matchMedia && window.matchMedia("(max-width: 420px)").matches,
  );

  const createActivityView = (deps) => {
    const {
      sectionRoot,
      dockRoot,
      navBadge,
      panelJSON,
      sendPluginJSON,
      showStatus,
      formatTime,
      getApps,
      resolveAgentName,
      onOpenActivitySection,
      onOpenDeployTask,
      onFreshness,
    } = deps;

    const searchInput = sectionRoot?.querySelector("#activity-search") || null;
    const statusFilter = sectionRoot?.querySelector("#activity-filter-status") || null;
    const sourceFilter = sectionRoot?.querySelector("#activity-filter-source") || null;
    const kindFilter = sectionRoot?.querySelector("#activity-filter-kind") || null;
    const refreshBtn = sectionRoot?.querySelector("#activity-refresh") || null;
    const activeListEl = sectionRoot?.querySelector("#activity-active-list") || null;
    const historyBodyEl = sectionRoot?.querySelector("#activity-history-body") || null;
    const historyEmptyEl = sectionRoot?.querySelector("#activity-empty") || null;

    const dockHeaderBtn = dockRoot?.querySelector("#task-dock-toggle") || null;
    const dockTitleEl = dockRoot?.querySelector("#task-dock-title") || null;
    const dockBodyEl = dockRoot?.querySelector("#task-dock-body") || null;
    const dockListEl = dockRoot?.querySelector("#task-dock-list") || null;
    const dockClearBtn = dockRoot?.querySelector("#task-dock-clear") || null;
    const dockAllBtn = dockRoot?.querySelector("#task-dock-all") || null;

    let sectionActive = false;
    let activeTasks = [];
    let historyRecords = [];
    let dockTasks = new Map();
    let callbacks = new Map();
    let expandedRecords = new Set();
    let dockCollapsed = isCompactViewport();
    let dockUserToggled = false;
    let pollTimer = 0;
    let pollInFlight = false;
    let pollFailures = 0;
    let pollQueued = false;
    const changedDuringPoll = new Set();
    const cancelPending = new Set();
    const readFeedback = document.createElement("p");
    readFeedback.className = "hint";
    readFeedback.setAttribute("role", "status");
    readFeedback.hidden = true;
    activeListEl?.before(readFeedback);

    const resolveAppDisplayName = (appID) => {
      if (!appID) return "";
      const list = typeof getApps === "function" ? (getApps() || []) : [];
      const found = list.find((a) => a && a.id === appID);
      return found?.meta?.display_name || found?.name || appID;
    };

    const formatTimestamp = (ts, seconds = true) => {
      if (!ts) return "—";
      if (typeof formatTime === "function") return formatTime(ts, { seconds });
      return String(ts);
    };

    const clearPollTimer = () => {
      if (pollTimer) {
        clearTimeout(pollTimer);
        pollTimer = 0;
      }
    };

    const isTerminal = (status) => TERMINAL_STATUSES.has(String(status || ""));

    const hasActiveTasks = () => {
      for (const task of dockTasks.values()) {
        if (!isTerminal(task.status)) return true;
      }
      return activeTasks.some((t) => !isTerminal(t.status));
    };

    const syncNavBadge = () => {
      if (!navBadge) return;
      const count = activeTasks.filter((t) => !isTerminal(t.status)).length;
      navBadge.textContent = String(count);
      navBadge.hidden = count === 0;
    };

    const isCanceling = (task) => task.stage === "canceling" || cancelPending.has(task.id);

    const cancelTask = async (taskID) => {
      if (!taskID || cancelPending.has(taskID)) return;
      cancelPending.add(taskID);
      renderDock();
      if (sectionActive) renderSection();
      try {
        await sendPluginJSON(`api/tasks/${encodeURIComponent(taskID)}/cancel`, {});
        showStatus("已请求取消后台任务。", false);
      } catch (err) {
        cancelPending.delete(taskID);
        renderDock();
        if (sectionActive) renderSection();
        showStatus(err.message || "取消任务失败", true);
      } finally {
        await fetchActivities({ includeDockPoll: true });
      }
    };

    const addCancelAction = (actions, task, variant) => {
      if (!task.id || isTerminal(task.status) || (!task.cancelable && !isCanceling(task))) return;
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = `ui-btn ui-btn--${variant} ui-btn--sm`;
      btn.dataset.cancelTask = task.id;
      btn.disabled = isCanceling(task);
      btn.textContent = btn.disabled ? "正在取消" : "取消任务";
      btn.addEventListener("click", (event) => {
        event.stopPropagation();
        if (!btn.disabled) cancelTask(task.id);
      });
      actions.append(btn);
    };

    const rememberAction = (root) => {
      const el = document.activeElement;
      if (!root.contains(el)) return null;
      const task = el.closest("[data-task-id]");
      if (!task) return null;
      return { id: task.dataset.taskId, index: Array.from(task.querySelectorAll("button")).indexOf(el) };
    };

    const restoreAction = (root, action, fallback) => {
      if (!action) return;
      const row = Array.from(root.children).find((el) => el.dataset.taskId === action.id);
      const target = row?.querySelectorAll("button")[action.index];
      (target && !target.disabled ? target : fallback)?.focus({ preventScroll: true });
    };

    const renderDock = () => {
      if (!dockRoot || !dockListEl) return;
      // Always hide #task-dock while the Activity & Tasks section is active so it
      // never duplicates the live cards or occludes the history table.
      if (sectionActive) {
        dockRoot.hidden = true;
        return;
      }

      const list = Array.from(dockTasks.values()).sort((a, b) => {
        const aDone = isTerminal(a.status) ? 1 : 0;
        const bDone = isTerminal(b.status) ? 1 : 0;
        if (aDone !== bDone) return aDone - bDone;
        return String(b.updated_at || b.started_at || "").localeCompare(String(a.updated_at || a.started_at || ""));
      });

      if (!list.length) {
        dockListEl.replaceChildren();
        dockRoot.hidden = true;
        return;
      }
      dockRoot.hidden = false;
      dockRoot.dataset.collapsed = String(dockCollapsed);
      const runningCount = list.filter((t) => !isTerminal(t.status)).length;
      if (dockTitleEl) {
        dockTitleEl.textContent = runningCount > 0 ? `后台任务 · 进行中 ${runningCount}` : "后台任务";
      }
      if (dockBodyEl) dockBodyEl.hidden = dockCollapsed;
      if (dockHeaderBtn) {
        dockHeaderBtn.setAttribute("aria-expanded", String(!dockCollapsed));
        dockHeaderBtn.setAttribute("aria-label", dockCollapsed ? "展开任务浮层" : "收起任务浮层");
      }
      if (dockClearBtn) {
        dockClearBtn.hidden = !list.some((t) => isTerminal(t.status));
      }

      const focused = rememberAction(dockListEl);
      dockListEl.replaceChildren();
      list.slice(0, 8).forEach((task) => {
        const item = document.createElement("article");
        item.className = "task-dock-item";
        item.dataset.taskId = task.id;
        item.dataset.taskKind = task.kind || "";
        if (task.app_id) item.dataset.appId = task.app_id;
        item.dataset.status = task.status || "running";

        const top = document.createElement("div");
        top.className = "task-dock-item__head";
        const title = document.createElement("strong");
        title.className = "task-dock-item__title";
        title.textContent = localizeActivitySummary(task.summary, task, resolveAppDisplayName);
        const badge = document.createElement("span");
        badge.className = statusBadgeClass(task.status);
        badge.textContent = taskLabel(task);
        top.append(title, badge);

        const foot = document.createElement("div");
        foot.className = "task-dock-item__foot";
        const stage = document.createElement("span");
        stage.className = "task-dock-item__stage";
        const stageText = task.error || localizeStage(task.stage) || (task.app_id ? `应用 ${resolveAppDisplayName(task.app_id)}` : "");
        stage.textContent = stageText;
        foot.append(stage);

        const footActions = document.createElement("div");
        footActions.className = "task-dock-item__actions";
        if (task.kind === "app.deploy" && typeof onOpenDeployTask === "function") {
          const openBtn = document.createElement("button");
          openBtn.type = "button";
          openBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
          openBtn.dataset.openDeployTask = task.app_id || task.id;
          openBtn.textContent = "查看进度";
          openBtn.addEventListener("click", (ev) => {
            ev.stopPropagation();
            onOpenDeployTask(task);
          });
          footActions.append(openBtn);
        }
        addCancelAction(footActions, task, "ghost");
        if (isTerminal(task.status)) {
          const dismissBtn = document.createElement("button");
          dismissBtn.type = "button";
          dismissBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
          dismissBtn.textContent = "关闭";
          dismissBtn.addEventListener("click", (ev) => {
            ev.stopPropagation();
            dockTasks.delete(task.id);
            renderDock();
          });
          footActions.append(dismissBtn);
        }
        if (footActions.childElementCount) foot.append(footActions);

        item.append(top);
        addProgress(item, badge, task);
        if (task.log_tail) {
          const tailLines = String(task.log_tail).trim().split("\n").slice(-2).join("\n");
          if (tailLines) {
            const logPreview = document.createElement("pre");
            logPreview.className = "task-dock-item__log";
            logPreview.setAttribute("data-i18n-allow", "");
            logPreview.textContent = tailLines;
            item.append(logPreview);
          }
        }
        item.append(foot);
        dockListEl.append(item);
      });
      restoreAction(dockListEl, focused, dockHeaderBtn);
    };

    const matchesSearchQuery = (rec, query) => {
      if (!query) return true;
      const appDisplay = rec.app_id ? resolveAppDisplayName(rec.app_id) : "";
      const agentDisplay = rec.agent_id
        ? (typeof resolveAgentName === "function" ? resolveAgentName(rec.agent_id) : rec.agent_id)
        : "";
      const localizedSum = localizeActivitySummary(rec.summary, rec, resolveAppDisplayName);
      const itemsText = Array.isArray(rec.items)
        ? rec.items.map((it) => `${it.app_id || ""} ${resolveAppDisplayName(it.app_id)} ${it.summary || ""} ${it.error || ""}`).join(" ")
        : "";
      const hay = [
        rec.app_id,
        appDisplay,
        rec.service,
        rec.agent_id,
        agentDisplay,
        rec.kind,
        KIND_LABELS[rec.kind],
        rec.source,
        SOURCE_LABELS[rec.source],
        rec.status,
        STATUS_LABELS[rec.status],
        rec.stage,
        localizeStage(rec.stage),
        rec.summary,
        localizedSum,
        rec.error,
        itemsText,
      ].filter(Boolean).join(" ").toLowerCase();
      return hay.includes(query);
    };

    const buildDetailRow = (rec) => {
      const detailTr = document.createElement("tr");
      detailTr.className = "activity-detail-row";
      detailTr.dataset.detailFor = rec.id || "";
      const td = document.createElement("td");
      td.colSpan = 7;

      const panel = document.createElement("div");
      panel.className = "activity-detail-panel";

      if (rec.error) {
        const errBlock = document.createElement("div");
        errBlock.className = "activity-detail-error";
        const errTitle = document.createElement("strong");
        errTitle.textContent = "失败原因";
        const errP = document.createElement("p");
        errP.className = "activity-error-text";
        errP.textContent = rec.error;
        errBlock.append(errTitle, errP);
        panel.append(errBlock);
      }

      if (Array.isArray(rec.items) && rec.items.length) {
        const itemsHead = document.createElement("div");
        itemsHead.className = "activity-detail-subhead";
        const counts = new Map();
        rec.items.forEach(({ status }) => counts.set(status, (counts.get(status) || 0) + 1));
        const totals = Array.from(counts, ([status, count]) => `${STATUS_LABELS[status] || status} ${count}`);
        itemsHead.textContent = [`逐应用明细（共 ${rec.items.length} 项）`, ...totals].join(" · ");
        const ul = document.createElement("ul");
        ul.className = "activity-batch-items";
        rec.items.forEach((it) => {
          const li = document.createElement("li");
          li.className = "activity-batch-item";
          const nameEl = document.createElement("strong");
          const label = resolveAppDisplayName(it.app_id);
          nameEl.textContent = label || "—";
          if (it.app_id && label !== it.app_id) nameEl.title = `应用 ID: ${it.app_id}`;
          const b = document.createElement("span");
          b.className = statusBadgeClass(it.status);
          b.textContent = STATUS_LABELS[it.status] || it.status || "—";
          li.append(nameEl, b);
          const msg = it.error || localizeActivitySummary(it.summary, null, resolveAppDisplayName);
          if (msg && msg !== "—") {
            const msgEl = document.createElement("span");
            msgEl.className = "activity-batch-item__msg";
            msgEl.textContent = msg;
            li.append(msgEl);
          }
          ul.append(li);
        });
        panel.append(itemsHead, ul);
      }

      if (rec.log_tail) {
        const logBlock = document.createElement("div");
        logBlock.className = "activity-detail-log";
        const logHead = document.createElement("div");
        logHead.className = "activity-detail-subhead";
        logHead.textContent = "执行日志尾部（已脱敏）";
        const pre = document.createElement("pre");
        pre.className = "activity-log-tail";
        pre.setAttribute("data-i18n-allow", "");
        pre.textContent = rec.log_tail;
        logBlock.append(logHead, pre);
        panel.append(logBlock);
      }

      const meta = document.createElement("div");
      meta.className = "activity-detail-meta";
      const metaParts = [];
      if (rec.stage) metaParts.push(`阶段：${localizeStage(rec.stage)}`);
      if (rec.started_at) metaParts.push(`开始：${formatTimestamp(rec.started_at, true)}`);
      if (rec.finished_at) metaParts.push(`结束：${formatTimestamp(rec.finished_at, true)}`);
      if (rec.id) metaParts.push(`记录 ID：${rec.id}`);
      meta.textContent = metaParts.join(" · ");
      if (metaParts.length) panel.append(meta);

      td.append(panel);
      detailTr.append(td);
      return detailTr;
    };

    let lastActiveSignature = "";
    const renderSection = () => {
      if (!sectionRoot) return;
      if (activeListEl) {
        const focused = rememberAction(activeListEl);
        const running = activeTasks.filter((t) => !isTerminal(t.status));
        const sig = running.map((t) => `${t.id}|${t.status}|${t.progress}|${t.stage}|${t.summary}|${t.cancelable}|${isCanceling(t)}|${t.log_tail || ""}`).join(";;");
        if (sig !== lastActiveSignature || activeListEl.childElementCount === 0) {
          lastActiveSignature = sig;
          activeListEl.replaceChildren();
          if (!running.length) {
            const empty = document.createElement("p");
            empty.className = "hint";
            empty.textContent = "当前没有正在执行的后台任务。";
            activeListEl.append(empty);
          } else {
            running.forEach((task) => {
              const card = document.createElement("article");
              card.className = "ui-card activity-active-card";
              card.dataset.taskId = task.id || "";
              card.dataset.taskKind = task.kind || "";
              const head = document.createElement("div");
              head.className = "activity-active-card__head";
              const title = document.createElement("strong");
              title.textContent = localizeActivitySummary(task.summary, task, resolveAppDisplayName);
              const badge = document.createElement("span");
              badge.className = statusBadgeClass(task.status);
              badge.textContent = taskLabel(task);
              head.append(title, badge);

              const meta = document.createElement("p");
              meta.className = "hint";
              const appLabel = task.app_id ? resolveAppDisplayName(task.app_id) : "";
              const metaParts = [
                KIND_LABELS[task.kind] || task.kind,
                SOURCE_LABELS[task.source] || task.source,
                appLabel ? `应用 ${appLabel}` : "",
                localizeStage(task.stage),
              ].filter(Boolean);
              metaParts.forEach((part, idx) => {
                if (idx > 0) meta.append(document.createTextNode(" · "));
                const span = document.createElement("span");
                span.textContent = part;
                meta.append(span);
              });

              card.append(head, meta);
              addProgress(card, badge, task);
              if (task.log_tail) {
                const logPre = document.createElement("pre");
                logPre.className = "activity-active-card__log";
                logPre.setAttribute("data-i18n-allow", "");
                logPre.textContent = task.log_tail;
                card.append(logPre);
              }
              const actions = document.createElement("div");
              actions.className = "activity-active-card__actions";
              if (task.kind === "app.deploy" && typeof onOpenDeployTask === "function") {
                const openBtn = document.createElement("button");
                openBtn.type = "button";
                openBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
                openBtn.dataset.openDeployTask = task.app_id || task.id;
                openBtn.textContent = "查看进度";
                openBtn.addEventListener("click", () => onOpenDeployTask(task));
                actions.append(openBtn);
              }
              addCancelAction(actions, task, "danger-soft");
              if (actions.childElementCount) card.append(actions);
              activeListEl.append(card);
            });
          }
          restoreAction(activeListEl, focused, refreshBtn);
        }
      }

      if (historyBodyEl) {
        const focused = document.activeElement?.dataset.activityDetail;
        historyBodyEl.replaceChildren();
        const query = String(searchInput?.value || "").trim().toLowerCase();
        const allList = Array.isArray(historyRecords) ? historyRecords : [];
        const list = query ? allList.filter((rec) => matchesSearchQuery(rec, query)) : allList;

        if (historyEmptyEl) {
          historyEmptyEl.hidden = list.length > 0;
          historyEmptyEl.textContent = allList.length > 0 && query ? "没有匹配关键词的活动记录。" : "暂无活动记录。";
        }
        list.forEach((rec, idx) => {
          const recKey = rec.id || `row-${idx}`;
          const tr = document.createElement("tr");
          tr.dataset.activityRow = recKey;

          const timeTd = document.createElement("td");
          timeTd.className = "activity-col-time";
          timeTd.textContent = formatTimestamp(rec.started_at || rec.updated_at, true);

          const kindTd = document.createElement("td");
          kindTd.className = "resources-col-nowrap";
          const kindBadge = document.createElement("span");
          kindBadge.className = "ui-badge ui-badge--plain";
          kindBadge.textContent = KIND_LABELS[rec.kind] || rec.kind || "—";
          kindTd.append(kindBadge);

          const sourceTd = document.createElement("td");
          sourceTd.className = "resources-col-nowrap";
          const srcBadge = document.createElement("span");
          srcBadge.className = rec.source === "schedule" ? "ui-badge ui-badge--info ui-badge--plain" : "ui-badge ui-badge--plain";
          srcBadge.textContent = SOURCE_LABELS[rec.source] || rec.source || "—";
          sourceTd.append(srcBadge);

          const targetTd = document.createElement("td");
          targetTd.className = "activity-col-target";
          const resolvedApp = rec.app_id ? resolveAppDisplayName(rec.app_id) : "";
          const resolvedAgent = rec.agent_id
            ? (typeof resolveAgentName === "function" ? resolveAgentName(rec.agent_id) : rec.agent_id)
            : "";
          const targetParts = [resolvedApp, rec.service, resolvedAgent].filter(Boolean);
          if (targetParts.length) {
            const targetWrap = document.createElement("span");
            targetWrap.className = "activity-target-inline";
            targetParts.forEach((part, partIdx) => {
              if (partIdx > 0) {
                const sep = document.createElement("span");
                sep.className = "activity-target-sep";
                sep.setAttribute("aria-hidden", "true");
                sep.textContent = " / ";
                targetWrap.append(sep);
              }
              const span = document.createElement("span");
              span.className = "activity-target-part";
              span.textContent = part;
              targetWrap.append(span);
            });
            targetTd.append(targetWrap);
          } else {
            targetTd.textContent = "—";
          }
          const titleTips = [];
          if (rec.app_id && resolvedApp && resolvedApp !== rec.app_id) titleTips.push(`应用 ID: ${rec.app_id}`);
          if (rec.agent_id && resolvedAgent && resolvedAgent !== rec.agent_id) titleTips.push(`节点 ID: ${rec.agent_id}`);
          if (titleTips.length) targetTd.title = titleTips.join(" · ");

          const statusTd = document.createElement("td");
          statusTd.className = "resources-col-nowrap";
          const stBadge = document.createElement("span");
          stBadge.className = statusBadgeClass(rec.status);
          stBadge.textContent = taskLabel(rec);
          statusTd.append(stBadge);

          const sumTd = document.createElement("td");
          sumTd.className = "activity-col-summary";
          const sumWrap = document.createElement("div");
          sumWrap.className = "activity-summary-cell";
          const sumText = document.createElement("span");
          sumText.textContent = (rec.status === "failed" && rec.error) || localizeActivitySummary(rec.summary, rec, resolveAppDisplayName);
          sumWrap.append(sumText);

          const hasDetails = Boolean(rec.error || rec.log_tail || (Array.isArray(rec.items) && rec.items.length));
          const isExpanded = hasDetails && expandedRecords.has(recKey);
          if (hasDetails) {
            const detBtn = document.createElement("button");
            detBtn.type = "button";
            detBtn.className = "ui-btn ui-btn--ghost ui-btn--sm activity-detail-toggle";
            detBtn.dataset.activityDetail = recKey;
            detBtn.setAttribute("aria-expanded", String(isExpanded));
            detBtn.textContent = isExpanded ? "收起详情" : "查看详情";
            detBtn.addEventListener("click", () => {
              if (expandedRecords.has(recKey)) expandedRecords.delete(recKey);
              else expandedRecords.add(recKey);
              renderSection();
            });
            sumWrap.append(detBtn);
          }
          sumTd.append(sumWrap);

          const durTd = document.createElement("td");
          durTd.className = "activity-col-duration";
          durTd.textContent = formatDuration(rec.duration_ms);

          tr.append(timeTd, kindTd, sourceTd, targetTd, statusTd, sumTd, durTd);
          historyBodyEl.append(tr);
          if (isExpanded) {
            historyBodyEl.append(buildDetailRow(rec));
          }
        });
        if (focused) {
          const next = Array.from(historyBodyEl.querySelectorAll("[data-activity-detail]")).find((btn) => btn.dataset.activityDetail === focused);
          (next || searchInput)?.focus({ preventScroll: true });
        }
      }
    };

    const fireTaskComplete = (id, latest) => {
      cancelPending.delete(id);
      const cb = callbacks.get(id);
      if (!cb) return;
      callbacks.delete(id);
      try {
        cb(latest);
      } catch (_err) {
        /* ignore callback failure */
      }
    };

    const mergeTaskSnapshots = (active, history) => {
      // A concurrent deployment can advance every second. Only protect that task,
      // so even a slow response can settle other callbacks and refresh history.
      activeTasks = (Array.isArray(active) ? active : []).filter((task) => !changedDuringPoll.has(task.id));
      for (const id of changedDuringPoll) {
        const local = dockTasks.get(id);
        if (local && !isTerminal(local.status)) activeTasks.push(local);
      }
      historyRecords = (Array.isArray(history) ? history : []).map((record) =>
        changedDuringPoll.has(record.id) ? (dockTasks.get(record.id) || record) : record);

      const byID = new Map();
      historyRecords.forEach((r) => { if (r && r.id) byID.set(r.id, r); });
      activeTasks.forEach((t) => { if (t && t.id) byID.set(t.id, t); });

      // Add any active server tasks to the dock so reloads restore visibility.
      activeTasks.forEach((t) => {
        if (t && t.id && !isTerminal(t.status)) {
          dockTasks.set(t.id, t);
        }
      });

      // Update tracked dock tasks and fire completion callbacks once.
      const missingIDs = [];
      for (const [id, prev] of dockTasks.entries()) {
        if (changedDuringPoll.has(id)) continue;
        const latest = byID.get(id);
        if (!latest) {
          if (!isTerminal(prev.status)) missingIDs.push(id);
          continue;
        }
        dockTasks.set(id, latest);
        if (!isTerminal(prev.status) && isTerminal(latest.status)) {
          fireTaskComplete(id, latest);
        }
      }

      syncNavBadge();
      renderDock();
      if (sectionActive) renderSection();
      return missingIDs;
    };

    const reconcileMissingTasks = async (ids) => {
      if (!Array.isArray(ids) || !ids.length) return;
      let changed = false;
      await Promise.all(ids.map(async (id) => {
        try {
          const payload = await panelJSON(`api/tasks/${encodeURIComponent(id)}`);
          const latest = payload && payload.task ? payload.task : null;
          if (!latest || latest.id !== id || changedDuringPoll.has(id)) return;
          const prev = dockTasks.get(id);
          if (!prev || isTerminal(prev.status)) return;
          dockTasks.set(id, latest);
          changed = true;
          if (isTerminal(latest.status)) fireTaskComplete(id, latest);
        } catch (err) {
          if (err && err.status === 404 && !changedDuringPoll.has(id)) {
            const prev = dockTasks.get(id);
            if (prev && !isTerminal(prev.status)) {
              const done = { ...prev, status: "failed", error: prev.error || "任务记录已不存在" };
              dockTasks.set(id, done);
              changed = true;
              fireTaskComplete(id, done);
            }
          }
        }
      }));
      if (changed) {
        syncNavBadge();
        renderDock();
        if (sectionActive) renderSection();
      }
    };

    const scheduleNextPoll = () => {
      clearPollTimer();
      if (document.visibilityState === "hidden") return;
      if (!sectionActive && !hasActiveTasks()) return;
      const baseMs = hasActiveTasks() ? 2500 : 12000;
      const delay = pollFailures > 0
        ? Math.min(30000, baseMs * Math.pow(2, Math.min(pollFailures, 3)))
        : baseMs;
      pollTimer = setTimeout(() => {
        pollTimer = 0;
        fetchActivities({ includeDockPoll: true });
      }, delay);
    };

    const fetchActivities = async ({ includeDockPoll = false } = {}) => {
      // Coalesce filter changes and cancellation refreshes into a single follow-up read.
      if (pollInFlight) {
        pollQueued = true;
        return;
      }
      changedDuringPoll.clear();
      pollInFlight = true;
      clearPollTimer();
      try {
        const params = new URLSearchParams();
        if (sectionActive) {
          if (statusFilter?.value) params.set("status", statusFilter.value);
          if (sourceFilter?.value) params.set("source", sourceFilter.value);
          if (kindFilter?.value) params.set("kind", kindFilter.value);
          params.set("limit", "100");
        } else {
          params.set("limit", "30");
        }
        const qs = params.toString();
        const payload = await panelJSON(`api/activities${qs ? `?${qs}` : ""}`);
        if (pollQueued) return;
        pollFailures = 0;
        readFeedback.hidden = true;
        if (sectionActive && typeof onFreshness === "function") {
          onFreshness(new Date());
        }
        const missingIDs = mergeTaskSnapshots(payload.active_tasks, payload.activities);
        if (missingIDs.length) {
          await reconcileMissingTasks(missingIDs);
        }
      } catch (_err) {
        if (!pollQueued) {
          pollFailures += 1;
          readFeedback.textContent = "任务状态读取失败，当前结果待核实。请刷新重试。";
          readFeedback.hidden = false;
        }
      } finally {
        pollInFlight = false;
        if (pollQueued) {
          pollQueued = false;
          await fetchActivities({ includeDockPoll: true });
        } else if (includeDockPoll || sectionActive || hasActiveTasks()) {
          scheduleNextPoll();
        }
      }
    };

    const trackTask = (task, { onComplete } = {}) => {
      if (!task || !task.id) return;
      if (pollInFlight) changedDuringPoll.add(task.id);
      dockTasks.set(task.id, task);
      if (!isCompactViewport()) {
        dockCollapsed = false;
      }
      if (typeof onComplete === "function") {
        callbacks.set(task.id, onComplete);
      }
      if (!activeTasks.some((t) => t.id === task.id) && !isTerminal(task.status)) {
        activeTasks = [task, ...activeTasks];
      }
      syncNavBadge();
      renderDock();
      if (sectionActive) renderSection();
      scheduleNextPoll();
    };

    dockHeaderBtn?.addEventListener("click", () => {
      dockUserToggled = true;
      dockCollapsed = !dockCollapsed;
      renderDock();
    });
    dockClearBtn?.addEventListener("click", () => {
      for (const [id, task] of dockTasks.entries()) {
        if (isTerminal(task.status)) dockTasks.delete(id);
      }
      renderDock();
    });
    dockAllBtn?.addEventListener("click", () => {
      if (typeof onOpenActivitySection === "function") onOpenActivitySection();
    });

    searchInput?.addEventListener("input", () => renderSection());
    statusFilter?.addEventListener("change", () => fetchActivities({ includeDockPoll: true }));
    sourceFilter?.addEventListener("change", () => fetchActivities({ includeDockPoll: true }));
    kindFilter?.addEventListener("change", () => fetchActivities({ includeDockPoll: true }));
    refreshBtn?.addEventListener("click", () => fetchActivities({ includeDockPoll: true }));

    window.addEventListener("resize", () => {
      if (!dockUserToggled) {
        const nextCompact = isCompactViewport();
        if (nextCompact !== dockCollapsed) {
          dockCollapsed = nextCompact;
          renderDock();
        }
      }
    }, { passive: true });

    document.addEventListener("visibilitychange", () => {
      if (document.visibilityState === "hidden") {
        clearPollTimer();
      } else if (sectionActive || hasActiveTasks()) {
        fetchActivities({ includeDockPoll: true });
      }
    });

    return {
      activate() {
        sectionActive = true;
        renderDock();
        renderSection();
        fetchActivities({ includeDockPoll: true });
      },
      deactivate() {
        sectionActive = false;
        renderDock();
        if (!hasActiveTasks()) clearPollTimer();
      },
      bootstrap() {
        fetchActivities({ includeDockPoll: false });
      },
      trackTask,
      updateTask(taskID, patch = {}) {
        if (!taskID) return;
        const prev = dockTasks.get(taskID) || activeTasks.find((t) => t && t.id === taskID);
        if (!prev) return;
        if (pollInFlight) changedDuringPoll.add(taskID);
        const next = { ...prev, ...patch };
        dockTasks.set(taskID, next);
        activeTasks = activeTasks.map((t) => (t && t.id === taskID ? next : t));
        if (isTerminal(next.status)) {
          activeTasks = activeTasks.filter((t) => t && t.id !== taskID);
          if (!isTerminal(prev.status)) fireTaskComplete(taskID, next);
        }
        syncNavBadge();
        renderDock();
        if (sectionActive) renderSection();
      },
      expandDock() {
        if (!isCompactViewport()) dockCollapsed = false;
        renderDock();
      },
      refresh() {
        return fetchActivities({ includeDockPoll: true });
      },
    };
  };

  window.DockerAppActivityView = {
    createActivityView,
    STAGE_LABELS,
    localizeStage,
    localizeActivitySummary,
  };
})();
