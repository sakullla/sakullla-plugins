// Automation & Scheduled Policies view (R5, R6, R7, R11) for docker-app v0.5.0.
// Manages Scheduled Backups (global + per-app overrides + retention + stop-for-consistency)
// and Background Auto-Update Policies (status strip + maintenance window + delay guard + check-updates).
(() => {
  const CRON_PRESETS = {
    daily: "0 3 * * *",
    weekly: "0 3 * * 0",
    every12h: "0 */12 * * *",
  };

  const MONTH_NAMES = {
    JAN: 1, FEB: 2, MAR: 3, APR: 4,
    MAY: 5, JUN: 6, JUL: 7, AUG: 8,
    SEP: 9, OCT: 10, NOV: 11, DEC: 12,
  };

  const DOW_NAMES = {
    SUN: 0, MON: 1, TUE: 2, WED: 3,
    THU: 4, FRI: 5, SAT: 6,
  };

  const DOW_ZH = ["日", "一", "二", "三", "四", "五", "六"];

  const pad2 = (n) => String(Math.max(0, Math.floor(Number(n) || 0))).padStart(2, "0");

  const presetForCron = (cron) => {
    const trimmed = String(cron || "").trim();
    if (trimmed === CRON_PRESETS.daily) return "daily";
    if (trimmed === CRON_PRESETS.weekly) return "weekly";
    if (trimmed === CRON_PRESETS.every12h) return "every12h";
    return "custom";
  };

  const parseCronToken = (raw, min, max, nameMap, isDow) => {
    const s = String(raw || "").trim().toUpperCase();
    if (!s) return null;
    if (nameMap && Object.prototype.hasOwnProperty.call(nameMap, s)) {
      return nameMap[s];
    }
    if (!/^\d+$/.test(s)) return null;
    const n = Number(s);
    if (!Number.isInteger(n) || n < min || n > max) return null;
    if (isDow && n === 7) return 0;
    return n;
  };

  const parseCronField = (rawField, min, max, nameMap, isDow) => {
    const field = String(rawField || "").trim();
    if (!field) return null;
    const values = new Set();
    const wildcard = field === "*";
    const parts = field.split(",");
    for (const part of parts) {
      if (!part) return null;
      const slashParts = part.split("/");
      if (slashParts.length > 2) return null;
      const rangePart = slashParts[0];
      let step = 1;
      if (slashParts.length === 2) {
        if (!/^\d+$/.test(slashParts[1])) return null;
        step = Number(slashParts[1]);
        if (!Number.isInteger(step) || step <= 0) return null;
      }
      let start = min;
      let end = max;
      if (rangePart === "*") {
        start = min;
        end = isDow ? 6 : max;
      } else if (rangePart.includes("-")) {
        const bounds = rangePart.split("-");
        if (bounds.length !== 2) return null;
        const rawStart = parseCronToken(bounds[0], min, max, nameMap, false);
        const rawEnd = parseCronToken(bounds[1], min, max, nameMap, false);
        if (rawStart === null || rawEnd === null || rawStart > rawEnd) return null;
        start = rawStart;
        end = rawEnd;
      } else {
        const single = parseCronToken(rangePart, min, max, nameMap, isDow);
        if (single === null) return null;
        if (slashParts.length === 2) {
          start = single;
          end = isDow ? 6 : max;
        } else {
          values.add(single);
          continue;
        }
      }
      for (let v = start; v <= end; v += step) {
        values.add(isDow && v === 7 ? 0 : v);
      }
    }
    if (!values.size) return null;
    return { values, wildcard, raw: field };
  };

  const parseCron = (raw) => {
    const trimmed = String(raw || "").trim();
    if (!trimmed || trimmed.length > 128 || /[\x00\r\n]/.test(trimmed)) {
      return { valid: false, error: "Cron 表达式无效，需为合法的 5 段格式（分 时 日 月 周）" };
    }
    if (trimmed.startsWith("@")) {
      const lower = trimmed.toLowerCase();
      const parts = lower.split(/\s+/);
      if (parts[0] === "@hourly" && parts.length === 1) return { ...parseCron("0 * * * *"), expr: "@hourly", presetLabel: "每小时整点执行" };
      if ((parts[0] === "@daily" || parts[0] === "@midnight") && parts.length === 1) return { ...parseCron("0 0 * * *"), expr: parts[0], presetLabel: "每天 00:00 执行" };
      if (parts[0] === "@weekly" && parts.length === 1) return { ...parseCron("0 0 * * 0"), expr: "@weekly", presetLabel: "每周日 00:00 执行" };
      if (parts[0] === "@monthly" && parts.length === 1) return { ...parseCron("0 0 1 * *"), expr: "@monthly", presetLabel: "每月 1 日 00:00 执行" };
      if (parts[0] === "@every" && parts.length === 2) {
        const m = parts[1].match(/^(\d+)([hm])$/);
        if (m) {
          const n = Number(m[1]);
          const unit = m[2];
          if (unit === "h" && n >= 1 && n <= 168) {
            return {
              valid: true,
              expr: `@every ${n}h`,
              intervalMs: n * 3600 * 1000,
              presetLabel: `每隔 ${n} 小时执行一次`,
            };
          }
          if (unit === "m" && n >= 1 && n <= 1440) {
            return {
              valid: true,
              expr: `@every ${n}m`,
              intervalMs: n * 60 * 1000,
              presetLabel: `每隔 ${n} 分钟执行一次`,
            };
          }
        }
      }
      return { valid: false, error: "不支持的 Cron 预设，请使用标准 5 段表达式（例如 0 3 * * *）" };
    }
    const fields = trimmed.split(/\s+/);
    if (fields.length !== 5) {
      return { valid: false, error: "Cron 表达式必须为 5 段（分 时 日 月 周），例如 0 3 * * *" };
    }
    const minute = parseCronField(fields[0], 0, 59, null, false);
    const hour = parseCronField(fields[1], 0, 23, null, false);
    const dom = parseCronField(fields[2], 1, 31, null, false);
    const month = parseCronField(fields[3], 1, 12, MONTH_NAMES, false);
    const dow = parseCronField(fields[4], 0, 7, DOW_NAMES, true);
    if (!minute || !hour || !dom || !month || !dow) {
      return { valid: false, error: "Cron 字段取值超出范围或格式有误（分 0-59，时 0-23，日 1-31，月 1-12，周 0-7）" };
    }
    return {
      valid: true,
      expr: fields.join(" "),
      fields,
      minute,
      hour,
      dom,
      month,
      dow,
    };
  };

  const describeDow = (dowField) => {
    const sorted = [...dowField.values].sort((a, b) => a - b);
    if (sorted.length === 7) return "每天";
    if (sorted.length === 5 && sorted[0] === 1 && sorted[4] === 5) return "每周一至周五";
    if (sorted.length === 2 && sorted[0] === 0 && sorted[1] === 6) return "每周六、周日";
    return `每周${sorted.map((d) => DOW_ZH[d] || d).join("、")}`;
  };

  const describeCron = (raw) => {
    const parsed = parseCron(raw);
    if (!parsed.valid) return parsed;
    if (parsed.presetLabel) return { ...parsed, description: parsed.presetLabel };

    const [minRaw, hourRaw, domRaw, monthRaw, dowRaw] = parsed.fields;
    const minVals = [...parsed.minute.values].sort((a, b) => a - b);
    const hourVals = [...parsed.hour.values].sort((a, b) => a - b);

    if (domRaw === "*" && monthRaw === "*" && dowRaw === "*") {
      const minStep = minRaw.match(/^\*\/(\d+)$/);
      if (minStep && hourRaw === "*") {
        return { ...parsed, description: `每 ${minStep[1]} 分钟执行一次` };
      }
      if (minRaw === "*" && hourRaw === "*") {
        return { ...parsed, description: "每分钟执行一次" };
      }
      const hourStep = hourRaw.match(/^\*\/(\d+)$/);
      if (hourStep && minVals.length === 1) {
        return {
          ...parsed,
          description: minVals[0] === 0
            ? `每隔 ${hourStep[1]} 小时的整点执行`
            : `每隔 ${hourStep[1]} 小时的第 ${minVals[0]} 分执行`,
        };
      }
      if (hourRaw === "*" && minVals.length === 1) {
        return {
          ...parsed,
          description: minVals[0] === 0 ? "每小时整点执行" : `每小时第 ${minVals[0]} 分执行`,
        };
      }
      if (minVals.length === 1 && hourVals.length === 1) {
        return { ...parsed, description: `每天 ${pad2(hourVals[0])}:${pad2(minVals[0])} 执行` };
      }
      if (minVals.length === 1 && hourVals.length <= 4) {
        return {
          ...parsed,
          description: `每天 ${hourVals.map((h) => `${pad2(h)}:${pad2(minVals[0])}`).join("、")} 执行`,
        };
      }
    }

    if (domRaw === "*" && monthRaw === "*" && dowRaw !== "*" && minVals.length === 1 && hourVals.length === 1) {
      return {
        ...parsed,
        description: `${describeDow(parsed.dow)} ${pad2(hourVals[0])}:${pad2(minVals[0])} 执行`,
      };
    }

    if (domRaw !== "*" && monthRaw === "*" && dowRaw === "*" && minVals.length === 1 && hourVals.length === 1) {
      const domVals = [...parsed.dom.values].sort((a, b) => a - b);
      if (domVals.length <= 4) {
        return {
          ...parsed,
          description: `每月 ${domVals.join("、")} 日 ${pad2(hourVals[0])}:${pad2(minVals[0])} 执行`,
        };
      }
    }

    return {
      ...parsed,
      description: `按自定义规则调度（分 ${minRaw} · 时 ${hourRaw} · 日 ${domRaw} · 月 ${monthRaw} · 周 ${dowRaw}）`,
    };
  };

  const nextCronRun = (raw, fromDate = new Date()) => {
    const parsed = parseCron(raw);
    if (!parsed.valid) return null;
    if (parsed.intervalMs) {
      return new Date(fromDate.getTime() + parsed.intervalMs);
    }
    const candidate = new Date(fromDate.getTime());
    candidate.setSeconds(0, 0);
    candidate.setMinutes(candidate.getMinutes() + 1);

    const limit = fromDate.getTime() + 366 * 24 * 60 * 60 * 1000;
    let guard = 0;
    while (candidate.getTime() <= limit && guard < 600000) {
      guard += 1;
      const month = candidate.getMonth() + 1;
      if (!parsed.month.values.has(month)) {
        candidate.setMonth(candidate.getMonth() + 1, 1);
        candidate.setHours(0, 0, 0, 0);
        continue;
      }
      const dom = candidate.getDate();
      const dow = candidate.getDay();
      const domMatch = parsed.dom.values.has(dom);
      const dowMatch = parsed.dow.values.has(dow);
      let dayOk = false;
      if (parsed.dom.wildcard && parsed.dow.wildcard) dayOk = true;
      else if (parsed.dom.wildcard) dayOk = dowMatch;
      else if (parsed.dow.wildcard) dayOk = domMatch;
      else dayOk = domMatch || dowMatch;
      if (!dayOk) {
        candidate.setDate(candidate.getDate() + 1);
        candidate.setHours(0, 0, 0, 0);
        continue;
      }
      const hour = candidate.getHours();
      if (!parsed.hour.values.has(hour)) {
        candidate.setHours(hour + 1, 0, 0, 0);
        continue;
      }
      const minute = candidate.getMinutes();
      if (!parsed.minute.values.has(minute)) {
        candidate.setMinutes(minute + 1, 0, 0);
        continue;
      }
      return candidate;
    }
    return null;
  };

  const parseHHMM = (raw) => {
    const text = String(raw || "").trim();
    if (!text) return null;
    const m = text.match(/^(\d{2}):(\d{2})$/);
    if (!m) return null;
    const h = Number(m[1]);
    const min = Number(m[2]);
    if (!Number.isInteger(h) || !Number.isInteger(min) || h < 0 || h > 23 || min < 0 || min > 59) return null;
    return h * 60 + min;
  };

  const validateIntInput = (input, min, max, label) => {
    const raw = String(input?.value ?? "").trim();
    if (input?.validity?.badInput || !raw || !/^-?\d+$/.test(raw)) {
      input?.setAttribute("aria-invalid", "true");
      return { valid: false, error: `${label}需为 ${min}–${max} 之间的整数。`, input };
    }
    const value = Number(raw);
    if (!Number.isSafeInteger(value) || value < min || value > max) {
      input?.setAttribute("aria-invalid", "true");
      return { valid: false, error: `${label}需在 ${min}–${max} 之间。`, input };
    }
    input?.removeAttribute("aria-invalid");
    return { valid: true, value, input };
  };

  const isWithinMaintenanceWindow = (startRaw, endRaw, now = new Date()) => {
    const start = parseHHMM(startRaw);
    const end = parseHHMM(endRaw);
    if (start === null || end === null) return { configured: false, active: true };
    if (start === end) return { configured: false, active: true };
    const current = now.getHours() * 60 + now.getMinutes();
    const active = start < end
      ? (current >= start && current < end)
      : (current >= start || current < end);
    return { configured: true, active };
  };

  const localizeSkipReason = (reason) => {
    const text = String(reason || "").trim();
    if (!text) return "";
    const delayMatch = text.match(/^(?:delay_guard|delay guard)[_ ](\d+)h$/i);
    if (delayMatch) return `延迟防雷保护（${delayMatch[1]} 小时）`;
    if (/^major_version_bump$/i.test(text)) return "主版本跨度需人工确认";
    if (/^outside_window$/i.test(text)) return "当前不在维护时间窗内";
    if (/^auto_update_disabled$/i.test(text)) return "应用未开启自动更新";
    return text;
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
      overrideDialog,
      openDialog,
      panelJSON,
      sendPluginJSON,
      sendPluginDelete,
      showStatus,
      iconNode,
      getApps,
      getRepositories,
      formatTime,
      onTrackTask,
      onFreshness,
      onOpenReposTab,
      onOpenAppCompose,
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
    let activeOverride = null; // { kind: "backup" | "autoupdate", app, hasOverride, collectPayload }

    const formatTimestamp = (ts) => {
      if (!ts) return "—";
      if (typeof formatTime === "function") return formatTime(ts);
      return String(ts);
    };

    const appLabelCell = (app) => {
      const td = document.createElement("td");
      const wrap = document.createElement("div");
      wrap.className = "auto-app-cell";
      const display = app.meta?.display_name || app.name || app.id;
      const strong = document.createElement("strong");
      strong.textContent = display;
      wrap.append(strong);
      if (display !== app.id) {
        const sub = document.createElement("span");
        sub.className = "auto-app-cell__id resources-mono";
        sub.textContent = app.id;
        wrap.append(sub);
      }
      td.append(wrap);
      return td;
    };

    const appDisplayNameByID = (appID) => {
      const list = typeof getApps === "function" ? (getApps() || []) : [];
      const app = list.find((a) => a && a.id === appID);
      return app?.meta?.display_name || app?.name || appID || "—";
    };

    const repoNameByID = (repoID) => {
      if (!repoID) return "";
      const repos = typeof getRepositories === "function" ? (getRepositories() || []) : [];
      const found = repos.find((r) => r && r.id === repoID);
      return found ? (found.name || found.id) : repoID;
    };

    const makeSwitch = ({ name, checked, label, id }) => {
      const wrap = document.createElement("label");
      wrap.className = "ui-switch";
      const input = document.createElement("input");
      input.type = "checkbox";
      input.className = "ui-switch__input";
      input.role = "switch";
      if (name) input.name = name;
      if (id) input.id = id;
      input.checked = Boolean(checked);
      const track = document.createElement("span");
      track.className = "ui-switch__track";
      track.setAttribute("aria-hidden", "true");
      const text = document.createElement("span");
      text.className = "ui-switch__label";
      text.textContent = label;
      wrap.append(input, track, text);
      return { wrap, input };
    };

    const fillRepoSelect = (select, currentID) => {
      const repos = typeof getRepositories === "function" ? (getRepositories() || []) : [];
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

    const buildEmptyS3Notice = (message) => {
      const box = document.createElement("div");
      box.className = "auto-empty-s3-notice";
      box.setAttribute("role", "status");
      const text = document.createElement("span");
      text.textContent = message;
      box.append(text);
      if (typeof onOpenReposTab === "function") {
        const btn = document.createElement("button");
        btn.type = "button";
        btn.className = "ui-btn ui-btn--secondary ui-btn--sm";
        btn.textContent = "前往配置 S3 仓库";
        btn.addEventListener("click", () => {
          if (overrideDialog?.open) overrideDialog.close();
          onOpenReposTab();
        });
        box.append(btn);
      }
      return box;
    };

    const updateCronPreviewEl = (previewEl, cronInput) => {
      if (!previewEl || !cronInput) return { valid: true };
      const info = describeCron(cronInput.value);
      previewEl.replaceChildren();
      if (!info.valid) {
        previewEl.dataset.invalid = "true";
        cronInput.setAttribute("aria-invalid", "true");
        const err = document.createElement("span");
        err.className = "cron-preview__error";
        err.textContent = info.error;
        previewEl.append(err);
        return info;
      }
      delete previewEl.dataset.invalid;
      cronInput.removeAttribute("aria-invalid");
      const desc = document.createElement("span");
      desc.className = "cron-preview__desc";
      desc.textContent = info.description;
      const next = nextCronRun(cronInput.value);
      const nextEl = document.createElement("span");
      nextEl.className = "cron-preview__next";
      nextEl.textContent = next ? `下次预计执行：${formatTimestamp(next)}` : "未来一年内无匹配执行时间";
      previewEl.append(desc, nextEl);
      return info;
    };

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
        if (typeof onFreshness === "function") onFreshness(new Date());
        renderAll();
      } catch (err) {
        showStatus(err.message || "读取定时策略失败", true);
      } finally {
        loading = false;
      }
    };

    // ── Per-app Policy Override Dialog (#schedule-app-override-dialog) ────────
    const overrideForm = overrideDialog?.querySelector("#schedule-override-form") || null;
    const overrideKicker = overrideDialog?.querySelector("#schedule-override-kicker") || null;
    const overrideTitle = overrideDialog?.querySelector("#schedule-override-title") || null;
    const overrideDesc = overrideDialog?.querySelector("#schedule-override-desc") || null;
    const overrideFeedback = overrideDialog?.querySelector("#schedule-override-feedback") || null;
    const overrideFields = overrideDialog?.querySelector("#schedule-override-fields") || null;
    const overrideResetBtn = overrideDialog?.querySelector("#schedule-override-reset") || null;
    const overrideSubmitBtn = overrideDialog?.querySelector("#schedule-override-submit") || null;

    const setOverrideFeedback = (msg) => {
      if (!overrideFeedback) return;
      overrideFeedback.textContent = msg || "";
      overrideFeedback.hidden = !msg;
    };

    const openBackupOverrideDialog = (app, opener) => {
      if (!overrideDialog || !overrideFields) return;
      const state = scheduleState || { backup_default: {}, backup_apps: {} };
      const def = state.backup_default || {};
      const ov = (state.backup_apps || {})[app.id] || null;
      const eff = ov || def;
      const display = app.meta?.display_name || app.name || app.id;
      const repos = typeof getRepositories === "function" ? (getRepositories() || []) : [];

      if (overrideKicker) overrideKicker.textContent = "BACKUP SCHEDULE OVERRIDE";
      if (overrideTitle) overrideTitle.textContent = `配置定时备份策略 · ${display}`;
      if (overrideDesc) {
        overrideDesc.textContent = ov
          ? `当前为 ${app.id} 启用了独立定时备份策略，可随时修改或恢复继承全局配置。`
          : `为 ${app.id} 设置独立定时备份参数（保存后将覆盖全局默认策略）。`;
      }
      setOverrideFeedback("");
      overrideFields.replaceChildren();

      const { wrap: enWrap, input: enInput } = makeSwitch({
        name: "enabled",
        checked: ov ? Boolean(ov.enabled) : true,
        label: "启用此应用定时备份",
      });

      const bodyWrap = document.createElement("div");
      bodyWrap.className = "auto-form-sections auto-form-sections--dialog";
      const syncMuted = () => { bodyWrap.dataset.muted = String(!enInput.checked); };

      const schedGrid = document.createElement("div");
      schedGrid.className = "ui-form-grid";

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
      const initialCron = eff.cron || CRON_PRESETS.daily;
      presetSelect.value = presetForCron(initialCron);
      presetField.append(presetSelect);

      const cronField = document.createElement("label");
      cronField.className = "ui-field";
      cronField.append("5 段 Cron 表达式");
      const cronInput = document.createElement("input");
      cronInput.className = "ui-input";
      cronInput.name = "cron";
      cronInput.value = initialCron;
      cronInput.placeholder = "0 3 * * *";
      cronInput.autocomplete = "off";
      cronInput.spellcheck = false;
      cronField.append(cronInput);

      const cronPreview = document.createElement("div");
      cronPreview.className = "cron-preview ui-field--full";
      cronPreview.setAttribute("role", "status");
      cronPreview.setAttribute("aria-live", "polite");

      const repoField = document.createElement("label");
      repoField.className = "ui-field ui-field--full";
      repoField.append("目标 S3 仓库");
      const repoSelect = document.createElement("select");
      repoSelect.className = "ui-select";
      repoSelect.name = "repository_id";
      fillRepoSelect(repoSelect, eff.repository_id || "");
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
      keepInput.step = "1";
      keepInput.value = String(eff.keep_last || 7);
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
      ageInput.step = "1";
      ageInput.value = String(Number(eff.max_age_days || 0));
      ageField.append(ageInput);

      const { wrap: stopWrap, input: stopInput } = makeSwitch({
        name: "stop_for_consistency",
        checked: Boolean(eff.stop_for_consistency),
        label: "备份前暂停应用并在归档完成后自动恢复运行",
      });
      stopWrap.classList.add("ui-field--full");

      presetSelect.addEventListener("change", () => {
        if (CRON_PRESETS[presetSelect.value]) cronInput.value = CRON_PRESETS[presetSelect.value];
        updateCronPreviewEl(cronPreview, cronInput);
      });
      cronInput.addEventListener("input", () => {
        presetSelect.value = presetForCron(cronInput.value);
        updateCronPreviewEl(cronPreview, cronInput);
      });
      keepInput.addEventListener("input", () => {
        const res = validateIntInput(keepInput, 1, 64, "保留最近快照数");
        setOverrideFeedback(res.valid ? "" : res.error);
      });
      ageInput.addEventListener("input", () => {
        const res = validateIntInput(ageInput, 0, 365, "最长保留天数");
        setOverrideFeedback(res.valid ? "" : res.error);
      });
      enInput.addEventListener("change", syncMuted);
      syncMuted();
      updateCronPreviewEl(cronPreview, cronInput);

      schedGrid.append(presetField, cronField, cronPreview, repoField, keepField, ageField, stopWrap);
      const sources = [...new Set((app.mounts || []).filter((bind) => bind.kind === "host")
        .map((bind) => bind.source).filter((source) => source?.startsWith("/") && !/^\/+$/u.test(source)))];
      const hostInputs = sources.map((source) => {
        const { wrap, input } = makeSwitch({
          name: "host_binds", checked: Boolean(ov?.host_binds?.includes(source)), label: source,
        });
        input.value = source;
        wrap.classList.add("ui-field--full");
        return { wrap, input };
      });
      if (hostInputs.length) {
        const hint = document.createElement("p");
        hint.className = "hint ui-field--full";
        hint.textContent = "仅本应用定时备份包含勾选的宿主机挂载，恢复到独立工作区。";
        schedGrid.append(hint, ...hostInputs.map(({ wrap }) => wrap));
      }
      bodyWrap.append(schedGrid);
      overrideFields.append(enWrap);
      if (!repos.length) {
        overrideFields.append(buildEmptyS3Notice("尚未配置任何 S3 备份仓库，定时备份将在配置仓库后生效。"));
      }
      overrideFields.append(bodyWrap);

      if (overrideResetBtn) overrideResetBtn.hidden = !ov;

      activeOverride = {
        kind: "backup",
        app,
        hasOverride: Boolean(ov),
        validateAndCollect: () => {
          const cronCheck = updateCronPreviewEl(cronPreview, cronInput);
          if (!cronCheck.valid) {
            return { error: cronCheck.error, focusEl: cronInput };
          }
          const keepCheck = validateIntInput(keepInput, 1, 64, "保留最近快照数");
          if (!keepCheck.valid) {
            return { error: keepCheck.error, focusEl: keepInput };
          }
          const ageCheck = validateIntInput(ageInput, 0, 365, "最长保留天数");
          if (!ageCheck.valid) {
            return { error: ageCheck.error, focusEl: ageInput };
          }
          return {
            endpoint: `api/schedules/backup/apps/${encodeURIComponent(app.id)}`,
            payload: {
              enabled: enInput.checked,
              cron: cronInput.value.trim(),
              repository_id: repoSelect.value,
              keep_last: keepCheck.value,
              max_age_days: ageCheck.value,
              stop_for_consistency: stopInput.checked,
              host_binds: hostInputs.filter(({ input }) => input.checked).map(({ input }) => input.value),
            },
          };
        },
      };

      if (typeof openDialog === "function") openDialog(overrideDialog, opener || null);
      else overrideDialog.showModal();
    };

    // A last-check record can exist without any policy override.
    const hasUpdatePolicy = (entry) => entry && [
      "enabled", "interval_hours", "cron", "window_start", "window_end", "delay_hours", "backup_before_update",
    ].some((key) => entry[key] != null && entry[key] !== "");

    // Mirrors appAutoUpdateEnabled and ScheduleState.EffectiveAutoUpdatePolicy.
    const effectiveUpdate = (app, policy, override) => {
      const enabled = override?.enabled ?? Boolean(policy.enabled && app.auto_update);
      const cron = override?.cron || (override?.interval_hours == null && policy.cron);
      const interval = override?.interval_hours ?? policy.interval_hours;
      const schedule = cron || `每 ${interval || 6} 小时`;
      const win = override?.window_start && override?.window_end ? override : policy;
      const windowText = win.window_start && win.window_end ? `${win.window_start} – ${win.window_end}` : "全天允许";
      const delay = override?.delay_hours ?? policy.delay_hours ?? 0;
      const backup = override?.backup_before_update ?? policy.backup_before_update;
      return { enabled, schedule, windowText, delay, backup };
    };

    const openAutoUpdateOverrideDialog = (app, opener) => {
      if (!overrideDialog || !overrideFields) return;
      const state = scheduleState || { auto_update: {}, auto_update_apps: {} };
      const policy = state.auto_update || {};
      const entry = state.auto_update_apps?.[app.id];
      const ov = hasUpdatePolicy(entry) ? entry : null;
      const display = app.meta?.display_name || app.name || app.id;
      const repos = typeof getRepositories === "function" ? (getRepositories() || []) : [];

      if (overrideKicker) overrideKicker.textContent = "AUTO-UPDATE POLICY OVERRIDE";
      if (overrideTitle) overrideTitle.textContent = `配置自动更新策略 · ${display}`;
      if (overrideDesc) {
        overrideDesc.textContent = ov
          ? `当前为 ${app.id} 启用了独立自动更新覆盖参数，可随时调整或恢复继承全局策略。`
          : `为 ${app.id} 独立配置自动更新参与态、新版本延迟防雷小时数与更新前备份快照。`;
      }
      setOverrideFeedback("");
      overrideFields.replaceChildren();

      const appFlagBox = document.createElement("div");
      appFlagBox.className = "auto-compose-flag-banner";
      const flagCopy = document.createElement("span");
      flagCopy.textContent = app.auto_update
        ? "应用开关已开启。保存独立策略后，以此处的开关为准。"
        : "应用开关已关闭。独立启用后，即使全局或应用开关关闭也会参与更新。";
      appFlagBox.append(flagCopy);
      if (typeof onOpenAppCompose === "function") {
        const linkBtn = document.createElement("button");
        linkBtn.type = "button";
        linkBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
        linkBtn.textContent = "前往应用 Compose 修改";
        linkBtn.addEventListener("click", () => {
          if (overrideDialog.open) overrideDialog.close();
          onOpenAppCompose(app.id);
        });
        appFlagBox.append(linkBtn);
      }

      const { wrap: enWrap, input: enInput } = makeSwitch({
        name: "enabled",
        checked: effectiveUpdate(app, policy, ov).enabled,
        label: "允许此应用参与后台自动更新",
      });

      const bodyWrap = document.createElement("div");
      bodyWrap.className = "auto-form-sections auto-form-sections--dialog";
      const syncMuted = () => { bodyWrap.dataset.muted = String(!enInput.checked); };

      const grid = document.createElement("div");
      grid.className = "ui-form-grid";

      const delayField = document.createElement("label");
      delayField.className = "ui-field ui-field--full";
      delayField.append("新版本延迟防雷（小时，0–168）");
      const delayInput = document.createElement("input");
      delayInput.type = "number";
      delayInput.className = "ui-input";
      delayInput.name = "delay_hours";
      delayInput.min = "0";
      delayInput.max = "168";
      delayInput.step = "1";
      const globalDelayHours = Number(policy.delay_hours || 0);
      delayInput.value = String(ov?.delay_hours != null ? Number(ov.delay_hours) : globalDelayHours);
      delayField.append(delayInput);

      const { wrap: backupWrap, input: backupInput } = makeSwitch({
        name: "backup_before_update",
        checked: ov?.backup_before_update ?? Boolean(policy.backup_before_update),
        label: "更新前自动创建备份快照",
      });
      backupWrap.classList.add("ui-field--full");

      const emptyS3Notice = buildEmptyS3Notice("尚未配置 S3 仓库，开启「更新前自动创建备份快照」前请先添加仓库。");
      const syncS3Notice = () => {
        emptyS3Notice.hidden = repos.length > 0 || !backupInput.checked;
      };
      delayInput.addEventListener("input", () => {
        const res = validateIntInput(delayInput, 0, 168, "新版本延迟防雷小时数");
        setOverrideFeedback(res.valid ? "" : res.error);
      });
      backupInput.addEventListener("change", syncS3Notice);
      enInput.addEventListener("change", syncMuted);
      syncMuted();
      syncS3Notice();

      grid.append(delayField, backupWrap);
      bodyWrap.append(grid, emptyS3Notice);
      overrideFields.append(appFlagBox, enWrap, bodyWrap);

      if (overrideResetBtn) overrideResetBtn.hidden = !ov;

      activeOverride = {
        kind: "autoupdate",
        app,
        hasOverride: Boolean(ov),
        validateAndCollect: () => {
          const delayCheck = validateIntInput(delayInput, 0, 168, "新版本延迟防雷小时数");
          if (!delayCheck.valid) {
            return { error: delayCheck.error, focusEl: delayInput };
          }
          return {
            endpoint: `api/schedules/auto-update/apps/${encodeURIComponent(app.id)}`,
            payload: {
              enabled: enInput.checked,
              cron: ov?.cron,
              interval_hours: ov?.interval_hours,
              window_start: ov?.window_start,
              window_end: ov?.window_end,
              delay_hours: delayCheck.value,
              backup_before_update: backupInput.checked,
            },
          };
        },
      };

      if (typeof openDialog === "function") openDialog(overrideDialog, opener || null);
      else overrideDialog.showModal();
    };

    if (overrideForm && !overrideForm.dataset.boundOverride) {
      overrideForm.dataset.boundOverride = "true";
      overrideForm.addEventListener("submit", async (event) => {
        event.preventDefault();
        if (!activeOverride) return;
        const result = activeOverride.validateAndCollect();
        if (result.error) {
          setOverrideFeedback(result.error);
          if (result.focusEl) result.focusEl.focus();
          return;
        }
        setOverrideFeedback("");
        if (overrideSubmitBtn) overrideSubmitBtn.disabled = true;
        try {
          const payload = await sendPluginJSON(result.endpoint, result.payload, { method: "PUT" });
          if (payload.schedules) scheduleState = payload.schedules;
          const display = activeOverride.app.meta?.display_name || activeOverride.app.name || activeOverride.app.id;
          showStatus(
            activeOverride.kind === "backup"
              ? `已保存 ${display} 的定时备份覆盖策略。`
              : `已保存 ${display} 的自动更新覆盖策略。`,
            false,
          );
          if (overrideDialog.open) overrideDialog.close();
          if (activeOverride.kind === "backup") renderBackupSchedules();
          else renderAutoUpdate();
        } catch (err) {
          setOverrideFeedback(err.message || "保存单应用策略失败");
        } finally {
          if (overrideSubmitBtn) overrideSubmitBtn.disabled = false;
        }
      });
    }

    if (overrideResetBtn && !overrideResetBtn.dataset.boundOverride) {
      overrideResetBtn.dataset.boundOverride = "true";
      overrideResetBtn.addEventListener("click", async () => {
        if (!activeOverride || !activeOverride.hasOverride) return;
        const { kind, app } = activeOverride;
        const endpoint = kind === "backup"
          ? `api/schedules/backup/apps/${encodeURIComponent(app.id)}`
          : `api/schedules/auto-update/apps/${encodeURIComponent(app.id)}`;
        overrideResetBtn.disabled = true;
        setOverrideFeedback("");
        try {
          const payload = await sendPluginDelete(endpoint);
          if (payload.schedules) scheduleState = payload.schedules;
          const display = app.meta?.display_name || app.name || app.id;
          showStatus(`已重置 ${display} 为继承全局策略。`, false);
          if (overrideDialog.open) overrideDialog.close();
          if (kind === "backup") renderBackupSchedules();
          else renderAutoUpdate();
        } catch (err) {
          setOverrideFeedback(err.message || "恢复继承失败");
        } finally {
          overrideResetBtn.disabled = false;
        }
      });
    }

    // ── Global Backup Schedules Panel ─────────────────────────────────────────
    const renderBackupSchedules = () => {
      backupSchedulesPanel.replaceChildren();
      const state = scheduleState || { backup_default: {}, backup_apps: {}, backup_last_runs: {} };
      const def = state.backup_default || {};
      const repos = typeof getRepositories === "function" ? (getRepositories() || []) : [];

      const card = document.createElement("section");
      card.className = "ui-card auto-card";

      const head = document.createElement("div");
      head.className = "auto-card__head";
      const headLeft = document.createElement("div");
      headLeft.className = "auto-card__title-group";
      const h3 = document.createElement("h3");
      h3.textContent = "全局默认定时备份";
      const badge = document.createElement("span");
      badge.className = def.enabled ? "ui-badge ui-badge--success" : "ui-badge";
      badge.textContent = def.enabled ? "已开启" : "已关闭";
      headLeft.append(h3, badge);
      head.append(headLeft);

      const form = document.createElement("form");
      form.id = "schedule-backup-default-form";
      form.className = "auto-form";
      form.noValidate = true;

      const { wrap: enableWrap, input: enableInput } = makeSwitch({
        name: "enabled",
        checked: Boolean(def.enabled),
        label: "启用全局定时备份",
      });

      const sections = document.createElement("div");
      sections.className = "auto-form-sections";

      // Section 1: Schedule Plan
      const schedSection = document.createElement("fieldset");
      schedSection.className = "auto-form-section";
      const schedLegend = document.createElement("legend");
      schedLegend.textContent = "调度计划";
      schedSection.append(schedLegend);

      const schedGrid = document.createElement("div");
      schedGrid.className = "ui-form-grid auto-form-grid-2";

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

      const cronPreview = document.createElement("div");
      cronPreview.id = "schedule-backup-cron-preview";
      cronPreview.className = "cron-preview ui-field--full";
      cronPreview.setAttribute("role", "status");
      cronPreview.setAttribute("aria-live", "polite");

      schedGrid.append(presetField, cronField, cronPreview);
      schedSection.append(schedGrid);

      // Section 2: Retention & Consistency
      const retSection = document.createElement("fieldset");
      retSection.className = "auto-form-section";
      const retLegend = document.createElement("legend");
      retLegend.textContent = "保留与数据安全";
      retSection.append(retLegend);

      const retGrid = document.createElement("div");
      retGrid.className = "ui-form-grid auto-form-grid-2";

      const repoField = document.createElement("label");
      repoField.className = "ui-field ui-field--full";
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
      keepInput.step = "1";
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
      ageInput.step = "1";
      ageInput.value = String(Number(def.max_age_days || 0));
      ageField.append(ageInput);

      const retErrorEl = document.createElement("p");
      retErrorEl.className = "ui-error-text ui-field--full";
      retErrorEl.setAttribute("role", "alert");
      retErrorEl.hidden = true;

      const { wrap: stopWrap, input: stopInput } = makeSwitch({
        name: "stop_for_consistency",
        checked: Boolean(def.stop_for_consistency),
        label: "备份前暂停应用并在归档完成后自动恢复运行",
      });
      stopWrap.classList.add("ui-field--full");

      retGrid.append(repoField, keepField, ageField, retErrorEl, stopWrap);
      retSection.append(retGrid);

      sections.append(schedSection, retSection);

      const footer = document.createElement("div");
      footer.className = "auto-form__footer";
      const dirtyEl = document.createElement("span");
      dirtyEl.id = "schedule-backup-default-dirty";
      dirtyEl.className = "auto-dirty-marker";
      dirtyEl.setAttribute("role", "status");
      dirtyEl.textContent = "有未保存更改";
      dirtyEl.hidden = true;
      const saveBtn = document.createElement("button");
      saveBtn.type = "submit";
      saveBtn.id = "schedule-backup-default-save";
      saveBtn.className = "ui-btn ui-btn--sm";
      saveBtn.textContent = "保存定时备份策略";
      footer.append(dirtyEl, saveBtn);

      const snapshotBackupForm = () => JSON.stringify({
        enabled: enableInput.checked,
        cron: cronInput.value.trim(),
        repository_id: repoSelect.value,
        keep_last: String(keepInput.value),
        max_age_days: String(ageInput.value),
        stop_for_consistency: stopInput.checked,
      });
      const initialSnap = snapshotBackupForm();
      const validateBackupForm = () => {
        const cronInfo = updateCronPreviewEl(cronPreview, cronInput);
        const keepCheck = validateIntInput(keepInput, 1, 64, "保留最近快照数");
        const ageCheck = validateIntInput(ageInput, 0, 365, "最长保留天数");
        const rangeErr = !keepCheck.valid ? keepCheck.error : (!ageCheck.valid ? ageCheck.error : "");
        retErrorEl.textContent = rangeErr;
        retErrorEl.hidden = !rangeErr;
        if (!cronInfo.valid) return { valid: false, error: cronInfo.error, focusEl: cronInput };
        if (!keepCheck.valid) return { valid: false, error: keepCheck.error, focusEl: keepInput };
        if (!ageCheck.valid) return { valid: false, error: ageCheck.error, focusEl: ageInput };
        return { valid: true, cronInfo, keepCheck, ageCheck };
      };
      const syncBackupUI = () => {
        sections.dataset.muted = String(!enableInput.checked);
        dirtyEl.hidden = snapshotBackupForm() === initialSnap;
        validateBackupForm();
      };

      presetSelect.addEventListener("change", () => {
        if (CRON_PRESETS[presetSelect.value]) cronInput.value = CRON_PRESETS[presetSelect.value];
        syncBackupUI();
      });
      cronInput.addEventListener("input", () => {
        presetSelect.value = presetForCron(cronInput.value);
        syncBackupUI();
      });
      [enableInput, repoSelect, keepInput, ageInput, stopInput].forEach((el) => {
        el.addEventListener("input", syncBackupUI);
        el.addEventListener("change", syncBackupUI);
      });
      syncBackupUI();

      form.append(enableWrap);
      if (!repos.length) {
        form.append(buildEmptyS3Notice("当前尚未配置 S3 备份仓库，请先添加仓库再启用定时备份。"));
      }
      form.append(sections, footer);

      form.addEventListener("submit", async (event) => {
        event.preventDefault();
        const check = validateBackupForm();
        if (!check.valid) {
          showStatus(check.error, true);
          if (check.focusEl) check.focusEl.focus();
          return;
        }
        saveBtn.disabled = true;
        try {
          const payload = await sendPluginJSON("api/schedules/backup/default", {
            enabled: enableInput.checked,
            cron: cronInput.value.trim(),
            repository_id: repoSelect.value,
            keep_last: check.keepCheck.value,
            max_age_days: check.ageCheck.value,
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

      if (document.documentElement.hasAttribute("data-app-readonly")) {
        form.querySelectorAll("input, select").forEach((field) => { field.disabled = true; });
      }
      card.append(head, form);
      backupSchedulesPanel.append(card);

      // Per-app backup overrides table
      const appCard = document.createElement("section");
      appCard.className = "ui-card auto-card";
      const appHead = document.createElement("div");
      appHead.className = "auto-card__head";
      const appH3 = document.createElement("h3");
      appH3.textContent = "按应用定时备份覆盖";
      const appHint = document.createElement("span");
      appHint.className = "hint";
      appHint.textContent = "可为单个应用配置独立 Cron、目标仓库、保留份数与停服一致性";
      appHead.append(appH3, appHint);
      appCard.append(appHead);

      const apps = typeof getApps === "function" ? (getApps() || []) : [];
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
        table.className = "ui-table auto-table";
        table.innerHTML = `<thead><tr>
          <th>应用</th>
          <th>策略模式</th>
          <th>有效配置与差异</th>
          <th>最近执行</th>
          <th>操作</th>
        </tr></thead>`;
        const tbody = document.createElement("tbody");
        apps.forEach((app) => {
          const tr = document.createElement("tr");
          const ov = overrides[app.id];
          const run = lastRuns[app.id] || (ov ? { last_run_at: ov.last_run_at, last_status: ov.last_status, last_error: ov.last_error } : null);
          const eff = ov || def;

          const appTd = appLabelCell(app);

          const modeTd = document.createElement("td");
          const mBadge = document.createElement("span");
          mBadge.className = ov ? "ui-badge ui-badge--primary" : "ui-badge";
          mBadge.textContent = ov ? "自定义策略" : "继承全局策略";
          modeTd.append(mBadge);

          const cfgTd = document.createElement("td");
          const cfgWrap = document.createElement("div");
          cfgWrap.className = "auto-policy-cell";
          const mainText = document.createElement("span");
          const retText = eff.max_age_days > 0 ? `保留 ${eff.keep_last || 7} 份 / ${eff.max_age_days} 天` : `保留 ${eff.keep_last || 7} 份`;
          const cron = eff.cron || CRON_PRESETS.daily;
          mainText.textContent = eff.enabled ? (describeCron(cron).description || cron) : "已关闭";
          cfgWrap.append(mainText);
          if (eff.enabled) {
            const details = document.createElement("span");
            details.className = "hint";
            details.textContent = [eff.stop_for_consistency ? "备份前暂停应用" : "不停机备份",
              eff.repository_id ? repoNameByID(eff.repository_id) : "默认仓库", retText].join(" · ");
            cfgWrap.append(details);
          }
          cfgTd.append(cfgWrap);

          const runTd = document.createElement("td");
          runTd.className = "resources-col-nowrap";
          if (run && (run.last_status || run.last_run_at)) {
            const rBadge = document.createElement("span");
            rBadge.className = statusTone(run.last_status);
            rBadge.textContent = statusLabel(run.last_status);
            runTd.append(rBadge);
            if (run.last_run_at) runTd.append(" ", formatTimestamp(run.last_run_at));
            if (run.last_error) runTd.title = run.last_error;
          } else {
            runTd.textContent = "—";
          }

          const actTd = document.createElement("td");
          actTd.className = "auto-row-actions";
          const editBtn = document.createElement("button");
          editBtn.type = "button";
          editBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
          editBtn.dataset.scheduleEditBackup = app.id;
          editBtn.textContent = "配置策略";
          editBtn.addEventListener("click", () => openBackupOverrideDialog(app, editBtn));
          actTd.append(editBtn);

          if (ov) {
            const resetBtn = document.createElement("button");
            resetBtn.type = "button";
            resetBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
            resetBtn.textContent = "恢复继承";
            resetBtn.addEventListener("click", async () => {
              try {
                const payload = await sendPluginDelete(`api/schedules/backup/apps/${encodeURIComponent(app.id)}`);
                if (payload.schedules) scheduleState = payload.schedules;
                showStatus(`已重置 ${appDisplayNameByID(app.id)} 为继承全局备份策略。`, false);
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
        window.DockerAppUX.labelTableColumns(table);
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

    const renderAutoUpdateStatusStrip = (policy) => {
      const strip = document.createElement("section");
      strip.id = "automation-status-strip";
      strip.className = "ui-metric-grid auto-status-strip";
      strip.setAttribute("aria-label", "后台自动更新调度状态总览");

      const winStart = String(policy.window_start || "").trim();
      const winEnd = String(policy.window_end || "").trim();
      const winInfo = isWithinMaintenanceWindow(winStart, winEnd);
      const intervalHours = Number(policy.interval_hours || 6);
      const delayHours = Number(policy.delay_hours || 0);

      let nextCheckText = "已暂停";
      if (policy.enabled) {
        if (policy.last_check_at) {
          const lastDt = new Date(policy.last_check_at);
          if (!Number.isNaN(lastDt.getTime())) {
            const nextDt = new Date(lastDt.getTime() + intervalHours * 3600 * 1000);
            nextCheckText = nextDt.getTime() > Date.now() ? formatTimestamp(nextDt) : "即将巡检";
          } else {
            nextCheckText = `每 ${intervalHours} 小时`;
          }
        } else {
          nextCheckText = "待首次巡检";
        }
      }

      const lastCheckText = lastCheckReport?.checked_at
        ? formatTimestamp(lastCheckReport.checked_at)
        : (policy.last_check_at ? formatTimestamp(policy.last_check_at) : "暂无记录");
      const lastCheckSub = lastCheckReport
        ? `检查 ${lastCheckReport.checked_apps || 0} · 可更新 ${lastCheckReport.updates_available || 0} · 已应用 ${lastCheckReport.applied || 0}`
        : (policy.last_status ? `上次状态：${statusLabel(policy.last_status)}` : "点击右侧可立即巡检");

      const cards = [
        {
          label: "全局自动更新",
          value: policy.enabled ? "已开启" : "已关闭",
          sub: policy.enabled ? (policy.cron || `每 ${intervalHours} 小时巡检一次`) : "独立启用的应用仍会巡检",
          tone: policy.enabled ? "success" : "muted",
        },
        {
          label: "维护时间窗",
          value: winInfo.configured ? `${winStart} – ${winEnd}` : "全天允许",
          sub: winInfo.configured ? (winInfo.active ? "当前处于维护窗内" : "当前不在维护窗内") : "未限制时间窗",
          tone: winInfo.active ? "primary" : "muted",
        },
        {
          label: "下次预计巡检",
          value: nextCheckText,
          sub: delayHours > 0 ? `新版本延迟观察 ${delayHours} 小时` : "发现安全更新立即符合条件",
        },
        {
          label: "最近巡检",
          value: lastCheckText,
          sub: lastCheckSub,
        },
      ];

      cards.forEach((item) => {
        const el = document.createElement("div");
        el.className = "ui-metric auto-status-item";
        if (item.tone) el.dataset.tone = item.tone;
        const lbl = document.createElement("span");
        lbl.className = "ui-metric__label";
        lbl.textContent = item.label;
        const val = document.createElement("strong");
        val.className = "ui-metric__value";
        val.textContent = item.value;
        const sub = document.createElement("span");
        sub.className = "ui-metric__sub";
        sub.textContent = item.sub;
        el.append(lbl, val, sub);
        strip.append(el);
      });
      return strip;
    };

    // ── Background Auto-Update Panel ──────────────────────────────────────────
    const renderAutoUpdate = () => {
      autoUpdatePanel.replaceChildren();
      const state = scheduleState || { auto_update: {}, auto_update_apps: {} };
      const policy = state.auto_update || {};
      const repos = typeof getRepositories === "function" ? (getRepositories() || []) : [];

      autoUpdatePanel.append(renderAutoUpdateStatusStrip(policy));

      const card = document.createElement("section");
      card.className = "ui-card auto-card";

      const head = document.createElement("div");
      head.className = "auto-card__head";
      const headLeft = document.createElement("div");
      headLeft.className = "auto-card__title-group";
      const h3 = document.createElement("h3");
      h3.textContent = "全局后台自动更新策略";
      const badge = document.createElement("span");
      badge.className = policy.enabled ? "ui-badge ui-badge--success" : "ui-badge";
      badge.textContent = policy.enabled ? "已开启" : "已关闭";
      headLeft.append(h3, badge);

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
      head.append(headLeft, headActions);

      const form = document.createElement("form");
      form.id = "schedule-autoupdate-form";
      form.className = "auto-form";
      form.noValidate = true;

      const { wrap: enableWrap, input: enableInput } = makeSwitch({
        name: "enabled",
        checked: Boolean(policy.enabled),
        label: "启用后台自动更新",
      });

      const sections = document.createElement("div");
      sections.className = "auto-form-sections";

      // Section 1: Schedule & Maintenance Window
      const winSection = document.createElement("fieldset");
      winSection.className = "auto-form-section";
      const winLegend = document.createElement("legend");
      winLegend.textContent = "巡检周期与维护时间窗";
      winSection.append(winLegend);

      const winGrid = document.createElement("div");
      winGrid.className = "ui-form-grid auto-form-grid-2";

      const intervalField = document.createElement("label");
      intervalField.className = "ui-field ui-field--full";
      intervalField.append("检查周期（小时，1–168）");
      const intervalInput = document.createElement("input");
      intervalInput.type = "number";
      intervalInput.className = "ui-input";
      intervalInput.name = "interval_hours";
      intervalInput.min = "1";
      intervalInput.max = "168";
      intervalInput.step = "1";
      intervalInput.value = String(policy.interval_hours || 6);
      intervalField.append(intervalInput);

      const winStartField = document.createElement("label");
      winStartField.className = "ui-field";
      winStartField.append("维护时间窗开始（HH:MM）");
      const winStartInput = document.createElement("input");
      winStartInput.type = "text";
      winStartInput.className = "ui-input";
      winStartInput.name = "window_start";
      winStartInput.value = policy.window_start || "";
      winStartInput.placeholder = "02:00";
      winStartInput.autocomplete = "off";
      winStartField.append(winStartInput);

      const winEndField = document.createElement("label");
      winEndField.className = "ui-field";
      winEndField.append("维护时间窗结束（HH:MM）");
      const winEndInput = document.createElement("input");
      winEndInput.type = "text";
      winEndInput.className = "ui-input";
      winEndInput.name = "window_end";
      winEndInput.value = policy.window_end || "";
      winEndInput.placeholder = "05:00";
      winEndInput.autocomplete = "off";
      winEndField.append(winEndInput);

      const winErrorEl = document.createElement("p");
      winErrorEl.className = "ui-error-text ui-field--full";
      winErrorEl.setAttribute("role", "alert");
      winErrorEl.hidden = true;

      winGrid.append(intervalField, winStartField, winEndField, winErrorEl);
      winSection.append(winGrid);

      // Section 2: Release Safety & Pre-Update Backup
      const safeSection = document.createElement("fieldset");
      safeSection.className = "auto-form-section";
      const safeLegend = document.createElement("legend");
      safeLegend.textContent = "发布防雷与前置备份";
      safeSection.append(safeLegend);

      const safeGrid = document.createElement("div");
      safeGrid.className = "ui-form-grid auto-form-grid-2";

      const delayField = document.createElement("label");
      delayField.className = "ui-field ui-field--full";
      delayField.append("新版本延迟防雷（小时，0–168）");
      const delayInput = document.createElement("input");
      delayInput.type = "number";
      delayInput.className = "ui-input";
      delayInput.name = "delay_hours";
      delayInput.min = "0";
      delayInput.max = "168";
      delayInput.step = "1";
      const globalDelayHours = Number(policy.delay_hours || 0);
      delayInput.value = String(globalDelayHours);
      delayField.append(delayInput);

      const safeErrorEl = document.createElement("p");
      safeErrorEl.className = "ui-error-text ui-field--full";
      safeErrorEl.setAttribute("role", "alert");
      safeErrorEl.hidden = true;

      const { wrap: backupWrap, input: backupInput } = makeSwitch({
        name: "backup_before_update",
        checked: Boolean(policy.backup_before_update),
        label: "更新前自动创建备份快照",
      });
      backupWrap.classList.add("ui-field--full");

      const emptyS3Notice = buildEmptyS3Notice("尚未配置 S3 仓库，请先配置仓库后再启用「更新前自动创建备份快照」。");

      safeGrid.append(delayField, safeErrorEl, backupWrap);
      safeSection.append(safeGrid, emptyS3Notice);
      sections.append(winSection, safeSection);

      const footer = document.createElement("div");
      footer.className = "auto-form__footer";
      const dirtyEl = document.createElement("span");
      dirtyEl.id = "schedule-autoupdate-dirty";
      dirtyEl.className = "auto-dirty-marker";
      dirtyEl.setAttribute("role", "status");
      dirtyEl.textContent = "有未保存更改";
      dirtyEl.hidden = true;
      const saveBtn = document.createElement("button");
      saveBtn.type = "submit";
      saveBtn.id = "schedule-autoupdate-save";
      saveBtn.className = "ui-btn ui-btn--sm";
      saveBtn.textContent = "保存自动更新策略";
      footer.append(dirtyEl, saveBtn);

      const snapshotAutoForm = () => JSON.stringify({
        enabled: enableInput.checked,
        interval_hours: String(intervalInput.value),
        delay_hours: String(delayInput.value),
        window_start: winStartInput.value.trim(),
        window_end: winEndInput.value.trim(),
        backup_before_update: backupInput.checked,
      });
      const initialSnap = snapshotAutoForm();
      const validateWindow = () => {
        const ws = winStartInput.value.trim();
        const we = winEndInput.value.trim();
        if (!ws && !we) {
          winStartInput.removeAttribute("aria-invalid");
          winEndInput.removeAttribute("aria-invalid");
          return { valid: true, start: "", end: "" };
        }
        const wsOk = Boolean(ws) && parseHHMM(ws) !== null;
        const weOk = Boolean(we) && parseHHMM(we) !== null;
        if (!wsOk || !weOk) {
          if (!wsOk) winStartInput.setAttribute("aria-invalid", "true");
          else winStartInput.removeAttribute("aria-invalid");
          if (!weOk) winEndInput.setAttribute("aria-invalid", "true");
          else winEndInput.removeAttribute("aria-invalid");
          return {
            valid: false,
            error: "维护时间窗需同时填写合法的 24 小时 HH:MM（例如 02:00 与 05:00）",
            focusEl: !wsOk ? winStartInput : winEndInput,
          };
        }
        winStartInput.removeAttribute("aria-invalid");
        winEndInput.removeAttribute("aria-invalid");
        return { valid: true, start: ws, end: we };
      };
      const validateAutoForm = () => {
        const intervalCheck = validateIntInput(intervalInput, 1, 168, "检查周期小时数");
        const winCheck = validateWindow();
        const delayCheck = validateIntInput(delayInput, 0, 168, "新版本延迟防雷小时数");
        const winErr = !intervalCheck.valid ? intervalCheck.error : (!winCheck.valid ? winCheck.error : "");
        winErrorEl.textContent = winErr;
        winErrorEl.hidden = !winErr;
        const safeErr = !delayCheck.valid ? delayCheck.error : "";
        safeErrorEl.textContent = safeErr;
        safeErrorEl.hidden = !safeErr;
        if (!intervalCheck.valid) return { valid: false, error: intervalCheck.error, focusEl: intervalInput };
        if (!winCheck.valid) return { valid: false, error: winCheck.error, focusEl: winCheck.focusEl };
        if (!delayCheck.valid) return { valid: false, error: delayCheck.error, focusEl: delayInput };
        return { valid: true, intervalCheck, winCheck, delayCheck };
      };
      const syncAutoUI = () => {
        sections.dataset.muted = String(!enableInput.checked);
        emptyS3Notice.hidden = repos.length > 0 || !backupInput.checked;
        dirtyEl.hidden = snapshotAutoForm() === initialSnap;
        validateAutoForm();
      };

      [enableInput, intervalInput, delayInput, winStartInput, winEndInput, backupInput].forEach((el) => {
        el.addEventListener("input", syncAutoUI);
        el.addEventListener("change", syncAutoUI);
      });
      syncAutoUI();

      form.append(enableWrap, sections, footer);
      form.addEventListener("submit", async (event) => {
        event.preventDefault();
        const check = validateAutoForm();
        if (!check.valid) {
          showStatus(check.error, true);
          if (check.focusEl) check.focusEl.focus();
          return;
        }
        saveBtn.disabled = true;
        try {
          const payload = await sendPluginJSON("api/schedules/auto-update", {
            enabled: enableInput.checked,
            interval_hours: check.intervalCheck.value,
            delay_hours: check.delayCheck.value,
            window_start: check.winCheck.start,
            window_end: check.winCheck.end,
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

      if (document.documentElement.hasAttribute("data-app-readonly")) {
        form.querySelectorAll("input, select").forEach((field) => { field.disabled = true; });
      }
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
          table.className = "ui-table auto-table";
          table.innerHTML = `<thead><tr><th>应用</th><th>状态</th><th>详情</th></tr></thead>`;
          const tbody = document.createElement("tbody");
          items.forEach((it) => {
            const tr = document.createElement("tr");
            const tdApp = document.createElement("td");
            const label = appDisplayNameByID(it.app_id);
            tdApp.textContent = label;
            if (it.app_id && label !== it.app_id) tdApp.title = `应用 ID: ${it.app_id}`;
            const tdSt = document.createElement("td");
            const b = document.createElement("span");
            b.className = statusTone(it.status);
            b.textContent = statusLabel(it.status);
            tdSt.append(b);
            const tdDetail = document.createElement("td");
            const parts = [];
            if (it.safe_candidates?.length) parts.push(it.safe_candidates.map((c) => `${c.name}:${c.tag}`).join(", "));
            if (it.delayed_services?.length) parts.push(`延迟观察：${it.delayed_services.join("、")}`);
            if (it.skipped_reasons?.length) parts.push(it.skipped_reasons.map(localizeSkipReason).join("；"));
            if (it.error) parts.push(it.error);
            tdDetail.textContent = parts.join(" · ") || "—";
            tr.append(tdApp, tdSt, tdDetail);
            tbody.append(tr);
          });
          table.append(tbody);
          window.DockerAppUX.labelTableColumns(table);
          wrap.append(table);
          repCard.append(wrap);
        }
        autoUpdatePanel.append(repCard);
      }

      // Per-app auto-update overrides
      const apps = typeof getApps === "function" ? (getApps() || []) : [];
      const overrides = state.auto_update_apps || {};
      const appCard = document.createElement("section");
      appCard.className = "ui-card auto-card";
      const appHead = document.createElement("div");
      appHead.className = "auto-card__head";
      const appH3 = document.createElement("h3");
      appH3.textContent = "按应用自动更新覆盖";
      const appHint = document.createElement("span");
      appHint.className = "hint";
      appHint.textContent = "独立开关优先。继承时需同时开启全局和应用开关。";
      appHead.append(appH3, appHint);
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
        table.className = "ui-table auto-table";
        table.innerHTML = `<thead><tr>
          <th>应用</th>
          <th>实际状态</th>
          <th>覆盖策略与差异</th>
          <th>最近检查</th>
          <th>操作</th>
        </tr></thead>`;
        const tbody = document.createElement("tbody");
        apps.forEach((app) => {
          const tr = document.createElement("tr");
          const entry = overrides[app.id];
          const ov = hasUpdatePolicy(entry) ? entry : null;
          const effective = effectiveUpdate(app, policy, ov);
          const appTd = appLabelCell(app);

          const flagTd = document.createElement("td");
          flagTd.className = "resources-col-nowrap";
          const fb = document.createElement("span");
          fb.className = effective.enabled ? "ui-badge ui-badge--success" : "ui-badge";
          fb.textContent = effective.enabled ? "已开启" : "已关闭";
          flagTd.append(fb);

          const ovTd = document.createElement("td");
          const ovWrap = document.createElement("div");
          ovWrap.className = "auto-policy-cell";
          const mainText = document.createElement("span");
          mainText.textContent = ov ? "自定义策略" : "继承全局策略";
          const details = document.createElement("span");
          details.className = "hint";
          details.textContent = effective.enabled
            ? [effective.schedule, effective.windowText, `延迟 ${effective.delay} 小时`, effective.backup ? "更新前备份" : "更新前不备份"].join(" · ")
            : (ov?.enabled === false ? "独立禁用" : (!policy.enabled ? "全局开关已关闭" : "应用开关已关闭"));
          ovWrap.append(mainText, details);
          ovTd.append(ovWrap);

          const chkTd = document.createElement("td");
          chkTd.className = "resources-col-nowrap";
          chkTd.textContent = entry?.last_check_at ? formatTimestamp(entry.last_check_at) : "—";

          const actTd = document.createElement("td");
          actTd.className = "auto-row-actions";
          const editBtn = document.createElement("button");
          editBtn.type = "button";
          editBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
          editBtn.dataset.scheduleEditAutoupdate = app.id;
          editBtn.textContent = "配置策略";
          editBtn.addEventListener("click", () => openAutoUpdateOverrideDialog(app, editBtn));
          actTd.append(editBtn);

          if (ov) {
            const resetBtn = document.createElement("button");
            resetBtn.type = "button";
            resetBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
            resetBtn.textContent = "恢复继承";
            resetBtn.addEventListener("click", async () => {
              try {
                const payload = await sendPluginDelete(`api/schedules/auto-update/apps/${encodeURIComponent(app.id)}`);
                if (payload.schedules) scheduleState = payload.schedules;
                showStatus(`已重置 ${appDisplayNameByID(app.id)} 为继承全局自动更新策略。`, false);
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
        window.DockerAppUX.labelTableColumns(table);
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

  window.DockerAppAutomationView = {
    createAutomationView,
    parseCron,
    describeCron,
    nextCronRun,
    isWithinMaintenanceWindow,
  };
})();
