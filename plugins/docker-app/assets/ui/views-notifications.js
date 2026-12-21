// Multi-channel Alert Notifications view (R5) for docker-app v0.6.0.
// Manages up to 16 named notification channels (Webhook, Telegram, Discord,
// Ntfy, Bark, Feishu, WeCom, DingTalk) with host scoped-secret storage,
// zero plaintext echo, SSRF guardrails, event/app subscriptions, and test sends.
(() => {
  const MAX_CHANNELS = 16;

  const CHANNEL_TYPES = [
    { id: "webhook", label: "通用 Webhook" },
    { id: "telegram", label: "Telegram" },
    { id: "discord", label: "Discord" },
    { id: "ntfy", label: "Ntfy" },
    { id: "bark", label: "Bark" },
    { id: "feishu", label: "飞书" },
    { id: "wecom", label: "企业微信" },
    { id: "dingtalk", label: "钉钉" },
  ];

  const CHANNEL_TYPE_LABELS = Object.fromEntries(CHANNEL_TYPES.map((item) => [item.id, item.label]));

  const EVENT_OPTIONS = [
    { id: "container.anomaly", label: "容器运行异常（崩溃 / OOM / 不健康）" },
    { id: "container.recovered", label: "容器恢复健康" },
    { id: "image.update_available", label: "发现可用镜像更新" },
    { id: "auto_update.succeeded", label: "自动更新成功" },
    { id: "auto_update.failed", label: "自动更新失败或回滚" },
    { id: "backup.failed", label: "备份任务失败" },
    { id: "migration.completed", label: "跨节点迁移完成" },
    { id: "migration.failed", label: "跨节点迁移失败" },
    { id: "node.offline", label: "节点离线或引擎不可用" },
  ];

  const EVENT_LABELS = Object.fromEntries(EVENT_OPTIONS.map((item) => [item.id, item.label]));

  const ALL_EVENT_IDS = EVENT_OPTIONS.map((item) => item.id);

  const parseCustomHeaders = (raw) => {
    const lines = String(raw || "").split(/\r?\n/);
    const out = {};
    let count = 0;
    for (const line of lines) {
      const trimmed = line.trim();
      if (!trimmed) continue;
      const sep = trimmed.indexOf(":");
      if (sep <= 0) {
        return { error: "自定义请求头格式无效，请每行使用「Header-Name: Value」格式。" };
      }
      const key = trimmed.slice(0, sep).trim();
      const val = trimmed.slice(sep + 1).trim();
      if (!key || !val) {
        return { error: "自定义请求头的键与值均不能为空。" };
      }
      if (/[\r\n\x00]/.test(key) || /[\r\n\x00]/.test(val)) {
        return { error: "自定义请求头包含非法控制字符。" };
      }
      out[key] = val;
      count += 1;
      if (count > 8) {
        return { error: "自定义请求头最多允许 8 项。" };
      }
    }
    return { headers: count > 0 ? out : undefined };
  };

  const parseTokenList = (raw) => String(raw || "")
    .split(/[\n,，]+/)
    .map((s) => s.trim())
    .filter(Boolean);

  const uniqueList = (items) => {
    const seen = new Set();
    const out = [];
    for (const item of items) {
      if (!item || seen.has(item)) continue;
      seen.add(item);
      out.push(item);
    }
    return out;
  };

  const createNotificationsView = (deps) => {
    const {
      panel,
      dialog,
      openDialog,
      confirmAction,
      panelJSON,
      sendPluginJSON,
      sendPluginDelete,
      showStatus,
      iconNode,
      getApps,
      formatTime,
      onCountChange,
    } = deps;

    let channels = [];
    let loading = false;
    let loadError = "";
    let loadSeq = 0;
    let editingChannel = null;
    let dialogReturnFocus = null;
    let dialogBusy = false;
    const inlineTestStatus = new Map();

    const makeIcon = (name) => (typeof iconNode === "function" ? iconNode(name) : document.createTextNode(""));

    const notifyCount = () => {
      if (typeof onCountChange === "function") onCountChange(channels.length);
    };

    const closeChannelDialog = () => {
      if (!dialog) return;
      if (dialog.open && typeof dialog.close === "function") dialog.close();
      dialog.hidden = true;
      editingChannel = null;
      const target = dialogReturnFocus;
      dialogReturnFocus = null;
      if (target && typeof target.focus === "function" && target.isConnected) {
        target.focus();
      }
    };

    // Wire static dialog controls once.
    const form = dialog?.querySelector("#notify-channel-form");
    const titleEl = dialog?.querySelector("#notify-dialog-title");
    const descEl = dialog?.querySelector("#notify-dialog-desc");
    const closeBtn = dialog?.querySelector("#notify-dialog-close");
    const cancelBtn = dialog?.querySelector("#notify-dialog-cancel");
    const testBtn = dialog?.querySelector("#notify-dialog-test");
    const saveBtn = dialog?.querySelector("#notify-dialog-save");
    const feedbackEl = dialog?.querySelector("#notify-form-feedback");
    const testResultEl = dialog?.querySelector("#notify-test-feedback");
    const nameInput = dialog?.querySelector("#notify-name");
    const typeSelect = dialog?.querySelector("#notify-type");
    const enabledInput = dialog?.querySelector("#notify-enabled");
    const secretHintEl = dialog?.querySelector("#notify-secret-hint");
    const webhookUrlWrap = dialog?.querySelector("#notify-field-webhook-url");
    const webhookUrlInput = dialog?.querySelector("#notify-webhook-url");
    const methodWrap = dialog?.querySelector("#notify-field-method");
    const methodSelect = dialog?.querySelector("#notify-method");
    const botTokenWrap = dialog?.querySelector("#notify-field-bot-token");
    const botTokenInput = dialog?.querySelector("#notify-bot-token");
    const chatIdWrap = dialog?.querySelector("#notify-field-chat-id");
    const chatIdInput = dialog?.querySelector("#notify-chat-id");
    const serverUrlWrap = dialog?.querySelector("#notify-field-server-url");
    const serverUrlInput = dialog?.querySelector("#notify-server-url");
    const topicWrap = dialog?.querySelector("#notify-field-topic");
    const topicInput = dialog?.querySelector("#notify-topic");
    const authTokenWrap = dialog?.querySelector("#notify-field-auth-token");
    const authTokenInput = dialog?.querySelector("#notify-auth-token");
    const deviceKeyWrap = dialog?.querySelector("#notify-field-device-key");
    const deviceKeyInput = dialog?.querySelector("#notify-device-key");
    const signingWrap = dialog?.querySelector("#notify-field-signing-secret");
    const signingInput = dialog?.querySelector("#notify-signing-secret");
    const headersWrap = dialog?.querySelector("#notify-field-headers");
    const headersInput = dialog?.querySelector("#notify-custom-headers");
    const templateWrap = dialog?.querySelector("#notify-field-template");
    const templateInput = dialog?.querySelector("#notify-body-template");
    const allowPrivateInput = dialog?.querySelector("#notify-allow-private");
    const privateWarningEl = dialog?.querySelector("#notify-private-warning");
    const eventsGrid = dialog?.querySelector("#notify-events-grid");
    const eventsSelectAllBtn = dialog?.querySelector("#notify-events-all");
    const eventsClearBtn = dialog?.querySelector("#notify-events-none");
    const filterModeSelect = dialog?.querySelector("#notify-filter-mode");
    const filterAppsWrap = dialog?.querySelector("#notify-filter-apps-wrap");
    const filterAppsChips = dialog?.querySelector("#notify-filter-apps-choices");
    const filterAppsInput = dialog?.querySelector("#notify-filter-apps-input");
    const filterGroupsWrap = dialog?.querySelector("#notify-filter-groups-wrap");
    const filterGroupsChips = dialog?.querySelector("#notify-filter-groups-choices");
    const filterGroupsInput = dialog?.querySelector("#notify-filter-groups-input");
    const cooldownInput = dialog?.querySelector("#notify-cooldown");

    const setFeedback = (message = "") => {
      if (!feedbackEl) return;
      feedbackEl.textContent = message;
      feedbackEl.hidden = !message;
    };

    const setTestResult = (result) => {
      if (!testResultEl) return;
      if (!result) {
        testResultEl.textContent = "";
        testResultEl.hidden = true;
        delete testResultEl.dataset.tone;
        return;
      }
      testResultEl.dataset.tone = result.ok ? "ok" : "error";
      const saved = editingChannel ? "仍使用上次保存的配置。" : "此渠道尚未保存。";
      testResultEl.textContent = [result.message, saved].join(" ");
      testResultEl.hidden = !result.message;
      testResultEl.scrollIntoView({ block: "nearest" });
    };

    const syncTypeFields = () => {
      const chType = typeSelect ? typeSelect.value : "webhook";
      const isEditConfigured = Boolean(editingChannel && editingChannel.credentials_configured);
      const needsWebhook = ["webhook", "discord", "feishu", "wecom", "dingtalk"].includes(chType);
      const needsSigning = ["webhook", "feishu", "dingtalk"].includes(chType);
      const hasServerUrl = ["telegram", "ntfy", "bark"].includes(chType);

      if (webhookUrlWrap) webhookUrlWrap.hidden = !needsWebhook;
      if (methodWrap) methodWrap.hidden = chType !== "webhook";
      if (botTokenWrap) botTokenWrap.hidden = chType !== "telegram";
      if (chatIdWrap) chatIdWrap.hidden = chType !== "telegram";
      if (serverUrlWrap) serverUrlWrap.hidden = !hasServerUrl;
      if (topicWrap) topicWrap.hidden = chType !== "ntfy";
      if (authTokenWrap) authTokenWrap.hidden = chType !== "ntfy";
      if (deviceKeyWrap) deviceKeyWrap.hidden = chType !== "bark";
      if (signingWrap) signingWrap.hidden = !needsSigning;
      if (headersWrap) headersWrap.hidden = chType !== "webhook";
      if (templateWrap) templateWrap.hidden = chType !== "webhook";

      if (serverUrlInput) {
        if (chType === "ntfy") serverUrlInput.placeholder = "https://ntfy.sh（留空使用默认）";
        else if (chType === "bark") serverUrlInput.placeholder = "https://api.day.app（留空使用默认）";
        else serverUrlInput.placeholder = "https://api.telegram.org（可选自定义反向代理）";
      }
      if (webhookUrlInput) {
        webhookUrlInput.placeholder = isEditConfigured
          ? "已安全保存，留空保持不变"
          : "https://hooks.example.com/services/...";
      }
      if (botTokenInput) {
        botTokenInput.placeholder = isEditConfigured
          ? "已安全保存，留空保持不变"
          : "123456:ABC-DEF...";
      }
      if (authTokenInput) {
        authTokenInput.placeholder = isEditConfigured
          ? "已安全保存，留空保持不变（可选）"
          : "Bearer Token（可选）";
      }
      if (deviceKeyInput) {
        deviceKeyInput.placeholder = isEditConfigured
          ? "已安全保存，留空保持不变"
          : "Bark Device Key";
      }
      if (signingInput) {
        signingInput.placeholder = isEditConfigured
          ? "已安全保存，留空保持不变（可选）"
          : "签名密钥（可选）";
      }
      if (secretHintEl) {
        secretHintEl.hidden = !isEditConfigured;
      }
    };

    const syncPrivateWarning = () => {
      if (privateWarningEl && allowPrivateInput) {
        privateWarningEl.hidden = !allowPrivateInput.checked;
      }
    };

    const syncFilterScope = () => {
      const mode = filterModeSelect ? filterModeSelect.value : "all";
      if (filterAppsWrap) filterAppsWrap.hidden = mode !== "apps";
      if (filterGroupsWrap) filterGroupsWrap.hidden = mode !== "groups";
    };

    const renderEventCheckboxes = (selectedEvents) => {
      if (!eventsGrid) return;
      eventsGrid.replaceChildren();
      const selected = new Set(Array.isArray(selectedEvents) && selectedEvents.length ? selectedEvents : ALL_EVENT_IDS);
      EVENT_OPTIONS.forEach((evt) => {
        const label = document.createElement("label");
        label.className = "notify-event-option";
        const input = document.createElement("input");
        input.type = "checkbox";
        input.name = "notify_event";
        input.value = evt.id;
        input.checked = selected.has(evt.id);
        const span = document.createElement("span");
        span.textContent = evt.label;
        label.append(input, span);
        eventsGrid.append(label);
      });
    };

    const renderScopeChoices = (selectedApps = [], selectedGroups = []) => {
      const apps = typeof getApps === "function" ? (getApps() || []) : [];
      const selectedAppSet = new Set(selectedApps);
      const selectedGroupSet = new Set(selectedGroups);

      if (filterAppsChips) {
        filterAppsChips.replaceChildren();
        const knownAppIDs = new Set();
        apps.forEach((app) => {
          if (!app?.id) return;
          knownAppIDs.add(app.id);
          const chip = document.createElement("label");
          chip.className = "notify-scope-chip";
          const cb = document.createElement("input");
          cb.type = "checkbox";
          cb.name = "notify_scope_app";
          cb.value = app.id;
          cb.checked = selectedAppSet.has(app.id);
          const text = document.createElement("span");
          text.textContent = app.meta?.display_name ? `${app.meta.display_name} (${app.id})` : app.id;
          chip.append(cb, text);
          filterAppsChips.append(chip);
        });
        const extraApps = selectedApps.filter((id) => !knownAppIDs.has(id));
        if (filterAppsInput) filterAppsInput.value = extraApps.join(", ");
      }

      if (filterGroupsChips) {
        filterGroupsChips.replaceChildren();
        const groups = uniqueList(apps.map((app) => String(app?.meta?.group || "").trim()).filter(Boolean));
        const knownGroups = new Set(groups);
        groups.forEach((grp) => {
          const chip = document.createElement("label");
          chip.className = "notify-scope-chip";
          const cb = document.createElement("input");
          cb.type = "checkbox";
          cb.name = "notify_scope_group";
          cb.value = grp;
          cb.checked = selectedGroupSet.has(grp);
          const text = document.createElement("span");
          text.textContent = grp;
          chip.append(cb, text);
          filterGroupsChips.append(chip);
        });
        const extraGroups = selectedGroups.filter((g) => !knownGroups.has(g));
        if (filterGroupsInput) filterGroupsInput.value = extraGroups.join(", ");
      }
    };

    const collectFormPayload = () => {
      const name = String(nameInput?.value || "").trim();
      if (!name) return { error: "请填写通知渠道名称。", focusEl: nameInput };
      const chType = typeSelect ? typeSelect.value : "webhook";
      const enabled = Boolean(enabledInput ? enabledInput.checked : true);
      const allowPrivate = Boolean(allowPrivateInput ? allowPrivateInput.checked : false);

      const events = eventsGrid
        ? [...eventsGrid.querySelectorAll('input[name="notify_event"]:checked')].map((el) => el.value)
        : [];
      if (!events.length) return { error: "请至少勾选一项订阅事件。" };

      const cooldownRaw = String(cooldownInput?.value ?? "15").trim();
      const cooldown = Number(cooldownRaw);
      if (!Number.isInteger(cooldown) || cooldown < 0 || cooldown > 1440) {
        return { error: "防抖冷却时间须为 0–1440 之间的整数分钟。", focusEl: cooldownInput };
      }

      const mode = filterModeSelect ? filterModeSelect.value : "all";
      const checkedApps = filterAppsChips
        ? [...filterAppsChips.querySelectorAll('input[name="notify_scope_app"]:checked')].map((el) => el.value)
        : [];
      const appIDs = mode === "apps" ? uniqueList([...checkedApps, ...parseTokenList(filterAppsInput?.value)]) : [];
      const checkedGroups = filterGroupsChips
        ? [...filterGroupsChips.querySelectorAll('input[name="notify_scope_group"]:checked')].map((el) => el.value)
        : [];
      const groups = mode === "groups" ? uniqueList([...checkedGroups, ...parseTokenList(filterGroupsInput?.value)]) : [];

      const payload = {
        id: editingChannel?.id || "",
        name,
        type: chType,
        enabled,
        allow_private_lan: allowPrivate,
        events,
        app_filter_mode: mode,
        app_ids: appIDs,
        groups,
        cooldown_minutes: cooldown,
      };

      const isEditConfigured = Boolean(editingChannel && editingChannel.credentials_configured);
      const webhookUrl = String(webhookUrlInput?.value || "").trim();
      const botToken = String(botTokenInput?.value || "").trim();
      const chatID = String(chatIdInput?.value || "").trim();
      const serverUrl = String(serverUrlInput?.value || "").trim();
      const topic = String(topicInput?.value || "").trim();
      const authToken = String(authTokenInput?.value || "").trim();
      const deviceKey = String(deviceKeyInput?.value || "").trim();
      const signingSecret = String(signingInput?.value || "").trim();

      if (["webhook", "discord", "feishu", "wecom", "dingtalk"].includes(chType)) {
        if (!webhookUrl && !isEditConfigured) {
          return { error: "请填写 Webhook URL。", focusEl: webhookUrlInput };
        }
        if (webhookUrl) payload.webhook_url = webhookUrl;
      }
      if (chType === "webhook") {
        payload.method = methodSelect ? methodSelect.value : "POST";
        const bodyTemplate = String(templateInput?.value || "");
        if (bodyTemplate) payload.body_template = bodyTemplate;
        const parsedHeaders = parseCustomHeaders(headersInput?.value || "");
        if (parsedHeaders.error) return { error: parsedHeaders.error, focusEl: headersInput };
        if (parsedHeaders.headers) payload.custom_headers = parsedHeaders.headers;
      }
      if (chType === "telegram") {
        if (!botToken && !isEditConfigured) return { error: "请填写 Telegram Bot Token。", focusEl: botTokenInput };
        if (!chatID) return { error: "请填写 Telegram Chat ID。", focusEl: chatIdInput };
        if (botToken) payload.bot_token = botToken;
        payload.chat_id = chatID;
        if (serverUrl) payload.server_url = serverUrl;
      }
      if (chType === "ntfy") {
        if (!topic) return { error: "请填写 Ntfy Topic。", focusEl: topicInput };
        payload.topic = topic;
        if (serverUrl) payload.server_url = serverUrl;
        if (authToken) payload.auth_token = authToken;
      }
      if (chType === "bark") {
        if (!deviceKey && !isEditConfigured) return { error: "请填写 Bark Device Key。", focusEl: deviceKeyInput };
        if (deviceKey) payload.device_key = deviceKey;
        if (serverUrl) payload.server_url = serverUrl;
      }
      if (["webhook", "feishu", "dingtalk"].includes(chType) && signingSecret) {
        payload.signing_secret = signingSecret;
      }

      return { payload };
    };

    const setDialogBusy = (busyFlag) => {
      dialogBusy = Boolean(busyFlag);
      if (closeBtn) closeBtn.disabled = dialogBusy;
      if (saveBtn) saveBtn.disabled = dialogBusy;
      if (testBtn) testBtn.disabled = dialogBusy;
      if (cancelBtn) cancelBtn.disabled = dialogBusy;
    };

    const openChannelDialog = (channel = null, returnEl = null) => {
      if (!dialog || !form) return;
      editingChannel = channel ? { ...channel } : null;
      dialogReturnFocus = returnEl || document.activeElement;
      setFeedback("");
      setTestResult(null);
      setDialogBusy(false);

      if (titleEl) titleEl.textContent = channel ? "编辑通知渠道" : "添加通知渠道";
      if (descEl) {
        descEl.textContent = channel
          ? "修改订阅事件、防抖策略或轮换凭据；已有密钥不会回显明文。"
          : "凭据通过宿主加密隔离存储，默认开启严格 SSRF 防护拦截私网与云元数据地址。";
      }

      if (nameInput) nameInput.value = channel?.name || "";
      if (typeSelect) {
        typeSelect.value = channel?.type || "webhook";
        typeSelect.disabled = Boolean(channel);
      }
      if (enabledInput) enabledInput.checked = channel ? channel.enabled !== false : true;
      if (methodSelect) methodSelect.value = channel?.method || "POST";
      if (chatIdInput) chatIdInput.value = channel?.chat_id || "";
      if (serverUrlInput) serverUrlInput.value = channel?.server_url || "";
      if (topicInput) topicInput.value = channel?.topic || "";
      if (templateInput) templateInput.value = channel?.body_template || "";
      if (allowPrivateInput) allowPrivateInput.checked = Boolean(channel?.allow_private_lan);
      if (cooldownInput) cooldownInput.value = String(channel?.cooldown_minutes ?? 15);
      if (filterModeSelect) filterModeSelect.value = channel?.app_filter_mode || "all";

      // Zero plaintext echo: secret inputs are always cleared when opening.
      if (webhookUrlInput) webhookUrlInput.value = "";
      if (botTokenInput) botTokenInput.value = "";
      if (authTokenInput) authTokenInput.value = "";
      if (deviceKeyInput) deviceKeyInput.value = "";
      if (signingInput) signingInput.value = "";
      if (headersInput) headersInput.value = "";

      renderEventCheckboxes(channel?.events || ALL_EVENT_IDS);
      renderScopeChoices(channel?.app_ids || [], channel?.groups || []);
      syncTypeFields();
      syncPrivateWarning();
      syncFilterScope();

      dialog.hidden = false;
      if (typeof openDialog === "function") openDialog(dialog, nameInput);
      else if (typeof dialog.showModal === "function") dialog.showModal();
    };

    let draftRevision = 0;
    const invalidateTest = () => {
      ++draftRevision;
      setTestResult(null);
    };
    form?.addEventListener("input", invalidateTest);
    typeSelect?.addEventListener("change", syncTypeFields);
    allowPrivateInput?.addEventListener("change", syncPrivateWarning);
    filterModeSelect?.addEventListener("change", syncFilterScope);
    closeBtn?.addEventListener("click", closeChannelDialog);
    cancelBtn?.addEventListener("click", closeChannelDialog);
    dialog?.addEventListener("cancel", (event) => {
      event.preventDefault();
      if (!dialogBusy) closeChannelDialog();
    });
    eventsSelectAllBtn?.addEventListener("click", () => {
      invalidateTest();
      eventsGrid?.querySelectorAll('input[name="notify_event"]').forEach((el) => { el.checked = true; });
    });
    eventsClearBtn?.addEventListener("click", () => {
      invalidateTest();
      eventsGrid?.querySelectorAll('input[name="notify_event"]').forEach((el) => { el.checked = false; });
    });

    testBtn?.addEventListener("click", async () => {
      if (dialogBusy) return;
      setFeedback("");
      setTestResult(null);
      const built = collectFormPayload();
      if (built.error) {
        setFeedback(built.error);
        built.focusEl?.focus();
        return;
      }
      const revision = draftRevision;
      const reportFailure = (reason) => {
        if (revision !== draftRevision) return;
        // Delivery errors can include a remote URL or a credential. Show only known categories.
        const message = /安全策略拒绝|SSRF|私网|元数据/i.test(reason || "")
          ? "安全策略拒绝了通知地址，请检查目标主机。"
          : "测试通知发送失败，请检查目标地址、凭据与网络。";
        setTestResult({ ok: false, message });
      };
      setDialogBusy(true);
      try {
        const res = await sendPluginJSON("api/notifications/test", built.payload);
        if (revision !== draftRevision) return;
        const ok = Boolean(res?.test_ok ?? res?.notify_test?.ok);
        if (ok) {
          const code = Number.isInteger(res?.notify_test?.status_code) ? `（HTTP ${res.notify_test.status_code}）` : "";
          setTestResult({ ok: true, message: `测试通知发送成功${code}。` });
        } else {
          reportFailure(res?.notify_test?.error || res?.error);
        }
      } catch (err) {
        reportFailure(err?.message);
      } finally {
        setDialogBusy(false);
      }
    });

    form?.addEventListener("submit", async (event) => {
      event.preventDefault();
      if (dialogBusy) return;
      setFeedback("");
      const built = collectFormPayload();
      if (built.error) {
        setFeedback(built.error);
        built.focusEl?.focus();
        return;
      }
      setDialogBusy(true);
      try {
        const res = await sendPluginJSON("api/notifications", built.payload);
        if (Array.isArray(res?.notifications)) {
          channels = res.notifications;
          notifyCount();
        }
        closeChannelDialog();
        render();
        showStatus("通知渠道已保存（凭据已加密存储）。", false);
      } catch (err) {
        setFeedback(err?.message || "保存通知渠道失败。");
      } finally {
        setDialogBusy(false);
      }
    });

    const sendSavedChannelTest = async (channel, buttonEl) => {
      if (!channel?.id) return;
      if (buttonEl) buttonEl.disabled = true;
      inlineTestStatus.set(channel.id, { pending: true, text: "正在发送测试通知…" });
      render();
      try {
        const res = await sendPluginJSON(`api/notifications/${encodeURIComponent(channel.id)}/test`, {});
        const ok = Boolean(res?.test_ok ?? res?.notify_test?.ok);
        if (ok) {
          const code = res?.notify_test?.status_code ? `（HTTP ${res.notify_test.status_code}）` : "";
          inlineTestStatus.set(channel.id, { ok: true, text: `测试通知发送成功${code}` });
          showStatus(`渠道「${channel.name}」测试通知发送成功。`, false);
        } else {
          const errText = res?.notify_test?.error || res?.error || "测试通知发送失败";
          inlineTestStatus.set(channel.id, { ok: false, text: errText });
          showStatus(`渠道「${channel.name}」测试通知失败：${errText}`, true);
        }
      } catch (err) {
        const errText = err?.message || "测试通知发送失败";
        inlineTestStatus.set(channel.id, { ok: false, text: errText });
        showStatus(`渠道「${channel.name}」测试通知失败：${errText}`, true);
      } finally {
        render();
      }
    };

    const toggleChannelEnabled = async (channel) => {
      if (!channel?.id) return;
      try {
        const nextEnabled = !channel.enabled;
        const payload = {
          id: channel.id,
          name: channel.name,
          type: channel.type,
          enabled: nextEnabled,
          allow_private_lan: Boolean(channel.allow_private_lan),
          events: Array.isArray(channel.events) && channel.events.length ? channel.events : ALL_EVENT_IDS,
          app_filter_mode: channel.app_filter_mode || "all",
          app_ids: Array.isArray(channel.app_ids) ? channel.app_ids : [],
          groups: Array.isArray(channel.groups) ? channel.groups : [],
          cooldown_minutes: Number(channel.cooldown_minutes ?? 15),
          method: channel.method || undefined,
          body_template: channel.body_template || undefined,
          chat_id: channel.chat_id || undefined,
          server_url: channel.server_url || undefined,
          topic: channel.topic || undefined,
        };
        const res = await sendPluginJSON("api/notifications", payload);
        if (Array.isArray(res?.notifications)) {
          channels = res.notifications;
          notifyCount();
        }
        render();
        showStatus(nextEnabled ? `已启用通知渠道「${channel.name}」。` : `已停用通知渠道「${channel.name}」。`, false);
      } catch (err) {
        showStatus(err?.message || "更新通知渠道状态失败。", true);
      }
    };

    const deleteChannel = async (channel) => {
      if (!channel?.id) return;
      const confirmed = typeof confirmAction === "function"
        ? await confirmAction({
          title: "删除通知渠道",
          message: `确定删除通知渠道「${channel.name}」及其加密保存的凭据吗？删除后无法恢复。`,
          confirmLabel: "删除渠道",
          danger: true,
        })
        : true;
      if (!confirmed) return;
      try {
        const res = await sendPluginDelete(`api/notifications/${encodeURIComponent(channel.id)}`);
        if (Array.isArray(res?.notifications)) {
          channels = res.notifications;
          notifyCount();
        } else {
          channels = channels.filter((item) => item.id !== channel.id);
          notifyCount();
        }
        inlineTestStatus.delete(channel.id);
        render();
        showStatus(`已删除通知渠道「${channel.name}」。`, false);
      } catch (err) {
        showStatus(err?.message || "删除通知渠道失败。", true);
      }
    };

    const scopeSummaryText = (ch) => {
      const mode = ch.app_filter_mode || "all";
      if (mode === "apps") {
        const list = Array.isArray(ch.app_ids) ? ch.app_ids : [];
        return list.length ? `指定应用（${list.join("、")}）` : "指定应用（未选择）";
      }
      if (mode === "groups") {
        const list = Array.isArray(ch.groups) ? ch.groups : [];
        return list.length ? `指定分组（${list.join("、")}）` : "指定分组（未选择）";
      }
      return "全部应用";
    };

    const render = () => {
      if (!panel) return;
      panel.replaceChildren();

      const headerCard = document.createElement("section");
      headerCard.className = "ui-card auto-card notify-header-card";

      const head = document.createElement("div");
      head.className = "auto-card__head";
      const headCopy = document.createElement("div");
      const h3 = document.createElement("h3");
      h3.textContent = "通知告警渠道";
      const sub = document.createElement("p");
      sub.className = "hint";
      sub.textContent = "配置容器异常、镜像更新、定时备份与跨节点迁移告警；凭据由宿主加密隔离存储，绝不回显明文。";
      headCopy.append(h3, sub);

      const headActions = document.createElement("div");
      headActions.className = "auto-card__actions";
      const addBtn = document.createElement("button");
      addBtn.type = "button";
      addBtn.id = "notify-add-channel";
      addBtn.className = "ui-btn ui-btn--sm";
      addBtn.append(makeIcon("plus"), document.createTextNode("添加通知渠道"));
      if (channels.length >= MAX_CHANNELS) {
        addBtn.disabled = true;
        addBtn.title = `最多支持 ${MAX_CHANNELS} 条通知渠道`;
      }
      addBtn.addEventListener("click", () => openChannelDialog(null, addBtn));
      headActions.append(addBtn);
      head.append(headCopy, headActions);
      headerCard.append(head);

      const metaStrip = document.createElement("div");
      metaStrip.className = "notify-summary-strip";
      const enabledCount = channels.filter((c) => c.enabled !== false).length;
      const pillTotal = document.createElement("span");
      pillTotal.className = "ui-badge ui-badge--plain";
      pillTotal.textContent = `已配置 ${channels.length}/${MAX_CHANNELS} 条`;
      const pillActive = document.createElement("span");
      pillActive.className = enabledCount > 0 ? "ui-badge ui-badge--success ui-badge--plain" : "ui-badge ui-badge--plain";
      pillActive.textContent = `已启用 ${enabledCount} 条`;
      const pillGuard = document.createElement("span");
      pillGuard.className = "ui-badge ui-badge--plain";
      pillGuard.textContent = "默认严格 SSRF 防护";
      metaStrip.append(pillTotal, pillActive, pillGuard);
      headerCard.append(metaStrip);

      if (loadError) {
        const errEl = document.createElement("p");
        errEl.className = "resource-error";
        errEl.setAttribute("role", "alert");
        errEl.textContent = loadError;
        headerCard.append(errEl);
      }
      panel.append(headerCard);

      if (loading && !channels.length) {
        const loadEl = document.createElement("p");
        loadEl.className = "hint";
        loadEl.textContent = "正在读取通知渠道…";
        panel.append(loadEl);
        return;
      }

      if (!channels.length) {
        const emptyCard = document.createElement("section");
        emptyCard.className = "ui-card ui-empty notify-empty-card";
        emptyCard.id = "notify-empty-state";
        const emptyTitle = document.createElement("h4");
        emptyTitle.textContent = "尚未配置通知渠道";
        const emptyDesc = document.createElement("p");
        emptyDesc.className = "hint";
        emptyDesc.textContent = "支持通用 Webhook、Telegram、Discord、Ntfy、Bark、飞书、企业微信与钉钉；未配置渠道时不产生任何额外出站请求。";
        const emptyBtn = document.createElement("button");
        emptyBtn.type = "button";
        emptyBtn.className = "ui-btn ui-btn--sm";
        emptyBtn.append(makeIcon("plus"), document.createTextNode("添加第一个通知渠道"));
        emptyBtn.addEventListener("click", () => openChannelDialog(null, emptyBtn));
        emptyCard.append(emptyTitle, emptyDesc, emptyBtn);
        panel.append(emptyCard);
        return;
      }

      const grid = document.createElement("div");
      grid.className = "notify-channel-grid";
      grid.id = "notify-channel-list";

      channels.forEach((ch) => {
        const card = document.createElement("article");
        card.className = "ui-card notify-channel-card";
        card.dataset.channelId = ch.id || "";
        card.dataset.channelType = ch.type || "";
        card.dataset.enabled = String(ch.enabled !== false);

        const cardHead = document.createElement("div");
        cardHead.className = "notify-channel-card__head";
        const titleWrap = document.createElement("div");
        titleWrap.className = "notify-channel-card__title";
        const nameEl = document.createElement("strong");
        nameEl.textContent = ch.name || ch.id;
        const typeBadge = document.createElement("span");
        typeBadge.className = "ui-badge ui-badge--plain";
        typeBadge.textContent = CHANNEL_TYPE_LABELS[ch.type] || ch.type;
        titleWrap.append(nameEl, typeBadge);

        const badges = document.createElement("div");
        badges.className = "notify-channel-card__badges";
        const stBadge = document.createElement("span");
        stBadge.className = ch.enabled !== false ? "ui-badge ui-badge--success" : "ui-badge";
        stBadge.textContent = ch.enabled !== false ? "已启用" : "已停用";
        badges.append(stBadge);

        if (ch.credentials_configured) {
          const secBadge = document.createElement("span");
          secBadge.className = "ui-badge ui-badge--plain";
          secBadge.textContent = "已配置凭据";
          badges.append(secBadge);
        }
        if (ch.allow_private_lan) {
          const lanBadge = document.createElement("span");
          lanBadge.className = "ui-badge ui-badge--warning ui-badge--plain";
          lanBadge.textContent = "允许内网";
          badges.append(lanBadge);
        }
        cardHead.append(titleWrap, badges);
        card.append(cardHead);

        const dl = document.createElement("dl");
        dl.className = "notify-channel-facts";
        const addFact = (label, value) => {
          const dt = document.createElement("dt");
          dt.textContent = label;
          const dd = document.createElement("dd");
          dd.textContent = value;
          dl.append(dt, dd);
        };
        addFact("目标摘要", ch.target_summary || "已配置（脱敏）");
        addFact("订阅范围", scopeSummaryText(ch));
        addFact("防抖冷却", `${Number(ch.cooldown_minutes ?? 15)} 分钟`);
        if (ch.updated_at && typeof formatTime === "function") {
          addFact("更新时间", formatTime(ch.updated_at));
        }
        card.append(dl);

        const eventsList = Array.isArray(ch.events) ? ch.events : [];
        if (eventsList.length) {
          const evWrap = document.createElement("div");
          evWrap.className = "notify-event-tags";
          eventsList.forEach((evtID) => {
            const chip = document.createElement("span");
            chip.className = "app-meta-chip";
            chip.textContent = EVENT_LABELS[evtID] || evtID;
            evWrap.append(chip);
          });
          card.append(evWrap);
        }

        const testInfo = inlineTestStatus.get(ch.id);
        if (testInfo) {
          const testBar = document.createElement("p");
          testBar.className = "notify-inline-status";
          testBar.setAttribute("role", "status");
          testBar.dataset.tone = testInfo.pending ? "pending" : (testInfo.ok ? "ok" : "error");
          testBar.textContent = testInfo.text;
          card.append(testBar);
        }

        const actions = document.createElement("div");
        actions.className = "notify-channel-card__actions";

        const testAction = document.createElement("button");
        testAction.type = "button";
        testAction.className = "ui-btn ui-btn--secondary ui-btn--sm";
        testAction.dataset.notifyAction = "test";
        testAction.dataset.channelId = ch.id || "";
        testAction.textContent = "测试发送";
        testAction.disabled = Boolean(testInfo?.pending);
        testAction.addEventListener("click", () => sendSavedChannelTest(ch, testAction));

        const toggleAction = document.createElement("button");
        toggleAction.type = "button";
        toggleAction.className = "ui-btn ui-btn--ghost ui-btn--sm";
        toggleAction.dataset.notifyAction = "toggle";
        toggleAction.dataset.channelId = ch.id || "";
        toggleAction.textContent = ch.enabled !== false ? "停用" : "启用";
        toggleAction.addEventListener("click", () => toggleChannelEnabled(ch));

        const editAction = document.createElement("button");
        editAction.type = "button";
        editAction.className = "ui-btn ui-btn--ghost ui-btn--sm";
        editAction.dataset.notifyAction = "edit";
        editAction.dataset.channelId = ch.id || "";
        editAction.textContent = "编辑";
        editAction.addEventListener("click", () => openChannelDialog(ch, editAction));

        const delAction = document.createElement("button");
        delAction.type = "button";
        delAction.className = "ui-btn ui-btn--danger-soft ui-btn--sm";
        delAction.dataset.notifyAction = "delete";
        delAction.dataset.channelId = ch.id || "";
        delAction.textContent = "删除";
        delAction.addEventListener("click", () => deleteChannel(ch));

        actions.append(testAction, toggleAction, editAction, delAction);
        card.append(actions);
        grid.append(card);
      });

      panel.append(grid);
    };

    const load = async () => {
      const seq = ++loadSeq;
      loading = true;
      loadError = "";
      render();
      try {
        const res = await panelJSON("api/notifications");
        if (seq !== loadSeq) return false;
        channels = Array.isArray(res?.notifications) ? res.notifications : [];
        notifyCount();
        return true;
      } catch (err) {
        if (seq !== loadSeq) return false;
        loadError = err?.message || "读取通知渠道失败。";
        return false;
      } finally {
        if (seq === loadSeq) {
          loading = false;
          render();
        }
      }
    };

    return {
      load,
      render,
      openCreate: () => openChannelDialog(null),
      getChannels: () => channels.slice(),
    };
  };

  window.DockerAppNotificationsView = {
    createNotificationsView,
    CHANNEL_TYPES,
    EVENT_OPTIONS,
  };
})();
