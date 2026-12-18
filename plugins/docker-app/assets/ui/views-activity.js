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
    "auto.update": "自动更新",
    "service.action": "单服务操作",
    "disk.cleanup": "磁盘清理",
    "node.image.remove": "移除镜像",
    "unmanaged.stop": "停止旧容器",
    "automation.check": "更新巡检",
    "scheduled.backup": "定时备份",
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

  const statusBadgeClass = (status) => {
    if (status === "succeeded") return "ui-badge ui-badge--success";
    if (status === "failed") return "ui-badge ui-badge--danger";
    if (status === "running" || status === "queued") return "ui-badge ui-badge--primary";
    if (status === "skipped" || status === "canceled") return "ui-badge ui-badge--warning";
    return "ui-badge";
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

  const createActivityView = (deps) => {
    const {
      sectionRoot,
      dockRoot,
      navBadge,
      panelJSON,
      sendPluginJSON,
      showStatus,
      formatTime,
      resolveAgentName,
      onOpenActivitySection,
    } = deps;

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
    let dockCollapsed = false;
    let pollTimer = 0;
    let pollInFlight = false;
    let pollFailures = 0;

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

    const cancelTask = async (taskID) => {
      if (!taskID) return;
      try {
        await sendPluginJSON(`api/tasks/${encodeURIComponent(taskID)}/cancel`, {});
        showStatus("已请求取消后台任务。", false);
        await fetchActivities({ includeDockPoll: true });
      } catch (err) {
        showStatus(err.message || "取消任务失败", true);
      }
    };

    const renderDock = () => {
      if (!dockRoot || !dockListEl) return;
      const list = Array.from(dockTasks.values()).sort((a, b) => {
        const aDone = isTerminal(a.status) ? 1 : 0;
        const bDone = isTerminal(b.status) ? 1 : 0;
        if (aDone !== bDone) return aDone - bDone;
        return String(b.updated_at || b.started_at || "").localeCompare(String(a.updated_at || a.started_at || ""));
      });

      if (!list.length) {
        dockRoot.hidden = true;
        return;
      }
      dockRoot.hidden = false;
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

      dockListEl.replaceChildren();
      list.slice(0, 8).forEach((task) => {
        const item = document.createElement("article");
        item.className = "task-dock-item";
        item.dataset.taskId = task.id;
        item.dataset.status = task.status || "running";

        const top = document.createElement("div");
        top.className = "task-dock-item__head";
        const title = document.createElement("strong");
        title.className = "task-dock-item__title";
        title.textContent = task.summary || KIND_LABELS[task.kind] || task.kind || "后台任务";
        const badge = document.createElement("span");
        badge.className = statusBadgeClass(task.status);
        badge.textContent = STATUS_LABELS[task.status] || task.status || "进行中";
        top.append(title, badge);

        const pct = isTerminal(task.status)
          ? (task.status === "succeeded" ? 100 : (task.progress || 0))
          : Math.max(5, Math.min(99, Number(task.progress || 15)));
        const barWrap = document.createElement("div");
        barWrap.className = "task-dock-progress";
        const barFill = document.createElement("div");
        barFill.className = "task-dock-progress__fill";
        barFill.dataset.status = task.status || "running";
        barFill.style.width = `${pct}%`;
        barWrap.append(barFill);

        const foot = document.createElement("div");
        foot.className = "task-dock-item__foot";
        const stage = document.createElement("span");
        stage.className = "task-dock-item__stage";
        stage.textContent = task.error || task.stage || (task.app_id ? `应用 ${task.app_id}` : "");
        foot.append(stage);

        if (!isTerminal(task.status) && task.cancelable) {
          const cancelBtn = document.createElement("button");
          cancelBtn.type = "button";
          cancelBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
          cancelBtn.textContent = "取消任务";
          cancelBtn.addEventListener("click", () => cancelTask(task.id));
          foot.append(cancelBtn);
        } else if (isTerminal(task.status)) {
          const dismissBtn = document.createElement("button");
          dismissBtn.type = "button";
          dismissBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
          dismissBtn.textContent = "关闭";
          dismissBtn.addEventListener("click", () => {
            dockTasks.delete(task.id);
            renderDock();
          });
          foot.append(dismissBtn);
        }

        item.append(top, barWrap, foot);
        dockListEl.append(item);
      });
    };

    const renderSection = () => {
      if (!sectionRoot) return;
      if (activeListEl) {
        activeListEl.replaceChildren();
        const running = activeTasks.filter((t) => !isTerminal(t.status));
        if (!running.length) {
          const empty = document.createElement("p");
          empty.className = "hint";
          empty.textContent = "当前没有正在执行的后台任务。";
          activeListEl.append(empty);
        } else {
          running.forEach((task) => {
            const card = document.createElement("article");
            card.className = "ui-card activity-active-card";
            const head = document.createElement("div");
            head.className = "activity-active-card__head";
            const title = document.createElement("strong");
            title.textContent = task.summary || KIND_LABELS[task.kind] || task.kind;
            const badge = document.createElement("span");
            badge.className = statusBadgeClass(task.status);
            badge.textContent = `${STATUS_LABELS[task.status] || task.status} · ${task.progress || 0}%`;
            head.append(title, badge);

            const meta = document.createElement("p");
            meta.className = "hint";
            const metaParts = [
              KIND_LABELS[task.kind] || task.kind,
              SOURCE_LABELS[task.source] || task.source,
              task.app_id ? `应用 ${task.app_id}` : "",
              task.stage || "",
            ].filter(Boolean);
            metaParts.forEach((part, idx) => {
              if (idx > 0) meta.append(document.createTextNode(" · "));
              const span = document.createElement("span");
              span.textContent = part;
              meta.append(span);
            });

            const bar = document.createElement("div");
            bar.className = "task-dock-progress";
            const fill = document.createElement("div");
            fill.className = "task-dock-progress__fill";
            fill.style.width = `${Math.max(5, Math.min(99, Number(task.progress || 10)))}%`;
            bar.append(fill);

            card.append(head, meta, bar);
            if (task.cancelable) {
              const actions = document.createElement("div");
              actions.className = "activity-active-card__actions";
              const btn = document.createElement("button");
              btn.type = "button";
              btn.className = "ui-btn ui-btn--danger-soft ui-btn--sm";
              btn.textContent = "取消任务";
              btn.addEventListener("click", () => cancelTask(task.id));
              actions.append(btn);
              card.append(actions);
            }
            activeListEl.append(card);
          });
        }
      }

      if (historyBodyEl) {
        historyBodyEl.replaceChildren();
        const list = Array.isArray(historyRecords) ? historyRecords : [];
        if (historyEmptyEl) historyEmptyEl.hidden = list.length > 0;
        list.forEach((rec) => {
          const tr = document.createElement("tr");

          const timeTd = document.createElement("td");
          timeTd.textContent = formatTime(rec.started_at || rec.updated_at);

          const kindTd = document.createElement("td");
          const kindBadge = document.createElement("span");
          kindBadge.className = "ui-badge";
          kindBadge.textContent = KIND_LABELS[rec.kind] || rec.kind || "—";
          kindTd.append(kindBadge);

          const sourceTd = document.createElement("td");
          const srcBadge = document.createElement("span");
          srcBadge.className = rec.source === "schedule" ? "ui-badge ui-badge--primary" : "ui-badge";
          srcBadge.textContent = SOURCE_LABELS[rec.source] || rec.source || "—";
          sourceTd.append(srcBadge);

          const targetTd = document.createElement("td");
          const resolvedAgent = rec.agent_id
            ? (typeof resolveAgentName === "function" ? resolveAgentName(rec.agent_id) : rec.agent_id)
            : "";
          const targetParts = [rec.app_id, rec.service, resolvedAgent].filter(Boolean);
          targetTd.textContent = targetParts.join(" / ") || "—";
          if (rec.agent_id && resolvedAgent && resolvedAgent !== rec.agent_id) {
            targetTd.title = `节点 ID: ${rec.agent_id}`;
          }

          const statusTd = document.createElement("td");
          const stBadge = document.createElement("span");
          stBadge.className = statusBadgeClass(rec.status);
          stBadge.textContent = STATUS_LABELS[rec.status] || rec.status || "—";
          statusTd.append(stBadge);

          const sumTd = document.createElement("td");
          const sumText = document.createElement("span");
          sumText.textContent = rec.summary || "—";
          sumTd.append(sumText);

          if (rec.error || (Array.isArray(rec.items) && rec.items.length)) {
            const det = document.createElement("details");
            det.className = "activity-item-details";
            const sum = document.createElement("summary");
            sum.textContent = "任务详情";
            det.append(sum);
            if (rec.error) {
              const errP = document.createElement("p");
              errP.className = "activity-error-text";
              errP.textContent = rec.error;
              det.append(errP);
            }
            if (Array.isArray(rec.items) && rec.items.length) {
              const ul = document.createElement("ul");
              ul.className = "activity-batch-items";
              rec.items.forEach((it) => {
                const li = document.createElement("li");
                const b = document.createElement("span");
                b.className = statusBadgeClass(it.status);
                b.textContent = STATUS_LABELS[it.status] || it.status;
                li.append(document.createTextNode(`${it.app_id || ""} `), b);
                if (it.error || it.summary) li.append(document.createTextNode(` · ${it.error || it.summary}`));
                ul.append(li);
              });
              det.append(ul);
            }
            sumTd.append(det);
          }

          const durTd = document.createElement("td");
          durTd.textContent = formatDuration(rec.duration_ms);

          tr.append(timeTd, kindTd, sourceTd, targetTd, statusTd, sumTd, durTd);
          historyBodyEl.append(tr);
        });
      }
    };

    const fireTaskComplete = (id, latest) => {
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
      activeTasks = Array.isArray(active) ? active : [];
      historyRecords = Array.isArray(history) ? history : [];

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
          if (!latest || !latest.id) return;
          const prev = dockTasks.get(id);
          if (!prev) return;
          dockTasks.set(id, latest);
          changed = true;
          if (!isTerminal(prev.status) && isTerminal(latest.status)) {
            fireTaskComplete(id, latest);
          }
        } catch (err) {
          if (err && err.status === 404) {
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
      if (pollInFlight) return;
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
        pollFailures = 0;
        const missingIDs = mergeTaskSnapshots(payload.active_tasks, payload.activities);
        if (missingIDs.length) {
          await reconcileMissingTasks(missingIDs);
        }
      } catch (_err) {
        pollFailures += 1;
      } finally {
        pollInFlight = false;
        if (includeDockPoll || sectionActive || hasActiveTasks()) {
          scheduleNextPoll();
        }
      }
    };

    const trackTask = (task, { onComplete } = {}) => {
      if (!task || !task.id) return;
      dockTasks.set(task.id, task);
      dockCollapsed = false;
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

    statusFilter?.addEventListener("change", () => fetchActivities({ includeDockPoll: true }));
    sourceFilter?.addEventListener("change", () => fetchActivities({ includeDockPoll: true }));
    kindFilter?.addEventListener("change", () => fetchActivities({ includeDockPoll: true }));
    refreshBtn?.addEventListener("click", () => fetchActivities({ includeDockPoll: true }));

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
        renderSection();
        fetchActivities({ includeDockPoll: true });
      },
      deactivate() {
        sectionActive = false;
        if (!hasActiveTasks()) clearPollTimer();
      },
      bootstrap() {
        fetchActivities({ includeDockPoll: false });
      },
      trackTask,
      refresh() {
        return fetchActivities({ includeDockPoll: true });
      },
    };
  };

  window.DockerAppActivityView = { createActivityView };
})();
