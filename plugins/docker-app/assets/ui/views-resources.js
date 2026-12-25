// Nodes & Resources top-level section (R4, R5, R10, R11, R12) for docker-app v0.5.0.
// Manages node engine/disk usage overview, Images / Volumes / Networks detail tables,
// safe non-force unused image removal, and Unmanaged container discovery + Import Wizard.
(() => {
  const TAB_SEARCH_PLACEHOLDERS = {
    images: "筛选镜像名称、标签或 ID…",
    volumes: "筛选命名卷名称、驱动或关联应用…",
    networks: "筛选网络名称、驱动或关联应用…",
    unmanaged: "筛选未纳管容器、项目或镜像…",
  };

  const CONTAINER_STATE_LABELS = {
    running: "运行中",
    exited: "已退出",
    paused: "已暂停",
    restarting: "重启中",
    created: "已创建",
    dead: "已终止",
    removing: "移除中",
    stopped: "已停止",
    unknown: "未知",
  };

  const SCOPE_LABELS = {
    local: "本地",
    swarm: "集群",
    global: "全局",
  };

  const localizeContainerState = (state) => {
    const key = String(state || "").trim().toLowerCase();
    return CONTAINER_STATE_LABELS[key] || (state ? String(state) : "未知");
  };

  const localizeScope = (scope) => {
    const key = String(scope || "local").trim().toLowerCase();
    return SCOPE_LABELS[key] || String(scope || "本地");
  };

  const localizeDockerRelativeTime = (raw, formatTime) => {
    const text = String(raw || "").trim();
    if (!text) return "—";
    if (/^less than a second ago$/i.test(text) || /^just now$/i.test(text)) return "刚刚";
    if (/^yesterday$/i.test(text)) return "1 天前";
    const aboutMatch = text.match(/^(?:about\s+)?(?:a|an)\s+(second|minute|hour|day|week|month|year)\s+ago$/i);
    if (aboutMatch) {
      const unitMap = {
        second: "1 秒前",
        minute: "1 分钟前",
        hour: "1 小时前",
        day: "1 天前",
        week: "1 周前",
        month: "1 个月前",
        year: "1 年前",
      };
      return unitMap[aboutMatch[1].toLowerCase()] || text;
    }
    const numMatch = text.match(/^(?:about\s+)?(\d+)\s+(second|minute|hour|day|week|month|year)s?\s+ago$/i);
    if (numMatch) {
      const n = Number(numMatch[1]);
      const unitMap = {
        second: "秒前",
        minute: "分钟前",
        hour: "小时前",
        day: "天前",
        week: "周前",
        month: "个月前",
        year: "年前",
      };
      return `${n} ${unitMap[numMatch[2].toLowerCase()]}`;
    }
    if (/^\d{4}-\d{2}-\d{2}T/.test(text) && typeof formatTime === "function") {
      return formatTime(text);
    }
    return text;
  };

  const copyPlainText = async (text) => {
    const value = String(text || "");
    if (!value) return false;
    try {
      if (navigator.clipboard && typeof navigator.clipboard.writeText === "function") {
        await navigator.clipboard.writeText(value);
        return true;
      }
    } catch (_err) {
      /* fallback below */
    }
    try {
      const ta = document.createElement("textarea");
      ta.value = value;
      ta.setAttribute("readonly", "");
      ta.style.position = "fixed";
      ta.style.opacity = "0";
      document.body.append(ta);
      ta.select();
      const ok = document.execCommand("copy");
      ta.remove();
      return Boolean(ok);
    } catch (_err) {
      return false;
    }
  };

  const createResourcesView = (deps) => {
    const {
      root,
      panelJSON,
      sendPluginJSON,
      iconNode,
      showStatus,
      askConfirm,
      formatFileSize,
      formatTime,
      getAgents,
      getApps,
      getSelectedAgentID,
      isFleetMode,
      isAgentOnline,
      agentDisplayName,
      openDiskCleanup,
      openUnmanagedImportDraft,
      onOpenApp,
      onFreshness,
      onTabChange,
    } = deps;

    if (!root) {
      return {
        activate() {},
        deactivate() {},
        refresh() {},
        setTab() {},
      };
    }

    const nodeSelectWrap = root.querySelector("#resources-agent-wrap");
    const nodeSelect = root.querySelector("#resources-agent");
    const freshnessEl = root.querySelector("#resources-freshness");
    const refreshBtn = root.querySelector("#resources-refresh");
    const cleanupBtn = root.querySelector("#resources-disk-cleanup");
    const diskGrid = root.querySelector("#resources-disk-metrics");
    const tabsEl = root.querySelector("#resources-tabs");
    const searchInput = root.querySelector("#resources-search");
    const imageFilterSelect = root.querySelector("#resources-image-filter");
    const removeSelectedBtn = root.querySelector("#resources-remove-selected");
    const detailsBanner = root.querySelector("#resources-legacy-banner");
    const toolbar = root.querySelector(".resources-toolbar");
    const errorEl = root.querySelector("#resources-error");
    const loadingEl = root.querySelector("#resources-loading");
    const imagesPanel = root.querySelector("#resources-panel-images");
    const volumesPanel = root.querySelector("#resources-panel-volumes");
    const networksPanel = root.querySelector("#resources-panel-networks");
    const unmanagedPanel = root.querySelector("#resources-panel-unmanaged");

    let activeTab = "images";
    let activeAgentID = "";
    let resourcesSnap = null;
    let unmanagedSnap = null;
    let selectedImages = new Set();
    let resourcesAbort = null;
    let resourcesSeq = 0;
    let resourcesLoading = false;
    let unmanagedAbort = null;
    let unmanagedSeq = 0;
    let unmanagedLoading = false;
    let viewActive = false;
    let imageRemoveRunning = false;
    let imageRemoveAgentID = "";
    let imageRemoveProgress = null;
    const tableSort = {
      images: { key: "name", dir: "asc" },
      volumes: { key: "name", dir: "asc" },
      networks: { key: "name", dir: "asc" },
    };
    const resourceInspectDialog = document.querySelector("#resource-inspect-dialog");
    const resourceInspectTitle = document.querySelector("#resource-inspect-title");
    const resourceInspectContext = document.querySelector("#resource-inspect-context");
    const resourceInspectBody = document.querySelector("#resource-inspect-body");
    const resourceInspectClose = document.querySelector("#resource-inspect-close");
    const resourceInspectDone = document.querySelector("#resource-inspect-done");
    let resourceInspectAbort = null;
    let resourceInspectSeq = 0;

    const closeResourceInspect = () => {
      resourceInspectSeq += 1;
      if (resourceInspectAbort) {
        resourceInspectAbort.abort();
        resourceInspectAbort = null;
      }
      if (resourceInspectDialog) {
        if (resourceInspectDialog.open) resourceInspectDialog.close("cancel");
        resourceInspectDialog.hidden = true;
      }
    };
    resourceInspectDialog?.addEventListener("close", () => {
      if (resourceInspectDialog.open) return;
      resourceInspectSeq += 1;
      if (resourceInspectAbort) {
        resourceInspectAbort.abort();
        resourceInspectAbort = null;
      }
      resourceInspectDialog.hidden = true;
    });
    resourceInspectClose?.addEventListener("click", closeResourceInspect);
    resourceInspectDone?.addEventListener("click", closeResourceInspect);

    const makeAppLink = (appID) => {
      const id = String(appID || "").trim();
      if (!id) return null;
      const label = appDisplayLabel(id);
      const a = document.createElement("a");
      a.className = "resources-app-link ui-badge ui-badge--info ui-badge--plain";
      a.href = `?app=${encodeURIComponent(id)}`;
      a.dataset.openApp = id;
      a.textContent = label;
      a.title = label !== id ? `跳转到应用 ${label}（${id}）` : `跳转到应用 ${id}`;
      a.addEventListener("click", (event) => {
        event.preventDefault();
        event.stopPropagation();
        if (typeof onOpenApp === "function") onOpenApp(id);
      });
      return a;
    };

    const makeSortableTh = (tabKey, colKey, label, onSort) => {
      const th = document.createElement("th");
      const current = tableSort[tabKey];
      const active = current && current.key === colKey;
      th.setAttribute("aria-sort", active ? (current.dir === "asc" ? "ascending" : "descending") : "none");
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "resources-sort-btn";
      btn.dataset.sortCol = colKey;
      btn.dataset.active = String(Boolean(active));
      const text = document.createElement("span");
      text.textContent = label;
      const ind = document.createElement("span");
      ind.className = "app-table__sort-ind";
      ind.setAttribute("aria-hidden", "true");
      ind.textContent = active ? (current.dir === "asc" ? "↑" : "↓") : "";
      btn.append(text, ind);
      btn.addEventListener("click", () => {
        if (current.key === colKey) {
          current.dir = current.dir === "asc" ? "desc" : "asc";
        } else {
          current.key = colKey;
          current.dir = colKey === "size" ? "desc" : "asc";
        }
        onSort();
      });
      th.append(btn);
      return th;
    };

    const renderInspectKV = (pairs) => {
      const dl = document.createElement("dl");
      dl.className = "inspect-kv-grid";
      pairs.forEach(([k, v, copyVal]) => {
        const dt = document.createElement("dt");
        dt.textContent = k;
        const dd = document.createElement("dd");
        if (copyVal) {
          const wrap = document.createElement("span");
          wrap.className = "resources-inspect-copy-row";
          const code = document.createElement("code");
          code.className = "resources-mono";
          code.textContent = v;
          const btn = document.createElement("button");
          btn.type = "button";
          btn.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm";
          btn.setAttribute("aria-label", `复制 ${k}`);
          btn.title = `复制 ${k}`;
          btn.append(iconNode("copy"));
          btn.addEventListener("click", async () => {
            const ok = await copyPlainText(copyVal);
            showStatus(ok ? `已复制 ${k}。` : "复制失败", !ok);
          });
          wrap.append(code, btn);
          dd.append(wrap);
        } else {
          dd.textContent = v;
        }
        dl.append(dt, dd);
      });
      return dl;
    };

    const openResourceInspectDrawer = async (kind, name) => {
      if (!resourceInspectDialog || !activeAgentID || !name) return;
      if (resourceInspectAbort) resourceInspectAbort.abort();
      const controller = new AbortController();
      resourceInspectAbort = controller;
      const seq = ++resourceInspectSeq;
      const kindLabel = kind === "volume" ? "命名卷" : "网络";
      if (resourceInspectTitle) resourceInspectTitle.textContent = `${kindLabel}只读详情`;
      if (resourceInspectContext) {
        const agent = getAgents().find((a) => a && a.id === activeAgentID);
        resourceInspectContext.textContent = `节点 ${agentDisplayName(agent) || activeAgentID} · ${kindLabel} ${name}`;
      }
      if (resourceInspectBody) {
        resourceInspectBody.replaceChildren();
        const loading = document.createElement("p");
        loading.className = "hint";
        loading.textContent = "正在读取脱敏资源详情…";
        resourceInspectBody.append(loading);
      }
      resourceInspectDialog.hidden = false;
      if (typeof openDialog === "function") {
        openDialog(resourceInspectDialog, resourceInspectDone || resourceInspectClose);
      } else if (typeof resourceInspectDialog.showModal === "function" && !resourceInspectDialog.open) {
        resourceInspectDialog.showModal();
        (resourceInspectDone || resourceInspectClose)?.focus();
      }
      try {
        const qs = new URLSearchParams({ agent_id: activeAgentID, kind, name }).toString();
        const payload = await panelJSON(`api/nodes/resources/inspect?${qs}`, { signal: controller.signal });
        if (seq !== resourceInspectSeq || !resourceInspectBody) return;
        const info = payload.resource_inspect;
        resourceInspectBody.replaceChildren();
        if (!info || info.supported === false) {
          const notice = document.createElement("div");
          notice.className = "overview-runtime-notice";
          notice.dataset.tone = "warning";
          notice.textContent = "目标节点 Agent 版本较旧，暂不支持卷/网络只读详情查询，请升级 Agent。";
          resourceInspectBody.append(notice);
          return;
        }
        if (!info.found) {
          const empty = document.createElement("p");
          empty.className = "hint";
          empty.textContent = `未找到目标${kindLabel} ${name}（可能已被清理）。`;
          resourceInspectBody.append(empty);
          return;
        }
        if (kind === "volume" && info.volume) {
          const v = info.volume;
          resourceInspectBody.append(renderInspectKV([
            ["名称", v.name || name, v.name || name],
            ["驱动", v.driver || "local"],
            ["作用域", localizeScope(v.scope)],
            ["挂载点", v.mountpoint || "—", v.mountpoint || ""],
            ["创建时间", v.created_at ? localizeDockerRelativeTime(v.created_at, formatTime) : "—"],
          ]));
          const optEntries = Object.entries(v.options || {});
          if (optEntries.length) {
            const h = document.createElement("h4");
            h.className = "resources-inspect-subhead";
            h.textContent = "驱动选项（已脱敏）";
            resourceInspectBody.append(h, renderInspectKV(optEntries.map(([k, val]) => [k, String(val)])));
          }
          const lblEntries = Object.entries(v.labels || {});
          if (lblEntries.length) {
            const h = document.createElement("h4");
            h.className = "resources-inspect-subhead";
            h.textContent = "标签";
            resourceInspectBody.append(h, renderInspectKV(lblEntries.map(([k, val]) => [k, String(val)])));
          }
        } else if (kind === "network" && info.network) {
          const n = info.network;
          const flags = [];
          if (n.internal) flags.push("内部网络");
          if (n.attachable) flags.push("可附加");
          if (n.ingress) flags.push("Ingress");
          if (n.enable_ipv6) flags.push("IPv6");
          resourceInspectBody.append(renderInspectKV([
            ["名称", n.name || name, n.name || name],
            ["ID", n.id || "—", n.id || ""],
            ["驱动", n.driver || "—"],
            ["作用域", localizeScope(n.scope)],
            ["属性", flags.length ? flags.join(" · ") : "标准"],
            ["创建时间", n.created ? localizeDockerRelativeTime(n.created, formatTime) : "—"],
          ]));
          const subnets = Array.isArray(n.subnets) ? n.subnets : [];
          if (subnets.length) {
            const h = document.createElement("h4");
            h.className = "resources-inspect-subhead";
            h.textContent = "IPAM 子网与网关";
            resourceInspectBody.append(h, renderInspectKV(
              subnets.map((s, i) => [`子网 #${i + 1}`, `${s.subnet || "—"}${s.gateway ? `（网关 ${s.gateway}）` : ""}`, s.subnet || ""]),
            ));
          }
          const containers = Array.isArray(n.containers) ? n.containers : [];
          const ch = document.createElement("h4");
          ch.className = "resources-inspect-subhead";
          ch.textContent = `已连接容器（${containers.length}）`;
          resourceInspectBody.append(ch);
          if (!containers.length) {
            const empty = document.createElement("p");
            empty.className = "hint";
            empty.textContent = "当前没有容器连接到此网络。";
            resourceInspectBody.append(empty);
          } else {
            const wrap = document.createElement("div");
            wrap.className = "ui-table-wrap";
            const tbl = document.createElement("table");
            tbl.className = "ui-table";
            const thd = document.createElement("thead");
            const htr = document.createElement("tr");
            ["容器", "IPv4", "IPv6", "MAC"].forEach((lbl) => {
              const th = document.createElement("th");
              th.textContent = lbl;
              htr.append(th);
            });
            thd.append(htr);
            const tb = document.createElement("tbody");
            containers.forEach((c) => {
              const tr = document.createElement("tr");
              const cName = document.createElement("td");
              cName.className = "resources-mono";
              cName.textContent = c.name || String(c.id || "").slice(0, 12) || "—";
              const c4 = document.createElement("td");
              c4.className = "resources-mono";
              c4.textContent = c.ipv4_address || "—";
              const c6 = document.createElement("td");
              c6.className = "resources-mono";
              c6.textContent = c.ipv6_address || "—";
              const cm = document.createElement("td");
              cm.className = "resources-mono";
              cm.textContent = c.mac_address || "—";
              tr.append(cName, c4, c6, cm);
              tb.append(tr);
            });
            tbl.append(thd, tb);
            wrap.append(tbl);
            resourceInspectBody.append(wrap);
          }
        }
      } catch (err) {
        if (err && err.name === "AbortError") return;
        if (seq !== resourceInspectSeq || !resourceInspectBody) return;
        resourceInspectBody.replaceChildren();
        const p = document.createElement("p");
        p.className = "form-feedback";
        p.textContent = err?.message || "读取资源详情失败";
        resourceInspectBody.append(p);
      } finally {
        if (resourceInspectAbort === controller) resourceInspectAbort = null;
      }
    };

    const appDisplayLabel = (appID) => {
      if (!appID) return "";
      const list = typeof getApps === "function" ? (getApps() || []) : [];
      const found = list.find((a) => a && a.id === appID);
      return found?.meta?.display_name || found?.name || appID;
    };

    const resolveTargetAgent = () => {
      const agents = getAgents();
      const current = getSelectedAgentID();
      if (!isFleetMode() && current) return current;
      if (activeAgentID && agents.some((a) => a && a.id === activeAgentID)) return activeAgentID;
      const online = agents.find((a) => isAgentOnline(a));
      return online ? online.id : (agents[0]?.id || "");
    };

    const cancelNodeReads = () => {
      ++resourcesSeq;
      ++unmanagedSeq;
      resourcesAbort?.abort();
      unmanagedAbort?.abort();
      resourcesAbort = null;
      unmanagedAbort = null;
      resourcesLoading = false;
      unmanagedLoading = false;
      syncLoading();
    };

    const setResourceAgent = (target) => {
      if (activeAgentID === target) return;
      activeAgentID = target;
      cancelNodeReads();
      resourcesSnap = null;
      unmanagedSnap = null;
      selectedImages.clear();
      setError("");
      updateFreshness(null);
      renderDiskMetrics(null);
      if (detailsBanner) detailsBanner.hidden = true;
      for (const panel of [imagesPanel, volumesPanel, networksPanel, unmanagedPanel]) panel?.replaceChildren();
    };

    const syncAgentSelect = () => {
      const agents = getAgents();
      const target = resolveTargetAgent();
      setResourceAgent(target);
      if (nodeSelect) {
        nodeSelect.replaceChildren();
        agents.forEach((agent) => {
          const opt = document.createElement("option");
          opt.value = agent.id;
          opt.textContent = `${agentDisplayName(agent)}${isAgentOnline(agent) ? "" : "（离线）"}`;
          nodeSelect.append(opt);
        });
        if (target) nodeSelect.value = target;
      }
      // Show in-page node selector ONLY in Fleet mode when multiple nodes exist;
      // single-node mode directly reuses the topbar node context without duplication.
      if (nodeSelectWrap) {
        nodeSelectWrap.hidden = !(isFleetMode() && agents.length > 1);
      }
      if (refreshBtn) {
        refreshBtn.hidden = true;
      }
    };

    const updateFreshness = (snap) => {
      if (typeof onFreshness === "function") {
        if (!snap || !snap.observed_at) {
          onFreshness(null);
        } else {
          onFreshness({
            observedAt: snap.observed_at,
            stale: Boolean(snap.stale),
            refreshing: Boolean(snap.refreshing),
          });
        }
      }
      if (!freshnessEl) return;
      if (!snap || !snap.observed_at) {
        freshnessEl.hidden = true;
        freshnessEl.textContent = "";
        return;
      }
      const timeText = typeof formatTime === "function"
        ? formatTime(snap.observed_at, { timeOnly: true, seconds: true })
        : snap.observed_at;
      const tags = [];
      if (snap.stale) tags.push("缓存快照");
      if (snap.refreshing) tags.push("后台刷新中…");
      freshnessEl.textContent = tags.length ? `上次同步 ${timeText} · ${tags.join(" · ")}` : `上次同步 ${timeText}`;
      freshnessEl.dataset.stale = String(Boolean(snap.stale));
      freshnessEl.hidden = false;
    };

    const setError = (msg) => {
      if (!errorEl) return;
      errorEl.textContent = msg || "";
      errorEl.hidden = !msg;
    };

    const isRemovingForCurrentNode = () => Boolean(imageRemoveRunning && imageRemoveAgentID && imageRemoveAgentID === activeAgentID);

    const syncLoading = () => {
      const removingHere = isRemovingForCurrentNode();
      if (loadingEl) {
        if (removingHere && imageRemoveProgress) {
          loadingEl.textContent = `正在安全移除未使用镜像 (${imageRemoveProgress.done}/${imageRemoveProgress.total})…`;
          loadingEl.hidden = false;
        } else {
          loadingEl.textContent = "加载中…";
          loadingEl.hidden = !(resourcesLoading || unmanagedLoading);
        }
      }
      if (nodeSelect) nodeSelect.disabled = removingHere;
      if (refreshBtn) refreshBtn.disabled = removingHere;
    };

    const syncSearchPlaceholder = () => {
      if (!searchInput) return;
      const placeholder = TAB_SEARCH_PLACEHOLDERS[activeTab] || TAB_SEARCH_PLACEHOLDERS.images;
      searchInput.placeholder = placeholder;
      searchInput.setAttribute("aria-label", placeholder);
    };

    const renderDiskMetrics = (snap) => {
      if (!diskGrid) return;
      diskGrid.replaceChildren();
      const usage = snap?.disk_usage || snap?.disk_report?.usage || null;
      if (!usage) {
        diskGrid.hidden = true;
        return;
      }
      const items = [
        { label: "镜像", cat: usage.images, tab: "images", action: "查看镜像" },
        { label: "构建缓存", cat: usage.build_cache, action: "预览清理" },
        { label: "容器", cat: usage.containers, tab: "unmanaged", action: "发现未纳管" },
        { label: "本地卷", cat: usage.local_volumes, tab: "volumes", action: "查看命名卷" },
      ];
      items.forEach(({ label, cat, tab, action }) => {
        const available = tab ? snap.details_supported !== false : typeof openDiskCleanup === "function";
        const card = document.createElement(available ? "button" : "div");
        card.className = "ui-metric resources-disk-card";
        const term = document.createElement("span");
        term.className = "ui-metric__label";
        term.textContent = label;
        if (available) {
          card.type = "button";
          card.dataset.resourceTarget = tab || "cleanup";
          const link = document.createElement("span");
          link.className = "resources-metric-action";
          link.textContent = action;
          term.append(link);
          card.addEventListener("click", () => {
            if (!tab) {
              openDiskCleanup(activeAgentID);
              return;
            }
            if (searchInput) searchInput.value = "";
            if (tab === "images" && imageFilterSelect) imageFilterSelect.value = "all";
            setTab(tab);
            const target = tabsEl?.querySelector('[aria-selected="true"]');
            target?.focus({ preventScroll: true });
            target?.scrollIntoView({ block: "center", inline: "nearest" });
          });
        }
        const val = document.createElement("strong");
        val.className = "ui-metric__value";
        val.textContent = cat ? (cat.size || formatFileSize(cat.size_bytes || 0)) : "—";
        const sub = document.createElement("span");
        sub.className = "ui-metric__sub";
        if (cat) {
          const rawReclaim = cat.reclaimable || (cat.reclaimable_bytes ? formatFileSize(cat.reclaimable_bytes) : "");
          const reclaim = String(rawReclaim || "").replace(/\s*\(\s*\d+(?:\.\d+)?%\s*\)\s*$/, "").trim();
          sub.textContent = reclaim
            ? `共 ${cat.total || 0} 项（活跃 ${cat.active || 0}）· 可回收 ${reclaim}`
            : `共 ${cat.total || 0} 项（活跃 ${cat.active || 0}）`;
        } else {
          sub.textContent = "—";
        }
        card.append(term, val, sub);

        let pct = null;
        if (cat) {
          if (Number(cat.size_bytes) > 0 && Number(cat.reclaimable_bytes) >= 0) {
            pct = Math.max(0, Math.min(100, Math.round((Number(cat.reclaimable_bytes) / Number(cat.size_bytes)) * 100)));
          } else if (typeof cat.reclaimable === "string") {
            const m = cat.reclaimable.match(/(\d+(?:\.\d+)?)\s*%/);
            if (m) pct = Math.max(0, Math.min(100, Math.round(Number(m[1]))));
          }
        }
        diskGrid.append(card);
        if (pct == null) return;
        const meterWrap = document.createElement("span");
        meterWrap.className = "resources-metric-meter-wrap";

        const legend = document.createElement("span");
        legend.className = "resources-metric-legend";
        const legendLabel = document.createElement("span");
        legendLabel.textContent = "可回收占比";
        const legendVal = document.createElement("strong");
        legendVal.className = "resources-metric-pct";
        if (pct >= 50) legendVal.dataset.level = "warn";
        legendVal.textContent = `${pct}%`;
        legend.append(legendLabel, legendVal);

        const meter = document.createElement("span");
        meter.className = "resources-metric-meter";
        meter.setAttribute("role", "progressbar");
        meter.setAttribute("aria-label", `${label} 可回收占比`);
        meter.setAttribute("aria-valuemin", "0");
        meter.setAttribute("aria-valuemax", "100");
        meter.setAttribute("aria-valuenow", String(pct));
        meter.title = `可回收占比 ${pct}%`;
        const fill = document.createElement("span");
        fill.className = "resources-metric-meter__fill";
        if (pct >= 50) fill.dataset.level = "warn";
        fill.style.width = `${pct}%`;
        meter.append(fill);

        meterWrap.append(legend, meter);
        card.append(meterWrap);
      });
      diskGrid.hidden = false;
    };

    const imageRemoveRef = (img) => {
      const rawRef = String(img?.ref || "").trim();
      if (rawRef && !rawRef.includes("<none>")) return rawRef;
      const repo = String(img?.repository || "").trim();
      const tag = String(img?.tag || "").trim();
      if (repo && tag && repo !== "<none>" && tag !== "<none>") {
        return `${repo}:${tag}`;
      }
      return String(img?.id || "").trim();
    };

    const syncRemoveSelectedBtn = () => {
      if (!removeSelectedBtn) return;
      if (isRemovingForCurrentNode() && imageRemoveProgress) {
        removeSelectedBtn.hidden = activeTab !== "images";
        removeSelectedBtn.disabled = true;
        removeSelectedBtn.setAttribute("aria-busy", "true");
        removeSelectedBtn.textContent = `正在移除 ${imageRemoveProgress.done}/${imageRemoveProgress.total}…`;
        return;
      }
      removeSelectedBtn.disabled = false;
      removeSelectedBtn.removeAttribute("aria-busy");
      const count = selectedImages.size;
      removeSelectedBtn.hidden = activeTab !== "images" || count === 0;
      removeSelectedBtn.textContent = count > 0 ? `移除选中未使用镜像 (${count})` : "移除选中未使用镜像";
    };

    const removeSingleOrBatchImages = async (refs) => {
      if (imageRemoveRunning) return;
      if (!activeAgentID) syncAgentSelect();
      const list = [...new Set((Array.isArray(refs) ? refs : [refs]).map((v) => String(v || "").trim()).filter(Boolean))];
      if (!list.length) return;
      if (!activeAgentID) {
        setError("当前没有可操作的节点。");
        return;
      }
      const ok = await askConfirm({
        title: "移除未使用镜像",
        body: `确定要安全移除 ${list.length} 个未使用镜像吗？\n${list.slice(0, 6).join("\n")}${list.length > 6 ? `\n…等 ${list.length} 个` : ""}\n系统不会强制删除正在被容器使用的镜像。`,
        confirm: "移除",
        cancel: "取消",
        danger: true,
      });
      if (!ok) return;

      const targetAgentID = activeAgentID;
      const isSameContext = () => viewActive && activeAgentID === targetAgentID;
      let removed = 0;
      let failed = 0;
      let done = 0;
      let lastErr = "";
      let unsupported = false;
      const removedRefs = new Set();

      imageRemoveRunning = true;
      imageRemoveAgentID = targetAgentID;
      imageRemoveProgress = { done: 0, total: list.length };
      if (isSameContext()) {
        setError("");
        syncLoading();
        syncRemoveSelectedBtn();
        renderImages();
      }
      showStatus(`正在安全移除未使用镜像 (0/${list.length})…`, false, "running");

      const updateProgress = () => {
        imageRemoveProgress = { done, total: list.length };
        if (isSameContext()) {
          syncLoading();
          syncRemoveSelectedBtn();
        }
        showStatus(`正在安全移除未使用镜像 (${done}/${list.length})…`, false, "running");
      };

      try {
        let cursor = 0;
        const workerCount = Math.min(4, list.length);
        const worker = async () => {
          while (!unsupported) {
            const idx = cursor;
            if (idx >= list.length) break;
            cursor += 1;
            const ref = list[idx];
            try {
              const payload = await sendPluginJSON("api/nodes/images/remove", {
                agent_id: targetAgentID,
                image: ref,
              });
              if (payload.image_remove && payload.image_remove.supported === false) {
                unsupported = true;
                return;
              }
              if (payload.accepted) {
                removed += 1;
                removedRefs.add(ref);
                if (activeAgentID === targetAgentID) selectedImages.delete(ref);
              } else {
                failed += 1;
                lastErr = payload.error || payload.image_remove?.message || "移除被拒绝";
              }
            } catch (err) {
              failed += 1;
              lastErr = err?.message || "移除失败";
            } finally {
              if (!unsupported) {
                done += 1;
                if (removedRefs.size && isSameContext() && resourcesSnap && resourcesSnap.agent_id === targetAgentID && Array.isArray(resourcesSnap.images)) {
                  resourcesSnap.images = resourcesSnap.images.filter((img) => !removedRefs.has(imageRemoveRef(img)));
                  removedRefs.clear();
                  if (activeTab === "images") renderImages();
                } else {
                  removedRefs.clear();
                }
                updateProgress();
              }
            }
          }
        };
        await Promise.all(Array.from({ length: workerCount }, () => worker()));
      } finally {
        imageRemoveRunning = false;
        imageRemoveAgentID = "";
        imageRemoveProgress = null;
        syncLoading();
        syncRemoveSelectedBtn();
        if (isSameContext() && activeTab === "images") {
          renderImages();
        }
      }

      if (unsupported) {
        const msg = "目标节点 Agent 版本较旧，暂不支持此能力，请升级 Agent。";
        if (isSameContext()) setError(msg);
        showStatus(msg, true);
        return;
      }
      if (failed > 0) {
        const msg = `移除完成：成功 ${removed}，失败 ${failed}（${lastErr}）`;
        if (isSameContext()) setError(msg);
        showStatus(msg, true, removed > 0 ? "partial" : "failed");
      } else {
        if (isSameContext()) setError("");
        showStatus(`已安全移除 ${removed} 个未使用镜像。`, false);
      }
      if (isSameContext()) {
        await loadResources({ forceRefresh: true, preserveError: failed > 0 });
      }
    };

    const imageDisplaySpec = (img) => {
      const repo = String(img.repository || "").trim();
      const tag = String(img.tag || "").trim();
      const rawRef = String(img.ref || "").trim();
      const isUntaggedRepo = !repo || repo === "<none>";
      const isUntaggedTag = !tag || tag === "<none>";
      const isRawNone = rawRef === "<none>:<none>" || rawRef === "<none>";

      if ((isUntaggedRepo && isUntaggedTag) || (isRawNone && isUntaggedRepo)) {
        return {
          label: "无标签镜像",
          isUntagged: true,
          dangling: true,
          raw: img.id || rawRef || "<none>:<none>",
        };
      }
      if (!isUntaggedRepo && isUntaggedTag) {
        return {
          label: `${repo}（无标签）`,
          isUntagged: true,
          dangling: Boolean(img.dangling),
          raw: rawRef || repo,
        };
      }
      const full = (!isUntaggedRepo && !isUntaggedTag) ? `${repo}:${tag}` : (rawRef || img.id || "无标签镜像");
      return {
        label: full,
        isUntagged: false,
        dangling: Boolean(img.dangling),
        raw: full,
      };
    };

    const renderImages = () => {
      if (!imagesPanel) return;
      imagesPanel.replaceChildren();
      const query = String(searchInput?.value || "").trim().toLowerCase();
      const filter = imageFilterSelect ? imageFilterSelect.value : "all";
      const images = Array.isArray(resourcesSnap?.images) ? resourcesSnap.images : [];
      const filtered = images.filter((img) => {
        if (filter === "in_use" && !img.in_use) return false;
        if (filter === "unused" && img.in_use) return false;
        if (query) {
          const spec = imageDisplaySpec(img);
          const managedNames = Array.isArray(img.managed_apps) ? img.managed_apps.map((id) => `${id} ${appDisplayLabel(id)}`).join(" ") : "";
          const hay = `${spec.label} ${img.repository || ""} ${img.tag || ""} ${img.ref || ""} ${img.id || ""} ${managedNames}`.toLowerCase();
          if (!hay.includes(query)) return false;
        }
        return true;
      });

      const imgSort = tableSort.images;
      const imgDir = imgSort.dir === "desc" ? -1 : 1;
      filtered.sort((a, b) => {
        if (imgSort.key === "size") {
          return imgDir * (Number(a.size_bytes || 0) - Number(b.size_bytes || 0));
        }
        if (imgSort.key === "status") {
          return imgDir * ((a.in_use ? 1 : 0) - (b.in_use ? 1 : 0));
        }
        if (imgSort.key === "created") {
          return imgDir * String(a.created_at || a.created_since || "").localeCompare(String(b.created_at || b.created_since || ""));
        }
        return imgDir * imageDisplaySpec(a).label.localeCompare(imageDisplaySpec(b).label);
      });

      if (!filtered.length) {
        const empty = document.createElement("div");
        empty.className = "ui-empty resources-empty";
        const title = document.createElement("h3");
        title.className = "ui-empty__title";
        title.textContent = images.length ? "没有匹配的镜像" : "暂无镜像数据";
        empty.append(title);
        imagesPanel.append(empty);
        syncRemoveSelectedBtn();
        return;
      }

      const wrap = document.createElement("div");
      wrap.className = "ui-table-wrap resources-table-wrap";
      const table = document.createElement("table");
      table.className = "ui-table resources-table resources-table--images";
      const unusedRefs = filtered
        .filter((img) => !img.in_use)
        .map((img) => imageRemoveRef(img))
        .filter(Boolean);
      const thead = document.createElement("thead");
      const headTr = document.createElement("tr");
      const checkTh = document.createElement("th");
      checkTh.className = "resources-col-check";
      let allCb = null;
      const syncAllCb = () => {
        if (!allCb) return;
        allCb.checked = unusedRefs.length > 0 && unusedRefs.every((ref) => selectedImages.has(ref));
        allCb.indeterminate = !allCb.checked && unusedRefs.some((ref) => selectedImages.has(ref));
      };
      if (unusedRefs.length) {
        allCb = document.createElement("input");
        allCb.type = "checkbox";
        allCb.disabled = isRemovingForCurrentNode();
        allCb.setAttribute("aria-label", "全选未使用镜像");
        allCb.title = "全选当前未使用镜像";
        syncAllCb();
        allCb.addEventListener("change", () => {
          unusedRefs.forEach((ref) => {
            if (allCb.checked) selectedImages.add(ref);
            else selectedImages.delete(ref);
          });
          renderImages();
        });
        checkTh.append(allCb);
      } else {
        const sr = document.createElement("span");
        sr.className = "ui-sr-only";
        sr.textContent = "选择";
        checkTh.append(sr);
      }
      headTr.append(checkTh);
      headTr.append(
        makeSortableTh("images", "name", "仓库 / 标签", renderImages),
        (() => { const th = document.createElement("th"); th.textContent = "镜像 ID"; return th; })(),
        makeSortableTh("images", "size", "大小", renderImages),
        makeSortableTh("images", "status", "状态", renderImages),
        makeSortableTh("images", "created", "创建时间", renderImages),
        (() => { const th = document.createElement("th"); th.textContent = "操作"; return th; })(),
      );
      thead.append(headTr);
      const tbody = document.createElement("tbody");

      filtered.forEach((img) => {
        const tr = document.createElement("tr");
        const inUse = Boolean(img.in_use);
        tr.dataset.inUse = String(inUse);
        if (inUse) tr.className = "resources-row--protected";

        const ref = imageRemoveRef(img);
        const spec = imageDisplaySpec(img);

        const checkTd = document.createElement("td");
        checkTd.className = "resources-col-check";
        const cb = document.createElement("input");
        cb.type = "checkbox";
        cb.disabled = inUse || isRemovingForCurrentNode();
        cb.checked = !inUse && selectedImages.has(ref);
        cb.setAttribute("aria-label", inUse ? `在用镜像受保护：${spec.label}` : `选择 ${spec.label}`);
        if (inUse) {
          cb.className = "resources-check--protected";
          cb.title = "在用镜像受保护，不可勾选删除";
        } else {
          cb.addEventListener("change", () => {
            if (cb.checked) selectedImages.add(ref);
            else selectedImages.delete(ref);
            syncAllCb();
            syncRemoveSelectedBtn();
          });
        }
        checkTd.append(cb);

        const nameTd = document.createElement("td");
        nameTd.className = "resources-col-name";
        const nameWrap = document.createElement("div");
        nameWrap.className = "resources-image-name";
        const nameText = document.createElement("span");
        nameText.className = spec.isUntagged ? "resources-image-untagged" : "resources-mono";
        nameText.textContent = spec.label;
        if (spec.raw && spec.raw !== spec.label) nameText.title = spec.raw;
        nameWrap.append(nameText);
        if (spec.dangling) {
          const dBadge = document.createElement("span");
          dBadge.className = "ui-badge ui-badge--warning";
          dBadge.textContent = "悬空";
          nameWrap.append(dBadge);
        }
        nameTd.append(nameWrap);
        const managedApps = Array.isArray(img.managed_apps) ? img.managed_apps.filter(Boolean) : [];
        if (managedApps.length) {
          const appStrip = document.createElement("div");
          appStrip.className = "resources-image-apps";
          managedApps.forEach((appID) => {
            const link = makeAppLink(appID);
            if (link) appStrip.append(link);
          });
          nameTd.append(appStrip);
        }

        const idTd = document.createElement("td");
        idTd.className = "resources-col-id";
        const fullID = String(img.id || "");
        const shortID = fullID.replace(/^sha256:/, "").slice(0, 12);
        if (shortID) {
          const copyChip = document.createElement("span");
          copyChip.className = "resources-id-copy resources-mono";
          copyChip.setAttribute("role", "button");
          copyChip.tabIndex = 0;
          copyChip.dataset.copyImageId = fullID || shortID;
          copyChip.title = `点击复制完整镜像 ID：${fullID || shortID}`;
          copyChip.setAttribute("aria-label", `复制镜像 ID ${shortID}`);
          copyChip.append(document.createTextNode(shortID), iconNode("copy"));
          const triggerCopy = async () => {
            const ok = await copyPlainText(fullID || shortID);
            showStatus(ok ? `已复制镜像 ID ${shortID}。` : "复制失败，请手动复制。", !ok);
          };
          copyChip.addEventListener("click", triggerCopy);
          copyChip.addEventListener("keydown", (event) => {
            if (event.key === "Enter" || event.key === " ") {
              event.preventDefault();
              triggerCopy();
            }
          });
          idTd.append(copyChip);
        } else {
          idTd.textContent = "—";
        }

        const sizeTd = document.createElement("td");
        sizeTd.className = "resources-col-nowrap";
        sizeTd.textContent = img.size || (img.size_bytes ? formatFileSize(img.size_bytes) : "—");

        const statusTd = document.createElement("td");
        statusTd.className = "resources-col-nowrap";
        const badge = document.createElement("span");
        badge.className = inUse ? "ui-badge ui-badge--success" : "ui-badge";
        badge.textContent = inUse ? "使用中" : "未使用";
        statusTd.append(badge);

        const createdTd = document.createElement("td");
        createdTd.className = "resources-col-nowrap";
        const createdRaw = img.created_since || img.created_at || "";
        createdTd.textContent = localizeDockerRelativeTime(createdRaw, formatTime);
        if (createdRaw && createdTd.textContent !== createdRaw) {
          createdTd.title = createdRaw;
        }

        const actTd = document.createElement("td");
        actTd.className = "resources-col-action";
        const rmBtn = document.createElement("button");
        rmBtn.type = "button";
        if (inUse) {
          rmBtn.className = "ui-btn ui-btn--ghost ui-btn--sm resources-protected-btn";
          rmBtn.textContent = "使用中 · 受保护";
          rmBtn.disabled = true;
          rmBtn.title = "在用镜像受保护，禁止强制删除";
        } else {
          rmBtn.className = "ui-btn ui-btn--danger-soft ui-btn--sm";
          rmBtn.textContent = "移除";
          rmBtn.disabled = isRemovingForCurrentNode();
          rmBtn.addEventListener("click", () => removeSingleOrBatchImages([ref]));
        }
        actTd.append(rmBtn);

        tr.append(checkTd, nameTd, idTd, sizeTd, statusTd, createdTd, actTd);
        tbody.append(tr);
      });

      table.append(thead, tbody);
      wrap.append(table);
      imagesPanel.append(wrap);
      syncRemoveSelectedBtn();
    };

    const renderVolumes = () => {
      if (!volumesPanel) return;
      volumesPanel.replaceChildren();
      const query = String(searchInput?.value || "").trim().toLowerCase();
      const volumes = Array.isArray(resourcesSnap?.volumes) ? resourcesSnap.volumes : [];
      const filtered = volumes.filter((v) => {
        if (!query) return true;
        const appLabel = v.managed_app ? appDisplayLabel(v.managed_app) : "";
        return `${v.name || ""} ${v.driver || ""} ${v.managed_app || ""} ${appLabel}`.toLowerCase().includes(query);
      });

      const volSort = tableSort.volumes;
      const volDir = volSort.dir === "desc" ? -1 : 1;
      filtered.sort((a, b) => {
        if (volSort.key === "driver") return volDir * String(a.driver || "").localeCompare(String(b.driver || ""));
        if (volSort.key === "app") return volDir * String(a.managed_app || "").localeCompare(String(b.managed_app || ""));
        if (volSort.key === "status") return volDir * ((a.in_use ? 1 : 0) - (b.in_use ? 1 : 0));
        return volDir * String(a.name || "").localeCompare(String(b.name || ""));
      });

      if (!filtered.length) {
        const empty = document.createElement("div");
        empty.className = "ui-empty resources-empty";
        const title = document.createElement("h3");
        title.className = "ui-empty__title";
        title.textContent = volumes.length ? "没有匹配的命名卷" : "暂无命名卷";
        empty.append(title);
        volumesPanel.append(empty);
        return;
      }

      const showDetailsCol = resourcesSnap?.details_supported !== false;
      const wrap = document.createElement("div");
      wrap.className = "ui-table-wrap resources-table-wrap";
      const table = document.createElement("table");
      table.className = "ui-table resources-table resources-table--volumes";
      const thead = document.createElement("thead");
      const headTr = document.createElement("tr");
      headTr.append(
        makeSortableTh("volumes", "name", "卷名称", renderVolumes),
        makeSortableTh("volumes", "driver", "驱动", renderVolumes),
        (() => { const th = document.createElement("th"); th.textContent = "作用域"; return th; })(),
        makeSortableTh("volumes", "app", "关联应用", renderVolumes),
        makeSortableTh("volumes", "status", "状态", renderVolumes),
      );
      if (showDetailsCol) {
        const actTh = document.createElement("th");
        actTh.textContent = "操作";
        headTr.append(actTh);
      }
      thead.append(headTr);
      table.append(thead);
      const tbody = document.createElement("tbody");
      filtered.forEach((vol) => {
        const tr = document.createElement("tr");
        const nameTd = document.createElement("td");
        nameTd.className = "resources-mono resources-col-name";
        nameTd.textContent = vol.name || "—";
        if (vol.name) nameTd.title = vol.name;

        const drvTd = document.createElement("td");
        drvTd.className = "resources-col-nowrap";
        drvTd.textContent = vol.driver || "local";

        const scopeTd = document.createElement("td");
        scopeTd.className = "resources-col-nowrap";
        scopeTd.textContent = localizeScope(vol.scope);

        const appTd = document.createElement("td");
        appTd.className = "resources-col-nowrap";
        if (vol.managed_app) {
          const link = makeAppLink(vol.managed_app);
          if (link) appTd.append(link);
        } else {
          appTd.textContent = "—";
        }

        const stTd = document.createElement("td");
        stTd.className = "resources-col-nowrap";
        const sb = document.createElement("span");
        sb.className = vol.in_use ? "ui-badge ui-badge--success" : "ui-badge";
        sb.textContent = vol.in_use ? "使用中" : "闲置";
        stTd.append(sb);

        tr.append(nameTd, drvTd, scopeTd, appTd, stTd);
        if (showDetailsCol) {
          const actTd = document.createElement("td");
          actTd.className = "resources-col-action";
          const detBtn = document.createElement("button");
          detBtn.type = "button";
          detBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
          detBtn.dataset.resourceInspect = "volume";
          detBtn.dataset.resourceName = vol.name || "";
          detBtn.textContent = "详情";
          detBtn.addEventListener("click", () => openResourceInspectDrawer("volume", vol.name));
          actTd.append(detBtn);
          tr.append(actTd);
        }
        tbody.append(tr);
      });
      table.append(tbody);
      wrap.append(table);
      volumesPanel.append(wrap);
    };

    const renderNetworks = () => {
      if (!networksPanel) return;
      networksPanel.replaceChildren();
      const query = String(searchInput?.value || "").trim().toLowerCase();
      const networks = Array.isArray(resourcesSnap?.networks) ? resourcesSnap.networks : [];
      const filtered = networks.filter((n) => {
        if (!query) return true;
        const appLabel = n.managed_app ? appDisplayLabel(n.managed_app) : "";
        return `${n.name || ""} ${n.driver || ""} ${n.managed_app || ""} ${appLabel}`.toLowerCase().includes(query);
      });

      const netSort = tableSort.networks;
      const netDir = netSort.dir === "desc" ? -1 : 1;
      filtered.sort((a, b) => {
        if (netSort.key === "driver") return netDir * String(a.driver || "").localeCompare(String(b.driver || ""));
        if (netSort.key === "app") return netDir * String(a.managed_app || "").localeCompare(String(b.managed_app || ""));
        return netDir * String(a.name || "").localeCompare(String(b.name || ""));
      });

      if (!filtered.length) {
        const empty = document.createElement("div");
        empty.className = "ui-empty resources-empty";
        const title = document.createElement("h3");
        title.className = "ui-empty__title";
        title.textContent = networks.length ? "没有匹配的网络" : "暂无网络列表";
        empty.append(title);
        networksPanel.append(empty);
        return;
      }

      const showDetailsCol = resourcesSnap?.details_supported !== false;
      const wrap = document.createElement("div");
      wrap.className = "ui-table-wrap resources-table-wrap";
      const table = document.createElement("table");
      table.className = "ui-table resources-table resources-table--networks";
      const thead = document.createElement("thead");
      const headTr = document.createElement("tr");
      headTr.append(
        makeSortableTh("networks", "name", "网络名称", renderNetworks),
        (() => { const th = document.createElement("th"); th.textContent = "ID"; return th; })(),
        makeSortableTh("networks", "driver", "驱动", renderNetworks),
        (() => { const th = document.createElement("th"); th.textContent = "作用域"; return th; })(),
        (() => { const th = document.createElement("th"); th.textContent = "网络属性"; return th; })(),
        makeSortableTh("networks", "app", "关联应用", renderNetworks),
      );
      if (showDetailsCol) {
        const actTh = document.createElement("th");
        actTh.textContent = "操作";
        headTr.append(actTh);
      }
      thead.append(headTr);
      table.append(thead);
      const tbody = document.createElement("tbody");
      filtered.forEach((net) => {
        const tr = document.createElement("tr");
        const nameTd = document.createElement("td");
        nameTd.className = "resources-mono resources-col-name";
        nameTd.textContent = net.name || "—";
        if (net.name) nameTd.title = net.name;

        const idTd = document.createElement("td");
        idTd.className = "resources-mono resources-col-id";
        idTd.textContent = String(net.id || "").slice(0, 12) || "—";

        const drvTd = document.createElement("td");
        drvTd.className = "resources-col-nowrap";
        drvTd.textContent = net.driver || "—";

        const scopeTd = document.createElement("td");
        scopeTd.className = "resources-col-nowrap";
        scopeTd.textContent = localizeScope(net.scope);

        const attrTd = document.createElement("td");
        attrTd.className = "resources-col-nowrap";
        const attrs = [];
        if (net.internal) attrs.push("内部网络");
        if (net.ipv6) attrs.push("IPv6");
        attrTd.textContent = attrs.length ? attrs.join(" · ") : "标准";

        const appTd = document.createElement("td");
        appTd.className = "resources-col-nowrap";
        if (net.managed_app) {
          const link = makeAppLink(net.managed_app);
          if (link) appTd.append(link);
        } else {
          appTd.textContent = "—";
        }

        tr.append(nameTd, idTd, drvTd, scopeTd, attrTd, appTd);
        if (showDetailsCol) {
          const actTd = document.createElement("td");
          actTd.className = "resources-col-action";
          const detBtn = document.createElement("button");
          detBtn.type = "button";
          detBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
          detBtn.dataset.resourceInspect = "network";
          detBtn.dataset.resourceName = net.name || "";
          detBtn.textContent = "详情";
          detBtn.addEventListener("click", () => openResourceInspectDrawer("network", net.name));
          actTd.append(detBtn);
          tr.append(actTd);
        }
        tbody.append(tr);
      });
      table.append(tbody);
      wrap.append(table);
      networksPanel.append(wrap);
    };

    const handleImportUnmanaged = async (group) => {
      const agentID = activeAgentID;
      const snapshot = unmanagedSnap;
      if (!agentID || snapshot?.agent_id !== agentID || !snapshot.groups?.includes(group)) return;
      const current = () => viewActive && agentID === activeAgentID && snapshot === unmanagedSnap;
      const containerIDs = (group.containers || []).map((c) => c.id).filter(Boolean);
      if (!containerIDs.length) return;
      try {
        showStatus("正在生成脱敏 Compose 纳管草案…", false, "running");
        const payload = await sendPluginJSON("api/nodes/unmanaged/draft", {
          agent_id: agentID,
          container_ids: containerIDs,
          project_name: group.name || "",
        });
        if (!current()) return;
        const draft = payload.unmanaged_draft;
        if (!draft || draft.supported === false) {
          showStatus("目标节点 Agent 版本较旧，暂不支持此能力，请升级 Agent。", true);
          return;
        }
        showStatus("", false);
        openUnmanagedImportDraft({
          agentID,
          group,
          draft,
        });
      } catch (err) {
        if (current()) showStatus(err.message || "生成纳管草案失败", true);
      }
    };

    const collectManagedPortMap = () => {
      const portOwners = new Map();
      const apps = typeof getApps === "function" ? (getApps() || []) : [];
      apps.forEach((app) => {
        if (!app) return;
        if (app.agent_id && activeAgentID && app.agent_id !== activeAgentID) return;
        const ports = Array.isArray(app.ports) ? app.ports : (Array.isArray(app.published_ports) ? app.published_ports : []);
        const label = app.meta?.display_name || app.name || app.id;
        ports.forEach((rawPort) => {
          const p = Number(rawPort);
          if (!Number.isFinite(p) || p <= 0) return;
          if (!portOwners.has(p)) portOwners.set(p, []);
          const owners = portOwners.get(p);
          if (!owners.includes(label)) owners.push(label);
        });
      });
      return portOwners;
    };

    const collectGroupPorts = (group) => {
      const set = new Set();
      (group.published_ports || []).forEach((p) => {
        const n = Number(p);
        if (Number.isFinite(n) && n > 0) set.add(n);
      });
      (group.containers || []).forEach((c) => {
        (c.ports || []).forEach((p) => {
          const n = Number(p?.host_port);
          if (Number.isFinite(n) && n > 0) set.add(n);
        });
      });
      return [...set].sort((a, b) => a - b);
    };

    const collectGroupMounts = (group) => {
      const seen = new Set();
      const mounts = [];
      (group.containers || []).forEach((c) => {
        (c.mounts || []).forEach((m) => {
          const text = String(m || "").trim();
          if (text && !seen.has(text)) {
            seen.add(text);
            mounts.push(text);
          }
        });
      });
      return mounts;
    };

    const collectGroupNetworks = (group) => {
      const seen = new Set();
      const nets = [];
      (group.networks || []).forEach((n) => {
        const text = String(n || "").trim();
        if (text && !seen.has(text)) {
          seen.add(text);
          nets.push(text);
        }
      });
      (group.containers || []).forEach((c) => {
        (c.networks || []).forEach((n) => {
          const text = String(n || "").trim();
          if (text && !seen.has(text)) {
            seen.add(text);
            nets.push(text);
          }
        });
      });
      return nets;
    };

    const renderUnmanaged = () => {
      if (!unmanagedPanel) return;
      unmanagedPanel.replaceChildren();

      const header = document.createElement("div");
      header.className = "unmanaged-head";
      const desc = document.createElement("p");
      desc.className = "hint";
      desc.textContent = "只读扫描目标节点上未归属当前 docker-app 托管列表的容器，严禁读取宿主机外部目录或明文环境变量。";
      const scanBtn = document.createElement("button");
      scanBtn.type = "button";
      scanBtn.id = "unmanaged-scan-btn";
      scanBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
      scanBtn.append(iconNode("refresh"), document.createTextNode("扫描未纳管容器"));
      scanBtn.addEventListener("click", () => loadUnmanaged({ forceRefresh: true }));
      header.append(desc, scanBtn);
      unmanagedPanel.append(header);

      if (!unmanagedSnap || unmanagedSnap.agent_id !== activeAgentID) return;
      if (unmanagedSnap.supported === false) {
        const notice = document.createElement("div");
        notice.className = "overview-runtime-notice";
        notice.dataset.tone = "warning";
        notice.textContent = "目标节点 Agent 版本较旧，暂不支持此能力，请升级 Agent。";
        unmanagedPanel.append(notice);
        return;
      }

      const groups = Array.isArray(unmanagedSnap.groups) ? unmanagedSnap.groups : [];
      const query = String(searchInput?.value || "").trim().toLowerCase();
      const filtered = groups.filter((g) => {
        if (!query) return true;
        const hay = `${g.name || ""} ${(g.images || []).join(" ")} ${(g.networks || []).join(" ")} ${(g.containers || []).map((c) => `${c.name || ""} ${(c.mounts || []).join(" ")}`).join(" ")}`.toLowerCase();
        return hay.includes(query);
      });

      if (!filtered.length) {
        const empty = document.createElement("div");
        empty.className = "ui-empty resources-empty";
        const title = document.createElement("h3");
        title.className = "ui-empty__title";
        title.textContent = groups.length
          ? "没有匹配的未纳管容器"
          : "该节点未发现未纳管容器，所有容器均已纳入托管或处于空闲状态。";
        empty.append(title);
        unmanagedPanel.append(empty);
        return;
      }

      const managedPortOwners = collectManagedPortMap();
      const occupiedPorts = new Set((unmanagedSnap.occupied_ports || []).map(Number).filter((p) => Number.isFinite(p) && p > 0));
      const portGroupCount = new Map();
      groups.forEach((g) => {
        if ((g.running_count || 0) <= 0) return;
        collectGroupPorts(g).forEach((p) => {
          portGroupCount.set(p, (portGroupCount.get(p) || 0) + 1);
        });
      });

      const grid = document.createElement("div");
      grid.className = "unmanaged-grid";
      filtered.forEach((group) => {
        const card = document.createElement("article");
        card.className = "ui-card unmanaged-card";

        const groupPorts = collectGroupPorts(group);
        const managedConflicts = groupPorts.filter((p) => managedPortOwners.has(p));
        const isRunningGroup = (group.running_count || 0) > 0;
        const crossGroupConflicts = groupPorts.filter((p) => {
          if (managedPortOwners.has(p)) return false;
          if (isRunningGroup) return (portGroupCount.get(p) || 0) > 1;
          return (portGroupCount.get(p) || 0) > 0 || occupiedPorts.has(p);
        });
        const selfOccupiedPorts = isRunningGroup
          ? groupPorts.filter((p) => !managedPortOwners.has(p) && !crossGroupConflicts.includes(p) && occupiedPorts.has(p))
          : [];

        const head = document.createElement("div");
        head.className = "unmanaged-card__head";
        const titleWrap = document.createElement("div");
        titleWrap.className = "unmanaged-card__title";
        const title = document.createElement("h4");
        title.textContent = group.name || group.suggested_app_id || "未命名容器组";
        const badgeRow = document.createElement("div");
        badgeRow.className = "unmanaged-card__badges";
        const kindBadge = document.createElement("span");
        kindBadge.className = group.kind === "compose" ? "ui-badge ui-badge--info ui-badge--plain" : "ui-badge ui-badge--plain";
        kindBadge.textContent = group.kind === "compose" ? "外部 Compose 栈" : "独立容器";
        badgeRow.append(kindBadge);

        if (managedConflicts.length > 0) {
          const conflictBadge = document.createElement("span");
          conflictBadge.className = "ui-badge ui-badge--warning unmanaged-port-conflict";
          conflictBadge.dataset.portConflict = "managed";
          const ownerNames = [...new Set(managedConflicts.flatMap((p) => managedPortOwners.get(p) || []))];
          conflictBadge.textContent = `端口冲突 ${managedConflicts.map((p) => `:${p}`).join(" ")}`;
          conflictBadge.title = `与已托管应用端口重叠：${ownerNames.join("、")}`;
          badgeRow.append(conflictBadge);
        } else if (crossGroupConflicts.length > 0) {
          const conflictBadge = document.createElement("span");
          conflictBadge.className = "ui-badge ui-badge--warning unmanaged-port-conflict";
          conflictBadge.dataset.portConflict = "unmanaged";
          conflictBadge.textContent = `端口冲突 ${crossGroupConflicts.map((p) => `:${p}`).join(" ")}`;
          conflictBadge.title = "与其他运行中未纳管容器端口重叠";
          badgeRow.append(conflictBadge);
        } else if (selfOccupiedPorts.length > 0) {
          const occupiedBadge = document.createElement("span");
          occupiedBadge.className = "ui-badge ui-badge--warning unmanaged-port-conflict";
          occupiedBadge.dataset.portConflict = "occupied";
          occupiedBadge.textContent = `导入前需停旧容器 ${selfOccupiedPorts.map((p) => `:${p}`).join(" ")}`;
          occupiedBadge.title = "原容器正在占用宿主机端口，导入部署前建议先停止原容器以释放端口";
          badgeRow.append(occupiedBadge);
        }
        titleWrap.append(title, badgeRow);

        const importBtn = document.createElement("button");
        importBtn.type = "button";
        importBtn.className = "ui-btn ui-btn--sm";
        importBtn.dataset.unmanagedImport = group.key || group.name || "";
        importBtn.textContent = "导入纳管";
        importBtn.addEventListener("click", () => handleImportUnmanaged(group));
        head.append(titleWrap, importBtn);

        const meta = document.createElement("p");
        meta.className = "unmanaged-card__meta";
        const portsText = groupPorts.length
          ? ` · 端口 ${groupPorts.map((p) => `:${p}`).join(" ")}`
          : "";
        meta.textContent = `共 ${group.total_count || (group.containers || []).length} 个容器（${group.running_count || 0} 运行中）${portsText}`;

        const networks = collectGroupNetworks(group);
        const mounts = collectGroupMounts(group);
        let summaryEl = null;
        if (networks.length || mounts.length) {
          summaryEl = document.createElement("div");
          summaryEl.className = "unmanaged-card__summary";
          if (networks.length) {
            const netRow = document.createElement("div");
            netRow.className = "unmanaged-summary-row";
            const netLabel = document.createElement("span");
            netLabel.className = "unmanaged-summary-label";
            netLabel.textContent = "网络";
            const netVals = document.createElement("div");
            netVals.className = "unmanaged-summary-chips";
            networks.slice(0, 4).forEach((n) => {
              const chip = document.createElement("span");
              chip.className = "app-meta-chip resources-mono";
              chip.textContent = n;
              netVals.append(chip);
            });
            if (networks.length > 4) {
              const more = document.createElement("span");
              more.className = "app-meta-chip";
              more.textContent = `+${networks.length - 4}`;
              netVals.append(more);
            }
            netRow.append(netLabel, netVals);
            summaryEl.append(netRow);
          }
          if (mounts.length) {
            const mountRow = document.createElement("div");
            mountRow.className = "unmanaged-summary-row";
            const mountLabel = document.createElement("span");
            mountLabel.className = "unmanaged-summary-label";
            mountLabel.textContent = "挂载";
            const mountVals = document.createElement("div");
            mountVals.className = "unmanaged-summary-chips";
            mounts.slice(0, 3).forEach((m) => {
              const chip = document.createElement("span");
              chip.className = "app-meta-chip resources-mono";
              chip.textContent = m;
              chip.title = m;
              mountVals.append(chip);
            });
            if (mounts.length > 3) {
              const more = document.createElement("span");
              more.className = "app-meta-chip";
              more.textContent = `共 ${mounts.length} 项`;
              more.title = mounts.join("\n");
              mountVals.append(more);
            }
            mountRow.append(mountLabel, mountVals);
            summaryEl.append(mountRow);
          }
        }

        const list = document.createElement("ul");
        list.className = "unmanaged-container-list";
        (group.containers || []).forEach((c) => {
          const li = document.createElement("li");
          const cName = document.createElement("strong");
          cName.textContent = c.name || c.short_id || c.id;
          const cImg = document.createElement("span");
          cImg.className = "resources-mono";
          cImg.textContent = c.image || "";
          const cState = document.createElement("span");
          cState.className = String(c.state || "").toLowerCase() === "running" ? "ui-badge ui-badge--success" : "ui-badge";
          cState.textContent = localizeContainerState(c.state);
          li.append(cName, cImg, cState);
          list.append(li);
        });

        card.append(head, meta);
        if (summaryEl) card.append(summaryEl);
        card.append(list);
        grid.append(card);
      });
      unmanagedPanel.append(grid);
    };

    const renderCurrentTab = () => {
      if (imagesPanel) imagesPanel.hidden = activeTab !== "images";
      if (volumesPanel) volumesPanel.hidden = activeTab !== "volumes";
      if (networksPanel) networksPanel.hidden = activeTab !== "networks";
      if (unmanagedPanel) unmanagedPanel.hidden = activeTab !== "unmanaged";
      if (imageFilterSelect) imageFilterSelect.hidden = activeTab !== "images";
      syncSearchPlaceholder();
      if (tabsEl) {
        let activeBtn = null;
        tabsEl.querySelectorAll("[data-resources-tab]").forEach((btn) => {
          const selected = btn.dataset.resourcesTab === activeTab;
          btn.setAttribute("aria-selected", String(selected));
          btn.tabIndex = selected ? 0 : -1;
          if (selected) activeBtn = btn;
        });
        if (activeBtn && tabsEl.scrollWidth > tabsEl.clientWidth + 1 && typeof activeBtn.scrollIntoView === "function") {
          activeBtn.scrollIntoView({ block: "nearest", inline: "nearest" });
        }
      }
      const missingDetails = activeTab !== "unmanaged" && resourcesSnap?.details_supported === false;
      const noRows = missingDetails && !resourcesSnap[activeTab]?.length;
      if (detailsBanner) {
        detailsBanner.hidden = !missingDetails;
        if (missingDetails) {
          const legacy = ["legacy_agent", "legacy_agent_proxy"].includes(resourcesSnap.unsupported_reason);
          detailsBanner.querySelector("p").textContent = legacy
            ? "当前节点不支持部分资源明细，请检查 Agent 和 Docker 插件版本。"
            : "暂时无法读取资源明细，请点击右上角刷新重试。";
        }
      }
      if (toolbar) toolbar.hidden = noRows;
      if (noRows) {
        const panels = { images: imagesPanel, volumes: volumesPanel, networks: networksPanel };
        panels[activeTab]?.replaceChildren();
        syncRemoveSelectedBtn();
        return;
      }
      if (activeTab === "images") renderImages();
      else if (activeTab === "volumes") renderVolumes();
      else if (activeTab === "networks") renderNetworks();
      else if (activeTab === "unmanaged") renderUnmanaged();
      syncRemoveSelectedBtn();
    };

    const loadResources = async ({ forceRefresh = false, preserveError = false } = {}) => {
      syncAgentSelect();
      if (!activeAgentID) {
        setError("当前没有可查询的节点。");
        return;
      }
      if (resourcesAbort) resourcesAbort.abort();
      resourcesAbort = new AbortController();
      const seq = ++resourcesSeq;
      const agentID = activeAgentID;
      resourcesLoading = true;
      syncLoading();
      if (!preserveError) setError("");
      try {
        const qs = `agent_id=${encodeURIComponent(agentID)}${forceRefresh ? "&refresh=1" : ""}`;
        const payload = await panelJSON(`api/nodes/resources?${qs}`, { signal: resourcesAbort.signal });
        if (seq !== resourcesSeq || activeAgentID !== agentID) return;
        if (payload.node_resources?.agent_id !== agentID) throw new Error("读取节点资源失败，请重试。");
        resourcesSnap = payload.node_resources || null;
        selectedImages.clear();
        if (activeTab !== "unmanaged" || !unmanagedSnap) updateFreshness(resourcesSnap);
        renderDiskMetrics(resourcesSnap);
        renderCurrentTab();
      } catch (err) {
        if (err && err.name === "AbortError") return;
        if (seq !== resourcesSeq) return;
        if (resourcesSnap) {
          resourcesSnap = { ...resourcesSnap, stale: true, refreshing: false };
          if (activeTab !== "unmanaged") updateFreshness(resourcesSnap);
        }
        setError(err.message || "读取节点资源失败，请重试。");
      } finally {
        if (seq === resourcesSeq) {
          resourcesLoading = false;
          syncLoading();
        }
      }
    };

    const loadUnmanaged = async ({ forceRefresh = false } = {}) => {
      syncAgentSelect();
      if (!activeAgentID) return;
      if (unmanagedAbort) unmanagedAbort.abort();
      unmanagedAbort = new AbortController();
      const seq = ++unmanagedSeq;
      const agentID = activeAgentID;
      unmanagedLoading = true;
      syncLoading();
      setError("");
      try {
        const qs = `agent_id=${encodeURIComponent(agentID)}${forceRefresh ? "&refresh=1" : ""}`;
        const payload = await panelJSON(`api/nodes/unmanaged?${qs}`, { signal: unmanagedAbort.signal });
        if (seq !== unmanagedSeq || activeAgentID !== agentID) return;
        if (payload.unmanaged?.agent_id !== agentID) throw new Error("扫描未纳管容器失败，请重试。");
        unmanagedSnap = payload.unmanaged || null;
        if (activeTab === "unmanaged") updateFreshness(unmanagedSnap);
        renderUnmanaged();
      } catch (err) {
        if (err && err.name === "AbortError") return;
        if (seq !== unmanagedSeq) return;
        if (unmanagedSnap) {
          unmanagedSnap = { ...unmanagedSnap, stale: true, refreshing: false };
          if (activeTab === "unmanaged") updateFreshness(unmanagedSnap);
        }
        setError(err.message || "扫描未纳管容器失败，请重试。");
      } finally {
        if (seq === unmanagedSeq) {
          unmanagedLoading = false;
          syncLoading();
        }
      }
    };

    const setTab = async (tab) => {
      activeTab = tab || "images";
      renderCurrentTab();
      updateFreshness(activeTab === "unmanaged" ? (unmanagedSnap || resourcesSnap) : resourcesSnap);
      if (typeof onTabChange === "function") onTabChange(activeTab);
      if (activeTab === "unmanaged" && (!unmanagedSnap || unmanagedSnap.agent_id !== activeAgentID)) {
        await loadUnmanaged({ forceRefresh: false });
      }
    };

    tabsEl?.addEventListener("click", (event) => {
      const btn = event.target.closest("[data-resources-tab]");
      if (!btn) return;
      setTab(btn.dataset.resourcesTab);
    });
    nodeSelect?.addEventListener("change", () => {
      setResourceAgent(nodeSelect.value);
      renderCurrentTab();
      loadResources({ forceRefresh: false });
      if (activeTab === "unmanaged") loadUnmanaged({ forceRefresh: false });
    });
    refreshBtn?.addEventListener("click", () => {
      if (activeTab === "unmanaged") loadUnmanaged({ forceRefresh: true });
      else loadResources({ forceRefresh: true });
    });
    cleanupBtn?.addEventListener("click", () => {
      if (typeof openDiskCleanup === "function") openDiskCleanup(activeAgentID);
    });
    searchInput?.addEventListener("input", renderCurrentTab);
    imageFilterSelect?.addEventListener("change", renderImages);
    removeSelectedBtn?.addEventListener("click", () => {
      removeSingleOrBatchImages([...selectedImages]);
    });

    return {
      activate() {
        viewActive = true;
        syncAgentSelect();
        updateFreshness(activeTab === "unmanaged" ? (unmanagedSnap || resourcesSnap) : resourcesSnap);
        renderCurrentTab();
        loadResources({ forceRefresh: false });
        if (activeTab === "unmanaged") loadUnmanaged({ forceRefresh: false });
      },
      deactivate() {
        viewActive = false;
        cancelNodeReads();
      },
      refresh(forceRefresh = true) {
        if (activeTab === "unmanaged") return Promise.all([loadResources({ forceRefresh }), loadUnmanaged({ forceRefresh })]);
        return loadResources({ forceRefresh });
      },
      setTab,
      getActiveTab: () => activeTab,
    };
  };

  window.DockerAppResourcesView = {
    createResourcesView,
    localizeDockerRelativeTime,
    localizeContainerState,
  };
})();
