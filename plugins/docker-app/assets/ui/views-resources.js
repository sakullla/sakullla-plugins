// Nodes & Resources top-level section (R5, R10, R11, R12) for docker-app v0.5.0.
// Manages node engine/disk usage overview, Images / Volumes / Networks detail tables,
// safe non-force unused image removal, and Unmanaged container discovery + Import Wizard.
(() => {
  const createResourcesView = (deps) => {
    const {
      root,
      panelJSON,
      sendPluginJSON,
      iconNode,
      showStatus,
      askConfirm,
      formatFileSize,
      getAgents,
      getSelectedAgentID,
      isFleetMode,
      isAgentOnline,
      agentDisplayName,
      openDiskCleanup,
      openUnmanagedImportDraft,
    } = deps;

    if (!root) {
      return {
        activate() {},
        deactivate() {},
        refresh() {},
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
    const legacyBanner = root.querySelector("#resources-legacy-banner");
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

    const resolveTargetAgent = () => {
      const agents = getAgents();
      const current = getSelectedAgentID();
      if (!isFleetMode() && current) return current;
      if (activeAgentID && agents.some((a) => a && a.id === activeAgentID)) return activeAgentID;
      const online = agents.find((a) => isAgentOnline(a));
      return online ? online.id : (agents[0]?.id || "");
    };

    const syncAgentSelect = () => {
      if (!nodeSelect) return;
      const agents = getAgents();
      const target = resolveTargetAgent();
      activeAgentID = target;
      nodeSelect.replaceChildren();
      agents.forEach((agent) => {
        const opt = document.createElement("option");
        opt.value = agent.id;
        opt.textContent = `${agentDisplayName(agent)}${isAgentOnline(agent) ? "" : "（离线）"}`;
        nodeSelect.append(opt);
      });
      if (target) nodeSelect.value = target;
      if (nodeSelectWrap) nodeSelectWrap.hidden = agents.length <= 1;
    };

    const updateFreshness = (snap) => {
      if (!freshnessEl) return;
      if (!snap || !snap.observed_at) {
        freshnessEl.hidden = true;
        freshnessEl.textContent = "";
        return;
      }
      const ts = new Date(snap.observed_at);
      const timeText = Number.isNaN(ts.getTime()) ? snap.observed_at : ts.toLocaleTimeString();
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

    const syncLoading = () => {
      if (loadingEl) loadingEl.hidden = !(resourcesLoading || unmanagedLoading);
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
        { label: "镜像", cat: usage.images },
        { label: "构建缓存", cat: usage.build_cache },
        { label: "容器", cat: usage.containers },
        { label: "本地卷", cat: usage.local_volumes },
      ];
      items.forEach(({ label, cat }) => {
        const card = document.createElement("div");
        card.className = "ui-metric";
        const term = document.createElement("span");
        term.className = "ui-metric__label";
        term.textContent = label;
        const val = document.createElement("strong");
        val.className = "ui-metric__value";
        val.textContent = cat ? (cat.size || formatFileSize(cat.size_bytes || 0)) : "—";
        const sub = document.createElement("span");
        sub.className = "ui-metric__sub";
        if (cat) {
          const reclaim = cat.reclaimable || (cat.reclaimable_bytes ? formatFileSize(cat.reclaimable_bytes) : "");
          sub.textContent = reclaim
            ? `共 ${cat.total || 0} 项（活跃 ${cat.active || 0}）· 可回收 ${reclaim}`
            : `共 ${cat.total || 0} 项（活跃 ${cat.active || 0}）`;
        } else {
          sub.textContent = "—";
        }
        card.append(term, val, sub);
        if (cat) {
          let pct = -1;
          if (Number(cat.size_bytes || 0) > 0 && Number(cat.reclaimable_bytes || 0) >= 0) {
            pct = Math.max(0, Math.min(100, Math.round((Number(cat.reclaimable_bytes) / Number(cat.size_bytes)) * 100)));
          } else if (typeof cat.reclaimable === "string") {
            const m = cat.reclaimable.match(/(\d+(?:\.\d+)?)\s*%/);
            if (m) pct = Math.max(0, Math.min(100, Math.round(Number(m[1]))));
          }
          if (pct >= 0) {
            const meter = document.createElement("div");
            meter.className = "resources-metric-meter";
            meter.title = `可回收占比 ${pct}%`;
            const fill = document.createElement("span");
            fill.className = "resources-metric-meter__fill";
            if (pct >= 50) fill.dataset.level = "warn";
            fill.style.width = `${pct}%`;
            meter.append(fill);
            card.append(meter);
          }
        }
        diskGrid.append(card);
      });
      diskGrid.hidden = false;
    };

    const syncRemoveSelectedBtn = () => {
      if (!removeSelectedBtn) return;
      const count = selectedImages.size;
      removeSelectedBtn.hidden = activeTab !== "images" || count === 0;
      removeSelectedBtn.textContent = count > 0 ? `移除选中未使用镜像 (${count})` : "移除选中未使用镜像";
    };

    const removeSingleOrBatchImages = async (refs) => {
      const list = (Array.isArray(refs) ? refs : [refs]).filter(Boolean);
      if (!list.length || !activeAgentID) return;
      const ok = await askConfirm({
        title: "移除未使用镜像",
        body: `确定要安全移除 ${list.length} 个未使用镜像吗？\n${list.slice(0, 6).join("\n")}${list.length > 6 ? `\n…等 ${list.length} 个` : ""}\n系统不会强制删除正在被容器使用的镜像。`,
        confirm: "移除",
        cancel: "取消",
        danger: true,
      });
      if (!ok) return;

      let removed = 0;
      let failed = 0;
      let lastErr = "";
      for (const ref of list) {
        try {
          const payload = await sendPluginJSON("api/nodes/images/remove", {
            agent_id: activeAgentID,
            image: ref,
          });
          if (payload.image_remove && payload.image_remove.supported === false) {
            showStatus("目标节点 Agent 版本较旧，暂不支持此能力，请升级 Agent。", true);
            return;
          }
          if (payload.accepted) {
            removed += 1;
            selectedImages.delete(ref);
          } else {
            failed += 1;
            lastErr = payload.error || payload.image_remove?.message || "移除被拒绝";
          }
        } catch (err) {
          failed += 1;
          lastErr = err.message || "移除失败";
        }
      }
      if (failed > 0) {
        showStatus(`移除完成：成功 ${removed}，失败 ${failed}（${lastErr}）`, true, removed > 0 ? "partial" : "failed");
      } else {
        showStatus(`已安全移除 ${removed} 个未使用镜像。`, false);
      }
      await loadResources({ forceRefresh: true });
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
          const hay = `${img.repository || ""} ${img.tag || ""} ${img.ref || ""} ${img.id || ""}`.toLowerCase();
          if (!hay.includes(query)) return false;
        }
        return true;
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
      wrap.className = "ui-table-wrap";
      const table = document.createElement("table");
      table.className = "ui-table resources-table";
      const unusedRefs = filtered
        .filter((img) => !img.in_use)
        .map((img) => img.ref || (img.repository && img.tag ? `${img.repository}:${img.tag}` : img.id))
        .filter(Boolean);
      const thead = document.createElement("thead");
      const headTr = document.createElement("tr");
      const checkTh = document.createElement("th");
      checkTh.className = "resources-col-check";
      if (unusedRefs.length) {
        const allCb = document.createElement("input");
        allCb.type = "checkbox";
        allCb.setAttribute("aria-label", "全选未使用镜像");
        allCb.title = "全选当前未使用镜像";
        allCb.checked = unusedRefs.every((ref) => selectedImages.has(ref));
        allCb.indeterminate = !allCb.checked && unusedRefs.some((ref) => selectedImages.has(ref));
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
      ["仓库 / 标签", "镜像 ID", "大小", "状态", "创建时间", "操作"].forEach((label) => {
        const th = document.createElement("th");
        th.textContent = label;
        headTr.append(th);
      });
      thead.append(headTr);
      const tbody = document.createElement("tbody");

      filtered.forEach((img) => {
        const tr = document.createElement("tr");
        const ref = img.ref || (img.repository && img.tag ? `${img.repository}:${img.tag}` : img.id);

        const checkTd = document.createElement("td");
        checkTd.className = "resources-col-check";
        const cb = document.createElement("input");
        cb.type = "checkbox";
        cb.disabled = Boolean(img.in_use);
        cb.checked = !img.in_use && selectedImages.has(ref);
        cb.setAttribute("aria-label", `选择 ${ref}`);
        cb.addEventListener("change", () => {
          if (cb.checked) selectedImages.add(ref);
          else selectedImages.delete(ref);
          syncRemoveSelectedBtn();
        });
        checkTd.append(cb);

        const nameTd = document.createElement("td");
        nameTd.className = "resources-mono";
        nameTd.textContent = img.repository && img.tag ? `${img.repository}:${img.tag}` : (img.ref || img.id);
        if (img.dangling) {
          const dBadge = document.createElement("span");
          dBadge.className = "ui-badge ui-badge--warning";
          dBadge.textContent = "悬空";
          nameTd.append(" ", dBadge);
        }

        const idTd = document.createElement("td");
        idTd.className = "resources-mono";
        idTd.textContent = String(img.id || "").replace(/^sha256:/, "").slice(0, 12) || "—";

        const sizeTd = document.createElement("td");
        sizeTd.textContent = img.size || (img.size_bytes ? formatFileSize(img.size_bytes) : "—");

        const statusTd = document.createElement("td");
        const badge = document.createElement("span");
        badge.className = img.in_use ? "ui-badge ui-badge--success" : "ui-badge";
        badge.textContent = img.in_use ? "使用中" : "未使用";
        statusTd.append(badge);

        const createdTd = document.createElement("td");
        createdTd.textContent = img.created_since || img.created_at || "—";

        const actTd = document.createElement("td");
        const rmBtn = document.createElement("button");
        rmBtn.type = "button";
        rmBtn.className = "ui-btn ui-btn--danger-soft ui-btn--sm";
        rmBtn.textContent = "移除";
        if (img.in_use) {
          rmBtn.disabled = true;
          rmBtn.title = "在用镜像禁止强制删除";
        } else {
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
      const filtered = volumes.filter((v) => !query || `${v.name || ""} ${v.driver || ""} ${v.managed_app || ""}`.toLowerCase().includes(query));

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

      const wrap = document.createElement("div");
      wrap.className = "ui-table-wrap";
      const table = document.createElement("table");
      table.className = "ui-table resources-table";
      table.innerHTML = `<thead><tr>
        <th>卷名称</th>
        <th>驱动</th>
        <th>作用域</th>
        <th>关联应用</th>
        <th>状态</th>
      </tr></thead>`;
      const tbody = document.createElement("tbody");
      filtered.forEach((vol) => {
        const tr = document.createElement("tr");
        const nameTd = document.createElement("td");
        nameTd.className = "resources-mono";
        nameTd.textContent = vol.name || "—";

        const drvTd = document.createElement("td");
        drvTd.textContent = vol.driver || "local";

        const scopeTd = document.createElement("td");
        scopeTd.textContent = vol.scope || "local";

        const appTd = document.createElement("td");
        if (vol.managed_app) {
          const b = document.createElement("span");
          b.className = "ui-badge ui-badge--primary";
          b.textContent = vol.managed_app;
          appTd.append(b);
        } else {
          appTd.textContent = "—";
        }

        const stTd = document.createElement("td");
        const sb = document.createElement("span");
        sb.className = vol.in_use ? "ui-badge ui-badge--success" : "ui-badge";
        sb.textContent = vol.in_use ? "使用中" : "闲置";
        stTd.append(sb);

        tr.append(nameTd, drvTd, scopeTd, appTd, stTd);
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
      const filtered = networks.filter((n) => !query || `${n.name || ""} ${n.driver || ""} ${n.managed_app || ""}`.toLowerCase().includes(query));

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

      const wrap = document.createElement("div");
      wrap.className = "ui-table-wrap";
      const table = document.createElement("table");
      table.className = "ui-table resources-table";
      table.innerHTML = `<thead><tr>
        <th>网络名称</th>
        <th>ID</th>
        <th>驱动</th>
        <th>作用域</th>
        <th>网络属性</th>
        <th>关联应用</th>
      </tr></thead>`;
      const tbody = document.createElement("tbody");
      filtered.forEach((net) => {
        const tr = document.createElement("tr");
        const nameTd = document.createElement("td");
        nameTd.className = "resources-mono";
        nameTd.textContent = net.name || "—";

        const idTd = document.createElement("td");
        idTd.className = "resources-mono";
        idTd.textContent = String(net.id || "").slice(0, 12) || "—";

        const drvTd = document.createElement("td");
        drvTd.textContent = net.driver || "—";

        const scopeTd = document.createElement("td");
        scopeTd.textContent = net.scope || "local";

        const attrTd = document.createElement("td");
        const attrs = [];
        if (net.internal) attrs.push("internal");
        if (net.ipv6) attrs.push("IPv6");
        attrTd.textContent = attrs.length ? attrs.join(" · ") : "standard";

        const appTd = document.createElement("td");
        if (net.managed_app) {
          const b = document.createElement("span");
          b.className = "ui-badge ui-badge--primary";
          b.textContent = net.managed_app;
          appTd.append(b);
        } else {
          appTd.textContent = "—";
        }

        tr.append(nameTd, idTd, drvTd, scopeTd, attrTd, appTd);
        tbody.append(tr);
      });
      table.append(tbody);
      wrap.append(table);
      networksPanel.append(wrap);
    };

    const handleImportUnmanaged = async (group) => {
      if (!activeAgentID || !group) return;
      const containerIDs = (group.containers || []).map((c) => c.id).filter(Boolean);
      if (!containerIDs.length) return;
      try {
        showStatus("正在生成脱敏 Compose 纳管草案…", false, "running");
        const payload = await sendPluginJSON("api/nodes/unmanaged/draft", {
          agent_id: activeAgentID,
          container_ids: containerIDs,
          project_name: group.name || "",
        });
        const draft = payload.unmanaged_draft;
        if (!draft || draft.supported === false) {
          showStatus("目标节点 Agent 版本较旧，暂不支持此能力，请升级 Agent。", true);
          return;
        }
        showStatus("", false);
        openUnmanagedImportDraft({
          agentID: activeAgentID,
          group,
          draft,
        });
      } catch (err) {
        showStatus(err.message || "生成纳管草案失败", true);
      }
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

      if (!unmanagedSnap) return;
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
        const hay = `${g.name || ""} ${(g.images || []).join(" ")} ${(g.containers || []).map((c) => c.name).join(" ")}`.toLowerCase();
        return hay.includes(query);
      });

      if (!filtered.length) {
        const empty = document.createElement("div");
        empty.className = "ui-empty resources-empty";
        const title = document.createElement("h3");
        title.className = "ui-empty__title";
        title.textContent = "该节点未发现未纳管容器，所有容器均已纳入托管或处于空闲状态。";
        empty.append(title);
        unmanagedPanel.append(empty);
        return;
      }

      const grid = document.createElement("div");
      grid.className = "unmanaged-grid";
      filtered.forEach((group) => {
        const card = document.createElement("article");
        card.className = "ui-card unmanaged-card";

        const head = document.createElement("div");
        head.className = "unmanaged-card__head";
        const titleWrap = document.createElement("div");
        const title = document.createElement("h4");
        title.textContent = group.name || group.suggested_app_id || "unknown";
        const kindBadge = document.createElement("span");
        kindBadge.className = group.kind === "compose" ? "ui-badge ui-badge--primary" : "ui-badge";
        kindBadge.textContent = group.kind === "compose" ? "外部 Compose 栈" : "独立容器";
        titleWrap.append(title, kindBadge);

        const importBtn = document.createElement("button");
        importBtn.type = "button";
        importBtn.className = "ui-btn ui-btn--sm";
        importBtn.dataset.unmanagedImport = group.key || group.name || "";
        importBtn.textContent = "导入纳管";
        importBtn.addEventListener("click", () => handleImportUnmanaged(group));
        head.append(titleWrap, importBtn);

        const meta = document.createElement("p");
        meta.className = "unmanaged-card__meta";
        const portsText = (group.published_ports || []).length
          ? ` · 端口 ${(group.published_ports || []).map((p) => `:${p}`).join(" ")}`
          : "";
        meta.textContent = `共 ${group.total_count || (group.containers || []).length} 个容器（${group.running_count || 0} 运行中）${portsText}`;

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
          cState.className = c.state === "running" ? "ui-badge ui-badge--success" : "ui-badge";
          cState.textContent = c.state || "unknown";
          li.append(cName, cImg, cState);
          list.append(li);
        });

        card.append(head, meta, list);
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
      if (tabsEl) {
        tabsEl.querySelectorAll("[data-resources-tab]").forEach((btn) => {
          const selected = btn.dataset.resourcesTab === activeTab;
          btn.setAttribute("aria-selected", String(selected));
          btn.tabIndex = selected ? 0 : -1;
        });
      }
      if (activeTab === "images") renderImages();
      else if (activeTab === "volumes") renderVolumes();
      else if (activeTab === "networks") renderNetworks();
      else if (activeTab === "unmanaged") renderUnmanaged();
      syncRemoveSelectedBtn();
    };

    const loadResources = async ({ forceRefresh = false } = {}) => {
      syncAgentSelect();
      if (!activeAgentID) {
        setError("当前没有可查询的节点。");
        return;
      }
      if (resourcesAbort) resourcesAbort.abort();
      resourcesAbort = new AbortController();
      const seq = ++resourcesSeq;
      resourcesLoading = true;
      syncLoading();
      setError("");
      try {
        const qs = `agent_id=${encodeURIComponent(activeAgentID)}${forceRefresh ? "&refresh=1" : ""}`;
        const payload = await panelJSON(`api/nodes/resources?${qs}`, { signal: resourcesAbort.signal });
        if (seq !== resourcesSeq) return;
        resourcesSnap = payload.node_resources || null;
        selectedImages.clear();
        if (activeTab !== "unmanaged" || !unmanagedSnap) updateFreshness(resourcesSnap);
        renderDiskMetrics(resourcesSnap);
        if (legacyBanner) {
          legacyBanner.hidden = !(resourcesSnap && resourcesSnap.details_supported === false);
        }
        renderCurrentTab();
      } catch (err) {
        if (err && err.name === "AbortError") return;
        if (seq !== resourcesSeq) return;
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
      unmanagedLoading = true;
      syncLoading();
      setError("");
      try {
        const qs = `agent_id=${encodeURIComponent(activeAgentID)}${forceRefresh ? "&refresh=1" : ""}`;
        const payload = await panelJSON(`api/nodes/unmanaged?${qs}`, { signal: unmanagedAbort.signal });
        if (seq !== unmanagedSeq) return;
        unmanagedSnap = payload.unmanaged || null;
        if (activeTab === "unmanaged") updateFreshness(unmanagedSnap);
        renderUnmanaged();
      } catch (err) {
        if (err && err.name === "AbortError") return;
        if (seq !== unmanagedSeq) return;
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
      activeAgentID = nodeSelect.value;
      resourcesSnap = null;
      unmanagedSnap = null;
      selectedImages.clear();
      renderDiskMetrics(null);
      if (legacyBanner) legacyBanner.hidden = true;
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
        const prevAgent = activeAgentID;
        syncAgentSelect();
        if (activeAgentID !== prevAgent) {
          resourcesSnap = null;
          unmanagedSnap = null;
          selectedImages.clear();
          renderDiskMetrics(null);
          if (legacyBanner) legacyBanner.hidden = true;
        }
        renderCurrentTab();
        loadResources({ forceRefresh: false });
        if (activeTab === "unmanaged") loadUnmanaged({ forceRefresh: false });
      },
      deactivate() {
        if (resourcesAbort) {
          resourcesAbort.abort();
          resourcesAbort = null;
        }
        if (unmanagedAbort) {
          unmanagedAbort.abort();
          unmanagedAbort = null;
        }
        resourcesLoading = false;
        unmanagedLoading = false;
        syncLoading();
      },
      refresh(forceRefresh = true) {
        if (activeTab === "unmanaged") return Promise.all([loadResources({ forceRefresh }), loadUnmanaged({ forceRefresh })]);
        return loadResources({ forceRefresh });
      },
      setTab,
    };
  };

  window.DockerAppResourcesView = { createResourcesView };
})();
