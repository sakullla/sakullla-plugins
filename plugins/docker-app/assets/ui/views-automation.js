// Automation & Scheduled Policies view (R6, R7, R11) for docker-app v0.5.0.
// Manages Scheduled Backups (global + per-app overrides + retention + stop-for-consistency)
// and Background Auto-Update Policies (maintenance window + delay guard + check-updates).
(() => {
  const CRON_PRESETS = {
    daily: "0 3 * * *",
    weekly: "0 3 * * 0",
    every12h: "0 */12 * * *",
  };

  const presetForCron = (cron) => {
    const trimmed = String(cron || "").trim();
    if (trimmed === CRON_PRESETS.daily) return "daily";
    if (trimmed === CRON_PRESETS.weekly) return "weekly";
    if (trimmed === CRON_PRESETS.every12h) return "every12h";
    return "custom";
  };

  const statusTone = (status) => {
    if (status === "succeeded" || status === "applied") return "ui-badge ui-badge--success";
    if (status === "failed") return "ui-badge ui-badge--danger";
    if (status === "skipped" || status === "delayed") return "ui-badge ui-badge--warning";
    if (status === "running" || status === "queued") return "ui-badge ui-badge--primary";
    return "ui-badge";
  };

  const statusLabel = (status) => {
    const map = {
      succeeded: "成功",
      failed: "失败",
      skipped: "已跳过",
      running: "进行中",
      queued: "排队中",
      delayed: "延迟观察中",
      applied: "已应用",
      up_to_date: "已是最新",
      available: "有可更新",
    };
    return map[status] || status || "—";
  };

  const createAutomationView = (deps) => {
    const {
      backupSchedulesPanel,
      autoUpdatePanel,
      panelJSON,
      sendPluginJSON,
      sendPluginDelete,
      showStatus,
      iconNode,
      getApps,
      getRepositories,
      formatTime,
      onTrackTask,
    } = deps;

    if (!backupSchedulesPanel || !autoUpdatePanel) {
      return {
        load() {},
        render() {},
      };
    }

    let scheduleState = null;
    let lastCheckReport = null;
    let loading = false;
    let checkRunning = false;

    const loadSchedules = async () => {
      if (loading) return;
      loading = true;
      try {
        const payload = await panelJSON("api/schedules");
        scheduleState = payload.schedules || {
          backup_default: {},
          backup_apps: {},
          backup_last_runs: {},
          auto_update: {},
          auto_update_apps: {},
        };
        renderAll();
      } catch (err) {
        showStatus(err.message || "读取定时策略失败", true);
      } finally {
        loading = false;
      }
    };

    const fillRepoSelect = (select, currentID) => {
      const repos = getRepositories();
      select.replaceChildren();
      const defOpt = document.createElement("option");
      defOpt.value = "";
      defOpt.textContent = repos.length ? "使用默认 S3 仓库" : "尚未配置 S3 仓库";
      select.append(defOpt);
      repos.forEach((repo) => {
        const opt = document.createElement("option");
        opt.value = repo.id;
        opt.textContent = `${repo.name || repo.id} (${repo.bucket})`;
        select.append(opt);
      });
      if (currentID) select.value = currentID;
    };

    const renderBackupSchedules = () => {
      backupSchedulesPanel.replaceChildren();
      const state = scheduleState || { backup_default: {}, backup_apps: {}, backup_last_runs: {} };
      const def = state.backup_default || {};

      // Global Default Backup Schedule Card
      const card = document.createElement("section");
      card.className = "ui-card auto-card";

      const head = document.createElement("div");
      head.className = "auto-card__head";
      const h3 = document.createElement("h3");
      h3.textContent = "全局默认定时备份";
      const badge = document.createElement("span");
      badge.className = def.enabled ? "ui-badge ui-badge--success" : "ui-badge";
      badge.textContent = def.enabled ? "已开启" : "已关闭";
      head.append(h3, badge);

      const form = document.createElement("form");
      form.id = "schedule-backup-default-form";
      form.className = "auto-form";

      const enableWrap = document.createElement("label");
      enableWrap.className = "ui-switch";
      const enableInput = document.createElement("input");
      enableInput.type = "checkbox";
      enableInput.className = "ui-switch__input";
      enableInput.role = "switch";
      enableInput.name = "enabled";
      enableInput.checked = Boolean(def.enabled);
      const enableTrack = document.createElement("span");
      enableTrack.className = "ui-switch__track";
      enableTrack.setAttribute("aria-hidden", "true");
      const enableLabel = document.createElement("span");
      enableLabel.className = "ui-switch__label";
      enableLabel.textContent = "启用定时备份";
      enableWrap.append(enableInput, enableTrack, enableLabel);

      const grid = document.createElement("div");
      grid.className = "ui-form-grid";

      const presetField = document.createElement("label");
      presetField.className = "ui-field";
      presetField.append("计划预设");
      const presetSelect = document.createElement("select");
      presetSelect.className = "ui-select";
      presetSelect.innerHTML = `
        <option value="daily">每天 03:00</option>
        <option value="weekly">每周日 03:00</option>
        <option value="every12h">每 12 小时</option>
        <option value="custom">自定义 Cron</option>
      `;
      presetSelect.value = presetForCron(def.cron || CRON_PRESETS.daily);
      presetField.append(presetSelect);

      const cronField = document.createElement("label");
      cronField.className = "ui-field";
      cronField.append("5 段 Cron 表达式");
      const cronInput = document.createElement("input");
      cronInput.className = "ui-input";
      cronInput.name = "cron";
      cronInput.value = def.cron || CRON_PRESETS.daily;
      cronInput.placeholder = "0 3 * * *";
      cronInput.autocomplete = "off";
      cronInput.spellcheck = false;
      cronField.append(cronInput);

      presetSelect.addEventListener("change", () => {
        if (CRON_PRESETS[presetSelect.value]) cronInput.value = CRON_PRESETS[presetSelect.value];
      });
      cronInput.addEventListener("input", () => {
        presetSelect.value = presetForCron(cronInput.value);
      });

      const repoField = document.createElement("label");
      repoField.className = "ui-field";
      repoField.append("目标 S3 仓库");
      const repoSelect = document.createElement("select");
      repoSelect.className = "ui-select";
      repoSelect.name = "repository_id";
      fillRepoSelect(repoSelect, def.repository_id || "");
      repoField.append(repoSelect);

      const keepField = document.createElement("label");
      keepField.className = "ui-field";
      keepField.append("保留最近快照数（1–64）");
      const keepInput = document.createElement("input");
      keepInput.type = "number";
      keepInput.className = "ui-input";
      keepInput.name = "keep_last";
      keepInput.min = "1";
      keepInput.max = "64";
      keepInput.value = String(def.keep_last || 7);
      keepField.append(keepInput);

      const ageField = document.createElement("label");
      ageField.className = "ui-field";
      ageField.append("最长保留天数（0 表示不限）");
      const ageInput = document.createElement("input");
      ageInput.type = "number";
      ageInput.className = "ui-input";
      ageInput.name = "max_age_days";
      ageInput.min = "0";
      ageInput.max = "365";
      ageInput.value = String(def.max_age_days || 0);
      ageField.append(ageInput);

      const stopWrap = document.createElement("label");
      stopWrap.className = "ui-switch ui-field--full";
      const stopInput = document.createElement("input");
      stopInput.type = "checkbox";
      stopInput.className = "ui-switch__input";
      stopInput.role = "switch";
      stopInput.name = "stop_for_consistency";
      stopInput.checked = Boolean(def.stop_for_consistency);
      const stopTrack = document.createElement("span");
      stopTrack.className = "ui-switch__track";
      stopTrack.setAttribute("aria-hidden", "true");
      const stopLabel = document.createElement("span");
      stopLabel.className = "ui-switch__label";
      stopLabel.textContent = "备份前暂停应用并在归档完成后自动恢复运行";
      stopWrap.append(stopInput, stopTrack, stopLabel);

      grid.append(presetField, cronField, repoField, keepField, ageField, stopWrap);

      const footer = document.createElement("div");
      footer.className = "auto-form__footer";
      const saveBtn = document.createElement("button");
      saveBtn.type = "submit";
      saveBtn.id = "schedule-backup-default-save";
      saveBtn.className = "ui-btn ui-btn--sm";
      saveBtn.textContent = "保存定时备份策略";
      footer.append(saveBtn);

      form.append(enableWrap, grid, footer);
      form.addEventListener("submit", async (event) => {
        event.preventDefault();
        saveBtn.disabled = true;
        try {
          const payload = await sendPluginJSON("api/schedules/backup/default", {
            enabled: enableInput.checked,
            cron: cronInput.value.trim() || CRON_PRESETS.daily,
            repository_id: repoSelect.value,
            keep_last: Math.max(1, Math.min(64, Number(keepInput.value) || 7)),
            max_age_days: Math.max(0, Math.min(365, Number(ageInput.value) || 0)),
            stop_for_consistency: stopInput.checked,
          }, { method: "PUT" });
          if (payload.schedules) scheduleState = payload.schedules;
          showStatus("全局定时备份策略已保存。", false);
          renderBackupSchedules();
        } catch (err) {
          showStatus(err.message || "保存定时备份策略失败", true);
        } finally {
          saveBtn.disabled = false;
        }
      });

      card.append(head, form);
      backupSchedulesPanel.append(card);

      // Per-app backup overrides table
      const appCard = document.createElement("section");
      appCard.className = "ui-card auto-card";
      const appHead = document.createElement("div");
      appHead.className = "auto-card__head";
      const appH3 = document.createElement("h3");
      appH3.textContent = "按应用定时备份覆盖";
      appHead.append(appH3);
      appCard.append(appHead);

      const apps = getApps();
      const overrides = state.backup_apps || {};
      const lastRuns = state.backup_last_runs || {};

      if (!apps.length) {
        const empty = document.createElement("p");
        empty.className = "hint";
        empty.textContent = "还没有应用";
        appCard.append(empty);
      } else {
        const wrap = document.createElement("div");
        wrap.className = "ui-table-wrap";
        const table = document.createElement("table");
        table.className = "ui-table";
        table.innerHTML = `<thead><tr>
          <th>应用</th>
          <th>策略模式</th>
          <th>Cron / 保留</th>
          <th>最近执行</th>
          <th>操作</th>
        </tr></thead>`;
        const tbody = document.createElement("tbody");
        apps.forEach((app) => {
          const tr = document.createElement("tr");
          const ov = overrides[app.id];
          const run = lastRuns[app.id] || (ov ? { last_run_at: ov.last_run_at, last_status: ov.last_status, last_error: ov.last_error } : null);
          const eff = ov || def;

          const appTd = document.createElement("td");
          appTd.textContent = app.name || app.id;

          const modeTd = document.createElement("td");
          const mBadge = document.createElement("span");
          mBadge.className = ov ? "ui-badge ui-badge--primary" : "ui-badge";
          mBadge.textContent = ov ? "自定义策略" : "继承全局策略";
          modeTd.append(mBadge);

          const cfgTd = document.createElement("td");
          const retText = eff.max_age_days > 0 ? `保留 ${eff.keep_last || 7} 份 / ${eff.max_age_days} 天` : `保留 ${eff.keep_last || 7} 份`;
          cfgTd.textContent = eff.enabled ? `${eff.cron || CRON_PRESETS.daily} · ${retText}` : "已关闭";

          const runTd = document.createElement("td");
          if (run && (run.last_status || run.last_run_at)) {
            const rBadge = document.createElement("span");
            rBadge.className = statusTone(run.last_status);
            rBadge.textContent = statusLabel(run.last_status);
            runTd.append(rBadge);
            if (run.last_run_at) runTd.append(" ", formatTime(run.last_run_at));
            if (run.last_error) runTd.title = run.last_error;
          } else {
            runTd.textContent = "—";
          }

          const actTd = document.createElement("td");
          actTd.className = "auto-row-actions";
          const toggleBtn = document.createElement("button");
          toggleBtn.type = "button";
          toggleBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
          toggleBtn.textContent = ov ? (ov.enabled ? "禁用此应用" : "启用此应用") : "单独启用";
          toggleBtn.addEventListener("click", async () => {
            try {
              const nextPolicy = {
                enabled: ov ? !ov.enabled : true,
                cron: (ov?.cron || def.cron || CRON_PRESETS.daily),
                repository_id: ov?.repository_id || def.repository_id || "",
                keep_last: ov?.keep_last || def.keep_last || 7,
                max_age_days: ov?.max_age_days ?? def.max_age_days ?? 0,
                stop_for_consistency: Boolean(ov ? ov.stop_for_consistency : def.stop_for_consistency),
              };
              const payload = await sendPluginJSON(`api/schedules/backup/apps/${encodeURIComponent(app.id)}`, nextPolicy, { method: "PUT" });
              if (payload.schedules) scheduleState = payload.schedules;
              showStatus(`已更新 ${app.id} 的定时备份覆盖策略。`, false);
              renderBackupSchedules();
            } catch (err) {
              showStatus(err.message || "更新应用策略失败", true);
            }
          });
          actTd.append(toggleBtn);
          if (ov) {
            const resetBtn = document.createElement("button");
            resetBtn.type = "button";
            resetBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
            resetBtn.textContent = "恢复继承";
            resetBtn.addEventListener("click", async () => {
              try {
                const payload = await sendPluginDelete(`api/schedules/backup/apps/${encodeURIComponent(app.id)}`);
                if (payload.schedules) scheduleState = payload.schedules;
                showStatus(`已重置 ${app.id} 为继承全局备份策略。`, false);
                renderBackupSchedules();
              } catch (err) {
                showStatus(err.message || "重置失败", true);
              }
            });
            actTd.append(resetBtn);
          }

          tr.append(appTd, modeTd, cfgTd, runTd, actTd);
          tbody.append(tr);
        });
        table.append(tbody);
        wrap.append(table);
        appCard.append(wrap);
      }
      backupSchedulesPanel.append(appCard);
    };

    const runCheckUpdatesNow = async (apply) => {
      if (checkRunning) return;
      checkRunning = true;
      renderAutoUpdate();
      try {
        const path = apply ? "api/automation/check-updates?async=1" : "api/automation/check-updates";
        const payload = await sendPluginJSON(path, { apply: Boolean(apply) });
        if (payload.task && typeof onTrackTask === "function") {
          onTrackTask(payload.task, { onComplete: () => loadSchedules() });
          showStatus("任务已提交至后台执行，可继续操作控制台。", false);
        } else if (payload.update_check) {
          lastCheckReport = payload.update_check;
          showStatus(`巡检完成：${lastCheckReport.checked_apps || 0} 个应用，${lastCheckReport.updates_available || 0} 个可更新，${lastCheckReport.applied || 0} 个已应用`, false);
          await loadSchedules();
        }
      } catch (err) {
        showStatus(err.message || "检查更新失败", true);
      } finally {
        checkRunning = false;
        renderAutoUpdate();
      }
    };

    const renderAutoUpdate = () => {
      autoUpdatePanel.replaceChildren();
      const state = scheduleState || { auto_update: {}, auto_update_apps: {} };
      const policy = state.auto_update || {};

      const card = document.createElement("section");
      card.className = "ui-card auto-card";

      const head = document.createElement("div");
      head.className = "auto-card__head";
      const h3 = document.createElement("h3");
      h3.textContent = "全局后台自动更新策略";
      const headActions = document.createElement("div");
      headActions.className = "auto-card__actions";

      const checkBtn = document.createElement("button");
      checkBtn.type = "button";
      checkBtn.id = "automation-check-updates";
      checkBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
      checkBtn.disabled = checkRunning;
      checkBtn.append(iconNode("refresh"), document.createTextNode(checkRunning ? "加载中…" : "立即检查全部更新"));
      checkBtn.addEventListener("click", () => runCheckUpdatesNow(false));

      const applyBtn = document.createElement("button");
      applyBtn.type = "button";
      applyBtn.id = "automation-apply-updates";
      applyBtn.className = "ui-btn ui-btn--sm";
      applyBtn.disabled = checkRunning;
      applyBtn.append(iconNode("download"), document.createTextNode("巡检并应用安全更新"));
      applyBtn.addEventListener("click", () => runCheckUpdatesNow(true));

      headActions.append(checkBtn, applyBtn);
      head.append(h3, headActions);

      const form = document.createElement("form");
      form.id = "schedule-autoupdate-form";
      form.className = "auto-form";

      const enableWrap = document.createElement("label");
      enableWrap.className = "ui-switch";
      const enableInput = document.createElement("input");
      enableInput.type = "checkbox";
      enableInput.className = "ui-switch__input";
      enableInput.role = "switch";
      enableInput.name = "enabled";
      enableInput.checked = Boolean(policy.enabled);
      const enableTrack = document.createElement("span");
      enableTrack.className = "ui-switch__track";
      enableTrack.setAttribute("aria-hidden", "true");
      const enableLabel = document.createElement("span");
      enableLabel.className = "ui-switch__label";
      enableLabel.textContent = "启用后台自动更新";
      enableWrap.append(enableInput, enableTrack, enableLabel);

      const grid = document.createElement("div");
      grid.className = "ui-form-grid";

      const intervalField = document.createElement("label");
      intervalField.className = "ui-field";
      intervalField.append("检查周期（小时）");
      const intervalInput = document.createElement("input");
      intervalInput.type = "number";
      intervalInput.className = "ui-input";
      intervalInput.name = "interval_hours";
      intervalInput.min = "1";
      intervalInput.max = "168";
      intervalInput.value = String(policy.interval_hours || 6);
      intervalField.append(intervalInput);

      const delayField = document.createElement("label");
      delayField.className = "ui-field";
      delayField.append("新版本延迟防雷（小时，0–168）");
      const delayInput = document.createElement("input");
      delayInput.type = "number";
      delayInput.className = "ui-input";
      delayInput.name = "delay_hours";
      delayInput.min = "0";
      delayInput.max = "168";
      delayInput.value = String(policy.delay_hours ?? 24);
      delayField.append(delayInput);

      const winStartField = document.createElement("label");
      winStartField.className = "ui-field";
      winStartField.append("维护时间窗开始（HH:MM）");
      const winStartInput = document.createElement("input");
      winStartInput.type = "text";
      winStartInput.className = "ui-input";
      winStartInput.name = "window_start";
      winStartInput.value = policy.window_start || "02:00";
      winStartInput.placeholder = "02:00";
      winStartField.append(winStartInput);

      const winEndField = document.createElement("label");
      winEndField.className = "ui-field";
      winEndField.append("维护时间窗结束（HH:MM）");
      const winEndInput = document.createElement("input");
      winEndInput.type = "text";
      winEndInput.className = "ui-input";
      winEndInput.name = "window_end";
      winEndInput.value = policy.window_end || "05:00";
      winEndInput.placeholder = "05:00";
      winEndField.append(winEndInput);

      const backupWrap = document.createElement("label");
      backupWrap.className = "ui-switch ui-field--full";
      const backupInput = document.createElement("input");
      backupInput.type = "checkbox";
      backupInput.className = "ui-switch__input";
      backupInput.role = "switch";
      backupInput.name = "backup_before_update";
      backupInput.checked = Boolean(policy.backup_before_update);
      const backupTrack = document.createElement("span");
      backupTrack.className = "ui-switch__track";
      backupTrack.setAttribute("aria-hidden", "true");
      const backupLabel = document.createElement("span");
      backupLabel.className = "ui-switch__label";
      backupLabel.textContent = "更新前自动创建备份快照";
      backupWrap.append(backupInput, backupTrack, backupLabel);

      grid.append(intervalField, delayField, winStartField, winEndField, backupWrap);

      const footer = document.createElement("div");
      footer.className = "auto-form__footer";
      const saveBtn = document.createElement("button");
      saveBtn.type = "submit";
      saveBtn.id = "schedule-autoupdate-save";
      saveBtn.className = "ui-btn ui-btn--sm";
      saveBtn.textContent = "保存自动更新策略";
      footer.append(saveBtn);

      form.append(enableWrap, grid, footer);
      form.addEventListener("submit", async (event) => {
        event.preventDefault();
        saveBtn.disabled = true;
        try {
          const payload = await sendPluginJSON("api/schedules/auto-update", {
            enabled: enableInput.checked,
            interval_hours: Math.max(1, Math.min(168, Number(intervalInput.value) || 6)),
            delay_hours: Math.max(0, Math.min(168, Number(delayInput.value) || 0)),
            window_start: winStartInput.value.trim(),
            window_end: winEndInput.value.trim(),
            backup_before_update: backupInput.checked,
          }, { method: "PUT" });
          if (payload.schedules) scheduleState = payload.schedules;
          showStatus("后台自动更新策略已保存。", false);
          renderAutoUpdate();
        } catch (err) {
          showStatus(err.message || "保存自动更新策略失败", true);
        } finally {
          saveBtn.disabled = false;
        }
      });

      card.append(head, form);
      autoUpdatePanel.append(card);

      // Update check report card (if run)
      if (lastCheckReport) {
        const repCard = document.createElement("section");
        repCard.className = "ui-card auto-card";
        repCard.id = "automation-check-report";
        const repHead = document.createElement("div");
        repHead.className = "auto-card__head";
        const repH3 = document.createElement("h3");
        repH3.textContent = "最近巡检结果";
        const repMeta = document.createElement("span");
        repMeta.className = "hint";
        repMeta.textContent = `巡检完成：${lastCheckReport.checked_apps || 0} 个应用，${lastCheckReport.updates_available || 0} 个可更新，${lastCheckReport.applied || 0} 个已应用`;
        repHead.append(repH3, repMeta);
        repCard.append(repHead);

        const items = Array.isArray(lastCheckReport.items) ? lastCheckReport.items : [];
        if (items.length) {
          const wrap = document.createElement("div");
          wrap.className = "ui-table-wrap";
          const table = document.createElement("table");
          table.className = "ui-table";
          table.innerHTML = `<thead><tr><th>应用</th><th>状态</th><th>详情</th></tr></thead>`;
          const tbody = document.createElement("tbody");
          items.forEach((it) => {
            const tr = document.createElement("tr");
            const tdApp = document.createElement("td");
            tdApp.textContent = it.app_id || "—";
            const tdSt = document.createElement("td");
            const b = document.createElement("span");
            b.className = statusTone(it.status);
            b.textContent = statusLabel(it.status);
            tdSt.append(b);
            const tdDetail = document.createElement("td");
            const parts = [];
            if (it.safe_candidates?.length) parts.push(it.safe_candidates.map((c) => `${c.name}:${c.tag}`).join(", "));
            if (it.delayed_services?.length) parts.push(`延迟: ${it.delayed_services.join(", ")}`);
            if (it.skipped_reasons?.length) parts.push(it.skipped_reasons.join("; "));
            if (it.error) parts.push(it.error);
            tdDetail.textContent = parts.join(" · ") || "—";
            tr.append(tdApp, tdSt, tdDetail);
            tbody.append(tr);
          });
          table.append(tbody);
          wrap.append(table);
          repCard.append(wrap);
        }
        autoUpdatePanel.append(repCard);
      }

      // Per-app auto-update overrides
      const apps = getApps();
      const overrides = state.auto_update_apps || {};
      const appCard = document.createElement("section");
      appCard.className = "ui-card auto-card";
      const appHead = document.createElement("div");
      appHead.className = "auto-card__head";
      const appH3 = document.createElement("h3");
      appH3.textContent = "按应用自动更新覆盖";
      appHead.append(appH3);
      appCard.append(appHead);

      if (!apps.length) {
        const empty = document.createElement("p");
        empty.className = "hint";
        empty.textContent = "还没有应用";
        appCard.append(empty);
      } else {
        const wrap = document.createElement("div");
        wrap.className = "ui-table-wrap";
        const table = document.createElement("table");
        table.className = "ui-table";
        table.innerHTML = `<thead><tr>
          <th>应用</th>
          <th>应用开关</th>
          <th>覆盖策略</th>
          <th>最近检查</th>
          <th>操作</th>
        </tr></thead>`;
        const tbody = document.createElement("tbody");
        apps.forEach((app) => {
          const tr = document.createElement("tr");
          const ov = overrides[app.id];
          const appTd = document.createElement("td");
          appTd.textContent = app.name || app.id;

          const flagTd = document.createElement("td");
          const fb = document.createElement("span");
          fb.className = app.auto_update ? "ui-badge ui-badge--success" : "ui-badge";
          fb.textContent = app.auto_update ? "已开启" : "已关闭";
          flagTd.append(fb);

          const ovTd = document.createElement("td");
          ovTd.textContent = ov
            ? `${ov.enabled === false ? "禁用" : "启用"} · 延迟 ${ov.delay_hours ?? policy.delay_hours ?? 0}h`
            : "继承全局策略";

          const chkTd = document.createElement("td");
          chkTd.textContent = ov?.last_check_at ? formatTime(ov.last_check_at) : (policy.last_check_at ? formatTime(policy.last_check_at) : "—");

          const actTd = document.createElement("td");
          actTd.className = "auto-row-actions";
          const toggleBtn = document.createElement("button");
          toggleBtn.type = "button";
          toggleBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
          toggleBtn.textContent = ov ? (ov.enabled === false ? "恢复启用" : "单独禁用") : "单独覆盖";
          toggleBtn.addEventListener("click", async () => {
            try {
              const nextOv = {
                enabled: ov ? ov.enabled === false : true,
                delay_hours: ov?.delay_hours ?? policy.delay_hours ?? 24,
                backup_before_update: ov?.backup_before_update ?? Boolean(policy.backup_before_update),
              };
              const payload = await sendPluginJSON(`api/schedules/auto-update/apps/${encodeURIComponent(app.id)}`, nextOv, { method: "PUT" });
              if (payload.schedules) scheduleState = payload.schedules;
              showStatus(`已更新 ${app.id} 的自动更新覆盖策略。`, false);
              renderAutoUpdate();
            } catch (err) {
              showStatus(err.message || "更新失败", true);
            }
          });
          actTd.append(toggleBtn);
          if (ov) {
            const resetBtn = document.createElement("button");
            resetBtn.type = "button";
            resetBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
            resetBtn.textContent = "恢复继承";
            resetBtn.addEventListener("click", async () => {
              try {
                const payload = await sendPluginDelete(`api/schedules/auto-update/apps/${encodeURIComponent(app.id)}`);
                if (payload.schedules) scheduleState = payload.schedules;
                showStatus(`已重置 ${app.id} 为继承全局自动更新策略。`, false);
                renderAutoUpdate();
              } catch (err) {
                showStatus(err.message || "重置失败", true);
              }
            });
            actTd.append(resetBtn);
          }

          tr.append(appTd, flagTd, ovTd, chkTd, actTd);
          tbody.append(tr);
        });
        table.append(tbody);
        wrap.append(table);
        appCard.append(wrap);
      }
      autoUpdatePanel.append(appCard);
    };

    const renderAll = () => {
      renderBackupSchedules();
      renderAutoUpdate();
    };

    return {
      load: loadSchedules,
      render: renderAll,
    };
  };

  window.DockerAppAutomationView = { createAutomationView };
})();
