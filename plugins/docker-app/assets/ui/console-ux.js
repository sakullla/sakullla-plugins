// Modern console UX modules for docker-app:
// - Rolling stats ring buffer & pure SVG sparklines
// - Conditional ETag fetcher & RAF render batcher
// - Global Cmd/Ctrl+K Command Palette
// - NRE Domain & Port Ingress Topology view
(() => {
  const tr = (text) => (window.NREUI && window.NREUI.i18n && typeof window.NREUI.i18n.translateText === "function"
    ? window.NREUI.i18n.translateText(text)
    : text);

  const escapeHtml = (value) => String(value ?? "")
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;");

  // 1. RAF-coalesced render batcher to prevent layout thrashing on burst updates.
  const createRafBatcher = (callback) => {
    let scheduled = false;
    let frameId = 0;
    const flush = () => {
      scheduled = false;
      frameId = 0;
      callback();
    };
    return {
      schedule() {
        if (scheduled) return;
        scheduled = true;
        frameId = requestAnimationFrame(flush);
      },
      flushNow() {
        if (frameId) cancelAnimationFrame(frameId);
        flush();
      },
      cancel() {
        if (frameId) cancelAnimationFrame(frameId);
        scheduled = false;
        frameId = 0;
      },
    };
  };

  // 2. Conditional ETag cache for low-overhead polling (handles 304 Not Modified).
  const createConditionalCache = () => {
    // A fleet response can be large. Retain only a few recently used node pairs.
    const store = new Map();
    const limit = 8;
    let revision = 0;
    return {
      begin(key) {
        const version = revision;
        const cached = store.get(key);
        if (cached) {
          store.delete(key);
          store.set(key, cached);
        }
        return {
          headers: cached ? { "If-None-Match": cached.etag } : {},
          // A late 304 must refer to the entry used by this request. A write
          // invalidates even readers whose network response has not arrived.
          resolve() {
            return version === revision ? cached?.data : null;
          },
          record(response, data) {
            if (version !== revision || store.get(key) !== cached) return;
            const etag = response.headers?.get("ETag");
            if (!etag) { store.delete(key); return; }
            while (!store.has(key) && store.size >= limit) store.delete(store.keys().next().value);
            store.set(key, { etag, data });
          },
        };
      },
      clear() {
        revision += 1;
        store.clear();
      },
    };
  };

  // 3. Rolling metrics ring buffer + SVG sparkline generator.
  const createStatsRing = (maxSamples = 18) => {
    const series = new Map();
    const push = (key, value) => {
      const numeric = Number(value);
      if (!Number.isFinite(numeric) || numeric < 0) return;
      let list = series.get(key);
      if (!list) {
        if (series.size >= 512) {
          const first = series.keys().next().value;
          if (first !== undefined) series.delete(first);
        }
        list = [];
        series.set(key, list);
      }
      list.push(numeric);
      if (list.length > maxSamples) list.shift();
    };
    const get = (key) => series.get(key) || [];
    const clear = () => series.clear();
    return { push, get, clear };
  };

  const renderSparklineSVG = (rawValues, { width = 58, height = 18, tone = "primary", minPeak = 10 } = {}) => {
    const values = Array.isArray(rawValues) ? rawValues.filter((v) => Number.isFinite(v)) : [];
    if (values.length < 2) return "";
    const pts = values;
    const peak = Math.max(minPeak, ...pts, 1);
    const padY = 2;
    const innerH = Math.max(4, height - padY * 2);
    const stepX = width / Math.max(1, pts.length - 1);
    const coords = pts.map((val, idx) => {
      const x = +(idx * stepX).toFixed(1);
      const y = +(height - padY - (Math.min(val, peak) / peak) * innerH).toFixed(1);
      return `${x},${y}`;
    });
    const linePoints = coords.join(" ");
    const areaPoints = `0,${height} ${linePoints} ${width},${height}`;
    return `<svg class="sparkline sparkline--${escapeHtml(tone)}" viewBox="0 0 ${width} ${height}" width="${width}" height="${height}" preserveAspectRatio="none" aria-hidden="true"><polygon class="sparkline__area" points="${areaPoints}"/><polyline class="sparkline__line" points="${linePoints}" fill="none"/></svg>`;
  };

  // 4. Global Cmd/Ctrl+K Command Palette.
  const createCommandPalette = ({
    dialog,
    input,
    list,
    emptyNode,
    getItems,
    onSelect,
  }) => {
    if (!dialog || !input || !list) {
      return { open: () => {}, close: () => {}, isOpen: () => false };
    }
    let currentItems = [];
    let activeIndex = 0;
    let lastTrigger = null;

    const scoreItem = (item, query) => {
      if (!query) return 100;
      const q = query.toLowerCase();
      const title = String(item.title || "").toLowerCase();
      const sub = String(item.subtitle || "").toLowerCase();
      const keywords = String(item.keywords || "").toLowerCase();
      if (title === q) return 1000;
      if (title.startsWith(q)) return 600;
      if (title.includes(q)) return 400;
      if (sub.includes(q) || keywords.includes(q)) return 200;
      // Subsequence fuzzy match on title
      let qi = 0;
      for (let i = 0; i < title.length && qi < q.length; i += 1) {
        if (title[i] === q[qi]) qi += 1;
      }
      return qi === q.length ? 120 : 0;
    };

    const renderList = () => {
      const query = String(input.value || "").trim();
      const raw = typeof getItems === "function" ? getItems(query) : [];
      const scored = [];
      for (const item of raw) {
        const s = scoreItem(item, query);
        if (s > 0) scored.push({ item, score: s + (item.priority || 0) });
      }
      scored.sort((a, b) => b.score - a.score);
      currentItems = scored.slice(0, 36).map((x) => x.item);
      activeIndex = Math.min(activeIndex, Math.max(0, currentItems.length - 1));

      list.innerHTML = "";
      if (!currentItems.length) {
        if (emptyNode) emptyNode.hidden = false;
        return;
      }
      if (emptyNode) emptyNode.hidden = true;

      let lastGroup = "";
      const frag = document.createDocumentFragment();
      currentItems.forEach((item, index) => {
        if (item.group && item.group !== lastGroup) {
          lastGroup = item.group;
          const groupHead = document.createElement("div");
          groupHead.className = "cmdk-group";
          groupHead.textContent = tr(item.group);
          frag.append(groupHead);
        }
        const row = document.createElement("button");
        row.type = "button";
        row.className = "cmdk-item";
        row.setAttribute("role", "option");
        row.dataset.index = String(index);
        row.setAttribute("aria-selected", index === activeIndex ? "true" : "false");

        const iconWrap = document.createElement("span");
        iconWrap.className = "cmdk-item__icon";
        if (item.iconHtml) {
          iconWrap.innerHTML = item.iconHtml;
        } else {
          iconWrap.innerHTML = `<svg class="ui-icon" aria-hidden="true"><use href="#${escapeHtml(item.icon || "i-container")}"></use></svg>`;
        }

        const copy = document.createElement("span");
        copy.className = "cmdk-item__copy";
        const title = document.createElement("strong");
        title.className = "cmdk-item__title";
        title.textContent = tr(item.title || "");
        copy.append(title);
        if (item.subtitle) {
          const sub = document.createElement("span");
          sub.className = "cmdk-item__sub";
          sub.textContent = tr(item.subtitle);
          copy.append(sub);
        }

        row.append(iconWrap, copy);

        if (item.badge) {
          const badge = document.createElement("span");
          badge.className = `ui-badge ${item.badgeClass || "ui-badge--neutral"} cmdk-item__badge`;
          badge.textContent = tr(item.badge);
          row.append(badge);
        }
        if (item.shortcut) {
          const kbd = document.createElement("kbd");
          kbd.className = "cmdk-item__kbd";
          kbd.textContent = item.shortcut;
          row.append(kbd);
        }
        row.addEventListener("mouseenter", () => {
          activeIndex = index;
          updateActive();
        });
        row.addEventListener("click", () => {
          activate(index);
        });
        frag.append(row);
      });
      list.append(frag);
    };

    const updateActive = () => {
      const rows = list.querySelectorAll(".cmdk-item");
      rows.forEach((row) => {
        const selected = Number(row.dataset.index) === activeIndex;
        row.setAttribute("aria-selected", selected ? "true" : "false");
        if (selected) row.scrollIntoView({ block: "nearest" });
      });
    };

    const close = (restoreFocus = true) => {
      if (!dialog.open) return;
      dialog.close();
      if (restoreFocus && lastTrigger && typeof lastTrigger.focus === "function" && lastTrigger.isConnected) {
        lastTrigger.focus();
      }
    };

    const activate = (index) => {
      const item = currentItems[index];
      if (!item) return;
      close(false);
      if (typeof onSelect === "function") onSelect(item);
    };

    const open = () => {
      if (dialog.open) {
        input.focus();
        input.select();
        return;
      }
      lastTrigger = document.activeElement;
      input.value = "";
      activeIndex = 0;
      dialog.removeAttribute("hidden");
      dialog.showModal();
      renderList();
      input.focus();
    };

    input.addEventListener("input", () => {
      activeIndex = 0;
      renderList();
    });

    dialog.addEventListener("keydown", (event) => {
      if (event.key === "ArrowDown") {
        event.preventDefault();
        if (currentItems.length) {
          activeIndex = (activeIndex + 1) % currentItems.length;
          updateActive();
        }
      } else if (event.key === "ArrowUp") {
        event.preventDefault();
        if (currentItems.length) {
          activeIndex = (activeIndex - 1 + currentItems.length) % currentItems.length;
          updateActive();
        }
      } else if (event.key === "Enter") {
        event.preventDefault();
        activate(activeIndex);
      } else if (event.key === "Escape") {
        event.preventDefault();
        close(true);
      }
    });

    dialog.addEventListener("click", (event) => {
      if (event.target === dialog) close(true);
    });

    return {
      open,
      close,
      isOpen: () => dialog.open,
    };
  };

  // 5. NRE Domain & Port Ingress Topology View.
  const renderTopologyView = (container, {
    apps = [],
    agentName = (id) => id,
    fleetMode = false,
    onOpenApp,
    onConfigureIngress,
    formatRuleUrl,
  }) => {
    if (!container) return;
    container.innerHTML = "";

    const routes = [];
    const unboundPorts = [];
    const portClaimMap = new Map();

    for (const app of apps) {
      const appRules = Array.isArray(app.rules) ? app.rules : [];
      const appPorts = Array.isArray(app.ports) ? app.ports : [];
      const boundPortSet = new Set();

      for (const rule of appRules) {
        if (rule.port) boundPortSet.add(Number(rule.port));
        routes.push({ app, rule });
      }
      for (const port of appPorts) {
        const key = `${app.agent_id || ""}:${port}`;
        const list = portClaimMap.get(key) || [];
        list.push(app);
        portClaimMap.set(key, list);
        if (!boundPortSet.has(Number(port))) {
          unboundPorts.push({ app, port: Number(port) });
        }
      }
    }

    const conflicts = [];
    for (const [key, claimers] of portClaimMap.entries()) {
      if (claimers.length > 1) {
        const [agentId, port] = key.split(":");
        conflicts.push({ agentId, port: Number(port), apps: claimers });
      }
    }

    const wrap = document.createElement("div");
    wrap.className = "topology-view";

    // Summary metrics strip
    const metrics = document.createElement("div");
    metrics.className = "ui-metric-grid topology-metrics";
    const metricItems = [
      { label: "已配置 HTTP 入口", value: routes.length, tone: "primary", hint: "域名反代映射" },
      { label: "已暴露宿主端口", value: portClaimMap.size, tone: "neutral", hint: "Compose 发布端口" },
      { label: "未绑定域名端口", value: unboundPorts.length, tone: unboundPorts.length ? "warning" : "success", hint: "可一键创建入口" },
      { label: "端口冲突", value: conflicts.length, tone: conflicts.length ? "danger" : "success", hint: conflicts.length ? "同节点重复占用" : "无冲突" },
    ];
    for (const m of metricItems) {
      const card = document.createElement("div");
      card.className = `ui-metric topology-metric topology-metric--${m.tone}`;
      card.innerHTML = `<span class="ui-metric__label">${escapeHtml(tr(m.label))}</span><strong class="ui-metric__value">${m.value}</strong><span class="ui-metric__meta">${escapeHtml(tr(m.hint))}</span>`;
      metrics.append(card);
    }
    wrap.append(metrics);

    // Conflicts banner if any
    if (conflicts.length) {
      const conflictBox = document.createElement("section");
      conflictBox.className = "topology-section topology-section--conflict";
      conflictBox.innerHTML = `<header class="topology-section__head"><div><h3>${escapeHtml(tr("端口冲突预警"))}</h3><p class="hint">${escapeHtml(tr("同一节点上多个应用声明了相同宿主端口，可能导致启动失败。"))}</p></div><span class="ui-badge ui-badge--danger ui-badge--plain topology-count-badge">${conflicts.length}</span></header>`;
      const list = document.createElement("div");
      list.className = "topology-conflict-list";
      for (const item of conflicts) {
        const row = document.createElement("div");
        row.className = "topology-conflict-row";
        const portBadge = document.createElement("span");
        portBadge.className = "topology-port-chip topology-port-chip--conflict";
        portBadge.textContent = `${fleetMode ? `${agentName(item.agentId)} · ` : ""}:${item.port}`;
        row.append(portBadge);
        const owners = document.createElement("div");
        owners.className = "topology-conflict-owners";
        for (const owner of item.apps) {
          const btn = document.createElement("button");
          btn.type = "button";
          btn.className = "ui-btn ui-btn--secondary ui-btn--sm";
          const ownerLabel = owner.meta?.display_name || owner.name || owner.id;
          btn.dataset.topologyApp = owner.id;
          btn.dataset.topologyAction = "conflict";
          btn.dataset.topologyKey = item.port;
          btn.textContent = ownerLabel;
          btn.title = ownerLabel;
          btn.addEventListener("click", () => onOpenApp && onOpenApp(owner, "compose"));
          owners.append(btn);
        }
        row.append(owners);
        list.append(row);
      }
      conflictBox.append(list);
      wrap.append(conflictBox);
    }

    // Active HTTP Ingress Routes
    const routeSection = document.createElement("section");
    routeSection.className = "topology-section";
    routeSection.innerHTML = `<header class="topology-section__head"><div><h3>${escapeHtml(tr("HTTP 入口路由拓扑"))}</h3><p class="hint">${escapeHtml(tr("域名入口 → 节点端口 → Compose 应用健康状态"))}</p></div><span class="ui-badge ui-badge--info ui-badge--plain topology-count-badge">${routes.length}</span></header>`;
    if (!routes.length) {
      const empty = document.createElement("div");
      empty.className = "topology-empty";
      empty.innerHTML = `<p>${escapeHtml(tr("当前筛选范围内还没有配置 HTTP 入口域名。"))}</p>`;
      routeSection.append(empty);
    } else {
      const flowList = document.createElement("div");
      flowList.className = "topology-flow-list";
      for (const { app, rule } of routes) {
        const row = document.createElement("article");
        row.className = "topology-flow-card";
        const href = typeof formatRuleUrl === "function" ? formatRuleUrl(rule.domain) : "";
        const appLabel = app.meta?.display_name || app.name || app.id;
        const statusInfo = normalizeAppStatus(app.status);
        const statusTone = statusInfo.tone;
        const statusLabel = statusInfo.label;

        const domainCol = document.createElement("div");
        domainCol.className = "topology-node topology-node--domain";
        if (href) {
          domainCol.innerHTML = `<span class="topology-node__kicker">${escapeHtml(tr("入口域名"))}</span><a class="topology-domain-link" href="${escapeHtml(href)}" target="_blank" rel="noopener noreferrer" title="${escapeHtml(href)}"><svg class="ui-icon" aria-hidden="true"><use href="#i-globe"></use></svg><span>${escapeHtml(rule.domain || href)}</span><svg class="ui-icon topology-ext" aria-hidden="true"><use href="#i-external"></use></svg></a>`;
        } else {
          domainCol.innerHTML = `<span class="topology-node__kicker">${escapeHtml(tr("入口域名"))}</span><span class="topology-domain-text" title="${escapeHtml(rule.domain || "")}">${escapeHtml(rule.domain || "—")}</span>`;
        }

        const arrow1 = document.createElement("span");
        arrow1.className = "topology-arrow";
        arrow1.setAttribute("aria-hidden", "true");
        arrow1.innerHTML = `<svg class="ui-icon"><use href="#i-chevron-right"></use></svg>`;

        const portCol = document.createElement("div");
        portCol.className = "topology-node topology-node--port";
        portCol.innerHTML = `<span class="topology-node__kicker">${escapeHtml(fleetMode ? agentName(app.agent_id) : tr("宿主端口"))}</span><span class="topology-port-chip">:${escapeHtml(rule.port || "—")}</span>`;

        const arrow2 = document.createElement("span");
        arrow2.className = "topology-arrow";
        arrow2.setAttribute("aria-hidden", "true");
        arrow2.innerHTML = `<svg class="ui-icon"><use href="#i-chevron-right"></use></svg>`;

        const appCol = document.createElement("div");
        appCol.className = "topology-node topology-node--app";
        const iconSpan = document.createElement("span");
        iconSpan.className = "topology-app-icon";
        if (window.DockerAppCatalog) window.DockerAppCatalog.applyAppIconNode(iconSpan, app);
        const appInfo = document.createElement("div");
        appInfo.className = "topology-app-copy";
        appInfo.innerHTML = `<strong title="${escapeHtml(appLabel)}">${escapeHtml(appLabel)}</strong><span class="ui-badge ui-badge--${statusTone}" data-status-key="${escapeHtml(statusInfo.key)}">${escapeHtml(tr(statusLabel))}</span>`;
        appCol.append(iconSpan, appInfo);

        const actions = document.createElement("div");
        actions.className = "topology-flow-actions";
        const manageBtn = document.createElement("button");
        manageBtn.type = "button";
        manageBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
        manageBtn.textContent = tr("管理入口");
        manageBtn.dataset.topologyApp = app.id;
        manageBtn.dataset.topologyAction = "manage";
        manageBtn.dataset.topologyKey = rule.ref || rule.domain;
        manageBtn.addEventListener("click", () => onOpenApp && onOpenApp(app, "http"));
        actions.append(manageBtn);

        row.append(domainCol, arrow1, portCol, arrow2, appCol, actions);
        flowList.append(row);
      }
      routeSection.append(flowList);
    }
    wrap.append(routeSection);

    // Unbound published ports
    const unboundSection = document.createElement("section");
    unboundSection.className = "topology-section";
    unboundSection.innerHTML = `<header class="topology-section__head"><div><h3>${escapeHtml(tr("已暴露但未绑定域名的端口"))}</h3><p class="hint">${escapeHtml(tr("可直接为这些已发布端口一键创建 NRE HTTP 反代入口。"))}</p></div><span class="ui-badge ui-badge--plain topology-count-badge">${unboundPorts.length}</span></header>`;
    if (!unboundPorts.length) {
      const empty = document.createElement("div");
      empty.className = "topology-empty";
      empty.innerHTML = `<p>${escapeHtml(tr("所有已发布的宿主端口均已配置 HTTP 入口，或当前无待暴露端口。"))}</p>`;
      unboundSection.append(empty);
    } else {
      const grid = document.createElement("div");
      grid.className = "topology-unbound-grid";
      for (const { app, port } of unboundPorts) {
        const card = document.createElement("article");
        card.className = "topology-unbound-card";
        const appLabel = app.meta?.display_name || app.name || app.id;
        const iconSpan = document.createElement("span");
        iconSpan.className = "topology-app-icon";
        if (window.DockerAppCatalog) window.DockerAppCatalog.applyAppIconNode(iconSpan, app);
        const copy = document.createElement("div");
        copy.className = "topology-unbound-copy";
        copy.innerHTML = `<strong title="${escapeHtml(appLabel)}">${escapeHtml(appLabel)}</strong><span>${escapeHtml(fleetMode ? `${agentName(app.agent_id)} · ` : "")}<code>:${port}</code></span>`;
        const bindBtn = document.createElement("button");
        bindBtn.type = "button";
        bindBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
        bindBtn.textContent = tr("配置入口");
        bindBtn.dataset.topologyApp = app.id;
        bindBtn.dataset.topologyAction = "bind";
        bindBtn.dataset.topologyKey = port;
        bindBtn.addEventListener("click", () => onConfigureIngress && onConfigureIngress(app, port));
        card.append(iconSpan, copy, bindBtn);
        grid.append(card);
      }
      unboundSection.append(grid);
    }
    wrap.append(unboundSection);

    container.append(wrap);
  };

  const normalizeAppStatus = (rawStatus) => {
    const raw = String(rawStatus || "").trim();
    const lower = raw.toLowerCase();
    if (!raw) return { key: "unknown", tone: "neutral", label: "未知" };
    if (lower === "running" || lower === "up" || lower === "healthy" || raw === "运行中") {
      return { key: "running", tone: "success", label: "运行中" };
    }
    if (lower === "partial" || lower === "degraded" || raw === "部分异常") {
      return { key: "degraded", tone: "danger", label: "部分异常" };
    }
    if (lower === "unhealthy" || lower === "failed" || lower === "error" || raw === "异常") {
      return { key: "unhealthy", tone: "danger", label: "异常" };
    }
    if (lower === "publishing" || lower === "deploying" || raw === "发布中") {
      return { key: "publishing", tone: "primary", label: "发布中" };
    }
    if (lower === "stopped" || lower === "exited" || raw === "已停止") {
      return { key: "stopped", tone: "neutral", label: "已停止" };
    }
    if (lower === "update" || raw === "有新版本") {
      return { key: "running", tone: "primary", label: "有新版本" };
    }
    return { key: "unknown", tone: "neutral", label: raw };
  };

  // 6. Lightweight Keyboard Shortcut Help Modal (opened with ?, closed with Escape).
  const createShortcutHelpModal = ({ shortcuts = [] } = {}) => {
    let dialog = null;
    let lastTrigger = null;

    const close = (restoreFocus = true) => {
      if (!dialog || !dialog.open) return;
      dialog.close();
      if (restoreFocus && lastTrigger && typeof lastTrigger.focus === "function" && lastTrigger.isConnected) {
        lastTrigger.focus();
      }
    };

    const ensureDialog = () => {
      if (dialog && dialog.isConnected) return dialog;
      dialog = document.createElement("dialog");
      dialog.id = "shortcut-help-dialog";
      dialog.className = "ui-dialog shortcut-help-dialog";
      dialog.setAttribute("aria-labelledby", "shortcut-help-title");
      dialog.addEventListener("cancel", (event) => {
        event.preventDefault();
        close(true);
      });
      dialog.addEventListener("click", (event) => {
        if (event.target === dialog) close(true);
      });
      document.body.append(dialog);
      return dialog;
    };

    const renderContent = (dlg) => {
      dlg.replaceChildren();
      const head = document.createElement("div");
      head.className = "ui-dialog__head";
      const titleBox = document.createElement("div");
      const kicker = document.createElement("p");
      kicker.className = "section-kicker";
      kicker.textContent = "KEYBOARD SHORTCUTS";
      const title = document.createElement("h3");
      title.id = "shortcut-help-title";
      title.className = "ui-dialog__title";
      title.textContent = tr("键盘快捷键");
      titleBox.append(kicker, title);

      const closeIconBtn = document.createElement("button");
      closeIconBtn.type = "button";
      closeIconBtn.className = "ui-btn ui-btn--ghost ui-btn--icon";
      closeIconBtn.setAttribute("aria-label", tr("关闭快捷键帮助"));
      closeIconBtn.innerHTML = `<svg class="ui-icon" aria-hidden="true"><use href="#i-close"></use></svg>`;
      closeIconBtn.addEventListener("click", () => close(true));
      head.append(titleBox, closeIconBtn);

      const body = document.createElement("div");
      body.className = "ui-dialog__body shortcut-help-body";
      const list = document.createElement("dl");
      list.className = "shortcut-help-list";
      shortcuts.forEach((item) => {
        const row = document.createElement("div");
        row.className = "shortcut-help-row";
        const dt = document.createElement("dt");
        dt.className = "shortcut-help-keys";
        (Array.isArray(item.keys) ? item.keys : [item.keys]).forEach((keyLabel, idx) => {
          if (idx > 0) {
            const sep = document.createElement("span");
            sep.className = "shortcut-help-sep";
            sep.textContent = "/";
            dt.append(sep);
          }
          const kbd = document.createElement("kbd");
          kbd.textContent = keyLabel;
          dt.append(kbd);
        });
        const dd = document.createElement("dd");
        dd.className = "shortcut-help-desc";
        dd.textContent = tr(item.label || "");
        row.append(dt, dd);
        list.append(row);
      });
      body.append(list);

      const footer = document.createElement("div");
      footer.className = "ui-dialog__footer dialog-actions";
      const doneBtn = document.createElement("button");
      doneBtn.type = "button";
      doneBtn.className = "ui-btn ui-btn--secondary";
      doneBtn.textContent = tr("关闭");
      doneBtn.addEventListener("click", () => close(true));
      footer.append(doneBtn);

      dlg.append(head, body, footer);
      return doneBtn;
    };

    const open = () => {
      const dlg = ensureDialog();
      if (dlg.open) return;
      lastTrigger = document.activeElement;
      const doneBtn = renderContent(dlg);
      dlg.removeAttribute("hidden");
      dlg.showModal();
      doneBtn.focus();
    };

    return {
      open,
      close,
      isOpen: () => Boolean(dialog && dialog.open),
    };
  };

  // Resource rows stack on narrow screens. Reuse the same translated column
  // names and leave the table headers available to assistive technology.
  const labelTableColumns = (table) => {
    const headers = Array.from(table.tHead.rows[0].cells, (th) => {
      const sort = th.querySelector(".resources-sort-btn > span");
      return tr((sort || th).textContent.trim());
    });
    for (const row of table.tBodies[0].rows) {
      for (const cell of row.cells) {
        if (cell.colSpan === 1) cell.dataset.columnLabel = headers[cell.cellIndex] || "";
      }
    }
    table.classList.add("stack-table");
  };

  window.DockerAppUX = {
    labelTableColumns,
    createRafBatcher,
    createConditionalCache,
    createStatsRing,
    renderSparklineSVG,
    createCommandPalette,
    createShortcutHelpModal,
    normalizeAppStatus,
    renderTopologyView,
  };
})();
